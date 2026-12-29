package p70

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p60"
	"unsafe"
)

func Fn440(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, nc, nd, ne, nf, ng, O, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, nt, V, aP, ik, fw, b4, il, W, L, B, A, T, P int32
	var im, nu, nv, nw, nx, ny, nz, nA, d, nB, in, io, nC, aQ, nD, am int32
	var nE, nF, nG, nH, ip, nI, nJ, fx, nK, iq, nL, fy, nM, nN, ir, aR int32
	var nO, nP, is, nQ, nR, it, iu, fz, nS, nT, ai, nU, b5, iv, cS, iw int32
	var fA, Y, fB, nV, ix, iy, nW, nX, nY, nZ, n0, n1, n2, iz, n3, n4 int32
	var n5, n6, n7, n8, n9, iA, oa, ob, cT, oc, iB, od, oe, fC, of, og int32
	var oh, oi, oj, ok, iC, ol, om, on, oo, op, iD, oq, c, or, os, aS int32
	var ot, iE, ou, fD, ov, ow, aj, ox, oy, oz, iF, oA, oB, cU, cV, iG int32
	var fE, fF, oC, oD, oE, oF, oG, oH, oI, oJ, b6, oK, oL, oM, oN, oO int32
	var oP, oQ, iH, oR, oS, iI, oT, oU, oV, oW, oX, oY, iJ, oZ, o0, o1 int32
	var o2, o3, o4, cW, fG, fH, o5, o6, o7, b7, X, o8, iK, o9, pa, pb int32
	var fI, pc, cX, pd, cY, pe, iL, pf, pg, z, ph, pi, Q, iM, pj, fJ int32
	var pk, pl, pm, pn, po, cZ, pp, pq, pr, ps, Z, C, iN, iO, pt, pu int32
	var pv, pw, px, py, pz, fK, pA, iP, aT, an, pB, pC, fL, fM, aU, pD int32
	var iQ, iR, fN, iS, pE, fO, pF, fP, fQ, pG, pH, c0, c1, fR, c2, pI int32
	var iT, pJ, pK, iU, aV, aW, ao, aX, pL, iV, iW, iX, iY, pM, pN, fS int32
	var pO, iZ, pP, pQ, i0, i1, i2, i3, i4, pR, pS, pT, pU, pV, pW, c3 int32
	var pX, pY, pZ, i5, p0, R, p1, i6, fT, p2, p3, p4, p5, p6, c4, p7 int32
	var p8, p9, qa, aa, D, i7, i8, qb, qc, qd, qe, qf, qg, qh, fU, qi int32
	var i9, aY, ap, qj, qk, fV, fW, aZ, ql, ja, jb, fX, jc, qm, fY, qn int32
	var fZ, f0, qo, qp, c5, c6, f1, c7, qq, jd, qr, qs, je, a0, a1, aq int32
	var a2, qt, jf, jg, jh, ji, qu, qv, f2, qw, jj, qx, qy, jk, jl, jm int32
	var jn, jo, qz, qA, qB, qC, qD, qE, c8, qF, qG, qH, jp, qI, U, qJ int32
	var f3, qK, qL, qM, qN, qO, c9, qP, qQ, qR, qS, ab, E, jq, jr, qT int32
	var qU, qV, qW, qX, qY, qZ, f4, q0, js, a3, ar, q1, q2, f5, f6, a4 int32
	var q3, jt, ju, f7, jv, q4, f8, q5, f9, ga, q6, q7, da, db, gb, dc int32
	var q8, jw, q9, ra, jx, a5, a6, as, a7, rb, jy, jz, jA, jB, rc, rd int32
	var gc, re, jC, rf, rg, jD, jE, jF, jG, jH, rh, ri, rj, rk, rl, rm int32
	var dd, rn, ro, rp, jI, rq, r, rr, gd, rs, rt, ru, rv, rw, de, rx int32
	var ry, rz, rA, ac, F, jJ, jK, rB, rC, rD, rE, rF, rG, rH, ge, rI int32
	var jL, a8, at, rJ, rK, gf, gg, a9, rL, jM, jN, gh, jO, rM, gi, rN int32
	var gj, gk, rO, rP, df, dg, gl, dh, rQ, jP, rR, rS, jQ, ba, bb, au int32
	var bc, rT, jR, jS, jT, jU, rU, rV, gm, rW, jV, rX, rY, jW, jX, jY int32
	var jZ, j0, rZ, r0, r1, r2, r3, r4, di, r5, r6, r7, j1, r8, s, r9 int32
	var gn, sa, sb, sc, sd, se, dj, sf, sg, sh, si, ad, G, j2, j3, sj int32
	var sk, sl, sm, sn, so, sp, gp, sq, j4, bd, av, sr, ss, gq, gr, be int32
	var st, j5, j6, gs, j7, su, gt, sv, gu, gv, sw, sx, dk, dl, gw, dm int32
	var sy, j8, sz, sA, j9, bf, bg, aw, bh, sB, ka, kb, kc, kd, sC, sD int32
	var gx, sE, ke, sF, sG, kf, kg, kh, ki, kj, sH, sI, sJ, sK, sL, sM int32
	var dn, sN, sO, sP, kk, sQ, w, sR, gy, sS, sT, sU, sV, sW, do, sX int32
	var sY, sZ, s0, ae, H, kl, km, s1, s2, s3, s4, s5, s6, s7, gz, s8 int32
	var kn, bi, ax, s9, ta, gA, gB, bj, tb, ko, kp, gC, kq, tc, gD, td int32
	var gE, gF, te, tf, dp, dq, gG, dr, tg, kr, th, ti, ks, bk, bl, ay int32
	var bm, tj, kt, ku, kv, kw, tk, tl, gH, tm, kx, tn, to, ky, kz, kA int32
	var kB, kC, tp, tq, tr, ts, tt, tu, ds, tv, tw, tx, kD, ty, t, tz int32
	var gI, tA, tB, tC, tD, tE, dt, tF, tG, tH, tI, af, I, kE, kF, tJ int32
	var tK, tL, tM, tN, tO, tP, gJ, tQ, kG, bn, az, tR, tS, gK, gL, bo int32
	var tT, kH, kI, gM, kJ, tU, gN, tV, gO, gP, tW, tX, du, dv, gQ, dw int32
	var tY, kK, tZ, t0, kL, bp, bq, aA, br, t1, kM, kN, kO, kP, t2, t3 int32
	var gR, t4, kQ, t5, t6, kR, kS, kT, kU, kV, t7, t8, t9, ua, ub, uc int32
	var dx, ud, ue, uf, kW, ug, u, uh, gS, ui, uj, uk, ul, um, dy, un int32
	var uo, up, uq, ag, J, kX, kY, ur, us, ut, uu, uv, uw, ux, gT, uy int32
	var kZ, bs, aB, uz, uA, gU, gV, bt, uB, k0, k1, gW, k2, uC, gX, uD int32
	var gY, gZ, uE, uF, dz, dA, g0, dB, uG, k3, uH, uI, k4, bu, bv, aC int32
	var bw, uJ, k5, k6, k7, k8, uK, uL, g1, uM, k9, uN, uO, la, lb, lc int32
	var ld, le, uP, uQ, uR, uS, uT, uU, dC, uV, uW, uX, lf, uY, v, uZ int32
	var g2, u0, u1, u2, u3, u4, dD, u5, u6, u7, u8, ah, K, lg, lh, u9 int32
	var va, vb, vc, vd, ve, vf, g3, vg, li, bx, aD, vh, vi, g4, g5, by int32
	var vj, lj, lk, g6, ll, vk, g7, vl, g8, g9, vm, vn, dE, dF, ha, dG int32
	var vo, lm, vp, vq, ln, bz, bA, aE, bB, vr, lo, lp, lq, lr, vs, vt int32
	var hb, vu, ls, vv, vw, lt, lu, lv, lw, lx, vx, vy, vz, vA, vB, vC int32
	var dH, vD, vE, vF, ly, vG, x, vH, lz, vI, vJ, lA, vK, bC, vL, bD int32
	var b8, vM, lB, vN, vO, vP, hc, vQ, hd, vR, vS, ak, vT, b9, vU, vV int32
	var vW, vX, vY, bE, vZ, v0, v1, v2, v3, v4, he, bF, dI, lC, dJ, dK int32
	var v5, v6, v7, v8, v9, wa, wb, ca, wc, wd, dL, dM, aF, we, lD, wf int32
	var wg, lE, wh, wi, dN, wj, lF, wk, wl, hf, lG, wm, wn, lH, lI, wo int32
	var dO, dP, dQ, wp, wq, wr, cb, ws, hg, wt, wu, dR, wv, ww, wx, dS int32
	var wy, lJ, dT, dU, dV, dW, dX, wz, wA, wB, wC, wD, wE, bG, wF, wG int32
	var wH, lK, wI, y, wJ, wK, lL, wL, wM, dY, wN, wO, wP, lM, wQ, wR int32
	var cc, wS, lN, wT, wU, wV, hh, wW, hi, wX, wY, cd, wZ, ce, w0, w1 int32
	var w2, w3, w4, bH, w5, w6, w7, w8, w9, xa, hj, bI, dZ, lO, d0, d1 int32
	var xb, xc, xd, xe, xf, xg, xh, cf, xi, xj, d2, d3, aG, xk, lP, xl int32
	var xm, lQ, xn, xo, d4, xp, lR, xq, xr, hk, lS, xs, xt, lT, lU, xu int32
	var d5, d6, d7, xv, xw, xx, cg, xy, hl, xz, xA, d8, xB, xC, xD, d9 int32
	var xE, lV, ea, eb, ec, ed, ee, xF, xG, xH, xI, xJ, xK, bJ, xL, xM int32
	var xN, lW, xO, bK, xP, xQ, xR, lX, xS, xT, ch, xU, lY, xV, xW, xX int32
	var hm, xY, hn, xZ, x0, ci, x1, cj, x2, x3, x4, x5, x6, bL, x7, x8 int32
	var x9, ya, yb, yc, ho, bM, ef, lZ, eg, eh, yd, ye, yf, yg, yh, yi int32
	var yj, ck, yk, yl, ei, ej, aH, ym, l1, yn, yo, l2, yp, yq, ek, yr int32
	var l3, ys, yt, hp, l4, yu, yv, l5, l6, yw, el, em, en, yx, yy, yz int32
	var cl, yA, hq, yB, yC, eo, yD, yE, yF, ep, yG, l7, eq, er, es, et int32
	var eu, yH, yI, yJ, yK, yL, yM, bN, yN, yO, yP, l8, yQ, aI, yR, yS int32
	var yT, l9, yU, ev, yV, yW, cm, yX, ma, yY, yZ, y0, hr, y1, hs, y2 int32
	var y3, cn, y4, co, y5, y6, y7, y8, y9, bO, za, zb, zc, zd, ze, zf int32
	var ht, bP, ew, mb, ex, ey, zg, zh, zi, zj, zk, zl, zm, cp, zn, zo int32
	var ez, eA, aJ, zp, mc, zq, zr, md, zs, zt, eB, zu, me, zv, zw, hu int32
	var mf, zx, zy, mg, mh, zz, eC, eD, eE, zA, zB, zC, cq, zD, hv, zE int32
	var zF, eF, zG, zH, zI, eG, zJ, mi, eH, eI, eJ, eK, eL, zK, zL, zM int32
	var zN, zO, zP, bQ, zQ, zR, zS, mj, zT, aK, zU, zV, zW, mk, zX, eM int32
	var zY, zZ, cr, z0, ml, z1, z2, z3, hw, z4, hx, z5, z6, cs, z7, ct int32
	var z8, z9, Aa, Ab, Ac, bR, Ad, Ae, Af, Ag, Ah, Ai, hy, bS, eN, mm int32
	var eO, eP, Aj, Ak, Al, Am, An, Ao, Ap, cu, Aq, Ar, eQ, eR, aL, As int32
	var mn, At, Au, mo, Av, Aw, eS, Ax, mp, Ay, Az, hz, mq, AA, AB, mr int32
	var ms, AC, eT, eU, eV, AD, AE, AF, cv, AG, hA, AH, AI, eW, AJ, AK int32
	var AL, eX, AM, mt, eY, eZ, e0, e1, e2, AN, AO, AP, AQ, AR, AS, bT int32
	var AT, AU, AV, mu, AW, e3, AX, AY, AZ, mv, mw, cw, A0, A1, A2, cx int32
	var A3, mx, A4, A5, A6, hB, A7, hC, A8, A9, cy, Ba, cz, Bb, Bc, Bd int32
	var Be, Bf, bU, Bg, Bh, Bi, Bj, Bk, Bl, hD, bV, e4, my, e5, e6, Bm int32
	var Bn, Bo, Bp, Bq, Br, Bs, cA, Bt, Bu, e7, e8, aM, Bv, mz, Bw, Bx int32
	var mA, By, Bz, e9, BA, mB, BB, BC, hE, mC, BD, BE, mD, mE, BF, fa int32
	var fb, fc, BG, BH, BI, cB, BJ, hF, BK, BL, fd, BM, BN, BO, fe, BP int32
	var mF, ff, fg, fh, fi, fj, BQ, BR, BS, BT, BU, BV, bW, BW, BX, BY int32
	var mG, BZ, fk, B0, B1, B2, mH, hG, bX, B3, fl, B4, B5, cC, B6, mI int32
	var B7, B8, B9, hH, Ca, hI, Cb, Cc, cD, Cd, cE, Ce, Cf, Cg, Ch, Ci int32
	var cF, Cj, Ck, Cl, Cm, Cn, bY, hJ, mJ, hK, hL, Co, Cp, Cq, Cr, Cs int32
	var Ct, Cu, bZ, Cv, Cw, mK, cG, Cx, mL, mM, Cy, Cz, b0, CA, CB, cH int32
	var CC, mN, CD, CE, mO, CF, hM, CG, cI, CH, mP, cJ, mQ, CI, mR, CJ int32
	var CK, CL, mS, fm, CM, CN, mT, CO, CP, fn, CQ, CR, CS, mU, CT, cK int32
	var cL, cM, cN, CU, CV, CW, CX, CY, CZ, cO, C0, C1, C2, mV, C3, fo int32
	var C4, C5, C6, mW, hN, b1, C7, C8, cP, C9, mX, Da, Db, Dc, hO, Dd int32
	var hP, De, Df, fp, Dg, Dh, Di, mY, Dj, Dk, cQ, Dl, mZ, Dm, Dn, Do int32
	var hQ, Dp, hR, Dq, Dr, b2, al, aN, Ds, Dt, Du, b3, Dv, Dw, Dx, m0 int32
	var m1, Dy, m2, Dz, DA, DB, DC, hS, DD, fq, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, DE, DF, DG, m3, h2, h3, h4, fr, h5, h6, h7, h8, h9 int32
	var ia, ib, DH, fs, DI, DJ, DK, DL, DM, ft, DN, DO, DP, DQ, ic, m4 int32
	var m5, m6, DR, DS, DT, DU, DV, DW, DX, m7, DY, DZ, id, cR, D0, aO int32
	var D1, D2, D3, D4, D5, D6, m8, D7, D8, ie, D9, m9, Ea, ig, Eb, fu int32
	var ih, ii, ij, Ec, na, nb, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, fv, El int32
	var Em, En, Eo, Ep, e, f, g, h, i, j, k, l, n, o, p, q int32
	var Eq, Er, Es, Et, Eu, Ev, S, Ew, Ex, Ey int32
	_ = oB
	N = 0
	nc = m.G1
	if nc == 2 {
		goto ak
	}
	V = l0
	aP = N
	ik = N
	fw = N
	b4 = N
	il = N
	W = N
	L = N
	B = N
	A = N
	T = N
	P = N
	im = N
al:
	nu = m.G1
	if nu == 2 {
		goto am
	}
	d = N
an:
	nB = m.G1
	if nB == 0 {
		goto ao
	}
	fA = ik
	Y = il
	fB = im
ap:
	nV = m.G1
	ix = 0
	if base.B2i32(nV == ix)|base.B2i32(d == ix) != 0 {
		goto aq
	}
	c = fw
ar:
	or = m.G1
	if or == 0 {
		goto as
	}
	aS = fA
at:
	ot = m.G1
	if aS != 0 {
		goto au
	}
	iE = 1
av:
	if iE == 0 {
		cW = aP
		fG = aS
		fH = b4
		goto x
	}
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(d == 1) != 0 {
		goto aw
	}
	aj = b4
ax:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(d == 2) != 0 {
		goto ay
	}
	iF = aS
az:
	oA = m.G1
	if oA == 0 {
		goto aA
	}
	fE = aP
	fF = iF
aB:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
aD:
	cW = fE
	fG = fF
	fH = aj
x:
	o5 = m.G1
	if o5 == 0 {
		goto aE
	}
	b7 = fG
	X = fH
aF:
	o8 = m.G1
	if b7 != 0 {
		goto aG
	}
	iK = 1
aH:
	if iK != 0 {
		goto aI
	}
	cX = b7
aJ:
	pd = m.G1
	if pd == 0 {
		goto aK
	}
	cY = cW
aL:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 5) != 0 {
		goto aM
	}
	z = cX
aN:
	ph = m.G1
	pi = m.G1
	if pi != 0 {
		goto aO
	}
	Q = base.B2i32(z == 2)
aP:
	if Q != 0 {
		goto aQ
	}
	iM = 1
aR:
	if iM != 0 {
		goto aS
	}
	fq = V
	hT = Q
	hU = z
	hV = X
	hW = W
	hX = L
	hY = B
	hZ = A
	h0 = T
	h1 = P
aT:
	DE = m.G1
	if base.B2i32(DE == 0)|base.B2i32(d == 43) != 0 {
		goto aU
	}
	m3 = c
aV:
	h2 = fq
	h3 = hT
	h4 = hU
	fr = m3
	h5 = hV
	h6 = hW
	h7 = hX
	h8 = hY
	h9 = hZ
	ia = h0
	ib = h1
y:
	DH = m.G1
	if base.B2i32(DH == 0)|base.B2i32(d == 44) != 0 {
		goto aW
	}
aX:
	Ep = m.G1
	if Ep == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 52
	ng = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(O)))
	ni = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(O)+16))
	nl = *(*int32)(unsafe.Add(a, uint32(O)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(O)+24))
	nn = *(*int32)(unsafe.Add(a, uint32(O)+28))
	no = *(*int32)(unsafe.Add(a, uint32(O)+32))
	np = *(*int32)(unsafe.Add(a, uint32(O)+36))
	nq = *(*int32)(unsafe.Add(a, uint32(O)+40))
	nr = *(*int32)(unsafe.Add(a, uint32(O)+44))
	ns = *(*int32)(unsafe.Add(a, uint32(O)+48))
	nt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	V = nh
	aP = nt
	ik = ni
	fw = nj
	b4 = nk
	il = nl
	W = nm
	L = nn
	B = no
	A = np
	T = nr
	P = ns
	im = nq
	goto al
a:
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Er))) = q
	Es = m.G2
	Et = m.G2
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	*(*int32)(unsafe.Add(a, uint32(Es))) = Eu + 4
	Ev = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = fB
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = p
	Ew = m.G2
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = Ey + 52
	m.StepsLeft = b
	return 0
am:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	d = nA
	goto an
ao:
	in = m.G0
	io = in - 32
	m.G0 = io
	nC = m.G0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nC-16)+12)) = aQ
	nD = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	am = nD
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = *(*int32)(unsafe.Add(a, uint32(am)))
	if nE != 0 {
		goto a0
	}
a1:
	nG = *(*int32)(unsafe.Add(a, uint32(am+16)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	if nH&2147418113 == 1717960705 {
		goto a2
	}
	ip = am + 28
	nI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if uint32(ip) < uint32(nI+nJ<<2) {
		am = ip
		goto aZ
	}
t:
	it = aQ + 68
a3:
	iu = 2
	fz = *(*int32)(unsafe.Add(a, uint32(it)))
	if fz == 0 {
		ai = iu
		goto z
	}
	nS = *(*int32)(unsafe.Add(a, uint32(fz)))
	if nS&126976 != 8192 {
		ai = iu
		goto z
	}
	nT = *(*int32)(unsafe.Add(a, uint32(fz+12)))
	ai = nT
z:
	if ai == 0 {
		goto u
	}
	if ai&3 != 0 {
		goto u
	}
	nU = *(*int32)(unsafe.Add(a, uint32(ai)))
	b5 = nU
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = b5 | 4096
	if iv == b5 {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b5 == cS {
		goto a5
	}
	iw = cS
a6:
	*(*int32)(unsafe.Add(a, uint32(ai))) = iw
	if b5 != cS {
		b5 = cS
		goto a4
	}
u:
	fA = in
	Y = io
	fB = ai
	goto ap
A:
	it = aR - 8
	goto a3
v:
	nO = *(*int32)(unsafe.Add(a, uint32(aQ - -64)))
	if nO == aR {
		goto t
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aR)))
	is = 5
	if nP&is != is {
		goto A
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(nQ)+1)))
	if nR&1 == 0 {
		goto A
	}
	goto t
a2:
	nN = *(*int32)(unsafe.Add(a, uint32(am+8)))
	ir = *(*int32)(unsafe.Add(a, uint32(nN+4)))
	if ir == 0 {
		goto t
	}
	aR = ir
	goto v
a7:
	fx = *(*int32)(unsafe.Add(a, uint32(am+16)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if nK&2 != 0 {
		aR = fx
		goto v
	}
	iq = fx
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(iq-4)))
	fy = nL & -4
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if nM&2 == 0 {
		iq = fy
		goto a8
	}
	aR = fy
	goto v
a0:
	nF = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if nF != 0 {
		goto a7
	}
	goto a1
a5:
	iw = iv
	goto a6
aq:
	iy = 0
	nW = m.G1
	if nW == 2 {
		goto a9
	}
	iz = iy
ba:
	n3 = m.G1
	if n3 == 2 {
		goto bb
	}
	iA = iy
bc:
	oa = m.G1
	if oa == 0 {
		goto bd
	}
	cT = iz
be:
	oc = m.G1
	iB = 0
	if base.B2i32(oc == iB)|base.B2i32(iA == iB) != 0 {
		goto bf
	}
	fC = cT
bg:
	of = m.G1
	if of == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oq = m.G1
	if oq == 1 {
		e = V
		f = aP
		g = fA
		h = fw
		i = b4
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 0
		goto a
	}
	c = iD
	goto ar
a9:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	iz = n2
	goto ba
bi:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = 0
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	iC = 4
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + iC
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = cT
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + iC
	iD = 0
	goto B
bb:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	iA = n9
	goto bc
bd:
	ob = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = ob
	goto be
bf:
	m.StepsLeft = b - 1
	od = Fn4457(m, cT, 8, 40)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		goto bi
	}
	fC = od
	goto bg
bh:
	*(*int64)(unsafe.Add(a, uint32(fC+12))) = 2
	iD = fC
	goto B
as:
	os = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = base.B2i32(os != 2)
	goto at
au:
	iE = ot
	goto av
aw:
	fD = 1
	m.StepsLeft = b - 1
	ov = Fn6967(m, 17211040, 124, fD)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == fD {
		e = V
		f = aP
		g = aS
		h = c
		i = b4
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = fD
		goto a
	}
	aj = ov
	goto ax
ay:
	m.StepsLeft = b - 1
	oy = Fn6071(m, aj)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		e = V
		f = aP
		g = aS
		h = c
		i = aj
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 2
		goto a
	}
	iF = oy
	goto az
aA:
	oB = 18682932
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	if cU == 2 {
		goto bj
	}
	cV = cU
bk:
	*(*int32)(unsafe.Add(a, _consts[2])) = cV
	iG = base.B2i32(cU != 2)
	if cU != 2 {
		cW = cV
		fG = iG
		fH = aj
		goto x
	}
	fE = cV
	fF = iG
	goto aB
bj:
	cV = aj
	goto bk
aC:
	oD = m.G1
	if oD == 2 {
		goto bl
	}
	b6 = aj
bm:
	oK = m.G1
	if oK == 2 {
		goto bn
	}
	iH = 0
bo:
	oR = m.G1
	if oR == 0 {
		goto bp
	}
bq:
	oS = m.G1
	iI = 0
	if base.B2i32(oS == iI)|base.B2i32(iH == iI) != 0 {
		goto br
	}
m:
	o4 = m.G1
	if o4 == 1 {
		e = V
		f = fE
		g = fF
		h = c
		i = aj
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 3
		goto a
	}
	goto aD
bl:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	b6 = oJ
	goto bm
bs:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	iJ = 4
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + iJ
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = b6
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + iJ
	goto m
bn:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 4
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	iH = oQ
	goto bo
bp:
	if b6 == 0 {
		goto m
	}
	if b6&3 != 0 {
		goto m
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8800(m, b6)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		goto bs
	}
	goto m
aE:
	o6 = *(*int32)(unsafe.Add(a, _consts[2]))
	o7 = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = o7
	X = o6
	goto aF
aG:
	iK = o8
	goto aH
aI:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(d == 4) != 0 {
		goto bt
	}
	fI = b7
bu:
	pc = m.G1
	if pc == 0 {
		goto bv
	}
bw:
	cX = fI
	goto aJ
bt:
	m.StepsLeft = b - 1
	pa = Fn7933(m, 16857808, 5)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		e = V
		f = cW
		g = b7
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 4
		goto a
	}
	fI = pa
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[3])) = fI
	goto bw
aK:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = V
	cY = Y + 16
	goto aL
aM:
	iL = 1
	m.StepsLeft = b - 1
	pf = Fn8619(m, X, cX, iL, cY)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == iL {
		e = V
		f = cY
		g = cX
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 5
		goto a
	}
	z = pf
	goto aN
aO:
	Q = cY
	goto aP
aQ:
	iM = ph
	goto aR
aS:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(d == 6) != 0 {
		goto bx
	}
	R = V
by:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(d == 7) != 0 {
		goto bz
	}
	U = W
bA:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(d == 8) != 0 {
		goto bB
	}
	r = T
bC:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(d == 9) != 0 {
		goto bD
	}
	s = P
bE:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(d == 10) != 0 {
		goto bF
	}
	w = X
bG:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(d == 11) != 0 {
		goto bH
	}
	t = L
bI:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(d == 12) != 0 {
		goto bJ
	}
	u = B
bK:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(d == 13) != 0 {
		goto bL
	}
	v = A
bM:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(d == 14) != 0 {
		goto bN
	}
	x = z
bO:
	vH = m.G1
	if vH == 0 {
		goto bP
	}
	bD = R
	b8 = Q
bQ:
	vM = m.G1
	if b8 != 0 {
		goto bR
	}
	lB = 1
bS:
	if lB != 0 {
		goto bT
	}
	hd = b8
bU:
	vR = m.G1
	if vR == 0 {
		goto bV
	}
	ak = hd
bW:
	vT = m.G1
	if base.B2i32(vT == 0)|base.B2i32(d == 16) != 0 {
		goto bX
	}
	y = U
bY:
	wJ = m.G1
	if wJ == 0 {
		goto bZ
	}
b0:
	wK = m.G1
	if base.B2i32(wK == 0)|base.B2i32(d == 17) != 0 {
		goto b1
	}
	dY = bD
b2:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(d == 18) != 0 {
		goto b3
	}
	lM = dY
b4:
	wQ = m.G1
	if wQ == 0 {
		goto b5
	}
	cc = lM
b6:
	wS = m.G1
	if cc != 0 {
		goto b7
	}
	lN = 1
b8:
	if lN != 0 {
		goto b9
	}
	hi = cc
ca:
	wX = m.G1
	if wX == 0 {
		goto cb
	}
	cd = hi
cc:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(d == 20) != 0 {
		goto cd
	}
	bK = ak
ce:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(d == 21) != 0 {
		goto cf
	}
	lX = cd
cg:
	xS = m.G1
	if xS == 0 {
		goto ch
	}
	ch = lX
ci:
	xU = m.G1
	if ch != 0 {
		goto cj
	}
	lY = 1
ck:
	if lY != 0 {
		goto cl
	}
	hn = ch
cm:
	xZ = m.G1
	if xZ == 0 {
		goto cn
	}
	ci = hn
co:
	x1 = m.G1
	if base.B2i32(x1 == 0)|base.B2i32(d == 23) != 0 {
		goto cp
	}
	aI = bK
cq:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(d == 24) != 0 {
		goto cr
	}
	l9 = ci
cs:
	yU = m.G1
	if yU != 0 {
		goto ct
	}
	ev = base.B2i32(w == 2)
cu:
	yV = m.G1
	if yV == 0 {
		goto cv
	}
	cm = ev
cw:
	yX = m.G1
	if cm != 0 {
		goto cx
	}
	ma = 1
cy:
	if ma != 0 {
		goto cz
	}
	hs = cm
cA:
	y2 = m.G1
	if y2 == 0 {
		goto cB
	}
	cn = hs
cC:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(d == 26) != 0 {
		goto cD
	}
	aK = aI
cE:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(d == 27) != 0 {
		goto cF
	}
	mk = cn
cG:
	zX = m.G1
	if zX != 0 {
		goto cH
	}
	eM = base.B2i32(t == 2)
cI:
	zY = m.G1
	if zY == 0 {
		goto cJ
	}
	cr = eM
cK:
	z0 = m.G1
	if cr != 0 {
		goto cL
	}
	ml = 1
cM:
	if ml != 0 {
		goto cN
	}
	hx = cr
cO:
	z5 = m.G1
	if z5 == 0 {
		goto cP
	}
	cs = hx
cQ:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(d == 29) != 0 {
		goto cR
	}
	e3 = aK
cS:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(d == 30) != 0 {
		goto cT
	}
	mv = cs
cU:
	mw = mv
	cw = e3
cV:
	A0 = m.G1
	if A0 == 0 {
		goto cW
	}
	cx = mw
cX:
	A3 = m.G1
	if cx != 0 {
		goto cY
	}
	mx = 1
cZ:
	if mx != 0 {
		goto c0
	}
	hC = cx
c1:
	A8 = m.G1
	if A8 == 0 {
		goto c2
	}
	cy = hC
c3:
	Ba = m.G1
	if base.B2i32(Ba == 0)|base.B2i32(d == 32) != 0 {
		goto c4
	}
	fk = cw
c5:
	B0 = m.G1
	if base.B2i32(B0 == 0)|base.B2i32(d == 33) != 0 {
		goto c6
	}
	mH = cy
c7:
	hG = mH
	bX = fk
C:
	B3 = m.G1
	if B3 != 0 {
		goto c8
	}
	fl = base.B2i32(v == 2)
c9:
	B4 = m.G1
	if B4 == 0 {
		goto da
	}
	cC = fl
db:
	B6 = m.G1
	if cC != 0 {
		goto dc
	}
	mI = 1
dd:
	if mI != 0 {
		goto de
	}
	hI = cC
df:
	Cb = m.G1
	if Cb == 0 {
		goto dg
	}
	cD = hI
dh:
	Cd = m.G1
	if base.B2i32(Cd == 0)|base.B2i32(d == 35) != 0 {
		goto di
	}
	fo = bX
dj:
	C4 = m.G1
	if base.B2i32(C4 == 0)|base.B2i32(d == 36) != 0 {
		goto dk
	}
	mW = cD
dl:
	hN = mW
	b1 = fo
dm:
	C7 = m.G1
	if C7 == 0 {
		goto dn
	}
	cP = hN
do:
	C9 = m.G1
	if cP != 0 {
		goto dp
	}
	mX = 1
dq:
	if mX != 0 {
		goto dr
	}
	hP = cP
ds:
	De = m.G1
	if De == 0 {
		goto dt
	}
	fp = hP
du:
	Dg = m.G1
	if base.B2i32(Dg == 0)|base.B2i32(d == 38) != 0 {
		goto dv
	}
	mY = fp
dw:
	Dj = m.G1
	if Dj == 0 {
		goto dx
	}
	cQ = mY
dy:
	Dl = m.G1
	if cQ != 0 {
		goto dz
	}
	mZ = 1
dA:
	if mZ != 0 {
		goto dB
	}
	hR = cQ
dC:
	Dq = m.G1
	if Dq == 0 {
		goto dD
	}
	b2 = hR
	al = b1
	aN = w
dE:
	Ds = m.G1
	if base.B2i32(Ds == 0)|base.B2i32(d == 40) != 0 {
		goto dF
	}
	b3 = x
dG:
	Dv = m.G1
	Dw = m.G1
	if Dw != 0 {
		goto dH
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	m0 = base.B2i32(Dx == 0)
dI:
	if m0 != 0 {
		goto dJ
	}
	m1 = 1
dK:
	if m1 != 0 {
		goto dL
	}
dM:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(d == 42) != 0 {
		goto dN
	}
	hS = b2
dO:
	DD = m.G1
	if DD == 0 {
		h2 = hS
		h3 = al
		h4 = b3
		fr = c
		h5 = aN
		h6 = y
		h7 = t
		h8 = u
		h9 = v
		ia = r
		ib = s
		goto y
	}
	fq = hS
	hT = al
	hU = b3
	hV = aN
	hW = y
	hX = t
	hY = u
	hZ = v
	h0 = r
	h1 = s
	goto aT
bx:
	fJ = 0
	pk = m.G1
	if pk == 2 {
		goto dP
	}
	Z = 1
	C = z
	iN = fJ
	iO = fJ
dQ:
	pt = m.G1
	if pt == 2 {
		goto dR
	}
	fK = fJ
dS:
	pA = m.G1
	if pA == 0 {
		goto dT
	}
	aT = iN
	an = iO
dU:
	pB = m.G1
	if pB == 0 {
		goto dV
	}
	c0 = Z
	c1 = C
	fR = aT
	c2 = an
dW:
	pI = m.G1
	iT = 0
	if base.B2i32(pI == iT)|base.B2i32(fK == iT) != 0 {
		goto dX
	}
	iU = fR
dY:
	aV = c0
	aW = c1
	ao = iU
	aX = c2
b:
	pL = m.G1
	if pL == 0 {
		goto dZ
	}
	iV = aV
	iW = aW
	iX = ao
	iY = aX
d0:
	pM = m.G1
	if pM == 0 {
		goto d1
	}
	fS = iV
d2:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(fK == 1) != 0 {
		goto d3
	}
d4:
	pQ = m.G1
	if pQ == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	p0 = m.G1
	if p0 == 1 {
		e = V
		f = Q
		g = z
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 6
		goto a
	}
	R = i5
	goto by
dP:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 16
	po = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	pq = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	Z = pp
	C = ps
	iN = pq
	iO = pr
	goto dQ
E:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = i4
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = i0
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = i2
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = i3
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 16
	i5 = 0
	goto D
dR:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	fK = pz
	goto dS
dT:
	iP = 2
	aT = iP
	an = base.B2i32(C == iP)
	goto dU
dV:
	if an != 0 {
		aV = Z
		aW = C
		ao = aT
		aX = an
		goto b
	}
	pC = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if pC == 0 {
		iV = Z
		iW = C
		iX = aT
		iY = an
		goto d0
	}
	fL = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if fL <= Z {
		aV = Z
		aW = C
		ao = aT
		aX = an
		goto b
	}
	if Z < 0 {
		goto d6
	}
	aU = Z
d7:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if pD&32 == 0 {
		goto d8
	}
	iS = 2
	pE = *(*int32)(unsafe.Add(a, uint32(C+44)))
	fO = *(*int32)(unsafe.Add(a, uint32(pE+aU<<(uint(iS)%32))))
	if fO == -1 {
		aV = aU
		aW = C
		ao = iS
		aX = fO
		goto b
	}
	pF = *(*int32)(unsafe.Add(a, uint32(C+48)))
	fP = fO
	fQ = pF
d9:
	pG = *(*int32)(unsafe.Add(a, uint32(C+12)))
	pH = *(*int32)(unsafe.Add(a, uint32(fQ+aU<<2)))
	c0 = pH - fP
	c1 = pG
	fR = fQ
	c2 = fP
	goto dW
d6:
	fM = Z + fL
	if fM <= 0 {
		aV = fM
		aW = C
		ao = aT
		aX = an
		goto b
	}
	aU = fM
	goto d7
d8:
	iQ = 2
	iR = C + 36
	fN = *(*int32)(unsafe.Add(a, uint32(iR+aU<<(uint(iQ)%32))))
	if fN == -1 {
		aV = aU
		aW = C
		ao = iQ
		aX = fN
		goto b
	}
	fP = fN
	fQ = iR + fL<<2
	goto d9
dX:
	m.StepsLeft = b - 1
	pJ = Fn7615(m, c1, c2, c0)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		i0 = c0
		i1 = c1
		i2 = fR
		i3 = c2
		i4 = 0
		goto E
	}
	iU = pJ
	goto dY
dZ:
	i5 = ao
	goto D
d1:
	pN = *(*int32)(unsafe.Add(a, _consts[4]))
	fS = pN
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn3987(m, fS, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	pP = m.G1
	if pP == iZ {
		i0 = fS
		i1 = iW
		i2 = iX
		i3 = iY
		i4 = iZ
		goto E
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	i6 = 2
	fT = 0
	p2 = m.G1
	if p2 == i6 {
		goto ea
	}
	aa = i6
	D = z
	i7 = fT
	i8 = fT
eb:
	qb = m.G1
	if qb == 2 {
		goto ec
	}
	fU = fT
ed:
	qi = m.G1
	if qi == 0 {
		goto ee
	}
	aY = i7
	ap = i8
ef:
	qj = m.G1
	if qj == 0 {
		goto eg
	}
	c5 = aa
	c6 = D
	f1 = aY
	c7 = ap
eh:
	qq = m.G1
	jd = 0
	if base.B2i32(qq == jd)|base.B2i32(fU == jd) != 0 {
		goto ei
	}
	je = f1
ej:
	a0 = c5
	a1 = c6
	aq = je
	a2 = c7
c:
	qt = m.G1
	if qt == 0 {
		goto ek
	}
	jf = a0
	jg = a1
	jh = aq
	ji = a2
el:
	qu = m.G1
	if qu == 0 {
		goto em
	}
	f2 = jf
en:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(fU == 1) != 0 {
		goto eo
	}
ep:
	qy = m.G1
	if qy == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qI = m.G1
	if qI == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 7
		goto a
	}
	U = jp
	goto bA
ea:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 16
	p6 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p7 = *(*int32)(unsafe.Add(a, uint32(c4)))
	p8 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	qa = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	aa = p7
	D = qa
	i7 = p8
	i8 = p9
	goto eb
G:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = jo
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = jk
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = jm
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = jn
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 16
	jp = 0
	goto F
ec:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	fU = qh
	goto ed
ee:
	i9 = 2
	aY = i9
	ap = base.B2i32(D == i9)
	goto ef
eg:
	if ap != 0 {
		a0 = aa
		a1 = D
		aq = aY
		a2 = ap
		goto c
	}
	qk = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if qk == 0 {
		jf = aa
		jg = D
		jh = aY
		ji = ap
		goto el
	}
	fV = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if fV <= aa {
		a0 = aa
		a1 = D
		aq = aY
		a2 = ap
		goto c
	}
	if aa < 0 {
		goto er
	}
	aZ = aa
es:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if ql&32 == 0 {
		goto et
	}
	jc = 2
	qm = *(*int32)(unsafe.Add(a, uint32(D+44)))
	fY = *(*int32)(unsafe.Add(a, uint32(qm+aZ<<(uint(jc)%32))))
	if fY == -1 {
		a0 = aZ
		a1 = D
		aq = jc
		a2 = fY
		goto c
	}
	qn = *(*int32)(unsafe.Add(a, uint32(D+48)))
	fZ = fY
	f0 = qn
eu:
	qo = *(*int32)(unsafe.Add(a, uint32(D+12)))
	qp = *(*int32)(unsafe.Add(a, uint32(f0+aZ<<2)))
	c5 = qp - fZ
	c6 = qo
	f1 = f0
	c7 = fZ
	goto eh
er:
	fW = aa + fV
	if fW <= 0 {
		a0 = fW
		a1 = D
		aq = aY
		a2 = ap
		goto c
	}
	aZ = fW
	goto es
et:
	ja = 2
	jb = D + 36
	fX = *(*int32)(unsafe.Add(a, uint32(jb+aZ<<(uint(ja)%32))))
	if fX == -1 {
		a0 = aZ
		a1 = D
		aq = ja
		a2 = fX
		goto c
	}
	fZ = fX
	f0 = jb + fV<<2
	goto eu
ei:
	m.StepsLeft = b - 1
	qr = Fn7615(m, c6, c7, c5)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		jk = c5
		jl = c6
		jm = f1
		jn = c7
		jo = 0
		goto G
	}
	je = qr
	goto ej
ek:
	jp = aq
	goto F
em:
	qv = *(*int32)(unsafe.Add(a, _consts[4]))
	f2 = qv
	goto en
eo:
	m.StepsLeft = b - 1
	Fn3987(m, f2, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	jj = 1
	qx = m.G1
	if qx == jj {
		jk = f2
		jl = jg
		jm = jh
		jn = ji
		jo = jj
		goto G
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	f3 = 0
	qK = m.G1
	if qK == 2 {
		goto ev
	}
	ab = 3
	E = z
	jq = f3
	jr = f3
ew:
	qT = m.G1
	if qT == 2 {
		goto ex
	}
	f4 = f3
ey:
	q0 = m.G1
	if q0 == 0 {
		goto ez
	}
	a3 = jq
	ar = jr
eA:
	q1 = m.G1
	if q1 == 0 {
		goto eB
	}
	da = ab
	db = E
	gb = a3
	dc = ar
eC:
	q8 = m.G1
	jw = 0
	if base.B2i32(q8 == jw)|base.B2i32(f4 == jw) != 0 {
		goto eD
	}
	jx = gb
eE:
	a5 = da
	a6 = db
	as = jx
	a7 = dc
d:
	rb = m.G1
	if rb == 0 {
		goto eF
	}
	jy = a5
	jz = a6
	jA = as
	jB = a7
eG:
	rc = m.G1
	if rc == 0 {
		goto eH
	}
	gc = jy
eI:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(f4 == 1) != 0 {
		goto eJ
	}
eK:
	rg = m.G1
	if rg == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	rq = m.G1
	if rq == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = U
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 8
		goto a
	}
	r = jI
	goto bC
ev:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 16
	qO = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(c9)))
	qQ = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	qR = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	qS = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	ab = qP
	E = qS
	jq = qQ
	jr = qR
	goto ew
I:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = jH
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = jD
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = jE
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = jF
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = jG
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 16
	jI = 0
	goto H
ex:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 4
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	f4 = qZ
	goto ey
ez:
	js = 2
	a3 = js
	ar = base.B2i32(E == js)
	goto eA
eB:
	if ar != 0 {
		a5 = ab
		a6 = E
		as = a3
		a7 = ar
		goto d
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if q2 == 0 {
		jy = ab
		jz = E
		jA = a3
		jB = ar
		goto eG
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	if f5 <= ab {
		a5 = ab
		a6 = E
		as = a3
		a7 = ar
		goto d
	}
	if ab < 0 {
		goto eM
	}
	a4 = ab
eN:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if q3&32 == 0 {
		goto eO
	}
	jv = 2
	q4 = *(*int32)(unsafe.Add(a, uint32(E+44)))
	f8 = *(*int32)(unsafe.Add(a, uint32(q4+a4<<(uint(jv)%32))))
	if f8 == -1 {
		a5 = a4
		a6 = E
		as = jv
		a7 = f8
		goto d
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	f9 = f8
	ga = q5
eP:
	q6 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	q7 = *(*int32)(unsafe.Add(a, uint32(ga+a4<<2)))
	da = q7 - f9
	db = q6
	gb = ga
	dc = f9
	goto eC
eM:
	f6 = ab + f5
	if f6 <= 0 {
		a5 = f6
		a6 = E
		as = a3
		a7 = ar
		goto d
	}
	a4 = f6
	goto eN
eO:
	jt = 2
	ju = E + 36
	f7 = *(*int32)(unsafe.Add(a, uint32(ju+a4<<(uint(jt)%32))))
	if f7 == -1 {
		a5 = a4
		a6 = E
		as = jt
		a7 = f7
		goto d
	}
	f9 = f7
	ga = ju + f5<<2
	goto eP
eD:
	m.StepsLeft = b - 1
	q9 = Fn7615(m, db, dc, da)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		jD = da
		jE = db
		jF = gb
		jG = dc
		jH = 0
		goto I
	}
	jx = q9
	goto eE
eF:
	jI = as
	goto H
eH:
	rd = *(*int32)(unsafe.Add(a, _consts[4]))
	gc = rd
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn3987(m, gc, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	jC = 1
	rf = m.G1
	if rf == jC {
		jD = gc
		jE = jz
		jF = jA
		jG = jB
		jH = jC
		goto I
	}
	goto eK
eL:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	gd = 0
	rs = m.G1
	if rs == 2 {
		goto eQ
	}
	ac = 4
	F = z
	jJ = gd
	jK = gd
eR:
	rB = m.G1
	if rB == 2 {
		goto eS
	}
	ge = gd
eT:
	rI = m.G1
	if rI == 0 {
		goto eU
	}
	a8 = jJ
	at = jK
eV:
	rJ = m.G1
	if rJ == 0 {
		goto eW
	}
	df = ac
	dg = F
	gl = a8
	dh = at
eX:
	rQ = m.G1
	jP = 0
	if base.B2i32(rQ == jP)|base.B2i32(ge == jP) != 0 {
		goto eY
	}
	jQ = gl
eZ:
	ba = df
	bb = dg
	au = jQ
	bc = dh
e:
	rT = m.G1
	if rT == 0 {
		goto e0
	}
	jR = ba
	jS = bb
	jT = au
	jU = bc
e1:
	rU = m.G1
	if rU == 0 {
		goto e2
	}
	gm = jR
e3:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(ge == 1) != 0 {
		goto e4
	}
e5:
	rY = m.G1
	if rY == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	r8 = m.G1
	if r8 == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = U
		k = L
		l = B
		n = A
		o = r
		p = P
		q = 9
		goto a
	}
	s = j1
	goto bE
eQ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 16
	rw = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(de)))
	ry = *(*int32)(unsafe.Add(a, uint32(de)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(de)+12))
	rA = *(*int32)(unsafe.Add(a, uint32(de)+4))
	ac = rx
	F = rA
	jJ = ry
	jK = rz
	goto eR
K:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = j0
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 4
	r4 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(di))) = jW
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = jX
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = jY
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = jZ
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 16
	j1 = 0
	goto J
eS:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	ge = rH
	goto eT
eU:
	jL = 2
	a8 = jL
	at = base.B2i32(F == jL)
	goto eV
eW:
	if at != 0 {
		ba = ac
		bb = F
		au = a8
		bc = at
		goto e
	}
	rK = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if rK == 0 {
		jR = ac
		jS = F
		jT = a8
		jU = at
		goto e1
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if gf <= ac {
		ba = ac
		bb = F
		au = a8
		bc = at
		goto e
	}
	if ac < 0 {
		goto e7
	}
	a9 = ac
e8:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if rL&32 == 0 {
		goto e9
	}
	jO = 2
	rM = *(*int32)(unsafe.Add(a, uint32(F+44)))
	gi = *(*int32)(unsafe.Add(a, uint32(rM+a9<<(uint(jO)%32))))
	if gi == -1 {
		ba = a9
		bb = F
		au = jO
		bc = gi
		goto e
	}
	rN = *(*int32)(unsafe.Add(a, uint32(F+48)))
	gj = gi
	gk = rN
fa:
	rO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	rP = *(*int32)(unsafe.Add(a, uint32(gk+a9<<2)))
	df = rP - gj
	dg = rO
	gl = gk
	dh = gj
	goto eX
e7:
	gg = ac + gf
	if gg <= 0 {
		ba = gg
		bb = F
		au = a8
		bc = at
		goto e
	}
	a9 = gg
	goto e8
e9:
	jM = 2
	jN = F + 36
	gh = *(*int32)(unsafe.Add(a, uint32(jN+a9<<(uint(jM)%32))))
	if gh == -1 {
		ba = a9
		bb = F
		au = jM
		bc = gh
		goto e
	}
	gj = gh
	gk = jN + gf<<2
	goto fa
eY:
	m.StepsLeft = b - 1
	rR = Fn7615(m, dg, dh, df)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		jW = df
		jX = dg
		jY = gl
		jZ = dh
		j0 = 0
		goto K
	}
	jQ = rR
	goto eZ
e0:
	j1 = au
	goto J
e2:
	rV = *(*int32)(unsafe.Add(a, _consts[4]))
	gm = rV
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn3987(m, gm, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	jV = 1
	rX = m.G1
	if rX == jV {
		jW = gm
		jX = jS
		jY = jT
		jZ = jU
		j0 = jV
		goto K
	}
	goto e5
e6:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gn = 0
	sa = m.G1
	if sa == 2 {
		goto fb
	}
	ad = 5
	G = z
	j2 = gn
	j3 = gn
fc:
	sj = m.G1
	if sj == 2 {
		goto fd
	}
	gp = gn
fe:
	sq = m.G1
	if sq == 0 {
		goto ff
	}
	bd = j2
	av = j3
fg:
	sr = m.G1
	if sr == 0 {
		goto fh
	}
	dk = ad
	dl = G
	gw = bd
	dm = av
fi:
	sy = m.G1
	j8 = 0
	if base.B2i32(sy == j8)|base.B2i32(gp == j8) != 0 {
		goto fj
	}
	j9 = gw
fk:
	bf = dk
	bg = dl
	aw = j9
	bh = dm
f:
	sB = m.G1
	if sB == 0 {
		goto fl
	}
	ka = bf
	kb = bg
	kc = aw
	kd = bh
fm:
	sC = m.G1
	if sC == 0 {
		goto fn
	}
	gx = ka
fo:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(gp == 1) != 0 {
		goto fp
	}
fq:
	sG = m.G1
	if sG == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	sQ = m.G1
	if sQ == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = U
		k = L
		l = B
		n = A
		o = r
		p = s
		q = 10
		goto a
	}
	w = kk
	goto bG
fb:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 16
	se = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(dj)))
	sg = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	si = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	ad = sf
	G = si
	j2 = sg
	j3 = sh
	goto fc
M:
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = kj
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 4
	sM = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = kf
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = kg
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = kh
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = ki
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 16
	kk = 0
	goto L
fd:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 4
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	gp = sp
	goto fe
ff:
	j4 = 2
	bd = j4
	av = base.B2i32(G == j4)
	goto fg
fh:
	if av != 0 {
		bf = ad
		bg = G
		aw = bd
		bh = av
		goto f
	}
	ss = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if ss == 0 {
		ka = ad
		kb = G
		kc = bd
		kd = av
		goto fm
	}
	gq = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if gq <= ad {
		bf = ad
		bg = G
		aw = bd
		bh = av
		goto f
	}
	if ad < 0 {
		goto fs
	}
	be = ad
ft:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if st&32 == 0 {
		goto fu
	}
	j7 = 2
	su = *(*int32)(unsafe.Add(a, uint32(G+44)))
	gt = *(*int32)(unsafe.Add(a, uint32(su+be<<(uint(j7)%32))))
	if gt == -1 {
		bf = be
		bg = G
		aw = j7
		bh = gt
		goto f
	}
	sv = *(*int32)(unsafe.Add(a, uint32(G+48)))
	gu = gt
	gv = sv
fv:
	sw = *(*int32)(unsafe.Add(a, uint32(G+12)))
	sx = *(*int32)(unsafe.Add(a, uint32(gv+be<<2)))
	dk = sx - gu
	dl = sw
	gw = gv
	dm = gu
	goto fi
fs:
	gr = ad + gq
	if gr <= 0 {
		bf = gr
		bg = G
		aw = bd
		bh = av
		goto f
	}
	be = gr
	goto ft
fu:
	j5 = 2
	j6 = G + 36
	gs = *(*int32)(unsafe.Add(a, uint32(j6+be<<(uint(j5)%32))))
	if gs == -1 {
		bf = be
		bg = G
		aw = j5
		bh = gs
		goto f
	}
	gu = gs
	gv = j6 + gq<<2
	goto fv
fj:
	m.StepsLeft = b - 1
	sz = Fn7615(m, dl, dm, dk)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		kf = dk
		kg = dl
		kh = gw
		ki = dm
		kj = 0
		goto M
	}
	j9 = sz
	goto fk
fl:
	kk = aw
	goto L
fn:
	sD = *(*int32)(unsafe.Add(a, _consts[4]))
	gx = sD
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn3987(m, gx, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	ke = 1
	sF = m.G1
	if sF == ke {
		kf = gx
		kg = kb
		kh = kc
		ki = kd
		kj = ke
		goto M
	}
	goto fq
fr:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	gy = 0
	sS = m.G1
	if sS == 2 {
		goto fw
	}
	ae = 6
	H = z
	kl = gy
	km = gy
fx:
	s1 = m.G1
	if s1 == 2 {
		goto fy
	}
	gz = gy
fz:
	s8 = m.G1
	if s8 == 0 {
		goto fA
	}
	bi = kl
	ax = km
fB:
	s9 = m.G1
	if s9 == 0 {
		goto fC
	}
	dp = ae
	dq = H
	gG = bi
	dr = ax
fD:
	tg = m.G1
	kr = 0
	if base.B2i32(tg == kr)|base.B2i32(gz == kr) != 0 {
		goto fE
	}
	ks = gG
fF:
	bk = dp
	bl = dq
	ay = ks
	bm = dr
g:
	tj = m.G1
	if tj == 0 {
		goto fG
	}
	kt = bk
	ku = bl
	kv = ay
	kw = bm
fH:
	tk = m.G1
	if tk == 0 {
		goto fI
	}
	gH = kt
fJ:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(gz == 1) != 0 {
		goto fK
	}
fL:
	to = m.G1
	if to == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ty = m.G1
	if ty == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = L
		l = B
		n = A
		o = r
		p = s
		q = 11
		goto a
	}
	t = kD
	goto bI
fw:
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV - 16
	sW = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(sW)))
	sX = *(*int32)(unsafe.Add(a, uint32(do)))
	sY = *(*int32)(unsafe.Add(a, uint32(do)+8))
	sZ = *(*int32)(unsafe.Add(a, uint32(do)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	ae = sX
	H = s0
	kl = sY
	km = sZ
	goto fx
O:
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = kC
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 4
	tu = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = ky
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = kA
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = kB
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + 16
	kD = 0
	goto N
fy:
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 - 4
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	gz = s7
	goto fz
fA:
	kn = 2
	bi = kn
	ax = base.B2i32(H == kn)
	goto fB
fC:
	if ax != 0 {
		bk = ae
		bl = H
		ay = bi
		bm = ax
		goto g
	}
	ta = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if ta == 0 {
		kt = ae
		ku = H
		kv = bi
		kw = ax
		goto fH
	}
	gA = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if gA <= ae {
		bk = ae
		bl = H
		ay = bi
		bm = ax
		goto g
	}
	if ae < 0 {
		goto fN
	}
	bj = ae
fO:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if tb&32 == 0 {
		goto fP
	}
	kq = 2
	tc = *(*int32)(unsafe.Add(a, uint32(H+44)))
	gD = *(*int32)(unsafe.Add(a, uint32(tc+bj<<(uint(kq)%32))))
	if gD == -1 {
		bk = bj
		bl = H
		ay = kq
		bm = gD
		goto g
	}
	td = *(*int32)(unsafe.Add(a, uint32(H+48)))
	gE = gD
	gF = td
fQ:
	te = *(*int32)(unsafe.Add(a, uint32(H+12)))
	tf = *(*int32)(unsafe.Add(a, uint32(gF+bj<<2)))
	dp = tf - gE
	dq = te
	gG = gF
	dr = gE
	goto fD
fN:
	gB = ae + gA
	if gB <= 0 {
		bk = gB
		bl = H
		ay = bi
		bm = ax
		goto g
	}
	bj = gB
	goto fO
fP:
	ko = 2
	kp = H + 36
	gC = *(*int32)(unsafe.Add(a, uint32(kp+bj<<(uint(ko)%32))))
	if gC == -1 {
		bk = bj
		bl = H
		ay = ko
		bm = gC
		goto g
	}
	gE = gC
	gF = kp + gA<<2
	goto fQ
fE:
	m.StepsLeft = b - 1
	th = Fn7615(m, dq, dr, dp)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		ky = dp
		kz = dq
		kA = gG
		kB = dr
		kC = 0
		goto O
	}
	ks = th
	goto fF
fG:
	kD = ay
	goto N
fI:
	tl = *(*int32)(unsafe.Add(a, _consts[4]))
	gH = tl
	goto fJ
fK:
	m.StepsLeft = b - 1
	Fn3987(m, gH, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	kx = 1
	tn = m.G1
	if tn == kx {
		ky = gH
		kz = ku
		kA = kv
		kB = kw
		kC = kx
		goto O
	}
	goto fL
fM:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	gI = 0
	tA = m.G1
	if tA == 2 {
		goto fR
	}
	af = 7
	I = z
	kE = gI
	kF = gI
fS:
	tJ = m.G1
	if tJ == 2 {
		goto fT
	}
	gJ = gI
fU:
	tQ = m.G1
	if tQ == 0 {
		goto fV
	}
	bn = kE
	az = kF
fW:
	tR = m.G1
	if tR == 0 {
		goto fX
	}
	du = af
	dv = I
	gQ = bn
	dw = az
fY:
	tY = m.G1
	kK = 0
	if base.B2i32(tY == kK)|base.B2i32(gJ == kK) != 0 {
		goto fZ
	}
	kL = gQ
f0:
	bp = du
	bq = dv
	aA = kL
	br = dw
h:
	t1 = m.G1
	if t1 == 0 {
		goto f1
	}
	kM = bp
	kN = bq
	kO = aA
	kP = br
f2:
	t2 = m.G1
	if t2 == 0 {
		goto f3
	}
	gR = kM
f4:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(gJ == 1) != 0 {
		goto f5
	}
f6:
	t6 = m.G1
	if t6 == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ug = m.G1
	if ug == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = t
		l = B
		n = A
		o = r
		p = s
		q = 12
		goto a
	}
	u = kW
	goto bK
fR:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 16
	tE = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(tE)))
	tF = *(*int32)(unsafe.Add(a, uint32(dt)))
	tG = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	tH = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	tI = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	af = tF
	I = tI
	kE = tG
	kF = tH
	goto fS
Q:
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = kV
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub + 4
	uc = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = kR
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = kT
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = kU
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 16
	kW = 0
	goto P
fT:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	gJ = tP
	goto fU
fV:
	kG = 2
	bn = kG
	az = base.B2i32(I == kG)
	goto fW
fX:
	if az != 0 {
		bp = af
		bq = I
		aA = bn
		br = az
		goto h
	}
	tS = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if tS == 0 {
		kM = af
		kN = I
		kO = bn
		kP = az
		goto f2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if gK <= af {
		bp = af
		bq = I
		aA = bn
		br = az
		goto h
	}
	if af < 0 {
		goto f8
	}
	bo = af
f9:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if tT&32 == 0 {
		goto ga
	}
	kJ = 2
	tU = *(*int32)(unsafe.Add(a, uint32(I+44)))
	gN = *(*int32)(unsafe.Add(a, uint32(tU+bo<<(uint(kJ)%32))))
	if gN == -1 {
		bp = bo
		bq = I
		aA = kJ
		br = gN
		goto h
	}
	tV = *(*int32)(unsafe.Add(a, uint32(I+48)))
	gO = gN
	gP = tV
gb:
	tW = *(*int32)(unsafe.Add(a, uint32(I+12)))
	tX = *(*int32)(unsafe.Add(a, uint32(gP+bo<<2)))
	du = tX - gO
	dv = tW
	gQ = gP
	dw = gO
	goto fY
f8:
	gL = af + gK
	if gL <= 0 {
		bp = gL
		bq = I
		aA = bn
		br = az
		goto h
	}
	bo = gL
	goto f9
ga:
	kH = 2
	kI = I + 36
	gM = *(*int32)(unsafe.Add(a, uint32(kI+bo<<(uint(kH)%32))))
	if gM == -1 {
		bp = bo
		bq = I
		aA = kH
		br = gM
		goto h
	}
	gO = gM
	gP = kI + gK<<2
	goto gb
fZ:
	m.StepsLeft = b - 1
	tZ = Fn7615(m, dv, dw, du)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		kR = du
		kS = dv
		kT = gQ
		kU = dw
		kV = 0
		goto Q
	}
	kL = tZ
	goto f0
f1:
	kW = aA
	goto P
f3:
	t3 = *(*int32)(unsafe.Add(a, _consts[4]))
	gR = t3
	goto f4
f5:
	m.StepsLeft = b - 1
	Fn3987(m, gR, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	kQ = 1
	t5 = m.G1
	if t5 == kQ {
		kR = gR
		kS = kN
		kT = kO
		kU = kP
		kV = kQ
		goto Q
	}
	goto f6
f7:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	gS = 0
	ui = m.G1
	if ui == 2 {
		goto gc
	}
	ag = 8
	J = z
	kX = gS
	kY = gS
gd:
	ur = m.G1
	if ur == 2 {
		goto ge
	}
	gT = gS
gf:
	uy = m.G1
	if uy == 0 {
		goto gg
	}
	bs = kX
	aB = kY
gh:
	uz = m.G1
	if uz == 0 {
		goto gi
	}
	dz = ag
	dA = J
	g0 = bs
	dB = aB
gj:
	uG = m.G1
	k3 = 0
	if base.B2i32(uG == k3)|base.B2i32(gT == k3) != 0 {
		goto gk
	}
	k4 = g0
gl:
	bu = dz
	bv = dA
	aC = k4
	bw = dB
i:
	uJ = m.G1
	if uJ == 0 {
		goto gm
	}
	k5 = bu
	k6 = bv
	k7 = aC
	k8 = bw
gn:
	uK = m.G1
	if uK == 0 {
		goto gp
	}
	g1 = k5
gq:
	uM = m.G1
	if base.B2i32(uM == 0)|base.B2i32(gT == 1) != 0 {
		goto gr
	}
gs:
	uO = m.G1
	if uO == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	uY = m.G1
	if uY == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = t
		l = u
		n = A
		o = r
		p = s
		q = 13
		goto a
	}
	v = lf
	goto bM
gc:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 16
	um = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(um)))
	un = *(*int32)(unsafe.Add(a, uint32(dy)))
	uo = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	up = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	uq = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	ag = un
	J = uq
	kX = uo
	kY = up
	goto gd
S:
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = le
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 4
	uU = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = la
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = lc
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = ld
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 16
	lf = 0
	goto R
ge:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 4
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	gT = ux
	goto gf
gg:
	kZ = 2
	bs = kZ
	aB = base.B2i32(J == kZ)
	goto gh
gi:
	if aB != 0 {
		bu = ag
		bv = J
		aC = bs
		bw = aB
		goto i
	}
	uA = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if uA == 0 {
		k5 = ag
		k6 = J
		k7 = bs
		k8 = aB
		goto gn
	}
	gU = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if gU <= ag {
		bu = ag
		bv = J
		aC = bs
		bw = aB
		goto i
	}
	if ag < 0 {
		goto gu
	}
	bt = ag
gv:
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if uB&32 == 0 {
		goto gw
	}
	k2 = 2
	uC = *(*int32)(unsafe.Add(a, uint32(J+44)))
	gX = *(*int32)(unsafe.Add(a, uint32(uC+bt<<(uint(k2)%32))))
	if gX == -1 {
		bu = bt
		bv = J
		aC = k2
		bw = gX
		goto i
	}
	uD = *(*int32)(unsafe.Add(a, uint32(J+48)))
	gY = gX
	gZ = uD
gx:
	uE = *(*int32)(unsafe.Add(a, uint32(J+12)))
	uF = *(*int32)(unsafe.Add(a, uint32(gZ+bt<<2)))
	dz = uF - gY
	dA = uE
	g0 = gZ
	dB = gY
	goto gj
gu:
	gV = ag + gU
	if gV <= 0 {
		bu = gV
		bv = J
		aC = bs
		bw = aB
		goto i
	}
	bt = gV
	goto gv
gw:
	k0 = 2
	k1 = J + 36
	gW = *(*int32)(unsafe.Add(a, uint32(k1+bt<<(uint(k0)%32))))
	if gW == -1 {
		bu = bt
		bv = J
		aC = k0
		bw = gW
		goto i
	}
	gY = gW
	gZ = k1 + gU<<2
	goto gx
gk:
	m.StepsLeft = b - 1
	uH = Fn7615(m, dA, dB, dz)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		la = dz
		lb = dA
		lc = g0
		ld = dB
		le = 0
		goto S
	}
	k4 = uH
	goto gl
gm:
	lf = aC
	goto R
gp:
	uL = *(*int32)(unsafe.Add(a, _consts[4]))
	g1 = uL
	goto gq
gr:
	m.StepsLeft = b - 1
	Fn3987(m, g1, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	k9 = 1
	uN = m.G1
	if uN == k9 {
		la = g1
		lb = k6
		lc = k7
		ld = k8
		le = k9
		goto S
	}
	goto gs
gt:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	g2 = 0
	u0 = m.G1
	if u0 == 2 {
		goto gy
	}
	ah = 9
	K = z
	lg = g2
	lh = g2
gz:
	u9 = m.G1
	if u9 == 2 {
		goto gA
	}
	g3 = g2
gB:
	vg = m.G1
	if vg == 0 {
		goto gC
	}
	bx = lg
	aD = lh
gD:
	vh = m.G1
	if vh == 0 {
		goto gE
	}
	dE = ah
	dF = K
	ha = bx
	dG = aD
gF:
	vo = m.G1
	lm = 0
	if base.B2i32(vo == lm)|base.B2i32(g3 == lm) != 0 {
		goto gG
	}
	ln = ha
gH:
	bz = dE
	bA = dF
	aE = ln
	bB = dG
j:
	vr = m.G1
	if vr == 0 {
		goto gI
	}
	lo = bz
	lp = bA
	lq = aE
	lr = bB
gJ:
	vs = m.G1
	if vs == 0 {
		goto gK
	}
	hb = lo
gL:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(g3 == 1) != 0 {
		goto gM
	}
gN:
	vw = m.G1
	if vw == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	vG = m.G1
	if vG == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 14
		goto a
	}
	x = ly
	goto bO
gy:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 16
	u4 = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(u4)))
	u5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	u6 = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	u8 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	ah = u5
	K = u8
	lg = u6
	lh = u7
	goto gz
U:
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = lx
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 4
	vC = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = lt
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = lu
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = lw
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 16
	ly = 0
	goto T
gA:
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(va))) = vc - 4
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	g3 = vf
	goto gB
gC:
	li = 2
	bx = li
	aD = base.B2i32(K == li)
	goto gD
gE:
	if aD != 0 {
		bz = ah
		bA = K
		aE = bx
		bB = aD
		goto j
	}
	vi = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if vi == 0 {
		lo = ah
		lp = K
		lq = bx
		lr = aD
		goto gJ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if g4 <= ah {
		bz = ah
		bA = K
		aE = bx
		bB = aD
		goto j
	}
	if ah < 0 {
		goto gP
	}
	by = ah
gQ:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if vj&32 == 0 {
		goto gR
	}
	ll = 2
	vk = *(*int32)(unsafe.Add(a, uint32(K+44)))
	g7 = *(*int32)(unsafe.Add(a, uint32(vk+by<<(uint(ll)%32))))
	if g7 == -1 {
		bz = by
		bA = K
		aE = ll
		bB = g7
		goto j
	}
	vl = *(*int32)(unsafe.Add(a, uint32(K+48)))
	g8 = g7
	g9 = vl
gS:
	vm = *(*int32)(unsafe.Add(a, uint32(K+12)))
	vn = *(*int32)(unsafe.Add(a, uint32(g9+by<<2)))
	dE = vn - g8
	dF = vm
	ha = g9
	dG = g8
	goto gF
gP:
	g5 = ah + g4
	if g5 <= 0 {
		bz = g5
		bA = K
		aE = bx
		bB = aD
		goto j
	}
	by = g5
	goto gQ
gR:
	lj = 2
	lk = K + 36
	g6 = *(*int32)(unsafe.Add(a, uint32(lk+by<<(uint(lj)%32))))
	if g6 == -1 {
		bz = by
		bA = K
		aE = lj
		bB = g6
		goto j
	}
	g8 = g6
	g9 = lk + g4<<2
	goto gS
gG:
	m.StepsLeft = b - 1
	vp = Fn7615(m, dF, dG, dE)
	a = m.M
	b = m.StepsLeft
	vq = m.G1
	if vq == 1 {
		lt = dE
		lu = dF
		lv = ha
		lw = dG
		lx = 0
		goto U
	}
	ln = vp
	goto gH
gI:
	ly = aE
	goto T
gK:
	vt = *(*int32)(unsafe.Add(a, _consts[4]))
	hb = vt
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn3987(m, hb, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	ls = 1
	vv = m.G1
	if vv == ls {
		lt = hb
		lu = lp
		lv = lq
		lw = lr
		lx = ls
		goto U
	}
	goto gN
gO:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	if R == 2 {
		goto V
	}
	lz = R + 16
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if vI&32 != 0 {
		goto gT
	}
	lA = lz
gU:
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	switch vK - 72 {
	case 0, 32:
		goto V
	default:
	case 5, 37:
		bC = 3735
		goto k
	case 10, 42:
		goto gV
	case 11, 43:
		goto gW
	case 12, 44:
		goto gX
	}
	bC = 1
k:
	vL = *(*int32)(unsafe.Add(a, _consts[5]))
	bD = bC
	b8 = vL
	goto bQ
gV:
	bC = 4037
	goto k
V:
	bC = 3977
	goto k
gT:
	vJ = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = vJ
	goto gU
gW:
	bC = 3851
	goto k
gX:
	bC = 3823
	goto k
bR:
	lB = vM
	goto bS
bT:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(d == 15) != 0 {
		goto gY
	}
	hc = b8
gZ:
	vQ = m.G1
	if vQ == 0 {
		goto g0
	}
g1:
	hd = hc
	goto bU
gY:
	m.StepsLeft = b - 1
	vO = Fn7933(m, 16831847, 4)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		e = bD
		f = b8
		g = x
		h = c
		i = w
		j = U
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 15
		goto a
	}
	hc = vO
	goto gZ
g0:
	*(*int32)(unsafe.Add(a, _consts[5])) = hc
	goto g1
bV:
	m.StepsLeft = b - 1
	vS = Fn7939(m, hd)
	a = m.M
	b = m.StepsLeft
	ak = vS
	goto bW
bX:
	b9 = 0
	vU = m.G1
	if vU == 2 {
		goto g2
	}
	he = U
	bF = 10
	dI = b9
	lC = b9
	dJ = b9
	dK = b9
g3:
	v5 = m.G1
	if v5 == 2 {
		goto g4
	}
	ca = b9
g5:
	wc = m.G1
	if wc == 0 {
		goto g6
	}
	dM = he
	aF = lC
g7:
	we = m.G1
	lD = 0
	if base.B2i32(we == lD)|base.B2i32(ca == lD) != 0 {
		goto g8
	}
	lE = dM
g9:
	wh = m.G1
	if wh == 0 {
		goto ha
	}
	dN = lE
hb:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(ca == 1) != 0 {
		goto hc
	}
hd:
	wl = m.G1
	if wl == 0 {
		goto he
	}
	dO = dN
	dP = dJ
	dQ = dK
hf:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(ca == 2) != 0 {
		goto hg
	}
	cb = dO
hh:
	ws = m.G1
	if ws != 0 {
		goto hi
	}
	hg = base.B2i32(dI == 0)
hj:
	wt = m.G1
	if wt == 0 {
		goto hk
	}
	dR = cb
hl:
	wv = m.G1
	if base.B2i32(wv == 0)|base.B2i32(ca == 3) != 0 {
		goto hm
	}
hn:
	wx = m.G1
	if wx == 0 {
		goto ho
	}
	dS = dR
W:
	wy = m.G1
	if wy == 0 {
		goto hp
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	wI = m.G1
	if wI == 1 {
		e = bD
		f = ak
		g = x
		h = c
		i = w
		j = U
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 16
		goto a
	}
	y = lK
	goto bY
g2:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 24
	vY = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(vY)))
	vZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	v0 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	v2 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	v3 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	v4 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	he = vZ
	bF = v4
	dI = v0
	lC = v1
	dJ = v2
	dK = v3
	goto g3
n:
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = dX
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 4
	wE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dT
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = dW
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 24
	lK = 0
	goto X
g4:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 4
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	ca = wb
	goto g5
g6:
	wd = m.G0
	dL = wd - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = he
	dM = dL + 12
	aF = dL
	goto g7
g8:
	m.StepsLeft = b - 1
	wf = Fn7600(m, dM)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == 1 {
		dT = dM
		dU = bF
		dV = dJ
		dW = dK
		dX = 0
		goto n
	}
	lE = wf
	goto g9
ha:
	wi = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	dN = wi
	goto hb
hc:
	m.StepsLeft = b - 1
	Fn7604(m, dN)
	a = m.M
	b = m.StepsLeft
	lF = 1
	wk = m.G1
	if wk == lF {
		dT = dN
		dU = bF
		dV = dJ
		dW = dK
		dX = lF
		goto n
	}
	goto hd
he:
	hf = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	lG = hf + 16
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+1)))
	if wm&32 != 0 {
		goto hq
	}
	lH = lG
hr:
	if dI != 0 {
		goto hs
	}
	lI = aF + 8
ht:
	wo = *(*int32)(unsafe.Add(a, uint32(hf+12)))
	dO = wo
	dP = lH
	dQ = lI
	goto hf
hq:
	wn = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = wn
	goto hr
hs:
	lI = 0
	goto ht
hg:
	m.StepsLeft = b - 1
	wq = Fn3275(m, dP, dO, dQ, 0, bF, 7)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		dT = dO
		dU = bF
		dV = dP
		dW = dQ
		dX = 2
		goto n
	}
	cb = wq
	goto hh
hi:
	hg = bF
	goto hj
hk:
	if hg != 0 {
		dS = cb
		goto W
	}
	if cb != 2 {
		dS = cb
		goto W
	}
	wu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	dR = wu
	goto hl
hm:
	m.StepsLeft = b - 1
	Fn3280(m, dR)
	a = m.M
	b = m.StepsLeft
	ww = m.G1
	if ww == 1 {
		dT = dR
		dU = hg
		dV = dP
		dW = dQ
		dX = 3
		goto n
	}
	goto hn
ho:
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	m.G0 = aF + 16
	if dS == 2 {
		goto hu
	}
	lJ = dS
hv:
	lK = lJ
	goto X
hu:
	lJ = 1
	goto hv
bZ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	goto b0
b1:
	lL = 1
	m.StepsLeft = b - 1
	wL = Fn8619(m, y, 43, lL, Y)
	a = m.M
	b = m.StepsLeft
	wM = m.G1
	if wM == lL {
		e = bD
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 17
		goto a
	}
	dY = wL
	goto b2
b3:
	m.StepsLeft = b - 1
	wO = Fn4769(m, c, ak, dY)
	a = m.M
	b = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		e = dY
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 18
		goto a
	}
	lM = wO
	goto b4
b5:
	wR = *(*int32)(unsafe.Add(a, _consts[6]))
	cc = wR
	goto b6
b7:
	lN = wS
	goto b8
b9:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(d == 19) != 0 {
		goto hw
	}
	hh = cc
hx:
	wW = m.G1
	if wW == 0 {
		goto hy
	}
hz:
	hi = hh
	goto ca
hw:
	m.StepsLeft = b - 1
	wU = Fn7933(m, 16837858, 3)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == 1 {
		e = cc
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 19
		goto a
	}
	hh = wU
	goto hx
hy:
	*(*int32)(unsafe.Add(a, _consts[6])) = hh
	goto hz
cb:
	m.StepsLeft = b - 1
	wY = Fn7939(m, hi)
	a = m.M
	b = m.StepsLeft
	cd = wY
	goto cc
cd:
	ce = 0
	w0 = m.G1
	if w0 == 2 {
		goto hA
	}
	hj = r
	bI = 10
	dZ = ce
	lO = ce
	d0 = ce
	d1 = ce
hB:
	xb = m.G1
	if xb == 2 {
		goto hC
	}
	cf = ce
hD:
	xi = m.G1
	if xi == 0 {
		goto hE
	}
	d3 = hj
	aG = lO
hF:
	xk = m.G1
	lP = 0
	if base.B2i32(xk == lP)|base.B2i32(cf == lP) != 0 {
		goto hG
	}
	lQ = d3
hH:
	xn = m.G1
	if xn == 0 {
		goto hI
	}
	d4 = lQ
hJ:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(cf == 1) != 0 {
		goto hK
	}
hL:
	xr = m.G1
	if xr == 0 {
		goto hM
	}
	d5 = d4
	d6 = d0
	d7 = d1
hN:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(cf == 2) != 0 {
		goto hO
	}
	cg = d5
hP:
	xy = m.G1
	if xy != 0 {
		goto hQ
	}
	hl = base.B2i32(dZ == 0)
hR:
	xz = m.G1
	if xz == 0 {
		goto hS
	}
	d8 = cg
hT:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(cf == 3) != 0 {
		goto hU
	}
hV:
	xD = m.G1
	if xD == 0 {
		goto hW
	}
	d9 = d8
Y:
	xE = m.G1
	if xE == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	xO = m.G1
	if xO == 1 {
		e = cd
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 20
		goto a
	}
	bK = lW
	goto ce
hA:
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 - 24
	w4 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(w4)))
	w5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	w6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	w7 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	w8 = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	w9 = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	xa = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hj = w5
	bI = xa
	dZ = w6
	lO = w7
	d0 = w8
	d1 = w9
	goto hB
o:
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = ee
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ + 4
	xK = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = ed
	xL = m.G2
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = xN + 24
	lW = 0
	goto Z
hC:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 4
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	cf = xh
	goto hD
hE:
	xj = m.G0
	d2 = xj - 16
	m.G0 = d2
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = hj
	d3 = d2 + 12
	aG = d2
	goto hF
hG:
	m.StepsLeft = b - 1
	xl = Fn7600(m, d3)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		ea = d3
		eb = bI
		ec = d0
		ed = d1
		ee = 0
		goto o
	}
	lQ = xl
	goto hH
hI:
	xo = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	d4 = xo
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn7604(m, d4)
	a = m.M
	b = m.StepsLeft
	lR = 1
	xq = m.G1
	if xq == lR {
		ea = d4
		eb = bI
		ec = d0
		ed = d1
		ee = lR
		goto o
	}
	goto hL
hM:
	hk = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	lS = hk + 16
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+1)))
	if xs&32 != 0 {
		goto hY
	}
	lT = lS
hZ:
	if dZ != 0 {
		goto h0
	}
	lU = aG + 8
h1:
	xu = *(*int32)(unsafe.Add(a, uint32(hk+12)))
	d5 = xu
	d6 = lT
	d7 = lU
	goto hN
hY:
	xt = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = xt
	goto hZ
h0:
	lU = 0
	goto h1
hO:
	m.StepsLeft = b - 1
	xw = Fn3275(m, d6, d5, d7, 0, bI, 7)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		ea = d5
		eb = bI
		ec = d6
		ed = d7
		ee = 2
		goto o
	}
	cg = xw
	goto hP
hQ:
	hl = bI
	goto hR
hS:
	if hl != 0 {
		d9 = cg
		goto Y
	}
	if cg != 2 {
		d9 = cg
		goto Y
	}
	xA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	d8 = xA
	goto hT
hU:
	m.StepsLeft = b - 1
	Fn3280(m, d8)
	a = m.M
	b = m.StepsLeft
	xC = m.G1
	if xC == 1 {
		ea = d8
		eb = hl
		ec = d6
		ed = d7
		ee = 3
		goto o
	}
	goto hV
hW:
	base.Wasm_trap_unreachable()
	for {
	}
hX:
	m.G0 = aG + 16
	if d9 == 2 {
		goto h2
	}
	lV = d9
h3:
	lW = lV
	goto Z
h2:
	lV = 1
	goto h3
cf:
	m.StepsLeft = b - 1
	xQ = Fn4769(m, c, cd, bK)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == 1 {
		e = cd
		f = bK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 21
		goto a
	}
	lX = xQ
	goto cg
ch:
	xT = *(*int32)(unsafe.Add(a, _consts[7]))
	ch = xT
	goto ci
cj:
	lY = xU
	goto ck
cl:
	xV = m.G1
	if base.B2i32(xV == 0)|base.B2i32(d == 22) != 0 {
		goto h4
	}
	hm = ch
h5:
	xY = m.G1
	if xY == 0 {
		goto h6
	}
h7:
	hn = hm
	goto cm
h4:
	m.StepsLeft = b - 1
	xW = Fn7933(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		e = ch
		f = bK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 22
		goto a
	}
	hm = xW
	goto h5
h6:
	*(*int32)(unsafe.Add(a, _consts[7])) = hm
	goto h7
cn:
	m.StepsLeft = b - 1
	x0 = Fn7939(m, hn)
	a = m.M
	b = m.StepsLeft
	ci = x0
	goto co
cp:
	cj = 0
	x2 = m.G1
	if x2 == 2 {
		goto h8
	}
	ho = s
	bM = 10
	ef = cj
	lZ = cj
	eg = cj
	eh = cj
h9:
	yd = m.G1
	if yd == 2 {
		goto ia
	}
	ck = cj
ib:
	yk = m.G1
	if yk == 0 {
		goto ic
	}
	ej = ho
	aH = lZ
id:
	ym = m.G1
	l1 = 0
	if base.B2i32(ym == l1)|base.B2i32(ck == l1) != 0 {
		goto ie
	}
	l2 = ej
ig:
	yp = m.G1
	if yp == 0 {
		goto ih
	}
	ek = l2
ii:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(ck == 1) != 0 {
		goto ij
	}
ik:
	yt = m.G1
	if yt == 0 {
		goto il
	}
	el = ek
	em = eg
	en = eh
im:
	yx = m.G1
	if base.B2i32(yx == 0)|base.B2i32(ck == 2) != 0 {
		goto in
	}
	cl = el
io:
	yA = m.G1
	if yA != 0 {
		goto ip
	}
	hq = base.B2i32(ef == 0)
iq:
	yB = m.G1
	if yB == 0 {
		goto ir
	}
	eo = cl
is:
	yD = m.G1
	if base.B2i32(yD == 0)|base.B2i32(ck == 3) != 0 {
		goto it
	}
iu:
	yF = m.G1
	if yF == 0 {
		goto iv
	}
	ep = eo
aa:
	yG = m.G1
	if yG == 0 {
		goto iw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	yQ = m.G1
	if yQ == 1 {
		e = ci
		f = bK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 23
		goto a
	}
	aI = l8
	goto cq
h8:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 24
	x6 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(x6)))
	x7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	x8 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	x9 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ya = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	yb = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	yc = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ho = x7
	bM = yc
	ef = x8
	lZ = x9
	eg = ya
	eh = yb
	goto h9
p:
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = eu
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL + 4
	yM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eq
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = es
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = et
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 24
	l8 = 0
	goto ab
ia:
	ye = m.G2
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = yg - 4
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	ck = yj
	goto ib
ic:
	yl = m.G0
	ei = yl - 16
	m.G0 = ei
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = ho
	ej = ei + 12
	aH = ei
	goto id
ie:
	m.StepsLeft = b - 1
	yn = Fn7600(m, ej)
	a = m.M
	b = m.StepsLeft
	yo = m.G1
	if yo == 1 {
		eq = ej
		er = bM
		es = eg
		et = eh
		eu = 0
		goto p
	}
	l2 = yn
	goto ig
ih:
	yq = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ek = yq
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn7604(m, ek)
	a = m.M
	b = m.StepsLeft
	l3 = 1
	ys = m.G1
	if ys == l3 {
		eq = ek
		er = bM
		es = eg
		et = eh
		eu = l3
		goto p
	}
	goto ik
il:
	hp = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	l4 = hp + 16
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+1)))
	if yu&32 != 0 {
		goto ix
	}
	l5 = l4
iy:
	if ef != 0 {
		goto iz
	}
	l6 = aH + 8
iA:
	yw = *(*int32)(unsafe.Add(a, uint32(hp+12)))
	el = yw
	em = l5
	en = l6
	goto im
ix:
	yv = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = yv
	goto iy
iz:
	l6 = 0
	goto iA
in:
	m.StepsLeft = b - 1
	yy = Fn3275(m, em, el, en, 0, bM, 7)
	a = m.M
	b = m.StepsLeft
	yz = m.G1
	if yz == 1 {
		eq = el
		er = bM
		es = em
		et = en
		eu = 2
		goto p
	}
	cl = yy
	goto io
ip:
	hq = bM
	goto iq
ir:
	if hq != 0 {
		ep = cl
		goto aa
	}
	if cl != 2 {
		ep = cl
		goto aa
	}
	yC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	eo = yC
	goto is
it:
	m.StepsLeft = b - 1
	Fn3280(m, eo)
	a = m.M
	b = m.StepsLeft
	yE = m.G1
	if yE == 1 {
		eq = eo
		er = hq
		es = em
		et = en
		eu = 3
		goto p
	}
	goto iu
iv:
	base.Wasm_trap_unreachable()
	for {
	}
iw:
	m.G0 = aH + 16
	if ep == 2 {
		goto iB
	}
	l7 = ep
iC:
	l8 = l7
	goto ab
iB:
	l7 = 1
	goto iC
cr:
	m.StepsLeft = b - 1
	yS = Fn4769(m, c, ci, aI)
	a = m.M
	b = m.StepsLeft
	yT = m.G1
	if yT == 1 {
		e = ci
		f = aI
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 24
		goto a
	}
	l9 = yS
	goto cs
ct:
	ev = l9
	goto cu
cv:
	if ev != 0 {
		hG = ev
		bX = aI
		goto C
	}
	yW = *(*int32)(unsafe.Add(a, _consts[8]))
	cm = yW
	goto cw
cx:
	ma = yX
	goto cy
cz:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(d == 25) != 0 {
		goto iD
	}
	hr = cm
iE:
	y1 = m.G1
	if y1 == 0 {
		goto iF
	}
iG:
	hs = hr
	goto cA
iD:
	m.StepsLeft = b - 1
	yZ = Fn7933(m, 16820163, 4)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == 1 {
		e = cm
		f = aI
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 25
		goto a
	}
	hr = yZ
	goto iE
iF:
	*(*int32)(unsafe.Add(a, _consts[8])) = hr
	goto iG
cB:
	m.StepsLeft = b - 1
	y3 = Fn7939(m, hs)
	a = m.M
	b = m.StepsLeft
	cn = y3
	goto cC
cD:
	co = 0
	y5 = m.G1
	if y5 == 2 {
		goto iH
	}
	ht = w
	bP = 10
	ew = co
	mb = co
	ex = co
	ey = co
iI:
	zg = m.G1
	if zg == 2 {
		goto iJ
	}
	cp = co
iK:
	zn = m.G1
	if zn == 0 {
		goto iL
	}
	eA = ht
	aJ = mb
iM:
	zp = m.G1
	mc = 0
	if base.B2i32(zp == mc)|base.B2i32(cp == mc) != 0 {
		goto iN
	}
	md = eA
iO:
	zs = m.G1
	if zs == 0 {
		goto iP
	}
	eB = md
iQ:
	zu = m.G1
	if base.B2i32(zu == 0)|base.B2i32(cp == 1) != 0 {
		goto iR
	}
iS:
	zw = m.G1
	if zw == 0 {
		goto iT
	}
	eC = eB
	eD = ex
	eE = ey
iU:
	zA = m.G1
	if base.B2i32(zA == 0)|base.B2i32(cp == 2) != 0 {
		goto iV
	}
	cq = eC
iW:
	zD = m.G1
	if zD != 0 {
		goto iX
	}
	hv = base.B2i32(ew == 0)
iY:
	zE = m.G1
	if zE == 0 {
		goto iZ
	}
	eF = cq
i0:
	zG = m.G1
	if base.B2i32(zG == 0)|base.B2i32(cp == 3) != 0 {
		goto i1
	}
i2:
	zI = m.G1
	if zI == 0 {
		goto i3
	}
	eG = eF
ac:
	zJ = m.G1
	if zJ == 0 {
		goto i4
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	zT = m.G1
	if zT == 1 {
		e = cn
		f = aI
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 26
		goto a
	}
	aK = mj
	goto cE
iH:
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 - 24
	y9 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(y9)))
	za = *(*int32)(unsafe.Add(a, uint32(bO)))
	zb = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	zc = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	zd = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	ze = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	zf = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ht = za
	bP = zf
	ew = zb
	mb = zc
	ex = zd
	ey = ze
	goto iI
q:
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = eL
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO + 4
	zP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eH
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = eJ
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = eK
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 24
	mj = 0
	goto ad
iJ:
	zh = m.G2
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = zj - 4
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	cp = zm
	goto iK
iL:
	zo = m.G0
	ez = zo - 16
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = ht
	eA = ez + 12
	aJ = ez
	goto iM
iN:
	m.StepsLeft = b - 1
	zq = Fn7600(m, eA)
	a = m.M
	b = m.StepsLeft
	zr = m.G1
	if zr == 1 {
		eH = eA
		eI = bP
		eJ = ex
		eK = ey
		eL = 0
		goto q
	}
	md = zq
	goto iO
iP:
	zt = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	eB = zt
	goto iQ
iR:
	m.StepsLeft = b - 1
	Fn7604(m, eB)
	a = m.M
	b = m.StepsLeft
	me = 1
	zv = m.G1
	if zv == me {
		eH = eB
		eI = bP
		eJ = ex
		eK = ey
		eL = me
		goto q
	}
	goto iS
iT:
	hu = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	mf = hu + 16
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+1)))
	if zx&32 != 0 {
		goto i5
	}
	mg = mf
i6:
	if ew != 0 {
		goto i7
	}
	mh = aJ + 8
i8:
	zz = *(*int32)(unsafe.Add(a, uint32(hu+12)))
	eC = zz
	eD = mg
	eE = mh
	goto iU
i5:
	zy = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = zy
	goto i6
i7:
	mh = 0
	goto i8
iV:
	m.StepsLeft = b - 1
	zB = Fn3275(m, eD, eC, eE, 0, bP, 7)
	a = m.M
	b = m.StepsLeft
	zC = m.G1
	if zC == 1 {
		eH = eC
		eI = bP
		eJ = eD
		eK = eE
		eL = 2
		goto q
	}
	cq = zB
	goto iW
iX:
	hv = bP
	goto iY
iZ:
	if hv != 0 {
		eG = cq
		goto ac
	}
	if cq != 2 {
		eG = cq
		goto ac
	}
	zF = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	eF = zF
	goto i0
i1:
	m.StepsLeft = b - 1
	Fn3280(m, eF)
	a = m.M
	b = m.StepsLeft
	zH = m.G1
	if zH == 1 {
		eH = eF
		eI = hv
		eJ = eD
		eK = eE
		eL = 3
		goto q
	}
	goto i2
i3:
	base.Wasm_trap_unreachable()
	for {
	}
i4:
	m.G0 = aJ + 16
	if eG == 2 {
		goto i9
	}
	mi = eG
ja:
	mj = mi
	goto ad
i9:
	mi = 1
	goto ja
cF:
	m.StepsLeft = b - 1
	zV = Fn4769(m, c, cn, aK)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		e = cn
		f = aK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 27
		goto a
	}
	mk = zV
	goto cG
cH:
	eM = mk
	goto cI
cJ:
	if eM != 0 {
		mw = eM
		cw = aK
		goto cV
	}
	zZ = *(*int32)(unsafe.Add(a, _consts[9]))
	cr = zZ
	goto cK
cL:
	ml = z0
	goto cM
cN:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(d == 28) != 0 {
		goto jb
	}
	hw = cr
jc:
	z4 = m.G1
	if z4 == 0 {
		goto jd
	}
je:
	hx = hw
	goto cO
jb:
	m.StepsLeft = b - 1
	z2 = Fn7933(m, 16844449, 3)
	a = m.M
	b = m.StepsLeft
	z3 = m.G1
	if z3 == 1 {
		e = cr
		f = aK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 28
		goto a
	}
	hw = z2
	goto jc
jd:
	*(*int32)(unsafe.Add(a, _consts[9])) = hw
	goto je
cP:
	m.StepsLeft = b - 1
	z6 = Fn7939(m, hx)
	a = m.M
	b = m.StepsLeft
	cs = z6
	goto cQ
cR:
	ct = 0
	z8 = m.G1
	if z8 == 2 {
		goto jf
	}
	hy = t
	bS = 10
	eN = ct
	mm = ct
	eO = ct
	eP = ct
jg:
	Aj = m.G1
	if Aj == 2 {
		goto jh
	}
	cu = ct
ji:
	Aq = m.G1
	if Aq == 0 {
		goto jj
	}
	eR = hy
	aL = mm
jk:
	As = m.G1
	mn = 0
	if base.B2i32(As == mn)|base.B2i32(cu == mn) != 0 {
		goto jl
	}
	mo = eR
jm:
	Av = m.G1
	if Av == 0 {
		goto jn
	}
	eS = mo
jo:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(cu == 1) != 0 {
		goto jp
	}
jq:
	Az = m.G1
	if Az == 0 {
		goto jr
	}
	eT = eS
	eU = eO
	eV = eP
js:
	AD = m.G1
	if base.B2i32(AD == 0)|base.B2i32(cu == 2) != 0 {
		goto jt
	}
	cv = eT
ju:
	AG = m.G1
	if AG != 0 {
		goto jv
	}
	hA = base.B2i32(eN == 0)
jw:
	AH = m.G1
	if AH == 0 {
		goto jx
	}
	eW = cv
jy:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(cu == 3) != 0 {
		goto jz
	}
jA:
	AL = m.G1
	if AL == 0 {
		goto jB
	}
	eX = eW
ae:
	AM = m.G1
	if AM == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	AW = m.G1
	if AW == 1 {
		e = cs
		f = aK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 29
		goto a
	}
	e3 = mu
	goto cS
jf:
	z9 = m.G2
	Aa = m.G2
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = Ab - 24
	Ac = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(Ac)))
	Ad = *(*int32)(unsafe.Add(a, uint32(bR)))
	Ae = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	Af = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Ag = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	Ah = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	Ai = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	hy = Ad
	bS = Ai
	eN = Ae
	mm = Af
	eO = Ag
	eP = Ah
	goto jg
r:
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = e2
	AP = m.G2
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AR + 4
	AS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = eY
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = e0
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = e1
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV + 24
	mu = 0
	goto af
jh:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 4
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	cu = Ap
	goto ji
jj:
	Ar = m.G0
	eQ = Ar - 16
	m.G0 = eQ
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = hy
	eR = eQ + 12
	aL = eQ
	goto jk
jl:
	m.StepsLeft = b - 1
	At = Fn7600(m, eR)
	a = m.M
	b = m.StepsLeft
	Au = m.G1
	if Au == 1 {
		eY = eR
		eZ = bS
		e0 = eO
		e1 = eP
		e2 = 0
		goto r
	}
	mo = At
	goto jm
jn:
	Aw = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	eS = Aw
	goto jo
jp:
	m.StepsLeft = b - 1
	Fn7604(m, eS)
	a = m.M
	b = m.StepsLeft
	mp = 1
	Ay = m.G1
	if Ay == mp {
		eY = eS
		eZ = bS
		e0 = eO
		e1 = eP
		e2 = mp
		goto r
	}
	goto jq
jr:
	hz = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	mq = hz + 16
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+1)))
	if AA&32 != 0 {
		goto jD
	}
	mr = mq
jE:
	if eN != 0 {
		goto jF
	}
	ms = aL + 8
jG:
	AC = *(*int32)(unsafe.Add(a, uint32(hz+12)))
	eT = AC
	eU = mr
	eV = ms
	goto js
jD:
	AB = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = AB
	goto jE
jF:
	ms = 0
	goto jG
jt:
	m.StepsLeft = b - 1
	AE = Fn3275(m, eU, eT, eV, 0, bS, 7)
	a = m.M
	b = m.StepsLeft
	AF = m.G1
	if AF == 1 {
		eY = eT
		eZ = bS
		e0 = eU
		e1 = eV
		e2 = 2
		goto r
	}
	cv = AE
	goto ju
jv:
	hA = bS
	goto jw
jx:
	if hA != 0 {
		eX = cv
		goto ae
	}
	if cv != 2 {
		eX = cv
		goto ae
	}
	AI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	eW = AI
	goto jy
jz:
	m.StepsLeft = b - 1
	Fn3280(m, eW)
	a = m.M
	b = m.StepsLeft
	AK = m.G1
	if AK == 1 {
		eY = eW
		eZ = hA
		e0 = eU
		e1 = eV
		e2 = 3
		goto r
	}
	goto jA
jB:
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	m.G0 = aL + 16
	if eX == 2 {
		goto jH
	}
	mt = eX
jI:
	mu = mt
	goto af
jH:
	mt = 1
	goto jI
cT:
	m.StepsLeft = b - 1
	AY = Fn4769(m, c, cs, e3)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		e = cs
		f = e3
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 30
		goto a
	}
	mv = AY
	goto cU
cW:
	A1 = base.B2i32(u == 2)
	if u == 2 {
		hG = A1
		bX = cw
		goto C
	}
	A2 = *(*int32)(unsafe.Add(a, _consts[10]))
	cx = A2
	goto cX
cY:
	mx = A3
	goto cZ
c0:
	A4 = m.G1
	if base.B2i32(A4 == 0)|base.B2i32(d == 31) != 0 {
		goto jJ
	}
	hB = cx
jK:
	A7 = m.G1
	if A7 == 0 {
		goto jL
	}
jM:
	hC = hB
	goto c1
jJ:
	m.StepsLeft = b - 1
	A5 = Fn7933(m, 16908135, 3)
	a = m.M
	b = m.StepsLeft
	A6 = m.G1
	if A6 == 1 {
		e = cx
		f = cw
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 31
		goto a
	}
	hB = A5
	goto jK
jL:
	*(*int32)(unsafe.Add(a, _consts[10])) = hB
	goto jM
c2:
	m.StepsLeft = b - 1
	A9 = Fn7939(m, hC)
	a = m.M
	b = m.StepsLeft
	cy = A9
	goto c3
c4:
	cz = 0
	Bb = m.G1
	if Bb == 2 {
		goto jN
	}
	hD = u
	bV = 10
	e4 = cz
	my = cz
	e5 = cz
	e6 = cz
jO:
	Bm = m.G1
	if Bm == 2 {
		goto jP
	}
	cA = cz
jQ:
	Bt = m.G1
	if Bt == 0 {
		goto jR
	}
	e8 = hD
	aM = my
jS:
	Bv = m.G1
	mz = 0
	if base.B2i32(Bv == mz)|base.B2i32(cA == mz) != 0 {
		goto jT
	}
	mA = e8
jU:
	By = m.G1
	if By == 0 {
		goto jV
	}
	e9 = mA
jW:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(cA == 1) != 0 {
		goto jX
	}
jY:
	BC = m.G1
	if BC == 0 {
		goto jZ
	}
	fa = e9
	fb = e5
	fc = e6
j0:
	BG = m.G1
	if base.B2i32(BG == 0)|base.B2i32(cA == 2) != 0 {
		goto j1
	}
	cB = fa
j2:
	BJ = m.G1
	if BJ != 0 {
		goto j3
	}
	hF = base.B2i32(e4 == 0)
j4:
	BK = m.G1
	if BK == 0 {
		goto j5
	}
	fd = cB
j6:
	BM = m.G1
	if base.B2i32(BM == 0)|base.B2i32(cA == 3) != 0 {
		goto j7
	}
j8:
	BO = m.G1
	if BO == 0 {
		goto j9
	}
	fe = fd
ag:
	BP = m.G1
	if BP == 0 {
		goto ka
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	BZ = m.G1
	if BZ == 1 {
		e = cy
		f = cw
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 32
		goto a
	}
	fk = mG
	goto c5
jN:
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be - 24
	Bf = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(Bf)))
	Bg = *(*int32)(unsafe.Add(a, uint32(bU)))
	Bh = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	Bi = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	Bj = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	Bk = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	Bl = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	hD = Bg
	bV = Bl
	e4 = Bh
	my = Bi
	e5 = Bj
	e6 = Bk
	goto jO
s:
	BQ = m.G2
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	*(*int32)(unsafe.Add(a, uint32(BR))) = fj
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU + 4
	BV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ff
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = fh
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = fi
	BW = m.G2
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BY + 24
	mG = 0
	goto ah
jP:
	Bn = m.G2
	Bo = m.G2
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	*(*int32)(unsafe.Add(a, uint32(Bn))) = Bp - 4
	Bq = m.G2
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	cA = Bs
	goto jQ
jR:
	Bu = m.G0
	e7 = Bu - 16
	m.G0 = e7
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = hD
	e8 = e7 + 12
	aM = e7
	goto jS
jT:
	m.StepsLeft = b - 1
	Bw = Fn7600(m, e8)
	a = m.M
	b = m.StepsLeft
	Bx = m.G1
	if Bx == 1 {
		ff = e8
		fg = bV
		fh = e5
		fi = e6
		fj = 0
		goto s
	}
	mA = Bw
	goto jU
jV:
	Bz = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	e9 = Bz
	goto jW
jX:
	m.StepsLeft = b - 1
	Fn7604(m, e9)
	a = m.M
	b = m.StepsLeft
	mB = 1
	BB = m.G1
	if BB == mB {
		ff = e9
		fg = bV
		fh = e5
		fi = e6
		fj = mB
		goto s
	}
	goto jY
jZ:
	hE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	mC = hE + 16
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+1)))
	if BD&32 != 0 {
		goto kb
	}
	mD = mC
kc:
	if e4 != 0 {
		goto kd
	}
	mE = aM + 8
ke:
	BF = *(*int32)(unsafe.Add(a, uint32(hE+12)))
	fa = BF
	fb = mD
	fc = mE
	goto j0
kb:
	BE = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = BE
	goto kc
kd:
	mE = 0
	goto ke
j1:
	m.StepsLeft = b - 1
	BH = Fn3275(m, fb, fa, fc, 0, bV, 7)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		ff = fa
		fg = bV
		fh = fb
		fi = fc
		fj = 2
		goto s
	}
	cB = BH
	goto j2
j3:
	hF = bV
	goto j4
j5:
	if hF != 0 {
		fe = cB
		goto ag
	}
	if cB != 2 {
		fe = cB
		goto ag
	}
	BL = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	fd = BL
	goto j6
j7:
	m.StepsLeft = b - 1
	Fn3280(m, fd)
	a = m.M
	b = m.StepsLeft
	BN = m.G1
	if BN == 1 {
		ff = fd
		fg = hF
		fh = fb
		fi = fc
		fj = 3
		goto s
	}
	goto j8
j9:
	base.Wasm_trap_unreachable()
	for {
	}
ka:
	m.G0 = aM + 16
	if fe == 2 {
		goto kf
	}
	mF = fe
kg:
	mG = mF
	goto ah
kf:
	mF = 1
	goto kg
c6:
	m.StepsLeft = b - 1
	B1 = Fn4769(m, c, cy, fk)
	a = m.M
	b = m.StepsLeft
	B2 = m.G1
	if B2 == 1 {
		e = cy
		f = fk
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 33
		goto a
	}
	mH = B1
	goto c7
c8:
	fl = hG
	goto c9
da:
	if fl != 0 {
		hN = fl
		b1 = bX
		goto dm
	}
	B5 = *(*int32)(unsafe.Add(a, _consts[11]))
	cC = B5
	goto db
dc:
	mI = B6
	goto dd
de:
	B7 = m.G1
	if base.B2i32(B7 == 0)|base.B2i32(d == 34) != 0 {
		goto kh
	}
	hH = cC
ki:
	Ca = m.G1
	if Ca == 0 {
		goto kj
	}
kk:
	hI = hH
	goto df
kh:
	m.StepsLeft = b - 1
	B8 = Fn7933(m, 16840736, 12)
	a = m.M
	b = m.StepsLeft
	B9 = m.G1
	if B9 == 1 {
		e = cC
		f = bX
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 34
		goto a
	}
	hH = B8
	goto ki
kj:
	*(*int32)(unsafe.Add(a, _consts[11])) = hH
	goto kk
dg:
	m.StepsLeft = b - 1
	Cc = Fn7939(m, hI)
	a = m.M
	b = m.StepsLeft
	cD = Cc
	goto dh
di:
	cE = 0
	Ce = m.G1
	if Ce == 2 {
		goto kl
	}
	bY = v
	hJ = cE
	mJ = cE
	hK = cE
	hL = cE
km:
	Co = m.G1
	if Co == 2 {
		goto kn
	}
	bZ = cE
ko:
	Cv = m.G1
	if Cv == 0 {
		goto kp
	}
	cG = mJ
kq:
	Cx = m.G1
	mL = 0
	if base.B2i32(Cx == mL)|base.B2i32(bZ == mL) != 0 {
		goto kr
	}
	b0 = hK
ks:
	CA = m.G1
	if CA == 0 {
		goto kt
	}
	cH = hJ
ku:
	CC = m.G1
	if cH != 0 {
		goto kv
	}
	mN = 1
kw:
	if mN != 0 {
		goto kx
	}
	cI = cH
ky:
	CH = m.G1
	if CH != 0 {
		goto kz
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	cJ = mP
	mQ = base.B2i32(mP+1073741824 < 0)
kA:
	CI = m.G1
	if mQ|CI == 0 {
		goto kB
	}
	CJ = m.G1
	if base.B2i32(CJ == 0)|base.B2i32(bZ == 2) != 0 {
		goto kC
	}
	mS = cJ
kD:
	fm = mS
kE:
	CM = m.G1
	if CM == 0 {
		goto kF
	}
kG:
	CN = m.G1
	if base.B2i32(CN == 0)|base.B2i32(bZ == 3) != 0 {
		goto kH
	}
	fn = fm
kI:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(bZ == 4) != 0 {
		goto kJ
	}
	mU = fn
kK:
	CT = m.G1
	if CT == 0 {
		goto kL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	C3 = m.G1
	if C3 == 1 {
		e = cD
		f = bX
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 35
		goto a
	}
	fo = mV
	goto dj
kl:
	Cf = m.G2
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = Ch - 20
	Ci = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Cj = *(*int32)(unsafe.Add(a, uint32(cF)))
	Ck = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	Cm = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	Cn = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	bY = Cj
	hJ = Cn
	mJ = Ck
	hK = Cl
	hL = Cm
	goto km
l:
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(CV))) = cN
	CW = m.G2
	CX = m.G2
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	*(*int32)(unsafe.Add(a, uint32(CW))) = CY + 4
	CZ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(CZ)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cK
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = hL
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 + 20
	mV = 0
	goto ai
kn:
	Cp = m.G2
	Cq = m.G2
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(Cp))) = Cr - 4
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	bZ = Cu
	goto ko
kp:
	Cw = m.G0
	mK = Cw - 16
	m.G0 = mK
	cG = mK
	goto kq
kr:
	mM = 0
	m.StepsLeft = b - 1
	Cy = Fn3281(m, bY, 10, mM)
	a = m.M
	b = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		cK = bY
		cL = hJ
		cM = hK
		cN = mM
		goto l
	}
	b0 = Cy
	goto ks
kt:
	CB = *(*int32)(unsafe.Add(a, _consts[12]))
	cH = CB
	goto ku
kv:
	mN = CC
	goto kw
kx:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(bZ == 1) != 0 {
		goto kM
	}
	hM = cH
kN:
	CG = m.G1
	if CG == 0 {
		goto kO
	}
kP:
	cI = hM
	goto ky
kM:
	m.StepsLeft = b - 1
	CE = Fn7933(m, 16957659, 2)
	a = m.M
	b = m.StepsLeft
	mO = 1
	CF = m.G1
	if CF == mO {
		cK = bY
		cL = cH
		cM = b0
		cN = mO
		goto l
	}
	hM = CE
	goto kN
kO:
	*(*int32)(unsafe.Add(a, _consts[12])) = hM
	goto kP
kz:
	cJ = bY
	mQ = hL
	goto kA
kB:
	mR = 1
	fm = cJ<<(uint(mR)%32) | mR
	goto kE
kC:
	m.StepsLeft = b - 1
	CK = Fn3263(m, cJ)
	a = m.M
	b = m.StepsLeft
	CL = m.G1
	if CL == 1 {
		cK = cJ
		cL = cI
		cM = b0
		cN = 2
		goto l
	}
	mS = CK
	goto kD
kF:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fm
	goto kG
kH:
	mT = 1
	m.StepsLeft = b - 1
	CO = Fn8619(m, 21, cI, mT, cG)
	a = m.M
	b = m.StepsLeft
	CP = m.G1
	if CP == mT {
		cK = fm
		cL = cI
		cM = b0
		cN = 3
		goto l
	}
	fn = CO
	goto kI
kJ:
	m.StepsLeft = b - 1
	CR = Fn6897(m, b0, fn)
	a = m.M
	b = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		cK = fn
		cL = cI
		cM = b0
		cN = 4
		goto l
	}
	mU = CR
	goto kK
kL:
	m.G0 = cG + 16
	mV = mU
	goto ai
dk:
	m.StepsLeft = b - 1
	C5 = Fn4769(m, c, cD, fo)
	a = m.M
	b = m.StepsLeft
	C6 = m.G1
	if C6 == 1 {
		e = cD
		f = fo
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 36
		goto a
	}
	mW = C5
	goto dl
dn:
	if x == 2 {
		h2 = hN
		h3 = b1
		h4 = x
		fr = c
		h5 = w
		h6 = y
		h7 = t
		h8 = u
		h9 = v
		ia = r
		ib = s
		goto y
	}
	C8 = *(*int32)(unsafe.Add(a, _consts[13]))
	cP = C8
	goto do
dp:
	mX = C9
	goto dq
dr:
	Da = m.G1
	if base.B2i32(Da == 0)|base.B2i32(d == 37) != 0 {
		goto kQ
	}
	hO = cP
kR:
	Dd = m.G1
	if Dd == 0 {
		goto kS
	}
kT:
	hP = hO
	goto ds
kQ:
	m.StepsLeft = b - 1
	Db = Fn7933(m, 16875729, 4)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		e = cP
		f = b1
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 37
		goto a
	}
	hO = Db
	goto kR
kS:
	*(*int32)(unsafe.Add(a, _consts[13])) = hO
	goto kT
dt:
	m.StepsLeft = b - 1
	Df = Fn7939(m, hP)
	a = m.M
	b = m.StepsLeft
	fp = Df
	goto du
dv:
	m.StepsLeft = b - 1
	Dh = Fn4769(m, c, fp, x)
	a = m.M
	b = m.StepsLeft
	Di = m.G1
	if Di == 1 {
		e = fp
		f = b1
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 38
		goto a
	}
	mY = Dh
	goto dw
dx:
	Dk = *(*int32)(unsafe.Add(a, _consts[14]))
	cQ = Dk
	goto dy
dz:
	mZ = Dl
	goto dA
dB:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(d == 39) != 0 {
		goto kU
	}
	hQ = cQ
kV:
	Dp = m.G1
	if Dp == 0 {
		goto kW
	}
kX:
	hR = hQ
	goto dC
kU:
	m.StepsLeft = b - 1
	Dn = Fn7933(m, 16795616, 6)
	a = m.M
	b = m.StepsLeft
	Do = m.G1
	if Do == 1 {
		e = cQ
		f = b1
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 39
		goto a
	}
	hQ = Dn
	goto kV
kW:
	*(*int32)(unsafe.Add(a, _consts[14])) = hQ
	goto kX
dD:
	m.StepsLeft = b - 1
	Dr = Fn7939(m, hR)
	a = m.M
	b = m.StepsLeft
	b2 = Dr
	al = Y + 28
	aN = Y + 24
	goto dE
dF:
	m.StepsLeft = b - 1
	Dt = Fn411(m, x, al, aN)
	a = m.M
	b = m.StepsLeft
	Du = m.G1
	if Du == 1 {
		e = b2
		f = al
		g = x
		h = c
		i = aN
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 40
		goto a
	}
	b3 = Dt
	goto dG
dH:
	m0 = al
	goto dI
dJ:
	m1 = Dv
	goto dK
dL:
	Dy = m.G1
	if base.B2i32(Dy == 0)|base.B2i32(d == 41) != 0 {
		goto kY
	}
kZ:
	goto dM
kY:
	m2 = 1
	m.StepsLeft = b - 1
	Fn3998(m, m2, 16843576, 0)
	a = m.M
	b = m.StepsLeft
	Dz = m.G1
	if Dz == m2 {
		e = b2
		f = al
		g = b3
		h = c
		i = aN
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 41
		goto a
	}
	goto kZ
dN:
	m.StepsLeft = b - 1
	DB = Fn4769(m, c, b2, b3)
	a = m.M
	b = m.StepsLeft
	DC = m.G1
	if DC == 1 {
		e = b2
		f = al
		g = b3
		h = c
		i = aN
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 42
		goto a
	}
	hS = DB
	goto dO
aU:
	m.StepsLeft = b - 1
	DF = Fn431(m, fq)
	a = m.M
	b = m.StepsLeft
	DG = m.G1
	if DG == 1 {
		e = fq
		f = hT
		g = hU
		h = c
		i = hV
		j = hW
		k = hX
		l = hY
		n = hZ
		o = h0
		p = h1
		q = 43
		goto a
	}
	m3 = DF
	goto aV
aW:
	fs = 0
	DI = m.G1
	if DI == 2 {
		goto k0
	}
	ic = fB
	m4 = fs
	m5 = fs
	m6 = fs
k1:
	DR = m.G1
	if DR == 2 {
		goto k2
	}
	m7 = fs
k3:
	DY = m.G1
	if DY == 0 {
		goto k4
	}
	ih = m4
	ii = m5
	ij = m6
k5:
	Ec = m.G1
	na = 0
	if base.B2i32(Ec == na)|base.B2i32(m7 == na) != 0 {
		goto k6
	}
k7:
	Ee = m.G1
	if Ee == 0 {
		goto k8
	}
aj:
	Eo = m.G1
	if Eo == 1 {
		e = h2
		f = h3
		g = h4
		h = fr
		i = h5
		j = h6
		k = h7
		l = h8
		n = h9
		o = ia
		p = ib
		q = 44
		goto a
	}
	goto aX
k0:
	DJ = m.G2
	DK = m.G2
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	*(*int32)(unsafe.Add(a, uint32(DJ))) = DL - 16
	DM = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(DM)))
	DN = *(*int32)(unsafe.Add(a, uint32(ft)))
	DO = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	DP = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	DQ = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	ic = DN
	m4 = DO
	m5 = DQ
	m6 = DP
	goto k1
k9:
	Ef = m.G2
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = 0
	Eh = m.G2
	Ei = m.G2
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ej + 4
	Ek = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = ic
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(fv)+8)) = ij
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = ii
	El = m.G2
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	*(*int32)(unsafe.Add(a, uint32(El))) = En + 16
	goto aj
k2:
	DS = m.G2
	DT = m.G2
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(DS))) = DU - 4
	DV = m.G2
	DW = *(*int32)(unsafe.Add(a, uint32(DV)))
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	m7 = DX
	goto k3
k4:
	DZ = m.G0
	id = DZ - 16
	m.G0 = id
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = cR
	D0 = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	aO = D0
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if D1 != 0 {
		goto lb
	}
lc:
	D3 = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	if D4&2147418113 == 1717960705 {
		goto ld
	}
	m8 = aO + 28
	D7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	D8 = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if uint32(m8) < uint32(D7+D8<<2) {
		aO = m8
		goto la
	}
	fu = 0
w:
	ih = fu
	ii = cR
	ij = id
	goto k5
le:
	ie = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if D9&2 != 0 {
		fu = ie
		goto w
	}
	m9 = ie
lf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(m9-4)))
	ig = Ea & -4
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if Eb&2 == 0 {
		m9 = ig
		goto lf
	}
	fu = ig
	goto w
lb:
	D2 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if D2 != 0 {
		goto le
	}
	goto lc
ld:
	D5 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	D6 = *(*int32)(unsafe.Add(a, uint32(D5+4)))
	fu = D6
	goto w
k6:
	nb = 1
	m.StepsLeft = b - 1
	Fn8647(m, ii, ih, nb, ic)
	a = m.M
	b = m.StepsLeft
	Ed = m.G1
	if Ed == nb {
		goto k9
	}
	goto k7
k8:
	m.G0 = ij + 16
	goto aj
aY:
	m.G0 = Y + 32
	m.StepsLeft = b
	return fr
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	hQ = *(*int32)(unsafe.Add(a, _consts[15]))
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
	hT = Fn7933(m, 16811065, 4)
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
	*(*int32)(unsafe.Add(a, _consts[15])) = dc
	goto bT
V:
	eQ = 0
	m.StepsLeft = b - 1
	hX = Fn8619(m, J, bF, eQ, eQ)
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
	iu = *(*int32)(unsafe.Add(a, _consts[16]))
	iv = *(*int32)(unsafe.Add(a, _consts[17]))
	dm = iv
	dn = iu
	goto cb
cc:
	m.StepsLeft = b - 1
	ix = Fn7521(m, dm, bX, dl, dn)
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
	jn = *(*int32)(unsafe.Add(a, _consts[18]))
	cl = jn
	goto cG
cH:
	fH = 0
	m.StepsLeft = b - 1
	Fn3987(m, cl, 16965377, fH)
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
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = fI
	cm = fI
	goto cM
cN:
	fJ = 0
	m.StepsLeft = b - 1
	jt = Fn4453(m, cm, fJ, 32794, 1610612736, fJ, 16)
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
	Fn4463(m)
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
	jy = Fn4586(m, aY)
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
	j8 = Fn3275(m, co, -1, dM, fU, cp, 7)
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
	Fn4035(m, co)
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
	Fn4609(m, ks)
	a = m.M
	b = m.StepsLeft
y:
	kt = *(*int32)(unsafe.Add(a, _consts[19]))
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
	kw = Fn7933(m, 16831847, 4)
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
	*(*int32)(unsafe.Add(a, _consts[19])) = dP
	goto dj
aC:
	m.StepsLeft = b - 1
	kA = Fn7939(m, dQ)
	a = m.M
	b = m.StepsLeft
	cq = kA
	goto aD
aE:
	m.StepsLeft = b - 1
	kC = Fn4769(m, X, cq, a6)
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
	kG = *(*int32)(unsafe.Add(a, _consts[20]))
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
	kJ = Fn7933(m, 16908198, 3)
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
	*(*int32)(unsafe.Add(a, _consts[20])) = dR
	goto dn
aO:
	m.StepsLeft = b - 1
	kN = Fn7939(m, dS)
	a = m.M
	b = m.StepsLeft
	ct = kN
	goto aP
aQ:
	m.StepsLeft = b - 1
	kP = Fn4769(m, X, ct, 6)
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
	ln = *(*int32)(unsafe.Add(a, _consts[18]))
	cH = ln
	goto dB
dC:
	gj = 0
	m.StepsLeft = b - 1
	Fn3987(m, cH, 16965377, gj)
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
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = gk
	cI = gk
	goto dH
dI:
	gl = 0
	m.StepsLeft = b - 1
	lt = Fn4453(m, cI, gl, 32794, 1610612736, gl, 16)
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
	Fn4463(m)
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
	ly = Fn4586(m, bc)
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
	md = Fn3275(m, cK, -1, ec, gA, cL, 7)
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
	Fn4035(m, cK)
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
	Fn4609(m, mx)
	a = m.M
	b = m.StepsLeft
D:
	my = *(*int32)(unsafe.Add(a, _consts[21]))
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
	mB = Fn7933(m, 16837858, 3)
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
	*(*int32)(unsafe.Add(a, _consts[21])) = ef
	goto ee
bc:
	m.StepsLeft = b - 1
	mF = Fn7939(m, eg)
	a = m.M
	b = m.StepsLeft
	cM = mF
	goto bd
be:
	m.StepsLeft = b - 1
	mH = Fn4769(m, X, cM, bk)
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
	nd = *(*int32)(unsafe.Add(a, _consts[18]))
	c1 = nd
	goto es
et:
	gY = 0
	m.StepsLeft = b - 1
	Fn3987(m, c1, 16965377, gY)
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
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = gZ
	c2 = gZ
	goto ey
ez:
	g0 = 0
	m.StepsLeft = b - 1
	nj = Fn4453(m, c2, g0, 32794, 1610612736, g0, 16)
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
	Fn4463(m)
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
	no = Fn4586(m, bo)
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
	nY = Fn3275(m, c4, -1, ez, hb, c5, 7)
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
	Fn4035(m, c4)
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
	Fn4609(m, oi)
	a = m.M
	b = m.StepsLeft
I:
	oj = *(*int32)(unsafe.Add(a, _consts[22]))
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
	om = Fn7933(m, 16781491, 4)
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
	*(*int32)(unsafe.Add(a, _consts[22])) = eC
	goto e5
bz:
	m.StepsLeft = b - 1
	oq = Fn7939(m, eD)
	a = m.M
	b = m.StepsLeft
	c6 = oq
	goto bA
bB:
	m.StepsLeft = b - 1
	os = Fn4769(m, X, c6, bv)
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
	ow = *(*int32)(unsafe.Add(a, _consts[23]))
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
	oz = Fn7933(m, 16833495, 5)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = eE
	goto e9
bL:
	m.StepsLeft = b - 1
	oD = Fn7939(m, eF)
	a = m.M
	b = m.StepsLeft
	eG = oD
	goto bM
bN:
	m.StepsLeft = b - 1
	oF = Fn4769(m, X, eG, q)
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
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cu, cv, cw, cx, cy, g, cz, cA, cB, cC, cD, cE, cF, cG, c int32
	var d, e, N, ar, a0, a1, a2, cH, cI, cJ, cK, cL, cM, cN, q, cO int32
	var cP, a3, as, h, cQ, cR, at, u, a4, O, cS, l, cT, P, v, i int32
	var a5, a6, a7, a8, Q, a9, ba, bb, bc, bd, be, bf, n, w, cU, cV int32
	var bg, R, cW, bh, cX, au, av, aw, ax, cY, bi, bj, cZ, c0, c1, c2 int32
	var c3, ay, c4, c5, c6, S, az, bk, c7, c8, c9, da, db, dc, dd, bl int32
	var de, df, aA, dg, bm, dh, di, bn, dj, dk, dl, dm, dn, do, dp, aB int32
	var dq, dr, ds, bo, dt, r, du, dv, T, dw, U, dx, bp, V, dy, aC int32
	var s, bq, br, bs, bt, aD, bu, bv, bw, aE, bx, by, dz, x, bz, dA int32
	var W, X, dB, bA, dC, dD, dE, dF, dG, Y, dH, dI, dJ, dK, Z, aF int32
	var aG, bB, dL, dM, dN, dO, dP, dQ, dR, bC, dS, dT, aH, dU, bD, dV int32
	var dW, bE, dX, dY, dZ, d0, d1, d2, d3, aa, d4, d5, d6, bF, bG, d7 int32
	var y, d8, f, d9, ab, ea, ac, eb, bH, ad, ec, aI, t, bI, bJ, bK int32
	var bL, aJ, bM, bN, bO, aK, bP, bQ, ed, z, bR, ee, ae, af, ag, ef int32
	var bS, eg, eh, ei, ej, ek, ah, el, em, en, eo, ai, aL, aM, bT, ep int32
	var eq, er, es, et, eu, ev, bU, ew, ex, aN, ey, bV, ez, eA, bW, eB int32
	var eC, eD, eE, eF, eG, eH, aj, eI, eJ, eK, bX, eL, ak, eM, bY, eN int32
	var al, am, A, eO, eP, aO, eQ, eR, eS, eT, eU, aP, eV, eW, eX, B int32
	var bZ, b0, eY, eZ, e0, e1, e2, e3, e4, b1, e5, b2, e6, an, ao, e7 int32
	var b3, aQ, e8, e9, o, fa, aR, b4, fb, b5, b6, fc, fd, fe, ff, fg int32
	var fh, aS, fi, fj, fk, b7, fl, b8, b9, aT, fm, fn, ca, fo, fp, fq int32
	var C, D, E, F, G, H, I, fr, fs, ft, fu, fv, fw, j, fx, fy int32
	var fz int32
	var aU, cb, cc, fA, fB, k, p, cd, ce, cf, cg, aV, aW, J, ap, ch int64
	var ci, K, aX, cj, ck, cl, aY, cm, cn, co, cp, aq, aZ, cq, cr, cs int64
	var ct int64
	_ = fo
	L = 0
	cu = m.G1
	if cu == 2 {
		goto m
	}
	c = l0
	d = l1
	e = l2
	N = l3
	ar = l4
	a0 = L
	a1 = L
	a2 = L
n:
	cH = m.G1
	if cH == 2 {
		goto o
	}
	q = L
p:
	cO = m.G1
	if cO == 0 {
		goto q
	}
	as = a0
	h = a1
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	au = N
	av = ar
	aw = as
	ax = a2
t:
	cY = m.G1
	bi = 0
	if base.B2i32(cY == bi)|base.B2i32(q == bi) != 0 {
		goto u
	}
	r = ax
v:
	du = m.G1
	if du == 0 {
		goto w
	}
	W = au
	X = av
x:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	y = W
z:
	d8 = m.G1
	if d8 == 0 {
		goto A
	}
	ae = c
	af = d
	ag = X
B:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	ak = ag
D:
	eM = m.G1
	if eM == 0 {
		goto E
	}
	al = ae
	am = af
	A = e
F:
	eO = m.G1
	if eO|am != 0 {
		goto G
	}
	b9 = 1
	aT = A<<(uint(b9)%32) | b9
H:
	fm = m.G1
	if fm == 0 {
		goto I
	}
J:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 4) != 0 {
		goto K
	}
a:
	fq = m.G1
	if fq == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 32
	cy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = cz
	d = cG
	e = cA
	N = cB
	ar = cC
	a0 = cD
	a1 = cE
	a2 = cF
	goto n
b:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = I
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = H
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 32
	m.StepsLeft = b
	return
o:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	q = cN
	goto p
q:
	cP = m.G0
	a3 = cP - 16
	m.G0 = a3
	as = base.B2i32(e == 0)
	h = a3
	goto r
s:
	if as != 0 {
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	if cR&2048 == 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(ar)))
	at = base.I32_wrap_i64(aU)
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u == 0 {
		goto N
	}
	O = 0
	if aU < 0 {
		n = O
		w = O
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if at != cS {
		n = O
		w = 0
		goto c
	}
	l = base.I32_wrap_i64(int64(uint64(aU) >> 32))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cT-u < l {
		n = O
		w = 0
		goto c
	}
	cb = 0
	cc = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P <= 0 {
		goto O
	}
	if l < P {
		goto P
	}
	fA = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	fB = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	v = u + P
	i = P
	k = fA
	p = fB
h:
	if i < l {
		goto Q
	}
	aq = k
	aZ = p
	be = i
R:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = be
	cq = 2147483647
	if uint64(cq) <= uint64(aq) {
		goto S
	}
	cr = aq
T:
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(cr)
	cs = 2147483647
	if uint64(cs) <= uint64(aZ) {
		goto U
	}
	ct = aZ
V:
	bf = base.I32_wrap_i64(ct)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	n = bf
	w = base.B2i32(aq == 0)
c:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at == cU {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = 0
	if w&base.B2i32(cV == bg) == bg {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == R {
		goto a
	}
	if N == 0 {
		goto W
	}
	bh = N
X:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+256))
	au = bh
	av = R
	aw = cX
	ax = at
	goto t
N:
	a4 = 0
	n = a4
	w = a4
	goto c
O:
	v = u
	i = 0
	k = cb
	p = cc
	goto h
P:
	v = u
	i = 0
	k = cb
	p = cc
	goto h
Q:
	if (l-i)&1 != 0 {
		goto Y
	}
	a7 = v
	aV = k
	aW = p
	a8 = i
Z:
	if i != l-1 {
		goto aa
	}
	co = aV
	cp = aW
ab:
	aq = co
	aZ = cp
	be = l
	goto R
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a5 != 9 {
		goto ac
	}
	cf = k
	cg = (p-1)&-8 + 8
ad:
	a6 = 1
	a7 = v + a6
	aV = cf
	aW = cg + 1
	a8 = i + a6
	goto Z
ac:
	if k != 0 {
		goto ae
	}
	cd = p
af:
	if a5 == 32 {
		goto ag
	}
	ce = cd
ah:
	cf = ce
	cg = p
	goto ad
ae:
	cd = k
	goto af
ag:
	ce = k
	goto ah
aa:
	Q = a7
	a9 = l - a8
	J = aV
	ap = aW
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ba == 9 {
		goto aj
	}
	if J != 0 {
		goto ak
	}
	ch = ap
al:
	if ba == 32 {
		goto am
	}
	ci = ch
an:
	K = ci
	aX = ap
ao:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if bb != 9 {
		goto ap
	}
	aY = K
	cm = aX&-8 + 8
aq:
	bc = 2
	cn = cm + 1
	bd = a9 - bc
	if bd != 0 {
		Q = Q + bc
		a9 = bd
		J = aY
		ap = cn
		goto ai
	}
	co = aY
	cp = cn
	goto ab
aj:
	K = J
	aX = (ap-1)&-8 + 8
	goto ao
ak:
	ch = J
	goto al
am:
	ci = J
	goto an
ap:
	cj = aX + 1
	if K != 0 {
		goto ar
	}
	ck = cj
as:
	if bb == 32 {
		goto at
	}
	cl = ck
au:
	aY = cl
	cm = cj
	goto aq
ar:
	ck = K
	goto as
at:
	cl = K
	goto au
S:
	cr = cq
	goto T
U:
	ct = cs
	goto V
W:
	cW = base.B2i32(R < n)
	if R < n {
		goto a
	}
	bh = cW
	goto X
u:
	bj = 0
	cZ = m.G1
	if cZ == 2 {
		goto av
	}
	S = 16905049
	az = 47
	bk = bj
aw:
	c7 = m.G1
	if c7 == 2 {
		goto ax
	}
	bl = bj
ay:
	de = m.G1
	if de == 0 {
		goto az
	}
	aA = bk
aA:
	dg = m.G1
	bm = 0
	if base.B2i32(dg == bm)|base.B2i32(bl == bm) != 0 {
		goto aB
	}
	bn = S
aC:
	dj = m.G1
	if dj == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		C = c
		D = d
		E = e
		F = au
		G = av
		H = ax
		I = 0
		goto b
	}
	r = bo
	goto v
av:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	S = c4
	az = c5
	bk = c6
	goto aw
aE:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = S
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bo = 0
	goto i
ax:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bl = dd
	goto ay
az:
	df = *(*int32)(unsafe.Add(a, _consts[17]))
	aA = df
	goto aA
aB:
	m.StepsLeft = b - 1
	dh = Fn7546(m, aA, S, az, 2)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aE
	}
	bn = dh
	goto aC
aD:
	bo = bn
	goto i
w:
	if d&3 == 0 {
		s = d
		goto d
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dv == 0 {
		goto aF
	}
	T = d + 1
	if T&3 == 0 {
		s = T
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dw == 0 {
		x = T
		goto e
	}
	U = d + 2
	if U&3 == 0 {
		s = U
		goto d
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dx == 0 {
		x = U
		goto e
	}
	bp = 3
	V = d + bp
	if V&bp == 0 {
		s = V
		goto d
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dy == 0 {
		x = V
		goto e
	}
	aC = d + 4
	if aC&3 != 0 {
		x = aC
		goto e
	}
	s = aC
d:
	bq = s - 5
	br = s - 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 4
	bt = bq + bs
	aD = br + bs
	bu = *(*int32)(unsafe.Add(a, uint32(aD)))
	bv = -2139062144
	if (16843008-bu|bu)&bv == bv {
		bq = bt
		br = aD
		goto aG
	}
	bw = bt
	aE = aD
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	by = bw + bx
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if dz != 0 {
		bw = by
		aE = aE + bx
		goto aH
	}
	x = by
e:
	bz = x - d
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	W = bz
	X = dA
	goto x
aF:
	bz = 0
	goto aI
y:
	bA = 0
	dC = m.G1
	if dC == 2 {
		goto aJ
	}
	Z = d
	aF = W
	aG = X
	bB = bA
aK:
	dL = m.G1
	if dL == 2 {
		goto aL
	}
	bC = bA
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
	aH = bB
aO:
	dU = m.G1
	bD = 0
	if base.B2i32(dU == bD)|base.B2i32(bC == bD) != 0 {
		goto aP
	}
	bE = Z
aQ:
	dX = m.G1
	if dX == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = 1
	d7 = m.G1
	if d7 == bG {
		C = c
		D = d
		E = e
		F = W
		G = X
		H = r
		I = bG
		goto b
	}
	y = bF
	goto z
aJ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = dH
	aF = dI
	aG = dJ
	bB = dK
	goto aK
aS:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aH
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	bF = 0
	goto j
aL:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bC = dR
	goto aM
aN:
	dT = *(*int32)(unsafe.Add(a, _consts[17]))
	aH = dT
	goto aO
aP:
	m.StepsLeft = b - 1
	dV = Fn7521(m, aH, Z, aF, aG)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aS
	}
	bE = dV
	goto aQ
aR:
	bF = bE
	goto j
A:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&3 == 0 {
		t = f
		goto f
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d9 == 0 {
		goto aT
	}
	ab = f + 1
	if ab&3 == 0 {
		t = ab
		goto f
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ea == 0 {
		z = ab
		goto g
	}
	ac = f + 2
	if ac&3 == 0 {
		t = ac
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eb == 0 {
		z = ac
		goto g
	}
	bH = 3
	ad = f + bH
	if ad&bH == 0 {
		t = ad
		goto f
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ec == 0 {
		z = ad
		goto g
	}
	aI = f + 4
	if aI&3 != 0 {
		z = aI
		goto g
	}
	t = aI
f:
	bI = t - 5
	bJ = t - 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 4
	bL = bI + bK
	aJ = bJ + bK
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aJ
		goto aU
	}
	bO = bL
	aK = aJ
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = bO + bP
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ed != 0 {
		bO = bQ
		aK = aK + bP
		goto aV
	}
	z = bQ
g:
	bR = z - f
aW:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ae = ee
	af = bR
	ag = f
	goto B
aT:
	bR = 0
	goto aW
C:
	bS = 0
	eg = m.G1
	if eg == 2 {
		goto aX
	}
	ai = ag
	aL = af
	aM = ae
	bT = bS
aY:
	ep = m.G1
	if ep == 2 {
		goto aZ
	}
	bU = bS
a0:
	ew = m.G1
	if ew == 0 {
		goto a1
	}
	aN = bT
a2:
	ey = m.G1
	bV = 0
	if base.B2i32(ey == bV)|base.B2i32(bU == bV) != 0 {
		goto a3
	}
	bW = ai
a4:
	eB = m.G1
	if eB == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eL = m.G1
	if eL == 1 {
		C = ae
		D = af
		E = e
		F = y
		G = ag
		H = r
		I = 2
		goto b
	}
	ak = bX
	goto D
aX:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ah)))
	em = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = el
	aL = em
	aM = en
	bT = eo
	goto aY
a6:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aN
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	bX = 0
	goto k
aZ:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bU = ev
	goto a0
a1:
	ex = *(*int32)(unsafe.Add(a, _consts[17]))
	aN = ex
	goto a2
a3:
	m.StepsLeft = b - 1
	ez = Fn7521(m, aN, ai, aL, aM)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a6
	}
	bW = ez
	goto a4
a5:
	bX = bW
	goto k
E:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = *(*int32)(unsafe.Add(a, _consts[24]))
	al = eN
	am = base.B2i32(bY+1073741824 < 0)
	A = bY
	goto F
G:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(q == 3) != 0 {
		goto a7
	}
	b8 = A
a8:
	aT = b8
	goto H
a7:
	aO = 0
	eQ = m.G1
	if eQ == 2 {
		goto a9
	}
	B = A
	bZ = aO
	b0 = aO
ba:
	eY = m.G1
	if eY == 2 {
		goto bb
	}
	b1 = aO
bc:
	e5 = m.G1
	if e5 == 0 {
		goto bd
	}
	an = bZ
	ao = b0
be:
	e7 = m.G1
	b3 = 0
	if base.B2i32(e7 == b3)|base.B2i32(b1 == b3) != 0 {
		goto bf
	}
	o = an
bg:
	fa = m.G1
	if fa == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fl = m.G1
	if fl == 1 {
		C = al
		D = am
		E = A
		F = y
		G = ak
		H = r
		I = 3
		goto b
	}
	b8 = b7
	goto a8
a9:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)))
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	B = eV
	bZ = eW
	b0 = eX
	goto ba
bi:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = B
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ao
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 12
	b7 = 0
	goto l
bb:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	b1 = e4
	goto bc
bd:
	b2 = B >> 31
	e6 = *(*int32)(unsafe.Add(a, _consts[25]))
	an = e6
	ao = b2 ^ B - b2
	goto be
bf:
	aQ = 1
	m.StepsLeft = b - 1
	e8 = Fn3246(m, an, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == aQ {
		goto bi
	}
	o = e8
	goto bg
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if aR&16384 != 0 {
		goto bj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = ao
	b5 = aR
	b6 = 1
bk:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = b6
	if B < 0 {
		goto bl
	}
bm:
	b7 = o
	goto l
bj:
	b4 = aR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	b5 = b4
	b6 = ao
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(o))) = b5 & -8193
	goto bm
I:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	goto J
K:
	ca = 4
	m.StepsLeft = b - 1
	fo = Fn8619(m, aw, al, ca, h)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		C = al
		D = am
		E = aT
		F = y
		G = ak
		H = r
		I = ca
		goto b
	}
	goto a
L:
	m.G0 = h + 16
	goto M
}
func Fn1856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bv, bw, bx, by, bz, J, bA, bB, bC, bD, g, al, c, n, bE int32
	var bF, bG, bH, bI, bJ, bK, f, bL, r, bM, bN, aG, bO, bP, bQ, bR int32
	var bS, K, bT, bU, bV, bW, e, aH, aI, o, bX, bY, bZ, b0, b1, b2 int32
	var b3, t, b4, aJ, b5, v, p, b6, b7, b8, b9, ca, cb, cc, G, cd int32
	var aK, ce, aL, cf, cg, ch, ci, L, cj, ck, N, cl, cm, aM, cn, am int32
	var co, cp, cq, cr, cs, aN, aO, aP, ct, cu, O, cv, cw, u, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aQ, aR, cF, cG, cH, cI, cJ, P, cK, cL int32
	var Q, cM, cN, cO, an, cP, cQ, cR, cS, cT, aS, aT, aU, cU, cV, ao int32
	var cW, cX, w, x, y, cY, cZ, c0, c1, c2, c3, R, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, z, dg, aV, dh, aW, di, dj, dk int32
	var dl, S, dm, dn, T, do, dp, dq, ap, dr, ds, aX, dt, du, aY, aZ int32
	var a0, a1, aq, dv, dw, U, dx, dy, dz, ar, a2, dA, dB, dC, a3, s int32
	var dD, dE, dF, dG, dH, dI, V, A, dJ, a4, dK, dL, dM, dN, dO, W int32
	var dP, dQ, X, dR, dS, dT, as, dU, dV, a5, dW, dX, a6, a7, a8, a9 int32
	var at, dY, dZ, Y, d0, d1, d2, q, ba, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, B, eb, bb, ec, ed, ee, ef, eg, Z, eh, ei, aa, ej, ek, el int32
	var au, em, en, bc, eo, ep, bd, be, bf, bg, av, eq, er, ab, es, et int32
	var eu, C, bh, ev, ew, H, ex, bi, ey, ez, eA, eB, eC, eD, aw, ax int32
	var eE, bj, ay, eF, eG, eH, I, bk, eI, eJ, eK, az, aA, eL, eM, eN int32
	var d, bl, eO, bm, l, ac, eP, D, eQ, eR, eS, eT, eU, eV, bn, bo int32
	var ad, eW, eX, eY, aB, eZ, e0, ae, e1, e2, af, e3, e4, e5, aC, e6 int32
	var e7, e8, e9, fa, bp, bq, br, fb, fc, ag, fd, fe, aD, ff, E, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, ah, fq, fr, ai, fs, ft, aj int32
	var fu, fv, fw, aE, fx, fy, fz, fA, fB, bs, bt, bu, fC, fD, aF, fE int32
	var fF, h, i, j, k, fG, fH, fI, fJ, fK, fL, ak, fM, fN, fO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cp, cr, cQ, cS, ds, dt, dV, dW, en, eo, e7, e9, fy, fA
	F = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	g = l0
	al = l1
	c = l2
	n = F
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	f = F
m:
	bL = m.G1
	if bL != 0 {
		goto n
	}
	r = al + 16
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
q:
	bN = m.G1
	aG = 0
	if base.B2i32(bN == aG)|base.B2i32(f == aG) != 0 {
		goto r
	}
s:
	c8 = m.G1
	if c8 == 0 {
		goto t
	}
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	z = r
w:
	dg = m.G1
	if z != 0 {
		goto x
	}
	aV = 1
y:
	if aV != 0 {
		goto z
	}
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	S = g
C:
	dm = m.G1
	if dm == 0 {
		goto D
	}
	T = S
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	ap = T
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	aZ = ap
	a0 = z
I:
	a1 = aZ
	aq = a0
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	U = a1
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	dz = m.G1
	if dz == 0 {
		goto O
	}
	ar = U
	a2 = aq
P:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	V = ar
	A = a2
R:
	dJ = m.G1
	if A != 0 {
		goto S
	}
	a4 = 1
T:
	if a4 != 0 {
		goto U
	}
V:
	dN = m.G1
	if dN == 0 {
		goto W
	}
	W = V
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	X = W
Z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	as = X
ab:
	dU = m.G1
	if dU == 0 {
		goto ac
	}
	a7 = as
	a8 = A
ad:
	a9 = a7
	at = a8
ae:
	dY = m.G1
	if dY == 0 {
		goto af
	}
	Y = a9
ag:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	d2 = m.G1
	if d2 == 0 {
		goto aj
	}
	q = Y
	ba = at
ak:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	B = ba
am:
	eb = m.G1
	if B != 0 {
		goto an
	}
	bb = 1
ao:
	if bb != 0 {
		goto ap
	}
aq:
	ef = m.G1
	if ef == 0 {
		goto ar
	}
	Z = q
as:
	eh = m.G1
	if eh == 0 {
		goto at
	}
	aa = Z
au:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
	au = aa
aw:
	em = m.G1
	if em == 0 {
		goto ax
	}
	be = au
	bf = B
ay:
	bg = be
	av = bf
az:
	eq = m.G1
	if eq == 0 {
		goto aA
	}
	ab = bg
aB:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	eu = m.G1
	if eu == 0 {
		goto aE
	}
	C = ab
	bh = av
aF:
	ev = m.G1
	if ev == 0 {
		goto aG
	}
	H = bh
aH:
	ex = m.G1
	if H != 0 {
		goto aI
	}
	bi = 1
aJ:
	if bi != 0 {
		goto aK
	}
aL:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 11) != 0 {
		goto aM
	}
aN:
	eD = m.G1
	if eD == 0 {
		goto aO
	}
	aw = C
	ax = H
aP:
	eE = m.G1
	if eE == 0 {
		goto aQ
	}
	ay = aw
aR:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 12) != 0 {
		goto aS
	}
aT:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
	I = ay
	bk = ax
aV:
	eI = m.G1
	if eI == 0 {
		goto aW
	}
	aA = bk
aX:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 13) != 0 {
		goto aY
	}
aZ:
	eN = m.G1
	if eN == 0 {
		goto a0
	}
	d = I
	bl = aA
a1:
	eO = m.G1
	if eO == 0 {
		goto a2
	}
	l = bl
	ac = n
a3:
	eP = m.G1
	if eP == 0 {
		goto a4
	}
	D = ac
a5:
	eQ = m.G1
	if eQ == 0 {
		goto a6
	}
	ad = D
a7:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(f == 14) != 0 {
		goto a8
	}
a9:
	eY = m.G1
	if eY == 0 {
		E = ad
		goto f
	}
	aB = ad
g:
	eZ = m.G1
	if eZ == 0 {
		goto ba
	}
	ae = aB
bb:
	e1 = m.G1
	if e1 == 0 {
		goto bc
	}
	af = ae
bd:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 15) != 0 {
		goto be
	}
	aC = af
bf:
	e6 = m.G1
	if e6 == 0 {
		goto bg
	}
	bq = aC
bh:
	br = bq
bi:
	fb = m.G1
	if fb == 0 {
		goto bj
	}
	ag = br
bk:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 16) != 0 {
		goto bl
	}
bm:
	aD = ag
bn:
	ff = m.G1
	if ff|d == 0 {
		ah = aD
		goto h
	}
	E = aD
f:
	fg = m.G1
	if fg == 0 {
		goto bo
	}
bp:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 17) != 0 {
		goto bq
	}
br:
	fp = m.G1
	if fp == 0 {
		goto bs
	}
	ah = E
h:
	fq = m.G1
	if fq == 0 {
		goto bt
	}
	ai = d
bu:
	fs = m.G1
	if fs == 0 {
		goto bv
	}
	aj = ai
bw:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 18) != 0 {
		goto bx
	}
	aE = aj
by:
	fx = m.G1
	if fx == 0 {
		goto bz
	}
	bt = aE
bA:
	bu = bt
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
	aF = bu
bD:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
b:
	m.StepsLeft = b
	return
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = bA
	al = bD
	c = bB
	n = bC
	goto k
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = k
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = j
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 16
	m.StepsLeft = b
	return
l:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto m
n:
	r = al
	goto o
p:
	switch r {
	case 0:
		d = g
		bl = r
		goto a1
	case 1:
		I = g
		bk = r
		goto aV
	case 2:
	case 3, 9:
		goto u
	case 4:
		aw = g
		ax = r
		goto aP
	case 5:
		C = g
		bh = r
		goto aF
	default:
		goto b
	case 7:
		ar = g
		a2 = r
		goto P
	case 8:
		q = g
		ba = r
		goto ak
	}
	goto q
r:
	bO = m.G1
	if bO == 2 {
		goto bF
	}
	e = g
	aH = F
	aI = F
	o = c
bG:
	bX = m.G1
	if bX == 2 {
		goto bH
	}
	t = F
bI:
	b4 = m.G1
	if b4 == 0 {
		goto bJ
	}
	v = aH
	p = aI
bK:
	b6 = m.G1
	if b6 == 0 {
		goto bL
	}
	G = v
bM:
	cd = m.G1
	if G != 0 {
		goto bN
	}
	aK = 1
bO:
	if aK != 0 {
		goto bP
	}
bQ:
	ch = m.G1
	if ch == 0 {
		goto bR
	}
	L = G
bS:
	cj = m.G1
	if cj == 0 {
		goto bT
	}
	N = L
bU:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(t == 1) != 0 {
		goto bV
	}
	am = N
bW:
	co = m.G1
	if co == 0 {
		goto bX
	}
	aO = am
bY:
	aP = aO
bZ:
	ct = m.G1
	if ct == 0 {
		goto b0
	}
	O = aP
b1:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 2) != 0 {
		goto b2
	}
b3:
	u = O
d:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto b4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(cz) <= uint32(o) {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(cA) <= uint32(o) {
		goto b5
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(o) < uint32(cC) {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+360))
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = o
e:
	c7 = m.G1
	if c7 == 1 {
		h = g
		i = r
		j = n
		k = 0
		goto a
	}
	goto s
bF:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e = bT
	aH = bW
	aI = bU
	o = bV
	goto bG
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	goto e
bH:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	t = b3
	goto bI
bJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	v = base.B2i32(b5&16 == 0)
	p = aJ
	goto bK
bL:
	if v != 0 {
		u = v
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(b7) <= uint32(p) {
		goto b6
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(b8) <= uint32(p) {
		goto b7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(p) < uint32(ca)) {
		cb = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(p))) = cb
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = p
		u = v
		goto d
	}
b6:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+552))
	G = base.B2i32(cc == 0)
	goto bM
b7:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = p
	u = v
	goto d
bN:
	aK = cd
	goto bO
bP:
	ce = m.G1
	aL = 0
	if base.B2i32(ce == aL)|base.B2i32(t == aL) != 0 {
		goto b8
	}
b9:
	cg = m.G1
	if cg == 0 {
		u = G
		goto d
	}
	goto bQ
b8:
	m.StepsLeft = b - 1
	Fn1657(m, e, p)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		w = e
		x = G
		y = 0
		goto c
	}
	goto b9
bR:
	ci = *(*int32)(unsafe.Add(a, _consts[26]))
	L = base.B2i32(ci == 0)
	goto bS
bT:
	if L != 0 {
		aP = L
		goto bZ
	}
	ck = *(*int32)(unsafe.Add(a, _consts[28]))
	N = ck
	goto bU
bV:
	m.StepsLeft = b - 1
	cm = m.T0[N].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cn = m.G1
	if cn == aM {
		w = e
		x = N
		y = aM
		goto c
	}
	am = cm
	goto bW
bX:
	cp = 18698088
	cq = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cq - am
	cr = 18698124
	cs = *(*int32)(unsafe.Add(a, _consts[30]))
	aN = cs - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aN
	aO = aN
	goto bY
b0:
	cu = *(*int32)(unsafe.Add(a, _consts[27]))
	O = cu
	goto b1
b2:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = e
		x = O
		y = 2
		goto c
	}
	goto b3
b4:
	aQ = p
ca:
	if aQ != 0 {
		goto cb
	}
	aR = 1
cc:
	if aR != 0 {
		goto cd
	}
ce:
	cI = m.G1
	if cI == 0 {
		goto cf
	}
	P = e
cg:
	cK = m.G1
	if cK == 0 {
		goto ch
	}
	Q = P
ci:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 4) != 0 {
		goto cj
	}
	an = Q
ck:
	cP = m.G1
	if cP == 0 {
		goto cl
	}
	aT = an
cm:
	aU = aT
cn:
	cU = m.G1
	if cU == 0 {
		goto co
	}
	ao = aU
cp:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(t == 5) != 0 {
		goto cq
	}
cr:
	goto e
i:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+552))
	aQ = base.B2i32(cE == 0)
	goto ca
b5:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = o
	goto e
cb:
	aR = cx
	goto cc
cd:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(t == 3) != 0 {
		goto cs
	}
ct:
	cH = m.G1
	if cH == 0 {
		goto e
	}
	goto ce
cs:
	m.StepsLeft = b - 1
	Fn1657(m, e, o)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		w = e
		x = u
		y = 3
		goto c
	}
	goto ct
cf:
	cJ = *(*int32)(unsafe.Add(a, _consts[26]))
	P = base.B2i32(cJ == 0)
	goto cg
ch:
	if P != 0 {
		aU = P
		goto cn
	}
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = cL
	goto ci
cj:
	m.StepsLeft = b - 1
	cN = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		w = Q
		x = u
		y = 4
		goto c
	}
	an = cN
	goto ck
cl:
	cQ = 18698088
	cR = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cR - an
	cS = 18698124
	cT = *(*int32)(unsafe.Add(a, _consts[30]))
	aS = cT - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aS
	aT = aS
	goto cm
co:
	cV = *(*int32)(unsafe.Add(a, _consts[27]))
	ao = cV
	goto cp
cq:
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		w = ao
		x = u
		y = 5
		goto c
	}
	goto cr
t:
	m.StepsLeft = b
	return
v:
	if c == 0 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(da) <= uint32(c) {
		goto cu
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(db) <= uint32(c) {
		goto cv
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(c) < uint32(dd)) {
		de = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = de
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = c
		m.StepsLeft = b
		return
	}
cu:
	df = *(*int32)(unsafe.Add(a, uint32(g)+552))
	z = base.B2i32(df == 0)
	goto w
cv:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = c
	m.StepsLeft = b
	return
x:
	aV = dg
	goto y
z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 1) != 0 {
		goto cw
	}
cx:
	dj = m.G1
	if dj == 0 {
		goto cy
	}
	goto A
cw:
	m.StepsLeft = b - 1
	Fn1657(m, g, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	di = m.G1
	if di == aW {
		h = g
		i = z
		j = n
		k = aW
		goto a
	}
	goto cx
cy:
	m.StepsLeft = b
	return
B:
	dl = *(*int32)(unsafe.Add(a, _consts[26]))
	S = base.B2i32(dl == 0)
	goto C
D:
	if S != 0 {
		a1 = S
		aq = z
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, _consts[28]))
	T = dn
	goto E
F:
	m.StepsLeft = b - 1
	dp = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		h = T
		i = z
		j = n
		k = 2
		goto a
	}
	ap = dp
	goto G
H:
	ds = 18698088
	aX = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = aX - ap
	dt = 18698124
	du = *(*int32)(unsafe.Add(a, _consts[30]))
	aY = du - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aY
	aZ = aY
	a0 = aX
	goto I
K:
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
	U = dw
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		h = U
		i = aq
		j = n
		k = 3
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return
Q:
	if c == 0 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+552))
	if dB != 0 {
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = dC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(s)+380))
	if uint32(dD) <= uint32(c) {
		goto cz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)+372))
	if uint32(dE) <= uint32(c) {
		goto cA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)+376))
	if !(uint32(c) < uint32(dG)) {
		dH = *(*int32)(unsafe.Add(a, uint32(s)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = dH
		*(*int32)(unsafe.Add(a, uint32(s)+360)) = c
		m.StepsLeft = b
		return
	}
cz:
	dI = *(*int32)(unsafe.Add(a, uint32(s)+552))
	V = s
	A = base.B2i32(dI == 0)
	goto R
cA:
	dF = *(*int32)(unsafe.Add(a, uint32(s)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	*(*int32)(unsafe.Add(a, uint32(s)+368)) = c
	m.StepsLeft = b
	return
S:
	a4 = dJ
	goto T
U:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto cB
	}
cC:
	dM = m.G1
	if dM == 0 {
		goto cD
	}
	goto V
cB:
	m.StepsLeft = b - 1
	Fn1657(m, V, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		h = V
		i = A
		j = n
		k = 4
		goto a
	}
	goto cC
cD:
	m.StepsLeft = b
	return
W:
	dO = *(*int32)(unsafe.Add(a, _consts[26]))
	W = base.B2i32(dO == 0)
	goto X
Y:
	if W != 0 {
		a9 = W
		at = A
		goto ae
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[28]))
	X = dQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dS = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = X
		i = A
		j = n
		k = 5
		goto a
	}
	as = dS
	goto ab
ac:
	dV = 18698088
	a5 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = a5 - as
	dW = 18698124
	dX = *(*int32)(unsafe.Add(a, _consts[30]))
	a6 = dX - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = a6
	a7 = a6
	a8 = a5
	goto ad
af:
	dZ = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = dZ
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = Y
		i = at
		j = n
		k = 6
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b
	return
al:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if d4&16 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+380))
	if uint32(d5) <= uint32(c) {
		goto cE
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+372))
	if uint32(d6) <= uint32(c) {
		goto cF
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+376))
	if !(uint32(c) < uint32(d8)) {
		d9 = *(*int32)(unsafe.Add(a, uint32(q)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = d9
		*(*int32)(unsafe.Add(a, uint32(q)+360)) = c
		m.StepsLeft = b
		return
	}
cE:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+552))
	B = base.B2i32(ea == 0)
	goto am
cF:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	*(*int32)(unsafe.Add(a, uint32(q)+368)) = c
	m.StepsLeft = b
	return
an:
	bb = eb
	goto ao
ap:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 7) != 0 {
		goto cG
	}
cH:
	ee = m.G1
	if ee == 0 {
		goto cI
	}
	goto aq
cG:
	m.StepsLeft = b - 1
	Fn1657(m, q, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = q
		i = B
		j = n
		k = 7
		goto a
	}
	goto cH
cI:
	m.StepsLeft = b
	return
ar:
	eg = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = base.B2i32(eg == 0)
	goto as
at:
	if Z != 0 {
		bg = Z
		av = B
		goto az
	}
	ei = *(*int32)(unsafe.Add(a, _consts[28]))
	aa = ei
	goto au
av:
	m.StepsLeft = b - 1
	ek = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		h = aa
		i = B
		j = n
		k = 8
		goto a
	}
	au = ek
	goto aw
ax:
	en = 18698088
	bc = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bc - au
	eo = 18698124
	ep = *(*int32)(unsafe.Add(a, _consts[30]))
	bd = ep - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bd
	be = bd
	bf = bc
	goto ay
aA:
	er = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = er
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		h = ab
		i = av
		j = n
		k = 9
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b
	return
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(C)+552))
	H = ew
	goto aH
aI:
	bi = ex
	goto aJ
aK:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 10) != 0 {
		goto cJ
	}
cK:
	eA = m.G1
	if eA == 0 {
		goto cL
	}
	goto aL
cJ:
	m.StepsLeft = b - 1
	Fn1781(m, c)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		h = C
		i = H
		j = n
		k = 10
		goto a
	}
	goto cK
cL:
	m.StepsLeft = b
	return
aM:
	m.StepsLeft = b - 1
	Fn2015(m, C, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		h = C
		i = H
		j = n
		k = 11
		goto a
	}
	goto aN
aO:
	m.StepsLeft = b
	return
aQ:
	bj = *(*int32)(unsafe.Add(a, uint32(aw)+552))
	if bj != 0 {
		goto b
	}
	ay = bj
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1755(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		h = ay
		i = ax
		j = n
		k = 12
		goto a
	}
	goto aT
aU:
	m.StepsLeft = b
	return
aW:
	if c == 0 {
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+552))
	if eJ != 0 {
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = eK - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	if az != 0 {
		goto b
	}
	aA = az
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1654(m, I, c)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = I
		i = aA
		j = n
		k = 13
		goto a
	}
	goto aZ
a0:
	m.StepsLeft = b
	return
a2:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = bm
	ac = base.B2i32(bm == 0)
	goto a3
a4:
	if ac != 0 {
		aD = ac
		goto bn
	}
	D = base.B2i32(d == 0)
	goto a5
a6:
	if D != 0 {
		aB = D
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(eR) <= uint32(l) {
		goto cM
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(eS) <= uint32(l) {
		goto cN
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(l) < uint32(eU)) {
		eV = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(l))) = eV
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = l
		E = D
		goto f
	}
cM:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+552))
	bo = base.B2i32(bn == 0)
	if bn == 0 {
		aB = bo
		goto g
	}
	ad = bo
	goto a7
cN:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(l))) = eT
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = l
	E = D
	goto f
a8:
	m.StepsLeft = b - 1
	Fn1657(m, d, l)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		h = d
		i = l
		j = ad
		k = 14
		goto a
	}
	goto a9
ba:
	e0 = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = base.B2i32(e0 == 0)
	goto bb
bc:
	if ae != 0 {
		br = ae
		goto bi
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[28]))
	af = e2
	goto bd
be:
	m.StepsLeft = b - 1
	e4 = m.T0[af].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = d
		i = l
		j = af
		k = 15
		goto a
	}
	aC = e4
	goto bf
bg:
	e7 = 18698088
	e8 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = e8 - aC
	e9 = 18698124
	fa = *(*int32)(unsafe.Add(a, _consts[30]))
	bp = fa - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bp
	bq = bp
	goto bh
bj:
	fc = *(*int32)(unsafe.Add(a, _consts[27]))
	ag = fc
	goto bk
bl:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		h = d
		i = l
		j = ag
		k = 16
		goto a
	}
	goto bm
bo:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(fh) <= uint32(c) {
		goto cO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(fi) <= uint32(c) {
		goto cP
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(fk)) {
		fl = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = fl
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
cO:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if fm == 0 {
		ah = E
		goto h
	}
	goto bp
cP:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
bq:
	m.StepsLeft = b - 1
	Fn1657(m, d, c)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = d
		i = l
		j = E
		k = 17
		goto a
	}
	goto br
bs:
	m.StepsLeft = b
	return
bt:
	fr = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = base.B2i32(fr == 0)
	goto bu
bv:
	if ai != 0 {
		bu = ai
		goto bB
	}
	ft = *(*int32)(unsafe.Add(a, _consts[28]))
	aj = ft
	goto bw
bx:
	m.StepsLeft = b - 1
	fv = m.T0[aj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		h = aj
		i = l
		j = ah
		k = 18
		goto a
	}
	aE = fv
	goto by
bz:
	fy = 18698088
	fz = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = fz - aE
	fA = 18698124
	fB = *(*int32)(unsafe.Add(a, _consts[30]))
	bs = fB - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bs
	bt = bs
	goto bA
bC:
	fD = *(*int32)(unsafe.Add(a, _consts[27]))
	aF = fD
	goto bD
bE:
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = aF
		i = l
		j = ah
		k = 19
		goto a
	}
	goto b
	goto b
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, en, eo, ep, eq, er, D, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var b, C, cr, an, f, ao, ap, cs, bB, eB, eC, eD, eE, eF, eG, eH int32
	var g, eI, ct, cu, bC, G, eJ, cv, eK, eL, eM, eN, aO, d, eO, eP int32
	var cw, eQ, aP, eR, cx, cy, cz, L, bD, aQ, eS, cA, eT, eU, cB, bE int32
	var bF, bG, eV, cC, eW, eX, cD, eY, eZ, cE, A, bH, H, e0, cF, y int32
	var bI, e1, e2, e3, cG, cH, cI, bJ, e4, e5, e6, e7, e8, e9, cJ, fa int32
	var fb, aR, aS, fc, fd, fe, ff, fg, fh, fi, fj, cK, fk, fl, cL, fm int32
	var fn, fo, fp, fq, fr, fs, ft, cM, fu, fv, fw, bK, fx, cN, fy, fz int32
	var cO, X, w, I, fA, fB, fC, fD, Y, fE, fF, bL, cP, aT, Z, fG int32
	var bM, u, B, cQ, fH, fI, aU, cR, cS, fJ, fK, fL, fM, fN, fO, cT int32
	var cU, cV, fP, fQ, fR, fS, aq, bN, aV, fT, cW, cX, cY, ar, fU, fV int32
	var cZ, aW, aX, bO, aa, fW, fX, fY, fZ, f0, c0, aY, P, f1, f2, aZ int32
	var f3, f4, a0, f5, f6, f7, bP, f8, f9, ga, gb, gc, c1, c2, c3, bQ int32
	var gd, ge, a1, gf, gg, bR, a2, gh, gi, gj, a3, gk, c4, bS, gl, gm int32
	var gn, gp, gq, c5, as, at, x, au, av, gr, a4, gs, bT, bU, c6, c7 int32
	var bV, ab, a5, F, gt, c8, gu, gv, c9, bW, gw, da, gx, gy, db, dc int32
	var e, gz, gA, a6, gB, gC, dd, a7, Q, gD, gE, a8, gF, gG, a9, gH int32
	var gI, gJ, bX, gK, gL, gM, gN, gO, de, df, dg, bY, gP, gQ, ba, gR int32
	var gS, dh, bb, gT, bc, gU, gV, gW, bd, gX, di, bZ, gY, gZ, g0, g1 int32
	var g2, dj, dk, R, b0, g3, g4, be, g5, bf, g6, dl, bg, g7, b1, ac int32
	var dm, dn, do, dp, b2, dq, dr, ds, b3, dt, du, g8, aw, dv, g9, bh int32
	var ha, b4, bi, hb, dw, hc, hd, J, he, bj, hf, dx, hg, hh, ax, hi int32
	var hj, hk, hl, hm, hn, bk, ho, dy, b5, hp, hq, hr, hs, ht, dz, dA int32
	var dB, hu, bl, dC, dD, hv, hw, dE, dF, dG, b6, b7, S, hx, ay, hy int32
	var bm, N, hz, az, hA, dH, hB, hC, hD, hE, hF, bn, hG, hH, hI, hJ int32
	var T, b8, ad, b9, hK, hL, hM, hN, hO, hP, hQ, hR, dI, hS, hT, dJ int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, bo, h3, h4, h5, h6, h7, dK int32
	var h8, dL, dM, h9, dN, dO, dP, bp, bq, dQ, ia, ca, br, bs, ib, aA int32
	var ic, dR, id, ie, ig, ih, ii, bt, ij, ik, il, im, U, cb, ae, cc int32
	var in, io, ip, iq, ir, is, it, iu, dS, iv, iw, dT, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, bu, iG, iH, iI, iJ, iK, dU, iL, dV, iM, dW int32
	var iN, dX, dY, aB, aC, aD, v, iO, bv, bw, iP, af, dZ, aE, d0, ag int32
	var aF, d1, d2, iQ, d3, d4, cd, iR, iS, iT, d5, d6, d7, V, iU, d8 int32
	var iV, d9, iW, ea, iX, iY, iZ, i0, ce, cf, aG, i1, cg, i2, ch, ci int32
	var eb, ah, i3, i4, cj, aH, i5, aI, ai, aJ, aK, ec, ck, ed, i6, i7 int32
	var i8, i9, ee, bx, by, cl, cm, aL, ja, ef, jb, jc, jd, cn, je, co int32
	var jf, jg, jh, eg, K, ji, jj, jk, z, jl, h, i, j, k, l, n int32
	var o, p, jm, jn, jo, jp, jq, jr, E, js, jt, ju int32
	var eh, jv, jw, q, r, W, jx, ei, ej, aj, ak, jy, jz, ek, bz, jA int64
	var el, aM, jB, jC, O, al, em, bA, aN, cp, cq, s, t int64
	_, _, _, _ = f9, gb, gL, gN
	am = 0
	eh = 0
	en = m.G1
	if en == 2 {
		goto x
	}
	b = l0
	C = l1
	cr = l2
	an = l3
	f = l4
	ao = am
	ap = am
	cs = am
	bB = am
	q = eh
	r = eh
y:
	eB = m.G1
	if eB == 2 {
		goto z
	}
	g = am
A:
	eI = m.G1
	if eI == 0 {
		goto B
	}
	bC = cr
	G = cs
C:
	eJ = m.G1
	cv = 0
	if base.B2i32(eJ == cv)|base.B2i32(g == cv) != 0 {
		goto D
	}
E:
	eL = m.G1
	if eL == 0 {
		goto F
	}
	aO = bC
	d = bB
G:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	aP = aO
I:
	eR = m.G1
	if eR == 0 {
		goto J
	}
	L = aP
	bD = an
	aQ = ap
K:
	eS = m.G1
	if eS == 0 {
		goto L
	}
	bF = bD
	bG = ao
M:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	cD = bG
O:
	eY = m.G1
	if eY == 0 {
		goto P
	}
	cE = L
Q:
	A = cE
	bH = bF
	H = cD
p:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	y = bH
	bI = aQ
S:
	e1 = m.G1
	if e1 == 0 {
		goto T
	}
	bJ = bI
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
	cN = bJ
W:
	fy = m.G1
	if fy == 0 {
		goto X
	}
	cO = H
Y:
	X = A
	w = cO
	I = cN
f:
	fA = m.G1
	if fA == 0 {
		goto Z
	}
aa:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	Y = X
ac:
	fE = m.G1
	if fE == 0 {
		goto ad
	}
	bO = Y
	aa = I
ae:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	fY = m.G1
	if fY == 0 {
		goto ah
	}
	aY = C
	P = bO
ai:
	f1 = m.G1
	if f1 == 0 {
		goto aj
	}
	aZ = aY
ak:
	f3 = m.G1
	if f3 == 0 {
		goto al
	}
	a0 = aZ
am:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	bP = aa
ao:
	f8 = m.G1
	if f8 == 0 {
		goto ap
	}
	c2 = a0
aq:
	c3 = c2
	bQ = bP
ar:
	gd = m.G1
	if gd == 0 {
		goto as
	}
	a1 = c3
at:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
av:
	bR = a1
	a2 = bQ
aw:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 8) != 0 {
		goto ax
	}
	a3 = P
ay:
	gk = m.G1
	if gk == 0 {
		goto az
	}
	bS = bR
aA:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(g == 9) != 0 {
		goto aB
	}
aC:
	gn = m.G1
	if gn == 0 {
		goto aD
	}
	as = bS
	at = a3
	x = y
	au = w
	av = a2
k:
	gr = m.G1
	if gr != 0 {
		goto aE
	}
	a4 = base.B2i32(as != 3)
aF:
	gs = m.G1
	if gs == 0 {
		goto aG
	}
	bV = a4
	ab = at
	a5 = au
	F = av
aH:
	gt = m.G1
	if gt == 0 {
		goto aI
	}
	bW = bV
aJ:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(g == 10) != 0 {
		goto aK
	}
	db = a5
aL:
	dc = bW
	e = db
aM:
	gz = m.G1
	if gz == 0 {
		goto aN
	}
	a6 = dc
aO:
	gB = m.G1
	if gB == 0 {
		goto aP
	}
	a7 = a6
	Q = ab
aQ:
	gD = m.G1
	if gD == 0 {
		goto aR
	}
	a8 = a7
aS:
	gF = m.G1
	if gF == 0 {
		goto aT
	}
	a9 = a8
aU:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 11) != 0 {
		goto aV
	}
	bX = F
aW:
	gK = m.G1
	if gK == 0 {
		goto aX
	}
	df = a9
aY:
	dg = df
	bY = bX
aZ:
	gP = m.G1
	if gP == 0 {
		goto a0
	}
	ba = dg
a1:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 12) != 0 {
		goto a2
	}
a3:
	dh = ba
	bb = bY
a4:
	gT = m.G1
	if gT == 0 {
		goto a5
	}
	bc = dh
a6:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(g == 13) != 0 {
		goto a7
	}
	bd = Q
a8:
	gX = m.G1
	if gX == 0 {
		goto a9
	}
	bZ = bc
ba:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 14) != 0 {
		goto bb
	}
bc:
	g0 = m.G1
	if g0 == 0 {
		goto bd
	}
	dk = bZ
	R = bd
	b0 = bb
be:
	g3 = m.G1
	if g3 == 0 {
		goto bf
	}
	bh = dk
bg:
	ha = m.G1
	if ha == 0 {
		goto bh
	}
	bi = bh
bi:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 15) != 0 {
		goto bj
	}
	J = b0
bk:
	he = m.G1
	if he != 0 {
		goto bl
	}
	bj = base.B2i32(uint32(J) < 4294967291)
bm:
	hf = m.G1
	if hf == 0 {
		goto bn
	}
	ax = bj
bo:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(g == 16) != 0 {
		goto bp
	}
bq:
	hk = m.G1
	if hk == 0 {
		goto br
	}
bs:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 17) != 0 {
		goto bt
	}
	bk = R
bu:
	ho = m.G1
	if ho == 0 {
		goto bv
	}
	b5 = ax
bw:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(g == 18) != 0 {
		goto bx
	}
by:
	hr = m.G1
	if hr == 0 {
		goto bz
	}
	dA = b5
	dB = bk
bA:
	hu = m.G1
	if hu == 0 {
		goto bB
	}
	dF = dA
	dG = dB
bC:
	b6 = dF
	b7 = dG
	S = J
q:
	hx = m.G1
	if hx == 0 {
		goto bD
	}
	bm = b6
	N = b7
	aj = q
	ak = r
bE:
	hz = m.G1
	if hz == 0 {
		goto bF
	}
	az = bm
bG:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(g == 19) != 0 {
		goto bH
	}
bI:
	h7 = m.G1
	if h7 == 0 {
		aB = az
		aC = N
		aD = e
		v = S
		O = aj
		al = ak
		goto g
	}
	dK = az
bJ:
	h8 = m.G1
	if h8 == 0 {
		goto bK
	}
	dP = dK
	bp = N
	bq = e
	dQ = S
	ek = aj
	bz = ak
bL:
	ia = m.G1
	if ia == 0 {
		goto bM
	}
	br = dP
	bs = dQ
	aM = ek
bN:
	ib = m.G1
	if ib == 0 {
		goto bO
	}
	aA = br
bP:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 20) != 0 {
		goto bQ
	}
bR:
	iK = m.G1
	if iK == 0 {
		aB = aA
		aC = bp
		aD = bq
		v = bs
		O = aM
		al = bz
		goto g
	}
	dU = aA
bS:
	iL = m.G1
	if iL == 0 {
		goto bT
	}
	dX = dU
	dY = bp
bU:
	aB = dX
	aC = dY
	aD = bq
	v = bs
	O = aM
	al = bz
g:
	iO = m.G1
	if iO == 0 {
		goto bV
	}
	bx = aB
	by = aC
	cl = x
	cm = f
	aL = aD
	cp = O
bW:
	ja = m.G1
	if bx != 0 {
		goto bX
	}
	ef = 1
bY:
	if ef != 0 {
		goto bZ
	}
	co = aL
b0:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(g == 22) != 0 {
		goto b1
	}
	eg = co
b2:
	K = eg
b3:
	ji = m.G1
	if ji == 0 {
		goto b4
	}
b5:
	z = by
c:
	jl = m.G1
	if jl == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 52
	er = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	et = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+32))
	jv = *(*int64)(unsafe.Add(a, uint32(D)+36))
	jw = *(*int64)(unsafe.Add(a, uint32(D)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = es
	C = eA
	cr = et
	an = eu
	f = ev
	ao = ew
	ap = ex
	cs = ey
	bB = ez
	q = jv
	r = jw
	goto y
a:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = p
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(E)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(E)+44)) = t
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 52
	m.StepsLeft = c
	return 0
z:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	g = eH
	goto A
B:
	ct = m.G0
	cu = ct - 32
	m.G0 = cu
	bC = ct
	G = cu
	goto C
D:
	m.StepsLeft = c - 1
	Fn2174(m, b)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		h = C
		i = bC
		j = an
		k = f
		l = ao
		n = ap
		o = bB
		s = q
		t = r
		p = 0
		goto a
	}
	goto E
F:
	if C != 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
		eM = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
		eN = *(*int32)(unsafe.Add(a, uint32(f)))
		aO = eN
		d = b + 176
		goto G
	}
	z = 0
	goto c
H:
	m.StepsLeft = c - 1
	eP = Fn2176(m, aO, d)
	a = m.M
	c = m.StepsLeft
	cw = 1
	eQ = m.G1
	if eQ == cw {
		h = C
		i = aO
		j = an
		k = f
		l = ao
		n = ap
		o = d
		s = q
		t = r
		p = cw
		goto a
	}
	aP = eP
	goto I
J:
	if aP != 0 {
		as = C
		at = aP
		x = an
		au = ao
		av = ap
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+16)))
	cz = 514
	L = cx
	bD = base.B2i32(cy&cz != cz)
	aQ = cy
	goto K
L:
	if bD != 0 {
		goto b7
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	eT = base.B2i32(cA != 1)
	if cA == 1 {
		eU = *(*int32)(unsafe.Add(a, uint32(L)+8))
		A = L
		bH = eT
		H = eU
		goto p
	}
b7:
	cB = 0
	bE = aQ & 1
	if bE != 0 {
		A = L
		bH = bE
		H = cB
		goto p
	}
	bF = bE
	bG = cB
	goto M
N:
	cC = 1
	m.StepsLeft = c - 1
	eW = Fn1671(m, L, cC)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == cC {
		h = C
		i = L
		j = bF
		k = f
		l = bG
		n = aQ
		o = d
		s = q
		t = r
		p = 2
		goto a
	}
	cD = eW
	goto O
P:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = eZ
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	y = cF
	bI = base.B2i32(cF&2 == 0)
	goto S
T:
	if bI != 0 {
		goto b8
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	if e2 == 1 {
		e3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
		X = A
		w = H
		I = e3
		goto f
	}
b8:
	if y&16 != 0 {
		goto b9
	}
	cI = 0
	if y&1 != 0 {
		X = A
		w = H
		I = cI
		goto f
	}
	bJ = cI
	goto U
b9:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y&1024 == 0 {
		X = A
		w = H
		I = cG
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	X = cH
	w = H
	I = cG + cH
	goto f
V:
	e5 = m.G1
	if e5 == 2 {
		goto ca
	}
	aR = A
	aS = 1
cb:
	fc = m.G1
	fd = m.G1
	if fd == 2 {
		goto cc
	}
	cK = 0
cd:
	if base.B2i32(fc == 0)|base.B2i32(cK == 0) != 0 {
		goto ce
	}
	cL = aS
cf:
	fm = m.G1
	if fm == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fx = m.G1
	if fx == 1 {
		h = C
		i = A
		j = y
		k = f
		l = H
		n = bJ
		o = d
		s = q
		t = r
		p = 3
		goto a
	}
	cN = bK
	goto W
ca:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fb = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aR = fa
	aS = fb
	goto cb
ch:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aR
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aS
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	bK = 0
	goto l
cc:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cK = fj
	goto cd
ce:
	m.StepsLeft = c - 1
	fk = Fn1671(m, aR, aS)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto ch
	}
	cL = fk
	goto cf
cg:
	if cL != 0 {
		fn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
		bK = fn
		goto l
	}
	bK = 0
	goto l
X:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cO = fz
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	if w != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	z = 0
	goto c
ab:
	m.StepsLeft = c - 1
	fC = Fn2177(m, d, 0)
	a = m.M
	c = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		h = C
		i = X
		j = y
		k = f
		l = w
		n = I
		o = d
		s = q
		t = r
		p = 4
		goto a
	}
	Y = fC
	goto ac
ad:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
	if fF != 0 {
		aW = Y
		aX = I
		goto m
	}
	if Y <= 0 {
		aW = Y
		aX = I
		goto m
	}
	bL = Y - 1
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cP = 1
	aT = bL + cP
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bL+w+cP))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[31]))))
	if fG != 0 {
		bL = aT
		goto ci
	}
	if Z == 0 {
		as = C
		at = aT
		x = y
		au = w
		av = Z
		goto k
	}
	bM = aT + w
	u = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = bM + u
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch cQ - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto cj
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto b
	case 38:
		goto ck
	default:
	}
	switch cQ - 194 {
	case 0:
		goto cl
	default:
	case 31:
		goto cm
	case 32:
		goto cn
	case 33:
		goto co
	case 45:
		goto cp
	}
b:
	ar = u + aT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w+ar))))
	if fU != 0 {
		goto cq
	}
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+213)) = uint8(fV)
	cZ = base.B2i32(0 < ar)
	if 0 < ar {
		as = C
		at = cZ
		x = y
		au = w
		av = Z
		goto k
	}
	aW = cZ
	aX = Z
m:
	bO = aW
	aa = aX
	goto ae
cr:
	aq = u + 2
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = bM + aq
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if aV != 226 {
		goto ct
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bN+1))))
	if fT != 128 {
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bN+2))))
	if cW&254 == 168 {
		goto cu
	}
n:
	aq = aq + 1
	goto cs
cl:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fS != 160 {
		goto b
	}
	u = u + 2
	goto d
cm:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fQ != 154 {
		goto b
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fR != 128 {
		goto b
	}
	u = u + 3
	goto d
cn:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	switch fO - 128 {
	case 0:
		goto cv
	case 1:
		goto cw
	default:
		goto b
	}
co:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fM != 128 {
		goto b
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fN != 128 {
		goto b
	}
	u = u + 3
	goto d
cp:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fK != 187 {
		goto b
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fL != 191 {
		goto b
	}
	u = u + 3
	goto d
ck:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	switch fH - 42 {
	case 0:
		goto cx
	default:
		goto b
	case 5:
		goto cr
	}
cj:
	u = u + 1
	goto d
cx:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fI == 0 {
		goto b
	}
	aU = u + 4
cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = bM + aU
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR-1))))
	if cS != 47 {
		goto cz
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR-2))))
	if fJ == 42 {
		u = aU
		goto d
	}
cA:
	aU = aU + 1
	goto cy
cz:
	if cS == 0 {
		goto b
	}
	goto cA
cw:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fP != 159 {
		goto b
	}
	u = u + 3
	goto d
cv:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if 0 <= base.I32_extend8_s(cT) {
		goto b
	}
	cU = cT & 255
	if 139 <= uint32(cU) {
		goto cB
	}
cC:
	u = u + 3
	goto d
cB:
	cV = cU - 168
	if 7 < uint32(cV) {
		goto b
	}
	if int32(1)<<(uint(cV)%32)&131 == 0 {
		goto b
	}
	goto cC
r:
	u = cX + base.B2i32(cY != 0)
	goto d
cu:
	cX = aq + 2
	cY = cW
	goto r
ct:
	if 13 < uint32(aV) {
		goto n
	}
	if int32(1)<<(uint(aV)%32)&9217 == 0 {
		goto n
	}
	cX = aq
	cY = aV
	goto r
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ar
	aW = ar
	aX = Z
	goto m
af:
	m.StepsLeft = c - 1
	Fn2179(m, d)
	a = m.M
	c = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = C
		i = bO
		j = y
		k = f
		l = w
		n = aa
		o = d
		s = q
		t = r
		p = 5
		goto a
	}
	goto ag
ah:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
	if fZ == 0 {
		f0 = *(*int32)(unsafe.Add(a, uint32(b)))
		c0 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
		aY = base.B2i32(c0 == 0)
		P = c0
		goto ai
	}
	z = 7
	goto c
aj:
	if aY != 0 {
		bR = aY
		a2 = aa
		goto aw
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[26]))
	aZ = base.B2i32(f2 == 0)
	goto ak
al:
	if aZ != 0 {
		c3 = aZ
		bQ = aa
		goto ar
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[28]))
	a0 = f4
	goto am
an:
	m.StepsLeft = c - 1
	f6 = m.T0[a0].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		h = a0
		i = P
		j = y
		k = f
		l = w
		n = aa
		o = d
		s = q
		t = r
		p = 6
		goto a
	}
	bP = f6
	goto ao
ap:
	f9 = 18698088
	ga = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ga - bP
	gb = 18698124
	gc = *(*int32)(unsafe.Add(a, _consts[30]))
	c1 = gc - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = c1
	c2 = c1
	goto aq
as:
	ge = *(*int32)(unsafe.Add(a, _consts[27]))
	a1 = ge
	goto at
au:
	m.StepsLeft = c - 1
	m.T0[a1].(func(*base.Module, int32))(m, P)
	a = m.M
	c = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = a1
		i = P
		j = y
		k = f
		l = w
		n = bQ
		o = d
		s = q
		t = r
		p = 7
		goto a
	}
	goto av
ax:
	m.StepsLeft = c - 1
	gi = Fn1683(m, 16923216, 0)
	a = m.M
	c = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		h = bR
		i = P
		j = y
		k = f
		l = w
		n = a2
		o = d
		s = q
		t = r
		p = 8
		goto a
	}
	a3 = gi
	goto ay
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = a3
	bS = c4
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn2174(m, b)
	a = m.M
	c = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = bS
		i = a3
		j = y
		k = f
		l = w
		n = a2
		o = d
		s = q
		t = r
		p = 9
		goto a
	}
	goto aC
aD:
	gp = *(*int32)(unsafe.Add(a, uint32(b)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	if gq != 0 {
		goto cD
	}
	c5 = 7
cE:
	z = c5
	goto c
cD:
	c5 = 1
	goto cE
aE:
	a4 = as
	goto aF
aG:
	if a4 != 0 {
		dP = a4
		bp = at
		bq = au
		dQ = av
		ek = q
		bz = r
		goto bL
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bU == bT {
		z = bT
		goto c
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+16)))
	c7 = 514
	bV = base.B2i32(c6&c7 != c7)
	ab = bT
	a5 = c6
	F = bU
	goto aH
aI:
	if bV != 0 {
		goto cF
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	gu = base.B2i32(c8 != 1)
	if c8 == 1 {
		gv = *(*int32)(unsafe.Add(a, uint32(F)+8))
		dc = gu
		e = gv
		goto aM
	}
cF:
	c9 = a5 & 1
	if c9 != 0 {
		z = ab
		goto c
	}
	bW = c9
	goto aJ
aK:
	da = 1
	m.StepsLeft = c - 1
	gx = Fn1671(m, F, da)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == da {
		h = bW
		i = ab
		j = x
		k = f
		l = a5
		n = F
		o = d
		s = q
		t = r
		p = 10
		goto a
	}
	db = gx
	goto aL
aN:
	if e == 0 {
		z = ab
		goto c
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a6 = base.B2i32(gA == 36)
	goto aO
aP:
	if a6 != 0 {
		dk = a6
		R = ab
		b0 = F
		goto be
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	a7 = base.B2i32(dd == 0)
	Q = dd
	goto aQ
aR:
	if a7 != 0 {
		dh = a7
		bb = F
		goto a4
	}
	gE = *(*int32)(unsafe.Add(a, _consts[26]))
	a8 = base.B2i32(gE == 0)
	goto aS
aT:
	if a8 != 0 {
		dg = a8
		bY = F
		goto aZ
	}
	gG = *(*int32)(unsafe.Add(a, _consts[28]))
	a9 = gG
	goto aU
aV:
	m.StepsLeft = c - 1
	gI = m.T0[a9].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	c = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		h = a9
		i = Q
		j = x
		k = f
		l = e
		n = F
		o = d
		s = q
		t = r
		p = 11
		goto a
	}
	bX = gI
	goto aW
aX:
	gL = 18698088
	gM = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = gM - bX
	gN = 18698124
	gO = *(*int32)(unsafe.Add(a, _consts[30]))
	de = gO - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = de
	df = de
	goto aY
a0:
	gQ = *(*int32)(unsafe.Add(a, _consts[27]))
	ba = gQ
	goto a1
a2:
	m.StepsLeft = c - 1
	m.T0[ba].(func(*base.Module, int32))(m, Q)
	a = m.M
	c = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		h = ba
		i = Q
		j = x
		k = f
		l = e
		n = bY
		o = d
		s = q
		t = r
		p = 12
		goto a
	}
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = e
	bc = G + 16
	goto a6
a7:
	m.StepsLeft = c - 1
	gV = Fn1683(m, 16921846, bc)
	a = m.M
	c = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		h = bc
		i = Q
		j = x
		k = f
		l = e
		n = bb
		o = d
		s = q
		t = r
		p = 13
		goto a
	}
	bd = gV
	goto a8
a9:
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = bd
	bZ = di
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn2174(m, b)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		h = bZ
		i = bd
		j = x
		k = f
		l = e
		n = bb
		o = d
		s = q
		t = r
		p = 14
		goto a
	}
	goto bc
bd:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+8))
	if g2 != 0 {
		goto cG
	}
	dj = 7
cH:
	z = dj
	goto c
cG:
	dj = 1
	goto cH
bf:
	if e&3 == 0 {
		ac = e
		goto h
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g4 == 0 {
		goto cI
	}
	be = e + 1
	if be&3 == 0 {
		ac = be
		goto h
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if g5 == 0 {
		aw = be
		goto i
	}
	bf = e + 2
	if bf&3 == 0 {
		ac = bf
		goto h
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if g6 == 0 {
		aw = bf
		goto i
	}
	dl = 3
	bg = e + dl
	if bg&dl == 0 {
		ac = bg
		goto h
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if g7 == 0 {
		aw = bg
		goto i
	}
	b1 = e + 4
	if b1&3 != 0 {
		aw = b1
		goto i
	}
	ac = b1
h:
	dm = ac - 5
	dn = ac - 4
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	do = 4
	dp = dm + do
	b2 = dn + do
	dq = *(*int32)(unsafe.Add(a, uint32(b2)))
	dr = -2139062144
	if (16843008-dq|dq)&dr == dr {
		dm = dp
		dn = b2
		goto cJ
	}
	ds = dp
	b3 = b2
cK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dt = 1
	du = ds + dt
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if g8 != 0 {
		ds = du
		b3 = b3 + dt
		goto cK
	}
	aw = du
i:
	dv = aw - e
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dv & 1073741823
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bh = g9
	goto bg
cI:
	dv = 0
	goto cL
bh:
	if bh != 0 {
		bi = e + 1
		goto bi
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	b6 = bh
	b7 = R
	S = b4
	goto q
bj:
	dw = 0
	m.StepsLeft = c - 1
	hc = Fn2180(m, d, dw, bi, dw)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		h = bi
		i = R
		j = x
		k = f
		l = e
		n = b0
		o = d
		s = q
		t = r
		p = 15
		goto a
	}
	J = hc
	goto bk
bl:
	bj = bi
	goto bm
bn:
	if bj != 0 {
		dA = bj
		dB = R
		goto bA
	}
	if J != -2 {
		hg = *(*int32)(unsafe.Add(a, uint32(b)))
		hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
		ax = hh
		goto bo
	}
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dx)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	z = dx
	goto c
bp:
	m.StepsLeft = c - 1
	Fn1665(m, ax)
	a = m.M
	c = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		h = ax
		i = R
		j = x
		k = f
		l = e
		n = J
		o = d
		s = q
		t = r
		p = 16
		goto a
	}
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	goto bs
bt:
	m.StepsLeft = c - 1
	hm = Fn1683(m, 16921846, G)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		h = ax
		i = R
		j = x
		k = f
		l = e
		n = J
		o = d
		s = q
		t = r
		p = 17
		goto a
	}
	bk = hm
	goto bu
bv:
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = bk
	b5 = dy
	goto bw
bx:
	m.StepsLeft = c - 1
	Fn2174(m, b)
	a = m.M
	c = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		h = b5
		i = bk
		j = x
		k = f
		l = e
		n = J
		o = d
		s = q
		t = r
		p = 18
		goto a
	}
	goto by
bz:
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+8))
	if ht != 0 {
		goto cM
	}
	dz = 7
cN:
	z = dz
	goto c
cM:
	dz = 1
	goto cN
bB:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dC = 0
	dD = base.B2i32(bl == dC)
	if dD != dC {
		hw = 11
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(hw)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
		dE = *(*int32)(unsafe.Add(a, uint32(b)+228))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE
		dF = dE
		dG = bl
		goto bC
	}
	hv = 12
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	b6 = dD
	b7 = bl
	S = J
	goto q
bD:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hy = base.B2i32(ay == 0)
	if ay == 0 {
		aB = hy
		aC = ay
		aD = e
		v = S
		O = q
		al = r
		goto g
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ei = base.I64_extend_i32_u(ay)
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bm = base.B2i32(uint64(ei+ej) < uint64(jx))
	N = ay
	aj = ei
	ak = ej
	goto bE
bF:
	if bm != 0 {
		dK = bm
		goto bJ
	}
	az = b + 48
	goto bG
bH:
	dH = 0
	hB = m.G1
	if hB == 2 {
		goto cO
	}
	T = az
	b8 = e
	ad = N
	b9 = dH
cP:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto cQ
	}
	dI = dH
cR:
	if base.B2i32(hK == 0)|base.B2i32(dI == 0) != 0 {
		goto cS
	}
	dJ = b9
cT:
	hU = m.G1
	if dJ|hU == 0 {
		goto cU
	}
s:
	h6 = m.G1
	if h6 == 1 {
		h = az
		i = N
		j = x
		k = f
		l = e
		n = S
		o = d
		s = aj
		t = ak
		p = 19
		goto a
	}
	goto bI
cO:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 16
	hF = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bn)))
	hH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	T = hG
	b8 = hH
	ad = hI
	b9 = hJ
	goto cP
cV:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = T
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = b9
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 16
	goto s
cQ:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	dI = hR
	goto cR
cS:
	m.StepsLeft = c - 1
	hS = Fn2204(m, T, ad)
	a = m.M
	c = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		goto cV
	}
	dJ = hS
	goto cT
cU:
	if ad != 0 {
		goto cW
	}
cX:
	jy = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = jy + base.I64_extend_i32_u(ad)
	goto s
cW:
	hV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(T)+16))
	base.MemoryCopy(m, hV+hW, b8, ad)
	goto cX
bK:
	dL = 0
	dM = base.B2i32(N == dL)
	if dM == dL {
		goto cY
	}
	dO = dM
cZ:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jz + aj
	aB = dO
	aC = N
	aD = e
	v = S
	O = aj
	al = ak
	goto g
cY:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dN = h9 + base.I32_wrap_i64(ak)
	base.MemoryCopy(m, dN, e, N)
	dO = dN
	goto cZ
bM:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	jA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	el = *(*int64)(unsafe.Add(a, uint32(b)+64))
	br = base.B2i32(uint64(el+1) < uint64(jA))
	bs = ca
	aM = el
	goto bN
bO:
	if br != 0 {
		dU = br
		goto bS
	}
	aA = b + 48
	goto bP
bQ:
	dR = 0
	id = m.G1
	if id == 2 {
		goto c0
	}
	U = aA
	cb = 16979864
	ae = 1
	cc = dR
c1:
	in = m.G1
	io = m.G1
	if io == 2 {
		goto c2
	}
	dS = dR
c3:
	if base.B2i32(in == 0)|base.B2i32(dS == 0) != 0 {
		goto c4
	}
	dT = cc
c5:
	ix = m.G1
	if dT|ix == 0 {
		goto c6
	}
t:
	iJ = m.G1
	if iJ == 1 {
		h = aA
		i = bp
		j = x
		k = f
		l = bq
		n = bs
		o = d
		s = aM
		t = bz
		p = 20
		goto a
	}
	goto bR
c0:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 16
	ii = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(bt)))
	ik = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	il = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	U = ij
	cb = ik
	ae = il
	cc = im
	goto c1
c7:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = U
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cc
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 16
	goto t
c2:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	dS = iu
	goto c3
c4:
	m.StepsLeft = c - 1
	iv = Fn2204(m, U, ae)
	a = m.M
	c = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto c7
	}
	dT = iv
	goto c5
c6:
	if ae != 0 {
		goto c8
	}
c9:
	jB = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = jB + base.I64_extend_i32_u(ae)
	goto t
c8:
	iy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	base.MemoryCopy(m, iy+iz, cb, ae)
	goto c9
bT:
	dV = base.I32_wrap_i64(aM)
	iM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dW = dV + iM
	iN = 36
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(iN)
	jC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jC + 1
	dX = dW
	dY = dV
	goto bU
bV:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(bw) <= uint32(v) {
		goto da
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+af))))
	aE = int32(uint32(dZ) >> 4)
	if 192 <= uint32(dZ) {
		goto db
	}
	cj = 1
	aH = aE
dc:
	bA = base.I64_extend_i32_u(cj) + (base.I64_extend_i32_u(v) + base.I64_extend_i32_u(aH)&255)
	if uint64(bA) <= uint64(base.I64_extend_i32_u(bw)) {
		goto u
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint64(bA) <= uint64(base.I64_extend_i32_u(bw-i5)) {
		goto u
	}
	aI = 0
	ai = af
	aJ = aH
	aK = bv
	aN = bA
j:
	ec = aI + v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + ec
	ck = 0
	ed = ai + v
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if uint32(i6&15) < 11 {
		z = ck
		goto c
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if i7 != 0 {
		z = ck
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	i9 = i8 & 15
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(i9)
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bx = base.B2i32(ee == 0)
	by = ck
	cl = ai
	cm = aJ
	aL = ee
	cp = aN
	goto bW
da:
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = 0
	ai = iP
	aJ = f
	aK = bv
	aN = O
	goto j
db:
	if aE == 12 {
		goto dd
	}
	ag = G + 28
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch aE - 13 {
	case 0:
		goto de
	case 1:
		goto df
	default:
	}
	d5 = v + 8
	if uint32(aF) <= uint32(d5) {
		goto dg
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = d7 + v
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	if iU != 0 {
		goto dh
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	if iV != 0 {
		goto di
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	if iW != 0 {
		goto dj
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(V+4))))
	if iX != 0 {
		ch = 0
		ci = 0
		goto v
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(V+6))))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	ce = iY<<16 | iZ<<24 | i0<<8
	cf = d5 + d7
	aG = 9
w:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = ce | i1
	em = base.I64_extend_i32_u(aG) + (base.I64_extend_i32_u(cg) + base.I64_extend_i32_u(v))
	if uint64(em) <= uint64(base.I64_extend_i32_u(aF)) {
		ch = aG
		ci = cg
		goto v
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint64(base.I64_extend_i32_u(aF-i2)) < uint64(em) {
		goto o
	}
	ch = aG
	ci = cg
v:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	ah = ch
e:
	i3 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aI = ah
	ai = af
	aJ = aE
	aK = i3
	aN = O
	goto j
dk:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+af))))
	cj = 2
	aH = i4
	goto dc
dd:
	d0 = v + 1
	if uint32(d0) < uint32(bw) {
		goto dk
	}
	aI = 0
	ai = af
	aJ = aE
	aK = bv
	aN = O
	goto j
o:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = eb
	ah = eb
	goto e
df:
	d3 = v + 4
	if uint32(aF) <= uint32(d3) {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = d4 + v
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(cd+2))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(cd+1))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(cd+3))))
	ce = iR<<16 | iS<<24 | iT<<8
	cf = d3 + d4
	aG = 5
	goto w
de:
	d1 = v + 2
	if uint32(aF) <= uint32(d1) {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+d2+1))))
	ce = iQ << 8
	cf = d2 + d1
	aG = 3
	goto w
dg:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	ah = d6
	goto e
dh:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = d8
	ah = d8
	goto e
di:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = d9
	ah = d9
	goto e
dj:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	ah = ea
	goto e
u:
	aI = cj
	ai = af
	aJ = aH
	aK = aH & 255
	aN = bA
	goto j
bX:
	ef = ja
	goto bY
bZ:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(g == 21) != 0 {
		goto dl
	}
	cn = aL
dm:
	je = m.G1
	if je == 0 {
		K = cn
		goto b3
	}
	co = cn
	goto b0
dl:
	m.StepsLeft = c - 1
	jc = Fn1678(m, aL, 24)
	a = m.M
	c = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		h = bx
		i = by
		j = cl
		k = cm
		l = aL
		n = v
		o = d
		s = cp
		t = al
		p = 21
		goto a
	}
	cn = jc
	goto dm
b1:
	m.StepsLeft = c - 1
	jg = Fn1663(m, 24)
	a = m.M
	c = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = bx
		i = by
		j = cl
		k = cm
		l = co
		n = v
		o = d
		s = cp
		t = al
		p = 22
		goto a
	}
	eg = jg
	goto b2
b4:
	if K != 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = cq
		*(*int64)(unsafe.Add(a, uint32(K))) = cq
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = cq
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967297
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
		jj = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = jj
		jk = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(K))) = jk
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	z = 7
	goto c
b6:
	m.G0 = G + 32
	m.StepsLeft = c
	return z
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, hY, hZ, h0, h1, h2, d, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, f, i, W, du, fh int32
	var ay, fi, aV, dv, l, dw, n, O, X, o, P, fj, p, Q, R, io int32
	var ip, iq, ir, is, it, iu, S, iv, iw, fk, fl, ix, b3, c, g, iy int32
	var iz, dx, iA, iB, iC, b4, aW, ad, ah, iD, fm, iE, fn, dy, iF, iG int32
	var b5, iH, fo, dz, iI, fp, aX, b6, iJ, fq, fr, fs, ft, fu, az, aA int32
	var fv, b7, iK, iL, iM, iN, b8, iO, aY, iP, iQ, fw, iR, b9, iS, fx int32
	var fy, dA, iT, fz, ca, fA, fB, fC, fD, dB, fE, dC, dD, iU, iV, fF int32
	var iW, iX, fG, fH, aZ, cb, a0, T, U, Y, iY, a1, dE, iZ, fI, fJ int32
	var fK, i0, cc, aB, a2, i1, i2, i3, V, i4, dF, fL, cd, fM, i5, an int32
	var ce, a3, fN, dG, fO, i6, fP, fQ, fR, i7, ao, fS, fT, a4, i8, i9 int32
	var ja, ai, cf, jb, jc, a5, jd, fU, je, jf, jg, jh, ji, jj, aC, jk int32
	var fV, dH, jl, jm, jn, fW, fX, jo, jp, fY, fZ, a6, f0, a7, jq, dI int32
	var jr, f1, aD, cg, dJ, js, jt, ju, Z, jv, ch, ci, jw, aE, cj, ck int32
	var f2, dK, f3, jx, f4, f5, f6, jy, dL, dM, dN, f7, dO, jz, dP, dQ int32
	var f8, f9, ga, gb, gc, gd, ge, gf, dR, dS, cl, aF, a8, dT, a9, ba int32
	var bb, bc, jA, aG, dU, bd, cm, gg, cn, gh, jB, gi, dV, dW, dX, dY int32
	var co, dZ, d0, d1, d2, d3, d4, jC, jD, d5, d6, cp, aa, d7, aH, d8 int32
	var aI, d9, be, ea, jE, gj, gk, eb, gl, gm, gn, gp, ec, ap, gq, gr int32
	var jF, jG, gs, gt, gu, gv, ed, jH, gw, gx, gy, gz, cq, gA, jI, jJ int32
	var ee, bf, cr, gB, ef, gC, gD, jK, gE, gF, eg, eh, gG, ei, bg, cs int32
	var bh, aJ, aK, ct, cu, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cv, cw, cx, aj, bi, cy, aq, cz, cA, cB, cC, cD, ej, cE, jL, ek int32
	var gS, gT, jM, bj, gU, gV, cF, jN, el, em, en, gW, jO, jP, gX, cG int32
	var eo, gY, jQ, jR, gZ, g0, ep, g1, g2, g3, eq, g4, jS, jT, g5, g6 int32
	var g7, g8, g9, ha, hb, cH, jU, jV, er, es, et, hc, jW, jX, hd, he int32
	var eu, hf, hg, cI, ev, ew, hh, hi, hj, hk, hl, hm, hn, ho, ex, ey int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, jY, cV, hp, jZ int32
	var hq, hr, hs, ht, ae, ar, hu, cW, cX, aL, as, cY, cZ, at, aM, c0 int32
	var af, c1, ak, ag, au, aN, av, aO, ez, j0, c2, j1, j2, c3, hv, hw int32
	var aw, hx, hy, hz, c4, eA, c5, c6, aP, j3, hA, j4, c7, aQ, j5, c8 int32
	var j6, hB, hC, hD, hE, hF, bk, hG, c9, da, ab, aR, j7, eB, j8, j9 int32
	var ka, db, kb, kc, eC, kd, dc, dd, eD, de, ke, kf, hH, eE, kg, eF int32
	var hI, eG, hJ, df, al, bl, dg, kh, hK, eH, ki, kj, kk, hL, eI, kl int32
	var km, hM, eJ, kn, ko, bm, bn, bo, bp, kp, eK, hN, dh, di, dj, dk int32
	var dl, dm, kq, eL, hO, kr, ks, hP, bq, br, eM, ax, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, kt, hQ, dn, hR, eN int32
	var eO, eP, ku, do, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, kv, kw, fa, bH, bI, aS, bJ, j int32
	var k, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, kx int32
	var dp, ky, kz, kA, kB, kC, kD, hS, hT, fb, kE, kF, kG, fc, kH, kI int32
	var dq, kJ, kK, dr, kL, kM, kN, fd, kO, kP, kQ, kR, kS, hU, hV, hW int32
	var hX, kT, kU, fe, kV, kW, N, kX, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, kY, kZ, k0 int32
	var k1, k2, k3, e, k4, k5, k6 int32
	var k7, am, aT, bX, bY, bZ, ff, b0, ds, dt, aU, b1, fg, b2, L int64
	_, _ = kP, kR
	h = 0
	hY = m.G1
	if hY == 2 {
		goto v
	}
	f = l0
	i = l1
	W = l2
	du = h
	fh = h
	ay = h
	fi = h
	aV = h
	dv = h
	l = h
	dw = h
	n = h
	O = h
	X = h
	o = h
	P = h
	fj = h
	p = h
	Q = h
	R = h
	am = 0
w:
	io = m.G1
	if io == 2 {
		goto x
	}
	S = h
y:
	iv = m.G1
	if iv == 0 {
		goto z
	}
	b3 = fh
	c = fi
	g = fj
A:
	iy = m.G1
	if iy == 0 {
		goto B
	}
	b4 = du
	aW = b3
	ad = dv
	ah = dw
C:
	iD = m.G1
	if aW != 0 {
		goto D
	}
	fm = 1
E:
	if fm != 0 {
		goto F
	}
	dz = aV
G:
	iI = m.G1
	if iI == 0 {
		goto H
	}
	aX = b4
	b6 = aW
I:
	iJ = m.G1
	if iJ == 0 {
		goto J
	}
	fs = aX
	ft = b6
	fu = ay
K:
	az = fs
	aA = ft
	fv = fu
	b7 = dz
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = m.G1
	if iK == 0 {
		goto M
	}
	b8 = fv
N:
	iO = m.G1
	if iO == 0 {
		goto O
	}
	aY = b8
P:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(S == 1) != 0 {
		goto Q
	}
	b9 = b7
R:
	iS = m.G1
	if b9 != 0 {
		goto S
	}
	fx = 1
T:
	if fx == 0 {
		dV = W
		dW = az
		dX = aA
		dY = aY
		co = b9
		dZ = ad
		d0 = l
		d1 = ah
		d2 = n
		d3 = X
		d4 = p
		ff = am
		goto i
	}
	fy = aY
	dA = b9
U:
	iT = m.G1
	if iT == 0 {
		goto V
	}
	fB = az
	fC = aA
	fD = fy
W:
	dB = fB
	fE = fC
	dC = fD
	dD = dA
X:
	iU = m.G1
	if iU == 0 {
		goto Y
	}
	fH = fE
Z:
	aZ = dB
	cb = fH
	a0 = dC
	T = dD
	U = ad
	Y = ah
j:
	iY = m.G1
	if iY == 0 {
		goto aa
	}
	dE = cb
ab:
	iZ = m.G1
	if iZ == 0 {
		goto ac
	}
	cc = W
	aB = aZ
	a2 = dE
	aT = am
ad:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(S == 2) != 0 {
		goto ae
	}
	V = a0
af:
	i4 = m.G1
	if i4 == 0 {
		goto ag
	}
	ao = cc
	fS = aB
	fT = a2
	a4 = V
	bX = aT
ah:
	i8 = m.G1
	if i8 == 0 {
		goto ai
	}
	ai = fS
	cf = fT
aj:
	jb = m.G1
	if jb == 0 {
		goto ak
	}
	a5 = cf
al:
	jd = m.G1
	if a5 != 0 {
		goto am
	}
	fU = 1
an:
	if fU != 0 {
		goto ao
	}
ap:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(S == 4) != 0 {
		goto aq
	}
	aC = X
ar:
	jk = m.G1
	if jk == 0 {
		goto as
	}
	dH = a5
at:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(S == 5) != 0 {
		goto au
	}
av:
	jn = m.G1
	if jn == 0 {
		N = g
		goto b
	}
	fW = dH
	fX = aC
aw:
	jo = m.G1
	if jo == 0 {
		goto ax
	}
	fY = ao
	fZ = fX
ay:
	a6 = fY
	f0 = fW
	a7 = fZ
az:
	jq = m.G1
	if jq == 0 {
		goto aA
	}
	aD = ai
	cg = f0
	dJ = a4
	bY = bX
aB:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(S == 6) != 0 {
		goto aC
	}
	Z = dJ
aD:
	jv = m.G1
	if jv == 0 {
		goto aE
	}
	f8 = a6
	f9 = aD
	ga = cg
	gb = T
	gc = U
	gd = l
	ge = n
	gf = p
aF:
	dR = f8
	dS = f9
	cl = ga
	aF = Z
	a8 = gb
	dT = gc
	a9 = gd
	ba = ge
	bb = a7
	bc = gf
	bZ = bY
k:
	jA = m.G1
	if jA == 0 {
		goto aG
	}
	dV = dR
	dW = dS
	dX = cl
	dY = aF
	co = a8
	dZ = dT
	d0 = a9
	d1 = Y
	d2 = ba
	d3 = bb
	d4 = bc
	ff = bZ
i:
	jC = m.G1
	if jC == 0 {
		goto aH
	}
	d5 = dV
	d6 = dW
	cp = dX
	aa = dY
	d7 = co
	aH = dZ
	d8 = d0
	aI = d1
	d9 = d2
	be = d3
	ea = d4
	b0 = ff
l:
	jE = m.G1
	if jE == 0 {
		goto aI
	}
	gI = d5
	gJ = d6
	gK = cp
	gL = d7
	gM = d8
	gN = d9
	gO = O
	gP = o
	gQ = P
	gR = ea
aJ:
	cv = gI
	cw = gJ
	cx = gK
	aj = aa
	bi = gL
	cy = aH
	aq = gM
	cz = aI
	cA = gN
	cB = gO
	cC = be
	cD = gP
	ej = gQ
	cE = gR
	ds = b0
m:
	jL = m.G1
	if jL != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	ek = Fn1846(m, c, aj, aq)
	a = m.M
	b = m.StepsLeft
	gS = 0
	gT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gS < gT {
		goto aL
	}
aM:
	cI = 0
aN:
	if cI == 0 {
		goto aO
	}
	hh = cv
	hi = cx
	hj = cI
aP:
	hk = hh
	hl = hi
	hm = hj
	hn = ek
	ho = 0
aQ:
	ex = hk
	ey = cw
	cJ = hl
	cK = aj
	cL = bi
	cM = cy
	cN = hm
	cO = cz
	cP = cB
	cQ = cC
	cR = cD
	cS = hn
	cT = cE
	dt = ds
	cU = ho
n:
	jY = m.G1
	if jY == 0 {
		goto aR
	}
	hq = ex
	hr = ey
	hs = cR
	ht = Q
aS:
	ae = f
	ar = i
	hu = hq
	cW = hr
	cX = cJ
	aL = cK
	as = c
	cY = cL
	cZ = cM
	at = cN
	aM = S
	c0 = cO
	af = cU
	c1 = cP
	ak = cQ
	ag = hs
	au = cS
	aN = g
	av = cT
	aO = ht
	ez = R
	aU = dt
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if j0 != 0 {
		goto aU
	}
	c2 = base.B2i32(ak < 0)
aV:
	j1 = m.G1
	if j1 == 0 {
		goto aW
	}
	hw = c2
	aw = c0
	hx = ez
aX:
	hy = hw
	hz = cW
	c4 = cX
	eA = cY
	c5 = cZ
	c6 = c1
	aP = hx
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = m.G1
	if j3 == 0 {
		goto aZ
	}
	c7 = hy
	aQ = hz
a0:
	j5 = m.G1
	if j5 == 0 {
		goto a1
	}
	hD = c7
	hE = c4
	hF = eA
	bk = c6
a2:
	hG = hD
	c9 = aQ
	da = hE
	ab = hF
	aR = c5
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = m.G1
	if j7 != 0 {
		goto a4
	}
	eB = bk | base.B2i32(ab == at)
a5:
	j8 = m.G1
	if j8 == 0 {
		goto a6
	}
	df = eB
	al = c9
	bl = da
	dg = aR
a7:
	kh = m.G1
	if kh == 0 {
		goto a8
	}
	eH = df
a9:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(aM == 7) != 0 {
		goto ba
	}
	hL = eH
bb:
	eI = hL
o:
	kl = m.G1
	if kl == 0 {
		goto bc
	}
	eJ = eI
bd:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(aM == 8) != 0 {
		goto be
	}
bf:
	bm = eJ
	bn = al
	bo = bl
	bp = dg
c:
	kp = m.G1
	if kp == 0 {
		goto bg
	}
	hN = ab
bh:
	dh = bm
	di = bn
	dj = bo
	dk = hN
	dl = bp
	dm = bk
p:
	kq = m.G1
	if kq == 0 {
		goto bi
	}
	hO = aP
bj:
	kr = m.G1
	if kr == 0 {
		goto bk
	}
	hP = di
bl:
	bq = ae
	br = ar
	eM = dh
	ax = hP
	bs = dj
	bt = aL
	bu = as
	bv = dk
	bw = dl
	bx = at
	by = aM
	bz = aw
	bA = af
	bB = dm
	bC = ak
	bD = au
	bE = aN
	bF = av
	bG = hO
	b1 = aU
q:
	kt = m.G1
	if kt == 0 {
		goto bm
	}
	eN = eM
	eO = ag
	eP = aO
bn:
	ku = m.G1
	if ku == 0 {
		fa = bq
		bH = br
		bI = eN
		aS = ax
		bJ = bs
		j = bt
		k = bu
		bK = bv
		bL = bw
		bM = bx
		bN = by
		bO = bz
		bP = bA
		bQ = bB
		bR = bC
		bS = eO
		bT = bD
		ac = bE
		bU = bF
		bV = eP
		bW = bG
		b2 = b1
		goto r
	}
	do = bq
	eQ = br
	eR = eN
	eS = ax
	eT = bs
	eU = bt
	eV = bu
	eW = bv
	eX = bw
	eY = bx
	eZ = by
	e0 = bz
	e1 = bA
	e2 = bB
	e3 = bC
	e4 = eO
	e5 = bD
	e6 = bE
	e7 = bF
	e8 = eP
	e9 = bG
	fg = b1
bo:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(eZ == 9) != 0 {
		goto bp
	}
bq:
	fa = do
	bH = eQ
	bI = eR
	aS = eS
	bJ = eT
	j = eU
	k = eV
	bK = eW
	bL = eX
	bM = eY
	bN = eZ
	bO = e0
	bP = e1
	bQ = e2
	bR = e3
	bS = e4
	bT = e5
	ac = e6
	bU = e7
	bV = e8
	bW = e9
	b2 = fg
r:
	kx = m.G1
	if kx == 0 {
		goto br
	}
	dp = fa
bs:
	ky = m.G1
	if ky == 0 {
		goto bt
	}
	fb = dp
bu:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bN == 10) != 0 {
		goto bv
	}
bw:
	kG = m.G1
	if kG == 0 {
		N = ac
		goto b
	}
	fc = fb
s:
	kH = m.G1
	if kH == 0 {
		goto bx
	}
	dq = fc
by:
	kJ = m.G1
	if kJ == 0 {
		goto bz
	}
	dr = dq
bA:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(bN == 11) != 0 {
		goto bB
	}
	fd = aS
bC:
	kO = m.G1
	if kO == 0 {
		goto bD
	}
	hV = dr
bE:
	hW = hV
	hX = fd
bF:
	kT = m.G1
	if kT == 0 {
		goto bG
	}
	fe = hW
bH:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(bN == 12) != 0 {
		goto bI
	}
bJ:
	N = ac
b:
	kX = m.G1
	if kX == 0 {
		goto bK
	}
bL:
	m.StepsLeft = b
	return
v:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 88
	h2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+40))
	id = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ii = *(*int32)(unsafe.Add(a, uint32(d)+60))
	k7 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+76))
	il = *(*int32)(unsafe.Add(a, uint32(d)+80))
	im = *(*int32)(unsafe.Add(a, uint32(d)+84))
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = h3
	i = in
	W = h4
	du = h5
	fh = h6
	ay = h7
	fi = h8
	aV = h9
	dv = ia
	l = ib
	dw = ic
	n = id
	O = ie
	X = ig
	o = ih
	P = ii
	fj = ij
	p = ik
	Q = il
	R = im
	am = k7
	goto w
a:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = K
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = J
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 88
	m.StepsLeft = b
	return
x:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	S = iu
	goto y
z:
	iw = m.G0
	fk = iw - 16
	m.G0 = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+201)))
	b3 = ix
	c = fl
	g = fk
	goto A
B:
	if b3 != 0 {
		aZ = du
		cb = b3
		a0 = ay
		T = aV
		U = dv
		Y = dw
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(iA)
	iB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+78)))
	b4 = dx
	aW = iC & 1
	ad = f + 4
	ah = iB
	goto C
D:
	fm = iD
	goto E
F:
	iE = m.G1
	fn = 0
	if base.B2i32(iE == fn)|base.B2i32(S == fn) != 0 {
		goto bM
	}
	b5 = aV
bN:
	iH = m.G1
	if b5 != 0 {
		goto bO
	}
	fo = 1
bP:
	if fo == 0 {
		dV = W
		dW = b4
		dX = aW
		dY = ay
		co = b5
		dZ = ad
		d0 = l
		d1 = ah
		d2 = n
		d3 = X
		d4 = p
		ff = am
		goto i
	}
	dz = b5
	goto G
bM:
	dy = 0
	m.StepsLeft = b - 1
	iF = Fn1845(m, c, dy, ad, dy)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		q = f
		r = i
		s = W
		t = b4
		u = aW
		v = ay
		w = c
		x = aV
		y = ad
		z = l
		A = ah
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = am
		K = dy
		goto a
	}
	b5 = iF
	goto bN
bO:
	fo = iH
	goto bP
H:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = fp
	b6 = base.B2i32(fp < 2)
	goto I
J:
	if b6 != 0 {
		dB = aX
		fE = b6
		dC = ay
		dD = dz
		goto X
	}
	fq = 4
	fr = aX << (uint(fq) % 32)
	fs = fr - fq
	ft = aX + 1
	fu = fr
	goto K
M:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(iL+az)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+78)))
	b8 = iN & 1
	goto N
O:
	if b8 != 0 {
		fy = b8
		dA = b7
		goto U
	}
	aY = aA - 2
	goto P
Q:
	m.StepsLeft = b - 1
	iQ = Fn1845(m, c, aY, ad, 0)
	a = m.M
	b = m.StepsLeft
	fw = 1
	iR = m.G1
	if iR == fw {
		q = f
		r = i
		s = W
		t = az
		u = aA
		v = aY
		w = c
		x = b7
		y = ad
		z = l
		A = ah
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = am
		K = fw
		goto a
	}
	b9 = iQ
	goto R
S:
	fx = iS
	goto T
V:
	fz = az - 16
	ca = aA - 1
	fA = base.B2i32(2 < uint32(ca))
	if 2 < uint32(ca) {
		az = fz
		aA = ca
		fv = fA
		b7 = dA
		goto L
	}
	fB = fz
	fC = ca
	fD = fA
	goto W
Y:
	if ah&1 == 0 {
		goto bQ
	}
bR:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	iW = base.B2i32(fF == 0)
	if fF == 0 {
		aZ = dB
		cb = iW
		a0 = dC
		T = dD
		U = ad
		Y = ah
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fG = iX | 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fG
	fH = fG
	goto Z
bQ:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iV & -2
	goto bR
aa:
	if i != 0 {
		dE = base.B2i32(W == 0)
		goto ab
	}
	a1 = 0
	ex = W
	ey = aZ
	cJ = cb
	cK = a1
	cL = T
	cM = U
	cN = a1
	cO = Y
	cP = O
	cQ = -1
	cR = o
	cS = a1
	cT = a1
	dt = am
	cU = a1
	goto n
ac:
	if dE == 0 {
		goto bS
	}
bT:
	fJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if fJ == 0 {
		N = g
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = i0
	aB = fK
	a2 = fJ
	aT = base.I64_extend_i32_u(fK) + 1
	goto ad
bS:
	fI = *(*int32)(unsafe.Add(a, uint32(W)))
	if fI != 0 {
		ao = W
		fS = aZ
		fT = fI
		a4 = a0
		bX = am
		goto ah
	}
	goto bT
ae:
	m.StepsLeft = b - 1
	i2 = Fn1678(m, cc, aT)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		q = f
		r = i
		s = cc
		t = aB
		u = a2
		v = a0
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = aT
		K = 2
		goto a
	}
	V = i2
	goto af
ag:
	if V == 0 {
		N = g
		goto b
	}
	if aB != 0 {
		goto bU
	}
bV:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+V))) = uint8(dF)
	fL = -1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	fM = int32(*(*int8)(unsafe.Add(a, uint32(cd)+uint32(_consts[32]))))
	i5 = base.B2i32(dF <= fM)
	if dF <= fM {
		dR = i5
		dS = cd
		cl = a2
		aF = V
		a8 = T
		dT = U
		a9 = l
		ba = n
		bb = fL
		bc = p
		bZ = aT
		goto k
	}
	if cd == 91 {
		goto bW
	}
	an = cd
bX:
	ce = 1
	a3 = V
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ce+V))))
	if fN == an {
		goto bZ
	}
	fP = fN
	fQ = ce
b0:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(fP)
	fR = 1
	ce = fQ + fR
	a3 = a3 + fR
	goto bY
bU:
	base.MemoryCopy(m, V, a2, aB)
	goto bV
bW:
	an = 93
	goto bX
b1:
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(i7)
	dR = an
	dS = dG
	cl = a3
	aF = V
	a8 = T
	dT = an
	a9 = l
	ba = i6
	bb = fL
	bc = p
	bZ = aT
	goto k
bZ:
	dG = ce + 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(V+dG))))
	i6 = base.B2i32(an != fO)
	if an != fO {
		goto b1
	}
	fP = an
	fQ = dG
	goto b0
ai:
	i9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ja = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ai = i9
	cf = base.B2i32(ja == 0)
	goto aj
ak:
	if cf != 0 {
		fW = cf
		fX = X
		goto aw
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+201)))
	a5 = base.B2i32(jc == 0)
	goto al
am:
	fU = jd
	goto an
ao:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(S == 3) != 0 {
		goto b2
	}
b3:
	jg = m.G1
	if jg == 0 {
		N = g
		goto b
	}
	goto ap
b2:
	m.StepsLeft = b - 1
	Fn1719(m, f, 16873309, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = a5
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bX
		K = 3
		goto a
	}
	goto b3
aq:
	m.StepsLeft = b - 1
	ji = Fn2287(m, ai, i)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = a5
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = X
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bX
		K = 4
		goto a
	}
	aC = ji
	goto ar
as:
	fV = base.B2i32(0 <= aC)
	if 0 <= aC {
		a6 = ao
		f0 = fV
		a7 = aC
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	dH = fV
	goto at
au:
	m.StepsLeft = b - 1
	Fn1719(m, f, 16917182, g)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		q = f
		r = i
		s = ao
		t = ai
		u = dH
		v = a4
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = aC
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bX
		K = 5
		goto a
	}
	goto av
ax:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+200)))
	fY = i
	fZ = jp
	goto ay
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(a6)))
	jr = base.B2i32(dI == 0)
	if dI == 0 {
		N = g
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aD = f1
	cg = dI
	dJ = jr
	bY = base.I64_extend_i32_u(f1) + 1
	goto aB
aC:
	m.StepsLeft = b - 1
	jt = Fn1678(m, c, bY)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		q = f
		r = i
		s = a6
		t = aD
		u = cg
		v = dJ
		w = c
		x = T
		y = U
		z = l
		A = Y
		B = n
		C = O
		D = a7
		E = o
		F = P
		G = g
		H = p
		I = Q
		J = R
		L = bY
		K = 6
		goto a
	}
	Z = jt
	goto aD
aE:
	if Z == 0 {
		N = g
		goto b
	}
	if aD != 0 {
		goto b4
	}
b5:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+Z))) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	jw = int32(*(*int8)(unsafe.Add(a, uint32(ci)+uint32(_consts[32]))))
	if jw < ch {
		goto b6
	}
	dL = ci
	dM = U
	dN = n
b7:
	f7 = 0
	dO = a7 << 4
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dP = dO + jz
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ != 0 {
		cv = dP
		cw = dL
		cx = dO
		aj = Z
		bi = ch
		cy = dM
		aq = dQ
		cz = Y
		cA = dN
		cB = O
		cC = a7
		cD = o
		ej = P
		cE = f7
		ds = bY
		goto m
	}
	f8 = dP
	f9 = dL
	ga = dO
	gb = ch
	gc = dM
	gd = dQ
	ge = dN
	gf = f7
	goto aF
b4:
	base.MemoryCopy(m, Z, cg, aD)
	goto b5
b6:
	if ci == 91 {
		goto b8
	}
	aE = ci
b9:
	cj = 1
	ck = Z
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cj+Z))))
	if f2 == aE {
		goto cb
	}
	f4 = f2
	f5 = cj
cc:
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(f4)
	f6 = 1
	cj = f5 + f6
	ck = ck + f6
	goto ca
b8:
	aE = 93
	goto b9
cd:
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(jy)
	dL = dK
	dM = aE
	dN = jx
	goto b7
cb:
	dK = cj + 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+dK))))
	jx = base.B2i32(aE != f3)
	if aE != f3 {
		goto cd
	}
	f4 = aE
	f5 = dK
	goto cc
aG:
	aG = 0
	dU = cl
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aF))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[33]))))
	gg = base.B2i32(bd != cm)
	if gg == 0 {
		goto cf
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[34]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[34]))))
	jB = base.B2i32(cn != gh)
	if cn != gh {
		d5 = jB
		d6 = aG
		cp = cn
		aa = aF
		d7 = a8
		aH = bd
		d8 = a9
		aI = cm
		d9 = ba
		be = bb
		ea = bc
		b0 = bZ
		goto l
	}
	gi = cn
cg:
	aG = aG + 1
	dU = gi
	goto ce
cf:
	if bd != 0 {
		gi = dU
		goto cg
	}
	d5 = gg
	d6 = aG
	cp = dU
	aa = aF
	d7 = a8
	aH = bd
	d8 = a9
	aI = cm
	d9 = ba
	be = bb
	ea = bc
	b0 = bZ
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = co
	jD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = jD + 1
	N = g
	goto b
aI:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if gj == 0 {
		goto ch
	}
	gk = gj
	eb = aa + 1
	gl = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = (gl + gk&223) * -1640531535
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	gp = eb + 1
	if gn != 0 {
		gk = gn
		eb = gp
		gl = gm
		goto ci
	}
	ec = gp
	ap = gm
cj:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if gr != 0 {
		goto ck
	}
	gt = c + 460
	gu = c + 464
cl:
	gv = 18698484
	ed = *(*int32)(unsafe.Add(a, uint32(gt)))
	jH = base.B2i32(ed == 0)
	if ed == 0 {
		ei = jH
		bg = ec
		cs = gv
		bh = o
		goto d
	}
	gw = ed
	gx = ec
	gy = gu
	gz = o
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	jI = base.B2i32(ap != gA)
	if ap != gA {
		gF = jI
		eg = gx
		eh = gz
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ee = jJ
	bf = aa
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ef = base.B2i32(cr != gB)
	if ef == 0 {
		goto co
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[34]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[34]))))
	jK = base.B2i32(gC != gD)
	if gC != gD {
		gF = jK
		eg = bf
		eh = ef
		goto t
	}
cp:
	gE = 1
	ee = ee + gE
	bf = bf + gE
	goto cn
ch:
	ec = cp
	ap = 0
	goto cj
ck:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+456))
	jG = base.I32_rem_u_s(ap, jF)
	gs = gr + jG<<3
	gt = gs
	gu = gs + 4
	goto cl
d:
	aJ = base.B2i32(aH == aI)
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if aK == 0 {
		goto cq
	}
	ct = 0
	cu = 20
	gH = base.B2i32(aK+gq*cu != cu)
	if aK+gq*cu != cu {
		ex = gH
		ey = aK
		cJ = bg
		cK = aa
		cL = aJ
		cM = aH
		cN = ct
		cO = aI
		cP = ap
		cQ = be
		cR = bh
		cS = ct
		cT = aJ
		dt = b0
		cU = aa
		goto n
	}
	gI = gH
	gJ = aK
	gK = bg
	gL = aJ
	gM = ct
	gN = aa
	gO = ap
	gP = bh
	gQ = ct
	gR = aJ
	goto aJ
cr:
	ei = gF
	bg = eg
	cs = gv
	bh = eh
	goto d
t:
	gG = gw - 1
	if gG != 0 {
		gw = gG
		gx = eg
		gy = cq
		gz = eh
		goto cm
	}
	goto cr
co:
	if cr != 0 {
		goto cp
	}
	ei = cr
	bg = bf
	cs = cq
	bh = ef
	goto d
cq:
	cv = ei
	cw = aK
	cx = bg
	aj = aa
	bi = aJ
	cy = aH
	aq = 0
	cz = aI
	cA = cs
	cB = ap
	cC = be
	cD = bh
	ej = P
	cE = aJ
	ds = b0
	goto m
aK:
	hk = cv
	hl = cx
	hm = aq
	hn = ej
	ho = cA
	goto aQ
aL:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = gS
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = base.B2i32(uint32(bj) < 2)
	gV = jM + (bj^gU)<<4
	cF = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	if aq == 0 {
		goto e
	}
	jN = *(*int32)(unsafe.Add(a, uint32(gV)))
	el = jN
	em = aq
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en == gW {
		goto cu
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[34]))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[34]))))
	if jO != jP {
		goto cv
	}
cw:
	gX = 1
	el = el + gX
	em = em + gX
	goto ct
f:
	hg = bj + 1
	if hg != gT {
		bj = hg
		goto cs
	}
	goto aM
e:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if gZ == 0 {
		goto cx
	}
	g0 = gZ
	ep = aj + 1
	g1 = 0
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = (g1 + g0&223) * -1640531535
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if g3 != 0 {
		g0 = g3
		ep = ep + 1
		g1 = g2
		goto cy
	}
	eq = g2
cz:
	g4 = *(*int32)(unsafe.Add(a, uint32(cF)+36))
	if g4 != 0 {
		goto cA
	}
	g6 = cF + 28
	g7 = cF + 32
cB:
	g8 = 18698484
	g9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g9 == 0 {
		eu = g8
		goto g
	}
	ha = g7
	hb = g9
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ha)))
	jU = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	if eq != jU {
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	er = jV
	es = aj
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if et == hc {
		goto cE
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[34]))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+uint32(_consts[34]))))
	if jW != jX {
		goto u
	}
cF:
	hd = 1
	er = er + hd
	es = es + hd
	goto cD
cv:
	if gU != bj {
		goto f
	}
	cG = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[35]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(cG+aq))))
	if eo == gY {
		goto cH
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[34]))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+uint32(_consts[34]))))
	if jQ != jR {
		goto f
	}
cI:
	cG = cG + 1
	goto cG
cu:
	if en != 0 {
		goto cw
	}
	goto e
cH:
	if eo != 0 {
		goto cI
	}
	goto e
cx:
	eq = 0
	goto cz
cA:
	jS = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	jT = base.I32_rem_u_s(eq, jS)
	g5 = g4 + jT<<3
	g6 = g5
	g7 = g5 + 4
	goto cB
g:
	hf = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if hf != 0 {
		cI = hf
		goto aN
	}
	goto f
cJ:
	eu = g8
	goto g
u:
	he = hb - 1
	if he != 0 {
		ha = cH
		hb = he
		goto cC
	}
	goto cJ
cE:
	if et != 0 {
		goto cF
	}
	eu = cH
	goto g
aO:
	ev = bi ^ 1
	ew = ev & base.B2i32(ek == 0)
	if ew != 0 {
		do = f
		eQ = i
		eR = ew
		eS = cw
		eT = ev
		eU = aj
		eV = c
		eW = bi
		eX = cy
		eY = cI
		eZ = S
		e0 = cz
		e1 = cA
		e2 = cB
		e3 = cC
		e4 = cD
		e5 = ek
		e6 = g
		e7 = cE
		e8 = Q
		e9 = R
		fg = ds
		goto bo
	}
	hh = ew
	hi = ev
	hj = 0
	goto aP
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hp = base.B2i32(cV <= 0)
	if cV <= 0 {
		fa = f
		bH = i
		bI = hp
		aS = cV
		bJ = cJ
		j = cK
		k = c
		bK = cL
		bL = cM
		bM = cN
		bN = S
		bO = cO
		bP = cU
		bQ = cP
		bR = cQ
		bS = cR
		bT = cS
		ac = g
		bU = cT
		bV = Q
		bW = R
		b2 = dt
		goto r
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hq = hp
	hr = cV
	hs = 0
	ht = jZ
	goto aS
aU:
	c2 = hu
	goto aV
aW:
	if base.B2i32(c2 == 0)&base.B2i32(ak != ag) != 0 {
		bq = ae
		br = ar
		eM = c2
		ax = cW
		bs = cX
		bt = aL
		bu = as
		bv = cY
		bw = cZ
		bx = at
		by = aM
		bz = c0
		bA = af
		bB = c1
		bC = ak
		bD = au
		bE = aN
		bF = av
		bG = ez
		b1 = aU
		goto q
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(j2)+16))
	hv = base.B2i32(c3 == 0)
	if c3 == 0 {
		bq = ae
		br = ar
		eM = hv
		ax = cW
		bs = cX
		bt = aL
		bu = as
		bv = cY
		bw = cZ
		bx = at
		by = aM
		bz = c0
		bA = af
		bB = c1
		bC = ak
		bD = au
		bE = aN
		bF = av
		bG = c3
		b1 = aU
		goto q
	}
	hw = hv
	aw = int32(1) << (uint(ag) % 32)
	hx = c3
	goto aX
aZ:
	hA = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+43)))
	c7 = base.B2i32(j4 == 1)
	aQ = hA
	goto a0
a1:
	if c7 != 0 {
		dh = c7
		di = aQ
		dj = c4
		dk = eA
		dl = c5
		dm = c6
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j6 = base.B2i32(c8 == 0)
	if c8 == 0 {
		dh = j6
		di = aQ
		dj = c4
		dk = c8
		dl = c5
		dm = c6
		goto p
	}
	hB = base.B2i32(aQ == au)
	hC = base.B2i32(ar == 0)
	hD = hB
	hE = hC
	hF = c8
	bk = hB | hC
	goto a2
a4:
	eB = hG
	goto a5
a6:
	if eB != 0 {
		eF = aR
		goto h
	}
	if av != 0 {
		goto cK
	}
cL:
	ka = base.B2i32(af == 0)
	if af == 0 {
		bm = ka
		bn = c9
		bo = da
		bp = aR
		goto c
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+52)))
	kb = base.B2i32(db == 0)
	if db == 0 {
		bm = kb
		bn = c9
		bo = da
		bp = aR
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	eC = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc+eC<<2)))
	dc = kd
	dd = af
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if eD == de {
		goto cO
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[34]))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[34]))))
	if ke != kf {
		goto cP
	}
cQ:
	hH = 1
	dc = dc + hH
	dd = dd + hH
	goto cN
h:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if hI != 0 {
		goto cR
	}
	eG = ae
cS:
	hJ = *(*int32)(unsafe.Add(a, uint32(eG)+92))
	df = aw & hJ
	al = eG
	bl = hJ
	dg = eF
	goto a7
cK:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+56)))
	if j9&8 != 0 {
		eF = aR
		goto h
	}
	goto cL
cT:
	bm = kg
	bn = dc
	bo = dd
	bp = de
	goto c
cP:
	eE = eC + 1
	kg = base.B2i32(db != eE)
	if db != eE {
		eC = eE
		goto cM
	}
	goto cT
cO:
	if eD != 0 {
		goto cQ
	}
	eF = de
	goto h
cR:
	eG = hI
	goto cS
a8:
	if df != 0 {
		eI = df
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(al)+92)) = bl | aw
	hK = base.B2i32(ag != 1)
	if ag != 1 {
		eI = hK
		goto o
	}
	eH = hK
	goto a9
ba:
	m.StepsLeft = b - 1
	kj = Fn1736(m, al)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		q = ae
		r = ar
		s = eH
		t = al
		u = bl
		v = aL
		w = as
		x = ab
		y = dg
		z = at
		A = aw
		B = af
		C = bk
		D = ak
		E = ag
		F = au
		G = aN
		H = av
		I = aO
		J = aP
		L = aU
		K = 7
		goto a
	}
	hL = kj
	goto bb
bc:
	km = *(*int32)(unsafe.Add(a, uint32(al)+88))
	hM = aw | km
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = hM
	eJ = hM
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2315(m, ae, ab, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		q = ae
		r = ar
		s = eJ
		t = al
		u = bl
		v = aL
		w = as
		x = ab
		y = dg
		z = at
		A = aw
		B = af
		C = bk
		D = ak
		E = ag
		F = au
		G = aN
		H = av
		I = aO
		J = aP
		L = aU
		K = 8
		goto a
	}
	goto bf
bg:
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if eK != 0 {
		hG = bm
		c9 = bn
		da = bo
		ab = eK
		aR = bp
		goto a3
	}
	hN = eK
	goto bh
bi:
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eL != 0 {
		hy = dh
		hz = di
		c4 = dj
		eA = dk
		c5 = dl
		c6 = dm
		aP = eL
		goto aY
	}
	hO = eL
	goto bj
bk:
	ks = *(*int32)(unsafe.Add(a, uint32(as)+20))
	hP = ks
	goto bl
bm:
	hQ = aO + 16
	dn = ag + 1
	hR = base.B2i32(dn < ax)
	if dn < ax {
		ae = bq
		ar = br
		hu = hR
		cW = ax
		cX = bs
		aL = bt
		as = bu
		cY = bv
		cZ = bw
		at = bx
		aM = by
		c0 = bz
		af = bA
		c1 = bB
		ak = bC
		ag = dn
		au = bD
		aN = bE
		av = bF
		aO = hQ
		ez = bG
		aU = b1
		goto aT
	}
	eN = hR
	eO = dn
	eP = hQ
	goto bn
bp:
	m.StepsLeft = b - 1
	Fn1719(m, do, 16895783, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		q = do
		r = eQ
		s = eR
		t = eS
		u = eT
		v = eU
		w = eV
		x = eW
		y = eX
		z = eY
		A = e0
		B = e1
		C = e2
		D = e3
		E = e4
		F = e5
		G = e6
		H = e7
		I = e8
		J = e9
		L = fg
		K = 9
		goto a
	}
	goto bq
br:
	if j == 0 {
		N = ac
		goto b
	}
	dp = base.B2i32(k == 0)
	goto bs
bt:
	if dp != 0 {
		fc = dp
		goto s
	}
	kz = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(kz) <= uint32(j) {
		goto cU
	}
	kA = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(kA) <= uint32(j) {
		goto cV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if !(uint32(j) < uint32(kC)) {
		kD = *(*int32)(unsafe.Add(a, uint32(k)+360))
		*(*int32)(unsafe.Add(a, uint32(j))) = kD
		*(*int32)(unsafe.Add(a, uint32(k)+360)) = j
		N = ac
		goto b
	}
cU:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+552))
	hT = base.B2i32(hS == 0)
	if hS == 0 {
		fc = hT
		goto s
	}
	fb = hT
	goto bu
cV:
	kB = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(j))) = kB
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = j
	N = ac
	goto b
bv:
	m.StepsLeft = b - 1
	Fn1657(m, k, j)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		q = fb
		r = bH
		s = bI
		t = aS
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		G = ac
		H = bU
		I = bV
		J = bW
		L = b2
		K = 10
		goto a
	}
	goto bw
bx:
	kI = *(*int32)(unsafe.Add(a, _consts[26]))
	dq = base.B2i32(kI == 0)
	goto by
bz:
	if dq != 0 {
		hW = dq
		hX = aS
		goto bF
	}
	kK = *(*int32)(unsafe.Add(a, _consts[28]))
	dr = kK
	goto bA
bB:
	m.StepsLeft = b - 1
	kM = m.T0[dr].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		q = dr
		r = bH
		s = bI
		t = aS
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		G = ac
		H = bU
		I = bV
		J = bW
		L = b2
		K = 11
		goto a
	}
	fd = kM
	goto bC
bD:
	kP = 18698088
	kQ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = kQ - fd
	kR = 18698124
	kS = *(*int32)(unsafe.Add(a, _consts[30]))
	hU = kS - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = hU
	hV = hU
	goto bE
bG:
	kU = *(*int32)(unsafe.Add(a, _consts[27]))
	fe = kU
	goto bH
bI:
	m.StepsLeft = b - 1
	m.T0[fe].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		q = fe
		r = bH
		s = bI
		t = hX
		u = bJ
		v = j
		w = k
		x = bK
		y = bL
		z = bM
		A = bO
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		G = ac
		H = bU
		I = bV
		J = bW
		L = b2
		K = 12
		goto a
	}
	goto bJ
bK:
	m.G0 = N + 16
	goto bL
}
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, eT, eU, eV, eW, eX, h, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, c, aO int32
	var g, P, e, T, bm, aP, bK, aQ, c8, c9, bn, ck, da, cl, bo, bp int32
	var bq, db, br, bs, bt, fl, fm, fn, fo, fp, fq, fr, j, fs, dc, dd int32
	var ft, fu, cm, bu, R, aR, fv, de, fw, df, dg, cn, fx, dh, fy, fz int32
	var di, dj, d, fA, co, bL, bM, cp, fB, dk, fC, fD, aS, bv, bN, fE int32
	var dl, fF, dm, fG, dn, fH, cq, fI, bO, fJ, do, bw, dp, dq, bP, bQ int32
	var cr, f, fK, fL, bR, fM, cs, dr, ds, dt, du, ao, dv, dw, aT, aU int32
	var ap, dx, aq, ct, cu, cv, fN, dy, dz, fO, fP, cw, cx, cy, X, fQ int32
	var fR, fS, ar, fT, fU, fV, dA, dB, U, fW, bS, fX, bT, fY, dC, bU int32
	var fZ, cz, aV, dD, dE, dF, dG, cA, dH, dI, dJ, cB, dK, dL, f0, bx int32
	var dM, cC, dN, cD, as, at, bV, f1, f2, f3, J, f4, dO, f5, f6, cE int32
	var f7, f8, f9, aW, by, bz, aX, ga, gb, gc, bW, gd, ge, gf, cF, gg int32
	var bX, dP, dQ, dR, dS, ad, au, av, ae, O, Y, Z, aa, ab, K, L int32
	var gh, bA, gi, gj, gk, aw, gl, cG, gm, bY, gn, gp, gq, F, gr, dT int32
	var dU, dV, gs, dW, gt, dX, gu, cH, aY, gv, gw, gx, G, gy, dY, dZ int32
	var d0, gz, d1, d2, bZ, gA, gB, gC, cI, gD, af, d3, d4, d5, d6, gE int32
	var cJ, d7, d8, d9, ea, eb, cK, aZ, ax, cL, ay, cM, bB, gF, gG, ec int32
	var gH, cN, bC, gI, gJ, gK, az, gL, ed, gM, V, gN, b0, gO, b1, gP int32
	var ee, b2, gQ, cO, a0, ef, eg, eh, ei, cP, ej, ek, el, cQ, em, en int32
	var gR, bD, eo, cR, ep, cS, cT, W, aA, gS, gT, gU, H, gV, eq, er int32
	var es, gW, gX, b3, et, gY, eu, ev, cU, bE, bF, gZ, g0, g1, b4, g2 int32
	var g3, g4, cV, g5, b5, ew, ex, ey, ez, ag, ah, cW, b6, b7, Q, ai int32
	var aj, ak, al, g6, g7, b8, g8, g9, ha, I, hb, b9, hc, eA, hd, he int32
	var cX, hf, eB, eC, a1, hg, bG, eD, ca, cb, cc, hh, hi, hj, eE, cd int32
	var ce, hk, cf, hl, hm, cg, cY, hn, ho, a2, a3, a4, aB, a5, a6, a7 int32
	var a8, a9, ba, bb, hp, hq, hr, eF, cZ, aC, aD, bc, aE, aF, aG, S int32
	var aH, aI, aJ, aK, hs, ch, ht, hu, hv, bd, hw, hx, hy, eG, eH, hz int32
	var bH, hA, hB, am, hC, hD, hE, eI, hF, bI, be, eJ, eK, hG, hH, hI int32
	var c0, hJ, c1, hK, hL, bf, eL, eM, eN, ci, hM, eO, c2, hN, hO, cj int32
	var c3, c4, hP, hQ, eP, eQ, hR, hS, hT, eR, hU, hV, hW, eS, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, hX, hY, hZ, h0, h1, h2, i, h3, h4, h5 int32
	var h6, bJ, c5, aL, bg, ac, bh, bi, c6, aM, bj, an, bk, bl, aN, c7 int64
	var E int64
	N = 0
	eT = m.G1
	if eT == 2 {
		goto n
	}
	c = l0
	aO = l1
	g = l2
	P = l3
	e = l4
	T = l5
	bm = l6
	aP = l7
	bK = N
	aQ = N
	c8 = N
	c9 = N
	bn = N
	ck = N
	da = N
	cl = N
	bo = N
	bp = N
	bq = N
	db = N
	br = N
	bs = N
	bt = N
	bJ = 0
o:
	fl = m.G1
	if fl == 2 {
		goto p
	}
	j = N
q:
	fs = m.G1
	if fs == 0 {
		goto r
	}
	cm = c8
	bu = c9
	R = da
	aR = db
s:
	fv = m.G1
	if fv == 0 {
		goto t
	}
	cn = cm
u:
	fx = m.G1
	dh = 0
	if base.B2i32(fx == dh)|base.B2i32(j == dh) != 0 {
		goto v
	}
	di = bu
w:
	dj = cn
	d = di
x:
	fA = m.G1
	if fA == 0 {
		goto y
	}
	bL = dj
	bM = ck
	cp = cl
z:
	fB = m.G1
	if fB == 0 {
		goto A
	}
	aS = bK
	bv = bL
	bN = cp
B:
	fE = m.G1
	if bv != 0 {
		goto C
	}
	dl = 1
D:
	if dl != 0 {
		goto E
	}
	bO = bN
F:
	fJ = m.G1
	if fJ == 0 {
		goto G
	}
	dp = aQ
	dq = bv
H:
	bP = aS
	bQ = dp
	cr = dq
	f = bO
g:
	fK = m.G1
	if fK == 0 {
		goto I
	}
	bR = cr
J:
	fM = m.G1
	if fM == 0 {
		goto K
	}
	dr = bR
	ds = bn
	dt = bM
	du = bp
	ao = bt
L:
	dv = bP
	dw = bQ
	aT = dr
	aU = ds
	ap = dt
	dx = bo
	aq = du
	ct = bq
	cu = br
	cv = bs
	c5 = bJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = m.G1
	if fN == 0 {
		goto N
	}
	cx = dv
	cy = dw
	X = dx
O:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	ar = ct
Q:
	fT = m.G1
	if fT == 0 {
		goto R
	}
	cD = cx
	as = cy
	at = cu
	bV = cv
	aL = c5
S:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
	J = cD
U:
	f4 = m.G1
	if f4 == 0 {
		goto V
	}
	aW = as
	by = aT
	bz = aU
	aX = bV
W:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
	bW = J
Y:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(j == 5) != 0 {
		goto Z
	}
	cF = ap
aa:
	gg = m.G1
	if gg == 0 {
		goto ab
	}
	dR = bW
	dS = aq
ac:
	ad = dR
	au = aW
	av = by
	ae = bz
	O = cF
	Y = X
	Z = dS
	aa = ar
	ab = at
	K = aX
	L = ao
	ac = aL
ad:
	gh = m.G1
	if gh != 0 {
		goto ae
	}
	bA = base.B2i32(aP <= 0)
af:
	gi = m.G1
	if gi == 0 {
		goto ag
	}
	aw = bA
ah:
	gl = m.G1
	if gl == 0 {
		goto ai
	}
	bY = P
aj:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(j == 6) != 0 {
		goto ak
	}
	F = au
al:
	gr = m.G1
	if gr == 0 {
		goto am
	}
	cH = bY
	aY = av
an:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
	G = ad
ap:
	gy = m.G1
	if gy == 0 {
		goto aq
	}
	bZ = cH
ar:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(j == 8) != 0 {
		goto as
	}
	cI = G
at:
	gD = m.G1
	if gD == 0 {
		a2 = g
		a3 = bZ
		a4 = aw
		aB = cI
		a5 = F
		a6 = aY
		a7 = ae
		a8 = Y
		a9 = Z
		ba = aa
		bb = ab
		bl = ac
		goto b
	}
	af = bZ
	d3 = aw
	d4 = cI
	d5 = F
	d6 = aY
au:
	gE = m.G1
	if gE == 0 {
		goto av
	}
	d7 = d6
	d8 = ae
	d9 = Z
aw:
	ea = d3
	eb = d4
	cK = d5
	aZ = d7
	ax = d8
	cL = Y
	ay = d9
	cM = aa
	bB = ab
	c6 = ac
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = m.G1
	if gF == 0 {
		goto ay
	}
	cN = ea
	bC = eb
az:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 9) != 0 {
		goto aA
	}
	az = cL
aB:
	gL = m.G1
	if gL == 0 {
		goto aC
	}
	cS = cN
	cT = bC
	W = cK
	aA = cM
	aM = c6
aD:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(j == 10) != 0 {
		goto aE
	}
	H = cT
aF:
	gV = m.G1
	if gV == 0 {
		goto aG
	}
	cU = cS
	bE = aZ
	bF = bB
aH:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(j == 11) != 0 {
		goto aI
	}
	b4 = cU
aJ:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(j == 12) != 0 {
		goto aK
	}
	cV = ax
aL:
	g5 = m.G1
	if g5 == 0 {
		goto aM
	}
	ey = b4
	ez = ay
aN:
	ag = af
	ah = ey
	cW = H
	b6 = W
	b7 = bE
	Q = cV
	ai = az
	aj = ez
	ak = aA
	al = bF
	an = aM
aO:
	g6 = m.G1
	if g6 == 0 {
		goto aP
	}
	b8 = g
aQ:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(j == 13) != 0 {
		goto aR
	}
	I = cW
aS:
	hb = m.G1
	if hb != 0 {
		goto aT
	}
	b9 = base.B2i32(I == 0)
aU:
	hc = m.G1
	if hc == 0 {
		goto aV
	}
	ca = b9
	cb = b6
	cc = b7
aW:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(j == 14) != 0 {
		goto aX
	}
aY:
	hj = m.G1
	if hj == 0 {
		a2 = ca
		a3 = ag
		a4 = ah
		aB = I
		a5 = cb
		a6 = cc
		a7 = Q
		a8 = ai
		a9 = aj
		ba = ak
		bb = al
		bl = an
		goto b
	}
	eE = ca
	cd = cb
	ce = cc
aZ:
	hk = m.G1
	if hk == 0 {
		goto a0
	}
	cg = eE
	cY = I
a1:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(j == 15) != 0 {
		goto a2
	}
a3:
	a2 = cg
	a3 = ag
	a4 = ah
	aB = cY
	a5 = cd
	a6 = ce
	a7 = Q
	a8 = ai
	a9 = aj
	ba = ak
	bb = al
	bl = an
b:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(j == 16) != 0 {
		goto a4
	}
	eF = O
a5:
	cZ = a2
	aC = a3
	aD = a4
	bc = aB
	aE = a5
	aF = a6
	aG = a7
	S = eF
	aH = a8
	aI = a9
	aJ = ba
	aK = bb
	aN = bl
h:
	hs = m.G1
	if hs == 0 {
		goto a6
	}
	ch = cZ
a7:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(j == 17) != 0 {
		goto a8
	}
	bd = ch
a9:
	hw = m.G1
	hx = m.G1
	if hx != 0 {
		goto ba
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eG = hy
bb:
	if eG != 0 {
		goto bc
	}
	eH = 1
bd:
	if eH == 0 {
		cj = c
		c3 = e
		c4 = bc
		goto i
	}
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 18) != 0 {
		goto be
	}
	am = bc
bf:
	hC = m.G1
	hD = m.G1
	if hD != 0 {
		goto bg
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bI = hE
	be = eI
	eJ = base.B2i32(eI < hF)
bh:
	if eJ != 0 {
		goto bi
	}
	eK = 1
bj:
	if eK != 0 {
		goto bk
	}
	c1 = bI
bl:
	hK = m.G1
	if hK == 0 {
		goto bm
	}
	eM = be
bn:
	eN = c1
	ci = eM
bo:
	hM = m.G1
	if hM == 0 {
		goto bp
	}
	c2 = eN
bq:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(j == 20) != 0 {
		goto br
	}
bs:
	cj = c2
	c3 = ci
	c4 = am
i:
	hP = m.G1
	hQ = m.G1
	if hQ != 0 {
		goto bt
	}
	eP = base.B2i32(S == 0)
bu:
	if eP != 0 {
		goto bv
	}
	eQ = 1
bw:
	if eQ != 0 {
		goto bx
	}
by:
	hT = m.G1
	if hT == 0 {
		goto bz
	}
bA:
	m.StepsLeft = b
	return
n:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 100
	eX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fa = *(*int32)(unsafe.Add(a, uint32(h)+52))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+56))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+60))
	fd = *(*int32)(unsafe.Add(a, uint32(h)+64))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+68))
	h6 = *(*int64)(unsafe.Add(a, uint32(h)+72))
	ff = *(*int32)(unsafe.Add(a, uint32(h)+80))
	fg = *(*int32)(unsafe.Add(a, uint32(h)+84))
	fh = *(*int32)(unsafe.Add(a, uint32(h)+88))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(h)+96))
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = eY
	aO = fk
	g = eZ
	P = e0
	e = e1
	T = e2
	bm = e3
	aP = e4
	bK = e5
	aQ = e6
	c8 = e7
	c9 = e8
	bn = e9
	ck = fb
	da = fa
	cl = fc
	bo = fe
	bp = fd
	bq = fg
	db = ff
	br = fh
	bs = fi
	bt = fj
	bJ = h6
	goto o
a:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = D
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = C
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 100
	m.StepsLeft = b
	return
p:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	j = fr
	goto q
r:
	dc = m.G0
	dd = dc - 48
	m.G0 = dd
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = dc
	bu = fu
	R = dd
	aR = ft
	goto s
t:
	if bu != 0 {
		dj = cm
		d = bu
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if de == 0 {
		goto bB
	}
	dg = de
bC:
	cn = dg
	goto u
bB:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	df = fw | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(df)
	dg = df
	goto bC
v:
	m.StepsLeft = b - 1
	fy = Fn1839(m, c)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = bK
		r = aQ
		s = cn
		t = bu
		u = bn
		v = ck
		w = cl
		x = bo
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		E = bJ
		D = 0
		goto a
	}
	di = fy
	goto w
y:
	co = 0
	bL = base.B2i32(co <= aP)
	bM = co
	cp = co
	goto z
A:
	if bL != 0 {
		bP = bK
		bQ = aQ
		cr = bL
		f = cp
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+108))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	aS = fD
	bv = base.B2i32(dk < fC)
	bN = dk
	goto B
C:
	dl = fE
	goto D
E:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(j == 1) != 0 {
		goto bD
	}
	cq = bN
bE:
	fI = m.G1
	if fI == 0 {
		bP = aS
		bQ = aQ
		cr = bv
		f = cq
		goto g
	}
	bO = cq
	goto F
bD:
	dm = 0
	m.StepsLeft = b - 1
	fG = Fn1852(m, d, 50, aS, dm, dm)
	a = m.M
	b = m.StepsLeft
	dn = 1
	fH = m.G1
	if fH == dn {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = aS
		r = aQ
		s = bv
		t = d
		u = bn
		v = bM
		w = bN
		x = bo
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		E = bJ
		D = dn
		goto a
	}
	cq = fG
	goto bE
G:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bO + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bw = do + bO*20
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bw))) = 50
	dp = bw
	dq = do
	goto H
I:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = base.B2i32(fL <= 0)
	goto J
K:
	if bR != 0 {
		ad = bP
		au = bQ
		av = bR
		ae = bn
		O = bM
		Y = bo
		Z = bp
		aa = bq
		ab = br
		K = bs
		L = bt
		ac = bJ
		goto ad
	}
	cs = 0
	dr = T
	ds = cs
	dt = cs
	du = cs
	ao = e + 36
	goto L
N:
	dy = 0
	dz = base.B2i32(P == dy)
	if dz == dy {
		goto bF
	}
	cw = 65535
bG:
	cx = cw
	cy = dz
	X = base.I32_extend16_s(cw)
	goto O
bF:
	fO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(aU+fO))))
	cw = fP
	goto bG
P:
	m.StepsLeft = b - 1
	fR = Fn2593(m, c, g, bm, X)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = cx
		r = cy
		s = aT
		t = d
		u = aU
		v = ap
		w = f
		x = X
		y = aq
		z = ct
		A = cu
		B = cv
		C = ao
		E = c5
		D = 2
		goto a
	}
	ar = fR
	goto Q
R:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	if T != 0 {
		goto bH
	}
	dA = ao
bI:
	dB = int32(*(*int16)(unsafe.Add(a, uint32(dA))))
	U = *(*int32)(unsafe.Add(a, uint32(fV+dB*12)))
	if U != 0 {
		goto bJ
	}
	cC = 0
bK:
	dN = cC + 53
	cD = dN
	as = cC
	at = dB
	bV = U
	aL = base.I64_extend_i32_u(dN)
	goto S
bH:
	dA = aT
	goto bI
bJ:
	if U&3 == 0 {
		aV = U
		goto c
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fW == 0 {
		goto bL
	}
	bS = U + 1
	if bS&3 == 0 {
		aV = bS
		goto c
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fX == 0 {
		bx = bS
		goto d
	}
	bT = U + 2
	if bT&3 == 0 {
		aV = bT
		goto c
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if fY == 0 {
		bx = bT
		goto d
	}
	dC = 3
	bU = U + dC
	if bU&dC == 0 {
		aV = bU
		goto c
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fZ == 0 {
		bx = bU
		goto d
	}
	cz = U + 4
	if cz&3 != 0 {
		bx = cz
		goto d
	}
	aV = cz
c:
	dD = aV - 5
	dE = aV - 4
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 4
	dG = dD + dF
	cA = dE + dF
	dH = *(*int32)(unsafe.Add(a, uint32(cA)))
	dI = -2139062144
	if (16843008-dH|dH)&dI == dI {
		dD = dG
		dE = cA
		goto bM
	}
	dJ = dG
	cB = cA
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 1
	dL = dJ + dK
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if f0 != 0 {
		dJ = dL
		cB = cB + dK
		goto bN
	}
	bx = dL
d:
	dM = bx - U
bO:
	cC = dM & 1073741823
	goto bK
bL:
	dM = 0
	goto bO
T:
	m.StepsLeft = b - 1
	f2 = Fn1678(m, aR, aL)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = cD
		r = as
		s = aT
		t = d
		u = aU
		v = ap
		w = f
		x = X
		y = aq
		z = ar
		A = at
		B = bV
		C = ao
		E = aL
		D = 3
		goto a
	}
	J = f2
	goto U
V:
	if J != 0 {
		goto bP
	}
bQ:
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = f9
	by = aT + 4
	bz = aU + 2
	aX = base.B2i32(1 < f8)
	goto W
bP:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(J))) = bg
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bg
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = dO
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bg
	f5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(J)+34)) = uint16(f5)
	f6 = 60
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(f6)
	cE = J + 52
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cE
	if as == dO {
		goto j
	}
	if as == 0 {
		goto j
	}
	base.MemoryCopy(m, cE, bV, as)
j:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(cE+as))) = uint8(f7)
	goto bQ
X:
	m.StepsLeft = b - 1
	gb = Fn2594(m, c, ar, J, g, X, aW, at, aX)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = J
		r = aW
		s = by
		t = d
		u = bz
		v = ap
		w = f
		x = X
		y = aq
		z = ar
		A = at
		B = aX
		C = ao
		E = aL
		D = 4
		goto a
	}
	bW = gb
	goto Y
Z:
	m.StepsLeft = b - 1
	ge = Fn2262(m, c, ap, bW)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = bW
		r = aW
		s = by
		t = d
		u = bz
		v = ap
		w = f
		x = X
		y = aq
		z = ar
		A = at
		B = aX
		C = ao
		E = aL
		D = 5
		goto a
	}
	cF = ge
	goto aa
ab:
	bX = aq + 1
	dP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dQ = base.B2i32(bX < dP)
	if bX < dP {
		dv = dQ
		dw = aW
		aT = by
		aU = bz
		ap = cF
		dx = X
		aq = bX
		ct = ar
		cu = at
		cv = aX
		c5 = aL
		goto M
	}
	dR = dQ
	dS = bX
	goto ac
ae:
	bA = T
	goto af
ag:
	if bA != 0 {
		cZ = g
		aC = P
		aD = bA
		bc = ad
		aE = au
		aF = av
		aG = ae
		S = O
		aH = Y
		aI = Z
		aJ = aa
		aK = ab
		aN = ac
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(e)))
	if gj != g {
		cZ = g
		aC = P
		aD = bA
		bc = ad
		aE = au
		aF = av
		aG = ae
		S = O
		aH = Y
		aI = Z
		aJ = aa
		aK = ab
		aN = ac
		goto h
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	aw = base.B2i32(gk&128 == 0)
	goto ah
ai:
	if aw != 0 {
		gm = *(*int32)(unsafe.Add(a, uint32(c)))
		bY = gm
		goto aj
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(P)+50)))
	if cG != 0 {
		af = P
		d3 = cG
		d4 = ad
		d5 = au
		d6 = av
		goto au
	}
	ag = P
	ah = cG
	cW = ad
	b6 = au
	b7 = av
	Q = 0
	ai = Y
	aj = Z
	ak = aa
	al = ab
	an = ac
	goto aO
ak:
	m.StepsLeft = b - 1
	gp = Fn1678(m, bY, 53)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		k = c
		l = g
		n = bY
		o = e
		p = aw
		q = ad
		r = au
		s = av
		t = d
		u = ae
		v = O
		w = f
		x = Y
		y = Z
		z = aa
		A = ab
		B = K
		C = L
		E = ac
		D = 6
		goto a
	}
	F = gp
	goto al
am:
	dT = 0
	dU = base.B2i32(F == dT)
	if dU == dT {
		goto bR
	}
	dX = dU
bS:
	gu = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	cH = dX
	aY = gu
	goto an
bR:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(F))) = bh
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = dV
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bh
	*(*uint8)(unsafe.Add(a, uint32(F)+52)) = uint8(dV)
	gs = 65535
	*(*uint16)(unsafe.Add(a, uint32(F)+34)) = uint16(gs)
	dW = F + 52
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1
	gt = 17584
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gt)
	dX = dW
	goto bS
ao:
	m.StepsLeft = b - 1
	gw = Fn1678(m, aR, 53)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		k = c
		l = g
		n = cH
		o = e
		p = aw
		q = ad
		r = F
		s = aY
		t = d
		u = ae
		v = O
		w = f
		x = Y
		y = Z
		z = aa
		A = ab
		B = K
		C = L
		E = ac
		D = 7
		goto a
	}
	G = gw
	goto ap
aq:
	dY = 0
	dZ = base.B2i32(G == dY)
	if dZ == dY {
		goto bT
	}
	d2 = dZ
bU:
	bZ = d2
	goto ar
bT:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bi
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = d0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bi
	*(*uint8)(unsafe.Add(a, uint32(G)+52)) = uint8(d0)
	gz = 168
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(gz)
	d1 = G + 52
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = aY
	d2 = d1
	goto bU
as:
	m.StepsLeft = b - 1
	gB = Fn2225(m, c, 53, F, G)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		k = c
		l = g
		n = bZ
		o = e
		p = aw
		q = G
		r = F
		s = aY
		t = d
		u = ae
		v = O
		w = f
		x = Y
		y = Z
		z = aa
		A = ab
		B = K
		C = L
		E = ac
		D = 8
		goto a
	}
	cI = gB
	goto at
av:
	cJ = 0
	d7 = cJ
	d8 = cJ
	d9 = cJ
	goto aw
ay:
	gG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ec = aZ + gG
	gH = int32(*(*int16)(unsafe.Add(a, uint32(ec))))
	cN = ec
	bC = gH
	goto az
aA:
	m.StepsLeft = b - 1
	gJ = Fn2593(m, c, g, bm, bC)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		k = c
		l = g
		n = af
		o = e
		p = cN
		q = bC
		r = cK
		s = aZ
		t = d
		u = ax
		v = O
		w = f
		x = cL
		y = ay
		z = cM
		A = bB
		B = K
		C = L
		E = c6
		D = 9
		goto a
	}
	az = gJ
	goto aB
aC:
	ed = bC * 12
	gM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(ed+gM)))
	if V != 0 {
		goto bV
	}
	cR = 0
bW:
	ep = cR + 53
	cS = ep
	cT = ed
	W = cR
	aA = V
	aM = base.I64_extend_i32_u(ep)
	goto aD
bV:
	if V&3 == 0 {
		a0 = V
		goto e
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gN == 0 {
		goto bX
	}
	b0 = V + 1
	if b0&3 == 0 {
		a0 = b0
		goto e
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gO == 0 {
		bD = b0
		goto f
	}
	b1 = V + 2
	if b1&3 == 0 {
		a0 = b1
		goto e
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gP == 0 {
		bD = b1
		goto f
	}
	ee = 3
	b2 = V + ee
	if b2&ee == 0 {
		a0 = b2
		goto e
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if gQ == 0 {
		bD = b2
		goto f
	}
	cO = V + 4
	if cO&3 != 0 {
		bD = cO
		goto f
	}
	a0 = cO
e:
	ef = a0 - 5
	eg = a0 - 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 4
	ei = ef + eh
	cP = eg + eh
	ej = *(*int32)(unsafe.Add(a, uint32(cP)))
	ek = -2139062144
	if (16843008-ej|ej)&ek == ek {
		ef = ei
		eg = cP
		goto bY
	}
	el = ei
	cQ = cP
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 1
	en = el + em
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if gR != 0 {
		el = en
		cQ = cQ + em
		goto bZ
	}
	bD = en
f:
	eo = bD - V
b0:
	cR = eo & 1073741823
	goto bW
bX:
	eo = 0
	goto b0
aE:
	m.StepsLeft = b - 1
	gT = Fn1678(m, aR, aM)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		k = c
		l = g
		n = af
		o = e
		p = cS
		q = cT
		r = W
		s = aZ
		t = d
		u = ax
		v = O
		w = f
		x = az
		y = ay
		z = aA
		A = bB
		B = K
		C = L
		E = aM
		D = 10
		goto a
	}
	H = gT
	goto aF
aG:
	eq = 0
	er = base.B2i32(H == eq)
	if er == eq {
		goto b1
	}
	eu = er
	ev = bB
b2:
	cU = eu
	bE = aZ + 2
	bF = ev
	goto aH
b1:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(H))) = bj
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bj
	es = 0
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = es
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = bj
	gW = 65535
	*(*uint16)(unsafe.Add(a, uint32(H)+34)) = uint16(gW)
	gX = 60
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(gX)
	b3 = H + 52
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b3
	if W == es {
		goto k
	}
	if W == 0 {
		goto k
	}
	base.MemoryCopy(m, b3, aA, W)
k:
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 1
	et = W + b3
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(gY)
	eu = et
	ev = b3
	goto b2
aI:
	m.StepsLeft = b - 1
	g0 = Fn2225(m, c, 45, az, H)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		k = c
		l = g
		n = af
		o = e
		p = cU
		q = H
		r = W
		s = bE
		t = d
		u = ax
		v = O
		w = f
		x = az
		y = ay
		z = aA
		A = bF
		B = K
		C = L
		E = aM
		D = 11
		goto a
	}
	b4 = g0
	goto aJ
aK:
	m.StepsLeft = b - 1
	g3 = Fn2262(m, c, ax, b4)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		k = c
		l = g
		n = af
		o = e
		p = b4
		q = H
		r = W
		s = bE
		t = d
		u = ax
		v = O
		w = f
		x = az
		y = ay
		z = aA
		A = bF
		B = K
		C = L
		E = aM
		D = 12
		goto a
	}
	cV = g3
	goto aL
aM:
	b5 = ay + 1
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(af)+50)))
	ex = base.B2i32(uint32(b5) < uint32(ew))
	if uint32(b5) < uint32(ew) {
		ea = ex
		eb = H
		cK = W
		aZ = bE
		ax = cV
		cL = az
		ay = b5
		cM = aA
		bB = bF
		c6 = aM
		goto ax
	}
	ey = ex
	ez = b5
	goto aN
aP:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = g7
	goto aQ
aR:
	m.StepsLeft = b - 1
	g9 = Fn1678(m, b8, 52)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		k = c
		l = b8
		n = ag
		o = e
		p = ah
		q = cW
		r = b6
		s = b7
		t = d
		u = Q
		v = O
		w = f
		x = ai
		y = aj
		z = ak
		A = al
		B = K
		C = L
		E = an
		D = 13
		goto a
	}
	I = g9
	goto aS
aT:
	b9 = b8
	goto aU
aV:
	if b9 != 0 {
		eE = b9
		cd = b6
		ce = b7
		goto aZ
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(I))) = bk
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = bk
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = eA
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bk
	hd = 65535
	*(*uint16)(unsafe.Add(a, uint32(I)+34)) = uint16(hd)
	he = 19
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(he)
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cX
	if Q == eA {
		a1 = cX
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Q
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = hf & 4194824
	eB = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if eB <= 0 {
		a1 = cX
		goto l
	}
	eC = eB + 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = eC
	a1 = eC
l:
	hg = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(hg)+140))
	eD = base.B2i32(a1 <= bG)
	if a1 <= bG {
		a2 = eD
		a3 = ag
		a4 = ah
		aB = I
		a5 = a1
		a6 = bG
		a7 = Q
		a8 = ai
		a9 = aj
		ba = ak
		bb = al
		bl = an
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	ca = eD
	cb = a1
	cc = bG
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1719(m, c, 16968911, R)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		k = c
		l = ca
		n = ag
		o = e
		p = ah
		q = I
		r = cb
		s = cc
		t = d
		u = Q
		v = O
		w = f
		x = ai
		y = aj
		z = ak
		A = al
		B = K
		C = L
		E = an
		D = 14
		goto a
	}
	goto aY
a0:
	cf = 0
	hl = base.B2i32(Q == cf)
	if Q == cf {
		a2 = hl
		a3 = ag
		a4 = ah
		aB = cf
		a5 = cd
		a6 = ce
		a7 = Q
		a8 = ai
		a9 = aj
		ba = ak
		bb = al
		bl = an
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = hm
	cY = cf
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1658(m, cg, Q)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		k = c
		l = cg
		n = ag
		o = e
		p = ah
		q = cY
		r = cd
		s = ce
		t = d
		u = Q
		v = O
		w = f
		x = ai
		y = aj
		z = ak
		A = al
		B = K
		C = L
		E = an
		D = 15
		goto a
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	hq = Fn2262(m, c, O, aB)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		k = c
		l = a2
		n = a3
		o = e
		p = a4
		q = aB
		r = a5
		s = a6
		t = d
		u = a7
		v = O
		w = f
		x = a8
		y = a9
		z = ba
		A = bb
		B = K
		C = L
		E = bl
		D = 16
		goto a
	}
	eF = hq
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = 0
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(R)+36)) = c7
	*(*int64)(unsafe.Add(a, uint32(R)+28)) = c7
	*(*int64)(unsafe.Add(a, uint32(R)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	ch = R + 12
	goto a7
a8:
	m.StepsLeft = b - 1
	hu = Fn2296(m, ch, S)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		k = c
		l = ch
		n = aC
		o = e
		p = aD
		q = bc
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 17
		goto a
	}
	bd = hu
	goto a9
ba:
	eG = bd
	goto bb
bc:
	eH = hw
	goto bd
be:
	bH = 0
	m.StepsLeft = b - 1
	hA = Fn2352(m, c, aO, S, bH, bH, bH, bH, bH)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		k = c
		l = bd
		n = aC
		o = e
		p = aD
		q = bc
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 18
		goto a
	}
	am = hA
	goto bf
bg:
	bI = c
	be = e
	eJ = aO
	goto bh
bi:
	eK = hC
	goto bj
bk:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(j == 19) != 0 {
		goto b3
	}
	c0 = bI
b4:
	hJ = m.G1
	if hJ == 0 {
		eN = c0
		ci = be
		goto bo
	}
	c1 = c0
	goto bl
b3:
	m.StepsLeft = b - 1
	hH = Fn1852(m, d, 162, bI, aP, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		k = bI
		l = bd
		n = aC
		o = be
		p = aD
		q = am
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 19
		goto a
	}
	c0 = hH
	goto b4
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = be + 1
	hL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bf = hL + be*20
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = eL
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bf))) = 162
	eM = bf
	goto bn
bp:
	eO = base.B2i32(am == 0)
	if am == 0 {
		cj = eO
		c3 = ci
		c4 = am
		goto i
	}
	c2 = eO
	goto bq
br:
	m.StepsLeft = b - 1
	Fn2363(m, am)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		k = c2
		l = bd
		n = aC
		o = ci
		p = aD
		q = am
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 20
		goto a
	}
	goto bs
bt:
	eP = cj
	goto bu
bv:
	eQ = hP
	goto bw
bx:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(j == 21) != 0 {
		goto b5
	}
b6:
	goto by
b5:
	m.StepsLeft = b - 1
	Fn1658(m, aR, S)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		k = cj
		l = bd
		n = aC
		o = c3
		p = aD
		q = c4
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 21
		goto a
	}
	goto b6
bz:
	if f == 0 {
		goto m
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if eR-1 == f {
		goto b7
	}
	hU = *(*int32)(unsafe.Add(a, uint32(d)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+83)))
	if hV != 0 {
		goto b8
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d)+104))
	eS = hW + f*20
b9:
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = eR
m:
	m.G0 = R + 48
	goto bA
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = f
	goto m
b8:
	eS = 18698504
	goto b9
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, hf, hg, hh, hi, hj, A, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, y, cN, bs, aT, en, U, bt, cO, V, H, I int32
	var Y, eo, ep, hy, hz, hA, hB, hC, hD, hE, e, hF, hG, eq, er, hH int32
	var W, N, Z, hI, ac, bu, es, hJ, hK, et, aU, hL, hM, hN, hO, hP int32
	var bv, bw, ag, hQ, eu, hR, hS, J, hT, hU, t, hV, hW, ev, hX, cP int32
	var hY, ew, hZ, h0, cQ, h1, h2, h3, ex, h4, bx, h5, h6, ah, aa, h7 int32
	var ey, h8, h9, ia, ib, ic, aq, id, cR, ie, ig, ez, eA, eB, cS, ih int32
	var cT, ii, ij, ik, il, im, eC, in, io, C, by, ip, iq, ir, is, it int32
	var iu, iv, eD, iw, ix, bz, eE, iy, iz, eF, bA, iA, eG, iB, cU, cV int32
	var cW, iC, eH, iD, iE, eI, iF, iG, iH, iI, iJ, iK, iL, iM, eJ, iN int32
	var iO, iP, cX, iQ, bB, iR, eK, cY, cZ, c0, c1, c2, iS, iT, iU, c3 int32
	var v, aV, c4, aW, iV, eL, bC, aX, aY, iW, iX, iY, ar, iZ, eM, bD int32
	var c, i0, eN, bE, c5, i1, c6, eO, eP, eQ, aZ, bF, as, eR, eS, eT int32
	var a0, i2, i3, c7, eU, eV, eW, c8, a1, a2, c9, bG, i4, eX, eY, da int32
	var i5, i6, i7, i8, eZ, a3, db, i9, e0, e1, bH, e2, e3, e4, e5, e6 int32
	var e7, e8, dc, dd, de, bI, ja, df, dg, bJ, e9, jb, fa, fb, fc, dh int32
	var bK, bL, bM, bN, bO, bP, jc, jd, bQ, je, fd, jf, jg, fe, jh, ff int32
	var u, fg, bR, a4, di, d, ai, aj, dj, ji, jj, bS, jk, bT, jl, dk int32
	var jm, fh, jn, fi, bU, bV, a5, O, jo, a6, jp, fj, dl, bW, P, jq int32
	var a7, fk, jr, fl, fm, fn, fo, bX, dm, dn, js, jt, ju, fp, fq, fr int32
	var Q, jv, fs, jw, jx, jy, a8, ak, jz, bY, ft, fu, do, dp, jA, dq int32
	var jB, jC, jD, jE, jF, fv, jG, jH, D, bZ, jI, jJ, jK, jL, jM, jN int32
	var jO, fw, jP, jQ, b0, fx, jR, jS, fy, b1, jT, fz, jU, dr, ds, dt int32
	var jV, fA, jW, jX, fB, jY, jZ, j0, j1, j2, j3, j4, j5, fC, j6, j7 int32
	var j8, du, j9, fD, a9, ba, ka, fE, kb, fF, kc, fG, b2, E, b3, ad int32
	var kd, b4, ke, b5, fH, fI, fJ, fK, fL, fM, b6, dv, dw, kf, kg, dx int32
	var dy, ab, b7, kh, fN, fO, fP, ki, b8, dz, kj, kk, kl, bb, bc, km int32
	var dA, kn, dB, ko, dC, kp, kq, kr, ks, kt, fQ, ku, kv, F, b9, kw int32
	var kx, ky, kz, kA, kB, kC, fR, kD, kE, ca, fS, kF, kG, fT, cb, kH int32
	var fU, kI, dD, dE, dF, kJ, fV, kK, kL, fW, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, fX, kU, kV, kW, dG, kX, fY, dH, kY, dI, cc, cd, kZ, k0 int32
	var k1, dJ, k2, w, ce, at, R, au, av, K, k3, bd, k4, k5, k6, k7 int32
	var k8, aw, k9, la, lb, lc, ld, le, dK, X, fZ, f0, dL, dM, lf, lg int32
	var lh, li, lj, lk, ll, dN, lm, cf, ax, ln, f1, lo, f2, lp, lq, cg int32
	var lr, f3, dO, be, ls, lt, lu, f4, lv, f5, dP, lw, dQ, lx, ly, f6 int32
	var ch, lz, f7, f8, ci, lA, f9, ga, gb, gc, lB, lC, lD, lE, lF, lG int32
	var ay, lH, lI, lJ, gd, lK, cj, lL, ge, dR, lM, bf, lN, lO, lP, lQ int32
	var lR, bg, lS, lT, lU, lV, lW, x, gf, gg, dS, ck, lX, lY, lZ, l4 int32
	var l5, l6, l7, dT, l8, gh, ae, cl, l9, ma, az, cm, mb, dU, mc, gi int32
	var gj, gk, cn, co, md, gl, gm, me, mf, dV, mg, gn, mh, mi, mj, mk int32
	var gp, ml, gq, gr, cp, cq, dW, dX, mm, mn, mo, cr, gs, gt, dY, mp int32
	var gu, mq, mr, ms, dZ, mt, mu, gv, gw, mv, gx, gy, gz, gA, gB, mw int32
	var mx, my, mz, mA, mB, bh, mC, mD, mE, aA, mF, S, mG, gC, d0, al int32
	var mH, gD, mI, mJ, gE, gF, gG, gH, d1, d2, d3, mK, mL, mM, mN, mO int32
	var mP, gI, mQ, mR, cs, ct, mS, mT, mU, mV, mW, mX, mY, mZ, gJ, m0 int32
	var m1, gK, m2, m3, m4, m5, m6, m7, m8, m9, gL, na, nb, nc, d4, nd int32
	var gM, bi, bj, T, ne, nf, cu, gN, ng, cv, gO, cw, cx, cy, nh, gP int32
	var ni, nj, gQ, nk, gR, gS, gT, nl, d5, bk, bl, nm, gU, nn, no, gV int32
	var np, d6, aB, aC, cz, aD, aE, aF, nq, nr, ns, gW, nt, nu, aG, af int32
	var nv, gX, nw, nx, ny, bm, nz, nA, nB, bn, nC, d7, nD, nE, gY, nF int32
	var gZ, d8, nG, d9, nH, nI, nJ, nK, nL, g0, nM, nN, G, cA, nO, nP int32
	var nQ, nR, nS, nT, nU, g1, nV, nW, cB, g2, nX, nY, g3, cC, nZ, g4 int32
	var n0, ea, eb, ec, n1, g5, n2, n3, g6, n4, n5, n6, n7, n8, n9, oa int32
	var ob, g7, oc, od, oe, ed, of, ee, og, aH, aI, aJ, aK, aL, am, aM int32
	var aN, aO, oh, oi, oj, g8, cD, cE, cF, an, cG, cH, cI, cJ, ok, ol int32
	var aP, om, on, aQ, oo, f, g, h, i, j, k, l, n, o, p, q int32
	var r, op, oq, or, os, ot, ou, B, ov, ow, ox int32
	var oy, ef, g9, oz, ha, oA, ao, ap, hb, aR, hc, eg, oB, bo, eh, ei int64
	var ej, cK, ek, cL, z, oC, oD, oE, oF, oG, bp, bq, el, hd, br, he int64
	var aS, cM, oH, s int64
	var em float64
	_ = hO
	L = 0
	hf = m.G1
	if hf == 2 {
		goto E
	}
	y = l0
	cN = l1
	bs = l2
	aT = l3
	en = L
	U = L
	bt = L
	cO = L
	V = L
	H = L
	I = L
	Y = L
	eo = L
	ep = L
	ef = 0
F:
	hy = m.G1
	if hy == 2 {
		goto G
	}
	e = L
H:
	hF = m.G1
	if hF == 0 {
		goto I
	}
	W = en
	N = eo
	Z = ep
J:
	hI = m.G1
	if hI == 0 {
		goto K
	}
	bv = cN
	bw = bs
	ag = cO
	ap = ef
L:
	hQ = m.G1
	eu = 0
	if base.B2i32(hQ == eu)|base.B2i32(e == eu) != 0 {
		goto M
	}
	J = bt
N:
	hT = m.G1
	if hT == 0 {
		goto O
	}
	t = bv
P:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	cP = bw
R:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	cQ = cP
T:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	ex = cQ
V:
	h4 = m.G1
	if h4 != 0 {
		goto W
	}
	bx = base.B2i32(t == 0)
X:
	h5 = m.G1
	if h5 == 0 {
		goto Y
	}
	ah = bx
	aa = ag
	aR = ap
Z:
	h7 = m.G1
	if ah != 0 {
		goto aa
	}
	ey = 1
ab:
	if ey != 0 {
		goto ac
	}
ad:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	aq = U
af:
	id = m.G1
	if id == 0 {
		goto ag
	}
	cS = t
ah:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	bB = J
aj:
	iR = m.G1
	if bB != 0 {
		goto ak
	}
	eK = 1
al:
	if eK == 0 {
		aQ = bB
		goto d
	}
	cY = cS
	cZ = ah
	c0 = aq
	c1 = bB
	c2 = aa
	eg = aR
p:
	iS = m.G1
	if iS == 0 {
		goto am
	}
	c3 = cY
	v = cZ
	aV = c0
	c4 = c1
	aW = c2
	bo = eg
an:
	iV = m.G1
	if iV == 0 {
		goto ao
	}
	bC = c3
	aX = W
	aY = Y
ap:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	ar = c4
ar:
	iZ = m.G1
	if iZ == 0 {
		goto as
	}
	bD = bC
	c = V
at:
	i0 = m.G1
	if i0 == 0 {
		goto au
	}
	bE = bD
	c5 = aX
av:
	i1 = m.G1
	if i1 == 0 {
		goto aw
	}
	eO = bE
	eP = aV
	eQ = aY
ax:
	aZ = eO
	bF = c5
	as = eP
	eR = aW
	eS = H
	eT = I
	a0 = eQ
	eh = bo
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = m.G1
	if i2 == 0 {
		goto az
	}
	a1 = eR
	a2 = eS
	c9 = eT
	bG = a0
	cK = eh
aA:
	i4 = m.G1
	if i4|c9 == 0 {
		goto aB
	}
	da = c9
aC:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(e == 8) != 0 {
		goto aD
	}
aE:
	i7 = m.G1
	if i7 == 0 {
		goto aF
	}
	eZ = bF
aG:
	a3 = eZ
	db = da
aH:
	i9 = m.G1
	if i9 == 0 {
		goto aI
	}
	e3 = aZ
	e4 = as
	e5 = a1
aJ:
	e6 = e3
	e7 = a3
	e8 = e4
	dc = e5
	dd = a2
	de = db
	bI = bG
	ek = cK
aK:
	ja = m.G1
	if ja == 0 {
		goto aL
	}
	fa = e6
	fb = e7
	fc = e8
aM:
	dh = fa
	bK = fb
	bL = fc
	bM = dc
	bN = dd
	bO = de
	bP = bI
	cL = ek
q:
	jc = m.G1
	if jc == 0 {
		goto aN
	}
	bQ = dh
aO:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(e == 9) != 0 {
		goto aP
	}
	fe = bQ
aQ:
	jh = m.G1
	if jh == 0 {
		goto aR
	}
	ff = bM
aS:
	u = y
	fg = fe
	bR = bK
	a4 = bL
	di = ar
	d = ff
	ai = bN
	aj = bO
	dj = bP
	z = cL
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = m.G1
	if ji == 0 {
		goto aU
	}
	bS = fg
aV:
	jk = m.G1
	if jk == 0 {
		goto aW
	}
	bU = bS
	bV = bR
	a5 = di
	O = dj
aX:
	jo = m.G1
	if jo == 0 {
		goto aY
	}
	dl = bU
	bW = bV
	P = a4
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	bX = dl
	dm = bW
	dn = ai
a1:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 10) != 0 {
		goto a2
	}
a3:
	ju = m.G1
	if ju != 0 {
		goto a4
	}
	fp = 17928984
a5:
	fq = dm
	fr = dn
	Q = fp
a6:
	jv = m.G1
	if jv == 0 {
		goto a7
	}
	a8 = fq
	ak = fr
a8:
	jz = m.G1
	if jz|a8 == 0 {
		goto a9
	}
	do = a5
	dp = aj
ba:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 11) != 0 {
		goto bb
	}
	fD = dp
bc:
	a9 = do
	ba = fD
bd:
	ka = m.G1
	if ka == 0 {
		goto be
	}
	b2 = a8
	E = P
	b3 = ak
	ad = ba
bf:
	kd = m.G1
	if kd == 0 {
		goto bg
	}
	b6 = b2
	dv = a9
	dw = O
bh:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 12) != 0 {
		goto bi
	}
bj:
	dx = b6
	dy = dv
	ab = b3
	b7 = dw
r:
	kh = m.G1
	if kh == 0 {
		goto bk
	}
	b8 = dx
	dz = dy
bl:
	kj = m.G1
	if kj == 0 {
		goto bm
	}
	bb = b8
	bc = b7
bn:
	km = m.G1
	if km|bc == 0 {
		goto bo
	}
	dB = dz
bp:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 13) != 0 {
		goto bq
	}
	fY = dB
br:
	dH = fY
bs:
	kY = m.G1
	if kY == 0 {
		goto bt
	}
bu:
	dI = bb
	cc = dH
	cd = bc
bv:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(e == 14) != 0 {
		goto bw
	}
	dJ = dI
bx:
	k2 = m.G1
	if k2 == 0 {
		aH = u
		aI = Q
		aJ = dJ
		aK = E
		aL = cc
		am = d
		aM = ab
		aN = ad
		aO = cd
		aS = z
		goto f
	}
	w = Q
	ce = dJ
	at = E
	R = cc
	au = ab
	av = ad
	K = cd
s:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 15) != 0 {
		goto by
	}
	cj = ce
bz:
	lL = m.G1
	if lL == 0 {
		goto bA
	}
	dR = cj
bB:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(e == 16) != 0 {
		goto bC
	}
	S = au
bD:
	mG = m.G1
	if mG == 0 {
		goto bE
	}
	d0 = dR
	al = at
bF:
	mH = m.G1
	if mH == 0 {
		goto bG
	}
	d2 = d0
	d3 = av
bH:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(e == 17) != 0 {
		goto bI
	}
	gM = d3
bJ:
	bi = w
	bj = d2
	T = gM
g:
	ne = m.G1
	if ne == 0 {
		goto bK
	}
	cw = bi
	cx = bj
	cy = al
	bp = z
bL:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(e == 18) != 0 {
		goto bM
	}
	gQ = cx
bN:
	nk = m.G1
	if nk == 0 {
		goto bO
	}
	d5 = cw
	bk = gQ
	bl = cy
	bq = bp
bP:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(e == 19) != 0 {
		goto bQ
	}
	gV = d5
bR:
	np = m.G1
	if np == 0 {
		cD = u
		cE = bk
		cF = bl
		an = R
		cG = d
		cH = S
		cI = T
		cJ = K
		cM = bq
		goto h
	}
	d6 = gV
	aB = bk
	aC = bl
	cz = R
	aD = S
	aE = T
	aF = K
	el = bq
bS:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(e == 20) != 0 {
		goto bT
	}
	gW = u
bU:
	nt = m.G1
	if nt == 0 {
		goto bV
	}
	aG = gW
	af = d6
	br = el
bW:
	nv = m.G1
	if aG != 0 {
		goto bX
	}
	gX = 1
bY:
	if gX != 0 {
		goto bZ
	}
b0:
	ny = m.G1
	if ny != 0 {
		goto b1
	}
	bm = 0
b2:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 22) != 0 {
		goto b3
	}
	bn = d
b4:
	nC = m.G1
	if nC == 0 {
		goto b5
	}
	d8 = aG
b6:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(e == 23) != 0 {
		goto b7
	}
	ee = bm
b8:
	og = m.G1
	if og == 0 {
		aP = ee
		goto e
	}
	aH = d8
	aI = af
	aJ = aB
	aK = aC
	aL = ee
	am = bn
	aM = aD
	aN = aE
	aO = aF
	aS = br
f:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(e == 24) != 0 {
		goto b9
	}
	g8 = aL
ca:
	cD = aH
	cE = aJ
	cF = aK
	an = g8
	cG = am
	cH = aM
	cI = aN
	cJ = aO
	cM = aS
h:
	ok = m.G1
	if ok == 0 {
		goto cb
	}
cc:
	aP = an
e:
	om = m.G1
	if om == 0 {
		goto cd
	}
ce:
	aQ = aP
d:
	oo = m.G1
	if oo == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + -64
	hj = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(A)))
	hl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hq = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hr = *(*int32)(unsafe.Add(a, uint32(A)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(A)+36))
	ht = *(*int32)(unsafe.Add(a, uint32(A)+40))
	oy = *(*int64)(unsafe.Add(a, uint32(A)+44))
	hu = *(*int32)(unsafe.Add(a, uint32(A)+52))
	hv = *(*int32)(unsafe.Add(a, uint32(A)+56))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	y = hk
	cN = hx
	bs = hl
	aT = hm
	en = hn
	U = ho
	bt = hq
	cO = hp
	V = hr
	H = hs
	I = ht
	Y = hu
	eo = hv
	ep = hw
	ef = oy
	goto F
a:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = r
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(B)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = Z
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - -64
	m.StepsLeft = b
	return 0
G:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	e = hE
	goto H
I:
	hG = m.G0
	eq = hG - 16
	m.G0 = eq
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	hH = *(*int32)(unsafe.Add(a, uint32(er)+36))
	W = hH
	N = er
	Z = eq
	goto J
K:
	switch W {
	case 0, 3:
		c3 = cN
		v = bs
		aV = U
		c4 = bt
		aW = cO
		bo = ef
		goto an
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	g9 = int64(1) << (uint(base.I64_extend_i32_u(bu)) % 64) & 1347440720
	es = base.B2i32(g9 == 0)
	if es == 0 {
		goto cg
	}
	hP = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if hP == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 0
	bv = Z + 12
	bw = es
	ag = ac
	ap = g9
	goto L
cg:
	if bu&36 != 0 {
		goto ci
	}
	if bu&8 != 0 {
		goto cj
	}
	ha = 0
	if bu&18 == 0 {
		ao = ha
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if hJ == 0 {
		ao = ha
		goto b
	}
	hK = m.G0
	et = 16
	aU = hK - et
	m.G0 = aU
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	m.StepsLeft = b - 1
	hO = Fn1832(m, hL, aU+8, hM, hN)
	a = m.M
	b = m.StepsLeft
	oA = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	m.G0 = aU + et
	ao = oA
b:
	*(*int64)(unsafe.Add(a, uint32(aT))) = ao
	aQ = 0
	goto d
ci:
	oz = *(*int64)(unsafe.Add(a, uint32(ac)))
	ao = oz
	goto b
cj:
	em = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(em, float64(-9.223372036854775e+18)) != 0 {
		goto ck
	}
	if base.F64_gt(em, float64(9.223372036854775e+18)) != 0 {
		goto cl
	}
	ao = base.I64_trunc_sat_f64_s(em)
	goto b
ck:
	ao = int64(-9223372036854775807 - 1)
	goto b
cl:
	ao = 9223372036854775807
	goto b
ch:
	aQ = 20
	goto d
M:
	m.StepsLeft = b - 1
	hR = Fn2808(m, y, 7, bv)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = y
		g = bv
		h = bw
		i = W
		j = U
		k = bt
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = 0
		goto a
	}
	J = hR
	goto N
O:
	if J != 0 {
		aQ = J
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = hU
	goto P
Q:
	m.StepsLeft = b - 1
	hW = Fn1819(m, t, 0)
	a = m.M
	b = m.StepsLeft
	ev = 1
	hX = m.G1
	if hX == ev {
		f = y
		g = t
		h = bw
		i = W
		j = U
		k = J
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = ev
		goto a
	}
	cP = hW
	goto R
S:
	ew = 1
	m.StepsLeft = b - 1
	hZ = Fn1819(m, t, ew)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == ew {
		f = y
		g = t
		h = cP
		i = W
		j = U
		k = J
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = 2
		goto a
	}
	cQ = hZ
	goto T
U:
	m.StepsLeft = b - 1
	h2 = Fn1708(m, t)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		f = y
		g = t
		h = cQ
		i = W
		j = U
		k = J
		l = ag
		n = V
		o = H
		p = I
		q = Y
		s = ap
		r = 3
		goto a
	}
	ex = h2
	goto V
W:
	bx = ex
	goto X
Y:
	if bx != 0 {
		cY = t
		cZ = bx
		c0 = U
		c1 = J
		c2 = ag
		eg = ap
		goto p
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	hb = *(*int64)(unsafe.Add(a, uint32(t)+136))
	ah = base.B2i32(hb <= 0)
	aa = h6
	aR = hb
	goto Z
aa:
	ey = h7
	goto ab
ac:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 4) != 0 {
		goto cm
	}
cn:
	goto ad
cm:
	m.StepsLeft = b - 1
	Fn1716(m, aa, t)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		f = y
		g = t
		h = ah
		i = W
		j = U
		k = J
		l = aa
		n = V
		o = H
		p = I
		q = Y
		s = aR
		r = 4
		goto a
	}
	goto cn
ae:
	m.StepsLeft = b - 1
	ib = Fn1717(m, t)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		f = y
		g = t
		h = ah
		i = W
		j = U
		k = J
		l = aa
		n = V
		o = H
		p = I
		q = Y
		s = aR
		r = 5
		goto a
	}
	aq = ib
	goto af
ag:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = cR
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+151)) = uint8(ie)
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = hc
	ig = 65282
	*(*uint16)(unsafe.Add(a, uint32(t)+148)) = uint16(ig)
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(t)+64)) = hc
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = cR
	if aq == cR {
		goto co
	}
	eB = t
cp:
	cS = eB
	goto ah
co:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+83)))
	eA = base.B2i32(ez == 0)
	if ez == 0 {
		cY = eA
		cZ = ah
		c0 = aq
		c1 = J
		c2 = aa
		eg = aR
		goto p
	}
	eB = eA
	goto cp
ai:
	cT = 0
	ii = m.G1
	if ii == 2 {
		goto cq
	}
	C = aa
	by = aq
cr:
	ip = m.G1
	if ip == 2 {
		goto cs
	}
	eD = cT
ct:
	iw = m.G1
	if iw == 0 {
		goto cu
	}
	bz = cT
	eE = cT
cv:
	iy = m.G1
	if iy == 0 {
		goto cw
	}
	cW = by
cx:
	iC = m.G1
	eH = 0
	if base.B2i32(iC == eH)|base.B2i32(eD == eH) != 0 {
		goto cy
	}
cz:
	iE = m.G1
	if iE == 0 {
		goto cA
	}
	eI = cW
cB:
	iF = m.G1
	if iF == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iQ = m.G1
	if iQ == 1 {
		f = y
		g = cS
		h = ah
		i = W
		j = aq
		k = J
		l = aa
		n = V
		o = H
		p = I
		q = Y
		s = aR
		r = 6
		goto a
	}
	bB = cX
	goto aj
cq:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 8
	im = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(eC)))
	io = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	C = in
	by = io
	goto cr
cD:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = C
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = cW
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 8
	cX = 0
	goto i
cs:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	eD = iv
	goto ct
cu:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(C)+83)))
	bz = ix
	eE = base.B2i32(by == 3082)
	goto cv
cw:
	if eE|bz&255 == 0 {
		eI = by
		goto cB
	}
	iz = base.B2i32(bz&255 == 0)
	if bz&255 == 0 {
		cV = iz
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)+220))
	if eF != 0 {
		cV = eF
		goto t
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(C)+320)) = bA
	*(*uint8)(unsafe.Add(a, uint32(C)+83)) = uint8(bA)
	iA = *(*int32)(unsafe.Add(a, uint32(C)+328))
	eG = iA - 1
	*(*int32)(unsafe.Add(a, uint32(C)+328)) = eG
	if eG == bA {
		goto cE
	}
	cU = bA
cF:
	*(*uint16)(unsafe.Add(a, uint32(C)+332)) = uint16(cU)
	cV = cU
t:
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = 7
	cW = cV
	goto cx
cE:
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(C)+334)))
	cU = iB
	goto cF
cy:
	m.StepsLeft = b - 1
	Fn1726(m, C, 7)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto cD
	}
	goto cz
cA:
	cX = 7
	goto i
cC:
	iG = *(*int32)(unsafe.Add(a, uint32(C)+72))
	cX = eI & iG
	goto i
ak:
	eK = iR
	goto al
am:
	iT = *(*int32)(unsafe.Add(a, uint32(y)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	oB = *(*int64)(unsafe.Add(a, uint32(iU)+40))
	*(*int64)(unsafe.Add(a, uint32(aT))) = oB
	aQ = 0
	goto d
ao:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eL
	bC = c3 | 4
	aX = Z + 8
	aY = eL
	goto ap
aq:
	m.StepsLeft = b - 1
	iX = Fn2808(m, y, bC, aX)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		f = y
		g = bC
		h = v
		i = aX
		j = aV
		k = c4
		l = aW
		n = V
		o = H
		p = I
		q = aY
		s = bo
		r = 7
		goto a
	}
	ar = iX
	goto ar
as:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bD = base.B2i32(eM == 0)
	c = eM
	goto at
au:
	if bD != 0 {
		dh = bD
		bK = aX
		bL = aV
		bM = aW
		bN = H
		bO = I
		bP = aY
		cL = bo
		goto q
	}
	eN = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	bE = base.B2i32(eN <= 0)
	c5 = eN
	goto av
aw:
	if bE != 0 {
		e6 = bE
		e7 = c5
		e8 = aV
		dc = aW
		dd = H
		de = I
		bI = aY
		ek = bo
		goto aK
	}
	c6 = 0
	eO = c6
	eP = c6
	eQ = c6
	goto ax
az:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c7 = i3 + aZ
	eU = c7 + 16
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	if eV&4 == 0 {
		c8 = a0
		ej = eh
		goto u
	}
	ei = *(*int64)(unsafe.Add(a, uint32(c7)))
	if 1 < uint64(ei) {
		c8 = a0
		ej = ei
		goto u
	}
	if 30 < uint32(as) {
		goto cG
	}
	eW = int32(1) << (uint(as) % 32)
cH:
	c8 = eW | a0
	ej = ei
u:
	a1 = c7
	a2 = eU
	c9 = eV & 36864
	bG = c8
	cK = ej
	goto aA
cG:
	eW = -2147483648
	goto cH
aB:
	eX = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	eY = base.B2i32(eX == 0)
	if eX == 0 {
		a3 = bF
		db = eY
		goto aH
	}
	da = eY
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1783(m, a1)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		f = y
		g = aZ
		h = v
		i = bF
		j = as
		k = ar
		l = a1
		n = c
		o = a2
		p = da
		q = bG
		s = cK
		r = 8
		goto a
	}
	goto aE
aF:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	eZ = i8
	goto aG
aI:
	e0 = 1
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(e0)
	e1 = aZ + 40
	bH = as + e0
	e2 = base.B2i32(bH < base.I32_extend16_s(a3))
	if bH < base.I32_extend16_s(a3) {
		aZ = e1
		bF = a3
		as = bH
		eR = e2
		eS = a2
		eT = db
		a0 = bG
		eh = cK
		goto ay
	}
	e3 = e1
	e4 = bH
	e5 = e2
	goto aJ
aL:
	df = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+220))
	bJ = df & (bI ^ dg)
	e9 = base.B2i32(dg^bJ == 0)
	if dg^bJ == 0 {
		dh = e9
		bK = bJ
		bL = df
		bM = dc
		bN = dd
		bO = de
		bP = bI
		cL = ek
		goto q
	}
	jb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(jb)
	fa = e9
	fb = bJ
	fc = df
	goto aM
aN:
	jd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = jd
	goto aO
aP:
	fd = 1
	m.StepsLeft = b - 1
	jf = Fn1822(m, c, fd, bQ)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == fd {
		f = y
		g = bQ
		h = v
		i = bK
		j = bL
		k = ar
		l = bM
		n = c
		o = bN
		p = bO
		q = bP
		s = cL
		r = 9
		goto a
	}
	fe = jf
	goto aQ
aR:
	if ar != 0 {
		aP = ar
		goto e
	}
	ff = 2
	goto aS
aU:
	jj = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bS = base.B2i32(jj+1 < d)
	goto aV
aW:
	if bS != 0 {
		d6 = bS
		aB = bR
		aC = a4
		cz = di
		aD = ai
		aE = aj
		aF = dj
		el = z
		goto bS
	}
	bT = 0
	jl = *(*int32)(unsafe.Add(a, uint32(N)+24))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d+jl-2))))
	jm = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if base.B2i32(dk == bT)&base.B2i32(jm != bT) != 0 {
		cD = u
		cE = bR
		cF = a4
		an = bT
		cG = d
		cH = ai
		cI = aj
		cJ = dk
		cM = z
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v+d<<2)))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(fh)+16)))
	fi = 1025
	bU = fh
	bV = base.B2i32(jn&fi != fi)
	a5 = bT
	O = dk
	goto aX
aY:
	if bV != 0 {
		w = bU
		ce = bV
		at = a4
		R = a5
		au = ai
		av = aj
		K = O
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jp = base.B2i32(a6 == 0)
	if a6 == 0 {
		w = bU
		ce = jp
		at = a6
		R = a5
		au = ai
		av = aj
		K = O
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a6)+120))
	dl = fj
	bW = base.B2i32(fj == 0)
	P = a6
	goto aZ
a0:
	if bW != 0 {
		fm = bW
		fn = ai
		goto v
	}
	a7 = d - 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(P)+144)))
	jr = base.B2i32(uint32(fk) <= uint32(a7))
	if uint32(fk) <= uint32(a7) {
		fm = jr
		fn = a7
		goto v
	}
	fl = a7 * 40
	fq = fl
	fr = a7
	Q = fl + dl
	goto a6
v:
	fo = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(fo)+64)) = 25
	bX = fo
	dm = fm
	dn = fn
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1726(m, bX, 25)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		f = u
		g = bX
		h = v
		i = dm
		j = P
		k = a5
		l = d
		n = c
		o = dn
		p = aj
		q = O
		s = z
		r = 10
		goto a
	}
	goto a3
a4:
	fp = bX
	goto a5
a7:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+16)))
	if fs&8192 != 0 {
		goto cI
	}
cJ:
	jx = *(*int32)(unsafe.Add(a, uint32(P)))
	jy = *(*int32)(unsafe.Add(a, uint32(P)+36))
	a8 = jy
	ak = jx
	goto a8
cI:
	jw = fs&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(Q)+16)) = uint16(jw)
	goto cJ
a9:
	bY = 0
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+83)))
	fu = base.B2i32(ft == bY)
	if ft == bY {
		a9 = fu
		ba = bY
		goto bd
	}
	do = fu
	dp = bY
	goto ba
bb:
	dq = 0
	jB = m.G1
	if jB == 2 {
		goto cK
	}
	D = ak
	bZ = a8
cL:
	jI = m.G1
	if jI == 2 {
		goto cM
	}
	fw = dq
cN:
	jP = m.G1
	if jP == 0 {
		goto cO
	}
	b0 = dq
	fx = dq
cP:
	jR = m.G1
	if jR == 0 {
		goto cQ
	}
	dt = bZ
cR:
	jV = m.G1
	fA = 0
	if base.B2i32(jV == fA)|base.B2i32(fw == fA) != 0 {
		goto cS
	}
cT:
	jX = m.G1
	if jX == 0 {
		goto cU
	}
	fB = dt
cV:
	jY = m.G1
	if jY == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j9 = m.G1
	if j9 == 1 {
		f = u
		g = Q
		h = v
		i = a8
		j = P
		k = do
		l = d
		n = c
		o = ak
		p = dp
		q = O
		s = z
		r = 11
		goto a
	}
	fD = du
	goto bc
cK:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 8
	jF = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(fv)))
	jH = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	D = jG
	bZ = jH
	goto cL
cX:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = D
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = dt
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 8
	du = 0
	goto j
cM:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	fw = jO
	goto cN
cO:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+83)))
	b0 = jQ
	fx = base.B2i32(bZ == 3082)
	goto cP
cQ:
	if fx|b0&255 == 0 {
		fB = bZ
		goto cV
	}
	jS = base.B2i32(b0&255 == 0)
	if b0&255 == 0 {
		ds = jS
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(D)+220))
	if fy != 0 {
		ds = fy
		goto w
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+320)) = b1
	*(*uint8)(unsafe.Add(a, uint32(D)+83)) = uint8(b1)
	jT = *(*int32)(unsafe.Add(a, uint32(D)+328))
	fz = jT - 1
	*(*int32)(unsafe.Add(a, uint32(D)+328)) = fz
	if fz == b1 {
		goto cY
	}
	dr = b1
cZ:
	*(*uint16)(unsafe.Add(a, uint32(D)+332)) = uint16(dr)
	ds = dr
w:
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = 7
	dt = ds
	goto cR
cY:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(D)+334)))
	dr = jU
	goto cZ
cS:
	m.StepsLeft = b - 1
	Fn1726(m, D, 7)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto cX
	}
	goto cT
cU:
	du = 7
	goto j
cW:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)+72))
	du = fB & jZ
	goto j
be:
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = ba
	fE = *(*int32)(unsafe.Add(a, uint32(N)+64))
	kb = base.B2i32(fE == 0)
	if fE == 0 {
		aH = u
		aI = Q
		aJ = kb
		aK = P
		aL = a9
		am = d
		aM = ak
		aN = ba
		aO = O
		aS = z
		goto f
	}
	fF = O & 255
	if fF != 0 {
		aH = u
		aI = Q
		aJ = fF
		aK = P
		aL = a9
		am = d
		aM = ak
		aN = ba
		aO = O
		aS = z
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	b2 = base.B2i32(fG == 0)
	E = fG
	b3 = 17928984
	ad = d + kc
	goto bf
bg:
	if b2 != 0 {
		dx = b2
		dy = a9
		ab = b3
		b7 = O
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+120))
	ke = base.B2i32(b4 == 0)
	if b4 == 0 {
		fK = ke
		fL = O
		goto x
	}
	b5 = ad - 1
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(E)+144)))
	fI = base.B2i32(uint32(fH) <= uint32(b5))
	if uint32(fH) <= uint32(b5) {
		fK = b5
		fL = fI
		goto x
	}
	fJ = b5 * 40
	dx = b4
	dy = fJ
	ab = fJ + b4
	b7 = fI
	goto r
x:
	fM = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(fM)+64)) = 25
	b6 = fM
	dv = fK
	dw = fL
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn1726(m, b6, 25)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		f = u
		g = Q
		h = v
		i = b6
		j = E
		k = dv
		l = d
		n = c
		o = b3
		p = ad
		q = dw
		s = z
		r = 12
		goto a
	}
	goto bj
bk:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+16)))
	fO = 0
	fP = base.B2i32(fN&8192 == fO)
	if fP == fO {
		goto c0
	}
c1:
	b8 = base.B2i32(E == 0)
	dz = fP
	goto bl
c0:
	ki = fN&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(ki)
	goto c1
bm:
	if b8 != 0 {
		dI = b8
		cc = dz
		cd = b7
		goto bv
	}
	kk = *(*int32)(unsafe.Add(a, uint32(E)+36))
	kl = *(*int32)(unsafe.Add(a, uint32(E)))
	bb = kl
	bc = kk
	goto bn
bo:
	dA = 0
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+83)))
	if kn == dA {
		dH = dA
		goto bs
	}
	dB = dA
	goto bp
bq:
	dC = 0
	kp = m.G1
	if kp == 2 {
		goto c2
	}
	F = bb
	b9 = bc
c3:
	kw = m.G1
	if kw == 2 {
		goto c4
	}
	fR = dC
c5:
	kD = m.G1
	if kD == 0 {
		goto c6
	}
	ca = dC
	fS = dC
c7:
	kF = m.G1
	if kF == 0 {
		goto c8
	}
	dF = b9
c9:
	kJ = m.G1
	fV = 0
	if base.B2i32(kJ == fV)|base.B2i32(fR == fV) != 0 {
		goto da
	}
db:
	kL = m.G1
	if kL == 0 {
		goto dc
	}
	fW = dF
dd:
	kM = m.G1
	if kM == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kX = m.G1
	if kX == 1 {
		f = u
		g = Q
		h = v
		i = bb
		j = E
		k = dB
		l = d
		n = c
		o = ab
		p = ad
		q = bc
		s = z
		r = 13
		goto a
	}
	fY = dG
	goto br
c2:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 8
	kt = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(fQ)))
	kv = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	F = ku
	b9 = kv
	goto c3
df:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = 0
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = F
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = dF
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 8
	dG = 0
	goto k
c4:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	fR = kC
	goto c5
c6:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+83)))
	ca = kE
	fS = base.B2i32(b9 == 3082)
	goto c7
c8:
	if fS|ca&255 == 0 {
		fW = b9
		goto dd
	}
	kG = base.B2i32(ca&255 == 0)
	if ca&255 == 0 {
		dE = kG
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(F)+220))
	if fT != 0 {
		dE = fT
		goto y
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(F)+320)) = cb
	*(*uint8)(unsafe.Add(a, uint32(F)+83)) = uint8(cb)
	kH = *(*int32)(unsafe.Add(a, uint32(F)+328))
	fU = kH - 1
	*(*int32)(unsafe.Add(a, uint32(F)+328)) = fU
	if fU == cb {
		goto dg
	}
	dD = cb
dh:
	*(*uint16)(unsafe.Add(a, uint32(F)+332)) = uint16(dD)
	dE = dD
y:
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = 7
	dF = dE
	goto c9
dg:
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(F)+334)))
	dD = kI
	goto dh
da:
	m.StepsLeft = b - 1
	Fn1726(m, F, 7)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto df
	}
	goto db
dc:
	dG = 7
	goto k
de:
	kN = *(*int32)(unsafe.Add(a, uint32(F)+72))
	dG = fW & kN
	goto k
bt:
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = dH
	goto bu
bw:
	m.StepsLeft = b - 1
	k0 = Fn1822(m, c, ad, ab)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		f = u
		g = Q
		h = v
		i = dI
		j = E
		k = cc
		l = d
		n = c
		o = ab
		p = ad
		q = cd
		s = z
		r = 14
		goto a
	}
	dJ = k0
	goto bx
by:
	bd = 0
	k4 = m.G1
	if k4 == 2 {
		goto di
	}
	dK = N
	X = w
	fZ = bd
	f0 = bd
	dL = bd
	dM = bd
dj:
	lf = m.G1
	if lf == 2 {
		goto dk
	}
	dN = bd
dl:
	lm = m.G1
	if lm == 0 {
		goto dm
	}
	cf = fZ
	ax = f0
dn:
	ln = m.G1
	if cf != 0 {
		goto do
	}
	f1 = 1
dp:
	if f1 == 0 {
		ci = ax
		goto l
	}
	lo = m.G1
	f2 = 0
	if base.B2i32(lo == f2)|base.B2i32(dN == f2) != 0 {
		goto dq
	}
	cg = dM
dr:
	lr = m.G1
	if lr == 0 {
		goto ds
	}
	dO = cf
	be = dL
dt:
	ls = m.G1
	if ls == 0 {
		goto du
	}
	dP = dO
dv:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(dN == 1) != 0 {
		goto dw
	}
	f6 = dP
dx:
	ch = f6
m:
	lz = m.G1
	if lz == 0 {
		goto dy
	}
	f8 = ax
dz:
	ci = f8
l:
	lA = m.G1
	if lA == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lK = m.G1
	if lK == 1 {
		f = u
		g = w
		h = v
		i = ce
		j = at
		k = R
		l = d
		n = c
		o = au
		p = av
		q = K
		s = z
		r = 15
		goto a
	}
	cj = gd
	goto bz
di:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 24
	k8 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	la = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	le = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dK = k9
	X = le
	fZ = la
	f0 = lb
	dL = lc
	dM = ld
	goto dj
A:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = gc
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = gb
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 24
	gd = 0
	goto z
dk:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	dN = ll
	goto dl
dm:
	oC = int64(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	cf = base.B2i32(int64(1)<<(uint(oC)%64)&281474976776193 == 0)
	ax = 0
	goto dn
do:
	f1 = ln
	goto dp
dq:
	m.StepsLeft = b - 1
	lp = Fn1784(m, X)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f9 = cf
		ga = dL
		gb = dM
		gc = 0
		goto A
	}
	cg = lp
	goto dr
ds:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	dO = base.B2i32(f3&2 == 0)
	be = f3
	goto dt
du:
	if dO != 0 {
		goto dB
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(X)+18)))
	if lt == 1 {
		lu = *(*int32)(unsafe.Add(a, uint32(X)+12))
		ch = lu
		goto m
	}
dB:
	if be&16 != 0 {
		goto dC
	}
	f5 = be & 1
	if f5 != 0 {
		ci = ax
		goto l
	}
	dP = f5
	goto dv
dC:
	f4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if be&1024 == 0 {
		ch = f4
		goto m
	}
	lv = *(*int32)(unsafe.Add(a, uint32(X)))
	ch = f4 + lv
	goto m
dw:
	dQ = 1
	m.StepsLeft = b - 1
	lx = Fn1788(m, X, dQ)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == dQ {
		f9 = dP
		ga = be
		gb = cg
		gc = dQ
		goto A
	}
	f6 = lx
	goto dx
dy:
	if ch < 17 {
		ci = ax
		goto l
	}
	oD = *(*int64)(unsafe.Add(a, uint32(cg)))
	f7 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	oE = *(*int64)(unsafe.Add(a, uint32(f7)+56))
	oF = *(*int64)(unsafe.Add(a, uint32(cg+8)))
	oG = *(*int64)(unsafe.Add(a, uint32(f7 - -64)))
	f8 = base.B2i32(oD^oE|(oF^oG) == 0)
	goto dz
dA:
	gd = ci
	goto z
bA:
	ge = base.B2i32(cj == 0)
	if cj == 0 {
		aH = u
		aI = w
		aJ = ge
		aK = at
		aL = R
		am = d
		aM = au
		aN = av
		aO = K
		aS = z
		goto f
	}
	dR = ge
	goto bB
bC:
	bf = 0
	lN = m.G1
	if lN == 2 {
		goto dD
	}
	x = w
	gf = bf
	gg = bf
	dS = bf
	ck = bf
dE:
	lX = m.G1
	if lX == 2 {
		goto dF
	}
	dT = bf
dG:
	l8 = m.G1
	if l8 == 0 {
		goto dH
	}
	ae = gf
	cl = gg
dI:
	l9 = m.G1
	if l9 == 0 {
		goto dJ
	}
	az = cl
	cm = dS
dK:
	mb = m.G1
	if mb == 0 {
		goto dL
	}
	cn = cm
	co = ck
dM:
	md = m.G1
	gl = 0
	if base.B2i32(md == gl)|base.B2i32(dT == gl) != 0 {
		goto dN
	}
	dV = ae
dO:
	mg = m.G1
	if mg == 0 {
		goto dP
	}
	gq = dV
	gr = az
dQ:
	cp = gq
	cq = gr
	dW = cn
	dX = co
B:
	mm = m.G1
	if mm == 0 {
		goto dR
	}
	cr = cp
	gs = cq
	gt = dW
	dY = dX
dS:
	mp = m.G1
	if mp == 0 {
		goto dT
	}
dU:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(dT == 1) != 0 {
		goto dV
	}
	gv = dY
dW:
	gw = gv
dX:
	mv = m.G1
	if mv == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	mF = m.G1
	if mF == 1 {
		f = u
		g = w
		h = v
		i = dR
		j = at
		k = R
		l = d
		n = c
		o = au
		p = av
		q = K
		s = z
		r = 16
		goto a
	}
	S = aA
	goto bD
dD:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 20
	lR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bg)))
	lT = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	x = lS
	gf = lW
	gg = lT
	dS = lU
	ck = lV
	goto dE
C:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = gB
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = x
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = gA
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 20
	aA = 0
	goto c
dF:
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	dT = l7
	goto dG
dH:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	ae = gh
	cl = base.B2i32(gh&18 == 0)
	goto dI
dJ:
	if cl != 0 {
		cr = ae
		gs = cl
		gt = dS
		dY = ck
		goto dS
	}
	ma = *(*int32)(unsafe.Add(a, uint32(x)+12))
	az = ma
	cm = base.B2i32(ae&1024 == 0)
	goto dK
dL:
	if cm != 0 {
		cp = ae
		cq = az
		dW = cm
		dX = ck
		goto B
	}
	dU = 0
	mc = *(*int32)(unsafe.Add(a, uint32(x)))
	gi = mc + az
	if gi <= dU {
		goto dZ
	}
	gk = gi
d0:
	cn = gk
	co = dU
	goto dM
dZ:
	gj = 1
	if ae&16 == 0 {
		cp = ae
		cq = az
		dW = gj
		dX = dU
		goto B
	}
	gk = gj
	goto d0
dN:
	gm = 1
	m.StepsLeft = b - 1
	me = Fn1720(m, x, cn, gm)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == gm {
		gx = ae
		gy = az
		gz = cn
		gA = co
		gB = 0
		goto C
	}
	dV = me
	goto dO
dP:
	if dV != 0 {
		gw = co
		goto dX
	}
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	if gn != 0 {
		goto d1
	}
d2:
	mj = *(*int32)(unsafe.Add(a, uint32(x)))
	mk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gp = mj + mk
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = gp
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	gq = ml & -1537
	gr = gp
	goto dQ
d1:
	mh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryFill(m, mh+mi, int32(0), gn)
	goto d2
dR:
	mn = cp | 16
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(mn)
	if cq != 0 {
		mo = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aA = mo
		goto c
	}
	aA = 0
	goto c
dT:
	gu = 514
	if cr&gu != gu {
		goto d3
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if mq == 1 {
		mr = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aA = mr
		goto c
	}
d3:
	if cr&1 == 0 {
		goto dU
	}
	aA = 0
	goto c
dV:
	dZ = 1
	m.StepsLeft = b - 1
	mt = Fn1671(m, x, dZ)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == dZ {
		gx = cr
		gy = gs
		gz = gt
		gA = dY
		gB = dZ
		goto C
	}
	gv = mt
	goto dW
dY:
	aA = gw
	goto c
bE:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	d0 = base.B2i32(gC&2 == 0)
	al = gC
	goto bF
bG:
	if d0 != 0 {
		goto d4
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	mI = base.B2i32(gD != 1)
	if gD == 1 {
		mJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
		bi = w
		bj = mI
		T = mJ
		goto g
	}
d4:
	if al&16 != 0 {
		goto d5
	}
	gH = 0
	d1 = al & 1
	if d1 != 0 {
		bi = w
		bj = d1
		T = gH
		goto g
	}
	d2 = d1
	d3 = gH
	goto bH
d5:
	gE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gF = base.B2i32(al&1024 == 0)
	if al&1024 == 0 {
		bi = w
		bj = gF
		T = gE
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = gG
	bj = gF
	T = gE + gG
	goto g
bI:
	mL = m.G1
	if mL == 2 {
		goto d6
	}
	cs = w
	ct = 1
d7:
	mS = m.G1
	mT = m.G1
	if mT == 2 {
		goto d8
	}
	gJ = 0
d9:
	if base.B2i32(mS == 0)|base.B2i32(gJ == 0) != 0 {
		goto ea
	}
	gK = ct
eb:
	m2 = m.G1
	if m2 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nd = m.G1
	if nd == 1 {
		f = u
		g = w
		h = v
		i = d2
		j = al
		k = R
		l = d
		n = c
		o = S
		p = d3
		q = K
		s = z
		r = 17
		goto a
	}
	gM = d4
	goto bJ
d6:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 8
	mP = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	mR = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	cs = mQ
	ct = mR
	goto d7
ed:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = 0
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cs
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = ct
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 8
	d4 = 0
	goto n
d8:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	gJ = mZ
	goto d9
ea:
	m.StepsLeft = b - 1
	m0 = Fn1671(m, cs, ct)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		goto ed
	}
	gK = m0
	goto eb
ec:
	if gK != 0 {
		m3 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
		d4 = m3
		goto n
	}
	d4 = 0
	goto n
bK:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if nf != 0 {
		goto ee
	}
	cv = 16
ef:
	gO = T + (cv ^ -1)
	cw = cv
	cx = cv + S + 1
	cy = gO
	bp = base.I64_extend_i32_s(gO)
	goto bL
ee:
	cu = 17
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu == T {
		goto eh
	}
	gN = cu + 1
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(cu+S))))
	if ng != 0 {
		cu = gN
		goto eg
	}
	cv = gN - 1
	goto ef
eh:
	aP = 20
	goto e
bM:
	gP = 1
	m.StepsLeft = b - 1
	ni = Fn1820(m, c, d, cx, bp, -1, gP)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == gP {
		f = u
		g = cw
		h = v
		i = cx
		j = cy
		k = R
		l = d
		n = c
		o = S
		p = T
		q = K
		s = bp
		r = 18
		goto a
	}
	gQ = ni
	goto bN
bO:
	gR = K & 255
	if gR != 0 {
		cD = u
		cE = gR
		cF = cy
		an = R
		cG = d
		cH = S
		cI = T
		cJ = K
		cM = bp
		goto h
	}
	gS = 16
	gT = cw - gS
	nl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	d5 = gT
	bk = d + nl
	bl = S + gS
	bq = base.I64_extend_i32_s(gT)
	goto bP
bQ:
	gU = 1
	m.StepsLeft = b - 1
	nn = Fn1820(m, c, bk, bl, bq, -1, gU)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == gU {
		f = u
		g = d5
		h = v
		i = bk
		j = bl
		k = R
		l = d
		n = c
		o = S
		p = T
		q = K
		s = bq
		r = 19
		goto a
	}
	gV = nn
	goto bR
bT:
	m.StepsLeft = b - 1
	nr = Fn1708(m, c)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		f = u
		g = d6
		h = v
		i = aB
		j = aC
		k = cz
		l = d
		n = c
		o = aD
		p = aE
		q = aF
		s = el
		r = 20
		goto a
	}
	gW = nr
	goto bU
bV:
	if c != 0 {
		nu = *(*int32)(unsafe.Add(a, uint32(c)))
		hd = *(*int64)(unsafe.Add(a, uint32(c)+136))
		aG = base.B2i32(hd <= 0)
		af = nu
		br = hd
		goto bW
	}
	aP = 0
	goto e
bX:
	gX = nv
	goto bY
bZ:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(e == 21) != 0 {
		goto ei
	}
ej:
	goto b0
ei:
	m.StepsLeft = b - 1
	Fn1716(m, af, c)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		f = aG
		g = af
		h = v
		i = aB
		j = aC
		k = cz
		l = d
		n = c
		o = aD
		p = aE
		q = aF
		s = br
		r = 21
		goto a
	}
	goto ej
b1:
	bm = cz
	goto b2
b3:
	m.StepsLeft = b - 1
	nA = Fn1717(m, c)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		f = aG
		g = af
		h = v
		i = aB
		j = aC
		k = bm
		l = d
		n = c
		o = aD
		p = aE
		q = aF
		s = br
		r = 22
		goto a
	}
	bn = nA
	goto b4
b5:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d7
	nD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(nD)
	he = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = he
	nE = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(nE)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = he
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d7
	if bn == d7 {
		goto ek
	}
	gZ = aG
el:
	d8 = gZ
	goto b6
ek:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	nF = base.B2i32(gY == 0)
	if gY == 0 {
		aP = bm
		goto e
	}
	gZ = nF
	goto el
b7:
	d9 = 0
	nH = m.G1
	if nH == 2 {
		goto em
	}
	G = af
	cA = bn
en:
	nO = m.G1
	if nO == 2 {
		goto eo
	}
	g1 = d9
ep:
	nV = m.G1
	if nV == 0 {
		goto eq
	}
	cB = d9
	g2 = d9
er:
	nX = m.G1
	if nX == 0 {
		goto es
	}
	ec = cA
et:
	n1 = m.G1
	g5 = 0
	if base.B2i32(n1 == g5)|base.B2i32(g1 == g5) != 0 {
		goto eu
	}
ev:
	n3 = m.G1
	if n3 == 0 {
		goto ew
	}
	g6 = ec
ex:
	n4 = m.G1
	if n4 == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	of = m.G1
	if of == 1 {
		f = d8
		g = af
		h = v
		i = aB
		j = aC
		k = bm
		l = bn
		n = c
		o = aD
		p = aE
		q = aF
		s = br
		r = 23
		goto a
	}
	ee = ed
	goto b8
em:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 8
	nL = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(nL)))
	nM = *(*int32)(unsafe.Add(a, uint32(g0)))
	nN = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	G = nM
	cA = nN
	goto en
ez:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = G
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = ec
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 8
	ed = 0
	goto o
eo:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	g1 = nU
	goto ep
eq:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+83)))
	cB = nW
	g2 = base.B2i32(cA == 3082)
	goto er
es:
	if g2|cB&255 == 0 {
		g6 = cA
		goto ex
	}
	nY = base.B2i32(cB&255 == 0)
	if cB&255 == 0 {
		eb = nY
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+220))
	if g3 != 0 {
		eb = g3
		goto D
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(G)+320)) = cC
	*(*uint8)(unsafe.Add(a, uint32(G)+83)) = uint8(cC)
	nZ = *(*int32)(unsafe.Add(a, uint32(G)+328))
	g4 = nZ - 1
	*(*int32)(unsafe.Add(a, uint32(G)+328)) = g4
	if g4 == cC {
		goto eA
	}
	ea = cC
eB:
	*(*uint16)(unsafe.Add(a, uint32(G)+332)) = uint16(ea)
	eb = ea
D:
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = 7
	ec = eb
	goto et
eA:
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+334)))
	ea = n0
	goto eB
eu:
	m.StepsLeft = b - 1
	Fn1726(m, G, 7)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto ez
	}
	goto ev
ew:
	ed = 7
	goto o
ey:
	n5 = *(*int32)(unsafe.Add(a, uint32(G)+72))
	ed = g6 & n5
	goto o
b9:
	m.StepsLeft = b - 1
	oi = Fn1822(m, c, am, aI)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		f = aH
		g = aI
		h = v
		i = aJ
		j = aK
		k = aL
		l = am
		n = c
		o = aM
		p = aN
		q = aO
		s = aS
		r = 24
		goto a
	}
	g8 = oi
	goto ca
cb:
	ol = base.B2i32(an == 0)
	if an == 0 {
		u = cD
		fg = ol
		bR = cE
		a4 = cF
		di = an
		d = cG + 1
		ai = cH
		aj = cI
		dj = cJ
		z = cM
		goto aT
	}
	goto cc
cd:
	on = *(*int32)(unsafe.Add(a, uint32(N)))
	oH = *(*int64)(unsafe.Add(a, uint32(on)+40))
	*(*int64)(unsafe.Add(a, uint32(aT))) = oH
	goto ce
cf:
	m.G0 = Z + 16
	m.StepsLeft = b
	return aQ
}
func Fn2990(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, gS, gT, gU, gV, gW, f, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, j, F, G, y, r, e, dW int32
	var dX, dY, b6, dZ, d0, bd, d1, at, d2, d3, au, hf, hg, hh, hi, hj int32
	var hk, hl, H, hm, hn, d4, b7, d5, b8, b9, d6, be, aL, ho, d7, hp int32
	var d8, hq, ca, d9, cb, ea, eb, ec, ed, ee, ef, cc, cd, eg, hr, eh int32
	var ei, ce, bf, cf, cg, ej, ek, el, em, en, bg, ch, bh, z, u, s int32
	var av, w, I, v, hs, aw, eo, ht, ep, hu, ci, cj, eq, hv, hw, er int32
	var ck, es, cl, et, cm, eu, ev, hx, J, aM, hy, hz, aN, hA, ew, hB int32
	var ex, hC, hD, bi, hE, hF, bj, hG, ey, K, hH, hI, ez, hJ, L, hK int32
	var eA, cn, aq, aO, hL, eB, eC, eD, co, eE, bk, cp, bl, N, hM, ar int32
	var bm, eF, eG, cq, cr, bn, hN, bo, eH, hO, eI, hP, hQ, eJ, cs, ct int32
	var hR, eK, eL, cu, cv, eM, hS, eN, eO, eP, cw, cx, cy, cz, hT, cA int32
	var hU, eQ, hV, eR, eS, eT, eU, hW, bp, bq, br, bs, bt, hX, hY, bu int32
	var hZ, h0, h1, cB, h2, h3, h4, h5, h6, eV, eW, cC, eX, h7, h8, bv int32
	var h9, ia, cD, eY, eZ, cE, bw, ib, bx, e0, cF, cG, e1, by, aP, ic int32
	var e2, id, e3, cH, ie, ig, e4, cI, e5, e6, e7, ih, e8, e9, fa, cJ int32
	var cK, fb, ii, fc, fd, fe, cL, cM, aQ, cN, cO, ij, ff, fg, fh, fi int32
	var fj, x, ax, ay, aR, aS, O, cP, fk, aT, cQ, bz, bA, bB, bC, az int32
	var bD, aA, bE, bF, ik, il, aU, im, fl, in, io, ip, bG, iq, ir, cR int32
	var is, bH, cS, it, cT, cU, cV, bI, iu, iv, iw, d, ix, fm, iy, iz int32
	var fn, iA, fo, iB, l, fp, iC, iD, iE, aV, aW, cW, bJ, iF, cX, cY int32
	var iG, iH, fq, fr, aB, cZ, bK, fs, iI, ft, fu, iJ, iK, iL, fv, bL int32
	var fw, fx, c0, c1, fy, iM, c2, fz, c3, P, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, fA, c4, iV, bM, fB, fC, fD, A, aC, aD, fE, c5, c6, fF int32
	var B, bN, fG, c7, c8, c9, da, db, dc, aX, dd, de, iW, fH, fI, df int32
	var aY, aZ, iX, iY, a0, iZ, fJ, i0, i1, i2, bO, i3, dg, i4, i5, i6 int32
	var i7, aE, i8, i9, dh, fK, ja, fL, c, bP, jb, di, a1, as, jc, jd int32
	var fM, fN, je, jf, jg, a2, Q, fO, dj, fP, jh, ji, fQ, jj, fR, jk int32
	var jl, fS, a3, fT, jm, n, fU, jn, jo, jp, a4, a5, dk, bQ, jq, dl int32
	var dm, jr, js, fV, fW, aF, dn, bR, fX, jt, fY, fZ, ju, jv, jw, f0 int32
	var bS, f1, f2, do, dp, f3, jx, dq, f4, dr, R, jy, jz, jA, jB, jC int32
	var jD, jE, jF, f5, ds, jG, bT, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, dt, gg, gh, du, jH, a6, o, bU, g, bV, C, bW, jI, gi, jJ int32
	var jK, dv, jL, p, jM, jN, jO, a7, a8, dw, bX, jP, dx, dy, jQ, jR int32
	var gj, gk, aG, dz, bY, gl, jS, gm, gn, jT, jU, jV, gp, bZ, gq, gr int32
	var dA, dB, gs, jW, dC, gt, dD, S, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var gu, dE, j5, gv, dF, j6, dG, gw, q, j7, aH, j8, j9, ka, a9, ba int32
	var dH, b0, kb, dI, dJ, kc, kd, gx, gy, aI, dK, b1, gz, ke, gA, gB int32
	var kf, kg, kh, gC, b2, gD, gE, dL, dM, gF, ki, dN, gG, dO, T, kj int32
	var kk, kl, km, kn, ko, kp, kq, gH, dP, kr, gI, b3, gJ, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var ks, kt, ku, kv, kw, kx, h, ky, kz, kA int32
	var kB, kC, an, bb, aJ, i, dQ, b4, bc, dR, gK, aK, dS, b5, gL, t int64
	var dT, gM, D, dU, gN, E, dV, gO, kD, gP, gQ, gR, ao, ap int64
	_, _, _ = h3, h5, ji
	k = 0
	gS = m.G1
	if gS == 2 {
		goto q
	}
	j = l0
	an = l1
	F = l2
	G = l3
	y = l4
	r = l5
	e = l6
	dW = k
	dX = k
	dY = k
	b6 = k
	dZ = k
	d0 = k
	bd = k
	d1 = k
	at = k
	d2 = k
	d3 = k
	au = k
	bb = 0
r:
	hf = m.G1
	if hf == 2 {
		goto s
	}
	H = k
t:
	hm = m.G1
	if hm == 0 {
		goto u
	}
	bg = dW
	ch = dX
	bh = dY
	z = b6
	u = dZ
	s = d0
	av = bd
	w = d1
	I = d2
	v = d3
v:
	hs = m.G1
	if hs == 0 {
		goto w
	}
	J = bg
	aM = ch
x:
	hy = m.G1
	if hy == 0 {
		goto y
	}
	aN = bh
z:
	hA = m.G1
	if aN != 0 {
		goto A
	}
	ew = 1
B:
	if ew == 0 {
		bj = aN
		goto e
	}
	hB = m.G1
	ex = 0
	if base.B2i32(hB == ex)|base.B2i32(H == ex) != 0 {
		goto C
	}
	bi = aN
D:
	hE = m.G1
	if hE == 0 {
		goto E
	}
	bj = bi
e:
	hG = m.G1
	if hG == 0 {
		goto F
	}
	K = aM
	aJ = bb
G:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(H == 1) != 0 {
		goto H
	}
	L = av
I:
	hK = m.G1
	if hK == 0 {
		goto J
	}
	cn = bj
	aq = at
	aO = au
K:
	hL = m.G1
	if hL == 0 {
		goto L
	}
	bp = J
	bq = K
	br = cn
	bs = z
	bt = u
M:
	hX = m.G1
	if hX == 0 {
		goto N
	}
	bu = br
O:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(H == 2) != 0 {
		goto P
	}
	cB = bq
Q:
	h2 = m.G1
	if h2 == 0 {
		goto R
	}
	eW = bu
S:
	cC = cB
	eX = eW
T:
	h7 = m.G1
	if h7 == 0 {
		goto U
	}
	bv = eX
V:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(H == 3) != 0 {
		goto W
	}
X:
	cD = bp
	eY = cC
	eZ = bv
	cE = bs
	bw = bt
Y:
	ib = m.G1
	if ib == 0 {
		goto Z
	}
	ff = cD
	fg = eY
	fh = eZ
	fi = cE
	fj = bw
aa:
	x = j
	i = an
	ax = F
	ay = G
	aR = y
	aS = r
	O = e
	cP = ff
	fk = fg
	aT = fh
	cQ = fi
	bz = fj
	bA = s
	bB = H
	bC = L
	az = w
	bD = aq
	aA = I
	bE = v
	bF = aO
	dQ = aJ
ab:
	ik = m.G1
	if ik == 0 {
		goto ac
	}
	aU = fk
ad:
	im = m.G1
	if aU != 0 {
		goto ae
	}
	fl = 1
af:
	if fl == 0 {
		cR = aU
		goto f
	}
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bB == 4) != 0 {
		goto ag
	}
	bG = aU
ah:
	iq = m.G1
	if iq == 0 {
		goto ai
	}
	cR = bG
f:
	is = m.G1
	if is == 0 {
		goto aj
	}
	cU = cP
	cV = cR
	bI = cQ
	b4 = dQ
ak:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(bB == 5) != 0 {
		goto al
	}
	d = cU
am:
	ix = m.G1
	if ix == 0 {
		goto an
	}
	A = x
	aK = i
	aC = ax
	aD = ay
	fE = aR
	c5 = aS
	c6 = O
	fF = d
	B = cV
	bN = aT
	fG = bI
	c7 = bz
	c8 = bA
	c9 = bB
	da = bC
	db = az
	dc = bD
	aX = aA
	dd = bE
	de = bF
	dS = b4
ao:
	iW = m.G1
	if iW == 0 {
		goto ap
	}
	df = fE
	aY = fF
	aZ = fG
aq:
	iX = m.G1
	if iX == 0 {
		goto ar
	}
	a0 = df
as:
	iZ = m.G1
	if a0 != 0 {
		goto at
	}
	fJ = 1
au:
	if fJ == 0 {
		dg = a0
		goto g
	}
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c9 == 6) != 0 {
		goto av
	}
	bO = a0
aw:
	i3 = m.G1
	if i3 == 0 {
		goto ax
	}
	dg = bO
g:
	i4 = m.G1
	if i4 != 0 {
		goto ay
	}
	b5 = base.I64_extend_i32_s(aY) << 1
az:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(c9 == 7) != 0 {
		goto aA
	}
	aE = aY
aB:
	i8 = m.G1
	if i8 == 0 {
		goto aC
	}
	fL = aZ
aD:
	c = aE
	bP = fL
aE:
	jb = m.G1
	if jb != 0 {
		goto aF
	}
	di = 0 - bP
	gL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if gL == aK {
		a6 = A
		o = aC
		bU = aD
		g = c
		bV = di
		C = bP
		bW = aX
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 == 0 {
		goto aG
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(A)))
	if jc == 1 {
		goto aH
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	a2 = as + (a1 ^ -1)
	Q = jg + a2<<1
	if Q <= 127 {
		goto aI
	}
	if 16384 <= uint32(Q) {
		goto aJ
	}
	if a2 != 0 {
		goto aK
	}
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fR = c + jj
	jk = Q & 127
	*(*uint8)(unsafe.Add(a, uint32(fR)+1)) = uint8(jk)
	jl = int32(uint32(Q)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(jl)
	fS = 2
aM:
	a3 = as + fS - 1
b:
	fT = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
aG:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = c + jm
	t = aK - gL
	if uint64(t) <= 127 {
		goto aN
	}
	if uint64(t) <= 16383 {
		goto aO
	}
	if uint64(t) <= 72057594037927935 {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(t)
	dr = base.I32_wrap_i64(t)
	R = 128
	jy = int32(uint32(dr)>>8) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(jy)
	jz = int32(uint32(dr)>>15) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(jz)
	jA = int32(uint32(dr)>>22) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(jA)
	jB = base.I32_wrap_i64(int64(uint64(t)>>29)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(jB)
	jC = base.I32_wrap_i64(int64(uint64(t)>>36)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(jC)
	jD = base.I32_wrap_i64(int64(uint64(t)>>43)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(jD)
	jE = base.I32_wrap_i64(int64(uint64(t)>>50)) | R
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(jE)
	jF = base.I32_wrap_i64(int64(uint64(t)>>57)) | R
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(jF)
	f5 = 9
aQ:
	ds = f5
h:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aK
	jG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = ds + jG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f7 == 1 {
		a6 = A
		o = aC
		bU = aD
		g = c
		bV = di
		C = bT
		bW = f6
		goto c
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f8
	if f7 != 0 {
		goto aR
	}
	f9 = f8
aS:
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(f9)
	ga = di
	gb = f6
	gc = bT + 1
aT:
	gd = A
	ge = aC
	gf = aD
	dt = c
	gg = ga
	gh = gb
	du = gc
aU:
	jH = m.G1
	if jH == 0 {
		goto aV
	}
aW:
	a6 = gd
	o = ge
	bU = gf
	g = dt
	bV = gg
	C = du
	bW = gh
c:
	jI = m.G1
	if jI == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 88
	gW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(f)))
	gY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	kB = *(*int64)(unsafe.Add(a, uint32(f)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ha = *(*int32)(unsafe.Add(a, uint32(f)+68))
	hb = *(*int32)(unsafe.Add(a, uint32(f)+72))
	hc = *(*int32)(unsafe.Add(a, uint32(f)+76))
	hd = *(*int32)(unsafe.Add(a, uint32(f)+80))
	he = *(*int32)(unsafe.Add(a, uint32(f)+84))
	kC = *(*int64)(unsafe.Add(a, uint32(f)+4))
	j = gX
	an = kC
	F = gY
	G = gZ
	y = g0
	r = g1
	e = g2
	dW = g3
	dX = g4
	dY = g6
	b6 = g5
	dZ = g7
	d0 = g8
	bd = g9
	d1 = ha
	at = hb
	d2 = hc
	d3 = hd
	au = he
	bb = kB
	goto r
a:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = am
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ac
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = al
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 88
	m.StepsLeft = b
	return 0
s:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	H = hl
	goto t
u:
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e <= 0 {
		goto aY
	}
	b7 = e & 3
	d5 = 13
	if 4 <= uint32(e) {
		goto aZ
	}
	ed = d5
	ee = e
	ef = bd
a0:
	cc = r + ee - 1
	cd = ed
	eg = b7
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eh = cd ^ (hr ^ cd<<3)
	ei = 1
	ce = eg - ei
	if ce != 0 {
		cc = cc - ei
		cd = eh
		eg = ce
		goto a1
	}
	bf = eh
	cf = ce
	cg = ef
i:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(j)+20))
	el = y & 255
	em = base.I32_rem_u_s(bf^(el^bf<<3), d4)
	en = *(*int32)(unsafe.Add(a, uint32(ek+em<<2)))
	bg = base.B2i32(en == ej)
	ch = en
	bh = em
	z = cf
	u = d4
	s = ek
	av = cg
	w = e + 1
	I = base.B2i32(hn != ej)
	v = el
	goto v
aY:
	bf = 13
	cf = b6
	cg = bd
	goto i
aZ:
	b8 = d5
	b9 = e
	d6 = e & 2147483644
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = b9 + (r - 4)
	aL = 3
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(be+aL))))
	d7 = ho ^ b8<<(uint(aL)%32) ^ b8
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(be+2))))
	d8 = hp ^ d7<<(uint(aL)%32) ^ d7
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(be+1))))
	d9 = ca ^ d8<<(uint(aL)%32) ^ d8
	cb = hq ^ d9<<(uint(aL)%32) ^ d9
	ea = 4
	eb = b9 - ea
	ec = d6 - ea
	if ec != 0 {
		b8 = cb
		b9 = eb
		d6 = ec
		goto a2
	}
	if b7 == 0 {
		bf = cb
		cf = b7
		cg = ca
		goto i
	}
	ed = cb
	ee = eb
	ef = ca
	goto a0
w:
	if bg == 0 {
		goto a3
	}
	ev = bg
a4:
	hx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = ev
	aM = base.B2i32(hx<<1 < u)
	goto x
a3:
	aw = ch
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+40)))
	ht = base.B2i32(v != eo)
	if v != eo {
		cm = ht
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	hu = base.B2i32(w != ep)
	if w != ep {
		cm = hu
		goto j
	}
	if e != 0 {
		goto a6
	}
a7:
	cl = 0
a8:
	et = base.B2i32(cl == 0)
	if cl == 0 {
		A = j
		aK = an
		aC = F
		aD = G
		fE = y
		c5 = r
		c6 = e
		fF = et
		B = aw
		bN = bh
		fG = z
		c7 = u
		c8 = s
		c9 = H
		da = av
		db = w
		dc = at
		aX = I
		dd = v
		de = au
		dS = bb
		goto ao
	}
	cm = et
j:
	eu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eu != 0 {
		aw = eu
		goto a5
	}
	ev = cm
	goto a4
a6:
	ci = aw + 41
	cj = r
	eq = e
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	er = hv - hw
	if er != 0 {
		cl = er
		goto a8
	}
	ck = 1
	es = eq - ck
	if es != 0 {
		ci = ci + ck
		cj = cj + ck
		eq = es
		goto a9
	}
	goto a7
y:
	if aM != 0 {
		x = j
		i = an
		ax = F
		ay = G
		aR = y
		aS = r
		O = e
		cP = J
		fk = aM
		aT = bh
		cQ = z
		bz = u
		bA = s
		bB = H
		bC = av
		az = w
		bD = at
		aA = I
		bE = v
		bF = au
		dQ = bb
		goto ab
	}
	hz = *(*int32)(unsafe.Add(a, _consts[36]))
	aN = hz
	goto z
A:
	ew = hA
	goto B
C:
	m.StepsLeft = b - 1
	hC = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = J
		ab = aM
		ac = aN
		ad = z
		ae = u
		af = s
		ag = av
		ah = w
		ai = at
		aj = I
		ak = v
		al = au
		ap = bb
		am = 0
		goto a
	}
	bi = hC
	goto D
E:
	hF = base.B2i32(bi == 0)
	if bi == 0 {
		bj = hF
		goto e
	}
	m.StepsLeft = b
	return 7
F:
	ey = u << 3
	K = ey
	aJ = base.I64_extend_i32_u(ey)
	goto G
H:
	m.StepsLeft = b - 1
	hI = Fn1663(m, aJ)
	a = m.M
	b = m.StepsLeft
	ez = 1
	hJ = m.G1
	if hJ == ez {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = J
		ab = K
		ac = bj
		ad = z
		ae = u
		af = s
		ag = av
		ah = w
		ai = at
		aj = I
		ak = v
		al = au
		ap = aJ
		am = ez
		goto a
	}
	L = hI
	goto I
J:
	if L == 0 {
		goto ba
	}
	if K != 0 {
		goto bb
	}
bc:
	eA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = base.B2i32(eA <= 0)
	aq = u << 1
	aO = eA
	goto K
ba:
	m.StepsLeft = b
	return 7
bb:
	base.MemoryFill(m, L, int32(0), K)
	goto bc
L:
	if cn == 0 {
		goto bd
	}
	hV = base.B2i32(s == 0)
	if s == 0 {
		cD = J
		eY = K
		eZ = hV
		cE = z
		bw = u
		goto Y
	}
	eR = J
	eS = K
	eT = z
	eU = u
be:
	hW = *(*int32)(unsafe.Add(a, _consts[26]))
	bp = eR
	bq = eS
	br = base.B2i32(hW == 0)
	bs = eT
	bt = eU
	goto M
bd:
	eB = J
	eC = K
	eD = z
	co = k
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = s + co<<2
	bk = eB
	cp = eC
	bl = eD
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(eE)))
	if N != 0 {
		goto bh
	}
	eQ = co + 1
	if aO != eQ {
		eB = bk
		eC = cp
		eD = bl
		co = eQ
		goto bf
	}
	eR = bk
	eS = cp
	eT = bl
	eU = N
	goto be
bh:
	hM = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = hM
	ar = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ar <= 0 {
		goto bi
	}
	bm = ar & 3
	eF = 13
	if 4 <= uint32(ar) {
		goto bj
	}
	eK = eF
	eL = ar
bk:
	cu = eL + N + 39
	cv = eK
	eM = bm
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	eN = cv ^ (hS ^ cv<<3)
	eO = 1
	eP = cu - eO
	cw = eM - eO
	if cw != 0 {
		cu = eP
		cv = eN
		eM = cw
		goto bl
	}
	cx = eP
	cy = eN
	cz = cw
k:
	hT = base.I32_rem_u_s(cy, aq)
	cA = L + hT<<2
	hU = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = hU
	*(*int32)(unsafe.Add(a, uint32(cA))) = N
	bk = cx
	cp = cA
	bl = cz
	goto bg
bi:
	cx = bk
	cy = 13
	cz = bl
	goto k
bj:
	eG = 0
	cq = eF
	cr = eG
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = cr + (ar + N)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bn+39))))
	bo = 3
	eH = hN ^ cq<<(uint(bo)%32) ^ cq
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bn+38))))
	eI = hO ^ eH<<(uint(bo)%32) ^ eH
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bn+36))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bn+37))))
	eJ = hQ ^ eI<<(uint(bo)%32) ^ eI
	cs = hP ^ eJ<<(uint(bo)%32) ^ eJ
	ct = cr - 4
	if eG-ar&2147483644 != ct {
		cq = cs
		cr = ct
		goto bm
	}
	hR = base.B2i32(bm == 0)
	if bm == 0 {
		cx = hR
		cy = cs
		cz = bm
		goto k
	}
	eK = cs
	eL = ar + ct
	goto bk
N:
	if br != 0 {
		cC = bq
		eX = br
		goto T
	}
	hY = *(*int32)(unsafe.Add(a, _consts[28]))
	bu = hY
	goto O
P:
	m.StepsLeft = b - 1
	h0 = m.T0[bu].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = bp
		ab = bq
		ac = bu
		ad = bs
		ae = bt
		af = s
		ag = L
		ah = w
		ai = aq
		aj = I
		ak = v
		al = aO
		ap = aJ
		am = 2
		goto a
	}
	cB = h0
	goto Q
R:
	h3 = 18698088
	h4 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = h4 - cB
	h5 = 18698124
	h6 = *(*int32)(unsafe.Add(a, _consts[30]))
	eV = h6 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = eV
	eW = eV
	goto S
U:
	h8 = *(*int32)(unsafe.Add(a, _consts[27]))
	bv = h8
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		U = j
		ao = an
		V = F
		W = G
		X = y
		Y = r
		Z = e
		aa = bp
		ab = cC
		ac = bv
		ad = bs
		ae = bt
		af = s
		ag = L
		ah = w
		ai = aq
		aj = I
		ak = v
		al = aO
		ap = aJ
		am = 3
		goto a
	}
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	if e <= 0 {
		goto bn
	}
	bx = e & 3
	e0 = 13
	if 4 <= uint32(e) {
		goto bo
	}
	e8 = e0
	e9 = e
	fa = bw
bp:
	cJ = r + e9 - 1
	cK = e8
	fb = bx
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	fc = cK ^ (ii ^ cK<<3)
	fd = 1
	fe = cJ - fd
	cL = fb - fd
	if cL != 0 {
		cJ = fe
		cK = fc
		fb = cL
		goto bq
	}
	cM = fe
	aQ = fc
	cN = cL
	cO = fa
l:
	ij = base.I32_rem_u_s(aQ^(v^aQ<<3), aq)
	ff = cM
	fg = aQ
	fh = ij
	fi = cN
	fj = cO
	goto aa
bn:
	cM = cD
	aQ = 13
	cN = cE
	cO = bw
	goto l
bo:
	cF = e0
	cG = e
	e1 = e & 2147483644
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = cG + (r - 4)
	aP = 3
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(by+aP))))
	e2 = ic ^ cF<<(uint(aP)%32) ^ cF
	id = int32(*(*uint8)(unsafe.Add(a, uint32(by+2))))
	e3 = id ^ e2<<(uint(aP)%32) ^ e2
	cH = e3 << (uint(aP) % 32)
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(by+1))))
	e4 = ig ^ cH ^ e3
	cI = ie ^ e4<<(uint(aP)%32) ^ e4
	e5 = 4
	e6 = cG - e5
	e7 = e1 - e5
	if e7 != 0 {
		cF = cI
		cG = e6
		e1 = e7
		goto br
	}
	ih = base.B2i32(bx == 0)
	if bx == 0 {
		cM = ih
		aQ = cI
		cN = bx
		cO = cH
		goto l
	}
	e8 = cI
	e9 = e6
	fa = cH
	goto bp
ac:
	il = *(*int32)(unsafe.Add(a, _consts[36]))
	aU = il
	goto ad
ae:
	fl = im
	goto af
ag:
	m.StepsLeft = b - 1
	io = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		U = x
		ao = i
		V = ax
		W = ay
		X = aR
		Y = aS
		Z = O
		aa = cP
		ab = aU
		ac = aT
		ad = cQ
		ae = bz
		af = bA
		ag = bC
		ah = az
		ai = bD
		aj = aA
		ak = bE
		al = bF
		ap = dQ
		am = 4
		goto a
	}
	bG = io
	goto ah
ai:
	ir = base.B2i32(bG == 0)
	if bG == 0 {
		cR = ir
		goto f
	}
	m.StepsLeft = b
	return 7
aj:
	bH = O + 106
	cS = 128
	it = base.B2i32(uint32(cS) < uint32(bH))
	if uint32(cS) < uint32(bH) {
		goto bs
	}
	cT = cS
bt:
	cU = it
	cV = bH
	bI = cT
	b4 = base.I64_extend_i32_u(cT)
	goto ak
bs:
	cT = bH
	goto bt
al:
	m.StepsLeft = b - 1
	iv = Fn1663(m, b4)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		U = x
		ao = i
		V = ax
		W = ay
		X = aR
		Y = aS
		Z = O
		aa = cU
		ab = cV
		ac = aT
		ad = bI
		ae = bz
		af = bA
		ag = bC
		ah = az
		ai = bD
		aj = aA
		ak = bE
		al = bF
		ap = b4
		am = 5
		goto a
	}
	d = iv
	goto am
an:
	if d == 0 {
		goto bu
	}
	fm = O + 41
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bI
	if O != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(az+(d+40)))) = uint8(iy)
	iz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fn = iz + aT<<2
	iA = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = iA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fm
	fo = 1
	iB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = iB + fo
	*(*int32)(unsafe.Add(a, uint32(fn))) = d
	l = d + fm
	if uint64(i) <= 127 {
		goto bx
	}
	if uint64(i) <= 16383 {
		goto by
	}
	if uint64(i) <= 72057594037927935 {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(i)
	c3 = base.I32_wrap_i64(i)
	P = 128
	iN = int32(uint32(c3)>>8) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(iN)
	iO = int32(uint32(c3)>>15) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(iO)
	iP = int32(uint32(c3)>>22) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(iP)
	iQ = base.I32_wrap_i64(int64(uint64(i)>>29)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(iQ)
	iR = base.I32_wrap_i64(int64(uint64(i)>>36)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(iR)
	iS = base.I32_wrap_i64(int64(uint64(i)>>43)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(iS)
	iT = base.I32_wrap_i64(int64(uint64(i)>>50)) | P
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(iT)
	iU = base.I32_wrap_i64(int64(uint64(i)>>57)) | P
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iU)
	fA = 9
bA:
	c4 = fA
m:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	iV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = c4 + iV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bM
	fB = 0
	fC = *(*int32)(unsafe.Add(a, uint32(x)))
	if fC == 1 {
		a6 = x
		o = ax
		bU = ay
		g = d
		bV = fB
		C = bM
		bW = aA
		goto c
	}
	if fC != 0 {
		goto bB
	}
	fD = 0
bC:
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(fD)
	gd = x
	ge = ax
	gf = ay
	dt = d
	gg = fB
	gh = aA
	du = bM + 1
	goto aU
bu:
	m.StepsLeft = b
	return 7
bv:
	base.MemoryCopy(m, d+41, aS, O)
	goto bw
bx:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(i)
	c4 = fo
	goto m
by:
	fp = base.I32_wrap_i64(i)
	iC = fp & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(iC)
	iD = int32(uint32(fp)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(iD)
	c4 = 2
	goto m
bz:
	iE = m.G0
	aV = iE - 16
	dR = i
	aW = 1
	cW = aV + 3
	bJ = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = base.I32_wrap_i64(dR) | 128
	*(*uint8)(unsafe.Add(a, uint32(bJ+(aV+6)))) = uint8(iF)
	cX = 1
	cY = bJ + cX
	gK = int64(uint64(dR) >> 7)
	if gK != 0 {
		dR = gK
		aW = aW + cX
		cW = cW + cX
		bJ = cY
		goto bD
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+6)))
	iH = iG & 127
	*(*uint8)(unsafe.Add(a, uint32(aV)+6)) = uint8(iH)
	fq = aW & 3
	fr = 0
	if 4 <= uint32(aW) {
		goto bE
	}
	fw = bJ
	fx = fr
bF:
	c0 = l + fx
	c1 = aV + 6 + fw
	fy = fq
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(iM)
	c2 = 1
	fz = fy - c2
	if fz != 0 {
		c0 = c0 + c2
		c1 = c1 - c2
		fy = fz
		goto bG
	}
bH:
	fA = cY
	goto bA
bE:
	aB = cW
	cZ = fr
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = l + cZ
	fs = 3
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aB+fs))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(iI)
	ft = 1
	fu = 2
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB+fu))))
	*(*uint8)(unsafe.Add(a, uint32(bK+ft))) = uint8(iJ)
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ft))))
	*(*uint8)(unsafe.Add(a, uint32(bK+fu))) = uint8(iK)
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(bK+fs))) = uint8(iL)
	fv = 4
	bL = cZ + fv
	if aW&-4 != bL {
		aB = aB - fv
		cZ = bL
		goto bI
	}
	if fq == 0 {
		goto bH
	}
	fw = bL ^ -1 + cY
	fx = bL
	goto bF
bB:
	fD = -1
	goto bC
ap:
	fH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	df = base.B2i32(fH-fI <= 22)
	aY = fH
	aZ = fI
	goto aq
ar:
	if df != 0 {
		iY = *(*int32)(unsafe.Add(a, _consts[36]))
		a0 = iY
		goto as
	}
	c = B
	bP = aZ
	goto aE
at:
	fJ = iZ
	goto au
av:
	m.StepsLeft = b - 1
	i1 = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		U = A
		ao = aK
		V = aC
		W = aD
		X = a0
		Y = c5
		Z = c6
		aa = aY
		ab = B
		ac = bN
		ad = aZ
		ae = c7
		af = c8
		ag = da
		ah = db
		ai = dc
		aj = aX
		ak = dd
		al = de
		ap = dS
		am = 6
		goto a
	}
	bO = i1
	goto aw
ax:
	if bO == 0 {
		dg = bO
		goto g
	}
	m.StepsLeft = b
	return 7
ay:
	b5 = dS
	goto az
aA:
	m.StepsLeft = b - 1
	i6 = Fn1666(m, B, b5)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		U = A
		ao = aK
		V = aC
		W = aD
		X = dg
		Y = c5
		Z = c6
		aa = aY
		ab = B
		ac = bN
		ad = aZ
		ae = c7
		af = c8
		ag = da
		ah = db
		ai = dc
		aj = aX
		ak = dd
		al = de
		ap = b5
		am = 7
		goto a
	}
	aE = i6
	goto aB
aC:
	if aE == 0 {
		goto bJ
	}
	*(*uint32)(unsafe.Add(a, uint32(aE)+8)) = uint32(b5)
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dh = i9 + bN<<2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if fK != B {
		dh = fK
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = aE
	ja = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	fL = ja
	goto aD
bJ:
	m.StepsLeft = b
	return 7
aF:
	ga = B
	gb = aX
	gc = bP
	goto aT
aH:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if jd == 0 {
		a3 = as
		goto b
	}
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(as+c))) = uint8(fM)
	fN = as + 1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if je != fM {
		jf = 0
		*(*uint8)(unsafe.Add(a, uint32(fN+c))) = uint8(jf)
		a3 = as + 2
		goto b
	}
	a3 = fN
	goto b
aI:
	*(*uint8)(unsafe.Add(a, uint32(a1+c))) = uint8(Q)
	a3 = as
	goto b
aJ:
	if uint32(Q) < 268435456 {
		goto bL
	}
	fO = 5
bM:
	if uint32(Q) < 2097152 {
		goto bN
	}
	dj = fO
bO:
	if a2 != 0 {
		goto bP
	}
bQ:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ji = Fn2074(m, c+jh, base.I64_extend_i32_u(Q))
	a = m.M
	b = m.StepsLeft
	fS = dj
	goto aM
bL:
	fO = 4
	goto bM
bN:
	dj = 3
	goto bO
bP:
	fP = a1 + c
	base.MemoryCopy(m, fP+dj, fP+1, a2)
	goto bQ
aK:
	fQ = a1 + c
	base.MemoryCopy(m, fQ+2, fQ+1, a2)
	goto aL
aN:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(t)
	ds = 1
	goto h
aO:
	fU = base.I32_wrap_i64(t)
	jn = fU & 127
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(jn)
	jo = int32(uint32(fU)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(jo)
	ds = 2
	goto h
aP:
	jp = m.G0
	a4 = jp - 16
	dT = t
	a5 = 1
	dk = a4 + 3
	bQ = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = base.I32_wrap_i64(dT) | 128
	*(*uint8)(unsafe.Add(a, uint32(bQ+(a4+6)))) = uint8(jq)
	dl = 1
	dm = bQ + dl
	gM = int64(uint64(dT) >> 7)
	if gM != 0 {
		dT = gM
		a5 = a5 + dl
		dk = dk + dl
		bQ = dm
		goto bR
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+6)))
	js = jr & 127
	*(*uint8)(unsafe.Add(a, uint32(a4)+6)) = uint8(js)
	fV = a5 & 3
	fW = 0
	if 4 <= uint32(a5) {
		goto bS
	}
	f1 = bQ
	f2 = fW
bT:
	do = n + f2
	dp = a4 + 6 + f1
	f3 = fV
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(jx)
	dq = 1
	f4 = f3 - dq
	if f4 != 0 {
		do = do + dq
		dp = dp - dq
		f3 = f4
		goto bU
	}
bV:
	f5 = dm
	goto aQ
bS:
	aF = dk
	dn = fW
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = n + dn
	fX = 3
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(aF+fX))))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(jt)
	fY = 1
	fZ = 2
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(aF+fZ))))
	*(*uint8)(unsafe.Add(a, uint32(bR+fY))) = uint8(ju)
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(aF+fY))))
	*(*uint8)(unsafe.Add(a, uint32(bR+fZ))) = uint8(jv)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(bR+fX))) = uint8(jw)
	f0 = 4
	bS = dn + f0
	if a5&-4 != bS {
		aF = aF - f0
		dn = bS
		goto bW
	}
	if fV == 0 {
		goto bV
	}
	f1 = bS ^ -1 + dm
	f2 = bS
	goto bT
aR:
	f9 = -1
	goto aS
aV:
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = du
	goto aW
aX:
	if 0 <= o {
		goto bX
	}
	j6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(j6)
	b3 = C
d:
	gJ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	kD = int64(*(*int32)(unsafe.Add(a, uint32(gJ))))
	gP = kD + base.I64_extend_i32_s(bV+b3)
	gQ = 2147483647
	if gP < gQ {
		goto bY
	}
	gR = gQ
bZ:
	*(*uint32)(unsafe.Add(a, uint32(gJ))) = uint32(gR)
	m.StepsLeft = b
	return 0
n:
	q = g + gw
	j7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aH = dG - j7 + 2
	if uint32(aH) <= 127 {
		goto b0
	}
	if uint32(aH) <= 16383 {
		goto b1
	}
	E = base.I64_extend_i32_s(aH)
	if uint64(E) <= 72057594037927935 {
		goto b2
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(E)
	dO = base.I32_wrap_i64(E)
	T = 128
	kj = int32(uint32(dO)>>8) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+7)) = uint8(kj)
	kk = int32(uint32(dO)>>15) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+6)) = uint8(kk)
	kl = int32(uint32(dO)>>22) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+5)) = uint8(kl)
	km = base.I32_wrap_i64(int64(uint64(E)>>29)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(km)
	kn = base.I32_wrap_i64(int64(uint64(E)>>36)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(kn)
	ko = base.I32_wrap_i64(int64(uint64(E)>>43)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ko)
	kp = base.I32_wrap_i64(int64(uint64(E)>>50)) | T
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(kp)
	kq = base.I32_wrap_i64(int64(uint64(E)>>57)) | T
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kq)
	gH = 9
b3:
	dP = gH
o:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dG
	kr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gI = dP + kr
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gI
	b3 = gI
	goto d
b4:
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(o)
	dG = o
	gw = C
	goto n
bX:
	gi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if gi == 1 {
		goto b5
	}
	jK = int32(*(*int16)(unsafe.Add(a, uint32(g)+26)))
	if o != jK {
		goto b6
	}
	dF = C
b7:
	if bW != 0 {
		b3 = dF
		goto d
	}
	dG = bU
	gw = dF
	goto n
b5:
	jJ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(jJ)
	b3 = C
	goto d
b6:
	if gi != 0 {
		goto b4
	}
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C + dv
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(dv)
	jL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = g + jL
	if uint32(o) <= 127 {
		goto b8
	}
	if uint32(o) <= 16383 {
		goto b9
	}
	D = base.I64_extend_i32_u(o)
	if uint64(D) <= 72057594037927935 {
		goto ca
	}
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(D)
	dD = base.I32_wrap_i64(D)
	S = 128
	jX = int32(uint32(dD)>>8) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(jX)
	jY = int32(uint32(dD)>>15) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(jY)
	jZ = int32(uint32(dD)>>22) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(jZ)
	j0 = base.I32_wrap_i64(int64(uint64(D)>>29)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(j0)
	j1 = base.I32_wrap_i64(int64(uint64(D)>>36)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(j1)
	j2 = base.I32_wrap_i64(int64(uint64(D)>>43)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(j2)
	j3 = base.I32_wrap_i64(int64(uint64(D)>>50)) | S
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(j3)
	j4 = base.I32_wrap_i64(int64(uint64(D)>>57)) | S
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(j4)
	gu = 9
cb:
	dE = gu
p:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(o)
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gv = dE + j5
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gv
	dF = gv
	goto b7
b8:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	dE = dv
	goto p
b9:
	jM = o & 127
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(jM)
	jN = int32(uint32(o)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(jN)
	dE = 2
	goto p
ca:
	jO = m.G0
	a7 = jO - 16
	dU = D
	a8 = 1
	dw = a7 + 3
	bX = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = base.I32_wrap_i64(dU) | 128
	*(*uint8)(unsafe.Add(a, uint32(bX+(a7+6)))) = uint8(jP)
	dx = 1
	dy = bX + dx
	gN = int64(uint64(dU) >> 7)
	if gN != 0 {
		dU = gN
		a8 = a8 + dx
		dw = dw + dx
		bX = dy
		goto cc
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+6)))
	jR = jQ & 127
	*(*uint8)(unsafe.Add(a, uint32(a7)+6)) = uint8(jR)
	gj = a8 & 3
	gk = 0
	if 4 <= uint32(a8) {
		goto cd
	}
	gq = bX
	gr = gk
ce:
	dA = p + gr
	dB = a7 + 6 + gq
	gs = gj
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(jW)
	dC = 1
	gt = gs - dC
	if gt != 0 {
		dA = dA + dC
		dB = dB - dC
		gs = gt
		goto cf
	}
cg:
	gu = dy
	goto cb
cd:
	aG = dw
	dz = gk
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = p + dz
	gl = 3
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(aG+gl))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(jS)
	gm = 1
	gn = 2
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aG+gn))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gm))) = uint8(jT)
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(aG+gm))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gn))) = uint8(jU)
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gl))) = uint8(jV)
	gp = 4
	bZ = dz + gp
	if a8&-4 != bZ {
		aG = aG - gp
		dz = bZ
		goto ch
	}
	if gj == 0 {
		goto cg
	}
	gq = bZ ^ -1 + dy
	gr = bZ
	goto ce
b0:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aH)
	dP = 1
	goto o
b1:
	j8 = aH & 127
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(j8)
	j9 = int32(uint32(aH)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(j9)
	dP = 2
	goto o
b2:
	ka = m.G0
	a9 = ka - 16
	dV = E
	ba = 1
	dH = a9 + 3
	b0 = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = base.I32_wrap_i64(dV) | 128
	*(*uint8)(unsafe.Add(a, uint32(b0+(a9+6)))) = uint8(kb)
	dI = 1
	dJ = b0 + dI
	gO = int64(uint64(dV) >> 7)
	if gO != 0 {
		dV = gO
		ba = ba + dI
		dH = dH + dI
		b0 = dJ
		goto ci
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+6)))
	kd = kc & 127
	*(*uint8)(unsafe.Add(a, uint32(a9)+6)) = uint8(kd)
	gx = ba & 3
	gy = 0
	if 4 <= uint32(ba) {
		goto cj
	}
	gD = b0
	gE = gy
ck:
	dL = q + gE
	dM = a9 + 6 + gD
	gF = gx
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(ki)
	dN = 1
	gG = gF - dN
	if gG != 0 {
		dL = dL + dN
		dM = dM - dN
		gF = gG
		goto cl
	}
cm:
	gH = dJ
	goto b3
cj:
	aI = dH
	dK = gy
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = q + dK
	gz = 3
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(aI+gz))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(ke)
	gA = 1
	gB = 2
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(aI+gB))))
	*(*uint8)(unsafe.Add(a, uint32(b1+gA))) = uint8(kf)
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aI+gA))))
	*(*uint8)(unsafe.Add(a, uint32(b1+gB))) = uint8(kg)
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(b1+gz))) = uint8(kh)
	gC = 4
	b2 = dK + gC
	if ba&-4 != b2 {
		aI = aI - gC
		dK = b2
		goto cn
	}
	if gx == 0 {
		goto cm
	}
	gD = b2 ^ -1 + dJ
	gE = b2
	goto ck
bY:
	gR = gP
	goto bZ
}
func Fn3178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, hG, hH, hI, hJ, hK, w, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, c, ar, A, es, et, cF, eu int32
	var cG, ev, cH, cI, ew, P, F, G, H, I, d, h3, h4, h5, h6, h7 int32
	var h8, h9, e, ia, ib, cJ, ex, ey, ez, ic, eA, bk, cK, J, B, E int32
	var id, eB, eC, K, eD, eE, bl, U, Q, ie, eF, bm, z, ig, eG, eH int32
	var eI, cL, cM, cN, cO, ih, eJ, cP, ii, ij, ik, il, im, as, in, io int32
	var ip, iq, ir, is, bn, bo, cQ, bp, cR, eK, it, aD, iu, iv, iw, ix int32
	var iy, iz, iA, cS, iB, eL, cT, iC, iD, L, iE, iF, eM, aE, iG, cU int32
	var cV, eN, iH, cW, eO, iI, eP, iJ, iK, eQ, eR, eS, eT, iL, iM, iN int32
	var iO, iP, iQ, at, iR, iS, iT, eU, iU, eV, aa, eW, iV, bq, iW, V int32
	var iX, eX, iY, iZ, eY, i0, cX, i1, eZ, i2, i3, br, i4, i5, i6, au int32
	var i7, e0, e1, i8, i9, ja, jb, jc, bs, jd, je, jf, jg, cY, cZ, c0 int32
	var c1, jh, ji, jj, jk, jl, jm, jn, jo, e2, e3, jp, jq, aF, jr, js int32
	var jt, ju, jv, jw, jx, bt, jy, jz, jA, e4, jB, av, jC, jD, c2, jE int32
	var jF, jG, jH, jI, aw, jJ, jK, jL, jM, jN, jO, e5, c3, c4, aG, bu int32
	var c5, jP, jQ, jR, jS, jT, jU, jV, c6, jW, jX, ab, bv, aH, bw, c7 int32
	var jY, e6, c8, jZ, e7, e8, j0, j1, c9, j2, e9, da, db, j3, j4, fa int32
	var j5, fb, j6, fc, fd, fe, ff, j7, j8, j9, ka, kb, kc, ax, kd, ke int32
	var kf, fg, kg, bx, kh, fh, fi, ki, fj, fk, aI, by, bz, bA, kj, fl int32
	var dc, fm, fn, fo, aJ, aK, aL, aM, aN, kk, kl, fp, dd, fq, km, kn int32
	var aO, ko, R, kp, kq, kr, bB, ks, fr, fs, ft, fu, S, ac, ad, fv int32
	var fw, de, C, aP, bC, aQ, aR, df, kt, fx, fy, fz, ku, fA, kv, bD int32
	var dg, kw, kx, ky, aS, kz, kA, fB, kB, fC, fD, kC, aT, bE, ae, kD int32
	var kE, kF, af, kG, fE, fF, aU, bF, fG, fH, fI, fJ, kH, aV, fK, fL int32
	var ag, kI, fM, kJ, fN, ah, kK, fO, fP, fQ, fR, kL, aW, aX, aY, bG int32
	var bH, bI, bJ, kM, kN, kO, dh, kP, fS, di, fT, fU, dj, bK, bL, bM int32
	var bN, bO, kQ, kR, kS, dk, kT, fV, dl, dm, dn, do, bP, dp, dq, fW int32
	var dr, fX, ds, dt, kU, kV, bQ, T, W, kW, kX, kY, X, kZ, fY, ai int32
	var fZ, f0, du, D, aZ, bR, a0, a1, dv, k0, f1, f2, f3, k1, f4, k2 int32
	var bS, dw, k3, k4, k5, a2, k6, k7, f5, k8, f6, f7, k9, bT, bU, aj int32
	var la, lb, lc, ak, ld, bV, le, f8, f9, a3, bW, ga, gb, gc, gd, lf int32
	var a4, ge, gf, al, lg, gg, lh, gh, am, li, gi, gj, gk, gl, lj, a5 int32
	var a6, a7, bX, bY, bZ, b0, lk, ll, lm, dx, ln, gm, dy, gn, gp, dz int32
	var b1, b2, b3, b4, b5, lo, lp, lq, dA, lr, gq, dB, Y, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, ls, lt, gr, a8, b6, lu, gs, dM, lv int32
	var gt, dN, dO, b7, lw, lx, ly, ay, gu, b8, b9, a9, ca, cb, cc, cd int32
	var N, ce, cf, cg, ch, lz, ba, lA, gv, ci, cj, lB, bb, lC, lD, lE int32
	var lF, lG, an, lH, lI, lJ, lK, lL, lM, lN, dP, bc, dQ, gw, gx, ck int32
	var cl, lO, lP, lQ, lR, lS, lT, lU, cm, lV, lW, gy, cn, co, lX, lY int32
	var cp, lZ, gz, gA, l3, l4, bd, l5, gB, cq, l6, gC, l7, gD, l8, az int32
	var l9, gE, ma, gF, dR, dS, mb, mc, md, dT, me, dU, dV, dW, dX, dY int32
	var mf, mg, mh, mi, mj, mk, ao, ml, mm, mn, gG, mo, gH, gI, gJ, Z int32
	var mp, gK, gL, cr, be, cs, ct, gM, dZ, gN, O, d0, d1, d2, gO, mq int32
	var d3, mr, ms, mt, d4, mu, gP, gQ, gR, mv, d5, d6, mw, d7, d8, gS int32
	var bf, gT, d9, aA, mx, gU, bg, gV, gW, my, ap, aB, gX, gY, gZ, ea int32
	var g0, g1, g2, g3, g4, g5, cu, cv, cw, cx, cy, cz, cA, mz, aq, mA int32
	var mB, mC, mD, mE, bh, mF, mG, mH, mI, mJ, eb, ec, g6, g7, g8, mK int32
	var mL, mM, mN, mO, mP, mQ, ed, mR, mS, g9, ee, ef, mT, ha, hb, hc int32
	var hd, aC, eg, eh, ei, he, mU, hf, mV, ej, hg, cB, ek, el, bi, em int32
	var mW, hh, hi, mX, mY, en, mZ, cC, m0, hj, m1, m2, hk, hl, m3, m4 int32
	var m5, m6, m7, m8, bj, m9, na, nb, nc, nd, hm, hn, ho, hp, eo, hq int32
	var hr, hs, ht, hu, hv, hw, hx, ne, hy, nf, ng, nh, ni, nj, hz, nk int32
	var nl, ep, hA, nm, nn, no, np, nq, nr, ns, hB, nt, nu, cD, nv, eq int32
	var er, nw, hC, nx, ny, nz, nA, nB, nC, nD, nE, hD, nF, nG, nH, nI int32
	var nJ, cE, nK, hE, hF, nL, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, nM, nN, nO, nP, nQ, nR, x, nS, nT, nU int32
	_ = m0
	y = 0
	hG = m.G1
	if hG == 2 {
		goto x
	}
	c = l0
	ar = l1
	A = l2
	es = y
	et = y
	cF = y
	eu = y
	cG = y
	ev = y
	cH = y
	cI = y
	ew = y
	P = y
	F = y
	G = y
	H = y
	I = y
	d = y
y:
	h3 = m.G1
	if h3 == 2 {
		goto z
	}
	e = y
A:
	ia = m.G1
	if ia == 0 {
		goto B
	}
	bk = es
	cK = et
	J = eu
	B = ev
	E = ew
C:
	id = m.G1
	if id == 0 {
		goto D
	}
	eB = bk
	eC = cI
E:
	K = eB
	eD = cK
	eE = cF
	bl = cG
	U = cH
	Q = eC
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	if ie == 0 {
		goto G
	}
	bm = eD
	z = eE
H:
	ig = m.G1
	if ig == 0 {
		goto I
	}
	cN = bm
	cO = bl
J:
	ih = m.G1
	eJ = 0
	if base.B2i32(ih == eJ)|base.B2i32(e == eJ) != 0 {
		goto K
	}
	eV = cN
L:
	aa = eV
	eW = cO
M:
	iV = m.G1
	if iV != 0 {
		goto N
	}
	bq = base.B2i32(B == 0)
O:
	iW = m.G1
	if iW == 0 {
		goto P
	}
	V = bq
Q:
	iX = m.G1
	if V != 0 {
		goto R
	}
	eX = 1
S:
	if eX != 0 {
		goto T
	}
	eZ = aa
U:
	i2 = m.G1
	if i2 == 0 {
		goto V
	}
	br = eZ
W:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	au = br
Y:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	av = U
aa:
	jC = m.G1
	if jC == 0 {
		goto ab
	}
ac:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bx = V
ae:
	kh = m.G1
	if kh == 0 {
		goto af
	}
	fj = z
	fk = bx
ag:
	aI = au
	by = fj
	bz = fk
	bA = av
i:
	kj = m.G1
	if kj == 0 {
		goto ah
	}
	fm = K
	fn = Q
ai:
	fo = fm
	aJ = aI
	aK = by
	aL = bz
	aM = bA
	aN = fn
aj:
	kk = m.G1
	if kk == 0 {
		goto ak
	}
	aO = fo
al:
	ko = m.G1
	if ko == 0 {
		goto am
	}
	R = P
an:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 5) != 0 {
		goto ao
	}
	bB = aO
ap:
	ks = m.G1
	if ks == 0 {
		goto aq
	}
	ft = bB
	fu = J
	S = aL
	ac = G
	ad = H
ar:
	fv = ft
	fw = aJ
	de = aK
	C = fu
	aP = B
	bC = aM
	aQ = aN
	aR = F
	df = I
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = m.G1
	if kt == 0 {
		goto at
	}
	bD = fv
	dg = fw
au:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(e == 6) != 0 {
		goto av
	}
	aS = de
aw:
	kz = m.G1
	if kz == 0 {
		goto ax
	}
	aT = bD
	bE = dg
	ae = df
ay:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(e == 7) != 0 {
		goto az
	}
	af = bC
aA:
	kG = m.G1
	if kG == 0 {
		goto aB
	}
	fE = aT
	fF = bE
aC:
	aU = fE
	bF = fF
	fG = aS
	fH = aP
	fI = aQ
	fJ = aR
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = m.G1
	if kH == 0 {
		goto aE
	}
	bG = fG
	bH = fH
	bI = fI
	bJ = fJ
aF:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 8) != 0 {
		goto aG
	}
	dh = bG
aH:
	kP = m.G1
	if kP == 0 {
		goto aI
	}
	fT = aU
	fU = bF
aJ:
	dj = fT
	bK = fU
	bL = dh
	bM = bH
	bN = bI
	bO = bJ
aK:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(e == 9) != 0 {
		goto aL
	}
	dk = dj
aM:
	kT = m.G1
	if kT == 0 {
		goto aN
	}
	fV = dk
	dl = bK
	dm = bL
	dn = C
	do = S
	bP = bM
	dp = af
	dq = bN
	fW = R
	dr = bO
	fX = ac
	ds = ad
	dt = ae
aO:
	kU = m.G1
	if kU == 0 {
		goto aP
	}
	bQ = fV
	T = fW
	W = fX
aQ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(e == 10) != 0 {
		goto aR
	}
	X = do
aS:
	kZ = m.G1
	if kZ == 0 {
		goto aT
	}
	fY = dn
	ai = ds
aU:
	fZ = bQ
	f0 = dl
	du = dm
	D = fY
	aZ = bP
	bR = dp
	a0 = dq
	a1 = dr
	dv = dt
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = m.G1
	if k0 == 0 {
		goto aW
	}
	bS = fZ
	dw = f0
aX:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 11) != 0 {
		goto aY
	}
	a2 = du
aZ:
	k6 = m.G1
	if k6 == 0 {
		goto a0
	}
	bT = bS
	bU = dw
	aj = dv
a1:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(e == 12) != 0 {
		goto a2
	}
	ak = bR
a3:
	ld = m.G1
	if ld != 0 {
		goto a4
	}
	bV = base.B2i32(c <= 0)
a5:
	le = m.G1
	if le == 0 {
		goto a6
	}
	f8 = bV
	f9 = bU
a7:
	a3 = f8
	bW = f9
	ga = a2
	gb = aZ
	gc = a0
	gd = a1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = m.G1
	if lf == 0 {
		goto a9
	}
	bX = ga
	bY = gb
	bZ = gc
	b0 = gd
ba:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 13) != 0 {
		goto bb
	}
	dx = bX
bc:
	ln = m.G1
	if ln == 0 {
		goto bd
	}
	gn = a3
	gp = bW
be:
	dz = gn
	b1 = gp
	b2 = dx
	b3 = bY
	b4 = bZ
	b5 = b0
bf:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(e == 14) != 0 {
		goto bg
	}
	dA = dz
bh:
	lr = m.G1
	if lr == 0 {
		goto bi
	}
	gq = dA
	dB = b1
	Y = b2
	dC = D
	dD = X
	dE = b3
	dF = ak
	dG = b4
	dH = T
	dI = b5
	dJ = W
	dK = ai
	dL = aj
bj:
	ls = m.G1
	if ls == 0 {
		goto bk
	}
	dO = c
	b7 = gq
bl:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(e == 15) != 0 {
		goto bm
	}
bn:
	ly = m.G1
	if ly == 0 {
		goto bo
	}
	ay = dO
	gu = b7
	b8 = dB
	b9 = Y
	a9 = dC
	ca = dD
	cb = dE
	cc = dF
	cd = dG
	N = dH
	ce = dI
	cf = dJ
	cg = dK
	ch = dL
bp:
	lz = m.G1
	if lz != 0 {
		goto bq
	}
	ba = base.B2i32(255 < uint32(N))
br:
	lA = m.G1
	if lA == 0 {
		goto bs
	}
	ci = ba
	cj = b8
bt:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(e == 16) != 0 {
		goto bu
	}
	gH = ca
bv:
	gI = ci
	gJ = cj
	Z = gH
bw:
	mp = m.G1
	if mp == 0 {
		goto bx
	}
	gL = a9
	cr = ce
	be = cf
	cs = cg
	ct = d
by:
	gM = gI
	dZ = gJ
	gN = b9
	O = gL
	d0 = cb
	d1 = cc
	d2 = cd
	gO = ch
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = m.G1
	if mq == 0 {
		goto bA
	}
	cu = gM
	cv = dZ
	cw = gN
	cx = d0
	cy = d1
	cz = d2
	cA = gO
bB:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(e == 17) != 0 {
		goto bC
	}
bD:
	nd = m.G1
	if nd == 0 {
		goto bE
	}
	hm = cu
	hn = cv
	ho = cw
	hp = O
	eo = Z
	hq = cx
	hr = cy
	hs = cz
	ht = cr
	hu = be
	hv = cs
	hw = cA
	hx = ct
bF:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(e == 18) != 0 {
		goto bG
	}
bH:
	nJ = m.G1
	if nJ == 0 {
		goto bI
	}
	cE = eo
g:
	nK = m.G1
	if nK != 0 {
		goto bJ
	}
	hE = 2
bK:
	hF = hE
bL:
	nL = m.G1
	if nL == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 72
	hK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	hM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(w)+36))
	hU = *(*int32)(unsafe.Add(a, uint32(w)+40))
	hV = *(*int32)(unsafe.Add(a, uint32(w)+44))
	hW = *(*int32)(unsafe.Add(a, uint32(w)+48))
	hX = *(*int32)(unsafe.Add(a, uint32(w)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(w)+56))
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+68))
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = hL
	ar = h2
	A = hM
	es = hN
	et = hO
	cF = hP
	eu = hQ
	cG = hR
	ev = hS
	cH = hT
	cI = hU
	ew = hV
	P = hW
	F = hX
	G = hY
	H = hZ
	I = h0
	d = h1
	goto y
a:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = v
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = u
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 72
	m.StepsLeft = b
	return 0
z:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	e = h9
	goto A
B:
	ib = m.G0
	cJ = ib - 16
	m.G0 = cJ
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	ey = 0
	ez = base.B2i32(ex&8192 == ey)
	if ez == ey {
		goto bN
	}
	ic = *(*int32)(unsafe.Add(a, uint32(A+12)))
	eA = ic
bO:
	bk = base.B2i32(c <= 0)
	cK = ez
	J = cJ
	B = eA
	E = cJ
	goto C
bN:
	eA = int32(uint32(ex)>>15) & 127
	goto bO
D:
	if bk != 0 {
		fo = bk
		aJ = cK
		aK = cF
		aL = cG
		aM = cH
		aN = cI
		goto aj
	}
	eB = ar
	eC = c
	goto E
G:
	eF = *(*int32)(unsafe.Add(a, uint32(K)))
	bm = base.B2i32(eF == 0)
	z = eF
	goto H
I:
	if bm != 0 {
		cL = bm
		cM = bl
		goto j
	}
	eG = z & 3
	if eG != 0 {
		cL = eG
		cM = bl
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	eI = base.B2i32(eH&31 == 7)
	if eH&31 == 7 {
		aa = z
		eW = eI
		goto M
	}
	cL = z
	cM = eI
j:
	cN = cL
	cO = cM
	goto J
K:
	cP = 0
	ii = m.G1
	if ii == 2 {
		goto bP
	}
	bn = z
	bo = 7
	cQ = 16781400
	bp = 3361
	cR = cP
	eK = cP
bQ:
	it = m.G1
	if it != 0 {
		goto bR
	}
	aD = 2
bS:
	iu = m.G1
	if iu == 2 {
		goto bT
	}
	cS = cP
bU:
	iB = m.G1
	eL = 0
	if base.B2i32(iB == eL)|base.B2i32(cS == eL) != 0 {
		goto bV
	}
	L = cR
bW:
	iE = m.G1
	if iE == 0 {
		goto bX
	}
	cW = bo
	eO = aD
bY:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(cS == 1) != 0 {
		goto bZ
	}
b0:
	iK = m.G1
	if iK == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iU = m.G1
	if iU == 1 {
		f = c
		g = K
		h = cN
		i = z
		j = J
		k = cO
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 0
		goto a
	}
	eV = eU
	goto L
l:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = eT
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bn
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = eR
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 24
	eU = 0
	goto k
bP:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 24
	im = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(as)))
	io = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(as)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(as)+16))
	is = *(*int32)(unsafe.Add(a, uint32(as)+20))
	bn = in
	bo = io
	cQ = ip
	bp = iq
	cR = ir
	eK = is
	goto bQ
bR:
	aD = eK
	goto bS
bT:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	cS = iA
	goto bU
bV:
	cT = 0
	m.StepsLeft = b - 1
	iC = Fn8756(m, bn, bp, cT, cT)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		eQ = bo
		eR = aD
		eS = cR
		eT = cT
		goto l
	}
	L = iC
	goto bW
bX:
	switch L - 2 {
	case 0, 8:
		eN = aD
		goto b2
	default:
	}
	if L == 0 {
		goto m
	}
	if L&3 != 0 {
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(L)))
	cU = aD
	cV = iF & 31
n:
	if cV != bo {
		goto b3
	}
	eN = L
b2:
	eU = eN
	goto k
b3:
	m.StepsLeft = b - 1
	iH = Fn7941(m, bp)
	a = m.M
	b = m.StepsLeft
	cW = iH
	eO = cU
	goto bY
m:
	eM = 1
	aE = base.I32_rotl(L, int32(31))
	if base.B2i32(uint32(aE) <= 5)&(int32(base.Ui32(int32(43))>>(uint(aE)%32))&eM) == 0 {
		cU = aE
		cV = L&eM | 20
		goto n
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[37])))
	cU = aE
	cV = iG
	goto n
bZ:
	m.StepsLeft = b - 1
	Fn4034(m, bn, cQ, cW, L)
	a = m.M
	b = m.StepsLeft
	eP = 1
	iJ = m.G1
	if iJ == eP {
		eQ = cW
		eR = eO
		eS = L
		eT = eP
		goto l
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bq = eW
	goto O
P:
	if bq != 0 {
		aI = aa
		by = z
		bz = bq
		bA = U
		goto i
	}
	V = base.B2i32(aa == 2)
	goto Q
R:
	eX = iX
	goto S
T:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 1) != 0 {
		goto b4
	}
	cX = aa
b5:
	i1 = m.G1
	if i1 == 0 {
		aI = cX
		by = z
		bz = V
		bA = U
		goto i
	}
	eZ = cX
	goto U
b4:
	m.StepsLeft = b - 1
	iZ = Fn3082(m, aa, 0, B)
	a = m.M
	b = m.StepsLeft
	eY = 1
	i0 = m.G1
	if i0 == eY {
		f = c
		g = K
		h = aa
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = eY
		goto a
	}
	cX = iZ
	goto b5
V:
	i3 = *(*int32)(unsafe.Add(a, _consts[38]))
	br = i3
	goto W
X:
	m.StepsLeft = b - 1
	i5 = Fn3057(m, br, B)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		f = c
		g = K
		h = br
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 2
		goto a
	}
	au = i5
	goto Y
Z:
	e0 = 2
	e1 = 0
	i8 = m.G1
	if i8 == e0 {
		goto b6
	}
	cY = au
	cZ = e0
	c0 = B
	c1 = e1
b7:
	jh = m.G1
	ji = m.G1
	if ji == 2 {
		goto b8
	}
	e2 = e1
b9:
	if base.B2i32(jh == 0)|base.B2i32(e2 == 0) != 0 {
		goto ca
	}
	aF = c1
cb:
	jr = m.G1
	if jr == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jB = m.G1
	if jB == 1 {
		f = c
		g = K
		h = au
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 3
		goto a
	}
	av = e4
	goto aa
b6:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 16
	jc = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(bs)))
	je = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	cY = jd
	cZ = je
	c0 = jf
	c1 = jg
	goto b7
cd:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = e3
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cY
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = c1
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 16
	e4 = 0
	goto o
b8:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	e2 = jo
	goto b9
ca:
	e3 = 0
	m.StepsLeft = b - 1
	jp = Fn4457(m, e3, 20506, 16)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto cd
	}
	aF = jp
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = c0
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = cY
	e4 = aF
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = av
	goto ac
ad:
	c2 = 0
	jE = m.G1
	if jE == 2 {
		goto ce
	}
	e5 = c2
	c3 = z
	c4 = c2
	aG = 1743
	bu = 3169
	c5 = av
cf:
	jP = m.G1
	if jP == 2 {
		goto cg
	}
	c6 = c2
ch:
	jW = m.G1
	if jW == 0 {
		goto ci
	}
	aH = e5
	bw = c3
	c7 = c4
cj:
	jY = m.G1
	if bw != 0 {
		goto ck
	}
	e6 = 1
cl:
	c8 = 0
	jZ = m.G1
	if base.B2i32(jZ == c8)|base.B2i32(c6 == c8) != 0 {
		goto cm
	}
	e7 = c8
cn:
	if e7 != 0 {
		goto co
	}
	c9 = c7
cp:
	j2 = m.G1
	if j2 == 0 {
		goto cq
	}
	da = bw
	db = bu
cr:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(c6 == 1) != 0 {
		goto cs
	}
	fb = aG
ct:
	j6 = m.G1
	if j6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kg = m.G1
	if kg == 1 {
		f = c
		g = K
		h = au
		i = z
		j = J
		k = V
		l = B
		n = av
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 4
		goto a
	}
	bx = fg
	goto ae
ce:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 24
	jI = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	jK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	e5 = jO
	c3 = jJ
	c4 = jL
	aG = jM
	bu = jK
	c5 = jN
	goto cf
q:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ff
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fc
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = aH
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 24
	fg = 0
	goto p
cg:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	c6 = jV
	goto ch
ci:
	jX = m.G0
	ab = jX - 32
	m.G0 = ab
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c3
	aH = ab
	bw = base.B2i32(aG == bv)
	c7 = bv
	goto cj
ck:
	e6 = jY
	goto cl
cm:
	e7 = e6
	goto cn
co:
	e8 = 0
	m.StepsLeft = b - 1
	j0 = Fn6407(m, aG, c5, e8, -1)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		fc = bw
		fd = c7
		fe = bu
		ff = e8
		goto q
	}
	c9 = j0
	goto cp
cq:
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = e9
	da = aH + 8
	db = e9
	goto cr
cs:
	m.StepsLeft = b - 1
	j4 = Fn8778(m, 4738, da, c9, db)
	a = m.M
	b = m.StepsLeft
	fa = 1
	j5 = m.G1
	if j5 == fa {
		fc = da
		fd = c9
		fe = db
		ff = fa
		goto q
	}
	fb = j4
	goto ct
cu:
	m.G0 = aH + 32
	fg = fb
	goto p
af:
	fh = base.B2i32(bx == 10)
	if bx == 10 {
		gq = K
		dB = au
		Y = z
		dC = J
		dD = fh
		dE = B
		dF = av
		dG = Q
		dH = P
		dI = F
		dJ = G
		dK = H
		dL = I
		goto bj
	}
	fi = E + 12
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fi
	ki = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = ki
	fk = fh
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	fl = K + 4
	dc = Q - 1
	if dc != 0 {
		K = fl
		eD = aI
		eE = by
		bl = bz
		U = bA
		Q = dc
		goto F
	}
	fm = fl
	fn = dc
	goto ai
ak:
	kl = m.G0
	fp = 16
	dd = kl - fp
	m.G0 = dd
	fq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = fq
	km = *(*int32)(unsafe.Add(a, uint32(fq+8)))
	m.StepsLeft = b - 1
	kn = Fn8582(m, km)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + fp
	aO = base.B2i32(base.B2i32(kn != 0) == 0)
	goto al
am:
	if aO != 0 {
		fV = aO
		dl = aJ
		dm = aK
		dn = J
		do = aL
		bP = B
		dp = aM
		dq = aN
		fW = P
		dr = F
		fX = G
		ds = H
		dt = I
		goto aO
	}
	R = c + 1
	goto an
ao:
	m.StepsLeft = b - 1
	kq = Fn6422(m)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		f = c
		g = aO
		h = aJ
		i = aK
		j = J
		k = aL
		l = B
		n = aM
		o = aN
		p = R
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 5
		goto a
	}
	bB = kq
	goto ap
aq:
	fr = base.B2i32(1 < bB)
	if 1 < bB {
		ay = c
		gu = fr
		b8 = aJ
		b9 = aK
		a9 = J
		ca = aL
		cb = B
		cc = aM
		cd = aN
		N = R
		ce = F
		cf = G
		cg = H
		ch = I
		goto bp
	}
	fs = 0
	ft = fr
	fu = fs
	S = A + 12
	ac = base.B2i32(c <= fs)
	ad = A + 20
	goto ar
at:
	fx = *(*int32)(unsafe.Add(a, uint32(A)))
	fy = 0
	fz = base.B2i32(fx&8192 == fy)
	if fz == fy {
		goto cv
	}
	ku = *(*int32)(unsafe.Add(a, uint32(S)))
	fA = ku
cw:
	if fA <= C {
		cE = S
		goto g
	}
	kv = *(*int32)(unsafe.Add(a, _consts[38]))
	bD = kv
	dg = fz
	goto au
cv:
	fA = int32(uint32(fx)>>15) & 127
	goto cw
av:
	m.StepsLeft = b - 1
	kx = Fn3057(m, bD, R)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		f = c
		g = bD
		h = dg
		i = de
		j = C
		k = S
		l = aP
		n = bC
		o = aQ
		p = R
		q = aR
		r = ac
		s = ad
		t = df
		u = d
		v = 6
		goto a
	}
	aS = kx
	goto aw
ax:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	fB = kA & 32
	if fB != 0 {
		goto cx
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ad)))
	fC = kB
cy:
	fD = C << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fC+fD)))
	aT = kC
	bE = fB
	ae = fD
	goto ay
cx:
	fC = S
	goto cy
az:
	m.StepsLeft = b - 1
	kE = Fn3071(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = c
		g = aT
		h = bE
		i = aS
		j = C
		k = S
		l = aP
		n = bC
		o = aQ
		p = R
		q = aR
		r = ac
		s = ad
		t = ae
		u = d
		v = 7
		goto a
	}
	af = kE
	goto aA
aB:
	if ac != 0 {
		dj = aT
		bK = bE
		bL = aS
		bM = aP
		bN = aQ
		bO = aR
		goto aK
	}
	fE = ar
	fF = c
	goto aC
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	fK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fK&8192 == 0 {
		goto cz
	}
	fN = 2
	ah = int32(uint32(fK)>>15) & 127
	kK = base.B2i32(ah == 0)
	if ah == 0 {
		aW = fN
		aX = ah
		aY = kK
		goto c
	}
	fO = base.B2i32(ah <= C)
	if ah <= C {
		aW = fN
		aX = ah
		aY = fO
		goto c
	}
	fP = ah
	fQ = fO
	fR = aV + 12
cA:
	kL = *(*int32)(unsafe.Add(a, uint32(fR+ae)))
	aW = kL
	aX = fP
	aY = fQ
c:
	bG = aW
	bH = aX
	bI = aV
	bJ = aY
	goto aF
cz:
	fL = 2
	ag = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	kI = base.B2i32(ag == 0)
	if ag == 0 {
		aW = fL
		aX = ag
		aY = kI
		goto c
	}
	fM = base.B2i32(ag <= C)
	if ag <= C {
		aW = fL
		aX = ag
		aY = fM
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	fP = ag
	fQ = fM
	fR = kJ
	goto cA
aG:
	m.StepsLeft = b - 1
	kN = Fn3071(m, af, bG)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		f = c
		g = aU
		h = bF
		i = bG
		j = C
		k = S
		l = bH
		n = af
		o = bI
		p = R
		q = bJ
		r = ac
		s = ad
		t = ae
		u = d
		v = 8
		goto a
	}
	dh = kN
	goto aH
aI:
	fS = aU + 4
	di = bF - 1
	if di != 0 {
		aU = fS
		bF = di
		fG = dh
		fH = bH
		fI = bI
		fJ = bJ
		goto aD
	}
	fT = fS
	fU = di
	goto aJ
aL:
	m.StepsLeft = b - 1
	kR = Fn8771(m, af)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		f = c
		g = dj
		h = bK
		i = bL
		j = C
		k = S
		l = bM
		n = af
		o = bN
		p = R
		q = bO
		r = ac
		s = ad
		t = ae
		u = d
		v = 9
		goto a
	}
	dk = kR
	goto aM
aN:
	fv = dk
	fw = bK
	de = bL
	C = C + 1
	aP = bM
	bC = af
	aQ = bN
	aR = bO
	df = ae
	goto as
aP:
	kV = *(*int32)(unsafe.Add(a, _consts[38]))
	bQ = kV
	T = A + 12
	W = c + 1
	goto aQ
aR:
	m.StepsLeft = b - 1
	kX = Fn3057(m, bQ, bP)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		f = c
		g = bQ
		h = dl
		i = dm
		j = dn
		k = do
		l = bP
		n = dp
		o = dq
		p = T
		q = dr
		r = W
		s = ds
		t = dt
		u = d
		v = 10
		goto a
	}
	X = kX
	goto aS
aT:
	fY = 0
	ai = A + 20
	goto aU
aW:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	f2 = 0
	f3 = base.B2i32(f1&8192 == f2)
	if f3 == f2 {
		goto cB
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(T)))
	f4 = k1
cC:
	if f4 <= D {
		hF = X
		goto bL
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[38]))
	bS = k2
	dw = f3
	goto aX
cB:
	f4 = int32(uint32(f1)>>15) & 127
	goto cC
aY:
	m.StepsLeft = b - 1
	k4 = Fn3057(m, bS, W)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		f = c
		g = bS
		h = dw
		i = du
		j = D
		k = X
		l = aZ
		n = bR
		o = a0
		p = T
		q = a1
		r = W
		s = ai
		t = dv
		u = d
		v = 11
		goto a
	}
	a2 = k4
	goto aZ
a0:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	f5 = k7 & 32
	if f5 != 0 {
		goto cD
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f6 = k8
cE:
	f7 = D << 2
	k9 = *(*int32)(unsafe.Add(a, uint32(f6+f7)))
	bT = k9
	bU = f5
	aj = f7
	goto a1
cD:
	f6 = T
	goto cE
a2:
	m.StepsLeft = b - 1
	lb = Fn3071(m, a2, bT)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		f = c
		g = bT
		h = bU
		i = a2
		j = D
		k = X
		l = aZ
		n = bR
		o = a0
		p = T
		q = a1
		r = W
		s = ai
		t = aj
		u = d
		v = 12
		goto a
	}
	ak = lb
	goto a3
a4:
	bV = bT
	goto a5
a6:
	if bV != 0 {
		dz = bV
		b1 = bU
		b2 = a2
		b3 = aZ
		b4 = a0
		b5 = a1
		goto bf
	}
	f8 = ar
	f9 = c
	goto a7
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ge = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ge&8192 == 0 {
		goto cF
	}
	gh = 2
	am = int32(uint32(ge)>>15) & 127
	li = base.B2i32(am == 0)
	if am == 0 {
		a5 = gh
		a6 = am
		a7 = li
		goto d
	}
	gi = base.B2i32(am <= D)
	if am <= D {
		a5 = gh
		a6 = am
		a7 = gi
		goto d
	}
	gj = am
	gk = gi
	gl = a4 + 12
cG:
	lj = *(*int32)(unsafe.Add(a, uint32(gl+aj)))
	a5 = lj
	a6 = gj
	a7 = gk
d:
	bX = a5
	bY = a6
	bZ = a4
	b0 = a7
	goto ba
cF:
	gf = 2
	al = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	lg = base.B2i32(al == 0)
	if al == 0 {
		a5 = gf
		a6 = al
		a7 = lg
		goto d
	}
	gg = base.B2i32(al <= D)
	if al <= D {
		a5 = gf
		a6 = al
		a7 = gg
		goto d
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	gj = al
	gk = gg
	gl = lh
	goto cG
bb:
	m.StepsLeft = b - 1
	ll = Fn3071(m, ak, bX)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		f = c
		g = a3
		h = bW
		i = bX
		j = D
		k = X
		l = bY
		n = ak
		o = bZ
		p = T
		q = b0
		r = W
		s = ai
		t = aj
		u = d
		v = 13
		goto a
	}
	dx = ll
	goto bc
bd:
	gm = a3 + 4
	dy = bW - 1
	if dy != 0 {
		a3 = gm
		bW = dy
		ga = dx
		gb = bY
		gc = bZ
		gd = b0
		goto a8
	}
	gn = gm
	gp = dy
	goto be
bg:
	m.StepsLeft = b - 1
	lp = Fn3071(m, X, ak)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f = c
		g = dz
		h = b1
		i = b2
		j = D
		k = X
		l = b3
		n = ak
		o = b4
		p = T
		q = b5
		r = W
		s = ai
		t = aj
		u = d
		v = 14
		goto a
	}
	dA = lp
	goto bh
bi:
	fZ = dA
	f0 = b1
	du = b2
	D = D + 1
	aZ = b3
	bR = ak
	a0 = b4
	a1 = b5
	dv = aj
	goto aV
bk:
	lt = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y == 0 {
		goto r
	}
	if Y&3 != 0 {
		goto r
	}
	a8 = Y + 4
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if b6 == 0 {
		goto cH
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if lu&8220 != 0 {
		goto cI
	}
	gt = b6
cJ:
	dN = gt
cK:
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	dO = dN
	b7 = lt
	goto bl
r:
	switch Y {
	case 0:
		a8 = 18723844
		goto e
	default:
	case 2:
		goto cL
	case 6:
		goto cM
	}
	if Y&1 != 0 {
		goto cN
	}
	gr = 18725340
cO:
	a8 = gr
	goto e
cM:
	a8 = 18723840
	goto e
cL:
	a8 = 18723836
	goto e
cN:
	gr = 18723772
	goto cO
cH:
	dN = 0
	goto cK
cI:
	gs = b6
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(gs+20)))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if lv&8220 != 0 {
		gs = dM
		goto cP
	}
	gt = dM
	goto cJ
bm:
	m.StepsLeft = b - 1
	Fn3987(m, b7, 16964877, E)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		f = dO
		g = b7
		h = dB
		i = Y
		j = dC
		k = dD
		l = dE
		n = dF
		o = dG
		p = dH
		q = dI
		r = dJ
		s = dK
		t = dL
		u = d
		v = 15
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	ba = gu
	goto br
bs:
	if ba == 0 {
		goto cQ
	}
	if 1073741824 <= uint32(N) {
		hm = ba
		hn = b8
		ho = b9
		hp = a9
		eo = ca
		hq = cb
		hr = cc
		hs = cd
		ht = ce
		hu = cf
		hv = cg
		hw = ch
		hx = d
		goto bF
	}
	ci = E + 12
	cj = N << 2
	goto bt
cQ:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	gv = a9 - (N<<2+15)&-16
	m.G0 = gv
	gI = ba
	gJ = b8
	Z = gv
	goto bw
bu:
	bb = 0
	lC = m.G1
	if lC == 2 {
		goto cR
	}
	dP = ci
	bc = cj
	dQ = 1
	gw = bb
	gx = bb
	ck = bb
	cl = bb
cS:
	lO = m.G1
	if lO == 2 {
		goto cT
	}
	cm = bb
cU:
	lV = m.G1
	if lV == 0 {
		goto cV
	}
	cn = gw
	co = gx
cW:
	lX = m.G1
	if lX == 0 {
		goto cX
	}
	cp = dP
cY:
	lZ = m.G1
	gz = 0
	if base.B2i32(lZ == gz)|base.B2i32(cm == gz) != 0 {
		goto cZ
	}
c0:
	l4 = m.G1
	if l4 == 0 {
		goto c1
	}
	bd = cp
c2:
	l5 = m.G1
	if l5 == 0 {
		goto c3
	}
	cq = cn
c4:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(cm == 1) != 0 {
		goto c5
	}
	az = cq
c6:
	l9 = m.G1
	if l9 == 0 {
		goto c7
	}
	dR = ck
	dS = cl
c8:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(cm == 2) != 0 {
		goto c9
	}
	dT = bd
da:
	me = m.G1
	if me == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mo = m.G1
	if mo == 1 {
		f = ay
		g = ci
		h = cj
		i = b9
		j = a9
		k = ca
		l = cb
		n = cc
		o = cd
		p = N
		q = ce
		r = cf
		s = cg
		t = ch
		u = d
		v = 16
		goto a
	}
	gH = gG
	goto bv
cR:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 28
	lG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(an)))
	lI = *(*int32)(unsafe.Add(a, uint32(an)+8))
	lJ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lK = *(*int32)(unsafe.Add(a, uint32(an)+16))
	lL = *(*int32)(unsafe.Add(a, uint32(an)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(an)+24))
	lN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dP = lH
	bc = lN
	dQ = lI
	gw = lJ
	gx = lK
	ck = lL
	cl = lM
	goto cS
h:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = dY
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = dX
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 28
	gG = 0
	goto s
cT:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	cm = lU
	goto cU
cV:
	lW = m.G0
	gy = lW - 16
	m.G0 = gy
	cn = base.B2i32(0 <= bc)
	co = gy
	goto cW
cX:
	if cn != 0 {
		bd = dP
		goto c2
	}
	lY = *(*int32)(unsafe.Add(a, _consts[18]))
	cp = lY
	goto cY
cZ:
	gA = 0
	m.StepsLeft = b - 1
	Fn3987(m, cp, 16965377, gA)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		dU = cp
		dV = cn
		dW = ck
		dX = cl
		dY = gA
		goto h
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	gB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = gB
	cq = gB
	goto c4
c5:
	gC = 0
	m.StepsLeft = b - 1
	l7 = Fn4453(m, cq, gC, 32794, 1610612736, gC, 16)
	a = m.M
	b = m.StepsLeft
	gD = 1
	l8 = m.G1
	if l8 == gD {
		dU = bd
		dV = cq
		dW = ck
		dX = cl
		dY = gD
		goto h
	}
	az = l7
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn4463(m)
	a = m.M
	b = m.StepsLeft
	gE = az + 12
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(ma)
	gF = az + 4
	*(*int64)(unsafe.Add(a, uint32(gF))) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = az
	dR = gE
	dS = gF
	goto c8
c9:
	m.StepsLeft = b - 1
	mc = Fn4586(m, bc)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		dU = bd
		dV = az
		dW = dR
		dX = dS
		dY = 2
		goto h
	}
	dT = mc
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(az+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(dQ)
	m.G0 = co + 16
	gG = dT
	goto s
bx:
	gK = 0
	gL = gK
	cr = Z + 4
	be = A + 12
	cs = base.B2i32(ay <= gK)
	ct = A + 20
	goto by
bA:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d3&8192 == 0 {
		goto dc
	}
	if O < int32(uint32(d3)>>15)&127 {
		d5 = be
		goto t
	}
dd:
	mt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if mt == 0 {
		cE = Z
		goto g
	}
	d4 = E + 12
	mu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if mu == 0 {
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d4)))
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(d4))) = gQ
	if gP == gQ {
		goto u
	}
	gR = gP + 4
	mv = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(gR))) = 0
	m.StepsLeft = b - 1
	Fn4609(m, mv)
	a = m.M
	b = m.StepsLeft
u:
	cE = Z
	goto g
t:
	d6 = O << 2
	mw = *(*int32)(unsafe.Add(a, uint32(d6+d5)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = mw
	if cs == 0 {
		goto de
	}
	g0 = d5
	g1 = dZ
	g2 = d3
	g3 = d0
	g4 = d1
	g5 = d2
df:
	cu = g0
	cv = g1
	cw = g2
	cx = g3
	cy = g4
	cz = g5
	cA = d6
	goto bB
dc:
	mr = *(*int32)(unsafe.Add(a, uint32(be)))
	if mr <= O {
		goto dd
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ct)))
	d5 = ms
	goto t
de:
	d7 = ar
	d8 = cr
	gS = ay
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d7)))
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gT&8192 == 0 {
		goto dh
	}
	gU = 2
	bg = int32(uint32(gT)>>15) & 127
	if bg == 0 {
		ap = gU
		aB = bg
		goto b
	}
	if uint32(bg) <= uint32(O) {
		ap = gU
		aB = bg
		goto b
	}
	gV = bg
	gW = bf + 12
di:
	my = *(*int32)(unsafe.Add(a, uint32(gW+d6)))
	ap = my
	aB = gV
b:
	*(*int32)(unsafe.Add(a, uint32(d8))) = ap
	gX = 4
	gY = d7 + gX
	gZ = d8 + gX
	ea = gS - 1
	if ea != 0 {
		d7 = gY
		d8 = gZ
		gS = ea
		goto dg
	}
	g0 = gY
	g1 = ap
	g2 = gZ
	g3 = bf
	g4 = aB
	g5 = ea
	goto df
dh:
	d9 = 2
	aA = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	if aA == 0 {
		ap = d9
		aB = aA
		goto b
	}
	if O < 0 {
		ap = d9
		aB = aA
		goto b
	}
	if aA <= O {
		ap = d9
		aB = aA
		goto b
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bf+20)))
	gV = aA
	gW = mx
	goto di
bC:
	aq = 0
	mA = m.G1
	if mA == 2 {
		goto dj
	}
	eb = N
	ec = Z
	g6 = aq
	g7 = aq
	g8 = aq
dk:
	mK = m.G1
	if mK == 2 {
		goto dl
	}
	ed = aq
dm:
	mR = m.G1
	if mR == 0 {
		goto dn
	}
	hd = aq
	aC = g6
	eg = g7
	eh = aq
	ei = g8
	he = aq
do:
	mU = m.G1
	if mU == 0 {
		goto dp
	}
	em = aC
dq:
	mW = m.G1
	hh = 0
	if base.B2i32(mW == hh)|base.B2i32(ed == hh) != 0 {
		goto dr
	}
ds:
	mY = m.G1
	if mY == 0 {
		goto dt
	}
	en = em
du:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(ed == 1) != 0 {
		goto dv
	}
dw:
	m2 = m.G1
	if m2 == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nc = m.G1
	if nc == 1 {
		f = ay
		g = cu
		h = cv
		i = cw
		j = O
		k = Z
		l = cx
		n = cy
		o = cz
		p = N
		q = cr
		r = be
		s = cs
		t = cA
		u = ct
		v = 17
		goto a
	}
	goto bD
dj:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 20
	mE = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)))
	mG = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	eb = mF
	ec = mG
	g6 = mH
	g7 = mJ
	g8 = mI
	goto dk
w:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = hl
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = eb
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = eg
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 20
	goto v
dl:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	ed = mQ
	goto dm
dn:
	mS = m.G0
	g9 = 16
	ee = mS - g9
	m.G0 = ee
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = ef
	mT = *(*int32)(unsafe.Add(a, uint32(ef+8)))
	ha = *(*int32)(unsafe.Add(a, uint32(mT+g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = hb & 2147418113
	hd = base.B2i32(hc == 858980353)
	aC = ha
	eg = ef
	eh = hc
	ei = ee
	he = hb
	goto do
dp:
	if hd != 0 {
		bi = aC
		goto f
	}
	if eh == 1145307137 {
		bi = aC
		goto f
	}
	if he&2 == 0 {
		goto dy
	}
	cB = aC
	ek = eh
dz:
	if ek == 858980353 {
		bi = cB
		goto f
	}
	if ek == 1145307137 {
		bi = cB
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(cB-4)))
	if el != 0 {
		en = el
		goto du
	}
	bi = el
f:
	em = bi
	goto dq
dy:
	hf = aC
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = *(*int32)(unsafe.Add(a, uint32(hf-4)))
	ej = mV & -4
	hg = *(*int32)(unsafe.Add(a, uint32(ej)))
	if hg&2 == 0 {
		hf = ej
		goto dA
	}
	cB = ej
	ek = hg & 2147418113
	goto dz
dr:
	hi = 0
	m.StepsLeft = b - 1
	Fn8608(m, 16845296, 2, hi)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		hk = em
		hl = hi
		goto w
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	cC = 0
	m.StepsLeft = b - 1
	m0 = Fn8770(m, eg, en, eb, ec, cC, cC, cC, cC)
	a = m.M
	b = m.StepsLeft
	hj = 1
	m1 = m.G1
	if m1 == hj {
		hk = en
		hl = hj
		goto w
	}
	goto dw
dx:
	m.G0 = ei + 16
	goto v
bE:
	gM = cu
	dZ = cv
	gN = cw
	O = O + 1
	d0 = cx
	d1 = cy
	d2 = cz
	gO = cA
	goto bz
bG:
	hy = 0
	nf = m.G1
	if nf == 2 {
		goto dB
	}
	ep = N
	hA = hy
dC:
	nm = m.G1
	if nm == 2 {
		goto dD
	}
	hB = hy
dE:
	nt = m.G1
	if nt == 0 {
		goto dF
	}
	eq = ep
	er = hA
dG:
	nw = m.G1
	hC = 0
	if base.B2i32(nw == hC)|base.B2i32(hB == hC) != 0 {
		goto dH
	}
dI:
	ny = m.G1
	if ny == 0 {
		goto dJ
	}
dK:
	nI = m.G1
	if nI == 1 {
		f = ay
		g = hm
		h = hn
		i = ho
		j = hp
		k = eo
		l = hq
		n = hr
		o = hs
		p = N
		q = ht
		r = hu
		s = hv
		t = hw
		u = hx
		v = 18
		goto a
	}
	goto bH
dB:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 8
	nj = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(hz)))
	nl = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	ep = nk
	hA = nl
	goto dC
dL:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = 0
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = eq
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = er
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 8
	goto dK
dD:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	hB = ns
	goto dE
dF:
	nu = m.G0
	cD = nu - 16
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD))) = ep
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = 4
	nv = *(*int32)(unsafe.Add(a, _consts[18]))
	eq = nv
	er = cD
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn3987(m, eq, 16958565, er)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		goto dL
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	hE = cE
	goto bK
bM:
	m.G0 = E + 16
	m.StepsLeft = b
	return hF
}
func Fn3285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, fg, fh, fi, fj, fk, f, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, aM, a8, c, r, ag, av int32
	var c5, c6, aN, aw, ax, bR, c7, a9, ay, aO, az, aA, aB, fE, fF, fG int32
	var fH, fI, fJ, fK, s, fL, fM, c8, ba, k, fN, bb, bS, bT, bU, c9 int32
	var da, db, fO, fP, bc, bd, aC, bV, bW, fQ, dc, fR, fS, dd, fT, bX int32
	var fU, fV, h, d, be, bY, bf, fW, de, fX, df, fY, fZ, f0, f1, bg int32
	var bh, i, f2, f3, f4, ah, f5, dg, f6, f7, dh, di, f8, bi, bZ, b0 int32
	var x, f9, b1, dj, dk, dl, dm, t, u, v, w, dn, b2, aD, n, ai int32
	var bj, o, ga, gb, b3, b4, gc, do, W, b5, b6, b7, dp, X, dq, dr int32
	var b8, bk, b9, gd, ge, ds, dt, du, ca, bl, aE, dv, cb, cc, dw, dx int32
	var gf, cd, ce, gg, Y, bm, bn, aP, cf, gh, gi, gj, aF, gk, dy, dz int32
	var cg, gl, gm, ch, ci, dA, cj, ck, cl, cm, cn, gn, aj, ak, al, am int32
	var an, ao, Z, ap, aq, ar, as, gp, dB, dC, aQ, aG, aa, aR, aS, co int32
	var aT, aU, aV, aW, gq, dD, cp, gr, bo, cq, cr, gs, dE, y, cs, ct int32
	var gt, dF, aH, cu, dG, dH, cv, cw, cx, gu, gv, dI, dJ, cy, dK, cz int32
	var dL, gw, gx, dM, dN, aX, dO, dP, dQ, cA, dR, dS, dT, bp, cB, gy int32
	var dU, dV, dW, dX, dY, cC, cD, cE, cF, cG, gz, gA, gB, ab, aY, aZ int32
	var e, l, z, at, p, a0, ac, ad, ae, gC, dZ, gD, bq, d0, d1, cH int32
	var d2, cI, aI, br, A, gE, d3, bs, gF, gG, gH, d4, gI, cJ, d5, aJ int32
	var aK, d6, cK, d7, d8, d9, ea, cL, bt, eb, ec, ed, ee, cM, cN, ef int32
	var eg, eh, cO, cP, ei, ej, au, ek, el, em, en, bu, cQ, bv, eo, ep int32
	var eq, er, bw, es, et, eu, ev, ew, ex, cR, bx, a1, by, aL, gJ, gK int32
	var gL, gM, bz, bA, bB, cS, bC, ey, ez, a2, eA, gN, eB, eC, eD, eE int32
	var eF, cT, eG, eH, eI, eJ, eK, eL, bD, bE, bF, bG, a3, a4, gO, cU int32
	var eM, cV, cW, gP, eN, bH, eO, gQ, bI, bJ, bK, a5, a6, bL, gR, gS int32
	var gT, bM, bN, gU, eP, cX, cY, cZ, bO, c0, eQ, eR, c1, gV, gW, gX int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, gY, gZ, g0, g1, g2, g3, g, g4, g5, g6 int32
	var c2, g7, U, q, eS, g8, eT, g9, ha, eU, bP, hb, hc, eV, hd, he int64
	var eW, hf, eX, eY, eZ, hg, e0, hh, e1, e2, hi, e3, hj, hk, e4, bQ int64
	var hl, hm, e5, hn, ho, e6, hp, c3, e7, e8, hq, e9, hr, fa, fb, af int64
	var fc, fd, fe, hs, c4, ht, ff, hu, hv, a7, V int64
	j = 0
	c2 = 0
	fg = m.G1
	if fg == 2 {
		goto p
	}
	aM = l0
	a8 = l1
	c = l2
	r = l3
	ag = l4
	av = l5
	c5 = j
	c6 = j
	aN = j
	aw = j
	ax = j
	bR = j
	c7 = j
	a9 = j
	ay = j
	aO = j
	az = j
	aA = j
	aB = j
	U = c2
q:
	fE = m.G1
	if fE == 2 {
		goto r
	}
	s = j
s:
	fL = m.G1
	if fL == 0 {
		goto t
	}
	ba = c6
	k = c7
u:
	fN = m.G1
	if fN == 0 {
		goto v
	}
	bc = aM
	bd = a8
	aC = c5
	bV = ba
	bW = bR
w:
	fQ = m.G1
	dc = 0
	if base.B2i32(fQ == dc)|base.B2i32(s == dc) != 0 {
		goto x
	}
	dd = bc
y:
	fT = m.G1
	if fT == 0 {
		goto z
	}
	h = dd
	d = bd
	be = aC
	bY = bV
	bf = bW
A:
	fW = m.G1
	if ag != 0 {
		goto B
	}
	de = 1
C:
	if de != 0 {
		goto D
	}
E:
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	bg = ag
	bh = bY
	i = a9
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	ah = be
I:
	f5 = m.G1
	if f5 == 0 {
		goto J
	}
	bi = bg
	bZ = bh
	b0 = aN
	x = aO
K:
	f9 = m.G1
	if f9 == 0 {
		goto L
	}
	dl = bi
	dm = bf
	t = ay
	u = az
	v = aA
	w = aB
M:
	dn = dl
	b2 = ah
	aD = bZ
	n = b0
	ai = aw
	bj = ax
	o = dm
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga == 0 {
		goto O
	}
	Y = dn
	bm = b2
	bn = aD
	aP = ai
	cf = bj
P:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(s == 3) != 0 {
		goto Q
	}
	aF = bm
R:
	gk = m.G1
	if gk == 0 {
		goto S
	}
	cj = aF
	ck = bn
	cl = n
	cm = cf
	cn = o
T:
	gn = m.G1
	if gn == 0 {
		dC = Y
		aQ = cj
		aG = ck
		aa = cl
		aR = aP
		aS = cm
		co = cn
		aT = t
		aU = u
		aV = v
		aW = w
		goto U
	}
	aj = Y
	ak = cj
	al = ck
	am = cl
	an = aP
	ao = cm
	Z = cn
	ap = t
	aq = u
	ar = v
	as = w
b:
	gp = m.G1
	if Z != 0 {
		goto V
	}
	dB = 1
W:
	if dB == 0 {
		ab = r
		aY = aj
		aZ = ak
		e = al
		l = am
		z = an
		at = ao
		p = Z
		a0 = ap
		ac = aq
		ad = ar
		ae = as
		goto d
	}
	dC = aj
	aQ = ak
	aG = al
	aa = am
	aR = an
	aS = ao
	co = Z
	aT = ap
	aU = aq
	aV = ar
	aW = as
U:
	gq = m.G1
	if gq == 0 {
		goto X
	}
	cC = r
	cD = dC
	cE = aQ
	cF = aG
	cG = co
Y:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(s == 4) != 0 {
		goto Z
	}
aa:
	gB = m.G1
	if gB == 0 {
		goto c
	}
	ab = cC
	aY = cD
	aZ = cE
	e = cF
	l = aa
	z = aR
	at = aS
	p = cG
	a0 = aT
	ac = aU
	ad = aV
	ae = aW
d:
	gC = m.G1
	if gC == 0 {
		goto ab
	}
	cI = aY
	aI = aZ
	br = at
	A = a0
ac:
	gE = m.G1
	if gE == 0 {
		goto ad
	}
	bs = cI
ae:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(s == 5) != 0 {
		goto af
	}
ag:
	gH = m.G1
	if gH == 0 {
		bD = bs
		bE = aI
		bF = l
		bG = z
		a3 = br
		a4 = i
		a7 = U
		goto e
	}
	d4 = bs
ah:
	gI = m.G1
	if gI == 0 {
		goto ai
	}
	cR = d4
	bx = aI
	a1 = l
	by = z
	aL = br
	af = U
aj:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(s == 6) != 0 {
		goto ak
	}
al:
	gL = m.G1
	if gL == 0 {
		goto am
	}
	eG = cR
	eH = bx
	eI = a1
	eJ = by
	eK = aL
	eL = i
an:
	bD = eG
	bE = eH
	bF = eI
	bG = eJ
	a3 = eK
	a4 = eL
	a7 = af
e:
	gO = m.G1
	if gO == 0 {
		goto ao
	}
	bI = c
	bJ = ab
	bK = bD
	a5 = bE
	a6 = bF
	bL = bG
ap:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(s == 7) != 0 {
		goto aq
	}
ar:
	gT = m.G1
	if gT == 0 {
		goto as
	}
	c0 = bI
	eQ = a5
	eR = e
	c1 = a6
at:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(s == 8) != 0 {
		goto au
	}
c:
	gX = m.G1
	if gX == 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return
p:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 84
	fk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	fm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g7 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	fx = *(*int32)(unsafe.Add(a, uint32(f)+60))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+68))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+72))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+76))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+80))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = fl
	a8 = fD
	c = fm
	r = fn
	ag = fo
	av = fp
	c5 = fq
	c6 = fr
	aN = fs
	aw = ft
	ax = fu
	bR = fv
	c7 = fw
	a9 = fx
	ay = fy
	aO = fz
	az = fA
	aA = fB
	aB = fC
	U = g7
	goto q
a:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = T
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = S
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 84
	m.StepsLeft = b
	return
r:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	s = fK
	goto s
t:
	fM = m.G0
	c8 = fM - 16
	m.G0 = c8
	ba = base.B2i32(c == 0)
	k = c8
	goto u
v:
	if ba == 0 {
		goto ax
	}
	c9 = ba
	da = bR
ay:
	db = aM + 24
	fO = *(*int32)(unsafe.Add(a, uint32(db)))
	if fO == 0 {
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	bc = fP
	bd = k + 8
	aC = db
	bV = c9
	bW = da
	goto w
ax:
	bb = c<<2 + a8 - 4
	bS = c
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bT != 0 {
		h = aM
		d = a8
		be = bb
		bY = bS
		bf = bT
		goto A
	}
	bU = bS - 1
	if bU != 0 {
		bb = bb - 4
		bS = bU
		goto az
	}
	c9 = bU
	da = bT
	goto ay
x:
	m.StepsLeft = b - 1
	fR = Fn3278(m, bc, ag, bd)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		B = bc
		C = bd
		D = c
		E = r
		F = ag
		G = aC
		H = bV
		I = aN
		J = aw
		K = ax
		L = bW
		N = a9
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		V = U
		T = 0
		goto a
	}
	dd = fR
	goto y
z:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bX != 0 {
		goto aA
	}
aB:
	fV = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bX + fV
	goto c
aA:
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	base.MemoryFill(m, fU, int32(48), bX)
	goto aB
B:
	de = fW
	goto C
D:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(s == 1) != 0 {
		goto aC
	}
aD:
	fZ = m.G1
	if fZ == 0 {
		goto c
	}
	goto E
aC:
	m.StepsLeft = b - 1
	Fn3346(m, h, d, c, av)
	a = m.M
	b = m.StepsLeft
	df = 1
	fY = m.G1
	if fY == df {
		B = h
		C = d
		D = c
		E = r
		F = ag
		G = be
		H = bY
		I = aN
		J = aw
		K = ax
		L = bf
		N = a9
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		V = U
		T = df
		goto a
	}
	goto aD
F:
	f1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bg = k + 12
	bh = f1
	i = ag - 1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn3278(m, bh, i, bg)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		B = h
		C = d
		D = c
		E = r
		F = bg
		G = be
		H = bh
		I = aN
		J = aw
		K = ax
		L = bf
		N = i
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		V = U
		T = 2
		goto a
	}
	ah = f3
	goto I
J:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dg&16384 != 0 {
		goto aE
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	dh = f6
	di = f7
aF:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = base.B2i32(0 < i)
	bZ = di
	b0 = dh
	x = f8
	goto K
aE:
	dh = ah + 12
	di = int32(uint32(dg)>>15) & 511
	goto aF
L:
	if bi != 0 {
		b1 = 4
		dj = c << 2
		dk = dj - b1
		dl = dj
		dm = i
		t = h + b1
		u = d - b1
		v = dk
		w = dk + d
		goto M
	}
	aj = bi
	ak = ah
	al = bZ
	am = b0
	an = aw
	ao = ax
	Z = i
	ap = ay
	aq = az
	ar = aA
	as = aB
	goto b
O:
	if uint32(c) < uint32(aD) {
		cd = ai
		ce = bj
		goto f
	}
	gb = base.B2i32(c != aD)
	if c != aD {
		ab = r
		aY = gb
		aZ = b2
		e = aD
		l = n
		z = ai
		at = bj
		p = o
		a0 = t
		ac = u
		ad = v
		ae = w
		goto d
	}
	b3 = w
	b4 = c
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gc != 0 {
		W = b4
		goto aH
	}
	do = b4 - 1
	if do != 0 {
		b3 = b3 - 4
		b4 = do
		goto aG
	}
	W = 0
aH:
	b5 = c
	b6 = n + v
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 0 {
		X = b5
		goto aJ
	}
	dp = b5 - 1
	if dp != 0 {
		b5 = dp
		b6 = b6 - 4
		goto aI
	}
	X = 0
aJ:
	if uint32(W) < uint32(X) {
		cd = ai
		ce = b7
		goto f
	}
	dq = base.B2i32(uint32(W) <= uint32(X))
	if dq == 0 {
		goto aK
	}
	if W == 0 {
		goto aL
	}
	dr = 2
	b8 = u + W<<(uint(dr)%32)
	bk = X<<(uint(dr)%32) + n - 4
	b9 = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b8)))
	ge = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gd != ge {
		bl = bk
		aE = b9
		goto h
	}
	ds = 4
	dt = b8 - ds
	du = bk - ds
	ca = b9 + 1
	if ca != W {
		b8 = dt
		bk = du
		b9 = ca
		goto aM
	}
	aj = X
	ak = dt
	al = c
	am = n
	an = du
	ao = ca
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
f:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = o - 1
	bm = k + 12
	bn = gg
	aP = cd
	cf = ce
	goto P
aK:
	aj = X
	ak = dq
	al = c
	am = n
	an = ai
	ao = b7
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
h:
	dv = base.B2i32(W != aE)
	if dv == 0 {
		goto aN
	}
	cb = 2
	cc = (aE ^ -1) << (uint(cb) % 32)
	dw = *(*int32)(unsafe.Add(a, uint32(cc+(W<<(uint(cb)%32)+d))))
	dx = *(*int32)(unsafe.Add(a, uint32(cc+(n+X<<(uint(cb)%32)))))
	gf = base.B2i32(uint32(dw) < uint32(dx))
	if uint32(dw) < uint32(dx) {
		cd = bl
		ce = aE
		goto f
	}
	aj = gf
	ak = cc
	al = c
	am = n
	an = bl
	ao = aE
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
aL:
	bl = ai
	aE = 0
	goto h
aN:
	aj = X
	ak = dv
	al = c
	am = n
	an = bl
	ao = aE
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
Q:
	m.StepsLeft = b - 1
	gi = Fn3278(m, bn, Y, bm)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		B = h
		C = d
		D = c
		E = r
		F = Y
		G = bm
		H = bn
		I = n
		J = aP
		K = cf
		L = o
		N = i
		O = t
		P = x
		Q = u
		R = v
		S = w
		V = U
		T = 3
		goto a
	}
	aF = gi
	goto R
S:
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	dz = 0
	cg = base.B2i32(dy&16384 == dz)
	if cg == dz {
		goto aO
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ch = gl
	ci = gm
aP:
	dA = base.B2i32(1 < o)
	if 1 < o {
		dn = Y
		b2 = dA
		aD = ci
		n = ch
		ai = aP
		bj = cg
		o = Y
		goto N
	}
	cj = dA
	ck = ci
	cl = ch
	cm = cg
	cn = Y
	goto T
aO:
	ch = aF + 12
	ci = int32(uint32(dy)>>15) & 511
	goto aP
V:
	dB = gp
	goto W
X:
	dD = base.B2i32(uint32(c) < uint32(aG))
	if dD == 0 {
		goto aQ
	}
	dP = dD
	dQ = co
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(h+24)))
	dR = 0
	dS = base.B2i32(cA == dR)
	if dS == dR {
		goto aS
	}
	dV = dS
	dW = dP
	dX = aQ
	dY = cA
aT:
	cC = dV
	cD = dW
	cE = dX
	cF = dY
	cG = dQ
	goto Y
aQ:
	cp = 0
	gr = base.B2i32(c != aG)
	if c != aG {
		ab = r
		aY = gr
		aZ = aQ
		e = aG
		l = aa
		z = aR
		at = aS
		p = cp
		a0 = aT
		ac = aU
		ad = aV
		ae = aW
		goto d
	}
	bo = 0
	if c == bo {
		y = bo
		goto i
	}
	cq = c<<2 + d - 4
	cr = c
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cq)))
	if gs != 0 {
		y = cr
		goto i
	}
	dE = cr - 1
	if dE != 0 {
		cq = cq - 4
		cr = dE
		goto aU
	}
	y = 0
i:
	if c == 0 {
		aH = bo
		goto j
	}
	cs = c
	ct = c<<2 + aa - 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if gt != 0 {
		goto aW
	}
	dF = cs - 1
	if dF != 0 {
		cs = dF
		ct = ct - 4
		goto aV
	}
	aH = bo
j:
	if uint32(y) < uint32(aH) {
		aX = -1
		goto g
	}
	if uint32(aH) < uint32(y) {
		aX = 1
		goto g
	}
	cu = 0
	if y == cu {
		cy = cu
		goto k
	}
	dG = 2
	dH = 4
	cv = aH<<(uint(dG)%32) + aa - dH
	cw = y<<(uint(dG)%32) + d - dH
	cx = cu
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cw)))
	gv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if gu != gv {
		cy = cx
		goto k
	}
	dI = 4
	dJ = cx + 1
	if y != dJ {
		cv = cv - dI
		cw = cw - dI
		cx = dJ
		goto aX
	}
	aX = 0
g:
	dO = base.B2i32(0 <= aX)
	if 0 <= aX {
		ab = r
		aY = dO
		aZ = aQ
		e = c
		l = aa
		z = aR
		at = aS
		p = cp
		a0 = aT
		ac = aU
		ad = aV
		ae = aW
		goto d
	}
	dP = dO
	dQ = cp
	goto aR
aW:
	aH = cs
	goto j
k:
	if cy != y {
		goto aY
	}
	dN = 0
aZ:
	aX = dN
	goto g
aY:
	dK = -1
	cz = 2
	dL = (cy ^ dK) << (uint(cz) % 32)
	gw = *(*int32)(unsafe.Add(a, uint32(dL+(d+y<<(uint(cz)%32)))))
	gx = *(*int32)(unsafe.Add(a, uint32(aa+aH<<(uint(cz)%32)+dL)))
	if uint32(gw) < uint32(gx) {
		goto a0
	}
	dM = 1
a1:
	dN = dM
	goto aZ
a0:
	dM = dK
	goto a1
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bp = x<<1 - dT
	if bp != 0 {
		goto a2
	}
a3:
	cB = h + 24
	gy = *(*int32)(unsafe.Add(a, uint32(cB)))
	dU = bp + gy
	*(*int32)(unsafe.Add(a, uint32(cB))) = dU
	dV = dU
	dW = dT
	dX = bp
	dY = cB
	goto aT
a2:
	base.MemoryFill(m, cA, int32(48), bp)
	goto a3
Z:
	m.StepsLeft = b - 1
	Fn3346(m, h, d, c, av)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		B = h
		C = d
		D = c
		E = cC
		F = cD
		G = cE
		H = cF
		I = aa
		J = aR
		K = aS
		L = cG
		N = i
		O = aT
		P = x
		Q = aU
		R = aV
		S = aW
		V = U
		T = 4
		goto a
	}
	goto aa
ab:
	if p == i {
		cH = at
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if dZ == 0 {
		cH = at
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bq = (x - gD) << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq
	if bq != 0 {
		goto a4
	}
a5:
	d0 = h + 24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 + bq
	cH = d1
l:
	d2 = *(*int32)(unsafe.Add(a, uint32(l+e<<2-4)))
	cI = d2
	aI = base.I32_clz(d2)
	br = cH
	A = c + 1
	goto ac
a4:
	base.MemoryFill(m, dZ, int32(48), bq)
	goto a5
ad:
	if aI != 0 {
		d4 = cI
		goto ah
	}
	d3 = c<<2 + d
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	bs = d3
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3255(m, d, A, l, e)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		B = h
		C = d
		D = c
		E = ab
		F = bs
		G = aI
		H = e
		I = l
		J = z
		K = br
		L = p
		N = i
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = U
		T = 5
		goto a
	}
	goto ag
ai:
	cJ = A<<2 + d
	q = base.I64_extend_i32_u(aI)
	if e == 0 {
		cO = l
		cP = z
		goto m
	}
	d5 = e & 3
	if uint32(e) < 4 {
		goto a6
	}
	aJ = cJ
	aK = l
	d6 = e & -4
	eS = c2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	eT = g8 << (uint(q) % 64)
	g9 = eT | eS
	*(*uint32)(unsafe.Add(a, uint32(aJ))) = uint32(g9)
	cK = 4
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(aK+cK))))
	eU = ha << (uint(q) % 64)
	bP = 32
	hb = eU | int64(uint64(eT)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+cK))) = uint32(hb)
	d7 = 8
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(aK+d7))))
	eV = hc << (uint(q) % 64)
	hd = eV | int64(uint64(eU)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+d7))) = uint32(hd)
	d8 = 12
	he = int64(*(*uint32)(unsafe.Add(a, uint32(aK+d8))))
	eW = he << (uint(q) % 64)
	hf = eW | int64(uint64(eV)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+d8))) = uint32(hf)
	d9 = 16
	ea = aJ + d9
	cL = aK + d9
	eX = int64(uint64(eW) >> (uint(bP) % 64))
	bt = d6 - cK
	if bt != 0 {
		aJ = ea
		aK = cL
		d6 = bt
		eS = eX
		goto a7
	}
	if d5 == 0 {
		cO = cL
		cP = bt
		goto m
	}
	eb = ea
	ec = cL
	ed = bt
	eY = eX
a8:
	ee = d5
	cM = eb
	cN = ec
	eZ = eY
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	e0 = hg << (uint(q) % 64)
	hh = e0 | eZ
	*(*uint32)(unsafe.Add(a, uint32(cM))) = uint32(hh)
	ef = 4
	eg = cN + ef
	eh = ee - 1
	if eh != 0 {
		ee = eh
		cM = cM + ef
		cN = eg
		eZ = int64(uint64(e0) >> 32)
		goto a9
	}
	cO = eg
	cP = ed
m:
	ei = 3
	ej = c & ei
	e1 = 0
	if uint32(ei) <= uint32(c-1) {
		goto ba
	}
	eo = d
	ep = cO
	eq = cP
	e7 = e1
bb:
	er = ej
	bw = eo
	e8 = e7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(bw))))
	e9 = hq << (uint(q) % 64)
	hr = e9 | e8
	*(*uint32)(unsafe.Add(a, uint32(bw))) = uint32(hr)
	es = bw + 4
	fa = int64(uint64(e9) >> 32)
	et = er - 1
	if et != 0 {
		er = et
		bw = es
		e8 = fa
		goto bc
	}
	eu = es
	ev = ep
	ew = eq
	fb = fa
bd:
	ex = c<<2 + d
	*(*uint32)(unsafe.Add(a, uint32(ex))) = uint32(fb)
	cR = ex
	bx = eu
	a1 = ev
	by = ew
	aL = cJ
	af = q
	goto aj
a6:
	eb = cJ
	ec = l
	ed = z
	eY = c2
	goto a8
ba:
	au = d
	ek = c & -4
	e2 = e1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	e3 = hi << (uint(q) % 64)
	hj = e3 | e2
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(hj)
	el = 4
	em = au + el
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(em))))
	e4 = hk << (uint(q) % 64)
	bQ = 32
	hl = e4 | int64(uint64(e3)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(em))) = uint32(hl)
	en = au + 8
	hm = int64(*(*uint32)(unsafe.Add(a, uint32(en))))
	e5 = hm << (uint(q) % 64)
	hn = e5 | int64(uint64(e4)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(en))) = uint32(hn)
	bu = au + 12
	ho = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	e6 = ho << (uint(q) % 64)
	hp = e6 | int64(uint64(e5)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(hp)
	cQ = au + 16
	c3 = int64(uint64(e6) >> (uint(bQ) % 64))
	bv = ek - el
	if bv != 0 {
		au = cQ
		ek = bv
		e2 = c3
		goto be
	}
	if ej == 0 {
		eu = cQ
		ev = bv
		ew = bu
		fb = c3
		goto bd
	}
	eo = cQ
	ep = bv
	eq = bu
	e7 = c3
	goto bb
ak:
	m.StepsLeft = b - 1
	Fn3255(m, d, A, aL, e)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		B = h
		C = d
		D = c
		E = ab
		F = cR
		G = bx
		H = e
		I = a1
		J = by
		K = aL
		L = p
		N = i
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = af
		T = 6
		goto a
	}
	goto al
am:
	gM = base.B2i32(e == 0)
	if e == 0 {
		bD = gM
		bE = bx
		bF = a1
		bG = by
		a3 = aL
		a4 = i
		a7 = af
		goto e
	}
	bz = e<<2 + d
	if e == 1 {
		goto bf
	}
	bA = e & 1
	bB = e & -2
	cS = 0
	bC = e<<2 + d - 4
	fc = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = 32
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(bC))))
	hs = int64(uint64(fc<<(uint(fd)%64)|fe) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bC))) = uint32(hs)
	ey = 2
	ez = bz + (cS^1073741822)<<(uint(ey)%32)
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(ez))))
	ht = int64(uint64(fe<<(uint(fd)%64)|c4) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ez))) = uint32(ht)
	a2 = cS + ey
	eA = base.B2i32(bB != a2)
	if bB != a2 {
		cS = a2
		bC = bC - 8
		fc = c4
		goto bg
	}
	gN = base.B2i32(bA == 0)
	if bA == 0 {
		bD = a2
		bE = gN
		bF = eA
		bG = bz
		a3 = bB
		a4 = bA
		a7 = af
		goto e
	}
	eB = a2
	eC = eA
	eD = bB
	eE = bA
	ff = c4
bh:
	eF = (eB ^ -1) << 2
	cT = bz + eF
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(cT))))
	hv = int64(uint64(hu|ff<<32) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(cT))) = uint32(hv)
	eG = eF
	eH = cT
	eI = eC
	eJ = bz
	eK = eD
	eL = eE
	goto an
bf:
	eB = 0
	eC = a1
	eD = aL
	eE = i
	ff = 0
	goto bh
ao:
	cU = 0
	eM = A - e
	if eM == cU {
		bH = cU
		goto n
	}
	cV = eM
	cW = c<<2 + d
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gP != 0 {
		bH = cV
		goto n
	}
	eN = cV - 1
	if eN != 0 {
		cV = eN
		cW = cW - 4
		goto bi
	}
	bH = 0
n:
	eO = c + ab
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = eO - (bH + e)
	bJ = av + gQ
	bK = eO
	a5 = bH
	a6 = cU
	bL = e<<2 + d
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3285(m, h, bL, a5, bI, p, bJ)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		B = h
		C = d
		D = bI
		E = bJ
		F = bK
		G = a5
		H = e
		I = a6
		J = bL
		K = a3
		L = p
		N = a4
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = a7
		T = 7
		goto a
	}
	goto ar
as:
	if e == 0 {
		cY = a5
		cZ = e
		bO = a6
		goto o
	}
	bM = e<<2 + d - 4
	bN = e
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gU != 0 {
		goto bk
	}
	eP = bM - 4
	cX = bN - 1
	if cX != 0 {
		bM = eP
		bN = cX
		goto bj
	}
	cY = eP
	cZ = cX
	bO = a6
o:
	c0 = bK - bO
	eQ = cY
	eR = cZ
	c1 = bO
	goto at
bk:
	cY = bM
	cZ = bN
	bO = bN
	goto o
au:
	m.StepsLeft = b - 1
	Fn3285(m, h, d, c1, c0, p, av)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		B = h
		C = d
		D = c0
		E = bJ
		F = bK
		G = eQ
		H = eR
		I = c1
		J = bL
		K = a3
		L = p
		N = a4
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = a7
		T = 8
		goto a
	}
	goto c
av:
	m.G0 = k + 16
	goto aw
}
func Fn5250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, iX, iY, iZ, i0, i1, B, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, c, cG, eC, aE, aF, aG, cH, aH, f, aI, jc, jd, je, jf, jg int32
	var jh, ji, e, jj, jk, ba, jl, eD, eE, eF, eG, jm, bb, bc, bd, jn int32
	var eH, cI, jo, eI, cJ, jp, jq, jr, js, jt, eJ, ju, jv, eK, eL, jw int32
	var jx, jy, jz, jA, jB, jC, eM, jD, jE, be, jF, cK, eN, jG, jH, cL int32
	var cM, bf, jI, eO, jJ, jK, cN, jL, eP, jM, jN, eQ, bg, jO, jP, jQ int32
	var jR, jS, jT, jU, eR, jV, jW, jX, cO, jY, s, jZ, eS, j0, j1, L int32
	var N, C, D, eT, eU, cP, j2, eV, bh, bi, j3, eW, j4, eX, bj, bk int32
	var aJ, j5, j6, j7, aK, j8, j9, bl, eY, eZ, e0, e1, cQ, cR, W, ka int32
	var kb, kc, af, kd, cS, e2, e3, cT, ke, e4, kf, bm, cU, kg, e5, e6 int32
	var bn, bo, bp, kh, e7, ki, am, kj, kk, kl, km, kn, an, ko, kp, kq int32
	var kr, ks, kt, E, e8, cV, e9, fa, fb, ku, kv, kw, kx, ky, kz, kA int32
	var fc, kB, kC, kD, kE, fd, fe, kF, cW, ff, cX, kG, fg, fh, bq, aL int32
	var cY, fi, kH, kI, kJ, cZ, kK, fj, kL, kM, kN, kO, c0, fk, kP, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, kY, ao, kZ, k0, k1, k2, k3, k4, fl int32
	var fm, fn, fo, ap, k5, fp, fq, k6, br, aM, c1, k7, fr, k8, k9, la int32
	var lb, lc, bs, ld, le, lf, lg, bt, c2, c3, fs, lh, li, lj, lk, ll int32
	var lm, ln, ft, lo, lp, c4, lq, fu, lr, ls, fv, lt, lu, lv, lw, lx int32
	var ly, lz, bu, lA, lB, lC, fw, lD, aq, lE, lF, fx, fy, lG, fz, bv int32
	var c5, lH, fA, fB, bw, bx, by, lI, fC, lJ, ar, lK, lL, lM, lN, lO int32
	var as, lP, lQ, lR, lS, lT, lU, F, fD, c6, fE, fF, fG, lV, lW, lX int32
	var lY, lZ, l2, l3, fH, l4, l5, l6, l7, fI, fJ, l8, c7, fK, c8, l9 int32
	var fL, fM, bz, aN, c9, fN, ma, mb, mc, da, md, fO, me, mf, mg, mh int32
	var db, fP, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, at, ms, mt, mu int32
	var mv, mw, mx, dc, fQ, fR, fS, my, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, mz, mA, t, bA, f4, f5, f6, O, mB, f7, f8, f9, mC int32
	var u, au, bB, bC, X, mD, ga, mE, bD, P, mF, mG, mH, Y, mI, gb int32
	var mJ, dd, bE, mK, de, mL, mM, mN, mO, mP, bF, mQ, mR, mS, mT, bG int32
	var df, gc, gd, mU, mV, mW, mX, mY, mZ, m0, ge, m1, m2, m3, dg, dh int32
	var m4, gf, m5, m6, gg, m7, m8, m9, na, nb, nc, nd, bH, ne, nf, ng int32
	var gh, nh, av, ni, nj, bI, nk, nl, nm, nn, no, np, gi, nq, nr, aO int32
	var aP, ns, nt, nu, nv, nw, nx, ny, di, nz, gj, nA, gk, gl, nB, nC int32
	var dj, nD, bJ, nE, nF, dk, nG, nH, gm, nI, gn, nJ, gp, gq, gr, nK int32
	var nL, nM, nN, nO, nP, gs, nQ, nR, nS, dl, nT, gt, nU, dm, aw, gu int32
	var aQ, nV, gv, nW, gw, gx, G, bK, dn, bL, nX, do, nY, nZ, n0, n1 int32
	var n2, bM, n3, n4, n5, n6, bN, dp, gy, gz, n7, n8, n9, oa, ob, oc int32
	var od, gA, oe, of, og, dq, dr, oh, gB, oi, oj, gC, ok, ol, om, on int32
	var oo, op, oq, bO, or, os, ot, gD, ou, Q, ov, ow, bP, ox, oy, oz int32
	var oA, oB, oC, gE, oD, oE, aR, aS, oF, oG, oH, oI, oJ, oK, oL, ds int32
	var oM, gF, oN, gG, gH, oO, oP, dt, oQ, bQ, oR, oS, du, oT, oU, gI int32
	var oV, gJ, oW, gK, gL, gM, oX, oY, oZ, o0, o1, o2, gN, o3, o4, o5 int32
	var dv, o6, gO, o7, o8, ag, aT, gP, ah, o9, pa, gQ, gR, dw, aU, dx int32
	var pb, gS, pc, pd, gT, gU, pe, pf, gV, gW, pg, gX, gY, gZ, g0, g1 int32
	var g2, ax, R, v, Z, aa, ab, ac, ph, g3, pi, bR, aV, pj, g4, pk int32
	var dy, pl, pm, pn, po, pp, g5, pq, pr, g6, g7, ps, pt, pu, pv, pw int32
	var px, py, g8, pz, pA, bS, pB, dz, g9, pC, pD, dA, dB, bT, pE, ha int32
	var pF, pG, dC, pH, hb, pI, pJ, hc, bU, pK, pL, pM, pN, pO, pP, pQ int32
	var hd, pR, pS, pT, dD, pU, he, bV, pV, pW, pX, pY, pZ, p0, hf, p1 int32
	var p2, aW, aX, p3, p4, p5, p6, p7, p8, p9, dE, qa, hg, qb, hh, hi int32
	var qc, qd, dF, qe, bW, qf, qg, dG, qh, qi, hj, qj, hk, qk, hl, hm int32
	var hn, ql, qm, qn, qo, qp, qq, ho, qr, qs, qt, dH, qu, hp, qv, qw int32
	var d, S, dI, aY, aZ, a0, a1, H, x, qx, qy, qz, dJ, qA, qB, bX int32
	var qC, qD, hq, dK, dL, qE, dM, hr, hs, a2, bY, bZ, b0, qF, dN, qG int32
	var qH, qI, qJ, qK, b1, qL, qM, qN, qO, b2, dO, ht, hu, qP, qQ, qR int32
	var qS, qT, qU, qV, hv, qW, qX, qY, dP, dQ, qZ, hw, q0, q1, hx, q2 int32
	var q3, q4, q5, q6, q7, q8, b3, q9, ra, rb, hy, rc, dR, rd, re, hz int32
	var dS, rf, b4, b5, b6, ai, rg, hA, rh, hB, hC, ri, b7, aj, dT, ad int32
	var rj, rk, rl, w, rm, a3, rn, hD, ro, hE, hF, rp, a4, a5, b8, rq int32
	var dU, rr, rs, rt, ru, rv, b9, rw, rx, ry, rz, ca, dV, hG, hH, rA int32
	var rB, rC, rD, rE, rF, rG, hI, rH, rI, rJ, dW, dX, rK, hJ, rL, rM int32
	var hK, rN, rO, rP, rQ, rR, rS, rT, cb, rU, rV, rW, hL, rX, dY, rY int32
	var rZ, dZ, r0, T, cc, d0, d1, r1, r2, hM, r3, hN, r4, hO, r5, cd int32
	var ce, U, y, z, r6, d2, r7, r8, r9, sa, sb, cf, sc, sd, se, sf int32
	var cg, d3, hP, hQ, sg, sh, si, sj, sk, sl, sm, hR, sn, so, sp, d4 int32
	var d5, sq, hS, sr, ss, hT, st, su, sv, sw, sx, sy, sz, ch, sA, sB int32
	var sC, hU, sD, A, sE, V, ae, d6, ci, sF, sG, sH, cj, sI, sJ, hV int32
	var sK, ck, d7, sL, hW, sM, sN, hX, sO, sP, hY, sQ, sR, sS, d8, sT int32
	var cl, cm, sU, sV, sW, ak, sX, hZ, d9, sY, sZ, h0, ea, eb, cn, co int32
	var cp, cq, cr, cs, ct, s0, s1, h1, s2, a6, cu, s3, ec, s4, s5, s6 int32
	var s7, s8, cv, s9, ta, tb, tc, cw, ed, h2, h3, td, te, tf, tg, th int32
	var ti, tj, h4, tk, tl, tm, ee, ef, tn, h5, to, tp, h6, tq, tr, ts int32
	var tt, tu, tv, tw, cx, tx, ty, tz, h7, tA, h8, tB, tC, h9, eg, tD int32
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, tE, in, cy, I int32
	var ay, az, aA, aB, aC, aD, al, tF, io, tG, cz, a7, tH, ip, tI, eh int32
	var tJ, tK, tL, tM, tN, iq, tO, tP, ir, is, tQ, tR, tS, tT, tU, tV int32
	var tW, it, tX, tY, cA, tZ, ei, iu, t0, t1, ej, ek, cB, t2, iv, t3 int32
	var t4, el, t5, iw, t6, t7, ix, cC, t8, t9, ua, ub, uc, ud, ue, iy int32
	var uf, ug, uh, em, ui, iz, cD, uj, uk, ul, um, un, uo, iA, up, uq int32
	var a8, a9, ur, us, ut, uu, uv, uw, ux, en, uy, iB, uz, iC, iD, uA int32
	var uB, eo, uC, cE, uD, uE, ep, uF, uG, iE, uH, iF, uI, iG, iH, iI int32
	var uJ, uK, uL, uM, uN, uO, iJ, uP, uQ, uR, eq, uS, iK, uT, uU, iL int32
	var er, es, et, eu, ev, ew, ex, ey, ez, uV, uW, cF, uX, uY, uZ, iM int32
	var eA, iN, iO, iP, iQ, iR, iS, iT, iU, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, eB, u8, u9, va, vb, vc, vd, ve, vf, iV, vg, vh, vi, vj, vk int32
	var vl, vm, iW, vn, vo, vp, vq, vr, vs, vt, g, h, i, j, k, l int32
	var n, o, p, q, r, vu, vv, vw, vx, vy, vz, J, vA, vB, vC int32
	K = 0
	iX = m.G1
	if iX == 2 {
		goto G
	}
	c = l0
	cG = l1
	eC = K
	aE = K
	aF = K
	aG = K
	cH = K
	aH = K
	f = K
	aI = K
H:
	jc = m.G1
	if jc == 2 {
		goto I
	}
	e = K
J:
	jj = m.G1
	if jj == 0 {
		goto K
	}
	ba = eC
L:
	jl = m.G1
	if jl == 0 {
		goto M
	}
	bb = cG
	bc = ba
	bd = cH
N:
	jn = m.G1
	if bd != 0 {
		goto O
	}
	eH = 1
P:
	cI = 0
	jo = m.G1
	if base.B2i32(jo == cI)|base.B2i32(e == cI) != 0 {
		goto Q
	}
	eI = cI
R:
	if eI != 0 {
		goto S
	}
	s = bd
T:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	j1 = m.G1
	if j1 == 0 {
		goto W
	}
	L = aE
	N = aF
	C = aG
	D = aH
X:
	eT = bb
	eU = bc
	cP = aI
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = m.G1
	if j2 == 0 {
		goto Z
	}
	bh = eT
	bi = eU
aa:
	j3 = m.G1
	if j3 == 0 {
		goto ab
	}
	bj = bh
	bk = bi
	aJ = cP
ac:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 2) != 0 {
		goto ad
	}
	aK = bj
ae:
	j8 = m.G1
	if j8 == 0 {
		goto af
	}
	e0 = aK
	e1 = bk
ag:
	cQ = e0
	cR = e1
	W = aJ
ah:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	af = cQ
aj:
	kd = m.G1
	if kd == 0 {
		goto ak
	}
	e3 = af
	cT = cR
al:
	ke = m.G1
	if ke == 0 {
		goto am
	}
	bm = e3
	cU = L
an:
	kg = m.G1
	if kg == 0 {
		goto ao
	}
	bn = bm
	bo = cT
	bp = cU
ap:
	kh = m.G1
	if bo != 0 {
		goto aq
	}
	e7 = 1
ar:
	if e7 != 0 {
		goto as
	}
at:
	k4 = m.G1
	if k4 == 0 {
		goto au
	}
	fn = bn
	fo = bo
	ap = bp
av:
	k5 = m.G1
	if k5 == 0 {
		goto aw
	}
	br = fn
	aM = fo
	c1 = N
ax:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(e == 5) != 0 {
		goto ay
	}
	aq = br
az:
	lE = m.G1
	if lE == 0 {
		goto aA
	}
	bv = aM
	c5 = c1
aB:
	lH = m.G1
	if lH == 0 {
		goto aC
	}
	bw = bv
	bx = ap
	by = c5
aD:
	lI = m.G1
	if by != 0 {
		goto aE
	}
	fC = 1
aF:
	if fC != 0 {
		goto aG
	}
aH:
	mx = m.G1
	if mx == 0 {
		goto aI
	}
	fW = c
	fX = bw
	fY = bx
	fZ = by
aJ:
	f0 = fW
	f1 = fX
	f2 = fY
	f3 = fZ
aK:
	mz = m.G1
	if mz == 0 {
		goto aL
	}
	t = f0
	bA = aq
	f4 = f1
	f5 = f2
	f6 = f3
	O = W
aM:
	mB = m.G1
	if mB == 0 {
		goto aN
	}
	u = f4
	au = f5
	bB = f6
	bC = C
	X = D
aO:
	mD = m.G1
	if mD == 0 {
		goto aP
	}
	bD = bA
	P = bB
aQ:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(e == 7) != 0 {
		goto aR
	}
	Y = bD
aS:
	mI = m.G1
	if mI == 0 {
		goto aT
	}
	dd = au
	bE = bC
aU:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(e == 8) != 0 {
		goto aV
	}
	av = dd
aW:
	ni = m.G1
	if ni == 0 {
		goto aX
	}
	bI = bE
aY:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 9) != 0 {
		goto aZ
	}
	gt = bI
a0:
	nU = m.G1
	if nU == 0 {
		goto a1
	}
	G = Y
	bK = av
	dn = P
	bL = gt
a2:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(e == 10) != 0 {
		goto a3
	}
	Q = bK
a4:
	ov = m.G1
	if ov == 0 {
		goto a5
	}
	bP = dn
a6:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(e == 11) != 0 {
		goto a7
	}
	gO = bP
a8:
	o7 = m.G1
	if o7 == 0 {
		goto a9
	}
	gY = G
	gZ = u
	g0 = gO
	g1 = bL
	g2 = X
ba:
	ax = gY
	R = gZ
	v = Q
	Z = g0
	aa = g1
	ab = s
	ac = g2
b:
	ph = m.G1
	if ph == 0 {
		goto bb
	}
	bR = t
	aV = ax
bc:
	pj = m.G1
	if aV != 0 {
		goto bd
	}
	g4 = 1
be:
	if g4 != 0 {
		goto bf
	}
	bV = aV
bg:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(e == 13) != 0 {
		goto bh
	}
	hp = bR
bi:
	qv = m.G1
	if qv == 0 {
		goto bj
	}
	d = hp
	S = bV
	dI = R
	aY = v
	aZ = Z
	a0 = aa
	a1 = ab
	H = ac
	x = O
bk:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 14) != 0 {
		goto bl
	}
	dJ = dI
bm:
	qA = m.G1
	if qA == 0 {
		goto bn
	}
	bX = dJ
bo:
	qC = m.G1
	if qC == 0 {
		goto bp
	}
	a2 = bX
	bY = aY
	bZ = aZ
	b0 = a0
bq:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(e == 15) != 0 {
		goto br
	}
	dR = bY
bs:
	rd = m.G1
	if rd == 0 {
		goto bt
	}
	b4 = a2
	b5 = dR
	b6 = bZ
	ai = b0
c:
	rg = m.G1
	if rg == 0 {
		goto bu
	}
	b7 = b4
	aj = b5
	dT = b6
	ad = a1
bv:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(e == 16) != 0 {
		goto bw
	}
	w = b7
bx:
	rm = m.G1
	if rm != 0 {
		goto by
	}
	a3 = base.B2i32(w <= 0)
bz:
	rn = m.G1
	if rn == 0 {
		goto bA
	}
	a4 = S
	a5 = a3
	b8 = ai
bB:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(e == 17) != 0 {
		goto bC
	}
	dY = aj
bD:
	rY = m.G1
	if rY == 0 {
		goto bE
	}
	T = a4
	cc = dY
	d0 = a5
	d1 = b8
bF:
	r1 = m.G1
	if r1 == 0 {
		goto bG
	}
	cd = w
	ce = d0
	U = d1
	y = ad
	z = H
bH:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(e == 18) != 0 {
		goto bI
	}
	A = cc
bJ:
	sE = m.G1
	if sE == 0 {
		goto bK
	}
	V = ce
	ae = x
bL:
	d6 = cd
	ci = f
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(e == 19) != 0 {
		goto bN
	}
	cj = d6
bO:
	sI = m.G1
	if sI == 0 {
		goto bP
	}
	ck = cj
	d7 = ci
bQ:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(e == 20) != 0 {
		goto bR
	}
	hX = ck
bS:
	sO = m.G1
	if sO == 0 {
		goto bT
	}
	cl = hX
	cm = d7
bU:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(e == 21) != 0 {
		goto bV
	}
	ak = cl
bW:
	sX = m.G1
	if sX == 0 {
		goto bX
	}
	d9 = cm
bY:
	sY = m.G1
	if sY == 0 {
		goto bZ
	}
	ea = T
	eb = ak
	cn = A
	co = V
	cp = U
	cq = y
	cr = z
	cs = d9
	ct = ae
o:
	s0 = m.G1
	if s0 == 0 {
		goto b0
	}
	a6 = ea
	cu = eb
b1:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(e == 22) != 0 {
		goto b2
	}
	h8 = cn
b3:
	tB = m.G1
	if tB == 0 {
		goto b4
	}
	ib = a6
	ic = cu
b5:
	id = ib
	ie = ic
	ig = h8
	ih = co
	ii = cp
	ij = cq
	ik = cr
	il = cs
	im = ct
b6:
	tE = m.G1
	if tE != 0 {
		goto b7
	}
	in = 3145728
b8:
	cy = id
	I = ig
	ay = ih
	az = ii
	aA = ij
	aB = ik
	aC = il
	aD = im
	al = in
d:
	tF = m.G1
	if tF == 0 {
		goto b9
	}
	cz = d
	a7 = cy
ca:
	tH = m.G1
	if a7 != 0 {
		goto cb
	}
	ip = 1
cc:
	if ip != 0 {
		goto cd
	}
	cD = a7
ce:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(e == 24) != 0 {
		goto cf
	}
	iK = cz
cg:
	uT = m.G1
	if uT == 0 {
		goto ch
	}
	iL = iK
	er = cD
	es = al
	et = I
	eu = ay
	ev = az
	ew = aA
	ex = aB
	ey = aC
	ez = aD
ci:
	uV = m.G1
	if uV == 0 {
		goto cj
	}
	cF = iL
ck:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(e == 25) != 0 {
		goto cl
	}
cm:
	uZ = m.G1
	if uZ == 0 {
		goto cn
	}
	iM = cF
	eA = er
	iN = es
	iO = et
	iP = eu
	iQ = ev
	iR = ew
	iS = ex
	iT = ey
	iU = ez
co:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(e == 26) != 0 {
		goto cp
	}
cq:
	vt = m.G1
	if vt == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 40
	i1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(B)))
	i3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	i8 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	i9 = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(B)+36))
	jb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = i2
	cG = jb
	eC = i3
	aE = i4
	aF = i5
	aG = i6
	cH = i7
	aH = i8
	f = i9
	aI = ja
	goto H
a:
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = r
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy + 4
	vz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = q
	vA = m.G2
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vC + 40
	m.StepsLeft = b
	return 0
I:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	e = ji
	goto J
K:
	jk = *(*int32)(unsafe.Add(a, uint32(c+72)))
	ba = jk
	goto L
M:
	if ba == 0 {
		goto cs
	}
	eF = ba
ct:
	eG = c + 68
	jm = *(*int32)(unsafe.Add(a, uint32(eG)))
	bb = eG
	bc = eF
	bd = jm
	goto N
cs:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	eE = base.B2i32(eD&16 == 0)
	if eD&16 == 0 {
		d = c
		S = cG
		dI = eE
		aY = aE
		aZ = aF
		a0 = aG
		a1 = cH
		H = aH
		x = aI
		goto bk
	}
	eF = eE
	goto ct
O:
	eH = jn
	goto P
Q:
	eI = eH
	goto R
S:
	cJ = 0
	jp = m.G1
	if jp == 2 {
		goto cu
	}
	eK = cJ
	eL = cJ
cv:
	jw = m.G1
	if jw == 2 {
		goto cw
	}
	eM = cJ
cx:
	jD = m.G1
	if jD == 0 {
		goto cy
	}
	be = eL
cz:
	jF = m.G1
	if jF == 0 {
		goto cA
	}
	cM = eK
	bf = be
cB:
	jI = m.G1
	eO = 0
	if base.B2i32(jI == eO)|base.B2i32(eM == eO) != 0 {
		goto cC
	}
	cN = cM
cD:
	jL = m.G1
	if jL == 0 {
		goto cE
	}
	eQ = bf
cF:
	bg = eQ
e:
	jO = m.G1
	if jO == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jY = m.G1
	if jY == 1 {
		g = c
		h = bb
		i = bc
		j = aE
		k = aF
		l = aG
		n = bd
		o = aH
		p = f
		q = aI
		r = 0
		goto a
	}
	s = cO
	goto T
cu:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jv = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = jv
	eL = ju
	goto cv
cH:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = 0
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bf
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = cM
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 8
	cO = 0
	goto f
cw:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	eM = jC
	goto cx
cy:
	jE = *(*int32)(unsafe.Add(a, _consts[39]))
	be = jE
	goto cz
cA:
	if be != 0 {
		bg = be
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, _consts[40]))
	if !(0 <= cK) {
		cM = cK
		bf = 0
		goto cB
	}
	eN = cK & 16777215
	jG = *(*int32)(unsafe.Add(a, _consts[41]))
	if eN < jG {
		goto cI
	}
	cL = 0
cJ:
	*(*int32)(unsafe.Add(a, _consts[39])) = cL
	cO = cL
	goto f
cI:
	jH = *(*int32)(unsafe.Add(a, uint32(eN<<4)+uint32(_consts[42])))
	cL = jH
	goto cJ
cC:
	m.StepsLeft = b - 1
	jJ = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		goto cH
	}
	cN = jJ
	goto cD
cE:
	if cN < 0 {
		bg = bf
		goto e
	}
	eP = cN & 16777215
	jM = *(*int32)(unsafe.Add(a, _consts[41]))
	if jM <= eP {
		bg = 0
		goto e
	}
	jN = *(*int32)(unsafe.Add(a, uint32(eP<<4)+uint32(_consts[42])))
	eQ = jN
	goto cF
cG:
	cO = bg
	goto f
U:
	m.StepsLeft = b - 1
	Fn5040(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eS = 1
	j0 = m.G1
	if j0 == eS {
		g = c
		h = bb
		i = bc
		j = aE
		k = aF
		l = aG
		n = s
		o = aH
		p = f
		q = aI
		r = eS
		goto a
	}
	goto V
W:
	L = c + 96
	N = c + 88
	C = c + 100
	D = c + 92
	goto X
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	bh = eV
	bi = base.B2i32(eV == 0)
	goto aa
ab:
	if bi != 0 {
		cQ = bh
		cR = bi
		W = cP
		goto ah
	}
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	j4 = *(*int32)(unsafe.Add(a, uint32(N)))
	eX = eW + j4
	bj = eX + bh
	bk = eX
	aJ = eW
	goto ac
ad:
	m.StepsLeft = b - 1
	j6 = Fn3603(m, bk, bj, s)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		g = c
		h = bj
		i = bk
		j = L
		k = N
		l = C
		n = s
		o = D
		p = f
		q = aJ
		r = 2
		goto a
	}
	aK = j6
	goto ae
af:
	j9 = base.B2i32(-2 < aK)
	if -2 < aK {
		t = c
		bA = aK
		f4 = j9
		f5 = L
		f6 = N
		O = aJ
		goto aM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	eY = *(*int32)(unsafe.Add(a, uint32(L)))
	eZ = base.B2i32(bl == eY)
	if bl == eY {
		iL = c
		er = eZ
		es = bl
		et = L
		eu = N
		ev = C
		ew = s
		ex = D
		ey = f
		ez = aJ
		goto ci
	}
	e0 = eZ
	e1 = bl
	goto ag
ai:
	m.StepsLeft = b - 1
	kb = Fn5029(m, c, 262144)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = c
		h = cQ
		i = cR
		j = L
		k = N
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 3
		goto a
	}
	af = kb
	goto aj
ak:
	cS = base.B2i32(af&-5 != 2)
	if af&-5 != 2 {
		iM = c
		eA = af
		iN = cS
		iO = L
		iP = N
		iQ = C
		iR = s
		iS = D
		iT = f
		iU = W
		goto co
	}
	e2 = base.B2i32(af != 2)
	if af != 2 {
		eT = e2
		eU = cS
		cP = W
		goto Y
	}
	e3 = e2
	cT = cS
	goto al
am:
	e4 = c + 96
	kf = *(*int32)(unsafe.Add(a, uint32(e4)))
	bm = kf
	cU = e4
	goto an
ao:
	if bm != 0 {
		fn = bm
		fo = cT
		ap = cU
		goto av
	}
	e5 = c + 84
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bn = e5
	bo = base.B2i32(e6 == 0)
	bp = e6
	goto ap
aq:
	e7 = kh
	goto ar
as:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(e == 4) != 0 {
		goto cK
	}
cL:
	k3 = m.G1
	if k3 == 0 {
		goto cM
	}
cN:
	goto at
cK:
	am = 0
	kj = m.G1
	if kj == 2 {
		goto cO
	}
	E = bp
	e8 = am
	cV = am
	e9 = am
	fa = am
	fb = am
cP:
	ku = m.G1
	if ku == 2 {
		goto cQ
	}
	fc = am
cR:
	kB = m.G1
	if kB == 0 {
		goto cS
	}
	cW = e8
	ff = cV
	cX = fb
cT:
	kG = m.G1
	if kG == 0 {
		goto cU
	}
	fg = cW
	fh = ff
	bq = fa
cV:
	aL = fg
	cY = fh
	fi = e9
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = m.G1
	if kH == 0 {
		goto cX
	}
	cZ = fi
cY:
	kK = m.G1
	fj = 0
	if base.B2i32(kK == fj)|base.B2i32(fc == fj) != 0 {
		goto cZ
	}
c0:
	kM = m.G1
	if kM == 0 {
		goto c1
	}
p:
	kQ = m.G1
	if kQ == 0 {
		goto c2
	}
q:
	k2 = m.G1
	if k2 == 1 {
		g = c
		h = bn
		i = bo
		j = bp
		k = N
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 4
		goto a
	}
	goto cL
cO:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 24
	kn = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(an)))
	kp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(an)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(an)+4))
	E = ko
	e8 = kt
	cV = kp
	e9 = kq
	fa = kr
	fb = ks
	goto cP
c3:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = 0
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = cX
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 24
	goto q
cQ:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 4
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	fc = kA
	goto cR
cS:
	kC = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if kC != 0 {
		goto c4
	}
	fd = cV
c5:
	fe = E + 60
	kF = *(*int32)(unsafe.Add(a, uint32(fe)))
	cW = base.B2i32(kF <= 0)
	ff = fd
	cX = fe
	goto cT
c4:
	kD = *(*int32)(unsafe.Add(a, uint32(E+16)))
	kE = *(*int32)(unsafe.Add(a, uint32(E+24)))
	m.StepsLeft = b - 1
	Fn4609(m, kD)
	a = m.M
	b = m.StepsLeft
	fd = kE
	goto c5
cU:
	if cW != 0 {
		goto p
	}
	fg = 16
	fh = 0
	bq = E + 48
	goto cV
cX:
	kI = *(*int32)(unsafe.Add(a, uint32(bq)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI+aL-16)))
	cZ = kJ
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn8335(m, cZ)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto c3
	}
	goto c0
c1:
	kN = *(*int32)(unsafe.Add(a, uint32(bq)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+aL-12)))
	m.StepsLeft = b - 1
	Fn4609(m, kO)
	a = m.M
	b = m.StepsLeft
	c0 = cY + 1
	fk = *(*int32)(unsafe.Add(a, uint32(cX)))
	kP = base.B2i32(c0 < fk)
	if c0 < fk {
		aL = aL + 24
		cY = c0
		fi = kP
		goto cW
	}
	goto p
c2:
	kR = *(*int32)(unsafe.Add(a, uint32(E+32)))
	m.StepsLeft = b - 1
	Fn4609(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, uint32(E+48)))
	m.StepsLeft = b - 1
	Fn4609(m, kS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, E)
	a = m.M
	b = m.StepsLeft
	goto q
cM:
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	goto cN
au:
	fl = c + 88
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if fm != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	m.StepsLeft = b
	return 2
c6:
	m.StepsLeft = b - 1
	Fn4609(m, fm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	goto c7
aw:
	fp = c + 92
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	k6 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	br = fq + k6
	aM = fp
	c1 = fq
	goto ax
ay:
	fr = 0
	k8 = m.G1
	if k8 == 2 {
		goto c8
	}
	bt = br
	c2 = 1
	c3 = s
	fs = fr
c9:
	lh = m.G1
	if lh == 2 {
		goto da
	}
	ft = fr
db:
	lo = m.G1
	if lo == 0 {
		goto dc
	}
	c4 = fs
dd:
	lq = m.G1
	fu = 0
	if base.B2i32(lq == fu)|base.B2i32(ft == fu) != 0 {
		goto de
	}
	fv = bt
df:
	lt = m.G1
	if lt == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lD = m.G1
	if lD == 1 {
		g = c
		h = br
		i = aM
		j = ap
		k = c1
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 5
		goto a
	}
	aq = fw
	goto az
c8:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 16
	lc = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(bs)))
	le = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = ld
	c2 = le
	c3 = lf
	fs = lg
	goto c9
dh:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = c4
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 16
	fw = 0
	goto r
da:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	ft = ln
	goto db
dc:
	lp = *(*int32)(unsafe.Add(a, _consts[17]))
	c4 = lp
	goto dd
de:
	m.StepsLeft = b - 1
	lr = Fn7521(m, c4, bt, c2, c3)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		goto dh
	}
	fv = lr
	goto df
dg:
	fw = fv
	goto r
aA:
	lF = *(*int32)(unsafe.Add(a, uint32(aM)))
	fx = 1
	fy = lF + fx
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	lG = *(*int32)(unsafe.Add(a, uint32(ap)))
	fz = lG - fx
	*(*int32)(unsafe.Add(a, uint32(ap))) = fz
	bv = fz
	c5 = fy
	goto aB
aC:
	if bv != 0 {
		f0 = c
		f1 = bv
		f2 = ap
		f3 = c5
		goto aK
	}
	fA = c + 84
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	bw = fB
	bx = fA
	by = base.B2i32(fB == 0)
	goto aD
aE:
	fC = lI
	goto aF
aG:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(e == 6) != 0 {
		goto di
	}
dj:
	mw = m.G1
	if mw == 0 {
		goto dk
	}
dl:
	goto aH
di:
	ar = 0
	lK = m.G1
	if lK == 2 {
		goto dm
	}
	F = bw
	fD = ar
	c6 = ar
	fE = ar
	fF = ar
	fG = ar
dn:
	lV = m.G1
	if lV == 2 {
		goto do
	}
	fH = ar
dp:
	l4 = m.G1
	if l4 == 0 {
		goto dq
	}
	c7 = fD
	fK = c6
	c8 = fG
dr:
	l9 = m.G1
	if l9 == 0 {
		goto ds
	}
	fL = c7
	fM = fK
	bz = fF
dt:
	aN = fL
	c9 = fM
	fN = fE
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = m.G1
	if ma == 0 {
		goto dv
	}
	da = fN
dw:
	md = m.G1
	fO = 0
	if base.B2i32(md == fO)|base.B2i32(fH == fO) != 0 {
		goto dx
	}
dy:
	mf = m.G1
	if mf == 0 {
		goto dz
	}
s:
	mj = m.G1
	if mj == 0 {
		goto dA
	}
t:
	mv = m.G1
	if mv == 1 {
		g = c
		h = aq
		i = bw
		j = bx
		k = by
		l = C
		n = s
		o = D
		p = f
		q = W
		r = 6
		goto a
	}
	goto dj
dm:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 24
	lO = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(as)))
	lQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lS = *(*int32)(unsafe.Add(a, uint32(as)+16))
	lT = *(*int32)(unsafe.Add(a, uint32(as)+20))
	lU = *(*int32)(unsafe.Add(a, uint32(as)+4))
	F = lP
	fD = lU
	c6 = lQ
	fE = lR
	fF = lS
	fG = lT
	goto dn
dB:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = c8
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 24
	goto t
do:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	fH = l3
	goto dp
dq:
	l5 = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if l5 != 0 {
		goto dC
	}
	fI = c6
dD:
	fJ = F + 60
	l8 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	c7 = base.B2i32(l8 <= 0)
	fK = fI
	c8 = fJ
	goto dr
dC:
	l6 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	l7 = *(*int32)(unsafe.Add(a, uint32(F+24)))
	m.StepsLeft = b - 1
	Fn4609(m, l6)
	a = m.M
	b = m.StepsLeft
	fI = l7
	goto dD
ds:
	if c7 != 0 {
		goto s
	}
	fL = 16
	fM = 0
	bz = F + 48
	goto dt
dv:
	mb = *(*int32)(unsafe.Add(a, uint32(bz)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb+aN-16)))
	da = mc
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn8335(m, da)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto dB
	}
	goto dy
dz:
	mg = *(*int32)(unsafe.Add(a, uint32(bz)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+aN-12)))
	m.StepsLeft = b - 1
	Fn4609(m, mh)
	a = m.M
	b = m.StepsLeft
	db = c9 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(c8)))
	mi = base.B2i32(db < fP)
	if db < fP {
		aN = aN + 24
		c9 = db
		fN = mi
		goto du
	}
	goto s
dA:
	mk = *(*int32)(unsafe.Add(a, uint32(F+32)))
	m.StepsLeft = b - 1
	Fn4609(m, mk)
	a = m.M
	b = m.StepsLeft
	ml = *(*int32)(unsafe.Add(a, uint32(F+48)))
	m.StepsLeft = b - 1
	Fn4609(m, ml)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, F)
	a = m.M
	b = m.StepsLeft
	goto t
dk:
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	goto dl
aI:
	dc = c + 88
	fQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	fR = 0
	fS = base.B2i32(fQ == fR)
	if fS == fR {
		goto dE
	}
	fT = fS
dF:
	fU = c + 100
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = c + 92
	*(*int64)(unsafe.Add(a, uint32(fV))) = 0
	fW = fV
	fX = fU
	fY = dc
	fZ = fT
	goto aJ
dE:
	my = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn4609(m, fQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	fT = my
	goto dF
aL:
	mA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = mA | 3145728
	m.StepsLeft = b
	return aq
aN:
	f7 = t + 92
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = t + 88
	mC = *(*int32)(unsafe.Add(a, uint32(f9)))
	u = f7
	au = f8 + mC
	bB = base.B2i32(bA != -1)
	bC = f8
	X = f9
	goto aO
aP:
	if bB != 0 {
		G = bA
		bK = au
		dn = bB
		bL = bC
		goto a2
	}
	ga = t + 96
	mE = *(*int32)(unsafe.Add(a, uint32(ga)))
	bD = au + mE
	P = ga
	goto aQ
aR:
	m.StepsLeft = b - 1
	mG = Fn3602(m, au, bD, s)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		g = t
		h = bD
		i = u
		j = au
		k = P
		l = bC
		n = s
		o = X
		p = f
		q = O
		r = 7
		goto a
	}
	Y = mG
	goto aS
aT:
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	mJ = *(*int32)(unsafe.Add(a, uint32(X)))
	dd = gb
	bE = gb + mJ
	goto aU
aV:
	de = 0
	mL = m.G1
	if mL == 2 {
		goto dG
	}
	bG = bE
	df = Y
	gc = de
	gd = de
dH:
	mU = m.G1
	if mU == 2 {
		goto dI
	}
	ge = de
dJ:
	m1 = m.G1
	if m1 == 0 {
		goto dK
	}
	dg = gc
	dh = gd
dL:
	m4 = m.G1
	gf = 0
	if base.B2i32(m4 == gf)|base.B2i32(ge == gf) != 0 {
		goto dM
	}
	gg = bG
dN:
	m7 = m.G1
	if m7 == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nh = m.G1
	if nh == 1 {
		g = t
		h = Y
		i = u
		j = dd
		k = P
		l = bE
		n = s
		o = X
		p = f
		q = O
		r = 8
		goto a
	}
	av = gh
	goto aW
dG:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 16
	mP = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	mR = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = mQ
	df = mR
	gc = mT
	gd = mS
	goto dH
dP:
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = 0
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 4
	nd = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dg
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 16
	gh = 0
	goto u
dI:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	ge = m0
	goto dJ
dK:
	m2 = *(*int32)(unsafe.Add(a, _consts[16]))
	m3 = *(*int32)(unsafe.Add(a, _consts[17]))
	dg = m3
	dh = m2
	goto dL
dM:
	m.StepsLeft = b - 1
	m5 = Fn7521(m, dg, bG, df, dh)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		goto dP
	}
	gg = m5
	goto dN
dO:
	gh = gg
	goto u
aX:
	nj = *(*int32)(unsafe.Add(a, uint32(t+68)))
	bI = nj
	goto aY
aZ:
	nl = m.G1
	if nl == 2 {
		goto dQ
	}
	aO = av
	aP = bI
dR:
	ns = m.G1
	if ns == 2 {
		goto dS
	}
	di = 0
dT:
	nz = m.G1
	if aP != 0 {
		goto dU
	}
	gj = 1
dV:
	if gj != 0 {
		goto dW
	}
	bJ = aO
dX:
	nE = m.G1
	if nE == 0 {
		goto dY
	}
	dk = aP
dZ:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(di == 1) != 0 {
		goto d0
	}
	gn = bJ
d1:
	nJ = m.G1
	if nJ == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	nT = m.G1
	if nT == 1 {
		g = t
		h = Y
		i = u
		j = av
		k = P
		l = bI
		n = s
		o = X
		p = f
		q = O
		r = 9
		goto a
	}
	gt = dl
	goto a0
dQ:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 8
	np = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(gi)))
	nr = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	aO = nq
	aP = nr
	goto dR
v:
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = gr
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 4
	nP = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gp
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 8
	dl = 0
	goto g
dS:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	di = ny
	goto dT
dU:
	gj = nz
	goto dV
dW:
	nA = m.G1
	gk = 0
	if base.B2i32(nA == gk)|base.B2i32(di == gk) != 0 {
		goto d3
	}
	dj = aO
d4:
	nD = m.G1
	if nD == 0 {
		goto d5
	}
	bJ = dj
	goto dX
d3:
	gl = 0
	m.StepsLeft = b - 1
	nB = Fn3591(m, aO, gl)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		gp = aO
		gq = aP
		gr = gl
		goto v
	}
	dj = nB
	goto d4
d5:
	dl = dj
	goto g
dY:
	nF = *(*int32)(unsafe.Add(a, uint32(aP+68)))
	dk = nF & 16777215
	goto dZ
d0:
	m.StepsLeft = b - 1
	nH = Fn3591(m, bJ, dk)
	a = m.M
	b = m.StepsLeft
	gm = 1
	nI = m.G1
	if nI == gm {
		gp = bJ
		gq = dk
		gr = gm
		goto v
	}
	gn = nH
	goto d1
d2:
	dl = gn
	goto g
a1:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = dm + Y
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = gu - Y
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ
	if Y == gu {
		goto w
	}
	nV = *(*int32)(unsafe.Add(a, uint32(t+100)))
	gv = base.I32_div_s(nV, int32(2))
	nW = base.B2i32(aw <= gv)
	if aw <= gv {
		ax = nW
		R = 3145728
		v = av
		Z = P
		aa = dm
		ab = aw
		ac = aQ
		goto b
	}
	if aQ == 0 {
		goto w
	}
	gw = *(*int32)(unsafe.Add(a, uint32(t+88)))
	base.MemoryCopy(m, gw, aw+gw, aQ)
w:
	gx = t + 92
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	ax = gx
	R = 3145728
	v = av
	Z = P
	aa = dm
	ab = aw
	ac = aQ
	goto b
a3:
	do = 0
	nY = m.G1
	if nY == 2 {
		goto d6
	}
	bN = bK
	dp = G
	gy = do
	gz = do
d7:
	n7 = m.G1
	if n7 == 2 {
		goto d8
	}
	gA = do
d9:
	oe = m.G1
	if oe == 0 {
		goto ea
	}
	dq = gy
	dr = gz
eb:
	oh = m.G1
	gB = 0
	if base.B2i32(oh == gB)|base.B2i32(gA == gB) != 0 {
		goto ec
	}
	gC = bN
ed:
	ok = m.G1
	if ok == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ou = m.G1
	if ou == 1 {
		g = t
		h = G
		i = u
		j = bK
		k = dn
		l = bL
		n = s
		o = X
		p = f
		q = O
		r = 10
		goto a
	}
	Q = gD
	goto a4
d6:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 16
	n2 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	n4 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = n3
	dp = n4
	gy = n6
	gz = n5
	goto d7
ef:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = 0
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dq
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 16
	gD = 0
	goto x
d8:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 4
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	gA = od
	goto d9
ea:
	of = *(*int32)(unsafe.Add(a, _consts[16]))
	og = *(*int32)(unsafe.Add(a, _consts[17]))
	dq = og
	dr = of
	goto eb
ec:
	m.StepsLeft = b - 1
	oi = Fn7521(m, dq, bN, dp, dr)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		goto ef
	}
	gC = oi
	goto ed
ee:
	gD = gC
	goto x
a5:
	ow = *(*int32)(unsafe.Add(a, uint32(t+68)))
	bP = ow
	goto a6
a7:
	oy = m.G1
	if oy == 2 {
		goto eg
	}
	aR = Q
	aS = bP
eh:
	oF = m.G1
	if oF == 2 {
		goto ei
	}
	ds = 0
ej:
	oM = m.G1
	if aS != 0 {
		goto ek
	}
	gF = 1
el:
	if gF != 0 {
		goto em
	}
	bQ = aR
en:
	oR = m.G1
	if oR == 0 {
		goto eo
	}
	du = aS
ep:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(ds == 1) != 0 {
		goto eq
	}
	gJ = bQ
er:
	oW = m.G1
	if oW == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o6 = m.G1
	if o6 == 1 {
		g = t
		h = G
		i = u
		j = Q
		k = bP
		l = bL
		n = s
		o = X
		p = f
		q = O
		r = 11
		goto a
	}
	gO = dv
	goto a8
eg:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 8
	oC = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(gE)))
	oE = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	aR = oD
	aS = oE
	goto eh
y:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = gM
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 8
	dv = 0
	goto h
ei:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 4
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	ds = oL
	goto ej
ek:
	gF = oM
	goto el
em:
	oN = m.G1
	gG = 0
	if base.B2i32(oN == gG)|base.B2i32(ds == gG) != 0 {
		goto et
	}
	dt = aR
eu:
	oQ = m.G1
	if oQ == 0 {
		goto ev
	}
	bQ = dt
	goto en
et:
	gH = 0
	m.StepsLeft = b - 1
	oO = Fn3591(m, aR, gH)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		gK = aR
		gL = aS
		gM = gH
		goto y
	}
	dt = oO
	goto eu
ev:
	dv = dt
	goto h
eo:
	oS = *(*int32)(unsafe.Add(a, uint32(aS+68)))
	du = oS & 16777215
	goto ep
eq:
	m.StepsLeft = b - 1
	oU = Fn3591(m, bQ, du)
	a = m.M
	b = m.StepsLeft
	gI = 1
	oV = m.G1
	if oV == gI {
		gK = bQ
		gL = du
		gM = gI
		goto y
	}
	gJ = oU
	goto er
es:
	dv = gJ
	goto h
a9:
	o8 = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = o8 + G
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	aT = t + 96
	gP = *(*int32)(unsafe.Add(a, uint32(aT)))
	ah = gP - G
	*(*int32)(unsafe.Add(a, uint32(aT))) = ah
	if G == gP {
		dw = aT
		goto z
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(t+100)))
	pa = base.I32_div_s(o9, int32(2))
	if ag <= pa {
		aU = aT
		goto ew
	}
	if ah == 0 {
		dw = aT
		goto z
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(t+88)))
	gR = ag + gQ
	base.MemoryCopy(m, gQ, gR, ah)
	dw = gR
z:
	*(*int32)(unsafe.Add(a, uint32(t+92))) = 0
	aU = dw
ew:
	dx = 2097152
	pb = base.B2i32(G != 1)
	if G != 1 {
		ax = pb
		R = dx
		v = Q
		Z = ah
		aa = aU
		ab = s
		ac = ag
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	pc = base.B2i32(gS != 1)
	if gS != 1 {
		ax = pc
		R = dx
		v = Q
		Z = ah
		aa = aU
		ab = s
		ac = ag
		goto b
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(s+71))))
	gT = pd & 1
	if gT != 0 {
		ax = gT
		R = dx
		v = Q
		Z = ah
		aa = aU
		ab = s
		ac = ag
		goto b
	}
	gU = Q + 16
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if pe&32 != 0 {
		goto ex
	}
	gV = gU
ey:
	gW = int32(*(*int8)(unsafe.Add(a, uint32(gV))))
	pg = base.B2i32(gW < 0)
	if gW < 0 {
		goto ez
	}
	gX = 1048576
eA:
	gY = pg
	gZ = gX
	g0 = ah
	g1 = aU
	g2 = ag
	goto ba
ex:
	pf = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = pf
	goto ey
ez:
	gX = 2097152
	goto eA
bb:
	g3 = t + 68
	pi = *(*int32)(unsafe.Add(a, uint32(g3)))
	bR = g3
	aV = pi
	goto bc
bd:
	g4 = pj
	goto be
bf:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(e == 12) != 0 {
		goto eB
	}
	he = aV
eC:
	bV = he
	goto bg
eB:
	dy = 0
	pl = m.G1
	if pl == 2 {
		goto eD
	}
	g6 = dy
	g7 = dy
eE:
	ps = m.G1
	if ps == 2 {
		goto eF
	}
	g8 = dy
eG:
	pz = m.G1
	if pz == 0 {
		goto eH
	}
	bS = g7
eI:
	pB = m.G1
	if pB == 0 {
		goto eJ
	}
	dB = g6
	bT = bS
eK:
	pE = m.G1
	ha = 0
	if base.B2i32(pE == ha)|base.B2i32(g8 == ha) != 0 {
		goto eL
	}
	dC = dB
eM:
	pH = m.G1
	if pH == 0 {
		goto eN
	}
	hc = bT
eO:
	bU = hc
i:
	pK = m.G1
	if pK == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pU = m.G1
	if pU == 1 {
		g = bR
		h = aV
		i = R
		j = v
		k = Z
		l = aa
		n = ab
		o = ac
		p = f
		q = O
		r = 12
		goto a
	}
	he = dD
	goto eC
eD:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 8
	pp = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = *(*int32)(unsafe.Add(a, uint32(g5)))
	pr = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g6 = pr
	g7 = pq
	goto eE
eQ:
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = 0
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 4
	pQ = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = bT
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = dB
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 8
	dD = 0
	goto j
eF:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	g8 = py
	goto eG
eH:
	pA = *(*int32)(unsafe.Add(a, _consts[39]))
	bS = pA
	goto eI
eJ:
	if bS != 0 {
		bU = bS
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, _consts[40]))
	if !(0 <= dz) {
		dB = dz
		bT = 0
		goto eK
	}
	g9 = dz & 16777215
	pC = *(*int32)(unsafe.Add(a, _consts[41]))
	if g9 < pC {
		goto eR
	}
	dA = 0
eS:
	*(*int32)(unsafe.Add(a, _consts[39])) = dA
	dD = dA
	goto j
eR:
	pD = *(*int32)(unsafe.Add(a, uint32(g9<<4)+uint32(_consts[42])))
	dA = pD
	goto eS
eL:
	m.StepsLeft = b - 1
	pF = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		goto eQ
	}
	dC = pF
	goto eM
eN:
	if dC < 0 {
		bU = bT
		goto i
	}
	hb = dC & 16777215
	pI = *(*int32)(unsafe.Add(a, _consts[41]))
	if pI <= hb {
		bU = 0
		goto i
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(hb<<4)+uint32(_consts[42])))
	hc = pJ
	goto eO
eP:
	dD = bU
	goto j
bh:
	pW = m.G1
	if pW == 2 {
		goto eT
	}
	aW = v
	aX = bV
eU:
	p3 = m.G1
	if p3 == 2 {
		goto eV
	}
	dE = 0
eW:
	qa = m.G1
	if aX != 0 {
		goto eX
	}
	hg = 1
eY:
	if hg != 0 {
		goto eZ
	}
	bW = aW
e0:
	qf = m.G1
	if qf == 0 {
		goto e1
	}
	dG = aX
e2:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(dE == 1) != 0 {
		goto e3
	}
	hk = bW
e4:
	qk = m.G1
	if qk == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	qu = m.G1
	if qu == 1 {
		g = bR
		h = bV
		i = R
		j = v
		k = Z
		l = aa
		n = ab
		o = ac
		p = f
		q = O
		r = 13
		goto a
	}
	hp = dH
	goto bi
eT:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 8
	p0 = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(hf)))
	p2 = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	aW = p1
	aX = p2
	goto eU
A:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = hn
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hl
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = hm
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 8
	dH = 0
	goto k
eV:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	dE = p9
	goto eW
eX:
	hg = qa
	goto eY
eZ:
	qb = m.G1
	hh = 0
	if base.B2i32(qb == hh)|base.B2i32(dE == hh) != 0 {
		goto e6
	}
	dF = aW
e7:
	qe = m.G1
	if qe == 0 {
		goto e8
	}
	bW = dF
	goto e0
e6:
	hi = 0
	m.StepsLeft = b - 1
	qc = Fn3591(m, aW, hi)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		hl = aW
		hm = aX
		hn = hi
		goto A
	}
	dF = qc
	goto e7
e8:
	dH = dF
	goto k
e1:
	qg = *(*int32)(unsafe.Add(a, uint32(aX+68)))
	dG = qg & 16777215
	goto e2
e3:
	m.StepsLeft = b - 1
	qi = Fn3591(m, bW, dG)
	a = m.M
	b = m.StepsLeft
	hj = 1
	qj = m.G1
	if qj == hj {
		hl = bW
		hm = dG
		hn = hj
		goto A
	}
	hk = qi
	goto e4
e5:
	dH = hk
	goto k
bj:
	qw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R | qw&-3145729
	m.StepsLeft = b
	return v
bl:
	m.StepsLeft = b - 1
	qy = Fn5028(m, d)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		g = d
		h = S
		i = dI
		j = aY
		k = aZ
		l = a0
		n = a1
		o = H
		p = f
		q = x
		r = 14
		goto a
	}
	dJ = qy
	goto bm
bn:
	if !(dJ < 0) {
		qB = *(*int32)(unsafe.Add(a, uint32(S+12)))
		bX = base.B2i32(qB != 1)
		goto bo
	}
	m.StepsLeft = b
	return 2
bp:
	if bX != 0 {
		b4 = bX
		b5 = aY
		b6 = aZ
		ai = a0
		goto c
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	hq = qD & 1
	if hq != 0 {
		b4 = hq
		b5 = aY
		b6 = aZ
		ai = a0
		goto c
	}
	dK = d + 52
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	qE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	dM = dL + qE
	hr = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	hs = base.B2i32(hr < 0)
	if hr < 0 {
		b4 = dK
		b5 = dM
		b6 = hs
		ai = dL
		goto c
	}
	a2 = dK
	bY = dM
	bZ = hs
	b0 = dL
	goto bq
br:
	dN = 0
	qG = m.G1
	if qG == 2 {
		goto e9
	}
	b2 = bY
	dO = 1
	ht = dN
	hu = dN
fa:
	qP = m.G1
	if qP == 2 {
		goto fb
	}
	hv = dN
fc:
	qW = m.G1
	if qW == 0 {
		goto fd
	}
	dP = ht
	dQ = hu
fe:
	qZ = m.G1
	hw = 0
	if base.B2i32(qZ == hw)|base.B2i32(hv == hw) != 0 {
		goto ff
	}
	hx = b2
fg:
	q2 = m.G1
	if q2 == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rc = m.G1
	if rc == 1 {
		g = d
		h = S
		i = a2
		j = bY
		k = bZ
		l = b0
		n = a1
		o = H
		p = f
		q = x
		r = 15
		goto a
	}
	dR = hy
	goto bs
e9:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 16
	qK = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(b1)))
	qM = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	qO = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = qL
	dO = qM
	ht = qO
	hu = qN
	goto fa
fi:
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = 0
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 4
	q8 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = dP
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 16
	hy = 0
	goto B
fb:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	hv = qV
	goto fc
fd:
	qX = *(*int32)(unsafe.Add(a, _consts[16]))
	qY = *(*int32)(unsafe.Add(a, _consts[17]))
	dP = qY
	dQ = qX
	goto fe
ff:
	m.StepsLeft = b - 1
	q0 = Fn7521(m, dP, b2, dO, dQ)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		goto fi
	}
	hx = q0
	goto fg
fh:
	hy = hx
	goto B
bt:
	re = *(*int32)(unsafe.Add(a, uint32(a2)))
	hz = 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = re + hz
	dS = d + 56
	rf = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = rf - hz
	cy = dS
	I = dR
	ay = bZ
	az = b0
	aA = a1
	aB = H
	aC = f
	aD = x
	al = 1048576
	goto d
bu:
	hA = *(*int32)(unsafe.Add(a, uint32(d+52)))
	rh = *(*int32)(unsafe.Add(a, uint32(d+48)))
	hB = hA + rh
	hC = d + 56
	ri = *(*int32)(unsafe.Add(a, uint32(hC)))
	b7 = hB + ri
	aj = hB
	dT = hA
	ad = hC
	goto bv
bw:
	m.StepsLeft = b - 1
	rk = Fn3603(m, aj, b7, S)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		g = d
		h = S
		i = b7
		j = aj
		k = dT
		l = ai
		n = ad
		o = H
		p = f
		q = x
		r = 16
		goto a
	}
	w = rk
	goto bx
by:
	a3 = dT
	goto bz
bA:
	if a3 != 0 {
		T = S
		cc = aj
		d0 = a3
		d1 = ai
		goto bF
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ad)))
	ro = base.B2i32(hD < w)
	if hD < w {
		ea = ro
		eb = w
		cn = aj
		co = a3
		cp = ai
		cq = ad
		cr = H
		cs = f
		ct = x
		goto o
	}
	hE = d + 52
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	rp = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a4 = hE
	a5 = hF + rp
	b8 = hF
	goto bB
bC:
	dU = 0
	rr = m.G1
	if rr == 2 {
		goto fj
	}
	ca = a5
	dV = w
	hG = dU
	hH = dU
fk:
	rA = m.G1
	if rA == 2 {
		goto fl
	}
	hI = dU
fm:
	rH = m.G1
	if rH == 0 {
		goto fn
	}
	dW = hG
	dX = hH
fo:
	rK = m.G1
	hJ = 0
	if base.B2i32(rK == hJ)|base.B2i32(hI == hJ) != 0 {
		goto fp
	}
	hK = ca
fq:
	rN = m.G1
	if rN == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	rX = m.G1
	if rX == 1 {
		g = d
		h = a4
		i = w
		j = aj
		k = a5
		l = b8
		n = ad
		o = H
		p = f
		q = x
		r = 17
		goto a
	}
	dY = hL
	goto bD
fj:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 16
	rv = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(b9)))
	rx = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = rw
	dV = rx
	hG = rz
	hH = ry
	goto fk
fs:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = 0
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dW
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 16
	hL = 0
	goto C
fl:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	hI = rG
	goto fm
fn:
	rI = *(*int32)(unsafe.Add(a, _consts[16]))
	rJ = *(*int32)(unsafe.Add(a, _consts[17]))
	dW = rJ
	dX = rI
	goto fo
fp:
	m.StepsLeft = b - 1
	rL = Fn7521(m, dW, ca, dV, dX)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		goto fs
	}
	hK = rL
	goto fq
fr:
	hL = hK
	goto C
bE:
	rZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = rZ + w
	dZ = d + 56
	r0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r0 - w
	cy = dZ
	I = dY
	ay = a5
	az = b8
	aA = ad
	aB = H
	aC = f
	aD = x
	al = 2097152
	goto d
bG:
	r2 = base.B2i32(-2 < w)
	if -2 < w {
		ea = T
		eb = r2
		cn = cc
		co = d0
		cp = d1
		cq = ad
		cr = H
		cs = f
		ct = x
		goto o
	}
	hM = d + 56
	r3 = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = d + 48
	r4 = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = d + 52
	r5 = *(*int32)(unsafe.Add(a, uint32(hO)))
	cd = r4 + r5
	ce = r3
	U = hN
	y = hO
	z = hM
	goto bH
bI:
	d2 = 0
	r7 = m.G1
	if r7 == 2 {
		goto ft
	}
	cg = cd
	d3 = ce
	hP = d2
	hQ = d2
fu:
	sg = m.G1
	if sg == 2 {
		goto fv
	}
	hR = d2
fw:
	sn = m.G1
	if sn == 0 {
		goto fx
	}
	d4 = hP
	d5 = hQ
fy:
	sq = m.G1
	hS = 0
	if base.B2i32(sq == hS)|base.B2i32(hR == hS) != 0 {
		goto fz
	}
	hT = cg
fA:
	st = m.G1
	if st == 0 {
		goto fB
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sD = m.G1
	if sD == 1 {
		g = d
		h = T
		i = cd
		j = cc
		k = ce
		l = U
		n = y
		o = z
		p = f
		q = x
		r = 18
		goto a
	}
	A = hU
	goto bJ
ft:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 16
	sb = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(sb)))
	sc = *(*int32)(unsafe.Add(a, uint32(cf)))
	sd = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	se = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	sf = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = sc
	d3 = sd
	hP = sf
	hQ = se
	goto fu
fC:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = 0
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = d4
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 16
	hU = 0
	goto D
fv:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 4
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	hR = sm
	goto fw
fx:
	so = *(*int32)(unsafe.Add(a, _consts[16]))
	sp = *(*int32)(unsafe.Add(a, _consts[17]))
	d4 = sp
	d5 = so
	goto fy
fz:
	m.StepsLeft = b - 1
	sr = Fn7521(m, d4, cg, d3, d5)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		goto fC
	}
	hT = sr
	goto fA
fB:
	hU = hT
	goto D
bK:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	V = A + 16
	ae = A + 12
	goto bL
bN:
	m.StepsLeft = b - 1
	sG = Fn5028(m, d)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		g = d
		h = T
		i = d6
		j = A
		k = V
		l = U
		n = y
		o = z
		p = ci
		q = ae
		r = 19
		goto a
	}
	cj = sG
	goto bO
bP:
	sJ = base.B2i32(cj == -1)
	if cj == -1 {
		id = T
		ie = sJ
		ig = A
		ih = V
		ii = U
		ij = y
		ik = z
		il = ci
		im = ae
		goto b6
	}
	hV = *(*int32)(unsafe.Add(a, uint32(y)))
	sK = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = hV + sK
	d7 = hV
	goto bQ
bR:
	hW = 1
	m.StepsLeft = b - 1
	sM = Fn7559(m, A, ck, hW)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == hW {
		g = d
		h = T
		i = ck
		j = A
		k = V
		l = U
		n = y
		o = z
		p = d7
		q = ae
		r = 20
		goto a
	}
	hX = sM
	goto bS
bT:
	sP = *(*int32)(unsafe.Add(a, uint32(y)))
	hY = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = sP + hY
	sQ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = sQ - hY
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if sR&32 != 0 {
		goto fD
	}
	d8 = V
fE:
	sT = *(*int32)(unsafe.Add(a, uint32(ae)))
	cl = d8
	cm = sT + d8
	goto bU
fD:
	sS = *(*int32)(unsafe.Add(a, uint32(V)))
	d8 = sS
	goto fE
bV:
	m.StepsLeft = b - 1
	sV = Fn3603(m, cl, cm, T)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		g = d
		h = T
		i = cl
		j = A
		k = V
		l = U
		n = y
		o = z
		p = cm
		q = ae
		r = 21
		goto a
	}
	ak = sV
	goto bW
bX:
	hZ = base.B2i32(ak < -1)
	if ak < -1 {
		d6 = ak
		ci = hZ
		goto bM
	}
	d9 = hZ
	goto bY
bZ:
	sZ = base.B2i32(0 < ak)
	if 0 < ak {
		goto fF
	}
	h0 = 3145728
fG:
	cy = sZ
	I = A
	ay = V
	az = U
	aA = y
	aB = z
	aC = d9
	aD = ae
	al = h0
	goto d
fF:
	h0 = 2097152
	goto fG
b0:
	s1 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	h1 = d + 52
	s2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	a6 = h1
	cu = s1 + s2
	goto b1
b2:
	ec = 0
	s4 = m.G1
	if s4 == 2 {
		goto fH
	}
	cw = cu
	ed = 1
	h2 = ec
	h3 = ec
fI:
	td = m.G1
	if td == 2 {
		goto fJ
	}
	h4 = ec
fK:
	tk = m.G1
	if tk == 0 {
		goto fL
	}
	ee = h2
	ef = h3
fM:
	tn = m.G1
	h5 = 0
	if base.B2i32(tn == h5)|base.B2i32(h4 == h5) != 0 {
		goto fN
	}
	h6 = cw
fO:
	tq = m.G1
	if tq == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tA = m.G1
	if tA == 1 {
		g = d
		h = a6
		i = cu
		j = cn
		k = co
		l = cp
		n = cq
		o = cr
		p = cs
		q = ct
		r = 22
		goto a
	}
	h8 = h7
	goto b3
fH:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 16
	s8 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	ta = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cw = s9
	ed = ta
	h2 = tc
	h3 = tb
	goto fI
fQ:
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = 0
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 4
	tw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = ee
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz + 16
	h7 = 0
	goto E
fJ:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 4
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	h4 = tj
	goto fK
fL:
	tl = *(*int32)(unsafe.Add(a, _consts[16]))
	tm = *(*int32)(unsafe.Add(a, _consts[17]))
	ee = tm
	ef = tl
	goto fM
fN:
	m.StepsLeft = b - 1
	to = Fn7521(m, ee, cw, ed, ef)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		goto fQ
	}
	h6 = to
	goto fO
fP:
	h7 = h6
	goto E
b4:
	tC = *(*int32)(unsafe.Add(a, uint32(a6)))
	h9 = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = tC + h9
	eg = d + 56
	tD = *(*int32)(unsafe.Add(a, uint32(eg)))
	ia = tD - h9
	*(*int32)(unsafe.Add(a, uint32(eg))) = ia
	ib = eg
	ic = ia
	goto b5
b7:
	in = ie
	goto b8
b9:
	io = d + 68
	tG = *(*int32)(unsafe.Add(a, uint32(io)))
	cz = io
	a7 = tG
	goto ca
cb:
	ip = tH
	goto cc
cd:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(e == 23) != 0 {
		goto fR
	}
	iz = a7
fS:
	cD = iz
	goto ce
fR:
	eh = 0
	tJ = m.G1
	if tJ == 2 {
		goto fT
	}
	ir = eh
	is = eh
fU:
	tQ = m.G1
	if tQ == 2 {
		goto fV
	}
	it = eh
fW:
	tX = m.G1
	if tX == 0 {
		goto fX
	}
	cA = is
fY:
	tZ = m.G1
	if tZ == 0 {
		goto fZ
	}
	ek = ir
	cB = cA
f0:
	t2 = m.G1
	iv = 0
	if base.B2i32(t2 == iv)|base.B2i32(it == iv) != 0 {
		goto f1
	}
	el = ek
f2:
	t5 = m.G1
	if t5 == 0 {
		goto f3
	}
	ix = cB
f4:
	cC = ix
l:
	t8 = m.G1
	if t8 == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ui = m.G1
	if ui == 1 {
		g = cz
		h = a7
		i = al
		j = I
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = 23
		goto a
	}
	iz = em
	goto fS
fT:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 8
	tN = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(iq)))
	tP = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	ir = tP
	is = tO
	goto fU
f6:
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = 0
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + 4
	ue = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = cB
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = ek
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + 8
	em = 0
	goto m
fV:
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT - 4
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	it = tW
	goto fW
fX:
	tY = *(*int32)(unsafe.Add(a, _consts[39]))
	cA = tY
	goto fY
fZ:
	if cA != 0 {
		cC = cA
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, _consts[40]))
	if !(0 <= ei) {
		ek = ei
		cB = 0
		goto f0
	}
	iu = ei & 16777215
	t0 = *(*int32)(unsafe.Add(a, _consts[41]))
	if iu < t0 {
		goto f7
	}
	ej = 0
f8:
	*(*int32)(unsafe.Add(a, _consts[39])) = ej
	em = ej
	goto m
f7:
	t1 = *(*int32)(unsafe.Add(a, uint32(iu<<4)+uint32(_consts[42])))
	ej = t1
	goto f8
f1:
	m.StepsLeft = b - 1
	t3 = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		goto f6
	}
	el = t3
	goto f2
f3:
	if el < 0 {
		cC = cB
		goto l
	}
	iw = el & 16777215
	t6 = *(*int32)(unsafe.Add(a, _consts[41]))
	if t6 <= iw {
		cC = 0
		goto l
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(iw<<4)+uint32(_consts[42])))
	ix = t7
	goto f4
f5:
	em = cC
	goto m
cf:
	uk = m.G1
	if uk == 2 {
		goto f9
	}
	a8 = I
	a9 = cD
ga:
	ur = m.G1
	if ur == 2 {
		goto gb
	}
	en = 0
gc:
	uy = m.G1
	if a9 != 0 {
		goto gd
	}
	iB = 1
ge:
	if iB != 0 {
		goto gf
	}
	cE = a8
gg:
	uD = m.G1
	if uD == 0 {
		goto gh
	}
	ep = a9
gi:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(en == 1) != 0 {
		goto gj
	}
	iF = cE
gk:
	uI = m.G1
	if uI == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	uS = m.G1
	if uS == 1 {
		g = cz
		h = cD
		i = al
		j = I
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = 24
		goto a
	}
	iK = eq
	goto cg
f9:
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un - 8
	uo = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(uo)))
	up = *(*int32)(unsafe.Add(a, uint32(iA)))
	uq = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	a8 = up
	a9 = uq
	goto ga
F:
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = iI
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN + 4
	uO = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iG
	*(*int32)(unsafe.Add(a, uint32(iJ)+4)) = iH
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR + 8
	eq = 0
	goto n
gb:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 4
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	en = ux
	goto gc
gd:
	iB = uy
	goto ge
gf:
	uz = m.G1
	iC = 0
	if base.B2i32(uz == iC)|base.B2i32(en == iC) != 0 {
		goto gm
	}
	eo = a8
gn:
	uC = m.G1
	if uC == 0 {
		goto gp
	}
	cE = eo
	goto gg
gm:
	iD = 0
	m.StepsLeft = b - 1
	uA = Fn3591(m, a8, iD)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		iG = a8
		iH = a9
		iI = iD
		goto F
	}
	eo = uA
	goto gn
gp:
	eq = eo
	goto n
gh:
	uE = *(*int32)(unsafe.Add(a, uint32(a9+68)))
	ep = uE & 16777215
	goto gi
gj:
	m.StepsLeft = b - 1
	uG = Fn3591(m, cE, ep)
	a = m.M
	b = m.StepsLeft
	iE = 1
	uH = m.G1
	if uH == iE {
		iG = cE
		iH = ep
		iI = iE
		goto F
	}
	iF = uG
	goto gk
gl:
	eq = iF
	goto n
ch:
	uU = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = al | uU&-3145729
	m.StepsLeft = b
	return I
cj:
	uW = *(*int32)(unsafe.Add(a, _consts[43]))
	cF = uW
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn3987(m, cF, 16827664, 0)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		g = cF
		h = er
		i = es
		j = et
		k = eu
		l = ev
		n = ew
		o = ex
		p = ey
		q = ez
		r = 25
		goto a
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	u1 = m.G1
	if u1 == 2 {
		goto gq
	}
	eB = eA
gr:
	u8 = m.G1
	u9 = m.G1
	if u9 == 2 {
		goto gs
	}
	iV = 0
gt:
	if base.B2i32(u8 == 0)|base.B2i32(iV == 0) != 0 {
		goto gu
	}
gv:
	vh = m.G1
	if vh == 0 {
		goto gw
	}
gx:
	vs = m.G1
	if vs == 1 {
		g = iM
		h = eA
		i = iN
		j = iO
		k = iP
		l = iQ
		n = iR
		o = iS
		p = iT
		q = iU
		r = 26
		goto a
	}
	goto cq
gq:
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 - 4
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	eB = u7
	goto gr
gy:
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = 0
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	iW = 4
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm + iW
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = eB
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + iW
	goto gx
gs:
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(va))) = vc - 4
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	iV = vf
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn4128(m, eB, 6, 10)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		goto gy
	}
	goto gv
gw:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	el = Fn5539(m, d, t, aJ, cw, u)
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
	es = Fn5411(m, d, aK, aL, 23, bH, aM)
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
	ez = Fn5412(m, aN, 36)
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
	eH = Fn5539(m, d, N, aO, G, 0)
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
	eN = Fn5411(m, d, aQ, aS, 23, cL, aP)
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
	eU = Fn5412(m, aU, 36)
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
	e2 = Fn5411(m, d, a1, aY, 23, cX, aZ)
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
	e9 = Fn5411(m, d, a7, a4, 23, c4, a5)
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
	ff = Fn5415(m, d, R, S, c9)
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
	fk = Fn5411(m, d, ba, a8, 23, db, a9)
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
	fp = Fn5515(m, d, bb, bc, df, bd, be)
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
	ft = Fn5515(m, d, bf, bg, 0, bh, bi)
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
	fy = Fn5415(m, d, bl, C, 0)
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
	fL = Fn5411(m, d, V, au, 23, dr, bp)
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
	fR = Fn5411(m, d, V, br, 23, dw, bs)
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
	Fn5514(m, d, W, az, 0, aA)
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
	f6 = Fn5411(m, d, bB, bD, 15, dI, bC)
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
	gd = Fn5411(m, d, bF, cj, 23, dN, c)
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
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, g2, g3, g4, g5, g6, y, g7, g8, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, b, am, C, S, ew, cZ, c0 int32
	var c1, c2, c3, c4, ex, I, J, K, L, N, O, hp, hq, hr, hs, ht int32
	var hu, hv, e, hw, hx, ey, bK, an, hy, bL, ez, c5, hz, hA, eA, eB int32
	var eC, hB, bi, aK, c6, ay, bM, aL, aM, hC, eD, bN, hD, eE, hE, hF int32
	var hG, hH, hI, c7, hJ, hK, hL, bO, c8, c9, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, eF, eG, hU, hV, eH, hW, hX, hY, hZ, h0, h1, h2, da, h3 int32
	var h4, h5, eI, h6, db, h7, h8, eJ, dc, bj, h9, dd, ia, eK, bP, ib int32
	var eL, eM, ic, bQ, bR, bS, de, id, ie, ig, ih, ii, ij, df, ik, il int32
	var im, bT, dg, dh, in, io, ip, iq, ir, is, it, iu, eN, eO, iv, iw int32
	var eP, ix, iy, iz, iA, iB, iC, iD, di, iE, iF, iG, eQ, eR, iH, dj int32
	var iI, dk, dl, dm, ao, ap, aq, ar, iJ, eS, eT, bU, az, aN, iK, eU int32
	var iL, bV, iM, eV, iN, eW, iO, dn, eX, eY, iP, iQ, iR, eZ, e0, bW int32
	var bk, bX, bY, iS, e1, iT, bZ, b0, iU, iV, iW, iX, iY, iZ, do, i0 int32
	var i1, i2, b1, dp, dq, i3, i4, i5, i6, i7, i8, i9, ja, e2, e3, jb int32
	var jc, e4, jd, je, jf, jg, jh, ji, jj, dr, jk, jl, jm, e5, jn, ds int32
	var jo, e6, e7, jp, dt, jq, du, e8, e9, fa, fb, fc, fd, as, aO, at int32
	var dv, aP, dw, fe, b2, ff, jr, fg, dx, b3, js, dy, fh, fi, jt, ju int32
	var jv, fj, fk, b4, bl, b5, b6, jw, fl, jx, b7, b8, jy, jz, jA, jB int32
	var jC, jD, dz, jE, jF, jG, b9, dA, dB, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, fm, fn, jP, jQ, fo, jR, jS, jT, jU, jV, jW, jX, dC, jY, jZ int32
	var j0, fp, j1, dD, j2, fq, fr, j3, fs, j4, aA, W, bm, aQ, j5, ca int32
	var j6, cb, j7, ft, j8, j9, fu, ka, cc, cd, dE, kb, fv, kc, ce, cf int32
	var kd, ke, kf, kg, kh, ki, dF, kj, kk, kl, cg, dG, dH, km, kn, ko int32
	var kp, kq, kr, ks, kt, fw, fx, ku, kv, fy, kw, kx, ky, kz, kA, kB int32
	var kC, dI, kD, kE, kF, fz, kG, dJ, kH, fA, fB, kI, fC, dK, kJ, fD int32
	var fE, fF, dL, bn, bo, bp, kK, fG, dM, kL, kM, kN, fH, kO, ch, ci int32
	var fI, fJ, fK, fL, kP, X, Y, dN, bq, br, Z, bs, aa, ab, kQ, kR int32
	var dO, kS, fM, fN, dP, kT, fO, kU, kV, cj, kW, fP, fQ, fR, fS, fT int32
	var fU, fV, aB, au, fW, kX, av, fX, kY, dQ, kZ, fY, fZ, bt, bu, ck int32
	var bv, cl, cm, cn, co, cp, k0, cq, k1, k2, k3, dR, k4, k5, dS, dT int32
	var dU, cr, dV, dW, dX, dY, dZ, d0, k6, f0, f1, P, A, D, cs, aC int32
	var V, bw, aR, aS, aT, k7, ct, k8, cu, k9, aD, aE, f2, cv, d1, d2 int32
	var d3, f3, f4, f5, G, f6, E, F, H, Q, R, cw, aw, cx, ac, aF int32
	var aU, ad, la, lb, cy, lc, f7, ld, cz, f8, le, f9, lf, cA, cB, lg int32
	var lh, li, lj, lk, ll, d4, lm, ln, lo, cC, d5, d6, lp, lq, lr, ls int32
	var lt, lu, lv, lw, ga, gb, lx, ly, gc, lz, lA, lB, lC, lD, lE, lF int32
	var d7, lG, lH, lI, gd, lJ, d8, lK, cD, bx, lL, lM, lN, cE, lO, lP int32
	var d9, aV, cF, ge, by, bz, lQ, cG, bA, ea, cH, cI, eb, bB, cJ, aG int32
	var aW, aX, aY, T, lR, lS, gf, gg, ec, aH, lT, lU, lV, gh, gi, ed int32
	var cK, lW, gj, lX, lY, lZ, l4, l5, ee, l6, l7, l8, aI, ef, gk, l9 int32
	var ma, mb, mc, md, me, mf, gl, mg, mh, aZ, gm, mi, gn, mj, cL, mk int32
	var gp, ml, mm, mn, mo, mp, mq, mr, ms, eg, mt, mu, mv, mw, mx, gq int32
	var gr, cM, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, my int32
	var mz, bC, gs, mA, gt, eh, mB, mC, mD, mE, mF, ei, mG, mH, mI, bD int32
	var gu, gv, mJ, mK, mL, mM, mN, mO, mP, gw, mQ, ej, gx, gy, mR, mS int32
	var gz, gA, ek, gB, cN, el, mT, gC, mU, cO, em, mV, gD, gE, mW, mX int32
	var gF, mY, mZ, m0, m1, m2, m3, m4, en, m5, m6, m7, m8, m9, eo, na int32
	var nb, nc, nd, ne, cP, nf, ng, nh, ni, U, gG, gH, cQ, nj, nk, nl int32
	var nm, nn, no, np, gI, nq, gJ, nr, cR, ep, ns, nt, gK, nu, cS, nv int32
	var gL, nw, nx, gM, ny, nz, gN, cT, gO, nA, eq, gP, nB, nC, gQ, cU int32
	var nD, nE, nF, nG, nH, nI, nJ, cV, nK, nL, nM, er, nN, gR, nO, d int32
	var bE, bF, bd, bG, be, bf, ae, af, ag, ah, ai, aj, ak, al, nP, nQ int32
	var gS, ax, aJ, bg, nR, nS, gT, nT, gU, gV, gW, bH, bh, bI, bJ, gX int32
	var gY, nU, gZ, nV, nW, nX, nY, nZ, n0, n1, n2, n3, cW, es, cX, cY int32
	var n4, n5, n6, g0, g1, et, n7, eu, ev, n8, n9, oa, ob, oc, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var od, oe, of, og, oh, oi, z, oj, ok, ol int32
	B = 0
	g2 = m.G1
	if g2 == 2 {
		goto z
	}
	b = l0
	am = l1
	C = l2
	S = l3
	ew = B
	cZ = B
	c0 = B
	c1 = B
	c2 = B
	c3 = B
	c4 = B
	ex = B
	I = B
	J = B
	K = B
	L = B
	N = B
	O = B
A:
	hp = m.G1
	if hp == 2 {
		goto B
	}
	e = B
C:
	hw = m.G1
	if hw == 0 {
		goto D
	}
	bK = ew
	an = ex
E:
	hy = m.G1
	if hy == 0 {
		goto F
	}
	bi = bK
	aK = cZ
	c6 = c0
	ay = c1
	bM = c2
	aL = c3
	aM = c4
G:
	hC = m.G1
	if hC == 0 {
		goto H
	}
	bN = c6
I:
	hD = m.G1
	eE = 0
	if base.B2i32(hD == eE)|base.B2i32(e == eE) != 0 {
		goto J
	}
	db = bi
K:
	h7 = m.G1
	if h7 == 0 {
		goto L
	}
	eJ = bN
M:
	dc = db
	bj = eJ
N:
	h9 = m.G1
	if h9 == 0 {
		goto O
	}
	bQ = dc
	bR = aK
	bS = bj
	de = bM
P:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	dj = bQ
R:
	iI = m.G1
	if iI == 0 {
		goto S
	}
T:
	dk = dj
	dl = bR
	dm = bS
	ao = ay
	ap = de
	aq = aL
	ar = aM
j:
	iJ = m.G1
	if iJ == 0 {
		goto U
	}
	bU = dk
	az = dl
	aN = dm
V:
	iK = m.G1
	if iK == 0 {
		goto W
	}
	bV = bU
X:
	iM = m.G1
	if iM == 0 {
		goto Y
	}
	bW = am
	bk = bV
	bX = az
	bY = aN
Z:
	iS = m.G1
	if iS == 0 {
		goto aa
	}
	bZ = bW
	b0 = bY
ab:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	ds = bZ
ad:
	jo = m.G1
	if jo == 0 {
		goto ae
	}
af:
	e6 = ds
	e7 = b0
ag:
	jp = m.G1
	if jp == 0 {
		goto ah
	}
	fa = e6
	fb = S
	fc = bk
	fd = e7
	as = ao
	aO = ap
	at = ar
ai:
	dv = fa
	aP = fb
	dw = fc
	fe = bX
	b2 = fd
	ff = aq
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jr = m.G1
	if jr == 0 {
		goto ak
	}
	dx = fe
	b3 = ff
al:
	js = m.G1
	if js == 0 {
		goto am
	}
	b4 = dv
	bl = dw
	b5 = dx
	b6 = b2
an:
	jw = m.G1
	if jw == 0 {
		goto ao
	}
	b7 = b4
	b8 = b6
ap:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	dD = b7
ar:
	j2 = m.G1
	if j2 == 0 {
		goto as
	}
at:
	fq = dD
	fr = b8
au:
	j3 = m.G1
	if j3 == 0 {
		goto av
	}
	aA = fq
	W = bl
	bm = b5
	aQ = fr
aw:
	j5 = m.G1
	if j5 == 0 {
		goto ax
	}
	ca = b3
ay:
	j6 = m.G1
	if j6 == 0 {
		goto az
	}
	cc = aP
	cd = bm
	dE = ca
aA:
	kb = m.G1
	if kb == 0 {
		goto aB
	}
	ce = cc
	cf = cd
aC:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(e == 4) != 0 {
		goto aD
	}
	dJ = ce
aE:
	kH = m.G1
	if kH == 0 {
		goto aF
	}
aG:
	fA = dJ
	fB = cf
aH:
	kI = m.G1
	if kI == 0 {
		goto aI
	}
	fD = fA
	fE = fB
	fF = aQ
aJ:
	dL = fD
	bn = fE
	bo = fF
	bp = dE
k:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	dM = dL
aL:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(e == 5) != 0 {
		goto aM
	}
	fH = dM
aN:
	kO = m.G1
	if kO == 0 {
		goto aO
	}
	fJ = fH
	fK = bn
	fL = bo
aP:
	kP = m.G1
	if kP == 0 {
		goto b
	}
	X = aA
	Y = fJ
	dN = W
	bq = fK
	br = fL
	Z = as
	bs = aO
	aa = bp
	ab = at
l:
	kQ = m.G1
	if kQ == 0 {
		goto aQ
	}
	dO = dN
aR:
	kS = m.G1
	if kS|dO == 0 {
		goto aS
	}
	dP = dO
aT:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(e == 6) != 0 {
		goto aU
	}
	cj = dP
aV:
	kW = m.G1
	if kW == 0 {
		goto aW
	}
	fS = bq
	fT = br
	fU = bs
aX:
	fV = cj
	aB = fS
	au = fT
	fW = fU
aY:
	kX = m.G1
	if kX == 0 {
		goto aZ
	}
	bt = X
	bu = Y
	ck = fV
	bv = aB
	cl = au
	cm = Z
	cn = fW
	co = aa
	cp = ab
m:
	k0 = m.G1
	if k0 != 0 {
		goto a0
	}
	cq = bv - 2
a1:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(e == 7) != 0 {
		goto a2
	}
	dR = bt
a3:
	k4 = m.G1
	if k4 == 0 {
		goto a4
	}
	dS = dR
	dT = cq
	dU = bu
	cr = ck
	dV = bv
	dW = cl
	dX = cm
	dY = cn
	dZ = co
	d0 = cp
n:
	k6 = m.G1
	if k6 == 0 {
		goto a5
	}
	f0 = dV
	f1 = dY
a6:
	P = dS
	A = dT
	D = dU
	cs = cr
	aC = f0
	V = dW
	bw = dX
	aR = f1
	aS = dZ
	aT = d0
d:
	k7 = m.G1
	if k7 != 0 {
		goto a7
	}
	ct = base.B2i32(uint32(V) <= uint32(aC))
a8:
	k8 = m.G1
	if k8 == 0 {
		goto a9
	}
	cu = bw
ba:
	k9 = m.G1
	if k9 == 0 {
		goto bb
	}
	f3 = ct
	f4 = aC
	f5 = V
	G = cu
	f6 = I
	E = J
	F = K
	H = L
	Q = N
	R = O
bc:
	cw = f3
	aw = f4
	cx = f5
	ac = aR
	aF = aS
	aU = aT
	ad = f6
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	la = m.G1
	if la == 0 {
		goto be
	}
	cy = cw
bf:
	lc = m.G1
	if lc == 0 {
		goto bg
	}
	cA = cy
	cB = cx
bh:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(e == 8) != 0 {
		goto bi
	}
	d8 = cA
bj:
	lK = m.G1
	if lK == 0 {
		goto bk
	}
bl:
	cD = d8
	bx = cB
o:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 9) != 0 {
		goto bm
	}
	cE = cD
bn:
	lO = m.G1
	if lO == 0 {
		goto bo
	}
	bB = cE
	cJ = aw
	aG = bx
	aW = ac
	aX = aF
	aY = aU
	T = ad
bp:
	lR = m.G1
	if lR == 0 {
		goto bq
	}
	ec = P
	aH = cJ
br:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(e == 10) != 0 {
		goto bs
	}
bt:
	lV = m.G1
	if lV == 0 {
		goto bu
	}
	ed = ec
	cK = bB
bv:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(e == 11) != 0 {
		goto bw
	}
bx:
	mx = m.G1
	if mx == 0 {
		goto by
	}
	gr = ed
bz:
	cM = gr
	a0 = cK
	a1 = aH
	a2 = aG
	a3 = G
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = T
	a8 = E
	a9 = F
	ba = H
	bb = Q
	bc = R
e:
	my = m.G1
	mz = m.G1
	if mz != 0 {
		goto bA
	}
	bC = base.B2i32(D == 0)
bB:
	if bC != 0 {
		goto bC
	}
	gs = 1
bD:
	if gs != 0 {
		goto bE
	}
bF:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(e == 13) != 0 {
		goto bG
	}
	gR = b
bH:
	nO = m.G1
	if nO == 0 {
		goto b
	}
	d = gR
	bE = bC
	bF = a0
	bd = a1
	bG = a2
	be = a3
	bf = a4
	ae = a5
	af = a6
	ag = a7
	ah = a8
	ai = a9
	aj = ba
	ak = bb
	al = bc
c:
	nP = m.G1
	if nP == 0 {
		goto bI
	}
	ax = bE
	aJ = bF
	bg = bG
bJ:
	nR = m.G1
	nS = m.G1
	if nS != 0 {
		goto bK
	}
	if ax != 0 {
		cW = D
		es = bd
		cX = be
		cY = bf
		goto bL
	}
	gT = d + 40
	nT = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = d + 48
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = nT - gV
	bH = gU
	bh = gT
	bI = gW
	bJ = gV
	gX = base.B2i32(gW <= 0)
bM:
	if gX != 0 {
		goto bN
	}
	gY = 1
bO:
	if gY != 0 {
		goto bP
	}
bQ:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(e == 15) != 0 {
		goto bR
	}
bS:
	n2 = m.G1
	if n2 == 0 {
		goto bT
	}
bU:
	cW = bH
	es = bh
	cX = bI
	cY = bJ
bL:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(e == 16) != 0 {
		goto bV
	}
bW:
	n6 = m.G1
	if n6 == 0 {
		goto bX
	}
	eu = es
	ev = bg
bY:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(e == 17) != 0 {
		goto bZ
	}
b0:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(e == 18) != 0 {
		goto b1
	}
b:
	oc = m.G1
	if oc == 0 {
		goto b2
	}
b3:
	m.StepsLeft = c
	return
z:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 72
	g6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(y)))
	g8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	hc = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hd = *(*int32)(unsafe.Add(a, uint32(y)+28))
	he = *(*int32)(unsafe.Add(a, uint32(y)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(y)+36))
	hg = *(*int32)(unsafe.Add(a, uint32(y)+40))
	hh = *(*int32)(unsafe.Add(a, uint32(y)+44))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+48))
	hj = *(*int32)(unsafe.Add(a, uint32(y)+52))
	hk = *(*int32)(unsafe.Add(a, uint32(y)+56))
	hl = *(*int32)(unsafe.Add(a, uint32(y)+60))
	hm = *(*int32)(unsafe.Add(a, uint32(y)+64))
	hn = *(*int32)(unsafe.Add(a, uint32(y)+68))
	ho = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = g7
	am = ho
	C = g8
	S = g9
	ew = ha
	cZ = hb
	c0 = hc
	c1 = he
	c2 = hd
	c3 = hf
	c4 = hg
	ex = hh
	I = hi
	J = hj
	K = hk
	L = hl
	N = hm
	O = hn
	goto A
a:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = x
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = w
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 72
	m.StepsLeft = c
	return
B:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	e = hv
	goto C
D:
	hx = m.G0
	ey = hx - 16
	m.G0 = ey
	bK = base.B2i32(S == 0)
	an = ey
	goto E
F:
	if bK != 0 {
		dk = bK
		dl = cZ
		dm = c0
		ao = c1
		ap = c2
		aq = c3
		ar = c4
		goto j
	}
	bL = b + 104
	ez = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ez + 1
	c5 = b + 124
	hz = *(*int32)(unsafe.Add(a, uint32(c5)))
	hA = 92
	*(*uint8)(unsafe.Add(a, uint32(ez+hz))) = uint8(hA)
	eA = *(*int32)(unsafe.Add(a, uint32(bL)))
	eB = b + 108
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	hB = *(*int32)(unsafe.Add(a, uint32(c5)))
	bi = hB
	aK = bL
	c6 = eA
	ay = eB
	bM = c5
	aL = base.B2i32(eA < eC)
	aM = eC
	goto G
H:
	if aL != 0 {
		dc = bi
		bj = c6
		goto N
	}
	eD = aM << 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eD
	bN = eD
	goto I
J:
	hE = m.G1
	if hE == 2 {
		goto b4
	}
	bO = bi
	c8 = bN
	c9 = 1
b5:
	hM = m.G1
	hN = m.G1
	if hN == 2 {
		goto b6
	}
	eF = 0
b7:
	if base.B2i32(hM == 0)|base.B2i32(eF == 0) != 0 {
		goto b8
	}
	eH = bO
b9:
	hW = m.G1
	if hW == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h6 = m.G1
	if h6 == 1 {
		f = b
		g = am
		h = C
		i = S
		j = bi
		k = aK
		l = bN
		n = ay
		o = bM
		p = aL
		q = aM
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 0
		goto a
	}
	db = eI
	goto K
b4:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	hK = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	bO = hJ
	c8 = hK
	c9 = hL
	goto b5
cb:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = eG
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bO
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 12
	eI = 0
	goto p
b6:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	eF = hT
	goto b7
b8:
	eG = 0
	m.StepsLeft = c - 1
	hU = Fn4607(m, bO, c8, c9, eG)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cb
	}
	eH = hU
	goto b9
ca:
	eI = eH
	goto p
L:
	*(*int32)(unsafe.Add(a, uint32(bM))) = db
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	eJ = h8
	goto M
O:
	dd = bj + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dd
	ia = 117
	*(*uint8)(unsafe.Add(a, uint32(dc+bj))) = uint8(ia)
	eK = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	ib = base.B2i32(eK < bP)
	if eK < bP {
		dk = ib
		dl = bP
		dm = bj
		ao = ay
		ap = dd
		aq = aL
		ar = aM
		goto j
	}
	eL = bP << 1
	*(*int32)(unsafe.Add(a, uint32(b+108))) = eL
	eM = b + 124
	ic = *(*int32)(unsafe.Add(a, uint32(eM)))
	bQ = ic
	bR = eM
	bS = eL
	de = dd
	goto P
Q:
	ie = m.G1
	if ie == 2 {
		goto cc
	}
	bT = bQ
	dg = bS
	dh = 1
cd:
	in = m.G1
	io = m.G1
	if io == 2 {
		goto ce
	}
	eN = 0
cf:
	if base.B2i32(in == 0)|base.B2i32(eN == 0) != 0 {
		goto cg
	}
	eP = bT
ch:
	ix = m.G1
	if ix == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eR = 1
	iH = m.G1
	if iH == eR {
		f = b
		g = am
		h = C
		i = S
		j = bQ
		k = bR
		l = bS
		n = ay
		o = de
		p = aL
		q = aM
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = eR
		goto a
	}
	dj = eQ
	goto R
cc:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(df)))
	il = *(*int32)(unsafe.Add(a, uint32(df)+4))
	im = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bT = ik
	dg = il
	dh = im
	goto cd
cj:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = eO
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bT
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = dh
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	eQ = 0
	goto q
ce:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	eN = iu
	goto cf
cg:
	eO = 0
	m.StepsLeft = c - 1
	iv = Fn4607(m, bT, dg, dh, eO)
	a = m.M
	c = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto cj
	}
	eP = iv
	goto ch
ci:
	eQ = eP
	goto q
S:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dj
	goto T
U:
	eS = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eT = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bU = base.B2i32(uint32(eT) <= uint32(eS))
	az = eS
	aN = eT
	goto V
W:
	if bU != 0 {
		bt = am
		bu = S
		ck = bU
		bv = az
		cl = aN
		cm = ao
		cn = ap
		co = aq
		cp = ar
		goto m
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	iL = base.B2i32(eU != 123)
	if eU != 123 {
		bt = am
		bu = S
		ck = iL
		bv = az
		cl = aN
		cm = ao
		cn = ap
		co = aq
		cp = ar
		goto m
	}
	bV = base.B2i32(S == 0)
	goto X
Y:
	if bV != 0 {
		X = am
		Y = S
		dN = bV
		bq = az
		br = aN
		Z = ao
		bs = ap
		aa = aq
		ab = ar
		goto l
	}
	eV = 8
	iN = *(*int32)(unsafe.Add(a, uint32(b+eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(iN+eV)))
	iO = base.B2i32(eW != 7)
	if eW != 7 {
		X = am
		Y = S
		dN = iO
		bq = az
		br = aN
		Z = ao
		bs = ap
		aa = aq
		ab = ar
		goto l
	}
	dn = b + 104
	eX = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = eX + 1
	eY = b + 124
	iP = *(*int32)(unsafe.Add(a, uint32(eY)))
	iQ = 123
	*(*uint8)(unsafe.Add(a, uint32(eX+iP))) = uint8(iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(dn)))
	eZ = b + 108
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bW = base.B2i32(iR < e0)
	bk = eY
	bX = eZ
	bY = e0
	goto Z
aa:
	if bW != 0 {
		e6 = bW
		e7 = bY
		goto ag
	}
	e1 = bY << 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e1
	iT = *(*int32)(unsafe.Add(a, uint32(bk)))
	bZ = iT
	b0 = e1
	goto ab
ac:
	iV = m.G1
	if iV == 2 {
		goto ck
	}
	b1 = bZ
	dp = b0
	dq = 1
cl:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto cm
	}
	e2 = 0
cn:
	if base.B2i32(i3 == 0)|base.B2i32(e2 == 0) != 0 {
		goto co
	}
	e4 = b1
cp:
	jd = m.G1
	if jd == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jn = m.G1
	if jn == 1 {
		f = b
		g = bZ
		h = C
		i = S
		j = bk
		k = bX
		l = b0
		n = ao
		o = ap
		p = aq
		q = ar
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 2
		goto a
	}
	ds = e5
	goto ad
ck:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(do)))
	i1 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	b1 = i0
	dp = i1
	dq = i2
	goto cl
cr:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = e3
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = b1
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = dq
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 12
	e5 = 0
	goto r
cm:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	e2 = ja
	goto cn
co:
	e3 = 0
	m.StepsLeft = c - 1
	jb = Fn4607(m, b1, dp, dq, e3)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cr
	}
	e4 = jb
	goto cp
cq:
	e5 = e4
	goto r
ae:
	*(*int32)(unsafe.Add(a, uint32(bk))) = ds
	goto af
ah:
	dt = b + 40
	jq = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = jq + 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	e8 = b + 44
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if uint32(e9) <= uint32(du) {
		goto b
	}
	fa = b + 108
	fb = e9
	fc = dt
	fd = du
	as = b + 104
	aO = e8
	at = b + 124
	goto ai
ak:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	dx = fg
	b3 = base.B2i32(fg != 125)
	goto al
am:
	if b3 != 0 {
		aA = dv
		W = dw
		bm = dx
		aQ = b2
		goto aw
	}
	dy = b + 104
	fh = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = fh + 1
	fi = b + 124
	jt = *(*int32)(unsafe.Add(a, uint32(fi)))
	ju = 125
	*(*uint8)(unsafe.Add(a, uint32(fh+jt))) = uint8(ju)
	jv = *(*int32)(unsafe.Add(a, uint32(dy)))
	fj = b + 108
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b4 = base.B2i32(jv < fk)
	bl = fi
	b5 = fj
	b6 = fk
	goto an
ao:
	if b4 != 0 {
		fq = b4
		fr = b6
		goto au
	}
	fl = b6 << 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fl
	jx = *(*int32)(unsafe.Add(a, uint32(bl)))
	b7 = jx
	b8 = fl
	goto ap
aq:
	jz = m.G1
	if jz == 2 {
		goto cs
	}
	b9 = b7
	dA = b8
	dB = 1
ct:
	jH = m.G1
	jI = m.G1
	if jI == 2 {
		goto cu
	}
	fm = 0
cv:
	if base.B2i32(jH == 0)|base.B2i32(fm == 0) != 0 {
		goto cw
	}
	fo = b9
cx:
	jR = m.G1
	if jR == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j1 = m.G1
	if j1 == 1 {
		f = b
		g = b7
		h = C
		i = aP
		j = bl
		k = b5
		l = b8
		n = as
		o = aO
		p = b3
		q = at
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 3
		goto a
	}
	dD = fp
	goto ar
cs:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 12
	jD = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(dz)))
	jF = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	b9 = jE
	dA = jF
	dB = jG
	goto ct
cz:
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = fn
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 4
	jX = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = b9
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dB
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 12
	fp = 0
	goto s
cu:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	fm = jO
	goto cv
cw:
	fn = 0
	m.StepsLeft = c - 1
	jP = Fn4607(m, b9, dA, dB, fn)
	a = m.M
	c = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		goto cz
	}
	fo = jP
	goto cx
cy:
	fp = fo
	goto s
as:
	*(*int32)(unsafe.Add(a, uint32(bl))) = dD
	goto at
av:
	fs = b + 40
	j4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = j4 + 1
	goto b
ax:
	if C == bm {
		goto b
	}
	ca = base.B2i32(bm != 92)
	goto ay
az:
	if ca != 0 {
		dL = aP
		bn = bm
		bo = aQ
		bp = ca
		goto k
	}
	cb = aQ + 1
	j7 = base.B2i32(uint32(aP) <= uint32(cb))
	if uint32(aP) <= uint32(cb) {
		dL = j7
		bn = 92
		bo = aQ
		bp = cb
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ft + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(at)))
	j9 = 92
	*(*uint8)(unsafe.Add(a, uint32(ft+j8))) = uint8(j9)
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	ka = *(*int32)(unsafe.Add(a, uint32(as)))
	cc = base.B2i32(ka < fu)
	cd = fu
	dE = cb
	goto aA
aB:
	if cc != 0 {
		fA = cc
		fB = cd
		goto aH
	}
	fv = cd << 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fv
	kc = *(*int32)(unsafe.Add(a, uint32(at)))
	ce = kc
	cf = fv
	goto aC
aD:
	ke = m.G1
	if ke == 2 {
		goto cA
	}
	cg = ce
	dG = cf
	dH = 1
cB:
	km = m.G1
	kn = m.G1
	if kn == 2 {
		goto cC
	}
	fw = 0
cD:
	if base.B2i32(km == 0)|base.B2i32(fw == 0) != 0 {
		goto cE
	}
	fy = cg
cF:
	kw = m.G1
	if kw == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kG = m.G1
	if kG == 1 {
		f = b
		g = aA
		h = C
		i = ce
		j = W
		k = cf
		l = aQ
		n = as
		o = aO
		p = dE
		q = at
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 4
		goto a
	}
	dJ = fz
	goto aE
cA:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(dF)))
	kk = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	cg = kj
	dG = kk
	dH = kl
	goto cB
cH:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = fx
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = cg
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = dH
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 12
	fz = 0
	goto t
cC:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	fw = kt
	goto cD
cE:
	fx = 0
	m.StepsLeft = c - 1
	ku = Fn4607(m, cg, dG, dH, fx)
	a = m.M
	c = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		goto cH
	}
	fy = ku
	goto cF
cG:
	fz = fy
	goto t
aF:
	*(*int32)(unsafe.Add(a, uint32(at))) = dJ
	goto aG
aI:
	fC = *(*int32)(unsafe.Add(a, uint32(W)))
	dK = fC + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	kJ = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	fD = fC
	fE = kJ
	fF = dK
	goto aJ
aK:
	fG = bo + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	dM = fG
	goto aL
aM:
	m.StepsLeft = c - 1
	kM = Fn6374(m, b, bn)
	a = m.M
	c = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		f = b
		g = aA
		h = C
		i = dM
		j = W
		k = bn
		l = bo
		n = as
		o = aO
		p = bp
		q = at
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 5
		goto a
	}
	fH = kM
	goto aN
aO:
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	fI = base.B2i32(uint32(ci) < uint32(ch))
	if uint32(ci) < uint32(ch) {
		dv = aA
		aP = ch
		dw = W
		fe = fI
		b2 = ci
		ff = bp
		goto aj
	}
	fJ = ch
	fK = fI
	fL = ci
	goto aP
aQ:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	dO = kR & 64
	goto aR
aS:
	fM = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fN = base.B2i32(uint32(fM) < 2)
	if uint32(fM) < 2 {
		fV = fN
		aB = bq
		au = br
		fW = bs
		goto aY
	}
	dP = fN
	goto aT
aU:
	fO = 1
	m.StepsLeft = c - 1
	kU = Fn6359(m, b, fO)
	a = m.M
	c = m.StepsLeft
	kV = m.G1
	if kV == fO {
		f = b
		g = X
		h = C
		i = Y
		j = dP
		k = bq
		l = br
		n = Z
		o = bs
		p = aa
		q = ab
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 6
		goto a
	}
	cj = kU
	goto aV
aW:
	fP = *(*int32)(unsafe.Add(a, uint32(b+44)))
	fQ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	fR = -1
	if cj != 0 {
		P = X
		A = C
		D = Y
		cs = cj
		aC = fQ
		V = fP
		bw = Z
		aR = fR
		aS = aa
		aT = ab
		goto d
	}
	fS = fQ
	fT = fP
	fU = fR
	goto aX
aZ:
	av = aB + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = av
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if fX != 13 {
		goto cI
	}
	kY = base.B2i32(uint32(au) <= uint32(av))
	if uint32(au) <= uint32(av) {
		dS = X
		dT = C
		dU = Y
		cr = av
		dV = aB
		dW = au
		dX = Z
		dY = kY
		dZ = aa
		d0 = ab
		goto n
	}
	dQ = 10
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if kZ != dQ {
		dS = X
		dT = C
		dU = Y
		cr = av
		dV = aB
		dW = au
		dX = Z
		dY = dQ
		dZ = aa
		d0 = ab
		goto n
	}
	fY = b + 40
	fZ = aB + 2
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	P = X
	A = C
	D = Y
	cs = fY
	aC = fZ
	V = au
	bw = Z
	aR = dQ
	aS = aa
	aT = ab
	goto d
cI:
	P = X
	A = C
	D = Y
	cs = av
	aC = av
	V = au
	bw = Z
	aR = fX
	aS = aa
	aT = ab
	goto d
a0:
	cq = C
	goto a1
a2:
	m.StepsLeft = c - 1
	k2 = Fn6382(m, b, bt, bu, cq)
	a = m.M
	c = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		f = b
		g = bt
		h = cq
		i = bu
		j = ck
		k = bv
		l = cl
		n = cm
		o = cn
		p = co
		q = cp
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 7
		goto a
	}
	dR = k2
	goto a3
a4:
	if dR != 0 {
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k5
	goto b
a5:
	f0 = cr
	f1 = 13
	goto a6
a7:
	ct = cs
	goto a8
a9:
	if ct != 0 {
		d = b
		bE = P
		bF = ct
		bd = aC
		bG = V
		be = bw
		bf = aR
		ae = aS
		af = aT
		ag = I
		ah = J
		ai = K
		aj = L
		ak = N
		al = O
		goto c
	}
	cu = b + 40
	goto ba
bb:
	aD = aC
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(V) <= uint32(aD) {
		goto cK
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if uint32(aE-9) < 5 {
		goto u
	}
	if aE == 32 {
		goto u
	}
	f2 = base.B2i32(aE != 125)
	if aE != 125 {
		d1 = aE
		d2 = aD
		d3 = f2
		goto f
	}
	cM = P
	a0 = aE
	a1 = aD
	a2 = f2
	a3 = cu
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = I
	a8 = J
	a9 = K
	ba = L
	bb = N
	bc = O
	goto e
cL:
	f3 = d1
	f4 = d2
	f5 = d3
	G = b + 40
	f6 = 0
	E = b + 104
	F = b + 124
	H = b + 108
	Q = base.B2i32(A != -1)
	R = b + 44
	goto bc
f:
	goto cL
cK:
	d1 = -1
	d2 = aD
	d3 = V
	goto f
u:
	cv = aD + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if uint32(cv) < uint32(V) {
		aD = cv
		goto cJ
	}
	d1 = aE
	d2 = cv
	d3 = V
	goto f
be:
	lb = base.B2i32(A == cw)
	if A == cw {
		d = b
		bE = P
		bF = lb
		bd = aw
		bG = cx
		be = G
		bf = ac
		ae = aF
		af = aU
		ag = ad
		ah = E
		ai = F
		aj = H
		ak = Q
		al = R
		goto c
	}
	cy = base.B2i32(D == 0)
	goto bf
bg:
	if cy != 0 {
		cD = cy
		bx = cx
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f7 + 1
	ld = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*uint8)(unsafe.Add(a, uint32(f7+ld))) = uint8(ac)
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	f8 = *(*int32)(unsafe.Add(a, uint32(E)))
	le = base.B2i32(f8 < cz)
	if f8 < cz {
		cD = le
		bx = cz
		goto o
	}
	f9 = cz << 1
	*(*int32)(unsafe.Add(a, uint32(H))) = f9
	lf = *(*int32)(unsafe.Add(a, uint32(F)))
	cA = lf
	cB = f9
	goto bh
bi:
	lh = m.G1
	if lh == 2 {
		goto cM
	}
	cC = cA
	d5 = cB
	d6 = 1
cN:
	lp = m.G1
	lq = m.G1
	if lq == 2 {
		goto cO
	}
	ga = 0
cP:
	if base.B2i32(lp == 0)|base.B2i32(ga == 0) != 0 {
		goto cQ
	}
	gc = cC
cR:
	lz = m.G1
	if lz == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lJ = m.G1
	if lJ == 1 {
		f = b
		g = P
		h = A
		i = D
		j = cA
		k = aw
		l = cB
		n = G
		o = ac
		p = aF
		q = aU
		r = ad
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 8
		goto a
	}
	d8 = gd
	goto bj
cM:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 12
	ll = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(d4)))
	ln = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	cC = lm
	d5 = ln
	d6 = lo
	goto cN
cT:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = gb
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = cC
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d6
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 12
	gd = 0
	goto v
cO:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	ga = lw
	goto cP
cQ:
	gb = 0
	m.StepsLeft = c - 1
	lx = Fn4607(m, cC, d5, d6, gb)
	a = m.M
	c = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		goto cT
	}
	gc = lx
	goto cR
cS:
	gd = gc
	goto v
bk:
	*(*int32)(unsafe.Add(a, uint32(F))) = d8
	goto bl
bm:
	m.StepsLeft = c - 1
	lM = Fn6382(m, b, P, D, 0)
	a = m.M
	c = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		f = b
		g = P
		h = A
		i = D
		j = cD
		k = aw
		l = bx
		n = G
		o = ac
		p = aF
		q = aU
		r = ad
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 9
		goto a
	}
	cE = lM
	goto bn
bo:
	lP = base.B2i32(cE == 0)
	if cE == 0 {
		d = b
		bE = P
		bF = lP
		bd = aw
		bG = bx
		be = G
		bf = ac
		ae = aF
		af = aU
		ag = ad
		ah = E
		ai = F
		aj = H
		ak = Q
		al = R
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aV) <= uint32(d9) {
		cG = -1
		bA = d9
		ea = ac
		goto w
	}
	cF = d9
	ge = ac
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if base.B2i32(5 <= uint32(by-9))&base.B2i32(by != 32) != 0 {
		cG = by
		bA = cF
		ea = ge
		goto w
	}
	bz = cF + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	lQ = base.B2i32(uint32(bz) < uint32(aV))
	if uint32(bz) < uint32(aV) {
		cF = bz
		ge = by
		goto cU
	}
	d = b
	bE = P
	bF = lQ
	bd = aw
	bG = bz
	be = G
	bf = by
	ae = aF
	af = aV
	ag = ad
	ah = E
	ai = F
	aj = H
	ak = Q
	al = R
	goto c
w:
	if ad == 18072032 {
		goto cV
	}
	cH = ad
cW:
	if cH != 0 {
		goto cX
	}
	cI = 18072032
cY:
	if Q != 0 {
		goto cZ
	}
	eb = cI
c0:
	if cG != 125 {
		cw = cG
		aw = bA
		cx = bA
		ac = ea
		aF = cI
		aU = aV
		ad = eb
		goto bd
	}
	bB = cG
	cJ = bA
	aG = bA
	aW = ea
	aX = cI
	aY = aV
	T = eb
	goto bp
cV:
	cH = aw
	goto cW
cX:
	cI = cH
	goto cY
cZ:
	eb = cH
	goto c0
bq:
	lS = base.B2i32(T == 0)
	if T == 0 {
		cM = lS
		a0 = bB
		a1 = cJ
		a2 = aG
		a3 = G
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = T
		a8 = E
		a9 = F
		ba = H
		bb = Q
		bc = R
		goto e
	}
	gf = base.B2i32(T == 18072032)
	if T == 18072032 {
		cM = gf
		a0 = bB
		a1 = cJ
		a2 = aG
		a3 = G
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = T
		a8 = E
		a9 = F
		ba = H
		bb = Q
		bc = R
		goto e
	}
	gg = b + 40
	*(*int32)(unsafe.Add(a, uint32(gg))) = T
	ec = gf
	aH = gg
	goto br
bs:
	m.StepsLeft = c - 1
	Fn6201(m, b, 321, 8304)
	a = m.M
	c = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		f = b
		g = ec
		h = A
		i = D
		j = bB
		k = aH
		l = aG
		n = G
		o = aW
		p = aX
		q = aY
		r = T
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 10
		goto a
	}
	goto bt
bu:
	gh = b + 48
	gi = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	ed = gi
	cK = gh
	goto bv
bw:
	gj = 0
	lX = m.G1
	if lX == 2 {
		goto c1
	}
	aI = b
	ef = 18072032
	gk = gj
c2:
	l9 = m.G1
	if l9 == 2 {
		goto c3
	}
	gl = gj
c4:
	mg = m.G1
	if mg == 0 {
		goto c5
	}
	cL = gk
c6:
	mk = m.G1
	gp = 0
	if base.B2i32(mk == gp)|base.B2i32(gl == gp) != 0 {
		goto c7
	}
c8:
	mm = m.G1
	if mm == 0 {
		goto c9
	}
x:
	mw = m.G1
	if mw == 1 {
		f = b
		g = ed
		h = A
		i = D
		j = cK
		k = aH
		l = aG
		n = G
		o = aW
		p = aX
		q = aY
		r = T
		s = E
		t = F
		u = H
		v = Q
		w = R
		x = 11
		goto a
	}
	goto bx
c1:
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 - 12
	l5 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	aI = l6
	ef = l7
	gk = l8
	goto c2
da:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = 0
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aI
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = cL
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	goto x
c3:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	gl = mf
	goto c4
c5:
	mh = m.G0
	aZ = mh - 16
	m.G0 = aZ
	gm = *(*int32)(unsafe.Add(a, uint32(aI+144)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gm
	mi = *(*int32)(unsafe.Add(a, uint32(aI+40)))
	gn = *(*int32)(unsafe.Add(a, uint32(aI+36)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = mi - gn
	mj = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = mj - gn
	cL = aZ
	goto c6
c7:
	m.StepsLeft = c - 1
	Fn6213(m, aI, cL, ef)
	a = m.M
	c = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		goto da
	}
	goto c8
c9:
	m.G0 = cL + 16
	goto x
by:
	gq = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = gq
	gr = gq
	goto bz
bA:
	bC = cM
	goto bB
bC:
	gs = my
	goto bD
bE:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(e == 12) != 0 {
		goto db
	}
dc:
	goto bF
db:
	gt = 125
	eh = 0
	mB = m.G1
	if mB == 2 {
		goto dd
	}
	bD = b
	gu = eh
	gv = eh
de:
	mJ = m.G1
	if mJ == 2 {
		goto df
	}
	gw = eh
dg:
	mQ = m.G1
	if mQ == 0 {
		goto dh
	}
	ek = bD
	gB = gt
	cN = gu
	el = gv
di:
	mT = m.G1
	if mT == 0 {
		goto dj
	}
	cO = ek
	em = el
dk:
	mV = m.G1
	gD = 0
	if base.B2i32(mV == gD)|base.B2i32(gw == gD) != 0 {
		goto dl
	}
	gF = cO
dm:
	mY = m.G1
	if mY == 0 {
		goto dn
	}
g:
	m8 = m.G1
	if m8 == 1 {
		f = b
		g = bC
		h = A
		i = D
		j = a0
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = a7
		s = a8
		t = a9
		u = ba
		v = bb
		w = bc
		x = 12
		goto a
	}
	goto dc
dd:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 12
	mF = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(ei)))
	mH = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	bD = mG
	gu = mI
	gv = mH
	goto de
do:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = 0
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(en))) = cO
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = cN
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 12
	goto g
df:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	gw = mP
	goto dg
dh:
	ej = bD + 104
	gx = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = gx + 1
	gy = bD + 124
	mR = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*uint8)(unsafe.Add(a, uint32(mR+gx))) = uint8(gt)
	mS = *(*int32)(unsafe.Add(a, uint32(ej)))
	gz = bD + 108
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	ek = gz
	gB = base.B2i32(mS < gA)
	cN = gy
	el = gA
	goto di
dj:
	if gB != 0 {
		goto g
	}
	gC = el << 1
	*(*int32)(unsafe.Add(a, uint32(ek))) = gC
	mU = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = mU
	em = gC
	goto dk
dl:
	gE = 1
	m.StepsLeft = c - 1
	mW = Fn4608(m, cO, em, gE)
	a = m.M
	c = m.StepsLeft
	mX = m.G1
	if mX == gE {
		goto do
	}
	gF = mW
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(cN))) = gF
	goto g
bG:
	eo = 0
	na = m.G1
	if na == 2 {
		goto dp
	}
	U = b
	gG = eo
	gH = eo
	cQ = 1
dq:
	nj = m.G1
	if nj == 2 {
		goto dr
	}
	gI = eo
ds:
	nq = m.G1
	if nq == 0 {
		goto dt
	}
	cR = gG
	ep = gH
du:
	ns = m.G1
	if ns == 0 {
		goto dv
	}
	cS = ep
dw:
	nv = m.G1
	gL = 0
	if base.B2i32(nv == gL)|base.B2i32(gI == gL) != 0 {
		goto dx
	}
	gM = cQ
dy:
	ny = m.G1
	if ny == 0 {
		goto dz
	}
	gN = cR
dA:
	cT = gN
	gO = cS
dB:
	nA = m.G1
	if nA == 0 {
		goto dC
	}
	gQ = gO
dD:
	cU = gQ
h:
	nD = m.G1
	if nD == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	nN = m.G1
	if nN == 1 {
		f = b
		g = bC
		h = A
		i = D
		j = a0
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = a7
		s = a8
		t = a9
		u = ba
		v = bb
		w = bc
		x = 13
		goto a
	}
	gR = er
	goto bH
dp:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 16
	ne = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(cP)))
	ng = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	U = nf
	gG = ni
	gH = nh
	cQ = ng
	goto dq
dF:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = U
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = cR
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 16
	er = 0
	goto i
dr:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	gI = np
	goto ds
dt:
	gJ = *(*int32)(unsafe.Add(a, uint32(U+40)))
	nr = *(*int32)(unsafe.Add(a, uint32(U+44)))
	cR = gJ
	ep = base.B2i32(uint32(nr) <= uint32(gJ))
	goto du
dv:
	if ep != 0 {
		goto y
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(U+240))))
	if nt&64 != 0 {
		goto y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(U+32)))
	nu = base.B2i32(uint32(gK) < 2)
	if uint32(gK) < 2 {
		cT = cR
		gO = nu
		goto dB
	}
y:
	cS = -1
	goto dw
dx:
	m.StepsLeft = c - 1
	nw = Fn6359(m, U, cQ)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		goto dF
	}
	gM = nw
	goto dy
dz:
	if gM != 0 {
		cU = cS
		goto h
	}
	nz = *(*int32)(unsafe.Add(a, uint32(U+40)))
	gN = nz
	goto dA
dC:
	eq = cT + 1
	*(*int32)(unsafe.Add(a, uint32(U+40))) = eq
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if gP != 13 {
		cU = gP
		goto h
	}
	nB = *(*int32)(unsafe.Add(a, uint32(U+44)))
	if uint32(nB) <= uint32(eq) {
		goto dG
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if nC != 10 {
		cU = 13
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(U+40))) = cT + 2
	gQ = 10
	goto dD
dG:
	er = 13
	goto i
dE:
	er = cU
	goto i
bI:
	nQ = *(*int32)(unsafe.Add(a, _consts[44]))
	gS = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ax = base.B2i32(gS == 0)
	aJ = gS
	bg = nQ
	goto bJ
bK:
	bH = D
	bh = bd
	bI = be
	bJ = bf
	gX = ax
	goto bM
bN:
	gY = nR
	goto bO
bP:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(e == 14) != 0 {
		goto dH
	}
dI:
	nW = m.G1
	if nW == 0 {
		goto dJ
	}
dK:
	goto bQ
dH:
	gZ = 0
	m.StepsLeft = c - 1
	Fn6364(m, d, aJ, bJ, bI, bg, gZ, gZ)
	a = m.M
	c = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = d
		g = ax
		h = A
		i = bH
		j = aJ
		k = bh
		l = bg
		n = bI
		o = bJ
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 14
		goto a
	}
	goto dI
dJ:
	nX = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(d+196))) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(bh)))
	nZ = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(d+200))) = nY - nZ
	goto dK
bR:
	m.StepsLeft = c - 1
	Fn6200(m, d, 321, 8863)
	a = m.M
	c = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		f = d
		g = ax
		h = A
		i = bH
		j = aJ
		k = bh
		l = bg
		n = bI
		o = bJ
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 15
		goto a
	}
	goto bS
bT:
	n3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = n3
	goto bU
bV:
	m.StepsLeft = c - 1
	Fn6201(m, d, 321, 8866)
	a = m.M
	c = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		f = d
		g = ax
		h = A
		i = cW
		j = aJ
		k = es
		l = bg
		n = cX
		o = cY
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 16
		goto a
	}
	goto bW
bX:
	g0 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	g1 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(an))) = g1
	et = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = g0 - et
	n7 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = n7 - et
	eu = g0
	ev = et
	goto bY
bZ:
	m.StepsLeft = c - 1
	Fn6213(m, d, an, 16875628)
	a = m.M
	c = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		f = d
		g = ax
		h = A
		i = cW
		j = aJ
		k = eu
		l = ev
		n = cX
		o = cY
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 17
		goto a
	}
	goto b0
b1:
	m.StepsLeft = c - 1
	Fn6201(m, d, 321, 8298)
	a = m.M
	c = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		f = d
		g = ax
		h = A
		i = cW
		j = aJ
		k = eu
		l = ev
		n = cX
		o = cY
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 18
		goto a
	}
	goto b
b2:
	m.G0 = an + 16
	goto b3
}
func Fn6839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, eR, eS, eT, eU, eV, K, eW, eX, eY, eZ, e0, e1, e2, e3, c int32
	var ac, cD, cE, bH, L, cF, cG, e4, e5, e6, e7, e8, e9, fa, n, fb int32
	var fc, bI, fd, fe, bJ, cH, cI, aP, e, i, aQ, ff, cJ, g, bK, fg int32
	var fh, cK, fi, aR, fj, cL, fk, fl, aS, fm, fn, aT, fo, fp, cM, fq int32
	var aU, fr, cN, cO, fs, cP, o, aV, ft, fu, fv, aW, fw, fx, fy, aX int32
	var fz, fA, aY, fB, fC, fD, aZ, fE, cQ, bL, fF, fG, fH, fI, fJ, fK int32
	var cR, fL, fM, D, av, fN, fO, fP, fQ, fR, fS, fT, bM, fU, bN, fV int32
	var fW, cS, cT, cU, fX, fY, fZ, cV, f0, f1, cW, a0, f2, cX, f3, cY int32
	var f4, N, f5, bO, f6, cZ, c0, ai, f7, c1, c2, f8, f9, ga, gb, gc int32
	var gd, c3, ge, gf, gg, bP, gh, a1, gi, c4, bQ, gj, gk, gl, gm, gn int32
	var gp, c5, gq, gr, E, aw, gs, gt, gu, gv, gw, gx, gy, bR, gz, bS int32
	var gA, gB, c6, c7, c8, gC, gD, gE, c9, gF, gG, da, a2, gH, db, gI int32
	var dc, gJ, O, gK, bT, gL, dd, de, aj, gM, df, dg, gN, gO, gP, gQ int32
	var gR, gS, dh, gT, gU, gV, bU, gW, a3, gX, H, t, u, gY, a4, gZ int32
	var a5, g0, g1, g2, a6, g3, g4, di, bV, dj, g5, a7, g6, a8, g7, bW int32
	var dk, bX, bY, bZ, b0, a9, ax, b1, g8, g9, ha, ba, hb, hc, dl, dm int32
	var dn, do, dp, hd, ak, bb, ad, ay, bc, he, hf, dq, dr, hg, ds, dt int32
	var du, az, b2, hh, hi, hj, hk, hl, hm, P, hn, ho, hp, hq, hr, hs int32
	var ht, hu, dv, b3, p, v, al, aA, dw, w, hv, hw, hx, hy, hz, hA int32
	var hB, I, hC, dx, b4, hD, b5, bd, J, hE, dy, aB, be, hF, dz, b6 int32
	var hG, dA, dB, bf, hH, dC, dD, hI, hJ, dE, dF, h, hK, dG, bg, ae int32
	var hL, dH, bh, dI, b7, b8, b9, ca, hM, hN, dJ, hO, bi, hP, hQ, dK int32
	var dL, F, bj, hR, bk, hS, dM, aC, bl, hT, dN, cb, hU, dO, dP, bm int32
	var hV, dQ, hW, hX, dR, dS, j, hY, cc, f, hZ, bn, h0, dT, dU, dV int32
	var cd, ce, h1, cf, h2, h3, h4, h5, h6, am, h7, h8, h9, ia, ib, ic int32
	var bo, bp, cg, bq, ch, dW, id, aD, ie, ig, ih, ii, ij, ik, il, ci int32
	var im, dX, cj, in, io, G, ip, iq, dY, aE, ir, ck, cl, dZ, is, cm int32
	var d0, it, d1, iu, iv, d2, d3, d4, d5, iw, ix, iy, iz, iA, iB, an int32
	var iC, iD, iE, d6, iF, d7, d8, d, iG, iH, d9, ea, br, bs, iI, eb int32
	var iJ, iK, iL, ec, bt, iM, ed, ee, iN, iO, bu, iP, aF, aG, iQ, iR int32
	var iS, ef, eg, bv, ao, iT, eh, iU, iV, iW, ei, bw, iX, ej, ek, iY int32
	var iZ, ap, i0, i1, i2, el, em, bx, aq, i3, en, i4, i5, i6, eo, by int32
	var i7, ep, eq, i8, i9, ar, ja, jb, er, jc, jd, aH, es, je, jf, af int32
	var et, jg, jh, eu, ji, jj, ev, as, at, jk, cn, co, bz, jl, cp, ew int32
	var ex, ey, q, r, s, k, jm, cq, cr, jn, jo, jp, jq, jr, ez, eA int32
	var ag, js, Q, R, S, T, U, V, W, X, jt, ju, jv, jw, jx, jy int32
	var Y, jz, jA, jB, eB, jC, cs, jD, aI, aJ, jE, jF, jG, jH, jI, jJ int32
	var ct, jK, jL, jM, Z, cu, aa, jN, jO, jP, jQ, jR, jS, jT, bA, jU int32
	var bB, jV, jW, aK, jX, jY, bC, ah, jZ, eC, j0, j1, cv, j2, j3, bD int32
	var j4, j5, eD, j6, bE, j7, cw, eE, j8, eF, eG, aL, aM, j9, ka, bF int32
	var kb, kc, kd, au, ke, cx, cy, cz, kf, kg, kh, ki, kj, kk, cA, kl int32
	var km, kn, eH, ko, eI, eJ, aN, kp, cB, kq, kr, ks, kt, ku, kv, eK int32
	var kw, kx, bG, cC, ky, kz, kA, kB, kC, kD, kE, kF, eL, eM, kG, kH int32
	var eN, kI, kJ, kK, kL, kM, kN, kO, eO, kP, kQ, kR, eP, kS, eQ, aO int32
	var kT, x, y, z, A, B, C, kU, kV, kW, kX, kY, kZ, ab, k0, k1 int32
	var k2 int32
	_ = jo
	l = 0
	eR = m.G1
	if eR == 2 {
		goto J
	}
	c = l0
	ac = l1
	cD = l
	cE = l
	bH = l
	L = l
	cF = l
	cG = l
K:
	e4 = m.G1
	if e4 == 2 {
		goto L
	}
	n = l
M:
	fb = m.G1
	if fb == 0 {
		goto N
	}
	aP = cD
	e = cE
	i = cF
	aQ = cG
O:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	g = aP
	bK = bH
Q:
	fg = m.G1
	if fg == 0 {
		goto R
	}
	aR = bK
S:
	fj = m.G1
	cL = 0
	if base.B2i32(fj == cL)|base.B2i32(n == cL) != 0 {
		goto T
	}
	aS = aR
U:
	fm = m.G1
	if fm == 0 {
		goto V
	}
	aT = aS
W:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(n == 1) != 0 {
		goto X
	}
	aU = aT
Y:
	fr = m.G1
	if aU != 0 {
		goto Z
	}
	cN = 1
aa:
	if cN == 0 {
		H = g
		t = aU
		u = L
		goto c
	}
	cO = aU
ab:
	fs = m.G1
	if fs == 0 {
		goto ac
	}
	o = cO
	aV = L
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	aW = aV
af:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(n == 2) != 0 {
		goto ag
	}
	aX = aW
ah:
	fz = m.G1
	if fz == 0 {
		goto ai
	}
	aY = aX
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 3) != 0 {
		goto ak
	}
	aZ = aY
al:
	fE = m.G1
	if aZ != 0 {
		goto am
	}
	cQ = 1
an:
	if cQ == 0 {
		H = g
		t = o
		u = aZ
		goto c
	}
	bL = aZ
ao:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(n == 4) != 0 {
		goto ap
	}
	a1 = bL
aq:
	gi = m.G1
	if gi == 0 {
		goto ar
	}
	bQ = a1
as:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(n == 5) != 0 {
		goto at
	}
	a3 = bQ
au:
	gX = m.G1
	if base.B2i32(gX == 0)&base.B2i32(a3 == 2) != 0 {
		ak = c
		bb = g
		ad = e
		ay = o
		bc = a3
		goto av
	}
	H = g
	t = o
	u = a3
c:
	gY = m.G1
	if gY != 0 {
		goto aw
	}
	a4 = base.B2i32(e == 2)
ax:
	gZ = m.G1
	if gZ == 0 {
		goto ay
	}
	a5 = a4
az:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(n == 6) != 0 {
		goto aA
	}
	a6 = e
aB:
	g3 = m.G1
	if g3 == 0 {
		goto aC
	}
	di = a6
aD:
	bV = a5
	dj = di
aE:
	g5 = m.G1
	if g5 != 0 {
		goto aF
	}
	a7 = base.B2i32(i == 2)
aG:
	g6 = m.G1
	if g6 == 0 {
		goto aH
	}
	b0 = c
	a9 = bV
	ax = a7
	b1 = t
aI:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(n == 7) != 0 {
		goto aJ
	}
	ba = b0
aK:
	hb = m.G1
	if hb == 0 {
		goto aL
	}
	dl = ba
aM:
	dm = dl
	dn = a9
	do = ax
	dp = b1
aN:
	hd = m.G1
	if hd == 0 {
		goto aO
	}
	ak = dm
	bb = dn
	ad = do
	ay = dp
	bc = u
av:
	he = m.G1
	if he == 0 {
		goto aP
	}
	az = ak
	b2 = bb
aQ:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(n == 8) != 0 {
		goto aR
	}
	cs = b2
aS:
	jD = m.G1
	if jD == 0 {
		eJ = az
		aN = cs
		goto aT
	}
	aI = az
	aJ = cs
m:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(n == 9) != 0 {
		goto aU
	}
	eI = aJ
aV:
	eJ = aI
	aN = eI
aT:
	kp = m.G1
	if kp == 0 {
		goto aW
	}
	cB = eJ
aX:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(n == 10) != 0 {
		goto aY
	}
	eQ = aN
aZ:
	aO = eQ
i:
	kT = m.G1
	if kT == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 32
	eV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = eW
	ac = e3
	cD = eY
	cE = eX
	bH = eZ
	L = e0
	cF = e1
	cG = e2
	goto K
a:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = C
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aQ
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 32
	m.StepsLeft = b
	return 0
L:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	n = fa
	goto M
N:
	fc = m.G0
	bI = fc - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = ac
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if fd&4064 != 0 {
		goto a1
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bJ = fe
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cI = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	aP = (cH | cI) & 1
	e = cH
	i = cI
	aQ = bI
	goto O
a1:
	bJ = c + 16
	goto a2
P:
	if aP != 0 {
		H = aP
		t = bH
		u = L
		goto c
	}
	cJ = int32(uint32(e&2) >> 1)
	g = cJ | base.B2i32(e == 0)
	bK = cJ
	goto Q
R:
	if g != 0 {
		cO = bK
		goto ab
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = fh&31 - 4
	switch cK {
	case 0, 6:
		H = g
		t = cK
		u = L
		goto c
	default:
	}
	fi = *(*int32)(unsafe.Add(a, _consts[45]))
	aR = fi
	goto S
T:
	m.StepsLeft = b - 1
	fk = Fn6069(m, e, aR)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		x = c
		y = g
		z = e
		A = aR
		B = L
		C = 0
		goto a
	}
	aS = fk
	goto U
V:
	if aS != 0 {
		H = g
		t = aS
		u = L
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, _consts[46]))
	aT = fn
	goto W
X:
	m.StepsLeft = b - 1
	fp = Fn6069(m, e, aT)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fq = m.G1
	if fq == cM {
		x = c
		y = g
		z = e
		A = aT
		B = L
		C = cM
		goto a
	}
	aU = fp
	goto Y
Z:
	cN = fr
	goto aa
ac:
	cP = int32(uint32(i&2) >> 1)
	o = cP | base.B2i32(i == 0)
	aV = cP
	goto ad
ae:
	if o != 0 {
		bL = aV
		goto ao
	}
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	switch fu&31 - 4 {
	case 0, 6:
		H = g
		t = o
		u = aV
		goto c
	default:
	}
	fv = *(*int32)(unsafe.Add(a, _consts[45]))
	aW = fv
	goto af
ag:
	m.StepsLeft = b - 1
	fx = Fn6069(m, i, aW)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		x = c
		y = g
		z = e
		A = o
		B = aW
		C = 2
		goto a
	}
	aX = fx
	goto ah
ai:
	if aX != 0 {
		H = g
		t = o
		u = aX
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, _consts[46]))
	aY = fA
	goto aj
ak:
	m.StepsLeft = b - 1
	fC = Fn6069(m, i, aY)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		x = c
		y = g
		z = e
		A = o
		B = aY
		C = 3
		goto a
	}
	aZ = fC
	goto al
am:
	cQ = fE
	goto an
ap:
	fG = m.G1
	if fG == 2 {
		goto a3
	}
	D = e
	av = 16789382
a4:
	fN = m.G1
	if fN == 2 {
		goto a5
	}
	bM = 0
a6:
	fU = m.G1
	if fU != 0 {
		goto a7
	}
	bN = D & 1
a8:
	fV = m.G1
	if fV != 0 {
		goto a9
	}
	if bN != 0 {
		ai = D
		goto f
	}
	if D == 0 {
		goto q
	}
	if D&2 != 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if fW&31 == 10 {
		ai = D
		goto f
	}
q:
	m.StepsLeft = b - 1
	cS = Fn6087(m, av)
	a = m.M
	b = m.StepsLeft
	cT = cS
	cU = base.B2i32(11 < uint32(cS))
ba:
	fX = m.G1
	if cU|fX == 0 {
		goto bb
	}
	fZ = m.G1
	cV = 0
	if base.B2i32(fZ == cV)|base.B2i32(bM == cV) != 0 {
		goto bc
	}
	cW = av
bd:
	a0 = cW
be:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bM == 1) != 0 {
		goto bf
	}
	N = a0
bg:
	f5 = m.G1
	if f5 == 0 {
		goto bh
	}
	c0 = D
bi:
	ai = c0
f:
	f7 = m.G1
	if f7 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gh = m.G1
	if gh == 1 {
		x = c
		y = g
		z = e
		A = o
		B = bL
		C = 4
		goto a
	}
	a1 = bP
	goto aq
a3:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 8
	fK = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(cR)))
	fM = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	D = fL
	av = fM
	goto a4
r:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = c2
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = D
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = c1
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	bP = 0
	goto n
a5:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bM = fT
	goto a6
a7:
	bN = 0
	goto a8
a9:
	cT = bN
	cU = 0
	goto ba
bb:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<3)+uint32(_consts[47]))))
	a0 = fY
	goto be
bc:
	m.StepsLeft = b - 1
	f0 = Fn7934(m, av)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		c1 = av
		c2 = 0
		goto r
	}
	cW = f0
	goto bd
bf:
	cX = 0
	m.StepsLeft = b - 1
	f3 = Fn8756(m, D, a0, cX, cX)
	a = m.M
	b = m.StepsLeft
	cY = 1
	f4 = m.G1
	if f4 == cY {
		c1 = a0
		c2 = cY
		goto r
	}
	N = f3
	goto bg
bh:
	bO = 2
	if N == 10 {
		ai = bO
		goto f
	}
	if N&1 != 0 {
		goto bk
	}
	if N == 0 {
		ai = bO
		goto f
	}
	if N&2 != 0 {
		ai = bO
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if f6&31 != 10 {
		goto bl
	}
	cZ = N
bm:
	c0 = cZ
	goto bi
bk:
	bP = N
	goto n
bl:
	cZ = 2
	goto bm
bj:
	bP = ai
	goto n
ar:
	c4 = base.B2i32(a1 != 2)
	if a1 != 2 {
		H = g
		t = o
		u = c4
		goto c
	}
	bQ = c4
	goto as
at:
	gk = m.G1
	if gk == 2 {
		goto bn
	}
	E = i
	aw = 16789382
bo:
	gs = m.G1
	if gs == 2 {
		goto bp
	}
	bR = 0
bq:
	gz = m.G1
	if gz != 0 {
		goto br
	}
	bS = E & 1
bs:
	gA = m.G1
	if gA != 0 {
		goto bt
	}
	if bS != 0 {
		aj = E
		goto g
	}
	if E == 0 {
		goto s
	}
	if E&2 != 0 {
		goto s
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E)))
	if gB&31 == 10 {
		aj = E
		goto g
	}
s:
	m.StepsLeft = b - 1
	c6 = Fn6087(m, aw)
	a = m.M
	b = m.StepsLeft
	c7 = c6
	c8 = base.B2i32(11 < uint32(c6))
bu:
	gC = m.G1
	if c8|gC == 0 {
		goto bv
	}
	gE = m.G1
	c9 = 0
	if base.B2i32(gE == c9)|base.B2i32(bR == c9) != 0 {
		goto bw
	}
	da = aw
bx:
	a2 = da
by:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(bR == 1) != 0 {
		goto bz
	}
	O = a2
bA:
	gK = m.G1
	if gK == 0 {
		goto bB
	}
	de = E
bC:
	aj = de
g:
	gM = m.G1
	if gM == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gW = m.G1
	if gW == 1 {
		x = c
		y = g
		z = e
		A = o
		B = bQ
		C = 5
		goto a
	}
	a3 = bU
	goto au
bn:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(c5)))
	gr = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	E = gq
	aw = gr
	goto bo
t:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = dg
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = E
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = df
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 8
	bU = 0
	goto o
bp:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bR = gy
	goto bq
br:
	bS = 0
	goto bs
bt:
	c7 = bS
	c8 = 0
	goto bu
bv:
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<3)+uint32(_consts[47]))))
	a2 = gD
	goto by
bw:
	m.StepsLeft = b - 1
	gF = Fn7934(m, aw)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		df = aw
		dg = 0
		goto t
	}
	da = gF
	goto bx
bz:
	db = 0
	m.StepsLeft = b - 1
	gI = Fn8756(m, E, a2, db, db)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gJ = m.G1
	if gJ == dc {
		df = a2
		dg = dc
		goto t
	}
	O = gI
	goto bA
bB:
	bT = 2
	if O == 10 {
		aj = bT
		goto g
	}
	if O&1 != 0 {
		goto bE
	}
	if O == 0 {
		aj = bT
		goto g
	}
	if O&2 != 0 {
		aj = bT
		goto g
	}
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if gL&31 != 10 {
		goto bF
	}
	dd = O
bG:
	de = dd
	goto bC
bE:
	bU = O
	goto o
bF:
	dd = 2
	goto bG
bD:
	bU = aj
	goto o
aw:
	a4 = H
	goto ax
ay:
	if a4 != 0 {
		bV = a4
		dj = e
		goto aE
	}
	a5 = 0
	goto az
aA:
	m.StepsLeft = b - 1
	g1 = Fn6846(m, e, ac)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		x = c
		y = a5
		z = e
		A = t
		B = u
		C = 6
		goto a
	}
	a6 = g1
	goto aB
aC:
	g4 = base.B2i32(0 < a6)
	if 0 < a6 {
		aO = a5
		goto i
	}
	di = g4
	goto aD
aF:
	a7 = dj
	goto aG
aH:
	if a7 != 0 {
		dm = c
		dn = bV
		do = a7
		dp = t
		goto aN
	}
	a8 = 0
	g7 = base.B2i32(c == a8)
	if c == a8 {
		bX = c
		bY = g7
		bZ = a8
		goto u
	}
	bW = c & 3
	if bW != 0 {
		bX = c
		bY = bW
		bZ = 0
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = dk
	bY = bW
	bZ = dk >> 31
u:
	b0 = bX
	a9 = a8
	ax = bZ
	b1 = bY
	goto aI
aJ:
	m.StepsLeft = b - 1
	g9 = Fn6846(m, ac, i)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		x = b0
		y = a9
		z = ax
		A = b1
		B = u
		C = 7
		goto a
	}
	ba = g9
	goto aK
aL:
	hc = base.B2i32(ax < ba)
	if ax < ba {
		aO = a9
		goto i
	}
	dl = hc
	goto aM
aO:
	aO = 6
	goto i
aP:
	if bb != 0 {
		aI = ak
		aJ = bb
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ad)))
	dq = ay | base.B2i32(hf&31 != 5)
	if dq != 0 {
		aI = ak
		aJ = dq
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	hg = base.B2i32(dr&31 != 5)
	if dr&31 != 5 {
		aI = ak
		aJ = hg
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	dt = ds >> 31 & 6
	if ds&1073741824 != 0 {
		goto bH
	}
	du = 2
bI:
	az = du
	b2 = dt
	goto aQ
bH:
	du = dt
	goto bI
aR:
	hi = m.G1
	if hi == 2 {
		goto bJ
	}
	dv = l
	b3 = i
	p = ac
	v = ad
	al = l
	aA = l
	dw = l
	w = az
bK:
	hv = m.G1
	if hv == 2 {
		goto bL
	}
	I = l
bM:
	hC = m.G1
	if hC == 0 {
		goto bN
	}
	b5 = dv
	bd = b3
	J = dw
bO:
	hE = m.G1
	if hE == 0 {
		goto bP
	}
	bf = bd
bQ:
	hH = m.G1
	dC = 0
	if base.B2i32(hH == dC)|base.B2i32(I == dC) != 0 {
		goto bR
	}
	dE = v
bS:
	dF = bf
	h = dE
bT:
	hK = m.G1
	if hK == 0 {
		goto bU
	}
	bg = b5
	ae = dF
bV:
	hL = m.G1
	if hL == 0 {
		goto bW
	}
	b9 = bg
	ca = aA
bX:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(I == 1) != 0 {
		goto bY
	}
	bi = ae
bZ:
	hP = m.G1
	if hP == 0 {
		goto b0
	}
	dK = ca
b1:
	dL = b9
	F = bi
	bj = dK
b2:
	hR = m.G1
	if hR != 0 {
		goto b3
	}
	bk = base.B2i32(bj&18432 == 2048)
b4:
	hS = m.G1
	if hS == 0 {
		goto b5
	}
	bm = bk
b6:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(I == 2) != 0 {
		goto b7
	}
	dR = F
b8:
	dS = bm
	j = dR
b9:
	hY = m.G1
	if hY == 0 {
		goto ca
	}
	cc = dS
	f = bj
cb:
	hZ = m.G1
	if hZ == 0 {
		goto cc
	}
	bn = cc
cd:
	h0 = m.G1
	if h0 == 0 {
		goto ce
	}
	ce = bn
cf:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(I == 3) != 0 {
		goto cg
	}
	d7 = p
ch:
	d8 = ce
	d = d7
ci:
	iG = m.G1
	if iG == 0 {
		goto cj
	}
	br = d8
	bs = al
ck:
	iI = m.G1
	if bs != 0 {
		goto cl
	}
	eb = 1
cm:
	if eb != 0 {
		goto cn
	}
	bt = br
co:
	iM = m.G1
	if iM == 0 {
		goto cp
	}
	aF = bt
	aG = bs
cq:
	iQ = m.G1
	if iQ == 0 {
		goto cr
	}
	bv = aF
	ao = aG
cs:
	iT = m.G1
	if ao != 0 {
		goto ct
	}
	eh = 1
cu:
	if eh != 0 {
		goto cv
	}
	bw = bv
cw:
	iX = m.G1
	if iX == 0 {
		goto cx
	}
	bx = bw
	aq = ao
cy:
	i3 = m.G1
	if aq != 0 {
		goto cz
	}
	en = 1
cA:
	if en != 0 {
		goto cB
	}
	by = bx
cC:
	i7 = m.G1
	if i7 == 0 {
		goto cD
	}
	q = by
	r = d
	s = aq
	k = f
b:
	jm = m.G1
	if jm == 0 {
		goto cE
	}
	cq = r
	cr = w
cF:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(I == 7) != 0 {
		goto cG
	}
cH:
	jq = m.G1
	if jq == 0 {
		goto cI
	}
	eA = k
cJ:
	ag = eA
e:
	js = m.G1
	if js == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jC = m.G1
	if jC == 1 {
		x = az
		y = b2
		z = ad
		A = ay
		B = bc
		C = 8
		goto a
	}
	cs = eB
	goto aS
bJ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 32
	hm = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(P)))
	ho = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(P)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(P)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ht = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dv = hu
	b3 = ht
	p = ho
	v = hn
	al = hq
	aA = hr
	dw = hs
	w = hp
	goto bK
d:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = X
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = J
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 32
	eB = 0
	goto v
bL:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	I = hB
	goto bM
bN:
	dx = m.G0
	b4 = dx - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b3
	hD = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = dx
	bd = base.B2i32(hD&18432 == 2048)
	J = b4
	goto bO
bP:
	if bd != 0 {
		dF = bd
		h = v
		goto bT
	}
	if v == 0 {
		goto w
	}
	if v&3 != 0 {
		goto w
	}
	aB = v + 4
j:
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	if be == 0 {
		goto cL
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if hF&8220 != 0 {
		goto cM
	}
	dA = be
cN:
	dB = dA
cO:
	bf = dB
	goto bQ
w:
	switch v {
	case 0:
		aB = 18723844
		goto j
	default:
	case 2:
		goto cP
	case 6:
		goto cQ
	}
	if v&1 != 0 {
		goto cR
	}
	dy = 18725340
cS:
	aB = dy
	goto j
cQ:
	aB = 18723840
	goto j
cP:
	aB = 18723836
	goto j
cR:
	dy = 18723772
	goto cS
cL:
	dB = 0
	goto cO
cM:
	dz = be
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(dz+20)))
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if hG&8220 != 0 {
		dz = b6
		goto cT
	}
	dA = b6
	goto cN
bR:
	dD = 1
	m.StepsLeft = b - 1
	hI = Fn7526(m, bf, v, dD)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == dD {
		Q = b5
		R = bf
		S = p
		T = v
		U = al
		V = aA
		W = w
		X = 0
		goto d
	}
	dE = hI
	goto bS
bU:
	dG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bg = base.B2i32(dG == 0)
	ae = dG
	goto bV
bW:
	if bg != 0 {
		b7 = bg
		b8 = aA
		goto x
	}
	dH = ae & 3
	if dH != 0 {
		b7 = dH
		b8 = aA
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	dI = base.B2i32(bh&31 == 5)
	if bh&31 == 5 {
		dL = dI
		F = ae
		bj = bh
		goto b2
	}
	b7 = dI
	b8 = bh
x:
	b9 = b7
	ca = b8
	goto bX
bY:
	m.StepsLeft = b - 1
	hN = Fn6088(m, ae, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	hO = m.G1
	if hO == dJ {
		Q = b9
		R = ae
		S = p
		T = h
		U = al
		V = ca
		W = w
		X = dJ
		goto d
	}
	bi = hN
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bi
	hQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	dK = hQ
	goto b1
b3:
	bk = dL
	goto b4
b5:
	if bk != 0 {
		dS = bk
		j = F
		goto b9
	}
	if F == 0 {
		goto y
	}
	if F&3 != 0 {
		goto y
	}
	aC = F + 4
k:
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bl == 0 {
		goto cU
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if hT&8220 != 0 {
		goto cV
	}
	dO = bl
cW:
	dP = dO
cX:
	bm = dP
	goto b6
y:
	switch F {
	case 0:
		aC = 18723844
		goto k
	default:
	case 2:
		goto cY
	case 6:
		goto cZ
	}
	if F&1 != 0 {
		goto c0
	}
	dM = 18725340
c1:
	aC = dM
	goto k
cZ:
	aC = 18723840
	goto k
cY:
	aC = 18723836
	goto k
c0:
	dM = 18723772
	goto c1
cU:
	dP = 0
	goto cX
cV:
	dN = bl
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(dN+20)))
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if hU&8220 != 0 {
		dN = cb
		goto c2
	}
	dO = cb
	goto cW
b7:
	dQ = 1
	m.StepsLeft = b - 1
	hW = Fn7526(m, bm, F, dQ)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == dQ {
		Q = bm
		R = F
		S = p
		T = h
		U = al
		V = bj
		W = w
		X = 2
		goto d
	}
	dR = hW
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	cc = base.B2i32(p == 2)
	f = 0
	goto cb
cc:
	if cc != 0 {
		ag = f
		goto e
	}
	bn = base.B2i32(p == 0)
	goto cd
ce:
	if bn != 0 {
		cd = bn
		goto z
	}
	dT = p & 3
	if dT != 0 {
		cd = dT
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	dV = base.B2i32(dU&31 == 5)
	if dU&31 == 5 {
		d8 = dV
		d = p
		goto ci
	}
	cd = dV
z:
	ce = cd
	goto cf
cg:
	cf = 0
	h2 = m.G1
	if h2 == 2 {
		goto c3
	}
	bo = p
	bp = 5
	cg = 16860564
	bq = 3377
	ch = cf
	dW = cf
c4:
	id = m.G1
	if id != 0 {
		goto c5
	}
	aD = 2
c6:
	ie = m.G1
	if ie == 2 {
		goto c7
	}
	ci = cf
c8:
	im = m.G1
	dX = 0
	if base.B2i32(im == dX)|base.B2i32(ci == dX) != 0 {
		goto c9
	}
	G = ch
da:
	ip = m.G1
	if ip == 0 {
		goto db
	}
	cm = bp
	d0 = aD
dc:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(ci == 1) != 0 {
		goto dd
	}
de:
	iv = m.G1
	if iv == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iF = m.G1
	if iF == 1 {
		Q = ce
		R = j
		S = p
		T = h
		U = al
		V = f
		W = w
		X = 3
		goto d
	}
	d7 = d6
	goto ch
B:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = d5
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bo
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = d3
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 24
	d6 = 0
	goto A
c3:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 24
	h6 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(am)))
	h8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(am)+20))
	bo = h7
	bp = h8
	cg = h9
	bq = ia
	ch = ib
	dW = ic
	goto c4
c5:
	aD = dW
	goto c6
c7:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	ci = il
	goto c8
c9:
	cj = 0
	m.StepsLeft = b - 1
	in = Fn8756(m, bo, bq, cj, cj)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		d2 = bp
		d3 = aD
		d4 = ch
		d5 = cj
		goto B
	}
	G = in
	goto da
db:
	switch G - 2 {
	case 0, 8:
		dZ = aD
		goto dg
	default:
	}
	if G == 0 {
		goto C
	}
	if G&3 != 0 {
		goto C
	}
	iq = *(*int32)(unsafe.Add(a, uint32(G)))
	ck = aD
	cl = iq & 31
D:
	if cl != bp {
		goto dh
	}
	dZ = G
dg:
	d6 = dZ
	goto A
dh:
	m.StepsLeft = b - 1
	is = Fn7941(m, bq)
	a = m.M
	b = m.StepsLeft
	cm = is
	d0 = ck
	goto dc
C:
	dY = 1
	aE = base.I32_rotl(G, int32(31))
	if base.B2i32(uint32(aE) <= 5)&(int32(base.Ui32(int32(43))>>(uint(aE)%32))&dY) == 0 {
		ck = aE
		cl = G&dY | 20
		goto D
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[37])))
	ck = aE
	cl = ir
	goto D
dd:
	m.StepsLeft = b - 1
	Fn4034(m, bo, cg, cm, G)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	iu = m.G1
	if iu == d1 {
		d2 = cm
		d3 = d0
		d4 = G
		d5 = d1
		goto B
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d
	if d == 2 {
		ag = f
		goto e
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	d9 = 127
	ea = int32(uint32(iH)>>22) & d9
	br = ea
	bs = base.B2i32(ea != d9)
	goto ck
cl:
	eb = iI
	goto cm
cn:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(I == 4) != 0 {
		goto di
	}
	ec = br
dj:
	bt = ec
	goto co
di:
	m.StepsLeft = b - 1
	iK = Fn3562(m, h)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		Q = br
		R = j
		S = d
		T = h
		U = bs
		V = f
		W = w
		X = 4
		goto d
	}
	ec = iK
	goto dj
cp:
	ed = 0
	if bt < ed {
		bu = ed
		goto E
	}
	ee = bt & 16777215
	iN = *(*int32)(unsafe.Add(a, _consts[41]))
	if iN <= ee {
		bu = 0
		goto E
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ee<<4)+uint32(_consts[42])))
	bu = iO
E:
	iP = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	aF = bu
	aG = base.B2i32(iP != 1)
	goto cq
cr:
	if aG != 0 {
		q = aF
		r = d
		s = aG
		k = f
		goto b
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aF+71))))
	if iR&1 != 0 {
		q = aF
		r = d
		s = aG
		k = f
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(j)))
	ef = 127
	eg = int32(uint32(iS)>>22) & ef
	bv = eg
	ao = base.B2i32(eg != ef)
	goto cs
ct:
	eh = iT
	goto cu
cv:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(I == 5) != 0 {
		goto dk
	}
	ei = bv
dl:
	bw = ei
	goto cw
dk:
	m.StepsLeft = b - 1
	iV = Fn3562(m, j)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		Q = bv
		R = j
		S = d
		T = h
		U = ao
		V = f
		W = w
		X = 5
		goto d
	}
	ei = iV
	goto dl
cx:
	ej = 0
	if bw < ej {
		ap = ej
		goto F
	}
	ek = bw & 16777215
	iY = *(*int32)(unsafe.Add(a, _consts[41]))
	if iY <= ek {
		ap = 0
		goto F
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ek<<4)+uint32(_consts[42])))
	ap = iZ
F:
	i0 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	if i0 != 1 {
		q = ap
		r = d
		s = ao
		k = f
		goto b
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+71))))
	if i1&1 != 0 {
		q = ap
		r = d
		s = ao
		k = f
		goto b
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	el = 127
	em = int32(uint32(i2)>>22) & el
	bx = em
	aq = base.B2i32(em != el)
	goto cy
cz:
	en = i3
	goto cA
cB:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(I == 6) != 0 {
		goto dm
	}
	eo = bx
dn:
	by = eo
	goto cC
dm:
	m.StepsLeft = b - 1
	i5 = Fn3562(m, d)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		Q = bx
		R = j
		S = d
		T = h
		U = aq
		V = f
		W = w
		X = 6
		goto d
	}
	eo = i5
	goto dn
cD:
	ep = 0
	if by < ep {
		ar = ep
		goto G
	}
	eq = by & 16777215
	i8 = *(*int32)(unsafe.Add(a, _consts[41]))
	if i8 <= eq {
		ar = 0
		goto G
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(eq<<4)+uint32(_consts[42])))
	ar = i9
G:
	ja = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if ja != 1 {
		q = ar
		r = d
		s = aq
		k = f
		goto b
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ar+71))))
	if jb&1 != 0 {
		q = ar
		r = d
		s = aq
		k = f
		goto b
	}
	er = h + 16
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if jc&32 != 0 {
		goto do
	}
	aH = er
dp:
	es = j + 16
	je = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if je&32 != 0 {
		goto dq
	}
	af = es
dr:
	et = d + 16
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if jg&32 != 0 {
		goto ds
	}
	eu = et
dt:
	ji = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ji != 1 {
		q = aH
		r = d
		s = af
		k = f
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if jj != 1 {
		q = aH
		r = d
		s = af
		k = f
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ev == 0 {
		ag = f
		goto e
	}
	if 1 < ev {
		ag = f
		goto e
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if as < 0 {
		q = aH
		r = as
		s = af
		k = f
		goto b
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	jk = base.B2i32(at < 0)
	if at < 0 {
		q = at
		r = as
		s = af
		k = jk
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if base.I32_extend8_s(cn) < 0 {
		q = at
		r = as
		s = af
		k = cn
		goto b
	}
	co = 255
	bz = cn & co
	jl = base.B2i32(uint32(bz) < uint32(as&co))
	if jl == 0 {
		goto du
	}
dv:
	cp = 0
	if bz == at&255 {
		goto dw
	}
	ew = cp
dx:
	if uint32(bz) < uint32(as&co) {
		goto dy
	}
	ex = ew
dz:
	if w&-3 != 0 {
		goto dA
	}
	ey = ex
dB:
	ag = ey
	goto e
do:
	jd = *(*int32)(unsafe.Add(a, uint32(er)))
	aH = jd
	goto dp
dq:
	jf = *(*int32)(unsafe.Add(a, uint32(es)))
	af = jf
	goto dr
ds:
	jh = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = jh
	goto dt
du:
	if uint32(bz) < uint32(at&255) {
		ag = 6
		goto e
	}
	goto dv
dw:
	ew = 6
	goto dx
dy:
	ex = cp
	goto dz
dA:
	ey = cp
	goto dB
cE:
	cq = base.B2i32(w&-3 != 0)
	cr = J + 8
	goto cF
cG:
	m.StepsLeft = b - 1
	jo = Fn7642(m, h, j, cq, 4163, cr)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		Q = q
		R = j
		S = cq
		T = h
		U = s
		V = k
		W = cr
		X = 7
		goto d
	}
	goto cH
cI:
	jr = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jr == 2 {
		goto dC
	}
	ez = 0
dD:
	eA = ez
	goto cJ
dC:
	ez = 6
	goto dD
cK:
	m.G0 = J + 16
	eB = ag
	goto v
aU:
	jF = m.G1
	if jF == 2 {
		goto dE
	}
	Z = i
	cu = ad
	aa = ac
dF:
	jN = m.G1
	if jN == 2 {
		goto dG
	}
	bA = 0
dH:
	jU = m.G1
	if jU != 0 {
		goto dI
	}
	bB = base.B2i32(cu != 2)
dJ:
	jV = m.G1
	if jV == 0 {
		goto dK
	}
	bC = Z
	ah = bB
dL:
	jZ = m.G1
	eC = 0
	if base.B2i32(jZ == eC)|base.B2i32(bA == eC) != 0 {
		goto dM
	}
	cv = bC
dN:
	j2 = m.G1
	if j2 == 0 {
		goto dO
	}
	bD = cv
dP:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(bA == 1) != 0 {
		goto dQ
	}
	bE = bD
dR:
	j7 = m.G1
	if j7 == 0 {
		goto dS
	}
	cw = bE
	eE = ah
dT:
	j8 = m.G1
	if j8 == 0 {
		goto dU
	}
	eG = eE
dV:
	aL = cw
	aM = eG
l:
	j9 = m.G1
	if j9 == 0 {
		goto dW
	}
	bF = aM
dX:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(bA == 2) != 0 {
		goto dY
	}
dZ:
	kd = m.G1
	if kd == 0 {
		goto d0
	}
	au = bF
h:
	ke = m.G1
	if ke == 0 {
		eH = au
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ko = m.G1
	if ko == 1 {
		x = aI
		y = aJ
		z = ad
		A = ay
		B = bc
		C = 9
		goto a
	}
	eI = eH
	goto aV
dE:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 12
	jJ = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(ct)))
	jL = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	Z = jL
	cu = jK
	aa = jM
	goto dF
p:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = cz
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cy
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = aa
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 12
	eH = 0
	goto H
dG:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	bA = jT
	goto dH
dI:
	bB = cu
	goto dJ
dK:
	if bB != 0 {
		cw = Z
		eE = bB
		goto dT
	}
	jW = base.B2i32(Z != 2)
	if Z != 2 {
		aL = Z
		aM = jW
		goto l
	}
	aK = 6
	if aa&1 != 0 {
		au = aK
		goto h
	}
	if aa == 0 {
		aL = Z
		aM = aK
		goto l
	}
	if aa&2 != 0 {
		aL = Z
		aM = aK
		goto l
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch jX&31 - 4 {
	case 0, 6:
		au = aK
		goto h
	default:
	}
	jY = *(*int32)(unsafe.Add(a, _consts[45]))
	bC = jY
	ah = aK
	goto dL
dM:
	m.StepsLeft = b - 1
	j0 = Fn6069(m, aa, bC)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		cx = bC
		cy = ah
		cz = 0
		goto p
	}
	cv = j0
	goto dN
dO:
	if cv != 0 {
		au = ah
		goto h
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[46]))
	bD = j3
	goto dP
dQ:
	m.StepsLeft = b - 1
	j5 = Fn6069(m, aa, bD)
	a = m.M
	b = m.StepsLeft
	eD = 1
	j6 = m.G1
	if j6 == eD {
		cx = bD
		cy = ah
		cz = eD
		goto p
	}
	bE = j5
	goto dR
dS:
	if bE == 0 {
		aL = bE
		aM = ah
		goto l
	}
	au = ah
	goto h
dU:
	eF = 10
	if cw != 2 {
		au = eF
		goto h
	}
	eG = eF
	goto dV
dW:
	ka = *(*int32)(unsafe.Add(a, _consts[4]))
	bF = ka
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn3987(m, bF, 16809870, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		cx = aL
		cy = bF
		cz = 2
		goto p
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if aN != 10 {
		aO = aN
		goto i
	}
	cB = aQ + 12
	goto aX
aY:
	kr = m.G1
	if kr == 2 {
		goto d1
	}
	bG = 1
	cC = cB
d2:
	ky = m.G1
	kz = m.G1
	if kz == 2 {
		goto d3
	}
	eL = 0
d4:
	if base.B2i32(ky == 0)|base.B2i32(eL == 0) != 0 {
		goto d5
	}
	eN = bG
d6:
	kI = m.G1
	if kI == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kS = m.G1
	if kS == 1 {
		x = cB
		y = aN
		z = ad
		A = ay
		B = bc
		C = 10
		goto a
	}
	eQ = eP
	goto aZ
d1:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 8
	kv = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(eK)))
	kx = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	bG = kw
	cC = kx
	goto d2
d8:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = eM
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bG
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cC
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 8
	eP = 0
	goto I
d3:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	eL = kF
	goto d4
d5:
	eM = 0
	m.StepsLeft = b - 1
	kG = Fn8691(m, bG, cC, eM)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto d8
	}
	eN = kG
	goto d6
d7:
	eP = eN
	goto I
a0:
	m.G0 = aQ + 16
	m.StepsLeft = b
	return aO
}
func Fn6993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, hM, hN, hO, hP, hQ, d7, hR, hS, d8, d, hT, hU, hV, hW, hX int32
	var hY, hZ, cu, h0, d9, h1, ea, a3, h2, h3, a4, h4, eb, ec, h5, h6 int32
	var h7, h8, h9, ia, ib, ac, ic, id, ie, ig, ih, ii, ij, ed, ik, ee int32
	var il, im, in, ef, io, ip, eg, eh, iq, ir, is, it, iu, iv, ei, iw int32
	var ix, iy, iz, iA, ej, iB, a5, iC, ek, iD, el, e, iE, iF, iG, iH int32
	var iI, iJ, J, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, em, ag, en int32
	var av, eo, w, x, A, y, ep, iU, iV, iW, iX, iY, iZ, i0, f, i1 int32
	var i2, eq, cv, er, es, i3, et, eu, aG, c, aw, ax, i4, i5, ev, ew int32
	var i6, i7, i8, i9, ja, cw, jb, jc, jd, a6, cx, ex, je, jf, jg, jh int32
	var ji, jj, jk, ey, jl, jm, cy, jn, ez, eA, jo, jp, eB, jq, jr, js int32
	var jt, ju, jv, jw, cz, jx, jy, jz, eC, jA, cA, jB, jC, aH, aI, jD int32
	var jE, jF, jG, jH, jI, cB, jJ, jK, jL, a7, cC, cD, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, eD, eE, jU, jV, eF, jW, jX, jY, jZ, j0, j1, j2 int32
	var cE, j3, j4, j5, eG, eH, j6, cF, j7, K, a8, cG, j8, j9, t, ka int32
	var kb, kc, ah, kd, ke, a9, kf, kg, eI, kh, ba, eJ, aJ, ki, cH, kj int32
	var kk, eK, bb, kl, cI, eL, km, kn, cJ, eM, ko, kp, cK, eN, kq, kr int32
	var eO, bc, ks, cL, cM, cN, cO, kt, ku, kv, kw, kx, ky, kz, kA, bd int32
	var kB, kC, kD, kE, kF, kG, kH, kI, eP, kJ, kK, eQ, kL, kM, kN, kO int32
	var kP, kQ, eR, kR, kS, kT, kU, kV, eS, kW, eT, be, aK, kX, kY, kZ int32
	var ad, k0, k1, eU, bf, bg, k2, cP, k3, k4, k5, k6, k7, ay, k8, k9 int32
	var la, lb, lc, ld, cQ, bh, bi, bj, eV, eW, le, lf, lg, lh, li, lj int32
	var lk, cR, ll, lm, cS, eX, ln, lo, lp, bk, bl, cT, lq, eY, eZ, lr int32
	var ls, ae, lt, lu, e0, bm, bn, cU, lv, e1, e2, e3, lw, e4, e5, e6 int32
	var e7, lx, e8, ly, lz, e9, fa, fb, fc, lA, lB, lC, lD, lE, lF, az int32
	var lG, lH, lI, fd, lJ, ai, lK, fe, ff, bo, lL, cV, lM, lN, bp, lO int32
	var lP, bq, lQ, lR, lS, cW, br, fg, bs, lT, bt, lU, aA, lV, lW, lX int32
	var lY, lZ, aL, l2, l3, l4, l5, l6, bu, fh, fi, fj, fk, l7, l8, l9 int32
	var ma, mb, mc, md, bv, me, mf, fl, fm, fn, cX, mg, mh, aM, aN, aO int32
	var bw, mi, fo, bx, mj, fp, mk, ml, aP, mm, fq, aB, fr, mn, fs, by int32
	var mo, mp, ft, mq, aC, mr, cY, ms, fu, mt, mu, cZ, mv, mw, fv, mx int32
	var c0, c1, c2, c3, my, mz, mA, mB, mC, mD, aQ, mE, mF, mG, fw, mH int32
	var s, mI, bz, mJ, c4, fx, fy, fz, fA, L, u, E, fB, v, F, mK int32
	var fC, bA, aj, mL, fD, mM, mN, mO, fE, mP, mQ, fF, bB, mR, mS, mT int32
	var bC, mU, bD, mV, mW, bE, mX, fG, mY, mZ, m0, m1, m2, fH, m3, m4 int32
	var bF, fI, m5, c5, m6, m7, m8, m9, na, nb, nc, nd, fJ, ne, nf, c6 int32
	var ng, fK, nh, ni, c7, nj, nk, nl, nm, nn, no, fL, np, nq, nr, fM int32
	var ns, G, nt, nu, bG, nv, fN, fO, fP, fQ, fR, fS, nw, nx, bH, bI int32
	var c8, c9, ny, nz, nA, N, ak, al, fT, nB, aR, nC, da, fU, fV, am int32
	var S, T, U, V, W, X, nD, nE, bJ, nF, nG, nH, db, nI, fW, an int32
	var B, ao, bK, C, O, nJ, bL, nK, dc, nL, nM, nN, nO, nP, fX, nQ int32
	var nR, bM, fY, nS, nT, nU, nV, nW, nX, nY, fZ, nZ, f0, ap, f1, n0 int32
	var n1, n2, f2, n3, n4, dd, n5, f3, n6, n7, n8, n9, oa, ob, oc, f4 int32
	var od, oe, of, f5, og, f6, oh, oi, bN, oj, f7, ok, ol, om, on, oo int32
	var f8, op, oq, bO, f9, or, de, os, ot, ou, ov, ow, ox, oy, oz, ga int32
	var oA, oB, df, oC, gb, oD, oE, dg, oF, oG, oH, oI, oJ, oK, gc, oL int32
	var oM, oN, gd, oO, H, oP, oQ, bP, oR, ge, gf, gg, gh, gi, gj, oS int32
	var oT, bQ, bR, dh, di, oU, oV, oW, Y, aD, aE, gk, oX, oY, bS, oZ int32
	var o0, o1, dj, o2, gl, dk, gm, gn, aS, aq, ar, as, aT, at, au, o3 int32
	var gp, z, bT, o4, o5, gq, o6, bU, gr, aU, o7, dl, o8, o9, gs, bV int32
	var pa, dm, gt, pb, pc, dn, gu, pd, pe, do, gv, pf, pg, gw, bW, ph int32
	var dp, dq, dr, ds, pi, pj, pk, pl, pm, pn, po, pp, bX, pq, pr, ps int32
	var pt, pu, pv, pw, px, gx, py, pz, gy, pA, pB, pC, pD, pE, pF, gz int32
	var pG, pH, pI, pJ, pK, gA, pL, gB, aV, bY, pM, pN, pO, gC, dt, Z int32
	var P, af, aa, D, Q, pP, gD, bZ, du, pQ, pR, b0, pS, pT, pU, pV int32
	var pW, pX, gE, pY, pZ, dv, b1, p0, p1, p2, p3, p4, p5, p6, dw, p7 int32
	var gF, p8, p9, dx, qa, qb, gG, qc, gH, gI, qd, qe, qf, qg, qh, qi int32
	var gJ, qj, qk, ql, qm, gK, qn, qo, b2, qp, dy, qq, qr, qs, qt, qu int32
	var dz, qv, qw, qx, dA, ab, gL, qy, qz, qA, qB, qC, qD, qE, dB, qF int32
	var qG, dC, gM, b3, qH, qI, qJ, gN, qK, qL, dD, qM, b4, qN, qO, gO int32
	var qP, gP, qQ, gQ, gR, qR, qS, qT, qU, qV, qW, dE, qX, qY, qZ, gS int32
	var q0, gT, q1, b5, gU, b6, b7, q2, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var q3, q4, g3, b8, b9, aF, aW, aX, aY, aZ, q5, q6, q7, q8, q9, ra int32
	var g4, rb, rc, a0, a1, rd, re, rf, rg, rh, ri, rj, dF, rk, g5, rl int32
	var g6, g7, rm, rn, dG, ro, ca, rp, rq, dH, rr, rs, g8, rt, g9, ru int32
	var ha, hb, hc, rv, rw, rx, ry, rz, rA, hd, rB, rC, rD, dI, rE, he int32
	var rF, rG, cb, cc, rH, rI, rJ, rK, rL, rM, dJ, rN, rO, rP, cd, dK int32
	var dL, rQ, rR, rS, rT, rU, rV, rW, rX, hf, hg, rY, rZ, hh, r0, r1 int32
	var r2, r3, r4, r5, r6, dM, r7, r8, r9, hi, sa, hj, ce, cf, cg, a2 int32
	var ch, ci, cj, ck, sb, dN, hk, dO, hl, dP, cl, dQ, dR, sc, hm, hn int32
	var sd, se, cm, cn, dS, sf, sg, sh, dT, ho, dU, hp, dV, co, dW, dX int32
	var si, hq, hr, sj, sk, cp, cq, dY, sl, sm, sn, hs, ht, cr, dZ, d0 int32
	var d1, d2, d3, so, sp, sq, cs, ct, sr, ss, st, hu, hv, d4, hw, hx int32
	var d5, hy, hz, su, hA, hB, sv, sw, d6, hC, sx, sy, sz, g, h, i int32
	var j, k, l, n, o, p, q, r, sA, sB, sC, sD, sE, sF, R, sG int32
	var sH, sI, hD, hE, hF, hG, sJ, hH, sK, hI, hJ, hK, sL, sM, sN, sO int32
	var sP, sQ, hL, sR, sS, sT int32
	_ = qb
	I = 0
	hM = m.G1
	if hM == 2 {
		goto U
	}
	d8 = l0
	d = l1
V:
	hT = m.G1
	if hT == 2 {
		goto W
	}
	cu = I
X:
	h0 = m.G1
	if h0 == 0 {
		goto Y
	}
	a3 = d8
Z:
	h2 = m.G1
	if h2 == 0 {
		goto aa
	}
	a4 = a3
ab:
	h4 = m.G1
	eb = 0
	if base.B2i32(h4 == eb)|base.B2i32(cu == eb) != 0 {
		goto ac
	}
	a5 = a4
ad:
	iC = m.G1
	if base.B2i32(iC == 0)&base.B2i32(a5 != 2) != 0 {
		e = a5
		goto ae
	}
	ek = a5
af:
	iD = m.G1
	if iD != 0 {
		goto ag
	}
	el = d
ah:
	e = el
ae:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(cu == 1) != 0 {
		goto ai
	}
	hH = e
aj:
	sK = m.G1
	if sK == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 8
	hQ = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(d7)))
	hS = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = hR
	d = hS
	goto V
j:
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = hK
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 4
	sQ = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hI
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = hJ
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 8
	m.StepsLeft = b
	return 0
W:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	cu = hZ
	goto X
Y:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d9&8192 != 0 {
		goto al
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ea = h1
am:
	a3 = base.B2i32(ea != 1)
	goto Z
al:
	ea = int32(uint32(d9)>>15) & 127
	goto am
aa:
	if a3 != 0 {
		ek = a3
		goto af
	}
	m.StepsLeft = b - 1
	h3 = Fn3081(m, d, 0)
	a = m.M
	b = m.StepsLeft
	a4 = h3
	goto ab
ac:
	ec = 0
	h5 = m.G1
	if h5 == 2 {
		goto an
	}
	ac = a4
ao:
	ic = m.G1
	if ic == 2 {
		goto ap
	}
	ed = ec
aq:
	ik = m.G1
	if ik != 0 {
		goto ar
	}
	ee = base.B2i32(ac == 0)
as:
	il = m.G1
	if il == 0 {
		goto at
	}
au:
	in = m.G1
	ef = 0
	if base.B2i32(in == ef)|base.B2i32(ed == ef) != 0 {
		goto av
	}
	eg = ac
aw:
	eh = eg
ax:
	iq = m.G1
	if iq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iB = m.G1
	if iB == 1 {
		hI = a4
		hJ = d
		hK = 0
		goto j
	}
	a5 = ej
	goto ad
an:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ac = ib
	goto ao
az:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = 0
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	ei = 4
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + ei
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = ac
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + ei
	ej = 0
	goto k
ap:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ed = ij
	goto aq
ar:
	ee = ec
	goto as
at:
	if ee != 0 {
		goto l
	}
	if ac&3 != 0 {
		goto l
	}
	im = *(*int32)(unsafe.Add(a, uint32(ac)))
	if im&31 == 7 {
		eh = ac
		goto ax
	}
l:
	goto au
av:
	m.StepsLeft = b - 1
	io = Fn6090(m, ac, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		goto az
	}
	eg = io
	goto aw
ay:
	ej = eh
	goto k
ag:
	el = ek
	goto ah
ai:
	iF = m.G1
	if iF == 2 {
		goto aA
	}
	em = 0
	ag = e
	en = I
	av = I
	eo = I
	w = I
	x = I
	A = I
	y = I
	ep = I
aB:
	iU = m.G1
	if iU == 2 {
		goto aC
	}
	f = I
aD:
	i1 = m.G1
	if i1 == 0 {
		goto aE
	}
	aG = em
	c = en
	aw = eo
	ax = ep
aF:
	i4 = m.G1
	if i4 == 0 {
		goto aG
	}
aH:
	i5 = m.G1
	ev = 0
	if base.B2i32(i5 == ev)|base.B2i32(f == ev) != 0 {
		goto aI
	}
	cA = ag
aJ:
	jB = m.G1
	if jB == 0 {
		goto aK
	}
	aH = aG
	aI = cA
aL:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 1) != 0 {
		goto aM
	}
	cF = aw
aN:
	j7 = m.G1
	if j7 == 0 {
		ce = aH
		cf = aI
		cg = av
		a2 = cF
		ch = w
		ci = x
		cj = A
		ck = y
		goto d
	}
	K = aH
	a8 = aI
	cG = cF
aO:
	j8 = m.G1
	if j8 == 0 {
		goto aP
	}
	t = av
aQ:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 2) != 0 {
		goto aR
	}
	ah = cG
aS:
	kd = m.G1
	if kd == 0 {
		goto aT
	}
	a9 = a8
aU:
	kf = m.G1
	if kf == 0 {
		goto aV
	}
	cO = a9
aW:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(f == 3) != 0 {
		goto aX
	}
	eT = t
aY:
	be = cO
	aK = eT
m:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(f == 4) != 0 {
		goto aZ
	}
	ad = aK
a0:
	k0 = m.G1
	if k0 == 0 {
		goto a1
	}
	bf = be
	bg = ah
a2:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 5) != 0 {
		goto a3
	}
	ai = bg
a4:
	lK = m.G1
	if lK == 0 {
		goto a5
	}
	bo = bf
a6:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(f == 6) != 0 {
		goto a7
	}
	bp = bo
a8:
	lO = m.G1
	if lO == 0 {
		goto a9
	}
	bq = bp
ba:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(f == 7) != 0 {
		goto bb
	}
bc:
	lS = m.G1
	if lS == 0 {
		goto bd
	}
	cW = K
	br = bq
	fg = ad
	bs = ai
be:
	lT = m.G1
	if lT != 0 {
		goto bf
	}
	bt = 0
bg:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(f == 8) != 0 {
		goto bh
	}
	s = A
bi:
	mI = m.G1
	if mI == 0 {
		goto bj
	}
	bz = cW
bk:
	mJ = m.G1
	if mJ == 0 {
		goto bl
	}
	fx = bs
	fy = x
	fz = y
bm:
	fA = bz
	L = br
	u = bt
	E = fx
	fB = w
	v = fy
	F = fz
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = m.G1
	if mK == 0 {
		goto bo
	}
	bA = fA
	aj = fB
bp:
	mL = m.G1
	if aj != 0 {
		goto bq
	}
	fD = 1
br:
	if fD != 0 {
		goto bs
	}
	bB = bA
bt:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(f == 10) != 0 {
		goto bu
	}
	bC = bB
bv:
	mU = m.G1
	if mU == 0 {
		goto bw
	}
	bD = bC
bx:
	mV = m.G1
	if mV == 0 {
		goto by
	}
	bE = bD
bz:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(f == 11) != 0 {
		goto bA
	}
	G = bE
bB:
	nt = m.G1
	if nt == 0 {
		goto bC
	}
	bG = aj
bD:
	nv = m.G1
	if nv == 0 {
		goto bE
	}
	bH = G
	bI = L
	c8 = E
	c9 = bG
bF:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(f == 12) != 0 {
		goto bG
	}
bH:
	nA = m.G1
	if nA == 0 {
		goto bI
	}
	N = bH
	ak = bI
	al = c8
	fT = c9
bJ:
	nB = m.G1
	if nB == 0 {
		goto bK
	}
	fV = fT
bL:
	am = N
	S = ak
	T = u
	U = al
	V = fV
	W = v
	X = F
b:
	nD = m.G1
	if nD == 0 {
		goto bM
	}
	bJ = am
bN:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(f == 13) != 0 {
		goto bO
	}
	db = bJ
bP:
	nI = m.G1
	if nI == 0 {
		dt = db
		Z = S
		P = T
		af = U
		aa = V
		D = W
		Q = X
		goto bQ
	}
	fW = db
	an = S
	B = T
	ao = U
	bK = V
	C = W
	O = X
bR:
	nJ = m.G1
	if nJ != 0 {
		goto bS
	}
	bL = c + 88
bT:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(f == 14) != 0 {
		goto bU
	}
	f6 = bL
bV:
	oh = m.G1
	if oh == 0 {
		goto bW
	}
	bN = f6
bX:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(f == 15) != 0 {
		goto bY
	}
	H = bN
bZ:
	oP = m.G1
	if oP == 0 {
		goto b0
	}
	bP = bK
b1:
	oR = m.G1
	if oR == 0 {
		goto b2
	}
	bQ = H
	bR = an
	dh = ao
	di = bP
b3:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(f == 16) != 0 {
		goto b4
	}
b5:
	oW = m.G1
	if oW == 0 {
		goto b6
	}
	Y = bQ
	aD = bR
	aE = dh
	gk = di
b7:
	oX = m.G1
	if oX == 0 {
		goto b8
	}
	bS = gk
b9:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(f == 17) != 0 {
		goto ca
	}
	dj = bS
cb:
	o2 = m.G1
	if o2 == 0 {
		goto cc
	}
	gn = dj
cd:
	aS = Y
	aq = aD
	ar = B
	as = aE
	aT = gn
	at = C
	au = O
c:
	o3 = m.G1
	if o3 == 0 {
		goto ce
	}
	z = aS
	bT = aT
cf:
	o4 = m.G1
	if o4 == 0 {
		goto cg
	}
	ds = bT
ch:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(f == 18) != 0 {
		goto ci
	}
	gB = z
cj:
	aV = gB
	bY = ds
n:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(f == 19) != 0 {
		goto ck
	}
	gC = aV
cl:
	dt = gC
	Z = aq
	P = ar
	af = as
	aa = bY
	D = at
	Q = au
bQ:
	pP = m.G1
	if pP == 0 {
		goto cm
	}
	du = dt
cn:
	pQ = m.G1
	if pQ == 0 {
		goto co
	}
	b0 = du
cp:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(f == 20) != 0 {
		goto cq
	}
cr:
	gK = b0
cs:
	qn = m.G1
	if qn == 0 {
		goto ct
	}
	b2 = gK
cu:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(f == 21) != 0 {
		goto cv
	}
	gT = b2
cw:
	q1 = m.G1
	if q1 == 0 {
		goto cx
	}
	b6 = gT
	b7 = af
cy:
	q2 = m.G1
	if q2 == 0 {
		goto cz
	}
	gV = P
cA:
	gW = b6
	gX = Z
	gY = gV
	gZ = b7
	g0 = aa
	g1 = D
	g2 = Q
cB:
	q3 = m.G1
	if q3 == 0 {
		goto cC
	}
	g3 = gY
cD:
	b8 = gW
	b9 = gX
	aF = g3
	aW = gZ
	aX = g0
	aY = g1
	aZ = g2
o:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(f == 22) != 0 {
		goto cE
	}
	he = b9
cF:
	rF = m.G1
	if rF == 0 {
		goto cG
	}
	cb = b8
	cc = he
cH:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(f == 23) != 0 {
		goto cI
	}
	hj = aW
cJ:
	ce = cb
	cf = cc
	cg = aF
	a2 = hj
	ch = aX
	ci = aY
	cj = s
	ck = aZ
d:
	sb = m.G1
	if sb == 0 {
		goto cK
	}
	dN = ce
	hk = cf
	dO = cg
	hl = a2
	dP = ch
	cl = ci
	dQ = cj
	dR = ck
cL:
	sc = m.G1
	if sc == 0 {
		goto cM
	}
	cm = dN
	cn = hk
	dS = hl
cN:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(f == 24) != 0 {
		goto cO
	}
cP:
	sh = m.G1
	if sh == 0 {
		goto cQ
	}
	dT = cm
	ho = cn
	dU = dO
	hp = dS
	dV = dP
	co = cl
	dW = dQ
	dX = dR
cR:
	si = m.G1
	if si == 0 {
		goto cS
	}
	cp = dT
	cq = ho
	dY = hp
cT:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(f == 25) != 0 {
		goto cU
	}
cV:
	sn = m.G1
	if sn == 0 {
		goto cW
	}
	hs = cp
	ht = cq
	cr = dU
	dZ = dY
	d0 = dV
	d1 = co
	d2 = dW
	d3 = dX
cX:
	so = m.G1
	if so == 0 {
		goto cY
	}
	cs = hs
	ct = ht
cZ:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(f == 26) != 0 {
		goto c0
	}
c1:
	st = m.G1
	if st == 0 {
		goto c2
	}
	hu = cs
	hv = ct
	d4 = cr
	hw = dZ
	hx = d0
	d5 = d1
	hy = d2
	hz = d3
c3:
	su = m.G1
	if su == 0 {
		goto c4
	}
	d6 = hv
	hC = hw
c5:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(f == 27) != 0 {
		goto c6
	}
c7:
	sz = m.G1
	if sz == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hG = 1
	sJ = m.G1
	if sJ == hG {
		hI = hD
		hJ = hE
		hK = hG
		goto j
	}
	hH = hF
	goto aj
aA:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 40
	iJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(J)))
	iL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(J)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(J)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(J)+24))
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+28))
	iR = *(*int32)(unsafe.Add(a, uint32(J)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(J)+36))
	iT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	em = iT
	ag = iK
	en = iL
	av = iM
	eo = iO
	w = iN
	x = iP
	A = iQ
	y = iR
	ep = iS
	goto aB
a:
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = r
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + 4
	sF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = ax
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 40
	hD = g
	hE = h
	hF = 0
	goto p
aC:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	f = i0
	goto aD
aE:
	i2 = m.G0
	eq = i2 - 192
	m.G0 = eq
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cv&8192 != 0 {
		goto c9
	}
	es = ag + 12
	i3 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = es
	eu = i3
da:
	aG = et
	c = eq
	aw = cv
	ax = eu
	goto aF
c9:
	er = int32(uint32(cv) >> 15)
	et = er
	eu = er & 127
	goto da
aG:
	switch ax {
	case 0:
	case 1:
		K = aG
		a8 = ag
		cG = aw
		goto aO
	default:
		cW = aG
		br = ag
		fg = av
		bs = aw
		goto be
	}
	goto aH
aI:
	ew = 0
	i6 = m.G1
	if i6 == 2 {
		goto db
	}
	a6 = 16974666
	cx = 4
	ex = ew
dc:
	je = m.G1
	if je == 2 {
		goto dd
	}
	ey = ew
de:
	jl = m.G1
	if jl == 0 {
		goto df
	}
	cy = ex
dg:
	jn = m.G1
	ez = 0
	if base.B2i32(jn == ez)|base.B2i32(ey == ez) != 0 {
		goto dh
	}
	eB = a6
di:
	jq = m.G1
	if jq == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jA = m.G1
	if jA == 1 {
		g = e
		h = d
		i = aG
		j = ag
		k = av
		l = aw
		n = w
		o = x
		p = A
		q = y
		r = 0
		goto a
	}
	cA = eC
	goto aJ
db:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 12
	ja = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(cw)))
	jc = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	a6 = jb
	cx = jc
	ex = jd
	goto dc
dk:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = eA
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = a6
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cy
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 12
	eC = 0
	goto q
dd:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	ey = jk
	goto de
df:
	jm = *(*int32)(unsafe.Add(a, _consts[17]))
	cy = jm
	goto dg
dh:
	eA = 0
	m.StepsLeft = b - 1
	jo = Fn7546(m, cy, a6, cx, eA)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		goto dk
	}
	eB = jo
	goto di
dj:
	eC = eB
	goto q
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cA
	jC = *(*int32)(unsafe.Add(a, _consts[48]))
	aH = jC
	aI = c + 96
	goto aL
aM:
	jE = m.G1
	if jE == 2 {
		goto dl
	}
	a7 = 1
	cC = aI
	cD = aH
dm:
	jM = m.G1
	jN = m.G1
	if jN == 2 {
		goto dn
	}
	eD = 0
do:
	if base.B2i32(jM == 0)|base.B2i32(eD == 0) != 0 {
		goto dp
	}
	eF = a7
dq:
	jW = m.G1
	if jW == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eH = 1
	j6 = m.G1
	if j6 == eH {
		g = e
		h = d
		i = aH
		j = aI
		k = av
		l = aw
		n = w
		o = x
		p = A
		q = y
		r = eH
		goto a
	}
	cF = eG
	goto aN
dl:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 12
	jI = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	jK = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	a7 = jJ
	cC = jK
	cD = jL
	goto dm
ds:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = eE
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = a7
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cD
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 12
	eG = 0
	goto r
dn:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	eD = jT
	goto do
dp:
	eE = 0
	m.StepsLeft = b - 1
	jU = Fn6080(m, a7, cC, cD, eE)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto ds
	}
	eF = jU
	goto dq
dr:
	eG = eF
	goto r
aP:
	m.StepsLeft = b - 1
	j9 = Fn3081(m, a8, 0)
	a = m.M
	b = m.StepsLeft
	t = j9
	goto aQ
aR:
	m.StepsLeft = b - 1
	kb = Fn6089(m, t, 6, 16832393, 16832130)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = e
		h = d
		i = K
		j = a8
		k = t
		l = cG
		n = w
		o = x
		p = A
		q = y
		r = 2
		goto a
	}
	ah = kb
	goto aS
aT:
	ke = base.B2i32(ah != 2)
	if ah != 2 {
		ce = K
		cf = ke
		cg = t
		a2 = ah
		ch = w
		ci = x
		cj = A
		ck = y
		goto d
	}
	a9 = base.B2i32(t&255 == 14)
	goto aU
aV:
	if a9 != 0 {
		eJ = a9
		goto s
	}
	kg = base.B2i32(t == 0)
	if t == 0 {
		cN = kg
		goto t
	}
	eI = t & 3
	if eI != 0 {
		cN = eI
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = kh&31 - 5
	switch ba {
	case 0:
		be = ba
		aK = t
		goto m
	default:
		cN = ba
	case 15:
		eJ = ba
		goto s
	}
t:
	cO = cN
	goto aW
s:
	aJ = 0
	ki = m.G0
	cH = ki - 16
	if t == aJ {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	kj = *(*int32)(unsafe.Add(a, uint32(t)))
	if kj&31 != 20 {
		goto e
	}
	kk = *(*int32)(unsafe.Add(a, uint32(t+16)))
	cM = kk
u:
	be = eJ
	aK = cM
	goto m
e:
	if 44799 < uint32(t) {
		goto dt
	}
	eK = 8
du:
	bb = int32(uint32(t) >> (uint(eK) % 32))
	if bb == 0 {
		cL = aJ
		goto v
	}
	kl = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(kl) <= uint32(bb) {
		cL = aJ
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = cI
	eL = cI + 20
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cI+16))))
	if km&1 == 0 {
		goto dv
	}
	cJ = eL
dw:
	eM = int32(uint32(bb) >> 9)
	ko = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if uint32(ko) <= uint32(eM) {
		bc = aJ
		goto w
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(kp+eM<<2)))
	if cK == 0 {
		bc = aJ
		goto w
	}
	eN = cK + 20
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(cK+16))))
	if kq&1 != 0 {
		goto dx
	}
	kr = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = kr
dy:
	bc = eO + bb&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cH + 12
	if bc == 0 {
		goto dz
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cL = ks
v:
	cM = cL
	goto u
dt:
	eK = 12
	goto du
dv:
	kn = *(*int32)(unsafe.Add(a, uint32(eL)))
	cJ = kn
	goto dw
dx:
	eO = eN
	goto dy
dz:
	cM = 0
	goto u
aX:
	ku = m.G1
	if ku == 2 {
		goto dA
	}
	bd = t
dB:
	kB = m.G1
	kC = m.G1
	if kC == 2 {
		goto dC
	}
	eP = 0
dD:
	if base.B2i32(kB == 0)|base.B2i32(eP == 0) != 0 {
		goto dE
	}
	eQ = bd
dF:
	kL = m.G1
	if kL == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kW = m.G1
	if kW == 1 {
		g = e
		h = d
		i = K
		j = cO
		k = t
		l = ah
		n = w
		o = x
		p = A
		q = y
		r = 3
		goto a
	}
	eT = eS
	goto aY
dA:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 4
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	bd = kA
	goto dB
dH:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	eR = 4
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + eR
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = bd
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + eR
	eS = 0
	goto x
dC:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	eP = kI
	goto dD
dE:
	m.StepsLeft = b - 1
	kJ = Fn6088(m, bd, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto dH
	}
	eQ = kJ
	goto dF
dG:
	eS = eQ
	goto x
aZ:
	m.StepsLeft = b - 1
	kY = Fn6976(m, aK)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		g = e
		h = d
		i = K
		j = be
		k = aK
		l = ah
		n = w
		o = x
		p = A
		q = y
		r = 4
		goto a
	}
	ad = kY
	goto a0
a1:
	k1 = *(*int32)(unsafe.Add(a, _consts[48]))
	eU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eU
	bf = eU
	bg = k1
	goto a2
a3:
	cP = 0
	k3 = m.G1
	if k3 == 2 {
		goto dI
	}
	cQ = bf
	bh = bg
	bi = 6
	bj = 424
	eV = cP
	eW = cP
dJ:
	le = m.G1
	if le == 2 {
		goto dK
	}
	cR = cP
dL:
	ll = m.G1
	if ll == 0 {
		goto dM
	}
	bk = cQ
	bl = eV
	cT = eW
dN:
	lq = m.G1
	eY = 0
	if base.B2i32(lq == eY)|base.B2i32(cR == eY) != 0 {
		goto dO
	}
	ae = bk
dP:
	lt = m.G1
	lu = m.G1
	if lu != 0 {
		goto dQ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if ae&3 != 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bm&31 != 26 {
		goto f
	}
	if bm&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm & -131078
	e2 = bm
	e3 = e0
dR:
	lw = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	e4 = e2
	e5 = e3
	e6 = base.B2i32(lw&64 == 0)
dS:
	if e6 != 0 {
		goto dT
	}
	e7 = 1
dU:
	if e7 != 0 {
		goto dV
	}
dW:
	lz = m.G1
	if lz == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lJ = m.G1
	if lJ == 1 {
		g = e
		h = d
		i = K
		j = bf
		k = ad
		l = bg
		n = w
		o = x
		p = A
		q = y
		r = 5
		goto a
	}
	ai = fd
	goto a4
dI:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 24
	k7 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	k9 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	la = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	ld = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cQ = k8
	bh = ld
	bi = k9
	bj = la
	eV = lb
	eW = lc
	goto dJ
z:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = fc
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(az))) = e9
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = cT
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 24
	fd = 0
	goto y
dK:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	cR = lk
	goto dL
dM:
	lm = m.G0
	cS = lm - 16
	m.G0 = cS
	eX = 12
	ln = *(*int32)(unsafe.Add(a, uint32(cQ+28)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln+eX)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo+328)))
	bk = lp
	bl = cS
	cT = cS + eX
	goto dN
dO:
	eZ = 1
	m.StepsLeft = b - 1
	lr = Fn4454(m, bk, bh, bi, eZ, bj, cT)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == eZ {
		e9 = bk
		fa = bi
		fb = bj
		fc = 0
		goto z
	}
	ae = lr
	goto dP
dQ:
	e4 = bi
	e5 = bj
	e6 = bh
	goto dS
f:
	bn = int32(uint32(e0-12) >> 2)
	cU = 127
	lv = base.B2i32(uint32(bn) < uint32(cU))
	if uint32(bn) < uint32(cU) {
		goto dY
	}
	e1 = cU
dZ:
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = e1<<19 | 1610612736
	e2 = lv
	e3 = bn
	goto dR
dY:
	e1 = bn
	goto dZ
dT:
	e7 = lt
	goto dU
dV:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(cR == 1) != 0 {
		goto d0
	}
d1:
	goto dW
d0:
	m.StepsLeft = b - 1
	Fn4455(m, ae)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	ly = m.G1
	if ly == e8 {
		e9 = ae
		fa = e4
		fb = e5
		fc = e8
		goto z
	}
	goto d1
dX:
	m.G0 = bl + 16
	fd = ae
	goto y
a5:
	fe = 0
	base.MemoryFill(m, ai+12, fe, int32(408))
	ff = c + 96
	base.MemoryFill(m, ff, fe, int32(90))
	bo = ff
	goto a6
a7:
	cV = 0
	m.StepsLeft = b - 1
	lM = Fn6963(m, ai, ad, cV, bo, cV, cV)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		g = e
		h = d
		i = K
		j = bo
		k = ad
		l = ai
		n = w
		o = x
		p = A
		q = y
		r = 6
		goto a
	}
	bp = lM
	goto a8
a9:
	lP = base.B2i32(bp == 0)
	if bp == 0 {
		ce = K
		cf = lP
		cg = ad
		a2 = ai
		ch = w
		ci = x
		cj = A
		ck = y
		goto d
	}
	bq = c + 96
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn6964(m, ad, 0, bq)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		g = e
		h = d
		i = K
		j = bq
		k = ad
		l = ai
		n = w
		o = x
		p = A
		q = y
		r = 7
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bt = fg
	goto bg
bh:
	aA = 0
	lV = m.G1
	if lV == 2 {
		goto d2
	}
	bu = aA
	fh = aA
	fi = aA
	fj = aA
	fk = aA
d3:
	l7 = m.G1
	if l7 == 2 {
		goto d4
	}
	bv = aA
d5:
	me = m.G1
	if me == 0 {
		goto d6
	}
	aM = fh
	aN = fi
	aO = fj
	bw = fk
d7:
	mi = m.G1
	if mi == 0 {
		goto d8
	}
	bx = bu
d9:
	mj = m.G1
	fp = 0
	if base.B2i32(mj == fp)|base.B2i32(bv == fp) != 0 {
		goto ea
	}
	aP = aM
eb:
	mm = m.G1
	if mm == 0 {
		goto ec
	}
	aB = bx
	fr = aP
ed:
	mn = m.G1
	if mn == 0 {
		goto ee
	}
	by = fr
ef:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(bv == 1) != 0 {
		goto eg
	}
	aC = by
eh:
	mr = m.G1
	if mr == 0 {
		goto ei
	}
	cY = aN
ej:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(bv == 2) != 0 {
		goto ek
	}
	cZ = aB
el:
	mv = m.G1
	if mv == 0 {
		goto em
	}
en:
	fv = aC
eo:
	mx = m.G1
	if mx == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mH = m.G1
	if mH == 1 {
		g = e
		h = d
		i = cW
		j = br
		k = bt
		l = bs
		n = w
		o = x
		p = A
		q = y
		r = 8
		goto a
	}
	s = fw
	goto bi
d2:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 20
	lZ = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	l3 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	l6 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bu = l2
	fh = l6
	fi = l3
	fj = l4
	fk = l5
	goto d3
g:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = c3
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c0
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bw
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 20
	fw = 0
	goto A
d4:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	bv = md
	goto d5
d6:
	mf = m.G0
	fl = mf - 16
	m.G0 = fl
	fm = bu + 17
	fn = 24
	if uint32(fn) < uint32(fm) {
		goto eq
	}
	cX = fn
er:
	m.StepsLeft = b - 1
	mg = Fn4573(m, cX)
	a = m.M
	b = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, _consts[17]))
	aM = base.B2i32(mg == 0)
	aN = cX
	aO = fl
	bw = mh
	goto d7
eq:
	cX = fm
	goto er
d8:
	if aM != 0 {
		aB = bu
		fr = aM
		goto ed
	}
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = fo
	bx = fo
	goto d9
ea:
	m.StepsLeft = b - 1
	mk = Fn4456(m, bx, bw, 5, aN)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		c0 = bx
		c1 = aM
		c2 = aN
		c3 = 0
		goto g
	}
	aP = mk
	goto eb
ec:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+16))) = uint8(fq)
	*(*int32)(unsafe.Add(a, uint32(aP+12))) = fq
	fv = aP
	goto eo
ee:
	fs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = fs
	by = fs
	goto ef
eg:
	m.StepsLeft = b - 1
	mp = Fn4456(m, by, bw, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ft = 1
	mq = m.G1
	if mq == ft {
		c0 = aB
		c1 = by
		c2 = aN
		c3 = ft
		goto g
	}
	aC = mp
	goto eh
ei:
	*(*int32)(unsafe.Add(a, uint32(aC+20))) = aB
	*(*int64)(unsafe.Add(a, uint32(aC+12))) = 0
	cY = aC + 16
	goto ej
ek:
	fu = 1
	m.StepsLeft = b - 1
	mt = Fn4611(m, aB, fu)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == fu {
		c0 = aB
		c1 = aC
		c2 = cY
		c3 = 2
		goto g
	}
	cZ = mt
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	mw = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(mw)
	goto en
ep:
	m.G0 = aO + 16
	fw = fv
	goto A
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = s
	bz = base.B2i32(ax <= 0)
	goto bk
bl:
	if bz != 0 {
		gW = bz
		gX = br
		gY = bt
		gZ = bs
		g0 = w
		g1 = x
		g2 = y
		goto cB
	}
	c4 = 0
	fx = c4
	fy = c4
	fz = c4
	goto bm
bo:
	m.StepsLeft = b - 1
	fC = Fn3081(m, L, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fC
	bA = fC
	aj = base.B2i32(E == 0)
	goto bp
bq:
	fD = mL
	goto br
bs:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(f == 9) != 0 {
		goto es
	}
	fE = bA
et:
	mP = m.G1
	if mP != 0 {
		goto eu
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fF = mQ
ev:
	bB = fF
	goto bt
es:
	m.StepsLeft = b - 1
	mN = Fn7626(m, s, 16777336)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		g = e
		h = d
		i = bA
		j = L
		k = u
		l = E
		n = aj
		o = v
		p = s
		q = F
		r = 9
		goto a
	}
	fE = mN
	goto et
eu:
	fF = fE
	goto ev
bu:
	m.StepsLeft = b - 1
	mS = Fn6089(m, bB, 6, 16832393, 16832130)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		g = e
		h = d
		i = bB
		j = L
		k = u
		l = E
		n = aj
		o = v
		p = s
		q = F
		r = 10
		goto a
	}
	bC = mS
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bC
	bD = base.B2i32(bC == 2)
	goto bx
by:
	if bD != 0 {
		fW = bD
		an = L
		B = u
		ao = E
		bK = aj
		C = v
		O = F
		goto bR
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bE = mW
	goto bz
bA:
	fG = 0
	mY = m.G1
	if mY == 2 {
		goto ew
	}
	bF = bE
	fI = fG
ex:
	m5 = m.G1
	if m5 != 0 {
		goto ey
	}
	c5 = 0
ez:
	m6 = m.G1
	m7 = m.G1
	if m7 == 2 {
		goto eA
	}
	fJ = fG
eB:
	if base.B2i32(m6 == 0)|base.B2i32(fJ == 0) != 0 {
		goto eC
	}
	c6 = bF
eD:
	ng = m.G1
	if ng == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ns = m.G1
	if ns == 1 {
		g = e
		h = d
		i = bE
		j = L
		k = u
		l = E
		n = aj
		o = v
		p = s
		q = F
		r = 11
		goto a
	}
	G = fM
	goto bB
eF:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = 0
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bF
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = c5
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 8
	fM = 0
	goto B
ew:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 8
	m2 = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(fH)))
	m4 = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	bF = m3
	fI = m4
	goto ex
ey:
	c5 = fI
	goto ez
eA:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	fJ = nd
	goto eB
eC:
	m.StepsLeft = b - 1
	ne = Fn3562(m, bF)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		goto eF
	}
	c6 = ne
	goto eD
eE:
	if c6 < 0 {
		c7 = c5
		goto C
	}
	fK = c6 & 16777215
	nh = *(*int32)(unsafe.Add(a, _consts[41]))
	if nh <= fK {
		c7 = 0
		goto C
	}
	ni = *(*int32)(unsafe.Add(a, uint32(fK<<4)+uint32(_consts[42])))
	c7 = ni
C:
	fM = c7
	goto B
bC:
	nu = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bG = base.B2i32(nu != 1)
	goto bD
bE:
	if bG == 0 {
		goto eG
	}
	fP = bG
eH:
	if u == 0 {
		goto eI
	}
	fQ = base.B2i32(G == u)
	if G == u {
		am = G
		S = L
		T = u
		U = E
		V = fQ
		W = v
		X = F
		goto b
	}
	fR = 4
	fS = *(*int32)(unsafe.Add(a, uint32(G+fR)))
	nw = *(*int32)(unsafe.Add(a, uint32(u+fR)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nw
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fS
	nx = *(*int32)(unsafe.Add(a, _consts[18]))
	bH = c + 80
	bI = nx
	c8 = fS
	c9 = fQ
	goto bF
eG:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(G+71))))
	fO = base.B2i32(fN&1 == 0)
	if fN&1 == 0 {
		N = G
		ak = L
		al = E
		fT = fO
		goto bJ
	}
	fP = fO
	goto eH
eI:
	am = G
	S = L
	T = G
	U = E
	V = fP
	W = v
	X = F
	goto b
bG:
	m.StepsLeft = b - 1
	Fn3987(m, bI, 16814592, bH)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		g = e
		h = d
		i = bH
		j = bI
		k = u
		l = c8
		n = c9
		o = v
		p = s
		q = F
		r = 12
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aR == 0 {
		goto eJ
	}
	if aR&3 != 0 {
		goto eK
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aR)))
	da = nC & 65536
	if da == 0 {
		goto eL
	}
	if v == 0 {
		goto eM
	}
	fU = base.B2i32(N != v)
	if N != v {
		dN = N
		hk = ak
		dO = u
		hl = al
		dP = fU
		cl = v
		dQ = s
		dR = F
		goto cL
	}
	fV = fU
	goto bL
eJ:
	am = N
	S = ak
	T = u
	U = al
	V = aR
	W = v
	X = 1
	goto b
eK:
	am = N
	S = ak
	T = u
	U = al
	V = aR
	W = v
	X = 1
	goto b
eL:
	am = N
	S = ak
	T = u
	U = al
	V = da
	W = v
	X = 1
	goto b
eM:
	am = N
	S = ak
	T = u
	U = al
	V = da
	W = N
	X = F
	goto b
bM:
	nE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bJ = nE
	goto bN
bO:
	m.StepsLeft = b - 1
	nG = Fn7038(m, bJ, -1)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		g = e
		h = d
		i = bJ
		j = S
		k = T
		l = U
		n = V
		o = W
		p = s
		q = X
		r = 13
		goto a
	}
	db = nG
	goto bP
bS:
	bL = fW
	goto bT
bU:
	dc = 0
	nL = m.G1
	if nL == 2 {
		goto eN
	}
	bM = bL
	fY = dc
eO:
	nS = m.G1
	if nS == 2 {
		goto eP
	}
	fZ = dc
eQ:
	nZ = m.G1
	if nZ == 0 {
		goto eR
	}
	ap = fY
	f1 = dc
eS:
	n0 = m.G1
	if n0 == 0 {
		goto eT
	}
eU:
	n2 = m.G1
	f2 = 0
	if base.B2i32(n2 == f2)|base.B2i32(fZ == f2) != 0 {
		goto eV
	}
	dd = ap
eW:
	n5 = m.G1
	if n5 == 0 {
		goto eX
	}
eY:
	f3 = dd
eZ:
	n6 = m.G1
	if n6 == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	og = m.G1
	if og == 1 {
		g = e
		h = d
		i = bL
		j = an
		k = B
		l = ao
		n = bK
		o = C
		p = s
		q = O
		r = 14
		goto a
	}
	f6 = f5
	goto bV
eN:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 8
	nP = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(fX)))
	nR = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	bM = nQ
	fY = nR
	goto eO
e1:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = 0
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = bM
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = ap
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 8
	f5 = 0
	goto D
eP:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	fZ = nY
	goto eQ
eR:
	f0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	ap = f0
	f1 = base.B2i32(f0 == 0)
	goto eS
eT:
	if f1 != 0 {
		goto E
	}
	if ap&3 != 0 {
		goto E
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if n1&31 == 5 {
		f3 = ap
		goto eZ
	}
E:
	goto eU
eV:
	m.StepsLeft = b - 1
	n3 = Fn6088(m, ap, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		goto e1
	}
	dd = n3
	goto eW
eX:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dd
	goto eY
e0:
	f5 = f3
	goto D
bW:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bN = oi
	goto bX
bY:
	f7 = 0
	ok = m.G1
	if ok == 2 {
		goto e2
	}
	bO = bN
	f9 = f7
e3:
	or = m.G1
	if or != 0 {
		goto e4
	}
	de = 0
e5:
	os = m.G1
	ot = m.G1
	if ot == 2 {
		goto e6
	}
	ga = f7
e7:
	if base.B2i32(os == 0)|base.B2i32(ga == 0) != 0 {
		goto e8
	}
	df = bO
e9:
	oC = m.G1
	if oC == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oO = m.G1
	if oO == 1 {
		g = e
		h = d
		i = bN
		j = an
		k = B
		l = ao
		n = bK
		o = C
		p = s
		q = O
		r = 15
		goto a
	}
	H = gd
	goto bZ
fb:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = bO
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = de
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 8
	gd = 0
	goto F
e2:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 8
	oo = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(f8)))
	oq = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	bO = op
	f9 = oq
	goto e3
e4:
	de = f9
	goto e5
e6:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 4
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	ga = oz
	goto e7
e8:
	m.StepsLeft = b - 1
	oA = Fn3562(m, bO)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		goto fb
	}
	df = oA
	goto e9
fa:
	if df < 0 {
		dg = de
		goto G
	}
	gb = df & 16777215
	oD = *(*int32)(unsafe.Add(a, _consts[41]))
	if oD <= gb {
		dg = 0
		goto G
	}
	oE = *(*int32)(unsafe.Add(a, uint32(gb<<4)+uint32(_consts[42])))
	dg = oE
G:
	gd = dg
	goto F
b0:
	oQ = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bP = base.B2i32(oQ != 1)
	goto b1
b2:
	if bP == 0 {
		goto fc
	}
	gg = bP
fd:
	if B == 0 {
		goto fe
	}
	gh = base.B2i32(H == B)
	if H == B {
		aS = H
		aq = an
		ar = B
		as = ao
		aT = gh
		at = C
		au = O
		goto c
	}
	gi = 4
	gj = *(*int32)(unsafe.Add(a, uint32(H+gi)))
	oS = *(*int32)(unsafe.Add(a, uint32(B+gi)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gj
	oT = *(*int32)(unsafe.Add(a, _consts[18]))
	bQ = c + 48
	bR = oT
	dh = gj
	di = gh
	goto b3
fc:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(H+71))))
	gf = base.B2i32(ge&1 == 0)
	if ge&1 == 0 {
		Y = H
		aD = an
		aE = ao
		gk = gf
		goto b7
	}
	gg = gf
	goto fd
fe:
	aS = H
	aq = an
	ar = H
	as = ao
	aT = gg
	at = C
	au = O
	goto c
b4:
	m.StepsLeft = b - 1
	Fn3987(m, bR, 16814592, bQ)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		g = e
		h = d
		i = bQ
		j = bR
		k = B
		l = dh
		n = di
		o = C
		p = s
		q = O
		r = 16
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	oY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bS = oY
	goto b9
ca:
	m.StepsLeft = b - 1
	o0 = Fn7536(m, bS)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		g = e
		h = d
		i = Y
		j = aD
		k = B
		l = aE
		n = bS
		o = C
		p = s
		q = O
		r = 17
		goto a
	}
	dj = o0
	goto cb
cc:
	gl = 0
	dk = base.B2i32(dj == gl)
	if dk == gl {
		goto ff
	}
	if C == 0 {
		goto fg
	}
	gm = base.B2i32(Y != C)
	if Y != C {
		dT = Y
		ho = aD
		dU = B
		hp = aE
		dV = gm
		co = C
		dW = s
		dX = O
		goto cR
	}
	gn = gm
	goto cd
ff:
	aS = Y
	aq = aD
	ar = B
	as = aE
	aT = dk
	at = C
	au = 1
	goto c
fg:
	aS = Y
	aq = aD
	ar = B
	as = aE
	aT = dk
	at = Y
	au = O
	goto c
ce:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	z = gp
	bT = base.B2i32(gp&255 == 14)
	goto cf
cg:
	if bT != 0 {
		gr = bT
		goto H
	}
	o5 = base.B2i32(z == 0)
	if z == 0 {
		dr = o5
		goto I
	}
	gq = z & 3
	if gq != 0 {
		dr = gq
		goto I
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(z)))
	bU = o6&31 - 5
	switch bU {
	case 0:
		aV = z
		bY = bU
		goto n
	default:
		dr = bU
	case 15:
		gr = bU
		goto H
	}
I:
	ds = dr
	goto ch
H:
	aU = 0
	o7 = m.G0
	dl = o7 - 16
	if z == aU {
		goto h
	}
	if z&3 != 0 {
		goto h
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if o8&31 != 20 {
		goto h
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dq = o9
J:
	aV = dq
	bY = gr
	goto n
h:
	if 44799 < uint32(z) {
		goto fh
	}
	gs = 8
fi:
	bV = int32(uint32(z) >> (uint(gs) % 32))
	if bV == 0 {
		dp = aU
		goto K
	}
	pa = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(pa) <= uint32(bV) {
		dp = aU
		goto K
	}
	dm = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dm
	gt = dm + 20
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dm+16))))
	if pb&1 == 0 {
		goto fj
	}
	dn = gt
fk:
	gu = int32(uint32(bV) >> 9)
	pd = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(pd) <= uint32(gu) {
		bW = aU
		goto L
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	do = *(*int32)(unsafe.Add(a, uint32(pe+gu<<2)))
	if do == 0 {
		bW = aU
		goto L
	}
	gv = do + 20
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(do+16))))
	if pf&1 != 0 {
		goto fl
	}
	pg = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = pg
fm:
	bW = gw + bV&511<<3 + 8
L:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = dl + 12
	if bW == 0 {
		goto fn
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	dp = ph
K:
	dq = dp
	goto J
fh:
	gs = 12
	goto fi
fj:
	pc = *(*int32)(unsafe.Add(a, uint32(gt)))
	dn = pc
	goto fk
fl:
	gw = gv
	goto fm
fn:
	dq = 0
	goto J
ci:
	pj = m.G1
	if pj == 2 {
		goto fo
	}
	bX = z
fp:
	pq = m.G1
	pr = m.G1
	if pr == 2 {
		goto fq
	}
	gx = 0
fr:
	if base.B2i32(pq == 0)|base.B2i32(gx == 0) != 0 {
		goto fs
	}
	gy = bX
ft:
	pA = m.G1
	if pA == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	pL = m.G1
	if pL == 1 {
		g = e
		h = d
		i = z
		j = aq
		k = ar
		l = as
		n = ds
		o = at
		p = s
		q = au
		r = 18
		goto a
	}
	gB = gA
	goto cj
fo:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	bX = pp
	goto fp
fv:
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = 0
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + gz
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = bX
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + gz
	gA = 0
	goto M
fq:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	gx = px
	goto fr
fs:
	m.StepsLeft = b - 1
	py = Fn6088(m, bX, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		goto fv
	}
	gy = py
	goto ft
fu:
	gA = gy
	goto M
ck:
	m.StepsLeft = b - 1
	pN = Fn6976(m, aV)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		g = e
		h = d
		i = aV
		j = aq
		k = ar
		l = as
		n = bY
		o = at
		p = s
		q = au
		r = 19
		goto a
	}
	gC = pN
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dt
	gD = 0
	bZ = base.B2i32(P == gD)
	if bZ == gD {
		goto fw
	}
fx:
	du = bZ
	goto cn
fw:
	if Q != 0 {
		hs = bZ
		ht = Z
		cr = P
		dZ = af
		d0 = aa
		d1 = D
		d2 = s
		d3 = Q
		goto cX
	}
	if D != 0 {
		hu = bZ
		hv = Z
		d4 = P
		hw = af
		hx = aa
		d5 = D
		hy = s
		hz = Q
		goto c3
	}
	goto fx
co:
	if af != 0 {
		gK = du
		goto cs
	}
	pR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b0 = pR
	goto cp
cq:
	pT = m.G1
	if pT == 2 {
		goto fy
	}
	dv = s
	b1 = b0
fz:
	p0 = m.G1
	if p0 == 2 {
		goto fA
	}
	dw = 0
fB:
	p7 = m.G1
	gF = 0
	if base.B2i32(p7 == gF)|base.B2i32(dw == gF) != 0 {
		goto fC
	}
	dx = b1
fD:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(dw == 1) != 0 {
		goto fE
	}
N:
	qm = m.G1
	if qm == 1 {
		g = e
		h = d
		i = b0
		j = Z
		k = P
		l = af
		n = aa
		o = D
		p = s
		q = Q
		r = 20
		goto a
	}
	goto cr
fy:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 8
	pX = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = *(*int32)(unsafe.Add(a, uint32(gE)))
	pZ = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	dv = pY
	b1 = pZ
	goto fz
O:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = gI
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dv
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = gH
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 8
	goto N
fA:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	dw = p6
	goto fB
fC:
	m.StepsLeft = b - 1
	p8 = Fn3562(m, b1)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		gH = b1
		gI = 0
		goto O
	}
	dx = p8
	goto fD
fE:
	m.StepsLeft = b - 1
	qb = Fn3591(m, dv, dx)
	a = m.M
	b = m.StepsLeft
	gG = 1
	qc = m.G1
	if qc == gG {
		gH = dx
		gI = gG
		goto O
	}
	goto N
ct:
	qo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b2 = qo
	goto cu
cv:
	dy = 0
	qq = m.G1
	if qq == 2 {
		goto fF
	}
	dA = s
	ab = b2
	gL = dy
fG:
	qy = m.G1
	if qy == 2 {
		goto fH
	}
	dB = dy
fI:
	qF = m.G1
	if qF == 0 {
		goto fJ
	}
	gM = dy
	b3 = gL
fK:
	qH = m.G1
	if qH == 0 {
		goto fL
	}
fM:
	qJ = m.G1
	gN = 0
	if base.B2i32(qJ == gN)|base.B2i32(dB == gN) != 0 {
		goto fN
	}
	dD = ab
fO:
	qM = m.G1
	if qM == 0 {
		goto fP
	}
fQ:
	b4 = dD
fR:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(dB == 1) != 0 {
		goto fS
	}
	gP = b4
fT:
	qQ = m.G1
	if qQ == 0 {
		goto fU
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	q0 = m.G1
	if q0 == 1 {
		g = e
		h = d
		i = b2
		j = Z
		k = P
		l = af
		n = aa
		o = D
		p = s
		q = Q
		r = 21
		goto a
	}
	gT = gS
	goto cw
fF:
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt - 12
	qu = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = *(*int32)(unsafe.Add(a, uint32(dz)))
	qw = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	dA = qv
	ab = qw
	gL = qx
	goto fG
Q:
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = gR
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 4
	qW = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dA
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = gQ
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = b3
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 12
	gS = 0
	goto P
fH:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 4
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	dB = qE
	goto fI
fJ:
	qG = m.G0
	dC = qG - 16
	m.G0 = dC
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = ab
	gM = base.B2i32(ab == 0)
	b3 = dC
	goto fK
fL:
	if gM != 0 {
		goto R
	}
	if ab&3 != 0 {
		goto R
	}
	qI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if qI&31 == 5 {
		b4 = ab
		goto fR
	}
R:
	goto fM
fN:
	m.StepsLeft = b - 1
	qK = Fn6088(m, ab, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		gQ = ab
		gR = 0
		goto Q
	}
	dD = qK
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = dD
	goto fQ
fS:
	m.StepsLeft = b - 1
	qO = Fn7627(m, dA, b4)
	a = m.M
	b = m.StepsLeft
	gO = 1
	qP = m.G1
	if qP == gO {
		gQ = b4
		gR = gO
		goto Q
	}
	gP = qO
	goto fT
fU:
	m.G0 = b3 + 16
	gS = gP
	goto P
cx:
	b5 = af + 1
	gU = base.B2i32(ax != b5)
	if ax != b5 {
		fA = gU
		L = Z
		u = P
		E = b5
		fB = aa
		v = D
		F = Q
		goto bn
	}
	b6 = gU
	b7 = b5
	goto cy
cz:
	if P != 0 {
		b8 = b6
		b9 = Z
		aF = P
		aW = b7
		aX = aa
		aY = D
		aZ = Q
		goto o
	}
	if D != 0 {
		b8 = b6
		b9 = Z
		aF = D
		aW = b7
		aX = aa
		aY = D
		aZ = Q
		goto o
	}
	gV = D
	goto cA
cC:
	q4 = *(*int32)(unsafe.Add(a, _consts[16]))
	g3 = q4
	goto cD
cE:
	q6 = m.G1
	if q6 == 2 {
		goto fV
	}
	a0 = s
	a1 = aF
fW:
	rd = m.G1
	if rd == 2 {
		goto fX
	}
	dF = 0
fY:
	rk = m.G1
	if a1 != 0 {
		goto fZ
	}
	g5 = 1
f0:
	if g5 != 0 {
		goto f1
	}
	ca = a0
f2:
	rp = m.G1
	if rp == 0 {
		goto f3
	}
	dH = a1
f4:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(dF == 1) != 0 {
		goto f5
	}
	g9 = ca
f6:
	ru = m.G1
	if ru == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	rE = m.G1
	if rE == 1 {
		g = e
		h = d
		i = b8
		j = b9
		k = aF
		l = aW
		n = aX
		o = aY
		p = s
		q = aZ
		r = 22
		goto a
	}
	he = dI
	goto cF
fV:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 8
	ra = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(ra)))
	rb = *(*int32)(unsafe.Add(a, uint32(g4)))
	rc = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	a0 = rb
	a1 = rc
	goto fW
S:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = hc
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = ha
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = hb
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 8
	dI = 0
	goto i
fX:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	dF = rj
	goto fY
fZ:
	g5 = rk
	goto f0
f1:
	rl = m.G1
	g6 = 0
	if base.B2i32(rl == g6)|base.B2i32(dF == g6) != 0 {
		goto f8
	}
	dG = a0
f9:
	ro = m.G1
	if ro == 0 {
		goto ga
	}
	ca = dG
	goto f2
f8:
	g7 = 0
	m.StepsLeft = b - 1
	rm = Fn3591(m, a0, g7)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == 1 {
		ha = a0
		hb = a1
		hc = g7
		goto S
	}
	dG = rm
	goto f9
ga:
	dI = dG
	goto i
f3:
	rq = *(*int32)(unsafe.Add(a, uint32(a1+68)))
	dH = rq & 16777215
	goto f4
f5:
	m.StepsLeft = b - 1
	rs = Fn3591(m, ca, dH)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	rt = m.G1
	if rt == g8 {
		ha = ca
		hb = dH
		hc = g8
		goto S
	}
	g9 = rs
	goto f6
f7:
	dI = g9
	goto i
cG:
	rG = *(*int32)(unsafe.Add(a, _consts[48]))
	cb = rG
	cc = c + 96
	goto cH
cI:
	rI = m.G1
	if rI == 2 {
		goto gb
	}
	cd = 1
	dK = cc
	dL = cb
gc:
	rQ = m.G1
	rR = m.G1
	if rR == 2 {
		goto gd
	}
	hf = 0
ge:
	if base.B2i32(rQ == 0)|base.B2i32(hf == 0) != 0 {
		goto gf
	}
	hh = cd
gg:
	r0 = m.G1
	if r0 == 0 {
		goto gh
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	sa = m.G1
	if sa == 1 {
		g = e
		h = d
		i = cb
		j = cc
		k = aF
		l = aW
		n = aX
		o = aY
		p = s
		q = aZ
		r = 23
		goto a
	}
	hj = hi
	goto cJ
gb:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 12
	rM = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(rM)))
	rN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	rO = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	cd = rN
	dK = rO
	dL = rP
	goto gc
gi:
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = hg
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 + 4
	r6 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = cd
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = dL
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 12
	hi = 0
	goto T
gd:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 4
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	hf = rX
	goto ge
gf:
	hg = 0
	m.StepsLeft = b - 1
	rY = Fn6080(m, cd, dK, dL, hg)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		goto gi
	}
	hh = rY
	goto gg
gh:
	hi = hh
	goto T
cK:
	m.G0 = c + 192
	hD = e
	hE = d
	hF = a2
	goto p
cM:
	hm = 4
	hn = *(*int32)(unsafe.Add(a, uint32(dN+hm)))
	sd = *(*int32)(unsafe.Add(a, uint32(cl+hm)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sd
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hn
	se = *(*int32)(unsafe.Add(a, _consts[18]))
	cm = c - -64
	cn = se
	dS = hn
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn3987(m, cn, 16814592, cm)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		g = e
		h = d
		i = cm
		j = cn
		k = dO
		l = dS
		n = dP
		o = cl
		p = dQ
		q = dR
		r = 24
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	hq = 4
	hr = *(*int32)(unsafe.Add(a, uint32(dT+hq)))
	sj = *(*int32)(unsafe.Add(a, uint32(co+hq)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hr
	sk = *(*int32)(unsafe.Add(a, _consts[18]))
	cp = c + 32
	cq = sk
	dY = hr
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn3987(m, cq, 16814592, cp)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		g = e
		h = d
		i = cp
		j = cq
		k = dU
		l = dY
		n = dV
		o = co
		p = dW
		q = dX
		r = 25
		goto a
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	sp = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sp
	sq = *(*int32)(unsafe.Add(a, _consts[18]))
	cs = c + 16
	ct = sq
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn3987(m, ct, 16816804, cs)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		g = e
		h = d
		i = cs
		j = ct
		k = cr
		l = dZ
		n = d0
		o = d1
		p = d2
		q = d3
		r = 26
		goto a
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	hA = 4
	hB = *(*int32)(unsafe.Add(a, uint32(d5+hA)))
	sv = *(*int32)(unsafe.Add(a, uint32(d4+hA)))
	*(*int32)(unsafe.Add(a, uint32(c))) = sv
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hB
	sw = *(*int32)(unsafe.Add(a, _consts[18]))
	d6 = sw
	hC = hB
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3987(m, d6, 16814592, c)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		g = e
		h = d
		i = hu
		j = d6
		k = d4
		l = hC
		n = hx
		o = d5
		p = hy
		q = hz
		r = 27
		goto a
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b
	return hH
}
func Fn7038(m *base.Module, l0 int32, l1 int32) int32 {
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
	hB = Fn4573(m, cI)
	a = m.M
	b = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ef
	bC = ef
	goto b6
b7:
	m.StepsLeft = b - 1
	hF = Fn4456(m, bC, bB, 5, a2)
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
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ej
	bD = ej
	goto cc
cd:
	m.StepsLeft = b - 1
	hK = Fn4456(m, bD, bB, 8197, 24)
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
	hO = Fn4611(m, aw, el)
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
	h4 = Fn7559(m, a6, 16939700, 2)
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
	iq = Fn3562(m, bE)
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
	it = *(*int32)(unsafe.Add(a, _consts[41]))
	if it <= et {
		cR = 0
		goto m
	}
	iu = *(*int32)(unsafe.Add(a, uint32(et<<4)+uint32(_consts[42])))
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
	i0 = Fn3562(m, bG)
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
	i3 = Fn3591(m, cU, cW)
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
	eW = *(*int32)(unsafe.Add(a, _consts[52]))
	if eW != 0 {
		c6 = eW
		goto q
	}
	eX = *(*int32)(unsafe.Add(a, _consts[0]))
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
	jz = Fn6943(m, Z, aI, c, aH, bO, Y)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if e4 != 0 {
		c7 = e4
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	jJ = *(*int32)(unsafe.Add(a, _consts[53]))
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
	jL = Fn7090(m, aL, bQ, aK, Y, c, bR, 0)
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
	Fn7053(m, bh)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c3
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn9843(m, bh)
	a = m.M
	b = m.StepsLeft
	goto c7
av:
	kk = m.G0
	fc = *(*int32)(unsafe.Add(a, _consts[52]))
	if fc != 0 {
		da = fc
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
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
	kQ = *(*int32)(unsafe.Add(a, _consts[18]))
	bZ = kQ
	goto dl
dm:
	fD = 0
	m.StepsLeft = b - 1
	Fn3987(m, bZ, 16845219, fD)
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
	kV = Fn9834(m, bo)
	a = m.M
	b = m.StepsLeft
	dj = kV
	goto dr
ds:
	m.StepsLeft = b - 1
	kX = Fn7559(m, b0, bo, dj)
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
	le = Fn7559(m, e, b2, fM)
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
	lF = *(*int32)(unsafe.Add(a, _consts[18]))
	b6 = lF
	goto dG
dH:
	fS = 0
	m.StepsLeft = b - 1
	Fn3987(m, b6, 16845219, fS)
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
	lK = Fn9834(m, bp)
	a = m.M
	b = m.StepsLeft
	ds = lK
	goto dM
dN:
	m.StepsLeft = b - 1
	lM = Fn7559(m, b7, bp, ds)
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
	l2 = Fn7559(m, e, 16944685, f0)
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
	l9 = Fn7051(m, f, h, c, g)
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
	Fn7048(m, e, f, N, c, 0, B)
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
	Fn7048(m, e, br, bq, c, 0, B)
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
	mi = Fn7559(m, e, 17012730, f2)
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
	ml = Fn7559(m, e, 16975682, f4)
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
	mp = Fn7559(m, e, 16975682, f5)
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
	ms = *(*int32)(unsafe.Add(a, _consts[54]))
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
	mK = Fn3591(m, bs, ga)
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
	mQ = Fn3591(m, cf, dA)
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
	nm = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	dE = Fn3081(m, nm, dD)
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
	Fn4007(m, 16795137, bu)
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
	nX = Fn8356(m, gw, ck, dK, cj, dI)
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
	n2 = Fn8357(m, dM, bv, dL)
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
	ok = Fn7103(m, c, cn, cm, aa)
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
	oq = Fn7522(m, E, co)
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
	ot = Fn7051(m, f, h, c, g)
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
	Fn7048(m, E, f, U, c, 0, H)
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
	Fn7048(m, E, bw, cr, c, 0, H)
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
	oD = *(*int32)(unsafe.Add(a, _consts[54]))
	cs = oD
	ct = oC
	goto bL
bM:
	gH = 1
	m.StepsLeft = b - 1
	oF = Fn7556(m, E, ct, 17012730, gH, cs)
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
	oI = Fn7559(m, E, ac, ab)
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
	o0 = Fn3562(m, cu)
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
	o3 = Fn3591(m, d0, d2)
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
	ph = *(*int32)(unsafe.Add(a, _consts[4]))
	d3 = ph
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3987(m, d3, 16832379, 0)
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
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, gD, gE, gF, gG, gH, d, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, h, X, l, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, gX, gY, gZ, g0, g1, g2, g3, t, g4, g5, y int32
	var d2, d3, d4, g6, d5, d6, cf, g7, cg, a4, a5, a6, g8, a7, g9, ha int32
	var hb, hc, hd, he, hf, d7, an, d8, a8, a9, ba, hg, bb, hh, hi, hj int32
	var hk, hl, hm, hn, d9, ch, ho, hp, bc, bd, ea, eb, hq, ao, hr, hs int32
	var ec, ht, ed, hu, hv, ee, hw, ef, hx, hy, eg, hz, ci, hA, hB, eh int32
	var be, ap, aq, hC, hD, hE, ei, hF, ej, ek, el, em, cj, bf, en, hG int32
	var bg, hH, eo, hI, hJ, ck, hK, hL, ep, hM, hN, cl, eq, er, hO, cm int32
	var Y, z, A, k, B, C, D, n, u, p, o, q, hP, bh, hQ, hR int32
	var bi, hS, es, cn, hT, hU, co, hV, cp, E, hW, F, hX, hY, hZ, h0 int32
	var h1, h2, e, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, G, et, H, bj, r, ar, bk, v, bl, as, at, au, av, aw int32
	var ax, ij, ik, il, im, in, io, ip, bm, iq, eu, I, ir, is, cq, J int32
	var cr, ev, ew, ay, it, az, cs, ex, ey, ez, iu, ct, eA, iv, bn, cu int32
	var bo, cv, iw, eB, eC, eD, eE, eF, eG, Z, aA, aB, aC, aD, eH, eI int32
	var eJ, cw, cx, eK, aa, cy, ix, cz, iy, eL, iz, cA, cB, cC, cD, iA int32
	var eM, eN, K, i, eO, aE, eP, L, eQ, iB, eR, iC, w, ab, aF, iD int32
	var eS, eT, ac, eU, eV, bp, cE, iE, eW, eX, iF, iG, bq, iH, eY, cF int32
	var cG, cH, iI, eZ, ad, br, ae, bs, iJ, e0, e1, cI, cJ, cK, cL, cM int32
	var iK, e2, cN, e3, e4, aG, N, cO, aH, aI, O, aJ, iL, iM, bt, e5 int32
	var iN, cP, iO, iP, bu, iQ, e6, bv, iR, bw, e7, e8, e9, iS, cQ, fa int32
	var fb, af, fc, fd, fe, ff, fg, fh, fi, fj, fk, iT, bx, fl, fm, by int32
	var fn, fo, bz, fp, fq, bA, fr, fs, ft, fu, fv, fw, fx, fy, fz, iU int32
	var fA, aK, iV, iW, cR, bB, fB, fC, fD, fE, bC, ag, fF, fG, fH, fI int32
	var fJ, iX, iY, fK, fL, cS, fM, cT, cU, cV, fN, cW, cX, cY, cZ, bD int32
	var iZ, c0, i0, fO, i1, i2, fP, P, Q, fQ, R, fR, aL, fS, c1, i3 int32
	var bE, i4, fT, aM, ah, bF, i5, i6, fU, fV, bG, bH, c2, i7, fW, i8 int32
	var i9, bI, ja, fX, c3, c4, c5, jb, fY, c6, fZ, f0, c7, c8, c9, da int32
	var db, dc, jc, f1, dd, jd, de, je, x, jf, f2, s, jg, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, jh, ji, jj, jk, jl int32
	var jm, f, jn, jo, jp, aN, aO, aP, bJ, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, bK, a0, bL, f3, jq, ai, f4, a1, S, dt, bM, j, bN int32
	var bO, f5, aj, a2, bP, du, dv, dw, jr, f6, f7, bQ, T, js, dx, dy int32
	var f8, jt, f9, ga, gb, gc, gd, bR, ak, al, ge, gf, gg, ju, jv, gh int32
	var jw, U, bS, am, jx, bT, jy, gi, jz, jA, bU, jB, gj, gk, gl, jC int32
	var dz, gm, gn, gp, dA, dB, dC, dD, dE, jD, dF, dG, dH, dI, dJ, dK int32
	var jE, gq, jF, gr, gs, gt, gu, bV, gv, gw, gx, gy, jG, dL, jH, gz int32
	var jI, jJ, gA, dM, jK, jL, jM, bW, V, W, a3, jN, dN, dO, gB, dP int32
	var jO, gC, bX, bY, jP, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, jQ, jR, jS, jT, jU, jV, g, jW, jX, jY int32
	c = 0
	gD = m.G1
	if gD == 2 {
		goto q
	}
	h = l0
	X = l1
	l = l2
	dQ = c
	dR = c
	dS = c
	dT = c
	dU = c
	dV = c
	dW = c
	dX = c
	dY = c
	dZ = c
	d0 = c
	d1 = c
r:
	gX = m.G1
	if gX == 2 {
		goto s
	}
	t = c
t:
	g4 = m.G1
	if g4 == 0 {
		goto u
	}
	cm = X
	Y = dQ
	z = dR
	A = dS
	k = dT
	B = dU
	C = dV
	D = dW
	n = dX
	u = dY
	p = dZ
	o = d0
	q = d1
v:
	hP = m.G1
	if hP == 0 {
		goto w
	}
	bh = cm
x:
	hQ = m.G1
	if hQ == 0 {
		goto y
	}
	bi = bh
z:
	hS = m.G1
	es = 0
	if base.B2i32(hS == es)|base.B2i32(t == es) != 0 {
		goto A
	}
	co = Y
B:
	hV = m.G1
	if hV == 0 {
		bW = h
		V = co
		W = k
		a3 = n
		goto e
	}
	cp = bi
	E = co
h:
	hW = m.G1
	if hW != 0 {
		goto C
	}
	F = k + 92
D:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(t == 1) != 0 {
		goto E
	}
	ai = h
	f4 = F
	a1 = l
	S = E
	dt = z
	bM = A
	j = k
	bN = B
	bO = C
	f5 = D
	aj = n
	a2 = u
	bP = p
	du = o
	dv = t
	dw = q
F:
	jr = m.G1
	if jr == 0 {
		goto G
	}
	bQ = f4
	T = f5
H:
	js = m.G1
	if js == 0 {
		goto I
	}
	ga = bQ
	gb = S
	gc = dt
	gd = bN
J:
	bR = ga
	ak = gb
	al = gc
	ge = bM
	gf = gd
	gg = bO
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = m.G1
	if ju == 0 {
		goto L
	}
	U = ge
	bS = gf
	am = gg
M:
	jx = m.G1
	if jx == 0 {
		goto N
	}
	bT = bS
O:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(dv == 2) != 0 {
		goto P
	}
	bU = ak
Q:
	jB = m.G1
	if bU != 0 {
		goto R
	}
	gj = 1
S:
	if gj == 0 {
		dM = bU
		goto i
	}
	gk = bU
	gl = bT
T:
	jC = m.G1
	if jC == 0 {
		goto U
	}
	dB = bR
	dC = gk
	dD = al
	dE = gl
V:
	jD = m.G1
	if jD == 0 {
		gu = dB
		bV = dC
		gv = dD
		gw = U
		gx = dE
		gy = am
		goto W
	}
	dF = dB
	dG = dC
	dH = dD
	dI = U
	dJ = dE
	dK = am
j:
	jE = m.G1
	if jE == 0 {
		goto X
	}
	gs = dF
	gt = dG
Y:
	gu = gs
	bV = gt
	gv = dH
	gw = dI
	gx = dJ
	gy = dK
W:
	jG = m.G1
	if jG != 0 {
		goto Z
	}
	dL = j + 12
aa:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(dv == 3) != 0 {
		goto ab
	}
	gA = bV
ac:
	dM = gA
i:
	jK = m.G1
	if jK == 0 {
		goto ad
	}
ae:
	bW = ai
	V = dM
	W = j
	a3 = aj
e:
	jN = m.G1
	if jN == 0 {
		goto af
	}
	gC = V
ag:
	bX = gC
	bY = W
f:
	jP = m.G1
	if jP == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 60
	gH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = gI
	X = gW
	l = gJ
	dQ = gK
	dR = gL
	dS = gM
	dT = gN
	dU = gO
	dV = gP
	dW = gQ
	dX = gR
	dY = gS
	dZ = gT
	d0 = gU
	d1 = gV
	goto r
c:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = ce
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = b9
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ca
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = cd
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 60
	m.StepsLeft = b
	return 0
s:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	t = g3
	goto t
u:
	g5 = m.G0
	y = g5 - 96
	m.G0 = y
	d2 = 8
	d3 = *(*int32)(unsafe.Add(a, uint32(l+d2)))
	*(*int32)(unsafe.Add(a, uint32(y)+92)) = 0
	d4 = 4
	g6 = *(*int32)(unsafe.Add(a, uint32(X+d4)))
	d5 = 1
	d6 = g6 & d5
	cf = h + d2
	g7 = *(*int32)(unsafe.Add(a, uint32(h+d4)))
	cg = g7 & d5
	if cg != 0 {
		goto ai
	}
	an = cf
aj:
	d8 = 40
	if d6 != 0 {
		goto ak
	}
	ch = X + 8
al:
	ho = *(*int32)(unsafe.Add(a, uint32(X+d8)))
	hp = *(*int32)(unsafe.Add(a, uint32(h+d8)))
	bc = -32
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = bc + an
	ea = 32
	eb = bd + ea
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ao = bc + ch
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ea))))
	hs = hq & hr
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(hs)
	ec = 33
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ec))))
	ed = bd + ec
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	hv = ht & hu
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(hv)
	ee = 34
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ee))))
	ef = bd + ee
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	hy = hw & hx
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(hy)
	eg = 35
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ao+eg))))
	ci = bd + eg
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	hB = hz & hA
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(hB)
	eh = bc + 4
	if eh != 0 {
		bc = eh
		goto am
	}
	if cf != an {
		goto an
	}
	ek = ci
	el = ao
	em = cf
ao:
	if cg != 0 {
		goto ap
	}
	eq = ek
	er = el
aq:
	hO = *(*int32)(unsafe.Add(a, uint32(d3+8)))
	cm = base.B2i32(hO == 1)
	Y = 0
	z = eq
	A = er
	k = y
	B = em
	C = an
	D = ch
	n = hp
	u = d3
	p = cg
	o = d6
	q = ho
	goto v
ai:
	a4 = -32
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = y + 48 + a4
	a6 = h + a4
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+40))))
	a7 = -1
	g9 = g8 ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+32))) = uint8(g9)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(a6+41))))
	hb = ha ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+33))) = uint8(hb)
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(a6+42))))
	hd = hc ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+34))) = uint8(hd)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(a6+43))))
	hf = he ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a5+35))) = uint8(hf)
	d7 = a4 + 4
	if d7 != 0 {
		a4 = d7
		goto ar
	}
	an = y + 48
	goto aj
ak:
	a8 = -32
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = y + 16 + a8
	ba = X + a8
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(ba+40))))
	bb = -1
	hh = hg ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+32))) = uint8(hh)
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ba+41))))
	hj = hi ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+33))) = uint8(hj)
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ba+42))))
	hl = hk ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+34))) = uint8(hl)
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ba+43))))
	hn = hm ^ bb
	*(*uint8)(unsafe.Add(a, uint32(a9+35))) = uint8(hn)
	d9 = a8 + 4
	if d9 != 0 {
		a8 = d9
		goto as
	}
	ch = y + 16
	goto al
an:
	be = -32
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = h + be
	aq = be + an
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aq+32))))
	*(*uint8)(unsafe.Add(a, uint32(ap+40))) = uint8(hC)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aq+33))))
	*(*uint8)(unsafe.Add(a, uint32(ap+41))) = uint8(hD)
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(aq+34))))
	*(*uint8)(unsafe.Add(a, uint32(ap+42))) = uint8(hE)
	ei = ap + 43
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aq+35))))
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(hF)
	ej = be + 4
	if ej != 0 {
		be = ej
		goto at
	}
	ek = ap
	el = aq
	em = ei
	goto ao
ap:
	cj = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = h + cj
	en = bf + 8
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	bg = -1
	hH = hG ^ bg
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(hH)
	eo = bf + 9
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	hJ = hI ^ bg
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(hJ)
	ck = bf + 10
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	hL = hK ^ bg
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(hL)
	ep = bf + 11
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	hN = hM ^ bg
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(hN)
	cl = cj + 4
	if cl != 32 {
		cj = cl
		goto au
	}
	eq = cl
	er = ck
	goto aq
w:
	if cm != 0 {
		bX = Y
		bY = k
		goto f
	}
	bh = base.B2i32(p == 0)
	goto x
y:
	if bh != 0 {
		cp = bh
		E = Y
		goto h
	}
	hR = base.B2i32(o == 0)
	if o == 0 {
		cp = hR
		E = Y
		goto h
	}
	bi = k + 92
	goto z
A:
	cn = 0
	m.StepsLeft = b - 1
	hT = Fn7193(m, u, n, cn, q, cn, bi, l)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		bZ = h
		b0 = bi
		b1 = l
		b2 = Y
		b3 = z
		b4 = A
		b5 = k
		b6 = B
		b7 = C
		b8 = D
		b9 = n
		ca = u
		cb = p
		cc = o
		cd = q
		ce = cn
		goto c
	}
	co = hT
	goto B
C:
	F = cp
	goto D
E:
	hY = m.G1
	if hY == 2 {
		goto av
	}
	G = q
	et = c
	H = n
	bj = p
	r = o
	ar = c
	bk = c
	v = F
	bl = c
	as = c
	at = c
	au = c
	av = c
	aw = l
	ax = c
aw:
	ij = m.G1
	if ij == 2 {
		goto ax
	}
	bm = c
ay:
	iq = m.G1
	if iq == 0 {
		goto az
	}
	I = et
aA:
	ir = m.G1
	if ir == 0 {
		goto aB
	}
	eC = G
	eD = I
	eE = H
	eF = bj
	eG = bk
	Z = bl
	aA = as
	aB = at
	aC = au
	aD = ax
aC:
	eH = eC
	eI = eD
	eJ = eE
	cw = eF
	cx = r
	eK = ar
	aa = eG
	cy = av
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = m.G1
	if ix == 0 {
		goto aE
	}
	cA = eH
	cB = eI
	cC = eJ
	cD = eK
aF:
	iA = m.G1
	if iA == 0 {
		goto aG
	}
	eM = cA
	eN = cw
aH:
	K = eM
	i = cB
	eO = cC
	aE = eN
	eP = cx
	L = cD
	eQ = cy
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = m.G1
	if iB == 0 {
		goto aJ
	}
	w = eO
	ab = eP
	aF = eQ
aK:
	iD = m.G1
	if iD == 0 {
		goto aL
	}
	bp = ab
	cE = aF
aM:
	iE = m.G1
	eW = 0
	if base.B2i32(iE == eW)|base.B2i32(bm == eW) != 0 {
		goto aN
	}
	bq = i
aO:
	iH = m.G1
	if bq != 0 {
		goto aP
	}
	eY = 1
aQ:
	if eY == 0 {
		s = bq
		goto a
	}
	cF = bq
	cG = bp
	cH = cE
k:
	iI = m.G1
	if iI != 0 {
		goto aR
	}
	eZ = w + 1
aS:
	ad = eZ
	br = cG
	ae = L
	bs = cH
l:
	iJ = m.G1
	if iJ == 0 {
		goto aT
	}
	e1 = w
aU:
	cI = ad
	cJ = e1
	cK = br
	cL = ae
	cM = bs
aV:
	iK = m.G1
	if iK == 0 {
		goto aW
	}
	e3 = K
	e4 = aE
aX:
	aG = e3
	N = cI
	cO = cJ
	aH = e4
	aI = cK
	O = cL
	aJ = cM
m:
	iL = m.G1
	iM = m.G1
	if iM != 0 {
		goto aY
	}
	bt = base.B2i32(uint32(O) < uint32(N))
aZ:
	if bt != 0 {
		goto a0
	}
	e5 = 1
a1:
	if e5 != 0 {
		goto a2
	}
	bv = N
a3:
	iR = m.G1
	if iR == 0 {
		goto a4
	}
	e8 = bt
	e9 = aa
a5:
	iS = m.G1
	if iS == 0 {
		x = bv
		goto b
	}
	cQ = aG
	fa = bv
	fb = e8
	af = aH
	fc = aI
	fd = O
	fe = e9
	ff = Z
	fg = aA
	fh = aB
	fi = aC
	fj = aJ
	fk = aD
a6:
	iT = m.G1
	if iT == 0 {
		goto a7
	}
	fn = fa
	fo = fb
a8:
	bz = cQ
	fp = fn
	fq = fo
	bA = af
	fr = fc
	fs = fd
	ft = fe
	fu = ff
	fv = fg
	fw = fh
	fx = fi
	fy = fj
	fz = fk
a9:
	iU = m.G1
	if iU == 0 {
		goto ba
	}
	cR = bz
	bB = fp
	fB = fq
	fC = bA
	fD = fr
	fE = fs
	bC = ft
	ag = fu
	fF = fv
	fG = fw
	fH = fx
	fI = fy
	fJ = fz
bb:
	iX = m.G1
	if iX == 0 {
		goto bc
	}
	fL = fB
	cS = fF
	fM = fH
	cT = fJ
bd:
	cU = cR
	cV = bB
	fN = fL
	cW = fC
	cX = fD
	cY = fE
	cZ = fG
	bD = fM
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = m.G1
	if iZ != 0 {
		goto bf
	}
	c0 = base.B2i32(bC == 0)
bg:
	i0 = m.G1
	if i0 == 0 {
		goto bh
	}
	fP = cU
	P = c0
	Q = cW
	fQ = cX
bi:
	R = fP
	fR = cV
	aL = fQ
	fS = cY
	c1 = cZ
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto bk
	}
	aM = fR
	ah = fS
	bF = c1
bl:
	i5 = m.G1
	if i5 == 0 {
		goto bm
	}
	bG = aM
	bH = ah
	c2 = bF
bn:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(bm == 2) != 0 {
		goto bo
	}
	bI = bG
bp:
	ja = m.G1
	if bI != 0 {
		goto bq
	}
	fX = 1
br:
	if fX == 0 {
		s = bI
		goto a
	}
	c3 = bI
	c4 = bH
	c5 = c2
bs:
	jb = m.G1
	if jb == 0 {
		goto bt
	}
	fZ = R
	f0 = aL
bu:
	c7 = fZ
	c8 = c3
	c9 = Q
	da = f0
	db = c4
	dc = c5
n:
	jc = m.G1
	if jc == 0 {
		goto bv
	}
	de = c8
bw:
	je = m.G1
	if je == 0 {
		s = de
		goto a
	}
	x = de
b:
	jf = m.G1
	if jf != 0 {
		goto bx
	}
	f2 = 0
by:
	s = f2
a:
	jg = m.G1
	if jg == 0 {
		aN = h
		aO = F
		aP = l
		bJ = E
		aQ = z
		aR = A
		aS = k
		aT = B
		aU = C
		aV = D
		aW = n
		aX = u
		aY = p
		aZ = o
		bK = t
		a0 = q
		bL = s
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f3 = 1
	jq = m.G1
	if jq == f3 {
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = bJ
		b3 = aQ
		b4 = aR
		b5 = aS
		b6 = aT
		b7 = aU
		b8 = aV
		b9 = aW
		ca = aX
		cb = aY
		cc = aZ
		cd = a0
		ce = f3
		goto c
	}
	ai = aN
	f4 = aO
	a1 = aP
	S = bL
	dt = aQ
	bM = aR
	j = aS
	bN = aT
	bO = aU
	f5 = aV
	aj = aW
	a2 = aX
	bP = aY
	du = aZ
	dv = bK
	dw = a0
	goto F
av:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 60
	h2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+44))
	id = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ie = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ig = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = ii
	et = h7
	H = h3
	bj = ih
	r = h4
	ar = h8
	bk = h9
	v = h5
	bl = ia
	as = ib
	at = ic
	au = id
	av = ie
	aw = h6
	ax = ig
	goto aw
g:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = ds
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dl
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dm
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = dn
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = do
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dp
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = dq
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = dr
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 60
	aN = h
	aO = F
	aP = l
	bJ = E
	aQ = z
	aR = A
	aS = k
	aT = B
	aU = C
	aV = D
	aW = n
	aX = u
	aY = p
	aZ = o
	bK = t
	a0 = q
	bL = 0
	goto d
ax:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	bm = ip
	goto ay
az:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	I = eu
	goto aA
aB:
	if H == 0 {
		goto bz
	}
	if G == 0 {
		goto bA
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	cs = *(*int32)(unsafe.Add(a, uint32(az)))
	ex = 0
	ey = base.B2i32(bj == ex)
	if ey == ex {
		goto bB
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	eA = *(*int32)(unsafe.Add(a, uint32(ct)))
	iv = base.B2i32(r == 0)
	if r == 0 {
		cR = az
		bB = ct
		fB = iv
		fC = ey
		fD = r
		fE = ar
		bC = cs
		ag = eA
		fF = as
		fG = at
		fH = au
		fI = av
		fJ = ax
		goto bb
	}
	bn = ct
	cu = az
	bo = eA
	cv = cs
bC:
	iw = base.B2i32(bo == 0)
	if bo == 0 {
		x = bn
		goto b
	}
	eB = 0
	eC = az
	eD = bn
	eE = cu
	eF = iw
	eG = eB
	Z = bo
	aA = cv
	aB = cu + 8
	aC = bn + 4
	aD = base.B2i32(cv <= eB)
	goto aC
bz:
	if bj == 0 {
		s = I
		goto a
	}
	is = base.B2i32(G == 0)
	if G == 0 {
		s = I
		goto a
	}
	m.StepsLeft = b - 1
	cq = Fn9842(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		cQ = G
		fa = I
		fb = is
		af = cq
		fc = r
		fd = ar
		fe = bk
		ff = bl
		fg = as
		fh = at
		fi = au
		fj = av
		fk = ax
		goto a6
	}
	aN = h
	aO = F
	aP = l
	bJ = E
	aQ = z
	aR = A
	aS = k
	aT = B
	aU = C
	aV = D
	aW = n
	aX = u
	aY = p
	aZ = o
	bK = t
	a0 = q
	bL = -5
	goto d
bA:
	if r == 0 {
		x = I
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn9842(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J == 0 {
		aN = h
		aO = F
		aP = l
		bJ = E
		aQ = z
		aR = A
		aS = k
		aT = B
		aU = C
		aV = D
		aW = n
		aX = u
		aY = p
		aZ = o
		bK = t
		a0 = q
		bL = -5
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if cr == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	ev = Fn9842(m, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = ev
	if ev != 0 {
		goto o
	}
	ay = -5
bE:
	it = base.B2i32(ay == 0)
	if ay == 0 {
		bz = H
		fp = ay
		fq = it
		bA = J
		fr = r
		fs = ar
		ft = bk
		fu = bl
		fv = as
		fw = at
		fx = au
		fy = av
		fz = ax
		goto a9
	}
	s = ay
	goto a
o:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(J+4))) = ew
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cr
	ay = ew
	goto bE
bD:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	goto o
bB:
	if r != 0 {
		x = I
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	iu = *(*int32)(unsafe.Add(a, uint32(ez)))
	bn = az
	cu = ez
	bo = cs
	cv = iu
	goto bC
aE:
	cz = aC + aa<<3
	iy = *(*int32)(unsafe.Add(a, uint32(cz)))
	eL = cz + 4
	iz = *(*int32)(unsafe.Add(a, uint32(eL)))
	cA = cz
	cB = iy
	cC = eL
	cD = iz
	goto aF
aG:
	if aD != 0 {
		aG = cA
		N = cB
		cO = cC
		aH = cw
		aI = cx
		O = cD
		aJ = cy
		goto m
	}
	eM = aB
	eN = aA
	goto aH
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(K-4)))
	iC = *(*int32)(unsafe.Add(a, uint32(K)))
	w = iC
	ab = eR
	aF = base.B2i32(uint32(i) <= uint32(eR))
	goto aK
aL:
	if aF == 0 {
		goto bF
	}
	eT = base.B2i32(uint32(ab) <= uint32(L))
	if eT == 0 {
		goto bG
	}
	ac = ab - 1
	eU = base.B2i32(uint32(w) < uint32(L))
	if eU == 0 {
		goto bH
	}
	eV = base.B2i32(uint32(ac) < uint32(i))
	if uint32(ac) < uint32(i) {
		cF = i
		cG = ac
		cH = eV
		goto k
	}
	bp = ac
	cE = eV
	goto aM
bF:
	eS = base.B2i32(uint32(i) <= uint32(w))
	if uint32(i) <= uint32(w) {
		cF = i
		cG = eS
		cH = aF
		goto k
	}
	cI = i
	cJ = w
	cK = eS
	cL = L
	cM = aF
	goto aV
bG:
	ad = ab
	br = ab
	ae = L
	bs = eT
	goto l
bH:
	ad = i
	br = ac
	ae = ac
	bs = eU
	goto l
aN:
	eX = 1
	m.StepsLeft = b - 1
	iF = Fn7181(m, v, aw, i, bp, eX)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == eX {
		df = K
		dg = i
		dh = w
		di = aE
		dj = bp
		dk = L
		dl = aa
		dm = Z
		dn = aA
		do = aB
		dp = aC
		dq = cE
		dr = aD
		ds = 0
		goto g
	}
	bq = iF
	goto aO
aP:
	eY = iH
	goto aQ
aR:
	eZ = cF
	goto aS
aT:
	e0 = base.B2i32(uint32(ae) < uint32(ad))
	if uint32(ae) < uint32(ad) {
		aG = K
		N = ad
		cO = e0
		aH = aE
		aI = br
		O = ae
		aJ = bs
		goto m
	}
	e1 = e0
	goto aU
aW:
	e2 = K + 8
	cN = aE - 1
	if cN != 0 {
		K = e2
		i = cI
		eO = cJ
		aE = cN
		eP = cK
		L = cL
		eQ = cM
		goto aI
	}
	e3 = e2
	e4 = cN
	goto aX
aY:
	bt = cO
	goto aZ
a0:
	e5 = iL
	goto a1
a2:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bm == 1) != 0 {
		goto bI
	}
	bu = N
bJ:
	iQ = m.G1
	if bu != 0 {
		goto bK
	}
	e6 = 1
bL:
	if e6 == 0 {
		s = bu
		goto a
	}
	bv = bu
	goto a3
bI:
	cP = 1
	m.StepsLeft = b - 1
	iO = Fn7181(m, v, aw, N, O, cP)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == cP {
		df = aG
		dg = N
		dh = bt
		di = aH
		dj = aI
		dk = O
		dl = aa
		dm = Z
		dn = aA
		do = aB
		dp = aC
		dq = aJ
		dr = aD
		ds = cP
		goto g
	}
	bu = iO
	goto bJ
bK:
	e6 = iQ
	goto bL
a4:
	bw = aa + 1
	e7 = base.B2i32(Z != bw)
	if Z != bw {
		eH = aG
		eI = bv
		eJ = e7
		cw = aH
		cx = aI
		eK = O
		aa = bw
		cy = aJ
		goto aD
	}
	e8 = e7
	e9 = bw
	goto a5
a7:
	bx = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	if bx == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	fl = Fn9842(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af))) = fl
	if fl != 0 {
		goto p
	}
	by = -5
bN:
	if by != 0 {
		s = by
		goto a
	}
	fn = by
	fo = bx
	goto a8
p:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(af+4))) = fm
	*(*int32)(unsafe.Add(a, uint32(af+8))) = bx
	by = fm
	goto bN
bM:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto p
ba:
	fA = 4
	aK = *(*int32)(unsafe.Add(a, uint32(bz+fA)))
	*(*int32)(unsafe.Add(a, uint32(bA+fA))) = aK
	if aK == 0 {
		x = aK
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bA)))
	iW = *(*int32)(unsafe.Add(a, uint32(bz)))
	base.MemoryCopy(m, iV, iW, aK)
	x = aK
	goto b
bc:
	iY = base.B2i32(ag == 0)
	if ag == 0 {
		x = bB
		goto b
	}
	fK = 4
	fL = iY
	cS = bB + fK
	fM = 0
	cT = cR + fK
	goto bd
bf:
	c0 = fN
	goto bg
bh:
	if c0 != 0 {
		c7 = cU
		c8 = cV
		c9 = cW
		da = cX
		db = cY
		dc = cZ
		goto n
	}
	fO = cS + bD<<3
	i1 = *(*int32)(unsafe.Add(a, uint32(fO)))
	i2 = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	fP = cT
	P = i2
	Q = i1
	fQ = bC
	goto bi
bk:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	i4 = base.B2i32(uint32(P) < uint32(bE))
	if uint32(P) < uint32(bE) {
		c7 = R
		c8 = bE
		c9 = Q
		da = aL
		db = i4
		dc = c1
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aM = bE
	ah = fT
	bF = base.B2i32(uint32(fT) < uint32(Q))
	goto bl
bm:
	if bF != 0 {
		c3 = aM
		c4 = ah
		c5 = bF
		goto bs
	}
	i6 = base.B2i32(uint32(P) < uint32(ah))
	if uint32(P) < uint32(ah) {
		goto bO
	}
	fU = ah
bP:
	if uint32(aM) < uint32(Q) {
		goto bQ
	}
	fV = aM
bR:
	bG = fV
	bH = fU
	c2 = i6
	goto bn
bO:
	fU = P
	goto bP
bQ:
	fV = Q
	goto bR
bo:
	fW = 1
	m.StepsLeft = b - 1
	i8 = Fn7181(m, v, aw, bG, bH, fW)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == fW {
		df = R
		dg = bG
		dh = P
		di = Q
		dj = aL
		dk = bH
		dl = bC
		dm = ag
		dn = cS
		do = c2
		dp = bD
		dq = fI
		dr = cT
		ds = 2
		goto g
	}
	bI = i8
	goto bp
bq:
	fX = ja
	goto br
bt:
	fY = R + 8
	c6 = aL - 1
	if c6 != 0 {
		R = fY
		fR = c3
		aL = c6
		fS = c4
		c1 = c5
		goto bj
	}
	fZ = fY
	f0 = c6
	goto bu
bv:
	f1 = 0
	dd = bD + 1
	jd = base.B2i32(ag != dd)
	if ag != dd {
		cU = c7
		cV = f1
		fN = jd
		cW = c9
		cX = da
		cY = db
		cZ = dc
		bD = dd
		goto be
	}
	de = f1
	goto bw
bx:
	f2 = x
	goto by
G:
	if bP == 0 {
		bW = ai
		V = S
		W = j
		a3 = aj
		goto e
	}
	if S != 0 {
		bW = ai
		V = S
		W = j
		a3 = aj
		goto e
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	bQ = base.B2i32(f7 == f6)
	T = f7
	goto H
I:
	if bQ != 0 {
		dF = bQ
		dG = S
		dH = dt
		dI = bM
		dJ = bN
		dK = bO
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy <= 0 {
		dF = dy
		dG = S
		dH = dx
		dI = bM
		dJ = bN
		dK = bO
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	jt = base.B2i32(1 < f8)
	if 1 < f8 {
		goto bS
	}
	f9 = 128
bT:
	ga = dy
	gb = f9
	gc = dx + 8
	gd = jt
	goto J
bS:
	f9 = 0
	goto bT
L:
	jv = *(*int32)(unsafe.Add(a, uint32(al-4)))
	gh = jv - 1
	jw = *(*int32)(unsafe.Add(a, uint32(al)))
	U = jw
	bS = base.B2i32(uint32(gh) < uint32(ak))
	am = gh
	goto M
N:
	if bS != 0 {
		gk = ak
		gl = bS
		goto T
	}
	bT = j + 12
	goto O
P:
	gi = 1
	m.StepsLeft = b - 1
	jz = Fn7181(m, bT, a1, ak, am, gi)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == gi {
		bZ = ai
		b0 = bR
		b1 = a1
		b2 = ak
		b3 = al
		b4 = U
		b5 = j
		b6 = bT
		b7 = am
		b8 = T
		b9 = aj
		ca = a2
		cb = bP
		cc = du
		cd = dw
		ce = 2
		goto c
	}
	bU = jz
	goto Q
R:
	gj = jB
	goto S
U:
	dz = base.B2i32(U != -1)
	if dz == 0 {
		goto bU
	}
	gm = al + 8
	gn = 1
	gp = U + gn
	dA = bR - gn
	if dA != 0 {
		bR = dA
		ak = gp
		al = gm
		ge = U
		gf = dz
		gg = am
		goto K
	}
	dB = dA
	dC = gp
	dD = gm
	dE = dz
	goto V
bU:
	dM = 0
	goto i
X:
	gq = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	jF = base.B2i32(1 < gq)
	if 1 < gq {
		goto bV
	}
	gr = 128
bW:
	gs = jF
	gt = gr
	goto Y
bV:
	gr = 0
	goto bW
Z:
	dL = gu
	goto aa
ab:
	gz = 1
	m.StepsLeft = b - 1
	jI = Fn7181(m, dL, a1, bV, -1, gz)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == gz {
		bZ = ai
		b0 = dL
		b1 = a1
		b2 = bV
		b3 = gv
		b4 = gw
		b5 = j
		b6 = gx
		b7 = gy
		b8 = T
		b9 = aj
		ca = a2
		cb = bP
		cc = du
		cd = dw
		ce = 3
		goto c
	}
	gA = jI
	goto ac
ad:
	if T != 0 {
		goto bX
	}
bY:
	jM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = jM
	goto ae
bX:
	jL = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn9843(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, T)
	a = m.M
	b = m.StepsLeft
	goto bY
af:
	dN = *(*int32)(unsafe.Add(a, uint32(W)+92))
	if V != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bW+40))) = dN
	dO = 0
	if a3 == dO {
		bX = dO
		bY = W
		goto f
	}
	gB = dO
	dP = a3
b0:
	jO = *(*int32)(unsafe.Add(a, uint32(dP)))
	m.StepsLeft = b - 1
	Fn9843(m, jO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, dP)
	a = m.M
	b = m.StepsLeft
	gC = gB
	goto ag
bZ:
	if dN != 0 {
		gB = V
		dP = dN
		goto b0
	}
	bX = V
	bY = W
	goto f
ah:
	m.G0 = bY + 96
	m.StepsLeft = b
	return bX
}
func Fn7221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aH, fs, ft, fu, fv, fw, cx, fx, fy, d, cy, fz, fA, fB, fC, fD int32
	var fE, fF, aI, fG, fH, cz, cA, e, fI, cB, aJ, s, aK, t, cC, cD int32
	var cE, aL, cF, aM, cG, aN, u, aO, fJ, cH, aP, cI, cJ, cK, v, w int32
	var aQ, cL, cM, cN, cO, cP, cQ, aR, x, aS, y, cR, cS, cT, aT, aU int32
	var cU, aV, z, aW, fK, cV, aX, cW, cX, cY, A, B, aY, cZ, c0, c1 int32
	var c2, c3, c4, aZ, C, a0, D, c5, c6, c7, a1, a2, c8, a3, E, a4 int32
	var fL, c9, a5, da, db, dc, F, G, a6, dd, de, df, dg, dh, di, a7 int32
	var H, a8, I, dj, dk, dl, a9, ba, dm, bb, J, bc, fM, dn, bd, do int32
	var dp, dq, K, L, be, dr, ds, dt, du, dv, dw, bf, N, bg, O, dx int32
	var dy, dz, bh, bi, dA, bj, P, bk, fN, dB, bl, dC, dD, dE, Q, R int32
	var bm, dF, dG, dH, dI, dJ, dK, bn, S, bo, T, dL, dM, dN, bp, bq int32
	var dO, br, U, bs, fO, dP, bt, dQ, dR, dS, V, W, bu, dT, dU, dV int32
	var dW, dX, dY, bv, X, bw, Y, dZ, d0, d1, bx, by, d2, bz, Z, bA int32
	var fP, d3, bB, d4, d5, d6, aa, ab, bC, d7, d8, d9, ea, eb, fQ, fR int32
	var bD, ac, bE, ec, ad, ed, ee, ef, bF, eg, bG, eh, bH, fS, bI, ae int32
	var ei, ej, ek, el, bJ, af, ag, bK, em, en, eo, ep, eq, bL, ah, er int32
	var bM, ai, bN, aj, es, et, eu, bO, bP, ev, bQ, ak, bR, fT, ew, bS int32
	var ex, ey, ez, al, am, bT, eA, eB, eC, eD, eE, eF, bU, an, bV, ao int32
	var eG, eH, eI, bW, bX, eJ, bY, ap, bZ, fU, eK, b0, eL, eM, eN, aq int32
	var ar, b1, eO, eP, eQ, eR, eS, c, fV, eT, eU, eV, eW, as, b2, eX int32
	var b3, at, eY, eZ, b4, e0, b5, e1, b6, au, b7, fW, e2, e3, e4, b8 int32
	var e5, av, aw, b9, e6, e7, e8, e9, fa, fb, ca, h, fX, fc, ax, fY int32
	var fZ, f0, f1, f2, l, f3, f4, f5, f6, f7, n, i, fd, fe, cb, f8 int32
	var f9, ga, gb, gc, gd, ge, ay, gf, gg, ff, gh, gi, cc, f, gj, az int32
	var gk, fg, gl, gm, aA, gn, gp, aB, gq, gr, fh, gs, cd, gt, gu, gv int32
	var ce, cf, cg, gw, fi, gx, gy, gz, ch, ci, cj, ck, cl, gA, gB, gC int32
	var gD, gE, gF, o, gG, gH, gI, gJ, gK, gL, aC, gM, gN, gO, gP, gQ int32
	var p, gR, gS, gT, gU, gV, q, j, fj, fk, cm, gW, gX, gY, gZ, g0 int32
	var g1, g2, aD, g3, g4, fl, g5, g6, cn, g, g7, aE, g8, fm, g9, ha int32
	var aF, hb, hc, aG, hd, he, fn, hf, co, hg, hh, hi, cp, cq, cr, hj int32
	var fo, hk, hl, hm, cs, ct, cu, cv, cw, hn, ho, hp, hq, hr, hs, r int32
	var ht, hu, hv, fp, hw, k, hx, fq, hy, hz, hA, hB, hC, hD, fr, hE int32
	var hF, hG int32
	_, _ = gx, hk
	aH = 0
	fs = m.G1
	if fs == 2 {
		goto I
	}
	d = l0
	cy = aH
J:
	fz = m.G1
	if fz == 2 {
		goto K
	}
	aI = aH
L:
	fG = m.G1
	if fG == 0 {
		goto M
	}
	cA = aH
	e = cy
N:
	fI = m.G1
	if fI == 0 {
		goto O
	}
	ca = d
	h = e
P:
	fX = m.G1
	fc = 0
	if base.B2i32(fX == fc)|base.B2i32(aI == fc) != 0 {
		goto Q
	}
R:
	gK = m.G1
	if gK == 0 {
		goto S
	}
T:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(aI == 1) != 0 {
		goto U
	}
V:
	k = h
c:
	hx = m.G1
	if hx == 0 {
		goto W
	}
X:
	m.StepsLeft = a
	return
I:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(b, uint32(fu)))
	*(*int32)(unsafe.Add(b, uint32(ft))) = fv - 8
	fw = m.G2
	cx = *(*int32)(unsafe.Add(b, uint32(fw)))
	fx = *(*int32)(unsafe.Add(b, uint32(cx)))
	fy = *(*int32)(unsafe.Add(b, uint32(cx)+4))
	d = fx
	cy = fy
	goto J
l:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(b, uint32(hy)))
	*(*int32)(unsafe.Add(b, uint32(hz))) = fq
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(b, uint32(hB)))
	*(*int32)(unsafe.Add(b, uint32(hA))) = hC + 4
	hD = m.G2
	fr = *(*int32)(unsafe.Add(b, uint32(hD)))
	*(*int32)(unsafe.Add(b, uint32(fr))) = ca
	*(*int32)(unsafe.Add(b, uint32(fr)+4)) = h
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(b, uint32(hF)))
	*(*int32)(unsafe.Add(b, uint32(hE))) = hG + 8
	m.StepsLeft = a
	return
K:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(b, uint32(fB)))
	*(*int32)(unsafe.Add(b, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(b, uint32(fD)))
	fF = *(*int32)(unsafe.Add(b, uint32(fE)))
	aI = fF
	goto L
M:
	fH = m.G0
	cz = fH - 32
	m.G0 = cz
	cA = base.B2i32(4 < l1)
	e = cz
	goto N
O:
	if cA != 0 {
		goto f
	}
	if l1 == 0 {
		goto d
	}
	cB = 103
	aJ = 16807045
	s = d
	aK = l1
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(s))))
	if uint32(t-91) < 4294967270 {
		goto Z
	}
	cC = t | 32
aa:
	if base.I32_extend8_s(cB) == cC {
		goto ab
	}
	aP = t
	cI = aJ
	cJ = s
	cK = aK
ac:
	if base.B2i32(aP != 95)&base.B2i32(aP&255 != 45) != 0 {
		goto f
	}
	v = cI
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v + 1
	aQ = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	if 4294967269 < uint32(aQ&-33-91) {
		v = w
		goto m
	}
	if 4294967285 < uint32(aQ-58) {
		v = w
		goto m
	}
	cL = aQ & 255
	if base.B2i32(cL != 95)&base.B2i32(cL != 45) != 0 {
		goto f
	}
	cM = 1
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if cN == 0 {
		c = cM
		goto a
	}
	cO = 1
	cP = cK - cO
	if cP != 0 {
		cB = cN
		aJ = w
		s = cJ + cO
		aK = cP
		goto Y
	}
	c = cM
a:
	fV = *(*int32)(unsafe.Add(b, uint32(l2)))
	eT = fV | c
	*(*int32)(unsafe.Add(b, uint32(l2))) = eT
	eU = l2 + 4
	eV = *(*int32)(unsafe.Add(b, uint32(eU)))
	eW = c&(eV^l3) ^ eV
	*(*int32)(unsafe.Add(b, uint32(eU))) = eW
	if 21 < l1 {
		k = e
		goto c
	}
	if l1 == 0 {
		k = e
		goto c
	}
	as = d
	b2 = l1
	eX = 102
	b3 = 18079184
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*int8)(unsafe.Add(b, uint32(as))))
	if uint32(at-91) < 4294967270 {
		goto ae
	}
	eY = at | 32
af:
	if base.I32_extend8_s(eX) == eY {
		goto ag
	}
	e3 = as
	e4 = b2
	b8 = at
	e5 = b3
ah:
	if base.B2i32(b8 != 95)&base.B2i32(b8&255 != 45) != 0 {
		k = e
		goto c
	}
	av = e5
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = av + 1
	b9 = int32(*(*int8)(unsafe.Add(b, uint32(av))))
	if 4294967269 < uint32(b9&-33-91) {
		av = aw
		goto n
	}
	if 4294967285 < uint32(b9-58) {
		av = aw
		goto n
	}
	e6 = b9 & 255
	if base.B2i32(e6 != 95)&base.B2i32(e6 != 45) != 0 {
		k = e
		goto c
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if e7 == 0 {
		goto o
	}
	e8 = 1
	e9 = e4 - e8
	if e9 != 0 {
		as = e3 + e8
		b2 = e9
		eX = e7
		b3 = aw
		goto ad
	}
o:
	fa = 256
	*(*int32)(unsafe.Add(b, uint32(l2+4))) = eW | fa
	*(*int32)(unsafe.Add(b, uint32(l2))) = eT | fa
	k = e
	goto c
b:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = l1
	if l3 != 0 {
		goto ai
	}
	fb = 16881002
aj:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = fb
	ca = e + 16
	h = e
	goto P
d:
	fQ = 16794596
	if l1 == 0 {
		goto ak
	}
	fR = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
	bD = fQ
	ac = d
	bE = l1
	ec = fR
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*int8)(unsafe.Add(b, uint32(ac))))
	if uint32(ad-91) < 4294967270 {
		goto am
	}
	ed = ad | 32
an:
	if base.I32_extend8_s(ec) == ed {
		goto ao
	}
	ej = bD
	ek = ac
	el = bE
	bJ = ad
ap:
	if bJ == 95 {
		goto p
	}
	if bJ&255 == 45 {
		goto p
	}
	ah = 0
g:
	if ah != 0 {
		goto aq
	}
	if 3 < l1 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	er = 106
	bM = 16794602
	ai = d
	bN = l1
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*int8)(unsafe.Add(b, uint32(ai))))
	if uint32(aj-91) < 4294967270 {
		goto as
	}
	es = aj | 32
at:
	if base.I32_extend8_s(er) == es {
		goto au
	}
	bS = aj
	ex = bM
	ey = ai
	ez = bN
av:
	if base.B2i32(bS != 95)&base.B2i32(bS&255 != 45) != 0 {
		goto q
	}
	al = ex
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = al + 1
	bT = int32(*(*int8)(unsafe.Add(b, uint32(al))))
	if 4294967269 < uint32(bT&-33-91) {
		al = am
		goto r
	}
	if 4294967285 < uint32(bT-58) {
		al = am
		goto r
	}
	eA = bT & 255
	if base.B2i32(eA != 95)&base.B2i32(eA != 45) != 0 {
		goto q
	}
	eB = 64
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if eC == 0 {
		c = eB
		goto a
	}
	eD = 1
	eE = ez - eD
	if eE != 0 {
		er = eC
		bM = am
		ai = ey + eD
		bN = eE
		goto ar
	}
	c = eB
	goto a
f:
	if 15 < l1 {
		goto e
	}
	if l1 == 0 {
		goto d
	}
	cQ = 101
	aR = 16794971
	x = d
	aS = l1
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	if uint32(y-91) < 4294967270 {
		goto ax
	}
	cR = y | 32
ay:
	if base.I32_extend8_s(cQ) == cR {
		goto az
	}
	aX = y
	cW = aR
	cX = x
	cY = aS
aA:
	if base.B2i32(aX != 95)&base.B2i32(aX&255 != 45) != 0 {
		goto s
	}
	A = cW
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + 1
	aY = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	if 4294967269 < uint32(aY&-33-91) {
		A = B
		goto t
	}
	if 4294967285 < uint32(aY-58) {
		A = B
		goto t
	}
	cZ = aY & 255
	if base.B2i32(cZ != 95)&base.B2i32(cZ != 45) != 0 {
		goto s
	}
	c0 = 2
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if c1 == 0 {
		c = c0
		goto a
	}
	c2 = 1
	c3 = cY - c2
	if c3 != 0 {
		cQ = c1
		aR = B
		x = cX + c2
		aS = c3
		goto aw
	}
	c = c0
	goto a
Z:
	cC = t
	goto aa
ab:
	cD = aJ
	cE = s
	aL = aK
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cF = 1
	if aL == cF {
		c = cF
		goto a
	}
	aM = 1
	cG = aL - aM
	aN = cE + aM
	u = int32(*(*int8)(unsafe.Add(b, uint32(aN))))
	aO = cD + aM
	fJ = int32(*(*int8)(unsafe.Add(b, uint32(aO))))
	if uint32(u-91) < 4294967270 {
		goto aC
	}
	cH = u | 32
aD:
	if fJ == cH {
		cD = aO
		cE = aN
		aL = cG
		goto aB
	}
	aP = u
	cI = aO
	cJ = aN
	cK = cG
	goto ac
aC:
	cH = u
	goto aD
u:
	dK = 102
	bn = 18079184
	S = d
	bo = l1
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	if uint32(T-91) < 4294967270 {
		goto aF
	}
	dL = T | 32
aG:
	if base.I32_extend8_s(dK) == dL {
		goto aH
	}
	bt = T
	dQ = bn
	dR = S
	dS = bo
aI:
	if base.B2i32(bt != 95)&base.B2i32(bt&255 != 45) != 0 {
		goto v
	}
	V = dQ
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = V + 1
	bu = int32(*(*int8)(unsafe.Add(b, uint32(V))))
	if 4294967269 < uint32(bu&-33-91) {
		V = W
		goto w
	}
	if 4294967285 < uint32(bu-58) {
		V = W
		goto w
	}
	dT = bu & 255
	if base.B2i32(dT != 95)&base.B2i32(dT != 45) != 0 {
		goto v
	}
	dU = 32
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if dV == 0 {
		c = dU
		goto a
	}
	dW = 1
	dX = dS - dW
	if dX != 0 {
		dK = dV
		bn = W
		S = dR + dW
		bo = dX
		goto aE
	}
	c = dU
	goto a
e:
	if 21 < l1 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	goto u
aJ:
	if 12 < l1 {
		goto h
	}
	c4 = 100
	aZ = 16846833
	C = d
	a0 = l1
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	if uint32(D-91) < 4294967270 {
		goto aL
	}
	c5 = D | 32
aM:
	if base.I32_extend8_s(c4) == c5 {
		goto aN
	}
	a5 = D
	da = aZ
	db = C
	dc = a0
aO:
	if base.B2i32(a5 != 95)&base.B2i32(a5&255 != 45) != 0 {
		goto h
	}
	F = da
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = F + 1
	a6 = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	if 4294967269 < uint32(a6&-33-91) {
		F = G
		goto x
	}
	if 4294967285 < uint32(a6-58) {
		F = G
		goto x
	}
	dd = a6 & 255
	if base.B2i32(dd != 95)&base.B2i32(dd != 45) != 0 {
		goto h
	}
	de = 4
	df = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if df == 0 {
		c = de
		goto a
	}
	dg = 1
	dh = dc - dg
	if dh != 0 {
		c4 = df
		aZ = G
		C = db + dg
		a0 = dh
		goto aK
	}
	c = de
	goto a
ax:
	cR = y
	goto ay
az:
	cS = aR
	cT = x
	aT = aS
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aT == 1 {
		goto aQ
	}
	aU = 1
	cU = aT - aU
	aV = cT + aU
	z = int32(*(*int8)(unsafe.Add(b, uint32(aV))))
	aW = cS + aU
	fK = int32(*(*int8)(unsafe.Add(b, uint32(aW))))
	if uint32(z-91) < 4294967270 {
		goto aR
	}
	cV = z | 32
aS:
	if fK == cV {
		cS = aW
		cT = aV
		aT = cU
		goto aP
	}
	aX = z
	cW = aW
	cX = aV
	cY = cU
	goto aA
aQ:
	c = 2
	goto a
aR:
	cV = z
	goto aS
s:
	goto aJ
h:
	if l1 == 15 {
		goto u
	}
	di = 115
	a7 = 16787313
	H = d
	a8 = l1
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	if uint32(I-91) < 4294967270 {
		goto aU
	}
	dj = I | 32
aV:
	if base.I32_extend8_s(di) == dj {
		goto aW
	}
	bd = I
	do = a7
	dp = H
	dq = a8
aX:
	if base.B2i32(bd != 95)&base.B2i32(bd&255 != 45) != 0 {
		goto y
	}
	K = do
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K + 1
	be = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	if 4294967269 < uint32(be&-33-91) {
		K = L
		goto z
	}
	if 4294967285 < uint32(be-58) {
		K = L
		goto z
	}
	dr = be & 255
	if base.B2i32(dr != 95)&base.B2i32(dr != 45) != 0 {
		goto y
	}
	ds = 8
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if dt == 0 {
		c = ds
		goto a
	}
	du = 1
	dv = dq - du
	if dv != 0 {
		di = dt
		a7 = L
		H = dp + du
		a8 = dv
		goto aT
	}
	c = ds
	goto a
aL:
	c5 = D
	goto aM
aN:
	c6 = aZ
	c7 = C
	a1 = a0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a1 == 1 {
		goto aZ
	}
	a2 = 1
	c8 = a1 - a2
	a3 = c7 + a2
	E = int32(*(*int8)(unsafe.Add(b, uint32(a3))))
	a4 = c6 + a2
	fL = int32(*(*int8)(unsafe.Add(b, uint32(a4))))
	if uint32(E-91) < 4294967270 {
		goto a0
	}
	c9 = E | 32
a1:
	if fL == c9 {
		c6 = a4
		c7 = a3
		a1 = c8
		goto aY
	}
	a5 = E
	da = a4
	db = a3
	dc = c8
	goto aO
aZ:
	c = 4
	goto a
a0:
	c9 = E
	goto a1
a2:
	if 7 < l1 {
		goto e
	}
	dw = 114
	bf = 16788287
	N = d
	bg = l1
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(N))))
	if uint32(O-91) < 4294967270 {
		goto a4
	}
	dx = O | 32
a5:
	if base.I32_extend8_s(dw) == dx {
		goto a6
	}
	bl = O
	dC = bf
	dD = N
	dE = bg
a7:
	if base.B2i32(bl != 95)&base.B2i32(bl&255 != 45) != 0 {
		goto e
	}
	Q = dC
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = Q + 1
	bm = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	if 4294967269 < uint32(bm&-33-91) {
		Q = R
		goto A
	}
	if 4294967285 < uint32(bm-58) {
		Q = R
		goto A
	}
	dF = bm & 255
	if base.B2i32(dF != 95)&base.B2i32(dF != 45) != 0 {
		goto e
	}
	dG = 16
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if dH == 0 {
		c = dG
		goto a
	}
	dI = 1
	dJ = dE - dI
	if dJ != 0 {
		dw = dH
		bf = R
		N = dD + dI
		bg = dJ
		goto a3
	}
	c = dG
	goto a
aU:
	dj = I
	goto aV
aW:
	dk = a7
	dl = H
	a9 = a8
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a9 == 1 {
		goto a9
	}
	ba = 1
	dm = a9 - ba
	bb = dl + ba
	J = int32(*(*int8)(unsafe.Add(b, uint32(bb))))
	bc = dk + ba
	fM = int32(*(*int8)(unsafe.Add(b, uint32(bc))))
	if uint32(J-91) < 4294967270 {
		goto ba
	}
	dn = J | 32
bb:
	if fM == dn {
		dk = bc
		dl = bb
		a9 = dm
		goto a8
	}
	bd = J
	do = bc
	dp = bb
	dq = dm
	goto aX
a9:
	c = 8
	goto a
ba:
	dn = J
	goto bb
y:
	goto a2
a4:
	dx = O
	goto a5
a6:
	dy = bf
	dz = N
	bh = bg
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh == 1 {
		goto bd
	}
	bi = 1
	dA = bh - bi
	bj = dz + bi
	P = int32(*(*int8)(unsafe.Add(b, uint32(bj))))
	bk = dy + bi
	fN = int32(*(*int8)(unsafe.Add(b, uint32(bk))))
	if uint32(P-91) < 4294967270 {
		goto be
	}
	dB = P | 32
bf:
	if fN == dB {
		dy = bk
		dz = bj
		bh = dA
		goto bc
	}
	bl = P
	dC = bk
	dD = bj
	dE = dA
	goto a7
bd:
	c = 16
	goto a
be:
	dB = P
	goto bf
bg:
	if 4 < l1 {
		goto b
	}
	dY = 121
	bv = 16794601
	X = d
	bw = l1
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*int8)(unsafe.Add(b, uint32(X))))
	if uint32(Y-91) < 4294967270 {
		goto bi
	}
	dZ = Y | 32
bj:
	if base.I32_extend8_s(dY) == dZ {
		goto bk
	}
	bB = Y
	d4 = bv
	d5 = X
	d6 = bw
bl:
	if base.B2i32(bB != 95)&base.B2i32(bB&255 != 45) != 0 {
		goto d
	}
	aa = d4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = aa + 1
	bC = int32(*(*int8)(unsafe.Add(b, uint32(aa))))
	if 4294967269 < uint32(bC&-33-91) {
		aa = ab
		goto B
	}
	if 4294967285 < uint32(bC-58) {
		aa = ab
		goto B
	}
	d7 = bC & 255
	if base.B2i32(d7 != 95)&base.B2i32(d7 != 45) != 0 {
		goto d
	}
	d8 = 64
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if d9 == 0 {
		c = d8
		goto a
	}
	ea = 1
	eb = d6 - ea
	if eb != 0 {
		dY = d9
		bv = ab
		X = d5 + ea
		bw = eb
		goto bh
	}
	c = d8
	goto a
aF:
	dL = T
	goto aG
aH:
	dM = bn
	dN = S
	bp = bo
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bp == 1 {
		goto bn
	}
	bq = 1
	dO = bp - bq
	br = dN + bq
	U = int32(*(*int8)(unsafe.Add(b, uint32(br))))
	bs = dM + bq
	fO = int32(*(*int8)(unsafe.Add(b, uint32(bs))))
	if uint32(U-91) < 4294967270 {
		goto bo
	}
	dP = U | 32
bp:
	if fO == dP {
		dM = bs
		dN = br
		bp = dO
		goto bm
	}
	bt = U
	dQ = bs
	dR = br
	dS = dO
	goto aI
bn:
	c = 32
	goto a
bo:
	dP = U
	goto bp
v:
	goto bg
bi:
	dZ = Y
	goto bj
bk:
	d0 = bv
	d1 = X
	bx = bw
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bx == 1 {
		goto br
	}
	by = 1
	d2 = bx - by
	bz = d1 + by
	Z = int32(*(*int8)(unsafe.Add(b, uint32(bz))))
	bA = d0 + by
	fP = int32(*(*int8)(unsafe.Add(b, uint32(bA))))
	if uint32(Z-91) < 4294967270 {
		goto bs
	}
	d3 = Z | 32
bt:
	if fP == d3 {
		d0 = bA
		d1 = bz
		bx = d2
		goto bq
	}
	bB = Z
	d4 = bA
	d5 = bz
	d6 = d2
	goto bl
br:
	c = 64
	goto a
bs:
	d3 = Z
	goto bt
ak:
	ah = 0
	goto g
bu:
	ah = bL
	goto g
i:
	goto bu
am:
	ed = ad
	goto an
ao:
	ee = bD
	ef = ac
	bF = bE
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eg = 1
	if bF == eg {
		bL = eg
		goto i
	}
	bG = 1
	eh = bF - bG
	bH = ee + bG
	fS = int32(*(*int8)(unsafe.Add(b, uint32(bH))))
	bI = ef + bG
	ae = int32(*(*int8)(unsafe.Add(b, uint32(bI))))
	if uint32(ae-91) < 4294967270 {
		goto bw
	}
	ei = ae | 32
bx:
	if fS == ei {
		ee = bH
		ef = bI
		bF = eh
		goto bv
	}
	ej = bH
	ek = bI
	el = eh
	bJ = ae
	goto ap
bw:
	ei = ae
	goto bx
p:
	af = ej
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = af + 1
	bK = int32(*(*int8)(unsafe.Add(b, uint32(af))))
	if 4294967269 < uint32(bK&-33-91) {
		af = ag
		goto C
	}
	if 4294967285 < uint32(bK-58) {
		af = ag
		goto C
	}
	em = bK & 255
	if em == 95 {
		goto by
	}
	if em != 45 {
		ah = 0
		goto g
	}
by:
	en = 1
	eo = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if eo == 0 {
		bL = en
		goto i
	}
	ep = 1
	eq = el - ep
	if eq != 0 {
		bD = ag
		ac = ek + ep
		bE = eq
		ec = eo
		goto al
	}
	bL = en
	goto i
aq:
	c = 128
	goto a
bz:
	eF = 97
	bU = 16849647
	an = d
	bV = l1
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*int8)(unsafe.Add(b, uint32(an))))
	if uint32(ao-91) < 4294967270 {
		goto bB
	}
	eG = ao | 32
bC:
	if base.I32_extend8_s(eF) == eG {
		goto bD
	}
	b0 = ao
	eL = bU
	eM = an
	eN = bV
bE:
	if base.B2i32(b0 != 95)&base.B2i32(b0&255 != 45) != 0 {
		goto b
	}
	aq = eL
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = aq + 1
	b1 = int32(*(*int8)(unsafe.Add(b, uint32(aq))))
	if 4294967269 < uint32(b1&-33-91) {
		aq = ar
		goto D
	}
	if 4294967285 < uint32(b1-58) {
		aq = ar
		goto D
	}
	eO = b1 & 255
	if base.B2i32(eO != 95)&base.B2i32(eO != 45) != 0 {
		goto b
	}
	eP = -129
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if eQ == 0 {
		c = eP
		goto a
	}
	eR = 1
	eS = eN - eR
	if eS != 0 {
		eF = eQ
		bU = ar
		an = eM + eR
		bV = eS
		goto bA
	}
	c = eP
	goto a
as:
	es = aj
	goto at
au:
	et = bM
	eu = ai
	bO = bN
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO == 1 {
		goto bG
	}
	bP = 1
	ev = bO - bP
	bQ = eu + bP
	ak = int32(*(*int8)(unsafe.Add(b, uint32(bQ))))
	bR = et + bP
	fT = int32(*(*int8)(unsafe.Add(b, uint32(bR))))
	if uint32(ak-91) < 4294967270 {
		goto bH
	}
	ew = ak | 32
bI:
	if fT == ew {
		et = bR
		eu = bQ
		bO = ev
		goto bF
	}
	bS = ak
	ex = bR
	ey = bQ
	ez = ev
	goto av
bG:
	c = 64
	goto a
bH:
	ew = ak
	goto bI
q:
	goto bz
bB:
	eG = ao
	goto bC
bD:
	eH = bU
	eI = an
	bW = bV
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bW == 1 {
		goto bK
	}
	bX = 1
	eJ = bW - bX
	bY = eI + bX
	ap = int32(*(*int8)(unsafe.Add(b, uint32(bY))))
	bZ = eH + bX
	fU = int32(*(*int8)(unsafe.Add(b, uint32(bZ))))
	if uint32(ap-91) < 4294967270 {
		goto bL
	}
	eK = ap | 32
bM:
	if fU == eK {
		eH = bZ
		eI = bY
		bW = eJ
		goto bJ
	}
	b0 = ap
	eL = bZ
	eM = bY
	eN = eJ
	goto bE
bK:
	c = -129
	goto a
bL:
	eK = ap
	goto bM
ae:
	eY = at
	goto af
ag:
	eZ = as
	b4 = b2
	e0 = b3
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b4 == 1 {
		goto o
	}
	b5 = 1
	e1 = b4 - b5
	b6 = eZ + b5
	au = int32(*(*int8)(unsafe.Add(b, uint32(b6))))
	b7 = e0 + b5
	fW = int32(*(*int8)(unsafe.Add(b, uint32(b7))))
	if uint32(au-91) < 4294967270 {
		goto bO
	}
	e2 = au | 32
bP:
	if fW == e2 {
		eZ = b6
		b4 = e1
		e0 = b7
		goto bN
	}
	e3 = b6
	e4 = e1
	b8 = au
	e5 = b7
	goto ah
bO:
	e2 = au
	goto bP
ai:
	fb = 16881154
	goto aj
Q:
	ax = 0
	fY = m.G1
	if fY == 2 {
		goto bQ
	}
	n = 16976279
	i = ca
	fd = ax
	fe = ax
	cb = ax
bR:
	f8 = m.G1
	if f8 == 2 {
		goto bS
	}
	ay = ax
bT:
	gf = m.G1
	if gf == 0 {
		goto bU
	}
	cc = fd
	f = fe
bV:
	gj = m.G1
	if gj == 0 {
		goto bW
	}
	az = cc
bX:
	gk = m.G1
	fg = 0
	if base.B2i32(gk == fg)|base.B2i32(ay == fg) != 0 {
		goto bY
	}
	aA = az
bZ:
	gn = m.G1
	if gn == 0 {
		goto b0
	}
	aB = cb
b1:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(ay == 1) != 0 {
		goto b2
	}
	cd = i
b3:
	gt = m.G1
	if gt == 0 {
		goto b4
	}
	ce = n
	cf = cd
	cg = aA
b5:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(ay == 2) != 0 {
		goto b6
	}
E:
	gz = m.G1
	if gz == 0 {
		goto b7
	}
F:
	gJ = m.G1
	if gJ == 1 {
		fq = 0
		goto l
	}
	goto R
bQ:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(b, uint32(f0)))
	*(*int32)(unsafe.Add(b, uint32(fZ))) = f1 - 20
	f2 = m.G2
	l = *(*int32)(unsafe.Add(b, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(b, uint32(l)))
	f4 = *(*int32)(unsafe.Add(b, uint32(l)+8))
	f5 = *(*int32)(unsafe.Add(b, uint32(l)+12))
	f6 = *(*int32)(unsafe.Add(b, uint32(l)+16))
	f7 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = f3
	i = f7
	fd = f4
	fe = f5
	cb = f6
	goto bR
j:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(b, uint32(gA)))
	*(*int32)(unsafe.Add(b, uint32(gB))) = cl
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(b, uint32(gD)))
	*(*int32)(unsafe.Add(b, uint32(gC))) = gE + 4
	gF = m.G2
	o = *(*int32)(unsafe.Add(b, uint32(gF)))
	*(*int32)(unsafe.Add(b, uint32(o))) = ch
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = ci
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = cj
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = ck
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(b, uint32(gH)))
	*(*int32)(unsafe.Add(b, uint32(gG))) = gI + 20
	goto F
bS:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(b, uint32(ga)))
	*(*int32)(unsafe.Add(b, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(b, uint32(gc)))
	ge = *(*int32)(unsafe.Add(b, uint32(gd)))
	ay = ge
	goto bT
bU:
	gg = m.G0
	ff = gg - 16
	m.G0 = ff
	m.StepsLeft = a - 1
	gh = Fn8722(m)
	b = m.M
	a = m.StepsLeft
	gi = *(*int32)(unsafe.Add(b, uint32(gh)))
	cc = base.B2i32(gi == 2)
	f = ff
	goto bV
bW:
	if cc != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = i
	az = f + 8
	goto bX
bY:
	m.StepsLeft = a - 1
	gl = Fn8824(m, az)
	b = m.M
	a = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		ch = n
		ci = i
		cj = az
		ck = cb
		cl = 0
		goto j
	}
	aA = gl
	goto bZ
b0:
	gp = *(*int32)(unsafe.Add(b, uint32(f)+8))
	aB = gp
	goto b1
b2:
	m.StepsLeft = a - 1
	gr = Fn3994(m, 0, aA, aB, n, i)
	b = m.M
	a = m.StepsLeft
	fh = 1
	gs = m.G1
	if gs == fh {
		ch = n
		ci = i
		cj = aA
		ck = aB
		cl = fh
		goto j
	}
	cd = gr
	goto b3
b4:
	gu = *(*int32)(unsafe.Add(b, _consts[57]))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = cd
	gv = *(*int32)(unsafe.Add(b, _consts[58]))
	ce = gu
	cf = gv
	cg = f + 12
	goto b5
b6:
	fi = 1
	m.StepsLeft = a - 1
	gx = Fn8706(m, ce, cf, fi, cg)
	b = m.M
	a = m.StepsLeft
	gy = m.G1
	if gy == fi {
		ch = ce
		ci = cf
		cj = cg
		ck = aB
		cl = 2
		goto j
	}
	goto E
b7:
	m.G0 = f + 16
	goto F
S:
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 18079216
	*(*int32)(unsafe.Add(b, uint32(h))) = 95
	goto T
U:
	aC = 0
	gM = m.G1
	if gM == 2 {
		goto b8
	}
	q = 16956189
	j = h
	fj = aC
	fk = aC
	cm = aC
b9:
	gW = m.G1
	if gW == 2 {
		goto ca
	}
	aD = aC
cb:
	g3 = m.G1
	if g3 == 0 {
		goto cc
	}
	cn = fj
	g = fk
cd:
	g7 = m.G1
	if g7 == 0 {
		goto ce
	}
	aE = cn
cf:
	g8 = m.G1
	fm = 0
	if base.B2i32(g8 == fm)|base.B2i32(aD == fm) != 0 {
		goto cg
	}
	aF = aE
ch:
	hb = m.G1
	if hb == 0 {
		goto ci
	}
	aG = cm
cj:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(aD == 1) != 0 {
		goto ck
	}
	co = j
cl:
	hg = m.G1
	if hg == 0 {
		goto cm
	}
	cp = q
	cq = co
	cr = aF
cn:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(aD == 2) != 0 {
		goto co
	}
G:
	hm = m.G1
	if hm == 0 {
		goto cp
	}
H:
	fp = 1
	hw = m.G1
	if hw == fp {
		fq = fp
		goto l
	}
	goto V
b8:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(b, uint32(gO)))
	*(*int32)(unsafe.Add(b, uint32(gN))) = gP - 20
	gQ = m.G2
	p = *(*int32)(unsafe.Add(b, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(b, uint32(p)))
	gS = *(*int32)(unsafe.Add(b, uint32(p)+8))
	gT = *(*int32)(unsafe.Add(b, uint32(p)+12))
	gU = *(*int32)(unsafe.Add(b, uint32(p)+16))
	gV = *(*int32)(unsafe.Add(b, uint32(p)+4))
	q = gR
	j = gV
	fj = gS
	fk = gT
	cm = gU
	goto b9
k:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(b, uint32(hn)))
	*(*int32)(unsafe.Add(b, uint32(ho))) = cw
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(b, uint32(hq)))
	*(*int32)(unsafe.Add(b, uint32(hp))) = hr + 4
	hs = m.G2
	r = *(*int32)(unsafe.Add(b, uint32(hs)))
	*(*int32)(unsafe.Add(b, uint32(r))) = cs
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = ct
	*(*int32)(unsafe.Add(b, uint32(r)+8)) = cu
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(r)+16)) = cv
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(b, uint32(hu)))
	*(*int32)(unsafe.Add(b, uint32(ht))) = hv + 20
	goto H
ca:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(b, uint32(gY)))
	*(*int32)(unsafe.Add(b, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(b, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(b, uint32(g1)))
	aD = g2
	goto cb
cc:
	g4 = m.G0
	fl = g4 - 16
	m.G0 = fl
	m.StepsLeft = a - 1
	g5 = Fn8722(m)
	b = m.M
	a = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(b, uint32(g5)))
	cn = base.B2i32(g6 == 2)
	g = fl
	goto cd
ce:
	if cn != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = j
	aE = g + 8
	goto cf
cg:
	m.StepsLeft = a - 1
	g9 = Fn8824(m, aE)
	b = m.M
	a = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		cs = q
		ct = j
		cu = aE
		cv = cm
		cw = 0
		goto k
	}
	aF = g9
	goto ch
ci:
	hc = *(*int32)(unsafe.Add(b, uint32(g)+8))
	aG = hc
	goto cj
ck:
	m.StepsLeft = a - 1
	he = Fn3994(m, 0, aF, aG, q, j)
	b = m.M
	a = m.StepsLeft
	fn = 1
	hf = m.G1
	if hf == fn {
		cs = q
		ct = j
		cu = aF
		cv = aG
		cw = fn
		goto k
	}
	co = he
	goto cl
cm:
	hh = *(*int32)(unsafe.Add(b, _consts[57]))
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = co
	hi = *(*int32)(unsafe.Add(b, _consts[58]))
	cp = hh
	cq = hi
	cr = g + 12
	goto cn
co:
	fo = 1
	m.StepsLeft = a - 1
	hk = Fn8706(m, cp, cq, fo, cr)
	b = m.M
	a = m.StepsLeft
	hl = m.G1
	if hl == fo {
		cs = cp
		ct = cq
		cu = cr
		cv = aG
		cw = 2
		goto k
	}
	goto G
cp:
	m.G0 = g + 16
	goto H
W:
	m.G0 = k + 32
	goto X
}
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, gC, gD, gE, gF, gG, I, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var aa, V, B, c, ew, cT, ex, a2, cU, gQ, gR, gS, gT, gU, gV, gW int32
	var j, gX, gY, ey, bz, e, gZ, ez, g0, g1, eA, cV, eB, g2, g3, a3 int32
	var a4, bA, g4, g5, eC, cW, g6, g7, g8, g9, ha, eD, hb, hc, aN, eE int32
	var hd, he, hf, hg, hh, hi, hj, cX, hk, eF, bB, eG, hl, bC, hm, eH int32
	var hn, ho, cY, hp, a5, eI, hq, hr, cZ, hs, ht, eJ, hu, eK, hv, eL int32
	var eM, eN, hw, hx, hy, hz, hA, hB, eO, hC, hD, hE, c0, hF, bD, hG int32
	var eP, C, as, hH, eQ, hI, c1, c2, hJ, hK, hL, K, a6, L, bE, hM int32
	var eR, hN, hO, eS, hP, c3, hQ, eT, hR, bF, hS, eU, hT, hU, eV, hV int32
	var eW, a7, a8, bG, hW, eX, hX, c4, hY, hZ, h0, h1, h2, bH, h3, h4 int32
	var h5, h6, aO, bI, eY, eZ, h7, h8, h9, ia, ib, ic, id, c5, ie, ig int32
	var e0, a9, at, ih, ii, e1, ij, ik, e2, bJ, il, e3, im, in, c6, c7 int32
	var io, e4, ip, iq, e5, e6, e7, e8, ir, is, it, iu, iv, iw, bK, ix int32
	var iy, iz, e9, iA, c8, iB, fa, fb, S, iC, iD, bL, iE, iF, iG, T int32
	var iH, c9, aP, au, iI, iJ, iK, bM, fc, aQ, ba, bb, bc, bd, be, iL int32
	var fd, iM, iN, da, bf, aR, ab, ac, U, iO, iP, bN, fe, iQ, iR, iS int32
	var ff, db, iT, iU, iV, fg, iW, fh, fi, dc, iX, fj, bO, fk, iY, iZ int32
	var fl, W, fm, aS, i0, i1, i2, i3, i4, i5, aT, h, f, bg, dd, d int32
	var i6, bh, i7, i8, bP, bQ, bi, i9, ja, jb, fn, jc, fo, bR, bS, jd int32
	var bT, je, jf, jg, de, jh, fp, bj, bk, ji, bU, jj, jk, jl, fq, jm int32
	var jn, fr, fs, df, dg, jo, ft, bl, dh, jp, bm, jq, jr, js, di, jt int32
	var ju, jv, bV, Q, P, jw, dj, bW, jx, fu, jy, jz, jA, bX, jB, fv int32
	var fw, fx, dk, jC, bn, jD, jE, jF, jG, jH, bo, jI, jJ, jK, jL, jM int32
	var X, fy, fz, fA, fB, jN, jO, jP, jQ, jR, jS, jT, aU, jU, jV, bp int32
	var bY, aV, dl, dm, jW, fC, jX, jY, fD, jZ, j0, bZ, j1, j2, fE, j3 int32
	var dn, j4, b0, j5, j6, b1, j7, j8, j9, bq, ka, kb, b2, kc, kd, ke int32
	var do, dp, kf, kg, dq, kh, ki, kj, br, bs, bt, kk, kl, km, kn, ko int32
	var kp, bu, kq, kr, ks, kt, ku, fF, kv, kw, fG, fH, fI, kx, fJ, dr int32
	var ky, kz, kA, fK, b3, kB, kC, D, bv, z, aW, av, fL, fM, aw, kD int32
	var kE, kF, kG, kH, kI, fN, b4, kJ, kK, kL, ds, ax, fO, fP, fQ, fR int32
	var fS, dt, b5, fT, kM, b6, kN, fU, kO, kP, fV, kQ, kR, fW, fX, kS int32
	var du, b7, fY, dv, b8, fZ, kT, kU, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, b9, dw, gf, gg, dx, dy, dz, dA, kV int32
	var kW, ca, cb, kX, kY, kZ, gh, dB, dC, dD, dE, dF, k0, k1, cc, k2 int32
	var k3, k4, gi, dG, dH, dI, dJ, dK, k5, k6, cd, k7, k8, k9, gj, gk int32
	var dL, dM, dN, dO, la, lb, ce, cf, lc, ld, le, bw, cg, ch, ci, cj int32
	var ck, lf, lg, bx, cl, cm, cn, co, cp, lh, li, cq, cr, dP, dQ, dR int32
	var dS, dT, lj, lk, gl, cs, dU, dV, dW, dX, dY, ct, ll, ad, ae, af int32
	var ag, ah, ai, aj, lm, ay, az, aA, aB, aC, aD, aE, ln, lo, lp, l int32
	var n, o, p, q, r, s, t, lq, lr, ls, lt, lu, lv, J, lw, lx int32
	var ly int32
	var by, lz, lA, lB, lC, lD, F, i, G, H, g, dZ, cu, cv, aX, aY int64
	var aZ, cw, cx, a0, aF, Y, cy, lE, gm, ak, cz, gn, cA, gp, gq, gr int64
	var gs, d0, d1, cB, cC, lF, d2, d3, lG, gt, gu, N, al, A, am, gv int64
	var gw, k, cD, gx, cE, gy, gz, d4, d5, a1, Z, gA, aG, E, O, gB int64
	var R, cF, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, cG, ei int64
	var ej, cH, ek, cI, el, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, an, ao, ap, aq, ar, aH, aI int64
	var aJ, aK, aL, u, v, w, x, y int64
	aM = 0
	by = 0
	gC = m.G1
	if gC == 2 {
		goto s
	}
	aa = l0
	V = l1
	B = l2
	c = l3
	ew = aM
	cT = aM
	ex = aM
	a2 = aM
	cU = aM
	F = by
	i = by
	G = by
	H = by
	g = by
t:
	gQ = m.G1
	if gQ == 2 {
		goto u
	}
	j = aM
v:
	gX = m.G1
	if gX == 0 {
		goto w
	}
	bz = ew
	e = ex
x:
	gZ = m.G1
	if gZ == 0 {
		goto y
	}
	a3 = bz
	a4 = cT
	bA = cU
z:
	g4 = m.G1
	if g4|bA == 0 {
		goto A
	}
	g5 = m.G1
	eC = 0
	if base.B2i32(g5 == eC)|base.B2i32(j == eC) != 0 {
		goto B
	}
	bD = bA
C:
	hG = m.G1
	if hG == 0 {
		goto D
	}
	C = aa
	as = bD
g:
	hH = m.G1
	if hH == 0 {
		goto E
	}
	K = V
	a6 = a3
	L = a4
	bE = a2
F:
	hM = m.G1
	if a6 != 0 {
		goto G
	}
	eR = 1
H:
	if eR != 0 {
		goto I
	}
	eT = a6
J:
	hR = m.G1
	if hR != 0 {
		goto K
	}
	bF = e + 48
L:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	eV = bF
N:
	hV = m.G1
	if hV == 0 {
		goto O
	}
	a7 = eV
	a8 = bE
	bG = as
P:
	hW = m.G1
	if a8 != 0 {
		goto Q
	}
	eX = 1
R:
	if eX != 0 {
		goto S
	}
	fb = a7
	S = bG
T:
	iC = m.G1
	if iC == 0 {
		goto U
	}
	bL = fb
V:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
	T = bL
X:
	iH = m.G1
	if iH == 0 {
		goto Y
	}
	aP = C
	au = a8
Z:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	iK = m.G1
	if iK == 0 {
		goto ac
	}
	aQ = aP
	ba = K
	bb = T
	bc = L
	bd = au
	be = S
e:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(j == 6) != 0 {
		goto ad
	}
ae:
	iN = m.G1
	if iN == 0 {
		goto af
	}
	da = aQ
	bf = ba
	aR = bb
	ab = bc
	ac = bd
	U = be
ag:
	iO = m.G1
	iP = m.G1
	if iP != 0 {
		goto ah
	}
	bN = base.B2i32(da&16415 != 16389)
ai:
	if bN != 0 {
		goto aj
	}
	fe = 1
ak:
	if fe != 0 {
		goto al
	}
am:
	iS = m.G1
	if iS == 0 {
		goto an
	}
	db = bN
	aX = F
	aY = G
	aZ = H
ao:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(j == 8) != 0 {
		goto ap
	}
aq:
	iV = m.G1
	if iV == 0 {
		goto ar
	}
	aT = db
	h = bf
	f = aR
	bg = ab
	dd = ac
	d = U
	a0 = aX
	aF = aY
	Y = aZ
h:
	i6 = m.G1
	if i6 != 0 {
		goto as
	}
	bh = base.B2i32(f == 0)
at:
	i7 = m.G1
	if i7 == 0 {
		goto au
	}
	bP = aT
	bQ = bg
	bi = bh
av:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(j == 9) != 0 {
		goto aw
	}
	fn = bP
ax:
	jc = m.G1
	if jc == 0 {
		goto ay
	}
	bR = fn
	bS = bQ
	cy = a0
az:
	jd = m.G1
	if jd == 0 {
		goto aA
	}
	bT = bS
aB:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(j == 10) != 0 {
		goto aC
	}
aD:
	jg = m.G1
	if jg == 0 {
		goto aE
	}
	gm = cy
aF:
	de = bT
	ak = gm
aG:
	jh = m.G1
	if jh == 0 {
		goto aH
	}
	bj = bR
	bk = bi
	cz = aF
aI:
	ji = m.G1
	if ji == 0 {
		goto aJ
	}
	bU = de
aK:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(j == 11) != 0 {
		goto aL
	}
aM:
	jl = m.G1
	if jl == 0 {
		goto aN
	}
	fr = bj
	fs = bU
	gq = i
	gr = cz
aO:
	df = fr
	dg = fs
	gs = gq
	d0 = gr
aP:
	jo = m.G1
	if jo == 0 {
		goto aQ
	}
	ft = df
	bl = dg
	dh = bk
	d1 = ak
	cB = gs
	cC = d0
aR:
	jp = m.G1
	if jp != 0 {
		goto aS
	}
	bm = e + 48
aT:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(j == 12) != 0 {
		goto aU
	}
aV:
	js = m.G1
	if js == 0 {
		goto aW
	}
	di = dh
	d2 = d1
	d3 = Y
aX:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(j == 13) != 0 {
		goto aY
	}
	gt = cB
aZ:
	jv = m.G1
	if jv != 0 {
		goto a0
	}
	gu = 0
a1:
	bV = bm
	Q = bl
	P = di
	N = d2
	al = gt
	A = gu
	am = d3
a2:
	jw = m.G1
	if jw == 0 {
		goto a3
	}
	bW = bV
a4:
	jx = m.G1
	if bW != 0 {
		goto a5
	}
	fu = 1
a6:
	if fu != 0 {
		goto a7
	}
a8:
	jA = m.G1
	if jA == 0 {
		goto a9
	}
	bX = bW
	k = g
ba:
	jB = m.G1
	if jB == 0 {
		goto bb
	}
	dk = bX
	d4 = al
	d5 = am
bc:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(j == 15) != 0 {
		goto bd
	}
be:
	ku = m.G1
	if ku == 0 {
		goto bf
	}
	fF = dk
	a1 = d4
	Z = d5
bg:
	kv = m.G1
	if kv == 0 {
		goto bh
	}
	fH = fF
	gA = N
bi:
	fI = fH
	aG = gA
	E = a1
	O = Z
bj:
	kx = m.G1
	if kx == 0 {
		goto bk
	}
	dr = fI
bl:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(j == 16) != 0 {
		goto bm
	}
bn:
	kA = m.G1
	if kA == 0 {
		goto bo
	}
	gf = dr
	gg = h
	dx = f
	dy = Q
	dz = P
	dA = d
	cF = aG
	d6 = E
	d7 = A
	d8 = O
	d9 = k
bp:
	kV = m.G1
	if kV == 0 {
		goto bq
	}
	ca = gf
	cb = gg
br:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(j == 17) != 0 {
		goto bs
	}
bt:
	kZ = m.G1
	if kZ == 0 {
		goto bu
	}
	gh = ca
	dB = cb
	dC = dx
	dD = dy
	dE = dz
	dF = dA
	ea = cF
	eb = d6
	ec = d7
	ed = d8
	ee = d9
bv:
	k0 = m.G1
	if k0 == 0 {
		goto bw
	}
	cc = gh
bx:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(j == 18) != 0 {
		goto by
	}
bz:
	k4 = m.G1
	if k4 == 0 {
		goto bA
	}
	gi = cc
	dG = dB
	dH = dC
	dI = dD
	dJ = dE
	dK = dF
	ef = ea
	eg = eb
	eh = ec
	cG = ed
	ei = ee
bB:
	k5 = m.G1
	if k5 == 0 {
		goto bC
	}
	cd = gi
bD:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(j == 19) != 0 {
		goto bE
	}
bF:
	k9 = m.G1
	if k9 == 0 {
		goto bG
	}
	gj = cd
	gk = dG
	dL = dH
	dM = dI
	dN = dJ
	dO = dK
	ej = ef
	cH = eg
	ek = eh
	cI = cG
	el = ei
bH:
	la = m.G1
	if la == 0 {
		goto bI
	}
	ce = gj
	cf = gk
bJ:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(j == 20) != 0 {
		goto bK
	}
bL:
	le = m.G1
	if le == 0 {
		goto bM
	}
	bw = ce
	cg = cf
	ch = dL
	ci = dM
	cj = dN
	ck = dO
	cJ = ej
	cK = cH
	cL = ek
	cM = cI
	cN = el
i:
	lf = m.G1
	if lf == 0 {
		goto bN
	}
	bx = bw
	cl = cg
	cm = ch
	cn = ci
	co = cj
	cp = ck
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	cS = cN
j:
	lh = m.G1
	if lh == 0 {
		goto bO
	}
	cq = bx
	cr = cl
	dP = c
	dQ = cm
	dR = cn
	dS = co
	dT = cp
	em = cO
	en = cP
	eo = cQ
	ep = cR
	eq = cS
k:
	lj = m.G1
	if lj != 0 {
		goto bP
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	gl = lk ^ cr
bQ:
	cs = cq
	dU = dP
	dV = dQ
	dW = dR
	dX = dS
	dY = dT
	er = em
	es = en
	et = eo
	eu = ep
	ev = eq
	ct = gl
l:
	ll = m.G1
	if ll == 0 {
		goto bR
	}
bS:
	ad = cs
	ae = ct
	af = dU
	ag = dV
	ah = dW
	ai = dX
	aj = dY
	an = er
	ao = es
	ap = et
	aq = eu
	ar = ev
b:
	lm = m.G1
	if lm == 0 {
		goto bT
	}
	ay = ad
	az = ae
	aA = af
	aB = ag
	aC = ah
	aD = ai
	aE = aj
	aH = an
	aI = ao
	aJ = ap
	aK = aq
	aL = ar
c:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(j == 21) != 0 {
		goto bU
	}
bV:
	lp = m.G1
	if lp == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 76
	gG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(I)))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lz = *(*int64)(unsafe.Add(a, uint32(I)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(I)+36))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+40))
	lA = *(*int64)(unsafe.Add(a, uint32(I)+44))
	lB = *(*int64)(unsafe.Add(a, uint32(I)+52))
	lC = *(*int64)(unsafe.Add(a, uint32(I)+60))
	lD = *(*int64)(unsafe.Add(a, uint32(I)+68))
	gP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = gH
	V = gP
	B = gI
	c = gJ
	ew = gK
	cT = gL
	ex = gM
	a2 = gN
	cU = gO
	F = lz
	i = lA
	G = lB
	H = lC
	g = lD
	goto t
a:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = t
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(J)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(J)+52)) = w
	*(*int64)(unsafe.Add(a, uint32(J)+60)) = x
	*(*int64)(unsafe.Add(a, uint32(J)+68)) = y
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 76
	m.StepsLeft = b
	return 0
u:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	j = gW
	goto v
w:
	gY = m.G0
	ey = gY - 80
	m.G0 = ey
	bz = base.B2i32(aa <= 0)
	e = ey
	goto x
y:
	if bz != 0 {
		aQ = aa
		ba = V
		bb = bz
		bc = cT
		bd = a2
		be = cU
		goto e
	}
	ez = 2
	g0 = *(*int32)(unsafe.Add(a, uint32(aa<<(uint(ez)%32)+V-4)))
	g1 = m.G0
	eA = 16
	cV = g1 - eA
	m.G0 = cV
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = eB
	g2 = *(*int32)(unsafe.Add(a, uint32(eB+8)))
	m.StepsLeft = b - 1
	g3 = Fn8581(m, g2)
	a = m.M
	b = m.StepsLeft
	m.G0 = cV + eA
	a3 = g0
	a4 = ez
	bA = g3
	goto z
A:
	C = aa
	as = 2
	goto g
B:
	cW = 0
	g6 = m.G1
	if g6 == 2 {
		goto bX
	}
	aN = a3
	eE = cW
bY:
	hd = m.G1
	if hd == 2 {
		goto bZ
	}
	cX = cW
b0:
	hk = m.G1
	if hk == 0 {
		goto b1
	}
	bB = eE
	eG = cW
b2:
	hl = m.G1
	if hl == 0 {
		goto b3
	}
	bC = bB
b4:
	hm = m.G1
	eH = 0
	if base.B2i32(hm == eH)|base.B2i32(cX == eH) != 0 {
		goto b5
	}
	cY = aN
b6:
	hp = m.G1
	if hp == 0 {
		goto b7
	}
	a5 = cY
	eI = bC
b8:
	hq = m.G1
	if hq == 0 {
		goto b9
	}
	cZ = eI
ca:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(cX == 1) != 0 {
		goto cb
	}
	eK = a5
cc:
	hv = m.G1
	if hv == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hF = m.G1
	if hF == 1 {
		l = aa
		n = V
		o = c
		p = a3
		q = a4
		r = a2
		s = bA
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 0
		goto a
	}
	bD = c0
	goto C
bX:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 8
	ha = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(eD)))
	hc = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	aN = hb
	eE = hc
	goto bY
m:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = eN
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eL
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eM
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	c0 = 0
	goto f
bZ:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	cX = hj
	goto b0
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	bB = eF
	eG = eF & 32768
	goto b2
b3:
	if eG != 0 {
		a5 = aN
		eI = bB
		goto b8
	}
	bC = int32(uint32(bB)>>16) & 15
	goto b4
b5:
	m.StepsLeft = b - 1
	hn = Fn4739(m, aN, bC)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		eL = aN
		eM = bC
		eN = 0
		goto m
	}
	cY = hn
	goto b6
b7:
	c0 = cY
	goto f
b9:
	hr = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	cZ = hr
	goto ca
cb:
	m.StepsLeft = b - 1
	ht = Fn4739(m, a5, cZ)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	hu = m.G1
	if hu == eJ {
		eL = a5
		eM = cZ
		eN = eJ
		goto m
	}
	eK = ht
	goto cc
cd:
	c0 = eK
	goto f
D:
	eP = aa - 1
	if eP != 0 {
		C = eP
		as = bD
		goto g
	}
	aQ = 0
	ba = V
	bb = a3
	bc = a4
	bd = a2
	be = bD
	goto e
E:
	eQ = base.B2i32(uint32(C) < 2)
	if uint32(C) < 2 {
		goto ce
	}
	hI = *(*int32)(unsafe.Add(a, uint32(V+4)))
	c1 = hI
	c2 = 2
cf:
	hJ = base.B2i32(c2 != C)
	if c2 != C {
		aQ = C
		ba = V
		bb = hJ
		bc = c1
		bd = eQ
		be = as
		goto e
	}
	hK = *(*int32)(unsafe.Add(a, _consts[59]))
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	K = hL
	a6 = hK
	L = c1
	bE = eQ
	goto F
ce:
	c1 = a4
	c2 = 1
	goto cf
G:
	eR = hM
	goto H
I:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(j == 1) != 0 {
		goto cg
	}
	c3 = a6
ch:
	hQ = m.G1
	if hQ == 0 {
		goto ci
	}
cj:
	eT = c3
	goto J
cg:
	m.StepsLeft = b - 1
	hO = Fn7933(m, 16786084, 9)
	a = m.M
	b = m.StepsLeft
	eS = 1
	hP = m.G1
	if hP == eS {
		l = C
		n = K
		o = c
		p = a6
		q = L
		r = bE
		s = as
		u = F
		v = i
		w = G
		x = H
		y = g
		t = eS
		goto a
	}
	c3 = hO
	goto ch
ci:
	*(*int32)(unsafe.Add(a, _consts[59])) = c3
	goto cj
K:
	bF = eT
	goto L
M:
	eU = 1
	m.StepsLeft = b - 1
	hT = Fn3471(m, as, 18725348, eU, bF)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == eU {
		l = C
		n = K
		o = c
		p = bF
		q = L
		r = bE
		s = as
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 2
		goto a
	}
	eV = hT
	goto N
O:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a7 = eW
	a8 = base.B2i32(eW == 10)
	bG = 1
	goto P
Q:
	eX = hW
	goto R
S:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(j == 3) != 0 {
		goto ck
	}
	c8 = a7
cl:
	iB = m.G1
	if iB != 0 {
		goto cm
	}
	fa = base.B2i32(c8 != 0)
cn:
	fb = c8
	S = fa
	goto T
ck:
	c4 = 0
	hY = m.G1
	if hY == 2 {
		goto co
	}
	aO = a7
	bI = 16786084
	eY = c4
	eZ = c4
cp:
	h7 = m.G1
	if h7 == 2 {
		goto cq
	}
	c5 = c4
cr:
	ie = m.G1
	if ie == 0 {
		goto cs
	}
	a9 = eY
	at = eZ
ct:
	ih = m.G1
	if ih == 0 {
		goto cu
	}
	ii = m.G1
	e1 = 0
	if base.B2i32(ii == e1)|base.B2i32(c5 == e1) != 0 {
		goto cv
	}
cw:
	ik = m.G1
	if ik != 0 {
		goto cx
	}
	e2 = base.B2i32(aO != 2)
cy:
	bJ = e2
n:
	il = m.G1
	if il == 0 {
		goto cz
	}
	e3 = bJ
cA:
	im = m.G1
	if im == 0 {
		goto cB
	}
	c6 = aO
	c7 = bI
cC:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c5 == 1) != 0 {
		goto cD
	}
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iA = m.G1
	if iA == 1 {
		l = C
		n = K
		o = c
		p = a7
		q = L
		r = a8
		s = bG
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 3
		goto a
	}
	c8 = e9
	goto cl
co:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 16
	h2 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aO = h3
	bI = h4
	eY = h6
	eZ = h5
	goto cp
p:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = e8
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = e5
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = e7
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	e9 = 0
	goto o
cq:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	c5 = id
	goto cr
cs:
	ig = m.G0
	e0 = ig - 32
	m.G0 = e0
	a9 = 1
	at = e0
	goto ct
cu:
	switch aO {
	case 0:
		goto cG
	default:
	case 6:
		bJ = a9
		goto n
	}
	e3 = a9
	goto cA
cG:
	bJ = 0
	goto n
cv:
	m.StepsLeft = b - 1
	Fn4000(m, 17976224, at)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		e5 = aO
		e6 = bI
		e7 = a9
		e8 = 0
		goto p
	}
	goto cw
cx:
	e2 = a9
	goto cy
cz:
	m.G0 = at + 32
	e9 = bJ
	goto o
cB:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = aO
	in = *(*int32)(unsafe.Add(a, _consts[18]))
	c6 = in
	c7 = at + 16
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn3987(m, c6, 17976224, c7)
	a = m.M
	b = m.StepsLeft
	e4 = 1
	ip = m.G1
	if ip == e4 {
		e5 = c6
		e6 = c7
		e7 = e3
		e8 = e4
		goto p
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	fa = bG
	goto cn
U:
	iD = *(*int32)(unsafe.Add(a, _consts[60]))
	bL = iD
	goto V
W:
	m.StepsLeft = b - 1
	iF = Fn6069(m, K, bL)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		l = C
		n = K
		o = c
		p = bL
		q = L
		r = a8
		s = S
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 4
		goto a
	}
	T = iF
	goto X
Y:
	c9 = base.B2i32(C != 1)
	if C != 1 {
		aT = C
		h = K
		f = T
		bg = L
		dd = c9
		d = S
		a0 = F
		aF = G
		Y = H
		goto h
	}
	if T != 0 {
		aT = C
		h = K
		f = T
		bg = L
		dd = c9
		d = S
		a0 = F
		aF = G
		Y = H
		goto h
	}
	aP = e + 48
	au = c9
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn7818(m, aP, K, 10)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		l = aP
		n = K
		o = c
		p = T
		q = L
		r = au
		s = S
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 5
		goto a
	}
	goto ab
ac:
	if B == 0 {
		ay = aP
		az = K
		aA = c
		aB = T
		aC = L
		aD = au
		aE = S
		aH = F
		aI = i
		aJ = G
		aK = H
		aL = g
		goto c
	}
	if B&3 != 0 {
		ay = aP
		az = K
		aA = c
		aB = T
		aC = L
		aD = au
		aE = S
		aH = F
		aI = i
		aJ = G
		aK = H
		aL = g
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	fc = base.B2i32(bM&2048 == 0)
	if bM&2048 == 0 {
		da = bM
		bf = fc
		aR = T
		ab = L
		ac = au
		U = S
		goto ag
	}
	ay = bM
	az = fc
	aA = c
	aB = T
	aC = L
	aD = au
	aE = S
	aH = F
	aI = i
	aJ = G
	aK = H
	aL = g
	goto c
ad:
	fd = 1
	m.StepsLeft = b - 1
	Fn8595(m, aQ, fd, 2)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == fd {
		l = aQ
		n = ba
		o = c
		p = bb
		q = bc
		r = bd
		s = be
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bN = da
	goto ai
aj:
	fe = iO
	goto ak
al:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(j == 7) != 0 {
		goto cH
	}
cI:
	goto am
cH:
	m.StepsLeft = b - 1
	Fn7558(m, B)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		l = bN
		n = bf
		o = c
		p = aR
		q = ab
		r = ac
		s = U
		u = F
		v = i
		w = G
		x = H
		y = g
		t = 7
		goto a
	}
	goto cI
an:
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	cu = int64(uint64(dZ) >> 3)
	cv = int64(*(*int32)(unsafe.Add(a, uint32(B+12))))
	ff = base.B2i32(uint64(cv) <= uint64(cu))
	if uint64(cv) <= uint64(cu) {
		gf = ff
		gg = bf
		dx = aR
		dy = ab
		dz = ac
		dA = U
		cF = dZ
		d6 = i
		d7 = cv
		d8 = cu
		d9 = g
		goto bp
	}
	db = ff
	aX = dZ
	aY = cv
	aZ = cu
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7558(m, B)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		l = db
		n = bf
		o = c
		p = aR
		q = ab
		r = ac
		s = U
		u = aX
		v = i
		w = aY
		x = aZ
		y = g
		t = 8
		goto a
	}
	goto aq
ar:
	fg = B + 16
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	if iW == 1 {
		goto cJ
	}
	if U != 0 {
		goto cK
	}
	cw = aX ^ 7
cL:
	fj = base.I32_wrap_i64(cw)
	bO = aR
	cx = cw
	fk = base.I32_wrap_i64(int64(uint64(cw) >> 3))
cM:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if iY&32 != 0 {
		goto cN
	}
	fl = fg
cO:
	W = fk + fl
	fm = 1
	aS = fm << (uint(fj&7) % 32)
	switch c - fm {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	i1 = int32(int64(i0) | int64(aS))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(i1)
	ad = W
	ae = aS
	af = c
	ag = bO
	ah = ab
	ai = ac
	aj = U
	an = cx
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
cJ:
	fh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fi = fh ^ 7
	if U != 0 {
		goto cR
	}
	dc = fi
cS:
	iX = base.I32_div_s(dc, int32(8))
	fj = dc
	bO = fi
	cx = aX
	fk = iX
	goto cM
cR:
	dc = fh
	goto cS
cK:
	cw = aX
	goto cL
cN:
	iZ = *(*int32)(unsafe.Add(a, uint32(fg)))
	fl = iZ
	goto cO
cQ:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	i5 = int32(int64(i4) ^ int64(aS))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(i5)
	ad = W
	ae = aS
	af = c
	ag = bO
	ah = ab
	ai = ac
	aj = U
	an = cx
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
cP:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	i3 = i2 & int32(int64(aS)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(i3)
	ad = W
	ae = aS
	af = c
	ag = bO
	ah = ab
	ai = ac
	aj = U
	an = cx
	ao = i
	ap = aY
	aq = aZ
	ar = g
	goto b
as:
	bh = dd
	goto at
au:
	if bh != 0 {
		ft = aT
		bl = bg
		dh = bh
		d1 = a0
		cB = i
		cC = aF
		goto aR
	}
	i8 = base.B2i32(aT == 2)
	if aT == 2 {
		gh = i8
		dB = h
		dC = f
		dD = bg
		dE = bh
		dF = d
		ea = a0
		eb = i
		ec = aF
		ed = Y
		ee = g
		goto bv
	}
	bP = e + 76
	bQ = e + 72
	bi = e + 68
	goto av
aw:
	m.StepsLeft = b - 1
	ja = Fn6811(m, h, bP, bQ, bi)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		l = bP
		n = h
		o = c
		p = f
		q = bQ
		r = bi
		s = d
		u = a0
		v = i
		w = aF
		x = Y
		y = g
		t = 9
		goto a
	}
	fn = ja
	goto ax
ay:
	fo = *(*int32)(unsafe.Add(a, uint32(e)+76))
	bR = fo
	bS = base.B2i32(fo == 2)
	cy = 0
	goto az
aA:
	if bS != 0 {
		de = bS
		ak = cy
		goto aG
	}
	bT = e + 48
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn7818(m, bT, bR, h)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		l = bR
		n = h
		o = c
		p = f
		q = bT
		r = bi
		s = d
		u = cy
		v = i
		w = aF
		x = Y
		y = g
		t = 10
		goto a
	}
	goto aD
aE:
	lE = *(*int64)(unsafe.Add(a, uint32(e)+48))
	gm = lE
	goto aF
aH:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bj = fp
	bk = base.B2i32(fp == 2)
	cz = ak
	goto aI
aJ:
	if bk != 0 {
		df = bj
		dg = de
		gs = i
		d0 = cz
		goto aP
	}
	bU = e + 48
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn7818(m, bU, bj, h)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		l = bj
		n = h
		o = c
		p = f
		q = bU
		r = bk
		s = d
		u = ak
		v = i
		w = cz
		x = Y
		y = g
		t = 11
		goto a
	}
	goto aM
aN:
	gn = *(*int64)(unsafe.Add(a, uint32(e)+48))
	fq = base.B2i32(gn != -1)
	jm = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cA = gn + base.I64_extend_i32_u(fq&base.B2i32(jm == 0))
	jn = base.B2i32(uint64(ak) < uint64(cA))
	if uint64(ak) < uint64(cA) {
		goto cT
	}
	gp = ak
cU:
	fr = jn
	fs = fq
	gq = cA
	gr = gp
	goto aO
cT:
	gp = cA
	goto cU
aQ:
	bV = df
	Q = dg
	P = bk
	N = ak
	al = 0
	A = d0
	am = Y
	goto a2
aS:
	bm = ft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn7818(m, bm, h, 10)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		l = bm
		n = h
		o = c
		p = f
		q = bl
		r = dh
		s = d
		u = d1
		v = cB
		w = cC
		x = Y
		y = g
		t = 12
		goto a
	}
	goto aV
aW:
	lF = *(*int64)(unsafe.Add(a, uint32(e)+48))
	di = 0
	d2 = 0
	d3 = lF
	goto aX
aY:
	m.StepsLeft = b - 1
	lG = Fn7819(m, bl)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		l = bm
		n = h
		o = c
		p = f
		q = bl
		r = di
		s = d
		u = d2
		v = cB
		w = cC
		x = d3
		y = g
		t = 13
		goto a
	}
	gt = lG
	goto aZ
a0:
	gu = cC
	goto a1
a3:
	if B == 0 {
		ay = bV
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aE = d
		aH = N
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	if B&3 != 0 {
		ay = bV
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aE = d
		aH = N
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	if dj&2048 != 0 {
		ay = dj
		az = h
		aA = c
		aB = f
		aC = Q
		aD = P
		aE = d
		aH = N
		aI = al
		aJ = A
		aK = am
		aL = g
		goto c
	}
	bW = base.B2i32(dj&16415 != 16389)
	goto a4
a5:
	fu = jx
	goto a6
a7:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 14) != 0 {
		goto cV
	}
cW:
	goto a8
cV:
	m.StepsLeft = b - 1
	Fn7558(m, B)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		l = bW
		n = h
		o = c
		p = f
		q = Q
		r = P
		s = d
		u = N
		v = al
		w = A
		x = am
		y = g
		t = 14
		goto a
	}
	goto cW
a9:
	gv = int64(*(*int32)(unsafe.Add(a, uint32(B+12))))
	if gv < 0 {
		goto cX
	}
	gw = gv << 3
cY:
	bX = base.B2i32(f == 0)
	k = gw
	goto ba
cX:
	gw = -1
	goto cY
bb:
	if bX != 0 {
		fF = bX
		a1 = al
		Z = am
		goto bg
	}
	fv = base.B2i32(uint64(k) < uint64(N))
	if fv == 0 {
		goto cZ
	}
	fx = fv
	gy = al
	gz = am
c0:
	dk = fx
	d4 = gy
	d5 = gz
	goto bc
cZ:
	cD = k - N
	if P != 0 {
		goto c1
	}
	gx = A
c2:
	cE = gx - N
	fw = base.B2i32(uint64(cE) <= uint64(cD))
	if uint64(cE) <= uint64(cD) {
		fI = fw
		aG = N
		E = cE
		O = cD
		goto bj
	}
	fx = fw
	gy = cE
	gz = cD
	goto c0
c1:
	gx = k
	goto c2
bd:
	bn = 0
	jD = m.G1
	if jD == 2 {
		goto c3
	}
	X = h
	fy = bn
	fz = bn
	fA = bn
	fB = bn
c4:
	jN = m.G1
	if jN == 2 {
		goto c5
	}
	aU = bn
c6:
	jU = m.G1
	if jU == 0 {
		goto c7
	}
	bY = fy
	aV = fz
	dl = fA
	dm = fB
c8:
	jW = m.G1
	fC = 0
	if base.B2i32(jW == fC)|base.B2i32(aU == fC) != 0 {
		goto c9
	}
	fD = bY
da:
	jZ = m.G1
	if jZ == 0 {
		goto db
	}
	bZ = fD
dc:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(aU == 1) != 0 {
		goto dd
	}
	dn = bZ
de:
	j4 = m.G1
	if j4 != 0 {
		goto df
	}
	b0 = base.B2i32(dn == 0)
dg:
	j5 = m.G1
	if j5 == 0 {
		goto dh
	}
	b1 = b0
di:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aU == 2) != 0 {
		goto dj
	}
	bq = b1
dk:
	ka = m.G1
	if ka == 0 {
		goto dl
	}
	b2 = X
dm:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aU == 3) != 0 {
		goto dn
	}
do:
	ke = m.G1
	if ke == 0 {
		goto dp
	}
	do = b2
	dp = bq
q:
	kf = m.G1
	if kf == 0 {
		goto dq
	}
	dq = do
dr:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(aU == 4) != 0 {
		goto ds
	}
dt:
	kj = m.G1
	if kj == 0 {
		goto du
	}
dv:
	kt = m.G1
	if kt == 1 {
		l = dk
		n = h
		o = c
		p = f
		q = Q
		r = P
		s = d
		u = N
		v = d4
		w = A
		x = d5
		y = k
		t = 15
		goto a
	}
	goto be
c3:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 20
	jH = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(bo)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	X = jI
	fy = jM
	fz = jJ
	fA = jK
	fB = jL
	goto c4
d:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = bt
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = dm
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 20
	goto dv
c5:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	aU = jT
	goto c6
c7:
	jV = m.G0
	bp = jV - 16
	m.G0 = bp
	bY = bp + 12
	aV = bp
	dl = bp + 8
	dm = bp + 4
	goto c8
c9:
	m.StepsLeft = b - 1
	jX = Fn6811(m, X, bY, dl, dm)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		br = X
		bs = bY
		bt = 0
		goto d
	}
	fD = jX
	goto da
db:
	j0 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bZ = j0
	goto dc
dd:
	m.StepsLeft = b - 1
	j2 = Fn7856(m, bZ)
	a = m.M
	b = m.StepsLeft
	fE = 1
	j3 = m.G1
	if j3 == fE {
		br = X
		bs = bZ
		bt = fE
		goto d
	}
	dn = j2
	goto de
df:
	b0 = dn
	goto dg
dh:
	if b0 != 0 {
		do = X
		dp = b0
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	b1 = j6
	goto di
dj:
	m.StepsLeft = b - 1
	j8 = Fn7856(m, b1)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		br = X
		bs = b1
		bt = 2
		goto d
	}
	bq = j8
	goto dk
dl:
	if bq == 0 {
		do = X
		dp = bq
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = X
	kb = *(*int32)(unsafe.Add(a, _consts[61]))
	b2 = kb
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn3987(m, b2, 16859948, aV)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		br = b2
		bs = bq
		bt = 3
		goto d
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	kg = *(*int32)(unsafe.Add(a, _consts[61]))
	dq = kg
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn3987(m, dq, 16859871, 0)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		br = dq
		bs = dp
		bt = 4
		goto d
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	kw = base.B2i32(uint64(k) < uint64(Z))
	if uint64(k) < uint64(Z) {
		gi = kw
		dG = h
		dH = f
		dI = Q
		dJ = P
		dK = d
		ef = N
		eg = a1
		eh = A
		cG = Z
		ei = k
		goto bB
	}
	fG = base.B2i32(uint64(k-Z) < uint64(a1))
	if uint64(k-Z) < uint64(a1) {
		gj = fG
		gk = h
		dL = f
		dM = Q
		dN = P
		dO = d
		ej = N
		cH = a1
		ek = A
		cI = Z
		el = k
		goto bH
	}
	fH = fG
	gA = Z
	goto bi
bk:
	fJ = base.B2i32(E == 0)
	if E == 0 {
		ad = fJ
		ae = h
		af = c
		ag = f
		ah = Q
		ai = P
		aj = d
		an = aG
		ao = E
		ap = A
		aq = O
		ar = k
		goto b
	}
	dr = fJ
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn7558(m, B)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		l = dr
		n = h
		o = c
		p = f
		q = Q
		r = P
		s = d
		u = aG
		v = E
		w = A
		x = O
		y = k
		t = 16
		goto a
	}
	goto bn
bo:
	fK = B + 16
	b3 = base.I32_wrap_i64(aG) & 7
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if kB&32 != 0 {
		goto dw
	}
	D = fK
dx:
	gB = 3
	bv = base.I32_wrap_i64(int64(uint64(aG) >> (uint(gB) % 64)))
	z = bv + D
	R = aG + E - 1
	aW = base.I32_wrap_i64(R) & 7
	av = base.I32_wrap_i64(int64(uint64(R) >> (uint(gB) % 64)))
	if av == bv {
		goto dy
	}
	fN = 255
	if d != 0 {
		goto dz
	}
	b4 = int32(uint32(fN) >> (uint(b3) % 32))
dA:
	switch c - 1 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ds = kJ | b4
r:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ds)
	ax = av + (bv ^ -1)
	if 0 < ax {
		goto dD
	}
	gd = 255
	ge = aW ^ 7
	if d != 0 {
		goto dE
	}
	b9 = gd << (uint(ge) % 32)
dF:
	dw = D + av
	switch c - 1 {
	case 0:
		bw = dw
		cg = b9
		ch = f
		ci = z
		cj = D
		ck = d
		cJ = R
		cK = E
		cL = A
		cM = O
		cN = k
		goto i
	case 1:
		cq = dw
		cr = b9
		dP = c
		dQ = f
		dR = z
		dS = D
		dT = d
		em = R
		en = E
		eo = A
		ep = O
		eq = k
		goto k
	default:
		bx = dw
		cl = b9
		cm = f
		cn = z
		co = D
		cp = d
		cO = R
		cP = E
		cQ = A
		cR = O
		cS = k
		goto j
	}
dw:
	kC = *(*int32)(unsafe.Add(a, uint32(fK)))
	D = kC
	goto dx
dy:
	if d != 0 {
		goto dG
	}
	fM = 255
	aw = fM << (uint(aW^7) % 32) & int32(uint32(fM)>>(uint(b3)%32))
dH:
	switch c - 1 {
	case 0:
		goto dI
	case 1:
		goto dJ
	default:
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	kE = kD | aw
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(kE)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	aj = d
	an = R
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dG:
	fL = 255
	aw = fL << (uint(b3) % 32) & int32(uint32(fL)>>(uint(aW^7)%32))
	goto dH
dJ:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	kI = kH ^ aw
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(kI)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	aj = d
	an = R
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dI:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	kG = kF & (aw ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(kG)
	ad = aw
	ae = h
	af = c
	ag = f
	ah = z
	ai = D
	aj = d
	an = R
	ao = E
	ap = A
	aq = O
	ar = k
	goto b
dz:
	b4 = fN << (uint(b3) % 32)
	goto dA
dC:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ds = kL ^ b4
	goto r
dB:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ds = kK & (b4 ^ -1)
	goto r
dD:
	fO = 1
	fP = z + fO
	switch c - fO {
	case 0:
		goto dK
	case 1:
		goto dL
	default:
	}
	if ax != 0 {
		goto dM
	}
dN:
	f7 = 255
	f8 = aW ^ 7
	if d != 0 {
		goto dO
	}
	f9 = f7 << (uint(f8) % 32)
dP:
	bx = D + av
	cl = f9
	cm = f
	cn = z
	co = D
	cp = d
	cO = R
	cP = E
	cQ = A
	cR = O
	cS = k
	goto j
dK:
	if ax != 0 {
		goto dQ
	}
dR:
	ga = 255
	gb = aW ^ 7
	if d != 0 {
		goto dS
	}
	gc = ga << (uint(gb) % 32)
dT:
	bw = D + av
	cg = gc
	ch = f
	ci = z
	cj = D
	ck = d
	cJ = R
	cK = E
	cL = A
	cM = O
	cN = k
	goto i
dL:
	fQ = 3
	fR = ax & fQ
	fS = 0
	if uint32(fQ) <= uint32(av-bv-2) {
		goto dU
	}
	fY = c
	dv = fS
dV:
	b8 = D + (dv + bv) + 1
	fZ = fR
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	kU = kT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(kU)
	f0 = 1
	f1 = fZ - f0
	if f1 != 0 {
		b8 = b8 + f0
		fZ = f1
		goto dW
	}
	f2 = fY
	f3 = dv
dX:
	f4 = 255
	f5 = aW ^ 7
	if d != 0 {
		goto dY
	}
	f6 = f4 << (uint(f5) % 32)
dZ:
	cq = D + av
	cr = f6
	dP = f2
	dQ = f3
	dR = z
	dS = D
	dT = d
	em = R
	en = E
	eo = A
	ep = O
	eq = k
	goto k
dU:
	dt = fS
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = dt + z
	fT = b5 + 1
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	b6 = -1
	kN = kM ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(kN)
	fU = b5 + 2
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	kP = kO ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fU))) = uint8(kP)
	fV = b5 + 3
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	kR = kQ ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(kR)
	fW = 4
	fX = b5 + fW
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	du = kS ^ b6
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(du)
	b7 = dt + fW
	if ax&2147483644 != b7 {
		dt = b7
		goto d0
	}
	if fR == 0 {
		f2 = du
		f3 = b7
		goto dX
	}
	fY = du
	dv = b7
	goto dV
dY:
	f6 = int32(uint32(f4) >> (uint(f5) % 32))
	goto dZ
dM:
	base.MemoryFill(m, fP, int32(255), ax)
	goto dN
dO:
	f9 = int32(uint32(f7) >> (uint(f8) % 32))
	goto dP
dQ:
	base.MemoryFill(m, fP, int32(0), ax)
	goto dR
dS:
	gc = int32(uint32(ga) >> (uint(gb) % 32))
	goto dT
dE:
	b9 = int32(uint32(gd) >> (uint(ge) % 32))
	goto dF
bq:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cF
	kW = *(*int32)(unsafe.Add(a, _consts[61]))
	ca = kW
	cb = e + 32
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3987(m, ca, 16859773, cb)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		l = ca
		n = cb
		o = c
		p = dx
		q = dy
		r = dz
		s = dA
		u = cF
		v = d6
		w = d7
		x = d8
		y = d9
		t = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	k1 = *(*int32)(unsafe.Add(a, _consts[18]))
	cc = k1
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3987(m, cc, 16884326, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		l = cc
		n = dB
		o = c
		p = dC
		q = dD
		r = dE
		s = dF
		u = ea
		v = eb
		w = ec
		x = ed
		y = ee
		t = 18
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(e))) = cG
	k6 = *(*int32)(unsafe.Add(a, _consts[61]))
	cd = k6
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3987(m, cd, 16859773, e)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		l = cd
		n = dG
		o = c
		p = dH
		q = dI
		r = dJ
		s = dK
		u = ef
		v = eg
		w = eh
		x = cG
		y = ei
		t = 19
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cH
	lb = *(*int32)(unsafe.Add(a, _consts[61]))
	ce = lb
	cf = e + 16
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3987(m, ce, 16859803, cf)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		l = ce
		n = cf
		o = c
		p = dL
		q = dM
		r = dN
		s = dO
		u = ej
		v = cH
		w = ek
		x = cI
		y = el
		t = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	cs = bw
	dU = c
	dV = ch
	dW = ci
	dX = cj
	dY = ck
	er = cJ
	es = cK
	et = cL
	eu = cM
	ev = cN
	ct = lg & (cg ^ -1)
	goto l
bO:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	cs = bx
	dU = c
	dV = cm
	dW = cn
	dX = co
	dY = cp
	er = cO
	es = cP
	et = cQ
	eu = cR
	ev = cS
	ct = li | cl
	goto l
bP:
	gl = cr
	goto bQ
bR:
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ct)
	goto bS
bT:
	m.G0 = e + 80
	m.StepsLeft = b
	return B
bU:
	m.StepsLeft = b - 1
	Fn4097(m, B)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aC
		r = aD
		s = aE
		u = aH
		v = aI
		w = aJ
		x = aK
		y = aL
		t = 21
		goto a
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, eV, eW, eX, eY, eZ, F, e0, e1, e2, e3, e4, e5, e6, e7, d int32
	var i, g, j, cJ, cK, cL, cM, e8, e9, fa, fb, fc, fd, fe, k, ff int32
	var fg, fh, fi, cN, t, q, e, u, fj, cO, aV, aW, aC, fk, cP, fl int32
	var fm, fn, fo, fp, aD, fq, fr, fs, ft, fu, aX, J, cQ, K, cR, fv int32
	var fw, fx, fy, fz, fA, fB, cS, fC, aE, bP, fD, cT, af, bQ, fE, fF int32
	var cU, fG, aY, bR, aF, aG, bS, aZ, fH, cV, fI, fJ, cW, fK, bT, bU int32
	var bV, fL, ag, cX, cY, a0, cZ, c0, c1, aH, ah, fM, c2, c3, a1, fN int32
	var fO, fP, fQ, fR, fS, fT, aI, fU, fV, fW, c4, fX, a2, fY, c5, c6 int32
	var aJ, aK, fZ, bW, f0, bX, c7, f1, c8, c9, bY, bZ, f2, da, db, f3 int32
	var dc, ai, dd, de, b0, b1, b2, a3, a4, df, dg, dh, di, b3, f4, a5 int32
	var f5, dj, dk, f6, dl, a6, dm, dn, do, dp, b4, b5, b6, dq, dr, ds int32
	var dt, du, f7, dv, f8, dw, a7, dx, dy, dz, dA, b7, b8, b9, dB, dC int32
	var dD, dE, dF, f9, dG, ga, dH, aj, ca, cb, cc, dI, a8, a9, dJ, dK int32
	var dL, dM, dN, cd, gb, gc, dO, gd, dP, L, ak, al, G, dQ, dR, am int32
	var ba, dS, dT, dU, dV, an, ge, dW, bb, gf, dX, dY, dZ, aL, aM, aN int32
	var bc, d0, bd, be, ce, d1, d2, d3, d4, bf, gg, bg, gh, cf, gi, gj int32
	var gk, gl, gm, B, gn, gp, gq, gr, gs, gt, gu, gv, gw, x, cg, d5 int32
	var h, ch, d6, d7, bh, bi, gx, gy, gz, gA, gB, gC, gD, H, gE, gF int32
	var d8, d9, ci, bj, N, gG, O, z, gH, ea, gI, gJ, y, gK, cj, gL int32
	var gM, bk, gN, gO, eb, gP, C, gQ, ec, gR, bl, P, gS, gT, gU, ao int32
	var gV, gW, bm, gX, gY, gZ, bn, g0, g1, aO, g2, g3, bo, g4, g5, bp int32
	var g6, g7, g8, ck, g9, bq, ha, hb, aP, br, hc, hd, he, cl, hf, bs int32
	var ed, cm, hg, hh, cn, ap, co, hi, hj, hk, cp, hl, cq, cr, ee, hm int32
	var hn, ef, cs, eg, eh, aq, ho, ei, aQ, hp, Q, R, S, T, U, V int32
	var W, X, hq, hr, hs, ht, hu, hv, D, hw, hx, hy, ej, ek, hz, ct int32
	var hA, el, cu, cv, cw, cx, cy, cz, cA, cB, cC, hB, em, Y, ar, as int32
	var at, Z, aa, ab, ac, au, hC, cD, en, eo, ep, eq, er, es, et, eu int32
	var hD, cE, hE, ev, ew, ex, ey, r, v, w, E, av, aR, f, s, aw int32
	var hF, ez, ax, bt, hG, ay, eA, eB, bu, az, hH, eC, eD, aS, bv, hI int32
	var hJ, hK, aA, hL, hM, eE, eF, eG, eH, bw, bx, by, bz, bA, hN, bB int32
	var bC, aT, bD, A, eI, ad, hO, aB, cF, hP, hQ, hR, cG, hS, bE, eJ int32
	var eK, cH, hT, eL, ae, hU, eM, bF, cI, hV, eN, eO, eP, eQ, eR, eS int32
	var l, n, o, p, eT, hW, eU, aU, hX, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, hY, hZ, h0, h1, h2, h3, I, h4, h5, h6 int32
	_ = hE
	c = 0
	eV = m.G1
	if eV == 2 {
		goto t
	}
	d = l0
	i = l1
	g = l2
	j = l3
	cJ = c
	cK = c
	cL = c
	cM = c
u:
	e8 = m.G1
	if e8 == 2 {
		goto v
	}
	k = c
w:
	ff = m.G1
	if ff == 0 {
		goto x
	}
	cN = c
	t = cJ
	q = cK
	e = cL
	u = cM
y:
	fj = m.G1
	if fj == 0 {
		goto z
	}
	aV = t
	aW = q
	aC = u
A:
	fk = m.G1
	cP = 0
	if base.B2i32(fk == cP)|base.B2i32(k == cP) != 0 {
		goto B
	}
	a2 = aW
C:
	fY = m.G1
	if fY == 0 {
		goto D
	}
	c6 = aV
	aJ = a2
	aK = aC
E:
	fZ = m.G1
	if fZ == 0 {
		goto F
	}
	c9 = c6
	bY = aJ
	bZ = aK
G:
	f2 = m.G1
	if f2 == 0 {
		goto H
	}
	ai = d
	dd = i
	de = g
	b0 = j
	b1 = c9
	b2 = bY
	a3 = e
	a4 = bZ
	df = c
	dg = c
	dh = c
	di = c
	b3 = k
I:
	f4 = m.G1
	if f4 == 0 {
		goto J
	}
	a6 = ai
	dm = dd
	dn = de
	do = b0
	dp = b1
	b4 = b2
	b5 = a3
	b6 = a4
	dq = df
	dr = dg
	ds = dh
	dt = di
	du = b3
K:
	f7 = m.G1
	if f7 == 0 {
		goto L
	}
	a7 = a6
	dx = dm
	dy = dn
	dz = do
	dA = dp
	b7 = b4
	b8 = b5
	b9 = b6
	dB = dq
	dC = dr
	dD = ds
	dE = dt
	dF = du
M:
	f9 = m.G1
	if f9 == 0 {
		goto N
	}
	aj = a7
	ca = dx
	cb = dy
	cc = dz
	dI = dA
	a8 = b7
	a9 = b8
	dJ = b9
	dK = dB
	dL = dC
	dM = dD
	dN = dE
	cd = dF
O:
	gb = m.G1
	if gb == 0 {
		goto P
	}
	L = aj
	ak = ca
	al = cb
	G = cc
	dQ = dI
	dR = a8
	am = a9
	ba = dJ
	dS = dK
	dT = dL
	dU = dM
	dV = dN
	an = cd
Q:
	ge = m.G1
	if ge == 0 {
		goto R
	}
	aL = L
	aM = ak
	aN = al
	bc = G
	d0 = dQ
	bd = dR
	be = am
	ce = ba
	d1 = dS
	d2 = dT
	d3 = dU
	d4 = dV
	bf = an
S:
	gg = m.G1
	if gg != 0 {
		goto T
	}
	bg = 0
U:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bf == 1) != 0 {
		goto V
	}
	ct = ce
W:
	hA = m.G1
	if hA == 0 {
		goto X
	}
	cu = aL
	cv = aM
	cw = aN
	cx = bc
	cy = bg
	cz = bd
	cA = be
	cB = ct
	cC = bf
o:
	hB = m.G1
	if hB != 0 {
		goto Y
	}
	em = 2
Z:
	Y = cu
	ar = cv
	as = cw
	at = cx
	Z = em
	aa = cz
	ab = cA
	ac = cB
	au = cC
c:
	hC = m.G1
	if hC == 0 {
		goto aa
	}
	cD = Y
	en = ar
	eo = as
	ep = at
	eq = Z
	er = aa
	es = ab
	et = ac
	eu = au
ab:
	hD = m.G1
	if hD == 0 {
		goto ac
	}
	ex = eq
	ey = et
ad:
	r = cD
	v = en
	w = eo
	E = ep
	av = ex
	aR = er
	f = es
	s = ey
	aw = eu
e:
	hF = m.G1
	if hF == 0 {
		goto ae
	}
	ax = av
	bt = aR
af:
	hG = m.G1
	if hG == 0 {
		goto ag
	}
	bu = ax
	az = bt
ah:
	hH = m.G1
	if hH == 0 {
		goto ai
	}
	aS = v
	bv = bu
aj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(aw == 2) != 0 {
		goto ak
	}
	aA = w
al:
	hL = m.G1
	if hL == 0 {
		goto am
	}
	eG = r
	eH = az
an:
	bw = eG
	bx = aS
	by = aA
	bz = bv
	bA = eH
j:
	hN = m.G1
	if hN == 0 {
		goto ao
	}
	bB = bw
	bC = bx
	aT = by
	bD = bz
	A = bA
k:
	eI = bB
	ad = bD
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto aq
	}
	cF = eI
ar:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(aw == 3) != 0 {
		goto as
	}
	cG = cF
at:
	hS = m.G1
	if hS == 0 {
		goto au
	}
	eK = cG
	cH = ad
av:
	hT = m.G1
	if hT == 0 {
		l = cH
		n = A
		o = f
		p = s
		goto a
	}
	eL = eK
	ae = cH
aw:
	hU = m.G1
	if hU == 0 {
		goto ax
	}
	eQ = ae
	eR = A
	eS = s
ay:
	l = eQ
	n = eR
	o = f
	p = eS
a:
	if l != o {
		goto az
	}
	eT = p
aA:
	hW = m.G1
	if hW != 0 {
		goto aB
	}
	eU = eT
aC:
	aU = eU
f:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 32
	eZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	d = e0
	i = e1
	g = e2
	j = e3
	cJ = e4
	cK = e5
	cL = e7
	cM = e6
	goto u
g:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bO
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = bM
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 32
	m.StepsLeft = b
	return 0
v:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	k = fe
	goto w
x:
	fg = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if fg != 1 {
		goto aE
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if i <= 0 {
		goto aF
	}
	if d == 0 {
		goto aG
	}
	if fh&1 != 0 {
		goto aH
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cN = fi
	t = 1
	q = -1
	e = d + i
	u = 14
	goto y
aE:
	m.StepsLeft = b
	return -1
aF:
	m.StepsLeft = b
	return -1
aG:
	m.StepsLeft = b
	return -1
aH:
	m.StepsLeft = b
	return -1
z:
	switch cN {
	case 0:
		aU = q
		goto f
	default:
		aL = d
		aM = i
		aN = g
		bc = j
		d0 = t
		bd = q
		be = e
		ce = u
		d1 = c
		d2 = c
		d3 = c
		d4 = c
		bf = k
		goto S
	case 33:
		L = d
		ak = i
		al = g
		G = j
		dQ = t
		dR = q
		am = e
		ba = u
		dS = c
		dT = c
		dU = c
		dV = c
		an = k
		goto Q
	case 36:
	case 37, 38, 47, 94, 96, 124, 126:
		Y = d
		ar = i
		as = g
		at = j
		Z = t
		aa = q
		ab = e
		ac = u
		au = k
		goto c
	case 42:
		a6 = d
		dm = i
		dn = g
		do = j
		dp = t
		b4 = q
		b5 = e
		b6 = u
		dq = c
		dr = c
		ds = c
		dt = c
		du = k
		goto K
	case 43, 45:
		a7 = d
		dx = i
		dy = g
		dz = j
		dA = t
		b7 = q
		b8 = e
		b9 = u
		dB = c
		dC = c
		dD = c
		dE = c
		dF = k
		goto M
	case 60:
		c6 = t
		aJ = q
		aK = u
		goto E
	case 61:
		ai = d
		dd = i
		de = g
		b0 = j
		b1 = t
		b2 = q
		a3 = e
		a4 = u
		df = c
		dg = c
		dh = c
		di = c
		b3 = k
		goto I
	case 62:
		c9 = t
		bY = q
		bZ = u
		goto G
	case 64:
		cD = d
		en = i
		eo = g
		ep = j
		eq = t
		er = q
		es = e
		et = u
		eu = k
		goto ab
	case 91:
		aj = d
		ca = i
		cb = g
		cc = j
		dI = t
		a8 = q
		a9 = e
		dJ = u
		dK = c
		dL = c
		dM = c
		dN = c
		cd = k
		goto O
	}
	cO = 1
	aV = cO
	aW = d + cO
	aC = 6
	goto A
B:
	fl = m.G1
	if fl == 2 {
		goto aI
	}
	aX = g
	J = aW
	cQ = c
	K = e
	cR = c
aJ:
	fv = m.G1
	if fv == 2 {
		goto aK
	}
	cS = c
aL:
	fC = m.G1
	if fC == 0 {
		goto aM
	}
	aE = cQ
	bP = cR
aN:
	fD = m.G1
	if fD == 0 {
		goto aO
	}
	af = bP
	bQ = c
aP:
	fE = m.G1
	if fE == 0 {
		goto aQ
	}
	cU = bQ
aR:
	fG = m.G1
	if fG == 0 {
		goto aS
	}
	aG = J
	bS = aE
	aZ = af
aT:
	fH = m.G1
	cV = 0
	if base.B2i32(fH == cV)|base.B2i32(cS == cV) != 0 {
		goto aU
	}
	cW = aX
aV:
	fK = m.G1
	if fK == 0 {
		goto aW
	}
	bT = aG
	bU = bS
	bV = aZ
aX:
	fL = m.G1
	if fL == 0 {
		goto aY
	}
	c0 = bT
	c1 = bU
aZ:
	aH = c0
	ah = c1
h:
	fM = m.G1
	if fM == 0 {
		goto a0
	}
	c3 = ah
a1:
	a1 = c3
l:
	fN = m.G1
	if fN == 0 {
		c4 = a1
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fX = m.G1
	if fX == 1 {
		bG = d
		bH = i
		bI = g
		bJ = j
		bK = aV
		bL = aW
		bM = e
		bN = aC
		bO = 0
		goto g
	}
	a2 = c4
	goto C
aI:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 20
	fp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(aD)))
	fr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aX = fs
	J = fq
	cQ = fu
	K = fr
	cR = ft
	goto aJ
a2:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = bS
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	c4 = 0
	goto p
aK:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cS = fB
	goto aL
aM:
	aE = 0
	bP = base.B2i32(uint32(K) <= uint32(J))
	goto aN
aO:
	if bP != 0 {
		a1 = aE
		goto l
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	af = cT
	bQ = base.B2i32(uint32(cT-127) < 4294967202)
	goto aP
aQ:
	if bQ != 0 {
		goto a3
	}
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af-32)>>3)&536870908)+uint32(_consts[62])))
	if int32(uint32(fF)>>(uint(af)%32))&1 != 0 {
		aH = J + 1
		ah = 0
		goto h
	}
a3:
	cU = base.B2i32(af != 45)
	goto aR
aS:
	if cU != 0 {
		bT = J
		bU = aE
		bV = af
		goto aX
	}
	aY = J + 1
	if uint32(K) <= uint32(aY) {
		a1 = aE
		goto l
	}
	bR = 0
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if aF < bR {
		goto m
	}
	if aF == 95 {
		goto m
	}
	if uint32((aF-48)&255) < 10 {
		goto m
	}
	if 25 < uint32((aF&-33-65)&255) {
		aH = aY
		ah = bR
		goto h
	}
m:
	aG = aY
	bS = bR
	aZ = aF
	goto aT
aU:
	m.StepsLeft = b - 1
	fI = Fn3602(m, aG, K, aX)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto a2
	}
	cW = fI
	goto aV
aW:
	aH = cW + aG
	ah = int32(uint32(aZ&128) >> 7)
	goto h
aY:
	if uint32(bV-58) < 4294967286 {
		a1 = bU
		goto l
	}
	ag = bT + 1
	cX = 0
	cY = bV
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(cY) < 0 {
		goto a5
	}
	a0 = cX
a6:
	if uint32(K) <= uint32(ag) {
		aH = ag
		ah = a0
		goto h
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if 4294967285 < uint32(cZ-58) {
		ag = ag + 1
		cX = a0
		cY = cZ
		goto a4
	}
	c0 = ag
	c1 = a0
	goto aZ
a5:
	a0 = 1
	goto a6
a0:
	if aH == K {
		goto a7
	}
	c2 = 0
a8:
	c3 = c2
	goto a1
a7:
	c2 = ah + 1
	goto a8
D:
	c5 = base.B2i32(a2 == 0)
	if a2 == 0 {
		r = d
		v = i
		w = g
		E = j
		av = aV
		aR = c5
		f = e
		s = aC
		aw = k
		goto e
	}
	l = d + i
	n = c5
	o = e
	p = aC
	goto a
F:
	bW = 1
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bW))))
	bX = f0 - 60
	switch bX {
	case 0:
		cu = d
		cv = bX
		cw = g
		cx = j
		cy = bW
		cz = aJ
		cA = e
		cB = aK
		cC = k
		goto o
	case 1:
	default:
		Y = d
		ar = bX
		as = g
		at = j
		Z = bW
		aa = aJ
		ab = e
		ac = aK
		au = k
		goto c
	}
	c7 = 2
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+c7))))
	if f1 == 62 {
		goto a9
	}
	c8 = c7
ba:
	l = c8 + d
	n = aJ
	o = e
	p = aK
	goto a
a9:
	c8 = 3
	goto ba
H:
	da = 2
	db = 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+db))))
	if uint32((f3-61)&255) < uint32(da) {
		goto bb
	}
	dc = db
bc:
	l = dc + d
	n = bY
	o = e
	p = bZ
	goto a
bb:
	dc = da
	goto bc
J:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	f5 = base.B2i32(a5 == 126)
	if a5 == 126 {
		cu = ai
		cv = f5
		cw = a5
		cx = b0
		cy = b1
		cz = b2
		cA = a3
		cB = a4
		cC = b3
		goto o
	}
	dj = -1
	if a5 != 61 {
		aU = dj
		goto f
	}
	dk = 2
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+dk))))
	if f6 == 61 {
		goto bd
	}
	dl = dk
be:
	l = dl + ai
	n = dj
	o = a3
	p = a4
	goto a
bd:
	dl = 3
	goto be
L:
	dv = 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+dv))))
	if f8 == 42 {
		goto bf
	}
	dw = dv
bg:
	l = dw + a6
	n = b4
	o = b5
	p = b6
	goto a
bf:
	dw = 2
	goto bg
N:
	dG = 1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(a7+dG))))
	if ga == 64 {
		goto bh
	}
	dH = dG
bi:
	l = dH + a7
	n = b7
	o = b8
	p = b9
	goto a
bh:
	dH = 2
	goto bi
P:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	if gc != 93 {
		goto bj
	}
	dO = 2
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aj+dO))))
	if gd == 61 {
		goto bk
	}
	dP = dO
bl:
	l = dP + aj
	n = a8
	o = a9
	p = 14
	goto a
bj:
	r = aj
	v = ca
	w = cb
	E = cc
	av = 0
	aR = a8
	f = a9
	s = 14
	aw = cd
	goto e
bk:
	dP = 3
	goto bl
R:
	dW = 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if bb == 61 {
		Y = L
		ar = ak
		as = al
		at = G
		Z = dW
		aa = bb
		ab = am
		ac = ba
		au = an
		goto c
	}
	gf = base.B2i32(bb == 126)
	if bb == 126 {
		Y = L
		ar = ak
		as = al
		at = G
		Z = dW
		aa = gf
		ab = am
		ac = ba
		au = an
		goto c
	}
	dX = 14
	dY = 1
	dZ = base.B2i32(G&16384 == 0)
	if G&16384 == 0 {
		Y = L
		ar = ak
		as = al
		at = G
		Z = dY
		aa = dZ
		ab = am
		ac = dX
		au = an
		goto c
	}
	r = L
	v = ak
	w = al
	E = G
	av = dY
	aR = dZ
	f = am
	s = dX
	aw = an
	goto e
T:
	bg = d0
	goto U
V:
	cf = 0
	gi = m.G1
	if gi == 2 {
		goto bm
	}
	x = aL
	cg = cf
	d5 = cf
	h = aN
	ch = aM
	d6 = cf
	d7 = d2
	bh = d3
	bi = d4
bn:
	gx = m.G1
	if gx == 2 {
		goto bo
	}
	H = d1
bp:
	gE = m.G1
	if gE == 0 {
		goto bq
	}
	ci = d5
	bj = d6
	N = d7
br:
	gG = m.G1
	if gG == 0 {
		goto bs
	}
	O = ci
	z = ch
bt:
	gH = m.G1
	ea = 0
	if base.B2i32(gH == ea)|base.B2i32(H == ea) != 0 {
		goto bu
	}
	y = bj
bv:
	gK = m.G1
	if gK != 0 {
		goto bw
	}
	cj = base.B2i32(y <= 0)
bx:
	gL = m.G1
	if gL == 0 {
		goto by
	}
	bk = cj
bz:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(H == 1) != 0 {
		goto bA
	}
	C = bk
bB:
	gQ = m.G1
	if gQ == 0 {
		goto bC
	}
	bl = bh
	P = bi
bD:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(H == 2) != 0 {
		goto bE
	}
	ao = bl
bF:
	gV = m.G1
	if gV == 0 {
		goto bG
	}
	bm = O
bH:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(H == 3) != 0 {
		goto bI
	}
	bn = bm
bJ:
	g0 = m.G1
	if g0 == 0 {
		goto bK
	}
	aO = bn
bL:
	g2 = m.G1
	if g2 == 0 {
		goto bM
	}
	bo = x
bN:
	g4 = m.G1
	if g4 == 0 {
		goto bO
	}
	bp = bo
bP:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(H == 4) != 0 {
		goto bQ
	}
	ck = bp
bR:
	g9 = m.G1
	if g9 == 0 {
		goto bS
	}
bT:
	bq = ck
bU:
	ha = m.G1
	if ha == 0 {
		goto bV
	}
	aP = aO
	br = z
bW:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(H == 5) != 0 {
		goto bX
	}
	cl = bq
bY:
	hf = m.G1
	if hf == 0 {
		goto bZ
	}
	bs = cl
	ed = aP
	cm = br
b0:
	hg = m.G1
	if hg == 0 {
		goto b1
	}
	cn = C
	ap = ed
	co = P
b2:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(H == 6) != 0 {
		goto b3
	}
	cp = h
b4:
	hl = m.G1
	if hl == 0 {
		goto b5
	}
	aq = ap
d:
	ho = m.G1
	if ho != 0 {
		goto b6
	}
	ei = 0
b7:
	aQ = ei
i:
	hp = m.G1
	if hp == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ek = 1
	hz = m.G1
	if hz == ek {
		bG = aL
		bH = aM
		bI = aN
		bJ = bc
		bK = bg
		bL = bd
		bM = be
		bN = ce
		bO = ek
		goto g
	}
	ct = ej
	goto W
bm:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 36
	gm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(B)))
	gp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gt = *(*int32)(unsafe.Add(a, uint32(B)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(B)+32))
	gv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	x = gn
	cg = gq
	d5 = gp
	h = gw
	ch = gv
	d6 = gr
	d7 = gs
	bh = gt
	bi = gu
	goto bn
b:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = X
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = W
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 36
	ej = 0
	goto q
bo:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	H = gD
	goto bp
bq:
	gF = m.G0
	d8 = gF - 32
	m.G0 = d8
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	ci = d9
	bj = base.B2i32(d9 < 0)
	N = d8
	goto br
bs:
	if bj != 0 {
		O = 1
		z = x + ch
		goto bt
	}
	aQ = base.B2i32(uint32((ci-65)&255) < 26)
	goto i
bu:
	m.StepsLeft = b - 1
	gI = Fn3603(m, x, z, h)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		Q = x
		R = cg
		S = O
		T = z
		U = bj
		V = bh
		W = bi
		X = 0
		goto b
	}
	y = gI
	goto bv
bw:
	cj = cg
	goto bx
by:
	if cj != 0 {
		aq = O
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bk = gM
	goto bz
bA:
	m.StepsLeft = b - 1
	gO = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, x, z, h)
	a = m.M
	b = m.StepsLeft
	eb = 1
	gP = m.G1
	if gP == eb {
		Q = x
		R = bk
		S = O
		T = z
		U = y
		V = bh
		W = bi
		X = eb
		goto b
	}
	C = gO
	goto bB
bC:
	ec = h + 48
	gR = *(*int32)(unsafe.Add(a, uint32(ec)))
	bl = gR
	P = ec
	goto bD
bE:
	m.StepsLeft = b - 1
	gT = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, C, 10, h)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		Q = x
		R = C
		S = O
		T = z
		U = y
		V = bl
		W = P
		X = 2
		goto b
	}
	ao = gT
	goto bF
bG:
	if ao != 0 {
		aQ = O
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(P)))
	bm = gW
	goto bH
bI:
	m.StepsLeft = b - 1
	gY = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, C, 6, h)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		Q = x
		R = C
		S = bm
		T = z
		U = y
		V = ao
		W = P
		X = 3
		goto b
	}
	bn = gY
	goto bJ
bK:
	if bn != 0 {
		aq = bn
		goto d
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	aO = base.B2i32(g1&1 == 0)
	goto bL
bM:
	if aO != 0 {
		bs = x
		ed = aO
		cm = z
		goto b0
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[63]))
	bo = g3
	goto bN
bO:
	if bo != 0 {
		bq = bo
		goto bU
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h+44)))
	bp = g5
	goto bP
bQ:
	m.StepsLeft = b - 1
	g7 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, h, 18083216, 18083231)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		Q = bp
		R = C
		S = aO
		T = z
		U = y
		V = ao
		W = P
		X = 4
		goto b
	}
	ck = g7
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[63])) = ck
	goto bT
bV:
	hb = *(*int32)(unsafe.Add(a, uint32(h+48)))
	aP = 1
	br = hb
	goto bW
bX:
	m.StepsLeft = b - 1
	hd = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, C, bq, h)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		Q = bq
		R = C
		S = aP
		T = br
		U = y
		V = ao
		W = P
		X = 5
		goto b
	}
	cl = hd
	goto bY
bZ:
	if cl != 0 {
		aQ = aP
		goto i
	}
	aq = aP
	goto d
b1:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bs
	hh = *(*int32)(unsafe.Add(a, uint32(h+32)))
	cn = N + 19
	ap = N + 12
	co = hh
	goto b2
b3:
	m.StepsLeft = b - 1
	hj = m.T0[co].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 524288, ap, cm, cn, h)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		Q = bs
		R = cn
		S = ap
		T = cm
		U = y
		V = ao
		W = co
		X = 6
		goto b
	}
	cp = hj
	goto b4
b5:
	if cp <= 0 {
		aq = ap
		goto d
	}
	if cp == y {
		goto b9
	}
ca:
	aQ = 1
	goto i
b9:
	if y != 0 {
		goto cb
	}
cc:
	eh = 0
cd:
	if eh == 0 {
		aq = ap
		goto d
	}
	goto ca
cb:
	cq = N + 19
	cr = bs
	ee = y
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ef = hm - hn
	if ef != 0 {
		eh = ef
		goto cd
	}
	cs = 1
	eg = ee - cs
	if eg != 0 {
		cq = cq + cs
		cr = cr + cs
		ee = eg
		goto ce
	}
	goto cc
b6:
	ei = aq
	goto b7
b8:
	m.G0 = N + 32
	ej = aQ
	goto q
X:
	if ct != 0 {
		goto cf
	}
	el = 0
cg:
	r = aL
	v = aM
	w = aN
	E = bc
	av = bg
	aR = bd
	f = be
	s = el
	aw = bf
	goto e
cf:
	el = 10
	goto cg
Y:
	em = cy
	goto Z
aa:
	l = Y + Z
	n = aa
	o = ab
	p = ac
	goto a
ac:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	hE = base.B2i32(cE == 64)
	if cE == 64 {
		goto ch
	}
	ev = 2
ci:
	if cE == 64 {
		goto cj
	}
	ew = 1
ck:
	ex = ew
	ey = ev
	goto ad
ch:
	ev = 12
	goto ci
cj:
	ew = 2
	goto ck
ae:
	ez = r + av
	ax = ez
	bt = base.B2i32(uint32(f) <= uint32(ez))
	goto af
ag:
	if bt == 0 {
		goto cl
	}
	eB = bt
cm:
	bu = base.B2i32(uint32(v) < 2)
	az = eB
	goto ah
cl:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if ay == 95 {
		bB = r
		bC = v
		aT = w
		bD = ax
		A = ay
		goto k
	}
	if ay < 0 {
		bB = r
		bC = v
		aT = w
		bD = ax
		A = ay
		goto k
	}
	eA = base.B2i32(uint32(ay&-33-65) <= 25)
	if uint32(ay&-33-65) <= 25 {
		bB = r
		bC = v
		aT = w
		bD = ax
		A = eA
		goto k
	}
	eB = eA
	goto cm
ai:
	if bu != 0 {
		bw = r
		bx = v
		by = w
		bz = bu
		bA = az
		goto j
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	eD = base.B2i32(eC != 61)
	if eC != 61 {
		bw = r
		bx = v
		by = w
		bz = eD
		bA = az
		goto j
	}
	aS = v - 1
	bv = eD
	goto aj
ak:
	m.StepsLeft = b - 1
	hJ = Fn7929(m, r, aS, w, E)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		bG = r
		bH = aS
		bI = w
		bJ = E
		bK = bv
		bL = az
		bM = f
		bN = s
		bO = 2
		goto g
	}
	aA = hJ
	goto al
am:
	hM = base.B2i32(aA == -1)
	if aA == -1 {
		bw = hM
		bx = aS
		by = aA
		bz = bv
		bA = az
		goto j
	}
	eE = 8
	eF = int32(uint32(E)>>(uint(aA)%32)) & 1
	if eF != 0 {
		aU = eE
		goto f
	}
	eG = eF
	eH = eE
	goto an
ao:
	m.StepsLeft = b
	return -1
aq:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if aB < 0 {
		goto n
	}
	if aB == 95 {
		goto n
	}
	if uint32((aB-48)&255) < 10 {
		goto n
	}
	if 25 < uint32((aB&-33-65)&255) {
		eL = aB
		ae = ad
		goto aw
	}
n:
	cF = aB
	goto ar
as:
	m.StepsLeft = b - 1
	hQ = Fn3602(m, ad, f, aT)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bG = cF
		bH = bC
		bI = aT
		bJ = E
		bK = ad
		bL = A
		bM = f
		bN = s
		bO = 3
		goto g
	}
	cG = hQ
	goto at
au:
	bE = cG + ad
	eJ = base.B2i32(uint32(bE) < uint32(f))
	if uint32(bE) < uint32(f) {
		eI = eJ
		ad = bE
		goto ap
	}
	eK = eJ
	cH = bE
	goto av
ax:
	eM = eL & 255
	switch eM - 61 {
	case 0:
		eN = ae
		eO = s
		goto r
	case 1:
		l = ae
		n = A
		o = f
		p = s
		goto a
	case 2:
		goto cn
	default:
	}
	if eM != 33 {
		l = ae
		n = A
		o = f
		p = s
		goto a
	}
cn:
	if 12 < uint32(s) {
		goto s
	}
	if int32(1)<<(uint(s)%32)&4164 == 0 {
		goto s
	}
	m.StepsLeft = b
	return -1
r:
	eP = -1
	if int32(uint32(E)>>(uint(eO)%32))&1 == 0 {
		aU = eP
		goto f
	}
	eQ = eN + 1
	eR = eP
	eS = 8
	goto ay
s:
	bF = ae + 1
	cI = 14
	if uint32(ae+2) < uint32(f) {
		goto co
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if hV != 61 {
		l = bF
		n = A
		o = f
		p = cI
		goto a
	}
	eN = bF
	eO = cI
	goto r
co:
	l = bF
	n = A
	o = f
	p = cI
	goto a
az:
	eT = -1
	goto aA
aB:
	eU = n
	goto aC
aD:
	m.StepsLeft = b
	return aU
}
func Fn8641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, fz, fA, fB, fC, fD, I, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, A, c, g, df, dg, at, aa, dh, ag, ab, di, ah int32
	var O, fR, fS, fT, fU, fV, fW, fX, j, fY, fZ, dj, dk, f0, dl, f1 int32
	var bV, a5, e, f, f2, bW, bX, f3, f4, bY, f5, au, av, f6, aR, f7 int32
	var a6, dm, f8, ai, a7, a8, f9, dn, ga, gb, h, gc, do, gd, dp, aS int32
	var a9, k, ge, ba, gf, bZ, gg, b0, dq, b1, bb, bc, gh, gi, dr, gj int32
	var bd, gk, ds, dt, b2, be, aT, gl, aw, b3, gm, du, gn, dv, b4, dw int32
	var gp, b5, P, b6, d, gq, gr, dx, gs, gt, gu, dy, dz, dA, aj, ak int32
	var ax, aU, gv, dB, dC, dD, gw, b7, gx, dE, ay, al, gy, gz, gA, gB int32
	var gC, gD, b8, gE, gF, gG, b9, ca, cb, gH, gI, gJ, gK, gL, gM, gN int32
	var dF, gO, bf, gP, dG, gQ, gR, dH, gS, gT, gU, gV, gW, gX, gY, cc int32
	var gZ, g0, g1, dI, g2, ac, g3, g4, bg, g5, bh, g6, aV, g7, g8, g9 int32
	var ha, hb, bi, hc, hd, he, hf, bj, dJ, dK, dL, hg, hh, hi, hj, hk int32
	var hl, hm, dM, hn, ho, cd, dN, dO, dP, dQ, dR, hp, bk, hq, dS, bl int32
	var dT, bm, hr, dU, hs, dV, dW, dX, dY, dZ, ht, ce, cf, hu, d0, hv int32
	var hw, hx, hy, hz, hA, hB, hC, bn, hD, hE, hF, hG, d1, hH, aW, d2 int32
	var hI, bo, hJ, hK, hL, d3, hM, cg, ch, hN, d4, d5, bp, hO, hP, ci int32
	var hQ, d6, hR, hS, d7, d8, cj, Q, az, aA, aB, hT, hU, ck, cl, hV int32
	var hW, am, aC, an, C, D, hX, d9, hY, hZ, h0, h1, h2, h3, cm, h4 int32
	var h5, h6, cn, co, cp, h7, h8, h9, ia, ib, ic, id, ea, ie, bq, ig int32
	var eb, ih, ii, ec, ij, ik, il, im, in, io, ip, cq, iq, ir, is, ed int32
	var it, B, iu, iv, iw, ee, ix, cr, cs, ef, eg, aX, eh, ei, br, iy int32
	var ct, bs, bt, bu, iz, iA, iB, aY, ej, ek, el, iC, em, en, iD, ao int32
	var aZ, iE, iF, iG, bv, iH, iI, iJ, bw, T, cu, ad, iK, iL, iM, U int32
	var iN, iO, iP, eo, cv, cw, iQ, iR, aD, aE, R, F, iS, bx, ep, iT int32
	var a0, by, iU, eq, iV, iW, iX, G, iY, bz, iZ, aF, i0, er, es, bA int32
	var cx, i1, i2, i3, i4, i5, i6, cy, i7, i8, i9, cz, cA, cB, ja, jb int32
	var jc, jd, je, jf, jg, et, jh, bB, ji, eu, jj, jk, ev, jl, jm, jn int32
	var jo, jp, jq, jr, cC, js, jt, ju, ew, jv, i, jw, jx, jy, ex, ae int32
	var jz, jA, jB, aG, ey, bC, ap, jC, ez, jD, aq, eA, cD, af, eB, jE int32
	var W, X, Y, jF, cE, bD, bE, bF, bG, jG, jH, jI, bH, a1, bI, a2 int32
	var a3, jJ, eC, eD, eE, bJ, bK, cF, cG, jK, jL, eF, jM, eG, eH, V int32
	var S, E, J, K, jN, bL, jO, aH, jP, jQ, eI, jR, eJ, bM, Z, jS int32
	var eK, eL, eM, cH, jT, eN, jU, jV, jW, jX, jY, eO, jZ, j0, bN, eP int32
	var j1, j2, j3, j4, j5, j6, j7, cI, j8, j9, a4, ka, eQ, kb, eR, kc int32
	var kd, cJ, ke, cK, kf, kg, eS, kh, eT, ki, eU, eV, kj, kk, kl, km int32
	var kn, ko, eW, kp, kq, kr, eX, ks, eY, bO, H, kt, ku, eZ, e0, e1 int32
	var cL, kv, kw, kx, bP, ky, e2, e3, ar, as, kz, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, kA, kB, kC, kD, kE, kF, kG, kH, e4, kI, kJ, kK int32
	var kL, kM, kN, kO, e5, kP, kQ, cM, kR, e6, e7, kS, kT, kU, kV, kW int32
	var kX, kY, e8, kZ, k0, k1, k2, k3, k4, k5, e9, bQ, cN, cO, cP, cQ int32
	var cR, cS, cT, k6, k7, bR, k8, cU, k9, la, lb, lc, ld, fa, le, lf int32
	var fb, fc, lg, lh, li, lj, lk, ll, lm, fd, ln, lo, bS, lp, lq, cV int32
	var cW, lr, fe, ls, lt, lu, lv, lw, lx, ly, lz, ff, lA, lB, lC, lD int32
	var lE, fg, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, lF int32
	var lG, bT, lH, lI, lJ, fh, fi, da, db, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, lK, dc, lL, lM, lN, lO, lP, ft, lQ, lR, fu, fv, lS int32
	var lT, lU, lV, lW, lX, lY, fw, lZ, l3, bU, l4, l5, dd, de, l6, fx int32
	var l7, l8, l9, ma, mb, mc, md, me, fy, mf, mg, mh, mi, mj, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, mk, ml, mm, mn int32
	var mo, mp, L, mq, mr, ms int32
	N = 0
	fz = m.G1
	if fz == 2 {
		goto x
	}
	A = l0
	c = l1
	g = l2
	df = N
	dg = N
	at = N
	aa = N
	dh = N
	ag = N
	ab = N
	di = N
	ah = N
	O = N
y:
	fR = m.G1
	if fR == 2 {
		goto z
	}
	j = N
A:
	fY = m.G1
	if fY == 0 {
		goto B
	}
	bV = df
	a5 = dg
	e = dh
	f = di
C:
	f2 = m.G1
	if f2 == 0 {
		goto D
	}
	ai = bV
	a7 = a5
	a8 = at
E:
	f9 = m.G1
	dn = 0
	if base.B2i32(f9 == dn)|base.B2i32(j == dn) != 0 {
		goto F
	}
	h = ag
G:
	gc = m.G1
	if gc == 0 {
		goto H
	}
	aS = a7
	a9 = a8
	k = ah
I:
	ge = m.G1
	if ge == 0 {
		goto J
	}
	b1 = a9
	bb = aa
	bc = ab
K:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	bd = b1
M:
	gk = m.G1
	if gk == 0 {
		goto N
	}
	dt = bd
O:
	b2 = dt
	be = bb
	aT = bc
k:
	gl = m.G1
	if gl == 0 {
		goto P
	}
	b5 = ai
	P = aS
	b6 = b2
	d = be
Q:
	gq = m.G1
	if gq == 0 {
		goto R
	}
	aj = b5
	ak = P
	ax = b6
	aU = aT
S:
	gv = m.G1
	if gv == 0 {
		goto T
	}
	ay = aU
	al = O
U:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(j == 2) != 0 {
		goto V
	}
	ac = aj
W:
	g3 = m.G1
	if g3 == 0 {
		goto X
	}
	bg = ax
Y:
	g5 = m.G1
	if g5 == 0 {
		goto Z
	}
	bh = bg
aa:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(j == 3) != 0 {
		goto ab
	}
ac:
	d1 = bh
ad:
	hH = m.G1
	if hH != 0 {
		goto ae
	}
	aW = al + 628
af:
	d2 = ak
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = m.G1
	if hI != 0 {
		goto ah
	}
	bo = e + 12
ai:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(j == 4) != 0 {
		goto aj
	}
	d3 = bo
ak:
	hM = m.G1
	if hM == 0 {
		goto al
	}
	ch = d3
am:
	hN = m.G1
	if hN == 0 {
		goto an
	}
	d7 = ac
	d8 = ch
ao:
	cj = d7
	Q = d8
	az = aW
	aA = ay
	aB = al
l:
	hT = m.G1
	if hT == 0 {
		goto ap
	}
	cl = cj
aq:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(j == 5) != 0 {
		goto ar
	}
as:
	am = cl
	aC = Q
	an = az
	C = aA
	D = aB
g:
	hX = m.G1
	if h != 0 {
		goto at
	}
	d9 = 1
au:
	if d9 != 0 {
		goto av
	}
	aY = A
	ej = am
	ek = aC
	el = an
aw:
	iC = m.G1
	if iC == 0 {
		goto ax
	}
	ao = ej
	aZ = el
ay:
	iE = m.G1
	if iE == 0 {
		goto az
	}
	bw = aY
	T = ao
	cu = ek
	ad = aZ
aA:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(j == 9) != 0 {
		goto aB
	}
	U = cu
aC:
	iN = m.G1
	if iN == 0 {
		goto aD
	}
	cw = bw
aE:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(j == 10) != 0 {
		goto aF
	}
aG:
	aD = cw
	aE = T
	R = U
	F = ad
e:
	iS = m.G1
	if iS == 0 {
		goto aH
	}
	a0 = aD
	by = aE
aI:
	iU = m.G1
	if a0 != 0 {
		goto aJ
	}
	eq = 1
aK:
	if eq != 0 {
		goto aL
	}
	eE = a0
	bJ = by
	bK = R
	cF = F
	cG = d
aM:
	jK = m.G1
	if jK == 0 {
		goto aN
	}
	eH = eE
aO:
	V = eH
	S = bJ
	E = bK
	J = cF
	K = cG
b:
	jN = m.G1
	if jN != 0 {
		goto aP
	}
	bL = base.B2i32(k != 28)
aQ:
	jO = m.G1
	if jO == 0 {
		goto aR
	}
	bM = bL
	Z = S
aS:
	jS = m.G1
	if jS == 0 {
		goto aT
	}
	cH = bM
aU:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(j == 15) != 0 {
		goto aV
	}
	eY = Z
aW:
	bO = cH
	H = eY
h:
	kt = m.G1
	if kt == 0 {
		goto aX
	}
	cL = bO
aY:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(j == 16) != 0 {
		goto aZ
	}
	bP = cL
a0:
	ky = m.G1
	if ky == 0 {
		goto a1
	}
	e3 = bP
a2:
	ar = e3
	as = H
c:
	kz = m.G1
	if kz == 0 {
		goto a3
	}
	aI = ar
	aJ = as
	aK = E
	aL = J
	aM = K
	aN = h
	aO = C
	aP = k
	aQ = D
f:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(j == 17) != 0 {
		goto a4
	}
a5:
	k5 = m.G1
	if k5 == 0 {
		goto a6
	}
	e9 = aI
	bQ = aJ
	cN = aK
	cO = aL
	cP = aM
	cQ = aN
	cR = aO
	cS = aP
	cT = aQ
a7:
	k6 = m.G1
	if k6 == 0 {
		goto a8
	}
	bR = e9
a9:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(j == 18) != 0 {
		goto ba
	}
bb:
	lE = m.G1
	if lE == 0 {
		goto bc
	}
	fg = bR
	cX = c
	cY = g
	cZ = bQ
	c0 = cN
	c1 = cO
	c2 = j
	c3 = cP
	c4 = e
	c5 = cQ
	c6 = cR
	c7 = f
	c8 = cS
	c9 = cT
bd:
	lF = m.G1
	if lF == 0 {
		goto be
	}
	bT = fg
bf:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(c2 == 19) != 0 {
		goto bg
	}
bh:
	lJ = m.G1
	if lJ == 0 {
		goto bi
	}
	fh = bT
	fi = cX
	da = cY
	db = cZ
	fj = c0
	fk = c1
	fl = c2
	fm = c3
	fn = c4
	fo = c5
	fp = c6
	fq = c7
	fr = c8
	fs = c9
bj:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(fl == 20) != 0 {
		goto bk
	}
bl:
	mj = m.G1
	if mj == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 52
	fD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(I)))
	fF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(I)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(I)+36))
	fN = *(*int32)(unsafe.Add(a, uint32(I)+40))
	fO = *(*int32)(unsafe.Add(a, uint32(I)+44))
	fP = *(*int32)(unsafe.Add(a, uint32(I)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	A = fE
	c = fQ
	g = fF
	df = fG
	dg = fH
	at = fI
	aa = fJ
	dh = fK
	ag = fL
	ab = fM
	di = fN
	ah = fO
	O = fP
	goto y
a:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = z
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = y
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 52
	m.StepsLeft = b
	return 0
z:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	j = fX
	goto A
B:
	fZ = m.G0
	dj = 16
	dk = fZ - dj
	m.G0 = dk
	f0 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	dl = *(*int32)(unsafe.Add(a, uint32(A+dj)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	bV = f1 & 2
	a5 = dl
	e = dk
	f = f0
	goto C
D:
	if bV == 0 {
		goto bn
	}
	au = a5
bo:
	av = *(*int32)(unsafe.Add(a, uint32(au-8)))
	if av == 0 {
		aI = A
		aJ = av
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(av)))
	switch int32(uint32(f6)>>12)&31 - 2 {
	case 0:
		goto bp
	default:
		aI = A
		aJ = av
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	case 4:
		a6 = av
	}
m:
	dm = a6 + 4
	f8 = *(*int32)(unsafe.Add(a, uint32(dm)))
	ai = a6
	a7 = dm
	a8 = f8
	goto E
bn:
	bW = a5
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW-8)))
	if bX != 0 {
		goto br
	}
bs:
	f4 = *(*int32)(unsafe.Add(a, uint32(bW-4)))
	bY = f4 & -4
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if f5&2 == 0 {
		bW = bY
		goto bq
	}
	au = bY
	goto bo
br:
	f3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if f3&126976 == 24576 {
		a6 = bX
		goto m
	}
	goto bs
bp:
	aR = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if aR == 0 {
		aI = A
		aJ = aR
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if f7&126976 != 24576 {
		aI = A
		aJ = aR
		aK = au
		aL = at
		aM = aa
		aN = ag
		aO = ab
		aP = ah
		aQ = O
		goto f
	}
	a6 = aR
	goto m
F:
	m.StepsLeft = b - 1
	ga = Fn8632(m, a8)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		l = A
		n = c
		o = g
		p = ai
		q = a7
		r = a8
		s = aa
		t = e
		u = ag
		v = ab
		w = f
		x = ah
		y = O
		z = 0
		goto a
	}
	h = ga
	goto G
H:
	do = *(*int32)(unsafe.Add(a, uint32(a7)))
	gd = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = gd & 31
	aS = do
	a9 = base.B2i32(dp != 2)
	k = dp
	goto I
J:
	if a9 != 0 {
		b2 = a9
		be = aa
		aT = ab
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bZ = gf & 15
	if bZ != 0 {
		goto bt
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	b0 = gg
bu:
	dq = base.B2i32(b0 == f)
	if b0 == f {
		b2 = dq
		be = ba
		aT = bZ
		goto k
	}
	b1 = dq
	bb = ba
	bc = bZ
	goto K
bt:
	b0 = 0
	goto bu
L:
	m.StepsLeft = b - 1
	gi = Fn6069(m, g, aS)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gj = m.G1
	if gj == dr {
		l = A
		n = c
		o = g
		p = ai
		q = aS
		r = b1
		s = bb
		t = e
		u = h
		v = bc
		w = f
		x = k
		y = O
		z = dr
		goto a
	}
	bd = gi
	goto M
N:
	ds = base.B2i32(bd == 0)
	if bd == 0 {
		e9 = A
		bQ = ai
		cN = aS
		cO = ds
		cP = bb
		cQ = h
		cR = bc
		cS = k
		cT = O
		goto a7
	}
	dt = ds
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	du = base.B2i32(gm&15 != 4)
	if du == 0 {
		goto bv
	}
	dw = du
bw:
	gp = *(*int32)(unsafe.Add(a, uint32(b3+32)))
	b5 = base.B2i32(aw == 0)
	P = aw
	b6 = dw
	d = gp
	goto Q
bv:
	if aw&1 != 0 {
		goto bx
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	dv = gn
by:
	b4 = dv & 512
	if b4 != 0 {
		fg = A
		cX = c
		cY = g
		cZ = b3
		c0 = aw
		c1 = b4
		c2 = j
		c3 = be
		c4 = e
		c5 = h
		c6 = aT
		c7 = f
		c8 = k
		c9 = O
		goto bd
	}
	dw = b4
	goto bw
bx:
	dv = int32(uint32(aw) >> 4)
	goto by
R:
	if b5 == 0 {
		goto bz
	}
bA:
	dx = P + 8
	*(*int32)(unsafe.Add(a, uint32(dx))) = d
	am = dx
	aC = P
	an = b6
	C = aT
	D = O
	goto g
n:
	aj = dy
	ak = dA
	ax = dz
	aU = base.B2i32(32767 < uint32(d))
	goto S
bB:
	gs = *(*int32)(unsafe.Add(a, uint32(P+4)))
	gt = *(*int32)(unsafe.Add(a, uint32(P+16)))
	gu = *(*int32)(unsafe.Add(a, uint32(P+12)))
	dy = gs
	dz = gt
	dA = gu
	goto n
bC:
	dy = 0
	dz = int32(uint32(P)>>1) & 7
	dA = int32(uint32(P)>>4) & 8191
	goto n
bz:
	if P&1 != 0 {
		goto bC
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if gr&4 == 0 {
		goto bB
	}
	goto bA
T:
	if aU != 0 {
		goto i
	}
	if 8191 < uint32(ak) {
		goto i
	}
	if 7 < uint32(ax) {
		goto i
	}
	if aj == 0 {
		dB = 1
		dC = ax << (uint(dB) % 32)
		dD = dC | (ak<<4 | d<<17)
		cj = dD
		Q = dD | dB
		az = dC
		aA = aU
		aB = O
		goto l
	}
i:
	gw = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if aj != 0 {
		goto bD
	}
	dE = aU
bE:
	ay = dE
	al = gw
	goto U
bD:
	b7 = aj + 4
	gx = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = gx + 1
	dE = b7
	goto bE
V:
	gz = m.G1
	if gz == 2 {
		goto bF
	}
	b9 = 10
	ca = aj
	cb = 20
bG:
	gH = m.G1
	if gH == 2 {
		goto bH
	}
	dF = 0
bI:
	gO = m.G1
	if gO == 0 {
		goto bJ
	}
	bf = b9
bK:
	gP = m.G1
	dG = 0
	if base.B2i32(gP == dG)|base.B2i32(dF == dG) != 0 {
		goto bL
	}
	dH = bf
bM:
	gS = m.G1
	if gS == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g2 = m.G1
	if g2 == 1 {
		l = A
		n = c
		o = g
		p = aj
		q = ak
		r = ax
		s = d
		t = e
		u = h
		v = ay
		w = f
		x = k
		y = al
		z = 2
		goto a
	}
	ac = dI
	goto W
bF:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(b8)))
	gF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = gE
	ca = gF
	cb = gG
	goto bG
bO:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = bf
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = cb
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 12
	dI = 0
	goto o
bH:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	dF = gN
	goto bI
bJ:
	bf = b9<<12 | 256 | 26
	goto bK
bL:
	m.StepsLeft = b - 1
	gQ = Fn4457(m, ca, bf, cb)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bO
	}
	dH = gQ
	goto bM
bN:
	dI = dH
	goto o
X:
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = d
	g4 = *(*int32)(unsafe.Add(a, _consts[52]))
	bg = g4
	goto Y
Z:
	if bg != 0 {
		d1 = bg
		goto ad
	}
	bh = e + 8
	goto aa
ab:
	aV = 0
	g7 = m.G1
	if g7 == 2 {
		goto bP
	}
	bj = bh
	dJ = aV
	dK = aV
	dL = aV
bQ:
	hg = m.G1
	if hg == 2 {
		goto bR
	}
	dM = aV
bS:
	hn = m.G1
	if hn == 0 {
		goto bT
	}
	dS = aV
	bl = dJ
	dT = dK
	bm = dL
bU:
	hr = m.G1
	if hr == 0 {
		goto bV
	}
	cf = dT
bW:
	hu = m.G1
	d0 = 0
	if base.B2i32(hu == d0)|base.B2i32(dM == d0) != 0 {
		goto bX
	}
p:
	hw = m.G1
	if hw == 0 {
		goto bY
	}
q:
	hG = m.G1
	if hG == 1 {
		l = A
		n = c
		o = g
		p = ac
		q = ak
		r = bh
		s = d
		t = e
		u = h
		v = ay
		w = f
		x = k
		y = al
		z = 3
		goto a
	}
	goto ac
bP:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 16
	hb = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bi)))
	hd = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	he = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = hc
	dJ = hf
	dK = hd
	dL = he
	goto bQ
bZ:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bj
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bl
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	goto q
bR:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dM = hm
	goto bS
bT:
	ho = m.G0
	cd = ho - 16
	m.G0 = cd
	dN = *(*int32)(unsafe.Add(a, _consts[64]))
	dO = *(*int32)(unsafe.Add(a, _consts[52]))
	if dO != 0 {
		bk = dO
		goto r
	}
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = dP
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(dP+28)))
	if dR == dQ {
		bk = dQ
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	bk = hp
r:
	hq = *(*int32)(unsafe.Add(a, uint32(dN+44)))
	dS = base.B2i32(bk != hq)
	bl = cd
	dT = bk
	bm = dN
	goto bU
bV:
	if dS == 0 {
		goto b0
	}
	dW = *(*int32)(unsafe.Add(a, _consts[52]))
	if dW != 0 {
		ce = dW
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dX
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	if dZ == dY {
		ce = dY
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dZ+12)))
	ce = ht
s:
	cf = ce
	goto bW
b0:
	dU = bm + 48
	hs = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = hs + 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	*(*int32)(unsafe.Add(a, uint32(bj))) = dV
	goto p
bX:
	m.StepsLeft = b - 1
	Fn9080(m, cf, bm, bj)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto bZ
	}
	goto p
bY:
	m.G0 = bl + 16
	goto q
ae:
	aW = d1
	goto af
ah:
	bo = d2
	goto ai
aj:
	m.StepsLeft = b - 1
	hK = Fn7471(m, aW, ac, 4698, bo)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		l = A
		n = c
		o = g
		p = ac
		q = bo
		r = aW
		s = d
		t = e
		u = h
		v = ay
		w = f
		x = k
		y = al
		z = 4
		goto a
	}
	d3 = hK
	goto ak
al:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cg == 0 {
		d2 = cg
		goto ag
	}
	ch = cg
	goto am
an:
	d4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if d4 != 0 {
		cj = d4
		Q = ch
		az = aW
		aA = ay
		aB = al
		goto l
	}
	d5 = e + 8
	bp = *(*int32)(unsafe.Add(a, _consts[64]))
	hO = *(*int32)(unsafe.Add(a, uint32(bp+184)))
	hP = *(*int32)(unsafe.Add(a, uint32(bp+44)))
	if hO == hP {
	}
	ci = bp + 48
	hQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	d6 = hQ - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = d6
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	hR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if hR == 0 {
		goto b1
	}
b2:
	hS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d7 = d5
	d8 = hS
	goto ao
b1:
	*(*int32)(unsafe.Add(a, uint32(bp+44))) = 0
	goto b2
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	hU = base.B2i32(Q == 0)
	if Q == 0 {
		am = hU
		aC = Q
		an = az
		C = aA
		D = aB
		goto g
	}
	ck = Q & 3
	if ck != 0 {
		am = ck
		aC = Q
		an = az
		C = aA
		D = aB
		goto g
	}
	cl = ck
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4461(m, f, Q)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		l = A
		n = c
		o = g
		p = cl
		q = Q
		r = az
		s = d
		t = e
		u = h
		v = aA
		w = f
		x = k
		y = aB
		z = 5
		goto a
	}
	goto as
at:
	d9 = hX
	goto au
av:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(j == 6) != 0 {
		goto b3
	}
	B = aC
b4:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(j == 7) != 0 {
		goto b5
	}
b6:
	iw = m.G1
	if iw == 0 {
		goto b7
	}
	bs = A
	bt = am
	bu = an
b8:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(j == 8) != 0 {
		goto b9
	}
ca:
	iB = m.G1
	if iB == 0 {
		V = bs
		S = bt
		E = B
		J = bu
		K = d
		goto b
	}
	aY = bs
	ej = bt
	ek = B
	el = bu
	goto aw
b3:
	hZ = m.G1
	if hZ == 2 {
		goto cb
	}
	cn = 11
	co = 10
	cp = 24
cc:
	h7 = m.G1
	if h7 == 2 {
		goto cd
	}
	ea = 0
ce:
	ie = m.G1
	if ie == 0 {
		goto cf
	}
	bq = cn
cg:
	ig = m.G1
	eb = 0
	if base.B2i32(ig == eb)|base.B2i32(ea == eb) != 0 {
		goto ch
	}
	ec = bq
ci:
	ij = m.G1
	if ij == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	it = m.G1
	if it == 1 {
		l = A
		n = c
		o = g
		p = am
		q = aC
		r = an
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 6
		goto a
	}
	B = ed
	goto b4
cb:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 12
	h3 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	cn = h4
	co = h5
	cp = h6
	goto cc
ck:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = cp
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	ed = 0
	goto t
cd:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ea = id
	goto ce
cf:
	bq = cn<<12 | 256 | 26
	goto cg
ch:
	m.StepsLeft = b - 1
	ih = Fn4457(m, co, bq, cp)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto ck
	}
	ec = ih
	goto ci
cj:
	ed = ec
	goto t
b5:
	m.StepsLeft = b - 1
	Fn4471(m, B)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		l = A
		n = c
		o = g
		p = am
		q = B
		r = an
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 7
		goto a
	}
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = 4694
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ee
	ix = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ix | 17825792
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr&1 == ee {
		goto cl
	}
	ef = int32(uint32(cr) >> 4)
	eg = ef
	aX = ef & 12
cm:
	eh = 16
	ei = 4
	br = aX | int32(uint32(eg)>>(uint(ei)%32))&eh
	*(*int32)(unsafe.Add(a, uint32(B+eh))) = br
	*(*int32)(unsafe.Add(a, uint32(c+ei))) = B
	iy = base.B2i32(B == 0)
	if B == 0 {
		V = iy
		S = br
		E = B
		J = aX
		K = d
		goto b
	}
	ct = B & 3
	if ct != 0 {
		V = ct
		S = br
		E = B
		J = aX
		K = d
		goto b
	}
	bs = ct
	bt = br
	bu = aX
	goto b8
cl:
	cs = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	eg = cs
	aX = (int32(uint32(cs^-1)>>10)&8 | 4) & cs
	goto cm
b9:
	m.StepsLeft = b - 1
	Fn4461(m, f, B)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		l = bs
		n = c
		o = g
		p = bt
		q = B
		r = bu
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 8
		goto a
	}
	goto ca
ax:
	em = 4
	en = *(*int32)(unsafe.Add(a, uint32(c+em)))
	iD = *(*int32)(unsafe.Add(a, uint32(en+em)))
	ao = en
	aZ = base.B2i32(h != iD)
	goto ay
az:
	if aZ != 0 {
		goto cn
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+2)))
	if iG&128 == 0 {
		aD = aY
		aE = ao
		R = ao
		F = aZ
		goto e
	}
cn:
	bv = 18088000
	iH = base.B2i32(ao == bv)
	if ao == bv {
		aD = aY
		aE = iH
		R = bv
		F = aZ
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = c + 4
	T = iI
	cu = bv
	ad = iJ
	goto aA
aB:
	m.StepsLeft = b - 1
	iL = Fn8610(m, ad, h)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		l = bw
		n = c
		o = g
		p = T
		q = cu
		r = ad
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 9
		goto a
	}
	U = iL
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = U
	iO = base.B2i32(T == 0)
	if T == 0 {
		aD = iO
		aE = T
		R = U
		F = ad
		goto e
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	eo = iP & 64
	if eo != 0 {
		aD = eo
		aE = T
		R = U
		F = ad
		goto e
	}
	cv = U & 3
	if cv != 0 {
		aD = cv
		aE = T
		R = U
		F = ad
		goto e
	}
	cw = cv
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4461(m, T, U)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		l = cw
		n = c
		o = g
		p = T
		q = U
		r = ad
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 10
		goto a
	}
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if bx != 0 {
		iT = *(*int32)(unsafe.Add(a, uint32(bx+12)))
		a0 = base.B2i32(d == iT)
		by = bx
		goto aI
	}
	ep = c + 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = 18088024
	V = ep
	S = bx
	E = R
	J = F
	K = d
	goto b
aJ:
	eq = iU
	goto aK
aL:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(j == 11) != 0 {
		goto co
	}
	G = by
cp:
	iY = m.G1
	if iY != 0 {
		goto cq
	}
	bz = base.B2i32(G == 0)
cr:
	iZ = m.G1
	if iZ == 0 {
		goto cs
	}
	bA = bz
	cx = R
ct:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(j == 12) != 0 {
		goto cu
	}
	i = cx
cv:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(j == 13) != 0 {
		goto cw
	}
cx:
	jy = m.G1
	if jy == 0 {
		goto cy
	}
	bD = bA
	bE = G
	bF = F
	bG = d
cz:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(j == 14) != 0 {
		goto cA
	}
cB:
	jI = m.G1
	if jI == 0 {
		V = bD
		S = bE
		E = i
		J = bF
		K = bG
		goto b
	}
	bH = bD
	a1 = bE
	bI = i
	a2 = bF
	a3 = bG
j:
	jJ = m.G1
	if jJ == 0 {
		goto cC
	}
	eE = bH
	bJ = a1
	bK = bI
	cF = a2
	cG = a3
	goto aM
co:
	m.StepsLeft = b - 1
	iW = Fn8612(m, h, d, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		l = a0
		n = c
		o = g
		p = by
		q = R
		r = F
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 11
		goto a
	}
	G = iW
	goto cp
cq:
	bz = a0
	goto cr
cs:
	if bz != 0 {
		bH = bz
		a1 = G
		bI = R
		a2 = F
		a3 = d
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	i0 = base.B2i32(aF == 0)
	if aF == 0 {
		bH = i0
		a1 = G
		bI = aF
		a2 = F
		a3 = d
		goto j
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	es = base.B2i32(er&15 == 7)
	if er&15 == 7 {
		bH = es
		a1 = G
		bI = aF
		a2 = F
		a3 = d
		goto j
	}
	bA = es
	cx = aF
	goto ct
cu:
	i2 = m.G1
	if i2 == 2 {
		goto cD
	}
	cz = 11
	cA = h
	cB = 24
cE:
	ja = m.G1
	if ja == 2 {
		goto cF
	}
	et = 0
cG:
	jh = m.G1
	if jh == 0 {
		goto cH
	}
	bB = cz
cI:
	ji = m.G1
	eu = 0
	if base.B2i32(ji == eu)|base.B2i32(et == eu) != 0 {
		goto cJ
	}
	ev = bB
cK:
	jl = m.G1
	if jl == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jv = m.G1
	if jv == 1 {
		l = bA
		n = c
		o = g
		p = G
		q = cx
		r = F
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 12
		goto a
	}
	i = ew
	goto cv
cD:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	cz = i7
	cA = i8
	cB = i9
	goto cE
cM:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = bB
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = cB
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 12
	ew = 0
	goto u
cF:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	et = jg
	goto cG
cH:
	bB = cz<<12 | 256 | 26
	goto cI
cJ:
	m.StepsLeft = b - 1
	jj = Fn4457(m, cA, bB, cB)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto cM
	}
	ev = jj
	goto cK
cL:
	ew = ev
	goto u
cw:
	m.StepsLeft = b - 1
	Fn4471(m, i)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		l = bA
		n = c
		o = g
		p = G
		q = i
		r = F
		s = d
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 13
		goto a
	}
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 4699
	ex = 8
	*(*int32)(unsafe.Add(a, uint32(i+ex))) = G
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae | 1048576
	jz = *(*int32)(unsafe.Add(a, uint32(G+ex)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	switch jA&15 - 2 {
	case 0:
		goto cN
	case 1:
		goto cO
	default:
		W = G
		X = ae
		Y = d
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i
	jF = base.B2i32(i == 0)
	if i == 0 {
		V = jF
		S = W
		E = i
		J = X
		K = Y
		goto b
	}
	cE = i & 3
	if cE != 0 {
		V = cE
		S = W
		E = i
		J = X
		K = Y
		goto b
	}
	bD = cE
	bE = W
	bF = X
	bG = Y
	goto cz
cO:
	if ae&4194304 != 0 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 255
	jD = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = jD
	eA = ae
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = aq | 262144
	if cD == aq {
		W = aq
		X = eA
		Y = cD
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == aq {
		goto cR
	}
	eB = af
cS:
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	jE = base.B2i32(aq != af)
	if aq != af {
		aq = af
		eA = af
		goto cQ
	}
	W = af
	X = af
	Y = jE
	goto d
cN:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = -1
	if ae&4194304 != 0 {
		W = G
		X = ae
		Y = d
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = jB
	ey = ae
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = aG | 262144
	if bC == aG {
		W = aG
		X = ey
		Y = bC
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	jC = base.B2i32(ap == aG)
	if ap == aG {
		goto cU
	}
	ez = ap
cV:
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if jC == 0 {
		aG = ap
		ey = ap
		goto cT
	}
	W = ap
	X = ap
	Y = bC
	goto d
cU:
	ez = bC
	goto cV
cP:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = -1
	W = G
	X = ae
	Y = d
	goto d
cR:
	eB = cD
	goto cS
cA:
	m.StepsLeft = b - 1
	Fn4461(m, f, i)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		l = bD
		n = c
		o = g
		p = bE
		q = i
		r = bF
		s = bG
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 14
		goto a
	}
	goto cB
cC:
	eC = 18088024
	eD = c + 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC
	V = eD
	S = a1
	E = eC
	J = a2
	K = a3
	goto b
aN:
	jL = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(jL))))
	jM = base.B2i32(eF&15 != 11)
	if eF&15 != 11 {
		V = jM
		S = bJ
		E = bK
		J = cF
		K = cG
		goto b
	}
	eG = bK + 12
	*(*int32)(unsafe.Add(a, uint32(eG))) = 4699
	eH = eG
	goto aO
aP:
	bL = V
	goto aQ
aR:
	if bL != 0 {
		ar = bL
		as = S
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E+8)))
	jP = base.B2i32(aH == 0)
	if aH == 0 {
		ar = jP
		as = aH
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	jR = base.B2i32(eI&15 == 11)
	if eI&15 == 11 {
		ar = jR
		as = aH
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	bM = base.B2i32(eJ == 0)
	Z = eJ
	goto aS
aT:
	if bM != 0 {
		bO = bM
		H = Z
		goto h
	}
	eK = Z & 3
	if eK != 0 {
		bO = eK
		H = Z
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	eM = base.B2i32(eL&8223 != 8195)
	if eL&8223 != 8195 {
		bO = eM
		H = Z
		goto h
	}
	cH = eM
	goto aU
aV:
	eN = 0
	jU = m.G1
	if jU == 2 {
		goto cW
	}
	bN = Z
	eP = eN
cX:
	j1 = m.G1
	if j1 == 2 {
		goto cY
	}
	cI = eN
cZ:
	j8 = m.G1
	if j8 == 0 {
		goto c0
	}
	a4 = eP
c1:
	ka = m.G1
	if a4 != 0 {
		goto c2
	}
	eQ = 1
c3:
	if eQ != 0 {
		goto c4
	}
	cK = a4
c5:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cI == 1) != 0 {
		goto c6
	}
	eT = bN
c7:
	ki = m.G1
	if ki == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ks = m.G1
	if ks == 1 {
		l = cH
		n = c
		o = g
		p = Z
		q = E
		r = J
		s = K
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 15
		goto a
	}
	eY = eX
	goto aW
cW:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 8
	jY = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	j0 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	bN = jZ
	eP = j0
	goto cX
w:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = eV
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bN
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = eU
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 8
	eX = 0
	goto v
cY:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	cI = j7
	goto cZ
c0:
	j9 = *(*int32)(unsafe.Add(a, _consts[65]))
	a4 = j9
	goto c1
c2:
	eQ = ka
	goto c3
c4:
	kb = m.G1
	eR = 0
	if base.B2i32(kb == eR)|base.B2i32(cI == eR) != 0 {
		goto c9
	}
	cJ = a4
da:
	ke = m.G1
	if ke == 0 {
		goto db
	}
dc:
	cK = cJ
	goto c5
c9:
	m.StepsLeft = b - 1
	kc = Fn7933(m, 16912271, 17)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		eU = a4
		eV = 0
		goto w
	}
	cJ = kc
	goto da
db:
	*(*int32)(unsafe.Add(a, _consts[65])) = cJ
	goto dc
c6:
	m.StepsLeft = b - 1
	kg = Fn8481(m, bN, cK)
	a = m.M
	b = m.StepsLeft
	eS = 1
	kh = m.G1
	if kh == eS {
		eU = cK
		eV = eS
		goto w
	}
	eT = kg
	goto c7
c8:
	eX = eT
	goto v
aX:
	ku = base.B2i32(H == 0)
	if H == 0 {
		ar = ku
		as = H
		goto c
	}
	eZ = H & 3
	if eZ != 0 {
		ar = eZ
		as = H
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	e1 = base.B2i32(e0&31 != 2)
	if e0&31 != 2 {
		ar = e1
		as = H
		goto c
	}
	cL = e1
	goto aY
aZ:
	m.StepsLeft = b - 1
	kw = Fn6069(m, g, H)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		l = cL
		n = c
		o = g
		p = H
		q = E
		r = J
		s = K
		t = e
		u = h
		v = C
		w = f
		x = k
		y = D
		z = 16
		goto a
	}
	bP = kw
	goto a0
a1:
	e2 = base.B2i32(bP == 0)
	if bP == 0 {
		fh = e2
		fi = c
		da = g
		db = H
		fj = E
		fk = J
		fl = j
		fm = K
		fn = e
		fo = h
		fp = C
		fq = f
		fr = k
		fs = D
		goto bj
	}
	e3 = e2
	goto a2
a3:
	m.G0 = e + 16
	m.StepsLeft = b
	return E
a4:
	kB = m.G1
	if kB == 2 {
		goto dd
	}
	e4 = 0
de:
	kI = m.G1
	if kI == 2 {
		goto df
	}
	e5 = N
dg:
	kP = m.G1
	if kP == 0 {
		goto dh
	}
	cM = e4
di:
	kR = m.G1
	e6 = 0
	if base.B2i32(kR == e6)|base.B2i32(e5 == e6) != 0 {
		goto dj
	}
dk:
	kT = m.G1
	if kT == 0 {
		goto dl
	}
dm:
	k4 = m.G1
	if k4 == 1 {
		l = aI
		n = c
		o = g
		p = aJ
		q = aK
		r = aL
		s = aM
		t = e
		u = aN
		v = aO
		w = f
		x = aP
		y = aQ
		z = 17
		goto a
	}
	goto a5
dd:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	e4 = kH
	goto de
dn:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = e7
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	e8 = 4
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + e8
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = cM
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + e8
	goto dm
df:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	e5 = kO
	goto dg
dh:
	kQ = *(*int32)(unsafe.Add(a, _consts[66]))
	cM = kQ
	goto di
dj:
	e7 = 0
	m.StepsLeft = b - 1
	Fn3987(m, cM, 16891894, e7)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		goto dn
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	k7 = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = k7
	goto a9
ba:
	cU = 0
	k9 = m.G1
	if k9 == 2 {
		goto do
	}
	fb = cU
	fc = cU
dp:
	lg = m.G1
	if lg == 2 {
		goto dq
	}
	fd = cU
dr:
	ln = m.G1
	if ln == 0 {
		goto ds
	}
	cV = fb
	cW = fc
dt:
	lr = m.G1
	fe = 0
	if base.B2i32(lr == fe)|base.B2i32(fd == fe) != 0 {
		goto du
	}
dv:
	lt = m.G1
	if lt == 0 {
		goto dw
	}
dx:
	lD = m.G1
	if lD == 1 {
		l = bR
		n = c
		o = g
		p = bQ
		q = cN
		r = cO
		s = cP
		t = e
		u = cQ
		v = cR
		w = f
		x = cS
		y = cT
		z = 18
		goto a
	}
	goto bb
do:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 8
	ld = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(fa)))
	lf = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	fb = lf
	fc = le
	goto dp
dy:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cW
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = cV
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 8
	goto dx
dq:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	fd = lm
	goto dr
ds:
	lo = m.G0
	bS = lo - 16
	m.G0 = bS
	lp = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	lq = Fn6051(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bS))) = lq
	cV = lp
	cW = bS
	goto dt
du:
	m.StepsLeft = b - 1
	Fn3987(m, cV, 16975577, cW)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		goto dy
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	lG = *(*int32)(unsafe.Add(a, _consts[67]))
	bT = lG
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3987(m, bT, 16951950, 0)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		l = bT
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c3
		t = c4
		u = c5
		v = c6
		w = c7
		x = c8
		y = c9
		z = 19
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	dc = 0
	lL = m.G1
	if lL == 2 {
		goto dz
	}
	fu = dc
	fv = dc
dA:
	lS = m.G1
	if lS == 2 {
		goto dB
	}
	fw = dc
dC:
	lZ = m.G1
	if lZ == 0 {
		goto dD
	}
	dd = fu
	de = fv
dE:
	l6 = m.G1
	fx = 0
	if base.B2i32(l6 == fx)|base.B2i32(fw == fx) != 0 {
		goto dF
	}
dG:
	l8 = m.G1
	if l8 == 0 {
		goto dH
	}
dI:
	mi = m.G1
	if mi == 1 {
		l = fh
		n = fi
		o = da
		p = db
		q = fj
		r = fk
		s = fm
		t = fn
		u = fo
		v = fp
		w = fq
		x = fr
		y = fs
		z = 20
		goto a
	}
	goto bl
dz:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 8
	lP = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(ft)))
	lR = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = lR
	fv = lQ
	goto dA
dJ:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = 0
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = de
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = dd
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	goto dI
dB:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	fw = lY
	goto dC
dD:
	l3 = m.G0
	bU = l3 - 16
	m.G0 = bU
	l4 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	l5 = Fn6051(m, da)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bU))) = l5
	dd = l4
	de = bU
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn3987(m, dd, 16975577, de)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		goto dJ
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, hA, hB, hC, hD, hE, R, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, bm, cn, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, hR int32
	var hS, hT, hU, hV, hW, hX, eY, hY, hZ, eZ, bn, co, h0, e0, e1, e2 int32
	var d, j, e, e3, e4, S, h, T, i, c, U, f, g, h1, h2, P int32
	var Q, h3, e5, e6, e7, e8, h4, O, ap, bo, ac, cp, h5, e9, h6, bp int32
	var aa, h7, fa, h8, fb, h9, aq, cq, ia, fc, ib, ic, ar, id, fd, cr int32
	var cs, as, fe, at, ie, ig, bq, ih, ii, ff, ij, br, ik, il, ct, cu int32
	var cv, fg, fh, im, fi, cw, in, io, fj, fk, fl, cx, ab, ad, ip, fm int32
	var aS, au, iq, fn, ir, is, it, aT, iu, iv, fo, iw, fp, cy, aU, aV int32
	var aW, av, ix, fq, fr, bs, cz, iy, iz, iA, aX, iB, iC, ae, fs, ft int32
	var cA, cB, cC, iD, fu, iE, fv, iF, bt, cD, iG, fw, fx, aY, fy, fz int32
	var cE, iH, fA, iI, iJ, aZ, bu, aw, iK, fB, iL, fC, fD, iM, iN, iO int32
	var iP, iQ, iR, cF, iS, iT, iU, cG, ax, cH, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, fE, fF, i3, i4, fG, i5, i6, i7, i8, i9, ja, jb, cI, jc int32
	var jd, je, jf, fH, cJ, cK, jg, cL, fI, fJ, fK, fL, cM, bv, bw, cN int32
	var ay, jh, ji, jj, ag, jk, jl, a0, jm, fM, fN, a1, a2, fO, jn, jo int32
	var jp, bx, jq, jr, js, cO, jt, fP, by, fQ, ah, fR, fS, fT, cP, fU int32
	var ju, fV, jv, cQ, bz, jw, cR, cS, fW, fX, fY, az, fZ, aA, f0, ai int32
	var aj, aB, jx, jy, a3, jz, jA, bA, jB, jC, jD, a4, jE, f1, cT, bB int32
	var f2, f3, f4, f5, f6, f7, cU, cV, cW, cX, jF, jG, ak, f8, f9, ga int32
	var cY, cZ, gb, jH, gc, jI, c0, bC, jJ, c1, c2, gd, ge, gf, aC, gg int32
	var aD, gh, al, am, aE, jK, jL, a5, jM, jN, bD, jO, jP, jQ, a6, jR int32
	var gi, c3, bE, gj, gk, gl, gm, gn, gp, c4, c5, c6, c7, jS, jT, c8 int32
	var c9, da, db, dc, dd, de, jU, jV, df, dg, dh, di, dj, dk, dl, jW int32
	var jX, aF, af, a7, gq, dm, dn, a8, do, a9, aG, ba, aH, bb, jY, jZ int32
	var gr, j0, gs, gt, gu, gv, gw, bc, gx, dp, j1, dq, bF, gy, j2, j3 int32
	var bG, bH, dr, bI, j4, j5, j6, aI, j7, gz, gA, j8, bd, bJ, be, gB int32
	var gC, bK, bf, bL, bM, an, bN, bO, bP, j9, ds, ka, gD, gE, gF, bQ int32
	var dt, bR, kb, kc, kd, aJ, ke, gG, gH, kf, bg, bS, bh, gI, gJ, bT int32
	var bi, bU, bV, ao, bW, bX, bY, kg, du, kh, gK, gL, gM, bZ, dv, b0 int32
	var ki, kj, kk, aK, kl, gN, gO, km, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, kn, ko, V, b1, dJ, gP, gQ, gR, gS, b2, b3 int32
	var aL, b4, b5, b6, kp, gT, b7, kq, kr, ks, b8, dK, kt, dL, gU, ku int32
	var gV, dM, dN, bj, gW, gX, dO, aM, b9, dP, dQ, dR, kv, dS, kw, kx int32
	var ky, kz, kA, kB, kC, dT, kD, kE, kF, kG, dU, kH, kI, gY, gZ, kJ int32
	var kK, g0, g1, kL, g2, g3, kM, kN, kO, kP, kQ, kR, kS, g4, kT, kU int32
	var kV, kW, kX, kY, kZ, g5, k0, k1, aN, dV, k2, g6, k3, k4, k5, k6 int32
	var k7, k8, k9, la, g7, lb, lc, ld, le, lf, lg, lh, li, g8, lj, lk int32
	var ll, lm, ln, lo, lp, g9, lq, lr, ls, lt, lu, lv, lw, ha, lx, ly int32
	var aO, dW, lz, hb, lA, lB, lC, lD, lE, lF, lG, lH, hc, lI, lJ, lK int32
	var lL, lM, hd, lN, lO, he, lP, lQ, lR, lS, lT, lU, lV, ca, cb, cc int32
	var cd, ce, cf, bk, bl, cg, ch, ci, cj, ck, lW, hf, lX, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, lY, hg, lZ, l3, l4, l5 int32
	var l6, l7, l8, hh, l9, ma, mb, mc, md, me, mf, hi, mg, mh, aP, ea int32
	var mi, hj, mj, mk, ml, mm, mn, mo, mp, mq, hk, mr, ms, mt, mu, mv int32
	var mw, mx, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, my int32
	var hl, mz, mA, mB, mC, mD, mE, mF, hm, mG, mH, mI, mJ, mK, mL, mM int32
	var hn, mN, mO, aQ, eo, mP, ho, mQ, mR, mS, mT, mU, mV, mW, mX, hp int32
	var mY, mZ, m0, m1, m2, m3, m4, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, m5, hq, m6, m7, m8, m9, na, nb, nc, hr, nd, ne int32
	var nf, ng, nh, ni, nj, hs, nk, nl, aR, eC, nm, ht, nn, no, np, nq int32
	var nr, ns, nt, nu, hu, nv, nw, nx, ny, nz, nA, nB, eD, cl, eE, cm int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, nC, hv, nD, nE, hw, hx, q int32
	var r, k, s, t, u, v, w, l, x, y, z, n, nF, hy, o, p int32
	var nG, hz, X, Y, nH, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, nI, nJ, nK, nL, nM, nN, W, nO, nP, nQ int32
	_, _, _, _, _ = k3, lA, mj, mQ, nn
	Z = 0
	hA = m.G1
	if hA == 2 {
		goto l
	}
	bm = l0
	cn = l1
	eO = l2
	eP = Z
	eQ = Z
	eR = Z
	eS = Z
	eT = Z
	eU = Z
	eV = Z
	eW = Z
	eX = Z
m:
	hR = m.G1
	if hR == 2 {
		goto n
	}
	eY = Z
o:
	hY = m.G1
	if hY == 0 {
		goto p
	}
	bn = eP
	co = eU
q:
	h0 = m.G1
	if h0 == 0 {
		goto r
	}
	e0 = eS
	e1 = eW
	e2 = eX
s:
	d = bm
	j = cn
	e = eO
	e3 = bn
	e4 = eQ
	S = eR
	h = e0
	T = eT
	i = eY
	c = co
	U = eV
	f = e1
	g = e2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = m.G1
	if h1 == 0 {
		goto u
	}
	P = e3
	Q = e4
v:
	h3 = m.G1
	if h3 == 0 {
		goto w
	}
	O = P
	ap = Q
	bo = S
	ac = T
	cp = U
x:
	h5 = m.G1
	if h5 == 0 {
		goto y
	}
	bp = bo
	aa = cp
z:
	h7 = m.G1
	if h7 == 0 {
		goto A
	}
	aq = j
	cq = bp
B:
	ia = m.G1
	fc = 0
	if base.B2i32(ia == fc)|base.B2i32(i == fc) != 0 {
		goto C
	}
	ar = cq
D:
	id = m.G1
	if id == 0 {
		goto E
	}
	cr = aq
	cs = ap
	as = ar
e:
	fe = cr
	at = cs
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	if ie == 0 {
		goto G
	}
	bq = fe
H:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	br = bq
J:
	ik = m.G1
	if ik == 0 {
		goto K
	}
	cv = br
	fg = at
L:
	fh = 0
	im = m.G1
	if im == fh {
		cx = cv
		ab = as
		ad = fh
		goto f
	}
	fi = cv
	cw = fg
M:
	in = m.G1
	if in != 0 {
		goto N
	}
	io = *(*int32)(unsafe.Add(a, uint32(f)))
	fj = base.B2i32(uint32(io) <= 3)
	if fj == 0 {
		q = d
		r = e
		k = O
		s = cw
		t = as
		u = h
		v = ac
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	fk = fj
	fl = 1
O:
	cx = fk
	ab = as
	ad = fl
f:
	ip = m.G1
	if ip == 0 {
		goto P
	}
	aS = cx
	au = ac
Q:
	iq = m.G1
	if au != 0 {
		goto R
	}
	fn = 1
S:
	if fn != 0 {
		goto T
	}
	fo = aS
U:
	iw = m.G1
	if iw == 0 {
		goto V
	}
	cy = fo
	aU = ad
	aV = ab
	aW = au
	av = aa
W:
	ix = m.G1
	if ix == 0 {
		goto X
	}
	bs = cy
	cz = O
Y:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	aX = cz
aa:
	iB = m.G1
	if iB == 0 {
		goto ab
	}
	ae = bs
	fs = aX
	ft = aU
	cA = aV
	cB = aW
	cC = av
ac:
	iD = m.G1
	if iD == 0 {
		goto ad
	}
	bt = fs
	cD = ft
ae:
	iG = m.G1
	if bt != 0 {
		goto af
	}
	fw = 1
ag:
	if fw != 0 {
		goto ah
	}
	cM = bt
	bv = cD
	bw = cA
	cN = cB
	ay = cC
ai:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
	ag = cN
ak:
	jk = m.G1
	if jk == 0 {
		goto al
	}
	fM = cM
	fN = bv
am:
	a1 = fM
	a2 = fN
	fO = bw
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = m.G1
	if jn == 0 {
		goto ao
	}
	bx = fO
ap:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
	cO = bx
ar:
	jt = m.G1
	if jt == 0 {
		goto as
	}
	ah = ae
	fR = a1
	fS = a2
	fT = cO
	cP = ag
	fU = ay
at:
	ju = m.G1
	if ju == 0 {
		goto au
	}
	fX = fR
	fY = fS
	az = fT
	fZ = cP
	aA = fU
av:
	f0 = fX
	ai = fY
	aj = h
	aB = fZ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if jx == 0 {
		goto ax
	}
	bA = f0
ay:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(i == 7) != 0 {
		goto az
	}
	a4 = bA
aA:
	jE = m.G1
	if jE == 0 {
		goto aB
	}
	f4 = a4
	f5 = ai
	f6 = aj
	f7 = aB
aC:
	cU = f4
	cV = f5
	cW = f6
	cX = f7
aD:
	jF = m.G1
	if jF == 0 {
		goto aE
	}
	ak = ah
	f8 = cU
	f9 = cV
	ga = az
	cY = cW
	cZ = cX
	gb = aA
aF:
	jH = m.G1
	if jH == 0 {
		goto aG
	}
	ge = f8
	gf = f9
	aC = ga
	gg = cZ
	aD = gb
aH:
	gh = ge
	al = gf
	am = cY
	aE = gg
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = m.G1
	if jK == 0 {
		goto aJ
	}
	bD = gh
aK:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(i == 8) != 0 {
		goto aL
	}
	a6 = bD
aM:
	jR = m.G1
	if jR == 0 {
		goto aN
	}
	gl = a6
	gm = al
	gn = am
	gp = aE
aO:
	c4 = gl
	c5 = gm
	c6 = gn
	c7 = gp
aP:
	jS = m.G1
	if jS == 0 {
		goto aQ
	}
	c8 = ak
	c9 = c4
	da = c5
	db = aC
	dc = c6
	dd = c7
	de = aD
aR:
	jU = m.G1
	if jU == 0 {
		goto aS
	}
	df = c8
	dg = c9
	dh = da
	di = db
	dj = dc
	dk = dd
	dl = de
aT:
	jW = m.G1
	if jW == 0 {
		goto aU
	}
	aF = d
	af = df
	a7 = e
	gq = dg
	dm = dh
	dn = di
	a8 = dj
	do = dk
	a9 = i
	aG = c
	ba = dl
	aH = f
	bb = g
aV:
	jY = m.G1
	if jY == 0 {
		goto aW
	}
	gt = gq
	gu = dm
	gv = do
aX:
	gw = gt
	bc = gu
	gx = dn
	dp = gv
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = m.G1
	if j1 == 0 {
		goto aZ
	}
	bG = gw
	bH = bc
	dr = gx
	bI = dp
a0:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(a9 == 9) != 0 {
		goto a1
	}
	aI = bG
a2:
	j7 = m.G1
	if j7 == 0 {
		goto a3
	}
	gA = dr
a4:
	j8 = m.G1
	if j8 == 0 {
		X = aI
		Y = aG
		goto d
	}
	bd = aF
	bJ = af
	be = a7
	gB = aI
	gC = bH
	bK = gA
	bf = a8
	bL = bI
	bM = a9
	an = aG
	bN = ba
	bO = aH
	bP = bb
a5:
	j9 = m.G1
	if j9 == 0 {
		goto a6
	}
	bQ = bJ
	dt = gB
	bR = gC
a7:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(bM == 10) != 0 {
		goto a8
	}
	aJ = bR
a9:
	ke = m.G1
	if ke == 0 {
		goto ba
	}
	bg = bd
	bS = bQ
	bh = be
	gI = dt
	gJ = aJ
	bT = bK
	bi = bf
	bU = bL
	bV = bM
	ao = an
	bW = bN
	bX = bO
	bY = bP
bb:
	kg = m.G1
	if kg == 0 {
		goto bc
	}
	bZ = bS
	dv = gI
	b0 = gJ
bd:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(bV == 11) != 0 {
		goto be
	}
	aK = b0
bf:
	kl = m.G1
	if kl == 0 {
		goto bg
	}
	dw = bg
	dx = bZ
	dy = bh
	dz = dv
	dA = aK
	dB = bT
	dC = bi
	dD = bU
	dE = bV
	dF = ao
	dG = bW
	dH = bX
	dI = bY
bh:
	kn = m.G1
	if kn == 0 {
		goto bi
	}
	V = dw
	b1 = dx
	dJ = dy
	gP = dz
	gQ = dA
	gR = dB
	gS = dC
	b2 = dD
	b3 = dE
	aL = dF
	b4 = dG
	b5 = dH
	b6 = dI
bj:
	kp = m.G1
	if kp == 0 {
		goto bk
	}
	dO = b1
	aM = dJ
	b9 = gP
	dP = gQ
	dQ = gR
	dR = gS
bl:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(b3 == 12) != 0 {
		goto bm
	}
bn:
	lV = m.G1
	if lV == 0 {
		o = b9
		p = aL
		goto a
	}
	ca = V
	cb = dO
	cc = aM
	cd = b9
	ce = dP
	cf = dQ
	bk = dR
	bl = b2
	cg = b3
	ch = aL
	ci = b4
	cj = b5
	ck = b6
g:
	lW = m.G1
	if lW == 0 {
		goto bo
	}
	dX = ca
	dY = cb
	dZ = cc
	d0 = cd
	d1 = ce
	d2 = cf
	d3 = bk
	d4 = bl
	d5 = cg
	d6 = ch
	d7 = ci
	d8 = cj
	d9 = ck
bp:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(d5 == 13) != 0 {
		goto bq
	}
br:
	mx = m.G1
	if mx == 0 {
		goto bs
	}
	eb = dX
	ec = dY
	ed = dZ
	ee = d0
	ef = d1
	eg = d2
	eh = d3
	ei = d4
	ej = d5
	ek = d6
	el = d7
	em = d8
	en = d9
bt:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(ej == 14) != 0 {
		goto bu
	}
bv:
	m4 = m.G1
	if m4 == 0 {
		goto bw
	}
	ep = eb
	eq = ec
	er = ed
	es = ee
	et = ef
	eu = eg
	ev = eh
	ew = ei
	ex = ej
	ey = ek
	ez = el
	eA = em
	eB = en
bx:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(ex == 15) != 0 {
		goto by
	}
bz:
	nB = m.G1
	if nB == 0 {
		goto bA
	}
	eD = ep
	cl = eq
	eE = er
	cm = es
	eF = et
	eG = eu
	eH = ev
	eI = ew
	eJ = ex
	eK = ey
	eL = ez
	eM = eA
	eN = eB
h:
	nC = m.G1
	if nC != 0 {
		goto bB
	}
	hv = cm << 2
	nD = *(*int32)(unsafe.Add(a, uint32(cl+20)))
	nE = *(*int32)(unsafe.Add(a, uint32(hv+nD-4)))
	hw = hv
	hx = nE
bC:
	q = eD
	r = eE
	k = hw
	s = eF
	t = eG
	u = eH
	v = eI
	w = eJ
	l = eK
	x = eL
	y = eM
	z = eN
	n = hx
b:
	nF = m.G1
	if n != 0 {
		goto bD
	}
	hy = 1
bE:
	if hy == 0 {
		d = q
		j = n
		e = r
		e3 = k
		e4 = s
		S = t
		h = u
		T = v
		i = w
		c = l
		U = x
		f = y
		g = z
		goto t
	}
	o = k
	p = l
a:
	nG = m.G1
	if nG != 0 {
		goto bF
	}
	hz = 0
bG:
	X = hz
	Y = p
d:
	nH = m.G1
	if nH == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 48
	hE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(R)))
	hG = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hM = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hN = *(*int32)(unsafe.Add(a, uint32(R)+36))
	hO = *(*int32)(unsafe.Add(a, uint32(R)+40))
	hP = *(*int32)(unsafe.Add(a, uint32(R)+44))
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bm = hF
	cn = hQ
	eO = hG
	eP = hH
	eQ = hI
	eR = hJ
	eS = hK
	eT = hL
	eU = hM
	eV = hN
	eW = hO
	eX = hP
	goto m
c:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = N
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = L
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 48
	m.StepsLeft = b
	return 0
n:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	eY = hX
	goto o
p:
	hZ = m.G0
	eZ = hZ - 16
	m.G0 = eZ
	bn = base.B2i32(cn == 0)
	co = eZ
	goto q
r:
	if bn != 0 {
		o = bn
		p = co
		goto a
	}
	e0 = 0
	e1 = bm + 472
	e2 = bm + 16
	goto s
u:
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	P = 0
	Q = h2 - 11
	goto v
w:
	switch Q {
	case 0:
	default:
		X = P
		Y = c
		goto d
	case 6, 91, 96, 114, 121, 122:
		goto bI
	case 13:
		ak = j
		f8 = P
		f9 = Q
		ga = S
		cY = h
		cZ = T
		gb = U
		goto aF
	case 14:
		ah = j
		fR = P
		fS = Q
		fT = S
		cP = T
		fU = U
		goto at
	case 36:
		dw = d
		dx = j
		dy = e
		dz = P
		dA = Q
		dB = S
		dC = h
		dD = T
		dE = i
		dF = c
		dG = U
		dH = f
		dI = g
		goto bh
	case 39:
		c8 = j
		c9 = P
		da = Q
		db = S
		dc = h
		dd = T
		de = U
		goto aR
	case 57:
		bd = d
		bJ = j
		be = e
		gB = P
		gC = Q
		bK = S
		bf = h
		bL = T
		bM = i
		an = c
		bN = U
		bO = f
		bP = g
		goto a5
	case 88:
		V = d
		b1 = j
		dJ = e
		gP = P
		gQ = Q
		gR = S
		gS = h
		b2 = T
		b3 = i
		aL = c
		b4 = U
		b5 = f
		b6 = g
		goto bj
	case 106:
		df = j
		dg = P
		dh = Q
		di = S
		dj = h
		dk = T
		dl = U
		goto aT
	case 118:
		ae = j
		fs = P
		ft = Q
		cA = S
		cB = T
		cC = U
		goto ac
	case 130:
		aF = d
		af = j
		a7 = e
		gq = P
		dm = Q
		dn = S
		a8 = h
		do = T
		a9 = i
		aG = c
		ba = U
		aH = f
		bb = g
		goto aV
	case 136:
		bg = d
		bS = j
		bh = e
		gI = P
		gJ = Q
		bT = S
		bi = h
		bU = T
		bV = i
		ao = c
		bW = U
		bX = f
		bY = g
		goto bb
	}
	e6 = j + 28
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = j + 36
	h4 = *(*int32)(unsafe.Add(a, uint32(e8)))
	O = h4
	ap = e7
	bo = base.B2i32(e7 == 0)
	ac = e6
	cp = e8
	goto x
bI:
	if h != 0 {
		goto bJ
	}
	e5 = j
bK:
	X = e5
	Y = c
	goto d
bJ:
	e5 = h
	goto bK
y:
	if bo != 0 {
		cy = j
		aU = ap
		aV = bo
		aW = ac
		av = cp
		goto W
	}
	e9 = j + 32
	h6 = *(*int32)(unsafe.Add(a, uint32(e9)))
	bp = base.B2i32(h6 == 0)
	aa = e9
	goto z
A:
	if bp == 0 {
		goto bL
	}
	fb = bp
bM:
	h9 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aq = h9
	cq = fb
	goto B
bL:
	fa = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 3 < uint32(h8) {
		cr = j
		cs = ap
		as = fa
		goto e
	}
	fb = fa
	goto bM
C:
	m.StepsLeft = b - 1
	ib = Fn9456(m, d, aq, e)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		A = d
		B = aq
		C = e
		D = O
		E = ap
		F = cq
		G = h
		H = ac
		I = c
		J = aa
		K = f
		L = g
		N = 0
		goto c
	}
	ar = ib
	goto D
E:
	if ar == 0 {
		q = d
		r = e
		k = O
		s = ap
		t = ar
		u = h
		v = ac
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fd != 0 {
		cr = aq
		cs = fd
		as = ar
		goto e
	}
	cx = aq
	ab = ar
	ad = 0
	goto f
G:
	ig = *(*int32)(unsafe.Add(a, uint32(at+52)))
	bq = ig
	goto H
I:
	m.StepsLeft = b - 1
	ii = Fn9456(m, d, bq, e)
	a = m.M
	b = m.StepsLeft
	ff = 1
	ij = m.G1
	if ij == ff {
		A = d
		B = bq
		C = e
		D = O
		E = at
		F = as
		G = h
		H = ac
		I = c
		J = aa
		K = f
		L = g
		N = ff
		goto c
	}
	br = ii
	goto J
K:
	il = base.B2i32(br == 0)
	if br == 0 {
		fi = il
		cw = at
		goto M
	}
	ct = at + 56
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu != 0 {
		fe = ct
		at = cu
		goto F
	}
	cv = ct
	fg = cu
	goto L
N:
	fk = fi
	fl = cw
	goto O
P:
	fm = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = fm
	au = base.B2i32(fm == 0)
	goto Q
R:
	fn = iq
	goto S
T:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(i == 2) != 0 {
		goto bN
	}
	aT = aS
bO:
	iu = m.G1
	if iu == 0 {
		goto bP
	}
	fo = aT
	goto U
bN:
	m.StepsLeft = b - 1
	is = Fn9456(m, d, aS, e)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		A = d
		B = aS
		C = e
		D = O
		E = ad
		F = ab
		G = h
		H = au
		I = c
		J = aa
		K = f
		L = g
		N = 2
		goto c
	}
	aT = is
	goto bO
bP:
	if aT == 0 {
		q = d
		r = e
		k = O
		s = ad
		t = ab
		u = h
		v = au
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(d+472)))
	if ad|base.B2i32(3 < uint32(iv)) != 0 {
		goto bQ
	}
	if h != 0 {
		X = h
		Y = c
		goto d
	}
	if ab != 0 {
		X = ab
		Y = c
		goto d
	}
	X = aT
	Y = c
	goto d
bQ:
	X = aT
	Y = c
	goto d
V:
	if ad|base.B2i32(ab == 0) != 0 {
		q = d
		r = e
		k = O
		s = ad
		t = ab
		u = h
		v = au
		w = i
		l = c
		x = aa
		y = f
		z = g
		n = O
		goto b
	}
	if h != 0 {
		goto bR
	}
	fp = ab
bS:
	X = fp
	Y = c
	goto d
bR:
	fp = h
	goto bS
X:
	fq = *(*int32)(unsafe.Add(a, uint32(cy+24)))
	fr = base.B2i32(O == 0)
	if O == 0 {
		q = d
		r = e
		k = fr
		s = aU
		t = aV
		u = h
		v = aW
		w = i
		l = c
		x = av
		y = f
		z = g
		n = fq
		goto b
	}
	bs = fq
	cz = fr
	goto Y
Z:
	m.StepsLeft = b - 1
	iz = Fn9456(m, d, bs, e)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		A = d
		B = bs
		C = e
		D = cz
		E = aU
		F = aV
		G = h
		H = aW
		I = c
		J = av
		K = f
		L = g
		N = 3
		goto c
	}
	aX = iz
	goto aa
ab:
	if aX != 0 {
		X = aX
		Y = c
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(av)))
	q = d
	r = e
	k = aX
	s = aU
	t = aV
	u = h
	v = aW
	w = i
	l = c
	x = av
	y = f
	z = g
	n = iC
	goto b
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(f)))
	iE = base.B2i32(uint32(fu) < 2)
	if uint32(fu) < 2 {
		o = iE
		p = c
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(fv))))
	bt = base.B2i32(iF != 129)
	cD = fv
	goto ae
af:
	fw = iG
	goto ag
ah:
	fx = bt
	aY = cD
	fy = cA
	fz = cB
	cE = cC
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH == 0 {
		goto bU
	}
	aZ = fx
	bu = fy
	aw = fz
bV:
	iK = m.G1
	if iK|bu == 0 {
		goto bW
	}
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(i == 4) != 0 {
		goto bX
	}
bY:
	fH = aZ
	cJ = bu
	cK = cE
bZ:
	jg = m.G1
	if jg == 0 {
		goto b0
	}
	fK = fH
	fL = aY
b1:
	cM = fK
	bv = fL
	bw = cJ
	cN = aw
	ay = cK
	goto ai
bU:
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	aZ = iJ
	bu = base.B2i32(uint32(iI) <= uint32(fA))
	aw = fA
	goto bV
bW:
	fB = aw << 2
	iL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fC = fB + iL
	*(*int32)(unsafe.Add(a, uint32(fC))) = aZ
	fD = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	fH = fD
	cJ = fC
	cK = fB
	goto bZ
bX:
	iN = m.G1
	if iN == 2 {
		goto b2
	}
	cG = g
	ax = c
	cH = aZ
b3:
	iV = m.G1
	iW = m.G1
	if iW == 2 {
		goto b4
	}
	fE = 0
b5:
	if base.B2i32(iV == 0)|base.B2i32(fE == 0) != 0 {
		goto b6
	}
b7:
	i4 = m.G1
	if i4 == 0 {
		goto b8
	}
i:
	jf = m.G1
	if jf == 1 {
		A = d
		B = ae
		C = e
		D = aZ
		E = aY
		F = bu
		G = h
		H = aw
		I = c
		J = cE
		K = f
		L = g
		N = 4
		goto c
	}
	goto bY
b2:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 12
	iR = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(cF)))
	iT = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	cG = iS
	ax = iT
	cH = iU
	goto b3
b9:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cG
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cH
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 12
	goto i
b4:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	fE = i2
	goto b5
b6:
	fF = 1
	m.StepsLeft = b - 1
	Fn9246(m, cG, ax, fF)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == fF {
		goto b9
	}
	goto b7
b8:
	fG = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fG + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	*(*int32)(unsafe.Add(a, uint32(i5+fG<<2))) = cH
	goto i
b0:
	cL = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	fJ = base.B2i32(fI == 129)
	if fI == 129 {
		fx = fJ
		aY = cL
		fy = cJ
		fz = aw
		cE = cK
		goto bT
	}
	fK = fJ
	fL = cL
	goto b1
aj:
	m.StepsLeft = b - 1
	ji = Fn9456(m, d, bv, e)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		A = d
		B = ae
		C = e
		D = cM
		E = bv
		F = bw
		G = h
		H = cN
		I = c
		J = ay
		K = f
		L = g
		N = 5
		goto c
	}
	ag = ji
	goto ak
al:
	jl = base.B2i32(ag == 0)
	if ag == 0 {
		o = jl
		p = c
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	jm = base.B2i32(a0 == 0)
	if a0 == 0 {
		ca = d
		cb = ae
		cc = e
		cd = a0
		ce = jm
		cf = bw
		bk = h
		bl = ag
		cg = i
		ch = c
		ci = ay
		cj = f
		ck = g
		goto g
	}
	fM = a0
	fN = a0<<2 - 4
	goto am
ao:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+a2)))
	bx = jp
	goto ap
aq:
	m.StepsLeft = b - 1
	jr = Fn9456(m, d, bx, e)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		A = d
		B = ae
		C = e
		D = a1
		E = a2
		F = bx
		G = h
		H = ag
		I = c
		J = ay
		K = f
		L = g
		N = 6
		goto c
	}
	cO = jr
	goto ar
as:
	if cO == 0 {
		o = a1
		p = c
		goto a
	}
	fP = a2 - 4
	by = a1 - 1
	fQ = base.B2i32(by == 0)
	if by == 0 {
		ca = d
		cb = ae
		cc = e
		cd = by
		ce = fP
		cf = fQ
		bk = h
		bl = ag
		cg = i
		ch = c
		ci = ay
		cj = f
		ck = g
		goto g
	}
	a1 = by
	a2 = fP
	fO = fQ
	goto an
au:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	jv = base.B2i32(uint32(fV) < 4)
	if uint32(fV) < 4 {
		o = jv
		p = c
		goto a
	}
	cQ = ah + 28
	bz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	jw = base.B2i32(bz == 0)
	if bz == 0 {
		o = jw
		p = c
		goto a
	}
	cR = ah + 20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS == 0 {
		q = d
		r = e
		k = cS
		s = bz
		t = cQ
		u = h
		v = cP
		w = i
		l = c
		x = cR
		y = f
		z = g
		n = bz
		goto b
	}
	fW = 0
	fX = cS
	fY = fW
	az = cQ
	fZ = fW
	aA = cR
	goto av
ax:
	jy = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai+jy)))
	if a3 == 0 {
		cU = a3
		cV = ai
		cW = aj
		cX = aB
		goto aD
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if jz != 149 {
		dX = d
		dY = ah
		dZ = e
		d0 = a3
		d1 = ai
		d2 = az
		d3 = aj
		d4 = aB
		d5 = i
		d6 = c
		d7 = aA
		d8 = f
		d9 = g
		goto bp
	}
	jA = *(*int32)(unsafe.Add(a, uint32(a3+40)))
	bA = jA
	goto ay
az:
	m.StepsLeft = b - 1
	jC = Fn9456(m, d, bA, e)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		A = d
		B = ah
		C = e
		D = bA
		E = ai
		F = az
		G = aj
		H = aB
		I = c
		J = aA
		K = f
		L = g
		N = 7
		goto c
	}
	a4 = jC
	goto aA
aB:
	if a4 == 0 {
		o = a4
		p = c
		goto a
	}
	f1 = ai + 4
	if aj != 0 {
		goto ca
	}
	cT = a4
cb:
	bB = aB + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	f3 = base.B2i32(uint32(bB) < uint32(f2))
	if uint32(bB) < uint32(f2) {
		f0 = f3
		ai = f1
		aj = cT
		aB = bB
		goto aw
	}
	f4 = f3
	f5 = f1
	f6 = cT
	f7 = bB
	goto aC
ca:
	cT = aj
	goto cb
aE:
	jG = *(*int32)(unsafe.Add(a, uint32(az)))
	q = d
	r = e
	k = cU
	s = cV
	t = az
	u = cW
	v = cX
	w = i
	l = c
	x = aA
	y = f
	z = g
	n = jG
	goto b
aG:
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	jI = base.B2i32(uint32(gc) < 4)
	if uint32(gc) < 4 {
		o = jI
		p = c
		goto a
	}
	c0 = ak + 28
	bC = *(*int32)(unsafe.Add(a, uint32(c0)))
	jJ = base.B2i32(bC == 0)
	if bC == 0 {
		o = jJ
		p = c
		goto a
	}
	c1 = ak + 20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 == 0 {
		q = d
		r = e
		k = c2
		s = bC
		t = c0
		u = cY
		v = cZ
		w = i
		l = c
		x = c1
		y = f
		z = g
		n = bC
		goto b
	}
	gd = 0
	ge = c2
	gf = gd
	aC = c0
	gg = gd
	aD = c1
	goto aH
aJ:
	jL = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al+jL)))
	if a5 == 0 {
		c4 = a5
		c5 = al
		c6 = am
		c7 = aE
		goto aP
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if jM != 72 {
		eb = d
		ec = ak
		ed = e
		ee = a5
		ef = al
		eg = aC
		eh = am
		ei = aE
		ej = i
		ek = c
		el = aD
		em = f
		en = g
		goto bt
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	bD = jN
	goto aK
aL:
	m.StepsLeft = b - 1
	jP = Fn9456(m, d, bD, e)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		A = d
		B = ak
		C = e
		D = bD
		E = al
		F = aC
		G = am
		H = aE
		I = c
		J = aD
		K = f
		L = g
		N = 8
		goto c
	}
	a6 = jP
	goto aM
aN:
	if a6 == 0 {
		o = a6
		p = c
		goto a
	}
	gi = al + 4
	if am != 0 {
		goto cc
	}
	c3 = a6
cd:
	bE = aE + 1
	gj = *(*int32)(unsafe.Add(a, uint32(aD)))
	gk = base.B2i32(uint32(bE) < uint32(gj))
	if uint32(bE) < uint32(gj) {
		gh = gk
		al = gi
		am = c3
		aE = bE
		goto aI
	}
	gl = gk
	gm = gi
	gn = c3
	gp = bE
	goto aO
cc:
	c3 = am
	goto cd
aQ:
	jT = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = d
	r = e
	k = c4
	s = c5
	t = aC
	u = c6
	v = c7
	w = i
	l = c
	x = aD
	y = f
	z = g
	n = jT
	goto b
aS:
	jV = *(*int32)(unsafe.Add(a, uint32(c8+24)))
	q = d
	r = e
	k = c9
	s = da
	t = db
	u = dc
	v = dd
	w = i
	l = c
	x = de
	y = f
	z = g
	n = jV
	goto b
aU:
	jX = *(*int32)(unsafe.Add(a, uint32(df+16)))
	q = d
	r = e
	k = dg
	s = dh
	t = di
	u = dj
	v = dk
	w = i
	l = c
	x = dl
	y = f
	z = g
	n = jX
	goto b
aW:
	jZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	gr = base.B2i32(3 < uint32(jZ))
	if gr != 0 {
		gs = 0
		gt = gr
		gu = gs
		gv = gs
		goto aX
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(af+16)))
	eD = aF
	cl = af
	eE = a7
	cm = j0
	eF = dm
	eG = dn
	eH = a8
	eI = do
	eJ = a9
	eK = aG
	eL = ba
	eM = aH
	eN = bb
	goto h
aZ:
	dq = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bF = dp + 1
	gy = base.B2i32(uint32(dq) <= uint32(bF))
	if uint32(dq) <= uint32(bF) {
		eD = aF
		cl = af
		eE = a7
		cm = dq
		eF = bc
		eG = gy
		eH = a8
		eI = bF
		eJ = a9
		eK = aG
		eL = ba
		eM = aH
		eN = bb
		goto h
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(af+20)))
	j3 = *(*int32)(unsafe.Add(a, uint32(bc+j2)))
	bG = j3
	bH = bc + 4
	dr = gy
	bI = bF
	goto a0
a1:
	m.StepsLeft = b - 1
	j5 = Fn9456(m, aF, bG, 0)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		A = aF
		B = af
		C = a7
		D = bG
		E = bH
		F = dr
		G = a8
		H = bI
		I = aG
		J = ba
		K = aH
		L = bb
		N = 9
		goto c
	}
	aI = j5
	goto a2
a3:
	gz = base.B2i32(aI == 0)
	if aI == 0 {
		gw = aI
		bc = bH
		gx = gz
		dp = bI
		goto aY
	}
	gA = gz
	goto a4
a6:
	ds = *(*int32)(unsafe.Add(a, uint32(bJ+36)))
	ka = base.B2i32(ds == 0)
	if ds == 0 {
		o = ka
		p = an
		goto a
	}
	gD = bJ + 40
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = base.B2i32(gE == 0)
	if gE == 0 {
		o = gF
		p = an
		goto a
	}
	bQ = gD
	dt = gF
	bR = ds
	goto a7
a8:
	m.StepsLeft = b - 1
	kc = Fn9456(m, bd, bR, be)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		A = bd
		B = bQ
		C = be
		D = dt
		E = bR
		F = bK
		G = bf
		H = bL
		I = an
		J = bN
		K = bO
		L = bP
		N = 10
		goto c
	}
	aJ = kc
	goto a9
ba:
	gG = base.B2i32(aJ == 0)
	if aJ == 0 {
		o = gG
		p = an
		goto a
	}
	if bf != 0 {
		goto ce
	}
	gH = aJ
cf:
	kf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	q = bd
	r = be
	k = gG
	s = aJ
	t = bK
	u = gH
	v = bL
	w = bM
	l = an
	x = bN
	y = bO
	z = bP
	n = kf
	goto b
ce:
	gH = bf
	goto cf
bc:
	du = *(*int32)(unsafe.Add(a, uint32(bS+36)))
	kh = base.B2i32(du == 0)
	if du == 0 {
		o = kh
		p = ao
		goto a
	}
	gK = bS + 40
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = base.B2i32(gL == 0)
	if gL == 0 {
		o = gM
		p = ao
		goto a
	}
	bZ = gK
	dv = gM
	b0 = du
	goto bd
be:
	m.StepsLeft = b - 1
	kj = Fn9456(m, bg, b0, bh)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		A = bg
		B = bZ
		C = bh
		D = dv
		E = b0
		F = bT
		G = bi
		H = bU
		I = ao
		J = bW
		K = bX
		L = bY
		N = 11
		goto c
	}
	aK = kj
	goto bf
bg:
	gN = base.B2i32(aK == 0)
	if aK == 0 {
		o = gN
		p = ao
		goto a
	}
	if bi != 0 {
		goto cg
	}
	gO = aK
ch:
	km = *(*int32)(unsafe.Add(a, uint32(bZ)))
	q = bg
	r = bh
	k = gN
	s = aK
	t = bT
	u = gO
	v = bU
	w = bV
	l = ao
	x = bW
	y = bX
	z = bY
	n = km
	goto b
cg:
	gO = bi
	goto ch
bi:
	ko = *(*int32)(unsafe.Add(a, uint32(dx+24)))
	q = dw
	r = dy
	k = dz
	s = dA
	t = dB
	u = dC
	v = dD
	w = dE
	l = dF
	x = dG
	y = dH
	z = dI
	n = ko
	goto b
bk:
	gT = 0
	if dJ == gT {
		X = gT
		Y = aL
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	kq = *(*int32)(unsafe.Add(a, uint32(V+308)))
	if uint32(b7) < uint32(kq) {
		goto ci
	}
	b8 = 0
cj:
	dK = *(*int32)(unsafe.Add(a, uint32(V+288)))
	kt = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	dL = base.B2i32(uint32(b8) < uint32(kt))
	if dL == 0 {
		goto ck
	}
	dM = dK
	dN = b8
	bj = -1
cl:
	gW = *(*int32)(unsafe.Add(a, uint32(b1+20)))
	gX = base.B2i32(bj != gW)
	if bj != gW {
		ep = V
		eq = gX
		er = b7
		es = dM
		et = dN
		eu = dL
		ev = bj
		ew = b2
		ex = b3
		ey = aL
		ez = b4
		eA = b5
		eB = b6
		goto bx
	}
	dO = gX
	aM = b7
	b9 = dM
	dP = dN
	dQ = dL
	dR = bj
	goto bl
ci:
	kr = *(*int32)(unsafe.Add(a, uint32(V+304)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr+b7<<2)))
	b8 = ks
	goto cj
ck:
	gU = *(*int32)(unsafe.Add(a, uint32(dK+8)))
	ku = *(*int32)(unsafe.Add(a, uint32(V+292)))
	gV = *(*int32)(unsafe.Add(a, uint32(ku+b8*24+16)))
	dM = gU
	dN = gV
	bj = gU - gV
	goto cl
bm:
	dS = 0
	kw = m.G1
	if kw == 2 {
		goto cm
	}
	dT = dS
cn:
	kD = m.G1
	if kD != 0 {
		goto co
	}
	kE = *(*int32)(unsafe.Add(a, uint32(V+308)))
	if uint32(aM) < uint32(kE) {
		goto cp
	}
	dU = dS
cq:
	kH = *(*int32)(unsafe.Add(a, uint32(V+288)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+12)))
	gY = dU
	gZ = base.B2i32(uint32(dU) < uint32(kI))
cr:
	kJ = m.G1
	if gZ|kJ == 0 {
		goto cs
	}
	kL = m.G1
	g2 = 0
	if base.B2i32(kL == g2)|base.B2i32(dT == g2) != 0 {
		goto ct
	}
cu:
	lh = m.G1
	if lh == 0 {
		goto cv
	}
cw:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(dT == 1) != 0 {
		goto cx
	}
cy:
	lO = m.G1
	if lO == 0 {
		goto cz
	}
j:
	lU = m.G1
	if lU == 1 {
		A = V
		B = dO
		C = aM
		D = b9
		E = dP
		F = dQ
		G = dR
		H = b2
		I = aL
		J = b4
		K = b5
		L = b6
		N = 12
		goto c
	}
	goto bn
k:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = he
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	goto j
cm:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	dT = kC
	goto cn
co:
	gY = dS
	gZ = aM
	goto cr
cp:
	kF = *(*int32)(unsafe.Add(a, uint32(V+304)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF+aM<<2)))
	dU = kG
	goto cq
cs:
	kK = *(*int32)(unsafe.Add(a, uint32(V+292)))
	g0 = kK + gY*24
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+12)))
	if g1 == -1 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(g0+12))) = g1 + 1
	goto j
ct:
	g3 = 0
	kM = m.G1
	if kM == 2 {
		goto cA
	}
	g4 = g3
cB:
	kT = m.G1
	if kT == 2 {
		goto cC
	}
	g5 = g3
cD:
	k0 = m.G1
	if k0 == 0 {
		goto cE
	}
	dV = g4
cF:
	k2 = m.G1
	g6 = 0
	if base.B2i32(k2 == g6)|base.B2i32(g5 == g6) != 0 {
		goto cG
	}
cH:
	k5 = m.G1
	if k5 == 0 {
		goto cI
	}
cJ:
	lg = m.G1
	if lg == 1 {
		he = 0
		goto k
	}
	goto cu
cA:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	g4 = kS
	goto cB
cK:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	g7 = 4
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + g7
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = dV
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + g7
	goto cJ
cC:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	g5 = kZ
	goto cD
cE:
	k1 = m.G0
	aN = k1 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 947
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 16796700
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aN))) = 16825261
	dV = aN
	goto cF
cG:
	m.StepsLeft = b - 1
	k3 = Fn9803(m, 18692832, 17010756, dV)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto cK
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	g8 = 0
	lj = m.G1
	if lj == 2 {
		goto cL
	}
	g9 = g8
cM:
	lq = m.G1
	if lq == 2 {
		goto cN
	}
	ha = g8
cO:
	lx = m.G1
	if lx == 0 {
		goto cP
	}
	dW = g9
cQ:
	lz = m.G1
	hb = 0
	if base.B2i32(lz == hb)|base.B2i32(ha == hb) != 0 {
		goto cR
	}
cS:
	lC = m.G1
	if lC == 0 {
		goto cT
	}
cU:
	hd = 1
	lN = m.G1
	if lN == hd {
		he = hd
		goto k
	}
	goto cy
cL:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	g9 = lp
	goto cM
cV:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = 0
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + hc
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = dW
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + hc
	goto cU
cN:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	ha = lw
	goto cO
cP:
	ly = m.G0
	aO = ly - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 959
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 16903657
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aO))) = 16958772
	dW = aO
	goto cQ
cR:
	m.StepsLeft = b - 1
	lA = Fn9803(m, 18692832, 17010756, dW)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		goto cV
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if bk != 0 {
		goto cW
	}
	hf = bl
cX:
	lX = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	q = ca
	r = cc
	k = cd
	s = ce
	t = cf
	u = hf
	v = bl
	w = cg
	l = ch
	x = ci
	y = cj
	z = ck
	n = lX
	goto b
cW:
	hf = bk
	goto cX
bq:
	hg = 0
	lZ = m.G1
	if lZ == 2 {
		goto cY
	}
	hh = hg
cZ:
	l9 = m.G1
	if l9 == 2 {
		goto c0
	}
	hi = hg
c1:
	mg = m.G1
	if mg == 0 {
		goto c2
	}
	ea = hh
c3:
	mi = m.G1
	hj = 0
	if base.B2i32(mi == hj)|base.B2i32(hi == hj) != 0 {
		goto c4
	}
c5:
	ml = m.G1
	if ml == 0 {
		goto c6
	}
c7:
	mw = m.G1
	if mw == 1 {
		A = dX
		B = dY
		C = dZ
		D = d0
		E = d1
		F = d2
		G = d3
		H = d4
		I = d6
		J = d7
		K = d8
		L = d9
		N = 13
		goto c
	}
	goto br
cY:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	hh = l8
	goto cZ
c8:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hk = 4
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + hk
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = ea
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + hk
	goto c7
c0:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	hi = mf
	goto c1
c2:
	mh = m.G0
	aP = mh - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 1176
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 16842474
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aP))) = 16971996
	ea = aP
	goto c3
c4:
	m.StepsLeft = b - 1
	mj = Fn9803(m, 18692832, 17010756, ea)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto c8
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	hl = 0
	mz = m.G1
	if mz == 2 {
		goto c9
	}
	hm = hl
da:
	mG = m.G1
	if mG == 2 {
		goto db
	}
	hn = hl
dc:
	mN = m.G1
	if mN == 0 {
		goto dd
	}
	eo = hm
de:
	mP = m.G1
	ho = 0
	if base.B2i32(mP == ho)|base.B2i32(hn == ho) != 0 {
		goto df
	}
dg:
	mS = m.G1
	if mS == 0 {
		goto dh
	}
di:
	m3 = m.G1
	if m3 == 1 {
		A = eb
		B = ec
		C = ed
		D = ee
		E = ef
		F = eg
		G = eh
		H = ei
		I = ek
		J = el
		K = em
		L = en
		N = 14
		goto c
	}
	goto bv
c9:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	hm = mF
	goto da
dj:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	hp = 4
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + hp
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = eo
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + hp
	goto di
db:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	hn = mM
	goto dc
dd:
	mO = m.G0
	aQ = mO - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 1198
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16842474
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16971938
	eo = aQ
	goto de
df:
	m.StepsLeft = b - 1
	mQ = Fn9803(m, 18692832, 17010756, eo)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto dj
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	hq = 0
	m6 = m.G1
	if m6 == 2 {
		goto dk
	}
	hr = hq
dl:
	nd = m.G1
	if nd == 2 {
		goto dm
	}
	hs = hq
dn:
	nk = m.G1
	if nk == 0 {
		goto do
	}
	eC = hr
dp:
	nm = m.G1
	ht = 0
	if base.B2i32(nm == ht)|base.B2i32(hs == ht) != 0 {
		goto dq
	}
dr:
	np = m.G1
	if np == 0 {
		goto ds
	}
dt:
	nA = m.G1
	if nA == 1 {
		A = ep
		B = eq
		C = er
		D = es
		E = et
		F = eu
		G = ev
		H = ew
		I = ey
		J = ez
		K = eA
		L = eB
		N = 15
		goto c
	}
	goto bz
dk:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	hr = nc
	goto dl
du:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = 0
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	hu = 4
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + hu
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = eC
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + hu
	goto dt
dm:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	hs = nj
	goto dn
do:
	nl = m.G0
	aR = nl - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 1281
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16842474
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16855675
	eC = aR
	goto dp
dq:
	m.StepsLeft = b - 1
	nn = Fn9803(m, 18692832, 17010756, eC)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto du
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	hw = cm
	hx = cl
	goto bC
bD:
	hy = nF
	goto bE
bF:
	hz = o
	goto bG
bH:
	m.G0 = Y + 16
	m.StepsLeft = b
	return X
}
