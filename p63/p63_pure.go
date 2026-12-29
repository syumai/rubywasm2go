package p63

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p53"
	"unsafe"
)

func Fn1521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k1, k2, k3, k4, k5, H, k6, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, c, N, g4, aS, g5, dN, aT, bT, O, g6, lg, lh, li, lj, lk int32
	var ll, lm, r, ln, lo, g7, g8, bU, aa, d, lp, bV, lq, dO, aU, lr int32
	var dP, dQ, at, g9, ls, bW, lt, ha, hb, hc, hd, lu, he, lv, bX, dR int32
	var bY, bZ, aV, lw, hf, lx, ly, aW, lz, hg, hh, hi, lA, aX, dS, lB int32
	var hj, lC, lD, hk, lE, hl, hm, lF, E, au, av, I, aw, lG, hn, ho int32
	var lH, hp, S, b0, B, G, lI, hq, b1, F, lJ, hr, hs, lK, lL, ht int32
	var b2, aY, lM, lN, lO, aZ, lP, lQ, hu, lR, hv, a0, b3, lS, hw, lT int32
	var hx, lU, lV, lW, lX, lY, hy, lZ, l2, t, hz, l3, l4, l5, l6, l7 int32
	var l8, l9, hA, ma, mb, hB, dT, mc, hC, md, me, b4, dU, dV, hD, mf int32
	var mg, mh, mi, mj, mk, ml, mm, hE, mn, mo, mp, dW, mq, hF, dX, mr int32
	var dY, ms, mt, mu, mv, mw, dZ, mx, my, mz, d0, hG, d1, mA, mB, mC int32
	var mD, mE, mF, mG, b5, mH, mI, a1, b6, d2, mJ, hH, hI, mK, mL, a2 int32
	var mM, b7, mN, d3, d4, mO, hJ, mP, mQ, ab, mR, mS, mT, mU, mV, d5 int32
	var mW, d6, d7, d8, mX, mY, mZ, m0, m1, m2, d9, m3, m4, m5, hK, m6 int32
	var ea, m7, T, u, eb, ac, m8, hL, m9, na, hM, hN, b8, b9, a3, nb int32
	var ca, nc, hO, ec, ed, nd, hP, cb, cc, a4, ad, a5, ne, ee, nf, ng int32
	var hQ, cd, nh, ef, hR, ni, nj, eg, hS, nk, nl, eh, hT, nm, nn, hU int32
	var ce, no, ei, a6, hV, hW, np, nq, hX, ej, ek, hY, nr, ns, hZ, el int32
	var h0, h1, P, nt, nu, cf, h2, em, h3, h4, h5, h6, h7, nv, ax, a7 int32
	var ay, ae, az, cg, nw, nx, ny, ch, nz, en, nA, nB, nC, nD, nE, eo int32
	var nF, nG, nH, ep, h8, eq, nI, nJ, nK, nL, nM, nN, nO, ci, nP, nQ int32
	var a8, cj, er, nR, h9, ia, nS, nT, a9, nU, ck, nV, es, et, nW, ib int32
	var nX, nY, af, nZ, n0, n1, n2, n3, eu, n4, ev, ew, ex, n5, n6, n7 int32
	var n8, n9, oa, ey, ob, oc, od, ic, oe, ba, of, ag, og, ez, cl, oh int32
	var id, eA, eB, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, eC int32
	var aA, aB, aC, aD, aE, aF, oi, oj, eD, ok, cm, ir, eE, cn, ol, is int32
	var om, on, oo, op, oq, it, or, os, v, iu, ot, ou, ov, ow, ox, oy int32
	var oz, iv, oA, oB, iw, eF, oC, ix, oD, oE, co, eG, eH, iy, oF, oG int32
	var oH, oI, oJ, oK, oL, oM, iz, oN, oO, oP, eI, oQ, eJ, oR, iA, bb int32
	var bc, eK, aG, bd, be, bf, oS, oT, cp, oU, oV, oW, bg, oX, oY, iB int32
	var oZ, iC, bh, cq, o0, iD, o1, iE, o2, o3, o4, o5, o6, iF, o7, o8 int32
	var w, iG, o9, pa, pb, pc, pd, pe, pf, iH, pg, ph, iI, eL, pi, iJ int32
	var pj, pk, cr, eM, eN, iK, pl, pm, pn, po, pp, pq, pr, ps, iL, pt int32
	var pu, pv, eO, pw, iM, eP, px, eQ, py, pz, pA, pB, pC, eR, pD, pE int32
	var pF, eS, iN, eT, pG, pH, pI, pJ, pK, pL, pM, cs, pN, pO, bi, ct int32
	var eU, pP, iO, iP, pQ, pR, bj, pS, cu, pT, eV, eW, pU, iQ, pV, pW int32
	var ah, pX, pY, pZ, p0, p1, eX, p2, eY, eZ, e0, p3, p4, p5, p6, p7 int32
	var p8, e1, p9, qa, qb, iR, qc, iS, e2, e3, e4, e5, e6, e7, e8, cv int32
	var qd, iT, D, e9, fa, ai, bk, cw, cx, qe, cy, qf, iU, fb, fc, qg int32
	var iV, fd, cz, cA, bl, cB, iW, iX, qh, qi, iY, fe, ff, iZ, qj, qk int32
	var i0, fg, i1, i2, U, ql, cC, fh, i3, i4, i5, i6, i7, qm, bm, cD int32
	var bn, fi, aH, bo, qn, qo, qp, bp, qq, aj, qr, fj, cE, qs, i8, fk int32
	var fl, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, fm, bq, br int32
	var bs, bt, bu, bv, qt, qu, fn, qv, cF, jl, jm, fo, cG, bw, cH, cI int32
	var cJ, qw, qx, cK, qy, qz, qA, fp, qB, qC, fq, qD, cL, jn, jo, jp int32
	var fr, fs, ft, fu, fv, fw, fx, fy, qE, jq, qF, qG, qH, qI, qJ, jr int32
	var qK, qL, x, js, qM, qN, qO, qP, qQ, qR, qS, jt, qT, qU, ju, fz int32
	var qV, jv, qW, qX, cM, fA, fB, jw, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var jx, q6, q7, q8, fC, q9, jy, fD, cN, aI, cO, cP, cQ, cR, cS, ra int32
	var rb, bx, rc, jz, rd, re, rf, jA, jB, rg, cT, fE, fF, fG, fH, fI int32
	var fJ, fK, rh, ri, rj, rk, fL, rl, fM, fN, fO, fP, cU, fQ, fR, fS int32
	var fT, fU, fV, jC, jD, rm, jE, rn, ro, rp, rq, rr, jF, rs, rt, fW int32
	var jG, ru, rv, rw, rx, ry, rz, rA, jH, rB, rC, cV, rD, fX, fY, rE int32
	var jI, rF, rG, rH, rI, rJ, rK, rL, rM, jJ, rN, rO, rP, rQ, rR, fZ int32
	var f0, f1, f2, cW, f3, f4, f5, f6, f7, f8, jK, jL, rS, jM, rT, rU int32
	var rV, rW, rX, jN, rY, rZ, f9, jO, r0, r1, r2, r3, r4, r5, r6, jP int32
	var r7, r8, cX, r9, ga, gb, sa, jQ, sb, sc, sd, se, sf, sg, sh, si int32
	var jR, sj, sk, sl, sm, sn, q, cY, aJ, aK, cZ, V, Q, W, J, X int32
	var K, gc, gd, so, by, sp, c0, sq, sr, ss, st, su, sv, bz, sw, sx int32
	var sy, sz, sA, c1, ak, C, y, ge, sB, sC, sD, sE, sF, sG, sH, Y int32
	var sI, c2, c3, sJ, sK, sL, c4, aL, sM, jS, gf, sN, sO, sP, sQ, sR int32
	var bA, sS, sT, sU, sV, sW, al, c5, gg, jT, gh, sX, sY, sZ, s0, s1 int32
	var s2, s3, c6, s4, s5, c7, c8, c9, s6, jU, s7, s8, da, s9, jV, ta int32
	var tb, tc, gi, db, gj, dc, td, te, jW, tf, dd, tg, th, jX, ti, gk int32
	var gl, gm, gn, tj, tk, tl, tm, tn, to, bB, tp, tq, tr, jY, ts, aM int32
	var tt, de, tu, tv, df, tw, jZ, tx, ty, tz, tA, tB, j0, tC, tD, Z int32
	var dg, tE, tF, tG, tH, tI, tJ, tK, bC, tL, gp, tM, tN, j1, j2, j3 int32
	var gq, tO, j4, tP, tQ, tR, j5, tS, tT, tU, tV, tW, tX, tY, dh, tZ int32
	var t0, t1, t2, t3, t4, j6, t5, t6, t7, j7, t8, gr, t9, ua, gs, ub int32
	var uc, j8, gt, aN, ud, ue, bD, di, uf, ug, bE, uh, ui, uj, gu, uk int32
	var dj, j9, ul, um, bF, un, uo, up, gv, uq, gw, dk, aO, ur, us, bG int32
	var aP, ut, ka, uu, gx, uv, uw, ux, uy, uz, dl, uA, uB, uC, uD, dm int32
	var gy, kb, kc, uE, uF, uG, uH, uI, uJ, uK, kd, uL, uM, uN, gz, gA int32
	var uO, ke, uP, uQ, kf, uR, uS, uT, uU, uV, uW, uX, dn, uY, uZ, u0 int32
	var kg, u1, gB, u2, do, u3, gC, u4, u5, u6, u7, u8, dp, u9, va, vb int32
	var vc, dq, gD, kh, ki, vd, ve, vf, vg, vh, vi, vj, kj, vk, vl, vm int32
	var gE, gF, vn, kk, vo, vp, kl, vq, vr, vs, vt, vu, vv, vw, dr, vx int32
	var vy, vz, km, vA, kn, bH, ds, dt, vB, vC, gG, vD, vE, ko, gH, kp int32
	var kq, kr, vF, ks, vG, vH, vI, vJ, vK, kt, vL, vM, z, ku, vN, vO int32
	var vP, vQ, vR, vS, vT, kv, vU, vV, kw, gI, vW, kx, vX, vY, du, gJ int32
	var ky, vZ, v0, v1, v2, v3, v4, v5, v6, kz, v7, v8, v9, wa, gK, wb int32
	var am, an, ao, ap, aq, wc, wd, we, wf, wg, wh, bI, wi, wj, wk, kA int32
	var wl, bJ, wm, wn, bK, wo, kB, wp, wq, wr, kC, kD, ws, ar, R, wt int32
	var kE, aQ, aR, wu, wv, ww, dv, wx, gL, wy, wz, wA, wB, wC, bL, wD int32
	var wE, wF, wG, wH, as, dw, gM, kF, gN, wI, wJ, wK, wL, wM, wN, wO int32
	var dx, wP, wQ, dy, dz, dA, wR, kG, wS, wT, dB, wU, kH, wV, wW, wX int32
	var gO, dC, gP, dD, wY, wZ, kI, w0, dE, w1, w2, kJ, w3, gQ, gR, gS int32
	var gT, w4, w5, w6, w7, w8, w9, bM, xa, xb, xc, kK, xd, dF, xe, xf int32
	var dG, xg, xh, bN, xi, gU, xj, xk, xl, xm, xn, dH, xo, xp, xq, xr int32
	var dI, gV, kL, kM, xs, xt, xu, xv, xw, xx, xy, kN, xz, xA, xB, gW int32
	var gX, xC, kO, xD, xE, kP, xF, xG, xH, xI, xJ, xK, xL, dJ, xM, xN int32
	var xO, kQ, xP, gY, xQ, xR, dK, xS, xT, kR, gZ, g0, xU, kS, xV, xW int32
	var xX, xY, xZ, kT, x0, x1, A, kU, x2, x3, x4, x5, x6, x7, x8, kV int32
	var x9, ya, kW, g1, yb, kX, yc, yd, dL, g2, kY, ye, yf, yg, yh, yi int32
	var yj, yk, yl, kZ, ym, yn, yo, yp, g3, dM, yq, yr, ys, k0, bO, bP int32
	var bQ, yt, bR, bS, yu, e, f, g, h, i, j, k, l, n, o, p int32
	var yv, yw, yx, yy, yz, yA, L, yB, yC, yD int32
	_, _, _ = nu, ql, tR
	s = 0
	k1 = m.G1
	if k1 == 2 {
		goto X
	}
	c = l0
	N = l1
	g4 = s
	aS = s
	g5 = s
	dN = s
	aT = s
	bT = s
	O = s
	g6 = s
Y:
	lg = m.G1
	if lg == 2 {
		goto Z
	}
	r = s
aa:
	ln = m.G1
	if ln == 0 {
		goto ab
	}
	bU = g4
	aa = g5
	d = g6
ac:
	lp = m.G1
	if lp == 0 {
		goto ad
	}
	bX = N
	dR = bU
	bY = aS
	bZ = aa
	aV = dN
ae:
	lw = m.G1
	hf = 0
	if base.B2i32(lw == hf)|base.B2i32(r == hf) != 0 {
		goto af
	}
	aW = dR
ag:
	lz = m.G1
	if lz == 0 {
		goto ah
	}
	aX = bX
	dS = bZ
ai:
	lB = m.G1
	if aX != 0 {
		goto aj
	}
	hj = 1
ak:
	if hj != 0 {
		goto al
	}
	hm = aX
am:
	lF = m.G1
	if lF == 0 {
		goto an
	}
	E = hm
	au = aW
	av = bY
	I = dS
	aw = aV
c:
	lG = m.G1
	if lG == 0 {
		goto ao
	}
	S = au
	b0 = av
	B = aw
	G = bT
ap:
	lI = m.G1
	if lI == 0 {
		goto aq
	}
	b1 = b0
	F = aT
ar:
	lJ = m.G1
	if lJ == 0 {
		goto as
	}
	b2 = E
	aY = b1
at:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(r == 2) != 0 {
		goto au
	}
	aZ = b2
av:
	lP = m.G1
	if lP == 0 {
		goto aw
	}
	a0 = S
	b3 = I
ax:
	lS = m.G1
	if a0 != 0 {
		goto ay
	}
	hw = 1
az:
	if hw != 0 {
		goto aA
	}
	dX = a0
aB:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(r == 4) != 0 {
		goto aC
	}
	ea = aZ
aD:
	m7 = m.G1
	if m7 == 0 {
		goto aE
	}
	T = ea
	u = dX
	eb = aY
	ac = b3
u:
	m8 = m.G1
	if m8 == 0 {
		goto aF
	}
	b8 = T
	b9 = eb
	a3 = O
aG:
	nb = m.G1
	if nb == 0 {
		goto aH
	}
	ca = b8
aI:
	nc = m.G1
	if nc == 0 {
		goto aJ
	}
	ec = ca
	ed = ac
aK:
	nd = m.G1
	if nd == 0 {
		goto aL
	}
	ax = ec
	a7 = b9
	ay = ed
	ae = F
	az = G
	cg = a3
aM:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(r == 5) != 0 {
		goto aN
	}
	ch = B
aO:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(r == 6) != 0 {
		goto aP
	}
	ba = cg
aQ:
	of = m.G1
	if of == 0 {
		goto aR
	}
	im = ax
	in = a7
	io = ay
	ip = ch
	iq = ae
aS:
	eC = im
	aA = in
	aB = io
	aC = ip
	aD = iq
	aE = az
	aF = ba
v:
	oi = m.G1
	if oi == 0 {
		goto aT
	}
	eE = eC
	cn = u
aU:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(r == 7) != 0 {
		goto aV
	}
	eJ = eE
aW:
	oR = m.G1
	if oR == 0 {
		e2 = eJ
		e3 = cn
		e4 = aA
		e5 = aB
		e6 = aC
		e7 = aD
		e8 = aE
		cv = aF
		goto w
	}
	iA = eJ
	bb = cn
	bc = aA
	eK = aB
	aG = aC
	bd = aD
	be = aE
	bf = aF
aX:
	oS = m.G1
	if oS == 0 {
		goto aY
	}
	cp = iA
aZ:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(r == 8) != 0 {
		goto a0
	}
	bg = cp
a1:
	oX = m.G1
	if oX == 0 {
		goto a2
	}
	bh = bb
	cq = eK
a3:
	o0 = m.G1
	if bh != 0 {
		goto a4
	}
	iD = 1
a5:
	if iD != 0 {
		goto a6
	}
	eP = bh
a7:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(r == 10) != 0 {
		goto a8
	}
	iS = bf
a9:
	e2 = bg
	e3 = eP
	e4 = bc
	e5 = cq
	e6 = aG
	e7 = bd
	e8 = be
	cv = iS
w:
	qd = m.G1
	if qd == 0 {
		goto ba
	}
	iT = e2
	D = e3
	e9 = e4
	fa = e5
	ai = e6
	bk = e7
	cw = e8
	cx = cv
bb:
	qe = m.G1
	if qe != 0 {
		goto bc
	}
	cy = base.B2i32(bk&1 == 0)
bd:
	qf = m.G1
	if qf == 0 {
		goto be
	}
	fb = cy
	fc = fa
bf:
	qg = m.G1
	if qg == 0 {
		goto bg
	}
	bm = fb
	cD = e9
	bn = fc
	fi = bk
	aH = cw
	bo = cx
bh:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(r == 11) != 0 {
		goto bi
	}
	bp = cD
bj:
	qq = m.G1
	if qq == 0 {
		goto bk
	}
	jg = bm
	jh = bn
	ji = ai
	jj = fi
	jk = aH
bl:
	fm = jg
	bq = bp
	br = jh
	bs = ji
	bt = jj
	bu = jk
	bv = bo
x:
	qt = m.G1
	if qt == 0 {
		goto bm
	}
	jm = fm
	fo = bq
	cG = br
	bw = bs
	cH = bt
	cI = bu
	cJ = bv
bn:
	qw = m.G1
	if qw == 0 {
		goto bo
	}
	cK = jm
bp:
	qy = m.G1
	if base.B2i32(qy == 0)|base.B2i32(r == 12) != 0 {
		goto bq
	}
	fp = fo
br:
	qB = m.G1
	if qB == 0 {
		goto bs
	}
	jo = cK
	jp = D
bt:
	fr = jo
	fs = jp
	ft = fp
	fu = cG
	fv = bw
	fw = cH
	fx = cI
	fy = cJ
bu:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(r == 13) != 0 {
		goto bv
	}
	jy = fr
bw:
	fD = jy
	cN = fs
	aI = ft
	cO = fu
	cP = fv
	cQ = fw
	cR = fx
	cS = fy
y:
	ra = m.G1
	if ra == 0 {
		goto bx
	}
	bx = fD
by:
	rc = m.G1
	if bx != 0 {
		goto bz
	}
	jz = 1
bA:
	if jz != 0 {
		goto bB
	}
	jB = bx
bC:
	rg = m.G1
	if rg == 0 {
		goto bD
	}
	cT = jB
	fE = cN
	fF = aI
	fG = cO
	fH = cP
	fI = cQ
	fJ = cR
	fK = cS
bE:
	rh = m.G1
	if rh == 0 {
		goto bF
	}
bG:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(r == 15) != 0 {
		goto bH
	}
	fL = cT
bI:
	rl = m.G1
	if rl == 0 {
		bR = fL
		bS = d
		goto d
	}
	fM = c
	fN = fL
	fO = fE
	fP = fF
	cU = fG
	fQ = fH
	fR = fI
	fS = r
	fT = fJ
	fU = fK
	fV = d
	jC = s
	jD = s
bJ:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(fS == 16) != 0 {
		goto bK
	}
bL:
	rR = m.G1
	if rR == 0 {
		goto bM
	}
	fZ = fM
	f0 = fN
	f1 = fO
	f2 = fP
	cW = cU
	f3 = fQ
	f4 = fR
	f5 = fS
	f6 = fT
	f7 = fU
	f8 = fV
	jK = jC
	jL = jD
bN:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(f5 == 17) != 0 {
		goto bO
	}
bP:
	sn = m.G1
	if sn == 0 {
		goto bQ
	}
	q = fZ
	cY = f0
	aJ = f1
	aK = f2
	cZ = cW
	V = f3
	Q = f4
	W = f5
	J = f6
	X = f7
	K = f8
	gc = jK
	gd = jL
z:
	so = m.G1
	if so != 0 {
		goto bR
	}
	by = base.B2i32(cZ != 256)
bS:
	sp = m.G1
	if sp == 0 {
		goto bT
	}
	c0 = cY
bU:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(W == 18) != 0 {
		goto bV
	}
	bJ = c0
bW:
	wm = m.G1
	if wm == 0 {
		goto bX
	}
	bK = aJ
bY:
	wo = m.G1
	if bK != 0 {
		goto bZ
	}
	kB = 1
b0:
	if kB != 0 {
		goto b1
	}
	kD = bK
b2:
	ws = m.G1
	if ws == 0 {
		goto b3
	}
	ar = bJ
	R = kD
b4:
	wt = m.G1
	if wt == 0 {
		goto b5
	}
	aQ = aK
	aR = by
b6:
	wu = m.G1
	if wu == 0 {
		goto b7
	}
	dv = V
b8:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(W == 20) != 0 {
		goto b9
	}
	dF = dv
ca:
	xe = m.G1
	if xe == 0 {
		goto cb
	}
	bN = dF
A:
	xi = m.G1
	if base.B2i32(xi == 0)|base.B2i32(W == 21) != 0 {
		goto cc
	}
	gY = bN
cd:
	xQ = m.G1
	if xQ == 0 {
		goto ce
	}
	kR = R
cf:
	gZ = kR
	g0 = gY
cg:
	xU = m.G1
	if base.B2i32(xU == 0)|base.B2i32(W == 22) != 0 {
		goto ch
	}
ci:
	g3 = gZ
	dM = g0
B:
	yq = m.G1
	if base.B2i32(yq == 0)|base.B2i32(W == 23) != 0 {
		goto cj
	}
	k0 = ar
ck:
	bO = q
	bP = K
	bQ = k0
e:
	yt = m.G1
	if yt == 0 {
		goto cl
	}
cm:
	bR = bQ
	bS = bP
d:
	yu = m.G1
	if yu == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 40
	k5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(H)))
	k7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	la = *(*int32)(unsafe.Add(a, uint32(H)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(H)+24))
	lc = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ld = *(*int32)(unsafe.Add(a, uint32(H)+32))
	le = *(*int32)(unsafe.Add(a, uint32(H)+36))
	lf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = k6
	N = lf
	g4 = k7
	aS = k8
	g5 = k9
	dN = la
	aT = lb
	bT = lc
	O = ld
	g6 = le
	goto Y
a:
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = p
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz + 4
	yA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = o
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD + 40
	m.StepsLeft = b
	return 0
Z:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	r = lm
	goto aa
ab:
	lo = m.G0
	g7 = lo - 16
	m.G0 = g7
	g8 = N & -2
	bU = base.B2i32(g8 == 256)
	aa = g8
	d = g7
	goto ac
ad:
	if bU != 0 {
		E = N
		au = bU
		av = aS
		I = aa
		aw = dN
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+372))
	lq = base.B2i32(bV == 0)
	if bV == 0 {
		E = N
		au = bV
		av = aS
		I = aa
		aw = lq
		goto c
	}
	dO = 2
	aU = *(*int32)(unsafe.Add(a, uint32(N<<(uint(dO)%32)+bV+516)))
	lr = base.B2i32(aU == dO)
	if aU == dO {
		E = N
		au = aU
		av = aS
		I = aa
		aw = lr
		goto c
	}
	dP = 2
	m.StepsLeft = b - 1
	dQ = Fn3081(m, aU, dP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn3081(m, aU, 1)
	a = m.M
	b = m.StepsLeft
	g9 = base.B2i32(at == dP)
	if at == dP {
		E = N
		au = at
		av = g9
		I = aa
		aw = dQ
		goto c
	}
	ls = base.B2i32(dQ&2 == 0)
	if dQ&2 == 0 {
		E = N
		au = at
		av = g9
		I = aa
		aw = ls
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 2
	bW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bW == lt {
		bR = -3
		bS = d
		goto d
	}
	ha = 1
	hb = bW + ha
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hb
	hc = 4
	hd = bW << (uint(hc) % 32)
	lu = *(*int32)(unsafe.Add(a, uint32(c)+92))
	he = hd + lu
	*(*int64)(unsafe.Add(a, uint32(he)+8)) = 8589934594
	*(*int64)(unsafe.Add(a, uint32(he))) = 12884901889
	lv = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hb
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + 352
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	bX = d + hc
	dR = at
	bY = hd
	bZ = lv
	aV = bW
	goto ae
af:
	m.StepsLeft = b - 1
	lx = Fn4142(m, 1026, bX, d)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = c
		f = bX
		g = dR
		h = bY
		i = bZ
		j = aV
		k = aT
		l = bT
		n = O
		o = d
		p = 0
		goto a
	}
	aW = lx
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bZ
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	hh = 0
	hi = base.B2i32(hg == hh)
	if hi != hh {
		lA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
		aX = base.B2i32(lA&4 == 0)
		dS = hi
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = hg
	bR = -6
	bS = d
	goto d
aj:
	hj = lB
	goto ak
al:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(r == 1) != 0 {
		goto co
	}
	hl = aX
cp:
	hm = hl
	goto am
co:
	m.StepsLeft = b - 1
	lD = Fn6071(m, aW)
	a = m.M
	b = m.StepsLeft
	hk = 1
	lE = m.G1
	if lE == hk {
		e = c
		f = aX
		g = aW
		h = bY
		i = dS
		j = aV
		k = aT
		l = bT
		n = O
		o = d
		p = hk
		goto a
	}
	hl = lD
	goto cp
an:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = aW
	bR = 0
	bS = d
	goto d
ao:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+364))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lH = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	S = hn
	b0 = base.B2i32(uint32(lH-hp) < uint32(hn))
	B = hp
	G = ho
	goto ap
aq:
	if b0 != 0 {
		cT = E
		fE = S
		fF = b0
		fG = I
		fH = B
		fI = aT
		fJ = G
		fK = O
		goto bE
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	b1 = base.B2i32(hq&16 == 0)
	F = hq
	goto ar
as:
	if b1 != 0 {
		T = E
		u = S
		eb = b1
		ac = I
		goto u
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+388))
	hs = base.B2i32(hr != E)
	if hr != E {
		T = E
		u = S
		eb = hs
		ac = I
		goto u
	}
	if E != 257 {
		goto cq
	}
	lL = *(*int32)(unsafe.Add(a, _consts[0]))
	ht = lL
cr:
	b2 = ht
	aY = hs
	goto at
cq:
	lK = *(*int32)(unsafe.Add(a, _consts[1]))
	ht = lK
	goto cr
au:
	m.StepsLeft = b - 1
	lN = Fn7675(m, B, S, b2)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		e = c
		f = b2
		g = S
		h = aY
		i = I
		j = B
		k = F
		l = G
		n = O
		o = d
		p = 2
		goto a
	}
	aZ = lN
	goto av
aw:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)))
	hu = lQ + S
	*(*int32)(unsafe.Add(a, uint32(c))) = hu
	lR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	a0 = base.B2i32(uint32(hu) < uint32(hv))
	b3 = hv
	goto ax
ay:
	hw = lS
	goto az
aA:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(r == 3) != 0 {
		goto cs
	}
	hF = a0
ct:
	dX = hF
	goto aB
cs:
	hx = 0
	lU = m.G1
	if lU == 2 {
		goto cu
	}
	t = c
	hz = hx
cv:
	l3 = m.G1
	if l3 == 2 {
		goto cw
	}
	hA = hx
cx:
	ma = m.G1
	if ma == 0 {
		goto cy
	}
	dT = hz
cz:
	mc = m.G1
	hC = 0
	if base.B2i32(mc == hC)|base.B2i32(hA == hC) != 0 {
		goto cA
	}
cB:
	me = m.G1
	if me == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	mq = m.G1
	if mq == 1 {
		e = c
		f = aZ
		g = a0
		h = aY
		i = b3
		j = B
		k = F
		l = G
		n = O
		o = d
		p = 3
		goto a
	}
	hF = dW
	goto ct
cu:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 8
	lY = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(lY)))
	lZ = *(*int32)(unsafe.Add(a, uint32(hy)))
	l2 = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	t = lZ
	hz = l2
	goto cv
cD:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = 0
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = t
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = dT
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 8
	dW = 0
	goto g
cw:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	hA = l9
	goto cx
cy:
	mb = *(*int32)(unsafe.Add(a, uint32(t)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if mb == hB+8 {
		goto cE
	}
cF:
	dT = hB
	goto cz
cE:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = 0
	goto cF
cA:
	m.StepsLeft = b - 1
	Fn1410(m, dT)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto cD
	}
	goto cB
cC:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dU = base.B2i32(b4 != t+8)
	if dU != 0 {
		hD = *(*int32)(unsafe.Add(a, uint32(b4)+12))
		mf = *(*int32)(unsafe.Add(a, uint32(t)+36))
		*(*int32)(unsafe.Add(a, uint32(b4)+12)) = mf
		*(*int32)(unsafe.Add(a, uint32(t)+36)) = b4
		*(*int32)(unsafe.Add(a, uint32(t)+32)) = hD
		mg = *(*int32)(unsafe.Add(a, uint32(hD)))
		*(*int32)(unsafe.Add(a, uint32(t))) = mg
		dW = dU
		goto g
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = dV
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = dV
	dW = dU
	goto g
aC:
	dY = 0
	ms = m.G1
	if ms == 2 {
		goto cG
	}
	d0 = aZ
	hG = dY
	d1 = dY
cH:
	mA = m.G1
	if mA == 2 {
		goto cI
	}
	b5 = dY
cJ:
	mH = m.G1
	if mH == 0 {
		goto cK
	}
	b6 = d0
	d2 = hG
cL:
	mJ = m.G1
	hH = 0
	if base.B2i32(mJ == hH)|base.B2i32(b5 == hH) != 0 {
		goto cM
	}
	a2 = b6
cN:
	mM = m.G1
	if mM != 0 {
		goto cO
	}
	b7 = base.B2i32(a2&1 == 0)
cP:
	mN = m.G1
	if mN == 0 {
		goto cQ
	}
	d4 = a2
cR:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(b5 == 1) != 0 {
		goto cS
	}
cT:
	mQ = m.G1
	if mQ == 0 {
		goto cU
	}
	ab = d4
cV:
	mR = m.G1
	if mR == 0 {
		goto cW
	}
cX:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(b5 == 2) != 0 {
		goto cY
	}
cZ:
	mV = m.G1
	if mV == 0 {
		goto c0
	}
	d5 = ab
C:
	mW = m.G1
	if mW == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m6 = m.G1
	if m6 == 1 {
		e = c
		f = aZ
		g = dX
		h = aY
		i = b3
		j = B
		k = F
		l = G
		n = O
		o = d
		p = 4
		goto a
	}
	ea = hK
	goto aD
cG:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 12
	mw = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(dZ)))
	my = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	d0 = mx
	hG = mz
	d1 = my
	goto cH
h:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = d8
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = d6
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = d7
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 12
	hK = 0
	goto D
cI:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	b5 = mG
	goto cJ
cK:
	mI = m.G0
	a1 = mI - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	b6 = a1 + 8 | 1
	d2 = a1
	goto cL
cM:
	hI = 1
	m.StepsLeft = b - 1
	mK = Fn7507(m, 18690472, b6, hI)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == hI {
		d6 = b6
		d7 = d1
		d8 = 0
		goto h
	}
	a2 = mK
	goto cN
cO:
	b7 = d1
	goto cP
cQ:
	if b7 != 0 {
		ab = a2
		goto cV
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a2&-2)))
	if d3&255 == 14 {
		d5 = d3
		goto C
	}
	d4 = d3
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	hJ = 1
	mP = m.G1
	if mP == hJ {
		d6 = d4
		d7 = b7
		d8 = hJ
		goto h
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	if ab == 0 {
		goto E
	}
	if ab&2 != 0 {
		goto E
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if mS&31 == 20 {
		d5 = ab
		goto C
	}
E:
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		d6 = ab
		d7 = b7
		d8 = 2
		goto h
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	m.G0 = d2 + 16
	hK = d5
	goto D
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = ea
	bO = c
	bP = d
	bQ = 0
	goto e
aF:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if hL != 0 {
		goto c2
	}
c3:
	q = c
	cY = T
	aJ = u
	aK = base.B2i32(T == 256)
	cZ = ac
	V = B
	Q = F
	W = r
	J = G
	X = O
	K = d
	gc = s
	gd = s
	goto z
c4:
	hM = 0
	hN = base.B2i32(T != 256)
	if T != 256 {
		q = c
		cY = T
		aJ = u
		aK = hM
		cZ = ac
		V = B
		Q = F
		W = r
		J = G
		X = hN
		K = d
		gc = s
		gd = s
		goto z
	}
	b8 = base.B2i32(F&2 == 0)
	b9 = hM
	a3 = hN
	goto aG
c2:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	na = *(*int32)(unsafe.Add(a, uint32(m9+hL<<4-12)))
	if na == 1 {
		goto c4
	}
	goto c3
aH:
	if b8 != 0 {
		iT = b8
		D = u
		e9 = b9
		fa = ac
		ai = B
		bk = F
		cw = G
		cx = a3
		goto bb
	}
	ca = base.B2i32(F&1 == 0)
	goto aI
aJ:
	if ca != 0 {
		iA = ca
		bb = u
		bc = b9
		eK = ac
		aG = B
		bd = F
		be = G
		bf = a3
		goto aX
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ec = hO
	ed = base.B2i32(0 < hO)
	goto aK
aL:
	if ed == 0 {
		goto c5
	}
	cb = ec - 1
	cc = 0
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(uint32(cb+cc) >> 1)
	ad = *(*int32)(unsafe.Add(a, uint32(c+100+a4<<2)))
	a5 = 0
	ne = m.G0
	ee = ne - 16
	if ad == a5 {
		goto i
	}
	if ad&3 != 0 {
		goto i
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if nf&31 != 20 {
		goto i
	}
	ng = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	a6 = ng
F:
	hV = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if u == hV {
		goto c7
	}
	P = u - hV
c8:
	nt = base.B2i32(P == 0)
	if P == 0 {
		eC = a4
		aA = nt
		aB = cb
		aC = B
		aD = P
		aE = cc
		aF = ad
		goto v
	}
	nu = base.B2i32(0 < P)
	if 0 < P {
		goto c9
	}
	cf = cc
da:
	h2 = a4 - 1
	if 0 < P {
		goto db
	}
	em = h2
dc:
	if cf <= em {
		cb = em
		cc = cf
		goto c6
	}
	h3 = a4
	h4 = P
	h5 = cf
	h6 = h2
	h7 = base.B2i32(0 < P)
dd:
	nv = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = h3
	a7 = nv
	ay = h7
	ae = h4
	az = h5
	cg = h6
	goto aM
c5:
	hP = 0
	h3 = hP
	h4 = F
	h5 = G
	h6 = a3
	h7 = hP
	goto dd
i:
	if 44799 < uint32(ad) {
		goto de
	}
	hQ = 8
df:
	cd = int32(uint32(ad) >> (uint(hQ) % 32))
	if cd == 0 {
		ei = a5
		goto G
	}
	nh = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(nh) <= uint32(cd) {
		ei = a5
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = ef
	hR = ef + 20
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(ef+16))))
	if ni&1 == 0 {
		goto dg
	}
	eg = hR
dh:
	hS = int32(uint32(cd) >> 9)
	nk = *(*int32)(unsafe.Add(a, uint32(eg)))
	if uint32(nk) <= uint32(hS) {
		ce = a5
		goto H
	}
	nl = *(*int32)(unsafe.Add(a, uint32(eg+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(nl+hS<<2)))
	if eh == 0 {
		ce = a5
		goto H
	}
	hT = eh + 20
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(eh+16))))
	if nm&1 != 0 {
		goto di
	}
	nn = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = nn
dj:
	ce = hU + cd&511<<3 + 8
H:
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = ee + 12
	if ce == 0 {
		goto dk
	}
	no = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	ei = no
G:
	a6 = ei
	goto F
de:
	hQ = 12
	goto df
dg:
	nj = *(*int32)(unsafe.Add(a, uint32(hR)))
	eg = nj
	goto dh
di:
	hU = hT
	goto dj
dk:
	a6 = 0
	goto F
c7:
	hW = a6 + 16
	np = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if np&32 != 0 {
		goto dl
	}
	hX = hW
dm:
	if u != 0 {
		goto dn
	}
do:
	h1 = 0
dp:
	P = h1
	goto c8
dl:
	nq = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = nq
	goto dm
dn:
	ej = B
	ek = hX
	hY = u
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	hZ = nr - ns
	if hZ != 0 {
		h1 = hZ
		goto dp
	}
	el = 1
	h0 = hY - el
	if h0 != 0 {
		ej = ej + el
		ek = ek + el
		hY = h0
		goto dq
	}
	goto do
c9:
	cf = a4 + 1
	goto da
db:
	em = cb
	goto dc
aN:
	m.StepsLeft = b - 1
	nx = Fn7675(m, B, u, a7)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		e = c
		f = ax
		g = u
		h = a7
		i = ay
		j = B
		k = ae
		l = az
		n = cg
		o = d
		p = 5
		goto a
	}
	ch = nx
	goto aO
aP:
	en = 0
	nA = m.G1
	if nA == 2 {
		goto dr
	}
	ep = ch
	h8 = en
	eq = en
ds:
	nI = m.G1
	if nI == 2 {
		goto dt
	}
	ci = en
du:
	nP = m.G1
	if nP == 0 {
		goto dv
	}
	cj = ep
	er = h8
dw:
	nR = m.G1
	h9 = 0
	if base.B2i32(nR == h9)|base.B2i32(ci == h9) != 0 {
		goto dx
	}
	a9 = cj
dy:
	nU = m.G1
	if nU != 0 {
		goto dz
	}
	ck = base.B2i32(a9&1 == 0)
dA:
	nV = m.G1
	if nV == 0 {
		goto dB
	}
	et = a9
dC:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(ci == 1) != 0 {
		goto dD
	}
dE:
	nY = m.G1
	if nY == 0 {
		goto dF
	}
	af = et
dG:
	nZ = m.G1
	if nZ == 0 {
		goto dH
	}
dI:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(ci == 2) != 0 {
		goto dJ
	}
dK:
	n3 = m.G1
	if n3 == 0 {
		goto dL
	}
	eu = af
I:
	n4 = m.G1
	if n4 == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oe = m.G1
	if oe == 1 {
		e = c
		f = ax
		g = u
		h = a7
		i = ay
		j = ch
		k = ae
		l = az
		n = cg
		o = d
		p = 6
		goto a
	}
	ba = ic
	goto aQ
dr:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 12
	nE = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(eo)))
	nG = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ep = nF
	h8 = nH
	eq = nG
	goto ds
j:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = ex
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ev
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = ew
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 12
	ic = 0
	goto J
dt:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 4
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	ci = nO
	goto du
dv:
	nQ = m.G0
	a8 = nQ - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	cj = a8 + 8 | 1
	er = a8
	goto dw
dx:
	ia = 1
	m.StepsLeft = b - 1
	nS = Fn7507(m, 18690472, cj, ia)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == ia {
		ev = cj
		ew = eq
		ex = 0
		goto j
	}
	a9 = nS
	goto dy
dz:
	ck = eq
	goto dA
dB:
	if ck != 0 {
		af = a9
		goto dG
	}
	es = *(*int32)(unsafe.Add(a, uint32(a9&-2)))
	if es&255 == 14 {
		eu = es
		goto I
	}
	et = es
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	ib = 1
	nX = m.G1
	if nX == ib {
		ev = et
		ew = ck
		ex = ib
		goto j
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	if af == 0 {
		goto K
	}
	if af&2 != 0 {
		goto K
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if n0&31 == 20 {
		eu = af
		goto I
	}
K:
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		ev = af
		ew = ck
		ex = 2
		goto j
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	m.G0 = er + 16
	ic = eu
	goto J
aR:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+96))
	og = base.B2i32(62 < ag)
	if 62 < ag {
		eC = ax
		aA = og
		aB = ay
		aC = ag
		aD = ae
		aE = az
		aF = ba
		goto v
	}
	ez = ax + ay
	cl = ag - ez
	oh = base.B2i32(1073741824 <= uint32(cl))
	if 1073741824 <= uint32(cl) {
		fM = c
		fN = ez
		fO = u
		fP = oh
		cU = cl
		fQ = ag
		fR = ae
		fS = r
		fT = az
		fU = ba
		fV = d
		jC = s
		jD = s
		goto bJ
	}
	id = 2
	eA = ez<<(uint(id)%32) + c
	eB = cl << (uint(id) % 32)
	ie = 0
	ig = base.B2i32(eB == ie)
	if ig == ie {
		goto dN
	}
	ij = ig
	ik = ae
dO:
	*(*int32)(unsafe.Add(a, uint32(eA)+100)) = ba
	il = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = il
	im = il
	in = ij
	io = eB
	ip = ag
	iq = ik
	goto aS
dN:
	ih = eA + 104
	ii = eA + 100
	base.MemoryCopy(m, ih, ii, eB)
	ij = ih
	ik = ii
	goto dO
aT:
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	eD = u + oj
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	ok = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(ok)+4))
	ir = base.B2i32(uint32(eD) < uint32(cm))
	if uint32(eD) < uint32(cm) {
		e2 = ir
		e3 = cm
		e4 = aA
		e5 = aB
		e6 = aC
		e7 = aD
		e8 = aE
		cv = aF
		goto w
	}
	eE = ir
	cn = cm
	goto aU
aV:
	is = 0
	om = m.G1
	if om == 2 {
		goto dP
	}
	v = c
	iu = is
dQ:
	ot = m.G1
	if ot == 2 {
		goto dR
	}
	iv = is
dS:
	oA = m.G1
	if oA == 0 {
		goto dT
	}
	eF = iu
dU:
	oC = m.G1
	ix = 0
	if base.B2i32(oC == ix)|base.B2i32(iv == ix) != 0 {
		goto dV
	}
dW:
	oE = m.G1
	if oE == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	oQ = m.G1
	if oQ == 1 {
		e = c
		f = eE
		g = cn
		h = aA
		i = aB
		j = aC
		k = aD
		l = aE
		n = aF
		o = d
		p = 7
		goto a
	}
	eJ = eI
	goto aW
dP:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 8
	oq = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(oq)))
	or = *(*int32)(unsafe.Add(a, uint32(it)))
	os = *(*int32)(unsafe.Add(a, uint32(it)+4))
	v = or
	iu = os
	goto dQ
dY:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = 0
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = v
	*(*int32)(unsafe.Add(a, uint32(iz)+4)) = eF
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 8
	eI = 0
	goto k
dR:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 4
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	iv = oz
	goto dS
dT:
	oB = *(*int32)(unsafe.Add(a, uint32(v)+48))
	iw = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if oB == iw+8 {
		goto dZ
	}
d0:
	eF = iw
	goto dU
dZ:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = 0
	goto d0
dV:
	m.StepsLeft = b - 1
	Fn1410(m, eF)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto dY
	}
	goto dW
dX:
	co = *(*int32)(unsafe.Add(a, uint32(v)+32))
	eG = base.B2i32(co != v+8)
	if eG != 0 {
		iy = *(*int32)(unsafe.Add(a, uint32(co)+12))
		oF = *(*int32)(unsafe.Add(a, uint32(v)+36))
		*(*int32)(unsafe.Add(a, uint32(co)+12)) = oF
		*(*int32)(unsafe.Add(a, uint32(v)+36)) = co
		*(*int32)(unsafe.Add(a, uint32(v)+32)) = iy
		oG = *(*int32)(unsafe.Add(a, uint32(iy)))
		*(*int32)(unsafe.Add(a, uint32(v))) = oG
		eI = eG
		goto k
	}
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = eH
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = eH
	eI = eG
	goto k
aY:
	oT = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = oT
	goto aZ
a0:
	m.StepsLeft = b - 1
	oV = Fn7675(m, aG, bb, cp)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		e = c
		f = cp
		g = bb
		h = bc
		i = eK
		j = aG
		k = bd
		l = be
		n = bf
		o = d
		p = 8
		goto a
	}
	bg = oV
	goto a1
a2:
	oY = *(*int32)(unsafe.Add(a, uint32(c)))
	iB = oY + bb
	*(*int32)(unsafe.Add(a, uint32(c))) = iB
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iC = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	bh = base.B2i32(uint32(iB) < uint32(iC))
	cq = iC
	goto a3
a4:
	iD = o0
	goto a5
a6:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(r == 9) != 0 {
		goto d1
	}
	iM = bh
d2:
	eP = iM
	goto a7
d1:
	iE = 0
	o2 = m.G1
	if o2 == 2 {
		goto d3
	}
	w = c
	iG = iE
d4:
	o9 = m.G1
	if o9 == 2 {
		goto d5
	}
	iH = iE
d6:
	pg = m.G1
	if pg == 0 {
		goto d7
	}
	eL = iG
d8:
	pi = m.G1
	iJ = 0
	if base.B2i32(pi == iJ)|base.B2i32(iH == iJ) != 0 {
		goto d9
	}
ea:
	pk = m.G1
	if pk == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	pw = m.G1
	if pw == 1 {
		e = c
		f = bg
		g = bh
		h = bc
		i = cq
		j = aG
		k = bd
		l = be
		n = bf
		o = d
		p = 9
		goto a
	}
	iM = eO
	goto d2
d3:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 8
	o6 = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(iF)))
	o8 = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	w = o7
	iG = o8
	goto d4
ec:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = w
	*(*int32)(unsafe.Add(a, uint32(iL)+4)) = eL
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 8
	eO = 0
	goto l
d5:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 4
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	iH = pf
	goto d6
d7:
	ph = *(*int32)(unsafe.Add(a, uint32(w)+48))
	iI = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if ph == iI+8 {
		goto ed
	}
ee:
	eL = iI
	goto d8
ed:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = 0
	goto ee
d9:
	m.StepsLeft = b - 1
	Fn1410(m, eL)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		goto ec
	}
	goto ea
eb:
	cr = *(*int32)(unsafe.Add(a, uint32(w)+32))
	eM = base.B2i32(cr != w+8)
	if eM != 0 {
		iK = *(*int32)(unsafe.Add(a, uint32(cr)+12))
		pl = *(*int32)(unsafe.Add(a, uint32(w)+36))
		*(*int32)(unsafe.Add(a, uint32(cr)+12)) = pl
		*(*int32)(unsafe.Add(a, uint32(w)+36)) = cr
		*(*int32)(unsafe.Add(a, uint32(w)+32)) = iK
		pm = *(*int32)(unsafe.Add(a, uint32(iK)))
		*(*int32)(unsafe.Add(a, uint32(w))) = pm
		eO = eM
		goto l
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = eN
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = eN
	eO = eM
	goto l
a8:
	eQ = 0
	py = m.G1
	if py == 2 {
		goto ef
	}
	eS = bg
	iN = eQ
	eT = eQ
eg:
	pG = m.G1
	if pG == 2 {
		goto eh
	}
	cs = eQ
ei:
	pN = m.G1
	if pN == 0 {
		goto ej
	}
	ct = eS
	eU = iN
ek:
	pP = m.G1
	iO = 0
	if base.B2i32(pP == iO)|base.B2i32(cs == iO) != 0 {
		goto el
	}
	bj = ct
em:
	pS = m.G1
	if pS != 0 {
		goto en
	}
	cu = base.B2i32(bj&1 == 0)
eo:
	pT = m.G1
	if pT == 0 {
		goto ep
	}
	eW = bj
eq:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(cs == 1) != 0 {
		goto er
	}
es:
	pW = m.G1
	if pW == 0 {
		goto et
	}
	ah = eW
eu:
	pX = m.G1
	if pX == 0 {
		goto ev
	}
ew:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(cs == 2) != 0 {
		goto ex
	}
ey:
	p1 = m.G1
	if p1 == 0 {
		goto ez
	}
	eX = ah
L:
	p2 = m.G1
	if p2 == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qc = m.G1
	if qc == 1 {
		e = c
		f = bg
		g = eP
		h = bc
		i = cq
		j = aG
		k = bd
		l = be
		n = bf
		o = d
		p = 10
		goto a
	}
	iS = iR
	goto a9
ef:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 12
	pC = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(eR)))
	pE = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = pD
	iN = pF
	eT = pE
	goto eg
m:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = e0
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = eY
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = eZ
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	iR = 0
	goto M
eh:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	cs = pM
	goto ei
ej:
	pO = m.G0
	bi = pO - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	ct = bi + 8 | 1
	eU = bi
	goto ek
el:
	iP = 1
	m.StepsLeft = b - 1
	pQ = Fn7507(m, 18690472, ct, iP)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == iP {
		eY = ct
		eZ = eT
		e0 = 0
		goto m
	}
	bj = pQ
	goto em
en:
	cu = eT
	goto eo
ep:
	if cu != 0 {
		ah = bj
		goto eu
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bj&-2)))
	if eV&255 == 14 {
		eX = eV
		goto L
	}
	eW = eV
	goto eq
er:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	iQ = 1
	pV = m.G1
	if pV == iQ {
		eY = eW
		eZ = cu
		e0 = iQ
		goto m
	}
	goto es
et:
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	if ah == 0 {
		goto N
	}
	if ah&2 != 0 {
		goto N
	}
	pY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if pY&31 == 20 {
		eX = ah
		goto L
	}
N:
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn4007(m, 16846912, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		eY = ah
		eZ = cu
		e0 = 2
		goto m
	}
	goto ey
ez:
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	m.G0 = eU + 16
	iR = eX
	goto M
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = cv
	bO = c
	bP = d
	bQ = 0
	goto e
bc:
	cy = iT
	goto bd
be:
	if cy != 0 {
		jm = cy
		fo = e9
		cG = fa
		bw = ai
		cH = bk
		cI = cw
		cJ = cx
		goto bn
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fb = iU
	fc = base.B2i32(0 < iU)
	goto bf
bg:
	if fc == 0 {
		goto eB
	}
	fd = c + 100
	cz = fb - 1
	cA = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(uint32(cz+cA) >> 1)
	cB = *(*int32)(unsafe.Add(a, uint32(fd+bl<<2)))
	iW = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if D == iW {
		goto eD
	}
	U = D - iW
eE:
	if U == 0 {
		fm = bl
		bq = cB
		br = cz
		bs = ai
		bt = U
		bu = cA
		bv = fd
		goto x
	}
	ql = base.B2i32(0 < U)
	if 0 < U {
		goto eF
	}
	cC = cA
eG:
	if 0 < U {
		goto eH
	}
	fh = bl - 1
eI:
	if cC <= fh {
		cz = fh
		cA = cC
		goto eC
	}
	i3 = bl
	i4 = U
	i5 = cC
	i6 = fd
	i7 = base.B2i32(0 < U)
eJ:
	qm = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = i3
	cD = qm
	bn = i7
	fi = i4
	aH = i5
	bo = i6
	goto bh
eB:
	iV = 0
	i3 = iV
	i4 = bk
	i5 = cw
	i6 = cx
	i7 = iV
	goto eJ
eD:
	iX = cB + 16
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	if qh&32 != 0 {
		goto eK
	}
	iY = iX
eL:
	if D != 0 {
		goto eM
	}
eN:
	i2 = 0
eO:
	U = i2
	goto eE
eK:
	qi = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = qi
	goto eL
eM:
	fe = ai
	ff = iY
	iZ = D
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	i0 = qj - qk
	if i0 != 0 {
		i2 = i0
		goto eO
	}
	fg = 1
	i1 = iZ - fg
	if i1 != 0 {
		fe = fe + fg
		ff = ff + fg
		iZ = i1
		goto eP
	}
	goto eN
eF:
	cC = bl + 1
	goto eG
eH:
	fh = cz
	goto eI
bi:
	m.StepsLeft = b - 1
	qo = Fn7675(m, ai, D, cD)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		e = c
		f = bm
		g = D
		h = cD
		i = bn
		j = ai
		k = fi
		l = aH
		n = bo
		o = d
		p = 11
		goto a
	}
	bp = qo
	goto bj
bk:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	qr = base.B2i32(62 < aj)
	if 62 < aj {
		fm = bm
		bq = bp
		br = bn
		bs = aj
		bt = qr
		bu = aH
		bv = bo
		goto x
	}
	fj = bm + bn
	cE = aj - fj
	qs = base.B2i32(1073741824 <= uint32(cE))
	if 1073741824 <= uint32(cE) {
		fZ = c
		f0 = fj
		f1 = D
		f2 = bp
		cW = cE
		f3 = aj
		f4 = qs
		f5 = r
		f6 = aH
		f7 = bo
		f8 = d
		jK = s
		jL = s
		goto bN
	}
	i8 = 2
	fk = fj<<(uint(i8)%32) + c
	fl = cE << (uint(i8) % 32)
	i9 = 0
	ja = base.B2i32(fl == i9)
	if ja == i9 {
		goto eQ
	}
	jd = ja
	je = aH
eR:
	*(*int32)(unsafe.Add(a, uint32(fk)+100)) = bp
	jf = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jf
	jg = jf
	jh = fl
	ji = aj
	jj = jd
	jk = je
	goto bl
eQ:
	jb = fk + 104
	jc = fk + 100
	base.MemoryCopy(m, jb, jc, fl)
	jd = jb
	je = jc
	goto eR
bm:
	qu = *(*int32)(unsafe.Add(a, uint32(c)))
	fn = D + qu
	*(*int32)(unsafe.Add(a, uint32(c))) = fn
	qv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(qv)+4))
	jl = base.B2i32(uint32(cF) <= uint32(fn))
	if uint32(cF) <= uint32(fn) {
		fr = jl
		fs = cF
		ft = bq
		fu = br
		fv = bs
		fw = bt
		fx = bu
		fy = bv
		goto bu
	}
	fD = jl
	cN = cF
	aI = bq
	cO = br
	cP = bs
	cQ = bt
	cR = bu
	cS = bv
	goto y
bo:
	qx = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = qx
	goto bp
bq:
	m.StepsLeft = b - 1
	qz = Fn7675(m, bw, D, cK)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		e = c
		f = cK
		g = D
		h = fo
		i = cG
		j = bw
		k = cH
		l = cI
		n = cJ
		o = d
		p = 12
		goto a
	}
	fp = qz
	goto br
bs:
	qC = *(*int32)(unsafe.Add(a, uint32(c)))
	fq = D + qC
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	qD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(qD)+4))
	jn = base.B2i32(uint32(fq) < uint32(cL))
	if uint32(fq) < uint32(cL) {
		fD = jn
		cN = cL
		aI = fp
		cO = cG
		cP = bw
		cQ = cH
		cR = cI
		cS = cJ
		goto y
	}
	jo = jn
	jp = cL
	goto bt
bv:
	jq = 0
	qF = m.G1
	if qF == 2 {
		goto eS
	}
	x = c
	js = jq
eT:
	qM = m.G1
	if qM == 2 {
		goto eU
	}
	jt = jq
eV:
	qT = m.G1
	if qT == 0 {
		goto eW
	}
	fz = js
eX:
	qV = m.G1
	jv = 0
	if base.B2i32(qV == jv)|base.B2i32(jt == jv) != 0 {
		goto eY
	}
eZ:
	qX = m.G1
	if qX == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q9 = m.G1
	if q9 == 1 {
		e = c
		f = fr
		g = fs
		h = ft
		i = fu
		j = fv
		k = fw
		l = fx
		n = fy
		o = d
		p = 13
		goto a
	}
	jy = fC
	goto bw
eS:
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI - 8
	qJ = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qK = *(*int32)(unsafe.Add(a, uint32(jr)))
	qL = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	x = qK
	js = qL
	goto eT
e1:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = 0
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = x
	*(*int32)(unsafe.Add(a, uint32(jx)+4)) = fz
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 8
	fC = 0
	goto n
eU:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 4
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	jt = qS
	goto eV
eW:
	qU = *(*int32)(unsafe.Add(a, uint32(x)+48))
	ju = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if qU == ju+8 {
		goto e2
	}
e3:
	fz = ju
	goto eX
e2:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = 0
	goto e3
eY:
	m.StepsLeft = b - 1
	Fn1410(m, fz)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		goto e1
	}
	goto eZ
e0:
	cM = *(*int32)(unsafe.Add(a, uint32(x)+32))
	fA = base.B2i32(cM != x+8)
	if fA != 0 {
		jw = *(*int32)(unsafe.Add(a, uint32(cM)+12))
		qY = *(*int32)(unsafe.Add(a, uint32(x)+36))
		*(*int32)(unsafe.Add(a, uint32(cM)+12)) = qY
		*(*int32)(unsafe.Add(a, uint32(x)+36)) = cM
		*(*int32)(unsafe.Add(a, uint32(x)+32)) = jw
		qZ = *(*int32)(unsafe.Add(a, uint32(jw)))
		*(*int32)(unsafe.Add(a, uint32(x))) = qZ
		fC = fA
		goto n
	}
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = fB
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = fB
	fC = fA
	goto n
bx:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	bx = base.B2i32(rb&4 == 0)
	goto by
bz:
	jz = rc
	goto bA
bB:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(r == 14) != 0 {
		goto e4
	}
	jA = bx
e5:
	jB = jA
	goto bC
e4:
	m.StepsLeft = b - 1
	re = Fn6071(m, aI)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		e = c
		f = bx
		g = cN
		h = aI
		i = cO
		j = cP
		k = cQ
		l = cR
		n = cS
		o = d
		p = 14
		goto a
	}
	jA = re
	goto e5
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = aI
	bO = c
	bP = d
	bQ = 0
	goto e
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = cT
	goto bG
bH:
	m.StepsLeft = b - 1
	rj = Fn1520(m, c)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		e = c
		f = cT
		g = fE
		h = fF
		i = fG
		j = fH
		k = fI
		l = fJ
		n = fK
		o = d
		p = 15
		goto a
	}
	fL = rj
	goto bI
bK:
	jE = 0
	rn = m.G1
	if rn == 2 {
		goto e6
	}
	fW = 4
	jG = jE
e7:
	ru = m.G1
	if ru == 2 {
		goto e8
	}
	jH = jE
e9:
	rB = m.G1
	if rB == 0 {
		goto fa
	}
	fX = fW
	fY = jG
fb:
	rE = m.G1
	jI = 0
	if base.B2i32(rE == jI)|base.B2i32(jH == jI) != 0 {
		goto fc
	}
fd:
	rG = m.G1
	if rG == 0 {
		goto fe
	}
ff:
	rQ = m.G1
	if rQ == 1 {
		e = fM
		f = fN
		g = fO
		h = fP
		i = cU
		j = fQ
		k = fR
		l = fT
		n = fU
		o = fV
		p = 16
		goto a
	}
	goto bL
e6:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 8
	rr = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(rr)))
	rs = *(*int32)(unsafe.Add(a, uint32(jF)))
	rt = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	fW = rs
	jG = rt
	goto e7
fg:
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = 0
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 4
	rM = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = fX
	*(*int32)(unsafe.Add(a, uint32(jJ)+4)) = fY
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 8
	goto ff
e8:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 4
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	jH = rA
	goto e9
fa:
	rC = m.G0
	cV = rC - 16
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV))) = fW
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cU
	rD = *(*int32)(unsafe.Add(a, _consts[4]))
	fX = rD
	fY = cV
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn3987(m, fX, 16958565, fY)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == 1 {
		goto fg
	}
	goto fd
fe:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	jM = 0
	rT = m.G1
	if rT == 2 {
		goto fh
	}
	f9 = 4
	jO = jM
fi:
	r0 = m.G1
	if r0 == 2 {
		goto fj
	}
	jP = jM
fk:
	r7 = m.G1
	if r7 == 0 {
		goto fl
	}
	ga = f9
	gb = jO
fm:
	sa = m.G1
	jQ = 0
	if base.B2i32(sa == jQ)|base.B2i32(jP == jQ) != 0 {
		goto fn
	}
fo:
	sc = m.G1
	if sc == 0 {
		goto fp
	}
fq:
	sm = m.G1
	if sm == 1 {
		e = fZ
		f = f0
		g = f1
		h = f2
		i = cW
		j = f3
		k = f4
		l = f6
		n = f7
		o = f8
		p = 17
		goto a
	}
	goto bP
fh:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 8
	rX = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(jN)))
	rZ = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	f9 = rY
	jO = rZ
	goto fi
fr:
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(se))) = 0
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 4
	si = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = ga
	*(*int32)(unsafe.Add(a, uint32(jR)+4)) = gb
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 8
	goto fq
fj:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	jP = r6
	goto fk
fl:
	r8 = m.G0
	cX = r8 - 16
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX))) = f9
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cW
	r9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ga = r9
	gb = cX
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn3987(m, ga, 16958565, gb)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		goto fr
	}
	goto fo
fp:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	by = cZ
	goto bS
bT:
	if by != 0 {
		ar = cY
		R = aJ
		goto b4
	}
	c0 = int32(uint32(Q&4) >> 2)
	goto bU
bV:
	sr = m.G1
	if sr == 2 {
		goto fs
	}
	c1 = c0
	ak = aK
	C = q
	y = aJ
	ge = gd
ft:
	sB = m.G1
	if sB == 2 {
		goto fu
	}
	Y = gc
fv:
	sI = m.G1
	if sI == 0 {
		goto fw
	}
	c4 = c1
	aL = ge
fx:
	sM = m.G1
	jS = 0
	if base.B2i32(sM == jS)|base.B2i32(Y == jS) != 0 {
		goto fy
	}
	aM = c4
fz:
	tt = m.G1
	if tt != 0 {
		goto fA
	}
	de = base.B2i32(ak == 0)
fB:
	tu = m.G1
	if tu == 0 {
		goto fC
	}
	df = de
fD:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(Y == 1) != 0 {
		goto fE
	}
fF:
	gr = df
fG:
	t9 = m.G1
	if t9 == 0 {
		goto fH
	}
	j8 = aM
	gt = gr
	aN = aL
fI:
	ud = m.G1
	if ud == 0 {
		goto fJ
	}
	bD = j8
	di = gt
fK:
	uf = m.G1
	if uf == 0 {
		goto fL
	}
	bE = di
fM:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(Y == 2) != 0 {
		goto fN
	}
	gu = bD
fO:
	uk = m.G1
	if uk == 0 {
		bH = gu
		ds = bE
		dt = aN
		goto o
	}
	dj = gu
	j9 = bE
fP:
	ul = m.G1
	if ul == 0 {
		goto fQ
	}
	bF = j9
fR:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(Y == 3) != 0 {
		goto fS
	}
	gv = dj
fT:
	uq = m.G1
	if uq == 0 {
		bH = gv
		ds = bF
		dt = aN
		goto o
	}
	gw = gv
	dk = bF
	aO = aN
O:
	ur = m.G1
	if ur == 0 {
		goto fU
	}
	bG = gw
	aP = dk
fV:
	ut = m.G1
	if aP != 0 {
		goto fW
	}
	ka = 1
fX:
	if ka != 0 {
		goto fY
	}
	do = bG
fZ:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(Y == 5) != 0 {
		goto f0
	}
	kn = do
f1:
	bH = kn
	ds = aP
	dt = aO
o:
	vB = m.G1
	if vB == 0 {
		goto f2
	}
	ko = y
f3:
	gH = bH
	kp = ds
	kq = ko
	kr = dt
f4:
	vF = m.G1
	if base.B2i32(vF == 0)|base.B2i32(Y == 6) != 0 {
		goto f5
	}
f6:
	gK = gH
P:
	wb = m.G1
	if wb == 0 {
		kA = gK
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	wl = m.G1
	if wl == 1 {
		e = q
		f = c0
		g = aJ
		h = aK
		i = by
		j = V
		k = Q
		l = J
		n = X
		o = K
		p = 18
		goto a
	}
	bJ = kA
	goto bW
fs:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 20
	sv = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(bz)))
	sx = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	sy = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	sz = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	sA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	c1 = sA
	ak = sx
	C = sw
	y = sz
	ge = sy
	goto ft
b:
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = aq
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg + 4
	wh = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = C
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = ap
	wi = m.G2
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wi))) = wk + 20
	kA = 0
	goto Q
fu:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	Y = sH
	goto fv
fw:
	if c1 != 0 {
		j8 = c1
		gt = ak
		aN = ge
		goto fI
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	if c3 == 0 {
		gw = c2
		dk = ak
		aO = c3
		goto O
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if uint32(y) < uint32(sJ) {
		gw = c2
		dk = ak
		aO = c3
		goto O
	}
	sK = *(*int32)(unsafe.Add(a, uint32(C)))
	sL = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = sK - sL
	aL = c3
	goto fx
fy:
	gf = 0
	sN = m.G1
	if sN == 2 {
		goto f7
	}
	al = aL
	c5 = c4
	gg = y
	jT = gf
	gh = gf
f8:
	sX = m.G1
	if sX == 2 {
		goto f9
	}
	c6 = gf
ga:
	s4 = m.G1
	if s4 == 0 {
		goto gb
	}
	c8 = gg
	c9 = jT
gc:
	s6 = m.G1
	jU = 0
	if base.B2i32(s6 == jU)|base.B2i32(c6 == jU) != 0 {
		goto gd
	}
	da = c5
ge:
	s9 = m.G1
	if s9 == 0 {
		goto gf
	}
	db = da
	gj = c8
	dc = gh
gg:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(c6 == 1) != 0 {
		goto gh
	}
	dd = gj
gi:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(c6 == 2) != 0 {
		goto gj
	}
gk:
	jX = dd
gl:
	ti = m.G1
	if ti == 0 {
		goto gm
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ts = m.G1
	if ts == 1 {
		am = c4
		an = ak
		ao = y
		ap = aL
		aq = 0
		goto b
	}
	aM = jY
	goto fz
f7:
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ - 20
	sR = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(sR)))
	sS = *(*int32)(unsafe.Add(a, uint32(bA)))
	sT = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	sV = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	sW = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	al = sS
	c5 = sW
	gg = sT
	jT = sU
	gh = sV
	goto f8
p:
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = gn
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 4
	to = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = al
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = gl
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = gm
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 20
	jY = 0
	goto R
f9:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 4
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	c6 = s3
	goto ga
gb:
	s5 = m.G0
	c7 = s5 - 16
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = gg
	c8 = c7 + 12
	c9 = c7
	goto gc
gd:
	m.StepsLeft = b - 1
	s7 = Fn7617(m, al, c5, c8)
	a = m.M
	b = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		gk = c5
		gl = c8
		gm = gh
		gn = 0
		goto p
	}
	da = s7
	goto ge
gf:
	if da == 0 {
		goto gn
	}
	jV = al + 16
	ta = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if tb&32 != 0 {
		goto gp
	}
	gi = jV
gq:
	db = da - gi
	gj = gi
	dc = ta
	goto gg
gn:
	jX = 2
	goto gl
gp:
	tc = *(*int32)(unsafe.Add(a, uint32(jV)))
	gi = tc
	goto gq
gh:
	m.StepsLeft = b - 1
	te = Fn7616(m, al, db, dc)
	a = m.M
	b = m.StepsLeft
	jW = 1
	tf = m.G1
	if tf == jW {
		gk = db
		gl = gj
		gm = dc
		gn = jW
		goto p
	}
	dd = te
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn7602(m, dd, al)
	a = m.M
	b = m.StepsLeft
	th = m.G1
	if th == 1 {
		gk = db
		gl = dd
		gm = dc
		gn = 2
		goto p
	}
	goto gk
gm:
	m.G0 = c9 + 16
	jY = jX
	goto R
fA:
	de = ak
	goto fB
fC:
	if de != 0 {
		gr = de
		goto fG
	}
	tv = *(*int32)(unsafe.Add(a, _consts[5]))
	df = tv
	goto fD
fE:
	jZ = 0
	tx = m.G1
	if tx == 2 {
		goto gr
	}
	Z = aM
	dg = df
gs:
	tE = m.G1
	if tE == 2 {
		goto gt
	}
	bC = jZ
gu:
	tL = m.G1
	if tL != 0 {
		goto gv
	}
	gp = base.B2i32(Z == 0)
gw:
	tM = m.G1
	tN = m.G1
	if tN != 0 {
		goto gx
	}
	if gp != 0 {
		goto q
	}
	if Z&3 != 0 {
		goto q
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if j1&2048 != 0 {
		goto q
	}
	j2 = base.B2i32(j1&16415 != 16389)
gy:
	if j2 != 0 {
		goto gz
	}
	j3 = 1
gA:
	gq = 0
	tO = m.G1
	if base.B2i32(tO == gq)|base.B2i32(bC == gq) != 0 {
		goto gB
	}
	j4 = gq
gC:
	if j4 != 0 {
		goto gD
	}
gE:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(bC == 1) != 0 {
		goto gF
	}
gG:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(bC == 2) != 0 {
		goto gH
	}
gI:
	tV = m.G1
	if tV == 0 {
		goto S
	}
q:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(bC == 3) != 0 {
		goto gJ
	}
gK:
	tY = m.G1
	if tY == 0 {
		goto gL
	}
S:
	j7 = 1
	t8 = m.G1
	if t8 == j7 {
		am = aM
		an = df
		ao = y
		ap = aL
		aq = j7
		goto b
	}
	goto fF
gr:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 8
	tB = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(tB)))
	tC = *(*int32)(unsafe.Add(a, uint32(j0)))
	tD = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	Z = tC
	dg = tD
	goto gs
f:
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = dh
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 4
	t4 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = Z
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = dg
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 8
	goto S
gt:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	bC = tK
	goto gu
gv:
	gp = jZ
	goto gw
gx:
	j2 = gp
	goto gy
gz:
	j3 = tM
	goto gA
gB:
	j4 = j3
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn7558(m, Z)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		dh = 0
		goto f
	}
	goto gE
gF:
	m.StepsLeft = b - 1
	tR = Fn3584(m, dg)
	a = m.M
	b = m.StepsLeft
	j5 = 1
	tS = m.G1
	if tS == j5 {
		dh = j5
		goto f
	}
	goto gG
gH:
	m.StepsLeft = b - 1
	Fn3590(m, Z, dg)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		dh = 2
		goto f
	}
	goto gI
gJ:
	m.StepsLeft = b - 1
	Fn4097(m, Z)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		dh = 3
		goto f
	}
	goto gK
gL:
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	ua = *(*int32)(unsafe.Add(a, uint32(C)))
	gs = ua + y
	*(*int32)(unsafe.Add(a, uint32(C))) = gs
	ub = *(*int32)(unsafe.Add(a, uint32(C)+32))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+4))
	if uint32(uc) <= uint32(gs) {
		gH = aM
		kp = gr
		kq = gs
		kr = aL
		goto f4
	}
	gK = aM
	goto P
fJ:
	ue = *(*int32)(unsafe.Add(a, uint32(C)))
	bD = ue
	di = base.B2i32(gt == 0)
	goto fK
fL:
	if di != 0 {
		dj = bD
		j9 = di
		goto fP
	}
	ug = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = ug
	goto fM
fN:
	m.StepsLeft = b - 1
	ui = Fn7675(m, bD, y, bE)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		am = bD
		an = bE
		ao = y
		ap = aN
		aq = 2
		goto b
	}
	gu = ui
	goto fO
fQ:
	um = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = um
	goto fR
fS:
	m.StepsLeft = b - 1
	uo = Fn7675(m, dj, y, bF)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		am = dj
		an = bF
		ao = y
		ap = aN
		aq = 3
		goto b
	}
	gv = uo
	goto fT
fU:
	us = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = us
	aP = base.B2i32(dk == 0)
	goto fV
fW:
	ka = ut
	goto fX
fY:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(Y == 4) != 0 {
		goto gM
	}
	gB = bG
gN:
	u2 = m.G1
	if u2 == 0 {
		bH = gB
		ds = aP
		dt = aO
		goto o
	}
	do = gB
	goto fZ
gM:
	gx = 0
	uv = m.G1
	if uv == 2 {
		goto gO
	}
	dm = bG
	gy = y
	kb = gx
	kc = gx
gP:
	uE = m.G1
	if uE == 2 {
		goto gQ
	}
	kd = gx
gR:
	uL = m.G1
	if uL == 0 {
		goto gS
	}
	gz = kb
	gA = kc
gT:
	uO = m.G1
	ke = 0
	if base.B2i32(uO == ke)|base.B2i32(kd == ke) != 0 {
		goto gU
	}
	kf = dm
gV:
	uR = m.G1
	if uR == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	u1 = m.G1
	if u1 == 1 {
		am = bG
		an = aP
		ao = y
		ap = aO
		aq = 4
		goto b
	}
	gB = kg
	goto gN
gO:
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy - 16
	uz = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(uz)))
	uA = *(*int32)(unsafe.Add(a, uint32(dl)))
	uB = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	uD = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	dm = uA
	gy = uB
	kb = uD
	kc = uC
	goto gP
gX:
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = 0
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 4
	uX = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = gz
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + 16
	kg = 0
	goto T
gQ:
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH - 4
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	kd = uK
	goto gR
gS:
	uM = *(*int32)(unsafe.Add(a, _consts[1]))
	uN = *(*int32)(unsafe.Add(a, _consts[6]))
	gz = uN
	gA = uM
	goto gT
gU:
	m.StepsLeft = b - 1
	uP = Fn7521(m, gz, dm, gy, gA)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		goto gX
	}
	kf = uP
	goto gV
gW:
	kg = kf
	goto T
f0:
	gC = 0
	u4 = m.G1
	if u4 == 2 {
		goto gY
	}
	dq = do
	gD = y
	kh = gC
	ki = gC
gZ:
	vd = m.G1
	if vd == 2 {
		goto g0
	}
	kj = gC
g1:
	vk = m.G1
	if vk == 0 {
		goto g2
	}
	gE = kh
	gF = ki
g3:
	vn = m.G1
	kk = 0
	if base.B2i32(vn == kk)|base.B2i32(kj == kk) != 0 {
		goto g4
	}
	kl = dq
g5:
	vq = m.G1
	if vq == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	vA = m.G1
	if vA == 1 {
		am = do
		an = aP
		ao = y
		ap = aO
		aq = 5
		goto b
	}
	kn = km
	goto f1
gY:
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 - 16
	u8 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(u8)))
	u9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	va = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	vb = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	vc = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = u9
	gD = va
	kh = vc
	ki = vb
	goto gZ
g7:
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = 0
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 4
	vw = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = gE
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz + 16
	km = 0
	goto U
g0:
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg - 4
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	kj = vj
	goto g1
g2:
	vl = *(*int32)(unsafe.Add(a, _consts[0]))
	vm = *(*int32)(unsafe.Add(a, _consts[6]))
	gE = vm
	gF = vl
	goto g3
g4:
	m.StepsLeft = b - 1
	vo = Fn7521(m, gE, dq, gD, gF)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		goto g7
	}
	kl = vo
	goto g5
g6:
	km = kl
	goto U
f2:
	vC = *(*int32)(unsafe.Add(a, uint32(C)))
	gG = vC + y
	*(*int32)(unsafe.Add(a, uint32(C))) = gG
	vD = *(*int32)(unsafe.Add(a, uint32(C)+32))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+4))
	if uint32(gG) < uint32(vE) {
		gK = bH
		goto P
	}
	ko = gG
	goto f3
f5:
	ks = 0
	vG = m.G1
	if vG == 2 {
		goto g8
	}
	z = C
	ku = ks
g9:
	vN = m.G1
	if vN == 2 {
		goto ha
	}
	kv = ks
hb:
	vU = m.G1
	if vU == 0 {
		goto hc
	}
	gI = ku
hd:
	vW = m.G1
	kx = 0
	if base.B2i32(vW == kx)|base.B2i32(kv == kx) != 0 {
		goto he
	}
hf:
	vY = m.G1
	if vY == 0 {
		goto hg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	wa = m.G1
	if wa == 1 {
		am = gH
		an = kp
		ao = kq
		ap = kr
		aq = 6
		goto b
	}
	goto f6
g8:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 8
	vK = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(vK)))
	vL = *(*int32)(unsafe.Add(a, uint32(kt)))
	vM = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	z = vL
	ku = vM
	goto g9
hh:
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = 0
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 4
	v6 = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = z
	*(*int32)(unsafe.Add(a, uint32(kz)+4)) = gI
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 8
	goto r
ha:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 4
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	kv = vT
	goto hb
hc:
	vV = *(*int32)(unsafe.Add(a, uint32(z)+48))
	kw = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if vV == kw+8 {
		goto hi
	}
hj:
	gI = kw
	goto hd
hi:
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = 0
	goto hj
he:
	m.StepsLeft = b - 1
	Fn1410(m, gI)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		goto hh
	}
	goto hf
hg:
	du = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if base.B2i32(du != z+8) != 0 {
		ky = *(*int32)(unsafe.Add(a, uint32(du)+12))
		vZ = *(*int32)(unsafe.Add(a, uint32(z)+36))
		*(*int32)(unsafe.Add(a, uint32(du)+12)) = vZ
		*(*int32)(unsafe.Add(a, uint32(z)+36)) = du
		*(*int32)(unsafe.Add(a, uint32(z)+32)) = ky
		v0 = *(*int32)(unsafe.Add(a, uint32(ky)))
		*(*int32)(unsafe.Add(a, uint32(z))) = v0
		goto r
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = gJ
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = gJ
	goto r
bX:
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+392)))
	bK = base.B2i32(wn&4 == 0)
	goto bY
bZ:
	kB = wo
	goto b0
b1:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(W == 19) != 0 {
		goto hk
	}
	kC = bK
hl:
	kD = kC
	goto b2
hk:
	m.StepsLeft = b - 1
	wq = Fn6071(m, bJ)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		e = q
		f = bJ
		g = bK
		h = aK
		i = by
		j = V
		k = Q
		l = J
		n = X
		o = K
		p = 19
		goto a
	}
	kC = wq
	goto hl
b3:
	*(*int32)(unsafe.Add(a, uint32(q)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(q)+356)) = bJ
	bO = q
	bP = K
	bQ = 0
	goto e
b5:
	kE = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aQ = base.B2i32(kE == 0)
	aR = kE
	goto b6
b7:
	if aQ != 0 {
		bN = V
		goto A
	}
	wv = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if uint32(R) < uint32(wv) {
		bN = V
		goto A
	}
	ww = *(*int32)(unsafe.Add(a, uint32(J)))
	dv = V - ww
	goto b8
b9:
	gL = 0
	wy = m.G1
	if wy == 2 {
		goto hm
	}
	as = aR
	dw = dv
	gM = R
	kF = gL
	gN = gL
hn:
	wI = m.G1
	if wI == 2 {
		goto ho
	}
	dx = gL
hp:
	wP = m.G1
	if wP == 0 {
		goto hq
	}
	dz = gM
	dA = kF
hr:
	wR = m.G1
	kG = 0
	if base.B2i32(wR == kG)|base.B2i32(dx == kG) != 0 {
		goto hs
	}
	dB = dw
ht:
	wU = m.G1
	if wU == 0 {
		goto hu
	}
	dC = dB
	gP = dz
	dD = gN
hv:
	wY = m.G1
	if base.B2i32(wY == 0)|base.B2i32(dx == 1) != 0 {
		goto hw
	}
	dE = gP
hx:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(dx == 2) != 0 {
		goto hy
	}
hz:
	kJ = dE
hA:
	w3 = m.G1
	if w3 == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	xd = m.G1
	if xd == 1 {
		e = q
		f = ar
		g = R
		h = aQ
		i = aR
		j = dv
		k = Q
		l = J
		n = X
		o = K
		p = 20
		goto a
	}
	dF = kK
	goto ca
hm:
	wz = m.G2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wB - 20
	wC = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(wC)))
	wD = *(*int32)(unsafe.Add(a, uint32(bL)))
	wE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	wF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	wG = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	wH = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	as = wD
	dw = wH
	gM = wE
	kF = wF
	gN = wG
	goto hn
s:
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = gT
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 + 4
	w9 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = as
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = gS
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + 20
	kK = 0
	goto V
ho:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 4
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	dx = wO
	goto hp
hq:
	wQ = m.G0
	dy = wQ - 16
	m.G0 = dy
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = gM
	dz = dy + 12
	dA = dy
	goto hr
hs:
	m.StepsLeft = b - 1
	wS = Fn7617(m, as, dw, dz)
	a = m.M
	b = m.StepsLeft
	wT = m.G1
	if wT == 1 {
		gQ = dw
		gR = dz
		gS = gN
		gT = 0
		goto s
	}
	dB = wS
	goto ht
hu:
	if dB == 0 {
		goto hC
	}
	kH = as + 16
	wV = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if wW&32 != 0 {
		goto hD
	}
	gO = kH
hE:
	dC = dB - gO
	gP = gO
	dD = wV
	goto hv
hC:
	kJ = 2
	goto hA
hD:
	wX = *(*int32)(unsafe.Add(a, uint32(kH)))
	gO = wX
	goto hE
hw:
	m.StepsLeft = b - 1
	wZ = Fn7616(m, as, dC, dD)
	a = m.M
	b = m.StepsLeft
	kI = 1
	w0 = m.G1
	if w0 == kI {
		gQ = dC
		gR = gP
		gS = dD
		gT = kI
		goto s
	}
	dE = wZ
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn7602(m, dE, as)
	a = m.M
	b = m.StepsLeft
	w2 = m.G1
	if w2 == 1 {
		gQ = dC
		gR = dE
		gS = dD
		gT = 2
		goto s
	}
	goto hz
hB:
	m.G0 = dA + 16
	kK = kJ
	goto V
cb:
	xf = *(*int32)(unsafe.Add(a, uint32(q)))
	dG = xf + R
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	xg = *(*int32)(unsafe.Add(a, uint32(q)+32))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+4))
	if uint32(xh) <= uint32(dG) {
		gZ = dG
		g0 = dF
		goto cg
	}
	g3 = dG
	dM = dF
	goto B
cc:
	gU = 0
	xj = m.G1
	if xj == 2 {
		goto hF
	}
	dI = bN
	gV = R
	kL = gU
	kM = gU
hG:
	xs = m.G1
	if xs == 2 {
		goto hH
	}
	kN = gU
hI:
	xz = m.G1
	if xz == 0 {
		goto hJ
	}
	gW = kL
	gX = kM
hK:
	xC = m.G1
	kO = 0
	if base.B2i32(xC == kO)|base.B2i32(kN == kO) != 0 {
		goto hL
	}
	kP = dI
hM:
	xF = m.G1
	if xF == 0 {
		goto hN
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	xP = m.G1
	if xP == 1 {
		e = q
		f = ar
		g = R
		h = aQ
		i = aR
		j = bN
		k = Q
		l = J
		n = X
		o = K
		p = 21
		goto a
	}
	gY = kQ
	goto cd
hF:
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm - 16
	xn = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(xn)))
	xo = *(*int32)(unsafe.Add(a, uint32(dH)))
	xp = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	xq = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	xr = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dI = xo
	gV = xp
	kL = xr
	kM = xq
	goto hG
hO:
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = 0
	xI = m.G2
	xJ = m.G2
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = xK + 4
	xL = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = gW
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO + 16
	kQ = 0
	goto W
hH:
	xt = m.G2
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xv - 4
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	kN = xy
	goto hI
hJ:
	xA = *(*int32)(unsafe.Add(a, _consts[0]))
	xB = *(*int32)(unsafe.Add(a, _consts[6]))
	gW = xB
	gX = xA
	goto hK
hL:
	m.StepsLeft = b - 1
	xD = Fn7521(m, gW, dI, gV, gX)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		goto hO
	}
	kP = xD
	goto hM
hN:
	kQ = kP
	goto W
ce:
	xR = *(*int32)(unsafe.Add(a, uint32(q)))
	dK = xR + R
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	xS = *(*int32)(unsafe.Add(a, uint32(q)+32))
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+4))
	if uint32(dK) < uint32(xT) {
		g3 = dK
		dM = gY
		goto B
	}
	kR = dK
	goto cf
ch:
	kS = 0
	xV = m.G1
	if xV == 2 {
		goto hP
	}
	A = q
	kU = kS
hQ:
	x2 = m.G1
	if x2 == 2 {
		goto hR
	}
	kV = kS
hS:
	x9 = m.G1
	if x9 == 0 {
		goto hT
	}
	g1 = kU
hU:
	yb = m.G1
	kX = 0
	if base.B2i32(yb == kX)|base.B2i32(kV == kX) != 0 {
		goto hV
	}
hW:
	yd = m.G1
	if yd == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	yp = m.G1
	if yp == 1 {
		e = q
		f = ar
		g = gZ
		h = aQ
		i = aR
		j = g0
		k = Q
		l = J
		n = X
		o = K
		p = 22
		goto a
	}
	goto ci
hP:
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY - 8
	xZ = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x0 = *(*int32)(unsafe.Add(a, uint32(kT)))
	x1 = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	A = x0
	kU = x1
	goto hQ
hY:
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = 0
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk + 4
	yl = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = A
	*(*int32)(unsafe.Add(a, uint32(kZ)+4)) = g1
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo + 8
	goto t
hR:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	kV = x8
	goto hS
hT:
	ya = *(*int32)(unsafe.Add(a, uint32(A)+48))
	kW = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if ya == kW+8 {
		goto hZ
	}
h0:
	g1 = kW
	goto hU
hZ:
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = 0
	goto h0
hV:
	m.StepsLeft = b - 1
	Fn1410(m, g1)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		goto hY
	}
	goto hW
hX:
	dL = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if base.B2i32(dL != A+8) != 0 {
		kY = *(*int32)(unsafe.Add(a, uint32(dL)+12))
		ye = *(*int32)(unsafe.Add(a, uint32(A)+36))
		*(*int32)(unsafe.Add(a, uint32(dL)+12)) = ye
		*(*int32)(unsafe.Add(a, uint32(A)+36)) = dL
		*(*int32)(unsafe.Add(a, uint32(A)+32)) = kY
		yf = *(*int32)(unsafe.Add(a, uint32(kY)))
		*(*int32)(unsafe.Add(a, uint32(A))) = yf
		goto t
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = g2
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = g2
	goto t
cj:
	m.StepsLeft = b - 1
	yr = Fn1522(m, q, ar, dM)
	a = m.M
	b = m.StepsLeft
	ys = m.G1
	if ys == 1 {
		e = q
		f = ar
		g = g3
		h = aQ
		i = aR
		j = dM
		k = Q
		l = J
		n = X
		o = K
		p = 23
		goto a
	}
	k0 = yr
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(bO)+364)) = 0
	goto cm
cn:
	m.G0 = bS + 16
	m.StepsLeft = b
	return bR
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, fk, fl, fm, fn, fo, Z, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, c, cM, C, x, a7, A, w, dx, dy, aL, aM, fA, fB, fC int32
	var fD, fE, fF, fG, e, fH, fI, ar, dz, bS, fJ, dA, fK, fL, fM, a8 int32
	var d, cN, fN, a9, fO, dB, dC, fP, fQ, dD, u, fR, fS, dE, fT, fU int32
	var cO, fV, dF, fW, ba, bT, as, bb, fX, fY, fZ, f0, dG, aN, f1, f2 int32
	var f3, dH, cP, cQ, cR, dI, cS, bU, U, f, f4, bc, dJ, f5, f6, az int32
	var f7, dK, f8, f9, dL, dM, aA, ga, bV, gb, dN, gc, gd, bW, ge, bX int32
	var gf, dO, cT, gg, gh, gi, v, gj, gk, dP, dQ, gl, bY, ak, gm, gn int32
	var gp, dR, gq, gr, gs, gt, dS, gu, dT, gv, bd, gw, dU, gx, gy, gz int32
	var gA, gB, bZ, gC, gD, b0, gE, gF, gG, cU, gH, gI, gJ, gK, gL, dV int32
	var dW, dX, b1, gM, gN, be, gO, gP, gQ, b2, b3, b4, gR, dY, bf, bg int32
	var b5, gS, gT, gU, cV, gV, gW, gX, gY, gZ, dZ, g0, g1, V, b6, g2 int32
	var g3, g4, g5, g6, g7, g8, d0, g9, ha, b7, d1, hb, hc, d2, b8, hd int32
	var d3, he, cW, cX, cY, hf, d4, hg, hh, d5, hi, hj, hk, hl, hm, hn int32
	var ho, hp, d6, hq, hr, hs, cZ, ht, c0, hu, c1, b9, ca, hv, cb, hw int32
	var hx, hy, d7, aO, aB, at, hz, hA, hB, cc, hC, aP, hD, hE, d8, cd int32
	var bh, bi, ce, hF, d9, hG, cf, aC, hH, hI, hJ, au, hK, hL, ea, eb int32
	var ec, hM, ed, ee, ef, c2, c3, c4, cg, c5, hN, c6, al, am, ch, an int32
	var av, hO, hP, c7, hQ, hR, eg, ag, hS, hT, eh, hU, ei, c8, ej, ek int32
	var el, em, en, eo, B, ep, ac, eq, er, bj, aD, aa, hV, es, et, ci int32
	var bk, ad, hW, hX, aQ, hY, eu, hZ, ev, h0, h1, ao, h2, aR, h3, h4 int32
	var h5, cj, h6, ew, h7, h8, c9, h9, ck, ex, da, cl, ia, ib, ic, ey int32
	var cm, id, bl, ie, ez, db, eA, eB, aS, aT, ig, eC, eD, ih, ii, eE int32
	var bm, dc, W, eF, ij, eG, ik, eH, il, im, in, dd, eI, cn, aw, aE int32
	var io, ip, eJ, eK, de, iq, ir, df, is, eL, eM, dg, bn, it, iu, iv int32
	var bo, iw, eN, ix, iy, iz, eO, co, bp, bq, br, bs, iA, eP, cp, eQ int32
	var eR, eS, eT, eU, aF, D, E, aG, F, G, ap, H, iB, eV, cq, aH int32
	var iC, iD, bt, iE, eW, iF, iG, iH, eX, dh, iI, iJ, eY, iK, iL, eZ int32
	var bu, bv, J, iM, iN, iO, iP, X, iQ, iR, iS, e0, iT, e1, iU, bw int32
	var ah, iV, e2, iW, iX, iY, iZ, i0, cr, i1, i2, cs, i3, i4, i5, di int32
	var i6, i7, i8, i9, ja, e3, e4, e5, ct, jb, jc, bx, jd, je, jf, e6 int32
	var by, bz, jg, jh, e7, e8, cu, ji, jj, jk, dj, jl, ax, dk, aU, aV int32
	var dl, aI, aW, aJ, dm, aX, aY, aZ, jm, jn, cv, bA, jo, jp, bB, a0 int32
	var cw, jq, e9, jr, js, jt, ju, jv, y, ai, L, N, aj, O, P, I int32
	var Q, ae, R, S, jw, cx, fa, fb, fc, fd, K, ay, jx, jy, jz, dn int32
	var jA, jB, fe, jC, ff, jD, bC, jE, fg, jF, jG, jH, jI, jJ, cy, jK int32
	var jL, cz, jM, jN, jO, do, jP, jQ, jR, jS, jT, fh, fi, fj, dp, jU int32
	var jV, cA, jW, jX, a1, a2, jY, dq, dr, jZ, bD, ds, cB, cC, cD, cE int32
	var cF, a3, dt, cG, cH, bE, j0, j1, cI, du, j2, j3, bF, bG, bH, bI int32
	var bJ, bK, bL, aK, a4, bM, bN, bO, j4, dv, j5, j6, j7, g, h, i int32
	var j, k, l, n, o, p, q, r, s, j8, j9, ka, kb, kc, kd, ab int32
	var ke, kf, kg int32
	var kh, af, Y, cJ, bP, cK, aq, bQ, dw, z, a5, T, cL, bR, t int64
	_, _, _, _, _, _ = gI, gK, i7, i9, jQ, jS
	a6 = 0
	fk = m.G1
	if fk == 2 {
		goto t
	}
	c = l0
	cM = l1
	C = l2
	x = l3
	a7 = l4
	A = l5
	w = l6
	dx = a6
	dy = a6
	aL = a6
	aM = a6
	af = 0
u:
	fA = m.G1
	if fA == 2 {
		goto v
	}
	e = a6
w:
	fH = m.G1
	if fH == 0 {
		goto x
	}
	a8 = a7
	d = dx
	cN = dy
y:
	fN = m.G1
	if fN == 0 {
		goto z
	}
	a9 = cM
A:
	fO = m.G1
	dB = 0
	if base.B2i32(fO == dB)|base.B2i32(e == dB) != 0 {
		goto B
	}
C:
	fQ = m.G1
	if fQ == 0 {
		goto D
	}
	u = a9
E:
	fR = m.G1
	if fR == 0 {
		goto F
	}
	cO = a8
G:
	fV = m.G1
	if fV == 0 {
		goto H
	}
	cS = cO
	bU = cN
	U = aL
	f = aM
I:
	f4 = m.G1
	if f4 == 0 {
		goto J
	}
K:
	bc = cS
	dJ = bU
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = m.G1
	if f5 == 0 {
		goto M
	}
	az = dJ
N:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
P:
	f9 = m.G1
	if f9 == 0 {
		goto Q
	}
	dL = bc
R:
	dM = dL
	aA = az
S:
	ga = m.G1
	if ga != 0 {
		goto T
	}
	bV = base.B2i32(C < 0)
U:
	gb = m.G1
	if gb == 0 {
		goto V
	}
	bW = bV
W:
	ge = m.G1
	if ge == 0 {
		goto X
	}
	bX = bW
Y:
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	cT = bX
	Y = af
aa:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 2) != 0 {
		goto ab
	}
	v = cT
ac:
	gj = m.G1
	if gj == 0 {
		goto ad
	}
	bY = C
	ak = aA
ae:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(e == 3) != 0 {
		goto af
	}
	dR = bY
ag:
	gq = m.G1
	if gq == 0 {
		goto ah
	}
	bd = dR
ai:
	gw = m.G1
	if bd != 0 {
		goto aj
	}
	dU = 1
ak:
	if dU != 0 {
		goto al
	}
am:
	gA = m.G1
	if gA == 0 {
		goto an
	}
	bZ = bd
ao:
	gC = m.G1
	if gC == 0 {
		goto ap
	}
	b0 = bZ
aq:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 5) != 0 {
		goto ar
	}
	cU = ak
as:
	gH = m.G1
	if gH == 0 {
		goto at
	}
	dW = b0
au:
	dX = dW
	b1 = cU
av:
	gM = m.G1
	if gM == 0 {
		goto aw
	}
	be = dX
ax:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 6) != 0 {
		goto ay
	}
az:
	gQ = m.G1
	if gQ == 0 {
		aO = be
		aB = v
		at = b1
		aq = Y
		goto d
	}
	b2 = be
	b3 = v
	b4 = b1
	cJ = Y
k:
	gR = m.G1
	if gR == 0 {
		goto aA
	}
	bf = b2
	bg = b3
	b5 = b4
	bP = cJ
aB:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 7) != 0 {
		goto aC
	}
aD:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 8) != 0 {
		goto aE
	}
	c0 = b5
aF:
	hu = m.G1
	if hu == 0 {
		bF = c
		bG = u
		bH = bf
		bI = x
		bJ = bg
		bK = A
		bL = w
		aK = d
		a4 = c0
		bM = U
		bN = e
		bO = f
		bR = bP
		goto e
	}
	c1 = bf
	b9 = bg
	ca = c0
	cK = bP
l:
	hv = m.G1
	if hv != 0 {
		goto aG
	}
	cb = d + 32
aH:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
	d7 = cb
aJ:
	aO = d7
	aB = b9
	at = ca
	aq = cK
d:
	hz = m.G1
	if hz == 0 {
		goto aK
	}
	cc = aO
aL:
	hC = m.G1
	if hC == 0 {
		goto aM
	}
	cd = cc
	bh = aB
	bi = at
	ce = U
aN:
	hF = m.G1
	if hF == 0 {
		goto aO
	}
	cf = cd
	aC = ce
	bQ = aq
aP:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 10) != 0 {
		goto aQ
	}
	au = cf
aR:
	hK = m.G1
	if hK == 0 {
		goto aS
	}
	ed = u
	ee = x
	ef = bi
aT:
	c2 = ed
	c3 = au
	c4 = ee
	cg = ef
	c5 = aC
	dw = bQ
m:
	hN = m.G1
	if hN == 0 {
		goto aU
	}
aV:
	c6 = c2
	al = c3
	am = c4
	ch = bh
	an = cg
	av = c5
	z = dw
n:
	hO = m.G1
	if hO == 0 {
		goto aW
	}
	c7 = c6
aX:
	hQ = m.G1
	if hQ == 0 {
		goto aY
	}
	el = c7
	em = al
	en = ch
	eo = an
	B = av
aZ:
	ep = el
	ac = em
	eq = am
	er = en
	bj = A
	aD = w
	aa = eo
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = m.G1
	if hV == 0 {
		goto a1
	}
	ci = ep
	bk = eq
	ad = er
a2:
	hW = m.G1
	if hW == 0 {
		goto a3
	}
	aQ = ci
a4:
	hY = m.G1
	if aQ != 0 {
		goto a5
	}
	eu = 1
a6:
	if eu != 0 {
		goto a7
	}
	bm = aQ
	dc = bk
	W = ad
	eF = bj
a8:
	ij = m.G1
	if ij == 0 {
		goto a9
	}
	cn = dc
	aw = eF
	aE = aD
ba:
	io = m.G1
	if io == 0 {
		goto bb
	}
	de = cn
bc:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 13) != 0 {
		goto bd
	}
be:
	df = de
bf:
	is = m.G1
	if is == 0 {
		goto bg
	}
	dg = bm
	bn = df
bh:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(e == 14) != 0 {
		goto bi
	}
	bo = dg
bj:
	iw = m.G1
	if bo != 0 {
		goto bk
	}
	eN = 1
bl:
	if eN == 0 {
		co = bo
		bp = bn
		bq = W
		br = aw
		bs = aE
		goto g
	}
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 15) != 0 {
		goto bm
	}
	eO = bo
bn:
	co = eO
	bp = bn
	bq = W
	br = aw
	bs = aE
g:
	iA = m.G1
	if iA == 0 {
		goto bo
	}
	eS = co
	eT = ac
	eU = aa
bp:
	aF = eS
	D = eT
	E = bp
	aG = bq
	F = br
	G = bs
	ap = eU
	H = B
c:
	iB = m.G1
	if iB == 0 {
		goto bq
	}
	cq = aF
	aH = aG
br:
	iC = m.G1
	if iC == 0 {
		goto bs
	}
	bt = cq
bt:
	iE = m.G1
	if bt != 0 {
		goto bu
	}
	eW = 1
bv:
	if eW != 0 {
		goto bw
	}
	dh = bt
bx:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 17) != 0 {
		goto by
	}
bz:
	eY = dh
bA:
	iK = m.G1
	if iK == 0 {
		goto bB
	}
	bu = eY
	bv = aH
	J = ap
bC:
	iM = m.G1
	if iM == 0 {
		goto bD
	}
bE:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 18) != 0 {
		goto bF
	}
bG:
	iP = m.G1
	if iP == 0 {
		goto bH
	}
	bw = bu
	ah = bv
bI:
	iV = m.G1
	if bw != 0 {
		goto bJ
	}
	e2 = 1
bK:
	if e2 != 0 {
		goto bL
	}
bM:
	iZ = m.G1
	if iZ == 0 {
		goto bN
	}
	cr = bw
bO:
	i1 = m.G1
	if i1 == 0 {
		goto bP
	}
	cs = cr
bQ:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(e == 20) != 0 {
		goto bR
	}
	di = H
bS:
	i6 = m.G1
	if i6 == 0 {
		goto bT
	}
	e4 = cs
bU:
	e5 = e4
	ct = di
bV:
	jb = m.G1
	if jb == 0 {
		goto bW
	}
	bx = e5
bX:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(e == 21) != 0 {
		goto bY
	}
bZ:
	jf = m.G1
	if jf == 0 {
		y = c
		ai = bx
		L = D
		N = E
		aj = ah
		O = F
		P = G
		I = d
		Q = J
		ae = ct
		R = e
		S = f
		T = z
		goto b
	}
	e6 = bx
	by = ah
	bz = ct
b0:
	jg = m.G1
	if jg == 0 {
		goto b1
	}
b2:
	jh = m.G1
	if jh|J == 0 {
		goto b3
	}
	cu = e6
b4:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(e == 22) != 0 {
		goto b5
	}
b6:
	jk = m.G1
	if jk == 0 {
		y = c
		ai = cu
		L = D
		N = E
		aj = by
		O = F
		P = G
		I = d
		Q = J
		ae = bz
		R = e
		S = f
		T = z
		goto b
	}
	dj = cu
b7:
	jl = m.G1
	if jl == 0 {
		goto b8
	}
	ax = c
	dk = dj
	aU = D
	aV = E
	dl = by
	aI = F
	aW = G
	aJ = d
	dm = J
	aX = bz
	aY = e
	aZ = f
	a5 = z
o:
	jm = m.G1
	if jm == 0 {
		goto b9
	}
	bB = dk
	a0 = dl
	cw = dm
ca:
	jq = m.G1
	if bB != 0 {
		goto cb
	}
	e9 = 1
cc:
	if e9 != 0 {
		goto cd
	}
ce:
	ju = m.G1
	if ju == 0 {
		goto cf
	}
cg:
	y = ax
	ai = bB
	L = aU
	N = aV
	aj = a0
	O = aI
	P = aW
	I = aJ
	Q = cw
	ae = aX
	R = aY
	S = aZ
	T = a5
b:
	jw = m.G1
	if jw == 0 {
		goto ch
	}
	fb = ai
	fc = aj
ci:
	fd = fb
	K = fc
	ay = ae
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if jx == 0 {
		goto ck
	}
	dn = fd
cl:
	jA = m.G1
	if jA == 0 {
		goto cm
	}
	bC = dn
cn:
	jE = m.G1
	if bC != 0 {
		goto co
	}
	fg = 1
cp:
	if fg != 0 {
		goto cq
	}
cr:
	jI = m.G1
	if jI == 0 {
		goto cs
	}
	cy = bC
ct:
	jK = m.G1
	if jK == 0 {
		goto cu
	}
	cz = cy
cv:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(R == 25) != 0 {
		goto cw
	}
	do = ay
cx:
	jP = m.G1
	if jP == 0 {
		goto cy
	}
	fi = cz
cz:
	fj = fi
	dp = do
cA:
	jU = m.G1
	if jU == 0 {
		goto cB
	}
	cA = fj
cC:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(R == 26) != 0 {
		goto cD
	}
cE:
	a1 = cA
	a2 = dp
h:
	jY = m.G1
	if jY == 0 {
		goto cF
	}
	dr = K
cG:
	jZ = m.G1
	if jZ == 0 {
		bF = y
		bG = a1
		bH = L
		bI = N
		bJ = dr
		bK = O
		bL = P
		aK = I
		a4 = Q
		bM = a2
		bN = R
		bO = S
		bR = T
		goto e
	}
	bD = y
	ds = a1
	cB = L
	cC = N
	cD = dr
	cE = O
	cF = P
	a3 = I
	dt = Q
	cG = a2
	cH = R
	bE = S
	cL = T
p:
	j0 = m.G1
	if j0 == 0 {
		goto cH
	}
	cI = ds
	du = dt
cI:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(cH == 27) != 0 {
		goto cJ
	}
cK:
	bF = bD
	bG = cI
	bH = cB
	bI = cC
	bJ = cD
	bK = cE
	bL = cF
	aK = a3
	a4 = du
	bM = cG
	bN = cH
	bO = bE
	bR = cL
e:
	j4 = m.G1
	if j4 != 0 {
		goto cL
	}
	dv = aK + 32
cM:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(bN == 28) != 0 {
		goto cN
	}
cO:
	j7 = m.G1
	if j7 == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 52
	fo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	fq = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	kh = *(*int64)(unsafe.Add(a, uint32(Z)+40))
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	fz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c = fp
	cM = fz
	C = fq
	x = fr
	a7 = fs
	A = ft
	w = fu
	dx = fv
	dy = fw
	aL = fx
	aM = fy
	af = kh
	goto u
a:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = s
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = r
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 52
	m.StepsLeft = b
	return 0
v:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	e = fG
	goto w
x:
	fI = m.G0
	ar = fI - 336
	m.G0 = ar
	dz = ar + 32
	bS = 0
	base.MemoryFill(m, dz|4, bS, int32(128))
	base.MemoryFill(m, ar+236, bS, int32(100))
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = c
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(ar)+196)) = fJ
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = dz
	dA = base.B2i32(a7 == bS)
	if dA == bS {
		goto cQ
	}
cR:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	a8 = base.B2i32(fM == 0)
	d = ar
	cN = dA
	goto y
cQ:
	*(*int32)(unsafe.Add(a, uint32(ar)+292)) = a7
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+153)))
	fL = fK & 3
	*(*uint8)(unsafe.Add(a, uint32(ar)+273)) = uint8(fL)
	goto cR
z:
	if a8 != 0 {
		u = cM
		goto E
	}
	a9 = d + 32
	goto A
B:
	dC = 0
	m.StepsLeft = b - 1
	Fn1719(m, a9, 16779118, dC)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		g = c
		h = a9
		i = C
		j = x
		k = a8
		l = A
		n = w
		o = d
		p = cN
		q = aL
		r = aM
		t = af
		s = dC
		goto a
	}
	goto C
D:
	dD = 7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dD
	bF = c
	bG = a9
	bH = C
	bI = x
	bJ = a8
	bK = A
	bL = w
	aK = d
	a4 = dD
	bM = aL
	bN = e
	bO = aM
	bR = af
	goto e
F:
	if x&1 != 0 {
		goto cS
	}
cT:
	*(*uint8)(unsafe.Add(a, uint32(d)+54)) = uint8(x)
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	cO = fU
	goto G
cS:
	fS = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(fS)
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+53)) = uint8(dE)
	fT = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = fT + dE
	goto cT
H:
	if cO != 0 {
		cQ = aL
		cR = aM
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dF <= 0 {
		cQ = aL
		cR = aM
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = 0
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = fW + ba<<4
	as = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if as == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = fX
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if fY == 0 {
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	if as != fZ {
		goto cV
	}
cW:
	dG = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if dG == 0 {
		goto i
	}
	aN = dG
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if f1 == as {
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if f2 != 1 {
		goto r
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	if f3 != 1 {
		bD = c
		ds = u
		cB = C
		cC = x
		cD = aN
		cE = A
		cF = w
		a3 = d
		dt = as
		cG = ba
		cH = e
		bE = bT
		cL = af
		goto p
	}
r:
	dH = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if dH != 0 {
		aN = dH
		goto cX
	}
i:
	cP = ba + 1
	if dF != cP {
		ba = cP
		goto cU
	}
	cQ = cP
	cR = bT
q:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+436))
	cS = dI
	bU = base.B2i32(dI == 0)
	U = cQ
	f = cR
	goto I
cV:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+24)))
	if f0&64 != 0 {
		bD = c
		ds = u
		cB = C
		cC = x
		cD = bb
		cE = A
		cF = w
		a3 = d
		dt = as
		cG = ba
		cH = e
		bE = bT
		cL = af
		goto p
	}
	goto cW
J:
	if bU != 0 {
		dM = cS
		aA = bU
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	goto K
M:
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	az = f6
	goto N
O:
	m.StepsLeft = b - 1
	Fn1755(m, bc)
	a = m.M
	b = m.StepsLeft
	dK = 1
	f8 = m.G1
	if f8 == dK {
		g = c
		h = u
		i = C
		j = x
		k = bc
		l = A
		n = w
		o = d
		p = az
		q = U
		r = f
		t = af
		s = dK
		goto a
	}
	goto P
Q:
	if az != 0 {
		bc = az
		dJ = az
		goto L
	}
	dL = az
	goto R
T:
	bV = dM
	goto U
V:
	if bV != 0 {
		c1 = C
		b9 = bV
		ca = aA
		cK = af
		goto l
	}
	if C != 0 {
		goto cY
	}
cZ:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bW = base.B2i32(gd < C)
	goto W
cY:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(u+C-1))))
	gc = base.B2i32(dN == 0)
	if dN == 0 {
		c1 = C
		b9 = gc
		ca = aA
		cK = af
		goto l
	}
	goto cZ
X:
	if bW != 0 {
		bf = C
		bg = bW
		b5 = aA
		bP = af
		goto aB
	}
	bX = base.B2i32(u == 0)
	goto Y
Z:
	if bX != 0 {
		b2 = C
		b3 = bX
		b4 = aA
		cJ = af
		goto k
	}
	dO = C + 1
	cT = dO
	Y = base.I64_extend_i32_u(dO)
	goto aa
ab:
	m.StepsLeft = b - 1
	gh = Fn1678(m, c, Y)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		g = c
		h = u
		i = C
		j = x
		k = cT
		l = A
		n = w
		o = d
		p = aA
		q = U
		r = f
		t = Y
		s = 2
		goto a
	}
	v = gh
	goto ac
ad:
	gk = base.B2i32(v == 0)
	if v == 0 {
		b2 = C
		b3 = v
		b4 = gk
		cJ = Y
		goto k
	}
	dP = 0
	dQ = base.B2i32(C == dP)
	if dQ == dP {
		goto c0
	}
c1:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(C+v))) = uint8(gl)
	bY = d + 32
	ak = dQ
	goto ae
c0:
	base.MemoryCopy(m, v, u, C)
	goto c1
af:
	m.StepsLeft = b - 1
	gn = Fn1870(m, bY, v)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = c
		h = u
		i = bY
		j = x
		k = v
		l = A
		n = w
		o = d
		p = ak
		q = U
		r = f
		t = Y
		s = 3
		goto a
	}
	dR = gn
	goto ag
ah:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = gr - v + u
	gs = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(gs) <= uint32(v) {
		goto c2
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(gt) <= uint32(v) {
		goto c3
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(v) < uint32(gu)) {
		dT = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(v))) = dT
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = v
		aO = dT
		aB = v
		at = ak
		aq = Y
		goto d
	}
c2:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bd = base.B2i32(gv == 0)
	goto ai
c3:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(v))) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = v
	aO = dS
	aB = v
	at = ak
	aq = Y
	goto d
aj:
	dU = gw
	goto ak
al:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 4) != 0 {
		goto c4
	}
c5:
	gz = m.G1
	if gz == 0 {
		aO = bd
		aB = v
		at = ak
		aq = Y
		goto d
	}
	goto am
c4:
	m.StepsLeft = b - 1
	Fn1657(m, c, v)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = c
		h = u
		i = bd
		j = x
		k = v
		l = A
		n = w
		o = d
		p = ak
		q = U
		r = f
		t = Y
		s = 4
		goto a
	}
	goto c5
an:
	gB = *(*int32)(unsafe.Add(a, _consts[7]))
	bZ = base.B2i32(gB == 0)
	goto ao
ap:
	if bZ != 0 {
		dX = bZ
		b1 = ak
		goto av
	}
	gD = *(*int32)(unsafe.Add(a, _consts[8]))
	b0 = gD
	goto aq
ar:
	m.StepsLeft = b - 1
	gF = m.T0[b0].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = c
		h = u
		i = b0
		j = x
		k = v
		l = A
		n = w
		o = d
		p = ak
		q = U
		r = f
		t = Y
		s = 5
		goto a
	}
	cU = gF
	goto as
at:
	gI = 18698088
	gJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = gJ - cU
	gK = 18698124
	gL = *(*int32)(unsafe.Add(a, _consts[10]))
	dV = gL - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = dV
	dW = dV
	goto au
aw:
	gN = *(*int32)(unsafe.Add(a, _consts[11]))
	be = gN
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		g = c
		h = u
		i = be
		j = x
		k = v
		l = A
		n = w
		o = d
		p = b1
		q = U
		r = f
		t = Y
		s = 6
		goto a
	}
	goto az
aA:
	dY = u + b2
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = dY
	aO = dY
	aB = b3
	at = b4
	aq = cJ
	goto d
aC:
	m.StepsLeft = b - 1
	Fn1731(m, c, 18, 16858613, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		g = c
		h = u
		i = bf
		j = x
		k = bg
		l = A
		n = w
		o = d
		p = b5
		q = U
		r = f
		t = bP
		s = 7
		goto a
	}
	goto aD
aE:
	cV = 0
	gV = m.G1
	if gV == 2 {
		goto c6
	}
	V = c
	b6 = 18
c7:
	g2 = m.G1
	if g2 == 2 {
		goto c8
	}
	d0 = cV
c9:
	g9 = m.G1
	if g9 == 0 {
		goto da
	}
	b7 = cV
	d1 = cV
db:
	hb = m.G1
	if hb == 0 {
		goto dc
	}
	cY = b6
dd:
	hf = m.G1
	d4 = 0
	if base.B2i32(hf == d4)|base.B2i32(d0 == d4) != 0 {
		goto de
	}
df:
	hh = m.G1
	if hh == 0 {
		goto dg
	}
	d5 = cY
dh:
	hi = m.G1
	if hi == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ht = m.G1
	if ht == 1 {
		g = c
		h = u
		i = bf
		j = x
		k = bg
		l = A
		n = w
		o = d
		p = b5
		q = U
		r = f
		t = bP
		s = 8
		goto a
	}
	c0 = cZ
	goto aF
c6:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	V = g0
	b6 = g1
	goto c7
dj:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = V
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = cY
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 8
	cZ = 0
	goto j
c8:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	d0 = g8
	goto c9
da:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(V)+83)))
	b7 = ha
	d1 = base.B2i32(b6 == 3082)
	goto db
dc:
	if d1|b7&255 == 0 {
		d5 = b6
		goto dh
	}
	hc = base.B2i32(b7&255 == 0)
	if b7&255 == 0 {
		cX = hc
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(V)+220))
	if d2 != 0 {
		cX = d2
		goto s
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+320)) = b8
	*(*uint8)(unsafe.Add(a, uint32(V)+83)) = uint8(b8)
	hd = *(*int32)(unsafe.Add(a, uint32(V)+328))
	d3 = hd - 1
	*(*int32)(unsafe.Add(a, uint32(V)+328)) = d3
	if d3 == b8 {
		goto dk
	}
	cW = b8
dl:
	*(*uint16)(unsafe.Add(a, uint32(V)+332)) = uint16(cW)
	cX = cW
s:
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = 7
	cY = cX
	goto dd
dk:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(V)+334)))
	cW = he
	goto dl
de:
	m.StepsLeft = b - 1
	Fn1726(m, V, 7)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto dj
	}
	goto df
dg:
	cZ = 7
	goto j
di:
	hj = *(*int32)(unsafe.Add(a, uint32(V)+72))
	cZ = d5 & hj
	goto j
aG:
	cb = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	hx = Fn1870(m, cb, u)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		g = c
		h = u
		i = cb
		j = x
		k = b9
		l = A
		n = w
		o = d
		p = ca
		q = U
		r = f
		t = cK
		s = 9
		goto a
	}
	d7 = hx
	goto aJ
aK:
	if w != 0 {
		goto dm
	}
dn:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	cc = hB
	goto aL
dm:
	hA = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(w))) = hA
	goto dn
aM:
	if cc != 0 {
		c6 = u
		al = cc
		am = x
		ch = aB
		an = at
		av = U
		z = aq
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hD = base.B2i32(aP == 0)
	if aP == 0 {
		c6 = u
		al = hD
		am = x
		ch = aP
		an = at
		av = U
		z = aq
		goto n
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*uint8)(unsafe.Add(a, uint32(aP)+150)) = uint8(x)
	d8 = 0
	if d8 <= base.I32_extend8_s(x) {
		goto do
	}
dp:
	cd = base.B2i32(u == 0)
	bh = aP
	bi = d8
	ce = hE
	goto aN
do:
	*(*int64)(unsafe.Add(a, uint32(aP)+220)) = 0
	goto dp
aO:
	if cd != 0 {
		c2 = u
		c3 = cd
		c4 = x
		cg = bi
		c5 = ce
		dw = aq
		goto m
	}
	d9 = ce - u
	hG = *(*int32)(unsafe.Add(a, uint32(bh)))
	cf = hG
	aC = d9
	bQ = base.I64_extend_i32_s(d9) + 1
	goto aP
aQ:
	m.StepsLeft = b - 1
	hI = Fn1678(m, cf, bQ)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		g = c
		h = u
		i = cf
		j = x
		k = bh
		l = A
		n = w
		o = d
		p = bi
		q = aC
		r = f
		t = bQ
		s = 10
		goto a
	}
	au = hI
	goto aR
aS:
	hL = base.B2i32(au == 0)
	if au == 0 {
		c2 = u
		c3 = au
		c4 = hL
		cg = bi
		c5 = aC
		dw = bQ
		goto m
	}
	ea = 0
	eb = base.B2i32(aC == ea)
	if eb == ea {
		goto dq
	}
dr:
	ec = au + aC
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(hM)
	ed = ec
	ee = eb
	ef = au
	goto aT
dq:
	base.MemoryCopy(m, au, u, aC)
	goto dr
aU:
	*(*int32)(unsafe.Add(a, uint32(bh)+200)) = cg
	goto aV
aW:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	c7 = base.B2i32(hP == 0)
	goto aX
aY:
	if c7 == 0 {
		goto ds
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hS = base.B2i32(ag == 0)
	if ag == 0 {
		ax = c
		dk = hS
		aU = al
		aV = am
		dl = ag
		aI = A
		aW = w
		aJ = d
		dm = an
		aX = av
		aY = e
		aZ = f
		a5 = z
		goto o
	}
	hT = base.B2i32(ag == 101)
	if ag == 101 {
		ax = c
		dk = hT
		aU = al
		aV = am
		dl = ag
		aI = A
		aW = w
		aJ = d
		dm = an
		aX = av
		aY = e
		aZ = f
		a5 = z
		goto o
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	hU = base.B2i32(eh&1 == 0)
	if eh&1 == 0 {
		aF = hU
		D = al
		E = am
		aG = ag
		F = A
		G = w
		ap = an
		H = av
		goto c
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if ei != 0 {
		aF = ei
		D = al
		E = am
		aG = ag
		F = A
		G = w
		ap = an
		H = av
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	ek = base.B2i32(ej <= 0)
	if ej <= 0 {
		aF = ek
		D = al
		E = am
		aG = ag
		F = A
		G = w
		ap = an
		H = c8
		goto c
	}
	el = ek
	em = 0
	en = ag
	eo = 12
	B = c8
	goto aZ
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+59)))
	eg = hR & 65279
	*(*uint16)(unsafe.Add(a, uint32(d)+59)) = uint16(eg)
	aF = eg
	D = al
	E = am
	aG = ch
	F = A
	G = w
	ap = an
	H = av
	goto c
a1:
	es = *(*int32)(unsafe.Add(a, uint32(B)+16))
	et = *(*int32)(unsafe.Add(a, uint32(aa+es-8)))
	ci = base.B2i32(et == 0)
	bk = es
	ad = et
	goto a2
a3:
	if ci != 0 {
		co = ci
		bp = bk
		bq = ad
		br = bj
		bs = aD
		goto g
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	aQ = hX
	goto a4
a5:
	eu = hY
	goto a6
a7:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(e == 11) != 0 {
		goto dt
	}
	ao = bk
du:
	h2 = m.G1
	if h2 != 0 {
		goto dv
	}
	aR = base.B2i32(ao == 0)
dw:
	h3 = m.G1
	if h3 == 0 {
		goto dx
	}
	cj = aQ
dy:
	h6 = m.G1
	if h6 == 0 {
		goto dz
	}
	da = cj
	cl = ad
dA:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(e == 12) != 0 {
		goto dB
	}
dC:
	ic = m.G1
	if ic == 0 {
		goto dD
	}
	eA = da
	eB = cl
dE:
	aS = eA
	aT = eB
f:
	ig = m.G1
	if ig == 0 {
		goto dF
	}
	eC = aS
	eD = aT
dG:
	ih = m.G1
	if ih != 0 {
		goto dH
	}
	ii = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eE = ii
dI:
	bm = eC
	dc = eE
	W = eD
	eF = aR
	goto a8
dt:
	ev = 0
	m.StepsLeft = b - 1
	h0 = Fn1739(m, ad, ev, ev)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		g = c
		h = aQ
		i = ac
		j = bk
		k = ad
		l = bj
		n = aD
		o = d
		p = aa
		q = B
		r = f
		t = z
		s = 11
		goto a
	}
	ao = h0
	goto du
dv:
	aR = bj
	goto dw
dx:
	if aR != 0 {
		eC = aQ
		eD = ad
		goto dG
	}
	if ao != 7 {
		goto dJ
	}
dK:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+83)))
	cj = h5
	goto dy
dJ:
	h4 = base.B2i32(ao != 3082)
	if ao != 3082 {
		aF = h4
		D = ac
		E = ao
		aG = ad
		F = aR
		G = aD
		ap = aa
		H = B
		goto c
	}
	goto dK
dz:
	if cj != 0 {
		aS = cj
		aT = ad
		goto f
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(B)+84)))
	if ew != 0 {
		aS = ew
		aT = ad
		goto f
	}
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+83)) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(B)+220))
	if 0 < h8 {
		goto dL
	}
dM:
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+332)) = uint16(c9)
	h9 = *(*int32)(unsafe.Add(a, uint32(B)+328))
	*(*int32)(unsafe.Add(a, uint32(B)+328)) = h9 + 1
	ck = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ex = base.B2i32(ck == c9)
	if ck == c9 {
		aS = ex
		aT = ck
		goto f
	}
	da = ex
	cl = ck
	goto dA
dL:
	*(*int32)(unsafe.Add(a, uint32(B)+320)) = 1
	goto dM
dB:
	m.StepsLeft = b - 1
	Fn1719(m, cl, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		g = c
		h = da
		i = ac
		j = ao
		k = cl
		l = aR
		n = aD
		o = d
		p = aa
		q = B
		r = f
		t = z
		s = 12
		goto a
	}
	goto dC
dD:
	ey = *(*int32)(unsafe.Add(a, uint32(B)+288))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = 7
	cm = *(*int32)(unsafe.Add(a, uint32(ey)+164))
	id = base.B2i32(cm == 0)
	if cm == 0 {
		aS = id
		aT = cm
		goto f
	}
	bl = cm
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = 7
	ie = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	ez = ie + 1
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = ez
	db = *(*int32)(unsafe.Add(a, uint32(bl)+164))
	if db != 0 {
		bl = db
		goto dN
	}
	eA = ez
	eB = db
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	aF = aS
	D = ac
	E = ao
	aG = aT
	F = aR
	G = aD
	ap = aa
	H = B
	goto c
dH:
	eE = ao
	goto dI
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = ik
	eH = *(*int32)(unsafe.Add(a, uint32(dc+aa)))
	il = *(*int32)(unsafe.Add(a, uint32(eH)))
	im = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	in = *(*int32)(unsafe.Add(a, uint32(im)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(in+40)))
	eI = 16711935
	cn = eH
	aw = base.B2i32(il == base.I32_rotr(dd&eI, int32(8))|base.I32_rotr(dd, int32(24))&eI)
	aE = dd
	goto ba
bb:
	if aw != 0 {
		df = cn
		goto bf
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+78)))
	eJ = 0
	eK = base.B2i32(ip&1 == eJ)
	if eK == eJ {
		goto dO
	}
dP:
	de = eK
	goto bc
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 17
	goto dP
bd:
	m.StepsLeft = b - 1
	Fn1867(m, B, ac, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		g = c
		h = bm
		i = ac
		j = de
		k = W
		l = aw
		n = aE
		o = d
		p = aa
		q = B
		r = f
		t = z
		s = 13
		goto a
	}
	goto be
bg:
	if bm != 0 {
		co = bm
		bp = df
		bq = W
		br = aw
		bs = aE
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = eM
	dg = eL
	bn = eM
	goto bh
bi:
	m.StepsLeft = b - 1
	iu = Fn1753(m, W, 0)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		g = c
		h = dg
		i = ac
		j = bn
		k = W
		l = aw
		n = aE
		o = d
		p = aa
		q = B
		r = f
		t = z
		s = 14
		goto a
	}
	bo = iu
	goto bj
bk:
	eN = iw
	goto bl
bm:
	m.StepsLeft = b - 1
	iy = Fn1752(m, W, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		g = c
		h = bo
		i = ac
		j = bn
		k = W
		l = aw
		n = aE
		o = d
		p = aa
		q = B
		r = f
		t = z
		s = 15
		goto a
	}
	eO = iy
	goto bn
bo:
	eP = aa + 16
	cp = ac + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eR = base.B2i32(cp < eQ)
	if cp < eQ {
		ep = eR
		ac = cp
		eq = bp
		er = bq
		bj = br
		aD = bs
		aa = eP
		goto a0
	}
	eS = eR
	eT = cp
	eU = eP
	goto bp
bq:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = base.B2i32(eV == 0)
	aH = eV
	goto br
bs:
	if cq != 0 {
		eY = cq
		goto bA
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+151)))
	bt = base.B2i32(iD == 0)
	goto bt
bu:
	eW = iE
	goto bv
bw:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 16) != 0 {
		goto dQ
	}
	eX = bt
dR:
	dh = eX
	goto bx
dQ:
	m.StepsLeft = b - 1
	iG = Fn1717(m, aH)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		g = c
		h = bt
		i = D
		j = E
		k = aH
		l = F
		n = G
		o = d
		p = ap
		q = H
		r = f
		t = z
		s = 16
		goto a
	}
	eX = iG
	goto dR
by:
	m.StepsLeft = b - 1
	Fn1655(m, aH)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = c
		h = dh
		i = D
		j = E
		k = aH
		l = F
		n = G
		o = d
		p = ap
		q = H
		r = f
		t = z
		s = 17
		goto a
	}
	goto bz
bB:
	iL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bu = base.B2i32(eZ == 0)
	bv = eZ
	J = iL
	goto bC
bD:
	if bu != 0 {
		e6 = bu
		by = bv
		bz = H
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1731(m, c, J, 16819530, d)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		g = c
		h = bu
		i = D
		j = E
		k = bv
		l = F
		n = G
		o = d
		p = J
		q = H
		r = f
		t = z
		s = 18
		goto a
	}
	goto bG
bH:
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	iQ = base.B2i32(X == 0)
	if X == 0 {
		y = c
		ai = iQ
		L = D
		N = E
		aj = X
		O = F
		P = G
		I = d
		Q = J
		ae = H
		R = e
		S = f
		T = z
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(iR) <= uint32(X) {
		goto dS
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(iS) <= uint32(X) {
		goto dT
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(X) < uint32(iT)) {
		e1 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(X))) = e1
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = X
		y = c
		ai = e1
		L = D
		N = E
		aj = X
		O = F
		P = G
		I = d
		Q = J
		ae = H
		R = e
		S = f
		T = z
		goto b
	}
dS:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bw = base.B2i32(iU == 0)
	ah = X
	goto bI
dT:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(X))) = e0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = X
	y = c
	ai = e0
	L = D
	N = E
	aj = X
	O = F
	P = G
	I = d
	Q = J
	ae = H
	R = e
	S = f
	T = z
	goto b
bJ:
	e2 = iV
	goto bK
bL:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(e == 19) != 0 {
		goto dU
	}
dV:
	iY = m.G1
	if iY == 0 {
		y = c
		ai = bw
		L = D
		N = E
		aj = ah
		O = F
		P = G
		I = d
		Q = J
		ae = H
		R = e
		S = f
		T = z
		goto b
	}
	goto bM
dU:
	m.StepsLeft = b - 1
	Fn1657(m, c, ah)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		g = c
		h = bw
		i = D
		j = E
		k = ah
		l = F
		n = G
		o = d
		p = J
		q = H
		r = f
		t = z
		s = 19
		goto a
	}
	goto dV
bN:
	i0 = *(*int32)(unsafe.Add(a, _consts[7]))
	cr = base.B2i32(i0 == 0)
	goto bO
bP:
	if cr != 0 {
		e5 = cr
		ct = H
		goto bV
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[8]))
	cs = i2
	goto bQ
bR:
	m.StepsLeft = b - 1
	i4 = m.T0[cs].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		g = c
		h = cs
		i = D
		j = E
		k = ah
		l = F
		n = G
		o = d
		p = J
		q = H
		r = f
		t = z
		s = 20
		goto a
	}
	di = i4
	goto bS
bT:
	i7 = 18698088
	i8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = i8 - di
	i9 = 18698124
	ja = *(*int32)(unsafe.Add(a, _consts[10]))
	e3 = ja - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = e3
	e4 = e3
	goto bU
bW:
	jc = *(*int32)(unsafe.Add(a, _consts[11]))
	bx = jc
	goto bX
bY:
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		g = c
		h = bx
		i = D
		j = E
		k = ah
		l = F
		n = G
		o = d
		p = J
		q = ct
		r = f
		t = z
		s = 21
		goto a
	}
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	goto b2
b3:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	e8 = base.B2i32(e7 == 0)
	if e7 == 0 {
		dj = e8
		goto b7
	}
	cu = e8
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1726(m, c, J)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		g = c
		h = cu
		i = D
		j = E
		k = by
		l = F
		n = G
		o = d
		p = J
		q = bz
		r = f
		t = z
		s = 22
		goto a
	}
	goto b6
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	y = c
	ai = dj
	L = D
	N = E
	aj = by
	O = F
	P = G
	I = d
	Q = 0
	ae = bz
	R = e
	S = f
	T = z
	goto b
b9:
	jn = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	*(*int32)(unsafe.Add(a, uint32(aI))) = jn
	*(*int64)(unsafe.Add(a, uint32(ax)+64)) = -4294967296
	cv = 0
	bA = *(*int32)(unsafe.Add(a, uint32(ax)+312))
	jo = base.B2i32(bA == cv)
	if bA == cv {
		y = ax
		ai = jo
		L = aU
		N = aV
		aj = bA
		O = aI
		P = aW
		I = aJ
		Q = cv
		ae = aX
		R = aY
		S = aZ
		T = a5
		goto b
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+17)))
	bB = base.B2i32(jp&144 == 0)
	a0 = bA
	cw = cv
	goto ca
cb:
	e9 = jq
	goto cc
cd:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(aY == 23) != 0 {
		goto dW
	}
dX:
	jt = m.G1
	if jt == 0 {
		y = ax
		ai = bB
		L = aU
		N = aV
		aj = a0
		O = aI
		P = aW
		I = aJ
		Q = cw
		ae = aX
		R = aY
		S = aZ
		T = a5
		goto b
	}
	goto ce
dW:
	m.StepsLeft = b - 1
	Fn1724(m, a0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		g = ax
		h = bB
		i = aU
		j = aV
		k = a0
		l = aI
		n = aW
		o = aJ
		p = cw
		q = aX
		r = aZ
		t = a5
		s = 23
		goto a
	}
	goto dX
cf:
	jv = 1
	*(*uint16)(unsafe.Add(a, uint32(a0)+16)) = uint16(jv)
	goto cg
ch:
	cx = *(*int32)(unsafe.Add(a, uint32(I)+152))
	fa = base.B2i32(cx == 0)
	if cx == 0 {
		bF = y
		bG = fa
		bH = L
		bI = N
		bJ = cx
		bK = O
		bL = P
		aK = I
		a4 = Q
		bM = ae
		bN = R
		bO = S
		bR = T
		goto e
	}
	fb = fa
	fc = cx
	goto ci
ck:
	jy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+152)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(y)+380))
	dn = base.B2i32(uint32(jz) <= uint32(K))
	goto cl
cm:
	if dn != 0 {
		goto dY
	}
	jB = *(*int32)(unsafe.Add(a, uint32(y)+372))
	if uint32(jB) <= uint32(K) {
		goto dZ
	}
	jC = *(*int32)(unsafe.Add(a, uint32(y)+376))
	if !(uint32(K) < uint32(jC)) {
		ff = *(*int32)(unsafe.Add(a, uint32(y)+360))
		*(*int32)(unsafe.Add(a, uint32(K))) = ff
		*(*int32)(unsafe.Add(a, uint32(y)+360)) = K
		a1 = ff
		a2 = ay
		goto h
	}
dY:
	jD = *(*int32)(unsafe.Add(a, uint32(y)+552))
	bC = base.B2i32(jD == 0)
	goto cn
dZ:
	fe = *(*int32)(unsafe.Add(a, uint32(y)+368))
	*(*int32)(unsafe.Add(a, uint32(K))) = fe
	*(*int32)(unsafe.Add(a, uint32(y)+368)) = K
	a1 = fe
	a2 = ay
	goto h
co:
	fg = jE
	goto cp
cq:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(R == 24) != 0 {
		goto d0
	}
d1:
	jH = m.G1
	if jH == 0 {
		a1 = bC
		a2 = ay
		goto h
	}
	goto cr
d0:
	m.StepsLeft = b - 1
	Fn1657(m, y, K)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		g = y
		h = bC
		i = L
		j = N
		k = K
		l = O
		n = P
		o = I
		p = Q
		q = ay
		r = S
		t = T
		s = 24
		goto a
	}
	goto d1
cs:
	jJ = *(*int32)(unsafe.Add(a, _consts[7]))
	cy = base.B2i32(jJ == 0)
	goto ct
cu:
	if cy != 0 {
		fj = cy
		dp = ay
		goto cA
	}
	jL = *(*int32)(unsafe.Add(a, _consts[8]))
	cz = jL
	goto cv
cw:
	m.StepsLeft = b - 1
	jN = m.T0[cz].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		g = y
		h = cz
		i = L
		j = N
		k = K
		l = O
		n = P
		o = I
		p = Q
		q = ay
		r = S
		t = T
		s = 25
		goto a
	}
	do = jN
	goto cx
cy:
	jQ = 18698088
	jR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = jR - do
	jS = 18698124
	jT = *(*int32)(unsafe.Add(a, _consts[10]))
	fh = jT - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = fh
	fi = fh
	goto cz
cB:
	jV = *(*int32)(unsafe.Add(a, _consts[11]))
	cA = jV
	goto cC
cD:
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		g = y
		h = cA
		i = L
		j = N
		k = K
		l = O
		n = P
		o = I
		p = Q
		q = dp
		r = S
		t = T
		s = 26
		goto a
	}
	goto cE
cF:
	dq = *(*int32)(unsafe.Add(a, uint32(I)+152))
	if dq != 0 {
		fd = a1
		K = dq
		ay = a2
		goto cj
	}
	dr = dq
	goto cG
cH:
	j1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = j1
	cI = a3 + 16
	du = 262
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1731(m, bD, 262, 16818707, cI)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		g = bD
		h = cI
		i = cB
		j = cC
		k = cD
		l = cE
		n = cF
		o = a3
		p = du
		q = cG
		r = bE
		t = cL
		s = 27
		goto a
	}
	goto cK
cL:
	dv = bF
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1737(m, dv)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		g = dv
		h = bG
		i = bH
		j = bI
		k = bJ
		l = bK
		n = bL
		o = aK
		p = a4
		q = bM
		r = bO
		t = bR
		s = 28
		goto a
	}
	goto cO
cP:
	m.G0 = aK + 336
	m.StepsLeft = b
	return a4
}
func Fn2065(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bl, bm, bn, bo, bp, b, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, f, P, aq, ar, as, Q, R, at, au, S, T, U int32
	var V, bD, bE, bF, bG, bH, bI, bJ, W, bK, bL, av, bM, bN, aw, ax int32
	var bO, X, t, q, j, r, bP, ay, bQ, bR, u, bS, bT, az, bU, s int32
	var v, Y, bV, bW, aA, aB, aC, aD, aE, aF, aG, aH, i, h, w, g int32
	var x, y, z, A, bX, bY, B, bZ, b0, C, b1, b2, b3, b4, b5, b6 int32
	var D, E, k, l, n, o, b7, b8, aI, b9, p, ca, F, aJ, aK, aL int32
	var Z, aa, ab, G, H, I, cb, ac, aM, ad, aN, aO, cc, ae, J, K int32
	var L, N, O, cd, aP, aQ, aR, af, ag, ah, ai, aj, ak, ce, al, aS int32
	var am, aT, aU, cf, aV, aW, aX, aY, an, aZ, ao, a0, a1, a2, a3, a4 int32
	var cg, ap, a5, a6, a7, a8, ch, ci, cj, ck, cl, a9, ba, cm, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, cn, co, cp, cq, cr, cs, c, ct int32
	var cu, cv int32
	e = 0
	bl = m.G1
	if bl == 2 {
		goto e
	}
	f = l0
	P = l1
	aq = e
	ar = e
	as = e
	Q = e
	R = e
	at = e
	au = e
	S = e
	T = e
	U = e
	V = e
f:
	bD = m.G1
	if bD == 2 {
		goto g
	}
	W = e
h:
	bK = m.G1
	if bK == 0 {
		goto i
	}
	X = aq
	t = ar
	q = as
	j = at
	r = au
j:
	bP = m.G1
	ay = 0
	if base.B2i32(bP == ay)|base.B2i32(W == ay) != 0 {
		goto k
	}
	u = t
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	s = X
	v = u
	Y = Q
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	aD = v
	aE = q
	aF = Y
	aG = R
p:
	aH = s
	i = aD
	h = aE
	w = aF
	g = aG
	x = S
	y = T
	z = U
	A = V
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bX = m.G1
	if bX == 0 {
		goto r
	}
	B = aH
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	C = B
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	D = C
	E = w
	k = x
	l = y
	n = z
	o = A
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(W == 1) != 0 {
		goto x
	}
	p = D
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	aK = p
	aL = E
A:
	Z = aK
	aa = aL
	ab = k
	G = l
	H = n
	I = o
a:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	ae = Z
	J = aa
	K = ab
	L = G
	N = H
	O = I
b:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	aR = ae
D:
	af = aR
	ag = J
	ah = K
	ai = L
	aj = N
	ak = O
c:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	aV = af
	aW = ag
	aX = g
	aY = ah
F:
	an = aV
	aZ = h
	ao = aW
	a0 = aX
	a1 = aY
	a2 = ai
	a3 = aj
	a4 = ak
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	a5 = i
I:
	a6 = an
	a7 = a5
	a8 = ao
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	a9 = a7
L:
	ba = a9
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 52
	bp = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bq
	P = bC
	aq = br
	ar = bs
	as = bt
	Q = bu
	R = bv
	at = bw
	au = bx
	S = by
	T = bz
	U = bA
	V = bB
	goto f
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = bk
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bj
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 52
	m.StepsLeft = d
	return 0
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	W = bJ
	goto h
i:
	bL = m.G0
	av = bL - 16
	m.G0 = av
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ax = aw * 56
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = ax
	t = ax + bO
	q = aw
	j = av
	r = bM
	goto j
k:
	m.StepsLeft = d - 1
	bQ = Fn2131(m, t)
	a = m.M
	d = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		bb = X
		bc = t
		bd = q
		be = Q
		bf = R
		bg = S
		bh = T
		bi = U
		bj = V
		bk = 0
		goto d
	}
	u = bQ
	goto l
m:
	if u != 0 {
		ba = u
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	az = bT + q
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bU
	v = az
	Y = base.B2i32(1 < az)
	goto n
o:
	if Y != 0 {
		aA = 56
		aB = q & 65534 * aA
		aC = 1
		aD = int32(uint32(v) >> (uint(aC) % 32))
		aE = (q|aC)*aA + s
		aF = aB
		aG = aB + s
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = s
	a7 = v
	a8 = bW
	goto J
r:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	B = base.B2i32(bY == 0)
	goto s
t:
	if B != 0 {
		af = B
		ag = w
		ah = x
		ai = y
		aj = z
		ak = A
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	C = base.B2i32(b0 == 0)
	goto u
v:
	if C != 0 {
		Z = C
		aa = w
		ab = x
		G = y
		H = z
		I = A
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	D = j + 12
	E = b2
	k = b3
	l = b4
	n = b5
	o = b6
	goto w
x:
	m.StepsLeft = d - 1
	b8 = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, r, D, E, k, l, n)
	a = m.M
	d = m.StepsLeft
	aI = 1
	b9 = m.G1
	if b9 == aI {
		bb = D
		bc = i
		bd = h
		be = E
		bf = g
		bg = k
		bh = l
		bi = n
		bj = o
		bk = aI
		goto d
	}
	p = b8
	goto y
z:
	F = base.B2i32(p < 0)
	if p < 0 {
		Z = p
		aa = F
		ab = k
		G = l
		H = n
		I = o
		goto a
	}
	if p != 0 {
		ae = p
		J = F
		K = k
		L = l
		N = n
		O = o
		goto b
	}
	aJ = base.B2i32(uint32(h) <= uint32(g))
	if uint32(h) <= uint32(g) {
		ae = aJ
		J = F
		K = k
		L = l
		N = n
		O = o
		goto b
	}
	aK = aJ
	aL = F
	goto A
B:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = 56
	aO = base.I32_div_s(g-ad, aN)
	*(*int32)(unsafe.Add(a, uint32(ac+i<<(uint(aM)%32)))) = aO
	cc = *(*int32)(unsafe.Add(a, uint32(ac+(i^1)<<(uint(aM)%32))))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	an = ad
	aZ = cc*aN + ad
	ao = ac
	a0 = g
	a1 = aO
	a2 = G
	a3 = H
	a4 = I
	goto G
C:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aQ = base.B2i32(aP == 0)
	if aP == 0 {
		af = aQ
		ag = J
		ah = K
		ai = L
		aj = N
		ak = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aR = aQ
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = 2
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = 56
	aU = base.I32_div_s(h-am, aT)
	*(*int32)(unsafe.Add(a, uint32(al+i<<(uint(aS)%32)))) = aU
	cf = *(*int32)(unsafe.Add(a, uint32(al+(i^1)<<(uint(aS)%32))))
	aV = am
	aW = al
	aX = cf*aT + am
	aY = aU
	goto F
H:
	ap = int32(uint32(i) >> 1)
	if ap != 0 {
		aH = an
		i = ap
		h = aZ
		w = ao
		g = a0
		x = a1
		y = a2
		z = a3
		A = a4
		goto q
	}
	a5 = ap
	goto I
K:
	ci = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(a6+ci*56)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = base.B2i32(cj == 0)
	ck = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+23)))
	a9 = cl
	goto L
N:
	m.G0 = j + 16
	m.StepsLeft = d
	return ba
}
func Fn2131(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, hk, hl, hm, hn, ho, d, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, g, a1, fd, a2, a3, c9, a4 int32
	var a5, a6, fe, a7, bK, bL, a8, bM, bN, a9, ba, hH, hI, hJ, hK, hL int32
	var hM, hN, i, hO, hP, da, bO, T, hQ, ff, bP, c, hR, hS, hT, fg int32
	var fh, fi, db, bQ, bR, j, O, hU, fj, hV, hW, f, hX, dc, fk, dd int32
	var fl, de, fm, fn, fo, J, K, P, fp, fq, aH, bb, bc, bd, df, be int32
	var fr, hY, bS, hZ, h0, bf, fs, h1, bT, h2, ft, dg, L, aq, h3, h4 int32
	var h5, U, h6, bg, bh, dh, bU, h7, di, dj, h8, h9, fu, fv, aI, dk int32
	var bV, fw, ia, fx, fy, ib, ic, id, fz, bW, fA, fB, dl, dm, fC, ie int32
	var dn, fD, do, ar, ig, ih, ii, ij, ik, il, im, in, bi, io, bX, bj int32
	var fE, as, aJ, bY, av, dp, dq, ip, fF, bk, fG, dr, ds, bZ, bl, iq int32
	var fH, ir, is, b0, b1, dt, b2, it, iu, fI, iv, fJ, iw, fK, du, dv int32
	var dw, fL, ix, b3, fM, fN, fO, b4, dx, b5, b6, b7, b8, b9, iy, ca int32
	var iz, iA, bm, fP, at, aK, cb, aw, dy, dz, iB, fQ, bn, fR, dA, dB int32
	var cc, bo, iC, fS, iD, iE, cd, ce, dC, cf, iF, iG, iH, fT, iI, fU int32
	var dD, dE, dF, fV, iJ, cg, fW, fX, fY, dG, dH, aL, aM, aN, aO, aP int32
	var iK, iL, ch, ci, iM, iN, iO, aQ, iP, fZ, dI, iQ, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, iR, f0, cj, ax, Q, ck, V, ay, bp, az, aA int32
	var iS, cl, dS, iT, f1, iU, iV, cm, cn, co, iW, iX, iY, f2, dT, dU int32
	var dV, iZ, f3, dW, dX, i0, f4, f5, f6, cp, cq, i1, i2, cr, i3, i4 int32
	var cs, i5, i6, i7, dY, i8, i9, ja, jb, jc, f7, f8, f9, dZ, jd, je int32
	var ct, jf, jg, bq, d0, aR, br, jh, bs, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, ji, gv, gw int32
	var gx, X, bt, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, jj, gy int32
	var cu, aS, jk, jl, cv, jm, jn, cw, jo, jp, jq, d1, jr, js, jt, ju int32
	var jv, gz, gA, gB, d2, jw, jx, cx, jy, jz, gC, bu, jA, gD, cy, aT int32
	var jB, jC, cz, jD, jE, cA, jF, jG, jH, d3, jI, jJ, jK, jL, jM, gE int32
	var gF, gG, d4, jN, jO, cB, jP, jQ, gH, aU, jR, gI, cC, au, jS, jT int32
	var cD, jU, jV, jW, jX, cE, jY, jZ, cF, j0, j1, j2, d5, j3, j4, j5 int32
	var j6, j7, gJ, gK, gL, d6, j8, j9, cG, ka, kb, gM, gN, kc, gO, gP int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, kd, ke, cH int32
	var cI, kf, kg, kh, cJ, ki, gQ, ek, gR, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, kj, cK, kk, kl, km, cL, kn, gS, ez int32
	var cM, ko, kp, kq, gT, cN, kr, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, ks, kt, ku, kv, kw, kx, e, ky int32
	var kz, kA int32
	var aB, kB, kC, kD, kE, kF, kG, kH, cO, bv, gU, bw, gV, cP, bx, gW int64
	var gX, by, bz, kI, aV, N, eA, gY, gZ, g0, g1, g2, R, eB, aW, eC int64
	var bA, eD, cQ, g3, g4, bB, g5, kJ, cR, eE, S, aC, eF, g6, cS, aD int64
	var cT, bC, g7, eG, cU, eH, g8, eI, eJ, eK, eL, cV, cW, cX, cY, cZ int64
	var aE, c0, bD, g9, eM, c1, eN, ha, eO, eP, eQ, eR, aX, aY, aZ, a0 int64
	var eS, eT, eU, eV, eW, bE, W, bF, aF, bG, kK, c2, eX, eY, c3, kL int64
	var eZ, c4, kM, c5, c6, bH, bI, bJ, kN, c7, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, aj, ak, al, am, an, ao, ap, aG, e0, e1, e2, e3, c8 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, C, D, E, F, G, H, I int64
	_, _, _, _, _, _, _, _ = i9, jb, js, ju, jJ, jL, j4, j6
	h = 0
	aB = 0
	hk = m.G1
	if hk == 2 {
		goto h
	}
	g = l0
	a1 = h
	fd = h
	a2 = h
	a3 = h
	c9 = h
	a4 = h
	a5 = h
	a6 = h
	fe = h
	a7 = h
	bK = h
	bL = h
	a8 = h
	bM = h
	bN = h
	a9 = h
	ba = h
	cO = aB
	bv = aB
	gU = aB
	bw = aB
	gV = aB
	cP = aB
	bx = aB
i:
	hH = m.G1
	if hH == 2 {
		goto j
	}
	i = h
k:
	hO = m.G1
	if hO == 0 {
		goto l
	}
	bO = fd
	T = fe
	by = gU
	bz = gV
m:
	hQ = m.G1
	if hQ == 0 {
		goto n
	}
	bP = bO
	c = c9
o:
	hR = m.G1
	if hR == 0 {
		goto p
	}
	db = bP
	bQ = bK
	bR = bL
	j = bM
	O = bN
	aV = cO
	N = cP
q:
	hU = m.G1
	fj = 0
	if base.B2i32(hU == fj)|base.B2i32(i == fj) != 0 {
		goto r
	}
	f = a6
s:
	hX = m.G1
	if hX == 0 {
		goto t
	}
	fm = a2
	fn = a3
	fo = a4
	J = bQ
	K = bR
	P = a9
	g0 = aV
	g1 = bv
	g2 = bw
	R = bx
u:
	fp = a1
	fq = db
	aH = fm
	bb = fn
	bc = fo
	bd = a5
	df = a7
	be = a8
	fr = ba
	eB = g0
	aW = g1
	eC = by
	bA = g2
	eD = bz
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = m.G1
	if hY == 0 {
		goto w
	}
	ft = fp
	dg = fq
	L = df
	aq = fr
	eE = eB
	S = eC
	aC = eD
x:
	h3 = m.G1
	if h3 == 0 {
		goto y
	}
	bj = ft
	fE = dg
z:
	as = fE
	aJ = aH
	bY = bb
	av = bc
	dp = bd
	dq = be
	cS = eE
	aD = aW
	cT = S
	bC = bA
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if ip == 0 {
		goto B
	}
	dr = aJ
	ds = bY
	bZ = dp
	bl = dq
C:
	iq = m.G1
	if iq == 0 {
		goto D
	}
	b0 = dr
	b1 = ds
	dt = av
	b2 = bZ
	eG = cS
	cU = cT
	eH = bC
E:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	fJ = b1
G:
	iw = m.G1
	if iw == 0 {
		goto H
	}
	fK = b0
	g8 = aD
I:
	du = fK
	dv = fJ
	dw = dt
	fL = b2
	eI = eG
	eJ = g8
	eK = cU
	eL = eH
J:
	ix = m.G1
	if ix == 0 {
		goto K
	}
	fN = as
	fO = fL
L:
	b4 = bj
	dx = fN
	b5 = du
	b6 = dv
	b7 = dw
	b8 = fO
	b9 = bl
	cV = eI
	cW = eJ
	cX = eK
	cY = eL
c:
	iy = m.G1
	if iy != 0 {
		goto M
	}
	ca = base.B2i32(L <= 0)
N:
	iz = m.G1
	if iz == 0 {
		goto O
	}
	bm = b4
	fP = ca
P:
	at = fP
	aK = b5
	cb = b6
	aw = b7
	dy = b8
	dz = b9
	cZ = cV
	aE = cW
	c0 = cX
	bD = cY
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = m.G1
	if iB == 0 {
		goto R
	}
	dA = aK
	dB = cb
	cc = dy
	bo = dz
S:
	iC = m.G1
	if iC == 0 {
		goto T
	}
	cd = dA
	ce = dB
	dC = aw
	cf = cc
	eM = cZ
	c1 = c0
	eN = bD
U:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	fT = ce
W:
	iI = m.G1
	if iI == 0 {
		goto X
	}
	fU = cd
	ha = aE
Y:
	dD = fU
	dE = fT
	dF = dC
	fV = cf
	eO = eM
	eP = ha
	eQ = c1
	eR = eN
Z:
	iJ = m.G1
	if iJ == 0 {
		goto aa
	}
	fX = at
	fY = fV
ab:
	dG = bm
	dH = fX
	aL = dD
	aM = dE
	aN = dF
	aO = fY
	aP = bo
	aX = eO
	aY = eP
	aZ = eQ
	a0 = eR
d:
	iK = m.G1
	if iK == 0 {
		goto ac
	}
	ch = dG
	ci = dH
ad:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(i == 3) != 0 {
		goto ae
	}
	aQ = ci
af:
	iP = m.G1
	if iP == 0 {
		goto ag
	}
	dI = ch
ah:
	iQ = m.G1
	if iQ == 0 {
		cj = dI
		ax = aQ
		Q = aL
		ck = aM
		V = aN
		ay = aO
		bp = L
		az = aP
		aA = aq
		bE = aX
		W = aY
		bF = aZ
		aF = a0
		bG = aC
		goto ai
	}
	dJ = dI
	dK = aQ
	dL = aL
	dM = aM
	dN = aN
	dO = aO
	dP = L
	dQ = aP
	dR = aq
	eS = aX
	eT = aY
	eU = aZ
	eV = a0
	eW = aC
e:
	iR = m.G1
	if iR != 0 {
		goto aj
	}
	f0 = 0
ak:
	cj = dJ
	ax = f0
	Q = dL
	ck = dM
	V = dN
	ay = dO
	bp = dP
	az = dQ
	aA = dR
	bE = eS
	W = eT
	bF = eU
	aF = eV
	bG = eW
ai:
	iS = m.G1
	if iS == 0 {
		goto al
	}
	cl = cj
	dS = ck
am:
	iT = m.G1
	if iT == 0 {
		goto an
	}
	cm = cl
	cn = dS
	co = bp
	c2 = bF
	eX = aF
ao:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(i == 4) != 0 {
		goto ap
	}
	f2 = cn
aq:
	dT = cm
	dU = f2
	dV = co
	eY = c2
	c3 = eX
ar:
	iZ = m.G1
	if iZ == 0 {
		goto as
	}
	f3 = dT
	dW = dU
	dX = dV
	eZ = eY
	c4 = c3
at:
	i0 = m.G1
	if i0 == 0 {
		goto au
	}
	f5 = f3
av:
	f6 = f5
	cp = dW
	cq = dX
	c5 = eZ
	c6 = c4
aw:
	i1 = m.G1
	if i1 == 0 {
		goto ax
	}
	cr = f6
ay:
	i3 = m.G1
	if i3 == 0 {
		goto az
	}
	cs = cr
aA:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(i == 5) != 0 {
		goto aB
	}
	dY = Q
aC:
	i8 = m.G1
	if i8 == 0 {
		goto aD
	}
	f8 = cs
aE:
	f9 = f8
	dZ = dY
aF:
	jd = m.G1
	if jd == 0 {
		goto aG
	}
	ct = f9
aH:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(i == 6) != 0 {
		goto aI
	}
aJ:
	bq = ct
	d0 = dZ
	aR = cp
	br = cq
	bH = c5
	bI = c6
f:
	jh = m.G1
	if jh == 0 {
		goto aK
	}
	gd = ax
	ge = d0
	hb = bE
	hc = bG
aL:
	gf = bq
	gg = gd
	gh = ge
	gi = aR
	gj = V
	gk = ay
	gl = f
	gm = br
	gn = J
	gp = K
	gq = az
	gr = j
	gs = O
	gt = P
	gu = aA
	hd = hb
	he = W
	hf = bH
	hg = bI
	hh = hc
	hi = N
	hj = R
aM:
	ji = m.G1
	if ji != 0 {
		goto aN
	}
	gv = 0
aO:
	gw = gf
	gx = gg
	X = gv
	bt = gi
	Y = gj
	Z = gk
	aa = gl
	ab = gm
	ac = gn
	ad = gp
	ae = gq
	af = gr
	ag = gs
	ah = gt
	ai = gu
	aj = hd
	ak = he
	al = hf
	am = hg
	an = hh
	ao = hi
	ap = hj
aP:
	jj = m.G1
	if jj == 0 {
		goto aQ
	}
	cu = gw
	aS = gx
aR:
	jk = m.G1
	if jk == 0 {
		goto aS
	}
	cv = cu
aT:
	jm = m.G1
	if jm == 0 {
		goto aU
	}
	cw = cv
aV:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(i == 7) != 0 {
		goto aW
	}
	d1 = bt
aX:
	jr = m.G1
	if jr == 0 {
		goto aY
	}
	gA = cw
aZ:
	gB = gA
	d2 = d1
a0:
	jw = m.G1
	if jw == 0 {
		goto a1
	}
	cx = gB
a2:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(i == 8) != 0 {
		goto a3
	}
a4:
	gC = cx
	bu = d2
a5:
	jA = m.G1
	if jA == 0 {
		goto a6
	}
	cy = gC
	aT = aS
a7:
	jB = m.G1
	if jB == 0 {
		goto a8
	}
	cz = cy
a9:
	jD = m.G1
	if jD == 0 {
		goto ba
	}
	cA = cz
bb:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 9) != 0 {
		goto bc
	}
	d3 = bu
bd:
	jI = m.G1
	if jI == 0 {
		goto be
	}
	gF = cA
bf:
	gG = gF
	d4 = d3
bg:
	jN = m.G1
	if jN == 0 {
		goto bh
	}
	cB = gG
bi:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(i == 10) != 0 {
		goto bj
	}
bk:
	gH = cB
	aU = d4
bl:
	jR = m.G1
	if jR == 0 {
		goto bm
	}
	cC = gH
	au = aT
bn:
	jS = m.G1
	if jS == 0 {
		goto bo
	}
	cD = cC
bp:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(i == 11) != 0 {
		goto bq
	}
br:
	jW = m.G1
	if jW == 0 {
		goto bs
	}
	cE = cD
bt:
	jY = m.G1
	if jY == 0 {
		goto bu
	}
	cF = cE
bv:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(i == 12) != 0 {
		goto bw
	}
	d5 = aU
bx:
	j3 = m.G1
	if j3 == 0 {
		goto by
	}
	gK = cF
bz:
	gL = gK
	d6 = d5
bA:
	j8 = m.G1
	if j8 == 0 {
		goto bB
	}
	cG = gL
bC:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(i == 13) != 0 {
		goto bD
	}
bE:
	gM = cG
	gN = d6
bF:
	kc = m.G1
	if kc == 0 {
		goto bG
	}
	gO = gM
	gP = au
	d7 = X
	d8 = gN
	d9 = Y
	ea = Z
	eb = aa
	ec = ab
	ed = ac
	ee = ad
	ef = ae
	eg = af
	eh = ag
	ei = ah
	ej = ai
	e0 = aj
	e1 = ak
	e2 = al
	e3 = am
	c8 = an
	e4 = ao
	e5 = ap
bH:
	kd = m.G1
	if kd == 0 {
		goto bI
	}
	cH = gO
	cI = gP
bJ:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(i == 14) != 0 {
		goto bK
	}
	cJ = d7
bL:
	ki = m.G1
	if cJ != 0 {
		goto bM
	}
	gQ = 1
bN:
	if gQ == 0 {
		cN = cJ
		goto b
	}
	ek = cH
	gR = cI
	el = cJ
	em = d8
	en = c
	eo = d9
	ep = ea
	eq = eb
	er = ec
	es = ed
	et = ee
	eu = ef
	ev = eg
	ew = eh
	ex = ei
	ey = ej
	e6 = e0
	e7 = e1
	e8 = e2
	e9 = e3
	fa = c8
	fb = e4
	fc = e5
bO:
	kj = m.G1
	if kj != 0 {
		goto bP
	}
	cK = T + 8
bQ:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(i == 15) != 0 {
		goto bR
	}
	cL = el
bS:
	kn = m.G1
	if kn == 0 {
		goto bT
	}
	ez = cK
	cM = cL
bU:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(i == 16) != 0 {
		goto bV
	}
	gT = cM
bW:
	cN = gT
b:
	kr = m.G1
	if kr == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 128
	ho = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	kC = *(*int64)(unsafe.Add(a, uint32(d)+40))
	kD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+60))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+64))
	kE = *(*int64)(unsafe.Add(a, uint32(d)+68))
	hz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	hA = *(*int32)(unsafe.Add(a, uint32(d)+80))
	hB = *(*int32)(unsafe.Add(a, uint32(d)+84))
	kF = *(*int64)(unsafe.Add(a, uint32(d)+88))
	hC = *(*int32)(unsafe.Add(a, uint32(d)+96))
	kG = *(*int64)(unsafe.Add(a, uint32(d)+100))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	kH = *(*int64)(unsafe.Add(a, uint32(d)+116))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+124))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = hp
	a1 = hq
	fd = hr
	a2 = hs
	a3 = hG
	c9 = ht
	a4 = hu
	a5 = hv
	a6 = hx
	fe = hw
	a7 = hy
	bK = hz
	bL = hA
	a8 = hB
	bM = hC
	bN = hD
	a9 = hE
	ba = hF
	cO = kB
	bv = kC
	gU = kD
	bw = kE
	gV = kF
	cP = kG
	bx = kH
	goto i
a:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = B
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = A
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 128
	m.StepsLeft = b
	return 0
j:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	i = hN
	goto k
l:
	hP = m.G0
	da = hP - 32
	m.G0 = da
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = 0
	gW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	gX = *(*int64)(unsafe.Add(a, uint32(g)))
	bO = base.B2i32(gX < gW)
	T = da
	by = gW
	bz = gX
	goto m
n:
	if bO != 0 {
		ek = a1
		gR = bO
		el = a2
		em = a3
		en = c9
		eo = a4
		ep = a5
		eq = a6
		er = a7
		es = bK
		et = bL
		eu = a8
		ev = bM
		ew = bN
		ex = a9
		ey = ba
		e6 = cO
		e7 = bv
		e8 = by
		e9 = bw
		fa = bz
		fb = cP
		fc = bx
		goto bO
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bP = base.B2i32(ff == 0)
	c = ff
	goto o
p:
	if bP != 0 {
		gf = a1
		gg = bP
		gh = a2
		gi = a3
		gj = a4
		gk = a5
		gl = a6
		gm = a7
		gn = bK
		gp = bL
		gq = a8
		gr = bM
		gs = bN
		gt = a9
		gu = ba
		hd = cO
		he = bv
		hf = by
		hg = bw
		hh = bz
		hi = cP
		hj = bx
		goto aM
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	db = fh
	bQ = fi
	bR = hS
	j = fg
	O = hT
	aV = base.I64_extend_i32_s(fi)
	N = kI
	goto q
r:
	m.StepsLeft = b - 1
	hV = Fn1663(m, aV)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		k = a1
		l = db
		n = a2
		o = a3
		p = c
		q = a4
		r = a5
		s = a6
		t = a7
		u = bQ
		v = bR
		w = a8
		x = j
		y = O
		z = a9
		A = ba
		C = aV
		D = bv
		E = by
		F = bw
		G = bz
		H = N
		I = bx
		B = 0
		goto a
	}
	f = hV
	goto s
t:
	if f == 0 {
		goto bY
	}
	eA = base.I64_rem_s(N, aV)
	fk = 0
	dd = bQ
	fl = bR
	gY = eA
	gZ = N - eA
	de = base.I32_wrap_i64(eA)
bZ:
	fm = de
	fn = fk
	fo = de
	J = dd
	K = fl
	P = c + 48
	g0 = gY
	g1 = gZ
	g2 = 0
	R = base.I64_extend_i32_s(dd)
	goto u
bY:
	dc = 0
	fk = 7
	dd = dc
	fl = dc
	gY = aV
	gZ = 0
	de = dc
	goto bZ
w:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	bf = bS + h0*56
	fs = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	h1 = base.B2i32(fs == 0)
	if fs == 0 {
		dJ = bS
		dK = h1
		dL = aH
		dM = bb
		dN = bc
		dO = bd
		dP = df
		dQ = be
		dR = bf
		eS = eB
		eT = aW
		eU = eC
		eV = bA
		eW = eD
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	cQ = base.I64_extend_i32_s(bT)
	g3 = cQ + (aW + base.I64_extend_i32_s(aH))
	g4 = cQ
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = g3 + 1
	g5 = int64(uint64(g4) >> 7)
	if g5 != 0 {
		g3 = bB
		g4 = g5
		goto b0
	}
	kJ = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	cR = N + kJ
	h2 = base.B2i32(cR < bB)
	if cR < bB {
		dJ = bS
		dK = h2
		dL = aH
		dM = bb
		dN = bc
		dO = bd
		dP = bT
		dQ = be
		dR = bf
		eS = bB
		eT = aW
		eU = cQ
		eV = bA
		eW = cR
		goto e
	}
	ft = bS
	dg = base.B2i32(127 < uint32(bT))
	L = bT
	aq = bf
	eE = bB
	S = cQ
	aC = cR
	goto x
y:
	if dg == 0 {
		goto b1
	}
	if uint32(L) <= 16383 {
		goto b2
	}
	U = T + 22
	if uint64(S) <= 72057594037927935 {
		goto b3
	}
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(S)
	do = base.I32_wrap_i64(S)
	ar = 128
	ig = int32(uint32(do)>>8) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+7)) = uint8(ig)
	ih = int32(uint32(do)>>15) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+6)) = uint8(ih)
	ii = int32(uint32(do)>>22) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+5)) = uint8(ii)
	ij = base.I32_wrap_i64(int64(uint64(S)>>29)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(ij)
	ik = base.I32_wrap_i64(int64(uint64(S)>>36)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+3)) = uint8(ik)
	il = base.I32_wrap_i64(int64(uint64(S)>>43)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(il)
	im = base.I32_wrap_i64(int64(uint64(S)>>50)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(im)
	in = base.I32_wrap_i64(int64(uint64(S)>>57)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(in)
	bi = 9
b4:
	io = base.B2i32(bi <= 0)
	if bi <= 0 {
		b4 = bi
		dx = io
		b5 = aH
		b6 = bb
		b7 = bc
		b8 = bd
		b9 = be
		cV = eE
		cW = aW
		cX = S
		cY = bA
		goto c
	}
	bX = bi
g:
	bj = bX
	fE = bX
	goto z
b1:
	*(*uint8)(unsafe.Add(a, uint32(T)+22)) = uint8(L)
	bX = 1
	goto g
b2:
	h4 = L & 127
	*(*uint8)(unsafe.Add(a, uint32(T)+23)) = uint8(h4)
	h5 = int32(uint32(L)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(T)+22)) = uint8(h5)
	bX = 2
	goto g
b3:
	h6 = m.G0
	bg = h6 - 16
	eF = S
	bh = 1
	dh = bg + 3
	bU = 0
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = base.I32_wrap_i64(eF) | 128
	*(*uint8)(unsafe.Add(a, uint32(bU+(bg+6)))) = uint8(h7)
	di = 1
	dj = bU + di
	g6 = int64(uint64(eF) >> 7)
	if g6 != 0 {
		eF = g6
		bh = bh + di
		dh = dh + di
		bU = dj
		goto b5
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+6)))
	h9 = h8 & 127
	*(*uint8)(unsafe.Add(a, uint32(bg)+6)) = uint8(h9)
	fu = bh & 3
	fv = 0
	if 4 <= uint32(bh) {
		goto b6
	}
	fA = bU
	fB = fv
b7:
	dl = U + fB
	dm = bg + 6 + fA
	fC = fu
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(ie)
	dn = 1
	fD = fC - dn
	if fD != 0 {
		dl = dl + dn
		dm = dm - dn
		fC = fD
		goto b8
	}
b9:
	bi = dj
	goto b4
b6:
	aI = dh
	dk = fv
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = U + dk
	fw = 3
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aI+fw))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(ia)
	fx = 1
	fy = 2
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(aI+fy))))
	*(*uint8)(unsafe.Add(a, uint32(bV+fx))) = uint8(ib)
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(aI+fx))))
	*(*uint8)(unsafe.Add(a, uint32(bV+fy))) = uint8(ic)
	id = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(bV+fw))) = uint8(id)
	fz = 4
	bW = dk + fz
	if bh&-4 != bW {
		aI = aI - fz
		dk = bW
		goto ca
	}
	if fu == 0 {
		goto b9
	}
	fA = bW ^ -1 + dj
	fB = bW
	goto b7
B:
	if bY != 0 {
		b4 = bj
		dx = as
		b5 = aJ
		b6 = bY
		b7 = av
		b8 = dp
		b9 = dq
		cV = cS
		cW = aD
		cX = cT
		cY = bC
		goto c
	}
	fF = J - aJ
	if as < fF {
		goto cb
	}
	bk = fF
cc:
	if bk != 0 {
		goto cd
	}
ce:
	fG = aJ + bk
	dr = fG
	ds = 0
	bZ = base.B2i32(J != fG)
	bl = bk
	goto C
cb:
	bk = as
	goto cc
cd:
	base.MemoryCopy(m, aJ+f, T+22+(bj-as), bk)
	goto ce
D:
	if bZ != 0 {
		du = dr
		dv = ds
		dw = av
		fL = bZ
		eI = cS
		eJ = aD
		eK = cT
		eL = bC
		goto J
	}
	fH = J - av
	ir = *(*int32)(unsafe.Add(a, uint32(K)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	g7 = base.I64_extend_i32_s(av)
	b0 = fH
	b1 = av + f
	dt = 0
	b2 = is
	eG = g7
	cU = aD + g7
	eH = bC + base.I64_extend_i32_s(fH)
	goto E
F:
	m.StepsLeft = b - 1
	iu = m.T0[b2].(func(*base.Module, int32, int32, int32, int64) int32)(m, K, b1, b0, cU)
	a = m.M
	b = m.StepsLeft
	fI = 1
	iv = m.G1
	if iv == fI {
		k = bj
		l = as
		n = b0
		o = b1
		p = c
		q = dt
		r = b2
		s = f
		t = L
		u = J
		v = K
		w = bl
		x = j
		y = O
		z = P
		A = aq
		C = eG
		D = aD
		E = cU
		F = eH
		G = aC
		H = N
		I = R
		B = fI
		goto a
	}
	fJ = iu
	goto G
H:
	fK = 0
	g8 = aD + R
	goto I
K:
	b3 = as - bl
	fM = base.B2i32(0 < b3)
	if 0 < b3 {
		as = b3
		aJ = du
		bY = dv
		av = dw
		dp = fM
		dq = bl
		cS = eI
		aD = eJ
		cT = eK
		bC = eL
		goto A
	}
	fN = b3
	fO = fM
	goto L
M:
	ca = dx
	goto N
O:
	if ca != 0 {
		dG = b4
		dH = ca
		aL = b5
		aM = b6
		aN = b7
		aO = b8
		aP = b9
		aX = cV
		aY = cW
		aZ = cX
		a0 = cY
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	bm = iA
	fP = L
	goto P
R:
	if cb != 0 {
		dG = bm
		dH = at
		aL = aK
		aM = cb
		aN = aw
		aO = dy
		aP = dz
		aX = cZ
		aY = aE
		aZ = c0
		a0 = bD
		goto d
	}
	fQ = J - aK
	if at < fQ {
		goto cf
	}
	bn = fQ
cg:
	if bn != 0 {
		goto ch
	}
ci:
	fR = aK + bn
	dA = fR
	dB = 0
	cc = base.B2i32(J != fR)
	bo = bn
	goto S
cf:
	bn = at
	goto cg
ch:
	base.MemoryCopy(m, aK+f, L-at+bm, bn)
	goto ci
T:
	if cc != 0 {
		dD = dA
		dE = dB
		dF = aw
		fV = cc
		eO = cZ
		eP = aE
		eQ = c0
		eR = bD
		goto Z
	}
	fS = J - aw
	iD = *(*int32)(unsafe.Add(a, uint32(K)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	g9 = base.I64_extend_i32_s(aw)
	cd = fS
	ce = aw + f
	dC = 0
	cf = iE
	eM = g9
	c1 = aE + g9
	eN = bD + base.I64_extend_i32_s(fS)
	goto U
V:
	m.StepsLeft = b - 1
	iG = m.T0[cf].(func(*base.Module, int32, int32, int32, int64) int32)(m, K, ce, cd, c1)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		k = bm
		l = at
		n = cd
		o = ce
		p = c
		q = dC
		r = cf
		s = f
		t = L
		u = J
		v = K
		w = bo
		x = j
		y = O
		z = P
		A = aq
		C = eM
		D = aE
		E = c1
		F = eN
		G = aC
		H = N
		I = R
		B = 2
		goto a
	}
	fT = iG
	goto W
X:
	fU = 0
	ha = aE + R
	goto Y
aa:
	cg = at - bo
	fW = base.B2i32(0 < cg)
	if 0 < cg {
		at = cg
		aK = dD
		cb = dE
		aw = dF
		dy = fW
		dz = bo
		cZ = eO
		aE = eP
		c0 = eQ
		bD = eR
		goto Q
	}
	fX = cg
	fY = fW
	goto ab
ac:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = iL
	ci = T + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	iN = Fn2065(m, ch, ci)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		k = ch
		l = ci
		n = aL
		o = aM
		p = c
		q = aN
		r = aO
		s = f
		t = L
		u = J
		v = K
		w = aP
		x = j
		y = O
		z = P
		A = aq
		C = aX
		D = aY
		E = aZ
		F = a0
		G = aC
		H = N
		I = R
		B = 3
		goto a
	}
	aQ = iN
	goto af
ag:
	fZ = base.B2i32(aQ == 0)
	if aQ == 0 {
		fp = fZ
		fq = aQ
		aH = aL
		bb = aM
		bc = aN
		bd = aO
		df = L
		be = aP
		fr = aq
		eB = aX
		aW = aY
		eC = aZ
		bA = a0
		eD = aC
		goto v
	}
	dI = fZ
	goto ah
aj:
	f0 = dK
	goto ak
al:
	if ck != 0 {
		f3 = cj
		dW = ck
		dX = bp
		eZ = bF
		c4 = aF
		goto at
	}
	if f != 0 {
		cl = base.B2i32(Q <= V)
		dS = 0
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = W + base.I64_extend_i32_s(Q)
	kK = *(*int64)(unsafe.Add(a, uint32(j)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = aF + kK
	bq = cj
	d0 = Q
	aR = 0
	br = bp
	bH = bF
	bI = aF
	goto f
an:
	if cl != 0 {
		dT = cl
		dU = dS
		dV = bp
		eY = bF
		c3 = aF
		goto ar
	}
	f1 = Q - V
	iU = *(*int32)(unsafe.Add(a, uint32(K)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	cm = iV
	cn = f1
	co = V + f
	c2 = W + base.I64_extend_i32_s(V)
	eX = aF + base.I64_extend_i32_u(f1)
	goto ao
ap:
	m.StepsLeft = b - 1
	iX = m.T0[cm].(func(*base.Module, int32, int32, int32, int64) int32)(m, K, co, cn, c2)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		k = cm
		l = ax
		n = Q
		o = cn
		p = c
		q = V
		r = ay
		s = f
		t = co
		u = J
		v = K
		w = az
		x = j
		y = O
		z = P
		A = aA
		C = bE
		D = W
		E = c2
		F = eX
		G = bG
		H = N
		I = R
		B = 4
		goto a
	}
	f2 = iX
	goto aq
as:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = W + base.I64_extend_i32_s(Q)
	kL = *(*int64)(unsafe.Add(a, uint32(j)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = c3 + kL
	f6 = dT
	cp = dU
	cq = dV
	c5 = eY
	c6 = c3
	goto aw
au:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = W + base.I64_extend_i32_s(Q)
	kM = *(*int64)(unsafe.Add(a, uint32(j)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = c4 + kM
	f4 = base.B2i32(f == 0)
	if f == 0 {
		bq = f4
		d0 = Q
		aR = dW
		br = dX
		bH = eZ
		bI = c4
		goto f
	}
	f5 = f4
	goto av
ax:
	i2 = *(*int32)(unsafe.Add(a, _consts[7]))
	cr = base.B2i32(i2 == 0)
	goto ay
az:
	if cr != 0 {
		f9 = cr
		dZ = Q
		goto aF
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[8]))
	cs = i4
	goto aA
aB:
	m.StepsLeft = b - 1
	i6 = m.T0[cs].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		k = cs
		l = ax
		n = Q
		o = cp
		p = c
		q = V
		r = ay
		s = f
		t = cq
		u = J
		v = K
		w = az
		x = j
		y = O
		z = P
		A = aA
		C = bE
		D = W
		E = c5
		F = c6
		G = bG
		H = N
		I = R
		B = 5
		goto a
	}
	dY = i6
	goto aC
aD:
	i9 = 18698088
	ja = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ja - dY
	jb = 18698124
	jc = *(*int32)(unsafe.Add(a, _consts[10]))
	f7 = jc - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = f7
	f8 = f7
	goto aE
aG:
	je = *(*int32)(unsafe.Add(a, _consts[11]))
	ct = je
	goto aH
aI:
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		k = ct
		l = ax
		n = dZ
		o = cp
		p = c
		q = V
		r = ay
		s = f
		t = cq
		u = J
		v = K
		w = az
		x = j
		y = O
		z = P
		A = aA
		C = bE
		D = W
		E = c5
		F = c6
		G = bG
		H = N
		I = R
		B = 6
		goto a
	}
	goto aJ
aK:
	bJ = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bJ
	kN = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kN
	if ax != 0 {
		goto cj
	}
	bs = aR
ck:
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ga = base.B2i32(c7 != bJ)
	if ga == 0 {
		goto cl
	}
cm:
	if bs != 0 {
		gw = bq
		gx = ga
		X = bs
		bt = aR
		Y = V
		Z = ay
		aa = f
		ab = br
		ac = J
		ad = K
		ae = az
		af = j
		ag = O
		ah = P
		ai = aA
		aj = bJ
		ak = W
		al = bH
		am = bI
		an = c7
		ao = N
		ap = R
		goto aP
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gc = base.B2i32(gb == 0)
	if gb == 0 {
		gO = bq
		gP = gc
		d7 = bs
		d8 = aR
		d9 = V
		ea = ay
		eb = f
		ec = br
		ed = J
		ee = K
		ef = az
		eg = j
		eh = O
		ei = P
		ej = aA
		e0 = bJ
		e1 = W
		e2 = bH
		e3 = bI
		c8 = c7
		e4 = N
		e5 = R
		goto bH
	}
	gd = gc
	ge = bs
	hb = bJ
	hc = c7
	goto aL
cj:
	bs = ax
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	goto cm
aN:
	gv = gh
	goto aO
aQ:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cu = base.B2i32(gy == 0)
	aS = gy
	goto aR
aS:
	if cu != 0 {
		gC = cu
		bu = bt
		goto a5
	}
	jl = *(*int32)(unsafe.Add(a, _consts[7]))
	cv = base.B2i32(jl == 0)
	goto aT
aU:
	if cv != 0 {
		gB = cv
		d2 = bt
		goto a0
	}
	jn = *(*int32)(unsafe.Add(a, _consts[8]))
	cw = jn
	goto aV
aW:
	m.StepsLeft = b - 1
	jp = m.T0[cw].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		k = cw
		l = aS
		n = X
		o = bt
		p = c
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		C = aj
		D = ak
		E = al
		F = am
		G = an
		H = ao
		I = ap
		B = 7
		goto a
	}
	d1 = jp
	goto aX
aY:
	js = 18698088
	jt = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = jt - d1
	ju = 18698124
	jv = *(*int32)(unsafe.Add(a, _consts[10]))
	gz = jv - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gz
	gA = gz
	goto aZ
a1:
	jx = *(*int32)(unsafe.Add(a, _consts[11]))
	cx = jx
	goto a2
a3:
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32))(m, aS)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		k = cx
		l = aS
		n = X
		o = d2
		p = c
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		C = aj
		D = ak
		E = al
		F = am
		G = an
		H = ao
		I = ap
		B = 8
		goto a
	}
	goto a4
a6:
	gD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cy = base.B2i32(gD == 0)
	aT = gD
	goto a7
a8:
	if cy != 0 {
		gH = cy
		aU = bu
		goto bl
	}
	jC = *(*int32)(unsafe.Add(a, _consts[7]))
	cz = base.B2i32(jC == 0)
	goto a9
ba:
	if cz != 0 {
		gG = cz
		d4 = bu
		goto bg
	}
	jE = *(*int32)(unsafe.Add(a, _consts[8]))
	cA = jE
	goto bb
bc:
	m.StepsLeft = b - 1
	jG = m.T0[cA].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		k = cA
		l = aT
		n = X
		o = bu
		p = c
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		C = aj
		D = ak
		E = al
		F = am
		G = an
		H = ao
		I = ap
		B = 9
		goto a
	}
	d3 = jG
	goto bd
be:
	jJ = 18698088
	jK = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = jK - d3
	jL = 18698124
	jM = *(*int32)(unsafe.Add(a, _consts[10]))
	gE = jM - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gE
	gF = gE
	goto bf
bh:
	jO = *(*int32)(unsafe.Add(a, _consts[11]))
	cB = jO
	goto bi
bj:
	m.StepsLeft = b - 1
	m.T0[cB].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		k = cB
		l = aT
		n = X
		o = d4
		p = c
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		C = aj
		D = ak
		E = al
		F = am
		G = an
		H = ao
		I = ap
		B = 10
		goto a
	}
	goto bk
bm:
	gI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cC = base.B2i32(gI == 0)
	au = gI
	goto bn
bo:
	if cC != 0 {
		gM = cC
		gN = aU
		goto bF
	}
	jT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cD = jT
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn2024(m, cD)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		k = cD
		l = au
		n = X
		o = aU
		p = c
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		C = aj
		D = ak
		E = al
		F = am
		G = an
		H = ao
		I = ap
		B = 11
		goto a
	}
	goto br
bs:
	jX = *(*int32)(unsafe.Add(a, _consts[7]))
	cE = base.B2i32(jX == 0)
	goto bt
bu:
	if cE != 0 {
		gL = cE
		d6 = aU
		goto bA
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[8]))
	cF = jZ
	goto bv
bw:
	m.StepsLeft = b - 1
	j1 = m.T0[cF].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		k = cF
		l = au
		n = X
		o = aU
		p = c
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		C = aj
		D = ak
		E = al
		F = am
		G = an
		H = ao
		I = ap
		B = 12
		goto a
	}
	d5 = j1
	goto bx
by:
	j4 = 18698088
	j5 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = j5 - d5
	j6 = 18698124
	j7 = *(*int32)(unsafe.Add(a, _consts[10]))
	gJ = j7 - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gJ
	gK = gJ
	goto bz
bB:
	j9 = *(*int32)(unsafe.Add(a, _consts[11]))
	cG = j9
	goto bC
bD:
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		k = cG
		l = au
		n = X
		o = d6
		p = c
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		C = aj
		D = ak
		E = al
		F = am
		G = an
		H = ao
		I = ap
		B = 13
		goto a
	}
	goto bE
bG:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(g))) = aG
	cN = X
	goto b
bI:
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = ke
	cI = c + 32
	goto bJ
bK:
	m.StepsLeft = b - 1
	kg = Fn2132(m, cH, g, cI, c8)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		k = cH
		l = cI
		n = d7
		o = d8
		p = c
		q = d9
		r = ea
		s = eb
		t = ec
		u = ed
		v = ee
		w = ef
		x = eg
		y = eh
		z = ei
		A = ej
		C = e0
		D = e1
		E = e2
		F = e3
		G = c8
		H = e4
		I = e5
		B = 14
		goto a
	}
	cJ = kg
	goto bL
bM:
	gQ = ki
	goto bN
bP:
	cK = gR
	goto bQ
bR:
	m.StepsLeft = b - 1
	kl = Fn2133(m, g, cK)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		k = ek
		l = cK
		n = el
		o = em
		p = en
		q = eo
		r = ep
		s = eq
		t = er
		u = es
		v = et
		w = eu
		x = ev
		y = ew
		z = ex
		A = ey
		C = e6
		D = e7
		E = e8
		F = e9
		G = fa
		H = fb
		I = fc
		B = 15
		goto a
	}
	cL = kl
	goto bS
bT:
	if cL != 0 {
		cN = cL
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gS
	ez = g + 32
	cM = gS
	goto bU
bV:
	m.StepsLeft = b - 1
	kp = Fn2134(m, g, cM, ez)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		k = ek
		l = ez
		n = cM
		o = em
		p = en
		q = eo
		r = ep
		s = eq
		t = er
		u = es
		v = et
		w = eu
		x = ev
		y = ew
		z = ex
		A = ey
		C = e6
		D = e7
		E = e8
		F = e9
		G = fa
		H = fb
		I = fc
		B = 16
		goto a
	}
	gT = kp
	goto bW
bX:
	m.G0 = T + 32
	m.StepsLeft = b
	return cN
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, e1, e2, e3, e4, e5, E, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, d, f, z, bz, cf, aa, cg, ch, ci, cj int32
	var L, bA, ck, H, cl, fl, fm, fn, fo, fp, fq, fr, h, fs, ft, cm int32
	var cn, bB, co, cp, bC, cq, cr, cs, ct, cu, cv, cw, fu, fv, aO, ar int32
	var I, x, aP, T, ab, K, as, fw, cx, fx, cy, fy, bD, aQ, aR, fz int32
	var cz, cA, fA, fB, bE, fC, cB, aS, bF, aT, fD, aU, fE, cC, fF, fG int32
	var fH, cD, fI, fJ, fK, aV, aW, fL, bG, fM, aX, aY, fN, fO, at, fP int32
	var cE, fQ, cF, cG, bH, fR, fS, fT, aZ, fU, fV, cH, b, cI, fW, cJ int32
	var cK, fX, cL, bI, A, fY, fZ, f0, B, f1, cM, f2, cN, cO, f3, cP int32
	var cQ, bJ, au, e, f4, f5, f6, bK, f7, f8, f9, cR, ga, av, a0, gb int32
	var cS, gc, cT, gd, ge, bL, gf, a1, gg, cU, aw, cV, cW, cX, cY, Q int32
	var gh, cZ, gi, c0, c1, gj, c2, c3, c4, gk, a2, g, gl, bM, gm, gn int32
	var c5, gp, c6, gq, a3, ax, gr, c7, gs, gt, gu, bN, gv, a4, gw, c8 int32
	var ac, c9, da, db, dc, dd, gx, de, a5, a6, gy, gz, df, bO, gA, gB int32
	var ad, ae, af, dg, dh, gC, gD, gE, gF, gG, di, dj, dk, dl, bP, bQ int32
	var bR, gH, dm, gI, a7, ay, C, gJ, dn, gK, gL, gM, bS, gN, a8, gO int32
	var gP, ag, do, dp, dq, gQ, dr, gR, gS, gT, ds, ah, y, D, gU, gV int32
	var gW, dt, du, gX, gY, gZ, bT, g0, a9, g1, g2, ai, dv, dw, U, g3 int32
	var g4, g5, dx, g6, ba, dy, dz, dA, g7, dB, dC, dD, dE, g8, az, bb int32
	var bc, bd, g9, dF, ha, dG, hb, hc, bU, hd, be, he, dH, aA, dI, dJ int32
	var dK, aB, J, hf, hg, bf, hh, dL, hi, aC, bg, hj, dM, hk, dN, dO int32
	var hl, hm, bV, hn, bh, ho, dP, bi, dQ, dR, dS, dT, R, hp, hq, dU int32
	var hr, V, aD, aj, hs, dV, ht, bW, hu, hv, hw, hx, hy, W, hz, hA int32
	var hB, hC, hD, hE, hF, O, bj, bk, bl, bm, bX, dW, hG, hH, hI, hJ int32
	var hK, hL, hM, dX, hN, hO, dY, hP, bn, dZ, d0, hQ, d1, hR, hS, bY int32
	var hT, bo, hU, hV, X, bZ, b0, hW, hX, hY, hZ, d2, h0, h1, h2, h3 int32
	var h4, h5, h6, Y, h7, h8, h9, d3, ia, b1, ib, d4, ic, id, ak, d5 int32
	var b2, ie, ig, ih, d6, d7, ii, ij, d8, ik, d9, ea, eb, ec, ed, ee int32
	var il, ef, b3, im, in, eg, eh, ei, N, aE, S, P, io, ip, iq, ej int32
	var ek, ir, is, it, b4, iu, bp, iv, iw, al, el, b5, ix, iy, bq, iz int32
	var em, iA, br, aF, iB, en, iC, eo, iD, iE, b6, iF, bs, iG, ep, aG int32
	var eq, er, b7, am, iH, iI, es, iJ, bt, et, eu, iK, iL, iM, b8, iN int32
	var bu, iO, iP, an, ev, ew, ex, iQ, bv, iR, iS, aH, iT, iU, bw, b9 int32
	var iV, aI, Z, aJ, iW, ey, iX, iY, iZ, ca, i0, ez, i1, eA, ao, eB int32
	var eC, eD, eE, eF, i2, cb, i3, i4, i5, eG, i6, aK, ap, i7, eH, i8 int32
	var eI, i9, ja, cc, jb, eJ, jc, eK, aL, eL, eM, eN, eO, jd, eP, je int32
	var aM, aq, jf, eQ, jg, eR, jh, ji, cd, jj, eS, jk, eT, aN, eU, eV int32
	var ce, eW, jl, jm, eX, jn, bx, eY, eZ, jo, e0, jp, jq, jr, js, jt int32
	var by, ju, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var jv, jw, jx, jy, jz, jA, F, jB, jC, jD int32
	_ = jp
	G = 0
	e1 = m.G1
	if e1 == 2 {
		goto j
	}
	d = l0
	f = l1
	z = l2
	bz = G
	cf = G
	aa = G
	cg = G
	ch = G
	ci = G
	cj = G
	L = G
	bA = G
	ck = G
	H = G
	cl = G
k:
	fl = m.G1
	if fl == 2 {
		goto l
	}
	h = G
m:
	fs = m.G1
	if fs == 0 {
		goto n
	}
	aO = bz
	ar = cf
	I = cg
	x = ch
	aP = ci
	T = cj
	ab = bA
	K = ck
	as = cl
o:
	fw = m.G1
	if fw == 0 {
		goto p
	}
	bD = aO
	aQ = ar
	aR = aP
q:
	fz = m.G1
	cz = 0
	if base.B2i32(fz == cz)|base.B2i32(h == cz) != 0 {
		goto r
	}
	bE = aQ
s:
	fC = m.G1
	if bE != 0 {
		goto t
	}
	cB = 1
u:
	if cB == 0 {
		goto b
	}
	aS = bD
	bF = bE
	aT = aR
c:
	fD = m.G1
	if fD != 0 {
		goto v
	}
	aU = base.B2i32(x == 1)
w:
	fE = m.G1
	if fE == 0 {
		goto x
	}
	aV = aU
	aW = aT
y:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
A:
	aX = aV
	aY = aW
d:
	fN = m.G1
	if fN == 0 {
		goto B
	}
	at = aS
C:
	fP = m.G1
	if fP == 0 {
		goto D
	}
	bH = aX
E:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	aZ = at
G:
	fU = m.G1
	if fU == 0 {
		goto H
	}
	cH = bH
I:
	b = aZ
	cI = cH
J:
	fW = m.G1
	if fW == 0 {
		goto K
	}
	bI = cI
	A = aY
L:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	B = bI
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	bJ = aa
	au = T
	e = ab
P:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bK = bJ
R:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	f9 = m.G1
	if f9 == 0 {
		goto U
	}
	av = bK
	a0 = au
V:
	gb = m.G1
	if av != 0 {
		goto W
	}
	cS = 1
X:
	if cS != 0 {
		goto Y
	}
	a1 = a0
Z:
	gg = m.G1
	if gg == 0 {
		goto aa
	}
	cV = av
	cW = I
ab:
	cX = cV
	cY = cW
	Q = a1
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	a2 = cX
	g = cY
ae:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	c5 = a2
ag:
	gp = m.G1
	if gp == 0 {
		goto ah
	}
	a3 = c5
	ax = L
ai:
	gr = m.G1
	if ax != 0 {
		goto aj
	}
	c7 = 1
ak:
	if c7 != 0 {
		goto al
	}
	a4 = a3
am:
	gw = m.G1
	if gw == 0 {
		goto an
	}
	da = a4
	db = ax
ao:
	dc = da
	dd = db
ap:
	gx = m.G1
	if gx == 0 {
		goto aq
	}
	a5 = dc
	a6 = dd
ar:
	gy = m.G1
	gz = m.G1
	if gz != 0 {
		goto as
	}
	if a6 != 0 {
		bP = a5
		bQ = a6
		bR = H
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(df)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(bO)+64))
	gB = *(*int32)(unsafe.Add(a, uint32(bO)+68))
	ad = bO
	ae = a5 ^ -1
	af = df
	dg = base.B2i32(0 <= gA+gB)
at:
	if dg != 0 {
		goto au
	}
	dh = 1
av:
	if dh != 0 {
		goto aw
	}
ax:
	gF = m.G1
	if gF == 0 {
		goto ay
	}
	dk = ad
	dl = ae
az:
	bP = dk
	bQ = dl
	bR = af
e:
	gH = m.G1
	if gH == 0 {
		goto aA
	}
	a7 = bP
	ay = bQ
	C = bR
aB:
	gJ = m.G1
	if C != 0 {
		goto aC
	}
	dn = 1
aD:
	if dn != 0 {
		goto aE
	}
	a8 = a7
aF:
	gO = m.G1
	if gO == 0 {
		goto aG
	}
	dp = a8
aH:
	dq = dp
aI:
	gQ = m.G1
	if gQ == 0 {
		goto aJ
	}
	ah = dq
	y = Q
	D = ay
aK:
	gU = m.G1
	gV = m.G1
	if gV != 0 {
		goto aL
	}
	if D != 0 {
		U = ah
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dt = base.B2i32(ah < gW)
aM:
	if dt != 0 {
		goto aN
	}
	du = 1
aO:
	if du != 0 {
		goto aP
	}
	a9 = ah
aQ:
	g1 = m.G1
	if g1 == 0 {
		goto aR
	}
	dw = a9
aS:
	U = dw
f:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 12) != 0 {
		goto aT
	}
	dx = B
aU:
	g6 = m.G1
	if g6 == 0 {
		goto aV
	}
	az = z
	bb = dx
	bc = x
	bd = A
aW:
	g9 = m.G1
	if az != 0 {
		goto aX
	}
	dF = 1
aY:
	if dF != 0 {
		goto aZ
	}
	be = bc
a0:
	he = m.G1
	if he == 0 {
		goto a1
	}
	dI = az
	dJ = bb
a2:
	dK = dI
	aB = dJ
	J = be
a3:
	hf = m.G1
	if hf == 0 {
		goto a4
	}
	bf = dK
a5:
	hh = m.G1
	if hh == 0 {
		goto a6
	}
	aC = bf
	bg = bd
a7:
	hj = m.G1
	if aC != 0 {
		goto a8
	}
	dM = 1
a9:
	if dM != 0 {
		goto ba
	}
	bh = bg
bb:
	ho = m.G1
	if ho == 0 {
		goto bc
	}
	dQ = aC
	dR = aB
bd:
	dS = dQ
	dT = dR
	R = bh
be:
	hp = m.G1
	if hp == 0 {
		goto bf
	}
	V = dS
	aD = dT
	aj = U
bg:
	hs = m.G1
	if aD != 0 {
		goto bh
	}
	dV = 1
bi:
	if dV != 0 {
		goto bj
	}
	d4 = aD
bk:
	ic = m.G1
	if ic == 0 {
		goto bl
	}
	d5 = d4
bm:
	b2 = d5
bn:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 16) != 0 {
		goto bo
	}
bp:
	ih = m.G1
	if ih == 0 {
		goto bq
	}
	eb = V
	ec = b2
	ed = aj
	ee = R
br:
	il = m.G1
	if il == 0 {
		goto bs
	}
	eh = eb
	ei = ec
bt:
	N = eh
	aE = ei
	S = ed
	P = ee
bu:
	io = m.G1
	ip = m.G1
	if ip != 0 {
		goto bv
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = base.B2i32(aE < iq)
bw:
	if ej != 0 {
		goto bx
	}
	ek = 1
by:
	if ek != 0 {
		goto bz
	}
	bp = aE
bA:
	iv = m.G1
	if iv == 0 {
		goto bB
	}
	el = bp
bC:
	b5 = el
bD:
	ix = m.G1
	if ix == 0 {
		goto bE
	}
	bq = f
bF:
	iz = m.G1
	if iz == 0 {
		goto bG
	}
	br = bq
	aF = b5
bH:
	iB = m.G1
	if aF != 0 {
		goto bI
	}
	en = 1
bJ:
	if en != 0 {
		goto bK
	}
	bs = br
bL:
	iG = m.G1
	if iG == 0 {
		goto bM
	}
	eq = bs
	er = aF
bN:
	b7 = eq
	am = er
g:
	iH = m.G1
	iI = m.G1
	if iI != 0 {
		goto bO
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bt = es
	et = base.B2i32(es < iJ)
bP:
	if et != 0 {
		goto bQ
	}
	eu = 1
bR:
	if eu != 0 {
		goto bS
	}
	bu = bt
bT:
	iO = m.G1
	if iO == 0 {
		goto bU
	}
	ew = bu
bV:
	ex = ew
bW:
	iQ = m.G1
	if iQ == 0 {
		goto bX
	}
	aI = d
	Z = ex
	aJ = am
bY:
	iW = m.G1
	if aI != 0 {
		goto bZ
	}
	ey = 1
b0:
	if ey != 0 {
		goto b1
	}
	ez = aI
b2:
	i1 = m.G1
	if i1 == 0 {
		goto b3
	}
	eC = ez
	eD = g
b4:
	eE = eC
	eF = eD
b5:
	i2 = m.G1
	if i2 == 0 {
		goto b6
	}
	aK = eE
	ap = eF
b7:
	i7 = m.G1
	if aK != 0 {
		goto b8
	}
	eH = 1
b9:
	if eH != 0 {
		goto ca
	}
	eJ = aK
cb:
	jc = m.G1
	if jc == 0 {
		goto cc
	}
	eL = eJ
	eM = J
cd:
	eN = eL
	eO = eM
ce:
	jd = m.G1
	if jd == 0 {
		goto cf
	}
	aM = eN
	aq = eO
cg:
	jf = m.G1
	if aM != 0 {
		goto ch
	}
	eQ = 1
ci:
	if eQ != 0 {
		goto cj
	}
	eS = aM
ck:
	jk = m.G1
	if jk == 0 {
		goto cl
	}
	eU = eS
	eV = aq
cm:
	ce = eU
	eW = eV
cn:
	jl = m.G1
	jm = m.G1
	if jm != 0 {
		goto co
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = eX
	eY = base.B2i32(eX < jn)
cp:
	if eY != 0 {
		goto cq
	}
	eZ = 1
cr:
	if eZ != 0 {
		goto cs
	}
ct:
	js = m.G1
	if js == 0 {
		goto cu
	}
b:
	ju = m.G1
	if ju == 0 {
		goto cv
	}
cw:
	m.StepsLeft = c
	return
j:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 60
	e5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fc = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fd = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fe = *(*int32)(unsafe.Add(a, uint32(E)+36))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+40))
	fg = *(*int32)(unsafe.Add(a, uint32(E)+44))
	fh = *(*int32)(unsafe.Add(a, uint32(E)+48))
	fi = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fj = *(*int32)(unsafe.Add(a, uint32(E)+56))
	fk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = e6
	f = fk
	z = e7
	bz = e8
	cf = e9
	aa = fa
	cg = fb
	ch = fc
	ci = fd
	cj = ff
	L = fe
	bA = fg
	ck = fh
	H = fi
	cl = fj
	goto k
a:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = w
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = as
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 60
	m.StepsLeft = c
	return
l:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	h = fr
	goto m
n:
	ft = m.G0
	cm = ft - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cn + 2
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	co = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cp == 0 {
		goto cx
	}
	bC = co + 12
	cq = -1
cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = cq + 1
	cs = *(*int32)(unsafe.Add(a, uint32(bC)))
	ct = bC + 16
	if cp != cs {
		bC = ct
		cq = cr
		goto cy
	}
	cu = ct
	cv = cr
	cw = cs
cz:
	fu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(bB)+388))
	aO = cu
	ar = co
	I = fu
	x = cv
	aP = base.B2i32(fv == 0)
	T = bB
	ab = cw
	K = cn
	as = cm
	goto o
cx:
	cu = bz
	cv = -32768
	cw = bA
	goto cz
p:
	if aP != 0 {
		aS = aO
		bF = ar
		aT = aP
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+201)))
	if cx != 0 {
		aS = aO
		bF = ar
		aT = cx
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = x << 4
	fy = *(*int32)(unsafe.Add(a, uint32(cy+ar)))
	bD = cy
	aQ = fy
	aR = fx
	goto q
r:
	cA = 0
	m.StepsLeft = c - 1
	fA = Fn2286(m, d, 27, aR, cA, aQ)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		i = d
		j = f
		k = z
		l = bD
		n = aQ
		o = aa
		p = I
		q = x
		r = aR
		s = T
		t = L
		u = ab
		v = H
		w = cA
		goto a
	}
	bE = fA
	goto s
t:
	cB = fC
	goto u
v:
	aU = bF
	goto w
x:
	if aU != 0 {
		aX = aU
		aY = aT
		goto d
	}
	cC = x << 4
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(cC+fG)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+9)))
	fI = base.B2i32(cD == 0)
	if cD == 0 {
		aX = fI
		aY = cC
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aV = fK
	aW = fJ
	goto y
z:
	bG = 1
	m.StepsLeft = c - 1
	Fn2452(m, d, x, aV, bG, aW)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == bG {
		i = d
		j = f
		k = z
		l = aS
		n = aV
		o = aa
		p = I
		q = x
		r = aW
		s = T
		t = L
		u = ab
		v = H
		w = bG
		goto a
	}
	goto A
B:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = fO
	goto C
D:
	if at != 0 {
		b = at
		cI = aX
		goto J
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if cE == 0 {
		goto cA
	}
	cG = cE
cB:
	bH = cG
	goto E
cA:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	cF = fQ | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(cF)
	cG = cF
	goto cB
F:
	m.StepsLeft = c - 1
	fS = Fn1839(m, d)
	a = m.M
	c = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		i = d
		j = f
		k = z
		l = at
		n = bH
		o = aa
		p = I
		q = x
		r = aY
		s = T
		t = L
		u = ab
		v = H
		w = 2
		goto a
	}
	aZ = fS
	goto G
H:
	fV = base.B2i32(aZ == 0)
	if aZ == 0 {
		goto b
	}
	cH = fV
	goto I
K:
	cJ = 0
	cK = base.B2i32(cJ <= z)
	if cK == cJ {
		goto cC
	}
	cL = z
cD:
	bI = cK
	A = cL
	goto L
cC:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cL = fX
	goto cD
M:
	m.StepsLeft = c - 1
	fZ = Fn2371(m, d, f)
	a = m.M
	c = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = bI
		o = aa
		p = I
		q = x
		r = A
		s = T
		t = L
		u = ab
		v = H
		w = 3
		goto a
	}
	B = fZ
	goto N
O:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM + 1
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	cN = 0
	cO = base.B2i32(B == cN)
	if cO == cN {
		goto cE
	}
	cQ = cO
cF:
	bJ = cQ
	au = f2
	e = cM
	goto P
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	cQ = cP
	goto cF
Q:
	m.StepsLeft = c - 1
	f5 = Fn2283(m, b, 120, e, 0, au, B, -9)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = bJ
		p = I
		q = x
		r = A
		s = au
		t = L
		u = e
		v = H
		w = 4
		goto a
	}
	bK = f5
	goto R
S:
	m.StepsLeft = c - 1
	Fn2284(m, d, K, x, I, 113)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = bK
		p = I
		q = x
		r = A
		s = au
		t = L
		u = e
		v = H
		w = 5
		goto a
	}
	goto T
U:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+112))
	av = base.B2i32(cR < ga)
	a0 = cR
	goto V
W:
	cS = gb
	goto X
Y:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 6) != 0 {
		goto cG
	}
	bL = a0
cH:
	gf = m.G1
	if gf == 0 {
		cX = av
		cY = I
		Q = bL
		goto ac
	}
	a1 = bL
	goto Z
cG:
	cT = 0
	m.StepsLeft = c - 1
	gd = Fn1852(m, b, 35, K, cT, cT)
	a = m.M
	c = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = av
		p = I
		q = x
		r = A
		s = a0
		t = L
		u = e
		v = H
		w = 6
		goto a
	}
	bL = gd
	goto cH
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = cU + a1*20
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aw))) = 35
	cV = cU
	cW = aw
	goto ab
ad:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if cZ == 0 {
		goto cI
	}
	c1 = cZ - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(c1)
	gj = *(*int32)(unsafe.Add(a, uint32(c1&255<<2+d)+132))
	c2 = gj
cJ:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if c3 != 0 {
		goto cK
	}
	c4 = d
cL:
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(c4)+20)) = uint8(gk)
	a2 = as + 12
	g = c2
	goto ae
cI:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c0 = gi + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c0
	c2 = c0
	goto cJ
cK:
	c4 = c3
	goto cL
af:
	bM = 0
	m.StepsLeft = c - 1
	gm = Fn2433(m, d, f, K, g, bM, a2, bM, bM)
	a = m.M
	c = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = a2
		p = g
		q = x
		r = A
		s = Q
		t = L
		u = e
		v = H
		w = 7
		goto a
	}
	c5 = gm
	goto ag
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a3 = c6
	ax = base.B2i32(c6 < gq)
	goto ai
aj:
	c7 = gr
	goto ak
al:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 8) != 0 {
		goto cM
	}
	bN = a3
cN:
	gv = m.G1
	if gv == 0 {
		dc = bN
		dd = ax
		goto ap
	}
	a4 = bN
	goto am
cM:
	m.StepsLeft = c - 1
	gt = Fn1852(m, b, 141, e, g, 0)
	a = m.M
	c = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = a3
		p = g
		q = x
		r = A
		s = Q
		t = ax
		u = e
		v = H
		w = 8
		goto a
	}
	bN = gt
	goto cN
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = c8 + a4*20
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ac))) = 141
	da = ac
	db = c8
	goto ao
aq:
	de = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a5 = de
	a6 = base.B2i32(de == 0)
	goto ar
as:
	ad = a5
	ae = a6
	af = H
	dg = H
	goto at
au:
	dh = gy
	goto av
aw:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(h == 9) != 0 {
		goto cO
	}
cP:
	gE = m.G1
	if gE == 0 {
		bP = ad
		bQ = ae
		bR = af
		goto e
	}
	goto ax
cO:
	m.StepsLeft = c - 1
	Fn2431(m, ad, af, ae)
	a = m.M
	c = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = ad
		p = g
		q = x
		r = A
		s = Q
		t = ae
		u = e
		v = af
		w = 9
		goto a
	}
	goto cP
ay:
	gG = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	di = gG + ae<<2
	dj = *(*int32)(unsafe.Add(a, uint32(af)+108))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	dk = di
	dl = dj
	goto az
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = dm
	ay = Q + 1
	C = base.B2i32(dm < gI)
	goto aB
aC:
	dn = gJ
	goto aD
aE:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(h == 10) != 0 {
		goto cQ
	}
	bS = a7
cR:
	gN = m.G1
	if gN == 0 {
		dq = bS
		goto aI
	}
	a8 = bS
	goto aF
cQ:
	m.StepsLeft = c - 1
	gL = Fn1852(m, b, 39, K, ay, 0)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = a7
		p = g
		q = x
		r = A
		s = Q
		t = ay
		u = e
		v = C
		w = 10
		goto a
	}
	bS = gL
	goto cR
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8 + 1
	gP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = gP + a8*20
	do = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ag))) = 39
	dp = ag
	goto aH
aJ:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+83)))
	if gS != 0 {
		goto cS
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ds = gT + Q*20
cT:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dr
	ah = dr
	y = K + 1
	D = base.B2i32(0 <= z)
	goto aK
cS:
	ds = 18698504
	goto cT
aL:
	dt = D
	goto aM
aN:
	du = gU
	goto aO
aP:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(h == 11) != 0 {
		goto cU
	}
	bT = ah
cV:
	g0 = m.G1
	if g0 == 0 {
		U = bT
		goto f
	}
	a9 = bT
	goto aQ
cU:
	m.StepsLeft = c - 1
	gY = Fn1852(m, b, 149, A, x, 0)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = ah
		p = g
		q = x
		r = A
		s = y
		t = D
		u = e
		v = C
		w = 11
		goto a
	}
	bT = gY
	goto cV
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = g2 + a9*20
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ai))) = 149
	dw = ai
	goto aS
aT:
	m.StepsLeft = c - 1
	g4 = Fn2283(m, b, 114, y, A, x, B, -9)
	a = m.M
	c = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = U
		p = g
		q = x
		r = A
		s = y
		t = D
		u = e
		v = C
		w = 12
		goto a
	}
	dx = g4
	goto aU
aV:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dy = 0
	dz = base.B2i32(ba <= dy)
	if dz == dy {
		goto cW
	}
	dD = dz
	dE = A
cX:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	az = base.B2i32(ba < g8)
	bb = dD
	bc = ba
	bd = dE
	goto aW
cW:
	dA = ba * 20
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dB = dA + g7 - 18
	if 0 <= z {
		goto cY
	}
	dC = 1
cZ:
	*(*uint16)(unsafe.Add(a, uint32(dB))) = uint16(dC)
	dD = dB
	dE = dA
	goto cX
cY:
	dC = 17
	goto cZ
aX:
	dF = g9
	goto aY
aZ:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 13) != 0 {
		goto c0
	}
	bU = bc
c1:
	hd = m.G1
	if hd == 0 {
		dK = az
		aB = bb
		J = bU
		goto a3
	}
	be = bU
	goto a0
c0:
	dG = 0
	m.StepsLeft = c - 1
	hb = Fn1852(m, b, 33, e, dG, dG)
	a = m.M
	c = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		i = d
		j = f
		k = az
		l = b
		n = bb
		o = U
		p = g
		q = bc
		r = bd
		s = y
		t = D
		u = e
		v = C
		w = 13
		goto a
	}
	bU = hb
	goto c1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = dH + be*20
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aA))) = 33
	dI = dH
	dJ = aA
	goto a2
a4:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	bf = base.B2i32(hg == 0)
	goto a5
a6:
	if bf != 0 {
		eb = bf
		ec = aB
		ed = U
		ee = bd
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aC = base.B2i32(dL < hi)
	bg = dL
	goto a7
a8:
	dM = hj
	goto a9
ba:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 14) != 0 {
		goto c2
	}
	bV = bg
c3:
	hn = m.G1
	if hn == 0 {
		dS = aC
		dT = aB
		R = bV
		goto be
	}
	bh = bV
	goto bb
c2:
	dN = 0
	dO = 1
	m.StepsLeft = c - 1
	hl = Fn1852(m, b, 9, dN, dO, dN)
	a = m.M
	c = m.StepsLeft
	hm = m.G1
	if hm == dO {
		i = d
		j = f
		k = aC
		l = b
		n = aB
		o = U
		p = g
		q = J
		r = bg
		s = y
		t = D
		u = e
		v = C
		w = 14
		goto a
	}
	bV = hl
	goto c3
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh + 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bi = dP + bh*20
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bi))) = 9
	dQ = dP
	dR = bi
	goto bd
bf:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = dU
	aD = base.B2i32(dU < hr)
	aj = hq
	goto bg
bh:
	dV = hs
	goto bi
bj:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(h == 15) != 0 {
		goto c4
	}
	b1 = aD
c5:
	ib = m.G1
	if ib == 0 {
		b2 = b1
		goto bn
	}
	d4 = b1
	goto bk
c4:
	bW = 0
	hu = m.G1
	if hu == 2 {
		goto c6
	}
	O = b
	bj = 133
	bk = e
	bl = R
	bm = g
	bX = aj
	dW = bW
c7:
	hG = m.G1
	if hG == 2 {
		goto c8
	}
	dX = bW
c9:
	hN = m.G1
	hO = m.G1
	if hO != 0 {
		goto da
	}
	dY = *(*int32)(unsafe.Add(a, uint32(O)+108))
	hP = *(*int32)(unsafe.Add(a, uint32(O)+112))
	bn = dY
	dZ = base.B2i32(dY < hP)
db:
	if dZ != 0 {
		goto dc
	}
	d0 = 1
dd:
	if d0 != 0 {
		goto de
	}
	bo = bn
df:
	hU = m.G1
	if hU == 0 {
		goto dg
	}
dh:
	b0 = bo
di:
	hW = m.G1
	if hW == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ia = m.G1
	if ia == 1 {
		i = d
		j = f
		k = V
		l = b
		n = aD
		o = aj
		p = g
		q = J
		r = R
		s = y
		t = D
		u = e
		v = C
		w = 15
		goto a
	}
	b1 = d3
	goto c5
c6:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 28
	hy = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(W)))
	hA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(W)+24))
	O = hz
	bj = hA
	bk = hB
	bl = hC
	bm = hD
	bX = hE
	dW = hF
	goto c7
dk:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = O
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = bn
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 28
	d3 = 0
	goto h
c8:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dX = hM
	goto c9
da:
	bn = dW
	dZ = bW
	goto db
dc:
	d0 = hN
	goto dd
de:
	hQ = m.G1
	d1 = 0
	if base.B2i32(hQ == d1)|base.B2i32(dX == d1) != 0 {
		goto dl
	}
	bY = bn
dm:
	hT = m.G1
	if hT == 0 {
		b0 = bY
		goto di
	}
	bo = bY
	goto df
dl:
	m.StepsLeft = c - 1
	hR = Fn1852(m, O, bj, bk, bl, bm)
	a = m.M
	c = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto dk
	}
	bY = hR
	goto dm
dg:
	*(*int32)(unsafe.Add(a, uint32(O)+108)) = bo + 1
	hV = *(*int32)(unsafe.Add(a, uint32(O)+104))
	X = hV + bo*20
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bk
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(bZ)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(bZ)
	goto dh
dj:
	hX = *(*int32)(unsafe.Add(a, uint32(O)))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+83)))
	if hY == 0 {
		goto dn
	}
do:
	d3 = b0
	goto h
dn:
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+104))
	d2 = hZ + b0*20
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = bX
	h0 = 253
	*(*uint8)(unsafe.Add(a, uint32(d2)+1)) = uint8(h0)
	goto do
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = id + V*20
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ak))) = 64901
	d5 = ak
	goto bm
bo:
	m.StepsLeft = c - 1
	Fn2511(m, d, 2, f)
	a = m.M
	c = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		i = d
		j = f
		k = V
		l = b
		n = b2
		o = aj
		p = g
		q = J
		r = R
		s = y
		t = D
		u = e
		v = C
		w = 16
		goto a
	}
	goto bp
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d7 = 18698504
	ii = *(*int32)(unsafe.Add(a, uint32(b)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+83)))
	if ij != 0 {
		goto dp
	}
	d8 = R * 20
	ik = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d9 = d8
	ea = d8 + ik
dq:
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = d6
	N = V
	aE = d6
	S = d7
	P = d9
	goto bu
dp:
	d9 = R
	ea = d7
	goto dq
bs:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ef != 0 {
		goto dr
	}
	b3 = d
ds:
	im = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+27)))
	in = im | 2
	*(*uint16)(unsafe.Add(a, uint32(b3)+27)) = uint16(in)
	eg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = eg
	ei = eg
	goto bt
dr:
	b3 = ef
	goto ds
bv:
	ej = P
	goto bw
bx:
	ek = io
	goto by
bz:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(h == 17) != 0 {
		goto dt
	}
	b4 = aE
du:
	iu = m.G1
	if iu == 0 {
		b5 = b4
		goto bD
	}
	bp = b4
	goto bA
dt:
	m.StepsLeft = c - 1
	is = Fn1852(m, b, 134, e, g, y)
	a = m.M
	c = m.StepsLeft
	it = m.G1
	if it == 1 {
		i = d
		j = f
		k = N
		l = b
		n = aE
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 17
		goto a
	}
	b4 = is
	goto du
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	iw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	al = iw + bp*20
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(al))) = 134
	el = al
	goto bC
bE:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	bq = iy & 2
	goto bF
bG:
	if bq != 0 {
		b7 = bq
		am = b5
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	br = em
	aF = base.B2i32(em < iA)
	goto bH
bI:
	en = iB
	goto bJ
bK:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(h == 18) != 0 {
		goto dv
	}
	b6 = br
dw:
	iF = m.G1
	if iF == 0 {
		b7 = b6
		am = aF
		goto g
	}
	bs = b6
	goto bL
dv:
	eo = 0
	m.StepsLeft = c - 1
	iD = Fn1852(m, b, 139, y, eo, eo)
	a = m.M
	c = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		i = d
		j = br
		k = N
		l = b
		n = aF
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 18
		goto a
	}
	b6 = iD
	goto dw
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs + 1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = ep + bs*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aG))) = 139
	eq = aG
	er = ep
	goto bN
bO:
	bt = b7
	et = am
	goto bP
bQ:
	eu = iH
	goto bR
bS:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(h == 19) != 0 {
		goto dx
	}
	b8 = bt
dy:
	iN = m.G1
	if iN == 0 {
		ex = b8
		goto bW
	}
	bu = b8
	goto bT
dx:
	m.StepsLeft = c - 1
	iL = Fn1852(m, b, 140, y, g, 0)
	a = m.M
	c = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		i = d
		j = bt
		k = N
		l = b
		n = am
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 19
		goto a
	}
	b8 = iL
	goto dy
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu + 1
	iP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = iP + bu*20
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = ev
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(an))) = 140
	ew = an
	goto bV
bX:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bv {
		goto dz
	}
dA:
	if g == 0 {
		bw = bv
		b9 = am
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aH) {
		bw = bv
		b9 = aH
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aH<<2+d)+132)) = g
	iT = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = iU
	b9 = aH
i:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = base.B2i32(bw < iV)
	Z = bw
	aJ = b9
	goto bY
dz:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iS = 16
	*(*uint16)(unsafe.Add(a, uint32(iR+bv*20-18))) = uint16(iS)
	goto dA
bZ:
	ey = iW
	goto b0
b1:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 20) != 0 {
		goto dB
	}
	ca = aI
dC:
	i0 = m.G1
	if i0 == 0 {
		eE = ca
		eF = g
		goto b5
	}
	ez = ca
	goto b2
dB:
	m.StepsLeft = c - 1
	iY = Fn1852(m, b, 37, e, N, 0)
	a = m.M
	c = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		i = aI
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 20
		goto a
	}
	ca = iY
	goto dC
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	eA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ao = eA + Z*20
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = eB
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ao))) = 37
	eC = eA
	eD = ao
	goto b4
b6:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+83)))
	if i4 != 0 {
		goto dD
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eG = i5 + J*20
dE:
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = cb
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aK = base.B2i32(cb < i6)
	ap = cb
	goto b7
dD:
	eG = 18698504
	goto dE
b8:
	eH = i7
	goto b9
ca:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(h == 21) != 0 {
		goto dF
	}
	cc = aK
dG:
	jb = m.G1
	if jb == 0 {
		eN = cc
		eO = J
		goto ce
	}
	eJ = cc
	goto cb
dF:
	eI = 0
	m.StepsLeft = c - 1
	i9 = Fn1852(m, b, 123, K, eI, eI)
	a = m.M
	c = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		i = aK
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = ap
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 21
		goto a
	}
	cc = i9
	goto dG
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aL = eK + ap*20
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aL))) = 123
	eL = eK
	eM = aL
	goto cd
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	je = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aM = base.B2i32(eP < je)
	aq = eP
	goto cg
ch:
	eQ = jf
	goto ci
cj:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(h == 22) != 0 {
		goto dH
	}
	cd = aM
dI:
	jj = m.G1
	if jj == 0 {
		ce = cd
		eW = aq
		goto cn
	}
	eS = cd
	goto ck
dH:
	eR = 0
	m.StepsLeft = c - 1
	jh = Fn1852(m, b, 123, y, eR, eR)
	a = m.M
	c = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		i = aM
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = ap
		q = aq
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 22
		goto a
	}
	cd = jh
	goto dI
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	eT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aN = eT + aq*20
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aN))) = 123
	eU = eT
	eV = aN
	goto cm
co:
	bx = eW
	eY = ce
	goto cp
cq:
	eZ = jl
	goto cr
cs:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(h == 23) != 0 {
		goto dJ
	}
dK:
	jr = m.G1
	if jr == 0 {
		goto b
	}
	goto ct
dJ:
	e0 = 0
	m.StepsLeft = c - 1
	jp = Fn1852(m, b, 123, e, e0, e0)
	a = m.M
	c = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		i = ce
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = ap
		q = bx
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 23
		goto a
	}
	goto dK
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx + 1
	jt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = jt + bx*20
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(by))) = 123
	goto b
cv:
	m.G0 = as + 16
	goto cw
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, c, W, X, Y, Z, aa, ab, ac, d, g int32
	var l, u, v, w, x, ad, ae, af, ag, ah, ai, aj, y, ak, z, n int32
	var o, al, p, A, am, q, B, C, D, E, F, i, G, r, an, H int32
	var I, ao, J, ap, K, aq, ar, j, s, as, L, N, at, au, k, av int32
	var O, t, P, aw, Q, e, ax, ay, az, aA, aB, aC, aD, f, aE, aF int32
	var aG int32
	h = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	d = l0
	g = l1
	l = l2
	u = h
	v = h
	w = h
	x = h
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	y = h
e:
	ak = m.G1
	if ak == 0 {
		goto f
	}
	n = u
	o = v
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	C = n
	D = o
	E = x
i:
	F = C
	i = D
	G = w
	r = E
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an == 0 {
		goto k
	}
	j = F
	s = G
l:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(y == L) != 0 {
		goto m
	}
	k = j
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	Q = k
p:
	e = Q
a:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = W
	g = ac
	l = X
	u = Y
	v = Z
	w = aa
	x = ab
	goto c
r:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = N
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 28
	m.StepsLeft = b
	return 0
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = aj
	goto e
f:
	z = 0
	n = z
	o = base.B2i32(d|g == z)
	goto g
h:
	if o != 0 {
		e = n
		goto a
	}
	p = 1
	if d == 0 {
		e = p
		goto a
	}
	if g == 0 {
		e = p
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != am {
		e = p
		goto a
	}
	q = 0
	if A <= q {
		e = q
		goto a
	}
	B = 0
	C = q
	D = B
	E = B
	goto i
k:
	H = d + i
	I = 16
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	J = g + i
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	if ao == ap {
		K = 8
		aq = *(*int32)(unsafe.Add(a, uint32(J+K)))
		ar = *(*int32)(unsafe.Add(a, uint32(H+K)))
		j = ar
		s = aq
		goto l
	}
	m.StepsLeft = b
	return 1
m:
	N = 0
	m.StepsLeft = b - 1
	at = Fn2466(m, N, j, s, l)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto r
	}
	k = at
	goto n
o:
	if k != 0 {
		e = k
		goto a
	}
	O = 0
	t = r + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = base.B2i32(t < P)
	if t < P {
		F = O
		i = i + 16
		G = aw
		r = t
		goto j
	}
	Q = O
	goto p
q:
	m.StepsLeft = b
	return e
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, eV, eW, eX, eY, eZ, r, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, Q, c, d, s, cS, bR, bS, w, bT, n, fa, fb, fc, fd, fe int32
	var ff, fg, z, fh, cT, cU, cV, aW, fi, cW, cX, bU, fj, cY, fk, fl int32
	var fm, fn, fo, R, fp, fq, fr, fs, ft, fu, fv, an, S, cZ, aD, c0 int32
	var c1, c2, fw, fx, fy, fz, fA, fB, fC, x, fD, fE, c3, fF, bV, ao int32
	var fG, fH, fI, c4, c5, fJ, aX, aY, aZ, fK, c6, c7, fL, fM, c8, fN int32
	var c9, da, bW, bX, a0, fO, db, fP, aE, bY, a1, o, p, fQ, fR, bZ int32
	var b0, fS, dc, b1, fT, a2, aF, a3, T, fU, fV, dd, fW, e, fX, fY int32
	var ap, a4, fZ, de, f0, f1, f2, b2, df, aG, a5, f3, f4, b3, dg, b4 int32
	var b5, f5, b6, f6, f7, f8, f9, ga, b7, gb, gc, gd, f, dh, di, ge int32
	var gf, gg, gh, gi, gj, gk, b8, gl, dj, U, b9, gm, a6, gn, gp, gq int32
	var dk, dl, dm, a7, a8, gr, dn, do, gs, gt, ca, gu, dp, gv, gw, gx int32
	var gy, gz, dq, dr, aH, cb, gA, gB, gC, gD, gE, gF, ds, gG, a9, gH int32
	var gI, dt, ba, gJ, gK, du, cc, gL, dv, dw, dx, gM, gN, gO, gP, gQ int32
	var gR, cd, gS, gT, gU, dy, gV, dz, gW, gX, dA, y, ce, gY, aq, V int32
	var gZ, dB, dC, dD, dE, cf, dF, cg, g0, dG, g1, g2, dH, g3, dI, dJ int32
	var dK, aI, A, g4, dL, g5, dM, dN, ch, g6, g7, g8, ci, dO, g9, dP int32
	var W, ar, as, at, X, ha, hb, hc, hd, bb, he, B, C, D, E, F int32
	var G, H, hf, hg, hh, hi, hj, hk, Y, hl, hm, hn, dQ, ho, cj, hp int32
	var i, ck, hq, dR, dS, dT, au, av, aJ, q, hr, hs, dU, cl, ht, dV int32
	var hu, aw, ax, bc, hv, dW, dX, aK, bd, hw, hx, be, hy, hz, dY, hA int32
	var cm, hB, hC, dZ, cn, hD, bf, hE, hF, bg, hG, hH, hI, bh, hJ, hK int32
	var co, hL, aL, hM, hN, hO, d0, hP, d1, d2, d3, d4, I, cp, cq, hQ int32
	var cr, aM, aN, ay, hR, cs, hS, d5, d6, az, aA, d7, d8, d9, hT, ea int32
	var eb, aO, bi, J, hU, hV, bj, ec, ed, ct, hW, bk, hX, bl, hY, hZ int32
	var h0, h1, bm, aP, bn, aQ, h2, ee, h3, h4, bo, h5, h6, bp, bq, br int32
	var bs, h7, ef, Z, aR, cu, cv, aB, h8, K, bt, bu, cw, bv, eg, cx int32
	var cy, cz, bw, eh, aS, aT, ei, ej, ek, el, em, bx, by, bz, bA, bB int32
	var bC, bD, h9, cA, cB, cC, en, eo, ep, eq, ia, cD, er, bE, bF, bG int32
	var cE, ib, ic, es, l, h, L, N, t, O, u, id, bH, et, ie, bI int32
	var cF, j, ig, ih, ii, bJ, bK, ij, ik, il, cG, im, eu, ev, ew, in int32
	var io, ip, bL, bM, iq, ir, is, cH, it, iu, iv, bN, cI, iw, aU, ix int32
	var iy, iz, iA, iB, aa, iC, iD, iE, iF, iG, iH, iI, ab, aC, cJ, ex int32
	var ey, ez, eA, iJ, iK, iL, iM, iN, iO, iP, eB, iQ, eC, cK, cL, iR int32
	var cM, eD, iS, cN, eE, eF, eG, eH, eI, aV, eJ, cO, iT, eK, eL, iU int32
	var eM, iV, eN, iW, iX, bO, cP, iY, eO, eP, iZ, i0, bP, i1, eQ, cQ int32
	var eR, i2, eS, ac, i3, i4, i5, i6, i7, i8, i9, ad, ja, jb, jc, cR int32
	var jd, eT, je, bQ, jf, jg, jh, ji, eU, jj, P, jk, g, jl, ae, af int32
	var ag, ah, ai, aj, ak, al, am, jm, jn, jo, jp, jq, jr, v, js, jt int32
	var ju int32
	var jv, jw int64
	k = 0
	eV = m.G1
	if eV == 2 {
		goto x
	}
	Q = l0
	c = l1
	d = l2
	s = l3
	cS = k
	bR = k
	bS = k
	w = k
	bT = k
	n = k
y:
	fa = m.G1
	if fa == 2 {
		goto z
	}
	z = k
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	aW = cS
C:
	fi = m.G1
	if fi == 0 {
		goto D
	}
	bU = aW
E:
	fj = m.G1
	cY = 0
	if base.B2i32(fj == cY)|base.B2i32(z == cY) != 0 {
		goto F
	}
	cj = Q
G:
	hp = m.G1
	if hp == 0 {
		goto H
	}
	i = cj
	ck = bU
m:
	hq = m.G1
	if hq == 0 {
		goto I
	}
	au = ck
	av = bR
	aJ = bS
	q = bT
J:
	hr = m.G1
	if hr == 0 {
		goto K
	}
	aw = au
	ax = av
	bc = aJ
L:
	hv = m.G1
	if hv == 0 {
		goto M
	}
	aK = ax
	bd = bc
N:
	hw = m.G1
	if hw == 0 {
		goto O
	}
	be = aw
P:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
	cm = be
R:
	hB = m.G1
	if hB == 0 {
		goto S
	}
	dZ = cm
T:
	cn = dZ
U:
	hD = m.G1
	if hD != 0 {
		goto V
	}
	bf = base.B2i32(cn&255 != 114)
W:
	hE = m.G1
	if hE == 0 {
		goto X
	}
	bg = bf
Y:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(z == 2) != 0 {
		goto Z
	}
	bh = bg
aa:
	hJ = m.G1
	if hJ == 0 {
		goto ab
	}
	co = bh
n:
	hL = m.G1
	if hL == 0 {
		goto ac
	}
	d1 = co
	d2 = aK
	d3 = w
ad:
	d4 = d1
	I = d2
	cp = bd
	cq = d3
ae:
	hQ = m.G1
	if hQ == 0 {
		goto af
	}
	aM = d4
	aN = cp
	ay = cq
ag:
	hR = m.G1
	if hR == 0 {
		goto ah
	}
	d5 = I
	d6 = aN
ai:
	az = aM
	aA = d5
	d7 = d6
	d8 = ay
	d9 = n
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = m.G1
	if hT == 0 {
		goto ak
	}
	aO = d7
	bi = d8
	J = d9
al:
	hU = m.G1
	if hU == 0 {
		goto am
	}
	bm = az
	aP = aA
	bn = aO
	aQ = bi
an:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(z == 3) != 0 {
		goto ao
	}
	bo = bm
ap:
	h5 = m.G1
	if h5 == 0 {
		goto aq
	}
	bp = bo
	bq = aP
	br = bn
	bs = aQ
o:
	h7 = m.G1
	if h7 == 0 {
		goto ar
	}
	Z = bp
	aR = bq
	cu = br
	cv = bs
	aB = J
p:
	h8 = m.G1
	if h8 == 0 {
		goto as
	}
	ej = Z
	ek = aR
	el = cu
	em = cv
at:
	bx = i
	by = c
	bz = ej
	bA = ek
	bB = el
	bC = em
	bD = aB
i:
	h9 = m.G1
	if h9 == 0 {
		goto au
	}
	cA = bx
	cB = by
	cC = bz
	en = bA
	eo = bB
	ep = bC
	eq = bD
av:
	ia = m.G1
	if ia == 0 {
		goto aw
	}
	l = cA
	h = cB
	L = cC
	N = en
	t = eo
	O = ep
	u = eq
c:
	id = m.G1
	if id == 0 {
		goto ax
	}
	bI = L
	cF = N
	j = O
ay:
	ig = m.G1
	if ig == 0 {
		goto az
	}
	bJ = bI
	bK = cF
aA:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(z == 4) != 0 {
		goto aB
	}
	cG = bJ
aC:
	im = m.G1
	if cG != 0 {
		goto aD
	}
	eu = 1
aE:
	if eu == 0 {
		g = j
		goto a
	}
	ev = cG
	ew = bK
aF:
	in = m.G1
	if in == 0 {
		goto aG
	}
	bL = ev
	bM = ew
aH:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(z == 5) != 0 {
		goto aI
	}
	cH = l
aJ:
	it = m.G1
	if it == 0 {
		goto aK
	}
	bN = cH
	cI = bL
aL:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(z == 6) != 0 {
		goto aM
	}
	eT = bN
aN:
	je = m.G1
	if je == 0 {
		goto aO
	}
aP:
	P = j
d:
	jk = m.G1
	if jk == 0 {
		goto aQ
	}
	g = P
a:
	jl = m.G1
	if jl == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 40
	eZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	e1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Q = e0
	c = e9
	d = e1
	s = e2
	cS = e3
	bR = e4
	bS = e5
	w = e6
	bT = e7
	n = e8
	goto y
e:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = am
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = al
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 40
	m.StepsLeft = b
	return 0
z:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	z = fg
	goto A
B:
	cT = 0
	if d != 0 {
		goto aS
	}
	cU = cT
aT:
	if cU == 0 {
		goto aU
	}
	aW = base.B2i32(Q == 0)
	goto C
aS:
	cU = base.B2i32(c != cT)
	goto aT
aU:
	if c != d {
		goto aV
	}
	cV = 0
aW:
	m.StepsLeft = b
	return cV
aV:
	cV = 2
	goto aW
D:
	if aW != 0 {
		i = Q
		ck = aW
		goto m
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cX = base.B2i32(cW != 157)
	if cW != 157 {
		i = Q
		ck = cX
		goto m
	}
	bU = cX
	goto E
F:
	fk = m.G1
	if fk == 2 {
		goto aX
	}
	an = d
	S = Q
	cZ = k
	aD = c
	c0 = k
	c1 = k
	c2 = k
aY:
	fw = m.G1
	if fw == 2 {
		goto aZ
	}
	x = k
a0:
	fD = m.G1
	if fD == 0 {
		goto a1
	}
	bV = c0
	ao = c2
a2:
	fG = m.G1
	if fG == 0 {
		goto a3
	}
	aX = cZ
	aY = bV
	aZ = c1
a4:
	fK = m.G1
	c6 = 0
	if base.B2i32(fK == c6)|base.B2i32(x == c6) != 0 {
		goto a5
	}
	c8 = an
a6:
	fN = m.G1
	if fN == 0 {
		goto a7
	}
	aE = c8
	bY = aX
	a1 = aD
	o = aY
	p = aZ
a8:
	fQ = m.G1
	if fQ == 0 {
		goto a9
	}
	a2 = aE
	aF = S
	a3 = bY
	T = a1
ba:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(x == 1) != 0 {
		goto bb
	}
	e = a2
bc:
	fX = m.G1
	if fX == 0 {
		goto bd
	}
	ap = aF
	a4 = a3
be:
	fZ = m.G1
	if a4 != 0 {
		goto bf
	}
	de = 1
bg:
	if de != 0 {
		goto bh
	}
bi:
	f2 = m.G1
	if f2 == 0 {
		goto bj
	}
	aG = ap
	a5 = a4
bk:
	f3 = m.G1
	if f3 == 0 {
		goto bl
	}
	b4 = aG
	b5 = T
bm:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(x == 3) != 0 {
		goto bn
	}
	dz = b4
bo:
	gW = m.G1
	if gW == 0 {
		goto bp
	}
	dA = dz
bq:
	y = dA
	ce = b5
q:
	gY = m.G1
	if gY == 0 {
		goto br
	}
	aq = a5
	V = ce
bs:
	gZ = m.G1
	if gZ == 0 {
		goto bt
	}
	cg = y
bu:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(x == 4) != 0 {
		goto bv
	}
	dH = cg
bw:
	g3 = m.G1
	if g3 == 0 {
		goto bx
	}
	dJ = dH
	dK = V
by:
	aI = dJ
	A = dK
g:
	g4 = m.G1
	if g4 == 0 {
		goto bz
	}
	ch = aI
bA:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(x == 5) != 0 {
		goto bB
	}
	ci = ch
bC:
	if ci != 0 {
		goto bD
	}
	dO = 0
bE:
	g9 = m.G1
	if g9 != 0 {
		goto bF
	}
	dP = dO
bG:
	W = e
	ar = ci
	as = aq
	at = A
	X = dP
h:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(x == 6) != 0 {
		goto bH
	}
bI:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(x == 7) != 0 {
		goto bJ
	}
bK:
	bb = X
j:
	he = m.G1
	if he == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ho = m.G1
	if ho == 1 {
		ae = Q
		af = c
		ag = bU
		ah = bR
		ai = bS
		aj = w
		ak = bT
		al = n
		am = 0
		goto e
	}
	cj = dQ
	goto G
aX:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 28
	fo = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(R)))
	fq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(R)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	an = fv
	S = fp
	cZ = fq
	aD = fu
	c0 = fr
	c1 = fs
	c2 = ft
	goto aY
b:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = H
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = C
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = ao
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 28
	dQ = 0
	goto r
aZ:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	x = fC
	goto a0
a1:
	fE = m.G0
	c3 = fE - 16
	m.G0 = c3
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bV = base.B2i32(fF != 157)
	ao = c3
	goto a2
a3:
	if bV == 0 {
		goto bM
	}
bN:
	c4 = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+34)))
	if fJ&128 != 0 {
		bb = c4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 0
	aX = ao + 12
	aY = c4
	aZ = c5
	goto a4
bM:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(an)+32)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+32)))
	if fH == fI {
		bb = 0
		goto j
	}
	goto bN
a5:
	c7 = 1
	m.StepsLeft = b - 1
	fL = Fn1877(m, aZ, an, c7, 65, aX)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == c7 {
		B = an
		C = S
		D = aX
		E = aD
		F = aY
		G = aZ
		H = 0
		goto b
	}
	c8 = fL
	goto a6
a7:
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if c9 == 0 {
		bb = aY
		goto j
	}
	da = 1
	bW = int32(*(*int16)(unsafe.Add(a, uint32(aD)+32)))
	if 31 < bW {
		goto bO
	}
	bX = da << (uint(bW-da) % 32)
bP:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(a0)+220))
	*(*int32)(unsafe.Add(a, uint32(a0)+220)) = bX | fO
	db = *(*int32)(unsafe.Add(a, uint32(a0)+224))
	*(*int32)(unsafe.Add(a, uint32(a0)+224)) = db & (bX ^ -1)
	fP = *(*int32)(unsafe.Add(a, uint32(S)+260))
	aE = fP
	bY = db
	a1 = bW
	o = 2
	p = c9
	goto a8
bO:
	bX = -2147483648
	goto bP
a9:
	if aE == 0 {
		goto bQ
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aE)+100))
	bZ = fR + a1*40
	b0 = bZ - 24
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	dc = 0
	b1 = base.B2i32(fS&1 == dc)
	if b1 == dc {
		goto bR
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aE)))
	a2 = fT
	aF = bZ
	a3 = b1
	T = b0
	goto ba
bQ:
	W = 0
	ar = S
	as = bY
	at = a1
	X = o
	goto h
bR:
	W = 0
	ar = bZ
	as = b1
	at = b0
	X = o
	goto h
bb:
	m.StepsLeft = b - 1
	fV = Fn1733(m, a2)
	a = m.M
	b = m.StepsLeft
	dd = 1
	fW = m.G1
	if fW == dd {
		B = a2
		C = aF
		D = a3
		E = T
		F = o
		G = p
		H = dd
		goto b
	}
	e = fV
	goto bc
bd:
	if e != 0 {
		fY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
		ap = aF - 40
		a4 = base.B2i32(fY&144 == 0)
		goto be
	}
	W = 0
	ar = aF
	as = a3
	at = T
	X = o
	goto h
bf:
	de = fZ
	goto bg
bh:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(x == 2) != 0 {
		goto bS
	}
bT:
	goto bi
bS:
	m.StepsLeft = b - 1
	Fn1724(m, e)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		B = e
		C = ap
		D = a4
		E = T
		F = o
		G = p
		H = 2
		goto b
	}
	goto bT
bj:
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	jv = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(e))) = jw
	df = b2 & -4097
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(df)
	aG = df
	a5 = base.B2i32(b2&18 == 0)
	goto bk
bl:
	if a5 != 0 {
		y = aG
		ce = T
		goto q
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	b3 = f4 & 32
	if b3 != 0 {
		y = aG
		ce = b3
		goto q
	}
	dg = aG | 16384
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(dg)
	b4 = dg
	b5 = b3
	goto bm
bn:
	b6 = 0
	f6 = m.G1
	if f6 == 2 {
		goto bU
	}
	f = e
	dh = b6
	di = b6
bV:
	ge = m.G1
	if ge == 2 {
		goto bW
	}
	b8 = b6
bX:
	gl = m.G1
	if gl == 0 {
		goto bY
	}
	U = dh
	b9 = di
bZ:
	gm = m.G1
	if gm == 0 {
		goto b0
	}
	a6 = b9
b1:
	gn = m.G1
	if gn == 0 {
		goto b2
	}
	a7 = U
	a8 = a6
b3:
	gr = m.G1
	dn = 0
	if base.B2i32(gr == dn)|base.B2i32(b8 == dn) != 0 {
		goto b4
	}
	ca = a8
b5:
	gu = m.G1
	if gu == 0 {
		goto b6
	}
	dr = a7
b7:
	aH = dr
	cb = ca
s:
	gA = m.G1
	if gA == 0 {
		goto b8
	}
b9:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(b8 == 1) != 0 {
		goto ca
	}
	a9 = aH
cb:
	gH = m.G1
	if gH == 0 {
		goto cc
	}
	dt = a9
cd:
	ba = dt
t:
	gJ = m.G1
	if gJ == 0 {
		goto ce
	}
	du = ba
cf:
	cc = du
u:
	gL = m.G1
	if gL == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gV = m.G1
	if gV == 1 {
		B = e
		C = b4
		D = a5
		E = b5
		F = o
		G = p
		H = 3
		goto b
	}
	dz = dy
	goto bo
bU:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(b7)))
	gc = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	f = gb
	dh = gd
	di = gc
	goto bV
w:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = dx
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = f
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = dw
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	dy = 0
	goto v
bW:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	b8 = gk
	goto bX
bY:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	U = dj
	b9 = base.B2i32(dj&18 == 0)
	goto bZ
b0:
	if b9 != 0 {
		ba = U
		goto t
	}
	a6 = base.B2i32(U&1024 == 0)
	goto b1
b2:
	if a6 != 0 {
		aH = U
		cb = a6
		goto s
	}
	gp = *(*int32)(unsafe.Add(a, uint32(f)))
	gq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dk = gp + gq
	if dk <= 0 {
		goto ch
	}
	dm = dk
ci:
	a7 = 7
	a8 = dm
	goto b3
ch:
	dl = 1
	if U&16 == 0 {
		aH = U
		cb = dl
		goto s
	}
	dm = dl
	goto ci
b4:
	do = 1
	m.StepsLeft = b - 1
	gs = Fn1720(m, f, a8, do)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == do {
		dv = a7
		dw = a8
		dx = 0
		goto w
	}
	ca = gs
	goto b5
b6:
	if ca != 0 {
		cc = a7
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if dp != 0 {
		goto cj
	}
ck:
	gx = *(*int32)(unsafe.Add(a, uint32(f)))
	gy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gx + gy
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	dq = gz & -1537
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(dq)
	dr = dq
	goto b7
cj:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryFill(m, gv+gw, int32(0), dp)
	goto ck
b8:
	gB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if gB != 0 {
		goto cl
	}
cm:
	goto b9
cl:
	gC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if gC == gD {
		ba = aH
		goto t
	}
	goto cm
ca:
	m.StepsLeft = b - 1
	gF = Fn1793(m, f)
	a = m.M
	b = m.StepsLeft
	ds = 1
	gG = m.G1
	if gG == ds {
		dv = aH
		dw = cb
		dx = ds
		goto w
	}
	a9 = gF
	goto cb
cc:
	if a9 != 0 {
		cc = a9
		goto u
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	dt = gI
	goto cd
ce:
	gK = ba & 49151
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gK)
	du = 0
	goto cf
cg:
	dy = cc
	goto v
bp:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	dA = gX
	goto bq
br:
	aq = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(y))%64)&1125899907104772 == 0)
	V = y & 63
	goto bs
bt:
	if aq != 0 {
		aI = y
		A = V
		goto g
	}
	dB = 514
	if y&dB == dB {
		goto cn
	}
	cf = y & 1
	if cf != 0 {
		aI = cf
		A = V
		goto g
	}
	dF = cf
co:
	cg = dF
	goto bu
cn:
	dC = y & 1
	if dC != 0 {
		aI = dC
		A = V
		goto g
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	dE = base.B2i32(dD != 1)
	if dD != 1 {
		dF = dE
		goto co
	}
	aI = dE
	A = V
	goto g
bv:
	dG = 1
	m.StepsLeft = b - 1
	g1 = Fn1671(m, e, dG)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == dG {
		B = e
		C = cg
		D = aq
		E = V
		F = o
		G = p
		H = 4
		goto b
	}
	dH = g1
	goto bw
bx:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	dJ = dI
	dK = dI & 63
	goto by
bz:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[12]))))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g5&63)+uint32(_consts[12]))))
	dN = base.B2i32(dL != dM)
	if dL != dM {
		W = e
		ar = dN
		as = aq
		at = A
		X = o
		goto h
	}
	ch = dN
	goto bA
bB:
	m.StepsLeft = b - 1
	g7 = Fn2040(m, e, p, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		B = e
		C = ch
		D = aq
		E = A
		F = o
		G = p
		H = 5
		goto b
	}
	ci = g7
	goto bC
bD:
	dO = 2
	goto bE
bF:
	dP = o
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1781(m, p)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		B = W
		C = ar
		D = as
		E = at
		F = X
		G = p
		H = 6
		goto b
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1781(m, W)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		B = W
		C = ar
		D = as
		E = at
		F = X
		G = p
		H = 7
		goto b
	}
	goto bK
bL:
	m.G0 = ao + 16
	dQ = bb
	goto r
H:
	m.StepsLeft = b
	return cj
I:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = dR | dS
	au = dR
	av = dS
	aJ = base.B2i32(dT&2048 == 0)
	q = dT
	goto J
K:
	if aJ != 0 {
		dV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		hu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		aw = hu
		ax = dV
		bc = base.B2i32(dV == 72)
		goto L
	}
	hs = base.B2i32(au&av&2048 == 0)
	if au&av&2048 == 0 {
		bx = hs
		by = c
		bz = au
		bA = av
		bB = aJ
		bC = w
		bD = n
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ht = base.B2i32(dU == cl)
	if dU == cl {
		P = w
		goto d
	}
	bx = ht
	by = cl
	bz = au
	bA = av
	bB = aJ
	bC = w
	bD = n
	goto i
M:
	if bc == 0 {
		goto cp
	}
	dX = bc
cq:
	aK = base.B2i32(ax != 114)
	bd = dX
	goto N
cp:
	dW = base.B2i32(ax == aw&255)
	if ax == aw&255 {
		d4 = aw
		I = ax
		cp = dW
		cq = w
		goto ae
	}
	dX = dW
	goto cq
O:
	if aK != 0 {
		cn = aw
		goto U
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = hx
	goto P
Q:
	m.StepsLeft = b - 1
	hz = Fn2466(m, i, be, d, s)
	a = m.M
	b = m.StepsLeft
	dY = 1
	hA = m.G1
	if hA == dY {
		ae = i
		af = c
		ag = be
		ah = aK
		ai = bd
		aj = w
		ak = q
		al = n
		am = dY
		goto e
	}
	cm = hz
	goto R
S:
	if !(uint32(cm) < 2) {
		hC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		dZ = hC
		goto T
	}
	m.StepsLeft = b
	return 1
V:
	bf = cn
	goto W
X:
	if bf != 0 {
		co = bf
		goto n
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = hF
	goto Y
Z:
	m.StepsLeft = b - 1
	hH = Fn2466(m, i, c, bg, s)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		ae = i
		af = c
		ag = bg
		ah = aK
		ai = bd
		aj = w
		ak = q
		al = n
		am = 2
		goto e
	}
	bh = hH
	goto aa
ab:
	hK = base.B2i32(2 <= uint32(bh))
	if 2 <= uint32(bh) {
		co = hK
		goto n
	}
	m.StepsLeft = b
	return 1
ac:
	aL = 2
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hM != 170 {
		g = aL
		goto a
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hN != 168 {
		g = aL
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 <= hO {
		g = aL
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hP = base.B2i32(d0 != s)
	if d0 != s {
		g = aL
		goto a
	}
	d1 = hP
	d2 = 170
	d3 = aL
	goto ad
af:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cr == 0 {
		l = i
		h = c
		L = cr
		N = I
		t = cp
		O = cq
		u = n
		goto c
	}
	aM = cr
	aN = I - 114
	ay = 0
	goto ag
ah:
	switch aN {
	case 0:
		cA = i
		cB = c
		cC = aM
		en = I
		eo = aN
		ep = ay
		eq = n
		goto av
	case 1, 2, 3, 4, 5, 6, 7:
		Z = aM
		aR = I
		cu = aN
		cv = ay
		aB = n
		goto p
	case 8:
		g = ay
		goto a
	default:
	}
	cs = I - 169
	switch cs {
	case 0, 3:
	default:
		Z = aM
		aR = I
		cu = cs
		cv = ay
		aB = n
		goto p
	}
	hS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d5 = hS
	d6 = cs
	goto ai
ak:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aO = ea
	bi = eb
	J = base.B2i32(ea != eb)
	goto al
am:
	if J == 0 {
		goto cr
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[13]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[13]))))
	ed = base.B2i32(bj == ec)
	if bj == ec {
		bp = az
		bq = aA
		br = ed
		bs = bj
		goto o
	}
	bx = i
	by = c
	bz = az
	bA = aA
	bB = ed
	bC = bj
	bD = J
	goto i
cs:
	ct = 2
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	bk = hW & 1
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = hX & 16777216
	hY = base.B2i32(bk != int32(uint32(bl)>>24))
	if bk != int32(uint32(bl)>>24) {
		g = ct
		goto a
	}
	hZ = base.B2i32(bl == 0)
	if bl == 0 {
		l = i
		h = c
		L = hZ
		N = hY
		t = bk
		O = ct
		u = J
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = h1
	aP = h0
	bn = bk
	aQ = ct
	goto an
cr:
	hV = base.B2i32(aO == 0)
	if aO == 0 {
		goto cs
	}
	bp = az
	bq = aA
	br = hV
	bs = bi
	goto o
ao:
	ee = 1
	m.StepsLeft = b - 1
	h3 = Fn2473(m, i, bm, aP, ee)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == ee {
		ae = i
		af = c
		ag = bm
		ah = aP
		ai = bn
		aj = aQ
		ak = q
		al = J
		am = 3
		goto e
	}
	bo = h3
	goto ap
aq:
	h6 = base.B2i32(bo == 0)
	if bo == 0 {
		l = i
		h = c
		L = h6
		N = aP
		t = bn
		O = aQ
		u = J
		goto c
	}
	g = aQ
	goto a
ar:
	ef = 1
	az = bp + ef
	aA = bq + ef
	d7 = br
	d8 = bs
	d9 = J
	goto aj
as:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = base.B2i32(K == 0)
	if K == 0 {
		l = i
		h = c
		L = Z
		N = aR
		t = K
		O = bt
		u = aB
		goto c
	}
	bu = aR - 168
	switch bu {
	case 0, 2:
		l = i
		h = c
		L = Z
		N = bu
		t = K
		O = bt
		u = aB
		goto c
	default:
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bv == 0 {
		aS = cw
		aT = bv
		goto k
	}
	if cw != bv {
		aS = cw
		aT = bv
		goto k
	}
	eg = 1
	cx = Z + eg
	cy = K + eg
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if bw == 0 {
		aS = cz
		aT = bw
		goto k
	}
	eh = 1
	if cz == bw {
		cx = cx + eh
		cy = cy + eh
		goto ct
	}
	aS = cz
	aT = bw
k:
	ei = base.B2i32(aT-aS == 0)
	if aT-aS == 0 {
		l = i
		h = c
		L = ei
		N = bu
		t = K
		O = bt
		u = aB
		goto c
	}
	ej = ei
	ek = bu
	el = K
	em = bt
	goto at
au:
	g = 2
	goto a
aw:
	cD = 2
	er = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if er == 0 {
		g = cD
		goto a
	}
	bE = cC
	bF = er
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == cE {
		goto cv
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[13]))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[13]))))
	if ib != ic {
		g = cD
		goto a
	}
cw:
	es = 1
	bE = bE + es
	bF = bF + es
	goto cu
cv:
	if bG != 0 {
		goto cw
	}
	l = cA
	h = cB
	L = bE
	N = bF
	t = bG
	O = cD
	u = cE
	goto c
ax:
	bH = 2
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (et^ie)&1028 != 0 {
		g = bH
		goto a
	}
	if q&65536 != 0 {
		P = bH
		goto d
	}
	if q&4096 != 0 {
		g = bH
		goto a
	}
	bI = q & 32
	cF = et
	j = bH
	goto ay
az:
	if bI != 0 {
		ev = bI
		ew = cF
		goto aF
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = ii
	bK = ih
	goto aA
aB:
	m.StepsLeft = b - 1
	ik = Fn2466(m, l, bJ, bK, s)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		ae = l
		af = h
		ag = bJ
		ah = bK
		ai = t
		aj = j
		ak = q
		al = u
		am = 4
		goto e
	}
	cG = ik
	goto aC
aD:
	eu = im
	goto aE
aG:
	io = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = ip
	bM = io
	goto aH
aI:
	m.StepsLeft = b - 1
	ir = Fn2466(m, l, bL, bM, s)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		ae = l
		af = h
		ag = bL
		ah = bM
		ai = t
		aj = j
		ak = q
		al = u
		am = 5
		goto e
	}
	cH = ir
	goto aJ
aK:
	if cH != 0 {
		g = j
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bN = iv
	cI = iu
	goto aL
aM:
	aU = 0
	ix = m.G1
	if ix == 2 {
		goto cx
	}
	ab = bN
	aC = cI
	cJ = s
	ex = aU
	ey = aU
	ez = aU
	eA = aU
cy:
	iJ = m.G1
	if iJ == 2 {
		goto cz
	}
	eB = aU
cA:
	iQ = m.G1
	if iQ == 0 {
		goto cB
	}
	cK = ex
	cL = ey
cC:
	iR = m.G1
	if iR == 0 {
		goto cD
	}
	eF = cK
	eG = cL
	eH = eA
cE:
	eI = eF
	aV = eG
	eJ = ez
	cO = eH
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = m.G1
	if iT == 0 {
		goto cG
	}
	bO = eI
	cP = eJ
cH:
	iY = m.G1
	eO = 0
	if base.B2i32(iY == eO)|base.B2i32(eB == eO) != 0 {
		goto cI
	}
	bP = bO
cJ:
	i1 = m.G1
	if i1 == 0 {
		goto cK
	}
	eS = bP
cL:
	ac = eS
f:
	i3 = m.G1
	if i3 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jd = m.G1
	if jd == 1 {
		ae = bN
		af = h
		ag = cI
		ah = bM
		ai = t
		aj = j
		ak = q
		al = u
		am = 6
		goto e
	}
	eT = cR
	goto aN
cx:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 28
	iB = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aa)))
	iD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	iI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = iC
	aC = iI
	cJ = iD
	ex = iE
	ey = iF
	ez = iG
	eA = iH
	goto cy
cN:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = eP
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = cO
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 28
	cR = 0
	goto l
cz:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	eB = iP
	goto cA
cB:
	eC = 0
	cK = eC
	cL = base.B2i32(ab|aC == eC)
	goto cC
cD:
	if cL != 0 {
		ac = cK
		goto f
	}
	cM = 1
	if ab == 0 {
		ac = cM
		goto f
	}
	if aC == 0 {
		ac = cM
		goto f
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	iS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eD != iS {
		ac = cM
		goto f
	}
	cN = 0
	if eD <= cN {
		ac = cN
		goto f
	}
	eE = 0
	eF = cN
	eG = eE
	eH = eE
	goto cE
cG:
	eK = ab + aV
	eL = 16
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(eK+eL))))
	eM = aC + aV
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eM+eL))))
	if iU == iV {
		eN = 8
		iW = *(*int32)(unsafe.Add(a, uint32(eM+eN)))
		iX = *(*int32)(unsafe.Add(a, uint32(eK+eN)))
		bO = iX
		cP = iW
		goto cH
	}
	cR = 1
	goto l
cI:
	eP = 0
	m.StepsLeft = b - 1
	iZ = Fn2466(m, eP, bO, cP, cJ)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		goto cN
	}
	bP = iZ
	goto cJ
cK:
	if bP != 0 {
		ac = bP
		goto f
	}
	eQ = 0
	cQ = cO + 1
	eR = *(*int32)(unsafe.Add(a, uint32(ab)))
	i2 = base.B2i32(cQ < eR)
	if cQ < eR {
		eI = eQ
		aV = aV + 16
		eJ = i2
		cO = cQ
		goto cF
	}
	eS = eQ
	goto cL
cM:
	cR = ac
	goto l
aO:
	if eT != 0 {
		g = j
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bQ == 118 {
		P = j
		goto d
	}
	if bQ == 171 {
		P = j
		goto d
	}
	if q&16384 != 0 {
		P = j
		goto d
	}
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(h)+32)))
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	if jf != jg {
		g = j
		goto a
	}
	if bQ == 175 {
		goto cO
	}
cP:
	if bQ == 50 {
		P = j
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if s == eU {
		P = j
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if eU != jj {
		g = j
		goto a
	}
	goto aP
cO:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if jh != ji {
		g = j
		goto a
	}
	goto cP
aQ:
	m.StepsLeft = b
	return 0
aR:
	m.StepsLeft = b
	return g
}
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, x, c int32
	var d, h, aw, ax, ay, by, bz, bA, bB, bC, bD, bE, s, bF, e, Y int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, K, L, bR, az, bS int32
	var bT, Z, bU, bV, bW, N, t, bX, bY, aA, bZ, aa, b0, b1, b2, O int32
	var P, b3, y, b4, b5, b6, b7, b8, i, b9, ca, cb, cc, cd, ce, cf int32
	var j, u, ab, aB, aC, aD, aE, cg, ch, ci, cj, ck, cl, cm, aF, cn int32
	var aG, ac, ad, co, ae, aH, cp, af, aI, aJ, aK, aL, aM, z, aN, ag int32
	var cq, aO, aP, cr, aQ, cs, aR, ct, cu, Q, ah, cv, aS, aT, cw, cx int32
	var R, cy, aU, ai, aV, cz, aW, k, cA, cB, cC, cD, cE, cF, cG, l int32
	var cH, cI, cJ, aj, cK, S, cL, cM, cN, T, U, cO, A, cP, cQ, cR int32
	var cS, cT, n, cU, cV, cW, cX, cY, cZ, c0, o, v, ak, aX, aY, aZ int32
	var a0, c1, c2, c3, c4, c5, c6, c7, a1, c8, a2, al, am, c9, an, a3 int32
	var da, ao, a4, a5, a6, a7, a8, B, a9, ap, db, ba, bb, dc, bc, dd int32
	var bd, de, df, V, aq, dg, be, bf, dh, di, W, dj, bg, ar, bh, dk int32
	var bi, p, dl, dm, dn, do, dp, dq, dr, q, ds, dt, du, as, dv, w int32
	var dw, at, dx, dy, dz, au, av, dA, dB, dC, X, dD, bj, bk, dE, bl int32
	var f, dF, C, D, E, F, G, H, I, dG, dH, dI, dJ, dK, dL, r int32
	var dM, dN, dO int32
	J = 0
	bm = m.G1
	if bm == 2 {
		goto g
	}
	x = l0
	c = l1
	d = l2
	h = l3
	aw = J
	ax = J
	ay = J
h:
	by = m.G1
	if by == 2 {
		goto i
	}
	s = J
j:
	bF = m.G1
	if bF == 0 {
		goto k
	}
	e = aw
	Y = ax
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	K = Y
	L = ay
n:
	bR = m.G1
	az = 0
	if base.B2i32(bR == az)|base.B2i32(s == az) != 0 {
		goto o
	}
	Z = K
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	N = Z
	t = L
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	aa = N
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	O = e
	P = aa
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
	S = O
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	T = S
	U = P
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 3) != 0 {
		goto A
	}
	w = T
B:
	dw = m.G1
	if dw == 0 {
		goto C
	}
	at = h
D:
	dx = m.G1
	if dx == 0 {
		goto E
	}
	au = c
	av = d
F:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(s == 4) != 0 {
		goto G
	}
	X = w
H:
	dD = m.G1
	if X != 0 {
		goto I
	}
	bj = 1
J:
	if bj == 0 {
		f = X
		goto a
	}
	bk = X
K:
	dE = m.G1
	if dE != 0 {
		goto L
	}
	bl = 0
M:
	f = bl
a:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 28
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = br
	c = bx
	d = bs
	h = bt
	aw = bv
	ax = bu
	ay = bw
	goto h
d:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = I
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = H
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 28
	m.StepsLeft = b
	return 0
i:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	s = bE
	goto j
k:
	e = 1
	Y = base.B2i32(c == 0)
	goto l
m:
	if Y != 0 {
		f = e
		goto a
	}
	if d == 0 {
		f = e
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bH != bI {
		f = e
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bJ != bK {
		f = e
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bL != bM {
		f = e
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bN != bO {
		f = e
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = bQ
	L = bP
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn2466(m, x, K, L, -1)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		C = c
		D = d
		E = h
		F = e
		G = K
		H = L
		I = 0
		goto d
	}
	Z = bS
	goto p
q:
	if Z != 0 {
		f = e
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = bW
	t = bV
	goto r
s:
	m.StepsLeft = b - 1
	bY = Fn2466(m, x, N, t, -1)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		C = c
		D = d
		E = h
		F = e
		G = N
		H = t
		I = aA
		goto d
	}
	aa = bY
	goto t
u:
	if aa != 0 {
		f = e
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = b2
	P = b1
	goto v
w:
	y = 0
	b4 = m.G1
	if b4 == 2 {
		goto O
	}
	j = O
	u = P
	ab = -1
	aB = y
	aC = y
	aD = y
	aE = y
P:
	cg = m.G1
	if cg == 2 {
		goto Q
	}
	aF = y
R:
	cn = m.G1
	if cn == 0 {
		goto S
	}
	ac = aB
	ad = aC
T:
	co = m.G1
	if co == 0 {
		goto U
	}
	aJ = ac
	aK = ad
	aL = aE
V:
	aM = aJ
	z = aK
	aN = aD
	ag = aL
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if cq == 0 {
		goto X
	}
	Q = aM
	ah = aN
Y:
	cv = m.G1
	aS = 0
	if base.B2i32(cv == aS)|base.B2i32(aF == aS) != 0 {
		goto Z
	}
	R = Q
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	aW = R
ac:
	k = aW
b:
	cA = m.G1
	if cA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		C = c
		D = d
		E = h
		F = O
		G = P
		H = t
		I = 2
		goto d
	}
	S = aj
	goto x
O:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = b9
	u = cf
	ab = ca
	aB = cb
	aC = cc
	aD = cd
	aE = ce
	goto P
ae:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aT
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ag
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	aj = 0
	goto e
Q:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aF = cm
	goto R
S:
	aG = 0
	ac = aG
	ad = base.B2i32(j|u == aG)
	goto T
U:
	if ad != 0 {
		k = ac
		goto b
	}
	ae = 1
	if j == 0 {
		k = ae
		goto b
	}
	if u == 0 {
		k = ae
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if aH != cp {
		k = ae
		goto b
	}
	af = 0
	if aH <= af {
		k = af
		goto b
	}
	aI = 0
	aJ = af
	aK = aI
	aL = aI
	goto V
X:
	aO = j + z
	aP = 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	aQ = u + z
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aP))))
	if cr == cs {
		aR = 8
		ct = *(*int32)(unsafe.Add(a, uint32(aQ+aR)))
		cu = *(*int32)(unsafe.Add(a, uint32(aO+aR)))
		Q = cu
		ah = ct
		goto Y
	}
	aj = 1
	goto e
Z:
	aT = 0
	m.StepsLeft = b - 1
	cw = Fn2466(m, aT, Q, ah, ab)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ae
	}
	R = cw
	goto aa
ab:
	if R != 0 {
		k = R
		goto b
	}
	aU = 0
	ai = ag + 1
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = base.B2i32(ai < aV)
	if ai < aV {
		aM = aU
		z = z + 16
		aN = cz
		ag = ai
		goto W
	}
	aW = aU
	goto ac
ad:
	aj = k
	goto e
y:
	if S != 0 {
		f = S
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = cN
	U = cM
	goto z
A:
	A = 0
	cP = m.G1
	if cP == 2 {
		goto af
	}
	o = T
	v = U
	ak = -1
	aX = A
	aY = A
	aZ = A
	a0 = A
ag:
	c1 = m.G1
	if c1 == 2 {
		goto ah
	}
	a1 = A
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	al = aX
	am = aY
ak:
	c9 = m.G1
	if c9 == 0 {
		goto al
	}
	a5 = al
	a6 = am
	a7 = a0
am:
	a8 = a5
	B = a6
	a9 = aZ
	ap = a7
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto ao
	}
	V = a8
	aq = a9
ap:
	dg = m.G1
	be = 0
	if base.B2i32(dg == be)|base.B2i32(a1 == be) != 0 {
		goto aq
	}
	W = V
ar:
	dj = m.G1
	if dj == 0 {
		goto as
	}
	bi = W
at:
	p = bi
c:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dv = m.G1
	if dv == 1 {
		C = c
		D = d
		E = h
		F = T
		G = U
		H = t
		I = 3
		goto d
	}
	w = as
	goto B
af:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 28
	cT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = cU
	v = c0
	ak = cV
	aX = cW
	aY = cX
	aZ = cY
	a0 = cZ
	goto ag
av:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bf
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ap
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 28
	as = 0
	goto f
ah:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a1 = c7
	goto ai
aj:
	a2 = 0
	al = a2
	am = base.B2i32(o|v == a2)
	goto ak
al:
	if am != 0 {
		p = al
		goto c
	}
	an = 1
	if o == 0 {
		p = an
		goto c
	}
	if v == 0 {
		p = an
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	if a3 != da {
		p = an
		goto c
	}
	ao = 0
	if a3 <= ao {
		p = ao
		goto c
	}
	a4 = 0
	a5 = ao
	a6 = a4
	a7 = a4
	goto am
ao:
	ba = o + B
	bb = 16
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ba+bb))))
	bc = v + B
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bb))))
	if dc == dd {
		bd = 8
		de = *(*int32)(unsafe.Add(a, uint32(bc+bd)))
		df = *(*int32)(unsafe.Add(a, uint32(ba+bd)))
		V = df
		aq = de
		goto ap
	}
	as = 1
	goto f
aq:
	bf = 0
	m.StepsLeft = b - 1
	dh = Fn2466(m, bf, V, aq, ak)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto av
	}
	W = dh
	goto ar
as:
	if W != 0 {
		p = W
		goto c
	}
	bg = 0
	ar = ap + 1
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	dk = base.B2i32(ar < bh)
	if ar < bh {
		a8 = bg
		B = B + 16
		a9 = dk
		ap = ar
		goto an
	}
	bi = bg
	goto at
au:
	as = p
	goto f
C:
	if w != 0 {
		f = w
		goto a
	}
	at = base.B2i32(h == 0)
	goto D
E:
	if at != 0 {
		bk = w
		goto K
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = dz
	av = dy
	goto F
G:
	m.StepsLeft = b - 1
	dB = Fn2466(m, x, au, av, -1)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = au
		D = av
		E = at
		F = w
		G = U
		H = t
		I = 4
		goto d
	}
	X = dB
	goto H
I:
	bj = dD
	goto J
L:
	bl = bk
	goto M
N:
	m.StepsLeft = b
	return f
}
func Fn2522(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, iX, iY, iZ, i0, i1, d, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, N, fw, cd, dr int32
	var ce, fx, cf, fy, fz, cg, fA, ds, ch, fB, fC, fD, fE, fF, fG, fH int32
	var be, jn, jo, jp, jq, jr, js, jt, k, ju, jv, dt, ci, cj, jw, fI int32
	var jx, fJ, du, jy, fK, jz, dv, fL, dw, fM, dx, dy, ck, dz, dA, dB int32
	var jA, aV, fN, bf, as, bg, bR, dC, cl, jB, jC, jD, bh, aW, aX, jE int32
	var dD, dE, jF, at, au, av, aw, dF, dG, fO, dH, dI, dJ, dK, dL, dM int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, cm, cn, co, bS, f, dN, cp int32
	var O, cq, P, dO, cr, dP, g, aY, W, aG, bT, bU, jG, dQ, fY, cs int32
	var dR, ax, ct, jH, fZ, Q, f0, f1, f2, R, af, J, jI, f3, f4, f5 int32
	var jJ, i, cu, aZ, jK, cv, jL, f6, jM, jN, f7, jO, f8, jP, f9, bi int32
	var jQ, cw, ga, gb, bV, gc, jR, cx, gd, jS, bW, jT, dS, jU, dT, ge int32
	var gf, X, jV, cy, jW, cz, jX, gg, cA, jY, dU, bj, gh, gi, gj, gk int32
	var dV, gl, gm, gn, dW, gp, gq, jZ, bX, cB, bk, cC, j0, cD, j1, cE int32
	var j2, cF, j3, dX, bl, gr, gs, gt, gu, dY, gv, gw, gx, dZ, gy, gz int32
	var j4, bY, gA, gB, d0, gC, cG, cH, j5, gD, bZ, b0, d1, d2, gE, d3 int32
	var gF, j6, gG, bm, aH, aI, aJ, aK, j7, cI, gH, d4, d5, j8, ay, ag int32
	var ah, S, az, ai, aj, j9, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, ka, bn, d6, gT, kb, gU, d7, gV, d8, d9, ea, gW, gX, gY, gZ int32
	var g0, eb, ec, ed, aA, ak, bo, aB, aL, a0, kc, g1, g2, a1, bp, a2 int32
	var kd, g3, ke, kf, g4, kg, ee, kh, ef, ki, kj, kk, g5, c, kl, g6 int32
	var km, kn, ko, kp, g7, g8, cJ, eg, kq, g9, cK, ha, kr, b1, ks, eh int32
	var hb, ei, ej, cL, hc, hd, he, hf, ek, el, hg, hh, cM, em, hi, hj int32
	var hk, en, eo, kt, hl, hm, hn, ho, hp, hq, ep, eq, cN, er, cO, es int32
	var hr, et, eu, cP, ev, cQ, ew, hs, ex, ey, ht, hu, hv, ez, ku, a3 int32
	var al, eA, hw, hx, hy, am, hz, kv, hA, an, a4, a5, kw, kx, hB, hC int32
	var ky, kz, kA, kB, kC, cR, hD, kD, hE, cS, hF, kE, hG, hH, kF, kG int32
	var eB, hI, eC, kH, kI, ao, ap, eD, eE, eF, eG, eH, cT, kJ, eI, hJ int32
	var eJ, eK, eL, eM, eN, eO, eP, hK, hL, hM, hN, hO, hP, hQ, hR, hS int32
	var cU, eQ, eR, Y, Z, aC, aa, eS, ab, j, eT, T, kK, hT, hU, bq int32
	var hV, hW, cV, a6, kL, hX, hY, kM, cW, br, kN, cX, kO, kP, kQ, hZ int32
	var kR, h0, h1, kS, kT, h2, h3, h4, h5, cY, cZ, kU, h6, eU, h7, h8 int32
	var h9, b2, c0, aq, ac, kV, kW, kX, ia, kY, kZ, c1, K, k0, k1, k2 int32
	var eV, k3, c2, k4, k5, c3, k6, k7, k8, l, k9, c4, a7, la, lb, lc int32
	var eW, ld, le, bs, lf, c5, lg, ib, lh, li, ic, c6, lj, b3, eX, id int32
	var ie, ig, c7, eY, c8, b4, lk, c9, b5, ll, ih, lm, ln, da, lo, ii int32
	var ij, ik, eZ, lp, il, aM, aN, e0, e1, e2, e3, aO, aD, e4, lq, e5 int32
	var e6, e7, e8, im, in, io, e9, fa, ip, iq, db, lr, dc, ls, dd, de int32
	var b6, b7, b8, lt, df, lu, ir, lv, lw, fb, lx, ly, is, it, iu, aP int32
	var bt, bu, lz, iv, fc, lA, fd, bv, bw, bx, a8, by, bz, lB, fe, lC int32
	var dg, dh, lD, iw, lE, lF, ix, lG, iy, iz, iA, iB, di, b9, ff, lH int32
	var dj, dk, lI, iC, lJ, lK, iD, a9, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, lL, lM, fg, lN, lO, fh, lP, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, lQ, lR, lS, lT, lU, lV, e int32
	var lW, lX, lY, iE int32
	var dl, lZ, l3, l4, l5, l6, l7, L, dm, dn, aE, U, V, fi, iF, l8 int64
	var aQ, aF, fj, iG, aR, ba, ca, iH, iI, fk, fl, iJ, iK, iL, fm, iM int64
	var iN, fn, fo, fp, aS, ad, aT, fq, fr, fs, ft, cb, cc, ae, ar, iO int64
	var iP, iQ, iR, iS, aU, iT, bb, iU, do, l9, fu, iV, bc, bd, dp, dq int64
	var fv, iW, bJ, bK, bL, bM, bN, bO, bP, bQ, E, F, G, H, I int64
	h = 0
	dl = 0
	iX = m.G1
	if iX == 2 {
		goto t
	}
	N = l0
	L = l1
	dm = l2
	fw = h
	cd = h
	dr = h
	ce = h
	fx = h
	cf = h
	fy = h
	fz = h
	cg = h
	fA = h
	ds = h
	ch = h
	fB = h
	fC = h
	fD = h
	fE = h
	fF = h
	fG = h
	fH = h
	be = h
	dn = dl
	aE = dl
	U = dl
	V = dl
u:
	jn = m.G1
	if jn == 2 {
		goto v
	}
	k = h
w:
	ju = m.G1
	if ju == 0 {
		goto x
	}
	cm = fw
	cn = cd
	co = dr
	bS = ce
	f = fx
	dN = cf
	cp = fy
	O = fz
	cq = cg
	P = fA
	dO = ds
	cr = ch
	dP = fB
	g = fC
	aY = fD
	W = fE
	aG = fF
	bT = fG
	bU = fH
	aR = dn
y:
	jG = m.G1
	if jG == 0 {
		goto z
	}
	cs = cm
	dR = dN
	ax = dO
	ct = dP
A:
	jH = m.G1
	if jH == 0 {
		goto B
	}
	fZ = dR
	Q = cr
C:
	f0 = cs
	f1 = cn
	f2 = co
	R = fZ
	af = cp
	J = cq
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = m.G1
	if jI == 0 {
		goto E
	}
	i = f0
	cu = f1
	aZ = f2
F:
	jK = m.G1
	if jK == 0 {
		goto G
	}
	cv = cu
H:
	jL = m.G1
	f6 = 0
	if base.B2i32(jL == f6)|base.B2i32(k == f6) != 0 {
		goto I
	}
	f7 = cv
J:
	jO = m.G1
	if jO == 0 {
		goto K
	}
	bm = i
	aH = f7
	aI = aZ
	aJ = af
	aK = J
e:
	j7 = m.G1
	if j7 == 0 {
		goto L
	}
	d4 = bm
	d5 = R
M:
	j8 = m.G1
	if j8 == 0 {
		gM = d4
		gN = aH
		gO = aI
		gP = d5
		gQ = aJ
		gR = aK
		gS = Q
		goto N
	}
	ay = d4
	ag = aH
	ah = aI
	S = d5
	az = aJ
	ai = aK
	aj = Q
c:
	j9 = m.G1
	if j9 == 0 {
		goto O
	}
	gK = ay
	gL = az
P:
	gM = gK
	gN = ag
	gO = ah
	gP = S
	gQ = gL
	gR = ai
	gS = aj
N:
	ka = m.G1
	if ka == 0 {
		goto Q
	}
	gW = gM
	gX = gN
	gY = gO
	gZ = gQ
	g0 = ct
R:
	eb = gW
	ec = gX
	ed = gY
	aA = gP
	ak = gZ
	bo = gR
	aB = ax
	aL = gS
	a0 = g0
l:
	kc = m.G1
	if kc == 0 {
		goto S
	}
	ba = dm
	a1 = eb
	bp = ec
	a2 = ed
T:
	kd = m.G1
	if bp != 0 {
		goto U
	}
	g3 = 1
V:
	if g3 != 0 {
		goto W
	}
	ef = bS
X:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	g5 = ef
Z:
	c = g5
aa:
	kl = m.G1
	if c != 0 {
		goto ab
	}
	g6 = 1
ac:
	if g6 != 0 {
		goto ad
	}
ae:
	kp = m.G1
	if kp == 0 {
		goto af
	}
	aS = ba
	cU = a1
	eQ = bp
	eR = a2
	Y = aA
	Z = O
	aC = bo
	aa = P
	eS = aB
	ab = aL
	j = a0
	eT = aY
	T = be
	ad = aR
	aT = aE
ag:
	kK = m.G1
	if kK == 0 {
		goto ah
	}
	hT = cU
	hU = eT
ai:
	bq = hT
	hV = eQ
	hW = eR
	cV = ak
	a6 = hU
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = m.G1
	if kL == 0 {
		goto ak
	}
	cW = hV
	br = hW
al:
	kN = m.G1
	if kN == 0 {
		goto am
	}
	cX = cW
an:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(k == 4) != 0 {
		goto ao
	}
	hZ = cX
ap:
	kR = m.G1
	if kR == 0 {
		goto aq
	}
	h4 = hZ
	h5 = a6
ar:
	cY = h4
	cZ = h5
m:
	kU = m.G1
	if kU == 0 {
		goto as
	}
	h7 = bq
	h8 = cV
at:
	h9 = h7
	b2 = cY
	c0 = br
	aq = h8
	ac = cZ
au:
	kV = m.G1
	if kV == 0 {
		goto av
	}
	c1 = h9
	K = eS
aw:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(k == 5) != 0 {
		goto ax
	}
	eV = c1
ay:
	k3 = m.G1
	if k3 != 0 {
		goto az
	}
	c2 = base.B2i32(eV == 0)
aA:
	k4 = m.G1
	if k4 == 0 {
		goto aB
	}
	c3 = N
aC:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(k == 6) != 0 {
		goto aD
	}
aE:
	k8 = m.G1
	if k8 == 0 {
		goto aF
	}
	l = c3
aG:
	k9 = m.G1
	if k9 == 0 {
		goto aH
	}
	c4 = c2
	a7 = c0
aI:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(k == 7) != 0 {
		goto aJ
	}
	eW = c4
aK:
	ld = m.G1
	if ld == 0 {
		goto aL
	}
	bs = b2
aM:
	lf = m.G1
	if lf == 0 {
		goto aN
	}
	c5 = eW
aO:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(k == 8) != 0 {
		goto aP
	}
	ic = c5
aQ:
	c6 = ic
aR:
	lj = m.G1
	if lj == 0 {
		goto aS
	}
	cb = aS
	c7 = c6
	eY = bs
	c8 = a7
	b4 = aC
	cc = aT
	ae = U
	ar = V
aT:
	lk = m.G1
	if lk == 0 {
		goto aU
	}
	c9 = c7
	b5 = eY
aV:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(k == 9) != 0 {
		goto aW
	}
	da = c9
aX:
	lo = m.G1
	if lo == 0 {
		goto aY
	}
	iQ = cb
	ii = b4
	iR = cc
aZ:
	iS = iQ
	ij = da
	ik = b5
	eZ = ii
	aU = iR
a0:
	lp = m.G1
	if lp == 0 {
		goto a1
	}
	iT = iS
	il = aq
	aM = Z
	aN = ab
a2:
	bb = iT
	e0 = ij
	e1 = ik
	e2 = c8
	e3 = Y
	aO = il
	aD = eZ
	e4 = aa
	iU = ad
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lq = m.G1
	if lq == 0 {
		goto a4
	}
	bd = bb
	dd = e0
	de = e1
	b6 = e2
	b7 = e3
	b8 = e4
	dp = iU
a5:
	lt = m.G1
	if lt == 0 {
		goto a6
	}
	df = dd
	dq = dp
a7:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(k == 10) != 0 {
		goto a8
	}
	fb = df
a9:
	lx = m.G1
	if lx == 0 {
		goto ba
	}
	it = aO
	iu = aD
	iW = dq
bb:
	aP = fb
	bt = it
	bu = iu
	bJ = iW
k:
	lz = m.G1
	if lz == 0 {
		goto bc
	}
	fc = de
bd:
	lA = m.G1
	if lA == 0 {
		bM = bd
		a9 = aP
		bA = fc
		bB = b6
		bC = b7
		bD = bt
		bE = aM
		bF = bu
		bG = b8
		bH = aN
		bI = g
		bN = bJ
		bO = aU
		bP = ae
		bQ = ar
		goto f
	}
	bK = bd
	fd = aP
	bv = fc
	bw = b6
	bx = b7
	a8 = bt
	by = bu
	bz = b8
	bL = bJ
n:
	lB = m.G1
	if lB != 0 {
		goto be
	}
	fe = 0
bf:
	lC = m.G1
	if lC == 0 {
		goto bg
	}
	dg = fe
	dh = g
bh:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(k == 11) != 0 {
		goto bi
	}
	ix = dg
bj:
	lG = m.G1
	if lG == 0 {
		goto bk
	}
	iA = by
	iB = dh
bl:
	di = ix
	b9 = iA
	ff = iB
bm:
	lH = m.G1
	if lH == 0 {
		goto bn
	}
	dj = di
	dk = ff
bo:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(k == 12) != 0 {
		goto bp
	}
	iD = dj
bq:
	bM = bK
	a9 = iD
	bA = bv
	bB = bw
	bC = bx
	bD = a8
	bE = aM
	bF = b9
	bG = bz
	bH = aN
	bI = dk
	bN = bL
	bO = aU
	bP = ae
	bQ = ar
f:
	lL = m.G1
	if lL == 0 {
		goto br
	}
	fg = l
bs:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(k == 13) != 0 {
		goto bt
	}
bu:
	fh = a9
o:
	lP = m.G1
	if lP == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 132
	i1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	lZ = *(*int64)(unsafe.Add(a, uint32(d)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ja = *(*int32)(unsafe.Add(a, uint32(d)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(d)+52))
	jc = *(*int32)(unsafe.Add(a, uint32(d)+56))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+60))
	je = *(*int32)(unsafe.Add(a, uint32(d)+64))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+68))
	jg = *(*int32)(unsafe.Add(a, uint32(d)+72))
	jh = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ji = *(*int32)(unsafe.Add(a, uint32(d)+80))
	l3 = *(*int64)(unsafe.Add(a, uint32(d)+84))
	jj = *(*int32)(unsafe.Add(a, uint32(d)+92))
	jk = *(*int32)(unsafe.Add(a, uint32(d)+96))
	jl = *(*int32)(unsafe.Add(a, uint32(d)+100))
	l4 = *(*int64)(unsafe.Add(a, uint32(d)+104))
	jm = *(*int32)(unsafe.Add(a, uint32(d)+112))
	l5 = *(*int64)(unsafe.Add(a, uint32(d)+116))
	l6 = *(*int64)(unsafe.Add(a, uint32(d)+124))
	l7 = *(*int64)(unsafe.Add(a, uint32(d)+4))
	N = i2
	L = l7
	dm = lZ
	fw = i3
	cd = i4
	dr = i5
	ce = i6
	fx = i7
	cf = i8
	fy = i9
	fz = ja
	cg = jb
	fA = jc
	ds = jd
	ch = je
	fB = jg
	fC = jf
	fD = jh
	fE = ji
	fF = jj
	fG = jk
	fH = jl
	be = jm
	dn = l3
	aE = l4
	U = l5
	V = l6
	goto u
a:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = D
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = bU
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = I
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 132
	m.StepsLeft = b
	return 0
v:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	k = jt
	goto w
x:
	jv = m.G0
	dt = jv - 32
	m.G0 = dt
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(dt))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	jw = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+16)))
	fJ = jw + jx*48
	du = fJ + 8
	jy = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(cj)))
	dv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if dv != 0 {
		goto bw
	}
	fP = cd
	fQ = dr
	fR = ce
	fS = cf
	fT = ci
	fU = cg
	fV = ds
	fW = ch
	iG = dn
bx:
	fX = 0
	cm = base.B2i32(fK == fX)
	cn = fP
	co = fQ
	bS = fR
	f = dt
	dN = fS
	cp = fX
	O = fT
	cq = fU
	P = du
	dO = fV
	cr = fW
	dP = ci
	g = dv
	aY = cj
	W = fI
	aG = jz
	bT = fK
	bU = jy
	aR = iG
	goto y
bw:
	fL = cd
	dw = ce
	fM = cf
	dx = ci
	dy = cg
	ck = dv
	dz = ch
	fi = dn
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if 0 < dA {
		goto bz
	}
	dG = fL
	fO = dA
	dH = dw
	dI = fM
	dJ = dx
	dK = dy
	dL = dz
	fj = fi
bA:
	dM = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if dM != 0 {
		fL = dG
		dw = dH
		fM = dI
		dx = dJ
		dy = dK
		ck = dM
		dz = dL
		fi = fj
		goto by
	}
	fP = dG
	fQ = fO
	fR = dH
	fS = dI
	fT = dJ
	fU = dK
	fV = dM
	fW = dL
	iG = fj
	goto bx
bz:
	dB = *(*int32)(unsafe.Add(a, uint32(du)+16))
	jA = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	aV = jA
	fN = dA
	bf = dw
	as = dx
	bg = dy
	bR = dz
	iF = fi
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = aV + 10
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(dC))))
	jB = cl & 65471
	*(*uint16)(unsafe.Add(a, uint32(dC))) = uint16(jB)
	jC = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	if jC != dB {
		at = bf
		au = as
		av = bg
		aw = bR
		aF = iF
		goto d
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(aV+32)))
	aQ = l8 & dm
	if aQ != 0 {
		at = bf
		au = as
		av = bg
		aw = bR
		aF = aQ
		goto d
	}
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(aV+12))))
	if jD&63487 == 0 {
		at = bf
		au = as
		av = bg
		aw = bR
		aF = aQ
		goto d
	}
	if cl&128 != 0 {
		at = bf
		au = as
		av = bg
		aw = bR
		aF = aQ
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(du)+12)))
	if bh&88 == 0 {
		dD = bf
		dE = bg
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX&3 == 0 {
		at = aX
		au = as
		av = aW
		aw = bh
		aF = aQ
		goto d
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aW)+36))
	if jE != dB {
		at = aX
		au = as
		av = aW
		aw = bh
		aF = aQ
		goto d
	}
	if bh&24 == 0 {
		dD = aX
		dE = aW
		goto p
	}
	if aX&2 != 0 {
		at = aX
		au = as
		av = aW
		aw = bh
		aF = aQ
		goto d
	}
	dD = aX
	dE = aW
p:
	jF = cl | 64
	*(*uint16)(unsafe.Add(a, uint32(dC))) = uint16(jF)
	at = dD
	au = as + 1
	av = dE
	aw = bh
	aF = aQ
d:
	dF = fN - 1
	if dF != 0 {
		aV = aV + 48
		fN = dF
		bf = at
		as = au
		bg = av
		bR = aw
		iF = aF
		goto bB
	}
	dG = dB
	fO = dF
	dH = at
	dI = cl
	dJ = au
	dK = av
	dL = aw
	fj = aF
	goto bA
z:
	if cm != 0 {
		eb = cm
		ec = cn
		ed = co
		aA = dN
		ak = cp
		bo = cq
		aB = dO
		aL = cr
		a0 = dP
		goto l
	}
	dQ = 0
	fY = *(*int32)(unsafe.Add(a, uint32(bT)))
	cs = base.B2i32(fY <= dQ)
	dR = dQ
	ax = fY
	ct = dQ
	goto A
B:
	if cs != 0 {
		ay = cs
		ag = cn
		ah = co
		S = dR
		az = cp
		ai = cq
		aj = cr
		goto c
	}
	fZ = 0
	Q = bT + 8
	goto C
E:
	f3 = Q + R<<4
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1155
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1156
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f5
	jJ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(jJ)
	i = f4
	cu = base.B2i32(f4 == f5)
	aZ = f3
	goto F
G:
	if cu != 0 {
		bm = i
		aH = cu
		aI = aZ
		aJ = af
		aK = J
		goto e
	}
	cv = f + 4
	goto H
I:
	m.StepsLeft = b - 1
	jM = Fn1838(m, cv, i)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		n = N
		E = dm
		o = i
		p = cv
		q = aZ
		r = bS
		s = R
		t = af
		u = O
		v = J
		w = P
		x = ax
		y = Q
		z = ct
		A = g
		B = aY
		C = be
		F = aR
		G = aE
		H = U
		I = V
		D = 0
		goto a
	}
	f7 = jM
	goto J
K:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if f8 != 0 {
		bm = i
		aH = f8
		aI = aZ
		aJ = af
		aK = J
		goto e
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	f9 = jP & 2
	if f9 != 0 {
		ay = i
		ag = f9
		ah = aZ
		S = R
		az = af
		ai = J
		aj = Q
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bi != 114 {
		goto bC
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	jR = base.B2i32(gc != 168)
	if gc != 168 {
		ay = i
		ag = jR
		ah = bV
		S = R
		az = af
		ai = J
		aj = Q
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	jS = base.B2i32(cx != gd)
	if cx != gd {
		ay = i
		ag = jS
		ah = bV
		S = R
		az = cx
		ai = J
		aj = Q
		goto c
	}
	bW = int32(*(*int16)(unsafe.Add(a, uint32(bV)+32)))
	*(*uint16)(unsafe.Add(a, uint32(i)+32)) = uint16(bW)
	jT = base.B2i32(bW < 0)
	if bW < 0 {
		bm = i
		aH = jT
		aI = bW
		aJ = cx
		aK = J
		goto e
	}
	dS = 0
	jU = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dT = jU + bW&65535*12
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(dT)+10)))
	gf = base.B2i32(ge&512 == dS)
	if gf == dS {
		goto bD
	}
	d0 = dS
	gC = dT
	cG = J
bE:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j5 = base.B2i32(cH == 0)
	if cH == 0 {
		ay = cH
		ag = j5
		ah = gC
		S = R
		az = gf
		ai = cG
		aj = Q
		goto c
	}
	if d0 != 0 {
		goto bF
	}
	gD = 17927821
bG:
	bZ = cH
	b0 = gD
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	gE = base.B2i32(d1 != d2)
	if gE == 0 {
		goto bI
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[13]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[13]))))
	j6 = base.B2i32(d3 != gF)
	if d3 != gF {
		ay = bZ
		ag = j6
		ah = b0
		S = R
		az = d3
		ai = cG
		aj = Q
		goto c
	}
bJ:
	gG = 1
	bZ = bZ + gG
	b0 = b0 + gG
	goto bH
bC:
	jQ = base.B2i32(bi != 168)
	if bi != 168 {
		ay = i
		ag = jQ
		ah = bi
		S = R
		az = af
		ai = J
		aj = Q
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gb = base.B2i32(cw == ga)
	if cw == ga {
		bm = gb
		aH = cw
		aI = bi
		aJ = af
		aK = J
		goto e
	}
	ay = gb
	ag = cw
	ah = bi
	S = R
	az = af
	ai = J
	aj = Q
	goto c
bD:
	X = *(*int32)(unsafe.Add(a, uint32(dT)))
	if X&3 == 0 {
		bj = X
		goto g
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if jV == 0 {
		goto bK
	}
	cy = X + 1
	if cy&3 == 0 {
		bj = cy
		goto g
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if jW == 0 {
		bX = cy
		goto h
	}
	cz = X + 2
	if cz&3 == 0 {
		bj = cz
		goto g
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if jX == 0 {
		bX = cz
		goto h
	}
	gg = 3
	cA = X + gg
	if cA&gg == 0 {
		bj = cA
		goto g
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if jY == 0 {
		bX = cA
		goto h
	}
	dU = X + 4
	if dU&3 != 0 {
		bX = dU
		goto h
	}
	bj = dU
g:
	gh = bj - 5
	gi = bj - 4
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = 4
	gk = gh + gj
	dV = gi + gj
	gl = *(*int32)(unsafe.Add(a, uint32(dV)))
	gm = -2139062144
	if (16843008-gl|gl)&gm == gm {
		gh = gk
		gi = dV
		goto bL
	}
	gn = gk
	dW = dV
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = 1
	gq = gn + gp
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if jZ != 0 {
		gn = gq
		dW = dW + gp
		goto bM
	}
	bX = gq
h:
	cB = bX - X
bN:
	bk = X + cB
	if ge&4 != 0 {
		goto bO
	}
	gB = bk
bP:
	d0 = gB + 1
	gC = X
	cG = cB
	goto bE
bK:
	cB = 0
	goto bN
bO:
	cC = bk + 1
	if cC&3 == 0 {
		bl = cC
		goto i
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if j0 == 0 {
		goto bQ
	}
	cD = bk + 2
	if cD&3 == 0 {
		bl = cD
		goto i
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if j1 == 0 {
		bY = cD
		goto j
	}
	iE = 3
	cE = bk + iE
	if cE&iE == 0 {
		bl = cE
		goto i
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if j2 == 0 {
		bY = cE
		goto j
	}
	cF = bk + 4
	if cF&3 == 0 {
		bl = cF
		goto i
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if j3 == 0 {
		bY = cF
		goto j
	}
	dX = bk + 5
	if dX&3 != 0 {
		bY = dX
		goto j
	}
	bl = dX
i:
	gr = bl - 5
	gs = bl - 4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = 4
	gu = gr + gt
	dY = gs + gt
	gv = *(*int32)(unsafe.Add(a, uint32(dY)))
	gw = -2139062144
	if (16843008-gv|gv)&gw == gw {
		gr = gu
		gs = dY
		goto bR
	}
	gx = gu
	dZ = dY
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = 1
	gz = gx + gy
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if j4 != 0 {
		gx = gz
		dZ = dZ + gy
		goto bS
	}
	bY = gz
j:
	gA = bY - cC
bT:
	gB = cB + (gA + X) + 1
	goto bP
bQ:
	gA = 0
	goto bT
bF:
	gD = d0
	goto bG
bI:
	if d2 != 0 {
		goto bJ
	}
	bm = bZ
	aH = d1
	aI = b0
	aJ = gE
	aK = cG
	goto e
L:
	cI = R + 1
	gH = base.B2i32(ax != cI)
	if ax != cI {
		f0 = gH
		f1 = aH
		f2 = aI
		R = cI
		af = aJ
		J = aK
		goto D
	}
	d4 = gH
	d5 = cI
	goto M
O:
	gI = 0
	gJ = base.B2i32(S != ax)
	if S != ax {
		eb = gJ
		ec = ag
		ed = ah
		aA = S
		ak = gI
		bo = ai
		aB = ax
		aL = aj
		a0 = ct
		goto l
	}
	gK = gJ
	gL = gI
	goto P
Q:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+40)))
	d6 = int32(uint32(bn)>>9) & 1
	if bn&128 == 0 {
		goto q
	}
	gT = int32(*(*int16)(unsafe.Add(a, uint32(P)+13)))
	kb = base.B2i32(gT < 0)
	if gT < 0 {
		goto q
	}
	d8 = bn
	d9 = kb
	ea = d6 | 2
r:
	gW = d8
	gX = d9
	gY = d6
	gZ = ax
	g0 = ea
	goto R
q:
	gU = 0
	d7 = base.B2i32(bn&64 == gU)
	if d7 == gU {
		d8 = bn
		d9 = d7
		ea = d6 ^ 1
		goto r
	}
	gV = bn << 23 >> 31
	d8 = gV
	d9 = d7
	ea = gV & 3
	goto r
S:
	g1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	g2 = O*24 + ak<<3 + 92
	ba = base.I64_extend_i32_u(g2)
	a1 = g2
	bp = base.B2i32(g1 == 0)
	a2 = g1
	goto T
U:
	g3 = kd
	goto V
W:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(k == 1) != 0 {
		goto bU
	}
	ee = bS
bV:
	kh = m.G1
	if kh == 0 {
		c = ee
		goto aa
	}
	ef = ee
	goto X
bU:
	m.StepsLeft = b - 1
	kf = Fn1678(m, a2, ba)
	a = m.M
	b = m.StepsLeft
	g4 = 1
	kg = m.G1
	if kg == g4 {
		n = N
		E = ba
		o = a1
		p = bp
		q = a2
		r = bS
		s = aA
		t = ak
		u = O
		v = bo
		w = P
		x = aB
		y = aL
		z = a0
		A = g
		B = aY
		C = be
		F = aR
		G = aE
		H = U
		I = V
		D = g4
		goto a
	}
	ee = kf
	goto bV
Y:
	m.StepsLeft = b - 1
	kj = Fn1663(m, ba)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		n = N
		E = ba
		o = a1
		p = bp
		q = a2
		r = ef
		s = aA
		t = ak
		u = O
		v = bo
		w = P
		x = aB
		y = aL
		z = a0
		A = g
		B = aY
		C = be
		F = aR
		G = aE
		H = U
		I = V
		D = 2
		goto a
	}
	g5 = kj
	goto Z
ab:
	g6 = kl
	goto ac
ad:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(k == 3) != 0 {
		goto bW
	}
bX:
	ko = m.G1
	if ko == 0 {
		goto bY
	}
	goto ae
bW:
	m.StepsLeft = b - 1
	Fn1719(m, aG, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		n = N
		E = ba
		o = a1
		p = bp
		q = a2
		r = c
		s = aA
		t = ak
		u = O
		v = bo
		w = P
		x = aB
		y = aL
		z = a0
		A = g
		B = aY
		C = be
		F = aR
		G = aE
		H = U
		I = V
		D = 3
		goto a
	}
	goto bX
bY:
	fh = 7
	goto o
af:
	g7 = 0
	g8 = base.B2i32(a1 == g7)
	if g8 == g7 {
		goto bZ
	}
b0:
	ca = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ca
	cJ = c + O<<2 + 92
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cJ
	eg = cJ + O*12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eg + ak<<3
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+28)))
	if kq&128 == 0 {
		fn = ca
		ep = g8
		eq = a2
		cN = aA
		er = O
		cO = aB
		fo = aR
		fp = aE
		goto s
	}
	g9 = bU + 8
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = cK + 20
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+55)))
	if kr&3 != 2 {
		g9 = ha
		goto b1
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+50)))
	ks = base.B2i32(b1 == 0)
	if b1 == 0 {
		fn = ca
		ep = ks
		eq = ha
		cN = aA
		er = O
		cO = aB
		fo = aR
		fp = aE
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	hb = 0
	if b1 != 1 {
		goto b2
	}
	iJ = ca
	em = hb
	hi = aA
	hj = O
	hk = aB
	iK = aE
b3:
	en = int32(*(*int16)(unsafe.Add(a, uint32(em<<1+eh))))
	eo = 63
	kt = base.B2i32(en < eo)
	if en < eo {
		goto b4
	}
	hl = eo
b5:
	iL = int64(1) << (uint(base.I64_extend_i32_u(hl)) % 64)
	fm = iL | iJ
	hm = kt
	hn = em
	ho = hi
	hp = hj
	hq = hk
	iM = iL
	iN = iK
b6:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fm
	fn = fm
	ep = hm
	eq = hn
	cN = ho
	er = hp
	cO = hq
	fo = iM
	fp = iN
s:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	if g == es {
		goto b7
	}
	et = 0
	eu = et
	cP = et
	ev = cN
	cQ = g
	ew = P
	hs = cO
	ex = aL
	ey = et
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	hu = 0
	hv = base.B2i32(ht <= hu)
	if hv == hu {
		goto b9
	}
	eI = eu
	hJ = hv
	eJ = cP
	eK = ev
	eL = ew
	eM = hs
	eN = ex
	eO = ey
ca:
	eP = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if eP != 0 {
		eu = eI
		cP = eJ
		ev = eK
		cQ = eP
		ew = eL
		hs = eM
		ex = eN
		ey = eO
		goto b8
	}
	hK = eI
	hL = hJ
	hM = eJ
	hN = eK
	hO = eP
	hP = eL
	hQ = eM
	hR = eN
	hS = eO
cb:
	*(*int32)(unsafe.Add(a, uint32(c))) = hK
	aS = fn
	cU = base.B2i32(ak <= 0)
	eQ = hL
	eR = hM
	Y = hN
	Z = hO
	aC = cJ
	aa = hP
	eS = hQ
	ab = hR
	j = hS
	eT = es
	T = eg
	ad = fo
	aT = fp
	goto ag
bZ:
	base.MemoryFill(m, c, int32(0), a1)
	goto b0
b2:
	ei = b1 & 1
	ej = b1 & 65534
	iH = ca
	cL = eh
	hc = hb
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*int16)(unsafe.Add(a, uint32(cL+2))))
	he = 63
	if hd < he {
		goto cd
	}
	hf = he
ce:
	iI = int64(1) << (uint(base.I64_extend_i32_u(hf)) % 64)
	ek = int32(*(*int16)(unsafe.Add(a, uint32(cL))))
	el = 63
	hg = base.B2i32(ek < el)
	if ek < el {
		goto cf
	}
	hh = el
cg:
	fk = int64(1) << (uint(base.I64_extend_i32_u(hh)) % 64)
	fl = iI | (fk | iH)
	cM = hc + 2
	if ej != cM {
		iH = fl
		cL = cL + 4
		hc = cM
		goto cc
	}
	if ei == 0 {
		fm = fl
		hm = eh
		hn = cM
		ho = ej
		hp = hg
		hq = ei
		iM = iI
		iN = fk
		goto b6
	}
	iJ = fl
	em = cM
	hi = ej
	hj = hg
	hk = ei
	iK = fk
	goto b3
cd:
	hf = hd
	goto ce
cf:
	hh = ek
	goto cg
b4:
	hl = en
	goto b5
b7:
	hr = 0
	hK = hr
	hL = ep
	hM = eq
	hN = cN
	hO = er
	hP = P
	hQ = cO
	hR = aL
	hS = hr
	goto cb
b9:
	ez = ht + cP
	ku = *(*int32)(unsafe.Add(a, uint32(cQ)+24))
	a3 = ku
	al = eu
	eA = cP
	hw = ev
	hx = ew
	hy = ex
	am = ey
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(a3+10))))
	if hz&64 != 0 {
		goto ci
	}
	eD = al
	eE = hw
	eF = hx
	eG = hy
	eH = am
cj:
	cT = eA + 1
	kJ = base.B2i32(cT < ez)
	if cT < ez {
		a3 = a3 + 48
		al = eD
		eA = cT
		hw = eE
		hx = eF
		hy = eG
		am = eH
		goto ch
	}
	eI = eD
	hJ = kJ
	eJ = cT
	eK = eE
	eL = eF
	eM = ez
	eN = eG
	eO = eH
	goto ca
ci:
	kv = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	hA = 12
	an = cJ + al*hA
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(an))) = kv
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+hA))))
	a5 = a4 & 16383
	if a5 == 1 {
		goto ck
	}
	if a5 == 64 {
		goto cl
	}
	if a5&384 != 0 {
		goto cm
	}
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(a4)
	if a5&60 == 0 {
		ao = a4
		ap = am
		goto b
	}
	kC = *(*int32)(unsafe.Add(a, uint32(a3)))
	cR = *(*int32)(unsafe.Add(a, uint32(kC)+16))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if hD == 176 {
		goto cn
	}
	hE = hD
co:
	cS = hE & 255
	if cS != 177 {
		goto cp
	}
	hG = cS
	hH = cR
cq:
	kF = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	if kG < 2 {
		ao = hG
		ap = am
		goto b
	}
	eB = base.B2i32(al < 16)
	if al < 16 {
		goto cr
	}
	hI = 0
cs:
	eC = am | hI
	switch a5 - 4 {
	case 0:
		goto ct
	default:
		ao = eB
		ap = eC
	case 12:
		goto cu
	}
b:
	eD = al + 1
	eE = an
	eF = a5
	eG = ao
	eH = ap
	goto cj
ck:
	if 0 <= base.I32_extend16_s(hz) {
		goto cv
	}
	hC = a4
cw:
	ky = 2
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(ky)
	ao = hC
	ap = am
	goto b
cv:
	kw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kx = base.B2i32(al < 32)
	if al < 32 {
		goto cx
	}
	hB = 0
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kw | hB
	hC = kx
	goto cw
cx:
	hB = int32(1) << (uint(al) % 32)
	goto cy
cl:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(a3+15))))
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(kz)
	ao = a4
	ap = am
	goto b
cm:
	if a5 != 256 {
		kB = 72
		*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(kB)
		ao = a4
		ap = am
		goto b
	}
	kA = 71
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(kA)
	ao = a4
	ap = am
	goto b
cn:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+2)))
	hE = kD
	goto co
cp:
	hF = base.B2i32(cS != 139)
	if cS != 139 {
		ao = hF
		ap = am
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	hG = hF
	hH = kE
	goto cq
cr:
	hI = int32(1) << (uint(al) % 32)
	goto cs
ct:
	kI = 32
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(kI)
	ao = eB
	ap = eC
	goto b
cu:
	kH = 8
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(kH)
	ao = eB
	ap = eC
	goto b
ah:
	if cU != 0 {
		h9 = cU
		b2 = eQ
		c0 = eR
		aq = ak
		ac = eT
		goto au
	}
	hT = bT + 16
	hU = 0
	goto ai
ak:
	hX = *(*int32)(unsafe.Add(a, uint32(bq-8)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1155
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1156
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hY
	kM = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(kM)
	cW = base.B2i32(hX == hY)
	br = hX
	goto al
am:
	if cW != 0 {
		cY = cW
		cZ = a6
		goto m
	}
	cX = f + 4
	goto an
ao:
	m.StepsLeft = b - 1
	kP = Fn1838(m, cX, br)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		n = N
		E = aS
		o = bq
		p = cX
		q = br
		r = c
		s = Y
		t = cV
		u = Z
		v = aC
		w = aa
		x = eS
		y = ab
		z = j
		A = g
		B = a6
		C = T
		F = ad
		G = aT
		H = U
		I = V
		D = 4
		goto a
	}
	hZ = kP
	goto ap
aq:
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if h0 != 0 {
		cY = h0
		cZ = a6
		goto m
	}
	h1 = T + a6<<3
	kS = int32(*(*int16)(unsafe.Add(a, uint32(br)+32)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = kS
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	h2 = 1
	h3 = kT & h2
	*(*uint8)(unsafe.Add(a, uint32(h1)+4)) = uint8(h3)
	h4 = h3
	h5 = a6 + h2
	goto ar
as:
	h6 = bq + 16
	eU = cV - 1
	if eU != 0 {
		bq = h6
		hV = cY
		hW = br
		cV = eU
		a6 = cZ
		goto aj
	}
	h7 = h6
	h8 = eU
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(W)+28)))
	kX = kW & 254
	*(*uint8)(unsafe.Add(a, uint32(W)+28)) = uint8(kX)
	ia = 0
	*(*uint16)(unsafe.Add(a, uint32(W)+44)) = uint16(ia)
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = 1024
	*(*uint16)(unsafe.Add(a, uint32(W)+18)) = uint16(ia)
	kY = *(*int32)(unsafe.Add(a, uint32(c)))
	kZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	c1 = kZ
	K = kY
	goto aw
ax:
	m.StepsLeft = b - 1
	k1 = Fn2553(m, c1, W, K)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		n = N
		E = aS
		o = c1
		p = b2
		q = c0
		r = c
		s = Y
		t = aq
		u = Z
		v = aC
		w = aa
		x = K
		y = ab
		z = j
		A = g
		B = ac
		C = T
		F = ad
		G = aT
		H = U
		I = V
		D = 5
		goto a
	}
	eV = k1
	goto ay
az:
	c2 = eV
	goto aA
aB:
	if c2 != 0 {
		l = N
		goto aG
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	c3 = k5
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2567(m, c3, c)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		n = c3
		E = aS
		o = c2
		p = b2
		q = c0
		r = c
		s = Y
		t = aq
		u = Z
		v = aC
		w = aa
		x = K
		y = ab
		z = j
		A = g
		B = ac
		C = T
		F = ad
		G = aT
		H = U
		I = V
		D = 6
		goto a
	}
	goto aE
aF:
	fh = 7
	goto o
aH:
	c4 = f + 4
	a7 = j & 65535
	goto aI
aJ:
	m.StepsLeft = b - 1
	lb = Fn2568(m, l, L, -1, 0, c, a7, c4, f)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		n = l
		E = aS
		o = c4
		p = b2
		q = a7
		r = c
		s = Y
		t = aq
		u = Z
		v = aC
		w = aa
		x = K
		y = ab
		z = j
		A = g
		B = ac
		C = T
		F = ad
		G = aT
		H = U
		I = V
		D = 7
		goto a
	}
	eW = lb
	goto aK
aL:
	le = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = base.B2i32(le == 0)
	goto aM
aN:
	if bs != 0 {
		c6 = eW
		goto aR
	}
	c5 = f + 4
	goto aO
aP:
	ib = 0
	m.StepsLeft = b - 1
	lh = Fn2568(m, l, L, -1, ib, c, a7, c5, ib)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		n = l
		E = aS
		o = c5
		p = bs
		q = a7
		r = c
		s = Y
		t = aq
		u = Z
		v = aC
		w = aa
		x = K
		y = ab
		z = j
		A = g
		B = ac
		C = T
		F = ad
		G = aT
		H = U
		I = V
		D = 8
		goto a
	}
	ic = lh
	goto aQ
aS:
	if c6 != 0 {
		bM = aS
		a9 = c6
		bA = bs
		bB = a7
		bC = Y
		bD = aq
		bE = Z
		bF = aC
		bG = aa
		bH = ab
		bI = g
		bN = ad
		bO = aT
		bP = U
		bQ = V
		goto f
	}
	fq = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fr = *(*int64)(unsafe.Add(a, uint32(W)))
	fs = L ^ -1
	ft = fr & fs
	if ft == fq {
		goto cz
	}
	ie = bs
cA:
	ig = 0
	cb = fr
	c7 = base.B2i32(b3 == ig)
	eY = ie
	c8 = b3
	b4 = ig
	cc = fq
	ae = fs
	ar = ft
	goto aT
cz:
	eX = 0
	id = base.B2i32(b3 == eX)
	if b3 == eX {
		bM = fr
		a9 = eX
		bA = id
		bB = b3
		bC = Y
		bD = aq
		bE = Z
		bF = aC
		bG = aa
		bH = ab
		bI = g
		bN = ad
		bO = fq
		bP = fs
		bQ = ft
		goto f
	}
	ie = id
	goto cA
aU:
	if c7 != 0 {
		iS = cb
		ij = c7
		ik = eY
		eZ = b4
		aU = cc
		goto a0
	}
	c9 = j & 65535
	b5 = f + 4
	goto aV
aW:
	ih = 1
	m.StepsLeft = b - 1
	lm = Fn2568(m, l, L, -1, ih, c, c9, b5, 0)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == ih {
		n = l
		E = cb
		o = c9
		p = b5
		q = c8
		r = c
		s = Y
		t = aq
		u = Z
		v = b4
		w = aa
		x = K
		y = ab
		z = j
		A = g
		B = ac
		C = T
		F = ad
		G = cc
		H = ae
		I = ar
		D = 9
		goto a
	}
	da = lm
	goto aX
aY:
	if da != 0 {
		bM = cb
		a9 = da
		bA = b5
		bB = c8
		bC = Y
		bD = aq
		bE = Z
		bF = b4
		bG = aa
		bH = ab
		bI = g
		bN = ad
		bO = cc
		bP = ae
		bQ = ar
		goto f
	}
	iO = *(*int64)(unsafe.Add(a, uint32(W)))
	iP = ae & iO
	iQ = iO
	ii = base.B2i32(iP == 0)
	iR = iP
	goto aZ
a1:
	iT = 0
	il = eZ
	aM = j & 65535
	aN = base.B2i32(K <= 0)
	goto a2
a4:
	if aN != 0 {
		bK = bb
		fd = e0
		bv = e1
		bw = e2
		bx = e3
		a8 = aO
		by = aD
		bz = e4
		bL = bb
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = -1
	e7 = 0
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e6+e7*12)+8))
	if e5 <= e8 {
		goto cC
	}
	iq = g
	db = e8
cD:
	lr = *(*int32)(unsafe.Add(a, uint32(iq)+24))
	l9 = *(*int64)(unsafe.Add(a, uint32(lr+db*48)+32))
	fu = ae & l9
	if uint64(fu) < uint64(do) {
		goto cE
	}
	iV = do
cF:
	if uint64(bb) < uint64(fu) {
		goto cG
	}
	bc = do
cH:
	dc = e7 + 1
	if K != dc {
		do = bc
		e7 = dc
		goto cB
	}
	ls = base.B2i32(bc == -1)
	if bc == -1 {
		bK = bc
		fd = ls
		bv = e5
		bw = db
		bx = dc
		a8 = aO
		by = aD
		bz = e6
		bL = bb
		goto n
	}
	bd = bc
	dd = 0
	de = base.B2i32(bc == ar)
	b6 = db
	b7 = dc
	b8 = e6
	dp = bb
	goto a5
cC:
	im = g
	in = e5
	io = e8
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = io - in
	fa = *(*int32)(unsafe.Add(a, uint32(im)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	if ip <= e9 {
		im = fa
		in = ip
		io = e9
		goto cI
	}
	iq = fa
	db = e9
	goto cD
cE:
	iV = fu
	goto cF
cG:
	bc = iV
	goto cH
a6:
	if de != 0 {
		aP = dd
		bt = aO
		bu = aD
		bJ = dp
		goto k
	}
	if bd == aU {
		aP = dd
		bt = aO
		bu = aD
		bJ = dp
		goto k
	}
	df = f + 4
	dq = L | bd
	goto a7
a8:
	ir = 0
	m.StepsLeft = b - 1
	lv = Fn2568(m, l, L, dq, ir, c, aM, df, ir)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		n = l
		E = bd
		o = df
		p = de
		q = b6
		r = c
		s = b7
		t = aO
		u = aM
		v = aD
		w = b8
		x = K
		y = aN
		z = j
		A = g
		B = ac
		C = T
		F = dq
		G = aU
		H = ae
		I = ar
		D = 10
		goto a
	}
	fb = lv
	goto a9
ba:
	fv = *(*int64)(unsafe.Add(a, uint32(W)))
	if fv != L {
		aP = fb
		bt = aO
		bu = aD
		bJ = fv
		goto k
	}
	ly = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ly != 0 {
		goto cJ
	}
	is = 1
cK:
	it = 1
	iu = is
	iW = fv
	goto bb
cJ:
	is = aD
	goto cK
bc:
	iv = base.B2i32(aP == 0)
	if aP == 0 {
		bb = bd
		e0 = aP
		e1 = iv
		e2 = b6
		e3 = b7
		aO = bt
		aD = bu
		e4 = b8
		iU = bJ
		goto a3
	}
	fc = iv
	goto bd
be:
	fe = fd
	goto bf
bg:
	if a8 != 0 {
		di = fe
		b9 = by
		ff = g
		goto bm
	}
	dg = f + 4
	dh = j & 65535
	goto bh
bi:
	iw = 0
	m.StepsLeft = b - 1
	lE = Fn2568(m, l, L, L, iw, c, dh, dg, iw)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		n = l
		E = bK
		o = dg
		p = bv
		q = bw
		r = c
		s = bx
		t = a8
		u = aM
		v = by
		w = bz
		x = K
		y = aN
		z = j
		A = dh
		B = ac
		C = T
		F = bL
		G = aU
		H = ae
		I = ar
		D = 11
		goto a
	}
	ix = lE
	goto bj
bk:
	iy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if iy != 0 {
		goto cL
	}
	iz = 1
cM:
	iA = iz
	iB = iy
	goto bl
cL:
	iz = by
	goto cM
bn:
	if di|b9 != 0 {
		bM = bK
		a9 = di
		bA = bv
		bB = bw
		bC = bx
		bD = a8
		bE = aM
		bF = b9
		bG = bz
		bH = aN
		bI = ff
		bN = bL
		bO = aU
		bP = ae
		bQ = ar
		goto f
	}
	dj = f + 4
	dk = j & 65535
	goto bo
bp:
	iC = 1
	m.StepsLeft = b - 1
	lJ = Fn2568(m, l, L, L, iC, c, dk, dj, 0)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == iC {
		n = l
		E = bK
		o = dj
		p = bv
		q = bw
		r = c
		s = bx
		t = a8
		u = aM
		v = b9
		w = bz
		x = K
		y = aN
		z = j
		A = dk
		B = ac
		C = T
		F = bL
		G = aU
		H = ae
		I = ar
		D = 12
		goto a
	}
	iD = lJ
	goto bq
br:
	lM = *(*int32)(unsafe.Add(a, uint32(aG)))
	fg = lM
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2567(m, fg, c)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		n = fg
		E = bM
		o = a9
		p = bA
		q = bB
		r = c
		s = bC
		t = bD
		u = bE
		v = bF
		w = bG
		x = K
		y = bH
		z = j
		A = bI
		B = ac
		C = T
		F = bN
		G = bO
		H = bP
		I = bQ
		D = 13
		goto a
	}
	goto bu
bv:
	m.G0 = f + 32
	m.StepsLeft = b
	return fh
}
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, jL, jM, jN, jO, jP, K, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, j4, b9, a7, bK, cZ, fU, c0, fV, c1, c2, fW int32
	var ed, c3, c4, c5, c6, j5, j6, j7, j8, j9, ka, kb, i, kc, kd, fX int32
	var ke, ca, c, c7, kf, fY, kg, kh, d, ki, ee, kj, c8, kk, fZ, f0 int32
	var f1, f2, f, g, L, C, D, f3, f4, a8, X, e, f5, N, kl, f6 int32
	var f7, aK, c9, a9, km, f8, ef, kn, f9, ko, kp, eg, eh, kq, ei, kr int32
	var ks, ga, ej, da, kt, gb, db, dc, ku, gc, kv, kw, kx, ky, kz, gd int32
	var kA, kB, bL, ek, kC, kD, kE, kF, kG, kH, kI, el, kJ, kK, ge, kL int32
	var cb, gf, gg, kM, gh, kN, kO, kP, kQ, kR, em, kS, gi, kT, ap, en int32
	var kU, kV, kW, kX, gj, kY, gk, eo, kZ, gl, k0, k1, gm, gn, cc, k2 int32
	var gp, gq, gr, gs, k3, k4, k5, k6, k7, k8, gt, k9, la, lb, lc, ld int32
	var ep, h, le, lf, gu, gv, lg, lh, li, aQ, aq, az, lj, lk, ll, lm int32
	var ba, ln, lo, dd, lp, gw, lq, lr, de, ls, lt, lu, am, F, lv, gx int32
	var gy, eq, bM, lw, gz, lx, ly, gA, er, es, et, lz, gB, lA, lB, gC int32
	var lC, lD, gD, eu, bN, E, lE, ev, lF, gE, lG, lH, bb, gF, lI, gG int32
	var gH, ew, ex, ey, ez, lJ, lK, lL, lM, lN, lO, gI, lP, lQ, df, dg int32
	var lR, lS, lT, lU, lV, lW, lX, lY, gJ, lZ, l4, gK, l5, l6, l7, l8 int32
	var l9, ma, mb, mc, gL, md, me, mf, eA, mg, gM, cd, S, G, mh, mi int32
	var mj, ab, mk, gN, gO, eB, ml, mm, mn, dh, mo, gP, mp, di, aR, mq int32
	var gQ, mr, ms, gR, mt, gS, dj, O, mu, gT, dk, P, mv, mw, mx, gU int32
	var my, gV, gW, gX, dl, mz, mA, mB, eC, mC, mD, dm, mE, mF, dn, mG int32
	var mH, mI, eD, mJ, mK, mL, mM, mN, gY, gZ, g0, eE, mO, mP, do, mQ int32
	var mR, bc, bd, mS, mT, mU, mV, ce, cf, cg, ch, mW, mX, g1, mY, mZ int32
	var m0, m1, m2, ci, m3, m4, m5, m6, aA, be, cj, eF, m7, m8, m9, na int32
	var nb, nc, nd, g2, ne, nf, g3, eG, g4, g5, ng, g6, nh, ni, nj, nk int32
	var ar, nl, nm, nn, no, dp, np, eH, eI, nq, nr, ns, nt, nu, nv, nw int32
	var ck, nx, ny, nz, nA, nB, H, I, J, an, g7, g8, bO, bf, nC, g9 int32
	var dq, aL, nD, ha, hb, eJ, nE, nF, hc, nG, eK, nH, hd, he, eL, aS int32
	var nI, nJ, hf, hg, nK, hh, cl, nL, hi, cm, cn, nM, hj, nN, co, nO int32
	var nP, nQ, nR, nS, bg, nT, nU, nV, nW, nX, aB, eM, eN, hk, hl, nY int32
	var nZ, n0, n1, n2, n3, n4, dr, n5, hm, hn, n6, n7, cp, aT, n8, ho int32
	var n9, hp, oa, ob, eO, oc, aM, od, oe, of, og, oh, oi, hq, oj, hr int32
	var ds, ok, ol, cq, om, on, oo, eP, eQ, op, oq, or, os, ot, ou, bh int32
	var ov, ow, ox, oy, oz, oA, hs, oB, oC, ht, as, eR, aN, oD, bi, hu int32
	var oE, hv, hw, eS, eT, eU, eV, oF, oG, oH, oI, oJ, oK, hx, oL, oM int32
	var dt, du, oN, oO, oP, oQ, oR, oS, oT, oU, hy, oV, oW, hz, oX, oY int32
	var oZ, o0, o1, o2, o3, o4, hA, o5, o6, o7, eW, o8, hB, o9, pa, hC int32
	var aC, cr, aD, Q, Z, hD, pb, eX, pc, hE, pd, pe, eY, eZ, pf, hF int32
	var pg, ph, hG, hH, aU, pi, pj, hI, dv, ao, pk, pl, hJ, cs, ct, pm int32
	var hK, pn, e0, po, pp, pq, pr, ps, bj, pt, pu, pv, pw, px, aE, e1 int32
	var e2, hL, hM, py, pz, pA, pB, pC, pD, pE, dw, pF, hN, hO, pG, pH int32
	var cu, aV, pI, hP, pJ, hQ, pK, pL, e3, pM, aO, pN, pO, pP, pQ, pR int32
	var pS, hR, pT, hS, dx, pU, pV, cv, pW, pX, pY, e4, e5, pZ, p0, p1 int32
	var p2, p3, p4, bk, p5, p6, p7, p8, p9, qa, qb, qc, hT, qd, hU, hV int32
	var qe, hW, hX, dy, hY, qf, hZ, qg, h0, cw, cx, qh, h1, qi, e6, qj int32
	var qk, ql, qm, qn, bl, qo, qp, qq, qr, qs, aF, e7, e8, h2, h3, qt int32
	var qu, qv, qw, qx, qy, qz, dz, qA, h4, h5, qB, qC, cy, aW, qD, h6 int32
	var qE, h7, qF, qG, e9, qH, aP, qI, qJ, qK, qL, qM, qN, h8, qO, h9 int32
	var dA, qP, qQ, cz, qR, qS, qT, fa, fb, qU, qV, qW, qX, qY, qZ, bm int32
	var q0, q1, q2, q3, q4, q5, q6, q7, ia, q8, ib, ic, q9, id, ie, bP int32
	var cA, ra, rb, ig, rc, rd, re, rf, rg, cB, rh, ri, rj, rk, aG, bn int32
	var cC, fc, rl, rm, rn, ro, rp, rq, rr, ih, rs, rt, ii, fd, ij, ik int32
	var ru, il, rv, rw, rx, ry, at, rz, rA, rB, rC, dB, rD, fe, ff, rE int32
	var rF, rG, rH, rI, rJ, rK, cD, rL, rM, rN, rO, rP, bo, bp, bq, Y int32
	var im, in, io, br, rQ, ip, fg, au, rR, iq, rS, rT, ir, rU, is, it int32
	var fh, fi, fj, rV, rW, rX, rY, rZ, r0, iu, r1, r2, dC, dD, r3, r4 int32
	var r5, r6, r7, r8, r9, sa, iv, sb, sc, iw, sd, se, sf, sg, sh, si int32
	var sj, sk, ix, sl, sm, sn, fk, so, iy, sp, sq, iz, cE, av, aH, iA int32
	var sr, fl, ss, iB, st, su, fm, fn, sv, iC, sw, sx, iD, iE, bs, sy int32
	var iF, fo, sz, iG, sA, sB, sC, sD, sE, cF, sF, sG, sH, sI, aI, bt int32
	var cG, fp, sJ, sK, sL, sM, sN, sO, sP, iH, sQ, sR, iI, fq, iJ, iK int32
	var sS, iL, sT, sU, sV, sW, aw, sX, sY, sZ, s0, dE, s1, fr, fs, s2 int32
	var s3, s4, s5, s6, s7, s8, cH, s9, ta, tb, tc, aa, ac, ad, ax, ae int32
	var af, ag, ah, td, iM, iN, ft, te, iO, tf, tg, th, ti, tj, iP, tk int32
	var tl, bQ, fu, tm, tn, to, tp, tq, tr, ts, fv, tt, tu, iQ, tv, cI int32
	var iR, iS, tw, iT, tx, ty, tz, tA, tB, fw, tC, iU, tD, ay, fx, tE int32
	var tF, tG, tH, iV, tI, iW, fy, tJ, iX, tK, tL, iY, iZ, cJ, tM, i0 int32
	var i1, i2, i3, tN, tO, tP, tQ, tR, tS, i4, tT, tU, tV, tW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, tX, tY, tZ, i5, i6, i7, i8, i9, ja, jb int32
	var jc, t0, bu, bv, bw, jd, cK, bx, by, cL, t1, t2, dF, t3, dG, t4 int32
	var t5, t6, t7, dH, cM, cN, t8, t9, ua, je, fz, fA, ub, fB, fC, fD int32
	var uc, ud, ue, jf, dI, uf, jg, ug, uh, jh, ai, bR, cO, bz, ui, uj int32
	var uk, ji, jj, jk, dJ, dK, dL, fE, dM, dN, dO, dP, dQ, dR, ul, jl int32
	var dS, jm, jn, jo, jp, dT, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, um, un, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, uo int32
	var up, uq, cP, dU, dV, cQ, dW, dX, dY, dZ, cR, d0, d1, d2, ur, us int32
	var ut, uu, uv, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, uw, ux, uy, uz, uA, uB, R, uC, uD, uE int32
	var uF, d3, jq, jr, B, bA, bB, cS, uG, T, uH, uI, uJ, uK, uL, b4 int64
	var js, cT, jt, uM, uN, d4, ju, uO, jv, jw, jx, bC, uP, bD, aJ, jy int64
	var cU, uQ, uR, d5, jz, uS, jA, jB, jC, bE, uT, fQ, jD, cV, uU, uV int64
	var d6, jE, uW, jF, jG, jH, bF, uX, fR, cW, uY, U, uZ, u0, u1, u2 int64
	var u3, b5, d7, u4, V, u5, u6, u7, u8, u9, aj, a5, jI, bG, d8, fS int64
	var b6, d9, y int64
	var va, ea, A, vb, vc, jJ, cX, b7, cY, bH, W, bI, ak, a6, jK, bJ float64
	var eb, fT, b8, ec, z float64
	_, _ = mK, mM
	al = 0
	jL = m.G1
	if jL == 2 {
		goto U
	}
	b9 = l0
	a7 = l1
	bK = l2
	cZ = l3
	fU = al
	c0 = al
	fV = al
	c1 = al
	c2 = al
	fW = al
	ed = al
	c3 = al
	c4 = al
	c5 = al
	c6 = al
	d3 = 0
	ea = float64(0)
V:
	j5 = m.G1
	if j5 == 2 {
		goto W
	}
	i = al
X:
	kc = m.G1
	if kc == 0 {
		goto Y
	}
	ca = fU
	c = fV
	c7 = fW
Z:
	kf = m.G1
	fY = 0
	if base.B2i32(kf == fY)|base.B2i32(i == fY) != 0 {
		goto aa
	}
	d = ed
ab:
	ki = m.G1
	if ki != 0 {
		goto ac
	}
	ee = base.B2i32(d == 0)
ad:
	kj = m.G1
	if kj == 0 {
		goto ae
	}
	c8 = ee
af:
	kk = m.G1
	if kk == 0 {
		goto ag
	}
	f0 = a7
	f1 = bK
	f2 = c8
	f = c5
	g = c6
ah:
	L = b9
	C = f0
	D = f1
	f3 = ca
	f4 = c0
	a8 = c1
	X = c2
	e = f2
	f5 = c3
	N = c4
	jq = d3
	A = ea
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = m.G1
	if kl == 0 {
		goto aj
	}
	aK = f3
	c9 = f4
	a9 = f5
	B = jq
ak:
	km = m.G1
	if km == 0 {
		goto al
	}
	ef = c9
am:
	kn = m.G1
	if kn == 0 {
		goto an
	}
	eh = ef
ao:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 1) != 0 {
		goto ap
	}
	ga = a9
aq:
	ej = eh
	da = ga
ar:
	kt = m.G1
	if da != 0 {
		goto as
	}
	gb = 1
at:
	if gb == 0 {
		ep = ej
		h = da
		goto au
	}
	db = ej
	dc = da
av:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(i == 2) != 0 {
		goto aw
	}
ax:
	ld = m.G1
	if ld == 0 {
		bS = L
		bT = C
		bU = D
		bV = aK
		bW = db
		bX = a8
		bY = X
		bZ = e
		b0 = dc
		b1 = N
		b2 = f
		b3 = g
		b6 = B
		b8 = A
		goto f
	}
	ep = db
	h = dc
au:
	le = m.G1
	if le == 0 {
		goto ay
	}
	aQ = aK
	aq = ep
	az = a8
az:
	lj = m.G1
	if lj == 0 {
		goto aA
	}
aB:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(i == 3) != 0 {
		goto aC
	}
	ba = aQ
aD:
	ln = m.G1
	if ln == 0 {
		goto aE
	}
	dd = L
aF:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(i == 4) != 0 {
		goto aG
	}
	de = dd
aH:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(i == 5) != 0 {
		goto aI
	}
aJ:
	lu = m.G1
	if lu == 0 {
		bS = de
		bT = C
		bU = D
		bV = ba
		bW = aq
		bX = az
		bY = X
		bZ = e
		b0 = h
		b1 = N
		b2 = f
		b3 = g
		b6 = B
		b8 = A
		goto f
	}
	am = de
	F = ba
aK:
	lv = m.G1
	if lv == 0 {
		goto aL
	}
	eq = aq
	bM = az
aM:
	lw = m.G1
	if lw == 0 {
		goto aN
	}
	es = eq
	et = X
aO:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(i == 6) != 0 {
		goto aP
	}
	gC = et
aQ:
	lC = m.G1
	if lC == 0 {
		goto aR
	}
	gD = bM
aS:
	eu = es
	bN = gD
	E = gC
H:
	lE = m.G1
	if lE != 0 {
		goto aT
	}
	ev = base.B2i32(bN&2 == 0)
aU:
	lF = m.G1
	if lF == 0 {
		goto aV
	}
	ex = ev
	ey = bN
	ez = N
aW:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(i == 7) != 0 {
		goto aX
	}
	gM = ey
aY:
	cd = ex
	S = ez
	G = gM
g:
	mh = m.G1
	if mh == 0 {
		goto aZ
	}
	ab = cd
a0:
	mk = m.G1
	if mk == 0 {
		goto a1
	}
	eB = F
a2:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(i == 8) != 0 {
		goto a3
	}
	dh = eB
a4:
	mo = m.G1
	if mo == 0 {
		goto a5
	}
	di = am
	aR = dh
a6:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(i == 9) != 0 {
		goto a7
	}
	gR = di
a8:
	mt = m.G1
	if mt == 0 {
		goto a9
	}
	dj = gR
	O = C
ba:
	mu = m.G1
	if mu == 0 {
		goto bb
	}
	dk = dj
	P = D
bc:
	mv = m.G1
	if mv == 0 {
		goto bd
	}
	dl = dk
be:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(i == 10) != 0 {
		goto bf
	}
bg:
	mB = m.G1
	if mB == 0 {
		bc = dl
		bd = P
		goto h
	}
	eC = dl
I:
	mC = m.G1
	if mC == 0 {
		goto bh
	}
	dm = eC
bi:
	mE = m.G1
	if mE == 0 {
		goto bj
	}
	dn = dm
bk:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(i == 11) != 0 {
		goto bl
	}
	eD = P
bm:
	mJ = m.G1
	if mJ == 0 {
		goto bn
	}
	gZ = dn
bo:
	g0 = gZ
	eE = eD
bp:
	mO = m.G1
	if mO == 0 {
		goto bq
	}
	do = g0
br:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(i == 12) != 0 {
		goto bs
	}
bt:
	bc = do
	bd = eE
h:
	mS = m.G1
	if mS == 0 {
		goto bu
	}
bv:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(i == 13) != 0 {
		goto bw
	}
bx:
	mV = m.G1
	if mV == 0 {
		bS = bc
		bT = O
		bU = bd
		bV = aR
		bW = ab
		bX = G
		bY = E
		bZ = e
		b0 = h
		b1 = S
		b2 = f
		b3 = g
		b6 = B
		b8 = A
		goto f
	}
	ce = bc
	cf = O
	cg = bd
	ch = aR
J:
	mW = m.G1
	if mW != 0 {
		goto by
	}
	cS = base.I64_extend_i32_s(G)
bz:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(i == 14) != 0 {
		goto bA
	}
bB:
	nB = m.G1
	if nB == 0 {
		aa = ce
		ac = cf
		ad = cg
		ax = ch
		ae = ab
		af = G
		ag = E
		ah = S
		aj = cS
		ak = A
		goto b
	}
	H = ce
	I = cf
	J = cg
	an = ch
	g7 = ab
	g8 = G
	bO = E
	bf = S
	b4 = cS
bC:
	nC = m.G1
	if nC == 0 {
		goto bD
	}
	dq = g7
	aL = g8
bE:
	nD = m.G1
	if nD == 0 {
		goto bF
	}
	eJ = dq
bG:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(i == 15) != 0 {
		goto bH
	}
	jJ = A
bI:
	hc = eJ
	cX = jJ
bJ:
	nG = m.G1
	if nG == 0 {
		goto bK
	}
	hd = hc
	he = aL
bL:
	eL = hd
	aS = he
	b7 = cX
K:
	nI = m.G1
	if nI == 0 {
		goto bM
	}
	hh = eL
	cl = aS
	cY = b7
bN:
	nL = m.G1
	if nL == 0 {
		goto bO
	}
	cm = an
	cn = hh
	cT = b4
bP:
	nM = m.G1
	if cn != 0 {
		goto bQ
	}
	hj = 1
bR:
	if hj != 0 {
		goto bS
	}
bT:
	oA = m.G1
	if oA == 0 {
		goto bU
	}
	as = cm
	eR = cn
	aN = cl
	bD = cT
	bH = cY
L:
	oD = m.G1
	if oD == 0 {
		goto bV
	}
	eT = eR
	eU = bO
	eV = bf
bW:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(i == 17) != 0 {
		goto bX
	}
	hB = eU
bY:
	o9 = m.G1
	if o9 == 0 {
		goto bZ
	}
	hC = aN
b0:
	aC = as
	cr = eT
	aD = hC
	Q = hB
	Z = eV
	aJ = bD
	W = bH
i:
	hD = 514
	pb = m.G1
	if pb != 0 {
		goto b1
	}
	eX = base.B2i32(aD&hD != hD)
b2:
	pc = m.G1
	if pc == 0 {
		goto b3
	}
	eZ = eX
b4:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(i == 18) != 0 {
		goto b5
	}
	hG = aC
b6:
	hH = eZ
	aU = hG
b7:
	pi = m.G1
	if pi == 0 {
		goto b8
	}
	dv = hH
	ao = aD
b9:
	pk = m.G1
	if pk == 0 {
		goto ca
	}
	cs = aU
	ct = dv
	cU = aJ
cb:
	pm = m.G1
	if ct != 0 {
		goto cc
	}
	hK = 1
cd:
	if hK != 0 {
		goto ce
	}
cf:
	qa = m.G1
	if qa == 0 {
		goto cg
	}
	dy = cs
	hY = ct
	fQ = cU
ch:
	qf = m.G1
	if qf == 0 {
		goto ci
	}
	cw = dy
	cx = hY
	cV = fQ
cj:
	qh = m.G1
	if cx != 0 {
		goto ck
	}
	h1 = 1
cl:
	if h1 != 0 {
		goto cm
	}
cn:
	q5 = m.G1
	if q5 == 0 {
		goto co
	}
	bP = cw
	cA = cx
	fR = cV
M:
	ra = m.G1
	if ra != 0 {
		goto cp
	}
	cW = base.I64_extend_i32_s(Q)
cq:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(i == 21) != 0 {
		goto cr
	}
cs:
	rP = m.G1
	if rP == 0 {
		aa = H
		ac = I
		ad = J
		ax = bP
		ae = cA
		af = ao
		ag = Q
		ah = Z
		aj = cW
		ak = W
		goto b
	}
	bo = H
	bp = I
	bq = J
	Y = bP
	im = cA
	in = ao
	io = Q
	br = Z
	b5 = cW
	bI = W
ct:
	rQ = m.G1
	if rQ == 0 {
		goto cu
	}
	fg = im
	au = in
cv:
	rR = m.G1
	if rR == 0 {
		goto cw
	}
	fi = fg
	fj = io
cx:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(i == 22) != 0 {
		goto cy
	}
	iy = fj
cz:
	sp = m.G1
	if sp == 0 {
		goto cA
	}
	iz = au
cB:
	cE = fi
	av = iz
	aH = iy
j:
	iA = 514
	sr = m.G1
	if sr != 0 {
		goto cC
	}
	fl = base.B2i32(av&iA != iA)
cD:
	ss = m.G1
	if ss == 0 {
		goto cE
	}
	fn = fl
cF:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(i == 23) != 0 {
		goto cG
	}
	iD = Y
cH:
	iE = fn
	bs = iD
cI:
	sy = m.G1
	if sy == 0 {
		goto cJ
	}
	fo = iE
	d7 = b5
cK:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(i == 24) != 0 {
		goto cL
	}
cM:
	aa = bo
	ac = bp
	ad = bq
	ax = bs
	ae = fo
	af = av
	ag = aH
	ah = br
	aj = d7
	ak = bI
b:
	td = m.G1
	if td == 0 {
		goto cN
	}
	ft = ax
cO:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(i == 25) != 0 {
		goto cP
	}
cQ:
	aX = aa
	aY = ac
	aZ = ad
	a0 = ft
	a1 = ae
	a2 = af
	a3 = ag
	a4 = ah
	a5 = aj
	a6 = ak
e:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(i == 26) != 0 {
		goto cR
	}
cS:
	tZ = m.G1
	if tZ == 0 {
		bS = aX
		bT = aY
		bU = aZ
		bV = a0
		bW = a1
		bX = a2
		bY = a3
		bZ = e
		b0 = h
		b1 = a4
		b2 = f
		b3 = g
		b6 = a5
		b8 = a6
		goto f
	}
	i5 = aX
	i6 = aY
	i7 = aZ
	i8 = a0
	i9 = a1
	ja = a2
	jb = a3
	jc = a4
	jI = a5
	jK = a6
cT:
	t0 = m.G1
	if t0 == 0 {
		goto cU
	}
cV:
	bu = i5
	bv = i6
	bw = i7
	jd = i8
	cK = i9
	bx = ja
	by = jb
	cL = jc
	bG = jI
	bJ = jK
cW:
	t1 = m.G1
	if t1 == 0 {
		goto cX
	}
	dF = jd
cY:
	t3 = m.G1
	if t3 == 0 {
		goto cZ
	}
	dG = dF
c0:
	t4 = m.G1
	if t4 == 0 {
		goto c1
	}
	dH = dG
	cM = cK
	cN = cL
c2:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(i == 27) != 0 {
		goto c3
	}
c4:
	ua = m.G1
	if ua == 0 {
		goto c5
	}
	je = dH
	fz = cM
	fA = cN
c6:
	ub = m.G1
	if ub == 0 {
		goto c7
	}
	fB = je
	fC = fz
	fD = fA
c8:
	uc = m.G1
	if uc == 0 {
		goto c9
	}
	dI = e
da:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(i == 28) != 0 {
		goto db
	}
	jh = fB
dc:
	ai = jh
	bR = fC
	cO = dI
	bz = fD
k:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(i == 29) != 0 {
		goto dd
	}
de:
	uk = m.G1
	if uk == 0 {
		goto df
	}
	jj = bR
	jk = cO
dg:
	dJ = bu
	dK = bv
	dL = bw
	fE = ai
	dM = jj
	dN = bx
	dO = by
	dP = jk
	dQ = h
	dR = bz
	d8 = bG
	eb = bJ
N:
	ul = m.G1
	if ul == 0 {
		goto dh
	}
	jn = dK
	jo = dL
	jp = fE
di:
	dT = dJ
	fF = jn
	fG = jo
	fH = jp
	fI = dM
	fJ = dN
	fK = dO
	fL = dP
	fM = dQ
	fN = dR
	fO = f
	fP = g
	fS = d8
	fT = eb
dj:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(i == 30) != 0 {
		goto dk
	}
dl:
	bS = dT
	bT = fF
	bU = fG
	bV = fH
	bW = fI
	bX = fJ
	bY = fK
	bZ = fL
	b0 = fM
	b1 = fN
	b2 = fO
	b3 = fP
	b6 = fS
	b8 = fT
f:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(i == 31) != 0 {
		goto dm
	}
dn:
	uq = m.G1
	if uq == 0 {
		goto l
	}
	cP = bS
	dU = bT
	dV = bU
	cQ = bV
	dW = bW
	dX = bX
	dY = bY
	dZ = bZ
	cR = b0
	d0 = b1
	d1 = b2
	d2 = b3
	d9 = b6
	ec = b8
O:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(i == 32) != 0 {
		goto do
	}
dp:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(i == 33) != 0 {
		goto dq
	}
l:
	uv = m.G1
	if uv == 0 {
		goto dr
	}
ds:
	m.StepsLeft = b
	return
U:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 76
	jP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(K)))
	jR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jU = *(*int32)(unsafe.Add(a, uint32(K)+20))
	jV = *(*int32)(unsafe.Add(a, uint32(K)+24))
	jW = *(*int32)(unsafe.Add(a, uint32(K)+28))
	jX = *(*int32)(unsafe.Add(a, uint32(K)+32))
	jY = *(*int32)(unsafe.Add(a, uint32(K)+36))
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+40))
	uF = *(*int64)(unsafe.Add(a, uint32(K)+44))
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+52))
	j1 = *(*int32)(unsafe.Add(a, uint32(K)+56))
	va = *(*float64)(unsafe.Add(a, uint32(K)+60))
	j2 = *(*int32)(unsafe.Add(a, uint32(K)+68))
	j3 = *(*int32)(unsafe.Add(a, uint32(K)+72))
	j4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = jQ
	a7 = j4
	bK = jR
	cZ = jS
	fU = jT
	c0 = jU
	fV = jV
	c1 = jW
	c2 = jX
	fW = jY
	ed = jZ
	c3 = j0
	c4 = j1
	c5 = j2
	c6 = j3
	d3 = uF
	ea = va
	goto V
a:
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = x
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA + 4
	uB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(R)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(R)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = u
	*(*float64)(unsafe.Add(a, uint32(R)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = w
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE + 76
	m.StepsLeft = b
	return
W:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	i = kb
	goto X
Y:
	kd = m.G0
	fX = kd + -64
	m.G0 = fX
	ke = *(*int32)(unsafe.Add(a, uint32(bK)))
	ca = ke
	c = fX
	c7 = base.B2i32(a7 != 1)
	goto Z
aa:
	m.StepsLeft = b - 1
	kg = Fn2723(m, b9, ca, c7)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		j = b9
		k = a7
		l = bK
		n = ca
		o = c0
		p = c1
		q = c2
		r = c7
		s = ed
		t = c3
		u = c4
		v = c5
		w = c6
		y = d3
		z = ea
		x = 0
		goto a
	}
	d = kg
	goto ab
ac:
	ee = c7
	goto ad
ae:
	if ee != 0 {
		goto l
	}
	c8 = base.B2i32(uint32(a7) < 3)
	goto af
ag:
	if c8 != 0 {
		dT = b9
		fF = a7
		fG = bK
		fH = ca
		fI = c0
		fJ = c1
		fK = c2
		fL = c8
		fM = c3
		fN = c4
		fO = c5
		fP = c6
		fS = d3
		fT = ea
		goto dj
	}
	fZ = 1
	f0 = bK + 8
	f1 = fZ
	f2 = 0
	f = a7 - fZ
	g = cZ - 2
	goto ah
aj:
	f6 = *(*int32)(unsafe.Add(a, uint32(C-4)))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6)+16)))
	jr = int64(1) << (uint(base.I64_extend_i32_u(f7)) % 64) & -6148914691236517206
	aK = f6
	c9 = base.B2i32(jr != 0)
	a9 = f7
	B = jr
	goto ak
al:
	if c9 != 0 {
		dJ = L
		dK = C
		dL = D
		fE = aK
		dM = c9
		dN = a8
		dO = X
		dP = e
		dQ = a9
		dR = N
		d8 = B
		eb = A
		goto N
	}
	f8 = 514
	ef = base.B2i32(a9&f8 != f8)
	goto am
an:
	if ef != 0 {
		goto dt
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+18)))
	ko = base.B2i32(f9 != 1)
	if f9 == 1 {
		kp = *(*int32)(unsafe.Add(a, uint32(aK)+8))
		ej = ko
		da = kp
		goto ar
	}
dt:
	eg = a9 & 1
	if eg != 0 {
		db = eg
		dc = a9
		goto av
	}
	eh = eg
	goto ao
ap:
	ei = 1
	m.StepsLeft = b - 1
	kr = Fn1671(m, aK, ei)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == ei {
		j = L
		k = C
		l = D
		n = aK
		o = eh
		p = a8
		q = X
		r = e
		s = d
		t = a9
		u = N
		v = f
		w = g
		y = B
		z = A
		x = ei
		goto a
	}
	ga = kr
	goto aq
as:
	gb = kt
	goto at
aw:
	gc = 0
	kv = m.G1
	if kv == 2 {
		goto du
	}
	bL = L
	ek = gc
dv:
	kC = m.G1
	if kC == 2 {
		goto dw
	}
	el = gc
dx:
	kJ = m.G1
	kK = m.G1
	if kK != 0 {
		goto dy
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bL)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+17)))
	cb = ge
	gf = base.B2i32(kL&144 == 0)
dz:
	if gf != 0 {
		goto dA
	}
	gg = 1
dB:
	if gg != 0 {
		goto dC
	}
dD:
	kQ = m.G1
	if kQ == 0 {
		goto dE
	}
dF:
	em = cb
dG:
	kS = m.G1
	if kS == 0 {
		goto dH
	}
	ap = bL
	en = em
dI:
	kU = m.G1
	if kU == 0 {
		goto dJ
	}
	eo = en
dK:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(el == 1) != 0 {
		goto dL
	}
dM:
	k1 = m.G1
	if k1 == 0 {
		goto dN
	}
c:
	lc = m.G1
	if lc == 1 {
		j = L
		k = C
		l = D
		n = aK
		o = db
		p = a8
		q = X
		r = e
		s = d
		t = dc
		u = N
		v = f
		w = g
		y = B
		z = A
		x = 2
		goto a
	}
	goto ax
du:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 8
	kz = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(gd)))
	kB = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	bL = kA
	ek = kB
	goto dv
P:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = gs
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gq
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = gr
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 8
	goto c
dw:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	el = kI
	goto dx
dy:
	cb = ek
	gf = ek
	goto dz
dA:
	gg = kJ
	goto dB
dC:
	kM = m.G1
	gh = 0
	if base.B2i32(kM == gh)|base.B2i32(el == gh) != 0 {
		goto dO
	}
dP:
	kO = m.G1
	if kO == 0 {
		goto dQ
	}
	goto dD
dO:
	m.StepsLeft = b - 1
	Fn1724(m, cb)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		gq = bL
		gr = cb
		gs = 0
		goto P
	}
	goto dP
dQ:
	kP = *(*int32)(unsafe.Add(a, uint32(bL)))
	em = kP
	goto dG
dE:
	kR = 1
	*(*uint16)(unsafe.Add(a, uint32(cb)+16)) = uint16(kR)
	goto dF
dH:
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = 7
	gi = *(*int32)(unsafe.Add(a, uint32(em)+20))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+83)))
	ap = gi
	en = kT
	goto dI
dJ:
	if en != 0 {
		goto c
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+84)))
	if kV != 0 {
		goto c
	}
	kW = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+83)) = uint8(kW)
	kX = *(*int32)(unsafe.Add(a, uint32(ap)+220))
	if 0 < kX {
		goto dR
	}
dS:
	gj = 0
	*(*uint16)(unsafe.Add(a, uint32(ap)+332)) = uint16(gj)
	kY = *(*int32)(unsafe.Add(a, uint32(ap)+328))
	*(*int32)(unsafe.Add(a, uint32(ap)+328)) = kY + 1
	gk = *(*int32)(unsafe.Add(a, uint32(ap)+288))
	if gk == gj {
		goto c
	}
	eo = gk
	goto dK
dR:
	*(*int32)(unsafe.Add(a, uint32(ap)+320)) = 1
	goto dS
dL:
	m.StepsLeft = b - 1
	Fn1719(m, eo, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	gl = 1
	k0 = m.G1
	if k0 == gl {
		gq = ap
		gr = eo
		gs = gl
		goto P
	}
	goto dM
dN:
	gm = *(*int32)(unsafe.Add(a, uint32(ap)+288))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = 7
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+164))
	if gn == 0 {
		goto c
	}
	cc = gn
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = 7
	k2 = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	*(*int32)(unsafe.Add(a, uint32(cc)+40)) = k2 + 1
	gp = *(*int32)(unsafe.Add(a, uint32(cc)+164))
	if gp != 0 {
		cc = gp
		goto dT
	}
	goto c
ay:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if lf == 36 {
		gu = *(*int32)(unsafe.Add(a, uint32(C)))
		gv = int32(*(*uint16)(unsafe.Add(a, uint32(gu)+16)))
		bA = 0
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bA
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bA
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bA
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = bA
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bA
		*(*int64)(unsafe.Add(a, uint32(c))) = bA
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
		lg = *(*int32)(unsafe.Add(a, uint32(L)))
		lh = *(*int32)(unsafe.Add(a, uint32(lg)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = lh
		li = int32(*(*uint8)(unsafe.Add(a, uint32(gv&63)+uint32(_consts[12]))))
		aQ = gu
		aq = li - 1
		az = gv
		goto az
	}
	cP = L
	dU = C
	dV = D
	cQ = e
	dW = ep
	dX = a8
	dY = X
	dZ = e
	cR = h
	d0 = N
	d1 = f
	d2 = g
	d9 = B
	ec = A
	goto O
aA:
	switch aq {
	case 0:
		bo = L
		bp = C
		bq = D
		Y = aQ
		im = aq
		in = az
		io = X
		br = N
		b5 = B
		bI = A
		goto ct
	case 1:
		H = L
		I = C
		J = D
		an = aQ
		g7 = aq
		g8 = az
		bO = X
		bf = N
		b4 = B
		goto bC
	case 2:
		am = L
		F = aQ
		goto aK
	case 3:
	default:
		i5 = L
		i6 = C
		i7 = D
		i8 = aQ
		i9 = aq
		ja = az
		jb = X
		jc = N
		jI = B
		jK = A
		goto cT
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	ll = Fn2176(m, aQ, c)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		j = L
		k = C
		l = D
		n = aQ
		o = aq
		p = az
		q = X
		r = e
		s = d
		t = h
		u = N
		v = f
		w = g
		y = B
		z = A
		x = 3
		goto a
	}
	ba = ll
	goto aD
aE:
	if ba != 0 {
		aa = L
		ac = C
		ad = D
		ax = ba
		ae = aq
		af = az
		ag = X
		ah = N
		aj = B
		ak = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 1
	lo = *(*int32)(unsafe.Add(a, uint32(L)))
	dd = lo
	goto aF
aG:
	gw = 1
	m.StepsLeft = b - 1
	lq = Fn1723(m, dd, 16808391, -1, gw, -1)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == gw {
		j = dd
		k = C
		l = D
		n = ba
		o = aq
		p = az
		q = X
		r = e
		s = d
		t = h
		u = N
		v = f
		w = g
		y = B
		z = A
		x = 4
		goto a
	}
	de = lq
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2179(m, c)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		j = de
		k = C
		l = D
		n = ba
		o = aq
		p = az
		q = X
		r = e
		s = d
		t = h
		u = N
		v = f
		w = g
		y = B
		z = A
		x = 5
		goto a
	}
	goto aJ
aL:
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	gy = 514
	eq = base.B2i32(gx&gy != gy)
	bM = gx
	goto aM
aN:
	if eq != 0 {
		goto dU
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	lx = base.B2i32(gz != 1)
	if gz == 1 {
		ly = *(*int32)(unsafe.Add(a, uint32(F)+8))
		eu = lx
		bN = bM
		E = ly
		goto H
	}
dU:
	gA = 0
	er = bM & 1
	if er != 0 {
		eu = er
		bN = bM
		E = gA
		goto H
	}
	es = er
	et = gA
	goto aO
aP:
	gB = 1
	m.StepsLeft = b - 1
	lA = Fn1671(m, F, gB)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == gB {
		j = am
		k = C
		l = D
		n = F
		o = es
		p = bM
		q = et
		r = e
		s = d
		t = h
		u = N
		v = f
		w = g
		y = B
		z = A
		x = 6
		goto a
	}
	gC = lA
	goto aQ
aR:
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	gD = lD
	goto aS
aT:
	ev = eu
	goto aU
aV:
	if ev != 0 {
		goto dV
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	lG = base.B2i32(gE != 1)
	if gE == 1 {
		lH = *(*int32)(unsafe.Add(a, uint32(F)+12))
		cd = lG
		S = N
		G = lH
		goto g
	}
dV:
	bb = bN & 65535
	if bN&16 != 0 {
		goto dW
	}
	gH = 0
	ew = bb & 1
	if ew != 0 {
		cd = ew
		S = bb
		G = gH
		goto g
	}
	ex = ew
	ey = gH
	ez = bb
	goto aW
dW:
	gF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	lI = base.B2i32(bb&1024 == 0)
	if bb&1024 == 0 {
		cd = lI
		S = bb
		G = gF
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	cd = gG
	S = bb
	G = gF + gG
	goto g
aX:
	lK = m.G1
	if lK == 2 {
		goto dX
	}
	df = F
	dg = 1
dY:
	lR = m.G1
	lS = m.G1
	if lS == 2 {
		goto dZ
	}
	gJ = 0
d0:
	if base.B2i32(lR == 0)|base.B2i32(gJ == 0) != 0 {
		goto d1
	}
	gK = dg
d2:
	l5 = m.G1
	if l5 == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mg = m.G1
	if mg == 1 {
		j = am
		k = C
		l = D
		n = F
		o = ex
		p = ey
		q = E
		r = e
		s = d
		t = h
		u = ez
		v = f
		w = g
		y = B
		z = A
		x = 7
		goto a
	}
	gM = eA
	goto aY
dX:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 8
	lO = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(gI)))
	lQ = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	df = lP
	dg = lQ
	goto dY
d4:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = df
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = dg
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 8
	eA = 0
	goto m
dZ:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	gJ = lY
	goto d0
d1:
	m.StepsLeft = b - 1
	lZ = Fn1671(m, df, dg)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		goto d4
	}
	gK = lZ
	goto d2
d3:
	if gK != 0 {
		l6 = *(*int32)(unsafe.Add(a, uint32(df)+12))
		eA = l6
		goto m
	}
	eA = 0
	goto m
aZ:
	mi = base.B2i32(E == 0)
	if E == 0 {
		aX = am
		aY = C
		aZ = D
		a0 = F
		a1 = mi
		a2 = G
		a3 = E
		a4 = S
		a5 = B
		a6 = A
		goto e
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	ab = base.B2i32(mj&8 == 0)
	goto a0
a1:
	if ab != 0 {
		ce = am
		cf = C
		cg = D
		ch = F
		goto J
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	gO = base.B2i32(gN != 74)
	if gN != 74 {
		ce = am
		cf = C
		cg = D
		ch = gO
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	eB = gO
	goto a2
a3:
	m.StepsLeft = b - 1
	mm = Fn2190(m, c, am)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		j = am
		k = C
		l = D
		n = eB
		o = ab
		p = G
		q = E
		r = e
		s = d
		t = h
		u = S
		v = f
		w = g
		y = B
		z = A
		x = 8
		goto a
	}
	dh = mm
	goto a4
a5:
	gP = base.B2i32(dh == 0)
	if dh == 0 {
		aa = am
		ac = C
		ad = D
		ax = gP
		ae = ab
		af = G
		ag = E
		ah = S
		aj = B
		ak = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = 1
	mp = *(*int32)(unsafe.Add(a, uint32(am)))
	di = mp
	aR = gP
	goto a6
a7:
	gQ = 1
	m.StepsLeft = b - 1
	mr = Fn1723(m, di, 16923216, -1, gQ, -1)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == gQ {
		j = di
		k = C
		l = D
		n = aR
		o = ab
		p = G
		q = E
		r = e
		s = d
		t = h
		u = S
		v = f
		w = g
		y = B
		z = A
		x = 9
		goto a
	}
	gR = mr
	goto a8
a9:
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = base.B2i32(gS == 0)
	O = gS
	goto ba
bb:
	if dj != 0 {
		bc = dj
		bd = D
		goto h
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dk = base.B2i32(gT == 0)
	P = gT
	goto bc
bd:
	if dk != 0 {
		eC = dk
		goto I
	}
	mw = *(*int32)(unsafe.Add(a, uint32(P)+380))
	if uint32(mw) <= uint32(O) {
		goto d5
	}
	mx = *(*int32)(unsafe.Add(a, uint32(P)+372))
	if uint32(mx) <= uint32(O) {
		goto d6
	}
	my = *(*int32)(unsafe.Add(a, uint32(P)+376))
	if !(uint32(O) < uint32(my)) {
		gV = *(*int32)(unsafe.Add(a, uint32(P)+360))
		*(*int32)(unsafe.Add(a, uint32(O))) = gV
		*(*int32)(unsafe.Add(a, uint32(P)+360)) = O
		bc = gV
		bd = P
		goto h
	}
d5:
	gW = *(*int32)(unsafe.Add(a, uint32(P)+552))
	gX = base.B2i32(gW == 0)
	if gW == 0 {
		eC = gX
		goto I
	}
	dl = gX
	goto be
d6:
	gU = *(*int32)(unsafe.Add(a, uint32(P)+368))
	*(*int32)(unsafe.Add(a, uint32(O))) = gU
	*(*int32)(unsafe.Add(a, uint32(P)+368)) = O
	bc = gU
	bd = P
	goto h
bf:
	m.StepsLeft = b - 1
	Fn1657(m, P, O)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		j = dl
		k = O
		l = P
		n = aR
		o = ab
		p = G
		q = E
		r = e
		s = d
		t = h
		u = S
		v = f
		w = g
		y = B
		z = A
		x = 10
		goto a
	}
	goto bg
bh:
	mD = *(*int32)(unsafe.Add(a, _consts[7]))
	dm = base.B2i32(mD == 0)
	goto bi
bj:
	if dm != 0 {
		g0 = dm
		eE = P
		goto bp
	}
	mF = *(*int32)(unsafe.Add(a, _consts[8]))
	dn = mF
	goto bk
bl:
	m.StepsLeft = b - 1
	mH = m.T0[dn].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		j = dn
		k = O
		l = P
		n = aR
		o = ab
		p = G
		q = E
		r = e
		s = d
		t = h
		u = S
		v = f
		w = g
		y = B
		z = A
		x = 11
		goto a
	}
	eD = mH
	goto bm
bn:
	mK = 18698088
	mL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = mL - eD
	mM = 18698124
	mN = *(*int32)(unsafe.Add(a, _consts[10]))
	gY = mN - 1
	*(*int32)(unsafe.Add(a, _consts[10])) = gY
	gZ = gY
	goto bo
bq:
	mP = *(*int32)(unsafe.Add(a, _consts[11]))
	do = mP
	goto br
bs:
	m.StepsLeft = b - 1
	m.T0[do].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		j = do
		k = O
		l = eE
		n = aR
		o = ab
		p = G
		q = E
		r = e
		s = d
		t = h
		u = S
		v = f
		w = g
		y = B
		z = A
		x = 12
		goto a
	}
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2179(m, c)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		j = bc
		k = O
		l = bd
		n = aR
		o = ab
		p = G
		q = E
		r = e
		s = d
		t = h
		u = S
		v = f
		w = g
		y = B
		z = A
		x = 13
		goto a
	}
	goto bx
by:
	cS = B
	goto bz
bA:
	g1 = 0
	mY = m.G1
	if mY == 2 {
		goto d7
	}
	aA = c
	be = 10
	T = cS
	cj = E
	eF = g1
d8:
	m7 = m.G1
	if m7 == 2 {
		goto d9
	}
	g2 = g1
ea:
	ne = m.G1
	nf = m.G1
	if nf != 0 {
		goto eb
	}
	uH = int64(*(*uint32)(unsafe.Add(a, uint32(aA)+8)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eG = g3
	g4 = base.B2i32(uint64(base.I64_extend_i32_u(g3)+T+9) <= uint64(uH))
ec:
	if g4 != 0 {
		goto ed
	}
	g5 = 1
ee:
	if g5 != 0 {
		goto ef
	}
eg:
	nj = m.G1
	if nj == 0 {
		goto eh
	}
n:
	nA = m.G1
	if nA == 1 {
		j = ce
		k = cf
		l = cg
		n = ch
		o = ab
		p = G
		q = E
		r = e
		s = d
		t = h
		u = S
		v = f
		w = g
		y = cS
		z = A
		x = 14
		goto a
	}
	goto bB
d7:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 24
	m2 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	m4 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	uG = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	aA = m3
	be = m4
	T = uG
	cj = m5
	eF = m6
	goto d8
ei:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = 0
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aA
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = be
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = eG
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 24
	goto n
d9:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	g2 = nd
	goto ea
eb:
	eG = eF
	g4 = eF
	goto ec
ed:
	g5 = ne
	goto ee
ef:
	ng = m.G1
	g6 = 0
	if base.B2i32(ng == g6)|base.B2i32(g2 == g6) != 0 {
		goto ej
	}
ek:
	ni = m.G1
	if ni == 0 {
		goto n
	}
	goto eg
ej:
	m.StepsLeft = b - 1
	Fn2201(m, aA, be, T, cj)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ei
	}
	goto ek
eh:
	nk = *(*int32)(unsafe.Add(a, uint32(aA)))
	ar = nk + eG
	if uint64(T) <= 11 {
		goto el
	}
	if uint64(T) <= 255 {
		goto em
	}
	if uint64(T) <= 65535 {
		goto en
	}
	*(*uint8)(unsafe.Add(a, uint32(ar)+4)) = uint8(T)
	uJ = int64(uint64(T) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ar)+3)) = uint8(uJ)
	uK = int64(uint64(T) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(uK)
	uL = int64(uint64(T) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(uL)
	no = be | 224
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(no)
	dp = 5
o:
	np = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eH = dp + np
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = eH
	if cj == 0 {
		goto Q
	}
	eI = base.I32_wrap_i64(T)
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = eI + eH
	if eI == 0 {
		goto Q
	}
	nq = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, eH+nq, cj, eI)
Q:
	goto n
el:
	nl = base.I32_wrap_i64(T)<<4 | be
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(nl)
	dp = 1
	goto o
em:
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(T)
	nm = be | 192
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(nm)
	dp = 2
	goto o
en:
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(T)
	uI = int64(uint64(T) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(uI)
	nn = be | 208
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(nn)
	dp = 3
	goto o
bD:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+16)))
	dq = base.B2i32(g9&8 == 0)
	aL = g9
	goto bE
bF:
	if dq == 0 {
		goto eo
	}
	ha = aL & 36
	if ha != 0 {
		eL = ha
		aS = aL
		b7 = A
		goto K
	}
	hb = base.B2i32(aL&18 == 0)
	if aL&18 == 0 {
		eL = hb
		aS = aL
		b7 = A
		goto K
	}
	eJ = hb
	goto bG
eo:
	vb = *(*float64)(unsafe.Add(a, uint32(an)))
	hc = dq
	cX = vb
	goto bJ
bH:
	m.StepsLeft = b - 1
	vc = Fn1670(m, an)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		j = H
		k = I
		l = J
		n = an
		o = eJ
		p = aL
		q = bO
		r = e
		s = d
		t = h
		u = bf
		v = f
		w = g
		y = b4
		z = A
		x = 15
		goto a
	}
	jJ = vc
	goto bI
bK:
	eK = base.F64_ne(cX, cX)
	if eK != 0 {
		hh = eK
		cl = aL
		cY = cX
		goto bN
	}
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(an)+16)))
	hd = eK
	he = nH
	goto bL
bM:
	nJ = base.B2i32(aS&2 == 0)
	if aS&2 == 0 {
		as = an
		eR = nJ
		aN = aS
		bD = b4
		bH = b7
		goto L
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(an)+18)))
	hg = base.B2i32(hf != 1)
	if hf != 1 {
		as = an
		eR = hg
		aN = aS
		bD = b4
		bH = b7
		goto L
	}
	nK = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aC = an
	cr = hg
	aD = aS
	Q = nK
	Z = bf
	aJ = b4
	W = b7
	goto i
bO:
	js = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = hi
	cn = base.B2i32(uint64(base.I64_extend_i32_u(hi)+9) <= uint64(js))
	cT = js
	goto bP
bQ:
	hj = nM
	goto bR
bS:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(i == 16) != 0 {
		goto ep
	}
eq:
	oz = m.G1
	if oz == 0 {
		aa = H
		ac = I
		ad = J
		ax = cm
		ae = cn
		af = cl
		ag = bO
		ah = bf
		aj = cT
		ak = cY
		goto b
	}
	goto bT
ep:
	co = 0
	jt = 0
	nO = m.G1
	if nO == 2 {
		goto er
	}
	aB = c
	eM = co
	d4 = jt
	eN = co
	hk = co
	hl = co
	ju = jt
es:
	nY = m.G1
	if nY == 2 {
		goto et
	}
	dr = co
eu:
	n5 = m.G1
	if n5 == 0 {
		goto ev
	}
	cp = hk
	aT = hl
	bC = ju
ew:
	n8 = m.G1
	if cp != 0 {
		goto ex
	}
	ho = 1
ey:
	if ho != 0 {
		goto ez
	}
	aM = cp
eA:
	od = m.G1
	if od == 0 {
		goto eB
	}
eC:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(dr == 1) != 0 {
		goto eD
	}
	hr = aM
eE:
	ds = hr
eF:
	ok = m.G1
	if ok == 0 {
		goto eG
	}
	cq = ds
p:
	om = m.G1
	if om == 0 {
		goto eH
	}
eI:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(dr == 2) != 0 {
		goto eJ
	}
q:
	oy = m.G1
	if oy == 1 {
		j = H
		k = I
		l = J
		n = cm
		o = cn
		p = cl
		q = bO
		r = e
		s = d
		t = h
		u = bf
		v = f
		w = g
		y = cT
		z = cY
		x = 16
		goto a
	}
	goto eq
er:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 36
	nS = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(bg)))
	uM = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	uN = *(*int64)(unsafe.Add(a, uint32(bg)+24))
	nW = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	nX = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	aB = nT
	eM = nX
	d4 = uM
	eN = nU
	hk = nV
	hl = nW
	ju = uN
	goto es
r:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = eQ
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aB
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eM
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = eN
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = eP
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = aT
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 36
	goto q
et:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	dr = n4
	goto eu
ev:
	uO = int64(*(*uint32)(unsafe.Add(a, uint32(aB)+4)))
	jv = uO + d4
	hm = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if hm != 0 {
		goto eK
	}
	hn = 100
eL:
	jw = base.I64_extend_i32_u(hn)
	if uint64(jw) < uint64(jv+9) {
		goto eM
	}
	jx = jw
eN:
	n6 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	n7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	cp = n7
	aT = n6
	bC = jx
	goto ew
eK:
	hn = hm << 1
	goto eL
eM:
	jx = jv + 109
	goto eN
ex:
	ho = n8
	goto ey
ez:
	n9 = m.G1
	hp = 0
	if base.B2i32(n9 == hp)|base.B2i32(dr == hp) != 0 {
		goto eO
	}
	eO = cp
eP:
	oc = m.G1
	if oc == 0 {
		ds = eO
		goto eF
	}
	aM = eO
	goto eA
eO:
	m.StepsLeft = b - 1
	oa = Fn1678(m, aT, bC)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		eP = cp
		eQ = 0
		goto r
	}
	eO = oa
	goto eP
eB:
	oe = *(*int32)(unsafe.Add(a, uint32(aT)+380))
	if uint32(oe) <= uint32(aM) {
		goto s
	}
	of = *(*int32)(unsafe.Add(a, uint32(aT)+372))
	if uint32(of) <= uint32(aM) {
		goto eQ
	}
	og = *(*int32)(unsafe.Add(a, uint32(aT)+376))
	if uint32(aM) < uint32(og) {
		goto s
	}
	uP = int64(*(*uint16)(unsafe.Add(a, uint32(aT)+334)))
	if uint64(bC) <= uint64(uP) {
		cq = aM
		goto p
	}
s:
	goto eC
eQ:
	if 129 <= uint64(bC) {
		goto s
	}
	cq = aM
	goto p
eD:
	m.StepsLeft = b - 1
	oi = Fn1679(m, aT, aM, bC)
	a = m.M
	b = m.StepsLeft
	hq = 1
	oj = m.G1
	if oj == hq {
		eP = aM
		eQ = hq
		goto r
	}
	hr = oi
	goto eE
eG:
	if ds != 0 {
		cq = ds
		goto p
	}
	ol = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+35)) = uint8(ol)
	goto q
eH:
	*(*uint32)(unsafe.Add(a, uint32(aB)+8)) = uint32(bC)
	*(*int32)(unsafe.Add(a, uint32(aB))) = cq
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn2194(m, aB, eM, d4, eN)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		eP = cq
		eQ = 2
		goto r
	}
	goto q
bU:
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	oB = 0
	*(*uint8)(unsafe.Add(a, uint32(cm+hs))) = uint8(oB)
	oC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ht = oC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ht
	aa = H
	ac = I
	ad = J
	ax = ht
	ae = hs
	af = cl
	ag = bO
	ah = bf
	aj = cT
	ak = cY
	goto b
bV:
	bi = aN & 65535
	if aN&16 != 0 {
		goto eR
	}
	hw = 0
	eS = bi & 1
	if eS != 0 {
		aC = as
		cr = eS
		aD = aN
		Q = hw
		Z = bi
		aJ = bD
		W = bH
		goto i
	}
	eT = eS
	eU = hw
	eV = bi
	goto bW
eR:
	hu = *(*int32)(unsafe.Add(a, uint32(as)+12))
	oE = base.B2i32(bi&1024 == 0)
	if bi&1024 == 0 {
		aC = as
		cr = oE
		aD = aN
		Q = hu
		Z = bi
		aJ = bD
		W = bH
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(as)))
	aC = as
	cr = hv
	aD = aN
	Q = hu + hv
	Z = bi
	aJ = bD
	W = bH
	goto i
bX:
	oG = m.G1
	if oG == 2 {
		goto eS
	}
	dt = as
	du = 1
eT:
	oN = m.G1
	oO = m.G1
	if oO == 2 {
		goto eU
	}
	hy = 0
eV:
	if base.B2i32(oN == 0)|base.B2i32(hy == 0) != 0 {
		goto eW
	}
	hz = du
eX:
	oX = m.G1
	if oX == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o8 = m.G1
	if o8 == 1 {
		j = H
		k = I
		l = J
		n = as
		o = eT
		p = aN
		q = eU
		r = e
		s = d
		t = h
		u = eV
		v = f
		w = g
		y = bD
		z = bH
		x = 17
		goto a
	}
	hB = eW
	goto bY
eS:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 8
	oK = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(hx)))
	oM = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	dt = oL
	du = oM
	goto eT
eZ:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = 0
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dt
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = du
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 8
	eW = 0
	goto t
eU:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 4
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	hy = oU
	goto eV
eW:
	m.StepsLeft = b - 1
	oV = Fn1671(m, dt, du)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		goto eZ
	}
	hz = oV
	goto eX
eY:
	if hz != 0 {
		oY = *(*int32)(unsafe.Add(a, uint32(dt)+12))
		eW = oY
		goto t
	}
	eW = 0
	goto t
bZ:
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(as)+16)))
	hC = pa
	goto b0
b1:
	eX = cr
	goto b2
b3:
	if eX != 0 {
		goto e0
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+18)))
	pd = base.B2i32(hE != 1)
	if hE == 1 {
		pe = *(*int32)(unsafe.Add(a, uint32(aC)+8))
		hH = pd
		aU = pe
		goto b7
	}
e0:
	eY = aD & 1
	if eY != 0 {
		aX = H
		aY = I
		aZ = J
		a0 = aC
		a1 = eY
		a2 = aD
		a3 = Q
		a4 = Z
		a5 = aJ
		a6 = W
		goto e
	}
	eZ = eY
	goto b4
b5:
	hF = 1
	m.StepsLeft = b - 1
	pg = Fn1671(m, aC, hF)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == hF {
		j = H
		k = I
		l = J
		n = aC
		o = eZ
		p = aD
		q = Q
		r = e
		s = d
		t = h
		u = Z
		v = f
		w = g
		y = aJ
		z = W
		x = 18
		goto a
	}
	hG = pg
	goto b6
b8:
	pj = base.B2i32(aU == 0)
	if aU == 0 {
		aX = H
		aY = I
		aZ = J
		a0 = aU
		a1 = pj
		a2 = aD
		a3 = Q
		a4 = Z
		a5 = aJ
		a6 = W
		goto e
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	dv = base.B2i32(hI == 45)
	ao = hI
	goto b9
ca:
	if dv != 0 {
		dy = aU
		hY = dv
		fQ = aJ
		goto ch
	}
	pl = base.B2i32(ao != 73)
	if ao != 73 {
		bP = aU
		cA = pl
		fR = aJ
		goto M
	}
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = hJ
	ct = base.B2i32(uint64(base.I64_extend_i32_u(hJ)+14) <= uint64(jy))
	cU = jy
	goto cb
cc:
	hK = pm
	goto cd
ce:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(i == 19) != 0 {
		goto e1
	}
e2:
	p9 = m.G1
	if p9 == 0 {
		aa = H
		ac = I
		ad = J
		ax = cs
		ae = ct
		af = ao
		ag = Q
		ah = Z
		aj = cU
		ak = W
		goto b
	}
	goto cf
e1:
	e0 = 0
	po = m.G1
	if po == 2 {
		goto e3
	}
	aE = c
	e1 = 5
	d5 = 5
	e2 = 16944695
	hL = e0
	hM = e0
	jz = 0
e4:
	py = m.G1
	if py == 2 {
		goto e5
	}
	dw = e0
e6:
	pF = m.G1
	if pF == 0 {
		goto e7
	}
	cu = hL
	aV = hM
	bE = jz
e8:
	pI = m.G1
	if cu != 0 {
		goto e9
	}
	hP = 1
fa:
	if hP != 0 {
		goto fb
	}
	aO = cu
fc:
	pN = m.G1
	if pN == 0 {
		goto fd
	}
fe:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(dw == 1) != 0 {
		goto ff
	}
	hS = aO
fg:
	dx = hS
fh:
	pU = m.G1
	if pU == 0 {
		goto fi
	}
	cv = dx
u:
	pW = m.G1
	if pW == 0 {
		goto fj
	}
fk:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(dw == 2) != 0 {
		goto fl
	}
v:
	p8 = m.G1
	if p8 == 1 {
		j = H
		k = I
		l = J
		n = cs
		o = ct
		p = ao
		q = Q
		r = e
		s = d
		t = h
		u = Z
		v = f
		w = g
		y = cU
		z = W
		x = 19
		goto a
	}
	goto e2
e3:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 36
	ps = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(bj)))
	uQ = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	pv = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	uR = *(*int64)(unsafe.Add(a, uint32(bj)+24))
	pw = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	px = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aE = pt
	e1 = px
	d5 = uQ
	e2 = pu
	hL = pv
	hM = pw
	jz = uR
	goto e4
w:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = e5
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aE
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = e1
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = e2
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = e4
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(bk)+32)) = aV
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 36
	goto v
e5:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 4
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	dw = pE
	goto e6
e7:
	uS = int64(*(*uint32)(unsafe.Add(a, uint32(aE)+4)))
	jA = uS + d5
	hN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if hN != 0 {
		goto fm
	}
	hO = 100
fn:
	jB = base.I64_extend_i32_u(hO)
	if uint64(jB) < uint64(jA+9) {
		goto fo
	}
	jC = jB
fp:
	pG = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	pH = *(*int32)(unsafe.Add(a, uint32(aE)))
	cu = pH
	aV = pG
	bE = jC
	goto e8
fm:
	hO = hN << 1
	goto fn
fo:
	jC = jA + 109
	goto fp
e9:
	hP = pI
	goto fa
fb:
	pJ = m.G1
	hQ = 0
	if base.B2i32(pJ == hQ)|base.B2i32(dw == hQ) != 0 {
		goto fq
	}
	e3 = cu
fr:
	pM = m.G1
	if pM == 0 {
		dx = e3
		goto fh
	}
	aO = e3
	goto fc
fq:
	m.StepsLeft = b - 1
	pK = Fn1678(m, aV, bE)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		e4 = cu
		e5 = 0
		goto w
	}
	e3 = pK
	goto fr
fd:
	pO = *(*int32)(unsafe.Add(a, uint32(aV)+380))
	if uint32(pO) <= uint32(aO) {
		goto x
	}
	pP = *(*int32)(unsafe.Add(a, uint32(aV)+372))
	if uint32(pP) <= uint32(aO) {
		goto fs
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(aV)+376))
	if uint32(aO) < uint32(pQ) {
		goto x
	}
	uT = int64(*(*uint16)(unsafe.Add(a, uint32(aV)+334)))
	if uint64(bE) <= uint64(uT) {
		cv = aO
		goto u
	}
x:
	goto fe
fs:
	if 129 <= uint64(bE) {
		goto x
	}
	cv = aO
	goto u
ff:
	m.StepsLeft = b - 1
	pS = Fn1679(m, aV, aO, bE)
	a = m.M
	b = m.StepsLeft
	hR = 1
	pT = m.G1
	if pT == hR {
		e4 = aO
		e5 = hR
		goto w
	}
	hS = pS
	goto fg
fi:
	if dx != 0 {
		cv = dx
		goto u
	}
	pV = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+35)) = uint8(pV)
	goto v
fj:
	*(*uint32)(unsafe.Add(a, uint32(aE)+8)) = uint32(bE)
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn2194(m, aE, e1, d5, e2)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		e4 = cv
		e5 = 2
		goto w
	}
	goto v
cg:
	qb = *(*int32)(unsafe.Add(a, uint32(c)))
	qc = 85
	*(*uint8)(unsafe.Add(a, uint32(cs+qb))) = uint8(qc)
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hT + 6
	qd = *(*int32)(unsafe.Add(a, uint32(c)))
	hU = hT + qd
	hV = hU + 5
	qe = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(qe)
	hW = hU + 1
	hX = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	aa = H
	ac = I
	ad = J
	ax = hX
	ae = hW
	af = ao
	ag = Q
	ah = hV
	aj = cU
	ak = W
	goto b
ci:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+1)))
	qg = base.B2i32(hZ != 73)
	if hZ != 73 {
		bP = dy
		cA = qg
		fR = fQ
		goto M
	}
	jD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = h0
	cx = base.B2i32(uint64(base.I64_extend_i32_u(h0)+15) <= uint64(jD))
	cV = jD
	goto cj
ck:
	h1 = qh
	goto cl
cm:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(i == 20) != 0 {
		goto ft
	}
fu:
	q4 = m.G1
	if q4 == 0 {
		aa = H
		ac = I
		ad = J
		ax = cw
		ae = cx
		af = ao
		ag = Q
		ah = Z
		aj = cV
		ak = W
		goto b
	}
	goto cn
ft:
	e6 = 0
	qj = m.G1
	if qj == 2 {
		goto fv
	}
	aF = c
	e7 = 5
	d6 = 6
	e8 = 16944694
	h2 = e6
	h3 = e6
	jE = 0
fw:
	qt = m.G1
	if qt == 2 {
		goto fx
	}
	dz = e6
fy:
	qA = m.G1
	if qA == 0 {
		goto fz
	}
	cy = h2
	aW = h3
	bF = jE
fA:
	qD = m.G1
	if cy != 0 {
		goto fB
	}
	h6 = 1
fC:
	if h6 != 0 {
		goto fD
	}
	aP = cy
fE:
	qI = m.G1
	if qI == 0 {
		goto fF
	}
fG:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(dz == 1) != 0 {
		goto fH
	}
	h9 = aP
fI:
	dA = h9
fJ:
	qP = m.G1
	if qP == 0 {
		goto fK
	}
	cz = dA
y:
	qR = m.G1
	if qR == 0 {
		goto fL
	}
fM:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(dz == 2) != 0 {
		goto fN
	}
z:
	q3 = m.G1
	if q3 == 1 {
		j = H
		k = I
		l = J
		n = cw
		o = cx
		p = ao
		q = Q
		r = e
		s = d
		t = h
		u = Z
		v = f
		w = g
		y = cV
		z = W
		x = 20
		goto a
	}
	goto fu
fv:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 36
	qn = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(qn)))
	qo = *(*int32)(unsafe.Add(a, uint32(bl)))
	uU = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	uV = *(*int64)(unsafe.Add(a, uint32(bl)+24))
	qr = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	qs = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aF = qo
	e7 = qs
	d6 = uU
	e8 = qp
	h2 = qq
	h3 = qr
	jE = uV
	goto fw
A:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = fb
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aF
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = e7
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = e8
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = fa
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(bm)+32)) = aW
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 36
	goto z
fx:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	dz = qz
	goto fy
fz:
	uW = int64(*(*uint32)(unsafe.Add(a, uint32(aF)+4)))
	jF = uW + d6
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if h4 != 0 {
		goto fO
	}
	h5 = 100
fP:
	jG = base.I64_extend_i32_u(h5)
	if uint64(jG) < uint64(jF+9) {
		goto fQ
	}
	jH = jG
fR:
	qB = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	qC = *(*int32)(unsafe.Add(a, uint32(aF)))
	cy = qC
	aW = qB
	bF = jH
	goto fA
fO:
	h5 = h4 << 1
	goto fP
fQ:
	jH = jF + 109
	goto fR
fB:
	h6 = qD
	goto fC
fD:
	qE = m.G1
	h7 = 0
	if base.B2i32(qE == h7)|base.B2i32(dz == h7) != 0 {
		goto fS
	}
	e9 = cy
fT:
	qH = m.G1
	if qH == 0 {
		dA = e9
		goto fJ
	}
	aP = e9
	goto fE
fS:
	m.StepsLeft = b - 1
	qF = Fn1678(m, aW, bF)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		fa = cy
		fb = 0
		goto A
	}
	e9 = qF
	goto fT
fF:
	qJ = *(*int32)(unsafe.Add(a, uint32(aW)+380))
	if uint32(qJ) <= uint32(aP) {
		goto B
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aW)+372))
	if uint32(qK) <= uint32(aP) {
		goto fU
	}
	qL = *(*int32)(unsafe.Add(a, uint32(aW)+376))
	if uint32(aP) < uint32(qL) {
		goto B
	}
	uX = int64(*(*uint16)(unsafe.Add(a, uint32(aW)+334)))
	if uint64(bF) <= uint64(uX) {
		cz = aP
		goto y
	}
B:
	goto fG
fU:
	if 129 <= uint64(bF) {
		goto B
	}
	cz = aP
	goto y
fH:
	m.StepsLeft = b - 1
	qN = Fn1679(m, aW, aP, bF)
	a = m.M
	b = m.StepsLeft
	h8 = 1
	qO = m.G1
	if qO == h8 {
		fa = aP
		fb = h8
		goto A
	}
	h9 = qN
	goto fI
fK:
	if dA != 0 {
		cz = dA
		goto y
	}
	qQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+35)) = uint8(qQ)
	goto z
fL:
	*(*uint32)(unsafe.Add(a, uint32(aF)+8)) = uint32(bF)
	*(*int32)(unsafe.Add(a, uint32(aF))) = cz
	goto fM
fN:
	m.StepsLeft = b - 1
	Fn2194(m, aF, e7, d6, e8)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		fa = cz
		fb = 2
		goto A
	}
	goto z
co:
	q6 = *(*int32)(unsafe.Add(a, uint32(c)))
	q7 = 101
	*(*uint8)(unsafe.Add(a, uint32(cw+q6))) = uint8(q7)
	ia = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ia + 7
	q8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ib = ia + q8
	ic = ib + 5
	q9 = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(ic))) = uint16(q9)
	id = ib + 1
	ie = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(id))) = ie
	aa = H
	ac = I
	ad = J
	ax = ie
	ae = id
	af = ao
	ag = Q
	ah = ic
	aj = cV
	ak = W
	goto b
cp:
	cW = fR
	goto cq
cr:
	ig = 0
	rc = m.G1
	if rc == 2 {
		goto fV
	}
	aG = c
	bn = 5
	U = cW
	cC = bP
	fc = ig
fW:
	rl = m.G1
	if rl == 2 {
		goto fX
	}
	ih = ig
fY:
	rs = m.G1
	rt = m.G1
	if rt != 0 {
		goto fZ
	}
	uZ = int64(*(*uint32)(unsafe.Add(a, uint32(aG)+8)))
	ii = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fd = ii
	ij = base.B2i32(uint64(base.I64_extend_i32_u(ii)+U+9) <= uint64(uZ))
f0:
	if ij != 0 {
		goto f1
	}
	ik = 1
f2:
	if ik != 0 {
		goto f3
	}
f4:
	rx = m.G1
	if rx == 0 {
		goto f5
	}
C:
	rO = m.G1
	if rO == 1 {
		j = H
		k = I
		l = J
		n = bP
		o = cA
		p = ao
		q = Q
		r = e
		s = d
		t = h
		u = Z
		v = f
		w = g
		y = cW
		z = W
		x = 21
		goto a
	}
	goto cs
fV:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 24
	rg = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(rg)))
	rh = *(*int32)(unsafe.Add(a, uint32(cB)))
	ri = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	uY = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	rk = *(*int32)(unsafe.Add(a, uint32(cB)+20))
	aG = rh
	bn = ri
	U = uY
	cC = rj
	fc = rk
	goto fW
f6:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = 0
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aG
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bn
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(cD)+20)) = fd
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 24
	goto C
fX:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	ih = rr
	goto fY
fZ:
	fd = fc
	ij = fc
	goto f0
f1:
	ik = rs
	goto f2
f3:
	ru = m.G1
	il = 0
	if base.B2i32(ru == il)|base.B2i32(ih == il) != 0 {
		goto f7
	}
f8:
	rw = m.G1
	if rw == 0 {
		goto C
	}
	goto f4
f7:
	m.StepsLeft = b - 1
	Fn2201(m, aG, bn, U, cC)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		goto f6
	}
	goto f8
f5:
	ry = *(*int32)(unsafe.Add(a, uint32(aG)))
	at = ry + fd
	if uint64(U) <= 11 {
		goto f9
	}
	if uint64(U) <= 255 {
		goto ga
	}
	if uint64(U) <= 65535 {
		goto gb
	}
	*(*uint8)(unsafe.Add(a, uint32(at)+4)) = uint8(U)
	u1 = int64(uint64(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(at)+3)) = uint8(u1)
	u2 = int64(uint64(U) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(at)+2)) = uint8(u2)
	u3 = int64(uint64(U) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(u3)
	rC = bn | 224
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(rC)
	dB = 5
D:
	rD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fe = dB + rD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = fe
	if cC == 0 {
		goto R
	}
	ff = base.I32_wrap_i64(U)
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ff + fe
	if ff == 0 {
		goto R
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aG)))
	base.MemoryCopy(m, fe+rE, cC, ff)
R:
	goto C
f9:
	rz = base.I32_wrap_i64(U)<<4 | bn
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(rz)
	dB = 1
	goto D
ga:
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(U)
	rA = bn | 192
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(rA)
	dB = 2
	goto D
gb:
	*(*uint8)(unsafe.Add(a, uint32(at)+2)) = uint8(U)
	u0 = int64(uint64(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(u0)
	rB = bn | 208
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(rB)
	dB = 3
	goto D
cu:
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+16)))
	fg = base.B2i32(ip&2 == 0)
	au = ip
	goto cv
cw:
	if fg != 0 {
		goto gc
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+18)))
	rS = base.B2i32(iq != 1)
	if iq == 1 {
		rT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		cE = rS
		av = au
		aH = rT
		goto j
	}
gc:
	if au&16 != 0 {
		goto gd
	}
	it = 0
	fh = au & 1
	if fh != 0 {
		cE = fh
		av = au
		aH = it
		goto j
	}
	fi = fh
	fj = it
	goto cx
gd:
	ir = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	rU = base.B2i32(au&1024 == 0)
	if au&1024 == 0 {
		cE = rU
		av = au
		aH = ir
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(Y)))
	cE = is
	av = au
	aH = ir + is
	goto j
cy:
	rW = m.G1
	if rW == 2 {
		goto ge
	}
	dC = Y
	dD = 1
gf:
	r3 = m.G1
	r4 = m.G1
	if r4 == 2 {
		goto gg
	}
	iv = 0
gh:
	if base.B2i32(r3 == 0)|base.B2i32(iv == 0) != 0 {
		goto gi
	}
	iw = dD
gj:
	sd = m.G1
	if sd == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	so = m.G1
	if so == 1 {
		j = bo
		k = bp
		l = bq
		n = Y
		o = fi
		p = au
		q = fj
		r = e
		s = d
		t = h
		u = br
		v = f
		w = g
		y = b5
		z = bI
		x = 22
		goto a
	}
	iy = fk
	goto cz
ge:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 8
	r0 = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(iu)))
	r2 = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	dC = r1
	dD = r2
	goto gf
gl:
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = 0
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 4
	sk = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = dC
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = dD
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 8
	fk = 0
	goto E
gg:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 4
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	iv = sa
	goto gh
gi:
	m.StepsLeft = b - 1
	sb = Fn1671(m, dC, dD)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		goto gl
	}
	iw = sb
	goto gj
gk:
	if iw != 0 {
		se = *(*int32)(unsafe.Add(a, uint32(dC)+12))
		fk = se
		goto E
	}
	fk = 0
	goto E
cA:
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+16)))
	iz = sq
	goto cB
cC:
	fl = cE
	goto cD
cE:
	if fl != 0 {
		goto gm
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+18)))
	st = base.B2i32(iB != 1)
	if iB == 1 {
		su = *(*int32)(unsafe.Add(a, uint32(Y)+8))
		iE = st
		bs = su
		goto cI
	}
gm:
	fm = av & 1
	if fm != 0 {
		aX = bo
		aY = bp
		aZ = bq
		a0 = Y
		a1 = fm
		a2 = av
		a3 = aH
		a4 = br
		a5 = b5
		a6 = bI
		goto e
	}
	fn = fm
	goto cF
cG:
	iC = 1
	m.StepsLeft = b - 1
	sw = Fn1671(m, Y, iC)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == iC {
		j = bo
		k = bp
		l = bq
		n = Y
		o = fn
		p = av
		q = aH
		r = e
		s = d
		t = h
		u = br
		v = f
		w = g
		y = b5
		z = bI
		x = 23
		goto a
	}
	iD = sw
	goto cH
cJ:
	iF = base.B2i32(bs == 0)
	if bs == 0 {
		aX = bo
		aY = bp
		aZ = bq
		a0 = bs
		a1 = iF
		a2 = av
		a3 = aH
		a4 = br
		a5 = b5
		a6 = bI
		goto e
	}
	fo = iF
	d7 = base.I64_extend_i32_s(aH)
	goto cK
cL:
	iG = 0
	sA = m.G1
	if sA == 2 {
		goto gn
	}
	aI = c
	bt = 3
	V = d7
	cG = bs
	fp = iG
gp:
	sJ = m.G1
	if sJ == 2 {
		goto gq
	}
	iH = iG
gr:
	sQ = m.G1
	sR = m.G1
	if sR != 0 {
		goto gs
	}
	u5 = int64(*(*uint32)(unsafe.Add(a, uint32(aI)+8)))
	iI = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fq = iI
	iJ = base.B2i32(uint64(base.I64_extend_i32_u(iI)+V+9) <= uint64(u5))
gt:
	if iJ != 0 {
		goto gu
	}
	iK = 1
gv:
	if iK != 0 {
		goto gw
	}
gx:
	sV = m.G1
	if sV == 0 {
		goto gy
	}
F:
	tc = m.G1
	if tc == 1 {
		j = bo
		k = bp
		l = bq
		n = bs
		o = fo
		p = av
		q = aH
		r = e
		s = d
		t = h
		u = br
		v = f
		w = g
		y = d7
		z = bI
		x = 24
		goto a
	}
	goto cM
gn:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 24
	sE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(cF)))
	sG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	u4 = *(*int64)(unsafe.Add(a, uint32(cF)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	aI = sF
	bt = sG
	V = u4
	cG = sH
	fp = sI
	goto gp
gz:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = 0
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aI
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bt
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = fq
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 24
	goto F
gq:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	iH = sP
	goto gr
gs:
	fq = fp
	iJ = fp
	goto gt
gu:
	iK = sQ
	goto gv
gw:
	sS = m.G1
	iL = 0
	if base.B2i32(sS == iL)|base.B2i32(iH == iL) != 0 {
		goto gA
	}
gB:
	sU = m.G1
	if sU == 0 {
		goto F
	}
	goto gx
gA:
	m.StepsLeft = b - 1
	Fn2201(m, aI, bt, V, cG)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		goto gz
	}
	goto gB
gy:
	sW = *(*int32)(unsafe.Add(a, uint32(aI)))
	aw = sW + fq
	if uint64(V) <= 11 {
		goto gC
	}
	if uint64(V) <= 255 {
		goto gD
	}
	if uint64(V) <= 65535 {
		goto gE
	}
	*(*uint8)(unsafe.Add(a, uint32(aw)+4)) = uint8(V)
	u7 = int64(uint64(V) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aw)+3)) = uint8(u7)
	u8 = int64(uint64(V) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(u8)
	u9 = int64(uint64(V) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(u9)
	s0 = bt | 224
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(s0)
	dE = 5
G:
	s1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fr = dE + s1
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fr
	if cG == 0 {
		goto S
	}
	fs = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fs + fr
	if fs == 0 {
		goto S
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	base.MemoryCopy(m, fr+s2, cG, fs)
S:
	goto F
gC:
	sX = base.I32_wrap_i64(V)<<4 | bt
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(sX)
	dE = 1
	goto G
gD:
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(V)
	sY = bt | 192
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(sY)
	dE = 2
	goto G
gE:
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(V)
	u6 = int64(uint64(V) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(u6)
	sZ = bt | 208
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(sZ)
	dE = 3
	goto G
cN:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	iN = base.B2i32(iM == 0)
	if iM == 0 {
		bu = aa
		bv = ac
		bw = ad
		jd = iN
		cK = ae
		bx = af
		by = ag
		cL = ah
		bG = aj
		bJ = ak
		goto cW
	}
	ft = iN
	goto cO
cP:
	iO = 0
	tf = m.G1
	if tf == 2 {
		goto gF
	}
	bQ = aa
	fu = iO
gG:
	tm = m.G1
	if tm == 2 {
		goto gH
	}
	fv = iO
gI:
	tt = m.G1
	tu = m.G1
	if tu != 0 {
		goto gJ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+17)))
	cI = iQ
	iR = base.B2i32(tv&144 == 0)
gK:
	if iR != 0 {
		goto gL
	}
	iS = 1
gM:
	if iS != 0 {
		goto gN
	}
gO:
	tA = m.G1
	if tA == 0 {
		goto gP
	}
gQ:
	fw = cI
gR:
	tC = m.G1
	if tC == 0 {
		goto gS
	}
	ay = bQ
	fx = fw
gT:
	tE = m.G1
	if tE == 0 {
		goto gU
	}
	fy = fx
gV:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(fv == 1) != 0 {
		goto gW
	}
gX:
	tL = m.G1
	if tL == 0 {
		goto gY
	}
d:
	tW = m.G1
	if tW == 1 {
		j = aa
		k = ac
		l = ad
		n = ft
		o = ae
		p = af
		q = ag
		r = e
		s = d
		t = h
		u = ah
		v = f
		w = g
		y = aj
		z = ak
		x = 25
		goto a
	}
	goto cQ
gF:
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti - 8
	tj = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(tj)))
	tk = *(*int32)(unsafe.Add(a, uint32(iP)))
	tl = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	bQ = tk
	fu = tl
	goto gG
T:
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = i3
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 4
	tS = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i1
	*(*int32)(unsafe.Add(a, uint32(i4)+4)) = i2
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 8
	goto d
gH:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 4
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	fv = ts
	goto gI
gJ:
	cI = fu
	iR = fu
	goto gK
gL:
	iS = tt
	goto gM
gN:
	tw = m.G1
	iT = 0
	if base.B2i32(tw == iT)|base.B2i32(fv == iT) != 0 {
		goto gZ
	}
g0:
	ty = m.G1
	if ty == 0 {
		goto g1
	}
	goto gO
gZ:
	m.StepsLeft = b - 1
	Fn1724(m, cI)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		i1 = bQ
		i2 = cI
		i3 = 0
		goto T
	}
	goto g0
g1:
	tz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fw = tz
	goto gR
gP:
	tB = 1
	*(*uint16)(unsafe.Add(a, uint32(cI)+16)) = uint16(tB)
	goto gQ
gS:
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 7
	iU = *(*int32)(unsafe.Add(a, uint32(fw)+20))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+83)))
	ay = iU
	fx = tD
	goto gT
gU:
	if fx != 0 {
		goto d
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+84)))
	if tF != 0 {
		goto d
	}
	tG = 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+83)) = uint8(tG)
	tH = *(*int32)(unsafe.Add(a, uint32(ay)+220))
	if 0 < tH {
		goto g2
	}
g3:
	iV = 0
	*(*uint16)(unsafe.Add(a, uint32(ay)+332)) = uint16(iV)
	tI = *(*int32)(unsafe.Add(a, uint32(ay)+328))
	*(*int32)(unsafe.Add(a, uint32(ay)+328)) = tI + 1
	iW = *(*int32)(unsafe.Add(a, uint32(ay)+288))
	if iW == iV {
		goto d
	}
	fy = iW
	goto gV
g2:
	*(*int32)(unsafe.Add(a, uint32(ay)+320)) = 1
	goto g3
gW:
	m.StepsLeft = b - 1
	Fn1719(m, fy, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	iX = 1
	tK = m.G1
	if tK == iX {
		i1 = ay
		i2 = fy
		i3 = iX
		goto T
	}
	goto gX
gY:
	iY = *(*int32)(unsafe.Add(a, uint32(ay)+288))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = 7
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+164))
	if iZ == 0 {
		goto d
	}
	cJ = iZ
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = 7
	tM = *(*int32)(unsafe.Add(a, uint32(cJ)+40))
	*(*int32)(unsafe.Add(a, uint32(cJ)+40)) = tM + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(cJ)+164))
	if i0 != 0 {
		cJ = i0
		goto g4
	}
	goto d
cR:
	m.StepsLeft = b - 1
	Fn2179(m, c)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		j = aX
		k = aY
		l = aZ
		n = a0
		o = a1
		p = a2
		q = a3
		r = e
		s = d
		t = h
		u = a4
		v = f
		w = g
		y = a5
		z = a6
		x = 26
		goto a
	}
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 18698616
	goto cV
cX:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	dF = t2
	goto cY
cZ:
	if dF != 0 {
		fB = dF
		fC = cK
		fD = cL
		goto c8
	}
	dG = -3
	goto c0
c1:
	switch g {
	case 0, 2:
	default:
		je = dG
		fz = cK
		fA = cL
		goto c6
	case 3:
		ai = dG
		bR = cK
		cO = e
		bz = cL
		goto k
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(c)))
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = t7
	cM = t6
	cN = t5
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn2192(m, d, 0, cN, cM, dH)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		j = bu
		k = bv
		l = bw
		n = dH
		o = cM
		p = bx
		q = by
		r = e
		s = d
		t = h
		u = cN
		v = f
		w = g
		y = bG
		z = bJ
		x = 27
		goto a
	}
	goto c4
c5:
	ai = e
	bR = cM
	cO = e
	bz = cN
	goto k
c7:
	ai = 0
	bR = fz
	cO = e
	bz = fA
	goto k
c9:
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(cZ)
	ud = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ue
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jf
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(jf)
	dI = h + 1
	goto da
db:
	jg = 0
	m.StepsLeft = b - 1
	ug = Fn2180(m, d, jg, dI, jg)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		j = bu
		k = bv
		l = bw
		n = fB
		o = fC
		p = bx
		q = by
		r = dI
		s = d
		t = h
		u = fD
		v = f
		w = g
		y = bG
		z = bJ
		x = 28
		goto a
	}
	jh = ug
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn2179(m, c)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		j = bu
		k = bv
		l = bw
		n = ai
		o = bR
		p = bx
		q = by
		r = cO
		s = d
		t = h
		u = bz
		v = f
		w = g
		y = bG
		z = bJ
		x = 29
		goto a
	}
	goto de
df:
	if ai == -2 {
		goto g5
	}
	ji = base.B2i32(4294967290 < uint32(ai))
	if 4294967290 < uint32(ai) {
		cP = bu
		dU = bv
		dV = bw
		cQ = ai
		dW = ji
		dX = bx
		dY = by
		dZ = ai
		cR = h
		d0 = bz
		d1 = f
		d2 = g
		d9 = bG
		ec = bJ
		goto O
	}
	jj = ji
	jk = ai
	goto dg
g5:
	dJ = bu
	dK = bv
	dL = bw
	fE = ai
	dM = bR
	dN = bx
	dO = by
	dP = ai
	dQ = h
	dR = bz
	d8 = bG
	eb = bJ
	goto N
dh:
	jl = dK + 8
	dS = dL + 2
	jm = base.B2i32(uint32(dS) < uint32(f))
	if uint32(dS) < uint32(f) {
		L = dJ
		C = jl
		D = dS
		f3 = jm
		f4 = dM
		a8 = dN
		X = dO
		e = dP
		f5 = dQ
		N = dR
		jq = d8
		A = eb
		goto ai
	}
	jn = jl
	jo = dS
	jp = jm
	goto di
dk:
	m.StepsLeft = b - 1
	Fn2724(m, dT, d)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		j = dT
		k = fF
		l = fG
		n = fH
		o = fI
		p = fJ
		q = fK
		r = fL
		s = d
		t = fM
		u = fN
		v = fO
		w = fP
		y = fS
		z = fT
		x = 30
		goto a
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn2216(m, d)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = bX
		q = bY
		r = bZ
		s = d
		t = b0
		u = b1
		v = b2
		w = b3
		y = b6
		z = b8
		x = 31
		goto a
	}
	goto dn
do:
	m.StepsLeft = b - 1
	Fn2216(m, d)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		j = cP
		k = dU
		l = dV
		n = cQ
		o = dW
		p = dX
		q = dY
		r = dZ
		s = d
		t = cR
		u = d0
		v = d1
		w = d2
		y = d9
		z = ec
		x = 32
		goto a
	}
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn2191(m, cP, cR, cQ)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		j = cP
		k = dU
		l = dV
		n = cQ
		o = dW
		p = dX
		q = dY
		r = dZ
		s = d
		t = cR
		u = d0
		v = d1
		w = d2
		y = d9
		z = ec
		x = 33
		goto a
	}
	goto l
dr:
	m.G0 = c - -64
	goto ds
}
func Fn4475(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, jP, jQ, jR, jS, jT, z, jU, jV, jW, jX, jY, jZ, d, eJ, aO int32
	var eK, cy, A, j0, j1, j2, j3, j4, j5, j6, e, j7, j8, cz, j9, ka int32
	var cA, c, kb, kc, eL, eM, eN, cB, kd, eO, cC, ke, kf, kg, kh, ki int32
	var cD, kj, kk, kl, aj, eP, eQ, km, kn, ko, kp, kq, kr, ks, eR, kt int32
	var eS, ku, aP, aQ, kv, eT, cE, kw, kx, B, ky, cF, eU, kz, eV, eW int32
	var kA, kB, kC, kD, kE, kF, cG, kG, kH, kI, eX, kJ, cH, kK, eY, eZ int32
	var kL, e0, e1, ak, aR, aS, kM, cI, cJ, kN, aT, cK, aU, kO, e2, al int32
	var kP, am, kQ, kR, kS, kT, kU, aV, kV, kW, kX, kY, aW, e3, e4, e5 int32
	var kZ, k0, k1, k2, k3, k4, k5, e6, k6, k7, cL, e7, e8, e9, fa, fb int32
	var k8, aX, k9, fc, aY, fd, aZ, la, fe, lb, ff, fg, fh, fi, fj, lc int32
	var cM, cN, ld, fk, le, lf, lg, lh, li, lj, lk, ll, a0, lm, ln, lo int32
	var fl, lp, lq, cO, fm, cP, a1, cQ, cR, cS, lr, an, ls, lt, lu, lv int32
	var lw, a2, lx, ly, lz, lA, a3, fn, fo, fp, lB, lC, lD, lE, lF, lG int32
	var lH, fq, lI, lJ, cT, fr, fs, ft, fu, fv, lK, a4, lL, fw, a5, fx int32
	var a6, lM, fy, lN, fz, fA, fB, fC, fD, lO, cU, cV, lP, fE, lQ, lR int32
	var lS, lT, lU, lV, lW, lX, a7, lY, lZ, l1, l2, l3, l4, fF, cW, ao int32
	var a8, ap, l5, l6, a9, l7, fG, fH, l8, l9, ma, fI, fJ, cX, mb, mc int32
	var ba, md, me, cY, mf, fK, mg, fL, fM, bb, mh, bc, mi, mj, cZ, mk int32
	var fN, ml, fO, C, c0, L, mm, mn, fP, mo, bd, be, mp, bf, mq, aq int32
	var mr, ms, mt, mu, mv, bg, mw, mx, my, mz, bh, fQ, fR, fS, mA, mB int32
	var mC, mD, mE, mF, mG, fT, mH, mI, c1, fU, fV, fW, fX, fY, mJ, bi int32
	var mK, fZ, bj, f0, bk, mL, f1, mM, f2, f3, f4, f5, f6, mN, c2, c3 int32
	var mO, f7, mP, mQ, mR, mS, mT, mU, mV, mW, bl, mX, mY, mZ, m0, m1 int32
	var m2, f8, c4, o, m3, m4, m5, m6, m7, m8, bm, m9, na, nb, nc, N int32
	var f9, ga, gb, nd, ne, nf, ng, nh, ni, nj, c5, nk, nl, gc, nm, gd int32
	var c6, O, bn, nn, ge, no, np, ar, as, nq, gf, nr, ns, bo, nt, nu int32
	var nv, gg, gh, c7, gi, nw, gj, gk, gl, nx, gm, ny, nz, gn, gp, gq int32
	var gr, nA, nB, nC, nD, nE, nF, bp, nG, nH, nI, gs, nJ, t, nK, bq int32
	var nL, c8, gt, nM, c9, br, P, Q, nN, gu, nO, bs, nP, nQ, nR, nS int32
	var nT, gv, nU, nV, bt, gw, nW, nX, nY, nZ, n0, n1, n2, gx, n3, n4 int32
	var gy, gz, n5, gA, gB, gC, n6, da, n7, db, n8, gD, gE, n9, oa, gF int32
	var ob, oc, od, oe, of, og, oh, gG, oi, oj, ok, gH, ol, gI, at, om int32
	var dc, on, oo, op, oq, or, bu, os, ot, ou, ov, bv, R, dd, gJ, ow int32
	var ox, oy, oz, oA, oB, oC, bw, oD, oE, gK, S, oF, gL, oG, oH, au int32
	var oI, de, oJ, gM, oK, gN, av, bx, df, oL, oM, gO, oN, by, oO, dg int32
	var oP, oQ, oR, gP, oS, oT, gQ, dh, oU, oV, oW, oX, gR, gS, oY, di int32
	var dj, dk, dl, oZ, o0, o1, o2, o3, o4, bz, o5, o6, o7, gT, o8, dm int32
	var o9, r, dn, do, dp, pa, T, pb, pc, pd, pe, pf, aw, pg, ph, pi int32
	var pj, pk, U, gU, gV, gW, gX, pl, pm, pn, po, pp, pq, pr, gY, ps int32
	var pt, gZ, g0, g1, pu, g2, pv, g3, dq, ax, bA, pw, px, dr, ds, py int32
	var g4, g5, pz, pA, bB, pB, g6, g7, pC, g8, pD, pE, pF, g9, ha, pG int32
	var pH, pI, pJ, pK, pL, pM, ay, pN, pO, pP, hb, pQ, D, pR, hc, pS int32
	var dt, bC, pT, bD, pU, az, pV, pW, pX, pY, pZ, bE, p0, p1, p2, p3 int32
	var bF, hd, he, hf, p4, p5, p6, p7, p8, p9, qa, hg, qb, qc, du, hh int32
	var hi, hj, hk, hl, qd, bG, qe, hm, bH, hn, bI, qf, ho, qg, hp, hq int32
	var hr, hs, ht, qh, dv, dw, qi, hu, qj, qk, ql, qm, qn, qo, qp, qq int32
	var bJ, qr, qs, qt, qu, qv, qw, hv, bK, qx, qy, bL, hw, qz, qA, qB int32
	var qC, hx, v, qD, qE, bM, qF, qG, dx, qH, hy, qI, qJ, bN, qK, bO int32
	var qL, qM, qN, qO, qP, V, qQ, qR, qS, qT, qU, qV, dy, bP, dz, hz int32
	var hA, hB, qW, qX, qY, qZ, q0, q1, q2, hC, q3, q4, dA, q5, q6, hD int32
	var hE, bQ, dB, dC, dD, dE, q7, hF, hG, q8, q9, hH, ra, rb, rc, rd int32
	var re, rf, rg, W, rh, ri, rj, hI, rk, E, rl, rm, rn, aA, ro, rp int32
	var rq, rr, hJ, rs, rt, ru, rv, rw, dF, rx, ry, rz, X, Y, dG, rA int32
	var rB, rC, rD, rE, rF, rG, dH, rH, hK, rI, rJ, rK, dI, rL, rM, hL int32
	var rN, hM, hN, rO, rP, rQ, rR, rS, rT, dJ, rU, rV, rW, rX, hO, hP int32
	var bR, hQ, rY, rZ, bS, r0, r1, dK, r2, hR, r3, w, bT, F, x, G int32
	var r4, r5, hS, bU, r6, dL, r7, r8, r9, sa, sb, dM, sc, sd, se, hT int32
	var dN, hU, sf, sg, sh, si, sj, sk, sl, dO, sm, hV, hW, bV, Z, dP int32
	var sn, so, dQ, hX, sp, bW, dR, dS, hY, hZ, dT, sq, h0, bX, sr, ss int32
	var st, su, sv, h1, sw, sx, bY, h2, sy, sz, sA, sB, sC, sD, sE, h3 int32
	var sF, sG, h4, h5, sH, h6, h7, h8, sI, dU, sJ, dV, sK, h9, ia, sL int32
	var sM, ib, sN, sO, sP, sQ, sR, sS, sT, ic, sU, sV, sW, id, sX, bZ int32
	var sY, sZ, s0, s1, s2, s3, b0, s4, s5, s6, s7, aB, aC, ie, ig, s8 int32
	var s9, ta, tb, tc, td, te, dW, tf, tg, ih, dX, aa, th, ii, ij, ti int32
	var b1, b2, dY, tj, ik, dZ, tk, tl, tm, tn, to, d0, tp, tq, tr, s int32
	var il, im, ts, tt, tu, tv, tw, tx, ty, in, tz, tA, io, d1, ab, tB int32
	var tC, d2, tD, d3, ip, tE, tF, d4, iq, ir, tG, tH, d5, is, tI, tJ int32
	var it, b3, iu, d6, tK, iv, tL, tM, d7, tN, aD, tO, iw, d8, tP, tQ int32
	var tR, tS, tT, tU, tV, d9, tW, tX, tY, ix, tZ, b4, t0, ea, t1, t2 int32
	var iy, t3, iz, t4, t5, eb, iA, t6, t7, t8, t9, iB, iC, ua, iD, iE int32
	var iF, ub, uc, ud, ue, uf, ug, b5, uh, ui, uj, iG, iH, uk, iI, ec int32
	var ul, iJ, iK, um, un, uo, up, uq, ur, ed, us, ut, uu, iL, uv, b6 int32
	var uw, ux, b7, ee, aE, b8, b9, uy, ef, iM, p, eg, H, eh, ac, uz int32
	var ei, iN, uA, iO, ca, ad, uB, iP, ej, uC, iQ, uD, uE, uF, uG, uH int32
	var ek, uI, uJ, uK, cb, iR, cc, uL, uM, uN, uO, uP, uQ, uR, el, uS int32
	var uT, em, iS, iT, en, uU, iU, cd, uV, uW, uX, uY, uZ, iV, u0, u1 int32
	var ce, iW, u2, u3, u4, u5, u6, u7, u8, iX, u9, va, iY, iZ, vb, i0 int32
	var i1, i2, vc, eo, vd, ep, ve, i3, i4, vf, vg, i5, vh, vi, vj, vk int32
	var vl, vm, vn, i6, vo, vp, vq, i7, vr, eq, vs, er, vt, vu, vv, vw int32
	var vx, cf, vy, vz, vA, vB, cg, ae, es, i8, vC, vD, vE, vF, vG, vH int32
	var vI, ch, vJ, vK, i9, af, vL, ja, vM, vN, aF, vO, et, vP, jb, vQ int32
	var jc, aG, ci, eu, vR, vS, jd, vT, cj, vU, ev, vV, vW, vX, je, vY int32
	var vZ, jf, ew, v0, v1, v2, v3, jg, jh, v4, ex, ey, ez, eA, v5, v6 int32
	var v7, v8, v9, wa, ck, wb, wc, wd, ji, jj, we, jk, wf, jl, jm, wg int32
	var wh, wi, wj, wk, wl, eB, wm, wn, wo, jn, wp, eC, wq, eD, aH, wr int32
	var jo, ws, cl, cm, wt, cn, wu, aI, wv, ww, wx, wy, wz, co, wA, wB int32
	var wC, wD, cp, jp, jq, jr, wE, wF, wG, wH, wI, wJ, wK, js, wL, wM int32
	var eE, jt, ju, jv, jw, jx, wN, cq, wO, jy, cr, jz, cs, wP, jA, wQ int32
	var jB, jC, jD, jE, jF, wR, eF, eG, wS, jG, wT, wU, wV, wW, wX, wY int32
	var wZ, w0, ct, w1, w2, w3, w4, w5, w6, jH, eH, cu, w7, w8, w9, cv int32
	var xa, xb, cw, xc, xd, eI, xe, jI, xf, ag, aJ, ah, aK, aL, xg, xh int32
	var xi, jJ, q, xj, f, g, h, i, j, k, xk, xl, xm, xn, xo, xp int32
	var I, xq, xr, xs int32
	var xt, J, xu, jK, jL, aM, u, xv, jM, jN, y, jO, K, cx, ai, aN int64
	var l int64
	_, _ = l6, qy
	n = 0
	jP = m.G1
	if jP == 2 {
		goto ad
	}
	d = l0
	eJ = n
	aO = n
	eK = n
	cy = n
	A = n
	J = 0
ae:
	j0 = m.G1
	if j0 == 2 {
		goto af
	}
	e = n
ag:
	j7 = m.G1
	if j7 == 0 {
		goto ah
	}
	cA = eJ
	c = eK
ai:
	kb = m.G1
	if kb == 0 {
		goto aj
	}
	cB = cA
ak:
	kd = m.G1
	eO = 0
	if base.B2i32(kd == eO)|base.B2i32(e == eO) != 0 {
		goto al
	}
	cH = aO
am:
	kK = m.G1
	if kK == 0 {
		q = cH
		goto b
	}
	eY = cB
	eZ = cH
an:
	kL = m.G1
	if kL == 0 {
		goto ao
	}
	ak = eY
	aR = eZ
	aS = cy
ap:
	kM = m.G1
	if kM == 0 {
		goto aq
	}
	aT = ak
	cK = aR
	aU = aS
ar:
	kO = m.G1
	if kO == 0 {
		goto as
	}
	al = aT
at:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(e == 1) != 0 {
		goto au
	}
av:
	lq = m.G1
	if lq == 0 {
		goto aw
	}
	a1 = al
	cQ = cK
	cR = aU
	cS = A
ax:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(e == 2) != 0 {
		goto ay
	}
az:
	l3 = m.G1
	if l3 != 0 {
		goto aA
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = l4
aB:
	cW = a1
	ao = cR
	a8 = cS
	ap = fF
l:
	l5 = m.G1
	if l5 == 0 {
		goto aC
	}
	a9 = cW
	aM = J
aD:
	l7 = m.G1
	if l7|a9 == 0 {
		goto aE
	}
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(e == 3) != 0 {
		goto aF
	}
	fI = a8
aG:
	fJ = a9
	cX = fI
aH:
	mb = m.G1
	if mb == 0 {
		goto aI
	}
	fO = fJ
	C = ap
	c0 = ao
	L = cX
	u = aM
aJ:
	mm = m.G1
	if mm == 0 {
		goto aK
	}
	bd = fO
	be = c0
aL:
	mp = m.G1
	if mp == 0 {
		goto aM
	}
	bf = bd
aN:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(e == 4) != 0 {
		goto aO
	}
aP:
	m1 = m.G1
	if m1 == 0 {
		goto aQ
	}
	f8 = be
aR:
	c4 = bf
	o = f8
aS:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(e == 5) != 0 {
		goto aT
	}
	t = C
aU:
	nK = m.G1
	if nK != 0 {
		goto aV
	}
	bq = base.B2i32(t == 0)
aW:
	nL = m.G1
	if nL == 0 {
		goto aX
	}
	br = d
	P = bq
	Q = L
aY:
	nN = m.G1
	if P != 0 {
		goto aZ
	}
	gu = 1
a0:
	if gu != 0 {
		goto a1
	}
	at = br
a2:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(e == 7) != 0 {
		goto a3
	}
	dm = t
a4:
	o9 = m.G1
	if o9 == 0 {
		hO = at
		hP = P
		bR = dm
		hQ = Q
		jO = u
		goto a5
	}
	r = at
	dn = P
	do = dm
	dp = Q
a6:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(e == 8) != 0 {
		goto a7
	}
	D = dp
a8:
	pR = m.G1
	if pR == 0 {
		goto a9
	}
	dt = dn
	bC = do
ba:
	pT = m.G1
	if pT == 0 {
		goto bb
	}
	bD = dt
bc:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(e == 9) != 0 {
		goto bd
	}
be:
	qv = m.G1
	if qv == 0 {
		goto bf
	}
	hv = bD
bg:
	bK = hv
bh:
	qx = m.G1
	if qx == 0 {
		goto bi
	}
	bL = bC
	y = u
bj:
	hw = 1
	qz = m.G1
	if qz|bL == 0 {
		v = base.I32_wrap_i64(y)<<(uint(hw)%32) | hw
		goto bk
	}
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(e == 10) != 0 {
		goto bl
	}
	hx = bL
bm:
	v = hx
bk:
	qD = m.G1
	if qD == 0 {
		goto bn
	}
	bN = bK
bo:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(e == 11) != 0 {
		goto bp
	}
	E = bN
bq:
	rl = m.G1
	if rl == 0 {
		goto br
	}
	aA = D
bs:
	ro = m.G1
	if ro == 0 {
		goto bt
	}
bu:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(e == 12) != 0 {
		goto bv
	}
f:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(e == 13) != 0 {
		goto bw
	}
bx:
	hO = r
	hP = E
	bR = v
	hQ = aA
	jO = y
a5:
	rY = m.G1
	if rY == 0 {
		goto by
	}
	w = hO
	bT = hP
	F = bR
	x = o
	G = hQ
	K = jO
bz:
	r4 = m.G1
	if r4 == 0 {
		goto bA
	}
	bU = bT
bB:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(e == 14) != 0 {
		goto bC
	}
	b6 = F
bD:
	uw = m.G1
	if uw == 0 {
		goto bE
	}
	b7 = w
	ee = bU
	aE = b6
	b8 = x
	b9 = G
	cx = K
bF:
	uy = m.G1
	if uy == 0 {
		goto bG
	}
	iM = ee
bH:
	p = b7
	eg = iM
	H = aE
	eh = b8
	ac = b9
	ai = cx
m:
	uz = m.G1
	if uz == 0 {
		goto bI
	}
	ca = eg
	ad = eh
bJ:
	uB = m.G1
	if uB == 0 {
		goto bK
	}
	ej = ca
bL:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(e == 15) != 0 {
		goto bM
	}
	eC = H
bN:
	wq = m.G1
	if wq == 0 {
		q = eC
		goto b
	}
	eD = ej
	aH = eC
n:
	wr = m.G1
	if wr == 0 {
		goto bO
	}
	cl = eD
	cm = ad
bP:
	wt = m.G1
	if wt == 0 {
		goto bQ
	}
	cn = cl
bR:
	wu = m.G1
	if base.B2i32(wu == 0)|base.B2i32(e == 16) != 0 {
		goto bS
	}
bT:
	w5 = m.G1
	if w5 == 0 {
		goto bU
	}
	jH = cm
bV:
	eH = cn
	cu = jH
bW:
	w7 = m.G1
	if base.B2i32(w7 == 0)|base.B2i32(e == 17) != 0 {
		goto bX
	}
	cv = aH
bY:
	xa = m.G1
	if xa == 0 {
		goto bZ
	}
	ag = p
	aJ = eH
	ah = cv
	aK = cu
	aL = ac
	aN = ai
c:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(e == 18) != 0 {
		goto b0
	}
	jJ = ah
b1:
	q = jJ
b:
	xj = m.G1
	if xj == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 32
	jT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(z)))
	jV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	xt = *(*int64)(unsafe.Add(a, uint32(z)+24))
	jZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d = jU
	eJ = jV
	aO = jZ
	eK = jW
	cy = jX
	A = jY
	J = xt
	goto ae
a:
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = k
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo + 4
	xp = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = l
	xq = m.G2
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs + 32
	m.StepsLeft = b
	return 0
af:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	e = j6
	goto ag
ah:
	j8 = m.G0
	cz = j8 - 16
	m.G0 = cz
	j9 = *(*int32)(unsafe.Add(a, _consts[18]))
	if j9 == 0 {
		goto b3
	}
b4:
	cA = base.B2i32(d == 0)
	c = cz
	goto ai
b3:
	ka = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ka
	goto b4
aj:
	if cA == 0 {
		goto b5
	}
b6:
	eL = 0
	eM = base.B2i32(d+1073741824 < eL)
	if eM == eL {
		goto b7
	}
	cB = eM
	goto ak
b5:
	kc = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		eY = kc
		eZ = aO
		goto an
	}
	goto b6
b7:
	eN = 1
	q = d<<(uint(eN)%32) | eN
	goto b
al:
	cC = 0
	ke = m.G1
	if ke == 2 {
		goto b8
	}
	aj = d
	eP = cC
	eQ = cC
b9:
	km = m.G1
	if km == 2 {
		goto ca
	}
	eR = cC
cb:
	kt = m.G1
	if kt == 0 {
		goto cc
	}
	aP = eP
	aQ = eQ
cd:
	kv = m.G1
	eT = 0
	if base.B2i32(kv == eT)|base.B2i32(eR == eT) != 0 {
		goto ce
	}
	B = aP
cf:
	ky = m.G1
	if ky == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kJ = m.G1
	if kJ == 1 {
		f = d
		g = cB
		h = aO
		i = cy
		j = A
		l = J
		k = 0
		goto a
	}
	cH = eX
	goto am
b8:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(cD)))
	kk = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	aj = kj
	eP = kk
	eQ = kl
	goto b9
ch:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aj
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = aQ
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 12
	eX = 0
	goto o
ca:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	eR = ks
	goto cb
cc:
	eS = aj >> 31
	ku = *(*int32)(unsafe.Add(a, _consts[20]))
	aP = ku
	aQ = eS ^ aj - eS
	goto cd
ce:
	cE = 1
	m.StepsLeft = b - 1
	kw = Fn3246(m, aP, cE, cE)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == cE {
		goto ch
	}
	B = kw
	goto cf
cg:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if cF&16384 != 0 {
		goto ci
	}
	kz = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = aQ
	eV = cF
	eW = 1
cj:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = eW
	if aj < 0 {
		goto ck
	}
cl:
	eX = B
	goto o
ci:
	eU = cF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = eU
	eV = eU
	eW = aQ
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(B))) = eV & -8193
	goto cl
ao:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	e1 = e0 & 31
	ak = e1 - 2
	aR = e0
	aS = e1
	goto ap
aq:
	switch ak {
	case 0, 1:
	default:
		w = d
		bT = ak
		F = aR
		x = aS
		G = A
		K = J
		goto bz
	case 24:
		fO = ak
		C = aR
		c0 = aS
		L = A
		u = J
		goto aJ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cI != 0 {
		q = cI
		goto b
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJ
	kN = *(*int32)(unsafe.Add(a, _consts[18]))
	aT = base.B2i32(kN == cJ)
	cK = cI
	aU = cJ
	goto ar
as:
	e2 = 0
	if aT == e2 {
		cW = aT
		ao = aU
		a8 = A
		ap = e2
		goto l
	}
	al = c + 12
	goto at
au:
	am = 0
	kQ = m.G1
	if kQ == 2 {
		goto cm
	}
	aW = al
	e3 = am
	e4 = am
	e5 = am
cn:
	kZ = m.G1
	if kZ == 2 {
		goto co
	}
	e6 = am
cp:
	k6 = m.G1
	if k6 == 0 {
		goto cq
	}
	fc = am
	aY = e3
	fd = e4
	aZ = e5
cr:
	la = m.G1
	if la == 0 {
		goto cs
	}
	cN = fd
ct:
	ld = m.G1
	fk = 0
	if base.B2i32(ld == fk)|base.B2i32(e6 == fk) != 0 {
		goto cu
	}
p:
	lf = m.G1
	if lf == 0 {
		goto cv
	}
q:
	fl = 1
	lp = m.G1
	if lp == fl {
		f = d
		g = al
		h = cK
		i = aU
		j = A
		l = J
		k = fl
		goto a
	}
	goto av
cm:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 16
	kU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(aV)))
	kW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = kV
	e3 = kY
	e4 = kW
	e5 = kX
	goto cn
cw:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aY
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 16
	goto q
co:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	e6 = k5
	goto cp
cq:
	k7 = m.G0
	cL = k7 - 16
	m.G0 = cL
	e7 = *(*int32)(unsafe.Add(a, _consts[21]))
	e8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if e8 != 0 {
		aX = e8
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = e9
	fa = 0
	fb = *(*int32)(unsafe.Add(a, uint32(e9+28)))
	if fb == fa {
		aX = fa
		goto r
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(fb+12)))
	aX = k8
r:
	k9 = *(*int32)(unsafe.Add(a, uint32(e7+44)))
	fc = base.B2i32(aX != k9)
	aY = cL
	fd = aX
	aZ = e7
	goto cr
cs:
	if fc == 0 {
		goto cx
	}
	fg = *(*int32)(unsafe.Add(a, _consts[18]))
	if fg != 0 {
		cM = fg
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = fh
	fi = 0
	fj = *(*int32)(unsafe.Add(a, uint32(fh+28)))
	if fj == fi {
		cM = fi
		goto s
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fj+12)))
	cM = lc
s:
	cN = cM
	goto ct
cx:
	fe = aZ + 48
	lb = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = lb + 1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	goto p
cu:
	m.StepsLeft = b - 1
	Fn9080(m, cN, aZ, aW)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		goto cw
	}
	goto p
cv:
	m.G0 = aY + 16
	goto q
aw:
	cO = *(*int32)(unsafe.Add(a, _consts[18]))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	if cO != 0 {
		cW = al
		ao = fm
		a8 = cO
		ap = cP
		goto l
	}
	a1 = c + 12
	cQ = cP
	cR = fm
	cS = cO
	goto ax
ay:
	an = 0
	ls = m.G1
	if ls == 2 {
		goto cy
	}
	a3 = a1
	fn = an
	fo = an
	fp = an
cz:
	lB = m.G1
	if lB == 2 {
		goto cA
	}
	fq = an
cB:
	lI = m.G1
	if lI == 0 {
		goto cC
	}
	fw = an
	a5 = fn
	fx = fo
	a6 = fp
cD:
	lM = m.G1
	if lM == 0 {
		goto cE
	}
	cV = fx
cF:
	lP = m.G1
	fE = 0
	if base.B2i32(lP == fE)|base.B2i32(fq == fE) != 0 {
		goto cG
	}
t:
	lR = m.G1
	if lR == 0 {
		goto cH
	}
u:
	l2 = m.G1
	if l2 == 1 {
		f = d
		g = a1
		h = cQ
		i = cR
		j = cS
		l = J
		k = 2
		goto a
	}
	goto az
cy:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 16
	lw = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(a2)))
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = lx
	fn = lA
	fo = ly
	fp = lz
	goto cz
cI:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = 0
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a5
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 + 16
	goto u
cA:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	fq = lH
	goto cB
cC:
	lJ = m.G0
	cT = lJ - 16
	m.G0 = cT
	fr = *(*int32)(unsafe.Add(a, _consts[21]))
	fs = *(*int32)(unsafe.Add(a, _consts[18]))
	if fs != 0 {
		a4 = fs
		goto v
	}
	ft = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = ft
	fu = 0
	fv = *(*int32)(unsafe.Add(a, uint32(ft+28)))
	if fv == fu {
		a4 = fu
		goto v
	}
	lK = *(*int32)(unsafe.Add(a, uint32(fv+12)))
	a4 = lK
v:
	lL = *(*int32)(unsafe.Add(a, uint32(fr+44)))
	fw = base.B2i32(a4 != lL)
	a5 = cT
	fx = a4
	a6 = fr
	goto cD
cE:
	if fw == 0 {
		goto cJ
	}
	fA = *(*int32)(unsafe.Add(a, _consts[18]))
	if fA != 0 {
		cU = fA
		goto w
	}
	fB = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = fB
	fC = 0
	fD = *(*int32)(unsafe.Add(a, uint32(fB+28)))
	if fD == fC {
		cU = fC
		goto w
	}
	lO = *(*int32)(unsafe.Add(a, uint32(fD+12)))
	cU = lO
w:
	cV = cU
	goto cF
cJ:
	fy = a6 + 48
	lN = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = lN + 1
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	*(*int32)(unsafe.Add(a, uint32(a3))) = fz
	goto t
cG:
	m.StepsLeft = b - 1
	Fn9080(m, cV, a6, a3)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		goto cI
	}
	goto t
cH:
	m.G0 = a5 + 16
	goto u
aA:
	fF = cQ
	goto aB
aC:
	l6 = 18690064
	xu = *(*int64)(unsafe.Add(a, _consts[22]))
	jK = xu + 1
	*(*int64)(unsafe.Add(a, _consts[22])) = jK
	jL = jK << 2
	a9 = base.B2i32(1073741823 < uint64(jL))
	aM = jL
	goto aD
aE:
	fG = 1
	fH = base.I32_wrap_i64(aM) << (uint(fG) % 32)
	fJ = fH
	cX = fH | fG
	goto aH
aF:
	m.StepsLeft = b - 1
	l9 = Fn3282(m, aM)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		f = d
		g = a9
		h = ap
		i = ao
		j = a8
		l = aM
		k = 3
		goto a
	}
	fI = l9
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	mc = *(*int32)(unsafe.Add(a, _consts[18]))
	if mc == 0 {
		goto cK
	}
cL:
	fL = d + 12
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM != 0 {
		goto cM
	}
	bb = cX
cN:
	*(*int32)(unsafe.Add(a, uint32(fL))) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	mh = *(*int32)(unsafe.Add(a, _consts[18]))
	if mh != 0 {
		q = bb
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, _consts[21]))
	mi = *(*int32)(unsafe.Add(a, uint32(bc+184)))
	mj = *(*int32)(unsafe.Add(a, uint32(bc+44)))
	if mi == mj {
	}
	cZ = bc + 48
	mk = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fN = mk - 1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fN
	*(*int32)(unsafe.Add(a, uint32(c+12))) = fN
	ml = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ml == 0 {
		goto cO
	}
cP:
	q = bb
	goto b
cK:
	ba = *(*int32)(unsafe.Add(a, _consts[21]))
	md = *(*int32)(unsafe.Add(a, uint32(ba+184)))
	me = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	if md == me {
	}
	cY = ba + 48
	mf = *(*int32)(unsafe.Add(a, uint32(cY)))
	fK = mf - 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = fK
	*(*int32)(unsafe.Add(a, uint32(c+12))) = fK
	mg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if mg == 0 {
		goto cQ
	}
cR:
	goto cL
cQ:
	*(*int32)(unsafe.Add(a, uint32(ba+44))) = 0
	goto cR
cM:
	bb = fM
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(bc+44))) = 0
	goto cP
aK:
	mn = base.B2i32(C&127007 != 53274)
	if C&127007 != 53274 {
		b7 = d
		ee = mn
		aE = C
		b8 = c0
		b9 = L
		cx = u
		goto bF
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fP
	mo = *(*int32)(unsafe.Add(a, _consts[18]))
	bd = mo
	be = fP
	goto aL
aM:
	if bd != 0 {
		c4 = bd
		o = be
		goto aS
	}
	bf = c + 12
	goto aN
aO:
	aq = 0
	mr = m.G1
	if mr == 2 {
		goto cS
	}
	bh = bf
	fQ = aq
	fR = aq
	fS = aq
cT:
	mA = m.G1
	if mA == 2 {
		goto cU
	}
	fT = aq
cV:
	mH = m.G1
	if mH == 0 {
		goto cW
	}
	fZ = aq
	bj = fQ
	f0 = fR
	bk = fS
cX:
	mL = m.G1
	if mL == 0 {
		goto cY
	}
	c3 = f0
cZ:
	mO = m.G1
	f7 = 0
	if base.B2i32(mO == f7)|base.B2i32(fT == f7) != 0 {
		goto c0
	}
x:
	mQ = m.G1
	if mQ == 0 {
		goto c1
	}
y:
	m0 = m.G1
	if m0 == 1 {
		f = d
		g = bf
		h = C
		i = be
		j = L
		l = u
		k = 4
		goto a
	}
	goto aP
cS:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 16
	mv = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(bg)))
	mx = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	my = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = mw
	fQ = mz
	fR = mx
	fS = my
	goto cT
c2:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = 0
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bh
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bj
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 16
	goto y
cU:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	fT = mG
	goto cV
cW:
	mI = m.G0
	c1 = mI - 16
	m.G0 = c1
	fU = *(*int32)(unsafe.Add(a, _consts[21]))
	fV = *(*int32)(unsafe.Add(a, _consts[18]))
	if fV != 0 {
		bi = fV
		goto z
	}
	fW = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = fW
	fX = 0
	fY = *(*int32)(unsafe.Add(a, uint32(fW+28)))
	if fY == fX {
		bi = fX
		goto z
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(fY+12)))
	bi = mJ
z:
	mK = *(*int32)(unsafe.Add(a, uint32(fU+44)))
	fZ = base.B2i32(bi != mK)
	bj = c1
	f0 = bi
	bk = fU
	goto cX
cY:
	if fZ == 0 {
		goto c3
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if f3 != 0 {
		c2 = f3
		goto A
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = f4
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(f4+28)))
	if f6 == f5 {
		c2 = f5
		goto A
	}
	mN = *(*int32)(unsafe.Add(a, uint32(f6+12)))
	c2 = mN
A:
	c3 = c2
	goto cZ
c3:
	f1 = bk + 48
	mM = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = mM + 1
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	*(*int32)(unsafe.Add(a, uint32(bh))) = f2
	goto x
c0:
	m.StepsLeft = b - 1
	Fn9080(m, c3, bk, bh)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto c2
	}
	goto x
c1:
	m.G0 = bj + 16
	goto y
aQ:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f8 = m2
	goto aR
aT:
	m4 = m.G1
	if m4 == 2 {
		goto c4
	}
	N = d
	f9 = n
	ga = n
	gb = n
c5:
	nd = m.G1
	if nd == 2 {
		goto c6
	}
	c5 = n
c7:
	nk = m.G1
	if nk == 0 {
		goto c8
	}
	c6 = f9
	O = ga
	bn = gb
c9:
	nn = m.G1
	if nn == 0 {
		goto da
	}
	ar = c6
	as = bn
db:
	nq = m.G1
	gf = 0
	if base.B2i32(nq == gf)|base.B2i32(c5 == gf) != 0 {
		goto dc
	}
	bo = N
dd:
	nt = m.G1
	if nt == 0 {
		goto de
	}
	gg = ar
df:
	gh = bo
	c7 = gg
	gi = as
dg:
	nw = m.G1
	if nw == 0 {
		goto dh
	}
	gj = gh
	gk = c7
	gl = gi
di:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(c5 == 1) != 0 {
		goto dj
	}
dk:
	nz = m.G1
	if nz == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nJ = m.G1
	if nJ == 1 {
		f = d
		g = c4
		h = C
		i = o
		j = L
		l = u
		k = 5
		goto a
	}
	t = gs
	goto aU
c4:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 16
	m8 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	na = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	nb = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	N = m9
	f9 = nc
	ga = nb
	gb = na
	goto c5
C:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = gr
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = gn
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = gq
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 16
	gs = 0
	goto B
c6:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	c5 = nj
	goto c7
c8:
	nl = m.G0
	gc = nl - 16
	m.G0 = gc
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	gd = 0
	c6 = gd
	O = gc
	bn = base.B2i32(nm&2 == gd)
	goto c9
da:
	if bn != 0 {
		gh = N
		c7 = c6
		gi = bn
		goto dg
	}
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ge
	no = *(*int32)(unsafe.Add(a, _consts[18]))
	if no != ge {
	}
	np = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = np
	as = O + 12
	goto db
dc:
	m.StepsLeft = b - 1
	nr = Fn7458(m, ar, N, as)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		gn = N
		gp = ar
		gq = as
		gr = 0
		goto C
	}
	bo = nr
	goto dd
de:
	nu = *(*int32)(unsafe.Add(a, _consts[18]))
	if nu != 0 {
	}
	if bo == 0 {
		gj = bo
		gk = ar
		gl = as
		goto di
	}
	nv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gg = nv
	goto df
dh:
	m.G0 = O + 16
	gs = c7
	goto B
dj:
	m.StepsLeft = b - 1
	Fn4007(m, 16850507, 0)
	a = m.M
	b = m.StepsLeft
	gm = 1
	ny = m.G1
	if ny == gm {
		gn = gj
		gp = gk
		gq = gl
		gr = gm
		goto C
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bq = c4
	goto aW
aX:
	if bq != 0 {
		r = d
		dn = bq
		do = t
		dp = L
		goto a6
	}
	if t&3 != 0 {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if c8&31 != 26 {
		goto g
	}
	if c8&127002 == 53274 {
		goto g
	}
	if c8&131072 != 0 {
		goto dm
	}
	gt = 1610612736
dn:
	c9 = gt
do:
	br = 335544321
	P = c9 & 67108864
	Q = c9
	goto aY
g:
	nM = *(*int32)(unsafe.Add(a, uint32(t+8)))
	c9 = nM
	goto do
dm:
	gt = 1879048193
	goto dn
aZ:
	gu = nN
	goto a0
a1:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 6) != 0 {
		goto dp
	}
	gI = br
dq:
	at = gI
	goto a2
dp:
	bs = 0
	nP = m.G1
	if nP == 2 {
		goto dr
	}
	bt = Q
	gw = bs
ds:
	nW = m.G1
	if nW == 2 {
		goto dt
	}
	gx = bs
du:
	n3 = m.G1
	if n3 == 0 {
		goto dv
	}
	gy = bs
	gz = bs
dw:
	n5 = m.G1
	if n5 == 0 {
		goto dx
	}
	db = gw
dy:
	n8 = m.G1
	gD = 0
	if base.B2i32(n8 == gD)|base.B2i32(gx == gD) != 0 {
		goto dz
	}
dA:
	oa = m.G1
	if oa == 0 {
		goto dB
	}
	gF = db
dC:
	ob = m.G1
	if ob == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ol = m.G1
	if ol == 1 {
		f = br
		g = P
		h = t
		i = o
		j = Q
		l = u
		k = 6
		goto a
	}
	gI = gH
	goto dq
dr:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 8
	nT = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(gv)))
	nV = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	bt = nU
	gw = nV
	goto ds
dE:
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = gE
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 4
	oh = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bt
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = db
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 8
	gH = 0
	goto D
dt:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	gx = n2
	goto du
dv:
	n4 = *(*int32)(unsafe.Add(a, _consts[24]))
	gy = bt
	gz = n4
	goto dw
dx:
	gA = gy
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = gA & 524287
	gC = gz + gB*20
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(gC+18))))
	if n6 == 2 {
		gF = gB
		goto dC
	}
	da = *(*int32)(unsafe.Add(a, uint32(gC+12)))
	n7 = base.B2i32(da != 524287)
	if da != 524287 {
		gA = da
		goto dF
	}
	db = n7
	goto dy
dz:
	gE = 0
	m.StepsLeft = b - 1
	Fn4007(m, 16884825, gE)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		goto dE
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	gH = gF | bt&1878523904 | 268435456
	goto D
a3:
	dc = 0
	on = m.G1
	if on == 2 {
		goto dG
	}
	bv = t
	R = at
	dd = dc
	gJ = dc
dH:
	ow = m.G1
	if ow == 2 {
		goto dI
	}
	bw = dc
dJ:
	oD = m.G1
	if oD == 0 {
		goto dK
	}
	S = gJ
dL:
	oF = m.G1
	gL = 0
	if base.B2i32(oF == gL)|base.B2i32(bw == gL) != 0 {
		goto dM
	}
	au = bv
dN:
	oI = m.G1
	if oI != 0 {
		goto dO
	}
	de = base.B2i32(R&67108864 == 0)
dP:
	oJ = m.G1
	if oJ == 0 {
		goto dQ
	}
	av = au
	bx = R
	df = de
dR:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(bw == 1) != 0 {
		goto dS
	}
	by = bx
dT:
	oO = m.G1
	if oO != 0 {
		goto dU
	}
	dg = S + 12
dV:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(bw == 2) != 0 {
		goto dW
	}
	gP = av
dX:
	oS = m.G1
	if oS == 0 {
		goto dY
	}
	gQ = gP
	dh = by
dZ:
	oU = m.G1
	if oU != 0 {
		goto d0
	}
	oV = *(*int32)(unsafe.Add(a, _consts[24]))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(oV+dh&524287*20+16))))
	oX = *(*int32)(unsafe.Add(a, uint32((oW-1)&255<<2+gQ+12)))
	gR = oX
d1:
	gS = gR
d2:
	oY = m.G1
	if oY == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	o8 = m.G1
	if o8 == 1 {
		f = at
		g = P
		h = t
		i = o
		j = Q
		l = u
		k = 7
		goto a
	}
	dm = gT
	goto a4
dG:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 16
	or = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(or)))
	os = *(*int32)(unsafe.Add(a, uint32(bu)))
	ot = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ov = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = os
	R = ov
	dd = ot
	gJ = ou
	goto dH
h:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = dl
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = di
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = S
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 16
	gT = 0
	goto E
dI:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	bw = oC
	goto dJ
dK:
	oE = m.G0
	gK = oE - 16
	m.G0 = gK
	S = gK
	goto dL
dM:
	m.StepsLeft = b - 1
	oG = Fn8472(m, bv)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		di = bv
		dj = R
		dk = dd
		dl = 0
		goto h
	}
	au = oG
	goto dN
dO:
	de = dd
	goto dP
dQ:
	if de != 0 {
		gQ = au
		dh = R
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 10
	gM = *(*int32)(unsafe.Add(a, _consts[24]))
	oK = *(*int32)(unsafe.Add(a, uint32(gM+R&524287*20+4)))
	if au != 0 {
		goto d4
	}
	gN = 0
d5:
	av = gN
	bx = oK
	df = gM
	goto dR
d4:
	gN = au + 12
	goto d5
dS:
	m.StepsLeft = b - 1
	oM = Fn7930(m, bx)
	a = m.M
	b = m.StepsLeft
	gO = 1
	oN = m.G1
	if oN == gO {
		di = av
		dj = bx
		dk = df
		dl = gO
		goto h
	}
	by = oM
	goto dT
dU:
	dg = df
	goto dV
dW:
	m.StepsLeft = b - 1
	oQ = Fn7458(m, av, by, dg)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		di = av
		dj = by
		dk = dg
		dl = 2
		goto h
	}
	gP = oQ
	goto dX
dY:
	oT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gS = oT
	goto d2
d0:
	gR = dh
	goto d1
d3:
	m.G0 = S + 16
	gT = gS
	goto E
a7:
	T = 0
	pb = m.G1
	if pb == 2 {
		goto d6
	}
	U = T
	gU = T
	gV = T
	gW = T
	gX = T
d7:
	pl = m.G1
	if pl == 2 {
		goto d8
	}
	gY = T
d9:
	ps = m.G1
	if ps == 0 {
		goto ea
	}
	g3 = gU
	dq = gV
	ax = gW
	bA = gX
eb:
	pw = m.G1
	if pw == 0 {
		goto ec
	}
	dr = g3
	ds = dq
ed:
	py = m.G1
	g4 = 0
	if base.B2i32(py == g4)|base.B2i32(gY == g4) != 0 {
		goto ee
	}
	bB = ax
ef:
	pB = m.G1
	if bB != 0 {
		goto eg
	}
	g6 = 1
eh:
	if g6 == 0 {
		g8 = bB
		goto ei
	}
	g7 = bB
ej:
	pC = m.G1
	if pC == 0 {
		ha = U&1811415040 | 335544321
		goto ek
	}
	g8 = g7
ei:
	pD = m.G1
	if pD != 0 {
		goto el
	}
	pE = *(*int32)(unsafe.Add(a, _consts[24]))
	pF = base.I32_div_s(g8-pE, int32(20))
	g9 = pF | U&1878523904 | 268435456
em:
	ha = g9
ek:
	pG = m.G1
	if pG == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pQ = m.G1
	if pQ == 1 {
		f = r
		g = dn
		h = do
		i = o
		j = dp
		l = u
		k = 8
		goto a
	}
	D = hb
	goto a8
d6:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 20
	pf = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = *(*int32)(unsafe.Add(a, uint32(aw)))
	ph = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	U = pg
	gU = pk
	gV = ph
	gW = pi
	gX = pj
	goto d7
eo:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = 0
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = U
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = dr
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 20
	hb = 0
	goto F
d8:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 4
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	gY = pr
	goto d9
ea:
	pt = m.G0
	gZ = 16
	g0 = pt - gZ
	m.G0 = g0
	g1 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	pu = *(*int32)(unsafe.Add(a, _consts[24]))
	g2 = pu + U&524287*20
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(g2+gZ))))
	g3 = g1
	dq = base.B2i32(uint32(g1) <= uint32(pv))
	ax = g2
	bA = g0
	goto eb
ec:
	if dq != 0 {
		g7 = ax
		goto ej
	}
	px = *(*int32)(unsafe.Add(a, _consts[26]))
	dr = bA + 15
	ds = px
	goto ed
ee:
	g5 = 1
	m.StepsLeft = b - 1
	pz = Fn7395(m, ax, ds, 2, dr, g5)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == g5 {
		goto eo
	}
	bB = pz
	goto ef
eg:
	g6 = pB
	goto eh
el:
	g9 = U
	goto em
en:
	m.G0 = bA + 16
	hb = ha
	goto F
a9:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hc
	pS = *(*int32)(unsafe.Add(a, _consts[18]))
	dt = hc
	bC = pS
	goto ba
bb:
	if bC != 0 {
		bK = dt
		goto bh
	}
	bD = c + 12
	goto bc
bd:
	az = 0
	pV = m.G1
	if pV == 2 {
		goto ep
	}
	bF = bD
	hd = az
	he = az
	hf = az
eq:
	p4 = m.G1
	if p4 == 2 {
		goto er
	}
	hg = az
es:
	qb = m.G1
	if qb == 0 {
		goto et
	}
	hm = az
	bH = hd
	hn = he
	bI = hf
eu:
	qf = m.G1
	if qf == 0 {
		goto ev
	}
	dw = hn
ew:
	qi = m.G1
	hu = 0
	if base.B2i32(qi == hu)|base.B2i32(hg == hu) != 0 {
		goto ex
	}
G:
	qk = m.G1
	if qk == 0 {
		goto ey
	}
H:
	qu = m.G1
	if qu == 1 {
		f = r
		g = bD
		h = bC
		i = o
		j = D
		l = u
		k = 9
		goto a
	}
	goto be
ep:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 16
	pZ = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	p1 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = p0
	hd = p3
	he = p1
	hf = p2
	goto eq
ez:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = 0
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bH
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 16
	goto H
er:
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 - 4
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	hg = qa
	goto es
et:
	qc = m.G0
	du = qc - 16
	m.G0 = du
	hh = *(*int32)(unsafe.Add(a, _consts[21]))
	hi = *(*int32)(unsafe.Add(a, _consts[18]))
	if hi != 0 {
		bG = hi
		goto I
	}
	hj = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = hj
	hk = 0
	hl = *(*int32)(unsafe.Add(a, uint32(hj+28)))
	if hl == hk {
		bG = hk
		goto I
	}
	qd = *(*int32)(unsafe.Add(a, uint32(hl+12)))
	bG = qd
I:
	qe = *(*int32)(unsafe.Add(a, uint32(hh+44)))
	hm = base.B2i32(bG != qe)
	bH = du
	hn = bG
	bI = hh
	goto eu
ev:
	if hm == 0 {
		goto eA
	}
	hq = *(*int32)(unsafe.Add(a, _consts[18]))
	if hq != 0 {
		dv = hq
		goto J
	}
	hr = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = hr
	hs = 0
	ht = *(*int32)(unsafe.Add(a, uint32(hr+28)))
	if ht == hs {
		dv = hs
		goto J
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ht+12)))
	dv = qh
J:
	dw = dv
	goto ew
eA:
	ho = bI + 48
	qg = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = qg + 1
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp
	*(*int32)(unsafe.Add(a, uint32(bF))) = hp
	goto G
ex:
	m.StepsLeft = b - 1
	Fn9080(m, dw, bI, bF)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		goto ez
	}
	goto G
ey:
	m.G0 = bH + 16
	goto H
bf:
	qw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = qw
	goto bg
bi:
	qy = 18690064
	xv = *(*int64)(unsafe.Add(a, _consts[22]))
	jM = xv + 1
	*(*int64)(unsafe.Add(a, _consts[22])) = jM
	jN = jM << 2
	bL = base.B2i32(1073741823 < uint64(jN))
	y = jN
	goto bj
bl:
	m.StepsLeft = b - 1
	qB = Fn3282(m, y)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		f = r
		g = bK
		h = bL
		i = o
		j = D
		l = y
		k = 10
		goto a
	}
	hx = qB
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bK
	qE = *(*int32)(unsafe.Add(a, _consts[18]))
	if qE == 0 {
		goto eB
	}
eC:
	qJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bN = int32(uint32(qJ&256) >> 8)
	goto bo
eB:
	bM = *(*int32)(unsafe.Add(a, _consts[21]))
	qF = *(*int32)(unsafe.Add(a, uint32(bM+184)))
	qG = *(*int32)(unsafe.Add(a, uint32(bM+44)))
	if qF == qG {
	}
	dx = bM + 48
	qH = *(*int32)(unsafe.Add(a, uint32(dx)))
	hy = qH - 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = hy
	*(*int32)(unsafe.Add(a, uint32(c+12))) = hy
	qI = *(*int32)(unsafe.Add(a, uint32(dx)))
	if qI == 0 {
		goto eD
	}
eE:
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(bM+44))) = 0
	goto eE
bp:
	bO = 0
	qL = m.G1
	if qL == 2 {
		goto eF
	}
	dy = r
	bP = D
	dz = bN
	hz = bO
	hA = bO
	hB = bO
eG:
	qW = m.G1
	if qW == 2 {
		goto eH
	}
	hC = bO
eI:
	q3 = m.G1
	if q3 == 0 {
		goto eJ
	}
	bQ = bP
	dB = dz
	dC = hz
	dD = hA
	dE = hB
eK:
	q7 = m.G1
	hF = 0
	if base.B2i32(q7 == hF)|base.B2i32(hC == hF) != 0 {
		goto eL
	}
	hH = bQ
eM:
	ra = m.G1
	if ra == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rk = m.G1
	if rk == 1 {
		f = r
		g = bN
		h = v
		i = o
		j = D
		l = y
		k = 11
		goto a
	}
	E = hI
	goto bq
eF:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 24
	qP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(V)))
	qR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	qU = *(*int32)(unsafe.Add(a, uint32(V)+16))
	qV = *(*int32)(unsafe.Add(a, uint32(V)+20))
	dy = qQ
	bP = qR
	dz = qS
	hz = qV
	hA = qT
	hB = qU
	goto eG
eO:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = 0
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dy
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = dC
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 24
	hI = 0
	goto K
eH:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	hC = q2
	goto eI
eJ:
	q4 = m.G0
	dA = q4 - 16
	m.G0 = dA
	q5 = *(*int32)(unsafe.Add(a, _consts[24]))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(q5+bP&524287*20+17))))
	hD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = hD
	if dz != 0 {
		goto eP
	}
	hE = 53274
eQ:
	bQ = bP & -1610612737
	dB = hE
	dC = hD
	dD = dA
	dE = q6<<2 + 12
	goto eK
eP:
	hE = 53530
	goto eQ
eL:
	hG = 1
	m.StepsLeft = b - 1
	q8 = Fn4453(m, dC, dy, dB, bQ, hG, dE)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == hG {
		goto eO
	}
	hH = q8
	goto eM
eN:
	m.G0 = dD + 16
	hI = hH
	goto K
br:
	rm = *(*int32)(unsafe.Add(a, _consts[24]))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(rm+D&524287*20+16))))
	*(*int32)(unsafe.Add(a, uint32((rn-1)&255<<2+E+12))) = v
	aA = base.B2i32(v == 0)
	goto bs
bt:
	if aA != 0 {
		goto f
	}
	if v&3 != 0 {
		goto f
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4461(m, E, v)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		f = r
		g = E
		h = v
		i = o
		j = aA
		l = y
		k = 12
		goto a
	}
	goto f
bw:
	hJ = 0
	rs = m.G1
	if rs == 2 {
		goto eR
	}
	X = r
	Y = E
	dG = hJ
eS:
	rA = m.G1
	if rA == 2 {
		goto eT
	}
	dH = hJ
eU:
	rH = m.G1
	hK = 0
	if base.B2i32(rH == hK)|base.B2i32(dH == hK) != 0 {
		goto eV
	}
eW:
	rJ = m.G1
	if rJ == 0 {
		goto eX
	}
	dI = dG
eY:
	rL = m.G1
	if rL == 0 {
		goto eZ
	}
e0:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(dH == 1) != 0 {
		goto e1
	}
d:
	rX = m.G1
	if rX == 1 {
		f = r
		g = E
		h = v
		i = o
		j = aA
		l = y
		k = 13
		goto a
	}
	goto bx
eR:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 12
	rw = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(dF)))
	ry = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	X = rx
	Y = ry
	dG = rz
	goto eS
L:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = hN
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = X
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = hM
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 12
	goto d
eT:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	dH = rG
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn8475(m, X, Y)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		hM = dG
		hN = 0
		goto L
	}
	goto eW
eX:
	rK = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = rK | 131072
	dI = base.B2i32(Y == 0)
	goto eY
eZ:
	if dI != 0 {
		goto d
	}
	if Y&3 != 0 {
		goto d
	}
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn4461(m, X, Y)
	a = m.M
	b = m.StepsLeft
	hL = 1
	rN = m.G1
	if rN == hL {
		hM = dI
		hN = hL
		goto L
	}
	goto d
by:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	rZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if rZ != 0 {
		q = bR
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, _consts[21]))
	r0 = *(*int32)(unsafe.Add(a, uint32(bS+184)))
	r1 = *(*int32)(unsafe.Add(a, uint32(bS+44)))
	if r0 == r1 {
	}
	dK = bS + 48
	r2 = *(*int32)(unsafe.Add(a, uint32(dK)))
	hR = r2 - 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = hR
	*(*int32)(unsafe.Add(a, uint32(c+12))) = hR
	r3 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if r3 == 0 {
		goto e2
	}
e3:
	q = bR
	goto b
e2:
	*(*int32)(unsafe.Add(a, uint32(bS+44))) = 0
	goto e3
bA:
	if F&256 == 0 {
		ag = w
		aJ = bT
		ah = F
		aK = x
		aL = G
		aN = K
		goto c
	}
	r5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if r5 != 0 {
		ag = w
		aJ = bT
		ah = F
		aK = x
		aL = G
		aN = K
		goto c
	}
	hS = base.B2i32(x != 12)
	if x != 12 {
		p = w
		eg = hS
		H = F
		eh = x
		ac = G
		ai = K
		goto m
	}
	bU = hS
	goto bB
bC:
	dL = 0
	r7 = m.G1
	if r7 == 2 {
		goto e4
	}
	hT = dL
	dN = w
	hU = dL
e5:
	sf = m.G1
	if sf == 2 {
		goto e6
	}
	dO = dL
e7:
	sm = m.G1
	if sm == 0 {
		goto e8
	}
	bV = hT
	Z = dN
	dP = hU
e9:
	sn = m.G1
	so = m.G1
	if so != 0 {
		goto fa
	}
	if dP != 0 {
		ec = bV
		goto M
	}
	if Z&3 != 0 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dQ&31 != 26 {
		goto i
	}
	if dQ&127002 == 53274 {
		goto i
	}
	if dQ&131072 != 0 {
		goto fb
	}
	hX = 1610612736
fc:
	bW = hX
fd:
	if bW&268435456 == 0 {
		ec = bV
		goto M
	}
	dR = 335544321
	dS = bW
	hY = bW & 67108864
fe:
	if hY != 0 {
		goto ff
	}
	hZ = 1
fg:
	dT = 0
	sq = m.G1
	if base.B2i32(sq == dT)|base.B2i32(dO == dT) != 0 {
		goto fh
	}
	h0 = dT
fi:
	if h0 != 0 {
		goto fj
	}
	bZ = dR
fk:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(dO == 1) != 0 {
		goto fl
	}
	iI = bZ
fm:
	ec = iI
M:
	ul = m.G1
	if ul == 0 {
		iL = ec
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	uv = m.G1
	if uv == 1 {
		f = w
		g = bU
		h = F
		i = x
		j = G
		l = K
		k = 14
		goto a
	}
	b6 = iL
	goto bD
e4:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 12
	sb = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(sb)))
	sc = *(*int32)(unsafe.Add(a, uint32(dM)))
	sd = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	se = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	hT = se
	dN = sc
	hU = sd
	goto e5
O:
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(un))) = iK
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 4
	ur = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = Z
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = iJ
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 12
	iL = 0
	goto N
e6:
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si - 4
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	dO = sl
	goto e7
e8:
	hV = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	hW = 0
	bV = hW
	Z = hV
	dP = base.B2i32(hV == hW)
	goto e9
fa:
	dR = bV
	dS = dP
	hY = 0
	goto fe
i:
	sp = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	bW = sp
	goto fd
fb:
	hX = 1879048193
	goto fc
ff:
	hZ = sn
	goto fg
fh:
	h0 = hZ
	goto fi
fj:
	bX = 0
	sr = m.G1
	if sr == 2 {
		goto fn
	}
	bY = dS
	h2 = bX
fo:
	sy = m.G1
	if sy == 2 {
		goto fp
	}
	h3 = bX
fq:
	sF = m.G1
	if sF == 0 {
		goto fr
	}
	h4 = bX
	h5 = bX
fs:
	sH = m.G1
	if sH == 0 {
		goto ft
	}
	dV = h2
fu:
	sK = m.G1
	h9 = 0
	if base.B2i32(sK == h9)|base.B2i32(h3 == h9) != 0 {
		goto fv
	}
fw:
	sM = m.G1
	if sM == 0 {
		goto fx
	}
	ib = dV
fy:
	sN = m.G1
	if sN == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	sX = m.G1
	if sX == 1 {
		iJ = dR
		iK = 0
		goto O
	}
	bZ = id
	goto fk
fn:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 8
	sv = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(h1)))
	sx = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	bY = sw
	h2 = sx
	goto fo
fA:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = ia
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = bY
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = dV
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 8
	id = 0
	goto P
fp:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	h3 = sE
	goto fq
fr:
	sG = *(*int32)(unsafe.Add(a, _consts[24]))
	h4 = bY
	h5 = sG
	goto fs
ft:
	h6 = h4
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = h6 & 524287
	h8 = h5 + h7*20
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(h8+18))))
	if sI == 2 {
		ib = h7
		goto fy
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h8+12)))
	sJ = base.B2i32(dU != 524287)
	if dU != 524287 {
		h6 = dU
		goto fB
	}
	dV = sJ
	goto fu
fv:
	ia = 0
	m.StepsLeft = b - 1
	Fn4007(m, 16884825, ia)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		goto fA
	}
	goto fw
fx:
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	id = ib | bY&1878523904 | 268435456
	goto P
fl:
	sZ = m.G1
	if sZ == 2 {
		goto fC
	}
	aB = bZ
	aC = Z
	ie = n
	ig = n
fD:
	s8 = m.G1
	if s8 == 2 {
		goto fE
	}
	dW = n
fF:
	tf = m.G1
	if tf == 0 {
		goto fG
	}
	dX = ie
	aa = ig
fH:
	th = m.G1
	if th == 0 {
		goto fI
	}
	b1 = aB
	b2 = aC
	dY = dX
fJ:
	tj = m.G1
	ik = 0
	if base.B2i32(tj == ik)|base.B2i32(dW == ik) != 0 {
		goto fK
	}
	b4 = b1
fL:
	t0 = m.G1
	if t0 != 0 {
		goto fM
	}
	ea = aa + 12
fN:
	t1 = m.G1
	if base.B2i32(t1 == 0)|base.B2i32(dW == 1) != 0 {
		goto fO
	}
	iz = b2
fP:
	t4 = m.G1
	if t4 == 0 {
		goto fQ
	}
	eb = b4
	iA = iz
fR:
	t6 = m.G1
	if t6 != 0 {
		goto fS
	}
	t7 = *(*int32)(unsafe.Add(a, _consts[24]))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(t7+eb&524287*20+16))))
	t9 = *(*int32)(unsafe.Add(a, uint32((t8-1)&255<<2+iA+12)))
	iB = t9
fT:
	iC = iB
fU:
	ua = m.G1
	if ua == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	iH = 1
	uk = m.G1
	if uk == iH {
		iJ = bZ
		iK = iH
		goto O
	}
	iI = iG
	goto fm
fC:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 16
	s3 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	s5 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	s6 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	s7 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aB = s7
	aC = s4
	ie = s5
	ig = s6
	goto fD
R:
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = iF
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 4
	ug = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = iD
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = aa
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 16
	iG = 0
	goto Q
fE:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	dW = te
	goto fF
fG:
	tg = m.G0
	ih = tg - 16
	m.G0 = ih
	dX = base.B2i32(aB&67108864 == 0)
	aa = ih
	goto fH
fI:
	if dX != 0 {
		eb = aB
		iA = aC
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 10
	if aC != 0 {
		goto fW
	}
	ii = 0
fX:
	ij = *(*int32)(unsafe.Add(a, _consts[24]))
	ti = *(*int32)(unsafe.Add(a, uint32(ij+aB&524287*20+4)))
	b1 = ti
	b2 = ii
	dY = ij
	goto fJ
fW:
	ii = aC + 12
	goto fX
fK:
	dZ = 0
	tk = m.G1
	if tk == 2 {
		goto fY
	}
	s = b1
	il = dZ
	im = dZ
fZ:
	ts = m.G1
	if ts == 2 {
		goto f0
	}
	in = dZ
f1:
	tz = m.G1
	if tz == 0 {
		goto f2
	}
	d1 = il
	ab = im
f3:
	tB = m.G1
	if tB == 0 {
		goto f4
	}
	d2 = d1
f5:
	tD = m.G1
	if tD == 0 {
		goto f6
	}
	d6 = d2
f7:
	tK = m.G1
	iv = 0
	if base.B2i32(tK == iv)|base.B2i32(in == iv) != 0 {
		goto f8
	}
	d7 = s
f9:
	tN = m.G1
	if tN == 0 {
		d8 = d7
		goto S
	}
	aD = d7
j:
	tO = m.G1
	if tO != 0 {
		goto ga
	}
	iw = aD<<4 | 15
gb:
	d8 = iw
S:
	tP = m.G1
	if tP == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	tZ = m.G1
	if tZ == 1 {
		iD = b1
		iE = dY
		iF = 0
		goto R
	}
	b4 = ix
	goto fL
fY:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 12
	to = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(to)))
	tp = *(*int32)(unsafe.Add(a, uint32(d0)))
	tq = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	s = tp
	il = tr
	im = tq
	goto fZ
gd:
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = 0
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU + 4
	tV = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = s
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = ab
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY + 12
	ix = 0
	goto T
f0:
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv - 4
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	in = ty
	goto f1
f2:
	tA = m.G0
	io = tA - 16
	m.G0 = io
	d1 = base.B2i32(uint32(s) < 175)
	ab = io
	goto f3
f4:
	if d1 != 0 {
		d8 = s
		goto S
	}
	tC = *(*int32)(unsafe.Add(a, _consts[2]))
	d2 = base.B2i32(uint32(tC) <= uint32(s))
	goto f5
f6:
	if d2 != 0 {
		aD = s
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = d3
	ip = d3 + 20
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d3+16))))
	if tE&1 == 0 {
		goto ge
	}
	d4 = ip
gf:
	iq = 0
	ir = int32(uint32(s) >> 9)
	tG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if uint32(tG) <= uint32(ir) {
		b3 = iq
		goto U
	}
	tH = *(*int32)(unsafe.Add(a, uint32(d4+4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(tH+ir<<2)))
	if d5 == 0 {
		b3 = iq
		goto U
	}
	is = d5 + 20
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(d5+16))))
	if tI&1 != 0 {
		goto gg
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(is)))
	it = tJ
gh:
	b3 = it + s&511<<3 + 8
U:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	if b3 == 0 {
		aD = s
		goto j
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b3)))
	if iu == 0 {
		aD = s
		goto j
	}
	d6 = iu
	goto f7
ge:
	tF = *(*int32)(unsafe.Add(a, uint32(ip)))
	d4 = tF
	goto gf
gg:
	it = is
	goto gh
f8:
	m.StepsLeft = b - 1
	tL = Fn7926(m, d6)
	a = m.M
	b = m.StepsLeft
	tM = m.G1
	if tM == 1 {
		goto gd
	}
	d7 = tL
	goto f9
ga:
	iw = aD
	goto gb
gc:
	m.G0 = ab + 16
	ix = d8
	goto T
fM:
	ea = dY
	goto fN
fO:
	m.StepsLeft = b - 1
	t2 = Fn7458(m, b2, b4, ea)
	a = m.M
	b = m.StepsLeft
	iy = 1
	t3 = m.G1
	if t3 == iy {
		iD = b4
		iE = ea
		iF = iy
		goto R
	}
	iz = t2
	goto fP
fQ:
	t5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	iC = t5
	goto fU
fS:
	iB = eb
	goto fT
fV:
	m.G0 = aa + 16
	iG = iC
	goto Q
bE:
	if b6 != 0 {
		q = b6
		goto b
	}
	ux = *(*int32)(unsafe.Add(a, uint32(w)))
	p = w
	eg = bU
	H = ux
	eh = x
	ac = G
	ai = K
	goto m
bG:
	if aE&256 == 0 {
		ag = b7
		aJ = ee
		ah = aE
		aK = b8
		aL = b9
		aN = cx
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, _consts[18]))
	if ef != 0 {
		ag = b7
		aJ = ef
		ah = aE
		aK = b8
		aL = b9
		aN = cx
		goto c
	}
	iM = ef
	goto bH
bI:
	if p == 0 {
		goto e
	}
	if p&3 != 0 {
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if ei&31 != 26 {
		goto e
	}
	if ei&127002 == 53274 {
		goto e
	}
	if ei&131072 != 0 {
		goto gi
	}
	iN = 1610612736
gj:
	iO = iN
gk:
	ca = base.B2i32(H&31 != 1)
	ad = iO
	goto bJ
e:
	uA = *(*int32)(unsafe.Add(a, uint32(p+8)))
	iO = uA
	goto gk
gi:
	iN = 1879048193
	goto gj
bK:
	if ca != 0 {
		eD = ca
		aH = H
		goto n
	}
	iP = base.B2i32(ad&268435456 == 0)
	if ad&268435456 == 0 {
		eD = iP
		aH = H
		goto n
	}
	ej = iP
	goto bL
bM:
	iQ = 0
	uD = m.G1
	if uD == 2 {
		goto gl
	}
	cb = p
	iR = iQ
	cc = ad
gm:
	uL = m.G1
	if uL == 2 {
		goto gn
	}
	el = iQ
gp:
	uS = m.G1
	uT = m.G1
	if uT != 0 {
		goto gq
	}
	em = 335544321
	iS = cc & 67108864
gr:
	if iS != 0 {
		goto gs
	}
	iT = 1
gt:
	en = 0
	uU = m.G1
	if base.B2i32(uU == en)|base.B2i32(el == en) != 0 {
		goto gu
	}
	iU = en
gv:
	if iU != 0 {
		goto gw
	}
	eq = em
gx:
	vs = m.G1
	if base.B2i32(vs == 0)|base.B2i32(el == 1) != 0 {
		goto gy
	}
	jk = cb
gz:
	wf = m.G1
	if wf == 0 {
		jn = jk
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	wp = m.G1
	if wp == 1 {
		f = p
		g = ej
		h = H
		i = ad
		j = ac
		l = ai
		k = 15
		goto a
	}
	eC = jn
	goto bN
gl:
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG - 12
	uH = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(uH)))
	uI = *(*int32)(unsafe.Add(a, uint32(ek)))
	uJ = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	cb = uI
	iR = uK
	cc = uJ
	goto gm
W:
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = jm
	wi = m.G2
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wi))) = wk + 4
	wl = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = cb
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = jl
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo + 12
	jn = 0
	goto V
gn:
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO - 4
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	el = uR
	goto gp
gq:
	em = iR
	iS = 0
	goto gr
gs:
	iT = uS
	goto gt
gu:
	iU = iT
	goto gv
gw:
	cd = 0
	uV = m.G1
	if uV == 2 {
		goto gA
	}
	ce = cc
	iW = cd
gB:
	u2 = m.G1
	if u2 == 2 {
		goto gC
	}
	iX = cd
gD:
	u9 = m.G1
	if u9 == 0 {
		goto gE
	}
	iY = cd
	iZ = cd
gF:
	vb = m.G1
	if vb == 0 {
		goto gG
	}
	ep = iW
gH:
	ve = m.G1
	i3 = 0
	if base.B2i32(ve == i3)|base.B2i32(iX == i3) != 0 {
		goto gI
	}
gJ:
	vg = m.G1
	if vg == 0 {
		goto gK
	}
	i5 = ep
gL:
	vh = m.G1
	if vh == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	vr = m.G1
	if vr == 1 {
		jl = em
		jm = 0
		goto W
	}
	eq = i7
	goto gx
gA:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 8
	uZ = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u0 = *(*int32)(unsafe.Add(a, uint32(iV)))
	u1 = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	ce = u0
	iW = u1
	goto gB
gN:
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = i4
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm + 4
	vn = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = ce
	*(*int32)(unsafe.Add(a, uint32(i6)+4)) = ep
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + 8
	i7 = 0
	goto X
gC:
	u3 = m.G2
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = u5 - 4
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	iX = u8
	goto gD
gE:
	va = *(*int32)(unsafe.Add(a, _consts[24]))
	iY = ce
	iZ = va
	goto gF
gG:
	i0 = iY
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = i0 & 524287
	i2 = iZ + i1*20
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(i2+18))))
	if vc == 2 {
		i5 = i1
		goto gL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i2+12)))
	vd = base.B2i32(eo != 524287)
	if eo != 524287 {
		i0 = eo
		goto gO
	}
	ep = vd
	goto gH
gI:
	i4 = 0
	m.StepsLeft = b - 1
	Fn4007(m, 16884825, i4)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		goto gN
	}
	goto gJ
gK:
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	i7 = i5 | ce&1878523904 | 268435456
	goto X
gy:
	er = 0
	vt = m.G1
	if vt == 2 {
		goto gP
	}
	cg = cb
	ae = eq
	es = er
	i8 = er
gQ:
	vC = m.G1
	if vC == 2 {
		goto gR
	}
	ch = er
gS:
	vJ = m.G1
	if vJ == 0 {
		goto gT
	}
	af = i8
gU:
	vL = m.G1
	ja = 0
	if base.B2i32(vL == ja)|base.B2i32(ch == ja) != 0 {
		goto gV
	}
	aF = cg
gW:
	vO = m.G1
	if vO != 0 {
		goto gX
	}
	et = base.B2i32(ae&67108864 == 0)
gY:
	vP = m.G1
	if vP == 0 {
		goto gZ
	}
	aG = aF
	ci = ae
	eu = et
g0:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(ch == 1) != 0 {
		goto g1
	}
	cj = ci
g2:
	vU = m.G1
	if vU != 0 {
		goto g3
	}
	ev = af + 12
g4:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(ch == 2) != 0 {
		goto g5
	}
	je = aG
g6:
	vY = m.G1
	if vY == 0 {
		goto g7
	}
	jf = je
	ew = cj
g8:
	v0 = m.G1
	if v0 != 0 {
		goto g9
	}
	v1 = *(*int32)(unsafe.Add(a, _consts[24]))
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(v1+ew&524287*20+16))))
	v3 = *(*int32)(unsafe.Add(a, uint32((v2-1)&255<<2+jf+12)))
	jg = v3
ha:
	jh = jg
hb:
	v4 = m.G1
	if v4 == 0 {
		goto hc
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	jj = 1
	we = m.G1
	if we == jj {
		jl = eq
		jm = jj
		goto W
	}
	jk = ji
	goto gz
gP:
	vu = m.G2
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = vw - 16
	vx = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(vx)))
	vy = *(*int32)(unsafe.Add(a, uint32(cf)))
	vz = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	vA = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	vB = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = vy
	ae = vB
	es = vz
	i8 = vA
	goto gQ
k:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = eA
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ex
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = af
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 16
	ji = 0
	goto Y
gR:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	ch = vI
	goto gS
gT:
	vK = m.G0
	i9 = vK - 16
	m.G0 = i9
	af = i9
	goto gU
gV:
	m.StepsLeft = b - 1
	vM = Fn8472(m, cg)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		ex = cg
		ey = ae
		ez = es
		eA = 0
		goto k
	}
	aF = vM
	goto gW
gX:
	et = es
	goto gY
gZ:
	if et != 0 {
		jf = aF
		ew = ae
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 10
	jb = *(*int32)(unsafe.Add(a, _consts[24]))
	vQ = *(*int32)(unsafe.Add(a, uint32(jb+ae&524287*20+4)))
	if aF != 0 {
		goto hd
	}
	jc = 0
he:
	aG = jc
	ci = vQ
	eu = jb
	goto g0
hd:
	jc = aF + 12
	goto he
g1:
	m.StepsLeft = b - 1
	vS = Fn7930(m, ci)
	a = m.M
	b = m.StepsLeft
	jd = 1
	vT = m.G1
	if vT == jd {
		ex = aG
		ey = ci
		ez = eu
		eA = jd
		goto k
	}
	cj = vS
	goto g2
g3:
	ev = eu
	goto g4
g5:
	m.StepsLeft = b - 1
	vW = Fn7458(m, aG, cj, ev)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		ex = aG
		ey = cj
		ez = ev
		eA = 2
		goto k
	}
	je = vW
	goto g6
g7:
	vZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jh = vZ
	goto hb
g9:
	jg = ew
	goto ha
hc:
	m.G0 = af + 16
	ji = jh
	goto Y
bO:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jo
	ws = *(*int32)(unsafe.Add(a, _consts[18]))
	cl = ws
	cm = jo
	goto bP
bQ:
	if cl != 0 {
		eH = cl
		cu = cm
		goto bW
	}
	cn = c + 12
	goto bR
bS:
	aI = 0
	wv = m.G1
	if wv == 2 {
		goto hf
	}
	cp = cn
	jp = aI
	jq = aI
	jr = aI
hg:
	wE = m.G1
	if wE == 2 {
		goto hh
	}
	js = aI
hi:
	wL = m.G1
	if wL == 0 {
		goto hj
	}
	jy = aI
	cr = jp
	jz = jq
	cs = jr
hk:
	wP = m.G1
	if wP == 0 {
		goto hl
	}
	eG = jz
hm:
	wS = m.G1
	jG = 0
	if base.B2i32(wS == jG)|base.B2i32(js == jG) != 0 {
		goto hn
	}
Z:
	wU = m.G1
	if wU == 0 {
		goto ho
	}
aa:
	w4 = m.G1
	if w4 == 1 {
		f = p
		g = cn
		h = aH
		i = cm
		j = ac
		l = ai
		k = 16
		goto a
	}
	goto bT
hf:
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy - 16
	wz = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(wz)))
	wA = *(*int32)(unsafe.Add(a, uint32(co)))
	wB = *(*int32)(unsafe.Add(a, uint32(co)+4))
	wC = *(*int32)(unsafe.Add(a, uint32(co)+8))
	wD = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = wA
	jp = wD
	jq = wB
	jr = wC
	goto hg
hp:
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = 0
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ + 4
	w0 = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cp
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = cr
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + 16
	goto aa
hh:
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH - 4
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	js = wK
	goto hi
hj:
	wM = m.G0
	eE = wM - 16
	m.G0 = eE
	jt = *(*int32)(unsafe.Add(a, _consts[21]))
	ju = *(*int32)(unsafe.Add(a, _consts[18]))
	if ju != 0 {
		cq = ju
		goto ab
	}
	jv = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = jv
	jw = 0
	jx = *(*int32)(unsafe.Add(a, uint32(jv+28)))
	if jx == jw {
		cq = jw
		goto ab
	}
	wN = *(*int32)(unsafe.Add(a, uint32(jx+12)))
	cq = wN
ab:
	wO = *(*int32)(unsafe.Add(a, uint32(jt+44)))
	jy = base.B2i32(cq != wO)
	cr = eE
	jz = cq
	cs = jt
	goto hk
hl:
	if jy == 0 {
		goto hq
	}
	jC = *(*int32)(unsafe.Add(a, _consts[18]))
	if jC != 0 {
		eF = jC
		goto ac
	}
	jD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = jD
	jE = 0
	jF = *(*int32)(unsafe.Add(a, uint32(jD+28)))
	if jF == jE {
		eF = jE
		goto ac
	}
	wR = *(*int32)(unsafe.Add(a, uint32(jF+12)))
	eF = wR
ac:
	eG = eF
	goto hm
hq:
	jA = cs + 48
	wQ = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = wQ + 1
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	*(*int32)(unsafe.Add(a, uint32(cp))) = jB
	goto Z
hn:
	m.StepsLeft = b - 1
	Fn9080(m, eG, cs, cp)
	a = m.M
	b = m.StepsLeft
	wT = m.G1
	if wT == 1 {
		goto hp
	}
	goto Z
ho:
	m.G0 = cr + 16
	goto aa
bU:
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jH = w6
	goto bV
bX:
	m.StepsLeft = b - 1
	w8 = Fn4496(m, p)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		f = p
		g = eH
		h = aH
		i = cu
		j = ac
		l = ai
		k = 17
		goto a
	}
	cv = w8
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	xb = *(*int32)(unsafe.Add(a, _consts[18]))
	if xb != 0 {
		q = cv
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, _consts[21]))
	xc = *(*int32)(unsafe.Add(a, uint32(cw+184)))
	xd = *(*int32)(unsafe.Add(a, uint32(cw+44)))
	if xc == xd {
	}
	eI = cw + 48
	xe = *(*int32)(unsafe.Add(a, uint32(eI)))
	jI = xe - 1
	*(*int32)(unsafe.Add(a, uint32(eI))) = jI
	*(*int32)(unsafe.Add(a, uint32(c+12))) = jI
	xf = *(*int32)(unsafe.Add(a, uint32(eI)))
	if xf == 0 {
		goto hr
	}
hs:
	q = cv
	goto b
hr:
	*(*int32)(unsafe.Add(a, uint32(cw+44))) = 0
	goto hs
b0:
	m.StepsLeft = b - 1
	xh = Fn4496(m, ag)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		f = ag
		g = aJ
		h = ah
		i = aK
		j = aL
		l = aN
		k = 18
		goto a
	}
	jJ = xh
	goto b1
b2:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn4678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, kt, ku, kv, kw, kx, f, ky, kz, kA, kB, kC, kD, kE, kF, kG int32
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, a8, c0, aw, fP, fQ, fR, fS, fT, fU, c1 int32
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ge, gf, k3, k4, k5, k6, k7, k8, k9, gg, la, lb, gh int32
	var aK, gi, lc, ld, aL, gj, gk, gl, gm, c2, gn, gp, c3, gq, gr, gs int32
	var c4, gt, gu, aM, cj, ck, c5, le, gv, lf, a9, gw, cl, gx, lg, cm int32
	var gy, lh, gz, c6, li, gA, gB, gC, c7, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, c8, c9, cn int32
	var gX, gY, da, db, dc, dd, de, df, dg, dh, di, dj, co, cp, dk, dl int32
	var dm, dn, cq, do, dp, cr, cs, dq, dr, ds, dt, du, dv, lj, gZ, dw int32
	var ct, lk, ll, lm, ln, lo, dx, g0, g1, g2, g3, g4, g5, g6, g7, k int32
	var s, t, b, g8, dy, dz, d, e, q, u, v, w, x, h, y, z int32
	var A, B, i, C, D, l, n, E, F, G, H, I, p, r, J, lp int32
	var cu, lq, g9, ha, P, o, aE, lr, ls, hb, lt, hc, lu, cv, lv, dA int32
	var aF, hd, lw, he, az, hf, hg, cw, hh, hi, hj, dB, cx, lx, hk, ay int32
	var cy, dC, dD, hl, hm, aN, aO, ly, hn, lz, aB, cz, aC, lA, aG, ho int32
	var lB, dE, lC, lD, lE, lF, lG, hp, lH, lI, hq, hr, lJ, dF, ba, dG int32
	var bb, lK, hs, lL, lM, lN, ht, lO, hu, lP, lQ, bc, lR, lS, hv, aP int32
	var cA, cB, lT, hw, hx, bd, cC, cD, lU, dH, hy, aQ, cE, cF, lV, hz int32
	var hA, be, cG, cH, lW, dI, hB, bf, cI, cJ, lX, dJ, hC, hD, hE, hF int32
	var lY, hG, aR, bg, bh, lZ, hH, dK, hI, dL, hJ, dM, l3, l4, aS, l5 int32
	var hK, cK, l6, hL, l7, hM, l8, cL, l9, bi, hN, hO, hP, cM, aA, cN int32
	var bj, ma, mb, hQ, mc, hR, hS, hT, md, bk, me, hU, aT, hV, mf, dN int32
	var cO, mg, mh, cP, cQ, mi, hW, hX, hY, mj, hZ, h0, mk, dO, ml, h1 int32
	var mm, h2, h3, bl, dP, dQ, mn, h4, h5, O, K, L, N, mo, h6, mp int32
	var mq, mr, ms, cR, mt, mu, mv, h7, dR, dS, dT, dU, mw, mx, my, dV int32
	var dW, dX, dY, mz, mA, mB, cS, cT, cU, cV, mC, T, U, V, Q, av int32
	var W, X, R, S, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, mD, mE, h8, h9, dZ int32
	var d0, d1, cW, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, mF int32
	var ia, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, mG, eu, ev, ew, aU, ib, ex, ey, aV, aW, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, mH, mI, ic, id, ie, ig, ih, eW, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, mJ, iK, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, cX, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, mK, iL, iM, iN, iO, fs, iP, iQ int32
	var iR, iS, iT, iU, iV, ft, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, mL, jg, bS, bT, bU, cY int32
	var bV, bW, bX, aX, aY, bY, bZ, aZ, a0, b0, b1, b2, b3, a1, a2, b4 int32
	var b5, b6, b7, b8, a3, a4, aH, aI, aJ, b9, ca, cb, mM, fu, jh, mN int32
	var mO, mP, mQ, fv, fw, fx, ji, jj, jk, jl, jm, jn, fy, jo, jp, cc int32
	var jq, jr, fz, js, jt, ju, fA, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, fB, mR, fC, mS, a5, jF, a6, ax, cd, fD, fE, mT, jG, mU, jH int32
	var a7, aD, jI, jJ, jK, jL, mV, jM, jN, jO, mW, jP, jQ, mX, jR, jS int32
	var jT, mY, jU, fF, fG, fH, jV, jW, jX, fI, jY, mZ, jZ, j0, j1, m0 int32
	var j2, fJ, j3, j4, m1, j5, m2, fK, m3, m4, m5, j6, j7, m6, j8, m7 int32
	var m8, m9, j9, na, nb, nc, ka, kb, fL, kc, kd, ke, nd, ne, kf, kg int32
	var cZ, nf, ng, fM, kh, nh, ki, kj, kk, kl, km, ni, nj, fN, nk, nl int32
	var kn, fO, nm, ko, nn, no, kp, kq, kr, ks, np, ce, cf, cg, ch, ci int32
	var nq, nr, ns, nt, nu, nv, g, nw, nx, ny int32
	_ = nk
	j = 0
	kt = m.G1
	if kt == 2 {
		goto p
	}
	a8 = l0
	c0 = l1
	aw = l2
	fP = j
	fQ = j
	fR = j
	fS = j
	fT = j
	fU = j
	c1 = j
	fV = j
	fW = j
	fX = j
	fY = j
	fZ = j
	f0 = j
	f1 = j
	f2 = j
	f3 = j
	f4 = j
	f5 = j
	f6 = j
	f7 = j
	f8 = j
	f9 = j
	ga = j
	gb = j
	gc = j
	gd = j
	ge = j
	gf = j
q:
	k3 = m.G1
	if k3 == 2 {
		goto r
	}
	gg = j
s:
	la = m.G1
	if la == 0 {
		goto t
	}
	c4 = fP
	gt = fQ
	gu = c1
	aM = fV
	cj = fY
	ck = f1
	c5 = f4
u:
	le = m.G1
	if le == 0 {
		goto v
	}
	gD = c4
	gE = gt
	gF = fR
	gG = fS
	gH = fT
	gI = fU
	gJ = gu
	gK = fW
	gL = f0
	gM = f5
	gN = f6
	gO = f7
	gP = f8
	gQ = f9
	gR = ga
	gS = gb
	gT = gc
	gU = gd
	gV = ge
	gW = gf
w:
	c8 = a8
	c9 = c0
	cn = aw
	gX = gD
	gY = gE
	da = gF
	db = gG
	dc = gH
	dd = gI
	de = gJ
	df = aM
	dg = gK
	dh = fX
	di = cj
	dj = fZ
	co = gL
	cp = ck
	dk = f2
	dl = f3
	dm = gg
	dn = c5
	cq = gM
	do = gN
	dp = gO
	cr = gP
	cs = gQ
	dq = gR
	dr = gS
	ds = gT
	dt = gU
	du = gV
	dv = gW
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lj = m.G1
	if lj == 0 {
		goto y
	}
	dw = gX
	ct = gY
z:
	lk = m.G1
	if lk == 0 {
		goto A
	}
	g0 = dw
	g1 = dc
	g2 = dd
	g3 = de
	g4 = dg
	g5 = dh
	g6 = dk
	g7 = dl
B:
	k = c8
	s = c9
	t = cn
	b = g0
	g8 = ct
	dy = da
	dz = db
	d = g1
	e = g2
	q = g3
	u = df
	v = g4
	w = g5
	x = di
	h = dj
	y = co
	z = cp
	A = g6
	B = g7
	i = dm
	C = dn
	D = cq
	l = do
	n = dp
	E = cr
	F = cs
	G = dq
	H = dr
	I = ds
	p = dt
	r = du
	J = dv
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lp = m.G1
	if lp != 0 {
		goto D
	}
	cu = base.B2i32(q&1 == 0)
E:
	lq = m.G1
	if lq == 0 {
		goto F
	}
	P = cu
	o = dy
	aE = dz
G:
	lr = m.G1
	if lr == 0 {
		goto H
	}
	cv = aE
I:
	lv = m.G1
	if lv == 0 {
		goto J
	}
	dF = P
	ba = o
	dG = cv
	bb = h
K:
	lK = m.G1
	hs = 0
	if base.B2i32(lK == hs)|base.B2i32(i == hs) != 0 {
		goto L
	}
M:
	lM = m.G1
	if lM == 0 {
		goto N
	}
	hv = dF
	aP = ba
	cA = dG
	cB = bb
O:
	lT = m.G1
	if lT == 0 {
		goto P
	}
	hx = hv
	bd = aP
	cC = cA
	cD = cB
Q:
	lU = m.G1
	if lU == 0 {
		goto R
	}
	hy = hx
	aQ = bd
	cE = cC
	cF = cD
S:
	lV = m.G1
	if lV == 0 {
		goto T
	}
	hA = hy
	be = aQ
	cG = cE
	cH = cF
U:
	lW = m.G1
	if lW == 0 {
		goto V
	}
	hB = hA
	bf = be
	cI = cG
	cJ = cH
W:
	lX = m.G1
	if lX == 0 {
		goto X
	}
	hC = hB
	hD = bf
	hE = cI
	hF = cJ
Y:
	lY = m.G1
	if lY == 0 {
		goto Z
	}
	hG = hC
	aR = hD
	bg = hE
	bh = hF
aa:
	lZ = m.G1
	if lZ == 0 {
		goto ab
	}
	hI = hG
	dL = aR
	hJ = bg
	dM = bh
ac:
	l3 = m.G1
	if l3 != 0 {
		goto ad
	}
	l4 = *(*int32)(unsafe.Add(a, _consts[27]))
	aS = l4
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aS == 0 {
		goto af
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[28]))
	hK = l5 + 124
	cK = *(*int32)(unsafe.Add(a, uint32(hK)))
	l6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aS == cK {
		goto ag
	}
	hL = cK
ah:
	*(*int32)(unsafe.Add(a, uint32(hK))) = hL
	if cK != aS {
		aS = cK
		goto ae
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[28]))
	hM = l7 + 128
	l8 = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = l8 - 1
	bi = aS
ai:
	*(*int64)(unsafe.Add(a, uint32(bi))) = 0
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(bi+8))) = hN
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	hO = bi
	hP = hN
aj:
	cM = dL
	aA = hO
	cN = dM
	bj = hP
ak:
	ma = m.G1
	if ma == 0 {
		goto al
	}
	h3 = bj
	bl = cM
	dP = aA
	dQ = cN
am:
	mn = m.G1
	if mn == 0 {
		goto an
	}
	h5 = h3
ao:
	O = h5
	K = bl
	L = dP
	N = dQ
a:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(i == 1) != 0 {
		goto ap
	}
aq:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(i == 2) != 0 {
		goto ar
	}
	cR = O
as:
	mt = m.G1
	if mt == 0 {
		goto at
	}
	dR = cR
	dS = K
	dT = L
	dU = N
au:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
aw:
	my = m.G1
	if my == 0 {
		goto ax
	}
	dV = dR
	dW = dS
	dX = dT
	dY = dU
ay:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(i == 4) != 0 {
		goto az
	}
aA:
	mB = m.G1
	if mB == 0 {
		goto aB
	}
	cS = dV
	cT = dW
	cU = dX
	cV = dY
j:
	mC = m.G1
	if mC == 0 {
		goto aC
	}
	T = k
	U = s
	V = t
	Q = b
	av = cS
	W = cT
	X = cU
	R = d
	S = e
	Y = q
	Z = u
	aa = v
	ab = w
	ac = x
	ad = cV
	ae = y
	af = z
	ag = A
	ah = B
	ai = i
	aj = C
	ak = D
	al = l
	am = n
	an = E
	ao = F
	ap = G
	aq = H
	ar = I
	as = p
	at = r
	au = J
b:
	mD = m.G1
	if mD == 0 {
		goto aD
	}
	h9 = av
aE:
	dZ = T
	d0 = U
	d1 = V
	cW = Q
	d2 = h9
	d3 = W
	d4 = X
	d5 = R
	d6 = S
	d7 = Y
	d8 = Z
	d9 = aa
	ea = ab
	eb = ac
	ec = ad
	ed = ae
	ee = af
	ef = ag
	eg = ah
	eh = ai
	ei = aj
	ej = ak
	ek = al
	el = am
	em = an
	en = ao
	eo = ap
	ep = aq
	eq = ar
	er = as
	es = at
	et = au
k:
	mF = m.G1
	if mF != 0 {
		goto aF
	}
	ia = cW
aG:
	bm = dZ
	bn = d0
	bo = d1
	bp = cW
	bq = d2
	br = d3
	bs = d4
	bt = ia
	bu = d6
	bv = d7
	bw = d8
	bx = d9
	by = ea
	bz = eb
	bA = ec
	bB = ed
	bC = ee
	bD = ef
	bE = eg
	bF = eh
	bG = ei
	bH = ej
	bI = ek
	bJ = el
	bK = em
	bL = en
	bM = eo
	bN = ep
	bO = eq
	bP = er
	bQ = es
	bR = et
f:
	mG = m.G1
	if mG == 0 {
		goto aH
	}
	eu = bm
	ev = bn
	ew = bo
	aU = bp
	ib = bq
	ex = br
	ey = bs
	aV = bt
	aW = bu
	ez = bv
	eA = bw
	eB = bx
	eC = by
	eD = bz
	eE = bA
	eF = bB
	eG = bC
	eH = bD
	eI = bE
	eJ = bF
	eK = bG
	eL = bH
	eM = bI
	eN = bJ
	eO = bK
	eP = bL
	eQ = bM
	eR = bN
	eS = bO
	eT = bP
	eU = bQ
	eV = bR
aI:
	mH = m.G1
	if mH == 0 {
		goto aJ
	}
	id = ib
aK:
	ie = eu
	ig = ev
	ih = ew
	eW = aU
	ii = id
	ij = ex
	ik = ey
	il = aV
	im = aW
	in = ez
	io = eA
	ip = eB
	iq = eC
	ir = eD
	is = eE
	it = eF
	iu = eG
	iv = eH
	iw = eI
	ix = eJ
	iy = eK
	iz = eL
	iA = eM
	iB = eN
	iC = eO
	iD = eP
	iE = eQ
	iF = eR
	iG = eS
	iH = eT
	iI = eU
	iJ = eV
aL:
	mJ = m.G1
	if mJ != 0 {
		goto aM
	}
	iK = eW
aN:
	eX = ie
	eY = ig
	eZ = ih
	e0 = eW
	e1 = ii
	e2 = ij
	e3 = ik
	e4 = iK
	e5 = im
	e6 = in
	e7 = io
	e8 = ip
	cX = iq
	e9 = ir
	fa = is
	fb = it
	fc = iu
	fd = iv
	fe = iw
	ff = ix
	fg = iy
	fh = iz
	fi = iA
	fj = iB
	fk = iC
	fl = iD
	fm = iE
	fn = iF
	fo = iG
	fp = iH
	fq = iI
	fr = iJ
l:
	mK = m.G1
	if mK != 0 {
		goto aO
	}
	iL = cX + 1
aP:
	iM = eX
	iN = eY
	iO = eZ
	fs = e0
	iP = e1
	iQ = e2
	iR = e3
	iS = e4
	iT = e5
	iU = e6
	iV = e7
	ft = e8
	iW = iL
	iX = e9
	iY = fa
	iZ = fb
	i0 = fc
	i1 = fd
	i2 = fe
	i3 = ff
	i4 = fg
	i5 = fh
	i6 = fi
	i7 = fj
	i8 = fk
	i9 = fl
	ja = fm
	jb = fn
	jc = fo
	jd = fp
	je = fq
	jf = fr
aQ:
	mL = m.G1
	if mL != 0 {
		goto aR
	}
	jg = fs + ft
aS:
	bS = iM
	bT = iN
	bU = iO
	cY = fs
	bV = iP
	bW = iQ
	bX = iR
	aX = iS
	aY = jg
	bY = iU
	bZ = iV
	aZ = ft
	a0 = iW
	b0 = iX
	b1 = iY
	b2 = iZ
	b3 = i0
	a1 = i1
	a2 = i2
	b4 = i3
	b5 = i4
	b6 = i5
	b7 = i6
	b8 = i7
	a3 = i8
	a4 = i9
	aH = ja
	aI = jb
	aJ = jc
	b9 = jd
	ca = je
	cb = jf
g:
	mM = m.G1
	if mM == 0 {
		goto aT
	}
	jh = bY
aU:
	mN = m.G1
	if mN == 0 {
		goto aV
	}
aW:
	fv = bS
	fw = bT
	fx = bU
	ji = bV
	jj = bW
	jk = bX
	jl = aX
	jm = aY
	jn = jh
	fy = bZ
	jo = aZ
	jp = a0
	cc = b0
	jq = b1
	jr = b2
	fz = b3
	js = a1
	jt = a2
	ju = b4
	fA = b5
	jv = b6
	jw = b7
	jx = b8
	jy = a3
	jz = a4
	jA = aH
	jB = aI
	jC = aJ
	jD = b9
	jE = ca
	fB = cb
aX:
	mR = m.G1
	if mR == 0 {
		goto aY
	}
aZ:
	a5 = fv
	jF = fw
	a6 = fx
	ax = fy
	cd = cc
	fD = fz
	fE = fA
a0:
	mT = m.G1
	if mT == 0 {
		goto a1
	}
a2:
	m.StepsLeft = c
	return
p:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 124
	kx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(f)))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	kE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	kF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	kH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	kI = *(*int32)(unsafe.Add(a, uint32(f)+44))
	kJ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(f)+52))
	kL = *(*int32)(unsafe.Add(a, uint32(f)+56))
	kM = *(*int32)(unsafe.Add(a, uint32(f)+60))
	kN = *(*int32)(unsafe.Add(a, uint32(f)+64))
	kO = *(*int32)(unsafe.Add(a, uint32(f)+68))
	kP = *(*int32)(unsafe.Add(a, uint32(f)+72))
	kQ = *(*int32)(unsafe.Add(a, uint32(f)+76))
	kR = *(*int32)(unsafe.Add(a, uint32(f)+80))
	kS = *(*int32)(unsafe.Add(a, uint32(f)+84))
	kT = *(*int32)(unsafe.Add(a, uint32(f)+88))
	kU = *(*int32)(unsafe.Add(a, uint32(f)+92))
	kV = *(*int32)(unsafe.Add(a, uint32(f)+96))
	kW = *(*int32)(unsafe.Add(a, uint32(f)+100))
	kX = *(*int32)(unsafe.Add(a, uint32(f)+104))
	kY = *(*int32)(unsafe.Add(a, uint32(f)+108))
	kZ = *(*int32)(unsafe.Add(a, uint32(f)+112))
	k0 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	k1 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	k2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = ky
	c0 = k2
	aw = kz
	fP = kA
	fQ = kB
	fR = kC
	fS = kD
	fT = kE
	fU = kG
	c1 = kF
	fV = kH
	fW = kI
	fX = kJ
	fY = kK
	fZ = kL
	f0 = kM
	f1 = kN
	f2 = kO
	f3 = kP
	f4 = kQ
	f5 = kR
	f6 = kS
	f7 = kT
	f8 = kU
	f9 = kV
	ga = kW
	gb = kX
	gc = kY
	gd = kZ
	ge = k1
	gf = k0
	goto q
c:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = ci
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cg
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ch
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = r
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 124
	m.StepsLeft = c
	return
r:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	gg = k9
	goto s
t:
	lb = m.G0
	gh = lb - 16
	m.G0 = gh
	aK = *(*int32)(unsafe.Add(a, uint32(aw)))
	gi = aK + 28
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	ld = lc & 254
	*(*uint8)(unsafe.Add(a, uint32(gi))) = uint8(ld)
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	*(*int32)(unsafe.Add(a, uint32(aw+24))) = aL
	gj = 20
	*(*uint16)(unsafe.Add(a, uint32(aK+gj))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(aw+gj))) = aL
	gk = aK + 316
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(aK+18))))
	gm = 31
	c2 = int32(uint32(gl+gm) >> 5)
	gn = gl & gm
	gp = base.B2i32(gn == aL)
	if gp == aL {
		goto a3
	}
	gr = gp
	gs = c1
a4:
	c4 = base.B2i32(c2 == 0)
	gt = gr
	gu = gs
	aM = aK
	cj = c2
	ck = gk
	c5 = gh
	goto u
a3:
	c3 = gk + c2<<2 - 4
	gq = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = int32(int64(gq) | int64(int32(-1)<<(uint(gn)%32)))
	gr = gq
	gs = c3
	goto a4
v:
	if c4 != 0 {
		a5 = a8
		jF = c0
		a6 = aw
		ax = aM
		cd = cj
		fD = ck
		fE = c5
		goto a0
	}
	gv = int32(*(*int16)(unsafe.Add(a, uint32(aM+16))))
	lf = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	a9 = aM + 2108
	gw = cj
	cl = ck
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gx = cl - 256
	lg = *(*int32)(unsafe.Add(a, uint32(gx)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	gy = cm & lg
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy
	lh = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cm & lh
	gz = 4
	c6 = a9 + gz
	li = *(*int32)(unsafe.Add(a, uint32(c6)))
	gA = cm & li
	*(*int32)(unsafe.Add(a, uint32(c6))) = gA
	gB = a9 + 8
	gC = cl + gz
	c7 = gw - 1
	if c7 != 0 {
		a9 = gB
		gw = c7
		cl = gC
		goto a5
	}
	gD = gB
	gE = c7
	gF = gv
	gG = gy
	gH = gA
	gI = c6
	gJ = gC
	gK = cm
	gL = 0
	gM = lf
	gN = a8 + 1336
	gO = a8 + 552
	gP = aw + 20
	gQ = aw + 24
	gR = aw + 8
	gS = aw + 12
	gT = aw + 4
	gU = aw + 18
	gV = aw + 17
	gW = gv << 5
	goto w
y:
	gZ = *(*int32)(unsafe.Add(a, uint32(cp+co<<2)))
	dw = gZ
	ct = base.B2i32(gZ == -1)
	goto z
A:
	if ct != 0 {
		fv = c8
		fw = c9
		fx = cn
		ji = ct
		jj = da
		jk = db
		jl = dc
		jm = dd
		jn = de
		fy = df
		jo = dg
		jp = dh
		cc = di
		jq = dj
		jr = co
		fz = cp
		js = dk
		jt = dl
		ju = dm
		fA = dn
		jv = cq
		jw = do
		jx = dp
		jy = cr
		jz = cs
		jA = dq
		jB = dr
		jC = ds
		jD = dt
		jE = du
		fB = dv
		goto aX
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cr)))
	lm = *(*int32)(unsafe.Add(a, uint32(cs)))
	ln = *(*int32)(unsafe.Add(a, uint32(cn)))
	lo = int32(*(*int16)(unsafe.Add(a, uint32(ln+16))))
	dx = 0
	g0 = cq
	g1 = ll
	g2 = lm
	g3 = dw ^ -1
	g4 = lo
	g5 = dx
	g6 = dx
	g7 = dx
	goto B
D:
	cu = g8
	goto E
F:
	if cu != 0 {
		bS = k
		bT = s
		bU = t
		cY = b
		bV = cu
		bW = dy
		bX = dz
		aX = d
		aY = e
		bY = q
		bZ = u
		aZ = v
		a0 = w
		b0 = x
		b1 = h
		b2 = y
		b3 = z
		a1 = A
		a2 = B
		b4 = i
		b5 = C
		b6 = D
		b7 = l
		b8 = n
		a3 = E
		a4 = F
		aH = G
		aI = H
		aJ = I
		b9 = p
		ca = r
		cb = J
		goto g
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ha = g9 & 31
	P = ha
	o = g9
	aE = ha - 29
	goto G
H:
	switch aE {
	case 0:
		bS = k
		bT = s
		bU = t
		cY = b
		bV = P
		bW = o
		bX = aE
		aX = d
		aY = e
		bY = q
		bZ = u
		aZ = v
		a0 = w
		b0 = x
		b1 = h
		b2 = y
		b3 = z
		a1 = A
		a2 = B
		b4 = i
		b5 = C
		b6 = D
		b7 = l
		b8 = n
		a3 = E
		a4 = F
		aH = G
		aI = H
		aJ = I
		b9 = p
		ca = r
		cb = J
		goto g
	case 1:
		goto a6
	default:
	}
	lu = base.B2i32(P == 0)
	if P == 0 {
		eu = k
		ev = s
		ew = t
		aU = b
		ib = P
		ex = o
		ey = lu
		aV = d
		aW = e
		ez = q
		eA = u
		eB = v
		eC = w
		eD = x
		eE = h
		eF = y
		eG = z
		eH = A
		eI = B
		eJ = i
		eK = C
		eL = D
		eM = l
		eN = n
		eO = E
		eP = F
		eQ = G
		eR = H
		eS = I
		eT = p
		eU = r
		eV = J
		goto aI
	}
	cv = o & 128
	goto I
a6:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(k+17))))
	hb = ls & 1
	if hb != 0 {
		dR = hb
		dS = o
		dT = aE
		dU = h
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	lt = base.B2i32(b == e)
	if b == e {
		eX = k
		eY = s
		eZ = t
		e0 = b
		e1 = lt
		e2 = o
		e3 = aE
		e4 = d
		e5 = e
		e6 = q
		e7 = u
		e8 = v
		cX = w
		e9 = x
		fa = h
		fb = y
		fc = z
		fd = A
		fe = B
		ff = i
		fg = C
		fh = D
		fi = l
		fj = n
		fk = E
		fl = F
		fm = G
		fn = H
		fo = I
		fp = p
		fq = r
		fr = J
		goto l
	}
	if d != 0 {
		goto a7
	}
a8:
	hc = b + 8
	*(*int32)(unsafe.Add(a, uint32(hc))) = d
	ie = k
	ig = s
	ih = t
	eW = b
	ii = hc
	ij = o
	ik = aE
	il = d
	im = e
	in = q
	io = u
	ip = v
	iq = w
	ir = x
	is = h
	it = y
	iu = z
	iv = A
	iw = B
	ix = i
	iy = C
	iz = D
	iA = l
	iB = n
	iC = E
	iD = F
	iE = G
	iF = H
	iG = I
	iH = p
	iI = r
	iJ = J
	goto aL
a7:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	goto a8
J:
	if cv != 0 {
		aN = o
		aO = cv
		goto e
	}
	if P == 26 {
		goto a9
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dB&67633151 != 0 {
		goto ba
	}
bb:
	hk = 1
	ay = P - hk
	switch ay - hk {
	case 0, 1, 4, 9, 18, 26:
		aN = o
		aO = ay
	default:
		T = k
		U = s
		V = t
		Q = b
		av = P
		W = o
		X = ay
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	case 3:
		hv = P
		aP = o
		cA = ay
		cB = h
		goto O
	case 5:
		hx = P
		bd = o
		cC = ay
		cD = h
		goto Q
	case 6:
		hy = P
		aQ = o
		cE = ay
		cF = h
		goto S
	case 7:
		hB = P
		bf = o
		cI = ay
		cJ = h
		goto W
	case 8:
		hA = P
		be = o
		cG = ay
		cH = h
		goto U
	case 10:
		goto bc
	case 11:
		hG = P
		aR = o
		bg = ay
		bh = h
		goto aa
	case 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25:
		hC = P
		hD = o
		hE = ay
		hF = h
		goto Y
	}
e:
	ly = base.B2i32(P != 12)
	if P != 12 {
		O = ly
		K = aN
		L = aO
		N = h
		goto a
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	lz = base.B2i32(hn&1 == 0)
	if hn&1 == 0 {
		O = lz
		K = aN
		L = aO
		N = h
		goto a
	}
	aB = b + 16
	cz = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cz & -2
	lA = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if 4294967293 < uint32(lA-1) {
		O = cz
		K = aC
		L = aB
		N = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aC+60)))
	if aG&4 != 0 {
		O = cz
		K = aC
		L = aB
		N = aG
		goto a
	}
	ho = b + 20
	if cz&1 == 0 {
		goto bd
	}
	dE = ho
be:
	lC = base.B2i32(aG&1 == 0)
	if aG&1 == 0 {
		O = lC
		K = aC
		L = aB
		N = aG
		goto a
	}
	lD = base.B2i32(dE == 0)
	if dE == 0 {
		O = lD
		K = aC
		L = aB
		N = aG
		goto a
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(k+17))))
	if lE&16 != 0 {
		goto bf
	}
	hq = aC
bg:
	hr = b + 20
	lJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	dF = hr
	ba = hq
	dG = aB
	bb = lJ
	goto K
a9:
	dA = 0
	aF = base.B2i32(b&3 == dA) & base.B2i32(b != dA)
	if aF == dA {
		goto bh
	}
	he = o & 131072
	if he != 0 {
		O = aF
		K = o
		L = he
		N = h
		goto a
	}
bi:
	az = int32(uint32(o)>>12) & 31
	switch az - 1 {
	case 0, 1, 2, 3, 4, 8, 10, 11, 15:
		T = k
		U = s
		V = t
		Q = b
		av = aF
		W = o
		X = az
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	default:
		O = aF
		K = o
		L = az
		N = h
		goto a
	case 7:
		goto bj
	case 12:
		goto bk
	case 13:
		h3 = aF
		bl = o
		dP = az
		dQ = h
		goto am
	}
bh:
	hd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	lw = base.B2i32(hd&67633151 == 0)
	if hd&67633151 == 0 {
		goto bi
	}
	O = aF
	K = o
	L = lw
	N = h
	goto a
bk:
	cw = base.B2i32(o&127002 != 53274)
	hh = cw | (aF ^ 1)
	if hh != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hh
		W = cw
		X = az
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	hj = base.B2i32(hi&4 == 0)
	if hi&4 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hj
		W = cw
		X = az
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	O = hj
	K = cw
	L = az
	N = h
	goto a
bj:
	hf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hg = base.B2i32(hf == 0)
	if hf == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hg
		W = o
		X = az
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	O = hg
	K = o
	L = az
	N = h
	goto a
ba:
	cx = 1610612736
	lx = base.B2i32(dB&cx == cx)
	if dB&cx == cx {
		aN = o
		aO = lx
		goto e
	}
	goto bb
bc:
	cy = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dC = base.B2i32(cy&1 == 0)
	if cy&1 == 0 {
		aN = cy
		aO = dC
		goto e
	}
	dD = -2
	hl = *(*int32)(unsafe.Add(a, uint32(cy&dD+8)))
	hm = base.B2i32(uint32(dD) <= uint32(hl-1))
	if uint32(dD) <= uint32(hl-1) {
		T = k
		U = s
		V = t
		Q = b
		av = P
		W = hm
		X = dC
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	aN = hm
	aO = dC
	goto e
bd:
	lB = *(*int32)(unsafe.Add(a, uint32(ho)))
	dE = lB
	goto be
bf:
	lF = *(*int32)(unsafe.Add(a, _consts[19]))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+24)))
	hp = *(*int32)(unsafe.Add(a, uint32(lG+12)))
	lH = base.B2i32(hp == b)
	if hp == b {
		O = lH
		K = aC
		L = aB
		N = aG
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aB)))
	hq = lI & -2
	goto bg
L:
	m.StepsLeft = c - 1
	Fn4481(m, b)
	a = m.M
	c = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		ce = dF
		cf = ba
		cg = dG
		ch = bb
		ci = 0
		goto c
	}
	goto M
N:
	lN = *(*int32)(unsafe.Add(a, _consts[28]))
	ht = lN + 116
	lO = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = lO + 1
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lP != 0 {
		goto m
	}
	if uint32(hu) < 32768 {
		goto m
	}
	lQ = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(lQ)
m:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	lR = base.B2i32(bc == 0)
	if bc == 0 {
		hI = lR
		dL = ba
		hJ = bc
		dM = bb
		goto ac
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cM = ba
	aA = bc
	cN = bb
	bj = lS
	goto ak
P:
	hw = base.B2i32(aP&536879104 == 0)
	if aP&536879104 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hw
		W = aP
		X = cA
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cB
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	O = hw
	K = aP
	L = cA
	N = cB
	goto a
R:
	dH = bd & 8192
	if dH != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = dH
		W = bd
		X = cC
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cD
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	O = dH
	K = bd
	L = cC
	N = cD
	goto a
T:
	hz = base.B2i32(aQ&32768 == 0)
	if aQ&32768 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hz
		W = aQ
		X = cE
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cF
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	O = hz
	K = aQ
	L = cE
	N = cF
	goto a
V:
	dI = be & 16384
	if dI != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = dI
		W = be
		X = cG
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cH
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	O = dI
	K = be
	L = cG
	N = cH
	goto a
X:
	dJ = bf & 1040384
	if dJ != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = dJ
		W = bf
		X = cI
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cJ
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	O = dJ
	K = bf
	L = cI
	N = cJ
	goto a
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	hH = aR & 8192
	if hH != 0 {
		O = hH
		K = aR
		L = bg
		N = bh
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dK != 0 {
		O = dK
		K = aR
		L = bg
		N = bh
		goto a
	}
	T = k
	U = s
	V = t
	Q = b
	av = dK
	W = aR
	X = bg
	R = d
	S = e
	Y = q
	Z = u
	aa = v
	ab = w
	ac = x
	ad = bh
	ae = y
	af = z
	ag = A
	ah = B
	ai = i
	aj = C
	ak = D
	al = l
	am = n
	an = E
	ao = F
	ap = G
	aq = H
	ar = I
	as = p
	at = r
	au = J
	goto b
ad:
	hO = hJ
	hP = hI
	goto aj
af:
	m.StepsLeft = c - 1
	cL = Fn9842(m, 268)
	a = m.M
	c = m.StepsLeft
	l9 = base.B2i32(cL == 0)
	if cL == 0 {
		dV = l9
		dW = dL
		dX = cL
		dY = dM
		goto ay
	}
	bi = cL
	goto ai
ag:
	hL = l6
	goto ah
al:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(cM+60))))
	if mb&2 != 0 {
		goto bl
	}
bm:
	hR = bj + 1
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = hR
	hS = aA + bj<<3
	*(*int32)(unsafe.Add(a, uint32(hS+16))) = cN
	hT = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	*(*int32)(unsafe.Add(a, uint32(hS+12))) = hT
	if hR == 32 {
		goto bn
	}
	dN = hT
	cO = cN
bo:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if mg&128 != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	mm = base.B2i32(b == e)
	if b == e {
		bm = k
		bn = s
		bo = t
		bp = b
		bq = mm
		br = dN
		bs = aA
		bt = d
		bu = e
		bv = q
		bw = u
		bx = v
		by = w
		bz = x
		bA = cO
		bB = y
		bC = z
		bD = A
		bE = B
		bF = i
		bG = C
		bH = D
		bI = l
		bJ = n
		bK = E
		bL = F
		bM = G
		bN = H
		bO = I
		bP = p
		bQ = r
		bR = J
		goto f
	}
	if d != 0 {
		goto bq
	}
br:
	h2 = b + 8
	*(*int32)(unsafe.Add(a, uint32(h2))) = d
	dZ = k
	d0 = s
	d1 = t
	cW = b
	d2 = h2
	d3 = dN
	d4 = aA
	d5 = d
	d6 = e
	d7 = q
	d8 = u
	d9 = v
	ea = w
	eb = x
	ec = cO
	ed = y
	ee = z
	ef = A
	eg = B
	eh = i
	ei = C
	ej = D
	ek = l
	el = n
	em = E
	en = F
	eo = G
	ep = H
	eq = I
	er = p
	es = r
	et = J
	goto k
bl:
	hQ = aA + 8
	mc = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = int32(int64(mc) | int64(int32(1)<<(uint(bj)%32)))
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	md = *(*int32)(unsafe.Add(a, _consts[29]))
	bk = md
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bk
	me = *(*int32)(unsafe.Add(a, _consts[28]))
	hU = me + 120
	aT = *(*int32)(unsafe.Add(a, uint32(hU)))
	if aT == bk {
		goto bt
	}
	hV = aT
bu:
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	mf = base.B2i32(bk != aT)
	if bk != aT {
		bk = aT
		goto bs
	}
	dN = aT
	cO = mf
	goto bo
bt:
	hV = aA
	goto bu
bp:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	mh = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = mh
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	mi = base.B2i32(cQ == cP)
	if cQ == cP {
		goto bw
	}
	hW = cQ
bx:
	*(*int32)(unsafe.Add(a, uint32(n))) = hW
	if mi == 0 {
		cP = cQ
		goto bv
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	hY = hX + 22
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
	hZ = 1
	h0 = mj + hZ
	*(*uint16)(unsafe.Add(a, uint32(hY))) = uint16(h0)
	mk = *(*int32)(unsafe.Add(a, uint32(hX+32)))
	dO = mk + 24
	ml = *(*int32)(unsafe.Add(a, uint32(dO)))
	h1 = ml + hZ
	*(*int32)(unsafe.Add(a, uint32(dO))) = h1
	cS = dO
	cT = h1
	cU = h0
	cV = cO
	goto j
bw:
	hW = b
	goto bx
bq:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	goto br
an:
	h4 = base.B2i32(bl&262144 == 0)
	if bl&262144 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = h4
		W = bl
		X = dP
		R = d
		S = e
		Y = q
		Z = u
		aa = v
		ab = w
		ac = x
		ad = dQ
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = r
		au = J
		goto b
	}
	h5 = h4
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn4481(m, b)
	a = m.M
	c = m.StepsLeft
	h6 = 1
	mp = m.G1
	if mp == h6 {
		ce = O
		cf = K
		cg = L
		ch = N
		ci = h6
		goto c
	}
	goto aq
ar:
	m.StepsLeft = c - 1
	mr = Fn4482(m, k, b)
	a = m.M
	c = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		ce = O
		cf = K
		cg = L
		ch = N
		ci = 2
		goto c
	}
	cR = mr
	goto as
at:
	mu = base.B2i32(cR == 0)
	if cR == 0 {
		cS = mu
		cT = K
		cU = L
		cV = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	mv = base.B2i32(b == e)
	if b == e {
		bm = k
		bn = s
		bo = t
		bp = b
		bq = mv
		br = K
		bs = L
		bt = d
		bu = e
		bv = q
		bw = u
		bx = v
		by = w
		bz = x
		bA = N
		bB = y
		bC = z
		bD = A
		bE = B
		bF = i
		bG = C
		bH = D
		bI = l
		bJ = n
		bK = E
		bL = F
		bM = G
		bN = H
		bO = I
		bP = p
		bQ = r
		bR = J
		goto f
	}
	if d != 0 {
		goto by
	}
bz:
	h7 = b + 8
	*(*int32)(unsafe.Add(a, uint32(h7))) = d
	dZ = k
	d0 = s
	d1 = t
	cW = b
	d2 = h7
	d3 = K
	d4 = L
	d5 = d
	d6 = e
	d7 = q
	d8 = u
	d9 = v
	ea = w
	eb = x
	ec = N
	ed = y
	ee = z
	ef = A
	eg = B
	eh = i
	ei = C
	ej = D
	ek = l
	el = n
	em = E
	en = F
	eo = G
	ep = H
	eq = I
	er = p
	es = r
	et = J
	goto k
by:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	goto bz
av:
	m.StepsLeft = c - 1
	Fn4007(m, 16902112, 0)
	a = m.M
	c = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		ce = dR
		cf = dS
		cg = dT
		ch = dU
		ci = 3
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = c - 1
	Fn4446(m)
	a = m.M
	c = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		ce = dV
		cf = dW
		cg = dX
		ch = dY
		ci = 4
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bS = k
	bT = s
	bU = t
	cY = b
	bV = cS
	bW = cT
	bX = cU
	aX = d
	aY = e
	bY = q
	bZ = u
	aZ = v
	a0 = w
	b0 = x
	b1 = cV
	b2 = y
	b3 = z
	a1 = A
	a2 = B + 1
	b4 = i
	b5 = C
	b6 = D
	b7 = l
	b8 = n
	a3 = E
	a4 = F
	aH = G
	aI = H
	aJ = I
	b9 = p
	ca = r
	cb = J
	goto g
aD:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	mE = base.B2i32(Q == S)
	if Q == S {
		bm = T
		bn = U
		bo = V
		bp = Q
		bq = mE
		br = W
		bs = X
		bt = R
		bu = S
		bv = Y
		bw = Z
		bx = aa
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		bF = ai
		bG = aj
		bH = ak
		bI = al
		bJ = am
		bK = an
		bL = ao
		bM = ap
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		goto f
	}
	if R != 0 {
		goto bA
	}
bB:
	h8 = Q + 8
	*(*int32)(unsafe.Add(a, uint32(h8))) = R
	h9 = h8
	goto aE
bA:
	*(*int32)(unsafe.Add(a, uint32(R+4))) = S
	goto bB
aF:
	ia = d5
	goto aG
aH:
	iM = bm
	iN = bn
	iO = bo
	fs = bp
	iP = bq
	iQ = br
	iR = bs
	iS = bt
	iT = bu
	iU = bv
	iV = bw
	ft = bx
	iW = by
	iX = bz
	iY = bA
	iZ = bB
	i0 = bC
	i1 = bD + 1
	i2 = bE
	i3 = bF
	i4 = bG
	i5 = bH
	i6 = bI
	i7 = bJ
	i8 = bK
	i9 = bL
	ja = bM
	jb = bN
	jc = bO
	jd = bP
	je = bQ
	jf = bR
	goto aQ
aJ:
	mI = base.B2i32(aU == aW)
	if aU == aW {
		eX = eu
		eY = ev
		eZ = ew
		e0 = aU
		e1 = mI
		e2 = ex
		e3 = ey
		e4 = aV
		e5 = aW
		e6 = ez
		e7 = eA
		e8 = eB
		cX = eC
		e9 = eD
		fa = eE
		fb = eF
		fc = eG
		fd = eH
		fe = eI
		ff = eJ
		fg = eK
		fh = eL
		fi = eM
		fj = eN
		fk = eO
		fl = eP
		fm = eQ
		fn = eR
		fo = eS
		fp = eT
		fq = eU
		fr = eV
		goto l
	}
	if aV != 0 {
		goto bC
	}
bD:
	ic = aU + 8
	*(*int32)(unsafe.Add(a, uint32(ic))) = aV
	id = ic
	goto aK
bC:
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = aW
	goto bD
aM:
	iK = il
	goto aN
aO:
	iL = cX
	goto aP
aR:
	jg = iT
	goto aS
aT:
	fu = int32(uint32(bY) >> 1)
	if fu != 0 {
		k = bS
		s = bT
		t = bU
		b = cY + aZ
		g8 = bV
		dy = bW
		dz = bX
		d = aX
		e = aY
		q = fu
		u = bZ
		v = aZ
		w = a0
		x = b0
		h = b1
		y = b2
		z = b3
		A = a1
		B = a2
		i = b4
		C = b5
		D = b6
		l = b7
		n = b8
		E = a3
		F = a4
		G = aH
		H = aI
		I = aJ
		p = b9
		r = ca
		J = cb
		goto C
	}
	jh = fu
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(a4))) = aY
	*(*int32)(unsafe.Add(a, uint32(a3))) = aX
	mO = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = a1 + mO
	mP = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = a0 + mP
	mQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a2 + mQ
	goto aW
aY:
	fC = jr + 1
	mS = base.B2i32(fC != cc)
	if fC != cc {
		c8 = fv
		c9 = fw
		cn = fx
		gX = mS
		gY = ji
		da = jj
		db = jk
		dc = jl
		dd = jm
		de = jn
		df = fy
		dg = jo
		dh = jp
		di = cc
		dj = jq
		co = fC
		cp = fz
		dk = js
		dl = jt
		dm = ju
		dn = fA
		cq = jv + fB
		do = jw
		dp = jx
		cr = jy
		cs = jz
		dq = jA
		dr = jB
		ds = jC
		dt = jD
		du = jE
		dv = fB
		goto x
	}
	goto aZ
a1:
	jG = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	if jG != 0 {
		goto bE
	}
bF:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ax+28))))
	if jH&24 == 0 {
		goto h
	}
	if cd != 0 {
		goto bG
	}
	fK = jH & 239
n:
	m3 = fK & 247
	*(*uint8)(unsafe.Add(a, uint32(ax+28))) = uint8(m3)
h:
	m4 = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(jF+68)))
	if m5 == 0 {
		goto bH
	}
bI:
	j6 = 20
	j7 = ax + j6
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(j7))))
	j8 = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	m7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	m8 = m6 + (j8 + m7)
	*(*uint16)(unsafe.Add(a, uint32(j7))) = uint16(m8)
	m9 = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	j9 = m9 + j6
	na = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = j8 + na
	nb = *(*int32)(unsafe.Add(a, uint32(a5+552)))
	if nb == 0 {
		goto d
	}
	nc = *(*int32)(unsafe.Add(a, uint32(a5+476)))
	if nc != 0 {
		goto d
	}
	ka = *(*int32)(unsafe.Add(a, uint32(a5+1332)))
	kb = *(*int32)(unsafe.Add(a, _consts[18]))
	if kb == 0 {
		goto bJ
	}
	ke = kb
bK:
	nd = *(*int32)(unsafe.Add(a, uint32(ke+328)))
	if nd == a5 {
		goto o
	}
i:
	ne = *(*int32)(unsafe.Add(a, _consts[21]))
	kf = ne + 8
	kg = kf
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(kg)))
	if kf == cZ {
		goto o
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cZ+60)))
	if nf != a5 {
		kg = cZ
		goto bL
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cZ-268)))
	fM = *(*int32)(unsafe.Add(a, uint32(ng+20)))
	kh = fM + 244
	nh = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = int32(int64(nh) | int64(int32(1)<<(uint(ka)%32)))
	ki = *(*int32)(unsafe.Add(a, uint32(fM+228)))
	if ki == 0 {
		goto bM
	}
	kl = ki
bN:
	km = kl + 16
	ni = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ni | 4
d:
	m.G0 = fE + 16
	goto a2
bE:
	mU = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	*(*int32)(unsafe.Add(a, uint32(jG+4))) = mU
	goto bF
bO:
	if fJ != 0 {
		goto h
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+28))))
	fK = m2
	goto n
bG:
	a7 = 0
	if cd != 1 {
		goto bP
	}
	jV = a7
	jW = a7
	jX = a7
bQ:
	fI = jV << 2
	jY = fI + (ax + 1340)
	mZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(fI+fD)))
	j0 = mZ & jZ
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0
	j1 = ax + 1596 + fI
	m0 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = m0 & jZ
	*(*int32)(unsafe.Add(a, uint32(j1))) = j2
	fJ = j2 | jW
	j3 = j0 | jX
bR:
	if j3 != 0 {
		goto bO
	}
	j4 = ax + 28
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = m1 & -17
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(j5)
	if fJ == 0 {
		fK = j5
		goto n
	}
	goto h
bP:
	aD = ax
	jI = a7
	jJ = a7
	jK = a7
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jL = aD + 1340
	mV = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(aD+316)))
	jN = jM & mV
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN
	jO = aD + 1596
	mW = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = jM & mW
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP
	jQ = aD + 1344
	mX = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(aD+320)))
	jS = jR & mX
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS
	jT = aD + 1600
	mY = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = jR & mY
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	fF = jU | (jP | jJ)
	fG = jS | (jN | jK)
	fH = jI + 2
	if cd&4094 != fH {
		aD = aD + 8
		jI = fH
		jJ = fF
		jK = fG
		goto bS
	}
	if cd&1 == 0 {
		fJ = fF
		j3 = fG
		goto bR
	}
	jV = fH
	jW = fF
	jX = fG
	goto bQ
bH:
	base.MemoryCopy(m, fD, ax+572, int32(256))
	goto bI
o:
	nj = m.G0
	fN = nj - 16
	m.G0 = fN
	nk = 18732228
	nl = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = int32(int64(nl) | int64(int32(1)<<(uint(ka)%32)))
	kn = *(*int32)(unsafe.Add(a, _consts[21]))
	fO = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = fO
	if fO != 0 {
		goto bT
	}
	nm = *(*int32)(unsafe.Add(a, uint32(kn+32)))
	ko = *(*int32)(unsafe.Add(a, uint32(nm+228)))
	if ko != 0 {
		goto bU
	}
	nn = *(*int32)(unsafe.Add(a, uint32(kn+36)))
	no = *(*int32)(unsafe.Add(a, uint32(nn+24)))
	kp = no
bV:
	kq = kp
bW:
	kr = 16
	ks = kq + kr
	np = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = np | 4
	m.G0 = fN + kr
	goto d
bJ:
	fL = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = fL
	if fL == 0 {
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(fL+28)))
	if kc == 0 {
		goto i
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc+12)))
	if kd == 0 {
		goto i
	}
	ke = kd
	goto bK
bM:
	kj = *(*int32)(unsafe.Add(a, uint32(fM+232)))
	if kj == 0 {
		goto d
	}
	kk = *(*int32)(unsafe.Add(a, uint32(kj+24)))
	if kk == 0 {
		goto d
	}
	kl = kk
	goto bN
bT:
	kq = fO
	goto bW
bU:
	kp = ko
	goto bV
}
func Fn5443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ff, fg, fh, fi, fj, C, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, c, A, z, Q, an, g, c0, c1 int32
	var c2, bK, c3, bL, bM, aS, ao, R, S, fB, fC, fD, fE, fF, fG, fH int32
	var h, fI, fJ, c4, c5, fK, fL, bN, aT, aU, bO, y, fM, c6, fN, fO int32
	var d, fP, bP, fQ, c7, c8, c9, bQ, da, fR, db, dc, fS, fT, dd, aV int32
	var bR, ap, bS, Z, fU, fV, de, fW, e, fX, fY, df, dg, dh, bT, di int32
	var fZ, f0, bU, dj, f1, f2, dk, aW, bV, bW, f3, f4, f5, f, f6, f7 int32
	var dl, dm, dn, do, f8, f9, dp, ga, aq, ar, ac, af, gb, gc, gd, dq int32
	var ge, gf, gg, gh, gi, bX, gj, gk, gl, aX, bY, dr, gm, gn, gp, gq int32
	var gr, gs, gt, ds, gu, gv, bZ, gw, dt, du, gx, gy, dv, gz, gA, gB int32
	var gC, gD, gE, gF, b0, gG, gH, gI, dw, gJ, aY, gK, gL, gM, as, gN int32
	var gO, gP, aZ, gQ, gR, gS, ag, gT, ad, gU, dx, N, a0, b1, T, dy int32
	var gV, b2, b3, gW, dz, b4, at, b5, dA, dB, dC, dD, dE, b6, b7, b8 int32
	var gX, a1, gY, dF, a2, b9, a3, a4, gZ, a5, ca, dG, g0, dH, au, dI int32
	var g1, dJ, cb, g2, g3, ah, dK, g4, dL, g5, cc, g6, g7, dM, a6, a7 int32
	var a8, av, aw, a9, g8, g9, ha, B, hb, hc, ba, hd, cd, he, dN, ce int32
	var cf, dO, hf, ax, hg, hh, bb, hi, dP, dQ, hj, dR, hk, dS, hl, dT int32
	var hm, cg, dU, dV, bc, bd, ay, hn, dW, ho, ch, hp, hq, be, az, bf int32
	var hr, hs, ht, hu, dX, hv, dY, dZ, d0, hw, aa, aA, d1, J, bg, ai int32
	var O, hx, ci, bh, hy, d2, cj, ck, aB, aC, d3, d4, d5, d6, d7, cl int32
	var cm, bi, cn, hz, d8, co, bj, hA, d9, bk, cp, bl, bm, hB, bn, cq int32
	var ea, hC, eb, ec, hD, aD, aE, aF, aG, hE, bo, bp, cr, cs, ct, cu int32
	var hF, ed, hG, hH, bq, hI, ee, cv, ef, eg, eh, ei, br, ej, ek, aH int32
	var aI, E, hJ, el, em, bs, aJ, U, hK, en, hL, hM, hN, bt, bu, hO int32
	var eo, hP, hQ, aK, hR, ep, eq, cw, er, es, hS, et, eu, ev, ew, ex int32
	var cx, bv, cy, cz, cA, hT, hU, ey, cB, cC, aL, bw, hV, hW, hX, bx int32
	var V, hY, ez, hZ, h0, ab, h1, eA, cD, eB, by, bz, h2, h3, h4, bA int32
	var bB, h5, eC, h6, h7, aM, h8, cE, cF, eD, eE, eF, eG, eH, K, cG int32
	var eI, eJ, h9, cH, eK, eL, eM, bC, H, W, I, ia, ib, ic, F, id int32
	var cI, eN, ie, cJ, eO, ig, ih, eP, ii, cK, ij, ik, cL, eQ, il, eR int32
	var eS, im, cM, eT, in, cN, bD, cO, io, ip, iq, ir, is, it, iu, iv int32
	var bE, iw, ix, iy, iz, iA, iB, iC, iD, eU, eV, iE, iF, eW, iG, iH int32
	var iI, iJ, iK, iL, eX, iM, iN, iO, iP, iQ, eY, iR, P, iS, iT, cP int32
	var cQ, iU, iV, aN, aO, iW, iX, iY, bF, X, iZ, eZ, i0, cR, cS, i1 int32
	var i2, bG, i3, e0, e1, cT, aj, i4, i5, i6, e2, i7, e3, cU, i8, i9 int32
	var ja, L, jb, cV, e4, jc, cW, e5, jd, je, e6, jf, cX, jg, jh, aP int32
	var aQ, ji, jj, cY, jk, cZ, ae, ak, jl, jm, jn, jo, jp, jq, jr, js int32
	var bH, jt, ju, jv, jw, jx, jy, jz, jA, e7, e8, jB, jC, e9, jD, jE int32
	var jF, jG, jH, jI, fa, jJ, jK, jL, jM, jN, fb, jO, Y, jP, jQ, jR int32
	var al, am, aR, jS, jT, jU, bI, bJ, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var j4, j5, j6, j7, j8, j9, D, ka, kb, kc int32
	var fc, fd, fe int64
	_, _, _ = gZ, hB, j1
	G = 0
	ff = m.G1
	if ff == 2 {
		goto q
	}
	c = l0
	A = l1
	z = l2
	Q = l3
	an = l4
	g = l5
	c0 = G
	c1 = G
	c2 = G
	bK = G
	c3 = G
	bL = G
	bM = G
	aS = G
	ao = G
	R = G
	S = G
r:
	fB = m.G1
	if fB == 2 {
		goto s
	}
	h = G
t:
	fI = m.G1
	if fI == 0 {
		goto u
	}
	aT = c0
	aU = c1
	bO = c2
	y = c3
v:
	fM = m.G1
	c6 = 0
	if base.B2i32(fM == c6)|base.B2i32(h == c6) != 0 {
		goto w
	}
	d = bM
x:
	fP = m.G1
	if fP == 0 {
		goto y
	}
	aV = aT
	bR = aU
	ap = bO
	bS = bK
	Z = bL
z:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	e = aS
B:
	fX = m.G1
	if fX == 0 {
		goto C
	}
	aW = aV
	bV = bR
	bW = bS
D:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	f = ao
F:
	f6 = m.G1
	if f6 == 0 {
		goto G
	}
	aq = aW
	ar = bV
	ac = ap
	af = bW
H:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	aY = aq
L:
	gK = m.G1
	if gK == 0 {
		goto M
	}
	as = ar
N:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	aZ = aY
P:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
	ag = S
R:
	gT = m.G1
	if gT == 0 {
		goto S
	}
	a6 = aZ
	a7 = as
	a8 = ac
	av = af
	aw = Z
	a9 = R
T:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(h == 7) != 0 {
		goto U
	}
	B = a9
V:
	hb = m.G1
	if hb == 0 {
		goto W
	}
	bc = a6
	bd = a7
	ay = a8
X:
	hn = m.G1
	if hn == 0 {
		goto Y
	}
	be = bd
	az = av
	bf = aw
Z:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 8) != 0 {
		goto aa
	}
ab:
	ht = m.G1
	if ht == 0 {
		goto ac
	}
	dY = be
	dZ = az
	d0 = bf
ad:
	hw = m.G1
	if hw == 0 {
		goto ae
	}
	bo = bc
	bp = dY
	cr = ay
	cs = dZ
	ct = d0
	cu = ag
af:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(h == 9) != 0 {
		goto ag
	}
	bq = bo
ah:
	hI = m.G1
	if hI == 0 {
		goto ai
	}
	eg = bp
	eh = cr
	ei = cs
aj:
	br = bq
	ej = eg
	ek = eh
	aH = ei
	aI = ct
	E = cu
ak:
	hJ = m.G1
	if hJ == 0 {
		goto al
	}
	bs = br
	aJ = ej
	U = ek
am:
	hK = m.G1
	if aJ != 0 {
		goto an
	}
	en = 1
ao:
	if en != 0 {
		goto ap
	}
	ey = A
	cB = bs
	cC = aJ
	aL = aH
	bw = aI
aq:
	hV = m.G1
	if hV == 0 {
		goto ar
	}
	bx = ey
	V = g
as:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 12) != 0 {
		goto at
	}
	ab = cB
au:
	h1 = m.G1
	if h1 == 0 {
		goto av
	}
	by = bx
	bz = cC
aw:
	h2 = m.G1
	if h2 == 0 {
		goto ax
	}
	bA = by
	bB = z
ay:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(h == 13) != 0 {
		goto az
	}
	aM = ab
aA:
	h8 = m.G1
	if h8 == 0 {
		goto aB
	}
	eE = bA
	eF = bz
	eG = U
aC:
	eH = eE
	K = bB
	cG = aM
	eI = eF
	eJ = eG
aD:
	h9 = m.G1
	if h9 == 0 {
		goto aE
	}
	bC = eH
	H = eI
	W = eJ
	I = bw
aF:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(h == 14) != 0 {
		goto aG
	}
	F = cG
aH:
	id = m.G1
	if id == 0 {
		goto aI
	}
	cL = bC
	eQ = aL
aJ:
	il = m.G1
	if il == 0 {
		goto aK
	}
	bD = cL
	cO = eQ
aL:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(h == 15) != 0 {
		goto aM
	}
	P = cO
aN:
	iS = m.G1
	if iS == 0 {
		goto aO
	}
	cQ = bD
aP:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(h == 16) != 0 {
		goto aQ
	}
aR:
	aN = cQ
	aO = P
b:
	iW = m.G1
	if iW == 0 {
		goto aS
	}
	bF = aN
	X = aO
aT:
	iZ = m.G1
	if iZ == 0 {
		goto aU
	}
	cS = bF
aV:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(h == 17) != 0 {
		goto aW
	}
aX:
	bG = cS
h:
	i3 = m.G1
	if i3 == 0 {
		goto aY
	}
	cT = bG
	aj = V
aZ:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(h == 18) != 0 {
		goto a0
	}
	e2 = cT
a1:
	i7 = m.G1
	if i7 == 0 {
		goto a2
	}
	cU = e2
a3:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(h == 19) != 0 {
		goto a4
	}
	L = F
a5:
	jb = m.G1
	if jb == 0 {
		goto a6
	}
	aP = cU
	aQ = W
a7:
	ji = m.G1
	if ji == 0 {
		goto a8
	}
	ae = aP
	ak = aj
a9:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(h == 20) != 0 {
		goto ba
	}
	Y = aQ
bb:
	jP = m.G1
	if jP == 0 {
		goto bc
	}
bd:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 21) != 0 {
		goto be
	}
bf:
	al = ae
	am = ak
	aR = Y
c:
	jS = m.G1
	if jS == 0 {
		goto bg
	}
	bI = c
	bJ = aR
bh:
	jV = m.G1
	if jV == 0 {
		goto bi
	}
bj:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 22) != 0 {
		goto bk
	}
d:
	jZ = m.G1
	if jZ == 0 {
		goto bl
	}
bm:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 23) != 0 {
		goto bn
	}
bo:
	j3 = m.G1
	if j3 == 0 {
		goto bp
	}
bq:
	m.StepsLeft = b
	return
q:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 68
	fj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(C)))
	fl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fq = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fr = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fs = *(*int32)(unsafe.Add(a, uint32(C)+36))
	ft = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fu = *(*int32)(unsafe.Add(a, uint32(C)+44))
	fv = *(*int32)(unsafe.Add(a, uint32(C)+48))
	fw = *(*int32)(unsafe.Add(a, uint32(C)+52))
	fx = *(*int32)(unsafe.Add(a, uint32(C)+56))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+60))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+64))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = fk
	A = fA
	z = fl
	Q = fm
	an = fn
	g = fo
	c0 = fp
	c1 = fq
	c2 = fr
	bK = fs
	c3 = ft
	bL = fu
	bM = fv
	aS = fw
	ao = fx
	R = fy
	S = fz
	goto r
a:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = x
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = w
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 68
	m.StepsLeft = b
	return
s:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	h = fH
	goto t
u:
	fJ = m.G0
	c4 = fJ - 192
	m.G0 = c4
	c5 = 0
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if fK&16 != 0 {
		goto br
	}
	bN = c5
bs:
	aT = c5
	aU = bN + 44
	bO = bN
	y = c4
	goto v
br:
	fL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bN = fL
	goto bs
w:
	m.StepsLeft = b - 1
	fN = Fn5412(m, aU, 36)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = c
		j = A
		k = z
		l = g
		n = aT
		o = aU
		p = bO
		q = bK
		r = bL
		s = bM
		t = aS
		u = ao
		v = R
		w = S
		x = 0
		goto a
	}
	d = fN
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	bP = c + 8
	fQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	c7 = fQ + 68
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9
	fc = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = fc
	bQ = 16
	*(*int64)(unsafe.Add(a, uint32(d+bQ))) = fc
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c8
	da = d + 32
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	db = fR & 192
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fS = base.B2i32(dc&bQ == 0)
	if dc&bQ == 0 {
		goto bt
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bP)))
	dd = fT
bu:
	aV = dd + 44
	bR = fS
	ap = bP
	bS = db
	Z = c9
	goto z
bt:
	dd = aT
	goto bu
A:
	m.StepsLeft = b - 1
	fV = Fn5412(m, aV, 36)
	a = m.M
	b = m.StepsLeft
	de = 1
	fW = m.G1
	if fW == de {
		i = c
		j = A
		k = z
		l = g
		n = aV
		o = bR
		p = ap
		q = bS
		r = Z
		s = d
		t = aS
		u = ao
		v = R
		w = S
		x = de
		goto a
	}
	e = fV
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	df = fY + 68
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dh
	fd = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = fd
	bT = 16
	*(*int64)(unsafe.Add(a, uint32(e+bT))) = fd
	*(*int32)(unsafe.Add(a, uint32(e+12))) = dg
	di = e + 32
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	f0 = fZ & 192
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(f0)
	bU = 0
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	f1 = base.B2i32(dj&bT == bU)
	if dj&bT == bU {
		goto bv
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dk = f2
bw:
	aW = dk + 44
	bV = f1
	bW = dh
	goto D
bv:
	dk = bU
	goto bw
E:
	m.StepsLeft = b - 1
	f4 = Fn5412(m, aW, 36)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		i = c
		j = A
		k = z
		l = g
		n = aW
		o = bV
		p = ap
		q = bW
		r = Z
		s = d
		t = e
		u = ao
		v = R
		w = S
		x = 2
		goto a
	}
	f = f4
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	f7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dl = f7 + 68
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = dm + 1
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn
	fe = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = fe
	*(*int64)(unsafe.Add(a, uint32(f+16))) = fe
	*(*int32)(unsafe.Add(a, uint32(f+12))) = dm
	do = f + 32
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	f9 = f8 & 192
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(f9)
	dp = A + 28
	ga = *(*int32)(unsafe.Add(a, uint32(dp)))
	aq = ga
	ar = y - -64
	ac = dp
	af = dn
	goto H
I:
	m.StepsLeft = b - 1
	Fn5437(m, aq, ar, g)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		i = c
		j = A
		k = z
		l = g
		n = aq
		o = ar
		p = ac
		q = af
		r = Z
		s = d
		t = e
		u = f
		v = R
		w = S
		x = 3
		goto a
	}
	goto J
K:
	dq = 0
	ge = m.G1
	if ge == 2 {
		goto bx
	}
	aX = 16986483
	bY = 10
	dr = dq
by:
	gm = m.G1
	if gm == 2 {
		goto bz
	}
	ds = dq
bA:
	gu = m.G1
	if gu == 0 {
		goto bB
	}
	bZ = dr
bC:
	gw = m.G1
	dt = 0
	if base.B2i32(gw == dt)|base.B2i32(ds == dt) != 0 {
		goto bD
	}
	dv = aX
bE:
	gz = m.G1
	if gz == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gJ = m.G1
	if gJ == 1 {
		i = c
		j = A
		k = z
		l = g
		n = aq
		o = ar
		p = ac
		q = af
		r = Z
		s = d
		t = e
		u = f
		v = R
		w = S
		x = 4
		goto a
	}
	aY = dw
	goto L
bx:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 12
	gi = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(bX)))
	gk = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aX = gj
	bY = gk
	dr = gl
	goto by
bG:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = du
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aX
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 12
	dw = 0
	goto l
bz:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ds = gt
	goto bA
bB:
	gv = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = gv
	goto bC
bD:
	du = 0
	m.StepsLeft = b - 1
	gx = Fn7546(m, bZ, aX, bY, du)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		goto bG
	}
	dv = gx
	goto bE
bF:
	dw = dv
	goto l
M:
	gL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+32)))
	as = gM
	goto N
O:
	m.StepsLeft = b - 1
	gO = Fn7630(m, aY, as)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		i = c
		j = A
		k = z
		l = g
		n = aY
		o = as
		p = ac
		q = af
		r = Z
		s = d
		t = e
		u = f
		v = R
		w = S
		x = 5
		goto a
	}
	aZ = gO
	goto P
Q:
	m.StepsLeft = b - 1
	gR = Fn7520(m, aZ)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		i = c
		j = A
		k = z
		l = g
		n = aZ
		o = as
		p = ac
		q = af
		r = Z
		s = d
		t = e
		u = f
		v = R
		w = S
		x = 6
		goto a
	}
	ag = gR
	goto R
S:
	ad = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	gU = *(*int32)(unsafe.Add(a, uint32(ac)))
	dx = 8
	N = *(*int32)(unsafe.Add(a, uint32(gU+dx)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g+60)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a0+dx)))
	T = *(*int32)(unsafe.Add(a, uint32(g+112)))
	dy = b1 + T<<2
	gV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(gV) <= uint32(N) {
		goto bH
	}
	dD = T - 8
	if uint32(T) < uint32(dD) {
		goto bI
	}
	dE = dD
bJ:
	b6 = T
	b7 = dy - 4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b6) <= uint32(dE) {
		goto i
	}
	b8 = b6 - 1
	gX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(N) < uint32(gX) {
		b6 = b8
		b7 = b7 - 4
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(g+112))) = b8
	au = b8 + ad
e:
	dI = c + 8
	g1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(g1+76)))
	cb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cb+84))))
	if g3&64 != 0 {
		cc = 2
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	dK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ah == 0 {
		goto n
	}
	if ah&3 != 0 {
		goto n
	}
	if dK&31 == 5 {
		cc = ah
		goto m
	}
n:
	if dK&8192 != 0 {
		goto bL
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	dL = g4
bM:
	g5 = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	cc = g5
m:
	g6 = *(*int32)(unsafe.Add(a, uint32(dI)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+100)))
	if dJ != 0 {
		goto bN
	}
	dM = 0
bO:
	a6 = dM
	a7 = g7
	a8 = au
	av = y - -64
	aw = g2
	a9 = cc
	goto T
i:
	a1 = y + 184
	gY = *(*int32)(unsafe.Add(a, uint32(a0)))
	dF = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a2 = 0
	b9 = gY - 1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(uint32(b9-a2)>>1) + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(dF+a3<<2)))
	if N == a4 {
		goto bQ
	}
	gZ = base.B2i32(uint32(a4) < uint32(N))
	if uint32(a4) < uint32(N) {
		goto bR
	}
	a5 = a2
bS:
	if uint32(a4) < uint32(N) {
		goto bT
	}
	ca = a3 - 1
bU:
	if uint32(a5) <= uint32(ca) {
		a2 = a5
		b9 = ca
		goto bP
	}
	dG = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dG + ad
	g0 = *(*int32)(unsafe.Add(a, uint32(dF+dG<<2)))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = N - g0
bV:
	dH = *(*int32)(unsafe.Add(a, uint32(y)+184))
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dH - ad
	au = dH
	goto e
bH:
	b2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b3 = T + 1
	if uint32(b3) < uint32(b2) {
		goto bW
	}
bX:
	au = T + ad
	goto e
bY:
	dz = T + 9
	if uint32(dz) < uint32(b2) {
		goto bZ
	}
	b4 = b2
b0:
	if uint32(b4) <= uint32(b3) {
		goto i
	}
	at = T
	b5 = b1 + T<<2 + 4
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(N) < uint32(dA) {
		goto b2
	}
	if dA == N {
		goto b3
	}
	dC = at + 1
	if b4-1 != dC {
		at = dC
		b5 = b5 + 4
		goto b1
	}
	goto i
bW:
	gW = *(*int32)(unsafe.Add(a, uint32(b3<<2+b1)))
	if uint32(gW) <= uint32(N) {
		goto bY
	}
	goto bX
bZ:
	b4 = dz
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = at
	au = at + ad
	goto e
b3:
	dB = at + 1
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dB
	au = dB + ad
	goto e
bI:
	dE = 0
	goto bJ
bQ:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1))) = ad + a3
	goto bV
bR:
	a5 = a3 + 1
	goto bS
bT:
	ca = b9
	goto bU
bL:
	dL = ah + 12
	goto bM
bN:
	dM = dJ + 1
	goto bO
U:
	m.StepsLeft = b - 1
	g9 = Fn5658(m, av, ag, aw, a9, a8, c, a6, 4, a7)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		i = c
		j = A
		k = z
		l = g
		n = a6
		o = a7
		p = a8
		q = av
		r = aw
		s = d
		t = e
		u = f
		v = a9
		w = ag
		x = 7
		goto a
	}
	B = g9
	goto V
W:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+160)))
	if hc == 1 {
		goto b4
	}
b5:
	dP = 32
	dQ = d + dP
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	dR = 249
	hk = hj&dR | 2
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(hk)
	dS = e + dP
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	dT = 4
	hm = hl&dR | dT
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(hm)
	cg = Q + 12
	dU = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = dU
	*(*int32)(unsafe.Add(a, uint32(cg))) = d
	*(*int32)(unsafe.Add(a, uint32(dU+dT))) = d
	dV = *(*int32)(unsafe.Add(a, uint32(A+24)))
	bc = cg
	bd = base.B2i32(dV == 0)
	ay = dV
	goto X
b4:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+152))
	hd = m.G0
	cd = hd - 16
	m.G0 = cd
	if ba == 0 {
		goto j
	}
	he = *(*int32)(unsafe.Add(a, _consts[21]))
	if he != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn9843(m, ba)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = cd + 16
	goto b5
b6:
	dN = *(*int32)(unsafe.Add(a, _consts[18]))
	if dN == 0 {
		goto b7
	}
	ax = dN
b8:
	if ax == 0 {
		bb = ax
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, _consts[31]))
	if hg != 0 {
		bb = ax
		goto f
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ax+328)))
	m.StepsLeft = b - 1
	Fn4532(m, hh, ba)
	a = m.M
	b = m.StepsLeft
	goto j
f:
	m.StepsLeft = b - 1
	hi = Fn4442(m, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, hi, ba)
	a = m.M
	b = m.StepsLeft
	goto j
b7:
	ce = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ce
	cf = 0
	if ce == cf {
		bb = cf
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if dO == 0 {
		bb = cf
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	ax = hf
	goto b8
Y:
	if bd != 0 {
		dY = bd
		dZ = av
		d0 = aw
		goto ad
	}
	dW = c + 8
	ho = *(*int32)(unsafe.Add(a, uint32(dW)))
	ch = ho + 56
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(hq)
	be = dW
	az = hp
	bf = ch
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5438(m, c, ay, Q, 0, g)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		i = c
		j = A
		k = z
		l = g
		n = bc
		o = be
		p = ay
		q = az
		r = bf
		s = d
		t = e
		u = f
		v = B
		w = ag
		x = 8
		goto a
	}
	goto ab
ac:
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	dX = hu + 56
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(az)
	hv = *(*int32)(unsafe.Add(a, uint32(bc)))
	br = hv
	ej = dX
	ek = ay
	aH = az
	aI = bf
	E = ag
	goto ak
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	aA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	d1 = 8
	J = *(*int32)(unsafe.Add(a, uint32(aA+d1)))
	bg = *(*int32)(unsafe.Add(a, uint32(g+60)))
	ai = *(*int32)(unsafe.Add(a, uint32(bg+d1)))
	O = *(*int32)(unsafe.Add(a, uint32(g+112)))
	hx = *(*int32)(unsafe.Add(a, uint32(ai+O<<2)))
	if uint32(hx) <= uint32(J) {
		goto b9
	}
	d7 = O - 8
	if uint32(O) < uint32(d7) {
		goto ca
	}
	cl = d7
cb:
	cm = O
	bi = ai + O<<2 - 4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cm) <= uint32(cl) {
		co = bi
		goto k
	}
	cn = cm - 1
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	d8 = bi - 4
	if uint32(J) < uint32(hz) {
		cm = cn
		bi = d8
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(g+112))) = cn
	aD = cn + aa
	aE = d8
	aF = cl
	aG = aA
g:
	hE = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	bo = aD
	bp = hE
	cr = aE
	cs = aF
	ct = J
	cu = aa
	goto af
k:
	bj = y + 184
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	bk = 0
	cp = hA - 1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(uint32(cp-bk)>>1) + bk
	bm = *(*int32)(unsafe.Add(a, uint32(d9+bl<<2)))
	if J == bm {
		goto ce
	}
	hB = base.B2i32(uint32(bm) < uint32(J))
	if uint32(bm) < uint32(J) {
		goto cf
	}
	bn = bk
cg:
	if uint32(bm) < uint32(J) {
		goto ch
	}
	cq = bl - 1
ci:
	if uint32(bn) <= uint32(cq) {
		bk = bn
		cp = cq
		goto cd
	}
	ea = bn - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ea + aa
	hC = *(*int32)(unsafe.Add(a, uint32(d9+ea<<2)))
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = J - hC
cj:
	eb = *(*int32)(unsafe.Add(a, uint32(y)+184))
	ec = eb - aa
	*(*int32)(unsafe.Add(a, uint32(g+112))) = ec
	hD = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aD = eb
	aE = co
	aF = ec
	aG = hD
	goto g
b9:
	ci = O + 1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(ci) < uint32(bh) {
		goto ck
	}
cl:
	aD = O + aa
	aE = ai
	aF = bh
	aG = aA
	goto g
cm:
	d2 = O + 9
	if uint32(d2) < uint32(bh) {
		goto cn
	}
	cj = bh
co:
	if uint32(cj) <= uint32(ci) {
		co = ai
		goto k
	}
	ck = cj - 1
	aB = O
	aC = ai + O<<2 + 4
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(J) < uint32(d3) {
		goto cq
	}
	if d3 == J {
		goto cr
	}
	d5 = aC + 4
	d6 = aB + 1
	if ck != d6 {
		aB = d6
		aC = d5
		goto cp
	}
	co = d5
	goto k
ck:
	hy = *(*int32)(unsafe.Add(a, uint32(ci<<2+ai)))
	if uint32(hy) <= uint32(J) {
		goto cm
	}
	goto cl
cn:
	cj = d2
	goto co
cq:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = aB
	aD = aB + aa
	aE = aC
	aF = ck
	aG = aA
	goto g
cr:
	d4 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(g+112))) = d4
	aD = d4 + aa
	aE = aC
	aF = ck
	aG = aA
	goto g
ca:
	cl = 0
	goto cb
ce:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa + bl
	goto cj
cf:
	bn = bl + 1
	goto cg
ch:
	cq = cp
	goto ci
ag:
	ed = 0
	m.StepsLeft = b - 1
	hG = Fn5408(m, c, bo, bp, 14, ed, ed)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		i = c
		j = A
		k = z
		l = g
		n = bo
		o = bp
		p = cr
		q = cs
		r = ct
		s = d
		t = e
		u = f
		v = B
		w = cu
		x = 9
		goto a
	}
	bq = hG
	goto ah
ai:
	ee = Q + 12
	cv = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bq+8))) = cv
	ef = cv + 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = bq
	eg = ef
	eh = cv
	ei = ee
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(br+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = br
	el = Q + 12
	*(*int32)(unsafe.Add(a, uint32(el))) = e
	em = *(*int32)(unsafe.Add(a, uint32(A+32)))
	bs = em
	aJ = base.B2i32(em == 0)
	U = el
	goto am
an:
	en = hK
	goto ao
ap:
	hL = m.G1
	if hL == 0 {
		goto cs
	}
	bt = bs
	bu = aJ
ct:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(h == 10) != 0 {
		goto cu
	}
	aK = bt
cv:
	hR = m.G1
	if hR == 0 {
		goto cw
	}
	et = A
	eu = aK
	ev = bu
	ew = aH
	ex = aI
cx:
	cx = et
	bv = eu
	cy = ev
	cz = ew
	cA = ex
cy:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(h == 11) != 0 {
		goto cz
	}
cA:
	ey = cx
	cB = bv
	cC = cy
	aL = cz
	bw = cA
	goto aq
cs:
	if an != 0 {
		cx = A
		bv = bs
		cy = aJ
		cz = aH
		cA = aI
		goto cy
	}
	hM = *(*int32)(unsafe.Add(a, uint32(z+4)))
	hN = *(*int32)(unsafe.Add(a, uint32(z)))
	bt = hN
	bu = hM
	goto ct
cu:
	eo = 0
	m.StepsLeft = b - 1
	hP = Fn5408(m, c, bt, bu, 9, eo, eo)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		i = c
		j = A
		k = z
		l = g
		n = bt
		o = bu
		p = U
		q = aH
		r = aI
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 10
		goto a
	}
	aK = hP
	goto cv
cw:
	ep = aK + 8
	eq = Q + 12
	cw = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cw
	*(*int32)(unsafe.Add(a, uint32(eq))) = aK
	er = cw + 4
	*(*int32)(unsafe.Add(a, uint32(er))) = aK
	es = A + 32
	hS = *(*int32)(unsafe.Add(a, uint32(es)))
	et = es
	eu = hS
	ev = er
	ew = ep
	ex = cw
	goto cx
cz:
	m.StepsLeft = b - 1
	Fn5438(m, c, bv, Q, an, g)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		i = c
		j = cx
		k = z
		l = g
		n = bv
		o = cy
		p = U
		q = cz
		r = cA
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 11
		goto a
	}
	goto cA
ar:
	hW = *(*int32)(unsafe.Add(a, uint32(z+4)))
	hX = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = hX
	V = hW
	goto as
at:
	ez = 0
	m.StepsLeft = b - 1
	hZ = Fn5408(m, c, bx, V, 27, ez, ez)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		i = c
		j = bx
		k = z
		l = V
		n = cB
		o = cC
		p = U
		q = aL
		r = bw
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 12
		goto a
	}
	ab = hZ
	goto au
av:
	eA = 8
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(ab+eA))) = cD
	eB = 4
	*(*int32)(unsafe.Add(a, uint32(cD+eB))) = ab
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	*(*int32)(unsafe.Add(a, uint32(f+eA))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab+eB))) = f
	by = base.B2i32(an == 0)
	bz = cD
	goto aw
ax:
	if by != 0 {
		eH = by
		K = z
		cG = ab
		eI = bz
		eJ = U
		goto aD
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(z)))
	h4 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bA = h3
	bB = h4
	goto ay
az:
	eC = 0
	m.StepsLeft = b - 1
	h6 = Fn5408(m, c, bA, bB, 9, eC, eC)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = c
		j = bA
		k = bB
		l = V
		n = ab
		o = bz
		p = U
		q = aL
		r = bw
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 13
		goto a
	}
	aM = h6
	goto aA
aB:
	cE = Q + 12
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = cF
	*(*int32)(unsafe.Add(a, uint32(cE))) = aM
	eD = cF + 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = aM
	eE = eD
	eF = cF
	eG = cE
	goto aC
aE:
	cH = 1
	eK = f | cH
	*(*int32)(unsafe.Add(a, uint32(y+48))) = eK
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = 3
	eL = e | cH
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = eL
	eM = d | cH
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = eM
	bC = y + 32
	H = eL
	W = eK
	I = eM
	goto aF
aG:
	m.StepsLeft = b - 1
	ib = Fn3059(m, 5, bC)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		i = c
		j = bC
		k = K
		l = V
		n = cG
		o = H
		p = W
		q = aL
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 14
		goto a
	}
	F = ib
	goto aH
aI:
	cI = 28
	eN = d + cI
	ie = *(*int32)(unsafe.Add(a, uint32(eN)))
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = ie + cJ
	eO = d + 32
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	ih = ig | 8
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(ih)
	eP = e + cI
	ii = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ii + cJ
	cK = f + cI
	ij = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ij + cJ
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cL = ik & 16
	eQ = cK
	goto aJ
aK:
	if cL == 0 {
		goto cB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eT = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	in = base.B2i32(eT != 2)
	if eT != 2 {
		aN = in
		aO = cM
		goto b
	}
	cN = cM
cC:
	bD = cN + 4
	cO = cN
	goto aL
cB:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, 4))
	im = base.B2i32(eS == 2)
	if eS == 2 {
		cN = eR
		goto cC
	}
	aN = im
	aO = eR
	goto b
aM:
	ip = m.G1
	if ip == 2 {
		goto cD
	}
	bE = 3
cE:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto cF
	}
	eU = 0
cG:
	if base.B2i32(iw == 0)|base.B2i32(eU == 0) != 0 {
		goto cH
	}
	eW = bE
cI:
	iG = m.G1
	if iG == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iR = m.G1
	if iR == 1 {
		i = c
		j = bD
		k = K
		l = V
		n = F
		o = H
		p = W
		q = cO
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 15
		goto a
	}
	P = eY
	goto aN
cD:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	bE = iv
	goto cE
cK:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = eV
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	eX = 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + eX
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bE
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + eX
	eY = 0
	goto o
cF:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	eU = iD
	goto cG
cH:
	eV = 0
	m.StepsLeft = b - 1
	iE = Fn3057(m, eV, bE)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cK
	}
	eW = iE
	goto cI
cJ:
	eY = eW
	goto o
aO:
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	iT = base.B2i32(P == 0)
	if P == 0 {
		aN = iT
		aO = P
		goto b
	}
	cP = P & 3
	if cP != 0 {
		aN = cP
		aO = P
		goto b
	}
	cQ = cP
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4461(m, c, P)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		i = c
		j = cQ
		k = K
		l = V
		n = F
		o = H
		p = W
		q = P
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 16
		goto a
	}
	goto aR
aS:
	iX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX+4)))
	bF = base.B2i32(F == 0)
	X = iY
	goto aT
aU:
	if bF != 0 {
		bG = bF
		goto h
	}
	eZ = F & 3
	if eZ != 0 {
		bG = eZ
		goto h
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	cR = i0 & 8
	if cR != 0 {
		bG = cR
		goto h
	}
	cS = cR
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn8425(m, F)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		i = c
		j = cS
		k = K
		l = V
		n = F
		o = H
		p = W
		q = X
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 17
		goto a
	}
	goto aX
aY:
	e0 = F + 4
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	cT = e0
	aj = e1
	goto aZ
a0:
	m.StepsLeft = b - 1
	i5 = Fn3071(m, X, F)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		i = c
		j = cT
		k = K
		l = aj
		n = F
		o = H
		p = W
		q = X
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 18
		goto a
	}
	e2 = i5
	goto a1
a2:
	e3 = y + 16
	*(*int32)(unsafe.Add(a, uint32(e3))) = I
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	cU = e3
	goto a3
a4:
	m.StepsLeft = b - 1
	i9 = Fn3059(m, 5, y)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		i = c
		j = cU
		k = K
		l = aj
		n = F
		o = H
		p = W
		q = X
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 19
		goto a
	}
	L = i9
	goto a5
a6:
	cV = 28
	e4 = e + cV
	jc = *(*int32)(unsafe.Add(a, uint32(e4)))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = jc + cW
	e5 = e + 32
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	je = jd | 8
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(je)
	e6 = f + cV
	jf = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = jf + cW
	cX = d + cV
	jg = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = jg + cW
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aP = jh & 16
	aQ = cX
	goto a7
a8:
	if aP == 0 {
		goto cL
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	jk = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	if jk != 2 {
		al = aP
		am = cY
		aR = aQ
		goto c
	}
	cZ = cY
cM:
	ae = cZ + 4
	ak = cZ
	goto a9
cL:
	jj = *(*int32)(unsafe.Add(a, 4))
	if jj == 2 {
		cZ = aj
		goto cM
	}
	al = aP
	am = aj
	aR = aQ
	goto c
ba:
	jm = m.G1
	if jm == 2 {
		goto cN
	}
	bH = 3
cO:
	jt = m.G1
	ju = m.G1
	if ju == 2 {
		goto cP
	}
	e7 = 0
cQ:
	if base.B2i32(jt == 0)|base.B2i32(e7 == 0) != 0 {
		goto cR
	}
	e9 = bH
cS:
	jD = m.G1
	if jD == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jO = m.G1
	if jO == 1 {
		i = c
		j = ae
		k = K
		l = ak
		n = L
		o = H
		p = aQ
		q = X
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 20
		goto a
	}
	Y = fb
	goto bb
cN:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	bH = js
	goto cO
cU:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = e8
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	fa = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + fa
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = bH
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + fa
	fb = 0
	goto p
cP:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	e7 = jA
	goto cQ
cR:
	e8 = 0
	m.StepsLeft = b - 1
	jB = Fn3057(m, e8, bH)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto cU
	}
	e9 = jB
	goto cS
cT:
	fb = e9
	goto p
bc:
	*(*int32)(unsafe.Add(a, uint32(ae))) = Y
	if Y == 0 {
		al = ae
		am = ak
		aR = Y
		goto c
	}
	if Y&3 != 0 {
		al = ae
		am = ak
		aR = Y
		goto c
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4461(m, c, Y)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		i = c
		j = ae
		k = K
		l = ak
		n = L
		o = H
		p = Y
		q = X
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 21
		goto a
	}
	goto bf
bg:
	jT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT+4)))
	bI = base.B2i32(L == 0)
	bJ = jU
	goto bh
bi:
	if bI != 0 {
		goto d
	}
	if L&3 != 0 {
		goto d
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if jW&8 != 0 {
		goto d
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn8425(m, L)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		i = bI
		j = al
		k = K
		l = am
		n = L
		o = H
		p = bJ
		q = X
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 22
		goto a
	}
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
	goto bm
bn:
	m.StepsLeft = b - 1
	j1 = Fn3071(m, bJ, L)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		i = bI
		j = al
		k = K
		l = am
		n = L
		o = H
		p = bJ
		q = X
		r = I
		s = d
		t = e
		u = f
		v = B
		w = E
		x = 23
		goto a
	}
	goto bo
bp:
	m.G0 = y + 192
	goto bq
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, gn, gp, gq, gr, gs, E, gt, gu, gv, gw, gx, gy, gz, gA, h int32
	var f, e, w, i, dQ, cp, dR, gB, gC, gD, gE, gF, gG, gH, g, gI int32
	var dS, cq, a6, gJ, dT, cr, ai, gK, gL, dU, cs, dV, dW, c, aj, ak int32
	var gM, P, dX, gN, dY, dZ, ct, gO, gP, d0, a7, gQ, gR, a8, a9, gS int32
	var d1, ba, gT, gU, gV, gW, gX, al, gY, gZ, g0, g1, g2, bb, bc, bd int32
	var am, d2, g3, g4, g5, g6, g7, g8, g9, cu, ha, hb, d3, hc, hd, Q int32
	var d4, he, hf, d5, d6, hg, hh, cv, hi, hj, hk, cw, cx, cy, hl, cz int32
	var hm, hn, ho, d7, d8, d9, ea, eb, hp, hq, hr, hs, ht, hu, an, hv int32
	var hw, hx, hy, hz, ec, ed, ee, d, ao, hA, u, hB, ef, hC, be, bf int32
	var hD, hE, eg, hF, cA, hG, ap, eh, aq, hH, ar, hI, hJ, bg, bh, hK int32
	var bi, hL, hM, hN, hO, hP, as, hQ, hR, hS, hT, hU, bj, bk, bl, at int32
	var ei, hV, hW, hX, hY, hZ, h0, h1, cB, h2, h3, ej, h4, h5, R, ek int32
	var h6, h7, el, em, h8, h9, cC, ia, ib, ic, cD, cE, cF, id, cG, ie int32
	var ig, ih, en, eo, ep, eq, er, ii, ij, ik, il, im, in, au, io, ip int32
	var iq, ir, is, cH, es, it, iu, bm, bn, iv, bo, iw, ix, iy, iz, iA int32
	var av, iB, iC, iD, iE, iF, bp, bq, br, aw, et, iG, iH, iI, iJ, iK int32
	var iL, iM, cI, iN, iO, eu, iP, iQ, S, ev, iR, iS, ew, ex, iT, iU int32
	var cJ, iV, iW, iX, cK, cL, cM, iY, cN, iZ, i0, i1, ey, ez, eA, eB int32
	var eC, i2, i3, i4, i5, i6, i7, ax, i8, i9, ja, jb, jc, cO, eD, cP int32
	var jd, eE, je, cQ, T, jf, jg, eF, jh, eG, eH, eI, bs, bt, ji, bu int32
	var jj, jk, jl, jm, jn, ay, jo, jp, jq, jr, js, bv, bw, bx, az, eJ int32
	var jt, ju, jv, jw, jx, jy, jz, cR, jA, jB, eK, jC, jD, U, eL, jE int32
	var jF, eM, eN, jG, jH, cS, jI, jJ, jK, cT, cU, cV, jL, cW, jM, jN int32
	var jO, eO, eP, eQ, eR, eS, jP, jQ, jR, jS, jT, jU, aA, jV, jW, jX int32
	var jY, cX, cY, jZ, j0, F, V, by, cZ, j1, eT, j2, bz, G, j3, eU int32
	var j4, eV, eW, bA, eX, eY, eZ, bB, c0, bC, j5, bD, j6, j7, j8, j9 int32
	var ka, aB, kb, kc, kd, ke, kf, bE, bF, bG, aC, e0, kg, kh, ki, kj int32
	var kk, kl, km, c1, kn, ko, e1, kp, kq, W, e2, kr, ks, e3, e4, kt int32
	var ku, c2, kv, kw, kx, c3, c4, c5, ky, c6, kz, kA, kB, e5, e6, e7 int32
	var e8, e9, kC, kD, kE, kF, kG, kH, aD, kI, kJ, kK, kL, bH, aE, aF int32
	var kM, kN, kO, kP, kQ, kR, bI, kS, kT, kU, kV, fa, bJ, aG, c7, kW int32
	var kX, kY, kZ, k0, k1, k2, fb, k3, k4, bK, k5, fc, k6, k7, v, k8 int32
	var fd, fe, k9, la, lb, lc, ld, le, lf, lg, bL, lh, li, lj, ff, lk int32
	var bM, ll, fg, lm, ln, lo, lp, lq, aH, lr, ls, lt, lu, lv, fh, bN int32
	var c8, aI, c9, lw, lx, ly, lz, lA, lB, lC, fi, lD, lE, bO, lF, fj int32
	var lG, lH, t, lI, fk, fl, lJ, lK, lL, lM, lN, lO, lP, lQ, aJ, lR int32
	var lS, lT, fm, lU, da, lV, bP, fn, bQ, db, X, fo, lW, fp, fq, lX int32
	var fr, bR, bS, dc, bT, lY, lZ, l5, dd, l6, Y, fs, ft, bU, J, bV int32
	var bW, l7, fu, l8, bX, bY, l9, de, ma, mb, df, mc, fv, md, bZ, b0 int32
	var me, dg, mf, mg, dh, mh, K, fw, di, H, s, Z, aa, mi, mj, fx int32
	var mk, b1, b2, ml, mm, mn, dj, mo, fy, mp, aK, aL, mq, mr, ms, dk int32
	var mt, mu, fz, mv, mw, aM, fA, ab, aN, L, N, aO, mx, aP, my, mz int32
	var b3, b4, mA, b5, mB, mC, mD, mE, mF, aQ, mG, mH, mI, mJ, mK, b6 int32
	var b7, b8, aR, fB, mL, mM, mN, mO, mP, mQ, mR, dl, mS, mT, fC, mU int32
	var mV, ac, fD, mW, mX, fE, fF, mY, mZ, dm, m0, m1, m2, dn, do, dp int32
	var m3, dq, m4, m5, m6, fG, fH, fI, fJ, fK, m7, m8, m9, na, nb, nc int32
	var aS, nd, ne, nf, ng, nh, dr, fL, ni, nj, b9, ca, nk, cb, nl, nm int32
	var nn, no, np, aT, nq, nr, ns, nt, nu, cc, cd, ce, aU, fM, nv, nw int32
	var nx, ny, nz, nA, nB, ds, nC, nD, fN, nE, nF, ad, fO, nG, nH, fP int32
	var fQ, nI, nJ, dt, nK, nL, nM, du, dv, dw, nN, dx, nO, nP, nQ, fR int32
	var fS, fT, fU, fV, nR, nS, nT, nU, nV, nW, aV, nX, nY, nZ, n0, n1 int32
	var aW, fW, ae, aX, aY, af, aZ, n2, dy, n3, cf, cg, n4, ch, n5, n6 int32
	var n7, n8, n9, a0, oa, ob, oc, od, oe, ci, cj, ck, a1, fX, of, og int32
	var oh, oi, oj, ok, ol, dz, om, on, fY, oo, op, ag, fZ, oq, or, f0 int32
	var f1, os, ot, dA, ou, ov, ow, dB, dC, dD, ox, dE, oy, oz, oA, f2 int32
	var f3, f4, f5, f6, oB, oC, oD, oE, oF, oG, a2, oH, oI, oJ, oK, y int32
	var z, A, B, x, C, D, oL, dF, f7, f8, f9, dG, dH, ga, oM, oN int32
	var dI, dJ, oO, cl, oP, oQ, oR, oS, oT, a3, oU, oV, oW, oX, oY, cm int32
	var cn, co, a4, gb, oZ, o0, o1, o2, o3, o4, o5, dK, o6, o7, gc, o8 int32
	var o9, ah, gd, pa, pb, ge, gf, pc, pd, dL, pe, pf, pg, dM, dN, dO int32
	var ph, dP, pi, pj, pk, gg, gh, gi, gj, gk, pl, pm, pn, po, pp, pq int32
	var a5, pr, ps, pt, pu, pv, j, k, l, n, o, p, q, r, pw, px int32
	var py, pz, pA, pB, I, pC, pD, pE int32
	var gl, pF, pG, gm, pH, pI int64
	_, _, _, _, _, _, _, _, _ = hm, ie, iZ, jM, kz, m4, nO, oy, pi
	O = 0
	gn = m.G1
	if gn == 2 {
		goto N
	}
	h = l0
	f = l1
	e = l2
	w = l3
	i = l4
	dQ = O
	cp = O
	dR = O
O:
	gB = m.G1
	if gB == 2 {
		goto P
	}
	g = O
Q:
	gI = m.G1
	if gI == 0 {
		goto R
	}
	cq = dQ
	a6 = dR
S:
	gJ = m.G1
	if gJ == 0 {
		goto T
	}
	dW = O
	c = cq
	aj = cp
	ak = a6
U:
	gM = m.G1
	if gM == 0 {
		goto V
	}
	a8 = aj
	a9 = ak
W:
	gS = m.G1
	d1 = 0
	if base.B2i32(gS == d1)|base.B2i32(g == d1) != 0 {
		goto X
	}
Y:
	hz = m.G1
	if hz == 0 {
		goto Z
	}
	ed = a8
	ee = a9
aa:
	d = ed
	ao = ee
c:
	hA = m.G1
	if hA != 0 {
		goto ab
	}
	u = ao&127 - 1
ac:
	hB = m.G1
	if hB == 0 {
		goto ad
	}
	be = f
	bf = u
ae:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(g == 1) != 0 {
		goto af
	}
	cA = h
ag:
	hG = m.G1
	if hG == 0 {
		goto ah
	}
	ap = cA
	eh = be
	aq = bf
ai:
	hH = m.G1
	if hH != 0 {
		goto aj
	}
	ar = e - 1
ak:
	hI = m.G1
	if hI == 0 {
		goto al
	}
	bg = ap
	bh = ar
am:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(g == 2) != 0 {
		goto an
	}
ao:
	is = m.G1
	if is == 0 {
		goto ap
	}
	cH = bg
	es = bh
aq:
	it = m.G1
	if it == 0 {
		goto ar
	}
	bm = cH
	bn = es
as:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
au:
	jc = m.G1
	if jc == 0 {
		goto av
	}
	cO = bm
	eD = bn
	cP = aq
aw:
	jd = m.G1
	if jd == 0 {
		goto ax
	}
	cQ = cO
	T = eD
ay:
	jf = m.G1
	if jf == 0 {
		goto az
	}
	bs = cQ
	bt = e
aA:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(g == 4) != 0 {
		goto aB
	}
aC:
	cX = bs
	cY = bt
f:
	jZ = m.G1
	if jZ == 0 {
		goto aD
	}
	F = cX
	V = T
	by = cY
	cZ = cP
aE:
	j1 = m.G1
	if j1 == 0 {
		goto aF
	}
	bz = i
	G = c
aG:
	j3 = m.G1
	if j3 == 0 {
		goto aH
	}
	bB = by
	c0 = bz
	bC = cZ
aI:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(g == 5) != 0 {
		goto aJ
	}
aK:
	bH = bB
	aE = c0
	aF = bC
g:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(g == 6) != 0 {
		goto aL
	}
	bM = bH
aM:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(g == 7) != 0 {
		goto aN
	}
	da = F
aO:
	lV = m.G1
	if lV == 0 {
		goto aP
	}
	bP = da
	fn = V
	bQ = bM
	db = aE
	X = G
	fo = aF
aQ:
	lW = m.G1
	if lW == 0 {
		goto aR
	}
	bR = fn
	bS = db
	dc = d
	bT = fo
aS:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(g == 8) != 0 {
		goto aT
	}
	dd = bP
aU:
	l6 = m.G1
	if l6 == 0 {
		goto aV
	}
	Y = dd
	fs = bR
	ft = bQ
	bU = bS
	J = X
	bV = dc
	bW = bT
aW:
	l7 = m.G1
	if l7 == 0 {
		goto aX
	}
	bX = fs
	bY = ft
aY:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(g == 9) != 0 {
		goto aZ
	}
	df = bY
a0:
	mc = m.G1
	if mc == 0 {
		goto a1
	}
	bZ = bX
	b0 = df
a2:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(g == 10) != 0 {
		goto a3
	}
	dh = Y
a4:
	mh = m.G1
	if mh == 0 {
		goto a5
	}
	K = dh
	fw = bZ
	di = b0
	H = bU
	s = J
	Z = bV
	aa = bW
a6:
	mi = m.G1
	if mi == 0 {
		goto a7
	}
	b1 = fw
	b2 = di
a8:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(g == 11) != 0 {
		goto a9
	}
	dj = b2
ba:
	mo = m.G1
	if mo == 0 {
		goto bb
	}
	aK = b1
	aL = dj
bc:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(g == 12) != 0 {
		goto bd
	}
	dk = K
be:
	mt = m.G1
	if mt == 0 {
		goto bf
	}
	aM = dk
	fA = aK
	ab = aL
	aN = H
	L = s
	N = Z
	aO = aa
bg:
	mx = m.G1
	if mx != 0 {
		goto bh
	}
	aP = ab - 1
bi:
	my = m.G1
	if my == 0 {
		goto bj
	}
	b3 = aM
	b4 = aP
bk:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(g == 13) != 0 {
		goto bl
	}
bm:
	nh = m.G1
	if nh == 0 {
		goto bn
	}
	dr = b3
	fL = b4
bo:
	ni = m.G1
	if ni == 0 {
		goto bp
	}
	b9 = dr
	ca = fL
bq:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 14) != 0 {
		goto br
	}
bs:
	n1 = m.G1
	if n1 == 0 {
		goto bt
	}
	aW = b9
	fW = ca
	ae = ab
	aX = aN
	aY = L
	af = N
	aZ = aO
bu:
	n2 = m.G1
	if n2 == 0 {
		goto bv
	}
	cf = aW
	cg = fW
bw:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(g == 15) != 0 {
		goto bx
	}
by:
	y = cf
	z = cg
	A = ae
	B = aX
	x = aY
	C = af
	D = aZ
b:
	oL = m.G1
	if oL == 0 {
		goto bz
	}
	dF = y
	f7 = z
	f8 = A
	f9 = B
	dG = x
	dH = C
	ga = D
bA:
	oM = m.G1
	if oM == 0 {
		goto bB
	}
	dI = dF
	dJ = f7
bC:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(g == 16) != 0 {
		goto bD
	}
bE:
	pv = m.G1
	if pv == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 32
	gs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(E)))
	gu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h = gt
	f = gu
	e = gv
	w = gw
	i = gx
	dQ = gy
	cp = gA
	dR = gz
	goto O
a:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = r
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = p
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 32
	m.StepsLeft = b
	return 0
P:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	g = gH
	goto Q
R:
	dS = 0
	cq = dS
	a6 = base.B2i32(f == dS)
	goto S
T:
	if a6 != 0 {
		y = h
		z = f
		A = e
		B = i
		x = cq
		C = cp
		D = a6
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if dT&32512 == 17920 {
		goto bG
	}
	dU = f
	cs = dT
bH:
	dV = int32(uint32(cs) >> 8)
	dW = base.B2i32(6 < uint32(dV&127-24))
	c = dU
	aj = cs
	ak = dV
	goto U
bG:
	cr = 0
	ai = *(*int32)(unsafe.Add(a, uint32(f+24)))
	gK = base.B2i32(ai == cr)
	if ai == cr {
		y = h
		z = f
		A = e
		B = i
		x = cr
		C = gK
		D = ai
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	dU = ai
	cs = gL
	goto bH
V:
	if dW != 0 {
		d = aj
		ao = ak
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if P == 0 {
		d = aj
		ao = ak
		goto c
	}
	if P == 0 {
		a7 = 1
		goto d
	}
	dX = 0
	gN = *(*int32)(unsafe.Add(a, uint32(P)))
	switch int32(uint32(gN)>>8)&127 - 43 {
	case 0:
		dZ = P
		goto h
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto e
	case 2:
		goto bI
	default:
		a7 = dX
	}
d:
	if a7 == 0 {
		d = aj
		ao = ak
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(P)))
	gR = *(*int32)(unsafe.Add(a, uint32(h+148)))
	a8 = gQ >> 15
	a9 = gR
	goto W
e:
	a7 = 1
	goto d
h:
	ct = dZ
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ct+24)))
	m.StepsLeft = b - 1
	gP = Fn6390(m, gO)
	a = m.M
	b = m.StepsLeft
	if gP == 0 {
		a7 = dX
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	if d0 != 0 {
		ct = d0
		goto bJ
	}
	goto e
bI:
	dY = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if dY == 0 {
		goto e
	}
	dZ = dY
	goto h
X:
	ba = 0
	gT = m.G1
	if gT == 2 {
		goto bK
	}
	bb = a9
	bc = a8
	bd = 16941653
	am = ba
	d2 = ba
bL:
	g3 = m.G1
	if g3 == 2 {
		goto bM
	}
	cu = ba
bN:
	ha = m.G1
	if ha == 0 {
		goto bO
	}
	Q = d2
	d4 = ba
bP:
	he = m.G1
	if he == 0 {
		goto bQ
	}
bR:
	hf = m.G1
	d5 = 0
	if base.B2i32(hf == d5)|base.B2i32(cu == d5) != 0 {
		goto bS
	}
	cv = am
bT:
	hi = m.G1
	if hi == 0 {
		goto bU
	}
	cw = bb
	cx = bc
	cy = bd
bV:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(cu == 1) != 0 {
		goto bW
	}
i:
	ho = m.G1
	if ho == 0 {
		goto bX
	}
j:
	hy = m.G1
	if hy == 1 {
		j = h
		k = f
		l = e
		n = i
		o = c
		p = a8
		q = a9
		r = 0
		goto a
	}
	goto Y
bK:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 20
	gX = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(al)))
	gZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bb = gY
	bc = gZ
	bd = g0
	am = g1
	d2 = g2
	goto bL
k:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = eb
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d7
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = Q
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 20
	goto j
bM:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cu = g9
	goto bN
bO:
	hb = m.G0
	d3 = hb - 16
	m.G0 = d3
	m.StepsLeft = b - 1
	hc = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	Q = d3
	d4 = base.B2i32(hd == 2)
	goto bP
bQ:
	if d4 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = am
	goto bR
bS:
	d6 = 0
	m.StepsLeft = b - 1
	hg = Fn3994(m, d6, bb, bc, bd, am)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		d7 = bb
		d8 = bc
		d9 = bd
		ea = am
		eb = d6
		goto k
	}
	cv = hg
	goto bT
bU:
	hj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cv
	hk = *(*int32)(unsafe.Add(a, _consts[33]))
	cw = hk
	cx = Q + 12
	cy = hj
	goto bV
bW:
	cz = 1
	m.StepsLeft = b - 1
	hm = Fn8706(m, cy, cw, cz, cx)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == cz {
		d7 = cw
		d8 = cx
		d9 = cy
		ea = cv
		eb = cz
		goto k
	}
	goto i
bX:
	m.G0 = Q + 16
	goto j
Z:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = ec
	ee = int32(uint32(ec) >> 8)
	goto aa
ab:
	u = ao
	goto ac
ad:
	switch u {
	case 0:
		bP = h
		fn = f
		bQ = e
		db = i
		X = c
		fo = u
		goto aQ
	default:
		y = h
		z = f
		A = e
		B = i
		x = c
		C = d
		D = u
		goto b
	case 17:
	case 21, 22:
		Y = h
		fs = f
		ft = e
		bU = i
		J = c
		bV = d
		bW = u
		goto aW
	case 58, 59, 60, 61, 108, 110:
		aW = h
		fW = f
		ae = e
		aX = i
		aY = c
		af = d
		aZ = u
		goto bu
	case 62, 63, 66, 109:
		ap = h
		eh = f
		aq = u
		goto ai
	case 67:
		cO = h
		eD = f
		cP = u
		goto aw
	case 68:
		F = h
		V = f
		by = e
		cZ = u
		goto aE
	case 89, 90:
		K = h
		fw = f
		di = e
		H = i
		s = c
		Z = d
		aa = u
		goto a6
	case 100, 101:
		aM = h
		fA = f
		ab = e
		aN = i
		L = c
		N = d
		aO = u
		goto bg
	}
	ef = c + 24
	hC = *(*int32)(unsafe.Add(a, uint32(ef)))
	be = ef
	bf = hC
	goto ae
af:
	m.StepsLeft = b - 1
	hE = Fn6219(m, h, bf, e, w, i)
	a = m.M
	b = m.StepsLeft
	eg = 1
	hF = m.G1
	if hF == eg {
		j = h
		k = be
		l = e
		n = i
		o = c
		p = d
		q = bf
		r = eg
		goto a
	}
	cA = hE
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(be))) = cA
	m.StepsLeft = b
	return c
aj:
	ar = eh
	goto ak
al:
	switch ar {
	case 0:
	case 1:
		cH = ap
		es = ar
		goto aq
	default:
		y = ap
		z = ar
		A = e
		B = i
		x = c
		C = d
		D = aq
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ap+148)))
	bg = hJ
	bh = d >> 15
	goto am
an:
	bi = 0
	hL = m.G1
	if hL == 2 {
		goto bY
	}
	bj = bg
	bk = bh
	bl = 16839890
	at = bi
	ei = bi
bZ:
	hV = m.G1
	if hV == 2 {
		goto b0
	}
	cB = bi
b1:
	h2 = m.G1
	if h2 == 0 {
		goto b2
	}
	R = ei
	ek = bi
b3:
	h6 = m.G1
	if h6 == 0 {
		goto b4
	}
b5:
	h7 = m.G1
	el = 0
	if base.B2i32(h7 == el)|base.B2i32(cB == el) != 0 {
		goto b6
	}
	cC = at
b7:
	ia = m.G1
	if ia == 0 {
		goto b8
	}
	cD = bj
	cE = bk
	cF = bl
b9:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(cB == 1) != 0 {
		goto ca
	}
l:
	ih = m.G1
	if ih == 0 {
		goto cb
	}
m:
	ir = m.G1
	if ir == 1 {
		j = bg
		k = bh
		l = e
		n = i
		o = c
		p = d
		q = aq
		r = 2
		goto a
	}
	goto ao
bY:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 20
	hP = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(as)))
	hR = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(as)+16))
	bj = hQ
	bk = hR
	bl = hS
	at = hT
	ei = hU
	goto bZ
n:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = er
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(au))) = en
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = R
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 20
	goto m
b0:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	cB = h1
	goto b1
b2:
	h3 = m.G0
	ej = h3 - 16
	m.G0 = ej
	m.StepsLeft = b - 1
	h4 = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	R = ej
	ek = base.B2i32(h5 == 2)
	goto b3
b4:
	if ek != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = at
	goto b5
b6:
	em = 0
	m.StepsLeft = b - 1
	h8 = Fn3994(m, em, bj, bk, bl, at)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		en = bj
		eo = bk
		ep = bl
		eq = at
		er = em
		goto n
	}
	cC = h8
	goto b7
b8:
	ib = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cC
	ic = *(*int32)(unsafe.Add(a, _consts[33]))
	cD = ic
	cE = R + 12
	cF = ib
	goto b9
ca:
	cG = 1
	m.StepsLeft = b - 1
	ie = Fn8706(m, cF, cD, cG, cE)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == cG {
		en = cD
		eo = cE
		ep = cF
		eq = cC
		er = cG
		goto n
	}
	goto l
cb:
	m.G0 = R + 16
	goto m
ap:
	m.StepsLeft = b
	return c
ar:
	iu = *(*int32)(unsafe.Add(a, uint32(cH+148)))
	bm = iu
	bn = d >> 15
	goto as
at:
	bo = 0
	iw = m.G1
	if iw == 2 {
		goto cc
	}
	bp = bm
	bq = bn
	br = 16833094
	aw = bo
	et = bo
cd:
	iG = m.G1
	if iG == 2 {
		goto ce
	}
	cI = bo
cf:
	iN = m.G1
	if iN == 0 {
		goto cg
	}
	S = et
	ev = bo
ch:
	iR = m.G1
	if iR == 0 {
		goto ci
	}
cj:
	iS = m.G1
	ew = 0
	if base.B2i32(iS == ew)|base.B2i32(cI == ew) != 0 {
		goto ck
	}
	cJ = aw
cl:
	iV = m.G1
	if iV == 0 {
		goto cm
	}
	cK = bp
	cL = bq
	cM = br
cn:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(cI == 1) != 0 {
		goto co
	}
o:
	i1 = m.G1
	if i1 == 0 {
		goto cp
	}
p:
	jb = m.G1
	if jb == 1 {
		j = bm
		k = bn
		l = e
		n = i
		o = c
		p = d
		q = aq
		r = 3
		goto a
	}
	goto au
cc:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 20
	iA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(av)))
	iC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bp = iB
	bq = iC
	br = iD
	aw = iE
	et = iF
	goto cd
q:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = eC
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = S
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 20
	goto p
ce:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	cI = iM
	goto cf
cg:
	iO = m.G0
	eu = iO - 16
	m.G0 = eu
	m.StepsLeft = b - 1
	iP = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	S = eu
	ev = base.B2i32(iQ == 2)
	goto ch
ci:
	if ev != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aw
	goto cj
ck:
	ex = 0
	m.StepsLeft = b - 1
	iT = Fn3994(m, ex, bp, bq, br, aw)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		ey = bp
		ez = bq
		eA = br
		eB = aw
		eC = ex
		goto q
	}
	cJ = iT
	goto cl
cm:
	iW = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cJ
	iX = *(*int32)(unsafe.Add(a, _consts[33]))
	cK = iX
	cL = S + 12
	cM = iW
	goto cn
co:
	cN = 1
	m.StepsLeft = b - 1
	iZ = Fn8706(m, cM, cK, cN, cL)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == cN {
		ey = cK
		ez = cL
		eA = cM
		eB = cJ
		eC = cN
		goto q
	}
	goto o
cp:
	m.G0 = S + 16
	goto p
av:
	m.StepsLeft = b
	return c
ax:
	eE = *(*int32)(unsafe.Add(a, uint32(cO+148)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	cQ = base.B2i32(je != 45)
	T = eE
	goto ay
az:
	if cQ != 0 {
		goto r
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if jg != 101 {
		goto r
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	jh = base.B2i32(eF == 0)
	if eF == 0 {
		cX = jh
		cY = e
		goto f
	}
r:
	eG = 16839835
	eH = e - 1
	switch eH {
	case 0:
		eI = eG
	case 1:
		goto cq
	default:
		cX = eG
		cY = eH
		goto f
	}
cr:
	bs = eI
	bt = d >> 15
	goto aA
cq:
	eI = 16833010
	goto cr
aB:
	bu = 0
	jj = m.G1
	if jj == 2 {
		goto cs
	}
	bv = T
	bw = bt
	bx = bs
	az = bu
	eJ = bu
ct:
	jt = m.G1
	if jt == 2 {
		goto cu
	}
	cR = bu
cv:
	jA = m.G1
	if jA == 0 {
		goto cw
	}
	U = eJ
	eL = bu
cx:
	jE = m.G1
	if jE == 0 {
		goto cy
	}
cz:
	jF = m.G1
	eM = 0
	if base.B2i32(jF == eM)|base.B2i32(cR == eM) != 0 {
		goto cA
	}
	cS = az
cB:
	jI = m.G1
	if jI == 0 {
		goto cC
	}
	cT = bv
	cU = bw
	cV = bx
cD:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(cR == 1) != 0 {
		goto cE
	}
s:
	jO = m.G1
	if jO == 0 {
		goto cF
	}
t:
	jY = m.G1
	if jY == 1 {
		j = bs
		k = T
		l = bt
		n = i
		o = c
		p = d
		q = cP
		r = 4
		goto a
	}
	goto aC
cs:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 20
	jn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(ay)))
	jp = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	js = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bv = jo
	bw = jp
	bx = jq
	az = jr
	eJ = js
	goto ct
u:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = eS
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = eO
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = U
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 20
	goto t
cu:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	cR = jz
	goto cv
cw:
	jB = m.G0
	eK = jB - 16
	m.G0 = eK
	m.StepsLeft = b - 1
	jC = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	U = eK
	eL = base.B2i32(jD == 2)
	goto cx
cy:
	if eL != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	goto cz
cA:
	eN = 0
	m.StepsLeft = b - 1
	jG = Fn3994(m, eN, bv, bw, bx, az)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		eO = bv
		eP = bw
		eQ = bx
		eR = az
		eS = eN
		goto u
	}
	cS = jG
	goto cB
cC:
	jJ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cS
	jK = *(*int32)(unsafe.Add(a, _consts[33]))
	cT = jK
	cU = U + 12
	cV = jJ
	goto cD
cE:
	cW = 1
	m.StepsLeft = b - 1
	jM = Fn8706(m, cV, cT, cW, cU)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == cW {
		eO = cT
		eP = cU
		eQ = cV
		eR = cS
		eS = cW
		goto u
	}
	goto s
cF:
	m.G0 = U + 16
	goto t
aD:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j0&-32513 | 14336
	m.StepsLeft = b
	return c
aF:
	eT = *(*int32)(unsafe.Add(a, uint32(F+148)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	bz = base.B2i32(j2 != 45)
	G = eT
	goto aG
aH:
	if bz != 0 {
		bA = bz
		goto v
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	j4 = base.B2i32(eU != 101)
	if eU != 101 {
		bA = j4
		goto v
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	eW = base.B2i32(eV == 0)
	if eV == 0 {
		bH = by
		aE = eW
		aF = cZ
		goto g
	}
	bA = eW
v:
	eX = 16839835
	eY = by - 1
	switch eY {
	case 0:
		eZ = eX
	case 1:
		goto cG
	default:
		bH = eY
		aE = bA
		aF = eX
		goto g
	}
cH:
	bB = d >> 15
	c0 = bA
	bC = eZ
	goto aI
cG:
	eZ = 16833010
	goto cH
aJ:
	bD = 0
	j6 = m.G1
	if j6 == 2 {
		goto cI
	}
	bE = G
	bF = bB
	bG = bC
	aC = bD
	e0 = bD
cJ:
	kg = m.G1
	if kg == 2 {
		goto cK
	}
	c1 = bD
cL:
	kn = m.G1
	if kn == 0 {
		goto cM
	}
	W = e0
	e2 = bD
cN:
	kr = m.G1
	if kr == 0 {
		goto cO
	}
cP:
	ks = m.G1
	e3 = 0
	if base.B2i32(ks == e3)|base.B2i32(c1 == e3) != 0 {
		goto cQ
	}
	c2 = aC
cR:
	kv = m.G1
	if kv == 0 {
		goto cS
	}
	c3 = bE
	c4 = bF
	c5 = bG
cT:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(c1 == 1) != 0 {
		goto cU
	}
w:
	kB = m.G1
	if kB == 0 {
		goto cV
	}
x:
	kL = m.G1
	if kL == 1 {
		j = F
		k = V
		l = bB
		n = c0
		o = G
		p = d
		q = bC
		r = 5
		goto a
	}
	goto aK
cI:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 20
	ka = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(aB)))
	kc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bE = kb
	bF = kc
	bG = kd
	aC = ke
	e0 = kf
	goto cJ
y:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = e9
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e5
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = e8
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = W
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 20
	goto x
cK:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 4
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	c1 = km
	goto cL
cM:
	ko = m.G0
	e1 = ko - 16
	m.G0 = e1
	m.StepsLeft = b - 1
	kp = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	W = e1
	e2 = base.B2i32(kq&-3 == 0)
	goto cN
cO:
	if e2 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aC
	goto cP
cQ:
	e4 = 0
	m.StepsLeft = b - 1
	kt = Fn3994(m, e4, bE, bF, bG, aC)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		e5 = bE
		e6 = bF
		e7 = bG
		e8 = aC
		e9 = e4
		goto y
	}
	c2 = kt
	goto cR
cS:
	kw = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = c2
	kx = *(*int32)(unsafe.Add(a, _consts[33]))
	c3 = kx
	c4 = W + 12
	c5 = kw
	goto cT
cU:
	c6 = 1
	m.StepsLeft = b - 1
	kz = Fn8706(m, c5, c3, c6, c4)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == c6 {
		e5 = c3
		e6 = c4
		e7 = c5
		e8 = c2
		e9 = c6
		goto y
	}
	goto w
cV:
	m.G0 = W + 16
	goto x
aL:
	kN = m.G1
	if kN == 2 {
		goto cW
	}
	fa = 0
	bJ = F
	aG = w
	c7 = 4087
cX:
	kW = m.G1
	if kW == 2 {
		goto cY
	}
	fb = O
cZ:
	k3 = m.G1
	if k3 == 0 {
		goto c0
	}
	bK = fa
c1:
	k5 = m.G1
	fc = 0
	if base.B2i32(k5 == fc)|base.B2i32(fb == fc) != 0 {
		goto c2
	}
	v = bK
c3:
	k8 = m.G1
	if k8 == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lk = m.G1
	if lk == 1 {
		j = F
		k = V
		l = bH
		n = aE
		o = G
		p = d
		q = aF
		r = 6
		goto a
	}
	bM = ff
	goto aM
cW:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 16
	kR = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(bI)))
	kT = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	fa = kV
	bJ = kS
	aG = kU
	c7 = kT
	goto cX
c5:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = 0
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bK
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 16
	ff = 0
	goto z
cY:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	fb = k2
	goto cZ
c0:
	k4 = *(*int32)(unsafe.Add(a, uint32(bJ+204)))
	bK = k4
	goto c1
c2:
	m.StepsLeft = b - 1
	k6 = Fn5862(m, bK, 50, 28)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		goto c5
	}
	v = k6
	goto c3
c4:
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(v+4))) = gl
	*(*int64)(unsafe.Add(a, uint32(v+12))) = gl
	*(*int32)(unsafe.Add(a, uint32(v+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = 12800
	pF = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(v+12))) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(v+4))) = pG
	*(*int32)(unsafe.Add(a, uint32(v+24))) = c7
	fd = bJ + 208
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(v+20))) = fe
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe + 1
	k9 = *(*int32)(unsafe.Add(a, uint32(v)))
	la = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k9&32767 | la<<15
	ff = v
	goto z
aN:
	fg = 0
	lm = m.G1
	if lm == 2 {
		goto c6
	}
	fh = fg
	bN = F
	c8 = bM
	aI = w
	c9 = V
c7:
	lw = m.G1
	if lw == 2 {
		goto c8
	}
	fi = fg
c9:
	lD = m.G1
	if lD == 0 {
		goto da
	}
	bO = fh
db:
	lF = m.G1
	fj = 0
	if base.B2i32(lF == fj)|base.B2i32(fi == fj) != 0 {
		goto dc
	}
	t = bO
dd:
	lI = m.G1
	if lI == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lU = m.G1
	if lU == 1 {
		j = F
		k = V
		l = bM
		n = aE
		o = G
		p = d
		q = aF
		r = 7
		goto a
	}
	da = fm
	goto aO
c6:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 20
	lq = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	fh = lv
	bN = lr
	c8 = lt
	aI = lu
	c9 = ls
	goto c7
df:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = 0
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bN
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bO
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 20
	fm = 0
	goto A
c8:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fi = lC
	goto c9
da:
	lE = *(*int32)(unsafe.Add(a, uint32(bN+204)))
	bO = lE
	goto db
dc:
	m.StepsLeft = b - 1
	lG = Fn5862(m, bO, 57, 36)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto df
	}
	t = lG
	goto dd
de:
	gm = 0
	*(*int64)(unsafe.Add(a, uint32(t+4))) = gm
	*(*int64)(unsafe.Add(a, uint32(t+12))) = gm
	*(*int32)(unsafe.Add(a, uint32(t+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(t))) = 14592
	pH = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(t+12))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(t+4))) = pI
	*(*int32)(unsafe.Add(a, uint32(t+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+28))) = c8
	*(*int32)(unsafe.Add(a, uint32(t+24))) = c9
	fk = bN + 208
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = fl
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(t)))
	lK = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = lJ&32767 | lK<<15
	fm = t
	goto A
aP:
	m.StepsLeft = b
	return da
aR:
	fp = *(*int32)(unsafe.Add(a, uint32(X+28)))
	fq = fp + 24
	lX = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = base.B2i32(X == fp)
	bR = fq
	bS = fr & db
	dc = fr
	bT = lX
	goto aS
aT:
	m.StepsLeft = b - 1
	lZ = Fn6219(m, bP, bT, bQ, w, bS)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		j = bP
		k = bR
		l = bQ
		n = bS
		o = X
		p = dc
		q = bT
		r = 8
		goto a
	}
	dd = lZ
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dd
	m.StepsLeft = b
	return X
aX:
	fu = J + 24
	l8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	bX = fu
	bY = l8
	goto aY
aZ:
	de = 1
	m.StepsLeft = b - 1
	ma = Fn6219(m, Y, bY, de, w, de)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == de {
		j = Y
		k = bX
		l = bY
		n = bU
		o = J
		p = bV
		q = bW
		r = 9
		goto a
	}
	df = ma
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(bX))) = df
	fv = J + 28
	md = *(*int32)(unsafe.Add(a, uint32(fv)))
	bZ = fv
	b0 = md
	goto a2
a3:
	dg = 1
	m.StepsLeft = b - 1
	mf = Fn6219(m, Y, b0, dg, w, dg)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == dg {
		j = Y
		k = bZ
		l = b0
		n = bU
		o = J
		p = bV
		q = bW
		r = 10
		goto a
	}
	dh = mf
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dh
	m.StepsLeft = b
	return J
a7:
	mj = base.B2i32(H == 0)
	if H == 0 {
		y = K
		z = mj
		A = di
		B = H
		x = s
		C = Z
		D = aa
		goto b
	}
	fx = s + 24
	mk = *(*int32)(unsafe.Add(a, uint32(fx)))
	b1 = fx
	b2 = mk
	goto a8
a9:
	m.StepsLeft = b - 1
	mm = Fn6391(m, K, b2, w)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		j = K
		k = b1
		l = b2
		n = H
		o = s
		p = Z
		q = aa
		r = 11
		goto a
	}
	dj = mm
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dj
	fy = s + 28
	mp = *(*int32)(unsafe.Add(a, uint32(fy)))
	aK = fy
	aL = mp
	goto bc
bd:
	m.StepsLeft = b - 1
	mr = Fn6391(m, K, aL, w)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		j = K
		k = aK
		l = aL
		n = H
		o = s
		p = Z
		q = aa
		r = 12
		goto a
	}
	dk = mr
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(aK))) = dk
	mu = *(*int32)(unsafe.Add(a, uint32(s)))
	fz = int32(uint32(mu)>>8)&127 - 90
	switch fz {
	case 0:
		goto dg
	case 1:
	default:
		y = fz
		z = aK
		A = aL
		B = H
		x = s
		C = Z
		D = aa
		goto b
	}
	mw = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = mw&-32513 | 23808
	m.StepsLeft = b
	return s
dg:
	mv = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = mv&-32513 | 23552
	m.StepsLeft = b
	return s
bh:
	aP = fA
	goto bi
bj:
	switch aP {
	case 0:
	case 1:
		dr = aM
		fL = aP
		goto bo
	default:
		y = aM
		z = aP
		A = ab
		B = aN
		x = L
		C = N
		D = aO
		goto b
	}
	mz = *(*int32)(unsafe.Add(a, uint32(aM+148)))
	b3 = mz
	b4 = N >> 15
	goto bk
bl:
	b5 = 0
	mB = m.G1
	if mB == 2 {
		goto dh
	}
	b6 = b3
	b7 = b4
	b8 = 16839862
	aR = b5
	fB = b5
di:
	mL = m.G1
	if mL == 2 {
		goto dj
	}
	dl = b5
dk:
	mS = m.G1
	if mS == 0 {
		goto dl
	}
	ac = fB
	fD = b5
dm:
	mW = m.G1
	if mW == 0 {
		goto dn
	}
do:
	mX = m.G1
	fE = 0
	if base.B2i32(mX == fE)|base.B2i32(dl == fE) != 0 {
		goto dp
	}
	dm = aR
dq:
	m0 = m.G1
	if m0 == 0 {
		goto dr
	}
	dn = b6
	do = b7
	dp = b8
ds:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(dl == 1) != 0 {
		goto dt
	}
B:
	m6 = m.G1
	if m6 == 0 {
		goto du
	}
C:
	ng = m.G1
	if ng == 1 {
		j = b3
		k = b4
		l = ab
		n = aN
		o = L
		p = N
		q = aO
		r = 13
		goto a
	}
	goto bm
dh:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 20
	mF = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	mH = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	b6 = mG
	b7 = mH
	b8 = mI
	aR = mJ
	fB = mK
	goto di
D:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = fK
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = fG
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = ac
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 20
	goto C
dj:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	dl = mR
	goto dk
dl:
	mT = m.G0
	fC = mT - 16
	m.G0 = fC
	m.StepsLeft = b - 1
	mU = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	ac = fC
	fD = base.B2i32(mV&-3 == 0)
	goto dm
dn:
	if fD != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aR
	goto do
dp:
	fF = 0
	m.StepsLeft = b - 1
	mY = Fn3994(m, fF, b6, b7, b8, aR)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		fG = b6
		fH = b7
		fI = b8
		fJ = aR
		fK = fF
		goto D
	}
	dm = mY
	goto dq
dr:
	m1 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dm
	m2 = *(*int32)(unsafe.Add(a, _consts[33]))
	dn = m2
	do = ac + 12
	dp = m1
	goto ds
dt:
	dq = 1
	m.StepsLeft = b - 1
	m4 = Fn8706(m, dp, dn, dq, do)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == dq {
		fG = dn
		fH = do
		fI = dp
		fJ = dm
		fK = dq
		goto D
	}
	goto B
du:
	m.G0 = ac + 16
	goto C
bn:
	m.StepsLeft = b
	return L
bp:
	nj = *(*int32)(unsafe.Add(a, uint32(dr+148)))
	b9 = nj
	ca = N >> 15
	goto bq
br:
	cb = 0
	nl = m.G1
	if nl == 2 {
		goto dv
	}
	cc = b9
	cd = ca
	ce = 16833066
	aU = cb
	fM = cb
dw:
	nv = m.G1
	if nv == 2 {
		goto dx
	}
	ds = cb
dy:
	nC = m.G1
	if nC == 0 {
		goto dz
	}
	ad = fM
	fO = cb
dA:
	nG = m.G1
	if nG == 0 {
		goto dB
	}
dC:
	nH = m.G1
	fP = 0
	if base.B2i32(nH == fP)|base.B2i32(ds == fP) != 0 {
		goto dD
	}
	dt = aU
dE:
	nK = m.G1
	if nK == 0 {
		goto dF
	}
	du = cc
	dv = cd
	dw = ce
dG:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(ds == 1) != 0 {
		goto dH
	}
E:
	nQ = m.G1
	if nQ == 0 {
		goto dI
	}
F:
	n0 = m.G1
	if n0 == 1 {
		j = b9
		k = ca
		l = ab
		n = aN
		o = L
		p = N
		q = aO
		r = 14
		goto a
	}
	goto bs
dv:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 20
	np = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(aT)))
	nr = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	cc = nq
	cd = nr
	ce = ns
	aU = nt
	fM = nu
	goto dw
G:
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = fV
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 4
	nW = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = fT
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = ad
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 20
	goto F
dx:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	ds = nB
	goto dy
dz:
	nD = m.G0
	fN = nD - 16
	m.G0 = fN
	m.StepsLeft = b - 1
	nE = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	ad = fN
	fO = base.B2i32(nF&-3 == 0)
	goto dA
dB:
	if fO != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aU
	goto dC
dD:
	fQ = 0
	m.StepsLeft = b - 1
	nI = Fn3994(m, fQ, cc, cd, ce, aU)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		fR = cc
		fS = cd
		fT = ce
		fU = aU
		fV = fQ
		goto G
	}
	dt = nI
	goto dE
dF:
	nL = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = dt
	nM = *(*int32)(unsafe.Add(a, _consts[33]))
	du = nM
	dv = ad + 12
	dw = nL
	goto dG
dH:
	dx = 1
	m.StepsLeft = b - 1
	nO = Fn8706(m, dw, du, dx, dv)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == dx {
		fR = du
		fS = dv
		fT = dw
		fU = dt
		fV = dx
		goto G
	}
	goto E
dI:
	m.G0 = ad + 16
	goto F
bt:
	m.StepsLeft = b
	return L
bv:
	dy = ae - 1
	switch dy {
	case 0:
	case 1:
		dF = aW
		f7 = dy
		f8 = ae
		f9 = aX
		dG = aY
		dH = af
		ga = aZ
		goto bA
	default:
		y = aW
		z = dy
		A = ae
		B = aX
		x = aY
		C = af
		D = aZ
		goto b
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aW+148)))
	cf = n3
	cg = af >> 15
	goto bw
bx:
	ch = 0
	n5 = m.G1
	if n5 == 2 {
		goto dJ
	}
	ci = cf
	cj = cg
	ck = 16839897
	a1 = ch
	fX = ch
dK:
	of = m.G1
	if of == 2 {
		goto dL
	}
	dz = ch
dM:
	om = m.G1
	if om == 0 {
		goto dN
	}
	ag = fX
	fZ = ch
dO:
	oq = m.G1
	if oq == 0 {
		goto dP
	}
dQ:
	or = m.G1
	f0 = 0
	if base.B2i32(or == f0)|base.B2i32(dz == f0) != 0 {
		goto dR
	}
	dA = a1
dS:
	ou = m.G1
	if ou == 0 {
		goto dT
	}
	dB = ci
	dC = cj
	dD = ck
dU:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(dz == 1) != 0 {
		goto dV
	}
H:
	oA = m.G1
	if oA == 0 {
		goto dW
	}
I:
	oK = m.G1
	if oK == 1 {
		j = cf
		k = cg
		l = ae
		n = aX
		o = aY
		p = af
		q = aZ
		r = 15
		goto a
	}
	goto by
dJ:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 20
	n9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(n9)))
	oa = *(*int32)(unsafe.Add(a, uint32(a0)))
	ob = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	od = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	oe = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	ci = oa
	cj = ob
	ck = oc
	a1 = od
	fX = oe
	goto dK
J:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = f6
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 4
	oG = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = f2
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = ag
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 20
	goto I
dL:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	dz = ol
	goto dM
dN:
	on = m.G0
	fY = on - 16
	m.G0 = fY
	m.StepsLeft = b - 1
	oo = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	ag = fY
	fZ = base.B2i32(op&-3 == 0)
	goto dO
dP:
	if fZ != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a1
	goto dQ
dR:
	f1 = 0
	m.StepsLeft = b - 1
	os = Fn3994(m, f1, ci, cj, ck, a1)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		f2 = ci
		f3 = cj
		f4 = ck
		f5 = a1
		f6 = f1
		goto J
	}
	dA = os
	goto dS
dT:
	ov = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dA
	ow = *(*int32)(unsafe.Add(a, _consts[33]))
	dB = ow
	dC = ag + 12
	dD = ov
	goto dU
dV:
	dE = 1
	m.StepsLeft = b - 1
	oy = Fn8706(m, dD, dB, dE, dC)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == dE {
		f2 = dB
		f3 = dC
		f4 = dD
		f5 = dA
		f6 = dE
		goto J
	}
	goto H
dW:
	m.G0 = ag + 16
	goto I
bz:
	m.StepsLeft = b
	return x
bB:
	oN = *(*int32)(unsafe.Add(a, uint32(dF+148)))
	dI = oN
	dJ = dH >> 15
	goto bC
bD:
	cl = 0
	oP = m.G1
	if oP == 2 {
		goto dX
	}
	cm = dI
	cn = dJ
	co = 16833101
	a4 = cl
	gb = cl
dY:
	oZ = m.G1
	if oZ == 2 {
		goto dZ
	}
	dK = cl
d0:
	o6 = m.G1
	if o6 == 0 {
		goto d1
	}
	ah = gb
	gd = cl
d2:
	pa = m.G1
	if pa == 0 {
		goto d3
	}
d4:
	pb = m.G1
	ge = 0
	if base.B2i32(pb == ge)|base.B2i32(dK == ge) != 0 {
		goto d5
	}
	dL = a4
d6:
	pe = m.G1
	if pe == 0 {
		goto d7
	}
	dM = cm
	dN = cn
	dO = co
d8:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(dK == 1) != 0 {
		goto d9
	}
K:
	pk = m.G1
	if pk == 0 {
		goto ea
	}
L:
	pu = m.G1
	if pu == 1 {
		j = dI
		k = dJ
		l = f8
		n = f9
		o = dG
		p = dH
		q = ga
		r = 16
		goto a
	}
	goto bE
dX:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 20
	oT = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(a3)))
	oV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	oY = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	cm = oU
	cn = oV
	co = oW
	a4 = oX
	gb = oY
	goto dY
M:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = gk
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = gg
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = ah
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 20
	goto L
dZ:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	dK = o5
	goto d0
d1:
	o7 = m.G0
	gc = o7 - 16
	m.G0 = gc
	m.StepsLeft = b - 1
	o8 = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	ah = gc
	gd = base.B2i32(o9&-3 == 0)
	goto d2
d3:
	if gd != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = a4
	goto d4
d5:
	gf = 0
	m.StepsLeft = b - 1
	pc = Fn3994(m, gf, cm, cn, co, a4)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		gg = cm
		gh = cn
		gi = co
		gj = a4
		gk = gf
		goto M
	}
	dL = pc
	goto d6
d7:
	pf = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dL
	pg = *(*int32)(unsafe.Add(a, _consts[33]))
	dM = pg
	dN = ah + 12
	dO = pf
	goto d8
d9:
	dP = 1
	m.StepsLeft = b - 1
	pi = Fn8706(m, dO, dM, dP, dN)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == dP {
		gg = dM
		gh = dN
		gi = dO
		gj = dL
		gk = dP
		goto M
	}
	goto K
ea:
	m.G0 = ah + 16
	goto L
bF:
	m.StepsLeft = b
	return dG
}
func Fn6286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, hh, hi, hj, hk, hl, x, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, d, D, E, aD, ak, dJ, b9, ca, dK, cb int32
	var cc, ar, a4, aE, S, hB, hC, hD, hE, hF, hG, hH, h, hI, hJ, dL int32
	var hK, a5, e, hL, dM, hM, hN, c, hO, dN, dO, dP, dQ, hP, dR, hQ int32
	var cd, ce, cf, cg, hR, hS, ch, dS, aF, a6, ci, hT, cj, dT, dU, dV int32
	var hU, ck, a7, hV, hW, dW, a8, a9, ba, cl, cm, hX, bb, hY, hZ, h0 int32
	var h1, h2, cn, h3, h4, h5, bc, dX, dY, h6, h7, h8, h9, ia, ib, ic int32
	var dZ, id, ie, d0, d1, ig, co, aG, d2, ih, ii, cp, ij, d3, ik, il int32
	var im, in, io, ip, iq, ir, is, cq, it, iu, iv, d4, d5, iw, g, ix int32
	var iy, cr, d6, iz, iA, d7, iB, iC, cs, d8, as, bd, at, f, iD, be int32
	var iE, iF, d9, iG, ea, eb, aH, aI, bf, iH, bg, iI, iJ, iK, iL, ct int32
	var iM, ec, ed, cu, iN, iO, ee, ef, eg, eh, aJ, aB, ei, ej, aK, ek int32
	var iP, el, em, iQ, en, T, A, P, iR, eo, bh, iS, iT, iU, iV, iW int32
	var iX, iY, cv, cw, iZ, cx, i0, i1, i2, i3, i4, ep, i5, i6, eq, er int32
	var i7, i8, i9, ja, jb, jc, jd, es, je, jf, et, jg, eu, bi, aL, jh int32
	var ji, ev, jj, jk, jl, jm, jn, jo, jp, jq, jr, ew, js, jt, ju, ex int32
	var jv, ey, bj, bk, jw, cy, bl, jx, au, jy, jz, jA, jB, jC, U, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, H, aM, cz, bm, cA, ez, eA, eB int32
	var cB, jM, jN, jO, jP, jQ, jR, jS, cC, jT, jU, eC, jV, jW, jX, eD int32
	var eE, jY, jZ, bn, bo, cD, cE, j0, eF, j1, j2, eG, j3, eH, j4, j5 int32
	var eI, j6, j7, j8, bp, cF, cG, cH, j9, ka, eJ, kb, eK, kc, eL, eM int32
	var eN, eO, eP, kd, ke, kf, kg, kh, ki, V, kj, kk, kl, km, W, X int32
	var Y, kn, eQ, bq, eR, cI, eS, eT, eU, eV, al, Z, eW, eX, eY, am int32
	var eZ, e0, ko, e1, e2, kp, e3, e4, B, an, av, aN, y, kq, e5, br int32
	var kr, ks, kt, ku, kv, kw, cJ, cK, kx, cL, ky, kz, kA, kB, kC, e6 int32
	var kD, kE, e7, e8, kF, kG, kH, kI, kJ, kK, kL, e9, kM, kN, fa, kO int32
	var fb, bs, aO, kP, kQ, fc, kR, kS, kT, kU, kV, kW, kX, kY, kZ, fd int32
	var k0, k1, k2, fe, k3, ff, bt, bu, k4, bv, cM, k5, aw, k6, k7, k8 int32
	var k9, la, aa, lb, lc, ld, le, lf, lg, lh, li, lj, I, aP, cN, bw int32
	var cO, fg, fh, fi, cP, lk, ll, lm, ln, lo, lp, lq, cQ, lr, ls, fj int32
	var lt, lu, lv, fk, fl, lw, lx, bx, by, cR, cS, ly, fm, lz, lA, fn int32
	var lB, fo, lC, lD, fp, lE, lF, lG, bz, cT, cU, cV, lH, lI, fq, lJ int32
	var fr, lK, fs, ft, fu, fv, fw, lL, lM, lN, lO, lP, lQ, ab, lR, lS int32
	var lT, lU, lV, fx, lW, fy, fz, ao, ap, i, lX, fA, w, bA, lY, bB int32
	var aC, lZ, l5, cW, l6, l7, l8, l9, ma, fB, mb, mc, fC, fD, md, me int32
	var mf, mg, mh, mi, mj, fE, mk, ml, fF, mm, fG, bC, aQ, mn, mo, fH int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, fI, my, mz, mA, fJ, mB, fK int32
	var bD, mC, aR, mD, ax, mE, mF, mG, mH, mI, ac, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, J, aS, cX, bE, cY, fL, fM, fN, cZ, mS, mT, mU int32
	var mV, mW, mX, mY, c0, mZ, m0, fO, m1, m2, m3, fP, fQ, m4, m5, bF int32
	var bG, c1, c2, m6, fR, m7, m8, fS, m9, fT, na, nb, fU, nc, nd, ne int32
	var bH, c3, c4, c5, nf, ng, fV, nh, fW, ni, fX, fY, fZ, f0, f1, nj int32
	var nk, nl, nm, nn, no, ad, np, nq, nr, ns, nt, c6, bI, nu, f2, nv int32
	var c7, c8, nw, f3, f4, aT, K, Q, R, nx, c9, f5, ny, bJ, nz, f6 int32
	var aU, nA, bK, da, nB, ay, nC, nD, nE, nF, nG, ae, nH, nI, nJ, nK int32
	var nL, nM, nN, nO, nP, L, aV, db, bL, dc, f7, f8, f9, dd, nQ, nR int32
	var nS, nT, nU, nV, nW, de, nX, nY, ga, nZ, n0, n1, gb, gc, n2, n3 int32
	var bM, bN, df, dg, n4, gd, n5, n6, ge, n7, gf, n8, n9, gg, oa, ob int32
	var oc, bO, dh, di, dj, od, oe, gh, of, gi, og, gj, gk, gl, gm, gn int32
	var oh, oi, oj, ok, ol, om, af, on, oo, op, oq, bP, aq, or, os, ot int32
	var bQ, ou, ov, ow, bR, ox, bS, oy, gp, aW, oz, bT, dk, oA, az, oB int32
	var oC, oD, oE, oF, ag, oG, oH, oI, oJ, oK, oL, oM, oN, oO, N, aX int32
	var dl, bU, dm, gq, gr, gs, dn, oP, oQ, oR, oS, oT, oU, oV, do, oW int32
	var oX, gt, oY, oZ, o0, gu, gv, o1, o2, bV, bW, dp, dq, o3, gw, o4 int32
	var o5, gx, o6, gy, o7, o8, gz, o9, pa, pb, bX, dr, ds, dt, pc, pd int32
	var gA, pe, gB, pf, gC, gD, gE, gF, gG, pg, ph, pi, pj, pk, pl, ah int32
	var pm, pn, po, pp, bY, aY, pq, pr, ps, bZ, pt, pu, gH, aZ, pv, b0 int32
	var pw, b1, px, gI, a0, gJ, du, dv, py, aA, pz, pA, pB, pC, pD, ai int32
	var pE, pF, pG, pH, pI, pJ, pK, pL, pM, O, a1, dw, b2, dx, gK, gL int32
	var gM, dy, pN, pO, pP, pQ, pR, pS, pT, dz, pU, pV, gN, pW, pX, pY int32
	var gO, gP, pZ, p0, b3, b4, dA, dB, p1, gQ, p2, p3, gR, p4, gS, p5 int32
	var p6, gT, p7, p8, p9, b5, dC, dD, dE, qa, qb, gU, qc, gV, qd, gW int32
	var gX, gY, gZ, g0, qe, qf, qg, qh, qi, qj, aj, qk, ql, qm, qn, b6 int32
	var a2, qo, qp, qq, b7, qr, qs, g1, dF, qt, qu, b8, qv, qw, qx, C int32
	var qy, g2, g3, qz, qA, g4, dG, g5, g6, g7, dH, g8, g9, ha, hb, qB int32
	var qC, dI, qD, qE, qF, F, qG, hc, hd, qH, qI, qJ, j, k, l, n int32
	var o, p, q, r, s, t, u, v, qK, qL, qM, qN, qO, qP, z, qQ int32
	var qR, qS int32
	var he, qT, qU, a3, hf, qV, qW, hg, qX, qY int64
	G = 0
	hh = m.G1
	if hh == 2 {
		goto B
	}
	d = l0
	D = l1
	E = l2
	aD = l3
	ak = l4
	dJ = G
	b9 = G
	ca = G
	dK = G
	cb = G
	cc = G
	ar = G
	a4 = G
	aE = G
	S = G
C:
	hB = m.G1
	if hB == 2 {
		goto D
	}
	h = G
E:
	hI = m.G1
	if hI == 0 {
		goto F
	}
	a5 = dJ
	e = dK
G:
	hL = m.G1
	dM = 0
	if base.B2i32(hL == dM)|base.B2i32(h == dM) != 0 {
		goto H
	}
	c = cb
I:
	hO = m.G1
	if hO == 0 {
		goto J
	}
	cd = a5
	ce = b9
	cf = ca
	cg = cc
K:
	hR = m.G1
	if hR == 0 {
		goto L
	}
	aF = aD
	a6 = cd
	ci = cg
M:
	hT = m.G1
	if hT == 0 {
		goto N
	}
	a8 = a6
	a9 = ce
	ba = cf
	cl = ci
	cm = a4
O:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	g = aE
Q:
	ix = m.G1
	if ix == 0 {
		goto R
	}
	as = aF
	bd = a8
	at = cl
	f = cm
S:
	iD = m.G1
	if iD == 0 {
		goto T
	}
	be = bd
U:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(h == 2) != 0 {
		goto V
	}
W:
	d9 = be
X:
	iG = m.G1
	if iG == 0 {
		goto Y
	}
	aH = d9
	aI = a9
	bf = ba
Z:
	iH = m.G1
	if iH == 0 {
		goto aa
	}
	bg = as
ab:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	iK = m.G1
	if iK == 0 {
		goto ae
	}
	ct = bg
af:
	iM = m.G1
	if iM == 0 {
		goto ag
	}
	ed = ct
ah:
	cu = ed
ai:
	iN = m.G1
	if iN == 0 {
		goto aj
	}
	ef = cu
	eg = aH
	eh = at
ak:
	aJ = ef
	aB = eg
	ei = aI
	ej = bf
	aK = eh
	ek = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = m.G1
	if iP == 0 {
		goto am
	}
	T = ei
	A = ej
	P = ek
an:
	iR = m.G1
	if iR == 0 {
		goto ao
	}
	cv = T
	cw = P
ap:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 4) != 0 {
		goto aq
	}
	ey = cv
ar:
	bj = ey
	bk = cw
h:
	jw = m.G1
	if jw == 0 {
		goto as
	}
	cy = bj
	bl = A
at:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 5) != 0 {
		goto au
	}
av:
	W = cy
	X = bl
	Y = bk
b:
	kn = m.G1
	if kn == 0 {
		goto aw
	}
	eS = aJ
	eT = aB
	eU = W
	eV = aK
ax:
	al = D
	Z = eS
	eW = eT
	eX = eU
	eY = X
	am = eV
	eZ = Y
	e0 = S
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = m.G1
	if ko == 0 {
		goto az
	}
	B = eW
	an = eX
	av = eY
	aN = eZ
	y = e0
aA:
	kq = m.G1
	if kq == 0 {
		goto aB
	}
	cJ = B
	cK = an
aC:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(h == 6) != 0 {
		goto aD
	}
	ff = cJ
aE:
	bt = ff
	bu = cK
i:
	k4 = m.G1
	if k4 == 0 {
		goto aF
	}
	bv = bt
	cM = av
aG:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(h == 7) != 0 {
		goto aH
	}
aI:
	lV = m.G1
	if lV == 0 {
		goto aJ
	}
	fy = bv
	fz = bu
aK:
	ao = fy
	ap = fz
	i = cM
c:
	lX = m.G1
	if lX == 0 {
		goto aL
	}
	w = ap
	bA = aN
aM:
	lY = m.G1
	if lY == 0 {
		goto aN
	}
	bB = ao
	aC = bA
aO:
	lZ = m.G1
	if lZ == 0 {
		goto aP
	}
aQ:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(h == 8) != 0 {
		goto aR
	}
	fK = bB
aS:
	bD = fK
j:
	mC = m.G1
	if mC == 0 {
		goto aT
	}
	aR = bD
aU:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(h == 9) != 0 {
		goto aV
	}
aW:
	nt = m.G1
	if nt == 0 {
		c7 = aR
		c8 = aC
		goto k
	}
	c6 = aR
	bI = aC
aX:
	nu = m.G1
	if nu == 0 {
		goto aY
	}
	c7 = c6
	c8 = bI
k:
	nw = m.G1
	if nw == 0 {
		goto aZ
	}
	f3 = Z
	f4 = c7
a0:
	aT = f3
	K = f4
	Q = am
	R = c8
a1:
	nx = m.G1
	if nx == 0 {
		goto a2
	}
	f5 = al
a3:
	ny = m.G1
	if ny != 0 {
		goto a4
	}
	bJ = base.B2i32(uint32(g) < 3904)
a5:
	nz = m.G1
	if nz == 0 {
		goto a6
	}
	bK = bJ
	da = aT
a7:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(h == 10) != 0 {
		goto a8
	}
a9:
	bP = bK
	aq = da
e:
	or = m.G1
	if or == 0 {
		goto ba
	}
	bQ = bP
bb:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(h == 11) != 0 {
		goto bc
	}
bd:
	ow = m.G1
	if ow != 0 {
		goto be
	}
	bR = base.B2i32(E == 0)
bf:
	ox = m.G1
	if ox == 0 {
		goto bg
	}
	bS = bR
bh:
	oy = m.G1
	if oy == 0 {
		goto bi
	}
	bT = bS
	dk = aq
bj:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(h == 12) != 0 {
		goto bk
	}
bl:
	bY = bT
	aY = dk
f:
	pq = m.G1
	if pq == 0 {
		goto bm
	}
	bZ = bY
bn:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(h == 13) != 0 {
		goto bo
	}
bp:
	gH = bZ
	aZ = aY
bq:
	pv = m.G1
	if pv != 0 {
		goto br
	}
	b0 = base.B2i32(f == 0)
bs:
	pw = m.G1
	if pw == 0 {
		goto bt
	}
	b1 = b0
bu:
	px = m.G1
	if px == 0 {
		goto bv
	}
	du = b1
	dv = aZ
bw:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(h == 14) != 0 {
		goto bx
	}
by:
	b6 = du
	a2 = dv
g:
	qo = m.G1
	if qo == 0 {
		goto bz
	}
	b7 = b6
bA:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(h == 15) != 0 {
		goto bB
	}
bC:
	g1 = b7
	dF = a2
bD:
	qt = m.G1
	if qt == 0 {
		goto bE
	}
	b8 = g1
bF:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(h == 16) != 0 {
		goto bG
	}
	C = dF
bH:
	qy = m.G1
	if qy == 0 {
		goto bI
	}
	g4 = b8
	dG = C
	g5 = K
	g6 = w
	g7 = i
	dH = Q
	g8 = R
	g9 = f
	ha = g
	hb = y
bJ:
	qB = m.G1
	if qB == 0 {
		goto bK
	}
	dI = g4
bL:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(h == 17) != 0 {
		goto bM
	}
	F = dG
bN:
	qG = m.G1
	if qG == 0 {
		goto bO
	}
d:
	qJ = m.G1
	if qJ == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 60
	hl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(x)))
	hn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(x)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(x)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ht = *(*int32)(unsafe.Add(a, uint32(x)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(x)+36))
	hv = *(*int32)(unsafe.Add(a, uint32(x)+40))
	hw = *(*int32)(unsafe.Add(a, uint32(x)+44))
	hx = *(*int32)(unsafe.Add(a, uint32(x)+48))
	hy = *(*int32)(unsafe.Add(a, uint32(x)+52))
	hz = *(*int32)(unsafe.Add(a, uint32(x)+56))
	hA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = hm
	D = hA
	E = hn
	aD = ho
	ak = hp
	dJ = hq
	b9 = hr
	ca = hs
	dK = ht
	cb = hu
	cc = hv
	ar = hw
	a4 = hx
	aE = hy
	S = hz
	goto C
a:
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = v
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 4
	qP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = u
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 60
	m.StepsLeft = b
	return 0
D:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	h = hH
	goto E
F:
	hJ = m.G0
	dL = hJ - 128
	m.G0 = dL
	hK = *(*int32)(unsafe.Add(a, uint32(d+204)))
	a5 = hK
	e = dL
	goto G
H:
	m.StepsLeft = b - 1
	hM = Fn5862(m, a5, 71, 68)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		j = D
		k = aD
		l = a5
		n = b9
		o = ca
		p = cb
		q = cc
		r = ar
		s = a4
		t = aE
		u = S
		v = 0
		goto a
	}
	c = hM
	goto I
J:
	he = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = he
	*(*int64)(unsafe.Add(a, uint32(c+12))) = he
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 18176
	qT = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = qT
	qU = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = qU
	dN = 1
	dO = d + 208
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = dP + dN
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hP & 32767
	dR = c + 20
	*(*int32)(unsafe.Add(a, uint32(dR))) = dP
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c+24))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+32))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+40))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+48))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+56))) = a3
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = 0
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	cd = hQ & 16
	ce = dR
	cf = dQ
	cg = dN
	goto K
L:
	if cd != 0 {
		goto d
	}
	if aD == 3777 {
		goto bQ
	}
	ch = aD
	dS = cg
bR:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = D
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ch
	aF = ch
	a6 = base.B2i32(D == 0)
	ci = dS
	goto M
bQ:
	hS = 2
	*(*uint8)(unsafe.Add(a, uint32(c - -64))) = uint8(hS)
	ch = 0
	dS = 3
	goto bR
N:
	if a6 != 0 {
		g4 = D
		dG = aF
		g5 = a6
		g6 = ce
		g7 = cf
		dH = ci
		g8 = ar
		g9 = a4
		ha = aE
		hb = S
		goto bJ
	}
	cj = 0
	dT = *(*int32)(unsafe.Add(a, uint32(d+128)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = base.B2i32(uint32(dU) < 2)
	if dV == cj {
		goto bS
	}
	ck = cj
bT:
	a7 = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	hV = base.B2i32(uint32(a7) < 2)
	if uint32(a7) < 2 {
		goto bU
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	dW = hW
bV:
	a8 = dW + ck
	a9 = a7
	ba = hV
	cl = ck
	cm = dV
	goto O
bS:
	hU = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	ck = hU
	goto bT
bU:
	dW = cj
	goto bV
P:
	bb = 0
	hY = m.G1
	if hY == 2 {
		goto bW
	}
	bc = a8
	dX = bb
	dY = bb
bX:
	h6 = m.G1
	if h6 == 2 {
		goto bY
	}
	dZ = bb
bZ:
	id = m.G1
	if id == 0 {
		goto b0
	}
	co = dX
	aG = dY
	d2 = bb
b1:
	ih = m.G1
	if ih == 0 {
		goto b2
	}
	cp = bc
b3:
	ij = m.G1
	d3 = 0
	if base.B2i32(ij == d3)|base.B2i32(dZ == d3) != 0 {
		goto b4
	}
b5:
	il = m.G1
	if il == 0 {
		goto b6
	}
b7:
	im = m.G1
	if im == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d5 = 1
	iw = m.G1
	if iw == d5 {
		j = D
		k = aF
		l = a8
		n = a9
		o = ba
		p = c
		q = cl
		r = ar
		s = cm
		t = aE
		u = S
		v = d5
		goto a
	}
	g = d4
	goto Q
bW:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	bc = h3
	dX = h5
	dY = h4
	goto bX
b9:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = co
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 12
	d4 = 0
	goto l
bY:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dZ = ic
	goto bZ
b0:
	ie = m.G0
	d0 = ie - 16
	m.G0 = d0
	d1 = 268369920 - bc
	ig = *(*int32)(unsafe.Add(a, _consts[2]))
	co = d1
	aG = d0
	d2 = base.B2i32(uint32(ig) <= uint32(d1))
	goto b1
b2:
	if d2 != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bc
	ii = *(*int32)(unsafe.Add(a, _consts[36]))
	cp = ii
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn3987(m, cp, 16890977, aG)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto b9
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m.G0 = aG + 16
	d4 = co<<4 | 15
	goto l
R:
	iy = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cr = *(*int32)(unsafe.Add(a, uint32(iy)))
	d6 = 0
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	if aF != 0 {
		goto ca
	}
	cs = d6
cb:
	d8 = 0
	as = base.B2i32(cs != d8) + base.B2i32(E != d8)
	bd = base.B2i32(iz&1 == d6)
	at = cr
	f = cs
	goto S
ca:
	iA = *(*int32)(unsafe.Add(a, uint32(cr)))
	d7 = 4
	iB = *(*int32)(unsafe.Add(a, uint32(cr+d7)))
	iC = *(*int32)(unsafe.Add(a, uint32(iA+iB<<2-d7)))
	cs = iC
	goto cb
T:
	if bd != 0 {
		d9 = bd
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = 16807773
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 14964
	be = e + 112
	goto U
V:
	m.StepsLeft = b - 1
	Fn6198(m, d, 17005200, be)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		j = D
		k = as
		l = be
		n = a9
		o = ba
		p = c
		q = at
		r = ar
		s = f
		t = g
		u = S
		v = 2
		goto a
	}
	goto W
Y:
	ea = at + 4
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aH = ea
	aI = eb
	bf = base.B2i32(as <= eb)
	goto Z
aa:
	if bf != 0 {
		ct = as
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = aI
	bg = e + 96
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn6337(m, d, 16969029, bg)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		j = D
		k = bg
		l = aH
		n = aI
		o = bf
		p = c
		q = at
		r = ar
		s = f
		t = g
		u = S
		v = 3
		goto a
	}
	goto ad
ae:
	iL = *(*int32)(unsafe.Add(a, uint32(aH)))
	cu = iL
	goto ai
ag:
	ec = aI - ct
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec
	ed = ec
	goto ah
aj:
	iO = *(*int32)(unsafe.Add(a, uint32(at)))
	ee = iO + cu<<2
	ef = ee
	eg = D
	eh = ee
	goto ak
am:
	el = 24
	em = *(*int32)(unsafe.Add(a, uint32(aB+el)))
	iQ = *(*int32)(unsafe.Add(a, uint32(em)))
	en = int32(uint32(iQ)>>8) & 127
	T = em
	A = en
	P = en - el
	goto an
ao:
	switch P {
	case 0:
		goto cc
	case 1:
		goto cd
	case 2:
		goto ce
	case 3:
		goto cf
	case 4:
		goto cg
	case 5:
		goto ch
	case 6:
		goto ci
	default:
	}
	eo = 16922070
	bh = A - 113
	switch bh {
	case 0:
		bj = eo
		bk = bh
		goto h
	case 1:
		goto cj
	default:
	}
	cv = eo
	cw = bh
	goto ap
cj:
	bj = 16917606
	bk = bh
	goto h
ch:
	iY = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iY
	X = A
	Y = P
	goto b
ci:
	iX = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iX
	X = A
	Y = P
	goto b
cc:
	iW = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iW
	X = A
	Y = P
	goto b
ce:
	iV = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iV
	X = A
	Y = P
	goto b
cd:
	iU = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iU
	X = A
	Y = P
	goto b
cg:
	iT = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iT
	X = A
	Y = P
	goto b
cf:
	iS = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iS
	X = A
	Y = P
	goto b
aq:
	cx = 0
	i0 = m.G1
	if i0 == 2 {
		goto ck
	}
	eq = cx
	er = cx
cl:
	i7 = m.G1
	if i7 == 2 {
		goto cm
	}
	es = cx
cn:
	je = m.G1
	if je == 0 {
		goto co
	}
	bi = eq
	aL = er
cp:
	jh = m.G1
	if jh == 0 {
		goto cq
	}
cr:
	ji = m.G1
	ev = 0
	if base.B2i32(ji == ev)|base.B2i32(es == ev) != 0 {
		goto cs
	}
ct:
	jk = m.G1
	if jk == 0 {
		goto cu
	}
cv:
	jl = m.G1
	if jl == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jv = m.G1
	if jv == 1 {
		j = D
		k = aJ
		l = aB
		n = cv
		o = A
		p = c
		q = aK
		r = cw
		s = f
		t = g
		u = S
		v = 4
		goto a
	}
	ey = ex
	goto ar
ck:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 8
	i4 = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	eq = i6
	er = i5
	goto cl
cx:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = aL
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bi
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 8
	ex = 0
	goto m
cm:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	es = jd
	goto cn
co:
	jf = m.G0
	et = jf - 16
	m.G0 = et
	if uint32(A) <= 111 {
		goto cy
	}
	eu = 0
cz:
	bi = eu
	aL = et
	goto cp
cy:
	jg = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[37])))
	eu = jg
	goto cz
cq:
	if bi != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4007(m, 16906799, aL)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cx
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.G0 = aL + 16
	ex = bi
	goto m
as:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bj
	cy = 0
	bl = e + 80
	goto at
au:
	au = 0
	jy = m.G1
	if jy == 2 {
		goto cA
	}
	H = d
	aM = au
	cz = 16818059
	bm = bl
	cA = au
	ez = au
	eA = au
	eB = au
	cB = au
cB:
	jM = m.G1
	if jM == 2 {
		goto cC
	}
	cC = au
cD:
	jT = m.G1
	if jT == 0 {
		goto cE
	}
	bn = aM
	bo = ez
	cD = eA
	cE = eB
cF:
	j0 = m.G1
	eF = 0
	if base.B2i32(j0 == eF)|base.B2i32(cC == eF) != 0 {
		goto cG
	}
	eG = bn
cH:
	j3 = m.G1
	if j3 == 0 {
		goto cI
	}
	bp = H
	cF = eG
	cG = cA
	cH = cB
cJ:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(cC == 1) != 0 {
		goto cK
	}
	eK = bp
cL:
	kc = m.G1
	if kc == 0 {
		goto cM
	}
n:
	km = m.G1
	if km == 1 {
		j = D
		k = aJ
		l = aB
		n = cy
		o = bl
		p = c
		q = aK
		r = bk
		s = f
		t = g
		u = S
		v = 5
		goto a
	}
	goto av
cA:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 36
	jC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(U)))
	jE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(U)+16))
	jH = *(*int32)(unsafe.Add(a, uint32(U)+20))
	jI = *(*int32)(unsafe.Add(a, uint32(U)+24))
	jJ = *(*int32)(unsafe.Add(a, uint32(U)+28))
	jK = *(*int32)(unsafe.Add(a, uint32(U)+32))
	jL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	H = jD
	aM = jL
	cz = jE
	bm = jF
	cA = jG
	ez = jH
	eA = jI
	eB = jJ
	cB = jK
	goto cB
o:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = eP
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(V))) = eL
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = eN
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = cD
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = cE
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = eO
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 36
	goto n
cC:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	cC = jS
	goto cD
cE:
	jU = m.G0
	eC = jU - 16
	m.G0 = eC
	if aM != 0 {
		goto cN
	}
	jW = *(*int32)(unsafe.Add(a, uint32(H+40)))
	jX = *(*int32)(unsafe.Add(a, uint32(H+36)))
	eD = jW - jX
	eE = H + 144
cO:
	jY = *(*int32)(unsafe.Add(a, uint32(eE)))
	jZ = *(*int32)(unsafe.Add(a, uint32(H+180)))
	bn = jZ
	bo = eC
	cD = eD
	cE = jY
	goto cF
cN:
	jV = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	eD = jV
	eE = aM + 8
	goto cO
cG:
	m.StepsLeft = b - 1
	j1 = Fn5026(m, bn)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		eL = H
		eM = bn
		eN = cA
		eO = cB
		eP = 0
		goto o
	}
	eG = j1
	goto cH
cI:
	eH = H + 240
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	j5 = j4 | 4096
	*(*uint16)(unsafe.Add(a, uint32(eH))) = uint16(j5)
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bm
	eI = H + 260
	j6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	j7 = *(*int32)(unsafe.Add(a, uint32(H+152)))
	j8 = *(*int32)(unsafe.Add(a, uint32(H+156)))
	bp = j8
	cF = eI
	cG = j6
	cH = j7
	goto cJ
cK:
	m.StepsLeft = b - 1
	ka = Fn3986(m, cG, cH, cE, cD, bp, cz, bm)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	kb = m.G1
	if kb == eJ {
		eL = bp
		eM = cF
		eN = cG
		eO = cH
		eP = eJ
		goto o
	}
	eK = ka
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(cF))) = eK
	m.G0 = bo + 16
	goto n
aw:
	eQ = aK - 4
	if W != -1 {
		goto cP
	}
	bq = 0
cQ:
	eR = bq + aJ
	cI = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if cI != 0 {
		aJ = eR
		aB = cI
		ei = bq
		ej = X
		aK = eQ
		ek = Y
		goto al
	}
	eS = eR
	eT = cI
	eU = bq
	eV = eQ
	goto ax
cP:
	bq = -4
	goto cQ
az:
	e1 = al + 24
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	kp = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = int32(uint32(kp) >> 8)
	e4 = e3 & 127
	B = e2
	an = e3
	av = e4
	aN = e1
	y = e4 - 25
	goto aA
aB:
	switch y {
	case 0:
		goto cR
	case 1:
		goto cS
	case 2:
		goto cT
	case 3:
		goto cU
	case 4:
		goto cV
	case 5:
		goto cW
	default:
	}
	e5 = 16922070
	br = av - 113
	switch br {
	case 0:
		bt = e5
		bu = br
		goto i
	case 1:
		goto cX
	default:
	}
	cJ = e5
	cK = br
	goto aC
cX:
	bt = 16917606
	bu = br
	goto i
cW:
	kw = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kw
	goto c
cS:
	kv = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kv
	goto c
cR:
	ku = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = ku
	goto c
cU:
	kt = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kt
	goto c
cT:
	ks = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = ks
	goto c
cV:
	kr = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kr
	goto c
aD:
	cL = 0
	ky = m.G1
	if ky == 2 {
		goto cY
	}
	e7 = cL
	e8 = cL
cZ:
	kF = m.G1
	if kF == 2 {
		goto c0
	}
	e9 = cL
c1:
	kM = m.G1
	if kM == 0 {
		goto c2
	}
	bs = e7
	aO = e8
c3:
	kP = m.G1
	if kP == 0 {
		goto c4
	}
c5:
	kQ = m.G1
	fc = 0
	if base.B2i32(kQ == fc)|base.B2i32(e9 == fc) != 0 {
		goto c6
	}
c7:
	kS = m.G1
	if kS == 0 {
		goto c8
	}
c9:
	kT = m.G1
	if kT == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k3 = m.G1
	if k3 == 1 {
		j = al
		k = Z
		l = cJ
		n = cK
		o = av
		p = c
		q = am
		r = aN
		s = f
		t = g
		u = y
		v = 6
		goto a
	}
	ff = fe
	goto aE
cY:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 8
	kC = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(e6)))
	kE = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e7 = kE
	e8 = kD
	goto cZ
db:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = aO
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = bs
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 8
	fe = 0
	goto p
c0:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	e9 = kL
	goto c1
c2:
	kN = m.G0
	fa = kN - 16
	m.G0 = fa
	if uint32(av) <= 111 {
		goto dc
	}
	fb = 0
dd:
	bs = fb
	aO = fa
	goto c3
dc:
	kO = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[37])))
	fb = kO
	goto dd
c4:
	if bs != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = av
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn4007(m, 16906799, aO)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		goto db
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	m.G0 = aO + 16
	fe = bs
	goto p
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bt
	bv = e - -64
	cM = 0
	goto aG
aH:
	aw = 0
	k6 = m.G1
	if k6 == 2 {
		goto de
	}
	I = d
	aP = aw
	cN = 16818093
	bw = bv
	cO = aw
	fg = aw
	fh = aw
	fi = aw
	cP = aw
df:
	lk = m.G1
	if lk == 2 {
		goto dg
	}
	cQ = aw
dh:
	lr = m.G1
	if lr == 0 {
		goto di
	}
	bx = aP
	by = fg
	cR = fh
	cS = fi
dj:
	ly = m.G1
	fm = 0
	if base.B2i32(ly == fm)|base.B2i32(cQ == fm) != 0 {
		goto dk
	}
	fn = bx
dl:
	lB = m.G1
	if lB == 0 {
		goto dm
	}
	bz = I
	cT = fn
	cU = cO
	cV = cP
dn:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(cQ == 1) != 0 {
		goto do
	}
	fr = bz
dp:
	lK = m.G1
	if lK == 0 {
		goto dq
	}
q:
	lU = m.G1
	if lU == 1 {
		j = al
		k = Z
		l = bv
		n = bu
		o = cM
		p = c
		q = am
		r = aN
		s = f
		t = g
		u = y
		v = 7
		goto a
	}
	goto aI
de:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 36
	la = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = *(*int32)(unsafe.Add(a, uint32(aa)))
	lc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	le = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	lg = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	lh = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	li = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	lj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	I = lb
	aP = lj
	cN = lc
	bw = ld
	cO = le
	fg = lf
	fh = lg
	fi = lh
	cP = li
	goto df
r:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = fw
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = fs
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = cS
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = fv
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 36
	goto q
dg:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	cQ = lq
	goto dh
di:
	ls = m.G0
	fj = ls - 16
	m.G0 = fj
	if aP != 0 {
		goto dr
	}
	lu = *(*int32)(unsafe.Add(a, uint32(I+40)))
	lv = *(*int32)(unsafe.Add(a, uint32(I+36)))
	fk = lu - lv
	fl = I + 144
ds:
	lw = *(*int32)(unsafe.Add(a, uint32(fl)))
	lx = *(*int32)(unsafe.Add(a, uint32(I+180)))
	bx = lx
	by = fj
	cR = fk
	cS = lw
	goto dj
dr:
	lt = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	fk = lt
	fl = aP + 8
	goto ds
dk:
	m.StepsLeft = b - 1
	lz = Fn5026(m, bx)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		fs = I
		ft = bx
		fu = cO
		fv = cP
		fw = 0
		goto r
	}
	fn = lz
	goto dl
dm:
	fo = I + 240
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	lD = lC | 4096
	*(*uint16)(unsafe.Add(a, uint32(fo))) = uint16(lD)
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = bw
	fp = I + 260
	lE = *(*int32)(unsafe.Add(a, uint32(fp)))
	lF = *(*int32)(unsafe.Add(a, uint32(I+152)))
	lG = *(*int32)(unsafe.Add(a, uint32(I+156)))
	bz = lG
	cT = fp
	cU = lE
	cV = lF
	goto dn
do:
	m.StepsLeft = b - 1
	lI = Fn3986(m, cU, cV, cS, cR, bz, cN, bw)
	a = m.M
	b = m.StepsLeft
	fq = 1
	lJ = m.G1
	if lJ == fq {
		fs = bz
		ft = cT
		fu = cU
		fv = cV
		fw = fq
		goto r
	}
	fr = lI
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(cT))) = fr
	m.G0 = by + 16
	goto q
aJ:
	fx = *(*int32)(unsafe.Add(a, uint32(aN)))
	lW = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = fx
	fz = int32(uint32(lW) >> 8)
	goto aK
aL:
	fA = ap & 127
	w = fA
	bA = base.B2i32(uint32(fA-24) < 7)
	goto aM
aN:
	if bA != 0 {
		c6 = ao
		bI = bA
		goto aX
	}
	bB = 16922070
	aC = w - 113
	goto aO
aP:
	switch aC {
	case 0:
		bD = bB
		goto j
	case 1:
		goto dt
	default:
	}
	goto aQ
dt:
	bD = 16917606
	goto j
aR:
	cW = 0
	l6 = m.G1
	if l6 == 2 {
		goto du
	}
	fC = cW
	fD = cW
dv:
	md = m.G1
	if md == 2 {
		goto dw
	}
	fE = cW
dx:
	mk = m.G1
	if mk == 0 {
		goto dy
	}
	bC = fC
	aQ = fD
dz:
	mn = m.G1
	if mn == 0 {
		goto dA
	}
dB:
	mo = m.G1
	fH = 0
	if base.B2i32(mo == fH)|base.B2i32(fE == fH) != 0 {
		goto dC
	}
dD:
	mq = m.G1
	if mq == 0 {
		goto dE
	}
dF:
	mr = m.G1
	if mr == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mB = m.G1
	if mB == 1 {
		j = al
		k = Z
		l = bB
		n = w
		o = i
		p = c
		q = am
		r = aC
		s = f
		t = g
		u = y
		v = 8
		goto a
	}
	fK = fJ
	goto aS
du:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fB)))
	mc = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = mc
	fD = mb
	goto dv
dH:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aQ
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = bC
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 8
	fJ = 0
	goto s
dw:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	fE = mj
	goto dx
dy:
	ml = m.G0
	fF = ml - 16
	m.G0 = fF
	if uint32(w) <= 111 {
		goto dI
	}
	fG = 0
dJ:
	bC = fG
	aQ = fF
	goto dz
dI:
	mm = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[37])))
	fG = mm
	goto dJ
dA:
	if bC != 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = w
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn4007(m, 16906799, aQ)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		goto dH
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	m.G0 = aQ + 16
	fJ = bC
	goto s
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bD
	aR = e + 48
	goto aU
aV:
	ax = 0
	mE = m.G1
	if mE == 2 {
		goto dK
	}
	J = d
	aS = ax
	cX = 16818059
	bE = aR
	cY = ax
	fL = ax
	fM = ax
	fN = ax
	cZ = ax
dL:
	mS = m.G1
	if mS == 2 {
		goto dM
	}
	c0 = ax
dN:
	mZ = m.G1
	if mZ == 0 {
		goto dO
	}
	bF = aS
	bG = fL
	c1 = fM
	c2 = fN
dP:
	m6 = m.G1
	fR = 0
	if base.B2i32(m6 == fR)|base.B2i32(c0 == fR) != 0 {
		goto dQ
	}
	fS = bF
dR:
	m9 = m.G1
	if m9 == 0 {
		goto dS
	}
	bH = J
	c3 = fS
	c4 = cY
	c5 = cZ
dT:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(c0 == 1) != 0 {
		goto dU
	}
	fW = bH
dV:
	ni = m.G1
	if ni == 0 {
		goto dW
	}
t:
	ns = m.G1
	if ns == 1 {
		j = al
		k = Z
		l = aR
		n = w
		o = i
		p = c
		q = am
		r = aC
		s = f
		t = g
		u = y
		v = 9
		goto a
	}
	goto aW
dK:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 36
	mI = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	mK = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	mM = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	mN = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	mO = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	mP = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	mQ = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	J = mJ
	aS = mR
	cX = mK
	bE = mL
	cY = mM
	fL = mN
	fM = mO
	fN = mP
	cZ = mQ
	goto dL
u:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = f1
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = fX
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = c1
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = c2
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = f0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 36
	goto t
dM:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	c0 = mY
	goto dN
dO:
	m0 = m.G0
	fO = m0 - 16
	m.G0 = fO
	if aS != 0 {
		goto dX
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(J+40)))
	m3 = *(*int32)(unsafe.Add(a, uint32(J+36)))
	fP = m2 - m3
	fQ = J + 144
dY:
	m4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m5 = *(*int32)(unsafe.Add(a, uint32(J+180)))
	bF = m5
	bG = fO
	c1 = fP
	c2 = m4
	goto dP
dX:
	m1 = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	fP = m1
	fQ = aS + 8
	goto dY
dQ:
	m.StepsLeft = b - 1
	m7 = Fn5026(m, bF)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		fX = J
		fY = bF
		fZ = cY
		f0 = cZ
		f1 = 0
		goto u
	}
	fS = m7
	goto dR
dS:
	fT = J + 240
	na = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	nb = na | 4096
	*(*uint16)(unsafe.Add(a, uint32(fT))) = uint16(nb)
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bE
	fU = J + 260
	nc = *(*int32)(unsafe.Add(a, uint32(fU)))
	nd = *(*int32)(unsafe.Add(a, uint32(J+152)))
	ne = *(*int32)(unsafe.Add(a, uint32(J+156)))
	bH = ne
	c3 = fU
	c4 = nc
	c5 = nd
	goto dT
dU:
	m.StepsLeft = b - 1
	ng = Fn3986(m, c4, c5, c2, c1, bH, cX, bE)
	a = m.M
	b = m.StepsLeft
	fV = 1
	nh = m.G1
	if nh == fV {
		fX = bH
		fY = c3
		fZ = c4
		f0 = c5
		f1 = fV
		goto u
	}
	fW = ng
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fW
	m.G0 = bG + 16
	goto t
aY:
	f2 = *(*int32)(unsafe.Add(a, uint32(c6+28)))
	nv = base.B2i32(f2 != -1)
	if f2 != -1 {
		c7 = nv
		c8 = bI
		goto k
	}
	aT = Z
	K = am
	Q = am + 4
	R = bI
	goto a1
aZ:
	f3 = Z + 4
	f4 = Z
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	c9 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if c9 != 0 {
		al = c9
		Z = aT
		eW = K
		eX = w
		eY = i
		am = Q
		eZ = R
		e0 = y
		goto ay
	}
	f5 = c9
	goto a3
a4:
	bJ = f5
	goto a5
a6:
	if bJ != 0 {
		bP = bJ
		aq = aT
		goto e
	}
	f6 = g & 14
	if f6 != 0 {
		bP = f6
		aq = aT
		goto e
	}
	aU = int32(uint32(g)>>4) - 243
	nA = base.B2i32(9 < uint32(aU))
	if 9 < uint32(aU) {
		bP = nA
		aq = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	bK = e + 32
	da = aU
	goto a7
a8:
	ay = 0
	nC = m.G1
	if nC == 2 {
		goto dZ
	}
	L = d
	aV = ay
	db = 16827396
	bL = bK
	dc = ay
	f7 = ay
	f8 = ay
	f9 = ay
	dd = ay
d0:
	nQ = m.G1
	if nQ == 2 {
		goto d1
	}
	de = ay
d2:
	nX = m.G1
	if nX == 0 {
		goto d3
	}
	bM = aV
	bN = f7
	df = f8
	dg = f9
d4:
	n4 = m.G1
	gd = 0
	if base.B2i32(n4 == gd)|base.B2i32(de == gd) != 0 {
		goto d5
	}
	ge = bM
d6:
	n7 = m.G1
	if n7 == 0 {
		goto d7
	}
	bO = L
	dh = ge
	di = dc
	dj = dd
d8:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(de == 1) != 0 {
		goto d9
	}
	gi = bO
ea:
	og = m.G1
	if og == 0 {
		goto eb
	}
v:
	oq = m.G1
	if oq == 1 {
		j = bK
		k = da
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 10
		goto a
	}
	goto a9
dZ:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 36
	nG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(ae)))
	nI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	nM = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	nN = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	nO = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	nP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	L = nH
	aV = nP
	db = nI
	bL = nJ
	dc = nK
	f7 = nL
	f8 = nM
	f9 = nN
	dd = nO
	goto d0
w:
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = gn
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 4
	om = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(af))) = gj
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = gl
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = dg
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = gm
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 36
	goto v
d1:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 4
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	de = nW
	goto d2
d3:
	nY = m.G0
	ga = nY - 16
	m.G0 = ga
	if aV != 0 {
		goto ec
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(L+40)))
	n1 = *(*int32)(unsafe.Add(a, uint32(L+36)))
	gb = n0 - n1
	gc = L + 144
ed:
	n2 = *(*int32)(unsafe.Add(a, uint32(gc)))
	n3 = *(*int32)(unsafe.Add(a, uint32(L+180)))
	bM = n3
	bN = ga
	df = gb
	dg = n2
	goto d4
ec:
	nZ = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	gb = nZ
	gc = aV + 8
	goto ed
d5:
	m.StepsLeft = b - 1
	n5 = Fn5026(m, bM)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		gj = L
		gk = bM
		gl = dc
		gm = dd
		gn = 0
		goto w
	}
	ge = n5
	goto d6
d7:
	gf = L + 240
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	n9 = n8 | 4096
	*(*uint16)(unsafe.Add(a, uint32(gf))) = uint16(n9)
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = bL
	gg = L + 260
	oa = *(*int32)(unsafe.Add(a, uint32(gg)))
	ob = *(*int32)(unsafe.Add(a, uint32(L+152)))
	oc = *(*int32)(unsafe.Add(a, uint32(L+156)))
	bO = oc
	dh = gg
	di = oa
	dj = ob
	goto d8
d9:
	m.StepsLeft = b - 1
	oe = Fn3986(m, di, dj, dg, df, bO, db, bL)
	a = m.M
	b = m.StepsLeft
	gh = 1
	of = m.G1
	if of == gh {
		gj = bO
		gk = dh
		gl = di
		gm = dj
		gn = gh
		goto w
	}
	gi = oe
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(dh))) = gi
	m.G0 = bN + 16
	goto v
ba:
	os = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	bQ = ot
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn6322(m, d, 15520, 16807955, bQ, g)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		j = bQ
		k = aq
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 11
		goto a
	}
	goto bd
be:
	bR = bQ
	goto bf
bg:
	if bR != 0 {
		gH = bR
		aZ = aq
		goto bq
	}
	bS = base.B2i32(uint32(E) < 3904)
	goto bh
bi:
	if bS != 0 {
		bY = bS
		aY = aq
		goto f
	}
	gp = E & 14
	if gp != 0 {
		bY = gp
		aY = aq
		goto f
	}
	aW = int32(uint32(E)>>4) - 243
	oz = base.B2i32(9 < uint32(aW))
	if 9 < uint32(aW) {
		bY = oz
		aY = aW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aW
	bT = e + 16
	dk = aW
	goto bj
bk:
	az = 0
	oB = m.G1
	if oB == 2 {
		goto ee
	}
	N = d
	aX = az
	dl = 16827396
	bU = bT
	dm = az
	gq = az
	gr = az
	gs = az
	dn = az
ef:
	oP = m.G1
	if oP == 2 {
		goto eg
	}
	do = az
eh:
	oW = m.G1
	if oW == 0 {
		goto ei
	}
	bV = aX
	bW = gq
	dp = gr
	dq = gs
ej:
	o3 = m.G1
	gw = 0
	if base.B2i32(o3 == gw)|base.B2i32(do == gw) != 0 {
		goto ek
	}
	gx = bV
el:
	o6 = m.G1
	if o6 == 0 {
		goto em
	}
	bX = N
	dr = gx
	ds = dm
	dt = dn
en:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(do == 1) != 0 {
		goto eo
	}
	gB = bX
ep:
	pf = m.G1
	if pf == 0 {
		goto eq
	}
x:
	pp = m.G1
	if pp == 1 {
		j = bT
		k = dk
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 12
		goto a
	}
	goto bl
ee:
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE - 36
	oF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(oF)))
	oG = *(*int32)(unsafe.Add(a, uint32(ag)))
	oH = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	oK = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	oL = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	oM = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	oN = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	oO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	N = oG
	aX = oO
	dl = oH
	bU = oI
	dm = oJ
	gq = oK
	gr = oL
	gs = oM
	dn = oN
	goto ef
y:
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = gG
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 4
	pl = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = gE
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = dq
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = gF
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 36
	goto x
eg:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	do = oV
	goto eh
ei:
	oX = m.G0
	gt = oX - 16
	m.G0 = gt
	if aX != 0 {
		goto er
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(N+40)))
	o0 = *(*int32)(unsafe.Add(a, uint32(N+36)))
	gu = oZ - o0
	gv = N + 144
es:
	o1 = *(*int32)(unsafe.Add(a, uint32(gv)))
	o2 = *(*int32)(unsafe.Add(a, uint32(N+180)))
	bV = o2
	bW = gt
	dp = gu
	dq = o1
	goto ej
er:
	oY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	gu = oY
	gv = aX + 8
	goto es
ek:
	m.StepsLeft = b - 1
	o4 = Fn5026(m, bV)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		gC = N
		gD = bV
		gE = dm
		gF = dn
		gG = 0
		goto y
	}
	gx = o4
	goto el
em:
	gy = N + 240
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(gy))))
	o8 = o7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(gy))) = uint16(o8)
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bU
	gz = N + 260
	o9 = *(*int32)(unsafe.Add(a, uint32(gz)))
	pa = *(*int32)(unsafe.Add(a, uint32(N+152)))
	pb = *(*int32)(unsafe.Add(a, uint32(N+156)))
	bX = pb
	dr = gz
	ds = o9
	dt = pa
	goto en
eo:
	m.StepsLeft = b - 1
	pd = Fn3986(m, ds, dt, dq, dp, bX, dl, bU)
	a = m.M
	b = m.StepsLeft
	gA = 1
	pe = m.G1
	if pe == gA {
		gC = bX
		gD = dr
		gE = ds
		gF = dt
		gG = gA
		goto y
	}
	gB = pd
	goto ep
eq:
	*(*int32)(unsafe.Add(a, uint32(dr))) = gB
	m.G0 = bW + 16
	goto x
bm:
	pr = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	bZ = ps
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn6322(m, d, 15520, 16807955, bZ, E)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		j = bZ
		k = aY
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 13
		goto a
	}
	goto bp
br:
	b0 = gH
	goto bs
bt:
	if b0 != 0 {
		g1 = b0
		dF = aZ
		goto bD
	}
	b1 = base.B2i32(uint32(f) < 3904)
	goto bu
bv:
	if b1 != 0 {
		b6 = b1
		a2 = aZ
		goto g
	}
	gI = f & 14
	if gI != 0 {
		b6 = gI
		a2 = aZ
		goto g
	}
	a0 = int32(uint32(f)>>4) - 243
	gJ = base.B2i32(9 < uint32(a0))
	if 9 < uint32(a0) {
		b6 = gJ
		a2 = a0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	du = gJ
	dv = a0
	goto bw
bx:
	aA = 0
	pz = m.G1
	if pz == 2 {
		goto et
	}
	O = d
	a1 = aA
	dw = 16827396
	b2 = e
	dx = aA
	gK = aA
	gL = aA
	gM = aA
	dy = aA
eu:
	pN = m.G1
	if pN == 2 {
		goto ev
	}
	dz = aA
ew:
	pU = m.G1
	if pU == 0 {
		goto ex
	}
	b3 = a1
	b4 = gK
	dA = gL
	dB = gM
ey:
	p1 = m.G1
	gQ = 0
	if base.B2i32(p1 == gQ)|base.B2i32(dz == gQ) != 0 {
		goto ez
	}
	gR = b3
eA:
	p4 = m.G1
	if p4 == 0 {
		goto eB
	}
	b5 = O
	dC = gR
	dD = dx
	dE = dy
eC:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(dz == 1) != 0 {
		goto eD
	}
	gV = b5
eE:
	qd = m.G1
	if qd == 0 {
		goto eF
	}
z:
	qn = m.G1
	if qn == 1 {
		j = du
		k = dv
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 14
		goto a
	}
	goto by
et:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 36
	pD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(ai)))
	pF = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	pI = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	pJ = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	pK = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	pL = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	pM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	O = pE
	a1 = pM
	dw = pF
	b2 = pG
	dx = pH
	gK = pI
	gL = pJ
	gM = pK
	dy = pL
	goto eu
A:
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = g0
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 4
	qj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = gY
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = dA
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = gZ
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm + 36
	goto z
ev:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	dz = pT
	goto ew
ex:
	pV = m.G0
	gN = pV - 16
	m.G0 = gN
	if a1 != 0 {
		goto eG
	}
	pX = *(*int32)(unsafe.Add(a, uint32(O+40)))
	pY = *(*int32)(unsafe.Add(a, uint32(O+36)))
	gO = pX - pY
	gP = O + 144
eH:
	pZ = *(*int32)(unsafe.Add(a, uint32(gP)))
	p0 = *(*int32)(unsafe.Add(a, uint32(O+180)))
	b3 = p0
	b4 = gN
	dA = gO
	dB = pZ
	goto ey
eG:
	pW = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	gO = pW
	gP = a1 + 8
	goto eH
ez:
	m.StepsLeft = b - 1
	p2 = Fn5026(m, b3)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		gW = O
		gX = b3
		gY = dx
		gZ = dy
		g0 = 0
		goto A
	}
	gR = p2
	goto eA
eB:
	gS = O + 240
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(gS))))
	p6 = p5 | 4096
	*(*uint16)(unsafe.Add(a, uint32(gS))) = uint16(p6)
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b2
	gT = O + 260
	p7 = *(*int32)(unsafe.Add(a, uint32(gT)))
	p8 = *(*int32)(unsafe.Add(a, uint32(O+152)))
	p9 = *(*int32)(unsafe.Add(a, uint32(O+156)))
	b5 = p9
	dC = gT
	dD = p7
	dE = p8
	goto eC
eD:
	m.StepsLeft = b - 1
	qb = Fn3986(m, dD, dE, dB, dA, b5, dw, b2)
	a = m.M
	b = m.StepsLeft
	gU = 1
	qc = m.G1
	if qc == gU {
		gW = b5
		gX = dC
		gY = dD
		gZ = dE
		g0 = gU
		goto A
	}
	gV = qb
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(dC))) = gV
	m.G0 = b4 + 16
	goto z
bz:
	qp = *(*int32)(unsafe.Add(a, uint32(d+128)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	b7 = qq
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn6322(m, d, 15520, 16807955, b7, f)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		j = b7
		k = a2
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 15
		goto a
	}
	goto bC
bE:
	qu = *(*int32)(unsafe.Add(a, uint32(d+204)))
	b8 = qu
	goto bF
bG:
	m.StepsLeft = b - 1
	qw = Fn5862(m, b8, 49, 28)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		j = b8
		k = dF
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 16
		goto a
	}
	C = qw
	goto bH
bI:
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(C+4))) = hf
	*(*int64)(unsafe.Add(a, uint32(C+12))) = hf
	*(*int32)(unsafe.Add(a, uint32(C+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = 12544
	qV = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(C+12))) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(C+4))) = qW
	*(*int32)(unsafe.Add(a, uint32(C+24))) = E
	*(*int32)(unsafe.Add(a, uint32(c+56))) = C
	g2 = d + 208
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = g3
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3 + 1
	qz = *(*int32)(unsafe.Add(a, uint32(C)))
	qA = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(C))) = qz&32767 | qA<<15
	goto d
bK:
	if E == 0 {
		goto d
	}
	if E != 3777 {
		qC = *(*int32)(unsafe.Add(a, uint32(d+204)))
		dI = qC
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(c - -64))) = uint8(dH)
	goto d
bM:
	m.StepsLeft = b - 1
	qE = Fn5862(m, dI, 49, 28)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		j = dI
		k = dG
		l = g5
		n = g6
		o = g7
		p = c
		q = dH
		r = g8
		s = g9
		t = ha
		u = hb
		v = 17
		goto a
	}
	F = qE
	goto bN
bO:
	hg = 0
	*(*int64)(unsafe.Add(a, uint32(F+4))) = hg
	*(*int64)(unsafe.Add(a, uint32(F+12))) = hg
	*(*int32)(unsafe.Add(a, uint32(F+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(F))) = 12544
	qX = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(F+12))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(F+4))) = qY
	*(*int32)(unsafe.Add(a, uint32(F+24))) = E
	*(*int32)(unsafe.Add(a, uint32(c+56))) = F
	hc = d + 208
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(F+20))) = hd
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd + 1
	qH = *(*int32)(unsafe.Add(a, uint32(F)))
	qI = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(F))) = qH&32767 | qI<<15
	goto d
bP:
	m.G0 = e + 128
	m.StepsLeft = b
	return c
}
func Fn6391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aH, aI, aJ, aK, aL, t, aM, aN, aO, aP, aQ, aR, f, i, g int32
	var ac, Q, R, aS, aT, aU, aV, aW, aX, aY, h, aZ, a0, w, a1, ad int32
	var a2, a3, x, a4, q, a5, D, a6, ae, a7, S, a8, E, a9, af, ba int32
	var r, T, bb, bc, ag, bd, be, F, bf, G, bg, bh, bi, bj, bk, y int32
	var bl, bm, bn, bo, bp, H, I, J, z, ah, bq, br, bs, bt, bu, bv int32
	var bw, U, bx, by, ai, bz, bA, u, aj, bB, bC, ak, al, bD, bE, V int32
	var bF, bG, bH, W, X, Y, bI, Z, bJ, bK, bL, am, an, ao, ap, aq int32
	var bM, bN, bO, bP, bQ, bR, A, bS, bT, bU, bV, ar, bW, bX, B, bY int32
	var as, bZ, b0, b1, aa, b2, K, b3, at, b4, L, s, b5, b6, b7, e int32
	var b8, ab, au, b9, ca, cb, N, j, cc, cd, ce, c, cf, av, aw, cg int32
	var ch, ci, O, cj, ax, ck, cl, d, cm, ay, cn, co, P, az, aA, aB int32
	var cp, aC, cq, cr, aD, cs, k, l, n, o, p, ct, cu, cv, cw, cx int32
	var cy, v, cz, cA, cB int32
	var aE, cC, cD, aF, cE, cF, aG, cG, cH int64
	_ = bJ
	C = 0
	aH = m.G1
	if aH == 2 {
		goto f
	}
	f = l0
	i = l1
	g = l2
	ac = C
	Q = C
	R = C
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	h = C
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	w = ac
k:
	a1 = m.G1
	ad = 0
	if base.B2i32(a1 == ad)|base.B2i32(h == ad) != 0 {
		goto l
	}
	x = Q
m:
	a4 = m.G1
	if a4 != 0 {
		goto n
	}
	q = base.B2i32(x == 0)
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	D = x
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	S = D
t:
	a8 = m.G1
	if a8 != 0 {
		goto u
	}
	E = base.B2i32(w&32512 != 15104)
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	r = E
	T = S
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = T
z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	ar = F
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	B = ar
E:
	bY = m.G1
	if B != 0 {
		goto F
	}
	as = 1
G:
	if as != 0 {
		goto H
	}
	K = B
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	L = r
	s = q
K:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	e = L
M:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	N = f
	j = K
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	c = N
Q:
	cf = m.G1
	if cf == 0 {
		goto R
	}
	O = e
S:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
	d = O
U:
	cm = m.G1
	if cm == 0 {
		goto V
	}
	P = c
	az = d
	aA = j
	aB = s
W:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
	aD = P
Y:
	cs = m.G1
	if cs == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = aM
	i = aR
	g = aN
	ac = aO
	Q = aP
	R = aQ
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = p
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	h = aY
	goto i
j:
	if i != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(i)))
		w = a0
		goto k
	}
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	a2 = Fn6331(m, f, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = f
		l = w
		n = Q
		o = R
		p = 0
		goto a
	}
	x = a2
	goto m
n:
	q = R
	goto o
p:
	if q != 0 {
		S = x
		goto t
	}
	D = x + 4
	goto q
r:
	m.StepsLeft = b - 1
	Fn6213(m, f, D, 16843089)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		k = f
		l = w
		n = D
		o = q
		p = ae
		goto a
	}
	goto s
u:
	E = w
	goto v
w:
	if E != 0 {
		P = f
		az = E
		aA = S
		aB = q
		goto W
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+148)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	r = af
	T = base.B2i32(ba != 45)
	goto x
y:
	if T != 0 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bc != 101 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bd = base.B2i32(ag == 0)
	if ag == 0 {
		ar = bd
		goto C
	}
b:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	F = be >> 15
	goto z
A:
	G = 0
	bg = m.G1
	if bg == 2 {
		goto aa
	}
	H = r
	I = F
	J = 16833037
	z = G
	ah = G
ab:
	bq = m.G1
	if bq == 2 {
		goto ac
	}
	U = G
ad:
	bx = m.G1
	if bx == 0 {
		goto ae
	}
	u = ah
	aj = G
af:
	bB = m.G1
	if bB == 0 {
		goto ag
	}
ah:
	bC = m.G1
	ak = 0
	if base.B2i32(bC == ak)|base.B2i32(U == ak) != 0 {
		goto ai
	}
	V = z
aj:
	bF = m.G1
	if bF == 0 {
		goto ak
	}
	W = H
	X = I
	Y = J
al:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(U == 1) != 0 {
		goto am
	}
c:
	bL = m.G1
	if bL == 0 {
		goto an
	}
d:
	bV = m.G1
	if bV == 1 {
		k = f
		l = r
		n = F
		o = q
		p = 2
		goto a
	}
	goto B
aa:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	H = bl
	I = bm
	J = bn
	z = bo
	ah = bp
	goto ab
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aq
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = am
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = u
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	goto d
ac:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	U = bw
	goto ad
ae:
	by = m.G0
	ai = by - 16
	m.G0 = ai
	m.StepsLeft = b - 1
	bz = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	u = ai
	aj = base.B2i32(bA == 2)
	goto af
ag:
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	goto ah
ai:
	al = 0
	m.StepsLeft = b - 1
	bD = Fn3994(m, al, H, I, J, z)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		am = H
		an = I
		ao = J
		ap = z
		aq = al
		goto e
	}
	V = bD
	goto aj
ak:
	bG = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = V
	bH = *(*int32)(unsafe.Add(a, _consts[33]))
	W = bH
	X = u + 12
	Y = bG
	goto al
am:
	Z = 1
	m.StepsLeft = b - 1
	bJ = Fn8706(m, Y, W, Z, X)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == Z {
		am = W
		an = X
		ao = Y
		ap = V
		aq = Z
		goto e
	}
	goto c
an:
	m.G0 = u + 16
	goto d
D:
	bX = *(*int32)(unsafe.Add(a, _consts[38]))
	B = bX
	goto E
F:
	as = bY
	goto G
H:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 3) != 0 {
		goto ao
	}
	aa = B
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
ar:
	K = aa
	goto I
ao:
	m.StepsLeft = b - 1
	b0 = Fn7933(m, 16957390, 2)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		k = f
		l = r
		n = B
		o = q
		p = 3
		goto a
	}
	aa = b0
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[38])) = aa
	goto ar
J:
	at = f + 204
	b4 = *(*int32)(unsafe.Add(a, uint32(at)))
	L = b4
	s = at
	goto K
L:
	m.StepsLeft = b - 1
	b6 = Fn5862(m, L, 50, 28)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = f
		l = L
		n = K
		o = s
		p = 4
		goto a
	}
	e = b6
	goto M
N:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aE
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12800
	cC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = cD
	*(*int32)(unsafe.Add(a, uint32(e+24))) = K
	ab = f + 208
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = au
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b9&32767 | ca<<15
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	N = cb
	j = ab
	goto O
P:
	m.StepsLeft = b - 1
	cd = Fn5862(m, N, 43, 36)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = N
		l = e
		n = j
		o = s
		p = 5
		goto a
	}
	c = cd
	goto Q
R:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aF
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	cE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = cF
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = av + aw
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aw
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = av
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ch&32767 | cg<<15
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	O = ci
	goto S
T:
	ax = 36
	m.StepsLeft = b - 1
	ck = Fn5862(m, O, ax, ax)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = c
		l = O
		n = j
		o = s
		p = 6
		goto a
	}
	d = ck
	goto U
V:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aG
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 9216
	cG = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = cH
	*(*int32)(unsafe.Add(a, uint32(d+32))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 140
	*(*int32)(unsafe.Add(a, uint32(d+24))) = i
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ay
	*(*int32)(unsafe.Add(a, uint32(j))) = ay + 1
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cn&32767 | co<<15
	m.StepsLeft = b
	return d
X:
	aC = 1
	m.StepsLeft = b - 1
	cq = Fn6219(m, P, i, 2, g, aC)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aC {
		k = P
		l = az
		n = aA
		o = aB
		p = 7
		goto a
	}
	aD = cq
	goto Y
Z:
	m.StepsLeft = b
	return aD
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gZ, g0, g1, g2, g3, x, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, v, aT, w, ao, d, dX, dY, dZ, A, d0 int32
	var B, C, d1, D, J, hj, hk, hl, hm, hn, ho, hp, e, hq, hr, bt int32
	var d2, hs, bu, F, bv, f, K, ht, d3, hu, hv, ap, hw, L, hx, bw int32
	var hy, hz, hA, bx, S, by, hB, hC, d4, hD, aq, hE, bz, hF, aU, hG int32
	var hH, hI, cP, hJ, d5, aV, hK, hL, hM, bA, hN, aW, hO, ae, hP, hQ int32
	var hR, hS, hT, U, hU, hV, hW, hX, hY, hZ, h0, h1, aX, cQ, bB, aY int32
	var d6, d7, d8, d9, h2, h3, h4, h5, h6, h7, h8, ea, h9, eb, ec, cR int32
	var bC, bD, aZ, ed, ee, ef, ia, eg, ib, eh, ic, bE, a0, cS, ei, id int32
	var ie, ig, ih, ii, ij, ej, ik, ek, el, il, im, em, en, in, io, ip int32
	var iq, ir, is, it, V, iu, iv, iw, ix, iy, eo, iz, a1, iA, ep, iB int32
	var iC, bF, iD, eq, er, cT, iE, bG, iF, iG, iH, es, et, cU, iI, ar int32
	var iJ, eu, ev, ew, bH, as, bI, iK, bJ, iL, iM, iN, ex, ey, bK, iO int32
	var cV, iP, ez, eA, cW, cX, iQ, iR, iS, bL, bM, iT, iU, iV, cY, iW int32
	var af, N, eB, c, iX, eC, eD, at, bN, au, iY, bO, cZ, iZ, av, eE int32
	var ag, W, ah, X, eF, G, O, aw, ax, i0, i1, bP, i2, i3, i4, c0 int32
	var i5, bQ, i6, i7, bR, i8, i9, ja, c1, jb, jc, eG, eH, jd, a2, bS int32
	var bT, je, eI, jf, jg, eJ, eK, eL, eM, jh, c2, eN, ji, jj, eO, jk int32
	var c3, c4, eP, c5, c6, jl, jm, ay, az, jn, eQ, eR, eS, eT, c7, a3 int32
	var a4, a5, jo, bU, eU, c8, a6, jp, jq, jr, eV, bV, bW, js, eW, jt int32
	var ju, a7, jv, ai, aA, c9, da, db, dc, dd, aj, de, df, dg, jw, bX int32
	var T, jx, aB, eX, ak, aC, Y, eY, bY, Z, bZ, jy, jz, b0, jA, jB int32
	var jC, b1, jD, eZ, e0, jE, b2, b3, a8, jF, e1, jG, jH, e2, e3, e4 int32
	var e5, jI, dh, e6, jJ, jK, e7, jL, di, dj, e8, dk, dl, jM, jN, aD int32
	var aE, jO, e9, fa, fb, fc, fd, b4, b5, b6, jP, b7, fe, b8, dm, jQ int32
	var jR, jS, ff, b9, ca, jT, fg, jU, jV, a9, jW, fh, ba, fi, fj, fk int32
	var fl, fm, fn, cb, fo, jX, bb, fp, bc, aF, fq, aa, ab, cc, cd, jY int32
	var jZ, ce, j0, j1, j2, dn, j3, cf, j4, fr, fs, j5, cg, ch, bd, j6 int32
	var ft, j7, j8, fu, fv, fw, fx, j9, do, fy, ka, kb, fz, kc, dp, dq int32
	var fA, dr, ds, kd, ke, aG, aH, kf, fB, fC, fD, fE, fF, dt, du, dv int32
	var kg, ci, fG, fH, dw, kh, al, aI, dx, P, dy, dz, dA, fI, dB, dC int32
	var dD, H, ki, cj, Q, kj, fJ, aJ, aK, am, fK, R, ck, cl, kk, kl int32
	var cm, km, kn, ko, dE, kp, dF, kq, kr, fL, fM, ks, be, cn, co, kt int32
	var fN, ku, kv, fO, fP, fQ, fR, kw, dG, fS, kx, ky, fT, kz, dH, fU int32
	var dI, kA, kB, aL, kC, fV, fW, fX, fY, fZ, cp, cq, kD, cr, f0, dJ int32
	var bf, kE, kF, kG, f1, cs, ct, kH, f2, kI, kJ, bg, kK, bh, bi, f3 int32
	var f4, f5, f6, f7, f8, f9, kL, ga, aM, aN, an, gb, ac, cu, cv, kM int32
	var kN, cw, kO, kP, kQ, dK, kR, cx, kS, gc, gd, kT, bj, cy, cz, kU int32
	var ge, kV, kW, gf, gg, gh, gi, kX, dL, gj, kY, kZ, gk, k0, dM, gl int32
	var dN, k1, k2, aO, k3, gm, gn, gp, gq, gr, cA, cB, k4, cC, gs, dO int32
	var bk, k5, k6, k7, gt, cD, cE, k8, gu, k9, la, bl, lb, aP, gv, gw int32
	var bm, gx, gy, gz, gA, cF, gB, cG, aQ, lc, gC, bn, aR, bo, gD, cH int32
	var ad, cI, ld, le, cJ, lf, lg, lh, dP, li, cK, lj, gE, gF, lk, bp int32
	var cL, cM, ll, gG, lm, ln, gH, gI, gJ, gK, lo, dQ, gL, lp, lq, gM int32
	var lr, dR, gN, dS, ls, lt, aS, lu, gO, gP, gQ, gR, gS, dT, dU, lv int32
	var cN, gT, gU, bq, lw, lx, ly, gV, dV, dW, lz, gW, lA, lB, cO, lC int32
	var gX, y, lD, gY, E, lE, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, lF, lG, lH, lI, lJ, lK, z, lL, lM, lN int32
	var br, bs int64
	I = 0
	gZ = m.G1
	if gZ == 2 {
		goto t
	}
	v = l0
	aT = l1
	w = l2
	ao = l3
	d = l4
	dX = I
	dY = I
	dZ = I
	A = I
	d0 = I
	B = I
	C = I
	d1 = I
	D = I
	J = I
u:
	hj = m.G1
	if hj == 2 {
		goto v
	}
	e = I
w:
	hq = m.G1
	if hq == 0 {
		goto x
	}
	bu = dX
	F = dY
	bv = dZ
	f = d0
	K = d1
y:
	ht = m.G1
	d3 = 0
	if base.B2i32(ht == d3)|base.B2i32(e == d3) != 0 {
		goto z
	}
	ap = bu
A:
	hw = m.G1
	if hw != 0 {
		goto B
	}
	L = ap + 2
C:
	hx = m.G1
	if hx == 0 {
		goto D
	}
	bw = aT
E:
	hy = m.G1
	if hy == 0 {
		goto F
	}
	bx = bw
	S = ao
	by = ap
G:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	aq = by
I:
	hE = m.G1
	if hE == 0 {
		goto J
	}
	bz = bx
K:
	hF = m.G1
	if hF == 0 {
		goto L
	}
	aU = bz
M:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	cP = aq
O:
	hJ = m.G1
	if hJ == 0 {
		bH = aU
		as = cP
		bI = F
		goto l
	}
	d5 = aU
	aV = cP
P:
	hK = m.G1
	if hK == 0 {
		goto Q
	}
	bA = d5
R:
	hN = m.G1
	if hN == 0 {
		goto S
	}
	aW = bA
T:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
V:
	iy = m.G1
	if iy == 0 {
		er = aW
		cT = aV
		goto W
	}
	eo = aW
X:
	iz = m.G1
	if iz != 0 {
		goto Y
	}
	a1 = f + 40
Z:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
	bF = aV
ab:
	iD = m.G1
	if bF != 0 {
		goto ac
	}
	eq = 1
ad:
	if eq == 0 {
		et = a1
		cU = bF
		goto ae
	}
	er = a1
	cT = bF
W:
	iE = m.G1
	if iE != 0 {
		goto af
	}
	bG = f + 44
ag:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
	es = cT
ai:
	et = bG
	cU = es
ae:
	iI = m.G1
	if iI == 0 {
		goto aj
	}
	ev = et
	ew = F
ak:
	bH = ev
	as = cU
	bI = ew
l:
	iK = m.G1
	if iK == 0 {
		goto al
	}
	bJ = bH
am:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
	ex = as
ao:
	ey = bJ
	bK = ex
ap:
	iO = m.G1
	if iO == 0 {
		goto aq
	}
	ez = ey
	eA = S
	cW = bK
	cX = bI
ar:
	iQ = m.G1
	if iQ == 0 {
		goto as
	}
	bL = ez
	bM = eA
at:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	cY = cW
av:
	iW = m.G1
	if iW == 0 {
		E = cY
		goto c
	}
	af = bL
	N = bM
	eB = cY
	c = cX
aw:
	iX = m.G1
	if iX == 0 {
		goto ax
	}
	at = eB
	bN = L
	au = K
ay:
	iY = m.G1
	if iY == 0 {
		goto az
	}
	av = af
	eE = at
	ag = bN
	W = A
	ah = B
	X = J
aA:
	eF = w
	G = eE
	O = C
	aw = au
	ax = D
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = m.G1
	if i0 == 0 {
		goto aC
	}
	bP = eF
aD:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(e == 8) != 0 {
		goto aE
	}
	c0 = bP
aF:
	i5 = m.G1
	if i5 != 0 {
		goto aG
	}
	bQ = base.B2i32(c0 <= 0)
aH:
	i6 = m.G1
	if i6 == 0 {
		goto aI
	}
	bR = bQ
aJ:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(e == 9) != 0 {
		goto aK
	}
	c1 = bR
aL:
	jb = m.G1
	if jb == 0 {
		goto aM
	}
	a2 = c1
	bS = aw
	bT = ax
aN:
	je = m.G1
	if je == 0 {
		goto aO
	}
	c5 = O
	c6 = bT
aP:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 10) != 0 {
		goto aQ
	}
aR:
	ay = c5
	az = c6
e:
	jn = m.G1
	if jn == 0 {
		goto aS
	}
	eS = bS
	eT = az
aT:
	c7 = a2
	a3 = ay
	a4 = eS
	a5 = eT
m:
	jo = m.G1
	if jo == 0 {
		goto aU
	}
	c8 = c7
	a6 = G
aV:
	jp = m.G1
	if jp == 0 {
		goto aW
	}
	bV = v
	bW = av
aX:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 11) != 0 {
		goto aY
	}
	a7 = a6
aZ:
	jv = m.G1
	if jv == 0 {
		goto a0
	}
	ai = bV
	aA = bW
	c9 = c8
	da = a7
	db = ag
	dc = W
	dd = ah
	aj = a3
	de = a4
	df = a5
	dg = X
a1:
	jw = m.G1
	if jw == 0 {
		goto a2
	}
	bX = c9
	T = N
a3:
	jx = m.G1
	if jx == 0 {
		goto a4
	}
	aB = bX
	eX = da
	ak = dd
	aC = de
a5:
	Y = eX
	eY = db
	bY = dc
	Z = df
	bZ = dg
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = m.G1
	if jy == 0 {
		goto a7
	}
	b0 = eY
a8:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 12) != 0 {
		goto a9
	}
	b1 = b0
ba:
	jD = m.G1
	if jD == 0 {
		goto bb
	}
	b2 = b1
	b3 = bY
	a8 = bZ
bc:
	jF = m.G1
	if jF == 0 {
		goto bd
	}
	dk = b3
	dl = Z
be:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(e == 13) != 0 {
		goto bf
	}
bg:
	aD = dk
	aE = dl
f:
	jO = m.G1
	if jO == 0 {
		goto bh
	}
	fb = b2
	fc = aD
bi:
	fd = fb
	b4 = fc
	b5 = aE
	b6 = a8
bj:
	jP = m.G1
	if jP == 0 {
		goto bk
	}
	b8 = Y
	dm = fd
bl:
	jQ = m.G1
	if jQ == 0 {
		goto bm
	}
	b9 = ai
	ca = aA
bn:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(e == 14) != 0 {
		goto bo
	}
	a9 = b8
bp:
	jW = m.G1
	if jW == 0 {
		goto bq
	}
	fh = b9
	ba = ca
	fi = aB
	fj = a9
	fk = dm
	fl = b4
	fm = ak
	fn = aC
	cb = b5
	fo = b6
br:
	jX = m.G1
	if jX == 0 {
		goto bs
	}
	bb = fh
	fp = fj
	bc = fk
	aF = fn
bt:
	fq = fi
	aa = fp
	ab = fl
	cc = fm
	cd = fo
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = m.G1
	if jY == 0 {
		goto bv
	}
	ce = fq
bw:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(e == 15) != 0 {
		goto bx
	}
	dn = ce
by:
	j3 = m.G1
	if j3 != 0 {
		goto bz
	}
	cf = base.B2i32(dn == 0)
bA:
	j4 = m.G1
	if j4 == 0 {
		goto bB
	}
	cg = cf
	ch = cc
	bd = cd
bC:
	j6 = m.G1
	if j6 == 0 {
		goto bD
	}
	dr = ab
	ds = ch
bE:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(e == 16) != 0 {
		goto bF
	}
bG:
	aG = dr
	aH = ds
g:
	kf = m.G1
	if kf == 0 {
		goto bH
	}
	fD = cg
	fE = aH
bI:
	fF = fD
	dt = aG
	du = fE
	dv = bd
bJ:
	kg = m.G1
	if kg == 0 {
		goto bK
	}
	fH = fF
	dw = aa
bL:
	kh = m.G1
	if kh == 0 {
		y = dw
		goto b
	}
	al = bb
	aI = ba
	dx = fH
	P = T
	dy = dw
	dz = bc
	dA = dt
	fI = du
	dB = aj
	dC = aF
	dD = cb
	H = dv
bM:
	ki = m.G1
	if ki == 0 {
		goto bN
	}
	cj = dx
	Q = fI
bO:
	kj = m.G1
	if kj == 0 {
		goto bP
	}
	fJ = dy
	aJ = dz
	aK = dA
	am = dD
bQ:
	fK = cj
	R = fJ
	ck = dB
	cl = dC
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = m.G1
	if kk == 0 {
		goto bS
	}
	cm = fK
bT:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(e == 17) != 0 {
		goto bU
	}
	dE = cm
bV:
	kp = m.G1
	if kp != 0 {
		goto bW
	}
	dF = base.B2i32(dE == 0)
bX:
	kq = m.G1
	if kq == 0 {
		goto bY
	}
	be = dF
	cn = ck
	co = cl
bZ:
	kt = m.G1
	if kt == 0 {
		goto b0
	}
	dI = cn
b1:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(e == 18) != 0 {
		goto b2
	}
b3:
	aL = dI
h:
	kC = m.G1
	if kC == 0 {
		goto b4
	}
	fX = aL
	fY = co
b5:
	fZ = be
	cp = fX
	cq = fY
b6:
	kD = m.G1
	if kD == 0 {
		goto b7
	}
	dJ = fZ
	bf = R
b8:
	kE = m.G1
	if kE == 0 {
		goto b9
	}
	cs = al
	ct = aI
ca:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 19) != 0 {
		goto cb
	}
	bg = bf
cc:
	kK = m.G1
	if kK == 0 {
		goto cd
	}
	bh = cs
	bi = ct
	f3 = dJ
	f4 = bg
	f5 = aJ
	f6 = aK
	f7 = cp
	f8 = cq
	f9 = am
ce:
	kL = m.G1
	if kL == 0 {
		goto cf
	}
	ga = f4
	aM = f6
	aN = f8
	an = f9
cg:
	gb = f3
	ac = ga
	cu = f5
	cv = f7
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = m.G1
	if kM == 0 {
		goto ci
	}
	cw = gb
cj:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(e == 20) != 0 {
		goto ck
	}
	dK = cw
cl:
	kR = m.G1
	if kR != 0 {
		goto cm
	}
	cx = base.B2i32(dK == 0)
cn:
	kS = m.G1
	if kS == 0 {
		goto co
	}
	bj = cx
	cy = cu
	cz = cv
cp:
	kU = m.G1
	if kU == 0 {
		goto cq
	}
	dN = cz
cr:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(e == 21) != 0 {
		goto cs
	}
ct:
	aO = dN
i:
	k3 = m.G1
	if k3 == 0 {
		goto cu
	}
	gp = cy
	gq = aO
cv:
	gr = bj
	cA = gp
	cB = gq
cw:
	k4 = m.G1
	if k4 == 0 {
		goto cx
	}
	dO = gr
	bk = ac
cy:
	k5 = m.G1
	if k5 == 0 {
		goto cz
	}
	cD = bh
	cE = bi
cA:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(e == 22) != 0 {
		goto cB
	}
	bl = bk
cC:
	lb = m.G1
	if lb == 0 {
		goto cD
	}
	aP = cD
	gv = cE
	gw = dO
	bm = P
	gx = bl
	gy = cA
	gz = aM
	gA = Q
	cF = cB
	gB = aN
	cG = an
	aQ = H
cE:
	lc = m.G1
	if lc == 0 {
		goto cF
	}
	gC = gx
	bn = gy
	aR = gA
	bo = gB
cG:
	gD = gv
	cH = gw
	ad = gC
	cI = gz
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = m.G1
	if ld == 0 {
		goto cI
	}
	cJ = gD
cJ:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(e == 23) != 0 {
		goto cK
	}
	dP = cJ
cL:
	li = m.G1
	if li != 0 {
		goto cM
	}
	cK = base.B2i32(dP == 0)
cN:
	lj = m.G1
	if lj == 0 {
		goto cO
	}
	bp = cK
	cL = cH
	cM = cI
cP:
	ll = m.G1
	if ll == 0 {
		goto cQ
	}
	dS = cM
cR:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(e == 24) != 0 {
		goto cS
	}
cT:
	aS = dS
j:
	lu = m.G1
	if lu == 0 {
		goto cU
	}
	gQ = cL
	gR = aS
cV:
	gS = bp
	dT = gQ
	dU = gR
cW:
	lv = m.G1
	if lv == 0 {
		goto cX
	}
	gU = gS
	bq = ad
cY:
	lw = m.G1
	if lw == 0 {
		goto cZ
	}
	dV = aP
	dW = gU
c0:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(e == 25) != 0 {
		goto c1
	}
	cO = bq
c2:
	lC = m.G1
	if cO != 0 {
		goto c3
	}
	gX = 1
c4:
	if gX == 0 {
		E = cO
		goto c
	}
	y = cO
b:
	lD = m.G1
	if lD != 0 {
		goto c5
	}
	gY = 0
c6:
	E = gY
c:
	lE = m.G1
	if lE == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 60
	g3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(x)))
	g5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(x)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(x)+32))
	hc = *(*int32)(unsafe.Add(a, uint32(x)+36))
	hd = *(*int32)(unsafe.Add(a, uint32(x)+40))
	he = *(*int32)(unsafe.Add(a, uint32(x)+44))
	hf = *(*int32)(unsafe.Add(a, uint32(x)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(x)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(x)+56))
	hi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	v = g4
	aT = hi
	w = g5
	ao = g6
	d = g7
	dX = g8
	dY = g9
	dZ = ha
	A = hb
	d0 = hc
	B = hd
	C = he
	d1 = hf
	D = hg
	J = hh
	goto u
a:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = u
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = t
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 60
	m.StepsLeft = b
	return 0
v:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	e = hp
	goto w
x:
	hr = m.G0
	bt = hr - 96
	m.G0 = bt
	d2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	hs = *(*int32)(unsafe.Add(a, uint32(d2+52)))
	bu = bt + 88
	F = d2
	bv = bt + 92
	f = bt
	K = hs
	goto y
z:
	m.StepsLeft = b - 1
	hu = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aT, bu, bv, F)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		g = v
		h = aT
		i = w
		j = ao
		k = bu
		l = F
		n = bv
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 0
		goto a
	}
	ap = hu
	goto A
B:
	L = bv
	goto C
D:
	switch L {
	case 0:
		af = aT
		N = ao
		eB = ap
		c = F
		goto aw
	default:
		E = ap
		goto c
	case 2:
	}
	bw = base.B2i32(ao == 0)
	goto E
F:
	if bw != 0 {
		ez = bw
		eA = ao
		cW = ap
		cX = F
		goto ar
	}
	br = 0
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = br
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = br
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = br
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = br
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = br
	hz = *(*int32)(unsafe.Add(a, uint32(f)+88))
	hA = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bx = f + 44
	S = hz
	by = hA
	goto G
H:
	m.StepsLeft = b - 1
	hC = Fn7187(m, bx, w, d, S, by)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	hD = m.G1
	if hD == d4 {
		g = v
		h = bx
		i = w
		j = S
		k = by
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = d4
		goto a
	}
	aq = hC
	goto I
J:
	if aq != 0 {
		E = aq
		goto c
	}
	bz = base.B2i32(w == 0)
	goto K
L:
	if bz != 0 {
		d5 = bz
		aV = aq
		goto P
	}
	aU = f + 84
	goto M
N:
	m.StepsLeft = b - 1
	hH = Fn7181(m, aU, d, 128, -1, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		g = v
		h = aU
		i = w
		j = S
		k = aq
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 2
		goto a
	}
	cP = hH
	goto O
Q:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = bs
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bs
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = bs
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bs
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bs
	hL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL+12)))
	bA = base.B2i32(1 < hM)
	goto R
S:
	if bA != 0 {
		eo = bA
		goto X
	}
	aW = f + 8
	goto T
U:
	ae = 0
	hP = m.G1
	if hP == 2 {
		goto c8
	}
	aX = d
	cQ = aW
	bB = ae
	aY = 127
	d6 = ae
	d7 = ae
	d8 = ae
	d9 = ae
c9:
	h2 = m.G1
	if h2 == 2 {
		goto da
	}
	ea = ae
db:
	h9 = m.G1
	if h9 == 0 {
		goto dc
	}
	cR = d6
	bC = d8
	bD = d9
dd:
	aZ = bB
	ed = aY
	ee = d7
	ef = ae
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia == 0 {
		goto df
	}
	bE = aZ
	a0 = ed
	cS = ee
	ei = ef
dg:
	id = m.G1
	if id == 0 {
		goto dh
	}
di:
	ik = m.G1
	ek = 0
	if base.B2i32(ik == ek)|base.B2i32(ea == ek) != 0 {
		goto dj
	}
d:
	im = m.G1
	if im == 0 {
		goto dk
	}
k:
	ix = m.G1
	if ix == 1 {
		g = v
		h = aW
		i = w
		j = S
		k = aV
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 3
		goto a
	}
	goto V
c8:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 32
	hT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(U)))
	hV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(U)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aX = hU
	cQ = hV
	bB = hW
	aY = hX
	d6 = h1
	d7 = hZ
	d8 = hY
	d9 = h0
	goto c9
dl:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = el
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = cS
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = cR
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 32
	goto k
da:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	ea = h8
	goto db
dc:
	if aY < bB {
		goto k
	}
	if 255 < bB {
		goto k
	}
	eb = 255
	if eb <= aY {
		goto dm
	}
	ec = aY
dn:
	cR = aX + 12
	bC = aX + 116
	bD = ec
	goto dd
dm:
	ec = eb
	goto dn
df:
	eg = int32(1) << (uint(aZ&7) % 32)
	ib = base.I32_div_s(aZ, int32(8))
	eh = ib + cQ
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	bE = eh
	a0 = aZ
	cS = eg
	ei = base.B2i32(eg&ic == 0)
	goto dg
dh:
	if ei != 0 {
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, _consts[39]))
	if ie == 3993 {
		goto d
	}
	m.StepsLeft = b - 1
	ig = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	if ih&-3 == 0 {
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cR)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii+11))))
	if ij&4 == 0 {
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bC)))
	if ej&67108864 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ej | 67108864
	goto di
dj:
	el = 0
	m.StepsLeft = b - 1
	Fn7169(m, aX, 16884265, el)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		goto dl
	}
	goto d
dk:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	en = cS | em
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(en)
	in = base.B2i32(a0 < bD)
	if a0 < bD {
		aZ = a0 + 1
		ed = in
		ee = en
		ef = em
		goto de
	}
	goto k
Y:
	a1 = eo
	goto Z
aa:
	ep = 1
	m.StepsLeft = b - 1
	iB = Fn7181(m, a1, d, 0, 127, ep)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == ep {
		g = v
		h = a1
		i = w
		j = S
		k = aV
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 4
		goto a
	}
	bF = iB
	goto ab
ac:
	eq = iD
	goto ad
af:
	bG = er
	goto ag
ah:
	m.StepsLeft = b - 1
	iG = Fn7186(m, bG, f, d)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		g = v
		h = bG
		i = w
		j = S
		k = cT
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 5
		goto a
	}
	es = iG
	goto ai
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+40))
	iJ = base.B2i32(ar == 0)
	if ar == 0 {
		bH = iJ
		as = cU
		bI = ar
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	Fn9843(m, eu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ar)
	a = m.M
	b = m.StepsLeft
	ev = eu
	ew = ar
	goto ak
al:
	if as != 0 {
		ey = bH
		bK = as
		goto ap
	}
	bJ = f + 44
	goto am
an:
	m.StepsLeft = b - 1
	iM = Fn7189(m, v, bJ, d)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		g = v
		h = bJ
		i = w
		j = S
		k = as
		l = bI
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 6
		goto a
	}
	ex = iM
	goto ao
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if cV == 0 {
		E = bK
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.StepsLeft = b - 1
	Fn9843(m, iP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, cV)
	a = m.M
	b = m.StepsLeft
	E = bK
	goto c
as:
	iR = *(*int32)(unsafe.Add(a, uint32(f)+92))
	iS = *(*int32)(unsafe.Add(a, uint32(f)+88))
	bL = iS
	bM = iR
	goto at
au:
	m.StepsLeft = b - 1
	iU = Fn7187(m, v, w, d, bL, bM)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		g = v
		h = bL
		i = w
		j = bM
		k = cW
		l = cX
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 7
		goto a
	}
	cY = iU
	goto av
ax:
	eC = -11
	if 14 < uint32(af) {
		E = eC
		goto c
	}
	eD = int32(1) << (uint(af) % 32)
	at = eC
	bN = eD
	au = eD & 28510
	goto ay
az:
	if au != 0 {
		ai = v
		aA = af
		c9 = w
		da = at
		db = bN
		dc = A
		dd = B
		aj = C
		de = au
		df = D
		dg = J
		goto a1
	}
	if N != 0 {
		goto do
	}
	bO = 256
dp:
	cZ = bN & 160
	if cZ != 0 {
		al = v
		aI = af
		dx = w
		P = N
		dy = at
		dz = cZ
		dA = A
		fI = B
		dB = C
		dC = au
		dD = D
		H = bO
		goto bM
	}
	if af != 12 {
		E = at
		goto c
	}
	iZ = base.B2i32(w == 0)
	if w == 0 {
		aP = v
		gv = iZ
		gw = w
		bm = N
		gx = at
		gy = cZ
		gz = A
		gA = B
		cF = C
		gB = au
		cG = D
		aQ = bO
		goto cE
	}
	av = c + 24
	eE = 0
	ag = c + 48
	W = d + 116
	ah = v + 8
	X = bO
	goto aA
do:
	bO = 128
	goto dp
aC:
	i1 = *(*int32)(unsafe.Add(a, uint32(av)))
	bP = i1
	goto aD
aE:
	m.StepsLeft = b - 1
	i3 = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, G, c)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		g = v
		h = av
		i = bP
		j = N
		k = G
		l = c
		n = ag
		o = W
		p = ah
		q = O
		r = aw
		s = ax
		t = X
		u = 8
		goto a
	}
	c0 = i3
	goto aF
aG:
	bQ = c0
	goto aH
aI:
	if bQ != 0 {
		c7 = bQ
		a3 = O
		a4 = aw
		a5 = ax
		goto m
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bR = i7
	goto aJ
aK:
	m.StepsLeft = b - 1
	i9 = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, G, 12, c)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		g = v
		h = av
		i = bR
		j = N
		k = G
		l = c
		n = ag
		o = W
		p = ah
		q = O
		r = aw
		s = ax
		t = X
		u = 9
		goto a
	}
	c1 = i9
	goto aL
aM:
	if c1 != 0 {
		goto dq
	}
dr:
	eG = int32(1) << (uint(G&7) % 32)
	eH = ah + int32(uint32(G)>>3)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	a2 = eH
	bS = eG
	bT = base.B2i32(eG&jd == 0)
	goto aN
dq:
	jc = base.B2i32(uint32(G) < uint32(X))
	if uint32(G) < uint32(X) {
		c7 = jc
		a3 = O
		a4 = aw
		a5 = ax
		goto m
	}
	goto dr
aO:
	if bT != 0 {
		ay = O
		az = bT
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, _consts[39]))
	jf = base.B2i32(eI == 3993)
	if eI == 3993 {
		ay = O
		az = jf
		goto e
	}
	jg = m.G0
	eJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if eJ != 0 {
		c2 = eJ
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(jg-16)+12)) = eK
	eL = 0
	eM = *(*int32)(unsafe.Add(a, uint32(eK+28)))
	if eM == eL {
		c2 = eL
		goto n
	}
	jh = *(*int32)(unsafe.Add(a, uint32(eM+12)))
	c2 = jh
n:
	eN = *(*int32)(unsafe.Add(a, uint32(c2+312)))
	ji = base.B2i32(eN&-3 == 0)
	if eN&-3 == 0 {
		ay = O
		az = ji
		goto e
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(jj+11))))
	jk = base.B2i32(eO&4 == 0)
	if eO&4 == 0 {
		ay = O
		az = jk
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(W)))
	c4 = c3 & 67108864
	if c4 != 0 {
		ay = c4
		az = c3
		goto e
	}
	eP = c3 | 67108864
	*(*int32)(unsafe.Add(a, uint32(W))) = eP
	c5 = c4
	c6 = eP
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn7169(m, d, 16884265, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		g = v
		h = av
		i = a2
		j = N
		k = G
		l = c
		n = ag
		o = W
		p = ah
		q = c5
		r = bS
		s = c6
		t = X
		u = 10
		goto a
	}
	goto aR
aS:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eR = bS | eQ
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(eR)
	eS = eR
	eT = eQ
	goto aT
aU:
	bU = G + 1
	eU = base.B2i32(bU != 256)
	if bU != 256 {
		eF = eU
		G = bU
		O = a3
		aw = a4
		ax = a5
		goto aB
	}
	c8 = eU
	a6 = bU
	goto aV
aW:
	if N == 0 {
		y = a6
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if jq == 1 {
		y = a6
		goto b
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if jr <= 1 {
		goto ds
	}
	eV = 0
dt:
	bV = v + 40
	bW = eV
	goto aX
ds:
	eV = 128
	goto dt
aY:
	eW = 1
	m.StepsLeft = b - 1
	jt = Fn7181(m, bV, d, bW, -1, eW)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == eW {
		g = bV
		h = bW
		i = c8
		j = N
		k = a6
		l = c
		n = ag
		o = W
		p = ah
		q = a3
		r = a4
		s = a5
		t = X
		u = 11
		goto a
	}
	a7 = jt
	goto aZ
a0:
	if a7 == 0 {
		y = a7
		goto b
	}
	E = a7
	goto c
a2:
	bX = base.B2i32(c9 == 0)
	T = ai + 8
	goto a3
a4:
	if bX != 0 {
		fh = ai
		ba = aA
		fi = bX
		fj = da
		fk = db
		fl = dc
		fm = dd
		fn = de
		cb = df
		fo = dg
		goto br
	}
	aB = c + 48
	eX = 0
	ak = d + 116
	aC = d + 12
	goto a5
a7:
	jz = *(*int32)(unsafe.Add(a, uint32(aB)))
	b0 = jz
	goto a8
a9:
	m.StepsLeft = b - 1
	jB = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, Y, aA, c)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		g = ai
		h = aA
		i = aB
		j = T
		k = Y
		l = c
		n = b0
		o = bY
		p = ak
		q = aj
		r = aC
		s = Z
		t = bZ
		u = 12
		goto a
	}
	b1 = jB
	goto ba
bb:
	if b1 != 0 {
		fd = b1
		b4 = bY
		b5 = Z
		b6 = bZ
		goto bj
	}
	eZ = int32(1) << (uint(Y&7) % 32)
	e0 = int32(uint32(Y)>>3) + T
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	b2 = eZ
	b3 = base.B2i32(eZ&jE == 0)
	a8 = e0
	goto bc
bd:
	if b3 != 0 {
		aD = b3
		aE = Z
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[39]))
	jG = base.B2i32(e1 == 3993)
	if e1 == 3993 {
		aD = jG
		aE = Z
		goto f
	}
	jH = m.G0
	e2 = *(*int32)(unsafe.Add(a, _consts[18]))
	if e2 != 0 {
		dh = e2
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(jH-16)+12)) = e3
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(e3+28)))
	if e5 == e4 {
		dh = e4
		goto o
	}
	jI = *(*int32)(unsafe.Add(a, uint32(e5+12)))
	dh = jI
o:
	e6 = *(*int32)(unsafe.Add(a, uint32(dh+312)))
	jJ = base.B2i32(e6&-3 == 0)
	if e6&-3 == 0 {
		aD = jJ
		aE = Z
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aC)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(jK+11))))
	jL = base.B2i32(e7&4 == 0)
	if e7&4 == 0 {
		aD = jL
		aE = Z
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	dj = di & 67108864
	if dj != 0 {
		aD = di
		aE = dj
		goto f
	}
	e8 = di | 67108864
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8
	dk = e8
	dl = dj
	goto be
bf:
	m.StepsLeft = b - 1
	Fn7169(m, d, 16884265, 0)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		g = ai
		h = aA
		i = aB
		j = T
		k = Y
		l = c
		n = b2
		o = dk
		p = ak
		q = aj
		r = aC
		s = dl
		t = a8
		u = 13
		goto a
	}
	goto bg
bh:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	fa = b2 | e9
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fa)
	fb = fa
	fc = e9
	goto bi
bk:
	b7 = Y + 1
	fe = base.B2i32(b7 != 256)
	if b7 != 256 {
		Y = b7
		eY = fe
		bY = b4
		Z = b5
		bZ = b6
		goto a6
	}
	b8 = b7
	dm = fe
	goto bl
bm:
	jR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if jR == 1 {
		y = b8
		goto b
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if jS <= 1 {
		goto du
	}
	ff = 0
dv:
	b9 = ai + 40
	ca = ff
	goto bn
du:
	ff = 128
	goto dv
bo:
	fg = 1
	m.StepsLeft = b - 1
	jU = Fn7181(m, b9, d, ca, -1, fg)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == fg {
		g = b9
		h = ca
		i = aB
		j = T
		k = b8
		l = c
		n = dm
		o = b4
		p = ak
		q = aj
		r = aC
		s = b5
		t = b6
		u = 14
		goto a
	}
	a9 = jU
	goto bp
bq:
	if a9 == 0 {
		y = a9
		goto b
	}
	E = a9
	goto c
bs:
	bb = d + 12
	fp = 0
	bc = c + 48
	aF = d + 116
	goto bt
bv:
	jZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	ce = jZ
	goto bw
bx:
	m.StepsLeft = b - 1
	j1 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, aa, ba, c)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		g = bb
		h = ba
		i = ce
		j = T
		k = aa
		l = c
		n = bc
		o = ab
		p = cc
		q = aj
		r = aF
		s = cb
		t = cd
		u = 15
		goto a
	}
	dn = j1
	goto by
bz:
	cf = dn
	goto bA
bB:
	if cf != 0 {
		fF = cf
		dt = ab
		du = cc
		dv = cd
		goto bJ
	}
	fr = int32(1) << (uint(aa&7) % 32)
	fs = int32(uint32(aa)>>3) + T
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	cg = fr
	ch = base.B2i32(fr&j5 == 0)
	bd = fs
	goto bC
bD:
	if ch != 0 {
		aG = ab
		aH = ch
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, _consts[39]))
	j7 = base.B2i32(ft == 3993)
	if ft == 3993 {
		aG = ab
		aH = j7
		goto g
	}
	j8 = m.G0
	fu = *(*int32)(unsafe.Add(a, _consts[18]))
	if fu != 0 {
		do = fu
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(j8-16)+12)) = fv
	fw = 0
	fx = *(*int32)(unsafe.Add(a, uint32(fv+28)))
	if fx == fw {
		do = fw
		goto p
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(fx+12)))
	do = j9
p:
	fy = *(*int32)(unsafe.Add(a, uint32(do+312)))
	ka = base.B2i32(fy&-3 == 0)
	if fy&-3 == 0 {
		aG = ab
		aH = ka
		goto g
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bb)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(kb+11))))
	kc = base.B2i32(fz&4 == 0)
	if fz&4 == 0 {
		aG = ab
		aH = kc
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aF)))
	dq = dp & 67108864
	if dq != 0 {
		aG = dq
		aH = dp
		goto g
	}
	fA = dp | 67108864
	*(*int32)(unsafe.Add(a, uint32(aF))) = fA
	dr = dq
	ds = fA
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn7169(m, d, 16884265, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		g = bb
		h = ba
		i = cg
		j = T
		k = aa
		l = c
		n = bc
		o = dr
		p = ds
		q = aj
		r = aF
		s = cb
		t = bd
		u = 16
		goto a
	}
	goto bG
bH:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	fC = fB | cg
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(fC)
	fD = fC
	fE = fB
	goto bI
bK:
	ci = aa + 1
	fG = base.B2i32(ci != 256)
	if ci != 256 {
		fq = fG
		aa = ci
		ab = dt
		cc = du
		cd = dv
		goto bu
	}
	fH = fG
	dw = ci
	goto bL
bN:
	cj = base.B2i32(dx == 0)
	Q = al + 8
	goto bO
bP:
	if cj != 0 {
		bh = al
		bi = aI
		f3 = cj
		f4 = dy
		f5 = dz
		f6 = dA
		f7 = dB
		f8 = dC
		f9 = dD
		goto ce
	}
	fJ = 0
	aJ = c + 48
	aK = d + 12
	am = d + 116
	goto bQ
bS:
	kl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cm = kl
	goto bT
bU:
	m.StepsLeft = b - 1
	kn = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, R, aI, c)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		g = al
		h = aI
		i = cm
		j = P
		k = R
		l = c
		n = aJ
		o = aK
		p = Q
		q = ck
		r = cl
		s = am
		t = H
		u = 17
		goto a
	}
	dE = kn
	goto bV
bW:
	dF = dE
	goto bX
bY:
	if dF == 0 {
		goto dw
	}
dx:
	fL = int32(1) << (uint(R&7) % 32)
	fM = Q + int32(uint32(R)>>3)
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	be = fM
	cn = base.B2i32(fL&ks == 0)
	co = fL
	goto bZ
dw:
	kr = base.B2i32(uint32(R) < uint32(H))
	if uint32(R) < uint32(H) {
		fZ = kr
		cp = ck
		cq = cl
		goto b6
	}
	goto dx
b0:
	if cn != 0 {
		aL = cn
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, _consts[39]))
	ku = base.B2i32(fN == 3993)
	if fN == 3993 {
		aL = ku
		goto h
	}
	kv = m.G0
	fO = *(*int32)(unsafe.Add(a, _consts[18]))
	if fO != 0 {
		dG = fO
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(kv-16)+12)) = fP
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, uint32(fP+28)))
	if fR == fQ {
		dG = fQ
		goto q
	}
	kw = *(*int32)(unsafe.Add(a, uint32(fR+12)))
	dG = kw
q:
	fS = *(*int32)(unsafe.Add(a, uint32(dG+312)))
	kx = base.B2i32(fS&-3 == 0)
	if fS&-3 == 0 {
		aL = kx
		goto h
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aK)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(ky+11))))
	kz = base.B2i32(fT&4 == 0)
	if fT&4 == 0 {
		aL = kz
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(am)))
	if dH&67108864 != 0 {
		aL = dH
		goto h
	}
	fU = dH | 67108864
	*(*int32)(unsafe.Add(a, uint32(am))) = fU
	dI = fU
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn7169(m, d, 16884265, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		g = al
		h = aI
		i = be
		j = P
		k = R
		l = c
		n = aJ
		o = aK
		p = Q
		q = dI
		r = co
		s = am
		t = H
		u = 18
		goto a
	}
	goto b3
b4:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	fW = co | fV
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(fW)
	fX = fV
	fY = fW
	goto b5
b7:
	cr = R + 1
	f0 = base.B2i32(cr != 256)
	if cr != 256 {
		fK = f0
		R = cr
		ck = cp
		cl = cq
		goto bR
	}
	dJ = f0
	bf = cr
	goto b8
b9:
	if P == 0 {
		y = bf
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if kF == 1 {
		y = bf
		goto b
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if kG <= 1 {
		goto dy
	}
	f1 = 0
dz:
	cs = al + 40
	ct = f1
	goto ca
dy:
	f1 = 128
	goto dz
cb:
	f2 = 1
	m.StepsLeft = b - 1
	kI = Fn7181(m, cs, d, ct, -1, f2)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == f2 {
		g = cs
		h = ct
		i = dJ
		j = P
		k = bf
		l = c
		n = aJ
		o = aK
		p = Q
		q = cp
		r = cq
		s = am
		t = H
		u = 19
		goto a
	}
	bg = kI
	goto cc
cd:
	if bg == 0 {
		y = bg
		goto b
	}
	E = bg
	goto c
cf:
	ga = 0
	aM = d + 12
	aN = c + 48
	an = d + 116
	goto cg
ci:
	kN = *(*int32)(unsafe.Add(a, uint32(aN)))
	cw = kN
	goto cj
ck:
	m.StepsLeft = b - 1
	kP = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, ac, bi, c)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		g = bh
		h = bi
		i = cw
		j = P
		k = ac
		l = c
		n = cu
		o = aM
		p = Q
		q = cv
		r = aN
		s = an
		t = H
		u = 20
		goto a
	}
	dK = kP
	goto cl
cm:
	cx = dK
	goto cn
co:
	if cx != 0 {
		gr = cx
		cA = cu
		cB = cv
		goto cw
	}
	gc = int32(1) << (uint(ac&7) % 32)
	gd = Q + int32(uint32(ac)>>3)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	bj = gd
	cy = gc
	cz = base.B2i32(gc&kT == 0)
	goto cp
cq:
	if cz != 0 {
		aO = cz
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, _consts[39]))
	kV = base.B2i32(ge == 3993)
	if ge == 3993 {
		aO = kV
		goto i
	}
	kW = m.G0
	gf = *(*int32)(unsafe.Add(a, _consts[18]))
	if gf != 0 {
		dL = gf
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(kW-16)+12)) = gg
	gh = 0
	gi = *(*int32)(unsafe.Add(a, uint32(gg+28)))
	if gi == gh {
		dL = gh
		goto r
	}
	kX = *(*int32)(unsafe.Add(a, uint32(gi+12)))
	dL = kX
r:
	gj = *(*int32)(unsafe.Add(a, uint32(dL+312)))
	kY = base.B2i32(gj&-3 == 0)
	if gj&-3 == 0 {
		aO = kY
		goto i
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(kZ+11))))
	k0 = base.B2i32(gk&4 == 0)
	if gk&4 == 0 {
		aO = k0
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if dM&67108864 != 0 {
		aO = dM
		goto i
	}
	gl = dM | 67108864
	*(*int32)(unsafe.Add(a, uint32(an))) = gl
	dN = gl
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn7169(m, d, 16884265, 0)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		g = bh
		h = bi
		i = bj
		j = P
		k = ac
		l = c
		n = cy
		o = aM
		p = Q
		q = dN
		r = aN
		s = an
		t = H
		u = 21
		goto a
	}
	goto ct
cu:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	gn = cy | gm
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(gn)
	gp = gn
	gq = gm
	goto cv
cx:
	cC = ac + 1
	gs = base.B2i32(H != cC)
	if H != cC {
		gb = gs
		ac = cC
		cu = cA
		cv = cB
		goto ch
	}
	dO = gs
	bk = cC
	goto cy
cz:
	if P != 0 {
		y = bk
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k6 == 1 {
		y = bk
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k7 <= 1 {
		goto dA
	}
	gt = 0
dB:
	cD = bh + 40
	cE = gt
	goto cA
dA:
	gt = 128
	goto dB
cB:
	gu = 1
	m.StepsLeft = b - 1
	k9 = Fn7181(m, cD, d, cE, -1, gu)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == gu {
		g = cD
		h = cE
		i = dO
		j = P
		k = bk
		l = c
		n = cA
		o = aM
		p = Q
		q = cB
		r = aN
		s = an
		t = H
		u = 22
		goto a
	}
	bl = k9
	goto cC
cD:
	if bl == 0 {
		y = bl
		goto b
	}
	E = bl
	goto c
cF:
	gC = 0
	bn = c + 48
	aR = d + 116
	bo = aP + 8
	goto cG
cI:
	le = *(*int32)(unsafe.Add(a, uint32(bn)))
	cJ = le
	goto cJ
cK:
	m.StepsLeft = b - 1
	lg = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, ad, 12, c)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		g = aP
		h = cJ
		i = cH
		j = bm
		k = ad
		l = c
		n = bn
		o = cI
		p = aR
		q = cF
		r = bo
		s = cG
		t = aQ
		u = 23
		goto a
	}
	dP = lg
	goto cL
cM:
	cK = dP
	goto cN
cO:
	if cK != 0 {
		gS = cK
		dT = cH
		dU = cI
		goto cW
	}
	gE = int32(1) << (uint(ad&7) % 32)
	gF = bo + int32(uint32(ad)>>3)
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	bp = gF
	cL = gE
	cM = base.B2i32(gE&lk == 0)
	goto cP
cQ:
	if cM != 0 {
		aS = cM
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, _consts[39]))
	lm = base.B2i32(gG == 3993)
	if gG == 3993 {
		aS = lm
		goto j
	}
	ln = m.G0
	gH = *(*int32)(unsafe.Add(a, _consts[18]))
	if gH != 0 {
		dQ = gH
		goto s
	}
	gI = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ln-16)+12)) = gI
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, uint32(gI+28)))
	if gK == gJ {
		dQ = gJ
		goto s
	}
	lo = *(*int32)(unsafe.Add(a, uint32(gK+12)))
	dQ = lo
s:
	gL = *(*int32)(unsafe.Add(a, uint32(dQ+312)))
	lp = base.B2i32(gL&-3 == 0)
	if gL&-3 == 0 {
		aS = lp
		goto j
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(lq+11))))
	lr = base.B2i32(gM&4 == 0)
	if gM&4 == 0 {
		aS = lr
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dR&67108864 != 0 {
		aS = dR
		goto j
	}
	gN = dR | 67108864
	*(*int32)(unsafe.Add(a, uint32(aR))) = gN
	dS = gN
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn7169(m, d, 16884265, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		g = aP
		h = bp
		i = cL
		j = bm
		k = ad
		l = c
		n = bn
		o = dS
		p = aR
		q = cF
		r = bo
		s = cG
		t = aQ
		u = 24
		goto a
	}
	goto cT
cU:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	gP = gO | cL
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gP)
	gQ = gP
	gR = gO
	goto cV
cX:
	cN = ad + 1
	gT = base.B2i32(aQ != cN)
	if aQ != cN {
		gD = gT
		cH = dT
		ad = cN
		cI = dU
		goto cH
	}
	gU = gT
	bq = cN
	goto cY
cZ:
	if bm != 0 {
		y = bq
		goto b
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if lx == 1 {
		y = bq
		goto b
	}
	ly = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ly <= 1 {
		goto dC
	}
	gV = 0
dD:
	dV = aP + 40
	dW = gV
	goto c0
dC:
	gV = 128
	goto dD
c1:
	gW = 1
	m.StepsLeft = b - 1
	lA = Fn7181(m, dV, d, dW, -1, gW)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == gW {
		g = dV
		h = dW
		i = dT
		j = bm
		k = bq
		l = c
		n = bn
		o = dU
		p = aR
		q = cF
		r = bo
		s = cG
		t = aQ
		u = 25
		goto a
	}
	cO = lA
	goto c2
c3:
	gX = lC
	goto c4
c5:
	gY = y
	goto c6
c7:
	m.G0 = f + 96
	m.StepsLeft = b
	return E
}
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gK, kW, kX, K, dN, gL, dO, dP, dQ, s, bG, cJ, gM, cK, gN, ai int64
	var gO, B, gP, gQ, gR, cL, dR, gS, gT, dS, gU, gV, dT, bH, gW, a3 int64
	var gX, gY, cM, dU, gZ, g0, dV, g1, g2, dW, bI, g3, g4, bk, g5, g6 int64
	var dX, g7, dY, a4, kY, g8, dZ, kZ, V, bl, x, k0, aI, a5, bJ, cN int64
	var g9, cO, ha, aj, hb, aJ, hc, k1, ak, W, X, hd, he, f, g int64
	var cP, k2, k3, k4, k5, k6, P, k7, k8, k9, la, lb, lc, ld, le, lf int32
	var hf, u, a6, aK, Y, d, hg, d0, aL, lg, lh, li, lj, lk, ll, lm int32
	var e, ln, lo, hh, c, cQ, lp, hi, d1, hj, hk, lq, hl, hm, d2, hn int32
	var ho, lr, hp, d3, hq, hr, ls, hs, d4, ht, hu, lt, hv, cR, hw, d5 int32
	var lu, hx, d6, d7, d8, y, L, lv, hy, lw, lx, N, ly, lz, hz, lA int32
	var A, lB, d9, lC, lD, hA, lE, lF, C, hB, hC, lG, hD, hE, hF, ea int32
	var H, lH, eb, lI, lJ, lK, lL, lM, ec, lN, lO, lP, cS, bm, hG, lQ int32
	var lR, lS, lT, lU, lV, lW, hH, lX, lY, hI, bn, lZ, hJ, l6, l7, aM int32
	var l8, hK, hL, l9, ma, ed, hM, cT, ee, bK, ef, hN, hO, mb, eg, mc int32
	var hP, eh, md, me, mf, mg, mh, mi, ei, mj, mk, ml, hQ, mm, cU, mn int32
	var mo, cV, mp, bL, mq, mr, ms, mt, mu, al, mv, mw, mx, my, mz, mA int32
	var mB, mC, mD, bM, ej, ek, el, em, en, hR, eo, ep, mE, mF, mG, mH int32
	var mI, mJ, mK, eq, mL, mM, er, aN, mN, hS, mO, mP, es, mQ, hT, hU int32
	var a7, hV, et, eu, ev, mR, mS, ew, ex, ey, cW, ez, eA, mT, mU, hW int32
	var mV, hX, mW, hY, hZ, h0, h1, mX, mY, mZ, m0, m1, m2, am, m3, m4 int32
	var m5, h2, m6, bo, m7, a8, h3, m8, h4, an, Z, ao, m9, bN, bO, bP int32
	var na, h5, cX, I, v, w, nb, nc, nd, cY, ne, nf, ng, h6, nh, a9 int32
	var h7, h8, D, cZ, ni, h9, ia, ib, eB, nj, eC, nk, nl, nm, nn, no int32
	var eD, np, nq, nr, c0, bp, ic, ns, nt, nu, nv, nw, nx, ny, id, nz int32
	var nA, ie, bq, nB, ig, nC, nD, aO, nE, ih, ii, nF, nG, eE, ij, c1 int32
	var eF, bQ, eG, ik, il, nH, eH, nI, im, eI, nJ, nK, nL, nM, nN, nO int32
	var eJ, nP, nQ, nR, in, nS, c2, nT, nU, c3, nV, bR, nW, nX, nY, nZ int32
	var n0, ap, n1, n2, n3, n4, n5, n6, n7, n8, n9, bS, eK, eL, eM, eN int32
	var eO, io, eP, eQ, oa, ob, oc, od, oe, of, og, eR, oh, oi, eS, aP int32
	var oj, ip, ok, ol, eT, om, iq, ir, ba, is, eU, eV, eW, on, oo, eX int32
	var eY, eZ, c4, e0, e1, op, oq, it, or, iu, os, iv, iw, ix, iy, ot int32
	var ou, ov, ow, ox, oy, aq, oz, oA, oB, iz, oC, aQ, oD, iA, iB, oE int32
	var iC, e2, iD, br, bs, oF, ar, iE, Q, oG, oH, oI, iF, oJ, bb, iG int32
	var iH, J, c5, oK, iI, iJ, iK, e3, oL, e4, oM, oN, oO, oP, oQ, e5 int32
	var oR, oS, oT, c6, bt, iL, oU, oV, oW, oX, oY, oZ, o0, iM, o1, o2 int32
	var iN, bu, o3, iO, o4, o5, aR, o6, iP, iQ, o7, o8, e6, iR, c7, e7 int32
	var bT, e8, iS, iT, o9, e9, pa, iU, fa, pb, pc, pd, pe, pf, pg, fb int32
	var ph, pi, pj, iV, pk, c8, pl, pm, c9, pn, bU, po, pp, pq, pr, ps int32
	var as, pt, pu, pv, pw, px, py, pz, pA, pB, bV, fc, fd, fe, ff, fg int32
	var iW, fh, fi, pC, pD, pE, pF, pG, pH, pI, fj, pJ, pK, fk, aS, pL int32
	var iX, pM, pN, fl, pO, iY, iZ, bc, i0, fm, fn, fo, pP, pQ, fp, fq int32
	var fr, da, fs, ft, pR, pS, i1, pT, i2, pU, i3, i4, i5, i6, pV, pW int32
	var pX, pY, pZ, p0, at, p1, p2, p3, i7, p4, aT, p5, i8, i9, p6, ja int32
	var fu, jb, bW, bX, p7, bv, bw, bx, p8, db, dc, dd, p9, qa, qb, de int32
	var df, dg, qc, qd, bd, be, bf, qe, bY, bZ, b0, qf, qg, qh, qi, fv int32
	var qj, qk, ql, qm, qn, b1, qo, qp, qq, qr, qs, fw, fx, dh, jc, jd int32
	var qt, qu, qv, qw, qx, qy, qz, je, qA, qB, fy, jf, qC, qD, qE, fz int32
	var fA, qF, jg, qG, qH, jh, qI, qJ, qK, qL, qM, qN, qO, b2, qP, qQ int32
	var qR, ji, qS, aa, qT, di, jj, qU, qV, dj, by, qW, b3, qX, qY, fB int32
	var jk, qZ, q0, aU, jl, q1, fC, dk, dl, b4, dm, q2, q3, q4, au, av int32
	var jm, b5, bg, aV, z, q5, dn, q6, jn, jo, q7, q8, b6, q9, jp, fD int32
	var do, dp, fE, bz, ra, rb, rc, R, rd, re, jq, rf, rg, aW, jr, b7 int32
	var dq, dr, rh, b8, ri, rj, rk, rl, rm, b9, rn, ro, rp, rq, rr, aw int32
	var ca, cb, js, jt, rs, rt, ru, rv, rw, rx, ry, ds, rz, rA, ju, bA int32
	var cc, rB, rC, jv, jw, fF, cd, ce, rD, dt, fG, fH, rE, jx, rF, rG int32
	var jy, rH, jz, rI, du, rJ, cf, cg, ch, rK, jA, rL, rM, jB, jC, jD int32
	var rN, rO, rP, fI, rQ, rR, rS, fJ, fK, fL, fM, rT, rU, rV, rW, rX int32
	var rY, ci, rZ, r0, r1, jE, r2, ab, r3, r4, fN, r5, r6, r7, r8, r9 int32
	var cj, sa, sb, sc, sd, se, fO, fP, dv, jF, jG, sf, sg, sh, si, sj int32
	var sk, sl, jH, sm, sn, fQ, jI, so, sp, sq, fR, fS, sr, jJ, ss, st int32
	var jK, su, sv, sw, sx, sy, sz, sA, ck, sB, sC, sD, jL, sE, ax, sF int32
	var dw, jM, sG, sH, dx, jN, sI, jO, sJ, sK, dy, jP, sL, sM, jQ, dz int32
	var dA, aX, cl, sN, sO, fT, fU, sP, sQ, cm, sR, cn, sS, sT, sU, sV int32
	var sW, co, sX, sY, sZ, s0, s1, ay, cp, cq, jR, jS, s2, s3, s4, s5 int32
	var s6, s7, s8, dB, s9, ta, jT, bB, cr, tb, tc, jU, jV, fV, cs, ct int32
	var td, dC, fW, fX, te, jW, tf, tg, jX, th, jY, ti, dD, tj, cu, cv int32
	var cw, tk, jZ, tl, tm, j0, j1, j2, tn, to, tp, fY, tq, tr, ts, fZ int32
	var f0, f1, f2, tt, tu, tv, tw, tx, ty, cx, tz, tA, tB, j3, tC, bC int32
	var tD, j4, f3, tE, tF, tG, j5, tH, j6, j7, tI, E, t, j8, aY, F int32
	var G, tJ, tK, j9, ka, kb, f4, tL, f5, tM, tN, tO, tP, tQ, f6, tR int32
	var tS, tT, dE, bD, kc, tU, tV, tW, tX, tY, tZ, t0, kd, t1, t2, ke int32
	var bE, t3, kf, t4, t5, aZ, t6, kg, kh, t7, t8, f7, ki, dF, f8, cy int32
	var f9, kj, kk, t9, ga, ua, kl, gb, ub, uc, ud, ue, uf, ug, gc, uh int32
	var ui, uj, km, uk, dG, ul, um, dH, un, cz, uo, up, uq, ur, us, az int32
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, cA, gd, ge, gf, gg, gh, kn int32
	var gi, gj, uC, uD, uE, uF, uG, uH, uI, gk, uJ, uK, gl, a0, uL, ko int32
	var uM, uN, gm, uO, kp, kq, bh, kr, gn, gp, gq, uP, uQ, gr, gs, gt int32
	var dI, gu, gv, uR, uS, ks, uT, kt, uU, ku, kv, kw, kx, uV, uW, uX int32
	var uY, uZ, u0, aA, u1, u2, u3, ky, u4, S, u5, kz, kA, u6, kB, aB int32
	var ac, aC, aD, aE, aF, u7, a1, cB, cC, bi, bj, T, u8, cD, cE, u9 int32
	var va, vb, vc, gw, vd, ve, vf, vg, vh, cF, vi, vj, vk, vl, vm, gx int32
	var gy, dJ, kC, kD, vn, vo, vp, vq, vr, vs, vt, kE, vu, vv, gz, kF int32
	var vw, vx, vy, gA, gB, vz, kG, vA, vB, kH, vC, vD, vE, vF, vG, vH int32
	var vI, cG, vJ, vK, vL, kI, vM, aG, vN, dK, kJ, vO, vP, dL, bF, vQ int32
	var cH, vR, vS, gC, kK, vT, vU, a2, kL, vV, gD, gE, gF, dM, gG, vW int32
	var vX, aH, O, ad, ae, af, ag, ah, vY, vZ, cI, kM, v0, v1, v2, kN int32
	var kO, v3, kP, kQ, kR, gH, kS, kT, kU, kV, v4, v5, gI, gJ, v6, v7 int32
	var v8, h, i, j, k, l, n, o, p, q, r, v9, wa, wb, wc, wd int32
	var we, U, wf, wg, wh int32
	gK = 0
	cP = 0
	k2 = m.G1
	if k2 == 2 {
		goto Z
	}
	hf = l0
	u = l1
	a6 = l2
	aK = l3
	Y = l4
	d = l5
	K = gK
	dN = gK
	hg = cP
	d0 = cP
	aL = cP
aa:
	lg = m.G1
	if lg == 2 {
		goto ab
	}
	e = cP
ac:
	ln = m.G1
	if ln == 0 {
		goto ad
	}
	c = hf
	cQ = hg
ae:
	lp = m.G1
	if lp == 0 {
		goto af
	}
	s = dN
	y = cQ
	L = d0
ag:
	lv = m.G1
	hy = 0
	if base.B2i32(lv == hy)|base.B2i32(e == hy) != 0 {
		goto ah
	}
	N = Y
ai:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(e == 1) != 0 {
		goto aj
	}
	A = a6
ak:
	lB = m.G1
	if lB != 0 {
		goto al
	}
	d9 = base.B2i32(N == 0)
am:
	lC = m.G1
	if lC == 0 {
		goto an
	}
	ea = d9
	H = N
ao:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(e == 2) != 0 {
		goto ap
	}
	cU = ea
aq:
	mn = m.G1
	if mn == 0 {
		goto ar
	}
	cV = cU
	bG = K
as:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(e == 3) != 0 {
		goto at
	}
	bo = cV
au:
	m7 = m.G1
	if m7 == 0 {
		goto av
	}
	an = bo
	Z = H
	ai = bG
	ao = L
b:
	m9 = m.G1
	if m9 != 0 {
		goto aw
	}
	gO = base.I64_extend_i32_u(Z)
ax:
	bN = an
	bO = Z
	B = gO
	bP = ao
g:
	na = m.G1
	if na == 0 {
		goto ay
	}
	cX = bN
	I = bO
	v = bP
	w = aL
az:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(e == 4) != 0 {
		goto aA
	}
aB:
	nd = m.G1
	if nd != 0 {
		goto aC
	}
	cY = base.B2i32(y == 0)
aD:
	ne = m.G1
	if ne == 0 {
		goto aE
	}
	D = A
	cZ = cY
aF:
	ni = m.G1
	if ni == 0 {
		goto aG
	}
	eB = cZ
aH:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(e == 5) != 0 {
		goto aI
	}
	c2 = eB
aJ:
	nT = m.G1
	if nT == 0 {
		goto aK
	}
	c3 = c2
	cL = B
aL:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(e == 6) != 0 {
		goto aM
	}
	aQ = I
aN:
	oD = m.G1
	if oD == 0 {
		goto aO
	}
	br = c3
	bs = aQ
	bH = cL
h:
	oF = m.G1
	if oF == 0 {
		goto aP
	}
	ar = D
	iE = br
	Q = bs
	a3 = bH
aQ:
	oG = m.G1
	if oG == 0 {
		goto aR
	}
	J = ar
	c5 = iE
aS:
	oK = m.G1
	if oK == 0 {
		goto aT
	}
	e3 = c5
aU:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(e == 7) != 0 {
		goto aV
	}
	c8 = e3
aW:
	pl = m.G1
	if pl == 0 {
		goto aX
	}
	c9 = c8
	cM = a3
aY:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(e == 8) != 0 {
		goto aZ
	}
	aT = Q
a0:
	p5 = m.G1
	if p5 == 0 {
		goto a1
	}
	bW = c9
	bX = aT
	bI = cM
i:
	p7 = m.G1
	if p7 == 0 {
		goto a2
	}
	g4 = bI
a3:
	bv = J
	bw = bW
	bx = bX
	bk = g4
f:
	p8 = m.G1
	if p8 == 0 {
		goto a4
	}
	db = bv
	dc = bw
	dd = bx
	dX = bk
a5:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(e == 9) != 0 {
		goto a6
	}
a7:
	qb = m.G1
	if qb == 0 {
		goto a8
	}
	de = db
	df = dc
	dg = dd
	dY = dX
a9:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(e == 10) != 0 {
		goto ba
	}
bb:
	bd = de
	be = df
	bf = dg
	a4 = dY
e:
	qe = m.G1
	if qe == 0 {
		goto bc
	}
	bY = bd
	bZ = be
	b0 = bf
	dZ = a4
bd:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(e == 11) != 0 {
		goto be
	}
bf:
	qh = m.G1
	if qh == 0 {
		goto bg
	}
	V = dZ
bh:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(e == 12) != 0 {
		goto bi
	}
	aa = bY
bj:
	qT = m.G1
	if qT == 0 {
		goto bk
	}
	dk = u
	dl = bZ
	b4 = b0
	dm = y
bl:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(e == 13) != 0 {
		goto bm
	}
bn:
	q4 = m.G1
	if q4 == 0 {
		aH = dk
		O = aa
		ad = dl
		ae = b4
		W = V
		X = s
		af = dm
		ag = v
		ah = w
		goto c
	}
	au = dk
	av = aa
	jm = dl
	b5 = b4
	bl = V
	x = s
	bg = dm
	aV = v
	z = w
bo:
	q5 = m.G1
	if q5 != 0 {
		goto bp
	}
	dn = base.B2i32(av == 0)
bq:
	q6 = m.G1
	if q6 == 0 {
		goto br
	}
	fE = dn
	bz = b5
bs:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(e == 14) != 0 {
		goto bt
	}
	R = av
bu:
	rd = m.G1
	if rd == 0 {
		goto bv
	}
	b7 = R
	dq = fE
	dr = bz
bw:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(e == 15) != 0 {
		goto bx
	}
	ab = bg
by:
	r3 = m.G1
	if r3 == 0 {
		goto bz
	}
	aI = bl
bA:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(e == 16) != 0 {
		goto bB
	}
	ax = b7
bC:
	sF = m.G1
	if sF == 0 {
		goto bD
	}
	dz = au
	dA = dq
	aX = dr
	cl = aV
bE:
	sN = m.G1
	if sN == 0 {
		goto bF
	}
	fU = dz
bG:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(e == 17) != 0 {
		goto bH
	}
bI:
	cm = fU
k:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(e == 18) != 0 {
		goto bJ
	}
	bC = aX
bK:
	tD = m.G1
	if tD == 0 {
		goto bL
	}
	E = cm
	t = ax
	j8 = dA
	aY = bC
	a5 = aI
	F = ab
	G = cl
bM:
	tJ = m.G1
	if tJ == 0 {
		goto bN
	}
	f4 = j8
bO:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(e == 19) != 0 {
		goto bP
	}
	dG = f4
bQ:
	ul = m.G1
	if ul == 0 {
		goto bR
	}
	dH = dG
	bJ = a5
bS:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(e == 20) != 0 {
		goto bT
	}
	S = aY
bU:
	u5 = m.G1
	if u5 == 0 {
		goto bV
	}
	aB = E
	ac = t
	aC = dH
	aD = S
	aj = bJ
	aE = F
	aF = G
d:
	u7 = m.G1
	if u7 != 0 {
		goto bW
	}
	hb = base.I64_extend_i32_u(ac)
bX:
	a1 = aB
	cB = ac
	cC = aC
	bi = aD
	aJ = hb
	bj = aE
	T = aF
j:
	u8 = m.G1
	if u8 == 0 {
		goto bY
	}
	cD = cB
	cE = cC
bZ:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(e == 21) != 0 {
		goto b0
	}
b1:
	vb = m.G1
	if vb == 0 {
		goto b2
	}
	ak = aJ
b3:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(e == 22) != 0 {
		goto b4
	}
	aG = cD
b5:
	vN = m.G1
	if vN == 0 {
		goto b6
	}
	gE = a1
	gF = cE
	dM = bi
	gG = bj
b7:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(e == 23) != 0 {
		goto b8
	}
b9:
	aH = gE
	O = aG
	ad = gF
	ae = dM
	W = ak
	X = x
	af = gG
	ag = T
	ah = z
c:
	vY = m.G1
	vZ = m.G1
	if vZ != 0 {
		goto ca
	}
	cI = base.B2i32(d == 2)
cb:
	if cI != 0 {
		goto cc
	}
	kM = 1
cd:
	if kM != 0 {
		goto ce
	}
	kO = cI
cf:
	v3 = m.G1
	if v3 == 0 {
		goto cg
	}
	kP = kO
	kQ = O
	kR = ad
	gH = ae
	kS = d
	hd = W
	he = X
	kT = af
	kU = ag
	kV = ah
ch:
	v4 = m.G1
	if v4 == 0 {
		goto ci
	}
	gI = c
	gJ = kP
cj:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(e == 25) != 0 {
		goto ck
	}
cl:
	v8 = m.G1
	if v8 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 52
	k6 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(P)))
	k8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	la = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kW = *(*int64)(unsafe.Add(a, uint32(P)+24))
	lc = *(*int32)(unsafe.Add(a, uint32(P)+32))
	ld = *(*int32)(unsafe.Add(a, uint32(P)+36))
	kX = *(*int64)(unsafe.Add(a, uint32(P)+40))
	le = *(*int32)(unsafe.Add(a, uint32(P)+48))
	lf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hf = k7
	u = lf
	a6 = k8
	aK = k9
	Y = la
	d = lb
	K = kW
	dN = kX
	hg = lc
	d0 = ld
	aL = le
	goto aa
a:
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = r
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 4
	we = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = q
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 52
	m.StepsLeft = b
	return 0
ab:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	e = lm
	goto ac
ad:
	lo = m.G0
	hh = lo - 160
	m.G0 = hh
	c = hh
	cQ = base.B2i32(aK == 0)
	goto ae
af:
	if cQ != 0 {
		au = u
		av = a6
		jm = aK
		b5 = Y
		bl = K
		x = dN
		bg = cQ
		aV = d0
		z = aL
		goto bo
	}
	gL = 2000000001
	hi = 1
	d1 = *(*int32)(unsafe.Add(a, _consts[40]))
	hj = 0
	hk = base.B2i32(d1&hi == hj)
	if hk == hj {
		goto cn
	}
	m.StepsLeft = b - 1
	lq = Fn7939(m, d1)
	a = m.M
	b = m.StepsLeft
	hl = lq
co:
	if hl == Y {
		dQ = gL
		d7 = hk
		d8 = hi
		goto u
	}
	hm = 1
	d2 = *(*int32)(unsafe.Add(a, _consts[41]))
	hn = 0
	ho = base.B2i32(d2&hm == hn)
	if ho == hn {
		goto cp
	}
	m.StepsLeft = b - 1
	lr = Fn7939(m, d2)
	a = m.M
	b = m.StepsLeft
	hp = lr
cq:
	if hp == Y {
		dQ = gL
		d7 = ho
		d8 = hm
		goto u
	}
	dO = 2000001
	d3 = *(*int32)(unsafe.Add(a, _consts[42]))
	hq = 0
	hr = base.B2i32(d3&1 == hq)
	if hr == hq {
		goto cr
	}
	m.StepsLeft = b - 1
	ls = Fn7939(m, d3)
	a = m.M
	b = m.StepsLeft
	hs = ls
cs:
	if hs == Y {
		dP = dO
		d6 = hr
		goto v
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[43]))
	ht = 0
	hu = base.B2i32(d4&1 == ht)
	if hu == ht {
		goto ct
	}
	m.StepsLeft = b - 1
	lt = Fn7939(m, d4)
	a = m.M
	b = m.StepsLeft
	hv = lt
cu:
	if hv == Y {
		dP = dO
		d6 = hu
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, _consts[44]))
	hw = 0
	d5 = base.B2i32(cR&1 == hw)
	if d5 == hw {
		goto cv
	}
	m.StepsLeft = b - 1
	lu = Fn7939(m, cR)
	a = m.M
	b = m.StepsLeft
	hx = lu
cw:
	if hx != Y {
		kP = u
		kQ = a6
		kR = aK
		gH = Y
		kS = d
		hd = K
		he = dO
		kT = cR
		kU = d5
		kV = aL
		goto ch
	}
	dP = 2001
	d6 = d5
v:
	dQ = dP
	d7 = d6
	d8 = 0
u:
	s = dQ
	y = d8
	L = d7
	goto ag
cn:
	hl = d1<<8 | 14
	goto co
cp:
	hp = d2<<8 | 14
	goto cq
cr:
	hs = d3<<8 | 14
	goto cs
ct:
	hv = d4<<8 | 14
	goto cu
cv:
	hx = cR<<8 | 14
	goto cw
ah:
	m.StepsLeft = b - 1
	lw = Fn8220(m, a6)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		h = c
		i = u
		j = a6
		k = aK
		l = Y
		n = d
		f = K
		g = s
		o = y
		p = L
		q = aL
		r = 0
		goto a
	}
	N = lw
	goto ai
aj:
	m.StepsLeft = b - 1
	lz = Fn8220(m, aK)
	a = m.M
	b = m.StepsLeft
	hz = 1
	lA = m.G1
	if lA == hz {
		h = c
		i = u
		j = a6
		k = aK
		l = N
		n = d
		f = K
		g = s
		o = y
		p = L
		q = aL
		r = hz
		goto a
	}
	A = lz
	goto ak
al:
	d9 = aK
	goto am
an:
	if d9 != 0 {
		C = N
		goto l
	}
	if N&3 != 0 {
		C = N
		goto l
	}
	lD = *(*int32)(unsafe.Add(a, uint32(N)))
	if lD&31 != 15 {
		C = N
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(N+16)))
	lE = base.B2i32(hA != 3)
	if hA != 3 {
		an = lE
		Z = N
		ai = K
		ao = L
		goto b
	}
	lF = *(*int32)(unsafe.Add(a, uint32(N+12)))
	C = lF
l:
	hB = 0
	hC = base.B2i32(C&1 == hB)
	if hC == hB {
		goto cx
	}
	lG = base.B2i32(C == 0)
	if C == 0 {
		an = lG
		Z = C
		ai = K
		ao = L
		goto b
	}
	hD = C & 2
	if hD != 0 {
		an = hD
		Z = C
		ai = K
		ao = L
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(C)))
	hF = base.B2i32(hE&31 != 10)
	if hE&31 != 10 {
		an = hF
		Z = C
		ai = K
		ao = L
		goto b
	}
	ea = hF
	H = C
	goto ao
cx:
	bN = hC
	bO = C
	B = base.I64_extend_i32_s(C)
	bP = L
	goto g
ap:
	eb = 0
	lI = m.G1
	if lI == 2 {
		goto cy
	}
	cS = H
	bm = eb
	hG = eb
cz:
	lQ = m.G1
	if lQ == 2 {
		goto cA
	}
	hH = eb
cB:
	lX = m.G1
	if lX == 0 {
		goto cC
	}
	bn = hG
cD:
	lZ = m.G1
	hJ = 0
	if base.B2i32(lZ == hJ)|base.B2i32(hH == hJ) != 0 {
		goto cE
	}
	aM = cS
cF:
	l8 = m.G1
	if l8 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mm = m.G1
	if mm == 1 {
		h = c
		i = u
		j = A
		k = ea
		l = H
		n = d
		f = K
		g = s
		o = y
		p = L
		q = aL
		r = 2
		goto a
	}
	cU = hQ
	goto aq
cy:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 12
	lM = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(ec)))
	lO = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	cS = lN
	bm = lP
	hG = lO
	goto cz
cH:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = cS
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = bn
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 12
	hQ = 0
	goto w
cA:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	hH = lW
	goto cB
cC:
	lY = m.G0
	hI = lY - 16
	m.G0 = hI
	bn = hI
	goto cD
cE:
	m.StepsLeft = b - 1
	l6 = Fn6092(m, cS)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		goto cH
	}
	aM = l6
	goto cF
cG:
	if aM&1 != 0 {
		goto cI
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if hL&16384 == 0 {
		goto cJ
	}
	ed = aM + 12
	hM = int32(uint32(hL)>>15) & 511
cK:
	cT = ed
	ee = hM<<2 + ed
cL:
	bK = ee
	ef = cT - ee
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bK) <= uint32(cT) {
		goto cN
	}
	hN = 4
	hO = bK - hN
	mb = *(*int32)(unsafe.Add(a, uint32(hO)))
	if mb == 0 {
		bK = hO
		ef = ef + hN
		goto cM
	}
cN:
	if bK == cT {
		goto cO
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bK-4)))
	hP = base.I32_clz(mc)
	if bm != 0 {
		goto cP
	}
cQ:
	eh = 0 - (ef + int32(uint32(hP)>>3))
x:
	m.G0 = bn + 16
	hQ = eh
	goto w
cI:
	hK = aM >> 31
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = aM>>1 ^ hK - hK
	cT = bn + 12
	ee = bn + 16
	goto cL
cJ:
	l9 = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	ma = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	ed = l9
	hM = ma
	goto cK
cO:
	eg = 0
	if bm == eg {
		eh = eg
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	eh = eg
	goto x
cP:
	*(*int32)(unsafe.Add(a, uint32(bm))) = hP & 7
	goto cQ
ar:
	mo = base.B2i32(8 < uint32(cU))
	if 8 < uint32(cU) {
		an = mo
		Z = H
		ai = K
		ao = L
		goto b
	}
	cV = c + 152
	bG = 1
	goto as
at:
	bL = 0
	mq = m.G1
	if mq == 2 {
		goto cR
	}
	bM = H
	ej = cV
	ek = 1
	el = 8
	em = bL
	en = 64
	hR = bL
	eo = bL
	ep = bL
cS:
	mE = m.G1
	if mE == 2 {
		goto cT
	}
	eq = bL
cU:
	mL = m.G1
	if mL == 0 {
		goto cV
	}
	aN = hR
cW:
	mN = m.G1
	hS = 0
	if base.B2i32(mN == hS)|base.B2i32(eq == hS) != 0 {
		goto cX
	}
	es = bM
cY:
	mQ = m.G1
	if mQ == 0 {
		goto cZ
	}
	cW = es
	ez = eo
	eA = ep
c0:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(eq == 1) != 0 {
		goto c1
	}
	hX = cW
c2:
	mW = m.G1
	if mW == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m6 = m.G1
	if m6 == 1 {
		h = c
		i = u
		j = A
		k = cV
		l = H
		n = d
		f = bG
		g = s
		o = y
		p = L
		q = aL
		r = 3
		goto a
	}
	bo = h2
	goto au
cR:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 36
	mu = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(al)))
	mw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(al)+12))
	my = *(*int32)(unsafe.Add(a, uint32(al)+16))
	mz = *(*int32)(unsafe.Add(a, uint32(al)+20))
	mA = *(*int32)(unsafe.Add(a, uint32(al)+24))
	mB = *(*int32)(unsafe.Add(a, uint32(al)+28))
	mC = *(*int32)(unsafe.Add(a, uint32(al)+32))
	mD = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bM = mv
	ej = mD
	ek = mw
	el = mx
	em = my
	en = mz
	hR = mA
	eo = mB
	ep = mC
	goto cS
z:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = h1
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(am))) = hY
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = em
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = en
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = hZ
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = h0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 36
	h2 = 0
	goto y
cT:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	eq = mK
	goto cU
cV:
	mM = m.G0
	er = mM - 16
	m.G0 = er
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = bM
	aN = er
	goto cW
cX:
	m.StepsLeft = b - 1
	mO = Fn6092(m, bM)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		hY = bM
		hZ = eo
		h0 = ep
		h1 = 0
		goto z
	}
	es = mO
	goto cY
cZ:
	hT = aN + 12
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hT
	*(*int32)(unsafe.Add(a, uint32(hT))) = es
	hU = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if a7&hU != 0 {
		goto c4
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eu&8192 != 0 {
		goto c5
	}
	ev = -1
c6:
	if eu&16384 == 0 {
		goto c7
	}
	ew = int32(uint32(eu)>>15) & 511
	ex = ev
	ey = a7 + 12
A:
	cW = ey
	ez = ew
	eA = ex
	goto c0
c4:
	hV = 1
	et = a7 >> 31
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = a7>>(uint(hV)%32) ^ et - et
	ew = hU
	ex = et | hV
	ey = aN + 8
	goto A
c5:
	ev = 1
	goto c6
c7:
	mR = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	mS = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	ew = mR
	ex = ev
	ey = mS
	goto A
c1:
	m.StepsLeft = b - 1
	mU = Fn3266(m, eA, cW, ez, ej, ek, el, em, en)
	a = m.M
	b = m.StepsLeft
	hW = 1
	mV = m.G1
	if mV == hW {
		hY = cW
		hZ = ez
		h0 = eA
		h1 = hW
		goto z
	}
	hX = mU
	goto c2
c3:
	m.G0 = aN + 16
	h2 = hX
	goto y
av:
	a8 = bo + 1
	switch a8 {
	case 0:
		goto c8
	case 1:
		bN = bo
		bO = H
		B = bG
		bP = a8
		goto g
	default:
	}
	m8 = base.B2i32(bo != 1)
	if bo != 1 {
		an = m8
		Z = H
		ai = bG
		ao = a8
		goto b
	}
	cK = *(*int64)(unsafe.Add(a, uint32(c)+152))
	h4 = base.B2i32(4611686018427387903 < uint64(cK))
	if 4611686018427387903 < uint64(cK) {
		an = h4
		Z = H
		ai = cK
		ao = a8
		goto b
	}
	gN = 1
	bN = h4
	bO = H
	B = cK<<(uint(gN)%64) | gN
	bP = a8
	goto g
c8:
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	h3 = base.B2i32(4611686018427387904 < uint64(cJ))
	if 4611686018427387904 < uint64(cJ) {
		an = h3
		Z = H
		ai = cJ
		ao = a8
		goto b
	}
	gM = 1
	bN = h3
	bO = H
	B = gM - cJ<<(uint(gM)%64)
	bP = a8
	goto g
aw:
	gO = ai
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = B
	gP = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gP
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = gP
	h5 = 0
	cX = c + 136
	I = base.B2i32(A == h5) | base.B2i32(A&3 != h5)
	v = c + 72
	w = c - -64
	goto az
aA:
	m.StepsLeft = b - 1
	Fn8205(m, cX, v, w)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		h = c
		i = u
		j = A
		k = cX
		l = I
		n = d
		f = B
		g = s
		o = y
		p = v
		q = w
		r = 4
		goto a
	}
	goto aB
aC:
	cY = cX
	goto aD
aE:
	if cY != 0 {
		ar = A
		iE = cY
		Q = I
		a3 = B
		goto aQ
	}
	if I != 0 {
		a9 = A
		goto B
	}
	nf = *(*int32)(unsafe.Add(a, uint32(A)))
	if nf&31 != 15 {
		a9 = A
		goto B
	}
	ng = *(*int32)(unsafe.Add(a, uint32(A+16)))
	h6 = base.B2i32(ng == 3)
	if h6 == 0 {
		goto c9
	}
	nh = *(*int32)(unsafe.Add(a, uint32(A+12)))
	a9 = nh
B:
	h7 = 0
	h8 = base.B2i32(a9&1 == h7)
	if h8 == h7 {
		goto da
	}
	D = a9
	cZ = base.B2i32(a9 == 0)
	goto aF
c9:
	gQ = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gQ
	bd = A
	be = h6
	bf = I
	a4 = gQ
	goto e
da:
	gR = base.I64_extend_i32_s(a9)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gR
	bd = a9
	be = h8
	bf = I
	a4 = gR
	goto e
aG:
	if cZ != 0 {
		br = cZ
		bs = I
		bH = B
		goto h
	}
	h9 = D & 2
	if h9 != 0 {
		br = h9
		bs = I
		bH = B
		goto h
	}
	ia = *(*int32)(unsafe.Add(a, uint32(D)))
	ib = base.B2i32(ia&31 != 10)
	if ia&31 != 10 {
		br = ib
		bs = I
		bH = B
		goto h
	}
	eB = ib
	goto aH
aI:
	eC = 0
	nk = m.G1
	if nk == 2 {
		goto db
	}
	c0 = D
	bp = eC
	ic = eC
dc:
	ns = m.G1
	if ns == 2 {
		goto dd
	}
	id = eC
de:
	nz = m.G1
	if nz == 0 {
		goto df
	}
	bq = ic
dg:
	nB = m.G1
	ig = 0
	if base.B2i32(nB == ig)|base.B2i32(id == ig) != 0 {
		goto dh
	}
	aO = c0
di:
	nE = m.G1
	if nE == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nS = m.G1
	if nS == 1 {
		h = c
		i = u
		j = D
		k = eB
		l = I
		n = d
		f = B
		g = s
		o = y
		p = v
		q = w
		r = 5
		goto a
	}
	c2 = in
	goto aJ
db:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 12
	no = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(eD)))
	nq = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	c0 = np
	bp = nr
	ic = nq
	goto dc
dk:
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = 0
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 4
	nO = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = c0
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = bq
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 12
	in = 0
	goto C
dd:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	id = ny
	goto de
df:
	nA = m.G0
	ie = nA - 16
	m.G0 = ie
	bq = ie
	goto dg
dh:
	m.StepsLeft = b - 1
	nC = Fn6092(m, c0)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		goto dk
	}
	aO = nC
	goto di
dj:
	if aO&1 != 0 {
		goto dl
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ii&16384 == 0 {
		goto dm
	}
	eE = aO + 12
	ij = int32(uint32(ii)>>15) & 511
dn:
	c1 = eE
	eF = ij<<2 + eE
do:
	bQ = eF
	eG = c1 - eF
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bQ) <= uint32(c1) {
		goto dq
	}
	ik = 4
	il = bQ - ik
	nH = *(*int32)(unsafe.Add(a, uint32(il)))
	if nH == 0 {
		bQ = il
		eG = eG + ik
		goto dp
	}
dq:
	if bQ == c1 {
		goto dr
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bQ-4)))
	im = base.I32_clz(nI)
	if bp != 0 {
		goto ds
	}
dt:
	eI = 0 - (eG + int32(uint32(im)>>3))
D:
	m.G0 = bq + 16
	in = eI
	goto C
dl:
	ih = aO >> 31
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aO>>1 ^ ih - ih
	c1 = bq + 12
	eF = bq + 16
	goto do
dm:
	nF = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	nG = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	eE = nF
	ij = nG
	goto dn
dr:
	eH = 0
	if bp == eH {
		eI = eH
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	eI = eH
	goto D
ds:
	*(*int32)(unsafe.Add(a, uint32(bp))) = im & 7
	goto dt
aK:
	nU = base.B2i32(8 < uint32(c2))
	if 8 < uint32(c2) {
		br = nU
		bs = I
		bH = B
		goto h
	}
	c3 = c + 152
	cL = 1
	goto aL
aM:
	bR = 0
	nW = m.G1
	if nW == 2 {
		goto du
	}
	bS = D
	eK = c3
	eL = 1
	eM = 8
	eN = bR
	eO = 64
	io = bR
	eP = bR
	eQ = bR
dv:
	oa = m.G1
	if oa == 2 {
		goto dw
	}
	eR = bR
dx:
	oh = m.G1
	if oh == 0 {
		goto dy
	}
	aP = io
dz:
	oj = m.G1
	ip = 0
	if base.B2i32(oj == ip)|base.B2i32(eR == ip) != 0 {
		goto dA
	}
	eT = bS
dB:
	om = m.G1
	if om == 0 {
		goto dC
	}
	c4 = eT
	e0 = eP
	e1 = eQ
dD:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(eR == 1) != 0 {
		goto dE
	}
	iu = c4
dF:
	os = m.G1
	if os == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	oC = m.G1
	if oC == 1 {
		h = c
		i = u
		j = D
		k = c3
		l = I
		n = d
		f = cL
		g = s
		o = y
		p = v
		q = w
		r = 6
		goto a
	}
	aQ = iz
	goto aN
du:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 36
	n0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	n2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	n3 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	n4 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	n5 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	n6 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	n7 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	n8 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	n9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bS = n1
	eK = n9
	eL = n2
	eM = n3
	eN = n4
	eO = n5
	io = n6
	eP = n7
	eQ = n8
	goto dv
F:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = iy
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = iv
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = eN
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = eO
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = iw
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = ix
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 36
	iz = 0
	goto E
dw:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	eR = og
	goto dx
dy:
	oi = m.G0
	eS = oi - 16
	m.G0 = eS
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = bS
	aP = eS
	goto dz
dA:
	m.StepsLeft = b - 1
	ok = Fn6092(m, bS)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		iv = bS
		iw = eP
		ix = eQ
		iy = 0
		goto F
	}
	eT = ok
	goto dB
dC:
	iq = aP + 12
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(iq))) = eT
	ir = 1
	ba = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if ba&ir != 0 {
		goto dH
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if eV&8192 != 0 {
		goto dI
	}
	eW = -1
dJ:
	if eV&16384 == 0 {
		goto dK
	}
	eX = int32(uint32(eV)>>15) & 511
	eY = eW
	eZ = ba + 12
G:
	c4 = eZ
	e0 = eX
	e1 = eY
	goto dD
dH:
	is = 1
	eU = ba >> 31
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = ba>>(uint(is)%32) ^ eU - eU
	eX = ir
	eY = eU | is
	eZ = aP + 8
	goto G
dI:
	eW = 1
	goto dJ
dK:
	on = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	oo = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	eX = on
	eY = eW
	eZ = oo
	goto G
dE:
	m.StepsLeft = b - 1
	oq = Fn3266(m, e1, c4, e0, eK, eL, eM, eN, eO)
	a = m.M
	b = m.StepsLeft
	it = 1
	or = m.G1
	if or == it {
		iv = c4
		iw = e0
		ix = e1
		iy = it
		goto F
	}
	iu = oq
	goto dF
dG:
	m.G0 = aP + 16
	iz = iu
	goto E
aO:
	iA = aQ + 1
	switch iA {
	case 0:
		goto dL
	case 1:
		iD = iA
		dT = cL
		goto H
	default:
	}
	oE = base.B2i32(aQ != 1)
	if aQ != 1 {
		e2 = oE
		goto m
	}
	dS = *(*int64)(unsafe.Add(a, uint32(c)+152))
	iC = base.B2i32(4611686018427387903 < uint64(dS))
	if 4611686018427387903 < uint64(dS) {
		e2 = iC
		goto m
	}
	gU = 1
	gV = dS<<(uint(gU)%64) | gU
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gV
	bd = D
	be = iC
	bf = aQ
	a4 = gV
	goto e
H:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = dT
	bd = D
	be = iD
	bf = aQ
	a4 = dT
	goto e
m:
	iD = e2
	dT = base.I64_extend_i32_u(D)
	goto H
dL:
	dR = *(*int64)(unsafe.Add(a, uint32(c)+152))
	iB = base.B2i32(4611686018427387904 < uint64(dR))
	if 4611686018427387904 < uint64(dR) {
		e2 = iB
		goto m
	}
	gS = 1
	gT = gS - dR<<(uint(gS)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gT
	bd = D
	be = iB
	bf = aQ
	a4 = gT
	goto e
aP:
	gW = base.I64_extend_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gW
	bd = D
	be = br
	bf = bs
	a4 = gW
	goto e
aR:
	if Q != 0 {
		bb = ar
		goto I
	}
	oH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if oH&31 != 15 {
		bb = ar
		goto I
	}
	oI = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	iF = base.B2i32(oI == 3)
	if iF == 0 {
		goto dM
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	bb = oJ
I:
	iG = 0
	iH = base.B2i32(bb&1 == iG)
	if iH == iG {
		goto dN
	}
	J = bb
	c5 = base.B2i32(bb == 0)
	goto aS
dM:
	gX = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gX
	bv = ar
	bw = iF
	bx = Q
	bk = gX
	goto f
dN:
	gY = base.I64_extend_i32_s(bb)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gY
	bv = bb
	bw = iH
	bx = Q
	bk = gY
	goto f
aT:
	if c5 != 0 {
		bW = c5
		bX = Q
		bI = a3
		goto i
	}
	iI = J & 2
	if iI != 0 {
		bW = iI
		bX = Q
		bI = a3
		goto i
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(J)))
	iK = base.B2i32(iJ&31 != 10)
	if iJ&31 != 10 {
		bW = iK
		bX = Q
		bI = a3
		goto i
	}
	e3 = iK
	goto aU
aV:
	e4 = 0
	oM = m.G1
	if oM == 2 {
		goto dO
	}
	c6 = J
	bt = e4
	iL = e4
dP:
	oU = m.G1
	if oU == 2 {
		goto dQ
	}
	iM = e4
dR:
	o1 = m.G1
	if o1 == 0 {
		goto dS
	}
	bu = iL
dT:
	o3 = m.G1
	iO = 0
	if base.B2i32(o3 == iO)|base.B2i32(iM == iO) != 0 {
		goto dU
	}
	aR = c6
dV:
	o6 = m.G1
	if o6 == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	pk = m.G1
	if pk == 1 {
		h = c
		i = u
		j = J
		k = e3
		l = Q
		n = d
		f = a3
		g = s
		o = y
		p = v
		q = w
		r = 7
		goto a
	}
	c8 = iV
	goto aW
dO:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 12
	oQ = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oR = *(*int32)(unsafe.Add(a, uint32(e5)))
	oS = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	c6 = oR
	bt = oT
	iL = oS
	goto dP
dX:
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = 0
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 4
	pg = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = c6
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = bu
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 12
	iV = 0
	goto J
dQ:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	iM = o0
	goto dR
dS:
	o2 = m.G0
	iN = o2 - 16
	m.G0 = iN
	bu = iN
	goto dT
dU:
	m.StepsLeft = b - 1
	o4 = Fn6092(m, c6)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		goto dX
	}
	aR = o4
	goto dV
dW:
	if aR&1 != 0 {
		goto dY
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if iQ&16384 == 0 {
		goto dZ
	}
	e6 = aR + 12
	iR = int32(uint32(iQ)>>15) & 511
d0:
	c7 = e6
	e7 = iR<<2 + e6
d1:
	bT = e7
	e8 = c7 - e7
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bT) <= uint32(c7) {
		goto d3
	}
	iS = 4
	iT = bT - iS
	o9 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if o9 == 0 {
		bT = iT
		e8 = e8 + iS
		goto d2
	}
d3:
	if bT == c7 {
		goto d4
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bT-4)))
	iU = base.I32_clz(pa)
	if bt != 0 {
		goto d5
	}
d6:
	fa = 0 - (e8 + int32(uint32(iU)>>3))
K:
	m.G0 = bu + 16
	iV = fa
	goto J
dY:
	iP = aR >> 31
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = aR>>1 ^ iP - iP
	c7 = bu + 12
	e7 = bu + 16
	goto d1
dZ:
	o7 = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	o8 = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	e6 = o7
	iR = o8
	goto d0
d4:
	e9 = 0
	if bt == e9 {
		fa = e9
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	fa = e9
	goto K
d5:
	*(*int32)(unsafe.Add(a, uint32(bt))) = iU & 7
	goto d6
aX:
	pm = base.B2i32(8 < uint32(c8))
	if 8 < uint32(c8) {
		bW = pm
		bX = Q
		bI = a3
		goto i
	}
	c9 = c + 152
	cM = 1
	goto aY
aZ:
	bU = 0
	po = m.G1
	if po == 2 {
		goto d7
	}
	bV = J
	fc = c9
	fd = 1
	fe = 8
	ff = bU
	fg = 64
	iW = bU
	fh = bU
	fi = bU
d8:
	pC = m.G1
	if pC == 2 {
		goto d9
	}
	fj = bU
ea:
	pJ = m.G1
	if pJ == 0 {
		goto eb
	}
	aS = iW
ec:
	pL = m.G1
	iX = 0
	if base.B2i32(pL == iX)|base.B2i32(fj == iX) != 0 {
		goto ed
	}
	fl = bV
ee:
	pO = m.G1
	if pO == 0 {
		goto ef
	}
	da = fl
	fs = fh
	ft = fi
eg:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(fj == 1) != 0 {
		goto eh
	}
	i2 = da
ei:
	pU = m.G1
	if pU == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	p4 = m.G1
	if p4 == 1 {
		h = c
		i = u
		j = J
		k = c9
		l = Q
		n = d
		f = cM
		g = s
		o = y
		p = v
		q = w
		r = 8
		goto a
	}
	aT = i7
	goto a0
d7:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 36
	ps = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(as)))
	pu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(as)+16))
	px = *(*int32)(unsafe.Add(a, uint32(as)+20))
	py = *(*int32)(unsafe.Add(a, uint32(as)+24))
	pz = *(*int32)(unsafe.Add(a, uint32(as)+28))
	pA = *(*int32)(unsafe.Add(a, uint32(as)+32))
	pB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bV = pt
	fc = pB
	fd = pu
	fe = pv
	ff = pw
	fg = px
	iW = py
	fh = pz
	fi = pA
	goto d8
M:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = i6
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(at))) = i3
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = ff
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = fg
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = i4
	*(*int32)(unsafe.Add(a, uint32(at)+32)) = i5
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 36
	i7 = 0
	goto L
d9:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	fj = pI
	goto ea
eb:
	pK = m.G0
	fk = pK - 16
	m.G0 = fk
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = bV
	aS = fk
	goto ec
ed:
	m.StepsLeft = b - 1
	pM = Fn6092(m, bV)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		i3 = bV
		i4 = fh
		i5 = fi
		i6 = 0
		goto M
	}
	fl = pM
	goto ee
ef:
	iY = aS + 12
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = iY
	*(*int32)(unsafe.Add(a, uint32(iY))) = fl
	iZ = 1
	bc = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if bc&iZ != 0 {
		goto ek
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fn&8192 != 0 {
		goto el
	}
	fo = -1
em:
	if fn&16384 == 0 {
		goto en
	}
	fp = int32(uint32(fn)>>15) & 511
	fq = fo
	fr = bc + 12
N:
	da = fr
	fs = fp
	ft = fq
	goto eg
ek:
	i0 = 1
	fm = bc >> 31
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bc>>(uint(i0)%32) ^ fm - fm
	fp = iZ
	fq = fm | i0
	fr = aS + 8
	goto N
el:
	fo = 1
	goto em
en:
	pP = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	pQ = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	fp = pP
	fq = fo
	fr = pQ
	goto N
eh:
	m.StepsLeft = b - 1
	pS = Fn3266(m, ft, da, fs, fc, fd, fe, ff, fg)
	a = m.M
	b = m.StepsLeft
	i1 = 1
	pT = m.G1
	if pT == i1 {
		i3 = da
		i4 = fs
		i5 = ft
		i6 = i1
		goto M
	}
	i2 = pS
	goto ei
ej:
	m.G0 = aS + 16
	i7 = i2
	goto L
a1:
	i8 = aT + 1
	switch i8 {
	case 0:
		goto eo
	case 1:
		jb = i8
		dW = cM
		goto O
	default:
	}
	p6 = base.B2i32(aT != 1)
	if aT != 1 {
		fu = p6
		goto n
	}
	dV = *(*int64)(unsafe.Add(a, uint32(c)+152))
	ja = base.B2i32(4611686018427387903 < uint64(dV))
	if 4611686018427387903 < uint64(dV) {
		fu = ja
		goto n
	}
	g1 = 1
	g2 = dV<<(uint(g1)%64) | g1
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = g2
	bv = J
	bw = ja
	bx = aT
	bk = g2
	goto f
O:
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dW
	bv = J
	bw = jb
	bx = aT
	bk = dW
	goto f
n:
	jb = fu
	dW = base.I64_extend_i32_u(J)
	goto O
eo:
	dU = *(*int64)(unsafe.Add(a, uint32(c)+152))
	i9 = base.B2i32(4611686018427387904 < uint64(dU))
	if 4611686018427387904 < uint64(dU) {
		fu = i9
		goto n
	}
	gZ = 1
	g0 = gZ - dU<<(uint(gZ)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = g0
	bv = J
	bw = i9
	bx = aT
	bk = g0
	goto f
a2:
	g3 = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = g3
	g4 = g3
	goto a3
a4:
	g5 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g6
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g5
	db = c + 120
	dc = c + 56
	dd = c + 48
	dX = g6
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn8205(m, db, dc, dd)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		h = c
		i = u
		j = db
		k = dc
		l = dd
		n = d
		f = dX
		g = s
		o = y
		p = v
		q = w
		r = 9
		goto a
	}
	goto a7
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g7
	de = c + 128
	df = c + 40
	dg = c + 32
	dY = g7
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn8296(m, de, df, dg)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		h = c
		i = u
		j = de
		k = df
		l = dg
		n = d
		f = dY
		g = s
		o = y
		p = v
		q = w
		r = 10
		goto a
	}
	goto bb
bc:
	kY = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = kY
	g8 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g8
	bY = c + 152
	bZ = c + 24
	b0 = c + 16
	dZ = g8
	goto bd
be:
	m.StepsLeft = b - 1
	Fn8206(m, bY, bZ, b0)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		h = c
		i = u
		j = bY
		k = bZ
		l = b0
		n = d
		f = dZ
		g = s
		o = y
		p = v
		q = w
		r = 11
		goto a
	}
	goto bf
bg:
	kZ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	V = kZ
	goto bh
bi:
	fv = 0
	qj = m.G1
	if qj == 2 {
		goto ep
	}
	fw = u
	fx = 32
	dh = 18084560
	jc = fv
	jd = fv
eq:
	qt = m.G1
	if qt == 2 {
		goto er
	}
	je = fv
es:
	qA = m.G1
	if qA == 0 {
		goto et
	}
	fz = jc
	fA = jd
eu:
	qF = m.G1
	jg = 0
	if base.B2i32(qF == jg)|base.B2i32(je == jg) != 0 {
		goto ev
	}
	jh = dh
ew:
	qI = m.G1
	if qI == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	qS = m.G1
	if qS == 1 {
		h = c
		i = u
		j = bY
		k = bZ
		l = b0
		n = d
		f = V
		g = s
		o = y
		p = v
		q = w
		r = 12
		goto a
	}
	aa = ji
	goto bj
ep:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 20
	qn = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(qn)))
	qo = *(*int32)(unsafe.Add(a, uint32(b1)))
	qp = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	qq = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	qs = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	fw = qo
	fx = qp
	dh = qq
	jc = qs
	jd = qr
	goto eq
ey:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fw
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = fA
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = fz
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 20
	ji = 0
	goto P
er:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	je = qz
	goto es
et:
	qB = m.G0
	fy = qB - 16
	m.G0 = fy
	jf = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = jf
	qC = *(*int32)(unsafe.Add(a, uint32(jf+28)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC+12)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD+328)))
	fz = qE
	fA = fy
	goto eu
ev:
	m.StepsLeft = b - 1
	qG = Fn4468(m, fz, fw, fx, dh)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		goto ey
	}
	jh = qG
	goto ew
ex:
	m.G0 = fA + 16
	ji = jh
	goto P
bk:
	di = aa + 20
	jj = aa + 16
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	if qU&1 == 0 {
		goto ez
	}
	dj = di
eA:
	*(*int64)(unsafe.Add(a, uint32(dj))) = 1
	*(*int32)(unsafe.Add(a, uint32(dj+20))) = 2
	by = dj + 28
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	b3 = qW&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(b3)
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	if qX&1 == 0 {
		goto eB
	}
	fB = di
eC:
	*(*int64)(unsafe.Add(a, uint32(fB))) = V
	jk = fB + 28
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(jk))))
	q0 = qZ & 51199
	*(*uint16)(unsafe.Add(a, uint32(jk))) = uint16(q0)
	aU = base.I32_wrap_i64(V)
	jl = aU & 1
	if jl != 0 {
		aH = jl
		O = aa
		ad = by
		ae = aU
		W = V
		X = s
		af = b3
		ag = v
		ah = w
		goto c
	}
	q1 = base.B2i32(aU == 0)
	if aU == 0 {
		aH = q1
		O = aa
		ad = by
		ae = aU
		W = V
		X = s
		af = b3
		ag = v
		ah = w
		goto c
	}
	fC = aU & 2
	if fC != 0 {
		aH = fC
		O = aa
		ad = by
		ae = aU
		W = V
		X = s
		af = b3
		ag = v
		ah = w
		goto c
	}
	dk = fC
	dl = by
	b4 = aU
	dm = b3
	goto bl
ez:
	qV = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = qV
	goto eA
eB:
	qY = *(*int32)(unsafe.Add(a, uint32(di)))
	fB = qY
	goto eC
bm:
	m.StepsLeft = b - 1
	Fn4461(m, aa, b4)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		h = c
		i = dk
		j = aa
		k = dl
		l = b4
		n = d
		f = V
		g = s
		o = dm
		p = v
		q = w
		r = 13
		goto a
	}
	goto bn
bp:
	dn = jm
	goto bq
br:
	if dn != 0 {
		do = dn
		dp = b5
		goto o
	}
	jn = av & 3
	if jn != 0 {
		do = jn
		dp = b5
		goto o
	}
	jo = *(*int32)(unsafe.Add(a, uint32(av)))
	q7 = base.B2i32(jo&31 != 12)
	if jo&31 != 12 {
		do = q7
		dp = b5
		goto o
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(av+16)))
	b6 = q8 & -2
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q9 = base.B2i32(b6 == 18084560)
	if b6 == 18084560 {
		b7 = av
		dq = q9
		dr = b6
		goto bw
	}
	jp = b6 + 52
	fD = *(*int32)(unsafe.Add(a, uint32(jp)))
	if fD != 0 {
		b6 = fD
		goto eD
	}
	do = jp
	dp = fD
o:
	fE = do
	bz = dp
	goto bs
bt:
	m.StepsLeft = b - 1
	rb = Fn8220(m, av)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		h = c
		i = au
		j = av
		k = fE
		l = bz
		n = d
		f = bl
		g = x
		o = bg
		p = aV
		q = z
		r = 14
		goto a
	}
	R = rb
	goto bu
bv:
	if R == 0 {
		aW = R
		goto p
	}
	if R&3 != 0 {
		aW = R
		goto p
	}
	re = *(*int32)(unsafe.Add(a, uint32(R)))
	if re&31 != 15 {
		aW = R
		goto p
	}
	jq = *(*int32)(unsafe.Add(a, uint32(R+16)))
	rf = base.B2i32(jq != 3)
	if jq != 3 {
		aB = au
		ac = R
		aC = rf
		aD = bz
		aj = bl
		aE = bg
		aF = aV
		goto d
	}
	rg = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aW = rg
p:
	jr = base.B2i32(aW&1 == 0)
	if aW&1 == 0 {
		E = au
		t = aW
		j8 = jr
		aY = bz
		a5 = bl
		F = bg
		G = aV
		goto bM
	}
	a1 = au
	cB = aW
	cC = jr
	bi = bz
	aJ = base.I64_extend_i32_s(aW)
	bj = bg
	T = aV
	goto j
bx:
	b8 = 0
	ri = m.G1
	if ri == 2 {
		goto eE
	}
	aw = b7
	ca = b8
	cb = b8
	js = b8
	jt = b8
eF:
	rs = m.G1
	if rs == 2 {
		goto eG
	}
	ds = b8
eH:
	rz = m.G1
	if rz == 0 {
		goto eI
	}
	bA = js
	cc = jt
eJ:
	rB = m.G1
	if rB == 0 {
		goto eK
	}
	fF = ca
	cd = cb
	ce = bA
eL:
	rD = m.G1
	if rD == 0 {
		goto eM
	}
	fH = fF
eN:
	rE = m.G1
	jx = 0
	if base.B2i32(rE == jx)|base.B2i32(ds == jx) != 0 {
		goto eO
	}
eP:
	rG = m.G1
	if rG == 0 {
		goto eQ
	}
	jy = fH
eR:
	rH = m.G1
	if rH == 0 {
		goto eS
	}
	cf = jy
	cg = cd
	ch = ce
q:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(ds == 1) != 0 {
		goto eT
	}
eU:
	rM = m.G1
	if rM == 0 {
		goto eV
	}
	jB = cf
	jC = cg
	jD = ch
eW:
	rN = m.G1
	if rN == 0 {
		goto eX
	}
	fI = jB
eY:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(ds == 2) != 0 {
		goto eZ
	}
e0:
	rS = m.G1
	if rS == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	r2 = m.G1
	if r2 == 1 {
		h = c
		i = au
		j = b7
		k = dq
		l = dr
		n = d
		f = bl
		g = x
		o = bg
		p = aV
		q = z
		r = 15
		goto a
	}
	ab = jE
	goto by
eE:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 20
	rm = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(rm)))
	rn = *(*int32)(unsafe.Add(a, uint32(b9)))
	ro = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	rr = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	aw = rn
	ca = ro
	cb = rr
	js = rp
	jt = rq
	goto eF
r:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = fM
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aw
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = fK
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 20
	jE = 0
	goto Q
eG:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 4
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	ds = ry
	goto eH
eI:
	rA = m.G0
	ju = rA - 16
	m.G0 = ju
	bA = base.B2i32(aw == 0)
	cc = ju
	goto eJ
eK:
	if bA != 0 {
		cf = ca
		cg = cb
		ch = bA
		goto q
	}
	if aw&3 != 0 {
		cf = ca
		cg = cb
		ch = bA
		goto q
	}
	rC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if rC&31 != 12 {
		cf = ca
		cg = cb
		ch = bA
		goto q
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	jw = jv & -2
	fF = jw
	cd = jv
	ce = jw
	goto eL
eM:
	dt = fF
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 18084560 {
		jy = dt
		goto eR
	}
	fG = *(*int32)(unsafe.Add(a, uint32(dt+52)))
	if fG != 0 {
		dt = fG
		goto e2
	}
	fH = fG
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn4013(m, ce, 18084560)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == 1 {
		fJ = fH
		fK = cd
		fL = ce
		fM = 0
		goto r
	}
	goto eP
eQ:
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	jz = aw + 20
	if cd&1 == 0 {
		goto e3
	}
	du = jz
e4:
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(du+28))))
	if rJ&14336 == 6144 {
		jB = du
		jC = cd
		jD = ce
		goto eW
	}
	m.G0 = cc + 16
	jE = du
	goto Q
e3:
	rI = *(*int32)(unsafe.Add(a, uint32(jz)))
	du = rI
	goto e4
eT:
	m.StepsLeft = b - 1
	Fn4014(m, aw, 16877069)
	a = m.M
	b = m.StepsLeft
	jA = 1
	rL = m.G1
	if rL == jA {
		fJ = cf
		fK = cg
		fL = ch
		fM = jA
		goto r
	}
	goto eU
eV:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	rO = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	rP = Fn6051(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc))) = rP
	fI = rO
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn3987(m, fI, 16995033, cc)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		fJ = fI
		fK = jC
		fL = jD
		fM = 2
		goto r
	}
	goto e0
e1:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	k0 = *(*int64)(unsafe.Add(a, uint32(ab)))
	aI = k0
	goto bA
bB:
	fN = 0
	r5 = m.G1
	if r5 == 2 {
		goto e5
	}
	fO = au
	fP = 32
	dv = 18084560
	jF = fN
	jG = fN
e6:
	sf = m.G1
	if sf == 2 {
		goto e7
	}
	jH = fN
e8:
	sm = m.G1
	if sm == 0 {
		goto e9
	}
	fR = jF
	fS = jG
fa:
	sr = m.G1
	jJ = 0
	if base.B2i32(sr == jJ)|base.B2i32(jH == jJ) != 0 {
		goto fb
	}
	jK = dv
fc:
	su = m.G1
	if su == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	sE = m.G1
	if sE == 1 {
		h = c
		i = au
		j = b7
		k = dq
		l = dr
		n = d
		f = aI
		g = x
		o = ab
		p = aV
		q = z
		r = 16
		goto a
	}
	ax = jL
	goto bC
e5:
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 - 20
	r9 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(r9)))
	sa = *(*int32)(unsafe.Add(a, uint32(cj)))
	sb = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	sd = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	se = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	fO = sa
	fP = sb
	dv = sc
	jF = se
	jG = sd
	goto e6
fe:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = 0
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fO
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = fR
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 20
	jL = 0
	goto R
e7:
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si - 4
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	jH = sl
	goto e8
e9:
	sn = m.G0
	fQ = sn - 16
	m.G0 = fQ
	jI = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = jI
	so = *(*int32)(unsafe.Add(a, uint32(jI+28)))
	sp = *(*int32)(unsafe.Add(a, uint32(so+12)))
	sq = *(*int32)(unsafe.Add(a, uint32(sp+328)))
	fR = sq
	fS = fQ
	goto fa
fb:
	m.StepsLeft = b - 1
	ss = Fn4468(m, fR, fO, fP, dv)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		goto fe
	}
	jK = ss
	goto fc
fd:
	m.G0 = fS + 16
	jL = jK
	goto R
bD:
	dw = ax + 20
	jM = ax + 16
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	if sG&1 == 0 {
		goto ff
	}
	dx = dw
fg:
	*(*int64)(unsafe.Add(a, uint32(dx))) = 1
	*(*int32)(unsafe.Add(a, uint32(dx+20))) = 2
	jN = dx + 28
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(jN))))
	jO = sI&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(jN))) = uint16(jO)
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	if sJ&1 == 0 {
		goto fh
	}
	dy = dw
fi:
	*(*int64)(unsafe.Add(a, uint32(dy))) = aI
	jP = dy + 28
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(jP))))
	sM = sL & 51199
	*(*uint16)(unsafe.Add(a, uint32(jP))) = uint16(sM)
	jQ = base.I32_wrap_i64(aI)
	dz = jQ & 1
	dA = dy
	aX = jQ
	cl = jO
	goto bE
ff:
	sH = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = sH
	goto fg
fh:
	sK = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = sK
	goto fi
bF:
	if dz != 0 {
		cm = dz
		goto k
	}
	sO = base.B2i32(aX == 0)
	if aX == 0 {
		cm = sO
		goto k
	}
	fT = aX & 2
	if fT != 0 {
		cm = fT
		goto k
	}
	fU = fT
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4461(m, ax, aX)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		h = c
		i = fU
		j = ax
		k = dA
		l = aX
		n = d
		f = aI
		g = x
		o = ab
		p = cl
		q = z
		r = 17
		goto a
	}
	goto bI
bJ:
	cn = 0
	sS = m.G1
	if sS == 2 {
		goto fj
	}
	ay = ax
	cp = cn
	cq = cn
	jR = cn
	jS = cn
fk:
	s2 = m.G1
	if s2 == 2 {
		goto fl
	}
	dB = cn
fm:
	s9 = m.G1
	if s9 == 0 {
		goto fn
	}
	bB = jR
	cr = jS
fo:
	tb = m.G1
	if tb == 0 {
		goto fp
	}
	fV = cp
	cs = cq
	ct = bB
fq:
	td = m.G1
	if td == 0 {
		goto fr
	}
	fX = fV
fs:
	te = m.G1
	jW = 0
	if base.B2i32(te == jW)|base.B2i32(dB == jW) != 0 {
		goto ft
	}
fu:
	tg = m.G1
	if tg == 0 {
		goto fv
	}
	jX = fX
fw:
	th = m.G1
	if th == 0 {
		goto fx
	}
	cu = jX
	cv = cs
	cw = ct
s:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(dB == 1) != 0 {
		goto fy
	}
fz:
	tm = m.G1
	if tm == 0 {
		goto fA
	}
	j0 = cu
	j1 = cv
	j2 = cw
fB:
	tn = m.G1
	if tn == 0 {
		goto fC
	}
	fY = j0
fD:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(dB == 2) != 0 {
		goto fE
	}
fF:
	ts = m.G1
	if ts == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	tC = m.G1
	if tC == 1 {
		h = c
		i = cm
		j = ax
		k = dA
		l = aX
		n = d
		f = aI
		g = x
		o = ab
		p = cl
		q = z
		r = 18
		goto a
	}
	bC = j3
	goto bK
fj:
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV - 20
	sW = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(sW)))
	sX = *(*int32)(unsafe.Add(a, uint32(co)))
	sY = *(*int32)(unsafe.Add(a, uint32(co)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(co)+8))
	s0 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	s1 = *(*int32)(unsafe.Add(a, uint32(co)+16))
	ay = sX
	cp = sY
	cq = s1
	jR = sZ
	jS = s0
	goto fk
t:
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = f2
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + 4
	ty = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = f0
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + 20
	j3 = 0
	goto S
fl:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	dB = s8
	goto fm
fn:
	ta = m.G0
	jT = ta - 16
	m.G0 = jT
	bB = base.B2i32(ay == 0)
	cr = jT
	goto fo
fp:
	if bB != 0 {
		cu = cp
		cv = cq
		cw = bB
		goto s
	}
	if ay&3 != 0 {
		cu = cp
		cv = cq
		cw = bB
		goto s
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if tc&31 != 12 {
		cu = cp
		cv = cq
		cw = bB
		goto s
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	jV = jU & -2
	fV = jV
	cs = jU
	ct = jV
	goto fq
fr:
	dC = fV
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC == 18084560 {
		jX = dC
		goto fw
	}
	fW = *(*int32)(unsafe.Add(a, uint32(dC+52)))
	if fW != 0 {
		dC = fW
		goto fH
	}
	fX = fW
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn4013(m, ct, 18084560)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		fZ = fX
		f0 = cs
		f1 = ct
		f2 = 0
		goto t
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	jY = ay + 20
	if cs&1 == 0 {
		goto fI
	}
	dD = jY
fJ:
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(dD+28))))
	if tj&14336 == 6144 {
		j0 = dD
		j1 = cs
		j2 = ct
		goto fB
	}
	m.G0 = cr + 16
	j3 = dD
	goto S
fI:
	ti = *(*int32)(unsafe.Add(a, uint32(jY)))
	dD = ti
	goto fJ
fy:
	m.StepsLeft = b - 1
	Fn4014(m, ay, 16877069)
	a = m.M
	b = m.StepsLeft
	jZ = 1
	tl = m.G1
	if tl == jZ {
		fZ = cu
		f0 = cv
		f1 = cw
		f2 = jZ
		goto t
	}
	goto fz
fA:
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	to = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	tp = Fn6051(m, ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cr))) = tp
	fY = to
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn3987(m, fY, 16995033, cr)
	a = m.M
	b = m.StepsLeft
	tr = m.G1
	if tr == 1 {
		fZ = fY
		f0 = j1
		f1 = j2
		f2 = 2
		goto t
	}
	goto fF
fG:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	j4 = 28
	f3 = bC + j4
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(f3))))
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(ab+j4))))
	tG = tE&51199 | tF&14336
	*(*uint16)(unsafe.Add(a, uint32(f3))) = uint16(tG)
	j5 = 16
	tH = *(*int32)(unsafe.Add(a, uint32(ab+j5)))
	*(*int32)(unsafe.Add(a, uint32(bC+j5))) = tH
	j6 = 20
	j7 = bC + j6
	tI = *(*int32)(unsafe.Add(a, uint32(ab+j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = tI
	aH = j7
	O = ax
	ad = f3
	ae = bC
	W = aI
	X = x
	af = ab
	ag = cl
	ah = z
	goto c
bN:
	tK = base.B2i32(t == 0)
	if t == 0 {
		aB = E
		ac = t
		aC = tK
		aD = aY
		aj = a5
		aE = F
		aF = G
		goto d
	}
	j9 = t & 2
	if j9 != 0 {
		aB = E
		ac = t
		aC = j9
		aD = aY
		aj = a5
		aE = F
		aF = G
		goto d
	}
	ka = *(*int32)(unsafe.Add(a, uint32(t)))
	kb = base.B2i32(ka&31 != 10)
	if ka&31 != 10 {
		aB = E
		ac = t
		aC = kb
		aD = aY
		aj = a5
		aE = F
		aF = G
		goto d
	}
	f4 = kb
	goto bO
bP:
	f5 = 0
	tM = m.G1
	if tM == 2 {
		goto fK
	}
	dE = t
	bD = f5
	kc = f5
fL:
	tU = m.G1
	if tU == 2 {
		goto fM
	}
	kd = f5
fN:
	t1 = m.G1
	if t1 == 0 {
		goto fO
	}
	bE = kc
fP:
	t3 = m.G1
	kf = 0
	if base.B2i32(t3 == kf)|base.B2i32(kd == kf) != 0 {
		goto fQ
	}
	aZ = dE
fR:
	t6 = m.G1
	if t6 == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	uk = m.G1
	if uk == 1 {
		h = c
		i = E
		j = t
		k = f4
		l = aY
		n = d
		f = a5
		g = x
		o = F
		p = G
		q = z
		r = 19
		goto a
	}
	dG = km
	goto bQ
fK:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 12
	tQ = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tR = *(*int32)(unsafe.Add(a, uint32(f6)))
	tS = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	tT = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	dE = tR
	bD = tT
	kc = tS
	goto fL
fT:
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = 0
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 4
	ug = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = dE
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = bE
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 12
	km = 0
	goto T
fM:
	tV = m.G2
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = tX - 4
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	kd = t0
	goto fN
fO:
	t2 = m.G0
	ke = t2 - 16
	m.G0 = ke
	bE = ke
	goto fP
fQ:
	m.StepsLeft = b - 1
	t4 = Fn6092(m, dE)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		goto fT
	}
	aZ = t4
	goto fR
fS:
	if aZ&1 != 0 {
		goto fU
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if kh&16384 == 0 {
		goto fV
	}
	f7 = aZ + 12
	ki = int32(uint32(kh)>>15) & 511
fW:
	dF = f7
	f8 = ki<<2 + f7
fX:
	cy = f8
	f9 = dF - f8
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cy) <= uint32(dF) {
		goto fZ
	}
	kj = 4
	kk = cy - kj
	t9 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if t9 == 0 {
		cy = kk
		f9 = f9 + kj
		goto fY
	}
fZ:
	if cy == dF {
		goto f0
	}
	ua = *(*int32)(unsafe.Add(a, uint32(cy-4)))
	kl = base.I32_clz(ua)
	if bD != 0 {
		goto f1
	}
f2:
	gb = 0 - (f9 + int32(uint32(kl)>>3))
U:
	m.G0 = bE + 16
	km = gb
	goto T
fU:
	kg = aZ >> 31
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = aZ>>1 ^ kg - kg
	dF = bE + 12
	f8 = bE + 16
	goto fX
fV:
	t7 = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	t8 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	f7 = t7
	ki = t8
	goto fW
f0:
	ga = 0
	if bD == ga {
		gb = ga
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	gb = ga
	goto U
f1:
	*(*int32)(unsafe.Add(a, uint32(bD))) = kl & 7
	goto f2
bR:
	um = base.B2i32(8 < uint32(dG))
	if 8 < uint32(dG) {
		aB = E
		ac = t
		aC = um
		aD = aY
		aj = a5
		aE = F
		aF = G
		goto d
	}
	dH = c + 152
	bJ = 1
	goto bS
bT:
	cz = 0
	uo = m.G1
	if uo == 2 {
		goto f3
	}
	cA = t
	gd = dH
	ge = 1
	gf = 8
	gg = cz
	gh = 64
	kn = cz
	gi = cz
	gj = cz
f4:
	uC = m.G1
	if uC == 2 {
		goto f5
	}
	gk = cz
f6:
	uJ = m.G1
	if uJ == 0 {
		goto f7
	}
	a0 = kn
f8:
	uL = m.G1
	ko = 0
	if base.B2i32(uL == ko)|base.B2i32(gk == ko) != 0 {
		goto f9
	}
	gm = cA
ga:
	uO = m.G1
	if uO == 0 {
		goto gb
	}
	dI = gm
	gu = gi
	gv = gj
gc:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(gk == 1) != 0 {
		goto gd
	}
	kt = dI
ge:
	uU = m.G1
	if uU == 0 {
		goto gf
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	u4 = m.G1
	if u4 == 1 {
		h = c
		i = E
		j = t
		k = dH
		l = aY
		n = d
		f = bJ
		g = x
		o = F
		p = G
		q = z
		r = 20
		goto a
	}
	S = ky
	goto bU
f3:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 36
	us = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(us)))
	ut = *(*int32)(unsafe.Add(a, uint32(az)))
	uu = *(*int32)(unsafe.Add(a, uint32(az)+8))
	uv = *(*int32)(unsafe.Add(a, uint32(az)+12))
	uw = *(*int32)(unsafe.Add(a, uint32(az)+16))
	ux = *(*int32)(unsafe.Add(a, uint32(az)+20))
	uy = *(*int32)(unsafe.Add(a, uint32(az)+24))
	uz = *(*int32)(unsafe.Add(a, uint32(az)+28))
	uA = *(*int32)(unsafe.Add(a, uint32(az)+32))
	uB = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cA = ut
	gd = uB
	ge = uu
	gf = uv
	gg = uw
	gh = ux
	kn = uy
	gi = uz
	gj = uA
	goto f4
W:
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = kx
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 4
	u0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ku
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = gg
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = gh
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = kv
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = kw
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + 36
	ky = 0
	goto V
f5:
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF - 4
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	gk = uI
	goto f6
f7:
	uK = m.G0
	gl = uK - 16
	m.G0 = gl
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = cA
	a0 = gl
	goto f8
f9:
	m.StepsLeft = b - 1
	uM = Fn6092(m, cA)
	a = m.M
	b = m.StepsLeft
	uN = m.G1
	if uN == 1 {
		ku = cA
		kv = gi
		kw = gj
		kx = 0
		goto W
	}
	gm = uM
	goto ga
gb:
	kp = a0 + 12
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = kp
	*(*int32)(unsafe.Add(a, uint32(kp))) = gm
	kq = 1
	bh = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if bh&kq != 0 {
		goto gg
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gp&8192 != 0 {
		goto gh
	}
	gq = -1
gi:
	if gp&16384 == 0 {
		goto gj
	}
	gr = int32(uint32(gp)>>15) & 511
	gs = gq
	gt = bh + 12
X:
	dI = gt
	gu = gr
	gv = gs
	goto gc
gg:
	kr = 1
	gn = bh >> 31
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bh>>(uint(kr)%32) ^ gn - gn
	gr = kq
	gs = gn | kr
	gt = a0 + 8
	goto X
gh:
	gq = 1
	goto gi
gj:
	uP = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	uQ = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	gr = uP
	gs = gq
	gt = uQ
	goto X
gd:
	m.StepsLeft = b - 1
	uS = Fn3266(m, gv, dI, gu, gd, ge, gf, gg, gh)
	a = m.M
	b = m.StepsLeft
	ks = 1
	uT = m.G1
	if uT == ks {
		ku = dI
		kv = gu
		kw = gv
		kx = ks
		goto W
	}
	kt = uS
	goto ge
gf:
	m.G0 = a0 + 16
	ky = kt
	goto V
bV:
	kz = S + 1
	switch kz {
	case 0:
		goto gk
	case 1:
		a1 = E
		cB = t
		cC = kz
		bi = S
		aJ = bJ
		bj = F
		T = G
		goto j
	default:
	}
	u6 = base.B2i32(S != 1)
	if S != 1 {
		aB = E
		ac = t
		aC = u6
		aD = S
		aj = bJ
		aE = F
		aF = G
		goto d
	}
	cO = *(*int64)(unsafe.Add(a, uint32(c)+152))
	kB = base.B2i32(4611686018427387903 < uint64(cO))
	if 4611686018427387903 < uint64(cO) {
		aB = E
		ac = t
		aC = kB
		aD = S
		aj = cO
		aE = F
		aF = G
		goto d
	}
	ha = 1
	a1 = E
	cB = t
	cC = kB
	bi = S
	aJ = cO<<(uint(ha)%64) | ha
	bj = F
	T = G
	goto j
gk:
	cN = *(*int64)(unsafe.Add(a, uint32(c)+152))
	kA = base.B2i32(4611686018427387904 < uint64(cN))
	if 4611686018427387904 < uint64(cN) {
		aB = E
		ac = t
		aC = kA
		aD = S
		aj = cN
		aE = F
		aF = G
		goto d
	}
	g9 = 1
	a1 = E
	cB = t
	cC = kA
	bi = S
	aJ = g9 - cN<<(uint(g9)%64)
	bj = F
	T = G
	goto j
bW:
	hb = aj
	goto bX
bY:
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	hc = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c))) = hc
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = hc
	cD = c + 88
	cE = c + 8
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn8205(m, cD, cE, c)
	a = m.M
	b = m.StepsLeft
	va = m.G1
	if va == 1 {
		h = c
		i = a1
		j = cD
		k = cE
		l = bi
		n = d
		f = aJ
		g = x
		o = bj
		p = T
		q = z
		r = 21
		goto a
	}
	goto b1
b2:
	k1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	ak = k1
	goto b3
b4:
	gw = 0
	vd = m.G1
	if vd == 2 {
		goto gl
	}
	gx = a1
	gy = 32
	dJ = 18084560
	kC = gw
	kD = gw
gm:
	vn = m.G1
	if vn == 2 {
		goto gn
	}
	kE = gw
gp:
	vu = m.G1
	if vu == 0 {
		goto gq
	}
	gA = kC
	gB = kD
gr:
	vz = m.G1
	kG = 0
	if base.B2i32(vz == kG)|base.B2i32(kE == kG) != 0 {
		goto gs
	}
	kH = dJ
gt:
	vC = m.G1
	if vC == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	vM = m.G1
	if vM == 1 {
		h = c
		i = a1
		j = cD
		k = cE
		l = bi
		n = d
		f = ak
		g = x
		o = bj
		p = T
		q = z
		r = 22
		goto a
	}
	aG = kI
	goto b5
gl:
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg - 20
	vh = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(vh)))
	vi = *(*int32)(unsafe.Add(a, uint32(cF)))
	vj = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	vk = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	vl = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	vm = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	gx = vi
	gy = vj
	dJ = vk
	kC = vm
	kD = vl
	goto gm
gv:
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = 0
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 4
	vI = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = gx
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = gA
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 20
	kI = 0
	goto Y
gn:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 4
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	kE = vt
	goto gp
gq:
	vv = m.G0
	gz = vv - 16
	m.G0 = gz
	kF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(gz)+12)) = kF
	vw = *(*int32)(unsafe.Add(a, uint32(kF+28)))
	vx = *(*int32)(unsafe.Add(a, uint32(vw+12)))
	vy = *(*int32)(unsafe.Add(a, uint32(vx+328)))
	gA = vy
	gB = gz
	goto gr
gs:
	m.StepsLeft = b - 1
	vA = Fn4468(m, gA, gx, gy, dJ)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		goto gv
	}
	kH = vA
	goto gt
gu:
	m.G0 = gB + 16
	kI = kH
	goto Y
b6:
	dK = aG + 20
	kJ = aG + 16
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	if vO&1 == 0 {
		goto gw
	}
	dL = dK
gx:
	*(*int64)(unsafe.Add(a, uint32(dL))) = 1
	*(*int32)(unsafe.Add(a, uint32(dL+20))) = 2
	bF = dL + 28
	vQ = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	cH = vQ&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(cH)
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	if vR&1 == 0 {
		goto gy
	}
	gC = dK
gz:
	*(*int64)(unsafe.Add(a, uint32(gC))) = ak
	kK = gC + 28
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(kK))))
	vU = vT & 51199
	*(*uint16)(unsafe.Add(a, uint32(kK))) = uint16(vU)
	a2 = base.I32_wrap_i64(ak)
	kL = a2 & 1
	if kL != 0 {
		aH = kL
		O = aG
		ad = bF
		ae = a2
		W = ak
		X = x
		af = cH
		ag = T
		ah = z
		goto c
	}
	vV = base.B2i32(a2 == 0)
	if a2 == 0 {
		aH = vV
		O = aG
		ad = bF
		ae = a2
		W = ak
		X = x
		af = cH
		ag = T
		ah = z
		goto c
	}
	gD = a2 & 2
	if gD != 0 {
		aH = gD
		O = aG
		ad = bF
		ae = a2
		W = ak
		X = x
		af = cH
		ag = T
		ah = z
		goto c
	}
	gE = gD
	gF = bF
	dM = a2
	gG = cH
	goto b7
gw:
	vP = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = vP
	goto gx
gy:
	vS = *(*int32)(unsafe.Add(a, uint32(dK)))
	gC = vS
	goto gz
b8:
	m.StepsLeft = b - 1
	Fn4461(m, aG, dM)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		h = c
		i = gE
		j = aG
		k = gF
		l = dM
		n = d
		f = ak
		g = x
		o = gG
		p = T
		q = z
		r = 23
		goto a
	}
	goto b9
ca:
	cI = aH
	goto cb
cc:
	kM = vY
	goto cd
ce:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(e == 24) != 0 {
		goto gA
	}
	kN = cI
gB:
	kO = kN
	goto cf
gA:
	m.StepsLeft = b - 1
	v1 = Fn8287(m, O, d)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		h = c
		i = cI
		j = O
		k = ad
		l = ae
		n = d
		f = W
		g = X
		o = af
		p = ag
		q = ah
		r = 24
		goto a
	}
	kN = v1
	goto gB
cg:
	m.G0 = c + 160
	m.StepsLeft = b
	return O
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gH
	v5 = *(*int32)(unsafe.Add(a, _consts[4]))
	gI = c + 80
	gJ = v5
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn3987(m, gJ, 16995352, gI)
	a = m.M
	b = m.StepsLeft
	v7 = m.G1
	if v7 == 1 {
		h = gI
		i = gJ
		j = kQ
		k = kR
		l = gH
		n = kS
		f = hd
		g = he
		o = kT
		p = kU
		q = kV
		r = 25
		goto a
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, lh, li, lj, lk, ll, N, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, ly, lz, c, d, cp, v, cq, g5, g6, cr, cs, ct, A int32
	var w, cu, B, lA, lB, lC, lD, lE, lF, lG, f, lH, lI, g7, bI, e int32
	var lJ, g8, lK, g9, eT, lL, lM, lN, lO, lP, lQ, lR, aa, lS, lT, lU int32
	var lV, lW, lX, lY, cv, lZ, eU, l4, ha, hb, hc, l5, l6, hd, cw, l7 int32
	var he, l8, l9, cx, ma, hf, mb, mc, cy, md, hg, me, mf, eV, eW, mg int32
	var mh, mi, mj, mk, hh, ml, mm, mn, mo, mp, mq, mr, hi, hj, y, hk int32
	var x, eX, cz, aE, G, ms, cA, mt, mu, hl, mv, at, mw, cB, mx, hm int32
	var my, bJ, bK, mz, hn, mA, ho, mB, mC, aF, mD, mE, cC, hp, hq, hr int32
	var hs, aG, ba, mF, aH, eY, cD, mG, cE, eZ, ht, hu, hv, hw, hx, ab int32
	var ac, T, U, mH, mI, mJ, bL, cF, mK, mL, mM, ad, mN, cG, cH, e0 int32
	var hy, hz, e1, bb, cI, mO, hA, mP, mQ, mR, mS, mT, hB, mU, mV, e2 int32
	var e3, mW, mX, mY, mZ, m0, m1, m2, e4, m3, m4, bc, m5, hC, m6, m7 int32
	var e5, m8, hD, m9, na, hE, nb, hF, hG, nc, hH, hI, nd, ne, nf, ng int32
	var nh, ni, hJ, nj, nk, nl, hK, nm, cJ, nn, cK, no, np, nq, nr, ns int32
	var cL, nt, nu, nv, nw, cM, hL, hM, hN, nx, ny, nz, nA, nB, nC, nD int32
	var e6, nE, nF, e7, cN, cO, e8, nG, hO, nH, nI, cP, nJ, nK, hP, hQ int32
	var nL, nM, hR, nN, hS, hT, nO, hU, hV, nP, nQ, nR, nS, nT, nU, cQ int32
	var nV, nW, nX, hW, nY, cR, nZ, cS, n0, bM, n1, n2, n3, n4, n5, aI int32
	var n6, n7, n8, n9, oa, ob, oc, bN, bd, hX, hY, e9, fa, fb, od, oe int32
	var of, og, oh, oi, oj, cT, ok, ol, hZ, om, on, fc, be, oo, op, cU int32
	var oq, h0, or, os, cV, ot, ou, cW, ov, ow, h1, ox, fd, oy, fe, oz int32
	var h2, ff, oA, oB, oC, fg, fh, fi, fj, fk, oD, oE, oF, oG, oH, oI int32
	var aJ, oJ, oK, oL, oM, oN, oO, oP, h3, cX, X, fl, ae, oQ, h4, al int32
	var au, oR, oS, h5, oT, oU, aK, fm, oV, bO, h6, h7, oW, oX, h8, h9 int32
	var oY, cY, ia, oZ, ib, ic, o0, id, o1, cZ, o2, fn, fo, ie, ig, fp int32
	var bf, o3, fq, o4, o5, o6, o7, o8, ih, o9, pa, ii, ij, pb, pc, pd int32
	var pe, pf, pg, ph, ik, pi, pj, il, pk, c0, c1, pl, pm, im, c2, pn int32
	var in, po, pp, io, fr, pq, pr, ps, pt, pu, pv, pw, ip, px, py, pz int32
	var iq, pA, am, pB, pC, ir, pD, is, bg, c3, pE, c4, pF, pG, c5, bP int32
	var bQ, pH, pI, pJ, c6, pK, it, pL, iu, iv, bh, c7, c8, c9, iw, pM int32
	var ix, fs, da, db, dc, dd, pN, pO, pP, pQ, pR, bR, ft, fu, bS, de int32
	var bT, bU, bV, bW, pS, fv, pT, pU, pV, pW, pX, iy, pY, pZ, iz, iA int32
	var p0, p1, p2, p3, p4, p5, p6, iB, p7, p8, iC, p9, df, dg, qa, qb int32
	var iD, dh, qc, iE, qd, qe, iF, fw, qf, qg, qh, qi, qj, qk, ql, iG int32
	var qm, qn, qo, iH, qp, an, qq, qr, qs, qt, iI, bi, di, qu, dj, qv int32
	var qw, dk, bX, bY, qx, qy, qz, dl, qA, iJ, qB, iK, iL, dm, bj, dn int32
	var do, qC, iM, iN, iO, iP, O, bk, J, fx, aL, ao, L, af, dp, qD int32
	var dq, qE, qF, fy, H, qG, iQ, fz, qH, fA, qI, qJ, qK, qL, qM, iR int32
	var qN, qO, iS, iT, qP, qQ, qR, qS, qT, qU, qV, iU, qW, qX, iV, qY int32
	var dr, ds, qZ, q0, iW, dt, q1, iX, q2, q3, iY, fB, q4, q5, q6, q7 int32
	var q8, q9, ra, iZ, rb, rc, rd, i0, re, ap, rf, rg, rh, ri, i1, bl int32
	var du, rj, dv, rk, rl, dw, bZ, b0, rm, rn, ro, dx, rp, i2, rq, i3 int32
	var i4, dy, bm, dz, dA, rr, i5, i6, i7, i8, fC, b1, b2, dB, rs, aM int32
	var rt, i9, ja, jb, jc, V, dC, jd, fD, dD, b3, ru, rv, fE, R, rw int32
	var fF, je, jf, fG, bn, rx, fH, ry, rz, rA, rB, rC, jg, rD, rE, jh int32
	var ji, rF, rG, rH, rI, rJ, rK, rL, jj, rM, rN, jk, rO, dE, dF, rP int32
	var rQ, jl, dG, rR, jm, rS, rT, jn, fI, rU, rV, rW, rX, rY, rZ, r0 int32
	var jo, r1, r2, r3, jp, r4, aq, r5, r6, r7, r8, jq, bo, dH, r9, dI int32
	var sa, sb, dJ, b4, b5, sc, sd, se, dK, sf, sg, jr, bp, dL, dM, dN int32
	var js, sh, jt, b6, ar, as, b7, si, bq, ju, fJ, fK, b8, aN, sj, jv int32
	var fL, sk, dO, sl, sm, sn, so, sp, dP, sq, sr, ss, st, dQ, jw, jx int32
	var jy, su, sv, sw, sx, sy, sz, sA, fM, sB, sC, fN, dR, dS, fO, sD int32
	var jz, sE, sF, dT, sG, sH, jA, jB, sI, sJ, jC, sK, jD, jE, sL, jF int32
	var jG, sM, sN, sO, sP, sQ, sR, dU, sS, sT, sU, jH, sV, br, sW, jI int32
	var sX, sY, sZ, s0, s1, jJ, s2, s3, fP, fQ, s4, s5, s6, s7, s8, s9 int32
	var ta, fR, tb, tc, bs, td, jK, te, tf, fS, tg, jL, th, ti, jM, tj int32
	var jN, jO, tk, jP, jQ, tl, tm, tn, to, tp, tq, jR, tr, ts, tt, jS int32
	var tu, dV, tv, tw, dW, tx, dX, ty, tz, tA, tB, tC, dY, tD, tE, tF int32
	var tG, dZ, jT, jU, jV, tH, tI, tJ, tK, tL, tM, tN, fT, tO, tP, fU int32
	var d0, d1, fV, tQ, jW, tR, tS, d2, tT, tU, jX, jY, tV, tW, jZ, tX int32
	var j0, j1, tY, j2, j3, tZ, t0, t1, t2, t3, t4, d3, t5, t6, t7, j4 int32
	var t8, d4, t9, d5, ua, b9, ub, uc, ud, ue, uf, aO, ug, uh, ui, uj int32
	var uk, ul, um, ca, bt, j5, j6, fW, fX, fY, un, uo, up, uq, ur, us int32
	var ut, d6, uu, uv, j7, uw, ux, fZ, bu, uy, uz, d7, uA, j8, uB, uC int32
	var d8, uD, uE, d9, uF, uG, j9, uH, f0, uI, f1, uJ, ka, f2, uK, uL int32
	var uM, f3, f4, f5, f6, f7, uN, uO, uP, uQ, uR, uS, aP, uT, uU, uV int32
	var uW, aQ, ag, aR, I, Y, C, D, E, z, F, uX, kb, uY, ea, aS int32
	var uZ, u0, eb, u1, ec, u2, cb, u3, u4, u5, u6, u7, ed, u8, u9, va int32
	var vb, ee, kc, kd, ke, vc, vd, ve, vf, vg, vh, vi, kf, vj, vk, f8 int32
	var kg, kh, ki, kj, kk, vl, ef, vm, kl, eg, km, eh, vn, kn, vo, ko int32
	var kp, kq, kr, ks, vp, f9, ga, vq, kt, vr, vs, vt, vu, vv, vw, vx int32
	var vy, ei, vz, vA, vB, vC, ku, vD, vE, cc, vF, vG, vH, aT, vI, aU int32
	var vJ, vK, vL, Z, vM, vN, ej, vO, vP, gb, vQ, kv, vR, kw, ek, el int32
	var vS, em, vT, en, vU, vV, vW, vX, vY, cd, vZ, v0, v1, v2, v3, ce int32
	var bv, kx, ky, gc, v4, v5, v6, v7, v8, v9, wa, eo, wb, wc, kz, wd int32
	var we, gd, av, wf, ep, wg, kA, wh, wi, eq, wj, wk, er, wl, wm, kB int32
	var wn, ge, wo, wp, wq, gf, gg, gh, wr, kC, ws, wt, wu, gi, gj, gk int32
	var gl, gm, wv, ww, wx, wy, wz, wA, cf, wB, wC, wD, wE, kD, wF, kE int32
	var es, et, wG, wH, eu, wI, wJ, wK, wL, wM, cg, wN, wO, wP, wQ, wR int32
	var ch, bw, kF, kG, gn, wS, wT, wU, wV, wW, wX, wY, ev, wZ, w0, kH int32
	var w1, w2, gp, aw, w3, ew, w4, kI, w5, w6, ex, w7, w8, ey, w9, xa int32
	var kJ, xb, gq, xc, xd, xe, gr, gs, gt, xf, kK, xg, xh, xi, gu, gv int32
	var gw, gx, gy, xj, xk, xl, xm, xn, xo, ci, xp, xq, xr, xs, xt, kL int32
	var ez, gz, xu, kM, kN, kO, aV, eA, kP, ax, ay, xv, cj, xw, xx, gA int32
	var xy, ck, eB, gB, xz, gC, xA, xB, xC, xD, xE, gD, xF, xG, xH, eC int32
	var kQ, kR, xI, xJ, xK, xL, xM, xN, xO, gE, xP, xQ, kS, kT, xR, eD int32
	var bx, xS, kU, xT, xU, gF, xV, xW, xX, xY, kV, xZ, x0, kW, kX, x1 int32
	var x2, x3, x4, x5, x6, gG, x7, x8, x9, ya, yb, yc, eE, az, aA, by int32
	var aB, yd, ye, kY, yf, eF, yg, kZ, yh, yi, yj, yk, yl, k0, ym, yn int32
	var k1, k2, eG, cl, eH, cm, yo, yp, yq, gH, yr, P, S, k3, ah, ai int32
	var aj, K, ak, ys, gI, yt, yu, yv, eI, yw, yx, yy, eJ, yz, k4, yA int32
	var yB, cn, yC, k5, yD, yE, yF, gJ, yG, aW, yH, yI, eK, yJ, yK, yL int32
	var co, yM, yN, yO, k6, aX, yP, k7, aY, yQ, gK, gL, eL, yR, yS, bz int32
	var bA, bB, bC, bD, bE, bF, bG, yT, k8, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, yU, yV, eM, yW, yX, yY, aC, aZ, aD, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, yZ, gY, y0, y1, y2, y3, y4, eN int32
	var y5, y6, y7, y8, bH, eO, gZ, k9, y9, za, zb, zc, zd, ze, zf, g0 int32
	var zg, g1, zh, eP, eQ, la, zi, lb, zj, eR, g2, zk, lc, zl, zm, g3 int32
	var zn, zo, g4, zp, ld, zq, zr, le, lf, lg, zs, zt, zu, zv, zw, zx int32
	var eS, zy, zz, zA, zB, zC, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, zD, zE, zF, zG, zH, zI, Q, zJ, zK, zL int32
	_, _ = ws, xg
	W = 0
	lh = m.G1
	if lh == 2 {
		goto ak
	}
	c = l0
	d = l1
	cp = l2
	v = l3
	cq = W
	g5 = W
	g6 = W
	cr = W
	cs = W
	ct = W
	A = W
	w = W
	cu = W
	B = W
al:
	lA = m.G1
	if lA == 2 {
		goto am
	}
	f = W
an:
	lH = m.G1
	if lH == 0 {
		goto ao
	}
	bI = g5
	e = g6
ap:
	lJ = m.G1
	if bI != 0 {
		goto aq
	}
	g8 = 1
ar:
	if g8 != 0 {
		goto as
	}
	k8 = c
	gM = d
	gN = cp
	gO = v
	gP = cq
	gQ = bI
	gR = cr
	gS = cs
	gT = ct
	gU = A
	gV = w
	gW = cu
	gX = B
at:
	yU = m.G1
	if yU == 0 {
		goto au
	}
	eM = k8
av:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(f == 32) != 0 {
		goto aw
	}
ax:
	yY = m.G1
	if yY == 0 {
		goto ay
	}
	aC = eM
	aZ = gM
	aD = gN
	a0 = gO
	a1 = gP
	a2 = gQ
	a3 = gR
	a4 = gS
	a5 = gT
	a6 = gU
	a7 = gV
	a8 = gW
	a9 = gX
b:
	yZ = m.G1
	if base.B2i32(yZ == 0)|base.B2i32(f == 33) != 0 {
		goto az
	}
aA:
	zC = m.G1
	if zC == 0 {
		goto aB
	}
	m.StepsLeft = b
	return
ak:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 56
	ll = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(N)))
	ln = *(*int32)(unsafe.Add(a, uint32(N)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(N)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(N)+20))
	lr = *(*int32)(unsafe.Add(a, uint32(N)+24))
	ls = *(*int32)(unsafe.Add(a, uint32(N)+28))
	lt = *(*int32)(unsafe.Add(a, uint32(N)+32))
	lu = *(*int32)(unsafe.Add(a, uint32(N)+36))
	lv = *(*int32)(unsafe.Add(a, uint32(N)+40))
	lw = *(*int32)(unsafe.Add(a, uint32(N)+44))
	lx = *(*int32)(unsafe.Add(a, uint32(N)+48))
	ly = *(*int32)(unsafe.Add(a, uint32(N)+52))
	lz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = lm
	d = lz
	cp = ln
	v = lo
	cq = lp
	g5 = lq
	g6 = lr
	cr = ls
	cs = lt
	ct = lu
	A = lv
	w = lw
	cu = lx
	B = ly
	goto al
a:
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = u
	zF = m.G2
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = zH + 4
	zI = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = t
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL + 56
	m.StepsLeft = b
	return
am:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	f = lG
	goto an
ao:
	lI = m.G0
	g7 = lI - 80
	m.G0 = g7
	bI = base.B2i32(c == 2)
	e = g7
	goto ap
aq:
	g8 = lJ
	goto ar
as:
	lK = m.G1
	g9 = 0
	if base.B2i32(lK == g9)|base.B2i32(f == g9) != 0 {
		goto aC
	}
aD:
	mr = m.G1
	if mr == 0 {
		goto aE
	}
	hi = bI
	hj = cu
aF:
	y = cp
	hk = cq
	x = hi
	eX = cr
	cz = cs
	aE = ct
	G = hj
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = m.G1
	if ms != 0 {
		goto aH
	}
	cA = e + 72
aI:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(f == 1) != 0 {
		goto aJ
	}
	at = eX
aK:
	mw = m.G1
	if mw != 0 {
		goto aL
	}
	cB = base.B2i32(at == 0)
aM:
	mx = m.G1
	if mx == 0 {
		goto aN
	}
	bJ = cB
	bK = cz
aO:
	mz = m.G1
	if bJ != 0 {
		goto aP
	}
	hn = 1
aQ:
	if hn != 0 {
		goto aR
	}
	hs = bJ
	aG = at
	ba = bK
aS:
	mF = m.G1
	if mF == 0 {
		goto aT
	}
	hv = hs
	hw = ba
	hx = aE
aU:
	ab = hv
	ac = aG
	T = hw
	U = hx
c:
	mH = m.G1
	if mH == 0 {
		goto aV
	}
	bL = ab
	cF = ac
aW:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(f == 3) != 0 {
		goto aX
	}
	ad = cF
aY:
	mN = m.G1
	if mN == 0 {
		goto aZ
	}
	e1 = bL
	bb = T
	cI = U
a0:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(f == 4) != 0 {
		goto a1
	}
	cJ = e1
a2:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(f == 5) != 0 {
		goto a3
	}
	cR = cI
a4:
	nZ = m.G1
	if nZ == 0 {
		goto a5
	}
	cS = cJ
a6:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(f == 6) != 0 {
		goto a7
	}
a8:
	oN = m.G1
	if oN == 0 {
		goto a9
	}
	h3 = cS
ba:
	cX = h3
	X = ad
	fl = bb
	ae = cR
r:
	oQ = m.G1
	if oQ == 0 {
		goto bb
	}
	al = cX
	au = fl
bc:
	oR = m.G1
	if oR == 0 {
		goto bd
	}
	cZ = y
be:
	o2 = m.G1
	if o2 == 0 {
		goto bf
	}
	fp = cZ
	bf = au
bg:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(f == 7) != 0 {
		goto bh
	}
	am = al
bi:
	pB = m.G1
	if pB == 0 {
		goto bj
	}
	bg = fp
	c3 = ae
bk:
	pE = m.G1
	if pE == 0 {
		goto bl
	}
	c5 = am
	bP = bf
	bQ = c3
bm:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(f == 8) != 0 {
		goto bn
	}
	c6 = c5
bo:
	pK = m.G1
	if pK == 0 {
		goto bp
	}
	iu = bg
	iv = c6
bq:
	bh = iu
	c7 = iv
	c8 = bP
	c9 = bQ
f:
	if bh != 0 {
		goto br
	}
	iw = x + 16
bs:
	pM = m.G1
	if pM != 0 {
		goto bt
	}
	ix = iw
bu:
	fs = bh
	da = c7
	db = c8
	dc = c9
	dd = ix
s:
	pN = m.G1
	if pN == 0 {
		goto bv
	}
	bR = fs
	ft = da
	fu = dd
	bS = X
	de = db
	bT = dc
	bU = A
	bV = G
	bW = B
bw:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(f == 9) != 0 {
		goto bx
	}
	an = ft
by:
	qq = m.G1
	if qq == 0 {
		goto bz
	}
	bi = fu
	di = de
bA:
	qu = m.G1
	if qu == 0 {
		goto bB
	}
	dk = an
	bX = di
	bY = bT
bC:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(f == 10) != 0 {
		goto bD
	}
	dl = dk
bE:
	qA = m.G1
	if qA == 0 {
		goto bF
	}
	iK = dl
	iL = bi
bG:
	dm = iK
	bj = iL
	dn = bX
	do = bY
g:
	qC = m.G1
	if qC != 0 {
		goto bH
	}
	iM = c + 16
	if bj != 0 {
		goto bI
	}
	iN = iM
bJ:
	iO = iM
	iP = iN
bK:
	O = bR
	bk = iO
	J = bS
	fx = dn
	aL = do
	ao = bU
	L = bV
	af = bW
	dp = iP
t:
	qD = m.G1
	if qD == 0 {
		goto bL
	}
	fy = dp
	H = fx
bM:
	qG = m.G1
	if qG == 0 {
		goto bN
	}
	fz = fy
bO:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(f == 11) != 0 {
		goto bP
	}
	ap = bk
bQ:
	rf = m.G1
	if rf == 0 {
		goto bR
	}
	bl = fz
	du = aL
bS:
	rj = m.G1
	if rj == 0 {
		goto bT
	}
	dw = ap
	bZ = du
	b0 = w
bU:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(f == 12) != 0 {
		goto bV
	}
	dx = dw
bW:
	rp = m.G1
	if rp == 0 {
		goto bX
	}
	i3 = dx
	i4 = bl
bY:
	dy = i3
	bm = i4
	dz = bZ
	dA = b0
h:
	rr = m.G1
	if rr != 0 {
		goto bZ
	}
	i5 = c + 16
	if bm != 0 {
		goto b0
	}
	i6 = i5
b1:
	i7 = i5
	i8 = i6
b2:
	fC = i7
	b1 = dz
	b2 = dA
	dB = i8
u:
	rs = m.G1
	if rs == 0 {
		goto b3
	}
	jb = fC
	jc = dB
	V = af
b4:
	dC = jb
	jd = jc
	fD = b1
	dD = ao
	b3 = b2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ru = m.G1
	if ru == 0 {
		goto b6
	}
	fE = dC
	R = jd
b7:
	rw = m.G1
	if rw == 0 {
		goto b8
	}
	fG = fE
	bn = fD
b9:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(f == 13) != 0 {
		goto ca
	}
	aq = dD
cb:
	r5 = m.G1
	if r5 == 0 {
		goto cc
	}
	bo = fG
	dH = b3
cd:
	r9 = m.G1
	if r9 == 0 {
		goto ce
	}
	dJ = bn
	b4 = aq
	b5 = dH
cf:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(f == 14) != 0 {
		goto cg
	}
	dK = dJ
ch:
	sf = m.G1
	if sf == 0 {
		goto ci
	}
	jr = bo
cj:
	bp = jr
	dL = dK
	dM = b4
	dN = b5
i:
	if bp != 0 {
		goto ck
	}
	js = R + 16
cl:
	sh = m.G1
	if sh != 0 {
		goto cm
	}
	jt = js
cn:
	b6 = dL
	ar = dM
	as = dN
	b7 = jt
v:
	si = m.G1
	if si == 0 {
		goto co
	}
	b8 = b7
	aN = b6
cp:
	sj = m.G1
	if sj == 0 {
		goto cq
	}
	fL = R
cr:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(f == 15) != 0 {
		goto cs
	}
	br = fL
ct:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(f == 16) != 0 {
		goto cu
	}
	dV = O
cv:
	tv = m.G1
	if tv == 0 {
		goto cw
	}
	dW = b8
cx:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(f == 17) != 0 {
		goto cy
	}
	d4 = dW
cz:
	t9 = m.G1
	if t9 == 0 {
		goto cA
	}
	d5 = dV
cB:
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(f == 18) != 0 {
		goto cC
	}
cD:
	aQ = d5
	ag = d4
	aR = br
	I = J
	Y = H
	C = aN
	D = ar
	E = as
	z = L
	F = V
d:
	uX = m.G1
	if uX == 0 {
		goto cE
	}
	ea = aQ
	aS = aR
cF:
	uZ = m.G1
	if uZ == 0 {
		goto cG
	}
	eb = ea
cH:
	u1 = m.G1
	if u1 == 0 {
		goto cI
	}
	ec = eb
cJ:
	u2 = m.G1
	if base.B2i32(u2 == 0)|base.B2i32(f == 19) != 0 {
		goto cK
	}
cL:
	ku = ec
cM:
	vD = m.G1
	if vD == 0 {
		goto cN
	}
	cc = ku
cO:
	vF = m.G1
	if base.B2i32(vF == 0)|base.B2i32(f == 20) != 0 {
		goto cP
	}
	aT = v
cQ:
	vI = m.G1
	if vI != 0 {
		goto cR
	}
	aU = e + 56
cS:
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(f == 21) != 0 {
		goto cT
	}
	Z = Y
cU:
	vM = m.G1
	if vM == 0 {
		goto cV
	}
	ek = cc
	el = aS
cW:
	vS = m.G1
	if vS == 0 {
		goto cX
	}
	em = ek
cY:
	vT = m.G1
	if base.B2i32(vT == 0)|base.B2i32(f == 22) != 0 {
		goto cZ
	}
c0:
	kD = em
c1:
	wF = m.G1
	if wF == 0 {
		goto c2
	}
	es = kD
	et = el
c3:
	wG = m.G1
	if wG == 0 {
		goto c4
	}
c5:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(f == 23) != 0 {
		goto c6
	}
w:
	xt = m.G1
	if xt == 0 {
		goto c7
	}
	ez = es
	gz = et
c8:
	xu = m.G1
	if xu == 0 {
		goto c9
	}
	kN = ez
	kO = I
da:
	aV = kN
	eA = aT
	kP = aU
	ax = gz
	ay = kO
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xv = m.G1
	if xv == 0 {
		goto dc
	}
	ck = eA
	eB = kP
	gB = ax
dd:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(f == 24) != 0 {
		goto de
	}
df:
	yb = m.G1
	if yb == 0 {
		goto dg
	}
	eE = aV
	az = ck
	aA = eB
	by = gB
	aB = ay
j:
	yd = m.G1
	if yd == 0 {
		goto dh
	}
	eF = eE
di:
	yg = m.G1
	if eF != 0 {
		goto dj
	}
	kZ = 1
dk:
	if kZ != 0 {
		goto dl
	}
dm:
	yj = m.G1
	if yj == 0 {
		goto dn
	}
	eG = c
	cl = d
	eH = eF
	cm = by
do:
	yo = m.G1
	if base.B2i32(yo == 0)|base.B2i32(f == 26) != 0 {
		goto dp
	}
	gH = eG
dq:
	yr = m.G1
	if yr == 0 {
		bz = gH
		bA = cl
		bB = eH
		bC = az
		bD = aA
		bE = cm
		bF = aB
		bG = Z
		goto e
	}
	P = gH
	S = cl
	k3 = eH
	ah = az
	ai = aA
	aj = cm
	K = aB
	ak = Z
dr:
	ys = m.G1
	if ys != 0 {
		goto ds
	}
	gI = base.B2i32(P == 0)
dt:
	yt = m.G1
	if yt == 0 {
		goto du
	}
	eI = gI
dv:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(f == 27) != 0 {
		goto dw
	}
	eJ = eI
dx:
	yz = m.G1
	if yz == 0 {
		goto dy
	}
	k4 = eJ
dz:
	yA = m.G1
	if yA == 0 {
		goto dA
	}
	cn = k4
dB:
	yC = m.G1
	if cn != 0 {
		goto dC
	}
	k5 = 1
dD:
	if k5 != 0 {
		goto dE
	}
	aW = P
dF:
	yH = m.G1
	if yH == 0 {
		goto dG
	}
	eK = cn
dH:
	yJ = m.G1
	if base.B2i32(yJ == 0)|base.B2i32(f == 29) != 0 {
		goto dI
	}
	co = eK
dJ:
	yM = m.G1
	if yM == 0 {
		goto dK
	}
dL:
	yN = m.G1
	if base.B2i32(yN == 0)|base.B2i32(f == 30) != 0 {
		goto dM
	}
dN:
	k6 = aW
	aX = co
dO:
	yP = m.G1
	if yP == 0 {
		goto dP
	}
	gL = k6
	eL = aj
dQ:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(f == 31) != 0 {
		goto dR
	}
dS:
	bz = gL
	bA = S
	bB = aX
	bC = ah
	bD = ai
	bE = eL
	bF = K
	bG = ak
e:
	yT = m.G1
	if yT == 0 {
		goto dT
	}
	k8 = bz
	gM = bA
	gN = bB
	gO = bC
	gP = bD
	gQ = bE
	gR = bF
	gS = bG
	gT = C
	gU = D
	gV = E
	gW = z
	gX = F
	goto at
aC:
	eT = 0
	lL = m.G1
	if lL == 2 {
		goto dU
	}
	aa = c
dV:
	lS = m.G1
	if lS == 2 {
		goto dW
	}
	cv = eT
dX:
	lZ = m.G1
	if lZ != 0 {
		goto dY
	}
	eU = base.B2i32(aa == 0)
dZ:
	l4 = m.G1
	if l4 == 0 {
		goto d0
	}
	hb = eU
	hc = eT
d1:
	l5 = m.G1
	if l5 == 0 {
		goto d2
	}
	cw = aa
d3:
	l7 = m.G1
	he = 0
	if base.B2i32(l7 == he)|base.B2i32(cv == he) != 0 {
		goto d4
	}
d5:
	l9 = m.G1
	if l9 == 0 {
		goto d6
	}
	cx = cw
d7:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(cv == 1) != 0 {
		goto d8
	}
d9:
	mc = m.G1
	if mc == 0 {
		goto x
	}
	cy = cx
y:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(cv == 2) != 0 {
		goto ea
	}
eb:
	mf = m.G1
	if mf == 0 {
		goto ec
	}
x:
	mq = m.G1
	if mq == 1 {
		g = c
		h = d
		i = cp
		j = v
		k = cq
		l = bI
		n = cr
		o = cs
		p = ct
		q = A
		r = w
		s = cu
		t = B
		u = 0
		goto a
	}
	goto aD
dU:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	aa = lR
	goto dV
k:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = eW
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	hh = 4
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + hh
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = eV
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + hh
	goto x
dW:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	cv = lY
	goto dX
dY:
	eU = eT
	goto dZ
d0:
	if eU != 0 {
		cy = aa
		goto y
	}
	if aa&3 != 0 {
		cy = aa
		goto y
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	hb = ha
	hc = base.B2i32(ha&2048 == 0)
	goto d1
d2:
	if hc != 0 {
		cx = aa
		goto d7
	}
	if hb&8223 == 8194 {
		goto ed
	}
	hd = aa
ee:
	cw = hd
	goto d3
ed:
	l6 = *(*int32)(unsafe.Add(a, uint32(aa+68)))
	hd = l6
	goto ee
d4:
	m.StepsLeft = b - 1
	Fn4097(m, cw)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		eV = cw
		eW = 0
		goto k
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	m.StepsLeft = b - 1
	Fn3395(m, cx)
	a = m.M
	b = m.StepsLeft
	hf = 1
	mb = m.G1
	if mb == hf {
		eV = cx
		eW = hf
		goto k
	}
	goto d9
ea:
	hg = 2
	m.StepsLeft = b - 1
	Fn3990(m, cy, hg)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		eV = cy
		eW = hg
		goto k
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	hi = c
	hj = 0
	goto aF
aH:
	cA = hk
	goto aI
aJ:
	m.StepsLeft = b - 1
	mu = Fn8663(m, x, y, cA, 0)
	a = m.M
	b = m.StepsLeft
	hl = 1
	mv = m.G1
	if mv == hl {
		g = c
		h = d
		i = y
		j = v
		k = cA
		l = x
		n = eX
		o = cz
		p = aE
		q = A
		r = w
		s = G
		t = B
		u = hl
		goto a
	}
	at = mu
	goto aK
aL:
	cB = cA
	goto aM
aN:
	if cB != 0 {
		ab = cB
		ac = at
		T = cz
		U = aE
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(at+8)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	bJ = base.B2i32(my&15 != 11)
	bK = hm
	goto aO
aP:
	hn = mz
	goto aQ
aR:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(f == 2) != 0 {
		goto ef
	}
	aF = at
eg:
	mD = m.G1
	if mD == 0 {
		goto eh
	}
	hq = bJ
	hr = bK
ei:
	hs = hq
	aG = aF
	ba = hr
	goto aS
ef:
	ho = 2
	m.StepsLeft = b - 1
	mB = Fn8710(m, ho, at, 0)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		g = c
		h = d
		i = y
		j = v
		k = bJ
		l = x
		n = at
		o = bK
		p = aE
		q = A
		r = w
		s = G
		t = B
		u = ho
		goto a
	}
	aF = mB
	goto eg
eh:
	mE = base.B2i32(aF == 0)
	if aF == 0 {
		ab = mE
		ac = aF
		T = bK
		U = aE
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	hp = base.B2i32(cC == 0)
	if cC == 0 {
		ab = hp
		ac = aF
		T = cC
		U = aE
		goto c
	}
	hq = hp
	hr = cC
	goto ei
aT:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	eY = aH&15 - 7
	switch eY {
	case 0:
		ab = aH
		ac = aG
		T = ba
		U = eY
		goto c
	default:
		cX = aH
		X = aG
		fl = ba
		ae = eY
		goto r
	case 4:
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	mG = base.B2i32(cD == 0)
	if cD == 0 {
		ab = aH
		ac = aG
		T = cD
		U = mG
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	eZ = base.B2i32(cE == 0)
	if cE == 0 {
		ab = aH
		ac = aG
		T = cE
		U = eZ
		goto c
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	hu = base.B2i32(ht&15 != 7)
	if ht&15 != 7 {
		cX = aH
		X = aG
		fl = hu
		ae = eZ
		goto r
	}
	hv = aH
	hw = hu
	hx = eZ
	goto aU
aV:
	if x == 0 {
		aC = c
		aZ = d
		aD = y
		a0 = v
		a1 = ab
		a2 = x
		a3 = ac
		a4 = T
		a5 = U
		a6 = A
		a7 = w
		a8 = G
		a9 = B
		goto b
	}
	if x&3 != 0 {
		aC = c
		aZ = d
		aD = y
		a0 = v
		a1 = ab
		a2 = x
		a3 = ac
		a4 = T
		a5 = U
		a6 = A
		a7 = w
		a8 = G
		a9 = B
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(x)))
	if mI&31 != 3 {
		aC = c
		aZ = d
		aD = y
		a0 = v
		a1 = ab
		a2 = x
		a3 = ac
		a4 = T
		a5 = U
		a6 = A
		a7 = w
		a8 = G
		a9 = B
		goto b
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[46]))
	bL = mJ
	cF = e + 72
	goto aW
aX:
	m.StepsLeft = b - 1
	mL = Fn8663(m, bL, y, cF, 0)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		g = c
		h = d
		i = y
		j = v
		k = bL
		l = x
		n = cF
		o = T
		p = U
		q = A
		r = w
		s = G
		t = B
		u = 3
		goto a
	}
	ad = mL
	goto aY
aZ:
	if ad == 0 {
		aC = c
		aZ = d
		aD = y
		a0 = v
		a1 = bL
		a2 = x
		a3 = ad
		a4 = T
		a5 = U
		a6 = A
		a7 = w
		a8 = G
		a9 = B
		goto b
	}
	cG = ad + 8
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e0 = base.B2i32(cH == 0)
	if cH == 0 {
		aC = c
		aZ = d
		aD = y
		a0 = v
		a1 = cH
		a2 = x
		a3 = ad
		a4 = cG
		a5 = e0
		a6 = A
		a7 = w
		a8 = G
		a9 = B
		goto b
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	hz = base.B2i32(hy&15 == 7)
	if hy&15 == 7 {
		aC = c
		aZ = d
		aD = y
		a0 = v
		a1 = hz
		a2 = x
		a3 = ad
		a4 = cG
		a5 = e0
		a6 = A
		a7 = w
		a8 = G
		a9 = B
		goto b
	}
	e1 = hz
	bb = cG
	cI = e0
	goto a0
a1:
	hA = 0
	mP = m.G1
	if mP == 2 {
		goto ej
	}
	e2 = y
	e3 = hA
ek:
	mW = m.G1
	if mW == 2 {
		goto el
	}
	e4 = hA
em:
	m3 = m.G1
	if m3 == 0 {
		goto en
	}
	bc = e2
eo:
	m5 = m.G1
	hC = 0
	if base.B2i32(m5 == hC)|base.B2i32(e4 == hC) != 0 {
		goto ep
	}
	e5 = e3
eq:
	m8 = m.G1
	if e5 != 0 {
		goto er
	}
	hD = 1
es:
	if hD != 0 {
		goto et
	}
	hG = bc
eu:
	nc = m.G1
	if nc == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nm = m.G1
	if nm == 1 {
		g = c
		h = d
		i = y
		j = v
		k = e1
		l = x
		n = ad
		o = bb
		p = cI
		q = A
		r = w
		s = G
		t = B
		u = 4
		goto a
	}
	cJ = hK
	goto a2
ej:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 8
	mT = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(hB)))
	mV = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	e2 = mU
	e3 = mV
	goto ek
A:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = hI
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = bc
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = hH
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 8
	hK = 0
	goto z
el:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	e4 = m2
	goto em
en:
	m.StepsLeft = b - 1
	m4 = Fn7924(m, e2)
	a = m.M
	b = m.StepsLeft
	bc = m4
	goto eo
ep:
	m.StepsLeft = b - 1
	m6 = Fn7666(m, bc)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		hH = e3
		hI = 0
		goto A
	}
	e5 = m6
	goto eq
er:
	hD = m8
	goto es
et:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(e4 == 1) != 0 {
		goto ew
	}
	hF = bc
ex:
	hG = hF
	goto eu
ew:
	m.StepsLeft = b - 1
	na = Fn7653(m, bc)
	a = m.M
	b = m.StepsLeft
	hE = 1
	nb = m.G1
	if nb == hE {
		hH = e5
		hI = hE
		goto A
	}
	hF = na
	goto ex
ev:
	hK = hG
	goto z
a3:
	cK = 0
	no = m.G1
	if no == 2 {
		goto ey
	}
	cM = c
	hL = cK
	hM = cK
	hN = cK
ez:
	nx = m.G1
	if nx == 2 {
		goto eA
	}
	e6 = cK
eB:
	nE = m.G1
	if nE == 0 {
		goto eC
	}
	cN = hL
	cO = hM
	e8 = hN
eD:
	nG = m.G1
	hO = 0
	if base.B2i32(nG == hO)|base.B2i32(e6 == hO) != 0 {
		goto eE
	}
	cP = cM
eF:
	nJ = m.G1
	nK = m.G1
	if nK != 0 {
		goto eG
	}
	hP = base.B2i32(cP == 2)
eH:
	if hP != 0 {
		goto eI
	}
	hQ = 1
eJ:
	if hQ != 0 {
		goto eK
	}
	hT = cN
eL:
	nO = m.G1
	if nO == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nY = m.G1
	if nY == 1 {
		g = c
		h = d
		i = y
		j = v
		k = cJ
		l = x
		n = ad
		o = bb
		p = cI
		q = A
		r = w
		s = G
		t = B
		u = 5
		goto a
	}
	cR = hW
	goto a4
ey:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 16
	ns = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = *(*int32)(unsafe.Add(a, uint32(cL)))
	nu = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	nw = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = nt
	hL = nw
	hM = nu
	hN = nv
	goto ez
C:
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = hV
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 4
	nU = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hU
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = cN
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 16
	hW = 0
	goto B
eA:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	e6 = nD
	goto eB
eC:
	nF = m.G0
	e7 = nF - 16
	m.G0 = e7
	cN = 2
	cO = e7 + 15
	e8 = e7
	goto eD
eE:
	m.StepsLeft = b - 1
	nH = Fn8424(m, cM, cO, 4638)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		hU = cM
		hV = 0
		goto C
	}
	cP = nH
	goto eF
eG:
	hP = cO
	goto eH
eI:
	hQ = nJ
	goto eJ
eK:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(e6 == 1) != 0 {
		goto eN
	}
	hS = cN
eO:
	hT = hS
	goto eL
eN:
	m.StepsLeft = b - 1
	nM = Fn7554(m, cP)
	a = m.M
	b = m.StepsLeft
	hR = 1
	nN = m.G1
	if nN == hR {
		hU = cP
		hV = hR
		goto C
	}
	hS = nM
	goto eO
eM:
	m.G0 = e8 + 16
	hW = hT
	goto B
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cJ
	cS = e + 48
	goto a6
a7:
	bM = 0
	n1 = m.G1
	if n1 == 2 {
		goto eP
	}
	bN = 16979529
	bd = cS
	hX = bM
	hY = bM
	e9 = bM
	fa = bM
	fb = 16947449
eQ:
	od = m.G1
	if od == 2 {
		goto eR
	}
	cT = bM
eS:
	ok = m.G1
	if ok == 0 {
		goto eT
	}
	fc = hX
	be = hY
eU:
	oo = m.G1
	if oo == 0 {
		goto eV
	}
	cU = fc
eW:
	oq = m.G1
	h0 = 0
	if base.B2i32(oq == h0)|base.B2i32(cT == h0) != 0 {
		goto eX
	}
	cV = cU
eY:
	ot = m.G1
	if ot == 0 {
		goto eZ
	}
	cW = e9
e0:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(cT == 1) != 0 {
		goto e1
	}
	fd = bd
e2:
	oy = m.G1
	if oy == 0 {
		goto e3
	}
	ff = bN
e4:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(cT == 2) != 0 {
		goto e5
	}
l:
	oC = m.G1
	if oC == 0 {
		goto e6
	}
D:
	oM = m.G1
	if oM == 1 {
		g = c
		h = d
		i = y
		j = v
		k = cS
		l = x
		n = ad
		o = bb
		p = cR
		q = A
		r = w
		s = G
		t = B
		u = 6
		goto a
	}
	goto a8
eP:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 28
	n5 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	n7 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	ob = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	oc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = oc
	bd = n8
	hX = n9
	hY = oa
	e9 = ob
	fa = n7
	fb = n6
	goto eQ
m:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = fk
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 4
	oI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fb
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = fi
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = fj
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 28
	goto D
eR:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 4
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	cT = oj
	goto eS
eT:
	ol = m.G0
	hZ = ol - 16
	m.G0 = hZ
	m.StepsLeft = b - 1
	om = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	fc = base.B2i32(on == 2)
	be = hZ
	goto eU
eV:
	if fc != 0 {
		goto l
	}
	op = *(*int32)(unsafe.Add(a, _consts[47]))
	if op&2 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	cU = be + 12
	goto eW
eX:
	m.StepsLeft = b - 1
	or = Fn8824(m, cU)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		fg = bN
		fh = bd
		fi = cU
		fj = e9
		fk = 0
		goto m
	}
	cV = or
	goto eY
eZ:
	ou = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cW = ou
	goto e0
e1:
	m.StepsLeft = b - 1
	ow = Fn3994(m, 0, cV, cW, bN, bd)
	a = m.M
	b = m.StepsLeft
	h1 = 1
	ox = m.G1
	if ox == h1 {
		fg = bN
		fh = bd
		fi = cV
		fj = cW
		fk = h1
		goto m
	}
	fd = ow
	goto e2
e3:
	fe = *(*int32)(unsafe.Add(a, _consts[48]))
	if fe&1 != 0 {
		goto e7
	}
	m.StepsLeft = b - 1
	oz = Fn7939(m, fe)
	a = m.M
	b = m.StepsLeft
	h2 = oz
e8:
	ff = h2
	goto e4
e7:
	h2 = fe<<8 | 14
	goto e8
e5:
	m.StepsLeft = b - 1
	Fn4003(m, fd, fb, fa, ff)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		fg = ff
		fh = fd
		fi = cV
		fj = cW
		fk = 2
		goto m
	}
	goto l
e6:
	m.G0 = be + 16
	goto D
a9:
	oO = *(*int32)(unsafe.Add(a, uint32(bb)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(oO))))
	h3 = oP
	goto ba
bb:
	h4 = cX & 15
	al = h4
	au = base.B2i32(h4 == 5)
	goto bc
bd:
	if au != 0 {
		o1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
		cZ = base.B2i32(o1&1 == 0)
		goto be
	}
	if al == 6 {
		goto e9
	}
	aK = X
	fm = G
fa:
	if fm == 0 {
		goto fb
	}
	bO = fm
fc:
	h6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if h6 != 0 {
		goto fd
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = h7
	oW = *(*int32)(unsafe.Add(a, uint32(h7+28)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW+12)))
	h8 = oX
fe:
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+312)))
	oY = base.B2i32(h9 == 2)
	if h9 == 2 {
		aQ = y
		ag = al
		aR = oY
		I = aK
		Y = au
		C = ae
		D = A
		E = w
		z = bO
		F = B
		goto d
	}
	cY = 1
	ia = *(*int32)(unsafe.Add(a, _consts[47]))
	oZ = base.B2i32(base.B2i32(int32(uint32(ia)>>(uint(cY)%32))&cY == 0) == 0)
	if base.B2i32(int32(uint32(ia)>>(uint(cY)%32))&cY == 0) == 0 {
		aQ = y
		ag = al
		aR = oZ
		I = aK
		Y = au
		C = ae
		D = A
		E = w
		z = bO
		F = B
		goto d
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+72))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if o0&1 != 0 {
		goto ff
	}
fg:
	O = y
	bk = al
	J = aK
	fx = au
	aL = ae
	ao = ic
	L = bO
	af = ib
	dp = c + 16
	goto t
e9:
	oS = *(*int32)(unsafe.Add(a, uint32(X)))
	h5 = 8
	oT = *(*int32)(unsafe.Add(a, uint32(X+h5)))
	oU = *(*int32)(unsafe.Add(a, uint32(oT+h5)))
	aK = oU
	fm = int32(uint32(oS)>>18) & 3
	goto fa
fb:
	oV = *(*int32)(unsafe.Add(a, uint32(aK)))
	bO = int32(uint32(oV)>>18) & 3
	goto fc
fd:
	h8 = h6
	goto fe
ff:
	id = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if id != 0 {
		bR = y
		ft = al
		fu = id
		bS = aK
		de = au
		bT = ae
		bU = ic
		bV = bO
		bW = ib
		goto bw
	}
	goto fg
bf:
	if cZ == 0 {
		goto fh
	}
	ie = cZ
	ig = au
fi:
	fs = ie
	da = al
	db = ig
	dc = ae
	dd = x + 16
	goto s
fj:
	fp = fo
	bf = fn
	goto bg
fh:
	fn = x + 96
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo != 0 {
		goto fj
	}
	ie = fo
	ig = fn
	goto fi
bh:
	fq = 0
	o4 = m.G1
	if o4 == 2 {
		goto fk
	}
	ii = fq
	ij = fq
fl:
	pb = m.G1
	if pb == 2 {
		goto fm
	}
	ik = fq
fn:
	pi = m.G1
	if pi == 0 {
		goto fo
	}
	c0 = ii
	c1 = ij
fp:
	pl = m.G1
	if pl == 0 {
		goto fq
	}
	c2 = c0
fr:
	pn = m.G1
	in = 0
	if base.B2i32(pn == in)|base.B2i32(ik == in) != 0 {
		goto fs
	}
	io = c2
ft:
	fr = io
E:
	pq = m.G1
	if pq == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pA = m.G1
	if pA == 1 {
		g = c
		h = d
		i = fp
		j = v
		k = al
		l = x
		n = X
		o = bf
		p = ae
		q = A
		r = w
		s = G
		t = B
		u = 7
		goto a
	}
	am = iq
	goto bi
fk:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 8
	o8 = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(ih)))
	pa = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ii = o9
	ij = pa
	goto fl
fv:
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = 0
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 4
	pw = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = c2
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = c1
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 8
	iq = 0
	goto F
fm:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 4
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	ik = ph
	goto fn
fo:
	pj = m.G0
	il = pj - 16
	m.G0 = il
	pk = *(*int32)(unsafe.Add(a, _consts[49]))
	c0 = pk
	c1 = il
	goto fp
fq:
	if c0 == 0 {
		goto fw
	}
	pm = *(*int32)(unsafe.Add(a, _consts[50]))
	if pm == 0 {
		fr = c0
		goto E
	}
	im = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = im
	c2 = im
	goto fr
fw:
	fr = 18707968
	goto E
fs:
	m.StepsLeft = b - 1
	po = Fn8859(m, c2)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		goto fv
	}
	io = po
	goto ft
fu:
	m.G0 = c1 + 16
	iq = fr
	goto F
bj:
	if am == 0 {
		goto G
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(am+72))))
	if pC != 0 {
		goto G
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if ir == 0 {
		fs = ir
		da = am
		db = bf
		dc = ae
		dd = x + 16
		goto s
	}
G:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	is = 0
	bg = is
	c3 = base.B2i32(pD&1 == is)
	goto bk
bl:
	if c3 != 0 {
		bh = bg
		c7 = am
		c8 = bf
		c9 = c3
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	pF = base.B2i32(c4 == 0)
	if c4 == 0 {
		bh = bg
		c7 = am
		c8 = c4
		c9 = pF
		goto f
	}
	pG = *(*int32)(unsafe.Add(a, uint32(am)))
	c5 = pG
	bP = c4
	bQ = e + 56
	goto bm
bn:
	m.StepsLeft = b - 1
	pI = Fn7458(m, bP, c5, bQ)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		g = c
		h = d
		i = bg
		j = v
		k = c5
		l = x
		n = X
		o = bP
		p = bQ
		q = A
		r = w
		s = G
		t = B
		u = 8
		goto a
	}
	c6 = pI
	goto bo
bp:
	it = base.B2i32(c6 == 0)
	if c6 == 0 {
		bh = bg
		c7 = it
		c8 = bP
		c9 = bQ
		goto f
	}
	pL = *(*int32)(unsafe.Add(a, uint32(e)+56))
	iu = pL
	iv = it
	goto bq
br:
	iw = bh
	goto bs
bt:
	ix = x
	goto bu
bv:
	pO = *(*int32)(unsafe.Add(a, uint32(X)))
	pP = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	pQ = *(*int32)(unsafe.Add(a, uint32(X+8)))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ+32)))
	y = pR
	hk = da
	x = pP
	eX = X
	cz = db
	aE = dc
	G = int32(uint32(pO)>>18) & 3
	goto aG
bx:
	fv = 0
	pT = m.G1
	if pT == 2 {
		goto fx
	}
	iz = fv
	iA = fv
fy:
	p0 = m.G1
	if p0 == 2 {
		goto fz
	}
	iB = fv
fA:
	p7 = m.G1
	if p7 == 0 {
		goto fB
	}
	df = iz
	dg = iA
fC:
	qa = m.G1
	if qa == 0 {
		goto fD
	}
	dh = df
fE:
	qc = m.G1
	iE = 0
	if base.B2i32(qc == iE)|base.B2i32(iB == iE) != 0 {
		goto fF
	}
	iF = dh
fG:
	fw = iF
H:
	qf = m.G1
	if qf == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qp = m.G1
	if qp == 1 {
		g = c
		h = d
		i = bR
		j = v
		k = ft
		l = fu
		n = bS
		o = de
		p = bT
		q = bU
		r = w
		s = bV
		t = bW
		u = 9
		goto a
	}
	an = iH
	goto by
fx:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 8
	pX = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = *(*int32)(unsafe.Add(a, uint32(iy)))
	pZ = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	iz = pY
	iA = pZ
	goto fy
fI:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = 0
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = dh
	*(*int32)(unsafe.Add(a, uint32(iG)+4)) = dg
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 8
	iH = 0
	goto I
fz:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	iB = p6
	goto fA
fB:
	p8 = m.G0
	iC = p8 - 16
	m.G0 = iC
	p9 = *(*int32)(unsafe.Add(a, _consts[49]))
	df = p9
	dg = iC
	goto fC
fD:
	if df == 0 {
		goto fJ
	}
	qb = *(*int32)(unsafe.Add(a, _consts[50]))
	if qb == 0 {
		fw = df
		goto H
	}
	iD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = iD
	dh = iD
	goto fE
fJ:
	fw = 18707968
	goto H
fF:
	m.StepsLeft = b - 1
	qd = Fn8859(m, dh)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		goto fI
	}
	iF = qd
	goto fG
fH:
	m.G0 = dg + 16
	iH = fw
	goto I
bz:
	if an == 0 {
		goto J
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(an+72))))
	if qr != 0 {
		goto J
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(an+73))))
	if qs == 0 {
		O = bR
		bk = an
		J = bS
		fx = de
		aL = bT
		ao = bU
		L = bV
		af = bW
		dp = c + 16
		goto t
	}
J:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	iI = 0
	bi = iI
	di = base.B2i32(qt&1 == iI)
	goto bA
bB:
	if di != 0 {
		dm = an
		bj = bi
		dn = di
		do = bT
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	qv = base.B2i32(dj == 0)
	if dj == 0 {
		dm = an
		bj = bi
		dn = dj
		do = qv
		goto g
	}
	qw = *(*int32)(unsafe.Add(a, uint32(an)))
	dk = qw
	bX = dj
	bY = e + 56
	goto bC
bD:
	m.StepsLeft = b - 1
	qy = Fn7458(m, bX, dk, bY)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		g = c
		h = d
		i = bR
		j = v
		k = dk
		l = bi
		n = bS
		o = bX
		p = bY
		q = bU
		r = w
		s = bV
		t = bW
		u = 10
		goto a
	}
	dl = qy
	goto bE
bF:
	iJ = base.B2i32(dl == 0)
	if dl == 0 {
		dm = iJ
		bj = bi
		dn = bX
		do = bY
		goto g
	}
	qB = *(*int32)(unsafe.Add(a, uint32(e)+56))
	iK = iJ
	iL = qB
	goto bG
bH:
	iO = dm
	iP = bj
	goto bK
bI:
	iN = bj
	goto bJ
bL:
	dq = *(*int32)(unsafe.Add(a, uint32(dp+44)))
	qE = base.B2i32(dq == c)
	if dq == c {
		aQ = O
		ag = bk
		aR = qE
		I = J
		Y = dq
		C = aL
		D = ao
		E = w
		z = L
		F = af
		goto d
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fy = base.B2i32(qF&1 == 0)
	H = dq
	goto bM
bN:
	if fy == 0 {
		goto fK
	}
fL:
	fC = bk
	b1 = aL
	b2 = w
	dB = c + 16
	goto u
fM:
	fz = iQ
	goto bO
fK:
	iQ = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if iQ != 0 {
		goto fM
	}
	goto fL
bP:
	fA = 0
	qI = m.G1
	if qI == 2 {
		goto fN
	}
	iS = fA
	iT = fA
fO:
	qP = m.G1
	if qP == 2 {
		goto fP
	}
	iU = fA
fQ:
	qW = m.G1
	if qW == 0 {
		goto fR
	}
	dr = iS
	ds = iT
fS:
	qZ = m.G1
	if qZ == 0 {
		goto fT
	}
	dt = dr
fU:
	q1 = m.G1
	iX = 0
	if base.B2i32(q1 == iX)|base.B2i32(iU == iX) != 0 {
		goto fV
	}
	iY = dt
fW:
	fB = iY
K:
	q4 = m.G1
	if q4 == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	re = m.G1
	if re == 1 {
		g = c
		h = d
		i = O
		j = v
		k = bk
		l = fz
		n = J
		o = H
		p = aL
		q = ao
		r = w
		s = L
		t = af
		u = 11
		goto a
	}
	ap = i0
	goto bQ
fN:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 8
	qM = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(iR)))
	qO = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	iS = qN
	iT = qO
	goto fO
fY:
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = 0
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 4
	ra = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dt
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = ds
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 8
	i0 = 0
	goto L
fP:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	iU = qV
	goto fQ
fR:
	qX = m.G0
	iV = qX - 16
	m.G0 = iV
	qY = *(*int32)(unsafe.Add(a, _consts[49]))
	dr = qY
	ds = iV
	goto fS
fT:
	if dr == 0 {
		goto fZ
	}
	q0 = *(*int32)(unsafe.Add(a, _consts[50]))
	if q0 == 0 {
		fB = dr
		goto K
	}
	iW = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = iW
	dt = iW
	goto fU
fZ:
	fB = 18707968
	goto K
fV:
	m.StepsLeft = b - 1
	q2 = Fn8859(m, dt)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		goto fY
	}
	iY = q2
	goto fW
fX:
	m.G0 = ds + 16
	i0 = fB
	goto L
bR:
	if ap == 0 {
		goto M
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(ap+72))))
	if rg != 0 {
		goto M
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(ap+73))))
	if rh == 0 {
		fC = ap
		b1 = aL
		b2 = w
		dB = c + 16
		goto u
	}
M:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i1 = 0
	bl = i1
	du = base.B2i32(ri&1 == i1)
	goto bS
bT:
	if du != 0 {
		dy = ap
		bm = bl
		dz = du
		dA = w
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+96)))
	rk = base.B2i32(dv == 0)
	if dv == 0 {
		dy = ap
		bm = bl
		dz = dv
		dA = rk
		goto h
	}
	rl = *(*int32)(unsafe.Add(a, uint32(ap)))
	dw = rl
	bZ = dv
	b0 = e + 56
	goto bU
bV:
	m.StepsLeft = b - 1
	rn = Fn7458(m, bZ, dw, b0)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		g = c
		h = d
		i = O
		j = v
		k = dw
		l = bl
		n = J
		o = H
		p = bZ
		q = ao
		r = b0
		s = L
		t = af
		u = 12
		goto a
	}
	dx = rn
	goto bW
bX:
	i2 = base.B2i32(dx == 0)
	if dx == 0 {
		dy = i2
		bm = bl
		dz = bZ
		dA = b0
		goto h
	}
	rq = *(*int32)(unsafe.Add(a, uint32(e)+56))
	i3 = i2
	i4 = rq
	goto bY
bZ:
	i7 = dy
	i8 = bm
	goto b2
b0:
	i6 = bm
	goto b1
b3:
	aM = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	rt = base.B2i32(aM == 0)
	if aM == 0 {
		aQ = O
		ag = aM
		aR = rt
		I = J
		Y = H
		C = b1
		D = ao
		E = b2
		z = L
		F = af
		goto d
	}
	i9 = base.B2i32(aM == H)
	if aM == H {
		aQ = O
		ag = aM
		aR = i9
		I = J
		Y = H
		C = b1
		D = ao
		E = b2
		z = L
		F = af
		goto d
	}
	if af != 0 {
		goto f0
	}
	ja = ao
f1:
	jb = aM
	jc = i9
	V = ja
	goto b4
f0:
	ja = af
	goto f1
b6:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+2)))
	fE = base.B2i32(rv&1 == 0)
	R = dC
	goto b7
b8:
	if fE == 0 {
		goto f2
	}
	jf = fD
f3:
	b6 = jf
	ar = dD
	as = b3
	b7 = R + 16
	goto v
f4:
	fG = je
	bn = fF
	goto b9
f2:
	fF = R + 96
	je = *(*int32)(unsafe.Add(a, uint32(fF)))
	if je != 0 {
		goto f4
	}
	jf = fF
	goto f3
ca:
	fH = 0
	ry = m.G1
	if ry == 2 {
		goto f5
	}
	jh = fH
	ji = fH
f6:
	rF = m.G1
	if rF == 2 {
		goto f7
	}
	jj = fH
f8:
	rM = m.G1
	if rM == 0 {
		goto f9
	}
	dE = jh
	dF = ji
ga:
	rP = m.G1
	if rP == 0 {
		goto gb
	}
	dG = dE
gc:
	rR = m.G1
	jm = 0
	if base.B2i32(rR == jm)|base.B2i32(jj == jm) != 0 {
		goto gd
	}
	jn = dG
ge:
	fI = jn
N:
	rU = m.G1
	if rU == 0 {
		goto gf
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	r4 = m.G1
	if r4 == 1 {
		g = c
		h = d
		i = O
		j = v
		k = fG
		l = R
		n = J
		o = H
		p = bn
		q = dD
		r = b3
		s = L
		t = V
		u = 13
		goto a
	}
	aq = jp
	goto cb
f5:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 8
	rC = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(rC)))
	rD = *(*int32)(unsafe.Add(a, uint32(jg)))
	rE = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	jh = rD
	ji = rE
	goto f6
gg:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = 0
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = dG
	*(*int32)(unsafe.Add(a, uint32(jo)+4)) = dF
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 8
	jp = 0
	goto O
f7:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	jj = rL
	goto f8
f9:
	rN = m.G0
	jk = rN - 16
	m.G0 = jk
	rO = *(*int32)(unsafe.Add(a, _consts[49]))
	dE = rO
	dF = jk
	goto ga
gb:
	if dE == 0 {
		goto gh
	}
	rQ = *(*int32)(unsafe.Add(a, _consts[50]))
	if rQ == 0 {
		fI = dE
		goto N
	}
	jl = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = jl
	dG = jl
	goto gc
gh:
	fI = 18707968
	goto N
gd:
	m.StepsLeft = b - 1
	rS = Fn8859(m, dG)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		goto gg
	}
	jn = rS
	goto ge
gf:
	m.G0 = dF + 16
	jp = fI
	goto O
cc:
	if aq == 0 {
		goto P
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+72))))
	if r6 != 0 {
		goto P
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+73))))
	if r7 == 0 {
		b6 = bn
		ar = aq
		as = b3
		b7 = R + 16
		goto v
	}
P:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	jq = 0
	bo = jq
	dH = base.B2i32(r8&1 == jq)
	goto cd
ce:
	if dH != 0 {
		bp = bo
		dL = bn
		dM = aq
		dN = dH
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bn)))
	sa = base.B2i32(dI == 0)
	if dI == 0 {
		bp = bo
		dL = dI
		dM = aq
		dN = sa
		goto i
	}
	sb = *(*int32)(unsafe.Add(a, uint32(aq)))
	dJ = dI
	b4 = sb
	b5 = e + 56
	goto cf
cg:
	m.StepsLeft = b - 1
	sd = Fn7458(m, dJ, b4, b5)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		g = c
		h = d
		i = O
		j = v
		k = bo
		l = R
		n = J
		o = H
		p = dJ
		q = b4
		r = b5
		s = L
		t = V
		u = 14
		goto a
	}
	dK = sd
	goto ch
ci:
	if dK == 0 {
		bp = bo
		dL = dK
		dM = b4
		dN = b5
		goto i
	}
	sg = *(*int32)(unsafe.Add(a, uint32(e)+56))
	jr = sg
	goto cj
ck:
	js = bp
	goto cl
cm:
	jt = bp
	goto cn
co:
	if R == V {
		fJ = b7
		fK = b6
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	if bq == 0 {
		fJ = bq
		fK = b6
		goto Q
	}
	ju = base.B2i32(bq != H)
	if bq != H {
		dC = bq
		jd = R
		fD = ju
		dD = ar
		b3 = as
		goto b5
	}
	fJ = bq
	fK = ju
Q:
	b8 = fJ
	aN = fK
	goto cp
cq:
	jv = base.B2i32(R != V)
	if R != V {
		aQ = O
		ag = b8
		aR = jv
		I = J
		Y = H
		C = aN
		D = ar
		E = as
		z = L
		F = V
		goto d
	}
	fL = jv
	goto cr
cs:
	dO = 0
	sl = m.G1
	if sl == 2 {
		goto gi
	}
	dQ = c
	jw = dO
	jx = dO
	jy = dO
gj:
	su = m.G1
	if su == 2 {
		goto gk
	}
	fM = dO
gl:
	sB = m.G1
	if sB == 0 {
		goto gm
	}
	dR = jw
	dS = jx
	fO = jy
gn:
	sD = m.G1
	jz = 0
	if base.B2i32(sD == jz)|base.B2i32(fM == jz) != 0 {
		goto gp
	}
	dT = dQ
gq:
	sG = m.G1
	sH = m.G1
	if sH != 0 {
		goto gr
	}
	jA = base.B2i32(dT == 2)
gs:
	if jA != 0 {
		goto gt
	}
	jB = 1
gu:
	if jB != 0 {
		goto gv
	}
	jE = dR
gw:
	sL = m.G1
	if sL == 0 {
		goto gx
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	sV = m.G1
	if sV == 1 {
		g = c
		h = d
		i = O
		j = v
		k = b8
		l = fL
		n = J
		o = H
		p = aN
		q = ar
		r = as
		s = L
		t = V
		u = 15
		goto a
	}
	br = jH
	goto ct
gi:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 16
	sp = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(sp)))
	sq = *(*int32)(unsafe.Add(a, uint32(dP)))
	sr = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	st = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = sq
	jw = st
	jx = sr
	jy = ss
	goto gj
S:
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = jG
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ + 4
	sR = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = jF
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = dR
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU + 16
	jH = 0
	goto R
gk:
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx - 4
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	fM = sA
	goto gl
gm:
	sC = m.G0
	fN = sC - 16
	m.G0 = fN
	dR = 2
	dS = fN + 15
	fO = fN
	goto gn
gp:
	m.StepsLeft = b - 1
	sE = Fn8424(m, dQ, dS, 4638)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == 1 {
		jF = dQ
		jG = 0
		goto S
	}
	dT = sE
	goto gq
gr:
	jA = dS
	goto gs
gt:
	jB = sG
	goto gu
gv:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(fM == 1) != 0 {
		goto gy
	}
	jD = dR
gz:
	jE = jD
	goto gw
gy:
	m.StepsLeft = b - 1
	sJ = Fn7554(m, dT)
	a = m.M
	b = m.StepsLeft
	jC = 1
	sK = m.G1
	if sK == jC {
		jF = dT
		jG = jC
		goto S
	}
	jD = sJ
	goto gz
gx:
	m.G0 = fO + 16
	jH = jE
	goto R
cu:
	jI = 0
	sX = m.G1
	if sX == 2 {
		goto gA
	}
	fP = O
	fQ = jI
gB:
	s4 = m.G1
	if s4 == 2 {
		goto gC
	}
	fR = jI
gD:
	tb = m.G1
	if tb == 0 {
		goto gE
	}
	bs = fP
gF:
	td = m.G1
	jK = 0
	if base.B2i32(td == jK)|base.B2i32(fR == jK) != 0 {
		goto gG
	}
	fS = fQ
gH:
	tg = m.G1
	if fS != 0 {
		goto gI
	}
	jL = 1
gJ:
	if jL != 0 {
		goto gK
	}
	jO = bs
gL:
	tk = m.G1
	if tk == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	tu = m.G1
	if tu == 1 {
		g = c
		h = d
		i = O
		j = v
		k = b8
		l = br
		n = J
		o = H
		p = aN
		q = ar
		r = as
		s = L
		t = V
		u = 16
		goto a
	}
	dV = jS
	goto cv
gA:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 8
	s1 = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(s1)))
	s2 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	s3 = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	fP = s2
	fQ = s3
	goto gB
U:
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = jQ
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 4
	tq = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = bs
	*(*int32)(unsafe.Add(a, uint32(jR)+4)) = jP
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 8
	jS = 0
	goto T
gC:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 4
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	fR = ta
	goto gD
gE:
	m.StepsLeft = b - 1
	tc = Fn7924(m, fP)
	a = m.M
	b = m.StepsLeft
	bs = tc
	goto gF
gG:
	m.StepsLeft = b - 1
	te = Fn7666(m, bs)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		jP = fQ
		jQ = 0
		goto U
	}
	fS = te
	goto gH
gI:
	jL = tg
	goto gJ
gK:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(fR == 1) != 0 {
		goto gN
	}
	jN = bs
gO:
	jO = jN
	goto gL
gN:
	m.StepsLeft = b - 1
	ti = Fn7653(m, bs)
	a = m.M
	b = m.StepsLeft
	jM = 1
	tj = m.G1
	if tj == jM {
		jP = fS
		jQ = jM
		goto U
	}
	jN = ti
	goto gO
gM:
	jS = jO
	goto T
cw:
	tw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	dW = tw
	goto cx
cy:
	dX = 0
	ty = m.G1
	if ty == 2 {
		goto gP
	}
	dZ = dW
	jT = dX
	jU = dX
	jV = dX
gQ:
	tH = m.G1
	if tH == 2 {
		goto gR
	}
	fT = dX
gS:
	tO = m.G1
	if tO == 0 {
		goto gT
	}
	d0 = jT
	d1 = jU
	fV = jV
gU:
	tQ = m.G1
	jW = 0
	if base.B2i32(tQ == jW)|base.B2i32(fT == jW) != 0 {
		goto gV
	}
	d2 = dZ
gW:
	tT = m.G1
	tU = m.G1
	if tU != 0 {
		goto gX
	}
	jX = base.B2i32(d2 == 2)
gY:
	if jX != 0 {
		goto gZ
	}
	jY = 1
g0:
	if jY != 0 {
		goto g1
	}
	j1 = d0
g2:
	tY = m.G1
	if tY == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	t8 = m.G1
	if t8 == 1 {
		g = c
		h = d
		i = dV
		j = v
		k = dW
		l = br
		n = J
		o = H
		p = aN
		q = ar
		r = as
		s = L
		t = V
		u = 17
		goto a
	}
	d4 = j4
	goto cz
gP:
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB - 16
	tC = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(tC)))
	tD = *(*int32)(unsafe.Add(a, uint32(dY)))
	tE = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	tG = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	dZ = tD
	jT = tG
	jU = tE
	jV = tF
	goto gQ
W:
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = j3
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 4
	t4 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = j2
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = d0
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 16
	j4 = 0
	goto V
gR:
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK - 4
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	fT = tN
	goto gS
gT:
	tP = m.G0
	fU = tP - 16
	m.G0 = fU
	d0 = 2
	d1 = fU + 15
	fV = fU
	goto gU
gV:
	m.StepsLeft = b - 1
	tR = Fn8424(m, dZ, d1, 4638)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		j2 = dZ
		j3 = 0
		goto W
	}
	d2 = tR
	goto gW
gX:
	jX = d1
	goto gY
gZ:
	jY = tT
	goto g0
g1:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(fT == 1) != 0 {
		goto g4
	}
	j0 = d0
g5:
	j1 = j0
	goto g2
g4:
	m.StepsLeft = b - 1
	tW = Fn7554(m, d2)
	a = m.M
	b = m.StepsLeft
	jZ = 1
	tX = m.G1
	if tX == jZ {
		j2 = d2
		j3 = jZ
		goto W
	}
	j0 = tW
	goto g5
g3:
	m.G0 = fV + 16
	j4 = j1
	goto V
cA:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d4
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dV
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = br
	d5 = e + 32
	goto cB
cC:
	b9 = 0
	ub = m.G1
	if ub == 2 {
		goto g6
	}
	ca = 16994858
	bt = d5
	j5 = b9
	j6 = b9
	fW = b9
	fX = b9
	fY = 16947449
g7:
	un = m.G1
	if un == 2 {
		goto g8
	}
	d6 = b9
g9:
	uu = m.G1
	if uu == 0 {
		goto ha
	}
	fZ = j5
	bu = j6
hb:
	uy = m.G1
	if uy == 0 {
		goto hc
	}
	d7 = fZ
hd:
	uA = m.G1
	j8 = 0
	if base.B2i32(uA == j8)|base.B2i32(d6 == j8) != 0 {
		goto he
	}
	d8 = d7
hf:
	uD = m.G1
	if uD == 0 {
		goto hg
	}
	d9 = fW
hh:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(d6 == 1) != 0 {
		goto hi
	}
	f0 = bt
hj:
	uI = m.G1
	if uI == 0 {
		goto hk
	}
	f2 = ca
hl:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(d6 == 2) != 0 {
		goto hm
	}
n:
	uM = m.G1
	if uM == 0 {
		goto hn
	}
X:
	uW = m.G1
	if uW == 1 {
		g = c
		h = d
		i = d5
		j = v
		k = d4
		l = br
		n = J
		o = H
		p = aN
		q = ar
		r = as
		s = L
		t = V
		u = 18
		goto a
	}
	goto cD
g6:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 28
	uf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = *(*int32)(unsafe.Add(a, uint32(aO)))
	uh = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	uj = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	uk = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	ul = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	um = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ca = um
	bt = ui
	j5 = uj
	j6 = uk
	fW = ul
	fX = uh
	fY = ug
	goto g7
o:
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = f7
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR + 4
	uS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = fY
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = f6
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + 28
	goto X
g8:
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq - 4
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	d6 = ut
	goto g9
ha:
	uv = m.G0
	j7 = uv - 16
	m.G0 = j7
	m.StepsLeft = b - 1
	uw = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	fZ = base.B2i32(ux == 2)
	bu = j7
	goto hb
hc:
	if fZ != 0 {
		goto n
	}
	uz = *(*int32)(unsafe.Add(a, _consts[47]))
	if uz&2 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bt
	d7 = bu + 12
	goto hd
he:
	m.StepsLeft = b - 1
	uB = Fn8824(m, d7)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		f3 = ca
		f4 = bt
		f5 = d7
		f6 = fW
		f7 = 0
		goto o
	}
	d8 = uB
	goto hf
hg:
	uE = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	d9 = uE
	goto hh
hi:
	m.StepsLeft = b - 1
	uG = Fn3994(m, 0, d8, d9, ca, bt)
	a = m.M
	b = m.StepsLeft
	j9 = 1
	uH = m.G1
	if uH == j9 {
		f3 = ca
		f4 = bt
		f5 = d8
		f6 = d9
		f7 = j9
		goto o
	}
	f0 = uG
	goto hj
hk:
	f1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if f1&1 != 0 {
		goto ho
	}
	m.StepsLeft = b - 1
	uJ = Fn7939(m, f1)
	a = m.M
	b = m.StepsLeft
	ka = uJ
hp:
	f2 = ka
	goto hl
ho:
	ka = f1<<8 | 14
	goto hp
hm:
	m.StepsLeft = b - 1
	Fn4003(m, f0, fY, fX, f2)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		f3 = f2
		f4 = f0
		f5 = d8
		f6 = d9
		f7 = 2
		goto o
	}
	goto n
hn:
	m.G0 = bu + 16
	goto X
cE:
	if v != 0 {
		goto hq
	}
	kb = z
hr:
	uY = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ea = uY
	aS = kb
	goto cF
hq:
	kb = v
	goto hr
cG:
	if ea != 0 {
		P = c
		S = d
		k3 = ea
		ah = v
		ai = ag
		aj = aS
		K = I
		ak = Y
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	u0 = *(*int32)(unsafe.Add(a, _consts[18]))
	eb = u0
	goto cH
cI:
	if eb != 0 {
		ku = eb
		goto cM
	}
	ec = e + 76
	goto cJ
cK:
	cb = 0
	u3 = m.G1
	if u3 == 2 {
		goto hs
	}
	ee = ec
	kc = cb
	kd = cb
	ke = cb
ht:
	vc = m.G1
	if vc == 2 {
		goto hu
	}
	kf = cb
hv:
	vj = m.G1
	if vj == 0 {
		goto hw
	}
	kl = cb
	eg = kc
	km = kd
	eh = ke
hx:
	vn = m.G1
	if vn == 0 {
		goto hy
	}
	ga = km
hz:
	vq = m.G1
	kt = 0
	if base.B2i32(vq == kt)|base.B2i32(kf == kt) != 0 {
		goto hA
	}
Y:
	vs = m.G1
	if vs == 0 {
		goto hB
	}
Z:
	vC = m.G1
	if vC == 1 {
		g = c
		h = d
		i = ec
		j = v
		k = ag
		l = aS
		n = I
		o = Y
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 19
		goto a
	}
	goto cL
hs:
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 - 16
	u7 = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(u7)))
	u8 = *(*int32)(unsafe.Add(a, uint32(ed)))
	u9 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	va = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	vb = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ee = u8
	kc = vb
	kd = u9
	ke = va
	goto ht
hC:
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = 0
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 4
	vy = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ee
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = eg
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 16
	goto Z
hu:
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf - 4
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	kf = vi
	goto hv
hw:
	vk = m.G0
	f8 = vk - 16
	m.G0 = f8
	kg = *(*int32)(unsafe.Add(a, _consts[21]))
	kh = *(*int32)(unsafe.Add(a, _consts[18]))
	if kh != 0 {
		ef = kh
		goto aa
	}
	ki = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(f8)+8)) = ki
	kj = 0
	kk = *(*int32)(unsafe.Add(a, uint32(ki+28)))
	if kk == kj {
		ef = kj
		goto aa
	}
	vl = *(*int32)(unsafe.Add(a, uint32(kk+12)))
	ef = vl
aa:
	vm = *(*int32)(unsafe.Add(a, uint32(kg+44)))
	kl = base.B2i32(ef != vm)
	eg = f8
	km = ef
	eh = kg
	goto hx
hy:
	if kl == 0 {
		goto hD
	}
	kp = *(*int32)(unsafe.Add(a, _consts[18]))
	if kp != 0 {
		f9 = kp
		goto ab
	}
	kq = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = kq
	kr = 0
	ks = *(*int32)(unsafe.Add(a, uint32(kq+28)))
	if ks == kr {
		f9 = kr
		goto ab
	}
	vp = *(*int32)(unsafe.Add(a, uint32(ks+12)))
	f9 = vp
ab:
	ga = f9
	goto hz
hD:
	kn = eh + 48
	vo = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = vo + 1
	*(*int32)(unsafe.Add(a, uint32(kn))) = ko
	*(*int32)(unsafe.Add(a, uint32(ee))) = ko
	goto Y
hA:
	m.StepsLeft = b - 1
	Fn9080(m, ga, eh, ee)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == 1 {
		goto hC
	}
	goto Y
hB:
	m.G0 = eg + 16
	goto Z
cN:
	vE = *(*int32)(unsafe.Add(a, uint32(I+12)))
	cc = vE
	goto cO
cP:
	m.StepsLeft = b - 1
	vG = Fn8664(m, I, 0)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		g = c
		h = d
		i = cc
		j = v
		k = ag
		l = aS
		n = I
		o = Y
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 20
		goto a
	}
	aT = vG
	goto cQ
cR:
	aU = ag
	goto cS
cT:
	m.StepsLeft = b - 1
	vK = Fn8678(m, c, d, c, aS, 6, 0, cc, aT, aU)
	a = m.M
	b = m.StepsLeft
	vL = m.G1
	if vL == 1 {
		g = c
		h = d
		i = cc
		j = aT
		k = aU
		l = aS
		n = I
		o = Y
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 21
		goto a
	}
	Z = vK
	goto cU
cV:
	vN = *(*int32)(unsafe.Add(a, _consts[18]))
	if vN == 0 {
		goto hE
	}
hF:
	kw = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ek = base.B2i32(kw == 0)
	el = kw
	goto cW
hE:
	ej = *(*int32)(unsafe.Add(a, _consts[21]))
	vO = *(*int32)(unsafe.Add(a, uint32(ej+184)))
	vP = *(*int32)(unsafe.Add(a, uint32(ej+44)))
	if vO == vP {
	}
	gb = ej + 48
	vQ = *(*int32)(unsafe.Add(a, uint32(gb)))
	kv = vQ - 1
	*(*int32)(unsafe.Add(a, uint32(gb))) = kv
	*(*int32)(unsafe.Add(a, uint32(e+76))) = kv
	vR = *(*int32)(unsafe.Add(a, uint32(gb)))
	if vR == 0 {
		goto hG
	}
hH:
	goto hF
hG:
	*(*int32)(unsafe.Add(a, uint32(ej+44))) = 0
	goto hH
cX:
	if ek != 0 {
		kD = ek
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = el
	em = e + 16
	goto cY
cZ:
	en = 0
	vU = m.G1
	if vU == 2 {
		goto hI
	}
	ce = 16996600
	bv = em
	kx = en
	ky = en
	gc = en
hJ:
	v4 = m.G1
	if v4 == 2 {
		goto hK
	}
	eo = en
hL:
	wb = m.G1
	if wb == 0 {
		goto hM
	}
	gd = kx
	av = ky
hN:
	wf = m.G1
	if wf == 0 {
		goto hO
	}
	ep = gd
hP:
	wg = m.G1
	kA = 0
	if base.B2i32(wg == kA)|base.B2i32(eo == kA) != 0 {
		goto hQ
	}
	eq = ep
hR:
	wj = m.G1
	if wj == 0 {
		goto hS
	}
	er = gc
hT:
	wl = m.G1
	if base.B2i32(wl == 0)|base.B2i32(eo == 1) != 0 {
		goto hU
	}
	ge = bv
hV:
	wo = m.G1
	if wo == 0 {
		goto hW
	}
	gf = ce
	gg = ge
	gh = eq
hX:
	wr = m.G1
	if base.B2i32(wr == 0)|base.B2i32(eo == 2) != 0 {
		goto hY
	}
ac:
	wu = m.G1
	if wu == 0 {
		goto hZ
	}
ad:
	wE = m.G1
	if wE == 1 {
		g = c
		h = d
		i = em
		j = aT
		k = aU
		l = el
		n = I
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 22
		goto a
	}
	goto c0
hI:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 20
	vY = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(vY)))
	vZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	v0 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	v2 = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	v3 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = vZ
	bv = v3
	kx = v0
	ky = v1
	gc = v2
	goto hJ
p:
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = gm
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz + 4
	wA = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = gi
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = gj
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = gl
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 20
	goto ad
hK:
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 - 4
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	eo = wa
	goto hL
hM:
	wc = m.G0
	kz = wc - 16
	m.G0 = kz
	m.StepsLeft = b - 1
	wd = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	gd = base.B2i32(we&-3 == 0)
	av = kz
	goto hN
hO:
	if gd != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bv
	ep = av + 8
	goto hP
hQ:
	m.StepsLeft = b - 1
	wh = Fn8824(m, ep)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		gi = ce
		gj = bv
		gk = ep
		gl = gc
		gm = 0
		goto p
	}
	eq = wh
	goto hR
hS:
	wk = *(*int32)(unsafe.Add(a, uint32(av)+8))
	er = wk
	goto hT
hU:
	m.StepsLeft = b - 1
	wm = Fn3994(m, 0, eq, er, ce, bv)
	a = m.M
	b = m.StepsLeft
	kB = 1
	wn = m.G1
	if wn == kB {
		gi = ce
		gj = bv
		gk = eq
		gl = er
		gm = kB
		goto p
	}
	ge = wm
	goto hV
hW:
	wp = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ge
	wq = *(*int32)(unsafe.Add(a, _consts[33]))
	gf = wp
	gg = wq
	gh = av + 12
	goto hX
hY:
	kC = 1
	m.StepsLeft = b - 1
	ws = Fn8706(m, gf, gg, kC, gh)
	a = m.M
	b = m.StepsLeft
	wt = m.G1
	if wt == kC {
		gi = gf
		gj = gg
		gk = gh
		gl = er
		gm = 2
		goto p
	}
	goto ac
hZ:
	m.G0 = av + 16
	goto ad
c2:
	kE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	es = base.B2i32(kE == 0)
	et = kE
	goto c3
c4:
	if es != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	goto c5
c6:
	eu = 0
	wI = m.G1
	if wI == 2 {
		goto h0
	}
	ch = 16996600
	bw = e
	kF = eu
	kG = eu
	gn = eu
h1:
	wS = m.G1
	if wS == 2 {
		goto h2
	}
	ev = eu
h3:
	wZ = m.G1
	if wZ == 0 {
		goto h4
	}
	gp = kF
	aw = kG
h5:
	w3 = m.G1
	if w3 == 0 {
		goto h6
	}
	ew = gp
h7:
	w4 = m.G1
	kI = 0
	if base.B2i32(w4 == kI)|base.B2i32(ev == kI) != 0 {
		goto h8
	}
	ex = ew
h9:
	w7 = m.G1
	if w7 == 0 {
		goto ia
	}
	ey = gn
ib:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(ev == 1) != 0 {
		goto ic
	}
	gq = bw
id:
	xc = m.G1
	if xc == 0 {
		goto ie
	}
	gr = ch
	gs = gq
	gt = ex
ig:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(ev == 2) != 0 {
		goto ih
	}
ae:
	xi = m.G1
	if xi == 0 {
		goto ii
	}
af:
	xs = m.G1
	if xs == 1 {
		g = c
		h = d
		i = es
		j = aT
		k = aU
		l = et
		n = I
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 23
		goto a
	}
	goto w
h0:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 20
	wM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(wM)))
	wN = *(*int32)(unsafe.Add(a, uint32(cg)))
	wO = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	wP = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	wQ = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	wR = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ch = wN
	bw = wR
	kF = wO
	kG = wP
	gn = wQ
	goto h1
q:
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = gy
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 4
	xo = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = gu
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = gx
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr + 20
	goto af
h2:
	wT = m.G2
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wV - 4
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	ev = wY
	goto h3
h4:
	w0 = m.G0
	kH = w0 - 16
	m.G0 = kH
	m.StepsLeft = b - 1
	w1 = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	gp = base.B2i32(w2 == 2)
	aw = kH
	goto h5
h6:
	if gp != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bw
	ew = aw + 8
	goto h7
h8:
	m.StepsLeft = b - 1
	w5 = Fn8824(m, ew)
	a = m.M
	b = m.StepsLeft
	w6 = m.G1
	if w6 == 1 {
		gu = ch
		gv = bw
		gw = ew
		gx = gn
		gy = 0
		goto q
	}
	ex = w5
	goto h9
ia:
	w8 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ey = w8
	goto ib
ic:
	m.StepsLeft = b - 1
	xa = Fn3994(m, 0, ex, ey, ch, bw)
	a = m.M
	b = m.StepsLeft
	kJ = 1
	xb = m.G1
	if xb == kJ {
		gu = ch
		gv = bw
		gw = ex
		gx = ey
		gy = kJ
		goto q
	}
	gq = xa
	goto id
ie:
	xd = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = gq
	xe = *(*int32)(unsafe.Add(a, _consts[33]))
	gr = xd
	gs = xe
	gt = aw + 12
	goto ig
ih:
	kK = 1
	m.StepsLeft = b - 1
	xg = Fn8706(m, gr, gs, kK, gt)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == kK {
		gu = gr
		gv = gs
		gw = gt
		gx = ey
		gy = 2
		goto q
	}
	goto ae
ii:
	m.G0 = aw + 16
	goto af
c7:
	kL = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ez = base.B2i32(kL == 0)
	gz = kL
	goto c8
c9:
	if ez != 0 {
		eE = ez
		az = aT
		aA = aU
		by = gz
		aB = I
		goto j
	}
	kM = 0
	kN = kM
	kO = kM
	goto da
dc:
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cj&8192 == 0 {
		goto ij
	}
	if uint32(int32(uint32(cj)>>15)&127) <= uint32(ay) {
		eE = aV
		az = eA
		aA = cj
		by = ax
		aB = ay
		goto j
	}
	gA = ax + 12
ik:
	xy = *(*int32)(unsafe.Add(a, uint32(gA+aV)))
	ck = xy
	eB = cj
	gB = gA
	goto dd
ij:
	xw = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if xw <= ay {
		eE = aV
		az = eA
		aA = cj
		by = ax
		aB = ay
		goto j
	}
	xx = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	gA = xx
	goto ik
de:
	gC = 0
	xA = m.G1
	if xA == 2 {
		goto il
	}
	eC = ck
	kQ = gC
	kR = gC
im:
	xI = m.G1
	if xI == 2 {
		goto in
	}
	gE = gC
io:
	xP = m.G1
	if xP == 0 {
		goto ip
	}
	eD = kQ
	bx = kR
iq:
	xS = m.G1
	kU = 0
	if base.B2i32(xS == kU)|base.B2i32(gE == kU) != 0 {
		goto ir
	}
	gF = eD
is:
	xV = m.G1
	if xV == 0 {
		goto it
	}
iu:
	xY = m.G1
	if base.B2i32(xY == 0)|base.B2i32(gE == 1) != 0 {
		goto iv
	}
iw:
	x0 = m.G1
	if x0 == 0 {
		goto ix
	}
ag:
	ya = m.G1
	if ya == 1 {
		g = c
		h = d
		i = aV
		j = ck
		k = eB
		l = gB
		n = ay
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 24
		goto a
	}
	goto df
il:
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD - 12
	xE = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(xE)))
	xF = *(*int32)(unsafe.Add(a, uint32(gD)))
	xG = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	eC = xF
	kQ = xH
	kR = xG
	goto im
ah:
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = kX
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 + 4
	x6 = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = eC
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(gG)+8)) = kW
	x7 = m.G2
	x8 = m.G2
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(x7))) = x9 + 12
	goto ag
in:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 4
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	gE = xO
	goto io
ip:
	xQ = m.G0
	kS = 16
	kT = xQ - kS
	m.G0 = kT
	xR = *(*int32)(unsafe.Add(a, uint32(eC+kS)))
	eD = xR
	bx = kT
	goto iq
ir:
	m.StepsLeft = b - 1
	xT = Fn8433(m, eD)
	a = m.M
	b = m.StepsLeft
	xU = m.G1
	if xU == 1 {
		kW = eD
		kX = 0
		goto ah
	}
	gF = xT
	goto is
it:
	xW = *(*int32)(unsafe.Add(a, uint32(eC+12)))
	m.StepsLeft = b - 1
	xX = Fn7941(m, xW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = xX
	*(*int32)(unsafe.Add(a, uint32(bx))) = gF
	goto iu
iv:
	m.StepsLeft = b - 1
	Fn3998(m, 3, 16805875, bx)
	a = m.M
	b = m.StepsLeft
	kV = 1
	xZ = m.G1
	if xZ == kV {
		kW = gF
		kX = kV
		goto ah
	}
	goto iw
ix:
	m.G0 = bx + 16
	goto ag
dg:
	yc = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aV = aV + 4
	eA = ck
	kP = eB
	ax = yc
	ay = ay + 1
	goto db
dh:
	ye = *(*int32)(unsafe.Add(a, _consts[21]))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(ye+200))))
	yf = base.B2i32(kY&1 == 0)
	if kY&1 == 0 {
		bz = c
		bA = d
		bB = yf
		bC = az
		bD = aA
		bE = by
		bF = aB
		bG = Z
		goto e
	}
	eF = base.B2i32(Z == 0)
	goto di
dj:
	kZ = yg
	goto dk
dl:
	yh = m.G1
	if base.B2i32(yh == 0)|base.B2i32(f == 25) != 0 {
		goto iy
	}
iz:
	goto dm
iy:
	m.StepsLeft = b - 1
	Fn8185(m, Z)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		g = c
		h = d
		i = eF
		j = az
		k = aA
		l = by
		n = aB
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 25
		goto a
	}
	goto iz
dn:
	yk = base.B2i32(d&1 == 0)
	if d&1 == 0 {
		goto iA
	}
	k0 = d<<8 | 14
iB:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = k0
	ym = *(*int32)(unsafe.Add(a, uint32(c)))
	if ym&8223 == 8194 {
		goto iC
	}
	k1 = 2977
	k2 = c
iD:
	eG = k2
	cl = e + 76
	eH = yk
	cm = k1
	goto do
iA:
	m.StepsLeft = b - 1
	yl = Fn7939(m, d)
	a = m.M
	b = m.StepsLeft
	k0 = yl
	goto iB
iC:
	yn = *(*int32)(unsafe.Add(a, uint32(c+68)))
	k1 = 2993
	k2 = yn
	goto iD
dp:
	m.StepsLeft = b - 1
	yp = Fn8680(m, eG, cm, cl)
	a = m.M
	b = m.StepsLeft
	yq = m.G1
	if yq == 1 {
		g = eG
		h = cl
		i = eH
		j = az
		k = aA
		l = cm
		n = aB
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 26
		goto a
	}
	gH = yp
	goto dq
ds:
	gI = k3
	goto dt
du:
	if gI == 0 {
		goto iE
	}
iF:
	yv = *(*int32)(unsafe.Add(a, uint32(K+16)))
	eI = yv
	goto dv
iE:
	yu = base.B2i32(P&3 == 0)
	if P&3 == 0 {
		k4 = yu
		goto dz
	}
	goto iF
dw:
	m.StepsLeft = b - 1
	yx = Fn8700(m, P, S, K, aj, eI)
	a = m.M
	b = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		g = P
		h = S
		i = eI
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 27
		goto a
	}
	eJ = yx
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(eJ+16))) = P
	k6 = P
	aX = eJ
	goto dO
dA:
	yB = *(*int32)(unsafe.Add(a, uint32(P)))
	cn = base.B2i32(yB&31 != 3)
	goto dB
dC:
	k5 = yC
	goto dD
dE:
	yD = m.G1
	if base.B2i32(yD == 0)|base.B2i32(f == 28) != 0 {
		goto iG
	}
	gJ = P
iH:
	yG = m.G1
	if yG == 0 {
		bz = gJ
		bA = S
		bB = cn
		bC = ah
		bD = ai
		bE = aj
		bF = K
		bG = ak
		goto e
	}
	aW = gJ
	goto dF
iG:
	m.StepsLeft = b - 1
	yE = Fn8700(m, P, S, K, aj, P)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		g = P
		h = S
		i = cn
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 28
		goto a
	}
	gJ = yE
	goto iH
dG:
	yI = *(*int32)(unsafe.Add(a, uint32(K+16)))
	eK = yI
	goto dH
dI:
	m.StepsLeft = b - 1
	yK = Fn8700(m, aW, S, K, aj, eK)
	a = m.M
	b = m.StepsLeft
	yL = m.G1
	if yL == 1 {
		g = aW
		h = S
		i = eK
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 29
		goto a
	}
	co = yK
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(co+16))) = aW
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn4461(m, co, aW)
	a = m.M
	b = m.StepsLeft
	yO = m.G1
	if yO == 1 {
		g = aW
		h = S
		i = co
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 30
		goto a
	}
	goto dN
dP:
	k7 = 4
	aY = *(*int32)(unsafe.Add(a, uint32(K+k7)))
	*(*int32)(unsafe.Add(a, uint32(aX+k7))) = aY
	yQ = base.B2i32(aY == 0)
	if aY == 0 {
		bz = yQ
		bA = S
		bB = aX
		bC = ah
		bD = ai
		bE = aY
		bF = K
		bG = ak
		goto e
	}
	gK = aY & 3
	if gK != 0 {
		bz = gK
		bA = S
		bB = aX
		bC = ah
		bD = ai
		bE = aY
		bF = K
		bG = ak
		goto e
	}
	gL = gK
	eL = aY
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn4461(m, aX, eL)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		g = gL
		h = S
		i = aX
		j = ah
		k = ai
		l = eL
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 31
		goto a
	}
	goto dS
dT:
	m.G0 = e + 80
	m.StepsLeft = b
	return
au:
	yV = *(*int32)(unsafe.Add(a, _consts[45]))
	eM = yV
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3987(m, eM, 16810997, 0)
	a = m.M
	b = m.StepsLeft
	yX = m.G1
	if yX == 1 {
		g = eM
		h = gM
		i = gN
		j = gO
		k = gP
		l = gQ
		n = gR
		o = gS
		p = gT
		q = gU
		r = gV
		s = gW
		t = gX
		u = 32
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	gY = 0
	y0 = m.G1
	if y0 == 2 {
		goto iI
	}
	bH = aC
	eO = aD
	gZ = gY
	k9 = gY
iJ:
	y9 = m.G1
	if y9 == 2 {
		goto iK
	}
	g0 = gY
iL:
	zg = m.G1
	if zg == 0 {
		goto iM
	}
	eR = gZ
	g2 = k9
iN:
	zk = m.G1
	lc = 0
	if base.B2i32(zk == lc)|base.B2i32(g0 == lc) != 0 {
		goto iO
	}
	g3 = eR
iP:
	zn = m.G1
	if zn == 0 {
		goto iQ
	}
	g4 = eO
iR:
	zp = m.G1
	if base.B2i32(zp == 0)|base.B2i32(g0 == 1) != 0 {
		goto iS
	}
iT:
	zr = m.G1
	if zr == 0 {
		goto iU
	}
iV:
	zB = m.G1
	if zB == 1 {
		g = aC
		h = aZ
		i = aD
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
		u = 33
		goto a
	}
	goto aA
iI:
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 - 16
	y4 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(y4)))
	y5 = *(*int32)(unsafe.Add(a, uint32(eN)))
	y6 = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	y7 = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	y8 = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	bH = y5
	eO = y8
	gZ = y6
	k9 = y7
	goto iJ
ai:
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = lg
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw + 4
	zx = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = bH
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = le
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = lf
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = g2
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA + 16
	goto iV
iK:
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc - 4
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	g0 = zf
	goto iL
iM:
	g1 = 0
	if bH == g1 {
		eP = g1
		goto aj
	}
	if bH&3 != 0 {
		eP = g1
		goto aj
	}
	zh = *(*int32)(unsafe.Add(a, uint32(bH)))
	eP = base.B2i32(zh&31 == 3)
aj:
	eQ = gZ << 2 & 12
	if eP != 0 {
		goto iW
	}
	la = eQ + 17966404
iX:
	zi = *(*int32)(unsafe.Add(a, uint32(la)))
	if eP != 0 {
		goto iY
	}
	lb = eQ + 17966372
iZ:
	zj = *(*int32)(unsafe.Add(a, uint32(lb)))
	eR = zj
	g2 = zi
	goto iN
iW:
	la = eQ + 17966420
	goto iX
iY:
	lb = eQ + 17966388
	goto iZ
iO:
	m.StepsLeft = b - 1
	zl = Fn7530(m, g2, eR)
	a = m.M
	b = m.StepsLeft
	zm = m.G1
	if zm == 1 {
		le = eO
		lf = eR
		lg = 0
		goto ai
	}
	g3 = zl
	goto iP
iQ:
	m.StepsLeft = b - 1
	zo = Fn4004(m, eO)
	a = m.M
	b = m.StepsLeft
	g4 = zo
	goto iR
iS:
	m.StepsLeft = b - 1
	Fn4115(m, g3, bH, g4)
	a = m.M
	b = m.StepsLeft
	ld = 1
	zq = m.G1
	if zq == ld {
		le = g4
		lf = g3
		lg = ld
		goto ai
	}
	goto iT
iU:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9063(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, hg, hh, hi, hj, hk, R, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, W, ez, S, aQ, e, N, Q, aR, eA, aS, y, hw, hx, hy int32
	var hz, hA, hB, hC, z, hD, hE, eB, bJ, h, hF, eC, eD, hG, eE, eF int32
	var eG, eH, cF, bK, ae, hH, aT, hI, eI, cG, cH, cI, hJ, eJ, hK, hL int32
	var eK, cJ, hM, eL, hN, eM, cK, aU, hO, eN, hP, hQ, c, eO, av, X int32
	var hR, eP, hS, eQ, hT, eR, bL, bM, hU, eS, cL, aV, hV, hW, hX, hY int32
	var hZ, h0, eT, h1, h2, bN, cM, h3, cN, h4, h5, h6, h7, h8, h9, ia int32
	var ib, eU, ic, id, eV, ie, ig, ih, ii, ij, ik, il, eW, im, in, io int32
	var eX, eY, ip, cO, iq, cP, eZ, ir, cQ, is, it, iu, e0, cR, bO, iv int32
	var iw, ix, e1, e2, bP, f, iy, iz, cS, iA, iB, iC, aA, e3, iD, e4 int32
	var iE, e5, e6, iF, aB, e7, iG, e8, iH, cT, e9, fa, bQ, aC, d, aW int32
	var i, iI, bR, fb, cU, aD, iJ, iK, iL, cV, iM, cW, iN, cX, iO, cY int32
	var cZ, al, c0, c1, c2, fc, c3, iP, fd, fe, aX, aY, aZ, iQ, c4, ff int32
	var fg, fh, iR, c5, aw, K, iS, iT, fi, aE, iU, fj, iV, fk, iW, a0 int32
	var fl, iX, bS, iY, iZ, a1, am, af, i0, fm, i1, i2, i3, i4, i5, i6 int32
	var an, i7, i8, i9, ja, jb, jc, jd, fn, fo, fp, bT, ao, ap, bU, je int32
	var jf, jg, jh, ji, jj, jk, aF, jl, jm, a2, fq, fr, c6, ax, O, jn int32
	var fs, ft, jo, jp, jq, jr, js, jt, ju, c7, jv, jw, jx, jy, jz, jA int32
	var jB, jC, fu, fv, jD, jE, fw, jF, jG, jH, jI, jJ, jK, fx, jL, jM int32
	var jN, jO, jP, fy, jQ, bV, jR, jS, fz, jT, jU, jV, jW, jX, jY, jZ int32
	var c8, j0, j1, j2, j3, j4, j5, j6, j7, fA, fB, j8, j9, bW, ka, kb int32
	var kc, kd, ke, kf, fC, kg, kh, ki, kj, kk, fD, fE, kl, aG, km, kn int32
	var fF, a3, a4, ko, kp, kq, kr, ks, fG, c9, kt, fH, fI, ku, bX, bY int32
	var kv, kw, kx, fJ, ky, a5, da, bZ, fK, fL, fM, fN, fO, db, dc, fP int32
	var kz, dd, kA, kB, kC, kD, kE, de, kF, kG, kH, L, fQ, fR, kI, kJ int32
	var kK, kL, kM, kN, kO, df, kP, kQ, kR, kS, kT, kU, kV, fS, kW, fT int32
	var kX, fU, b0, b1, kY, kZ, b2, k0, fV, k1, fW, k2, fX, dg, dh, k3 int32
	var k4, di, k5, fY, k6, fZ, f0, f1, f2, k7, k8, k9, la, lb, lc, dj int32
	var ld, le, lf, lg, lh, a6, a7, a8, a9, ba, bb, bc, li, lj, lk, ll int32
	var lm, ln, aq, lo, lp, lq, f3, lr, bd, ls, dk, lt, lu, lv, b3, lw int32
	var f4, f5, f6, lx, dl, ly, f7, be, lz, dm, lA, f8, dn, b4, lB, lC int32
	var f9, b5, ag, T, Y, lD, b6, lE, ga, lF, lG, b7, lH, gb, gc, lI int32
	var b8, bf, lJ, gd, lK, lL, b9, lM, ge, gf, gg, gh, lN, ah, do, gi int32
	var lO, dp, gj, lP, dq, gk, lQ, ca, gl, gm, gn, gp, gq, dr, ds, dt int32
	var gr, gs, lR, lS, aH, bg, bh, bi, bj, bk, bl, bm, bn, lT, lU, lV int32
	var gt, du, dv, dw, dx, dy, dz, dA, dB, lW, lX, cb, lY, lZ, l1, dC int32
	var cc, cd, ce, cf, cg, ch, ci, cj, l2, l3, ck, l4, l5, l6, gu, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, l7, l8, cl, l9, ma, mb, E, J, G int32
	var A, B, H, F, j, C, mc, ay, md, bo, me, mf, mg, aI, mh, dL int32
	var mi, mj, mk, ml, mm, aJ, mn, mo, mp, mq, mr, ms, dM, dN, dO, cm int32
	var gv, gw, mt, mu, mv, mw, mx, my, mz, gx, mA, mB, dP, gy, dQ, dR int32
	var mC, gz, mD, mE, gA, mF, mG, mH, mI, mJ, mK, mL, aK, mM, mN, mO int32
	var gB, mP, dS, mQ, dT, dU, dV, mR, mS, cn, mT, mU, mV, bp, dW, bq int32
	var az, br, bs, bt, bu, bv, bw, bx, co, mW, dX, dY, mX, gC, mY, mZ int32
	var m0, m1, m2, dZ, m3, m4, m5, cp, d0, gD, m6, m7, m8, m9, na, nb int32
	var nc, gE, nd, ne, d1, nf, gF, gG, ng, nh, gH, ni, nj, nk, nl, nm int32
	var nn, no, d2, np, nq, nr, gI, ns, gJ, ar, d3, d4, ai, as, d5, ab int32
	var Z, aj, P, aa, ac, nt, gK, gL, by, bz, bA, nu, gM, nv, nw, nx int32
	var cq, ny, gN, gO, gP, nz, gQ, gR, gS, gT, gU, bB, ak, aL, nA, cr int32
	var nB, cs, nC, nD, nE, bC, nF, gV, nG, nH, ct, bD, bE, nI, nJ, nK int32
	var cu, nL, gW, gX, gY, d6, d7, nM, cv, nN, cw, nO, nP, nQ, nR, nS int32
	var aM, nT, nU, nV, nW, nX, nY, cx, d8, gZ, aN, at, d9, nZ, n0, n1 int32
	var n2, n3, n4, n5, cy, n6, n7, cz, n8, g0, ea, n9, oa, ob, oc, od int32
	var bF, oe, of, og, oh, oi, eb, ec, cA, g1, g2, oj, ok, ol, om, on int32
	var oo, op, g3, oq, or, ed, g4, os, ot, ou, ee, ef, ov, g5, ow, ox int32
	var g6, oy, oz, oA, oB, oC, oD, oE, bG, oF, oG, oH, g7, oI, au, oJ int32
	var g8, oK, oL, eg, aO, cB, oM, oN, g9, oO, oP, eh, oQ, oR, oS, oT int32
	var ha, ei, ej, ek, el, em, oU, oV, oW, oX, oY, oZ, aP, o0, o1, o2 int32
	var hb, o3, en, o4, hc, eo, ep, eq, o5, o6, cC, o7, o8, o9, er, es int32
	var et, eu, pa, pb, ev, pc, pd, pe, k, l, n, o, p, q, r, s int32
	var t, u, v, w, pf, pg, ph, pi, pj, pk, U, pl, pm, pn int32
	var po, V, cD, g, pp, ew, hd, he, hf, bH, ex, cE, ey, D, bI, ad int64
	var pq, pr, x int64
	_ = kT
	I = 0
	hg = m.G1
	if hg == 2 {
		goto B
	}
	W = l0
	ez = I
	S = I
	aQ = I
	e = I
	N = I
	Q = I
	aR = I
	eA = I
	aS = I
	y = I
	V = 0
C:
	hw = m.G1
	if hw == 2 {
		goto D
	}
	z = I
E:
	hD = m.G1
	if hD == 0 {
		goto F
	}
	bJ = ez
	h = eA
G:
	hF = m.G1
	if hF == 0 {
		goto H
	}
	eH = bJ
	cF = aQ
	bK = aR
	ae = aS
I:
	hH = m.G1
	if hH == 0 {
		goto J
	}
	cH = eH
	cI = cF
K:
	hJ = m.G1
	eJ = 0
	if base.B2i32(hJ == eJ)|base.B2i32(z == eJ) != 0 {
		goto L
	}
M:
	hL = m.G1
	if hL == 0 {
		goto N
	}
	eK = cH
	cJ = cI
O:
	hM = m.G1
	if hM == 0 {
		goto P
	}
	c = W
	eO = eK
	av = cJ
	X = bK
Q:
	hR = m.G1
	if hR == 0 {
		goto R
	}
	bL = eO
	bM = av
S:
	hU = m.G1
	if hU == 0 {
		goto T
	}
	cL = bL
	aV = bM
U:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(z == 1) != 0 {
		goto V
	}
	cO = cL
W:
	iq = m.G1
	if iq == 0 {
		goto X
	}
	cP = cO
	eZ = aV
Y:
	ir = m.G1
	if ir != 0 {
		goto Z
	}
	cQ = 0
aa:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(z == 2) != 0 {
		goto ab
	}
	e0 = cP
ac:
	cR = e0
	bO = cQ
ad:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(z == 3) != 0 {
		goto ae
	}
	e1 = ae
af:
	e2 = cR
	bP = bO
	f = e1
ag:
	iy = m.G1
	if iy == 0 {
		goto ah
	}
	bQ = e2
	aC = S
	d = bP
	aW = Q
	i = X
	g = V
ai:
	iI = m.G1
	if iI == 0 {
		goto aj
	}
	cU = bQ
	aD = N
ak:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(z == 4) != 0 {
		goto al
	}
	cV = aW
am:
	iM = m.G1
	if iM == 0 {
		goto an
	}
	c5 = cU
	aw = aD
	K = cV
j:
	iS = m.G1
	if iS == 0 {
		goto ao
	}
	a1 = c5
	am = aC
	af = aw
ap:
	i0 = m.G1
	if a1 != 0 {
		goto aq
	}
	fm = 1
ar:
	if fm != 0 {
		goto as
	}
	dk = a1
at:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(z == 6) != 0 {
		goto au
	}
	b3 = dk
av:
	lw = m.G1
	if lw == 0 {
		goto aw
	}
	f5 = b3
ax:
	f6 = f5
ay:
	lx = m.G1
	if lx != 0 {
		goto az
	}
	dl = c
aA:
	ly = m.G1
	if ly == 0 {
		goto aB
	}
	b5 = f6
	ag = dl
	T = af
	Y = K
aC:
	lD = m.G1
	if lD == 0 {
		goto aD
	}
	b6 = b5
aE:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(z == 7) != 0 {
		goto aF
	}
	b7 = b6
aG:
	lH = m.G1
	if lH == 0 {
		goto aH
	}
	gc = b7
aI:
	lI = m.G1
	if lI == 0 {
		goto aJ
	}
	b8 = gc
	bf = e
aK:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(z == 8) != 0 {
		goto aL
	}
	b9 = b8
aM:
	lM = m.G1
	if lM == 0 {
		goto aN
	}
	gf = b9
aO:
	gg = gf
	gh = bf
aP:
	lN = m.G1
	if lN == 0 {
		goto aQ
	}
	gn = gg
	gp = ag
	gq = gh
aR:
	dr = gn
	ds = gp
	dt = gq
	gr = T
	gs = Y
aS:
	lR = m.G1
	if lR == 0 {
		goto aT
	}
	aH = c
	bg = dr
	bh = ds
	bi = d
	bj = dt
	bk = gr
	bl = gs
	bm = i
	bn = f
	bH = g
e:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(z == 9) != 0 {
		goto aU
	}
aV:
	lV = m.G1
	if lV == 0 {
		goto aW
	}
	gt = aH
	du = bg
	dv = bh
	dw = bi
	dx = bj
	dy = bk
	dz = bl
	dA = bm
	dB = bn
	ex = bH
aX:
	lW = m.G1
	if lW == 0 {
		goto aY
	}
	cb = gt
aZ:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(z == 10) != 0 {
		goto a0
	}
a1:
	l1 = m.G1
	if l1 == 0 {
		goto a2
	}
	dC = cb
	cc = du
	cd = dv
	ce = dw
	cf = dx
	cg = dy
	ch = dz
	ci = dA
	cj = dB
	cE = ex
k:
	l2 = m.G1
	if l2 == 0 {
		goto a3
	}
	ck = dC
a4:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(z == 11) != 0 {
		goto a5
	}
a6:
	l6 = m.G1
	if l6 == 0 {
		goto a7
	}
	gu = ck
	dD = cc
	dE = cd
	dF = ce
	dG = cf
	dH = cg
	dI = ch
	dJ = ci
	dK = cj
	ey = cE
a8:
	l7 = m.G1
	if l7 == 0 {
		goto a9
	}
	cl = gu
ba:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(z == 12) != 0 {
		goto bb
	}
bc:
	mb = m.G1
	if mb == 0 {
		goto bd
	}
	E = cl
	J = dD
	G = dE
	A = dF
	B = dG
	H = dH
	F = dI
	j = dJ
	C = dK
	D = ey
b:
	mc = m.G1
	if mc != 0 {
		goto be
	}
	ay = base.B2i32(j == 2)
bf:
	md = m.G1
	if md == 0 {
		goto bg
	}
	bo = H
bh:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(z == 13) != 0 {
		goto bi
	}
	aI = G
bj:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(z == 14) != 0 {
		goto bk
	}
	dS = F
bl:
	mQ = m.G1
	if mQ == 0 {
		ar = E
		d3 = ay
		d4 = aI
		ai = A
		as = z
		d5 = B
		ab = bo
		Z = dS
		aj = j
		P = h
		aa = C
		ad = D
		ac = j
		goto l
	}
	dT = aI
	dU = bo
	dV = dS
bm:
	mR = m.G1
	if mR == 0 {
		goto bn
	}
	cn = E
bo:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(z == 15) != 0 {
		goto bp
	}
bq:
	mV = m.G1
	if mV == 0 {
		goto br
	}
	bp = cn
	dW = ay
	bq = dT
	az = A
	br = z
	bs = B
	bt = dU
	bu = dV
	bv = j
	bw = h
	bx = C
	co = y
	bI = D
m:
	mW = m.G1
	if mW == 0 {
		goto bs
	}
	dY = dW
bt:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(br == 16) != 0 {
		goto bu
	}
	gJ = co
bv:
	ar = bp
	d3 = dY
	d4 = bq
	ai = az
	as = br
	d5 = bs
	ab = bt
	Z = bu
	aj = bv
	P = bw
	aa = bx
	ad = bI
	ac = gJ
l:
	nt = m.G1
	if nt == 0 {
		goto bw
	}
	by = d3
	bz = d4
	bA = d5
bx:
	nu = m.G1
	if by != 0 {
		goto by
	}
	gM = 1
bz:
	if gM != 0 {
		goto bA
	}
	gU = ar
	bB = by
	ak = bz
	aL = bA
bB:
	nA = m.G1
	if nA != 0 {
		goto bC
	}
	cr = base.B2i32(ak&32 == 0)
bD:
	nB = m.G1
	if nB == 0 {
		goto bE
	}
	cs = cr
bF:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(as == 18) != 0 {
		goto bG
	}
	bC = cs
bH:
	nF = m.G1
	if nF == 0 {
		goto bI
	}
	gV = bC
bJ:
	nG = m.G1
	if nG == 0 {
		goto bK
	}
	ct = gV
	bD = bB
	bE = aL
bL:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(as == 19) != 0 {
		goto bM
	}
	cu = ct
bN:
	nL = m.G1
	if nL == 0 {
		goto bO
	}
	gX = cu
bP:
	gY = gX
	d6 = bD
	d7 = bE
bQ:
	nM = m.G1
	if nM != 0 {
		goto bR
	}
	cv = P + 16
bS:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(as == 20) != 0 {
		goto bT
	}
	en = cv
bU:
	o4 = m.G1
	if o4 == 0 {
		goto bV
	}
	hc = en
	eo = d6
	ep = ak
	eq = d7
bW:
	o5 = m.G1
	if o5 == 0 {
		goto bX
	}
	cC = hc
bY:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(as == 21) != 0 {
		goto bZ
	}
b0:
	o9 = m.G1
	if o9 == 0 {
		goto b1
	}
	er = cC
	es = eo
	et = ep
	eu = eq
n:
	pa = m.G1
	if pa == 0 {
		goto b2
	}
	ev = er
b3:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(as == 22) != 0 {
		goto b4
	}
b5:
	pe = m.G1
	if pe == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 52
	hk = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(R)))
	hm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hr = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+32))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+36))
	hu = *(*int32)(unsafe.Add(a, uint32(R)+40))
	po = *(*int64)(unsafe.Add(a, uint32(R)+44))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	W = hl
	ez = hv
	S = hm
	aQ = hn
	e = ho
	N = hp
	Q = hs
	aR = hq
	eA = hr
	aS = ht
	y = hu
	V = po
	goto C
a:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = w
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(U)+44)) = x
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 52
	m.StepsLeft = b
	return 0
D:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	z = hC
	goto E
F:
	hE = m.G0
	eB = hE - 32
	m.G0 = eB
	bJ = base.B2i32(W == 0)
	h = eB
	goto G
H:
	if bJ != 0 {
		aH = W
		bg = bJ
		bh = S
		bi = aQ
		bj = e
		bk = N
		bl = Q
		bm = aR
		bn = aS
		bH = V
		goto e
	}
	eC = W & 3
	if eC != 0 {
		aH = W
		bg = eC
		bh = S
		bi = aQ
		bj = e
		bk = N
		bl = Q
		bm = aR
		bn = aS
		bH = V
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(W)))
	hG = base.B2i32(eD&31 != 12)
	if eD&31 != 12 {
		aH = W
		bg = hG
		bh = S
		bi = aQ
		bj = e
		bk = N
		bl = Q
		bm = aR
		bn = aS
		bH = V
		goto e
	}
	eE = W + 16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = eF & -2
	eH = eE
	cF = eG
	bK = eF
	ae = eG
	goto I
J:
	aT = cF
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = base.B2i32(aT == 18089752)
	if aT == 18089752 {
		eK = hI
		cJ = aT
		goto O
	}
	eI = aT + 52
	cG = *(*int32)(unsafe.Add(a, uint32(eI)))
	if cG != 0 {
		aT = cG
		goto b7
	}
	cH = eI
	cI = cG
	goto K
L:
	m.StepsLeft = b - 1
	Fn4013(m, ae, 18089752)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		k = W
		l = cH
		n = S
		o = cI
		p = e
		q = N
		r = Q
		s = bK
		t = h
		u = ae
		v = y
		x = V
		w = 0
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eL = W + 20
	if bK&1 != 0 {
		goto b8
	}
	hN = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = hN
b9:
	cK = *(*int32)(unsafe.Add(a, uint32(eM)))
	aU = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	hO = base.B2i32(aU == 0)
	if aU == 0 {
		gt = aU
		du = hO
		dv = S
		dw = cJ
		dx = e
		dy = N
		dz = Q
		dA = cK
		dB = ae
		ex = V
		goto aX
	}
	eN = cK + 8
	hP = *(*int32)(unsafe.Add(a, uint32(eN)))
	hQ = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	c = aU
	eO = eN
	av = hQ
	X = hP
	goto Q
b8:
	eM = eL
	goto b9
R:
	if X != 0 {
		eR = *(*int32)(unsafe.Add(a, uint32(av)))
		bL = base.B2i32(X == eR)
		bM = eR
		goto S
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(av+84))))
	hS = base.B2i32(eP&31 == 0)
	if eP&31 == 0 {
		dC = c
		cc = hS
		cd = S
		ce = av
		cf = e
		cg = N
		ch = Q
		ci = X
		cj = ae
		cE = V
		goto k
	}
	eQ = av + 40
	hT = *(*int32)(unsafe.Add(a, uint32(eQ)))
	e2 = eQ
	bP = av
	f = hT
	goto ag
T:
	if bL != 0 {
		cP = bL
		eZ = bM
		goto Y
	}
	eS = X - bM
	cL = eS
	aV = eS >> 2
	goto U
V:
	hW = m.G1
	if hW == 2 {
		goto ca
	}
	bN = c
	cM = aV
cb:
	h3 = m.G1
	if h3 != 0 {
		goto cc
	}
	cN = cM - 1
cd:
	h4 = m.G1
	h5 = m.G1
	if h5 == 2 {
		goto ce
	}
	eU = 0
cf:
	if base.B2i32(h4 == 0)|base.B2i32(eU == 0) != 0 {
		goto cg
	}
	eV = bN
ch:
	ie = m.G1
	if ie == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eY = 1
	ip = m.G1
	if ip == eY {
		k = c
		l = cL
		n = S
		o = aV
		p = e
		q = N
		r = Q
		s = X
		t = h
		u = ae
		v = y
		x = V
		w = eY
		goto a
	}
	cO = eX
	goto W
cj:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bN
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = cN
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 8
	eX = 0
	goto o
ca:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 8
	h0 = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(eT)))
	h2 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	bN = h1
	cM = h2
	goto cb
cc:
	cN = cM
	goto cd
ce:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	eU = ib
	goto cf
cg:
	m.StepsLeft = b - 1
	ic = Fn5668(m, bN, cN)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cj
	}
	eV = ic
	goto ch
ci:
	eX = eV
	goto o
X:
	cR = cO
	bO = aV - 1
	goto ad
Z:
	cQ = eZ
	goto aa
ab:
	m.StepsLeft = b - 1
	it = Fn5668(m, c, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		k = c
		l = cP
		n = S
		o = cQ
		p = e
		q = N
		r = Q
		s = X
		t = h
		u = ae
		v = y
		x = V
		w = 2
		goto a
	}
	e0 = it
	goto ac
ae:
	m.StepsLeft = b - 1
	iw = Fn5670(m, c, bO)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		k = c
		l = cR
		n = S
		o = bO
		p = e
		q = N
		r = Q
		s = X
		t = h
		u = ae
		v = y
		x = V
		w = 3
		goto a
	}
	e1 = iw
	goto af
ah:
	iz = base.B2i32(f == -1)
	if f == -1 {
		dC = c
		cc = iz
		cd = S
		ce = bP
		cf = e
		cg = N
		ch = Q
		ci = X
		cj = f
		cE = V
		goto k
	}
	cS = c + 4
	iA = *(*int32)(unsafe.Add(a, uint32(cS)))
	cD = *(*int64)(unsafe.Add(a, uint32(iA+96)))
	iB = base.B2i32(cD == 0)
	if cD == 0 {
		gu = c
		dD = iB
		dE = cS
		dF = bP
		dG = e
		dH = N
		dI = Q
		dJ = X
		dK = f
		ey = cD
		goto a8
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(iC+28)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aA == 0 {
		goto p
	}
	if aA&3 != 0 {
		goto p
	}
	if e3&31 == 5 {
		e5 = aA
		goto ck
	}
p:
	if e3&8192 != 0 {
		goto cl
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	e4 = iD
cm:
	iE = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = iE
ck:
	e6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(e6+84))))
	if iF&64 != 0 {
		cT = 2
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e6+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aB == 0 {
		goto r
	}
	if aB&3 != 0 {
		goto r
	}
	if e7&31 == 5 {
		cT = aB
		goto q
	}
r:
	if e7&8192 != 0 {
		goto cn
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	e8 = iG
co:
	iH = *(*int32)(unsafe.Add(a, uint32(e8+4)))
	cT = iH
q:
	e9 = *(*int32)(unsafe.Add(a, uint32(cS)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+80)))
	bQ = base.B2i32(fa == 0)
	aC = fa
	d = e5
	aW = e9
	i = cT
	g = cD
	goto ai
cl:
	e4 = aA + 12
	goto cm
cn:
	e8 = aB + 12
	goto co
aj:
	if bQ != 0 {
		c5 = bQ
		aw = N
		K = aW
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	fb = base.B2i32(bR == 2)
	if bR == 2 {
		c5 = fb
		aw = bR
		K = aW
		goto j
	}
	cU = fb
	aD = bR
	goto ak
al:
	m.StepsLeft = b - 1
	iK = Fn3101(m, aD, 2)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		k = c
		l = cU
		n = aC
		o = d
		p = e
		q = aD
		r = aW
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 4
		goto a
	}
	cV = iK
	goto am
an:
	cW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(cW+86))))
	if iN&32 != 0 {
		goto cp
	}
	c4 = cW
	ff = e
	fg = y
cq:
	fh = c4 + 36
	iR = *(*int32)(unsafe.Add(a, uint32(fh)))
	bp = c
	dW = fh
	bq = c4
	az = d
	br = z
	bs = ff
	bt = iR
	bu = cV
	bv = i
	bw = h
	bx = f
	co = fg
	bI = g
	goto m
cp:
	cX = *(*int32)(unsafe.Add(a, uint32(cW+104)))
	iO = base.B2i32(cX == 0)
	if cX == 0 {
		aX = c
		aY = iO
		aZ = y
		goto d
	}
	cZ = c
	c0 = cX
	cY = cZ
	al = c0
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+80)))
	if c2 == 0 {
		aX = cY
		aY = al
		aZ = c2
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	c3 = base.B2i32(fc != aD)
	if fc != aD {
		aX = cY
		aY = al
		aZ = c3
		goto d
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(c1+86))))
	if iP&32 == 0 {
		goto cs
	}
	fd = c1 + 104
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if fe != 0 {
		cZ = al
		c0 = fe
		cY = cZ
		al = c0
		goto cr
	}
	aX = al
	aY = fd
	aZ = c3
d:
	iQ = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	c4 = iQ
	ff = aY
	fg = aZ
	goto cq
cs:
	aX = al
	aY = al
	aZ = c3
	goto d
ao:
	iT = base.B2i32(d == 0)
	if d == 0 {
		E = c
		J = iT
		G = aC
		A = d
		B = e
		H = aw
		F = K
		j = i
		C = f
		D = g
		goto b
	}
	fi = d & 3
	if fi != 0 {
		E = c
		J = fi
		G = aC
		A = d
		B = e
		H = aw
		F = K
		j = i
		C = f
		D = g
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	iU = base.B2i32(aE&31 != 5)
	if aE&31 != 5 {
		E = c
		J = iU
		G = aE
		A = d
		B = e
		H = aw
		F = K
		j = i
		C = f
		D = g
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	iV = base.B2i32(fj != 2)
	if fj != 2 {
		E = c
		J = iV
		G = aE
		A = d
		B = e
		H = aw
		F = K
		j = i
		C = f
		D = g
		goto b
	}
	fk = d + 16
	if aE&8192 != 0 {
		goto ct
	}
	a0 = fk
cu:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	iX = base.B2i32(fl != 25901)
	if fl != 25901 {
		E = c
		J = iX
		G = aE
		A = d
		B = e
		H = a0
		F = K
		j = i
		C = f
		D = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, _consts[51]))
	iY = base.B2i32(bS&-3 == 0)
	if bS&-3 == 0 {
		E = c
		J = iY
		G = bS
		A = d
		B = e
		H = a0
		F = K
		j = i
		C = f
		D = g
		goto b
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+84))))
	a1 = base.B2i32(iZ&32 == 0)
	am = bS
	af = a0
	goto ap
ct:
	iW = *(*int32)(unsafe.Add(a, uint32(fk)))
	a0 = iW
	goto cu
aq:
	fm = i0
	goto ar
as:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(z == 5) != 0 {
		goto cv
	}
	bd = a1
cw:
	ls = m.G1
	if ls == 0 {
		goto cx
	}
	dk = bd
	goto at
cv:
	i2 = m.G1
	if i2 == 2 {
		goto cy
	}
	fn = I
	fo = I
	fp = I
	bT = I
	ao = am
	ap = d
	bU = I
	ew = g
cz:
	je = m.G1
	if je == 2 {
		goto cA
	}
	aF = I
cB:
	jl = m.G1
	if jl == 0 {
		goto cC
	}
	c6 = fn
	ax = fo
	O = fp
cD:
	jn = m.G1
	fs = 0
	if base.B2i32(jn == fs)|base.B2i32(aF == fs) != 0 {
		goto cE
	}
	bV = c6
cF:
	jR = m.G1
	if jR == 0 {
		goto cG
	}
cH:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(aF == 1) != 0 {
		goto cI
	}
	aG = bV
cJ:
	km = m.G1
	if km == 0 {
		goto cK
	}
	a3 = bT
	a4 = bU
cL:
	ko = m.G1
	if ko == 0 {
		goto cM
	}
cN:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(aF == 2) != 0 {
		goto cO
	}
cP:
	kr = m.G1
	if kr == 0 {
		goto cQ
	}
cR:
	ks = m.G1
	if ks != 0 {
		goto cS
	}
	fG = 1
cT:
	c9 = fG
cU:
	kt = m.G1
	if kt == 0 {
		goto cV
	}
cW:
	fI = c9
cX:
	ku = m.G1
	if ku == 0 {
		goto cY
	}
	bX = aG
	bY = fI
cZ:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(aF == 3) != 0 {
		goto c0
	}
	fJ = ao
c1:
	ky = m.G1
	if ky == 0 {
		goto c2
	}
	db = bX
	dc = fJ
	fP = ap
c3:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(aF == 4) != 0 {
		goto c4
	}
c5:
	lh = m.G1
	if lh == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lr = m.G1
	if lr == 1 {
		k = c
		l = a1
		n = am
		o = d
		p = e
		q = af
		r = K
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 5
		goto a
	}
	bd = f3
	goto cw
cy:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 36
	i6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(an)))
	pp = *(*int64)(unsafe.Add(a, uint32(an)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(an)+24))
	ja = *(*int32)(unsafe.Add(a, uint32(an)+28))
	jb = *(*int32)(unsafe.Add(a, uint32(an)+32))
	jc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(an)+20))
	fn = jd
	fo = i9
	fp = i8
	bT = jb
	ao = i7
	ap = jc
	bU = ja
	ew = pp
	goto cz
c:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = bc
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ba
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = a8
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 36
	f3 = 0
	goto s
cA:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	aF = jk
	goto cB
cC:
	jm = m.G0
	a2 = jm - 176
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+168)) = ap
	*(*int32)(unsafe.Add(a, uint32(a2)+172)) = ao
	fq = a2 + 8
	fr = 0
	base.MemoryFill(m, fq, fr, int32(160))
	c6 = fq
	ax = fr
	O = a2
	goto cD
cE:
	ft = 0
	jo = m.G1
	if jo == 2 {
		goto c7
	}
	c7 = ft
c8:
	jv = m.G1
	jw = m.G1
	if jw == 2 {
		goto c9
	}
	fu = ft
da:
	if base.B2i32(jv == 0)|base.B2i32(fu == 0) != 0 {
		goto db
	}
	fw = c7
dc:
	jF = m.G1
	if jF == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jQ = m.G1
	if jQ == 1 {
		a6 = c6
		a7 = ax
		a8 = bT
		a9 = ao
		ba = ap
		bb = bU
		bc = 0
		goto c
	}
	bV = fy
	goto cF
c7:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	c7 = ju
	goto c8
de:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = 0
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	fx = 4
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + fx
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = c7
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + fx
	fy = 0
	goto t
c9:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	fu = jC
	goto da
db:
	fv = 1
	m.StepsLeft = b - 1
	jD = Fn4469(m, fv, 12)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == fv {
		goto de
	}
	fw = jD
	goto dc
dd:
	fy = fw
	goto t
cG:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bV
	goto cH
cI:
	fz = 0
	jT = m.G1
	if jT == 2 {
		goto df
	}
	c8 = fz
dg:
	j0 = m.G1
	j1 = m.G1
	if j1 == 2 {
		goto dh
	}
	fA = fz
di:
	if base.B2i32(j0 == 0)|base.B2i32(fA == 0) != 0 {
		goto dj
	}
	bW = c8
dk:
	ka = m.G1
	if ka == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fE = 1
	kl = m.G1
	if kl == fE {
		a6 = bV
		a7 = ax
		a8 = bT
		a9 = ao
		ba = ap
		bb = bU
		bc = fE
		goto c
	}
	aG = fD
	goto cJ
df:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	c8 = jZ
	goto dg
dm:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	fC = 4
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + fC
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = c8
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + fC
	fD = 0
	goto u
dh:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fA = j7
	goto di
dj:
	fB = 1
	m.StepsLeft = b - 1
	j8 = Fn4469(m, fB, 52)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == fB {
		goto dm
	}
	bW = j8
	goto dk
dl:
	*(*int32)(unsafe.Add(a, uint32(bW)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = 1
	fD = bW
	goto u
cK:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aG
	kn = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	fF = base.I32_extend16_s(kn<<8) >> 14
	a3 = fF
	a4 = fF + 1
	goto cL
cM:
	switch a4 {
	case 0:
		fI = ax
		goto cX
	case 1:
		c9 = ax
		goto cU
	case 2:
		goto cR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn4007(m, 16904150, O)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		a6 = aG
		a7 = ax
		a8 = a3
		a9 = ao
		ba = ap
		bb = a4
		bc = 2
		goto c
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	fG = ax
	goto cT
cV:
	if c9 != 0 {
		goto dn
	}
	fH = -1
do:
	*(*uint8)(unsafe.Add(a, uint32(aG+45))) = uint8(fH)
	goto cW
dn:
	fH = 1
	goto do
cY:
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = 1
	bX = 0
	bY = O + 8
	goto cZ
c0:
	m.StepsLeft = b - 1
	kw = Fn5487(m, bY, ao, ap, 0)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		a6 = bX
		a7 = bY
		a8 = a3
		a9 = ao
		ba = ap
		bb = a4
		bc = 3
		goto c
	}
	fJ = kw
	goto c1
c2:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if a5 != 0 {
		goto dp
	}
	fO = bX
dq:
	db = fO
	dc = O + 8
	fP = a5
	goto c3
dp:
	da = *(*int32)(unsafe.Add(a, uint32(a5+180)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a5+176)))
	if da != bZ {
		goto dr
	}
	fM = bZ
ds:
	fN = *(*int32)(unsafe.Add(a, uint32(a5+172)))
	m.StepsLeft = b - 1
	hd = Fn9586(m, fN, fM-fN)
	a = m.M
	b = m.StepsLeft
	he = 1
	if uint64(he) < uint64(hd) {
		goto dt
	}
	hf = he
du:
	fO = base.B2i32(hf == ew)
	goto dq
dr:
	m.StepsLeft = b - 1
	fK = Fn9316(m, da, 10, bZ-da)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto dv
	}
	fL = bZ
dw:
	fM = fL
	goto ds
dv:
	fL = fK + 1
	goto dw
dt:
	hf = hd
	goto du
c4:
	dd = 0
	kA = m.G1
	if kA == 2 {
		goto dx
	}
	L = dc
	fQ = dd
	fR = dd
dy:
	kI = m.G1
	if kI == 2 {
		goto dz
	}
	df = dd
dA:
	kP = m.G1
	if kP == 0 {
		goto dB
	}
	b0 = fQ
	b1 = fR
dC:
	kY = m.G1
	if kY == 0 {
		goto dD
	}
	b2 = b1
dE:
	k0 = m.G1
	fV = 0
	if base.B2i32(k0 == fV)|base.B2i32(df == fV) != 0 {
		goto dF
	}
dG:
	fW = b2
dH:
	k2 = m.G1
	if k2 == 0 {
		goto dI
	}
	dg = b0
	dh = fW
dJ:
	k3 = m.G1
	if k3 == 0 {
		goto dK
	}
	di = L
dL:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(df == 1) != 0 {
		goto dM
	}
f:
	lg = m.G1
	if lg == 1 {
		a6 = db
		a7 = bY
		a8 = a3
		a9 = dc
		ba = fP
		bb = a4
		bc = 4
		goto c
	}
	goto c5
dx:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 12
	kE = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(de)))
	kG = *(*int32)(unsafe.Add(a, uint32(de)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(de)+8))
	L = kF
	fQ = kH
	fR = kG
	goto dy
v:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = f2
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = fZ
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = f0
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 12
	goto f
dz:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	df = kO
	goto dA
dB:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+152))))
	if kQ != 1 {
		goto w
	}
	kR = *(*int32)(unsafe.Add(a, uint32(L+116)))
	kS = *(*int32)(unsafe.Add(a, uint32(L+72)))
	m.StepsLeft = b - 1
	kT = Fn9334(m, kS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, kR)
	a = m.M
	b = m.StepsLeft
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(L+128))))
	if kU != 1 {
		goto w
	}
	kV = *(*int32)(unsafe.Add(a, uint32(L+120)))
	m.StepsLeft = b - 1
	Fn4535(m, kV)
	a = m.M
	b = m.StepsLeft
w:
	fS = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fS != 0 {
		goto dN
	}
dO:
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn9179(m, kW)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fT != 0 {
		goto dP
	}
dQ:
	kX = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	Fn9294(m, kX)
	a = m.M
	b = m.StepsLeft
	fU = *(*int32)(unsafe.Add(a, uint32(L+28)))
	b0 = fU
	b1 = base.B2i32(fU == 0)
	goto dC
dN:
	m.StepsLeft = b - 1
	Fn9363(m, fS)
	a = m.M
	b = m.StepsLeft
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn9573(m, fT)
	a = m.M
	b = m.StepsLeft
	goto dQ
dD:
	if b1 != 0 {
		fW = b1
		goto dH
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(L+24)))
	b2 = kZ
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn7572(m, b2, b0)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		fZ = L
		f0 = b0
		f1 = b2
		f2 = 0
		goto v
	}
	goto dG
dI:
	fX = *(*int32)(unsafe.Add(a, uint32(L+20)))
	dg = fX
	dh = base.B2i32(fX == 0)
	goto dJ
dK:
	if dh != 0 {
		goto f
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	di = k4
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn7572(m, di, dg)
	a = m.M
	b = m.StepsLeft
	fY = 1
	k6 = m.G1
	if k6 == fY {
		fZ = di
		f0 = dg
		f1 = dh
		f2 = fY
		goto v
	}
	goto f
c6:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = O + 172
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = O + 168
	m.G0 = O + 176
	f3 = db
	goto s
cx:
	if bd != 0 {
		f6 = bd
		goto ay
	}
	E = c
	J = bd
	G = am
	A = d
	B = e
	H = af
	F = K
	j = i
	C = f
	D = g
	goto b
au:
	m.StepsLeft = b - 1
	lu = Fn9070(m, am, g)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		k = c
		l = dk
		n = am
		o = d
		p = e
		q = af
		r = K
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 6
		goto a
	}
	b3 = lu
	goto av
aw:
	f4 = base.B2i32(b3 == 0)
	if b3 == 0 {
		E = c
		J = f4
		G = am
		A = d
		B = e
		H = af
		F = K
		j = i
		C = f
		D = g
		goto b
	}
	f5 = f4
	goto ax
az:
	dl = am
	goto aA
aB:
	f7 = dl
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(be+84))))
	dm = lz&31 - 6
	switch dm {
	case 0:
		E = c
		J = dm
		G = be
		A = d
		B = e
		H = af
		F = K
		j = i
		C = f
		D = g
		goto b
	case 1:
		dr = dm
		ds = be
		dt = e
		gr = af
		gs = K
		goto aS
	default:
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(be+86))))
	if lA&32 != 0 {
		goto dS
	}
dT:
	dn = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(dn+40)))
	lB = base.B2i32(b4 == -1)
	if b4 == -1 {
		E = c
		J = lB
		G = b4
		A = d
		B = e
		H = af
		F = dn
		j = i
		C = f
		D = g
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, _consts[51]))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(dn+84))))
	b5 = base.B2i32(f9&32 == 0)
	ag = b4
	T = lC
	Y = f9
	goto aC
dS:
	f8 = *(*int32)(unsafe.Add(a, uint32(be+104)))
	if f8 != 0 {
		f7 = f8
		goto dR
	}
	goto dT
aD:
	if b5 != 0 {
		gc = b5
		goto aI
	}
	b6 = h + 16
	goto aE
aF:
	ga = 1
	m.StepsLeft = b - 1
	lF = Fn5488(m, T, d, ga, ag, g, b6)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == ga {
		k = c
		l = b6
		n = ag
		o = d
		p = e
		q = T
		r = Y
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 7
		goto a
	}
	b7 = lF
	goto aG
aH:
	gb = base.B2i32(b7 == 0)
	if b7 == 0 {
		E = c
		J = gb
		G = ag
		A = d
		B = e
		H = T
		F = Y
		j = i
		C = f
		D = g
		goto b
	}
	gg = gb
	gh = e
	goto aP
aJ:
	b8 = base.B2i32(Y&31 == 2)
	bf = h + 16
	goto aK
aL:
	gd = 1
	m.StepsLeft = b - 1
	lK = Fn4958(m, T, d, gd, ag, b8, ag, bf)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == gd {
		k = c
		l = b8
		n = ag
		o = d
		p = bf
		q = T
		r = Y
		s = i
		t = h
		u = f
		v = y
		x = g
		w = 8
		goto a
	}
	b9 = lK
	goto aM
aN:
	ge = base.B2i32(b9 == 0)
	if b9 == 0 {
		E = c
		J = ge
		G = ag
		A = d
		B = bf
		H = T
		F = Y
		j = i
		C = f
		D = g
		goto b
	}
	gf = ge
	goto aO
aQ:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	do = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	gi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lO = base.B2i32(do != gi)
	if do != gi {
		E = c
		J = lO
		G = ah
		A = d
		B = do
		H = T
		F = Y
		j = i
		C = f
		D = g
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ah+48)))
	gj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lP = base.B2i32(dp != gj)
	if dp != gj {
		E = c
		J = lP
		G = ah
		A = d
		B = dp
		H = T
		F = Y
		j = i
		C = f
		D = g
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	gk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	lQ = base.B2i32(dq != gk)
	if dq != gk {
		E = c
		J = lQ
		G = ah
		A = d
		B = dq
		H = T
		F = Y
		j = i
		C = f
		D = g
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ah+56)))
	gl = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gm = base.B2i32(ca != gl)
	if ca != gl {
		E = c
		J = gm
		G = ah
		A = d
		B = ca
		H = T
		F = Y
		j = i
		C = f
		D = g
		goto b
	}
	gn = gm
	gp = ah
	gq = ca
	goto aR
aT:
	lS = *(*int32)(unsafe.Add(a, _consts[51]))
	bp = c
	dW = dr
	bq = ds
	az = d
	br = z
	bs = dt
	bt = 1
	bu = lS
	bv = i
	bw = h
	bx = f
	co = y
	bI = g
	goto m
aU:
	m.StepsLeft = b - 1
	Fn4014(m, aH, 16836759)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		k = aH
		l = bg
		n = bh
		o = bi
		p = bj
		q = bk
		r = bl
		s = bm
		t = h
		u = bn
		v = y
		x = bH
		w = 9
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	lX = *(*int32)(unsafe.Add(a, _consts[36]))
	cb = lX
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3987(m, cb, 16885573, 0)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		k = cb
		l = du
		n = dv
		o = dw
		p = dx
		q = dy
		r = dz
		s = dA
		t = h
		u = dB
		v = y
		x = ex
		w = 10
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	l3 = *(*int32)(unsafe.Add(a, _consts[36]))
	ck = l3
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3987(m, ck, 16935305, 0)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		k = ck
		l = cc
		n = cd
		o = ce
		p = cf
		q = cg
		r = ch
		s = ci
		t = h
		u = cj
		v = y
		x = cE
		w = 11
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	l8 = *(*int32)(unsafe.Add(a, _consts[36]))
	cl = l8
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3987(m, cl, 16881161, 0)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		k = cl
		l = dD
		n = dE
		o = dF
		p = dG
		q = dH
		r = dI
		s = dJ
		t = h
		u = dK
		v = y
		x = ey
		w = 12
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ay = J
	goto bf
bg:
	if ay != 0 {
		dT = G
		dU = H
		dV = F
		goto bm
	}
	bo = 1
	goto bh
bi:
	m.StepsLeft = b - 1
	mf = Fn5063(m, j, 16909454)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		k = E
		l = ay
		n = G
		o = A
		p = B
		q = bo
		r = F
		s = j
		t = h
		u = C
		v = y
		x = D
		w = 13
		goto a
	}
	aI = mf
	goto bj
bk:
	dL = 0
	mi = m.G1
	if mi == 2 {
		goto dU
	}
	dM = 4921
	dN = aI
	dO = 2986
	cm = aI
	gv = dL
	gw = dL
dV:
	mt = m.G1
	if mt == 2 {
		goto dW
	}
	gx = dL
dX:
	mA = m.G1
	if mA == 0 {
		goto dY
	}
	dQ = gv
	dR = gw
dZ:
	mC = m.G1
	gz = 0
	if base.B2i32(mC == gz)|base.B2i32(gx == gz) != 0 {
		goto d0
	}
	gA = cm
d1:
	mF = m.G1
	if mF == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mP = m.G1
	if mP == 1 {
		k = E
		l = ay
		n = aI
		o = A
		p = B
		q = bo
		r = F
		s = j
		t = h
		u = C
		v = y
		x = D
		w = 14
		goto a
	}
	dS = gB
	goto bl
dU:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 24
	mm = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	dM = mn
	dN = mo
	dO = mp
	cm = mq
	gv = ms
	gw = mr
	goto dV
d3:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = 0
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 4
	mL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = dM
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = dQ
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 24
	gB = 0
	goto x
dW:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	gx = mz
	goto dX
dY:
	mB = m.G0
	dP = mB - 16
	m.G0 = dP
	gy = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = gy
	dQ = gy
	dR = dP
	goto dZ
d0:
	m.StepsLeft = b - 1
	mD = Fn4143(m, dQ, dM, dN, dO, cm)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		goto d3
	}
	gA = mD
	goto d1
d2:
	m.G0 = dR + 16
	gB = gA
	goto x
bn:
	mS = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = mS
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3987(m, cn, 16850619, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		k = cn
		l = ay
		n = dT
		o = A
		p = B
		q = dU
		r = dV
		s = j
		t = h
		u = C
		v = y
		x = D
		w = 15
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	dX = base.B2i32(az == 2)
	if dX == 0 {
		ar = bp
		d3 = dX
		d4 = bq
		ai = az
		as = br
		d5 = bs
		ab = bt
		Z = bu
		aj = bv
		P = bw
		aa = bx
		ad = bI
		ac = az
		goto l
	}
	dY = dX
	goto bt
bu:
	gC = 0
	mY = m.G1
	if mY == 2 {
		goto d4
	}
	cp = 16964450
	d0 = 6
	gD = gC
d5:
	m6 = m.G1
	if m6 == 2 {
		goto d6
	}
	gE = gC
d7:
	nd = m.G1
	if nd == 0 {
		goto d8
	}
	d1 = gD
d9:
	nf = m.G1
	gF = 0
	if base.B2i32(nf == gF)|base.B2i32(gE == gF) != 0 {
		goto ea
	}
	gH = cp
eb:
	ni = m.G1
	if ni == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ns = m.G1
	if ns == 1 {
		k = bp
		l = dY
		n = bq
		o = az
		p = bs
		q = bt
		r = bu
		s = bv
		t = bw
		u = bx
		v = co
		x = bI
		w = 16
		goto a
	}
	gJ = gI
	goto bv
d4:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 12
	m2 = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m4 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	cp = m3
	d0 = m4
	gD = m5
	goto d5
ed:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = gG
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = cp
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = d1
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 12
	gI = 0
	goto y
d6:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	gE = nc
	goto d7
d8:
	ne = *(*int32)(unsafe.Add(a, _consts[6]))
	d1 = ne
	goto d9
ea:
	gG = 0
	m.StepsLeft = b - 1
	ng = Fn7546(m, d1, cp, d0, gG)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ed
	}
	gH = ng
	goto eb
ec:
	gI = gH
	goto y
bw:
	gK = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+84))))
	by = gL & 32
	bz = gL
	bA = gK
	goto bx
by:
	gM = nu
	goto bz
bA:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(as == 17) != 0 {
		goto ee
	}
	cq = by
ef:
	ny = m.G1
	if ny != 0 {
		goto eg
	}
	gN = base.B2i32(cq == 0)
	if cq == 0 {
		hc = ar
		eo = gN
		ep = bz
		eq = bA
		goto bW
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	gP = gO + 84
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	gQ = gP
	gR = gN
	gS = gO
	gT = nz
eh:
	gU = gQ
	bB = gR
	ak = gT
	aL = gS
	goto bB
ee:
	m.StepsLeft = b - 1
	nw = Fn9070(m, Z, ad)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		k = ar
		l = by
		n = bz
		o = ai
		p = bA
		q = ab
		r = Z
		s = aj
		t = P
		u = aa
		v = ac
		x = ad
		w = 17
		goto a
	}
	cq = nw
	goto ef
eg:
	gQ = ar
	gR = cq
	gS = bA
	gT = bz
	goto eh
bC:
	cr = gU
	goto bD
bE:
	if cr != 0 {
		gV = cr
		goto bJ
	}
	cs = P + 16
	goto bF
bG:
	m.StepsLeft = b - 1
	nD = Fn5488(m, Z, ac, ab, aa, ad, cs)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		k = cs
		l = bB
		n = ak
		o = ai
		p = aL
		q = ab
		r = Z
		s = aj
		t = P
		u = aa
		v = ac
		x = ad
		w = 18
		goto a
	}
	bC = nD
	goto bH
bI:
	if bC != 0 {
		gY = bC
		d6 = bB
		d7 = aL
		goto bQ
	}
	er = bC
	es = bB
	et = ak
	eu = aL
	goto n
bK:
	nH = *(*int32)(unsafe.Add(a, uint32(aL+40)))
	ct = base.B2i32(ak&31 == 2)
	bD = nH
	bE = P + 16
	goto bL
bM:
	m.StepsLeft = b - 1
	nJ = Fn4958(m, Z, ac, ab, aa, ct, bD, bE)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		k = ct
		l = bD
		n = ak
		o = ai
		p = bE
		q = ab
		r = Z
		s = aj
		t = P
		u = aa
		v = ac
		x = ad
		w = 19
		goto a
	}
	cu = nJ
	goto bN
bO:
	gW = base.B2i32(cu == 0)
	if cu == 0 {
		er = gW
		es = bD
		et = ak
		eu = bE
		goto n
	}
	gX = gW
	goto bP
bR:
	cv = gY
	goto bS
bT:
	cw = 0
	nO = m.G1
	if nO == 2 {
		goto ei
	}
	cx = cv
	d8 = cw
	gZ = cw
	aN = aj
	at = ai
	d9 = cw
ej:
	nZ = m.G1
	if nZ == 2 {
		goto ek
	}
	cy = cw
el:
	n6 = m.G1
	if n6 == 0 {
		goto em
	}
	cz = gZ
en:
	n8 = m.G1
	g0 = 0
	if base.B2i32(n8 == g0)|base.B2i32(cy == g0) != 0 {
		goto eo
	}
	au = d8
ep:
	oJ = m.G1
	if oJ == 0 {
		goto eq
	}
	aO = cz
	cB = d9
er:
	oM = m.G1
	if oM == 0 {
		goto es
	}
et:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(cy == 1) != 0 {
		goto eu
	}
g:
	oP = m.G1
	if oP == 0 {
		goto ev
	}
	eh = at
ew:
	oQ = m.G1
	if oQ == 0 {
		goto ex
	}
ey:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(cy == 2) != 0 {
		goto ez
	}
h:
	oT = m.G1
	if oT == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	o3 = m.G1
	if o3 == 1 {
		k = cv
		l = d6
		n = ak
		o = ai
		p = d7
		q = ab
		r = Z
		s = aj
		t = P
		u = aa
		v = ac
		x = ad
		w = 20
		goto a
	}
	en = hb
	goto bU
ei:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 24
	nS = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(aM)))
	nU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	cx = nY
	d8 = nV
	gZ = nU
	aN = nX
	at = nT
	d9 = nW
	goto ej
i:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = em
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ej
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = ei
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = el
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 24
	hb = 0
	goto z
ek:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 4
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	cy = n5
	goto el
em:
	n7 = *(*int32)(unsafe.Add(a, _consts[53]))
	cz = n7
	goto en
eo:
	ea = 0
	n9 = m.G1
	if n9 == 2 {
		goto eB
	}
	eb = cz
	ec = 24
	cA = 18073216
	g1 = ea
	g2 = ea
eC:
	oj = m.G1
	if oj == 2 {
		goto eD
	}
	g3 = ea
eE:
	oq = m.G1
	if oq == 0 {
		goto eF
	}
	ee = g1
	ef = g2
eG:
	ov = m.G1
	g5 = 0
	if base.B2i32(ov == g5)|base.B2i32(g3 == g5) != 0 {
		goto eH
	}
	g6 = cA
eI:
	oy = m.G1
	if oy == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oI = m.G1
	if oI == 1 {
		ei = d8
		ej = cz
		ek = at
		el = d9
		em = 0
		goto i
	}
	au = g7
	goto ep
eB:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 20
	od = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(bF)))
	of = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	og = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	oi = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	eb = oe
	ec = of
	cA = og
	g1 = oi
	g2 = oh
	goto eC
eK:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = eb
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = ef
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = ee
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 20
	g7 = 0
	goto A
eD:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	g3 = op
	goto eE
eF:
	or = m.G0
	ed = or - 16
	m.G0 = ed
	g4 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = g4
	os = *(*int32)(unsafe.Add(a, uint32(g4+28)))
	ot = *(*int32)(unsafe.Add(a, uint32(os+12)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot+328)))
	ee = ou
	ef = ed
	goto eG
eH:
	m.StepsLeft = b - 1
	ow = Fn4468(m, ee, eb, ec, cA)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		goto eK
	}
	g6 = ow
	goto eI
eJ:
	m.G0 = ef + 16
	g7 = g6
	goto A
eq:
	g8 = au + 20
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if oK&1 == 0 {
		goto eL
	}
	eg = g8
eM:
	*(*int32)(unsafe.Add(a, uint32(eg))) = at
	aO = eg
	cB = base.B2i32(at == 0)
	goto er
eL:
	oL = *(*int32)(unsafe.Add(a, uint32(g8)))
	eg = oL
	goto eM
es:
	if cB != 0 {
		goto g
	}
	if at&3 != 0 {
		goto g
	}
	goto et
eu:
	m.StepsLeft = b - 1
	Fn4461(m, au, at)
	a = m.M
	b = m.StepsLeft
	g9 = 1
	oO = m.G1
	if oO == g9 {
		ei = au
		ej = aO
		ek = at
		el = cB
		em = g9
		goto i
	}
	goto g
ev:
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = aN
	eh = base.B2i32(aN == 0)
	goto ew
ex:
	if eh != 0 {
		goto h
	}
	if aN&3 != 0 {
		goto h
	}
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn4461(m, au, aN)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		ei = au
		ej = aO
		ek = eh
		el = cB
		em = 2
		goto i
	}
	goto h
eA:
	ha = 8
	pq = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(aO+ha))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(cx+ha)))
	*(*int64)(unsafe.Add(a, uint32(aO+16))) = pr
	hb = au
	goto z
bV:
	m.G0 = P + 32
	m.StepsLeft = b
	return en
bX:
	o6 = *(*int32)(unsafe.Add(a, _consts[36]))
	cC = o6
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn3987(m, cC, 16901414, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		k = cC
		l = eo
		n = ep
		o = ai
		p = eq
		q = ab
		r = Z
		s = aj
		t = P
		u = aa
		v = ac
		x = ad
		w = 21
		goto a
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(P))) = aa
	pb = *(*int32)(unsafe.Add(a, _consts[36]))
	ev = pb
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn3987(m, ev, 16888523, P)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		k = ev
		l = es
		n = et
		o = ai
		p = eu
		q = ab
		r = Z
		s = aj
		t = P
		u = aa
		v = ac
		x = ad
		w = 22
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, oH, oI, oJ, oK, oL, F, oM, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, bJ, aC, a8, Y, ae, eI, kE, eJ, eK, eL int32
	var kF, cO, bK, eM, eN, o1, o2, o3, o4, o5, o6, o7, bL, o8, o9, kG int32
	var cP, bM, pa, eO, cQ, eP, eQ, bN, kH, eR, kI, kJ, kK, kL, kM, kN int32
	var a9, bO, eS, cR, cS, cT, bP, pb, kO, kP, eT, eU, cU, pc, kQ, d int32
	var e, Z, af, G, ag, kR, ah, aa, O, c, i, U, kS, J, ab, pd int32
	var kT, as, cV, pe, eV, bQ, ba, pf, cW, pg, kU, cX, eW, eX, kV, cY int32
	var kW, cZ, c0, kX, kY, kZ, k0, eY, c1, ph, k1, k2, k3, k4, k5, eZ int32
	var k6, k7, k8, k9, la, lb, lc, e0, e1, e2, c2, aD, c3, c4, c5, pi int32
	var pj, ld, le, lf, lg, c6, aE, aF, e3, aG, e4, e5, c7, I, pk, pl int32
	var bb, bR, bS, ai, e6, pm, lh, li, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, pn, lj, po, pp, lk, ll, bT, c8, bU, c9, bV, bc, pq, pr int32
	var lm, fh, K, ps, pt, ln, pu, L, pv, at, pw, lo, lp, lq, bd, lr int32
	var be, bW, bf, bX, da, fi, fj, ls, lt, lu, lv, bg, bh, bi, bY, bZ int32
	var px, lw, lx, ly, lz, Q, aj, lA, ak, al, lB, lC, lD, am, b0, py int32
	var pz, b1, lE, b2, pA, db, aH, an, pB, b3, pC, pD, pE, pF, pG, au int32
	var pH, pI, pJ, pK, pL, pM, pN, pO, b4, dc, dd, fk, lF, lG, lH, lI int32
	var pP, pQ, pR, pS, pT, pU, pV, lJ, pW, fl, lK, pX, pY, pZ, p0, p1 int32
	var de, df, fm, fn, fo, fp, p2, lL, p3, p4, fq, p5, fr, fs, p6, lM int32
	var p7, p8, p9, qa, qb, qc, av, qd, qe, qf, qg, qh, dg, lN, lO, ft int32
	var aI, qi, dh, aw, qj, qk, ql, aJ, qm, qn, b5, di, qo, qp, qq, dj int32
	var fu, fv, fw, fx, lP, fy, fz, fA, fB, fC, fD, qr, lQ, lR, lS, lT int32
	var lU, lV, ao, lW, fE, b6, fF, fG, fH, ax, dk, lX, qs, lY, lZ, dl int32
	var aK, aL, V, qt, qu, bj, b7, dm, ap, fI, qv, l5, l6, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, qw, qx, qy, l7, l8, l9, fT, ma, aM int32
	var W, qz, mb, mc, md, fU, R, b8, aN, aO, b9, dn, ca, cb, me, mf int32
	var mg, mh, fV, aP, mi, mj, mk, ml, mm, mn, fW, mo, mp, mq, do, mr int32
	var ms, fX, fY, mt, ac, dp, bk, aQ, aR, aS, cc, fZ, mu, dq, dr, ds int32
	var dt, du, dv, dw, qA, qB, qC, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, qD, dx, dy, bl, dz, gc, dA, dB, dC, dD, dE, dF, dG int32
	var qE, dH, mv, mw, mx, gd, bm, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, qF, my, mz, mA, gt, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, qG, mB, qH, qI, qJ, qK, qL int32
	var qM, qN, mC, qO, qP, qQ, qR, qS, qT, qU, mD, qV, qW, bn, gJ, qX int32
	var mE, qY, qZ, q0, q1, q2, q3, q4, q5, mF, q6, q7, q8, q9, ra, rb int32
	var rc, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, rd, mG, re, rf, rg, rh, ri, rj, rk, mH, rl, rm, rn, ro, rp int32
	var rq, rr, mI, rs, rt, bo, g0, ru, mJ, rv, rw, rx, ry, rz, rA, rB int32
	var rC, mK, rD, rE, rF, rG, rH, rI, rJ, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, rK, mL, rL, rM, rN, rO, rP int32
	var rQ, rR, mM, rS, rT, rU, rV, rW, rX, rY, mN, rZ, r0, hh, r1, mO int32
	var mP, r2, r3, r4, r5, r6, r7, r8, r9, mQ, sa, sb, sc, sd, se, sf int32
	var sg, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, sh, mR, si, sj, sk, sl, sm, sn, so, mS, sp, sq, sr, ss, st int32
	var su, sv, mT, sw, sx, bp, hy, sy, mU, sz, sA, sB, sC, sD, sE, sF int32
	var sG, mV, sH, sI, sJ, sK, sL, sM, sN, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, sO, mW, sP, sQ, sR, sS, sT int32
	var sU, sV, mX, sW, sX, sY, sZ, s0, s1, s2, mY, s3, s4, bq, hP, s5 int32
	var mZ, s6, s7, s8, s9, ta, tb, tc, td, m0, te, tf, tg, th, ti, tj int32
	var tk, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var h5, tl, m1, tm, tn, to, tp, tq, tr, ts, m2, tt, tu, tv, tw, tx int32
	var ty, tz, m3, tA, tB, br, h6, tC, m4, tD, tE, tF, tG, tH, tI, tJ int32
	var tK, m5, tL, tM, tN, tO, tP, tQ, tR, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, tS, m6, tT, tU, tV, tW, tX int32
	var tY, tZ, m7, t0, t1, t2, t3, t4, t5, t6, m8, t7, t8, bs, io, t9 int32
	var m9, ua, ub, uc, ud, ue, uf, ug, uh, na, ui, uj, uk, ul, um, un int32
	var uo, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var iE, up, nb, uq, ur, us, ut, uu, uv, uw, nc, ux, uy, uz, uA, uB int32
	var uC, uD, nd, uE, uF, bt, iF, uG, ne, uH, uI, uJ, uK, uL, uM, uN int32
	var uO, nf, uP, uQ, uR, uS, uT, uU, uV, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, uW, ng, uX, uY, uZ, u0, u1 int32
	var u2, u3, nh, u4, u5, u6, u7, u8, u9, va, ni, vb, vc, bu, iG, vd int32
	var nj, ve, vf, vg, vh, vi, vj, vk, vl, nk, vm, vn, vo, vp, vq, vr int32
	var vs, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, vt, nl, vu, vv, vw, vx, vy, vz, vA, nm, vB, vC, vD, vE, vF int32
	var vG, vH, nn, vI, vJ, bv, iH, vK, no, vL, vM, vN, vO, vP, vQ, vR int32
	var vS, np, vT, vU, vV, vW, vX, vY, vZ, aq, X, cd, ce, aT, cf, bw int32
	var aU, cg, bx, aV, aW, aX, aY, ad, ay, v0, nq, nr, ee, aZ, az, by int32
	var v1, v2, bz, ch, ci, a0, iI, iJ, iK, iL, iM, iN, iO, iP, v3, v4 int32
	var v5, ns, iQ, iR, nt, iS, a1, v6, iT, cj, iU, nu, iV, ar, iW, v7 int32
	var nv, ck, iX, nw, v8, nx, ef, iY, iZ, v9, ny, eg, eh, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, bA, cv, cw, cx, cy, cz, wa, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, wb, nL, wc, wd, we, wf int32
	var wg, wh, wi, nM, wj, wk, wl, wm, wn, wo, wp, nN, wq, wr, bB, jg int32
	var ws, nO, wt, wu, wv, ww, wx, wy, wz, wA, nP, wB, wC, wD, wE, wF int32
	var wG, wH, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, wI, nQ, wJ, wK, wL, wM, wN, wO, wP, nR, wQ, wR, wS, wT int32
	var wU, wV, wW, nS, wX, wY, bC, jx, wZ, nT, w0, w1, w2, w3, w4, w5 int32
	var w6, w7, nU, w8, w9, xa, xb, xc, xd, xe, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, xf, ob, xg, xh, xi, xj int32
	var xk, xl, xm, oc, xn, xo, xp, xq, xr, xs, xt, od, xu, xv, bD, jy int32
	var xw, oe, xx, xy, xz, xA, xB, xC, xD, xE, of, xF, xG, xH, xI, xJ int32
	var xK, xL, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, xM, xN, xO, xP, xQ, xR, H, xS, xT, xU int32
	var cA, xV, xW, xX, xY, xZ, cB, ei, jz, jA, cC, og, oh, x0, cD, cE int64
	var jB, oi, oj, ok, ej, S, g, f, h, jC, aA, ol, om, jD, N, cF int64
	var P, jE, jF, ek, el, cG, bE, bF, jG, a2, on, x1, oo, x2, em, op int64
	var x3, oq, x4, or, os, jH, ot, ou, x5, ov, ow, ox, cH, jI, jJ, a3 int64
	var a4, a5, en, eo, ep, eq, er, es, oy, et, eu, ev, jK, bG, jL, jM int64
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, ks, aB, a6, a7, cI, x6, eH, kt, bH, bI, oz, oA int64
	var oB, cJ, cK, cL, cM, cN, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var oC, oD, oE, oF, oG, A, B, C, D, E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = qY, rv, r2, sz, s6, tD, ua, uH, ve, vL, wt, w0, xx
	T = 0
	cA = 0
	oH = m.G1
	if oH == 2 {
		goto q
	}
	bJ = l0
	aC = l1
	a8 = l2
	Y = l3
	ae = l4
	eI = T
	kE = T
	eJ = T
	eK = T
	eL = T
	kF = T
	cO = T
	bK = T
	eM = T
	eN = T
	cB = cA
	ei = cA
	jz = cA
	jA = cA
	cC = cA
r:
	o1 = m.G1
	if o1 == 2 {
		goto s
	}
	bL = T
t:
	o8 = m.G1
	if o8 == 0 {
		goto u
	}
	cP = kE
	bM = kF
v:
	pa = m.G1
	if pa == 0 {
		goto w
	}
	a9 = eI
	bO = cP
	eS = eJ
	cR = eK
	cS = eL
	cT = eM
	bP = eN
	cD = jz
	cE = jA
x:
	pb = m.G1
	if pb == 0 {
		goto y
	}
	eT = eS
	eU = cS
	cU = cO
	jB = ei
z:
	pc = m.G1
	if pc == 0 {
		goto A
	}
	kQ = cU
	oj = cB
	ok = cC
B:
	d = bJ
	e = aC
	Z = a8
	af = Y
	G = ae
	ag = a9
	kR = bO
	ah = eT
	aa = cR
	O = eU
	c = bM
	i = bL
	U = kQ
	kS = bK
	J = cT
	ab = bP
	ej = oj
	S = jB
	g = cD
	f = cE
	h = ok
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = m.G1
	if pd == 0 {
		goto D
	}
	as = kR
	cV = kS
E:
	pe = m.G1
	if pe == 0 {
		goto F
	}
	bQ = as
	ba = cV
	aA = ej
G:
	pf = m.G1
	if pf == 0 {
		goto H
	}
	cW = bQ
I:
	pg = m.G1
	if pg == 0 {
		goto J
	}
	c6 = Z
	aE = af
	aF = ag
	e3 = cW
	aG = ah
	e4 = aa
	e5 = U
	c7 = ba
	I = ab
	jD = aA
	N = S
K:
	pk = m.G1
	if pk == 0 {
		goto L
	}
	fc = c6
	fd = e3
	fe = e4
	ff = O
	fg = e5
M:
	pn = m.G1
	lj = 0
	if base.B2i32(pn == lj)|base.B2i32(i == lj) != 0 {
		goto N
	}
	lk = aF
O:
	ll = fc
	bT = aE
	c8 = fd
	bU = fe
	c9 = ff
	bV = fg
	bc = lk
P:
	pq = m.G1
	if pq == 0 {
		goto Q
	}
	fh = ll
	K = c7
	P = jD
R:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	L = c9
T:
	pv = m.G1
	if pv == 0 {
		goto U
	}
	lx = fh
	ly = bT
	lz = bc
	Q = c8
	aj = aG
	lA = bU
	ak = bV
	al = J
V:
	lB = lx
	lC = ly
	lD = G
	am = lz
	b0 = lA
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = m.G1
	if py == 0 {
		goto X
	}
	db = lB
	aH = lC
	an = lD
Y:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
aa:
	qh = m.G1
	if qh == 0 {
		goto ab
	}
	lO = db
	ft = am
	aI = b0
ac:
	qi = m.G1
	if qi == 0 {
		goto ad
	}
	dh = lO
	aw = aH
ae:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(i == 3) != 0 {
		goto af
	}
ag:
	ql = m.G1
	if ql == 0 {
		goto ah
	}
	b5 = dh
	di = ft
ai:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(i == 4) != 0 {
		goto aj
	}
ak:
	qq = m.G1
	if qq == 0 {
		cl = d
		cm = e
		cn = b5
		co = aw
		cp = an
		cq = di
		cr = Q
		cs = aj
		ct = aI
		cu = L
		bA = c
		cv = i
		cw = ak
		cx = K
		cy = al
		cz = I
		cJ = P
		cK = N
		cL = g
		cM = f
		cN = h
		goto b
	}
	dj = b5
	fu = aw
	fv = an
	fw = di
	fx = Q
	lP = aj
	fy = aI
	fz = L
	fA = ak
	fB = K
	fC = al
	fD = I
	jE = P
	jF = N
al:
	qr = m.G1
	if qr == 0 {
		goto am
	}
	lS = dj
	lT = lP
an:
	lU = lS
	lV = fu
	ao = fv
	lW = fw
	fE = fx
	b6 = lT
	fF = fy
	fG = fz
	fH = fA
	ax = fB
	dk = fC
	lX = fD
	ek = jE
	el = jF
ao:
	qs = m.G1
	if qs == 0 {
		goto ap
	}
	dl = lU
	aK = lV
	aL = lW
	V = lX
aq:
	qt = m.G1
	if qt == 0 {
		goto ar
	}
	fO = dl
	fP = fE
	fQ = fF
	fR = fG
	fS = fH
as:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(i == 5) != 0 {
		goto at
	}
	l7 = fR
au:
	l8 = fO
	l9 = aK
	fT = fP
	ma = fQ
	aM = fS
	W = l7
av:
	qz = m.G1
	if qz == 0 {
		goto aw
	}
	dq = l8
	dr = l9
	ds = aL
	dt = fT
	du = b6
	dv = ma
	dw = dk
	en = ek
	eo = el
	ep = g
ax:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(i == 6) != 0 {
		goto ay
	}
az:
	qC = m.G1
	if qC == 0 {
		cl = d
		cm = e
		cn = dq
		co = dr
		cp = ao
		cq = ds
		cr = dt
		cs = du
		ct = dv
		cu = W
		bA = c
		cv = i
		cw = aM
		cx = ax
		cy = dw
		cz = V
		cJ = en
		cK = eo
		cL = ep
		cM = f
		cN = h
		goto b
	}
	f0 = dq
	f1 = dr
	f2 = ao
	f3 = ds
	f4 = dt
	f5 = du
	f6 = dv
	f7 = W
	f8 = aM
	f9 = ax
	ga = dw
	gb = V
	eq = en
	er = eo
	es = ep
i:
	qD = m.G1
	if qD != 0 {
		goto aA
	}
	oy = er*es + eq
aB:
	dx = f0
	dy = f1
	bl = f2
	dz = f3
	gc = f4
	dA = f5
	dB = f6
	dC = f7
	dD = f8
	dE = f9
	dF = ga
	dG = gb
	et = eq
	eu = oy
	ev = es
j:
	qE = m.G1
	if qE == 0 {
		goto aC
	}
	mw = gc
	mx = dA
aD:
	gd = d
	bm = e
	ge = dx
	gf = dy
	gg = bl
	gh = dz
	gi = mw
	gj = mx
	gk = dB
	gl = dC
	gm = c
	gn = i
	gp = dD
	gq = dE
	gr = dF
	gs = dG
	jK = et
	bG = eu
	jL = ev
	jM = f
	jN = h
aE:
	qF = m.G1
	if qF == 0 {
		goto aF
	}
	gt = gd
	gu = bm
	gv = ge
	gw = gf
	gx = gg
	gy = gh
	gz = gi
	gA = gj
	gB = gk
	gC = gl
	gD = gm
	gE = gn
	gF = gp
	gG = gq
	gH = gr
	gI = gs
	jO = jK
	jP = bG
	jQ = jL
	jR = jM
	jS = jN
aG:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(gE == 7) != 0 {
		goto aH
	}
aI:
	rc = m.G1
	if rc == 0 {
		goto aJ
	}
	gK = gt
	gL = gu
	gM = gv
	gN = gw
	gO = gx
	gP = gy
	gQ = gz
	gR = gA
	gS = gB
	gT = gC
	gU = gD
	gV = gE
	gW = gF
	gX = gG
	gY = gH
	gZ = gI
	jT = jO
	jU = jP
	jV = jQ
	jW = jR
	jX = jS
aK:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(gV == 8) != 0 {
		goto aL
	}
aM:
	rJ = m.G1
	if rJ == 0 {
		goto aN
	}
	g1 = gK
	g2 = gL
	g3 = gM
	g4 = gN
	g5 = gO
	g6 = gP
	g7 = gQ
	g8 = gR
	g9 = gS
	ha = gT
	hb = gU
	hc = gV
	hd = gW
	he = gX
	hf = gY
	hg = gZ
	jY = jT
	jZ = jU
	j0 = jV
	j1 = jW
	j2 = jX
aO:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(hc == 9) != 0 {
		goto aP
	}
aQ:
	sg = m.G1
	if sg == 0 {
		goto aR
	}
	hi = g1
	hj = g2
	hk = g3
	hl = g4
	hm = g5
	hn = g6
	ho = g7
	hp = g8
	hq = g9
	hr = ha
	hs = hb
	ht = hc
	hu = hd
	hv = he
	hw = hf
	hx = hg
	j3 = jY
	j4 = jZ
	j5 = j0
	j6 = j1
	j7 = j2
aS:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(ht == 10) != 0 {
		goto aT
	}
aU:
	sN = m.G1
	if sN == 0 {
		goto aV
	}
	hz = hi
	hA = hj
	hB = hk
	hC = hl
	hD = hm
	hE = hn
	hF = ho
	hG = hp
	hH = hq
	hI = hr
	hJ = hs
	hK = ht
	hL = hu
	hM = hv
	hN = hw
	hO = hx
	j8 = j3
	j9 = j4
	ka = j5
	kb = j6
	kc = j7
aW:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(hK == 11) != 0 {
		goto aX
	}
aY:
	tk = m.G1
	if tk == 0 {
		goto aZ
	}
	hQ = hz
	hR = hA
	hS = hB
	hT = hC
	hU = hD
	hV = hE
	hW = hF
	hX = hG
	hY = hH
	hZ = hI
	h0 = hJ
	h1 = hK
	h2 = hL
	h3 = hM
	h4 = hN
	h5 = hO
	kd = j8
	ke = j9
	kf = ka
	kg = kb
	kh = kc
a0:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(h1 == 12) != 0 {
		goto a1
	}
a2:
	tR = m.G1
	if tR == 0 {
		goto a3
	}
	h7 = hQ
	h8 = hR
	h9 = hS
	ia = hT
	ib = hU
	ic = hV
	id = hW
	ie = hX
	ig = hY
	ih = hZ
	ii = h0
	ij = h1
	ik = h2
	il = h3
	im = h4
	in = h5
	ki = kd
	kj = ke
	kk = kf
	kl = kg
	km = kh
a4:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(ij == 13) != 0 {
		goto a5
	}
a6:
	uo = m.G1
	if uo == 0 {
		goto a7
	}
	ip = h7
	iq = h8
	ir = h9
	is = ia
	it = ib
	iu = ic
	iv = id
	iw = ie
	ix = ig
	iy = ih
	iz = ii
	iA = ij
	iB = ik
	iC = il
	iD = im
	iE = in
	kn = ki
	ko = kj
	kp = kk
	kq = kl
	kr = km
a8:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(iA == 14) != 0 {
		goto a9
	}
ba:
	uV = m.G1
	if uV == 0 {
		goto bb
	}
	dI = ip
	dJ = iq
	dK = ir
	dL = is
	dM = it
	dN = iu
	dO = iv
	dP = iw
	dQ = ix
	dR = iy
	dS = iz
	dT = iA
	dU = iB
	dV = iC
	dW = iD
	dX = iE
	ew = kn
	ex = ko
	ey = kp
	ez = kq
	eA = kr
k:
	uW = m.G1
	if base.B2i32(uW == 0)|base.B2i32(dT == 15) != 0 {
		goto bc
	}
bd:
	vs = m.G1
	if vs == 0 {
		goto be
	}
	dY = dI
	dZ = dJ
	d0 = dK
	d1 = dL
	d2 = dM
	d3 = dN
	d4 = dO
	d5 = dP
	d6 = dQ
	d7 = dR
	d8 = dS
	d9 = dT
	ea = dU
	eb = dV
	ec = dW
	ed = dX
	eB = ew
	eC = ex
	eD = ey
	eE = ez
	eF = eA
l:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(d9 == 16) != 0 {
		goto bf
	}
bg:
	vZ = m.G1
	if vZ == 0 {
		goto bh
	}
	aq = dY
	X = dZ
	cd = d0
	ce = d1
	aT = d2
	cf = d3
	bw = d4
	aU = d5
	cg = d6
	bx = d7
	aV = d8
	aW = d9
	aX = ea
	aY = eb
	ad = ec
	ay = ed
	eG = eB
	ks = eC
	aB = eD
	a6 = eE
	a7 = eF
m:
	v0 = m.G1
	if v0 == 0 {
		goto bi
	}
	ee = cd
	aZ = ce
	az = cf
	by = cg
	kt = eG
	bH = ks
bj:
	v1 = m.G1
	if v1 == 0 {
		goto bk
	}
	iM = ee
	iN = bw
	iO = aU
	iP = bx
bl:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(aW == 17) != 0 {
		goto bm
	}
	ns = aZ
bn:
	iQ = iM
	iR = iN
	nt = iO
	iS = iP
	a1 = ns
bo:
	v6 = m.G1
	if v6 == 0 {
		goto bp
	}
	nF = aq
	nG = iQ
	nH = aT
	nI = az
	nJ = iR
	nK = nt
	oB = kt
bq:
	cl = nF
	cm = X
	cn = nG
	co = a1
	cp = nH
	cq = nI
	cr = nJ
	cs = nK
	ct = by
	cu = iS
	bA = aV
	cv = aW
	cw = aX
	cx = aY
	cy = ad
	cz = ay
	cJ = oB
	cK = bH
	cL = aB
	cM = a6
	cN = a7
b:
	wa = m.G1
	if wa == 0 {
		goto br
	}
	i0 = cl
	i1 = cm
	i2 = cn
	i3 = co
	i4 = cp
	i5 = cq
	i6 = cr
	i7 = cs
	i8 = ct
	i9 = cu
	ja = bA
	jb = cv
	jc = cw
	jd = cx
	je = cy
	jf = cz
	ku = cJ
	kv = cK
	kw = cL
	kx = cM
	ky = cN
bs:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(jb == 18) != 0 {
		goto bt
	}
bu:
	wH = m.G1
	if wH == 0 {
		goto bv
	}
	jh = i0
	ji = i1
	jj = i2
	jk = i3
	jl = i4
	jm = i5
	jn = i6
	jo = i7
	jp = i8
	jq = i9
	jr = ja
	js = jb
	jt = jc
	ju = jd
	jv = je
	jw = jf
	kz = ku
	kA = kv
	kB = kw
	kC = kx
	kD = ky
bw:
	wI = m.G1
	if base.B2i32(wI == 0)|base.B2i32(js == 19) != 0 {
		goto bx
	}
by:
	xe = m.G1
	if xe == 0 {
		goto bz
	}
	nV = jh
	nW = ji
	nX = jj
	nY = jk
	nZ = jl
	n0 = jm
	n1 = jn
	n2 = jo
	n3 = jp
	n4 = jq
	n5 = jr
	n6 = js
	n7 = jt
	n8 = ju
	n9 = jv
	oa = jw
	oC = kz
	oD = kA
	oE = kB
	oF = kC
	oG = kD
bA:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(n6 == 20) != 0 {
		goto bB
	}
bC:
	xL = m.G1
	if xL == 0 {
		goto bD
	}
	m.StepsLeft = b
	return
q:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 100
	oL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = *(*int32)(unsafe.Add(a, uint32(F)))
	oN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	oP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	oQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	oR = *(*int32)(unsafe.Add(a, uint32(F)+24))
	oS = *(*int32)(unsafe.Add(a, uint32(F)+28))
	xV = *(*int64)(unsafe.Add(a, uint32(F)+32))
	oT = *(*int32)(unsafe.Add(a, uint32(F)+40))
	oU = *(*int32)(unsafe.Add(a, uint32(F)+44))
	xW = *(*int64)(unsafe.Add(a, uint32(F)+48))
	oV = *(*int32)(unsafe.Add(a, uint32(F)+56))
	oW = *(*int32)(unsafe.Add(a, uint32(F)+60))
	oX = *(*int32)(unsafe.Add(a, uint32(F)+64))
	oY = *(*int32)(unsafe.Add(a, uint32(F)+68))
	oZ = *(*int32)(unsafe.Add(a, uint32(F)+72))
	xX = *(*int64)(unsafe.Add(a, uint32(F)+76))
	xY = *(*int64)(unsafe.Add(a, uint32(F)+84))
	xZ = *(*int64)(unsafe.Add(a, uint32(F)+92))
	o0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bJ = oM
	aC = o0
	a8 = oN
	Y = oO
	ae = oP
	eI = oQ
	kE = oR
	eJ = oS
	eK = oT
	eL = oU
	kF = oV
	cO = oW
	bK = oX
	eM = oY
	eN = oZ
	cB = xV
	ei = xW
	jz = xX
	jA = xY
	cC = xZ
	goto r
a:
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = z
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ + 4
	xR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(H)+76)) = C
	*(*int64)(unsafe.Add(a, uint32(H)+84)) = D
	*(*int64)(unsafe.Add(a, uint32(H)+92)) = E
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 100
	m.StepsLeft = b
	return
s:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 4
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	bL = o7
	goto t
u:
	o9 = m.G0
	kG = o9 - 528
	m.G0 = kG
	cP = base.B2i32(uint32(ae) <= uint32(Y))
	bM = kG
	goto v
w:
	if cP == 0 {
		goto bE
	}
	kI = eI
	kJ = cP
	kK = eJ
	kL = eK
	kM = eM
bF:
	og = 0
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = og
	*(*int64)(unsafe.Add(a, uint32(aC))) = og
	cl = bJ
	cm = aC
	cn = a8
	co = Y
	cp = ae
	cq = kI
	cr = kJ
	cs = kK
	ct = kL
	cu = eL
	bA = bM
	cv = bL
	cw = cO
	cx = bK
	cy = kM
	cz = eN
	cJ = cB
	cK = ei
	cL = jz
	cM = jA
	cN = cC
	goto b
n:
	oh = base.I64_extend_i32_u(a8)
	x0 = base.I64_div_u_s(int64(-1), oh)
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[54]))))
	a9 = cQ
	bO = eO
	eS = bN
	cR = eP
	cS = base.B2i32(kN == 255)
	cT = eQ
	bP = kN
	cD = oh
	cE = x0
	goto x
bE:
	eO = ae - Y
	cQ = 0
	eP = eO
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = Y + cQ
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	switch bN - 46 {
	case 0, 2:
		goto bH
	case 1:
		goto n
	default:
	}
	if bN != 95 {
		goto n
	}
bH:
	kH = eP + 3
	eR = cQ + 1
	if eR+Y != ae {
		cQ = eR
		eP = kH
		goto bG
	}
	kI = eR
	kJ = eO
	kK = bN
	kL = kH
	kM = eQ
	goto bF
y:
	if cS != 0 {
		gt = bJ
		gu = aC
		gv = a8
		gw = Y
		gx = ae
		gy = a9
		gz = bO
		gA = eS
		gB = cR
		gC = cS
		gD = bM
		gE = bL
		gF = cO
		gG = bK
		gH = cT
		gI = bP
		jO = cB
		jP = ei
		jQ = cD
		jR = cE
		jS = cC
		goto aG
	}
	kO = Y + a9
	kP = kO + 1
	eT = kP
	eU = kO
	cU = base.B2i32(uint32(ae) <= uint32(kP))
	jB = base.I64_extend_i32_u(bP)
	goto z
A:
	if cU != 0 {
		gd = bJ
		bm = aC
		ge = a8
		gf = Y
		gg = ae
		gh = a9
		gi = bO
		gj = eT
		gk = cR
		gl = eU
		gm = bM
		gn = bL
		gp = cU
		gq = bK
		gr = cT
		gs = bP
		jK = cB
		bG = jB
		jL = cD
		jM = cE
		jN = cC
		goto aE
	}
	oi = cD * cE
	kQ = bO - a9
	oj = oi
	ok = oi ^ -1
	goto B
D:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	as = kT
	cV = base.B2i32(kT == 46)
	goto E
F:
	if cV != 0 {
		dx = Z
		dy = af
		bl = G
		dz = ag
		gc = as
		dA = ah
		dB = aa
		dC = O
		dD = U
		dE = cV
		dF = J
		dG = ab
		et = ej
		eu = S
		ev = g
		goto j
	}
	eV = base.B2i32(as == 95)
	if as == 95 {
		dx = Z
		dy = af
		bl = G
		dz = ag
		gc = as
		dA = ah
		dB = aa
		dC = O
		dD = U
		dE = eV
		dF = J
		dG = ab
		et = ej
		eu = S
		ev = g
		goto j
	}
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[54]))))
	if jC == 255 {
		gK = d
		gL = e
		gM = Z
		gN = af
		gO = G
		gP = ag
		gQ = as
		gR = ah
		gS = aa
		gT = O
		gU = c
		gV = i
		gW = U
		gX = eV
		gY = J
		gZ = ab
		jT = jC
		jU = S
		jV = g
		jW = f
		jX = h
		goto aK
	}
	bQ = base.B2i32(uint64(f) < uint64(S))
	ba = eV
	aA = jC
	goto G
H:
	if bQ == 0 {
		goto bI
	}
bJ:
	cW = base.B2i32(uint32(G) <= uint32(J))
	goto I
bI:
	if S != f {
		f0 = Z
		f1 = af
		f2 = G
		f3 = ag
		f4 = bQ
		f5 = ah
		f6 = aa
		f7 = O
		f8 = U
		f9 = ba
		ga = J
		gb = ab
		eq = aA
		er = S
		es = g
		goto i
	}
	if uint64(aA) <= uint64(h) {
		f0 = Z
		f1 = af
		f2 = G
		f3 = ag
		f4 = bQ
		f5 = ah
		f6 = aa
		f7 = O
		f8 = U
		f9 = ba
		ga = J
		gb = ab
		eq = aA
		er = S
		es = g
		goto i
	}
	goto bJ
J:
	if cW != 0 {
		dj = Z
		fu = af
		fv = G
		fw = ag
		fx = cW
		lP = ah
		fy = aa
		fz = O
		fA = U
		fB = ba
		fC = J
		fD = ab
		jE = aA
		jF = S
		goto al
	}
	kU = 0
	if uint32(ag+(af-G)) <= 4294967292 {
		goto bK
	}
	k1 = J
	k2 = kU
	k3 = U
	k4 = ba
bL:
	k5 = aa & 3
	eZ = k1
	k6 = k2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	k8 = base.B2i32(k7 != 95)
	k9 = k8 & base.B2i32(k7 != 46)
	la = k6 + k9
	lb = 1
	lc = eZ + lb
	e0 = k5 - lb
	if e0 != 0 {
		k5 = e0
		eZ = lc
		k6 = la
		goto bM
	}
	e1 = k9
	e2 = e0
	c2 = lc
	aD = la
	c3 = k8
	c4 = k3
	c5 = k4
bN:
	pi = base.B2i32(Z != 10)
	if Z != 10 {
		aq = d
		X = e
		cd = pi
		ce = e1
		aT = G
		cf = e2
		bw = c2
		aU = aD
		cg = c3
		bx = O
		aV = c
		aW = i
		aX = c4
		aY = c5
		ad = J
		ay = ab
		eG = aA
		ks = S
		aB = g
		a6 = f
		a7 = h
		goto m
	}
	pj = base.B2i32(uint32(aD) < 2017)
	if uint32(aD) < 2017 {
		lU = pj
		lV = e1
		ao = G
		lW = e2
		fE = c2
		b6 = aD
		fF = c3
		fG = O
		fH = c4
		ax = c5
		dk = J
		lX = ab
		ek = aA
		el = S
		goto ao
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = ld
	ol = base.I64_div_u_s(base.I64_extend_i32_u(aD)+8, int64(9))
	om = int64(uint64(ol*30618) >> 15)
	le = 2
	lf = base.I32_wrap_i64(om) + le
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = base.B2i32(lg == ld)
	aE = lf << (uint(le) % 32)
	aF = lg
	e3 = c2
	aG = aD
	e4 = c3
	e5 = c4
	c7 = c5
	I = lf
	jD = om
	N = ol
	goto K
bK:
	cX = U & 3
	eW = U & -4
	eX = 0
	kV = kU
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = eX + O
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	cZ = 95
	c0 = 46
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cY+1))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cY+2))))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+3))))
	k0 = base.B2i32(kZ != cZ) & base.B2i32(kZ != c0)
	eY = base.B2i32(kY != cZ)&base.B2i32(kY != c0) + (base.B2i32(kX != cZ)&base.B2i32(kX != c0) + (kV + base.B2i32(kW != cZ)&base.B2i32(kW != c0))) + k0
	c1 = eX + 4
	if eW != c1 {
		eX = c1
		kV = eY
		goto bO
	}
	ph = base.B2i32(cX == 0)
	if cX == 0 {
		e1 = c1
		e2 = k0
		c2 = ph
		aD = eY
		c3 = aa
		c4 = eW
		c5 = cX
		goto bN
	}
	k1 = c1 + O
	k2 = eY
	k3 = eW
	k4 = cX
	goto bL
L:
	if c6 != 0 {
		e7 = c6
		e8 = e3
		e9 = e4
		fa = O
		fb = e5
		goto c
	}
	pl = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bR = pl - bb
	bS = aF + bb
	ai = (-12 - bS) & 3
	e6 = base.B2i32(uint32(bR) < uint32(ai))
	if uint32(bR) < uint32(ai) {
		e7 = bR
		e8 = bb
		e9 = ai
		fa = bS
		fb = e6
		goto c
	}
	pm = base.B2i32(uint32(bR-ai) < uint32(aE))
	if uint32(bR-ai) < uint32(aE) {
		e7 = pm
		e8 = bb
		e9 = ai
		fa = bS
		fb = e6
		goto c
	}
	lh = ai + (aE + bb)
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = lh
	li = bS + 12
	ll = li
	bT = lh
	c8 = bb
	bU = ai
	c9 = bS
	bV = e6
	bc = ai + li
	goto P
c:
	fc = e7
	fd = e8
	fe = e9
	ff = fa
	fg = fb
	goto M
N:
	m.StepsLeft = b - 1
	po = Fn9176(m, d, aE, 4)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		j = d
		k = e
		l = fc
		n = aE
		o = G
		p = aF
		q = fd
		r = aG
		s = fe
		t = ff
		u = c
		v = fg
		w = c7
		x = J
		y = I
		A = jD
		B = N
		C = g
		D = f
		E = h
		z = 0
		goto a
	}
	lk = po
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = bc
	cF = N + base.I64_extend_i32_u(I)*12
	pr = base.B2i32(1073740800 <= uint64(cF))
	if 1073740800 <= uint64(cF) {
		g1 = d
		g2 = e
		g3 = pr
		g4 = bT
		g5 = G
		g6 = bc
		g7 = c8
		g8 = aG
		g9 = bU
		ha = c9
		hb = c
		hc = i
		hd = bV
		he = c7
		hf = J
		hg = I
		jY = cF
		jZ = N
		j0 = g
		j1 = f
		j2 = h
		goto aO
	}
	lm = base.I32_wrap_i64(cF) << 2
	fh = lm
	K = lm + 4096
	P = cF
	goto R
S:
	m.StepsLeft = b - 1
	pt = Fn4586(m, K)
	a = m.M
	b = m.StepsLeft
	ln = 1
	pu = m.G1
	if pu == ln {
		j = d
		k = e
		l = fh
		n = bT
		o = G
		p = bc
		q = c8
		r = aG
		s = bU
		t = c9
		u = c
		v = bV
		w = K
		x = J
		y = I
		A = P
		B = N
		C = g
		D = f
		E = h
		z = ln
		goto a
	}
	L = pt
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = L + K
	at = base.I32_wrap_i64(N)
	pw = base.B2i32(uint32(K>>2) < uint32(at))
	if uint32(K>>2) < uint32(at) {
		hi = d
		hj = e
		hk = pw
		hl = bT
		hm = G
		hn = bc
		ho = at
		hp = aG
		hq = bU
		hr = L
		hs = c
		ht = i
		hu = bV
		hv = K
		hw = J
		hx = I
		j3 = P
		j4 = N
		j5 = g
		j6 = f
		j7 = h
		goto aS
	}
	lo = 9
	lp = base.I32_rem_u_s(aG, lo)
	if lp != 0 {
		goto bP
	}
	lq = lo
bQ:
	bd = L + at<<2
	lr = 0
	be = at
	bW = lr
	bf = lq
	bX = lr
	da = J
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if fi == 46 {
		bg = be
		bh = bW
		bi = bf
		bY = bX
		goto d
	}
	if fi == 95 {
		bg = be
		bh = bW
		bi = bf
		bY = bX
		goto d
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+uint32(_consts[54]))))
	if fj == 255 {
		hz = d
		hA = e
		hB = be
		hC = bW
		hD = G
		hE = fj
		hF = at
		hG = bf
		hH = bX
		hI = L
		hJ = c
		hK = i
		hL = bd
		hM = K
		hN = da
		hO = I
		j8 = P
		j9 = N
		ka = g
		kb = f
		kc = h
		goto aW
	}
	ls = fj + bW*10
	lt = bX + 1
	if lt != bf {
		bg = be
		bh = ls
		bi = bf
		bY = lt
		goto d
	}
	lu = be - 1
	*(*int32)(unsafe.Add(a, uint32(L+lu<<2))) = ls
	lv = 0
	bg = lu
	bh = lv
	bi = 9
	bY = lv
d:
	bZ = da + 1
	px = base.B2i32(bZ != G)
	if bZ != G {
		be = bg
		bW = bh
		bf = bi
		bX = bY
		da = bZ
		goto bR
	}
	if bg != 0 {
		hQ = d
		hR = e
		hS = bg
		hT = bh
		hU = G
		hV = px
		hW = at
		hX = bi
		hY = bY
		hZ = L
		h0 = c
		h1 = i
		h2 = bd
		h3 = K
		h4 = bZ
		h5 = I
		kd = P
		ke = N
		kf = g
		kg = f
		kh = h
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1000000000
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	lw = bd + 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = lw
	lx = lw
	ly = bh
	lz = c
	Q = at
	aj = bi
	lA = 2
	ak = bd
	al = bZ
	goto V
bP:
	lq = lp
	goto bQ
X:
	pz = *(*int32)(unsafe.Add(a, uint32(am)))
	b1 = pz << 1
	lE = *(*int32)(unsafe.Add(a, uint32(c)+516))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	pA = base.B2i32(uint32((lE-b2)>>2) < uint32(b1))
	if uint32((lE-b2)>>2) < uint32(b1) {
		h7 = d
		h8 = e
		h9 = pA
		ia = b2
		ib = b1
		ic = am
		id = Q
		ie = aj
		ig = b0
		ih = L
		ii = c
		ij = i
		ik = ak
		il = K
		im = al
		in = I
		ki = P
		kj = N
		kk = g
		kl = f
		km = h
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(am+12))) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = b2 + b1<<2
	db = c + 512
	aH = am + 8
	an = b1
	goto Y
Z:
	b3 = 0
	pC = m.G1
	if pC == 2 {
		goto bS
	}
	b4 = aH
	dc = am
	dd = am
	fk = db
	lF = b3
	lG = b3
	lH = b3
	lI = b3
bT:
	pP = m.G1
	if pP == 2 {
		goto bU
	}
	lJ = b3
bV:
	pW = m.G1
	if pW == 0 {
		goto bW
	}
	de = dc
	df = dd
	fm = lF
	fn = lG
	fo = lH
	fp = lI
bX:
	p2 = m.G1
	lL = 0
	if base.B2i32(p2 == lL)|base.B2i32(lJ == lL) != 0 {
		goto bY
	}
bZ:
	p4 = m.G1
	if p4 == 0 {
		goto b0
	}
e:
	qg = m.G1
	if qg == 1 {
		j = d
		k = e
		l = db
		n = aH
		o = an
		p = am
		q = Q
		r = aj
		s = b0
		t = L
		u = c
		v = ak
		w = K
		x = al
		y = I
		A = P
		B = N
		C = g
		D = f
		E = h
		z = 2
		goto a
	}
	goto aa
bS:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 32
	pG = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(au)))
	pI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	pK = *(*int32)(unsafe.Add(a, uint32(au)+12))
	pL = *(*int32)(unsafe.Add(a, uint32(au)+16))
	pM = *(*int32)(unsafe.Add(a, uint32(au)+20))
	pN = *(*int32)(unsafe.Add(a, uint32(au)+24))
	pO = *(*int32)(unsafe.Add(a, uint32(au)+28))
	b4 = pH
	dc = pI
	dd = pJ
	fk = pK
	lF = pO
	lG = pL
	lH = pM
	lI = pN
	goto bT
b1:
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = 0
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 4
	qc = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = fn
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = fo
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = fp
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = fm
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 32
	goto e
bU:
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS - 4
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	lJ = pV
	goto bV
bW:
	fl = 4
	lK = b4 + fl
	pX = *(*int32)(unsafe.Add(a, uint32(lK)))
	pY = *(*int32)(unsafe.Add(a, uint32(dc+fl)))
	pZ = *(*int32)(unsafe.Add(a, uint32(dd+fl)))
	p0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	p1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = p1
	df = p0
	fm = pZ
	fn = lK
	fo = pX
	fp = pY
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn9340(m, fo, fp, de, fm, df, fk)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		goto b1
	}
	goto bZ
b0:
	fq = de + df
	if fq != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	goto e
b2:
	p5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	fr = fq
	fs = p5 + fq<<2 - 4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if p6 != 0 {
		goto b5
	}
	lM = fr - 1
	if lM != 0 {
		fr = lM
		fs = fs - 4
		goto b4
	}
	goto b3
b5:
	*(*int32)(unsafe.Add(a, uint32(b4))) = fr
	goto e
ab:
	dg = b0 << 1
	lN = base.B2i32(uint32(dg) < uint32(Q))
	if uint32(dg) < uint32(Q) {
		lB = lN
		lC = aH
		lD = an
		am = aH
		b0 = dg
		goto W
	}
	lO = lN
	ft = aH
	aI = dg
	goto ac
ad:
	dh = c + 520
	aw = c + 512
	goto ae
af:
	m.StepsLeft = b - 1
	Fn9345(m, dh, Q, L, c, aw)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		j = d
		k = e
		l = dh
		n = aw
		o = an
		p = ft
		q = Q
		r = aj
		s = aI
		t = L
		u = c
		v = ak
		w = K
		x = al
		y = I
		A = P
		B = N
		C = g
		D = f
		E = h
		z = 3
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4609(m, L)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+520))
	qm = base.B2i32(uint32(aJ) < 3)
	if uint32(aJ) < 3 {
		dI = d
		dJ = e
		dK = qm
		dL = aw
		dM = an
		dN = aJ
		dO = Q
		dP = aj
		dQ = aI
		dR = L
		dS = c
		dT = i
		dU = ak
		dV = K
		dW = al
		dX = I
		ew = P
		ex = N
		ey = g
		ez = f
		eA = h
		goto k
	}
	qn = base.B2i32(uint32(I) < uint32(aJ))
	if uint32(I) < uint32(aJ) {
		dI = d
		dJ = e
		dK = qn
		dL = aw
		dM = an
		dN = aJ
		dO = Q
		dP = aj
		dQ = aI
		dR = L
		dS = c
		dT = i
		dU = ak
		dV = K
		dW = al
		dX = I
		ew = P
		ex = N
		ey = g
		ez = f
		eA = h
		goto k
	}
	b5 = c + 520
	di = aJ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn9346(m, d, e, b5, I)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		j = d
		k = e
		l = b5
		n = aw
		o = an
		p = di
		q = Q
		r = aj
		s = aI
		t = L
		u = c
		v = ak
		w = K
		x = al
		y = I
		A = P
		B = N
		C = g
		D = f
		E = h
		z = 4
		goto a
	}
	goto ak
am:
	lQ = 0
	lR = base.B2i32(dj != 10)
	if dj != 10 {
		aq = d
		X = e
		cd = lR
		ce = fu
		aT = fv
		cf = fw
		bw = fx
		aU = lQ
		cg = fy
		bx = fz
		aV = c
		aW = i
		aX = fA
		aY = fB
		ad = fC
		ay = fD
		eG = jE
		ks = jF
		aB = g
		a6 = f
		a7 = h
		goto m
	}
	lS = lR
	lT = lQ
	goto an
ap:
	lY = int32(uint32(b6*3402)>>15) + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(lZ == 0)
	aK = lY << 2
	aL = lZ
	V = lY
	goto aq
ar:
	if dl != 0 {
		fJ = dl
		fK = fE
		fL = fF
		fM = fG
		fN = fH
		goto f
	}
	qu = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	b7 = qu - bj
	dm = aL + bj
	ap = (-12 - dm) & 3
	fI = base.B2i32(uint32(b7) < uint32(ap))
	if uint32(b7) < uint32(ap) {
		fJ = b7
		fK = bj
		fL = ap
		fM = dm
		fN = fI
		goto f
	}
	qv = base.B2i32(uint32(b7-ap) < uint32(aK))
	if uint32(b7-ap) < uint32(aK) {
		fJ = qv
		fK = bj
		fL = ap
		fM = dm
		fN = fI
		goto f
	}
	l5 = ap + (aK + bj)
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = l5
	l6 = dm + 12
	l8 = l6
	l9 = l5
	fT = bj
	ma = ap
	aM = fI
	W = ap + l6
	goto av
f:
	fO = fJ
	fP = fK
	fQ = fL
	fR = fM
	fS = fN
	goto as
at:
	m.StepsLeft = b - 1
	qx = Fn9176(m, d, aK, 4)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		j = d
		k = e
		l = fO
		n = aK
		o = ao
		p = aL
		q = fP
		r = b6
		s = fQ
		t = fR
		u = c
		v = fS
		w = ax
		x = dk
		y = V
		A = ek
		B = el
		C = g
		D = f
		E = h
		z = 5
		goto a
	}
	l7 = qx
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	mb = 9
	mc = base.I32_rem_u_s(b6&65535, mb)
	if mc != 0 {
		goto b6
	}
	md = mb
b7:
	fU = 0
	R = fU
	b8 = fU
	aN = fT
	aO = md
	b9 = fU
	dn = dk
	cG = ek
	bE = el
	bF = g
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if ca == 46 {
		ac = R
		dp = b8
		bk = ca
		aQ = aN
		aR = aO
		aS = b9
		a3 = cG
		a4 = bE
		a5 = bF
		goto g
	}
	if ca == 95 {
		ac = R
		dp = b8
		bk = ca
		aQ = aN
		aR = aO
		aS = b9
		a3 = cG
		a4 = bE
		a5 = bF
		goto g
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[54]))))
	if cb == 255 {
		ip = d
		iq = e
		ir = R
		is = b8
		it = ao
		iu = cb
		iv = aN
		iw = aO
		ix = b9
		iy = W
		iz = c
		iA = i
		iB = aM
		iC = ax
		iD = dn
		iE = V
		kn = cG
		ko = bE
		kp = bF
		kq = f
		kr = h
		goto a8
	}
	me = cb + b8*10
	mf = b9 + 1
	if mf != aO {
		ac = R
		dp = me
		bk = cb
		aQ = aN
		aR = aO
		aS = mf
		a3 = cG
		a4 = bE
		a5 = bF
		goto g
	}
	jG = base.I64_extend_i32_u(me)
	if R == 0 {
		fX = cb
		fY = aN
		cH = jG
		jI = bE
		jJ = bF
		goto o
	}
	mg = R & 3
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[55]))))
	mh = 0
	if 4 <= uint32(R) {
		goto b9
	}
	mo = aN
	mp = mh
	ot = jG
ca:
	mq = mg
	do = W + mp<<2
	ou = ot
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(do))))
	ov = a2 * x5
	ow = ov + ou
	*(*uint32)(unsafe.Add(a, uint32(do))) = uint32(ow)
	mr = do + 4
	ox = int64(uint64(ow) >> 32)
	ms = mq - 1
	if ms != 0 {
		mq = ms
		do = mr
		ou = ox
		goto cb
	}
	fX = mr
	fY = mo
	cH = ox
	jI = a2
	jJ = ov
o:
	if cH != 0 {
		goto cc
	}
	mt = R
cd:
	ac = mt
	dp = 0
	bk = fX
	aQ = fY
	aR = 9
	aS = 0
	a3 = cH
	a4 = jI
	a5 = jJ
g:
	cc = dn + 1
	if cc != ao {
		R = ac
		b8 = dp
		aN = aQ
		aO = aR
		b9 = aS
		dn = cc
		cG = a3
		bE = a4
		bF = a5
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	fZ = base.B2i32(uint32(ac) < 3)
	if uint32(ac) < 3 {
		dY = d
		dZ = e
		d0 = ac
		d1 = fZ
		d2 = ao
		d3 = bk
		d4 = aQ
		d5 = aR
		d6 = aS
		d7 = W
		d8 = c
		d9 = i
		ea = aM
		eb = ax
		ec = cc
		ed = V
		eB = a3
		eC = a4
		eD = a5
		eE = f
		eF = h
		goto l
	}
	mu = base.B2i32(uint32(V) < uint32(ac))
	if uint32(V) < uint32(ac) {
		dY = d
		dZ = e
		d0 = mu
		d1 = fZ
		d2 = ao
		d3 = bk
		d4 = aQ
		d5 = aR
		d6 = aS
		d7 = W
		d8 = c
		d9 = i
		ea = aM
		eb = ax
		ec = cc
		ed = V
		eB = a3
		eC = a4
		eD = a5
		eE = f
		eF = h
		goto l
	}
	dq = mu
	dr = fZ
	ds = bk
	dt = aQ
	du = aR
	dv = aS
	dw = cc
	en = a3
	eo = a4
	ep = a5
	goto ax
b6:
	md = mc
	goto b7
b9:
	fV = R & -4
	aP = W
	mi = mh
	on = jG
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int64(*(*uint32)(unsafe.Add(a, uint32(aP))))
	oo = a2*x1 + on
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(oo)
	mj = 4
	mk = aP + mj
	x2 = int64(*(*uint32)(unsafe.Add(a, uint32(mk))))
	em = 32
	op = a2*x2 + int64(uint64(oo)>>(uint(em)%64))
	*(*uint32)(unsafe.Add(a, uint32(mk))) = uint32(op)
	ml = aP + 8
	x3 = int64(*(*uint32)(unsafe.Add(a, uint32(ml))))
	oq = a2*x3 + int64(uint64(op)>>(uint(em)%64))
	*(*uint32)(unsafe.Add(a, uint32(ml))) = uint32(oq)
	mm = aP + 12
	x4 = int64(*(*uint32)(unsafe.Add(a, uint32(mm))))
	or = a2 * x4
	os = or + int64(uint64(oq)>>(uint(em)%64))
	*(*uint32)(unsafe.Add(a, uint32(mm))) = uint32(os)
	jH = int64(uint64(os) >> (uint(em) % 64))
	mn = aP + 16
	fW = mi + mj
	if fW != fV {
		aP = mn
		mi = fW
		on = jH
		goto ce
	}
	if mg == 0 {
		fX = mn
		fY = fV
		cH = jH
		jI = a2
		jJ = or
		goto o
	}
	mo = fV
	mp = fW
	ot = jH
	goto ca
cc:
	*(*uint32)(unsafe.Add(a, uint32(W+R<<2))) = uint32(cH)
	mt = R + 1
	goto cd
ay:
	m.StepsLeft = b - 1
	Fn9346(m, d, e, c, V)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		j = d
		k = e
		l = dq
		n = dr
		o = ao
		p = ds
		q = dt
		r = du
		s = dv
		t = W
		u = c
		v = aM
		w = ax
		x = dw
		y = V
		A = en
		B = eo
		C = ep
		D = f
		E = h
		z = 6
		goto a
	}
	goto az
aA:
	oy = er
	goto aB
aC:
	dH = dA + 1
	mv = base.B2i32(uint32(dH) < uint32(bl))
	if uint32(dH) < uint32(bl) {
		Z = dx
		af = dy
		G = bl
		ag = dz
		kR = mv
		ah = dH
		aa = dB
		O = dC
		U = dD
		kS = dE
		J = dF
		ab = dG
		ej = et
		S = eu
		g = ev
		goto C
	}
	mw = mv
	mx = dH
	goto aD
aF:
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = bG
	my = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = my
	if uint64(bG) < 4294967296 {
		goto cf
	}
	mz = 2
cg:
	if bG == 0 {
		goto ch
	}
	mA = mz
ci:
	*(*int32)(unsafe.Add(a, uint32(bm))) = mA
	cl = gd
	cm = bm
	cn = ge
	co = gf
	cp = gg
	cq = gh
	cr = gi
	cs = gj
	ct = gk
	cu = gl
	bA = gm
	cv = gn
	cw = gp
	cx = gq
	cy = gr
	cz = gs
	cJ = jK
	cK = bG
	cL = jL
	cM = jM
	cN = jN
	goto b
cf:
	mz = 1
	goto cg
ch:
	mA = my
	goto ci
aH:
	mB = 0
	qH = m.G1
	if qH == 2 {
		goto cj
	}
	mC = mB
ck:
	qO = m.G1
	if qO == 2 {
		goto cl
	}
	mD = mB
cm:
	qV = m.G1
	if qV == 0 {
		goto cn
	}
	gJ = mC
co:
	qX = m.G1
	mE = 0
	if base.B2i32(qX == mE)|base.B2i32(mD == mE) != 0 {
		goto cp
	}
cq:
	q0 = m.G1
	if q0 == 0 {
		goto cr
	}
cs:
	rb = m.G1
	if rb == 1 {
		j = gt
		k = gu
		l = gv
		n = gw
		o = gx
		p = gy
		q = gz
		r = gA
		s = gB
		t = gC
		u = gD
		v = gF
		w = gG
		x = gH
		y = gI
		A = jO
		B = jP
		C = jQ
		D = jR
		E = jS
		z = 7
		goto a
	}
	goto aI
cj:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 4
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	mC = qN
	goto ck
ct:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = 0
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	mF = 4
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + mF
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = gJ
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + mF
	goto cs
cl:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 4
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	mD = qU
	goto cm
cn:
	qW = m.G0
	bn = qW - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 16794606
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bn))) = 16980289
	gJ = bn
	goto co
cp:
	m.StepsLeft = b - 1
	qY = Fn9803(m, 18692832, 17010756, gJ)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		goto ct
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	mG = 0
	re = m.G1
	if re == 2 {
		goto cu
	}
	mH = mG
cv:
	rl = m.G1
	if rl == 2 {
		goto cw
	}
	mI = mG
cx:
	rs = m.G1
	if rs == 0 {
		goto cy
	}
	g0 = mH
cz:
	ru = m.G1
	mJ = 0
	if base.B2i32(ru == mJ)|base.B2i32(mI == mJ) != 0 {
		goto cA
	}
cB:
	rx = m.G1
	if rx == 0 {
		goto cC
	}
cD:
	rI = m.G1
	if rI == 1 {
		j = gK
		k = gL
		l = gM
		n = gN
		o = gO
		p = gP
		q = gQ
		r = gR
		s = gS
		t = gT
		u = gU
		v = gW
		w = gX
		x = gY
		y = gZ
		A = jT
		B = jU
		C = jV
		D = jW
		E = jX
		z = 8
		goto a
	}
	goto aM
cu:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	mH = rk
	goto cv
cE:
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = 0
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	mK = 4
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC + mK
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = g0
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + mK
	goto cD
cw:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	mI = rr
	goto cx
cy:
	rt = m.G0
	bo = rt - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 16794606
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bo))) = 16980289
	g0 = bo
	goto cz
cA:
	m.StepsLeft = b - 1
	rv = Fn9803(m, 18692832, 17010756, g0)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	mL = 0
	rL = m.G1
	if rL == 2 {
		goto cF
	}
	mM = mL
cG:
	rS = m.G1
	if rS == 2 {
		goto cH
	}
	mN = mL
cI:
	rZ = m.G1
	if rZ == 0 {
		goto cJ
	}
	hh = mM
cK:
	r1 = m.G1
	mO = 0
	if base.B2i32(r1 == mO)|base.B2i32(mN == mO) != 0 {
		goto cL
	}
cM:
	r4 = m.G1
	if r4 == 0 {
		goto cN
	}
cO:
	sf = m.G1
	if sf == 1 {
		j = g1
		k = g2
		l = g3
		n = g4
		o = g5
		p = g6
		q = g7
		r = g8
		s = g9
		t = ha
		u = hb
		v = hd
		w = he
		x = hf
		y = hg
		A = jY
		B = jZ
		C = j0
		D = j1
		E = j2
		z = 9
		goto a
	}
	goto aQ
cF:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 4
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	mM = rR
	goto cG
cP:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = 0
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	mQ = 4
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + mQ
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = hh
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se + mQ
	goto cO
cH:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 4
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	mN = rY
	goto cI
cJ:
	r0 = *(*int32)(unsafe.Add(a, _consts[56]))
	hh = r0
	goto cK
cL:
	mP = 1
	m.StepsLeft = b - 1
	r2 = Fn9808(m, 17001922, 33, mP, hh)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == mP {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	mR = 0
	si = m.G1
	if si == 2 {
		goto cQ
	}
	mS = mR
cR:
	sp = m.G1
	if sp == 2 {
		goto cS
	}
	mT = mR
cT:
	sw = m.G1
	if sw == 0 {
		goto cU
	}
	hy = mS
cV:
	sy = m.G1
	mU = 0
	if base.B2i32(sy == mU)|base.B2i32(mT == mU) != 0 {
		goto cW
	}
cX:
	sB = m.G1
	if sB == 0 {
		goto cY
	}
cZ:
	sM = m.G1
	if sM == 1 {
		j = hi
		k = hj
		l = hk
		n = hl
		o = hm
		p = hn
		q = ho
		r = hp
		s = hq
		t = hr
		u = hs
		v = hu
		w = hv
		x = hw
		y = hx
		A = j3
		B = j4
		C = j5
		D = j6
		E = j7
		z = 10
		goto a
	}
	goto aU
cQ:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 4
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	mS = so
	goto cR
c0:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = 0
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	mV = 4
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + mV
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = hy
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + mV
	goto cZ
cS:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 4
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	mT = sv
	goto cT
cU:
	sx = m.G0
	bp = sx - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 16882859
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 16858060
	*(*int32)(unsafe.Add(a, uint32(bp))) = 16788918
	hy = bp
	goto cV
cW:
	m.StepsLeft = b - 1
	sz = Fn9803(m, 18692832, 17010756, hy)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		goto c0
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	mW = 0
	sP = m.G1
	if sP == 2 {
		goto c1
	}
	mX = mW
c2:
	sW = m.G1
	if sW == 2 {
		goto c3
	}
	mY = mW
c4:
	s3 = m.G1
	if s3 == 0 {
		goto c5
	}
	hP = mX
c6:
	s5 = m.G1
	mZ = 0
	if base.B2i32(s5 == mZ)|base.B2i32(mY == mZ) != 0 {
		goto c7
	}
c8:
	s8 = m.G1
	if s8 == 0 {
		goto c9
	}
da:
	tj = m.G1
	if tj == 1 {
		j = hz
		k = hA
		l = hB
		n = hC
		o = hD
		p = hE
		q = hF
		r = hG
		s = hH
		t = hI
		u = hJ
		v = hL
		w = hM
		x = hN
		y = hO
		A = j8
		B = j9
		C = ka
		D = kb
		E = kc
		z = 11
		goto a
	}
	goto aY
c1:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	mX = sV
	goto c2
db:
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = 0
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	m0 = 4
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + m0
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = hP
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + m0
	goto da
c3:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	mY = s2
	goto c4
c5:
	s4 = m.G0
	bq = s4 - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 16794606
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bq))) = 16980289
	hP = bq
	goto c6
c7:
	m.StepsLeft = b - 1
	s6 = Fn9803(m, 18692832, 17010756, hP)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		goto db
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m1 = 0
	tm = m.G1
	if tm == 2 {
		goto dc
	}
	m2 = m1
dd:
	tt = m.G1
	if tt == 2 {
		goto de
	}
	m3 = m1
df:
	tA = m.G1
	if tA == 0 {
		goto dg
	}
	h6 = m2
dh:
	tC = m.G1
	m4 = 0
	if base.B2i32(tC == m4)|base.B2i32(m3 == m4) != 0 {
		goto di
	}
dj:
	tF = m.G1
	if tF == 0 {
		goto dk
	}
dl:
	tQ = m.G1
	if tQ == 1 {
		j = hQ
		k = hR
		l = hS
		n = hT
		o = hU
		p = hV
		q = hW
		r = hX
		s = hY
		t = hZ
		u = h0
		v = h2
		w = h3
		x = h4
		y = h5
		A = kd
		B = ke
		C = kf
		D = kg
		E = kh
		z = 12
		goto a
	}
	goto a2
dc:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 4
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	m2 = ts
	goto dd
dm:
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = 0
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	m5 = 4
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + m5
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = h6
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + m5
	goto dl
de:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	m3 = tz
	goto df
dg:
	tB = m.G0
	br = tB - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 251
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 16888338
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(br))) = 16950902
	h6 = br
	goto dh
di:
	m.StepsLeft = b - 1
	tD = Fn9803(m, 18692832, 17010756, h6)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		goto dm
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m6 = 0
	tT = m.G1
	if tT == 2 {
		goto dn
	}
	m7 = m6
do:
	t0 = m.G1
	if t0 == 2 {
		goto dp
	}
	m8 = m6
dq:
	t7 = m.G1
	if t7 == 0 {
		goto dr
	}
	io = m7
ds:
	t9 = m.G1
	m9 = 0
	if base.B2i32(t9 == m9)|base.B2i32(m8 == m9) != 0 {
		goto dt
	}
du:
	uc = m.G1
	if uc == 0 {
		goto dv
	}
dw:
	un = m.G1
	if un == 1 {
		j = h7
		k = h8
		l = h9
		n = ia
		o = ib
		p = ic
		q = id
		r = ie
		s = ig
		t = ih
		u = ii
		v = ik
		w = il
		x = im
		y = in
		A = ki
		B = kj
		C = kk
		D = kl
		E = km
		z = 13
		goto a
	}
	goto a6
dn:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 4
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	m7 = tZ
	goto do
dx:
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = 0
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	na = 4
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + na
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = io
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + na
	goto dw
dp:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 4
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	m8 = t6
	goto dq
dr:
	t8 = m.G0
	bs = t8 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16882859
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16858060
	*(*int32)(unsafe.Add(a, uint32(bs))) = 16788918
	io = bs
	goto ds
dt:
	m.StepsLeft = b - 1
	ua = Fn9803(m, 18692832, 17010756, io)
	a = m.M
	b = m.StepsLeft
	ub = m.G1
	if ub == 1 {
		goto dx
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	nb = 0
	uq = m.G1
	if uq == 2 {
		goto dy
	}
	nc = nb
dz:
	ux = m.G1
	if ux == 2 {
		goto dA
	}
	nd = nb
dB:
	uE = m.G1
	if uE == 0 {
		goto dC
	}
	iF = nc
dD:
	uG = m.G1
	ne = 0
	if base.B2i32(uG == ne)|base.B2i32(nd == ne) != 0 {
		goto dE
	}
dF:
	uJ = m.G1
	if uJ == 0 {
		goto dG
	}
dH:
	uU = m.G1
	if uU == 1 {
		j = ip
		k = iq
		l = ir
		n = is
		o = it
		p = iu
		q = iv
		r = iw
		s = ix
		t = iy
		u = iz
		v = iB
		w = iC
		x = iD
		y = iE
		A = kn
		B = ko
		C = kp
		D = kq
		E = kr
		z = 14
		goto a
	}
	goto ba
dy:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	nc = uw
	goto dz
dI:
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = 0
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	nf = 4
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + nf
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = iF
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + nf
	goto dH
dA:
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA - 4
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	nd = uD
	goto dB
dC:
	uF = m.G0
	bt = uF - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 16794606
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bt))) = 16980289
	iF = bt
	goto dD
dE:
	m.StepsLeft = b - 1
	uH = Fn9803(m, 18692832, 17010756, iF)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		goto dI
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ng = 0
	uX = m.G1
	if uX == 2 {
		goto dJ
	}
	nh = ng
dK:
	u4 = m.G1
	if u4 == 2 {
		goto dL
	}
	ni = ng
dM:
	vb = m.G1
	if vb == 0 {
		goto dN
	}
	iG = nh
dO:
	vd = m.G1
	nj = 0
	if base.B2i32(vd == nj)|base.B2i32(ni == nj) != 0 {
		goto dP
	}
dQ:
	vg = m.G1
	if vg == 0 {
		goto dR
	}
dS:
	vr = m.G1
	if vr == 1 {
		j = dI
		k = dJ
		l = dK
		n = dL
		o = dM
		p = dN
		q = dO
		r = dP
		s = dQ
		t = dR
		u = dS
		v = dU
		w = dV
		x = dW
		y = dX
		A = ew
		B = ex
		C = ey
		D = ez
		E = eA
		z = 15
		goto a
	}
	goto bd
dJ:
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 - 4
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	nh = u3
	goto dK
dT:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = 0
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	nk = 4
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + nk
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = iG
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + nk
	goto dS
dL:
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 - 4
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	ni = va
	goto dM
dN:
	vc = m.G0
	bu = vc - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 269
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 16888338
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bu))) = 16778072
	iG = bu
	goto dO
dP:
	m.StepsLeft = b - 1
	ve = Fn9803(m, 18692832, 17010756, iG)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		goto dT
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	nl = 0
	vu = m.G1
	if vu == 2 {
		goto dU
	}
	nm = nl
dV:
	vB = m.G1
	if vB == 2 {
		goto dW
	}
	nn = nl
dX:
	vI = m.G1
	if vI == 0 {
		goto dY
	}
	iH = nm
dZ:
	vK = m.G1
	no = 0
	if base.B2i32(vK == no)|base.B2i32(nn == no) != 0 {
		goto d0
	}
d1:
	vN = m.G1
	if vN == 0 {
		goto d2
	}
d3:
	vY = m.G1
	if vY == 1 {
		j = dY
		k = dZ
		l = d0
		n = d1
		o = d2
		p = d3
		q = d4
		r = d5
		s = d6
		t = d7
		u = d8
		v = ea
		w = eb
		x = ec
		y = ed
		A = eB
		B = eC
		C = eD
		D = eE
		E = eF
		z = 16
		goto a
	}
	goto bg
dU:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 4
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	nm = vA
	goto dV
d4:
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = 0
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	np = 4
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + np
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = iH
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX + np
	goto d3
dW:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	nn = vH
	goto dX
dY:
	vJ = m.G0
	bv = vJ - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 309
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 16852425
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bv))) = 16778119
	iH = bv
	goto dZ
d0:
	m.StepsLeft = b - 1
	vL = Fn9803(m, 18692832, 17010756, iH)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		goto d4
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	cI = base.I64_ctz(aB)
	if 4 <= uint64(cI-1) {
		i0 = aq
		i1 = X
		i2 = cd
		i3 = ce
		i4 = aT
		i5 = cf
		i6 = bw
		i7 = aU
		i8 = cg
		i9 = bx
		ja = aV
		jb = aW
		jc = aX
		jd = aY
		je = ad
		jf = ay
		ku = eG
		kv = cI
		kw = aB
		kx = a6
		ky = a7
		goto bs
	}
	x6 = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[57]))))
	eH = x6 + cI*base.I64_extend_i32_u(aU-1)
	if uint64(eH) <= 64 {
		jh = aq
		ji = X
		jj = cd
		jk = ce
		jl = aT
		jm = cf
		jn = bw
		jo = aU
		jp = cg
		jq = bx
		jr = aV
		js = aW
		jt = aX
		ju = aY
		jv = ad
		jw = ay
		kz = eH
		kA = cI
		kB = aB
		kC = a6
		kD = a7
		goto bw
	}
	nq = base.I32_wrap_i64(int64(uint64(eH+31) >> 5))
	nr = *(*int32)(unsafe.Add(a, uint32(aq)))
	ee = base.B2i32(nr == 0)
	aZ = nr
	az = nq << 2
	by = nq
	kt = eH
	bH = cI
	goto bj
bk:
	if ee != 0 {
		iI = ee
		iJ = bw
		iK = aU
		iL = bx
		goto h
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	ch = v2 - bz
	ci = aZ + bz
	a0 = (-12 - ci) & 3
	if uint32(ch) < uint32(a0) {
		iI = ch
		iJ = bz
		iK = a0
		iL = ci
		goto h
	}
	if uint32(ch-a0) < uint32(az) {
		iI = ch
		iJ = bz
		iK = a0
		iL = ci
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = a0 + (az + bz)
	iQ = ch
	iR = bz
	nt = a0
	iS = ci
	a1 = a0 + (ci + 12)
	goto bo
h:
	iM = iI
	iN = iJ
	iO = iK
	iP = iL
	goto bl
bm:
	m.StepsLeft = b - 1
	v4 = Fn9176(m, aq, az, 4)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		j = aq
		k = X
		l = iM
		n = aZ
		o = aT
		p = az
		q = iN
		r = iO
		s = by
		t = iP
		u = aV
		v = aX
		w = aY
		x = ad
		y = ay
		A = kt
		B = bH
		C = aB
		D = a6
		E = a7
		z = 17
		goto a
	}
	ns = v4
	goto bn
bp:
	if az != 0 {
		goto d5
	}
d6:
	iT = base.I32_wrap_i64(bH)
	cj = aq
	iU = iQ
	nu = aT
	iV = iR
	bI = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = nu - 1
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(iW != 95)&base.B2i32(iW != 46) != 0 {
		goto d9
	}
	v7 = base.B2i32(uint32(ad) < uint32(ar))
	nv = ar - 1
	if uint32(ad) < uint32(ar) {
		ar = nv
		goto d8
	}
	nz = cj
	nA = iU
	nB = nv
	nC = v7
	nD = iV
	oA = bI
ea:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = nE
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = nE
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	nF = nz
	nG = nA
	nH = nB
	nI = nC
	nJ = nD
	nK = iT
	oB = oA
	goto bq
d5:
	base.MemoryFill(m, a1, int32(0), az)
	goto d6
d9:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[54]))))
	if ck == 255 {
		nV = cj
		nW = X
		nX = iU
		nY = a1
		nZ = ar
		n0 = ck
		n1 = iV
		n2 = iT
		n3 = by
		n4 = iS
		n5 = aV
		n6 = aW
		n7 = aX
		n8 = aY
		n9 = ad
		oa = ay
		oC = bI
		oD = bH
		oE = aB
		oF = a6
		oG = a7
		goto bA
	}
	iX = base.I32_wrap_i64(int64(uint64(bI) >> 5))
	nw = a1 + iX<<2
	v8 = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = base.I32_wrap_i64(bI)
	*(*int32)(unsafe.Add(a, uint32(nw))) = int32(int64(v8) | int64(ck<<(uint(nx)%32)))
	ef = 32 - nx&31
	if uint32(iT) <= uint32(ef) {
		eg = cj
		eh = iX
		goto p
	}
	iY = iX + 1
	if uint32(by) <= uint32(iY) {
		eg = cj
		eh = iY
		goto p
	}
	iZ = a1 + iY<<2
	v9 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	ny = v9 | int32(uint32(ck)>>(uint(ef)%32))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ny
	eg = ny
	eh = iZ
p:
	oz = bI + bH
	if uint32(ad) < uint32(ar) {
		cj = eg
		iU = eh
		nu = ar
		iV = ef
		bI = oz
		goto d7
	}
	nz = eg
	nA = eh
	nB = ar
	nC = ck
	nD = ef
	oA = oz
	goto ea
br:
	m.G0 = bA + 528
	m.StepsLeft = b
	return
bt:
	nL = 0
	wc = m.G1
	if wc == 2 {
		goto eb
	}
	nM = nL
ec:
	wj = m.G1
	if wj == 2 {
		goto ed
	}
	nN = nL
ee:
	wq = m.G1
	if wq == 0 {
		goto ef
	}
	jg = nM
eg:
	ws = m.G1
	nO = 0
	if base.B2i32(ws == nO)|base.B2i32(nN == nO) != 0 {
		goto eh
	}
ei:
	wv = m.G1
	if wv == 0 {
		goto ej
	}
ek:
	wG = m.G1
	if wG == 1 {
		j = i0
		k = i1
		l = i2
		n = i3
		o = i4
		p = i5
		q = i6
		r = i7
		s = i8
		t = i9
		u = ja
		v = jc
		w = jd
		x = je
		y = jf
		A = ku
		B = kv
		C = kw
		D = kx
		E = ky
		z = 18
		goto a
	}
	goto bu
eb:
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf - 4
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	nM = wi
	goto ec
el:
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = 0
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	nP = 4
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA + nP
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = jg
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF + nP
	goto ek
ed:
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm - 4
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	nN = wp
	goto ee
ef:
	wr = m.G0
	bB = wr - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = 120
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = 16947606
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bB))) = 16947045
	jg = bB
	goto eg
eh:
	m.StepsLeft = b - 1
	wt = Fn9803(m, 18692832, 17010756, jg)
	a = m.M
	b = m.StepsLeft
	wu = m.G1
	if wu == 1 {
		goto el
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	nQ = 0
	wJ = m.G1
	if wJ == 2 {
		goto em
	}
	nR = nQ
en:
	wQ = m.G1
	if wQ == 2 {
		goto eo
	}
	nS = nQ
ep:
	wX = m.G1
	if wX == 0 {
		goto eq
	}
	jx = nR
er:
	wZ = m.G1
	nT = 0
	if base.B2i32(wZ == nT)|base.B2i32(nS == nT) != 0 {
		goto es
	}
et:
	w2 = m.G1
	if w2 == 0 {
		goto eu
	}
ev:
	xd = m.G1
	if xd == 1 {
		j = jh
		k = ji
		l = jj
		n = jk
		o = jl
		p = jm
		q = jn
		r = jo
		s = jp
		t = jq
		u = jr
		v = jt
		w = ju
		x = jv
		y = jw
		A = kz
		B = kA
		C = kB
		D = kC
		E = kD
		z = 19
		goto a
	}
	goto by
em:
	wK = m.G2
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = wM - 4
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	nR = wP
	goto en
ew:
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = 0
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	nU = 4
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 + nU
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = jx
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + nU
	goto ev
eo:
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT - 4
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	nS = wW
	goto ep
eq:
	wY = m.G0
	bC = wY - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = 123
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = 16947606
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bC))) = 16948232
	jx = bC
	goto er
es:
	m.StepsLeft = b - 1
	w0 = Fn9803(m, 18692832, 17010756, jx)
	a = m.M
	b = m.StepsLeft
	w1 = m.G1
	if w1 == 1 {
		goto ew
	}
	goto et
eu:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	ob = 0
	xg = m.G1
	if xg == 2 {
		goto ex
	}
	oc = ob
ey:
	xn = m.G1
	if xn == 2 {
		goto ez
	}
	od = ob
eA:
	xu = m.G1
	if xu == 0 {
		goto eB
	}
	jy = oc
eC:
	xw = m.G1
	oe = 0
	if base.B2i32(xw == oe)|base.B2i32(od == oe) != 0 {
		goto eD
	}
eE:
	xz = m.G1
	if xz == 0 {
		goto eF
	}
eG:
	xK = m.G1
	if xK == 1 {
		j = nV
		k = nW
		l = nX
		n = nY
		o = nZ
		p = n0
		q = n1
		r = n2
		s = n3
		t = n4
		u = n5
		v = n7
		w = n8
		x = n9
		y = oa
		A = oC
		B = oD
		C = oE
		D = oF
		E = oG
		z = 20
		goto a
	}
	goto bC
ex:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 4
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	oc = xm
	goto ey
eH:
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = 0
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	of = 4
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE + of
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = jy
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ + of
	goto eG
ez:
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq - 4
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	od = xt
	goto eA
eB:
	xv = m.G0
	bD = xv - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = 16794606
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 16908460
	*(*int32)(unsafe.Add(a, uint32(bD))) = 16980289
	jy = bD
	goto eC
eD:
	m.StepsLeft = b - 1
	xx = Fn9803(m, 18692832, 17010756, jy)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == 1 {
		goto eH
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9387(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, hD, hE, hF, hG, hH, S, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, c, eV, eW, eX, T, D, eY, eZ, e0, e1, hS, hT, hU, hV, hW int32
	var hX, hY, f, hZ, h0, e2, h1, e3, e4, cS, cT, o, n, d, h2, e5 int32
	var cU, h3, ba, C, U, g, h4, h5, h6, X, h7, cV, cW, h8, e6, e7 int32
	var e8, h9, bb, E, cX, cY, ia, bc, ib, bd, e9, aH, fa, fb, fc, ic int32
	var fd, fe, be, ff, id, fg, fh, fi, bf, aq, ar, cZ, ie, ig, fj, bg int32
	var bh, bi, bj, ih, fk, fl, ii, fm, c0, c1, c2, ij, c3, ik, fn, fo int32
	var fp, fq, fr, bk, il, im, in, fs, bl, c4, io, bm, bn, bo, aI, aJ int32
	var aK, ip, ft, iq, ir, fu, fv, fw, fx, c5, aL, aM, is, c6, c7, it int32
	var fy, fz, iu, bp, F, c8, c9, iv, bq, fA, iw, br, fB, aN, fC, fD int32
	var ix, fE, fF, bs, fG, iy, fH, fI, fJ, bt, as, at, da, iz, iA, fK int32
	var bu, bv, bw, bx, iB, fL, iC, fM, db, dc, dd, iD, de, iE, fN, fO int32
	var fP, fQ, fR, fS, df, iF, iG, iH, fT, by, dg, iI, bz, dh, di, bA int32
	var bB, bC, iJ, iK, fU, dj, dk, dl, dm, dn, do, iL, iM, fV, fW, fX int32
	var fY, dp, aO, aP, iN, dq, dr, iO, fZ, f0, iP, bD, G, ds, dt, iQ int32
	var bE, iR, bF, f1, aQ, f2, f3, f4, iS, f5, f6, bG, f7, iT, f8, f9 int32
	var ga, bH, au, av, du, iU, iV, gb, bI, bJ, bK, bL, iW, gc, iX, gd int32
	var dv, dw, dx, iY, dy, iZ, ge, gf, gg, gh, gi, gj, dz, i0, i1, i2 int32
	var gk, bM, dA, i3, bN, dB, dC, bO, bP, bQ, i4, i5, gl, dD, dE, dF int32
	var dG, dH, dI, i6, i7, aa, gm, gn, gp, dJ, dK, bR, ac, aj, bS, bT int32
	var i8, bU, dL, gq, aR, gr, gs, gt, i9, gu, gv, bV, gw, ja, gx, gy int32
	var gz, bW, aw, aS, jb, jc, gA, bX, bY, bZ, b0, jd, gB, je, gC, dM int32
	var dN, dO, jf, jg, dP, jh, i, gD, gE, gF, gG, dQ, aT, aU, ad, aV int32
	var aW, ji, dR, dS, jj, gH, jk, gI, jl, b1, H, dT, dU, jm, b2, gJ int32
	var jn, b3, gK, aX, gL, gM, jo, gN, gO, b4, gP, jp, gQ, gR, gS, b5 int32
	var ax, ay, dV, jq, jr, gT, b6, b7, b8, b9, js, gU, jt, gV, dW, dX int32
	var dY, ju, dZ, jv, gW, gX, gY, gZ, g0, g1, d0, jw, jx, jy, g2, ca int32
	var d1, jz, cb, d2, d3, cc, cd, ce, jA, jB, g3, d4, d5, d6, d7, d8 int32
	var d9, jC, jD, aY, g4, cf, cg, ch, ci, cj, ck, aZ, cl, cm, jE, cn int32
	var jF, jG, jH, ea, jI, a0, g5, co, cp, cq, cr, cs, ct, a1, cu, cv int32
	var jJ, cw, jK, jL, jM, eb, jN, az, g6, g7, ec, ed, ee, ef, eg, eh int32
	var ei, ej, jO, g8, jP, j, ek, cx, el, em, en, ak, aA, ae, al, cy int32
	var jQ, g9, eo, a2, aB, cz, ep, cA, ha, hb, eq, er, hc, hd, he, hf int32
	var es, cB, Y, aC, et, cC, am, jR, cD, eu, an, jS, jT, hg, cE, ev int32
	var ew, cF, cG, cH, jU, hh, jV, jW, hi, jX, hj, hk, ex, aD, aE, ey int32
	var aF, ao, jY, jZ, hl, hm, j0, af, j1, ez, hn, eA, eB, cI, eC, eD int32
	var j2, j3, j4, ho, e, p, I, J, K, L, N, O, k, P, Q, j5 int32
	var hp, hq, a3, aG, eE, j6, j7, hr, j8, eF, cJ, hs, cK, j9, ka, ht int32
	var eG, eH, cL, kb, hu, eI, kc, cM, eJ, eK, eL, eM, eN, kd, ke, kf int32
	var kg, hv, cN, l, kh, eO, ag, ki, a4, hw, kj, kk, ah, kl, km, a5 int32
	var hx, kn, ko, hy, hz, eP, eQ, eR, hA, Z, ai, ab, a6, hB, a7, a8 int32
	var kp, q, r, s, t, u, v, w, x, y, z, A, kq, kr, ks, kt int32
	var ku, kv, V, kw, kx, ky int32
	var kz, h, cO, a9, cP, cQ, eS, eT, cR, eU, hC, ap, R, B int64
	W = 0
	hD = m.G1
	if hD == 2 {
		goto x
	}
	c = l0
	eV = W
	eW = W
	eX = W
	T = W
	D = W
	eY = W
	eZ = W
	e0 = W
	e1 = W
	h = 0
y:
	hS = m.G1
	if hS == 2 {
		goto z
	}
	f = W
A:
	hZ = m.G1
	if hZ == 0 {
		goto B
	}
	cS = eV
	cT = eW
	o = eY
	n = eZ
	d = e0
C:
	h2 = m.G1
	if h2 == 0 {
		goto D
	}
	ba = cS
	C = cT
	U = eX
	g = e1
E:
	h4 = m.G1
	if h4 == 0 {
		goto F
	}
	X = ba
G:
	h7 = m.G1
	if h7 == 0 {
		goto H
	}
	bb = X
	E = C
	cX = U
	cY = T
I:
	ia = m.G1
	if ia == 0 {
		goto J
	}
	bf = bb
	aq = cX
	ar = cY
	cZ = D
K:
	ie = m.G1
	if ie == 0 {
		goto L
	}
	bg = bf
	bh = cZ
	bi = o
	bj = n
M:
	ih = m.G1
	fk = 0
	if base.B2i32(ih == fk)|base.B2i32(f == fk) != 0 {
		goto N
	}
O:
	fm = bg
	c0 = bh
	c1 = bi
	c2 = bj
P:
	ij = m.G1
	if ij == 0 {
		goto Q
	}
	fn = fm
	fo = aq
	fp = ar
	fq = c0
	fr = c1
	bk = c2
R:
	il = m.G1
	if il == 0 {
		goto S
	}
	bm = fn
	bn = E
	bo = fo
	aI = fp
	aJ = fq
	aK = fr
T:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
V:
	ir = m.G1
	if ir == 0 {
		goto W
	}
	fu = bm
	fv = bn
	fw = bo
	fx = aI
	c5 = aJ
	aL = aK
	aM = bk
X:
	is = m.G1
	if is == 0 {
		goto Y
	}
	bp = fu
	F = fv
	c8 = fw
	c9 = fx
Z:
	iv = m.G1
	if iv == 0 {
		goto aa
	}
	bt = bp
	as = c8
	at = c9
	da = c5
ab:
	iz = m.G1
	if iz == 0 {
		goto ac
	}
	bu = bt
	bv = da
	bw = aL
	bx = aM
ad:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(f == 2) != 0 {
		goto ae
	}
af:
	fM = bu
	db = bv
	dc = bw
	dd = bx
ag:
	iD = m.G1
	if iD == 0 {
		goto ah
	}
	fO = fM
	fP = as
	fQ = at
	fR = db
	fS = dc
	df = dd
ai:
	iF = m.G1
	if iF == 0 {
		goto aj
	}
	bz = fO
	dh = F
	di = fP
	bA = fQ
	bB = fR
	bC = fS
ak:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 3) != 0 {
		goto al
	}
am:
	fU = bz
	dj = dh
	dk = di
	dl = bA
	dm = bB
	dn = bC
	do = df
an:
	iL = m.G1
	if iL == 0 {
		goto ao
	}
	fV = fU
	fW = dj
	fX = dk
	fY = dl
	dp = dm
	aO = dn
	aP = do
ap:
	iN = m.G1
	if iN == 0 {
		goto aq
	}
	bD = fV
	G = fW
	ds = fX
	dt = fY
ar:
	iQ = m.G1
	if iQ == 0 {
		goto as
	}
	bH = bD
	au = ds
	av = dt
	du = dp
at:
	iU = m.G1
	if iU == 0 {
		goto au
	}
	bI = bH
	bJ = du
	bK = aO
	bL = aP
av:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 4) != 0 {
		goto aw
	}
ax:
	gd = bI
	dv = bJ
	dw = bK
	dx = bL
ay:
	iY = m.G1
	if iY == 0 {
		goto az
	}
	gf = gd
	gg = au
	gh = av
	gi = dv
	gj = dw
	dz = dx
aA:
	i0 = m.G1
	if i0 == 0 {
		goto aB
	}
	bN = gf
	dB = G
	dC = gg
	bO = gh
	bP = gi
	bQ = gj
aC:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(f == 5) != 0 {
		goto aD
	}
aE:
	gl = bN
	dD = dB
	dE = dC
	dF = bO
	dG = bP
	dH = bQ
	dI = dz
aF:
	i6 = m.G1
	if i6 == 0 {
		goto aG
	}
	aa = c
	gm = gl
	gn = dD
	gp = dE
	dJ = dF
	dK = dG
	bR = dH
	ac = dI
	aj = d
	bS = f
	bT = g
	cO = h
aH:
	i8 = m.G1
	if i8 == 0 {
		goto aI
	}
	bW = gm
	aw = gn
	aS = gp
aJ:
	jb = m.G1
	if jb == 0 {
		goto aK
	}
	bX = bW
	bY = dJ
	bZ = dK
	b0 = bR
aL:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(bS == 6) != 0 {
		goto aM
	}
aN:
	gC = bX
	dM = bY
	dN = bZ
	dO = b0
aO:
	jf = m.G1
	if jf == 0 {
		goto aP
	}
	i = aa
	gD = gC
	gE = aw
	gF = aS
	gG = dM
	dQ = dN
	aT = dO
	aU = ac
	ad = aj
	aV = bS
	aW = bT
	a9 = cO
aQ:
	ji = m.G1
	if ji == 0 {
		goto aR
	}
	b1 = gD
	H = gE
	dT = gF
	dU = gG
aS:
	jm = m.G1
	if jm == 0 {
		goto aT
	}
	b5 = b1
	ax = dT
	ay = dU
	dV = dQ
aU:
	jq = m.G1
	if jq == 0 {
		goto aV
	}
	b6 = b5
	b7 = dV
	b8 = aT
	b9 = aU
aW:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(aV == 7) != 0 {
		goto aX
	}
aY:
	gV = b6
	dW = b7
	dX = b8
	dY = b9
aZ:
	ju = m.G1
	if ju == 0 {
		goto a0
	}
	gX = gV
	gY = ax
	gZ = ay
	g0 = dW
	g1 = dX
	d0 = dY
a1:
	jw = m.G1
	if jw == 0 {
		goto a2
	}
	cb = gX
	d2 = H
	d3 = gY
	cc = gZ
	cd = g0
	ce = g1
a3:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(aV == 8) != 0 {
		goto a4
	}
a5:
	g3 = cb
	d4 = d2
	d5 = d3
	d6 = cc
	d7 = cd
	d8 = ce
	d9 = d0
a6:
	jC = m.G1
	if jC == 0 {
		goto a7
	}
	aY = i
	g4 = g3
	cf = d4
	cg = d5
	ch = d6
	ci = d7
	cj = d8
	ck = d9
	aZ = ad
	cl = aV
	cm = aW
	cP = a9
a8:
	jE = m.G1
	if jE != 0 {
		goto a9
	}
	cn = aZ + 11
ba:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(cl == 9) != 0 {
		goto bb
	}
	ea = cn
bc:
	jI = m.G1
	if jI == 0 {
		e = aY
		p = ea
		I = cf
		J = cg
		K = ch
		L = ci
		N = cj
		O = ck
		k = aZ
		P = cl
		Q = cm
		R = cP
		goto b
	}
	a0 = aY
	g5 = ea
	co = cf
	cp = cg
	cq = ch
	cr = ci
	cs = cj
	ct = ck
	a1 = aZ
	cu = cl
	cv = cm
	cQ = cP
bd:
	jJ = m.G1
	if jJ != 0 {
		goto be
	}
	cw = a1 + 11
bf:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(cu == 10) != 0 {
		goto bg
	}
	eb = cw
bh:
	jN = m.G1
	if jN == 0 {
		e = a0
		p = eb
		I = co
		J = cp
		K = cq
		L = cr
		N = cs
		O = ct
		k = a1
		P = cu
		Q = cv
		R = cQ
		goto b
	}
	az = a0
	g6 = eb
	g7 = co
	ec = cp
	ed = cq
	ee = cr
	ef = cs
	eg = ct
	eh = a1
	ei = cu
	ej = cv
	eS = cQ
bi:
	jO = m.G1
	if jO == 0 {
		goto bj
	}
	j = az
	ek = g6
	cx = g7
	el = ec
	em = ed
	en = ee
	ak = ef
	aA = eg
	ae = eh
	al = ei
	cy = ej
	eT = eS
h:
	jQ = m.G1
	if jQ == 0 {
		goto bk
	}
	cB = ek
	Y = cx
	aC = el
	et = em
	cC = en
	am = cy
	ap = eT
bl:
	jR = m.G1
	if jR == 0 {
		goto bm
	}
	cE = cB
	ev = aC
	ew = et
	cF = cC
	cG = ak
	cH = aA
bn:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(al == 11) != 0 {
		goto bo
	}
bp:
	jW = m.G1
	if jW == 0 {
		goto bq
	}
	hj = cE
	hk = cH
br:
	ex = hj
	aD = ev
	aE = ew
	ey = cF
	aF = cG
	ao = hk
i:
	jY = m.G1
	if jY == 0 {
		goto bs
	}
	cI = ex
	eC = Y
	eD = ey
bt:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(al == 12) != 0 {
		goto bu
	}
	ho = cI
bv:
	e = j
	p = ho
	I = eC
	J = aD
	K = aE
	L = eD
	N = aF
	O = ao
	k = ae
	P = al
	Q = am
	R = ap
b:
	j5 = m.G1
	if j5 == 0 {
		goto bw
	}
	a3 = I
	aG = J
	eE = L
bx:
	j6 = m.G1
	if j6 == 0 {
		goto by
	}
	cM = a3
	eJ = aG
	eK = K
	eL = eE
	eM = N
	eN = O
bz:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(P == 13) != 0 {
		goto bA
	}
bB:
	kf = m.G1
	if kf == 0 {
		goto bC
	}
	hv = eJ
bD:
	cN = cM
	l = hv
e:
	kh = m.G1
	if kh == 0 {
		goto bE
	}
	hB = cN
bF:
	a7 = hB
	a8 = k
d:
	kp = m.G1
	if kp == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 48
	hH = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(S)))
	hJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(S)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(S)+24))
	hO = *(*int32)(unsafe.Add(a, uint32(S)+28))
	hP = *(*int32)(unsafe.Add(a, uint32(S)+32))
	hQ = *(*int32)(unsafe.Add(a, uint32(S)+36))
	kz = *(*int64)(unsafe.Add(a, uint32(S)+40))
	hR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c = hI
	eV = hR
	eW = hJ
	eX = hK
	T = hM
	D = hL
	eY = hN
	eZ = hO
	e0 = hP
	e1 = hQ
	h = kz
	goto y
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = A
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = B
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 48
	m.StepsLeft = b
	return 0
z:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	f = hY
	goto A
B:
	h0 = m.G0
	e2 = h0 - 16
	m.G0 = e2
	h1 = 8
	*(*uint16)(unsafe.Add(a, uint32(c+392))) = uint16(h1)
	e3 = *(*int32)(unsafe.Add(a, uint32(c+176)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cS = base.B2i32(uint32(e3) <= uint32(e4))
	cT = 72
	o = e3
	n = e4
	d = e2
	goto C
D:
	if cS != 0 {
		a7 = cT
		a8 = d
		goto d
	}
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(e5)
	cU = n - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	ba = base.B2i32(uint32(o) <= uint32(cU))
	C = h3
	U = cU
	g = e5
	goto E
F:
	if ba != 0 {
		j = c
		ek = ba
		cx = C
		el = U
		em = T
		en = D
		ak = o
		aA = n
		ae = d
		al = f
		cy = g
		eT = h
		goto h
	}
	h5 = base.B2i32(C&255 != 48)
	if C&255 != 48 {
		j = c
		ek = h5
		cx = C
		el = U
		em = T
		en = D
		ak = o
		aA = n
		ae = d
		al = f
		cy = g
		eT = h
		goto h
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	X = h6 - 46
	goto G
H:
	switch X {
	case 0:
		aY = c
		g4 = X
		cf = C
		cg = U
		ch = T
		ci = D
		cj = o
		ck = n
		aZ = d
		cl = f
		cm = g
		cP = h
		goto a8
	default:
		az = c
		g6 = X
		g7 = C
		ec = U
		ed = T
		ee = D
		ef = o
		eg = n
		eh = d
		ei = f
		ej = g
		eS = h
		goto bi
	case 2, 3, 4, 5, 6, 7, 8, 9, 49:
		aa = c
		gm = X
		gn = C
		gp = U
		dJ = T
		dK = D
		bR = o
		ac = n
		aj = d
		bS = f
		bT = g
		cO = h
		goto aH
	case 20, 52:
		fu = X
		fv = C
		fw = U
		fx = T
		c5 = D
		aL = o
		aM = n
		goto X
	case 22, 54:
	case 23, 55:
		a0 = c
		g5 = X
		co = C
		cp = U
		cq = T
		cr = D
		cs = o
		ct = n
		a1 = d
		cu = f
		cv = g
		cQ = h
		goto bd
	case 33, 65:
		fV = X
		fW = C
		fX = U
		fY = T
		dp = D
		aO = o
		aP = n
		goto ap
	case 42, 74:
		i = c
		gD = X
		gE = C
		gF = U
		gG = T
		dQ = D
		aT = o
		aU = n
		ad = d
		aV = f
		aW = g
		a9 = h
		goto aQ
	}
	cV = c + 204
	cW = n + 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if uint32(cW) < uint32(o) {
		goto bH
	}
	e6 = 0
bI:
	e7 = 255
	e8 = base.B2i32(uint32((e6&e7-48)&e7) < 10)
	h9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	bb = base.B2i32(e8 == 0)
	E = h9
	cX = e8
	cY = cV
	goto I
bH:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	e6 = h8
	goto bI
J:
	if bb != 0 {
		fn = bb
		fo = cX
		fp = cY
		fq = D
		fr = o
		bk = n
		goto R
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	ib = *(*int32)(unsafe.Add(a, uint32(c+176)))
	bd = ib - E
	e9 = d + 12
	if bc < bd {
		goto bJ
	}
bK:
	fg = 0
bL:
	fh = fg
bM:
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = base.B2i32(fi == 0)
	aq = fh
	ar = fi
	cZ = bd
	goto K
j:
	ff = E + be - 1
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if id != 95 {
		fg = be
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = ff
	fh = be
	goto bM
bJ:
	aH = bc
	fa = bc
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = E + aH
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[58]))))
	if ic&32 == 0 {
		goto bO
	}
	fd = base.B2i32(fc == 95)
	if fd&fa != 0 {
		goto bP
	}
bQ:
	fe = aH + 1
	if bd != fe {
		aH = fe
		fa = fd
		goto bN
	}
	be = bd
	goto j
bO:
	if aH != 0 {
		be = aH
		goto j
	}
	goto bK
bP:
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb
	goto bQ
L:
	if bf != 0 {
		fm = bf
		c0 = cZ
		c1 = o
		c2 = n
		goto P
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if ar == E+aq-1 {
		goto bR
	}
	fj = 161
bS:
	bg = fj
	bh = ar - ig
	bi = c + 276
	bj = c + 4
	goto M
bR:
	fj = 162
	goto bS
N:
	fl = 1
	m.StepsLeft = b - 1
	Fn9221(m, bj, bi, bh, fl, bg)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == fl {
		q = c
		r = bg
		s = E
		t = aq
		u = ar
		v = bh
		w = bi
		x = bj
		y = d
		z = g
		B = h
		A = 0
		goto a
	}
	goto O
Q:
	c3 = c + 204
	ik = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aq + ik
	e = c
	p = 72
	I = c3
	J = aq
	K = ar
	L = c0
	N = c1
	O = c2
	k = d
	P = f
	Q = g
	R = h
	goto b
S:
	im = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if uint32(im) <= uint32(E) {
		bl = E
		goto k
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if in != 95 {
		bl = E
		goto k
	}
	fs = E + 1
	*(*int32)(unsafe.Add(a, uint32(c+204))) = fs
	bl = fs
k:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+200)))
	io = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bm = bl - c4
	bn = bl
	bo = c4
	aI = c + 276
	aJ = c4 - io
	aK = c + 4
	goto T
U:
	m.StepsLeft = b - 1
	Fn9221(m, aK, aI, aJ, bm, 157)
	a = m.M
	b = m.StepsLeft
	ft = 1
	iq = m.G1
	if iq == ft {
		q = c
		r = bm
		s = bn
		t = bo
		u = aI
		v = aJ
		w = aK
		x = bk
		y = d
		z = g
		B = h
		A = ft
		goto a
	}
	goto V
W:
	e = c
	p = 72
	I = bn
	J = bo
	K = aI
	L = aJ
	N = aK
	O = bk
	k = d
	P = f
	Q = g
	R = h
	goto b
Y:
	c6 = c + 204
	c7 = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	if uint32(c7) < uint32(aL) {
		goto bT
	}
	fy = 0
bU:
	fz = base.B2i32(fy&254 == 48)
	iu = *(*int32)(unsafe.Add(a, uint32(c6)))
	bp = base.B2i32(fz == 0)
	F = iu
	c8 = fz
	c9 = c6
	goto Z
bT:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	fy = it
	goto bU
aa:
	if bp != 0 {
		fO = bp
		fP = c8
		fQ = c9
		fR = c5
		fS = aL
		df = aM
		goto ai
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bq
	fA = d + 12
	iw = *(*int32)(unsafe.Add(a, uint32(c+176)))
	br = iw - F
	if bq < br {
		goto bV
	}
bW:
	fH = 0
bX:
	fI = fH
bY:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = base.B2i32(fJ == 0)
	as = fI
	at = fJ
	da = br
	goto ab
l:
	fG = F + bs - 1
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if iy != 95 {
		fH = bs
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = fG
	fI = bs
	goto bY
bV:
	fB = bq
	aN = bq
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = F + aN
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[58]))))
	if ix&2 == 0 {
		goto b0
	}
	fE = base.B2i32(fD == 95)
	if fE&fB != 0 {
		goto b1
	}
b2:
	fF = aN + 1
	if br != fF {
		fB = fE
		aN = fF
		goto bZ
	}
	bs = br
	goto l
b0:
	if aN != 0 {
		bs = aN
		goto l
	}
	goto bW
b1:
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC
	goto b2
ac:
	if bt != 0 {
		fM = bt
		db = da
		dc = aL
		dd = aM
		goto ag
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if at == F+as-1 {
		goto b3
	}
	fK = 161
b4:
	bu = fK
	bv = at - iA
	bw = c + 276
	bx = c + 4
	goto ad
b3:
	fK = 162
	goto b4
ae:
	fL = 1
	m.StepsLeft = b - 1
	Fn9221(m, bx, bw, bv, fL, bu)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == fL {
		q = c
		r = bu
		s = F
		t = as
		u = at
		v = bv
		w = bw
		x = bx
		y = d
		z = g
		B = h
		A = 2
		goto a
	}
	goto af
ah:
	de = c + 204
	iE = *(*int32)(unsafe.Add(a, uint32(de)))
	fN = as + iE
	*(*int32)(unsafe.Add(a, uint32(de))) = fN
	fU = fN
	dj = de
	dk = as
	dl = at
	dm = db
	dn = dc
	do = dd
	goto an
aj:
	iG = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if uint32(iG) <= uint32(F) {
		by = F
		goto m
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if iH != 95 {
		by = F
		goto m
	}
	fT = F + 1
	*(*int32)(unsafe.Add(a, uint32(c+204))) = fT
	by = fT
m:
	dg = *(*int32)(unsafe.Add(a, uint32(c+200)))
	iI = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bz = by - dg
	dh = by
	di = dg
	bA = c + 276
	bB = dg - iI
	bC = c + 4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn9221(m, bC, bA, bB, bz, 156)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		q = c
		r = bz
		s = dh
		t = di
		u = bA
		v = bB
		w = bC
		x = df
		y = d
		z = g
		B = h
		A = 3
		goto a
	}
	goto am
ao:
	iM = 4
	*(*uint16)(unsafe.Add(a, uint32(c+392))) = uint16(iM)
	e = c
	p = 72
	I = dj
	J = dk
	K = dl
	L = dm
	N = dn
	O = do
	k = d
	P = f
	Q = g
	R = h
	goto b
aq:
	dq = c + 204
	dr = aP + 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	if uint32(dr) < uint32(aO) {
		goto b5
	}
	fZ = 0
b6:
	f0 = base.B2i32(fZ&255&248 == 48)
	iP = *(*int32)(unsafe.Add(a, uint32(dq)))
	bD = base.B2i32(f0 == 0)
	G = iP
	ds = f0
	dt = dq
	goto ar
b5:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	fZ = iO
	goto b6
as:
	if bD != 0 {
		gf = bD
		gg = ds
		gh = dt
		gi = dp
		gj = aO
		dz = aP
		goto aA
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bE
	iR = *(*int32)(unsafe.Add(a, uint32(c+176)))
	bF = iR - G
	f1 = d + 12
	if bE < bF {
		goto b7
	}
b8:
	f8 = 0
b9:
	f9 = f8
ca:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = base.B2i32(ga == 0)
	au = f9
	av = ga
	du = bF
	goto at
n:
	f7 = G + bG - 1
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if iT != 95 {
		f8 = bG
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = f7
	f9 = bG
	goto ca
b7:
	aQ = bE
	f2 = bE
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = G + aQ
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[58]))))
	if iS&8 == 0 {
		goto cc
	}
	f5 = base.B2i32(f4 == 95)
	if f5&f2 != 0 {
		goto cd
	}
ce:
	f6 = aQ + 1
	if bF != f6 {
		aQ = f6
		f2 = f5
		goto cb
	}
	bG = bF
	goto n
cc:
	if aQ != 0 {
		bG = aQ
		goto n
	}
	goto b8
cd:
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3
	goto ce
au:
	if bH != 0 {
		gd = bH
		dv = du
		dw = aO
		dx = aP
		goto ay
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if av == G+au-1 {
		goto cf
	}
	gb = 161
cg:
	bI = gb
	bJ = av - iV
	bK = c + 276
	bL = c + 4
	goto av
cf:
	gb = 162
	goto cg
aw:
	gc = 1
	m.StepsLeft = b - 1
	Fn9221(m, bL, bK, bJ, gc, bI)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == gc {
		q = c
		r = bI
		s = G
		t = au
		u = av
		v = bJ
		w = bK
		x = bL
		y = d
		z = g
		B = h
		A = 4
		goto a
	}
	goto ax
az:
	dy = c + 204
	iZ = *(*int32)(unsafe.Add(a, uint32(dy)))
	ge = au + iZ
	*(*int32)(unsafe.Add(a, uint32(dy))) = ge
	gl = ge
	dD = dy
	dE = au
	dF = av
	dG = dv
	dH = dw
	dI = dx
	goto aF
aB:
	i1 = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if uint32(i1) <= uint32(G) {
		bM = G
		goto o
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if i2 != 95 {
		bM = G
		goto o
	}
	gk = G + 1
	*(*int32)(unsafe.Add(a, uint32(c+204))) = gk
	bM = gk
o:
	dA = *(*int32)(unsafe.Add(a, uint32(c+200)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bN = bM - dA
	dB = bM
	dC = dA
	bO = c + 276
	bP = dA - i3
	bQ = c + 4
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn9221(m, bQ, bO, bP, bN, 160)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		q = c
		r = bN
		s = dB
		t = dC
		u = bO
		v = bP
		w = bQ
		x = dz
		y = d
		z = g
		B = h
		A = 5
		goto a
	}
	goto aE
aG:
	i7 = 16
	*(*uint16)(unsafe.Add(a, uint32(c+392))) = uint16(i7)
	e = c
	p = 72
	I = dD
	J = dE
	K = dF
	L = dG
	N = dH
	O = dI
	k = d
	P = f
	Q = g
	R = h
	goto b
aI:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bU
	dL = bR - ac
	gq = aj + 12
	if bU < dL {
		goto ch
	}
ci:
	gx = 0
cj:
	gy = gx
ck:
	gz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bW = base.B2i32(gz == 0)
	aw = gy
	aS = gz
	goto aJ
p:
	gw = ac + bV - 1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if ja != 95 {
		gx = bV
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = gw
	gy = bV
	goto ck
ch:
	aR = bU
	gr = bU
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = ac + aR
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[58]))))
	if i9&8 == 0 {
		goto cm
	}
	gu = base.B2i32(gt == 95)
	if gu&gr != 0 {
		goto cn
	}
co:
	gv = aR + 1
	if dL != gv {
		aR = gv
		gr = gu
		goto cl
	}
	bV = dL
	goto p
cm:
	if aR != 0 {
		bV = aR
		goto p
	}
	goto ci
cn:
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs
	goto co
aK:
	if bW != 0 {
		gC = bW
		dM = dJ
		dN = dK
		dO = bR
		goto aO
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if aS == aw+ac-1 {
		goto cp
	}
	gA = 161
cq:
	bX = gA
	bY = aa + 276
	bZ = aS - jc
	b0 = aa + 4
	goto aL
cp:
	gA = 162
	goto cq
aM:
	gB = 1
	m.StepsLeft = b - 1
	Fn9221(m, b0, bY, bZ, gB, bX)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == gB {
		q = aa
		r = bX
		s = aw
		t = aS
		u = bY
		v = bZ
		w = b0
		x = ac
		y = aj
		z = bT
		B = cO
		A = 6
		goto a
	}
	goto aN
aP:
	jg = 16
	*(*uint16)(unsafe.Add(a, uint32(aa+392))) = uint16(jg)
	dP = aa + 204
	jh = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aw + jh
	e = aa
	p = 72
	I = aw
	J = dP
	K = dM
	L = dN
	N = dO
	O = ac
	k = aj
	P = bS
	Q = bT
	R = cO
	goto b
aR:
	dR = i + 204
	dS = aU + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	if uint32(dS) < uint32(aT) {
		goto cr
	}
	gH = 0
cs:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(gH&255)+uint32(_consts[58]))))
	gI = int32(uint32(jk&64) >> 6)
	jl = *(*int32)(unsafe.Add(a, uint32(dR)))
	b1 = base.B2i32(gI == 0)
	H = jl
	dT = gI
	dU = dR
	goto aS
cr:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	gH = jj
	goto cs
aT:
	if b1 != 0 {
		gX = b1
		gY = dT
		gZ = dU
		g0 = dQ
		g1 = aT
		d0 = aU
		goto a1
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b2
	gJ = ad + 12
	jn = *(*int32)(unsafe.Add(a, uint32(i+176)))
	b3 = jn - H
	if b2 < b3 {
		goto ct
	}
cu:
	gQ = 0
cv:
	gR = gQ
cw:
	gS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	b5 = base.B2i32(gS == 0)
	ax = gR
	ay = gS
	dV = b3
	goto aU
q:
	gP = H + b4 - 1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	if jp != 95 {
		gQ = b4
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gP
	gR = b4
	goto cw
ct:
	gK = b2
	aX = b2
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = H + aX
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	jo = int32(*(*int8)(unsafe.Add(a, uint32(gM)+uint32(_consts[58]))))
	if 0 <= jo {
		goto cy
	}
	gN = base.B2i32(gM == 95)
	if gN&gK != 0 {
		goto cz
	}
cA:
	gO = aX + 1
	if b3 != gO {
		gK = gN
		aX = gO
		goto cx
	}
	b4 = b3
	goto q
cy:
	if aX != 0 {
		b4 = aX
		goto q
	}
	goto cu
cz:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL
	goto cA
aV:
	if b5 != 0 {
		gV = b5
		dW = dV
		dX = aT
		dY = aU
		goto aZ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if ay == H+ax-1 {
		goto cB
	}
	gT = 161
cC:
	b6 = gT
	b7 = ay - jr
	b8 = i + 276
	b9 = i + 4
	goto aW
cB:
	gT = 162
	goto cC
aX:
	gU = 1
	m.StepsLeft = b - 1
	Fn9221(m, b9, b8, b7, gU, b6)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == gU {
		q = i
		r = b6
		s = H
		t = ax
		u = ay
		v = b7
		w = b8
		x = b9
		y = ad
		z = aW
		B = a9
		A = 7
		goto a
	}
	goto aY
a0:
	dZ = i + 204
	jv = *(*int32)(unsafe.Add(a, uint32(dZ)))
	gW = ax + jv
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gW
	g3 = gW
	d4 = dZ
	d5 = ax
	d6 = ay
	d7 = dW
	d8 = dX
	d9 = dY
	goto a6
a2:
	jx = *(*int32)(unsafe.Add(a, uint32(i+176)))
	if uint32(jx) <= uint32(H) {
		ca = H
		goto r
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if jy != 95 {
		ca = H
		goto r
	}
	g2 = H + 1
	*(*int32)(unsafe.Add(a, uint32(i+204))) = g2
	ca = g2
r:
	d1 = *(*int32)(unsafe.Add(a, uint32(i+200)))
	jz = *(*int32)(unsafe.Add(a, uint32(i+172)))
	cb = ca - d1
	d2 = ca
	d3 = d1
	cc = i + 276
	cd = d1 - jz
	ce = i + 4
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn9221(m, ce, cc, cd, cb, 159)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		q = i
		r = cb
		s = d2
		t = d3
		u = cc
		v = cd
		w = ce
		x = d0
		y = ad
		z = aW
		B = a9
		A = 8
		goto a
	}
	goto a5
a7:
	jD = 32
	*(*uint16)(unsafe.Add(a, uint32(i+392))) = uint16(jD)
	e = i
	p = 72
	I = d4
	J = d5
	K = d6
	L = d7
	N = d8
	O = d9
	k = ad
	P = aV
	Q = aW
	R = a9
	goto b
a9:
	cn = g4
	goto ba
bb:
	m.StepsLeft = b - 1
	jG = Fn9406(m, aY, cn)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		q = aY
		r = cn
		s = cf
		t = cg
		u = ch
		v = ci
		w = cj
		x = ck
		y = aZ
		z = cm
		B = cP
		A = 9
		goto a
	}
	ea = jG
	goto bc
be:
	cw = g5
	goto bf
bg:
	m.StepsLeft = b - 1
	jL = Fn9406(m, a0, cw)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		q = a0
		r = cw
		s = co
		t = cp
		u = cq
		v = cr
		w = cs
		x = ct
		y = a1
		z = cv
		B = cQ
		A = 10
		goto a
	}
	eb = jL
	goto bh
bj:
	*(*int64)(unsafe.Add(a, uint32(az+400))) = 0
	g8 = az + 408
	jP = *(*int32)(unsafe.Add(a, uint32(az+200)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = jP
	e = az
	p = 72
	I = g8
	J = ec
	K = ed
	L = ee
	N = ef
	O = eg
	k = eh
	P = ei
	Q = ej
	R = eS
	goto b
bk:
	g9 = 0
	eo = g9
	a2 = aA
	aB = g9
	cz = cy
	cR = base.I64_extend_i32_u(cx)&255 - 48
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cA = base.B2i32(uint32((ep-58)&255) < 246)
	if cA == 0 {
		goto cE
	}
	if ep&255 != 95 {
		hd = eo
		he = a2
		hf = aB
		es = cz
		hC = cR
		goto cF
	}
	if aB != 0 {
		goto cG
	}
	ha = a2
cH:
	if eo&1 != 0 {
		goto cI
	}
	hb = aB
cJ:
	eq = hb
	er = cz + 1
	eU = cR
cK:
	hc = a2 + 1
	if ak != hc {
		eo = cA
		a2 = hc
		aB = eq
		cz = er
		cR = eU
		goto cD
	}
	hd = cA
	he = ak
	hf = eq
	es = er
	hC = eU
cF:
	cB = hd
	Y = he
	aC = hf
	et = cA
	cC = base.B2i32(es == 0)
	am = es
	ap = hC
	goto bl
cE:
	eq = aB
	er = cz
	eU = cR*10 + base.I64_extend_i32_u(ep)&15
	goto cK
cG:
	ha = aB
	goto cH
cI:
	hb = ha
	goto cJ
bm:
	if cC != 0 {
		ex = cB
		aD = aC
		aE = et
		ey = cC
		aF = ak
		ao = aA
		goto i
	}
	cD = Y - 1
	if aC != 0 {
		goto cL
	}
	eu = cD
cM:
	if cB&1 != 0 {
		goto cN
	}
	an = aC
cO:
	jS = base.B2i32(an == 0)
	if an == 0 {
		ex = jS
		aD = an
		aE = cD
		ey = eu
		aF = ak
		ao = aA
		goto i
	}
	jT = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if an == cD {
		goto cP
	}
	hg = 161
cQ:
	cE = hg
	ev = an
	ew = cD
	cF = an - jT
	cG = j + 276
	cH = j + 4
	goto bn
cL:
	eu = aC
	goto cM
cN:
	an = eu
	goto cO
cP:
	hg = 162
	goto cQ
bo:
	hh = 1
	m.StepsLeft = b - 1
	Fn9221(m, cH, cG, cF, hh, cE)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == hh {
		q = j
		r = cE
		s = Y
		t = ev
		u = ew
		v = cF
		w = cG
		x = cH
		y = ae
		z = am
		B = ap
		A = 11
		goto a
	}
	goto bp
bq:
	hi = j + 204
	jX = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = hi
	hk = jX
	goto br
bs:
	if uint32(Y-(ao+am)+1) <= 19 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(j+204))) = Y
	hl = 72
	hm = *(*int32)(unsafe.Add(a, uint32(j+176)))
	j0 = base.B2i32(uint32(hm) <= uint32(Y))
	if uint32(hm) <= uint32(Y) {
		e = j
		p = hl
		I = Y
		J = aD
		K = aE
		L = j0
		N = aF
		O = ao
		k = ae
		P = al
		Q = am
		R = ap
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	j1 = base.B2i32(af == 46)
	if af == 46 {
		eA = af
		eB = j1
		goto s
	}
	ez = base.B2i32(af == 101)
	if af == 101 {
		eA = af
		eB = ez
		goto s
	}
	hn = base.B2i32(af != 69)
	if af != 69 {
		e = j
		p = hl
		I = hn
		J = aD
		K = aE
		L = ez
		N = aF
		O = ao
		k = ae
		P = al
		Q = am
		R = ap
		goto b
	}
	eA = hn
	eB = ez
s:
	cI = ae + 11
	eC = eA
	eD = eB
	goto bt
cR:
	*(*int64)(unsafe.Add(a, uint32(j+400))) = ap
	jZ = *(*int32)(unsafe.Add(a, uint32(j+200)))
	*(*int32)(unsafe.Add(a, uint32(j+408))) = jZ
	goto cS
bu:
	m.StepsLeft = b - 1
	j3 = Fn9406(m, j, cI)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		q = j
		r = cI
		s = eC
		t = aD
		u = aE
		v = eD
		w = aF
		x = ao
		y = ae
		z = am
		B = ap
		A = 12
		goto a
	}
	ho = j3
	goto bv
bw:
	hp = *(*int32)(unsafe.Add(a, uint32(e+176)))
	hq = *(*int32)(unsafe.Add(a, uint32(e+204)))
	a3 = hp
	aG = hq
	eE = base.B2i32(uint32(hp) <= uint32(hq))
	goto bx
by:
	if eE != 0 {
		cN = a3
		l = aG
		goto e
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if j7 != 46 {
		cN = a3
		l = aG
		goto e
	}
	hr = aG + 1
	if uint32(hr) < uint32(a3) {
		goto cT
	}
	eF = 0
cU:
	cJ = 255
	hs = e + 204
	cK = *(*int32)(unsafe.Add(a, uint32(hs)))
	j9 = base.B2i32(base.B2i32(uint32((eF&cJ-48)&cJ) < 10) == 0)
	if base.B2i32(uint32((eF&cJ-48)&cJ) < 10) == 0 {
		cN = j9
		l = cK
		goto e
	}
	ka = *(*int32)(unsafe.Add(a, uint32(e+176)))
	ht = cK + 2
	eG = ka - ht
	eH = 0
	if eG <= eH {
		eI = eH
		goto t
	}
	cL = eH
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ht+cL))))
	if uint32((kb-58)&255) < 246 {
		eI = cL
		goto t
	}
	hu = cL + 1
	if eG != hu {
		cL = hu
		goto cV
	}
	eI = eG
t:
	kc = *(*int32)(unsafe.Add(a, uint32(e+172)))
	cM = eI + 2
	eJ = cK
	eK = hs
	eL = cK - kc
	eM = e + 276
	eN = e + 4
	goto bz
cT:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	eF = j8
	goto cU
bA:
	m.StepsLeft = b - 1
	Fn9221(m, eN, eM, eL, cM, 158)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		q = e
		r = p
		s = cM
		t = eJ
		u = eK
		v = eL
		w = eM
		x = eN
		y = k
		z = Q
		B = R
		A = 13
		goto a
	}
	goto bB
bC:
	kg = *(*int32)(unsafe.Add(a, uint32(eK)))
	hv = kg
	goto bD
bE:
	eO = 72
	if p == eO {
		goto cW
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+176)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+11)))
	if kl != 0 {
		goto f
	}
	if uint32(ah) <= uint32(l) {
		goto f
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if km != 114 {
		goto f
	}
	a5 = l + 1
	*(*int32)(unsafe.Add(a, uint32(e+204))) = a5
	hx = 61
	if uint32(ah) <= uint32(a5) {
		Z = hx
		ai = ah
		ab = a5
		goto c
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if kn != 105 {
		Z = hx
		ai = ah
		ab = a5
		goto c
	}
	eP = 62
	eQ = ah
	eR = 2
u:
	hA = eR + l
	*(*int32)(unsafe.Add(a, uint32(e+204))) = hA
	Z = eP
	ai = eQ
	ab = hA
c:
	if uint32(ai) <= uint32(ab) {
		a7 = Z
		a8 = k
		goto d
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if a6 == 0 {
		a7 = Z
		a8 = k
		goto d
	}
	if a6 < 0 {
		goto g
	}
	if uint32((a6-97)&255) < 26 {
		goto g
	}
	if a6 == 95 {
		goto g
	}
	if 25 < uint32((a6-65)&255) {
		a7 = Z
		a8 = k
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e+204))) = l
	hB = p
	goto bF
v:
	Z = p
	ai = ah
	ab = l
	goto c
w:
	eP = hz
	eQ = hy
	eR = 1
	goto u
cW:
	ag = *(*int32)(unsafe.Add(a, uint32(e+176)))
	if uint32(ag) <= uint32(l) {
		goto cX
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ki == 114 {
		goto cY
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if kk != 105 {
		goto cZ
	}
	hy = ag
	hz = 73
	goto w
cX:
	Z = eO
	ai = ag
	ab = l
	goto c
cY:
	a4 = l + 1
	*(*int32)(unsafe.Add(a, uint32(e+204))) = a4
	hw = 74
	if uint32(ag) <= uint32(a4) {
		Z = hw
		ai = ag
		ab = a4
		goto c
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if kj != 105 {
		Z = hw
		ai = ag
		ab = a4
		goto c
	}
	eP = 75
	eQ = ag
	eR = 2
	goto u
cZ:
	Z = eO
	ai = ag
	ab = l
	goto c
f:
	if uint32(ah) <= uint32(l) {
		goto v
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ko != 105 {
		goto v
	}
	hy = ah
	hz = 60
	goto w
bG:
	m.G0 = a8 + 16
	m.StepsLeft = b
	return a7
}
