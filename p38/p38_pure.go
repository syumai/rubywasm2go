package p38

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p28"
	"math"
	"unsafe"
)

func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, pK, pL, pM, pN, pO, Y, pP, pQ, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, f int32
	var aD, e4, mz, dw, mA, bM, bN, bO, bP, bQ, hB, bR, cb, bS, bT, cc int32
	var cd, ce, cf, cg, ch, ci, bU, qd, qe, qf, qg, qh, qi, qj, g, qk int32
	var mB, mC, hC, e, ql, mD, hD, qm, qn, qo, qp, qq, dx, qr, qs, qt int32
	var qu, qv, hE, hF, e5, mE, mF, qw, qx, qy, qz, qA, qB, qC, mG, qD int32
	var qE, hG, mH, qF, qG, qH, hH, hI, qI, mI, qJ, qK, mJ, qL, qM, qN int32
	var qO, qP, qQ, qR, dy, qS, qT, qU, mK, qV, c, qW, mL, qX, mM, qY int32
	var bV, hJ, hK, qZ, e6, q0, q1, q2, q3, q4, e7, q5, q6, q7, q8, bz int32
	var cj, dz, mN, q9, ra, rb, rc, rd, re, rf, hL, rg, ck, rh, ri, mO int32
	var mP, mQ, e8, e9, rj, hM, mR, rk, mS, rl, rm, rn, mT, ro, mU, fa int32
	var fb, rp, rq, hN, rr, mV, rs, rt, mW, mX, mY, mZ, ru, rv, rw, rx int32
	var ry, rz, fc, rA, rB, rC, m0, m1, rD, d, rE, rF, fd, rG, fe, rH int32
	var dA, rI, dB, hO, rJ, hP, dC, rK, hQ, dD, rL, hR, dE, rM, hS, dF int32
	var rN, hT, dG, rO, hU, cl, m2, rP, m3, ff, hV, rQ, dH, dI, a7, au int32
	var an, ak, P, al, Q, ao, Z, R, S, T, U, I, J, V, K, L int32
	var N, O, rR, rS, m4, rT, rU, rV, rW, rX, hW, rY, rZ, av, m5, r0 int32
	var r1, r2, r3, r4, r5, r6, cm, r7, hX, r8, r9, m6, m7, hY, sa, m8 int32
	var sb, sc, m9, sd, se, cn, sf, sg, na, sh, si, sj, sk, sl, sm, sn int32
	var so, sp, nb, sq, sr, nc, ss, dJ, dK, st, su, sv, sw, sx, sy, hZ int32
	var sz, sA, sB, sC, sD, nd, ne, nf, ng, h0, h1, sE, dL, sF, sG, sH int32
	var sI, sJ, dM, sK, sL, sM, sN, sO, dN, co, nh, ni, h2, sP, sQ, sR int32
	var sS, sT, sU, sV, fg, sW, sX, nj, sY, sZ, h3, bA, s0, fh, s1, nk int32
	var s2, s3, fi, s4, s5, fj, s6, s7, nl, s8, h4, s9, ta, tb, h5, h6 int32
	var h7, tc, nm, td, te, tf, h8, h9, ia, ib, ic, tg, th, ti, tj, tk int32
	var tl, dO, tm, tn, to, tp, tq, fk, tr, fl, ts, tt, tu, fm, tv, tw int32
	var dP, tx, ty, tz, tA, tB, dQ, tC, tD, tE, tF, tG, dR, cp, nn, no int32
	var id, tH, tI, tJ, tK, tL, tM, tN, fn, tO, tP, np, tQ, tR, ie, bB int32
	var tS, fo, tT, nq, tU, tV, fp, tW, tX, fq, tY, tZ, nr, t0, ig, t1 int32
	var t2, t3, ih, ii, ij, t4, ns, t5, t6, t7, ik, il, im, in, io, t8 int32
	var t9, ua, ub, uc, ud, dS, ue, uf, ug, uh, ui, nt, uj, uk, fr, ul int32
	var um, un, fs, uo, up, ft, uq, ur, us, cq, nu, ut, fu, uu, uv, uw int32
	var ux, nv, bW, uy, nw, a3, ip, uz, uA, nx, ny, nz, nA, cr, nB, nC int32
	var nD, nE, nF, uB, fv, cs, uC, nG, uD, uE, fw, uF, nH, dT, ct, uG int32
	var iq, nI, aK, dU, bC, aE, uH, uI, fx, uJ, uK, uL, fy, uM, uN, fz int32
	var uO, uP, uQ, cu, nJ, uR, fA, uS, uT, uU, uV, nK, bX, uW, nL, ap int32
	var ir, uX, uY, nM, nN, nO, nP, cv, nQ, nR, nS, nT, nU, uZ, fB, cw int32
	var u0, nV, u1, u2, fC, u3, nW, cx, cy, u4, nX, nY, nZ, aL, dV, bD int32
	var bk, aw, ax, u5, u6, fD, u7, u8, u9, fE, va, vb, fF, vc, vd, ve int32
	var cz, n0, vf, fG, vg, vh, vi, vj, n1, bE, vk, n2, aq, is, vl, vm int32
	var n3, n4, n5, n6, cA, n7, n8, n9, oa, ob, vn, fH, dW, vo, oc, vp int32
	var vq, fI, vr, od, cB, cC, vs, oe, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, vt, vu, fJ, vv int32
	var vw, vx, dX, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, vy, vz, vA, of, og, iN, iO, iP, iQ int32
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, vB int32
	var vC, f4, f5, vD, vE, vF, oh, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, vG, vH, f6, vI, vJ int32
	var vK, oi, oj, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, vL, vM, f7, f8, vN, vO, vP, ok, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, vQ, vR, f9, vS, vT, vU, ol, om, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, vV, vW, ga int32
	var gb, vX, vY, vZ, on, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, v0, v1, gc, v2, v3, v4, ay int32
	var bY, cD, bu, a8, bl, aM, aN, aO, ar, aP, aQ, aR, aS, aT, aU, az int32
	var aV, aW, aX, aY, v5, v6, gd, bm, v7, v8, v9, kG, wa, ge, wb, gf int32
	var wc, wd, we, cE, oo, wf, gg, wg, wh, wi, wj, op, bF, wk, oq, kH int32
	var as, wl, wm, or, os, ot, ou, cF, ov, ow, ox, oy, oz, wn, gh, dY int32
	var wo, oA, wp, wq, gi, wr, oB, gj, cG, ws, oC, oD, kI, kJ, kK, wt int32
	var wu, gk, gl, wv, ww, wx, oE, kL, kM, kN, kO, wy, wz, gm, wA, wB int32
	var wC, gn, gp, gq, gr, gs, wD, oF, oG, kP, bZ, cH, cI, cJ, b0, cK int32
	var cL, cM, cN, bn, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, wE, wF int32
	var gt, wG, wH, wI, gu, wJ, wK, gv, wL, wM, wN, wO, oH, oI, wP, oJ int32
	var oK, gw, oL, oM, gx, dZ, oN, gy, oO, gz, gA, gB, d0, oP, d1, gC int32
	var gD, gE, gF, gG, gH, gI, wQ, wR, gJ, gK, d2, d3, gL, wS, wT, wU int32
	var gM, wV, oQ, oR, oS, bo, at, a4, d4, cY, aZ, a9, aA, aF, ab, b1 int32
	var W, aG, ac, ad, ae, af, ag, ah, ai, wW, gN, wX, gO, wY, gP, wZ int32
	var oT, w0, w1, kQ, w2, kR, oU, w3, gQ, gR, oV, oW, oX, gS, d5, w4 int32
	var w5, gT, bv, w6, w7, w8, ba, w9, bb, xa, xb, xc, oY, oZ, gU, cZ int32
	var bp, xd, bG, xe, c0, xf, o0, d6, xg, gV, c1, gW, gX, b2, bH, b3 int32
	var bI, c2, xh, o1, gY, kS, xi, o2, xj, xk, o3, o4, gZ, d7, xl, bw int32
	var xm, xn, xo, b4, d8, g0, xp, kT, kU, xq, xr, g1, xs, xt, o5, o6 int32
	var kV, c3, a5, bx, kW, kX, bq, bc, a0, kY, xu, g2, br, bs, bd, be int32
	var bf, xv, xw, xx, g3, xy, xz, bJ, xA, c4, xB, d9, xC, g4, g5, bK int32
	var bL, xD, o7, g6, kZ, xE, o8, xF, xG, o9, pa, ea, k0, xH, pb, pc int32
	var pd, pe, by, xI, xJ, xK, b5, eb, g7, g8, k1, g9, xL, xM, xN, xO int32
	var xP, xQ, xR, pf, pg, ph, pi, pj, k2, aH, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, xS, k3, xT, xU, pk, k4, pl, pm, b6, pn, po, pp, pq int32
	var pr, ps, xV, hj, hk, xW, pt, xX, xY, hl, xZ, pu, ec, ed, x0, x1 int32
	var x2, pv, hm, hn, ee, x3, pw, px, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, x4, x5, ho, hp int32
	var x6, x7, x8, py, pz, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, x9, ya, hq, hr, yb, yc, yd int32
	var hs, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, ye, yf, ht, yg, yh, yi, eA, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, yj, yk, hu, yl, ym, yn, pA, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, yo, yp int32
	var hv, yq, yr, ys, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, yt, yu, l7, yv, yw, yx int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, yy, yz, yA, yB, yC, yD, aa, yE int32
	var yF, yG int32
	var pB, yH, yI, b7, b8, pC, bg, a6, yJ, b9, yK, yL, l8, l9, yM, ma float64
	var mb, pD, yN, eX, dq, bh, eY, mc, md, pE, ca, dr, pF, bt, bi, me float64
	var pG, aI, aJ, aB, aC, mf, mg, hw, hx, mh, mi, mj, mk, ml, mm, mn float64
	var mo, mp, mq, mr, ms, a1, a2, ds, dt, hy, hz, pH, X, eZ, yO, yP float64
	var yQ, pI, am, bj, hA, mt, mu, mv, mw, e0, e1, du, dv, mx, my, e2 float64
	var e3, G, H float64
	var pJ int64
	_, _ = td, t5
	aj = 0
	pB = float64(0)
	pK = m.G1
	if pK == 2 {
		goto Q
	}
	f = l0
	aD = l1
	e4 = l2
	mz = aj
	dw = aj
	mA = aj
	bM = aj
	bN = aj
	bO = aj
	bP = aj
	bQ = aj
	hB = aj
	bR = aj
	cb = aj
	bS = aj
	bT = aj
	cc = aj
	cd = aj
	ce = aj
	cf = aj
	cg = aj
	ch = aj
	ci = aj
	bU = aj
	b7 = pB
	b8 = pB
R:
	qd = m.G1
	if qd == 2 {
		goto S
	}
	g = aj
T:
	qk = m.G1
	if qk == 0 {
		goto U
	}
	hC = mz
	e = mA
V:
	ql = m.G1
	mD = 0
	if base.B2i32(ql == mD)|base.B2i32(g == mD) != 0 {
		goto W
	}
	c = hB
X:
	qW = m.G1
	if qW == 0 {
		goto Y
	}
	hJ = e4
	hK = hC
Z:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(g == 1) != 0 {
		goto aa
	}
	d = hJ
ab:
	rE = m.G1
	if rE == 0 {
		goto ac
	}
	fd = hK
ad:
	rG = m.G1
	if rG == 0 {
		goto ae
	}
	a7 = aD
	au = fd
	an = dw
	ak = bM
	P = bN
	al = bO
	Q = bP
	ao = bQ
	Z = bR
	R = cb
	S = bS
	T = bT
	U = cc
	I = cd
	J = ce
	V = cf
	K = cg
	L = ch
	N = ci
	O = bU
	bg = b7
	a6 = b8
af:
	rR = m.G1
	if rR == 0 {
		goto ag
	}
ah:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(g == 2) != 0 {
		goto ai
	}
	bh = bg
aj:
	sD = m.G1
	if sD == 0 {
		goto ak
	}
	h1 = a7
	md = a6
al:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(g == 3) != 0 {
		goto am
	}
an:
	tq = m.G1
	if tq != 0 {
		goto ao
	}
	pE = float64(2.299161e+06)
ap:
	fk = h1
	ca = pE
	dr = md
m:
	tr = m.G1
	if tr != 0 {
		goto aq
	}
	fl = e + 248
ar:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(g == 4) != 0 {
		goto as
	}
	fm = fl
at:
	tv = m.G1
	if tv == 0 {
		goto au
	}
av:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(g == 5) != 0 {
		goto aw
	}
y:
	ui = m.G1
	if ui != 0 {
		goto ax
	}
	pF = ca
ay:
	nt = fm
	bt = ca
	bi = pF
az:
	uj = m.G1
	if uj == 0 {
		goto aA
	}
	fr = nt
aB:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(g == 6) != 0 {
		goto aC
	}
	fs = fr
aD:
	uo = m.G1
	if uo == 0 {
		goto aE
	}
	ft = fs
aF:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(g == 7) != 0 {
		goto aG
	}
	cq = ft
aH:
	nu = 1
	ut = m.G1
	if ut != 0 {
		goto aI
	}
	fu = base.B2i32(cq&nu == 0)
aJ:
	uu = m.G1
	if fu|uu == 0 {
		bW = cq >> (uint(nu) % 32)
		goto aK
	}
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(g == 8) != 0 {
		goto aL
	}
	nv = ao
aM:
	bW = nv
aK:
	uy = m.G1
	if uy == 0 {
		goto aN
	}
	a3 = cq
	ip = fu
aO:
	uz = m.G1
	if uz == 0 {
		goto aP
	}
	fv = ip
	cs = an
aQ:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(g == 9) != 0 {
		goto aR
	}
	fw = fv
aS:
	uF = m.G1
	if uF == 0 {
		goto aT
	}
	dT = fw
	ct = cs
e:
	uG = m.G1
	if uG == 0 {
		goto aU
	}
	nI = dT
	pG = bt
aV:
	aK = a3
	dU = nI
	bC = ct
	aE = bW
	aI = pG
	aJ = bi
f:
	uH = m.G1
	if uH == 0 {
		goto aW
	}
	fx = dU
aX:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(g == 10) != 0 {
		goto aY
	}
	fy = fx
aZ:
	uM = m.G1
	if uM == 0 {
		goto a0
	}
	fz = fy
a1:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(g == 11) != 0 {
		goto a2
	}
	cu = fz
a3:
	nJ = 1
	uR = m.G1
	if uR != 0 {
		goto a4
	}
	fA = base.B2i32(cu&nJ == 0)
a5:
	uS = m.G1
	if fA|uS == 0 {
		bX = cu >> (uint(nJ) % 32)
		goto a6
	}
	uT = m.G1
	if base.B2i32(uT == 0)|base.B2i32(g == 12) != 0 {
		goto a7
	}
	nK = al
a8:
	bX = nK
a6:
	uW = m.G1
	if uW == 0 {
		goto a9
	}
	ap = cu
	ir = fA
ba:
	uX = m.G1
	if uX == 0 {
		goto bb
	}
	fB = ir
	cw = ak
bc:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(g == 13) != 0 {
		goto bd
	}
	fC = fB
be:
	u3 = m.G1
	if u3 == 0 {
		goto bf
	}
	cx = fC
	cy = cw
g:
	u4 = m.G1
	if u4 == 0 {
		goto bg
	}
	nY = aK
	nZ = ap
bh:
	aL = nY
	dV = nZ
	bD = cx
	bk = cy
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
h:
	u5 = m.G1
	if u5 == 0 {
		goto bi
	}
	fD = dV
bj:
	u7 = m.G1
	if base.B2i32(u7 == 0)|base.B2i32(g == 14) != 0 {
		goto bk
	}
	fE = fD
bl:
	va = m.G1
	if va == 0 {
		goto bm
	}
	fF = fE
bn:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(g == 15) != 0 {
		goto bo
	}
	cz = fF
bp:
	n0 = 1
	vf = m.G1
	if vf != 0 {
		goto bq
	}
	fG = base.B2i32(cz&n0 == 0)
br:
	vg = m.G1
	if fG|vg == 0 {
		bE = cz >> (uint(n0) % 32)
		goto bs
	}
	vh = m.G1
	if base.B2i32(vh == 0)|base.B2i32(g == 16) != 0 {
		goto bt
	}
	n1 = Z
bu:
	bE = n1
bs:
	vk = m.G1
	if vk == 0 {
		goto bv
	}
	aq = cz
	is = fG
bw:
	vl = m.G1
	if vl == 0 {
		goto bx
	}
	fH = is
	dW = bk
by:
	vo = m.G1
	if base.B2i32(vo == 0)|base.B2i32(g == 17) != 0 {
		goto bz
	}
	fI = fH
bA:
	vr = m.G1
	if fI != 0 {
		goto bB
	}
	od = 1
bC:
	if od == 0 {
		ay = f
		bY = aL
		cD = aq
		bu = fI
		a8 = dW
		bl = P
		aM = aw
		aN = Q
		aO = ax
		ar = bE
		aP = R
		aQ = S
		aR = T
		aS = U
		aT = I
		aU = J
		az = V
		aV = K
		aW = L
		aX = N
		aY = O
		a1 = aB
		a2 = aC
		goto c
	}
	cB = fI
	cC = dW
n:
	vs = m.G1
	if vs == 0 {
		goto bD
	}
	it = aL
	iu = aq
	iv = cB
	iw = cC
	ix = P
	iy = aw
	iz = Q
	iA = ax
	iB = bE
	iC = R
	iD = S
	iE = T
	iF = U
	iG = I
	iH = J
	iI = V
	iJ = K
	iK = L
	iL = N
	iM = O
	mf = aB
	mg = aC
bE:
	vt = m.G1
	if vt == 0 {
		goto bF
	}
	fJ = f
bG:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(g == 18) != 0 {
		goto bH
	}
bI:
	vx = m.G1
	if vx == 0 {
		goto bJ
	}
	dX = fJ
	fK = it
	fL = iu
	fM = iv
	fN = iw
	fO = ix
	fP = iy
	fQ = iz
	fR = iA
	fS = iB
	fT = iC
	fU = iD
	fV = iE
	fW = iF
	fX = iG
	fY = iH
	fZ = iI
	f0 = iJ
	f1 = iK
	f2 = iL
	f3 = iM
	hw = mf
	hx = mg
z:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(g == 19) != 0 {
		goto bK
	}
bL:
	vA = m.G1
	if vA == 0 {
		goto bM
	}
	of = dX
	og = fK
	iN = fL
	iO = fM
	iP = fN
	iQ = fO
	iR = fP
	iS = fQ
	iT = fR
	iU = fS
	iV = fT
	iW = fU
	iX = fV
	iY = fW
	iZ = fX
	i0 = fY
	i1 = fZ
	i2 = f0
	i3 = f1
	i4 = f2
	i5 = f3
	mh = hw
	mi = hx
bN:
	vB = m.G1
	if vB == 0 {
		goto bO
	}
	f4 = of
	f5 = og
bP:
	vD = m.G1
	if base.B2i32(vD == 0)|base.B2i32(g == 20) != 0 {
		goto bQ
	}
bR:
	vF = m.G1
	if vF == 0 {
		goto bS
	}
	oh = f4
	i6 = f5
	i7 = iN
	i8 = iO
	i9 = iP
	ja = iQ
	jb = iR
	jc = iS
	jd = iT
	je = iU
	jf = iV
	jg = iW
	jh = iX
	ji = iY
	jj = iZ
	jk = i0
	jl = i1
	jm = i2
	jn = i3
	jo = i4
	jp = i5
	mj = mh
	mk = mi
bT:
	vG = m.G1
	if vG == 0 {
		goto bU
	}
	f6 = oh
bV:
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(g == 21) != 0 {
		goto bW
	}
bX:
	vK = m.G1
	if vK == 0 {
		goto bY
	}
	oi = f6
	oj = i6
	jq = i7
	jr = i8
	js = i9
	jt = ja
	ju = jb
	jv = jc
	jw = jd
	jx = je
	jy = jf
	jz = jg
	jA = jh
	jB = ji
	jC = jj
	jD = jk
	jE = jl
	jF = jm
	jG = jn
	jH = jo
	jI = jp
	ml = mj
	mm = mk
bZ:
	vL = m.G1
	if vL == 0 {
		goto b0
	}
	f7 = oi
	f8 = oj
b1:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(g == 22) != 0 {
		goto b2
	}
b3:
	vP = m.G1
	if vP == 0 {
		goto b4
	}
	ok = f7
	jJ = f8
	jK = jq
	jL = jr
	jM = js
	jN = jt
	jO = ju
	jP = jv
	jQ = jw
	jR = jx
	jS = jy
	jT = jz
	jU = jA
	jV = jB
	jW = jC
	jX = jD
	jY = jE
	jZ = jF
	j0 = jG
	j1 = jH
	j2 = jI
	mn = ml
	mo = mm
b5:
	vQ = m.G1
	if vQ == 0 {
		goto b6
	}
	f9 = ok
b7:
	vS = m.G1
	if base.B2i32(vS == 0)|base.B2i32(g == 23) != 0 {
		goto b8
	}
b9:
	vU = m.G1
	if vU == 0 {
		goto ca
	}
	ol = f9
	om = jJ
	j3 = jK
	j4 = jL
	j5 = jM
	j6 = jN
	j7 = jO
	j8 = jP
	j9 = jQ
	ka = jR
	kb = jS
	kc = jT
	kd = jU
	ke = jV
	kf = jW
	kg = jX
	kh = jY
	ki = jZ
	kj = j0
	kk = j1
	kl = j2
	mp = mn
	mq = mo
cb:
	vV = m.G1
	if vV == 0 {
		goto cc
	}
	ga = ol
	gb = om
cd:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(g == 24) != 0 {
		goto ce
	}
cf:
	vZ = m.G1
	if vZ == 0 {
		goto cg
	}
	on = ga
	km = gb
	kn = j3
	ko = j4
	kp = j5
	kq = j6
	kr = j7
	ks = j8
	kt = j9
	ku = ka
	kv = kb
	kw = kc
	kx = kd
	ky = ke
	kz = kf
	kA = kg
	kB = kh
	kC = ki
	kD = kj
	kE = kk
	kF = kl
	mr = mp
	ms = mq
ch:
	v0 = m.G1
	if v0 == 0 {
		goto ci
	}
	gc = on
cj:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(g == 25) != 0 {
		goto ck
	}
cl:
	v4 = m.G1
	if v4 == 0 {
		goto cm
	}
	ay = gc
	bY = km
	cD = kn
	bu = ko
	a8 = kp
	bl = kq
	aM = kr
	aN = ks
	aO = kt
	ar = ku
	aP = kv
	aQ = kw
	aR = kx
	aS = ky
	aT = kz
	aU = kA
	az = kB
	aV = kC
	aW = kD
	aX = kE
	aY = kF
	a1 = mr
	a2 = ms
c:
	v5 = m.G1
	if v5 == 0 {
		goto cn
	}
	gd = bY
	bm = cD
co:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(g == 26) != 0 {
		goto cp
	}
	kG = gd
cq:
	wa = m.G1
	if wa != 0 {
		goto cr
	}
	ge = base.B2i32(kG&-3 == 0)
cs:
	wb = m.G1
	if wb == 0 {
		goto ct
	}
	gf = ge
cu:
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(g == 27) != 0 {
		goto cv
	}
	cE = gf
cw:
	oo = 1
	wf = m.G1
	if wf != 0 {
		goto cx
	}
	gg = base.B2i32(cE&oo == 0)
cy:
	wg = m.G1
	if gg|wg == 0 {
		bF = cE >> (uint(oo) % 32)
		goto cz
	}
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(g == 28) != 0 {
		goto cA
	}
	op = cE
cB:
	bF = op
cz:
	wk = m.G1
	if wk == 0 {
		goto cC
	}
	kH = gg
	as = bl
cD:
	wl = m.G1
	if wl == 0 {
		goto cE
	}
	gh = kH
	dY = a8
cF:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(g == 29) != 0 {
		goto cG
	}
	gi = gh
cH:
	wr = m.G1
	if gi != 0 {
		goto cI
	}
	oB = 1
cJ:
	if oB == 0 {
		gn = ay
		gp = bF
		gq = gi
		gr = dY
		gs = as
		goto o
	}
	gj = gi
	cG = dY
p:
	ws = m.G1
	if ws == 0 {
		goto cK
	}
	oD = bF
	kI = gj
	kJ = cG
	kK = as
cL:
	wt = m.G1
	if wt == 0 {
		goto cM
	}
	gk = ay
	gl = oD
cN:
	wv = m.G1
	if base.B2i32(wv == 0)|base.B2i32(g == 30) != 0 {
		goto cO
	}
cP:
	wx = m.G1
	if wx == 0 {
		goto cQ
	}
	oE = gk
	kL = gl
	kM = kI
	kN = kJ
	kO = kK
cR:
	wy = m.G1
	if wy == 0 {
		goto cS
	}
	gm = oE
cT:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(g == 31) != 0 {
		goto cU
	}
cV:
	wC = m.G1
	if wC == 0 {
		goto cW
	}
	gn = gm
	gp = kL
	gq = kM
	gr = kN
	gs = kO
o:
	wD = m.G1
	if wD == 0 {
		goto cX
	}
	oF = gq
	oG = gs
cY:
	kP = gn
	bZ = gp
	cH = bm
	cI = oF
	cJ = gr
	b0 = oG
	cK = aM
	cL = aN
	cM = aO
	cN = ar
	bn = aP
	cO = aQ
	cP = aR
	cQ = aS
	cR = aT
	cS = aU
	cT = az
	cU = aV
	cV = aW
	cW = aX
	cX = aY
	ds = a1
	dt = a2
A:
	wE = m.G1
	if wE == 0 {
		goto cZ
	}
	gt = kP
c0:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(g == 32) != 0 {
		goto c1
	}
	gu = gt
c2:
	wJ = m.G1
	if wJ == 0 {
		goto c3
	}
	gv = gu
c4:
	wL = m.G1
	if wL|gv != 0 {
		goto c5
	}
	oI = bn >> 1
c6:
	wP = m.G1
	if wP == 0 {
		goto c7
	}
	oJ = cJ
	oK = cO
c8:
	gw = oI
	oL = bZ
	oM = cH
	gx = cI
	dZ = oJ
	oN = b0
	gy = cK
	oO = cL
	gz = cM
	gA = cN
	gB = bn
	d0 = oK
	oP = cP
	d1 = cQ
	gC = cR
	gD = cS
	gE = cT
	gF = cU
	gG = cV
	gH = cW
	gI = cX
	hy = ds
	hz = dt
c9:
	wQ = m.G1
	if wQ == 0 {
		goto da
	}
	gJ = oL
	gK = oM
	d2 = oN
	d3 = oO
	gL = oP
db:
	wS = m.G1
	if base.B2i32(wS == 0)|base.B2i32(g == 34) != 0 {
		goto dc
	}
	gM = gw
dd:
	wV = m.G1
	if wV == 0 {
		goto de
	}
	oR = gM
df:
	oS = oR
	bo = gJ
	at = gK
	a4 = gx
	d4 = dZ
	cY = d2
	aZ = gy
	a9 = d3
	aA = gz
	aF = gA
	ab = gB
	b1 = d0
	W = gL
	aG = d1
	ac = gC
	ad = gD
	ae = gE
	af = gF
	ag = gG
	ah = gH
	ai = gI
	pH = hy
	X = hz
dg:
	wW = m.G1
	if wW == 0 {
		goto dh
	}
	gN = oS
	eZ = pH
di:
	wX = m.G1
	if wX == 0 {
		goto dj
	}
	gO = gN
dk:
	wY = m.G1
	if wY == 0 {
		goto dl
	}
	gP = gO
dm:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(g == 35) != 0 {
		goto dn
	}
	kQ = gP
do:
	w2 = m.G1
	if w2 == 0 {
		goto dp
	}
	oU = kQ
dq:
	w3 = m.G1
	if w3 == 0 {
		goto dr
	}
	oW = oU
	oX = d4
	pI = eZ
ds:
	gS = oW
	d5 = oX
	am = pI
q:
	w4 = m.G1
	if w4 == 0 {
		goto dt
	}
	gT = gS
	bv = d5
du:
	w6 = m.G1
	if base.B2i32(w6 == 0)|base.B2i32(g == 36) != 0 {
		goto dv
	}
dw:
	w8 = m.G1
	if w8 == 0 {
		goto dx
	}
	gV = gT
	c1 = bo
	gW = a4
	gX = bv
	b2 = cY
	bH = aZ
	b3 = a9
	bI = aA
	c2 = b1
dy:
	xh = m.G1
	if xh == 0 {
		goto dz
	}
	gY = gV
	kS = gW
dA:
	xi = m.G1
	if base.B2i32(xi == 0)|base.B2i32(g == 37) != 0 {
		goto dB
	}
	o3 = at
dC:
	o4 = gY
	gZ = o3
	d7 = kS
dD:
	xl = m.G1
	if xl == 0 {
		goto dE
	}
	d8 = o4
	g0 = gX
dF:
	xp = m.G1
	if xp == 0 {
		goto dG
	}
	kU = g0
dH:
	xq = m.G1
	if base.B2i32(xq == 0)|base.B2i32(g == 38) != 0 {
		goto dI
	}
dJ:
	g1 = kU
B:
	xs = m.G1
	if xs == 0 {
		goto dK
	}
	kV = d8
	c3 = c1
	a5 = gZ
	bx = d7
	kW = g1
	kX = b2
	bq = bH
	bc = b3
	a0 = bI
	kY = c2
	bj = am
C:
	xu = m.G1
	if xu == 0 {
		goto dL
	}
	g2 = kV
	br = kW
	bs = kX
	bd = aF
	be = kY
	bf = aG
dM:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(g == 39) != 0 {
		goto dN
	}
	g3 = g2
dO:
	xy = m.G1
	if xy == 0 {
		goto dP
	}
	g4 = g3
	g5 = c3
	bK = bx
	bL = bq
dQ:
	xD = m.G1
	if xD == 0 {
		goto dR
	}
	g6 = g4
	kZ = g5
dS:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(g == 40) != 0 {
		goto dT
	}
	o9 = a5
dU:
	pa = g6
	ea = kZ
	k0 = o9
dV:
	xH = m.G1
	if xH == 0 {
		goto dW
	}
	eb = pa
	g7 = br
	g8 = bs
	k1 = bc
	g9 = a0
dX:
	xL = m.G1
	if xL == 0 {
		goto dY
	}
dZ:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(g == 41) != 0 {
		goto d0
	}
r:
	xO = m.G1
	if xO == 0 {
		goto d1
	}
	ph = eb
	pi = ea
d2:
	pj = ph
	k2 = pi
	aH = k0
	ha = bK
	hb = g7
	hc = g8
	hd = bL
	he = k1
	hf = g9
	hg = bd
	hh = be
	hi = bf
	hA = bj
d3:
	xS = m.G1
	if xS != 0 {
		goto d4
	}
	k3 = base.B2i32(aH == 0)
d5:
	xT = m.G1
	if xT == 0 {
		goto d6
	}
	hj = k3
	hk = k2
d7:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(g == 42) != 0 {
		goto d8
	}
	hl = hj
d9:
	xZ = m.G1
	if hl != 0 {
		goto ea
	}
	pu = 1
eb:
	if pu == 0 {
		hm = hl
		hn = hk
		ee = c
		goto s
	}
	ec = hl
	ed = hk
t:
	x0 = m.G1
	if base.B2i32(x0 == 0)|base.B2i32(g == 43) != 0 {
		goto ec
	}
	pv = c
ed:
	hm = ec
	hn = ed
	ee = pv
s:
	x3 = m.G1
	if x3 == 0 {
		goto ee
	}
	pw = hm
	px = hn
	k5 = aH
	k6 = ha
	k7 = hb
	k8 = hc
	k9 = hd
	la = he
	lb = hf
	lc = ee
	ld = hg
	le = ab
	lf = hh
	lg = W
	lh = hi
	li = ac
	lj = ad
	lk = ae
	ll = af
	lm = ag
	ln = ah
	lo = ai
	mt = hA
	mu = X
ef:
	x4 = m.G1
	if x4 == 0 {
		goto eg
	}
	ho = pw
	hp = px
eh:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(g == 44) != 0 {
		goto ei
	}
ej:
	x8 = m.G1
	if x8 == 0 {
		goto ek
	}
	py = ho
	pz = hp
	lp = k5
	lq = k6
	lr = k7
	ls = k8
	lt = k9
	lu = la
	lv = lb
	lw = lc
	lx = ld
	ly = le
	lz = lf
	lA = lg
	lB = lh
	lC = li
	lD = lj
	lE = lk
	lF = ll
	lG = lm
	lH = ln
	lI = lo
	mv = mt
	mw = mu
el:
	x9 = m.G1
	if x9 == 0 {
		goto em
	}
	hq = py
	hr = pz
en:
	yb = m.G1
	if base.B2i32(yb == 0)|base.B2i32(g == 45) != 0 {
		goto eo
	}
ep:
	yd = m.G1
	if yd == 0 {
		goto eq
	}
	hs = hq
	ef = hr
	eg = lp
	eh = lq
	ei = lr
	ej = ls
	ek = lt
	el = lu
	em = lv
	en = lw
	eo = lx
	ep = ly
	eq = lz
	er = lA
	es = lB
	et = lC
	eu = lD
	ev = lE
	ew = lF
	ex = lG
	ey = lH
	ez = lI
	e0 = mv
	e1 = mw
u:
	ye = m.G1
	if ye == 0 {
		goto er
	}
	ht = hs
es:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(g == 46) != 0 {
		goto et
	}
eu:
	yi = m.G1
	if yi == 0 {
		goto ev
	}
	eA = ht
	c5 = ef
	c6 = eg
	c7 = eh
	c8 = ei
	c9 = ej
	da = ek
	db = el
	dc = em
	dd = en
	de = eo
	df = ep
	dg = eq
	dh = er
	di = es
	dj = et
	dk = eu
	dl = ev
	dm = ew
	dn = ex
	do = ey
	dp = ez
	du = e0
	dv = e1
i:
	yj = m.G1
	if yj == 0 {
		goto ew
	}
	hu = eA
ex:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(g == 47) != 0 {
		goto ey
	}
ez:
	yn = m.G1
	if yn == 0 {
		goto eA
	}
	pA = hu
	lJ = c5
	lK = c6
	lL = c7
	lM = c8
	lN = c9
	lO = da
	lP = db
	lQ = dc
	lR = dd
	lS = de
	lT = df
	lU = dg
	lV = dh
	lW = di
	lX = dj
	lY = dk
	lZ = dl
	l3 = dm
	l4 = dn
	l5 = do
	l6 = dp
	mx = du
	my = dv
eB:
	yo = m.G1
	if yo == 0 {
		goto eC
	}
	hv = pA
eD:
	yq = m.G1
	if base.B2i32(yq == 0)|base.B2i32(g == 48) != 0 {
		goto eE
	}
eF:
	ys = m.G1
	if ys == 0 {
		goto eG
	}
	eB = hv
	eC = lJ
	eD = lK
	eE = lL
	eF = lM
	eG = lN
	eH = lO
	eI = lP
	eJ = lQ
	eK = lR
	eL = lS
	eM = lT
	eN = lU
	eO = lV
	eP = lW
	eQ = lX
	eR = lY
	eS = lZ
	eT = l3
	eU = l4
	eV = l5
	eW = l6
	e2 = mx
	e3 = my
j:
	yt = m.G1
	if yt == 0 {
		goto eH
	}
	l7 = eB
eI:
	yv = m.G1
	if base.B2i32(yv == 0)|base.B2i32(g == 49) != 0 {
		goto eJ
	}
eK:
	yx = m.G1
	if yx == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 112
	pO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(Y)))
	pQ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	pS = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	pT = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	pU = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	pV = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	yH = *(*float64)(unsafe.Add(a, uint32(Y)+32))
	pW = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	pX = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	pY = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	pZ = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	yI = *(*float64)(unsafe.Add(a, uint32(Y)+56))
	p0 = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	p1 = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	p2 = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	p3 = *(*int32)(unsafe.Add(a, uint32(Y)+76))
	p4 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	p5 = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	p6 = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	p7 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	p8 = *(*int32)(unsafe.Add(a, uint32(Y)+96))
	p9 = *(*int32)(unsafe.Add(a, uint32(Y)+100))
	qa = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	qb = *(*int32)(unsafe.Add(a, uint32(Y)+108))
	qc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f = pP
	aD = qc
	e4 = pQ
	mz = pR
	dw = pS
	mA = pT
	bM = pU
	bN = pV
	bO = pW
	bP = pX
	bQ = pY
	hB = pZ
	bR = p0
	cb = p1
	bS = p2
	bT = p3
	cc = p4
	cd = p5
	ce = p6
	cf = p7
	cg = p8
	ch = p9
	ci = qa
	bU = qb
	b7 = yH
	b8 = yI
	goto R
a:
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yz))) = F
	yA = m.G2
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = yC + 4
	yD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(aa)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = s
	*(*float64)(unsafe.Add(a, uint32(aa)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+108)) = E
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG + 112
	m.StepsLeft = b
	return 0
S:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	g = qj
	goto T
U:
	mB = m.G0
	mC = mB - 256
	m.G0 = mC
	hC = mB
	e = mC
	goto V
W:
	hD = 0
	qm = m.G1
	if qm == 2 {
		goto eM
	}
	hE = e4
	hF = 36
	e5 = 17163796
	mE = hD
	mF = hD
eN:
	qw = m.G1
	if qw == 2 {
		goto eO
	}
	mG = hD
eP:
	qD = m.G1
	if qD == 0 {
		goto eQ
	}
	hH = mE
	hI = mF
eR:
	qI = m.G1
	mI = 0
	if base.B2i32(qI == mI)|base.B2i32(mG == mI) != 0 {
		goto eS
	}
	mJ = e5
eT:
	qL = m.G1
	if qL == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qV = m.G1
	if qV == 1 {
		h = f
		i = aD
		j = e4
		k = hC
		l = dw
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = hB
		t = bR
		u = cb
		v = bS
		w = bT
		x = cc
		y = cd
		z = ce
		A = cf
		B = cg
		C = ch
		D = ci
		E = bU
		G = b7
		H = b8
		F = 0
		goto a
	}
	c = mK
	goto X
eM:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 20
	qq = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(dx)))
	qs = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	hE = qr
	hF = qs
	e5 = qt
	mE = qv
	mF = qu
	goto eN
eV:
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = 0
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 4
	qR = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hE
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = hI
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = hH
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 20
	mK = 0
	goto D
eO:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	mG = qC
	goto eP
eQ:
	qE = m.G0
	hG = qE - 16
	m.G0 = hG
	mH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hG)+12)) = mH
	qF = *(*int32)(unsafe.Add(a, uint32(mH+28)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF+12)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG+328)))
	hH = qH
	hI = hG
	goto eR
eS:
	m.StepsLeft = b - 1
	qJ = Fn2826(m, hH, hE, hF, e5)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		goto eV
	}
	mJ = qJ
	goto eT
eU:
	m.G0 = hI + 16
	mK = mJ
	goto D
Y:
	mL = c + 20
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	mM = qX & 1
	if mM == 0 {
		goto eW
	}
	bV = mL
eX:
	*(*int32)(unsafe.Add(a, uint32(bV)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 5335732447000657921
	pJ = 0
	*(*int64)(unsafe.Add(a, uint32(bV)+24)) = pJ
	*(*int64)(unsafe.Add(a, uint32(bV)+16)) = pJ
	*(*int64)(unsafe.Add(a, uint32(bV))) = 131
	hJ = bV
	hK = mM
	goto Z
eW:
	qY = *(*int32)(unsafe.Add(a, uint32(mL)))
	bV = qY
	goto eX
aa:
	e6 = 0
	q0 = m.G1
	if q0 == 2 {
		goto eY
	}
	bz = c
	cj = 17163796
	dz = e6
	mN = e6
eZ:
	q9 = m.G1
	if q9 == 2 {
		goto e0
	}
	hL = e6
e1:
	rg = m.G1
	if rg != 0 {
		goto e2
	}
	ck = base.B2i32(bz == 0)
e3:
	rh = m.G1
	if rh == 0 {
		goto e4
	}
	mQ = e6
	e8 = dz
	e9 = ck
e5:
	rj = m.G1
	if rj == 0 {
		goto e6
	}
e7:
	rk = m.G1
	mS = 0
	if base.B2i32(rk == mS)|base.B2i32(hL == mS) != 0 {
		goto e8
	}
e9:
	rm = m.G1
	if rm == 0 {
		goto fa
	}
fb:
	rn = m.G1
	if rn == 0 {
		goto fc
	}
	fa = e8
	fb = e9
v:
	rp = m.G1
	if rp == 0 {
		goto fd
	}
	hN = cj
fe:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(hL == 1) != 0 {
		goto ff
	}
fg:
	rt = m.G1
	if rt == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m1 = 1
	rD = m.G1
	if rD == m1 {
		h = f
		i = aD
		j = hJ
		k = hK
		l = dw
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = c
		t = bR
		u = cb
		v = bS
		w = bT
		x = cc
		y = cd
		z = ce
		A = cf
		B = cg
		C = ch
		D = ci
		E = bU
		G = b7
		H = b8
		F = m1
		goto a
	}
	d = m0
	goto ab
eY:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 16
	q4 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(e7)))
	q6 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	bz = q5
	cj = q6
	dz = q8
	mN = q7
	goto eZ
F:
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = mZ
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 4
	rz = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bz
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = mW
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = mY
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = mX
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC + 16
	m0 = 0
	goto E
e0:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hL = rf
	goto e1
e2:
	ck = mN
	goto e3
e4:
	if ck != 0 {
		fa = dz
		fb = ck
		goto v
	}
	if bz&3 != 0 {
		fa = dz
		fb = ck
		goto v
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ri&31 != 12 {
		fa = dz
		fb = ck
		goto v
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	mP = mO & -2
	mQ = mP
	e8 = mO
	e9 = mP
	goto e5
e6:
	hM = mQ
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cj == hM {
		goto fb
	}
	mR = *(*int32)(unsafe.Add(a, uint32(hM+52)))
	if mR != 0 {
		hM = mR
		goto fi
	}
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn2371(m, e9, cj)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		mW = cj
		mX = e8
		mY = e9
		mZ = 0
		goto F
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	mT = bz + 20
	if e8&1 != 0 {
		goto fj
	}
	ro = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = ro
fk:
	m0 = mU
	goto E
fj:
	mU = mT
	goto fk
fd:
	rq = *(*int32)(unsafe.Add(a, uint32(cj)))
	hN = rq
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn2372(m, bz, hN)
	a = m.M
	b = m.StepsLeft
	mV = 1
	rs = m.G1
	if rs == mV {
		mW = hN
		mX = fa
		mY = fb
		mZ = mV
		goto F
	}
	goto fg
fh:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fd = base.B2i32(rF&128 == 0)
	goto ad
ae:
	if fd != 0 {
		it = aD
		iu = fd
		iv = dw
		iw = bM
		ix = bN
		iy = bO
		iz = bP
		iA = bQ
		iB = bR
		iC = cb
		iD = bS
		iE = bT
		iF = cc
		iG = cd
		iH = ce
		iI = cf
		iJ = cg
		iK = ch
		iL = ci
		iM = bU
		mf = b7
		mg = b8
		goto bE
	}
	fe = 0
	rH = base.B2i32(f < fe)
	if f < fe {
		dX = f
		fK = aD
		fL = fe
		fM = rH
		fN = bM
		fO = bN
		fP = bO
		fQ = bP
		fR = bQ
		fS = bR
		fT = cb
		fU = bS
		fV = bT
		fW = cc
		fX = cd
		fY = ce
		fZ = cf
		f0 = cg
		f1 = ch
		f2 = ci
		f3 = bU
		hw = b7
		hx = b8
		goto z
	}
	dA = 2
	if f != 0 {
		goto fl
	}
	dB = fe
	hO = dA
fm:
	if uint32(f) <= uint32(dB) {
		hP = dA
		dC = dB
		goto fn
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(dB<<2+aD)))
	hP = rJ
	dC = dB + 1
fn:
	if uint32(f) <= uint32(dC) {
		goto fo
	}
	rK = *(*int32)(unsafe.Add(a, uint32(dC<<2+aD)))
	hQ = rK
	dD = dC + 1
fp:
	if uint32(f) <= uint32(dD) {
		goto fq
	}
	rL = *(*int32)(unsafe.Add(a, uint32(dD<<2+aD)))
	hR = rL
	dE = dD + 1
fr:
	if uint32(f) <= uint32(dE) {
		goto fs
	}
	rM = *(*int32)(unsafe.Add(a, uint32(dE<<2+aD)))
	hS = rM
	dF = dE + 1
ft:
	if uint32(f) <= uint32(dF) {
		goto fu
	}
	rN = *(*int32)(unsafe.Add(a, uint32(dF<<2+aD)))
	hT = rN
	dG = dF + 1
fv:
	if uint32(f) <= uint32(dG) {
		goto fw
	}
	rO = *(*int32)(unsafe.Add(a, uint32(dG<<2+aD)))
	hU = rO
	cl = dG + 1
fx:
	if uint32(f) <= uint32(cl) {
		goto fy
	}
	m2 = cl << 2
	rP = *(*int32)(unsafe.Add(a, uint32(m2+aD)))
	m3 = m2
	ff = cl + 1
	hV = rP
fz:
	rQ = base.B2i32(f != ff)
	if f != ff {
		dX = f
		fK = rQ
		fL = m3
		fM = ff
		fN = bM
		fO = bN
		fP = bO
		fQ = bP
		fR = bQ
		fS = bR
		fT = hP
		fU = bS
		fV = bT
		fW = hO
		fX = hR
		fY = hT
		fZ = hQ
		f0 = hS
		f1 = hV
		f2 = hU
		f3 = bU
		hw = b7
		hx = b8
		goto z
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = dH
	pC = float64(2.299161e+06)
	dI = 1
	a7 = dI
	au = dI
	an = dH
	ak = f
	P = dI
	al = dH
	Q = -9423
	ao = dH
	Z = dH
	R = hP
	S = f
	T = dI
	U = hO
	I = hR
	J = hT
	V = hQ
	K = hS
	L = hV
	N = hU
	O = f - dI
	bg = pC
	a6 = pC
	goto af
fl:
	rI = *(*int32)(unsafe.Add(a, uint32(aD)))
	dB = 1
	hO = rI
	goto fm
fo:
	hQ = 2
	dD = dC
	goto fp
fq:
	hR = dA
	dE = dD
	goto fr
fs:
	hS = 2
	dF = dE
	goto ft
fu:
	hT = dA
	dG = dF
	goto fv
fw:
	hU = 2
	cl = dG
	goto fx
fy:
	m3 = cl
	ff = cl
	hV = dA
	goto fz
ag:
	switch O {
	case 0:
		gw = f
		oL = a7
		oM = au
		gx = an
		dZ = ak
		oN = P
		gy = al
		oO = Q
		gz = ao
		gA = Z
		gB = R
		d0 = S
		oP = T
		d1 = U
		gC = I
		gD = J
		gE = V
		gF = K
		gG = L
		gH = N
		gI = O
		hy = bg
		hz = a6
		goto c9
	case 1:
		kP = f
		bZ = a7
		cH = au
		cI = an
		cJ = ak
		b0 = P
		cK = al
		cL = Q
		cM = ao
		cN = Z
		bn = R
		cO = S
		cP = T
		cQ = U
		cR = I
		cS = J
		cT = V
		cU = K
		cV = L
		cW = N
		cX = O
		ds = bg
		dt = a6
		goto A
	case 2:
		ay = f
		bY = a7
		cD = au
		bu = an
		a8 = ak
		bl = P
		aM = al
		aN = Q
		aO = ao
		ar = Z
		aP = R
		aQ = S
		aR = T
		aS = U
		aT = I
		aU = J
		az = V
		aV = K
		aW = L
		aX = N
		aY = O
		a1 = bg
		a2 = a6
		goto c
	case 3:
		aL = a7
		dV = au
		bD = an
		bk = ak
		aw = al
		ax = ao
		aB = bg
		aC = a6
		goto h
	case 4:
		aK = a7
		dU = au
		bC = an
		aE = ao
		aI = bg
		aJ = a6
		goto f
	case 5:
		nt = a7
		bt = bg
		bi = a6
		goto az
	case 6:
		fk = a7
		ca = bg
		dr = a6
		goto m
	case 7:
	default:
		oS = f
		bo = a7
		at = au
		a4 = an
		d4 = ak
		cY = P
		aZ = al
		a9 = Q
		aA = ao
		aF = Z
		ab = R
		b1 = S
		W = T
		aG = U
		ac = I
		ad = J
		ae = V
		af = K
		ag = L
		ah = N
		ai = O
		pH = bg
		X = a6
		goto dg
	}
	goto ah
ai:
	m4 = 0
	rT = m.G1
	if rT == 2 {
		goto fA
	}
	av = L
	m5 = m4
	b9 = float64(0)
fB:
	r0 = m.G1
	if r0 == 2 {
		goto fC
	}
	cm = m4
fD:
	r7 = m.G1
	if r7 != 0 {
		goto fE
	}
	hX = base.B2i32(av == 0)
fF:
	r8 = m.G1
	if r8 == 0 {
		goto fG
	}
	hY = hX
fH:
	sa = m.G1
	m8 = 0
	if base.B2i32(sa == m8)|base.B2i32(cm == m8) != 0 {
		goto fI
	}
fJ:
	sc = m.G1
	if sc == 0 {
		goto fK
	}
	m9 = hY
fL:
	sd = m.G1
	if sd == 0 {
		goto fM
	}
	cn = m9
fN:
	sf = m.G1
	if sf == 0 {
		goto fO
	}
fP:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(cm == 1) != 0 {
		goto fQ
	}
	l8 = b9
fR:
	si = m.G1
	if si == 0 {
		goto fS
	}
	l9 = l8
fT:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(cm == 2) != 0 {
		goto fU
	}
	ma = l9
fV:
	sl = m.G1
	if sl == 0 {
		goto fW
	}
	mb = ma
fX:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(cm == 3) != 0 {
		goto fY
	}
fZ:
	so = m.G1
	if so == 0 {
		goto f0
	}
	pD = mb
f1:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(cm == 4) != 0 {
		goto f2
	}
	nc = av
f3:
	ss = m.G1
	if ss == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	sC = m.G1
	if sC == 1 {
		h = f
		i = a7
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bg
		H = a6
		F = 2
		goto a
	}
	bh = dq
	goto aj
fA:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 16
	rX = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(hW)))
	rZ = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	yJ = *(*float64)(unsafe.Add(a, uint32(hW)+8))
	av = rY
	m5 = rZ
	b9 = yJ
	goto fB
d:
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(su))) = dK
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 4
	sy = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = av
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = dJ
	*(*float64)(unsafe.Add(a, uint32(hZ)+8)) = eX
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB + 16
	dq = float64(0)
	goto b
fC:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	cm = r6
	goto fD
fE:
	hX = m5
	goto fF
fG:
	if hX == 0 {
		goto f5
	}
f6:
	m6 = 0
	m7 = base.B2i32(av&1 == m6)
	if m7 == m6 {
		goto f7
	}
	hY = m7
	goto fH
f5:
	r9 = base.B2i32(av&3 == 0)
	if av&3 == 0 {
		m9 = r9
		goto fL
	}
	goto f6
f7:
	dq = base.F64_convert_i32_s(av >> 1)
	goto b
fI:
	m.StepsLeft = b - 1
	Fn2388(m, av, 16795689)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		dJ = hY
		eX = b9
		dK = 0
		goto d
	}
	goto fJ
fK:
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	se = *(*int32)(unsafe.Add(a, uint32(av)))
	cn = se&31 - 4
	goto fN
fO:
	switch cn {
	case 0:
		goto f8
	case 1:
		mb = b9
		goto fX
	default:
		pD = b9
		goto f1
	case 6:
	case 11:
		l9 = b9
		goto fT
	}
	goto fP
f8:
	yK = *(*float64)(unsafe.Add(a, uint32(av+12)))
	dq = yK
	goto b
fQ:
	m.StepsLeft = b - 1
	yL = Fn1650(m, av)
	a = m.M
	b = m.StepsLeft
	na = 1
	sh = m.G1
	if sh == na {
		dJ = cn
		eX = b9
		dK = na
		goto d
	}
	l8 = yL
	goto fR
fS:
	dq = l8
	goto b
fU:
	m.StepsLeft = b - 1
	yM = Fn4468(m, av)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		dJ = cn
		eX = l9
		dK = 2
		goto d
	}
	ma = yM
	goto fV
fW:
	dq = ma
	goto b
fY:
	m.StepsLeft = b - 1
	Fn2388(m, av, 16795689)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		dJ = cn
		eX = mb
		dK = 3
		goto d
	}
	goto fZ
f0:
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	nb = 4
	m.StepsLeft = b - 1
	sq = Fn4447(m, av, nb, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		dJ = cn
		eX = pD
		dK = nb
		goto d
	}
	nc = sq
	goto f3
f4:
	yN = *(*float64)(unsafe.Add(a, uint32(nc+12)))
	dq = yN
	goto b
ak:
	nd = base.F64_ne(bh, bh)
	if nd != 0 {
		h0 = nd
		mc = a6
		goto G
	}
	eY = base.F64_abs(bh)
	ne = base.F64_eq(eY, math.Float64frombits(uint64(0x7ff0000000000000)))
	if ne != 0 {
		fk = ne
		ca = bh
		dr = eY
		goto m
	}
	nf = base.F64_lt(bh, float64(2.298874e+06))
	if nf != 0 {
		h0 = nf
		mc = eY
		goto G
	}
	ng = base.B2i32(base.F64_gt(bh, float64(2.426355e+06)) == 0)
	if base.F64_gt(bh, float64(2.426355e+06)) == 0 {
		fk = ng
		ca = bh
		dr = eY
		goto m
	}
	h0 = ng
	mc = eY
G:
	h1 = h0
	md = mc
	goto al
am:
	dL = 0
	sF = m.G1
	if sF == 2 {
		goto f9
	}
	dN = 16878822
	co = dL
	nh = dL
	ni = dL
	h2 = dL
ga:
	sP = m.G1
	if sP == 2 {
		goto gb
	}
	fg = dL
gc:
	sW = m.G1
	if sW == 0 {
		goto gd
	}
	h3 = nh
	bA = ni
ge:
	s0 = m.G1
	if s0 == 0 {
		goto gf
	}
	fh = h3
gg:
	s1 = m.G1
	nk = 0
	if base.B2i32(s1 == nk)|base.B2i32(fg == nk) != 0 {
		goto gh
	}
	fi = fh
gi:
	s4 = m.G1
	if s4 == 0 {
		goto gj
	}
	fj = h2
gk:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(fg == 1) != 0 {
		goto gl
	}
	h4 = co
gm:
	s9 = m.G1
	if s9 == 0 {
		goto gn
	}
	h5 = dN
	h6 = h4
	h7 = fi
gp:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(fg == 2) != 0 {
		goto gq
	}
H:
	tf = m.G1
	if tf == 0 {
		goto gr
	}
I:
	tp = m.G1
	if tp == 1 {
		h = f
		i = h1
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bh
		H = md
		F = 3
		goto a
	}
	goto an
f9:
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI - 20
	sJ = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = *(*int32)(unsafe.Add(a, uint32(dM)))
	sL = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	sM = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	sN = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	sO = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dN = sK
	co = sO
	nh = sL
	ni = sM
	h2 = sN
	goto ga
w:
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = ic
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 4
	tl = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = h8
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = ib
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 20
	goto I
gb:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	fg = sV
	goto gc
gd:
	sX = m.G0
	nj = sX - 16
	m.G0 = nj
	m.StepsLeft = b - 1
	sY = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	h3 = base.B2i32(sZ&-3 == 0)
	bA = nj
	goto ge
gf:
	if h3 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = co
	fh = bA + 8
	goto gg
gh:
	m.StepsLeft = b - 1
	s2 = Fn7181(m, fh)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		h8 = dN
		h9 = co
		ia = fh
		ib = h2
		ic = 0
		goto w
	}
	fi = s2
	goto gi
gj:
	s5 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	fj = s5
	goto gk
gl:
	m.StepsLeft = b - 1
	s7 = Fn2352(m, 0, fi, fj, dN, co)
	a = m.M
	b = m.StepsLeft
	nl = 1
	s8 = m.G1
	if s8 == nl {
		h8 = dN
		h9 = co
		ia = fi
		ib = fj
		ic = nl
		goto w
	}
	h4 = s7
	goto gm
gn:
	ta = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = h4
	tb = *(*int32)(unsafe.Add(a, _consts[2]))
	h5 = ta
	h6 = tb
	h7 = bA + 12
	goto gp
gq:
	nm = 1
	m.StepsLeft = b - 1
	td = Fn7065(m, h5, h6, nm, h7)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == nm {
		h8 = h5
		h9 = h6
		ia = h7
		ib = fj
		ic = 2
		goto w
	}
	goto H
gr:
	m.G0 = bA + 16
	goto I
ao:
	pE = bh
	goto ap
aq:
	fl = fk
	goto ar
as:
	m.StepsLeft = b - 1
	tt = Fn375(m, N, fl)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		h = f
		i = fl
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = ca
		H = dr
		F = 4
		goto a
	}
	fm = tt
	goto at
au:
	if fm != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 0
	goto av
aw:
	dP = 0
	tx = m.G1
	if tx == 2 {
		goto gs
	}
	dR = 16878877
	cp = dP
	nn = dP
	no = dP
	id = dP
gt:
	tH = m.G1
	if tH == 2 {
		goto gu
	}
	fn = dP
gv:
	tO = m.G1
	if tO == 0 {
		goto gw
	}
	ie = nn
	bB = no
gx:
	tS = m.G1
	if tS == 0 {
		goto gy
	}
	fo = ie
gz:
	tT = m.G1
	nq = 0
	if base.B2i32(tT == nq)|base.B2i32(fn == nq) != 0 {
		goto gA
	}
	fp = fo
gB:
	tW = m.G1
	if tW == 0 {
		goto gC
	}
	fq = id
gD:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(fn == 1) != 0 {
		goto gE
	}
	ig = cp
gF:
	t1 = m.G1
	if t1 == 0 {
		goto gG
	}
	ih = dR
	ii = ig
	ij = fp
gH:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(fn == 2) != 0 {
		goto gI
	}
J:
	t7 = m.G1
	if t7 == 0 {
		goto gJ
	}
K:
	uh = m.G1
	if uh == 1 {
		h = f
		i = fm
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = ca
		H = dr
		F = 5
		goto a
	}
	goto y
gs:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 20
	tB = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(tB)))
	tC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	tD = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	tE = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	tG = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = tC
	cp = tG
	nn = tD
	no = tE
	id = tF
	goto gt
x:
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = io
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 4
	ud = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = ik
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = il
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = im
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(dS)+16)) = in
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug + 20
	goto K
gu:
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK - 4
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	fn = tN
	goto gv
gw:
	tP = m.G0
	np = tP - 16
	m.G0 = np
	m.StepsLeft = b - 1
	tQ = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	ie = base.B2i32(tR&-3 == 0)
	bB = np
	goto gx
gy:
	if ie != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cp
	fo = bB + 8
	goto gz
gA:
	m.StepsLeft = b - 1
	tU = Fn7181(m, fo)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		ik = dR
		il = cp
		im = fo
		in = id
		io = 0
		goto x
	}
	fp = tU
	goto gB
gC:
	tX = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	fq = tX
	goto gD
gE:
	m.StepsLeft = b - 1
	tZ = Fn2352(m, 0, fp, fq, dR, cp)
	a = m.M
	b = m.StepsLeft
	nr = 1
	t0 = m.G1
	if t0 == nr {
		ik = dR
		il = cp
		im = fp
		in = fq
		io = nr
		goto x
	}
	ig = tZ
	goto gF
gG:
	t2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ig
	t3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ih = t2
	ii = t3
	ij = bB + 12
	goto gH
gI:
	ns = 1
	m.StepsLeft = b - 1
	t5 = Fn7065(m, ih, ii, ns, ij)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == ns {
		ik = ih
		il = ii
		im = ij
		in = fq
		io = 2
		goto x
	}
	goto J
gJ:
	m.G0 = bB + 16
	goto K
ax:
	pF = dr
	goto ay
aA:
	uk = *(*int32)(unsafe.Add(a, _consts[3]))
	fr = uk
	goto aB
aC:
	m.StepsLeft = b - 1
	um = Fn4428(m, J, fr)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		h = f
		i = fr
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 6
		goto a
	}
	fs = um
	goto aD
aE:
	up = base.B2i32(fs&-3 == 0)
	if fs&-3 == 0 {
		of = f
		og = up
		iN = au
		iO = an
		iP = ak
		iQ = P
		iR = al
		iS = Q
		iT = ao
		iU = Z
		iV = R
		iW = S
		iX = T
		iY = U
		iZ = I
		i0 = J
		i1 = V
		i2 = K
		i3 = L
		i4 = N
		i5 = O
		mh = bt
		mi = bi
		goto bN
	}
	ft = e + 252
	goto aF
aG:
	m.StepsLeft = b - 1
	ur = Fn376(m, J, ft)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		h = f
		i = ft
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 7
		goto a
	}
	cq = ur
	goto aH
aI:
	fu = au
	goto aJ
aL:
	m.StepsLeft = b - 1
	uw = Fn4254(m, cq)
	a = m.M
	b = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		h = f
		i = cq
		j = d
		k = fu
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 8
		goto a
	}
	nv = uw
	goto aM
aN:
	nw = *(*int32)(unsafe.Add(a, uint32(e)+252))
	a3 = nw
	ip = base.B2i32(nw == 0)
	goto aO
aP:
	if ip != 0 {
		goto L
	}
	if a3&3 != 0 {
		goto L
	}
	uA = *(*int32)(unsafe.Add(a, uint32(a3)))
	cr = an
	nB = uA & 31
gK:
	nC = nB - 10
	switch nC {
	case 0:
		dT = nC
		ct = cr
		goto e
	default:
	case 5:
		goto gL
	case 11:
		goto gM
	}
gN:
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 1
	uB = *(*int32)(unsafe.Add(a, _consts[4]))
	fv = uB
	cs = e + 208
	goto aQ
gL:
	nE = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	nF = base.B2i32(nE != 1)
	if nE != 1 {
		dT = nF
		ct = cr
		goto e
	}
	aK = 1
	dU = nF
	bC = cr
	aE = bW
	aI = bt
	aJ = bi
	goto f
gM:
	nD = base.B2i32(2 <= uint32(a3))
	if 2 <= uint32(a3) {
		dT = nD
		ct = cr
		goto e
	}
	aK = 1
	dU = nD
	bC = cr
	aE = bW
	aI = bt
	aJ = bi
	goto f
L:
	nx = base.I32_rotl(a3, int32(31))
	ny = base.B2i32(5 < uint32(nx))
	nz = 1
	if nz<<(uint(nx)%32)&43 != 0 {
		goto gO
	}
	nA = nz
gP:
	if nA == 0 {
		goto gN
	}
	cr = ny
	nB = a3&1 | 20
	goto gK
gO:
	nA = ny
	goto gP
aR:
	nG = 1
	m.StepsLeft = b - 1
	uD = Fn6978(m, a3, fv, nG, cs)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == nG {
		h = f
		i = a3
		j = d
		k = fv
		l = cs
		n = ak
		o = P
		p = al
		q = Q
		r = bW
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 9
		goto a
	}
	fw = uD
	goto aS
aT:
	nH = base.B2i32(fw == 0)
	if fw == 0 {
		dT = nH
		ct = cs
		goto e
	}
	aK = 1
	dU = nH
	bC = cs
	aE = bW
	aI = bt
	aJ = bi
	goto f
aU:
	me = *(*float64)(unsafe.Add(a, _consts[5]))
	iq = base.F64_lt(me, base.F64_convert_i32_u(f))
	if iq != 0 {
		oh = f
		i6 = a3
		i7 = iq
		i8 = ct
		i9 = ak
		ja = P
		jb = al
		jc = Q
		jd = bW
		je = Z
		jf = R
		jg = S
		jh = T
		ji = U
		jj = I
		jk = J
		jl = V
		jm = K
		jn = L
		jo = N
		jp = O
		mj = me
		mk = bi
		goto bT
	}
	nI = iq
	pG = me
	goto aV
aW:
	uI = *(*int32)(unsafe.Add(a, _consts[3]))
	fx = uI
	goto aX
aY:
	m.StepsLeft = b - 1
	uK = Fn4428(m, K, fx)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		h = f
		i = aK
		j = d
		k = fx
		l = bC
		n = ak
		o = P
		p = al
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 10
		goto a
	}
	fy = uK
	goto aZ
a0:
	uN = base.B2i32(fy&-3 == 0)
	if fy&-3 == 0 {
		oi = f
		oj = aK
		jq = uN
		jr = bC
		js = ak
		jt = P
		ju = al
		jv = Q
		jw = aE
		jx = Z
		jy = R
		jz = S
		jA = T
		jB = U
		jC = I
		jD = J
		jE = V
		jF = K
		jG = L
		jH = N
		jI = O
		ml = aI
		mm = aJ
		goto bZ
	}
	fz = e + 252
	goto a1
a2:
	m.StepsLeft = b - 1
	uP = Fn377(m, K, fz)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		h = f
		i = aK
		j = d
		k = fz
		l = bC
		n = ak
		o = P
		p = al
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 11
		goto a
	}
	cu = uP
	goto a3
a4:
	fA = bC
	goto a5
a7:
	m.StepsLeft = b - 1
	uU = Fn4254(m, cu)
	a = m.M
	b = m.StepsLeft
	uV = m.G1
	if uV == 1 {
		h = f
		i = aK
		j = d
		k = cu
		l = fA
		n = ak
		o = P
		p = al
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 12
		goto a
	}
	nK = uU
	goto a8
a9:
	nL = *(*int32)(unsafe.Add(a, uint32(e)+252))
	ap = nL
	ir = base.B2i32(nL == 0)
	goto ba
bb:
	if ir != 0 {
		goto M
	}
	if ap&3 != 0 {
		goto M
	}
	uY = *(*int32)(unsafe.Add(a, uint32(ap)))
	cv = ak
	nQ = uY & 31
gQ:
	nR = nQ - 10
	switch nR {
	case 0:
		cx = nR
		cy = cv
		goto g
	default:
	case 5:
		goto gR
	case 11:
		goto gS
	}
gT:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 1
	uZ = *(*int32)(unsafe.Add(a, _consts[4]))
	fB = uZ
	cw = e + 192
	goto bc
gR:
	nT = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	nU = base.B2i32(nT != 1)
	if nT != 1 {
		cx = nU
		cy = cv
		goto g
	}
	aL = aK
	dV = ap
	bD = nU
	bk = cv
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
	goto h
gS:
	nS = base.B2i32(2 <= uint32(ap))
	if 2 <= uint32(ap) {
		cx = nS
		cy = cv
		goto g
	}
	aL = aK
	dV = ap
	bD = nS
	bk = cv
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
	goto h
M:
	nM = base.I32_rotl(ap, int32(31))
	nN = base.B2i32(5 < uint32(nM))
	nO = 1
	if nO<<(uint(nM)%32)&43 != 0 {
		goto gU
	}
	nP = nO
gV:
	if nP == 0 {
		goto gT
	}
	cv = nN
	nQ = ap&1 | 20
	goto gQ
gU:
	nP = nN
	goto gV
bd:
	nV = 1
	m.StepsLeft = b - 1
	u1 = Fn6978(m, ap, fB, nV, cw)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == nV {
		h = f
		i = aK
		j = d
		k = ap
		l = fB
		n = cw
		o = P
		p = bX
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 13
		goto a
	}
	fC = u1
	goto be
bf:
	nW = base.B2i32(fC == 0)
	if fC == 0 {
		cx = nW
		cy = cw
		goto g
	}
	aL = aK
	dV = ap
	bD = nW
	bk = cw
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
	goto h
bg:
	nX = base.B2i32(6 <= uint32(f))
	if 6 <= uint32(f) {
		ok = f
		jJ = ap
		jK = nX
		jL = cx
		jM = cy
		jN = P
		jO = bX
		jP = Q
		jQ = aE
		jR = Z
		jS = R
		jT = S
		jU = T
		jV = U
		jW = I
		jX = J
		jY = V
		jZ = K
		j0 = L
		j1 = N
		j2 = O
		mn = aI
		mo = aJ
		goto b5
	}
	nY = ap
	nZ = nX
	goto bh
bi:
	u6 = *(*int32)(unsafe.Add(a, _consts[3]))
	fD = u6
	goto bj
bk:
	m.StepsLeft = b - 1
	u8 = Fn4428(m, I, fD)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		h = f
		i = aL
		j = d
		k = fD
		l = bD
		n = bk
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 14
		goto a
	}
	fE = u8
	goto bl
bm:
	vb = base.B2i32(fE&-3 == 0)
	if fE&-3 == 0 {
		ol = f
		om = aL
		j3 = vb
		j4 = bD
		j5 = bk
		j6 = P
		j7 = aw
		j8 = Q
		j9 = ax
		ka = Z
		kb = R
		kc = S
		kd = T
		ke = U
		kf = I
		kg = J
		kh = V
		ki = K
		kj = L
		kk = N
		kl = O
		mp = aB
		mq = aC
		goto cb
	}
	fF = e + 252
	goto bn
bo:
	m.StepsLeft = b - 1
	vd = Fn378(m, I, fF)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		h = f
		i = aL
		j = d
		k = fF
		l = bD
		n = bk
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 15
		goto a
	}
	cz = vd
	goto bp
bq:
	fG = bD
	goto br
bt:
	m.StepsLeft = b - 1
	vi = Fn4254(m, cz)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		h = f
		i = aL
		j = d
		k = cz
		l = fG
		n = bk
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 16
		goto a
	}
	n1 = vi
	goto bu
bv:
	n2 = *(*int32)(unsafe.Add(a, uint32(e)+252))
	aq = n2
	is = base.B2i32(n2 == 0)
	goto bw
bx:
	if is != 0 {
		goto N
	}
	if aq&3 != 0 {
		goto N
	}
	vm = *(*int32)(unsafe.Add(a, uint32(aq)))
	cA = bk
	n7 = vm & 31
gW:
	n8 = n7 - 10
	switch n8 {
	case 0:
		cB = n8
		cC = cA
		goto n
	default:
	case 5:
		goto gX
	case 11:
		goto gY
	}
gZ:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	vn = *(*int32)(unsafe.Add(a, _consts[4]))
	fH = vn
	dW = e + 176
	goto by
gX:
	oa = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	ob = base.B2i32(oa != 1)
	if oa != 1 {
		cB = ob
		cC = cA
		goto n
	}
	ay = f
	bY = aL
	cD = aq
	bu = ob
	a8 = cA
	bl = P
	aM = aw
	aN = Q
	aO = ax
	ar = bE
	aP = R
	aQ = S
	aR = T
	aS = U
	aT = I
	aU = J
	az = V
	aV = K
	aW = L
	aX = N
	aY = O
	a1 = aB
	a2 = aC
	goto c
gY:
	n9 = base.B2i32(uint32(aq) < 2)
	if uint32(aq) < 2 {
		ay = f
		bY = aL
		cD = aq
		bu = n9
		a8 = cA
		bl = P
		aM = aw
		aN = Q
		aO = ax
		ar = bE
		aP = R
		aQ = S
		aR = T
		aS = U
		aT = I
		aU = J
		az = V
		aV = K
		aW = L
		aX = N
		aY = O
		a1 = aB
		a2 = aC
		goto c
	}
	cB = n9
	cC = cA
	goto n
N:
	n3 = base.I32_rotl(aq, int32(31))
	n4 = base.B2i32(5 < uint32(n3))
	n5 = 1
	if n5<<(uint(n3)%32)&43 != 0 {
		goto g0
	}
	n6 = n5
g1:
	if n6 == 0 {
		goto gZ
	}
	cA = n4
	n7 = aq&1 | 20
	goto gW
g0:
	n6 = n4
	goto g1
bz:
	oc = 1
	m.StepsLeft = b - 1
	vp = Fn6978(m, aq, fH, oc, dW)
	a = m.M
	b = m.StepsLeft
	vq = m.G1
	if vq == oc {
		h = f
		i = aL
		j = d
		k = aq
		l = fH
		n = dW
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = bE
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 17
		goto a
	}
	fI = vp
	goto bA
bB:
	od = vr
	goto bC
bD:
	oe = base.B2i32(5 <= uint32(f))
	if 5 <= uint32(f) {
		on = f
		km = aq
		kn = oe
		ko = cB
		kp = cC
		kq = P
		kr = aw
		ks = Q
		kt = ax
		ku = bE
		kv = R
		kw = S
		kx = T
		ky = U
		kz = I
		kA = J
		kB = V
		kC = K
		kD = L
		kE = N
		kF = O
		mr = aB
		ms = aC
		goto ch
	}
	ay = f
	bY = aq
	cD = oe
	bu = cB
	a8 = cC
	bl = P
	aM = aw
	aN = Q
	aO = ax
	ar = bE
	aP = R
	aQ = S
	aR = T
	aS = U
	aT = I
	aU = J
	az = V
	aV = K
	aW = L
	aX = N
	aY = O
	a1 = aB
	a2 = aC
	goto c
bF:
	vu = *(*int32)(unsafe.Add(a, _consts[6]))
	fJ = vu
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2345(m, fJ, 16877899, 0)
	a = m.M
	b = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		h = fJ
		i = it
		j = d
		k = iu
		l = iv
		n = iw
		o = ix
		p = iy
		q = iz
		r = iA
		s = c
		t = iB
		u = iC
		v = iD
		w = iE
		x = iF
		y = iG
		z = iH
		A = iI
		B = iJ
		C = iK
		D = iL
		E = iM
		G = mf
		H = mg
		F = 18
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	Fn6954(m, dX, 0, 8)
	a = m.M
	b = m.StepsLeft
	vz = m.G1
	if vz == 1 {
		h = dX
		i = fK
		j = d
		k = fL
		l = fM
		n = fN
		o = fO
		p = fP
		q = fQ
		r = fR
		s = c
		t = fS
		u = fT
		v = fU
		w = fV
		x = fW
		y = fX
		z = fY
		A = fZ
		B = f0
		C = f1
		D = f2
		E = f3
		G = hw
		H = hx
		F = 19
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 16873131
	vC = *(*int32)(unsafe.Add(a, _consts[6]))
	f4 = vC
	f5 = e - -64
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2345(m, f4, 16939676, f5)
	a = m.M
	b = m.StepsLeft
	vE = m.G1
	if vE == 1 {
		h = f4
		i = f5
		j = d
		k = iN
		l = iO
		n = iP
		o = iQ
		p = iR
		q = iS
		r = iT
		s = c
		t = iU
		u = iV
		v = iW
		w = iX
		x = iY
		y = iZ
		z = i0
		A = i1
		B = i2
		C = i3
		D = i4
		E = i5
		G = mh
		H = mi
		F = 20
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	vH = *(*int32)(unsafe.Add(a, _consts[7]))
	f6 = vH
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2345(m, f6, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		h = f6
		i = i6
		j = d
		k = i7
		l = i8
		n = i9
		o = ja
		p = jb
		q = jc
		r = jd
		s = c
		t = je
		u = jf
		v = jg
		w = jh
		x = ji
		y = jj
		z = jk
		A = jl
		B = jm
		C = jn
		D = jo
		E = jp
		G = mj
		H = mk
		F = 21
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 16852165
	vM = *(*int32)(unsafe.Add(a, _consts[6]))
	f7 = vM
	f8 = e + 80
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn2345(m, f7, 16939676, f8)
	a = m.M
	b = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		h = f7
		i = f8
		j = d
		k = jq
		l = jr
		n = js
		o = jt
		p = ju
		q = jv
		r = jw
		s = c
		t = jx
		u = jy
		v = jz
		w = jA
		x = jB
		y = jC
		z = jD
		A = jE
		B = jF
		C = jG
		D = jH
		E = jI
		G = ml
		H = mm
		F = 22
		goto a
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	vR = *(*int32)(unsafe.Add(a, _consts[7]))
	f9 = vR
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn2345(m, f9, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		h = f9
		i = jJ
		j = d
		k = jK
		l = jL
		n = jM
		o = jN
		p = jO
		q = jP
		r = jQ
		s = c
		t = jR
		u = jS
		v = jT
		w = jU
		x = jV
		y = jW
		z = jX
		A = jY
		B = jZ
		C = j0
		D = j1
		E = j2
		G = mn
		H = mo
		F = 23
		goto a
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 16810770
	vW = *(*int32)(unsafe.Add(a, _consts[6]))
	ga = vW
	gb = e + 96
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn2345(m, ga, 16939676, gb)
	a = m.M
	b = m.StepsLeft
	vY = m.G1
	if vY == 1 {
		h = ga
		i = gb
		j = d
		k = j3
		l = j4
		n = j5
		o = j6
		p = j7
		q = j8
		r = j9
		s = c
		t = ka
		u = kb
		v = kc
		w = kd
		x = ke
		y = kf
		z = kg
		A = kh
		B = ki
		C = kj
		D = kk
		E = kl
		G = mp
		H = mq
		F = 24
		goto a
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	v1 = *(*int32)(unsafe.Add(a, _consts[7]))
	gc = v1
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn2345(m, gc, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	v3 = m.G1
	if v3 == 1 {
		h = gc
		i = km
		j = d
		k = kn
		l = ko
		n = kp
		o = kq
		p = kr
		q = ks
		r = kt
		s = c
		t = ku
		u = kv
		v = kw
		w = kx
		x = ky
		y = kz
		z = kA
		A = kB
		B = kC
		C = kD
		D = kE
		E = kF
		G = mr
		H = ms
		F = 25
		goto a
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	v6 = *(*int32)(unsafe.Add(a, _consts[3]))
	gd = v6
	bm = bY
	goto co
cp:
	m.StepsLeft = b - 1
	v8 = Fn4428(m, az, gd)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		h = ay
		i = gd
		j = d
		k = bm
		l = bu
		n = a8
		o = bl
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 26
		goto a
	}
	kG = v8
	goto cq
cr:
	ge = kG
	goto cs
ct:
	if ge != 0 {
		oD = ge
		kI = bu
		kJ = a8
		kK = bl
		goto cL
	}
	gf = e + 252
	goto cu
cv:
	m.StepsLeft = b - 1
	wd = Fn347(m, az, gf)
	a = m.M
	b = m.StepsLeft
	we = m.G1
	if we == 1 {
		h = ay
		i = gf
		j = d
		k = bm
		l = bu
		n = a8
		o = bl
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 27
		goto a
	}
	cE = wd
	goto cw
cx:
	gg = bu
	goto cy
cA:
	m.StepsLeft = b - 1
	wi = Fn4254(m, cE)
	a = m.M
	b = m.StepsLeft
	wj = m.G1
	if wj == 1 {
		h = ay
		i = cE
		j = d
		k = bm
		l = gg
		n = a8
		o = bl
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 28
		goto a
	}
	op = wi
	goto cB
cC:
	oq = *(*int32)(unsafe.Add(a, uint32(e)+252))
	kH = base.B2i32(oq == 0)
	as = oq
	goto cD
cE:
	if kH != 0 {
		goto O
	}
	if as&3 != 0 {
		goto O
	}
	wm = *(*int32)(unsafe.Add(a, uint32(as)))
	cF = a8
	ov = wm & 31
g2:
	ow = ov - 10
	switch ow {
	case 0:
		gj = ow
		cG = cF
		goto p
	default:
	case 5:
		goto g3
	case 11:
		goto g4
	}
g5:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 1
	wn = *(*int32)(unsafe.Add(a, _consts[4]))
	gh = wn
	dY = e + 160
	goto cF
g3:
	oy = *(*int32)(unsafe.Add(a, uint32(as+12)))
	oz = base.B2i32(oy != 1)
	if oy != 1 {
		gj = oz
		cG = cF
		goto p
	}
	gn = ay
	gp = bF
	gq = oz
	gr = cF
	gs = as
	goto o
g4:
	ox = base.B2i32(uint32(as) < 2)
	if uint32(as) < 2 {
		gn = ay
		gp = bF
		gq = ox
		gr = cF
		gs = as
		goto o
	}
	gj = ox
	cG = cF
	goto p
O:
	or = base.I32_rotl(as, int32(31))
	os = base.B2i32(5 < uint32(or))
	ot = 1
	if ot<<(uint(or)%32)&43 != 0 {
		goto g6
	}
	ou = ot
g7:
	if ou == 0 {
		goto g5
	}
	cF = os
	ov = as&1 | 20
	goto g2
g6:
	ou = os
	goto g7
cG:
	oA = 1
	m.StepsLeft = b - 1
	wp = Fn6978(m, as, gh, oA, dY)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == oA {
		h = ay
		i = bF
		j = d
		k = bm
		l = gh
		n = dY
		o = as
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 29
		goto a
	}
	gi = wp
	goto cH
cI:
	oB = wr
	goto cJ
cK:
	oC = base.B2i32(4 <= uint32(ay))
	if 4 <= uint32(ay) {
		oE = oC
		kL = bF
		kM = ar
		kN = cG
		kO = as
		goto cR
	}
	kP = oC
	bZ = bF
	cH = bm
	cI = ar
	cJ = cG
	b0 = as
	cK = aM
	cL = aN
	cM = aO
	cN = ar
	bn = aP
	cO = aQ
	cP = aR
	cQ = aS
	cR = aT
	cS = aU
	cT = az
	cU = aV
	cV = aW
	cW = aX
	cX = aY
	ds = a1
	dt = a2
	goto A
cM:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 16781126
	wu = *(*int32)(unsafe.Add(a, _consts[6]))
	gk = wu
	gl = e + 112
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn2345(m, gk, 16939676, gl)
	a = m.M
	b = m.StepsLeft
	ww = m.G1
	if ww == 1 {
		h = gk
		i = gl
		j = d
		k = bm
		l = kI
		n = kJ
		o = kK
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 30
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	wz = *(*int32)(unsafe.Add(a, _consts[7]))
	gm = wz
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn2345(m, gm, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		h = gm
		i = kL
		j = d
		k = bm
		l = kM
		n = kN
		o = kO
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 31
		goto a
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	oF = ar
	oG = bm
	goto cY
cZ:
	wF = *(*int32)(unsafe.Add(a, _consts[3]))
	gt = wF
	goto c0
c1:
	m.StepsLeft = b - 1
	wH = Fn4428(m, bn, gt)
	a = m.M
	b = m.StepsLeft
	wI = m.G1
	if wI == 1 {
		h = gt
		i = bZ
		j = d
		k = cH
		l = cI
		n = cJ
		o = b0
		p = cK
		q = cL
		r = cM
		s = c
		t = cN
		u = bn
		v = cO
		w = cP
		x = cQ
		y = cR
		z = cS
		A = cT
		B = cU
		C = cV
		D = cW
		E = cX
		G = ds
		H = dt
		F = 32
		goto a
	}
	gu = wH
	goto c2
c3:
	wK = base.B2i32(gu&-3 == 0)
	if gu&-3 == 0 {
		pw = wK
		px = bZ
		k5 = cH
		k6 = cI
		k7 = cJ
		k8 = b0
		k9 = cK
		la = cL
		lb = cM
		lc = c
		ld = cN
		le = bn
		lf = cO
		lg = cP
		lh = cQ
		li = cR
		lj = cS
		lk = cT
		ll = cU
		lm = cV
		ln = cW
		lo = cX
		mt = ds
		mu = dt
		goto ef
	}
	gv = base.B2i32(bn&1 == 0)
	goto c4
c5:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(g == 33) != 0 {
		goto g8
	}
	oH = gv
g9:
	oI = oH
	goto c6
g8:
	m.StepsLeft = b - 1
	wN = Fn4254(m, bn)
	a = m.M
	b = m.StepsLeft
	wO = m.G1
	if wO == 1 {
		h = gv
		i = bZ
		j = d
		k = cH
		l = cI
		n = cJ
		o = b0
		p = cK
		q = cL
		r = cM
		s = c
		t = cN
		u = bn
		v = cO
		w = cP
		x = cQ
		y = cR
		z = cS
		A = cT
		B = cU
		C = cV
		D = cW
		E = cX
		G = ds
		H = dt
		F = 33
		goto a
	}
	oH = wN
	goto g9
c7:
	oJ = bZ
	oK = b0
	goto c8
da:
	wR = *(*int32)(unsafe.Add(a, _consts[3]))
	gJ = gw
	gK = d0
	d2 = wR
	d3 = d1
	gL = dZ
	goto db
dc:
	m.StepsLeft = b - 1
	wT = Fn4428(m, d3, d2)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		h = gw
		i = gJ
		j = d
		k = gK
		l = gx
		n = dZ
		o = d2
		p = gy
		q = d3
		r = gz
		s = c
		t = gA
		u = gB
		v = d0
		w = gL
		x = d1
		y = gC
		z = gD
		A = gE
		B = gF
		C = gG
		D = gH
		E = gI
		G = hy
		H = hz
		F = 34
		goto a
	}
	gM = wT
	goto dd
de:
	oQ = base.B2i32(gM&-3 == 0)
	if gM&-3 == 0 {
		py = oQ
		pz = gJ
		lp = gK
		lq = gx
		lr = dZ
		ls = d2
		lt = gy
		lu = d3
		lv = gz
		lw = c
		lx = gA
		ly = gB
		lz = d0
		lA = gL
		lB = d1
		lC = gC
		lD = gD
		lE = gE
		lF = gF
		lG = gG
		lH = gH
		lI = gI
		mv = hy
		mw = hz
		goto el
	}
	oR = oQ
	goto df
dh:
	gN = base.F64_eq(base.F64_abs(X), math.Float64frombits(uint64(0x7ff0000000000000)))
	eZ = X
	goto di
dj:
	if gN != 0 {
		gS = gN
		d5 = d4
		am = eZ
		goto q
	}
	gO = a9 & 1
	goto dk
dl:
	if gO != 0 {
		oU = gO
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 1
	gP = e + 48
	goto dm
dn:
	oT = 1
	m.StepsLeft = b - 1
	w0 = Fn6978(m, a9, 60, oT, gP)
	a = m.M
	b = m.StepsLeft
	w1 = m.G1
	if w1 == oT {
		h = gP
		i = bo
		j = d
		k = at
		l = a4
		n = d4
		o = cY
		p = aZ
		q = a9
		r = aA
		s = c
		t = aF
		u = ab
		v = b1
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = eZ
		H = X
		F = 35
		goto a
	}
	kQ = w0
	goto do
dp:
	if kQ != 0 {
		goto ha
	}
	kR = 18623912
hb:
	yO = *(*float64)(unsafe.Add(a, uint32(kR)))
	gS = kR
	d5 = d4
	am = yO
	goto q
ha:
	kR = 18623904
	goto hb
dr:
	gQ = a9 >> 1
	gR = base.B2i32(1581 < gQ)
	if gR == 0 {
		goto hc
	}
	oV = base.B2i32(uint32(gQ) < 1931)
	if uint32(gQ) < 1931 {
		kV = oV
		c3 = bo
		a5 = at
		bx = a4
		kW = gR
		kX = cY
		bq = aZ
		bc = a9
		a0 = aA
		kY = b1
		bj = eZ
		goto C
	}
	yQ = *(*float64)(unsafe.Add(a, _consts[8]))
	oW = oV
	oX = gR
	pI = yQ
	goto ds
hc:
	yP = *(*float64)(unsafe.Add(a, _consts[5]))
	gS = gQ
	d5 = gR
	am = yP
	goto q
dt:
	w5 = base.B2i32(base.F64_lt(am, float64(0)) == 0)
	if base.F64_lt(am, float64(0)) == 0 {
		kV = w5
		c3 = bo
		a5 = at
		bx = a4
		kW = d5
		kX = cY
		bq = aZ
		bc = a9
		a0 = aA
		kY = b1
		bj = am
		goto C
	}
	gT = e + 244
	bv = e + 240
	goto du
dv:
	m.StepsLeft = b - 1
	Fn344(m, a9, float64(-1), gT, bv)
	a = m.M
	b = m.StepsLeft
	w7 = m.G1
	if w7 == 1 {
		h = gT
		i = bo
		j = d
		k = at
		l = a4
		n = bv
		o = cY
		p = aZ
		q = a9
		r = aA
		s = c
		t = aF
		u = ab
		v = b1
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = am
		H = X
		F = 36
		goto a
	}
	goto dw
dx:
	if bo < 0 {
		goto hd
	}
	ba = bo
he:
	w9 = base.B2i32(uint32(ba-13) < 4294967284)
	if uint32(ba-13) < 4294967284 {
		hs = w9
		ef = bo
		eg = at
		eh = a4
		ei = bv
		ej = ba
		ek = aZ
		el = a9
		em = aA
		en = c
		eo = aF
		ep = ab
		eq = b1
		er = W
		es = aG
		et = ac
		eu = ad
		ev = ae
		ew = af
		ex = ag
		ey = ah
		ez = ai
		e0 = am
		e1 = X
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+240))
	xa = base.I32_rem_s(bb, int32(100))
	if bb&3 == 0 {
		goto hf
	}
hg:
	if bb < 0 {
		goto hh
	}
	xc = base.I32_rem_u_s(bb, int32(400))
	oY = xc
hi:
	oZ = base.B2i32(oY == 0)
hj:
	gU = *(*int32)(unsafe.Add(a, uint32(oZ*52+ba<<2)+uint32(_consts[9])))
	cZ = base.B2i32(W < 0)
	if W < 0 {
		goto hk
	}
	bp = W
hl:
	if bp <= 0 {
		hs = gU
		ef = bb
		eg = at
		eh = a4
		ei = bv
		ej = ba
		ek = aZ
		el = bp
		em = aA
		en = c
		eo = aF
		ep = ab
		eq = cZ
		er = W
		es = aG
		et = ac
		eu = ad
		ev = ae
		ew = af
		ex = ag
		ey = ah
		ez = ai
		e0 = am
		e1 = X
		goto u
	}
	xd = base.B2i32(gU < bp)
	if gU < bp {
		hs = xd
		ef = bb
		eg = at
		eh = a4
		ei = bv
		ej = ba
		ek = aZ
		el = bp
		em = aA
		en = c
		eo = aF
		ep = ab
		eq = cZ
		er = W
		es = aG
		et = ac
		eu = ad
		ev = ae
		ew = af
		ex = ag
		ey = ah
		ez = ai
		e0 = am
		e1 = X
		goto u
	}
	if a4 < 0 {
		goto hm
	}
	bG = a4
hn:
	xe = base.B2i32(24 < uint32(bG))
	if 24 < uint32(bG) {
		eA = xe
		c5 = bb
		c6 = at
		c7 = bG
		c8 = bv
		c9 = ba
		da = aZ
		db = bp
		dc = aA
		dd = c
		de = aF
		df = ab
		dg = cZ
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	if aZ < 0 {
		goto ho
	}
	c0 = aZ
hp:
	xf = base.B2i32(59 < uint32(c0))
	if 59 < uint32(c0) {
		eA = xf
		c5 = bb
		c6 = at
		c7 = bG
		c8 = bv
		c9 = ba
		da = c0
		db = bp
		dc = aA
		dd = c
		de = aF
		df = ab
		dg = cZ
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	o0 = base.B2i32(aA < 0)
	if aA < 0 {
		goto hq
	}
	d6 = aA
hr:
	xg = base.B2i32(59 < uint32(d6))
	if 59 < uint32(d6) {
		eA = xg
		c5 = bb
		c6 = at
		c7 = bG
		c8 = o0
		c9 = ba
		da = c0
		db = bp
		dc = d6
		dd = c
		de = aF
		df = ab
		dg = cZ
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	gV = base.B2i32(bG != 24)
	c1 = bb
	gW = bG
	gX = o0
	b2 = ba
	bH = c0
	b3 = bp
	bI = d6
	c2 = cZ
	goto dy
hd:
	ba = bo + 13
	goto he
hf:
	if xa != 0 {
		oZ = 1
		goto hj
	}
	goto hg
hh:
	xb = base.I32_rem_u_s(bb^-1, int32(400))
	oY = 399 - xb
	goto hi
hk:
	bp = W + gU + 1
	goto hl
hm:
	bG = a4 + 24
	goto hn
ho:
	c0 = aZ + 60
	goto hp
hq:
	d6 = aA + 60
	goto hr
dz:
	if gV != 0 {
		o4 = gV
		gZ = at
		d7 = gW
		goto dD
	}
	o1 = bH | bI
	if o1 != 0 {
		eA = o1
		c5 = c1
		c6 = at
		c7 = gW
		c8 = gX
		c9 = b2
		da = bH
		db = b3
		dc = bI
		dd = c
		de = aF
		df = ab
		dg = c2
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 3
	gY = e + 16
	kS = 0
	goto dA
dB:
	o2 = 1
	m.StepsLeft = b - 1
	xj = Fn6978(m, at, 43, o2, gY)
	a = m.M
	b = m.StepsLeft
	xk = m.G1
	if xk == o2 {
		h = gY
		i = c1
		j = d
		k = at
		l = kS
		n = gX
		o = b2
		p = bH
		q = b3
		r = bI
		s = c
		t = aF
		u = ab
		v = c2
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = am
		H = X
		F = 37
		goto a
	}
	o3 = xj
	goto dC
dE:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if bw == 0 {
		b4 = bw
		goto k
	}
	if bw&3 != 0 {
		b4 = bw
		goto k
	}
	xm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if xm&31 != 15 {
		b4 = bw
		goto k
	}
	xn = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	if xn != 3 {
		b4 = bw
		goto k
	}
	xo = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	b4 = xo
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b4
	d8 = b4
	g0 = base.B2i32(b4 == 0)
	goto dF
dG:
	if g0 != 0 {
		g1 = g0
		goto B
	}
	kT = d8 & 3
	if kT != 0 {
		g1 = kT
		goto B
	}
	kU = kT
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn2819(m, c, d8)
	a = m.M
	b = m.StepsLeft
	xr = m.G1
	if xr == 1 {
		h = d8
		i = c1
		j = d
		k = gZ
		l = d7
		n = kU
		o = b2
		p = bH
		q = b3
		r = bI
		s = c
		t = aF
		u = ab
		v = c2
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = am
		H = X
		F = 38
		goto a
	}
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 140
	xt = *(*int32)(unsafe.Add(a, uint32(e)+248))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = xt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c1
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = base.F32_demote_f64(X)
	o5 = bH << 6
	o6 = bI | (o5 | (b3<<17 | b2<<22 | d7<<12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o6
	pj = o6
	k2 = o5
	aH = gZ
	ha = d7
	hb = g1
	hc = b2
	hd = bH
	he = b3
	hf = bI
	hg = aF
	hh = c2
	hi = aG
	hA = am
	goto d3
dL:
	g2 = e + 244
	br = e + 240
	bs = e + 232
	bd = e + 228
	be = e + 236
	bf = e + 224
	goto dM
dN:
	m.StepsLeft = b - 1
	xw = Fn345(m, bc, c3, W, X, g2, br, be, bs, bd, bf)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		h = g2
		i = c3
		j = d
		k = a5
		l = bx
		n = br
		o = bs
		p = bq
		q = bc
		r = a0
		s = c
		t = bd
		u = ab
		v = be
		w = W
		x = bf
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = bj
		H = X
		F = 39
		goto a
	}
	g3 = xw
	goto dO
dP:
	xz = base.B2i32(g3 == 0)
	if g3 == 0 {
		pA = xz
		lJ = c3
		lK = a5
		lL = bx
		lM = br
		lN = bs
		lO = bq
		lP = bc
		lQ = a0
		lR = c
		lS = bd
		lT = ab
		lU = be
		lV = W
		lW = bf
		lX = ac
		lY = ad
		lZ = ae
		l3 = af
		l4 = ag
		l5 = ah
		l6 = ai
		mx = bj
		my = X
		goto eB
	}
	if bx < 0 {
		goto hs
	}
	bJ = bx
ht:
	xA = base.B2i32(24 < uint32(bJ))
	if 24 < uint32(bJ) {
		eB = xA
		eC = bJ
		eD = a5
		eE = bx
		eF = br
		eG = bs
		eH = bq
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	if bq < 0 {
		goto hu
	}
	c4 = bq
hv:
	xB = base.B2i32(59 < uint32(c4))
	if 59 < uint32(c4) {
		eB = xB
		eC = bJ
		eD = a5
		eE = c4
		eF = br
		eG = bs
		eH = bq
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	if a0 < 0 {
		goto hw
	}
	d9 = a0
hx:
	xC = base.B2i32(59 < uint32(d9))
	if 59 < uint32(d9) {
		eB = xC
		eC = bJ
		eD = a5
		eE = c4
		eF = br
		eG = bs
		eH = d9
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	g4 = base.B2i32(bJ != 24)
	g5 = bJ
	bK = c4
	bL = d9
	goto dQ
hs:
	bJ = bx + 24
	goto ht
hu:
	c4 = bq + 60
	goto hv
hw:
	d9 = a0 + 60
	goto hx
dR:
	if g4 != 0 {
		pa = g4
		ea = g5
		k0 = a5
		goto dV
	}
	o7 = bK | bL
	if o7 != 0 {
		eB = o7
		eC = g5
		eD = a5
		eE = bK
		eF = br
		eG = bs
		eH = bL
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 3
	g6 = e + 32
	kZ = 0
	goto dS
dT:
	o8 = 1
	m.StepsLeft = b - 1
	xF = Fn6978(m, a5, 43, o8, g6)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == o8 {
		h = g6
		i = kZ
		j = d
		k = a5
		l = bK
		n = br
		o = bs
		p = bL
		q = bc
		r = a0
		s = c
		t = bd
		u = ab
		v = be
		w = W
		x = bf
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = bj
		H = X
		F = 40
		goto a
	}
	o9 = xF
	goto dU
dW:
	pb = *(*int32)(unsafe.Add(a, uint32(e)+248))
	pc = bL + bK*60 + ea*3600 - pb
	if pc < 0 {
		goto hy
	}
	pd = base.B2i32(86399 < uint32(pc))
hz:
	pe = *(*int32)(unsafe.Add(a, uint32(e)+228))
	by = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if by == 0 {
		b5 = by
		goto l
	}
	if by&3 != 0 {
		b5 = by
		goto l
	}
	xI = *(*int32)(unsafe.Add(a, uint32(by)))
	if xI&31 != 15 {
		b5 = by
		goto l
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(by+16)))
	if xJ != 3 {
		b5 = by
		goto l
	}
	xK = *(*int32)(unsafe.Add(a, uint32(by+12)))
	b5 = xK
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	eb = b5
	g7 = base.B2i32(b5 == 0)
	g8 = pd + pe
	k1 = pe
	g9 = pb
	goto dX
hy:
	pd = -1
	goto hz
dY:
	if g7 != 0 {
		goto r
	}
	if eb&3 != 0 {
		goto r
	}
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn2819(m, c, eb)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		h = eb
		i = ea
		j = d
		k = k0
		l = bK
		n = g7
		o = g8
		p = bL
		q = k1
		r = g9
		s = c
		t = bd
		u = ab
		v = be
		w = W
		x = bf
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = bj
		H = X
		F = 41
		goto a
	}
	goto r
d1:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g9
	xP = *(*int32)(unsafe.Add(a, uint32(e)+240))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = xP
	*(*int32)(unsafe.Add(a, uint32(d))) = 141
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = base.F32_demote_f64(X)
	xQ = *(*int32)(unsafe.Add(a, uint32(e)+236))
	xR = *(*int32)(unsafe.Add(a, uint32(e)+232))
	pf = bK << 6
	pg = bL | (xQ<<22 | ea<<12 | xR<<17 | pf)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = pg
	ph = pg
	pi = pf
	goto d2
d4:
	k3 = pj
	goto d5
d6:
	if k3 != 0 {
		goto P
	}
	if aH&3 != 0 {
		goto P
	}
	xU = *(*int32)(unsafe.Add(a, uint32(aH)))
	b6 = k2
	pn = xU & 31
hA:
	po = pn - 10
	switch po {
	case 0:
		ec = po
		ed = b6
		goto t
	default:
		ps = b6
	case 5:
		goto hB
	case 11:
		goto hC
	}
hD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	xV = *(*int32)(unsafe.Add(a, _consts[4]))
	hj = xV
	hk = ps
	goto d7
hB:
	pq = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	pr = base.B2i32(pq != 1)
	if pq != 1 {
		ec = pr
		ed = b6
		goto t
	}
	hm = pr
	hn = b6
	ee = c
	goto s
hC:
	pp = base.B2i32(2 <= uint32(aH))
	if 2 <= uint32(aH) {
		ec = pp
		ed = b6
		goto t
	}
	hm = pp
	hn = b6
	ee = c
	goto s
P:
	pk = base.I32_rotl(aH, int32(31))
	k4 = base.B2i32(5 < uint32(pk))
	pl = 1
	if pl<<(uint(pk)%32)&43 != 0 {
		goto hE
	}
	pm = pl
hF:
	if pm == 0 {
		ps = k4
		goto hD
	}
	b6 = k4
	pn = aH&1 | 20
	goto hA
hE:
	pm = k4
	goto hF
d8:
	pt = 1
	m.StepsLeft = b - 1
	xX = Fn6978(m, aH, hj, pt, e)
	a = m.M
	b = m.StepsLeft
	xY = m.G1
	if xY == pt {
		h = hj
		i = hk
		j = d
		k = aH
		l = ha
		n = hb
		o = hc
		p = hd
		q = he
		r = hf
		s = c
		t = hg
		u = ab
		v = hh
		w = W
		x = hi
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = hA
		H = X
		F = 42
		goto a
	}
	hl = xX
	goto d9
ea:
	pu = xZ
	goto eb
ec:
	m.StepsLeft = b - 1
	x1 = Fn279(m, c, aH)
	a = m.M
	b = m.StepsLeft
	x2 = m.G1
	if x2 == 1 {
		h = ec
		i = ed
		j = d
		k = aH
		l = ha
		n = hb
		o = hc
		p = hd
		q = he
		r = hf
		s = c
		t = hg
		u = ab
		v = hh
		w = W
		x = hi
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = hA
		H = X
		F = 43
		goto a
	}
	pv = x1
	goto ed
ee:
	m.G0 = e + 256
	m.StepsLeft = b
	return ee
eg:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 16841578
	x5 = *(*int32)(unsafe.Add(a, _consts[6]))
	ho = x5
	hp = e + 128
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn2345(m, ho, 16939676, hp)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		h = ho
		i = hp
		j = d
		k = k5
		l = k6
		n = k7
		o = k8
		p = k9
		q = la
		r = lb
		s = lc
		t = ld
		u = le
		v = lf
		w = lg
		x = lh
		y = li
		z = lj
		A = lk
		B = ll
		C = lm
		D = ln
		E = lo
		G = mt
		H = mu
		F = 44
		goto a
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 16821289
	ya = *(*int32)(unsafe.Add(a, _consts[6]))
	hq = ya
	hr = e + 144
	goto en
eo:
	m.StepsLeft = b - 1
	Fn2345(m, hq, 16939676, hr)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		h = hq
		i = hr
		j = d
		k = lp
		l = lq
		n = lr
		o = ls
		p = lt
		q = lu
		r = lv
		s = lw
		t = lx
		u = ly
		v = lz
		w = lA
		x = lB
		y = lC
		z = lD
		A = lE
		B = lF
		C = lG
		D = lH
		E = lI
		G = mv
		H = mw
		F = 45
		goto a
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	yf = *(*int32)(unsafe.Add(a, _consts[7]))
	ht = yf
	goto es
et:
	m.StepsLeft = b - 1
	Fn2345(m, ht, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	yh = m.G1
	if yh == 1 {
		h = ht
		i = ef
		j = d
		k = eg
		l = eh
		n = ei
		o = ej
		p = ek
		q = el
		r = em
		s = en
		t = eo
		u = ep
		v = eq
		w = er
		x = es
		y = et
		z = eu
		A = ev
		B = ew
		C = ex
		D = ey
		E = ez
		G = e0
		H = e1
		F = 46
		goto a
	}
	goto eu
ev:
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	yk = *(*int32)(unsafe.Add(a, _consts[7]))
	hu = yk
	goto ex
ey:
	m.StepsLeft = b - 1
	Fn2345(m, hu, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == 1 {
		h = hu
		i = c5
		j = d
		k = c6
		l = c7
		n = c8
		o = c9
		p = da
		q = db
		r = dc
		s = dd
		t = de
		u = df
		v = dg
		w = dh
		x = di
		y = dj
		z = dk
		A = dl
		B = dm
		C = dn
		D = do
		E = dp
		G = du
		H = dv
		F = 47
		goto a
	}
	goto ez
eA:
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	yp = *(*int32)(unsafe.Add(a, _consts[7]))
	hv = yp
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn2345(m, hv, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		h = hv
		i = lJ
		j = d
		k = lK
		l = lL
		n = lM
		o = lN
		p = lO
		q = lP
		r = lQ
		s = lR
		t = lS
		u = lT
		v = lU
		w = lV
		x = lW
		y = lX
		z = lY
		A = lZ
		B = l3
		C = l4
		D = l5
		E = l6
		G = mx
		H = my
		F = 48
		goto a
	}
	goto eF
eG:
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	yu = *(*int32)(unsafe.Add(a, _consts[7]))
	l7 = yu
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn2345(m, l7, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		h = l7
		i = eC
		j = d
		k = eD
		l = eE
		n = eF
		o = eG
		p = eH
		q = eI
		r = eJ
		s = eK
		t = eL
		u = eM
		v = eN
		w = eO
		x = eP
		y = eQ
		z = eR
		A = eS
		B = eT
		C = eU
		D = eV
		E = eW
		G = e2
		H = e3
		F = 49
		goto a
	}
	goto eK
eL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1009(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, dR, dS, dT, dU, dV, bb, dW, dX, dY, bc, cf, bd, dZ, d0, d1 int32
	var d2, d3, d4, d5, d, d6, d7, d8, cg, be, ch, d9, ea, s, eb, ci int32
	var ec, ed, t, ee, ef, i, eg, eh, ei, ej, ek, el, bf, em, en, eo int32
	var bg, bh, aR, ep, eq, er, es, et, eu, ev, bi, ew, cj, ex, ey, aS int32
	var ez, ck, eA, eB, cl, cm, eC, eD, eE, eF, eG, eH, bj, eI, eJ, eK int32
	var cn, co, eL, c, eM, cp, eN, eO, eP, eQ, eR, bk, eS, eT, eU, aT int32
	var bl, cq, eV, eW, eX, eY, eZ, e0, e1, cr, e2, e3, bm, e4, cs, ct int32
	var e5, e6, cu, e7, e8, e9, fa, fb, fc, fd, bn, fe, ff, fg, cv, fh int32
	var aU, fi, fj, fk, fl, q, fm, fn, fo, fp, fq, fr, cw, fs, ft, bo int32
	var bp, fu, fv, fw, fx, fy, fz, fA, fB, cx, cy, fC, fD, fE, fF, fG int32
	var fH, fI, cz, fJ, fK, fL, fM, fN, cA, fO, fP, fQ, fR, fS, cB, fT int32
	var fU, l, aV, fV, fW, fX, fY, fZ, f0, f1, aW, f2, cC, f3, cD, cE int32
	var f4, u, cF, aX, cG, f5, cH, f6, f7, f8, cI, f9, ga, gb, gc, bq int32
	var gd, ge, gf, br, bs, gg, gh, gi, gj, gk, gl, cJ, gm, gn, gp, gq int32
	var gr, bt, gs, gt, gu, gv, gw, bu, gx, gy, gz, v, cK, cL, gA, gB int32
	var gC, gD, gE, gF, gG, cM, gH, cN, gI, aY, aZ, gJ, cO, bv, gK, gL int32
	var o, gM, bw, cP, gN, cQ, cR, gO, gP, gQ, gR, gS, gT, bx, gU, gV int32
	var gW, cS, gX, p, gY, gZ, g0, g1, g2, g3, g4, g5, a0, g6, g7, g8 int32
	var g9, a1, w, by, bz, ha, hb, hc, hd, he, hf, hg, a2, hh, cT, cU int32
	var hi, hj, a3, hk, hl, cV, hm, bA, hn, cW, ho, bB, bC, bD, hp, hq int32
	var hr, hs, ht, hu, a4, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, a5 int32
	var hF, hG, hH, hI, a6, x, bE, bF, hJ, hK, hL, hM, hN, hO, hP, a7 int32
	var hQ, cX, cY, hR, hS, a8, hT, hU, cZ, hV, bG, hW, c0, hX, bH, bI int32
	var bJ, hY, hZ, h0, h1, h2, h3, a9, h4, h5, h6, h7, h8, c1, h9, ia int32
	var y, ib, ic, id, ie, ig, z, ih, c2, ii, ij, ik, il, A, im, in int32
	var io, ip, iq, B, ir, is, it, iu, iv, C, iw, c3, ix, iy, iz, iA int32
	var D, iB, iC, iD, iE, iF, E, iG, c4, iH, iI, iJ, iK, F, iL, iM int32
	var iN, iO, iP, G, iQ, iR, iS, iT, iU, H, iV, iW, iX, iY, iZ, I int32
	var i0, i1, i2, i3, i4, J, i5, i6, i7, i8, i9, K, ja, jb, jc, jd int32
	var je, L, jf, jg, jh, ji, jj, N, jk, jl, jm, jn, jo, O, jp, jq int32
	var jr, js, jt, P, ju, jv, jw, jx, jy, Q, jz, jA, jB, jC, jD, R int32
	var jE, jF, jG, jH, jI, S, jJ, jK, jL, jM, jN, T, jO, c5, jP, jQ int32
	var jR, jS, U, jT, jU, jV, jW, jX, V, jY, jZ, j0, j1, j2, W, j3 int32
	var j4, j5, j6, j7, X, j8, c6, j9, ka, kb, kc, Y, kd, ke, kf, kg int32
	var kh, Z, ki, kj, kk, kl, km, aa, kn, ko, kp, kq, kr, ab, ks, kt int32
	var ku, kv, kw, ac, kx, ky, kz, kA, kB, ad, kC, kD, kE, kF, kG, ae int32
	var kH, kI, kJ, kK, kL, af, kM, c7, kN, kO, kP, kQ, ag, kR, c8, kS int32
	var kT, kU, kV, ah, kW, kX, kY, kZ, k0, ai, k1, k2, k3, k4, k5, aj int32
	var k6, k7, k8, k9, la, ak, lb, lc, ld, le, lf, al, lg, lh, li, lj int32
	var lk, am, ll, lm, ln, lo, lp, an, lq, c9, lr, ls, lt, lu, ao, lv int32
	var lw, lx, ly, lz, ap, lA, lB, lC, lD, lE, aq, lF, lG, lH, lI, lJ int32
	var ar, lK, lL, lM, lN, lO, as, lP, lQ, lR, lS, lT, at, lU, lV, lW int32
	var lX, lY, au, lZ, da, l0, l1, l2, l3, av, l4, l5, l6, l7, l8, aw int32
	var l9, ma, mb, mc, md, ax, me, mf, mg, mh, mi, ba, mj, mk, ml, mm int32
	var ay, mn, mo, mp, az, mq, mr, ms, k, mt, mu, mv, aA, mw, mx, my int32
	var mz, mA, aB, mB, mC, mD, mE, mF, aC, mG, mH, mI, mJ, mK, aD, mL int32
	var mM, mN, mO, mP, aE, mQ, mR, mS, mT, mU, r, mV, mW, mX, mY, mZ int32
	var m0, m1, m2, db, m3, m4, bK, bL, m5, m6, m7, m8, m9, na, nb, nc int32
	var dc, dd, nd, ne, nf, ng, nh, ni, nj, de, nk, nl, nm, nn, no, np int32
	var aF, nq, nr, ns, aG, nt, nu, nv, j, nw, nx, ny, aH, nz, df, nA int32
	var nB, nC, nD, aI, nE, nF, nG, nH, nI, aJ, nJ, nK, nL, nM, nN, aK int32
	var nO, nP, nQ, nR, nS, aL, nT, dg, nU, nV, nW, nX, n, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, dh, n6, n7, bM, bN, n8, n9, oa, ob, oc, od int32
	var oe, of, di, dj, og, oh, oi, oj, ok, ol, om, dk, on, oo, op, oq int32
	var or, bO, os, ot, ou, ov, ow, bP, ox, oy, oz, aM, dl, dm, oA, oB int32
	var oC, oD, oE, oF, oG, dn, oH, oI, oJ, bQ, bR, oK, do, dp, oL, oM int32
	var dq, oN, oO, oP, oQ, oR, oS, oT, bS, oU, oV, oW, dr, oX, bT, oY int32
	var ds, bU, oZ, bV, o0, o1, o2, o3, o4, bW, o5, o6, o7, aN, dt, du int32
	var o8, o9, pa, pb, pc, pd, pe, dv, pf, pg, ph, bX, bY, pi, dw, dx int32
	var pj, pk, dy, pl, pm, pn, po, pp, pq, pr, bZ, ps, pt, pu, dz, pv int32
	var b0, pw, dA, b1, px, b2, py, pz, pA, pB, pC, b3, pD, pE, pF, aO int32
	var dB, dC, pG, pH, pI, pJ, pK, pL, pM, dD, pN, pO, pP, b4, b5, pQ int32
	var dE, dF, pR, pS, dG, pT, pU, pV, pW, pX, pY, pZ, b6, p0, p1, p2 int32
	var dH, p3, b7, p4, dI, b8, p5, b9, p6, p7, p8, p9, qa, ca, qb, qc int32
	var qd, aP, dJ, dK, qe, qf, qg, qh, qi, qj, qk, dL, ql, qm, qn, cb int32
	var cc, qo, dM, dN, qp, qq, dO, qr, qs, qt, qu, qv, qw, qx, cd, qy int32
	var qz, qA, dP, qB, dQ, qC, qD, e, f, g, h, qE, qF, qG, qH, qI int32
	var qJ, ce, qK, qL, qM int32
	aQ = 0
	dR = m.G1
	if dR == 2 {
		goto t
	}
	bc = aQ
	cf = aQ
	bd = aQ
u:
	dZ = m.G1
	if dZ == 2 {
		goto v
	}
	d = aQ
w:
	d6 = m.G1
	if d6 == 0 {
		goto x
	}
	s = cf
y:
	eb = m.G1
	ci = 0
	if base.B2i32(eb == ci)|base.B2i32(d == ci) != 0 {
		goto z
	}
	t = bc
A:
	ee = m.G1
	if ee == 0 {
		goto B
	}
	i = bd
C:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	c = s
E:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	aU = t
G:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	fk = m.G1
	if fk == 0 {
		goto J
	}
	q = aU
K:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
	p = q
Q:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
U:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 9) != 0 {
		goto V
	}
W:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 10) != 0 {
		goto X
	}
	y = p
Y:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(d == 11) != 0 {
		goto Z
	}
aa:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(d == 12) != 0 {
		goto ab
	}
	z = y
ac:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 13) != 0 {
		goto ad
	}
ae:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(d == 14) != 0 {
		goto af
	}
	A = z
ag:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(d == 15) != 0 {
		goto ah
	}
ai:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 16) != 0 {
		goto aj
	}
	B = A
ak:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 17) != 0 {
		goto al
	}
am:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 18) != 0 {
		goto an
	}
	C = B
ao:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 19) != 0 {
		goto ap
	}
aq:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 20) != 0 {
		goto ar
	}
	D = C
as:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 21) != 0 {
		goto at
	}
au:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 22) != 0 {
		goto av
	}
	E = D
aw:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 23) != 0 {
		goto ax
	}
ay:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 24) != 0 {
		goto az
	}
	F = E
aA:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 25) != 0 {
		goto aB
	}
aC:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(d == 26) != 0 {
		goto aD
	}
	G = F
aE:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 27) != 0 {
		goto aF
	}
aG:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(d == 28) != 0 {
		goto aH
	}
	H = G
aI:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 29) != 0 {
		goto aJ
	}
aK:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 30) != 0 {
		goto aL
	}
	I = H
aM:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 31) != 0 {
		goto aN
	}
aO:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 32) != 0 {
		goto aP
	}
	J = I
aQ:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 33) != 0 {
		goto aR
	}
aS:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(d == 34) != 0 {
		goto aT
	}
	K = J
aU:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 35) != 0 {
		goto aV
	}
aW:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 36) != 0 {
		goto aX
	}
	L = K
aY:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 37) != 0 {
		goto aZ
	}
a0:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 38) != 0 {
		goto a1
	}
	N = L
a2:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(d == 39) != 0 {
		goto a3
	}
a4:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(d == 40) != 0 {
		goto a5
	}
	O = N
a6:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(d == 41) != 0 {
		goto a7
	}
a8:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 42) != 0 {
		goto a9
	}
	P = O
ba:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 43) != 0 {
		goto bb
	}
bc:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 44) != 0 {
		goto bd
	}
	Q = P
be:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(d == 45) != 0 {
		goto bf
	}
bg:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(d == 46) != 0 {
		goto bh
	}
	R = Q
bi:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 47) != 0 {
		goto bj
	}
bk:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(d == 48) != 0 {
		goto bl
	}
	S = R
bm:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 49) != 0 {
		goto bn
	}
bo:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(d == 50) != 0 {
		goto bp
	}
	T = S
bq:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(d == 51) != 0 {
		goto br
	}
bs:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 52) != 0 {
		goto bt
	}
	U = T
bu:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 53) != 0 {
		goto bv
	}
bw:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(d == 54) != 0 {
		goto bx
	}
	V = U
by:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(d == 55) != 0 {
		goto bz
	}
bA:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(d == 56) != 0 {
		goto bB
	}
	W = V
bC:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(d == 57) != 0 {
		goto bD
	}
bE:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(d == 58) != 0 {
		goto bF
	}
	X = W
bG:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 59) != 0 {
		goto bH
	}
bI:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 60) != 0 {
		goto bJ
	}
	Y = X
bK:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(d == 61) != 0 {
		goto bL
	}
bM:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 62) != 0 {
		goto bN
	}
	Z = Y
bO:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(d == 63) != 0 {
		goto bP
	}
bQ:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 64) != 0 {
		goto bR
	}
	aa = Z
bS:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 65) != 0 {
		goto bT
	}
bU:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 66) != 0 {
		goto bV
	}
	ab = aa
bW:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(d == 67) != 0 {
		goto bX
	}
bY:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(d == 68) != 0 {
		goto bZ
	}
	ac = ab
b0:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 69) != 0 {
		goto b1
	}
b2:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(d == 70) != 0 {
		goto b3
	}
	ad = ac
b4:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(d == 71) != 0 {
		goto b5
	}
b6:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 72) != 0 {
		goto b7
	}
	ae = ad
b8:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 73) != 0 {
		goto b9
	}
ca:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 74) != 0 {
		goto cb
	}
	af = ae
cc:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 75) != 0 {
		goto cd
	}
ce:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(d == 76) != 0 {
		goto cf
	}
	ag = af
cg:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(d == 77) != 0 {
		goto ch
	}
ci:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(d == 78) != 0 {
		goto cj
	}
	ah = ag
ck:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(d == 79) != 0 {
		goto cl
	}
cm:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(d == 80) != 0 {
		goto cn
	}
	ai = ah
co:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(d == 81) != 0 {
		goto cp
	}
cq:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(d == 82) != 0 {
		goto cr
	}
	aj = ai
cs:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(d == 83) != 0 {
		goto ct
	}
cu:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(d == 84) != 0 {
		goto cv
	}
	ak = aj
cw:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(d == 85) != 0 {
		goto cx
	}
cy:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(d == 86) != 0 {
		goto cz
	}
	al = ak
cA:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(d == 87) != 0 {
		goto cB
	}
cC:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 88) != 0 {
		goto cD
	}
	am = al
cE:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(d == 89) != 0 {
		goto cF
	}
cG:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(d == 90) != 0 {
		goto cH
	}
	an = am
cI:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(d == 91) != 0 {
		goto cJ
	}
cK:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(d == 92) != 0 {
		goto cL
	}
	ao = an
cM:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d == 93) != 0 {
		goto cN
	}
cO:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(d == 94) != 0 {
		goto cP
	}
	ap = ao
cQ:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 95) != 0 {
		goto cR
	}
cS:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(d == 96) != 0 {
		goto cT
	}
	aq = ap
cU:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(d == 97) != 0 {
		goto cV
	}
cW:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(d == 98) != 0 {
		goto cX
	}
	ar = aq
cY:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(d == 99) != 0 {
		goto cZ
	}
c0:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(d == 100) != 0 {
		goto c1
	}
	as = ar
c2:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(d == 101) != 0 {
		goto c3
	}
c4:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(d == 102) != 0 {
		goto c5
	}
	at = as
c6:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(d == 103) != 0 {
		goto c7
	}
c8:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(d == 104) != 0 {
		goto c9
	}
	au = at
da:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(d == 105) != 0 {
		goto db
	}
dc:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(d == 106) != 0 {
		goto dd
	}
	av = au
de:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(d == 107) != 0 {
		goto df
	}
dg:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(d == 108) != 0 {
		goto dh
	}
	aw = av
di:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(d == 109) != 0 {
		goto dj
	}
dk:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(d == 110) != 0 {
		goto dl
	}
	ax = aw
dm:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 111) != 0 {
		goto dn
	}
do:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(d == 112) != 0 {
		goto dp
	}
	ba = ax
dq:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(d == 113) != 0 {
		goto dr
	}
ds:
	ml = m.G1
	if ml == 0 {
		goto dt
	}
	ay = ba
du:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(d == 114) != 0 {
		goto dv
	}
	az = i
dw:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(d == 115) != 0 {
		goto dx
	}
	k = ay
dy:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d == 116) != 0 {
		goto dz
	}
	aA = az
dA:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 117) != 0 {
		goto dB
	}
dC:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(d == 118) != 0 {
		goto dD
	}
	aB = aA
dE:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 119) != 0 {
		goto dF
	}
dG:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(d == 120) != 0 {
		goto dH
	}
	aC = aB
dI:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(d == 121) != 0 {
		goto dJ
	}
dK:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(d == 122) != 0 {
		goto dL
	}
	aD = aC
dM:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(d == 123) != 0 {
		goto dN
	}
dO:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(d == 124) != 0 {
		goto dP
	}
	aE = aD
dQ:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(d == 125) != 0 {
		goto dR
	}
dS:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(d == 126) != 0 {
		goto dT
	}
	r = aE
dU:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 127) != 0 {
		goto dV
	}
dW:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(d == 128) != 0 {
		goto dX
	}
dY:
	no = m.G1
	if no == 0 {
		goto dZ
	}
	aF = k
d0:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(d == 129) != 0 {
		goto d1
	}
	aG = r
d2:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(d == 130) != 0 {
		goto d3
	}
	j = aF
d4:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(d == 131) != 0 {
		goto d5
	}
	aH = aG
d6:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(d == 132) != 0 {
		goto d7
	}
d8:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(d == 133) != 0 {
		goto d9
	}
	aI = aH
ea:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(d == 134) != 0 {
		goto eb
	}
ec:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(d == 135) != 0 {
		goto ed
	}
	aJ = aI
ee:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(d == 136) != 0 {
		goto ef
	}
eg:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 137) != 0 {
		goto eh
	}
	aK = aJ
ei:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(d == 138) != 0 {
		goto ej
	}
ek:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(d == 139) != 0 {
		goto el
	}
	aL = aK
em:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(d == 140) != 0 {
		goto en
	}
eo:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(d == 141) != 0 {
		goto ep
	}
	n = aL
eq:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(d == 142) != 0 {
		goto er
	}
es:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(d == 143) != 0 {
		goto et
	}
eu:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(d == 144) != 0 {
		goto ev
	}
	bT = c
ew:
	oY = m.G1
	if oY == 0 {
		goto ex
	}
	bU = bT
ey:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(d == 145) != 0 {
		goto ez
	}
	b0 = bU
eA:
	pw = m.G1
	if pw == 0 {
		goto eB
	}
	b1 = b0
eC:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(d == 146) != 0 {
		goto eD
	}
	b7 = b1
eE:
	p4 = m.G1
	if p4 == 0 {
		goto eF
	}
	b8 = b7
eG:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(d == 147) != 0 {
		goto eH
	}
	dQ = b8
eI:
	qC = m.G1
	if qC == 0 {
		goto eJ
	}
eK:
	m.StepsLeft = b
	return
t:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bb)))
	dX = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = dW
	cf = dX
	bd = dY
	goto u
a:
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = h
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 4
	qJ = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = e
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = g
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 12
	m.StepsLeft = b
	return
v:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d = d5
	goto w
x:
	d7 = 1
	d8 = m.G0
	cg = 16
	be = d8 - cg
	m.G0 = be
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ch
	d9 = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	*(*uint8)(unsafe.Add(a, uint32(d9+260))) = uint8(d7)
	m.G0 = be + cg
	ea = *(*int32)(unsafe.Add(a, _consts[10]))
	s = ea
	goto y
z:
	m.StepsLeft = b - 1
	ec = Fn6292(m, 16897952, 8)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		e = bc
		f = s
		g = bd
		h = 0
		goto a
	}
	t = ec
	goto A
B:
	ef = *(*int32)(unsafe.Add(a, _consts[10]))
	i = ef
	goto C
D:
	eh = m.G1
	if eh == 2 {
		goto eL
	}
	bg = s
	bh = t
	aR = i
eM:
	ep = m.G1
	if ep == 2 {
		goto eN
	}
	bi = 0
eO:
	ew = m.G1
	cj = 0
	if base.B2i32(ew == cj)|base.B2i32(bi == cj) != 0 {
		goto eP
	}
	aS = aR
eQ:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(bi == 1) != 0 {
		goto eR
	}
eS:
	eB = m.G1
	if eB == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	co = 1
	eL = m.G1
	if eL == co {
		e = t
		f = s
		g = i
		h = co
		goto a
	}
	c = cn
	goto E
eL:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bf)))
	en = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = em
	bh = en
	aR = eo
	goto eM
g:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cm
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = cl
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	cn = 0
	goto f
eN:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bi = ev
	goto eO
eP:
	m.StepsLeft = b - 1
	ex = Fn1774(m, bg, bh, aR)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		cl = aR
		cm = 0
		goto g
	}
	aS = ex
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn7157(m, aS)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eA = m.G1
	if eA == ck {
		cl = aS
		cm = ck
		goto g
	}
	goto eS
eT:
	cn = aS
	goto f
F:
	cp = 0
	eN = m.G1
	if eN == 2 {
		goto eU
	}
	aT = 16920328
	bl = 5
	cq = cp
eV:
	eV = m.G1
	if eV == 2 {
		goto eW
	}
	cr = cp
eX:
	e2 = m.G1
	if e2 == 0 {
		goto eY
	}
	bm = cq
eZ:
	e4 = m.G1
	cs = 0
	if base.B2i32(e4 == cs)|base.B2i32(cr == cs) != 0 {
		goto e0
	}
	cu = aT
e1:
	e7 = m.G1
	if e7 == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fh = m.G1
	if fh == 1 {
		e = t
		f = c
		g = i
		h = 2
		goto a
	}
	aU = cv
	goto G
eU:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	eT = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aT = eS
	bl = eT
	cq = eU
	goto eV
e3:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = ct
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aT
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	cv = 0
	goto h
eW:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cr = e1
	goto eX
eY:
	e3 = *(*int32)(unsafe.Add(a, _consts[11]))
	bm = e3
	goto eZ
e0:
	ct = 0
	m.StepsLeft = b - 1
	e5 = Fn5906(m, bm, aT, bl, ct)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto e3
	}
	cu = e5
	goto e1
e2:
	cv = cu
	goto h
H:
	m.StepsLeft = b - 1
	Fn6911(m, c, 16899237, aU)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = aU
		f = c
		g = i
		h = 3
		goto a
	}
	goto I
J:
	fl = *(*int32)(unsafe.Add(a, _consts[12]))
	q = fl
	goto K
L:
	fn = m.G1
	if fn == 2 {
		goto e4
	}
	bo = c
	bp = q
e5:
	fu = m.G1
	fv = m.G1
	if fv == 2 {
		goto e6
	}
	cx = 0
e7:
	if base.B2i32(fu == 0)|base.B2i32(cx == 0) != 0 {
		goto e8
	}
i:
	fM = m.G1
	if fM == 1 {
		e = q
		f = c
		g = i
		h = 4
		goto a
	}
	goto M
e4:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(cw)))
	ft = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	bo = fs
	bp = ft
	goto e5
e9:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = cy
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bo
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = bp
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto i
e6:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cx = fB
	goto e7
e8:
	cy = 0
	m.StepsLeft = b - 1
	Fn1781(m, bo, bp, cy)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto e9
	}
	goto i
N:
	cA = 0
	fO = m.G1
	if fO == 2 {
		goto fa
	}
	l = c
	aV = 608
fb:
	fV = m.G1
	if fV == 2 {
		goto fc
	}
	aW = cA
fd:
	f2 = m.G1
	if f2 != 0 {
		goto fe
	}
	cC = base.B2i32(l == 0)
ff:
	f3 = m.G1
	if f3 == 0 {
		goto fg
	}
fh:
	f5 = m.G1
	cH = 0
	if base.B2i32(f5 == cH)|base.B2i32(aW == cH) != 0 {
		goto fi
	}
fj:
	f7 = m.G1
	if f7 == 0 {
		goto j
	}
b:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(aW == 1) != 0 {
		goto fk
	}
fl:
	ga = m.G1
	if ga == 0 {
		goto fm
	}
fn:
	gb = m.G1
	if gb == 0 {
		goto fo
	}
	bq = l
fp:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(aW == 2) != 0 {
		goto fq
	}
fr:
	gf = m.G1
	if gf == 0 {
		goto fs
	}
j:
	gq = m.G1
	if gq == 1 {
		e = q
		f = c
		g = i
		h = 5
		goto a
	}
	goto O
fa:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(cB)))
	fU = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	l = fT
	aV = fU
	goto fb
c:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bs
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = br
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aV
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	goto j
fc:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	aW = f1
	goto fd
fe:
	cC = cA
	goto ff
fg:
	if cC != 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if cD&31 != 2 {
		goto b
	}
	cE = 8194
	if cD&cE == cE {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(l+68))) = aV
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	u = f4
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = u | 131072
	if u != cF {
		goto fu
	}
fv:
	goto fh
fu:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if u == aX {
		goto fw
	}
	cG = aX
fx:
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if aX != u {
		u = aX
		goto ft
	}
	goto fv
fw:
	cG = cF
	goto fx
fi:
	m.StepsLeft = b - 1
	Fn1750(m, l, 4033, aV)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		br = l
		bs = 0
		goto c
	}
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn2348(m, l, 2)
	a = m.M
	b = m.StepsLeft
	cI = 1
	f9 = m.G1
	if f9 == cI {
		br = l
		bs = cI
		goto c
	}
	goto fl
fm:
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	gc = *(*int32)(unsafe.Add(a, _consts[6]))
	bq = gc
	goto fp
fq:
	m.StepsLeft = b - 1
	Fn2345(m, bq, 16799524, 0)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		br = bq
		bs = 2
		goto c
	}
	goto fr
fs:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bt = 0
	gs = m.G1
	if gs == 2 {
		goto fy
	}
	v = 2147483647
	cK = bt
	cL = bt
fz:
	gA = m.G1
	if gA == 2 {
		goto fA
	}
	cM = bt
fB:
	gH = m.G1
	if gH == 0 {
		goto fC
	}
	aY = cK
	aZ = cL
fD:
	gJ = m.G1
	cO = 0
	if base.B2i32(gJ == cO)|base.B2i32(cM == cO) != 0 {
		goto fE
	}
	o = aY
fF:
	gM = m.G1
	if gM == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gX = m.G1
	if gX == 1 {
		e = q
		f = c
		g = i
		h = 6
		goto a
	}
	p = cS
	goto Q
fy:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(bu)))
	gy = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	v = gx
	cK = gy
	cL = gz
	goto fz
fH:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = 0
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = v
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aZ
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 12
	cS = 0
	goto k
fA:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cM = gG
	goto fB
fC:
	cN = v >> 31
	gI = *(*int32)(unsafe.Add(a, _consts[13]))
	aY = gI
	aZ = cN ^ v - cN
	goto fD
fE:
	bv = 1
	m.StepsLeft = b - 1
	gK = Fn1604(m, aY, bv, bv)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == bv {
		goto fH
	}
	o = gK
	goto fF
fG:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw&16384 != 0 {
		goto fI
	}
	gN = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = aZ
	cQ = bw
	cR = 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = cR
	if v < 0 {
		goto fK
	}
fL:
	cS = o
	goto k
fI:
	cP = bw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	cQ = cP
	cR = aZ
	goto fJ
fK:
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ & -8193
	goto fL
R:
	m.StepsLeft = b - 1
	Fn6911(m, c, 16901535, p)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		e = p
		f = c
		g = i
		h = 7
		goto a
	}
	goto S
T:
	g1 = m.G1
	if g1 == 2 {
		goto fM
	}
	a1 = c
	w = 16783010
	by = 609
	bz = -1
fN:
	ha = m.G1
	if ha == 2 {
		goto fO
	}
	a2 = 0
fP:
	hh = m.G1
	cT = 0
	if base.B2i32(hh == cT)|base.B2i32(a2 == cT) != 0 {
		goto fQ
	}
	a3 = a1
fR:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(a2 == 1) != 0 {
		goto fS
	}
	bA = w
fT:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(a2 == 2) != 0 {
		goto fU
	}
l:
	hy = m.G1
	if hy == 1 {
		e = p
		f = c
		g = i
		h = 8
		goto a
	}
	goto U
fM:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 16
	g5 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	g7 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = g6
	w = g7
	by = g8
	bz = g9
	goto fN
d:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = bD
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bB
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bz
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	goto l
fO:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	a2 = hg
	goto fP
fQ:
	cU = 0
	m.StepsLeft = b - 1
	hi = Fn1784(m, a1, cU, 10)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bB = a1
		bC = w
		bD = cU
		goto d
	}
	a3 = hi
	goto fR
fS:
	m.StepsLeft = b - 1
	hl = Fn6293(m, w)
	a = m.M
	b = m.StepsLeft
	cV = 1
	hm = m.G1
	if hm == cV {
		bB = a3
		bC = w
		bD = cV
		goto d
	}
	bA = hl
	goto fT
fU:
	cW = 1
	m.StepsLeft = b - 1
	Fn7035(m, a3, bA, by, bz, cW)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == cW {
		bB = a3
		bC = bA
		bD = 2
		goto d
	}
	goto l
V:
	hA = m.G1
	if hA == 2 {
		goto fV
	}
	a6 = c
	x = 16833045
	bE = 610
	bF = -1
fW:
	hJ = m.G1
	if hJ == 2 {
		goto fX
	}
	a7 = 0
fY:
	hQ = m.G1
	cX = 0
	if base.B2i32(hQ == cX)|base.B2i32(a7 == cX) != 0 {
		goto fZ
	}
	a8 = a6
f0:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(a7 == 1) != 0 {
		goto f1
	}
	bG = x
f2:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(a7 == 2) != 0 {
		goto f3
	}
m:
	h7 = m.G1
	if h7 == 1 {
		e = p
		f = c
		g = i
		h = 9
		goto a
	}
	goto W
fV:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 16
	hE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(a5)))
	hG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = hF
	x = hG
	bE = hH
	bF = hI
	goto fW
e:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bJ
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bH
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bF
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	goto m
fX:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	a7 = hP
	goto fY
fZ:
	cY = 0
	m.StepsLeft = b - 1
	hR = Fn1784(m, a6, cY, 10)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		bH = a6
		bI = x
		bJ = cY
		goto e
	}
	a8 = hR
	goto f0
f1:
	m.StepsLeft = b - 1
	hU = Fn6293(m, x)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hV = m.G1
	if hV == cZ {
		bH = a8
		bI = x
		bJ = cZ
		goto e
	}
	bG = hU
	goto f2
f3:
	c0 = 1
	m.StepsLeft = b - 1
	Fn7035(m, a8, bG, bE, bF, c0)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == c0 {
		bH = a8
		bI = bG
		bJ = 2
		goto e
	}
	goto m
X:
	c1 = 10
	m.StepsLeft = b - 1
	h9 = Fn6292(m, 16849759, c1)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = p
		f = c
		g = i
		h = c1
		goto a
	}
	y = h9
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1819(m, c, y, 611, -1)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		e = y
		f = c
		g = i
		h = 11
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	ie = Fn6292(m, 16779297, 15)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		e = y
		f = c
		g = i
		h = 12
		goto a
	}
	z = ie
	goto ac
ad:
	c2 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, z, 612, c2)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == c2 {
		e = z
		f = c
		g = i
		h = 13
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	ik = Fn6292(m, 16832991, 6)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		e = z
		f = c
		g = i
		h = 14
		goto a
	}
	A = ik
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1819(m, c, A, 613, -1)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		e = A
		f = c
		g = i
		h = 15
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	ip = Fn6292(m, 16845822, 6)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		e = A
		f = c
		g = i
		h = 16
		goto a
	}
	B = ip
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1819(m, c, B, 614, 0)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		e = B
		f = c
		g = i
		h = 17
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	iu = Fn6292(m, 16915179, 7)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		e = B
		f = c
		g = i
		h = 18
		goto a
	}
	C = iu
	goto ao
ap:
	c3 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, C, 615, c3)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == c3 {
		e = C
		f = c
		g = i
		h = 19
		goto a
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	iz = Fn6292(m, 16825338, 6)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		e = C
		f = c
		g = i
		h = 20
		goto a
	}
	D = iz
	goto as
at:
	m.StepsLeft = b - 1
	Fn1819(m, c, D, 616, 0)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		e = D
		f = c
		g = i
		h = 21
		goto a
	}
	goto au
av:
	m.StepsLeft = b - 1
	iE = Fn6292(m, 16914932, 7)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		e = D
		f = c
		g = i
		h = 22
		goto a
	}
	E = iE
	goto aw
ax:
	c4 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, E, 617, c4)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == c4 {
		e = E
		f = c
		g = i
		h = 23
		goto a
	}
	goto ay
az:
	m.StepsLeft = b - 1
	iJ = Fn6292(m, 16866576, 7)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		e = E
		f = c
		g = i
		h = 24
		goto a
	}
	F = iJ
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1819(m, c, F, 618, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		e = F
		f = c
		g = i
		h = 25
		goto a
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	iO = Fn6292(m, 16855964, 5)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		e = F
		f = c
		g = i
		h = 26
		goto a
	}
	G = iO
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1819(m, c, G, 619, 0)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		e = G
		f = c
		g = i
		h = 27
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	iT = Fn6292(m, 16882704, 10)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		e = G
		f = c
		g = i
		h = 28
		goto a
	}
	H = iT
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1819(m, c, H, 620, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		e = H
		f = c
		g = i
		h = 29
		goto a
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	iY = Fn6292(m, 16852322, 11)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		e = H
		f = c
		g = i
		h = 30
		goto a
	}
	I = iY
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1819(m, c, I, 621, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		e = I
		f = c
		g = i
		h = 31
		goto a
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	i3 = Fn6292(m, 16913177, 7)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e = I
		f = c
		g = i
		h = 32
		goto a
	}
	J = i3
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1819(m, c, J, 622, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		e = J
		f = c
		g = i
		h = 33
		goto a
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	i8 = Fn6292(m, 16913493, 12)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		e = J
		f = c
		g = i
		h = 34
		goto a
	}
	K = i8
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1819(m, c, K, 623, 0)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		e = K
		f = c
		g = i
		h = 35
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	jd = Fn6292(m, 16912716, 13)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		e = K
		f = c
		g = i
		h = 36
		goto a
	}
	L = jd
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1819(m, c, L, 624, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		e = L
		f = c
		g = i
		h = 37
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	ji = Fn6292(m, 16847945, 3)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		e = L
		f = c
		g = i
		h = 38
		goto a
	}
	N = ji
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1819(m, c, N, 625, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		e = N
		f = c
		g = i
		h = 39
		goto a
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	jn = Fn6292(m, 16912620, 4)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = N
		f = c
		g = i
		h = 40
		goto a
	}
	O = jn
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1819(m, c, O, 625, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		e = O
		f = c
		g = i
		h = 41
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	js = Fn6292(m, 16834815, 5)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		e = O
		f = c
		g = i
		h = 42
		goto a
	}
	P = js
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1819(m, c, P, 626, -1)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		e = P
		f = c
		g = i
		h = 43
		goto a
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	jx = Fn6292(m, 16842373, 5)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		e = P
		f = c
		g = i
		h = 44
		goto a
	}
	Q = jx
	goto be
bf:
	m.StepsLeft = b - 1
	Fn1819(m, c, Q, 627, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		e = Q
		f = c
		g = i
		h = 45
		goto a
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	jC = Fn6292(m, 16885582, 5)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		e = Q
		f = c
		g = i
		h = 46
		goto a
	}
	R = jC
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn1819(m, c, R, 628, 0)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		e = R
		f = c
		g = i
		h = 47
		goto a
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	jH = Fn6292(m, 16800849, 3)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		e = R
		f = c
		g = i
		h = 48
		goto a
	}
	S = jH
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1819(m, c, S, 629, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		e = S
		f = c
		g = i
		h = 49
		goto a
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	jM = Fn6292(m, 16914891, 4)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		e = S
		f = c
		g = i
		h = 50
		goto a
	}
	T = jM
	goto bq
br:
	c5 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, T, 630, c5)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == c5 {
		e = T
		f = c
		g = i
		h = 51
		goto a
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	jR = Fn6292(m, 16873218, 6)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		e = T
		f = c
		g = i
		h = 52
		goto a
	}
	U = jR
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1819(m, c, U, 631, 0)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		e = U
		f = c
		g = i
		h = 53
		goto a
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	jW = Fn6292(m, 16838648, 4)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		e = U
		f = c
		g = i
		h = 54
		goto a
	}
	V = jW
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1819(m, c, V, 632, -1)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		e = V
		f = c
		g = i
		h = 55
		goto a
	}
	goto bA
bB:
	m.StepsLeft = b - 1
	j1 = Fn6292(m, 16885605, 4)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e = V
		f = c
		g = i
		h = 56
		goto a
	}
	W = j1
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1819(m, c, W, 633, 0)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		e = W
		f = c
		g = i
		h = 57
		goto a
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	j6 = Fn6292(m, 16915383, 5)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		e = W
		f = c
		g = i
		h = 58
		goto a
	}
	X = j6
	goto bG
bH:
	c6 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, X, 634, c6)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == c6 {
		e = X
		f = c
		g = i
		h = 59
		goto a
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	kb = Fn6292(m, 16835449, 4)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		e = X
		f = c
		g = i
		h = 60
		goto a
	}
	Y = kb
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1819(m, c, Y, 629, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		e = Y
		f = c
		g = i
		h = 61
		goto a
	}
	goto bM
bN:
	m.StepsLeft = b - 1
	kg = Fn6292(m, 16843446, 4)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		e = Y
		f = c
		g = i
		h = 62
		goto a
	}
	Z = kg
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn1819(m, c, Z, 635, -1)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		e = Z
		f = c
		g = i
		h = 63
		goto a
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	kl = Fn6292(m, 16858908, 9)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		e = Z
		f = c
		g = i
		h = 64
		goto a
	}
	aa = kl
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1819(m, c, aa, 635, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		e = aa
		f = c
		g = i
		h = 65
		goto a
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	kq = Fn6292(m, 16851977, 9)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		e = aa
		f = c
		g = i
		h = 66
		goto a
	}
	ab = kq
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1819(m, c, ab, 636, 0)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		e = ab
		f = c
		g = i
		h = 67
		goto a
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	kv = Fn6292(m, 16821208, 9)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		e = ab
		f = c
		g = i
		h = 68
		goto a
	}
	ac = kv
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn1819(m, c, ac, 637, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		e = ac
		f = c
		g = i
		h = 69
		goto a
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	kA = Fn6292(m, 16787154, 14)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		e = ac
		f = c
		g = i
		h = 70
		goto a
	}
	ad = kA
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1819(m, c, ad, 638, 0)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		e = ad
		f = c
		g = i
		h = 71
		goto a
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	kF = Fn6292(m, 16884899, 4)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		e = ad
		f = c
		g = i
		h = 72
		goto a
	}
	ae = kF
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1819(m, c, ae, 639, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		e = ae
		f = c
		g = i
		h = 73
		goto a
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	kK = Fn6292(m, 16884897, 6)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		e = ae
		f = c
		g = i
		h = 74
		goto a
	}
	af = kK
	goto cc
cd:
	c7 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, af, 640, c7)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == c7 {
		e = af
		f = c
		g = i
		h = 75
		goto a
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	kP = Fn6292(m, 16851929, 9)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		e = af
		f = c
		g = i
		h = 76
		goto a
	}
	ag = kP
	goto cg
ch:
	c8 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, ag, 641, c8)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == c8 {
		e = ag
		f = c
		g = i
		h = 77
		goto a
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	kU = Fn6292(m, 16851931, 7)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		e = ag
		f = c
		g = i
		h = 78
		goto a
	}
	ah = kU
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1819(m, c, ah, 642, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		e = ah
		f = c
		g = i
		h = 79
		goto a
	}
	goto cm
cn:
	m.StepsLeft = b - 1
	kZ = Fn6292(m, 16798029, 4)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		e = ah
		f = c
		g = i
		h = 80
		goto a
	}
	ai = kZ
	goto co
cp:
	m.StepsLeft = b - 1
	Fn1819(m, c, ai, 643, -1)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		e = ai
		f = c
		g = i
		h = 81
		goto a
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	k4 = Fn6292(m, 16803409, 9)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		e = ai
		f = c
		g = i
		h = 82
		goto a
	}
	aj = k4
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1819(m, c, aj, 644, -1)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		e = aj
		f = c
		g = i
		h = 83
		goto a
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	k9 = Fn6292(m, 16882767, 4)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		e = aj
		f = c
		g = i
		h = 84
		goto a
	}
	ak = k9
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn1819(m, c, ak, 645, -1)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		e = ak
		f = c
		g = i
		h = 85
		goto a
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	le = Fn6292(m, 16882249, 5)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		e = ak
		f = c
		g = i
		h = 86
		goto a
	}
	al = le
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn1819(m, c, al, 646, -1)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		e = al
		f = c
		g = i
		h = 87
		goto a
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	lj = Fn6292(m, 16852397, 5)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		e = al
		f = c
		g = i
		h = 88
		goto a
	}
	am = lj
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1819(m, c, am, 647, -1)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		e = am
		f = c
		g = i
		h = 89
		goto a
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	lo = Fn6292(m, 16884879, 4)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		e = am
		f = c
		g = i
		h = 90
		goto a
	}
	an = lo
	goto cI
cJ:
	c9 = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, an, 648, c9)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == c9 {
		e = an
		f = c
		g = i
		h = 91
		goto a
	}
	goto cK
cL:
	m.StepsLeft = b - 1
	lt = Fn6292(m, 16777511, 6)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		e = an
		f = c
		g = i
		h = 92
		goto a
	}
	ao = lt
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1819(m, c, ao, 649, 0)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		e = ao
		f = c
		g = i
		h = 93
		goto a
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	ly = Fn6292(m, 16911367, 4)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		e = ao
		f = c
		g = i
		h = 94
		goto a
	}
	ap = ly
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn1819(m, c, ap, 649, 0)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		e = ap
		f = c
		g = i
		h = 95
		goto a
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	lD = Fn6292(m, 16875348, 3)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		e = ap
		f = c
		g = i
		h = 96
		goto a
	}
	aq = lD
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn1819(m, c, aq, 650, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		e = aq
		f = c
		g = i
		h = 97
		goto a
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	lI = Fn6292(m, 16825345, 6)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		e = aq
		f = c
		g = i
		h = 98
		goto a
	}
	ar = lI
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1819(m, c, ar, 650, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		e = ar
		f = c
		g = i
		h = 99
		goto a
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	lN = Fn6292(m, 16849219, 4)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		e = ar
		f = c
		g = i
		h = 100
		goto a
	}
	as = lN
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn1819(m, c, as, 651, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		e = as
		f = c
		g = i
		h = 101
		goto a
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	lS = Fn6292(m, 16841769, 6)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		e = as
		f = c
		g = i
		h = 102
		goto a
	}
	at = lS
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn1819(m, c, at, 651, 0)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		e = at
		f = c
		g = i
		h = 103
		goto a
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	lX = Fn6292(m, 16855070, 8)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		e = at
		f = c
		g = i
		h = 104
		goto a
	}
	au = lX
	goto da
db:
	da = 1
	m.StepsLeft = b - 1
	Fn1819(m, c, au, 652, da)
	a = m.M
	b = m.StepsLeft
	l0 = m.G1
	if l0 == da {
		e = au
		f = c
		g = i
		h = 105
		goto a
	}
	goto dc
dd:
	m.StepsLeft = b - 1
	l2 = Fn6292(m, 16846451, 17)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		e = au
		f = c
		g = i
		h = 106
		goto a
	}
	av = l2
	goto de
df:
	m.StepsLeft = b - 1
	Fn1819(m, c, av, 653, 0)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		e = av
		f = c
		g = i
		h = 107
		goto a
	}
	goto dg
dh:
	m.StepsLeft = b - 1
	l7 = Fn6292(m, 16846469, 17)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		e = av
		f = c
		g = i
		h = 108
		goto a
	}
	aw = l7
	goto di
dj:
	m.StepsLeft = b - 1
	Fn1819(m, c, aw, 654, 0)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		e = aw
		f = c
		g = i
		h = 109
		goto a
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	mc = Fn6292(m, 16846306, 12)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		e = aw
		f = c
		g = i
		h = 110
		goto a
	}
	ax = mc
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn1819(m, c, ax, 655, -1)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		e = ax
		f = c
		g = i
		h = 111
		goto a
	}
	goto do
dp:
	m.StepsLeft = b - 1
	mh = Fn6292(m, 16834262, 19)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		e = ax
		f = c
		g = i
		h = 112
		goto a
	}
	ba = mh
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn1819(m, c, ba, 656, 0)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		e = ba
		f = c
		g = i
		h = 113
		goto a
	}
	goto ds
dt:
	mm = *(*int32)(unsafe.Add(a, _consts[14]))
	ay = mm
	goto du
dv:
	m.StepsLeft = b - 1
	mo = Fn6292(m, 16864405, 16)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		e = ay
		f = c
		g = i
		h = 114
		goto a
	}
	az = mo
	goto dw
dx:
	m.StepsLeft = b - 1
	mr = Fn1778(m, ay, az)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		e = ay
		f = c
		g = az
		h = 115
		goto a
	}
	k = mr
	goto dy
dz:
	m.StepsLeft = b - 1
	mu = Fn6292(m, 16821163, 8)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		e = k
		f = c
		g = az
		h = 116
		goto a
	}
	aA = mu
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn1819(m, k, aA, 657, 0)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		e = k
		f = c
		g = aA
		h = 117
		goto a
	}
	goto dC
dD:
	m.StepsLeft = b - 1
	mz = Fn6292(m, 16851939, 8)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		e = k
		f = c
		g = aA
		h = 118
		goto a
	}
	aB = mz
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn1819(m, k, aB, 658, 0)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		e = k
		f = c
		g = aB
		h = 119
		goto a
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	mE = Fn6292(m, 16858834, 8)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		e = k
		f = c
		g = aB
		h = 120
		goto a
	}
	aC = mE
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn1819(m, k, aC, 659, -1)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		e = k
		f = c
		g = aC
		h = 121
		goto a
	}
	goto dK
dL:
	m.StepsLeft = b - 1
	mJ = Fn6292(m, 16882235, 7)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		e = k
		f = c
		g = aC
		h = 122
		goto a
	}
	aD = mJ
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn1819(m, k, aD, 660, -1)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		e = k
		f = c
		g = aD
		h = 123
		goto a
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	mO = Fn6292(m, 16837965, 11)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		e = k
		f = c
		g = aD
		h = 124
		goto a
	}
	aE = mO
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn1819(m, k, aE, 660, -1)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		e = k
		f = c
		g = aE
		h = 125
		goto a
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	mT = Fn6292(m, 16838795, 13)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		e = k
		f = c
		g = aE
		h = 126
		goto a
	}
	r = mT
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn1819(m, k, r, 661, -1)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		e = k
		f = c
		g = r
		h = 127
		goto a
	}
	goto dW
dX:
	mY = m.G1
	if mY == 2 {
		goto f4
	}
	bK = c
	bL = k
f5:
	m5 = m.G1
	m6 = m.G1
	if m6 == 2 {
		goto f6
	}
	dc = 0
f7:
	if base.B2i32(m5 == 0)|base.B2i32(dc == 0) != 0 {
		goto f8
	}
n:
	nn = m.G1
	if nn == 1 {
		e = k
		f = c
		g = r
		h = 128
		goto a
	}
	goto dY
f4:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 8
	m2 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(db)))
	m4 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	bK = m3
	bL = m4
	goto f5
f9:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = dd
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 4
	nj = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bK
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = bL
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 8
	goto n
f6:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	dc = nc
	goto f7
f8:
	dd = 0
	m.StepsLeft = b - 1
	Fn1781(m, bK, bL, dd)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		goto f9
	}
	goto n
dZ:
	np = *(*int32)(unsafe.Add(a, _consts[14]))
	aF = np
	goto d0
d1:
	m.StepsLeft = b - 1
	nr = Fn6292(m, 16862501, 16)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		e = aF
		f = c
		g = r
		h = 129
		goto a
	}
	aG = nr
	goto d2
d3:
	m.StepsLeft = b - 1
	nu = Fn1778(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		e = aF
		f = c
		g = aG
		h = 130
		goto a
	}
	j = nu
	goto d4
d5:
	m.StepsLeft = b - 1
	nx = Fn6292(m, 16915541, 2)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		e = j
		f = c
		g = aG
		h = 131
		goto a
	}
	aH = nx
	goto d6
d7:
	df = 1
	m.StepsLeft = b - 1
	Fn1819(m, j, aH, 662, df)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == df {
		e = j
		f = c
		g = aH
		h = 132
		goto a
	}
	goto d8
d9:
	m.StepsLeft = b - 1
	nC = Fn6292(m, 16787142, 5)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		e = j
		f = c
		g = aH
		h = 133
		goto a
	}
	aI = nC
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn1819(m, j, aI, 663, -1)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		e = j
		f = c
		g = aI
		h = 134
		goto a
	}
	goto ec
ed:
	m.StepsLeft = b - 1
	nH = Fn6292(m, 16847899, 6)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		e = j
		f = c
		g = aI
		h = 135
		goto a
	}
	aJ = nH
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn1819(m, j, aJ, 664, -1)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		e = j
		f = c
		g = aJ
		h = 136
		goto a
	}
	goto eg
eh:
	m.StepsLeft = b - 1
	nM = Fn6292(m, 16796645, 4)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		e = j
		f = c
		g = aJ
		h = 137
		goto a
	}
	aK = nM
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn1819(m, j, aK, 665, -1)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		e = j
		f = c
		g = aK
		h = 138
		goto a
	}
	goto ek
el:
	m.StepsLeft = b - 1
	nR = Fn6292(m, 16852193, 8)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		e = j
		f = c
		g = aK
		h = 139
		goto a
	}
	aL = nR
	goto em
en:
	dg = 1
	m.StepsLeft = b - 1
	Fn1819(m, j, aL, 666, dg)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == dg {
		e = j
		f = c
		g = aL
		h = 140
		goto a
	}
	goto eo
ep:
	m.StepsLeft = b - 1
	nW = Fn6292(m, 16838777, 14)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		e = j
		f = c
		g = aL
		h = 141
		goto a
	}
	n = nW
	goto eq
er:
	m.StepsLeft = b - 1
	Fn1819(m, j, n, 667, -1)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		e = j
		f = c
		g = n
		h = 142
		goto a
	}
	goto es
et:
	n1 = m.G1
	if n1 == 2 {
		goto ga
	}
	bM = c
	bN = j
gb:
	n8 = m.G1
	n9 = m.G1
	if n9 == 2 {
		goto gc
	}
	di = 0
gd:
	if base.B2i32(n8 == 0)|base.B2i32(di == 0) != 0 {
		goto ge
	}
o:
	oq = m.G1
	if oq == 1 {
		e = j
		f = c
		g = n
		h = 143
		goto a
	}
	goto eu
ga:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 8
	n5 = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(dh)))
	n7 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	bM = n6
	bN = n7
	goto gb
gf:
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = dj
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 4
	om = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bM
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = bN
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 8
	goto o
gc:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 4
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	di = of
	goto gd
ge:
	dj = 0
	m.StepsLeft = b - 1
	Fn1781(m, bM, bN, dj)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		goto gf
	}
	goto o
ev:
	bO = 0
	os = m.G1
	if os == 2 {
		goto gg
	}
	aM = 16826994
	dl = bO
	dm = bO
gh:
	oA = m.G1
	if oA == 2 {
		goto gi
	}
	dn = bO
gj:
	oH = m.G1
	if oH == 0 {
		goto gk
	}
	bQ = dl
	bR = dm
gl:
	oK = m.G1
	do = 0
	if base.B2i32(oK == do)|base.B2i32(dn == do) != 0 {
		goto gm
	}
	dq = aM
gn:
	oN = m.G1
	if oN == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	oX = m.G1
	if oX == 1 {
		e = j
		f = c
		g = n
		h = 144
		goto a
	}
	bT = dr
	goto ew
gg:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 12
	ow = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ow)))
	ox = *(*int32)(unsafe.Add(a, uint32(bP)))
	oy = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	aM = ox
	dl = oz
	dm = oy
	goto gh
gq:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = dp
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aM
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bQ
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 12
	dr = 0
	goto p
gi:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 4
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	dn = oG
	goto gj
gk:
	m.StepsLeft = b - 1
	oI = Fn8202(m, aM)
	a = m.M
	b = m.StepsLeft
	oJ = *(*int32)(unsafe.Add(a, _consts[15]))
	bQ = oI
	bR = oJ
	goto gl
gm:
	dp = 0
	m.StepsLeft = b - 1
	oL = Fn6291(m, aM, bQ, bR, dp)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		goto gq
	}
	dq = oL
	goto gn
gp:
	dr = dq
	goto p
ex:
	m.StepsLeft = b - 1
	ds = Fn6298(m, bT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = ds
	bU = ds
	goto ey
ez:
	bV = 0
	o0 = m.G1
	if o0 == 2 {
		goto gr
	}
	aN = 16893778
	dt = bV
	du = bV
gs:
	o8 = m.G1
	if o8 == 2 {
		goto gt
	}
	dv = bV
gu:
	pf = m.G1
	if pf == 0 {
		goto gv
	}
	bX = dt
	bY = du
gw:
	pi = m.G1
	dw = 0
	if base.B2i32(pi == dw)|base.B2i32(dv == dw) != 0 {
		goto gx
	}
	dy = aN
gy:
	pl = m.G1
	if pl == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	pv = m.G1
	if pv == 1 {
		e = j
		f = bU
		g = n
		h = 145
		goto a
	}
	b0 = dz
	goto eA
gr:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 12
	o4 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	o6 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aN = o5
	dt = o7
	du = o6
	goto gs
gA:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = dx
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aN
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bX
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 12
	dz = 0
	goto q
gt:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 4
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	dv = pe
	goto gu
gv:
	m.StepsLeft = b - 1
	pg = Fn8202(m, aN)
	a = m.M
	b = m.StepsLeft
	ph = *(*int32)(unsafe.Add(a, _consts[15]))
	bX = pg
	bY = ph
	goto gw
gx:
	dx = 0
	m.StepsLeft = b - 1
	pj = Fn6291(m, aN, bX, bY, dx)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		goto gA
	}
	dy = pj
	goto gy
gz:
	dz = dy
	goto q
eB:
	m.StepsLeft = b - 1
	dA = Fn6298(m, b0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = dA
	b1 = dA
	goto eC
eD:
	b2 = 0
	py = m.G1
	if py == 2 {
		goto gB
	}
	aO = 16896175
	dB = b2
	dC = b2
gC:
	pG = m.G1
	if pG == 2 {
		goto gD
	}
	dD = b2
gE:
	pN = m.G1
	if pN == 0 {
		goto gF
	}
	b4 = dB
	b5 = dC
gG:
	pQ = m.G1
	dE = 0
	if base.B2i32(pQ == dE)|base.B2i32(dD == dE) != 0 {
		goto gH
	}
	dG = aO
gI:
	pT = m.G1
	if pT == 0 {
		goto gJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p3 = m.G1
	if p3 == 1 {
		e = j
		f = b1
		g = n
		h = 146
		goto a
	}
	b7 = dH
	goto eE
gB:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 12
	pC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(b3)))
	pE = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	aO = pD
	dB = pF
	dC = pE
	goto gC
gK:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = dF
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aO
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b4
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 12
	dH = 0
	goto r
gD:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	dD = pM
	goto gE
gF:
	m.StepsLeft = b - 1
	pO = Fn8202(m, aO)
	a = m.M
	b = m.StepsLeft
	pP = *(*int32)(unsafe.Add(a, _consts[15]))
	b4 = pO
	b5 = pP
	goto gG
gH:
	dF = 0
	m.StepsLeft = b - 1
	pR = Fn6291(m, aO, b4, b5, dF)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto gK
	}
	dG = pR
	goto gI
gJ:
	dH = dG
	goto r
eF:
	m.StepsLeft = b - 1
	dI = Fn6298(m, b7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = dI
	b8 = dI
	goto eG
eH:
	b9 = 0
	p6 = m.G1
	if p6 == 2 {
		goto gL
	}
	aP = 16909574
	dJ = b9
	dK = b9
gM:
	qe = m.G1
	if qe == 2 {
		goto gN
	}
	dL = b9
gO:
	ql = m.G1
	if ql == 0 {
		goto gP
	}
	cb = dJ
	cc = dK
gQ:
	qo = m.G1
	dM = 0
	if base.B2i32(qo == dM)|base.B2i32(dL == dM) != 0 {
		goto gR
	}
	dO = aP
gS:
	qr = m.G1
	if qr == 0 {
		goto gT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	qB = m.G1
	if qB == 1 {
		e = j
		f = b8
		g = n
		h = 147
		goto a
	}
	dQ = dP
	goto eI
gL:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 12
	qa = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(ca)))
	qc = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aP = qb
	dJ = qd
	dK = qc
	goto gM
gU:
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = dN
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 4
	qx = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aP
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cb
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 12
	dP = 0
	goto s
gN:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	dL = qk
	goto gO
gP:
	m.StepsLeft = b - 1
	qm = Fn8202(m, aP)
	a = m.M
	b = m.StepsLeft
	qn = *(*int32)(unsafe.Add(a, _consts[15]))
	cb = qm
	cc = qn
	goto gQ
gR:
	dN = 0
	m.StepsLeft = b - 1
	qp = Fn6291(m, aP, cb, cc, dN)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		goto gU
	}
	dO = qp
	goto gS
gT:
	dP = dO
	goto s
eJ:
	m.StepsLeft = b - 1
	qD = Fn6298(m, dQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[19])) = qD
	goto eK
}
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, rv, rw, rx, ry, rz, T, rA, rB, rC, rD, rE, rF, rG, rH, rI int32
	var rJ, rK, rL, rM, rN, rO, rP, gA, ai, aE, aQ, as, gB, gC, km, gD int32
	var kn, dh, di, A, gE, cg, y, rQ, rR, rS, rT, rU, rV, rW, w, rX int32
	var rY, dj, ko, kp, kq, rZ, r0, gF, dk, aR, c, r1, kr, gG, r2, r3 int32
	var r4, r5, r6, gH, r7, r8, r9, dl, ks, kt, sa, sb, sc, sd, se, sf int32
	var sg, ku, sh, kv, dm, bh, si, kw, gI, gJ, gK, sj, kx, sk, sl, dn int32
	var sm, sn, ky, kz, kA, so, kB, sp, kC, sq, sr, ss, st, su, sv, gL int32
	var sw, sx, sy, kD, sz, L, sA, gM, sB, sC, kE, kF, do, aj, dp, z int32
	var sD, kG, sE, sF, kH, sG, kI, bG, sH, kJ, kK, sI, sJ, ch, sK, kL int32
	var dq, B, v, sL, kM, kN, sM, kO, kP, dr, ds, sN, kQ, sO, sP, sQ int32
	var kR, dt, sR, kS, kT, sS, sT, du, sU, gN, kU, kV, ci, gO, x, sV int32
	var aF, sW, kW, kX, gP, sX, kY, sY, gQ, sZ, s0, s1, s2, s3, gR, s4 int32
	var s5, s6, dv, gS, kZ, s7, s8, s9, ta, tb, tc, td, k0, te, tf, gT int32
	var tg, k1, th, ti, k2, tj, tk, tl, tm, tn, to, tp, gU, tq, tr, ts int32
	var k3, tt, k4, G, tu, gV, tv, tw, k5, k6, dw, ak, bH, Y, tx, k7 int32
	var k8, k9, dx, cj, ty, tz, tA, gW, tB, tC, tD, tE, tF, gX, tG, tH int32
	var tI, aG, gY, gZ, tJ, tK, tL, tM, tN, tO, tP, ck, tQ, la, tR, tS int32
	var bi, tT, dy, tU, tV, bj, tW, tX, lb, tY, tZ, lc, t0, t1, ld, t2 int32
	var dz, t3, t4, t5, t6, le, t7, t8, g0, t9, ua, ub, dA, dB, dC, dD int32
	var uc, ud, ue, uf, ug, uh, g1, ui, uj, uk, lf, ul, lg, um, lh, li int32
	var lj, lk, un, uo, up, ll, lm, bI, a6, bk, ln, uq, lo, ur, dE, us int32
	var lp, ut, uu, uv, lq, g2, uw, dF, lr, ls, lt, bl, lu, ux, lv, Z int32
	var cl, uy, lw, dG, uz, g3, cm, uA, uB, uC, lx, uD, ly, lz, uE, lA int32
	var lB, dH, bJ, g4, uF, uG, lC, g5, uH, lD, dI, cn, uI, uJ, uK, uL int32
	var uM, uN, uO, uP, lE, uQ, uR, co, cp, uS, uT, uU, uV, uW, uX, uY int32
	var g6, uZ, lF, u0, lG, lH, u1, u2, g7, u3, dJ, u4, u5, g8, u6, u7 int32
	var lI, u8, lJ, u9, lK, lL, lM, va, vb, vc, vd, ve, vf, lN, vg, vh int32
	var vi, g9, vj, ha, vk, vl, vm, lO, hb, bm, lP, lQ, cq, cr, bK, vn int32
	var vo, hc, vp, vq, lR, vr, bn, bL, bM, vs, lS, dK, vt, vu, vv, dL int32
	var vw, lT, vx, hd, vy, vz, vA, vB, vC, he, vD, vE, vF, dM, hf, lU int32
	var vG, vH, vI, vJ, vK, vL, vM, lV, vN, vO, hg, vP, lW, vQ, vR, lX int32
	var vS, vT, vU, vV, vW, vX, vY, hh, vZ, v0, v1, lY, v2, hi, v3, lZ int32
	var l5, l6, l7, cs, dN, v4, l8, v5, hj, l9, dO, aa, aq, E, aH, aS int32
	var F, D, C, v6, ma, v7, dP, v8, ct, v9, mb, wa, wb, wc, hk, wd int32
	var mc, we, md, me, mf, wf, wg, dQ, cu, aI, wh, dR, wi, wj, wk, wl int32
	var wm, dS, wn, wo, wp, wq, dT, hl, mg, mh, wr, ws, wt, wu, wv, ww int32
	var wx, mi, wy, wz, wA, hm, hn, wB, mj, wC, wD, mk, wE, wF, wG, wH int32
	var wI, wJ, wK, dU, wL, wM, wN, ml, wO, al, wP, wQ, wR, mm, wS, ho int32
	var wT, mn, wU, mo, bN, bO, wV, dV, wW, wX, wY, wZ, w0, dW, w1, w2 int32
	var w3, w4, dX, hp, mp, mq, w5, w6, w7, w8, w9, xa, xb, mr, xc, xd int32
	var xe, hq, hr, xf, ms, xg, xh, mt, xi, xj, xk, xl, xm, xn, xo, dY int32
	var xp, xq, xr, mu, xs, bo, xt, xu, xv, xw, xx, hs, xy, xz, ht, dZ int32
	var d0, am, aT, xA, xB, a7, xC, xD, xE, bP, xF, xG, mv, cv, xH, mw int32
	var xI, xJ, xK, cw, xL, xM, d1, mx, xN, xO, xP, my, d2, xQ, mz, mA int32
	var xR, xS, hu, mB, cx, d3, xT, xU, xV, xW, xX, xY, mC, xZ, x0, cy int32
	var cz, x1, x2, x3, x4, x5, x6, x7, hv, x8, mD, x9, mE, mF, ya, yb int32
	var hw, yc, d4, yd, ye, hx, yf, yg, mG, yh, mH, yi, mI, mJ, mK, yj int32
	var yk, yl, ym, yn, yo, mL, yp, yq, yr, hy, ys, hz, yt, mM, yu, hA int32
	var yv, yw, yx, yy, yz, hB, yA, yB, yC, d5, hC, mN, yD, yE, yF, yG int32
	var yH, yI, yJ, mO, yK, yL, hD, yM, mP, yN, yO, mQ, yP, yQ, yR, yS int32
	var yT, yU, yV, hE, yW, yX, yY, mR, yZ, mS, bQ, y0, mT, y1, y2, hF int32
	var mU, mV, d6, hG, aU, bR, d7, y3, y4, y5, d8, y6, mW, mX, y7, y8 int32
	var d9, hH, y9, ea, za, zb, zc, zd, ze, eb, zf, zg, zh, zi, ec, hI int32
	var mY, mZ, zj, zk, zl, zm, zn, zo, zp, m0, zq, zr, zs, hJ, hK, zt int32
	var m1, zu, zv, m2, zw, zx, zy, zz, zA, zB, zC, ed, zD, zE, zF, m3 int32
	var zG, m4, hL, hM, H, zH, zI, U, zJ, zK, zL, aV, zM, zN, ee, zO int32
	var zP, m5, zQ, cA, zR, m6, zS, ef, zT, zU, zV, zW, zX, eg, zY, zZ int32
	var z0, z1, aW, m7, m8, hN, z2, z3, z4, z5, z6, z7, z8, hO, z9, Aa int32
	var m9, na, eh, hP, Ab, nb, hQ, Ac, nc, Ad, Ae, hR, Af, nd, Ag, Ah int32
	var Ai, Aj, ne, ei, hS, hT, Ak, Al, nf, Am, hU, An, Ao, ng, nh, ni int32
	var nj, Ap, Aq, Ar, As, At, Au, ej, Av, Aw, Ax, nk, Ay, nl, ek, Az int32
	var nm, nn, cB, AA, bS, AB, AC, AD, AE, AF, bT, AG, AH, AI, AJ, AK int32
	var AL, bp, no, np, nq, el, hV, AM, AN, AO, AP, AQ, AR, AS, cC, AT int32
	var AU, hW, AV, nr, em, en, hX, AW, ns, AX, AY, aX, AZ, nt, hY, A0 int32
	var A1, nu, A2, cD, A3, A4, A5, nv, nw, eo, nx, ny, A6, A7, A8, nz int32
	var hZ, A9, Ba, Bb, Bc, Bd, ep, eq, er, es, Be, Bf, Bg, Bh, Bi, Bj int32
	var bU, Bk, Bl, Bm, nA, Bn, cE, Bo, Bp, Bq, Br, Bs, Bt, Bu, nB, Bv int32
	var Bw, cF, cG, Bx, By, Bz, BA, BB, BC, BD, h0, BE, nC, BF, nD, nE int32
	var BG, BH, h1, BI, et, BJ, BK, h2, BL, BM, nF, BN, nG, BO, nH, nI int32
	var nJ, BP, BQ, BR, BS, BT, BU, nK, BV, BW, BX, h3, BY, nL, X, h4 int32
	var BZ, eu, B0, B1, B2, B3, B4, h5, B5, B6, B7, at, nM, nN, B8, B9 int32
	var Ca, Cb, Cc, Cd, Ce, nO, Cf, nP, ev, h6, nQ, Cg, nR, nS, h7, ew int32
	var Ch, nT, h8, Ci, nU, Cj, Ck, h9, Cl, Cm, Cn, Co, nV, nW, bV, ia int32
	var Cp, nX, Cq, ib, nY, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, ic, CA int32
	var CB, CC, cH, CD, aY, CE, CF, cI, nZ, CG, id, CH, CI, CJ, CK, CL int32
	var ex, CM, CN, CO, CP, cJ, ey, ie, ez, CQ, CR, CS, CT, CU, CV, CW int32
	var eA, CX, n0, CY, CZ, eB, C0, C1, n1, C2, ig, C3, C4, C5, n2, C6 int32
	var ih, ii, ij, C7, C8, C9, Da, Db, Dc, eC, Dd, De, Df, n3, Dg, eD int32
	var Dh, n4, ik, Di, Dj, Dk, bq, Dl, Dm, n5, cK, Dn, n6, Do, Dp, Dq int32
	var cL, Dr, Ds, eE, n7, Dt, Du, Dv, n8, eF, Dw, n9, oa, Dx, Dy, il int32
	var ob, oc, eG, br, Dz, od, im, DA, DB, DC, DD, DE, DF, in, DG, DH int32
	var DI, eH, io, ip, DJ, DK, DL, DM, DN, DO, DP, DQ, oe, of, DR, DS int32
	var og, DT, DU, DV, DW, DX, DY, DZ, iq, D0, D1, D2, oh, D3, ir, D4 int32
	var bW, is, it, bs, D5, oi, D6, D7, oj, iu, ok, eI, D8, aZ, eJ, iv int32
	var bX, D9, Ea, Eb, ol, Ec, om, Ed, Ee, iw, on, Ef, cM, ix, Eg, Eh int32
	var Ei, Ej, Ek, El, oo, Em, En, cN, cO, Eo, Ep, Eq, Er, Es, Et, Eu int32
	var iy, Ev, op, Ew, oq, or, Ex, Ey, iz, Ez, eK, EA, EB, iA, EC, ED int32
	var os, EE, ot, EF, ou, ov, ow, EG, EH, EI, EJ, EK, EL, ox, EM, EN int32
	var EO, iB, EP, iC, EQ, oy, ER, iD, ES, ET, EU, EV, EW, iE, EX, EY int32
	var EZ, eL, iF, oz, E0, E1, E2, E3, E4, E5, E6, oA, E7, E8, iG, E9 int32
	var oB, Fa, Fb, oC, Fc, Fd, Fe, Ff, Fg, Fh, Fi, iH, Fj, Fk, Fl, oD int32
	var Fm, oE, cP, Fn, oF, Fo, Fp, oG, oH, Fq, oI, oJ, oK, oL, oM, bY int32
	var ab, bZ, iI, a0, bt, Fr, eM, Fs, oN, cQ, oO, oP, oQ, oR, iJ, eN int32
	var a8, Ft, Fu, iK, Fv, eO, oS, oT, eP, iL, Fw, eQ, Fx, oU, Fy, Fz int32
	var FA, oV, iM, FB, oW, oX, eR, eS, b0, FC, oY, oZ, FD, eT, eU, eV int32
	var eW, eX, cR, eY, eZ, e0, FE, FF, FG, iN, FH, FI, FJ, e1, iO, iP int32
	var iQ, iR, iS, iT, e2, iU, e3, FK, o0, iV, FL, FM, FN, FO, FP, FQ int32
	var e4, FR, FS, FT, FU, e5, iW, iX, e6, FV, FW, FX, FY, FZ, F0, F1 int32
	var e7, F2, F3, o1, F4, o2, F5, F6, e8, F7, F8, o3, F9, iY, Ga, Gb int32
	var Gc, iZ, i0, Gd, Ge, Gf, Gg, Gh, Gi, e9, Gj, Gk, Gl, Gm, Gn, i1 int32
	var i2, i3, i4, cS, cT, b1, i5, O, a1, Go, o4, Gp, i6, Gq, Gr, Gs int32
	var Gt, Gu, i7, Gv, Gw, Gx, fa, i8, o5, Gy, Gz, GA, GB, GC, GD, GE int32
	var o6, GF, GG, i9, GH, o7, GI, GJ, o8, GK, GL, GM, GN, GO, GP, GQ int32
	var ja, GR, GS, GT, o9, GU, pa, P, GV, jb, GW, GX, pb, pc, fb, jc int32
	var GY, pd, jd, fc, je, pe, au, fd, cU, fe, ff, fg, ac, GZ, pf, fh int32
	var G3, cV, jf, G4, G5, G6, pg, G7, G8, jg, G9, ph, pi, a9, fi, av int32
	var Ha, Hb, fj, pj, jh, fk, fl, fm, Hc, pk, Hd, pl, ji, pm, pn, He int32
	var fn, Hf, jj, po, pp, pq, jk, jl, pr, jm, ps, pt, jn, jo, jp, jq int32
	var jr, js, jt, fo, bu, fp, ju, bv, bw, Hg, Hh, Hi, Hj, bx, Hk, Hl int32
	var Hm, b2, Hn, Ho, pu, cW, Hp, pv, Hq, Hr, Hs, cX, Ht, Hu, fq, pw int32
	var Hv, Hw, Hx, px, fr, Hy, py, pz, Hz, HA, jv, pA, jw, fs, HB, jx int32
	var HC, HD, HE, HF, HG, HH, pB, HI, HJ, cY, cZ, HK, HL, HM, HN, HO int32
	var HP, HQ, jy, HR, pC, HS, pD, pE, HT, HU, jz, HV, ft, HW, HX, jA int32
	var HY, HZ, pF, H0, pG, H1, pH, pI, pJ, H2, H3, H4, H5, H6, H7, pK int32
	var H8, H9, Ia, jB, Ib, pL, ar, aJ, c0, by, J, b3, aw, ax, aK, aL int32
	var aM, aN, aO, Ic, jC, Id, fu, pM, Ie, pN, bz, jD, If, Ig, Ih, pO int32
	var fv, c1, Ii, pP, fw, Ij, fx, jE, Ik, Il, Im, pQ, In, pR, Io, pS int32
	var pT, Ip, jF, pU, pV, pW, pX, pY, jG, pZ, Iq, Ir, b4, p0, jH, p1 int32
	var b5, b6, Is, p2, c2, a2, It, Iu, Iv, fy, Iw, p3, fz, Ix, fA, jI int32
	var Iy, Iz, IA, p4, IB, p5, IC, p6, p7, ID, jJ, p8, p9, qa, jK, jL int32
	var fB, fC, IE, IF, fD, IG, qb, qc, qd, fE, Q, ay, fF, R, qe, K int32
	var N, a3, I, a4, az, aA, ba, aB, aC, ad, IH, II, c3, ae, IJ, b7 int32
	var IK, qf, IL, c4, c5, IM, fG, qg, qh, qi, qj, qk, fH, fI, b8, IN int32
	var b9, fJ, ql, IO, qm, qn, qo, fK, qp, ca, IP, IQ, c6, c7, IR, fL int32
	var qq, IS, IT, fM, IU, IV, IW, IX, IY, bA, IZ, I0, I1, I2, I3, I4 int32
	var I5, jM, bB, jN, qr, qs, qt, jO, I6, I7, I8, I9, Ja, Jb, Jc, qu int32
	var Jd, jP, jQ, Je, qv, bb, qw, fN, qx, Jf, Jg, jR, Jh, fO, qy, qz int32
	var Ji, jS, fP, Jj, qA, jT, Jk, qB, Jl, Jm, qC, Jn, qD, jU, qE, fQ int32
	var Jo, Jp, jV, Jq, Jr, Js, Jt, Ju, Jv, Jw, bC, Jx, Jy, Jz, qF, JA int32
	var qG, bD, qH, fR, fS, JB, qI, c8, c9, da, db, JC, JD, qJ, qK, jW int32
	var fT, jX, JE, qL, qM, bc, fU, bd, jY, JF, fV, JG, qN, dc, dd, JH int32
	var JI, JJ, qO, qP, de, cb, fW, JK, qQ, fX, JL, fY, jZ, JM, JN, JO int32
	var qR, JP, JQ, JR, j0, qS, qT, fZ, qU, j1, JS, qV, qW, qX, qY, JT int32
	var qZ, q0, q1, q2, q3, q4, q5, j2, q6, j3, j4, j5, j6, j7, j8, JU int32
	var q7, q8, f0, f1, f2, cc, f3, f4, f5, f6, f7, JV, f8, JW, q9, JX int32
	var JY, JZ, ra, j9, J0, f9, ga, gb, gc, gd, ge, gf, gg, cd, gh, J1 int32
	var rb, rc, V, af, S, be, aD, ag, ah, aP, an, ao, J2, rd, re, J3 int32
	var rf, rg, ka, ce, bE, J4, J5, J6, rh, ri, df, dg, bF, J7, rj, kb int32
	var gi, J8, J9, Ka, rk, Kb, rl, Kc, rm, rn, Kd, kc, ro, rp, rq, rr int32
	var rs, kd, gj, Ke, ke, rt, gk, kf, kg, Kf, Kg, kh, ki, gl, gm, a5 int32
	var gn, bf, bg, gp, gq, cf, gr, gs, gt, gu, gv, gw, Kh, Ki, kj, gx int32
	var Kj, ru, gy, gz, kk, Kk, Kl, Km, Kn, kl, Ko, Kp, Kq, Kr, Ks, d int32
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var Kt, Ku, Kv, Kw, Kx, Ky, W, Kz, KA, KB int32
	_, _, _ = tX, t4, Kp
	ap = 0
	rv = m.G1
	if rv == 2 {
		goto aj
	}
	gA = l0
	ai = l1
	aE = l2
	aQ = l3
	as = l4
	gB = ap
	gC = ap
	km = ap
	gD = ap
	kn = ap
	dh = ap
	di = ap
	A = ap
	gE = ap
	cg = ap
	y = ap
ak:
	rQ = m.G1
	if rQ == 2 {
		goto al
	}
	w = ap
am:
	rX = m.G1
	if rX == 0 {
		goto an
	}
	dk = gA
	aR = km
	c = kn
ao:
	r1 = m.G1
	kr = 0
	if base.B2i32(r1 == kr)|base.B2i32(w == kr) != 0 {
		goto ap
	}
	L = gD
aq:
	sA = m.G1
	if sA == 0 {
		goto ar
	}
	do = dk
	aj = gB
	dp = gC
	z = gE
as:
	sD = m.G1
	if z != 0 {
		goto at
	}
	kG = 1
au:
	if kG != 0 {
		goto av
	}
	bG = dp
aw:
	sH = m.G1
	if sH == 0 {
		goto ax
	}
	dq = do
	B = dh
	v = di
ay:
	sL = m.G1
	if sL == 0 {
		goto az
	}
	dr = dq
	ds = bG
aA:
	sN = m.G1
	if ds != 0 {
		goto aB
	}
	kQ = 1
aC:
	if kQ != 0 {
		goto aD
	}
	dt = dr
aE:
	sR = m.G1
	if sR != 0 {
		goto aF
	}
	kS = 0
	if dt < kS {
		du = kS
		goto r
	}
	kT = dt & 16777215
	sS = *(*int32)(unsafe.Add(a, _consts[20]))
	if sS <= kT {
		du = 0
		goto r
	}
	sT = *(*int32)(unsafe.Add(a, uint32(kT<<4)+uint32(_consts[21])))
	du = sT
r:
	if du == 0 {
		goto aG
	}
	sU = *(*int32)(unsafe.Add(a, uint32(du+68)))
	gN = sU & 16777215
aH:
	kU = gN
	kV = base.B2i32(uint32(gN) < 3)
aI:
	ci = kU
	gO = ds
	x = kV
s:
	sV = m.G1
	if sV != 0 {
		goto aJ
	}
	aF = base.B2i32(uint32(v) <= uint32(L))
aK:
	sW = m.G1
	if sW == 0 {
		goto aL
	}
	gP = ci
aM:
	sX = m.G1
	if as != 0 {
		goto aN
	}
	kY = 1
aO:
	if kY != 0 {
		goto aP
	}
	G = as
aQ:
	tu = m.G1
	if tu == 0 {
		goto aR
	}
	dw = gP
	ak = aE
	bH = aQ
	Y = aR
aS:
	tx = m.G1
	if tx == 0 {
		goto aT
	}
	dx = dw
	cj = ai
aU:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(w == 4) != 0 {
		goto aV
	}
aW:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(w == 5) != 0 {
		goto aX
	}
	lg = dx
aY:
	um = m.G1
	if um == 0 {
		goto aZ
	}
	lj = lg
	lk = cj
a0:
	un = m.G1
	if un == 0 {
		goto a1
	}
	lm = lj
	bI = aj
	a6 = aF
a2:
	bk = lm
	ln = lk
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uq = m.G1
	if uq == 0 {
		goto a4
	}
	dE = ln
a5:
	us = m.G1
	if a6 != 0 {
		goto a6
	}
	lp = 1
a7:
	if lp != 0 {
		goto a8
	}
	g2 = dE
a9:
	uw = m.G1
	if uw == 0 {
		goto ba
	}
	ls = bk
	lt = g2
bb:
	bl = ls
	lu = lt
bc:
	ux = m.G1
	if ux == 0 {
		goto bd
	}
	Z = lu
	cl = L
be:
	uy = m.G1
	if uy == 0 {
		goto bf
	}
	g3 = bH
	cm = bI
bg:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(w == 7) != 0 {
		goto bh
	}
	lx = g3
bi:
	uD = m.G1
	if uD == 0 {
		goto bj
	}
	lA = lx
	lB = cl
bk:
	dH = lA
	bJ = cm
	g4 = lB
t:
	uF = m.G1
	if uF == 0 {
		goto bl
	}
	dI = dH
	cn = g4
bm:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(w == 8) != 0 {
		goto bn
	}
bo:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(w == 9) != 0 {
		goto bp
	}
	ha = dI
bq:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(w == 10) != 0 {
		goto br
	}
	lO = ha
bs:
	hb = bl
	bm = Z
	lP = lO
	lQ = bJ
	cq = a6
	cr = Y
	bK = cn
bt:
	vn = m.G1
	if vn == 0 {
		goto bu
	}
	bn = ak
	bL = lP
	bM = lQ
bv:
	vs = m.G1
	if vs == 0 {
		goto bw
	}
	dK = hb
bx:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(w == 11) != 0 {
		goto by
	}
bz:
	vv = m.G1
	if vv == 0 {
		goto bA
	}
	dL = dK
bB:
	vw = m.G1
	if G != 0 {
		goto bC
	}
	lT = 1
bD:
	if lT != 0 {
		goto bE
	}
	l7 = bm
	cs = G
	dN = bM
bF:
	v4 = m.G1
	if v4 == 0 {
		goto bG
	}
	dO = dL
	aa = l7
	aq = bn
	E = bL
	aH = cs
	aS = dN
	F = cq
	D = cr
	C = bK
h:
	v6 = m.G1
	if v6 == 0 {
		goto bH
	}
	dP = dO
bI:
	v8 = m.G1
	if v8 == 0 {
		goto bJ
	}
	ct = dP
bK:
	v9 = m.G1
	if ct != 0 {
		goto bL
	}
	mb = 1
bM:
	if mb != 0 {
		goto bN
	}
	mc = ct
bO:
	we = m.G1
	if we == 0 {
		goto bP
	}
	dQ = mc
	cu = aH
	aI = aS
bQ:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(w == 14) != 0 {
		goto bR
	}
	al = dQ
bS:
	wP = m.G1
	if base.B2i32(wP == 0)|base.B2i32(w == 15) != 0 {
		goto bT
	}
	mm = aa
bU:
	wS = m.G1
	if wS == 0 {
		goto bV
	}
	bN = mm
	bO = aq
bW:
	wV = m.G1
	if base.B2i32(wV == 0)|base.B2i32(w == 16) != 0 {
		goto bX
	}
	bo = cu
bY:
	xt = m.G1
	if base.B2i32(xt == 0)|base.B2i32(w == 17) != 0 {
		goto bZ
	}
b0:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(w == 18) != 0 {
		goto b1
	}
	hs = bN
b2:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(w == 19) != 0 {
		goto b3
	}
b4:
	ht = al
	dZ = hs
	d0 = bO
	am = bo
	aT = aI
u:
	xA = m.G1
	if xA == 0 {
		goto b5
	}
	a7 = ht
b6:
	xC = m.G1
	if base.B2i32(xC == 0)|base.B2i32(w == 20) != 0 {
		goto b7
	}
	bP = dZ
b8:
	xF = m.G1
	if xF == 0 {
		goto b9
	}
	cv = d0
ca:
	xH = m.G1
	if cv != 0 {
		goto cb
	}
	mw = 1
cc:
	if mw != 0 {
		goto cd
	}
	cx = bP
	d3 = cv
ce:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(w == 23) != 0 {
		goto cf
	}
	hz = a7
cg:
	yt = m.G1
	if am != 0 {
		goto ch
	}
	mM = 1
ci:
	if mM != 0 {
		goto cj
	}
	bQ = am
ck:
	y0 = m.G1
	if y0 == 0 {
		goto cl
	}
	d6 = hz
	hG = cx
	aU = d3
	bR = bQ
	d7 = aT
cm:
	y3 = m.G1
	if base.B2i32(y3 == 0)|base.B2i32(w == 25) != 0 {
		goto cn
	}
	d8 = hG
co:
	y6 = m.G1
	if y6 == 0 {
		goto cp
	}
	d9 = d6
	hH = d8
cq:
	y9 = m.G1
	if base.B2i32(y9 == 0)|base.B2i32(w == 26) != 0 {
		goto cr
	}
	m4 = bR
cs:
	hL = d9
	hM = hH
	H = m4
ct:
	zH = m.G1
	if zH == 0 {
		goto cu
	}
	U = d7
cv:
	zJ = m.G1
	if base.B2i32(zJ == 0)|base.B2i32(w == 27) != 0 {
		goto cw
	}
	aV = hL
cx:
	zM = m.G1
	if zM == 0 {
		goto cy
	}
	ee = hM
cz:
	zO = m.G1
	if zO == 0 {
		goto cA
	}
	cA = ee
cB:
	zR = m.G1
	if cA != 0 {
		goto cC
	}
	m6 = 1
cD:
	if m6 != 0 {
		goto cE
	}
	ek = cA
cF:
	Az = m.G1
	if Az == 0 {
		goto cG
	}
	nn = ek
cH:
	cB = nn
v:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(w == 29) != 0 {
		goto cI
	}
	cE = aV
cJ:
	Bo = m.G1
	if Bo == 0 {
		goto cK
	}
cL:
	Bp = m.G1
	if base.B2i32(Bp == 0)|base.B2i32(w == 30) != 0 {
		goto cM
	}
	nL = cB
cN:
	X = cE
	h4 = nL
cO:
	BZ = m.G1
	if base.B2i32(BZ == 0)|base.B2i32(w == 31) != 0 {
		goto cP
	}
	aY = h4
cQ:
	CE = m.G1
	CF = m.G1
	if CF != 0 {
		goto cR
	}
	cI = base.B2i32(D == B)
cS:
	if cI != 0 {
		goto cT
	}
	nZ = 1
cU:
	if nZ == 0 {
		bW = X
		is = cI
		it = U
		bs = B
		goto w
	}
	CG = m.G1
	if base.B2i32(CG == 0)|base.B2i32(w == 32) != 0 {
		goto cV
	}
	eD = cI
cW:
	Dh = m.G1
	if Dh == 0 {
		goto cX
	}
	ik = eD
cY:
	Di = m.G1
	if base.B2i32(Di == 0)|base.B2i32(w == 33) != 0 {
		goto cZ
	}
	bq = B
c0:
	Dl = m.G1
	if Dl == 0 {
		goto c1
	}
	cK = ik
c2:
	Dn = m.G1
	if cK != 0 {
		goto c3
	}
	n6 = 1
c4:
	if n6 != 0 {
		goto c5
	}
	oc = cK
	eG = U
	br = bq
c6:
	Dz = m.G1
	if Dz == 0 {
		goto c7
	}
	im = oc
c8:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(w == 36) != 0 {
		goto c9
	}
	ir = X
da:
	D4 = m.G1
	if D4 == 0 {
		goto db
	}
dc:
	bW = ir
	is = im
	it = eG
	bs = br
w:
	D5 = m.G1
	if D5 == 0 {
		goto dd
	}
	aZ = bW
	eJ = aY
	iv = is
	bX = it
de:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(w == 37) != 0 {
		goto df
	}
	ol = eJ
dg:
	Ec = m.G1
	if Ec == 0 {
		goto dh
	}
	cM = ol
	ix = iv
di:
	Eg = m.G1
	if base.B2i32(Eg == 0)|base.B2i32(w == 38) != 0 {
		goto dj
	}
	iC = ix
dk:
	EQ = m.G1
	if H != 0 {
		goto dl
	}
	oy = 1
dm:
	if oy != 0 {
		goto dn
	}
	cP = H
do:
	Fn = m.G1
	if Fn == 0 {
		goto dp
	}
	oI = aZ
	oJ = cM
	oK = iC
	oL = D
dq:
	oM = oI
	bY = oJ
	ab = oK
	bZ = cP
	iI = bX
	a0 = oL
	bt = bs
dr:
	Fr = m.G1
	if Fr == 0 {
		goto ds
	}
	oP = oM
	oQ = F
dt:
	oR = oP
	iJ = E
	eN = iI
	a8 = oQ
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ft = m.G1
	if Ft == 0 {
		goto dv
	}
	iK = oR
dw:
	Fv = m.G1
	if Fv == 0 {
		goto dx
	}
	eQ = iK
dy:
	Fx = m.G1
	if x != 0 {
		goto dz
	}
	oU = 1
dA:
	if oU != 0 {
		goto dB
	}
	iM = eQ
dC:
	FB = m.G1
	if FB != 0 {
		goto dD
	}
	oW = iM + a8
dE:
	oX = iM
	eR = iJ
	eS = eN
	b0 = oW
dF:
	FC = m.G1
	if FC == 0 {
		goto dG
	}
	oZ = oX
dH:
	FD = m.G1
	if FD == 0 {
		goto dI
	}
	eT = oZ
	eU = bY
	eV = ab
	eW = eR
	eX = bZ
	cR = eS
	eY = b0
	eZ = a0
	e0 = bt
dJ:
	FE = m.G1
	if base.B2i32(FE == 0)|base.B2i32(w == 41) != 0 {
		goto dK
	}
	iN = eT
dL:
	FH = m.G1
	if base.B2i32(FH == 0)|base.B2i32(w == 42) != 0 {
		goto dM
	}
dN:
	FJ = m.G1
	if FJ == 0 {
		goto dO
	}
	e1 = iN
	iO = eU
	iP = eV
	iQ = eW
	iR = eX
	iS = cR
	iT = eY
	e2 = eZ
	iU = C
	e3 = e0
dP:
	FK = m.G1
	if FK == 0 {
		goto dQ
	}
	iV = iO
dR:
	FL = m.G1
	if base.B2i32(FL == 0)|base.B2i32(w == 43) != 0 {
		goto dS
	}
dT:
	Gn = m.G1
	if Gn == 0 {
		goto dU
	}
	i1 = e1
	i2 = iV
	i3 = iP
	i4 = iQ
	cS = iR
	cT = iS
	b1 = iT
	i5 = e2
	O = iU
	a1 = e3
dV:
	Go = m.G1
	if cS != 0 {
		goto dW
	}
	o4 = 1
dX:
	if o4 != 0 {
		goto dY
	}
	P = cS
dZ:
	GV = m.G1
	if GV == 0 {
		goto d0
	}
	au = i1
	fd = i2
	cU = i3
	fe = i4
	ff = cT
	fg = i5
	ac = A
d1:
	GZ = m.G1
	if GZ == 0 {
		goto d2
	}
	cV = fd
	jf = fe
d3:
	G4 = m.G1
	if base.B2i32(G4 == 0)|base.B2i32(w == 45) != 0 {
		goto d4
	}
	pg = jf
d5:
	G7 = m.G1
	if G7 == 0 {
		goto d6
	}
	ph = pg
	pi = fg
d7:
	a9 = cV
	fi = ph
	av = pi
x:
	Ha = m.G1
	if Ha == 0 {
		goto d8
	}
	fo = cU
	bu = fi
	fp = ff
	ju = b1
	bv = z
	bw = y
d9:
	Hg = m.G1
	if base.B2i32(Hg == 0)|base.B2i32(w == 46) != 0 {
		goto ea
	}
eb:
	Hi = m.G1
	if Hi == 0 {
		goto ec
	}
	bx = ju
ed:
	Hk = m.G1
	if base.B2i32(Hk == 0)|base.B2i32(w == 47) != 0 {
		goto ee
	}
	b2 = fp
ef:
	Hn = m.G1
	if Hn == 0 {
		goto eg
	}
	cW = fo
eh:
	Hp = m.G1
	if cW != 0 {
		goto ei
	}
	pv = 1
ej:
	if pv != 0 {
		goto ek
	}
	jw = cW
	fs = b2
el:
	HB = m.G1
	if HB != 0 {
		goto em
	}
	jx = av + ac
en:
	HC = m.G1
	if base.B2i32(HC == 0)|base.B2i32(w == 50) != 0 {
		goto eo
	}
	pL = jw
ep:
	ar = au
	aJ = a9
	c0 = pL
	by = bu
	J = P
	b3 = fs
	aw = jx
	ax = av
	aK = O
	aL = a1
	aM = ac
	aN = bv
	aO = bw
d:
	Ic = m.G1
	if Ic != 0 {
		goto eq
	}
	jC = base.B2i32(uint32(aw) <= uint32(ax))
er:
	Id = m.G1
	if Id == 0 {
		goto es
	}
	bz = jC
	jD = b3
et:
	If = m.G1
	if base.B2i32(If == 0)|base.B2i32(w == 51) != 0 {
		goto eu
	}
ev:
	Ih = m.G1
	if Ih == 0 {
		goto ew
	}
	fv = by
	c1 = jD
ex:
	Ii = m.G1
	if Ii == 0 {
		goto ey
	}
	fx = aJ
	jE = fv
ez:
	Ik = m.G1
	if base.B2i32(Ik == 0)|base.B2i32(w == 52) != 0 {
		goto eA
	}
	pQ = jE
eB:
	In = m.G1
	if In == 0 {
		goto eC
	}
	pU = pQ
	pV = aw
	pW = ax
eD:
	pX = fx
	pY = pU
	jG = pV
	pZ = pW
eE:
	Iq = m.G1
	if Iq == 0 {
		goto eF
	}
eG:
	b4 = pX
	p0 = bz
	jH = pY
	p1 = c1
	b5 = jG
	b6 = pZ
eH:
	Is = m.G1
	if Is == 0 {
		goto eI
	}
	c2 = p0
	a2 = p1
eJ:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(w == 53) != 0 {
		goto eK
	}
eL:
	Iv = m.G1
	if Iv != 0 {
		goto eM
	}
	fy = base.B2i32(uint32(a2) < uint32(b4))
eN:
	Iw = m.G1
	if Iw == 0 {
		goto eO
	}
	fA = b4
	jI = fy
eP:
	Iy = m.G1
	if base.B2i32(Iy == 0)|base.B2i32(w == 54) != 0 {
		goto eQ
	}
	p4 = jI
eR:
	IB = m.G1
	if IB == 0 {
		goto eS
	}
	p8 = p4
	p9 = b5
	qa = b6
eT:
	jK = fA
	jL = p8
	fB = p9
	fC = qa
eU:
	IE = m.G1
	if IE == 0 {
		goto eV
	}
	fD = c2
eW:
	IG = m.G1
	if IG == 0 {
		goto eX
	}
	qb = fD
	qc = aK
	qd = aN
eY:
	fE = ar
	Q = jK
	ay = qb
	fF = jL
	R = J
	qe = a2
	K = fB
	N = fC
	a3 = w
	I = qc
	a4 = c
	az = aL
	aA = v
	ba = aM
	aB = qd
	aC = x
	ad = aO
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IH = m.G1
	if IH == 0 {
		goto e0
	}
	c3 = fE
	ae = qe
e1:
	IJ = m.G1
	if IJ == 0 {
		goto e2
	}
	c4 = c3
	c5 = fF
e3:
	IM = m.G1
	if IM == 0 {
		goto e4
	}
	fH = c4
	fI = c5
	b8 = ba
e5:
	IN = m.G1
	if IN|fH == 0 {
		goto e6
	}
	IT = m.G1
	if base.B2i32(IT == 0)|base.B2i32(a3 == 55) != 0 {
		goto e7
	}
	qG = fH
e8:
	bD = qG
	qH = ay
	fR = fI
	fS = ae
e9:
	JB = m.G1
	if JB == 0 {
		goto fa
	}
	c8 = bD
	c9 = qH
	da = fR
	db = fS
i:
	JC = m.G1
	if JC == 0 {
		goto fb
	}
	qJ = c8
	qK = c9
	jW = da
	fT = db
	jX = b8
fc:
	JE = m.G1
	if JE == 0 {
		goto fd
	}
	qM = qJ
	bc = qK
	fU = jW
	bd = fT
	jY = jX
fe:
	JF = m.G1
	if JF != 0 {
		goto ff
	}
	fV = base.B2i32(uint32(bd) <= uint32(bc))
fg:
	JG = m.G1
	if JG == 0 {
		goto fh
	}
	dc = fV
	dd = jY
fi:
	JH = m.G1
	if base.B2i32(JH == 0)|base.B2i32(a3 == 56) != 0 {
		goto fj
	}
fk:
	JJ = m.G1
	if JJ == 0 {
		goto fl
	}
	de = dc
	cb = fU
	fW = ad
fm:
	JK = m.G1
	if JK == 0 {
		goto fn
	}
	fY = Q
	jZ = K
fo:
	JM = m.G1
	if base.B2i32(JM == 0)|base.B2i32(a3 == 57) != 0 {
		goto fp
	}
	qR = de
fq:
	JP = m.G1
	if JP == 0 {
		goto fr
	}
	qS = qR
	qT = jZ
fs:
	fZ = qS
	qU = fY
	j1 = qT
ft:
	JS = m.G1
	if JS == 0 {
		goto fu
	}
	q0 = bc
	q1 = j1
	q2 = N
	q3 = I
	q4 = dd
fv:
	q5 = fZ
	j2 = qU
	q6 = q0
	j3 = cb
	j4 = q1
	j5 = q2
	j6 = q3
	j7 = q4
	j8 = fW
fw:
	JU = m.G1
	if JU == 0 {
		goto fx
	}
	q8 = q5
	f0 = j2
	f1 = q6
	f2 = j3
	cc = bd
	f3 = j4
	f4 = j5
	f5 = j6
	f6 = j7
	f7 = j8
fy:
	JV = m.G1
	if JV != 0 {
		goto fz
	}
	f8 = 1
fA:
	JW = m.G1
	if aC != 0 {
		goto fB
	}
	q9 = 1
fC:
	if q9 != 0 {
		goto fD
	}
	j9 = f8
fE:
	J0 = m.G1
	if J0 == 0 {
		goto fF
	}
	f9 = j9
	ga = f0
	gb = f1
	gc = f2
	gd = cc
	ge = f3
	gf = f4
	gg = f5
	cd = f6
	gh = f7
j:
	J1 = m.G1
	if J1 == 0 {
		goto fG
	}
	rb = f9
	rc = gb
fH:
	V = rb
	af = ga
	S = rc
	be = gc
	aD = gd
	ag = ge
	ah = gf
	aP = gg
	an = cd
	ao = gh
b:
	J2 = m.G1
	if J2 == 0 {
		goto fI
	}
	re = be
fJ:
	J3 = m.G1
	if J3 == 0 {
		goto fK
	}
	ka = re
	ce = aP
	bE = aA
fL:
	J4 = m.G1
	if base.B2i32(J4 == 0)|base.B2i32(a3 == 59) != 0 {
		goto fM
	}
fN:
	J6 = m.G1
	if J6 == 0 {
		goto fO
	}
	df = V
	dg = ka
	bF = aD
fP:
	J7 = m.G1
	if J7 == 0 {
		goto fQ
	}
	gi = af
fR:
	J8 = m.G1
	if base.B2i32(J8 == 0)|base.B2i32(a3 == 60) != 0 {
		goto fS
	}
	rk = df
fT:
	Kb = m.G1
	if Kb == 0 {
		goto fU
	}
	ro = rk
	rp = ag
	rq = ah
fV:
	rr = ro
	rs = gi
	kd = rp
	gj = rq
fW:
	Ke = m.G1
	if Ke == 0 {
		goto fX
	}
	gk = rr
	kf = rs
	kg = kd
fY:
	Kf = m.G1
	if base.B2i32(Kf == 0)|base.B2i32(a3 == 61) != 0 {
		goto fZ
	}
f0:
	kh = gk
	ki = kf
	gl = S
	gm = dg
	a5 = R
	gn = bF
	bf = kg
	bg = gj
	gp = a3
	gq = ce
	cf = a4
	gr = az
	gs = bE
	gt = an
	gu = aB
	gv = aC
	gw = ao
y:
	Kh = m.G1
	if Kh == 0 {
		goto f1
	}
	gz = kh
	kk = ki
f2:
	Kk = m.G1
	if base.B2i32(Kk == 0)|base.B2i32(gp == 62) != 0 {
		goto f3
	}
f4:
	Km = m.G1
	if Km == 0 {
		goto f5
	}
	kl = gz
f6:
	Ko = m.G1
	if base.B2i32(Ko == 0)|base.B2i32(gp == 63) != 0 {
		goto f7
	}
f8:
	Kr = m.G1
	if Kr == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + -64
	rz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(rz)))
	rA = *(*int32)(unsafe.Add(a, uint32(T)))
	rB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	rC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	rD = *(*int32)(unsafe.Add(a, uint32(T)+16))
	rE = *(*int32)(unsafe.Add(a, uint32(T)+20))
	rF = *(*int32)(unsafe.Add(a, uint32(T)+24))
	rG = *(*int32)(unsafe.Add(a, uint32(T)+28))
	rH = *(*int32)(unsafe.Add(a, uint32(T)+32))
	rI = *(*int32)(unsafe.Add(a, uint32(T)+36))
	rJ = *(*int32)(unsafe.Add(a, uint32(T)+40))
	rK = *(*int32)(unsafe.Add(a, uint32(T)+44))
	rL = *(*int32)(unsafe.Add(a, uint32(T)+48))
	rM = *(*int32)(unsafe.Add(a, uint32(T)+52))
	rN = *(*int32)(unsafe.Add(a, uint32(T)+56))
	rO = *(*int32)(unsafe.Add(a, uint32(T)+60))
	rP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gA = rA
	ai = rP
	aE = rB
	aQ = rC
	as = rD
	gB = rE
	gC = rF
	km = rG
	gD = rH
	kn = rI
	dh = rJ
	di = rK
	A = rL
	gE = rM
	cg = rN
	y = rO
	goto ak
a:
	Kt = m.G2
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)))
	*(*int32)(unsafe.Add(a, uint32(Ku))) = u
	Kv = m.G2
	Kw = m.G2
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(Kv))) = Kx + 4
	Ky = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = t
	Kz = m.G2
	KA = m.G2
	KB = *(*int32)(unsafe.Add(a, uint32(KA)))
	*(*int32)(unsafe.Add(a, uint32(Kz))) = KB - -64
	m.StepsLeft = b
	return 0
al:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 4
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	w = rW
	goto am
an:
	rY = m.G0
	dj = rY - 32
	m.G0 = dj
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = gA
	ko = 0
	kp = *(*int32)(unsafe.Add(a, _consts[22]))
	if kp < ko {
		gF = ko
		goto z
	}
	kq = kp & 16777215
	rZ = *(*int32)(unsafe.Add(a, _consts[20]))
	if rZ <= kq {
		gF = 0
		goto z
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(kq<<4)+uint32(_consts[21])))
	gF = r0
z:
	dk = dj + 20
	aR = gF
	c = dj
	goto ao
ap:
	gG = 0
	r2 = m.G1
	if r2 == 2 {
		goto ga
	}
	dl = dk
	ks = gG
	kt = gG
gb:
	sa = m.G1
	if sa == 2 {
		goto gc
	}
	ku = gG
gd:
	sh = m.G1
	if sh == 0 {
		goto ge
	}
	dm = ks
	bh = kt
gf:
	si = m.G1
	if si == 0 {
		goto gg
	}
	gK = dm
gh:
	sj = m.G1
	kx = 0
	if base.B2i32(sj == kx)|base.B2i32(ku == kx) != 0 {
		goto gi
	}
	dn = bh
gj:
	sm = m.G1
	if sm == 0 {
		goto gk
	}
	ky = gK
gl:
	kz = ky
	kA = dn
gm:
	so = m.G1
	if so == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	sz = m.G1
	if sz == 1 {
		d = dk
		e = ai
		f = aE
		g = aQ
		h = as
		i = gB
		j = gC
		k = aR
		l = gD
		n = c
		o = dh
		p = di
		q = A
		r = gE
		s = cg
		t = y
		u = 0
		goto a
	}
	L = kD
	goto aq
ga:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 12
	r6 = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	r8 = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	dl = r7
	ks = r9
	kt = r8
	goto gb
gp:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = 0
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 4
	sv = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = dl
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(gL)+8)) = gK
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 12
	kD = 0
	goto A
gc:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 4
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	ku = sg
	goto gd
ge:
	kv = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = base.B2i32(kv == 0)
	bh = kv
	goto gf
gg:
	if dm != 0 {
		gJ = dm
		goto B
	}
	kw = bh & 3
	if kw != 0 {
		gJ = kw
		goto B
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gI&31 == 5 {
		kz = gI
		kA = bh
		goto gm
	}
	gJ = gI
B:
	gK = gJ
	goto gh
gi:
	m.StepsLeft = b - 1
	sk = Fn4447(m, bh, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		goto gp
	}
	dn = sk
	goto gj
gk:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn
	sn = *(*int32)(unsafe.Add(a, uint32(dn)))
	ky = sn
	goto gl
gn:
	kB = kA + 16
	if kz&8192 != 0 {
		goto gq
	}
	kC = kB
gr:
	kD = kC
	goto A
gq:
	sp = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = sp
	goto gr
ar:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sB = *(*int32)(unsafe.Add(a, uint32(gM+12)))
	sC = *(*int32)(unsafe.Add(a, uint32(gM)))
	kE = 127
	kF = int32(uint32(sC)>>22) & kE
	do = gM
	aj = sB
	dp = kF
	z = base.B2i32(kF != kE)
	goto as
at:
	kG = sD
	goto au
av:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(w == 1) != 0 {
		goto gs
	}
	kI = dp
gt:
	bG = kI
	goto aw
gs:
	m.StepsLeft = b - 1
	sF = Fn1919(m, do)
	a = m.M
	b = m.StepsLeft
	kH = 1
	sG = m.G1
	if sG == kH {
		d = do
		e = ai
		f = aE
		g = aQ
		h = as
		i = aj
		j = dp
		k = aR
		l = L
		n = c
		o = dh
		p = di
		q = A
		r = z
		s = cg
		t = y
		u = kH
		goto a
	}
	kI = sF
	goto gt
ax:
	kJ = 0
	if bG < kJ {
		ch = kJ
		goto C
	}
	kK = bG & 16777215
	sI = *(*int32)(unsafe.Add(a, _consts[20]))
	if sI <= kK {
		ch = 0
		goto C
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(kK<<4)+uint32(_consts[21])))
	ch = sJ
C:
	if ch == 0 {
		goto gu
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ch+68)))
	kL = sK & 16777215
gv:
	dq = base.B2i32(uint32(kL) <= 2)
	B = ch
	v = aj + L
	goto ay
gu:
	kL = 0
	goto gv
az:
	kM = 0
	if dq == kM {
		ci = dq
		gO = bG
		x = kM
		goto s
	}
	kN = ai & -3
	if kN == 0 {
		ci = kN
		gO = bG
		x = 1
		goto s
	}
	sM = *(*int32)(unsafe.Add(a, uint32(ai)))
	kO = 127
	kP = int32(uint32(sM)>>22) & kO
	dr = kP
	ds = base.B2i32(kP != kO)
	goto aA
aB:
	kQ = sN
	goto aC
aD:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(w == 2) != 0 {
		goto gw
	}
	kR = dr
gx:
	dt = kR
	goto aE
gw:
	m.StepsLeft = b - 1
	sP = Fn1919(m, ai)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		d = dr
		e = ai
		f = aE
		g = aQ
		h = as
		i = aj
		j = ds
		k = aR
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = cg
		t = y
		u = 2
		goto a
	}
	kR = sP
	goto gx
aF:
	kU = dt
	kV = cg
	goto aI
aG:
	gN = 0
	goto aH
aJ:
	aF = gO
	goto aK
aL:
	if aF != 0 {
		dO = ci
		aa = ai
		aq = aE
		E = aQ
		aH = as
		aS = aj
		F = aF
		D = aR
		C = L
		goto h
	}
	if aE != 0 {
		dO = ci
		aa = ai
		aq = aE
		E = aQ
		aH = as
		aS = aj
		F = aF
		D = aR
		C = L
		goto h
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	kX = base.B2i32(kW != 126)
	if kW != 126 {
		dO = kX
		aa = ai
		aq = aE
		E = aQ
		aH = as
		aS = aj
		F = aF
		D = aR
		C = L
		goto h
	}
	gP = kX
	goto aM
aN:
	kY = sX
	goto aO
aP:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(w == 3) != 0 {
		goto gy
	}
	k4 = as
gz:
	G = k4
	goto aQ
gy:
	gQ = 0
	sZ = m.G1
	if sZ == 2 {
		goto gA
	}
	dv = gQ
	gS = 1
	kZ = gQ
gB:
	s7 = m.G1
	if s7 == 2 {
		goto gC
	}
	k0 = gQ
gD:
	te = m.G1
	if te == 0 {
		goto gE
	}
	gT = kZ
gF:
	tg = m.G1
	k1 = 0
	if base.B2i32(tg == k1)|base.B2i32(k0 == k1) != 0 {
		goto gG
	}
	k2 = dv
gH:
	tj = m.G1
	if tj == 0 {
		goto gI
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	tt = m.G1
	if tt == 1 {
		d = gP
		e = ai
		f = aE
		g = aQ
		h = as
		i = aj
		j = aF
		k = aR
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 3
		goto a
	}
	k4 = k3
	goto gz
gA:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 12
	s3 = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(s3)))
	s4 = *(*int32)(unsafe.Add(a, uint32(gR)))
	s5 = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	dv = s4
	gS = s5
	kZ = s6
	goto gB
gJ:
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = 0
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 4
	tp = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = dv
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(gU)+8)) = gT
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 12
	k3 = 0
	goto D
gC:
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta - 4
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	k0 = td
	goto gD
gE:
	tf = *(*int32)(unsafe.Add(a, _consts[11]))
	gT = tf
	goto gF
gG:
	m.StepsLeft = b - 1
	th = Fn5906(m, gT, dv, gS, 2)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		goto gJ
	}
	k2 = th
	goto gH
gI:
	k3 = k2
	goto D
aR:
	gV = G + 16
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if tv&32 != 0 {
		goto gK
	}
	k5 = gV
gL:
	k6 = 1
	dw = base.B2i32(aj == k6)
	ak = gV
	bH = k5
	Y = L + k6
	goto aS
gK:
	tw = *(*int32)(unsafe.Add(a, uint32(gV)))
	k5 = tw
	goto gL
aT:
	if dw == 0 {
		goto gM
	}
	k9 = dw
gN:
	dx = k9
	cj = 0
	goto aU
gM:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	k8 = base.B2i32(k7 != 47)
	if k7 != 47 {
		lj = k8
		lk = ai
		goto a0
	}
	k9 = k8
	goto gN
aV:
	m.StepsLeft = b - 1
	Fn5915(m, G, 0)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		d = dx
		e = cj
		f = ak
		g = bH
		h = G
		i = aj
		j = aF
		k = Y
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 4
		goto a
	}
	goto aW
aX:
	gW = 0
	tB = m.G1
	if tB == 2 {
		goto gO
	}
	aG = G
	gY = gW
	gZ = gW
gP:
	tJ = m.G1
	if tJ == 2 {
		goto gQ
	}
	ck = gW
gR:
	tQ = m.G1
	la = 0
	if base.B2i32(tQ == la)|base.B2i32(ck == la) != 0 {
		goto gS
	}
	bi = gZ
gT:
	tT = m.G1
	if tT != 0 {
		goto gU
	}
	dy = base.B2i32(bi == 0)
gV:
	tU = m.G1
	if tU == 0 {
		goto gW
	}
	bj = dy
gX:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(ck == 1) != 0 {
		goto gY
	}
gZ:
	tZ = m.G1
	if tZ == 0 {
		goto g0
	}
	dz = bj
g1:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(ck == 2) != 0 {
		goto g2
	}
g3:
	t6 = m.G1
	if t6 == 0 {
		goto g4
	}
	le = dz
g5:
	t7 = m.G1
	if t7 == 0 {
		goto g6
	}
	g0 = aG
g7:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(ck == 3) != 0 {
		goto g8
	}
g9:
	ub = m.G1
	if ub == 0 {
		goto ha
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ul = m.G1
	if ul == 1 {
		d = dx
		e = cj
		f = ak
		g = bH
		h = G
		i = aj
		j = aF
		k = Y
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 5
		goto a
	}
	lg = lf
	goto aY
gO:
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE - 12
	tF = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(tF)))
	tG = *(*int32)(unsafe.Add(a, uint32(gX)))
	tH = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	aG = tG
	gY = tH
	gZ = tI
	goto gP
e:
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = dD
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug + 4
	uh = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = dA
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(g1)+8)) = dC
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + 12
	lf = 0
	goto E
gQ:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	ck = tP
	goto gR
gS:
	m.StepsLeft = b - 1
	tR = Fn8097(m, 16904049)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		dA = aG
		dB = gY
		dC = gZ
		dD = 0
		goto e
	}
	bi = tR
	goto gT
gU:
	dy = gY
	goto gV
gW:
	if dy != 0 {
		le = dy
		goto g5
	}
	m.StepsLeft = b - 1
	tV = Fn8202(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = tV
	goto gX
gY:
	m.StepsLeft = b - 1
	tX = Fn5882(m, aG, bj)
	a = m.M
	b = m.StepsLeft
	lb = 1
	tY = m.G1
	if tY == lb {
		dA = aG
		dB = bj
		dC = bi
		dD = lb
		goto e
	}
	goto gZ
g0:
	lc = aG + 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if t0&32 != 0 {
		goto hb
	}
	ld = lc
hc:
	if bj == 0 {
		goto F
	}
	if bj == 0 {
		goto F
	}
	base.MemoryCopy(m, ld, bi, bj)
F:
	t2 = *(*int32)(unsafe.Add(a, _consts[22]))
	dz = t2
	goto g1
hb:
	t1 = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = t1
	goto hc
g2:
	m.StepsLeft = b - 1
	t4 = Fn1948(m, aG, dz)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		dA = aG
		dB = dz
		dC = bi
		dD = 2
		goto e
	}
	goto g3
g4:
	lf = aG
	goto E
g6:
	t8 = *(*int32)(unsafe.Add(a, _consts[23]))
	g0 = t8
	goto g7
g8:
	m.StepsLeft = b - 1
	Fn2345(m, g0, 16943075, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		dA = g0
		dB = le
		dC = bi
		dD = 3
		goto e
	}
	goto g9
ha:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	lh = L + 2
	if uint32(Y) < uint32(v) {
		goto hd
	}
	li = Y
he:
	hb = li
	bm = cj
	lP = lh
	lQ = aj
	cq = aF
	cr = 0
	bK = L
	goto bt
hd:
	li = lh
	goto he
a1:
	uo = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if B == 0 {
		goto hf
	}
	up = *(*int32)(unsafe.Add(a, uint32(B+68)))
	ll = up & 16777215
hg:
	lm = L
	bI = uo
	a6 = base.B2i32(uint32(ll) < 3)
	goto a2
hf:
	ll = 0
	goto hg
a4:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	ur = base.B2i32(lo == 47)
	if lo == 47 {
		bl = bk
		lu = ur
		goto bc
	}
	dE = 1
	goto a5
a6:
	lp = us
	goto a7
a8:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(w == 6) != 0 {
		goto hh
	}
	lq = dE
hi:
	g2 = lq
	goto a9
hh:
	m.StepsLeft = b - 1
	uu = Fn1959(m, bk, v, B)
	a = m.M
	b = m.StepsLeft
	uv = m.G1
	if uv == 1 {
		d = bk
		e = dE
		f = ak
		g = bH
		h = G
		i = bI
		j = a6
		k = Y
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 6
		goto a
	}
	lq = uu
	goto hi
ba:
	dF = bk + g2
	lr = base.B2i32(uint32(dF) < uint32(v))
	if uint32(dF) < uint32(v) {
		bk = dF
		ln = lr
		goto a3
	}
	ls = dF
	lt = lr
	goto bb
bd:
	lv = bl - Y
	Z = lv
	cl = base.B2i32(uint32(lv) < uint32(bI))
	goto be
bf:
	if cl != 0 {
		dH = bH
		bJ = bI
		g4 = cl
		goto t
	}
	lw = bI
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = lw << 1
	uz = base.B2i32(uint32(dG) <= uint32(Z))
	if uint32(dG) <= uint32(Z) {
		lw = dG
		goto hj
	}
	g3 = uz
	cm = dG
	goto bg
bh:
	m.StepsLeft = b - 1
	uB = Fn5882(m, G, cm)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		d = bl
		e = Z
		f = ak
		g = g3
		h = G
		i = cm
		j = a6
		k = Y
		l = cl
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 7
		goto a
	}
	lx = uB
	goto bi
bj:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	lz = base.B2i32(ly&32 == 0)
	if ly&32 == 0 {
		dH = ak
		bJ = cm
		g4 = lz
		goto t
	}
	uE = *(*int32)(unsafe.Add(a, uint32(ak)))
	lA = uE
	lB = lz
	goto bk
bl:
	uG = base.B2i32(Z == 0)
	if Z == 0 {
		g5 = uG
		goto G
	}
	lC = base.B2i32(Z == 0)
	if Z == 0 {
		g5 = lC
		goto G
	}
	base.MemoryCopy(m, dH, Y, Z)
	g5 = lC
G:
	uH = *(*int32)(unsafe.Add(a, uint32(G)))
	lD = uH & -3145729
	*(*int32)(unsafe.Add(a, uint32(G))) = lD
	dI = lD
	cn = g5
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5915(m, G, Z)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		d = bl
		e = Z
		f = ak
		g = dI
		h = G
		i = bJ
		j = a6
		k = Y
		l = cn
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 8
		goto a
	}
	goto bo
bp:
	uL = m.G1
	if uL == 2 {
		goto hk
	}
	co = G
	cp = B
hl:
	uS = m.G1
	if uS == 2 {
		goto hm
	}
	g6 = 0
hn:
	uZ = m.G1
	if cp != 0 {
		goto ho
	}
	lF = 1
hp:
	if lF != 0 {
		goto hq
	}
	dJ = co
hr:
	u4 = m.G1
	if u4 == 0 {
		goto hs
	}
	g8 = cp
ht:
	u6 = m.G1
	if base.B2i32(u6 == 0)|base.B2i32(g6 == 1) != 0 {
		goto hu
	}
	lJ = dJ
hv:
	u9 = m.G1
	if u9 == 0 {
		goto hw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	vj = m.G1
	if vj == 1 {
		d = bl
		e = Z
		f = ak
		g = dI
		h = G
		i = bJ
		j = a6
		k = Y
		l = cn
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 9
		goto a
	}
	ha = g9
	goto bq
hk:
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO - 8
	uP = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(uP)))
	uQ = *(*int32)(unsafe.Add(a, uint32(lE)))
	uR = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	co = uQ
	cp = uR
	goto hl
H:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = lM
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 4
	vf = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lK
	*(*int32)(unsafe.Add(a, uint32(lN)+4)) = lL
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 8
	g9 = 0
	goto k
hm:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 4
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	g6 = uY
	goto hn
ho:
	lF = uZ
	goto hp
hq:
	u0 = m.G1
	lG = 0
	if base.B2i32(u0 == lG)|base.B2i32(g6 == lG) != 0 {
		goto hx
	}
	g7 = co
hy:
	u3 = m.G1
	if u3 == 0 {
		goto hz
	}
	dJ = g7
	goto hr
hx:
	lH = 0
	m.StepsLeft = b - 1
	u1 = Fn1948(m, co, lH)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == 1 {
		lK = co
		lL = cp
		lM = lH
		goto H
	}
	g7 = u1
	goto hy
hz:
	g9 = g7
	goto k
hs:
	u5 = *(*int32)(unsafe.Add(a, uint32(cp+68)))
	g8 = u5 & 16777215
	goto ht
hu:
	m.StepsLeft = b - 1
	u7 = Fn1948(m, dJ, g8)
	a = m.M
	b = m.StepsLeft
	lI = 1
	u8 = m.G1
	if u8 == lI {
		lK = dJ
		lL = g8
		lM = lI
		goto H
	}
	lJ = u7
	goto hv
hw:
	g9 = lJ
	goto k
br:
	m.StepsLeft = b - 1
	vl = Fn2652(m, G, G)
	a = m.M
	b = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		d = bl
		e = Z
		f = ak
		g = ha
		h = G
		i = bJ
		j = a6
		k = Y
		l = cn
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 10
		goto a
	}
	lO = vl
	goto bs
bu:
	vo = *(*int32)(unsafe.Add(a, uint32(G)))
	hc = vo & 8192
	vp = base.B2i32(hc == 0)
	if hc == 0 {
		goto hA
	}
	vq = *(*int32)(unsafe.Add(a, uint32(ak)))
	lR = vq
hB:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	bn = base.B2i32(vr == 47)
	bL = vp
	bM = hc
	goto bv
hA:
	lR = ak
	goto hB
bw:
	if bn != 0 {
		dL = hb
		goto bB
	}
	lS = *(*int32)(unsafe.Add(a, _consts[23]))
	if bm != 0 {
		e1 = lS
		iO = bm
		iP = bn
		iQ = bL
		iR = G
		iS = bM
		iT = cq
		e2 = cr
		iU = bK
		e3 = B
		goto dP
	}
	dK = lS
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2345(m, dK, 16859445, 0)
	a = m.M
	b = m.StepsLeft
	vu = m.G1
	if vu == 1 {
		d = dK
		e = bm
		f = bn
		g = bL
		h = G
		i = bM
		j = cq
		k = cr
		l = bK
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 11
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	lT = vw
	goto bD
bE:
	vx = m.G1
	if base.B2i32(vx == 0)|base.B2i32(w == 12) != 0 {
		goto hC
	}
	hi = G
hD:
	v3 = m.G1
	if v3 != 0 {
		goto hE
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(hi)))
	l5 = lZ
	l6 = lZ & 8192
hF:
	l7 = l5
	cs = hi
	dN = l6
	goto bF
hC:
	hd = 0
	vy = m.G1
	if vy == 2 {
		goto hG
	}
	dM = hd
	hf = 1
	lU = hd
hH:
	vG = m.G1
	if vG == 2 {
		goto hI
	}
	lV = hd
hJ:
	vN = m.G1
	if vN == 0 {
		goto hK
	}
	hg = lU
hL:
	vP = m.G1
	lW = 0
	if base.B2i32(vP == lW)|base.B2i32(lV == lW) != 0 {
		goto hM
	}
	lX = dM
hN:
	vS = m.G1
	if vS == 0 {
		goto hO
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	v2 = m.G1
	if v2 == 1 {
		d = dL
		e = bm
		f = bn
		g = bL
		h = G
		i = bM
		j = cq
		k = cr
		l = bK
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 12
		goto a
	}
	hi = lY
	goto hD
hG:
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB - 12
	vC = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(vC)))
	vD = *(*int32)(unsafe.Add(a, uint32(he)))
	vE = *(*int32)(unsafe.Add(a, uint32(he)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(he)+8))
	dM = vD
	hf = vE
	lU = vF
	goto hH
hP:
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = 0
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX + 4
	vY = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = dM
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(hh)+8)) = hg
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 + 12
	lY = 0
	goto I
hI:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 4
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	lV = vM
	goto hJ
hK:
	vO = *(*int32)(unsafe.Add(a, _consts[11]))
	hg = vO
	goto hL
hM:
	m.StepsLeft = b - 1
	vQ = Fn5906(m, hg, dM, hf, 2)
	a = m.M
	b = m.StepsLeft
	vR = m.G1
	if vR == 1 {
		goto hP
	}
	lX = vQ
	goto hN
hO:
	lY = lX
	goto I
hE:
	l5 = bm
	l6 = bM
	goto hF
bG:
	l8 = cs + 16
	if dN != 0 {
		goto hQ
	}
	hj = l8
hR:
	l9 = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	ar = dL
	aJ = l9
	c0 = bn
	by = bL
	J = cs
	b3 = dN
	aw = hj + l9
	ax = hj
	aK = bK
	aL = B
	aM = A
	aN = z
	aO = y
	goto d
hQ:
	v5 = *(*int32)(unsafe.Add(a, uint32(l8)))
	hj = v5
	goto hR
bH:
	if aS != 0 {
		goto hS
	}
hT:
	dP = base.B2i32(aa == 2)
	goto bI
hS:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	v7 = base.B2i32(ma == 47)
	if ma == 47 {
		i1 = v7
		i2 = aa
		i3 = aq
		i4 = E
		cS = aH
		cT = aS
		b1 = F
		i5 = D
		O = C
		a1 = B
		goto dV
	}
	goto hT
bJ:
	if dP != 0 {
		d6 = dP
		hG = aa
		aU = aq
		bR = aH
		d7 = aS
		goto cm
	}
	ct = base.B2i32(aH == 0)
	goto bK
bL:
	mb = v9
	goto bM
bN:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(w == 13) != 0 {
		goto hU
	}
	hk = ct
hV:
	wd = m.G1
	if wd == 0 {
		ht = hk
		dZ = aa
		d0 = aq
		am = aH
		aT = aS
		goto u
	}
	mc = hk
	goto bO
hU:
	m.StepsLeft = b - 1
	wb = Fn2654(m, aa, 2, aq, E, aH)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		d = ct
		e = aa
		f = aq
		g = E
		h = aH
		i = aS
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 13
		goto a
	}
	hk = wb
	goto hV
bP:
	md = 12
	me = aa + md
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	wf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	wg = *(*int32)(unsafe.Add(a, uint32(wf+md)))
	dQ = mf + wg + 1
	cu = mf
	aI = me
	goto bQ
bR:
	dR = 0
	wi = m.G1
	if wi == 2 {
		goto hW
	}
	dT = dR
	hl = dQ
	mg = dR
	mh = dR
hX:
	wr = m.G1
	if wr == 2 {
		goto hY
	}
	mi = dR
hZ:
	wy = m.G1
	if wy == 0 {
		goto h0
	}
	hm = mg
	hn = mh
h1:
	wB = m.G1
	mj = 0
	if base.B2i32(wB == mj)|base.B2i32(mi == mj) != 0 {
		goto h2
	}
	mk = dT
h3:
	wE = m.G1
	if wE == 0 {
		goto h4
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	wO = m.G1
	if wO == 1 {
		d = dQ
		e = aa
		f = aq
		g = E
		h = cu
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 14
		goto a
	}
	al = ml
	goto bS
hW:
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl - 16
	wm = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(wm)))
	wn = *(*int32)(unsafe.Add(a, uint32(dS)))
	wo = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	wp = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = wn
	hl = wo
	mg = wq
	mh = wp
	goto hX
h5:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = 0
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dT
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = hl
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = hn
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = hm
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 16
	ml = 0
	goto J
hY:
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu - 4
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	mi = wx
	goto hZ
h0:
	wz = *(*int32)(unsafe.Add(a, _consts[15]))
	wA = *(*int32)(unsafe.Add(a, _consts[11]))
	hm = wA
	hn = wz
	goto h1
h2:
	m.StepsLeft = b - 1
	wC = Fn5881(m, hm, dT, hl, hn)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		goto h5
	}
	mk = wC
	goto h3
h4:
	ml = mk
	goto J
bT:
	m.StepsLeft = b - 1
	wQ = Fn2654(m, aa, 2, aq, E, al)
	a = m.M
	b = m.StepsLeft
	wR = m.G1
	if wR == 1 {
		d = al
		e = aa
		f = aq
		g = E
		h = cu
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 15
		goto a
	}
	mm = wQ
	goto bU
bV:
	ho = *(*int32)(unsafe.Add(a, uint32(al+12)))
	wT = *(*int32)(unsafe.Add(a, uint32(aI)))
	mn = base.B2i32(wT < ho)
	if mn != 0 {
		wU = *(*int32)(unsafe.Add(a, uint32(c)+20))
		mo = *(*int32)(unsafe.Add(a, uint32(wU+12)))
		bN = mo + ho + 1
		bO = mo
		goto bW
	}
	ht = al
	dZ = ho
	d0 = mn
	am = al
	aT = aI
	goto u
bX:
	dV = 0
	wW = m.G1
	if wW == 2 {
		goto h6
	}
	dX = dV
	hp = bN
	mp = dV
	mq = dV
h7:
	w5 = m.G1
	if w5 == 2 {
		goto h8
	}
	mr = dV
h9:
	xc = m.G1
	if xc == 0 {
		goto ia
	}
	hq = mp
	hr = mq
ib:
	xf = m.G1
	ms = 0
	if base.B2i32(xf == ms)|base.B2i32(mr == ms) != 0 {
		goto ic
	}
	mt = dX
id:
	xi = m.G1
	if xi == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	xs = m.G1
	if xs == 1 {
		d = al
		e = bN
		f = bO
		g = E
		h = cu
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 16
		goto a
	}
	bo = mu
	goto bY
h6:
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ - 16
	w0 = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(w0)))
	w1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	w2 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	w3 = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	w4 = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	dX = w1
	hp = w2
	mp = w4
	mq = w3
	goto h7
ig:
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = 0
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 4
	xo = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dX
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = hp
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = hq
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr + 16
	mu = 0
	goto K
h8:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 4
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	mr = xb
	goto h9
ia:
	xd = *(*int32)(unsafe.Add(a, _consts[15]))
	xe = *(*int32)(unsafe.Add(a, _consts[11]))
	hq = xe
	hr = xd
	goto ib
ic:
	m.StepsLeft = b - 1
	xg = Fn5881(m, hq, dX, hp, hr)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		goto ig
	}
	mt = xg
	goto id
ie:
	mu = mt
	goto K
bZ:
	m.StepsLeft = b - 1
	Fn5915(m, bo, 0)
	a = m.M
	b = m.StepsLeft
	xu = m.G1
	if xu == 1 {
		d = al
		e = bN
		f = bO
		g = E
		h = bo
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 17
		goto a
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	xw = Fn5987(m, bo, al)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		d = al
		e = bN
		f = bO
		g = E
		h = bo
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 18
		goto a
	}
	hs = xw
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5915(m, al, 0)
	a = m.M
	b = m.StepsLeft
	xz = m.G1
	if xz == 1 {
		d = al
		e = hs
		f = bO
		g = E
		h = bo
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 19
		goto a
	}
	goto b4
b5:
	xB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = xB
	goto b6
b7:
	m.StepsLeft = b - 1
	xD = Fn1951(m, am, a7)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		d = a7
		e = dZ
		f = d0
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 20
		goto a
	}
	bP = xD
	goto b8
b9:
	if bP == 0 {
		goto ih
	}
	xG = *(*int32)(unsafe.Add(a, uint32(bP+68)))
	mv = xG & 16777215
ii:
	cv = base.B2i32(mv != 2)
	goto ca
ih:
	mv = 0
	goto ii
cb:
	mw = xH
	goto cc
cd:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(w == 21) != 0 {
		goto ij
	}
	cw = bP
ik:
	xL = m.G1
	xM = m.G1
	if xM != 0 {
		goto il
	}
	d1 = base.B2i32(cw != 2)
im:
	if d1 != 0 {
		goto in
	}
	mx = 1
io:
	if mx != 0 {
		goto ip
	}
	d2 = cw
iq:
	xQ = m.G1
	if xQ != 0 {
		goto ir
	}
	mz = 0
	if d2 < mz {
		hu = mz
		goto L
	}
	mA = d2 & 16777215
	xR = *(*int32)(unsafe.Add(a, _consts[20]))
	if xR <= mA {
		hu = 0
		goto L
	}
	xS = *(*int32)(unsafe.Add(a, uint32(mA<<4)+uint32(_consts[21])))
	hu = xS
L:
	mB = hu
is:
	cx = mB
	d3 = d1
	goto ce
ij:
	m.StepsLeft = b - 1
	xJ = Fn1919(m, am)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		d = a7
		e = bP
		f = cv
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 21
		goto a
	}
	cw = xJ
	goto ik
il:
	d1 = cv
	goto im
in:
	mx = xL
	goto io
ip:
	xN = m.G1
	if base.B2i32(xN == 0)|base.B2i32(w == 22) != 0 {
		goto it
	}
	my = cw
iu:
	d2 = my
	goto iq
it:
	m.StepsLeft = b - 1
	xO = Fn1919(m, a7)
	a = m.M
	b = m.StepsLeft
	xP = m.G1
	if xP == 1 {
		d = a7
		e = cw
		f = d1
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 22
		goto a
	}
	my = xO
	goto iu
ir:
	mB = d2
	goto is
cf:
	xU = m.G1
	if xU == 2 {
		goto iv
	}
	cy = am
	cz = cx
iw:
	x1 = m.G1
	if x1 == 2 {
		goto ix
	}
	hv = 0
iy:
	x8 = m.G1
	if cz != 0 {
		goto iz
	}
	mD = 1
iA:
	if mD != 0 {
		goto iB
	}
	d4 = cy
iC:
	yd = m.G1
	if yd == 0 {
		goto iD
	}
	hx = cz
iE:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(hv == 1) != 0 {
		goto iF
	}
	mH = d4
iG:
	yi = m.G1
	if yi == 0 {
		goto iH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ys = m.G1
	if ys == 1 {
		d = a7
		e = cx
		f = d3
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 23
		goto a
	}
	hz = hy
	goto cg
iv:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 8
	xY = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(mC)))
	x0 = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	cy = xZ
	cz = x0
	goto iw
M:
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = mK
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 4
	yo = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mI
	*(*int32)(unsafe.Add(a, uint32(mL)+4)) = mJ
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + 8
	hy = 0
	goto l
ix:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 4
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	hv = x7
	goto iy
iz:
	mD = x8
	goto iA
iB:
	x9 = m.G1
	mE = 0
	if base.B2i32(x9 == mE)|base.B2i32(hv == mE) != 0 {
		goto iI
	}
	hw = cy
iJ:
	yc = m.G1
	if yc == 0 {
		goto iK
	}
	d4 = hw
	goto iC
iI:
	mF = 0
	m.StepsLeft = b - 1
	ya = Fn1948(m, cy, mF)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		mI = cy
		mJ = cz
		mK = mF
		goto M
	}
	hw = ya
	goto iJ
iK:
	hy = hw
	goto l
iD:
	ye = *(*int32)(unsafe.Add(a, uint32(cz+68)))
	hx = ye & 16777215
	goto iE
iF:
	m.StepsLeft = b - 1
	yg = Fn1948(m, d4, hx)
	a = m.M
	b = m.StepsLeft
	mG = 1
	yh = m.G1
	if yh == mG {
		mI = d4
		mJ = hx
		mK = mG
		goto M
	}
	mH = yg
	goto iG
iH:
	hy = mH
	goto l
ch:
	mM = yt
	goto ci
cj:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(w == 24) != 0 {
		goto iL
	}
	mS = am
iM:
	bQ = mS
	goto ck
iL:
	hA = 0
	yv = m.G1
	if yv == 2 {
		goto iN
	}
	d5 = hA
	hC = 1
	mN = hA
iO:
	yD = m.G1
	if yD == 2 {
		goto iP
	}
	mO = hA
iQ:
	yK = m.G1
	if yK == 0 {
		goto iR
	}
	hD = mN
iS:
	yM = m.G1
	mP = 0
	if base.B2i32(yM == mP)|base.B2i32(mO == mP) != 0 {
		goto iT
	}
	mQ = d5
iU:
	yP = m.G1
	if yP == 0 {
		goto iV
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	yZ = m.G1
	if yZ == 1 {
		d = hz
		e = cx
		f = d3
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 24
		goto a
	}
	mS = mR
	goto iM
iN:
	yw = m.G2
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yy - 12
	yz = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(yz)))
	yA = *(*int32)(unsafe.Add(a, uint32(hB)))
	yB = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	yC = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	d5 = yA
	hC = yB
	mN = yC
	goto iO
iW:
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = 0
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU + 4
	yV = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = d5
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(hE)+8)) = hD
	yW = m.G2
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = yY + 12
	mR = 0
	goto N
iP:
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG - 4
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	mO = yJ
	goto iQ
iR:
	yL = *(*int32)(unsafe.Add(a, _consts[11]))
	hD = yL
	goto iS
iT:
	m.StepsLeft = b - 1
	yN = Fn5906(m, hD, d5, hC, 2)
	a = m.M
	b = m.StepsLeft
	yO = m.G1
	if yO == 1 {
		goto iW
	}
	mQ = yN
	goto iU
iV:
	mR = mQ
	goto N
cl:
	mT = bQ + 16
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if y1&32 != 0 {
		goto iX
	}
	hF = mT
iY:
	mU = bQ + 12
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	oM = mU
	bY = mV
	ab = hF + mV
	bZ = bQ
	iI = aT
	a0 = hF
	bt = B
	goto dr
iX:
	y2 = *(*int32)(unsafe.Add(a, uint32(mT)))
	hF = y2
	goto iY
cn:
	m.StepsLeft = b - 1
	y4 = Fn2546(m)
	a = m.M
	b = m.StepsLeft
	y5 = m.G1
	if y5 == 1 {
		d = d6
		e = hG
		f = aU
		g = E
		h = bR
		i = d7
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 25
		goto a
	}
	d8 = y4
	goto co
cp:
	if bR != 0 {
		hL = d6
		hM = d8
		H = bR
		goto ct
	}
	mW = 12
	mX = *(*int32)(unsafe.Add(a, uint32(d8+mW)))
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y8 = *(*int32)(unsafe.Add(a, uint32(y7+mW)))
	d9 = mX + y8 + 1
	hH = mX
	goto cq
cr:
	ea = 0
	za = m.G1
	if za == 2 {
		goto iZ
	}
	ec = ea
	hI = d9
	mY = ea
	mZ = ea
i0:
	zj = m.G1
	if zj == 2 {
		goto i1
	}
	m0 = ea
i2:
	zq = m.G1
	if zq == 0 {
		goto i3
	}
	hJ = mY
	hK = mZ
i4:
	zt = m.G1
	m1 = 0
	if base.B2i32(zt == m1)|base.B2i32(m0 == m1) != 0 {
		goto i5
	}
	m2 = ec
i6:
	zw = m.G1
	if zw == 0 {
		goto i7
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	zG = m.G1
	if zG == 1 {
		d = d9
		e = hH
		f = aU
		g = E
		h = bR
		i = d7
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 26
		goto a
	}
	m4 = m3
	goto cs
iZ:
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd - 16
	ze = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ze)))
	zf = *(*int32)(unsafe.Add(a, uint32(eb)))
	zg = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	zh = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	zi = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = zf
	hI = zg
	mY = zi
	mZ = zh
	goto i0
i8:
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = 0
	zz = m.G2
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = zB + 4
	zC = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = hK
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = hJ
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF + 16
	m3 = 0
	goto O
i1:
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm - 4
	zn = m.G2
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	m0 = zp
	goto i2
i3:
	zr = *(*int32)(unsafe.Add(a, _consts[15]))
	zs = *(*int32)(unsafe.Add(a, _consts[11]))
	hJ = zs
	hK = zr
	goto i4
i5:
	m.StepsLeft = b - 1
	zu = Fn5881(m, hJ, ec, hI, hK)
	a = m.M
	b = m.StepsLeft
	zv = m.G1
	if zv == 1 {
		goto i8
	}
	m2 = zu
	goto i6
i7:
	m3 = m2
	goto O
cu:
	zI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = zI
	goto cv
cw:
	m.StepsLeft = b - 1
	zK = Fn2546(m)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == 1 {
		d = hL
		e = hM
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 27
		goto a
	}
	aV = zK
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	zN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ee = base.B2i32(zN != 1)
	goto cz
cA:
	if ee != 0 {
		cB = ee
		goto v
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(D+71))))
	m5 = zP & 1
	if m5 != 0 {
		cB = m5
		goto v
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	cA = zQ & 3145728
	goto cB
cC:
	m6 = zR
	goto cD
cE:
	zS = m.G1
	if base.B2i32(zS == 0)|base.B2i32(w == 28) != 0 {
		goto i9
	}
	nl = cA
ja:
	ek = nl
	goto cF
i9:
	ef = 0
	zT = m.G1
	if zT == 2 {
		goto jb
	}
	aW = aV
	m7 = ef
	m8 = ef
	hN = ef
jc:
	z2 = m.G1
	if z2 == 2 {
		goto jd
	}
	hO = ef
je:
	z9 = m.G1
	if z9 == 0 {
		goto jf
	}
	eh = m7
	hP = m8
jg:
	Ab = m.G1
	if eh != 0 {
		goto jh
	}
	nb = 1
ji:
	hQ = 0
	Ac = m.G1
	if base.B2i32(Ac == hQ)|base.B2i32(hO == hQ) != 0 {
		goto jj
	}
	nc = hQ
jk:
	if nc != 0 {
		goto jl
	}
	hR = hP
jm:
	Af = m.G1
	if Af == 0 {
		goto jn
	}
	ei = eh
	hS = hR
	hT = hN
jo:
	Ak = m.G1
	if base.B2i32(Ak == 0)|base.B2i32(hO == 1) != 0 {
		goto jp
	}
	hU = ei
jq:
	An = m.G1
	if An == 0 {
		goto jr
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Ay = m.G1
	if Ay == 1 {
		d = aV
		e = cA
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 28
		goto a
	}
	nl = nk
	goto ja
jb:
	zU = m.G2
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zW - 16
	zX = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(zX)))
	zY = *(*int32)(unsafe.Add(a, uint32(eg)))
	zZ = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	z1 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	aW = zY
	m7 = z1
	m8 = zZ
	hN = z0
	goto jc
Q:
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = nj
	Ar = m.G2
	As = m.G2
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = At + 4
	Au = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aW
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ng
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = nh
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = ni
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 16
	nk = 0
	goto P
jd:
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 - 4
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	hO = z8
	goto je
jf:
	Aa = *(*int32)(unsafe.Add(a, uint32(aW)))
	m9 = 127
	na = int32(uint32(Aa)>>22) & m9
	eh = base.B2i32(na != m9)
	hP = na
	goto jg
jh:
	nb = Ab
	goto ji
jj:
	nc = nb
	goto jk
jl:
	m.StepsLeft = b - 1
	Ad = Fn1919(m, aW)
	a = m.M
	b = m.StepsLeft
	Ae = m.G1
	if Ae == 1 {
		ng = eh
		nh = hP
		ni = hN
		nj = 0
		goto Q
	}
	hR = Ad
	goto jm
jn:
	nd = aW + 16
	m.StepsLeft = b - 1
	Ag = Fn1926(m, hR)
	a = m.M
	b = m.StepsLeft
	Ah = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if Ai&32 != 0 {
		goto js
	}
	ne = nd
jt:
	ei = ne
	hS = Ag
	hT = Ah
	goto jo
js:
	Aj = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = Aj
	goto jt
jp:
	m.StepsLeft = b - 1
	Al = Fn5894(m, ei, hT, hS)
	a = m.M
	b = m.StepsLeft
	nf = 1
	Am = m.G1
	if Am == nf {
		ng = ei
		nh = hS
		ni = hT
		nj = nf
		goto Q
	}
	hU = Al
	goto jq
jr:
	Ao = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = Ao&-3145729 | hU
	nk = hU
	goto P
cG:
	nm = base.B2i32(ek == 1048576)
	if ek == 1048576 {
		X = aV
		h4 = nm
		goto cO
	}
	nn = nm
	goto cH
cI:
	bS = 0
	AB = m.G1
	if AB == 2 {
		goto ju
	}
	bp = aV
	no = bS
	np = bS
	nq = bS
	el = bS
	hV = bS
jv:
	AM = m.G1
	if AM == 2 {
		goto jw
	}
	cC = bS
jx:
	AT = m.G1
	if AT == 0 {
		goto jy
	}
	em = no
	en = np
	hX = nq
jz:
	AW = m.G1
	ns = 0
	if base.B2i32(AW == ns)|base.B2i32(cC == ns) != 0 {
		goto jA
	}
	aX = em
jB:
	AZ = m.G1
	if AZ == 0 {
		goto jC
	}
	hY = en
jD:
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(cC == 1) != 0 {
		goto jE
	}
	cD = el
jF:
	A3 = m.G1
	A4 = m.G1
	if A4 != 0 {
		goto jG
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	nv = 127
	nw = int32(uint32(A5)>>22) & nv
	eo = nw
	nx = base.B2i32(nw != nv)
jH:
	if nx != 0 {
		goto jI
	}
	ny = 1
jJ:
	if ny != 0 {
		goto jK
	}
	hZ = eo
jL:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(cC == 3) != 0 {
		goto jM
	}
jN:
	Bb = m.G1
	if Bb == 0 {
		goto jO
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Bn = m.G1
	if Bn == 1 {
		d = aV
		e = cB
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 29
		goto a
	}
	cE = nA
	goto cJ
ju:
	AC = m.G2
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = AE - 24
	AF = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(AF)))
	AG = *(*int32)(unsafe.Add(a, uint32(bT)))
	AH = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	AI = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	AJ = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	AK = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	AL = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bp = AG
	no = AL
	np = AH
	nq = AI
	el = AJ
	hV = AK
	goto jv
f:
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = es
	Bg = m.G2
	Bh = m.G2
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	*(*int32)(unsafe.Add(a, uint32(Bg))) = Bi + 4
	Bj = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bp
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = hX
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = er
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = hV
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm + 24
	nA = 0
	goto R
jw:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 4
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	cC = AS
	goto jx
jy:
	AU = m.G0
	hW = AU - 16
	m.G0 = hW
	m.StepsLeft = b - 1
	AV = Fn4410(m, bp)
	a = m.M
	b = m.StepsLeft
	nr = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hW)+12)) = nr
	em = AV
	en = nr
	hX = hW
	goto jz
jA:
	m.StepsLeft = b - 1
	AX = Fn2814(m, en, em, 8197, 24)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		ep = em
		eq = en
		er = el
		es = 0
		goto f
	}
	aX = AX
	goto jB
jC:
	*(*int32)(unsafe.Add(a, uint32(aX+20))) = 0
	nt = aX + 12
	*(*int64)(unsafe.Add(a, uint32(nt))) = 0
	hY = nt
	goto jD
jE:
	m.StepsLeft = b - 1
	A1 = Fn5884(m, aX, bp)
	a = m.M
	b = m.StepsLeft
	nu = 1
	A2 = m.G1
	if A2 == nu {
		ep = aX
		eq = hY
		er = el
		es = nu
		goto f
	}
	cD = A1
	goto jF
jG:
	eo = hY
	nx = hV
	goto jH
jI:
	ny = A3
	goto jJ
jK:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(cC == 2) != 0 {
		goto jP
	}
	nz = eo
jQ:
	hZ = nz
	goto jL
jP:
	m.StepsLeft = b - 1
	A7 = Fn1919(m, bp)
	a = m.M
	b = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		ep = aX
		eq = eo
		er = cD
		es = 2
		goto f
	}
	nz = A7
	goto jQ
jM:
	m.StepsLeft = b - 1
	Fn1946(m, cD, hZ)
	a = m.M
	b = m.StepsLeft
	Ba = m.G1
	if Ba == 1 {
		ep = aX
		eq = hZ
		er = cD
		es = 3
		goto f
	}
	goto jN
jO:
	Bc = *(*int32)(unsafe.Add(a, uint32(bp)))
	Bd = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Bc&3145728 | Bd&-3145729
	m.G0 = hX + 16
	nA = cD
	goto R
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cE
	goto cL
cM:
	Bq = m.G1
	if Bq == 2 {
		goto jR
	}
	cF = cE
	cG = D
jS:
	Bx = m.G1
	if Bx == 2 {
		goto jT
	}
	h0 = 0
jU:
	BE = m.G1
	if cG != 0 {
		goto jV
	}
	nC = 1
jW:
	if nC != 0 {
		goto jX
	}
	et = cF
jY:
	BJ = m.G1
	if BJ == 0 {
		goto jZ
	}
	h2 = cG
j0:
	BL = m.G1
	if base.B2i32(BL == 0)|base.B2i32(h0 == 1) != 0 {
		goto j1
	}
	nG = et
j2:
	BO = m.G1
	if BO == 0 {
		goto j3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	BY = m.G1
	if BY == 1 {
		d = cE
		e = cB
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 30
		goto a
	}
	nL = h3
	goto cN
jR:
	Br = m.G2
	Bs = m.G2
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bt - 8
	Bu = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bv = *(*int32)(unsafe.Add(a, uint32(nB)))
	Bw = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	cF = Bv
	cG = Bw
	goto jS
S:
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = nJ
	BR = m.G2
	BS = m.G2
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	*(*int32)(unsafe.Add(a, uint32(BR))) = BT + 4
	BU = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(BU)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nH
	*(*int32)(unsafe.Add(a, uint32(nK)+4)) = nI
	BV = m.G2
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BX + 8
	h3 = 0
	goto m
jT:
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA - 4
	BB = m.G2
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	h0 = BD
	goto jU
jV:
	nC = BE
	goto jW
jX:
	BF = m.G1
	nD = 0
	if base.B2i32(BF == nD)|base.B2i32(h0 == nD) != 0 {
		goto j4
	}
	h1 = cF
j5:
	BI = m.G1
	if BI == 0 {
		goto j6
	}
	et = h1
	goto jY
j4:
	nE = 0
	m.StepsLeft = b - 1
	BG = Fn1948(m, cF, nE)
	a = m.M
	b = m.StepsLeft
	BH = m.G1
	if BH == 1 {
		nH = cF
		nI = cG
		nJ = nE
		goto S
	}
	h1 = BG
	goto j5
j6:
	h3 = h1
	goto m
jZ:
	BK = *(*int32)(unsafe.Add(a, uint32(cG+68)))
	h2 = BK & 16777215
	goto j0
j1:
	m.StepsLeft = b - 1
	BM = Fn1948(m, et, h2)
	a = m.M
	b = m.StepsLeft
	nF = 1
	BN = m.G1
	if BN == nF {
		nH = et
		nI = h2
		nJ = nF
		goto S
	}
	nG = BM
	goto j2
j3:
	h3 = nG
	goto m
cP:
	eu = 0
	B0 = m.G1
	if B0 == 2 {
		goto j7
	}
	at = H
	nM = eu
	nN = eu
j8:
	B8 = m.G1
	if B8 == 2 {
		goto j9
	}
	nO = eu
ka:
	Cf = m.G1
	if Cf == 0 {
		goto kb
	}
	ev = nM
	h6 = nN
	nQ = eu
kc:
	Cg = m.G1
	if Cg == 0 {
		goto kd
	}
	h7 = ev
	ew = h6
ke:
	Ch = m.G1
	if ew != 0 {
		goto kf
	}
	nT = 1
kg:
	h8 = 0
	Ci = m.G1
	if base.B2i32(Ci == h8)|base.B2i32(nO == h8) != 0 {
		goto kh
	}
	nU = h8
ki:
	if nU != 0 {
		goto kj
	}
	h9 = h7
kk:
	Cl = m.G1
	if Cl == 0 {
		goto kl
	}
	nV = h9
	nW = ew
km:
	bV = nV
	ia = nW
kn:
	Cp = m.G1
	if Cp == 0 {
		goto ko
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	CD = m.G1
	if CD == 1 {
		d = X
		e = h4
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 31
		goto a
	}
	aY = cH
	goto cQ
j7:
	B1 = m.G2
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B1))) = B3 - 12
	B4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	B5 = *(*int32)(unsafe.Add(a, uint32(h5)))
	B6 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	at = B5
	nM = B6
	nN = B7
	goto j8
kp:
	Cu = m.G2
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = 0
	Cw = m.G2
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cy + 4
	Cz = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = at
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = ew
	CA = m.G2
	CB = m.G2
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = CC + 12
	cH = 0
	goto c
j9:
	B9 = m.G2
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Cb - 4
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	nO = Ce
	goto ka
kb:
	nP = *(*int32)(unsafe.Add(a, uint32(at)))
	ev = nP
	h6 = -17
	nQ = base.B2i32(uint32(nP&532676608) < 12582912)
	goto kc
kd:
	if nQ != 0 {
		bV = ev
		ia = h6
		goto kn
	}
	nR = 127
	nS = int32(uint32(ev)>>22) & nR
	h7 = nS
	ew = base.B2i32(nS != nR)
	goto ke
kf:
	nT = Ch
	goto kg
kh:
	nU = nT
	goto ki
kj:
	m.StepsLeft = b - 1
	Cj = Fn1919(m, at)
	a = m.M
	b = m.StepsLeft
	Ck = m.G1
	if Ck == 1 {
		goto kp
	}
	h9 = Cj
	goto kk
kl:
	m.StepsLeft = b - 1
	Cm = Fn1926(m, h9)
	a = m.M
	b = m.StepsLeft
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm+12)))
	Co = *(*int32)(unsafe.Add(a, uint32(at)))
	nV = Co
	nW = -16 - Cn
	goto km
ko:
	if bV&8192 == 0 {
		goto kq
	}
	if bV&1073745920 != 0 {
		goto kr
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(at+20)))
	cH = Ct
	goto c
kq:
	if at == 0 {
		goto g
	}
	if at&3 != 0 {
		goto g
	}
	if bV&31 != 26 {
		goto g
	}
	if bV&118810 == 53274 {
		goto g
	}
	if bV&131072 != 0 {
		goto ks
	}
	nX = 1610612736
kt:
	ib = nX
ku:
	nY = 66584576
	if ib&nY != nY {
		goto kv
	}
	m.StepsLeft = b - 1
	Cr = Fn2810(m, at)
	a = m.M
	b = m.StepsLeft
	cH = Cr + ia
	goto c
g:
	Cq = *(*int32)(unsafe.Add(a, uint32(at+8)))
	ib = Cq
	goto ku
ks:
	nX = 1879048193
	goto kt
kv:
	cH = ia + (int32(uint32(ib)>>17)&508 + 12)
	goto c
kr:
	Cs = *(*int32)(unsafe.Add(a, uint32(at+12)))
	cH = Cs
	goto c
cR:
	cI = aU
	goto cS
cT:
	nZ = CE
	goto cU
cV:
	id = 0
	CH = m.G1
	if CH == 2 {
		goto kw
	}
	cJ = U
	ey = X
	ie = id
	ez = id
kx:
	CQ = m.G1
	if CQ == 2 {
		goto ky
	}
	eA = id
kz:
	CX = m.G1
	n0 = 0
	if base.B2i32(CX == n0)|base.B2i32(eA == n0) != 0 {
		goto kA
	}
	eB = ie
kB:
	C0 = m.G1
	if base.B2i32(C0 == 0)|base.B2i32(eA == 1) != 0 {
		goto kC
	}
	ig = ez
kD:
	C3 = m.G1
	if base.B2i32(C3 == 0)|base.B2i32(eA == 2) != 0 {
		goto kE
	}
	n2 = cJ
kF:
	C6 = m.G1
	if C6 == 0 {
		goto kG
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Dg = m.G1
	if Dg == 1 {
		d = X
		e = aY
		f = cI
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 32
		goto a
	}
	eD = n3
	goto cW
kw:
	CI = m.G2
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = CK - 16
	CL = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(CL)))
	CM = *(*int32)(unsafe.Add(a, uint32(ex)))
	CN = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	CO = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	CP = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	cJ = CM
	ey = CP
	ie = CN
	ez = CO
	goto kx
n:
	C7 = m.G2
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	*(*int32)(unsafe.Add(a, uint32(C8))) = ij
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db + 4
	Dc = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cJ
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = ih
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = ii
	Dd = m.G2
	De = m.G2
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	*(*int32)(unsafe.Add(a, uint32(Dd))) = Df + 16
	n3 = 0
	goto T
ky:
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT - 4
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	eA = CW
	goto kz
kA:
	m.StepsLeft = b - 1
	CY = Fn1919(m, cJ)
	a = m.M
	b = m.StepsLeft
	CZ = m.G1
	if CZ == 1 {
		ih = ie
		ii = ez
		ij = 0
		goto n
	}
	eB = CY
	goto kB
kC:
	m.StepsLeft = b - 1
	C1 = Fn1919(m, ey)
	a = m.M
	b = m.StepsLeft
	n1 = 1
	C2 = m.G1
	if C2 == n1 {
		ih = eB
		ii = ez
		ij = n1
		goto n
	}
	ig = C1
	goto kD
kE:
	m.StepsLeft = b - 1
	C4 = Fn1952(m, cJ, ey, eB, ig)
	a = m.M
	b = m.StepsLeft
	C5 = m.G1
	if C5 == 1 {
		ih = eB
		ii = ig
		ij = 2
		goto n
	}
	n2 = C4
	goto kF
kG:
	n3 = n2
	goto T
cX:
	n4 = base.B2i32(eD == 0)
	if eD == 0 {
		eT = X
		eU = aY
		eV = n4
		eW = E
		eX = H
		cR = U
		eY = F
		eZ = D
		e0 = B
		goto dJ
	}
	ik = n4
	goto cY
cZ:
	m.StepsLeft = b - 1
	Dj = Fn1951(m, U, X)
	a = m.M
	b = m.StepsLeft
	Dk = m.G1
	if Dk == 1 {
		d = X
		e = aY
		f = ik
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 33
		goto a
	}
	bq = Dj
	goto c0
c1:
	if bq == 0 {
		goto kH
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(bq+68)))
	n5 = Dm & 16777215
kI:
	cK = base.B2i32(n5 != 2)
	goto c2
kH:
	n5 = 0
	goto kI
c3:
	n6 = Dn
	goto c4
c5:
	Do = m.G1
	if base.B2i32(Do == 0)|base.B2i32(w == 34) != 0 {
		goto kJ
	}
	cL = U
kK:
	Dr = m.G1
	Ds = m.G1
	if Ds != 0 {
		goto kL
	}
	eE = base.B2i32(cL != 2)
kM:
	if eE != 0 {
		goto kN
	}
	n7 = 1
kO:
	if n7 != 0 {
		goto kP
	}
	eF = cL
kQ:
	Dw = m.G1
	if Dw != 0 {
		goto kR
	}
	n9 = 0
	if eF < n9 {
		il = n9
		goto U
	}
	oa = eF & 16777215
	Dx = *(*int32)(unsafe.Add(a, _consts[20]))
	if Dx <= oa {
		il = 0
		goto U
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(oa<<4)+uint32(_consts[21])))
	il = Dy
U:
	ob = il
kS:
	oc = eE
	eG = eF
	br = ob
	goto c6
kJ:
	m.StepsLeft = b - 1
	Dp = Fn1919(m, U)
	a = m.M
	b = m.StepsLeft
	Dq = m.G1
	if Dq == 1 {
		d = X
		e = aY
		f = cK
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = bq
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 34
		goto a
	}
	cL = Dp
	goto kK
kL:
	eE = cK
	goto kM
kN:
	n7 = Dr
	goto kO
kP:
	Dt = m.G1
	if base.B2i32(Dt == 0)|base.B2i32(w == 35) != 0 {
		goto kT
	}
	n8 = cL
kU:
	eF = n8
	goto kQ
kT:
	m.StepsLeft = b - 1
	Du = Fn1919(m, X)
	a = m.M
	b = m.StepsLeft
	Dv = m.G1
	if Dv == 1 {
		d = X
		e = aY
		f = eE
		g = E
		h = H
		i = cL
		j = F
		k = D
		l = C
		n = c
		o = bq
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 35
		goto a
	}
	n8 = Du
	goto kU
kR:
	ob = bq
	goto kS
c7:
	od = base.B2i32(D == br)
	if D == br {
		bW = X
		is = od
		it = eG
		bs = br
		goto w
	}
	im = od
	goto c8
c9:
	DB = m.G1
	if DB == 2 {
		goto kV
	}
	eH = X
	io = D
	ip = br
kW:
	DJ = m.G1
	DK = m.G1
	if DK == 2 {
		goto kX
	}
	oe = 0
kY:
	if base.B2i32(DJ == 0)|base.B2i32(oe == 0) != 0 {
		goto kZ
	}
	og = eH
k0:
	DT = m.G1
	if DT == 0 {
		goto k1
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	D3 = m.G1
	if D3 == 1 {
		d = X
		e = aY
		f = im
		g = E
		h = H
		i = eG
		j = F
		k = D
		l = C
		n = c
		o = br
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 36
		goto a
	}
	ir = oh
	goto da
kV:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 12
	DF = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(DF)))
	DG = *(*int32)(unsafe.Add(a, uint32(in)))
	DH = *(*int32)(unsafe.Add(a, uint32(in)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(in)+8))
	eH = DG
	io = DH
	ip = DI
	goto kW
k2:
	DU = m.G2
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = of
	DW = m.G2
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DW))) = DY + 4
	DZ = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(DZ)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = eH
	*(*int32)(unsafe.Add(a, uint32(iq)+4)) = io
	*(*int32)(unsafe.Add(a, uint32(iq)+8)) = ip
	D0 = m.G2
	D1 = m.G2
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	*(*int32)(unsafe.Add(a, uint32(D0))) = D2 + 12
	oh = 0
	goto V
kX:
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN - 4
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	oe = DQ
	goto kY
kZ:
	of = 0
	m.StepsLeft = b - 1
	DR = Fn5910(m, eH, io, ip, of, 2)
	a = m.M
	b = m.StepsLeft
	DS = m.G1
	if DS == 1 {
		goto k2
	}
	og = DR
	goto k0
k1:
	oh = og
	goto V
db:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ir
	goto dc
dd:
	oi = bW + 16
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+1)))
	if D6&32 != 0 {
		goto k3
	}
	oj = oi
k4:
	iu = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	ok = aY
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = ok << 1
	D8 = base.B2i32(uint32(eI) < uint32(iu))
	if uint32(eI) < uint32(iu) {
		ok = eI
		goto k5
	}
	aZ = iu
	eJ = eI
	iv = D8
	bX = oj
	goto de
k3:
	D7 = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = D7
	goto k4
df:
	m.StepsLeft = b - 1
	Ea = Fn5882(m, H, eJ)
	a = m.M
	b = m.StepsLeft
	Eb = m.G1
	if Eb == 1 {
		d = aZ
		e = eJ
		f = iv
		g = E
		h = H
		i = bX
		j = F
		k = D
		l = C
		n = c
		o = bs
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 37
		goto a
	}
	ol = Ea
	goto dg
dh:
	om = H + 16
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if Ed&32 != 0 {
		goto k6
	}
	iw = om
k7:
	if aZ == 0 {
		goto W
	}
	if aZ == 0 {
		goto W
	}
	base.MemoryCopy(m, iw, bX, aZ)
W:
	on = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = on
	Ef = *(*int32)(unsafe.Add(a, uint32(on)))
	cM = iw
	ix = Ef
	goto di
k6:
	Ee = *(*int32)(unsafe.Add(a, uint32(om)))
	iw = Ee
	goto k7
dj:
	Eh = m.G1
	if Eh == 2 {
		goto k8
	}
	cN = H
	cO = bs
k9:
	Eo = m.G1
	if Eo == 2 {
		goto la
	}
	iy = 0
lb:
	Ev = m.G1
	if cO != 0 {
		goto lc
	}
	op = 1
ld:
	if op != 0 {
		goto le
	}
	eK = cN
lf:
	EA = m.G1
	if EA == 0 {
		goto lg
	}
	iA = cO
lh:
	EC = m.G1
	if base.B2i32(EC == 0)|base.B2i32(iy == 1) != 0 {
		goto li
	}
	ot = eK
lj:
	EF = m.G1
	if EF == 0 {
		goto lk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	EP = m.G1
	if EP == 1 {
		d = aZ
		e = cM
		f = ix
		g = E
		h = H
		i = bX
		j = F
		k = D
		l = C
		n = c
		o = bs
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 38
		goto a
	}
	iC = iB
	goto dk
k8:
	Ei = m.G2
	Ej = m.G2
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	*(*int32)(unsafe.Add(a, uint32(Ei))) = Ek - 8
	El = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(El)))
	Em = *(*int32)(unsafe.Add(a, uint32(oo)))
	En = *(*int32)(unsafe.Add(a, uint32(oo)+4))
	cN = Em
	cO = En
	goto k9
X:
	EG = m.G2
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = ow
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK + 4
	EL = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = ou
	*(*int32)(unsafe.Add(a, uint32(ox)+4)) = ov
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO + 8
	iB = 0
	goto o
la:
	Ep = m.G2
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Ep))) = Er - 4
	Es = m.G2
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	iy = Eu
	goto lb
lc:
	op = Ev
	goto ld
le:
	Ew = m.G1
	oq = 0
	if base.B2i32(Ew == oq)|base.B2i32(iy == oq) != 0 {
		goto ll
	}
	iz = cN
lm:
	Ez = m.G1
	if Ez == 0 {
		goto ln
	}
	eK = iz
	goto lf
ll:
	or = 0
	m.StepsLeft = b - 1
	Ex = Fn1948(m, cN, or)
	a = m.M
	b = m.StepsLeft
	Ey = m.G1
	if Ey == 1 {
		ou = cN
		ov = cO
		ow = or
		goto X
	}
	iz = Ex
	goto lm
ln:
	iB = iz
	goto o
lg:
	EB = *(*int32)(unsafe.Add(a, uint32(cO+68)))
	iA = EB & 16777215
	goto lh
li:
	m.StepsLeft = b - 1
	ED = Fn1948(m, eK, iA)
	a = m.M
	b = m.StepsLeft
	os = 1
	EE = m.G1
	if EE == os {
		ou = eK
		ov = iA
		ow = os
		goto X
	}
	ot = ED
	goto lj
lk:
	iB = ot
	goto o
dl:
	oy = EQ
	goto dm
dn:
	ER = m.G1
	if base.B2i32(ER == 0)|base.B2i32(w == 39) != 0 {
		goto lo
	}
	oE = H
lp:
	cP = oE
	goto do
lo:
	iD = 0
	ES = m.G1
	if ES == 2 {
		goto lq
	}
	eL = iD
	iF = 1
	oz = iD
lr:
	E0 = m.G1
	if E0 == 2 {
		goto ls
	}
	oA = iD
lt:
	E7 = m.G1
	if E7 == 0 {
		goto lu
	}
	iG = oz
lv:
	E9 = m.G1
	oB = 0
	if base.B2i32(E9 == oB)|base.B2i32(oA == oB) != 0 {
		goto lw
	}
	oC = eL
lx:
	Fc = m.G1
	if Fc == 0 {
		goto ly
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fm = m.G1
	if Fm == 1 {
		d = aZ
		e = cM
		f = iC
		g = E
		h = H
		i = bX
		j = F
		k = D
		l = C
		n = c
		o = bs
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 39
		goto a
	}
	oE = oD
	goto lp
lq:
	ET = m.G2
	EU = m.G2
	EV = *(*int32)(unsafe.Add(a, uint32(EU)))
	*(*int32)(unsafe.Add(a, uint32(ET))) = EV - 12
	EW = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(EW)))
	EX = *(*int32)(unsafe.Add(a, uint32(iE)))
	EY = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	EZ = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	eL = EX
	iF = EY
	oz = EZ
	goto lr
lz:
	Fd = m.G2
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	*(*int32)(unsafe.Add(a, uint32(Fe))) = 0
	Ff = m.G2
	Fg = m.G2
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	*(*int32)(unsafe.Add(a, uint32(Ff))) = Fh + 4
	Fi = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = eL
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = iF
	*(*int32)(unsafe.Add(a, uint32(iH)+8)) = iG
	Fj = m.G2
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(Fj))) = Fl + 12
	oD = 0
	goto Y
ls:
	E1 = m.G2
	E2 = m.G2
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	*(*int32)(unsafe.Add(a, uint32(E1))) = E3 - 4
	E4 = m.G2
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	oA = E6
	goto lt
lu:
	E8 = *(*int32)(unsafe.Add(a, _consts[11]))
	iG = E8
	goto lv
lw:
	m.StepsLeft = b - 1
	Fa = Fn5906(m, iG, eL, iF, 2)
	a = m.M
	b = m.StepsLeft
	Fb = m.G1
	if Fb == 1 {
		goto lz
	}
	oC = Fa
	goto lx
ly:
	oD = oC
	goto Y
dp:
	oF = cP + 16
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+1)))
	if Fo&32 != 0 {
		goto lA
	}
	oG = oF
lB:
	oH = cP + 12
	Fq = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = oH
	oJ = Fq
	oK = aZ + cM
	oL = oG
	goto dq
lA:
	Fp = *(*int32)(unsafe.Add(a, uint32(oF)))
	oG = Fp
	goto lB
ds:
	if uint32(ab) <= uint32(a0) {
		cQ = a0
		goto Z
	}
	eM = a0
lC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if Fs != 47 {
		cQ = eM
		goto Z
	}
	oN = eM + 1
	if oN != ab {
		eM = oN
		goto lC
	}
	cQ = ab
Z:
	oO = base.B2i32(uint32(cQ) < uint32(ab))
	if oO != 0 {
		oP = oO
		oQ = cQ
		goto dt
	}
	ar = C
	aJ = bY
	c0 = ab
	by = E
	J = bZ
	b3 = iI
	aw = cQ
	ax = a0
	aK = C
	aL = bt
	aM = A
	aN = z
	aO = y
	goto d
dv:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	iK = base.B2i32(Fu != 47)
	goto dw
dx:
	if iK != 0 {
		eQ = 1
		goto dy
	}
	eO = a8 + 1
	oS = eN
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = base.B2i32(uint32(eO) < uint32(ab))
	if oT == 0 {
		goto lE
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	iL = eO + 1
	Fw = base.B2i32(eP == 47)
	if eP == 47 {
		eO = iL
		oS = eP
		goto lD
	}
	oX = iL
	eR = Fw
	eS = eP
	b0 = iL - 1
	goto dF
lE:
	ar = C
	aJ = bY
	c0 = ab
	by = oT
	J = bZ
	b3 = oS
	aw = a8
	ax = a0
	aK = C
	aL = bt
	aM = A
	aN = z
	aO = y
	goto d
dz:
	oU = Fx
	goto dA
dB:
	Fy = m.G1
	if base.B2i32(Fy == 0)|base.B2i32(w == 40) != 0 {
		goto lF
	}
	oV = eQ
lG:
	iM = oV
	goto dC
lF:
	m.StepsLeft = b - 1
	Fz = Fn1959(m, a8, ab, bt)
	a = m.M
	b = m.StepsLeft
	FA = m.G1
	if FA == 1 {
		d = eQ
		e = bY
		f = ab
		g = iJ
		h = bZ
		i = eN
		j = a8
		k = a0
		l = C
		n = c
		o = bt
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 40
		goto a
	}
	oV = Fz
	goto lG
dD:
	oW = a8
	goto dE
dG:
	oY = base.B2i32(uint32(b0) < uint32(ab))
	if uint32(b0) < uint32(ab) {
		oR = oY
		iJ = eR
		eN = eS
		a8 = b0
		goto du
	}
	oZ = oY
	goto dH
dI:
	ar = C
	aJ = bY
	c0 = ab
	by = eR
	J = bZ
	b3 = eS
	aw = b0
	ax = a0
	aK = C
	aL = bt
	aM = A
	aN = z
	aO = y
	goto d
dK:
	m.StepsLeft = b - 1
	FF = Fn1953(m, cR, eT)
	a = m.M
	b = m.StepsLeft
	FG = m.G1
	if FG == 1 {
		d = eT
		e = eU
		f = eV
		g = eW
		h = eX
		i = cR
		j = eY
		k = eZ
		l = C
		n = c
		o = e0
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 41
		goto a
	}
	iN = FF
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn2365(m, 16864213, 0)
	a = m.M
	b = m.StepsLeft
	FI = m.G1
	if FI == 1 {
		d = iN
		e = eU
		f = eV
		g = eW
		h = eX
		i = cR
		j = eY
		k = eZ
		l = C
		n = c
		o = e0
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 42
		goto a
	}
	goto dN
dO:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e2
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o0
	iV = o0
	goto dR
dS:
	FM = m.G1
	if FM == 2 {
		goto lH
	}
	e5 = e3
	iW = e1
	iX = 16957039
	e6 = c
lI:
	FV = m.G1
	if FV == 2 {
		goto lJ
	}
	e7 = 0
lK:
	F2 = m.G1
	if F2 == 0 {
		goto lL
	}
lM:
	F4 = m.G1
	o2 = 0
	if base.B2i32(F4 == o2)|base.B2i32(e7 == o2) != 0 {
		goto lN
	}
	e8 = e5
lO:
	F7 = m.G1
	if base.B2i32(F7 == 0)|base.B2i32(e7 == 1) != 0 {
		goto lP
	}
	iY = e8
lQ:
	Ga = m.G1
	if base.B2i32(Ga == 0)|base.B2i32(e7 == 2) != 0 {
		goto lR
	}
lS:
	Gc = m.G1
	if Gc == 0 {
		goto lT
	}
lU:
	Gm = m.G1
	if Gm == 1 {
		d = e1
		e = iV
		f = iP
		g = iQ
		h = iR
		i = iS
		j = iT
		k = e2
		l = iU
		n = c
		o = e3
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 43
		goto a
	}
	goto dT
lH:
	FN = m.G2
	FO = m.G2
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	*(*int32)(unsafe.Add(a, uint32(FN))) = FP - 16
	FQ = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FR = *(*int32)(unsafe.Add(a, uint32(e4)))
	FS = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	FU = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	e5 = FR
	iW = FS
	iX = FT
	e6 = FU
	goto lI
p:
	Gd = m.G2
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)))
	*(*int32)(unsafe.Add(a, uint32(Ge))) = i0
	Gf = m.G2
	Gg = m.G2
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)))
	*(*int32)(unsafe.Add(a, uint32(Gf))) = Gh + 4
	Gi = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(Gi)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = iZ
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = e6
	Gj = m.G2
	Gk = m.G2
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)))
	*(*int32)(unsafe.Add(a, uint32(Gj))) = Gl + 16
	goto lU
lJ:
	FW = m.G2
	FX = m.G2
	FY = *(*int32)(unsafe.Add(a, uint32(FX)))
	*(*int32)(unsafe.Add(a, uint32(FW))) = FY - 4
	FZ = m.G2
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	e7 = F1
	goto lK
lL:
	F3 = m.G0
	o1 = F3 - 16
	m.G0 = o1
	*(*int32)(unsafe.Add(a, uint32(o1)+12)) = e6
	goto lM
lN:
	m.StepsLeft = b - 1
	F5 = Fn5793(m, e5, iX, e6)
	a = m.M
	b = m.StepsLeft
	F6 = m.G1
	if F6 == 1 {
		iZ = e5
		i0 = 0
		goto p
	}
	e8 = F5
	goto lO
lP:
	m.StepsLeft = b - 1
	F8 = Fn2349(m, iW, e8)
	a = m.M
	b = m.StepsLeft
	o3 = 1
	F9 = m.G1
	if F9 == o3 {
		iZ = e8
		i0 = o3
		goto p
	}
	iY = F8
	goto lQ
lR:
	m.StepsLeft = b - 1
	Fn2474(m, iY)
	a = m.M
	b = m.StepsLeft
	Gb = m.G1
	if Gb == 1 {
		iZ = iY
		i0 = 2
		goto p
	}
	goto lS
lT:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	o4 = Go
	goto dX
dY:
	Gp = m.G1
	if base.B2i32(Gp == 0)|base.B2i32(w == 44) != 0 {
		goto lV
	}
	pa = cS
lW:
	P = pa
	goto dZ
lV:
	i6 = 0
	Gq = m.G1
	if Gq == 2 {
		goto lX
	}
	fa = i6
	i8 = 1
	o5 = i6
lY:
	Gy = m.G1
	if Gy == 2 {
		goto lZ
	}
	o6 = i6
l0:
	GF = m.G1
	if GF == 0 {
		goto l1
	}
	i9 = o5
l2:
	GH = m.G1
	o7 = 0
	if base.B2i32(GH == o7)|base.B2i32(o6 == o7) != 0 {
		goto l3
	}
	o8 = fa
l4:
	GK = m.G1
	if GK == 0 {
		goto l5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	GU = m.G1
	if GU == 1 {
		d = i1
		e = i2
		f = i3
		g = i4
		h = cS
		i = cT
		j = b1
		k = i5
		l = O
		n = c
		o = a1
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 44
		goto a
	}
	pa = o9
	goto lW
lX:
	Gr = m.G2
	Gs = m.G2
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = Gt - 12
	Gu = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(Gu)))
	Gv = *(*int32)(unsafe.Add(a, uint32(i7)))
	Gw = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	Gx = *(*int32)(unsafe.Add(a, uint32(i7)+8))
	fa = Gv
	i8 = Gw
	o5 = Gx
	goto lY
l6:
	GL = m.G2
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	*(*int32)(unsafe.Add(a, uint32(GM))) = 0
	GN = m.G2
	GO = m.G2
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	*(*int32)(unsafe.Add(a, uint32(GN))) = GP + 4
	GQ = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(GQ)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = fa
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(ja)+8)) = i9
	GR = m.G2
	GS = m.G2
	GT = *(*int32)(unsafe.Add(a, uint32(GS)))
	*(*int32)(unsafe.Add(a, uint32(GR))) = GT + 12
	o9 = 0
	goto aa
lZ:
	Gz = m.G2
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB - 4
	GC = m.G2
	GD = *(*int32)(unsafe.Add(a, uint32(GC)))
	GE = *(*int32)(unsafe.Add(a, uint32(GD)))
	o6 = GE
	goto l0
l1:
	GG = *(*int32)(unsafe.Add(a, _consts[11]))
	i9 = GG
	goto l2
l3:
	m.StepsLeft = b - 1
	GI = Fn5906(m, i9, fa, i8, 2)
	a = m.M
	b = m.StepsLeft
	GJ = m.G1
	if GJ == 1 {
		goto l6
	}
	o8 = GI
	goto l4
l5:
	o9 = o8
	goto aa
d0:
	jb = P + 16
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if GW&32 != 0 {
		goto l7
	}
	pb = jb
l8:
	pc = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if b1 != 0 {
		fc = O
		je = cT
		goto ab
	}
	fb = O
	jc = cT
l9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if GY != 47 {
		fc = fb
		je = jc
		goto ab
	}
	pd = 1
	jd = jc - pd
	if jd != 0 {
		fb = fb + pd
		jc = jd
		goto l9
	}
	fc = v
	je = jd
ab:
	pe = fc - O
	au = fc
	fd = pc
	cU = jb
	fe = base.B2i32(uint32(pe) < uint32(pc))
	ff = je
	fg = pb
	ac = pe
	goto d1
l7:
	GX = *(*int32)(unsafe.Add(a, uint32(jb)))
	pb = GX
	goto l8
d2:
	if fe != 0 {
		a9 = fd
		fi = fe
		av = fg
		goto x
	}
	pf = fd
ma:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = pf << 1
	G3 = base.B2i32(uint32(fh) <= uint32(ac))
	if uint32(fh) <= uint32(ac) {
		pf = fh
		goto ma
	}
	cV = fh
	jf = G3
	goto d3
d4:
	m.StepsLeft = b - 1
	G5 = Fn5882(m, P, cV)
	a = m.M
	b = m.StepsLeft
	G6 = m.G1
	if G6 == 1 {
		d = au
		e = cV
		f = cU
		g = jf
		h = P
		i = ff
		j = b1
		k = fg
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = z
		s = x
		t = y
		u = 45
		goto a
	}
	pg = G5
	goto d5
d6:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	jg = G8 & 32
	if jg != 0 {
		G9 = *(*int32)(unsafe.Add(a, uint32(cU)))
		ph = jg
		pi = G9
		goto d7
	}
	a9 = cV
	fi = jg
	av = cU
	goto x
d8:
	Hb = base.B2i32(au == O)
	if au == O {
		jo = Hb
		jp = fi
		jq = ff
		jr = b1
		js = z
		jt = y
		goto ac
	}
	fj = ac & 3
	pj = 0
	if uint32(O-au) <= 4294967292 {
		goto mb
	}
	jj = pj
	po = z
	pp = y
mc:
	pq = fj
	jk = jj + O
	jl = jj + av
md:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(pr)
	jm = 1
	ps = jk + jm
	pt = jl + jm
	jn = pq - jm
	if jn != 0 {
		pq = jn
		jk = ps
		jl = pt
		goto md
	}
	jo = pr
	jp = jn
	jq = ps
	jr = pt
	js = po
	jt = pp
ac:
	fo = jo
	bu = jp
	fp = jq
	ju = jr
	bv = js
	bw = jt
	goto d9
mb:
	jh = ac & -4
	fk = pj
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = fk + av
	fm = fk + O
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(Hc)
	pk = 1
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(fm+pk))))
	*(*uint8)(unsafe.Add(a, uint32(fl+pk))) = uint8(Hd)
	pl = 2
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(fm+pl))))
	*(*uint8)(unsafe.Add(a, uint32(fl+pl))) = uint8(ji)
	pm = 3
	pn = fl + pm
	He = int32(*(*uint8)(unsafe.Add(a, uint32(fm+pm))))
	*(*uint8)(unsafe.Add(a, uint32(pn))) = uint8(He)
	fn = fk + 4
	if jh != fn {
		fk = fn
		goto me
	}
	Hf = base.B2i32(fj == 0)
	if fj == 0 {
		jo = Hf
		jp = fj
		jq = pn
		jr = fn
		js = jh
		jt = ji
		goto ac
	}
	jj = fn
	po = jh
	pp = ji
	goto mc
ea:
	m.StepsLeft = b - 1
	Fn5915(m, P, ac)
	a = m.M
	b = m.StepsLeft
	Hh = m.G1
	if Hh == 1 {
		d = au
		e = a9
		f = fo
		g = bu
		h = P
		i = fp
		j = ju
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 46
		goto a
	}
	goto eb
ec:
	Hj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = Hj
	goto ed
ee:
	m.StepsLeft = b - 1
	Hl = Fn1951(m, P, bx)
	a = m.M
	b = m.StepsLeft
	Hm = m.G1
	if Hm == 1 {
		d = au
		e = a9
		f = fo
		g = bu
		h = P
		i = fp
		j = bx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 47
		goto a
	}
	b2 = Hl
	goto ef
eg:
	if b2 == 0 {
		goto mf
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(b2+68)))
	pu = Ho & 16777215
mg:
	cW = base.B2i32(pu != 2)
	goto eh
mf:
	pu = 0
	goto mg
ei:
	pv = Hp
	goto ej
ek:
	Hq = m.G1
	if base.B2i32(Hq == 0)|base.B2i32(w == 48) != 0 {
		goto mh
	}
	cX = b2
mi:
	Ht = m.G1
	Hu = m.G1
	if Hu != 0 {
		goto mj
	}
	fq = base.B2i32(cX != 2)
mk:
	if fq != 0 {
		goto ml
	}
	pw = 1
mm:
	if pw != 0 {
		goto mn
	}
	fr = cX
mo:
	Hy = m.G1
	if Hy != 0 {
		goto mp
	}
	py = 0
	if fr < py {
		jv = py
		goto ad
	}
	pz = fr & 16777215
	Hz = *(*int32)(unsafe.Add(a, _consts[20]))
	if Hz <= pz {
		jv = 0
		goto ad
	}
	HA = *(*int32)(unsafe.Add(a, uint32(pz<<4)+uint32(_consts[21])))
	jv = HA
ad:
	pA = jv
mq:
	jw = fq
	fs = pA
	goto el
mh:
	m.StepsLeft = b - 1
	Hr = Fn1919(m, P)
	a = m.M
	b = m.StepsLeft
	Hs = m.G1
	if Hs == 1 {
		d = au
		e = a9
		f = cW
		g = bu
		h = P
		i = b2
		j = bx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 48
		goto a
	}
	cX = Hr
	goto mi
mj:
	fq = cW
	goto mk
ml:
	pw = Ht
	goto mm
mn:
	Hv = m.G1
	if base.B2i32(Hv == 0)|base.B2i32(w == 49) != 0 {
		goto mr
	}
	px = cX
ms:
	fr = px
	goto mo
mr:
	m.StepsLeft = b - 1
	Hw = Fn1919(m, bx)
	a = m.M
	b = m.StepsLeft
	Hx = m.G1
	if Hx == 1 {
		d = au
		e = a9
		f = fq
		g = bu
		h = P
		i = cX
		j = bx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 49
		goto a
	}
	px = Hw
	goto ms
mp:
	pA = fr
	goto mq
em:
	jx = bx
	goto en
eo:
	HD = m.G1
	if HD == 2 {
		goto mt
	}
	cY = P
	cZ = fs
mu:
	HK = m.G1
	if HK == 2 {
		goto mv
	}
	jy = 0
mw:
	HR = m.G1
	if cZ != 0 {
		goto mx
	}
	pC = 1
my:
	if pC != 0 {
		goto mz
	}
	ft = cY
mA:
	HW = m.G1
	if HW == 0 {
		goto mB
	}
	jA = cZ
mC:
	HY = m.G1
	if base.B2i32(HY == 0)|base.B2i32(jy == 1) != 0 {
		goto mD
	}
	pG = ft
mE:
	H1 = m.G1
	if H1 == 0 {
		goto mF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Ib = m.G1
	if Ib == 1 {
		d = au
		e = a9
		f = jw
		g = bu
		h = P
		i = fs
		j = jx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 50
		goto a
	}
	pL = jB
	goto ep
mt:
	HE = m.G2
	HF = m.G2
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	*(*int32)(unsafe.Add(a, uint32(HE))) = HG - 8
	HH = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(HH)))
	HI = *(*int32)(unsafe.Add(a, uint32(pB)))
	HJ = *(*int32)(unsafe.Add(a, uint32(pB)+4))
	cY = HI
	cZ = HJ
	goto mu
ae:
	H2 = m.G2
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = pJ
	H4 = m.G2
	H5 = m.G2
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	*(*int32)(unsafe.Add(a, uint32(H4))) = H6 + 4
	H7 = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(H7)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pH
	*(*int32)(unsafe.Add(a, uint32(pK)+4)) = pI
	H8 = m.G2
	H9 = m.G2
	Ia = *(*int32)(unsafe.Add(a, uint32(H9)))
	*(*int32)(unsafe.Add(a, uint32(H8))) = Ia + 8
	jB = 0
	goto q
mv:
	HL = m.G2
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HN - 4
	HO = m.G2
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	jy = HQ
	goto mw
mx:
	pC = HR
	goto my
mz:
	HS = m.G1
	pD = 0
	if base.B2i32(HS == pD)|base.B2i32(jy == pD) != 0 {
		goto mG
	}
	jz = cY
mH:
	HV = m.G1
	if HV == 0 {
		goto mI
	}
	ft = jz
	goto mA
mG:
	pE = 0
	m.StepsLeft = b - 1
	HT = Fn1948(m, cY, pE)
	a = m.M
	b = m.StepsLeft
	HU = m.G1
	if HU == 1 {
		pH = cY
		pI = cZ
		pJ = pE
		goto ae
	}
	jz = HT
	goto mH
mI:
	jB = jz
	goto q
mB:
	HX = *(*int32)(unsafe.Add(a, uint32(cZ+68)))
	jA = HX & 16777215
	goto mC
mD:
	m.StepsLeft = b - 1
	HZ = Fn1948(m, ft, jA)
	a = m.M
	b = m.StepsLeft
	pF = 1
	H0 = m.G1
	if H0 == pF {
		pH = ft
		pI = jA
		pJ = pF
		goto ae
	}
	pG = HZ
	goto mE
mF:
	jB = pG
	goto q
eq:
	jC = c0
	goto er
es:
	if jC != 0 {
		pN = b3
		goto af
	}
	fu = aw - 1
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	Ie = base.B2i32(pM != 47)
	if pM != 47 {
		pN = fu
		goto af
	}
	b4 = aJ
	p0 = Ie
	jH = by
	p1 = fu
	b5 = fu
	b6 = ax
	goto eH
af:
	bz = aw - ax
	jD = pN
	goto et
eu:
	m.StepsLeft = b - 1
	Fn5915(m, J, bz)
	a = m.M
	b = m.StepsLeft
	Ig = m.G1
	if Ig == 1 {
		d = ar
		e = aJ
		f = bz
		g = by
		h = J
		i = jD
		j = aw
		k = ax
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 51
		goto a
	}
	goto ev
ew:
	pO = bz + 1
	fv = base.B2i32(uint32(pO) < uint32(aJ))
	c1 = pO
	goto ex
ey:
	if fv != 0 {
		pX = aJ
		pY = fv
		jG = aw
		pZ = ax
		goto eE
	}
	pP = aJ
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = pP << 1
	Ij = base.B2i32(uint32(fw) <= uint32(c1))
	if uint32(fw) <= uint32(c1) {
		pP = fw
		goto mJ
	}
	fx = fw
	jE = Ij
	goto ez
eA:
	m.StepsLeft = b - 1
	Il = Fn5882(m, J, fx)
	a = m.M
	b = m.StepsLeft
	Im = m.G1
	if Im == 1 {
		d = ar
		e = fx
		f = bz
		g = jE
		h = J
		i = c1
		j = aw
		k = ax
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 52
		goto a
	}
	pQ = Il
	goto eB
eC:
	pR = J + 16
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	pS = 0
	pT = base.B2i32(Io&32 == pS)
	if pT == pS {
		goto mK
	}
	jF = pR
mL:
	pU = pT
	pV = bz + jF
	pW = jF
	goto eD
mK:
	Ip = *(*int32)(unsafe.Add(a, uint32(pR)))
	jF = Ip
	goto mL
eF:
	Ir = 47
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(Ir)
	goto eG
eI:
	p2 = b5 - b6
	c2 = p2
	a2 = p2 + 1
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn5915(m, J, a2)
	a = m.M
	b = m.StepsLeft
	Iu = m.G1
	if Iu == 1 {
		d = ar
		e = b4
		f = c2
		g = jH
		h = J
		i = a2
		j = b5
		k = b6
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 53
		goto a
	}
	goto eL
eM:
	fy = jH
	goto eN
eO:
	if fy != 0 {
		jK = b4
		jL = fy
		fB = b5
		fC = b6
		goto eU
	}
	p3 = b4
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = p3 << 1
	Ix = base.B2i32(uint32(fz) <= uint32(a2))
	if uint32(fz) <= uint32(a2) {
		p3 = fz
		goto mM
	}
	fA = fz
	jI = Ix
	goto eP
eQ:
	m.StepsLeft = b - 1
	Iz = Fn5882(m, J, fA)
	a = m.M
	b = m.StepsLeft
	IA = m.G1
	if IA == 1 {
		d = ar
		e = fA
		f = c2
		g = jI
		h = J
		i = a2
		j = b5
		k = b6
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 54
		goto a
	}
	p4 = Iz
	goto eR
eS:
	p5 = J + 16
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	p6 = 0
	p7 = base.B2i32(IC&32 == p6)
	if p7 == p6 {
		goto mN
	}
	jJ = p5
mO:
	p8 = p7
	p9 = c2 + jJ
	qa = jJ
	goto eT
mN:
	ID = *(*int32)(unsafe.Add(a, uint32(p5)))
	jJ = ID
	goto mO
eV:
	IF = 0
	*(*uint8)(unsafe.Add(a, uint32(fB+1))) = uint8(IF)
	fD = base.B2i32(uint32(v) <= uint32(ar))
	goto eW
eX:
	if fD != 0 {
		kh = ar
		ki = jK
		gl = fD
		gm = jL
		a5 = J
		gn = a2
		bf = fB
		bg = fC
		gp = w
		gq = aK
		cf = c
		gr = aL
		gs = v
		gt = aM
		gu = aN
		gv = x
		gw = aO
		goto y
	}
	qb = ar
	qc = fC
	qd = J + 16
	goto eY
e0:
	II = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	c3 = II - 46
	ae = fE
	goto e1
e2:
	switch c3 {
	case 0:
	case 1:
		qM = c3
		bc = ay
		fU = fF
		bd = ae
		jY = ba
		goto fe
	default:
		q8 = c3
		f0 = Q
		f1 = ay
		f2 = fF
		cc = ae
		f3 = K
		f4 = N
		f5 = I
		f6 = ba
		f7 = ad
		goto fy
	}
	b7 = ae + 1
	IK = base.B2i32(ay != ae)
	if ay != ae {
		V = b7
		af = Q
		S = ay
		be = IK
		aD = ae
		ag = K
		ah = N
		aP = I
		an = ba
		ao = ad
		goto b
	}
	qf = base.B2i32(b7 != aA)
	if qf != 0 {
		IL = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
		c4 = b7
		c5 = IL - 46
		goto e3
	}
	V = b7
	af = Q
	S = b7
	be = qf
	aD = ae
	ag = K
	ah = N
	aP = I
	an = ba
	ao = ad
	goto b
e4:
	switch c5 {
	case 0:
	case 1:
		qJ = c4
		qK = ay
		jW = c5
		fT = ae
		jX = ba
		goto fc
	default:
		V = c4
		af = Q
		S = ay
		be = c5
		aD = ae
		ag = K
		ah = N
		aP = I
		an = ba
		ao = ad
		goto b
	}
	fG = ae + 2
	qg = base.B2i32(aA == fG)
	if qg == 0 {
		goto mP
	}
	qj = qg
mQ:
	qk = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(qk)
	fH = base.B2i32(aC == qk)
	fI = qj
	b8 = fG
	goto e5
mP:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	qi = base.B2i32(qh != 47)
	if qh != 47 {
		V = c4
		af = Q
		S = ay
		be = qi
		aD = ae
		ag = K
		ah = N
		aP = I
		an = fG
		ao = ad
		goto b
	}
	qj = qi
	goto mQ
e6:
	b9 = K - 1
	fJ = K - 2
	ql = fI
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IO = base.B2i32(uint32(b9) < uint32(I))
	if uint32(b9) < uint32(I) {
		c8 = b9
		c9 = IO
		da = ql
		db = fJ
		goto i
	}
	qm = 1
	qn = fJ - qm
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	fK = base.B2i32(qo == 47)
	if qo == 47 {
		b9 = b9 - qm
		fJ = qn
		ql = fK
		goto mR
	}
	qp = qn
	ca = fJ
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IP = base.B2i32(uint32(ca) < uint32(I))
	if uint32(ca) < uint32(I) {
		c8 = IP
		c9 = qp
		da = fK
		db = ca
		goto i
	}
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	c6 = ca - 1
	if IQ != 47 {
		qp = c6
		ca = c6
		goto mS
	}
	c7 = c6 + 1
mT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IR = base.B2i32(uint32(c7) <= uint32(I))
	if uint32(c7) <= uint32(I) {
		bD = c7
		qH = IR
		fR = fK
		fS = c6
		goto e9
	}
	fL = c7 - 1
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	IS = base.B2i32(qq == 47)
	if qq == 47 {
		c7 = fL
		goto mT
	}
	f9 = fL
	ga = Q
	gb = IS
	gc = fK
	gd = c6
	ge = fL + 1
	gf = N
	gg = I
	cd = b8
	gh = ad
	goto j
e7:
	fM = 0
	IU = m.G1
	if IU == 2 {
		goto mU
	}
	jM = I
	bB = K
	jN = az
	qr = fM
	qs = fM
	qt = fM
	jO = 1
mV:
	I6 = m.G1
	if I6 == 2 {
		goto mW
	}
	qu = fM
mX:
	Jd = m.G1
	if Jd == 0 {
		goto mY
	}
	jP = qr
	jQ = qs
mZ:
	Je = m.G1
	if Je == 0 {
		goto m0
	}
	qv = jQ
m1:
	bb = jM
	qw = jP
	fN = qv
	qx = qt
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jf = m.G1
	if Jf == 0 {
		goto m3
	}
	jR = qw
m4:
	Jh = m.G1
	if Jh == 0 {
		goto m5
	}
	jS = jR
	fP = qx
m6:
	Jj = m.G1
	if fP != 0 {
		goto m7
	}
	qA = 1
m8:
	jT = 0
	Jk = m.G1
	if base.B2i32(Jk == jT)|base.B2i32(qu == jT) != 0 {
		goto m9
	}
	qB = jT
na:
	if qB != 0 {
		goto nb
	}
	qC = jS
nc:
	Jn = m.G1
	if Jn != 0 {
		goto nd
	}
	qD = qC + bb
ne:
	jU = fN
	qE = fP
	fQ = qD
nf:
	Jo = m.G1
	if Jo == 0 {
		goto ng
	}
nh:
	jV = jU
ag:
	Jq = m.G1
	if Jq == 0 {
		goto ni
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	JA = m.G1
	if JA == 1 {
		d = fH
		e = Q
		f = ay
		g = fI
		h = R
		i = ae
		j = K
		k = N
		l = I
		n = a4
		o = az
		p = aA
		q = b8
		r = aB
		s = aC
		t = ad
		u = 55
		goto a
	}
	qG = qF
	goto e8
mU:
	IV = m.G2
	IW = m.G2
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	*(*int32)(unsafe.Add(a, uint32(IV))) = IX - 28
	IY = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(IY)))
	IZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	I0 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	I1 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	I2 = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	I3 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	I4 = *(*int32)(unsafe.Add(a, uint32(bA)+24))
	I5 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	jM = IZ
	bB = I5
	jN = I1
	qr = I2
	qs = I3
	qt = I4
	jO = I0
	goto mV
nj:
	Jr = m.G2
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	*(*int32)(unsafe.Add(a, uint32(Js))) = 0
	Jt = m.G2
	Ju = m.G2
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = Jv + 4
	Jw = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(Jw)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bb
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = jO
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = jN
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = jS
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = fN
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = fP
	Jx = m.G2
	Jy = m.G2
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	*(*int32)(unsafe.Add(a, uint32(Jx))) = Jz + 28
	qF = 0
	goto ah
mW:
	I7 = m.G2
	I8 = m.G2
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	*(*int32)(unsafe.Add(a, uint32(I7))) = I9 - 4
	Ja = m.G2
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	qu = Jc
	goto mX
mY:
	jP = base.B2i32(uint32(bB) <= uint32(jM))
	jQ = 0
	goto mZ
m0:
	if jP != 0 {
		jV = jQ
		goto ag
	}
	qv = 0
	goto m1
m3:
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	jR = base.B2i32(Jg != 47)
	goto m4
m5:
	if jR != 0 {
		jS = 1
		fP = base.B2i32(jO == 0)
		goto m6
	}
	fO = bb + 1
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bB) <= uint32(fO) {
		jV = fN
		goto ag
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	qz = fO + 1
	Ji = base.B2i32(qy == 47)
	if qy == 47 {
		fO = qz
		goto nk
	}
	jU = bb
	qE = Ji
	fQ = qz - 1
	goto nf
m7:
	qA = Jj
	goto m8
m9:
	qB = qA
	goto na
nb:
	m.StepsLeft = b - 1
	Jl = Fn1959(m, bb, bB, jN)
	a = m.M
	b = m.StepsLeft
	Jm = m.G1
	if Jm == 1 {
		goto nj
	}
	qC = Jl
	goto nc
nd:
	qD = bb
	goto ne
ng:
	Jp = base.B2i32(uint32(fQ) < uint32(bB))
	if uint32(fQ) < uint32(bB) {
		bb = fQ
		qw = Jp
		fN = jU
		qx = qE
		goto m2
	}
	goto nh
ni:
	qF = jV
	goto ah
fa:
	qI = base.B2i32(bD == 0)
	if bD == 0 {
		c8 = bD
		c9 = qI
		da = fR
		db = fS
		goto i
	}
	f9 = bD
	ga = Q
	gb = qI
	gc = fR
	gd = fS
	ge = bD
	gf = N
	gg = I
	cd = b8
	gh = ad
	goto j
fb:
	JD = 47
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(JD)
	f9 = c8
	ga = Q
	gb = c9
	gc = da
	gd = db
	ge = K
	gf = N
	gg = I
	cd = b8
	gh = ad
	goto j
fd:
	qL = fT + 2
	V = qL
	af = Q
	S = qL
	be = jW
	aD = fT
	ag = K
	ah = N
	aP = I
	an = jX
	ao = ad
	goto b
ff:
	fV = qM
	goto fg
fh:
	if fV != 0 {
		q5 = fV
		j2 = Q
		q6 = bc
		j3 = fU
		j4 = K
		j5 = N
		j6 = I
		j7 = jY
		j8 = ad
		goto fw
	}
	qN = K - N
	dc = qN + 1
	dd = qN
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn5915(m, R, dc)
	a = m.M
	b = m.StepsLeft
	JI = m.G1
	if JI == 1 {
		d = dc
		e = Q
		f = bc
		g = fU
		h = R
		i = bd
		j = K
		k = N
		l = I
		n = a4
		o = az
		p = aA
		q = dd
		r = aB
		s = aC
		t = ad
		u = 56
		goto a
	}
	goto fk
fl:
	qO = bd - bc
	qP = qO + dc
	de = qP
	cb = qO
	fW = base.B2i32(uint32(Q) <= uint32(qP))
	goto fm
fn:
	if fW == 0 {
		goto nl
	}
	qQ = Q
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = qQ << 1
	JL = base.B2i32(uint32(fX) <= uint32(de))
	if uint32(fX) <= uint32(de) {
		qQ = fX
		goto nm
	}
	fY = fX
	jZ = JL
	goto fo
nl:
	fZ = N
	qU = Q
	j1 = K
	goto ft
fp:
	m.StepsLeft = b - 1
	JN = Fn5882(m, R, fY)
	a = m.M
	b = m.StepsLeft
	JO = m.G1
	if JO == 1 {
		d = de
		e = fY
		f = bc
		g = cb
		h = R
		i = bd
		j = jZ
		k = N
		l = I
		n = a4
		o = az
		p = aA
		q = dd
		r = aB
		s = aC
		t = fW
		u = 57
		goto a
	}
	qR = JN
	goto fq
fr:
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if JQ&32 != 0 {
		goto nn
	}
	j0 = aB
no:
	qS = j0
	qT = j0 + dd
	goto fs
nn:
	JR = *(*int32)(unsafe.Add(a, uint32(aB)))
	j0 = JR
	goto no
fu:
	qV = j1 + 1
	qW = 0
	qX = base.B2i32(cb == qW)
	if qX == qW {
		goto np
	}
nq:
	qY = cb + qV
	JT = 47
	*(*uint8)(unsafe.Add(a, uint32(qY))) = uint8(JT)
	qZ = I - N
	q0 = qZ
	q1 = qY
	q2 = fZ
	q3 = qZ + fZ
	q4 = qX
	goto fv
np:
	base.MemoryCopy(m, qV, bc, cb)
	goto nq
fx:
	q7 = bd + 1
	V = q7
	af = j2
	S = q7
	be = j3
	aD = bd
	ag = j4
	ah = j5
	aP = j6
	an = j7
	ao = j8
	goto b
fz:
	f8 = q8
	goto fA
fB:
	q9 = JW
	goto fC
fD:
	JX = m.G1
	if base.B2i32(JX == 0)|base.B2i32(a3 == 58) != 0 {
		goto nr
	}
	ra = f8
ns:
	j9 = ra
	goto fE
nr:
	m.StepsLeft = b - 1
	JY = Fn1959(m, cc, aA, az)
	a = m.M
	b = m.StepsLeft
	JZ = m.G1
	if JZ == 1 {
		d = f8
		e = f0
		f = f1
		g = f2
		h = R
		i = cc
		j = f3
		k = f4
		l = f5
		n = a4
		o = az
		p = aA
		q = f6
		r = aB
		s = aC
		t = f7
		u = 58
		goto a
	}
	ra = JY
	goto ns
fF:
	V = j9 + cc
	af = f0
	S = f1
	be = f2
	aD = cc
	ag = f3
	ah = f4
	aP = f5
	an = f6
	ao = f7
	goto b
fG:
	rb = cd
	rc = cd
	goto fH
fI:
	rd = base.B2i32(uint32(V) < uint32(aA))
	if uint32(V) < uint32(aA) {
		fE = V
		Q = af
		ay = S
		fF = rd
		qe = aD
		K = ag
		N = ah
		I = aP
		ba = an
		ad = ao
		goto eZ
	}
	re = rd
	goto fJ
fK:
	rf = base.B2i32(uint32(V) <= uint32(S))
	if uint32(V) <= uint32(S) {
		kh = V
		ki = af
		gl = S
		gm = rf
		a5 = R
		gn = aD
		bf = ag
		bg = ah
		gp = a3
		gq = aP
		cf = a4
		gr = az
		gs = aA
		gt = an
		gu = aB
		gv = aC
		gw = ao
		goto y
	}
	rg = ag - ah
	ka = rf
	ce = rg
	bE = rg + 1
	goto fL
fM:
	m.StepsLeft = b - 1
	Fn5915(m, R, bE)
	a = m.M
	b = m.StepsLeft
	J5 = m.G1
	if J5 == 1 {
		d = V
		e = af
		f = S
		g = ka
		h = R
		i = aD
		j = ag
		k = ah
		l = ce
		n = a4
		o = az
		p = bE
		q = an
		r = aB
		s = aC
		t = ao
		u = 59
		goto a
	}
	goto fN
fO:
	rh = V - S
	ri = bE + rh
	df = ri
	dg = base.B2i32(uint32(ri) < uint32(af))
	bF = rh
	goto fP
fQ:
	if dg != 0 {
		rr = df
		rs = af
		kd = ag
		gj = ah
		goto fW
	}
	rj = af
nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = rj << 1
	if uint32(kb) <= uint32(df) {
		rj = kb
		goto nt
	}
	gi = kb
	goto fR
fS:
	m.StepsLeft = b - 1
	J9 = Fn5882(m, R, gi)
	a = m.M
	b = m.StepsLeft
	Ka = m.G1
	if Ka == 1 {
		d = df
		e = gi
		f = S
		g = dg
		h = R
		i = bF
		j = ag
		k = ah
		l = ce
		n = a4
		o = az
		p = bE
		q = an
		r = aB
		s = aC
		t = ao
		u = 60
		goto a
	}
	rk = J9
	goto fT
fU:
	rl = R + 16
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	rm = 0
	rn = base.B2i32(Kc&32 == rm)
	if rn == rm {
		goto nu
	}
	kc = rl
nv:
	ro = rn
	rp = kc + ce
	rq = kc
	goto fV
nu:
	Kd = *(*int32)(unsafe.Add(a, uint32(rl)))
	kc = Kd
	goto nv
fX:
	ke = kd + 1
	if bF != 0 {
		goto nw
	}
nx:
	rt = ke + bF
	gk = rt - gj
	kf = ke
	kg = rt
	goto fY
nw:
	base.MemoryCopy(m, ke, S, bF)
	goto nx
fZ:
	m.StepsLeft = b - 1
	Fn5915(m, R, gk)
	a = m.M
	b = m.StepsLeft
	Kg = m.G1
	if Kg == 1 {
		d = gk
		e = kf
		f = S
		g = dg
		h = R
		i = bF
		j = kg
		k = gj
		l = ce
		n = a4
		o = az
		p = bE
		q = an
		r = aB
		s = aC
		t = ao
		u = 61
		goto a
	}
	goto f0
f1:
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	kj = bf + base.B2i32(Ki != 0)
	if uint32(kj) <= uint32(bg) {
		goto ny
	}
	gx = bg
nz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	if Kj != 47 {
		gy = gx
		goto ai
	}
	ru = gx + 1
	if ru != kj {
		gx = ru
		goto nz
	}
	gy = kj
ai:
	gz = bf + base.B2i32(bf == gy-1) - bg
	kk = gy
	goto f2
ny:
	gy = bg
	goto ai
f3:
	m.StepsLeft = b - 1
	Fn5915(m, a5, gz)
	a = m.M
	b = m.StepsLeft
	Kl = m.G1
	if Kl == 1 {
		d = gz
		e = kk
		f = gl
		g = gm
		h = a5
		i = gn
		j = bf
		k = bg
		l = gq
		n = cf
		o = gr
		p = gs
		q = gt
		r = gu
		s = gv
		t = gw
		u = 62
		goto a
	}
	goto f4
f5:
	Kn = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	kl = Kn
	goto f6
f7:
	m.StepsLeft = b - 1
	Kp = Fn1953(m, kl, a5)
	a = m.M
	b = m.StepsLeft
	Kq = m.G1
	if Kq == 1 {
		d = kl
		e = kk
		f = gl
		g = gm
		h = a5
		i = gn
		j = bf
		k = bg
		l = gq
		n = cf
		o = gr
		p = gs
		q = gt
		r = gu
		s = gv
		t = gw
		u = 63
		goto a
	}
	goto f8
f9:
	Ks = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ks & -3145729
	m.G0 = cf + 32
	m.StepsLeft = b
	return a5
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, tu, tv, tw, tx, ty, V, tz, tA, tB, tC, tD, tE, tF, tG, tH int32
	var tI, tJ, tK, tL, tM, tN, tO, H, G, B, T, y, Q, d, e, mi int32
	var h5, mj, h6, C, D, E, z, tP, tQ, tR, tS, tT, tU, tV, x, tW int32
	var tX, bV, mk, ev, c, tY, ml, R, F, A, tZ, t0, mm, h7, t1, t2 int32
	var t3, t4, t5, h8, t6, t7, t8, h9, mn, mo, t9, ua, ub, uc, ud, ue int32
	var uf, mp, ug, ia, uh, ui, uj, ew, ib, ic, uk, mq, ul, um, ex, un int32
	var uo, up, uq, ur, us, ut, uu, id, uv, uw, ux, ie, uy, ig, uz, ih int32
	var uA, ey, uB, uC, uD, uE, uF, ez, uG, uH, uI, uJ, cM, mr, ms, mt int32
	var uK, uL, uM, uN, uO, uP, uQ, ii, uR, ij, uS, uT, uU, eA, ik, il int32
	var uV, mu, uW, uX, im, uY, uZ, eB, u0, mv, u1, mw, u2, mx, u3, my int32
	var mz, mA, u4, u5, u6, u7, u8, u9, eC, va, vb, vc, mB, mC, vd, in int32
	var ve, io, vf, vg, vh, vi, vj, vk, vl, vm, ip, vn, vo, vp, vq, vr int32
	var vs, vt, mD, vu, iq, mE, eD, vv, mF, vw, vx, mG, vy, vz, vA, vB int32
	var vC, vD, mH, vE, vF, vG, vH, vI, ir, vJ, is, vK, it, vL, iu, vM int32
	var vN, vO, vP, vQ, iv, vR, vS, vT, bW, mI, mJ, vU, vV, vW, vX, vY int32
	var vZ, v0, iw, v1, v2, v3, eE, ix, v4, mK, v5, v6, cN, v7, v8, v9 int32
	var mL, mM, wa, wb, mN, wc, mO, mP, wd, mQ, mR, we, wf, wg, wh, wi int32
	var wj, iy, wk, wl, wm, mS, wn, iz, wo, iA, wp, wq, wr, ws, wt, wu int32
	var mT, wv, eF, ww, wx, wy, wz, wA, wB, wC, mU, wD, wE, mV, iB, wF int32
	var mW, wG, wH, mX, wI, wJ, wK, wL, wM, wN, wO, mY, wP, wQ, wR, mZ int32
	var wS, iC, wT, iD, wU, eG, wV, wW, wX, wY, wZ, eH, w0, w1, w2, w3 int32
	var bf, m0, m1, m2, w4, w5, w6, w7, w8, w9, xa, iE, xb, xc, xd, xe int32
	var eI, iF, iG, xf, m3, xg, xh, cO, xi, xj, xk, m4, m5, xl, xm, m6 int32
	var xn, m7, m8, xo, m9, na, xp, xq, xr, xs, xt, xu, eJ, xv, xw, xx int32
	var nb, xy, iH, xz, iI, xA, xB, xC, iJ, xD, iK, xE, xF, xG, xH, xI int32
	var xJ, xK, xL, iL, xM, xN, xO, xP, xQ, xR, xS, nc, xT, xU, eK, xV int32
	var nd, xW, xX, ne, xY, xZ, x0, x1, x2, x3, nf, x4, x5, x6, x7, x8 int32
	var ng, x9, iM, ya, nh, yb, iN, eL, eM, yc, yd, ni, nj, ye, nk, yf int32
	var nl, nm, iO, eN, yg, nn, yh, yi, bX, yj, no, np, iP, nq, nr, ns int32
	var nt, nu, nv, yk, nw, ap, am, aq, ar, as, yl, eO, ym, yn, yo, eP int32
	var yp, yq, nx, ny, nz, nA, nB, nC, nD, yr, nE, bg, eQ, aX, nF, cP int32
	var eR, ys, eS, yt, yu, yv, eT, yw, yx, nG, eU, iQ, eV, yy, yz, yA int32
	var eW, eX, yB, nH, nI, yC, yD, cQ, yE, nJ, nK, iR, nL, nM, nN, nO int32
	var nP, nQ, nR, nS, nT, yF, bh, iS, iT, bY, iU, iV, cR, yG, iW, yH int32
	var yI, yJ, yK, yL, iX, yM, yN, yO, iY, nU, nV, yP, yQ, yR, yS, yT int32
	var yU, yV, iZ, yW, i0, yX, yY, yZ, eY, eZ, i1, y0, nW, y1, y2, cS int32
	var y3, y4, y5, nX, nY, y6, y7, nZ, y8, y9, n0, n1, za, zb, zc, zd int32
	var ze, zf, i2, zg, zh, zi, n2, zj, aH, zk, zl, zm, e0, e1, e2, cT int32
	var zn, n3, zo, zp, bZ, zq, n4, n5, i3, e3, i4, i5, zr, i6, i7, zs int32
	var zt, i8, zu, aY, e4, n6, n7, aZ, n8, i9, cU, zv, n9, zw, e5, bi int32
	var e6, b0, e7, zx, oa, zy, zz, cV, zA, ja, ob, zB, zC, e8, e9, fa int32
	var a0, zD, oc, zE, zF, cW, zG, od, oe, zH, zI, fb, fc, jb, zJ, of int32
	var og, zK, zL, cX, zM, oh, aI, bj, jc, jd, bk, cY, cZ, je, bl, zN int32
	var b1, zO, zP, zQ, zR, zS, c0, zT, zU, zV, zW, zX, oi, oj, ok, jf int32
	var fd, zY, zZ, z0, z1, z2, z3, z4, fe, z5, z6, ol, z7, z8, c1, ff int32
	var fg, z9, om, Aa, on, Ab, Ac, jg, Ad, fh, Ae, oo, fi, Af, Ag, op int32
	var Ah, c2, Ai, oq, or, jh, ji, Aj, Ak, Al, os, Am, ot, An, jj, jk int32
	var jl, jm, Ao, Ap, Aq, Ar, As, At, c3, Au, Av, Aw, ou, Ax, ad, Ay int32
	var c4, a1, Az, AA, jn, jo, AB, AC, c5, AD, AE, AF, AG, AH, AI, AJ int32
	var AK, fj, AL, AM, AN, AO, AP, AQ, AR, AS, ov, AT, AU, AV, AW, AX int32
	var AY, AZ, ow, A0, A1, A2, A3, A4, ox, A5, oy, A6, A7, A8, fk, fl int32
	var fm, c6, A9, oz, Ba, Bb, b2, Bc, oA, oB, jp, fn, jq, jr, Bd, Be int32
	var Bf, Bg, aJ, a2, aK, aL, aM, fo, js, jt, oC, Bh, aN, Bi, b3, Bj int32
	var Bk, Bl, Bm, Bn, c7, Bo, Bp, Bq, Br, Bs, oD, oE, oF, ju, fp, Bt int32
	var Bu, Bv, Bw, Bx, By, Bz, fq, BA, BB, oG, BC, BD, c8, fr, fs, BE int32
	var oH, BF, oI, BG, BH, jv, BI, ft, BJ, oJ, fu, BK, BL, oK, BM, c9 int32
	var BN, oL, oM, jw, jx, BO, BP, BQ, oN, BR, oO, BS, jy, jz, jA, jB int32
	var BT, BU, BV, BW, BX, BY, da, BZ, B0, B1, oP, B2, oQ, B3, oR, oS int32
	var a3, an, jC, jD, jE, B4, B5, db, B6, dc, a4, a5, B7, B8, B9, jF int32
	var Ca, fv, Cb, dd, oT, oU, jG, fw, Cc, Cd, Ce, jH, Cf, oV, oW, Cg int32
	var b4, de, a6, a7, Ch, Ci, oX, df, b5, Cj, oY, Ck, Cl, Cm, jI, Cn int32
	var jJ, Co, Cp, Cq, oZ, Cr, o0, fx, b6, b7, b8, b9, Cs, jK, jL, jM int32
	var jN, Ct, W, ai, X, Y, Z, bm, o1, dg, jO, jP, ca, cb, Cu, o2 int32
	var Cv, jQ, jR, o3, o4, fy, o5, o6, o7, Cw, jS, o8, o9, jT, fz, fA int32
	var Cx, pa, Cy, Cz, CA, CB, CC, CD, CE, pb, CF, CG, CH, CI, CJ, CK int32
	var CL, pc, CM, CN, fB, CO, pd, CP, CQ, jU, CR, CS, CT, CU, CV, CW int32
	var pe, CX, CY, CZ, C0, C1, pf, C2, jV, C3, fC, pg, at, ph, pi, fD int32
	var aE, pj, pk, pl, pm, pn, C4, po, pp, C5, pq, C6, C7, fE, a8, au int32
	var cc, cd, av, C8, C9, Da, fF, Db, Dc, Dd, fG, De, pr, jW, Df, jX int32
	var Dg, Dh, Di, Dj, Dk, jY, Dl, Dm, Dn, ae, ps, dh, Do, Dp, Dq, Dr int32
	var Ds, Dt, Du, di, Dv, dj, Dw, fH, fI, fJ, Dx, pt, Dy, pu, Dz, DA int32
	var DB, pv, ce, DC, DD, fK, pw, DE, px, DF, DG, DH, py, DI, fL, fM int32
	var DJ, pz, DK, DL, DM, fN, fO, DN, DO, DP, fP, fQ, fR, DQ, DR, DS int32
	var DT, DU, DV, jZ, DW, DX, DY, fS, DZ, pA, D0, pB, j0, aj, D1, fT int32
	var aO, aP, D2, D3, D4, fU, D5, D6, D7, bn, fV, D8, pC, fW, D9, j1 int32
	var Ea, Eb, Ec, Ed, Ee, j2, Ef, Eg, Eh, af, pD, dk, Ei, Ej, Ek, El int32
	var Em, En, Eo, dl, Ep, dm, Eq, fX, fY, fZ, Er, pE, Es, pF, Et, Eu int32
	var Ev, pG, cf, Ew, Ex, f0, pH, Ey, pI, Ez, EA, EB, pJ, EC, f1, f2 int32
	var ED, pK, EE, EF, EG, f3, f4, EH, EI, EJ, f5, f6, f7, EK, EL, EM int32
	var EN, EO, EP, j3, EQ, ER, ES, f8, ET, j4, EU, dn, f9, EV, EW, pL int32
	var cg, ga, EX, gb, pM, do, gc, EY, EZ, E0, j5, E1, gd, ge, gf, E2 int32
	var j6, E3, E4, E5, E6, E7, j7, E8, E9, Fa, ag, pN, dp, Fb, Fc, Fd int32
	var Fe, Ff, Fg, Fh, dq, Fi, dr, Fj, gg, gh, gi, Fk, pO, Fl, pP, Fm int32
	var Fn, Fo, pQ, ch, Fp, Fq, gj, pR, Fr, pS, Fs, Ft, Fu, pT, Fv, gk int32
	var gl, Fw, pU, Fx, Fy, Fz, gm, gn, FA, FB, FC, gp, gq, gr, FD, FE int32
	var FF, FG, FH, FI, j8, FJ, FK, FL, gs, FM, pV, FN, pW, gt, ds, dt int32
	var du, FO, FP, j9, pX, ci, cj, ck, cl, cm, cn, co, bo, cp, cq, cr int32
	var cs, ct, FQ, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var FR, ak, I, dv, U, J, dw, dx, ah, K, L, N, O, P, FS, gu int32
	var FT, FU, pY, dy, S, aQ, FV, gv, gw, FW, cu, FX, FY, FZ, F0, F1 int32
	var dz, F2, F3, F4, F5, F6, pZ, p0, p1, kn, gx, F7, F8, F9, Ga, Gb int32
	var Gc, Gd, gy, Ge, Gf, p2, Gg, Gh, dA, gz, gA, Gi, p3, Gj, p4, Gk int32
	var Gl, ko, Gm, gB, Gn, p5, gC, Go, Gp, p6, Gq, dB, Gr, p7, p8, kp int32
	var kq, Gs, Gt, Gu, p9, Gv, qa, Gw, kr, ks, kt, ku, Gx, Gy, Gz, GA int32
	var GB, GC, dC, GD, GE, GF, qb, GG, kv, GH, qc, qd, GI, cv, qe, gD int32
	var GJ, kw, dD, GK, kx, qf, GL, GM, ky, qg, GN, GO, kz, qh, GP, GQ int32
	var qi, gE, GR, kA, qj, kB, kC, GS, qk, ql, GT, GU, GV, GW, GX, kD int32
	var GY, GZ, G3, gF, kE, qm, G4, G5, G6, G7, G8, G9, Ha, qn, Hb, Hc int32
	var kF, Hd, qo, qp, He, Hf, qq, Hg, Hh, Hi, Hj, Hk, Hl, Hm, kG, Hn int32
	var Ho, Hp, qr, Hq, dE, Hr, kH, gG, Hs, kI, dF, Ht, kJ, qs, Hu, Hv int32
	var kK, qt, Hw, Hx, kL, qu, Hy, Hz, qv, gH, HA, kM, qw, gI, HB, kN int32
	var HC, HD, HE, HF, HG, kO, HH, HI, HJ, kP, aR, qx, HK, HL, HM, HN int32
	var HO, HP, HQ, kQ, HR, HS, kR, qy, gJ, HT, HU, HV, qz, HW, HX, kS int32
	var HY, gK, HZ, H0, qA, H1, qB, H2, qC, qD, H3, H4, H5, H6, H7, H8 int32
	var kT, H9, Ia, Ib, qE, Ic, kU, Id, dG, a9, Ie, kV, If, Ig, Ih, Ii int32
	var Ij, qF, Ik, Il, qG, qH, Im, In, Io, Ip, Iq, Ir, Is, qI, It, Iu int32
	var qJ, Iv, qK, gL, dH, Iw, Ix, qL, Iy, Iz, IA, IB, IC, ID, IE, IF int32
	var IG, qM, IH, II, IJ, qN, IK, gM, IL, IM, IN, IO, gN, qO, kW, IP int32
	var qP, IQ, kX, cw, IR, cx, IS, IT, IU, IV, IW, dI, IX, IY, IZ, I0 int32
	var I1, qQ, qR, qS, kY, gO, I2, I3, I4, I5, I6, I7, I8, gP, I9, Ja int32
	var qT, Jb, Jc, dJ, gQ, gR, Jd, qU, Je, qV, Jf, Jg, kZ, Jh, gS, Ji int32
	var qW, gT, Jj, Jk, qX, Jl, dK, Jm, qY, qZ, k0, k1, Jn, Jo, Jp, q0 int32
	var Jq, q1, Jr, k2, k3, k4, k5, Js, Jt, Ju, Jv, Jw, Jx, dL, Jy, Jz int32
	var JA, q2, JB, k6, JC, q3, q4, aS, q5, q6, az, q7, aw, q8, JD, JE int32
	var q9, gU, aA, JF, JG, JH, k7, gV, JI, k8, dM, JJ, k9, ra, JK, JL int32
	var la, rb, JM, JN, lb, rc, JO, JP, rd, gW, JQ, lc, re, gX, JR, JS int32
	var JT, gY, JU, gZ, JV, JW, JX, JY, JZ, ld, J0, J1, J2, g0, le, rf int32
	var J3, J4, J5, J6, J7, J8, J9, rg, Ka, Kb, lf, Kc, rh, ri, Kd, Ke int32
	var rj, Kf, Kg, Kh, Ki, Kj, Kk, Kl, lg, Km, Kn, Ko, rk, Kp, lh, Kq int32
	var rl, g1, Kr, li, g2, Ks, lj, dN, Kt, lk, rm, Ku, Kv, ll, rn, Kw int32
	var Kx, lm, ro, Ky, Kz, rp, g3, KA, ln, rq, g4, KB, KC, KD, rr, KE int32
	var lo, lp, rs, rt, g5, g6, lq, KF, ru, KG, KH, KI, KJ, KK, lr, KL int32
	var KM, KN, g7, ls, rv, KO, KP, KQ, KR, KS, KT, KU, rw, KV, KW, lt int32
	var KX, rx, ry, KY, KZ, rz, K0, K1, K2, K3, K4, K5, K6, lu, K7, K8 int32
	var K9, rA, La, lv, Lb, g8, lw, lx, ly, rB, lz, Lc, g9, Ld, Le, Lf int32
	var lA, Lg, bp, dO, rC, ha, ba, hb, rD, hc, hd, he, hf, hg, hh, Lh int32
	var rE, dP, cy, Li, Lj, Lk, rF, dQ, dR, dS, Ll, rG, Lm, Ln, lB, Lo int32
	var rH, rI, dT, rJ, Lp, Lq, Lr, Ls, rK, hi, hj, hk, Lt, rL, Lu, Lv int32
	var rM, rN, rO, dU, rP, Lw, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ int32
	var Lx, r0, r1, r2, r3, r4, Ly, Lz, aT, bq, r5, hl, ax, cz, r6, hm int32
	var cA, cB, cC, cD, cE, LA, r7, dV, cF, LB, LC, LD, r8, dW, dX, dY int32
	var LE, r9, LF, LG, lC, LH, sa, sb, hn, sc, LI, LJ, LK, LL, sd, ho int32
	var hp, hq, LM, se, LN, LO, sf, sg, sh, dZ, si, LP, lD, sj, sk, sl int32
	var sm, hr, hs, lE, LQ, d0, LR, LS, LT, aU, d1, lF, lG, d2, br, bs int32
	var bt, lH, ht, bu, aV, bv, bw, bx, by, bz, LU, LV, LW, aB, LX, LY int32
	var sn, hu, bA, lI, hv, LZ, so, L0, L2, bb, L6, hw, d3, sp, L9, lJ int32
	var lK, lL, lM, Ma, Mb, hx, hy, hz, hA, hB, hC, d4, d5, hD, d6, hE int32
	var d7, hF, hG, hH, hI, hJ, Mc, sq, sr, ss, st, lN, su, sv, sw, sx int32
	var sy, sz, sA, sB, sC, sD, sE, sF, sG, Md, hK, hL, Me, lO, d8, Mf int32
	var lP, sH, Mg, Mh, lQ, sI, Mi, Mj, lR, sJ, Mk, Ml, sK, hM, Mm, lS int32
	var sL, sM, sN, bB, bC, hN, cG, bD, bE, bF, bG, aW, bc, bH, bI, bJ int32
	var bK, bL, bM, bN, Mn, Mo, Mp, lT, Mq, d9, Mr, Ms, Mt, Mu, Mv, lU int32
	var Mw, Mx, My, al, sO, sP, Mz, MA, MB, MC, MD, ME, MF, hO, MG, MH int32
	var sQ, lV, MI, sR, hP, hQ, cH, sS, MJ, MK, sT, sU, lW, ML, sV, MM int32
	var MN, sW, MO, MP, MQ, MR, hR, sX, hS, hT, MS, lX, sY, MT, sZ, MU int32
	var MV, MW, lY, MX, MY, MZ, M0, M1, M2, lZ, M3, M4, M5, s0, M6, ea int32
	var M7, s1, s2, M8, M9, Na, Nb, Nc, l8, Nd, Ne, Nf, hU, l9, s3, Ng int32
	var Nh, Ni, Nj, Nk, Nl, Nm, s4, Nn, No, ma, Np, s5, s6, Nq, Nr, s7 int32
	var Ns, Nt, Nu, Nv, Nw, Nx, Ny, mb, Nz, NA, NB, s8, NC, hV, ND, NE int32
	var NF, s9, eb, ec, ed, ee, cI, ef, eg, eh, cJ, ei, ej, ek, el, em int32
	var en, eo, ep, NG, NH, NI, ta, NJ, NK, tb, ay, aF, aC, tc, aD, td int32
	var bd, be, te, mc, bO, ao, bP, bQ, bR, bS, bT, NL, tf, NM, hW, eq int32
	var hX, hY, NN, tg, NO, NP, er, NQ, md, th, ti, me, hZ, bU, NR, NS int32
	var NT, mf, NU, NV, NW, h0, cK, h1, NX, tj, NY, NZ, cL, N0, tk, es int32
	var N1, N2, N3, N4, N5, N6, N7, et, eu, h2, N8, tl, N9, Oa, Ob, mg int32
	var Oc, h3, Od, tm, Oe, Of, h4, Og, tn, to, tp, tq, aa, ab, Oh, f int32
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var Oi, Oj, Ok, Ol, Om, On, ac, Oo, Op, Oq int32
	var Or, tr, ts, tt, mh float64
	_ = y7
	aG = 0
	tu = m.G1
	if tu == 2 {
		goto au
	}
	H = l0
	G = l1
	B = l2
	T = l3
	y = l4
	Q = l5
	d = l6
	e = l7
	mi = aG
	h5 = aG
	mj = aG
	h6 = aG
	C = aG
	D = aG
	E = aG
	z = aG
av:
	tP = m.G1
	if tP == 2 {
		goto aw
	}
	x = aG
ax:
	tW = m.G1
	if tW == 0 {
		goto ay
	}
	ev = mi
	c = mj
az:
	tY = m.G1
	if tY == 0 {
		goto aA
	}
	R = ev
	F = h5
	A = h6
aB:
	tZ = m.G1
	if tZ == 0 {
		goto aC
	}
aD:
	t0 = m.G1
	mm = 0
	if base.B2i32(t0 == mm)|base.B2i32(x == mm) != 0 {
		goto aE
	}
	ig = R
aF:
	uz = m.G1
	if uz == 0 {
		ap = B
		am = y
		aq = ig
		ar = F
		as = A
		goto c
	}
	ih = ig
aG:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(x == 1) != 0 {
		goto aH
	}
	in = ih
aI:
	ve = m.G1
	if ve == 0 {
		ap = B
		am = y
		aq = in
		ar = F
		as = A
		goto c
	}
	io = in
aJ:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(x == 2) != 0 {
		goto aK
	}
	is = io
aL:
	vK = m.G1
	if vK == 0 {
		ap = B
		am = y
		aq = is
		ar = F
		as = A
		goto c
	}
	it = is
aM:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(x == 3) != 0 {
		goto aN
	}
	iz = it
aO:
	wo = m.G1
	if wo == 0 {
		ap = B
		am = y
		aq = iz
		ar = F
		as = A
		goto c
	}
	iA = iz
aP:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(x == 4) != 0 {
		goto aQ
	}
	iC = iA
aR:
	wT = m.G1
	if wT == 0 {
		ap = B
		am = y
		aq = iC
		ar = F
		as = A
		goto c
	}
	iD = iC
aS:
	wU = m.G1
	if base.B2i32(wU == 0)|base.B2i32(x == 5) != 0 {
		goto aT
	}
	iH = iD
aU:
	xz = m.G1
	if xz == 0 {
		ap = B
		am = y
		aq = iH
		ar = F
		as = A
		goto c
	}
	iI = iH
aV:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(x == 6) != 0 {
		goto aW
	}
	iJ = iI
aX:
	xD = m.G1
	if xD == 0 {
		ap = B
		am = y
		aq = iJ
		ar = F
		as = A
		goto c
	}
	iK = iJ
aY:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(x == 7) != 0 {
		goto aZ
	}
	iM = iK
a0:
	ya = m.G1
	if ya == 0 {
		ap = B
		am = y
		aq = iM
		ar = F
		as = A
		goto c
	}
	nh = iM
a1:
	yb = m.G1
	if yb == 0 {
		goto a2
	}
	iN = nh
	eL = F
	eM = A
a3:
	yc = m.G1
	if yc == 0 {
		goto a4
	}
	iO = B
	eN = y
a5:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(x == 8) != 0 {
		goto a6
	}
	bX = eN
a7:
	yj = m.G1
	if yj == 0 {
		goto a8
	}
	nr = iO
	ns = bX
	nt = iN
	nu = eL
	nv = eM
a9:
	yk = m.G1
	if yk != 0 {
		goto ba
	}
	nw = 0
bb:
	ap = nr
	am = ns
	aq = nw
	ar = nu
	as = nv
c:
	yl = m.G1
	if yl == 0 {
		goto bc
	}
	eO = aq
bd:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(x == 9) != 0 {
		goto be
	}
	eP = H
bf:
	yp = m.G1
	if yp == 0 {
		goto bg
	}
	nx = eP
bh:
	ny = nx
	nz = ap
	nA = am
	nB = eO
	nC = ar
	nD = as
bi:
	yr = m.G1
	if yr == 0 {
		goto bj
	}
	bg = ny
	eQ = nz
	aX = nA
	nF = nB
	cP = nC
	eR = nD
bk:
	ys = m.G1
	if ys != 0 {
		goto bl
	}
	eS = 0
bm:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(x == 10) != 0 {
		goto bn
	}
	eT = T
bo:
	yw = m.G1
	if yw == 0 {
		goto bp
	}
	eU = eQ
	iQ = eT
	eV = eS
bq:
	yy = m.G1
	if yy == 0 {
		goto br
	}
	eW = eU
	eX = iQ
bs:
	yB = m.G1
	if base.B2i32(yB == 0)|base.B2i32(x == 11) != 0 {
		goto bt
	}
	cQ = aX
bu:
	yE = m.G1
	if yE == 0 {
		goto bv
	}
	nM = bg
	nN = eW
	nO = cP
bw:
	nP = nM
	nQ = nN
	nR = eX
	nS = cQ
	nT = nO
bx:
	yF = m.G1
	if yF == 0 {
		goto by
	}
	bh = nP
	iS = nQ
	iT = nR
	bY = nS
	iU = eV
	iV = nT
	cR = eR
bz:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(x == 12) != 0 {
		goto bA
	}
	aH = iV
bB:
	zk = m.G1
	if zk == 0 {
		goto bC
	}
	e0 = iS
	e1 = iT
	e2 = bY
	cT = iU
bD:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(x == 13) != 0 {
		goto bE
	}
	bZ = e2
bF:
	zq = m.G1
	if zq == 0 {
		goto bG
	}
	e3 = G
	i4 = e0
	i5 = e1
bH:
	zr = m.G1
	if zr == 0 {
		goto bI
	}
	i7 = e3
bJ:
	zs = m.G1
	if base.B2i32(zs == 0)|base.B2i32(x == 14) != 0 {
		goto bK
	}
bL:
	i8 = i7
C:
	zu = m.G1
	if zu == 0 {
		goto bM
	}
	aY = bh
	e4 = i8
	n6 = i4
	n7 = i5
	aZ = bZ
	n8 = cT
	i9 = aH
	cU = cR
bN:
	zv = m.G1
	if zv == 0 {
		goto bO
	}
	e5 = n6
	bi = n7
	e6 = Q
	b0 = n8
	e7 = i9
bP:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(x == 15) != 0 {
		goto bQ
	}
	cV = e5
bR:
	zA = m.G1
	if zA == 0 {
		goto bS
	}
	e8 = e4
	e9 = cV
	fa = e6
	a0 = e7
bT:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(x == 16) != 0 {
		goto bU
	}
	cW = e8
bV:
	zG = m.G1
	if zG == 0 {
		goto bW
	}
	fb = cW
	fc = e9
	jb = fa
bX:
	zJ = m.G1
	if base.B2i32(zJ == 0)|base.B2i32(x == 17) != 0 {
		goto bY
	}
	cX = aZ
bZ:
	zM = m.G1
	if zM == 0 {
		goto b0
	}
	aI = aY
	bj = fb
	jc = fc
	jd = bi
	bk = cX
	cY = jb
	cZ = b0
	je = a0
	bl = cU
b1:
	zN = m.G1
	if base.B2i32(zN == 0)|base.B2i32(x == 18) != 0 {
		goto b2
	}
	ad = je
b3:
	Ay = m.G1
	if Ay == 0 {
		goto b4
	}
	c4 = jc
	a1 = jd
b5:
	Az = m.G1
	if Az == 0 {
		goto b6
	}
	jo = c4
b7:
	AB = m.G1
	if base.B2i32(AB == 0)|base.B2i32(x == 19) != 0 {
		goto b8
	}
b9:
	c5 = jo
j:
	AD = m.G1
	if base.B2i32(AD == 0)|base.B2i32(x == 20) != 0 {
		goto ca
	}
	oy = c5
cb:
	A6 = m.G1
	if A6 == 0 {
		goto cc
	}
	fk = oy
	fl = bk
	fm = cY
	c6 = cZ
cd:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(x == 21) != 0 {
		goto ce
	}
	b2 = fl
cf:
	Bc = m.G1
	if Bc == 0 {
		goto cg
	}
	fn = bj
	jq = fk
	jr = fm
ch:
	Bd = m.G1
	if Bd == 0 {
		goto ci
	}
cj:
	Be = m.G1
	if base.B2i32(Be == 0)|base.B2i32(x == 22) != 0 {
		goto ck
	}
k:
	Bg = m.G1
	if Bg == 0 {
		goto cl
	}
	aJ = aI
	a2 = fn
	aK = jq
	aL = a1
	aM = b2
	fo = jr
	js = c6
	jt = ad
	oC = bl
cm:
	Bh = m.G1
	if Bh != 0 {
		goto cn
	}
	aN = fo + 1
co:
	Bi = m.G1
	if base.B2i32(Bi == 0)|base.B2i32(x == 23) != 0 {
		goto cp
	}
	oQ = jt
cq:
	B3 = m.G1
	if B3 != 0 {
		goto cr
	}
	oR = aM
cs:
	oS = fo
	a3 = oR
	an = oQ
	jC = C
	jD = D
	jE = E
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B4 = m.G1
	if B4 == 0 {
		goto cu
	}
	db = oS
cv:
	B6 = m.G1
	if B6 == 0 {
		goto cw
	}
	dc = jC
	a4 = jD
	a5 = jE
cx:
	B7 = m.G1
	if base.B2i32(B7 == 0)|base.B2i32(x == 24) != 0 {
		goto cy
	}
	jF = db
cz:
	Ca = m.G1
	if Ca != 0 {
		goto cA
	}
	fv = base.B2i32(jF == 0)
cB:
	Cb = m.G1
	if Cb == 0 {
		goto cC
	}
	jG = fv
	fw = dc
cD:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(x == 25) != 0 {
		goto cE
	}
	jH = jG
cF:
	Cf = m.G1
	if Cf == 0 {
		goto cG
	}
	oV = jH
	oW = fw
cH:
	Cg = m.G1
	if Cg == 0 {
		goto cI
	}
	b4 = oV
	de = oW
	a6 = a4
	a7 = a5
l:
	Ch = m.G1
	if Ch == 0 {
		goto cJ
	}
	df = b4
	b5 = de
cK:
	Cj = m.G1
	if b5 != 0 {
		goto cL
	}
	oY = 1
cM:
	if oY != 0 {
		goto cN
	}
	jJ = df
cO:
	Co = m.G1
	if base.B2i32(Co == 0)|base.B2i32(x == 27) != 0 {
		goto cP
	}
	oZ = jJ
cQ:
	Cr = m.G1
	if Cr != 0 {
		goto cR
	}
	o0 = 2
cS:
	fx = oZ
	b6 = o0
	b7 = b5
	b8 = a6
	b9 = a7
m:
	Cs = m.G1
	if Cs == 0 {
		goto cT
	}
	jM = fx
	jN = a3
cU:
	Ct = m.G1
	if Ct == 0 {
		ci = aJ
		cj = a2
		ck = aK
		cl = aL
		cm = aM
		cn = jM
		co = jN
		bo = b6
		cp = aN
		cq = b7
		cr = b8
		cs = b9
		ct = z
		goto D
	}
	W = aJ
	ai = a2
	X = aK
	Y = aL
	Z = aM
	bm = jM
	o1 = jN
	dg = b6
	jO = aN
	jP = b7
	ca = b8
	cb = b9
cV:
	Cu = m.G1
	if Cu == 0 {
		goto cW
	}
	jT = o1
	fz = jO
	fA = jP
cX:
	Cx = m.G1
	if base.B2i32(Cx == 0)|base.B2i32(x == 28) != 0 {
		goto cY
	}
	jV = dg
cZ:
	C3 = m.G1
	if C3 == 0 {
		goto c0
	}
	at = bm
	ph = jT
	pi = fz
c1:
	fD = ph
	aE = jV
	pj = pi
	pk = fA
	pl = ca
	pm = cb
	pn = z
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C4 = m.G1
	if C4 == 0 {
		goto c3
	}
	fE = fD
	a8 = pj
	au = pk
	cc = pl
	cd = pm
	av = pn
c4:
	C8 = m.G1
	if base.B2i32(C8 == 0)|base.B2i32(x == 29) != 0 {
		goto c5
	}
	fF = fE
c6:
	Db = m.G1
	if Db == 0 {
		goto c7
	}
	fG = fF
c8:
	De = m.G1
	if De == 0 {
		goto c9
	}
	jW = fG
da:
	Df = m.G1
	if base.B2i32(Df == 0)|base.B2i32(x == 30) != 0 {
		goto db
	}
	pA = jW
dc:
	D0 = m.G1
	if D0 != 0 {
		goto dd
	}
	pB = 0
de:
	j0 = pA
	aj = pB
E:
	D1 = m.G1
	if D1 == 0 {
		goto df
	}
	fT = j0
	aO = cc
	aP = cd
dg:
	D2 = m.G1
	if base.B2i32(D2 == 0)|base.B2i32(x == 31) != 0 {
		goto dh
	}
	fU = fT
di:
	D5 = m.G1
	if D5 == 0 {
		goto dj
	}
	bn = fU
	fV = a8
dk:
	D8 = m.G1
	if D8 == 0 {
		goto dl
	}
	fW = fV
dm:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(x == 32) != 0 {
		goto dn
	}
	j4 = bn
do:
	EU = m.G1
	if EU == 0 {
		goto dp
	}
	dn = j4
	f9 = fW
F:
	EV = m.G1
	if EV == 0 {
		goto dq
	}
	cg = dn
	ga = f9
dr:
	EX = m.G1
	if EX == 0 {
		goto ds
	}
	do = ga
	gc = aO
dt:
	EY = m.G1
	if base.B2i32(EY == 0)|base.B2i32(x == 33) != 0 {
		goto du
	}
	j5 = cg
dv:
	E1 = m.G1
	if E1 == 0 {
		gt = j5
		ds = aj
		dt = do
		du = gc
		goto n
	}
	gd = j5
	ge = do
	gf = gc
G:
	E2 = m.G1
	if base.B2i32(E2 == 0)|base.B2i32(x == 34) != 0 {
		goto dw
	}
	pV = gd
dx:
	FN = m.G1
	if FN != 0 {
		goto dy
	}
	pW = 2
dz:
	gt = pV
	ds = pW
	dt = ge
	du = gf
n:
	FO = m.G1
	if FO == 0 {
		goto dA
	}
	pX = gt
dB:
	ci = W
	cj = ai
	ck = X
	cl = Y
	cm = Z
	cn = at
	co = pX
	bo = ds
	cp = dt
	cq = au
	cr = du
	cs = aP
	ct = av
D:
	FQ = m.G1
	if FQ == 0 {
		goto dC
	}
	ka = ci
	kb = cj
	kc = ck
	kd = cl
	ke = cm
	kf = cn
	kg = co
	kh = bo
	ki = cp
	kj = cq
	kk = cr
	kl = cs
	km = ct
H:
	FR = m.G1
	if FR == 0 {
		goto dD
	}
	ak = ka
	I = kb
	dv = kc
	U = kd
	J = ke
	dw = kf
	dx = kg
	ah = kh
	K = ki
	L = kj
	N = kk
	O = kl
	P = km
o:
	FS = m.G1
	if FS != 0 {
		goto dE
	}
	gu = base.B2i32(dv != 1)
dF:
	FT = m.G1
	if FT == 0 {
		goto dG
	}
	dy = gu
	S = dw
	aQ = dx
dH:
	FV = m.G1
	if FV == 0 {
		goto dI
	}
	gw = dy
dJ:
	FW = m.G1
	if base.B2i32(FW == 0)|base.B2i32(x == 35) != 0 {
		goto dK
	}
	kv = aQ
dL:
	GH = m.G1
	if GH == 0 {
		aS = ak
		q5 = gw
		q6 = U
		az = kv
		goto dM
	}
	qc = gw
	qd = kv
dN:
	GI = m.G1
	if GI == 0 {
		goto dO
	}
	kB = qc
	kC = qd
dP:
	GS = m.G1
	if base.B2i32(GS == 0)|base.B2i32(x == 36) != 0 {
		goto dQ
	}
	dE = kC
dR:
	Hr = m.G1
	if Hr == 0 {
		goto dS
	}
	gI = kB
dT:
	HB = m.G1
	if base.B2i32(HB == 0)|base.B2i32(x == 37) != 0 {
		goto dU
	}
	kU = gI
dV:
	Id = m.G1
	if Id == 0 {
		eb = ak
		ec = I
		ed = kU
		ee = U
		cI = J
		ef = S
		eg = d
		eh = e
		cJ = dE
		ei = ah
		ej = x
		ek = c
		el = K
		em = L
		en = N
		eo = O
		ep = P
		goto p
	}
	dG = kU
	a9 = dE
I:
	Ie = m.G1
	if base.B2i32(Ie == 0)|base.B2i32(x == 38) != 0 {
		goto dW
	}
	gM = ak
dX:
	IL = m.G1
	if IL == 0 {
		goto dY
	}
dZ:
	IM = m.G1
	if base.B2i32(IM == 0)|base.B2i32(x == 39) != 0 {
		goto d0
	}
d1:
	IO = m.G1
	if IO == 0 {
		goto d2
	}
	gN = gM
	qO = dG
	kW = a9
d3:
	IP = m.G1
	if IP == 0 {
		goto d4
	}
	kX = qO
	cw = U
d5:
	IR = m.G1
	if base.B2i32(IR == 0)|base.B2i32(x == 40) != 0 {
		goto d6
	}
	k6 = kW
d7:
	JC = m.G1
	if JC == 0 {
		goto d8
	}
	q4 = kX
d9:
	aS = gN
	q5 = q4
	q6 = cw
	az = k6
dM:
	q7 = q5
	aw = q6
	q8 = ah
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JD = m.G1
	if JD == 0 {
		goto eb
	}
	gU = q7
	aA = q8
ec:
	JF = m.G1
	if JF == 0 {
		goto ed
	}
	gX = gU
ee:
	JR = m.G1
	if base.B2i32(JR == 0)|base.B2i32(x == 41) != 0 {
		goto ef
	}
	gY = gX
eg:
	JU = m.G1
	if base.B2i32(JU == 0)|base.B2i32(x == 42) != 0 {
		goto eh
	}
	lh = aA
ei:
	Kq = m.G1
	if Kq == 0 {
		bB = aS
		bC = I
		hN = gY
		cG = aw
		bD = J
		bE = S
		bF = d
		bG = e
		aW = az
		bc = lh
		bH = x
		bI = c
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		goto J
	}
	rl = gY
	g1 = lh
ej:
	Kr = m.G1
	if Kr == 0 {
		goto ek
	}
	g4 = rl
el:
	KB = m.G1
	if base.B2i32(KB == 0)|base.B2i32(x == 43) != 0 {
		goto em
	}
	rr = g4
en:
	KE = m.G1
	if KE == 0 {
		goto eo
	}
	rs = rr
	rt = aw
ep:
	g5 = rs
	g6 = rt
	lq = g1
eq:
	KF = m.G1
	if base.B2i32(KF == 0)|base.B2i32(x == 44) != 0 {
		goto er
	}
	lv = lq
es:
	Lb = m.G1
	if Lb == 0 {
		bB = aS
		bC = I
		hN = g5
		cG = g6
		bD = J
		bE = S
		bF = d
		bG = e
		aW = az
		bc = lv
		bH = x
		bI = c
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		goto J
	}
	g8 = aS
	lw = g5
	lx = g6
	ly = S
	rB = az
	lz = lv
et:
	Lc = m.G1
	if Lc != 0 {
		goto eu
	}
	g9 = 0
ev:
	Ld = m.G1
	if base.B2i32(Ld == 0)|base.B2i32(x == 45) != 0 {
		goto ew
	}
	lA = g8
ex:
	Lg = m.G1
	if Lg == 0 {
		goto ey
	}
	bp = lA
	dO = I
	rC = lw
	ha = lx
	ba = J
	hb = ly
	rD = g9
	hc = lz
	hd = K
	he = L
	hf = N
	hg = O
	hh = P
ez:
	Lh = m.G1
	if Lh == 0 {
		goto eA
	}
	dP = rC
	cy = rD
eB:
	Li = m.G1
	if Li == 0 {
		goto eC
	}
	dQ = dP
	dR = ha
	dS = hc
eD:
	Ll = m.G1
	if base.B2i32(Ll == 0)|base.B2i32(x == 46) != 0 {
		goto eE
	}
	lB = ba
eF:
	Lo = m.G1
	if Lo == 0 {
		rN = dQ
		rO = dR
		dU = lB
		rP = dS
		goto eG
	}
	rH = dQ
	rI = dR
	dT = lB
	rJ = dS
eH:
	Lp = m.G1
	if Lp == 0 {
		goto eI
	}
	hi = rH
	hj = rI
	hk = rJ
eJ:
	Lt = m.G1
	if base.B2i32(Lt == 0)|base.B2i32(x == 47) != 0 {
		goto eK
	}
	rM = dT
eL:
	rN = hi
	rO = hj
	dU = rM
	rP = hk
eG:
	Lw = m.G1
	if Lw == 0 {
		goto eM
	}
	rT = bp
	rU = rN
eN:
	rV = rT
	rW = rU
	rX = rO
	rY = dU
	rZ = rP
eO:
	Lx = m.G1
	if Lx == 0 {
		goto eP
	}
	aT = rV
	bq = dO
	r5 = rW
	hl = rX
	ax = rY
	cz = hb
	r6 = cy
	hm = rZ
	cA = hd
	cB = he
	cC = hf
	cD = hg
	cE = hh
eQ:
	LA = m.G1
	if LA == 0 {
		goto eR
	}
	dV = r5
	cF = r6
eS:
	LB = m.G1
	if LB == 0 {
		goto eT
	}
	dW = dV
	dX = hl
	dY = hm
eU:
	LE = m.G1
	if base.B2i32(LE == 0)|base.B2i32(x == 48) != 0 {
		goto eV
	}
	lC = cF
eW:
	LH = m.G1
	if LH == 0 {
		sg = dW
		sh = dX
		dZ = lC
		si = dY
		goto eX
	}
	sa = dW
	sb = dX
	hn = lC
	sc = dY
eY:
	LI = m.G1
	if LI == 0 {
		goto eZ
	}
	ho = sa
	hp = sb
	hq = sc
e0:
	LM = m.G1
	if base.B2i32(LM == 0)|base.B2i32(x == 49) != 0 {
		goto e1
	}
	sf = hn
e2:
	sg = ho
	sh = hp
	dZ = sf
	si = hq
eX:
	LP = m.G1
	if LP == 0 {
		goto e3
	}
	sk = sg
	sl = si
e4:
	sm = sk
	hr = sh
	hs = dZ
	lE = sl
e5:
	LQ = m.G1
	if LQ != 0 {
		goto e6
	}
	d0 = c + 192
e7:
	LR = m.G1
	if base.B2i32(LR == 0)|base.B2i32(x == 50) != 0 {
		goto e8
	}
e9:
	LT = m.G1
	if LT == 0 {
		goto fa
	}
	aU = aT
	d1 = bq
	lF = d0
	lG = hr
	d2 = ax
	br = cz
	bs = d
	bt = e
	lH = hs
	ht = lE
	bu = x
	aV = c
	bv = cA
	bw = cB
	bx = cC
	by = cD
	bz = cE
fb:
	LU = m.G1
	if base.B2i32(LU == 0)|base.B2i32(bu == 51) != 0 {
		goto fc
	}
	aB = ht
fd:
	LX = m.G1
	if LX == 0 {
		goto fe
	}
	hu = lF
	bA = lG
	lI = d2
	hv = lH
ff:
	LZ = m.G1
	if base.B2i32(LZ == 0)|base.B2i32(bu == 52) != 0 {
		goto fg
	}
	bb = lI
fh:
	L6 = m.G1
	if L6 == 0 {
		goto fi
	}
	lK = d1
	lL = hu
	lM = hv
fj:
	Ma = m.G1
	if base.B2i32(Ma == 0)|base.B2i32(bu == 53) != 0 {
		goto fk
	}
fl:
	hx = aU
	hy = lK
	hz = lL
	hA = bA
	hB = bb
	hC = br
	d4 = bs
	d5 = bt
	hD = lM
	d6 = aB
	hE = bu
	d7 = aV
	hF = bv
	hG = bw
	hH = bx
	hI = by
	hJ = bz
q:
	Mc = m.G1
	if Mc == 0 {
		goto fm
	}
	sr = hx
	ss = hy
	st = hz
	lN = hA
	su = hB
	sv = hC
	sw = d4
	sx = d5
	sy = hD
	sz = d6
	sA = hE
	sB = d7
	sC = hF
	sD = hG
	sE = hH
	sF = hI
	sG = hJ
fn:
	Md = m.G1
	if Md == 0 {
		goto fo
	}
	sM = st
	sN = sz
fp:
	bB = sr
	bC = ss
	hN = sM
	cG = lN
	bD = su
	bE = sv
	bF = sw
	bG = sx
	aW = sy
	bc = sN
	bH = sA
	bI = sB
	bJ = sC
	bK = sD
	bL = sE
	bM = sF
	bN = sG
J:
	Mn = m.G1
	if base.B2i32(Mn == 0)|base.B2i32(bH == 54) != 0 {
		goto fq
	}
	lT = hN
fr:
	Mq = m.G1
	if base.B2i32(Mq == 0)|base.B2i32(bH == 55) != 0 {
		goto fs
	}
	ea = lT
ft:
	M7 = m.G1
	if base.B2i32(M7 == 0)|base.B2i32(bH == 56) != 0 {
		goto fu
	}
	hV = cG
fv:
	ND = m.G1
	if base.B2i32(ND == 0)|base.B2i32(bH == 57) != 0 {
		goto fw
	}
	s9 = aW
fx:
	eb = bB
	ec = bC
	ed = ea
	ee = hV
	cI = bD
	ef = bE
	eg = bF
	eh = bG
	cJ = s9
	ei = bc
	ej = bH
	ek = bI
	el = bJ
	em = bK
	en = bL
	eo = bM
	ep = bN
p:
	NG = m.G1
	if base.B2i32(NG == 0)|base.B2i32(ej == 58) != 0 {
		goto fy
	}
	ta = ed
fz:
	NJ = m.G1
	if NJ == 0 {
		goto fA
	}
	tb = ei
fB:
	ay = eb
	aF = ec
	aC = ta
	tc = ee
	aD = cI
	td = ef
	bd = eg
	be = eh
	te = cJ
	mc = tb
	bO = ej
	ao = ek
	bP = el
	bQ = em
	bR = en
	bS = eo
	bT = ep
fC:
	NL = m.G1
	if NL == 0 {
		goto fD
	}
	hW = tc
	eq = td
	hX = te
	hY = mc
fE:
	NN = m.G1
	if base.B2i32(NN == 0)|base.B2i32(bO == 59) != 0 {
		goto fF
	}
	er = hX
fG:
	NQ = m.G1
	if NQ == 0 {
		goto fH
	}
	me = hW
	hZ = er
	bU = hY
fI:
	NR = m.G1
	if base.B2i32(NR == 0)|base.B2i32(bO == 60) != 0 {
		goto fJ
	}
	mf = me
fK:
	NU = m.G1
	if NU == 0 {
		goto fL
	}
	h0 = mf
	cK = eq
	h1 = hZ
fM:
	NX = m.G1
	if base.B2i32(NX == 0)|base.B2i32(bO == 61) != 0 {
		goto fN
	}
	cL = h1
fO:
	N0 = m.G1
	if N0 == 0 {
		goto fP
	}
	es = h0
fQ:
	N1 = m.G1
	if N1 == 0 {
		goto fR
	}
fS:
	N2 = m.G1
	if base.B2i32(N2 == 0)|base.B2i32(bO == 62) != 0 {
		goto fT
	}
r:
	N4 = m.G1
	if N4 == 0 {
		goto fU
	}
	et = aD
	eu = cL
	h2 = bU
fV:
	N8 = m.G1
	if et != 0 {
		goto fW
	}
	tl = 1
fX:
	if tl != 0 {
		goto fY
	}
	h3 = et
fZ:
	Od = m.G1
	if base.B2i32(Od == 0)|base.B2i32(bO == 64) != 0 {
		goto f0
	}
	h4 = h3
f1:
	Og = m.G1
	if Og == 0 {
		goto f2
	}
	tq = eu
f3:
	aa = tq
	ab = ao
b:
	Oh = m.G1
	if Oh == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + -64
	ty = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ty)))
	tz = *(*int32)(unsafe.Add(a, uint32(V)))
	tA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	tC = *(*int32)(unsafe.Add(a, uint32(V)+16))
	tD = *(*int32)(unsafe.Add(a, uint32(V)+20))
	tE = *(*int32)(unsafe.Add(a, uint32(V)+24))
	tF = *(*int32)(unsafe.Add(a, uint32(V)+28))
	tG = *(*int32)(unsafe.Add(a, uint32(V)+32))
	tH = *(*int32)(unsafe.Add(a, uint32(V)+36))
	tI = *(*int32)(unsafe.Add(a, uint32(V)+40))
	tJ = *(*int32)(unsafe.Add(a, uint32(V)+44))
	tK = *(*int32)(unsafe.Add(a, uint32(V)+48))
	tL = *(*int32)(unsafe.Add(a, uint32(V)+52))
	tM = *(*int32)(unsafe.Add(a, uint32(V)+56))
	tN = *(*int32)(unsafe.Add(a, uint32(V)+60))
	tO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	H = tz
	G = tO
	B = tA
	T = tB
	y = tC
	Q = tD
	d = tE
	e = tF
	mi = tG
	h5 = tH
	mj = tI
	h6 = tJ
	C = tK
	D = tL
	E = tM
	z = tN
	goto av
a:
	Oi = m.G2
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	*(*int32)(unsafe.Add(a, uint32(Oj))) = w
	Ok = m.G2
	Ol = m.G2
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	*(*int32)(unsafe.Add(a, uint32(Ok))) = Om + 4
	On = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(On)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(ac)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = v
	Oo = m.G2
	Op = m.G2
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
	*(*int32)(unsafe.Add(a, uint32(Oo))) = Oq - -64
	m.StepsLeft = b
	return 0
aw:
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS - 4
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	x = tV
	goto ax
ay:
	tX = m.G0
	bV = tX - 208
	m.G0 = bV
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(bV)+200)) = mk
	*(*int64)(unsafe.Add(a, uint32(bV)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(bV)+204)) = bV + 192
	ev = base.B2i32(y == mk)
	c = bV
	goto az
aA:
	if ev != 0 {
		iN = ev
		eL = h5
		eM = h6
		goto a3
	}
	ml = *(*int32)(unsafe.Add(a, uint32(y)))
	R = 6
	F = ml
	A = int32(uint32(ml)>>8)&127 - 43
	goto aB
aC:
	switch A {
	case 0:
		aJ = H
		a2 = G
		aK = B
		aL = T
		aM = y
		fo = Q
		js = R
		jt = F
		oC = A
		goto cm
	case 1:
		aI = H
		bj = G
		jc = B
		jd = T
		bk = y
		cY = Q
		cZ = R
		je = F
		bl = A
		goto b1
	case 2:
		W = H
		ai = G
		X = B
		Y = T
		Z = y
		bm = Q
		o1 = R
		dg = F
		jO = A
		jP = C
		ca = D
		cb = E
		goto cV
	default:
		ak = H
		I = G
		dv = B
		U = T
		J = y
		dw = Q
		dx = R
		ah = F
		K = A
		L = C
		N = D
		O = E
		P = z
		goto o
	case 16:
		it = R
		goto aM
	case 17:
		iA = R
		goto aP
	case 18:
		iD = R
		goto aS
	case 19:
		iI = R
		goto aV
	case 20:
		bh = H
		iS = B
		iT = T
		bY = y
		iU = R
		iV = F
		cR = A
		goto bz
	case 21:
		bg = H
		eQ = B
		aX = y
		nF = R
		cP = F
		eR = A
		goto bk
	case 25:
		ih = R
		goto aG
	case 52:
		nh = R
		goto a1
	case 53:
		ap = B
		am = y
		aq = R
		ar = F
		as = A
		goto c
	case 54:
		nr = B
		ns = y
		nt = R
		nu = F
		nv = A
		goto a9
	case 58:
	case 66:
		io = R
		goto aJ
	case 67:
		aY = H
		e4 = G
		n6 = B
		n7 = T
		aZ = y
		n8 = R
		i9 = F
		cU = A
		goto bN
	case 68:
		iK = R
		goto aY
	}
	goto aD
aE:
	h7 = 0
	t1 = m.G1
	if t1 == 2 {
		goto f5
	}
	h9 = y
	mn = h7
	mo = h7
f6:
	t9 = m.G1
	if t9 == 2 {
		goto f7
	}
	mp = h7
f8:
	ug = m.G1
	if ug == 0 {
		goto f9
	}
	ew = h9
	ib = mn
	ic = mo
ga:
	uk = m.G1
	mq = 0
	if base.B2i32(uk == mq)|base.B2i32(mp == mq) != 0 {
		goto gb
	}
	ex = ew
gc:
	un = m.G1
	if un == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	uy = m.G1
	if uy == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = R
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 0
		goto a
	}
	ig = ie
	goto aF
f5:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 12
	t5 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(h8)))
	t7 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(h8)+8))
	h9 = t6
	mn = t8
	mo = t7
	goto f6
ge:
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = 0
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 4
	uu = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ew
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = ic
	*(*int32)(unsafe.Add(a, uint32(id)+8)) = ib
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 12
	ie = 0
	goto s
f7:
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc - 4
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	mp = uf
	goto f8
f9:
	ia = *(*int32)(unsafe.Add(a, uint32(h9+24)))
	uh = *(*int32)(unsafe.Add(a, uint32(ia+12)))
	ui = *(*int32)(unsafe.Add(a, uint32(ia+8)))
	uj = *(*int32)(unsafe.Add(a, uint32(ia+4)))
	ew = uj
	ib = ui
	ic = uh
	goto ga
gb:
	m.StepsLeft = b - 1
	ul = Fn6290(m, ic, ib, ew)
	a = m.M
	b = m.StepsLeft
	um = m.G1
	if um == 1 {
		goto ge
	}
	ex = ul
	goto gc
gd:
	if ex&1 == 0 {
		m.StepsLeft = b - 1
		uo = Fn6298(m, ex)
		a = m.M
		b = m.StepsLeft
		ie = uo
		goto s
	}
	ie = ex<<8 | 14
	goto s
aH:
	ey = 0
	uB = m.G1
	if uB == 2 {
		goto gf
	}
	cM = y
	mr = ey
	ms = ey
	mt = ey
gg:
	uK = m.G1
	if uK == 2 {
		goto gh
	}
	ii = ey
gi:
	uR = m.G1
	if uR == 0 {
		goto gj
	}
	eA = mr
	ik = ms
	il = mt
gk:
	uV = m.G1
	mu = 0
	if base.B2i32(uV == mu)|base.B2i32(ii == mu) != 0 {
		goto gl
	}
	im = eA
gm:
	uY = m.G1
	if uY == 0 {
		goto gn
	}
	eB = cM
gp:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(ii == 1) != 0 {
		goto gq
	}
	mx = eB
gr:
	u3 = m.G1
	if u3 == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mC = 1
	vd = m.G1
	if vd == mC {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = ih
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = mC
		goto a
	}
	in = mB
	goto aI
gf:
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE - 16
	uF = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(uF)))
	uG = *(*int32)(unsafe.Add(a, uint32(ez)))
	uH = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	uJ = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	cM = uG
	mr = uJ
	ms = uH
	mt = uI
	goto gg
L:
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = mA
	u6 = m.G2
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u8 + 4
	u9 = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = my
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = mz
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = ik
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = il
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(va))) = vc + 16
	mB = 0
	goto K
gh:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 4
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	ii = uQ
	goto gi
gj:
	ij = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	uS = *(*int32)(unsafe.Add(a, uint32(ij+12)))
	uT = *(*int32)(unsafe.Add(a, uint32(ij+8)))
	uU = *(*int32)(unsafe.Add(a, uint32(ij+4)))
	eA = uU
	ik = uS
	il = uT
	goto gk
gl:
	m.StepsLeft = b - 1
	uW = Fn5900(m, ik, il, eA)
	a = m.M
	b = m.StepsLeft
	uX = m.G1
	if uX == 1 {
		my = cM
		mz = eA
		mA = 0
		goto L
	}
	im = uW
	goto gm
gn:
	uZ = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	eB = uZ
	goto gp
gq:
	mv = 0
	m.StepsLeft = b - 1
	u1 = Fn5328(m, im, eB, mv, mv)
	a = m.M
	b = m.StepsLeft
	mw = 1
	u2 = m.G1
	if u2 == mw {
		my = eB
		mz = im
		mA = mw
		goto L
	}
	mx = u1
	goto gr
gs:
	mB = mx
	goto K
aK:
	vg = m.G1
	if vg == 2 {
		goto gt
	}
	ip = y
gu:
	vn = m.G1
	if vn == 2 {
		goto gv
	}
	mD = 0
gw:
	vu = m.G1
	if vu == 0 {
		goto gx
	}
	eD = ip
gy:
	vv = m.G1
	mF = 0
	if base.B2i32(vv == mF)|base.B2i32(mD == mF) != 0 {
		goto gz
	}
	mG = eD
gA:
	vy = m.G1
	if vy == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vJ = m.G1
	if vJ == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = io
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 2
		goto a
	}
	is = ir
	goto aL
gt:
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj - 4
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	ip = vm
	goto gu
gC:
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = 0
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	mH = 4
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + mH
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = eD
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI + mH
	ir = 0
	goto t
gv:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 4
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	mD = vt
	goto gw
gx:
	iq = *(*int32)(unsafe.Add(a, uint32(ip+4)))
	if !(0 <= iq+1073741824) {
		eD = iq
		goto gy
	}
	mE = 1
	ir = iq<<(uint(mE)%32) | mE
	goto t
gz:
	m.StepsLeft = b - 1
	vw = Fn1621(m, eD)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		goto gC
	}
	mG = vw
	goto gA
gB:
	ir = mG
	goto t
aN:
	iu = 0
	vM = m.G1
	if vM == 2 {
		goto gD
	}
	bW = y
	mI = iu
	mJ = iu
gE:
	vU = m.G1
	if vU == 2 {
		goto gF
	}
	iw = iu
gG:
	v1 = m.G1
	if v1 == 0 {
		goto gH
	}
	eE = mI
	ix = mJ
gI:
	v4 = m.G1
	mK = 0
	if base.B2i32(v4 == mK)|base.B2i32(iw == mK) != 0 {
		goto gJ
	}
	cN = eE
gK:
	v7 = m.G1
	v8 = m.G1
	if v8 != 0 {
		goto gL
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	mL = base.B2i32(v9 == 0)
gM:
	if mL != 0 {
		goto gN
	}
	mM = 1
gO:
	if mM != 0 {
		goto gP
	}
	mP = cN
gQ:
	wd = m.G1
	if wd == 0 {
		goto gR
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	wn = m.G1
	if wn == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = it
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 3
		goto a
	}
	iz = mS
	goto aO
gD:
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP - 12
	vQ = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(vQ)))
	vR = *(*int32)(unsafe.Add(a, uint32(iv)))
	vS = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	bW = vR
	mI = vT
	mJ = vS
	goto gE
N:
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = mR
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 4
	wj = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bW
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = mQ
	*(*int32)(unsafe.Add(a, uint32(iy)+8)) = ix
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm + 12
	mS = 0
	goto M
gF:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 4
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	iw = v0
	goto gG
gH:
	v2 = *(*int32)(unsafe.Add(a, uint32(bW+32)))
	v3 = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	eE = v3
	ix = v2
	goto gI
gJ:
	m.StepsLeft = b - 1
	v5 = Fn1632(m, eE, ix)
	a = m.M
	b = m.StepsLeft
	v6 = m.G1
	if v6 == 1 {
		mQ = eE
		mR = 0
		goto N
	}
	cN = v5
	goto gK
gL:
	mL = bW
	goto gM
gN:
	mM = v7
	goto gO
gP:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(iw == 1) != 0 {
		goto gS
	}
	mO = cN
gT:
	mP = mO
	goto gQ
gS:
	m.StepsLeft = b - 1
	wb = Fn5604(m, cN)
	a = m.M
	b = m.StepsLeft
	mN = 1
	wc = m.G1
	if wc == mN {
		mQ = cN
		mR = mN
		goto N
	}
	mO = wb
	goto gT
gR:
	mS = mP
	goto M
aQ:
	wq = m.G1
	if wq == 2 {
		goto gU
	}
	eF = y
	tr = float64(0)
gV:
	ww = m.G1
	if ww == 2 {
		goto gW
	}
	mU = 0
gX:
	wD = m.G1
	if wD == 0 {
		goto gY
	}
	iB = eF
	mh = tr
gZ:
	wF = m.G1
	mW = 0
	if base.B2i32(wF == mW)|base.B2i32(mU == mW) != 0 {
		goto g0
	}
	mX = iB
g1:
	wI = m.G1
	if wI == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wS = m.G1
	if wS == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iA
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 4
		goto a
	}
	iC = mZ
	goto aR
gU:
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt - 12
	wu = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(wu)))
	wv = *(*int32)(unsafe.Add(a, uint32(mT)))
	Or = *(*float64)(unsafe.Add(a, uint32(mT)+4))
	eF = wv
	tr = Or
	goto gV
g3:
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = 0
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 4
	wO = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = iB
	*(*float64)(unsafe.Add(a, uint32(mY)+4)) = mh
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR + 12
	mZ = 0
	goto O
gW:
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz - 4
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	mU = wC
	goto gX
gY:
	wE = *(*int32)(unsafe.Add(a, uint32(eF+24)))
	m.StepsLeft = b - 1
	ts = Fn6766(m, wE, 0)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(eF+28)))
	if mV != 0 {
		goto g4
	}
	tt = ts
g5:
	iB = mV
	mh = tt
	goto gZ
g4:
	tt = base.F64_neg(ts)
	goto g5
g0:
	m.StepsLeft = b - 1
	wG = Fn4241(m, mh)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		goto g3
	}
	mX = wG
	goto g1
g2:
	mZ = mX
	goto O
aT:
	eG = 0
	wV = m.G1
	if wV == 2 {
		goto g6
	}
	bf = y
	m0 = eG
	m1 = eG
	m2 = eG
g7:
	w4 = m.G1
	if w4 == 2 {
		goto g8
	}
	iE = eG
g9:
	xb = m.G1
	if xb == 0 {
		goto ha
	}
	eI = m0
	iF = m1
	iG = m2
hb:
	xf = m.G1
	m3 = 0
	if base.B2i32(xf == m3)|base.B2i32(iE == m3) != 0 {
		goto hc
	}
	cO = eI
hd:
	xi = m.G1
	xj = m.G1
	if xj != 0 {
		goto he
	}
	xk = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	m4 = base.B2i32(xk == 0)
hf:
	if m4 != 0 {
		goto hg
	}
	m5 = 1
hh:
	if m5 != 0 {
		goto hi
	}
	m8 = cO
hj:
	xo = m.G1
	if xo == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	xy = m.G1
	if xy == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iD
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 5
		goto a
	}
	iH = nb
	goto aU
g6:
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY - 16
	wZ = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w0 = *(*int32)(unsafe.Add(a, uint32(eH)))
	w1 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	w2 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	w3 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	bf = w0
	m0 = w3
	m1 = w1
	m2 = w2
	goto g7
Q:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = na
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bf
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = m9
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = iG
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 16
	nb = 0
	goto P
g8:
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 - 4
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	iE = xa
	goto g9
ha:
	xc = *(*int32)(unsafe.Add(a, uint32(bf+32)))
	xd = *(*int32)(unsafe.Add(a, uint32(bf+36)))
	xe = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	eI = xe
	iF = xc
	iG = xd
	goto hb
hc:
	m.StepsLeft = b - 1
	xg = Fn5607(m, eI, iF, iG)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		m9 = eI
		na = 0
		goto Q
	}
	cO = xg
	goto hd
he:
	m4 = bf
	goto hf
hg:
	m5 = xi
	goto hh
hi:
	xl = m.G1
	if base.B2i32(xl == 0)|base.B2i32(iE == 1) != 0 {
		goto hl
	}
	m7 = cO
hm:
	m8 = m7
	goto hj
hl:
	m.StepsLeft = b - 1
	xm = Fn5604(m, cO)
	a = m.M
	b = m.StepsLeft
	m6 = 1
	xn = m.G1
	if xn == m6 {
		m9 = cO
		na = m6
		goto Q
	}
	m7 = xm
	goto hm
hk:
	nb = m8
	goto P
aW:
	m.StepsLeft = b - 1
	xB = Fn5608(m, y)
	a = m.M
	b = m.StepsLeft
	xC = m.G1
	if xC == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iI
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 6
		goto a
	}
	iJ = xB
	goto aX
aZ:
	xF = m.G1
	if xF == 2 {
		goto hn
	}
	iL = y
ho:
	xM = m.G1
	if xM == 2 {
		goto hp
	}
	nc = 0
hq:
	xT = m.G1
	if xT == 0 {
		goto hr
	}
	eK = iL
hs:
	xV = m.G1
	nd = 0
	if base.B2i32(xV == nd)|base.B2i32(nc == nd) != 0 {
		goto ht
	}
	ne = eK
hu:
	xY = m.G1
	if xY == 0 {
		goto hv
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x9 = m.G1
	if x9 == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iK
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 7
		goto a
	}
	iM = ng
	goto a0
hn:
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI - 4
	xJ = m.G2
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	iL = xL
	goto ho
hw:
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = 0
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	nf = 4
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 + nf
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = eK
	x6 = m.G2
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x6))) = x8 + nf
	ng = 0
	goto R
hp:
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP - 4
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	nc = xS
	goto hq
hr:
	xU = *(*int32)(unsafe.Add(a, uint32(iL+24)))
	eK = xU
	goto hs
ht:
	m.StepsLeft = b - 1
	xW = Fn1914(m, eK)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		goto hw
	}
	ne = xW
	goto hu
hv:
	ng = ne
	goto R
a2:
	ap = B
	am = y
	aq = 2
	ar = F
	as = A
	goto c
a4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	yd = *(*int32)(unsafe.Add(a, uint32(H+8)))
	ni = yd - -64
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	if nj != 0 {
		goto hx
	}
	ye = *(*int32)(unsafe.Add(a, uint32(H+4)))
	nk = ye + 36
	yf = *(*int32)(unsafe.Add(a, uint32(nk)))
	nl = nk
	nm = yf
hy:
	iO = nl
	eN = nm
	goto a5
hx:
	nl = ni
	nm = nj
	goto hy
a6:
	nn = 0
	m.StepsLeft = b - 1
	yh = Fn3767(m, H, eN, -1, 14, nn, nn)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		f = H
		g = G
		h = iO
		i = T
		j = eN
		k = Q
		l = d
		n = e
		o = iN
		p = eL
		q = c
		r = eM
		s = C
		t = D
		u = E
		v = z
		w = 8
		goto a
	}
	bX = yh
	goto a7
a8:
	no = bX + 8
	np = G + 12
	iP = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = iP
	*(*int32)(unsafe.Add(a, uint32(np))) = bX
	nq = iP + 4
	*(*int32)(unsafe.Add(a, uint32(nq))) = bX
	ny = nq
	nz = no
	nA = bX
	nB = iP
	nC = eL
	nD = eM
	goto bi
ba:
	nw = nt
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	eO = 0
	goto bd
be:
	m.StepsLeft = b - 1
	yn = Fn3774(m, H, G, am, 0)
	a = m.M
	b = m.StepsLeft
	yo = m.G1
	if yo == 1 {
		f = H
		g = G
		h = ap
		i = T
		j = am
		k = Q
		l = d
		n = e
		o = eO
		p = ar
		q = c
		r = as
		s = C
		t = D
		u = E
		v = z
		w = 9
		goto a
	}
	eP = yn
	goto bf
bg:
	yq = base.B2i32(eP == 0)
	if eP == 0 {
		aa = eO
		ab = c
		goto b
	}
	nx = yq
	goto bh
bj:
	nE = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = nE
	aa = nE
	ab = c
	goto b
bl:
	eS = nF
	goto bm
bn:
	m.StepsLeft = b - 1
	yu = Fn3774(m, bg, G, aX, 0)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == 1 {
		f = bg
		g = G
		h = eQ
		i = T
		j = aX
		k = Q
		l = d
		n = e
		o = eS
		p = cP
		q = c
		r = eR
		s = C
		t = D
		u = E
		v = z
		w = 10
		goto a
	}
	eT = yu
	goto bo
bp:
	yx = base.B2i32(eT == 0)
	if eT == 0 {
		aa = eS
		ab = c
		goto b
	}
	nG = 1
	eU = base.B2i32(eQ != nG)
	iQ = yx
	eV = nG
	goto bq
br:
	if eU != 0 {
		nP = bg
		nQ = eU
		nR = iQ
		nS = aX
		nT = cP
		goto bx
	}
	yz = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	yA = *(*int32)(unsafe.Add(a, uint32(aX)))
	eW = yA >> 15
	eX = yz
	goto bs
bt:
	nH = 1
	nI = 0
	m.StepsLeft = b - 1
	yC = Fn3808(m, bg, eW, eX, 133, nH, nI, 33, nI)
	a = m.M
	b = m.StepsLeft
	yD = m.G1
	if yD == nH {
		f = bg
		g = G
		h = eW
		i = eX
		j = aX
		k = Q
		l = d
		n = e
		o = eV
		p = cP
		q = c
		r = eR
		s = C
		t = D
		u = E
		v = z
		w = 11
		goto a
	}
	cQ = yC
	goto bu
bv:
	nJ = cQ + 8
	nK = G + 12
	iR = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = iR
	*(*int32)(unsafe.Add(a, uint32(nK))) = cQ
	nL = iR + 4
	*(*int32)(unsafe.Add(a, uint32(nL))) = cQ
	nM = nL
	nN = nJ
	nO = iR
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	aa = eV
	ab = c
	goto b
bA:
	iW = 0
	yH = m.G1
	if yH == 2 {
		goto hz
	}
	iY = bY
	nU = iW
	nV = iW
hA:
	yP = m.G1
	if yP == 2 {
		goto hB
	}
	iZ = iW
hC:
	yW = m.G1
	if yW == 0 {
		goto hD
	}
	eY = iY
	eZ = nU
	i1 = nV
hE:
	y0 = m.G1
	nW = 0
	if base.B2i32(y0 == nW)|base.B2i32(iZ == nW) != 0 {
		goto hF
	}
	cS = eY
hG:
	y3 = m.G1
	y4 = m.G1
	if y4 != 0 {
		goto hH
	}
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+2)))
	nX = y5 & 48
hI:
	if nX != 0 {
		goto hJ
	}
	nY = 1
hK:
	if nY != 0 {
		goto hL
	}
hM:
	y9 = m.G1
	if y9 == 0 {
		goto hN
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	zj = m.G1
	if zj == 1 {
		f = bh
		g = G
		h = iS
		i = iT
		j = bY
		k = Q
		l = d
		n = e
		o = iU
		p = iV
		q = c
		r = cR
		s = C
		t = D
		u = E
		v = z
		w = 12
		goto a
	}
	aH = n2
	goto bB
hz:
	yI = m.G2
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = yK - 12
	yL = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(yL)))
	yM = *(*int32)(unsafe.Add(a, uint32(iX)))
	yN = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	yO = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	iY = yM
	nU = yO
	nV = yN
	goto hA
T:
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = n1
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze + 4
	zf = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = n0
	*(*int32)(unsafe.Add(a, uint32(i2)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(i2)+8)) = i1
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 12
	n2 = 0
	goto S
hB:
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS - 4
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	iZ = yV
	goto hC
hD:
	i0 = *(*int32)(unsafe.Add(a, uint32(iY+24)))
	yX = *(*int32)(unsafe.Add(a, uint32(i0+12)))
	yY = *(*int32)(unsafe.Add(a, uint32(i0+8)))
	yZ = *(*int32)(unsafe.Add(a, uint32(i0+4)))
	eY = yZ
	eZ = yX
	i1 = yY
	goto hE
hF:
	m.StepsLeft = b - 1
	y1 = Fn6036(m, eZ, i1, eY)
	a = m.M
	b = m.StepsLeft
	y2 = m.G1
	if y2 == 1 {
		n0 = eY
		n1 = 0
		goto T
	}
	cS = y1
	goto hG
hH:
	nX = eZ
	goto hI
hJ:
	nY = y3
	goto hK
hL:
	y6 = m.G1
	if base.B2i32(y6 == 0)|base.B2i32(iZ == 1) != 0 {
		goto hO
	}
hP:
	goto hM
hO:
	m.StepsLeft = b - 1
	y7 = Fn5895(m, cS)
	a = m.M
	b = m.StepsLeft
	nZ = 1
	y8 = m.G1
	if y8 == nZ {
		n0 = cS
		n1 = nZ
		goto T
	}
	goto hP
hN:
	n2 = cS
	goto S
bC:
	zl = *(*int32)(unsafe.Add(a, uint32(bY+20)))
	zm = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH
	e0 = zm >> 15
	e1 = zl
	e2 = c + 48
	cT = 1
	goto bD
bE:
	n3 = 1
	m.StepsLeft = b - 1
	zo = Fn3770(m, bh, e0, e1, 7, n3, e2)
	a = m.M
	b = m.StepsLeft
	zp = m.G1
	if zp == n3 {
		f = bh
		g = G
		h = e0
		i = e1
		j = e2
		k = Q
		l = d
		n = e
		o = cT
		p = aH
		q = c
		r = cR
		s = C
		t = D
		u = E
		v = z
		w = 13
		goto a
	}
	bZ = zo
	goto bF
bG:
	n4 = bZ + 8
	n5 = G + 12
	i3 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = i3
	*(*int32)(unsafe.Add(a, uint32(n5))) = bZ
	*(*int32)(unsafe.Add(a, uint32(i3+4))) = bZ
	e3 = base.B2i32(aH == 0)
	i4 = n4
	i5 = i3
	goto bH
bI:
	if e3 != 0 {
		i8 = e3
		goto C
	}
	i6 = aH & 3
	if i6 != 0 {
		i8 = i6
		goto C
	}
	i7 = i6
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn2819(m, bh, aH)
	a = m.M
	b = m.StepsLeft
	zt = m.G1
	if zt == 1 {
		f = bh
		g = i7
		h = i4
		i = i5
		j = bZ
		k = Q
		l = d
		n = e
		o = cT
		p = aH
		q = c
		r = cR
		s = C
		t = D
		u = E
		v = z
		w = 14
		goto a
	}
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aa = cT
	ab = c
	goto b
bO:
	n9 = aZ + 20
	zw = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	e5 = zw
	bi = n9
	e6 = i9 >> 15
	b0 = 1
	e7 = c + 80
	goto bP
bQ:
	oa = 1
	m.StepsLeft = b - 1
	zy = Fn3770(m, aY, e6, e5, 16, oa, e7)
	a = m.M
	b = m.StepsLeft
	zz = m.G1
	if zz == oa {
		f = aY
		g = e4
		h = e5
		i = bi
		j = aZ
		k = e6
		l = d
		n = e
		o = b0
		p = e7
		q = c
		r = cU
		s = C
		t = D
		u = E
		v = z
		w = 15
		goto a
	}
	cV = zy
	goto bR
bS:
	ja = e4 + 12
	ob = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(cV+8))) = ob
	*(*int32)(unsafe.Add(a, uint32(ja))) = cV
	*(*int32)(unsafe.Add(a, uint32(ob+4))) = cV
	zB = *(*int32)(unsafe.Add(a, uint32(bi)))
	zC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 3
	e8 = zB
	e9 = zC >> 15
	fa = c - -64
	a0 = ja
	goto bT
bU:
	oc = 1
	m.StepsLeft = b - 1
	zE = Fn3770(m, aY, e9, e8, 7, oc, fa)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == oc {
		f = aY
		g = e8
		h = e9
		i = bi
		j = aZ
		k = fa
		l = d
		n = e
		o = b0
		p = a0
		q = c
		r = cU
		s = C
		t = D
		u = E
		v = z
		w = 16
		goto a
	}
	cW = zE
	goto bV
bW:
	od = cW + 8
	oe = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(od))) = oe
	*(*int32)(unsafe.Add(a, uint32(a0))) = cW
	*(*int32)(unsafe.Add(a, uint32(oe+4))) = cW
	zH = *(*int32)(unsafe.Add(a, uint32(bi)))
	zI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fb = zI >> 15
	fc = zH
	jb = od
	goto bX
bY:
	of = 0
	og = 1
	m.StepsLeft = b - 1
	zK = Fn3808(m, aY, fb, fc, 166, 3, of, og, of)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == og {
		f = aY
		g = fb
		h = fc
		i = bi
		j = aZ
		k = jb
		l = d
		n = e
		o = b0
		p = a0
		q = c
		r = cU
		s = C
		t = D
		u = E
		v = z
		w = 17
		goto a
	}
	cX = zK
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	oh = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(cX+8))) = oh
	*(*int32)(unsafe.Add(a, uint32(a0))) = cX
	*(*int32)(unsafe.Add(a, uint32(oh+4))) = cX
	aa = b0
	ab = c
	goto b
b2:
	b1 = 0
	zO = m.G1
	if zO == 2 {
		goto hQ
	}
	oi = b1
	oj = b1
	ok = b1
	jf = b1
	fd = b1
hR:
	zY = m.G1
	if zY == 2 {
		goto hS
	}
	fe = b1
hT:
	z5 = m.G1
	if z5 == 0 {
		goto hU
	}
	c1 = oi
	ff = oj
	fg = ok
hV:
	z9 = m.G1
	if ff != 0 {
		goto hW
	}
	om = 1
hX:
	if om != 0 {
		goto hY
	}
	fh = c1
hZ:
	Ae = m.G1
	if Ae == 0 {
		goto h0
	}
	fi = ff
h1:
	Af = m.G1
	if base.B2i32(Af == 0)|base.B2i32(fe == 1) != 0 {
		goto h2
	}
	c2 = fh
h3:
	Ai = m.G1
	if Ai == 0 {
		goto h4
	}
	jh = fi
	ji = fd
h5:
	Aj = m.G1
	if base.B2i32(Aj == 0)|base.B2i32(fe == 2) != 0 {
		goto h6
	}
	os = jf
h7:
	Am = m.G1
	if Am == 0 {
		goto h8
	}
h9:
	ot = c2
ia:
	An = m.G1
	if An == 0 {
		goto ib
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Ax = m.G1
	if Ax == 1 {
		f = aI
		g = bj
		h = jc
		i = jd
		j = bk
		k = cY
		l = d
		n = e
		o = cZ
		p = je
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 18
		goto a
	}
	ad = ou
	goto b3
hQ:
	zP = m.G2
	zQ = m.G2
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	*(*int32)(unsafe.Add(a, uint32(zP))) = zR - 20
	zS = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(zS)))
	zT = *(*int32)(unsafe.Add(a, uint32(c0)))
	zU = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	zW = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	zX = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	oi = zT
	oj = zU
	ok = zV
	jf = zX
	fd = zW
	goto hR
u:
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(Ap))) = jm
	Aq = m.G2
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = As + 4
	At = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = jj
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = jk
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = jl
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = jf
	Au = m.G2
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = Aw + 20
	ou = 0
	goto U
hS:
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 - 4
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	fe = z4
	goto hT
hU:
	z6 = m.G0
	ol = z6 - 16
	m.G0 = ol
	z7 = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	z8 = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	c1 = z7
	ff = base.B2i32(z8 == 0)
	fg = ol
	goto hV
hW:
	om = z9
	goto hX
hY:
	Aa = m.G1
	on = 0
	if base.B2i32(Aa == on)|base.B2i32(fe == on) != 0 {
		goto ic
	}
	jg = c1
id:
	Ad = m.G1
	if Ad == 0 {
		ot = jg
		goto ia
	}
	fh = jg
	goto hZ
ic:
	m.StepsLeft = b - 1
	Ab = Fn2815(m, c1, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		jj = c1
		jk = ff
		jl = fd
		jm = 0
		goto u
	}
	jg = Ab
	goto id
h0:
	oo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = oo
	fi = oo
	goto h1
h2:
	m.StepsLeft = b - 1
	Ag = Fn2814(m, fi, fh, 7, 24)
	a = m.M
	b = m.StepsLeft
	op = 1
	Ah = m.G1
	if Ah == op {
		jj = fh
		jk = fi
		jl = fd
		jm = op
		goto u
	}
	c2 = Ag
	goto h3
h4:
	oq = c2 + 20
	*(*int32)(unsafe.Add(a, uint32(oq))) = 0
	or = c2 + 12
	*(*int64)(unsafe.Add(a, uint32(or))) = 0
	jh = oq
	ji = or
	goto h5
h6:
	m.StepsLeft = b - 1
	Ak = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Al = m.G1
	if Al == 1 {
		jj = c2
		jk = jh
		jl = ji
		jm = 2
		goto u
	}
	os = Ak
	goto h7
h8:
	*(*int32)(unsafe.Add(a, uint32(ji))) = 0
	*(*int32)(unsafe.Add(a, uint32(jh))) = os
	goto h9
ib:
	m.G0 = fg + 16
	ou = ot
	goto U
b4:
	c4 = base.B2i32(ad == 0)
	a1 = ad & 3
	goto b5
b6:
	if c4 != 0 {
		c5 = c4
		goto j
	}
	if a1 != 0 {
		c5 = c4
		goto j
	}
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	jn = AA & 8
	if jn != 0 {
		c5 = jn
		goto j
	}
	jo = jn
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn6784(m, ad)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == 1 {
		f = aI
		g = bj
		h = jo
		i = a1
		j = bk
		k = cY
		l = d
		n = e
		o = cZ
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 19
		goto a
	}
	goto b9
ca:
	AE = m.G1
	if AE == 2 {
		goto ie
	}
	fj = ad
ig:
	AL = m.G1
	AM = m.G1
	if AM == 2 {
		goto ih
	}
	ov = 0
ii:
	if base.B2i32(AL == 0)|base.B2i32(ov == 0) != 0 {
		goto ij
	}
ik:
	AU = m.G1
	if AU == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	A5 = m.G1
	if A5 == 1 {
		f = aI
		g = bj
		h = c5
		i = a1
		j = bk
		k = cY
		l = d
		n = e
		o = cZ
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 20
		goto a
	}
	oy = ox
	goto cb
ie:
	AF = m.G2
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AF))) = AH - 4
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	fj = AK
	goto ig
im:
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = 0
	AX = m.G2
	AY = m.G2
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	ow = 4
	*(*int32)(unsafe.Add(a, uint32(AX))) = AZ + ow
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(A1))) = fj
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 + ow
	ox = 0
	goto V
ih:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 4
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	ov = AS
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn4984(m, fj)
	a = m.M
	b = m.StepsLeft
	AT = m.G1
	if AT == 1 {
		goto im
	}
	goto ik
il:
	ox = fj
	goto V
cc:
	A7 = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	A8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ad
	fk = A7
	fl = A8 >> 15
	fm = c + 96
	c6 = 1
	goto cd
ce:
	oz = 1
	m.StepsLeft = b - 1
	Ba = Fn3770(m, aI, fl, fk, 7, oz, fm)
	a = m.M
	b = m.StepsLeft
	Bb = m.G1
	if Bb == oz {
		f = aI
		g = bj
		h = fk
		i = a1
		j = fl
		k = fm
		l = d
		n = e
		o = c6
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 21
		goto a
	}
	b2 = Ba
	goto cf
cg:
	oA = b2 + 8
	oB = bj + 12
	jp = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = jp
	*(*int32)(unsafe.Add(a, uint32(oB))) = b2
	*(*int32)(unsafe.Add(a, uint32(jp+4))) = b2
	fn = base.B2i32(ad == 0)
	jq = jp
	jr = oA
	goto ch
ci:
	if fn != 0 {
		goto k
	}
	if a1 != 0 {
		goto k
	}
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn2819(m, aI, ad)
	a = m.M
	b = m.StepsLeft
	Bf = m.G1
	if Bf == 1 {
		f = aI
		g = fn
		h = jq
		i = a1
		j = b2
		k = jr
		l = d
		n = e
		o = c6
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 22
		goto a
	}
	goto k
cl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	aa = c6
	ab = c
	goto b
cn:
	aN = oC
	goto co
cp:
	b3 = 0
	Bj = m.G1
	if Bj == 2 {
		goto in
	}
	oD = b3
	oE = b3
	oF = b3
	ju = b3
	fp = b3
io:
	Bt = m.G1
	if Bt == 2 {
		goto ip
	}
	fq = b3
iq:
	BA = m.G1
	if BA == 0 {
		goto ir
	}
	c8 = oD
	fr = oE
	fs = oF
is:
	BE = m.G1
	if fr != 0 {
		goto it
	}
	oH = 1
iu:
	if oH != 0 {
		goto iv
	}
	ft = c8
iw:
	BJ = m.G1
	if BJ == 0 {
		goto ix
	}
	fu = fr
iy:
	BK = m.G1
	if base.B2i32(BK == 0)|base.B2i32(fq == 1) != 0 {
		goto iz
	}
	c9 = ft
iA:
	BN = m.G1
	if BN == 0 {
		goto iB
	}
	jw = fu
	jx = fp
iC:
	BO = m.G1
	if base.B2i32(BO == 0)|base.B2i32(fq == 2) != 0 {
		goto iD
	}
	oN = ju
iE:
	BR = m.G1
	if BR == 0 {
		goto iF
	}
iG:
	oO = c9
iH:
	BS = m.G1
	if BS == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	B2 = m.G1
	if B2 == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = fo
		l = d
		n = e
		o = js
		p = jt
		q = c
		r = aN
		s = C
		t = D
		u = E
		v = z
		w = 23
		goto a
	}
	oQ = oP
	goto cq
in:
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm - 20
	Bn = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bo = *(*int32)(unsafe.Add(a, uint32(c7)))
	Bp = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	Bq = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	Br = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	Bs = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	oD = Bo
	oE = Bp
	oF = Bq
	ju = Bs
	fp = Br
	goto io
v:
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = jB
	BV = m.G2
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BX + 4
	BY = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(da))) = jy
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = ju
	BZ = m.G2
	B0 = m.G2
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = B1 + 20
	oP = 0
	goto W
ip:
	Bu = m.G2
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bu))) = Bw - 4
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	fq = Bz
	goto iq
ir:
	BB = m.G0
	oG = BB - 16
	m.G0 = oG
	BC = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	BD = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	c8 = BC
	fr = base.B2i32(BD == 0)
	fs = oG
	goto is
it:
	oH = BE
	goto iu
iv:
	BF = m.G1
	oI = 0
	if base.B2i32(BF == oI)|base.B2i32(fq == oI) != 0 {
		goto iJ
	}
	jv = c8
iK:
	BI = m.G1
	if BI == 0 {
		oO = jv
		goto iH
	}
	ft = jv
	goto iw
iJ:
	m.StepsLeft = b - 1
	BG = Fn2815(m, c8, 8199, 24)
	a = m.M
	b = m.StepsLeft
	BH = m.G1
	if BH == 1 {
		jy = c8
		jz = fr
		jA = fp
		jB = 0
		goto v
	}
	jv = BG
	goto iK
ix:
	oJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = oJ
	fu = oJ
	goto iy
iz:
	m.StepsLeft = b - 1
	BL = Fn2814(m, fu, ft, 7, 24)
	a = m.M
	b = m.StepsLeft
	oK = 1
	BM = m.G1
	if BM == oK {
		jy = ft
		jz = fu
		jA = fp
		jB = oK
		goto v
	}
	c9 = BL
	goto iA
iB:
	oL = c9 + 20
	*(*int32)(unsafe.Add(a, uint32(oL))) = 0
	oM = c9 + 12
	*(*int64)(unsafe.Add(a, uint32(oM))) = 0
	jw = oL
	jx = oM
	goto iC
iD:
	m.StepsLeft = b - 1
	BP = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	BQ = m.G1
	if BQ == 1 {
		jy = c9
		jz = jw
		jA = jx
		jB = 2
		goto v
	}
	oN = BP
	goto iE
iF:
	*(*int32)(unsafe.Add(a, uint32(jx))) = 0
	*(*int32)(unsafe.Add(a, uint32(jw))) = oN
	goto iG
iI:
	m.G0 = fs + 16
	oP = oO
	goto W
cr:
	oR = js
	goto cs
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 10
	B5 = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	db = B5
	goto cv
cw:
	if db != 0 {
		dc = c + 192
		a4 = c + 188
		a5 = c + 184
		goto cx
	}
	b4 = an & -3
	de = jC
	a6 = jD
	a7 = jE
	goto l
cy:
	m.StepsLeft = b - 1
	B8 = Fn3884(m, aJ, dc, aK, aL, db, aN, a4, a5)
	a = m.M
	b = m.StepsLeft
	B9 = m.G1
	if B9 == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = db
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = dc
		t = a4
		u = a5
		v = z
		w = 24
		goto a
	}
	jF = B8
	goto cz
cA:
	fv = jF
	goto cB
cC:
	if fv != 0 {
		oV = fv
		oW = dc
		goto cH
	}
	dd = an & -3
	oT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if oT != 0 {
		b4 = dd
		de = oT
		a6 = a4
		a7 = a5
		goto l
	}
	oU = base.B2i32(dd == 0)
	if dd == 0 {
		b4 = dd
		de = oU
		a6 = a4
		a7 = a5
		goto l
	}
	jG = dd
	fw = oU
	goto cD
cE:
	m.StepsLeft = b - 1
	Cd = Fn1477(m, an)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = jG
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = fw
		t = a4
		u = a5
		v = z
		w = 25
		goto a
	}
	jH = Cd
	goto cF
cG:
	fx = jH
	b6 = 0
	b7 = fw
	b8 = a4
	b9 = a5
	goto m
cI:
	aa = 0
	ab = c
	goto b
cJ:
	Ci = base.B2i32(b4 == 0)
	if b4 == 0 {
		fx = Ci
		b6 = an
		b7 = de
		b8 = a6
		b9 = a7
		goto m
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)+188))
	df = oX
	b5 = base.B2i32(oX == 10)
	goto cK
cL:
	oY = Cj
	goto cM
cN:
	Ck = m.G1
	if base.B2i32(Ck == 0)|base.B2i32(x == 26) != 0 {
		goto iL
	}
	jI = df
iM:
	Cn = m.G1
	if Cn == 0 {
		fx = jI
		b6 = an
		b7 = b5
		b8 = a6
		b9 = a7
		goto m
	}
	jJ = jI
	goto cO
iL:
	m.StepsLeft = b - 1
	Cl = Fn1428(m, an, df)
	a = m.M
	b = m.StepsLeft
	Cm = m.G1
	if Cm == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = df
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = b5
		t = a6
		u = a7
		v = z
		w = 26
		goto a
	}
	jI = Cl
	goto iM
cP:
	m.StepsLeft = b - 1
	Cp = Fn1477(m, an)
	a = m.M
	b = m.StepsLeft
	Cq = m.G1
	if Cq == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = jJ
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = b5
		t = a6
		u = a7
		v = z
		w = 27
		goto a
	}
	oZ = Cp
	goto cQ
cR:
	o0 = an
	goto cS
cT:
	jK = a3 + 32
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	if jL != 0 {
		oS = jK
		a3 = jL
		an = b6
		jC = b7
		jD = b8
		jE = b9
		goto ct
	}
	jM = jK
	jN = jL
	goto cU
cW:
	o2 = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	Cv = base.B2i32(o2 == 0)
	if o2 == 0 {
		ak = W
		I = ai
		dv = X
		U = Y
		J = Z
		dw = bm
		dx = Cv
		ah = dg
		K = jO
		L = jP
		N = ca
		O = cb
		P = z
		goto o
	}
	jQ = Z + 24
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	o3 = 0
	o4 = base.B2i32(jR == o3)
	if o4 == o3 {
		goto iN
	}
	o8 = jR
	o9 = o4
iO:
	jT = o8
	fz = jQ
	fA = o9
	goto cX
iN:
	fy = jR
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(fy+24)))
	o6 = base.B2i32(o5 == 0)
	if o5 == 0 {
		ak = W
		I = ai
		dv = X
		U = Y
		J = Z
		dw = bm
		dx = fy
		ah = dg
		K = jQ
		L = o6
		N = ca
		O = cb
		P = z
		goto o
	}
	o7 = 32
	Cw = *(*int32)(unsafe.Add(a, uint32(fy+o7)))
	jS = *(*int32)(unsafe.Add(a, uint32(Cw+o7)))
	if jS != 0 {
		fy = jS
		goto iP
	}
	o8 = jS
	o9 = o6
	goto iO
cY:
	pa = 0
	Cy = m.G1
	if Cy == 2 {
		goto iQ
	}
	pb = pa
iR:
	CF = m.G1
	if CF == 2 {
		goto iS
	}
	pc = pa
iT:
	CM = m.G1
	if CM == 0 {
		goto iU
	}
	fB = pb
iV:
	CO = m.G1
	pd = 0
	if base.B2i32(CO == pd)|base.B2i32(pc == pd) != 0 {
		goto iW
	}
	jU = fB
iX:
	CR = m.G1
	if CR == 0 {
		goto iY
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	C2 = m.G1
	if C2 == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = bm
		l = d
		n = e
		o = jT
		p = dg
		q = c
		r = fz
		s = fA
		t = ca
		u = cb
		v = z
		w = 28
		goto a
	}
	jV = pf
	goto cZ
iQ:
	Cz = m.G2
	CA = m.G2
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = CB - 4
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	pb = CE
	goto iR
iZ:
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CT))) = 0
	CU = m.G2
	CV = m.G2
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	pe = 4
	*(*int32)(unsafe.Add(a, uint32(CU))) = CW + pe
	CX = m.G2
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	*(*int32)(unsafe.Add(a, uint32(CY))) = fB
	CZ = m.G2
	C0 = m.G2
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	*(*int32)(unsafe.Add(a, uint32(CZ))) = C1 + pe
	pf = 0
	goto X
iS:
	CG = m.G2
	CH = m.G2
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	*(*int32)(unsafe.Add(a, uint32(CG))) = CI - 4
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	pc = CL
	goto iT
iU:
	CN = *(*int32)(unsafe.Add(a, _consts[25]))
	fB = CN
	goto iV
iW:
	m.StepsLeft = b - 1
	CP = Fn2815(m, fB, 8, 40)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == 1 {
		goto iZ
	}
	jU = CP
	goto iX
iY:
	*(*int64)(unsafe.Add(a, uint32(jU+12))) = 2
	pf = jU
	goto X
c0:
	fC = *(*int32)(unsafe.Add(a, uint32(fz)))
	pg = base.B2i32(fC == 0)
	if fC == 0 {
		ci = W
		cj = ai
		ck = X
		cl = Y
		cm = Z
		cn = bm
		co = fC
		bo = jV
		cp = pg
		cq = fA
		cr = ca
		cs = cb
		ct = z
		goto D
	}
	at = bm + 1
	ph = fC
	pi = pg
	goto c1
c3:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = po
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = po
	pp = fD + 32
	C5 = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = 24
	C6 = *(*int32)(unsafe.Add(a, uint32(C5+pq)))
	C7 = *(*int32)(unsafe.Add(a, uint32(fD+pq)))
	fE = C7
	a8 = C6
	au = pp
	cc = c + 192
	cd = c + 188
	av = c + 180
	goto c4
c5:
	m.StepsLeft = b - 1
	C9 = Fn3884(m, W, cc, X, Y, fE, at, cd, av)
	a = m.M
	b = m.StepsLeft
	Da = m.G1
	if Da == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = fE
		p = aE
		q = c
		r = a8
		s = au
		t = cc
		u = cd
		v = av
		w = 29
		goto a
	}
	fF = C9
	goto c6
c7:
	Dc = base.B2i32(fF == 0)
	if fF == 0 {
		ka = W
		kb = ai
		kc = X
		kd = Y
		ke = Z
		kf = at
		kg = Dc
		kh = aE
		ki = a8
		kj = au
		kk = cc
		kl = cd
		km = av
		goto H
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(c)+180))
	fG = Dd
	goto c8
c9:
	if fG != 0 {
		j0 = fG
		aj = aE
		goto E
	}
	pr = base.B2i32(aE&-3 == 0)
	if aE&-3 == 0 {
		j0 = pr
		aj = aE
		goto E
	}
	jW = pr
	goto da
db:
	jX = 0
	Dg = m.G1
	if Dg == 2 {
		goto i0
	}
	ae = aE
	ps = jX
	dh = jX
i1:
	Do = m.G1
	if Do == 2 {
		goto i2
	}
	di = jX
i3:
	Dv = m.G1
	if Dv != 0 {
		goto i4
	}
	dj = base.B2i32(ae == 0)
i5:
	Dw = m.G1
	if Dw == 0 {
		goto i6
	}
	fI = dj
	fJ = dh
i7:
	Dx = m.G1
	if fJ != 0 {
		goto i8
	}
	pt = 1
i9:
	if pt != 0 {
		goto ja
	}
	ce = fI
jb:
	DC = m.G1
	DD = m.G1
	if DD != 0 {
		goto jc
	}
	fK = base.B2i32(uint32(ce) < 33554432)
jd:
	if fK != 0 {
		goto je
	}
	pw = 1
jf:
	if pw != 0 {
		goto jg
	}
jh:
	DH = m.G1
	if DH == 0 {
		goto ji
	}
	fL = ce
	fM = fK
jj:
	DJ = m.G1
	if fM != 0 {
		goto jk
	}
	pz = 1
jl:
	if pz != 0 {
		goto jm
	}
jn:
	DM = m.G1
	if DM == 0 {
		goto jo
	}
	fN = fL
	fO = fM
w:
	DN = m.G1
	if base.B2i32(DN == 0)|base.B2i32(di == 3) != 0 {
		goto jp
	}
jq:
	DP = m.G1
	if DP == 0 {
		goto jr
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	DZ = m.G1
	if DZ == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = jW
		p = aE
		q = c
		r = a8
		s = au
		t = cc
		u = cd
		v = av
		w = 30
		goto a
	}
	pA = fS
	goto dc
i0:
	Dh = m.G2
	Di = m.G2
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	*(*int32)(unsafe.Add(a, uint32(Dh))) = Dj - 12
	Dk = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(Dk)))
	Dl = *(*int32)(unsafe.Add(a, uint32(jY)))
	Dm = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	Dn = *(*int32)(unsafe.Add(a, uint32(jY)+8))
	ae = Dl
	ps = Dm
	dh = Dn
	goto i1
e:
	DQ = m.G2
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	*(*int32)(unsafe.Add(a, uint32(DR))) = fR
	DS = m.G2
	DT = m.G2
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(DS))) = DU + 4
	DV = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(DV)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = ae
	*(*int32)(unsafe.Add(a, uint32(jZ)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(jZ)+8)) = fQ
	DW = m.G2
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DW))) = DY + 12
	fS = 0
	goto d
i2:
	Dp = m.G2
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dr - 4
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	di = Du
	goto i3
i4:
	dj = ps
	goto i5
i6:
	if dj != 0 {
		fN = dj
		fO = dh
		goto w
	}
	if ae&3 != 0 {
		fN = dj
		fO = dh
		goto w
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fH&2048 != 0 {
		fN = fH
		fO = dh
		goto w
	}
	fI = fH
	fJ = base.B2i32(fH&16415 != 16389)
	goto i7
i8:
	pt = Dx
	goto i9
ja:
	Dy = m.G1
	pu = 0
	if base.B2i32(Dy == pu)|base.B2i32(di == pu) != 0 {
		goto js
	}
jt:
	DA = m.G1
	if DA != 0 {
		goto ju
	}
	DB = *(*int32)(unsafe.Add(a, uint32(ae)))
	pv = DB
jv:
	ce = pv
	goto jb
js:
	m.StepsLeft = b - 1
	Fn5918(m, ae)
	a = m.M
	b = m.StepsLeft
	Dz = m.G1
	if Dz == 1 {
		fP = fI
		fQ = fJ
		fR = 0
		goto e
	}
	goto jt
ju:
	pv = fI
	goto jv
jc:
	fK = fJ
	goto jd
je:
	pw = DC
	goto jf
jg:
	DE = m.G1
	if base.B2i32(DE == 0)|base.B2i32(di == 1) != 0 {
		goto jw
	}
jx:
	DG = m.G1
	if DG == 0 {
		goto jy
	}
	goto jh
jw:
	m.StepsLeft = b - 1
	Fn3086(m, ae, 1936, 0)
	a = m.M
	b = m.StepsLeft
	px = 1
	DF = m.G1
	if DF == px {
		fP = ce
		fQ = fK
		fR = px
		goto e
	}
	goto jx
jy:
	fS = ae
	goto d
ji:
	if ce&32768 != 0 {
		py = ae + 16
		m.StepsLeft = b - 1
		Fn5813(m, py)
		a = m.M
		b = m.StepsLeft
		DI = *(*int32)(unsafe.Add(a, uint32(ae)))
		fL = py
		fM = base.B2i32(DI&-33521664 != 32768)
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce & 16809983
	fS = ae
	goto d
jk:
	pz = DJ
	goto jl
jm:
	DK = m.G1
	if base.B2i32(DK == 0)|base.B2i32(di == 2) != 0 {
		goto jz
	}
jA:
	goto jn
jz:
	m.StepsLeft = b - 1
	Fn5845(m, fL)
	a = m.M
	b = m.StepsLeft
	DL = m.G1
	if DL == 1 {
		fP = fL
		fQ = fM
		fR = 2
		goto e
	}
	goto jA
jo:
	fS = ae
	goto d
jp:
	m.StepsLeft = b - 1
	Fn2455(m, ae)
	a = m.M
	b = m.StepsLeft
	DO = m.G1
	if DO == 1 {
		fP = fN
		fQ = fO
		fR = 3
		goto e
	}
	goto jq
jr:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	pB = aE
	goto de
df:
	fT = c + 192
	aO = c + 184
	aP = c + 180
	goto dg
dh:
	m.StepsLeft = b - 1
	D3 = Fn3884(m, W, fT, X, Y, a8, at, aO, aP)
	a = m.M
	b = m.StepsLeft
	D4 = m.G1
	if D4 == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = fT
		p = aj
		q = c
		r = a8
		s = au
		t = aO
		u = aP
		v = av
		w = 31
		goto a
	}
	fU = D3
	goto di
dj:
	D6 = base.B2i32(fU == 0)
	if fU == 0 {
		ka = W
		kb = ai
		kc = X
		kd = Y
		ke = Z
		kf = at
		kg = D6
		kh = aj
		ki = a8
		kj = au
		kk = aO
		kl = aP
		km = av
		goto H
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	bn = aj & -3
	fV = D7
	goto dk
dl:
	if fV != 0 {
		dn = bn
		f9 = fV
		goto F
	}
	pC = base.B2i32(bn == 0)
	if bn == 0 {
		dn = bn
		f9 = pC
		goto F
	}
	fW = pC
	goto dm
dn:
	j1 = 0
	Ea = m.G1
	if Ea == 2 {
		goto jB
	}
	af = aj
	pD = j1
	dk = j1
jC:
	Ei = m.G1
	if Ei == 2 {
		goto jD
	}
	dl = j1
jE:
	Ep = m.G1
	if Ep != 0 {
		goto jF
	}
	dm = base.B2i32(af == 0)
jG:
	Eq = m.G1
	if Eq == 0 {
		goto jH
	}
	fY = dm
	fZ = dk
jI:
	Er = m.G1
	if fZ != 0 {
		goto jJ
	}
	pE = 1
jK:
	if pE != 0 {
		goto jL
	}
	cf = fY
jM:
	Ew = m.G1
	Ex = m.G1
	if Ex != 0 {
		goto jN
	}
	f0 = base.B2i32(uint32(cf) < 33554432)
jO:
	if f0 != 0 {
		goto jP
	}
	pH = 1
jQ:
	if pH != 0 {
		goto jR
	}
jS:
	EB = m.G1
	if EB == 0 {
		goto jT
	}
	f1 = cf
	f2 = f0
jU:
	ED = m.G1
	if f2 != 0 {
		goto jV
	}
	pK = 1
jW:
	if pK != 0 {
		goto jX
	}
jY:
	EG = m.G1
	if EG == 0 {
		goto jZ
	}
	f3 = f1
	f4 = f2
x:
	EH = m.G1
	if base.B2i32(EH == 0)|base.B2i32(dl == 3) != 0 {
		goto j0
	}
j1:
	EJ = m.G1
	if EJ == 0 {
		goto j2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ET = m.G1
	if ET == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = bn
		p = aj
		q = c
		r = fW
		s = au
		t = aO
		u = aP
		v = av
		w = 32
		goto a
	}
	j4 = f8
	goto do
jB:
	Eb = m.G2
	Ec = m.G2
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = Ed - 12
	Ee = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(Ee)))
	Ef = *(*int32)(unsafe.Add(a, uint32(j2)))
	Eg = *(*int32)(unsafe.Add(a, uint32(j2)+4))
	Eh = *(*int32)(unsafe.Add(a, uint32(j2)+8))
	af = Ef
	pD = Eg
	dk = Eh
	goto jC
g:
	EK = m.G2
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	*(*int32)(unsafe.Add(a, uint32(EL))) = f7
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO + 4
	EP = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = af
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = f6
	EQ = m.G2
	ER = m.G2
	ES = *(*int32)(unsafe.Add(a, uint32(ER)))
	*(*int32)(unsafe.Add(a, uint32(EQ))) = ES + 12
	f8 = 0
	goto f
jD:
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El - 4
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	dl = Eo
	goto jE
jF:
	dm = pD
	goto jG
jH:
	if dm != 0 {
		f3 = dm
		f4 = dk
		goto x
	}
	if af&3 != 0 {
		f3 = dm
		f4 = dk
		goto x
	}
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if fX&2048 != 0 {
		f3 = fX
		f4 = dk
		goto x
	}
	fY = fX
	fZ = base.B2i32(fX&16415 != 16389)
	goto jI
jJ:
	pE = Er
	goto jK
jL:
	Es = m.G1
	pF = 0
	if base.B2i32(Es == pF)|base.B2i32(dl == pF) != 0 {
		goto j3
	}
j4:
	Eu = m.G1
	if Eu != 0 {
		goto j5
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(af)))
	pG = Ev
j6:
	cf = pG
	goto jM
j3:
	m.StepsLeft = b - 1
	Fn5918(m, af)
	a = m.M
	b = m.StepsLeft
	Et = m.G1
	if Et == 1 {
		f5 = fY
		f6 = fZ
		f7 = 0
		goto g
	}
	goto j4
j5:
	pG = fY
	goto j6
jN:
	f0 = fZ
	goto jO
jP:
	pH = Ew
	goto jQ
jR:
	Ey = m.G1
	if base.B2i32(Ey == 0)|base.B2i32(dl == 1) != 0 {
		goto j7
	}
j8:
	EA = m.G1
	if EA == 0 {
		goto j9
	}
	goto jS
j7:
	m.StepsLeft = b - 1
	Fn3086(m, af, 1936, 0)
	a = m.M
	b = m.StepsLeft
	pI = 1
	Ez = m.G1
	if Ez == pI {
		f5 = cf
		f6 = f0
		f7 = pI
		goto g
	}
	goto j8
j9:
	f8 = af
	goto f
jT:
	if cf&32768 != 0 {
		pJ = af + 16
		m.StepsLeft = b - 1
		Fn5813(m, pJ)
		a = m.M
		b = m.StepsLeft
		EC = *(*int32)(unsafe.Add(a, uint32(af)))
		f1 = pJ
		f2 = base.B2i32(EC&-33521664 != 32768)
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cf & 16809983
	f8 = af
	goto f
jV:
	pK = ED
	goto jW
jX:
	EE = m.G1
	if base.B2i32(EE == 0)|base.B2i32(dl == 2) != 0 {
		goto ka
	}
kb:
	goto jY
ka:
	m.StepsLeft = b - 1
	Fn5845(m, f1)
	a = m.M
	b = m.StepsLeft
	EF = m.G1
	if EF == 1 {
		f5 = f1
		f6 = f2
		f7 = 2
		goto g
	}
	goto kb
jZ:
	f8 = af
	goto f
j0:
	m.StepsLeft = b - 1
	Fn2455(m, af)
	a = m.M
	b = m.StepsLeft
	EI = m.G1
	if EI == 1 {
		f5 = f3
		f6 = f4
		f7 = 3
		goto g
	}
	goto j1
j2:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	gt = j4
	ds = 0
	dt = fW
	du = aO
	goto n
dq:
	EW = base.B2i32(dn == 0)
	if dn == 0 {
		gt = EW
		ds = aj
		dt = f9
		du = aO
		goto n
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+188))
	cg = pL
	ga = base.B2i32(pL == 10)
	goto dr
ds:
	if ga != 0 {
		gd = cg
		ge = ga
		gf = aO
		goto G
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+184))
	pM = base.B2i32(gb == 10)
	if gb == 10 {
		gd = cg
		ge = gb
		gf = pM
		goto G
	}
	do = gb
	gc = pM
	goto dt
du:
	m.StepsLeft = b - 1
	EZ = Fn3127(m, aj, cg, do)
	a = m.M
	b = m.StepsLeft
	E0 = m.G1
	if E0 == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = cg
		p = aj
		q = c
		r = do
		s = au
		t = gc
		u = aP
		v = av
		w = 33
		goto a
	}
	j5 = EZ
	goto dv
dw:
	j6 = 0
	E3 = m.G1
	if E3 == 2 {
		goto kc
	}
	ag = aj
	pN = j6
	dp = j6
kd:
	Fb = m.G1
	if Fb == 2 {
		goto ke
	}
	dq = j6
kf:
	Fi = m.G1
	if Fi != 0 {
		goto kg
	}
	dr = base.B2i32(ag == 0)
kh:
	Fj = m.G1
	if Fj == 0 {
		goto ki
	}
	gh = dr
	gi = dp
kj:
	Fk = m.G1
	if gi != 0 {
		goto kk
	}
	pO = 1
kl:
	if pO != 0 {
		goto km
	}
	ch = gh
kn:
	Fp = m.G1
	Fq = m.G1
	if Fq != 0 {
		goto ko
	}
	gj = base.B2i32(uint32(ch) < 33554432)
kp:
	if gj != 0 {
		goto kq
	}
	pR = 1
kr:
	if pR != 0 {
		goto ks
	}
kt:
	Fu = m.G1
	if Fu == 0 {
		goto ku
	}
	gk = ch
	gl = gj
kv:
	Fw = m.G1
	if gl != 0 {
		goto kw
	}
	pU = 1
kx:
	if pU != 0 {
		goto ky
	}
kz:
	Fz = m.G1
	if Fz == 0 {
		goto kA
	}
	gm = gk
	gn = gl
y:
	FA = m.G1
	if base.B2i32(FA == 0)|base.B2i32(dq == 3) != 0 {
		goto kB
	}
kC:
	FC = m.G1
	if FC == 0 {
		goto kD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	FM = m.G1
	if FM == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = gd
		p = aj
		q = c
		r = ge
		s = au
		t = gf
		u = aP
		v = av
		w = 34
		goto a
	}
	pV = gs
	goto dx
kc:
	E4 = m.G2
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	*(*int32)(unsafe.Add(a, uint32(E4))) = E6 - 12
	E7 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(E7)))
	E8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	E9 = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	Fa = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	ag = E8
	pN = E9
	dp = Fa
	goto kd
i:
	FD = m.G2
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = gr
	FF = m.G2
	FG = m.G2
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	*(*int32)(unsafe.Add(a, uint32(FF))) = FH + 4
	FI = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(FI)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ag
	*(*int32)(unsafe.Add(a, uint32(j8)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(j8)+8)) = gq
	FJ = m.G2
	FK = m.G2
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	*(*int32)(unsafe.Add(a, uint32(FJ))) = FL + 12
	gs = 0
	goto h
ke:
	Fc = m.G2
	Fd = m.G2
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	*(*int32)(unsafe.Add(a, uint32(Fc))) = Fe - 4
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	dq = Fh
	goto kf
kg:
	dr = pN
	goto kh
ki:
	if dr != 0 {
		gm = dr
		gn = dp
		goto y
	}
	if ag&3 != 0 {
		gm = dr
		gn = dp
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gg&2048 != 0 {
		gm = gg
		gn = dp
		goto y
	}
	gh = gg
	gi = base.B2i32(gg&16415 != 16389)
	goto kj
kk:
	pO = Fk
	goto kl
km:
	Fl = m.G1
	pP = 0
	if base.B2i32(Fl == pP)|base.B2i32(dq == pP) != 0 {
		goto kE
	}
kF:
	Fn = m.G1
	if Fn != 0 {
		goto kG
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(ag)))
	pQ = Fo
kH:
	ch = pQ
	goto kn
kE:
	m.StepsLeft = b - 1
	Fn5918(m, ag)
	a = m.M
	b = m.StepsLeft
	Fm = m.G1
	if Fm == 1 {
		gp = gh
		gq = gi
		gr = 0
		goto i
	}
	goto kF
kG:
	pQ = gh
	goto kH
ko:
	gj = gi
	goto kp
kq:
	pR = Fp
	goto kr
ks:
	Fr = m.G1
	if base.B2i32(Fr == 0)|base.B2i32(dq == 1) != 0 {
		goto kI
	}
kJ:
	Ft = m.G1
	if Ft == 0 {
		goto kK
	}
	goto kt
kI:
	m.StepsLeft = b - 1
	Fn3086(m, ag, 1936, 0)
	a = m.M
	b = m.StepsLeft
	pS = 1
	Fs = m.G1
	if Fs == pS {
		gp = ch
		gq = gj
		gr = pS
		goto i
	}
	goto kJ
kK:
	gs = ag
	goto h
ku:
	if ch&32768 != 0 {
		pT = ag + 16
		m.StepsLeft = b - 1
		Fn5813(m, pT)
		a = m.M
		b = m.StepsLeft
		Fv = *(*int32)(unsafe.Add(a, uint32(ag)))
		gk = pT
		gl = base.B2i32(Fv&-33521664 != 32768)
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch & 16809983
	gs = ag
	goto h
kw:
	pU = Fw
	goto kx
ky:
	Fx = m.G1
	if base.B2i32(Fx == 0)|base.B2i32(dq == 2) != 0 {
		goto kL
	}
kM:
	goto kz
kL:
	m.StepsLeft = b - 1
	Fn5845(m, gk)
	a = m.M
	b = m.StepsLeft
	Fy = m.G1
	if Fy == 1 {
		gp = gk
		gq = gl
		gr = 2
		goto i
	}
	goto kM
kA:
	gs = ag
	goto h
kB:
	m.StepsLeft = b - 1
	Fn2455(m, ag)
	a = m.M
	b = m.StepsLeft
	FB = m.G1
	if FB == 1 {
		gp = gm
		gq = gn
		gr = 3
		goto i
	}
	goto kC
kD:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	pW = aj
	goto dz
dA:
	FP = *(*int32)(unsafe.Add(a, uint32(au)))
	j9 = *(*int32)(unsafe.Add(a, uint32(FP+32)))
	if j9 != 0 {
		fD = j9
		aE = ds
		pj = dt
		pk = au
		pl = du
		pm = aP
		pn = av
		goto c2
	}
	pX = j9
	goto dB
dC:
	switch bo {
	case 0:
		bp = ci
		dO = cj
		rC = ck
		ha = cl
		ba = cm
		hb = cn
		rD = co
		hc = bo
		hd = cp
		he = cq
		hf = cr
		hg = cs
		hh = ct
		goto ez
	default:
		aU = ci
		d1 = cj
		lF = ck
		lG = cl
		d2 = cm
		br = cn
		bs = d
		bt = e
		lH = co
		ht = bo
		bu = x
		aV = c
		bv = cp
		bw = cq
		bx = cr
		by = cs
		bz = ct
		goto fb
	case 2:
		aT = ci
		bq = cj
		r5 = ck
		hl = cl
		ax = cm
		cz = cn
		r6 = co
		hm = bo
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		goto eQ
	}
dD:
	aa = 0
	ab = c
	goto b
dE:
	gu = dv
	goto dF
dG:
	if gu != 0 {
		g8 = ak
		lw = gu
		lx = U
		ly = dw
		rB = dx
		lz = ah
		goto et
	}
	FU = *(*int32)(unsafe.Add(a, uint32(U)))
	pY = int32(uint32(FU)>>8) & 127
	dy = 2
	S = pY - 29
	aQ = pY
	goto dH
dI:
	switch S {
	case 0:
		qc = dy
		qd = aQ
		goto dN
	case 1, 2, 3, 4, 5, 6:
		dG = dy
		a9 = aQ
		goto I
	case 7:
		ay = ak
		aF = I
		aC = dy
		tc = U
		aD = J
		td = S
		bd = d
		be = e
		te = aQ
		mc = ah
		bO = x
		ao = c
		bP = K
		bQ = L
		bR = N
		bS = O
		bT = P
		goto fC
	default:
	}
	gv = aQ - 88
	switch gv {
	case 0:
	case 1:
		kB = gv
		kC = aQ
		goto dP
	default:
		dG = gv
		a9 = aQ
		goto I
	}
	gw = gv
	goto dJ
dK:
	cu = 0
	FX = m.G1
	if FX == 2 {
		goto kN
	}
	pZ = cu
	p0 = cu
	p1 = cu
	kn = cu
	gx = cu
kO:
	F7 = m.G1
	if F7 == 2 {
		goto kP
	}
	gy = cu
kQ:
	Ge = m.G1
	if Ge == 0 {
		goto kR
	}
	dA = pZ
	gz = p0
	gA = p1
kS:
	Gi = m.G1
	if gz != 0 {
		goto kT
	}
	p3 = 1
kU:
	if p3 != 0 {
		goto kV
	}
	gB = dA
kW:
	Gn = m.G1
	if Gn == 0 {
		goto kX
	}
	gC = gz
kY:
	Go = m.G1
	if base.B2i32(Go == 0)|base.B2i32(gy == 1) != 0 {
		goto kZ
	}
	dB = gB
k0:
	Gr = m.G1
	if Gr == 0 {
		goto k1
	}
	kp = gC
	kq = gx
k2:
	Gs = m.G1
	if base.B2i32(Gs == 0)|base.B2i32(gy == 2) != 0 {
		goto k3
	}
	p9 = kn
k4:
	Gv = m.G1
	if Gv == 0 {
		goto k5
	}
k6:
	qa = dB
k7:
	Gw = m.G1
	if Gw == 0 {
		goto k8
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	GG = m.G1
	if GG == 1 {
		f = ak
		g = I
		h = gw
		i = U
		j = J
		k = S
		l = d
		n = e
		o = aQ
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 35
		goto a
	}
	kv = qb
	goto dL
kN:
	FY = m.G2
	FZ = m.G2
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = F0 - 20
	F1 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(F1)))
	F2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	F3 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	F4 = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	F5 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	F6 = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	pZ = F2
	p0 = F3
	p1 = F4
	kn = F6
	gx = F5
	goto kO
z:
	Gx = m.G2
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	*(*int32)(unsafe.Add(a, uint32(Gy))) = ku
	Gz = m.G2
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB + 4
	GC = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(GC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = kr
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = kt
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = kn
	GD = m.G2
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GD))) = GF + 20
	qb = 0
	goto Y
kP:
	F8 = m.G2
	F9 = m.G2
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(F8))) = Ga - 4
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	gy = Gd
	goto kQ
kR:
	Gf = m.G0
	p2 = Gf - 16
	m.G0 = p2
	Gg = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Gh = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	dA = Gg
	gz = base.B2i32(Gh == 0)
	gA = p2
	goto kS
kT:
	p3 = Gi
	goto kU
kV:
	Gj = m.G1
	p4 = 0
	if base.B2i32(Gj == p4)|base.B2i32(gy == p4) != 0 {
		goto k9
	}
	ko = dA
la:
	Gm = m.G1
	if Gm == 0 {
		qa = ko
		goto k7
	}
	gB = ko
	goto kW
k9:
	m.StepsLeft = b - 1
	Gk = Fn2815(m, dA, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Gl = m.G1
	if Gl == 1 {
		kr = dA
		ks = gz
		kt = gx
		ku = 0
		goto z
	}
	ko = Gk
	goto la
kX:
	p5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gA)+12)) = p5
	gC = p5
	goto kY
kZ:
	m.StepsLeft = b - 1
	Gp = Fn2814(m, gC, gB, 7, 24)
	a = m.M
	b = m.StepsLeft
	p6 = 1
	Gq = m.G1
	if Gq == p6 {
		kr = gB
		ks = gC
		kt = gx
		ku = p6
		goto z
	}
	dB = Gp
	goto k0
k1:
	p7 = dB + 20
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = dB + 12
	*(*int64)(unsafe.Add(a, uint32(p8))) = 0
	kp = p7
	kq = p8
	goto k2
k3:
	m.StepsLeft = b - 1
	Gt = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Gu = m.G1
	if Gu == 1 {
		kr = dB
		ks = kp
		kt = kq
		ku = 2
		goto z
	}
	p9 = Gt
	goto k4
k5:
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	*(*int32)(unsafe.Add(a, uint32(kp))) = p9
	goto k6
k8:
	m.G0 = gA + 16
	qb = qa
	goto Y
dO:
	cv = *(*int32)(unsafe.Add(a, uint32(U+24)))
	qe = base.B2i32(cv == 0)
	if cv == 0 {
		gN = ak
		qO = qe
		kW = cv
		goto d3
	}
	gD = 0
	GJ = m.G0
	kw = GJ - 16
	if 174 < uint32(cv) {
		goto lb
	}
	dD = cv
lc:
	if dD == 0 {
		kA = gD
		goto Z
	}
	GK = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(GK) <= uint32(dD) {
		kA = gD
		goto Z
	}
	kx = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(kw)+12)) = kx
	qf = kx + 20
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(kx+16))))
	if GL&1 == 0 {
		goto ld
	}
	ky = qf
le:
	qg = int32(uint32(dD) >> 9)
	GN = *(*int32)(unsafe.Add(a, uint32(ky)))
	if uint32(GN) <= uint32(qg) {
		gE = gD
		goto aa
	}
	GO = *(*int32)(unsafe.Add(a, uint32(ky+4)))
	kz = *(*int32)(unsafe.Add(a, uint32(GO+qg<<2)))
	if kz == 0 {
		gE = gD
		goto aa
	}
	qh = kz + 20
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(kz+16))))
	if GP&1 != 0 {
		goto lf
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = GQ
lg:
	gE = qi + dD&511<<3 + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(kw)+8)) = kw + 12
	if gE == 0 {
		goto lh
	}
	GR = *(*int32)(unsafe.Add(a, uint32(gE+4)))
	kA = GR
Z:
	qj = kA
li:
	eb = ak
	ec = I
	ed = qe
	ee = U
	cI = J
	ef = S
	eg = d
	eh = e
	cJ = qj
	ei = ah
	ej = x
	ek = c
	el = K
	em = L
	en = N
	eo = O
	ep = P
	goto p
lb:
	dD = int32(uint32(cv) >> 4)
	goto lc
ld:
	GM = *(*int32)(unsafe.Add(a, uint32(qf)))
	ky = GM
	goto le
lf:
	qi = qh
	goto lg
lh:
	qj = 0
	goto li
dQ:
	qk = 2
	ql = 0
	GT = m.G1
	if GT == qk {
		goto lj
	}
	gF = 16917665
	kE = qk
	qm = ql
lk:
	G4 = m.G1
	if G4 == 2 {
		goto ll
	}
	qn = ql
lm:
	Hb = m.G1
	if Hb == 0 {
		goto ln
	}
	kF = qm
lo:
	Hd = m.G1
	qo = 0
	if base.B2i32(Hd == qo)|base.B2i32(qn == qo) != 0 {
		goto lp
	}
	qq = gF
lq:
	Hg = m.G1
	if Hg == 0 {
		goto lr
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Hq = m.G1
	if Hq == 1 {
		f = ak
		g = I
		h = kB
		i = U
		j = J
		k = S
		l = d
		n = e
		o = kC
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 36
		goto a
	}
	dE = qr
	goto dR
lj:
	GU = m.G2
	GV = m.G2
	GW = *(*int32)(unsafe.Add(a, uint32(GV)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = GW - 12
	GX = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(GX)))
	GY = *(*int32)(unsafe.Add(a, uint32(kD)))
	GZ = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	G3 = *(*int32)(unsafe.Add(a, uint32(kD)+8))
	gF = GY
	kE = GZ
	qm = G3
	goto lk
ls:
	Hh = m.G2
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)))
	*(*int32)(unsafe.Add(a, uint32(Hi))) = qp
	Hj = m.G2
	Hk = m.G2
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)))
	*(*int32)(unsafe.Add(a, uint32(Hj))) = Hl + 4
	Hm = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = gF
	*(*int32)(unsafe.Add(a, uint32(kG)+4)) = kE
	*(*int32)(unsafe.Add(a, uint32(kG)+8)) = kF
	Hn = m.G2
	Ho = m.G2
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(Hn))) = Hp + 12
	qr = 0
	goto ab
ll:
	G5 = m.G2
	G6 = m.G2
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, uint32(G5))) = G7 - 4
	G8 = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	qn = Ha
	goto lm
ln:
	Hc = *(*int32)(unsafe.Add(a, _consts[11]))
	kF = Hc
	goto lo
lp:
	qp = 0
	m.StepsLeft = b - 1
	He = Fn5906(m, kF, gF, kE, qp)
	a = m.M
	b = m.StepsLeft
	Hf = m.G1
	if Hf == 1 {
		goto ls
	}
	qq = He
	goto lq
lr:
	qr = qq
	goto ab
dS:
	kH = *(*int32)(unsafe.Add(a, uint32(U+24)))
	gG = 0
	Hs = m.G0
	kI = Hs - 16
	if 174 < uint32(kH) {
		goto lt
	}
	dF = kH
lu:
	if dF == 0 {
		kM = gG
		goto ac
	}
	Ht = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(Ht) <= uint32(dF) {
		kM = gG
		goto ac
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(kI)+12)) = kJ
	qs = kJ + 20
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(kJ+16))))
	if Hu&1 == 0 {
		goto lv
	}
	kK = qs
lw:
	qt = int32(uint32(dF) >> 9)
	Hw = *(*int32)(unsafe.Add(a, uint32(kK)))
	if uint32(Hw) <= uint32(qt) {
		gH = gG
		goto ad
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(kK+4)))
	kL = *(*int32)(unsafe.Add(a, uint32(Hx+qt<<2)))
	if kL == 0 {
		gH = gG
		goto ad
	}
	qu = kL + 20
	Hy = int32(*(*uint8)(unsafe.Add(a, uint32(kL+16))))
	if Hy&1 != 0 {
		goto lx
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = Hz
ly:
	gH = qv + dF&511<<3 + 8
ad:
	*(*int32)(unsafe.Add(a, uint32(kI)+8)) = kI + 12
	if gH == 0 {
		goto lz
	}
	HA = *(*int32)(unsafe.Add(a, uint32(gH+4)))
	kM = HA
ac:
	qw = kM
lA:
	gI = qw
	goto dT
lt:
	dF = int32(uint32(kH) >> 4)
	goto lu
lv:
	Hv = *(*int32)(unsafe.Add(a, uint32(qs)))
	kK = Hv
	goto lw
lx:
	qv = qu
	goto ly
lz:
	qw = 0
	goto lA
dU:
	kN = 0
	HC = m.G1
	if HC == 2 {
		goto lB
	}
	kP = dE
	aR = gI
	qx = kN
lC:
	HK = m.G1
	if HK == 2 {
		goto lD
	}
	kQ = kN
lE:
	HR = m.G1
	if HR == 0 {
		goto lF
	}
	qy = kN
	gJ = qx
lG:
	HT = m.G1
	if HT == 0 {
		goto lH
	}
lI:
	HV = m.G1
	qz = 0
	if base.B2i32(HV == qz)|base.B2i32(kQ == qz) != 0 {
		goto lJ
	}
	kS = aR
lK:
	HY = m.G1
	if HY == 0 {
		goto lL
	}
lM:
	gK = kS
lN:
	HZ = m.G1
	if base.B2i32(HZ == 0)|base.B2i32(kQ == 1) != 0 {
		goto lO
	}
	qB = gK
lP:
	H2 = m.G1
	if H2 == 0 {
		goto lQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Ic = m.G1
	if Ic == 1 {
		f = ak
		g = I
		h = gI
		i = U
		j = J
		k = S
		l = d
		n = e
		o = dE
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 37
		goto a
	}
	kU = qE
	goto dV
lB:
	HD = m.G2
	HE = m.G2
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	*(*int32)(unsafe.Add(a, uint32(HD))) = HF - 12
	HG = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(HG)))
	HH = *(*int32)(unsafe.Add(a, uint32(kO)))
	HI = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	HJ = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	kP = HH
	aR = HI
	qx = HJ
	goto lC
af:
	H3 = m.G2
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)))
	*(*int32)(unsafe.Add(a, uint32(H4))) = qD
	H5 = m.G2
	H6 = m.G2
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	*(*int32)(unsafe.Add(a, uint32(H5))) = H7 + 4
	H8 = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kP
	*(*int32)(unsafe.Add(a, uint32(kT)+4)) = qC
	*(*int32)(unsafe.Add(a, uint32(kT)+8)) = gJ
	H9 = m.G2
	Ia = m.G2
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	*(*int32)(unsafe.Add(a, uint32(H9))) = Ib + 12
	qE = 0
	goto ae
lD:
	HL = m.G2
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HN - 4
	HO = m.G2
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	kQ = HQ
	goto lE
lF:
	HS = m.G0
	kR = HS - 16
	m.G0 = kR
	*(*int32)(unsafe.Add(a, uint32(kR)+12)) = aR
	qy = base.B2i32(aR == 0)
	gJ = kR
	goto lG
lH:
	if qy != 0 {
		goto ag
	}
	if aR&3 != 0 {
		goto ag
	}
	HU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if HU&31 == 5 {
		gK = aR
		goto lN
	}
ag:
	goto lI
lJ:
	m.StepsLeft = b - 1
	HW = Fn4447(m, aR, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	HX = m.G1
	if HX == 1 {
		qC = aR
		qD = 0
		goto af
	}
	kS = HW
	goto lK
lL:
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = kS
	goto lM
lO:
	m.StepsLeft = b - 1
	H0 = Fn5987(m, kP, gK)
	a = m.M
	b = m.StepsLeft
	qA = 1
	H1 = m.G1
	if H1 == qA {
		qC = gK
		qD = qA
		goto af
	}
	qB = H0
	goto lP
lQ:
	m.G0 = gJ + 16
	qE = qB
	goto ae
dW:
	kV = 0
	If = m.G1
	if If == 2 {
		goto lR
	}
	qG = kV
	qH = kV
lS:
	Im = m.G1
	if Im == 2 {
		goto lT
	}
	qI = kV
lU:
	It = m.G1
	if It == 0 {
		goto lV
	}
	gL = qG
	dH = qH
lW:
	Iw = m.G1
	if Iw == 0 {
		goto lX
	}
lY:
	Ix = m.G1
	qL = 0
	if base.B2i32(Ix == qL)|base.B2i32(qI == qL) != 0 {
		goto lZ
	}
l0:
	Iz = m.G1
	if Iz == 0 {
		goto l1
	}
l2:
	IA = m.G1
	if IA == 0 {
		goto l3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	IK = m.G1
	if IK == 1 {
		f = ak
		g = I
		h = dG
		i = U
		j = J
		k = S
		l = d
		n = e
		o = a9
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 38
		goto a
	}
	gM = qN
	goto dX
lR:
	Ig = m.G2
	Ih = m.G2
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)))
	*(*int32)(unsafe.Add(a, uint32(Ig))) = Ii - 8
	Ij = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(Ij)))
	Ik = *(*int32)(unsafe.Add(a, uint32(qF)))
	Il = *(*int32)(unsafe.Add(a, uint32(qF)+4))
	qG = Il
	qH = Ik
	goto lS
l4:
	IB = m.G2
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	*(*int32)(unsafe.Add(a, uint32(IC))) = 0
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF + 4
	IG = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(IG)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = dH
	*(*int32)(unsafe.Add(a, uint32(qM)+4)) = gL
	IH = m.G2
	II = m.G2
	IJ = *(*int32)(unsafe.Add(a, uint32(II)))
	*(*int32)(unsafe.Add(a, uint32(IH))) = IJ + 8
	qN = 0
	goto ah
lT:
	In = m.G2
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Ip - 4
	Iq = m.G2
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	qI = Is
	goto lU
lV:
	Iu = m.G0
	qJ = Iu - 16
	m.G0 = qJ
	if uint32(a9) <= 111 {
		goto l5
	}
	qK = 0
l6:
	gL = qK
	dH = qJ
	goto lW
l5:
	Iv = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[28])))
	qK = Iv
	goto l6
lX:
	if gL != 0 {
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = a9
	goto lY
lZ:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, dH)
	a = m.M
	b = m.StepsLeft
	Iy = m.G1
	if Iy == 1 {
		goto l4
	}
	goto l0
l1:
	base.Wasm_trap_unreachable()
	for {
	}
l3:
	m.G0 = dH + 16
	qN = gL
	goto ah
dY:
	*(*int32)(unsafe.Add(a, uint32(c))) = gM
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn2365(m, 16809172, c)
	a = m.M
	b = m.StepsLeft
	IN = m.G1
	if IN == 1 {
		f = gM
		g = I
		h = dG
		i = U
		j = J
		k = S
		l = d
		n = e
		o = a9
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 39
		goto a
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	qP = U + 32
	IQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	kX = qP
	cw = IQ
	goto d5
d6:
	cx = 0
	IS = m.G1
	if IS == 2 {
		goto l7
	}
	qQ = cx
	qR = cx
	qS = cx
	kY = cx
	gO = cx
l8:
	I2 = m.G1
	if I2 == 2 {
		goto l9
	}
	gP = cx
ma:
	I9 = m.G1
	if I9 == 0 {
		goto mb
	}
	dJ = qQ
	gQ = qR
	gR = qS
mc:
	Jd = m.G1
	if gQ != 0 {
		goto md
	}
	qU = 1
me:
	if qU != 0 {
		goto mf
	}
	gS = dJ
mg:
	Ji = m.G1
	if Ji == 0 {
		goto mh
	}
	gT = gQ
mi:
	Jj = m.G1
	if base.B2i32(Jj == 0)|base.B2i32(gP == 1) != 0 {
		goto mj
	}
	dK = gS
mk:
	Jm = m.G1
	if Jm == 0 {
		goto ml
	}
	k0 = gT
	k1 = gO
mm:
	Jn = m.G1
	if base.B2i32(Jn == 0)|base.B2i32(gP == 2) != 0 {
		goto mn
	}
	q0 = kY
mo:
	Jq = m.G1
	if Jq == 0 {
		goto mp
	}
mq:
	q1 = dK
mr:
	Jr = m.G1
	if Jr == 0 {
		goto ms
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	JB = m.G1
	if JB == 1 {
		f = gN
		g = I
		h = kX
		i = cw
		j = J
		k = S
		l = d
		n = e
		o = kW
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 40
		goto a
	}
	k6 = q2
	goto d7
l7:
	IT = m.G2
	IU = m.G2
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	*(*int32)(unsafe.Add(a, uint32(IT))) = IV - 20
	IW = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(IW)))
	IX = *(*int32)(unsafe.Add(a, uint32(dI)))
	IY = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	IZ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	I0 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	I1 = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	qQ = IX
	qR = IY
	qS = IZ
	kY = I1
	gO = I0
	goto l8
A:
	Js = m.G2
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = k5
	Ju = m.G2
	Jv = m.G2
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	*(*int32)(unsafe.Add(a, uint32(Ju))) = Jw + 4
	Jx = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(Jx)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = k2
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = k3
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = k4
	*(*int32)(unsafe.Add(a, uint32(dL)+16)) = kY
	Jy = m.G2
	Jz = m.G2
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
	*(*int32)(unsafe.Add(a, uint32(Jy))) = JA + 20
	q2 = 0
	goto ai
l9:
	I3 = m.G2
	I4 = m.G2
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	*(*int32)(unsafe.Add(a, uint32(I3))) = I5 - 4
	I6 = m.G2
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)))
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	gP = I8
	goto ma
mb:
	Ja = m.G0
	qT = Ja - 16
	m.G0 = qT
	Jb = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Jc = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	dJ = Jb
	gQ = base.B2i32(Jc == 0)
	gR = qT
	goto mc
md:
	qU = Jd
	goto me
mf:
	Je = m.G1
	qV = 0
	if base.B2i32(Je == qV)|base.B2i32(gP == qV) != 0 {
		goto mt
	}
	kZ = dJ
mu:
	Jh = m.G1
	if Jh == 0 {
		q1 = kZ
		goto mr
	}
	gS = kZ
	goto mg
mt:
	m.StepsLeft = b - 1
	Jf = Fn2815(m, dJ, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Jg = m.G1
	if Jg == 1 {
		k2 = dJ
		k3 = gQ
		k4 = gO
		k5 = 0
		goto A
	}
	kZ = Jf
	goto mu
mh:
	qW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = qW
	gT = qW
	goto mi
mj:
	m.StepsLeft = b - 1
	Jk = Fn2814(m, gT, gS, 7, 24)
	a = m.M
	b = m.StepsLeft
	qX = 1
	Jl = m.G1
	if Jl == qX {
		k2 = gS
		k3 = gT
		k4 = gO
		k5 = qX
		goto A
	}
	dK = Jk
	goto mk
ml:
	qY = dK + 20
	*(*int32)(unsafe.Add(a, uint32(qY))) = 0
	qZ = dK + 12
	*(*int64)(unsafe.Add(a, uint32(qZ))) = 0
	k0 = qY
	k1 = qZ
	goto mm
mn:
	m.StepsLeft = b - 1
	Jo = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Jp = m.G1
	if Jp == 1 {
		k2 = dK
		k3 = k0
		k4 = k1
		k5 = 2
		goto A
	}
	q0 = Jo
	goto mo
mp:
	*(*int32)(unsafe.Add(a, uint32(k1))) = 0
	*(*int32)(unsafe.Add(a, uint32(k0))) = q0
	goto mq
ms:
	m.G0 = gR + 16
	q2 = q1
	goto ai
d8:
	q3 = base.B2i32(cw == 0)
	if cw == 0 {
		eb = gN
		ec = I
		ed = q3
		ee = cw
		cI = J
		ef = S
		eg = d
		eh = e
		cJ = k6
		ei = ah
		ej = x
		ek = c
		el = K
		em = L
		en = N
		eo = O
		ep = P
		goto p
	}
	q4 = q3
	goto d9
eb:
	JE = *(*int32)(unsafe.Add(a, uint32(aw)))
	q9 = int32(uint32(JE)>>8) & 127
	gU = base.B2i32(q9 == 88)
	aA = q9
	goto ec
ed:
	if gU != 0 {
		rl = gU
		g1 = aA
		goto ej
	}
	JG = base.B2i32(aA == 52)
	if aA == 52 {
		sr = aS
		ss = I
		st = JG
		lN = aw
		su = J
		sv = S
		sw = d
		sx = e
		sy = az
		sz = aA
		sA = x
		sB = c
		sC = K
		sD = L
		sE = N
		sF = O
		sG = P
		goto fn
	}
	JH = base.B2i32(aA != 89)
	if aA != 89 {
		g5 = JH
		g6 = aw
		lq = aA
		goto eq
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	gV = 0
	JI = m.G0
	k8 = JI - 16
	if 174 < uint32(k7) {
		goto mv
	}
	dM = k7
mw:
	if dM == 0 {
		lc = gV
		goto aj
	}
	JJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(JJ) <= uint32(dM) {
		lc = gV
		goto aj
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(k8)+12)) = k9
	ra = k9 + 20
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(k9+16))))
	if JK&1 == 0 {
		goto mx
	}
	la = ra
my:
	rb = int32(uint32(dM) >> 9)
	JM = *(*int32)(unsafe.Add(a, uint32(la)))
	if uint32(JM) <= uint32(rb) {
		gW = gV
		goto ak
	}
	JN = *(*int32)(unsafe.Add(a, uint32(la+4)))
	lb = *(*int32)(unsafe.Add(a, uint32(JN+rb<<2)))
	if lb == 0 {
		gW = gV
		goto ak
	}
	rc = lb + 20
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(lb+16))))
	if JO&1 != 0 {
		goto mz
	}
	JP = *(*int32)(unsafe.Add(a, uint32(rc)))
	rd = JP
mA:
	gW = rd + dM&511<<3 + 8
ak:
	*(*int32)(unsafe.Add(a, uint32(k8)+8)) = k8 + 12
	if gW == 0 {
		goto mB
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(gW+4)))
	lc = JQ
aj:
	re = lc
mC:
	gX = re
	goto ee
mv:
	dM = int32(uint32(k7) >> 4)
	goto mw
mx:
	JL = *(*int32)(unsafe.Add(a, uint32(ra)))
	la = JL
	goto my
mz:
	rd = rc
	goto mA
mB:
	re = 0
	goto mC
ef:
	m.StepsLeft = b - 1
	JS = Fn1428(m, az, gX)
	a = m.M
	b = m.StepsLeft
	JT = m.G1
	if JT == 1 {
		f = aS
		g = I
		h = gX
		i = aw
		j = J
		k = S
		l = d
		n = e
		o = az
		p = aA
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 41
		goto a
	}
	gY = JS
	goto eg
eh:
	gZ = 0
	JV = m.G1
	if JV == 2 {
		goto mD
	}
	g0 = gZ
	le = gZ
	rf = gZ
mE:
	J3 = m.G1
	if J3 == 2 {
		goto mF
	}
	rg = gZ
mG:
	Ka = m.G1
	if Ka == 0 {
		goto mH
	}
	lf = rf
mI:
	Kc = m.G1
	rh = 0
	if base.B2i32(Kc == rh)|base.B2i32(rg == rh) != 0 {
		goto mJ
	}
	rj = g0
mK:
	Kf = m.G1
	if Kf == 0 {
		goto mL
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Kp = m.G1
	if Kp == 1 {
		f = aS
		g = I
		h = gY
		i = aw
		j = J
		k = S
		l = d
		n = e
		o = az
		p = aA
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 42
		goto a
	}
	lh = rk
	goto ei
mD:
	JW = m.G2
	JX = m.G2
	JY = *(*int32)(unsafe.Add(a, uint32(JX)))
	*(*int32)(unsafe.Add(a, uint32(JW))) = JY - 12
	JZ = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(JZ)))
	J0 = *(*int32)(unsafe.Add(a, uint32(ld)))
	J1 = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	J2 = *(*int32)(unsafe.Add(a, uint32(ld)+8))
	g0 = J0
	le = J1
	rf = J2
	goto mE
mM:
	Kg = m.G2
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)))
	*(*int32)(unsafe.Add(a, uint32(Kh))) = ri
	Ki = m.G2
	Kj = m.G2
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)))
	*(*int32)(unsafe.Add(a, uint32(Ki))) = Kk + 4
	Kl = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(Kl)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = g0
	*(*int32)(unsafe.Add(a, uint32(lg)+4)) = le
	*(*int32)(unsafe.Add(a, uint32(lg)+8)) = lf
	Km = m.G2
	Kn = m.G2
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	*(*int32)(unsafe.Add(a, uint32(Km))) = Ko + 12
	rk = 0
	goto al
mF:
	J4 = m.G2
	J5 = m.G2
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)))
	*(*int32)(unsafe.Add(a, uint32(J4))) = J6 - 4
	J7 = m.G2
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)))
	rg = J9
	goto mG
mH:
	Kb = *(*int32)(unsafe.Add(a, _consts[11]))
	lf = Kb
	goto mI
mJ:
	ri = 0
	m.StepsLeft = b - 1
	Kd = Fn5906(m, lf, g0, le, ri)
	a = m.M
	b = m.StepsLeft
	Ke = m.G1
	if Ke == 1 {
		goto mM
	}
	rj = Kd
	goto mK
mL:
	rk = rj
	goto al
ek:
	li = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	g2 = 0
	Ks = m.G0
	lj = Ks - 16
	if 174 < uint32(li) {
		goto mN
	}
	dN = li
mO:
	if dN == 0 {
		ln = g2
		goto am
	}
	Kt = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(Kt) <= uint32(dN) {
		ln = g2
		goto am
	}
	lk = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(lj)+12)) = lk
	rm = lk + 20
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(lk+16))))
	if Ku&1 == 0 {
		goto mP
	}
	ll = rm
mQ:
	rn = int32(uint32(dN) >> 9)
	Kw = *(*int32)(unsafe.Add(a, uint32(ll)))
	if uint32(Kw) <= uint32(rn) {
		g3 = g2
		goto an
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(ll+4)))
	lm = *(*int32)(unsafe.Add(a, uint32(Kx+rn<<2)))
	if lm == 0 {
		g3 = g2
		goto an
	}
	ro = lm + 20
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(lm+16))))
	if Ky&1 != 0 {
		goto mR
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = Kz
mS:
	g3 = rp + dN&511<<3 + 8
an:
	*(*int32)(unsafe.Add(a, uint32(lj)+8)) = lj + 12
	if g3 == 0 {
		goto mT
	}
	KA = *(*int32)(unsafe.Add(a, uint32(g3+4)))
	ln = KA
am:
	rq = ln
mU:
	g4 = rq
	goto el
mN:
	dN = int32(uint32(li) >> 4)
	goto mO
mP:
	Kv = *(*int32)(unsafe.Add(a, uint32(rm)))
	ll = Kv
	goto mQ
mR:
	rp = ro
	goto mS
mT:
	rq = 0
	goto mU
em:
	m.StepsLeft = b - 1
	KC = Fn1428(m, az, g4)
	a = m.M
	b = m.StepsLeft
	KD = m.G1
	if KD == 1 {
		f = aS
		g = I
		h = g4
		i = aw
		j = J
		k = S
		l = d
		n = e
		o = az
		p = g1
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 43
		goto a
	}
	rr = KC
	goto en
eo:
	lo = aw + 24
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	if lp != 0 {
		q7 = lo
		aw = lp
		q8 = g1
		goto ea
	}
	rs = lo
	rt = lp
	goto ep
er:
	ru = 0
	KG = m.G1
	if KG == 2 {
		goto mV
	}
	g7 = 16927971
	ls = 3
	rv = ru
mW:
	KO = m.G1
	if KO == 2 {
		goto mX
	}
	rw = ru
mY:
	KV = m.G1
	if KV == 0 {
		goto mZ
	}
	lt = rv
m0:
	KX = m.G1
	rx = 0
	if base.B2i32(KX == rx)|base.B2i32(rw == rx) != 0 {
		goto m1
	}
	rz = g7
m2:
	K0 = m.G1
	if K0 == 0 {
		goto m3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	La = m.G1
	if La == 1 {
		f = aS
		g = I
		h = g5
		i = g6
		j = J
		k = S
		l = d
		n = e
		o = az
		p = lq
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 44
		goto a
	}
	lv = rA
	goto es
mV:
	KH = m.G2
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KH))) = KJ - 12
	KK = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(KK)))
	KL = *(*int32)(unsafe.Add(a, uint32(lr)))
	KM = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	KN = *(*int32)(unsafe.Add(a, uint32(lr)+8))
	g7 = KL
	ls = KM
	rv = KN
	goto mW
m4:
	K1 = m.G2
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)))
	*(*int32)(unsafe.Add(a, uint32(K2))) = ry
	K3 = m.G2
	K4 = m.G2
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	*(*int32)(unsafe.Add(a, uint32(K3))) = K5 + 4
	K6 = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(K6)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = g7
	*(*int32)(unsafe.Add(a, uint32(lu)+4)) = ls
	*(*int32)(unsafe.Add(a, uint32(lu)+8)) = lt
	K7 = m.G2
	K8 = m.G2
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	*(*int32)(unsafe.Add(a, uint32(K7))) = K9 + 12
	rA = 0
	goto ao
mX:
	KP = m.G2
	KQ = m.G2
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)))
	*(*int32)(unsafe.Add(a, uint32(KP))) = KR - 4
	KS = m.G2
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	KU = *(*int32)(unsafe.Add(a, uint32(KT)))
	rw = KU
	goto mY
mZ:
	KW = *(*int32)(unsafe.Add(a, _consts[11]))
	lt = KW
	goto m0
m1:
	ry = 0
	m.StepsLeft = b - 1
	KY = Fn5906(m, lt, g7, ls, ry)
	a = m.M
	b = m.StepsLeft
	KZ = m.G1
	if KZ == 1 {
		goto m4
	}
	rz = KY
	goto m2
m3:
	rA = rz
	goto ao
eu:
	g9 = rB
	goto ev
ew:
	m.StepsLeft = b - 1
	Le = Fn3774(m, g8, I, J, 0)
	a = m.M
	b = m.StepsLeft
	Lf = m.G1
	if Lf == 1 {
		f = g8
		g = I
		h = lw
		i = lx
		j = J
		k = ly
		l = d
		n = e
		o = g9
		p = lz
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 45
		goto a
	}
	lA = Le
	goto ex
ey:
	if lA == 0 {
		aa = g9
		ab = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	aa = 1
	ab = c
	goto b
eA:
	rE = *(*int32)(unsafe.Add(a, uint32(ba)))
	dP = int32(uint32(rE)>>8)&127 - 43
	cy = rE
	goto eB
eC:
	switch dP {
	case 0:
	default:
		rV = bp
		rW = dP
		rX = ha
		rY = ba
		rZ = hc
		goto eO
	case 2:
		rH = dP
		rI = ha
		dT = ba
		rJ = hc
		goto eH
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(ba+20)))
	Lk = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	rF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Lk<<(uint(rF)%32) | rF
	dQ = cy >> 15
	dR = c + 128
	dS = Lj
	goto eD
eE:
	rG = 1
	m.StepsLeft = b - 1
	Lm = Fn3770(m, bp, dQ, dS, 45, rG, dR)
	a = m.M
	b = m.StepsLeft
	Ln = m.G1
	if Ln == rG {
		f = bp
		g = dO
		h = dQ
		i = dR
		j = ba
		k = hb
		l = d
		n = e
		o = cy
		p = dS
		q = c
		r = hd
		s = he
		t = hf
		u = hg
		v = hh
		w = 46
		goto a
	}
	lB = Lm
	goto eF
eI:
	Lq = *(*int32)(unsafe.Add(a, uint32(dT+20)))
	Lr = *(*int32)(unsafe.Add(a, uint32(dT+24)))
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr+28)))
	rK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Ls<<(uint(rK)%32) | rK
	hi = cy >> 15
	hj = c + 144
	hk = Lq
	goto eJ
eK:
	rL = 1
	m.StepsLeft = b - 1
	Lu = Fn3770(m, bp, hi, hk, 26, rL, hj)
	a = m.M
	b = m.StepsLeft
	Lv = m.G1
	if Lv == rL {
		f = bp
		g = dO
		h = hi
		i = hj
		j = dT
		k = hb
		l = d
		n = e
		o = cy
		p = hk
		q = c
		r = hd
		s = he
		t = hf
		u = hg
		v = hh
		w = 47
		goto a
	}
	rM = Lu
	goto eL
eM:
	rQ = dU + 8
	rR = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rR
	rS = rR + 4
	*(*int32)(unsafe.Add(a, uint32(rS))) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dU
	rT = rS
	rU = rQ
	goto eN
eP:
	r0 = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = r0
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	r1 = 1
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if r2 == r0 {
		aa = r1
		ab = c
		goto b
	}
	r3 = dO + 12
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4+4))) = r2
	Ly = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(r3))) = Ly
	Lz = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(Lz+8))) = r4
	aa = r1
	ab = c
	goto b
eR:
	r7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	dV = int32(uint32(r7)>>8)&127 - 43
	cF = r7
	goto eS
eT:
	switch dV {
	case 0:
	default:
		sm = dV
		hr = hl
		hs = cF
		lE = hm
		goto e5
	case 2:
		sa = dV
		sb = hl
		hn = cF
		sc = hm
		goto eY
	}
	LC = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	LD = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	r8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = LD<<(uint(r8)%32) | r8
	dW = cF >> 15
	dX = c + 160
	dY = LC
	goto eU
eV:
	r9 = 1
	m.StepsLeft = b - 1
	LF = Fn3770(m, aT, dW, dY, 45, r9, dX)
	a = m.M
	b = m.StepsLeft
	LG = m.G1
	if LG == r9 {
		f = aT
		g = bq
		h = dW
		i = dX
		j = ax
		k = cz
		l = d
		n = e
		o = cF
		p = dY
		q = c
		r = cA
		s = cB
		t = cC
		u = cD
		v = cE
		w = 48
		goto a
	}
	lC = LF
	goto eW
eZ:
	LJ = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	LK = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	LL = *(*int32)(unsafe.Add(a, uint32(LK+28)))
	sd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = LL<<(uint(sd)%32) | sd
	ho = hn >> 15
	hp = c + 176
	hq = LJ
	goto e0
e1:
	se = 1
	m.StepsLeft = b - 1
	LN = Fn3770(m, aT, ho, hq, 26, se, hp)
	a = m.M
	b = m.StepsLeft
	LO = m.G1
	if LO == se {
		f = aT
		g = bq
		h = ho
		i = hp
		j = ax
		k = cz
		l = d
		n = e
		o = hn
		p = hq
		q = c
		r = cA
		s = cB
		t = cC
		u = cD
		v = cE
		w = 49
		goto a
	}
	sf = LN
	goto e2
e3:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(dZ+8))) = lD
	sj = lD + 4
	*(*int32)(unsafe.Add(a, uint32(sj))) = dZ
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dZ
	sk = sj
	sl = lD
	goto e4
e6:
	d0 = sm
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn3885(m, aT, bq, d0, ax, 0)
	a = m.M
	b = m.StepsLeft
	LS = m.G1
	if LS == 1 {
		f = aT
		g = bq
		h = d0
		i = hr
		j = ax
		k = cz
		l = d
		n = e
		o = hs
		p = lE
		q = c
		r = cA
		s = cB
		t = cC
		u = cD
		v = cE
		w = 50
		goto a
	}
	goto e9
fa:
	hx = aT
	hy = bq
	hz = d0
	hA = hr
	hB = ax
	hC = cz
	d4 = d
	d5 = e
	hD = hs
	d6 = 10
	hE = x
	d7 = c
	hF = cA
	hG = cB
	hH = cC
	hI = cD
	hJ = cE
	goto q
fc:
	m.StepsLeft = b - 1
	LV = Fn5012(m, ht)
	a = m.M
	b = m.StepsLeft
	LW = m.G1
	if LW == 1 {
		f = aU
		g = d1
		h = lF
		i = lG
		j = d2
		k = br
		l = bs
		n = bt
		o = lH
		p = ht
		q = aV
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		w = 51
		goto a
	}
	aB = LV
	goto fd
fe:
	LY = *(*int32)(unsafe.Add(a, uint32(d2+20)))
	sn = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aV)+112)) = aB
	hu = sn >> 15
	bA = aV + 112
	lI = sn
	hv = LY
	goto ff
fg:
	so = 1
	m.StepsLeft = b - 1
	L0 = Fn3770(m, aU, hu, hv, 7, so, bA)
	a = m.M
	b = m.StepsLeft
	L2 = m.G1
	if L2 == so {
		f = aU
		g = d1
		h = hu
		i = bA
		j = lI
		k = br
		l = bs
		n = bt
		o = hv
		p = aB
		q = aV
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		w = 52
		goto a
	}
	bb = L0
	goto fh
fi:
	hw = bb + 8
	d3 = d1 + 12
	sp = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = sp
	*(*int32)(unsafe.Add(a, uint32(d3))) = bb
	*(*int32)(unsafe.Add(a, uint32(sp+4))) = bb
	L9 = base.B2i32(aB == 0)
	if aB == 0 {
		hx = aU
		hy = L9
		hz = hw
		hA = bA
		hB = bb
		hC = br
		d4 = bs
		d5 = bt
		hD = d3
		d6 = aB
		hE = bu
		d7 = aV
		hF = bv
		hG = bw
		hH = bx
		hI = by
		hJ = bz
		goto q
	}
	lJ = aB & 3
	if lJ != 0 {
		hx = aU
		hy = lJ
		hz = hw
		hA = bA
		hB = bb
		hC = br
		d4 = bs
		d5 = bt
		hD = d3
		d6 = aB
		hE = bu
		d7 = aV
		hF = bv
		hG = bw
		hH = bx
		hI = by
		hJ = bz
		goto q
	}
	lK = lJ
	lL = hw
	lM = d3
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn2819(m, aU, aB)
	a = m.M
	b = m.StepsLeft
	Mb = m.G1
	if Mb == 1 {
		f = aU
		g = lK
		h = lL
		i = bA
		j = bb
		k = br
		l = bs
		n = bt
		o = lM
		p = aB
		q = aV
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		w = 53
		goto a
	}
	goto fl
fm:
	sq = 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = sq
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6
	aa = sq
	ab = d7
	goto b
fo:
	hK = *(*int32)(unsafe.Add(a, uint32(lN+24)))
	hL = 0
	Me = m.G0
	lO = Me - 16
	if 174 < uint32(hK) {
		goto m5
	}
	d8 = hK
m6:
	if d8 == 0 {
		lS = hL
		goto ap
	}
	Mf = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(Mf) <= uint32(d8) {
		lS = hL
		goto ap
	}
	lP = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(lO)+12)) = lP
	sH = lP + 20
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(lP+16))))
	if Mg&1 == 0 {
		goto m7
	}
	lQ = sH
m8:
	sI = int32(uint32(d8) >> 9)
	Mi = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if uint32(Mi) <= uint32(sI) {
		hM = hL
		goto aq
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(lQ+4)))
	lR = *(*int32)(unsafe.Add(a, uint32(Mj+sI<<2)))
	if lR == 0 {
		hM = hL
		goto aq
	}
	sJ = lR + 20
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(lR+16))))
	if Mk&1 != 0 {
		goto m9
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = Ml
na:
	hM = sK + d8&511<<3 + 8
aq:
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = lO + 12
	if hM == 0 {
		goto nb
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(hM+4)))
	lS = Mm
ap:
	sL = lS
nc:
	sM = hK
	sN = sL
	goto fp
m5:
	d8 = int32(uint32(hK) >> 4)
	goto m6
m7:
	Mh = *(*int32)(unsafe.Add(a, uint32(sH)))
	lQ = Mh
	goto m8
m9:
	sK = sJ
	goto na
nb:
	sL = 0
	goto nc
fq:
	m.StepsLeft = b - 1
	Mo = Fn1428(m, aW, bc)
	a = m.M
	b = m.StepsLeft
	Mp = m.G1
	if Mp == 1 {
		f = bB
		g = bC
		h = hN
		i = cG
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 54
		goto a
	}
	lT = Mo
	goto fr
fs:
	d9 = 0
	Mr = m.G1
	if Mr == 2 {
		goto nd
	}
	al = aW
	sO = d9
	sP = d9
ne:
	Mz = m.G1
	if Mz == 2 {
		goto nf
	}
	hO = d9
ng:
	MG = m.G1
	if MG == 0 {
		goto nh
	}
	hP = d9
	hQ = sO
	cH = sP
	sS = d9
ni:
	MJ = m.G1
	MK = m.G1
	if MK != 0 {
		goto nj
	}
	if sS != 0 {
		goto ar
	}
	if hP&2048|al&3 != 0 {
		goto ar
	}
	sT = base.B2i32(hP&16415 != 16389)
nk:
	if sT != 0 {
		goto nl
	}
	sU = 1
nm:
	lW = 0
	ML = m.G1
	if base.B2i32(ML == lW)|base.B2i32(hO == lW) != 0 {
		goto nn
	}
	sV = lW
no:
	if sV != 0 {
		goto np
	}
nq:
	MN = m.G1
	if base.B2i32(MN == 0)|base.B2i32(hO == 1) != 0 {
		goto nr
	}
ns:
	MP = m.G1
	if MP == 0 {
		goto nt
	}
ar:
	MU = m.G1
	if base.B2i32(MU == 0)|base.B2i32(hO == 2) != 0 {
		goto nu
	}
nv:
	MW = m.G1
	if MW == 0 {
		goto nw
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	M6 = m.G1
	if M6 == 1 {
		f = bB
		g = bC
		h = lT
		i = cG
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 55
		goto a
	}
	ea = s0
	goto ft
nd:
	Ms = m.G2
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Ms))) = Mu - 12
	Mv = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(Mv)))
	Mw = *(*int32)(unsafe.Add(a, uint32(lU)))
	Mx = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	My = *(*int32)(unsafe.Add(a, uint32(lU)+8))
	al = Mw
	sO = Mx
	sP = My
	goto ne
B:
	MX = m.G2
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	*(*int32)(unsafe.Add(a, uint32(MY))) = lY
	MZ = m.G2
	M0 = m.G2
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)))
	*(*int32)(unsafe.Add(a, uint32(MZ))) = M1 + 4
	M2 = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(M2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = al
	*(*int32)(unsafe.Add(a, uint32(lZ)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(lZ)+8)) = cH
	M3 = m.G2
	M4 = m.G2
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)))
	*(*int32)(unsafe.Add(a, uint32(M3))) = M5 + 12
	s0 = 0
	goto as
nf:
	MA = m.G2
	MB = m.G2
	MC = *(*int32)(unsafe.Add(a, uint32(MB)))
	*(*int32)(unsafe.Add(a, uint32(MA))) = MC - 4
	MD = m.G2
	ME = *(*int32)(unsafe.Add(a, uint32(MD)))
	MF = *(*int32)(unsafe.Add(a, uint32(ME)))
	hO = MF
	goto ng
nh:
	MH = m.G0
	sQ = MH - 16
	m.G0 = sQ
	lV = *(*int32)(unsafe.Add(a, uint32(al)))
	if lV&8192 != 0 {
		goto nx
	}
	MI = *(*int32)(unsafe.Add(a, uint32(al+12)))
	sR = MI
ny:
	hP = lV
	hQ = sR
	cH = sQ
	sS = base.B2i32(al == 0)
	goto ni
nx:
	sR = int32(uint32(lV)>>15) & 127
	goto ny
nj:
	sT = hP
	goto nk
nl:
	sU = MJ
	goto nm
nn:
	sV = sU
	goto no
np:
	m.StepsLeft = b - 1
	Fn5918(m, al)
	a = m.M
	b = m.StepsLeft
	MM = m.G1
	if MM == 1 {
		lY = 0
		goto B
	}
	goto nq
nr:
	m.StepsLeft = b - 1
	Fn1409(m, al)
	a = m.M
	b = m.StepsLeft
	sW = 1
	MO = m.G1
	if MO == sW {
		lY = sW
		goto B
	}
	goto ns
nt:
	if 2 <= hQ {
		goto nz
	}
nA:
	m.G0 = cH + 16
	s0 = al
	goto as
nz:
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = al
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if MQ&32 != 0 {
		goto nB
	}
	MR = *(*int32)(unsafe.Add(a, uint32(al+20)))
	hR = MR
nC:
	sX = hQ<<2 + hR
	if uint32(hR) < uint32(sX-4) {
		goto nD
	}
nE:
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cH + 12
	goto nA
nB:
	hR = al + 12
	goto nC
nD:
	hS = hR
	hT = sX - 8
nF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MS = *(*int32)(unsafe.Add(a, uint32(hS)))
	lX = 4
	sY = hT + lX
	MT = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = MT
	*(*int32)(unsafe.Add(a, uint32(sY))) = MS
	sZ = hS + lX
	if uint32(sZ) < uint32(hT) {
		hS = sZ
		hT = hT - lX
		goto nF
	}
	goto nE
nu:
	m.StepsLeft = b - 1
	Fn2455(m, al)
	a = m.M
	b = m.StepsLeft
	MV = m.G1
	if MV == 1 {
		lY = 2
		goto B
	}
	goto nv
nw:
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	s1 = 2
	s2 = 0
	M8 = m.G1
	if M8 == s1 {
		goto nG
	}
	hU = 16917665
	l9 = s1
	s3 = s2
nH:
	Ng = m.G1
	if Ng == 2 {
		goto nI
	}
	s4 = s2
nJ:
	Nn = m.G1
	if Nn == 0 {
		goto nK
	}
	ma = s3
nL:
	Np = m.G1
	s5 = 0
	if base.B2i32(Np == s5)|base.B2i32(s4 == s5) != 0 {
		goto nM
	}
	s7 = hU
nN:
	Ns = m.G1
	if Ns == 0 {
		goto nO
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	NC = m.G1
	if NC == 1 {
		f = bB
		g = bC
		h = ea
		i = cG
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 56
		goto a
	}
	hV = s8
	goto fv
nG:
	M9 = m.G2
	Na = m.G2
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	*(*int32)(unsafe.Add(a, uint32(M9))) = Nb - 12
	Nc = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(Nc)))
	Nd = *(*int32)(unsafe.Add(a, uint32(l8)))
	Ne = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	Nf = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	hU = Nd
	l9 = Ne
	s3 = Nf
	goto nH
nP:
	Nt = m.G2
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)))
	*(*int32)(unsafe.Add(a, uint32(Nu))) = s6
	Nv = m.G2
	Nw = m.G2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nv))) = Nx + 4
	Ny = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(Ny)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = hU
	*(*int32)(unsafe.Add(a, uint32(mb)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(mb)+8)) = ma
	Nz = m.G2
	NA = m.G2
	NB = *(*int32)(unsafe.Add(a, uint32(NA)))
	*(*int32)(unsafe.Add(a, uint32(Nz))) = NB + 12
	s8 = 0
	goto at
nI:
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj - 4
	Nk = m.G2
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)))
	s4 = Nm
	goto nJ
nK:
	No = *(*int32)(unsafe.Add(a, _consts[11]))
	ma = No
	goto nL
nM:
	s6 = 0
	m.StepsLeft = b - 1
	Nq = Fn5906(m, ma, hU, l9, s6)
	a = m.M
	b = m.StepsLeft
	Nr = m.G1
	if Nr == 1 {
		goto nP
	}
	s7 = Nq
	goto nN
nO:
	s8 = s7
	goto at
fw:
	m.StepsLeft = b - 1
	NE = Fn1458(m, ea, hV)
	a = m.M
	b = m.StepsLeft
	NF = m.G1
	if NF == 1 {
		f = bB
		g = bC
		h = ea
		i = hV
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 57
		goto a
	}
	s9 = NE
	goto fx
fy:
	m.StepsLeft = b - 1
	NH = Fn5880(m, cJ)
	a = m.M
	b = m.StepsLeft
	NI = m.G1
	if NI == 1 {
		f = eb
		g = ec
		h = ed
		i = ee
		j = cI
		k = ef
		l = eg
		n = eh
		o = cJ
		p = ei
		q = ek
		r = el
		s = em
		t = en
		u = eo
		v = ep
		w = 58
		goto a
	}
	ta = NH
	goto fz
fA:
	NK = *(*int32)(unsafe.Add(a, uint32(cI)))
	tb = NK
	goto fB
fD:
	tf = aD + 20
	NM = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = 3
	hW = mc >> 15
	eq = tf
	hX = NM
	hY = ao + 32
	goto fE
fF:
	tg = 1
	m.StepsLeft = b - 1
	NO = Fn3770(m, ay, hW, hX, 16, tg, hY)
	a = m.M
	b = m.StepsLeft
	NP = m.G1
	if NP == tg {
		f = ay
		g = aF
		h = aC
		i = hW
		j = aD
		k = eq
		l = bd
		n = be
		o = hX
		p = hY
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 59
		goto a
	}
	er = NO
	goto fG
fH:
	md = aF + 12
	th = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(er+8))) = th
	*(*int32)(unsafe.Add(a, uint32(md))) = er
	ti = th + 4
	*(*int32)(unsafe.Add(a, uint32(ti))) = er
	me = ti
	hZ = 0
	bU = md
	goto fI
fJ:
	m.StepsLeft = b - 1
	NS = Fn3774(m, ay, aF, aD, 0)
	a = m.M
	b = m.StepsLeft
	NT = m.G1
	if NT == 1 {
		f = ay
		g = aF
		h = aC
		i = me
		j = aD
		k = eq
		l = bd
		n = be
		o = hZ
		p = bU
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 60
		goto a
	}
	mf = NS
	goto fK
fL:
	if mf == 0 {
		aa = hZ
		ab = ao
		goto b
	}
	NV = *(*int32)(unsafe.Add(a, uint32(eq)))
	NW = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = aC
	h0 = NW >> 15
	cK = ao + 16
	h1 = NV
	goto fM
fN:
	tj = 1
	m.StepsLeft = b - 1
	NY = Fn3770(m, ay, h0, h1, 7, tj, cK)
	a = m.M
	b = m.StepsLeft
	NZ = m.G1
	if NZ == tj {
		f = ay
		g = aF
		h = aC
		i = h0
		j = aD
		k = cK
		l = bd
		n = be
		o = h1
		p = bU
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 61
		goto a
	}
	cL = NY
	goto fO
fP:
	tk = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(cL+8))) = tk
	*(*int32)(unsafe.Add(a, uint32(bU))) = cL
	*(*int32)(unsafe.Add(a, uint32(tk+4))) = cL
	es = base.B2i32(aC == 0)
	goto fQ
fR:
	if es != 0 {
		goto r
	}
	if aC&3 != 0 {
		goto r
	}
	goto fS
fT:
	m.StepsLeft = b - 1
	Fn2819(m, ay, aC)
	a = m.M
	b = m.StepsLeft
	N3 = m.G1
	if N3 == 1 {
		f = ay
		g = aF
		h = aC
		i = es
		j = aD
		k = cK
		l = bd
		n = be
		o = cL
		p = bU
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 62
		goto a
	}
	goto r
fU:
	N5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	N6 = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	N7 = *(*int32)(unsafe.Add(a, _consts[29]))
	et = N7
	eu = N5 >> 15
	h2 = N6
	goto fV
fW:
	tl = N8
	goto fX
fY:
	N9 = m.G1
	if base.B2i32(N9 == 0)|base.B2i32(bO == 63) != 0 {
		goto nQ
	}
	mg = et
nR:
	Oc = m.G1
	if Oc == 0 {
		goto nS
	}
nT:
	h3 = mg
	goto fZ
nQ:
	m.StepsLeft = b - 1
	Oa = Fn6292(m, 16864260, 16)
	a = m.M
	b = m.StepsLeft
	Ob = m.G1
	if Ob == 1 {
		f = ay
		g = aF
		h = aC
		i = es
		j = et
		k = cK
		l = bd
		n = be
		o = eu
		p = h2
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 63
		goto a
	}
	mg = Oa
	goto nR
nS:
	*(*int32)(unsafe.Add(a, _consts[29])) = mg
	goto nT
f0:
	tm = 0
	m.StepsLeft = b - 1
	Oe = Fn3808(m, ay, eu, h2, h3, 5, tm, 33, tm)
	a = m.M
	b = m.StepsLeft
	Of = m.G1
	if Of == 1 {
		f = ay
		g = aF
		h = aC
		i = es
		j = h3
		k = cK
		l = bd
		n = be
		o = eu
		p = h2
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 64
		goto a
	}
	h4 = Oe
	goto f1
f2:
	*(*int32)(unsafe.Add(a, uint32(bd))) = 10
	tn = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = tn
	to = aF + 12
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(h4+8))) = tp
	*(*int32)(unsafe.Add(a, uint32(to))) = h4
	*(*int32)(unsafe.Add(a, uint32(tp+4))) = h4
	tq = tn
	goto f3
f4:
	m.G0 = ab + 208
	m.StepsLeft = b
	return aa
}
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, qC, qD, qE, qF, qG, af, qH, qI, qJ, qK, qL, qM, qN, qO, qP int32
	var qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, ra, rb, rc, cG, eP, lJ, lK, lL, hw, hx, eQ, eR int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l9, ma int32
	var mb, mc, md, me, mf, mg, mh, rd, re, rf, rg, rh, ri, rj, mi, rk int32
	var mj, mk, ml, cH, rl, hy, mm, mn, mo, rm, rn, eS, hz, mp, ro, mq int32
	var rp, rq, mr, eT, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD int32
	var mE, i, s, t, q, c, j, f, u, mF, mG, v, d, am, mH, ao int32
	var e, g, h, bx, ae, ai, dk, ap, aq, k, l, n, aR, ay, r, o int32
	var p, rr, mI, rs, hA, mJ, az, bT, dl, eU, rt, eV, ru, mK, eW, cI int32
	var ah, rv, cJ, rw, rx, ry, rz, mL, mM, rA, hB, eX, cb, rB, mN, mO int32
	var rC, rD, cK, rE, mP, mQ, eY, hC, rF, hD, rG, rH, cc, rI, mR, mS int32
	var mT, eZ, dm, rJ, mU, rK, rL, mV, mW, rM, rN, dn, rO, hE, mX, ak int32
	var cL, mY, cM, do, rP, rQ, dp, rR, mZ, rS, m0, rT, rU, rV, rW, rX int32
	var rY, rZ, m1, r0, r1, r2, r3, r4, r5, r6, m2, r7, r8, e0, r9, m3 int32
	var sa, sb, hF, sc, sd, se, sf, sg, sh, m4, si, sj, sk, sl, sm, m5 int32
	var sn, aS, so, sp, e1, sq, m6, sr, ss, st, su, sv, m7, sw, sx, e2 int32
	var m8, sy, sz, sA, sB, sC, sD, sE, m9, sF, sG, hG, sH, na, sI, sJ int32
	var nb, sK, sL, sM, sN, sO, sP, sQ, nc, sR, sS, sT, nd, sU, bj, sV int32
	var cN, ne, sW, nf, ng, nh, ni, nj, by, bk, b2, br, bs, nk, hH, e3 int32
	var sX, sY, sZ, s0, dq, s1, s2, s3, bp, s4, s5, s6, b3, s7, e4, s8 int32
	var dr, s9, ta, tb, tc, nl, e5, td, te, tf, nm, cO, nn, no, tg, e6 int32
	var b4, th, np, ti, nq, tj, tk, tl, tm, tn, nr, to, tp, e7, ns, tq int32
	var tr, ts, tt, tu, tv, tw, nt, tx, ty, e8, tz, nu, hI, tA, tB, cP int32
	var tC, nv, tD, nw, tE, tF, tG, tH, tI, tJ, nx, tK, tL, tM, ny, tN int32
	var nz, e9, tO, tP, tQ, hJ, tR, tS, tT, nA, nB, nC, nD, fa, nE, nF int32
	var nG, nH, hK, nI, hL, ds, cQ, cR, cS, cT, tU, nJ, nK, fb, hM, bz int32
	var tV, tW, nL, nM, cU, dt, nN, nO, tX, tY, nP, tZ, fc, cV, t0, t1 int32
	var t2, t3, du, t4, t5, t6, nQ, hN, nR, nS, hO, hP, fd, fe, t7, nT int32
	var ff, fg, t8, nU, t9, ua, cW, ub, hQ, nV, hR, hS, nW, cX, hT, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, uc, ud, nX, nY, hU, ue, uf, nZ, hV int32
	var n0, hW, n1, cd, ug, n2, uh, ui, hX, n3, n4, n5, hY, n6, uj, dv int32
	var dw, fh, fi, uk, ul, um, n7, n8, n9, an, oa, ob, ar, aA, as, at int32
	var au, av, aw, un, hZ, uo, up, uq, fj, ur, h0, oc, dx, fk, fl, dy int32
	var bt, us, ut, h1, od, uu, uv, fm, fn, dz, uw, h2, ux, uy, uz, uA int32
	var uB, h3, uC, uD, uE, h4, oe, h5, uF, uG, uH, uI, uJ, uK, uL, dA int32
	var uM, uN, dB, fo, h6, uO, of, og, uP, uQ, dC, uR, dD, uS, h7, h8 int32
	var uT, oh, uU, uV, ce, uW, uX, uY, uZ, u0, dE, u1, u2, u3, oi, u4 int32
	var fp, fq, fr, u5, u6, u7, u8, u9, va, h9, vb, vc, vd, oj, ve, fs int32
	var vf, vg, vh, ok, ia, ft, ib, vi, ic, vj, vk, vl, id, ol, vm, om int32
	var vn, fu, ie, ig, vo, vp, ih, vq, vr, on, ii, oo, ij, op, cf, vs int32
	var oq, vt, vu, ik, or, os, ot, il, ou, vv, fv, dF, fw, fx, vw, vx int32
	var vy, ov, ow, ox, oy, vz, vA, im, vB, vC, oz, in, oA, io, oB, cg int32
	var vD, oC, vE, vF, ip, oD, oE, oF, iq, oG, vG, fy, c6, dG, ir, vH int32
	var vI, vJ, oH, dH, b5, vK, oI, vL, oJ, vM, vN, is, vO, oK, vP, fz int32
	var vQ, oL, vR, vS, oM, dI, vT, oN, it, vU, vV, oO, iu, oP, iv, oQ int32
	var ch, vW, oR, vX, vY, iw, oS, oT, oU, ix, oV, vZ, fA, fB, iy, iz int32
	var v0, v1, v2, oW, v3, v4, oX, iA, oY, iB, oZ, ci, v5, o0, o1, v6 int32
	var v7, iC, o2, o3, iD, iE, o4, iF, v8, fC, iG, iH, fD, fE, fF, v9 int32
	var wa, wb, dJ, wc, iI, o5, fG, bU, c7, c8, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, wd, we, wf, o6, fH, al, wg, wh, fI, wi, iJ, o7, iK int32
	var fJ, wj, o8, wk, wl, dK, wm, iL, o9, pa, fK, wn, wo, wp, pb, c9 int32
	var fL, wq, da, wr, pc, pd, fM, dL, ws, pe, wt, wu, db, wv, iM, pf int32
	var iN, iO, ww, pg, wx, wy, dM, wz, iP, ph, pi, iQ, iR, pj, wA, iS int32
	var fN, dN, wB, pk, wC, wD, dc, wE, iT, pl, iU, iV, wF, pm, wG, wH int32
	var dO, wI, iW, pn, po, iX, iY, pp, wJ, iZ, fO, fP, wK, pq, wL, wM int32
	var dP, wN, i0, pr, i1, i2, i3, i4, wO, dQ, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, wP, wQ, wR, ps, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, wS, f3, wT, wU, wV, pt, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, wW, f4, wX, wY, wZ int32
	var pu, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, dR, jG, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, w0, f5, w1, w2, w3, pv, j0, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, dS, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, w4, f6, w5, w6, w7, pw, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, dT, kG, kH, kI, kJ, kK, kL, kM int32
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, w8, f7, w9 int32
	var xa, xb, k0, bA, bu, bB, bl, bm, bC, bD, bE, dd, dU, bF, aT, de int32
	var bG, bH, ax, bn, bo, bI, dV, bJ, bK, bL, bM, bN, bO, bq, bP, bQ int32
	var bv, bR, bS, xc, px, xd, f8, py, xe, f9, xf, pz, pA, pB, xg, ga int32
	var k1, dW, dX, xh, pC, xi, xj, dY, xk, gb, k2, pD, pE, k3, pF, pG int32
	var xl, pH, gc, gd, ge, xm, pI, xn, xo, dZ, xp, k4, pJ, k5, k6, k7 int32
	var pK, xq, gf, xr, pL, xs, xt, d0, xu, k8, pM, gg, gh, gi, gj, gk int32
	var d1, gl, gm, d2, k9, cj, gn, ck, pN, gp, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, xv, xw, xx, gI int32
	var gJ, xy, df, xz, xA, xB, xC, xD, bV, xE, xF, xG, xH, xI, xJ, xK int32
	var xL, xM, d3, gK, la, d4, pO, pP, pQ, pR, pS, xN, xO, xP, xQ, xR int32
	var xS, xT, gL, xU, xV, lb, pT, xW, lc, xX, pU, ld, le, gM, lf, lg int32
	var xY, pV, pW, xZ, x0, b6, x1, x2, gN, x3, x4, pX, x5, x6, x7, x8 int32
	var x9, ya, yb, lh, li, lj, yc, yd, ye, yf, yg, yh, bW, yi, yj, yk int32
	var yl, b7, bX, cl, b8, cm, bY, b9, bZ, cn, gO, co, cp, cq, d5, d6 int32
	var d7, cr, cs, ct, d8, cu, cv, b0, d9, cw, cx, cy, cz, ea, bw, cA int32
	var cB, cC, ym, pY, eb, yn, yo, yp, yq, yr, gP, ys, yt, yu, yv, cD int32
	var pZ, p0, lk, yw, yx, yy, yz, yA, yB, yC, gQ, yD, yE, p1, yF, ll int32
	var ca, p2, yG, p3, lm, ln, yH, lo, yI, p4, yJ, yK, gR, yL, yM, p5 int32
	var yN, lp, yO, p6, p7, yP, yQ, yR, lq, lr, ls, yS, yT, yU, yV, yW int32
	var yX, gS, yY, yZ, y0, p8, y1, cE, y2, lt, y3, p9, y4, lu, qa, qb int32
	var qc, ec, dg, b1, qd, qe, dh, lv, lw, y5, y6, y7, qf, y8, y9, qg int32
	var gT, lx, qh, qi, za, gU, ed, cF, zb, zc, gV, gW, zd, ze, zf, ly int32
	var zg, qj, gX, gY, gZ, zh, zi, g0, zj, zk, zl, qk, g1, ql, qm, qn int32
	var qo, qp, zm, qq, g2, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, g3, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, zn, g4, g5, g6, g7, g8, eJ, eK, eL, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, lz, hk, hl, eM, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, zo, lA, zp, qr, zq, aU, aV, aW, aX int32
	var aK, aY, aL, aZ, a0, a1, a2, aM, aN, a3, a4, a5, a6, a7, aO, a8 int32
	var aP, a9, ba, bb, bc, bd, be, bf, bg, aQ, bh, bi, zr, lB, qs, zs int32
	var qt, qu, eN, qv, lC, eO, zt, qw, lD, qx, qy, lE, lF, lG, zu, qz int32
	var di, dj, zv, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, zw, zx, zy, zz, zA, zB, ag, zC, zD, zE int32
	var lH, lI, qA, qB int64
	aj = 0
	qC = m.G1
	if qC == 2 {
		goto x
	}
	cG = l0
	eP = l1
	lJ = l2
	lK = l3
	lL = l4
	hw = l5
	hx = l6
	eQ = l7
	eR = l8
	lM = aj
	lN = aj
	lO = aj
	lP = aj
	lQ = aj
	lR = aj
	lS = aj
	lT = aj
	lU = aj
	lV = aj
	lW = aj
	lX = aj
	lY = aj
	lZ = aj
	l9 = aj
	ma = aj
	mb = aj
	mc = aj
	md = aj
	me = aj
	mf = aj
	mg = aj
	mh = aj
y:
	rd = m.G1
	if rd == 2 {
		goto z
	}
	mi = aj
A:
	rk = m.G1
	if rk == 0 {
		goto B
	}
	ml = lN
	cH = lO
C:
	rl = m.G1
	if rl == 0 {
		goto D
	}
	eS = lM
	hz = ml
	mp = mf
E:
	ro = m.G1
	if ro == 0 {
		goto F
	}
	ms = lP
	mt = lS
	mu = lT
	mv = lU
	mw = lV
	mx = lW
	my = lX
	mz = ma
	mA = mb
	mB = mc
	mC = mg
	mD = mh
G:
	mE = cG
	i = eP
	s = lJ
	t = lK
	q = lL
	c = hw
	j = hx
	f = eQ
	u = eR
	mF = eS
	mG = hz
	v = mi
	d = cH
	am = ms
	mH = lQ
	ao = lR
	e = mt
	g = mu
	h = mv
	bx = mw
	ae = mx
	ai = my
	dk = lY
	ap = lZ
	aq = l9
	k = mz
	l = mA
	n = mB
	aR = md
	ay = me
	r = mp
	o = mC
	p = mD
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rr = m.G1
	if rr == 0 {
		goto I
	}
	az = mE
	bT = mF
	dl = mG
	eU = mH
J:
	rt = m.G1
	if rt == 0 {
		goto K
	}
	eV = eU
L:
	ru = m.G1
	if ru == 0 {
		goto M
	}
	eW = dl
	cI = eV
	ah = dk
N:
	rv = m.G1
	if rv == 0 {
		goto O
	}
	hB = bT
	eX = eW
	cb = bx
P:
	rB = m.G1
	mN = 0
	if base.B2i32(rB == mN)|base.B2i32(v == mN) != 0 {
		goto Q
	}
	cK = hB
R:
	rE = m.G1
	if rE == 0 {
		goto S
	}
	eY = eX
	hC = cI
T:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	cc = cK
V:
	rI = m.G1
	if rI == 0 {
		goto W
	}
	eZ = eY
	dm = hC
X:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(v == 2) != 0 {
		goto Y
	}
Z:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(v == 3) != 0 {
		goto aa
	}
	dn = az
ab:
	rO = m.G1
	if rO == 0 {
		goto ac
	}
	ak = dn
	cL = cc
	mY = eZ
	cM = dm
	do = cb
ad:
	rP = m.G1
	if rP == 0 {
		goto ae
	}
	dp = mY
af:
	rR = m.G1
	if dp != 0 {
		goto ag
	}
	mZ = 1
ah:
	if mZ != 0 {
		goto ai
	}
	nG = cL
	nH = dp
	hK = am
	nI = cM
	hL = ao
	ds = do
	cQ = ap
	cR = aq
	cS = aR
	cT = ay
aj:
	tU = m.G1
	if tU == 0 {
		goto ak
	}
	fb = nG
	hM = nH
	bz = nI
al:
	tV = m.G1
	if tV == 0 {
		goto am
	}
	nL = fb
	nM = hM
an:
	cU = nL
	dt = nM
	nN = hK
	nO = hL
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tX = m.G1
	if tX == 0 {
		goto ap
	}
	fc = nN
	cV = nO
aq:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(v == 13) != 0 {
		goto ar
	}
as:
	t2 = m.G1
	if t2 == 0 {
		goto at
	}
	du = fc
au:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(v == 14) != 0 {
		goto av
	}
aw:
	t6 = m.G1
	if t6 == 0 {
		goto ax
	}
	nR = cU
	nS = dt
ay:
	hO = nR
	hP = nS
	fd = du
	fe = cV
az:
	t7 = m.G1
	if t7 == 0 {
		goto aA
	}
	ff = ak
	fg = ai
aB:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(v == 15) != 0 {
		goto aC
	}
	cW = ff
aD:
	ub = m.G1
	if ub == 0 {
		goto aE
	}
	hR = cW
	hS = hO
	nW = hP
	cX = fd
	hT = bz
	cY = fe
	cZ = ds
	c0 = fg
	c1 = ah
	c2 = cQ
	c3 = cR
	c4 = cS
	c5 = cT
aF:
	uc = m.G1
	if uc == 0 {
		goto aG
	}
	dv = hR
	dw = hS
	fh = nW
	fi = hT
aH:
	uk = m.G1
	if base.B2i32(uk == 0)|base.B2i32(v == 16) != 0 {
		goto aI
	}
aJ:
	um = m.G1
	if um == 0 {
		k0 = dv
		bA = i
		bu = s
		bB = t
		bl = q
		bm = c
		bC = j
		bD = f
		bE = u
		dd = dw
		dU = fh
		bF = v
		aT = d
		de = cX
		bG = fi
		bH = cY
		ax = e
		bn = g
		bo = h
		bI = cZ
		dV = ae
		bJ = c0
		bK = c1
		bL = c2
		bM = c3
		bN = k
		bO = l
		bq = n
		bP = c4
		bQ = c5
		bv = r
		bR = o
		bS = p
		goto k
	}
	n7 = dv
	n8 = dw
	n9 = fh
	an = cX
	oa = fi
	ob = cY
	ar = cZ
	aA = c0
	as = c1
	at = c2
	au = c3
	av = c4
	aw = c5
aK:
	un = m.G1
	if un == 0 {
		goto aL
	}
	dx = n7
	fk = n8
	fl = n9
	dy = oa
	bt = ob
aM:
	us = m.G1
	if us == 0 {
		goto aN
	}
	fm = dx
	fn = fk
	dz = fl
aO:
	uw = m.G1
	if base.B2i32(uw == 0)|base.B2i32(v == 17) != 0 {
		goto aP
	}
	fs = fm
aQ:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(v == 18) != 0 {
		goto aR
	}
	ok = fs
aS:
	ia = ok
	ft = fn
	ib = dz
l:
	vi = m.G1
	if vi == 0 {
		goto aT
	}
	fu = ia
	ie = ib
	ig = dy
aU:
	vo = m.G1
	if vo == 0 {
		goto aV
	}
	fv = fu
	dF = ft
	fw = ie
	fx = ig
aW:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(v == 19) != 0 {
		goto aX
	}
aY:
	vy = m.G1
	if vy == 0 {
		aU = i
		aV = s
		aW = t
		aX = q
		aK = c
		aY = j
		aL = f
		aZ = u
		a0 = dF
		a1 = fw
		a2 = v
		aM = d
		aN = an
		a3 = fx
		a4 = bt
		a5 = e
		a6 = g
		a7 = h
		aO = ar
		a8 = ae
		aP = aA
		a9 = as
		ba = at
		bb = au
		bc = k
		bd = l
		be = n
		bf = av
		bg = aw
		aQ = r
		bh = o
		bi = p
		goto b
	}
	ov = fv
	ow = dF
	ox = fw
	oy = fx
aZ:
	vz = m.G1
	if vz == 0 {
		goto a0
	}
	fy = ov
	c6 = ow
	dG = ox
	ir = oy
a1:
	vH = m.G1
	if base.B2i32(vH == 0)|base.B2i32(v == 20) != 0 {
		goto a2
	}
a3:
	vJ = m.G1
	if vJ == 0 {
		goto a4
	}
	dH = fy
	b5 = ir
a5:
	vK = m.G1
	if dH != 0 {
		goto a6
	}
	oI = 1
a7:
	if oI != 0 {
		goto a8
	}
	oK = dH
a9:
	vP = m.G1
	if vP == 0 {
		goto ba
	}
	fz = oK
bb:
	vQ = m.G1
	if base.B2i32(vQ == 0)|base.B2i32(v == 22) != 0 {
		goto bc
	}
	oM = fz
bd:
	dI = oM
be:
	vT = m.G1
	if vT == 0 {
		goto bf
	}
	fA = dI
	fB = c6
	iy = dG
	iz = bt
bg:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(v == 23) != 0 {
		goto bh
	}
bi:
	v2 = m.G1
	if v2 == 0 {
		goto bj
	}
	fC = fA
	iG = fB
	iH = iy
	fD = b5
	fE = iz
	fF = aA
bk:
	v9 = m.G1
	if base.B2i32(v9 == 0)|base.B2i32(v == 24) != 0 {
		goto bl
	}
	dJ = fC
bm:
	wc = m.G1
	if wc == 0 {
		goto bn
	}
	fG = dJ
	bU = iG
	c7 = iH
	c8 = an
	aB = fD
	aC = fE
	aD = ar
	aE = fF
	aF = as
	aG = at
	aH = au
	aI = av
	aJ = aw
bo:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(v == 25) != 0 {
		goto bp
	}
bq:
	wf = m.G1
	if wf == 0 {
		goto br
	}
	fH = fG
	al = ae
bs:
	wg = m.G1
	if wg == 0 {
		goto bt
	}
	fI = fH
bu:
	wi = m.G1
	if wi == 0 {
		goto bv
	}
	iK = fI
	fJ = c8
bw:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(v == 26) != 0 {
		goto bx
	}
	dK = iK
by:
	wm = m.G1
	if wm == 0 {
		goto bz
	}
	pa = dK
	fK = fJ
bA:
	wn = m.G1
	if wn == 0 {
		goto bB
	}
	c9 = pa
	fL = c7
bC:
	wq = m.G1
	if wq == 0 {
		goto bD
	}
	da = fL
bE:
	wr = m.G1
	if wr == 0 {
		goto bF
	}
	fM = c9
	dL = fK
bG:
	ws = m.G1
	if base.B2i32(ws == 0)|base.B2i32(v == 27) != 0 {
		goto bH
	}
	db = fM
bI:
	wv = m.G1
	if wv == 0 {
		goto bJ
	}
	iN = bU
	iO = da
bK:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(v == 28) != 0 {
		goto bL
	}
	dM = db
bM:
	wz = m.G1
	if wz == 0 {
		goto bN
	}
	pi = dM
	iQ = iN
	iR = iO
	pj = dL
bO:
	wA = m.G1
	if wA == 0 {
		goto bP
	}
	fN = pi
	dN = pj
bQ:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(v == 29) != 0 {
		goto bR
	}
	dc = fN
bS:
	wE = m.G1
	if wE == 0 {
		goto bT
	}
	iU = iQ
	iV = iR
bU:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(v == 30) != 0 {
		goto bV
	}
	dO = dc
bW:
	wI = m.G1
	if wI == 0 {
		goto bX
	}
	po = dO
	iX = iU
	iY = iV
	pp = dN
bY:
	wJ = m.G1
	if wJ == 0 {
		goto bZ
	}
	fO = po
	fP = pp
b0:
	wK = m.G1
	if base.B2i32(wK == 0)|base.B2i32(v == 31) != 0 {
		goto b1
	}
	dP = fO
b2:
	wN = m.G1
	if wN == 0 {
		goto b3
	}
	i1 = dP
	i2 = iX
	i3 = iY
	i4 = fP
b4:
	wO = m.G1
	if wO == 0 {
		goto b5
	}
	dQ = i1
	fQ = i2
	fR = i3
	fS = i4
	fT = aB
	fU = aC
	fV = aD
	fW = al
	fX = aE
	fY = aF
	fZ = aG
	f0 = aH
	f1 = aI
	f2 = aJ
b6:
	wP = m.G1
	if base.B2i32(wP == 0)|base.B2i32(v == 32) != 0 {
		goto b7
	}
b8:
	wR = m.G1
	if wR == 0 {
		k0 = dQ
		bA = i
		bu = s
		bB = t
		bl = q
		bm = c
		bC = j
		bD = f
		bE = u
		dd = fQ
		dU = fR
		bF = v
		aT = d
		de = fS
		bG = fT
		bH = fU
		ax = e
		bn = g
		bo = h
		bI = fV
		dV = fW
		bJ = fX
		bK = fY
		bL = fZ
		bM = f0
		bN = k
		bO = l
		bq = n
		bP = f1
		bQ = f2
		bv = r
		bR = o
		bS = p
		goto k
	}
	ps = dQ
	i5 = fQ
	i6 = fR
	i7 = fS
	i8 = fT
	i9 = fU
	ja = fV
	jb = fW
	jc = fX
	jd = fY
	je = fZ
	jf = f0
	jg = f1
	jh = f2
b9:
	wS = m.G1
	if wS == 0 {
		goto ca
	}
	f3 = ps
cb:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(v == 33) != 0 {
		goto cc
	}
cd:
	wV = m.G1
	if wV == 0 {
		goto ce
	}
	pt = f3
	ji = i5
	jj = i6
	jk = i7
	jl = i8
	jm = i9
	jn = ja
	jo = jb
	jp = jc
	jq = jd
	jr = je
	js = jf
	jt = jg
	ju = jh
cf:
	wW = m.G1
	if wW == 0 {
		goto cg
	}
	f4 = pt
ch:
	wX = m.G1
	if base.B2i32(wX == 0)|base.B2i32(v == 34) != 0 {
		goto ci
	}
cj:
	wZ = m.G1
	if wZ == 0 {
		goto ck
	}
	pu = f4
	jv = i
	jw = s
	jx = t
	jy = q
	jz = c
	jA = j
	jB = f
	jC = u
	jD = ji
	jE = jj
	jF = v
	dR = d
	jG = jk
	jH = jl
	jI = jm
	jJ = e
	jK = g
	jL = h
	jM = jn
	jN = jo
	jO = jp
	jP = jq
	jQ = jr
	jR = js
	jS = k
	jT = l
	jU = n
	jV = jt
	jW = ju
	jX = r
	jY = o
	jZ = p
cl:
	w0 = m.G1
	if w0 == 0 {
		goto cm
	}
	f5 = pu
cn:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(jF == 35) != 0 {
		goto co
	}
cp:
	w3 = m.G1
	if w3 == 0 {
		goto cq
	}
	pv = f5
	j0 = jv
	j1 = jw
	j2 = jx
	j3 = jy
	j4 = jz
	j5 = jA
	j6 = jB
	j7 = jC
	j8 = jD
	j9 = jE
	ka = jF
	dS = dR
	kb = jG
	kc = jH
	kd = jI
	ke = jJ
	kf = jK
	kg = jL
	kh = jM
	ki = jN
	kj = jO
	kk = jP
	kl = jQ
	km = jR
	kn = jS
	ko = jT
	kp = jU
	kq = jV
	kr = jW
	ks = jX
	kt = jY
	ku = jZ
cr:
	w4 = m.G1
	if w4 == 0 {
		goto cs
	}
	f6 = pv
ct:
	w5 = m.G1
	if base.B2i32(w5 == 0)|base.B2i32(ka == 36) != 0 {
		goto cu
	}
cv:
	w7 = m.G1
	if w7 == 0 {
		goto cw
	}
	pw = f6
	kv = j0
	kw = j1
	kx = j2
	ky = j3
	kz = j4
	kA = j5
	kB = j6
	kC = j7
	kD = j8
	kE = j9
	kF = ka
	dT = dS
	kG = kb
	kH = kc
	kI = kd
	kJ = ke
	kK = kf
	kL = kg
	kM = kh
	kN = ki
	kO = kj
	kP = kk
	kQ = kl
	kR = km
	kS = kn
	kT = ko
	kU = kp
	kV = kq
	kW = kr
	kX = ks
	kY = kt
	kZ = ku
cx:
	w8 = m.G1
	if w8 == 0 {
		goto cy
	}
	f7 = pw
cz:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(kF == 37) != 0 {
		goto cA
	}
cB:
	xb = m.G1
	if xb == 0 {
		goto cC
	}
	k0 = f7
	bA = kv
	bu = kw
	bB = kx
	bl = ky
	bm = kz
	bC = kA
	bD = kB
	bE = kC
	dd = kD
	dU = kE
	bF = kF
	aT = dT
	de = kG
	bG = kH
	bH = kI
	ax = kJ
	bn = kK
	bo = kL
	bI = kM
	dV = kN
	bJ = kO
	bK = kP
	bL = kQ
	bM = kR
	bN = kS
	bO = kT
	bq = kU
	bP = kV
	bQ = kW
	bv = kX
	bR = kY
	bS = kZ
k:
	xc = m.G1
	px = 1
	xd = m.G1
	if xd != 0 {
		goto cD
	}
	f8 = de & px
cE:
	if f8 != 0 {
		goto cF
	}
	py = px
cG:
	if py != 0 {
		goto cH
	}
	k5 = f8
	k6 = dU
	k7 = de
	pK = dV
cI:
	xq = m.G1
	if xq != 0 {
		goto cJ
	}
	gf = 0
cK:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(bF == 40) != 0 {
		goto cL
	}
	d0 = k5
cM:
	xu = m.G1
	if xu == 0 {
		goto cN
	}
	gg = d0
	gh = bA
	gi = bu
	gj = bB
	gk = bl
	d1 = bm
	gl = bC
	gm = bD
	d2 = bE
	k9 = dd
	cj = k6
	gn = bF
	ck = aT
	pN = k7
	gp = bG
	gq = bH
	gr = ax
	gs = bn
	gt = bo
	gu = bI
	gv = gf
	gw = bJ
	gx = bK
	gy = bL
	gz = bM
	gA = bN
	gB = bO
	gC = bq
	gD = bP
	gE = bQ
	gF = bv
	gG = bR
	gH = bS
cO:
	xv = m.G1
	if xv == 0 {
		goto cP
	}
	gI = k9
	gJ = pN
cQ:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(gn == 41) != 0 {
		goto cR
	}
cS:
	b7 = gg
	bX = gh
	cl = gi
	b8 = gj
	cm = gk
	bY = d1
	b9 = gl
	bZ = gm
	cn = d2
	gO = gI
	co = cj
	cp = gn
	cq = ck
	d5 = gJ
	d6 = gp
	d7 = gq
	cr = gr
	cs = gs
	ct = gt
	d8 = gu
	cu = gv
	cv = gw
	b0 = gx
	d9 = gy
	cw = gz
	cx = gA
	cy = gB
	cz = gC
	ea = gD
	bw = gE
	cA = gF
	cB = gG
	cC = gH
m:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(cp == 42) != 0 {
		goto cT
	}
	cE = gO
cU:
	y2 = m.G1
	if y2 == 0 {
		goto cV
	}
	qa = cE
	qb = co
	qc = d7
	ec = ea
cW:
	dg = qa
	b1 = qb
	qd = d5
	qe = d6
	dh = qc
	lv = d8
	lw = d9
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y5 = m.G1
	if y5 == 0 {
		goto cY
	}
	ed = qd
	cF = qe
cZ:
	zb = m.G1
	if zb == 0 {
		goto c0
	}
	gV = lv
	gW = lw
c1:
	zd = m.G1
	if base.B2i32(zd == 0)|base.B2i32(cp == 43) != 0 {
		goto c2
	}
	ly = gW
c3:
	zg = m.G1
	if zg == 0 {
		goto c4
	}
	qj = dh
c5:
	gX = qj
	gY = gV
	gZ = ly
c6:
	zh = m.G1
	if zh == 0 {
		goto c7
	}
	g0 = ed
c8:
	zj = m.G1
	if base.B2i32(zj == 0)|base.B2i32(cp == 44) != 0 {
		goto c9
	}
da:
	zl = m.G1
	if zl == 0 {
		goto db
	}
	qn = dg
	qo = b1
	qp = g0
dc:
	zm = m.G1
	if zm != 0 {
		goto dd
	}
	qq = 0
de:
	g2 = b7
	ee = bX
	ef = cl
	eg = b8
	eh = cm
	ei = bY
	ej = b9
	ek = bZ
	el = cn
	em = qn
	en = qo
	eo = cp
	ep = cq
	g3 = qp
	eq = cF
	er = gX
	es = cr
	et = cs
	eu = ct
	ev = qq
	ew = cu
	ex = cv
	ey = b0
	ez = gZ
	eA = cw
	eB = cx
	eC = cy
	eD = cz
	eE = ec
	eF = bw
	eG = cA
	eH = cB
	eI = cC
e:
	zn = m.G1
	if zn == 0 {
		goto df
	}
	g4 = g2
	g5 = ee
	g6 = ef
	g7 = eg
	g8 = eh
	eJ = ei
	eK = ej
	eL = ek
	g9 = el
	ha = em
	hb = en
	hc = eo
	hd = ep
	he = g3
	hf = eq
	hg = er
	hh = es
	hi = et
	hj = eu
	lz = ev
	hk = ew
	hl = ex
	eM = ey
	hm = ez
	hn = eA
	ho = eB
	hp = eC
	hq = eD
	hr = eE
	hs = eF
	ht = eG
	hu = eH
	hv = eI
n:
	zo = m.G1
	if zo != 0 {
		goto dg
	}
	lA = 1
dh:
	zp = m.G1
	if base.B2i32(zp == 0)|base.B2i32(hc == 45) != 0 {
		goto di
	}
dj:
	aU = g5
	aV = g6
	aW = g7
	aX = g8
	aK = eJ
	aY = eK
	aL = eL
	aZ = g9
	a0 = ha
	a1 = hb
	a2 = hc
	aM = hd
	aN = he
	a3 = hf
	a4 = hg
	a5 = hh
	a6 = hi
	a7 = hj
	aO = lA
	a8 = hk
	aP = hl
	a9 = eM
	ba = hm
	bb = hn
	bc = ho
	bd = hp
	be = hq
	bf = hr
	bg = hs
	aQ = ht
	bh = hu
	bi = hv
b:
	zr = m.G1
	if zr == 0 {
		goto dk
	}
dl:
	qt = aK
	qu = aL
	eN = aM
	qv = aN
	lC = aO
	eO = aP
dm:
	zt = m.G1
	if zt == 0 {
		goto dn
	}
	qx = qt
	qy = qu
do:
	lE = qx
	lF = qy
	lG = eN
o:
	zu = m.G1
	if zu != 0 {
		goto dp
	}
	qz = lF
dq:
	di = qz
	dj = lG
c:
	zv = m.G1
	if zv == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 128
	qG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(qG)))
	qH = *(*int32)(unsafe.Add(a, uint32(af)))
	qI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	qJ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	qK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	qL = *(*int32)(unsafe.Add(a, uint32(af)+20))
	qM = *(*int32)(unsafe.Add(a, uint32(af)+24))
	qN = *(*int32)(unsafe.Add(a, uint32(af)+28))
	qO = *(*int32)(unsafe.Add(a, uint32(af)+32))
	qP = *(*int32)(unsafe.Add(a, uint32(af)+36))
	qQ = *(*int32)(unsafe.Add(a, uint32(af)+40))
	qR = *(*int32)(unsafe.Add(a, uint32(af)+44))
	qS = *(*int32)(unsafe.Add(a, uint32(af)+48))
	qT = *(*int32)(unsafe.Add(a, uint32(af)+52))
	qU = *(*int32)(unsafe.Add(a, uint32(af)+56))
	qV = *(*int32)(unsafe.Add(a, uint32(af)+60))
	qW = *(*int32)(unsafe.Add(a, uint32(af)+64))
	qX = *(*int32)(unsafe.Add(a, uint32(af)+68))
	qY = *(*int32)(unsafe.Add(a, uint32(af)+72))
	qZ = *(*int32)(unsafe.Add(a, uint32(af)+76))
	q0 = *(*int32)(unsafe.Add(a, uint32(af)+80))
	q1 = *(*int32)(unsafe.Add(a, uint32(af)+84))
	q2 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	q3 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	q4 = *(*int32)(unsafe.Add(a, uint32(af)+96))
	q5 = *(*int32)(unsafe.Add(a, uint32(af)+100))
	q6 = *(*int32)(unsafe.Add(a, uint32(af)+104))
	q7 = *(*int32)(unsafe.Add(a, uint32(af)+108))
	q8 = *(*int32)(unsafe.Add(a, uint32(af)+112))
	q9 = *(*int32)(unsafe.Add(a, uint32(af)+116))
	ra = *(*int32)(unsafe.Add(a, uint32(af)+120))
	rb = *(*int32)(unsafe.Add(a, uint32(af)+124))
	rc = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cG = qH
	eP = rc
	lJ = qI
	lK = qJ
	lL = qK
	hw = qL
	hx = qM
	eQ = qN
	eR = qO
	lM = qQ
	lN = qP
	lO = qR
	lP = qS
	lQ = qT
	lR = qV
	lS = qU
	lT = qW
	lU = qX
	lV = qY
	lW = qZ
	lX = q0
	lY = q1
	lZ = q2
	l9 = q3
	ma = q4
	mb = q5
	mc = q6
	md = q7
	me = q9
	mf = q8
	mg = ra
	mh = rb
	goto y
a:
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = ad
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA + 4
	zB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(ag)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(ag)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(ag)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(ag)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(ag)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(ag)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(ag)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(ag)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(ag)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(ag)+116)) = Z
	*(*int32)(unsafe.Add(a, uint32(ag)+120)) = ab
	*(*int32)(unsafe.Add(a, uint32(ag)+124)) = ac
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE + 128
	m.StepsLeft = b
	return 0
z:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	mi = rj
	goto A
B:
	mj = m.G0
	mk = mj - 272
	m.G0 = mk
	ml = mj
	cH = mk
	goto C
D:
	if cG != 0 {
		mn = 16
		mo = cG + mn
		rm = *(*int32)(unsafe.Add(a, uint32(mo)))
		rn = int32(*(*uint16)(unsafe.Add(a, uint32(cG+2))))
		eS = rn & mn
		hz = rm
		mp = mo
		goto E
	}
	hy = 0
	mm = *(*int32)(unsafe.Add(a, uint32(eP)))
	if mm&4 == hy {
		di = hy
		dj = cH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = mm | 8
	di = hy
	dj = cH
	goto c
F:
	if hz != 0 {
		rp = *(*int32)(unsafe.Add(a, uint32(eR)+4))
		rq = *(*int32)(unsafe.Add(a, uint32(eR)))
		mr = 4
		eT = 0
		ms = eT
		mt = hx + 12
		mu = rp
		mv = rq
		mw = int32(uint32(eS) >> (uint(mr) % 32))
		mx = eT
		my = eT
		mz = eQ + 92
		mA = eQ + 88
		mB = eT
		mC = cG + 20
		mD = hw + mr
		goto G
	}
	mq = 0
	if eS != 0 {
		lE = mq
		lF = 1
		lG = cH
		goto o
	}
	di = mq
	dj = cH
	goto c
I:
	mI = n << 2
	rs = *(*int32)(unsafe.Add(a, uint32(o)))
	hA = *(*int32)(unsafe.Add(a, uint32(mI+rs)))
	if hA == 0 {
		qt = c
		qu = f
		eN = d
		qv = am
		lC = bx
		eO = ai
		goto dm
	}
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(hA))))
	az = hA
	bT = mJ
	dl = mI
	eU = base.B2i32(mJ == 57)
	goto J
K:
	if eU != 0 {
		n7 = az
		n8 = bT
		n9 = dl
		an = am
		oa = eU
		ob = ao
		ar = bx
		aA = ai
		as = dk
		at = ap
		au = aq
		av = aR
		aw = ay
		goto aK
	}
	eV = base.B2i32(bT == 140)
	goto L
M:
	if eV != 0 {
		hR = az
		hS = bT
		nW = dl
		cX = am
		hT = eV
		cY = ao
		cZ = bx
		c0 = ai
		c1 = dk
		c2 = ap
		c3 = aq
		c4 = aR
		c5 = ay
		goto aF
	}
	mK = base.B2i32(bT != 91)
	if bT != 91 {
		fG = az
		bU = bT
		c7 = dl
		c8 = am
		aB = mK
		aC = ao
		aD = bx
		aE = ai
		aF = dk
		aG = ap
		aH = aq
		aI = aR
		aJ = ay
		goto bo
	}
	eW = base.B2i32((am|bx)&1 == 0)
	cI = mK
	ah = az + 16
	goto N
O:
	if eW != 0 {
		ak = az
		cL = bT
		mY = eW
		cM = cI
		do = bx
		goto ad
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ | 64
	rw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if rw == 1 {
		goto ds
	}
dt:
	mL = cJ | 2112
	*(*int32)(unsafe.Add(a, uint32(i))) = mL
	g4 = az
	g5 = i
	g6 = s
	g7 = t
	g8 = q
	eJ = c
	eK = j
	eL = f
	g9 = u
	ha = cJ
	hb = mL
	hc = v
	hd = d
	he = am
	hf = cI
	hg = ao
	hh = e
	hi = g
	hj = h
	lz = bx
	hk = ae
	hl = ai
	eM = ah
	hm = ap
	hn = aq
	ho = k
	hp = l
	hq = n
	hr = aR
	hs = ay
	ht = r
	hu = o
	hv = p
	goto n
du:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	rA = base.B2i32(mM&2 == 0)
	if mM&2 == 0 {
		g4 = az
		g5 = i
		g6 = s
		g7 = t
		g8 = q
		eJ = c
		eK = j
		eL = f
		g9 = u
		ha = cJ
		hb = rA
		hc = v
		hd = d
		he = am
		hf = cI
		hg = ao
		hh = e
		hi = g
		hj = h
		lz = bx
		hk = ae
		hl = ai
		eM = ah
		hm = ap
		hn = aq
		ho = k
		hp = l
		hq = n
		hr = aR
		hs = ay
		ht = r
		hu = o
		hv = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ | 2112
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 3
	hB = cJ
	eX = d + 80
	cb = 1
	goto P
ds:
	rx = *(*int32)(unsafe.Add(a, uint32(az+20)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(ry))))
	if rz == 9 {
		goto du
	}
	goto dt
Q:
	mO = 1
	m.StepsLeft = b - 1
	rC = Fn3770(m, c, h, g, 16, mO, eX)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == mO {
		w = az
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = hB
		G = eX
		H = d
		I = am
		J = cI
		K = ao
		L = e
		N = g
		O = h
		P = cb
		Q = ae
		R = ai
		S = ah
		T = ap
		U = aq
		V = k
		W = l
		X = n
		Y = aR
		Z = ay
		aa = r
		ab = o
		ac = p
		ad = 0
		goto a
	}
	cK = rC
	goto R
S:
	mP = cK + 8
	mQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mQ
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	*(*int32)(unsafe.Add(a, uint32(mQ+4))) = cK
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 1
	eY = d - -64
	hC = mP
	goto T
U:
	hD = 1
	m.StepsLeft = b - 1
	rG = Fn3770(m, c, h, g, 26, hD, eY)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == hD {
		w = az
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = cK
		G = eY
		H = d
		I = am
		J = hC
		K = ao
		L = e
		N = g
		O = h
		P = cb
		Q = ae
		R = ai
		S = ah
		T = ap
		U = aq
		V = k
		W = l
		X = n
		Y = aR
		Z = ay
		aa = r
		ab = o
		ac = p
		ad = hD
		goto a
	}
	cc = rG
	goto V
W:
	mR = cc + 8
	mS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mS
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	mT = mS + 4
	*(*int32)(unsafe.Add(a, uint32(mT))) = cc
	eZ = mT
	dm = mR
	goto X
Y:
	mU = 1
	m.StepsLeft = b - 1
	Fn3823(m, c, az, ah, 0, 10, mU, j, f)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == mU {
		w = az
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = cc
		G = eZ
		H = d
		I = am
		J = dm
		K = ao
		L = e
		N = g
		O = h
		P = cb
		Q = ae
		R = ai
		S = ah
		T = ap
		U = aq
		V = k
		W = l
		X = n
		Y = aR
		Z = ay
		aa = r
		ab = o
		ac = p
		ad = 2
		goto a
	}
	goto Z
aa:
	mV = 0
	mW = 1
	m.StepsLeft = b - 1
	rM = Fn3808(m, c, h, g, 170, 5, mV, mW, mV)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == mW {
		w = az
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = cc
		G = eZ
		H = d
		I = am
		J = dm
		K = ao
		L = e
		N = g
		O = h
		P = cb
		Q = ae
		R = ai
		S = ah
		T = ap
		U = aq
		V = k
		W = l
		X = n
		Y = aR
		Z = ay
		aa = r
		ab = o
		ac = p
		ad = 3
		goto a
	}
	dn = rM
	goto ab
ac:
	hE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dn+8))) = hE
	*(*int32)(unsafe.Add(a, uint32(e))) = dn
	mX = hE + 4
	*(*int32)(unsafe.Add(a, uint32(mX))) = dn
	aU = i
	aV = s
	aW = t
	aX = q
	aK = c
	aY = j
	aL = f
	aZ = u
	a0 = hE
	a1 = mX
	a2 = v
	aM = d
	aN = am
	a3 = dm
	a4 = ao
	a5 = e
	a6 = g
	a7 = h
	aO = cb
	a8 = ae
	aP = ai
	a9 = ah
	ba = ap
	bb = aq
	bc = k
	bd = l
	be = n
	bf = aR
	bg = ay
	aQ = r
	bh = o
	bi = p
	goto b
ae:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+2))))
	dp = base.B2i32(rQ&4 == 0)
	goto af
ag:
	mZ = rR
	goto ah
ai:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(v == 4) != 0 {
		goto dv
	}
	aS = aR
dw:
	so = m.G1
	if so == 0 {
		goto dx
	}
	e1 = dp
dy:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(v == 5) != 0 {
		goto dz
	}
	bj = ay
dA:
	sV = m.G1
	if sV == 0 {
		goto dB
	}
	ng = cL
	nh = e1
	ni = am
	nj = cM
	by = do
dC:
	bk = ng
	b2 = nh
	br = ni
	bs = nj
	nk = ao
	hH = ap
	e3 = aq
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sX = m.G1
	if sX == 0 {
		goto dE
	}
	dq = nk
dF:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(v == 6) != 0 {
		goto dG
	}
	bp = hH
dH:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(v == 7) != 0 {
		goto dI
	}
	b3 = dq
dJ:
	s7 = m.G1
	if s7 != 0 {
		goto dK
	}
	e4 = base.B2i32(b3 == 2)
dL:
	s8 = m.G1
	if s8 == 0 {
		goto dM
	}
	dr = e4
dN:
	s9 = m.G1
	if s9|dr != 0 {
		goto dO
	}
	e5 = b3 >> 1
dP:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(v == 9) != 0 {
		goto dQ
	}
dR:
	tf = m.G1
	if tf != 0 {
		goto dS
	}
	nm = b2 - 1
dT:
	cO = nm
	nn = e5
	no = dr
dU:
	tg = m.G1
	if tg == 0 {
		goto dV
	}
	e6 = nn
	b4 = no
dW:
	th = m.G1
	if b4 != 0 {
		goto dX
	}
	np = 1
dY:
	if np != 0 {
		goto dZ
	}
	e9 = e6
d0:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(v == 11) != 0 {
		goto d1
	}
	hJ = e9
d2:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(v == 12) != 0 {
		goto d3
	}
d4:
	tT = m.G1
	if tT == 0 {
		goto d5
	}
	nG = bk
	nH = cO
	hK = br
	nI = bs
	hL = hJ
	ds = by
	cQ = bp
	cR = b4
	cS = aS
	cT = bj
	goto aj
dv:
	m0 = 0
	rT = m.G1
	if rT == 2 {
		goto d6
	}
	m1 = m0
d7:
	r0 = m.G1
	if r0 == 2 {
		goto d8
	}
	m2 = m0
d9:
	r7 = m.G1
	if r7 == 0 {
		goto ea
	}
	e0 = m1
eb:
	r9 = m.G1
	m3 = 0
	if base.B2i32(r9 == m3)|base.B2i32(m2 == m3) != 0 {
		goto ec
	}
	hF = e0
ed:
	sc = m.G1
	if sc == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	sn = m.G1
	if sn == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = cL
		G = dp
		H = d
		I = am
		J = cM
		K = ao
		L = e
		N = g
		O = h
		P = do
		Q = ae
		R = ai
		S = ah
		T = ap
		U = aq
		V = k
		W = l
		X = n
		Y = aR
		Z = ay
		aa = r
		ab = o
		ac = p
		ad = 4
		goto a
	}
	aS = m5
	goto dw
d6:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 4
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	m1 = rZ
	goto d7
ef:
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(se))) = 0
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	m4 = 4
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + m4
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = e0
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm + m4
	m5 = 0
	goto p
d8:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	m2 = r6
	goto d9
ea:
	r8 = *(*int32)(unsafe.Add(a, _consts[25]))
	e0 = r8
	goto eb
ec:
	m.StepsLeft = b - 1
	sa = Fn2815(m, e0, 8, 40)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		goto ef
	}
	hF = sa
	goto ed
ee:
	*(*int64)(unsafe.Add(a, uint32(hF+12))) = 2
	m5 = hF
	goto p
dx:
	sp = *(*int32)(unsafe.Add(a, uint32(ah)))
	e1 = sp
	goto dy
dz:
	m6 = 0
	sr = m.G1
	if sr == 2 {
		goto eg
	}
	e2 = e1
	m8 = m6
eh:
	sy = m.G1
	if sy == 2 {
		goto ei
	}
	m9 = m6
ej:
	sF = m.G1
	if sF == 0 {
		goto ek
	}
	hG = m8
el:
	sH = m.G1
	na = 0
	if base.B2i32(sH == na)|base.B2i32(m9 == na) != 0 {
		goto em
	}
	nb = e2
en:
	sK = m.G1
	if sK == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	sU = m.G1
	if sU == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = cL
		G = e1
		H = d
		I = am
		J = cM
		K = ao
		L = e
		N = g
		O = h
		P = do
		Q = ae
		R = ai
		S = ah
		T = ap
		U = aq
		V = k
		W = l
		X = n
		Y = aS
		Z = ay
		aa = r
		ab = o
		ac = p
		ad = 5
		goto a
	}
	bj = nd
	goto dA
eg:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 8
	sv = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(m7)))
	sx = *(*int32)(unsafe.Add(a, uint32(m7)+4))
	e2 = sw
	m8 = sx
	goto eh
ep:
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = 0
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 4
	sQ = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = e2
	*(*int32)(unsafe.Add(a, uint32(nc)+4)) = hG
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 8
	nd = 0
	goto q
ei:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	m9 = sE
	goto ej
ek:
	sG = *(*int32)(unsafe.Add(a, _consts[24]))
	hG = sG
	goto el
em:
	m.StepsLeft = b - 1
	sI = Fn1414(m, hG, e2)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		goto ep
	}
	nb = sI
	goto en
eo:
	nd = nb
	goto q
dB:
	cN = 0
	ne = *(*int32)(unsafe.Add(a, uint32(ah)))
	sW = base.B2i32(ne == cN)
	if ne == cN {
		b7 = ak
		bX = i
		cl = s
		b8 = t
		cm = q
		bY = c
		b9 = j
		bZ = f
		cn = u
		gO = cL
		co = cN
		cp = v
		cq = d
		d5 = sW
		d6 = cM
		d7 = ao
		cr = e
		cs = g
		ct = h
		d8 = cN
		cu = ae
		cv = ai
		b0 = ah
		d9 = ap
		cw = aq
		cx = k
		cy = l
		cz = n
		ea = aS
		bw = bj
		cA = r
		cB = o
		cC = p
		goto m
	}
	nf = 0
	ng = nf
	nh = cN
	ni = 1
	nj = nf
	by = cN
	goto dC
dE:
	sY = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY+bs)))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ+16)))
	dq = s0
	goto dF
dG:
	m.StepsLeft = b - 1
	s2 = Fn3822(m, c, dq, f)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bk
		G = b2
		H = d
		I = br
		J = bs
		K = dq
		L = e
		N = g
		O = h
		P = by
		Q = ae
		R = ai
		S = ah
		T = hH
		U = e3
		V = k
		W = l
		X = n
		Y = aS
		Z = bj
		aa = r
		ab = o
		ac = p
		ad = 6
		goto a
	}
	bp = s2
	goto dH
dI:
	m.StepsLeft = b - 1
	s5 = Fn3112(m, aS, bp)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bk
		G = b2
		H = d
		I = br
		J = bs
		K = dq
		L = e
		N = g
		O = h
		P = by
		Q = ae
		R = ai
		S = ah
		T = bp
		U = e3
		V = k
		W = l
		X = n
		Y = aS
		Z = bj
		aa = r
		ab = o
		ac = p
		ad = 7
		goto a
	}
	b3 = s5
	goto dJ
dK:
	e4 = e3
	goto dL
dM:
	if e4 != 0 {
		cO = b2
		nn = b3
		no = e4
		goto dU
	}
	dr = base.B2i32(b3&1 == 0)
	goto dN
dO:
	ta = m.G1
	if base.B2i32(ta == 0)|base.B2i32(v == 8) != 0 {
		goto eq
	}
	nl = b3
er:
	e5 = nl
	goto dP
eq:
	m.StepsLeft = b - 1
	tb = Fn4254(m, b3)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bk
		G = b2
		H = d
		I = br
		J = bs
		K = b3
		L = e
		N = g
		O = h
		P = by
		Q = ae
		R = ai
		S = ah
		T = bp
		U = dr
		V = k
		W = l
		X = n
		Y = aS
		Z = bj
		aa = r
		ab = o
		ac = p
		ad = 8
		goto a
	}
	nl = tb
	goto er
dQ:
	m.StepsLeft = b - 1
	Fn1426(m, bj, e5, 0)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bk
		G = b2
		H = d
		I = br
		J = bs
		K = e5
		L = e
		N = g
		O = h
		P = by
		Q = ae
		R = ai
		S = ah
		T = bp
		U = dr
		V = k
		W = l
		X = n
		Y = aS
		Z = bj
		aa = r
		ab = o
		ac = p
		ad = 9
		goto a
	}
	goto dR
dS:
	nm = b2
	goto dT
dV:
	e6 = br
	b4 = base.B2i32(uint32(bk) < 1073741824)
	goto dW
dX:
	np = th
	goto dY
dZ:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(v == 10) != 0 {
		goto es
	}
	nz = e6
et:
	e9 = nz
	goto d0
es:
	nq = 0
	tj = m.G1
	if tj == 2 {
		goto eu
	}
	e7 = bk
	ns = nq
ev:
	tq = m.G1
	if tq == 2 {
		goto ew
	}
	nt = nq
ex:
	tx = m.G1
	if tx == 0 {
		goto ey
	}
	e8 = ns
ez:
	tz = m.G1
	nu = 0
	if base.B2i32(tz == nu)|base.B2i32(nt == nu) != 0 {
		goto eA
	}
	cP = e8
eB:
	tC = m.G1
	if tC == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	tN = m.G1
	if tN == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bk
		G = cO
		H = d
		I = br
		J = bs
		K = e6
		L = e
		N = g
		O = h
		P = by
		Q = ae
		R = ai
		S = ah
		T = bp
		U = b4
		V = k
		W = l
		X = n
		Y = aS
		Z = bj
		aa = r
		ab = o
		ac = p
		ad = 10
		goto a
	}
	nz = ny
	goto et
eu:
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm - 8
	tn = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(tn)))
	to = *(*int32)(unsafe.Add(a, uint32(nr)))
	tp = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	e7 = to
	ns = tp
	goto ev
eD:
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = 0
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI + 4
	tJ = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = e7
	*(*int32)(unsafe.Add(a, uint32(nx)+4)) = e8
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 8
	ny = 0
	goto r
ew:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 4
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	nt = tw
	goto ex
ey:
	ty = *(*int32)(unsafe.Add(a, _consts[13]))
	e8 = ty
	goto ez
eA:
	hI = 1
	m.StepsLeft = b - 1
	tA = Fn1604(m, e8, hI, hI)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == hI {
		goto eD
	}
	cP = tA
	goto eB
eC:
	nv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if nv&16384 != 0 {
		goto eE
	}
	tD = *(*int32)(unsafe.Add(a, uint32(cP+16)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = e7
	nw = 1
eF:
	*(*int32)(unsafe.Add(a, uint32(cP+12))) = nw
	ny = cP
	goto r
eE:
	*(*int32)(unsafe.Add(a, uint32(cP))) = nv&-16744449 | 32768
	nw = e7
	goto eF
d1:
	m.StepsLeft = b - 1
	tP = Fn3127(m, aS, bp, e9)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bk
		G = cO
		H = d
		I = br
		J = bs
		K = e9
		L = e
		N = g
		O = h
		P = by
		Q = ae
		R = ai
		S = ah
		T = bp
		U = b4
		V = k
		W = l
		X = n
		Y = aS
		Z = bj
		aa = r
		ab = o
		ac = p
		ad = 11
		goto a
	}
	hJ = tP
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn1426(m, bj, bk, 6)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bk
		G = cO
		H = d
		I = br
		J = bs
		K = hJ
		L = e
		N = g
		O = h
		P = by
		Q = ae
		R = ai
		S = ah
		T = bp
		U = b4
		V = k
		W = l
		X = n
		Y = aS
		Z = bj
		aa = r
		ab = o
		ac = p
		ad = 12
		goto a
	}
	goto d4
d5:
	nA = bs + 4
	nB = br + 2
	nC = 1
	nD = cO + nC
	fa = bk + nC
	nE = *(*int32)(unsafe.Add(a, uint32(ah)))
	nF = base.B2i32(uint32(nE) <= uint32(fa))
	if uint32(nE) <= uint32(fa) {
		gg = ak
		gh = i
		gi = s
		gj = t
		gk = q
		d1 = c
		gl = j
		gm = f
		d2 = u
		k9 = fa
		cj = nD
		gn = v
		ck = d
		pN = nB
		gp = nA
		gq = nF
		gr = e
		gs = g
		gt = h
		gu = by
		gv = ae
		gw = ai
		gx = ah
		gy = bp
		gz = b4
		gA = k
		gB = l
		gC = n
		gD = aS
		gE = bj
		gF = r
		gG = o
		gH = p
		goto cO
	}
	bk = fa
	b2 = nD
	br = nB
	bs = nA
	nk = nF
	hH = bp
	e3 = b4
	goto dD
ak:
	nJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = nJ | 64
	nK = *(*int32)(unsafe.Add(a, uint32(ah)))
	fb = nJ
	hM = base.B2i32(uint32(nK) < 2)
	bz = nK
	goto al
am:
	if hM == 0 {
		goto eG
	}
	tW = base.B2i32(bz == 0)
	if bz == 0 {
		hO = fb
		hP = tW
		fd = hK
		fe = hL
		goto az
	}
eH:
	nL = 0
	nM = bz
	goto an
eG:
	*(*int32)(unsafe.Add(a, uint32(i))) = fb | 2112
	goto eH
ap:
	tY = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	nP = *(*int32)(unsafe.Add(a, uint32(tY+cU)))
	tZ = *(*int32)(unsafe.Add(a, uint32(nP+16)))
	fc = nP
	cV = tZ
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3797(m, c, cV, j, 0, f)
	a = m.M
	b = m.StepsLeft
	t1 = m.G1
	if t1 == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = cU
		G = dt
		H = d
		I = fc
		J = bz
		K = cV
		L = e
		N = g
		O = h
		P = ds
		Q = ae
		R = ai
		S = ah
		T = cQ
		U = cR
		V = k
		W = l
		X = n
		Y = cS
		Z = cT
		aa = r
		ab = o
		ac = p
		ad = 13
		goto a
	}
	goto as
at:
	t3 = *(*int32)(unsafe.Add(a, uint32(fc+20)))
	du = t3
	goto au
av:
	m.StepsLeft = b - 1
	Fn3797(m, c, du, j, 0, f)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		w = ak
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = cU
		G = dt
		H = d
		I = du
		J = bz
		K = cV
		L = e
		N = g
		O = h
		P = ds
		Q = ae
		R = ai
		S = ah
		T = cQ
		U = cR
		V = k
		W = l
		X = n
		Y = cS
		Z = cT
		aa = r
		ab = o
		ac = p
		ad = 14
		goto a
	}
	goto aw
ax:
	nQ = cU + 4
	hN = dt - 1
	if hN != 0 {
		cU = nQ
		dt = hN
		nN = du
		nO = cV
		goto ao
	}
	nR = nQ
	nS = hN
	goto ay
aA:
	nT = 1
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bz<<2 | nT
	ff = d + 96
	fg = ai + nT
	goto aB
aC:
	nU = 1
	m.StepsLeft = b - 1
	t9 = Fn3770(m, c, h, g, 26, nU, ff)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == nU {
		w = ff
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = hO
		G = hP
		H = d
		I = fd
		J = bz
		K = fe
		L = e
		N = g
		O = h
		P = ds
		Q = ae
		R = fg
		S = ah
		T = cQ
		U = cR
		V = k
		W = l
		X = n
		Y = cS
		Z = cT
		aa = r
		ab = o
		ac = p
		ad = 15
		goto a
	}
	cW = t9
	goto aD
aE:
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cW+8))) = hQ
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	nV = hQ + 4
	*(*int32)(unsafe.Add(a, uint32(nV))) = cW
	g2 = cW
	ee = i
	ef = s
	eg = t
	eh = q
	ei = c
	ej = j
	ek = f
	el = u
	em = hQ
	en = nV
	eo = v
	ep = d
	g3 = fd
	eq = bz
	er = fe
	es = e
	et = g
	eu = h
	ev = 0
	ew = ae
	ex = fg
	ey = ah
	ez = cQ
	eA = cR
	eB = k
	eC = l
	eD = n
	eE = cS
	eF = cT
	eG = r
	eH = o
	eI = p
	goto e
aG:
	ud = *(*int32)(unsafe.Add(a, uint32(i)))
	nX = ud | 1
	*(*int32)(unsafe.Add(a, uint32(i))) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(hR+24)))
	if nY != 0 {
		dQ = nY
		fQ = hS
		fR = nX
		fS = cX
		fT = hT
		fU = cY
		fV = cZ
		fW = ae
		fX = c0
		fY = c1
		fZ = c2
		f0 = c3
		f1 = c4
		f2 = c5
		goto b6
	}
	hU = 0
	ue = *(*int32)(unsafe.Add(a, uint32(l)))
	uf = *(*int32)(unsafe.Add(a, uint32(k)))
	nZ = *(*int32)(unsafe.Add(a, uint32(ue+uf<<2-16)))
	hV = base.B2i32(nZ != -1)
	if hV == hU {
		goto eI
	}
	n4 = f
	n5 = hU
	hY = nZ
	n6 = hV
eJ:
	uj = *(*int32)(unsafe.Add(a, uint32(n4+80)))
	dv = uj - hY
	dw = n5
	fh = hY
	fi = n6
	goto aH
eI:
	n0 = f
	hW = hU
	n1 = hV
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n0+16)))
	ug = base.B2i32(cd == 0)
	if cd == 0 {
		ps = cd
		i5 = hW
		i6 = ug
		i7 = cX
		i8 = n1
		i9 = cY
		ja = cZ
		jb = ae
		jc = c0
		jd = c1
		je = c2
		jf = c3
		jg = c4
		jh = c5
		goto b9
	}
	n2 = hW + 1
	uh = *(*int32)(unsafe.Add(a, uint32(cd+88)))
	ui = *(*int32)(unsafe.Add(a, uint32(cd+92)))
	hX = *(*int32)(unsafe.Add(a, uint32(uh+ui<<2-16)))
	n3 = base.B2i32(hX == -1)
	if hX == -1 {
		n0 = cd
		hW = n2
		n1 = n3
		goto eK
	}
	n4 = cd
	n5 = n2
	hY = hX
	n6 = n3
	goto eJ
aI:
	m.StepsLeft = b - 1
	Fn3800(m, c, j, h, g, dv, dw)
	a = m.M
	b = m.StepsLeft
	ul = m.G1
	if ul == 1 {
		w = dv
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = dw
		G = fh
		H = d
		I = cX
		J = fi
		K = cY
		L = e
		N = g
		O = h
		P = cZ
		Q = ae
		R = c0
		S = c1
		T = c2
		U = c3
		V = k
		W = l
		X = n
		Y = c4
		Z = c5
		aa = r
		ab = o
		ac = p
		ad = 16
		goto a
	}
	goto aJ
aL:
	hZ = *(*int32)(unsafe.Add(a, uint32(p)))
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+86))))
	if uo&32 != 0 {
		goto eL
	}
	fj = hZ
eM:
	lH = *(*int64)(unsafe.Add(a, uint32(fj+16)))
	ur = base.B2i32(lH&1 == 0)
	if lH&1 == 0 {
		goto eN
	}
	h0 = fj + 17
eO:
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	dx = fj
	fk = h0
	fl = oc
	dy = oc & 4096
	bt = ur
	goto aM
eL:
	up = *(*int32)(unsafe.Add(a, uint32(hZ+108)))
	uq = *(*int32)(unsafe.Add(a, uint32(up+4)))
	fj = uq
	goto eM
eN:
	h0 = base.I32_wrap_i64(lH)
	goto eO
aN:
	if dy != 0 {
		ia = dx
		ft = fk
		ib = fl
		goto l
	}
	ut = fl | 4096
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(ut)
	h1 = *(*int32)(unsafe.Add(a, _consts[30]))
	od = *(*int32)(unsafe.Add(a, _consts[31]))
	uu = base.B2i32(int32(uint32(od)>>4)&1 == 0)
	if int32(uint32(od)>>4)&1 == 0 {
		ia = dx
		ft = h1
		ib = uu
		goto l
	}
	uv = *(*int32)(unsafe.Add(a, uint32(dx+32)))
	fm = uv
	fn = h1
	dz = h1 + 692
	goto aO
aP:
	h2 = 0
	ux = m.G1
	if ux == 2 {
		goto eP
	}
	h4 = fm
	oe = h2
	h5 = h2
eQ:
	uF = m.G1
	if uF == 2 {
		goto eR
	}
	dA = h2
eS:
	uM = m.G1
	if uM == 0 {
		goto eT
	}
	fo = h4
	h6 = oe
eU:
	uO = m.G1
	of = 0
	if base.B2i32(uO == of)|base.B2i32(dA == of) != 0 {
		goto eV
	}
	dC = fo
eW:
	uR = m.G1
	if uR != 0 {
		goto eX
	}
	dD = base.B2i32(dC&1 == 0)
eY:
	uS = m.G1
	if uS == 0 {
		goto eZ
	}
	h8 = dC
e0:
	uT = m.G1
	if base.B2i32(uT == 0)|base.B2i32(dA == 1) != 0 {
		goto e1
	}
e2:
	uV = m.G1
	if uV == 0 {
		goto e3
	}
	ce = h8
e4:
	uW = m.G1
	if uW == 0 {
		goto e5
	}
e6:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(dA == 2) != 0 {
		goto e7
	}
e8:
	u0 = m.G1
	if u0 == 0 {
		goto e9
	}
	dE = ce
s:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(dA == 3) != 0 {
		goto fa
	}
	oi = dE
fb:
	u4 = m.G1
	if u4 == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ve = m.G1
	if ve == 1 {
		w = fm
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = fn
		G = dz
		H = d
		I = an
		J = dy
		K = bt
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = aA
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 17
		goto a
	}
	fs = oj
	goto aQ
eP:
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA - 12
	uB = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(uB)))
	uC = *(*int32)(unsafe.Add(a, uint32(h3)))
	uD = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	uE = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	h4 = uC
	oe = uE
	h5 = uD
	goto eQ
d:
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = fr
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 + 4
	va = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = fp
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = h6
	*(*int32)(unsafe.Add(a, uint32(h9)+8)) = fq
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd + 12
	oj = 0
	goto t
eR:
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI - 4
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	dA = uL
	goto eS
eT:
	uN = m.G0
	dB = uN - 16
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = h4
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = 0
	fo = dB + 8 | 1
	h6 = dB
	goto eU
eV:
	og = 0
	m.StepsLeft = b - 1
	uP = Fn5867(m, 18620560, fo, og)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		fp = fo
		fq = h5
		fr = og
		goto d
	}
	dC = uP
	goto eW
eX:
	dD = h5
	goto eY
eZ:
	if dD != 0 {
		ce = dC
		goto e4
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dC&-2)))
	if h7&255 == 14 {
		dE = h7
		goto s
	}
	h8 = h7
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	oh = 1
	uU = m.G1
	if uU == oh {
		fp = h8
		fq = dD
		fr = oh
		goto d
	}
	goto e2
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	if ce == 0 {
		goto u
	}
	if ce&2 != 0 {
		goto u
	}
	uX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if uX&31 == 20 {
		dE = ce
		goto s
	}
u:
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		fp = ce
		fq = dD
		fr = 2
		goto d
	}
	goto e8
e9:
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	m.StepsLeft = b - 1
	u2 = Fn6285(m, dE)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		fp = dE
		fq = dD
		fr = 3
		goto d
	}
	oi = u2
	goto fb
fc:
	m.G0 = h6 + 16
	oj = oi
	goto t
aR:
	m.StepsLeft = b - 1
	vg = Fn5854(m, dz, fs)
	a = m.M
	b = m.StepsLeft
	vh = m.G1
	if vh == 1 {
		w = fs
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = fn
		G = dz
		H = d
		I = an
		J = dy
		K = bt
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = aA
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 18
		goto a
	}
	ok = vg
	goto aS
aT:
	ic = *(*int32)(unsafe.Add(a, uint32(p)))
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(ic+86))))
	if vj&32 != 0 {
		goto fd
	}
	id = ic
fe:
	lI = *(*int64)(unsafe.Add(a, uint32(id+16)))
	ol = base.I32_wrap_i64(lI)
	vm = base.B2i32(lI&1 == 0)
	if lI&1 == 0 {
		goto ff
	}
	om = id + 17
fg:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(om)+1)))
	fu = base.B2i32(vn&32 == 0)
	ie = ol
	ig = vm
	goto aU
fd:
	vk = *(*int32)(unsafe.Add(a, uint32(ic+108)))
	vl = *(*int32)(unsafe.Add(a, uint32(vk+4)))
	id = vl
	goto fe
ff:
	om = ol
	goto fg
aV:
	if fu != 0 {
		ov = fu
		ow = ft
		ox = ie
		oy = ig
		goto aZ
	}
	vp = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = vp | 8192
	ih = 0
	vq = *(*int32)(unsafe.Add(a, uint32(l)))
	vr = *(*int32)(unsafe.Add(a, uint32(k)))
	on = *(*int32)(unsafe.Add(a, uint32(vq+vr<<2-4)))
	ii = base.B2i32(on != -1)
	if ii == ih {
		goto fh
	}
	os = f
	ot = ih
	il = on
	ou = ii
fi:
	vv = *(*int32)(unsafe.Add(a, uint32(os+80)))
	fv = vv - il
	dF = ot
	fw = il
	fx = ou
	goto aW
fh:
	oo = f
	ij = ih
	op = ii
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(oo+16)))
	vs = base.B2i32(cf == 0)
	if cf == 0 {
		pt = cf
		ji = ij
		jj = vs
		jk = an
		jl = op
		jm = bt
		jn = ar
		jo = ae
		jp = aA
		jq = as
		jr = at
		js = au
		jt = av
		ju = aw
		goto cf
	}
	oq = ij + 1
	vt = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	vu = *(*int32)(unsafe.Add(a, uint32(cf+92)))
	ik = *(*int32)(unsafe.Add(a, uint32(vt+vu<<2-4)))
	or = base.B2i32(ik == -1)
	if ik == -1 {
		oo = cf
		ij = oq
		op = or
		goto fj
	}
	os = cf
	ot = oq
	il = ik
	ou = or
	goto fi
aX:
	m.StepsLeft = b - 1
	Fn3800(m, c, j, h, g, fv, dF)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		w = fv
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = dF
		G = fw
		H = d
		I = an
		J = fx
		K = bt
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = aA
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 19
		goto a
	}
	goto aY
a0:
	vA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = vA | 67
	im = 0
	vB = *(*int32)(unsafe.Add(a, uint32(l)))
	vC = *(*int32)(unsafe.Add(a, uint32(k)))
	oz = *(*int32)(unsafe.Add(a, uint32(vB+vC<<2-16)))
	in = base.B2i32(oz != -1)
	if in == im {
		goto fk
	}
	oE = f
	oF = im
	iq = oz
	oG = in
fl:
	vG = *(*int32)(unsafe.Add(a, uint32(oE+80)))
	fy = vG - iq
	c6 = oF
	dG = iq
	ir = oG
	goto a1
fk:
	oA = f
	io = im
	oB = in
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(oA+16)))
	vD = base.B2i32(cg == 0)
	if cg == 0 {
		pu = cg
		jv = i
		jw = s
		jx = t
		jy = q
		jz = c
		jA = j
		jB = f
		jC = u
		jD = io
		jE = vD
		jF = v
		dR = d
		jG = an
		jH = oB
		jI = bt
		jJ = e
		jK = g
		jL = h
		jM = ar
		jN = ae
		jO = aA
		jP = as
		jQ = at
		jR = au
		jS = k
		jT = l
		jU = n
		jV = av
		jW = aw
		jX = r
		jY = o
		jZ = p
		goto cl
	}
	oC = io + 1
	vE = *(*int32)(unsafe.Add(a, uint32(cg+88)))
	vF = *(*int32)(unsafe.Add(a, uint32(cg+92)))
	ip = *(*int32)(unsafe.Add(a, uint32(vE+vF<<2-16)))
	oD = base.B2i32(ip == -1)
	if ip == -1 {
		oA = cg
		io = oC
		oB = oD
		goto fm
	}
	oE = cg
	oF = oC
	iq = ip
	oG = oD
	goto fl
a2:
	m.StepsLeft = b - 1
	Fn3800(m, c, j, h, g, fy, c6)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		w = fy
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = c6
		G = dG
		H = d
		I = an
		J = ir
		K = bt
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = aA
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 20
		goto a
	}
	goto a3
a4:
	oH = an & 1
	dH = base.B2i32(oH == 0)
	b5 = oH
	goto a5
a6:
	oI = vK
	goto a7
a8:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(v == 21) != 0 {
		goto fn
	}
	is = dH
fo:
	vO = m.G1
	if vO == 0 {
		dI = is
		goto be
	}
	oK = is
	goto a9
fn:
	oJ = 0
	m.StepsLeft = b - 1
	vM = Fn3767(m, c, h, g, 51, oJ, oJ)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		w = dH
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = c6
		G = dG
		H = d
		I = an
		J = b5
		K = bt
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = aA
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 21
		goto a
	}
	is = vM
	goto fo
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 0
	fz = d + 240
	goto bb
bc:
	oL = 1
	m.StepsLeft = b - 1
	vR = Fn3770(m, c, h, g, 53, oL, fz)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == oL {
		w = fz
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = c6
		G = dG
		H = d
		I = an
		J = b5
		K = bt
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = aA
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 22
		goto a
	}
	oM = vR
	goto bd
bf:
	oN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dI+8))) = oN
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	*(*int32)(unsafe.Add(a, uint32(oN+4))) = dI
	it = 0
	vU = *(*int32)(unsafe.Add(a, uint32(l)))
	vV = *(*int32)(unsafe.Add(a, uint32(k)))
	oO = *(*int32)(unsafe.Add(a, uint32(vU+vV<<2-12)))
	iu = base.B2i32(oO != -1)
	if iu == it {
		goto fp
	}
	oT = f
	oU = it
	ix = oO
	oV = iu
fq:
	vZ = *(*int32)(unsafe.Add(a, uint32(oT+80)))
	fA = vZ - ix
	fB = oU
	iy = ix
	iz = oV
	goto bg
fp:
	oP = f
	iv = it
	oQ = iu
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(oP+16)))
	vW = base.B2i32(ch == 0)
	if ch == 0 {
		pv = ch
		j0 = i
		j1 = s
		j2 = t
		j3 = q
		j4 = c
		j5 = j
		j6 = f
		j7 = u
		j8 = iv
		j9 = vW
		ka = v
		dS = d
		kb = an
		kc = b5
		kd = oQ
		ke = e
		kf = g
		kg = h
		kh = ar
		ki = ae
		kj = aA
		kk = as
		kl = at
		km = au
		kn = k
		ko = l
		kp = n
		kq = av
		kr = aw
		ks = r
		kt = o
		ku = p
		goto cr
	}
	oR = iv + 1
	vX = *(*int32)(unsafe.Add(a, uint32(ch+88)))
	vY = *(*int32)(unsafe.Add(a, uint32(ch+92)))
	iw = *(*int32)(unsafe.Add(a, uint32(vX+vY<<2-12)))
	oS = base.B2i32(iw == -1)
	if iw == -1 {
		oP = ch
		iv = oR
		oQ = oS
		goto fr
	}
	oT = ch
	oU = oR
	ix = iw
	oV = oS
	goto fq
bh:
	m.StepsLeft = b - 1
	Fn3800(m, c, j, h, g, fA, fB)
	a = m.M
	b = m.StepsLeft
	v1 = m.G1
	if v1 == 1 {
		w = fA
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = fB
		G = iy
		H = d
		I = an
		J = b5
		K = iz
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = aA
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 23
		goto a
	}
	goto bi
bj:
	oW = 1
	v3 = *(*int32)(unsafe.Add(a, uint32(l)))
	v4 = *(*int32)(unsafe.Add(a, uint32(k)))
	oX = *(*int32)(unsafe.Add(a, uint32(v3+v4<<2-8)))
	iA = base.B2i32(oX != -1)
	if iA == 0 {
		goto fs
	}
	o3 = f
	iD = oW
	iE = oX
	o4 = iA
ft:
	if b5 != 0 {
		goto fu
	}
	iF = 2
fv:
	v8 = *(*int32)(unsafe.Add(a, uint32(o3+80)))
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = iD
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = (v8-iE)<<1 + 5
	fC = d + 224
	iG = iD
	iH = iE
	fD = iF
	fE = o4
	fF = aA + iF
	goto bk
fs:
	oY = f
	iB = oW
	oZ = iA
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(oY+16)))
	v5 = base.B2i32(ci == 0)
	if ci == 0 {
		pw = ci
		kv = i
		kw = s
		kx = t
		ky = q
		kz = c
		kA = j
		kB = f
		kC = u
		kD = iB
		kE = v5
		kF = v
		dT = d
		kG = an
		kH = b5
		kI = oZ
		kJ = e
		kK = g
		kL = h
		kM = ar
		kN = ae
		kO = aA
		kP = as
		kQ = at
		kR = au
		kS = k
		kT = l
		kU = n
		kV = av
		kW = aw
		kX = r
		kY = o
		kZ = p
		goto cx
	}
	o0 = 2
	o1 = iB + o0
	v6 = *(*int32)(unsafe.Add(a, uint32(ci+88)))
	v7 = *(*int32)(unsafe.Add(a, uint32(ci+92)))
	iC = *(*int32)(unsafe.Add(a, uint32(v6+v7<<(uint(o0)%32)-8)))
	o2 = base.B2i32(iC == -1)
	if iC == -1 {
		oY = ci
		iB = o1
		oZ = o2
		goto fw
	}
	o3 = ci
	iD = o1
	iE = iC
	o4 = o2
	goto ft
fu:
	iF = 1
	goto fv
bl:
	m.StepsLeft = b - 1
	wa = Fn3770(m, c, h, g, 32, 2, fC)
	a = m.M
	b = m.StepsLeft
	wb = m.G1
	if wb == 1 {
		w = fC
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = iG
		G = iH
		H = d
		I = an
		J = fD
		K = fE
		L = e
		N = g
		O = h
		P = ar
		Q = ae
		R = fF
		S = as
		T = at
		U = au
		V = k
		W = l
		X = n
		Y = av
		Z = aw
		aa = r
		ab = o
		ac = p
		ad = 24
		goto a
	}
	dJ = wa
	goto bm
bn:
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dJ+8))) = iI
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ
	o5 = iI + 4
	*(*int32)(unsafe.Add(a, uint32(o5))) = dJ
	aU = i
	aV = s
	aW = t
	aX = q
	aK = c
	aY = j
	aL = f
	aZ = u
	a0 = iI
	a1 = o5
	a2 = v
	aM = d
	aN = an
	a3 = fD
	a4 = fE
	a5 = e
	a6 = g
	a7 = h
	aO = ar
	a8 = ae
	aP = fF
	a9 = as
	ba = at
	bb = au
	bc = k
	bd = l
	be = n
	bf = av
	bg = aw
	aQ = r
	bh = o
	bi = p
	goto b
bp:
	m.StepsLeft = b - 1
	Fn3797(m, c, fG, j, 0, f)
	a = m.M
	b = m.StepsLeft
	we = m.G1
	if we == 1 {
		w = fG
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bU
		G = c7
		H = d
		I = c8
		J = aB
		K = aC
		L = e
		N = g
		O = h
		P = aD
		Q = ae
		R = aE
		S = aF
		T = aG
		U = aH
		V = k
		W = l
		X = n
		Y = aI
		Z = aJ
		aa = r
		ab = o
		ac = p
		ad = 25
		goto a
	}
	goto bq
br:
	o6 = 1
	fH = base.B2i32(c8&o6 == 0)
	al = ae + o6
	goto bs
bt:
	if fH != 0 {
		i1 = fH
		i2 = bU
		i3 = c7
		i4 = c8
		goto b4
	}
	wh = *(*int32)(unsafe.Add(a, uint32(r)))
	fI = base.B2i32(n != wh-1)
	goto bu
bv:
	if fI != 0 {
		pa = fI
		fK = c8
		goto bA
	}
	iJ = 1
	o7 = al<<(uint(iJ)%32) | iJ
	*(*int32)(unsafe.Add(a, uint32(d))) = o7
	iK = o7
	fJ = iJ
	goto bw
bx:
	o8 = 1
	m.StepsLeft = b - 1
	wk = Fn3770(m, c, h, g, 52, o8, d)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == o8 {
		w = iK
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bU
		G = c7
		H = d
		I = fJ
		J = aB
		K = aC
		L = e
		N = g
		O = h
		P = aD
		Q = al
		R = aE
		S = aF
		T = aG
		U = aH
		V = k
		W = l
		X = n
		Y = aI
		Z = aJ
		aa = r
		ab = o
		ac = p
		ad = 26
		goto a
	}
	dK = wk
	goto by
bz:
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dK+8))) = iL
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	o9 = iL + 4
	*(*int32)(unsafe.Add(a, uint32(o9))) = dK
	aU = i
	aV = s
	aW = t
	aX = q
	aK = c
	aY = j
	aL = f
	aZ = u
	a0 = iL
	a1 = o9
	a2 = v
	aM = d
	aN = fJ
	a3 = aB
	a4 = aC
	a5 = e
	a6 = g
	a7 = h
	aO = aD
	a8 = al
	aP = aE
	a9 = aF
	ba = aG
	bb = aH
	bc = k
	bd = l
	be = n
	bf = aI
	bg = aJ
	aQ = r
	bh = o
	bi = p
	goto b
bB:
	wo = *(*int32)(unsafe.Add(a, uint32(o)))
	wp = *(*int32)(unsafe.Add(a, uint32(c7+wo+4)))
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(wp))))
	c9 = pb
	fL = base.B2i32(pb == 57)
	goto bC
bD:
	if fL != 0 {
		po = c9
		iX = bU
		iY = fL
		pp = fK
		goto bY
	}
	da = base.B2i32(c9 == 140)
	goto bE
bF:
	if da != 0 {
		pi = c9
		iQ = bU
		iR = da
		pj = fK
		goto bO
	}
	pc = 1
	if c9 != 91 {
		aU = i
		aV = s
		aW = t
		aX = q
		aK = c
		aY = j
		aL = f
		aZ = u
		a0 = bU
		a1 = da
		a2 = v
		aM = d
		aN = pc
		a3 = aB
		a4 = aC
		a5 = e
		a6 = g
		a7 = h
		aO = aD
		a8 = al
		aP = aE
		a9 = aF
		ba = aG
		bb = aH
		bc = k
		bd = l
		be = n
		bf = aI
		bg = aJ
		aQ = r
		bh = o
		bi = p
		goto b
	}
	pd = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al<<(uint(pd)%32) | pd
	fM = d + 16
	dL = pc
	goto bG
bH:
	pe = 1
	m.StepsLeft = b - 1
	wt = Fn3770(m, c, h, g, 45, pe, fM)
	a = m.M
	b = m.StepsLeft
	wu = m.G1
	if wu == pe {
		w = fM
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = bU
		G = da
		H = d
		I = dL
		J = aB
		K = aC
		L = e
		N = g
		O = h
		P = aD
		Q = al
		R = aE
		S = aF
		T = aG
		U = aH
		V = k
		W = l
		X = n
		Y = aI
		Z = aJ
		aa = r
		ab = o
		ac = p
		ad = 27
		goto a
	}
	db = wt
	goto bI
bJ:
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(db+8))) = iM
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	pf = iM + 4
	*(*int32)(unsafe.Add(a, uint32(pf))) = db
	iN = iM
	iO = pf
	goto bK
bL:
	pg = 0
	m.StepsLeft = b - 1
	wx = Fn3767(m, c, h, g, 50, pg, pg)
	a = m.M
	b = m.StepsLeft
	wy = m.G1
	if wy == 1 {
		w = db
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = iN
		G = iO
		H = d
		I = dL
		J = aB
		K = aC
		L = e
		N = g
		O = h
		P = aD
		Q = al
		R = aE
		S = aF
		T = aG
		U = aH
		V = k
		W = l
		X = n
		Y = aI
		Z = aJ
		aa = r
		ab = o
		ac = p
		ad = 28
		goto a
	}
	dM = wx
	goto bM
bN:
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dM+8))) = iP
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	ph = iP + 4
	*(*int32)(unsafe.Add(a, uint32(ph))) = dM
	aU = i
	aV = s
	aW = t
	aX = q
	aK = c
	aY = j
	aL = f
	aZ = u
	a0 = iP
	a1 = ph
	a2 = v
	aM = d
	aN = dL
	a3 = aB
	a4 = aC
	a5 = e
	a6 = g
	a7 = h
	aO = aD
	a8 = al
	aP = aE
	a9 = aF
	ba = aG
	bb = aH
	bc = k
	bd = l
	be = n
	bf = aI
	bg = aJ
	aQ = r
	bh = o
	bi = p
	goto b
bP:
	iS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = al<<(uint(iS)%32) | iS
	fN = d + 32
	dN = iS
	goto bQ
bR:
	pk = 1
	m.StepsLeft = b - 1
	wC = Fn3770(m, c, h, g, 45, pk, fN)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == pk {
		w = fN
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = iQ
		G = iR
		H = d
		I = dN
		J = aB
		K = aC
		L = e
		N = g
		O = h
		P = aD
		Q = al
		R = aE
		S = aF
		T = aG
		U = aH
		V = k
		W = l
		X = n
		Y = aI
		Z = aJ
		aa = r
		ab = o
		ac = p
		ad = 29
		goto a
	}
	dc = wC
	goto bS
bT:
	iT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dc+8))) = iT
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	pl = iT + 4
	*(*int32)(unsafe.Add(a, uint32(pl))) = dc
	iU = iT
	iV = pl
	goto bU
bV:
	pm = 0
	m.StepsLeft = b - 1
	wG = Fn3767(m, c, h, g, 50, pm, pm)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		w = dc
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = iU
		G = iV
		H = d
		I = dN
		J = aB
		K = aC
		L = e
		N = g
		O = h
		P = aD
		Q = al
		R = aE
		S = aF
		T = aG
		U = aH
		V = k
		W = l
		X = n
		Y = aI
		Z = aJ
		aa = r
		ab = o
		ac = p
		ad = 30
		goto a
	}
	dO = wG
	goto bW
bX:
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dO+8))) = iW
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	pn = iW + 4
	*(*int32)(unsafe.Add(a, uint32(pn))) = dO
	aU = i
	aV = s
	aW = t
	aX = q
	aK = c
	aY = j
	aL = f
	aZ = u
	a0 = iW
	a1 = pn
	a2 = v
	aM = d
	aN = dN
	a3 = aB
	a4 = aC
	a5 = e
	a6 = g
	a7 = h
	aO = aD
	a8 = al
	aP = aE
	a9 = aF
	ba = aG
	bb = aH
	bc = k
	bd = l
	be = n
	bf = aI
	bg = aJ
	aQ = r
	bh = o
	bi = p
	goto b
bZ:
	iZ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al<<(uint(iZ)%32) | iZ
	fO = d + 48
	fP = iZ
	goto b0
b1:
	pq = 1
	m.StepsLeft = b - 1
	wL = Fn3770(m, c, h, g, 52, pq, fO)
	a = m.M
	b = m.StepsLeft
	wM = m.G1
	if wM == pq {
		w = fO
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = iX
		G = iY
		H = d
		I = fP
		J = aB
		K = aC
		L = e
		N = g
		O = h
		P = aD
		Q = al
		R = aE
		S = aF
		T = aG
		U = aH
		V = k
		W = l
		X = n
		Y = aI
		Z = aJ
		aa = r
		ab = o
		ac = p
		ad = 31
		goto a
	}
	dP = wL
	goto b2
b3:
	i0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dP+8))) = i0
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	pr = i0 + 4
	*(*int32)(unsafe.Add(a, uint32(pr))) = dP
	aU = i
	aV = s
	aW = t
	aX = q
	aK = c
	aY = j
	aL = f
	aZ = u
	a0 = i0
	a1 = pr
	a2 = v
	aM = d
	aN = fP
	a3 = aB
	a4 = aC
	a5 = e
	a6 = g
	a7 = h
	aO = aD
	a8 = al
	aP = aE
	a9 = aF
	ba = aG
	bb = aH
	bc = k
	bd = l
	be = n
	bf = aI
	bg = aJ
	aQ = r
	bh = o
	bi = p
	goto b
b5:
	g2 = i1
	ee = i
	ef = s
	eg = t
	eh = q
	ei = c
	ej = j
	ek = f
	el = u
	em = i2
	en = i3
	eo = v
	ep = d
	g3 = i4
	eq = aB
	er = aC
	es = e
	et = g
	eu = h
	ev = aD
	ew = al
	ex = aE + 1
	ey = aF
	ez = aG
	eA = aH
	eB = k
	eC = l
	eD = n
	eE = aI
	eF = aJ
	eG = r
	eH = o
	eI = p
	goto e
b7:
	m.StepsLeft = b - 1
	Fn3797(m, c, dQ, j, 0, f)
	a = m.M
	b = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		w = dQ
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = fQ
		G = fR
		H = d
		I = fS
		J = fT
		K = fU
		L = e
		N = g
		O = h
		P = fV
		Q = fW
		R = fX
		S = fY
		T = fZ
		U = f0
		V = k
		W = l
		X = n
		Y = f1
		Z = f2
		aa = r
		ab = o
		ac = p
		ad = 32
		goto a
	}
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = -2147483648
	f3 = d + 128
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn2365(m, 16784879, f3)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		w = f3
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = i5
		G = i6
		H = d
		I = i7
		J = i8
		K = i9
		L = e
		N = g
		O = h
		P = ja
		Q = jb
		R = jc
		S = jd
		T = je
		U = jf
		V = k
		W = l
		X = n
		Y = jg
		Z = jh
		aa = r
		ab = o
		ac = p
		ad = 33
		goto a
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = -2147483645
	f4 = d + 256
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn2365(m, 16784879, f4)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == 1 {
		w = f4
		x = i
		y = s
		z = t
		A = q
		B = c
		C = j
		D = f
		E = u
		F = ji
		G = jj
		H = d
		I = jk
		J = jl
		K = jm
		L = e
		N = g
		O = h
		P = jn
		Q = jo
		R = jp
		S = jq
		T = jr
		U = js
		V = k
		W = l
		X = n
		Y = jt
		Z = ju
		aa = r
		ab = o
		ac = p
		ad = 34
		goto a
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(dR)+176)) = -2147483648
	f5 = dR + 176
	goto cn
co:
	m.StepsLeft = b - 1
	Fn2365(m, 16784879, f5)
	a = m.M
	b = m.StepsLeft
	w2 = m.G1
	if w2 == 1 {
		w = f5
		x = jv
		y = jw
		z = jx
		A = jy
		B = jz
		C = jA
		D = jB
		E = jC
		F = jD
		G = jE
		H = dR
		I = jG
		J = jH
		K = jI
		L = jJ
		N = jK
		O = jL
		P = jM
		Q = jN
		R = jO
		S = jP
		T = jQ
		U = jR
		V = jS
		W = jT
		X = jU
		Y = jV
		Z = jW
		aa = jX
		ab = jY
		ac = jZ
		ad = 35
		goto a
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(dS)+192)) = -2147483647
	f6 = dS + 192
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn2365(m, 16784879, f6)
	a = m.M
	b = m.StepsLeft
	w6 = m.G1
	if w6 == 1 {
		w = f6
		x = j0
		y = j1
		z = j2
		A = j3
		B = j4
		C = j5
		D = j6
		E = j7
		F = j8
		G = j9
		H = dS
		I = kb
		J = kc
		K = kd
		L = ke
		N = kf
		O = kg
		P = kh
		Q = ki
		R = kj
		S = kk
		T = kl
		U = km
		V = kn
		W = ko
		X = kp
		Y = kq
		Z = kr
		aa = ks
		ab = kt
		ac = ku
		ad = 36
		goto a
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(dT)+208)) = -2147483646
	f7 = dT + 208
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn2365(m, 16784879, f7)
	a = m.M
	b = m.StepsLeft
	xa = m.G1
	if xa == 1 {
		w = f7
		x = kv
		y = kw
		z = kx
		A = ky
		B = kz
		C = kA
		D = kB
		E = kC
		F = kD
		G = kE
		H = dT
		I = kG
		J = kH
		K = kI
		L = kJ
		N = kK
		O = kL
		P = kM
		Q = kN
		R = kO
		S = kP
		T = kQ
		U = kR
		V = kS
		W = kT
		X = kU
		Y = kV
		Z = kW
		aa = kX
		ab = kY
		ac = kZ
		ad = 37
		goto a
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	f8 = k0
	goto cE
cF:
	py = xc
	goto cG
cH:
	xe = m.G1
	if xe == 0 {
		goto fx
	}
	ga = f8
	k1 = dU
	dW = de
	dX = dV
fy:
	xh = m.G1
	if base.B2i32(xh == 0)|base.B2i32(bF == 38) != 0 {
		goto fz
	}
	dY = ga
fA:
	xk = m.G1
	if xk == 0 {
		goto fB
	}
	pE = dY
	k3 = k1
	pF = dW
	pG = dX
fC:
	xl = m.G1
	if xl == 0 {
		goto fD
	}
	gc = pE
	gd = pF
	ge = pG
fE:
	xm = m.G1
	if base.B2i32(xm == 0)|base.B2i32(bF == 39) != 0 {
		goto fF
	}
	dZ = gc
fG:
	xp = m.G1
	if xp == 0 {
		goto fH
	}
	k5 = dZ
	k6 = k3
	k7 = gd
	pK = ge
	goto cI
fx:
	if bu == 0 {
		goto fI
	}
	pz = dU
fJ:
	pA = 1
	pB = 0
	xg = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(aT)+144)) = (pB - xg&pA) & 6
	ga = aT + 144
	k1 = pz
	dW = pA
	dX = pB
	goto fy
fI:
	f9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	xf = base.B2i32(uint32(f9) <= uint32(bq+1))
	if uint32(f9) <= uint32(bq+1) {
		pE = xf
		k3 = f9
		pF = de
		pG = dV
		goto fC
	}
	pz = f9
	goto fJ
fz:
	pC = 1
	m.StepsLeft = b - 1
	xi = Fn3770(m, bm, bo, bn, 53, pC, ga)
	a = m.M
	b = m.StepsLeft
	xj = m.G1
	if xj == pC {
		w = ga
		x = bA
		y = bu
		z = bB
		A = bl
		B = bm
		C = bC
		D = bD
		E = bE
		F = dd
		G = k1
		H = aT
		I = dW
		J = bG
		K = bH
		L = ax
		N = bn
		O = bo
		P = bI
		Q = dX
		R = bJ
		S = bK
		T = bL
		U = bM
		V = bN
		W = bO
		X = bq
		Y = bP
		Z = bQ
		aa = bv
		ab = bR
		ac = bS
		ad = 38
		goto a
	}
	dY = xi
	goto fA
fB:
	gb = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(dY+8))) = gb
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY
	*(*int32)(unsafe.Add(a, uint32(gb+4))) = dY
	k2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	pD = base.B2i32(k2&1 == 0)
	if k2&1 == 0 {
		aU = bA
		aV = bu
		aW = bB
		aX = bl
		aK = bm
		aY = bC
		aL = bD
		aZ = bE
		a0 = gb
		a1 = pD
		a2 = bF
		aM = aT
		aN = dW
		a3 = bG
		a4 = bH
		a5 = ax
		a6 = bn
		a7 = bo
		aO = bI
		a8 = dX
		aP = bJ
		a9 = bK
		ba = bL
		bb = bM
		bc = bN
		bd = bO
		be = bq
		bf = bP
		bg = bQ
		aQ = bv
		bh = bR
		bi = bS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = k2 & -2
	aU = bA
	aV = bu
	aW = bB
	aX = bl
	aK = bm
	aY = bC
	aL = bD
	aZ = bE
	a0 = gb
	a1 = pD
	a2 = bF
	aM = aT
	aN = dW
	a3 = bG
	a4 = bH
	a5 = ax
	a6 = bn
	a7 = bo
	aO = bI
	a8 = dX
	aP = bJ
	a9 = bK
	ba = bL
	bb = bM
	bc = bN
	bd = bO
	be = bq
	bf = bP
	bg = bQ
	aQ = bv
	bh = bR
	bi = bS
	goto b
fD:
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+160)) = pH
	gc = aT + 160
	gd = 1
	ge = pH
	goto fE
fF:
	pI = 1
	m.StepsLeft = b - 1
	xn = Fn3770(m, bm, bo, bn, 53, pI, gc)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == pI {
		w = gc
		x = bA
		y = bu
		z = bB
		A = bl
		B = bm
		C = bC
		D = bD
		E = bE
		F = dd
		G = k3
		H = aT
		I = gd
		J = bG
		K = bH
		L = ax
		N = bn
		O = bo
		P = bI
		Q = ge
		R = bJ
		S = bK
		T = bL
		U = bM
		V = bN
		W = bO
		X = bq
		Y = bP
		Z = bQ
		aa = bv
		ab = bR
		ac = bS
		ad = 39
		goto a
	}
	dZ = xn
	goto fG
fH:
	k4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(dZ+8))) = k4
	*(*int32)(unsafe.Add(a, uint32(ax))) = dZ
	pJ = k4 + 4
	*(*int32)(unsafe.Add(a, uint32(pJ))) = dZ
	aU = bA
	aV = bu
	aW = bB
	aX = bl
	aK = bm
	aY = bC
	aL = bD
	aZ = bE
	a0 = k4
	a1 = pJ
	a2 = bF
	aM = aT
	aN = gd
	a3 = bG
	a4 = bH
	a5 = ax
	a6 = bn
	a7 = bo
	aO = bI
	a8 = ge
	aP = bJ
	a9 = bK
	ba = bL
	bb = bM
	bc = bN
	bd = bO
	be = bq
	bf = bP
	bg = bQ
	aQ = bv
	bh = bR
	bi = bS
	goto b
cJ:
	gf = pK
	goto cK
cL:
	pL = 0
	m.StepsLeft = b - 1
	xs = Fn3767(m, bm, bo, bn, 51, pL, pL)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		w = k5
		x = bA
		y = bu
		z = bB
		A = bl
		B = bm
		C = bC
		D = bD
		E = bE
		F = dd
		G = k6
		H = aT
		I = k7
		J = bG
		K = bH
		L = ax
		N = bn
		O = bo
		P = bI
		Q = gf
		R = bJ
		S = bK
		T = bL
		U = bM
		V = bN
		W = bO
		X = bq
		Y = bP
		Z = bQ
		aa = bv
		ab = bR
		ac = bS
		ad = 40
		goto a
	}
	d0 = xs
	goto cM
cN:
	k8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d0+8))) = k8
	*(*int32)(unsafe.Add(a, uint32(ax))) = d0
	pM = k8 + 4
	*(*int32)(unsafe.Add(a, uint32(pM))) = d0
	aU = bA
	aV = bu
	aW = bB
	aX = bl
	aK = bm
	aY = bC
	aL = bD
	aZ = bE
	a0 = k8
	a1 = pM
	a2 = bF
	aM = aT
	aN = 1
	a3 = bG
	a4 = bH
	a5 = ax
	a6 = bn
	a7 = bo
	aO = bI
	a8 = gf
	aP = bJ
	a9 = bK
	ba = bL
	bb = bM
	bc = bN
	bd = bO
	be = bq
	bf = bP
	bg = bQ
	aQ = bv
	bh = bR
	bi = bS
	goto b
cP:
	xw = base.B2i32(uint32(cj) <= 65535)
	if uint32(cj) <= 65535 {
		b7 = gg
		bX = gh
		cl = gi
		b8 = gj
		cm = gk
		bY = d1
		b9 = gl
		bZ = gm
		cn = d2
		gO = k9
		co = cj
		cp = gn
		cq = ck
		d5 = xw
		d6 = gp
		d7 = gq
		cr = gr
		cs = gs
		ct = gt
		d8 = gu
		cu = gv
		cv = gw
		b0 = gx
		d9 = gy
		cw = gz
		cx = gA
		cy = gB
		cz = gC
		ea = gD
		bw = gE
		cA = gF
		cB = gG
		cC = gH
		goto m
	}
	xx = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ck)+116)) = 65535
	*(*int32)(unsafe.Add(a, uint32(ck)+112)) = cj
	gI = xx
	gJ = ck + 112
	goto cQ
cR:
	df = 0
	xz = m.G1
	if xz == 2 {
		goto fK
	}
	d3 = d1
	gK = gI
	la = 16939149
	d4 = gJ
	pO = df
	pP = df
	pQ = df
	pR = df
	pS = df
fL:
	xN = m.G1
	if xN == 2 {
		goto fM
	}
	gL = df
fN:
	xU = m.G1
	if xU == 0 {
		goto fO
	}
	ld = pO
	le = pP
	gM = pQ
	lf = pR
	lg = pS
fP:
	xY = m.G1
	pV = 0
	if base.B2i32(xY == pV)|base.B2i32(gL == pV) != 0 {
		goto fQ
	}
	b6 = d4
fR:
	x1 = m.G1
	if x1 == 0 {
		goto fS
	}
	gN = gK
fT:
	x3 = m.G1
	if x3 == 0 {
		goto fU
	}
fV:
	x4 = m.G1
	if base.B2i32(x4 == 0)|base.B2i32(gL == 1) != 0 {
		goto fW
	}
f:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(gL == 2) != 0 {
		goto fX
	}
fY:
	x8 = m.G1
	if x8 == 0 {
		goto g
	}
fZ:
	x9 = m.G1
	if x9 == 0 {
		goto f0
	}
g:
	yb = m.G1
	if yb == 0 {
		goto f1
	}
v:
	yl = m.G1
	if yl == 1 {
		w = gg
		x = gh
		y = gi
		z = gj
		A = gk
		B = d1
		C = gl
		D = gm
		E = d2
		F = gI
		G = cj
		H = ck
		I = gJ
		J = gp
		K = gq
		L = gr
		N = gs
		O = gt
		P = gu
		Q = gv
		R = gw
		S = gx
		T = gy
		U = gz
		V = gA
		W = gB
		X = gC
		Y = gD
		Z = gE
		aa = gF
		ab = gG
		ac = gH
		ad = 41
		goto a
	}
	goto cS
fK:
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - 36
	xD = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(xD)))
	xE = *(*int32)(unsafe.Add(a, uint32(bV)))
	xF = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	xG = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	xH = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	xI = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	xJ = *(*int32)(unsafe.Add(a, uint32(bV)+24))
	xK = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	xL = *(*int32)(unsafe.Add(a, uint32(bV)+32))
	xM = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	d3 = xE
	gK = xM
	la = xF
	d4 = xG
	pO = xH
	pP = xI
	pQ = xJ
	pR = xK
	pS = xL
	goto fL
h:
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = lj
	ye = m.G2
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = yg + 4
	yh = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = d3
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = lh
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = la
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = li
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = ld
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = le
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = gM
	*(*int32)(unsafe.Add(a, uint32(bW)+28)) = lf
	*(*int32)(unsafe.Add(a, uint32(bW)+32)) = lg
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk + 36
	goto v
fM:
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ - 4
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	gL = xT
	goto fN
fO:
	xV = m.G0
	lb = xV - 16
	m.G0 = lb
	pT = d3 + 8
	xW = *(*int32)(unsafe.Add(a, uint32(pT)))
	lc = *(*int32)(unsafe.Add(a, uint32(xW)))
	m.StepsLeft = b - 1
	xX = Fn4020(m, d3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(lb)+12)) = d4
	if lc != 6 {
		goto f2
	}
	pU = 0
f3:
	ld = lc
	le = lb
	gM = pT
	lf = pU
	lg = xX
	goto fP
f2:
	pU = lc
	goto f3
fQ:
	pW = 0
	m.StepsLeft = b - 1
	xZ = Fn2344(m, lf, lg, gK, -1, pW, la, d4)
	a = m.M
	b = m.StepsLeft
	x0 = m.G1
	if x0 == 1 {
		lh = gK
		li = d4
		lj = pW
		goto h
	}
	b6 = xZ
	goto fR
fS:
	switch ld {
	case 0:
		goto fZ
	default:
		goto g
	case 2:
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = b6
	gN = base.B2i32(b6 == 0)
	goto fT
fU:
	if gN != 0 {
		goto f
	}
	if b6&3 != 0 {
		goto f
	}
	goto fV
fW:
	m.StepsLeft = b - 1
	Fn2819(m, d3, b6)
	a = m.M
	b = m.StepsLeft
	pX = 1
	x5 = m.G1
	if x5 == pX {
		lh = gN
		li = b6
		lj = pX
		goto h
	}
	goto f
fX:
	m.StepsLeft = b - 1
	Fn2513(m, b6)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		lh = gN
		li = b6
		lj = 2
		goto h
	}
	goto fY
f0:
	ya = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = 6
	goto g
f1:
	m.G0 = le + 16
	goto v
cT:
	pY = 8
	eb = 0
	yn = m.G1
	if yn == 2 {
		goto f4
	}
	cD = 4
	pZ = eb
	p0 = eb
	lk = eb
f5:
	yw = m.G1
	if yw == 2 {
		goto f6
	}
	gQ = eb
f7:
	yD = m.G1
	if yD == 0 {
		goto f8
	}
	ll = pZ
	ca = p0
	p2 = eb
	qB = 0
f9:
	yG = m.G1
	if yG == 0 {
		goto ga
	}
	lo = lk
gb:
	yI = m.G1
	p4 = 0
	if base.B2i32(yI == p4)|base.B2i32(gQ == p4) != 0 {
		goto gc
	}
gd:
	yK = m.G1
	if yK == 0 {
		goto ge
	}
	gR = lo
gf:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(gQ == 1) != 0 {
		goto gg
	}
	lp = cD
gh:
	yO = m.G1
	if yO == 0 {
		goto gi
	}
	p6 = lp
	p7 = gR
gj:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(gQ == 2) != 0 {
		goto gk
	}
gl:
	yR = m.G1
	if yR == 0 {
		goto gm
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	y1 = m.G1
	if y1 == 1 {
		w = b7
		x = bX
		y = cl
		z = b8
		A = cm
		B = bY
		C = b9
		D = bZ
		E = cn
		F = gO
		G = co
		H = cq
		I = d5
		J = d6
		K = d7
		L = cr
		N = cs
		O = ct
		P = d8
		Q = cu
		R = cv
		S = b0
		T = d9
		U = cw
		V = cx
		W = cy
		X = cz
		Y = ea
		Z = bw
		aa = cA
		ab = cB
		ac = cC
		ad = 42
		goto a
	}
	cE = p8
	goto cU
f4:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 16
	yr = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(gP)))
	yt = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	yu = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	yv = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	cD = ys
	pZ = yv
	p0 = yt
	lk = yu
	goto f5
i:
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = ls
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 4
	yX = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = lq
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(gS)+8)) = lr
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = ll
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 + 16
	p8 = 0
	goto w
f6:
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz - 4
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	gQ = yC
	goto f7
f8:
	yE = m.G0
	p1 = yE - 16
	m.G0 = p1
	qA = base.I64_extend_i32_u(co) * base.I64_extend_i32_u(cD)
	yF = *(*int32)(unsafe.Add(a, _consts[23]))
	ll = yF
	ca = p1
	p2 = base.I32_wrap_i64(int64(uint64(qA) >> 32))
	qB = qA
	goto f9
ga:
	if p2 == 0 {
		goto gn
	}
	ln = lk
gp:
	m.StepsLeft = b - 1
	yH = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if yH != 0 {
		p6 = cD
		p7 = ln
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = pY
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(ca))) = co
	lo = ln
	goto gb
gn:
	p3 = base.I32_wrap_i64(qB)
	lm = p3 + pY
	if uint32(p3) <= uint32(lm) {
		gR = lm
		goto gf
	}
	ln = lm
	goto gp
gc:
	m.StepsLeft = b - 1
	Fn2803(m, ll, 16783228, ca)
	a = m.M
	b = m.StepsLeft
	yJ = m.G1
	if yJ == 1 {
		lq = cD
		lr = lo
		ls = 0
		goto i
	}
	goto gd
ge:
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	m.StepsLeft = b - 1
	yM = Fn2944(m, gR)
	a = m.M
	b = m.StepsLeft
	p5 = 1
	yN = m.G1
	if yN == p5 {
		lq = cD
		lr = gR
		ls = p5
		goto i
	}
	lp = yM
	goto gh
gi:
	m.G0 = ca + 16
	p8 = lp
	goto w
gk:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	yQ = m.G1
	if yQ == 1 {
		lq = p6
		lr = p7
		ls = 2
		goto i
	}
	goto gl
gm:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(cE))) = co
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(cE+4))) = lt
	y3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = y3 | 32
	*(*int32)(unsafe.Add(a, uint32(b8))) = cE
	p9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	y4 = base.B2i32(p9 == lt)
	if p9 == lt {
		g2 = b7
		ee = bX
		ef = cl
		eg = b8
		eh = cm
		ei = bY
		ej = b9
		ek = bZ
		el = cn
		em = cE
		en = y4
		eo = cp
		ep = cq
		g3 = d5
		eq = d6
		er = d7
		es = cr
		et = cs
		eu = ct
		ev = d8
		ew = cu
		ex = cv
		ey = b0
		ez = d9
		eA = cw
		eB = cx
		eC = cy
		eD = cz
		eE = ea
		eF = bw
		eG = cA
		eH = cB
		eI = cC
		goto e
	}
	lu = 0
	qa = lu
	qb = lu
	qc = lu
	ec = cE + 8
	goto cW
cY:
	y6 = *(*int32)(unsafe.Add(a, uint32(b7+20)))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6+dg)))
	qf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if qf&8192 != 0 {
		goto gq
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(bw+20)))
	y9 = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	qg = y8
	gT = y9
gr:
	lx = 2
	if gT == 0 {
		gU = lx
		goto j
	}
	if b1 < 0 {
		goto gs
	}
	if gT <= b1 {
		gU = lx
		goto j
	}
	qi = b1
gt:
	za = *(*int32)(unsafe.Add(a, uint32(qg+qi<<2)))
	gU = za
j:
	ed = y7
	cF = base.B2i32(gU != 6)
	goto cZ
gq:
	qg = bw + 12
	gT = int32(uint32(qf)>>15) & 127
	goto gr
gs:
	qh = gT + b1
	if 0 <= qh {
		qi = qh
		goto gt
	}
	gU = lx
	goto j
c0:
	if cF != 0 {
		gX = dh
		gY = lv
		gZ = lw
		goto c6
	}
	zc = *(*int32)(unsafe.Add(a, uint32(ed+16)))
	gV = ec + dh<<2
	gW = zc
	goto c1
c2:
	m.StepsLeft = b - 1
	ze = Fn3822(m, bY, gW, bZ)
	a = m.M
	b = m.StepsLeft
	zf = m.G1
	if zf == 1 {
		w = b7
		x = bX
		y = cl
		z = b8
		A = cm
		B = bY
		C = b9
		D = bZ
		E = cn
		F = dg
		G = b1
		H = cq
		I = ed
		J = cF
		K = dh
		L = cr
		N = cs
		O = ct
		P = gV
		Q = cu
		R = cv
		S = b0
		T = gW
		U = cw
		V = cx
		W = cy
		X = cz
		Y = ec
		Z = bw
		aa = cA
		ab = cB
		ac = cC
		ad = 43
		goto a
	}
	ly = ze
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(gV))) = ly
	qj = dh + 1
	goto c5
c7:
	zi = *(*int32)(unsafe.Add(a, uint32(ed+20)))
	g0 = zi
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn3797(m, bY, g0, b9, cF, bZ)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == 1 {
		w = b7
		x = bX
		y = cl
		z = b8
		A = cm
		B = bY
		C = b9
		D = bZ
		E = cn
		F = dg
		G = b1
		H = cq
		I = g0
		J = cF
		K = gX
		L = cr
		N = cs
		O = ct
		P = gY
		Q = cu
		R = cv
		S = b0
		T = gZ
		U = cw
		V = cx
		W = cy
		X = cz
		Y = ec
		Z = bw
		aa = cA
		ab = cB
		ac = cC
		ad = 44
		goto a
	}
	goto da
db:
	qk = dg + 4
	g1 = b1 + 1
	ql = *(*int32)(unsafe.Add(a, uint32(b0)))
	qm = base.B2i32(uint32(g1) < uint32(ql))
	if uint32(g1) < uint32(ql) {
		dg = qk
		b1 = g1
		qd = qm
		qe = cF
		dh = gX
		lv = gY
		lw = gZ
		goto cX
	}
	qn = qk
	qo = g1
	qp = qm
	goto dc
dd:
	qq = gY
	goto de
df:
	aU = ee
	aV = ef
	aW = eg
	aX = eh
	aK = ei
	aY = ej
	aL = ek
	aZ = el
	a0 = em
	a1 = en
	a2 = eo
	aM = ep
	aN = 0
	a3 = eq
	a4 = er
	a5 = es
	a6 = et
	a7 = eu
	aO = ev
	a8 = ew
	aP = ex
	a9 = ey
	ba = ez
	bb = eA
	bc = eB
	bd = eC
	be = eD
	bf = eE
	bg = eF
	aQ = eG
	bh = eH
	bi = eI
	goto b
dg:
	lA = lz
	goto dh
di:
	qr = 1
	m.StepsLeft = b - 1
	Fn3823(m, eJ, g4, eM, 0, 10, qr, eK, eL)
	a = m.M
	b = m.StepsLeft
	zq = m.G1
	if zq == qr {
		w = g4
		x = g5
		y = g6
		z = g7
		A = g8
		B = eJ
		C = eK
		D = eL
		E = g9
		F = ha
		G = hb
		H = hd
		I = he
		J = hf
		K = hg
		L = hh
		N = hi
		O = hj
		P = lA
		Q = hk
		R = hl
		S = eM
		T = hm
		U = hn
		V = ho
		W = hp
		X = hq
		Y = hr
		Z = hs
		aa = ht
		ab = hu
		ac = hv
		ad = 45
		goto a
	}
	goto dj
dk:
	lB = be + 1
	qs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	zs = base.B2i32(uint32(lB) < uint32(qs))
	if uint32(lB) < uint32(qs) {
		mE = zs
		i = aU
		s = aV
		t = aW
		q = aX
		c = aK
		j = aY
		f = aL
		u = aZ
		mF = a0
		mG = a1
		v = a2
		d = aM
		am = aN
		mH = a3
		ao = a4
		e = a5
		g = a6
		h = a7
		bx = aO
		ae = a8
		ai = aP
		dk = a9
		ap = ba
		aq = bb
		k = bc
		l = bd
		n = lB
		aR = bf
		ay = bg
		r = aQ
		o = bh
		p = bi
		goto H
	}
	goto dl
dn:
	qw = 1
	lD = eO + qw
	if qv&qw != 0 {
		goto gu
	}
	if lC&1 == 0 {
		di = eO
		dj = eN
		goto c
	}
	qx = eO
	qy = lD
	goto do
gu:
	if lC&1 == 0 {
		di = lD
		dj = eN
		goto c
	}
	lE = lD
	lF = eO + 2
	lG = eN
	goto o
dp:
	qz = lE
	goto dq
dr:
	m.G0 = dj + 272
	m.StepsLeft = b
	return di
}
func Fn4841(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, rE, rF, rG, rH, rI, ap, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, F int32
	var b8, b9, kR, bi, bj, bk, bl, bm, kS, ar, O, ca, ad, Y, W, Q int32
	var R, aj, ah, af, ae, T, P, r7, r8, r9, sa, sb, sc, sd, e, se int32
	var sf, kT, bO, ay, sg, sh, kU, kV, f9, dt, du, si, cb, kW, ga, gb int32
	var gc, sj, kX, sk, sl, gd, kY, sm, ge, sn, kZ, k0, cc, dv, so, k1 int32
	var gf, sp, k2, k3, dw, an, Z, sq, dx, sr, ss, st, su, sv, cd, sw int32
	var sx, sy, sz, sA, gg, dy, k4, gh, k5, sB, sC, sD, sE, sF, sG, sH int32
	var gi, sI, k6, gj, gk, gl, sJ, k7, sK, sL, bP, sM, k8, sN, sO, k9 int32
	var gm, sP, la, sQ, sR, lb, lc, ld, sS, sT, sU, sV, sW, sX, ce, sY int32
	var sZ, s0, le, lf, s1, c, s2, lg, s3, a5, s4, s5, dz, lh, s6, gn int32
	var s7, s8, gp, li, gq, s9, a6, lj, ta, tb, dA, lk, gr, aP, a7, gs int32
	var cf, X, tc, a8, td, ll, lm, ln, te, dB, dC, bn, gt, tf, gu, tg int32
	var th, ti, tj, tk, gv, tl, tm, tn, dD, dE, cg, to, tp, tq, tr, ts int32
	var tt, tu, a9, tv, lo, gw, tw, tx, dF, ty, tz, lp, tA, az, tB, tC int32
	var ch, tD, lq, tE, tF, tG, lr, bQ, tH, tI, gx, tJ, ls, lt, dG, tK int32
	var tL, tM, dH, tN, ci, gy, tO, tP, tQ, cj, tR, tS, gz, tT, tU, tV int32
	var gA, tW, lu, lv, lw, tX, tY, tZ, lx, dI, t0, bo, bp, bq, br, t1 int32
	var t2, t3, t4, t5, t6, gB, t7, t8, t9, ly, ua, dJ, ub, uc, ud, ck int32
	var ue, lz, lA, dK, dL, dM, uf, lB, ug, uh, ui, uj, uk, dN, ul, um int32
	var un, uo, gC, gD, cl, lC, up, uq, ur, us, ut, uu, uv, lD, uw, ux int32
	var gE, gF, uy, lE, uz, uA, lF, uB, uC, uD, uE, uF, uG, uH, dO, uI int32
	var uJ, uK, lG, uL, gG, uM, cm, gH, aD, cn, uN, uO, aG, uP, lH, uQ int32
	var aE, gI, uR, gJ, uS, uT, uU, uV, uW, gK, uX, uY, uZ, dP, dQ, co int32
	var u0, u1, u2, u3, u4, u5, u6, ba, u7, lI, gL, u8, u9, dR, va, vb int32
	var lJ, vc, aA, vd, ve, cp, vf, lK, vg, vh, vi, lL, bR, vj, vk, gM int32
	var vl, lM, lN, dS, vm, vn, vo, dT, vp, cq, gN, vq, vr, vs, cr, vt int32
	var vu, gO, vv, vw, vx, gP, vy, lO, lP, lQ, vz, vA, vB, lR, dU, vC int32
	var bs, bt, bu, bv, vD, vE, vF, vG, vH, vI, gQ, vJ, vK, vL, lS, vM int32
	var dV, vN, vO, vP, lT, vQ, lU, lV, gR, bw, vR, lW, vS, vT, gS, vU int32
	var gT, vV, vW, vX, vY, vZ, gU, v0, v1, v2, dW, dX, cs, v3, v4, v5 int32
	var v6, v7, v8, v9, bb, wa, lX, gV, wb, wc, dY, wd, we, lY, wf, aB int32
	var wg, wh, ct, wi, lZ, wj, wk, wl, l1, bS, wm, wn, gW, wo, l2, l3 int32
	var dZ, wp, wq, wr, d0, ws, cu, gX, wt, wu, wv, cv, ww, wx, gY, wy int32
	var wz, wA, gZ, wB, l4, l5, l6, wC, wD, wE, l7, d1, wF, bx, by, bz int32
	var bA, wG, wH, wI, wJ, wK, wL, g0, wM, wN, wO, l8, wP, d2, wQ, wR int32
	var wS, g1, wT, l9, wU, wV, g2, wW, ma, aL, mb, wX, bB, wY, wZ, cw int32
	var mc, cx, d3, d4, w0, bT, w1, d5, md, me, g3, g4, mf, mg, aQ, d6 int32
	var mh, bU, g5, w2, d7, w3, g6, g7, mi, mj, g8, bV, w4, g9, w5, w6 int32
	var w7, w8, w9, mk, xa, xb, ml, mm, xc, xd, xe, xf, xg, xh, xi, mn int32
	var xj, xk, mo, xl, d8, d9, xm, xn, mp, ea, xo, mq, xp, xq, mr, ha int32
	var xr, xs, xt, xu, xv, xw, xx, ms, xy, xz, xA, mt, xB, aR, xC, xD int32
	var mu, xE, mv, eb, bW, xF, ec, xG, xH, cy, ed, cz, xI, xJ, xK, ee int32
	var xL, mw, xM, mx, my, ef, eg, bX, eh, mz, xN, mA, bY, hb, cA, bZ int32
	var ei, xO, bc, xP, mB, ej, mC, mD, mE, mF, aM, aS, b0, bC, aT, xQ int32
	var hc, xR, xS, xT, xU, xV, hd, xW, xX, xY, ek, el, cB, xZ, x0, x1 int32
	var x2, x3, x4, x5, bd, x6, mG, he, x7, x8, em, x9, ya, mH, yb, aC int32
	var yc, yd, cC, ye, mI, yf, yg, yh, mJ, b1, yi, yj, hf, yk, mK, mL int32
	var en, yl, ym, yn, eo, yo, cD, hg, yp, yq, yr, cE, ys, yt, hh, yu int32
	var yv, yw, hi, yx, mM, mN, mO, yy, yz, yA, mP, ep, yB, bD, bE, bF int32
	var bG, yC, yD, yE, yF, yG, yH, hj, yI, yJ, yK, mQ, yL, eq, yM, yN int32
	var yO, er, yP, mR, mS, hk, es, hl, yQ, mT, yR, yS, yT, yU, yV, et int32
	var yW, yX, yY, yZ, hm, hn, cF, mU, y0, y1, y2, y3, y4, y5, y6, mV int32
	var y7, y8, ho, hp, y9, mW, za, zb, mX, zc, zd, ze, zf, zg, zh, zi int32
	var eu, zj, zk, zl, mY, zm, mZ, bH, bI, as, at, aH, au, zn, m0, zo int32
	var zp, zq, zr, zs, hq, zt, zu, zv, hr, cG, hs, zw, zx, zy, zz, zA int32
	var zB, zC, ht, zD, zE, ev, zF, m1, m2, zG, zH, ew, zI, zJ, hu, zK int32
	var zL, m3, zM, m4, zN, m5, m6, m7, zO, zP, zQ, zR, zS, zT, hv, zU int32
	var zV, zW, m8, zX, hw, zY, m9, na, zZ, hx, ex, z0, hy, cH, z1, hz int32
	var nb, z2, z3, hA, nc, z4, z5, hB, nd, z6, z7, ne, ey, z8, hC, nf int32
	var ez, eA, z9, hD, Aa, Ab, Ac, Ad, Ae, hE, Af, Ag, Ah, hF, aU, ng int32
	var Ai, Aj, Ak, Al, Am, An, Ao, hG, Ap, Aq, hH, nh, eB, Ar, As, At int32
	var ni, Au, Av, hI, Aw, eC, Ax, Ay, nj, Az, nk, AA, nl, nm, AB, AC int32
	var AD, AE, AF, AG, hJ, AH, AI, AJ, nn, AK, no, AL, AM, np, nq, be int32
	var ax, eD, AN, eE, AO, hK, cI, AP, hL, nr, AQ, AR, hM, ns, AS, AT int32
	var hN, nt, AU, AV, nu, eF, AW, hO, nv, eG, AX, nw, AY, AZ, A0, A1 int32
	var A2, eH, A3, A4, A5, A6, hP, hQ, cJ, nx, A7, A8, A9, Ba, Bb, Bc int32
	var Bd, ny, Be, Bf, hR, hS, Bg, nz, Bh, Bi, nA, Bj, Bk, Bl, Bm, Bn int32
	var Bo, Bp, eI, Bq, Br, Bs, nB, Bt, nC, nD, Bu, Bv, cK, Bw, nE, Bx int32
	var By, Bz, nF, eJ, BA, BB, BC, E, BD, BE, cL, BF, nG, BG, BH, BI int32
	var hT, BJ, cM, BK, nH, nI, nJ, BL, nK, nL, BM, cN, hU, G, BN, nM int32
	var BO, BP, BQ, hV, BR, cO, BS, nN, nO, nP, BT, nQ, nR, BU, cP, hW int32
	var H, BV, nS, BW, BX, BY, hX, BZ, cQ, B0, nT, nU, nV, B1, nW, nX int32
	var B2, cR, hY, I, B3, nY, B4, B5, B6, hZ, B7, cS, B8, nZ, n0, n1 int32
	var B9, n2, n3, Ca, cT, h0, K, Cb, n4, Cc, Cd, Ce, h1, Cf, cU, Cg int32
	var n5, n6, n7, Ch, n8, n9, Ci, cV, h2, J, Cj, oa, Ck, Cl, Cm, h3 int32
	var Cn, cW, Co, ob, oc, od, Cp, oe, of, Cq, cX, h4, L, Cr, og, Cs int32
	var Ct, Cu, h5, Cv, cY, Cw, oh, oi, oj, Cx, ok, ol, Cy, cZ, h6, N int32
	var Cz, om, CA, CB, CC, h7, CD, c0, CE, on, oo, op, CF, oq, or, CG int32
	var c1, h8, U, CH, os, CI, CJ, CK, h9, CL, b2, CM, ot, ou, ov, ow int32
	var CN, ox, oy, ia, aF, V, CO, oz, CP, CQ, oA, CR, oB, CS, CT, oC int32
	var ib, CU, oD, CV, oE, CW, oF, b3, eK, CX, CY, CZ, oG, ic, C0, oH int32
	var C1, oI, C2, oJ, eL, C3, C4, C5, oK, id, C6, oL, C7, oM, C8, oN int32
	var ie, oO, C9, oP, aI, aJ, aK, oQ, oR, oS, oT, S, aa, ab, ac, bf int32
	var aN, oU, c2, eM, oV, bg, aV, Da, oW, ig, aO, Db, oX, Dc, Dd, oY int32
	var oZ, o0, eN, bh, De, o1, Df, Dg, o2, Dh, Di, eO, Dj, o3, o4, o5 int32
	var o6, ih, bJ, bK, Dk, c3, Dl, o7, ii, ij, ik, Dm, Dn, Do, o8, il int32
	var Dp, Dq, im, Dr, Ds, eP, c4, Dt, Du, Dv, bL, Dw, eQ, Dx, o9, Dy int32
	var pa, Dz, pb, in, io, ip, DA, pc, DB, DC, DD, DE, DF, eR, DG, DH int32
	var DI, DJ, iq, ir, c5, pd, DK, DL, DM, DN, DO, DP, DQ, pe, DR, DS int32
	var is, it, DT, pf, DU, DV, pg, DW, DX, DY, DZ, D0, D1, D2, eS, D3 int32
	var D4, D5, ph, D6, pi, iu, iv, D7, pj, D8, D9, pk, Ea, eT, iw, ix int32
	var iy, iz, Eb, Ec, Ed, ak, ag, eU, ai, iA, al, Ee, eV, pl, iB, pm int32
	var Ef, iC, pn, po, iD, Eg, eW, iE, iF, iG, bM, d, am, Eh, eX, Ei int32
	var c6, Ej, iH, Ek, El, pp, eY, Em, iI, pq, En, Eo, iJ, pr, Ep, Eq int32
	var iK, ps, Er, Es, pt, eZ, Et, iL, iM, e0, Eu, iN, Ev, Ew, Ex, Ey int32
	var Ez, iO, EA, EB, EC, iP, aW, pu, ED, EE, EF, EG, EH, EI, EJ, iQ int32
	var EK, EL, iR, pv, e1, EM, EN, EO, pw, EP, EQ, iS, ER, e2, ES, ET int32
	var px, EU, py, EV, pz, pA, EW, EX, EY, EZ, E0, E1, iT, E2, E3, E4 int32
	var pB, E5, iU, E6, iV, E7, pC, E8, E9, Fa, Fb, Fc, iW, Fd, Fe, Ff int32
	var iX, c7, iY, Fg, Fh, Fi, Fj, Fk, Fl, Fm, iZ, Fn, Fo, e3, Fp, pD int32
	var pE, Fq, Fr, e4, Fs, Ft, i0, Fu, Fv, pF, Fw, pG, Fx, pH, pI, pJ int32
	var Fy, Fz, FA, FB, FC, FD, i1, FE, FF, FG, pK, FH, i2, FI, e5, FJ int32
	var aX, FK, e6, FL, c8, FM, i3, FN, FO, pL, e7, FP, i4, pM, FQ, FR int32
	var i5, pN, FS, FT, i6, pO, FU, FV, pP, e8, FW, i7, i8, e9, FX, i9 int32
	var FY, FZ, F0, F1, F2, ja, F3, F4, F5, jb, aY, pQ, F6, F7, F8, F9 int32
	var Ga, Gb, Gc, jc, Gd, Ge, jd, pR, fa, Gf, Gg, Gh, pS, Gi, Gj, je int32
	var Gk, fb, Gl, Gm, pT, Gn, pU, Go, pV, pW, Gp, Gq, Gr, Gs, Gt, Gu int32
	var jf, Gv, Gw, Gx, pX, Gy, jg, Gz, GA, GB, jh, GC, ji, GD, pY, GE int32
	var GF, GG, GH, GI, jj, GJ, GK, GL, jk, c9, jl, GM, GN, GO, GP, GQ int32
	var GR, GS, jm, GT, GU, fc, GV, pZ, p0, GW, GX, fd, GY, GZ, jn, G3 int32
	var G4, p1, G5, p2, G6, p3, p4, p5, G7, G8, G9, Ha, Hb, Hc, jo, Hd int32
	var He, Hf, p6, Hg, jp, Hh, Hi, Hj, jq, Hk, fe, Hl, b4, Hm, ff, Hn int32
	var da, Ho, jr, Hp, Hq, p7, fg, Hr, js, p8, Hs, Ht, jt, p9, Hu, Hv int32
	var ju, qa, Hw, Hx, qb, fh, Hy, jv, jw, fi, Hz, jx, HA, HB, HC, HD int32
	var HE, jy, HF, HG, HH, jz, aZ, qc, HI, HJ, HK, HL, HM, HN, HO, jA int32
	var HP, HQ, jB, qd, fj, HR, HS, HT, qe, HU, HV, jC, HW, fk, HX, HY int32
	var qf, HZ, qg, H0, qh, qi, H1, H2, H3, H4, H5, H6, jD, H7, H8, H9 int32
	var qj, Ia, qk, jE, Ib, ql, Ic, Id, jF, Ie, fl, If, b5, Ig, fm, Ih int32
	var db, Ii, jG, Ij, Ik, qm, fn, Il, jH, qn, Im, In, jI, qo, Io, Ip int32
	var jJ, qp, Iq, Ir, qq, fo, Is, jK, jL, fp, It, jM, Iu, Iv, Iw, Ix int32
	var Iy, jN, Iz, IA, IB, jO, a0, qr, IC, ID, IE, IF, IG, IH, II, jP int32
	var IJ, IK, jQ, qs, fq, IL, IM, IN, qt, IO, IP, jR, IQ, fr, IR, IS int32
	var qu, IT, qv, IU, qw, qx, IV, IW, IX, IY, IZ, I0, jS, I1, I2, I3 int32
	var qy, I4, qz, jT, I5, I6, I7, jU, I8, dc, I9, Ja, dd, qA, Jb, qB int32
	var Jc, Jd, Je, Jf, Jg, jV, Jh, Ji, Jj, jW, de, jX, Jk, Jl, Jm, Jn int32
	var Jo, Jp, Jq, jY, Jr, Js, fs, Jt, qC, qD, Ju, Jv, ft, Jw, Jx, jZ int32
	var Jy, Jz, qE, JA, qF, JB, qG, qH, qI, JC, JD, JE, JF, JG, JH, j0 int32
	var JI, JJ, JK, qJ, JL, qK, JM, j1, j2, JN, df, JO, j3, JP, JQ, qL int32
	var fu, JR, j4, qM, JS, JT, j5, qN, JU, JV, j6, qO, JW, JX, qP, fv int32
	var JY, j7, j8, fw, fx, JZ, j9, J0, J1, J2, J3, J4, ka, J5, J6, J7 int32
	var kb, a1, qQ, J8, J9, Ka, Kb, Kc, Kd, Ke, kc, Kf, Kg, kd, qR, fy int32
	var Kh, Ki, Kj, qS, Kk, Kl, ke, Km, fz, Kn, Ko, qT, Kp, qU, Kq, qV int32
	var qW, Kr, Ks, Kt, Ku, Kv, Kw, kf, Kx, Ky, Kz, qX, KA, kg, KB, fA int32
	var qY, KC, b6, KD, KE, dg, KF, qZ, KG, KH, KI, dh, KJ, KK, di, KL int32
	var kh, KM, KN, q0, fB, KO, ki, q1, KP, KQ, kj, q2, KR, KS, kk, q3 int32
	var KT, KU, q4, fC, KV, kl, km, dj, KW, kn, KX, KY, KZ, K0, K1, ko int32
	var K2, K3, K4, kp, a2, q5, K5, K6, K7, K8, K9, La, Lb, kq, Lc, Ld int32
	var kr, q6, fD, Le, Lf, Lg, q7, Lh, Li, ks, Lj, fE, Lk, Ll, q8, Lm int32
	var q9, Ln, ra, rb, Lo, Lp, Lq, Lr, Ls, Lt, kt, Lu, Lv, Lw, rc, Lx int32
	var ku, Ly, rd, b7, Lz, fF, LA, LB, dk, LC, LD, LE, kv, LF, LG, LH int32
	var kw, LI, fG, re, LJ, a3, LK, LL, dl, LM, rf, LN, LO, dm, LP, LQ int32
	var LR, kx, LS, LT, LU, ky, LV, kz, LW, rg, LX, LY, dn, LZ, L0, do int32
	var L2, kA, L6, L9, rh, fH, Ma, kB, ri, Mb, Mc, kC, rj, Md, Me, kD int32
	var rk, Mf, Mg, rl, fI, Mh, kE, kF, dp, Mi, kG, Mj, Mk, Ml, Mm, Mn int32
	var kH, Mo, Mp, Mq, kI, a4, rm, Mr, Ms, Mt, Mu, Mv, Mw, Mx, kJ, My int32
	var Mz, kK, rn, fJ, MA, MB, MC, ro, MD, ME, kL, MF, fK, MG, MH, rp int32
	var MI, rq, MJ, rr, rs, MK, ML, MM, MN, MO, MP, kM, MQ, MR, MS, rt int32
	var MT, kN, MU, dq, ru, MV, MW, bN, rv, MX, MY, MZ, kO, M0, fL, M1 int32
	var rw, kP, M2, M3, M4, rx, av, aw, M5, ry, rz, rA, M6, rB, dr, fM int32
	var M7, rC, M8, M9, Na, rD, kQ, Nb, ds, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, Nc int32
	var Nd, Ne, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, Nf, Ng, Nh, Ni, Nj, Nk int32
	var aq, Nl, Nm, Nn int32
	var No int64
	ao = 0
	rE = m.G1
	if rE == 2 {
		goto a0
	}
	F = l0
	b8 = ao
	b9 = ao
	kR = ao
	bi = ao
	bj = ao
	bk = ao
	bl = ao
	bm = ao
	kS = ao
	ar = ao
	O = ao
	ca = ao
	ad = ao
	Y = ao
	W = ao
	Q = ao
	R = ao
	aj = ao
	ah = ao
	af = ao
	ae = ao
	T = ao
	P = ao
a1:
	r7 = m.G1
	if r7 == 2 {
		goto a2
	}
	e = ao
a3:
	se = m.G1
	if se == 0 {
		goto a4
	}
	bO = kR
	ay = kS
a5:
	sg = m.G1
	if sg == 0 {
		goto a6
	}
	f9 = b8
	dt = b9
	du = bO
a7:
	si = m.G1
	if si == 0 {
		goto a8
	}
	gb = f9
	gc = ca
a9:
	sj = m.G1
	kX = 0
	if base.B2i32(sj == kX)|base.B2i32(e == kX) != 0 {
		goto ba
	}
bb:
	sl = m.G1
	if sl == 0 {
		goto bc
	}
	gd = gb
	kY = gc
bd:
	sm = m.G1
	if sm == 0 {
		goto be
	}
	dw = dt
	an = du
	Z = kY
bf:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(e == 1) != 0 {
		goto bg
	}
	c = bk
bh:
	s2 = m.G1
	if s2 == 0 {
		goto bi
	}
	gr = gd
	aP = dw
	a7 = bi
	gs = bj
	cf = bl
	X = bm
bj:
	tc = m.G1
	if tc == 0 {
		goto bk
	}
	bn = gr
	gt = gs
bl:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(e == 2) != 0 {
		goto bm
	}
	dJ = gt
bn:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(e == 3) != 0 {
		goto bo
	}
	ck = dJ
bp:
	ue = m.G1
	if ue == 0 {
		goto bq
	}
	dK = bn
	dL = aP
	dM = cf
br:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(e == 4) != 0 {
		goto bs
	}
	gG = dL
bt:
	uM = m.G1
	if uM == 0 {
		bH = dK
		bI = gG
		as = a7
		at = ck
		aH = dM
		au = ar
		goto h
	}
	cm = dK
	gH = gG
	aD = ck
	cn = dM
bu:
	uN = m.G1
	if uN == 0 {
		goto bv
	}
	aG = a7
bw:
	uP = m.G1
	if uP == 0 {
		goto bx
	}
	aE = cm
	gI = gH
by:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(e == 5) != 0 {
		goto bz
	}
	dV = gI
bA:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(e == 6) != 0 {
		goto bB
	}
	lT = dV
bC:
	vQ = m.G1
	if vQ == 0 {
		goto bD
	}
	gR = lT
	bw = cn
bE:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(e == 7) != 0 {
		goto bF
	}
	gS = gR
bG:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(e == 8) != 0 {
		goto bH
	}
	d2 = gS
bI:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(e == 9) != 0 {
		goto bJ
	}
	g1 = d2
bK:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(e == 10) != 0 {
		goto bL
	}
	g2 = g1
bM:
	wW = m.G1
	if wW == 0 {
		bH = aE
		bI = g2
		as = aG
		at = aD
		aH = bw
		au = ar
		goto h
	}
	ma = aE
	aL = g2
	mb = bw
bN:
	wX = m.G1
	if wX == 0 {
		goto bO
	}
	cx = ma
	d3 = aD
	d4 = mb
bP:
	w0 = m.G1
	if w0 == 0 {
		goto bQ
	}
	mf = aG
	mg = d3
bR:
	aQ = cx
	d6 = mf
	mh = mg
	bU = d4
	g5 = ar
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = m.G1
	if w2 != 0 {
		goto bT
	}
	d7 = base.B2i32(bU&65536 == 0)
bU:
	w3 = m.G1
	if w3 == 0 {
		goto bV
	}
	g8 = d7
	bV = g5
bW:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(e == 11) != 0 {
		goto bX
	}
	aR = g8
bY:
	xC = m.G1
	if xC == 0 {
		goto bZ
	}
	eb = d6
	bW = bU
b0:
	xF = m.G1
	if xF == 0 {
		goto b1
	}
	cy = eb
	ed = aR
	cz = bV
b2:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(e == 12) != 0 {
		goto b3
	}
	ee = ed
b4:
	xL = m.G1
	if xL == 0 {
		goto b5
	}
	mx = ee
	my = bW
b6:
	ef = cy
	eg = mx
	bX = my
	eh = cz
k:
	if bX != 0 {
		goto b7
	}
	mz = aQ + 16
b8:
	xN = m.G1
	if xN != 0 {
		goto b9
	}
	mA = mz
ca:
	bY = ef
	hb = eg
	cA = bX
	bZ = eh
	ei = mA
B:
	xO = m.G1
	if xO == 0 {
		goto cb
	}
	mD = ei
	mE = hb
	mF = cA
cc:
	aM = mD
	aS = bY
	b0 = mE
	bC = mF
	aT = bZ
i:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(e == 13) != 0 {
		goto cd
	}
	eq = b0
ce:
	yM = m.G1
	if base.B2i32(yM == 0)|base.B2i32(e == 14) != 0 {
		goto cf
	}
	er = eq
cg:
	yP = m.G1
	if yP == 0 {
		goto ch
	}
	hk = aM
	es = aL
	hl = bC
ci:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(e == 15) != 0 {
		goto cj
	}
	mZ = es
ck:
	bH = hk
	bI = mZ
	as = aS
	at = er
	aH = hl
	au = aT
h:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(e == 16) != 0 {
		goto cl
	}
	hw = bI
cm:
	zY = m.G1
	if zY == 0 {
		goto cn
	}
	ez = bH
	eA = an
co:
	z9 = m.G1
	if base.B2i32(z9 == 0)|base.B2i32(e == 17) != 0 {
		goto cp
	}
	no = eA
cq:
	AL = m.G1
	if AL == 0 {
		goto cr
	}
	be = ez
	ax = hw
	eD = no
cs:
	AN = m.G1
	if AN == 0 {
		goto ct
	}
	eG = eD
cu:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(e == 18) != 0 {
		goto cv
	}
	nC = eG
cw:
	nD = nC
cx:
	Bu = m.G1
	if Bu == 0 {
		goto cy
	}
	cK = nD
cz:
	Bw = m.G1
	if cK != 0 {
		goto cA
	}
	nE = 1
cB:
	if nE != 0 {
		goto cC
	}
	eJ = cK
cD:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(e == 20) != 0 {
		goto cE
	}
	E = aH
cF:
	BD = m.G1
	if BD == 0 {
		goto cG
	}
	cL = be
cH:
	BF = m.G1
	if cL != 0 {
		goto cI
	}
	nG = 1
cJ:
	if nG != 0 {
		goto cK
	}
	cM = cL
cL:
	BK = m.G1
	if BK == 0 {
		goto cM
	}
	cN = cM
	hU = eJ
	G = aj
cN:
	BN = m.G1
	if cN != 0 {
		goto cO
	}
	nM = 1
cP:
	if nM != 0 {
		goto cQ
	}
	cO = cN
cR:
	BS = m.G1
	if BS == 0 {
		goto cS
	}
	cP = cO
	hW = hU
	H = ah
cT:
	BV = m.G1
	if cP != 0 {
		goto cU
	}
	nS = 1
cV:
	if nS != 0 {
		goto cW
	}
	cQ = cP
cX:
	B0 = m.G1
	if B0 == 0 {
		goto cY
	}
	cR = cQ
	hY = hW
	I = af
cZ:
	B3 = m.G1
	if cR != 0 {
		goto c0
	}
	nY = 1
c1:
	if nY != 0 {
		goto c2
	}
	cS = cR
c3:
	B8 = m.G1
	if B8 == 0 {
		goto c4
	}
	cT = cS
	h0 = hY
	K = ae
c5:
	Cb = m.G1
	if cT != 0 {
		goto c6
	}
	n4 = 1
c7:
	if n4 != 0 {
		goto c8
	}
	cU = cT
c9:
	Cg = m.G1
	if Cg == 0 {
		goto da
	}
	cV = cU
	h2 = h0
	J = ad
db:
	Cj = m.G1
	if cV != 0 {
		goto dc
	}
	oa = 1
dd:
	if oa != 0 {
		goto de
	}
	cW = cV
df:
	Co = m.G1
	if Co == 0 {
		goto dg
	}
	cX = cW
	h4 = h2
	L = Y
dh:
	Cr = m.G1
	if cX != 0 {
		goto di
	}
	og = 1
dj:
	if og != 0 {
		goto dk
	}
	cY = cX
dl:
	Cw = m.G1
	if Cw == 0 {
		goto dm
	}
	cZ = cY
	h6 = h4
	N = W
dn:
	Cz = m.G1
	if cZ != 0 {
		goto do
	}
	om = 1
dp:
	if om != 0 {
		goto dq
	}
	c0 = cZ
dr:
	CE = m.G1
	if CE == 0 {
		goto ds
	}
	c1 = c0
	h8 = h6
	U = T
dt:
	CH = m.G1
	if c1 != 0 {
		goto du
	}
	os = 1
dv:
	if os != 0 {
		goto dw
	}
	b2 = c1
dx:
	CM = m.G1
	if CM == 0 {
		goto dy
	}
	ia = h8
	aF = Q
	V = R
dz:
	CO = m.G1
	if base.B2i32(CO == 0)|base.B2i32(e == 30) != 0 {
		goto dA
	}
	oA = ia
dB:
	CR = m.G1
	if CR == 0 {
		goto dC
	}
	oR = b2
	oS = ax
	oT = oA
	S = at
	aa = O
	ab = aF
	ac = P
dD:
	bf = F
	aN = oR
	oU = oS
	c2 = oT
	eM = as
	oV = X
	bg = au
	aV = Z
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Da = m.G1
	if Da == 0 {
		goto dF
	}
	ig = oU
	aO = oV
dG:
	Db = m.G1
	if Db == 0 {
		goto dH
	}
	eN = ig
	bh = eM
dI:
	De = m.G1
	if base.B2i32(De == 0)|base.B2i32(e == 31) != 0 {
		goto dJ
	}
	o2 = c2
dK:
	Dh = m.G1
	if Dh == 0 {
		goto dL
	}
	eO = o2
dM:
	Dj = m.G1
	if Dj == 0 {
		goto dN
	}
	o6 = bf
	ih = aN
	bJ = eN
	bK = eO
dO:
	Dk = m.G1
	if Dk == 0 {
		goto dP
	}
	ij = o6
	ik = ih
dQ:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(e == 32) != 0 {
		goto dR
	}
dS:
	Do = m.G1
	if Do == 0 {
		goto dT
	}
	o8 = ij
	il = ik
dU:
	Dp = m.G1
	if Dp == 0 {
		goto dV
	}
	eP = o8
	c4 = aV
dW:
	Dt = m.G1
	if base.B2i32(Dt == 0)|base.B2i32(e == 33) != 0 {
		goto dX
	}
	bL = il
dY:
	Dw = m.G1
	if Dw != 0 {
		goto dZ
	}
	eQ = base.B2i32(bL == 2)
d0:
	Dx = m.G1
	if Dx == 0 {
		goto d1
	}
	io = eQ
	ip = bL
d2:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(e == 34) != 0 {
		goto d3
	}
	pi = io
d4:
	iu = pi
	iv = ip
d5:
	D7 = m.G1
	if base.B2i32(D7 == 0)|base.B2i32(e == 35) != 0 {
		goto d6
	}
	pk = iu
d7:
	Ea = m.G1
	if Ea == 0 {
		goto d8
	}
	eT = pk
	iw = iv
	ix = bJ
	iy = bK
	iz = c4
d9:
	Eb = m.G1
	if base.B2i32(Eb == 0)|base.B2i32(e == 36) != 0 {
		goto ea
	}
eb:
	Ed = m.G1
	if Ed == 0 {
		goto ec
	}
	ak = eT
	ag = iw
	eU = ix
	ai = iy
	iA = bh
	al = iz
C:
	Ee = m.G1
	if Ee == 0 {
		goto ed
	}
	iG = eU
	bM = iA
	d = aO
	am = bg
ee:
	Eh = m.G1
	if Eh == 0 {
		goto ef
	}
	eX = iG
eg:
	Ei = m.G1
	if Ei == 0 {
		goto eh
	}
	e0 = eX
ei:
	Eu = m.G1
	if base.B2i32(Eu == 0)|base.B2i32(e == 37) != 0 {
		goto ej
	}
	iU = e0
ek:
	E6 = m.G1
	if E6 == 0 {
		av = iU
		aw = bM
		goto b
	}
	iV = iU
el:
	E7 = m.G1
	if base.B2i32(E7 == 0)|base.B2i32(e == 38) != 0 {
		goto em
	}
	i2 = iV
en:
	FI = m.G1
	if FI == 0 {
		av = i2
		aw = bM
		goto b
	}
	e5 = i2
eo:
	FJ = m.G1
	if FJ != 0 {
		goto ep
	}
	aX = base.B2i32(e5 != H)
eq:
	FK = m.G1
	if FK == 0 {
		goto er
	}
	e6 = e5
es:
	FL = m.G1
	if FL == 0 {
		goto et
	}
	e9 = e6
eu:
	FX = m.G1
	if base.B2i32(FX == 0)|base.B2i32(e == 39) != 0 {
		goto ev
	}
	jg = e9
ew:
	Gz = m.G1
	if base.B2i32(Gz == 0)|base.B2i32(e == 40) != 0 {
		goto ex
	}
	jh = jg
ey:
	GC = m.G1
	if GC == 0 {
		av = jh
		aw = aX
		goto b
	}
	ji = jh
ez:
	GD = m.G1
	if base.B2i32(GD == 0)|base.B2i32(e == 41) != 0 {
		goto eA
	}
	jp = ji
eB:
	Hh = m.G1
	if base.B2i32(Hh == 0)|base.B2i32(e == 42) != 0 {
		goto eC
	}
	jq = jp
eD:
	Hk = m.G1
	if Hk == 0 {
		av = jq
		aw = aX
		goto b
	}
	fe = jq
eE:
	Hl = m.G1
	if Hl != 0 {
		goto eF
	}
	b4 = base.B2i32(fe != I)
eG:
	Hm = m.G1
	if Hm == 0 {
		goto eH
	}
	ff = fe
eI:
	Hn = m.G1
	if Hn == 0 {
		goto eJ
	}
	fi = ff
eK:
	Hz = m.G1
	if base.B2i32(Hz == 0)|base.B2i32(e == 43) != 0 {
		goto eL
	}
	qk = fi
eM:
	jE = qk
eN:
	Ib = m.G1
	if base.B2i32(Ib == 0)|base.B2i32(e == 44) != 0 {
		goto eO
	}
	jF = jE
eP:
	Ie = m.G1
	if Ie == 0 {
		av = jF
		aw = b4
		goto b
	}
	fl = jF
eQ:
	If = m.G1
	if If != 0 {
		goto eR
	}
	b5 = base.B2i32(fl != K)
eS:
	Ig = m.G1
	if Ig == 0 {
		goto eT
	}
	fm = fl
eU:
	Ih = m.G1
	if Ih == 0 {
		goto eV
	}
	fp = fm
eW:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(e == 45) != 0 {
		goto eX
	}
	qz = fp
eY:
	jT = qz
eZ:
	I5 = m.G1
	if base.B2i32(I5 == 0)|base.B2i32(e == 46) != 0 {
		goto e0
	}
	jU = jT
e1:
	I8 = m.G1
	if I8 == 0 {
		av = jU
		aw = b5
		goto b
	}
	dc = jU
e2:
	I9 = m.G1
	Ja = m.G1
	if Ja != 0 {
		goto e3
	}
	dd = base.B2i32(dc != J)
e4:
	if dd != 0 {
		goto e5
	}
	qA = 1
e6:
	if qA != 0 {
		goto e7
	}
	fA = dc
	qY = dd
e8:
	KC = m.G1
	if KC != 0 {
		goto e9
	}
	b6 = base.B2i32(fA != L)
fa:
	KD = m.G1
	if KD == 0 {
		goto fb
	}
	dg = fA
fc:
	KF = m.G1
	if dg != 0 {
		goto fd
	}
	qZ = 1
fe:
	if qZ != 0 {
		goto ff
	}
	rd = dg
	b7 = b6
fg:
	Lz = m.G1
	if Lz != 0 {
		goto fh
	}
	fF = base.B2i32(ag <= 0)
fi:
	LA = m.G1
	if LA == 0 {
		goto fj
	}
	dk = fF
fk:
	LC = m.G1
	if base.B2i32(LC == 0)|base.B2i32(e == 51) != 0 {
		goto fl
	}
fm:
	LE = m.G1
	if LE == 0 {
		av = dk
		aw = b7
		goto b
	}
	kv = dk
fn:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(e == 52) != 0 {
		goto fo
	}
	kw = kv
fp:
	LI = m.G1
	if LI == 0 {
		av = kw
		aw = b7
		goto b
	}
	fG = kw
	re = b7
fq:
	LJ = m.G1
	if LJ != 0 {
		goto fr
	}
	a3 = base.B2i32(fG != N)
fs:
	LK = m.G1
	if LK == 0 {
		goto ft
	}
	dl = fG
fu:
	LM = m.G1
	if dl != 0 {
		goto fv
	}
	rf = 1
fw:
	if rf != 0 {
		goto fx
	}
	kz = dl
fy:
	LW = m.G1
	if base.B2i32(LW == 0)|base.B2i32(e == 55) != 0 {
		goto fz
	}
	dn = kz
fA:
	LZ = m.G1
	if LZ == 0 {
		goto fB
	}
	dp = a3
fC:
	Mi = m.G1
	if base.B2i32(Mi == 0)|base.B2i32(e == 56) != 0 {
		goto fD
	}
	kN = dn
fE:
	MU = m.G1
	if MU == 0 {
		av = kN
		aw = dp
		goto b
	}
	dq = kN
	ru = dp
fF:
	MV = m.G1
	MW = m.G1
	if MW != 0 {
		goto fG
	}
	bN = base.B2i32(dq != U)
fH:
	if bN != 0 {
		goto fI
	}
	rv = 1
fJ:
	if rv != 0 {
		goto fK
	}
	fL = dq
fL:
	M1 = m.G1
	if M1 == 0 {
		goto fM
	}
	kP = fL
fN:
	M2 = m.G1
	if base.B2i32(M2 == 0)|base.B2i32(e == 58) != 0 {
		goto fO
	}
	rx = kP
fP:
	av = rx
	aw = bN
b:
	M5 = m.G1
	if M5 == 0 {
		goto fQ
	}
	dr = av
	fM = aw
fR:
	M7 = m.G1
	if dr != 0 {
		goto fS
	}
	rC = 1
fT:
	if rC != 0 {
		goto fU
	}
	kQ = dr
fV:
	Nb = m.G1
	if Nb == 0 {
		goto fW
	}
	ds = ak
	fN = ag
	fO = kQ
	fP = ai
	fQ = fM
	fR = S
	fS = c
	fT = E
	fU = d
	fV = am
	fW = aa
	fX = al
	fY = J
	fZ = L
	f0 = N
	f1 = ab
	f2 = V
	f3 = G
	f4 = H
	f5 = I
	f6 = K
	f7 = U
	f8 = ac
l:
	Nc = m.G1
	if base.B2i32(Nc == 0)|base.B2i32(e == 60) != 0 {
		goto fX
	}
fY:
	Ne = m.G1
	if Ne == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 96
	rI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	rK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	rM = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	rN = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	rP = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	rQ = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	rR = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	rS = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	rT = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	rU = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	rV = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	rW = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	rX = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	rY = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	rZ = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	r0 = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	r1 = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	r2 = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	r3 = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	r4 = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	r5 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	r6 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	F = rJ
	b8 = rK
	b9 = r6
	kR = rL
	bi = rM
	bj = rN
	bk = rO
	bl = rP
	bm = rQ
	kS = rR
	ar = rS
	O = rT
	ca = rU
	ad = rV
	Y = rW
	W = rX
	Q = rY
	R = rZ
	aj = r0
	ah = r1
	af = r2
	ae = r3
	T = r4
	P = r5
	goto a1
a:
	Nf = m.G2
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)))
	*(*int32)(unsafe.Add(a, uint32(Ng))) = D
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj + 4
	Nk = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = f
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(aq)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(aq)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(aq)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = C
	Nl = m.G2
	Nm = m.G2
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = Nn + 96
	m.StepsLeft = b
	return 0
a2:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	e = sd
	goto a3
a4:
	sf = m.G0
	kT = sf - 80
	m.G0 = kT
	bO = base.B2i32(F == 0)
	ay = kT
	goto a5
a6:
	if bO != 0 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	if F&3 != 0 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	sh = *(*int32)(unsafe.Add(a, uint32(F)))
	if sh&31 != 12 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	kU = *(*int32)(unsafe.Add(a, uint32(F+16)))
	kV = kU & -2
	f9 = kV
	dt = kU
	du = kV
	goto a7
a8:
	cb = f9
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = base.B2i32(cb == 17997600)
	if cb == 17997600 {
		gd = cb
		kY = kW
		goto bd
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cb+52)))
	if ga != 0 {
		cb = ga
		goto f0
	}
	gb = ga
	gc = kW
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2371(m, du, 17997600)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		f = F
		g = gb
		h = dt
		i = du
		j = bi
		k = bj
		l = bk
		n = bl
		o = bm
		p = ar
		q = O
		r = gc
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 0
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ge = F + 20
	if dt&1 == 0 {
		goto f1
	}
	kZ = ge
f2:
	if F == 0 {
		goto D
	}
	if F&3 != 0 {
		goto D
	}
	cc = F + 4
j:
	dv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if dv == 0 {
		goto f3
	}
	so = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if so&8220 != 0 {
		goto f4
	}
	k2 = dv
f5:
	k3 = k2
f6:
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = k3
	dw = ay - -64
	an = kZ
	Z = ge
	goto bf
f1:
	sn = *(*int32)(unsafe.Add(a, uint32(ge)))
	kZ = sn
	goto f2
D:
	switch F {
	case 0:
		cc = 18652948
		goto j
	default:
	case 2:
		goto f7
	case 6:
		goto f8
	}
	if F&1 != 0 {
		goto f9
	}
	k0 = 18654428
ga:
	cc = k0
	goto j
f8:
	cc = 18652944
	goto j
f7:
	cc = 18652940
	goto j
f9:
	k0 = 18652876
	goto ga
f3:
	k3 = 0
	goto f6
f4:
	k1 = dv
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k1+20)))
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	if sp&8220 != 0 {
		k1 = gf
		goto gb
	}
	k2 = gf
	goto f5
bg:
	dx = 0
	sr = m.G1
	if sr == 2 {
		goto gc
	}
	gg = 16956805
	dy = dw
	k4 = dx
	gh = dx
	k5 = dx
gd:
	sB = m.G1
	if sB == 2 {
		goto ge
	}
	gi = dx
gf:
	sI = m.G1
	if sI == 0 {
		goto gg
	}
	gk = k4
	gl = k5
gh:
	sJ = m.G1
	k7 = 0
	if base.B2i32(sJ == k7)|base.B2i32(gi == k7) != 0 {
		goto gi
	}
	bP = gk
gj:
	sM = m.G1
	if sM == 0 {
		goto gk
	}
	gm = gh
gl:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(gi == 1) != 0 {
		goto gm
	}
gn:
	sR = m.G1
	if sR == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lf = 1
	s1 = m.G1
	if s1 == lf {
		f = F
		g = gd
		h = dw
		i = an
		j = bi
		k = bj
		l = bk
		n = bl
		o = bm
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = lf
		goto a
	}
	c = le
	goto bh
gc:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 20
	sv = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(cd)))
	sx = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	sy = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	sz = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	sA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	gg = sw
	dy = sA
	k4 = sx
	gh = sy
	k5 = sz
	goto gd
F:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = ld
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = gg
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = lb
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = lc
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = gl
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 20
	le = 0
	goto E
ge:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	gi = sH
	goto gf
gg:
	k6 = m.G0
	gj = k6 - 16
	m.G0 = gj
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = dy
	gk = k6
	gl = gj
	goto gh
gi:
	m.StepsLeft = b - 1
	sK = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		lb = gk
		lc = gh
		ld = 0
		goto F
	}
	bP = sK
	goto gj
gk:
	k8 = bP + 16
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	if sN&32 != 0 {
		goto gq
	}
	k9 = k8
gr:
	gm = k9
	goto gl
gq:
	sO = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = sO
	goto gr
gm:
	m.StepsLeft = b - 1
	Fn5799(m, bP, gm, gg, dy)
	a = m.M
	b = m.StepsLeft
	la = 1
	sQ = m.G1
	if sQ == la {
		lb = bP
		lc = gm
		ld = la
		goto F
	}
	goto gn
gp:
	m.G0 = gl + 16
	le = bP
	goto E
bi:
	lg = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if lg == 0 {
		goto gs
	}
	a5 = lg
gt:
	if a5 == 0 {
		dz = a5
		goto m
	}
	if a5&3 != 0 {
		dz = a5
		goto m
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if s4&31 != 28 {
		dz = a5
		goto m
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	dz = s5
m:
	lh = an + 16
	s6 = *(*int32)(unsafe.Add(a, uint32(lh)))
	gn = *(*int32)(unsafe.Add(a, uint32(s6+8)))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	if s7&15 == 6 {
		goto gu
	}
	gp = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(gp+4)))
	if li != 0 {
		a6 = li
		lj = gp
		goto gv
	}
	gq = gp
gw:
	s9 = *(*int32)(unsafe.Add(a, uint32(gq+16)))
	a6 = s9
	lj = gq
gv:
	if a6 == 0 {
		dA = a6
		goto n
	}
	if a6&3 != 0 {
		dA = a6
		goto n
	}
	ta = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ta&31 != 28 {
		dA = a6
		goto n
	}
	tb = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	dA = tb
n:
	lk = *(*int32)(unsafe.Add(a, uint32(an)))
	gr = dz
	aP = dA
	a7 = base.B2i32(lk != 10)
	gs = lk
	cf = lj
	X = gn
	goto bj
gs:
	s3 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	a5 = s3
	goto gt
gu:
	s8 = *(*int32)(unsafe.Add(a, uint32(gn+8)))
	gq = s8
	goto gw
bk:
	if a7 != 0 {
		cm = gr
		gH = aP
		aD = gs
		cn = cf
		goto bu
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	td = base.B2i32(a8 == 0)
	if a8 == 0 {
		dB = a8
		dC = td
		goto o
	}
	ll = a8 & 3
	if ll != 0 {
		dB = a8
		dC = ll
		goto o
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a8)))
	ln = base.B2i32(lm&31 != 28)
	if lm&31 != 28 {
		dB = a8
		dC = ln
		goto o
	}
	te = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	dB = te
	dC = ln
o:
	bn = dB
	gt = dC
	goto bl
bm:
	gu = 0
	tg = m.G1
	if tg == 2 {
		goto gx
	}
	dD = bn
	dE = gu
	cg = gu
gy:
	to = m.G1
	if to == 2 {
		goto gz
	}
	a9 = gu
gA:
	tv = m.G1
	lo = 0
	if base.B2i32(tv == lo)|base.B2i32(a9 == lo) != 0 {
		goto gB
	}
	dF = dD
gC:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(a9 == 1) != 0 {
		goto gD
	}
	az = dF
gE:
	tB = m.G1
	if tB == 0 {
		goto gF
	}
	ch = dE
gG:
	tD = m.G1
	if ch != 0 {
		goto gH
	}
	lq = 1
gI:
	if lq != 0 {
		goto gJ
	}
	bQ = ch
gK:
	tH = m.G1
	if tH == 0 {
		goto gL
	}
	gx = cg
gM:
	tJ = m.G1
	if tJ|gx == 0 {
		goto gN
	}
	dG = gx
gO:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(a9 == 3) != 0 {
		goto gP
	}
	dH = bQ
gQ:
	tN = m.G1
	if tN == 0 {
		goto gR
	}
	ci = dH
	gy = dG
gS:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(a9 == 4) != 0 {
		goto gT
	}
	cj = gy
gU:
	tR = m.G1
	if tR == 0 {
		goto gV
	}
	gz = ci
gW:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(a9 == 5) != 0 {
		goto gX
	}
	gA = gz
gY:
	tW = m.G1
	if gA != 0 {
		goto gZ
	}
	lu = 1
g0:
	if lu == 0 {
		dI = az
		goto p
	}
	lv = gA
	lw = cj
g1:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(a9 == 6) != 0 {
		goto g2
	}
	lx = az
g3:
	dI = lx
p:
	t0 = m.G1
	if t0 == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ua = m.G1
	if ua == 1 {
		f = F
		g = bn
		h = aP
		i = an
		j = a7
		k = gt
		l = c
		n = cf
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 2
		goto a
	}
	dJ = ly
	goto bn
gx:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(gv)))
	tm = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	dD = tl
	dE = tn
	cg = tm
	goto gy
d:
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = br
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 4
	t6 = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bo
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = bq
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 12
	ly = 0
	goto G
gz:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	a9 = tu
	goto gA
gB:
	gw = 0
	m.StepsLeft = b - 1
	tw = Fn7065(m, dD, 2865, gw, gw)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		bo = dD
		bp = dE
		bq = cg
		br = gw
		goto d
	}
	dF = tw
	goto gC
gD:
	m.StepsLeft = b - 1
	tz = Fn5940(m, dF)
	a = m.M
	b = m.StepsLeft
	lp = 1
	tA = m.G1
	if tA == lp {
		bo = dF
		bp = dE
		bq = cg
		br = lp
		goto d
	}
	az = tz
	goto gE
gF:
	m.StepsLeft = b - 1
	tC = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	ch = tC
	goto gG
gH:
	lq = tD
	goto gI
gJ:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(a9 == 2) != 0 {
		goto g5
	}
	lr = ch
g6:
	bQ = lr
	goto gK
g5:
	m.StepsLeft = b - 1
	tF = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		bo = az
		bp = ch
		bq = cg
		br = 2
		goto d
	}
	lr = tF
	goto g6
gL:
	tI = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	gx = base.B2i32(tI != 1)
	goto gM
gN:
	m.StepsLeft = b - 1
	ls = Fn1916(m, bQ)
	a = m.M
	b = m.StepsLeft
	lt = base.B2i32(ls == 0)
	if ls == 0 {
		ci = bQ
		gy = lt
		goto gS
	}
	dG = lt
	goto gO
gP:
	m.StepsLeft = b - 1
	tL = Fn5896(m, az)
	a = m.M
	b = m.StepsLeft
	tM = m.G1
	if tM == 1 {
		bo = az
		bp = bQ
		bq = dG
		br = 3
		goto d
	}
	dH = tL
	goto gQ
gR:
	if dH == 0 {
		lv = dH
		lw = dG
		goto g1
	}
	dI = az
	goto p
gT:
	m.StepsLeft = b - 1
	tP = Fn1921(m, az)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		bo = az
		bp = ci
		bq = gy
		br = 4
		goto d
	}
	cj = tP
	goto gU
gV:
	tS = base.B2i32(ci == cj)
	if ci == cj {
		dI = az
		goto p
	}
	gz = tS
	goto gW
gX:
	m.StepsLeft = b - 1
	tU = Fn5896(m, az)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		bo = az
		bp = gz
		bq = cj
		br = 5
		goto d
	}
	gA = tU
	goto gY
gZ:
	lu = tW
	goto g0
g2:
	m.StepsLeft = b - 1
	tY = Fn6013(m, az)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		bo = az
		bp = lv
		bq = lw
		br = 6
		goto d
	}
	lx = tY
	goto g3
g4:
	ly = dI
	goto G
bo:
	m.StepsLeft = b - 1
	uc = Fn5987(m, c, dJ)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		f = F
		g = bn
		h = aP
		i = an
		j = a7
		k = dJ
		l = c
		n = cf
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 3
		goto a
	}
	ck = uc
	goto bp
bq:
	lz = 16945843
	lA = base.B2i32(bn == aP)
	if bn == aP {
		bH = lA
		bI = aP
		as = a7
		at = ck
		aH = lz
		au = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = aP
	dK = lA
	dL = ay + 32
	dM = lz
	goto br
bs:
	lB = 0
	ug = m.G1
	if ug == 2 {
		goto g7
	}
	gC = c
	gD = 16943018
	cl = dL
	lC = lB
g8:
	up = m.G1
	if up == 2 {
		goto g9
	}
	lD = lB
ha:
	uw = m.G1
	if uw == 0 {
		goto hb
	}
	gF = lC
hc:
	uy = m.G1
	lE = 0
	if base.B2i32(uy == lE)|base.B2i32(lD == lE) != 0 {
		goto hd
	}
	lF = cl
he:
	uB = m.G1
	if uB == 0 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	uL = m.G1
	if uL == 1 {
		f = F
		g = dK
		h = dL
		i = an
		j = a7
		k = ck
		l = c
		n = dM
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 4
		goto a
	}
	gG = lG
	goto bt
g7:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 16
	uk = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(dN)))
	um = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	un = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	gC = ul
	gD = um
	cl = un
	lC = uo
	goto g8
hg:
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = 0
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 4
	uH = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = gC
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = gF
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 16
	lG = 0
	goto H
g9:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 4
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	lD = uv
	goto ha
hb:
	ux = m.G0
	gE = ux - 16
	m.G0 = gE
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = cl
	gF = gE
	goto hc
hd:
	m.StepsLeft = b - 1
	uz = Fn5794(m, gC, gD, cl)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		goto hg
	}
	lF = uz
	goto he
hf:
	m.G0 = gF + 16
	lG = lF
	goto H
bv:
	uO = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = base.B2i32(uO&8223 != 8194)
	goto bw
bx:
	if aG != 0 {
		ma = cm
		aL = gH
		mb = cn
		goto bN
	}
	lH = cm + 68
	uQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	aE = uQ
	gI = lH
	goto by
bz:
	gJ = 0
	uS = m.G1
	if uS == 2 {
		goto hh
	}
	dP = aD
	dQ = gJ
	co = gJ
hi:
	u0 = m.G1
	if u0 == 2 {
		goto hj
	}
	ba = gJ
hk:
	u7 = m.G1
	lI = 0
	if base.B2i32(u7 == lI)|base.B2i32(ba == lI) != 0 {
		goto hl
	}
	dR = dP
hm:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(ba == 1) != 0 {
		goto hn
	}
	aA = dR
ho:
	vd = m.G1
	if vd == 0 {
		goto hp
	}
	cp = dQ
hq:
	vf = m.G1
	if cp != 0 {
		goto hr
	}
	lK = 1
hs:
	if lK != 0 {
		goto ht
	}
	bR = cp
hu:
	vj = m.G1
	if vj == 0 {
		goto hv
	}
	gM = co
hw:
	vl = m.G1
	if vl|gM == 0 {
		goto hx
	}
	dS = gM
hy:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(ba == 3) != 0 {
		goto hz
	}
	dT = bR
hA:
	vp = m.G1
	if vp == 0 {
		goto hB
	}
	cq = dT
	gN = dS
hC:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(ba == 4) != 0 {
		goto hD
	}
	cr = gN
hE:
	vt = m.G1
	if vt == 0 {
		goto hF
	}
	gO = cq
hG:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(ba == 5) != 0 {
		goto hH
	}
	gP = gO
hI:
	vy = m.G1
	if gP != 0 {
		goto hJ
	}
	lO = 1
hK:
	if lO == 0 {
		dU = aA
		goto q
	}
	lP = gP
	lQ = cr
hL:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(ba == 6) != 0 {
		goto hM
	}
	lR = aA
hN:
	dU = lR
q:
	vC = m.G1
	if vC == 0 {
		goto hO
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	vM = m.G1
	if vM == 1 {
		f = F
		g = aE
		h = gI
		i = an
		j = aG
		k = aD
		l = c
		n = cn
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 5
		goto a
	}
	dV = lS
	goto bA
hh:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 12
	uW = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = *(*int32)(unsafe.Add(a, uint32(gK)))
	uY = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	dP = uX
	dQ = uZ
	co = uY
	goto hi
e:
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = bv
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 4
	vI = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bs
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = bu
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 12
	lS = 0
	goto I
hj:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 4
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	ba = u6
	goto hk
hl:
	gL = 0
	m.StepsLeft = b - 1
	u8 = Fn7065(m, dP, 2865, gL, gL)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		bs = dP
		bt = dQ
		bu = co
		bv = gL
		goto e
	}
	dR = u8
	goto hm
hn:
	m.StepsLeft = b - 1
	vb = Fn5940(m, dR)
	a = m.M
	b = m.StepsLeft
	lJ = 1
	vc = m.G1
	if vc == lJ {
		bs = dR
		bt = dQ
		bu = co
		bv = lJ
		goto e
	}
	aA = vb
	goto ho
hp:
	m.StepsLeft = b - 1
	ve = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	cp = ve
	goto hq
hr:
	lK = vf
	goto hs
ht:
	vg = m.G1
	if base.B2i32(vg == 0)|base.B2i32(ba == 2) != 0 {
		goto hP
	}
	lL = cp
hQ:
	bR = lL
	goto hu
hP:
	m.StepsLeft = b - 1
	vh = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	vi = m.G1
	if vi == 1 {
		bs = aA
		bt = cp
		bu = co
		bv = 2
		goto e
	}
	lL = vh
	goto hQ
hv:
	vk = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	gM = base.B2i32(vk != 1)
	goto hw
hx:
	m.StepsLeft = b - 1
	lM = Fn1916(m, bR)
	a = m.M
	b = m.StepsLeft
	lN = base.B2i32(lM == 0)
	if lM == 0 {
		cq = bR
		gN = lN
		goto hC
	}
	dS = lN
	goto hy
hz:
	m.StepsLeft = b - 1
	vn = Fn5896(m, aA)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		bs = aA
		bt = bR
		bu = dS
		bv = 3
		goto e
	}
	dT = vn
	goto hA
hB:
	if dT == 0 {
		lP = dT
		lQ = dS
		goto hL
	}
	dU = aA
	goto q
hD:
	m.StepsLeft = b - 1
	vr = Fn1921(m, aA)
	a = m.M
	b = m.StepsLeft
	vs = m.G1
	if vs == 1 {
		bs = aA
		bt = cq
		bu = gN
		bv = 4
		goto e
	}
	cr = vr
	goto hE
hF:
	vu = base.B2i32(cq == cr)
	if cq == cr {
		dU = aA
		goto q
	}
	gO = vu
	goto hG
hH:
	m.StepsLeft = b - 1
	vw = Fn5896(m, aA)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		bs = aA
		bt = gO
		bu = cr
		bv = 5
		goto e
	}
	gP = vw
	goto hI
hJ:
	lO = vy
	goto hK
hM:
	m.StepsLeft = b - 1
	vA = Fn6013(m, aA)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		bs = aA
		bt = lP
		bu = lQ
		bv = 6
		goto e
	}
	lR = vA
	goto hN
hO:
	lS = dU
	goto I
bB:
	m.StepsLeft = b - 1
	vO = Fn5987(m, c, dV)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		f = F
		g = aE
		h = dV
		i = an
		j = aG
		k = aD
		l = c
		n = cn
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 6
		goto a
	}
	lT = vO
	goto bC
bD:
	lU = 16928794
	lV = base.B2i32(aE == aD)
	if aE == aD {
		bH = aE
		bI = lV
		as = aG
		at = aD
		aH = lU
		au = ar
		goto h
	}
	gR = lV
	bw = lU
	goto bE
bF:
	lW = 1
	m.StepsLeft = b - 1
	vS = Fn5919(m, c, 16943073, lW)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == lW {
		f = F
		g = aE
		h = gR
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 7
		goto a
	}
	gS = vS
	goto bG
bH:
	gT = 0
	vV = m.G1
	if vV == 2 {
		goto hR
	}
	dW = aE
	dX = gT
	cs = gT
hS:
	v3 = m.G1
	if v3 == 2 {
		goto hT
	}
	bb = gT
hU:
	wa = m.G1
	lX = 0
	if base.B2i32(wa == lX)|base.B2i32(bb == lX) != 0 {
		goto hV
	}
	dY = dW
hW:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(bb == 1) != 0 {
		goto hX
	}
	aB = dY
hY:
	wg = m.G1
	if wg == 0 {
		goto hZ
	}
	ct = dX
h0:
	wi = m.G1
	if ct != 0 {
		goto h1
	}
	lZ = 1
h2:
	if lZ != 0 {
		goto h3
	}
	bS = ct
h4:
	wm = m.G1
	if wm == 0 {
		goto h5
	}
	gW = cs
h6:
	wo = m.G1
	if wo|gW == 0 {
		goto h7
	}
	dZ = gW
h8:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(bb == 3) != 0 {
		goto h9
	}
	d0 = bS
ia:
	ws = m.G1
	if ws == 0 {
		goto ib
	}
	cu = d0
	gX = dZ
ic:
	wt = m.G1
	if base.B2i32(wt == 0)|base.B2i32(bb == 4) != 0 {
		goto id
	}
	cv = gX
ie:
	ww = m.G1
	if ww == 0 {
		goto ig
	}
	gY = cu
ih:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(bb == 5) != 0 {
		goto ii
	}
	gZ = gY
ij:
	wB = m.G1
	if gZ != 0 {
		goto ik
	}
	l4 = 1
il:
	if l4 == 0 {
		d1 = aB
		goto r
	}
	l5 = gZ
	l6 = cv
im:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(bb == 6) != 0 {
		goto in
	}
	l7 = aB
io:
	d1 = l7
r:
	wF = m.G1
	if wF == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	wP = m.G1
	if wP == 1 {
		f = F
		g = aE
		h = gS
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 8
		goto a
	}
	d2 = l8
	goto bI
hR:
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY - 12
	vZ = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v0 = *(*int32)(unsafe.Add(a, uint32(gU)))
	v1 = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	dW = v0
	dX = v2
	cs = v1
	goto hS
f:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = bA
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bx
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = bz
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 12
	l8 = 0
	goto J
hT:
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 - 4
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	bb = v9
	goto hU
hV:
	gV = 0
	m.StepsLeft = b - 1
	wb = Fn7065(m, dW, 2865, gV, gV)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		bx = dW
		by = dX
		bz = cs
		bA = gV
		goto f
	}
	dY = wb
	goto hW
hX:
	m.StepsLeft = b - 1
	we = Fn5940(m, dY)
	a = m.M
	b = m.StepsLeft
	lY = 1
	wf = m.G1
	if wf == lY {
		bx = dY
		by = dX
		bz = cs
		bA = lY
		goto f
	}
	aB = we
	goto hY
hZ:
	m.StepsLeft = b - 1
	wh = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	ct = wh
	goto h0
h1:
	lZ = wi
	goto h2
h3:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(bb == 2) != 0 {
		goto iq
	}
	l1 = ct
ir:
	bS = l1
	goto h4
iq:
	m.StepsLeft = b - 1
	wk = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		bx = aB
		by = ct
		bz = cs
		bA = 2
		goto f
	}
	l1 = wk
	goto ir
h5:
	wn = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	gW = base.B2i32(wn != 1)
	goto h6
h7:
	m.StepsLeft = b - 1
	l2 = Fn1916(m, bS)
	a = m.M
	b = m.StepsLeft
	l3 = base.B2i32(l2 == 0)
	if l2 == 0 {
		cu = bS
		gX = l3
		goto ic
	}
	dZ = l3
	goto h8
h9:
	m.StepsLeft = b - 1
	wq = Fn5896(m, aB)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		bx = aB
		by = bS
		bz = dZ
		bA = 3
		goto f
	}
	d0 = wq
	goto ia
ib:
	if d0 == 0 {
		l5 = d0
		l6 = dZ
		goto im
	}
	d1 = aB
	goto r
id:
	m.StepsLeft = b - 1
	wu = Fn1921(m, aB)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		bx = aB
		by = cu
		bz = gX
		bA = 4
		goto f
	}
	cv = wu
	goto ie
ig:
	wx = base.B2i32(cu == cv)
	if cu == cv {
		d1 = aB
		goto r
	}
	gY = wx
	goto ih
ii:
	m.StepsLeft = b - 1
	wz = Fn5896(m, aB)
	a = m.M
	b = m.StepsLeft
	wA = m.G1
	if wA == 1 {
		bx = aB
		by = gY
		bz = cv
		bA = 5
		goto f
	}
	gZ = wz
	goto ij
ik:
	l4 = wB
	goto il
in:
	m.StepsLeft = b - 1
	wD = Fn6013(m, aB)
	a = m.M
	b = m.StepsLeft
	wE = m.G1
	if wE == 1 {
		bx = aB
		by = l5
		bz = l6
		bA = 6
		goto f
	}
	l7 = wD
	goto io
ip:
	l8 = d1
	goto J
bJ:
	m.StepsLeft = b - 1
	wR = Fn5987(m, c, d2)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		f = F
		g = aE
		h = d2
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 9
		goto a
	}
	g1 = wR
	goto bK
bL:
	l9 = 1
	m.StepsLeft = b - 1
	wU = Fn5919(m, c, 16943024, l9)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == l9 {
		f = F
		g = aE
		h = g1
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 10
		goto a
	}
	g2 = wU
	goto bM
bO:
	bB = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bB == 0 {
		cw = bB
		goto s
	}
	if bB&3 != 0 {
		cw = bB
		goto s
	}
	wY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if wY&31 != 28 {
		cw = bB
		goto s
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	cw = wZ
s:
	mc = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = cw
	d3 = base.B2i32(mc&8223 != 8194)
	d4 = mc
	goto bP
bQ:
	if d3 != 0 {
		aM = cx
		aS = aG
		b0 = d3
		bC = d4
		aT = ar
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(cx+68)))
	w1 = base.B2i32(bT == 0)
	if bT == 0 {
		g3 = w1
		g4 = bT
		goto K
	}
	d5 = bT & 3
	if d5 != 0 {
		g3 = d5
		g4 = bT
		goto K
	}
	md = *(*int32)(unsafe.Add(a, uint32(bT)))
	me = base.B2i32(md&30 == 2)
	if md&30 == 2 {
		aM = cx
		aS = d5
		b0 = me
		bC = d4
		aT = ar
		goto i
	}
	g3 = d5
	g4 = me
K:
	mf = g3
	mg = g4
	goto bR
bT:
	d7 = mh
	goto bU
bV:
	if d7 == 0 {
		goto is
	}
	mi = d7
	mj = g5
it:
	bY = d6
	hb = mi
	cA = bU
	bZ = mj
	ei = aQ + 16
	goto B
iu:
	g8 = g7
	bV = g6
	goto bW
is:
	g6 = aQ + 96
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g7 != 0 {
		goto iu
	}
	mi = g7
	mj = g6
	goto it
bX:
	g9 = 0
	w5 = m.G1
	if w5 == 2 {
		goto iv
	}
	ml = g9
	mm = g9
iw:
	xc = m.G1
	if xc == 2 {
		goto ix
	}
	mn = g9
iy:
	xj = m.G1
	if xj == 0 {
		goto iz
	}
	d8 = ml
	d9 = mm
iA:
	xm = m.G1
	if xm == 0 {
		goto iB
	}
	ea = d8
iC:
	xo = m.G1
	mq = 0
	if base.B2i32(xo == mq)|base.B2i32(mn == mq) != 0 {
		goto iD
	}
	mr = ea
iE:
	ha = mr
L:
	xr = m.G1
	if xr == 0 {
		goto iF
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	xB = m.G1
	if xB == 1 {
		f = F
		g = aQ
		h = aL
		i = an
		j = d6
		k = g8
		l = c
		n = bU
		o = X
		p = bV
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 11
		goto a
	}
	aR = mt
	goto bY
iv:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 8
	w9 = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(mk)))
	xb = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	ml = xa
	mm = xb
	goto iw
iG:
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = 0
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 4
	xx = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = ea
	*(*int32)(unsafe.Add(a, uint32(ms)+4)) = d9
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA + 8
	mt = 0
	goto M
ix:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	mn = xi
	goto iy
iz:
	xk = m.G0
	mo = xk - 16
	m.G0 = mo
	xl = *(*int32)(unsafe.Add(a, _consts[32]))
	d8 = xl
	d9 = mo
	goto iA
iB:
	if d8 == 0 {
		goto iH
	}
	xn = *(*int32)(unsafe.Add(a, _consts[33]))
	if xn == 0 {
		ha = d8
		goto L
	}
	mp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = mp
	ea = mp
	goto iC
iH:
	ha = 18637072
	goto L
iD:
	m.StepsLeft = b - 1
	xp = Fn7216(m, ea)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		goto iG
	}
	mr = xp
	goto iE
iF:
	m.G0 = d9 + 16
	mt = ha
	goto M
bZ:
	if aR == 0 {
		goto N
	}
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(aR+72))))
	if xD != 0 {
		goto N
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aR+73))))
	if mu == 0 {
		bY = mu
		hb = aR
		cA = bU
		bZ = bV
		ei = aQ + 16
		goto B
	}
N:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	mv = 0
	eb = base.B2i32(xE&1 == mv)
	bW = mv
	goto b0
b1:
	if eb != 0 {
		ef = eb
		eg = aR
		bX = bW
		eh = bV
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bV)))
	xG = base.B2i32(ec == 0)
	if ec == 0 {
		ef = xG
		eg = aR
		bX = bW
		eh = ec
		goto k
	}
	xH = *(*int32)(unsafe.Add(a, uint32(aR)))
	cy = xH
	ed = ay + 76
	cz = ec
	goto b2
b3:
	m.StepsLeft = b - 1
	xJ = Fn5818(m, cz, cy, ed)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		f = F
		g = aQ
		h = aL
		i = an
		j = cy
		k = ed
		l = c
		n = bW
		o = X
		p = cz
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 12
		goto a
	}
	ee = xJ
	goto b4
b5:
	mw = base.B2i32(ee == 0)
	if ee == 0 {
		ef = cy
		eg = mw
		bX = bW
		eh = cz
		goto k
	}
	xM = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	mx = mw
	my = xM
	goto b6
b7:
	mz = bX
	goto b8
b9:
	mA = aQ
	goto ca
cb:
	bc = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	xP = base.B2i32(bc == 0)
	if bc == 0 {
		aM = bc
		aS = bY
		b0 = xP
		bC = cA
		aT = bZ
		goto i
	}
	mB = bc & 3
	if mB != 0 {
		aM = bc
		aS = bY
		b0 = mB
		bC = cA
		aT = bZ
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	mC = base.B2i32(ej&31 == 28)
	if ej&31 == 28 {
		aQ = bc
		d6 = bY
		mh = mC
		bU = ej
		g5 = bZ
		goto bS
	}
	mD = bc
	mE = mC
	mF = ej
	goto cc
cd:
	hc = 0
	xR = m.G1
	if xR == 2 {
		goto iI
	}
	ek = aM
	el = hc
	cB = hc
iJ:
	xZ = m.G1
	if xZ == 2 {
		goto iK
	}
	bd = hc
iL:
	x6 = m.G1
	mG = 0
	if base.B2i32(x6 == mG)|base.B2i32(bd == mG) != 0 {
		goto iM
	}
	em = ek
iN:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(bd == 1) != 0 {
		goto iO
	}
	aC = em
iP:
	yc = m.G1
	if yc == 0 {
		goto iQ
	}
	cC = el
iR:
	ye = m.G1
	if cC != 0 {
		goto iS
	}
	mI = 1
iT:
	if mI != 0 {
		goto iU
	}
	b1 = cC
iV:
	yi = m.G1
	if yi == 0 {
		goto iW
	}
	hf = cB
iX:
	yk = m.G1
	if yk|hf == 0 {
		goto iY
	}
	en = hf
iZ:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(bd == 3) != 0 {
		goto i0
	}
	eo = b1
i1:
	yo = m.G1
	if yo == 0 {
		goto i2
	}
	cD = eo
	hg = en
i3:
	yp = m.G1
	if base.B2i32(yp == 0)|base.B2i32(bd == 4) != 0 {
		goto i4
	}
	cE = hg
i5:
	ys = m.G1
	if ys == 0 {
		goto i6
	}
	hh = cD
i7:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(bd == 5) != 0 {
		goto i8
	}
	hi = hh
i9:
	yx = m.G1
	if hi != 0 {
		goto ja
	}
	mM = 1
jb:
	if mM == 0 {
		ep = aC
		goto t
	}
	mN = hi
	mO = cE
jc:
	yy = m.G1
	if base.B2i32(yy == 0)|base.B2i32(bd == 6) != 0 {
		goto jd
	}
	mP = aC
je:
	ep = mP
t:
	yB = m.G1
	if yB == 0 {
		goto jf
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	yL = m.G1
	if yL == 1 {
		f = F
		g = aM
		h = aL
		i = an
		j = aS
		k = b0
		l = c
		n = bC
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 13
		goto a
	}
	eq = mQ
	goto ce
iI:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 12
	xV = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(xV)))
	xW = *(*int32)(unsafe.Add(a, uint32(hd)))
	xX = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	xY = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	ek = xW
	el = xY
	cB = xX
	goto iJ
g:
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = bG
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG + 4
	yH = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = bD
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = bF
	yI = m.G2
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = yK + 12
	mQ = 0
	goto O
iK:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 4
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	bd = x5
	goto iL
iM:
	he = 0
	m.StepsLeft = b - 1
	x7 = Fn7065(m, ek, 2865, he, he)
	a = m.M
	b = m.StepsLeft
	x8 = m.G1
	if x8 == 1 {
		bD = ek
		bE = el
		bF = cB
		bG = he
		goto g
	}
	em = x7
	goto iN
iO:
	m.StepsLeft = b - 1
	ya = Fn5940(m, em)
	a = m.M
	b = m.StepsLeft
	mH = 1
	yb = m.G1
	if yb == mH {
		bD = em
		bE = el
		bF = cB
		bG = mH
		goto g
	}
	aC = ya
	goto iP
iQ:
	m.StepsLeft = b - 1
	yd = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	cC = yd
	goto iR
iS:
	mI = ye
	goto iT
iU:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(bd == 2) != 0 {
		goto jg
	}
	mJ = cC
jh:
	b1 = mJ
	goto iV
jg:
	m.StepsLeft = b - 1
	yg = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	yh = m.G1
	if yh == 1 {
		bD = aC
		bE = cC
		bF = cB
		bG = 2
		goto g
	}
	mJ = yg
	goto jh
iW:
	yj = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	hf = base.B2i32(yj != 1)
	goto iX
iY:
	m.StepsLeft = b - 1
	mK = Fn1916(m, b1)
	a = m.M
	b = m.StepsLeft
	mL = base.B2i32(mK == 0)
	if mK == 0 {
		cD = b1
		hg = mL
		goto i3
	}
	en = mL
	goto iZ
i0:
	m.StepsLeft = b - 1
	ym = Fn5896(m, aC)
	a = m.M
	b = m.StepsLeft
	yn = m.G1
	if yn == 1 {
		bD = aC
		bE = b1
		bF = en
		bG = 3
		goto g
	}
	eo = ym
	goto i1
i2:
	if eo == 0 {
		mN = eo
		mO = en
		goto jc
	}
	ep = aC
	goto t
i4:
	m.StepsLeft = b - 1
	yq = Fn1921(m, aC)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		bD = aC
		bE = cD
		bF = hg
		bG = 4
		goto g
	}
	cE = yq
	goto i5
i6:
	yt = base.B2i32(cD == cE)
	if cD == cE {
		ep = aC
		goto t
	}
	hh = yt
	goto i7
i8:
	m.StepsLeft = b - 1
	yv = Fn5896(m, aC)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		bD = aC
		bE = hh
		bF = cE
		bG = 5
		goto g
	}
	hi = yv
	goto i9
ja:
	mM = yx
	goto jb
jd:
	m.StepsLeft = b - 1
	yz = Fn6013(m, aC)
	a = m.M
	b = m.StepsLeft
	yA = m.G1
	if yA == 1 {
		bD = aC
		bE = mN
		bF = mO
		bG = 6
		goto g
	}
	mP = yz
	goto je
jf:
	mQ = ep
	goto O
cf:
	m.StepsLeft = b - 1
	yN = Fn5987(m, c, eq)
	a = m.M
	b = m.StepsLeft
	yO = m.G1
	if yO == 1 {
		f = F
		g = aM
		h = aL
		i = an
		j = aS
		k = eq
		l = c
		n = bC
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 14
		goto a
	}
	er = yN
	goto cg
ch:
	mR = 16945843
	mS = base.B2i32(aM == aL)
	if aM == aL {
		bH = mS
		bI = aL
		as = aS
		at = er
		aH = mR
		au = aT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+48)) = aL
	hk = mS
	es = ay + 48
	hl = mR
	goto ci
cj:
	mT = 0
	yR = m.G1
	if yR == 2 {
		goto ji
	}
	hm = c
	hn = 16943018
	cF = es
	mU = mT
jj:
	y0 = m.G1
	if y0 == 2 {
		goto jk
	}
	mV = mT
jl:
	y7 = m.G1
	if y7 == 0 {
		goto jm
	}
	hp = mU
jn:
	y9 = m.G1
	mW = 0
	if base.B2i32(y9 == mW)|base.B2i32(mV == mW) != 0 {
		goto jo
	}
	mX = cF
jp:
	zc = m.G1
	if zc == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	zm = m.G1
	if zm == 1 {
		f = F
		g = hk
		h = es
		i = an
		j = aS
		k = er
		l = c
		n = hl
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 15
		goto a
	}
	mZ = mY
	goto ck
ji:
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU - 16
	yV = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(yV)))
	yW = *(*int32)(unsafe.Add(a, uint32(et)))
	yX = *(*int32)(unsafe.Add(a, uint32(et)+4))
	yY = *(*int32)(unsafe.Add(a, uint32(et)+8))
	yZ = *(*int32)(unsafe.Add(a, uint32(et)+12))
	hm = yW
	hn = yX
	cF = yY
	mU = yZ
	goto jj
jr:
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = 0
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh + 4
	zi = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = hm
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = hn
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = hp
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl + 16
	mY = 0
	goto P
jk:
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 - 4
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	mV = y6
	goto jl
jm:
	y8 = m.G0
	ho = y8 - 16
	m.G0 = ho
	*(*int32)(unsafe.Add(a, uint32(ho)+12)) = cF
	hp = ho
	goto jn
jo:
	m.StepsLeft = b - 1
	za = Fn5794(m, hm, hn, cF)
	a = m.M
	b = m.StepsLeft
	zb = m.G1
	if zb == 1 {
		goto jr
	}
	mX = za
	goto jp
jq:
	m.G0 = hp + 16
	mY = mX
	goto P
cl:
	m0 = 0
	zo = m.G1
	if zo == 2 {
		goto js
	}
	hr = c
	cG = aH
	hs = m0
jt:
	zw = m.G1
	if zw == 2 {
		goto ju
	}
	ht = m0
jv:
	zD = m.G1
	if zD == 0 {
		goto jw
	}
	ev = hr
jx:
	zF = m.G1
	m1 = 0
	if base.B2i32(zF == m1)|base.B2i32(ht == m1) != 0 {
		goto jy
	}
jz:
	zH = m.G1
	if zH == 0 {
		goto jA
	}
	ew = ev
jB:
	zI = m.G1
	if zI == 0 {
		goto jC
	}
	hu = hs
jD:
	zK = m.G1
	if base.B2i32(zK == 0)|base.B2i32(ht == 1) != 0 {
		goto jE
	}
	m4 = ew
jF:
	zN = m.G1
	if zN == 0 {
		goto jG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	zX = m.G1
	if zX == 1 {
		f = F
		g = bH
		h = bI
		i = an
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 16
		goto a
	}
	hw = m8
	goto cm
js:
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr - 12
	zs = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(zs)))
	zt = *(*int32)(unsafe.Add(a, uint32(hq)))
	zu = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	hr = zt
	cG = zu
	hs = zv
	goto jt
R:
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zP))) = m7
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 4
	zT = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = m5
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(hv)+8)) = m6
	zU = m.G2
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zW + 12
	m8 = 0
	goto Q
ju:
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz - 4
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	ht = zC
	goto jv
jw:
	if cG != 0 {
		ew = hr
		goto jB
	}
	zE = *(*int32)(unsafe.Add(a, _consts[23]))
	ev = zE
	goto jx
jy:
	m2 = 0
	m.StepsLeft = b - 1
	Fn2345(m, ev, 16831967, m2)
	a = m.M
	b = m.StepsLeft
	zG = m.G1
	if zG == 1 {
		m5 = ev
		m6 = hs
		m7 = m2
		goto R
	}
	goto jz
jA:
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	m.StepsLeft = b - 1
	zJ = Fn8202(m, cG)
	a = m.M
	b = m.StepsLeft
	hu = zJ
	goto jD
jE:
	m.StepsLeft = b - 1
	zL = Fn5919(m, ew, cG, hu)
	a = m.M
	b = m.StepsLeft
	m3 = 1
	zM = m.G1
	if zM == m3 {
		m5 = ew
		m6 = hu
		m7 = m3
		goto R
	}
	m4 = zL
	goto jF
jG:
	m8 = m4
	goto Q
cn:
	m9 = 16
	na = an + m9
	zZ = *(*int32)(unsafe.Add(a, uint32(na)))
	hx = *(*int32)(unsafe.Add(a, uint32(zZ+12)))
	ex = 0
	z0 = m.G0
	hy = z0 - m9
	if 174 < uint32(hx) {
		goto jH
	}
	cH = hx
jI:
	if cH == 0 {
		hC = ex
		goto S
	}
	z1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(z1) <= uint32(cH) {
		hC = ex
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = hz
	nb = hz + 20
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(hz+16))))
	if z2&1 == 0 {
		goto jJ
	}
	hA = nb
jK:
	nc = int32(uint32(cH) >> 9)
	z4 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if uint32(z4) <= uint32(nc) {
		ey = ex
		goto T
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(hA+4)))
	hB = *(*int32)(unsafe.Add(a, uint32(z5+nc<<2)))
	if hB == 0 {
		ey = ex
		goto T
	}
	nd = hB + 20
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(hB+16))))
	if z6&1 != 0 {
		goto jL
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = z7
jM:
	ey = ne + cH&511<<3 + 8
T:
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = hy + 12
	if ey == 0 {
		goto jN
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(ey+4)))
	hC = z8
S:
	nf = hC
jO:
	ez = na
	eA = nf
	goto co
jH:
	cH = int32(uint32(hx) >> 4)
	goto jI
jJ:
	z3 = *(*int32)(unsafe.Add(a, uint32(nb)))
	hA = z3
	goto jK
jL:
	ne = nd
	goto jM
jN:
	nf = 0
	goto jO
cp:
	hD = 0
	Aa = m.G1
	if Aa == 2 {
		goto jP
	}
	hF = c
	aU = eA
	ng = hD
jQ:
	Ai = m.G1
	if Ai == 2 {
		goto jR
	}
	hG = hD
jS:
	Ap = m.G1
	if Ap == 0 {
		goto jT
	}
	nh = hD
	eB = ng
jU:
	Ar = m.G1
	if Ar == 0 {
		goto jV
	}
jW:
	At = m.G1
	ni = 0
	if base.B2i32(At == ni)|base.B2i32(hG == ni) != 0 {
		goto jX
	}
	hI = aU
jY:
	Aw = m.G1
	if Aw == 0 {
		goto jZ
	}
j0:
	eC = hI
j1:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(hG == 1) != 0 {
		goto j2
	}
	nk = eC
j3:
	AA = m.G1
	if AA == 0 {
		goto j4
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	AK = m.G1
	if AK == 1 {
		f = F
		g = ez
		h = hw
		i = eA
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 17
		goto a
	}
	no = nn
	goto cq
jP:
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad - 12
	Ae = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Af = *(*int32)(unsafe.Add(a, uint32(hE)))
	Ag = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	hF = Af
	aU = Ag
	ng = Ah
	goto jQ
V:
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = nm
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 4
	AG = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hF
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = nl
	*(*int32)(unsafe.Add(a, uint32(hJ)+8)) = eB
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 12
	nn = 0
	goto U
jR:
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al - 4
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	hG = Ao
	goto jS
jT:
	Aq = m.G0
	hH = Aq - 16
	m.G0 = hH
	*(*int32)(unsafe.Add(a, uint32(hH)+12)) = aU
	nh = base.B2i32(aU == 0)
	eB = hH
	goto jU
jV:
	if nh != 0 {
		goto W
	}
	if aU&3 != 0 {
		goto W
	}
	As = *(*int32)(unsafe.Add(a, uint32(aU)))
	if As&31 == 5 {
		eC = aU
		goto j1
	}
W:
	goto jW
jX:
	m.StepsLeft = b - 1
	Au = Fn4447(m, aU, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		nl = aU
		nm = 0
		goto V
	}
	hI = Au
	goto jY
jZ:
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = hI
	goto j0
j2:
	m.StepsLeft = b - 1
	Ay = Fn5987(m, hF, eC)
	a = m.M
	b = m.StepsLeft
	nj = 1
	Az = m.G1
	if Az == nj {
		nl = eC
		nm = nj
		goto V
	}
	nk = Ay
	goto j3
j4:
	m.G0 = eB + 16
	nn = nk
	goto U
cr:
	AM = *(*int32)(unsafe.Add(a, uint32(ez)))
	np = *(*int32)(unsafe.Add(a, uint32(AM+12)))
	nq = *(*int32)(unsafe.Add(a, uint32(X+32)))
	be = nq
	ax = np
	eD = base.B2i32(np == nq)
	goto cs
ct:
	if eD != 0 {
		nD = eD
		goto cx
	}
	eE = 0
	AO = m.G0
	hK = AO - 16
	if 174 < uint32(be) {
		goto j5
	}
	cI = be
j6:
	if cI == 0 {
		hO = eE
		goto X
	}
	AP = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(AP) <= uint32(cI) {
		hO = eE
		goto X
	}
	hL = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(hK)+12)) = hL
	nr = hL + 20
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(hL+16))))
	if AQ&1 == 0 {
		goto j7
	}
	hM = nr
j8:
	ns = int32(uint32(cI) >> 9)
	AS = *(*int32)(unsafe.Add(a, uint32(hM)))
	if uint32(AS) <= uint32(ns) {
		eF = eE
		goto Y
	}
	AT = *(*int32)(unsafe.Add(a, uint32(hM+4)))
	hN = *(*int32)(unsafe.Add(a, uint32(AT+ns<<2)))
	if hN == 0 {
		eF = eE
		goto Y
	}
	nt = hN + 20
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(hN+16))))
	if AU&1 != 0 {
		goto j9
	}
	AV = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = AV
ka:
	eF = nu + cI&511<<3 + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(hK)+8)) = hK + 12
	if eF == 0 {
		goto kb
	}
	AW = *(*int32)(unsafe.Add(a, uint32(eF+4)))
	hO = AW
X:
	nv = hO
kc:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = nv
	eG = ay + 16
	goto cu
j5:
	cI = int32(uint32(be) >> 4)
	goto j6
j7:
	AR = *(*int32)(unsafe.Add(a, uint32(nr)))
	hM = AR
	goto j8
j9:
	nu = nt
	goto ka
kb:
	nv = 0
	goto kc
cv:
	nw = 0
	AY = m.G1
	if AY == 2 {
		goto kd
	}
	hP = c
	hQ = 16942432
	cJ = eG
	nx = nw
ke:
	A7 = m.G1
	if A7 == 2 {
		goto kf
	}
	ny = nw
kg:
	Be = m.G1
	if Be == 0 {
		goto kh
	}
	hS = nx
ki:
	Bg = m.G1
	nz = 0
	if base.B2i32(Bg == nz)|base.B2i32(ny == nz) != 0 {
		goto kj
	}
	nA = cJ
kk:
	Bj = m.G1
	if Bj == 0 {
		goto kl
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Bt = m.G1
	if Bt == 1 {
		f = F
		g = be
		h = ax
		i = eG
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 18
		goto a
	}
	nC = nB
	goto cw
kd:
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 - 16
	A2 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(A2)))
	A3 = *(*int32)(unsafe.Add(a, uint32(eH)))
	A4 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	A5 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	A6 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	hP = A3
	hQ = A4
	cJ = A5
	nx = A6
	goto ke
km:
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = 0
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 4
	Bp = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hP
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = hS
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs + 16
	nB = 0
	goto Z
kf:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 4
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	ny = Bd
	goto kg
kh:
	Bf = m.G0
	hR = Bf - 16
	m.G0 = hR
	*(*int32)(unsafe.Add(a, uint32(hR)+12)) = cJ
	hS = hR
	goto ki
kj:
	m.StepsLeft = b - 1
	Bh = Fn5794(m, hP, hQ, cJ)
	a = m.M
	b = m.StepsLeft
	Bi = m.G1
	if Bi == 1 {
		goto km
	}
	nA = Bh
	goto kk
kl:
	m.G0 = hS + 16
	nB = nA
	goto Z
cy:
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cK = base.B2i32(Bv&15 != 8)
	goto cz
cA:
	nE = Bw
	goto cB
cC:
	Bx = m.G1
	if base.B2i32(Bx == 0)|base.B2i32(e == 19) != 0 {
		goto kn
	}
	nF = cK
ko:
	eJ = nF
	goto cD
kn:
	m.StepsLeft = b - 1
	By = Fn5919(m, c, 16938347, 18)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		f = F
		g = be
		h = ax
		i = cK
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 19
		goto a
	}
	nF = By
	goto ko
cE:
	m.StepsLeft = b - 1
	BB = Fn4848(m, F)
	a = m.M
	b = m.StepsLeft
	BC = m.G1
	if BC == 1 {
		f = F
		g = be
		h = ax
		i = eJ
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 20
		goto a
	}
	E = BB
	goto cF
cG:
	BE = *(*int32)(unsafe.Add(a, _consts[34]))
	cL = BE
	goto cH
cI:
	nG = BF
	goto cJ
cK:
	BG = m.G1
	if base.B2i32(BG == 0)|base.B2i32(e == 21) != 0 {
		goto kp
	}
	hT = cL
kq:
	BJ = m.G1
	if BJ == 0 {
		goto kr
	}
ks:
	cM = hT
	goto cL
kp:
	m.StepsLeft = b - 1
	BH = Fn6292(m, 16821462, 3)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		f = F
		g = cL
		h = ax
		i = eJ
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 21
		goto a
	}
	hT = BH
	goto kq
kr:
	*(*int32)(unsafe.Add(a, _consts[34])) = hT
	goto ks
cM:
	nH = 0
	nI = base.B2i32(cM&1 == nH)
	if nI == nH {
		goto kt
	}
	m.StepsLeft = b - 1
	BL = Fn6298(m, cM)
	a = m.M
	b = m.StepsLeft
	nK = nI
	nL = BL
ku:
	BM = *(*int32)(unsafe.Add(a, _consts[35]))
	cN = BM
	hU = nK
	G = nL
	goto cN
kt:
	nJ = cM << 8
	nK = nJ
	nL = nJ | 14
	goto ku
cO:
	nM = BN
	goto cP
cQ:
	BO = m.G1
	if base.B2i32(BO == 0)|base.B2i32(e == 22) != 0 {
		goto kv
	}
	hV = cN
kw:
	BR = m.G1
	if BR == 0 {
		goto kx
	}
ky:
	cO = hV
	goto cR
kv:
	m.StepsLeft = b - 1
	BP = Fn6292(m, 16786596, 3)
	a = m.M
	b = m.StepsLeft
	BQ = m.G1
	if BQ == 1 {
		f = F
		g = cN
		h = ax
		i = hU
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 22
		goto a
	}
	hV = BP
	goto kw
kx:
	*(*int32)(unsafe.Add(a, _consts[35])) = hV
	goto ky
cS:
	nN = 0
	nO = base.B2i32(cO&1 == nN)
	if nO == nN {
		goto kz
	}
	m.StepsLeft = b - 1
	BT = Fn6298(m, cO)
	a = m.M
	b = m.StepsLeft
	nQ = nO
	nR = BT
kA:
	BU = *(*int32)(unsafe.Add(a, _consts[36]))
	cP = BU
	hW = nQ
	H = nR
	goto cT
kz:
	nP = cO << 8
	nQ = nP
	nR = nP | 14
	goto kA
cU:
	nS = BV
	goto cV
cW:
	BW = m.G1
	if base.B2i32(BW == 0)|base.B2i32(e == 23) != 0 {
		goto kB
	}
	hX = cP
kC:
	BZ = m.G1
	if BZ == 0 {
		goto kD
	}
kE:
	cQ = hX
	goto cX
kB:
	m.StepsLeft = b - 1
	BX = Fn6292(m, 16821459, 6)
	a = m.M
	b = m.StepsLeft
	BY = m.G1
	if BY == 1 {
		f = F
		g = cP
		h = ax
		i = hW
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = af
		A = ae
		B = T
		C = P
		D = 23
		goto a
	}
	hX = BX
	goto kC
kD:
	*(*int32)(unsafe.Add(a, _consts[36])) = hX
	goto kE
cY:
	nT = 0
	nU = base.B2i32(cQ&1 == nT)
	if nU == nT {
		goto kF
	}
	m.StepsLeft = b - 1
	B1 = Fn6298(m, cQ)
	a = m.M
	b = m.StepsLeft
	nW = nU
	nX = B1
kG:
	B2 = *(*int32)(unsafe.Add(a, _consts[37]))
	cR = B2
	hY = nW
	I = nX
	goto cZ
kF:
	nV = cQ << 8
	nW = nV
	nX = nV | 14
	goto kG
c0:
	nY = B3
	goto c1
c2:
	B4 = m.G1
	if base.B2i32(B4 == 0)|base.B2i32(e == 24) != 0 {
		goto kH
	}
	hZ = cR
kI:
	B7 = m.G1
	if B7 == 0 {
		goto kJ
	}
kK:
	cS = hZ
	goto c3
kH:
	m.StepsLeft = b - 1
	B5 = Fn6292(m, 16780227, 3)
	a = m.M
	b = m.StepsLeft
	B6 = m.G1
	if B6 == 1 {
		f = F
		g = cR
		h = ax
		i = hY
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = ae
		B = T
		C = P
		D = 24
		goto a
	}
	hZ = B5
	goto kI
kJ:
	*(*int32)(unsafe.Add(a, _consts[37])) = hZ
	goto kK
c4:
	nZ = 0
	n0 = base.B2i32(cS&1 == nZ)
	if n0 == nZ {
		goto kL
	}
	m.StepsLeft = b - 1
	B9 = Fn6298(m, cS)
	a = m.M
	b = m.StepsLeft
	n2 = n0
	n3 = B9
kM:
	Ca = *(*int32)(unsafe.Add(a, _consts[38]))
	cT = Ca
	h0 = n2
	K = n3
	goto c5
kL:
	n1 = cS << 8
	n2 = n1
	n3 = n1 | 14
	goto kM
c6:
	n4 = Cb
	goto c7
c8:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(e == 25) != 0 {
		goto kN
	}
	h1 = cT
kO:
	Cf = m.G1
	if Cf == 0 {
		goto kP
	}
kQ:
	cU = h1
	goto c9
kN:
	m.StepsLeft = b - 1
	Cd = Fn6292(m, 16785773, 4)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		f = F
		g = cT
		h = ax
		i = h0
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 25
		goto a
	}
	h1 = Cd
	goto kO
kP:
	*(*int32)(unsafe.Add(a, _consts[38])) = h1
	goto kQ
da:
	n5 = 0
	n6 = base.B2i32(cU&1 == n5)
	if n6 == n5 {
		goto kR
	}
	m.StepsLeft = b - 1
	Ch = Fn6298(m, cU)
	a = m.M
	b = m.StepsLeft
	n8 = n6
	n9 = Ch
kS:
	Ci = *(*int32)(unsafe.Add(a, _consts[39]))
	cV = Ci
	h2 = n8
	J = n9
	goto db
kR:
	n7 = cU << 8
	n8 = n7
	n9 = n7 | 14
	goto kS
dc:
	oa = Cj
	goto dd
de:
	Ck = m.G1
	if base.B2i32(Ck == 0)|base.B2i32(e == 26) != 0 {
		goto kT
	}
	h3 = cV
kU:
	Cn = m.G1
	if Cn == 0 {
		goto kV
	}
kW:
	cW = h3
	goto df
kT:
	m.StepsLeft = b - 1
	Cl = Fn6292(m, 16785487, 7)
	a = m.M
	b = m.StepsLeft
	Cm = m.G1
	if Cm == 1 {
		f = F
		g = cV
		h = ax
		i = h2
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 26
		goto a
	}
	h3 = Cl
	goto kU
kV:
	*(*int32)(unsafe.Add(a, _consts[39])) = h3
	goto kW
dg:
	ob = 0
	oc = base.B2i32(cW&1 == ob)
	if oc == ob {
		goto kX
	}
	m.StepsLeft = b - 1
	Cp = Fn6298(m, cW)
	a = m.M
	b = m.StepsLeft
	oe = oc
	of = Cp
kY:
	Cq = *(*int32)(unsafe.Add(a, _consts[40]))
	cX = Cq
	h4 = oe
	L = of
	goto dh
kX:
	od = cW << 8
	oe = od
	of = od | 14
	goto kY
di:
	og = Cr
	goto dj
dk:
	Cs = m.G1
	if base.B2i32(Cs == 0)|base.B2i32(e == 27) != 0 {
		goto kZ
	}
	h5 = cX
k0:
	Cv = m.G1
	if Cv == 0 {
		goto k1
	}
k2:
	cY = h5
	goto dl
kZ:
	m.StepsLeft = b - 1
	Ct = Fn6292(m, 16840543, 5)
	a = m.M
	b = m.StepsLeft
	Cu = m.G1
	if Cu == 1 {
		f = F
		g = cX
		h = ax
		i = h4
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 27
		goto a
	}
	h5 = Ct
	goto k0
k1:
	*(*int32)(unsafe.Add(a, _consts[40])) = h5
	goto k2
dm:
	oh = 0
	oi = base.B2i32(cY&1 == oh)
	if oi == oh {
		goto k3
	}
	m.StepsLeft = b - 1
	Cx = Fn6298(m, cY)
	a = m.M
	b = m.StepsLeft
	ok = oi
	ol = Cx
k4:
	Cy = *(*int32)(unsafe.Add(a, _consts[41]))
	cZ = Cy
	h6 = ok
	N = ol
	goto dn
k3:
	oj = cY << 8
	ok = oj
	ol = oj | 14
	goto k4
do:
	om = Cz
	goto dp
dq:
	CA = m.G1
	if base.B2i32(CA == 0)|base.B2i32(e == 28) != 0 {
		goto k5
	}
	h7 = cZ
k6:
	CD = m.G1
	if CD == 0 {
		goto k7
	}
k8:
	c0 = h7
	goto dr
k5:
	m.StepsLeft = b - 1
	CB = Fn6292(m, 16780002, 5)
	a = m.M
	b = m.StepsLeft
	CC = m.G1
	if CC == 1 {
		f = F
		g = cZ
		h = ax
		i = h6
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 28
		goto a
	}
	h7 = CB
	goto k6
k7:
	*(*int32)(unsafe.Add(a, _consts[41])) = h7
	goto k8
ds:
	on = 0
	oo = base.B2i32(c0&1 == on)
	if oo == on {
		goto k9
	}
	m.StepsLeft = b - 1
	CF = Fn6298(m, c0)
	a = m.M
	b = m.StepsLeft
	oq = oo
	or = CF
la:
	CG = *(*int32)(unsafe.Add(a, _consts[42]))
	c1 = CG
	h8 = oq
	U = or
	goto dt
k9:
	op = c0 << 8
	oq = op
	or = op | 14
	goto la
du:
	os = CH
	goto dv
dw:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(e == 29) != 0 {
		goto lb
	}
	h9 = c1
lc:
	CL = m.G1
	if CL == 0 {
		goto ld
	}
le:
	b2 = h9
	goto dx
lb:
	m.StepsLeft = b - 1
	CJ = Fn6292(m, 16838732, 7)
	a = m.M
	b = m.StepsLeft
	CK = m.G1
	if CK == 1 {
		f = F
		g = c1
		h = ax
		i = h8
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = U
		C = P
		D = 29
		goto a
	}
	h9 = CJ
	goto lc
ld:
	*(*int32)(unsafe.Add(a, _consts[42])) = h9
	goto le
dy:
	ot = 1
	ou = 0
	ov = base.B2i32(b2&ot == ou)
	if ov == ou {
		goto lf
	}
	m.StepsLeft = b - 1
	CN = Fn6298(m, b2)
	a = m.M
	b = m.StepsLeft
	ox = ov
	oy = CN
lg:
	ia = ox
	aF = ot
	V = oy
	goto dz
lf:
	ow = b2 << 8
	ox = ow
	oy = ow | 14
	goto lg
dA:
	oz = 1
	m.StepsLeft = b - 1
	CP = Fn5919(m, c, 16943073, oz)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == oz {
		f = F
		g = b2
		h = ax
		i = ia
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = aF
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = P
		D = 30
		goto a
	}
	oA = CP
	goto dB
dC:
	oB = *(*int32)(unsafe.Add(a, uint32(E)))
	if oB&8192 == 0 {
		goto lh
	}
	if oB&4161536 != 98304 {
		goto li
	}
	oC = E + 12
lj:
	ib = *(*int32)(unsafe.Add(a, uint32(oC)))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+1)))
	if CU&32 == 0 {
		goto lk
	}
	oE = ib + 12
	CW = *(*int32)(unsafe.Add(a, uint32(oE)))
	if J == CW {
		oF = oE
		goto aa
	}
	aI = ax
	aJ = 16929000
	aK = aF
c:
	oQ = 0
	oR = oQ
	oS = aI
	oT = oQ
	S = E + 12
	aa = aJ
	ab = aK
	ac = E + 20
	goto dD
aa:
	b3 = 16929000
	eK = *(*int32)(unsafe.Add(a, uint32(oF+4)))
	m.StepsLeft = b - 1
	CX = Fn6298(m, 42)
	a = m.M
	b = m.StepsLeft
	if CX != eK {
		aI = eK
		aJ = b3
		aK = aF
		goto c
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if CY&32 != 0 {
		goto ll
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oG = CZ
lm:
	ic = *(*int32)(unsafe.Add(a, uint32(oG+4)))
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+1)))
	if C0&32 == 0 {
		goto ln
	}
	oI = ic + 12
	C2 = *(*int32)(unsafe.Add(a, uint32(oI)))
	if L != C2 {
		aI = eK
		aJ = b3
		aK = aF
		goto c
	}
	oJ = oI
lo:
	eL = *(*int32)(unsafe.Add(a, uint32(oJ+4)))
	m.StepsLeft = b - 1
	C3 = Fn6298(m, 134)
	a = m.M
	b = m.StepsLeft
	if C3 != eL {
		aI = eL
		aJ = b3
		aK = aF
		goto c
	}
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if C4&32 != 0 {
		goto lp
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oK = C5
lq:
	id = *(*int32)(unsafe.Add(a, uint32(oK+8)))
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(id)+1)))
	if C6&32 == 0 {
		goto lr
	}
	oM = id + 12
	C8 = *(*int32)(unsafe.Add(a, uint32(oM)))
	if N != C8 {
		aI = eL
		aJ = b3
		aK = aF
		goto c
	}
	oN = oM
ls:
	ie = *(*int32)(unsafe.Add(a, uint32(oN+4)))
	m.StepsLeft = b - 1
	oO = Fn6298(m, 38)
	a = m.M
	b = m.StepsLeft
	C9 = base.B2i32(oO != ie)
	if oO != ie {
		goto lt
	}
	oP = 16927971
lu:
	aI = ie
	aJ = oP
	aK = C9
	goto c
lv:
	CT = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oC = CT
	goto lj
lh:
	CS = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if CS == 3 {
		goto lv
	}
	aI = ax
	aJ = 16929000
	aK = aF
	goto c
li:
	aI = ax
	aJ = 16929000
	aK = aF
	goto c
lk:
	oD = *(*int32)(unsafe.Add(a, uint32(ib+20)))
	CV = *(*int32)(unsafe.Add(a, uint32(oD)))
	if J == CV {
		oF = oD
		goto aa
	}
	aI = ax
	aJ = 16929000
	aK = aF
	goto c
ll:
	oG = E + 12
	goto lm
ln:
	oH = *(*int32)(unsafe.Add(a, uint32(ic+20)))
	C1 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if L == C1 {
		oJ = oH
		goto lo
	}
	aI = eK
	aJ = b3
	aK = aF
	goto c
lp:
	oK = E + 12
	goto lq
lr:
	oL = *(*int32)(unsafe.Add(a, uint32(id+20)))
	C7 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if N == C7 {
		oN = oL
		goto ls
	}
	aI = eL
	aJ = b3
	aK = aF
	goto c
lt:
	oP = 16929000
	goto lu
dF:
	oW = *(*int32)(unsafe.Add(a, uint32(E)))
	ig = oW & 8192
	aO = oW
	goto dG
dH:
	if ig == 0 {
		goto lw
	}
	oY = base.B2i32(aN < int32(uint32(aO)>>15)&127)
	if aN < int32(uint32(aO)>>15)&127 {
		ak = bf
		ag = aN
		eU = S
		ai = c2
		iA = oY
		al = aV
		goto C
	}
	oZ = S
	o0 = oY
lx:
	eN = oZ
	bh = o0
	goto dI
lw:
	oX = *(*int32)(unsafe.Add(a, uint32(S)))
	Dc = base.B2i32(oX <= aN)
	if oX <= aN {
		oZ = Dc
		o0 = eM
		goto lx
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ac)))
	ak = bf
	ag = aN
	eU = Dd
	ai = c2
	iA = eM
	al = aV
	goto C
dJ:
	o1 = 1
	m.StepsLeft = b - 1
	Df = Fn5919(m, c, 16943024, o1)
	a = m.M
	b = m.StepsLeft
	Dg = m.G1
	if Dg == o1 {
		f = bf
		g = aN
		h = eN
		i = c2
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = aV
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 31
		goto a
	}
	o2 = Df
	goto dK
dL:
	Di = *(*int32)(unsafe.Add(a, uint32(bf)))
	eO = base.B2i32(Di&31 != 12)
	goto dM
dN:
	if eO != 0 {
		eT = bf
		iw = aN
		ix = eN
		iy = eO
		iz = aV
		goto d9
	}
	o3 = bf + 16
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = o4 & -2
	o6 = o3
	ih = o5
	bJ = o5
	bK = o4
	goto dO
dP:
	c3 = ih
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dl = base.B2i32(c3 == 17997600)
	if c3 == 17997600 {
		o8 = Dl
		il = c3
		goto dU
	}
	o7 = c3 + 52
	ii = *(*int32)(unsafe.Add(a, uint32(o7)))
	if ii != 0 {
		c3 = ii
		goto ly
	}
	ij = o7
	ik = ii
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn2371(m, bJ, 17997600)
	a = m.M
	b = m.StepsLeft
	Dn = m.G1
	if Dn == 1 {
		f = ij
		g = ik
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = aV
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 32
		goto a
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	if bK&1 == 0 {
		goto lz
	}
	im = aV
lA:
	Dr = *(*int32)(unsafe.Add(a, uint32(im+16)))
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr+8)))
	eP = Ds
	c4 = im
	goto dW
lz:
	Dq = *(*int32)(unsafe.Add(a, uint32(aV)))
	im = Dq
	goto lA
dX:
	m.StepsLeft = b - 1
	Du = Fn4804(m, eP)
	a = m.M
	b = m.StepsLeft
	Dv = m.G1
	if Dv == 1 {
		f = eP
		g = il
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 33
		goto a
	}
	bL = Du
	goto dY
dZ:
	eQ = eP
	goto d0
d1:
	if eQ != 0 {
		iu = eQ
		iv = bL
		goto d5
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	Dy = base.B2i32(o9&32 == 0)
	if o9&32 == 0 {
		goto lB
	}
	pb = Dy
	in = bL + 12
lC:
	No = *(*int64)(unsafe.Add(a, uint32(in)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = No
	io = pb
	ip = in
	goto d2
lB:
	pa = bL + 20
	Dz = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = pa
	in = Dz
	goto lC
d3:
	pc = 0
	DB = m.G1
	if DB == 2 {
		goto lD
	}
	iq = c
	ir = 16957675
	c5 = ay
	pd = pc
lE:
	DK = m.G1
	if DK == 2 {
		goto lF
	}
	pe = pc
lG:
	DR = m.G1
	if DR == 0 {
		goto lH
	}
	it = pd
lI:
	DT = m.G1
	pf = 0
	if base.B2i32(DT == pf)|base.B2i32(pe == pf) != 0 {
		goto lJ
	}
	pg = c5
lK:
	DW = m.G1
	if DW == 0 {
		goto lL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	D6 = m.G1
	if D6 == 1 {
		f = io
		g = ip
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 34
		goto a
	}
	pi = ph
	goto d4
lD:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 16
	DF = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(DF)))
	DG = *(*int32)(unsafe.Add(a, uint32(eR)))
	DH = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	DJ = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	iq = DG
	ir = DH
	c5 = DI
	pd = DJ
	goto lE
lM:
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DY))) = 0
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 4
	D2 = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = iq
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = ir
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = it
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 + 16
	ph = 0
	goto ab
lF:
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN - 4
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	pe = DQ
	goto lG
lH:
	DS = m.G0
	is = DS - 16
	m.G0 = is
	*(*int32)(unsafe.Add(a, uint32(is)+12)) = c5
	it = is
	goto lI
lJ:
	m.StepsLeft = b - 1
	DU = Fn5794(m, iq, ir, c5)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		goto lM
	}
	pg = DU
	goto lK
lL:
	m.G0 = it + 16
	ph = pg
	goto ab
d6:
	pj = 1
	m.StepsLeft = b - 1
	D8 = Fn5919(m, c, 16914741, pj)
	a = m.M
	b = m.StepsLeft
	D9 = m.G1
	if D9 == pj {
		f = iu
		g = iv
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 35
		goto a
	}
	pk = D8
	goto d7
d8:
	m.G0 = ay + 80
	m.StepsLeft = b
	return c
ea:
	m.StepsLeft = b - 1
	Fn2372(m, eT, 16872902)
	a = m.M
	b = m.StepsLeft
	Ec = m.G1
	if Ec == 1 {
		f = eT
		g = iw
		h = ix
		i = iy
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = iz
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 36
		goto a
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	eV = *(*int32)(unsafe.Add(a, uint32(eU+ai)))
	pl = *(*int32)(unsafe.Add(a, uint32(eV)))
	if pl&8192 == 0 {
		goto lN
	}
	iC = eV + 12
	pn = *(*int32)(unsafe.Add(a, uint32(iC)))
	if pl&4128768 != 0 {
		po = pn
		iD = iC
		goto ac
	}
	eW = pn
	iE = iC
	iF = 2
ad:
	iG = eW
	bM = base.B2i32(eW != G)
	d = iF
	am = iE
	goto ee
ac:
	Eg = *(*int32)(unsafe.Add(a, uint32(iD+4)))
	eW = po
	iE = iD
	iF = Eg
	goto ad
lN:
	iB = *(*int32)(unsafe.Add(a, uint32(eV+20)))
	pm = *(*int32)(unsafe.Add(a, uint32(iB)))
	Ef = *(*int32)(unsafe.Add(a, uint32(eV+12)))
	if 1 < Ef {
		po = pm
		iD = iB
		goto ac
	}
	eW = pm
	iE = iB
	iF = 2
	goto ad
ef:
	if bM != 0 {
		e5 = iG
		goto eo
	}
	eX = base.B2i32(d == 2)
	goto eg
eh:
	if eX != 0 {
		iV = eX
		goto el
	}
	c6 = 0
	Ej = m.G0
	iH = Ej - 16
	if d == c6 {
		goto u
	}
	if d&3 != 0 {
		goto u
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if Ek&31 != 20 {
		goto u
	}
	El = *(*int32)(unsafe.Add(a, uint32(d+16)))
	iM = El
ae:
	e0 = iM
	goto ei
u:
	if 44799 < uint32(d) {
		goto lO
	}
	pp = 8
lP:
	eY = int32(uint32(d) >> (uint(pp) % 32))
	if eY == 0 {
		iL = c6
		goto af
	}
	Em = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(Em) <= uint32(eY) {
		iL = c6
		goto af
	}
	iI = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = iI
	pq = iI + 20
	En = int32(*(*uint8)(unsafe.Add(a, uint32(iI+16))))
	if En&1 == 0 {
		goto lQ
	}
	iJ = pq
lR:
	pr = int32(uint32(eY) >> 9)
	Ep = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if uint32(Ep) <= uint32(pr) {
		eZ = c6
		goto ag
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(iJ+4)))
	iK = *(*int32)(unsafe.Add(a, uint32(Eq+pr<<2)))
	if iK == 0 {
		eZ = c6
		goto ag
	}
	ps = iK + 20
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(iK+16))))
	if Er&1 != 0 {
		goto lS
	}
	Es = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = Es
lT:
	eZ = pt + eY&511<<3 + 8
ag:
	*(*int32)(unsafe.Add(a, uint32(iH)+8)) = iH + 12
	if eZ == 0 {
		goto lU
	}
	Et = *(*int32)(unsafe.Add(a, uint32(eZ+4)))
	iL = Et
af:
	iM = iL
	goto ae
lO:
	pp = 12
	goto lP
lQ:
	Eo = *(*int32)(unsafe.Add(a, uint32(pq)))
	iJ = Eo
	goto lR
lS:
	pt = ps
	goto lT
lU:
	iM = 0
	goto ae
ej:
	iN = 0
	Ev = m.G1
	if Ev == 2 {
		goto lV
	}
	iP = c
	aW = e0
	pu = iN
lW:
	ED = m.G1
	if ED == 2 {
		goto lX
	}
	iQ = iN
lY:
	EK = m.G1
	if EK == 0 {
		goto lZ
	}
	pv = iN
	e1 = pu
l0:
	EM = m.G1
	if EM == 0 {
		goto l1
	}
l2:
	EO = m.G1
	pw = 0
	if base.B2i32(EO == pw)|base.B2i32(iQ == pw) != 0 {
		goto l3
	}
	iS = aW
l4:
	ER = m.G1
	if ER == 0 {
		goto l5
	}
l6:
	e2 = iS
l7:
	ES = m.G1
	if base.B2i32(ES == 0)|base.B2i32(iQ == 1) != 0 {
		goto l8
	}
	py = e2
l9:
	EV = m.G1
	if EV == 0 {
		goto ma
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	E5 = m.G1
	if E5 == 1 {
		f = ak
		g = ag
		h = e0
		i = ai
		j = bM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 37
		goto a
	}
	iU = pB
	goto ek
lV:
	Ew = m.G2
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = Ey - 12
	Ez = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(Ez)))
	EA = *(*int32)(unsafe.Add(a, uint32(iO)))
	EB = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	EC = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	iP = EA
	aW = EB
	pu = EC
	goto lW
ai:
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EX))) = pA
	EY = m.G2
	EZ = m.G2
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	*(*int32)(unsafe.Add(a, uint32(EY))) = E0 + 4
	E1 = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iP
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = pz
	*(*int32)(unsafe.Add(a, uint32(iT)+8)) = e1
	E2 = m.G2
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4 + 12
	pB = 0
	goto ah
lX:
	EE = m.G2
	EF = m.G2
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EG - 4
	EH = m.G2
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	iQ = EJ
	goto lY
lZ:
	EL = m.G0
	iR = EL - 16
	m.G0 = iR
	*(*int32)(unsafe.Add(a, uint32(iR)+12)) = aW
	pv = base.B2i32(aW == 0)
	e1 = iR
	goto l0
l1:
	if pv != 0 {
		goto aj
	}
	if aW&3 != 0 {
		goto aj
	}
	EN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if EN&31 == 5 {
		e2 = aW
		goto l7
	}
aj:
	goto l2
l3:
	m.StepsLeft = b - 1
	EP = Fn4447(m, aW, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	EQ = m.G1
	if EQ == 1 {
		pz = aW
		pA = 0
		goto ai
	}
	iS = EP
	goto l4
l5:
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = iS
	goto l6
l8:
	m.StepsLeft = b - 1
	ET = Fn5987(m, iP, e2)
	a = m.M
	b = m.StepsLeft
	px = 1
	EU = m.G1
	if EU == px {
		pz = e2
		pA = px
		goto ai
	}
	py = ET
	goto l9
ma:
	m.G0 = e1 + 16
	pB = py
	goto ah
em:
	pC = 0
	E8 = m.G1
	if E8 == 2 {
		goto mb
	}
	iX = c
	c7 = 16890282
	iY = pC
mc:
	Fg = m.G1
	if Fg == 2 {
		goto md
	}
	iZ = pC
me:
	Fn = m.G1
	if Fn == 0 {
		goto mf
	}
	e3 = iX
mg:
	Fp = m.G1
	pD = 0
	if base.B2i32(Fp == pD)|base.B2i32(iZ == pD) != 0 {
		goto mh
	}
mi:
	Fr = m.G1
	if Fr == 0 {
		goto mj
	}
	e4 = e3
mk:
	Fs = m.G1
	if Fs == 0 {
		goto ml
	}
	i0 = iY
mm:
	Fu = m.G1
	if base.B2i32(Fu == 0)|base.B2i32(iZ == 1) != 0 {
		goto mn
	}
	pG = e4
mo:
	Fx = m.G1
	if Fx == 0 {
		goto mp
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	FH = m.G1
	if FH == 1 {
		f = ak
		g = ag
		h = iV
		i = ai
		j = bM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 38
		goto a
	}
	i2 = pK
	goto en
mb:
	E9 = m.G2
	Fa = m.G2
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	*(*int32)(unsafe.Add(a, uint32(E9))) = Fb - 12
	Fc = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(Fc)))
	Fd = *(*int32)(unsafe.Add(a, uint32(iW)))
	Fe = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	iX = Fd
	c7 = Fe
	iY = Ff
	goto mc
al:
	Fy = m.G2
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = pJ
	FA = m.G2
	FB = m.G2
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	*(*int32)(unsafe.Add(a, uint32(FA))) = FC + 4
	FD = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = pH
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(i1)+8)) = pI
	FE = m.G2
	FF = m.G2
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = FG + 12
	pK = 0
	goto ak
md:
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj - 4
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	iZ = Fm
	goto me
mf:
	if c7 != 0 {
		e4 = iX
		goto mk
	}
	Fo = *(*int32)(unsafe.Add(a, _consts[23]))
	e3 = Fo
	goto mg
mh:
	pE = 0
	m.StepsLeft = b - 1
	Fn2345(m, e3, 16831967, pE)
	a = m.M
	b = m.StepsLeft
	Fq = m.G1
	if Fq == 1 {
		pH = e3
		pI = iY
		pJ = pE
		goto al
	}
	goto mi
mj:
	base.Wasm_trap_unreachable()
	for {
	}
ml:
	m.StepsLeft = b - 1
	Ft = Fn8202(m, c7)
	a = m.M
	b = m.StepsLeft
	i0 = Ft
	goto mm
mn:
	m.StepsLeft = b - 1
	Fv = Fn5919(m, e4, c7, i0)
	a = m.M
	b = m.StepsLeft
	pF = 1
	Fw = m.G1
	if Fw == pF {
		pH = e4
		pI = i0
		pJ = pF
		goto al
	}
	pG = Fv
	goto mo
mp:
	pK = pG
	goto ak
ep:
	aX = bM
	goto eq
er:
	if aX != 0 {
		fe = e5
		goto eE
	}
	e6 = base.B2i32(d == 2)
	goto es
et:
	if e6 != 0 {
		ji = e6
		goto ez
	}
	c8 = 0
	FM = m.G0
	i3 = FM - 16
	if d == c8 {
		goto v
	}
	if d&3 != 0 {
		goto v
	}
	FN = *(*int32)(unsafe.Add(a, uint32(d)))
	if FN&31 != 20 {
		goto v
	}
	FO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	i8 = FO
am:
	e9 = i8
	goto eu
v:
	if 44799 < uint32(d) {
		goto mq
	}
	pL = 8
mr:
	e7 = int32(uint32(d) >> (uint(pL) % 32))
	if e7 == 0 {
		i7 = c8
		goto an
	}
	FP = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(FP) <= uint32(e7) {
		i7 = c8
		goto an
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(i3)+12)) = i4
	pM = i4 + 20
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(i4+16))))
	if FQ&1 == 0 {
		goto ms
	}
	i5 = pM
mt:
	pN = int32(uint32(e7) >> 9)
	FS = *(*int32)(unsafe.Add(a, uint32(i5)))
	if uint32(FS) <= uint32(pN) {
		e8 = c8
		goto ao
	}
	FT = *(*int32)(unsafe.Add(a, uint32(i5+4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(FT+pN<<2)))
	if i6 == 0 {
		e8 = c8
		goto ao
	}
	pO = i6 + 20
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(i6+16))))
	if FU&1 != 0 {
		goto mu
	}
	FV = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = FV
mv:
	e8 = pP + e7&511<<3 + 8
ao:
	*(*int32)(unsafe.Add(a, uint32(i3)+8)) = i3 + 12
	if e8 == 0 {
		goto mw
	}
	FW = *(*int32)(unsafe.Add(a, uint32(e8+4)))
	i7 = FW
an:
	i8 = i7
	goto am
mq:
	pL = 12
	goto mr
ms:
	FR = *(*int32)(unsafe.Add(a, uint32(pM)))
	i5 = FR
	goto mt
mu:
	pP = pO
	goto mv
mw:
	i8 = 0
	goto am
ev:
	i9 = 0
	FY = m.G1
	if FY == 2 {
		goto mx
	}
	jb = c
	aY = e9
	pQ = i9
my:
	F6 = m.G1
	if F6 == 2 {
		goto mz
	}
	jc = i9
mA:
	Gd = m.G1
	if Gd == 0 {
		goto mB
	}
	pR = i9
	fa = pQ
mC:
	Gf = m.G1
	if Gf == 0 {
		goto mD
	}
mE:
	Gh = m.G1
	pS = 0
	if base.B2i32(Gh == pS)|base.B2i32(jc == pS) != 0 {
		goto mF
	}
	je = aY
mG:
	Gk = m.G1
	if Gk == 0 {
		goto mH
	}
mI:
	fb = je
mJ:
	Gl = m.G1
	if base.B2i32(Gl == 0)|base.B2i32(jc == 1) != 0 {
		goto mK
	}
	pU = fb
mL:
	Go = m.G1
	if Go == 0 {
		goto mM
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Gy = m.G1
	if Gy == 1 {
		f = ak
		g = ag
		h = e9
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 39
		goto a
	}
	jg = pX
	goto ew
mx:
	FZ = m.G2
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F1 - 12
	F2 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(F2)))
	F3 = *(*int32)(unsafe.Add(a, uint32(ja)))
	F4 = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	jb = F3
	aY = F4
	pQ = F5
	goto my
aq:
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Gq))) = pW
	Gr = m.G2
	Gs = m.G2
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = Gt + 4
	Gu = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(Gu)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jb
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = fa
	Gv = m.G2
	Gw = m.G2
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	*(*int32)(unsafe.Add(a, uint32(Gv))) = Gx + 12
	pX = 0
	goto ap
mz:
	F7 = m.G2
	F8 = m.G2
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	*(*int32)(unsafe.Add(a, uint32(F7))) = F9 - 4
	Ga = m.G2
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)))
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	jc = Gc
	goto mA
mB:
	Ge = m.G0
	jd = Ge - 16
	m.G0 = jd
	*(*int32)(unsafe.Add(a, uint32(jd)+12)) = aY
	pR = base.B2i32(aY == 0)
	fa = jd
	goto mC
mD:
	if pR != 0 {
		goto ar
	}
	if aY&3 != 0 {
		goto ar
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if Gg&31 == 5 {
		fb = aY
		goto mJ
	}
ar:
	goto mE
mF:
	m.StepsLeft = b - 1
	Gi = Fn4447(m, aY, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	Gj = m.G1
	if Gj == 1 {
		pV = aY
		pW = 0
		goto aq
	}
	je = Gi
	goto mG
mH:
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = je
	goto mI
mK:
	m.StepsLeft = b - 1
	Gm = Fn5987(m, jb, fb)
	a = m.M
	b = m.StepsLeft
	pT = 1
	Gn = m.G1
	if Gn == pT {
		pV = fb
		pW = pT
		goto aq
	}
	pU = Gm
	goto mL
mM:
	m.G0 = fa + 16
	pX = pU
	goto ap
ex:
	m.StepsLeft = b - 1
	GA = Fn5919(m, c, 16927949, 4)
	a = m.M
	b = m.StepsLeft
	GB = m.G1
	if GB == 1 {
		f = ak
		g = ag
		h = jg
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 40
		goto a
	}
	jh = GA
	goto ey
eA:
	pY = 0
	GE = m.G1
	if GE == 2 {
		goto mN
	}
	jk = c
	c9 = 16890282
	jl = pY
mO:
	GM = m.G1
	if GM == 2 {
		goto mP
	}
	jm = pY
mQ:
	GT = m.G1
	if GT == 0 {
		goto mR
	}
	fc = jk
mS:
	GV = m.G1
	pZ = 0
	if base.B2i32(GV == pZ)|base.B2i32(jm == pZ) != 0 {
		goto mT
	}
mU:
	GX = m.G1
	if GX == 0 {
		goto mV
	}
	fd = fc
mW:
	GY = m.G1
	if GY == 0 {
		goto mX
	}
	jn = jl
mY:
	G3 = m.G1
	if base.B2i32(G3 == 0)|base.B2i32(jm == 1) != 0 {
		goto mZ
	}
	p2 = fd
m0:
	G6 = m.G1
	if G6 == 0 {
		goto m1
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Hg = m.G1
	if Hg == 1 {
		f = ak
		g = ag
		h = ji
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 41
		goto a
	}
	jp = p6
	goto eB
mN:
	GF = m.G2
	GG = m.G2
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = GH - 12
	GI = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(GI)))
	GJ = *(*int32)(unsafe.Add(a, uint32(jj)))
	GK = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	GL = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	jk = GJ
	c9 = GK
	jl = GL
	goto mO
at:
	G7 = m.G2
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	*(*int32)(unsafe.Add(a, uint32(G8))) = p5
	G9 = m.G2
	Ha = m.G2
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)))
	*(*int32)(unsafe.Add(a, uint32(G9))) = Hb + 4
	Hc = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = p3
	*(*int32)(unsafe.Add(a, uint32(jo)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(jo)+8)) = p4
	Hd = m.G2
	He = m.G2
	Hf = *(*int32)(unsafe.Add(a, uint32(He)))
	*(*int32)(unsafe.Add(a, uint32(Hd))) = Hf + 12
	p6 = 0
	goto as
mP:
	GN = m.G2
	GO = m.G2
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	*(*int32)(unsafe.Add(a, uint32(GN))) = GP - 4
	GQ = m.G2
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	GS = *(*int32)(unsafe.Add(a, uint32(GR)))
	jm = GS
	goto mQ
mR:
	if c9 != 0 {
		fd = jk
		goto mW
	}
	GU = *(*int32)(unsafe.Add(a, _consts[23]))
	fc = GU
	goto mS
mT:
	p0 = 0
	m.StepsLeft = b - 1
	Fn2345(m, fc, 16831967, p0)
	a = m.M
	b = m.StepsLeft
	GW = m.G1
	if GW == 1 {
		p3 = fc
		p4 = jl
		p5 = p0
		goto at
	}
	goto mU
mV:
	base.Wasm_trap_unreachable()
	for {
	}
mX:
	m.StepsLeft = b - 1
	GZ = Fn8202(m, c9)
	a = m.M
	b = m.StepsLeft
	jn = GZ
	goto mY
mZ:
	m.StepsLeft = b - 1
	G4 = Fn5919(m, fd, c9, jn)
	a = m.M
	b = m.StepsLeft
	p1 = 1
	G5 = m.G1
	if G5 == p1 {
		p3 = fd
		p4 = jn
		p5 = p1
		goto at
	}
	p2 = G4
	goto m0
m1:
	p6 = p2
	goto as
eC:
	m.StepsLeft = b - 1
	Hi = Fn5919(m, c, 16927949, 4)
	a = m.M
	b = m.StepsLeft
	Hj = m.G1
	if Hj == 1 {
		f = ak
		g = ag
		h = jp
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 42
		goto a
	}
	jq = Hi
	goto eD
eF:
	b4 = aX
	goto eG
eH:
	if b4 != 0 {
		fl = fe
		goto eQ
	}
	ff = base.B2i32(d == 2)
	goto eI
eJ:
	if ff != 0 {
		jE = ff
		goto eN
	}
	da = 0
	Ho = m.G0
	jr = Ho - 16
	if d == da {
		goto w
	}
	if d&3 != 0 {
		goto w
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if Hp&31 != 20 {
		goto w
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	jw = Hq
au:
	fi = jw
	goto eK
w:
	if 44799 < uint32(d) {
		goto m2
	}
	p7 = 8
m3:
	fg = int32(uint32(d) >> (uint(p7) % 32))
	if fg == 0 {
		jv = da
		goto av
	}
	Hr = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(Hr) <= uint32(fg) {
		jv = da
		goto av
	}
	js = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(jr)+12)) = js
	p8 = js + 20
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(js+16))))
	if Hs&1 == 0 {
		goto m4
	}
	jt = p8
m5:
	p9 = int32(uint32(fg) >> 9)
	Hu = *(*int32)(unsafe.Add(a, uint32(jt)))
	if uint32(Hu) <= uint32(p9) {
		fh = da
		goto aw
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(jt+4)))
	ju = *(*int32)(unsafe.Add(a, uint32(Hv+p9<<2)))
	if ju == 0 {
		fh = da
		goto aw
	}
	qa = ju + 20
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(ju+16))))
	if Hw&1 != 0 {
		goto m6
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = Hx
m7:
	fh = qb + fg&511<<3 + 8
aw:
	*(*int32)(unsafe.Add(a, uint32(jr)+8)) = jr + 12
	if fh == 0 {
		goto m8
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(fh+4)))
	jv = Hy
av:
	jw = jv
	goto au
m2:
	p7 = 12
	goto m3
m4:
	Ht = *(*int32)(unsafe.Add(a, uint32(p8)))
	jt = Ht
	goto m5
m6:
	qb = qa
	goto m7
m8:
	jw = 0
	goto au
eL:
	jx = 0
	HA = m.G1
	if HA == 2 {
		goto m9
	}
	jz = c
	aZ = fi
	qc = jx
na:
	HI = m.G1
	if HI == 2 {
		goto nb
	}
	jA = jx
nc:
	HP = m.G1
	if HP == 0 {
		goto nd
	}
	qd = jx
	fj = qc
ne:
	HR = m.G1
	if HR == 0 {
		goto nf
	}
ng:
	HT = m.G1
	qe = 0
	if base.B2i32(HT == qe)|base.B2i32(jA == qe) != 0 {
		goto nh
	}
	jC = aZ
ni:
	HW = m.G1
	if HW == 0 {
		goto nj
	}
nk:
	fk = jC
nl:
	HX = m.G1
	if base.B2i32(HX == 0)|base.B2i32(jA == 1) != 0 {
		goto nm
	}
	qg = fk
nn:
	H0 = m.G1
	if H0 == 0 {
		goto no
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Ia = m.G1
	if Ia == 1 {
		f = ak
		g = ag
		h = fi
		i = ai
		j = b4
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 43
		goto a
	}
	qk = qj
	goto eM
m9:
	HB = m.G2
	HC = m.G2
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	*(*int32)(unsafe.Add(a, uint32(HB))) = HD - 12
	HE = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(HE)))
	HF = *(*int32)(unsafe.Add(a, uint32(jy)))
	HG = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	HH = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	jz = HF
	aZ = HG
	qc = HH
	goto na
ay:
	H1 = m.G2
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)))
	*(*int32)(unsafe.Add(a, uint32(H2))) = qi
	H3 = m.G2
	H4 = m.G2
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = H5 + 4
	H6 = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(H6)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jz
	*(*int32)(unsafe.Add(a, uint32(jD)+4)) = qh
	*(*int32)(unsafe.Add(a, uint32(jD)+8)) = fj
	H7 = m.G2
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H9 + 12
	qj = 0
	goto ax
nb:
	HJ = m.G2
	HK = m.G2
	HL = *(*int32)(unsafe.Add(a, uint32(HK)))
	*(*int32)(unsafe.Add(a, uint32(HJ))) = HL - 4
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	jA = HO
	goto nc
nd:
	HQ = m.G0
	jB = HQ - 16
	m.G0 = jB
	*(*int32)(unsafe.Add(a, uint32(jB)+12)) = aZ
	qd = base.B2i32(aZ == 0)
	fj = jB
	goto ne
nf:
	if qd != 0 {
		goto az
	}
	if aZ&3 != 0 {
		goto az
	}
	HS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if HS&31 == 5 {
		fk = aZ
		goto nl
	}
az:
	goto ng
nh:
	m.StepsLeft = b - 1
	HU = Fn4447(m, aZ, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	HV = m.G1
	if HV == 1 {
		qh = aZ
		qi = 0
		goto ay
	}
	jC = HU
	goto ni
nj:
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = jC
	goto nk
nm:
	m.StepsLeft = b - 1
	HY = Fn5987(m, jz, fk)
	a = m.M
	b = m.StepsLeft
	qf = 1
	HZ = m.G1
	if HZ == qf {
		qh = fk
		qi = qf
		goto ay
	}
	qg = HY
	goto nn
no:
	m.G0 = fj + 16
	qj = qg
	goto ax
eO:
	ql = 1
	m.StepsLeft = b - 1
	Ic = Fn5919(m, c, 16918071, ql)
	a = m.M
	b = m.StepsLeft
	Id = m.G1
	if Id == ql {
		f = ak
		g = ag
		h = jE
		i = ai
		j = b4
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 44
		goto a
	}
	jF = Ic
	goto eP
eR:
	b5 = b4
	goto eS
eT:
	if b5 != 0 {
		dc = fl
		goto e2
	}
	fm = base.B2i32(d == 2)
	goto eU
eV:
	if fm != 0 {
		jT = fm
		goto eZ
	}
	db = 0
	Ii = m.G0
	jG = Ii - 16
	if d == db {
		goto x
	}
	if d&3 != 0 {
		goto x
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if Ij&31 != 20 {
		goto x
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(d+16)))
	jL = Ik
aA:
	fp = jL
	goto eW
x:
	if 44799 < uint32(d) {
		goto np
	}
	qm = 8
nq:
	fn = int32(uint32(d) >> (uint(qm) % 32))
	if fn == 0 {
		jK = db
		goto aB
	}
	Il = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(Il) <= uint32(fn) {
		jK = db
		goto aB
	}
	jH = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(jG)+12)) = jH
	qn = jH + 20
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(jH+16))))
	if Im&1 == 0 {
		goto nr
	}
	jI = qn
ns:
	qo = int32(uint32(fn) >> 9)
	Io = *(*int32)(unsafe.Add(a, uint32(jI)))
	if uint32(Io) <= uint32(qo) {
		fo = db
		goto aC
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(jI+4)))
	jJ = *(*int32)(unsafe.Add(a, uint32(Ip+qo<<2)))
	if jJ == 0 {
		fo = db
		goto aC
	}
	qp = jJ + 20
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+16))))
	if Iq&1 != 0 {
		goto nt
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(qp)))
	qq = Ir
nu:
	fo = qq + fn&511<<3 + 8
aC:
	*(*int32)(unsafe.Add(a, uint32(jG)+8)) = jG + 12
	if fo == 0 {
		goto nv
	}
	Is = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	jK = Is
aB:
	jL = jK
	goto aA
np:
	qm = 12
	goto nq
nr:
	In = *(*int32)(unsafe.Add(a, uint32(qn)))
	jI = In
	goto ns
nt:
	qq = qp
	goto nu
nv:
	jL = 0
	goto aA
eX:
	jM = 0
	Iu = m.G1
	if Iu == 2 {
		goto nw
	}
	jO = c
	a0 = fp
	qr = jM
nx:
	IC = m.G1
	if IC == 2 {
		goto ny
	}
	jP = jM
nz:
	IJ = m.G1
	if IJ == 0 {
		goto nA
	}
	qs = jM
	fq = qr
nB:
	IL = m.G1
	if IL == 0 {
		goto nC
	}
nD:
	IN = m.G1
	qt = 0
	if base.B2i32(IN == qt)|base.B2i32(jP == qt) != 0 {
		goto nE
	}
	jR = a0
nF:
	IQ = m.G1
	if IQ == 0 {
		goto nG
	}
nH:
	fr = jR
nI:
	IR = m.G1
	if base.B2i32(IR == 0)|base.B2i32(jP == 1) != 0 {
		goto nJ
	}
	qv = fr
nK:
	IU = m.G1
	if IU == 0 {
		goto nL
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	I4 = m.G1
	if I4 == 1 {
		f = ak
		g = ag
		h = fp
		i = ai
		j = b5
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 45
		goto a
	}
	qz = qy
	goto eY
nw:
	Iv = m.G2
	Iw = m.G2
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	*(*int32)(unsafe.Add(a, uint32(Iv))) = Ix - 12
	Iy = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(Iy)))
	Iz = *(*int32)(unsafe.Add(a, uint32(jN)))
	IA = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	IB = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	jO = Iz
	a0 = IA
	qr = IB
	goto nx
aE:
	IV = m.G2
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	*(*int32)(unsafe.Add(a, uint32(IW))) = qx
	IX = m.G2
	IY = m.G2
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	*(*int32)(unsafe.Add(a, uint32(IX))) = IZ + 4
	I0 = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(I0)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jO
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = qw
	*(*int32)(unsafe.Add(a, uint32(jS)+8)) = fq
	I1 = m.G2
	I2 = m.G2
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)))
	*(*int32)(unsafe.Add(a, uint32(I1))) = I3 + 12
	qy = 0
	goto aD
ny:
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF - 4
	IG = m.G2
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	II = *(*int32)(unsafe.Add(a, uint32(IH)))
	jP = II
	goto nz
nA:
	IK = m.G0
	jQ = IK - 16
	m.G0 = jQ
	*(*int32)(unsafe.Add(a, uint32(jQ)+12)) = a0
	qs = base.B2i32(a0 == 0)
	fq = jQ
	goto nB
nC:
	if qs != 0 {
		goto aF
	}
	if a0&3 != 0 {
		goto aF
	}
	IM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if IM&31 == 5 {
		fr = a0
		goto nI
	}
aF:
	goto nD
nE:
	m.StepsLeft = b - 1
	IO = Fn4447(m, a0, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	IP = m.G1
	if IP == 1 {
		qw = a0
		qx = 0
		goto aE
	}
	jR = IO
	goto nF
nG:
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = jR
	goto nH
nJ:
	m.StepsLeft = b - 1
	IS = Fn5987(m, jO, fr)
	a = m.M
	b = m.StepsLeft
	qu = 1
	IT = m.G1
	if IT == qu {
		qw = fr
		qx = qu
		goto aE
	}
	qv = IS
	goto nK
nL:
	m.G0 = fq + 16
	qy = qv
	goto aD
e0:
	m.StepsLeft = b - 1
	I6 = Fn5919(m, c, 16927969, 5)
	a = m.M
	b = m.StepsLeft
	I7 = m.G1
	if I7 == 1 {
		f = ak
		g = ag
		h = jT
		i = ai
		j = b5
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 46
		goto a
	}
	jU = I6
	goto e1
e3:
	dd = b5
	goto e4
e5:
	qA = I9
	goto e6
e7:
	Jb = m.G1
	if base.B2i32(Jb == 0)|base.B2i32(e == 47) != 0 {
		goto nM
	}
	qK = dc
nN:
	JM = m.G1
	if JM == 0 {
		goto nO
	}
	fw = qK
	fx = dd
nP:
	JZ = m.G1
	if base.B2i32(JZ == 0)|base.B2i32(e == 48) != 0 {
		goto nQ
	}
	kg = fw
nR:
	KB = m.G1
	if KB == 0 {
		av = kg
		aw = fx
		goto b
	}
	fA = kg
	qY = fx
	goto e8
nM:
	qB = 0
	Jc = m.G1
	if Jc == 2 {
		goto nS
	}
	jW = c
	de = aa
	jX = qB
nT:
	Jk = m.G1
	if Jk == 2 {
		goto nU
	}
	jY = qB
nV:
	Jr = m.G1
	if Jr == 0 {
		goto nW
	}
	fs = jW
nX:
	Jt = m.G1
	qC = 0
	if base.B2i32(Jt == qC)|base.B2i32(jY == qC) != 0 {
		goto nY
	}
nZ:
	Jv = m.G1
	if Jv == 0 {
		goto n0
	}
	ft = fs
n1:
	Jw = m.G1
	if Jw == 0 {
		goto n2
	}
	jZ = jX
n3:
	Jy = m.G1
	if base.B2i32(Jy == 0)|base.B2i32(jY == 1) != 0 {
		goto n4
	}
	qF = ft
n5:
	JB = m.G1
	if JB == 0 {
		goto n6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	JL = m.G1
	if JL == 1 {
		f = ak
		g = ag
		h = dc
		i = ai
		j = dd
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 47
		goto a
	}
	qK = qJ
	goto nN
nS:
	Jd = m.G2
	Je = m.G2
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	*(*int32)(unsafe.Add(a, uint32(Jd))) = Jf - 12
	Jg = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Jh = *(*int32)(unsafe.Add(a, uint32(jV)))
	Ji = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	Jj = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	jW = Jh
	de = Ji
	jX = Jj
	goto nT
aH:
	JC = m.G2
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	*(*int32)(unsafe.Add(a, uint32(JD))) = qI
	JE = m.G2
	JF = m.G2
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	*(*int32)(unsafe.Add(a, uint32(JE))) = JG + 4
	JH = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(JH)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = qG
	*(*int32)(unsafe.Add(a, uint32(j0)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(j0)+8)) = qH
	JI = m.G2
	JJ = m.G2
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = JK + 12
	qJ = 0
	goto aG
nU:
	Jl = m.G2
	Jm = m.G2
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	*(*int32)(unsafe.Add(a, uint32(Jl))) = Jn - 4
	Jo = m.G2
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	jY = Jq
	goto nV
nW:
	if de != 0 {
		ft = jW
		goto n1
	}
	Js = *(*int32)(unsafe.Add(a, _consts[23]))
	fs = Js
	goto nX
nY:
	qD = 0
	m.StepsLeft = b - 1
	Fn2345(m, fs, 16831967, qD)
	a = m.M
	b = m.StepsLeft
	Ju = m.G1
	if Ju == 1 {
		qG = fs
		qH = jX
		qI = qD
		goto aH
	}
	goto nZ
n0:
	base.Wasm_trap_unreachable()
	for {
	}
n2:
	m.StepsLeft = b - 1
	Jx = Fn8202(m, de)
	a = m.M
	b = m.StepsLeft
	jZ = Jx
	goto n3
n4:
	m.StepsLeft = b - 1
	Jz = Fn5919(m, ft, de, jZ)
	a = m.M
	b = m.StepsLeft
	qE = 1
	JA = m.G1
	if JA == qE {
		qG = ft
		qH = jZ
		qI = qE
		goto aH
	}
	qF = Jz
	goto n5
n6:
	qJ = qF
	goto aG
nO:
	m.StepsLeft = b - 1
	j1 = Fn6298(m, 42)
	a = m.M
	b = m.StepsLeft
	j2 = base.B2i32(d == 2)
	if d == 2 {
		av = j1
		aw = j2
		goto b
	}
	JN = base.B2i32(j1 == d)
	if j1 == d {
		av = JN
		aw = j2
		goto b
	}
	df = 0
	JO = m.G0
	j3 = JO - 16
	if d == df {
		goto y
	}
	if d&3 != 0 {
		goto y
	}
	JP = *(*int32)(unsafe.Add(a, uint32(d)))
	if JP&31 != 20 {
		goto y
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j8 = JQ
aI:
	fw = j8
	fx = j2
	goto nP
y:
	if 44799 < uint32(d) {
		goto n7
	}
	qL = 8
n8:
	fu = int32(uint32(d) >> (uint(qL) % 32))
	if fu == 0 {
		j7 = df
		goto aJ
	}
	JR = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(JR) <= uint32(fu) {
		j7 = df
		goto aJ
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(j3)+12)) = j4
	qM = j4 + 20
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(j4+16))))
	if JS&1 == 0 {
		goto n9
	}
	j5 = qM
oa:
	qN = int32(uint32(fu) >> 9)
	JU = *(*int32)(unsafe.Add(a, uint32(j5)))
	if uint32(JU) <= uint32(qN) {
		fv = df
		goto aK
	}
	JV = *(*int32)(unsafe.Add(a, uint32(j5+4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(JV+qN<<2)))
	if j6 == 0 {
		fv = df
		goto aK
	}
	qO = j6 + 20
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(j6+16))))
	if JW&1 != 0 {
		goto ob
	}
	JX = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = JX
oc:
	fv = qP + fu&511<<3 + 8
aK:
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = j3 + 12
	if fv == 0 {
		goto od
	}
	JY = *(*int32)(unsafe.Add(a, uint32(fv+4)))
	j7 = JY
aJ:
	j8 = j7
	goto aI
n7:
	qL = 12
	goto n8
n9:
	JT = *(*int32)(unsafe.Add(a, uint32(qM)))
	j5 = JT
	goto oa
ob:
	qP = qO
	goto oc
od:
	j8 = 0
	goto aI
nQ:
	j9 = 0
	J0 = m.G1
	if J0 == 2 {
		goto oe
	}
	kb = c
	a1 = fw
	qQ = j9
of:
	J8 = m.G1
	if J8 == 2 {
		goto og
	}
	kc = j9
oh:
	Kf = m.G1
	if Kf == 0 {
		goto oi
	}
	qR = j9
	fy = qQ
oj:
	Kh = m.G1
	if Kh == 0 {
		goto ok
	}
ol:
	Kj = m.G1
	qS = 0
	if base.B2i32(Kj == qS)|base.B2i32(kc == qS) != 0 {
		goto om
	}
	ke = a1
on:
	Km = m.G1
	if Km == 0 {
		goto oo
	}
op:
	fz = ke
oq:
	Kn = m.G1
	if base.B2i32(Kn == 0)|base.B2i32(kc == 1) != 0 {
		goto or
	}
	qU = fz
os:
	Kq = m.G1
	if Kq == 0 {
		goto ot
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	KA = m.G1
	if KA == 1 {
		f = ak
		g = ag
		h = fw
		i = ai
		j = fx
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 48
		goto a
	}
	kg = qX
	goto nR
oe:
	J1 = m.G2
	J2 = m.G2
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)))
	*(*int32)(unsafe.Add(a, uint32(J1))) = J3 - 12
	J4 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(J4)))
	J5 = *(*int32)(unsafe.Add(a, uint32(ka)))
	J6 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	J7 = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	kb = J5
	a1 = J6
	qQ = J7
	goto of
aM:
	Kr = m.G2
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)))
	*(*int32)(unsafe.Add(a, uint32(Ks))) = qW
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv + 4
	Kw = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kb
	*(*int32)(unsafe.Add(a, uint32(kf)+4)) = qV
	*(*int32)(unsafe.Add(a, uint32(kf)+8)) = fy
	Kx = m.G2
	Ky = m.G2
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(Kx))) = Kz + 12
	qX = 0
	goto aL
og:
	J9 = m.G2
	Ka = m.G2
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)))
	*(*int32)(unsafe.Add(a, uint32(J9))) = Kb - 4
	Kc = m.G2
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)))
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	kc = Ke
	goto oh
oi:
	Kg = m.G0
	kd = Kg - 16
	m.G0 = kd
	*(*int32)(unsafe.Add(a, uint32(kd)+12)) = a1
	qR = base.B2i32(a1 == 0)
	fy = kd
	goto oj
ok:
	if qR != 0 {
		goto aN
	}
	if a1&3 != 0 {
		goto aN
	}
	Ki = *(*int32)(unsafe.Add(a, uint32(a1)))
	if Ki&31 == 5 {
		fz = a1
		goto oq
	}
aN:
	goto ol
om:
	m.StepsLeft = b - 1
	Kk = Fn4447(m, a1, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	Kl = m.G1
	if Kl == 1 {
		qV = a1
		qW = 0
		goto aM
	}
	ke = Kk
	goto on
oo:
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = ke
	goto op
or:
	m.StepsLeft = b - 1
	Ko = Fn5987(m, kb, fz)
	a = m.M
	b = m.StepsLeft
	qT = 1
	Kp = m.G1
	if Kp == qT {
		qV = fz
		qW = qT
		goto aM
	}
	qU = Ko
	goto os
ot:
	m.G0 = fy + 16
	qX = qU
	goto aL
e9:
	b6 = qY
	goto fa
fb:
	if b6 != 0 {
		fG = fA
		re = b6
		goto fq
	}
	m.StepsLeft = b - 1
	KE = Fn6298(m, 134)
	a = m.M
	b = m.StepsLeft
	dg = base.B2i32(KE == d)
	goto fc
fd:
	qZ = KF
	goto fe
ff:
	KG = m.G1
	if base.B2i32(KG == 0)|base.B2i32(e == 49) != 0 {
		goto ou
	}
	dh = dg
ov:
	KJ = m.G1
	if KJ == 0 {
		goto ow
	}
	dj = b6
ox:
	KW = m.G1
	if base.B2i32(KW == 0)|base.B2i32(e == 50) != 0 {
		goto oy
	}
	ku = dh
oz:
	Ly = m.G1
	if Ly == 0 {
		av = ku
		aw = dj
		goto b
	}
	rd = ku
	b7 = dj
	goto fg
ou:
	m.StepsLeft = b - 1
	KH = Fn5919(m, c, 16928996, 2)
	a = m.M
	b = m.StepsLeft
	KI = m.G1
	if KI == 1 {
		f = ak
		g = ag
		h = dg
		i = ai
		j = b6
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 49
		goto a
	}
	dh = KH
	goto ov
ow:
	KK = base.B2i32(d == 2)
	if d == 2 {
		av = dh
		aw = KK
		goto b
	}
	di = 0
	KL = m.G0
	kh = KL - 16
	if d == di {
		goto z
	}
	if d&3 != 0 {
		goto z
	}
	KM = *(*int32)(unsafe.Add(a, uint32(d)))
	if KM&31 != 20 {
		goto z
	}
	KN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	km = KN
aO:
	dj = km
	goto ox
z:
	if 44799 < uint32(d) {
		goto oA
	}
	q0 = 8
oB:
	fB = int32(uint32(d) >> (uint(q0) % 32))
	if fB == 0 {
		kl = di
		goto aP
	}
	KO = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(KO) <= uint32(fB) {
		kl = di
		goto aP
	}
	ki = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(kh)+12)) = ki
	q1 = ki + 20
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(ki+16))))
	if KP&1 == 0 {
		goto oC
	}
	kj = q1
oD:
	q2 = int32(uint32(fB) >> 9)
	KR = *(*int32)(unsafe.Add(a, uint32(kj)))
	if uint32(KR) <= uint32(q2) {
		fC = di
		goto aQ
	}
	KS = *(*int32)(unsafe.Add(a, uint32(kj+4)))
	kk = *(*int32)(unsafe.Add(a, uint32(KS+q2<<2)))
	if kk == 0 {
		fC = di
		goto aQ
	}
	q3 = kk + 20
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(kk+16))))
	if KT&1 != 0 {
		goto oE
	}
	KU = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = KU
oF:
	fC = q4 + fB&511<<3 + 8
aQ:
	*(*int32)(unsafe.Add(a, uint32(kh)+8)) = kh + 12
	if fC == 0 {
		goto oG
	}
	KV = *(*int32)(unsafe.Add(a, uint32(fC+4)))
	kl = KV
aP:
	km = kl
	goto aO
oA:
	q0 = 12
	goto oB
oC:
	KQ = *(*int32)(unsafe.Add(a, uint32(q1)))
	kj = KQ
	goto oD
oE:
	q4 = q3
	goto oF
oG:
	km = 0
	goto aO
oy:
	kn = 0
	KX = m.G1
	if KX == 2 {
		goto oH
	}
	kp = dh
	a2 = dj
	q5 = kn
oI:
	K5 = m.G1
	if K5 == 2 {
		goto oJ
	}
	kq = kn
oK:
	Lc = m.G1
	if Lc == 0 {
		goto oL
	}
	q6 = kn
	fD = q5
oM:
	Le = m.G1
	if Le == 0 {
		goto oN
	}
oO:
	Lg = m.G1
	q7 = 0
	if base.B2i32(Lg == q7)|base.B2i32(kq == q7) != 0 {
		goto oP
	}
	ks = a2
oQ:
	Lj = m.G1
	if Lj == 0 {
		goto oR
	}
oS:
	fE = ks
oT:
	Lk = m.G1
	if base.B2i32(Lk == 0)|base.B2i32(kq == 1) != 0 {
		goto oU
	}
	q9 = fE
oV:
	Ln = m.G1
	if Ln == 0 {
		goto oW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Lx = m.G1
	if Lx == 1 {
		f = ak
		g = ag
		h = dh
		i = ai
		j = dj
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 50
		goto a
	}
	ku = rc
	goto oz
oH:
	KY = m.G2
	KZ = m.G2
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	*(*int32)(unsafe.Add(a, uint32(KY))) = K0 - 12
	K1 = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(K1)))
	K2 = *(*int32)(unsafe.Add(a, uint32(ko)))
	K3 = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	K4 = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	kp = K2
	a2 = K3
	q5 = K4
	goto oI
aS:
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Lp))) = rb
	Lq = m.G2
	Lr = m.G2
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	*(*int32)(unsafe.Add(a, uint32(Lq))) = Ls + 4
	Lt = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(Lt)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kp
	*(*int32)(unsafe.Add(a, uint32(kt)+4)) = ra
	*(*int32)(unsafe.Add(a, uint32(kt)+8)) = fD
	Lu = m.G2
	Lv = m.G2
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)))
	*(*int32)(unsafe.Add(a, uint32(Lu))) = Lw + 12
	rc = 0
	goto aR
oJ:
	K6 = m.G2
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8 - 4
	K9 = m.G2
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	kq = Lb
	goto oK
oL:
	Ld = m.G0
	kr = Ld - 16
	m.G0 = kr
	*(*int32)(unsafe.Add(a, uint32(kr)+12)) = a2
	q6 = base.B2i32(a2 == 0)
	fD = kr
	goto oM
oN:
	if q6 != 0 {
		goto aT
	}
	if a2&3 != 0 {
		goto aT
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if Lf&31 == 5 {
		fE = a2
		goto oT
	}
aT:
	goto oO
oP:
	m.StepsLeft = b - 1
	Lh = Fn4447(m, a2, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	Li = m.G1
	if Li == 1 {
		ra = a2
		rb = 0
		goto aS
	}
	ks = Lh
	goto oQ
oR:
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = ks
	goto oS
oU:
	m.StepsLeft = b - 1
	Ll = Fn5987(m, kp, fE)
	a = m.M
	b = m.StepsLeft
	q8 = 1
	Lm = m.G1
	if Lm == q8 {
		ra = fE
		rb = q8
		goto aS
	}
	q9 = Ll
	goto oV
oW:
	m.G0 = fD + 16
	rc = q9
	goto aR
fh:
	fF = rd
	goto fi
fj:
	if fF != 0 {
		kv = fF
		goto fn
	}
	LB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dk = LB - 2
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn5915(m, c, dk)
	a = m.M
	b = m.StepsLeft
	LD = m.G1
	if LD == 1 {
		f = ak
		g = ag
		h = dk
		i = ai
		j = b7
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 51
		goto a
	}
	goto fm
fo:
	m.StepsLeft = b - 1
	LG = Fn5919(m, c, 16928996, 2)
	a = m.M
	b = m.StepsLeft
	LH = m.G1
	if LH == 1 {
		f = ak
		g = ag
		h = kv
		i = ai
		j = b7
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 52
		goto a
	}
	kw = LG
	goto fp
fr:
	a3 = re
	goto fs
ft:
	if a3 != 0 {
		dq = fG
		ru = a3
		goto fF
	}
	m.StepsLeft = b - 1
	LL = Fn6298(m, 38)
	a = m.M
	b = m.StepsLeft
	dl = base.B2i32(LL != d)
	goto fu
fv:
	rf = LM
	goto fw
fx:
	LN = m.G1
	if LN == 0 {
		goto oX
	}
	dm = dl
oY:
	LP = m.G1
	if base.B2i32(LP == 0)|base.B2i32(e == 53) != 0 {
		goto oZ
	}
o0:
	LR = m.G1
	if LR == 0 {
		av = dm
		aw = a3
		goto b
	}
	kx = dm
o1:
	LS = m.G1
	if base.B2i32(LS == 0)|base.B2i32(e == 54) != 0 {
		goto o2
	}
	ky = kx
o3:
	LV = m.G1
	if LV == 0 {
		av = ky
		aw = a3
		goto b
	}
	kz = ky
	goto fy
oX:
	if ab != 0 {
		kx = dl
		goto o1
	}
	LO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dm = LO - 2
	goto oY
oZ:
	m.StepsLeft = b - 1
	Fn5915(m, c, dm)
	a = m.M
	b = m.StepsLeft
	LQ = m.G1
	if LQ == 1 {
		f = ak
		g = ag
		h = dm
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 53
		goto a
	}
	goto o0
o2:
	m.StepsLeft = b - 1
	LT = Fn5919(m, c, 16927971, 3)
	a = m.M
	b = m.StepsLeft
	LU = m.G1
	if LU == 1 {
		f = ak
		g = ag
		h = kx
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 54
		goto a
	}
	ky = LT
	goto o3
fz:
	rg = 1
	m.StepsLeft = b - 1
	LX = Fn5919(m, c, 16945691, rg)
	a = m.M
	b = m.StepsLeft
	LY = m.G1
	if LY == rg {
		f = ak
		g = ag
		h = kz
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 55
		goto a
	}
	dn = LX
	goto fA
fB:
	L0 = base.B2i32(d == 2)
	if d == 2 {
		av = dn
		aw = L0
		goto b
	}
	do = 0
	L2 = m.G0
	kA = L2 - 16
	if d == do {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	L6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if L6&31 != 20 {
		goto A
	}
	L9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	kF = L9
aU:
	dp = kF
	goto fC
A:
	if 44799 < uint32(d) {
		goto o4
	}
	rh = 8
o5:
	fH = int32(uint32(d) >> (uint(rh) % 32))
	if fH == 0 {
		kE = do
		goto aV
	}
	Ma = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(Ma) <= uint32(fH) {
		kE = do
		goto aV
	}
	kB = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(kA)+12)) = kB
	ri = kB + 20
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(kB+16))))
	if Mb&1 == 0 {
		goto o6
	}
	kC = ri
o7:
	rj = int32(uint32(fH) >> 9)
	Md = *(*int32)(unsafe.Add(a, uint32(kC)))
	if uint32(Md) <= uint32(rj) {
		fI = do
		goto aW
	}
	Me = *(*int32)(unsafe.Add(a, uint32(kC+4)))
	kD = *(*int32)(unsafe.Add(a, uint32(Me+rj<<2)))
	if kD == 0 {
		fI = do
		goto aW
	}
	rk = kD + 20
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(kD+16))))
	if Mf&1 != 0 {
		goto o8
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = Mg
o9:
	fI = rl + fH&511<<3 + 8
aW:
	*(*int32)(unsafe.Add(a, uint32(kA)+8)) = kA + 12
	if fI == 0 {
		goto pa
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(fI+4)))
	kE = Mh
aV:
	kF = kE
	goto aU
o4:
	rh = 12
	goto o5
o6:
	Mc = *(*int32)(unsafe.Add(a, uint32(ri)))
	kC = Mc
	goto o7
o8:
	rl = rk
	goto o9
pa:
	kF = 0
	goto aU
fD:
	kG = 0
	Mj = m.G1
	if Mj == 2 {
		goto pb
	}
	kI = dn
	a4 = dp
	rm = kG
pc:
	Mr = m.G1
	if Mr == 2 {
		goto pd
	}
	kJ = kG
pe:
	My = m.G1
	if My == 0 {
		goto pf
	}
	rn = kG
	fJ = rm
pg:
	MA = m.G1
	if MA == 0 {
		goto ph
	}
pi:
	MC = m.G1
	ro = 0
	if base.B2i32(MC == ro)|base.B2i32(kJ == ro) != 0 {
		goto pj
	}
	kL = a4
pk:
	MF = m.G1
	if MF == 0 {
		goto pl
	}
pm:
	fK = kL
pn:
	MG = m.G1
	if base.B2i32(MG == 0)|base.B2i32(kJ == 1) != 0 {
		goto po
	}
	rq = fK
pp:
	MJ = m.G1
	if MJ == 0 {
		goto pq
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	MT = m.G1
	if MT == 1 {
		f = ak
		g = ag
		h = dn
		i = ai
		j = dp
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 56
		goto a
	}
	kN = rt
	goto fE
pb:
	Mk = m.G2
	Ml = m.G2
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)))
	*(*int32)(unsafe.Add(a, uint32(Mk))) = Mm - 12
	Mn = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(Mn)))
	Mo = *(*int32)(unsafe.Add(a, uint32(kH)))
	Mp = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	Mq = *(*int32)(unsafe.Add(a, uint32(kH)+8))
	kI = Mo
	a4 = Mp
	rm = Mq
	goto pc
aY:
	MK = m.G2
	ML = *(*int32)(unsafe.Add(a, uint32(MK)))
	*(*int32)(unsafe.Add(a, uint32(ML))) = rs
	MM = m.G2
	MN = m.G2
	MO = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(MM))) = MO + 4
	MP = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(MP)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kI
	*(*int32)(unsafe.Add(a, uint32(kM)+4)) = rr
	*(*int32)(unsafe.Add(a, uint32(kM)+8)) = fJ
	MQ = m.G2
	MR = m.G2
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = MS + 12
	rt = 0
	goto aX
pd:
	Ms = m.G2
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Ms))) = Mu - 4
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	kJ = Mx
	goto pe
pf:
	Mz = m.G0
	kK = Mz - 16
	m.G0 = kK
	*(*int32)(unsafe.Add(a, uint32(kK)+12)) = a4
	rn = base.B2i32(a4 == 0)
	fJ = kK
	goto pg
ph:
	if rn != 0 {
		goto aZ
	}
	if a4&3 != 0 {
		goto aZ
	}
	MB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if MB&31 == 5 {
		fK = a4
		goto pn
	}
aZ:
	goto pi
pj:
	m.StepsLeft = b - 1
	MD = Fn4447(m, a4, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ME = m.G1
	if ME == 1 {
		rr = a4
		rs = 0
		goto aY
	}
	kL = MD
	goto pk
pl:
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = kL
	goto pm
po:
	m.StepsLeft = b - 1
	MH = Fn5987(m, kI, fK)
	a = m.M
	b = m.StepsLeft
	rp = 1
	MI = m.G1
	if MI == rp {
		rr = fK
		rs = rp
		goto aY
	}
	rq = MH
	goto pp
pq:
	m.G0 = fJ + 16
	rt = rq
	goto aX
fG:
	bN = ru
	goto fH
fI:
	rv = MV
	goto fJ
fK:
	MX = m.G1
	if base.B2i32(MX == 0)|base.B2i32(e == 57) != 0 {
		goto pr
	}
	kO = dq
ps:
	M0 = m.G1
	if M0 == 0 {
		av = kO
		aw = bN
		goto b
	}
	fL = kO
	goto fL
pr:
	m.StepsLeft = b - 1
	MY = Fn5919(m, c, 16835939, 5)
	a = m.M
	b = m.StepsLeft
	MZ = m.G1
	if MZ == 1 {
		f = ak
		g = ag
		h = dq
		i = ai
		j = bN
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 57
		goto a
	}
	kO = MY
	goto ps
fM:
	rw = base.B2i32(fL != V)
	if fL != V {
		av = rw
		aw = bN
		goto b
	}
	kP = rw
	goto fN
fO:
	m.StepsLeft = b - 1
	M3 = Fn5919(m, c, 16835945, 4)
	a = m.M
	b = m.StepsLeft
	M4 = m.G1
	if M4 == 1 {
		f = ak
		g = ag
		h = kP
		i = ai
		j = bN
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 58
		goto a
	}
	rx = M3
	goto fP
fQ:
	ry = *(*int32)(unsafe.Add(a, uint32(E)))
	rz = 0
	rA = base.B2i32(ry&8192 == rz)
	if rA == rz {
		goto pt
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(S)))
	rB = M6
pu:
	dr = base.B2i32(rB-1 <= ag)
	fM = rA
	goto fR
pt:
	rB = int32(uint32(ry)>>15) & 127
	goto pu
fS:
	rC = M7
	goto fT
fU:
	M8 = m.G1
	if base.B2i32(M8 == 0)|base.B2i32(e == 59) != 0 {
		goto pv
	}
	rD = dr
pw:
	kQ = rD
	goto fV
pv:
	m.StepsLeft = b - 1
	M9 = Fn5919(m, c, 16957001, 2)
	a = m.M
	b = m.StepsLeft
	Na = m.G1
	if Na == 1 {
		f = ak
		g = ag
		h = dr
		i = ai
		j = fM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 59
		goto a
	}
	rD = M9
	goto pw
fW:
	bf = ak
	aN = ag + 1
	oU = kQ
	c2 = ai + 4
	eM = fM
	oV = d
	bg = am
	aV = al
	goto dE
fX:
	m.StepsLeft = b - 1
	Fn2372(m, ds, 16872902)
	a = m.M
	b = m.StepsLeft
	Nd = m.G1
	if Nd == 1 {
		f = ds
		g = fN
		h = fO
		i = fP
		j = fQ
		k = fR
		l = fS
		n = fT
		o = fU
		p = fV
		q = fW
		r = fX
		s = fY
		t = fZ
		u = f0
		v = f1
		w = f2
		x = f3
		y = f4
		z = f5
		A = f6
		B = f7
		C = f8
		D = 60
		goto a
	}
	goto fY
fZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5187(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, nV, nW, nX, nY, nZ, aa, n0, n1, n2, n3, n4, n5, n6, n7, ab int32
	var ie, br, ig, ih, ii, ij, ik, n8, n9, oa, ob, oc, od, oe, c, of int32
	var og, il, oh, oi, eB, im, in, io, ip, ci, cj, aZ, a3, a4, r, oj int32
	var iq, ok, ir, eC, is, ol, om, ck, eD, on, oo, eE, it, op, iu, oq int32
	var or, cl, iv, iw, os, ix, cm, eF, ot, iy, bs, ou, ov, ow, ox, oy int32
	var a5, oz, oA, oB, oC, oD, oE, cn, eG, eH, eI, eJ, iz, oF, oG, oH int32
	var oI, oJ, oK, oL, iA, oM, oN, eK, oO, iB, oP, oQ, iC, oR, oS, oT int32
	var oU, oV, oW, oX, a6, oY, oZ, o0, iD, o1, eL, o2, iE, iF, o3, co int32
	var iG, iH, o4, eM, o5, eN, eO, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var eP, eQ, iR, eR, ai, aq, o6, o7, o8, eS, iS, aH, ar, aN, o9, pa int32
	var iT, pb, N, pc, eT, pd, pe, iU, iV, iW, pf, cp, pg, ph, pi, cq int32
	var pj, pk, cr, pl, iX, pm, pn, cs, po, iY, pp, pq, bt, pr, ps, iZ int32
	var i0, eU, eV, pt, i1, ct, eW, bu, pu, cu, cv, bv, i2, i3, i4, i5 int32
	var i6, pv, ac, a7, ad, eX, y, O, S, pw, eY, px, i7, py, pz, i8 int32
	var i9, ja, jb, bw, bx, pA, jc, pB, pC, pD, pE, pF, pG, pH, pI, cw int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, jd, je, pR, pS, jf, pT, pU, pV int32
	var pW, pX, pY, jg, pZ, p0, p1, p2, p3, jh, p4, eZ, p5, ji, jj, jk int32
	var p6, by, p7, jl, p8, p9, qa, qb, qc, qd, qe, qf, cx, qg, qh, qi int32
	var qj, qk, ql, qm, qn, jm, jn, qo, qp, jo, qq, qr, qs, qt, qu, qv int32
	var jp, qw, qx, qy, qz, qA, jq, qB, e0, qC, jr, js, jt, qD, qE, ju int32
	var e1, jv, qF, qG, cy, qH, qI, e2, jw, qJ, jx, qK, qL, cz, jy, jz int32
	var qM, jA, cA, e3, qN, bz, qO, qP, qQ, qR, qS, a8, qT, qU, qV, qW int32
	var qX, qY, cB, e4, e5, e6, e7, jB, qZ, q0, q1, q2, q3, q4, q5, jC int32
	var q6, q7, e8, q8, jD, q9, ra, jE, rb, rc, rd, re, rf, rg, rh, a9 int32
	var ri, rj, rk, jF, rl, e9, rm, jG, aO, rn, ro, jH, jI, jJ, jK, cC int32
	var cD, jL, rp, rq, cE, aD, rr, cF, rs, rt, ru, rv, rw, cG, rx, ry int32
	var rz, jM, jN, jO, rA, rB, rC, rD, rE, rF, rG, fa, rH, rI, fb, jP int32
	var rJ, cH, cI, fc, rK, jQ, rL, rM, aP, rN, fd, rO, rP, rQ, jR, rR int32
	var rS, jS, jT, jU, rT, rU, rV, rW, rX, rY, cJ, rZ, r0, r1, jV, r2 int32
	var as, r3, r4, r5, P, r6, fe, r7, r8, jW, jX, jY, r9, cK, sa, sb int32
	var sc, cL, sd, se, cM, sf, jZ, sg, sh, cN, si, j0, sj, sk, bA, sl int32
	var sm, j1, j2, ff, fg, sn, j3, j4, cO, bB, so, j5, j6, sp, G, at int32
	var bC, z, A, sq, fh, j7, sr, ss, bD, ba, st, j8, su, sv, sw, fi int32
	var sx, cP, sy, fj, sz, sA, sB, sC, sD, cQ, sE, sF, sG, sH, cR, fk int32
	var fl, fm, sI, sJ, sK, sL, sM, sN, sO, sP, j9, ka, sQ, sR, kb, sS int32
	var sT, sU, sV, sW, sX, sY, cS, sZ, s0, s1, kc, s2, bE, s3, fn, kd int32
	var aQ, bF, s4, ke, s5, s6, bG, s7, kf, s8, s9, ta, fo, tb, cT, tc int32
	var fp, td, te, tf, tg, th, cU, ti, tj, tk, tl, cV, fq, fr, fs, tm int32
	var tn, to, tp, tq, tr, ts, tt, kg, kh, tu, tv, ki, tw, tx, ty, tz int32
	var tA, tB, tC, cW, tD, tE, tF, kj, tG, bb, tH, ft, fu, kk, kl, bc int32
	var bH, tI, tJ, km, fv, kn, tK, tL, cX, tM, tN, fw, ko, tO, kp, tP int32
	var tQ, cY, kq, kr, tR, ks, cZ, fx, tS, bI, tT, tU, tV, tW, tX, bd int32
	var tY, tZ, t0, t1, t2, t3, c0, fy, fz, fA, fB, kt, t4, t5, t6, t7 int32
	var t8, t9, ua, ku, ub, uc, fC, ud, kv, ue, uf, kw, ug, uh, ui, uj int32
	var uk, ul, um, be, un, uo, up, kx, uq, fD, ur, ky, kz, us, c1, ut int32
	var fE, kA, fF, fG, fH, fI, c2, fJ, uu, uv, uw, fK, ux, fL, c3, fM int32
	var fN, uy, kB, aI, kC, aJ, bf, uz, kD, uA, uB, bJ, uC, kE, uD, uE int32
	var uF, fO, uG, c4, uH, fP, uI, uJ, uK, uL, uM, c5, uN, uO, uP, uQ int32
	var c6, fQ, fR, fS, uR, uS, uT, uU, uV, uW, uX, uY, kF, kG, uZ, u0 int32
	var kH, u1, u2, u3, u4, u5, u6, u7, c7, u8, u9, va, kI, vb, a0, vc int32
	var c8, vd, kJ, c9, fT, da, db, ve, kK, kL, T, kM, aj, fU, vf, vg int32
	var kN, fV, kO, vh, vi, dc, vj, vk, fW, kP, vl, kQ, vm, vn, dd, kR int32
	var kS, vo, kT, de, fX, vp, bK, vq, vr, vs, vt, vu, bg, vv, vw, vx int32
	var vy, vz, vA, df, fY, fZ, f0, f1, kU, vB, vC, vD, vE, vF, vG, vH int32
	var kV, vI, vJ, f2, vK, kW, vL, vM, kX, vN, vO, vP, vQ, vR, vS, vT int32
	var bh, vU, vV, vW, kY, vX, f3, vY, kZ, k0, k1, k2, dg, f4, ae, U int32
	var vZ, bL, v0, k3, v1, v2, H, v3, v4, v5, J, v6, f5, v7, v8, k4 int32
	var v9, wa, dh, wb, wc, wd, di, we, wf, dj, wg, k5, wh, wi, bM, wj int32
	var k6, wk, wl, dk, wm, bN, dl, wn, k7, k8, k9, dm, wo, bO, wp, la int32
	var wq, wr, f6, ws, lb, lc, ld, wt, le, lf, dn, do, wu, dp, wv, ww int32
	var lg, f7, lh, wx, wy, dq, wz, wA, f8, li, wB, lj, wC, wD, dr, lk int32
	var ll, wE, lm, ds, f9, wF, bP, wG, wH, wI, wJ, wK, bi, wL, wM, wN int32
	var wO, wP, wQ, dt, ga, gb, gc, gd, ln, wR, wS, wT, wU, wV, wW, wX int32
	var lo, wY, wZ, ge, w0, lp, w1, w2, lq, w3, w4, w5, w6, w7, w8, w9 int32
	var bj, xa, xb, xc, lr, xd, gf, xe, gg, ls, xf, lt, gh, gi, xg, lu int32
	var lv, lw, lx, ly, gj, gk, lz, gl, ak, au, xh, xi, xj, gm, lA, aK int32
	var av, aR, xk, xl, xm, Q, xn, gn, xo, xp, lB, lC, lD, xq, du, xr int32
	var xs, xt, dv, xu, xv, dw, xw, lE, xx, xy, dx, xz, lF, xA, xB, bQ int32
	var xC, xD, lG, lH, gp, gq, xE, lI, dy, gr, bR, xF, dz, dA, bS, lJ int32
	var lK, lL, lM, lN, xG, gs, gt, gu, gv, dB, gw, dC, xH, xI, xJ, gx int32
	var xK, lO, lP, gy, gz, aS, gA, gB, xL, xM, lQ, bT, dD, xN, lR, gC int32
	var xO, lS, gD, gE, dE, xP, xQ, xR, lT, lU, gF, gG, gH, aT, gI, xS int32
	var xT, lV, bU, dF, xU, lW, gJ, xV, lX, lY, dG, dH, xW, xX, xY, lZ int32
	var aU, gK, gL, gM, l1, gN, xZ, x0, l2, bV, dI, x1, l3, gO, x2, l4 int32
	var l5, dJ, dK, x3, x4, x5, l6, l7, gP, gQ, aV, gR, gS, x6, x7, l8 int32
	var bW, dL, x8, l9, gT, x9, ma, mb, dM, dN, ya, yb, yc, al, bX, aE int32
	var aF, aw, V, am, yd, bY, ye, mc, yf, yg, bZ, yh, md, yi, yj, yk int32
	var gU, yl, dO, ym, gV, yn, yo, yp, yq, yr, dP, ys, yt, yu, yv, dQ int32
	var gW, gX, gY, yw, yx, yy, yz, yA, yB, yC, yD, me, mf, yE, yF, mg int32
	var yG, yH, yI, yJ, yK, yL, yM, dR, yN, yO, yP, mh, yQ, a1, yR, gZ int32
	var mi, mj, mk, ml, dS, yS, yT, b0, yU, dT, yV, yW, yX, yY, yZ, dU int32
	var y0, y1, y2, y3, a2, mm, mn, mo, y4, y5, y6, y7, y8, y9, za, mp int32
	var zb, zc, g0, mq, b1, zd, ze, g1, dV, g2, g3, zf, mr, zg, zh, dW int32
	var zi, ms, zj, zk, g4, zl, zm, zn, zo, zp, zq, dX, zr, zs, zt, mt int32
	var zu, g5, zv, dY, zw, zx, zy, L, b2, bk, zz, zA, mu, g6, mv, zB int32
	var zC, dZ, zD, mw, mx, ax, d0, my, af, W, d1, zE, d2, zF, mz, zG int32
	var zH, K, zI, zJ, zK, I, zL, g7, zM, zN, zO, zP, d3, zQ, zR, zS int32
	var d4, zT, d5, zU, mA, zV, zW, b3, zX, mB, zY, zZ, d6, z0, d7, b4 int32
	var z1, mC, mD, mE, d8, b5, z2, d9, z3, mF, z4, z5, g8, z6, b6, b7 int32
	var g9, b8, z7, ea, z8, z9, mG, ha, mH, Aa, Ab, eb, Ac, Ad, hb, mI int32
	var Ae, mJ, Af, Ag, ec, mK, mL, Ah, mM, ed, hc, Ai, b9, Aj, Ak, Al int32
	var Am, An, bl, Ao, Ap, Aq, Ar, As, At, ee, hd, he, hf, hg, mN, Au int32
	var Av, Aw, Ax, Ay, Az, AA, mO, AB, AC, hh, AD, mP, AE, AF, mQ, AG int32
	var AH, AI, AJ, AK, AL, AM, bm, AN, AO, AP, mR, AQ, hi, AR, hj, hk int32
	var AS, mS, ef, hl, AT, mT, mU, mV, mW, mX, mY, hm, hn, mZ, ho, an int32
	var ay, AU, AV, AW, hp, m0, aL, az, aW, AX, AY, AZ, R, A0, hq, A1 int32
	var A2, m1, m2, m3, A3, eg, A4, A5, A6, eh, A7, ei, A8, m4, A9, Ba int32
	var ej, Bb, m5, Bc, Bd, ca, Be, Bf, m6, m7, hr, hs, Bg, m8, ek, ht int32
	var cb, Bh, el, em, cc, m9, na, nb, nc, nd, Bi, hu, hv, hw, en, hx int32
	var eo, hy, Bj, Bk, Bl, hz, Bm, ne, nf, hA, hB, hC, hD, aX, Bn, Bo int32
	var ng, cd, ep, Bp, nh, hE, Bq, ni, nj, eq, er, Br, Bs, Bt, nk, nl int32
	var hF, hG, aY, hH, hI, Bu, Bv, nm, ce, es, Bw, nn, hJ, Bx, no, np int32
	var et, eu, By, Bz, BA, hK, nq, nr, ns, nt, nu, nv, BB, BC, hL, nw int32
	var BD, nx, BE, BF, ev, BG, ny, ew, BH, cf, BI, BJ, BK, BL, BM, bn int32
	var BN, BO, BP, BQ, BR, BS, ex, hM, hN, hO, hP, nz, BT, BU, BV, BW int32
	var BX, BY, BZ, nA, B0, B1, hQ, B2, nB, B3, B4, nC, B5, B6, B7, B8 int32
	var B9, Ca, Cb, bo, Cc, Cd, Ce, nD, Cf, nE, x, Cg, d, e, f, g int32
	var h, i, j, k, Ch, Ci, Cj, Ck, Cl, Cm, ag, Cn, Co, Cp int32
	var hR, Cq, Cr, Cs, X, Y, Z, nF, ey, nG, nH, nI, hS, nJ, nK, nL int64
	var nM, ah, nN, ao, Ct, Cu, bp, nO, aA, cg, ch, nP, nQ, s, t, u int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, B, C, D, l int64
	var n, o int64
	var nR, Cv, Cw, aB, ap, ez, Cx, nS, bq, eA, Cy, nT, aC, nU, aG, Cz float64
	var h5, v, w, h6, h7, h8, h9, ia, ib, ic, id, E, F, p, q float64
	aM = 0
	hR = 0
	nR = float64(0)
	nV = m.G1
	if nV == 2 {
		goto ae
	}
	ab = l0
	ie = aM
	br = aM
	ig = aM
	ih = aM
	ii = aM
	ij = aM
	ik = aM
	X = hR
	Y = hR
	Z = hR
	aB = nR
	ap = nR
af:
	n8 = m.G1
	if n8 == 2 {
		goto ag
	}
	c = aM
ah:
	of = m.G1
	if of == 0 {
		goto ai
	}
	ci = ie
	cj = ig
	aZ = ih
	a3 = ii
	a4 = ij
	r = ik
aj:
	oj = m.G1
	if oj == 0 {
		goto ak
	}
	ck = ci
	eD = cj
al:
	on = m.G1
	if on == 0 {
		goto am
	}
	cm = ck
	eF = eD
an:
	ot = m.G1
	iy = 0
	if base.B2i32(ot == iy)|base.B2i32(c == iy) != 0 {
		goto ao
	}
	eL = cm
ap:
	o2 = m.G1
	if o2 == 0 {
		x = eL
		goto b
	}
	iE = eL
	iF = eF
aq:
	o3 = m.G1
	if o3 == 0 {
		goto ar
	}
	iK = ab
	iL = iE
	iM = iF
	iN = aZ
	iO = a3
	iP = a4
as:
	iQ = iK
	eP = iL
	eQ = br
	iR = iM
	eR = iN
	ai = iO
	aq = iP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = m.G1
	if o6 == 0 {
		goto au
	}
	aH = iQ
	ar = eP
	aN = iR
av:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(c == 1) != 0 {
		goto aw
	}
	N = eR
ax:
	pc = m.G1
	if pc != 0 {
		goto ay
	}
	eT = base.B2i32(N&1 == 0)
az:
	pd = m.G1
	if pd == 0 {
		goto aA
	}
	cp = eT
aB:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(c == 2) != 0 {
		goto aC
	}
	cq = cp
aD:
	pj = m.G1
	if pj == 0 {
		goto aE
	}
	cr = cq
aF:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(c == 3) != 0 {
		goto aG
	}
	cs = cr
aH:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(c == 4) != 0 {
		goto aI
	}
	bt = N
aJ:
	pr = m.G1
	if pr != 0 {
		goto aK
	}
	ps = base.B2i32(bt == 0)
	if bt == 0 {
		x = ar
		goto b
	}
	iZ = ps
	i0 = int32(uint32(bt) >> 31)
aL:
	eU = iZ
	eV = i0
p:
	pt = m.G1
	if pt != 0 {
		goto aM
	}
	i1 = aN
aN:
	ct = i1
	eW = eU
	bu = eV
aO:
	pu = m.G1
	if pu == 0 {
		goto aP
	}
	i3 = aH
	i4 = aN
	i5 = ai
	i6 = aq
aQ:
	pv = m.G1
	if pv == 0 {
		x = ct
		goto b
	}
	ac = i3
	a7 = ct
	ad = eW
	eX = i4
	y = bu
	O = i5
	S = i6
q:
	pw = m.G1
	if pw != 0 {
		goto aR
	}
	eY = base.B2i32(S == 0)
aS:
	px = m.G1
	if px == 0 {
		goto aT
	}
	bw = a7
	bx = eY
	ez = aB
aU:
	pA = m.G1
	if bw != 0 {
		goto aV
	}
	jc = 1
aW:
	if jc != 0 {
		goto aX
	}
	jk = bw
	bq = ez
aY:
	p6 = m.G1
	if p6 == 0 {
		goto aZ
	}
	by = jk
	eA = ap
a0:
	p7 = m.G1
	if by != 0 {
		goto a1
	}
	jl = 1
a2:
	if jl != 0 {
		goto a3
	}
	jt = by
	aC = eA
a4:
	qD = m.G1
	if qD == 0 {
		goto a5
	}
	cy = jt
a6:
	qH = m.G1
	if qH == 0 {
		goto a7
	}
	cA = cy
	e3 = bx
a8:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(c == 7) != 0 {
		goto a9
	}
	e9 = cA
ba:
	rm = m.G1
	if rm == 0 {
		x = e9
		goto b
	}
	jG = e9
	aO = e3
bb:
	rn = m.G1
	if rn == 0 {
		goto bc
	}
	jI = ac
	jJ = jG
	nK = X
	nL = Y
	nM = Z
bd:
	jK = jI
	cC = jJ
	cD = O
	jL = S
	ah = nK
	nN = nL
	ao = nM
	nU = bq
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = m.G1
	if rp == 0 {
		goto bf
	}
	cE = jK
	aD = jL
	aA = nN
	aG = nU
bg:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(c == 8) != 0 {
		goto bh
	}
	as = cC
bi:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(c == 9) != 0 {
		goto bj
	}
	P = cD
bk:
	r6 = m.G1
	if r6 != 0 {
		goto bl
	}
	fe = base.B2i32(P&1 == 0)
bm:
	r7 = m.G1
	if r7 == 0 {
		goto bn
	}
	cK = fe
bo:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(c == 10) != 0 {
		goto bp
	}
	cL = cK
bq:
	sd = m.G1
	if sd == 0 {
		goto br
	}
	cM = cL
bs:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(c == 11) != 0 {
		goto bt
	}
	cN = cM
bu:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(c == 12) != 0 {
		goto bv
	}
	bA = P
bw:
	sl = m.G1
	if sl != 0 {
		goto bx
	}
	sm = base.B2i32(bA == 0)
	if bA == 0 {
		x = as
		goto b
	}
	j1 = sm
	j2 = int32(uint32(bA) >> 31)
by:
	ff = j1
	fg = j2
r:
	sn = m.G1
	if sn != 0 {
		goto bz
	}
	j3 = aD
bA:
	j4 = ff
	cO = j3
	bB = fg
bB:
	so = m.G1
	if so == 0 {
		goto bC
	}
	j6 = j4
	nP = ah
	nQ = ao
bD:
	sp = m.G1
	if sp == 0 {
		x = cO
		goto b
	}
	G = j6
	at = cO
	bC = aO
	z = bB
	A = aD
	s = nP
	t = aA
	u = nQ
	v = aG
	w = aC
m:
	sq = m.G1
	if sq == 0 {
		goto bE
	}
	bD = ad
	ba = bC
bF:
	st = m.G1
	if bD != 0 {
		goto bG
	}
	j8 = 1
bH:
	if j8 != 0 {
		goto bI
	}
	cP = bD
bJ:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(c == 14) != 0 {
		goto bK
	}
	bE = cP
bL:
	s3 = m.G1
	if s3 == 0 {
		goto bM
	}
	kd = bE
bN:
	aQ = kd
	bF = ba
n:
	s4 = m.G1
	if s4 == 0 {
		goto bO
	}
	bG = bF
bP:
	s7 = m.G1
	if bG != 0 {
		goto bQ
	}
	kf = 1
bR:
	if kf != 0 {
		goto bS
	}
	cT = bG
bT:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(c == 16) != 0 {
		goto bU
	}
	bb = cT
bV:
	tH = m.G1
	if tH == 0 {
		goto bW
	}
	kk = aQ
	kl = bb
bX:
	bc = kk
	bH = kl
o:
	tI = m.G1
	if tI == 0 {
		goto bY
	}
	cX = at
bZ:
	tM = m.G1
	if tM == 0 {
		goto b0
	}
	cZ = cX
	fx = bH
b1:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(c == 17) != 0 {
		goto b2
	}
	fD = cZ
b3:
	ur = m.G1
	if ur == 0 {
		x = fD
		goto b
	}
	ky = fD
	kz = fx
b4:
	us = m.G1
	if us == 0 {
		goto b5
	}
	fI = G
	c2 = ky
	fJ = kz
b6:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(c == 18) != 0 {
		goto b7
	}
	fK = c2
b8:
	ux = m.G1
	if ux == 0 {
		x = fK
		goto b
	}
	fL = fI
	c3 = fK
	fM = bc
	fN = fJ
b9:
	uy = m.G1
	if uy == 0 {
		goto ca
	}
	kB = fN
cb:
	aI = fL
	kC = c3
	aJ = fM
	bf = kB
cc:
	uz = m.G1
	if uz == 0 {
		goto cd
	}
	bJ = kC
ce:
	uC = m.G1
	if bJ != 0 {
		goto cf
	}
	kE = 1
cg:
	if kE != 0 {
		goto ch
	}
	c4 = bJ
ci:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(c == 20) != 0 {
		goto cj
	}
	a0 = c4
ck:
	vc = m.G1
	if vc == 0 {
		goto cl
	}
	c9 = aI
	fT = a0
	da = aJ
	db = bf
s:
	ve = m.G1
	if ve == 0 {
		goto cm
	}
	kL = fT
cn:
	T = c9
	kM = kL
	aj = da
	fU = db
co:
	vf = m.G1
	if vf == 0 {
		goto cp
	}
	dc = kM
cq:
	vj = m.G1
	if vj == 0 {
		goto cr
	}
	de = dc
	fX = fU
cs:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(c == 21) != 0 {
		goto ct
	}
	f3 = de
cu:
	vY = m.G1
	if vY == 0 {
		x = f3
		goto b
	}
	kZ = f3
	k0 = fX
	k1 = z
cv:
	k2 = kZ
	dg = k0
	f4 = y
	ae = k1
	U = A
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = m.G1
	if vZ == 0 {
		goto cx
	}
	bL = k2
cy:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(c == 22) != 0 {
		goto cz
	}
	H = f4
cA:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(c == 23) != 0 {
		goto cB
	}
	J = bL
cC:
	v6 = m.G1
	if v6 != 0 {
		goto cD
	}
	f5 = base.B2i32(J&1 == 0)
cE:
	v7 = m.G1
	if v7 == 0 {
		goto cF
	}
	dh = f5
cG:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(c == 24) != 0 {
		goto cH
	}
	di = dh
cI:
	we = m.G1
	if we == 0 {
		goto cJ
	}
	dj = di
cK:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(c == 25) != 0 {
		goto cL
	}
	bM = dj
cM:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(c == 26) != 0 {
		goto cN
	}
	dk = J
cO:
	wm = m.G1
	if wm == 0 {
		goto cP
	}
	bN = dk
	dl = bM
t:
	wn = m.G1
	if wn == 0 {
		goto cQ
	}
	k8 = bN
cR:
	k9 = k8
	dm = dl
cS:
	wo = m.G1
	if wo == 0 {
		goto cT
	}
	bO = k9
cU:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(c == 27) != 0 {
		goto cV
	}
	f6 = ae
cW:
	ws = m.G1
	if ws == 0 {
		goto cX
	}
	lb = bO
	lc = dm
	ld = f6
cY:
	wt = m.G1
	if wt != 0 {
		goto cZ
	}
	le = 2
c0:
	lf = lc
	dn = ld
	do = le
c1:
	wu = m.G1
	if wu != 0 {
		goto c2
	}
	dp = base.B2i32(H&U&1 == 0)
c3:
	wv = m.G1
	if wv == 0 {
		goto c4
	}
	dq = dp
c5:
	wz = m.G1
	if wz == 0 {
		goto c6
	}
	ds = do
	f9 = dq
c7:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(c == 28) != 0 {
		goto c8
	}
	gf = ds
c9:
	xe = m.G1
	if xe == 0 {
		x = gf
		goto b
	}
	gg = gf
	ls = f9
da:
	xf = m.G1
	if xf == 0 {
		goto db
	}
	lv = T
	lw = dn
	lx = U
dc:
	ly = lv
	gj = gg
	gk = aj
	lz = ls
	gl = H
	ak = lw
	au = lx
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xh = m.G1
	if xh == 0 {
		goto de
	}
	aK = ly
	av = gj
	aR = lz
df:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(c == 29) != 0 {
		goto dg
	}
	Q = gl
dh:
	xn = m.G1
	if xn != 0 {
		goto di
	}
	gn = base.B2i32(Q&1 == 0)
dj:
	xo = m.G1
	if xo == 0 {
		goto dk
	}
	du = gn
dl:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(c == 30) != 0 {
		goto dm
	}
	dv = du
dn:
	xu = m.G1
	if xu == 0 {
		goto do
	}
	dw = dv
dp:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(c == 31) != 0 {
		goto dq
	}
	dx = dw
dr:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(c == 32) != 0 {
		goto ds
	}
	bQ = Q
dt:
	xC = m.G1
	if xC != 0 {
		goto du
	}
	xD = base.B2i32(bQ == 0)
	if bQ == 0 {
		x = av
		goto b
	}
	lG = xD
	lH = int32(uint32(bQ) >> 31)
dv:
	gp = lG
	gq = lH
u:
	xE = m.G1
	if xE != 0 {
		goto dw
	}
	lI = aR
dx:
	dy = lI
	gr = gp
	bR = gq
dy:
	xF = m.G1
	if xF == 0 {
		goto dz
	}
	lK = aK
	lL = aR
	lM = ak
	lN = au
dA:
	xG = m.G1
	if xG == 0 {
		x = dy
		goto b
	}
	gs = lK
	gt = dy
	gu = gr
	gv = lL
	dB = bR
	gw = lM
	dC = lN
dB:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(c == 33) != 0 {
		goto dC
	}
	gx = gt
dD:
	xK = m.G1
	if xK == 0 {
		x = gx
		goto b
	}
	lO = gs
	lP = gx
	gy = gu
	gz = gv
	aS = dB
	gA = gw
	gB = dC
	hT = s
	hU = t
	hV = u
	h6 = v
	h7 = w
dE:
	xL = m.G1
	if xL == 0 {
		goto dF
	}
	gE = lO
	dE = lP
dG:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(c == 34) != 0 {
		goto dH
	}
dI:
	xR = m.G1
	if xR == 0 {
		goto dJ
	}
	lT = gE
	lU = dE
	gF = gy
	gG = gz
	gH = aS
	aT = gA
	gI = gB
	hW = hT
	hX = hU
	hY = hV
	h8 = h6
	h9 = h7
dK:
	xS = m.G1
	if xS == 0 {
		goto dL
	}
	dG = lT
	dH = lU
dM:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(c == 35) != 0 {
		goto dN
	}
dO:
	xY = m.G1
	if xY == 0 {
		goto dP
	}
	lZ = dG
	aU = dH
	gK = gF
	gL = gG
	gM = gH
	l1 = aT
	gN = gI
	hZ = hW
	h0 = hX
	h1 = hY
	ia = h8
	ib = h9
dQ:
	xZ = m.G1
	if xZ == 0 {
		goto dR
	}
	dJ = lZ
	dK = l1
dS:
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(c == 36) != 0 {
		goto dT
	}
dU:
	x5 = m.G1
	if x5 == 0 {
		goto dV
	}
	l6 = dJ
	l7 = aU
	gP = gK
	gQ = gL
	aV = gM
	gR = dK
	gS = gN
	h2 = hZ
	h3 = h0
	h4 = h1
	ic = ia
	id = ib
dW:
	x6 = m.G1
	if x6 == 0 {
		goto dX
	}
	dM = l6
	dN = l7
dY:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(c == 37) != 0 {
		goto dZ
	}
d0:
	yc = m.G1
	if yc == 0 {
		goto d1
	}
	al = dM
	bX = dN
	aE = gP
	aF = gQ
	aw = aV
	V = gR
	am = gS
	B = h2
	C = h3
	D = h4
	E = ic
	F = id
c:
	yd = m.G1
	if yd != 0 {
		goto d2
	}
	bY = base.B2i32(am != 2)
d3:
	ye = m.G1
	if ye == 0 {
		goto d4
	}
	bZ = bY
d5:
	yh = m.G1
	if bZ != 0 {
		goto d6
	}
	md = 1
d7:
	if md != 0 {
		goto d8
	}
	dO = bZ
d9:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(c == 39) != 0 {
		goto ea
	}
	a1 = dO
eb:
	yR = m.G1
	if yR == 0 {
		goto ec
	}
	mj = a1
	mk = aF
ed:
	ml = mj
	dS = mk
ee:
	yS = m.G1
	if yS == 0 {
		goto ef
	}
	b0 = ml
eg:
	yU = m.G1
	if base.B2i32(yU == 0)|base.B2i32(c == 40) != 0 {
		goto eh
	}
	g5 = al
ei:
	zv = m.G1
	if zv == 0 {
		goto ej
	}
	dY = g5
ek:
	zw = m.G1
	if base.B2i32(zw == 0)|base.B2i32(c == 41) != 0 {
		goto el
	}
em:
	zy = m.G1
	if zy == 0 {
		goto en
	}
	L = dY
	b2 = b0
	bk = dS
d:
	zz = m.G1
	if zz == 0 {
		goto eo
	}
	dZ = b2
ep:
	zD = m.G1
	if zD == 0 {
		goto eq
	}
	mw = dZ
	mx = aw
er:
	ax = mw
	d0 = aE
	my = bk
	af = mx
	W = V
	d1 = am
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = m.G1
	if zE == 0 {
		goto et
	}
	d2 = my
eu:
	zF = m.G1
	if base.B2i32(zF == 0)|base.B2i32(c == 42) != 0 {
		goto ev
	}
	K = d2
ew:
	zI = m.G1
	if base.B2i32(zI == 0)|base.B2i32(c == 43) != 0 {
		goto ex
	}
	I = d1
ey:
	zL = m.G1
	if zL != 0 {
		goto ez
	}
	g7 = base.B2i32(I&1 == 0)
eA:
	zM = m.G1
	if zM == 0 {
		goto eB
	}
	d3 = g7
eC:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(c == 44) != 0 {
		goto eD
	}
	d4 = d3
eE:
	zT = m.G1
	if zT == 0 {
		goto eF
	}
	d5 = d4
eG:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(c == 45) != 0 {
		goto eH
	}
	b3 = d5
eI:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(c == 46) != 0 {
		goto eJ
	}
	d6 = I
eK:
	z0 = m.G1
	if z0 == 0 {
		goto eL
	}
	d7 = b3
	b4 = d6
v:
	z1 = m.G1
	if z1 != 0 {
		goto eM
	}
	mC = base.B2i32(0 <= b4)
	if 0 <= b4 {
		b6 = ax
		b7 = d7
		g9 = af
		b8 = mC
		goto w
	}
	mD = mC
	mE = ax
eN:
	d8 = mD
	b5 = mE
eO:
	z2 = m.G1
	if z2 == 0 {
		goto eP
	}
	d9 = ax
eQ:
	z3 = m.G1
	if base.B2i32(z3 == 0)|base.B2i32(c == 47) != 0 {
		goto eR
	}
	g8 = af
eS:
	z6 = m.G1
	if z6 == 0 {
		goto eT
	}
	b6 = d9
	b7 = b5
	g9 = g8
	b8 = d8
w:
	z7 = m.G1
	if z7 != 0 {
		goto eU
	}
	ea = base.B2i32(K&W&1 == 0)
eV:
	z8 = m.G1
	if z8 == 0 {
		goto eW
	}
	eb = ea
eX:
	Ac = m.G1
	if Ac == 0 {
		goto eY
	}
	ed = b6
	hc = K
eZ:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(c == 48) != 0 {
		goto e0
	}
	hi = ed
e1:
	AR = m.G1
	if AR == 0 {
		x = hi
		goto b
	}
	hj = hi
	hk = hc
e2:
	AS = m.G1
	if AS == 0 {
		goto e3
	}
	mU = L
	mV = hk
	mW = W
	mX = b8
e4:
	mY = mU
	hm = hj
	hn = b7
	mZ = mV
	ho = eb
	an = mW
	ay = mX
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AU = m.G1
	if AU == 0 {
		goto e6
	}
	aL = mY
	az = hm
	aW = mZ
e7:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(c == 49) != 0 {
		goto e8
	}
	R = ho
e9:
	A0 = m.G1
	if A0 != 0 {
		goto fa
	}
	hq = base.B2i32(R&1 == 0)
fb:
	A1 = m.G1
	if A1 == 0 {
		goto fc
	}
	eg = hq
fd:
	A4 = m.G1
	if base.B2i32(A4 == 0)|base.B2i32(c == 50) != 0 {
		goto fe
	}
	eh = eg
ff:
	A7 = m.G1
	if A7 == 0 {
		goto fg
	}
	ei = eh
fh:
	A8 = m.G1
	if base.B2i32(A8 == 0)|base.B2i32(c == 51) != 0 {
		goto fi
	}
	ej = ei
fj:
	Bb = m.G1
	if base.B2i32(Bb == 0)|base.B2i32(c == 52) != 0 {
		goto fk
	}
	ca = R
fl:
	Be = m.G1
	if Be != 0 {
		goto fm
	}
	Bf = base.B2i32(ca == 0)
	if ca == 0 {
		x = az
		goto b
	}
	m6 = Bf
	m7 = int32(uint32(ca) >> 31)
fn:
	hr = m6
	hs = m7
x:
	Bg = m.G1
	if Bg != 0 {
		goto fo
	}
	m8 = aW
fp:
	ek = m8
	ht = hr
	cb = hs
fq:
	Bh = m.G1
	if Bh == 0 {
		goto fr
	}
	na = aL
	nb = aW
	nc = an
	nd = ay
fs:
	Bi = m.G1
	if Bi == 0 {
		x = ek
		goto b
	}
	hu = na
	hv = ek
	hw = ht
	en = nb
	hx = cb
	eo = nc
	hy = nd
ft:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(c == 53) != 0 {
		goto fu
	}
	hz = hv
fv:
	Bm = m.G1
	if Bm == 0 {
		x = hz
		goto b
	}
	ne = hu
	nf = hz
	hA = hw
	hB = en
	hC = hx
	hD = eo
	aX = hy
fw:
	Bn = m.G1
	if Bn == 0 {
		goto fx
	}
	eq = ne
	er = nf
fy:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(c == 54) != 0 {
		goto fz
	}
fA:
	Bt = m.G1
	if Bt == 0 {
		goto fB
	}
	nk = eq
	nl = er
	hF = hA
	hG = hB
	aY = hC
	hH = hD
	hI = aX
fC:
	Bu = m.G1
	if Bu == 0 {
		goto fD
	}
	et = nk
	eu = nl
fE:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(c == 55) != 0 {
		goto fF
	}
fG:
	BA = m.G1
	if BA == 0 {
		goto fH
	}
	hK = et
	nq = eu
	nr = hF
	ns = hG
	nt = aY
	nu = hH
	nv = hI
fI:
	BB = m.G1
	if BB == 0 {
		goto fJ
	}
	ew = nq
fK:
	BH = m.G1
	if base.B2i32(BH == 0)|base.B2i32(c == 56) != 0 {
		goto fL
	}
	nE = ew
fM:
	x = nE
b:
	Cg = m.G1
	if Cg == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 72
	nZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	n1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	n3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	n5 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	n6 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	Cq = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	Cr = *(*int64)(unsafe.Add(a, uint32(aa)+40))
	Cv = *(*float64)(unsafe.Add(a, uint32(aa)+48))
	Cs = *(*int64)(unsafe.Add(a, uint32(aa)+56))
	Cw = *(*float64)(unsafe.Add(a, uint32(aa)+64))
	n7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = n0
	ie = n7
	br = n2
	ig = n1
	ih = n3
	ii = n4
	ij = n5
	ik = n6
	X = Cq
	Y = Cr
	Z = Cs
	aB = Cv
	ap = Cw
	goto af
a:
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Ci))) = k
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl + 4
	Cm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(ag)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(ag)+56)) = o
	*(*float64)(unsafe.Add(a, uint32(ag)+64)) = q
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp + 72
	m.StepsLeft = b
	return 0
ag:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	c = oe
	goto ah
ai:
	og = m.G0
	il = og - 272
	m.G0 = il
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+1)))
	if oh&4064 != 0 {
		goto fO
	}
	oi = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	eB = oi
fP:
	im = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	in = 1
	io = *(*int32)(unsafe.Add(a, uint32(eB)))
	ip = io & in
	ci = ip
	cj = base.B2i32(ip == 0)
	aZ = im & in
	a3 = im
	a4 = io
	r = il
	goto aj
fO:
	eB = ab + 16
	goto fP
ak:
	if cj != 0 {
		ac = ab
		a7 = ci
		ad = br
		eX = cj
		y = aZ
		O = a3
		S = a4
		goto q
	}
	iq = base.B2i32(aZ == 0)
	if aZ == 0 {
		ac = ab
		a7 = ci
		ad = br
		eX = iq
		y = aZ
		O = a3
		S = a4
		goto q
	}
	ok = m.G0
	ir = 16
	eC = ok - ir
	m.G0 = eC
	is = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = is
	ol = *(*int32)(unsafe.Add(a, uint32(is+8)))
	m.StepsLeft = b - 1
	om = Fn6941(m, ol)
	a = m.M
	b = m.StepsLeft
	m.G0 = eC + ir
	ck = base.B2i32(om != 0)
	eD = iq
	goto al
am:
	if ck != 0 {
		iE = ck
		iF = eD
		goto aq
	}
	oo = m.G0
	eE = oo - 16
	m.G0 = eE
	it = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = it
	op = *(*int32)(unsafe.Add(a, uint32(it+8)))
	m.StepsLeft = b - 1
	iu = Fn6958(m, op)
	a = m.M
	b = m.StepsLeft
	if iu != 0 {
		goto fQ
	}
	cl = 0
fR:
	m.G0 = eE + 16
	iv = 0
	iw = base.B2i32(cl&1 == iv)
	if iw == iv {
		goto fS
	}
	m.StepsLeft = b - 1
	os = Fn6298(m, cl)
	a = m.M
	b = m.StepsLeft
	ix = os
fT:
	cm = ix
	eF = iw
	goto an
fQ:
	oq = *(*int32)(unsafe.Add(a, uint32(iu+8)))
	or = *(*int32)(unsafe.Add(a, uint32(oq+32)))
	cl = or
	goto fR
fS:
	ix = cl<<8 | 14
	goto fT
ao:
	bs = 0
	ou = m.G1
	if ou == 2 {
		goto fU
	}
	cn = ab
	eG = cm
	eH = bs
	eI = bs
	eJ = bs
	iz = bs
fV:
	oF = m.G1
	if oF == 2 {
		goto fW
	}
	iA = bs
fX:
	oM = m.G1
	if oM == 0 {
		goto fY
	}
	eK = iz
fZ:
	oO = m.G1
	iB = 0
	if base.B2i32(oO == iB)|base.B2i32(iA == iB) != 0 {
		goto f0
	}
	iC = cn
f1:
	oR = m.G1
	if oR == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	o1 = m.G1
	if o1 == 1 {
		d = ab
		e = cm
		f = br
		g = eF
		h = aZ
		i = a3
		j = a4
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 0
		goto a
	}
	eL = iD
	goto ap
fU:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 24
	oy = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(a5)))
	oA = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	cn = oz
	eG = oA
	eH = oB
	eI = oC
	eJ = oD
	iz = oE
	goto fV
f3:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = 0
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cn
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eI
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = eJ
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = eK
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 24
	iD = 0
	goto y
fW:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 4
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	iA = oL
	goto fX
fY:
	m.StepsLeft = b - 1
	oN = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	eK = oN
	goto fZ
f0:
	m.StepsLeft = b - 1
	oP = Fn2194(m, cn, eG, eH, eI, eJ, eK)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		goto f3
	}
	iC = oP
	goto f1
f2:
	iD = iC
	goto y
ar:
	co = 1
	iG = a3 >> (uint(co) % 32)
	iH = a4 >> (uint(co) % 32)
	o4 = base.B2i32(ab == 0)
	if ab == 0 {
		eN = co
		eO = o4
		goto z
	}
	eM = ab & 3
	if eM != 0 {
		eN = co
		eO = eM
		goto z
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	eN = int32(uint32(o5^-1) >> 31)
	eO = eM
z:
	iI = eN + iG
	iJ = base.B2i32(iH < iI)
	if iJ != 0 {
		iK = iJ
		iL = 2
		iM = eO
		iN = iG
		iO = iH - 1
		iP = iI
		goto as
	}
	x = 2
	goto b
au:
	if 0 <= ai^aq {
		goto f4
	}
	o8 = base.I32_div_s(ai+aq, int32(2))
	eS = o8
f5:
	iS = 1
	aH = eS
	ar = eS<<(uint(iS)%32) | iS
	aN = eP
	goto av
f4:
	o7 = base.I32_div_s(aq-ai, int32(2))
	eS = ai + o7
	goto f5
aw:
	m.StepsLeft = b - 1
	pa = Fn7129(m, ar)
	a = m.M
	b = m.StepsLeft
	iT = 1
	pb = m.G1
	if pb == iT {
		d = aH
		e = ar
		f = eQ
		g = aN
		h = eR
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = iT
		goto a
	}
	N = pa
	goto ax
ay:
	eT = eQ
	goto az
aA:
	if eT == 0 {
		goto f6
	}
	iU = base.B2i32(N != 6)
	if iU == 0 {
		goto f7
	}
	iV = 0
	iW = base.B2i32(4 <= uint32(N))
	if iW == iV {
		eU = iW
		eV = iV
		goto p
	}
	pf = *(*int32)(unsafe.Add(a, _consts[3]))
	cp = pf
	goto aB
f6:
	pe = base.B2i32(N == 1)
	if N == 1 {
		x = ar
		goto b
	}
	eU = pe
	eV = int32(uint32(N) >> 31)
	goto p
f7:
	ct = ar
	eW = iU
	bu = 1
	goto aO
aC:
	m.StepsLeft = b - 1
	ph = Fn4428(m, N, cp)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		d = aH
		e = ar
		f = cp
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 2
		goto a
	}
	cq = ph
	goto aD
aE:
	pk = base.B2i32(cq == 0)
	if cq == 0 {
		lO = aH
		lP = ar
		gy = pk
		gz = aN
		aS = N
		gA = ai
		gB = aq
		hT = X
		hU = Y
		hV = Z
		h6 = aB
		h7 = ap
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	cr = r + 16
	goto aF
aG:
	iX = 1
	m.StepsLeft = b - 1
	pm = Fn6978(m, N, 135, iX, cr)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == iX {
		d = aH
		e = ar
		f = cr
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 3
		goto a
	}
	cs = pm
	goto aH
aI:
	iY = 1
	m.StepsLeft = b - 1
	pp = Fn1615(m, cs, N, iY)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == iY {
		d = aH
		e = ar
		f = cs
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 4
		goto a
	}
	bt = pp
	goto aJ
aK:
	iZ = cs
	i0 = bt
	goto aL
aM:
	i1 = ar
	goto aN
aP:
	if bu != 0 {
		goto f8
	}
	cu = aH
f9:
	cv = cu + 1
	if bu != 0 {
		goto ga
	}
	bv = aq
gb:
	i2 = base.B2i32(cv < bv)
	if cv < bv {
		iQ = i2
		eP = ct
		eQ = eW
		iR = cv
		eR = bu
		ai = cu
		aq = bv
		goto at
	}
	i3 = i2
	i4 = cv
	i5 = cu
	i6 = bv
	goto aQ
f8:
	cu = ai
	goto f9
ga:
	bv = aH
	goto gb
aR:
	eY = eX
	goto aS
aT:
	if eY != 0 {
		goto A
	}
	if S&3 != 0 {
		goto A
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(S)))
	py = base.B2i32(i7&31 == 4)
	if i7&31 == 4 {
		jb = py
		goto gc
	}
A:
	pz = base.B2i32(O == 0)
	if O == 0 {
		G = ac
		at = a7
		bC = pz
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	i8 = O & 3
	if i8 != 0 {
		G = ac
		at = a7
		bC = i8
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ja = base.B2i32(i9&31 != 4)
	if i9&31 != 4 {
		G = ac
		at = a7
		bC = ja
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	jb = ja
gc:
	bw = base.B2i32(S == 2)
	bx = jb
	ez = math.Float64frombits(uint64(0xfff0000000000000))
	goto aU
aV:
	jc = pA
	goto aW
aX:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(c == 5) != 0 {
		goto gd
	}
	eZ = bw
ge:
	p5 = m.G1
	if p5 != 0 {
		goto gf
	}
	ji = eZ + 12
	Cx = *(*float64)(unsafe.Add(a, uint32(ji)))
	jj = ji
	nS = Cx
gg:
	jk = jj
	bq = nS
	goto aY
gd:
	pC = m.G1
	if pC == 2 {
		goto gh
	}
	cw = S
gi:
	pJ = m.G1
	pK = m.G1
	if pK == 2 {
		goto gj
	}
	jd = 0
gk:
	if base.B2i32(pJ == 0)|base.B2i32(jd == 0) != 0 {
		goto gl
	}
	jf = cw
gm:
	pT = m.G1
	if pT == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	p4 = m.G1
	if p4 == 1 {
		d = ac
		e = bw
		f = ad
		g = bx
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = ez
		q = ap
		k = 5
		goto a
	}
	eZ = jh
	goto ge
gh:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	cw = pI
	goto gi
gp:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	jg = 4
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + jg
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = cw
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + jg
	jh = 0
	goto B
gj:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	jd = pQ
	goto gk
gl:
	je = 1
	m.StepsLeft = b - 1
	pR = Fn4464(m, cw, je)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == je {
		goto gp
	}
	jf = pR
	goto gm
gn:
	jh = jf
	goto B
gf:
	jj = eZ
	nS = ez
	goto gg
aZ:
	by = base.B2i32(O == 2)
	eA = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a0
a1:
	jl = p7
	goto a2
a3:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(c == 6) != 0 {
		goto gq
	}
	e0 = by
gr:
	qC = m.G1
	if qC != 0 {
		goto gs
	}
	jr = e0 + 12
	Cy = *(*float64)(unsafe.Add(a, uint32(jr)))
	js = jr
	nT = Cy
gt:
	jt = js
	aC = nT
	goto a4
gq:
	p9 = m.G1
	if p9 == 2 {
		goto gu
	}
	cx = O
gv:
	qg = m.G1
	qh = m.G1
	if qh == 2 {
		goto gw
	}
	jm = 0
gx:
	if base.B2i32(qg == 0)|base.B2i32(jm == 0) != 0 {
		goto gy
	}
	jo = cx
gz:
	qq = m.G1
	if qq == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qB = m.G1
	if qB == 1 {
		d = ac
		e = by
		f = ad
		g = bx
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = bq
		q = eA
		k = 6
		goto a
	}
	e0 = jq
	goto gr
gu:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 4
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	cx = qf
	goto gv
gB:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	jp = 4
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + jp
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = cx
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + jp
	jq = 0
	goto C
gw:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 4
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	jm = qn
	goto gx
gy:
	jn = 1
	m.StepsLeft = b - 1
	qo = Fn4464(m, cx, jn)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == jn {
		goto gB
	}
	jo = qo
	goto gz
gA:
	jq = jo
	goto C
gs:
	js = e0
	nT = eA
	goto gt
a5:
	qE = m.G0
	ju = 16
	e1 = qE - ju
	m.G0 = e1
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = jv
	qF = *(*int32)(unsafe.Add(a, uint32(jv+8)))
	m.StepsLeft = b - 1
	qG = Fn6941(m, qF)
	a = m.M
	b = m.StepsLeft
	m.G0 = e1 + ju
	cy = base.B2i32(qG != 0)
	goto a6
a7:
	if cy != 0 {
		jG = cy
		aO = bx
		goto bb
	}
	qI = m.G0
	e2 = qI - 16
	m.G0 = e2
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = jw
	qJ = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	m.StepsLeft = b - 1
	jx = Fn6958(m, qJ)
	a = m.M
	b = m.StepsLeft
	if jx != 0 {
		goto gC
	}
	cz = 0
gD:
	m.G0 = e2 + 16
	jy = 0
	jz = base.B2i32(cz&1 == jy)
	if jz == jy {
		goto gE
	}
	m.StepsLeft = b - 1
	qM = Fn6298(m, cz)
	a = m.M
	b = m.StepsLeft
	jA = qM
gF:
	cA = jA
	e3 = jz
	goto a8
gC:
	qK = *(*int32)(unsafe.Add(a, uint32(jx+8)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK+32)))
	cz = qL
	goto gD
gE:
	jA = cz<<8 | 14
	goto gF
a9:
	bz = 0
	qO = m.G1
	if qO == 2 {
		goto gG
	}
	cB = ac
	e4 = cA
	e5 = bz
	e6 = bz
	e7 = bz
	jB = bz
gH:
	qZ = m.G1
	if qZ == 2 {
		goto gI
	}
	jC = bz
gJ:
	q6 = m.G1
	if q6 == 0 {
		goto gK
	}
	e8 = jB
gL:
	q8 = m.G1
	jD = 0
	if base.B2i32(q8 == jD)|base.B2i32(jC == jD) != 0 {
		goto gM
	}
	jE = cB
gN:
	rb = m.G1
	if rb == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rl = m.G1
	if rl == 1 {
		d = ac
		e = cA
		f = ad
		g = e3
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = bq
		q = aC
		k = 7
		goto a
	}
	e9 = jF
	goto ba
gG:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 24
	qS = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(a8)))
	qU = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	qX = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qY = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	cB = qT
	e4 = qU
	e5 = qV
	e6 = qW
	e7 = qX
	jB = qY
	goto gH
gP:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = 0
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = e6
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = e7
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = e8
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 24
	jF = 0
	goto D
gI:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	jC = q5
	goto gJ
gK:
	m.StepsLeft = b - 1
	q7 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	e8 = q7
	goto gL
gM:
	m.StepsLeft = b - 1
	q9 = Fn2194(m, cB, e4, e5, e6, e7, e8)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto gP
	}
	jE = q9
	goto gN
gO:
	jF = jE
	goto D
bc:
	nF = base.I64_reinterpret_f64(bq) & 9223372036854775807
	if base.F64_lt(bq, float64(0)) != 0 {
		goto gQ
	}
	ey = nF
gR:
	nG = base.I64_reinterpret_f64(aC) & 9223372036854775807
	if base.F64_lt(aC, float64(0)) != 0 {
		goto gS
	}
	nH = nG
gT:
	nI = 1
	if ac == 0 {
		hS = nI
		goto E
	}
	if ac&3 != 0 {
		hS = nI
		goto E
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ac)))
	hS = base.I64_extend_i32_u(base.B2i32(0 <= ro))
E:
	nJ = hS + nH
	jH = base.B2i32(ey < nJ)
	if jH == 0 {
		goto gU
	}
	jI = jH
	jJ = 2
	nK = ey - 1
	nL = ey
	nM = nJ
	goto bd
gQ:
	ey = 0 - nF
	goto gR
gS:
	nH = 0 - nG
	goto gT
gU:
	x = 2
	goto b
bf:
	if 0 <= ah^ao {
		goto gV
	}
	Cu = base.I64_div_s(ah+ao, int64(2))
	bp = Cu
gW:
	rq = base.B2i32(bp < 0)
	if bp < 0 {
		goto gX
	}
	nO = bp
gY:
	cE = rq
	aD = cC
	aA = bp
	aG = base.F64_reinterpret_i64(nO)
	goto bg
gV:
	Ct = base.I64_div_s(ao-ah, int64(2))
	bp = ah + Ct
	goto gW
gX:
	nO = int64(-9223372036854775807-1) - bp
	goto gY
bh:
	cF = 0
	rs = m.G1
	if rs == 2 {
		goto gZ
	}
	h5 = aG
	jM = cF
	jN = cF
	jO = cF
g0:
	rA = m.G1
	if rA == 2 {
		goto g1
	}
	fa = cF
g2:
	rH = m.G1
	if rH == 0 {
		goto g3
	}
	cH = jM
	cI = jN
	fc = jO
g4:
	rK = m.G1
	jQ = 0
	if base.B2i32(rK == jQ)|base.B2i32(fa == jQ) != 0 {
		goto g5
	}
	aP = cH
g6:
	rN = m.G1
	if rN == 0 {
		goto g7
	}
	fd = cI
g8:
	rO = m.G1
	if rO == 0 {
		goto g9
	}
ha:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(fa == 1) != 0 {
		goto hb
	}
e:
	rS = m.G1
	if rS == 0 {
		goto hc
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	r2 = m.G1
	if r2 == 1 {
		d = cE
		e = cC
		f = ad
		g = aO
		h = y
		i = cD
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 8
		goto a
	}
	as = jV
	goto bi
gZ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 20
	rw = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(rw)))
	Cz = *(*float64)(unsafe.Add(a, uint32(cG)))
	rx = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	ry = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	rz = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	h5 = Cz
	jM = rz
	jN = rx
	jO = ry
	goto g0
G:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = jU
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*float64)(unsafe.Add(a, uint32(cJ))) = h5
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = jS
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = jT
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = fc
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 20
	jV = 0
	goto F
g1:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	fa = rG
	goto g2
g3:
	rI = m.G0
	fb = rI - 16
	m.G0 = fb
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = jP
	rJ = *(*int32)(unsafe.Add(a, _consts[43]))
	cH = jP
	cI = rJ
	fc = fb
	goto g4
g5:
	m.StepsLeft = b - 1
	rL = Fn2814(m, cH, cI, 4, 20)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		jS = cH
		jT = cI
		jU = 0
		goto G
	}
	aP = rL
	goto g6
g7:
	*(*float64)(unsafe.Add(a, uint32(aP+12))) = h5
	fd = base.B2i32(aP == 0)
	goto g8
g9:
	if fd != 0 {
		goto e
	}
	if aP&3 != 0 {
		goto e
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if rP&8 != 0 {
		goto e
	}
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn6784(m, aP)
	a = m.M
	b = m.StepsLeft
	jR = 1
	rR = m.G1
	if rR == jR {
		jS = aP
		jT = fd
		jU = jR
		goto G
	}
	goto e
hc:
	m.G0 = fc + 16
	jV = aP
	goto F
bj:
	m.StepsLeft = b - 1
	r4 = Fn7129(m, as)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		d = cE
		e = as
		f = ad
		g = aO
		h = y
		i = cD
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 9
		goto a
	}
	P = r4
	goto bk
bl:
	fe = cE
	goto bm
bn:
	if fe == 0 {
		goto hd
	}
	jW = base.B2i32(P != 6)
	if jW == 0 {
		goto he
	}
	jX = 0
	jY = base.B2i32(4 <= uint32(P))
	if jY == jX {
		ff = jY
		fg = jX
		goto r
	}
	r9 = *(*int32)(unsafe.Add(a, _consts[3]))
	cK = r9
	goto bo
hd:
	r8 = base.B2i32(P == 1)
	if P == 1 {
		x = as
		goto b
	}
	ff = r8
	fg = int32(uint32(P) >> 31)
	goto r
he:
	j4 = jW
	cO = as
	bB = 1
	goto bB
bp:
	m.StepsLeft = b - 1
	sb = Fn4428(m, P, cK)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		d = cK
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 10
		goto a
	}
	cL = sb
	goto bq
br:
	se = base.B2i32(cL == 0)
	if cL == 0 {
		lT = se
		lU = as
		gF = ad
		gG = aO
		gH = y
		aT = P
		gI = aD
		hW = ah
		hX = aA
		hY = ao
		h8 = aG
		h9 = aC
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(r)+256)) = 1
	cM = r + 256
	goto bs
bt:
	jZ = 1
	m.StepsLeft = b - 1
	sg = Fn6978(m, P, 135, jZ, cM)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == jZ {
		d = cM
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 11
		goto a
	}
	cN = sg
	goto bu
bv:
	j0 = 1
	m.StepsLeft = b - 1
	sj = Fn1615(m, cN, P, j0)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == j0 {
		d = cN
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 12
		goto a
	}
	bA = sj
	goto bw
bx:
	j1 = cN
	j2 = bA
	goto by
bz:
	j3 = as
	goto bA
bC:
	if bB != 0 {
		goto hf
	}
	cg = ao
hg:
	if bB != 0 {
		goto hh
	}
	ch = aA
hi:
	j5 = base.B2i32(ch+1 < cg)
	if ch+1 < cg {
		jK = j5
		cC = cO
		cD = bB
		jL = aD
		ah = ch
		nN = aA
		ao = cg
		nU = aG
		goto be
	}
	j6 = j5
	nP = ch
	nQ = cg
	goto bD
hf:
	cg = aA
	goto hg
hh:
	ch = ah
	goto hi
bE:
	if at != 0 {
		aQ = ad
		bF = bC
		goto n
	}
	fh = A & 2
	if A == 0 {
		goto H
	}
	if fh != 0 {
		goto H
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(A)))
	sr = base.B2i32(j7&31 == 10)
	if j7&31 == 10 {
		aQ = sr
		bF = fh
		goto n
	}
H:
	ss = *(*int32)(unsafe.Add(a, _consts[44]))
	bD = ss
	ba = fh
	goto bF
bG:
	j8 = st
	goto bH
bI:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(c == 13) != 0 {
		goto hj
	}
	fi = bD
hk:
	sx = m.G1
	if sx == 0 {
		goto hl
	}
hm:
	cP = fi
	goto bJ
hj:
	m.StepsLeft = b - 1
	sv = Fn6292(m, 16912029, 8)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		d = G
		e = at
		f = bD
		g = ba
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 13
		goto a
	}
	fi = sv
	goto hk
hl:
	*(*int32)(unsafe.Add(a, _consts[44])) = fi
	goto hm
bK:
	fj = 0
	sz = m.G1
	if sz == 2 {
		goto hn
	}
	cR = A
	fk = cP
	fl = fj
	fm = fj
ho:
	sI = m.G1
	sJ = m.G1
	if sJ == 2 {
		goto hp
	}
	j9 = fj
hq:
	if base.B2i32(sI == 0)|base.B2i32(j9 == 0) != 0 {
		goto hr
	}
	kb = cR
hs:
	sS = m.G1
	if sS == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	s2 = m.G1
	if s2 == 1 {
		d = G
		e = at
		f = cP
		g = ba
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 14
		goto a
	}
	bE = kc
	goto bL
hn:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 16
	sD = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(sD)))
	sE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	sF = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = sE
	fk = sF
	fl = sG
	fm = sH
	goto ho
hu:
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = ka
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 4
	sY = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = fm
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 16
	kc = 0
	goto I
hp:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	j9 = sP
	goto hq
hr:
	ka = 0
	m.StepsLeft = b - 1
	sQ = Fn6990(m, cR, fk, fl, fm, 10, ka)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		goto hu
	}
	kb = sQ
	goto hs
ht:
	kc = kb
	goto I
bM:
	if 10 < uint32(bE) {
		aQ = bE
		bF = ba
		goto n
	}
	fn = int32(1) << (uint(bE) % 32) & 1029
	if fn != 0 {
		aI = G
		kC = at
		aJ = fn
		bf = ba
		goto cc
	}
	kd = fn
	goto bN
bO:
	if y != 0 {
		bc = aQ
		bH = bF
		goto o
	}
	if z == 0 {
		goto J
	}
	if z&2 != 0 {
		goto J
	}
	ke = *(*int32)(unsafe.Add(a, uint32(z)))
	s5 = base.B2i32(ke&31 == 10)
	if ke&31 == 10 {
		bc = aQ
		bH = s5
		goto o
	}
J:
	s6 = *(*int32)(unsafe.Add(a, _consts[44]))
	bG = s6
	goto bP
bQ:
	kf = s7
	goto bR
bS:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(c == 15) != 0 {
		goto hv
	}
	fo = bG
hw:
	tb = m.G1
	if tb == 0 {
		goto hx
	}
hy:
	cT = fo
	goto bT
hv:
	m.StepsLeft = b - 1
	s9 = Fn6292(m, 16912029, 8)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		d = G
		e = at
		f = aQ
		g = bG
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 15
		goto a
	}
	fo = s9
	goto hw
hx:
	*(*int32)(unsafe.Add(a, _consts[44])) = fo
	goto hy
bU:
	fp = 0
	td = m.G1
	if td == 2 {
		goto hz
	}
	cV = z
	fq = cT
	fr = fp
	fs = fp
hA:
	tm = m.G1
	tn = m.G1
	if tn == 2 {
		goto hB
	}
	kg = fp
hC:
	if base.B2i32(tm == 0)|base.B2i32(kg == 0) != 0 {
		goto hD
	}
	ki = cV
hE:
	tw = m.G1
	if tw == 0 {
		goto hF
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	tG = m.G1
	if tG == 1 {
		d = G
		e = at
		f = aQ
		g = cT
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 16
		goto a
	}
	bb = kj
	goto bV
hz:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 16
	th = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(th)))
	ti = *(*int32)(unsafe.Add(a, uint32(cU)))
	tj = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	tl = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = ti
	fq = tj
	fr = tk
	fs = tl
	goto hA
hG:
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = kh
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + 4
	tC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fs
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 16
	kj = 0
	goto K
hB:
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq - 4
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	kg = tt
	goto hC
hD:
	kh = 0
	m.StepsLeft = b - 1
	tu = Fn6990(m, cV, fq, fr, fs, 10, kh)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		goto hG
	}
	ki = tu
	goto hE
hF:
	kj = ki
	goto K
bW:
	ft = base.B2i32(10 < uint32(bb))
	if 10 < uint32(bb) {
		bc = ft
		bH = bb
		goto o
	}
	fu = int32(1) << (uint(bb) % 32) & 1029
	if fu != 0 {
		fL = G
		c3 = at
		fM = ft
		fN = fu
		goto b9
	}
	kk = ft
	kl = fu
	goto bX
bY:
	tJ = m.G0
	km = 16
	fv = tJ - km
	m.G0 = fv
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = kn
	tK = *(*int32)(unsafe.Add(a, uint32(kn+8)))
	m.StepsLeft = b - 1
	tL = Fn6941(m, tK)
	a = m.M
	b = m.StepsLeft
	m.G0 = fv + km
	cX = base.B2i32(tL != 0)
	goto bZ
b0:
	if cX != 0 {
		ky = cX
		kz = bH
		goto b4
	}
	tN = m.G0
	fw = tN - 16
	m.G0 = fw
	ko = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = ko
	tO = *(*int32)(unsafe.Add(a, uint32(ko+8)))
	m.StepsLeft = b - 1
	kp = Fn6958(m, tO)
	a = m.M
	b = m.StepsLeft
	if kp != 0 {
		goto hH
	}
	cY = 0
hI:
	m.G0 = fw + 16
	kq = 0
	kr = base.B2i32(cY&1 == kq)
	if kr == kq {
		goto hJ
	}
	m.StepsLeft = b - 1
	tR = Fn6298(m, cY)
	a = m.M
	b = m.StepsLeft
	ks = tR
hK:
	cZ = ks
	fx = kr
	goto b1
hH:
	tP = *(*int32)(unsafe.Add(a, uint32(kp+8)))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP+32)))
	cY = tQ
	goto hI
hJ:
	ks = cY<<8 | 14
	goto hK
b2:
	bI = 0
	tT = m.G1
	if tT == 2 {
		goto hL
	}
	c0 = G
	fy = cZ
	fz = bI
	fA = bI
	fB = bI
	kt = bI
hM:
	t4 = m.G1
	if t4 == 2 {
		goto hN
	}
	ku = bI
hO:
	ub = m.G1
	if ub == 0 {
		goto hP
	}
	fC = kt
hQ:
	ud = m.G1
	kv = 0
	if base.B2i32(ud == kv)|base.B2i32(ku == kv) != 0 {
		goto hR
	}
	kw = c0
hS:
	ug = m.G1
	if ug == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	uq = m.G1
	if uq == 1 {
		d = G
		e = cZ
		f = bc
		g = fx
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 17
		goto a
	}
	fD = kx
	goto b3
hL:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 24
	tX = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(tX)))
	tY = *(*int32)(unsafe.Add(a, uint32(bd)))
	tZ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	t0 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	t2 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	t3 = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	c0 = tY
	fy = tZ
	fz = t0
	fA = t1
	fB = t2
	kt = t3
	goto hM
hU:
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = 0
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 4
	um = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c0
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = fA
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = fB
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = fC
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 24
	kx = 0
	goto L
hN:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 4
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ku = ua
	goto hO
hP:
	m.StepsLeft = b - 1
	uc = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	fC = uc
	goto hQ
hR:
	m.StepsLeft = b - 1
	ue = Fn2194(m, c0, fy, fz, fA, fB, fC)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		goto hU
	}
	kw = ue
	goto hS
hT:
	kx = kw
	goto L
b5:
	c1 = 0
	ut = base.B2i32(G == c1)
	if G == c1 {
		fF = G
		fG = c1
		fH = ut
		goto M
	}
	fE = G & 3
	if fE != 0 {
		fF = G
		fG = c1
		fH = fE
		goto M
	}
	kA = *(*int32)(unsafe.Add(a, uint32(G)))
	fF = kA
	fG = int32(uint32(kA) >> 31)
	fH = fE
M:
	fI = fF
	c2 = fG
	fJ = fH
	goto b6
b7:
	m.StepsLeft = b - 1
	uv = Fn5217(m, A, z, c2)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		d = fI
		e = c2
		f = bc
		g = fJ
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 18
		goto a
	}
	fK = uv
	goto b8
ca:
	if c3 != 0 {
		c9 = fL
		fT = c3
		da = fM
		db = fN
		goto s
	}
	kB = A & 2
	goto cb
cd:
	if A == 0 {
		goto N
	}
	if bf != 0 {
		goto N
	}
	kD = *(*int32)(unsafe.Add(a, uint32(A)))
	uA = base.B2i32(kD&31 == 10)
	if kD&31 == 10 {
		c9 = aI
		fT = uA
		da = aJ
		db = bf
		goto s
	}
N:
	uB = *(*int32)(unsafe.Add(a, _consts[44]))
	bJ = uB
	goto ce
cf:
	kE = uC
	goto cg
ch:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(c == 19) != 0 {
		goto hV
	}
	fO = bJ
hW:
	uG = m.G1
	if uG == 0 {
		goto hX
	}
hY:
	c4 = fO
	goto ci
hV:
	m.StepsLeft = b - 1
	uE = Fn6292(m, 16912029, 8)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		d = aI
		e = bJ
		f = aJ
		g = bf
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 19
		goto a
	}
	fO = uE
	goto hW
hX:
	*(*int32)(unsafe.Add(a, _consts[44])) = fO
	goto hY
cj:
	fP = 0
	uI = m.G1
	if uI == 2 {
		goto hZ
	}
	c6 = A
	fQ = c4
	fR = fP
	fS = fP
h0:
	uR = m.G1
	uS = m.G1
	if uS == 2 {
		goto h1
	}
	kF = fP
h2:
	if base.B2i32(uR == 0)|base.B2i32(kF == 0) != 0 {
		goto h3
	}
	kH = c6
h4:
	u1 = m.G1
	if u1 == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	vb = m.G1
	if vb == 1 {
		d = aI
		e = c4
		f = aJ
		g = bf
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 20
		goto a
	}
	a0 = kI
	goto ck
hZ:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 16
	uM = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(uM)))
	uN = *(*int32)(unsafe.Add(a, uint32(c5)))
	uO = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	uQ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = uN
	fQ = uO
	fR = uP
	fS = uQ
	goto h0
h6:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = kG
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = fS
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 16
	kI = 0
	goto O
h1:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 4
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	kF = uY
	goto h2
h3:
	kG = 0
	m.StepsLeft = b - 1
	uZ = Fn6990(m, c6, fQ, fR, fS, 10, kG)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		goto h6
	}
	kH = uZ
	goto h4
h5:
	kI = kH
	goto O
cl:
	c8 = base.B2i32(a0&-3 == 0)
	if a0&-3 == 0 {
		al = aI
		bX = a0
		aE = aJ
		aF = c8
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	vd = base.B2i32(a0 == 10)
	if a0 == 10 {
		al = aI
		bX = vd
		aE = aJ
		aF = c8
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	kJ = base.B2i32(z == 2)
	if z == 2 {
		T = aI
		kM = kJ
		aj = aJ
		fU = c8
		goto co
	}
	al = aI
	bX = kJ
	aE = aJ
	aF = c8
	aw = y
	V = z
	am = A
	B = s
	C = t
	D = u
	E = v
	F = w
	goto c
cm:
	kK = base.B2i32(z != 2)
	if z != 2 {
		al = c9
		bX = kK
		aE = da
		aF = db
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	kL = kK
	goto cn
cp:
	vg = m.G0
	kN = 16
	fV = vg - kN
	m.G0 = fV
	kO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = kO
	vh = *(*int32)(unsafe.Add(a, uint32(kO+8)))
	m.StepsLeft = b - 1
	vi = Fn6941(m, vh)
	a = m.M
	b = m.StepsLeft
	m.G0 = fV + kN
	dc = base.B2i32(base.B2i32(vi != 0) == 0)
	goto cq
cr:
	if dc == 0 {
		goto h7
	}
	vk = m.G0
	fW = vk - 16
	m.G0 = fW
	kP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = kP
	vl = *(*int32)(unsafe.Add(a, uint32(kP+8)))
	m.StepsLeft = b - 1
	kQ = Fn6958(m, vl)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		goto h8
	}
	dd = 0
h9:
	m.G0 = fW + 16
	kR = 0
	kS = base.B2i32(dd&1 == kR)
	if kS == kR {
		goto ia
	}
	m.StepsLeft = b - 1
	vo = Fn6298(m, dd)
	a = m.M
	b = m.StepsLeft
	kT = vo
ib:
	de = kT
	fX = kS
	goto cs
h7:
	kZ = dc
	k0 = fU
	k1 = 3
	goto cv
h8:
	vm = *(*int32)(unsafe.Add(a, uint32(kQ+8)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm+32)))
	dd = vn
	goto h9
ia:
	kT = dd<<8 | 14
	goto ib
ct:
	bK = 0
	vq = m.G1
	if vq == 2 {
		goto ic
	}
	df = T
	fY = de
	fZ = bK
	f0 = bK
	f1 = bK
	kU = bK
id:
	vB = m.G1
	if vB == 2 {
		goto ie
	}
	kV = bK
ig:
	vI = m.G1
	if vI == 0 {
		goto ih
	}
	f2 = kU
ii:
	vK = m.G1
	kW = 0
	if base.B2i32(vK == kW)|base.B2i32(kV == kW) != 0 {
		goto ij
	}
	kX = df
ik:
	vN = m.G1
	if vN == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	vX = m.G1
	if vX == 1 {
		d = T
		e = de
		f = aj
		g = fX
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 21
		goto a
	}
	f3 = kY
	goto cu
ic:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 24
	vu = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(vu)))
	vv = *(*int32)(unsafe.Add(a, uint32(bg)))
	vw = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	vx = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	vz = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	vA = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	df = vv
	fY = vw
	fZ = vx
	f0 = vy
	f1 = vz
	kU = vA
	goto id
im:
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = 0
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + 4
	vT = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = df
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = f0
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = f2
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW + 24
	kY = 0
	goto P
ie:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	kV = vH
	goto ig
ih:
	m.StepsLeft = b - 1
	vJ = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	f2 = vJ
	goto ii
ij:
	m.StepsLeft = b - 1
	vL = Fn2194(m, df, fY, fZ, f0, f1, f2)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		goto im
	}
	kX = vL
	goto ik
il:
	kY = kX
	goto P
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+224)) = ae
	bL = r + 224
	goto cy
cz:
	k3 = 1
	m.StepsLeft = b - 1
	v1 = Fn6978(m, U, 43, k3, bL)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == k3 {
		d = T
		e = bL
		f = aj
		g = dg
		h = f4
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 22
		goto a
	}
	H = v1
	goto cA
cB:
	m.StepsLeft = b - 1
	v4 = Fn7129(m, H)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		d = T
		e = bL
		f = aj
		g = dg
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 23
		goto a
	}
	J = v4
	goto cC
cD:
	f5 = dg
	goto cE
cF:
	if f5 == 0 {
		goto in
	}
	k4 = base.B2i32(J != 6)
	if k4 == 0 {
		lf = k4
		dn = ae
		do = H
		goto c1
	}
	v9 = base.B2i32(uint32(J) < 4)
	if uint32(J) < 4 {
		k9 = J
		dm = v9
		goto cS
	}
	wa = *(*int32)(unsafe.Add(a, _consts[3]))
	dh = wa
	goto cG
in:
	v8 = base.B2i32(J != 1)
	if J != 1 {
		bN = J
		dl = v8
		goto t
	}
	x = H
	goto b
cH:
	m.StepsLeft = b - 1
	wc = Fn4428(m, J, dh)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		d = T
		e = J
		f = aj
		g = dh
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 24
		goto a
	}
	di = wc
	goto cI
cJ:
	wf = base.B2i32(di == 0)
	if di == 0 {
		lZ = T
		aU = J
		gK = aj
		gL = wf
		gM = H
		l1 = ae
		gN = U
		hZ = s
		h0 = t
		h1 = u
		ia = v
		ib = w
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = 1
	dj = r + 208
	goto cK
cL:
	k5 = 1
	m.StepsLeft = b - 1
	wh = Fn6978(m, J, 135, k5, dj)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == k5 {
		d = T
		e = J
		f = aj
		g = dj
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 25
		goto a
	}
	bM = wh
	goto cM
cN:
	k6 = 1
	m.StepsLeft = b - 1
	wk = Fn1615(m, bM, J, k6)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == k6 {
		d = T
		e = J
		f = aj
		g = bM
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 26
		goto a
	}
	dk = wk
	goto cO
cP:
	if dk != 0 {
		bN = dk
		dl = bM
		goto t
	}
	x = H
	goto b
cQ:
	k7 = base.B2i32(bN < 0)
	if bN < 0 {
		lb = k7
		lc = dl
		ld = ae
		goto cY
	}
	k8 = k7
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = 5
	bO = r + 176
	goto cU
cV:
	la = 1
	m.StepsLeft = b - 1
	wq = Fn6978(m, ae, 42, la, bO)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == la {
		d = T
		e = bO
		f = aj
		g = dm
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 27
		goto a
	}
	f6 = wq
	goto cW
cX:
	k2 = bO
	dg = dm
	f4 = H
	ae = f6
	U = H
	goto cw
cZ:
	le = lb
	goto c0
c2:
	dp = lf
	goto c3
c4:
	if dp != 0 {
		gs = T
		gt = do
		gu = aj
		gv = dp
		dB = H
		gw = dn
		dC = U
		goto dB
	}
	ww = m.G0
	lg = 16
	f7 = ww - lg
	m.G0 = f7
	lh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = lh
	wx = *(*int32)(unsafe.Add(a, uint32(lh+8)))
	m.StepsLeft = b - 1
	wy = Fn6941(m, wx)
	a = m.M
	b = m.StepsLeft
	m.G0 = f7 + lg
	dq = base.B2i32(wy != 0)
	goto c5
c6:
	if dq != 0 {
		gg = do
		ls = dq
		goto da
	}
	wA = m.G0
	f8 = wA - 16
	m.G0 = f8
	li = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = li
	wB = *(*int32)(unsafe.Add(a, uint32(li+8)))
	m.StepsLeft = b - 1
	lj = Fn6958(m, wB)
	a = m.M
	b = m.StepsLeft
	if lj != 0 {
		goto io
	}
	dr = 0
ip:
	m.G0 = f8 + 16
	lk = 0
	ll = base.B2i32(dr&1 == lk)
	if ll == lk {
		goto iq
	}
	m.StepsLeft = b - 1
	wE = Fn6298(m, dr)
	a = m.M
	b = m.StepsLeft
	lm = wE
ir:
	ds = lm
	f9 = ll
	goto c7
io:
	wC = *(*int32)(unsafe.Add(a, uint32(lj+8)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC+32)))
	dr = wD
	goto ip
iq:
	lm = dr<<8 | 14
	goto ir
c8:
	bP = 0
	wG = m.G1
	if wG == 2 {
		goto is
	}
	dt = T
	ga = ds
	gb = bP
	gc = bP
	gd = bP
	ln = bP
it:
	wR = m.G1
	if wR == 2 {
		goto iu
	}
	lo = bP
iv:
	wY = m.G1
	if wY == 0 {
		goto iw
	}
	ge = ln
ix:
	w0 = m.G1
	lp = 0
	if base.B2i32(w0 == lp)|base.B2i32(lo == lp) != 0 {
		goto iy
	}
	lq = dt
iz:
	w3 = m.G1
	if w3 == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xd = m.G1
	if xd == 1 {
		d = T
		e = ds
		f = aj
		g = f9
		h = H
		i = dn
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 28
		goto a
	}
	gf = lr
	goto c9
is:
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ - 24
	wK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(wK)))
	wL = *(*int32)(unsafe.Add(a, uint32(bi)))
	wM = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	wN = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	wP = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	wQ = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	dt = wL
	ga = wM
	gb = wN
	gc = wO
	gd = wP
	ln = wQ
	goto it
iB:
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = 0
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 + 4
	w9 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dt
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = gd
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = ge
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + 24
	lr = 0
	goto Q
iu:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 4
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	lo = wX
	goto iv
iw:
	m.StepsLeft = b - 1
	wZ = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ge = wZ
	goto ix
iy:
	m.StepsLeft = b - 1
	w1 = Fn2194(m, dt, ga, gb, gc, gd, ge)
	a = m.M
	b = m.StepsLeft
	w2 = m.G1
	if w2 == 1 {
		goto iB
	}
	lq = w1
	goto iz
iA:
	lr = lq
	goto Q
db:
	lt = 1
	gh = U >> (uint(lt) % 32)
	gi = H >> (uint(lt) % 32)
	xg = base.B2i32(gi < gh)
	if gi < gh {
		x = gg
		goto b
	}
	lu = 1
	lv = xg
	lw = gh - lu
	lx = gi + lu
	goto dc
de:
	if 0 <= ak^au {
		goto iC
	}
	xj = base.I32_div_s(ak+au, int32(2))
	gm = xj
iD:
	lA = 1
	aK = gm
	av = gm<<(uint(lA)%32) | lA
	aR = gj
	goto df
iC:
	xi = base.I32_div_s(au-ak, int32(2))
	gm = ak + xi
	goto iD
dg:
	m.StepsLeft = b - 1
	xl = Fn7129(m, av)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		d = aK
		e = av
		f = gk
		g = aR
		h = gl
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 29
		goto a
	}
	Q = xl
	goto dh
di:
	gn = gk
	goto dj
dk:
	if gn == 0 {
		goto iE
	}
	lB = base.B2i32(Q != 6)
	if lB == 0 {
		goto iF
	}
	lC = 0
	lD = base.B2i32(4 <= uint32(Q))
	if lD == lC {
		gp = lD
		gq = lC
		goto u
	}
	xq = *(*int32)(unsafe.Add(a, _consts[3]))
	du = xq
	goto dl
iE:
	xp = base.B2i32(Q == 1)
	if Q == 1 {
		x = av
		goto b
	}
	gp = xp
	gq = int32(uint32(Q) >> 31)
	goto u
iF:
	dy = av
	gr = lB
	bR = 1
	goto dy
dm:
	m.StepsLeft = b - 1
	xs = Fn4428(m, Q, du)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		d = aK
		e = av
		f = du
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 30
		goto a
	}
	dv = xs
	goto dn
do:
	xv = base.B2i32(dv == 0)
	if dv == 0 {
		l6 = aK
		l7 = av
		gP = xv
		gQ = aR
		aV = Q
		gR = ak
		gS = au
		h2 = s
		h3 = t
		h4 = u
		ic = v
		id = w
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = 1
	dw = r + 160
	goto dp
dq:
	lE = 1
	m.StepsLeft = b - 1
	xx = Fn6978(m, Q, 135, lE, dw)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == lE {
		d = aK
		e = av
		f = dw
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 31
		goto a
	}
	dx = xx
	goto dr
ds:
	lF = 1
	m.StepsLeft = b - 1
	xA = Fn1615(m, dx, Q, lF)
	a = m.M
	b = m.StepsLeft
	xB = m.G1
	if xB == lF {
		d = aK
		e = av
		f = dx
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 32
		goto a
	}
	bQ = xA
	goto dt
du:
	lG = dx
	lH = bQ
	goto dv
dw:
	lI = av
	goto dx
dz:
	if bR != 0 {
		goto iG
	}
	dz = aK
iH:
	dA = dz + 1
	if bR != 0 {
		goto iI
	}
	bS = au
iJ:
	lJ = base.B2i32(dA < bS)
	if dA < bS {
		ly = lJ
		gj = dy
		gk = gr
		lz = dA
		gl = bR
		ak = dz
		au = bS
		goto dd
	}
	lK = lJ
	lL = dA
	lM = dz
	lN = bS
	goto dA
iG:
	dz = ak
	goto iH
iI:
	bS = aK
	goto iJ
dC:
	m.StepsLeft = b - 1
	xI = Fn5217(m, dC, dB, 0)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		d = gs
		e = gt
		f = gu
		g = gv
		h = dB
		i = gw
		j = dC
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 33
		goto a
	}
	gx = xI
	goto dD
dF:
	xM = *(*int32)(unsafe.Add(a, _consts[6]))
	if aS == 0 {
		goto R
	}
	if aS&3 != 0 {
		goto R
	}
	bT = aS + 4
f:
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dD == 0 {
		goto iK
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	if xN&8220 != 0 {
		goto iL
	}
	lS = dD
iM:
	gD = lS
iN:
	*(*int32)(unsafe.Add(a, uint32(r))) = gD
	gE = gD
	dE = xM
	goto dG
R:
	switch aS {
	case 0:
		bT = 18652948
		goto f
	default:
	case 2:
		goto iO
	case 6:
		goto iP
	}
	if aS&1 != 0 {
		goto iQ
	}
	lQ = 18654428
iR:
	bT = lQ
	goto f
iP:
	bT = 18652944
	goto f
iO:
	bT = 18652940
	goto f
iQ:
	lQ = 18652876
	goto iR
iK:
	gD = 0
	goto iN
iL:
	lR = dD
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(lR+20)))
	xO = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	if xO&8220 != 0 {
		lR = gC
		goto iS
	}
	lS = gC
	goto iM
dH:
	m.StepsLeft = b - 1
	Fn2345(m, dE, 16935172, r)
	a = m.M
	b = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		d = gE
		e = dE
		f = gy
		g = gz
		h = aS
		i = gA
		j = gB
		l = hT
		n = hU
		o = hV
		p = h6
		q = h7
		k = 34
		goto a
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	xT = *(*int32)(unsafe.Add(a, _consts[6]))
	if aT == 0 {
		goto S
	}
	if aT&3 != 0 {
		goto S
	}
	bU = aT + 4
g:
	dF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dF == 0 {
		goto iT
	}
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if xU&8220 != 0 {
		goto iU
	}
	lX = dF
iV:
	lY = lX
iW:
	*(*int32)(unsafe.Add(a, uint32(r)+240)) = lY
	dG = r + 240
	dH = xT
	goto dM
S:
	switch aT {
	case 0:
		bU = 18652948
		goto g
	default:
	case 2:
		goto iX
	case 6:
		goto iY
	}
	if aT&1 != 0 {
		goto iZ
	}
	lV = 18654428
i0:
	bU = lV
	goto g
iY:
	bU = 18652944
	goto g
iX:
	bU = 18652940
	goto g
iZ:
	lV = 18652876
	goto i0
iT:
	lY = 0
	goto iW
iU:
	lW = dF
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(lW+20)))
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	if xV&8220 != 0 {
		lW = gJ
		goto i1
	}
	lX = gJ
	goto iV
dN:
	m.StepsLeft = b - 1
	Fn2345(m, dH, 16935172, dG)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		d = dG
		e = dH
		f = gF
		g = gG
		h = gH
		i = aT
		j = gI
		l = hW
		n = hX
		o = hY
		p = h8
		q = h9
		k = 35
		goto a
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	x0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if aU == 0 {
		goto T
	}
	if aU&3 != 0 {
		goto T
	}
	bV = aU + 4
h:
	dI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dI == 0 {
		goto i2
	}
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(dI))))
	if x1&8220 != 0 {
		goto i3
	}
	l4 = dI
i4:
	l5 = l4
i5:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = l5
	dJ = r + 192
	dK = x0
	goto dS
T:
	switch aU {
	case 0:
		bV = 18652948
		goto h
	default:
	case 2:
		goto i6
	case 6:
		goto i7
	}
	if aU&1 != 0 {
		goto i8
	}
	l2 = 18654428
i9:
	bV = l2
	goto h
i7:
	bV = 18652944
	goto h
i6:
	bV = 18652940
	goto h
i8:
	l2 = 18652876
	goto i9
i2:
	l5 = 0
	goto i5
i3:
	l3 = dI
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if x2&8220 != 0 {
		l3 = gO
		goto ja
	}
	l4 = gO
	goto i4
dT:
	m.StepsLeft = b - 1
	Fn2345(m, dK, 16935172, dJ)
	a = m.M
	b = m.StepsLeft
	x4 = m.G1
	if x4 == 1 {
		d = dJ
		e = aU
		f = gK
		g = gL
		h = gM
		i = dK
		j = gN
		l = hZ
		n = h0
		o = h1
		p = ia
		q = ib
		k = 36
		goto a
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	x7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if aV == 0 {
		goto U
	}
	if aV&3 != 0 {
		goto U
	}
	bW = aV + 4
i:
	dL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dL == 0 {
		goto jb
	}
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if x8&8220 != 0 {
		goto jc
	}
	ma = dL
jd:
	mb = ma
je:
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = mb
	dM = r + 144
	dN = x7
	goto dY
U:
	switch aV {
	case 0:
		bW = 18652948
		goto i
	default:
	case 2:
		goto jf
	case 6:
		goto jg
	}
	if aV&1 != 0 {
		goto jh
	}
	l8 = 18654428
ji:
	bW = l8
	goto i
jg:
	bW = 18652944
	goto i
jf:
	bW = 18652940
	goto i
jh:
	l8 = 18652876
	goto ji
jb:
	mb = 0
	goto je
jc:
	l9 = dL
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	if x9&8220 != 0 {
		l9 = gT
		goto jj
	}
	ma = gT
	goto jd
dZ:
	m.StepsLeft = b - 1
	Fn2345(m, dN, 16935172, dM)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		d = dM
		e = dN
		f = gP
		g = gQ
		h = aV
		i = gR
		j = gS
		l = h2
		n = h3
		o = h4
		p = ic
		q = id
		k = 37
		goto a
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	bY = bX
	goto d3
d4:
	if bY != 0 {
		ml = bY
		dS = aF
		goto ee
	}
	if aw != 0 {
		L = al
		b2 = bY
		bk = aF
		goto d
	}
	if V == 0 {
		goto V
	}
	if V&2 != 0 {
		goto V
	}
	mc = *(*int32)(unsafe.Add(a, uint32(V)))
	yf = base.B2i32(mc&31 == 10)
	if mc&31 == 10 {
		L = al
		b2 = yf
		bk = aF
		goto d
	}
V:
	yg = *(*int32)(unsafe.Add(a, _consts[44]))
	bZ = yg
	goto d5
d6:
	md = yh
	goto d7
d8:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(c == 38) != 0 {
		goto jk
	}
	gU = bZ
jl:
	yl = m.G1
	if yl == 0 {
		goto jm
	}
jn:
	dO = gU
	goto d9
jk:
	m.StepsLeft = b - 1
	yj = Fn6292(m, 16912029, 8)
	a = m.M
	b = m.StepsLeft
	yk = m.G1
	if yk == 1 {
		d = al
		e = bZ
		f = aE
		g = aF
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 38
		goto a
	}
	gU = yj
	goto jl
jm:
	*(*int32)(unsafe.Add(a, _consts[44])) = gU
	goto jn
ea:
	gV = 0
	yn = m.G1
	if yn == 2 {
		goto jo
	}
	dQ = V
	gW = dO
	gX = gV
	gY = gV
jp:
	yw = m.G1
	yx = m.G1
	if yx == 2 {
		goto jq
	}
	me = gV
jr:
	if base.B2i32(yw == 0)|base.B2i32(me == 0) != 0 {
		goto js
	}
	mg = dQ
jt:
	yG = m.G1
	if yG == 0 {
		goto ju
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	yQ = m.G1
	if yQ == 1 {
		d = al
		e = dO
		f = aE
		g = aF
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 39
		goto a
	}
	a1 = mh
	goto eb
jo:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 16
	yr = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(dP)))
	yt = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	yu = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	yv = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = ys
	gW = yt
	gX = yu
	gY = yv
	goto jp
jv:
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = mf
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL + 4
	yM = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = gY
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 16
	mh = 0
	goto W
jq:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 4
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	me = yD
	goto jr
js:
	mf = 0
	m.StepsLeft = b - 1
	yE = Fn6990(m, dQ, gW, gX, gY, 10, mf)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		goto jv
	}
	mg = yE
	goto jt
ju:
	mh = mg
	goto W
ec:
	gZ = base.B2i32(10 < uint32(a1))
	if 10 < uint32(a1) {
		L = al
		b2 = a1
		bk = gZ
		goto d
	}
	mi = base.B2i32(int32(1)<<(uint(a1)%32)&1029 == 0)
	if int32(1)<<(uint(a1)%32)&1029 == 0 {
		L = al
		b2 = mi
		bk = gZ
		goto d
	}
	mj = mi
	mk = gZ
	goto ed
ef:
	yT = *(*int32)(unsafe.Add(a, _consts[6]))
	b0 = yT
	goto eg
eh:
	dT = 0
	yV = m.G1
	if yV == 2 {
		goto jw
	}
	a2 = am
	mm = dT
	mn = dT
	mo = dT
jx:
	y4 = m.G1
	if y4 == 2 {
		goto jy
	}
	mp = dT
jz:
	zb = m.G1
	if zb == 0 {
		goto jA
	}
	g1 = a2
	dV = mm
	g2 = mn
	g3 = mo
jB:
	zf = m.G1
	mr = 0
	if base.B2i32(zf == mr)|base.B2i32(mp == mr) != 0 {
		goto jC
	}
	dW = dV
jD:
	zi = m.G1
	if zi == 0 {
		goto jE
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	zu = m.G1
	if zu == 1 {
		d = al
		e = b0
		f = aE
		g = dS
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 40
		goto a
	}
	g5 = mt
	goto ei
jw:
	yW = m.G2
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = yY - 16
	yZ = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	y1 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	y3 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	a2 = y0
	mm = y1
	mn = y3
	mo = y2
	goto jx
jF:
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zm))) = 0
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + 4
	zq = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = g1
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = g2
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt + 16
	mt = 0
	goto X
jy:
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 - 4
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	mp = za
	goto jz
jA:
	zc = m.G0
	g0 = zc - 16
	m.G0 = g0
	if a2 == 0 {
		goto Y
	}
	if a2&3 != 0 {
		goto Y
	}
	b1 = a2 + 4
j:
	zd = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.StepsLeft = b - 1
	ze = Fn4409(m, zd)
	a = m.M
	b = m.StepsLeft
	g1 = 0
	dV = ze
	g2 = g0 + 15
	g3 = g0
	goto jB
Y:
	switch a2 {
	case 0:
		b1 = 18652948
		goto j
	default:
	case 2:
		goto jG
	case 6:
		goto jH
	}
	if a2&1 != 0 {
		goto jI
	}
	mq = 18654428
jJ:
	b1 = mq
	goto j
jH:
	b1 = 18652944
	goto j
jG:
	b1 = 18652940
	goto j
jI:
	mq = 18652876
	goto jJ
jC:
	m.StepsLeft = b - 1
	zg = Fn6783(m, dV, g2, 3956)
	a = m.M
	b = m.StepsLeft
	zh = m.G1
	if zh == 1 {
		goto jF
	}
	dW = zg
	goto jD
jE:
	if dW == 2 {
		g4 = g1
		goto Z
	}
	ms = dW + 16
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+1)))
	if zj&32 == 0 {
		g4 = ms
		goto Z
	}
	zk = *(*int32)(unsafe.Add(a, uint32(ms)))
	g4 = zk
Z:
	m.G0 = g3 + 16
	mt = g4
	goto X
ej:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = g5
	dY = r + 128
	goto ek
el:
	m.StepsLeft = b - 1
	Fn2345(m, b0, 16806346, dY)
	a = m.M
	b = m.StepsLeft
	zx = m.G1
	if zx == 1 {
		d = dY
		e = b0
		f = aE
		g = dS
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 41
		goto a
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	zA = m.G0
	mu = 16
	g6 = zA - mu
	m.G0 = g6
	mv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = mv
	zB = *(*int32)(unsafe.Add(a, uint32(mv+8)))
	m.StepsLeft = b - 1
	zC = Fn6941(m, zB)
	a = m.M
	b = m.StepsLeft
	m.G0 = g6 + mu
	dZ = base.B2i32(base.B2i32(zC != 0) == 0)
	goto ep
eq:
	if dZ != 0 {
		hK = L
		nq = dZ
		nr = aE
		ns = bk
		nt = aw
		nu = V
		nv = am
		goto fI
	}
	mw = 2
	mx = -1
	goto er
et:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = af
	d2 = r + 112
	goto eu
ev:
	mz = 1
	m.StepsLeft = b - 1
	zG = Fn6978(m, W, 43, mz, d2)
	a = m.M
	b = m.StepsLeft
	zH = m.G1
	if zH == mz {
		d = L
		e = ax
		f = d0
		g = d2
		h = af
		i = W
		j = d1
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 42
		goto a
	}
	K = zG
	goto ew
ex:
	m.StepsLeft = b - 1
	zJ = Fn7129(m, K)
	a = m.M
	b = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		d = L
		e = ax
		f = d0
		g = K
		h = af
		i = W
		j = d1
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 43
		goto a
	}
	I = zJ
	goto ey
ez:
	g7 = d0
	goto eA
eB:
	if g7 == 0 {
		goto jK
	}
	if I == 6 {
		d8 = I
		b5 = K
		goto eO
	}
	zO = base.B2i32(uint32(I) < 4)
	if uint32(I) < 4 {
		b6 = ax
		b7 = zO
		g9 = af
		b8 = I
		goto w
	}
	zP = *(*int32)(unsafe.Add(a, _consts[3]))
	d3 = zP
	goto eC
jK:
	zN = base.B2i32(I != 1)
	if I != 1 {
		d7 = zN
		b4 = I
		goto v
	}
	x = K
	goto b
eD:
	m.StepsLeft = b - 1
	zR = Fn4428(m, I, d3)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		d = L
		e = ax
		f = d3
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 44
		goto a
	}
	d4 = zR
	goto eE
eF:
	if d4 == 0 {
		ne = L
		nf = ax
		hA = d4
		hB = K
		hC = af
		hD = W
		aX = I
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = 1
	d5 = r + 96
	goto eG
eH:
	mA = 1
	m.StepsLeft = b - 1
	zV = Fn6978(m, I, 135, mA, d5)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == mA {
		d = L
		e = ax
		f = d5
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 45
		goto a
	}
	b3 = zV
	goto eI
eJ:
	mB = 1
	m.StepsLeft = b - 1
	zY = Fn1615(m, b3, I, mB)
	a = m.M
	b = m.StepsLeft
	zZ = m.G1
	if zZ == mB {
		d = L
		e = ax
		f = b3
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 46
		goto a
	}
	d6 = zY
	goto eK
eL:
	if d6 != 0 {
		d7 = b3
		b4 = d6
		goto v
	}
	x = K
	goto b
eM:
	mD = b4
	mE = d7
	goto eN
eP:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 5
	d9 = r + 32
	goto eQ
eR:
	mF = 1
	m.StepsLeft = b - 1
	z4 = Fn6978(m, af, 42, mF, d9)
	a = m.M
	b = m.StepsLeft
	z5 = m.G1
	if z5 == mF {
		d = L
		e = d9
		f = b5
		g = K
		h = af
		i = W
		j = d8
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 47
		goto a
	}
	g8 = z4
	goto eS
eT:
	ax = b5
	d0 = b5
	my = K
	af = g8
	W = K
	d1 = d8
	goto es
eU:
	ea = g9
	goto eV
eW:
	if ea != 0 {
		hu = L
		hv = b6
		hw = b7
		en = K
		hx = ea
		eo = W
		hy = b8
		goto ft
	}
	z9 = m.G0
	mG = 16
	ha = z9 - mG
	m.G0 = ha
	mH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = mH
	Aa = *(*int32)(unsafe.Add(a, uint32(mH+8)))
	m.StepsLeft = b - 1
	Ab = Fn6941(m, Aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = ha + mG
	eb = base.B2i32(Ab != 0)
	goto eX
eY:
	if eb != 0 {
		hj = b6
		hk = K
		goto e2
	}
	Ad = m.G0
	hb = Ad - 16
	m.G0 = hb
	mI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = mI
	Ae = *(*int32)(unsafe.Add(a, uint32(mI+8)))
	m.StepsLeft = b - 1
	mJ = Fn6958(m, Ae)
	a = m.M
	b = m.StepsLeft
	if mJ != 0 {
		goto jL
	}
	ec = 0
jM:
	m.G0 = hb + 16
	mK = 0
	mL = base.B2i32(ec&1 == mK)
	if mL == mK {
		goto jN
	}
	m.StepsLeft = b - 1
	Ah = Fn6298(m, ec)
	a = m.M
	b = m.StepsLeft
	mM = Ah
jO:
	ed = mM
	hc = mL
	goto eZ
jL:
	Af = *(*int32)(unsafe.Add(a, uint32(mJ+8)))
	Ag = *(*int32)(unsafe.Add(a, uint32(Af+32)))
	ec = Ag
	goto jM
jN:
	mM = ec<<8 | 14
	goto jO
e0:
	b9 = 0
	Aj = m.G1
	if Aj == 2 {
		goto jP
	}
	ee = L
	hd = ed
	he = b9
	hf = b9
	hg = b9
	mN = b9
jQ:
	Au = m.G1
	if Au == 2 {
		goto jR
	}
	mO = b9
jS:
	AB = m.G1
	if AB == 0 {
		goto jT
	}
	hh = mN
jU:
	AD = m.G1
	mP = 0
	if base.B2i32(AD == mP)|base.B2i32(mO == mP) != 0 {
		goto jV
	}
	mQ = ee
jW:
	AG = m.G1
	if AG == 0 {
		goto jX
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	AQ = m.G1
	if AQ == 1 {
		d = L
		e = ed
		f = b7
		g = hc
		h = eb
		i = W
		j = b8
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 48
		goto a
	}
	hi = mR
	goto e1
jP:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 24
	An = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(An)))
	Ao = *(*int32)(unsafe.Add(a, uint32(bl)))
	Ap = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Aq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	Ar = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	As = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	At = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	ee = Ao
	hd = Ap
	he = Aq
	hf = Ar
	hg = As
	mN = At
	goto jQ
jY:
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AI))) = 0
	AJ = m.G2
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = AL + 4
	AM = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ee
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = hf
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = hg
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = hh
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP + 24
	mR = 0
	goto aa
jR:
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax - 4
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	mO = AA
	goto jS
jT:
	m.StepsLeft = b - 1
	AC = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	hh = AC
	goto jU
jV:
	m.StepsLeft = b - 1
	AE = Fn2194(m, ee, hd, he, hf, hg, hh)
	a = m.M
	b = m.StepsLeft
	AF = m.G1
	if AF == 1 {
		goto jY
	}
	mQ = AE
	goto jW
jX:
	mR = mQ
	goto aa
e3:
	mS = 1
	ef = hk >> (uint(mS) % 32)
	hl = W >> (uint(mS) % 32)
	AT = base.B2i32(hl < ef)
	if hl < ef {
		x = hj
		goto b
	}
	mT = 1
	mU = ef
	mV = AT
	mW = ef - mT
	mX = hl + mT
	goto e4
e6:
	if 0 <= an^ay {
		goto jZ
	}
	AW = base.I32_div_s(an+ay, int32(2))
	hp = AW
j0:
	m0 = 1
	aL = hp
	az = hp<<(uint(m0)%32) | m0
	aW = hm
	goto e7
jZ:
	AV = base.I32_div_s(ay-an, int32(2))
	hp = an + AV
	goto j0
e8:
	m.StepsLeft = b - 1
	AY = Fn7129(m, az)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		d = aL
		e = az
		f = hn
		g = aW
		h = ho
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 49
		goto a
	}
	R = AY
	goto e9
fa:
	hq = hn
	goto fb
fc:
	if hq == 0 {
		goto j1
	}
	m1 = base.B2i32(R != 6)
	if m1 == 0 {
		goto j2
	}
	m2 = 0
	m3 = base.B2i32(4 <= uint32(R))
	if m3 == m2 {
		hr = m3
		hs = m2
		goto x
	}
	A3 = *(*int32)(unsafe.Add(a, _consts[3]))
	eg = A3
	goto fd
j1:
	A2 = base.B2i32(R == 1)
	if R == 1 {
		x = az
		goto b
	}
	hr = A2
	hs = int32(uint32(R) >> 31)
	goto x
j2:
	ek = az
	ht = m1
	cb = 1
	goto fq
fe:
	m.StepsLeft = b - 1
	A5 = Fn4428(m, R, eg)
	a = m.M
	b = m.StepsLeft
	A6 = m.G1
	if A6 == 1 {
		d = aL
		e = az
		f = eg
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 50
		goto a
	}
	eh = A5
	goto ff
fg:
	if eh == 0 {
		nk = aL
		nl = az
		hF = eh
		hG = aW
		aY = R
		hH = an
		hI = ay
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 1
	ei = r - -64
	goto fh
fi:
	m4 = 1
	m.StepsLeft = b - 1
	A9 = Fn6978(m, R, 135, m4, ei)
	a = m.M
	b = m.StepsLeft
	Ba = m.G1
	if Ba == m4 {
		d = aL
		e = az
		f = ei
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 51
		goto a
	}
	ej = A9
	goto fj
fk:
	m5 = 1
	m.StepsLeft = b - 1
	Bc = Fn1615(m, ej, R, m5)
	a = m.M
	b = m.StepsLeft
	Bd = m.G1
	if Bd == m5 {
		d = aL
		e = az
		f = ej
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 52
		goto a
	}
	ca = Bc
	goto fl
fm:
	m6 = ej
	m7 = ca
	goto fn
fo:
	m8 = az
	goto fp
fr:
	if cb != 0 {
		goto j3
	}
	el = aL
j4:
	em = el + 1
	if cb != 0 {
		goto j5
	}
	cc = ay
j6:
	m9 = base.B2i32(em < cc)
	if em < cc {
		mY = m9
		hm = ek
		hn = ht
		mZ = em
		ho = cb
		an = el
		ay = cc
		goto e5
	}
	na = m9
	nb = em
	nc = el
	nd = cc
	goto fs
j3:
	el = an
	goto j4
j5:
	cc = aL
	goto j6
fu:
	m.StepsLeft = b - 1
	Bk = Fn5217(m, en, eo, 0)
	a = m.M
	b = m.StepsLeft
	Bl = m.G1
	if Bl == 1 {
		d = hu
		e = hv
		f = hw
		g = en
		h = hx
		i = eo
		j = hy
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 53
		goto a
	}
	hz = Bk
	goto fv
fx:
	Bo = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX == 0 {
		goto ab
	}
	if aX&3 != 0 {
		goto ab
	}
	cd = aX + 4
k:
	ep = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ep == 0 {
		goto j7
	}
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	if Bp&8220 != 0 {
		goto j8
	}
	ni = ep
j9:
	nj = ni
ka:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = nj
	eq = r + 80
	er = Bo
	goto fy
ab:
	switch aX {
	case 0:
		cd = 18652948
		goto k
	default:
	case 2:
		goto kb
	case 6:
		goto kc
	}
	if aX&1 != 0 {
		goto kd
	}
	ng = 18654428
ke:
	cd = ng
	goto k
kc:
	cd = 18652944
	goto k
kb:
	cd = 18652940
	goto k
kd:
	ng = 18652876
	goto ke
j7:
	nj = 0
	goto ka
j8:
	nh = ep
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(nh+20)))
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(hE))))
	if Bq&8220 != 0 {
		nh = hE
		goto kf
	}
	ni = hE
	goto j9
fz:
	m.StepsLeft = b - 1
	Fn2345(m, er, 16935172, eq)
	a = m.M
	b = m.StepsLeft
	Bs = m.G1
	if Bs == 1 {
		d = eq
		e = er
		f = hA
		g = hB
		h = hC
		i = hD
		j = aX
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 54
		goto a
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	Bv = *(*int32)(unsafe.Add(a, _consts[6]))
	if aY == 0 {
		goto ac
	}
	if aY&3 != 0 {
		goto ac
	}
	ce = aY + 4
l:
	es = *(*int32)(unsafe.Add(a, uint32(ce)))
	if es == 0 {
		goto kg
	}
	Bw = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if Bw&8220 != 0 {
		goto kh
	}
	no = es
ki:
	np = no
kj:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = np
	et = r + 48
	eu = Bv
	goto fE
ac:
	switch aY {
	case 0:
		ce = 18652948
		goto l
	default:
	case 2:
		goto kk
	case 6:
		goto kl
	}
	if aY&1 != 0 {
		goto km
	}
	nm = 18654428
kn:
	ce = nm
	goto l
kl:
	ce = 18652944
	goto l
kk:
	ce = 18652940
	goto l
km:
	nm = 18652876
	goto kn
kg:
	np = 0
	goto kj
kh:
	nn = es
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(nn+20)))
	Bx = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	if Bx&8220 != 0 {
		nn = hJ
		goto ko
	}
	no = hJ
	goto ki
fF:
	m.StepsLeft = b - 1
	Fn2345(m, eu, 16935172, et)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		d = et
		e = eu
		f = hF
		g = hG
		h = aY
		i = hH
		j = hI
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 55
		goto a
	}
	goto fG
fH:
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	BC = m.G0
	hL = BC - 16
	m.G0 = hL
	nw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = nw
	BD = *(*int32)(unsafe.Add(a, uint32(nw+8)))
	m.StepsLeft = b - 1
	nx = Fn6958(m, BD)
	a = m.M
	b = m.StepsLeft
	if nx != 0 {
		goto kp
	}
	ev = 0
kq:
	m.G0 = hL + 16
	if ev&1 != 0 {
		goto kr
	}
	m.StepsLeft = b - 1
	BG = Fn6298(m, ev)
	a = m.M
	b = m.StepsLeft
	ny = BG
ks:
	ew = ny
	goto fK
kp:
	BE = *(*int32)(unsafe.Add(a, uint32(nx+8)))
	BF = *(*int32)(unsafe.Add(a, uint32(BE+32)))
	ev = BF
	goto kq
kr:
	ny = ev<<8 | 14
	goto ks
fL:
	cf = 0
	BI = m.G1
	if BI == 2 {
		goto kt
	}
	ex = hK
	hM = ew
	hN = cf
	hO = cf
	hP = cf
	nz = cf
ku:
	BT = m.G1
	if BT == 2 {
		goto kv
	}
	nA = cf
kw:
	B0 = m.G1
	if B0 == 0 {
		goto kx
	}
	hQ = nz
ky:
	B2 = m.G1
	nB = 0
	if base.B2i32(B2 == nB)|base.B2i32(nA == nB) != 0 {
		goto kz
	}
	nC = ex
kA:
	B5 = m.G1
	if B5 == 0 {
		goto kB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Cf = m.G1
	if Cf == 1 {
		d = hK
		e = ew
		f = nr
		g = ns
		h = nt
		i = nu
		j = nv
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 56
		goto a
	}
	nE = nD
	goto fM
kt:
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL - 24
	BM = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(BM)))
	BN = *(*int32)(unsafe.Add(a, uint32(bn)))
	BO = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	BQ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	BR = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	BS = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	ex = BN
	hM = BO
	hN = BP
	hO = BQ
	hP = BR
	nz = BS
	goto ku
kC:
	B6 = m.G2
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = 0
	B8 = m.G2
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = Ca + 4
	Cb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ex
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = hN
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = hO
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = hQ
	Cc = m.G2
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Ce + 24
	nD = 0
	goto ad
kv:
	BU = m.G2
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = BW - 4
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	nA = BZ
	goto kw
kx:
	m.StepsLeft = b - 1
	B1 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	hQ = B1
	goto ky
kz:
	m.StepsLeft = b - 1
	B3 = Fn2194(m, ex, hM, hN, hO, hP, hQ)
	a = m.M
	b = m.StepsLeft
	B4 = m.G1
	if B4 == 1 {
		goto kC
	}
	nC = B3
	goto kA
kB:
	nD = nC
	goto ad
fN:
	m.G0 = r + 272
	m.StepsLeft = b
	return x
}
func Fn5321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, mD, mE, mF, mG, mH, z, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, gC, ex, iS int32
	var iT, iU, iV, iW, ey, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, m4, m5, m6, m7, m8, m9, na, jb, nb, nc, gD, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, gE, ez, jm, jn, jo, jp, gF, jq int32
	var gG, gH, jr, eA, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, nd int32
	var eB, ne, jD, jE, jF, n, e, f, g, i, o, d, j, p, gI, gJ int32
	var c, eC, q, r, s, aO, t, u, aP, v, w, x, nf, jG, ng, nh int32
	var cv, ni, dG, nj, eD, jH, jI, C, bu, bv, nk, jJ, nl, eE, nm, nn int32
	var jK, no, cw, np, eF, eG, jL, jM, jN, cx, cy, cz, aQ, nq, eH, jO int32
	var eI, jP, jQ, jR, gK, cA, dH, nr, gL, gM, gN, jS, gO, gP, gQ, ns int32
	var nt, jT, jU, nu, eJ, gR, cB, nv, gS, gT, nw, eK, eL, eM, nx, ny int32
	var nz, gU, nA, jV, eN, gV, eO, nB, eP, nC, bV, nD, nE, nF, nG, nH int32
	var aW, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, dI, jW, aM int32
	var jX, bW, eQ, jY, jZ, eR, j0, eS, j1, nU, nV, nW, nX, nY, nZ, n0 int32
	var cC, n1, n2, dJ, n3, eT, gW, j2, j3, gX, gY, bw, bx, eU, cD, n4 int32
	var gZ, eV, n5, j4, cE, g0, j5, n6, bX, n7, j6, n8, n9, eW, oa, ob int32
	var j7, j8, eX, j9, ka, kb, oc, kc, by, g1, eY, od, eZ, bY, oe, of int32
	var kd, og, g2, oh, oi, g3, oj, e0, ke, g4, g5, ok, ol, om, kf, on int32
	var kg, oo, kh, e1, op, e2, oq, g6, or, os, ot, ou, ov, cF, ow, ox int32
	var oy, oz, oA, oB, bZ, e3, g7, e4, ki, kj, oC, oD, oE, oF, oG, oH int32
	var oI, kk, oJ, oK, kl, e5, aR, oL, km, kn, oM, ko, g8, g9, ha, oN int32
	var kp, oO, oP, hb, oQ, oR, oS, hc, oT, oU, oV, oW, oX, oY, oZ, cG int32
	var o0, o1, o2, kq, o3, kr, o4, hd, o5, ks, o6, o7, o8, o9, kt, dK int32
	var pa, dL, dM, dN, dO, dP, pb, pc, pd, pe, pf, pg, aX, ph, pi, pj int32
	var ku, pk, e6, pl, pm, e7, he, kv, bI, cH, pn, po, pp, dQ, pq, e8 int32
	var cI, pr, cJ, ps, pt, pu, pv, pw, bn, px, py, pz, pA, pB, pC, pD int32
	var pE, pF, pG, bo, kw, kx, bz, hf, ky, e9, kz, hg, kA, pH, pI, pJ int32
	var pK, pL, pM, pN, kB, pO, pP, fa, hh, fb, kC, kD, cK, kE, kF, kG int32
	var kH, hi, cL, dR, pQ, hj, hk, hl, kI, hm, hn, kJ, kK, ho, kL, kM int32
	var hp, dS, pR, hq, fc, dT, dU, pS, pT, kN, pU, pV, hr, pW, hs, fd int32
	var kO, kP, kQ, kR, b0, kS, kT, kU, kV, ht, cM, dV, pX, hu, hv, hw int32
	var kW, hx, hy, hz, kX, kY, kZ, pY, k0, pZ, k1, fe, p0, p1, p2, p3 int32
	var p4, p5, p6, bp, p7, p8, p9, k2, qa, hA, qb, hB, k3, qc, k4, ff int32
	var qd, fg, qe, fh, qf, qg, qh, qi, qj, bJ, qk, ql, qm, qn, qo, qp int32
	var qq, qr, fi, hC, bA, fj, k5, k6, hD, k7, qs, qt, qu, qv, qw, qx int32
	var qy, k8, qz, qA, k9, la, lb, hE, hF, fk, dW, qB, hG, cN, dX, qC int32
	var hH, hI, hJ, lc, hK, hL, qD, fl, hM, qE, ld, qF, qG, le, qH, lf int32
	var fm, qI, qJ, qK, qL, qM, qN, qO, bK, qP, qQ, qR, lg, qS, fn, qT int32
	var qU, hN, hO, hP, hQ, fo, fp, hR, lh, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, qV, h7, li, cO, cP, cQ, b1, cR int32
	var cS, cT, fq, cU, cV, dY, bB, cW, cX, cY, cZ, b2, c0, c1, c2, c3 int32
	var c4, c5, qW, qX, fr, qY, qZ, q0, h8, q1, c6, bC, bD, b3, bL, c7 int32
	var bk, b4, c8, b5, fs, bE, dZ, c9, da, db, dc, dd, b6, de, b7, df int32
	var dg, q2, q3, ft, h9, dh, lj, q4, fu, q5, q6, ia, lk, ib, ic, fv int32
	var id, ie, ig, fw, ih, fx, q7, q8, q9, ii, ra, ao, k, y, A, D int32
	var I, l, b8, F, aS, ij, h, ik, bM, ap, aY, b9, bN, J, bO, aq int32
	var K, L, rb, ca, rc, ll, rd, lm, ln, fy, il, im, re, lo, bP, lp int32
	var lq, in, lr, rf, io, fz, bl, bq, rg, rh, ls, lt, lu, lv, ip, iq int32
	var bQ, ri, rj, rk, di, rl, lw, lx, d0, rm, rn, ir, is, it, ro, rp int32
	var rq, rr, iu, rs, d1, fA, fB, d2, rt, ly, lz, iv, iw, d3, ru, lA int32
	var lB, lC, ix, fC, iy, fD, rv, rw, fE, rx, lD, ry, rz, iz, rA, fF int32
	var d4, d5, dj, d6, rB, lE, lF, iA, lG, lH, aZ, lI, rC, lJ, lK, lL int32
	var lM, lN, bR, lO, aI, aN, aT, E, lP, rD, lQ, dk, aH, rE, dl, rF int32
	var rG, fG, dm, rH, fH, rI, lR, rJ, rK, lS, rL, lT, fI, d7, rM, lU int32
	var rN, rO, fJ, rP, rQ, iB, fK, rR, fL, fM, br, rS, lV, lW, iC, iD int32
	var iE, iF, lX, lY, lZ, rT, l9, iG, ma, mb, mc, rU, md, iH, dn, d8 int32
	var fN, rV, me, mf, iI, mg, mh, mi, rW, mj, a0, a1, a2, aU, a3, a4 int32
	var a5, bs, a6, a7, bm, aV, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, rX, fO, rY, mk, rZ, r0, iJ, r1, cb, do, dp, cc, dq, dr, ds int32
	var ml, bS, cd, iK, bT, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var r2, fP, r3, mm, r4, r5, mn, r6, iL, mo, fQ, fR, fS, d9, fT, fU int32
	var fV, mp, fW, fX, iM, ea, fY, eb, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, r7, f8, r8, mq, r9, sa, mr, sb, ms, f9, ga, gb, ec, gc, gd int32
	var ge, mt, gf, gg, iN, ed, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, sc, gt, sd, mu, se, sf, iO, sg, ee, ef, eg, dE, eh, ei, ej int32
	var iP, ek, el, gu, dF, em, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var sh, gv, si, mv, sj, sk, iQ, sl, ce, cf, bt, bU, bF, cg, bj, ch int32
	var ci, bG, gw, bH, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, sm int32
	var sn, so, sp, gx, sq, sr, N, G, ar, as, at, au, O, av, P, Q int32
	var H, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, ss, gy, st, mw int32
	var mx, my, mz, mA, mB, gz, su, iR, cu, gA, gB, sv, sw, mC, aJ, aK int32
	var sx, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, sy, sz, sA, sB, sC, sD, B, sE int32
	var sF, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int64
	var sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc int64
	var td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to int64
	_, _ = o6, sn
	aL = 0
	mD = m.G1
	if mD == 2 {
		goto L
	}
	gC = l0
	ex = l1
	iS = l2
	iT = l3
	iU = l4
	iV = l5
	iW = l6
	ey = l7
	iX = l8
	iY = aL
	iZ = aL
	i0 = aL
	i1 = aL
	i2 = aL
	i3 = aL
	i4 = aL
	i5 = aL
	i6 = aL
	i7 = aL
	i8 = aL
	i9 = aL
	ja = aL
M:
	m4 = m.G1
	if m4 == 2 {
		goto N
	}
	jb = aL
O:
	nb = m.G1
	if nb == 0 {
		goto P
	}
	jf = iZ
	jg = i0
	jh = i3
	ji = i6
	jj = i8
	jk = i9
	jl = ja
Q:
	gE = gC
	ez = ex
	jm = iS
	jn = iT
	jo = iU
	jp = iV
	gF = iW
	jq = ey
	gG = iX
	gH = iY
	jr = jf
	eA = jg
	js = i1
	jt = i2
	ju = jb
	jv = jh
	jw = i4
	jx = i5
	jy = ji
	jz = i7
	jA = jj
	jB = jk
	jC = jl
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = m.G1
	if nd == 0 {
		goto S
	}
	jD = jq
	jE = jr
	jF = jt
T:
	n = gE
	e = ez
	f = jm
	g = jn
	i = jo
	o = jp
	d = gF
	j = jD
	p = gG
	gI = gH
	gJ = jE
	c = eA
	eC = js
	q = jF
	r = ju
	s = jv
	aO = jw
	t = jx
	u = jy
	aP = jz
	v = jA
	w = jB
	x = jC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = m.G1
	jG = 0
	if base.B2i32(nf == jG)|base.B2i32(r == jG) != 0 {
		goto V
	}
	cv = gI
W:
	ni = m.G1
	if ni == 0 {
		goto X
	}
	dG = gJ
Y:
	nj = m.G1
	if nj == 0 {
		goto Z
	}
	C = cv
	bu = dG
	bv = eC
aa:
	nk = m.G1
	if nk == 0 {
		goto ab
	}
	eE = bu
ac:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	cw = bv
ae:
	np = m.G1
	if np == 0 {
		goto af
	}
	cx = eE
	cy = cw
	cz = aO
	aQ = aP
ag:
	nq = m.G1
	if nq == 0 {
		goto ah
	}
	eJ = cx
	gR = cy
	cB = cz
ai:
	nv = m.G1
	if nv == 0 {
		goto aj
	}
	eK = C
	eL = eJ
	eM = gR
ak:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(r == 2) != 0 {
		goto al
	}
	gU = j
am:
	nA = m.G1
	if nA == 0 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = gU
		P = p
		Q = eK
		H = c
		aw = eM
		ax = q
		ay = r
		az = s
		aA = cB
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	jV = gU
	eN = eK
	gV = eL
	eO = eM
an:
	nB = m.G1
	if nB != 0 {
		goto ao
	}
	eP = c + 12
ap:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(r == 3) != 0 {
		goto aq
	}
	e6 = eP
ar:
	pl = m.G1
	if pl == 0 {
		goto as
	}
	e7 = e6
	he = eN
	kv = gV
	bI = eO
	cH = cB
at:
	pn = m.G1
	if pn == 0 {
		goto au
	}
	dQ = kv
av:
	pq = m.G1
	if pq == 0 {
		goto aw
	}
	e8 = e7
	cI = he
ax:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(r == 4) != 0 {
		goto ay
	}
	hA = e8
az:
	qb = m.G1
	if qb == 0 {
		goto aA
	}
	k4 = hA
	ff = cI
aB:
	qd = m.G1
	if qd != 0 {
		goto aC
	}
	fg = c + 12
aD:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(r == 5) != 0 {
		goto aE
	}
	fn = fg
aF:
	qT = m.G1
	if qT == 0 {
		goto aG
	}
	hN = n
	hO = e
	hP = f
	hQ = g
	fo = i
	fp = o
	hR = d
	lh = fn
	hS = p
	hT = ff
	hU = dQ
	hV = c
	hW = bI
	hX = q
	hY = r
	hZ = s
	h0 = cH
	h1 = t
	h2 = u
	h3 = aQ
	h4 = v
	h5 = w
	h6 = x
aH:
	qV = m.G1
	if qV == 0 {
		goto aI
	}
	li = lh
aJ:
	cO = hN
	cP = hO
	cQ = hP
	b1 = hQ
	cR = fo
	cS = fp
	cT = hR
	fq = li
	cU = hS
	cV = hT
	dY = hU
	bB = hV
	cW = hW
	cX = hX
	cY = hY
	cZ = hZ
	b2 = h0
	c0 = h1
	c1 = h2
	c2 = h3
	c3 = h4
	c4 = h5
	c5 = h6
g:
	qW = m.G1
	if qW == 0 {
		goto aK
	}
	fr = fq
aL:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(cY == 6) != 0 {
		goto aM
	}
	h8 = fr
aN:
	q1 = m.G1
	if q1 == 0 {
		N = cO
		G = cP
		ar = cQ
		as = b1
		at = cR
		au = cS
		O = cT
		av = h8
		P = cU
		Q = cV
		H = bB
		aw = cW
		ax = cX
		ay = cY
		az = cZ
		aA = b2
		aB = c0
		aC = c1
		aD = c2
		aE = c3
		aF = c4
		aG = c5
		goto b
	}
	c6 = cO
	bC = cP
	bD = cQ
	b3 = b1
	bL = cR
	c7 = cS
	bk = cT
	b4 = h8
	c8 = cU
	b5 = cV
	fs = dY
	bE = bB
	dZ = cW
	c9 = cX
	da = cY
	db = cZ
	dc = b2
	dd = c0
	b6 = c1
	de = c2
	b7 = c3
	df = c4
	dg = c5
aO:
	q2 = m.G1
	if q2 == 0 {
		goto aP
	}
	ig = b4
	fw = b5
	ih = fs
	fx = dZ
aQ:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(da == 7) != 0 {
		goto aR
	}
	ii = ig
aS:
	ra = m.G1
	if ra == 0 {
		goto aT
	}
	ao = c6
	k = bC
	y = bD
	A = b3
	D = bL
	I = c7
	l = bk
	b8 = ii
	F = c8
	aS = fw
	ij = ih
	h = bE
	ik = fx
	bM = c9
	ap = da
	aY = db
	b9 = dc
	bN = dd
	J = b6
	bO = de
	aq = b7
	K = df
	L = dg
aU:
	rb = m.G1
	if rb == 0 {
		goto aV
	}
	fy = b8
	il = ij
	im = ik
aW:
	re = m.G1
	if re == 0 {
		goto aX
	}
	lo = fy
aY:
	bP = lo
	lp = il
	lq = im
	in = bM
	lr = b9
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = m.G1
	if rf == 0 {
		goto a0
	}
	fz = lp
	bl = lq
	bq = lr
a1:
	rg = m.G1
	if rg == 0 {
		goto a2
	}
	ip = bP
	iq = fz
	bQ = in
a3:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(ap == 8) != 0 {
		goto a4
	}
	di = ip
a5:
	rl = m.G1
	if rl == 0 {
		goto a6
	}
	ir = di
	is = iq
	it = bQ
a7:
	ro = m.G1
	if ro == 0 {
		goto a8
	}
a9:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(ap == 9) != 0 {
		goto ba
	}
	iu = ir
bb:
	rs = m.G1
	if rs == 0 {
		goto bc
	}
	d1 = iu
	fA = is
	fB = bl
	d2 = it
h:
	rt = m.G1
	if rt != 0 {
		goto bd
	}
	ly = d1 + d2
be:
	lz = fA
	iv = fB
	iw = d2
	d3 = ly
bf:
	ru = m.G1
	if ru == 0 {
		goto bg
	}
	lB = lz
bh:
	lC = d3
	ix = lB
	fC = iv
	iy = iw
	fD = bq
bi:
	rv = m.G1
	if rv == 0 {
		goto bj
	}
	fE = lC
bk:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(ap == 10) != 0 {
		goto bl
	}
	iz = fE
bm:
	rA = m.G1
	if rA == 0 {
		goto bn
	}
	fF = iz
	d4 = ix
	d5 = fC
	dj = iy
	d6 = fD
i:
	rB = m.G1
	if rB == 0 {
		goto bo
	}
	iA = fF
	lG = d4
	lH = d5
	aZ = dj
	lI = d6
bp:
	rC = m.G1
	if rC == 0 {
		goto bq
	}
	lK = iA
	lL = lG
	lM = lI
	lN = bN
br:
	bR = lK
	lO = aS
	aI = lL
	aN = lH
	aT = lM
	E = lN
	lP = bO
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = m.G1
	if rD == 0 {
		goto bt
	}
	dk = lO
	aH = lP
bu:
	rE = m.G1
	if rE == 0 {
		goto bv
	}
	fG = bR
	dm = dk
bw:
	rH = m.G1
	if rH == 0 {
		goto bx
	}
	fH = fG
by:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(ap == 11) != 0 {
		goto bz
	}
	lS = fH
bA:
	rL = m.G1
	if rL == 0 {
		goto bB
	}
	fI = lS
	d7 = aI
bC:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(ap == 12) != 0 {
		goto bD
	}
	fJ = fI
bE:
	rP = m.G1
	if rP == 0 {
		goto bF
	}
	iB = fJ
	fK = d7
bG:
	rR = m.G1
	if rR == 0 {
		goto bH
	}
	fL = iB
	fM = dm
	br = fK
q:
	rS = m.G1
	if rS == 0 {
		goto bI
	}
	iF = fL
	lX = fM
	lY = br
bJ:
	if iF != 0 {
		goto bK
	}
	lZ = 1
bL:
	rT = m.G1
	if rT != 0 {
		goto bM
	}
	l9 = lZ
bN:
	iG = iF
	ma = lX
	mb = lY
	mc = l9
bO:
	rU = m.G1
	if rU != 0 {
		goto bP
	}
	md = iG
bQ:
	iH = iG
	dn = md
	d8 = mb
	fN = mc
r:
	rV = m.G1
	if rV == 0 {
		goto bR
	}
	mg = iH
	mh = aN
	mi = aT
bS:
	rW = m.G1
	if rW != 0 {
		goto bT
	}
	mj = d8
bU:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = mg
	a6 = F
	a7 = dn
	bm = d8
	aV = h
	a8 = mh
	a9 = aZ
	ba = ap
	bb = mj
	bc = mi
	bd = fN
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
d:
	rX = m.G1
	if rX != 0 {
		goto bV
	}
	fO = aV + 11
bW:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(ba == 13) != 0 {
		goto bX
	}
	iJ = fO
bY:
	r1 = m.G1
	if r1 == 0 {
		N = a0
		G = a1
		ar = a2
		as = aU
		at = a3
		au = a4
		O = a5
		av = iJ
		P = a6
		Q = a7
		H = aV
		aw = a8
		ax = a9
		ay = ba
		az = bb
		aA = bc
		aB = bd
		aC = be
		aD = bf
		aE = bg
		aF = bh
		aG = bi
		goto b
	}
	cb = a0
	do = a1
	dp = a2
	cc = aU
	dq = a3
	dr = a4
	ds = a5
	ml = iJ
	bS = a6
	cd = a7
	iK = bm
	bT = aV
	dt = a8
	du = a9
	dv = ba
	dw = bb
	dx = bc
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = bh
	dD = bi
bZ:
	r2 = m.G1
	if r2 != 0 {
		goto b0
	}
	fP = bT + 11
b1:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(dv == 14) != 0 {
		goto b2
	}
	mn = fP
b3:
	r6 = m.G1
	if r6 == 0 {
		goto b4
	}
	fQ = cb
	fR = do
	fS = dp
	d9 = cc
	fT = dq
	fU = dr
	fV = ds
	mp = mn
	fW = bS
	fX = cd
	iM = iK
	ea = bT
	fY = dt
	eb = du
	fZ = dv
	f0 = dw
	f1 = dx
	f2 = dy
	f3 = dz
	f4 = dA
	f5 = dB
	f6 = dC
	f7 = dD
b5:
	r7 = m.G1
	if r7 != 0 {
		goto b6
	}
	f8 = ea + 11
b7:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(fZ == 15) != 0 {
		goto b8
	}
	mr = f8
b9:
	sb = m.G1
	if sb == 0 {
		goto ca
	}
	f9 = fQ
	ga = fR
	gb = fS
	ec = d9
	gc = fT
	gd = fU
	ge = fV
	mt = mr
	gf = fW
	gg = fX
	iN = iM
	ed = ea
	gh = fY
	gi = eb
	gj = fZ
	gk = f0
	gl = f1
	gm = f2
	gn = f3
	gp = f4
	gq = f5
	gr = f6
	gs = f7
cb:
	sc = m.G1
	if sc != 0 {
		goto cc
	}
	gt = ed + 11
cd:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(gj == 16) != 0 {
		goto ce
	}
	iO = gt
cf:
	sg = m.G1
	if sg == 0 {
		goto cg
	}
	ee = f9
	ef = ga
	eg = gb
	dE = ec
	eh = gc
	ei = gd
	ej = ge
	iP = iO
	ek = gf
	el = gg
	gu = iN
	dF = ed
	em = gh
	en = gi
	eo = gj
	ep = gk
	eq = gl
	er = gm
	es = gn
	et = gp
	eu = gq
	ev = gr
	ew = gs
s:
	sh = m.G1
	if sh != 0 {
		goto ch
	}
	gv = dF + 11
ci:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(eo == 17) != 0 {
		goto cj
	}
	iQ = gv
ck:
	sl = m.G1
	if sl == 0 {
		N = ee
		G = ef
		ar = eg
		as = dE
		at = eh
		au = ei
		O = ej
		av = iQ
		P = ek
		Q = el
		H = dF
		aw = em
		ax = en
		ay = eo
		az = ep
		aA = eq
		aB = er
		aC = es
		aD = et
		aE = eu
		aF = ev
		aG = ew
		goto b
	}
	ce = ee
	cf = ef
	bt = eg
	bU = dE
	bF = eh
	cg = ei
	bj = ej
	ch = iQ
	ci = ek
	bG = el
	gw = gu
	bH = dF
	cj = em
	ck = en
	cl = eo
	cm = ep
	cn = eq
	co = er
	cp = es
	cq = et
	cr = eu
	cs = ev
	ct = ew
j:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(cl == 18) != 0 {
		goto cl
	}
cm:
	sp = m.G1
	if sp == 0 {
		goto cn
	}
	N = ce
	G = cf
	ar = bt
	as = bU
	at = bF
	au = cg
	O = bj
	av = ch
	P = ci
	Q = bG
	H = bH
	aw = cj
	ax = ck
	ay = cl
	az = cm
	aA = cn
	aB = co
	aC = cp
	aD = cq
	aE = cr
	aF = cs
	aG = ct
b:
	ss = m.G1
	if ss == 0 {
		goto co
	}
	mw = av
cp:
	mx = N
	my = O
	mz = mw
	mA = P
	mB = Q
	gz = H
cq:
	su = m.G1
	if su == 0 {
		goto cr
	}
	cu = my
	gA = mB
	gB = gz
k:
	sv = m.G1
	if sv == 0 {
		goto cs
	}
	mC = gA
ct:
	aJ = mC
	aK = gB
c:
	sx = m.G1
	if sx == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 88
	mH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = *(*int32)(unsafe.Add(a, uint32(z)))
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	mL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(z)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(z)+24))
	mO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	mP = *(*int32)(unsafe.Add(a, uint32(z)+32))
	mQ = *(*int32)(unsafe.Add(a, uint32(z)+36))
	mR = *(*int32)(unsafe.Add(a, uint32(z)+40))
	mS = *(*int32)(unsafe.Add(a, uint32(z)+44))
	mT = *(*int32)(unsafe.Add(a, uint32(z)+48))
	mU = *(*int32)(unsafe.Add(a, uint32(z)+52))
	mV = *(*int32)(unsafe.Add(a, uint32(z)+56))
	mW = *(*int32)(unsafe.Add(a, uint32(z)+60))
	mX = *(*int32)(unsafe.Add(a, uint32(z)+64))
	mY = *(*int32)(unsafe.Add(a, uint32(z)+68))
	mZ = *(*int32)(unsafe.Add(a, uint32(z)+72))
	m0 = *(*int32)(unsafe.Add(a, uint32(z)+76))
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+80))
	m2 = *(*int32)(unsafe.Add(a, uint32(z)+84))
	m3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gC = mI
	ex = m3
	iS = mJ
	iT = mK
	iU = mL
	iV = mM
	iW = mN
	ey = mO
	iX = mP
	iY = mQ
	iZ = mR
	i0 = mS
	i1 = mT
	i2 = mU
	i3 = mV
	i4 = mW
	i5 = mX
	i6 = mY
	i7 = mZ
	i8 = m0
	i9 = m1
	ja = m2
	goto M
a:
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = an
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 4
	sD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = am
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 88
	m.StepsLeft = b
	return 0
N:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	jb = na
	goto O
P:
	nc = m.G0
	gD = nc - 16
	m.G0 = gD
	jc = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = jc
	jd = 1
	je = 2
	jf = jc
	jg = gD
	jh = jd
	ji = ey & je
	jj = ex - jd
	jk = ex - je
	jl = ey & -3
	goto Q
S:
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	ne = base.B2i32(uint32(ez) <= uint32(eB))
	if uint32(ez) <= uint32(eB) {
		mx = gE
		my = gF
		mz = eB
		mA = gG
		mB = gH
		gz = eA
		goto cq
	}
	jD = eB
	jE = ne
	jF = 0
	goto T
V:
	m.StepsLeft = b - 1
	ng = Fn1960(m, j, e, f)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = j
		Z = p
		aa = gI
		ab = gJ
		ac = c
		ad = eC
		ae = q
		af = s
		ag = aO
		ah = t
		ai = u
		aj = aP
		ak = v
		al = w
		am = x
		an = 0
		goto a
	}
	cv = ng
	goto W
X:
	if cv <= 0 {
		cu = d
		gA = cv
		gB = c
		goto k
	}
	dG = base.B2i32(cv != 1)
	goto Y
Z:
	if dG != 0 {
		ce = n
		cf = e
		bt = f
		bU = g
		bF = i
		cg = o
		bj = d
		ch = j
		ci = p
		bG = cv
		gw = dG
		bH = c
		cj = eC
		ck = q
		cl = r
		cm = s
		cn = aO
		co = t
		cp = u
		cq = aP
		cr = v
		cs = w
		ct = x
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	jH = base.I32_extend8_s(eD)
	if !(jH < 0) {
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(jH)
		jI = j + 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = jI
		C = jI
		bu = eD - 35
		bv = eD
		goto aa
	}
	ce = n
	cf = e
	bt = f
	bU = g
	bF = i
	cg = o
	bj = d
	ch = j
	ci = p
	bG = 1
	gw = dG
	bH = c
	cj = eD
	ck = q
	cl = r
	cm = s
	cn = aO
	co = t
	cp = u
	cq = aP
	cr = v
	cs = w
	ct = x
	goto j
ab:
	switch bu {
	case 0:
		c6 = n
		bC = e
		bD = f
		b3 = g
		bL = i
		c7 = o
		bk = d
		b4 = j
		c8 = p
		b5 = C
		fs = bu
		bE = c
		dZ = bv
		c9 = q
		da = r
		db = s
		dc = aO
		dd = t
		b6 = u
		de = aP
		b7 = v
		df = w
		dg = x
		goto aO
	default:
		a0 = n
		a1 = e
		a2 = f
		aU = g
		a3 = i
		a4 = o
		a5 = d
		bs = j
		a6 = p
		a7 = C
		bm = bu
		aV = c
		a8 = bv
		a9 = q
		ba = r
		bb = s
		bc = aO
		bd = t
		be = u
		bf = aP
		bg = v
		bh = w
		bi = x
		goto d
	case 5:
		ao = n
		k = e
		y = f
		A = g
		D = i
		I = o
		l = d
		b8 = j
		F = p
		aS = C
		ij = bu
		h = c
		ik = bv
		bM = q
		ap = r
		aY = s
		b9 = aO
		bN = t
		J = u
		bO = aP
		aq = v
		K = w
		L = x
		goto aU
	case 6:
		cb = n
		do = e
		dp = f
		cc = g
		dq = i
		dr = o
		ds = d
		ml = j
		bS = p
		cd = C
		iK = bu
		bT = c
		dt = bv
		du = q
		dv = r
		dw = s
		dx = aO
		dy = t
		dz = u
		dA = aP
		dB = v
		dC = w
		dD = x
		goto bZ
	case 56:
		f9 = n
		ga = e
		gb = f
		ec = g
		gc = i
		gd = o
		ge = d
		mt = j
		gf = p
		gg = C
		iN = bu
		ed = c
		gh = bv
		gi = q
		gj = r
		gk = s
		gl = aO
		gm = t
		gn = u
		gp = aP
		gq = v
		gr = w
		gs = x
		goto cb
	case 57:
	case 58:
		fQ = n
		fR = e
		fS = f
		d9 = g
		fT = i
		fU = o
		fV = d
		mp = j
		fW = p
		fX = C
		iM = bu
		ea = c
		fY = bv
		eb = q
		fZ = r
		f0 = s
		f1 = aO
		f2 = t
		f3 = u
		f4 = aP
		f5 = v
		f6 = w
		f7 = x
		goto b5
	}
	jJ = base.B2i32(e != C)
	if jJ != 0 {
		eE = jJ
		goto ac
	}
	nl = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(nl)
	sH = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sH
	sI = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = sI
	sJ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(d))) = sJ
	aJ = -1
	aK = c
	goto c
ad:
	m.StepsLeft = b - 1
	nn = Fn1960(m, C, e, f)
	a = m.M
	b = m.StepsLeft
	jK = 1
	no = m.G1
	if no == jK {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = j
		Z = p
		aa = C
		ab = eE
		ac = c
		ad = bv
		ae = q
		af = s
		ag = aO
		ah = t
		ai = u
		aj = aP
		ak = v
		al = w
		am = x
		an = jK
		goto a
	}
	cw = nn
	goto ae
af:
	if cw <= 0 {
		cu = d
		gA = C
		gB = c
		goto k
	}
	if cw == 1 {
		goto cv
	}
	jL = aO
	jM = aP
cw:
	ce = n
	cf = e
	bt = f
	bU = g
	bF = i
	cg = o
	bj = d
	ch = j
	ci = p
	bG = cw + 1
	gw = eE
	bH = c
	cj = cw
	ck = q
	cl = r
	cm = s
	cn = jL
	co = t
	cp = u
	cq = jM
	cr = v
	cs = w
	ct = x
	goto j
cx:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(eG)
	jN = j + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jN
	cx = eF - 48
	cy = jN
	cz = eG
	aQ = eF
	goto ag
cv:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	eG = base.I32_extend8_s(eF)
	if 0 <= eG {
		goto cx
	}
	jL = eG
	jM = eF
	goto cw
ah:
	switch cx {
	case 0, 19, 29, 51, 72:
		jT = cy
		jU = cz
	case 1, 2, 3, 4, 5, 6, 7:
		goto cy
	default:
		cO = n
		cP = e
		cQ = f
		b1 = g
		cR = i
		cS = o
		cT = d
		fq = j
		cU = p
		cV = C
		dY = cx
		bB = c
		cW = cy
		cX = q
		cY = r
		cZ = s
		b2 = cz
		c0 = t
		c1 = u
		c2 = aQ
		c3 = v
		c4 = w
		c5 = x
		goto g
	case 32, 64:
		hN = n
		hO = e
		hP = f
		hQ = g
		fo = i
		fp = o
		hR = d
		lh = j
		hS = p
		hT = C
		hU = cx
		hV = c
		hW = cy
		hX = q
		hY = r
		hZ = s
		h0 = cz
		h1 = t
		h2 = u
		h3 = aQ
		h4 = v
		h5 = w
		h6 = x
		goto aH
	case 69:
		e7 = j
		he = C
		kv = cx
		bI = cy
		cH = cz
		goto at
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	nu = *(*int32)(unsafe.Add(a, _consts[15]))
	eJ = base.B2i32(f != nu)
	gR = jT
	cB = jU
	goto ai
cy:
	eH = e - C
	jO = 3
	if uint32(eH) < uint32(jO) {
		goto cA
	}
	eI = jO
cB:
	jP = c + 4
	jQ = 0
	if eI == jQ {
		goto cC
	}
	gK = eI
	cA = C
	dH = jQ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	gL = int32(*(*int8)(unsafe.Add(a, uint32(nr)+uint32(_consts[49]))))
	if gL == -1 {
		gO = cA
		gP = dH
		goto u
	}
	if 7 < gL {
		gO = cA
		gP = dH
		goto u
	}
	gM = cA + 1
	gN = dH<<3 + gL
	if gK < 0 {
		cA = gM
		dH = gN
		goto t
	}
	jS = gK - 1
	if jS != 0 {
		gK = jS
		cA = gM
		dH = gN
		goto t
	}
	gO = gM
	gP = gN
u:
	*(*int32)(unsafe.Add(a, uint32(jP))) = gO - C
	gQ = gP
cD:
	ns = base.B2i32(127 < uint32(gQ))
	if 127 < uint32(gQ) {
		jT = eH
		jU = eI
		goto cz
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	cO = n
	cP = e
	cQ = f
	b1 = g
	cR = i
	cS = o
	cT = d
	fq = j
	cU = p
	cV = C
	dY = ns
	bB = c
	cW = eH
	cX = q
	cY = r
	cZ = s
	b2 = nt
	c0 = t
	c1 = u
	c2 = aQ
	c3 = v
	c4 = w
	c5 = x
	goto g
cA:
	eI = eH
	goto cB
cC:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR
	gQ = jR
	goto cD
aj:
	if eJ != 0 {
		jV = j
		eN = C
		gV = eJ
		eO = gR
		goto an
	}
	gS = -1
	m.StepsLeft = b - 1
	gT = Fn5409(m, c+12, e, d)
	a = m.M
	b = m.StepsLeft
	if gT == gS {
		aJ = gS
		aK = c
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(gT)
	nw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = gS
	eL = nw - j
	eM = gT
	goto ak
al:
	m.StepsLeft = b - 1
	ny = Fn5919(m, g, j, eL)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = j
		Z = p
		aa = eK
		ab = eL
		ac = c
		ad = eM
		ae = q
		af = s
		ag = cB
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 2
		goto a
	}
	gU = ny
	goto am
ao:
	eP = jV
	goto ap
aq:
	bV = 0
	nD = m.G1
	if nD == 2 {
		goto cE
	}
	dI = e
	jW = bV
	aM = d
	jX = bV
	bW = f
	eQ = g
	jY = bV
	jZ = bV
	eR = eP
	j0 = bV
	eS = i
	j1 = bV
cF:
	nU = m.G1
	if nU == 2 {
		goto cG
	}
	cC = bV
cH:
	n1 = m.G1
	if n1 == 0 {
		goto cI
	}
	gX = jW
	gY = jX
	bw = jY
	bx = jZ
	eU = j0
	cD = j1
cJ:
	n4 = m.G1
	if n4 == 0 {
		goto cK
	}
	gZ = gX
	eV = gY
cL:
	n5 = m.G1
	if n5 == 0 {
		goto cM
	}
	j4 = gZ
cN:
	cE = j4
	g0 = eV
	j5 = eU
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = m.G1
	if n6 != 0 {
		goto cP
	}
	bX = cE + bx
cQ:
	n7 = m.G1
	j6 = 0
	if base.B2i32(n7 == j6)|base.B2i32(cC == j6) != 0 {
		goto cR
	}
	eW = g0
cS:
	oa = m.G1
	if oa == 0 {
		goto cT
	}
	ka = cE
	kb = eW
cU:
	oc = m.G1
	if oc != 0 {
		goto cV
	}
	kc = cD
cW:
	by = kc
	g1 = kb
	eY = bX
v:
	od = m.G1
	if od == 0 {
		goto cX
	}
	eZ = dI
	bY = g1
cY:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(cC == 1) != 0 {
		goto cZ
	}
	g2 = eZ
c0:
	oh = m.G1
	if oh == 0 {
		goto c1
	}
	g3 = g2
c2:
	oj = m.G1
	if oj|g3 == 0 {
		goto c3
	}
	g4 = g3
	g5 = eY
c4:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(cC == 2) != 0 {
		goto c5
	}
	kf = g4
c6:
	on = m.G1
	if on == 0 {
		goto c7
	}
	kh = kf
	e1 = g5
c8:
	op = m.G1
	if op == 0 {
		goto c9
	}
	e2 = kh
da:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(cC == 3) != 0 {
		goto db
	}
	kr = e2
dc:
	o4 = m.G1
	if o4 != 0 {
		goto dd
	}
	hd = bw + 7
de:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(cC == 4) != 0 {
		goto df
	}
l:
	o8 = m.G1
	if o8 == 0 {
		goto dg
	}
	kt = bY
dh:
	dK = kt
f:
	pa = m.G1
	if pa == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	pk = m.G1
	if pk == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = eP
		Z = p
		aa = eN
		ab = gV
		ac = c
		ad = eO
		ae = q
		af = s
		ag = cB
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 3
		goto a
	}
	e6 = ku
	goto ar
cE:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 48
	nH = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(aW)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	nM = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	nN = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	nO = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	nP = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	nQ = *(*int32)(unsafe.Add(a, uint32(aW)+36))
	nR = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	nS = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	nT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dI = nT
	jW = nN
	aM = nM
	jX = nO
	bW = nJ
	eQ = nK
	jY = nP
	jZ = nQ
	eR = nI
	j0 = nR
	eS = nL
	j1 = nS
	goto cF
e:
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = dP
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 4
	pg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = eR
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = dM
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = dN
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(aX)+36)) = bx
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = dO
	*(*int32)(unsafe.Add(a, uint32(aX)+44)) = cD
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 48
	ku = 0
	goto w
cG:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	cC = n0
	goto cH
cI:
	n2 = m.G0
	dJ = n2 - 16
	m.G0 = dJ
	n3 = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = n3
	eT = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	gW = dJ - (eT+15)&-16
	m.G0 = gW
	if eT != 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	j2 = Fn5409(m, dJ+12, dI, aM)
	a = m.M
	b = m.StepsLeft
	j3 = -1
	gX = j2
	gY = j3
	bw = dJ
	bx = gW
	eU = base.B2i32(j2 == j3)
	cD = eT
	goto cJ
dj:
	base.MemoryFill(m, gW, int32(0), eT)
	goto dk
cK:
	if eU != 0 {
		dK = gY
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(gX)
	gZ = 1
	eV = base.B2i32(cD < 2)
	goto cL
cM:
	if eV != 0 {
		by = gZ
		g1 = eV
		eY = eU
		goto v
	}
	j4 = 1
	goto cN
cP:
	bX = j5
	goto cQ
cR:
	m.StepsLeft = b - 1
	n8 = Fn1960(m, bx, bX, bW)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		dL = dI
		dM = cE
		dN = g0
		dO = bX
		dP = 0
		goto e
	}
	eW = n8
	goto cS
cT:
	ob = base.B2i32(-2 < eW)
	if -2 < eW {
		by = cE
		g1 = ob
		eY = bX
		goto v
	}
	j7 = -1
	m.StepsLeft = b - 1
	j8 = Fn5409(m, bw+12, dI, aM)
	a = m.M
	b = m.StepsLeft
	if j8 == j7 {
		dK = j7
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(j8)
	eX = cE + 1
	j9 = base.B2i32(cD != eX)
	if cD != eX {
		cE = eX
		g0 = j9
		j5 = bX
		goto cO
	}
	ka = eX
	kb = j9
	goto cU
cV:
	kc = ka
	goto cW
cX:
	eZ = by + bx
	bY = -1
	goto cY
cZ:
	m.StepsLeft = b - 1
	of = Fn1960(m, bx, eZ, bW)
	a = m.M
	b = m.StepsLeft
	kd = 1
	og = m.G1
	if og == kd {
		dL = eZ
		dM = by
		dN = bY
		dO = eY
		dP = kd
		goto e
	}
	g2 = of
	goto c0
c1:
	if g2 != -1 {
		g3 = base.B2i32(1 < uint32(by))
		goto c2
	}
	oi = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(aM)+24)) = uint8(oi)
	sK = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = sK
	sL = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(aM))) = sM
	dK = bY
	goto f
c3:
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	ke = base.B2i32(0 <= e0)
	if 0 <= e0 {
		kh = ke
		e1 = e0
		goto c8
	}
	g4 = ke
	g5 = e0
	goto c4
c5:
	m.StepsLeft = b - 1
	ol = Fn5919(m, eQ, bx, by)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		dL = g4
		dM = by
		dN = bY
		dO = g5
		dP = 2
		goto e
	}
	kf = ol
	goto c6
c7:
	kg = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kg == 0 {
		goto dl
	}
	if kg == bW {
		goto l
	}
	oo = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = oo
	sN = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = sN
	sO = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = sO
	sP = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = sP
	sQ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = sQ
	sR = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(aM))) = sR
	dK = -1
	goto f
dl:
	*(*int32)(unsafe.Add(a, uint32(eS))) = bW
	goto l
c9:
	*(*int32)(unsafe.Add(a, uint32(bw))) = e1
	e2 = bw + 7
	goto da
db:
	g6 = 0
	or = m.G1
	if or == 2 {
		goto dm
	}
	bZ = e2
	e3 = 5
	g7 = 16892120
	e4 = bw
	ki = g6
	kj = g6
dn:
	oC = m.G1
	if oC == 2 {
		goto do
	}
	kk = g6
dp:
	oJ = m.G1
	if oJ == 0 {
		goto dq
	}
	e5 = ki
	aR = kj
dr:
	oL = m.G1
	if oL == 0 {
		goto ds
	}
	g9 = e3
	ha = e5
dt:
	oN = m.G1
	kp = 0
	if base.B2i32(oN == kp)|base.B2i32(kk == kp) != 0 {
		goto du
	}
	hb = ha
dv:
	oQ = m.G1
	if oQ == 0 {
		goto dw
	}
dx:
	hc = hb
x:
	oT = m.G1
	if oT == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	o3 = m.G1
	if o3 == 1 {
		dL = e2
		dM = by
		dN = bY
		dO = e1
		dP = 3
		goto e
	}
	kr = kq
	goto dc
dm:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 24
	ov = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(cF)))
	ox = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	oA = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	bZ = ow
	e3 = ox
	g7 = oy
	e4 = oz
	ki = oB
	kj = oA
	goto dn
dz:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bZ
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(cG)+20)) = ha
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 24
	kq = 0
	goto y
do:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	kk = oI
	goto dp
dq:
	oK = m.G0
	kl = oK - 32
	m.G0 = kl
	e5 = base.B2i32(bZ == 0)
	aR = kl
	goto dr
ds:
	if e5 == 0 {
		goto dA
	}
	kn = e5
dB:
	*(*int32)(unsafe.Add(a, uint32(aR))) = e4
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bZ
	oM = 520
	*(*uint16)(unsafe.Add(a, uint32(aR)+12)) = uint16(oM)
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = 3467
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+28)) = ko
	if bZ != 0 {
		goto dC
	}
	g8 = ko
dD:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = g8
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = g8
	g9 = aR + 4
	ha = kn
	goto dt
dA:
	km = -1
	if e3 <= 0 {
		hc = km
		goto x
	}
	kn = km
	goto dB
dC:
	g8 = e3 - 1
	goto dD
du:
	m.StepsLeft = b - 1
	oO = Fn5797(m, g9, g7, e4)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto dz
	}
	hb = oO
	goto dv
dw:
	if bZ == 0 {
		hc = hb
		goto x
	}
	oR = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	oS = 0
	*(*uint8)(unsafe.Add(a, uint32(oR))) = uint8(oS)
	goto dx
dy:
	m.G0 = aR + 32
	kq = hc
	goto y
dd:
	hd = kr
	goto de
df:
	ks = 4
	m.StepsLeft = b - 1
	o6 = Fn5919(m, eQ, hd, ks)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		dL = hd
		dM = by
		dN = bY
		dO = e1
		dP = ks
		goto e
	}
	goto l
dg:
	o9 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	*(*int32)(unsafe.Add(a, uint32(eR))) = o9
	kt = 0
	goto dh
di:
	m.G0 = bw + 16
	ku = dK
	goto w
as:
	pm = base.B2i32(e6 == 0)
	if e6 == 0 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = pm
		P = p
		Q = eN
		H = c
		aw = eO
		ax = q
		ay = r
		az = s
		aA = cB
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	aJ = -1
	aK = c
	goto c
au:
	if e != bI {
		pp = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
		dQ = base.B2i32(pp != 123)
		goto av
	}
	po = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(po)
	sS = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sS
	sT = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = sT
	sU = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(d))) = sU
	aJ = -1
	aK = c
	goto c
aw:
	if dQ != 0 {
		k4 = e7
		ff = he
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e7 + 3
	e8 = c + 12
	cI = -1
	goto ax
ay:
	cJ = 0
	ps = m.G1
	if ps == 2 {
		goto dE
	}
	bo = e
	kw = cJ
	kx = cJ
	bz = d
	hf = g
	ky = cJ
	e9 = e8
	kz = cJ
	hg = i
	kA = cJ
dF:
	pH = m.G1
	if pH == 2 {
		goto dG
	}
	kB = cJ
dH:
	pO = m.G1
	if pO == 0 {
		goto dI
	}
	ho = kw
	kL = kx
	kM = ky
	hp = kz
	dS = kA
dJ:
	pR = m.G1
	if pR == 0 {
		goto dK
	}
	hq = hp
dL:
	fc = ho
	dT = kL
	dU = kM
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = m.G1
	if base.B2i32(pS == 0)&base.B2i32(7 <= uint32(dU)) != 0 {
		goto dN
	}
	pT = m.G1
	kN = 0
	if base.B2i32(pT == kN)|base.B2i32(kB == kN) != 0 {
		goto dO
	}
	hr = fc
dP:
	pW = m.G1
	if pW == 0 {
		goto dQ
	}
	kY = hr
	kZ = dT
dR:
	pY = m.G1
	if pY == 0 {
		goto dS
	}
	k0 = kY
dT:
	pZ = m.G1
	if pZ != 0 {
		goto dU
	}
	sY = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(bz)+13)) = sY
	sZ = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = sZ
	s0 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(bz))) = s0
	k1 = -1
dV:
	fe = k1
m:
	p0 = m.G1
	if p0 == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qa = m.G1
	if qa == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = e8
		Z = p
		aa = cI
		ab = dQ
		ac = c
		ad = bI
		ae = q
		af = s
		ag = cH
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 4
		goto a
	}
	hA = k2
	goto az
dE:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 40
	pw = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(bn)))
	py = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	pD = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	pE = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	pF = *(*int32)(unsafe.Add(a, uint32(bn)+36))
	pG = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = pG
	kw = pB
	kx = pC
	bz = pA
	hf = py
	ky = pD
	e9 = px
	kz = pF
	hg = pz
	kA = pE
	goto dF
dX:
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = 0
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 4
	p6 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = e9
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(bp)+20)) = fc
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(bp)+28)) = dU
	*(*int32)(unsafe.Add(a, uint32(bp)+32)) = dS
	*(*int32)(unsafe.Add(a, uint32(bp)+36)) = hq
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 40
	k2 = 0
	goto z
dG:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	kB = pN
	goto dH
dI:
	pP = m.G0
	fa = pP - 16
	m.G0 = fa
	hh = *(*int32)(unsafe.Add(a, uint32(e9)))
	if uint32(bo) <= uint32(hh) {
		cK = hh
		goto A
	}
	fb = hh
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*int8)(unsafe.Add(a, uint32(fb))))
	if base.B2i32(kC != 32)&base.B2i32(uint32(kC-14) < 4294967291) != 0 {
		cK = fb
		goto A
	}
	kD = fb + 1
	if kD != bo {
		fb = kD
		goto dY
	}
	cK = bo
A:
	kE = bo - cK
	kF = fa + 12
	kG = 0
	if kE == kG {
		goto dZ
	}
	hi = kE
	cL = cK
	dR = kG
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	hj = int32(*(*int8)(unsafe.Add(a, uint32(pQ)+uint32(_consts[49]))))
	if hj == -1 {
		hm = cL
		hn = dR
		goto C
	}
	if 15 < hj {
		hm = cL
		hn = dR
		goto C
	}
	hk = cL + 1
	hl = dR<<4 + hj
	if hi < 0 {
		cL = hk
		dR = hl
		goto B
	}
	kI = hi - 1
	if kI != 0 {
		hi = kI
		cL = hk
		dR = hl
		goto B
	}
	hm = hk
	hn = hl
C:
	*(*int32)(unsafe.Add(a, uint32(kF))) = hm - cK
	kJ = hn
d0:
	kK = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	ho = kJ
	kL = cK
	kM = kK
	hp = base.B2i32(kK == 0)
	dS = fa
	goto dJ
dZ:
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH
	kJ = kH
	goto d0
dK:
	if hp != 0 {
		k0 = ho
		goto dT
	}
	hq = 0 - bo
	goto dL
dN:
	sV = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(bz)+14)) = sV
	sW = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = sW
	sX = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(bz))) = sX
	fe = -1
	goto m
dO:
	m.StepsLeft = b - 1
	pU = Fn5410(m, fc, hf, hg, bz)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		goto dX
	}
	hr = pU
	goto dP
dQ:
	if hr != 0 {
		fe = -1
		goto m
	}
	hs = dT + dU
	if uint32(bo) <= uint32(hs) {
		goto d1
	}
	fd = hs
	kO = dU + hq + dT
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = int32(*(*int8)(unsafe.Add(a, uint32(fd))))
	if kP == 32 {
		goto D
	}
	if 4294967291 <= uint32(kP-14) {
		goto D
	}
	b0 = fd
E:
	kS = bo - b0
	kT = dS + 12
	kU = 0
	if kS == kU {
		goto d3
	}
	ht = kS
	cM = b0
	dV = kU
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	hu = int32(*(*int8)(unsafe.Add(a, uint32(pX)+uint32(_consts[49]))))
	if hu == -1 {
		hx = cM
		hy = dV
		goto G
	}
	if 15 < hu {
		hx = cM
		hy = dV
		goto G
	}
	hv = cM + 1
	hw = dV<<4 + hu
	if ht < 0 {
		cM = hv
		dV = hw
		goto F
	}
	kW = ht - 1
	if kW != 0 {
		ht = kW
		cM = hv
		dV = hw
		goto F
	}
	hx = hv
	hy = hw
G:
	*(*int32)(unsafe.Add(a, uint32(kT))) = hx - b0
	hz = hy
d4:
	kX = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if kX != 0 {
		fc = hz
		dT = b0
		dU = kX
		goto dM
	}
	kY = hz
	kZ = b0
	goto dR
d1:
	b0 = hs
	goto E
d5:
	b0 = bo
	goto E
D:
	kQ = 1
	kR = kO + kQ
	if kR != 0 {
		fd = fd + kQ
		kO = kR
		goto d2
	}
	goto d5
d3:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV
	hz = kV
	goto d4
dS:
	*(*int32)(unsafe.Add(a, uint32(e9))) = kZ
	fe = 0
	goto m
dU:
	k1 = k0
	goto dV
dW:
	m.G0 = dS + 16
	k2 = fe
	goto z
aA:
	if hA != 0 {
		aJ = cI
		aK = c
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != hB {
		goto d6
	}
d7:
	s1 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+13)) = s1
	s2 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s2
	s3 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d))) = s3
	aJ = cI
	aK = c
	goto c
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB + 1
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	qc = base.B2i32(k3 == 125)
	if k3 == 125 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = qc
		P = p
		Q = cI
		H = c
		aw = bI
		ax = q
		ay = r
		az = s
		aA = cH
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	goto d7
aC:
	fg = k4
	goto aD
aE:
	fh = 0
	qf = m.G1
	if qf == 2 {
		goto d8
	}
	fi = g
	hC = e
	bA = d
	fj = fg
	k5 = fh
	k6 = fh
	hD = i
	k7 = fh
d9:
	qs = m.G1
	if qs == 2 {
		goto ea
	}
	k8 = fh
eb:
	qz = m.G1
	if qz == 0 {
		goto ec
	}
	hE = hC
	hF = k5
	fk = k6
	dW = k7
ed:
	qB = m.G1
	if qB == 0 {
		goto ee
	}
	fl = hE
	hM = fk
ef:
	qE = m.G1
	ld = 0
	if base.B2i32(qE == ld)|base.B2i32(k8 == ld) != 0 {
		goto eg
	}
	le = fi
eh:
	qH = m.G1
	if qH == 0 {
		goto ei
	}
	lf = fl
ej:
	fm = lf
n:
	qI = m.G1
	if qI == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	qS = m.G1
	if qS == 1 {
		R = n
		S = e
		T = f
		U = g
		V = i
		W = o
		X = d
		Y = fg
		Z = p
		aa = ff
		ab = dQ
		ac = c
		ad = bI
		ae = q
		af = s
		ag = cH
		ah = t
		ai = u
		aj = aQ
		ak = v
		al = w
		am = x
		an = 5
		goto a
	}
	fn = lg
	goto aF
d8:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 32
	qj = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ql = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	qo = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	qq = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	qr = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	fi = qm
	hC = ql
	bA = qo
	fj = qk
	k5 = qr
	k6 = qq
	hD = qn
	k7 = qp
	goto d9
el:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = hM
	*(*int32)(unsafe.Add(a, uint32(bK)+28)) = hF
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 32
	lg = 0
	goto H
ea:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 4
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	k8 = qy
	goto eb
ec:
	qA = m.G0
	k9 = qA - 16
	m.G0 = k9
	la = *(*int32)(unsafe.Add(a, uint32(fj)))
	lb = la + 4
	hE = base.B2i32(uint32(lb) <= uint32(hC))
	hF = lb
	fk = la
	dW = k9
	goto ed
ee:
	if hE == 0 {
		goto em
	}
	hG = 4
	cN = fk
	dX = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	hH = int32(*(*int8)(unsafe.Add(a, uint32(qC)+uint32(_consts[49]))))
	if hH == -1 {
		hK = cN
		hL = dX
		goto J
	}
	if 15 < hH {
		hK = cN
		hL = dX
		goto J
	}
	hI = cN + 1
	hJ = dX<<4 + hH
	if hG < 0 {
		cN = hI
		dX = hJ
		goto I
	}
	lc = hG - 1
	if lc != 0 {
		hG = lc
		cN = hI
		dX = hJ
		goto I
	}
	hK = hI
	hL = hJ
J:
	*(*int32)(unsafe.Add(a, uint32(dW+12))) = hK - fk
	qD = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if qD != 4 {
		goto en
	}
	fl = -1
	hM = hL
	goto ef
em:
	s4 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(bA)+15)) = s4
	s5 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = s5
	s6 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(bA))) = s6
	fm = -1
	goto n
en:
	s7 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(bA)+15)) = s7
	s8 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = s8
	s9 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(bA))) = s9
	fm = -1
	goto n
eg:
	m.StepsLeft = b - 1
	qF = Fn5410(m, hM, fi, hD, bA)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		goto el
	}
	le = qF
	goto eh
ei:
	if le != 0 {
		fm = fl
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = hF
	lf = 0
	goto ej
ek:
	m.G0 = dW + 16
	lg = fm
	goto H
aG:
	qU = base.B2i32(fn == 0)
	if fn == 0 {
		N = n
		G = e
		ar = f
		as = g
		at = i
		au = o
		O = d
		av = qU
		P = p
		Q = ff
		H = c
		aw = bI
		ax = q
		ay = r
		az = s
		aA = cH
		aB = t
		aC = u
		aD = aQ
		aE = v
		aF = w
		aG = x
		goto b
	}
	aJ = -1
	aK = c
	goto c
aI:
	h7 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if h7 != 0 {
		cO = hN
		cP = hO
		cQ = hP
		b1 = hQ
		cR = fo
		cS = fp
		cT = hR
		fq = h7
		cU = hS
		cV = hT
		dY = hU
		bB = hV
		cW = hW
		cX = hX
		cY = hY
		cZ = hZ
		b2 = h0
		c0 = h1
		c1 = h2
		c2 = h3
		c3 = h4
		c4 = h5
		c5 = h6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = 1
	li = h7
	goto aJ
aK:
	*(*uint8)(unsafe.Add(a, uint32(bB)+10)) = uint8(b2)
	qX = 92
	*(*uint8)(unsafe.Add(a, uint32(bB)+9)) = uint8(qX)
	fr = bB + 9
	goto aL
aM:
	m.StepsLeft = b - 1
	qZ = Fn5919(m, b1, fr, 2)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		R = cO
		S = cP
		T = cQ
		U = b1
		V = cR
		W = cS
		X = cT
		Y = fr
		Z = cU
		aa = cV
		ab = dY
		ac = bB
		ad = cW
		ae = cX
		af = cZ
		ag = b2
		ah = c0
		ai = c1
		aj = c2
		ak = c3
		al = c4
		am = c5
		an = 6
		goto a
	}
	h8 = qZ
	goto aN
aP:
	if b6 == 0 {
		ee = c6
		ef = bC
		eg = bD
		dE = b3
		eh = bL
		ei = c7
		ej = bk
		iP = b4
		ek = c8
		el = b5
		gu = fs
		dF = bE
		em = dZ
		en = c9
		eo = da
		ep = db
		eq = dc
		er = dd
		es = b6
		et = de
		eu = b7
		ev = df
		ew = dg
		goto s
	}
	if c9 != 0 {
		ee = c6
		ef = bC
		eg = bD
		dE = b3
		eh = bL
		ei = c7
		ej = bk
		iP = b4
		ek = c8
		el = b5
		gu = fs
		dF = bE
		em = dZ
		en = c9
		eo = da
		ep = db
		eq = dc
		er = dd
		es = b6
		et = de
		eu = b7
		ev = df
		ew = dg
		goto s
	}
	q3 = base.B2i32(uint32(bC) <= uint32(b5))
	if uint32(bC) <= uint32(b5) {
		ic = b4
		fv = b5
		id = q3
		ie = dZ
		goto o
	}
	ft = b4 + 2
	h9 = b7 - b4
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ft-1))))
	*(*uint8)(unsafe.Add(a, uint32(bE)+11)) = uint8(dh)
	lj = base.B2i32(dh == 10)
	if dh == 10 {
		ic = dh
		fv = ft
		id = lj
		ie = h9
		goto o
	}
	q4 = base.B2i32(0 <= base.I32_extend8_s(dh))
	if 0 <= base.I32_extend8_s(dh) {
		ia = q4
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if fu == 0 {
		goto ep
	}
	q5 = base.B2i32(bD == fu)
	if bD == fu {
		ia = q5
		goto p
	}
	q6 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(bk)+32)) = q6
	ta = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = ta
	tb = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = tb
	tc = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = tc
	td = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(bk))) = td
	aJ = -1
	aK = bE
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = fv
	ig = ic
	fw = fv
	ih = id
	fx = ie
	goto aQ
eq:
	ic = ia
	fv = bC
	id = lj
	ie = ib
	goto o
p:
	lk = 1
	ib = h9 - lk
	if ib != 0 {
		ft = ft + lk
		h9 = ib
		goto eo
	}
	goto eq
ep:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bD
	ia = fu
	goto p
aR:
	m.StepsLeft = b - 1
	q8 = Fn5919(m, b3, 16942006, 4)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		R = c6
		S = bC
		T = bD
		U = b3
		V = bL
		W = c7
		X = bk
		Y = ig
		Z = c8
		aa = fw
		ab = ih
		ac = bE
		ad = fx
		ae = c9
		af = db
		ag = dc
		ah = dd
		ai = b6
		aj = de
		ak = b7
		al = df
		am = dg
		an = 7
		goto a
	}
	ii = q8
	goto aS
aT:
	N = c6
	G = bC
	ar = bD
	as = b3
	at = bL
	au = c7
	O = bk
	av = ii
	P = c8
	Q = fw
	H = bE
	aw = fx
	ax = 0
	ay = da
	az = db
	aA = dc
	aB = dd
	aC = b6
	aD = de
	aE = b7
	aF = df
	aG = dg
	goto b
aV:
	if bM != 0 {
		fF = b8
		d4 = ij
		d5 = ik
		dj = bM
		d6 = b9
		goto i
	}
	ca = b8 + 2
	rc = base.B2i32(uint32(k) <= uint32(ca))
	if uint32(k) <= uint32(ca) {
		fF = b8
		d4 = rc
		d5 = ca
		dj = bM
		d6 = b9
		goto i
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	rd = base.B2i32(ll != 63)
	if ll != 63 {
		fF = b8
		d4 = rd
		d5 = ca
		dj = bM
		d6 = b9
		goto i
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	ln = base.B2i32(lm != 35)
	if lm != 35 {
		iA = b8
		lG = ln
		lH = ca
		aZ = bM
		lI = b9
		goto bp
	}
	fy = base.B2i32(uint32(k) <= uint32(aS))
	il = ln
	im = ca
	goto aW
aX:
	if fy != 0 {
		lC = fy
		ix = il
		fC = im
		iy = bM
		fD = b9
		goto bi
	}
	lo = aS
	goto aY
a0:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(io)
	fz = base.B2i32(io != 92)
	bl = io
	bq = bP + 1
	goto a1
a2:
	if fz == 0 {
		goto er
	}
	rh = base.B2i32(bl == 41)
	if bl == 41 {
		ir = bP
		is = rh
		it = in
		goto a7
	}
	ls = base.B2i32(0 <= base.I32_extend8_s(bl))
	if 0 <= base.I32_extend8_s(bl) {
		lz = ls
		iv = bl
		iw = bP
		d3 = bq
		goto bf
	}
	lt = bq
	lu = ls
	lv = bP
es:
	ip = lt
	iq = lu
	bQ = lv
	goto a3
er:
	lt = bP
	lu = fz
	lv = bq
	goto es
a4:
	m.StepsLeft = b - 1
	rj = Fn1960(m, bQ, k, y)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = ip
		Z = F
		aa = aS
		ab = iq
		ac = h
		ad = bl
		ae = bQ
		af = aY
		ag = bq
		ah = bN
		ai = J
		aj = bO
		ak = aq
		al = K
		am = L
		an = 8
		goto a
	}
	di = rj
	goto a5
a6:
	if di <= 0 {
		cu = l
		gA = aS
		gB = h
		goto k
	}
	lw = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	lx = base.B2i32(0 <= lw)
	if 0 <= lw {
		d1 = di
		fA = lx
		fB = bl
		d2 = bQ
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d0 == 0 {
		goto et
	}
	rm = base.B2i32(y == d0)
	if y == d0 {
		d1 = di
		fA = rm
		fB = d0
		d2 = bQ
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = rn
	te = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = te
	tf = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = tf
	tg = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = tg
	th = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(l))) = th
	aJ = -1
	aK = h
	goto c
et:
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	d1 = di
	fA = lx
	fB = d0
	d2 = bQ
	goto h
a8:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bq
	goto a9
ba:
	m.StepsLeft = b - 1
	rq = Fn5919(m, A, 16942006, 4)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = ir
		Z = F
		aa = aS
		ab = is
		ac = h
		ad = bl
		ae = it
		af = aY
		ag = bq
		ah = bN
		ai = J
		aj = bO
		ak = aq
		al = K
		am = L
		an = 9
		goto a
	}
	iu = rq
	goto bb
bc:
	N = ao
	G = k
	ar = y
	as = A
	at = D
	au = I
	O = l
	av = iu
	P = F
	Q = aS
	H = h
	aw = bl
	ax = 0
	ay = ap
	az = aY
	aA = bq
	aB = bN
	aC = J
	aD = bO
	aE = aq
	aF = K
	aG = L
	goto b
bd:
	ly = d1
	goto be
bg:
	lA = base.B2i32(uint32(d3) < uint32(k))
	if uint32(d3) < uint32(k) {
		bP = d3
		lp = lA
		lq = iv
		in = iw
		lr = bq
		goto aZ
	}
	lB = lA
	goto bh
bj:
	rw = 40
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(rw)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aS
	fE = h + 11
	goto bk
bl:
	lD = 1
	m.StepsLeft = b - 1
	ry = Fn5919(m, A, fE, lD)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == lD {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = fE
		Z = F
		aa = aS
		ab = ix
		ac = h
		ad = fC
		ae = iy
		af = aY
		ag = fD
		ah = bN
		ai = J
		aj = bO
		ak = aq
		al = K
		am = L
		an = 10
		goto a
	}
	iz = ry
	goto bm
bn:
	N = ao
	G = k
	ar = y
	as = A
	at = D
	au = I
	O = l
	av = iz
	P = F
	Q = aS
	H = h
	aw = fC
	ax = 0
	ay = ap
	az = aY
	aA = fD
	aB = bN
	aC = J
	aD = bO
	aE = aq
	aF = K
	aG = L
	goto b
bo:
	lE = 0
	lF = base.B2i32(dj == lE) & base.B2i32(F != lE)
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = lF
	a6 = F
	a7 = aS
	bm = d4
	aV = h
	a8 = d5
	a9 = dj
	ba = ap
	bb = aY + lF
	bc = d6
	bd = bN
	be = J
	bf = bO
	bg = aq
	bh = K
	bi = L
	goto d
bq:
	lJ = 0
	lK = lJ
	lL = F + aY
	lM = K - iA
	lN = lJ
	goto br
bt:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dk = lQ - 105
	aH = lQ
	goto bu
bv:
	switch dk {
	case 0, 4:
		iG = bR
		ma = dk
		mb = aI
		mc = E
		goto bO
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		fL = bR
		fM = dk
		br = aI
		goto q
	case 15:
		iF = bR
		lX = dk
		lY = aI
		goto bJ
	default:
	}
	dl = 1
	switch aH - 41 {
	case 0, 17:
	default:
		fL = bR
		fM = dl
		br = aI
		goto q
	case 4:
		iH = bR
		dn = dl
		d8 = aI
		fN = E
		goto r
	}
	if E == 0 {
		goto eu
	}
	rF = base.B2i32(E != -1)
	if E != -1 {
		goto K
	}
	if J != 0 {
		goto K
	}
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = rF
	a6 = F
	a7 = dl
	bm = aI
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = aI
	bc = aT
	bd = E
	be = 0
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
eu:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = bR
	a6 = F
	a7 = dl
	bm = aI
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = aI
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
K:
	if E != 1 {
		goto ev
	}
	rG = base.B2i32(J == 0)
	if J != 0 {
		a0 = ao
		a1 = k
		a2 = y
		aU = A
		a3 = D
		a4 = I
		a5 = l
		bs = rG
		a6 = F
		a7 = dl
		bm = aI
		aV = h
		a8 = aN
		a9 = aZ
		ba = ap
		bb = aI
		bc = aT
		bd = E
		be = J
		bf = aH
		bg = aq
		bh = K
		bi = L
		goto d
	}
ev:
	fG = base.B2i32(aH != 58)
	dm = dl
	goto bw
bx:
	if fG != 0 {
		iB = fG
		fK = aI
		goto bG
	}
	fH = h + 11
	goto by
bz:
	lR = 1
	m.StepsLeft = b - 1
	rJ = Fn5919(m, A, fH, lR)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == lR {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = fH
		Z = F
		aa = dm
		ab = aI
		ac = h
		ad = aN
		ae = aZ
		af = aY
		ag = aT
		ah = E
		ai = J
		aj = aH
		ak = aq
		al = K
		am = L
		an = 11
		goto a
	}
	lS = rJ
	goto bA
bB:
	if E == 1 {
		goto ew
	}
	lT = 0
ex:
	fI = L | lT
	d7 = h + 12
	goto bC
ew:
	lT = 2
	goto ex
bD:
	lU = 1
	m.StepsLeft = b - 1
	rN = Fn5321(m, d7, k, y, A, D, I, l, fI, lU)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == lU {
		R = ao
		S = k
		T = y
		U = A
		V = D
		W = I
		X = l
		Y = fI
		Z = F
		aa = dm
		ab = d7
		ac = h
		ad = aN
		ae = aZ
		af = aY
		ag = aT
		ah = E
		ai = J
		aj = aH
		ak = aq
		al = K
		am = L
		an = 12
		goto a
	}
	fJ = rN
	goto bE
bF:
	rQ = base.B2i32(0 <= fJ)
	if 0 <= fJ {
		gE = ao
		ez = k
		jm = y
		jn = A
		jo = D
		jp = I
		gF = l
		jq = rQ
		gG = F
		gH = dm
		jr = d7
		eA = h
		js = aN
		jt = aZ
		ju = ap
		jv = aY
		jw = aT
		jx = E
		jy = J
		jz = aH
		jA = aq
		jB = K
		jC = L
		goto R
	}
	aJ = -1
	aK = h
	goto c
bH:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = iB
	a6 = F
	a7 = dm
	bm = fK
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = fK
	bc = aT
	bd = E
	be = base.B2i32(E == 1)
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
bI:
	lV = 0
	lW = base.B2i32(fL == lV)
	if lW == lV {
		goto ey
	}
	iC = aH - 97
	iD = base.B2i32(uint32(iC) <= 20)
	if iD == 0 {
		goto ez
	}
	iE = int32(1) << (uint(iC) % 32) & 1048585
	if iE == 0 {
		goto eA
	}
	iH = iE
	dn = 0
	d8 = br
	fN = E
	goto r
ey:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = lW
	a6 = F
	a7 = fM
	bm = br
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = br
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
ez:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = iC
	a6 = F
	a7 = iD
	bm = br
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = br
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
eA:
	a0 = ao
	a1 = k
	a2 = y
	aU = A
	a3 = D
	a4 = I
	a5 = l
	bs = iE
	a6 = F
	a7 = iD
	bm = br
	aV = h
	a8 = aN
	a9 = aZ
	ba = ap
	bb = br
	bc = aT
	bd = E
	be = J
	bf = aH
	bg = aq
	bh = K
	bi = L
	goto d
bK:
	lZ = -1
	goto bL
bM:
	l9 = E
	goto bN
bP:
	md = ma
	goto bQ
bR:
	me = 1
	mf = aN + me
	iI = aT - me
	if iI != 0 {
		bR = dn
		lO = dn
		aI = d8
		aN = mf
		aT = iI
		E = fN
		lP = aH
		goto bs
	}
	mg = dn
	mh = mf
	mi = iI
	goto bS
bT:
	mj = aY
	goto bU
bV:
	fO = bs
	goto bW
bX:
	mk = 1
	m.StepsLeft = b - 1
	rZ = Fn5919(m, aU, fO, mk)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == mk {
		R = a0
		S = a1
		T = a2
		U = aU
		V = a3
		W = a4
		X = a5
		Y = fO
		Z = a6
		aa = a7
		ab = bm
		ac = aV
		ad = a8
		ae = a9
		af = bb
		ag = bc
		ah = bd
		ai = be
		aj = bf
		ak = bg
		al = bh
		am = bi
		an = 13
		goto a
	}
	iJ = rZ
	goto bY
b0:
	fP = ml
	goto b1
b2:
	mm = 1
	m.StepsLeft = b - 1
	r4 = Fn5919(m, cc, fP, mm)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == mm {
		R = cb
		S = do
		T = dp
		U = cc
		V = dq
		W = dr
		X = ds
		Y = fP
		Z = bS
		aa = cd
		ab = iK
		ac = bT
		ad = dt
		ae = du
		af = dw
		ag = dx
		ah = dy
		ai = dz
		aj = dA
		ak = dB
		al = dC
		am = dD
		an = 14
		goto a
	}
	mn = r4
	goto b3
b4:
	iL = base.B2i32(bS == 0)
	if bS == 0 {
		N = cb
		G = do
		ar = dp
		as = cc
		at = dq
		au = dr
		O = ds
		av = iL
		P = bS
		Q = cd
		H = bT
		aw = dt
		ax = du
		ay = dv
		az = dw
		aA = dx
		aB = dy
		aC = dz
		aD = dA
		aE = dB
		aF = dC
		aG = dD
		goto b
	}
	if du != 0 {
		N = cb
		G = do
		ar = dp
		as = cc
		at = dq
		au = dr
		O = ds
		av = iL
		P = bS
		Q = cd
		H = bT
		aw = dt
		ax = du
		ay = dv
		az = dw
		aA = dx
		aB = dy
		aC = dz
		aD = dA
		aE = dB
		aF = dC
		aG = dD
		goto b
	}
	mo = dw - 1
	if mo != 0 {
		N = cb
		G = do
		ar = dp
		as = cc
		at = dq
		au = dr
		O = ds
		av = iL
		P = bS
		Q = cd
		H = bT
		aw = dt
		ax = 0
		ay = dv
		az = mo
		aA = dx
		aB = dy
		aC = dz
		aD = dA
		aE = dB
		aF = dC
		aG = dD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd
	aJ = 0
	aK = bT
	goto c
b6:
	f8 = mp
	goto b7
b8:
	mq = 1
	m.StepsLeft = b - 1
	r9 = Fn5919(m, d9, f8, mq)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == mq {
		R = fQ
		S = fR
		T = fS
		U = d9
		V = fT
		W = fU
		X = fV
		Y = f8
		Z = fW
		aa = fX
		ab = iM
		ac = ea
		ad = fY
		ae = eb
		af = f0
		ag = f1
		ah = f2
		ai = f3
		aj = f4
		ak = f5
		al = f6
		am = f7
		an = 15
		goto a
	}
	mr = r9
	goto b9
ca:
	ms = base.B2i32(eb != 0)
	N = fQ
	G = fR
	ar = fS
	as = d9
	at = fT
	au = fU
	O = fV
	av = ms
	P = fW
	Q = fX
	H = ea
	aw = fY
	ax = eb - ms
	ay = fZ
	az = f0
	aA = f1
	aB = f2
	aC = f3
	aD = f4
	aE = f5
	aF = f6
	aG = f7
	goto b
cc:
	gt = mt
	goto cd
ce:
	mu = 1
	m.StepsLeft = b - 1
	se = Fn5919(m, ec, gt, mu)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == mu {
		R = f9
		S = ga
		T = gb
		U = ec
		V = gc
		W = gd
		X = ge
		Y = gt
		Z = gf
		aa = gg
		ab = iN
		ac = ed
		ad = gh
		ae = gi
		af = gk
		ag = gl
		ah = gm
		ai = gn
		aj = gp
		ak = gq
		al = gr
		am = gs
		an = 16
		goto a
	}
	iO = se
	goto cf
cg:
	N = f9
	G = ga
	ar = gb
	as = ec
	at = gc
	au = gd
	O = ge
	av = iO
	P = gf
	Q = gg
	H = ed
	aw = gh
	ax = gi + 1
	ay = gj
	az = gk
	aA = gl
	aB = gm
	aC = gn
	aD = gp
	aE = gq
	aF = gr
	aG = gs
	goto b
ch:
	gv = iP
	goto ci
cj:
	mv = 1
	m.StepsLeft = b - 1
	sj = Fn5919(m, dE, gv, mv)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == mv {
		R = ee
		S = ef
		T = eg
		U = dE
		V = eh
		W = ei
		X = ej
		Y = gv
		Z = ek
		aa = el
		ab = gu
		ac = dF
		ad = em
		ae = en
		af = ep
		ag = eq
		ah = er
		ai = es
		aj = et
		ak = eu
		al = ev
		am = ew
		an = 17
		goto a
	}
	iQ = sj
	goto ck
cl:
	m.StepsLeft = b - 1
	sn = Fn5919(m, bU, ch, bG)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		R = ce
		S = cf
		T = bt
		U = bU
		V = bF
		W = cg
		X = bj
		Y = ch
		Z = ci
		aa = bG
		ab = gw
		ac = bH
		ad = cj
		ae = ck
		af = cm
		ag = cn
		ah = co
		ai = cp
		aj = cq
		ak = cr
		al = cs
		am = ct
		an = 18
		goto a
	}
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = ch + bG
	gx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gx == 0 {
		goto eB
	}
	sq = base.B2i32(bt == gx)
	if bt == gx {
		N = ce
		G = cf
		ar = bt
		as = bU
		at = bF
		au = cg
		O = bj
		av = sq
		P = ci
		Q = bG
		H = bH
		aw = cj
		ax = ck
		ay = cl
		az = cm
		aA = cn
		aB = co
		aC = cp
		aD = cq
		aE = cr
		aF = cs
		aG = ct
		goto b
	}
	sr = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(bj)+32)) = sr
	ti = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = ti
	tj = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = tj
	tk = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = tk
	tl = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(bj))) = tl
	aJ = -1
	aK = bH
	goto c
eB:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bt
	N = ce
	G = cf
	ar = bt
	as = bU
	at = bF
	au = cg
	O = bj
	av = gx
	P = ci
	Q = bG
	H = bH
	aw = cj
	ax = ck
	ay = cl
	az = cm
	aA = cn
	aB = co
	aC = cp
	aD = cq
	aE = cr
	aF = cs
	aG = ct
	goto b
co:
	gy = *(*int32)(unsafe.Add(a, uint32(H)+12))
	st = base.B2i32(uint32(gy) < uint32(G))
	if uint32(gy) < uint32(G) {
		n = N
		e = G
		f = ar
		g = as
		i = at
		o = au
		d = O
		j = gy
		p = P
		gI = Q
		gJ = st
		c = H
		eC = aw
		q = ax
		r = ay
		s = az
		aO = aA
		t = aB
		u = aC
		aP = aD
		v = aE
		w = aF
		x = aG
		goto U
	}
	mw = gy
	goto cp
cr:
	iR = 0
	if mA == iR {
		aJ = iR
		aK = gz
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz
	aJ = iR
	aK = gz
	goto c
cs:
	sw = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(cu)+24)) = sw
	tm = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(cu)+16)) = tm
	tn = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = tn
	to = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(cu))) = to
	mC = -1
	goto ct
cu:
	m.G0 = aK + 16
	m.StepsLeft = b
	return aJ
}
func Fn7227(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, A, ag, ah, ai, d, c, N, aj, ak, al int32
	var am, an, ao, ap, e, aq, ar, i, as, at, l, au, O, av, aw, ax int32
	var j, ay, P, az, aA, Q, aB, aC, n, aD, aE, aF, aG, aH, aI, R int32
	var aJ, aK, B, C, aL, aM, aN, aO, aP, aQ, aR, aS, S, aT, aU, aV int32
	var aW, aX, aY, aZ, T, a0, a1, a2, a3, D, a4, a5, o, a6, a7, a8 int32
	var a9, p, ba, bb, bc, bd, q, be, bf, bg, bh, r, bi, bj, bk, bl int32
	var s, bm, bn, bo, bp, t, bq, br, bs, bt, u, bu, bv, bw, bx, v int32
	var by, bz, bA, bB, w, bC, bD, bE, bF, x, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, E, bO, bP, bQ, F, U, V, bR, bS, bT, bU, bV, bW, bX int32
	var W, bY, y, G, bZ, X, Y, z, k, Z, b0, b1, H, b2, b3, I int32
	var b4, aa, b5, b6, J, b7, b8, b9, ca, cb, cc, cd, K, ce, cf, cg int32
	var ch, f, g, ci, cj, ck, cl, cm, cn, L, co, cp, cq int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = l0
	c = l1
	N = h
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	e = h
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	i = N
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	l = i
m:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(e == O) != 0 {
		goto n
	}
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	j = l
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	aA = m.G1
	if aA == 0 {
		D = j
		goto c
	}
	Q = j
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	n = Q
v:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	D = n
c:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	o = D
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	p = o
D:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	q = p
H:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	r = q
L:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	s = r
P:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	t = s
T:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	u = t
X:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 9) != 0 {
		goto Y
	}
Z:
	bw = m.G1
	if bw == 0 {
		goto aa
	}
	v = u
ab:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	w = v
af:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 11) != 0 {
		goto ag
	}
ah:
	bE = m.G1
	if bE == 0 {
		goto ai
	}
	x = w
aj:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 12) != 0 {
		goto ak
	}
al:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 13) != 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d = ag
	c = ah
	N = ai
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = g
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	m.StepsLeft = b
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto i
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c+236)))
	i = ar - 1
	goto k
l:
	switch i {
	case 0, 1:
	case 2:
		Q = i
		goto t
	default:
		D = i
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+224)))
	l = at
	goto m
n:
	m.StepsLeft = b - 1
	Fn2867(m, d, l)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		f = l
		g = 0
		goto a
	}
	goto o
p:
	ax = *(*int32)(unsafe.Add(a, uint32(c+228)))
	j = ax
	goto q
r:
	m.StepsLeft = b - 1
	Fn2867(m, d, j)
	a = m.M
	b = m.StepsLeft
	P = 1
	az = m.G1
	if az == P {
		f = j
		g = P
		goto a
	}
	goto s
u:
	aC = *(*int32)(unsafe.Add(a, uint32(c+228)))
	n = aC
	goto v
w:
	aE = m.G1
	if aE == 2 {
		goto ao
	}
	B = d
	C = n
ap:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto aq
	}
	S = 0
ar:
	if base.B2i32(aL == 0)|base.B2i32(S == 0) != 0 {
		goto as
	}
d:
	a3 = m.G1
	if a3 == 1 {
		f = n
		g = 2
		goto a
	}
	goto x
ao:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	B = aJ
	C = aK
	goto ap
at:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = B
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	goto d
aq:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	S = aS
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2869(m, B, C)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto at
	}
	goto d
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	o = a5
	goto z
A:
	m.StepsLeft = b - 1
	Fn2867(m, d, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = o
		g = 3
		goto a
	}
	goto B
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+176)))
	p = a9
	goto D
E:
	m.StepsLeft = b - 1
	Fn2867(m, d, p)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = p
		g = 4
		goto a
	}
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(c+180)))
	q = bd
	goto H
I:
	m.StepsLeft = b - 1
	Fn2867(m, d, q)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		f = q
		g = 5
		goto a
	}
	goto J
K:
	bh = *(*int32)(unsafe.Add(a, uint32(c+184)))
	r = bh
	goto L
M:
	m.StepsLeft = b - 1
	Fn2867(m, d, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = r
		g = 6
		goto a
	}
	goto N
O:
	bl = *(*int32)(unsafe.Add(a, uint32(c+152)))
	s = bl
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2867(m, d, s)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = s
		g = 7
		goto a
	}
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, uint32(c+156)))
	t = bp
	goto T
U:
	m.StepsLeft = b - 1
	Fn2867(m, d, t)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		f = t
		g = 8
		goto a
	}
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, uint32(c+144)))
	u = bt
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2867(m, d, u)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		f = u
		g = 9
		goto a
	}
	goto Z
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(c+204)))
	v = bx
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2867(m, d, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		f = v
		g = 10
		goto a
	}
	goto ad
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(c+252)))
	w = bB
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2867(m, d, w)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		f = w
		g = 11
		goto a
	}
	goto ah
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(c+244)))
	x = bF
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2867(m, d, x)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		f = x
		g = 12
		goto a
	}
	goto al
am:
	bJ = m.G1
	if bJ == 2 {
		goto au
	}
	F = c
	U = h
	V = h
av:
	bR = m.G1
	if bR == 2 {
		goto aw
	}
	W = h
ax:
	bY = m.G1
	if bY == 0 {
		goto ay
	}
	X = F
	Y = U
	z = V
az:
	k = X
	Z = Y
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto aB
	}
	H = Z
aC:
	b2 = m.G1
	if b2 == 0 {
		goto aD
	}
	I = H
aE:
	b4 = m.G1
	aa = 0
	if base.B2i32(b4 == aa)|base.B2i32(W == aa) != 0 {
		goto aF
	}
e:
	b6 = m.G1
	if b6 == 0 {
		goto aG
	}
b:
	ch = m.G1
	if ch == 1 {
		f = x
		g = 13
		goto a
	}
	goto an
au:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bO
	U = bP
	V = bQ
	goto av
aH:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	goto b
aw:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = bX
	goto ax
ay:
	y = F + 212
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = base.B2i32(G == y)
	if G == y {
		goto b
	}
	X = G
	Y = bZ
	z = y
	goto az
aB:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	H = base.B2i32(b1&1 == 0)
	goto aC
aD:
	if H != 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	I = b3
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2866(m, I)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto aH
	}
	goto e
aG:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	b7 = base.B2i32(z != J)
	if z != J {
		k = J
		Z = b7
		goto aA
	}
	goto b
	goto b
}
func Fn7856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7578(m, aO, ce, cf, cb, cd)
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
	m8 = Fn7572(m, ck, d9, ea, eb, he)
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
	nn = Fn7823(m, e, aN, cm, 0)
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
	Fn7578(m, cq, cp, cr, cs, 297)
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
	Fn7578(m, cv, cu, cw, cx, 297)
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
	Fn7582(m, cC, cD, bE, cB, 298, bF)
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
	oe = Fn7533(m, cI, 20, 4)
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
	Fn7582(m, bH, bJ, bK, bI, 213, bL)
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
	oH = Fn7610(m, E, 4319, B)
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
	eR = 16792303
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
	pe = Fn7572(m, cU, eQ, eR, eS, 2)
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
	Fn7715(m, ac, aY, iH, iH, iI)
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
	px = Fn7823(m, ac, bU, aY, 0)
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
	pA = Fn7610(m, az, 4319, ac)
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
	Fn7578(m, c1, c0, c2, c3, 299)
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
	pO = Fn7856(m, c4, c6, c5, jC)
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
	p4 = Fn7588(m, bZ, C, bn)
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
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[73]))))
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
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(qj)+uint32(_consts[74]))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+uint32(_consts[75]))))
	if j1 == 0 {
		goto dz
	}
	if aB == 1 {
		goto i
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+uint32(_consts[74]))))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(qm+j1<<4)+uint32(_consts[75]))))
	if j2 == 0 {
		goto dA
	}
	if aB == 2 {
		goto i
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(qn)+uint32(_consts[74]))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(qo+j2<<4)+uint32(_consts[75]))))
	if j3 == 0 {
		goto dB
	}
	if aB == 3 {
		goto i
	}
	j4 = 4
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+uint32(_consts[74]))))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq+j3<<(uint(j4)%32))+uint32(_consts[75]))))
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
	Fn8100(m, 16922293, 16886485, 365, 16841822)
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
	q9 = Fn7571(m, df, dh, bq, de)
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
	Fn7715(m, aa, b4, fo, de, ff)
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
	rt = Fn7823(m, f, b2, di, 0)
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
	Fn7578(m, dk, dl, dm, dn, 291)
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
	Fn7817(m, f, b8)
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
	sA = Fn7533(m, dq, 40, 4)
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
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 16793767
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(br))) = 16841358
	fV = br
	goto eq
er:
	m.StepsLeft = b - 1
	tj = Fn8169(m, 18622928, 16974679, fV)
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
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16793870
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(bs))) = 16815592
	f7 = bs
	goto eB
eC:
	m.StepsLeft = b - 1
	tQ = Fn8169(m, 18622928, 16974679, f7)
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
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 16882255
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(bt))) = 16922139
	gj = bt
	goto eM
eN:
	m.StepsLeft = b - 1
	un = Fn8169(m, 18622928, 16974679, gj)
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
	Fn7578(m, dC, dB, dA, dz, 286)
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
	Fn7578(m, dH, dG, dF, dE, 285)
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
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 16853259
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16940656
	gv = bx
	goto fw
fx:
	m.StepsLeft = b - 1
	vI = Fn8169(m, 18622928, 16974679, gv)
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
	wu = Fn7533(m, dK, 44, 4)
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
	Fn7578(m, dZ, d0, d2, d3, 299)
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
	xp = Fn7533(m, d5, 20, 4)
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
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, qK, qL, qM, qN, qO, D, qP, qQ, qR, qS, qT, qU, qV, qW, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, d, dV, ak, e int32
	var la, lb, lc, ld, le, lf, gS, lg, a2, a3, aa, an, lh, li, a4, bP int32
	var lj, ra, rb, rc, rd, re, rf, rg, h, rh, ri, lk, cu, ll, lm, dW int32
	var dX, rj, rk, rl, rm, rn, b, dY, W, X, S, H, ab, bQ, ao, gT int32
	var ro, rp, ln, lo, dZ, gU, rq, lp, rr, rs, d0, rt, ru, lq, rv, rw int32
	var rx, ry, lr, d1, cv, cw, cx, cy, rz, ls, rA, rB, lt, cz, cA, cB int32
	var cC, rC, lu, gV, rD, rE, rF, gW, lv, rG, lw, I, ay, ap, aq, ac int32
	var rH, d2, rI, lx, gX, rJ, rK, ly, rL, gY, rM, cD, a5, lz, gZ, lA int32
	var lB, lC, az, bR, g0, g, rN, d3, d4, cE, rO, lD, rP, rQ, g1, rR int32
	var g2, lE, rS, a6, g3, lF, g4, lG, g5, g6, g7, g8, rT, rU, rV, a7 int32
	var d5, g9, d6, rW, ha, rX, lH, lI, lJ, hb, f, hc, d7, rY, rZ, d8 int32
	var d9, ea, G, r0, lK, eb, ec, r1, r2, r3, r4, lL, lM, lN, r5, lO int32
	var lP, lQ, lR, lS, ed, ee, cF, hd, cG, r6, r7, lT, lU, lV, lW, J int32
	var C, K, lX, cH, bS, bT, r8, a8, cI, r9, a9, lY, lZ, ef, cJ, l4 int32
	var he, l5, sa, l6, eg, hf, l7, eh, ei, bU, aA, aB, sb, ej, bV, ek int32
	var el, sc, sd, se, em, sf, sg, bW, cK, sh, l8, l9, ma, si, bX, ba int32
	var bb, bc, sj, sk, en, sl, sm, mb, mc, T, md, me, bY, mf, U, Y int32
	var ar, sn, so, mg, mh, sp, bZ, aC, ad, sq, mi, mj, mk, ml, sr, mm int32
	var mn, cL, eo, cM, ss, st, hg, su, sv, bd, hh, hi, hj, hk, ep, hl int32
	var mo, hm, hn, sw, b0, ho, mp, sx, sy, eq, cN, mq, mr, aD, sz, cO int32
	var hp, er, hq, ms, hr, hs, sA, aE, ht, mt, es, sB, hu, mu, sC, hv int32
	var et, mv, mw, eu, sD, hw, sE, sF, sG, be, hx, hy, hz, hA, ev, hB int32
	var mx, hC, hD, sH, b1, hE, my, sI, sJ, ew, cP, mz, mA, bf, sK, ex int32
	var hF, ey, hG, mB, hH, hI, sL, bg, hJ, sM, sN, hK, ez, mC, mD, mE int32
	var mF, mG, eA, aF, hL, aG, sO, mH, cQ, cR, cS, sP, sQ, sR, mI, cT int32
	var eB, sS, sT, sU, cU, sV, sW, sX, hM, eC, eD, b2, cV, sY, sZ, s0 int32
	var hN, s1, s2, bh, hO, hP, hQ, hR, eE, hS, mJ, hT, hU, s3, b3, hV int32
	var mK, s4, s5, eF, cW, mL, mM, aH, s6, cX, hW, eG, hX, mN, hY, hZ int32
	var s7, aI, h0, mO, eH, s8, h1, mP, s9, h2, eI, mQ, mR, eJ, ta, h3 int32
	var tb, tc, td, bi, h4, h5, h6, h7, eK, h8, mS, h9, ia, te, b4, ib int32
	var mT, tf, tg, eL, cY, mU, mV, bj, th, eM, ic, eN, id, mW, ie, ig int32
	var ti, bk, ih, tj, tk, ii, eO, mX, mY, mZ, m0, m1, eP, aJ, ij, aK int32
	var tl, m2, cZ, c0, c1, tm, tn, to, m3, c2, eQ, tp, tq, tr, c3, ts int32
	var tt, tu, m4, ik, il, b5, eR, tv, tw, tx, im, ty, tz, bl, in, io int32
	var ip, iq, eS, ir, m5, is, it, tA, b6, iu, m6, tB, tC, eT, c4, m7 int32
	var m8, aL, tD, c5, iv, eU, iw, m9, ix, iy, tE, aM, iz, na, eV, tF int32
	var iA, nb, tG, iB, eW, nc, nd, eX, tH, iC, tI, tJ, tK, bm, iD, iE int32
	var iF, iG, eY, iH, ne, iI, iJ, tL, b7, iK, nf, tM, tN, eZ, c6, ng int32
	var nh, bn, tO, e0, iL, e1, iM, ni, iN, iO, tP, bo, iP, tQ, tR, iQ int32
	var e2, nj, nk, nl, nm, nn, e3, aN, iR, aO, tS, no, c7, c8, c9, tT int32
	var tU, tV, np, da, e4, tW, tX, tY, db, tZ, t0, t1, nq, iS, iT, dc int32
	var e5, t2, e6, t3, t4, iU, t5, t6, bp, iV, iW, iX, iY, e7, iZ, nr int32
	var i0, i1, t7, b8, i2, ns, t8, t9, e8, dd, nt, nu, aP, ua, de, i3 int32
	var e9, i4, nv, i5, i6, ub, aQ, i7, nw, fa, uc, i8, nx, ud, i9, fb int32
	var ny, nz, fc, ue, ja, uf, ug, uh, bq, jb, jc, jd, je, fd, jf, nA int32
	var jg, jh, ui, b9, ji, nB, uj, uk, fe, df, nC, nD, br, ul, ff, jj int32
	var fg, jk, nE, jl, jm, um, bs, jn, un, uo, jo, fh, nF, nG, nH, nI int32
	var nJ, fi, aR, jp, aS, up, nK, dg, dh, di, uq, ur, us, nL, dj, fj int32
	var ut, uu, uv, dk, uw, ux, uy, nM, jq, jr, aT, dl, uz, uA, uB, uC int32
	var dm, dn, do, uD, uE, uF, nN, nO, nP, ae, nQ, uG, nR, uH, uI, fk int32
	var ca, cb, aU, uJ, uK, uL, dp, uM, uN, uO, dq, dr, ds, uP, uQ, uR int32
	var nS, js, nT, uS, uT, uU, fl, fm, fn, uV, uW, V, L, N, O, P int32
	var uX, nU, fo, nV, nW, nX, nY, nZ, n0, fp, fq, n1, fr, jt, fs, af int32
	var uY, uZ, u0, u1, ft, bt, u2, ju, fu, fv, u3, n2, jv, u4, fw, u5 int32
	var fx, u6, u7, n3, n4, u8, u9, va, fy, cc, fz, dt, cd, fA, fB, fC int32
	var fD, vb, vc, vd, ve, vf, n5, fE, du, n6, jw, n7, vg, n8, n9, jx int32
	var oa, fF, fG, ob, fH, dv, oc, jy, od, vh, oe, of, jz, og, fI, fJ int32
	var fK, fL, jA, jB, fM, fN, fO, vi, vj, vk, vl, vm, vn, aV, vo, vp int32
	var vq, vr, vs, vt, vu, as, bu, dw, ce, oh, jC, jD, vv, vw, vx, vy int32
	var vz, vA, vB, cf, vC, vD, oi, at, oj, vE, fP, fQ, vF, ok, vG, vH int32
	var ol, fR, aW, vI, vJ, jE, dx, om, fS, jF, jG, vK, vL, on, vM, oo int32
	var jH, ag, vN, vO, vP, vQ, vR, vS, vT, vU, vV, op, vW, oq, or, vX int32
	var vY, vZ, os, v0, v1, v2, v3, v4, v5, v6, v7, v8, jI, jJ, jK, v9 int32
	var ot, wa, wb, wc, wd, we, wf, wg, ou, wh, wi, wj, wk, wl, wm, wn int32
	var ov, wo, wp, cg, jL, wq, ow, wr, ws, wt, wu, wv, ww, wx, wy, ox int32
	var wz, wA, wB, wC, wD, wE, wF, oy, oz, oA, wG, oB, wH, wI, wJ, wK int32
	var wL, wM, wN, oC, wO, wP, wQ, wR, wS, wT, wU, oD, wV, wW, ch, jM int32
	var wX, oE, wY, wZ, w0, w1, w2, w3, w4, w5, oF, w6, w7, w8, w9, xa int32
	var xb, xc, dy, dz, dA, dB, xd, xe, xf, xg, xh, xi, aX, xj, xk, xl int32
	var xm, xn, xo, oG, jN, bv, bw, au, bx, ci, by, al, bz, cj, av, xp int32
	var ck, xq, xr, xs, xt, oH, oI, fT, bA, ah, xu, xv, cl, dC, dD, aw int32
	var oJ, xw, oK, oL, oM, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, xx int32
	var xy, xz, oN, jY, fU, fV, jZ, fW, am, xA, j0, oO, fX, aY, bB, xB int32
	var xC, dE, bC, dF, ax, xD, xE, oP, oQ, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, xF, xG, xH, oR, oS, kb, kc, kd, ke, fY, xI, oT, xJ int32
	var fZ, f0, xK, f1, oU, oV, oW, kf, f2, kg, oX, dG, oY, kh, dH, f3 int32
	var xL, xM, oZ, xN, f4, aZ, dI, xO, xP, xQ, o0, xR, ki, kj, o1, o2 int32
	var o3, o4, kk, kl, xS, xT, bD, km, kn, ko, kp, f5, kq, o5, kr, ks int32
	var xU, cm, kt, o6, xV, xW, f6, dJ, o7, o8, a0, xX, dK, ku, f7, kv int32
	var o9, kw, kx, xY, a1, ky, pa, f8, xZ, kz, pb, x0, kA, f9, pc, pd int32
	var kB, pe, pf, kC, x1, x2, x3, bE, kD, kE, kF, kG, ga, kH, pg, kI int32
	var kJ, x4, cn, kK, ph, x5, x6, gb, dL, pi, pj, bF, x7, gc, kL, gd int32
	var kM, pk, kN, kO, x8, bG, kP, x9, ya, kQ, ge, pl, pm, pn, po, dM int32
	var gf, dN, bH, kR, yb, yc, pp, co, gg, yd, ye, gh, dO, pq, pr, ps int32
	var kS, kT, yf, pt, yg, yh, pu, pv, pw, px, kU, yi, py, pz, pA, yj int32
	var pB, pC, kV, kW, pD, pE, yk, pF, pG, pH, pI, dP, pJ, pK, pL, pM int32
	var pN, pO, kX, kY, kZ, k0, k1, k2, k3, yl, pP, gi, pQ, pR, pS, pT int32
	var pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, ym, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, yn, yo, yp, dQ, p6 int32
	var p7, p8, p9, qa, qb, qc, k4, qd, qe, qf, qg, qh, qi, qj, yq, qk int32
	var yr, ys, yt, yu, yv, yw, yx, ql, yy, yz, yA, yB, yC, yD, yE, qm int32
	var yF, yG, k5, yH, qn, qo, yI, yJ, yK, yL, yM, yN, yO, yP, qp, yQ int32
	var yR, yS, yT, yU, yV, yW, gy, yX, yY, qq, cp, yZ, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, y0, y1, y2 int32
	var y3, y4, y5, E, y6, y7, y8 int32
	var k6, y9, za, bI, ai, qr, gz, dR, aj, gA, bJ, qs, gB, zb, qt, qu int64
	var cq, cr, qv, qw, dS, Z, qx, gC, gD, bK, qy, gE, gF, qz, qA, gG int64
	var gH, k7, cs, qB, gI, gJ, gK, ct, qC, gL, gM, qD, gN, gO, gP, gQ int64
	var bL, bM, Q, R, bN, bO, zc, qE, qF, zd, qG, qH, ze, zf, zg, zh int64
	var gR, zi, zj, qI, k8, zk, dT, k9, qJ, dU, A, B int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sw, sA, sH, sL, s3, s7, te, ti, tA, tE, tL, tP, t7, ub, ui, um
	_, _, _, _, _, _, _ = wr, wY, xU, xY, x4, x8, yI
	F = 0
	k6 = 0
	qK = m.G1
	if qK == 2 {
		goto ai
	}
	d = l0
	dV = l1
	ak = l2
	e = l3
	la = F
	lb = F
	lc = F
	ld = F
	le = F
	lf = F
	gS = F
	lg = F
	a2 = F
	a3 = F
	aa = F
	an = F
	lh = F
	li = F
	a4 = F
	bP = F
	lj = F
	bI = k6
	ai = k6
aj:
	ra = m.G1
	if ra == 2 {
		goto ak
	}
	h = F
al:
	rh = m.G1
	if rh == 0 {
		goto am
	}
	b = la
	dY = lb
	W = lc
	X = ld
	S = le
	H = lf
	ab = lg
	bQ = lh
	ao = li
	gT = lj
an:
	ro = m.G1
	if ro == 0 {
		goto ao
	}
	dZ = dY
	gU = gS
ap:
	rq = m.G1
	lp = 0
	if base.B2i32(rq == lp)|base.B2i32(h == lp) != 0 {
		goto aq
	}
	d0 = gU
ar:
	rt = m.G1
	if rt == 0 {
		goto as
	}
	d1 = dZ
	cv = d0
	cw = a2
	cx = a3
	cy = a4
	gz = bI
at:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(h == 1) != 0 {
		goto au
	}
av:
	rB = m.G1
	if rB == 0 {
		goto aw
	}
	lt = d1
	cz = cv
	cA = cw
	cB = cx
	cC = cy
	dR = gz
ax:
	rC = m.G1
	if rC == 0 {
		goto ay
	}
	gV = lt
az:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(h == 2) != 0 {
		goto aA
	}
	gW = gV
aB:
	if gW != 0 {
		goto aC
	}
	lv = X
aD:
	rG = m.G1
	if rG != 0 {
		goto aE
	}
	lw = lv
aF:
	I = lw
	ay = cz
	ap = cA
	aq = cB
	ac = cC
	aj = dR
c:
	rH = m.G1
	if rH != 0 {
		goto aG
	}
	d2 = base.B2i32(H != 110)
aH:
	rI = m.G1
	if rI == 0 {
		goto aI
	}
	gX = d2
aJ:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(h == 3) != 0 {
		goto aK
	}
aL:
	ly = 0
	rL = m.G1
	if rL == ly {
		cp = ly
		goto d
	}
	gY = gX
p:
	rM = m.G1
	if rM == 0 {
		goto aM
	}
	az = gY
	bR = X
	g0 = ay
	g = bP
aN:
	rN = m.G1
	if rN == 0 {
		goto aO
	}
	d3 = g0
	d4 = ap
	cE = aq
aP:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(h == 4) != 0 {
		goto aQ
	}
	g1 = d3
aR:
	rR = m.G1
	if rR == 0 {
		goto aS
	}
	g5 = I
	g6 = g1
	g7 = d4
	g8 = cE
aT:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(h == 5) != 0 {
		goto aU
	}
aV:
	rV = m.G1
	if rV == 0 {
		gy = S
		goto j
	}
	a7 = g5
	d5 = g6
	g9 = g7
	d6 = g8
q:
	rW = m.G1
	if rW == 0 {
		goto aW
	}
	lH = a7
	lI = d5
	lJ = g9
aX:
	hb = lH
	f = lI
	hc = lJ
	d7 = d6
r:
	rY = m.G1
	if rY == 0 {
		goto aY
	}
	d8 = hb
	d9 = bR
	ea = H
	G = hc
aZ:
	r0 = m.G1
	if r0 == 0 {
		goto a0
	}
	eb = d8
	ec = S
a1:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(h == 6) != 0 {
		goto a2
	}
a3:
	r3 = m.G1
	if r3 == 0 {
		goto a4
	}
	lO = eb
	lP = az
	lQ = ec
	lR = ea
	lS = ab
a5:
	ed = lO
	ee = lP
	cF = lQ
	hd = lR
	cG = lS
a6:
	r6 = m.G1
	if r6 == 0 {
		goto a7
	}
	lV = ak
	lW = hd
	J = d7
	C = an
	K = ac
	gB = aj
a8:
	lX = lV
	cH = d9
	bS = cF
	bT = lW
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r8 = m.G1
	if r8 == 0 {
		goto ba
	}
	ej = lX
	bV = cH
	ek = bS
	el = bT
bb:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(h == 7) != 0 {
		goto bc
	}
	em = ej
bd:
	sf = m.G1
	if sf == 0 {
		goto be
	}
	bX = em
	ba = bV
	bb = ek
	bc = el
e:
	sj = m.G1
	if sj == 0 {
		goto bf
	}
	en = bX
bg:
	sl = m.G1
	if sl == 0 {
		goto bh
	}
	mb = bb
	mc = bc
	T = cG
bi:
	md = en
	me = ed
	bY = ee
	mf = ba
	U = mb
	Y = mc
	ar = aa
	cq = gB
	cr = ai
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sn = m.G1
	if sn == 0 {
		goto bk
	}
	bZ = md
	aC = me
	ad = mf
bl:
	sq = m.G1
	if sq == 0 {
		goto bm
	}
	cL = bZ
	eo = aC
	cM = bY
	dS = cq
	Z = cr
bn:
	ss = m.G1
	if ss == 0 {
		goto bo
	}
	eA = cL
	aF = eo
	hL = cM
	aG = ad
bp:
	sO = m.G1
	if sO == 0 {
		goto bq
	}
	cQ = eA
	cR = hL
	cS = ar
	gC = dS
br:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(h == 8) != 0 {
		goto bs
	}
bt:
	sR = m.G1
	if sR == 0 {
		V = cQ
		L = aF
		N = cR
		O = aG
		P = cS
		Q = gC
		R = Z
		goto b
	}
	mI = cQ
	cT = cR
	eB = cS
	gD = gC
bu:
	sS = m.G1
	if sS == 0 {
		goto bv
	}
	cU = mI
bw:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(h == 9) != 0 {
		goto bx
	}
by:
	sX = m.G1
	if sX == 0 {
		V = cU
		L = aF
		N = cT
		O = aG
		P = eB
		Q = gD
		R = Z
		goto b
	}
	hM = cU
	eC = aF
	eD = cT
	b2 = aG
	cV = eB
	bK = gD
s:
	sY = m.G1
	if sY == 0 {
		goto bz
	}
	eP = hM
	aJ = eC
	ij = eD
	aK = b2
bA:
	tl = m.G1
	if tl == 0 {
		goto bB
	}
	cZ = eP
	c0 = ij
	c1 = cV
	gE = bK
bC:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(h == 10) != 0 {
		goto bD
	}
bE:
	to = m.G1
	if to == 0 {
		V = cZ
		L = aJ
		N = c0
		O = aK
		P = c1
		Q = gE
		R = Z
		goto b
	}
	m3 = cZ
	c2 = c0
	eQ = c1
	gF = gE
bF:
	tp = m.G1
	if tp == 0 {
		goto bG
	}
	c3 = m3
bH:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(h == 11) != 0 {
		goto bI
	}
bJ:
	tu = m.G1
	if tu == 0 {
		V = c3
		L = aJ
		N = c2
		O = aK
		P = eQ
		Q = gF
		R = Z
		goto b
	}
	m4 = c3
	ik = aJ
	il = c2
	b5 = aK
	eR = eQ
	qz = gF
	qA = Z
bK:
	tv = m.G1
	if tv == 0 {
		goto bL
	}
	e3 = m4
	aN = ik
	iR = il
	aO = b5
	k7 = qz
	cs = qA
bM:
	tS = m.G1
	if tS == 0 {
		goto bN
	}
	c7 = e3
	c8 = iR
	c9 = eR
	gI = k7
bO:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(h == 12) != 0 {
		goto bP
	}
bQ:
	tV = m.G1
	if tV == 0 {
		V = c7
		L = aN
		N = c8
		O = aO
		P = c9
		Q = gI
		R = cs
		goto b
	}
	np = c7
	da = c8
	e4 = c9
	gJ = gI
bR:
	tW = m.G1
	if tW == 0 {
		goto bS
	}
	db = np
bT:
	tZ = m.G1
	if base.B2i32(tZ == 0)|base.B2i32(h == 13) != 0 {
		goto bU
	}
bV:
	t1 = m.G1
	if t1 == 0 {
		V = db
		L = aN
		N = da
		O = aO
		P = e4
		Q = gJ
		R = cs
		goto b
	}
	nq = db
	iS = aN
	iT = da
	dc = aO
	e5 = e4
	gK = gJ
	ct = cs
bW:
	t2 = m.G1
	if t2 != 0 {
		goto bX
	}
	e6 = base.B2i32(T == 0)
bY:
	t3 = m.G1
	if t3 == 0 {
		goto bZ
	}
	fi = e6
	aR = iS
	jp = iT
	aS = dc
b0:
	up = m.G1
	if up == 0 {
		goto b1
	}
	dg = fi
	dh = jp
	di = e5
	gL = gK
b2:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(h == 14) != 0 {
		goto b3
	}
b4:
	us = m.G1
	if us == 0 {
		V = dg
		L = aR
		N = dh
		O = aS
		P = di
		Q = gL
		R = ct
		goto b
	}
	nL = dg
	dj = dh
	fj = di
	gM = gL
b5:
	ut = m.G1
	if ut == 0 {
		goto b6
	}
	dk = nL
b7:
	uw = m.G1
	if base.B2i32(uw == 0)|base.B2i32(h == 15) != 0 {
		goto b8
	}
b9:
	uy = m.G1
	if uy == 0 {
		V = dk
		L = aR
		N = dj
		O = aS
		P = fj
		Q = gM
		R = ct
		goto b
	}
	nM = dk
	jq = aR
	jr = dj
	aT = aS
	dl = fj
	qD = gM
ca:
	uz = m.G1
	if uz == 0 {
		goto cb
	}
	dm = nM
	dn = jq
	do = jr
	gP = qD
	gQ = ct
cc:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(h == 16) != 0 {
		goto cd
	}
ce:
	uF = m.G1
	if uF == 0 {
		V = dm
		L = dn
		N = do
		O = aT
		P = dl
		Q = gP
		R = gQ
		goto b
	}
	nN = dm
	nO = dn
	nP = do
	ae = aT
	nQ = dl
	bL = gP
	bM = gQ
cf:
	uG = m.G1
	if uG == 0 {
		goto cg
	}
	fk = nN
	ca = nO
	cb = nP
	aU = nQ
ch:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(h == 17) != 0 {
		goto ci
	}
	dp = fk
cj:
	uM = m.G1
	if uM == 0 {
		goto ck
	}
	dq = dp
	dr = ca
	ds = cb
cl:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(h == 18) != 0 {
		goto cm
	}
cn:
	uR = m.G1
	if uR == 0 {
		V = dq
		L = dr
		N = ds
		O = ae
		P = aU
		Q = bL
		R = bM
		goto b
	}
	nS = dq
	js = dr
	nT = ds
co:
	uS = m.G1
	if uS == 0 {
		goto cp
	}
	fl = nS
	fm = js
	fn = nT
cq:
	uV = m.G1
	if base.B2i32(uV == 0)|base.B2i32(h == 19) != 0 {
		goto cr
	}
cs:
	V = fl
	L = fm
	N = fn
	O = ae
	P = aU
	Q = bL
	R = bM
b:
	uX = m.G1
	if uX == 0 {
		goto ct
	}
	nX = V
	nY = U
	nZ = Y
cu:
	n0 = nX
	fp = L
	fq = N
	n1 = O
	fr = nY
	jt = nZ
	fs = T
	af = P
	bN = Q
	bO = R
cv:
	uY = m.G1
	if uY == 0 {
		goto cw
	}
	ft = n0
	bt = n1
cx:
	u2 = m.G1
	if u2 == 0 {
		goto cy
	}
	fy = ft
	cc = fp
	fz = fq
	dt = fr
	cd = jt
	fA = fs
	fB = G
	fC = J
	fD = K
cz:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(h == 20) != 0 {
		goto cA
	}
cB:
	vd = m.G1
	if vd == 0 {
		goto cC
	}
	fI = d
	fJ = fy
	fK = cc
	fL = fz
	jA = bt
	jB = cd
	fM = fA
	fN = fB
	fO = fC
cD:
	vi = m.G1
	if base.B2i32(vi == 0)|base.B2i32(h == 21) != 0 {
		goto cE
	}
cF:
	xn = m.G1
	if xn == 0 {
		goto cG
	}
	oG = fI
cH:
	jN = oG
	bv = fJ
	bw = fK
	au = fL
	bx = jA
	ci = dt
	by = jB
	al = fM
	bz = fN
	cj = fO
	av = fD
t:
	xp = m.G1
	if xp != 0 {
		goto cI
	}
	ck = base.B2i32(e == 0)
cJ:
	xq = m.G1
	if xq == 0 {
		goto cK
	}
	fT = ck
	bA = ci
	ah = cj
cL:
	xu = m.G1
	if xu == 0 {
		goto cM
	}
	jT = fT
	jU = bv
	jV = bw
	jW = bx
	jX = by
cN:
	xx = m.G1
	if base.B2i32(xx == 0)|base.B2i32(h == 22) != 0 {
		goto cO
	}
	oN = bz
cP:
	jY = jT
	fU = jU
	fV = jV
	jZ = jW
	fW = jX
	am = oN
cQ:
	xA = m.G1
	if xA == 0 {
		goto cR
	}
	fX = jY
	aY = jZ
	bB = bA
cS:
	xB = m.G1
	if xB == 0 {
		goto cT
	}
	j6 = fX
	j7 = fU
	j8 = fV
	j9 = au
	ka = fW
cU:
	xF = m.G1
	if base.B2i32(xF == 0)|base.B2i32(h == 23) != 0 {
		goto cV
	}
	oR = bB
cW:
	oS = j6
	kb = j7
	kc = j8
	kd = j9
	ke = ka
	fY = oR
cX:
	xI = m.G1
	if xI == 0 {
		goto cY
	}
	fZ = oS
	f0 = av
cZ:
	xK = m.G1
	if xK == 0 {
		goto c0
	}
	f1 = e
	oU = kc
	oV = fY
c1:
	oW = fZ
	kf = kb
	f2 = oU
	kg = kd
	oX = aY
	dG = oV
	oY = ke
	kh = al
	dH = af
	f3 = C
c2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xL = m.G1
	if xL == 0 {
		goto c3
	}
	f4 = oW
	aZ = oX
	dI = oY
c4:
	xO = m.G1
	if xO == 0 {
		goto c5
	}
	dM = f4
	gf = kf
	dN = kg
	bH = dI
	kR = kh
c6:
	yb = m.G1
	if yb == 0 {
		goto c7
	}
	co = kR
	gg = f3
c8:
	yd = m.G1
	if yd == 0 {
		goto c9
	}
	kS = dH
	kT = gg
da:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(h == 24) != 0 {
		goto db
	}
	pu = co
dc:
	pv = bH
	pw = kS
	px = kT
	kU = pu
dd:
	yi = m.G1
	if yi == 0 {
		goto de
	}
	pB = pv
	pC = px
df:
	kV = pB
	kW = kU
	pD = pw
	pE = pC
dg:
	yk = m.G1
	if yk == 0 {
		goto dh
	}
	pK = gf
	pL = dN
	pM = aZ
	pN = pE
di:
	pO = dM
	kX = pK
	kY = pL
	kZ = pM
	k0 = kV
	k1 = kW
	k2 = pD
	k3 = pN
dj:
	yl = m.G1
	if yl == 0 {
		goto dk
	}
	pS = pO
	pT = f2
	pU = dG
dl:
	pV = pS
	pW = kX
	pX = f1
	pY = pT
	pZ = kY
	p0 = kZ
	p1 = pU
	p2 = k0
	p3 = k1
	p4 = k2
	p5 = k3
dm:
	ym = m.G1
	if ym == 0 {
		goto dn
	}
do:
	gj = pV
	gk = pW
	gl = pX
	gm = pY
	gn = pZ
	gp = p0
	gq = p1
	gr = p2
	gs = p3
	gt = am
	gu = ah
	gv = p4
	gw = p5
	gx = f0
k:
	yn = m.G1
	if yn == 0 {
		goto dp
	}
	p7 = gj
	p8 = gk
	p9 = gl
	qa = gm
	qb = gn
	qc = gp
	k4 = gq
	qd = gr
	qe = gs
	qf = gt
	qg = gu
	qh = gv
	qi = gw
	qj = gx
dq:
	yq = m.G1
	if base.B2i32(yq == 0)|base.B2i32(h == 25) != 0 {
		goto dr
	}
ds:
	yW = m.G1
	if yW == 0 {
		goto dt
	}
	gy = k4
j:
	yX = m.G1
	if yX != 0 {
		goto du
	}
	yY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = c - 1
	Fn2967(m, yY)
	a = m.M
	c = m.StepsLeft
	qq = 0
dv:
	cp = qq
d:
	yZ = m.G1
	if yZ == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 100
	qO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(D)))
	qQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	qR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	qS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	qT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	qU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	qV = *(*int32)(unsafe.Add(a, uint32(D)+28))
	qW = *(*int32)(unsafe.Add(a, uint32(D)+32))
	qX = *(*int32)(unsafe.Add(a, uint32(D)+36))
	qY = *(*int32)(unsafe.Add(a, uint32(D)+40))
	qZ = *(*int32)(unsafe.Add(a, uint32(D)+44))
	q0 = *(*int32)(unsafe.Add(a, uint32(D)+48))
	q1 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	q2 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	y9 = *(*int64)(unsafe.Add(a, uint32(D)+60))
	q3 = *(*int32)(unsafe.Add(a, uint32(D)+68))
	q4 = *(*int32)(unsafe.Add(a, uint32(D)+72))
	q5 = *(*int32)(unsafe.Add(a, uint32(D)+76))
	q6 = *(*int32)(unsafe.Add(a, uint32(D)+80))
	q7 = *(*int32)(unsafe.Add(a, uint32(D)+84))
	za = *(*int64)(unsafe.Add(a, uint32(D)+88))
	q8 = *(*int32)(unsafe.Add(a, uint32(D)+96))
	q9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = qP
	dV = q9
	ak = qQ
	e = qR
	la = qS
	lb = qT
	lc = qU
	ld = qV
	le = qW
	lf = qX
	gS = qY
	lg = qZ
	a2 = q0
	a3 = q1
	aa = q2
	an = q3
	lh = q4
	li = q5
	a4 = q6
	bP = q7
	lj = q8
	bI = y9
	ai = za
	goto aj
a:
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = z
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 + 4
	y5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(E)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+84)) = y
	*(*int64)(unsafe.Add(a, uint32(E)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+96)) = gT
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 + 100
	m.StepsLeft = c
	return 0
ak:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 4
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	h = rg
	goto al
am:
	ri = m.G0
	lk = ri - 272
	m.G0 = lk
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d+16))))
	ll = cu & 128
	if ll != 0 {
		goto dx
	}
	if cu&512 != 0 {
		dW = 18021520
		dX = 117
		goto l
	}
	if cu&64 != 0 {
		goto dy
	}
	lm = cu << 23 >> 31
	dW = lm & 18021568
	dX = lm & 115
l:
	rj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	rk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	rl = *(*int32)(unsafe.Add(a, uint32(d)))
	rm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	b = lk
	dY = rn
	W = rm
	X = dW
	S = rk
	H = dX
	ab = rj
	bQ = cu
	ao = rl
	gT = ll
	goto an
dx:
	dW = 18021544
	dX = 110
	goto l
dy:
	dW = 18021556
	dX = 101
	goto l
ao:
	if dY != 0 {
		lt = dY
		cz = gS
		cA = a2
		cB = a3
		cC = a4
		dR = bI
		goto ax
	}
	if X == 0 {
		goto dz
	}
	lo = base.B2i32(W == X)
	if W == X {
		I = X
		ay = lo
		ap = a2
		aq = a3
		ac = a4
		aj = bI
		goto c
	}
	dZ = X
	gU = lo
	goto ap
dz:
	rp = base.B2i32(W == 18021532)
	if W == 18021532 {
		goto dA
	}
	ln = W
dB:
	I = ln
	ay = rp
	ap = a2
	aq = a3
	ac = a4
	aj = bI
	goto c
dA:
	ln = 18021544
	goto dB
aq:
	m.StepsLeft = c - 1
	rr = Fn7893(m, d)
	a = m.M
	c = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		i = d
		j = ak
		k = e
		l = dZ
		n = W
		o = X
		p = S
		q = H
		r = gU
		s = ab
		t = a2
		u = a3
		v = aa
		w = an
		x = a4
		y = bP
		A = bI
		B = ai
		z = 0
		goto a
	}
	d0 = rr
	goto ar
as:
	ru = base.B2i32(d0 == 0)
	if d0 == 0 {
		I = dZ
		ay = ru
		ap = a2
		aq = a3
		ac = a4
		aj = bI
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	rv = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rv
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(lq+9))))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ry = *(*int32)(unsafe.Add(a, uint32(d+20)))
	lr = *(*int32)(unsafe.Add(a, uint32(d)))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qr
	d1 = lr + 276
	cv = rx
	cw = ry
	cx = lr + 4
	cy = b - -64
	gz = qr
	goto at
au:
	m.StepsLeft = c - 1
	Fn7581(m, cx, d1, cw, cv, H, cy)
	a = m.M
	c = m.StepsLeft
	ls = 1
	rA = m.G1
	if rA == ls {
		i = d
		j = ak
		k = e
		l = d1
		n = W
		o = X
		p = S
		q = H
		r = cv
		s = ab
		t = cw
		u = cx
		v = aa
		w = an
		x = cy
		y = bP
		A = gz
		B = ai
		z = ls
		goto a
	}
	goto av
aw:
	I = W
	ay = cv
	ap = cw
	aq = cx
	ac = cy
	aj = gz
	goto c
ay:
	if H != 110 {
		goto dC
	}
	lu = base.B2i32(W != X)
	if lu == 0 {
		goto dD
	}
	gV = lu
	goto az
dC:
	I = W
	ay = cz
	ap = cA
	aq = cB
	ac = cC
	aj = dR
	goto c
dD:
	I = W
	ay = cz
	ap = cA
	aq = cB
	ac = cC
	aj = dR
	goto c
aA:
	m.StepsLeft = c - 1
	rE = Fn7893(m, d)
	a = m.M
	c = m.StepsLeft
	rF = m.G1
	if rF == 1 {
		i = d
		j = ak
		k = e
		l = gV
		n = W
		o = X
		p = S
		q = H
		r = cz
		s = ab
		t = cA
		u = cB
		v = aa
		w = an
		x = cC
		y = bP
		A = dR
		B = ai
		z = 2
		goto a
	}
	gW = rE
	goto aB
aC:
	lv = W
	goto aD
aE:
	lw = gW
	goto aF
aG:
	d2 = W
	goto aH
aI:
	if d2 != 0 {
		gY = d2
		goto p
	}
	lx = base.B2i32(I == X)
	if I == X {
		gY = lx
		goto p
	}
	gX = lx
	goto aJ
aK:
	m.StepsLeft = c - 1
	Fn7894(m, d, 252)
	a = m.M
	c = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		i = d
		j = ak
		k = e
		l = I
		n = gX
		o = X
		p = S
		q = H
		r = ay
		s = ab
		t = ap
		u = aq
		v = aa
		w = an
		x = ac
		y = bP
		A = aj
		B = ai
		z = 3
		goto a
	}
	goto aL
aM:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gA
	cD = S + ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	a5 = S
dE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cD) <= uint32(a5) {
		goto h
	}
	lz = a5 + 1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gZ != 92 {
		goto dF
	}
	if lz == cD {
		goto h
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(a5+1))))
	switch lA - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 32, 64, 69, 72:
		goto h
	default:
		lB = a5 + 2
		lC = lA
	}
dG:
	if 0 <= base.I32_extend8_s(lC) {
		a5 = lB
		goto dE
	}
h:
	az = cD
	bR = bQ & 8
	g0 = base.B2i32(uint32(a5) < uint32(cD))
	g = b + 200
	goto aN
dF:
	if gZ == 35 {
		goto h
	}
	lB = lz
	lC = gZ
	goto dG
aO:
	if g0 != 0 {
		d3 = b + 180
		d4 = b + 176
		cE = base.B2i32(bR != 0)
		goto aP
	}
	a7 = I
	d5 = base.B2i32(H != 0)
	g9 = ap
	d6 = aq
	goto q
aQ:
	lD = 0
	m.StepsLeft = c - 1
	rP = Fn7896(m, d3, d4, cE, lD, lD)
	a = m.M
	c = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		i = d
		j = ak
		k = e
		l = I
		n = az
		o = bR
		p = S
		q = H
		r = d3
		s = ab
		t = d4
		u = cE
		v = aa
		w = an
		x = ac
		y = g
		A = aj
		B = ai
		z = 4
		goto a
	}
	g1 = rP
	goto aR
aS:
	if g1 == 0 {
		gy = S
		goto j
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	rS = base.B2i32(lE != 1)
	if lE != 1 {
		a6 = g2
		goto u
	}
	if g2 != 0 {
		a6 = g2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	a6 = I
u:
	if a6 == 0 {
		goto dH
	}
	g3 = base.B2i32(a6 != 18021544)
	lF = base.B2i32(H == 110)
	if H == 110 {
		goto dI
	}
	g4 = base.B2i32(I != a6) & base.B2i32(H != 0)
dJ:
	lG = base.B2i32(g4 != 1)
	if g4 != 1 {
		hb = lG
		f = a6
		hc = g3
		d7 = lF
		goto r
	}
	g5 = lG
	g6 = a6
	g7 = g3
	g8 = lF
	goto aT
dH:
	a7 = I
	d5 = base.B2i32(H != 0)
	g9 = rS
	d6 = cE
	goto q
dI:
	g4 = g3
	goto dJ
aU:
	m.StepsLeft = c - 1
	Fn7894(m, d, 249)
	a = m.M
	c = m.StepsLeft
	rU = m.G1
	if rU == 1 {
		i = d
		j = ak
		k = e
		l = g5
		n = az
		o = bR
		p = S
		q = H
		r = g6
		s = ab
		t = g7
		u = g8
		v = aa
		w = an
		x = ac
		y = g
		A = aj
		B = ai
		z = 5
		goto a
	}
	goto aV
aW:
	ha = base.B2i32(H == 110)
	if d5 == ha {
		goto dK
	}
	rX = base.B2i32(a7 == 0)
	if a7 == 0 {
		gy = S
		goto j
	}
	lH = rX
	lI = a7
	lJ = ha
	goto aX
dK:
	hb = a7
	f = 18021532
	hc = ha
	d7 = d6
	goto r
aY:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	d8 = base.B2i32(rZ != 1)
	d9 = int32(uint32(bR) >> 3)
	ea = 0
	G = b + 116
	goto aZ
a0:
	if d8 != 0 {
		ed = d8
		ee = az
		cF = S
		hd = ea
		cG = ab
		goto a6
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	eb = az - lK
	ec = lK
	goto a1
a2:
	m.StepsLeft = c - 1
	Fn7543(m, g, ec, eb)
	a = m.M
	c = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		i = d
		j = ak
		k = e
		l = eb
		n = az
		o = d9
		p = ec
		q = ea
		r = f
		s = ab
		t = G
		u = d7
		v = aa
		w = an
		x = ac
		y = g
		A = aj
		B = ai
		z = 6
		goto a
	}
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = az
	r4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	lL = b + 220
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if lM != 0 {
		goto dL
	}
	lN = 0
dM:
	r5 = *(*int32)(unsafe.Add(a, uint32(g)))
	lO = lL
	lP = lM
	lQ = r4
	lR = lN
	lS = r5
	goto a5
dL:
	lN = lL
	goto dM
a7:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = bJ
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+134)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(b)+142)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+150)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+158)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+166)) = bJ
	r7 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+174)) = uint16(r7)
	lT = cF + cG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(base.B2i32(f != 18021520))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	lU = d + 20
	qs = *(*int64)(unsafe.Add(a, uint32(lU)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qs
	lV = lU
	lW = lT
	J = b + 124
	C = b + 120
	K = b + 128
	gB = qs
	goto a8
ba:
	if cH&1 == 0 {
		bU = cH
		aA = bS
		aB = bT
		goto f
	}
	if uint32(bT) <= uint32(bS) {
		bU = cH
		aA = bS
		aB = bT
		goto f
	}
	a8 = bS
	cI = bT
dN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = r9 - 9
	if 26 < uint32(a9) {
		bU = a9
		aA = a8
		aB = cI
		goto f
	}
	if int32(1)<<(uint(a9)%32)&8388635 != 0 {
		l7 = a8
		eh = cI
		goto v
	}
	if a9 != 26 {
		bU = a9
		aA = a8
		aB = cI
		goto f
	}
	lY = 10
	lZ = cI - a8
	ef = a8
	cJ = lZ
dO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cJ) < 8 {
		goto dP
	}
	l4 = 8
	zb = *(*int64)(unsafe.Add(a, uint32(ef)))
	qt = zb ^ base.I64_extend_i32_u(lY)*72340172838076673
	qu = -9187201950435737472
	if (72340172838076672-qt|qt)&qu == qu {
		ef = ef + l4
		cJ = cJ - l4
		goto dO
	}
dQ:
	he = 0
dR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l5 = he + ef
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if sa == lY {
		eg = l5
		goto dS
	}
	l6 = he + 1
	if cJ != l6 {
		he = l6
		goto dR
	}
dT:
	eg = 0
dS:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eg != 0 {
		l7 = eg
		eh = hf
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	bX = lZ
	ba = a9
	bb = eg
	bc = hf
	goto e
f:
	sb = base.B2i32(uint32(aB) <= uint32(aA))
	if uint32(aB) <= uint32(aA) {
		bX = sb
		ba = bU
		bb = aA
		bc = aB
		goto e
	}
	ej = b + 72
	bV = bU
	ek = aA
	el = aB
	goto bb
dU:
	bU = a9
	aA = ei
	aB = eh
	goto f
v:
	ei = l7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	if uint32(ei) < uint32(eh) {
		a8 = ei
		cI = eh
		goto dN
	}
	goto dU
dP:
	if cJ == 0 {
		goto dT
	}
	goto dQ
bc:
	m.StepsLeft = c - 1
	sd = Fn7897(m, ej, 0)
	a = m.M
	c = m.StepsLeft
	se = m.G1
	if se == 1 {
		i = d
		j = ej
		k = e
		l = ed
		n = ee
		o = bV
		p = ek
		q = el
		r = f
		s = cG
		t = G
		u = J
		v = aa
		w = C
		x = K
		y = g
		A = gB
		B = ai
		z = 7
		goto a
	}
	em = sd
	goto bd
be:
	sg = base.B2i32(em == 0)
	if em == 0 {
		bX = sg
		ba = bV
		bb = ek
		bc = el
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sh = base.B2i32(uint32(cK) <= uint32(bW))
	if uint32(cK) <= uint32(bW) {
		bX = sh
		ba = bV
		bb = bW
		bc = cK
		goto e
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	l9 = base.B2i32(l8 != 124)
	if l8 != 124 {
		bX = l9
		ba = bV
		bb = bW
		bc = cK
		goto e
	}
	ma = bW + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ma
	si = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	lX = l9
	cH = si
	bS = ma
	bT = cK
	goto a9
bf:
	sk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	en = base.B2i32(sk == 0)
	goto bg
bh:
	if en != 0 {
		n0 = en
		fp = ed
		fq = ee
		n1 = ba
		fr = bb
		jt = bc
		fs = cG
		af = aa
		bN = gB
		bO = ai
		goto cv
	}
	sm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mb = 8
	mc = 0
	T = sm
	goto bi
bk:
	so = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mg = U + so
	mh = mg - 8
	sp = *(*int32)(unsafe.Add(a, uint32(mh)))
	bZ = mh
	aC = sp
	ad = mg
	goto bl
bm:
	switch aC {
	case 0, 1:
	case 2:
		m4 = bZ
		ik = aC
		il = bY
		b5 = ad
		eR = ar
		qz = cq
		qA = cr
		goto bK
	case 3:
		nq = bZ
		iS = aC
		iT = bY
		dc = ad
		e5 = ar
		gK = cq
		ct = cr
		goto bW
	case 4:
		nN = bZ
		nO = aC
		nP = bY
		ae = ad
		nQ = ar
		bL = cq
		bM = cr
		goto cf
	default:
		V = bZ
		L = aC
		N = bY
		O = ad
		P = ar
		Q = cq
		R = cr
		goto b
	}
	qv = *(*int64)(unsafe.Add(a, uint32(ad+8)))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	qw = base.I64_extend_i32_u(mi)
	mj = 0
	mk = base.B2i32(aC != 1)
	if mk == mj {
		goto dV
	}
	mm = mk
	mn = mj
dW:
	cL = base.B2i32(T == 0)
	eo = mm
	cM = mn
	dS = qv
	Z = qw
	goto bn
dV:
	ml = base.B2i32(qw < qv)
	sr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mm = ml
	mn = ml & base.B2i32(uint32(sr) < uint32(mi))
	goto dW
bo:
	if cL != 0 {
		hM = cL
		eC = eo
		eD = cM
		b2 = ad
		cV = ar
		bK = dS
		goto s
	}
	if cM != 0 {
		hM = cL
		eC = eo
		eD = cM
		b2 = ad
		cV = ar
		bK = dS
		goto s
	}
	st = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	hg = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if hg == 0 {
		goto dX
	}
	sv = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bd = st - sv
	hh = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if hh == 0 {
		aD = bd
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = 0
	hk = *(*int32)(unsafe.Add(a, uint32(hh+4)))
	if hk == hj {
		eq = hj
		cN = bd
		goto x
	}
	ep = hj
	hl = hk
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mo = 1
	hm = int32(uint32(hl-ep)>>(uint(mo)%32)) + ep
	hn = *(*int32)(unsafe.Add(a, uint32(hi+hm<<3)))
	sw = base.B2i32(uint32(bd) < uint32(hn))
	if uint32(bd) < uint32(hn) {
		goto dZ
	}
	b0 = hm + mo
d0:
	if uint32(bd) < uint32(hn) {
		goto d1
	}
	ho = hl
d2:
	if uint32(b0) < uint32(ho) {
		ep = b0
		hl = ho
		goto dY
	}
	if b0 == 0 {
		goto d3
	}
	mp = hi + b0<<3
	sx = *(*int32)(unsafe.Add(a, uint32(mp-8)))
	sy = *(*int32)(unsafe.Add(a, uint32(mp-4)))
	eq = b0
	cN = bd - sx + sy
x:
	if uint32(hk) <= uint32(eq) {
		aD = cN
		goto w
	}
	mq = *(*int32)(unsafe.Add(a, uint32(hi+eq<<3+4)))
	if uint32(cN) < uint32(mq) {
		goto d4
	}
	mr = mq
d5:
	aD = mr
w:
	sz = *(*int32)(unsafe.Add(a, uint32(b+100)))
	cO = *(*int32)(unsafe.Add(a, uint32(hg)))
	hp = *(*int32)(unsafe.Add(a, uint32(hg+4)))
	if hp == 0 {
		goto y
	}
	er = 0
	hq = hp
d6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ms = 1
	hr = int32(uint32(hq-er)>>(uint(ms)%32)) + er
	hs = *(*int32)(unsafe.Add(a, uint32(cO+hr<<3)))
	sA = base.B2i32(uint32(aD) < uint32(hs))
	if uint32(aD) < uint32(hs) {
		goto d7
	}
	aE = hr + ms
d8:
	if uint32(aD) < uint32(hs) {
		goto d9
	}
	ht = hq
ea:
	if uint32(aE) < uint32(ht) {
		er = aE
		hq = ht
		goto d6
	}
	if aE == 0 {
		es = aE
		goto eb
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cO+aE<<3-8)))
	if mt != aD {
		hu = aE
		mu = mt
		goto ec
	}
	es = aE - 1
eb:
	if es == 0 {
		goto y
	}
	sB = *(*int32)(unsafe.Add(a, uint32(cO+es<<3-8)))
	hu = es
	mu = sB
ec:
	sC = *(*int32)(unsafe.Add(a, uint32(cO+hu<<3-4)))
	hv = hu
	et = sC + (aD - mu)
ed:
	if uint32(hp) <= uint32(hv) {
		eu = et
		goto z
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cO+hv<<3+4)))
	if uint32(et) < uint32(mv) {
		goto ee
	}
	mw = mv
ef:
	eu = mw
z:
	sD = *(*int32)(unsafe.Add(a, uint32(ad)))
	hw = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if hw == 0 {
		goto eg
	}
	sG = *(*int32)(unsafe.Add(a, uint32(b+80)))
	be = sD - sG
	hx = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if hx == 0 {
		bf = be
		goto A
	}
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = 0
	hA = *(*int32)(unsafe.Add(a, uint32(hx+4)))
	if hA == hz {
		ew = hz
		cP = be
		goto B
	}
	ev = hz
	hB = hA
eh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mx = 1
	hC = int32(uint32(hB-ev)>>(uint(mx)%32)) + ev
	hD = *(*int32)(unsafe.Add(a, uint32(hy+hC<<3)))
	sH = base.B2i32(uint32(be) < uint32(hD))
	if uint32(be) < uint32(hD) {
		goto ei
	}
	b1 = hC + mx
ej:
	if uint32(be) < uint32(hD) {
		goto ek
	}
	hE = hB
el:
	if uint32(b1) < uint32(hE) {
		ev = b1
		hB = hE
		goto eh
	}
	if b1 == 0 {
		goto em
	}
	my = hy + b1<<3
	sI = *(*int32)(unsafe.Add(a, uint32(my-8)))
	sJ = *(*int32)(unsafe.Add(a, uint32(my-4)))
	ew = b1
	cP = be - sI + sJ
B:
	if uint32(hA) <= uint32(ew) {
		bf = cP
		goto A
	}
	mz = *(*int32)(unsafe.Add(a, uint32(hy+ew<<3+4)))
	if uint32(cP) < uint32(mz) {
		goto en
	}
	mA = mz
eo:
	bf = mA
A:
	sK = *(*int32)(unsafe.Add(a, uint32(b+100)))
	ex = *(*int32)(unsafe.Add(a, uint32(hw)))
	hF = *(*int32)(unsafe.Add(a, uint32(hw+4)))
	if hF == 0 {
		goto C
	}
	ey = 0
	hG = hF
ep:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mB = 1
	hH = int32(uint32(hG-ey)>>(uint(mB)%32)) + ey
	hI = *(*int32)(unsafe.Add(a, uint32(ex+hH<<3)))
	sL = base.B2i32(uint32(bf) < uint32(hI))
	if uint32(bf) < uint32(hI) {
		goto eq
	}
	bg = hH + mB
er:
	if uint32(bf) < uint32(hI) {
		goto es
	}
	hJ = hG
et:
	if uint32(bg) < uint32(hJ) {
		ey = bg
		hG = hJ
		goto ep
	}
	if bg == 0 {
		goto C
	}
	sM = *(*int32)(unsafe.Add(a, uint32(ex+bg<<3-8)))
	sN = *(*int32)(unsafe.Add(a, uint32(ex+bg<<3-4)))
	hK = bg
	ez = sN + (bf - sM)
eu:
	if uint32(hF) <= uint32(hK) {
		mE = ez
		goto ev
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ex+hK<<3+4)))
	if uint32(ez) < uint32(mC) {
		goto ew
	}
	mD = mC
ex:
	mE = mD
ev:
	mF = mE
ey:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+134)))
	eA = base.B2i32(mG != 8)
	aF = eu
	hL = mG
	aG = mF - eu
	goto bp
dX:
	su = *(*int32)(unsafe.Add(a, uint32(b+104)))
	eu = su
	goto z
dZ:
	b0 = ep
	goto d0
d1:
	ho = hm
	goto d2
d3:
	eq = 0
	cN = bd
	goto x
d4:
	mr = cN
	goto d5
y:
	hv = 0
	et = aD + sz
	goto ed
d7:
	aE = er
	goto d8
d9:
	ht = hr
	goto ea
ee:
	mw = et
	goto ef
eg:
	sE = *(*int32)(unsafe.Add(a, uint32(b+104)))
	sF = *(*int32)(unsafe.Add(a, uint32(b+108)))
	mF = sF + sE
	goto ey
ei:
	b1 = ev
	goto ej
ek:
	hE = hC
	goto el
em:
	ew = 0
	cP = be
	goto B
en:
	mA = cP
	goto eo
C:
	hK = 0
	ez = bf + sK
	goto eu
eq:
	bg = ey
	goto er
es:
	hJ = hH
	goto et
ew:
	mD = ez
	goto ex
bq:
	if eA != 0 {
		mI = eA
		cT = hL
		eB = ar
		gD = dS
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16936903
	qx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qx
	mH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cQ = mH + 4
	cR = mH + 276
	cS = b + 40
	gC = qx
	goto br
bs:
	m.StepsLeft = c - 1
	Fn7582(m, cQ, cR, aF, aG, 253, cS)
	a = m.M
	c = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		i = d
		j = cQ
		k = e
		l = aF
		n = cR
		o = aG
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = cS
		w = C
		x = K
		y = g
		A = gC
		B = Z
		z = 8
		goto a
	}
	goto bt
bv:
	sT = cT + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(sT)
	sU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = sU
	goto bw
bx:
	m.StepsLeft = c - 1
	Fn7899(m, cU, aF, aG, 16936903, 48)
	a = m.M
	c = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		i = d
		j = cU
		k = e
		l = aF
		n = cT
		o = aG
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = eB
		w = C
		x = K
		y = g
		A = gD
		B = Z
		z = 9
		goto a
	}
	goto by
bz:
	sZ = base.B2i32(bK <= Z)
	if bK <= Z {
		V = sZ
		L = eC
		N = eD
		O = b2
		P = cV
		Q = bK
		R = Z
		goto b
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b2-4)))
	hN = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if hN == 0 {
		goto ez
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bh = s0 - s2
	hO = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if hO == 0 {
		aH = bh
		goto D
	}
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, uint32(hO+4)))
	if hR == hQ {
		eF = hQ
		cW = bh
		goto E
	}
	eE = hQ
	hS = hR
eA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mJ = 1
	hT = int32(uint32(hS-eE)>>(uint(mJ)%32)) + eE
	hU = *(*int32)(unsafe.Add(a, uint32(hP+hT<<3)))
	s3 = base.B2i32(uint32(bh) < uint32(hU))
	if uint32(bh) < uint32(hU) {
		goto eB
	}
	b3 = hT + mJ
eC:
	if uint32(bh) < uint32(hU) {
		goto eD
	}
	hV = hS
eE:
	if uint32(b3) < uint32(hV) {
		eE = b3
		hS = hV
		goto eA
	}
	if b3 == 0 {
		goto eF
	}
	mK = hP + b3<<3
	s4 = *(*int32)(unsafe.Add(a, uint32(mK-8)))
	s5 = *(*int32)(unsafe.Add(a, uint32(mK-4)))
	eF = b3
	cW = bh - s4 + s5
E:
	if uint32(hR) <= uint32(eF) {
		aH = cW
		goto D
	}
	mL = *(*int32)(unsafe.Add(a, uint32(hP+eF<<3+4)))
	if uint32(cW) < uint32(mL) {
		goto eG
	}
	mM = mL
eH:
	aH = mM
D:
	s6 = *(*int32)(unsafe.Add(a, uint32(b+100)))
	cX = *(*int32)(unsafe.Add(a, uint32(hN)))
	hW = *(*int32)(unsafe.Add(a, uint32(hN+4)))
	if hW == 0 {
		goto F
	}
	eG = 0
	hX = hW
eI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mN = 1
	hY = int32(uint32(hX-eG)>>(uint(mN)%32)) + eG
	hZ = *(*int32)(unsafe.Add(a, uint32(cX+hY<<3)))
	s7 = base.B2i32(uint32(aH) < uint32(hZ))
	if uint32(aH) < uint32(hZ) {
		goto eJ
	}
	aI = hY + mN
eK:
	if uint32(aH) < uint32(hZ) {
		goto eL
	}
	h0 = hX
eM:
	if uint32(aI) < uint32(h0) {
		eG = aI
		hX = h0
		goto eI
	}
	if aI == 0 {
		eH = aI
		goto eN
	}
	mO = *(*int32)(unsafe.Add(a, uint32(cX+aI<<3-8)))
	if mO != aH {
		h1 = aI
		mP = mO
		goto eO
	}
	eH = aI - 1
eN:
	if eH == 0 {
		goto F
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(cX+eH<<3-8)))
	h1 = eH
	mP = s8
eO:
	s9 = *(*int32)(unsafe.Add(a, uint32(cX+h1<<3-4)))
	h2 = h1
	eI = s9 + (aH - mP)
eP:
	if uint32(hW) <= uint32(h2) {
		eJ = eI
		goto G
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(cX+h2<<3+4)))
	if uint32(eI) < uint32(mQ) {
		goto eQ
	}
	mR = mQ
eR:
	eJ = mR
G:
	ta = *(*int32)(unsafe.Add(a, uint32(b2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if h3 == 0 {
		goto eS
	}
	td = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bi = ta - td
	h4 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if h4 == 0 {
		bj = bi
		goto H
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(h4+4)))
	if h7 == h6 {
		eL = h6
		cY = bi
		goto I
	}
	eK = h6
	h8 = h7
eT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mS = 1
	h9 = int32(uint32(h8-eK)>>(uint(mS)%32)) + eK
	ia = *(*int32)(unsafe.Add(a, uint32(h5+h9<<3)))
	te = base.B2i32(uint32(bi) < uint32(ia))
	if uint32(bi) < uint32(ia) {
		goto eU
	}
	b4 = h9 + mS
eV:
	if uint32(bi) < uint32(ia) {
		goto eW
	}
	ib = h8
eX:
	if uint32(b4) < uint32(ib) {
		eK = b4
		h8 = ib
		goto eT
	}
	if b4 == 0 {
		goto eY
	}
	mT = h5 + b4<<3
	tf = *(*int32)(unsafe.Add(a, uint32(mT-8)))
	tg = *(*int32)(unsafe.Add(a, uint32(mT-4)))
	eL = b4
	cY = bi - tf + tg
I:
	if uint32(h7) <= uint32(eL) {
		bj = cY
		goto H
	}
	mU = *(*int32)(unsafe.Add(a, uint32(h5+eL<<3+4)))
	if uint32(cY) < uint32(mU) {
		goto eZ
	}
	mV = mU
e0:
	bj = mV
H:
	th = *(*int32)(unsafe.Add(a, uint32(b+100)))
	eM = *(*int32)(unsafe.Add(a, uint32(h3)))
	ic = *(*int32)(unsafe.Add(a, uint32(h3+4)))
	if ic == 0 {
		goto J
	}
	eN = 0
	id = ic
e1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mW = 1
	ie = int32(uint32(id-eN)>>(uint(mW)%32)) + eN
	ig = *(*int32)(unsafe.Add(a, uint32(eM+ie<<3)))
	ti = base.B2i32(uint32(bj) < uint32(ig))
	if uint32(bj) < uint32(ig) {
		goto e2
	}
	bk = ie + mW
e3:
	if uint32(bj) < uint32(ig) {
		goto e4
	}
	ih = id
e5:
	if uint32(bk) < uint32(ih) {
		eN = bk
		id = ih
		goto e1
	}
	if bk == 0 {
		goto J
	}
	tj = *(*int32)(unsafe.Add(a, uint32(eM+bk<<3-8)))
	tk = *(*int32)(unsafe.Add(a, uint32(eM+bk<<3-4)))
	ii = bk
	eO = tk + (bj - tj)
e6:
	if uint32(ic) <= uint32(ii) {
		mZ = eO
		goto e7
	}
	mX = *(*int32)(unsafe.Add(a, uint32(eM+ii<<3+4)))
	if uint32(eO) < uint32(mX) {
		goto e8
	}
	mY = mX
e9:
	mZ = mY
e7:
	m0 = mZ
fa:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+134)))
	eP = base.B2i32(m1 != 8)
	aJ = eJ
	ij = m1
	aK = m0 - eJ
	goto bA
ez:
	s1 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	eJ = s1
	goto G
eB:
	b3 = eE
	goto eC
eD:
	hV = hT
	goto eE
eF:
	eF = 0
	cW = bh
	goto E
eG:
	mM = cW
	goto eH
F:
	h2 = 0
	eI = aH + s6
	goto eP
eJ:
	aI = eG
	goto eK
eL:
	h0 = hY
	goto eM
eQ:
	mR = eI
	goto eR
eS:
	tb = *(*int32)(unsafe.Add(a, uint32(b+104)))
	tc = *(*int32)(unsafe.Add(a, uint32(b+108)))
	m0 = tc + tb
	goto fa
eU:
	b4 = eK
	goto eV
eW:
	ib = h9
	goto eX
eY:
	eL = 0
	cY = bi
	goto I
eZ:
	mV = cY
	goto e0
J:
	ii = 0
	eO = bj + th
	goto e6
e2:
	bk = eN
	goto e3
e4:
	ih = ie
	goto e5
e8:
	mY = eO
	goto e9
bB:
	if eP != 0 {
		m3 = eP
		c2 = ij
		eQ = cV
		gF = bK
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16860044
	qy = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qy
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cZ = m2 + 4
	c0 = m2 + 276
	c1 = b + 32
	gE = qy
	goto bC
bD:
	m.StepsLeft = c - 1
	Fn7582(m, cZ, c0, aJ, aK, 253, c1)
	a = m.M
	c = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		i = d
		j = cZ
		k = e
		l = aJ
		n = c0
		o = aK
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = c1
		w = C
		x = K
		y = g
		A = gE
		B = Z
		z = 10
		goto a
	}
	goto bE
bG:
	tq = c2 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(tq)
	tr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c3 = tr
	goto bH
bI:
	m.StepsLeft = c - 1
	Fn7899(m, c3, aJ, aK, 16860044, 27)
	a = m.M
	c = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		i = d
		j = c3
		k = e
		l = aJ
		n = c2
		o = aK
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = eQ
		w = C
		x = K
		y = g
		A = gF
		B = Z
		z = 11
		goto a
	}
	goto bJ
bL:
	gG = *(*int64)(unsafe.Add(a, uint32(b5+8)))
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	tw = base.B2i32(gG <= gH)
	if gG <= gH {
		V = tw
		L = ik
		N = il
		O = b5
		P = eR
		Q = gG
		R = gH
		goto b
	}
	tx = *(*int32)(unsafe.Add(a, uint32(b5-4)))
	im = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if im == 0 {
		goto fb
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bl = tx - tz
	in = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if in == 0 {
		aL = bl
		goto K
	}
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = 0
	iq = *(*int32)(unsafe.Add(a, uint32(in+4)))
	if iq == ip {
		eT = ip
		c4 = bl
		goto L
	}
	eS = ip
	ir = iq
fc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m5 = 1
	is = int32(uint32(ir-eS)>>(uint(m5)%32)) + eS
	it = *(*int32)(unsafe.Add(a, uint32(io+is<<3)))
	tA = base.B2i32(uint32(bl) < uint32(it))
	if uint32(bl) < uint32(it) {
		goto fd
	}
	b6 = is + m5
fe:
	if uint32(bl) < uint32(it) {
		goto ff
	}
	iu = ir
fg:
	if uint32(b6) < uint32(iu) {
		eS = b6
		ir = iu
		goto fc
	}
	if b6 == 0 {
		goto fh
	}
	m6 = io + b6<<3
	tB = *(*int32)(unsafe.Add(a, uint32(m6-8)))
	tC = *(*int32)(unsafe.Add(a, uint32(m6-4)))
	eT = b6
	c4 = bl - tB + tC
L:
	if uint32(iq) <= uint32(eT) {
		aL = c4
		goto K
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(io+eT<<3+4)))
	if uint32(c4) < uint32(m7) {
		goto fi
	}
	m8 = m7
fj:
	aL = m8
K:
	tD = *(*int32)(unsafe.Add(a, uint32(b+100)))
	c5 = *(*int32)(unsafe.Add(a, uint32(im)))
	iv = *(*int32)(unsafe.Add(a, uint32(im+4)))
	if iv == 0 {
		goto M
	}
	eU = 0
	iw = iv
fk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m9 = 1
	ix = int32(uint32(iw-eU)>>(uint(m9)%32)) + eU
	iy = *(*int32)(unsafe.Add(a, uint32(c5+ix<<3)))
	tE = base.B2i32(uint32(aL) < uint32(iy))
	if uint32(aL) < uint32(iy) {
		goto fl
	}
	aM = ix + m9
fm:
	if uint32(aL) < uint32(iy) {
		goto fn
	}
	iz = iw
fo:
	if uint32(aM) < uint32(iz) {
		eU = aM
		iw = iz
		goto fk
	}
	if aM == 0 {
		eV = aM
		goto fp
	}
	na = *(*int32)(unsafe.Add(a, uint32(c5+aM<<3-8)))
	if na != aL {
		iA = aM
		nb = na
		goto fq
	}
	eV = aM - 1
fp:
	if eV == 0 {
		goto M
	}
	tF = *(*int32)(unsafe.Add(a, uint32(c5+eV<<3-8)))
	iA = eV
	nb = tF
fq:
	tG = *(*int32)(unsafe.Add(a, uint32(c5+iA<<3-4)))
	iB = iA
	eW = tG + (aL - nb)
fr:
	if uint32(iv) <= uint32(iB) {
		eX = eW
		goto N
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c5+iB<<3+4)))
	if uint32(eW) < uint32(nc) {
		goto fs
	}
	nd = nc
ft:
	eX = nd
N:
	tH = *(*int32)(unsafe.Add(a, uint32(b5)))
	iC = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if iC == 0 {
		goto fu
	}
	tK = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bm = tH - tK
	iD = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if iD == 0 {
		bn = bm
		goto O
	}
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = 0
	iG = *(*int32)(unsafe.Add(a, uint32(iD+4)))
	if iG == iF {
		eZ = iF
		c6 = bm
		goto P
	}
	eY = iF
	iH = iG
fv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ne = 1
	iI = int32(uint32(iH-eY)>>(uint(ne)%32)) + eY
	iJ = *(*int32)(unsafe.Add(a, uint32(iE+iI<<3)))
	tL = base.B2i32(uint32(bm) < uint32(iJ))
	if uint32(bm) < uint32(iJ) {
		goto fw
	}
	b7 = iI + ne
fx:
	if uint32(bm) < uint32(iJ) {
		goto fy
	}
	iK = iH
fz:
	if uint32(b7) < uint32(iK) {
		eY = b7
		iH = iK
		goto fv
	}
	if b7 == 0 {
		goto fA
	}
	nf = iE + b7<<3
	tM = *(*int32)(unsafe.Add(a, uint32(nf-8)))
	tN = *(*int32)(unsafe.Add(a, uint32(nf-4)))
	eZ = b7
	c6 = bm - tM + tN
P:
	if uint32(iG) <= uint32(eZ) {
		bn = c6
		goto O
	}
	ng = *(*int32)(unsafe.Add(a, uint32(iE+eZ<<3+4)))
	if uint32(c6) < uint32(ng) {
		goto fB
	}
	nh = ng
fC:
	bn = nh
O:
	tO = *(*int32)(unsafe.Add(a, uint32(b+100)))
	e0 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iL = *(*int32)(unsafe.Add(a, uint32(iC+4)))
	if iL == 0 {
		goto Q
	}
	e1 = 0
	iM = iL
fD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ni = 1
	iN = int32(uint32(iM-e1)>>(uint(ni)%32)) + e1
	iO = *(*int32)(unsafe.Add(a, uint32(e0+iN<<3)))
	tP = base.B2i32(uint32(bn) < uint32(iO))
	if uint32(bn) < uint32(iO) {
		goto fE
	}
	bo = iN + ni
fF:
	if uint32(bn) < uint32(iO) {
		goto fG
	}
	iP = iM
fH:
	if uint32(bo) < uint32(iP) {
		e1 = bo
		iM = iP
		goto fD
	}
	if bo == 0 {
		goto Q
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(e0+bo<<3-8)))
	tR = *(*int32)(unsafe.Add(a, uint32(e0+bo<<3-4)))
	iQ = bo
	e2 = tR + (bn - tQ)
fI:
	if uint32(iL) <= uint32(iQ) {
		nl = e2
		goto fJ
	}
	nj = *(*int32)(unsafe.Add(a, uint32(e0+iQ<<3+4)))
	if uint32(e2) < uint32(nj) {
		goto fK
	}
	nk = nj
fL:
	nl = nk
fJ:
	nm = nl
fM:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+134)))
	e3 = base.B2i32(nn != 8)
	aN = eX
	iR = nn
	aO = nm - eX
	k7 = gG
	cs = gH
	goto bM
fb:
	ty = *(*int32)(unsafe.Add(a, uint32(b+104)))
	eX = ty
	goto N
fd:
	b6 = eS
	goto fe
ff:
	iu = is
	goto fg
fh:
	eT = 0
	c4 = bl
	goto L
fi:
	m8 = c4
	goto fj
M:
	iB = 0
	eW = aL + tD
	goto fr
fl:
	aM = eU
	goto fm
fn:
	iz = ix
	goto fo
fs:
	nd = eW
	goto ft
fu:
	tI = *(*int32)(unsafe.Add(a, uint32(b+104)))
	tJ = *(*int32)(unsafe.Add(a, uint32(b+108)))
	nm = tJ + tI
	goto fM
fw:
	b7 = eY
	goto fx
fy:
	iK = iI
	goto fz
fA:
	eZ = 0
	c6 = bm
	goto P
fB:
	nh = c6
	goto fC
Q:
	iQ = 0
	e2 = bn + tO
	goto fI
fE:
	bo = e1
	goto fF
fG:
	iP = iN
	goto fH
fK:
	nk = e2
	goto fL
bN:
	if e3 != 0 {
		np = e3
		da = iR
		e4 = eR
		gJ = k7
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16860044
	qB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qB
	no = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c7 = no + 4
	c8 = no + 276
	c9 = b + 48
	gI = qB
	goto bO
bP:
	m.StepsLeft = c - 1
	Fn7582(m, c7, c8, aN, aO, 253, c9)
	a = m.M
	c = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		i = d
		j = c7
		k = e
		l = aN
		n = c8
		o = aO
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = c9
		w = C
		x = K
		y = g
		A = gI
		B = cs
		z = 12
		goto a
	}
	goto bQ
bS:
	tX = da + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(tX)
	tY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	db = tY
	goto bT
bU:
	m.StepsLeft = c - 1
	Fn7899(m, db, aN, aO, 16860044, 27)
	a = m.M
	c = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		i = d
		j = db
		k = e
		l = aN
		n = da
		o = aO
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = e4
		w = C
		x = K
		y = g
		A = gJ
		B = cs
		z = 13
		goto a
	}
	goto bV
bX:
	e6 = nq
	goto bY
bZ:
	if e6 != 0 {
		nM = e6
		jq = iS
		jr = iT
		aT = dc
		dl = e5
		qD = gK
		goto ca
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(dc-4)))
	iU = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if iU == 0 {
		goto fN
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bp = t4 - t6
	iV = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if iV == 0 {
		aP = bp
		goto R
	}
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = 0
	iY = *(*int32)(unsafe.Add(a, uint32(iV+4)))
	if iY == iX {
		e8 = iX
		dd = bp
		goto S
	}
	e7 = iX
	iZ = iY
fO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nr = 1
	i0 = int32(uint32(iZ-e7)>>(uint(nr)%32)) + e7
	i1 = *(*int32)(unsafe.Add(a, uint32(iW+i0<<3)))
	t7 = base.B2i32(uint32(bp) < uint32(i1))
	if uint32(bp) < uint32(i1) {
		goto fP
	}
	b8 = i0 + nr
fQ:
	if uint32(bp) < uint32(i1) {
		goto fR
	}
	i2 = iZ
fS:
	if uint32(b8) < uint32(i2) {
		e7 = b8
		iZ = i2
		goto fO
	}
	if b8 == 0 {
		goto fT
	}
	ns = iW + b8<<3
	t8 = *(*int32)(unsafe.Add(a, uint32(ns-8)))
	t9 = *(*int32)(unsafe.Add(a, uint32(ns-4)))
	e8 = b8
	dd = bp - t8 + t9
S:
	if uint32(iY) <= uint32(e8) {
		aP = dd
		goto R
	}
	nt = *(*int32)(unsafe.Add(a, uint32(iW+e8<<3+4)))
	if uint32(dd) < uint32(nt) {
		goto fU
	}
	nu = nt
fV:
	aP = nu
R:
	ua = *(*int32)(unsafe.Add(a, uint32(b+100)))
	de = *(*int32)(unsafe.Add(a, uint32(iU)))
	i3 = *(*int32)(unsafe.Add(a, uint32(iU+4)))
	if i3 == 0 {
		goto T
	}
	e9 = 0
	i4 = i3
fW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nv = 1
	i5 = int32(uint32(i4-e9)>>(uint(nv)%32)) + e9
	i6 = *(*int32)(unsafe.Add(a, uint32(de+i5<<3)))
	ub = base.B2i32(uint32(aP) < uint32(i6))
	if uint32(aP) < uint32(i6) {
		goto fX
	}
	aQ = i5 + nv
fY:
	if uint32(aP) < uint32(i6) {
		goto fZ
	}
	i7 = i4
f0:
	if uint32(aQ) < uint32(i7) {
		e9 = aQ
		i4 = i7
		goto fW
	}
	if aQ == 0 {
		fa = aQ
		goto f1
	}
	nw = *(*int32)(unsafe.Add(a, uint32(de+aQ<<3-8)))
	if nw != aP {
		i8 = aQ
		nx = nw
		goto f2
	}
	fa = aQ - 1
f1:
	if fa == 0 {
		goto T
	}
	uc = *(*int32)(unsafe.Add(a, uint32(de+fa<<3-8)))
	i8 = fa
	nx = uc
f2:
	ud = *(*int32)(unsafe.Add(a, uint32(de+i8<<3-4)))
	i9 = i8
	fb = ud + (aP - nx)
f3:
	if uint32(i3) <= uint32(i9) {
		fc = fb
		goto U
	}
	ny = *(*int32)(unsafe.Add(a, uint32(de+i9<<3+4)))
	if uint32(fb) < uint32(ny) {
		goto f4
	}
	nz = ny
f5:
	fc = nz
U:
	ue = *(*int32)(unsafe.Add(a, uint32(dc)))
	ja = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if ja == 0 {
		goto f6
	}
	uh = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bq = ue - uh
	jb = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if jb == 0 {
		br = bq
		goto V
	}
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = 0
	je = *(*int32)(unsafe.Add(a, uint32(jb+4)))
	if je == jd {
		fe = jd
		df = bq
		goto W
	}
	fd = jd
	jf = je
f7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nA = 1
	jg = int32(uint32(jf-fd)>>(uint(nA)%32)) + fd
	jh = *(*int32)(unsafe.Add(a, uint32(jc+jg<<3)))
	ui = base.B2i32(uint32(bq) < uint32(jh))
	if uint32(bq) < uint32(jh) {
		goto f8
	}
	b9 = jg + nA
f9:
	if uint32(bq) < uint32(jh) {
		goto ga
	}
	ji = jf
gb:
	if uint32(b9) < uint32(ji) {
		fd = b9
		jf = ji
		goto f7
	}
	if b9 == 0 {
		goto gc
	}
	nB = jc + b9<<3
	uj = *(*int32)(unsafe.Add(a, uint32(nB-8)))
	uk = *(*int32)(unsafe.Add(a, uint32(nB-4)))
	fe = b9
	df = bq - uj + uk
W:
	if uint32(je) <= uint32(fe) {
		br = df
		goto V
	}
	nC = *(*int32)(unsafe.Add(a, uint32(jc+fe<<3+4)))
	if uint32(df) < uint32(nC) {
		goto gd
	}
	nD = nC
ge:
	br = nD
V:
	ul = *(*int32)(unsafe.Add(a, uint32(b+100)))
	ff = *(*int32)(unsafe.Add(a, uint32(ja)))
	jj = *(*int32)(unsafe.Add(a, uint32(ja+4)))
	if jj == 0 {
		goto X
	}
	fg = 0
	jk = jj
gf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nE = 1
	jl = int32(uint32(jk-fg)>>(uint(nE)%32)) + fg
	jm = *(*int32)(unsafe.Add(a, uint32(ff+jl<<3)))
	um = base.B2i32(uint32(br) < uint32(jm))
	if uint32(br) < uint32(jm) {
		goto gg
	}
	bs = jl + nE
gh:
	if uint32(br) < uint32(jm) {
		goto gi
	}
	jn = jk
gj:
	if uint32(bs) < uint32(jn) {
		fg = bs
		jk = jn
		goto gf
	}
	if bs == 0 {
		goto X
	}
	un = *(*int32)(unsafe.Add(a, uint32(ff+bs<<3-8)))
	uo = *(*int32)(unsafe.Add(a, uint32(ff+bs<<3-4)))
	jo = bs
	fh = uo + (br - un)
gk:
	if uint32(jj) <= uint32(jo) {
		nH = fh
		goto gl
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ff+jo<<3+4)))
	if uint32(fh) < uint32(nF) {
		goto gm
	}
	nG = nF
gn:
	nH = nG
gl:
	nI = nH
gp:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+134)))
	fi = base.B2i32(nJ != 8)
	aR = fc
	jp = nJ
	aS = nI - fc
	goto b0
fN:
	t5 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fc = t5
	goto U
fP:
	b8 = e7
	goto fQ
fR:
	i2 = i0
	goto fS
fT:
	e8 = 0
	dd = bp
	goto S
fU:
	nu = dd
	goto fV
T:
	i9 = 0
	fb = aP + ua
	goto f3
fX:
	aQ = e9
	goto fY
fZ:
	i7 = i5
	goto f0
f4:
	nz = fb
	goto f5
f6:
	uf = *(*int32)(unsafe.Add(a, uint32(b+104)))
	ug = *(*int32)(unsafe.Add(a, uint32(b+108)))
	nI = ug + uf
	goto gp
f8:
	b9 = fd
	goto f9
ga:
	ji = jg
	goto gb
gc:
	fe = 0
	df = bq
	goto W
gd:
	nD = df
	goto ge
X:
	jo = 0
	fh = br + ul
	goto gk
gg:
	bs = fg
	goto gh
gi:
	jn = jl
	goto gj
gm:
	nG = fh
	goto gn
b1:
	if fi != 0 {
		nL = fi
		dj = jp
		fj = e5
		gM = gK
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 16936903
	qC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qC
	nK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dg = nK + 4
	dh = nK + 276
	di = b + 56
	gL = qC
	goto b2
b3:
	m.StepsLeft = c - 1
	Fn7582(m, dg, dh, aR, aS, 253, di)
	a = m.M
	c = m.StepsLeft
	ur = m.G1
	if ur == 1 {
		i = d
		j = dg
		k = e
		l = aR
		n = dh
		o = aS
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = di
		w = C
		x = K
		y = g
		A = gL
		B = ct
		z = 14
		goto a
	}
	goto b4
b6:
	uu = dj + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(uu)
	uv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dk = uv
	goto b7
b8:
	m.StepsLeft = c - 1
	Fn7899(m, dk, aR, aS, 16936903, 48)
	a = m.M
	c = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		i = d
		j = dk
		k = e
		l = aR
		n = dj
		o = aS
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = fj
		w = C
		x = K
		y = g
		A = gM
		B = ct
		z = 15
		goto a
	}
	goto b9
cb:
	gN = *(*int64)(unsafe.Add(a, uint32(aT+8)))
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	uA = base.B2i32(gN <= gO)
	if gN <= gO {
		V = uA
		L = jq
		N = jr
		O = aT
		P = dl
		Q = gN
		R = gO
		goto b
	}
	uB = *(*int32)(unsafe.Add(a, uint32(aT-4)))
	uC = *(*int32)(unsafe.Add(a, uint32(aT)))
	dm = b + 72
	dn = uB
	do = uC
	gP = gN
	gQ = gO
	goto cc
cd:
	m.StepsLeft = c - 1
	Fn7900(m, dm, dn, do, 18030016)
	a = m.M
	c = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		i = d
		j = dm
		k = e
		l = dn
		n = do
		o = aT
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = dl
		w = C
		x = K
		y = g
		A = gP
		B = gQ
		z = 16
		goto a
	}
	goto ce
cg:
	nR = ae - 4
	uH = *(*int32)(unsafe.Add(a, uint32(nR)))
	uI = *(*int32)(unsafe.Add(a, uint32(ae)))
	fk = b + 72
	ca = nR
	cb = uH
	aU = uI
	goto ch
ci:
	m.StepsLeft = c - 1
	uK = Fn7901(m, fk, cb, aU)
	a = m.M
	c = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		i = d
		j = fk
		k = e
		l = ca
		n = cb
		o = ae
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = aU
		w = C
		x = K
		y = g
		A = bL
		B = bM
		z = 17
		goto a
	}
	dp = uK
	goto cj
ck:
	switch dp {
	case 0:
	case 1:
		V = dp
		L = ca
		N = cb
		O = ae
		P = aU
		Q = bL
		R = bM
		goto b
	default:
		nS = dp
		js = ca
		nT = cb
		goto co
	}
	uN = *(*int32)(unsafe.Add(a, uint32(ca)))
	uO = *(*int32)(unsafe.Add(a, uint32(ae)))
	dq = b + 72
	dr = uN
	ds = uO
	goto cl
cm:
	m.StepsLeft = c - 1
	Fn7900(m, dq, dr, ds, 18029892)
	a = m.M
	c = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		i = d
		j = dq
		k = e
		l = dr
		n = ds
		o = ae
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = aU
		w = C
		x = K
		y = g
		A = bL
		B = bM
		z = 18
		goto a
	}
	goto cn
cp:
	uT = *(*int32)(unsafe.Add(a, uint32(js)))
	uU = *(*int32)(unsafe.Add(a, uint32(ae)))
	fl = b + 72
	fm = uT
	fn = uU
	goto cq
cr:
	m.StepsLeft = c - 1
	Fn7900(m, fl, fm, fn, 18030028)
	a = m.M
	c = m.StepsLeft
	uW = m.G1
	if uW == 1 {
		i = d
		j = fl
		k = e
		l = fm
		n = fn
		o = ae
		p = U
		q = Y
		r = f
		s = T
		t = G
		u = J
		v = aU
		w = C
		x = K
		y = g
		A = bL
		B = bM
		z = 19
		goto a
	}
	goto cs
ct:
	nU = U + 24
	fo = Y + 1
	nV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nW = base.B2i32(uint32(fo) < uint32(nV))
	if uint32(fo) < uint32(nV) {
		md = nW
		me = L
		bY = N
		mf = O
		U = nU
		Y = fo
		ar = P
		cq = Q
		cr = R
		goto bj
	}
	nX = nW
	nY = nU
	nZ = fo
	goto cu
cw:
	uZ = *(*int32)(unsafe.Add(a, uint32(d)))
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(u0+8))))
	ft = u1 - 2
	bt = uZ
	goto cx
cy:
	switch ft {
	case 0, 4:
		jN = d
		bv = ft
		bw = fp
		au = fq
		bx = bt
		ci = fr
		by = jt
		al = fs
		bz = G
		cj = J
		av = K
		goto t
	case 1, 2:
		ju = J
		fu = K
		goto gq
	default:
	}
	ju = G
	fu = C
gq:
	fv = *(*int32)(unsafe.Add(a, uint32(ju)))
	u3 = base.B2i32(fv == 0)
	if fv == 0 {
		jN = d
		bv = u3
		bw = fp
		au = fq
		bx = bt
		ci = fr
		by = fv
		al = fs
		bz = G
		cj = ju
		av = fu
		goto t
	}
	n2 = 16
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(d+n2))))
	if jv&n2 != 0 {
		goto gr
	}
	fw = 0
gs:
	if jv&4 != 0 {
		goto gt
	}
	fx = fw
gu:
	u6 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if jv&8 != 0 {
		goto gv
	}
	n3 = fx
gw:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	u8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	va = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fy = b + 256
	cc = u6
	fz = n4
	dt = n3
	cd = fv
	fA = u8
	fB = u9
	fC = va
	fD = fu
	goto cz
gr:
	u4 = 109
	*(*uint8)(unsafe.Add(a, uint32(b)+269)) = uint8(u4)
	fw = 1
	goto gs
gt:
	u5 = 105
	*(*uint8)(unsafe.Add(a, uint32(fw+(b+269)))) = uint8(u5)
	fx = fw + 1
	goto gu
gv:
	u7 = 120
	*(*uint8)(unsafe.Add(a, uint32(fx+(b+269)))) = uint8(u7)
	n3 = fx + 1
	goto gw
cA:
	m.StepsLeft = c - 1
	Fn7902(m, fy, fA, fB, fC)
	a = m.M
	c = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		i = d
		j = fy
		k = e
		l = cc
		n = fz
		o = bt
		p = dt
		q = cd
		r = f
		s = fA
		t = fB
		u = fC
		v = af
		w = C
		x = fD
		y = g
		A = bN
		B = bO
		z = 20
		goto a
	}
	goto cB
cC:
	ve = *(*int32)(unsafe.Add(a, uint32(d+24)))
	vf = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if cc != 0 {
		goto gx
	}
	jx = 0
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cd
	if jx != 0 {
		goto gz
	}
	oa = cc
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oa
	fF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fG != 0 {
		goto gB
	}
	jz = fz
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	if jz != 0 {
		goto gD
	}
	og = fG
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = og
	ze = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ze
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 269
	zf = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = zg
	fI = b + 24
	fJ = vf
	fK = b + 16
	fL = b + 8
	jA = fF
	jB = fG
	fM = ve
	fN = bt + 276
	fO = bt + 4
	goto cD
gx:
	n5 = 0
	fE = cd
	du = cc
gF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(du) < 8 {
		goto gG
	}
	n6 = 8
	zc = *(*int64)(unsafe.Add(a, uint32(fE)))
	qE = zc ^ base.I64_extend_i32_u(n5)*72340172838076673
	qF = -9187201950435737472
	if (72340172838076672-qE|qE)&qF == qF {
		fE = fE + n6
		du = du - n6
		goto gF
	}
gH:
	jw = 0
gI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n7 = jw + fE
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	if vg == n5 {
		n9 = n7
		goto gJ
	}
	n8 = jw + 1
	if du != n8 {
		jw = n8
		goto gI
	}
gK:
	n9 = 0
gJ:
	jx = n9
	goto gy
gG:
	if du == 0 {
		goto gK
	}
	goto gH
gz:
	oa = jx - cd
	goto gA
gB:
	ob = 0
	fH = fF
	dv = fG
gL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(dv) < 8 {
		goto gM
	}
	oc = 8
	zd = *(*int64)(unsafe.Add(a, uint32(fH)))
	qG = zd ^ base.I64_extend_i32_u(ob)*72340172838076673
	qH = -9187201950435737472
	if (72340172838076672-qG|qG)&qH == qH {
		fH = fH + oc
		dv = dv - oc
		goto gL
	}
gN:
	jy = 0
gO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	od = jy + fH
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	if vh == ob {
		of = od
		goto gP
	}
	oe = jy + 1
	if dv != oe {
		jy = oe
		goto gO
	}
gQ:
	of = 0
gP:
	jz = of
	goto gC
gM:
	if dv == 0 {
		goto gQ
	}
	goto gN
gD:
	og = jz - fF
	goto gE
cE:
	vj = m.G1
	if vj == 2 {
		goto gR
	}
	as = fO
	bu = fN
	dw = fI
	ce = 250
	oh = F
	jC = fJ
	jD = fM
	gR = k6
gS:
	vv = m.G1
	if vv == 2 {
		goto gT
	}
	cf = F
gU:
	vC = m.G1
	if vC == 0 {
		goto gV
	}
	at = oh
	oj = F
gW:
	vE = m.G1
	if vE == 0 {
		goto gX
	}
	fP = dw
	fQ = ce
	k8 = gR
gY:
	vF = m.G1
	ok = 0
	if base.B2i32(vF == ok)|base.B2i32(cf == ok) != 0 {
		goto gZ
	}
g0:
	vH = m.G1
	if vH == 0 {
		goto g1
	}
	fR = fP
	aW = fQ
	dT = k8
g2:
	vI = m.G1
	if vI == 0 {
		goto g3
	}
	jG = fR
g4:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(cf == 1) != 0 {
		goto g5
	}
	oo = as
g6:
	jH = jG
	ag = oo
g7:
	vN = m.G1
	if vN == 0 {
		goto g8
	}
g9:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(cf == 2) != 0 {
		goto ha
	}
hb:
	v8 = m.G1
	if v8 == 0 {
		goto hc
	}
	jI = ag
	jJ = jH
	jK = aW
	k9 = dT
hd:
	v9 = m.G1
	if base.B2i32(v9 == 0)|base.B2i32(cf == 3) != 0 {
		goto he
	}
hf:
	wF = m.G1
	if wF == 0 {
		goto hg
	}
	oy = jI
	oz = jJ
	oA = jK
	qJ = k9
hh:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(cf == 4) != 0 {
		goto hi
	}
hj:
	xc = m.G1
	if xc == 0 {
		goto hk
	}
Y:
	xm = m.G1
	if xm == 1 {
		i = fI
		j = fJ
		k = e
		l = fK
		n = fL
		o = jA
		p = dt
		q = jB
		r = f
		s = fM
		t = fN
		u = fO
		v = af
		w = C
		x = fD
		y = g
		A = bN
		B = bO
		z = 21
		goto a
	}
	goto cF
gR:
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm - 36
	vn = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(vn)))
	vo = *(*int32)(unsafe.Add(a, uint32(aV)))
	vp = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	vq = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	vr = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	vs = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	vt = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	zh = *(*int64)(unsafe.Add(a, uint32(aV)+28))
	vu = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	as = vo
	bu = vu
	dw = vs
	ce = vr
	oh = vt
	jC = vp
	jD = vq
	gR = zh
	goto gS
g:
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = dB
	xf = m.G2
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xh + 4
	xi = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = dy
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = jC
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = jD
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(aX)+28)) = dU
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 36
	goto Y
gT:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 4
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	cf = vB
	goto gU
gV:
	vD = m.G0
	oi = vD - 48
	m.G0 = oi
	at = oi
	oj = base.B2i32(331 <= uint32(ce))
	goto gW
gX:
	if oj != 0 {
		jI = as
		jJ = dw
		jK = ce
		k9 = gR
		goto hd
	}
	if ce != 250 {
		oy = as
		oz = dw
		oA = ce
		qJ = gR
		goto hh
	}
	zi = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = zj
	qI = *(*int64)(unsafe.Add(a, uint32(fL)))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = qI
	fP = at + 16
	fQ = at + 8
	k8 = qI
	goto gY
gZ:
	m.StepsLeft = c - 1
	Fn7580(m, fQ, as, 18018280, fP, 3)
	a = m.M
	c = m.StepsLeft
	vG = m.G1
	if vG == 1 {
		dy = as
		dz = fP
		dA = fQ
		dU = k8
		dB = 0
		goto g
	}
	goto g0
g1:
	zk = *(*int64)(unsafe.Add(a, uint32(at)+8))
	ol = *(*int32)(unsafe.Add(a, uint32(as)))
	fR = base.B2i32(ol == 0)
	aW = ol
	dT = zk
	goto g2
g3:
	if fR != 0 {
		jF = fR
		goto m
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	jE = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	dx = vJ - jE
	om = jE + aW
	fS = (-12 - om) & 3
	if uint32(dx) < uint32(fS) {
		jF = dx
		goto m
	}
	if uint32(dx-fS) < 24 {
		jF = dx
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = jE + fS + 24
	jH = dx
	ag = fS + (om + 12)
	goto g7
m:
	jG = jF
	goto g4
g5:
	m.StepsLeft = c - 1
	vL = Fn7533(m, as, 24, 4)
	a = m.M
	c = m.StepsLeft
	on = 1
	vM = m.G1
	if vM == on {
		dy = as
		dz = jG
		dA = aW
		dU = dT
		dB = on
		goto g
	}
	oo = vL
	goto g6
g8:
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 250
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = jD
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	goto g9
ha:
	vP = m.G1
	if vP == 2 {
		goto hl
	}
	op = 0
hm:
	vW = m.G1
	if vW == 0 {
		goto hn
	}
ho:
	vZ = m.G1
	os = 0
	if base.B2i32(vZ == os)|base.B2i32(op == os) != 0 {
		goto hp
	}
hq:
	v1 = m.G1
	if v1 == 0 {
		goto hr
	}
Z:
	v7 = m.G1
	if v7 == 1 {
		dy = ag
		dz = jH
		dA = aW
		dU = dT
		dB = 2
		goto g
	}
	goto hb
hs:
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = 0
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 + 4
	goto Z
hl:
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS - 4
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	op = vV
	goto hm
hn:
	oq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if oq == -1 {
		goto ho
	}
	or = bu + 4
	vX = *(*int32)(unsafe.Add(a, uint32(or)))
	if vX == 0 {
		goto ht
	}
	vY = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = ag
hu:
	*(*int32)(unsafe.Add(a, uint32(bu))) = oq + 1
	*(*int32)(unsafe.Add(a, uint32(bu+8))) = ag
	goto Z
ht:
	*(*int32)(unsafe.Add(a, uint32(or))) = ag
	goto hu
hp:
	m.StepsLeft = c - 1
	Fn7532(m)
	a = m.M
	c = m.StepsLeft
	v0 = m.G1
	if v0 == 1 {
		goto hs
	}
	goto hq
hr:
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	m.G0 = at + 48
	goto Y
he:
	ot = 0
	wa = m.G1
	if wa == 2 {
		goto hv
	}
	ou = ot
hw:
	wh = m.G1
	if wh == 2 {
		goto hx
	}
	ov = ot
hy:
	wo = m.G1
	if wo == 0 {
		goto hz
	}
	jL = ou
hA:
	wq = m.G1
	ow = 0
	if base.B2i32(wq == ow)|base.B2i32(ov == ow) != 0 {
		goto hB
	}
hC:
	wt = m.G1
	if wt == 0 {
		goto hD
	}
hE:
	wE = m.G1
	if wE == 1 {
		dy = jI
		dz = jJ
		dA = jK
		dU = k9
		dB = 3
		goto g
	}
	goto hf
hv:
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd - 4
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	ou = wg
	goto hw
hF:
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = 0
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	ox = 4
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy + ox
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = jL
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + ox
	goto hE
hx:
	wi = m.G2
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wi))) = wk - 4
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	ov = wn
	goto hy
hz:
	wp = m.G0
	cg = wp - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(cg))) = 16921212
	jL = cg
	goto hA
hB:
	m.StepsLeft = c - 1
	wr = Fn8169(m, 18622928, 16974679, jL)
	a = m.M
	c = m.StepsLeft
	ws = m.G1
	if ws == 1 {
		goto hF
	}
	goto hC
hD:
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	oB = 0
	wH = m.G1
	if wH == 2 {
		goto hG
	}
	oC = oB
hH:
	wO = m.G1
	if wO == 2 {
		goto hI
	}
	oD = oB
hJ:
	wV = m.G1
	if wV == 0 {
		goto hK
	}
	jM = oC
hL:
	wX = m.G1
	oE = 0
	if base.B2i32(wX == oE)|base.B2i32(oD == oE) != 0 {
		goto hM
	}
hN:
	w0 = m.G1
	if w0 == 0 {
		goto hO
	}
hP:
	xb = m.G1
	if xb == 1 {
		dy = oy
		dz = oz
		dA = oA
		dU = qJ
		dB = 4
		goto g
	}
	goto hj
hG:
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK - 4
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	oC = wN
	goto hH
hQ:
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = 0
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	oF = 4
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 + oF
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = jM
	w8 = m.G2
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(w8))) = xa + oF
	goto hP
hI:
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR - 4
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	oD = wU
	goto hJ
hK:
	wW = m.G0
	ch = wW - 16
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(ch))) = 16856721
	jM = ch
	goto hL
hM:
	m.StepsLeft = c - 1
	wY = Fn8169(m, 18622928, 16974679, jM)
	a = m.M
	c = m.StepsLeft
	wZ = m.G1
	if wZ == 1 {
		goto hQ
	}
	goto hN
hO:
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	xo = *(*int32)(unsafe.Add(a, uint32(b+264)))
	m.StepsLeft = c - 1
	Fn2967(m, xo)
	a = m.M
	c = m.StepsLeft
	oG = b + 256
	goto cH
cI:
	ck = jN
	goto cJ
cK:
	if ck != 0 {
		gj = ck
		gk = bv
		gl = e
		gm = bw
		gn = au
		gp = bx
		gq = ci
		gr = by
		gs = al
		gt = bz
		gu = cj
		gv = af
		gw = C
		gx = av
		goto k
	}
	xr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if xr == 0 {
		gj = ck
		gk = bv
		gl = e
		gm = bw
		gn = au
		gp = bx
		gq = ci
		gr = by
		gs = al
		gt = bz
		gu = cj
		gv = af
		gw = C
		gx = av
		goto k
	}
	xs = *(*int32)(unsafe.Add(a, uint32(ao+196)))
	if xs != 58 {
		goto hR
	}
hS:
	oH = ao + 16
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	fT = base.B2i32(oI == 0)
	bA = oI
	ah = oH
	goto cL
hR:
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(ao+331))))
	if xt&2 == 0 {
		gj = ck
		gk = bv
		gl = e
		gm = bw
		gn = au
		gp = bx
		gq = ci
		gr = by
		gs = al
		gt = bz
		gu = cj
		gv = af
		gw = C
		gx = av
		goto k
	}
	goto hS
cM:
	if fT != 0 {
		jO = fT
		jP = bv
		jQ = bw
		jR = bx
		jS = by
		goto n
	}
	xv = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	dC = xv - cl
	dD = bA + cl
	aw = (-12 - dD) & 3
	oJ = base.B2i32(uint32(dC) < uint32(aw))
	if uint32(dC) < uint32(aw) {
		jO = dC
		jP = oJ
		jQ = dD
		jR = aw
		jS = cl
		goto n
	}
	xw = base.B2i32(uint32(dC-aw) < 12)
	if uint32(dC-aw) < 12 {
		jO = xw
		jP = oJ
		jQ = dD
		jR = aw
		jS = cl
		goto n
	}
	oK = 12
	oL = aw + cl + oK
	*(*int32)(unsafe.Add(a, uint32(bA+8))) = oL
	oM = dD + oK
	jY = oM
	fU = oL
	fV = dD
	jZ = aw
	fW = cl
	am = aw + oM
	goto cQ
n:
	jT = jO
	jU = jP
	jV = jQ
	jW = jR
	jX = jS
	goto cN
cO:
	m.StepsLeft = c - 1
	xy = Fn7533(m, ah, 12, 4)
	a = m.M
	c = m.StepsLeft
	xz = m.G1
	if xz == 1 {
		i = jT
		j = jU
		k = e
		l = jV
		n = au
		o = jW
		p = bA
		q = jX
		r = f
		s = al
		t = bz
		u = ah
		v = af
		w = C
		x = av
		y = g
		A = bN
		B = bO
		z = 22
		goto a
	}
	oN = xy
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(am))) = e
	*(*int32)(unsafe.Add(a, uint32(am+8))) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if 268435456 <= uint32(j0) {
		p7 = jY
		p8 = fU
		p9 = e
		qa = fV
		qb = au
		qc = jZ
		k4 = j0
		qd = fW
		qe = al
		qf = am
		qg = ah
		qh = af
		qi = C
		qj = av
		goto dq
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ah)))
	fX = base.B2i32(oO == 0)
	aY = j0 << 4
	bB = oO
	goto cS
cT:
	if fX != 0 {
		j1 = fX
		j2 = fU
		j3 = fV
		j4 = au
		j5 = fW
		goto o
	}
	xC = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	bC = xC - dE
	dF = dE + bB
	ax = (-12 - dF) & 3
	xD = base.B2i32(uint32(bC) < uint32(ax))
	if uint32(bC) < uint32(ax) {
		j1 = dE
		j2 = xD
		j3 = bC
		j4 = dF
		j5 = ax
		goto o
	}
	xE = base.B2i32(uint32(bC-ax) < uint32(aY))
	if uint32(bC-ax) < uint32(aY) {
		j1 = dE
		j2 = xE
		j3 = bC
		j4 = dF
		j5 = ax
		goto o
	}
	oP = bB + 8
	*(*int32)(unsafe.Add(a, uint32(oP))) = ax + (dE + aY)
	oQ = dF + 12
	oS = oQ
	kb = oP
	kc = bC
	kd = dF
	ke = ax
	fY = ax + oQ
	goto cX
o:
	j6 = j1
	j7 = j2
	j8 = j3
	j9 = j4
	ka = j5
	goto cU
cV:
	m.StepsLeft = c - 1
	xG = Fn7533(m, ah, aY, 4)
	a = m.M
	c = m.StepsLeft
	xH = m.G1
	if xH == 1 {
		i = j6
		j = j7
		k = e
		l = j8
		n = j9
		o = aY
		p = bB
		q = ka
		r = f
		s = al
		t = am
		u = ah
		v = af
		w = C
		x = av
		y = g
		A = bN
		B = bO
		z = 23
		goto a
	}
	oR = xG
	goto cW
cY:
	oT = am + 4
	*(*int32)(unsafe.Add(a, uint32(oT))) = fY
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fZ = base.B2i32(xJ == 0)
	f0 = oT
	goto cZ
c0:
	if fZ != 0 {
		pV = fZ
		pW = kb
		pX = e
		pY = kc
		pZ = kd
		p0 = aY
		p1 = fY
		p2 = ke
		p3 = al
		p4 = af
		p5 = C
		goto dm
	}
	f1 = ao + 336
	oU = 0
	oV = 4
	goto c1
c3:
	xM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	oZ = dG + xM
	xN = *(*int32)(unsafe.Add(a, uint32(f1)))
	f4 = base.B2i32(f == xN)
	aZ = oZ
	dI = oZ - 4
	goto c4
c5:
	if f4 == 0 {
		goto hT
	}
hU:
	kk = *(*int32)(unsafe.Add(a, uint32(dI)))
	kl = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if kl == 0 {
		goto hV
	}
	xT = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bD = kk - xT
	km = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if km == 0 {
		a0 = bD
		goto aa
	}
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = 0
	kp = *(*int32)(unsafe.Add(a, uint32(km+4)))
	if kp == ko {
		f6 = ko
		dJ = bD
		goto ab
	}
	f5 = ko
	kq = kp
hW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o5 = 1
	kr = int32(uint32(kq-f5)>>(uint(o5)%32)) + f5
	ks = *(*int32)(unsafe.Add(a, uint32(kn+kr<<3)))
	xU = base.B2i32(uint32(bD) < uint32(ks))
	if uint32(bD) < uint32(ks) {
		goto hX
	}
	cm = kr + o5
hY:
	if uint32(bD) < uint32(ks) {
		goto hZ
	}
	kt = kq
h0:
	if uint32(cm) < uint32(kt) {
		f5 = cm
		kq = kt
		goto hW
	}
	if cm == 0 {
		goto h1
	}
	o6 = kn + cm<<3
	xV = *(*int32)(unsafe.Add(a, uint32(o6-8)))
	xW = *(*int32)(unsafe.Add(a, uint32(o6-4)))
	f6 = cm
	dJ = bD - xV + xW
ab:
	if uint32(kp) <= uint32(f6) {
		a0 = dJ
		goto aa
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(kn+f6<<3+4)))
	if uint32(dJ) < uint32(o7) {
		goto h2
	}
	o8 = o7
h3:
	a0 = o8
aa:
	xX = *(*int32)(unsafe.Add(a, uint32(b+100)))
	dK = *(*int32)(unsafe.Add(a, uint32(kl)))
	ku = *(*int32)(unsafe.Add(a, uint32(kl+4)))
	if ku == 0 {
		goto ac
	}
	f7 = 0
	kv = ku
h4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o9 = 1
	kw = int32(uint32(kv-f7)>>(uint(o9)%32)) + f7
	kx = *(*int32)(unsafe.Add(a, uint32(dK+kw<<3)))
	xY = base.B2i32(uint32(a0) < uint32(kx))
	if uint32(a0) < uint32(kx) {
		goto h5
	}
	a1 = kw + o9
h6:
	if uint32(a0) < uint32(kx) {
		goto h7
	}
	ky = kv
h8:
	if uint32(a1) < uint32(ky) {
		f7 = a1
		kv = ky
		goto h4
	}
	if a1 == 0 {
		f8 = a1
		goto h9
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dK+a1<<3-8)))
	if pa != a0 {
		kz = a1
		pb = pa
		goto ia
	}
	f8 = a1 - 1
h9:
	if f8 == 0 {
		goto ac
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(dK+f8<<3-8)))
	kz = f8
	pb = xZ
ia:
	x0 = *(*int32)(unsafe.Add(a, uint32(dK+kz<<3-4)))
	kA = kz
	f9 = x0 + (a0 - pb)
ib:
	if uint32(ku) <= uint32(kA) {
		kB = f9
		goto ad
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dK+kA<<3+4)))
	if uint32(f9) < uint32(pc) {
		goto ic
	}
	pd = pc
id:
	kB = pd
ad:
	pe = 0
	pf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	kC = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if kC == pe {
		goto ie
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bE = pf + kk - x3
	kD = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if kD == 0 {
		bF = bE
		goto ae
	}
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = 0
	kG = *(*int32)(unsafe.Add(a, uint32(kD+4)))
	if kG == kF {
		gb = kF
		dL = bE
		goto af
	}
	ga = kF
	kH = kG
ig:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pg = 1
	kI = int32(uint32(kH-ga)>>(uint(pg)%32)) + ga
	kJ = *(*int32)(unsafe.Add(a, uint32(kE+kI<<3)))
	x4 = base.B2i32(uint32(bE) < uint32(kJ))
	if uint32(bE) < uint32(kJ) {
		goto ih
	}
	cn = kI + pg
ii:
	if uint32(bE) < uint32(kJ) {
		goto ij
	}
	kK = kH
ik:
	if uint32(cn) < uint32(kK) {
		ga = cn
		kH = kK
		goto ig
	}
	if cn == 0 {
		goto il
	}
	ph = kE + cn<<3
	x5 = *(*int32)(unsafe.Add(a, uint32(ph-8)))
	x6 = *(*int32)(unsafe.Add(a, uint32(ph-4)))
	gb = cn
	dL = bE - x5 + x6
af:
	if uint32(kG) <= uint32(gb) {
		bF = dL
		goto ae
	}
	pi = *(*int32)(unsafe.Add(a, uint32(kE+gb<<3+4)))
	if uint32(dL) < uint32(pi) {
		goto im
	}
	pj = pi
in:
	bF = pj
ae:
	x7 = *(*int32)(unsafe.Add(a, uint32(b+100)))
	gc = *(*int32)(unsafe.Add(a, uint32(kC)))
	kL = *(*int32)(unsafe.Add(a, uint32(kC+4)))
	if kL == 0 {
		goto ag
	}
	gd = 0
	kM = kL
io:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pk = 1
	kN = int32(uint32(kM-gd)>>(uint(pk)%32)) + gd
	kO = *(*int32)(unsafe.Add(a, uint32(gc+kN<<3)))
	x8 = base.B2i32(uint32(bF) < uint32(kO))
	if uint32(bF) < uint32(kO) {
		goto ip
	}
	bG = kN + pk
iq:
	if uint32(bF) < uint32(kO) {
		goto ir
	}
	kP = kM
is:
	if uint32(bG) < uint32(kP) {
		gd = bG
		kM = kP
		goto io
	}
	if bG == 0 {
		goto ag
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(gc+bG<<3-8)))
	ya = *(*int32)(unsafe.Add(a, uint32(gc+bG<<3-4)))
	kQ = bG
	ge = ya + (bF - x9)
it:
	if uint32(kL) <= uint32(kQ) {
		pn = ge
		goto iu
	}
	pl = *(*int32)(unsafe.Add(a, uint32(gc+kQ<<3+4)))
	if uint32(ge) < uint32(pl) {
		goto iv
	}
	pm = pl
iw:
	pn = pm
iu:
	po = pn
ix:
	dM = kB
	gf = po
	dN = kk
	bH = pf
	kR = base.B2i32(dV == pe)
	goto c6
hT:
	xP = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = xP
	xQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = xQ
	o0 = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if o0 == 0 {
		goto iy
	}
	xR = *(*int32)(unsafe.Add(a, uint32(b+256)))
	ki = xR
	kj = o0 - 1
iz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(ki))))
	o2 = 0
	if o1 < o2 {
		goto iA
	}
	o3 = 1
	if kj != 0 {
		ki = ki + o3
		kj = kj - o3
		goto iz
	}
iA:
	o4 = base.B2i32(o2 <= o1)
iB:
	if o4 == 0 {
		pO = f4
		kX = kf
		kY = kg
		kZ = aZ
		k0 = dI
		k1 = kh
		k2 = dH
		k3 = f3
		goto dj
	}
	goto hU
iy:
	o4 = 1
	goto iB
hV:
	xS = *(*int32)(unsafe.Add(a, uint32(b+104)))
	kB = xS
	goto ad
hX:
	cm = f5
	goto hY
hZ:
	kt = kr
	goto h0
h1:
	f6 = 0
	dJ = bD
	goto ab
h2:
	o8 = dJ
	goto h3
ac:
	kA = 0
	f9 = a0 + xX
	goto ib
h5:
	a1 = f7
	goto h6
h7:
	ky = kw
	goto h8
ic:
	pd = f9
	goto id
ie:
	x1 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	x2 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	po = x2 + x1
	goto ix
ih:
	cn = ga
	goto ii
ij:
	kK = kI
	goto ik
il:
	gb = 0
	dL = bE
	goto af
im:
	pj = dL
	goto in
ag:
	kQ = 0
	ge = bF + x7
	goto it
ip:
	bG = gd
	goto iq
ir:
	kP = kN
	goto is
iv:
	pm = ge
	goto iw
c7:
	if kR != 0 {
		goto iC
	}
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if yc&1 == 0 {
		kV = bH
		kW = dN
		pD = dH
		pE = f3
		goto dg
	}
iC:
	pp = *(*int32)(unsafe.Add(a, uint32(ah)))
	co = pp
	gg = base.B2i32(pp == 0)
	goto c8
c9:
	if gg != 0 {
		pr = dH
		ps = gg
		goto ah
	}
	ye = *(*int32)(unsafe.Add(a, uint32(co+4)))
	gh = co + 8
	dO = *(*int32)(unsafe.Add(a, uint32(gh)))
	if uint32(ye-dO) < uint32(bH) {
		pr = gh
		ps = dO
		goto ah
	}
	pq = bH + dO
	*(*int32)(unsafe.Add(a, uint32(gh))) = pq
	pv = pq
	pw = gh
	px = dO
	kU = co + dO + 12
	goto dd
ah:
	kS = pr
	kT = ps
	goto da
db:
	pt = 1
	m.StepsLeft = c - 1
	yg = Fn7533(m, ah, bH, pt)
	a = m.M
	c = m.StepsLeft
	yh = m.G1
	if yh == pt {
		i = dM
		j = gf
		k = f1
		l = f2
		n = dN
		o = aZ
		p = dG
		q = bH
		r = f
		s = co
		t = am
		u = ah
		v = kS
		w = kT
		x = f0
		y = g
		A = bN
		B = bO
		z = 24
		goto a
	}
	pu = yg
	goto dc
de:
	py = *(*int32)(unsafe.Add(a, uint32(aZ)))
	pz = 0
	pA = base.B2i32(py == pz)
	if pA == pz {
		goto iD
	}
iE:
	yj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	pB = yj
	pC = pA
	goto df
iD:
	base.MemoryCopy(m, kU, dN, py)
	goto iE
dh:
	pF = am + 8
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = pG + 1
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(f0)))
	dP = pI + pG<<4
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = kV
	pJ = gf - dM
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = pJ
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(dP))) = kW
	pK = pJ
	pL = pI
	pM = dP
	pN = pH
	goto di
dk:
	pP = dG + 8
	gi = f2 + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	pR = base.B2i32(uint32(gi) < uint32(pQ))
	if uint32(gi) < uint32(pQ) {
		oW = pR
		kf = kX
		f2 = gi
		kg = kY
		oX = kZ
		dG = pP
		oY = k0
		kh = k1
		dH = k2
		f3 = k3
		goto c2
	}
	pS = pR
	pT = gi
	pU = pP
	goto dl
dn:
	*(*int32)(unsafe.Add(a, uint32(ao+448))) = am
	goto do
dp:
	yo = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = c - 1
	Fn2967(m, yo)
	a = m.M
	c = m.StepsLeft
	if gT != 0 {
		goto iF
	}
	if bQ&512 != 0 {
		dQ = 18021520
		goto i
	}
	if bQ&64 != 0 {
		goto iG
	}
	if bQ&256 != 0 {
		goto iH
	}
	yp = *(*int32)(unsafe.Add(a, uint32(ao+336)))
	dQ = yp
i:
	if dQ == f {
		cp = 0
		goto d
	}
	if f == 18021520 {
		cp = 1024
		goto d
	}
	if f == 18021544 {
		cp = 2048
		goto d
	}
	if f == 18021532 {
		goto iI
	}
	p6 = 0
iJ:
	cp = p6
	goto d
iF:
	dQ = 18021544
	goto i
iG:
	dQ = 18021556
	goto i
iH:
	dQ = 18021568
	goto i
iI:
	p6 = 4096
	goto iJ
dr:
	qk = 0
	yr = m.G1
	if yr == 2 {
		goto iK
	}
	ql = qk
iL:
	yy = m.G1
	if yy == 2 {
		goto iM
	}
	qm = qk
iN:
	yF = m.G1
	if yF == 0 {
		goto iO
	}
	k5 = ql
iP:
	yH = m.G1
	qn = 0
	if base.B2i32(yH == qn)|base.B2i32(qm == qn) != 0 {
		goto iQ
	}
iR:
	yK = m.G1
	if yK == 0 {
		goto iS
	}
iT:
	yV = m.G1
	if yV == 1 {
		i = p7
		j = p8
		k = p9
		l = qa
		n = qb
		o = qc
		p = k4
		q = qd
		r = f
		s = qe
		t = qf
		u = qg
		v = qh
		w = qi
		x = qj
		y = g
		A = bN
		B = bO
		z = 25
		goto a
	}
	goto ds
iK:
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu - 4
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	ql = yx
	goto iL
iU:
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = 0
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	qp = 4
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + qp
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = k5
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU + qp
	goto iT
iM:
	yz = m.G2
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(yz))) = yB - 4
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	qm = yE
	goto iN
iO:
	yG = *(*int32)(unsafe.Add(a, _consts[76]))
	k5 = yG
	goto iP
iQ:
	qo = 1
	m.StepsLeft = c - 1
	yI = Fn8174(m, 16965872, 33, qo, k5)
	a = m.M
	c = m.StepsLeft
	yJ = m.G1
	if yJ == qo {
		goto iU
	}
	goto iR
iS:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	qq = gy
	goto dv
dw:
	m.G0 = b + 272
	m.StepsLeft = c
	return cp
}
func Fn8209(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aM, eU, au, bS, bT, bU, bV, bW, bX, bY, aN, l, bZ, b0, b1, b2 int32
	var b3, eV, b4, B, Q, p, b5, av, aw, b6, b7, ad, b8, ax, aO, b9 int32
	var eW, C, ca, cb, ae, cc, af, aP, cd, aQ, aR, ce, aS, cf, ay, cg int32
	var eX, aT, aU, aV, eY, aW, v, h, ch, ci, az, eZ, aA, e0, cj, ck int32
	var ag, aB, cl, cm, cn, co, cp, D, ah, aX, ai, cq, cr, cs, q, E int32
	var ct, cu, cv, aj, cw, cx, cy, F, aY, aZ, a0, cz, e1, a1, a2, a3 int32
	var a4, a5, cA, a6, a7, a8, a9, ba, cB, cC, e2, bb, bc, cD, cE, cF int32
	var ak, al, cG, e3, aC, e4, bd, be, cH, e5, bf, k, i, e6, am, aD int32
	var cI, cJ, cK, cL, cM, G, an, bg, ao, cN, cO, e, ap, R, aE, cP int32
	var cQ, e7, cR, cS, cT, bh, cU, cV, cW, e8, e9, bi, cX, bj, cY, cZ int32
	var A, c0, c1, c2, fa, S, c3, fb, c4, T, c5, c6, y, c7, c8, c9 int32
	var da, db, dc, aF, H, dd, de, df, U, fc, fd, V, I, dg, W, dh int32
	var di, dj, bk, dk, aG, dl, dm, fe, ff, fg, dn, do, dp, X, bl, dq int32
	var g, n, fh, fi, bm, fj, d, Y, dr, ds, dt, du, dv, fk, o, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, fl, fm, dG, dH, fn, fo, dI int32
	var dJ, fp, fq, J, bn, dK, fr, aH, dL, fs, aI, ft, dM, dN, dO, dP int32
	var dQ, dR, dS, w, fu, fv, fw, bo, dT, fx, z, bp, dU, dV, dW, fy int32
	var bq, dX, dY, Z, br, dZ, d0, d1, fz, bs, K, fA, d2, d3, d4, bt int32
	var bu, bv, bw, d5, fB, bx, d6, d7, fC, d8, d9, by, j, c, aJ, fD int32
	var fE, fF, ea, fG, fH, fI, aK, aq, eb, L, bz, fJ, fK, ar, ec, ed int32
	var ee, ef, eg, bA, as, N, at, eh, ei, r, ej, ek, fL, fM, fN, fO int32
	var bB, bC, el, fP, s, em, en, bD, eo, ep, eq, fQ, bE, er, es, aa int32
	var bF, et, eu, ev, fR, O, bG, fS, ew, ex, ey, t, ez, eA, fT, eB int32
	var fU, bH, bI, ab, eC, eD, fV, f, bJ, eE, eF, eG, fW, bK, eH, eI int32
	var ac, bL, eJ, eK, fX, P, bM, fY, eL, eM, eN, u, eO, eP, fZ, f0 int32
	var bN, bO, eQ, eR, f1, bP, bQ, eS, aL, eT, f2, bR, x int32
	var f3, f4 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = e0, e4, ff, fh, fn, fv, fw, fB, fE, fH, fJ, fM
	aM = 0
	eU = m.G0
	au = eU - 16
	m.G0 = au
	bS = *(*int32)(unsafe.Add(a, _consts[77]))
	if bS == aM {
		goto J
	}
	B = bS
K:
	if uint32(l0) <= 236 {
		goto L
	}
	if 4294967231 < uint32(l0) {
		e = -1
		goto c
	}
	cs = l0 + 19
	q = cs & -16
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	if E == 0 {
		e = q
		goto c
	}
	ct = 0 - q
	if uint32(l0) <= 16777196 {
		goto M
	}
	aj = 31
N:
	cw = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[79])))
	if cw == 0 {
		goto O
	}
	cx = 0
	if aj != 31 {
		goto P
	}
	cy = cx
Q:
	F = cw
	aY = cx
	aZ = ct
	a0 = q << (uint(cy) % 32)
	cz = aM
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a1 = e1&-8 - q
	if uint32(aZ) <= uint32(a1) {
		a2 = aZ
		a3 = cz
		goto n
	}
	if a1 != 0 {
		a2 = a1
		a3 = F
		goto n
	}
	cD = F
	cE = 0
	cF = F
S:
	ak = cD
	al = cE
	cG = cF
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aC = e3&-8 - q
	e4 = base.B2i32(uint32(aC) < uint32(al))
	if uint32(aC) < uint32(al) {
		goto U
	}
	bd = al
V:
	if uint32(aC) < uint32(al) {
		goto W
	}
	be = cG
X:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if cH != 0 {
		goto Y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bf = e5
Z:
	if bf != 0 {
		ak = bf
		al = bd
		cG = be
		goto T
	}
	k = bd
	i = be
aa:
	if i == 0 {
		e = q
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(e6-q) <= uint32(k) {
		e = q
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i != aD {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cJ != 0 {
		goto ac
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cK == 0 {
		goto ad
	}
	cL = cK
	cM = i + 16
ae:
	an = cL
	ao = cM
	G = an
	bg = ao
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cN != 0 {
		an = cN
		ao = G + 20
		G = an
		bg = ao
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cO != 0 {
		an = cO
		ao = G + 16
		G = an
		bg = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	t = G
p:
	if am == 0 {
		ab = E
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eA = ez << 2
	fT = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[79])))
	if fT == i {
		goto af
	}
	fU = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if i == fU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = t
ah:
	if t == 0 {
		ab = E
		goto h
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = am
	bH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bH != 0 {
		goto aj
	}
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bI == 0 {
		ab = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = t
	ab = E
h:
	if uint32(k) <= 15 {
		goto al
	}
	f = q + i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k | 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q | 3
	*(*int32)(unsafe.Add(a, uint32(k+f))) = k
	if uint32(k) <= 255 {
		goto am
	}
	if uint32(k) <= 16777215 {
		goto an
	}
	ac = 31
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bL = ac << 2
	eJ = int32(1) << (uint(ac) % 32)
	if ab&eJ == 0 {
		goto ap
	}
	if ac != 31 {
		goto aq
	}
	eK = 0
ar:
	fX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	P = fX
	bM = k << (uint(eK) % 32)
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fY&-8 == k {
		goto at
	}
	eL = P + int32(uint32(bM)>>29)&4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	if eM != 0 {
		P = eM
		bM = bM << 1
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(eL+16))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
i:
	x = i + 8
a:
	m.G0 = au + 16
	m.StepsLeft = b
	return x
J:
	bT = *(*int32)(unsafe.Add(a, _consts[81]))
	if bT == 0 {
		goto au
	}
	bX = bT
av:
	bY = 18821104
	*(*int32)(unsafe.Add(a, _consts[82])) = bY
	*(*int32)(unsafe.Add(a, _consts[83])) = bY
	*(*int32)(unsafe.Add(a, _consts[84])) = bX
	*(*int32)(unsafe.Add(a, _consts[85])) = -1
	aN = 53264
	*(*int32)(unsafe.Add(a, _consts[86])) = aN
	*(*int32)(unsafe.Add(a, _consts[87])) = aN
	*(*int32)(unsafe.Add(a, _consts[88])) = aN
	l = -256
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = l + 18820904
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))) = bZ
	b0 = l + 18820896
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))) = b0
	b1 = l + 18820912
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92]))) = bZ
	b2 = l + 18820920
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93]))) = b2
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))) = b2
	b3 = l + 32
	if b3 != 0 {
		l = b3
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 56
	eV = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = eV
	b4 = 18821112
	*(*int32)(unsafe.Add(a, _consts[77])) = b4
	*(*int32)(unsafe.Add(a, _consts[99])) = 53200
	*(*int32)(unsafe.Add(a, _consts[100])) = 53201
	B = b4
	goto K
au:
	bU = 65536
	*(*int32)(unsafe.Add(a, _consts[101])) = bU
	*(*int64)(unsafe.Add(a, _consts[102])) = -1
	*(*int32)(unsafe.Add(a, _consts[103])) = bU
	bV = (au+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[81])) = bV
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = bW
	*(*int32)(unsafe.Add(a, _consts[105])) = bW
	bX = bV
	goto av
l:
	if ag == 0 {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eP = eO << 2
	fZ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[79])))
	if fZ == h {
		goto ax
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if h == f0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
az:
	if u == 0 {
		goto j
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ag
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bN != 0 {
		goto aB
	}
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bO == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = u
j:
	if uint32(v) <= 15 {
		goto aD
	}
	bP = h + p
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = v | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(bP+v))) = v
	if C != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[106])) = bP
	*(*int32)(unsafe.Add(a, _consts[80])) = v
aG:
	x = h + 8
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	fC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fC + n
	d8 = -8
	d9 = 15
	by = g + (d8-g)&d9
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = e | 3
	j = bn + (d8-bn)&d9
	c = e + by
	aJ = j - c
	fD = *(*int32)(unsafe.Add(a, _consts[77]))
	if fD == j {
		goto aI
	}
	fG = *(*int32)(unsafe.Add(a, _consts[106]))
	if fG == j {
		goto aJ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aq&3 == 1 {
		goto aK
	}
	s = aJ
	em = aq
	en = j
aL:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = em & -2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 1
	if uint32(s) <= 255 {
		goto aM
	}
	if uint32(s) <= 16777215 {
		goto aN
	}
	aa = 31
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bF = aa << 2
	et = *(*int32)(unsafe.Add(a, _consts[78]))
	eu = int32(1) << (uint(aa) % 32)
	if et&eu == 0 {
		goto aP
	}
	if aa != 31 {
		goto aQ
	}
	ev = 0
aR:
	fR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
	O = fR
	bG = s << (uint(ev) % 32)
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fS&-8 == s {
		goto aT
	}
	ew = O + int32(uint32(bG)>>29)&4
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+16))
	if ex != 0 {
		O = ex
		bG = bG << 1
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ew+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
g:
	x = by + 8
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	x = 0
	goto a
e:
	fh = 18821032
	fi = *(*int32)(unsafe.Add(a, _consts[88]))
	bm = fi + n
	*(*int32)(unsafe.Add(a, _consts[88])) = bm
	fj = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(fj) < uint32(bm) {
		goto aU
	}
aV:
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	if d != 0 {
		goto aW
	}
	du = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(du) <= uint32(g) {
		goto aX
	}
	dv = 0
aY:
	if dv == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[86])) = n
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	*(*int32)(unsafe.Add(a, _consts[85])) = -1
	fk = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[84])) = fk
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	o = -256
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = o + 18820904
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89]))) = dw
	dx = o + 18820896
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79]))) = dx
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90]))) = dx
	dy = o + 18820912
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))) = dy
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))) = dw
	dz = o + 18820920
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))) = dy
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95]))) = dz
	dA = o + 32
	if dA != 0 {
		o = dA
		goto a1
	}
	dB = (-8 - g) & 15
	dC = g + dB
	dD = 56
	dE = n - dD
	dF = dE - dB
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dF | 1
	fl = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = fl
	*(*int32)(unsafe.Add(a, _consts[99])) = dF
	*(*int32)(unsafe.Add(a, _consts[77])) = dC
	*(*int32)(unsafe.Add(a, uint32(dE+g)+4)) = dD
m:
	d5 = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(d5) <= uint32(e) {
		goto d
	}
	fB = 18820624
	bx = *(*int32)(unsafe.Add(a, _consts[77]))
	d6 = bx + e
	d7 = d5 - e
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = d7 | 1
	*(*int32)(unsafe.Add(a, _consts[99])) = d7
	*(*int32)(unsafe.Add(a, _consts[77])) = d6
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = e | 3
	x = bx + 8
	goto a
q:
	if 2147483646 < uint32(A) {
		goto d
	}
	if A == 0 {
		goto a2
	}
	dn = 16
	do = int32(uint32(A) >> (uint(dn) % 32))
	if A-do<<(uint(dn)%32) != 0 {
		goto r
	}
	if A < 0 {
		goto r
	}
	dp = base.MemoryGrow(m, do)
	a = m.M
	if dp == -1 {
		goto a3
	}
	X = dp << 16
s:
	bl = base.MemorySize(m) << 16
	if X == -1 {
		goto d
	}
	if bl == -1 {
		goto d
	}
	if uint32(bl) <= uint32(X) {
		goto d
	}
	dq = bl - X
	if uint32(dq) <= uint32(e+56) {
		goto d
	}
	g = X
	n = dq
	goto e
b:
	ff = 18821044
	fg = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = fg | 4
	goto q
a4:
	if U != -1 {
		g = U
		n = H
		goto e
	}
	goto b
ad:
	t = 0
	goto p
a5:
	u = 0
	goto l
c:
	ap = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(e) <= uint32(ap) {
		goto a6
	}
	bh = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(e) < uint32(bh) {
		goto a7
	}
	cW = e + 71
	e8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if e8 != 0 {
		goto a8
	}
	bi = 65536
	*(*int32)(unsafe.Add(a, _consts[101])) = bi
	*(*int64)(unsafe.Add(a, _consts[102])) = -1
	*(*int32)(unsafe.Add(a, _consts[103])) = bi
	*(*int32)(unsafe.Add(a, _consts[81])) = (au+12)&-16 ^ 1431655768
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = cX
	*(*int32)(unsafe.Add(a, _consts[105])) = cX
	bj = bi
a9:
	cY = cW + bj
	cZ = 0 - bj
	A = cY & cZ
	if uint32(A) <= uint32(e) {
		goto ba
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[109]))
	if c0 == 0 {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[88]))
	c2 = c1 + A
	if base.B2i32(uint32(c1) < uint32(c2))&base.B2i32(uint32(c2) <= uint32(c0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	x = 0
	goto a
L:
	Q = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(l0) < 11 {
		goto bb
	}
	p = (l0 + 19) & 496
bc:
	b5 = 3
	av = int32(uint32(p) >> (uint(b5) % 32))
	aw = int32(uint32(Q) >> (uint(av) % 32))
	if aw&b5 != 0 {
		goto bd
	}
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(p) <= uint32(C) {
		e = p
		goto c
	}
	if aw != 0 {
		goto be
	}
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	if aU == 0 {
		e = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aU)<<2)+uint32(_consts[79])))
	eY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = aV
	v = eY&-8 - p
	h = aV
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if ch == 0 {
		goto bg
	}
	az = ch
bh:
	eZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = eZ&-8 - p
	e0 = base.B2i32(uint32(aA) < uint32(v))
	if uint32(aA) < uint32(v) {
		goto bi
	}
	cj = v
bj:
	if uint32(aA) < uint32(v) {
		goto bk
	}
	ck = h
bl:
	aW = az
	v = cj
	h = ck
	goto bf
bb:
	p = 16
	goto bc
bd:
	b6 = 1
	b7 = aw&b6 | av ^ b6
	ad = b7 << 3
	b8 = ad + 18820640
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[111])))
	aO = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if b8 == aO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[111]))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = b8
bn:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ad | 3
	b9 = ad + ax
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = eW | 1
	x = ax + 8
	goto a
bm:
	*(*int32)(unsafe.Add(a, _consts[110])) = Q & base.I32_rotl(int32(-2), b7)
	goto bn
be:
	ca = int32(2) << (uint(av) % 32)
	cb = base.I32_ctz(aw << (uint(av) % 32) & int32(int64(ca)|int64(0-ca)))
	ae = cb << 3
	cc = ae + 18820640
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[111])))
	aP = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cc == aP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[111]))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cc
	aQ = Q
bp:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p | 3
	aR = ae - p
	*(*int32)(unsafe.Add(a, uint32(af+ae))) = aR
	ce = af + p
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aR | 1
	if C != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, _consts[106])) = ce
	*(*int32)(unsafe.Add(a, _consts[80])) = aR
	x = af + 8
	goto a
bo:
	cd = Q & base.I32_rotl(int32(-2), cb)
	*(*int32)(unsafe.Add(a, _consts[110])) = cd
	aQ = cd
	goto bp
bq:
	aS = C & -8
	cf = aS + 18820640
	ay = *(*int32)(unsafe.Add(a, _consts[106]))
	cg = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if aQ&cg == 0 {
		goto bs
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[111])))
	aT = eX
bt:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[111]))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aT
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(cg) | int64(aQ))
	aT = cf
	goto bt
bu:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h != aB {
		goto bv
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cm != 0 {
		goto bw
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cn == 0 {
		goto a5
	}
	co = cn
	cp = h + 16
bx:
	ah = co
	ai = cp
	D = ah
	aX = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if cq != 0 {
		ah = cq
		ai = D + 20
		D = ah
		aX = ai
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cr != 0 {
		ah = cr
		ai = D + 16
		D = ah
		aX = ai
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	u = D
	goto l
bg:
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if ci == 0 {
		goto bu
	}
	az = ci
	goto bh
bi:
	cj = aA
	goto bj
bk:
	ck = az
	goto bl
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cl
	u = aB
	goto l
bw:
	co = cm
	cp = h + 20
	goto bx
M:
	cu = base.I32_clz(int32(uint32(cs) >> 8))
	cv = 1
	aj = int32(uint32(q)>>(uint(38-cu)%32))&cv - cu<<(uint(cv)%32) + 62
	goto N
v:
	if a7|a9 == 0 {
		goto by
	}
	bb = a7
	bc = a9
bz:
	if bb == 0 {
		k = a8
		i = bc
		goto aa
	}
	cD = bb
	cE = a8
	cF = bc
	goto S
O:
	a7 = 0
	a8 = ct
	a9 = aM
	goto v
P:
	cy = 25 - int32(uint32(aj)>>1)
	goto Q
bA:
	a7 = a6
	a8 = a2
	a9 = a3
	goto v
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(a0)>>29)&4)+16))
	if a4 == a5 {
		goto bB
	}
	cA = a4
bC:
	if a4 != 0 {
		goto bD
	}
	a6 = aY
bE:
	if a5 != 0 {
		F = a5
		aY = a6
		aZ = a2
		a0 = a0 << 1
		cz = a3
		goto R
	}
	goto bA
bB:
	cA = aY
	goto bC
bD:
	a6 = cA
	goto bE
by:
	ba = 0
	cB = int32(2) << (uint(aj) % 32)
	cC = int32(int64(cB)|int64(ba-cB)) & E
	if cC == ba {
		e = q
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cC)<<2)+uint32(_consts[79])))
	bb = e2
	bc = ba
	goto bz
U:
	bd = aC
	goto V
W:
	be = ak
	goto X
Y:
	bf = cH
	goto Z
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cI
	t = aD
	goto p
ac:
	cL = cJ
	cM = i + 20
	goto ae
a6:
	R = *(*int32)(unsafe.Add(a, _consts[106]))
	aE = ap - e
	if 16 <= uint32(aE) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap | 3
	cQ = ap + R
	e7 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = e7 | 1
	cR = 0
	cS = cR
	cT = cR
bG:
	*(*int32)(unsafe.Add(a, _consts[80])) = cS
	*(*int32)(unsafe.Add(a, _consts[106])) = cT
	x = R + 8
	goto a
bF:
	cP = R + e
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aE | 1
	*(*int32)(unsafe.Add(a, uint32(ap+R))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e | 3
	cS = aE
	cT = cP
	goto bG
a7:
	cU = e + B
	cV = bh - e
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cV | 1
	*(*int32)(unsafe.Add(a, _consts[77])) = cU
	*(*int32)(unsafe.Add(a, _consts[99])) = cV
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e | 3
	x = B + 8
	goto a
a8:
	e9 = *(*int32)(unsafe.Add(a, _consts[101]))
	bj = e9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	x = 0
	goto a
t:
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if fa&4 != 0 {
		goto q
	}
	if B != 0 {
		goto bH
	}
bI:
	T = base.MemorySize(m) << 16
	if T == -1 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[103]))
	c6 = c5 - 1
	if c6&T != 0 {
		goto bJ
	}
	y = A
bK:
	if uint32(y) <= uint32(e) {
		goto b
	}
	if 2147483646 < uint32(y) {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[109]))
	if c7 != 0 {
		goto bL
	}
bM:
	if y == 0 {
		goto bN
	}
	da = 16
	db = int32(uint32(y) >> (uint(da) % 32))
	if y-db<<(uint(da)%32) != 0 {
		goto w
	}
	if y < 0 {
		goto w
	}
	dc = base.MemoryGrow(m, db)
	a = m.M
	if dc == -1 {
		goto bO
	}
	aF = dc << 16
x:
	if aF != T {
		V = aF
		I = y
		goto y
	}
	g = T
	n = y
	goto e
y:
	if uint32(e+72) <= uint32(I) {
		goto z
	}
	if V == -1 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, _consts[101]))
	W = (dg + (cW - I)) & (0 - dg)
	if 2147483646 < uint32(W) {
		goto bP
	}
	if W == 0 {
		goto bQ
	}
	dh = 16
	di = int32(uint32(W) >> (uint(dh) % 32))
	if W-di<<(uint(dh)%32) != 0 {
		goto A
	}
	if W < 0 {
		goto A
	}
	dj = base.MemoryGrow(m, di)
	a = m.M
	if dj == -1 {
		goto bR
	}
	bk = dj << 16
B:
	if bk != -1 {
		goto bS
	}
	dk = 0
	aG = dk - I
	if aG == dk {
		goto C
	}
	dl = 16
	dm = int32(uint32(aG) >> (uint(dl) % 32))
	if aG-dm<<(uint(dl)%32) != 0 {
		goto D
	}
	if aG < 0 {
		goto D
	}
	fe = base.MemoryGrow(m, dm)
	a = m.M
	if fe == -1 {
		goto bT
	}
C:
	goto b
bU:
	H = (cY - bh) & cZ
	if 2147483646 < uint32(H) {
		goto b
	}
	if H == 0 {
		goto bV
	}
	dd = 16
	de = int32(uint32(H) >> (uint(dd) % 32))
	if H-de<<(uint(dd)%32) != 0 {
		goto E
	}
	if H < 0 {
		goto E
	}
	df = base.MemoryGrow(m, de)
	a = m.M
	if df == -1 {
		goto bW
	}
	U = df << 16
F:
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	fd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if U == fc+fd {
		goto a4
	}
	V = U
	I = H
	goto y
bH:
	S = 18821048
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c3) <= uint32(B) {
		goto bY
	}
bZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c4 != 0 {
		S = c4
		goto bX
	}
	goto bI
bY:
	fb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(B) < uint32(c3+fb) {
		goto bU
	}
	goto bZ
bJ:
	y = A - T + (c6+T)&(0-c5)
	goto bK
bL:
	c8 = *(*int32)(unsafe.Add(a, _consts[88]))
	c9 = c8 + y
	if uint32(c9) <= uint32(c8) {
		goto b
	}
	if uint32(c7) < uint32(c9) {
		goto b
	}
	goto bM
bN:
	aF = base.MemorySize(m) << 16
	goto x
w:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	aF = -1
	goto x
bV:
	U = base.MemorySize(m) << 16
	goto F
E:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	U = -1
	goto F
z:
	if V != -1 {
		g = V
		n = I
		goto e
	}
	goto b
bP:
	g = V
	n = I
	goto e
bQ:
	bk = base.MemorySize(m) << 16
	goto B
A:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	bk = -1
	goto B
bS:
	g = V
	n = W + I
	goto e
D:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	goto C
a2:
	X = base.MemorySize(m) << 16
	goto s
r:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[107])) = 48
	X = -1
	goto s
aU:
	*(*int32)(unsafe.Add(a, _consts[87])) = bm
	goto aV
k:
	fq = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(g) < uint32(fq) {
		goto b0
	}
b1:
	J = 18821048
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if g+n != bn {
		goto b3
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if fr&8 == 0 {
		goto aH
	}
b4:
	aH = 18821048
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(dL) <= uint32(d) {
		goto b6
	}
b7:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = ft
	goto b5
b8:
	if uint32(g) <= uint32(d) {
		goto k
	}
	if uint32(d) < uint32(dr) {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fm&8 != 0 {
		goto k
	}
	dG = (-8 - d) & 15
	dH = d + dG
	fn = 18820612
	fo = *(*int32)(unsafe.Add(a, _consts[99]))
	dI = fo + n
	dJ = dI - dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dJ | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ds + n
	fp = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = fp
	*(*int32)(unsafe.Add(a, _consts[99])) = dJ
	*(*int32)(unsafe.Add(a, _consts[77])) = dH
	*(*int32)(unsafe.Add(a, uint32(d+dI)+4)) = 56
	goto m
aW:
	Y = 18821048
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if g == dr+ds {
		goto b8
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dt != 0 {
		Y = dt
		goto b9
	}
	goto k
aX:
	dv = du
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	goto a0
b0:
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	goto b1
b3:
	dK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dK != 0 {
		J = dK
		goto b2
	}
	goto b4
ca:
	dM = 15
	dN = (-8 - g) & dM
	dO = g + dN
	dP = 56
	dQ = n - dP
	dR = dQ - dN
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dR | 1
	*(*int32)(unsafe.Add(a, uint32(g+dQ)+4)) = dP
	dS = aI + (55-aI)&dM - 63
	if uint32(dS) < uint32(d+16) {
		goto cb
	}
	w = dS
cc:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 35
	fu = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = fu
	*(*int32)(unsafe.Add(a, _consts[99])) = dR
	*(*int32)(unsafe.Add(a, _consts[77])) = dO
	fv = 18821056
	f3 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = f3
	fw = 18821048
	f4 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = f4
	*(*int32)(unsafe.Add(a, _consts[112])) = w + 8
	*(*int32)(unsafe.Add(a, _consts[86])) = n
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	bo = w + 36
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 7
	dT = bo + 4
	if uint32(dT) < uint32(aI) {
		bo = dT
		goto cd
	}
	if d == w {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fx & -2
	z = w - d
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z | 1
	if uint32(z) <= 255 {
		goto ce
	}
	if uint32(z) <= 16777215 {
		goto cf
	}
	Z = 31
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	br = Z << 2
	dZ = *(*int32)(unsafe.Add(a, _consts[78]))
	d0 = int32(1) << (uint(Z) % 32)
	if dZ&d0 == 0 {
		goto ch
	}
	if Z != 31 {
		goto ci
	}
	d1 = 0
cj:
	fz = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[79])))
	bs = z << (uint(d1) % 32)
	K = fz
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if fA&-8 == z {
		goto cl
	}
	d2 = K + int32(uint32(bs)>>29)&4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	if d3 != 0 {
		bs = bs << 1
		K = d3
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d2+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
cm:
	bt = d
	bu = d
	bv = 8
	bw = 12
G:
	*(*int32)(unsafe.Add(a, uint32(bw+d))) = bt
	*(*int32)(unsafe.Add(a, uint32(d+bv))) = bu
	goto m
b6:
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dL + fs
	if uint32(d) < uint32(aI) {
		goto ca
	}
	goto b7
cb:
	w = d
	goto cc
ce:
	bp = z & 248
	dU = bp + 18820640
	dV = *(*int32)(unsafe.Add(a, _consts[110]))
	dW = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if dV&dW == 0 {
		goto cn
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[111])))
	bq = fy
co:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[111]))) = d
	bt = bq
	bu = dU
	bv = 12
	bw = 8
	goto G
cn:
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(dV) | int64(dW))
	bq = dU
	goto co
cf:
	dX = base.I32_clz(int32(uint32(z) >> 8))
	dY = 1
	Z = int32(uint32(z)>>(uint(38-dX)%32))&dY | dX<<(uint(dY)%32) ^ 62
	goto cg
cl:
	d4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d4
	bt = K
	bu = 0
	bv = 24
	bw = 12
	goto G
ch:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[79]))) = d
	*(*int32)(unsafe.Add(a, _consts[78])) = int32(int64(dZ) | int64(d0))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br + 18820904
	goto cm
ci:
	d1 = 25 - int32(uint32(Z)>>1)
	goto cj
aI:
	*(*int32)(unsafe.Add(a, _consts[77])) = c
	fE = 18820612
	fF = *(*int32)(unsafe.Add(a, _consts[99]))
	ea = fF + aJ
	*(*int32)(unsafe.Add(a, _consts[99])) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ea | 1
	goto g
aJ:
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	fH = 18820608
	fI = *(*int32)(unsafe.Add(a, _consts[80]))
	aK = fI + aJ
	*(*int32)(unsafe.Add(a, _consts[80])) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK | 1
	*(*int32)(unsafe.Add(a, uint32(c+aK))) = aK
	goto g
aK:
	eb = aq & -8
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aq) <= 255 {
		goto cp
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if L != j {
		goto cq
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ed != 0 {
		goto cr
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ee == 0 {
		goto cs
	}
	ef = ee
	eg = j + 16
ct:
	as = eg
	at = ef
	bA = as
	N = at
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eh != 0 {
		as = N + 20
		at = eh
		bA = as
		N = at
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ei != 0 {
		as = N + 16
		at = ei
		bA = as
		N = at
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	r = N
I:
	if ar == 0 {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ek = ej << 2
	fL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[79])))
	if fL == j {
		goto cu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if j == fO {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = r
cw:
	if r == 0 {
		goto f
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bB != 0 {
		goto cy
	}
cz:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bC == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = r
f:
	el = j + eb
	fP = *(*int32)(unsafe.Add(a, uint32(el)+4))
	s = aJ + eb
	em = fP
	en = el
	goto aL
cp:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bz != L {
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = bz
		*(*int32)(unsafe.Add(a, uint32(bz)+12)) = L
		goto f
	}
	fJ = 18820600
	fK = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = fK & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto f
cq:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ec
	r = L
	goto I
cs:
	r = 0
	goto I
cr:
	ef = ed
	eg = j + 20
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[79]))) = r
	if r != 0 {
		goto cx
	}
	fM = 18820604
	fN = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fN & base.I32_rotl(int32(-2), ej)
	goto f
cv:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = r
	goto cw
cy:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = r
	goto cz
aM:
	bD = s & 248
	eo = bD + 18820640
	ep = *(*int32)(unsafe.Add(a, _consts[110]))
	eq = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if ep&eq == 0 {
		goto cA
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[111])))
	bE = fQ
cB:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[111]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	goto g
cA:
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(eq) | int64(ep))
	bE = eo
	goto cB
aN:
	er = base.I32_clz(int32(uint32(s) >> 8))
	es = 1
	aa = int32(uint32(s)>>(uint(38-er)%32))&es | er<<(uint(es)%32) ^ 62
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79]))) = c
	*(*int32)(unsafe.Add(a, _consts[78])) = int32(int64(et) | int64(eu))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + 18820904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto g
aQ:
	ev = 25 - int32(uint32(aa)>>1)
	goto aR
aT:
	ey = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[79]))) = t
	if t != 0 {
		goto ai
	}
	eB = E & base.I32_rotl(int32(-2), ez)
	*(*int32)(unsafe.Add(a, _consts[78])) = eB
	ab = eB
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = t
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = t
	goto ak
al:
	eC = k | q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eC | 3
	eD = eC + i
	fV = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = fV | 1
	goto i
am:
	bJ = k & 248
	eE = bJ + 18820640
	eF = *(*int32)(unsafe.Add(a, _consts[110]))
	eG = int32(1) << (uint(int32(uint32(k)>>3)) % 32)
	if eF&eG == 0 {
		goto cC
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[111])))
	bK = fW
cD:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[111]))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bK
	goto i
cC:
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(eG) | int64(eF))
	bK = eE
	goto cD
an:
	eH = base.I32_clz(int32(uint32(k) >> 8))
	eI = 1
	ac = int32(uint32(k)>>(uint(38-eH)%32))&eI | eH<<(uint(eI)%32) ^ 62
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79]))) = f
	*(*int32)(unsafe.Add(a, _consts[78])) = int32(int64(eJ) | int64(ab))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bL + 18820904
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	goto i
aq:
	eK = 25 - int32(uint32(ac)>>1)
	goto ar
at:
	eN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eN
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[79]))) = u
	if u != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = aU & base.I32_rotl(int32(-2), eO)
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = u
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = u
	goto aC
aD:
	eQ = v | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eQ | 3
	eR = eQ + h
	f1 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = f1 | 1
	goto aG
aE:
	bQ = C & -8
	eS = bQ + 18820640
	aL = *(*int32)(unsafe.Add(a, _consts[106]))
	eT = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if eT&Q == 0 {
		goto cE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[111])))
	bR = f2
cF:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[111]))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bR
	goto aF
cE:
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(int64(eT) | int64(Q))
	bR = eS
	goto cF
}
