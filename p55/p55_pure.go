package p55

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p45"
	"math"
	"unsafe"
)

func Fn307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, kA, kB, kC, kD, kE, ai, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, X, c, bE, bF, dx, U, bG, hK, hL, D, ab, R, kR int32
	var kS, kT, kU, kV, kW, kX, u, kY, kZ, hM, t, dy, k0, hN, dz, k1 int32
	var hO, hP, e4, aV, aJ, dA, k2, bH, hQ, e5, e6, e7, k3, hR, k4, k5 int32
	var a6, hS, k6, hT, k7, a7, hU, k8, hV, a8, k9, hW, la, e8, hX, bI int32
	var bJ, aK, aL, w, lb, hY, lc, dB, e9, ld, hZ, le, lf, ac, h0, lg int32
	var fa, h1, lh, h2, li, h3, lj, lk, dC, dD, ll, h4, lm, ln, a9, lo int32
	var lp, lq, fb, lr, ls, dE, ba, bb, aW, lt, lu, lv, dF, lw, fc, dG int32
	var lx, dH, ly, lz, lA, lB, lC, dI, lD, lE, lF, h5, h6, h7, lG, lH int32
	var lI, lJ, lK, lL, lM, fd, lN, lO, fe, h8, lP, dJ, dK, ff, lQ, h9 int32
	var lR, lS, aM, lT, fg, lU, lV, lW, ia, lX, lY, ib, ic, id, lZ, l2 int32
	var l3, l4, l5, l6, dL, l7, l8, l9, ie, ma, fh, mb, ig, ih, ii, ij int32
	var ik, mc, il, im, dM, in, io, fi, md, me, mf, mg, ip, iq, ir, fj int32
	var aq, al, bc, am, mh, dN, mi, is, it, iu, mj, dO, bK, mk, iv, ml int32
	var mm, mn, fk, mo, dP, mp, iw, mq, mr, ix, dQ, bd, bL, ms, mt, aX int32
	var mu, iy, mv, mw, aN, mx, dR, my, iz, mz, mA, au, mB, mC, bM, mD int32
	var iA, mE, mF, mG, fl, mH, aO, mI, iB, mJ, mK, be, mL, mM, aY, iC int32
	var iD, iE, iF, iG, P, iH, iI, dS, dT, bN, iJ, L, mN, mO, fm, iK int32
	var iL, dU, bO, y, mP, mQ, mR, mS, iM, mT, mU, iN, bP, E, mV, mW int32
	var iO, iP, dV, bQ, mX, mY, mZ, m0, iQ, m1, m2, iR, bR, N, m3, iS int32
	var iT, iU, m4, iV, dW, x, bS, m5, m6, m7, m8, iW, m9, na, iX, fn int32
	var Q, nb, nc, fo, nd, dX, aj, ne, iY, nf, ng, nh, ni, nj, fp, nk int32
	var nl, ad, iZ, nm, nn, no, np, nq, nr, ns, bf, nt, fq, nu, nv, i0 int32
	var i1, fr, nw, i2, nx, ny, i3, nz, nA, bg, nB, nC, i4, nD, nE, nF int32
	var nG, nH, nI, nJ, nK, nL, i5, nM, nN, i6, nO, bT, bU, nP, nQ, nR int32
	var nS, nT, nU, fs, nV, nW, nX, nY, nZ, n0, i7, i8, n1, n2, n3, dY int32
	var n4, n5, i9, n6, ja, n7, dZ, n8, jb, n9, oa, d0, ob, oc, d1, bh int32
	var od, jc, oe, of, d2, og, jd, je, ft, oh, jf, jg, jh, bi, oi, oj int32
	var ji, jj, jk, jl, fu, ok, d3, fv, ol, om, on, bj, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, oo, op, oq, d4, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, or, os, ot, d5, b4, b5, b6, b7, b8, b9, ca, cb, cc, ou int32
	var ov, d6, ow, ox, oy, d7, cd, ce, cf, cg, ch, ci, cj, ck, cl, oz int32
	var oA, d8, oB, oC, oD, jm, fF, fG, fH, fI, fJ, fK, fL, fM, fN, oE int32
	var oF, d9, oG, oH, oI, jn, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, oJ, oK, ea, oL, oM, oN, jo, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, oO, oP, eb, oQ, oR, oS, ec, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, oT, oU, ed, oV, oW, oX, ee, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, oY, oZ, ef, o0, o1 int32
	var o2, cK, cL, eg, bk, cM, cN, cO, cP, aZ, cQ, cR, cS, cT, o3, eh int32
	var o4, jp, o5, o6, jq, F, G, jr, js, av, H, gc, v, I, gd, A int32
	var B, a0, o7, bl, bm, o8, jt, o9, pa, aP, pb, pc, cU, pd, ju, pe int32
	var pf, pg, ge, ph, aQ, pi, jv, pj, pk, an, pl, ei, pm, ej, pn, jw int32
	var po, pp, jx, C, pq, gf, pr, bn, jy, jz, gg, ek, gh, ps, jA, pt int32
	var pu, jB, el, jC, aw, pv, pw, cV, px, jD, py, pz, pA, gi, pB, em int32
	var pC, jE, pD, pE, ao, pF, jF, gj, V, pG, jG, pH, en, cW, pI, jH int32
	var pJ, pK, eo, pL, jI, gk, gl, pM, cX, pN, pO, pP, pQ, pR, cY, pS int32
	var pT, pU, pV, pW, cZ, bo, jJ, jK, gm, pX, pY, pZ, p0, p1, p2, p3 int32
	var ep, p4, p5, jL, p6, p7, gn, aR, p8, eq, p9, jM, qa, qb, er, qc int32
	var qd, es, qe, qf, jN, qg, gp, qh, qi, qj, gq, gr, gs, qk, jO, ql int32
	var qm, qn, gt, gu, gv, gw, gx, qo, qp, qq, qr, qs, qt, c0, qu, qv int32
	var qw, qx, gy, gz, qy, et, ar, qz, qA, qB, eu, qC, qD, qE, qF, jP int32
	var ae, qG, bp, qH, qI, qJ, qK, jQ, ax, qL, jR, qM, qN, qO, qP, qQ int32
	var gA, qR, qS, af, jS, qT, qU, qV, qW, qX, qY, qZ, bq, q0, gB, q1 int32
	var q2, jT, jU, gC, q3, jV, q4, q5, jW, q6, q7, br, q8, q9, jX, ra int32
	var rb, rc, rd, re, rf, rg, rh, ri, jY, rj, rk, jZ, rl, c1, c2, rm int32
	var rn, ro, rp, rq, rr, gD, rs, rt, ru, rv, rw, gE, rx, j0, ev, ry int32
	var j1, rz, rA, ew, rB, rC, ex, c3, rD, j2, rE, rF, ey, rG, j3, j4 int32
	var bs, rH, ez, rI, gF, rJ, c4, rK, rL, rM, rN, rO, c5, rP, rQ, rR int32
	var rS, rT, c6, bt, j5, j6, gG, rU, rV, rW, rX, rY, rZ, r0, eA, r1 int32
	var r2, j7, r3, r4, gH, aS, r5, eB, r6, j8, r7, r8, eC, r9, sa, eD int32
	var sb, sc, j9, sd, gI, se, sf, sg, gJ, gK, gL, sh, ka, si, sj, sk int32
	var gM, gN, gO, gP, gQ, sl, sm, sn, so, sp, sq, c7, sr, ss, st, su int32
	var c8, sv, kb, kc, kd, ke, gR, gS, sw, c9, sx, sy, sz, sA, sB, da int32
	var sC, sD, sE, sF, sG, db, bu, kf, kg, gT, sH, sI, sJ, sK, sL, sM int32
	var sN, eE, sO, sP, kh, sQ, sR, gU, aT, sS, eF, sT, ki, sU, sV, eG int32
	var sW, sX, eH, sY, sZ, kj, s0, gV, s1, s2, s3, gW, gX, gY, s4, kk int32
	var s5, s6, s7, gZ, g0, g1, g2, g3, s8, s9, ta, tb, tc, td, dc, te int32
	var tf, tg, th, ti, ag, ay, dd, S, bv, aA, as, aB, Y, T, aC, aD int32
	var aE, tj, tk, eI, tl, g4, tm, tn, g5, kl, eJ, km, to, kn, de, tp int32
	var tq, ko, kp, tr, eK, g6, ts, kq, tt, tu, kr, g7, aU, tv, ks, aH int32
	var tw, tx, ty, a1, eL, bw, tz, g8, g9, tA, tB, eM, tC, tD, bx, aa int32
	var by, tE, aI, tF, tG, tH, a2, a3, df, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, aF, ha, hb, eN, hc, hd, tQ, tR, dg, dh, bz, bA, bB, tS, tT int32
	var tU, tV, kt, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, tW int32
	var tX, eO, tY, tZ, t0, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, t1, t2, hq, t3, t4, t5, d, e, f, g, h, i, j, k int32
	var l, n, o, p, q, t6, t7, t8, t9, ua, ub, ak, uc, ud, ue int32
	var ku, uf, ug, z, Z, uh, di, ui, hr, kv, kw, ap, O, uj, a4, uk float64
	var ul, hs, ht, um, hu, hv, kx, un, dj, bC, J, dk, dl, hw, hx, dm float64
	var dn, do, dp, hy, hz, hA, hB, hC, hD, dq, dr, ds, dt, du, dv, ah float64
	var K, uo, a5, up, uq, hE, hF, ur, hG, hH, ky, us, dw, bD, W, kz float64
	var az, aG, hI, hJ, e2, e3, r, s float64
	_, _, _ = ql, si, s5
	at = 0
	ku = float64(0)
	kA = m.G1
	if kA == 2 {
		goto O
	}
	X = l0
	c = l1
	bE = at
	bF = at
	dx = at
	U = at
	bG = at
	hK = at
	hL = at
	D = at
	ab = at
	R = at
	z = ku
	Z = ku
P:
	kR = m.G1
	if kR == 2 {
		goto Q
	}
	u = at
R:
	kY = m.G1
	if kY == 0 {
		goto S
	}
	t = hK
	dy = hL
T:
	k0 = m.G1
	if k0 == 0 {
		goto U
	}
	e4 = bF
	aV = dx
	aJ = bG
	dA = dy
V:
	k2 = m.G1
	if k2 == 0 {
		goto W
	}
	e6 = bE
	e7 = e4
X:
	k3 = m.G1
	hR = 0
	if base.B2i32(k3 == hR)|base.B2i32(u == hR) != 0 {
		goto Y
	}
Z:
	k5 = m.G1
	if k5 == 0 {
		goto aa
	}
	a6 = e6
	hS = e7
ab:
	k6 = m.G1
	if k6 == 0 {
		goto ac
	}
	bI = a6
	bJ = hS
	aK = aV
	aL = aJ
	w = dA
ad:
	lb = m.G1
	if lb == 0 {
		goto ae
	}
	dB = X
	e9 = bJ
af:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(u == 1) != 0 {
		goto ag
	}
ah:
	lf = m.G1
	if lf == 0 {
		goto ai
	}
	ac = dB
	h0 = e9
aj:
	lg = m.G1
	if lg == 0 {
		goto ak
	}
	dC = bI
	dD = h0
al:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(u == 2) != 0 {
		goto am
	}
	a9 = dD
an:
	lo = m.G1
	if lo == 0 {
		goto ao
	}
	dE = dC
	ba = aK
	bb = aL
	aW = ab
ap:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(u == 3) != 0 {
		goto aq
	}
	dF = dE
ar:
	lw = m.G1
	if lw == 0 {
		goto as
	}
	dG = dF
	di = Z
at:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(u == 4) != 0 {
		goto au
	}
	fh = aW
av:
	mb = m.G1
	if mb == 0 {
		fj = dG
		aq = a9
		al = ba
		bc = bb
		am = fh
		ap = di
		goto z
	}
	ig = dG
	ih = a9
	ii = ba
	ij = bb
	ik = fh
	kv = di
aw:
	mc = m.G1
	if mc != 0 {
		goto ax
	}
	il = c + 16
ay:
	im = ig
	dM = ih
	in = ij
	io = ik
	kw = kv
	fi = il
az:
	md = m.G1
	if md == 0 {
		goto aA
	}
	ip = dM
	iq = fi
	ir = io
aB:
	fj = im
	aq = ip
	al = iq
	bc = in
	am = ir
	ap = kw
z:
	mh = m.G1
	if mh != 0 {
		goto aC
	}
	dN = base.B2i32(aq == 0)
aD:
	mi = m.G1
	if mi == 0 {
		goto aE
	}
	dO = dN
	bK = bc
aF:
	mk = m.G1
	if bK != 0 {
		goto aG
	}
	iv = 1
aH:
	if iv != 0 {
		goto aI
	}
	dP = bK
aJ:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(u == 6) != 0 {
		goto aK
	}
	ix = aq
aL:
	dQ = dO
	bd = ix
	bL = dP
l:
	ms = m.G1
	if ms == 0 {
		goto aM
	}
	aX = dQ
aN:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(u == 7) != 0 {
		goto aO
	}
	aN = bL
aP:
	mx = m.G1
	if mx == 0 {
		goto aQ
	}
	dR = bd
aR:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(u == 8) != 0 {
		goto aS
	}
	au = dR
aT:
	mB = m.G1
	if mB == 0 {
		goto aU
	}
	bM = U
aV:
	mD = m.G1
	if bM != 0 {
		goto aW
	}
	iA = 1
aX:
	if iA != 0 {
		goto aY
	}
	aO = bM
aZ:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(u == 10) != 0 {
		goto a0
	}
	be = R
a1:
	mL = m.G1
	if mL == 0 {
		goto a2
	}
	P = ac
	iH = aX
	iI = au
	dS = al
	dT = aO
	bN = aN
	iJ = am
	L = be
	O = ap
a3:
	mN = m.G1
	if mN == 0 {
		goto a4
	}
	dU = iH
	bO = iI
	y = iJ
a5:
	mP = m.G1
	if mP|dU == 0 {
		goto a6
	}
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(u == 11) != 0 {
		goto a7
	}
	iM = D
a8:
	mT = m.G1
	if mT == 0 {
		goto a9
	}
	iN = dS
ba:
	bP = iN
	E = iM
bb:
	mV = m.G1
	if mV == 0 {
		goto bc
	}
	dV = dU
	bQ = bO
bd:
	mX = m.G1
	if mX|dV == 0 {
		goto be
	}
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(u == 12) != 0 {
		goto bf
	}
	iQ = bN
bg:
	m1 = m.G1
	if m1 == 0 {
		goto bh
	}
	iR = bP
bi:
	bR = iR
	N = iQ
bj:
	m3 = m.G1
	if m3 == 0 {
		goto bk
	}
	dW = dV
	x = bQ
	bS = dT
bl:
	m5 = m.G1
	if m5|dW == 0 {
		goto bm
	}
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(u == 13) != 0 {
		goto bn
	}
	iW = bS
bo:
	m9 = m.G1
	if m9 == 0 {
		goto bp
	}
	iX = bR
bq:
	fn = iX
	Q = iW
br:
	nb = m.G1
	if nb == 0 {
		goto bs
	}
	dX = dW
	aj = fn
bt:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(u == 14) != 0 {
		goto bu
	}
	J = z
bv:
	nZ = m.G1
	if nZ == 0 {
		goto bw
	}
	dY = dX
bx:
	n4 = m.G1
	if n4 == 0 {
		goto by
	}
	dZ = dY
bz:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(u == 15) != 0 {
		goto bA
	}
	d0 = dZ
bB:
	ob = m.G1
	if ob == 0 {
		goto bC
	}
	d1 = d0
	bh = aj
bD:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(u == 16) != 0 {
		goto bE
	}
	d2 = d1
bF:
	og = m.G1
	if og == 0 {
		goto bG
	}
	je = d2
	ft = bh
bH:
	oh = m.G1
	if oh == 0 {
		goto bI
	}
	jg = je
bJ:
	jh = jg
	bi = ft
bK:
	oi = m.G1
	if oi == 0 {
		goto bL
	}
	d3 = P
	fv = jh
bM:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(u == 17) != 0 {
		goto bN
	}
bO:
	on = m.G1
	if on == 0 {
		goto bP
	}
	bj = d3
	bV = fv
	bW = x
	bX = bi
	bY = Q
	bZ = N
	b0 = w
	b1 = E
	b2 = y
	b3 = L
	dk = J
	dl = O
m:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(u == 18) != 0 {
		goto bQ
	}
bR:
	oq = m.G1
	if oq == 0 {
		goto bS
	}
	d4 = bj
	fw = bV
	fx = bW
	fy = bX
	fz = bY
	fA = bZ
	fB = b0
	fC = b1
	fD = b2
	fE = b3
	hw = dk
	hx = dl
bT:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(u == 19) != 0 {
		goto bU
	}
bV:
	ot = m.G1
	if ot == 0 {
		goto bW
	}
	d5 = d4
	b4 = fw
	b5 = fx
	b6 = fy
	b7 = fz
	b8 = fA
	b9 = fB
	ca = fC
	cb = fD
	cc = fE
	dm = hw
	dn = hx
n:
	ou = m.G1
	if ou == 0 {
		goto bX
	}
	d6 = d5
bY:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(u == 20) != 0 {
		goto bZ
	}
b0:
	oy = m.G1
	if oy == 0 {
		goto b1
	}
	d7 = d6
	cd = b4
	ce = b5
	cf = b6
	cg = b7
	ch = b8
	ci = b9
	cj = ca
	ck = cb
	cl = cc
	do = dm
	dp = dn
o:
	oz = m.G1
	if oz == 0 {
		goto b2
	}
	d8 = d7
b3:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(u == 21) != 0 {
		goto b4
	}
b5:
	oD = m.G1
	if oD == 0 {
		goto b6
	}
	jm = d8
	fF = cd
	fG = ce
	fH = cf
	fI = cg
	fJ = ch
	fK = ci
	fL = cj
	fM = ck
	fN = cl
	hy = do
	hz = dp
b7:
	oE = m.G1
	if oE == 0 {
		goto b8
	}
	d9 = jm
b9:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(u == 22) != 0 {
		goto ca
	}
cb:
	oI = m.G1
	if oI == 0 {
		goto cc
	}
	jn = d9
	fO = c
	fP = fF
	fQ = fG
	fR = fH
	fS = u
	fT = fI
	fU = fJ
	fV = t
	fW = fK
	fX = fL
	fY = fM
	fZ = fN
	hA = hy
	hB = hz
cd:
	oJ = m.G1
	if oJ == 0 {
		goto ce
	}
	ea = jn
cf:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(fS == 23) != 0 {
		goto cg
	}
ch:
	oN = m.G1
	if oN == 0 {
		goto ci
	}
	jo = ea
	f0 = fO
	f1 = fP
	f2 = fQ
	f3 = fR
	f4 = fS
	f5 = fT
	f6 = fU
	f7 = fV
	f8 = fW
	f9 = fX
	ga = fY
	gb = fZ
	hC = hA
	hD = hB
cj:
	oO = m.G1
	if oO == 0 {
		goto ck
	}
	eb = jo
cl:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(f4 == 24) != 0 {
		goto cm
	}
cn:
	oS = m.G1
	if oS == 0 {
		goto co
	}
	ec = eb
	cm = f0
	cn = f1
	co = f2
	cp = f3
	cq = f4
	cr = f5
	cs = f6
	ct = f7
	cu = f8
	cv = f9
	cw = ga
	cx = gb
	dq = hC
	dr = hD
p:
	oT = m.G1
	if oT == 0 {
		goto cp
	}
	ed = ec
cq:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(cq == 25) != 0 {
		goto cr
	}
cs:
	oX = m.G1
	if oX == 0 {
		goto ct
	}
	ee = ed
	cy = cm
	cz = cn
	cA = co
	cB = cp
	cC = cq
	cD = cr
	cE = cs
	cF = ct
	cG = cu
	cH = cv
	cI = cw
	cJ = cx
	ds = dq
	dt = dr
q:
	oY = m.G1
	if oY == 0 {
		goto cu
	}
	ef = ee
cv:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(cC == 26) != 0 {
		goto cw
	}
cx:
	o2 = m.G1
	if o2 == 0 {
		goto cy
	}
	cK = ef
	cL = cy
	eg = cz
	bk = cA
	cM = cB
	cN = cC
	cO = cD
	cP = cE
	aZ = cF
	cQ = cG
	cR = cH
	cS = cI
	cT = cJ
	du = ds
	dv = dt
r:
	o3 = m.G1
	if o3 == 0 {
		goto cz
	}
	eh = eg
cA:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(cN == 27) != 0 {
		goto cB
	}
	jq = cP
cC:
	F = cK
	G = cL
	jr = eh
	js = bk
	av = cM
	H = cN
	gc = cO
	v = aZ
	I = cQ
	gd = cR
	A = cS
	B = cT
	ah = du
	K = dv
	a0 = jq
cD:
	o7 = m.G1
	if o7 == 0 {
		goto cE
	}
	bl = jr
	bm = js
cF:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(H == 28) != 0 {
		goto cG
	}
	aP = gc
cH:
	pb = m.G1
	if pb == 0 {
		goto cI
	}
	cU = gd
cJ:
	pd = m.G1
	if cU != 0 {
		goto cK
	}
	ju = 1
cL:
	if ju != 0 {
		goto cM
	}
	aQ = cU
cN:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(H == 30) != 0 {
		goto cO
	}
	an = a0
cP:
	pl = m.G1
	if pl != 0 {
		goto cQ
	}
	ei = base.B2i32(aP == 1)
cR:
	pm = m.G1
	if pm == 0 {
		goto cS
	}
	ej = bm
cT:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(H == 31) != 0 {
		goto cU
	}
	jx = ej
cV:
	C = jx
cW:
	pq = m.G1
	if pq != 0 {
		goto cX
	}
	gf = base.B2i32(av&1 == 0)
cY:
	pr = m.G1
	if pr == 0 {
		goto cZ
	}
	ek = gf
	gh = aP
c0:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(H == 32) != 0 {
		goto c1
	}
	jB = av
c2:
	el = ek
	jC = gh
	aw = jB
c3:
	pv = m.G1
	if pv == 0 {
		goto c4
	}
	cV = jC
c5:
	px = m.G1
	if cV != 0 {
		goto c6
	}
	jD = 1
c7:
	if jD != 0 {
		goto c8
	}
	em = cV
c9:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(H == 34) != 0 {
		goto da
	}
	ao = em
db:
	pF = m.G1
	if pF == 0 {
		goto dc
	}
	gj = el
	V = aQ
dd:
	pG = m.G1
	if pG == 0 {
		goto de
	}
	en = gj
	cW = aw
df:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(H == 35) != 0 {
		goto dg
	}
	eo = en
dh:
	pL = m.G1
	if eo != 0 {
		goto di
	}
	jI = 1
dj:
	if jI == 0 {
		gy = eo
		gz = cW
		goto A
	}
	gk = eo
	gl = cW
dk:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(H == 36) != 0 {
		goto dl
	}
dm:
	gy = gk
	gz = gl
A:
	qy = m.G1
	if qy == 0 {
		goto dn
	}
	et = gy
	ar = gz
do:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(H == 37) != 0 {
		goto dp
	}
dq:
	qB = m.G1
	if qB != 0 {
		goto dr
	}
	eu = base.B2i32(an&1 == 0)
ds:
	qC = m.G1
	if eu|qC != 0 {
		goto dt
	}
	ae = an >> 1
du:
	qG = m.G1
	if qG != 0 {
		goto dv
	}
	bp = base.B2i32(V == 0)
dw:
	qH = m.G1
	if bp|qH != 0 {
		goto dx
	}
	ax = ao >> 1
dy:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(H == 40) != 0 {
		goto dz
	}
	W = ah
dA:
	rw = m.G1
	if rw == 0 {
		goto dB
	}
	gE = bp
dC:
	rx = m.G1
	if rx == 0 {
		goto dD
	}
	ev = gE
dE:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(H == 41) != 0 {
		goto dF
	}
	ew = ev
dG:
	rB = m.G1
	if rB == 0 {
		goto dH
	}
	ex = ew
	c3 = ar
dI:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(H == 42) != 0 {
		goto dJ
	}
	ey = ex
dK:
	rG = m.G1
	if ey != 0 {
		goto dL
	}
	j3 = 1
dM:
	if j3 == 0 {
		eP = F
		eQ = G
		eR = ey
		eS = C
		eT = c3
		eU = H
		eV = ax
		eW = ae
		eX = v
		eY = I
		eZ = V
		e0 = A
		e1 = B
		e2 = W
		e3 = K
		goto s
	}
	j4 = ey
	bs = c3
dN:
	rH = m.G1
	if rH != 0 {
		goto dO
	}
	ez = base.B2i32(4294794494 < uint32(ax-86401))
dP:
	rI = m.G1
	if rI == 0 {
		goto dQ
	}
	gF = ax
dR:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(H == 43) != 0 {
		goto dS
	}
dT:
	c8 = gF
dU:
	sv = m.G1
	if sv == 0 {
		goto dV
	}
	gS = ez
dW:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(H == 44) != 0 {
		goto dX
	}
dY:
	ti = m.G1
	if ti != 0 {
		goto dZ
	}
	kz = float64(2.299161e+06)
d0:
	ag = F
	ay = G
	dd = gS
	S = C
	bv = bs
	aA = H
	as = c8
	aB = ae
	Y = v
	T = I
	aC = V
	aD = A
	aE = B
	az = kz
	aG = K
g:
	tj = m.G1
	if tj == 0 {
		goto d1
	}
	eI = dd
d2:
	tl = m.G1
	if tl == 0 {
		goto d3
	}
	g4 = eI
d4:
	tm = m.G1
	if tm == 0 {
		goto d5
	}
	eK = g4
	g6 = bv
d6:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(aA == 45) != 0 {
		goto d7
	}
	kr = g6
d8:
	g7 = eK
	aU = kr
B:
	tv = m.G1
	if tv == 0 {
		goto d9
	}
	eL = g7
	bw = S
ea:
	tz = m.G1
	if tz == 0 {
		goto eb
	}
	g9 = eL
ec:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(aA == 46) != 0 {
		goto ed
	}
ee:
	eM = g9
C:
	tC = m.G1
	if tC == 0 {
		goto ef
	}
	bx = eM
	aa = bw
	by = aU
d:
	tE = m.G1
	if tE == 0 {
		goto eg
	}
	a3 = bx
	df = by
eh:
	tI = m.G1
	if tI == 0 {
		goto ei
	}
ej:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(aA == 47) != 0 {
		goto ek
	}
t:
	tL = m.G1
	if tL == 0 {
		goto el
	}
	eN = aa
	hc = df
	hd = aB
em:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(aA == 48) != 0 {
		goto en
	}
eo:
	dg = a3
	dh = eN
	bz = hc
	bA = as
	bB = hd
u:
	tS = m.G1
	if tS == 0 {
		goto ep
	}
eq:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(aA == 49) != 0 {
		goto er
	}
es:
	tV = m.G1
	if tV == 0 {
		goto et
	}
	kt = ag
	he = ay
	hf = dg
	hg = dh
	hh = bz
	hi = aA
	hj = bA
	hk = bB
	hl = Y
	hm = T
	hn = aC
	ho = aD
	hp = aE
	hI = az
	hJ = aG
eu:
	tW = m.G1
	if tW == 0 {
		goto ev
	}
	eO = kt
ew:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(hi == 50) != 0 {
		goto ex
	}
ey:
	t0 = m.G1
	if t0 == 0 {
		goto ez
	}
	eP = eO
	eQ = he
	eR = hf
	eS = hg
	eT = hh
	eU = hi
	eV = hj
	eW = hk
	eX = hl
	eY = hm
	eZ = hn
	e0 = ho
	e1 = hp
	e2 = hI
	e3 = hJ
s:
	t1 = m.G1
	if t1 == 0 {
		goto eA
	}
	hq = eP
eB:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(eU == 51) != 0 {
		goto eC
	}
eD:
	t5 = m.G1
	if t5 == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + -64
	kE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(ai)))
	kG = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	kJ = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	kK = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	kL = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	kM = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	uf = *(*float64)(unsafe.Add(a, uint32(ai)+36))
	kN = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	kO = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	ug = *(*float64)(unsafe.Add(a, uint32(ai)+52))
	kP = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	kQ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	X = kF
	c = kQ
	bE = kG
	bF = kH
	dx = kI
	U = kJ
	bG = kL
	hK = kK
	hL = kM
	D = kO
	ab = kN
	R = kP
	z = uf
	Z = ug
	goto P
a:
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = q
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua + 4
	ub = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(ak)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(ak)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+48)) = n
	*(*float64)(unsafe.Add(a, uint32(ak)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(ak)+60)) = p
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - -64
	m.StepsLeft = b
	return 0
Q:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	u = kX
	goto R
S:
	kZ = m.G0
	hM = kZ - 208
	m.G0 = hM
	t = hM
	dy = base.B2i32(X == 0)
	goto T
U:
	if dy != 0 {
		bj = X
		bV = bE
		bW = bF
		bX = dx
		bY = U
		bZ = bG
		b0 = dy
		b1 = D
		b2 = ab
		b3 = R
		dk = z
		dl = Z
		goto m
	}
	hN = X & 3
	if hN != 0 {
		bj = X
		bV = bE
		bW = bF
		bX = dx
		bY = U
		bZ = bG
		b0 = hN
		b1 = D
		b2 = ab
		b3 = R
		dk = z
		dl = Z
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	k1 = base.B2i32(dz&31 != 12)
	if dz&31 != 12 {
		bj = X
		bV = bE
		bW = bF
		bX = dz
		bY = U
		bZ = bG
		b0 = k1
		b1 = D
		b2 = ab
		b3 = R
		dk = z
		dl = Z
		goto m
	}
	hO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	hP = hO & -2
	e4 = hP
	aV = dz
	aJ = hO
	dA = hP
	goto V
W:
	bH = e4
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = base.B2i32(bH == 17199780)
	if bH == 17199780 {
		a6 = hQ
		hS = bH
		goto ab
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bH)+52))
	if e5 != 0 {
		bH = e5
		goto eF
	}
	e6 = hQ
	e7 = e5
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4012(m, dA, 17199780)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		d = X
		e = c
		f = e6
		g = e7
		h = aV
		i = U
		j = aJ
		k = t
		l = dA
		n = D
		o = ab
		p = R
		r = z
		s = Z
		q = 0
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	hT = X + 20
	if aJ&1 == 0 {
		goto eG
	}
	a7 = hT
eH:
	hU = aV & 2048
	if hU != 0 {
		d4 = X
		fw = a6
		fx = hU
		fy = aV
		fz = U
		fA = aJ
		fB = a7
		fC = D
		fD = ab
		fE = R
		hw = z
		hx = Z
		goto bT
	}
	k8 = base.B2i32(c == 0)
	if c == 0 {
		d5 = X
		b4 = a6
		b5 = k8
		b6 = aV
		b7 = U
		b8 = aJ
		b9 = a7
		ca = D
		cb = ab
		cc = R
		dm = z
		dn = Z
		goto n
	}
	hV = c & 3
	if hV != 0 {
		d5 = X
		b4 = a6
		b5 = hV
		b6 = aV
		b7 = U
		b8 = aJ
		b9 = a7
		ca = D
		cb = ab
		cc = R
		dm = z
		dn = Z
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	k9 = base.B2i32(a8&31 != 7)
	if a8&31 != 7 {
		d5 = X
		b4 = a6
		b5 = k9
		b6 = a8
		b7 = U
		b8 = aJ
		b9 = a7
		ca = D
		cb = ab
		cc = R
		dm = z
		dn = Z
		goto n
	}
	hW = a8 & 8192
	if hW != 0 {
		goto eI
	}
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e8 = la
eJ:
	hX = 2
	bI = base.B2i32(uint32(e8-hX) < uint32(hX))
	bJ = e8
	aK = a8
	aL = hW
	w = a7
	goto ad
eG:
	k7 = *(*int32)(unsafe.Add(a, uint32(hT)))
	a7 = k7
	goto eH
eI:
	e8 = int32(uint32(a8)>>15) & 127
	goto eJ
ae:
	if bI != 0 {
		ac = X
		h0 = bJ
		goto aj
	}
	hY = base.B2i32(bJ == 6)
	if bJ == 6 {
		P = X
		iH = bI
		iI = hY
		dS = aK
		dT = U
		bN = aL
		iJ = ab
		L = R
		O = Z
		goto a3
	}
	lc = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = lc
	e9 = hY
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3986(m, dB, 16864411, 0)
	a = m.M
	b = m.StepsLeft
	hZ = 1
	le = m.G1
	if le == hZ {
		d = dB
		e = c
		f = bI
		g = e9
		h = aK
		i = U
		j = aL
		k = t
		l = w
		n = D
		o = ab
		p = R
		r = z
		s = Z
		q = hZ
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if aL == 0 {
		goto eK
	}
	h2 = c + 12
	li = base.B2i32(aK&4161536 != 65536)
	if aK&4161536 != 65536 {
		ig = li
		ih = h2
		ii = aK
		ij = aL
		ik = ab
		kv = Z
		goto aw
	}
	h3 = h2
eL:
	lj = *(*int32)(unsafe.Add(a, uint32(h3)))
	lk = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = lk
	dC = t + 160
	dD = lj
	goto al
eK:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lh = base.B2i32(h1 == 2)
	if h1 == 2 {
		h3 = fa
		goto eL
	}
	im = lh
	dM = fa
	in = aL
	io = ab
	kw = Z
	fi = fa + 4
	goto az
am:
	h4 = 1
	m.StepsLeft = b - 1
	lm = Fn8618(m, dD, 45, h4, dC)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == h4 {
		d = ac
		e = c
		f = dC
		g = dD
		h = aK
		i = U
		j = aL
		k = t
		l = w
		n = D
		o = ab
		p = R
		r = z
		s = Z
		q = 2
		goto a
	}
	a9 = lm
	goto an
ao:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if lp&32 != 0 {
		goto eM
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fb = lq
eN:
	lr = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	ls = *(*int32)(unsafe.Add(a, _consts[2]))
	dE = ls
	ba = 1
	bb = fb
	aW = lr
	goto ap
eM:
	fb = c + 12
	goto eN
aq:
	m.StepsLeft = b - 1
	lu = Fn6068(m, aW, dE)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		d = ac
		e = c
		f = dE
		g = a9
		h = ba
		i = U
		j = bb
		k = t
		l = w
		n = D
		o = aW
		p = R
		r = z
		s = Z
		q = 3
		goto a
	}
	dF = lu
	goto ar
as:
	if dF != 0 {
		fj = dF
		aq = a9
		al = ba
		bc = bb
		am = aW
		ap = Z
		goto z
	}
	if aW&-3 != 0 {
		goto eO
	}
	fc = 18693664
eP:
	uh = *(*float64)(unsafe.Add(a, uint32(fc)))
	dG = fc
	di = uh
	goto at
eO:
	fc = 18693672
	goto eP
au:
	dH = 0
	ly = m.G1
	if ly == 2 {
		goto eQ
	}
	hr = di
	h5 = dH
	h6 = dH
	h7 = dH
eR:
	lG = m.G1
	if lG == 2 {
		goto eS
	}
	fd = dH
eT:
	lN = m.G1
	if lN == 0 {
		goto eU
	}
	dJ = h5
	dK = h6
	ff = h7
eV:
	lQ = m.G1
	h9 = 0
	if base.B2i32(lQ == h9)|base.B2i32(fd == h9) != 0 {
		goto eW
	}
	aM = dJ
eX:
	lT = m.G1
	if lT == 0 {
		goto eY
	}
	fg = dK
eZ:
	lU = m.G1
	if lU == 0 {
		goto e0
	}
e1:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(fd == 1) != 0 {
		goto e2
	}
h:
	lY = m.G1
	if lY == 0 {
		goto e3
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ma = m.G1
	if ma == 1 {
		d = ac
		e = c
		f = dG
		g = a9
		h = ba
		i = U
		j = bb
		k = t
		l = w
		n = D
		o = aW
		p = R
		r = z
		s = di
		q = 4
		goto a
	}
	fh = ie
	goto av
eQ:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 20
	lC = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(lC)))
	ui = *(*float64)(unsafe.Add(a, uint32(dI)))
	lD = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	lF = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	hr = ui
	h5 = lF
	h6 = lD
	h7 = lE
	goto eR
E:
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = id
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(dL))) = hr
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = ib
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(dL)+16)) = ff
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 20
	ie = 0
	goto D
eS:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	fd = lM
	goto eT
eU:
	lO = m.G0
	fe = lO - 16
	m.G0 = fe
	h8 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = h8
	lP = *(*int32)(unsafe.Add(a, _consts[4]))
	dJ = h8
	dK = lP
	ff = fe
	goto eV
eW:
	m.StepsLeft = b - 1
	lR = Fn4455(m, dJ, dK, 4, 20)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		ib = dJ
		ic = dK
		id = 0
		goto E
	}
	aM = lR
	goto eX
eY:
	*(*float64)(unsafe.Add(a, uint32(aM+12))) = hr
	fg = base.B2i32(aM == 0)
	goto eZ
e0:
	if fg != 0 {
		goto h
	}
	if aM&3 != 0 {
		goto h
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	if lV&8 != 0 {
		goto h
	}
	goto e1
e2:
	m.StepsLeft = b - 1
	Fn8424(m, aM)
	a = m.M
	b = m.StepsLeft
	ia = 1
	lX = m.G1
	if lX == ia {
		ib = aM
		ic = fg
		id = ia
		goto E
	}
	goto h
e3:
	m.G0 = ff + 16
	ie = aM
	goto D
ax:
	il = ii
	goto ay
aA:
	me = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	mf = *(*int32)(unsafe.Add(a, uint32(fi)))
	mg = *(*int32)(unsafe.Add(a, uint32(dM)))
	ip = mg
	iq = mf
	ir = me
	goto aB
aC:
	dN = fj
	goto aD
aE:
	if dN != 0 {
		dQ = dN
		bd = aq
		bL = bc
		goto l
	}
	is = aq & 3
	if is != 0 {
		dQ = is
		bd = aq
		bL = bc
		goto l
	}
	it = *(*int32)(unsafe.Add(a, uint32(aq)))
	iu = base.B2i32(it&31 != 4)
	if it&31 != 4 {
		dQ = iu
		bd = aq
		bL = bc
		goto l
	}
	mj = *(*int32)(unsafe.Add(a, _consts[5]))
	dO = iu
	bK = mj
	goto aF
aG:
	iv = mk
	goto aH
aI:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(u == 5) != 0 {
		goto e4
	}
	fk = bK
e5:
	mo = m.G1
	if mo == 0 {
		goto e6
	}
e7:
	dP = fk
	goto aJ
e4:
	m.StepsLeft = b - 1
	mm = Fn7932(m, 16831903, 4)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		d = ac
		e = c
		f = dO
		g = aq
		h = al
		i = U
		j = bK
		k = t
		l = w
		n = D
		o = am
		p = R
		r = z
		s = ap
		q = 5
		goto a
	}
	fk = mm
	goto e5
e6:
	*(*int32)(unsafe.Add(a, _consts[5])) = fk
	goto e7
aK:
	iw = 0
	m.StepsLeft = b - 1
	mq = Fn8618(m, aq, dP, iw, iw)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		d = ac
		e = c
		f = dO
		g = aq
		h = al
		i = U
		j = dP
		k = t
		l = w
		n = D
		o = am
		p = R
		r = z
		s = ap
		q = 6
		goto a
	}
	ix = mq
	goto aL
aM:
	mt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(t)+144)) = mt
	aX = t + 144
	goto aN
aO:
	iy = 1
	m.StepsLeft = b - 1
	mv = Fn8618(m, bd, 43, iy, aX)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == iy {
		d = ac
		e = c
		f = aX
		g = bd
		h = al
		i = U
		j = bL
		k = t
		l = w
		n = D
		o = am
		p = R
		r = z
		s = ap
		q = 7
		goto a
	}
	aN = mv
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(t)+128)) = 3
	dR = t + 128
	goto aR
aS:
	iz = 1
	m.StepsLeft = b - 1
	mz = Fn8618(m, aN, 37, iz, dR)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == iz {
		d = ac
		e = c
		f = aX
		g = dR
		h = al
		i = U
		j = aN
		k = t
		l = w
		n = D
		o = am
		p = R
		r = z
		s = ap
		q = 8
		goto a
	}
	au = mz
	goto aT
aU:
	mC = *(*int32)(unsafe.Add(a, _consts[6]))
	bM = mC
	goto aV
aW:
	iA = mD
	goto aX
aY:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(u == 9) != 0 {
		goto e8
	}
	fl = bM
e9:
	mH = m.G1
	if mH == 0 {
		goto fa
	}
fb:
	aO = fl
	goto aZ
e8:
	m.StepsLeft = b - 1
	mF = Fn7932(m, 16825293, 5)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		d = ac
		e = c
		f = aX
		g = au
		h = al
		i = bM
		j = aN
		k = t
		l = w
		n = D
		o = am
		p = R
		r = z
		s = ap
		q = 9
		goto a
	}
	fl = mF
	goto e9
fa:
	*(*int32)(unsafe.Add(a, _consts[6])) = fl
	goto fb
a0:
	iB = 0
	m.StepsLeft = b - 1
	mJ = Fn8618(m, aN, aO, iB, iB)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		d = ac
		e = c
		f = aX
		g = au
		h = al
		i = aO
		j = aN
		k = t
		l = w
		n = D
		o = am
		p = R
		r = z
		s = ap
		q = 10
		goto a
	}
	be = mJ
	goto a1
a2:
	mM = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		cK = ac
		cL = c
		eg = mM
		bk = au
		cM = al
		cN = u
		cO = aO
		cP = aN
		aZ = t
		cQ = w
		cR = D
		cS = am
		cT = be
		du = z
		dv = ap
		goto r
	}
	aY = au >> 1
	if aY < 0 {
		goto fc
	}
	iD = base.B2i32(12426 < uint32(aY))
	if 12426 < uint32(aY) {
		cK = ac
		cL = c
		eg = iD
		bk = au
		cM = al
		cN = u
		cO = aO
		cP = aY
		aZ = t
		cQ = w
		cR = D
		cS = am
		cT = be
		du = z
		dv = ap
		goto r
	}
	iE = iD
fd:
	iF = 1
	iG = int32(uint32(au)>>(uint(iF)%32)) * 172800
	F = ac
	G = c
	jr = iE
	js = iG
	av = al
	H = u
	gc = aO
	v = t
	I = w
	gd = D
	A = am
	B = be
	ah = z
	K = ap
	a0 = iG | iF
	goto cD
fc:
	iC = base.B2i32(4294954869 < uint32(aY))
	if 4294954869 < uint32(aY) {
		iE = iC
		goto fd
	}
	cK = ac
	cL = c
	eg = iC
	bk = au
	cM = al
	cN = u
	cO = aO
	cP = aY
	aZ = t
	cQ = w
	cR = D
	cS = am
	cT = be
	du = z
	dv = ap
	goto r
a4:
	if bN != 0 {
		goto fe
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fm = mO
ff:
	iK = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(t)+204)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	dU = base.B2i32(iL&1 == 0)
	bO = iL
	y = iK
	goto a5
fe:
	fm = c + 12
	goto ff
a6:
	bP = dS
	E = bO >> 1
	goto bb
a7:
	m.StepsLeft = b - 1
	mR = Fn5894(m, bO)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		d = P
		e = c
		f = dU
		g = bO
		h = dS
		i = dT
		j = bN
		k = t
		l = w
		n = D
		o = y
		p = L
		r = z
		s = O
		q = 11
		goto a
	}
	iM = mR
	goto a8
a9:
	mU = *(*int32)(unsafe.Add(a, uint32(c)))
	iN = mU
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(t)+200)) = E
	if bP&8192 != 0 {
		goto fg
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iO = mW
fh:
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	dV = base.B2i32(iP&1 == 0)
	bQ = iP
	goto bd
fg:
	iO = c + 12
	goto fh
be:
	bR = bP
	N = bQ >> 1
	goto bj
bf:
	m.StepsLeft = b - 1
	mZ = Fn5894(m, bQ)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		d = P
		e = c
		f = dV
		g = bQ
		h = bP
		i = dT
		j = bN
		k = t
		l = w
		n = E
		o = y
		p = L
		r = z
		s = O
		q = 12
		goto a
	}
	iQ = mZ
	goto bg
bh:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)))
	iR = m2
	goto bi
bk:
	if bR&8192 != 0 {
		goto fi
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iT = iS
	iU = iS + 12
fj:
	m4 = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+16))
	dW = base.B2i32(iV&1 == 0)
	x = m4
	bS = iV
	goto bl
fi:
	iT = c + 12
	iU = c + 24
	goto fj
bm:
	fn = bR
	Q = bS >> 1
	goto br
bn:
	m.StepsLeft = b - 1
	m7 = Fn5894(m, bS)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		d = P
		e = c
		f = dW
		g = x
		h = bR
		i = bS
		j = N
		k = t
		l = w
		n = E
		o = y
		p = L
		r = z
		s = O
		q = 13
		goto a
	}
	iW = m7
	goto bo
bp:
	na = *(*int32)(unsafe.Add(a, uint32(c)))
	iX = na
	goto bq
bs:
	if fn&8192 != 0 {
		goto fk
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fo = nc
fl:
	nd = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	dX = nd
	aj = fo
	goto bt
fk:
	fo = c + 12
	goto fl
bu:
	iY = 0
	nf = m.G1
	if nf == 2 {
		goto fm
	}
	ad = dX
	iZ = iY
	a4 = float64(0)
fn:
	nm = m.G1
	if nm == 2 {
		goto fo
	}
	bf = iY
fp:
	nt = m.G1
	if nt != 0 {
		goto fq
	}
	fq = base.B2i32(ad == 0)
fr:
	nu = m.G1
	if nu == 0 {
		goto fs
	}
	fr = fq
ft:
	nw = m.G1
	i2 = 0
	if base.B2i32(nw == i2)|base.B2i32(bf == i2) != 0 {
		goto fu
	}
fv:
	ny = m.G1
	if ny == 0 {
		goto fw
	}
	i3 = fr
fx:
	nz = m.G1
	if nz == 0 {
		goto fy
	}
	bg = i3
fz:
	nB = m.G1
	if nB == 0 {
		goto fA
	}
fB:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(bf == 1) != 0 {
		goto fC
	}
	hs = a4
fD:
	nE = m.G1
	if nE == 0 {
		goto fE
	}
	ht = hs
fF:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(bf == 2) != 0 {
		goto fG
	}
	hu = ht
fH:
	nH = m.G1
	if nH == 0 {
		goto fI
	}
	hv = hu
fJ:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(bf == 3) != 0 {
		goto fK
	}
fL:
	nK = m.G1
	if nK == 0 {
		goto fM
	}
	kx = hv
fN:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(bf == 4) != 0 {
		goto fO
	}
	i6 = ad
fP:
	nO = m.G1
	if nO == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	nY = m.G1
	if nY == 1 {
		d = P
		e = c
		f = dX
		g = x
		h = aj
		i = Q
		j = N
		k = t
		l = w
		n = E
		o = y
		p = L
		r = z
		s = O
		q = 14
		goto a
	}
	J = bC
	goto bv
fm:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 16
	nj = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(fp)))
	nl = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	uj = *(*float64)(unsafe.Add(a, uint32(fp)+8))
	ad = nk
	iZ = nl
	a4 = uj
	goto fn
e:
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = bU
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 4
	nU = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ad
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = bT
	*(*float64)(unsafe.Add(a, uint32(fs)+8)) = dj
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 16
	bC = float64(0)
	goto b
fo:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	bf = ns
	goto fp
fq:
	fq = iZ
	goto fr
fs:
	if fq == 0 {
		goto fR
	}
fS:
	i0 = 0
	i1 = base.B2i32(ad&1 == i0)
	if i1 == i0 {
		goto fT
	}
	fr = i1
	goto ft
fR:
	nv = base.B2i32(ad&3 == 0)
	if ad&3 == 0 {
		i3 = nv
		goto fx
	}
	goto fS
fT:
	bC = base.F64_convert_i32_s(ad >> 1)
	goto b
fu:
	m.StepsLeft = b - 1
	Fn4029(m, ad, 16798879)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		bT = fr
		dj = a4
		bU = 0
		goto e
	}
	goto fv
fw:
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	nA = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = nA&31 - 4
	goto fz
fA:
	switch bg {
	case 0:
		goto fU
	case 1:
		hv = a4
		goto fJ
	default:
		kx = a4
		goto fN
	case 6:
	case 11:
		ht = a4
		goto fF
	}
	goto fB
fU:
	uk = *(*float64)(unsafe.Add(a, uint32(ad+12)))
	bC = uk
	goto b
fC:
	m.StepsLeft = b - 1
	ul = Fn3293(m, ad)
	a = m.M
	b = m.StepsLeft
	i4 = 1
	nD = m.G1
	if nD == i4 {
		bT = bg
		dj = a4
		bU = i4
		goto e
	}
	hs = ul
	goto fD
fE:
	bC = hs
	goto b
fG:
	m.StepsLeft = b - 1
	um = Fn6108(m, ad)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		bT = bg
		dj = ht
		bU = 2
		goto e
	}
	hu = um
	goto fH
fI:
	bC = hu
	goto b
fK:
	m.StepsLeft = b - 1
	Fn4029(m, ad, 16798879)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		bT = bg
		dj = hv
		bU = 3
		goto e
	}
	goto fL
fM:
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	i5 = 4
	m.StepsLeft = b - 1
	nM = Fn6087(m, ad, i5, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		bT = bg
		dj = kx
		bU = i5
		goto e
	}
	i6 = nM
	goto fP
fQ:
	un = *(*float64)(unsafe.Add(a, uint32(i6+12)))
	bC = un
	goto b
bw:
	if y&1 == 0 {
		goto fV
	}
fW:
	n2 = base.B2i32(uint32(E-213447756) <= 4081519538)
	if uint32(E-213447756) <= 4081519538 {
		jm = P
		fF = n2
		fG = x
		fH = aj
		fI = Q
		fJ = N
		fK = w
		fL = E
		fM = y
		fN = L
		hy = J
		hz = O
		goto b7
	}
	n3 = base.B2i32(86400 <= uint32(N))
	if 86400 <= uint32(N) {
		jn = P
		fO = c
		fP = n3
		fQ = x
		fR = aj
		fS = u
		fT = Q
		fU = N
		fV = t
		fW = w
		fX = E
		fY = y
		fZ = L
		hA = J
		hB = O
		goto cd
	}
	dY = x & 1
	goto bx
fV:
	n0 = base.B2i32(y == 0)
	if y == 0 {
		d7 = P
		cd = n0
		ce = x
		cf = aj
		cg = Q
		ch = N
		ci = w
		cj = E
		ck = y
		cl = L
		do = J
		dp = O
		goto o
	}
	i7 = y & 2
	if i7 != 0 {
		d7 = P
		cd = i7
		ce = x
		cf = aj
		cg = Q
		ch = N
		ci = w
		cj = E
		ck = y
		cl = L
		do = J
		dp = O
		goto o
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(y)))
	n1 = base.B2i32(i8&31 != 10)
	if i8&31 != 10 {
		d7 = P
		cd = n1
		ce = x
		cf = aj
		cg = Q
		ch = N
		ci = w
		cj = E
		ck = y
		cl = L
		do = J
		dp = O
		goto o
	}
	goto fW
by:
	if dY != 0 {
		je = dY
		ft = aj
		goto bH
	}
	n5 = base.B2i32(x == 0)
	if x == 0 {
		ec = P
		cm = c
		cn = n5
		co = x
		cp = aj
		cq = u
		cr = Q
		cs = N
		ct = t
		cu = w
		cv = E
		cw = y
		cx = L
		dq = J
		dr = O
		goto p
	}
	i9 = x & 2
	if i9 != 0 {
		ec = P
		cm = c
		cn = i9
		co = x
		cp = aj
		cq = u
		cr = Q
		cs = N
		ct = t
		cu = w
		cv = E
		cw = y
		cx = L
		dq = J
		dr = O
		goto p
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if n6&31 != 10 {
		goto fX
	}
fY:
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = 1
	dZ = t + 192
	goto bz
fX:
	ja = *(*int32)(unsafe.Add(a, uint32(x)))
	n7 = base.B2i32(ja&31 != 15)
	if ja&31 != 15 {
		ec = P
		cm = c
		cn = n7
		co = x
		cp = aj
		cq = u
		cr = Q
		cs = N
		ct = t
		cu = w
		cv = E
		cw = y
		cx = L
		dq = J
		dr = O
		goto p
	}
	goto fY
bA:
	jb = 1
	m.StepsLeft = b - 1
	n9 = Fn8618(m, x, 60, jb, dZ)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == jb {
		d = P
		e = c
		f = dZ
		g = x
		h = aj
		i = Q
		j = N
		k = t
		l = w
		n = E
		o = y
		p = L
		r = J
		s = O
		q = 15
		goto a
	}
	d0 = n9
	goto bB
bC:
	if d0 != 0 {
		ee = P
		cy = c
		cz = d0
		cA = x
		cB = aj
		cC = u
		cD = Q
		cE = N
		cF = t
		cG = w
		cH = E
		cI = y
		cJ = L
		ds = J
		dt = O
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+176)) = 2000000001
	oc = *(*int32)(unsafe.Add(a, _consts[7]))
	d1 = t + 176
	bh = oc
	goto bD
bE:
	jc = 1
	m.StepsLeft = b - 1
	oe = Fn8618(m, x, bh, jc, d1)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == jc {
		d = P
		e = c
		f = d1
		g = x
		h = bh
		i = Q
		j = N
		k = t
		l = w
		n = E
		o = y
		p = L
		r = J
		s = O
		q = 16
		goto a
	}
	d2 = oe
	goto bF
bG:
	jd = base.B2i32(d2 == 0)
	if d2 == 0 {
		jh = jd
		bi = bh
		goto bK
	}
	ee = P
	cy = c
	cz = jd
	cA = x
	cB = bh
	cC = u
	cD = Q
	cE = N
	cF = t
	cG = w
	cH = E
	cI = y
	cJ = L
	ds = J
	dt = O
	goto q
bI:
	jf = base.B2i32(2000000000 <= uint32(x))
	if 2000000000 <= uint32(x) {
		ee = P
		cy = c
		cz = jf
		cA = x
		cB = ft
		cC = u
		cD = Q
		cE = N
		cF = t
		cG = w
		cH = E
		cI = y
		cJ = L
		ds = J
		dt = O
		goto q
	}
	jg = jf
	goto bJ
bL:
	oj = base.B2i32(uint32(Q-86401) <= 4294794494)
	if uint32(Q-86401) <= 4294794494 {
		jo = P
		f0 = c
		f1 = oj
		f2 = x
		f3 = bi
		f4 = u
		f5 = Q
		f6 = N
		f7 = t
		f8 = w
		f9 = E
		ga = y
		gb = L
		hC = J
		hD = O
		goto cj
	}
	ji = base.F64_ne(J, J)
	if ji != 0 {
		fu = ji
		goto F
	}
	jj = base.F64_eq(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000)))
	if jj != 0 {
		ag = P
		ay = c
		dd = jj
		S = x
		bv = bi
		aA = u
		as = Q
		aB = N
		Y = t
		T = w
		aC = E
		aD = y
		aE = L
		az = J
		aG = O
		goto g
	}
	jk = base.F64_lt(J, float64(2.298874e+06))
	if jk != 0 {
		fu = jk
		goto F
	}
	jl = base.B2i32(base.F64_gt(J, float64(2.426355e+06)) == 0)
	if base.F64_gt(J, float64(2.426355e+06)) == 0 {
		ag = P
		ay = c
		dd = jl
		S = x
		bv = bi
		aA = u
		as = Q
		aB = N
		Y = t
		T = w
		aC = E
		aD = y
		aE = L
		az = J
		aG = O
		goto g
	}
	fu = jl
F:
	ok = *(*int32)(unsafe.Add(a, _consts[8]))
	d3 = ok
	fv = fu
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3986(m, d3, 16788099, 0)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		d = d3
		e = c
		f = fv
		g = x
		h = bi
		i = Q
		j = N
		k = t
		l = w
		n = E
		o = y
		p = L
		r = J
		s = O
		q = 17
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	Fn4013(m, bj, 16871255)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		d = bj
		e = c
		f = bV
		g = bW
		h = bX
		i = bY
		j = bZ
		k = t
		l = b0
		n = b1
		o = b2
		p = b3
		r = dk
		s = dl
		q = 18
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn4096(m, d4)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		d = d4
		e = c
		f = fw
		g = fx
		h = fy
		i = fz
		j = fA
		k = t
		l = fB
		n = fC
		o = fD
		p = fE
		r = hw
		s = hx
		q = 19
		goto a
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ov = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = ov
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn3986(m, d6, 16781198, 0)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		d = d6
		e = c
		f = b4
		g = b5
		h = b6
		i = b7
		j = b8
		k = t
		l = b9
		n = ca
		o = cb
		p = cc
		r = dm
		s = dn
		q = 20
		goto a
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	oA = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = oA
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn3986(m, d8, 16962597, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		d = d8
		e = c
		f = cd
		g = ce
		h = cf
		i = cg
		j = ch
		k = t
		l = ci
		n = cj
		o = ck
		p = cl
		r = do
		s = dp
		q = 21
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	oF = *(*int32)(unsafe.Add(a, _consts[8]))
	d9 = oF
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3986(m, d9, 16894438, 0)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		d = d9
		e = c
		f = fF
		g = fG
		h = fH
		i = fI
		j = fJ
		k = t
		l = fK
		n = fL
		o = fM
		p = fN
		r = hy
		s = hz
		q = 22
		goto a
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	oK = *(*int32)(unsafe.Add(a, _consts[8]))
	ea = oK
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn3986(m, ea, 16840749, 0)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		d = ea
		e = fO
		f = fP
		g = fQ
		h = fR
		i = fT
		j = fU
		k = fV
		l = fW
		n = fX
		o = fY
		p = fZ
		r = hA
		s = hB
		q = 23
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	oP = *(*int32)(unsafe.Add(a, _consts[8]))
	eb = oP
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn3986(m, eb, 16795608, 0)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		d = eb
		e = f0
		f = f1
		g = f2
		h = f3
		i = f5
		j = f6
		k = f7
		l = f8
		n = f9
		o = ga
		p = gb
		r = hC
		s = hD
		q = 24
		goto a
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	oU = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = oU
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn3986(m, ed, 16964487, 0)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		d = ed
		e = cm
		f = cn
		g = co
		h = cp
		i = cr
		j = cs
		k = ct
		l = cu
		n = cv
		o = cw
		p = cx
		r = dq
		s = dr
		q = 25
		goto a
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	oZ = *(*int32)(unsafe.Add(a, _consts[8]))
	ef = oZ
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3986(m, ef, 16840770, 0)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		d = ef
		e = cy
		f = cz
		g = cA
		h = cB
		i = cD
		j = cE
		k = cF
		l = cG
		n = cH
		o = cI
		p = cJ
		r = ds
		s = dt
		q = 26
		goto a
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(aZ)+112)) = 172801
	eh = aZ + 112
	goto cA
cB:
	jp = 1
	m.StepsLeft = b - 1
	o5 = Fn8618(m, bk, 42, jp, eh)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == jp {
		d = cK
		e = cL
		f = eh
		g = bk
		h = cM
		i = cO
		j = cP
		k = aZ
		l = cQ
		n = cR
		o = cS
		p = cT
		r = du
		s = dv
		q = 27
		goto a
	}
	jq = o5
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = 3
	bl = v + 96
	bm = 1
	goto cF
cG:
	jt = 1
	m.StepsLeft = b - 1
	o9 = Fn8618(m, a0, 37, jt, bl)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == jt {
		d = F
		e = G
		f = bl
		g = bm
		h = av
		i = gc
		j = a0
		k = v
		l = I
		n = gd
		o = A
		p = B
		r = ah
		s = K
		q = 28
		goto a
	}
	aP = o9
	goto cH
cI:
	pc = *(*int32)(unsafe.Add(a, _consts[9]))
	cU = pc
	goto cJ
cK:
	ju = pd
	goto cL
cM:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(H == 29) != 0 {
		goto fZ
	}
	ge = cU
f0:
	ph = m.G1
	if ph == 0 {
		goto f1
	}
f2:
	aQ = ge
	goto cN
fZ:
	m.StepsLeft = b - 1
	pf = Fn7932(m, 16825293, 5)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		d = F
		e = G
		f = bl
		g = bm
		h = av
		i = aP
		j = a0
		k = v
		l = I
		n = cU
		o = A
		p = B
		r = ah
		s = K
		q = 29
		goto a
	}
	ge = pf
	goto f0
f1:
	*(*int32)(unsafe.Add(a, _consts[9])) = ge
	goto f2
cO:
	jv = 0
	m.StepsLeft = b - 1
	pj = Fn8618(m, a0, aQ, jv, jv)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		d = F
		e = G
		f = bl
		g = bm
		h = av
		i = aP
		j = a0
		k = v
		l = I
		n = aQ
		o = A
		p = B
		r = ah
		s = K
		q = 30
		goto a
	}
	an = pj
	goto cP
cQ:
	ei = bl
	goto cR
cS:
	if ei != 0 {
		C = bm
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = 2000000001
	ej = v + 80
	goto cT
cU:
	jw = 1
	m.StepsLeft = b - 1
	po = Fn8618(m, aP, 42, jw, ej)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == jw {
		d = F
		e = G
		f = ei
		g = ej
		h = av
		i = aP
		j = an
		k = v
		l = I
		n = aQ
		o = A
		p = B
		r = ah
		s = K
		q = 31
		goto a
	}
	jx = po
	goto cV
cX:
	gf = ei
	goto cY
cZ:
	if gf != 0 {
		gg = aP
		goto v
	}
	bn = av >> 1
	if bn < 0 {
		goto f3
	}
	if 12426 < uint32(bn) {
		gg = bn
		goto v
	}
f4:
	jy = 1
	jz = int32(uint32(av)>>(uint(jy)%32)) * 172800
	el = jz
	jC = bn
	aw = jz | jy
	goto c3
v:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 172801
	ek = v - -64
	gh = gg
	goto c0
f3:
	if 4294954869 < uint32(bn) {
		goto f4
	}
	gg = bn
	goto v
c1:
	jA = 1
	m.StepsLeft = b - 1
	pt = Fn8618(m, av, 42, jA, ek)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == jA {
		d = F
		e = G
		f = ek
		g = C
		h = av
		i = gh
		j = an
		k = v
		l = I
		n = aQ
		o = A
		p = B
		r = ah
		s = K
		q = 32
		goto a
	}
	jB = pt
	goto c2
c4:
	pw = *(*int32)(unsafe.Add(a, _consts[10]))
	cV = pw
	goto c5
c6:
	jD = px
	goto c7
c8:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(H == 33) != 0 {
		goto f5
	}
	gi = cV
f6:
	pB = m.G1
	if pB == 0 {
		goto f7
	}
f8:
	em = gi
	goto c9
f5:
	m.StepsLeft = b - 1
	pz = Fn7932(m, 16891955, 5)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		d = F
		e = G
		f = el
		g = C
		h = aw
		i = cV
		j = an
		k = v
		l = I
		n = aQ
		o = A
		p = B
		r = ah
		s = K
		q = 33
		goto a
	}
	gi = pz
	goto f6
f7:
	*(*int32)(unsafe.Add(a, _consts[10])) = gi
	goto f8
da:
	jE = 0
	m.StepsLeft = b - 1
	pD = Fn8618(m, aw, em, jE, jE)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		d = F
		e = G
		f = el
		g = C
		h = aw
		i = em
		j = an
		k = v
		l = I
		n = aQ
		o = A
		p = B
		r = ah
		s = K
		q = 34
		goto a
	}
	ao = pD
	goto db
dc:
	jF = ao & 1
	gj = base.B2i32(jF&aw == 0)
	V = jF
	goto dd
de:
	if gj != 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+48)) = aw
		pH = *(*int32)(unsafe.Add(a, _consts[11]))
		en = v + 48
		cW = pH
		goto df
	}
	jG = base.B2i32(2 <= uint32(aw^ao))
	if 2 <= uint32(aw^ao) {
		gk = jG
		gl = aw
		goto dk
	}
	gy = jG
	gz = aw
	goto A
dg:
	jH = 1
	m.StepsLeft = b - 1
	pJ = Fn8618(m, ao, cW, jH, en)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == jH {
		d = F
		e = G
		f = en
		g = C
		h = cW
		i = ao
		j = an
		k = v
		l = I
		n = V
		o = A
		p = B
		r = ah
		s = K
		q = 35
		goto a
	}
	eo = pJ
	goto dh
di:
	jI = pL
	goto dj
dl:
	cX = 0
	pN = m.G1
	if pN == 2 {
		goto f9
	}
	cZ = 16898802
	bo = cX
	jJ = cX
	jK = cX
	gm = cX
ga:
	pX = m.G1
	if pX == 2 {
		goto gb
	}
	ep = cX
gc:
	p4 = m.G1
	if p4 == 0 {
		goto gd
	}
	gn = jJ
	aR = jK
ge:
	p8 = m.G1
	if p8 == 0 {
		goto gf
	}
	eq = gn
gg:
	p9 = m.G1
	jM = 0
	if base.B2i32(p9 == jM)|base.B2i32(ep == jM) != 0 {
		goto gh
	}
	er = eq
gi:
	qc = m.G1
	if qc == 0 {
		goto gj
	}
	es = gm
gk:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(ep == 1) != 0 {
		goto gl
	}
	gp = bo
gm:
	qh = m.G1
	if qh == 0 {
		goto gn
	}
	gq = cZ
	gr = gp
	gs = er
gp:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(ep == 2) != 0 {
		goto gq
	}
G:
	qn = m.G1
	if qn == 0 {
		goto gr
	}
H:
	qx = m.G1
	if qx == 1 {
		d = F
		e = G
		f = gk
		g = C
		h = gl
		i = ao
		j = an
		k = v
		l = I
		n = V
		o = A
		p = B
		r = ah
		s = K
		q = 36
		goto a
	}
	goto dm
f9:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 20
	pR = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(pR)))
	pS = *(*int32)(unsafe.Add(a, uint32(cY)))
	pT = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	pU = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	pW = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = pS
	bo = pW
	jJ = pT
	jK = pU
	gm = pV
	goto ga
w:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = gx
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 4
	qt = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = gt
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = gw
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 20
	goto H
gb:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 4
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	ep = p3
	goto gc
gd:
	p5 = m.G0
	jL = p5 - 16
	m.G0 = jL
	m.StepsLeft = b - 1
	p6 = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	gn = base.B2i32(p7&-3 == 0)
	aR = jL
	goto ge
gf:
	if gn != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bo
	eq = aR + 8
	goto gg
gh:
	m.StepsLeft = b - 1
	qa = Fn8823(m, eq)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		gt = cZ
		gu = bo
		gv = eq
		gw = gm
		gx = 0
		goto w
	}
	er = qa
	goto gi
gj:
	qd = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	es = qd
	goto gk
gl:
	m.StepsLeft = b - 1
	qf = Fn3993(m, 0, er, es, cZ, bo)
	a = m.M
	b = m.StepsLeft
	jN = 1
	qg = m.G1
	if qg == jN {
		gt = cZ
		gu = bo
		gv = er
		gw = es
		gx = jN
		goto w
	}
	gp = qf
	goto gm
gn:
	qi = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gp
	qj = *(*int32)(unsafe.Add(a, _consts[13]))
	gq = qi
	gr = qj
	gs = aR + 12
	goto gp
gq:
	jO = 1
	m.StepsLeft = b - 1
	ql = Fn8705(m, gq, gr, jO, gs)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == jO {
		gt = gq
		gu = gr
		gv = gs
		gw = es
		gx = 2
		goto w
	}
	goto G
gr:
	m.G0 = aR + 16
	goto H
dn:
	et = v + 200
	ar = v + 204
	goto do
dp:
	m.StepsLeft = b - 1
	Fn348(m, B, ar, et)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		d = F
		e = G
		f = et
		g = C
		h = ar
		i = ao
		j = an
		k = v
		l = I
		n = V
		o = A
		p = B
		r = ah
		s = K
		q = 37
		goto a
	}
	goto dq
dr:
	eu = et
	goto ds
dt:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(H == 38) != 0 {
		goto gs
	}
	jP = an
gt:
	ae = jP
	goto du
gs:
	m.StepsLeft = b - 1
	qE = Fn5894(m, an)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		d = F
		e = G
		f = eu
		g = C
		h = ar
		i = ao
		j = an
		k = v
		l = I
		n = V
		o = A
		p = B
		r = ah
		s = K
		q = 38
		goto a
	}
	jP = qE
	goto gt
dv:
	bp = eu
	goto dw
dx:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(H == 39) != 0 {
		goto gu
	}
	jQ = ao
gv:
	ax = jQ
	goto dy
gu:
	m.StepsLeft = b - 1
	qJ = Fn5894(m, ao)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		d = F
		e = G
		f = bp
		g = C
		h = ar
		i = ao
		j = ae
		k = v
		l = I
		n = V
		o = A
		p = B
		r = ah
		s = K
		q = 39
		goto a
	}
	jQ = qJ
	goto gv
dz:
	jR = 0
	qM = m.G1
	if qM == 2 {
		goto gw
	}
	af = A
	jS = jR
	a5 = float64(0)
gx:
	qT = m.G1
	if qT == 2 {
		goto gy
	}
	bq = jR
gz:
	q0 = m.G1
	if q0 != 0 {
		goto gA
	}
	gB = base.B2i32(af == 0)
gB:
	q1 = m.G1
	if q1 == 0 {
		goto gC
	}
	gC = gB
gD:
	q3 = m.G1
	jV = 0
	if base.B2i32(q3 == jV)|base.B2i32(bq == jV) != 0 {
		goto gE
	}
gF:
	q5 = m.G1
	if q5 == 0 {
		goto gG
	}
	jW = gC
gH:
	q6 = m.G1
	if q6 == 0 {
		goto gI
	}
	br = jW
gJ:
	q8 = m.G1
	if q8 == 0 {
		goto gK
	}
gL:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(bq == 1) != 0 {
		goto gM
	}
	hE = a5
gN:
	rb = m.G1
	if rb == 0 {
		goto gO
	}
	hF = hE
gP:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(bq == 2) != 0 {
		goto gQ
	}
	hG = hF
gR:
	re = m.G1
	if re == 0 {
		goto gS
	}
	hH = hG
gT:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(bq == 3) != 0 {
		goto gU
	}
gV:
	rh = m.G1
	if rh == 0 {
		goto gW
	}
	ky = hH
gX:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(bq == 4) != 0 {
		goto gY
	}
	jZ = af
gZ:
	rl = m.G1
	if rl == 0 {
		goto g0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	rv = m.G1
	if rv == 1 {
		d = F
		e = G
		f = bp
		g = C
		h = ar
		i = ax
		j = ae
		k = v
		l = I
		n = V
		o = A
		p = B
		r = ah
		s = K
		q = 40
		goto a
	}
	W = bD
	goto dA
gw:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 16
	qQ = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(gA)))
	qS = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	uo = *(*float64)(unsafe.Add(a, uint32(gA)+8))
	af = qR
	jS = qS
	a5 = uo
	goto gx
f:
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = c2
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 4
	rr = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = af
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = c1
	*(*float64)(unsafe.Add(a, uint32(gD)+8)) = dw
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 16
	bD = float64(0)
	goto c
gy:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 4
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	bq = qZ
	goto gz
gA:
	gB = jS
	goto gB
gC:
	if gB == 0 {
		goto g1
	}
g2:
	jT = 0
	jU = base.B2i32(af&1 == jT)
	if jU == jT {
		goto g3
	}
	gC = jU
	goto gD
g1:
	q2 = base.B2i32(af&3 == 0)
	if af&3 == 0 {
		jW = q2
		goto gH
	}
	goto g2
g3:
	bD = base.F64_convert_i32_s(af >> 1)
	goto c
gE:
	m.StepsLeft = b - 1
	Fn4029(m, af, 16798879)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		c1 = gC
		dw = a5
		c2 = 0
		goto f
	}
	goto gF
gG:
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	q7 = *(*int32)(unsafe.Add(a, uint32(af)))
	br = q7&31 - 4
	goto gJ
gK:
	switch br {
	case 0:
		goto g4
	case 1:
		hH = a5
		goto gT
	default:
		ky = a5
		goto gX
	case 6:
	case 11:
		hF = a5
		goto gP
	}
	goto gL
g4:
	up = *(*float64)(unsafe.Add(a, uint32(af+12)))
	bD = up
	goto c
gM:
	m.StepsLeft = b - 1
	uq = Fn3293(m, af)
	a = m.M
	b = m.StepsLeft
	jX = 1
	ra = m.G1
	if ra == jX {
		c1 = br
		dw = a5
		c2 = jX
		goto f
	}
	hE = uq
	goto gN
gO:
	bD = hE
	goto c
gQ:
	m.StepsLeft = b - 1
	ur = Fn6108(m, af)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		c1 = br
		dw = hF
		c2 = 2
		goto f
	}
	hG = ur
	goto gR
gS:
	bD = hG
	goto c
gU:
	m.StepsLeft = b - 1
	Fn4029(m, af, 16798879)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == 1 {
		c1 = br
		dw = hH
		c2 = 3
		goto f
	}
	goto gV
gW:
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	jY = 4
	m.StepsLeft = b - 1
	rj = Fn6087(m, af, jY, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		c1 = br
		dw = ky
		c2 = jY
		goto f
	}
	jZ = rj
	goto gZ
g0:
	us = *(*float64)(unsafe.Add(a, uint32(jZ+12)))
	bD = us
	goto c
dB:
	if 86400 <= uint32(ae) {
		kt = F
		he = G
		hf = bp
		hg = C
		hh = ar
		hi = H
		hj = ax
		hk = ae
		hl = v
		hm = I
		hn = V
		ho = A
		hp = B
		hI = W
		hJ = K
		goto eu
	}
	gE = base.B2i32(C&1 == 0)
	goto dC
dD:
	if gE != 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+32)) = 1
		ev = v + 32
		goto dE
	}
	j0 = base.B2i32(uint32(C) < 2000000000)
	if uint32(C) < 2000000000 {
		j4 = j0
		bs = ar
		goto dN
	}
	eP = F
	eQ = G
	eR = j0
	eS = C
	eT = ar
	eU = H
	eV = ax
	eW = ae
	eX = v
	eY = I
	eZ = V
	e0 = A
	e1 = B
	e2 = W
	e3 = K
	goto s
dF:
	j1 = 1
	m.StepsLeft = b - 1
	rz = Fn8618(m, C, 60, j1, ev)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == j1 {
		d = F
		e = G
		f = ev
		g = C
		h = ar
		i = ax
		j = ae
		k = v
		l = I
		n = V
		o = A
		p = B
		r = W
		s = K
		q = 41
		goto a
	}
	ew = rz
	goto dG
dH:
	if ew != 0 {
		eP = F
		eQ = G
		eR = ew
		eS = C
		eT = ar
		eU = H
		eV = ax
		eW = ae
		eX = v
		eY = I
		eZ = V
		e0 = A
		e1 = B
		e2 = W
		e3 = K
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 2000000001
	rC = *(*int32)(unsafe.Add(a, _consts[7]))
	ex = v + 16
	c3 = rC
	goto dI
dJ:
	j2 = 1
	m.StepsLeft = b - 1
	rE = Fn8618(m, C, c3, j2, ex)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == j2 {
		d = F
		e = G
		f = ex
		g = C
		h = c3
		i = ax
		j = ae
		k = v
		l = I
		n = V
		o = A
		p = B
		r = W
		s = K
		q = 42
		goto a
	}
	ey = rE
	goto dK
dL:
	j3 = rG
	goto dM
dO:
	ez = j4
	goto dP
dQ:
	if ez != 0 {
		c8 = ax
		goto dU
	}
	gF = 0
	goto dR
dS:
	c4 = 0
	rK = m.G1
	if rK == 2 {
		goto g5
	}
	c6 = 16898832
	bt = c4
	j5 = c4
	j6 = c4
	gG = c4
g6:
	rU = m.G1
	if rU == 2 {
		goto g7
	}
	eA = c4
g8:
	r1 = m.G1
	if r1 == 0 {
		goto g9
	}
	gH = j5
	aS = j6
ha:
	r5 = m.G1
	if r5 == 0 {
		goto hb
	}
	eB = gH
hc:
	r6 = m.G1
	j8 = 0
	if base.B2i32(r6 == j8)|base.B2i32(eA == j8) != 0 {
		goto hd
	}
	eC = eB
he:
	r9 = m.G1
	if r9 == 0 {
		goto hf
	}
	eD = gG
hg:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(eA == 1) != 0 {
		goto hh
	}
	gI = bt
hi:
	se = m.G1
	if se == 0 {
		goto hj
	}
	gJ = c6
	gK = gI
	gL = eC
hk:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(eA == 2) != 0 {
		goto hl
	}
I:
	sk = m.G1
	if sk == 0 {
		goto hm
	}
J:
	su = m.G1
	if su == 1 {
		d = F
		e = G
		f = ez
		g = C
		h = bs
		i = gF
		j = ae
		k = v
		l = I
		n = V
		o = A
		p = B
		r = W
		s = K
		q = 43
		goto a
	}
	goto dT
g5:
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN - 20
	rO = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(rO)))
	rP = *(*int32)(unsafe.Add(a, uint32(c5)))
	rQ = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	rR = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	rS = *(*int32)(unsafe.Add(a, uint32(c5)+16))
	rT = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = rP
	bt = rT
	j5 = rQ
	j6 = rR
	gG = rS
	goto g6
x:
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = gQ
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 4
	sq = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = gM
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = gO
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(c7)+16)) = gP
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 20
	goto J
g7:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 4
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	eA = r0
	goto g8
g9:
	r2 = m.G0
	j7 = r2 - 16
	m.G0 = j7
	m.StepsLeft = b - 1
	r3 = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	gH = base.B2i32(r4&-3 == 0)
	aS = j7
	goto ha
hb:
	if gH != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bt
	eB = aS + 8
	goto hc
hd:
	m.StepsLeft = b - 1
	r7 = Fn8823(m, eB)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == 1 {
		gM = c6
		gN = bt
		gO = eB
		gP = gG
		gQ = 0
		goto x
	}
	eC = r7
	goto he
hf:
	sa = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	eD = sa
	goto hg
hh:
	m.StepsLeft = b - 1
	sc = Fn3993(m, 0, eC, eD, c6, bt)
	a = m.M
	b = m.StepsLeft
	j9 = 1
	sd = m.G1
	if sd == j9 {
		gM = c6
		gN = bt
		gO = eC
		gP = eD
		gQ = j9
		goto x
	}
	gI = sc
	goto hi
hj:
	sf = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = gI
	sg = *(*int32)(unsafe.Add(a, _consts[13]))
	gJ = sf
	gK = sg
	gL = aS + 12
	goto hk
hl:
	ka = 1
	m.StepsLeft = b - 1
	si = Fn8705(m, gJ, gK, ka, gL)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == ka {
		gM = gJ
		gN = gK
		gO = gL
		gP = eD
		gQ = 2
		goto x
	}
	goto I
hm:
	m.G0 = aS + 16
	goto J
dV:
	kb = base.F64_ne(W, W)
	if kb != 0 {
		gR = kb
		goto K
	}
	kc = base.F64_eq(base.F64_abs(W), math.Float64frombits(uint64(0x7ff0000000000000)))
	if kc != 0 {
		ag = F
		ay = G
		dd = kc
		S = C
		bv = bs
		aA = H
		as = c8
		aB = ae
		Y = v
		T = I
		aC = V
		aD = A
		aE = B
		az = W
		aG = K
		goto g
	}
	kd = base.F64_lt(W, float64(2.298874e+06))
	if kd != 0 {
		gR = kd
		goto K
	}
	ke = base.B2i32(base.F64_gt(W, float64(2.426355e+06)) == 0)
	if base.F64_gt(W, float64(2.426355e+06)) == 0 {
		ag = F
		ay = G
		dd = ke
		S = C
		bv = bs
		aA = H
		as = c8
		aB = ae
		Y = v
		T = I
		aC = V
		aD = A
		aE = B
		az = W
		aG = K
		goto g
	}
	gR = ke
K:
	gS = gR
	goto dW
dX:
	c9 = 0
	sx = m.G1
	if sx == 2 {
		goto hn
	}
	db = 16898777
	bu = c9
	kf = c9
	kg = c9
	gT = c9
ho:
	sH = m.G1
	if sH == 2 {
		goto hp
	}
	eE = c9
hq:
	sO = m.G1
	if sO == 0 {
		goto hr
	}
	gU = kf
	aT = kg
hs:
	sS = m.G1
	if sS == 0 {
		goto ht
	}
	eF = gU
hu:
	sT = m.G1
	ki = 0
	if base.B2i32(sT == ki)|base.B2i32(eE == ki) != 0 {
		goto hv
	}
	eG = eF
hw:
	sW = m.G1
	if sW == 0 {
		goto hx
	}
	eH = gT
hy:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(eE == 1) != 0 {
		goto hz
	}
	gV = bu
hA:
	s1 = m.G1
	if s1 == 0 {
		goto hB
	}
	gW = db
	gX = gV
	gY = eG
hC:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(eE == 2) != 0 {
		goto hD
	}
L:
	s7 = m.G1
	if s7 == 0 {
		goto hE
	}
M:
	th = m.G1
	if th == 1 {
		d = F
		e = G
		f = gS
		g = C
		h = bs
		i = c8
		j = ae
		k = v
		l = I
		n = V
		o = A
		p = B
		r = W
		s = K
		q = 44
		goto a
	}
	goto dY
hn:
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA - 20
	sB = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(sB)))
	sC = *(*int32)(unsafe.Add(a, uint32(da)))
	sD = *(*int32)(unsafe.Add(a, uint32(da)+8))
	sE = *(*int32)(unsafe.Add(a, uint32(da)+12))
	sF = *(*int32)(unsafe.Add(a, uint32(da)+16))
	sG = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = sC
	bu = sG
	kf = sD
	kg = sE
	gT = sF
	goto ho
y:
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = g3
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc + 4
	td = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = gZ
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = g2
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg + 20
	goto M
hp:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 4
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	eE = sN
	goto hq
hr:
	sP = m.G0
	kh = sP - 16
	m.G0 = kh
	m.StepsLeft = b - 1
	sQ = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	gU = base.B2i32(sR&-3 == 0)
	aT = kh
	goto hs
ht:
	if gU != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bu
	eF = aT + 8
	goto hu
hv:
	m.StepsLeft = b - 1
	sU = Fn8823(m, eF)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		gZ = db
		g0 = bu
		g1 = eF
		g2 = gT
		g3 = 0
		goto y
	}
	eG = sU
	goto hw
hx:
	sX = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eH = sX
	goto hy
hz:
	m.StepsLeft = b - 1
	sZ = Fn3993(m, 0, eG, eH, db, bu)
	a = m.M
	b = m.StepsLeft
	kj = 1
	s0 = m.G1
	if s0 == kj {
		gZ = db
		g0 = bu
		g1 = eG
		g2 = eH
		g3 = kj
		goto y
	}
	gV = sZ
	goto hA
hB:
	s2 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = gV
	s3 = *(*int32)(unsafe.Add(a, _consts[13]))
	gW = s2
	gX = s3
	gY = aT + 12
	goto hC
hD:
	kk = 1
	m.StepsLeft = b - 1
	s5 = Fn8705(m, gW, gX, kk, gY)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == kk {
		gZ = gW
		g0 = gX
		g1 = gY
		g2 = eH
		g3 = 2
		goto y
	}
	goto L
hE:
	m.G0 = aT + 16
	goto M
dZ:
	kz = W
	goto d0
d1:
	tk = *(*int32)(unsafe.Add(a, uint32(T)))
	eI = aB | tk&128
	goto d2
d3:
	if eI != 0 {
		bx = eI
		aa = S
		by = bv
		goto d
	}
	g4 = base.B2i32(S == 0)
	goto d4
d5:
	if g4 != 0 {
		goto N
	}
	if S&3 != 0 {
		goto N
	}
	tn = *(*int32)(unsafe.Add(a, uint32(S)))
	eJ = tn & 31
hF:
	km = eJ - 10
	switch km {
	case 0:
		bx = km
		aa = S
		by = eJ
		goto d
	default:
		kp = eJ
	case 5:
		goto hG
	case 11:
		goto hH
	}
hI:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	tr = *(*int32)(unsafe.Add(a, _consts[11]))
	eK = tr
	g6 = kp
	goto d6
hG:
	de = *(*int32)(unsafe.Add(a, uint32(S+12)))
	tp = base.B2i32(de&1 == 0)
	if de&1 == 0 {
		bx = tp
		aa = S
		by = de
		goto d
	}
	tq = base.B2i32(uint32(de) < 2)
	if uint32(de) < 2 {
		goto hJ
	}
	ko = 0
hK:
	g7 = tq
	aU = ko
	goto B
hH:
	to = base.B2i32(uint32(S) < 2)
	if uint32(S) < 2 {
		goto hL
	}
	kn = 0
hM:
	g7 = to
	aU = kn
	goto B
N:
	g5 = base.I32_rotl(S, int32(31))
	if int32(1)<<(uint(g5)%32)&43 != 0 {
		goto hN
	}
	kl = 0
hO:
	if kl != 0 {
		kp = g5
		goto hI
	}
	eJ = S&1 | 20
	goto hF
hN:
	kl = base.B2i32(uint32(g5) <= 5)
	goto hO
hL:
	kn = 6
	goto hM
hJ:
	ko = 6
	goto hK
d7:
	kq = 1
	m.StepsLeft = b - 1
	tt = Fn8618(m, S, eK, kq, Y)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == kq {
		d = ag
		e = ay
		f = eK
		g = S
		h = g6
		i = as
		j = aB
		k = Y
		l = T
		n = aC
		o = aD
		p = aE
		r = az
		s = aG
		q = 45
		goto a
	}
	kr = tt
	goto d8
d9:
	ks = base.B2i32(aU == 0)
	if aU == 0 {
		bx = ks
		aa = S
		by = aU
		goto d
	}
	if as != 0 {
		bx = ks
		aa = S
		by = aU
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Y)+204))
	if aH == 0 {
		a1 = aH
		goto i
	}
	if aH&3 != 0 {
		a1 = aH
		goto i
	}
	tw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if tw&31 != 15 {
		a1 = aH
		goto i
	}
	tx = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if tx != 3 {
		a1 = aH
		goto i
	}
	ty = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	a1 = ty
i:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a1
	eL = base.B2i32(a1 == 0)
	bw = a1
	goto ea
eb:
	if eL != 0 {
		eM = eL
		goto C
	}
	g8 = bw & 3
	if g8 != 0 {
		eM = g8
		goto C
	}
	g9 = g8
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn4460(m, ag, bw)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		d = ag
		e = ay
		f = g9
		g = bw
		h = aU
		i = as
		j = aB
		k = Y
		l = T
		n = aC
		o = aD
		p = aE
		r = az
		s = aG
		q = 46
		goto a
	}
	goto ee
ef:
	tD = *(*int32)(unsafe.Add(a, uint32(Y)+200))
	dg = eM
	dh = bw
	bz = 1
	bA = tD
	bB = 4
	goto u
eg:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+204))
	if aI == 0 {
		a2 = aI
		goto j
	}
	if aI&3 != 0 {
		a2 = aI
		goto j
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if tF&31 != 15 {
		a2 = aI
		goto j
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	if tG != 3 {
		a2 = aI
		goto j
	}
	tH = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	a2 = tH
j:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a2
	a3 = base.B2i32(a2 == 0)
	df = a2
	goto eh
ei:
	if a3 != 0 {
		goto t
	}
	if df&3 != 0 {
		goto t
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn4460(m, ag, df)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		d = ag
		e = ay
		f = a3
		g = aa
		h = df
		i = as
		j = aB
		k = Y
		l = T
		n = aC
		o = aD
		p = aE
		r = az
		s = aG
		q = 47
		goto a
	}
	goto t
el:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = aB
	tM = *(*int32)(unsafe.Add(a, uint32(Y)+200))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = tM
	if aa == 0 {
		aF = aa
		goto k
	}
	if aa&3 != 0 {
		aF = aa
		goto k
	}
	tN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if tN&31 != 15 {
		aF = aa
		goto k
	}
	tO = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if tO != 3 {
		aF = aa
		goto k
	}
	tP = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	aF = tP
k:
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = aF
	ha = 131
	hb = 28
	if aF == 0 {
		dg = a3
		dh = aF
		bz = ha
		bA = as
		bB = hb
		goto u
	}
	if aF&3 != 0 {
		dg = a3
		dh = aF
		bz = ha
		bA = as
		bB = hb
		goto u
	}
	eN = aF
	hc = ha
	hd = hb
	goto em
en:
	m.StepsLeft = b - 1
	Fn4460(m, ag, eN)
	a = m.M
	b = m.StepsLeft
	tR = m.G1
	if tR == 1 {
		d = ag
		e = ay
		f = a3
		g = eN
		h = hc
		i = as
		j = hd
		k = Y
		l = T
		n = aC
		o = aD
		p = aE
		r = az
		s = aG
		q = 48
		goto a
	}
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(bB+T))) = bA
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(T)+12)) = base.F32_demote_f64(az)
	goto eq
er:
	m.StepsLeft = b - 1
	Fn8502(m, ag, ay)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		d = ag
		e = ay
		f = dg
		g = dh
		h = bz
		i = bA
		j = bB
		k = Y
		l = T
		n = aC
		o = aD
		p = aE
		r = az
		s = aG
		q = 49
		goto a
	}
	goto es
et:
	m.G0 = Y + 208
	m.StepsLeft = b
	return ag
ev:
	tX = *(*int32)(unsafe.Add(a, _consts[8]))
	eO = tX
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn3986(m, eO, 16840749, 0)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		d = eO
		e = he
		f = hf
		g = hg
		h = hh
		i = hj
		j = hk
		k = hl
		l = hm
		n = hn
		o = ho
		p = hp
		r = hI
		s = hJ
		q = 50
		goto a
	}
	goto ey
ez:
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	t2 = *(*int32)(unsafe.Add(a, _consts[8]))
	hq = t2
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn3986(m, hq, 16840770, 0)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		d = hq
		e = eQ
		f = eR
		g = eS
		h = eT
		i = eV
		j = eW
		k = eX
		l = eY
		n = eZ
		o = e0
		p = e1
		r = e2
		s = e3
		q = 51
		goto a
	}
	goto eD
eE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, qY, qZ, q0, q1, q2, i, q3, q4, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, h, p, c int32
	var q, lN, lO, lP, h1, eA, lQ, lR, eB, h2, eC, bU, eD, lS, c8, y int32
	var z, eE, h3, rp, rq, rr, rs, rt, ru, rv, r, rw, rx, eF, c9, h4 int32
	var lT, lU, s, bV, eG, eH, bW, d, ry, lV, rz, rA, rB, rC, rD, bv int32
	var rE, rF, rG, rH, rI, rJ, rK, aY, lW, lX, lY, lZ, l4, eI, rL, rM int32
	var rN, rO, rP, rQ, rR, eJ, rS, rT, eK, da, l5, eL, aZ, bX, rU, bw int32
	var bY, bZ, l6, l7, h5, b0, h6, db, l8, h7, l9, ma, eM, eN, mb, mc int32
	var rV, md, eO, eP, b1, me, dc, dd, bx, de, rW, mf, df, rX, rY, rZ int32
	var r0, r1, dg, r2, r3, r4, r5, r6, b2, mg, h8, mh, b3, r7, r8, r9 int32
	var sa, sb, sc, sd, dh, se, sf, mi, mj, eQ, by, sg, mk, sh, si, ab int32
	var sj, b4, sk, sl, ml, mm, h9, di, dj, sm, eR, ia, ib, sn, mn, so int32
	var sp, mo, sq, sr, ic, ss, mp, st, id, mq, mr, su, sv, sw, eS, eT int32
	var eU, sx, sy, sz, eV, eW, eX, eY, eZ, sA, sB, sC, sD, sE, sF, dk int32
	var sG, sH, sI, ms, sJ, aH, sK, sL, mt, mu, ie, e0, e1, sM, dl, mv int32
	var ig, ih, ii, sN, mw, sO, sP, mx, my, sQ, mz, sR, dm, mA, e2, e3 int32
	var e4, e5, dn, do, sS, ij, ik, il, im, in, e6, sT, sU, sV, io, ip int32
	var iq, ir, is, it, iu, sW, sX, sY, sZ, s0, s1, bz, s2, s3, s4, s5 int32
	var s6, s7, iv, s8, s9, mB, aI, ta, e7, tb, e8, tc, mC, e9, td, iw int32
	var b5, mD, mE, mF, mG, ix, mH, mI, mJ, iy, mK, mL, te, dp, mM, mN int32
	var dq, fa, j, o, tf, mO, mP, fb, tg, b6, th, ti, tj, tk, tl, bA int32
	var tm, tn, to, tp, tq, tr, ts, iz, dr, iA, mQ, mR, fc, fd, tt, tu int32
	var tv, tw, tx, ty, tz, fe, tA, tB, mS, ff, fg, tC, tD, fh, tE, mT int32
	var mU, tF, tG, ds, tH, mV, fi, tI, mW, tJ, mX, tK, b7, tL, mY, tM int32
	var mZ, iB, iC, tN, tO, tP, iD, tQ, iE, iF, iG, iH, iI, tR, tS, tT int32
	var tU, tV, tW, bB, tX, tY, tZ, m0, m1, t0, m2, m3, m4, g, t1, iJ int32
	var m5, iK, m6, t2, iL, dt, fj, fk, du, v, t3, iM, iN, k, t4, m7 int32
	var ao, m8, w, ac, m9, aJ, ak, aa, dv, fl, bC, aw, na, ax, t5, b8 int32
	var dw, iO, nb, t6, nc, iP, nd, iQ, ne, iR, nf, iS, iT, t7, ng, bD int32
	var nh, aK, aL, ni, nj, aM, nk, nl, t8, aN, nm, aO, nn, no, bE, fm int32
	var b9, iU, t9, np, ca, dx, nq, nr, ns, nt, nu, fn, nv, iV, iW, iX int32
	var iY, ua, ub, nw, dy, uc, nx, ny, nz, ud, dz, iZ, dA, dB, dC, dD int32
	var dE, dF, dG, dH, ue, dI, uf, ug, uh, ui, uj, dJ, uk, ul, um, un int32
	var uo, cb, nA, i0, nB, cc, up, uq, ur, us, ut, uu, uv, dK, uw, ux int32
	var nC, nD, fo, bF, uy, nE, uz, uA, ad, uB, cd, uC, uD, nF, nG, i1 int32
	var dL, dM, uE, fp, i2, i3, uF, nH, uG, uH, nI, uI, uJ, i4, uK, nJ int32
	var uL, i5, nK, nL, uM, uN, uO, fq, fr, fs, uP, uQ, uR, ft, fu, fv int32
	var fw, fx, uS, uT, uU, uV, uW, uX, dN, uY, uZ, u0, nM, u1, ay, u2 int32
	var fy, u3, nN, nO, nP, nQ, nR, i6, fz, fA, u4, dO, nS, i7, i8, i9 int32
	var u5, u6, u7, nT, nU, u8, nV, u9, dP, va, fB, fC, fD, fE, vb, vc int32
	var vd, dQ, dR, fF, dS, fG, ce, dT, dU, dV, dW, dX, dY, dZ, ve, ap int32
	var aP, ja, cf, jb, bG, aq, ar, fH, cg, as, jc, jd, vf, je, nW, a0 int32
	var nX, nY, nZ, n0, n1, aQ, aR, jf, a1, vg, bH, az, bI, ch, vh, n2 int32
	var n3, n4, fI, vi, jg, jh, ji, vj, jj, fJ, n5, fK, fL, fM, fN, fO int32
	var fP, n6, ci, d0, jk, jl, cj, ck, cl, cm, cn, co, cp, cq, bJ, cr int32
	var cs, ct, cu, vk, vl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, vm, fQ, n7, n8, n9, oa, jz, ob, jA, jB, jC, jD, jE, fR int32
	var jF, jG, jH, jI, jJ, fS, jK, jL, jM, jN, jO, jP, jQ, jR, jS, vn int32
	var oc, vo, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, vp, d1, od, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on, oo, jT, op, oq, or, jU, os, ot, ou, ov int32
	var ow, ox, oy, oz, oA, oB, oC, vq, vr, oD, a2, a3, cv, a4, gg, aS int32
	var a5, a6, aT, aA, aB, a7, a8, aU, a9, ba, bb, bc, bd, aC, be, bf int32
	var bg, vs, cw, jV, vt, vu, jW, oE, oF, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, bK, cO, cP, cQ, cR, cS int32
	var vv, gh, vw, oG, oH, oI, vx, oJ, gi, gj, gk, d2, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, bL, gz, gA, gB, gC, gD, vy int32
	var vz, gE, vA, vB, vC, vD, vE, gF, vF, vG, vH, vI, gG, jX, jY, jZ int32
	var vJ, vK, vL, vM, vN, vO, vP, j0, vQ, vR, gH, vS, oK, oL, vT, vU int32
	var d3, vV, vW, vX, vY, j1, j2, j3, vZ, v0, oM, v1, oN, v2, oO, oP int32
	var oQ, oR, oS, v3, v4, v5, v6, v7, v8, gI, v9, wa, wb, oT, wc, j4 int32
	var wd, we, gJ, gK, wf, wg, wh, u, d4, bM, bh, bN, al, bO, bi, bj int32
	var am, t, cT, bk, l, ae, aV, af, x, bl, ag, Y, aW, ah, wi, wj int32
	var gL, wk, d5, wl, wm, wn, wo, wp, d6, wq, wr, ws, wt, wu, cU, oU int32
	var j5, oV, cV, wv, ww, wx, wy, wz, wA, wB, d7, wC, wD, oW, oX, gM int32
	var bP, wE, oY, wF, wG, ai, wH, cW, wI, wJ, oZ, o0, j6, d8, d9, wK int32
	var gN, j7, j8, wL, o1, wM, wN, o2, wO, wP, j9, wQ, o3, wR, ka, o4 int32
	var o5, wS, wT, wU, gO, gP, gQ, wV, wW, wX, gR, gS, gT, gU, gV, wY int32
	var wZ, w0, w1, w2, w3, ea, w4, w5, w6, o6, w7, Z, w8, kb, w9, o7 int32
	var o8, kc, xa, xb, xc, o9, xd, pa, pb, gW, kd, gX, xe, eb, pc, ke int32
	var kf, kg, xf, xg, xh, pd, pe, xi, pf, xj, bQ, gY, pg, ph, pi, pj int32
	var pk, xk, pl, pm, ec, gZ, kh, ki, an, pn, xl, kj, g0, po, pp, pq int32
	var pr, ps, at, cX, kk, g1, kl, g2, km, xm, pt, pu, ed, bR, pv, g3 int32
	var g4, pw, px, cY, py, kn, pz, pA, ee, pB, pC, ko, bm, aD, bn, g5 int32
	var bo, bS, e, cZ, aX, aj, aE, au, av, xn, pD, g6, kp, g7, pE, g8 int32
	var kq, kr, pF, xo, g9, pG, ef, ha, ks, kt, ku, pH, kv, kw, hb, pI int32
	var kx, ky, hc, kz, pJ, pK, kA, kB, hd, kC, he, pL, pM, hf, xp, kD int32
	var kE, pN, xq, hg, pO, eg, hh, kF, kG, kH, kI, pP, kJ, kK, hi, pQ int32
	var kL, kM, kN, kO, pR, kP, hj, kQ, hk, kR, kS, kT, eh, c0, c1, xr int32
	var pS, xs, pT, kU, pU, xt, xu, xv, hl, ei, xw, pV, xx, xy, xz, xA int32
	var xB, kV, xC, xD, xE, hm, hn, pW, xF, xG, xH, xI, xJ, xK, xL, pX int32
	var xM, xN, pY, ej, xO, pZ, xP, xQ, kW, xR, xS, xT, xU, p0, xV, xW int32
	var p1, kX, xX, xY, xZ, x0, x1, x2, kY, x3, x4, x5, p2, x6, bT, x7 int32
	var ho, x8, x9, p3, kZ, p4, ya, yb, yc, hp, hq, yd, k0, ye, yf, yg int32
	var yh, yi, ek, yj, yk, yl, ym, yn, aF, el, bp, p5, c2, yo, yp, yq int32
	var yr, ys, yt, yu, em, yv, en, yw, yx, k1, k2, yy, p6, yz, yA, c3 int32
	var yB, p7, yC, bq, eo, yD, yE, yF, p8, yG, yH, p9, yI, k3, yJ, yK int32
	var hr, yL, yM, yN, qa, qb, yO, ep, hs, ht, yP, yQ, yR, hu, hv, hw int32
	var hx, yS, yT, yU, yV, yW, yX, eq, yY, yZ, y0, hy, y1, qc, y2, k4 int32
	var hz, y3, k5, y4, y5, y6, y7, y8, k6, y9, za, zb, hA, qd, qe, zc int32
	var zd, ze, zf, zg, zh, zi, hB, zj, zk, k7, br, hC, zl, qf, zm, zn int32
	var c4, zo, zp, hD, zq, zr, hE, hF, zs, qg, zt, zu, er, c5, zv, zw int32
	var hG, zx, zy, zz, k8, k9, zA, la, lb, lc, ld, zB, zC, zD, zE, zF int32
	var zG, le, zH, zI, zJ, qh, zK, hH, zL, zM, zN, hI, lf, zO, zP, zQ int32
	var es, lg, lh, li, zR, zS, zT, hJ, hK, hL, hM, hN, hO, et, hP, hQ int32
	var hR, zU, eu, zV, zW, zX, zY, zZ, ev, z0, z1, z2, z3, z4, ew, c6 int32
	var qi, qj, lj, z5, z6, z7, z8, z9, Aa, Ab, hS, Ac, Ad, qk, Ae, Af int32
	var lk, bs, Ag, hT, Ah, ql, Ai, Aj, hU, Ak, Al, hV, Am, An, qm, Ao int32
	var ll, Ap, Aq, Ar, lm, ln, lo, As, qn, At, Au, Av, lp, lq, lr, ls int32
	var lt, Aw, Ax, Ay, Az, AA, AB, ex, AC, AD, AE, AF, AG, qo, bt, ey int32
	var hW, lu, bu, lv, hX, ez, hY, lw, AH, c7, lx, qp, ly, qq, qr, qs int32
	var qt, qu, qv, lz, lA, lB, qw, qx, qy, qz, qA, qB, qC, qD, qE, AI int32
	var qF, qG, qH, qI, lC, lD, qJ, qK, qL, AJ, lE, lF, lG, AK, qM, qN int32
	var qO, qP, qQ, hZ, lH, lI, AL, AM, lJ, qR, lK, lL, AN, AO, AP, qS int32
	var AQ, AR, qT, AS, qU, aG, AT, lM, AU, qV, qW, qX, AV, h0, AW, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, AX, AY, AZ, A0, A1, A2, n, A3, A4, A5 int32
	var A6 int64
	_, _ = yE, At
	f = 0
	qY = m.G1
	if qY == 2 {
		goto an
	}
	h = l0
	p = l1
	c = l2
	q = l3
	lN = f
	lO = f
	lP = f
	h1 = f
	eA = f
	lQ = f
	lR = f
	eB = f
	h2 = f
	eC = f
	bU = f
	eD = f
	lS = f
	c8 = f
	y = f
	z = f
	eE = f
	h3 = f
ao:
	rp = m.G1
	if rp == 2 {
		goto ap
	}
	r = f
aq:
	rw = m.G1
	if rw == 0 {
		goto ar
	}
	s = lN
	bV = lO
	eG = lP
	eH = lQ
	bW = lR
	d = lS
as:
	ry = m.G1
	lV = 0
	if base.B2i32(ry == lV)|base.B2i32(r == lV) != 0 {
		goto at
	}
au:
	s6 = m.G1
	if s6 == 0 {
		goto av
	}
	iv = eG
aw:
	s8 = m.G1
	if s8 == 0 {
		goto ax
	}
	dq = iv
	fa = h1
	j = h2
	o = h3
ay:
	tf = m.G1
	if tf == 0 {
		goto az
	}
	fb = fa
aA:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(r == 1) != 0 {
		goto aB
	}
	m2 = eC
aC:
	m3 = dq
	m4 = fb
	g = m2
aD:
	t1 = m.G1
	if t1 == 0 {
		goto aE
	}
	iL = m3
	dt = m4
	fj = eA
	fk = eB
	du = eD
	v = eE
aF:
	t3 = m.G1
	if t3 == 0 {
		goto aG
	}
	iM = iL
	iN = eH
	k = c8
aH:
	t4 = m.G1
	if t4 == 0 {
		goto aI
	}
	dz = s
	iZ = bV
	dA = iM
	dB = dt
	dC = fj
	dD = iN
	dE = bW
	dF = fk
	dG = bU
	dH = du
aJ:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(r == 2) != 0 {
		goto aK
	}
	ay = iZ
aL:
	u2 = m.G1
	if u2 != 0 {
		goto aM
	}
	fy = ay & 3
aN:
	u3 = m.G1
	if u3 == 0 {
		goto aO
	}
	nR = fy
	i6 = dz
	fz = dA
	fA = dD
aP:
	u4 = m.G1
	if u4 == 0 {
		goto aQ
	}
	i8 = nR
	i9 = i6
aR:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(r == 3) != 0 {
		goto aS
	}
aT:
	u7 = m.G1
	if u7 == 0 {
		goto aU
	}
	nT = i8
	nU = i9
aV:
	u8 = m.G1
	if u8 == 0 {
		goto aW
	}
	fB = nT
	fC = nU
	fD = fz
	fE = fA
H:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(r == 4) != 0 {
		goto aX
	}
aY:
	vd = m.G1
	if vd == 0 {
		goto aZ
	}
	dQ = fB
	dR = fC
	fF = ay
	dS = fD
	fG = dB
	ce = dC
	dT = fE
	dU = dE
	dV = dF
	dW = dG
	dX = dH
	dY = y
	dZ = z
n:
	ve = m.G1
	if ve == 0 {
		goto a0
	}
	ap = dQ
	aP = dR
	ja = fF
	cf = dS
	jb = fG
	bG = ce
	aq = dT
	ar = dU
	fH = dV
	cg = dW
	as = dX
	jc = dY
	jd = dZ
I:
	vf = m.G1
	if vf == 0 {
		goto a1
	}
	cj = ap
	ck = aP
	cl = ja
	cm = cf
	cn = jb
	co = bG
	cp = aq
	cq = ar
	bJ = fH
	cr = cg
	cs = as
	ct = jc
	cu = jd
e:
	vk = m.G1
	if vk == 0 {
		goto a2
	}
	jm = cj
	jn = ck
	jo = cl
	jp = cm
	jq = cn
	jr = co
	js = cp
	jt = cq
	ju = bJ
	jv = cr
	jw = cs
	jx = ct
	jy = cu
J:
	vm = m.G1
	if vm == 0 {
		goto a3
	}
	n7 = jo
	n8 = jt
	n9 = jw
	oa = jy
a4:
	jz = h
	ob = jm
	jA = c
	jB = q
	jC = jn
	jD = n7
	jE = jp
	fR = jq
	jF = jr
	jG = js
	jH = n8
	jI = ju
	jJ = j
	fS = g
	jK = jv
	jL = n9
	jM = r
	jN = d
	jO = k
	jP = jx
	jQ = oa
	jR = v
	jS = o
a5:
	vn = m.G1
	if vn == 0 {
		goto a6
	}
	fT = jz
	fU = ob
	fV = jA
	fW = jB
	fX = jC
	fY = jD
	fZ = jE
	f0 = fR
	f1 = jF
	f2 = jG
	f3 = jH
	f4 = jI
	f5 = jJ
	f6 = fS
	f7 = jK
	f8 = jL
	f9 = jM
	ga = jN
	gb = jO
	gc = jP
	gd = jQ
	ge = jR
	gf = jS
o:
	vp = m.G1
	if vp == 0 {
		goto a7
	}
	od = fY
	oe = f3
	of = f8
	og = gc
	oh = gd
a8:
	oi = fT
	oj = fU
	ok = fV
	ol = fW
	om = fX
	on = od
	oo = fZ
	jT = f0
	op = f1
	oq = f2
	or = oe
	jU = f4
	os = f5
	ot = f6
	ou = f7
	ov = of
	ow = f9
	ox = ga
	oy = gb
	oz = og
	oA = oh
	oB = ge
	oC = gf
a9:
	vq = m.G1
	if vq == 0 {
		goto ba
	}
	oD = op
bb:
	a2 = oi
	a3 = oj
	cv = ok
	a4 = ol
	gg = om
	aS = on
	a5 = oo
	a6 = jT
	aT = oD
	aA = oq
	aB = or
	a7 = jU
	a8 = os
	aU = ot
	a9 = ou
	ba = ov
	bb = ow
	bc = ox
	bd = oy
	aC = oz
	be = oA
	bf = oB
	bg = oC
p:
	vs = m.G1
	if vs == 0 {
		goto bc
	}
	oE = cv
	oF = gg
bd:
	cx = a2
	cy = a3
	cz = oE
	cA = a4
	cB = oF
	cC = aS
	cD = a5
	cE = a6
	cF = aT
	cG = aA
	cH = aB
	cI = a7
	cJ = a8
	cK = aU
	cL = a9
	cM = ba
	cN = bb
	bK = bc
	cO = bd
	cP = aC
	cQ = be
	cR = bf
	cS = bg
c:
	vv = m.G1
	if vv == 0 {
		goto be
	}
	oJ = cz
bf:
	gi = cx
	gj = cy
	gk = oJ
	d2 = cA
	gl = cB
	gm = cC
	gn = cD
	gp = cE
	gq = cF
	gr = cG
	gs = cH
	gt = cI
	gu = cJ
	gv = cK
	gw = cL
	gx = cM
	gy = cN
	bL = bK
	gz = cO
	gA = cP
	gB = cQ
	gC = cR
	gD = cS
bg:
	vy = m.G1
	if vy|d2 == 0 {
		goto bh
	}
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(gy == 5) != 0 {
		goto bi
	}
	j4 = gi
bj:
	wd = m.G1
	if wd == 0 {
		goto bk
	}
	gJ = j4
	gK = gj
bl:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(gy == 6) != 0 {
		goto bm
	}
bn:
	wh = m.G1
	if wh == 0 {
		goto bo
	}
	u = gJ
	d4 = gK
	bM = gk
	bh = d2
	bN = gl
	al = gm
	bO = gn
	bi = gp
	bj = gq
	am = gr
	t = gs
	cT = gt
	bk = gu
	l = gv
	ae = gw
	aV = gx
	af = gy
	x = bL
	bl = gz
	ag = gA
	Y = gB
	aW = gC
	ah = gD
f:
	wi = m.G1
	if wi == 0 {
		goto bp
	}
	gL = d4
bq:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(af == 7) != 0 {
		goto br
	}
	Z = cT
bs:
	w8 = m.G1
	if w8 != 0 {
		goto bt
	}
	kb = Z & 3
bu:
	w9 = m.G1
	if kb|w9 == 0 {
		goto bv
	}
	kc = kb
bw:
	xa = m.G1
	if base.B2i32(xa == 0)|base.B2i32(af == 8) != 0 {
		goto bx
	}
by:
	xc = m.G1
	if xc == 0 {
		goto bz
	}
	o9 = kc
bA:
	xd = m.G1
	if xd == 0 {
		goto bB
	}
	gW = bM
	kd = bN
	gX = bO
bC:
	xe = m.G1
	if xe == 0 {
		goto bD
	}
	kf = o9
	kg = kd
bE:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(af == 9) != 0 {
		goto bF
	}
bG:
	xh = m.G1
	if xh == 0 {
		goto bH
	}
	pd = kf
	pe = kg
bI:
	xi = m.G1
	if xi == 0 {
		goto bJ
	}
	bm = pd
	aD = gW
	bn = bh
	g5 = pe
	bo = al
	bS = gX
	e = bi
	cZ = bj
	aX = am
	aj = bk
	aE = aV
	au = bl
	av = aW
bK:
	xn = m.G1
	if xn == 0 {
		goto bL
	}
	eh = bm
	c0 = g5
	c1 = bo
bM:
	xr = m.G1
	if xr == 0 {
		goto bN
	}
	hl = eh
	ei = aD
bO:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(af == 10) != 0 {
		goto bP
	}
	bT = c0
bQ:
	x7 = m.G1
	if x7 != 0 {
		goto bR
	}
	ho = base.B2i32(bT != 2)
bS:
	x8 = m.G1
	if x8 == 0 {
		goto bT
	}
	hp = ho
	hq = ei
bU:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(af == 11) != 0 {
		goto bV
	}
	qc = hp
bW:
	y2 = m.G1
	if y2 == 0 {
		aG = u
		goto b
	}
	k4 = qc
	hz = hq
bX:
	y3 = m.G1
	if base.B2i32(y3 == 0)|base.B2i32(af == 12) != 0 {
		goto bY
	}
	hH = k4
bZ:
	zL = m.G1
	if zL == 0 {
		goto b0
	}
	hI = u
	lf = hH
b1:
	zO = m.G1
	if base.B2i32(zO == 0)|base.B2i32(af == 13) != 0 {
		goto b2
	}
b3:
	zQ = m.G1
	if zQ == 0 {
		goto b4
	}
	es = hI
	lg = lf
	lh = hz
	li = bT
K:
	zR = m.G1
	if zR == 0 {
		goto b5
	}
	hJ = es
	hK = lg
	hL = lh
	hM = bn
	hN = li
	hO = c1
	et = bS
	hP = cZ
	hQ = aX
	hR = l
L:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(af == 14) != 0 {
		goto b6
	}
b7:
	AG = m.G1
	if AG != 0 {
		goto b8
	}
	qo = et
b9:
	bt = hJ
	ey = hK
	hW = hL
	lu = hM
	bu = qo
	lv = hO
	hX = et
	ez = hP
	hY = hQ
	lw = hR
M:
	AH = m.G1
	if AH == 0 {
		goto ca
	}
	qH = ey
	qI = hW
	lC = bu
	lD = lv
	qJ = hX
	qK = hY
	qL = t
cb:
	AJ = m.G1
	if AJ == 0 {
		goto cc
	}
	lJ = qH
	qR = lC
	lK = lD
	lL = qJ
cd:
	AN = m.G1
	if base.B2i32(AN == 0)|base.B2i32(af == 15) != 0 {
		goto ce
	}
	qS = lJ
cf:
	AQ = m.G1
	if AQ == 0 {
		goto cg
	}
ch:
	AS = m.G1
	if AS == 0 {
		goto ci
	}
cj:
	aG = bt
b:
	AT = m.G1
	if AT == 0 {
		goto ck
	}
cl:
	h0 = x
q:
	AW = m.G1
	if AW == 0 {
		goto cm
	}
cn:
	m.StepsLeft = b
	return
an:
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 - 88
	q2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(q2)))
	q3 = *(*int32)(unsafe.Add(a, uint32(i)))
	q4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q8 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	q9 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ra = *(*int32)(unsafe.Add(a, uint32(i)+32))
	rb = *(*int32)(unsafe.Add(a, uint32(i)+36))
	rc = *(*int32)(unsafe.Add(a, uint32(i)+40))
	rd = *(*int32)(unsafe.Add(a, uint32(i)+44))
	re = *(*int32)(unsafe.Add(a, uint32(i)+48))
	rf = *(*int32)(unsafe.Add(a, uint32(i)+52))
	rg = *(*int32)(unsafe.Add(a, uint32(i)+56))
	rh = *(*int32)(unsafe.Add(a, uint32(i)+60))
	ri = *(*int32)(unsafe.Add(a, uint32(i)+64))
	rj = *(*int32)(unsafe.Add(a, uint32(i)+68))
	rk = *(*int32)(unsafe.Add(a, uint32(i)+72))
	rl = *(*int32)(unsafe.Add(a, uint32(i)+76))
	rm = *(*int32)(unsafe.Add(a, uint32(i)+80))
	rn = *(*int32)(unsafe.Add(a, uint32(i)+84))
	ro = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = q3
	p = ro
	c = q4
	q = q5
	lN = q6
	lO = q7
	lP = q8
	h1 = q9
	eA = ra
	lQ = rb
	lR = rc
	eB = rd
	h2 = re
	eC = rf
	bU = rg
	eD = rh
	lS = ri
	c8 = rj
	y = rk
	z = rl
	eE = rm
	h3 = rn
	goto ao
a:
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AY))) = X
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 + 4
	A2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(A2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = W
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 + 88
	m.StepsLeft = b
	return
ap:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 4
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	r = rv
	goto aq
ar:
	rx = m.G0
	eF = rx - 48
	m.G0 = eF
	c9 = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = c9 + 1
	lT = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	lU = lT - 14
	if lT == 32 {
		c9 = h4
		goto N
	}
	if 4294967290 < uint32(lU) {
		c9 = h4
		goto N
	}
	s = c9
	bV = h4
	eG = eF + 32
	eH = lU
	bW = eF
	d = eF
	goto as
at:
	rz = m.G1
	if rz == 2 {
		goto co
	}
	aY = s
	lW = f
	lX = f
	lY = f
	lZ = f
	l4 = f
	eI = eG
cp:
	rL = m.G1
	if rL == 2 {
		goto cq
	}
	eJ = f
cr:
	rS = m.G1
	if rS == 0 {
		goto cs
	}
	eK = lW
	da = lX
	l5 = f
	eL = lY
	aZ = lZ
	bX = l4
ct:
	rU = m.G1
	if rU == 0 {
		goto cu
	}
	dc = aY
	dd = eK
	bx = da
	de = eL
cv:
	rW = m.G1
	mf = 0
	if base.B2i32(rW == mf)|base.B2i32(eJ == mf) != 0 {
		goto cw
	}
	aH = bX
cx:
	sK = m.G1
	if sK == 0 {
		goto cy
	}
	ie = dc
	e0 = dd
	e1 = de
cz:
	sM = m.G1
	if sM == 0 {
		goto cA
	}
	ih = ie
	ii = aZ
cB:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(eJ == 1) != 0 {
		goto cC
	}
cD:
	sP = m.G1
	if sP == 0 {
		goto cE
	}
	mx = ih
	my = ii
cF:
	sQ = m.G1
	if sQ == 0 {
		goto cG
	}
	mA = my
cH:
	e2 = mx
	e3 = e0
	e4 = bx
	e5 = e1
	dn = mA
	do = aH
r:
	sS = m.G1
	if sS == 0 {
		goto cI
	}
	ij = e2
	ik = e3
	il = e4
	im = e5
	in = dn
	e6 = do
O:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(eJ == 2) != 0 {
		goto cJ
	}
cK:
	sV = m.G1
	if sV == 0 {
		goto cL
	}
P:
	s5 = m.G1
	if s5 == 1 {
		A = h
		B = p
		C = c
		D = q
		E = s
		F = bV
		G = eG
		H = h1
		I = eA
		J = eH
		K = bW
		L = eB
		N = h2
		O = eC
		P = bU
		Q = eD
		R = d
		S = c8
		T = y
		U = z
		V = eE
		W = h3
		X = 0
		goto a
	}
	goto au
co:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 28
	rD = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(bv)))
	rF = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	rH = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	rI = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	rJ = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	rK = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	aY = rF
	lW = rG
	lX = rK
	lY = rH
	lZ = rI
	l4 = rJ
	eI = rE
	goto cp
s:
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = iu
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 4
	s1 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = eI
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = io
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = ip
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ir
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = is
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = it
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = iq
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 28
	goto P
cq:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 4
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	eJ = rR
	goto cr
cs:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	eK = 8
	da = 3
	l5 = rT - 43
	eL = 16777966
	aZ = 0
	bX = 2
	goto ct
cu:
	switch l5 {
	case 0:
		goto cM
	default:
		e2 = aY
		e3 = eK
		e4 = da
		e5 = eL
		dn = aZ
		do = bX
		goto r
	case 2:
		goto cN
	case 30:
		bw = eK
		bY = da
		bZ = eL
	case 35:
		goto cO
	}
t:
	if bw == 0 {
		goto cP
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if l6 == 0 {
		goto cQ
	}
	l7 = 1
	h5 = aY + l7
	b0 = bZ
	h6 = bw - l7
	db = l6
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if db != l8 {
		eM = b0
		eN = db
		goto u
	}
	if l8 == 0 {
		eM = b0
		eN = db
		goto u
	}
	if h6 == 0 {
		eM = b0
		eN = db
		goto u
	}
	h7 = 1
	l9 = b0 + h7
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	if ma != 0 {
		h5 = h5 + h7
		b0 = l9
		h6 = h6 - h7
		db = ma
		goto cR
	}
	eM = l9
	eN = 0
u:
	mb = eM
	mc = eN
cS:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	md = mc - rV
cT:
	if md != 0 {
		e2 = aY
		e3 = bw
		e4 = bY
		e5 = bZ
		dn = aZ
		do = bX
		goto r
	}
	eO = aY + bw
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = eO + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if b1 == 32 {
		eO = eP
		goto Q
	}
	me = base.B2i32(4294967290 < uint32(base.I32_extend8_s(b1)-14))
	if 4294967290 < uint32(base.I32_extend8_s(b1)-14) {
		eO = eP
		goto Q
	}
	if b1 != 0 {
		e2 = eP
		e3 = b1
		e4 = bY
		e5 = me
		dn = aZ
		do = bX
		goto r
	}
	dc = eP
	dd = b1
	bx = bY
	de = me
	goto cv
cO:
	bw = 3
	bY = 0
	bZ = 16922869
	goto t
cN:
	bw = 9
	bY = 65533
	bZ = 16777955
	goto t
cM:
	bw = 9
	bY = da
	bZ = 16777965
	goto t
cP:
	md = 0
	goto cT
cQ:
	mb = bZ
	mc = 0
	goto cS
cw:
	df = 0
	rX = m.G1
	if rX == 2 {
		goto cU
	}
	b2 = 1
	mg = df
	h8 = df
	mh = df
	b3 = df
cV:
	r7 = m.G1
	if r7 == 2 {
		goto cW
	}
	dh = df
cX:
	se = m.G1
	if se == 0 {
		goto cY
	}
	eQ = mg
	by = mh
cZ:
	sg = m.G1
	mk = 0
	if base.B2i32(sg == mk)|base.B2i32(dh == mk) != 0 {
		goto c0
	}
	ab = h8
c1:
	sj = m.G1
	if sj != 0 {
		goto c2
	}
	b4 = base.B2i32(ab == 0)
c3:
	sk = m.G1
	if sk == 0 {
		goto c4
	}
	h9 = b4
	di = by
	dj = b3
c5:
	sm = m.G1
	if sm == 0 {
		goto c6
	}
	ib = h9
c7:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(dh == 1) != 0 {
		goto c8
	}
c9:
	sp = m.G1
	if sp == 0 {
		goto da
	}
	mo = ib
db:
	sq = m.G1
	sr = m.G1
	if sr != 0 {
		goto dc
	}
	ic = ab + 20
	if dj&1 != 0 {
		goto dd
	}
	ss = *(*int32)(unsafe.Add(a, uint32(ic)))
	mp = ss
de:
	*(*int32)(unsafe.Add(a, uint32(mp))) = b2
	st = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	id = ic
	mq = st & 8
df:
	if mq != 0 {
		goto dg
	}
	mr = 1
dh:
	if mr != 0 {
		goto di
	}
dj:
	sw = m.G1
	if sw == 0 {
		goto dk
	}
	eS = id
	eT = di
	eU = dj
v:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(dh == 3) != 0 {
		goto dl
	}
dm:
	sz = m.G1
	if sz == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	sJ = m.G1
	if sJ == 1 {
		io = dc
		ip = dd
		iq = bx
		ir = de
		is = aZ
		it = bX
		iu = 0
		goto s
	}
	aH = ms
	goto cx
cU:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 20
	r1 = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(r1)))
	r2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	r3 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	r4 = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	r5 = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	r6 = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	b2 = r2
	mg = r3
	h8 = r6
	mh = r4
	b3 = r5
	goto cV
g:
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = eZ
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + 4
	sF = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = b2
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = eY
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 20
	ms = 0
	goto R
cW:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	dh = sd
	goto cX
cY:
	sf = *(*int32)(unsafe.Add(a, _consts[14]))
	mi = 1
	if uint32(b2) <= uint32(mi) {
		goto do
	}
	mj = b2
dp:
	eQ = sf
	by = mj<<2 + 16
	goto cZ
do:
	mj = mi
	goto dp
c0:
	m.StepsLeft = b - 1
	sh = Fn4466(m, eQ, by, 17211488)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		eV = eQ
		eW = h8
		eX = by
		eY = b3
		eZ = 0
		goto g
	}
	ab = sh
	goto c1
c2:
	b4 = eQ
	goto c3
c4:
	if b4 != 0 {
		eS = b4
		eT = by
		eU = b3
		goto v
	}
	if ab&3 != 0 {
		eS = b4
		eT = by
		eU = b3
		goto v
	}
	sl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if sl&31 != 12 {
		eS = b4
		eT = by
		eU = b3
		goto v
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	mm = ml & -2
	h9 = mm
	di = mm
	dj = ml
	goto c5
c6:
	eR = h9
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eR == 17211488 {
		mo = eR
		goto db
	}
	ia = *(*int32)(unsafe.Add(a, uint32(eR)+52))
	if ia != 0 {
		eR = ia
		goto dq
	}
	ib = ia
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn4012(m, di, 17211488)
	a = m.M
	b = m.StepsLeft
	mn = 1
	so = m.G1
	if so == mn {
		eV = ib
		eW = ab
		eX = di
		eY = dj
		eZ = mn
		goto g
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	id = mo
	mq = b2
	goto df
dd:
	mp = ic
	goto de
dg:
	mr = sq
	goto dh
di:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(dh == 2) != 0 {
		goto dr
	}
ds:
	goto dj
dr:
	m.StepsLeft = b - 1
	Fn8424(m, ab)
	a = m.M
	b = m.StepsLeft
	sv = m.G1
	if sv == 1 {
		eV = id
		eW = ab
		eX = di
		eY = dj
		eZ = 2
		goto g
	}
	goto ds
dk:
	ms = ab
	goto R
dl:
	m.StepsLeft = b - 1
	Fn4013(m, ab, 16851929)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		eV = eS
		eW = ab
		eX = eT
		eY = eU
		eZ = 3
		goto g
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	if aH&3 != 0 {
		ij = dc
		ik = dd
		il = bx
		im = de
		in = aZ
		e6 = aH
		goto O
	}
	sL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if sL&31 != 12 {
		ij = dc
		ik = dd
		il = bx
		im = de
		in = aZ
		e6 = aH
		goto O
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	mu = mt & -2
	ie = mu
	e0 = mt
	e1 = mu
	goto cz
cA:
	dl = ie
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = base.B2i32(dl == 17211488)
	if dl == 17211488 {
		mx = dl
		my = mv
		goto cF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(dl)+52))
	if ig != 0 {
		dl = ig
		goto dt
	}
	ih = ig
	ii = mv
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4012(m, e1, 17211488)
	a = m.M
	b = m.StepsLeft
	mw = 1
	sO = m.G1
	if sO == mw {
		io = ih
		ip = e0
		iq = bx
		ir = e1
		is = ii
		it = aH
		iu = mw
		goto s
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	mz = aH + 20
	if e0&1 == 0 {
		goto du
	}
	dm = mz
dv:
	*(*uint16)(unsafe.Add(a, uint32(dm)+12)) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(dm)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dm)+16)) = 0
	mA = dm
	goto cH
du:
	sR = *(*int32)(unsafe.Add(a, uint32(mz)))
	dm = sR
	goto dv
cI:
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(eI))) = do
	goto P
cJ:
	m.StepsLeft = b - 1
	Fn4013(m, e6, 16851929)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		io = ij
		ip = ik
		iq = il
		ir = im
		is = in
		it = e6
		iu = 2
		goto s
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	s7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	iv = base.B2i32(s7 == 0)
	goto aw
ax:
	if iv == 0 {
		goto dw
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	mB = base.B2i32(s9 == 35)
	aI = mB + s
	if aI&3 == 0 {
		b5 = aI
		goto h
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if ta == 0 {
		goto dx
	}
	e7 = aI + 1
	if e7&3 == 0 {
		b5 = e7
		goto h
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if tb == 0 {
		dp = e7
		goto i
	}
	e8 = aI + 2
	if e8&3 == 0 {
		b5 = e8
		goto h
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if tc == 0 {
		dp = e8
		goto i
	}
	mC = 3
	e9 = aI + mC
	if e9&mC == 0 {
		b5 = e9
		goto h
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if td == 0 {
		dp = e9
		goto i
	}
	iw = aI + 4
	if iw&3 != 0 {
		dp = iw
		goto i
	}
	b5 = iw
h:
	mD = b5 - 5
	mE = b5 - 4
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = 4
	mG = mD + mF
	ix = mE + mF
	mH = *(*int32)(unsafe.Add(a, uint32(ix)))
	mI = -2139062144
	if (16843008-mH|mH)&mI == mI {
		mD = mG
		mE = ix
		goto dy
	}
	mJ = mG
	iy = ix
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = 1
	mL = mJ + mK
	te = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if te != 0 {
		mJ = mL
		iy = iy + mK
		goto dz
	}
	dp = mL
i:
	mM = dp - aI
dA:
	mN = mM + 1
	dq = mN
	fa = base.B2i32(1023 < uint32(mN))
	j = aI
	o = mB
	goto ay
dw:
	A6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = A6
	h0 = d
	goto q
dx:
	mM = 0
	goto dA
az:
	if fa != 0 {
		fb = d + 44
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	mO = (dq + 15) & -16
	mP = bW - mO
	m.G0 = mP
	m3 = mO
	m4 = fa
	g = mP
	goto aD
aB:
	b6 = 0
	th = m.G1
	if th == 2 {
		goto dB
	}
	iz = fb
	dr = dq
	iA = b6
	mQ = b6
	mR = b6
	fc = b6
	fd = b6
dC:
	tt = m.G1
	if tt == 2 {
		goto dD
	}
	fe = b6
dE:
	tA = m.G1
	if tA == 0 {
		goto dF
	}
	ff = mQ
	fg = mR
dG:
	tC = m.G1
	if tC == 0 {
		goto dH
	}
	fh = iz
dI:
	tE = m.G1
	mT = 0
	if base.B2i32(tE == mT)|base.B2i32(fe == mT) != 0 {
		goto dJ
	}
dK:
	tG = m.G1
	if tG == 0 {
		goto dL
	}
	ds = fh
dM:
	tH = m.G1
	if tH == 0 {
		goto dN
	}
	fi = ff
dO:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(fe == 1) != 0 {
		goto dP
	}
	b7 = fi
dQ:
	tL = m.G1
	if tL == 0 {
		goto dR
	}
	iB = fc
	iC = fd
dS:
	tN = m.G1
	if base.B2i32(tN == 0)|base.B2i32(fe == 2) != 0 {
		goto dT
	}
	iD = ds
dU:
	tQ = m.G1
	if tQ == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m1 = 1
	t0 = m.G1
	if t0 == m1 {
		A = h
		B = p
		C = c
		D = q
		E = s
		F = bV
		G = dq
		H = fb
		I = eA
		J = eH
		K = bW
		L = eB
		N = j
		O = eC
		P = bU
		Q = eD
		R = d
		S = c8
		T = y
		U = z
		V = eE
		W = o
		X = m1
		goto a
	}
	m2 = m0
	goto aC
dB:
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk - 28
	tl = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(tl)))
	tm = *(*int32)(unsafe.Add(a, uint32(bA)))
	tn = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	to = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	tp = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	tq = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	tr = *(*int32)(unsafe.Add(a, uint32(bA)+24))
	ts = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	iz = tm
	dr = ts
	iA = tn
	mQ = to
	mR = tp
	fc = tq
	fd = tr
	goto dC
w:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = iI
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = iE
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = iF
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = iG
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = iH
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 28
	m0 = 0
	goto S
dD:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	fe = tz
	goto dE
dF:
	tB = m.G0
	mS = tB - 16
	m.G0 = mS
	ff = base.B2i32(0 <= dr)
	fg = mS
	goto dG
dH:
	if ff != 0 {
		ds = iz
		goto dM
	}
	tD = *(*int32)(unsafe.Add(a, _consts[15]))
	fh = tD
	goto dI
dJ:
	mU = 0
	m.StepsLeft = b - 1
	Fn3986(m, fh, 16965297, mU)
	a = m.M
	b = m.StepsLeft
	tF = m.G1
	if tF == 1 {
		iE = fh
		iF = ff
		iG = fc
		iH = fd
		iI = mU
		goto w
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	mV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = mV
	fi = mV
	goto dO
dP:
	mW = 0
	m.StepsLeft = b - 1
	tJ = Fn4452(m, fi, mW, 32794, 1610612736, mW, 16)
	a = m.M
	b = m.StepsLeft
	mX = 1
	tK = m.G1
	if tK == mX {
		iE = ds
		iF = fi
		iG = fc
		iH = fd
		iI = mX
		goto w
	}
	b7 = tJ
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	mY = b7 + 12
	tM = 0
	*(*uint8)(unsafe.Add(a, uint32(mY))) = uint8(tM)
	mZ = b7 + 4
	*(*int64)(unsafe.Add(a, uint32(mZ))) = 0
	*(*int32)(unsafe.Add(a, uint32(ds))) = b7
	iB = mY
	iC = mZ
	goto dS
dT:
	m.StepsLeft = b - 1
	tO = Fn4585(m, dr)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		iE = ds
		iF = b7
		iG = iB
		iH = iC
		iI = 2
		goto w
	}
	iD = tO
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = dr
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	*(*uint8)(unsafe.Add(a, uint32(iB))) = uint8(iA)
	m.G0 = fg + 16
	m0 = iD
	goto S
aE:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(iJ)
	m5 = (iJ - 43) & 253
	iK = base.B2i32(m5 == 0)
	m6 = iK + j
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	iL = m5
	dt = iK
	fj = m6
	fk = g + iK
	du = t2
	v = iJ
	goto aF
aG:
	if du != 0 {
		iM = dt
		iN = 0
		k = bV + o
		goto aH
	}
	fT = h
	fU = p
	fV = c
	fW = q
	fX = s
	fY = bV
	fZ = iL
	f0 = dt
	f1 = fj
	f2 = 0
	f3 = bW
	f4 = fk
	f5 = j
	f6 = g
	f7 = bU
	f8 = du
	f9 = r
	ga = d
	gb = c8
	gc = y
	gd = z
	ge = v
	gf = o
	goto o
aI:
	m7 = iM
	ao = dt
	m8 = fj
	w = iN
	ac = fk
	m9 = bU
	aJ = du
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = aJ
	aa = m7
	dv = m8
	fl = m9
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = base.I32_extend8_s(ak)
	if c == 0 {
		goto dX
	}
dY:
	aw = base.B2i32(ak&255 != 95)
	if ak&255 != 95 {
		goto dZ
	}
	na = base.B2i32(w == 0)
	if w == 0 {
		goto d0
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aa+k))))
	t5 = base.B2i32(ax == 0)
	if ax == 0 {
		fT = h
		fU = p
		fV = c
		fW = q
		fX = s
		fY = ax
		fZ = aa
		f0 = ao
		f1 = t5
		f2 = w
		f3 = bC
		f4 = ac
		f5 = j
		f6 = g
		f7 = aw
		f8 = aJ
		f9 = r
		ga = d
		gb = k
		gc = y
		gd = z
		ge = v
		gf = o
		goto o
	}
	b8 = aa + 1
	dw = j + b8
	if ax == 32 {
		ak = ax
		aa = b8
		dv = dw
		fl = aw
		goto x
	}
	iO = base.I32_extend8_s(ax)
	if 4294967290 < uint32(iO-14) {
		ak = ax
		aa = b8
		dv = dw
		fl = aw
		goto x
	}
	nb = base.B2i32(4294967285 < uint32(iO-58))
	if 4294967285 < uint32(iO-58) {
		ak = ax
		aa = b8
		dv = dw
		fl = aw
		goto x
	}
	t6 = 95
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(t6)
	if c != 0 {
		cx = h
		cy = p
		cz = c
		cA = q
		cB = s
		cC = ax
		cD = b8
		cE = ao
		cF = dw
		cG = w
		cH = nb
		cI = ac
		cJ = j
		cK = g
		cL = aw
		cM = aJ
		cN = r
		bK = d
		cO = k
		cP = y
		cQ = z
		cR = v
		cS = o
		goto c
	}
	jm = p
	jn = s
	jo = ax
	jp = b8
	jq = ao
	jr = dw
	js = w
	jt = nb
	ju = ac
	jv = aw
	jw = aJ
	jx = y
	jy = z
	goto J
d0:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aJ)
	dy = d + 44
	uc = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uc == 0 {
		goto T
	}
	nx = *(*int32)(unsafe.Add(a, uint32(dy)))
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = ny
	if nx == ny {
		goto T
	}
	nz = nx + 4
	ud = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int64)(unsafe.Add(a, uint32(nz))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, ud)
	a = m.M
	b = m.StepsLeft
T:
	if c != 0 {
		gi = h
		gj = p
		gk = c
		d2 = q
		gl = dy
		gm = ak
		gn = aa
		gp = ao
		gq = na
		gr = w
		gs = bC
		gt = ac
		gu = j
		gv = g
		gw = aw
		gx = aJ
		gy = r
		bL = d
		gz = k
		gA = y
		gB = z
		gC = v
		gD = o
		goto bg
	}
	dz = dy
	iZ = ak
	dA = aa
	dB = ao
	dC = na
	dD = w
	dE = bC
	dF = ac
	dG = aw
	dH = aJ
	goto aJ
U:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ak)
	jm = p
	jn = s
	jo = ak
	jp = aa
	jq = ao
	jr = dv
	js = w
	jt = bC
	ju = ac
	jv = fl
	jw = aJ
	jx = y
	jy = z
	goto J
d1:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(iT)
	if iT != 46 {
		goto d2
	}
	bD = ao + 1
	nh = aa
	aK = bD
	aL = 0
	ni = y
	nj = z
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aK + g
	nk = nh + 1
	nl = j + nk
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	aN = nk
	nm = nl
	aO = t8
	nn = ni
	no = nj
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = aO & 255
	if bE == 0 {
		goto d5
	}
	b9 = base.I32_extend8_s(aO)
	if c == 0 {
		goto d6
	}
	ca = nn
	dx = no
d7:
	nq = base.B2i32(bE != 95)
	if bE != 95 {
		goto d8
	}
	nr = 0
	ns = base.B2i32(aL == nr)
	if ns == nr {
		goto d9
	}
	iV = nq
	iW = aN
	iX = ns
	iY = aO
ea:
	ua = 95
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(ua)
	if c != 0 {
		cx = h
		cy = p
		cz = c
		cA = q
		cB = s
		cC = iV
		cD = iW
		cE = iX
		cF = aK
		cG = w
		cH = aL
		cI = aM
		cJ = j
		cK = g
		cL = iY
		cM = bD
		cN = r
		bK = d
		cO = k
		cP = ca
		cQ = dx
		cR = v
		cS = o
		goto c
	}
	dQ = p
	dR = s
	fF = iV
	dS = iW
	fG = iX
	ce = aK
	dT = w
	dU = aL
	dV = aM
	dW = iY
	dX = bD
	dY = ca
	dZ = 0
	goto n
dZ:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ak)
	nc = base.B2i32(uint32(bC-58) < 4294967286)
	if nc == 0 {
		goto eb
	}
	goto d1
dX:
	if ak&255 == 32 {
		goto U
	}
	if 4294967290 < uint32(bC-14) {
		goto U
	}
	goto dY
eb:
	iP = 1
	nd = w + iP
	iQ = ao + iP
	ne = g + iQ
	iR = aa + k
	nf = aa + iP
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if iS != 0 {
		m7 = nf
		ao = iQ
		m8 = iR
		w = nd
		ac = ne
		m9 = aw
		aJ = iS
		goto dW
	}
	fT = h
	fU = p
	fV = c
	fW = q
	fX = s
	fY = nc
	fZ = nf
	f0 = iQ
	f1 = iR
	f2 = nd
	f3 = bC
	f4 = ne
	f5 = j
	f6 = g
	f7 = aw
	f8 = iS
	f9 = r
	ga = d
	gb = k
	gc = y
	gd = z
	ge = v
	gf = o
	goto o
d2:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+k-1))))
	ng = 0
	ap = p
	aP = s
	ja = iT
	cf = aa
	jb = ao
	bG = ao
	aq = w
	ar = ng
	fH = ac
	cg = t7
	as = ng
	jc = y
	jd = z
	goto I
d8:
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aO)
	ub = base.B2i32(uint32(b9-58) < 4294967286)
	if uint32(b9-58) < 4294967286 {
		ap = p
		aP = s
		ja = nq
		cf = aN
		jb = ub
		bG = aK
		aq = w
		ar = aL
		fH = aM
		cg = aO
		as = bD
		jc = ca
		jd = dx
		goto I
	}
	nw = 1
	nh = aN
	aK = aK + nw
	aL = aL + nw
	ni = ca
	nj = dx
	goto d3
d5:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(fm)
	a2 = h
	a3 = p
	cv = c
	a4 = q
	gg = s
	aS = fm
	a5 = aN
	a6 = nm
	aT = aK
	aA = w
	aB = aL
	a7 = aM
	a8 = j
	aU = g
	a9 = aO
	ba = bD
	bb = r
	bc = d
	bd = k
	aC = fm
	be = fm
	bf = v
	bg = o
	goto p
d6:
	iU = 0
	t9 = base.B2i32(bE == 32)
	if bE == 32 {
		dQ = p
		dR = s
		fF = bE
		dS = aN
		fG = b9
		ce = aK
		dT = w
		dU = aL
		dV = aM
		dW = aO
		dX = bD
		dY = t9
		dZ = iU
		goto n
	}
	np = base.B2i32(4294967290 < uint32(b9-14))
	if 4294967290 < uint32(b9-14) {
		dQ = p
		dR = s
		fF = bE
		dS = aN
		fG = b9
		ce = aK
		dT = w
		dU = aL
		dV = aM
		dW = aO
		dX = bD
		dY = np
		dZ = iU
		goto n
	}
	ca = np
	dx = iU
	goto d7
d9:
	nt = aN + k
	nu = aN + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(nt))))
	nv = base.B2i32(4294967285 < uint32(fn-58))
	if 4294967285 < uint32(fn-58) {
		aN = nu
		nm = nv
		aO = fn
		nn = ca
		no = dx
		goto d4
	}
	iV = nt
	iW = nu
	iX = nv
	iY = fn
	goto ea
aK:
	dI = 0
	uf = m.G1
	if uf == 2 {
		goto ec
	}
	cb = 1
	nA = dI
	i0 = dI
	nB = dI
	cc = dI
ed:
	up = m.G1
	if up == 2 {
		goto ee
	}
	dK = dI
ef:
	uw = m.G1
	if uw == 0 {
		goto eg
	}
	fo = nA
	bF = nB
eh:
	uy = m.G1
	nE = 0
	if base.B2i32(uy == nE)|base.B2i32(dK == nE) != 0 {
		goto ei
	}
	ad = i0
ej:
	uB = m.G1
	if uB != 0 {
		goto ek
	}
	cd = base.B2i32(ad == 0)
el:
	uC = m.G1
	if uC == 0 {
		goto em
	}
	i1 = cd
	dL = bF
	dM = cc
en:
	uE = m.G1
	if uE == 0 {
		goto eo
	}
	i3 = i1
ep:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(dK == 1) != 0 {
		goto eq
	}
er:
	uH = m.G1
	if uH == 0 {
		goto es
	}
	nI = i3
et:
	uI = m.G1
	uJ = m.G1
	if uJ != 0 {
		goto eu
	}
	i4 = ad + 20
	if dM&1 != 0 {
		goto ev
	}
	uK = *(*int32)(unsafe.Add(a, uint32(i4)))
	nJ = uK
ew:
	*(*int32)(unsafe.Add(a, uint32(nJ))) = cb
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	i5 = i4
	nK = uL & 8
ex:
	if nK != 0 {
		goto ey
	}
	nL = 1
ez:
	if nL != 0 {
		goto eA
	}
eB:
	uO = m.G1
	if uO == 0 {
		goto eC
	}
	fq = i5
	fr = dL
	fs = dM
y:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(dK == 3) != 0 {
		goto eD
	}
eE:
	uR = m.G1
	if uR == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	u1 = m.G1
	if u1 == 1 {
		A = h
		B = p
		C = c
		D = q
		E = dz
		F = iZ
		G = dA
		H = dB
		I = dC
		J = dD
		K = dE
		L = dF
		N = j
		O = g
		P = dG
		Q = dH
		R = d
		S = k
		T = y
		U = z
		V = v
		W = o
		X = 2
		goto a
	}
	ay = nM
	goto aL
ec:
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui - 20
	uj = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(uj)))
	uk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ul = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	um = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	un = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	uo = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	cb = uk
	nA = ul
	i0 = uo
	nB = um
	cc = un
	goto ed
j:
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = fx
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 4
	uX = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = cb
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = fu
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = fv
	*(*int32)(unsafe.Add(a, uint32(dN)+16)) = fw
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + 20
	nM = 0
	goto V
ee:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 4
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	dK = uv
	goto ef
eg:
	ux = *(*int32)(unsafe.Add(a, _consts[14]))
	nC = 1
	if uint32(cb) <= uint32(nC) {
		goto eG
	}
	nD = cb
eH:
	fo = ux
	bF = nD<<2 + 16
	goto eh
eG:
	nD = nC
	goto eH
ei:
	m.StepsLeft = b - 1
	uz = Fn4466(m, fo, bF, 17211488)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		ft = fo
		fu = i0
		fv = bF
		fw = cc
		fx = 0
		goto j
	}
	ad = uz
	goto ej
ek:
	cd = fo
	goto el
em:
	if cd != 0 {
		fq = cd
		fr = bF
		fs = cc
		goto y
	}
	if ad&3 != 0 {
		fq = cd
		fr = bF
		fs = cc
		goto y
	}
	uD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uD&31 != 12 {
		fq = cd
		fr = bF
		fs = cc
		goto y
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	nG = nF & -2
	i1 = nG
	dL = nG
	dM = nF
	goto en
eo:
	fp = i1
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fp == 17211488 {
		nI = fp
		goto et
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(fp)+52))
	if i2 != 0 {
		fp = i2
		goto eI
	}
	i3 = i2
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn4012(m, dL, 17211488)
	a = m.M
	b = m.StepsLeft
	nH = 1
	uG = m.G1
	if uG == nH {
		ft = i3
		fu = ad
		fv = dL
		fw = dM
		fx = nH
		goto j
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	i5 = nI
	nK = cb
	goto ex
ev:
	nJ = i4
	goto ew
ey:
	nL = uI
	goto ez
eA:
	uM = m.G1
	if base.B2i32(uM == 0)|base.B2i32(dK == 2) != 0 {
		goto eJ
	}
eK:
	goto eB
eJ:
	m.StepsLeft = b - 1
	Fn8424(m, ad)
	a = m.M
	b = m.StepsLeft
	uN = m.G1
	if uN == 1 {
		ft = i5
		fu = ad
		fv = dL
		fw = dM
		fx = 2
		goto j
	}
	goto eK
eC:
	nM = ad
	goto V
eD:
	m.StepsLeft = b - 1
	Fn4013(m, ad, 16851929)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		ft = fq
		fu = ad
		fv = fr
		fw = fs
		fx = 3
		goto j
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	fy = p
	goto aN
aO:
	if fy != 0 {
		fB = fy
		fC = dz
		fD = dA
		fE = dD
		goto H
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ay)))
	nO = base.B2i32(nN&31 != 12)
	if nN&31 != 12 {
		fB = nO
		fC = dz
		fD = dA
		fE = dD
		goto H
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	nQ = nP & -2
	nR = nO
	i6 = nQ
	fz = nP
	fA = nQ
	goto aP
aQ:
	dO = i6
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = base.B2i32(dO == 17211488)
	if dO == 17211488 {
		nT = nS
		nU = dO
		goto aV
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(dO)+52))
	if i7 != 0 {
		dO = i7
		goto eL
	}
	i8 = nS
	i9 = i7
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4012(m, fA, 17211488)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		A = h
		B = i8
		C = c
		D = q
		E = i9
		F = ay
		G = fz
		H = dB
		I = dC
		J = fA
		K = dE
		L = dF
		N = j
		O = g
		P = dG
		Q = dH
		R = d
		S = k
		T = y
		U = z
		V = v
		W = o
		X = 3
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	nV = ay + 20
	if fz&1 == 0 {
		goto eM
	}
	dP = nV
eN:
	va = 1
	*(*uint16)(unsafe.Add(a, uint32(dP)+12)) = uint16(va)
	*(*int64)(unsafe.Add(a, uint32(dP)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	h0 = d
	goto q
eM:
	u9 = *(*int32)(unsafe.Add(a, uint32(nV)))
	dP = u9
	goto eN
aX:
	m.StepsLeft = b - 1
	Fn4013(m, ay, 16851929)
	a = m.M
	b = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		A = h
		B = fB
		C = c
		D = q
		E = fC
		F = ay
		G = fD
		H = dB
		I = dC
		J = fE
		K = dE
		L = dF
		N = j
		O = g
		P = dG
		Q = dH
		R = d
		S = k
		T = y
		U = z
		V = v
		W = o
		X = 4
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	cj = dQ
	ck = dR
	cl = 0
	cm = dS
	cn = ce
	co = ce
	cp = dT
	cq = dU
	bJ = dV
	cr = dW
	cs = dX
	ct = dY
	cu = dZ
	goto e
a1:
	*(*uint8)(unsafe.Add(a, uint32(bG+g))) = uint8(cg)
	je = 0
	switch cg&255 - 68 {
	case 0, 1, 32, 33:
		goto eO
	default:
		fJ = je
		n5 = cf
		fK = bG
		fL = fH
		fM = cg
		fN = je
		fO = je
	}
eP:
	fP = aP + (n5 + o)
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = fP + 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	d0 = base.I32_extend8_s(ci) - 14
	if ci == 32 {
		fP = n6
		goto W
	}
	jk = base.B2i32(4294967290 < uint32(d0))
	if 4294967290 < uint32(d0) {
		fP = n6
		goto W
	}
	jl = base.B2i32(c == 0)
	if c == 0 {
		a2 = h
		a3 = ap
		cv = c
		a4 = q
		gg = jl
		aS = fJ
		a5 = ci
		a6 = jk
		aT = fK
		aA = aq
		aB = ar
		a7 = fL
		a8 = d0
		aU = g
		a9 = fM
		ba = as
		bb = r
		bc = d
		bd = k
		aC = fN
		be = fO
		bf = v
		bg = o
		goto p
	}
	if ci != 0 {
		cx = h
		cy = ap
		cz = c
		cA = q
		cB = jl
		cC = fJ
		cD = ci
		cE = jk
		cF = fK
		cG = aq
		cH = ar
		cI = fL
		cJ = d0
		cK = g
		cL = fM
		cM = as
		cN = r
		bK = d
		cO = k
		cP = fN
		cQ = fO
		cR = v
		cS = o
		goto c
	}
	a2 = h
	a3 = ap
	cv = c
	a4 = q
	gg = jl
	aS = fJ
	a5 = ci
	a6 = jk
	aT = fK
	aA = aq
	aB = ar
	a7 = fL
	a8 = d0
	aU = g
	a9 = fM
	ba = as
	bb = r
	bc = d
	bd = k
	aC = fN
	be = fO
	bf = v
	bg = o
	goto p
eO:
	nW = 1
	a0 = bG + nW
	nX = cf + nW
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(j+nX))))
	*(*uint8)(unsafe.Add(a, uint32(a0+g))) = uint8(nY)
	switch nY - 43 {
	case 0, 2:
		goto eQ
	default:
		n0 = a0
		n1 = nX
	}
eR:
	aQ = 0
	aR = n0
	jf = n1
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = aR + g
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(j+jf))))
	bH = vg
	az = jf
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = bH & 255
	if bI == 0 {
		goto eU
	}
	ch = base.I32_extend8_s(bH)
	if c == 0 {
		goto eV
	}
eW:
	vh = base.B2i32(bI != 95)
	if bI != 95 {
		goto eX
	}
	n2 = 0
	n3 = base.B2i32(aQ == n2)
	if n3 == n2 {
		goto eY
	}
	jg = n3
	jh = vh
	ji = az
eZ:
	vj = 95
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(vj)
	if c != 0 {
		cx = h
		cy = ap
		cz = c
		cA = q
		cB = aP
		cC = aQ
		cD = jg
		cE = aR
		cF = jh
		cG = aq
		cH = ar
		cI = a1
		cJ = j
		cK = g
		cL = ji
		cM = as
		cN = r
		bK = d
		cO = k
		cP = ch
		cQ = a0
		cR = v
		cS = o
		goto c
	}
	cj = ap
	ck = aP
	cl = aQ
	cm = jg
	cn = aR
	co = jh
	cp = aq
	cq = ar
	bJ = a1
	cr = ji
	cs = as
	ct = ch
	cu = a0
	goto e
eQ:
	nZ = 2
	n0 = bG + nZ
	n1 = cf + nZ
	goto eR
e0:
	fJ = aQ
	n5 = az
	fK = aR
	fL = a1
	fM = az
	fN = 1
	fO = a0
	goto eP
eX:
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(bH)
	if uint32(ch-58) < 4294967286 {
		goto e0
	}
	jj = 1
	aQ = aQ + jj
	aR = aR + jj
	jf = az + jj
	goto eS
eU:
	oi = h
	oj = ap
	ok = c
	ol = q
	om = aP
	on = aQ
	oo = bH
	jT = aR
	op = bI
	oq = aq
	or = ar
	jU = a1
	os = j
	ot = g
	ou = az
	ov = as
	ow = r
	ox = d
	oy = k
	oz = 1
	oA = a0
	oB = v
	oC = o
	goto a9
eV:
	if bI == 32 {
		cj = ap
		ck = aP
		cl = aQ
		cm = bH
		cn = aR
		co = bI
		cp = aq
		cq = ar
		bJ = a1
		cr = az
		cs = as
		ct = ch
		cu = a0
		goto e
	}
	if 4294967290 < uint32(ch-14) {
		cj = ap
		ck = aP
		cl = aQ
		cm = bH
		cn = aR
		co = bI
		cp = aq
		cq = ar
		bJ = a1
		cr = az
		cs = as
		ct = ch
		cu = a0
		goto e
	}
	goto eW
eY:
	n4 = az + 1
	fI = int32(*(*int8)(unsafe.Add(a, uint32(az+k))))
	vi = base.B2i32(4294967285 < uint32(fI-58))
	if 4294967285 < uint32(fI-58) {
		bH = fI
		az = n4
		goto eT
	}
	jg = fI
	jh = vi
	ji = n4
	goto eZ
a2:
	vl = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(vl)
	jz = h
	ob = cj
	jA = c
	jB = q
	jC = ck
	jD = cl
	jE = cm
	fR = cn
	jF = co
	jG = cp
	jH = cq
	jI = bJ
	jJ = j
	fS = g
	jK = cr
	jL = cs
	jM = r
	jN = d
	jO = k
	jP = ct
	jQ = cu
	jR = v
	jS = o
	goto a5
a3:
	fQ = 0
	n7 = fQ
	n8 = fQ
	n9 = fQ
	oa = fQ
	goto a4
a6:
	oc = fR + fS
	vo = 0
	*(*uint8)(unsafe.Add(a, uint32(oc))) = uint8(vo)
	u = jz
	d4 = oc
	bM = jA
	bh = jB
	bN = jC
	al = jD
	bO = jE
	bi = fR
	bj = jF
	am = jG
	t = jH
	cT = jI
	bk = jJ
	l = fS
	ae = jK
	aV = jL
	af = jM
	x = jN
	bl = jO
	ag = jP
	Y = jQ
	aW = jR
	ah = jS
	goto f
a7:
	d1 = 0
	od = d1
	oe = d1
	of = d1
	og = d1
	oh = d1
	goto a8
ba:
	vr = 0
	*(*uint8)(unsafe.Add(a, uint32(jU))) = uint8(vr)
	oD = jT
	goto bb
bc:
	cw = aT + aU
	jV = 0
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(jV)
	vt = base.B2i32(cv == jV)
	if cv == jV {
		u = a2
		d4 = a3
		bM = vt
		bh = a4
		bN = cw
		al = aS
		bO = a5
		bi = a6
		bj = aT
		am = aA
		t = aB
		cT = a7
		bk = a8
		l = aU
		ae = a9
		aV = ba
		af = bb
		x = bc
		bl = bd
		ag = aC
		Y = be
		aW = bf
		ah = bg
		goto f
	}
	vu = base.B2i32(aA|aB == 0)
	if aA|aB == 0 {
		cx = a2
		cy = a3
		cz = vu
		cA = a4
		cB = cw
		cC = aS
		cD = a5
		cE = a6
		cF = aT
		cG = aA
		cH = aB
		cI = a7
		cJ = a8
		cK = aU
		cL = a9
		cM = ba
		cN = bb
		bK = bc
		cO = bd
		cP = aC
		cQ = be
		cR = bf
		cS = bg
		goto c
	}
	jW = base.B2i32(aC == 0)
	if aC == 0 {
		u = a2
		d4 = a3
		bM = jW
		bh = a4
		bN = cw
		al = aS
		bO = a5
		bi = a6
		bj = aT
		am = aA
		t = aB
		cT = a7
		bk = a8
		l = aU
		ae = a9
		aV = ba
		af = bb
		x = bc
		bl = bd
		ag = aC
		Y = be
		aW = bf
		ah = bg
		goto f
	}
	if aS != 0 {
		u = a2
		d4 = a3
		bM = jW
		bh = a4
		bN = cw
		al = aS
		bO = a5
		bi = a6
		bj = aT
		am = aA
		t = aB
		cT = a7
		bk = a8
		l = aU
		ae = a9
		aV = ba
		af = bb
		x = bc
		bl = bd
		ag = aC
		Y = be
		aW = bf
		ah = bg
		goto f
	}
	oE = jW
	oF = cw
	goto bd
be:
	gh = bK + 44
	vw = *(*int32)(unsafe.Add(a, uint32(gh)))
	if vw == 0 {
		goto X
	}
	oG = *(*int32)(unsafe.Add(a, uint32(gh)))
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(gh))) = oH
	if oG == oH {
		goto X
	}
	oI = oG + 4
	vx = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int64)(unsafe.Add(a, uint32(oI))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, vx)
	a = m.M
	b = m.StepsLeft
X:
	oJ = gh
	goto bf
bh:
	*(*int64)(unsafe.Add(a, uint32(gi))) = 2
	h0 = bL
	goto q
bi:
	gE = 0
	vA = m.G1
	if vA == 2 {
		goto e1
	}
	gG = gj
	jX = gE
	jY = gE
	jZ = gE
e2:
	vJ = m.G1
	if vJ == 2 {
		goto e3
	}
	j0 = gE
e4:
	vQ = m.G1
	if vQ == 0 {
		goto e5
	}
	gH = gG
e6:
	vS = m.G1
	oK = 0
	if base.B2i32(vS == oK)|base.B2i32(j0 == oK) != 0 {
		goto e7
	}
e8:
	vU = m.G1
	if vU == 0 {
		goto e9
	}
	d3 = gH
fa:
	vV = m.G1
	if vV == 0 {
		goto fb
	}
	j1 = jX
	j2 = jY
	j3 = jZ
fc:
	vZ = m.G1
	if base.B2i32(vZ == 0)|base.B2i32(j0 == 1) != 0 {
		goto fd
	}
	oN = d3
fe:
	v2 = m.G1
	if v2 == 0 {
		goto ff
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	wc = m.G1
	if wc == 1 {
		A = gi
		B = gj
		C = gk
		D = d2
		E = gl
		F = gm
		G = gn
		H = gp
		I = gq
		J = gr
		K = gs
		L = gt
		N = gu
		O = gv
		P = gw
		Q = gx
		R = bL
		S = gz
		T = gA
		U = gB
		V = gC
		W = gD
		X = 5
		goto a
	}
	j4 = oT
	goto bj
e1:
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD - 16
	vE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(vE)))
	vF = *(*int32)(unsafe.Add(a, uint32(gF)))
	vG = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	gG = vF
	jX = vI
	jY = vG
	jZ = vH
	goto e2
Z:
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = oS
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 + 4
	v8 = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = oO
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(gI)+8)) = oR
	*(*int32)(unsafe.Add(a, uint32(gI)+12)) = oP
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb + 16
	oT = 0
	goto Y
e3:
	vK = m.G2
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = vM - 4
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	j0 = vP
	goto e4
e5:
	if gG != 0 {
		d3 = gG
		goto fa
	}
	vR = *(*int32)(unsafe.Add(a, _consts[15]))
	gH = vR
	goto e6
e7:
	oL = 0
	m.StepsLeft = b - 1
	Fn3986(m, gH, 16845204, oL)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		oO = gH
		oP = jX
		oQ = jY
		oR = jZ
		oS = oL
		goto Z
	}
	goto e8
e9:
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	vW = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	vX = Fn9833(m, d3)
	a = m.M
	b = m.StepsLeft
	vY = *(*int32)(unsafe.Add(a, _consts[17]))
	j1 = vX
	j2 = vY
	j3 = vW
	goto fc
fd:
	m.StepsLeft = b - 1
	v0 = Fn7520(m, j3, d3, j1, j2)
	a = m.M
	b = m.StepsLeft
	oM = 1
	v1 = m.G1
	if v1 == oM {
		oO = d3
		oP = j1
		oQ = j2
		oR = j3
		oS = oM
		goto Z
	}
	oN = v0
	goto fe
ff:
	oT = oN
	goto Y
bk:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = j4
	we = *(*int32)(unsafe.Add(a, _consts[15]))
	gJ = we
	gK = bL + 16
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn3986(m, gJ, 16983008, gK)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == 1 {
		A = gJ
		B = gK
		C = gk
		D = d2
		E = gl
		F = gm
		G = gn
		H = gp
		I = gq
		J = gr
		K = gs
		L = gt
		N = gu
		O = gv
		P = gw
		Q = gx
		R = bL
		S = gz
		T = gA
		U = gB
		V = gC
		W = gD
		X = 6
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	wj = base.I32_div_u_s(am+t+8, int32(9))
	gL = wj + 1
	goto bq
br:
	d5 = 0
	wl = m.G1
	if wl == 2 {
		goto fg
	}
	cU = gL
	oU = d5
	j5 = d5
	oV = d5
	cV = d5
fh:
	wv = m.G1
	if wv == 2 {
		goto fi
	}
	d7 = d5
fj:
	wC = m.G1
	if wC == 0 {
		goto fk
	}
	gM = oU
	bP = oV
fl:
	wE = m.G1
	oY = 0
	if base.B2i32(wE == oY)|base.B2i32(d7 == oY) != 0 {
		goto fm
	}
	ai = j5
fn:
	wH = m.G1
	if wH != 0 {
		goto fo
	}
	cW = base.B2i32(ai == 0)
fp:
	wI = m.G1
	if wI == 0 {
		goto fq
	}
	j6 = cW
	d8 = bP
	d9 = cV
fr:
	wK = m.G1
	if wK == 0 {
		goto fs
	}
	j8 = j6
ft:
	wL = m.G1
	if base.B2i32(wL == 0)|base.B2i32(d7 == 1) != 0 {
		goto fu
	}
fv:
	wN = m.G1
	if wN == 0 {
		goto fw
	}
	o2 = j8
fx:
	wO = m.G1
	wP = m.G1
	if wP != 0 {
		goto fy
	}
	j9 = ai + 20
	if d9&1 != 0 {
		goto fz
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(j9)))
	o3 = wQ
fA:
	*(*int32)(unsafe.Add(a, uint32(o3))) = cU
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	ka = j9
	o4 = wR & 8
fB:
	if o4 != 0 {
		goto fC
	}
	o5 = 1
fD:
	if o5 != 0 {
		goto fE
	}
fF:
	wU = m.G1
	if wU == 0 {
		goto fG
	}
	gO = ka
	gP = d8
	gQ = d9
z:
	wV = m.G1
	if base.B2i32(wV == 0)|base.B2i32(d7 == 3) != 0 {
		goto fH
	}
fI:
	wX = m.G1
	if wX == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	w7 = m.G1
	if w7 == 1 {
		A = u
		B = gL
		C = bM
		D = bh
		E = bN
		F = al
		G = bO
		H = bi
		I = bj
		J = am
		K = t
		L = cT
		N = bk
		O = l
		P = ae
		Q = aV
		R = x
		S = bl
		T = ag
		U = Y
		V = aW
		W = ah
		X = 7
		goto a
	}
	Z = o6
	goto bs
fg:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 20
	wp = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(d6)))
	wr = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	wt = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	wu = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	cU = wq
	oU = wr
	j5 = wu
	oV = ws
	cV = wt
	goto fh
k:
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = gV
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 + 4
	w3 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = cU
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = gS
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = gT
	*(*int32)(unsafe.Add(a, uint32(ea)+16)) = gU
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 + 20
	o6 = 0
	goto aa
fi:
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy - 4
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	d7 = wB
	goto fj
fk:
	wD = *(*int32)(unsafe.Add(a, _consts[14]))
	oW = 1
	if uint32(cU) <= uint32(oW) {
		goto fK
	}
	oX = cU
fL:
	gM = wD
	bP = oX<<2 + 16
	goto fl
fK:
	oX = oW
	goto fL
fm:
	m.StepsLeft = b - 1
	wF = Fn4466(m, gM, bP, 17211488)
	a = m.M
	b = m.StepsLeft
	wG = m.G1
	if wG == 1 {
		gR = gM
		gS = j5
		gT = bP
		gU = cV
		gV = 0
		goto k
	}
	ai = wF
	goto fn
fo:
	cW = gM
	goto fp
fq:
	if cW != 0 {
		gO = cW
		gP = bP
		gQ = cV
		goto z
	}
	if ai&3 != 0 {
		gO = cW
		gP = bP
		gQ = cV
		goto z
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if wJ&31 != 12 {
		gO = cW
		gP = bP
		gQ = cV
		goto z
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	o0 = oZ & -2
	j6 = o0
	d8 = o0
	d9 = oZ
	goto fr
fs:
	gN = j6
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN == 17211488 {
		o2 = gN
		goto fx
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(gN)+52))
	if j7 != 0 {
		gN = j7
		goto fM
	}
	j8 = j7
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn4012(m, d8, 17211488)
	a = m.M
	b = m.StepsLeft
	o1 = 1
	wM = m.G1
	if wM == o1 {
		gR = j8
		gS = ai
		gT = d8
		gU = d9
		gV = o1
		goto k
	}
	goto fv
fw:
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	ka = o2
	o4 = cU
	goto fB
fz:
	o3 = j9
	goto fA
fC:
	o5 = wO
	goto fD
fE:
	wS = m.G1
	if base.B2i32(wS == 0)|base.B2i32(d7 == 2) != 0 {
		goto fN
	}
fO:
	goto fF
fN:
	m.StepsLeft = b - 1
	Fn8424(m, ai)
	a = m.M
	b = m.StepsLeft
	wT = m.G1
	if wT == 1 {
		gR = ka
		gS = ai
		gT = d8
		gU = d9
		gV = 2
		goto k
	}
	goto fO
fG:
	o6 = ai
	goto aa
fH:
	m.StepsLeft = b - 1
	Fn4013(m, ai, 16851929)
	a = m.M
	b = m.StepsLeft
	wW = m.G1
	if wW == 1 {
		gR = gO
		gS = ai
		gT = gP
		gU = gQ
		gV = 3
		goto k
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	kb = gL
	goto bu
bv:
	o7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	o8 = base.B2i32(o7&31 == 12)
	if o7&31 == 12 {
		o9 = o8
		goto bA
	}
	kc = o8
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4013(m, Z, 16851929)
	a = m.M
	b = m.StepsLeft
	xb = m.G1
	if xb == 1 {
		A = u
		B = kc
		C = bM
		D = bh
		E = bN
		F = al
		G = bO
		H = bi
		I = bj
		J = am
		K = t
		L = Z
		N = bk
		O = l
		P = ae
		Q = aV
		R = x
		S = bl
		T = ag
		U = Y
		V = aW
		W = ah
		X = 8
		goto a
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	pa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	pb = pa & -2
	gW = pb
	kd = pb
	gX = pa
	goto bC
bD:
	eb = kd
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = base.B2i32(eb == 17211488)
	if eb == 17211488 {
		pd = pc
		pe = eb
		goto bI
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	if ke != 0 {
		eb = ke
		goto fP
	}
	kf = pc
	kg = ke
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4012(m, gW, 17211488)
	a = m.M
	b = m.StepsLeft
	xg = m.G1
	if xg == 1 {
		A = u
		B = kf
		C = gW
		D = bh
		E = kg
		F = al
		G = gX
		H = bi
		I = bj
		J = am
		K = t
		L = Z
		N = bk
		O = l
		P = ae
		Q = aV
		R = x
		S = bl
		T = ag
		U = Y
		V = aW
		W = ah
		X = 9
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	pf = Z + 20
	if gX&1 == 0 {
		goto fQ
	}
	bQ = pf
fR:
	*(*int64)(unsafe.Add(a, uint32(bQ)+4)) = 1
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = gY
	if (aW-43)&253 != 0 {
		goto fS
	}
	pg = -1
fT:
	*(*uint16)(unsafe.Add(a, uint32(bQ)+12)) = uint16(pg)
	ph = bQ + 16
	pi = *(*int32)(unsafe.Add(a, uint32(bQ)))
	pj = pi << 2
	if pj != 0 {
		goto fU
	}
fV:
	if al != 0 {
		goto fW
	}
	ps = gY
fX:
	at = ps
	cX = 0
d:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g1 = base.B2i32(kk == 45) | base.B2i32(kk == 43)
	kl = am + g1
	if uint32(kl) <= uint32(g1) {
		ed = g1
		bR = am
		goto ab
	}
	g2 = g1
	km = am
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(g2+l))))
	if xm != 48 {
		ed = g2
		bR = km
		goto ab
	}
	pt = 1
	pu = km - pt
	if pu != 0 {
		g2 = g2 + pt
		km = pu
		goto fY
	}
	g3 = kl
	g4 = 0
A:
	pw = cX
	px = g3
	cY = at + g4
fZ:
	py = 0
	kn = 9
	pz = base.I32_rem_s(cY, kn)
	pA = kn - pz
	if uint32(pA) < uint32(kn) {
		goto f0
	}
	ee = py - pz
f1:
	pB = 0
	pC = base.B2i32(ee != pB) & base.B2i32(pB < cY) & base.B2i32(uint32(cY^2147483647) < uint32(ee))
	if pC != 0 {
		goto f2
	}
	ko = ee
f3:
	bm = pi
	aD = l + aV
	bn = pw
	g5 = ee
	bo = px
	bS = cY
	e = bQ
	cZ = ko
	aX = pC
	aj = kl
	aE = ko + cY
	au = ph
	av = kk
	goto bK
fQ:
	xj = *(*int32)(unsafe.Add(a, uint32(pf)))
	bQ = xj
	goto fR
fS:
	pg = 1
	goto fT
fU:
	base.MemoryFill(m, ph, int32(0), pj)
	goto fV
fW:
	pk = 1
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l+Y))))
	switch xk - 43 {
	case 0:
		goto f4
	default:
		ec = 0
		gZ = al
		kh = pk
	case 2:
		goto f5
	}
ac:
	if uint32(gZ) <= uint32(ec) {
		at = gY
		cX = 0
		goto d
	}
	ki = l + (ec + Y)
	an = gY
	pn = gZ - ec
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xl = int32(*(*int8)(unsafe.Add(a, uint32(ki))))
	if uint32(an+1) < 2 {
		goto B
	}
	if 0 < an {
		goto f7
	}
	if 4080218932 <= uint32(an) {
		goto B
	}
	at = an
	cX = 1
	goto d
f4:
	pm = 1
	ec = pm
	gZ = al + pm
	kh = pk
	goto ac
f5:
	pl = 1
	ec = pl
	gZ = al + pl
	kh = -1
	goto ac
f8:
	ps = pq
	goto fX
B:
	kj = an * 10
	g0 = kh * (xl - 48)
	po = 0
	if base.B2i32(g0 <= po) == base.B2i32(po < an) {
		goto C
	}
	if 0 < an {
		goto f9
	}
	if -2147483648-kj <= g0 {
		goto C
	}
	at = an
	cX = 1
	goto d
f7:
	if uint32(an) <= 214748364 {
		goto B
	}
	at = an
	cX = 1
	goto d
C:
	pp = 1
	pq = g0 + kj
	pr = pn - pp
	if pr != 0 {
		ki = ki + pp
		an = pq
		pn = pr
		goto f6
	}
	goto f8
f9:
	if g0 <= kj^2147483647 {
		goto C
	}
	at = an
	cX = 1
	goto d
ab:
	pv = 0
	if base.B2i32(bR <= pv) == base.B2i32(pv < at) {
		g3 = ed
		g4 = bR
		goto A
	}
	if 0 < at {
		goto ga
	}
	if -2147483648-at <= bR {
		g3 = ed
		g4 = bR
		goto A
	}
gb:
	pw = 1
	px = ed
	cY = at
	goto fZ
ga:
	if bR <= at^2147483647 {
		g3 = ed
		g4 = bR
		goto A
	}
	goto gb
f0:
	ee = pA
	goto f1
f2:
	ko = py
	goto f3
bL:
	if aX != 0 {
		goto D
	}
	if bn != 0 {
		goto D
	}
	if uint32(aE-2147483647) < 4 {
		goto D
	}
	pD = 0
	if uint32(bo) < uint32(aj) {
		goto gc
	}
	hc = bn
	kz = g5
	pJ = bo
	pK = bS
	kA = pD
	kB = aX
gd:
	if t == 0 {
		bt = u
		ey = bm
		hW = aD
		lu = hc
		bu = kz
		lv = pJ
		hX = pK
		ez = kA
		hY = kB
		lw = l
		goto M
	}
	hd = kz
	kC = 0
	he = kA
	pL = kB
	pM = l
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 < uint32(hd) {
		goto gf
	}
	hf = au + he<<2
	xp = *(*int32)(unsafe.Add(a, uint32(hf)))
	kD = hd
	kE = kC
	pN = xp
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xq = int32(*(*int8)(unsafe.Add(a, uint32(aD+kE))))
	hg = xq + pN*10 - 48
	pO = 1
	eg = kE + pO
	hh = kD + pO
	if 7 < uint32(kD) {
		goto gh
	}
	if uint32(eg) < uint32(t) {
		kD = hh
		kE = eg
		pN = hg
		goto gg
	}
gh:
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	if uint32(eg) < uint32(t) {
		kF = eg
		kG = hh
		kH = hg
		kI = hf
		goto ad
	}
	kK = hh
	hi = eg
	pQ = hh
	kL = he
	kM = hg
	kN = hf
gi:
	if uint32(hi) < uint32(t) {
		hd = kK
		kC = hi
		he = kL
		pL = kM
		pM = kN
		goto ge
	}
	bt = u
	ey = bm
	hW = aD
	lu = hc
	bu = kK
	lv = hi
	hX = pQ
	ez = kL
	hY = kM
	lw = kN
	goto M
D:
	if uint32(bo) < uint32(aj) {
		goto gj
	}
	hj = 1
	kQ = bo
gk:
	if t == 0 {
		kS = hj
		kT = kQ
		goto ae
	}
	if hj == 0 {
		kS = hj
		kT = kQ
		goto ae
	}
	hk = 1
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aD+hk-1))))
	if uint32(t) <= uint32(hk) {
		goto gm
	}
	if kR&255 == 48 {
		hk = hk + 1
		goto gl
	}
gm:
	kS = base.B2i32(kR&255 == 48)
	kT = kR
ae:
	eh = base.B2i32(aE <= 0)
	c0 = kS
	c1 = kT
	goto bM
gc:
	g6 = g5
	kp = bo
	g7 = pD
	pE = aX
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = au + g7<<2
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	if 8 < uint32(g6) {
		goto gp
	}
	kq = g6
	kr = kp
	pF = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xo = int32(*(*int8)(unsafe.Add(a, uint32(kr+l))))
	g9 = xo + pF*10 - 48
	pG = 1
	ef = kr + pG
	ha = kq + pG
	if 7 < uint32(kq) {
		goto gr
	}
	if uint32(ef) < uint32(aj) {
		kq = ha
		kr = ef
		pF = g9
		goto gq
	}
gr:
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	if uint32(ef) < uint32(aj) {
		ks = ef
		kt = ha
		ku = g9
		goto af
	}
	kw = ha
	hb = ef
	pI = ha
	kx = g7
	ky = g9
gs:
	if uint32(hb) < uint32(aj) {
		g6 = kw
		kp = hb
		g7 = kx
		pE = ky
		goto gn
	}
	hc = g8
	kz = kw
	pJ = hb
	pK = pI
	kA = kx
	kB = ky
	goto gd
af:
	pH = 0
	kv = g7 + 1
	if uint32(bm) <= uint32(kv) {
		hJ = u
		hK = bm
		hL = aD
		hM = g8
		hN = pH
		hO = ks
		et = kt
		hP = kv
		hQ = ku
		hR = l
		goto L
	}
	kw = pH
	hb = ks
	pI = kt
	kx = kv
	ky = ku
	goto gs
gp:
	ks = kp
	kt = g6
	ku = pE
	goto af
ad:
	pP = 0
	kJ = he + 1
	if uint32(bm) <= uint32(kJ) {
		hJ = u
		hK = bm
		hL = aD
		hM = hc
		hN = pP
		hO = kF
		et = kG
		hP = kJ
		hQ = kH
		hR = kI
		goto L
	}
	kK = pP
	hi = kF
	pQ = kG
	kL = kJ
	kM = kH
	kN = kI
	goto gi
gf:
	kF = kC
	kG = hd
	kH = pL
	kI = pM
	goto ad
gj:
	kO = bo
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(kO+l))))
	kP = kO + 1
	if uint32(aj) <= uint32(kP) {
		goto gu
	}
	if pR&255 == 48 {
		kO = kP
		goto gt
	}
gu:
	hj = base.B2i32(pR&255 == 48)
	kQ = kP
	goto gk
bN:
	if eh != 0 {
		es = u
		lg = eh
		lh = aD
		li = c0
		goto K
	}
	if c0 != 0 {
		es = u
		lg = eh
		lh = aD
		li = c0
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if av == 45 {
		goto gv
	}
	pS = 3
gw:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(pS)
	xs = m.G0
	pT = 16
	kU = xs - pT
	m.G0 = kU
	pU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(kU)+12)) = pU
	xt = *(*int32)(unsafe.Add(a, uint32(pU+28)))
	xu = *(*int32)(unsafe.Add(a, uint32(xt+8)))
	m.G0 = kU + pT
	xv = *(*int32)(unsafe.Add(a, _consts[18]))
	hl = xu
	ei = xv
	goto bO
gv:
	pS = -3
	goto gw
bP:
	pV = 0
	xx = m.G1
	if xx == 2 {
		goto gx
	}
	hm = hl
	hn = ei
	pW = pV
gy:
	xF = m.G1
	if xF == 2 {
		goto gz
	}
	pX = pV
gA:
	xM = m.G1
	if xM == 0 {
		goto gB
	}
	ej = pW
gC:
	xO = m.G1
	pZ = 0
	if base.B2i32(xO == pZ)|base.B2i32(pX == pZ) != 0 {
		goto gD
	}
	kW = hm
gE:
	xR = m.G1
	if xR == 0 {
		goto gF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	x6 = m.G1
	if x6 == 1 {
		A = u
		B = hl
		C = ei
		D = bn
		E = c0
		F = c1
		G = bS
		H = e
		I = cZ
		J = aX
		K = t
		L = Z
		N = aj
		O = l
		P = ae
		Q = aE
		R = x
		S = au
		T = ag
		U = Y
		V = av
		W = ah
		X = 10
		goto a
	}
	bT = p2
	goto bQ
gx:
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA - 12
	xB = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(xB)))
	xC = *(*int32)(unsafe.Add(a, uint32(kV)))
	xD = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	hm = xC
	hn = xD
	pW = xE
	goto gy
gG:
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = 0
	xZ = m.G2
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x1 + 4
	x2 = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = hm
	*(*int32)(unsafe.Add(a, uint32(kY)+4)) = hn
	*(*int32)(unsafe.Add(a, uint32(kY)+8)) = ej
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 + 12
	p2 = 0
	goto ag
gz:
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI - 4
	xJ = m.G2
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	pX = xL
	goto gA
gB:
	xN = m.G0
	pY = xN - 16
	m.G0 = pY
	ej = pY
	goto gC
gD:
	m.StepsLeft = b - 1
	xP = Fn4014(m, hm, 18088032)
	a = m.M
	b = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		goto gG
	}
	kW = xP
	goto gE
gF:
	if hn == 3249 {
		goto gH
	}
	xU = *(*int32)(unsafe.Add(a, uint32(kW+24)))
	p0 = *(*int32)(unsafe.Add(a, uint32(xU+48)))
	if p0 == 0 {
		kX = 2
		goto ah
	}
	m.StepsLeft = b - 1
	xV = Fn7967(m, p0, hn, ej+12)
	a = m.M
	b = m.StepsLeft
	xW = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	if xV != 0 {
		goto gI
	}
	p1 = 2
gJ:
	kX = p1
ah:
	m.G0 = ej + 16
	p2 = kX
	goto ag
gH:
	xS = *(*int32)(unsafe.Add(a, uint32(kW+24)))
	xT = *(*int32)(unsafe.Add(a, uint32(xS+52)))
	kX = xT
	goto ah
gI:
	p1 = xW
	goto gJ
bR:
	ho = hl
	goto bS
bT:
	if ho != 0 {
		k4 = ho
		hz = ei
		goto bX
	}
	x9 = m.G0
	p3 = 16
	kZ = x9 - p3
	m.G0 = kZ
	p4 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(kZ)+12)) = p4
	ya = *(*int32)(unsafe.Add(a, uint32(p4+28)))
	yb = *(*int32)(unsafe.Add(a, uint32(ya+8)))
	m.G0 = kZ + p3
	yc = *(*int32)(unsafe.Add(a, _consts[18]))
	hp = yb
	hq = yc
	goto bU
bV:
	k0 = 0
	ye = m.G1
	if ye == 2 {
		goto gK
	}
	aF = hp
	el = hq
	bp = 1
	p5 = k0
	c2 = k0
gL:
	yo = m.G1
	if yo == 2 {
		goto gM
	}
	em = k0
gN:
	yv = m.G1
	if yv != 0 {
		goto gO
	}
	en = base.B2i32(aF == 0)
gP:
	yw = m.G1
	if yw == 0 {
		goto gQ
	}
	k2 = en
gR:
	yy = m.G1
	p6 = 0
	if base.B2i32(yy == p6)|base.B2i32(em == p6) != 0 {
		goto gS
	}
	c3 = k2
gT:
	yB = m.G1
	if yB == 0 {
		goto gU
	}
	bq = aF
	eo = c2
gV:
	yD = m.G1
	if yD|eo == 0 {
		goto gW
	}
	yF = m.G1
	if bq != 0 {
		goto gX
	}
	p8 = 1
gY:
	if p8 != 0 {
		goto gZ
	}
	hr = bq
g0:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(em == 2) != 0 {
		goto g1
	}
	qa = hr
g2:
	qb = qa
g3:
	yO = m.G1
	if yO == 0 {
		goto g4
	}
	ep = qb
	hs = c3
	ht = eo
E:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(em == 3) != 0 {
		goto g5
	}
g6:
	yR = m.G1
	if yR == 0 {
		goto g7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y1 = m.G1
	if y1 == 1 {
		A = u
		B = hp
		C = hq
		D = bn
		E = bT
		F = c1
		G = bS
		H = e
		I = cZ
		J = aX
		K = t
		L = Z
		N = aj
		O = l
		P = ae
		Q = aE
		R = x
		S = au
		T = ag
		U = Y
		V = av
		W = ah
		X = 11
		goto a
	}
	qc = hy
	goto bW
gK:
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh - 20
	yi = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(yi)))
	yj = *(*int32)(unsafe.Add(a, uint32(ek)))
	yk = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	yl = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	ym = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	yn = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	aF = yj
	el = yn
	bp = yk
	p5 = yl
	c2 = ym
	goto gL
m:
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = hx
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 4
	yX = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = hu
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = hv
	*(*int32)(unsafe.Add(a, uint32(eq)+16)) = hw
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 + 20
	hy = 0
	goto l
gM:
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr - 4
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	em = yu
	goto gN
gO:
	en = p5
	goto gP
gQ:
	if en != 0 {
		ep = aF
		hs = en
		ht = c2
		goto E
	}
	if aF&3 != 0 {
		ep = aF
		hs = en
		ht = c2
		goto E
	}
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	k1 = yx & 8
	if k1 != 0 {
		ep = aF
		hs = k1
		ht = c2
		goto E
	}
	k2 = k1
	goto gR
gS:
	m.StepsLeft = b - 1
	yz = Fn4014(m, aF, 18088032)
	a = m.M
	b = m.StepsLeft
	yA = m.G1
	if yA == 1 {
		hu = aF
		hv = k2
		hw = c2
		hx = 0
		goto m
	}
	c3 = yz
	goto gT
gU:
	p7 = *(*int32)(unsafe.Add(a, uint32(c3+24)))
	if el != 3249 {
		yC = *(*int32)(unsafe.Add(a, uint32(p7+48)))
		bq = yC
		eo = base.B2i32(bp != 2)
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(p7+52))) = bp
	hy = bp
	goto l
gW:
	if bq == 0 {
		qb = bq
		goto g3
	}
	m.StepsLeft = b - 1
	yE = Fn7970(m, bq, el)
	a = m.M
	b = m.StepsLeft
	hy = bp
	goto l
gX:
	p8 = yF
	goto gY
gZ:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(em == 1) != 0 {
		goto g8
	}
	k3 = bq
g9:
	yJ = m.G1
	if yJ == 0 {
		goto ha
	}
hb:
	hr = k3
	goto g0
g8:
	m.StepsLeft = b - 1
	yH = Fn7962(m, 0)
	a = m.M
	b = m.StepsLeft
	p9 = 1
	yI = m.G1
	if yI == p9 {
		hu = bq
		hv = c3
		hw = eo
		hx = p9
		goto m
	}
	k3 = yH
	goto g9
ha:
	yK = *(*int32)(unsafe.Add(a, uint32(c3+24)))
	*(*int32)(unsafe.Add(a, uint32(yK+48))) = k3
	goto hb
g1:
	m.StepsLeft = b - 1
	yM = Fn7968(m, hr, el, bp)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == 1 {
		hu = hr
		hv = c3
		hw = eo
		hx = 2
		goto m
	}
	qa = yM
	goto g2
g4:
	hy = bp
	goto l
g5:
	m.StepsLeft = b - 1
	Fn4095(m, ep)
	a = m.M
	b = m.StepsLeft
	yQ = m.G1
	if yQ == 1 {
		hu = ep
		hv = hs
		hw = ht
		hx = 3
		goto m
	}
	goto g6
g7:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	k5 = 0
	y4 = m.G1
	if y4 == 2 {
		goto hc
	}
	hA = bT
	qd = k5
	qe = k5
hd:
	zc = m.G1
	if zc == 2 {
		goto he
	}
	hB = k5
hf:
	zj = m.G1
	if zj == 0 {
		goto hg
	}
	br = qd
	hC = qe
hh:
	zl = m.G1
	qf = 0
	if base.B2i32(zl == qf)|base.B2i32(hB == qf) != 0 {
		goto hi
	}
	c4 = hA
hj:
	zo = m.G1
	if zo == 0 {
		goto hk
	}
	hD = hC
hl:
	zq = m.G1
	if zq == 0 {
		goto hm
	}
	hE = c4
	hF = br
hn:
	zs = m.G1
	if base.B2i32(zs == 0)|base.B2i32(hB == 1) != 0 {
		goto ho
	}
hp:
	zu = m.G1
	if zu == 0 {
		goto hq
	}
	er = hE
	c5 = hF
hr:
	zv = m.G1
	if zv == 0 {
		goto hs
	}
	hG = er
ht:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(hB == 2) != 0 {
		goto hu
	}
hv:
	zz = m.G1
	if zz == 0 {
		goto hw
	}
	k8 = hG
	k9 = c5
ai:
	zA = m.G1
	if zA == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	zK = m.G1
	if zK == 1 {
		A = u
		B = k4
		C = hz
		D = bn
		E = bT
		F = c1
		G = bS
		H = e
		I = cZ
		J = aX
		K = t
		L = Z
		N = aj
		O = l
		P = ae
		Q = aE
		R = x
		S = au
		T = ag
		U = Y
		V = av
		W = ah
		X = 12
		goto a
	}
	hH = qh
	goto bZ
hc:
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 - 12
	y8 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(y8)))
	y9 = *(*int32)(unsafe.Add(a, uint32(k6)))
	za = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	zb = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	hA = y9
	qd = zb
	qe = za
	goto hd
F:
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = ld
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF + 4
	zG = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(le))) = la
	*(*int32)(unsafe.Add(a, uint32(le)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(le)+8)) = lc
	zH = m.G2
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = zJ + 12
	qh = 0
	goto aj
he:
	zd = m.G2
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zd))) = zf - 4
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	hB = zi
	goto hf
hg:
	zk = m.G0
	k7 = zk - 32
	m.G0 = k7
	br = k7
	hC = k7 + 28
	goto hh
hi:
	m.StepsLeft = b - 1
	zm = Fn5919(m, hA, hC)
	a = m.M
	b = m.StepsLeft
	zn = m.G1
	if zn == 1 {
		la = hA
		lb = br
		lc = hC
		ld = 0
		goto F
	}
	c4 = zm
	goto hj
hk:
	zp = *(*int32)(unsafe.Add(a, uint32(br)+28))
	hD = base.B2i32(zp == 0)
	goto hl
hm:
	if hD != 0 {
		er = c4
		c5 = br
		goto hr
	}
	if 4294934527 < uint32(c4) {
		k8 = c4
		k9 = br
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = c4
	zr = *(*int32)(unsafe.Add(a, _consts[19]))
	hE = zr
	hF = br + 16
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn3986(m, hE, 16976058, hF)
	a = m.M
	b = m.StepsLeft
	qg = 1
	zt = m.G1
	if zt == qg {
		la = hE
		lb = hF
		lc = hD
		ld = qg
		goto F
	}
	goto hp
hq:
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	if uint32(er) < 65536 {
		k8 = er
		k9 = c5
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = er
	zw = *(*int32)(unsafe.Add(a, _consts[19]))
	hG = zw
	goto ht
hu:
	m.StepsLeft = b - 1
	Fn3986(m, hG, 16976111, c5)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == 1 {
		la = hG
		lb = c5
		lc = hD
		ld = 2
		goto F
	}
	goto hv
hw:
	base.Wasm_trap_unreachable()
	for {
	}
hx:
	m.G0 = k9 + 32
	qh = k8 & 65535
	goto aj
b0:
	zM = base.B2i32(hH&1 == 0)
	if hH&1 == 0 {
		aG = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 16783275
	zN = *(*int32)(unsafe.Add(a, _consts[20]))
	hI = zN
	lf = zM
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn3986(m, hI, 16819530, x)
	a = m.M
	b = m.StepsLeft
	zP = m.G1
	if zP == 1 {
		A = hI
		B = lf
		C = hz
		D = bn
		E = bT
		F = c1
		G = bS
		H = e
		I = cZ
		J = aX
		K = t
		L = Z
		N = aj
		O = l
		P = ae
		Q = aE
		R = x
		S = au
		T = ag
		U = Y
		V = av
		W = ah
		X = 13
		goto a
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if av == 45 {
		zT = 65535
		*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(zT)
		aG = es
		goto b
	}
	zS = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(zS)
	aG = es
	goto b
b6:
	eu = 0
	zV = m.G1
	if zV == 2 {
		goto hy
	}
	ew = 16957089
	c6 = eu
	qi = eu
	qj = eu
	lj = eu
hz:
	z5 = m.G1
	if z5 == 2 {
		goto hA
	}
	hS = eu
hB:
	Ac = m.G1
	if Ac == 0 {
		goto hC
	}
	lk = qi
	bs = qj
hD:
	Ag = m.G1
	if Ag == 0 {
		goto hE
	}
	hT = lk
hF:
	Ah = m.G1
	ql = 0
	if base.B2i32(Ah == ql)|base.B2i32(hS == ql) != 0 {
		goto hG
	}
	hU = hT
hH:
	Ak = m.G1
	if Ak == 0 {
		goto hI
	}
	hV = lj
hJ:
	Am = m.G1
	if base.B2i32(Am == 0)|base.B2i32(hS == 1) != 0 {
		goto hK
	}
	ll = c6
hL:
	Ap = m.G1
	if Ap == 0 {
		goto hM
	}
	lm = ew
	ln = ll
	lo = hU
hN:
	As = m.G1
	if base.B2i32(As == 0)|base.B2i32(hS == 2) != 0 {
		goto hO
	}
ak:
	Av = m.G1
	if Av == 0 {
		goto hP
	}
al:
	AF = m.G1
	if AF == 1 {
		A = hJ
		B = hK
		C = hL
		D = hM
		E = hN
		F = hO
		G = et
		H = e
		I = hP
		J = hQ
		K = t
		L = Z
		N = aj
		O = hR
		P = ae
		Q = aE
		R = x
		S = au
		T = ag
		U = Y
		V = av
		W = ah
		X = 14
		goto a
	}
	goto b7
hy:
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY - 20
	zZ = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(zZ)))
	z0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	z1 = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	z2 = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	z3 = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	z4 = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = z0
	c6 = z4
	qi = z1
	qj = z2
	lj = z3
	goto hz
G:
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Ax))) = lt
	Ay = m.G2
	Az = m.G2
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = AA + 4
	AB = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = lp
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = lq
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = lr
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(ex)+16)) = ls
	AC = m.G2
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = AE + 20
	goto al
hA:
	z6 = m.G2
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z6))) = z8 - 4
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	hS = Ab
	goto hB
hC:
	Ad = m.G0
	qk = Ad - 16
	m.G0 = qk
	m.StepsLeft = b - 1
	Ae = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	lk = base.B2i32(Af == 2)
	bs = qk
	goto hD
hE:
	if lk != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = c6
	hT = bs + 8
	goto hF
hG:
	m.StepsLeft = b - 1
	Ai = Fn8823(m, hT)
	a = m.M
	b = m.StepsLeft
	Aj = m.G1
	if Aj == 1 {
		lp = ew
		lq = c6
		lr = hT
		ls = lj
		lt = 0
		goto G
	}
	hU = Ai
	goto hH
hI:
	Al = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	hV = Al
	goto hJ
hK:
	m.StepsLeft = b - 1
	An = Fn3993(m, 0, hU, hV, ew, c6)
	a = m.M
	b = m.StepsLeft
	qm = 1
	Ao = m.G1
	if Ao == qm {
		lp = ew
		lq = c6
		lr = hU
		ls = hV
		lt = qm
		goto G
	}
	ll = An
	goto hL
hM:
	Aq = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ll
	Ar = *(*int32)(unsafe.Add(a, _consts[13]))
	lm = Aq
	ln = Ar
	lo = bs + 12
	goto hN
hO:
	qn = 1
	m.StepsLeft = b - 1
	At = Fn8705(m, lm, ln, qn, lo)
	a = m.M
	b = m.StepsLeft
	Au = m.G1
	if Au == qn {
		lp = lm
		lq = ln
		lr = lo
		ls = hV
		lt = 2
		goto G
	}
	goto ak
hP:
	m.G0 = bs + 16
	goto al
b8:
	qo = hN
	goto b9
ca:
	if uint32(ez) < uint32(ey) {
		goto hQ
	}
	c7 = ey - 1
hR:
	if uint32(bu) <= 8 {
		goto hS
	}
	qC = hW
	qD = hX
	qE = hY
hT:
	AI = base.I32_div_s(aE, int32(9))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = AI
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c7 + 1
	if av == 45 {
		goto hU
	}
	qF = 2
hV:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(qF)
	qG = e + c7<<2
	qH = qG
	qI = qC
	lC = c7 + 3
	lD = qG + 16
	qJ = qD
	qK = qE
	qL = c7
	goto cb
hQ:
	c7 = ez
	goto hR
hS:
	lx = au + c7<<2
	qp = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = (1 - bu) & 7
	if ly == 0 {
		goto hW
	}
	qq = qp
	qr = bu
	qs = ly
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = 1
	qu = qr + qt
	qv = qq * 10
	lz = qs - qt
	if lz != 0 {
		qq = qv
		qr = qu
		qs = lz
		goto hX
	}
	lA = qv
	lB = qu
	qw = lz
hY:
	if uint32(bu) <= 1 {
		goto hZ
	}
	qB = lA
h0:
	*(*int32)(unsafe.Add(a, uint32(lx))) = qB
	qC = lx
	qD = lB
	qE = qw
	goto hT
hW:
	lA = qp
	lB = bu
	qw = ly
	goto hY
hZ:
	qx = lB - 9
	qy = lA
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qz = qy * 100000000
	qA = qx + 8
	if qA != 0 {
		qx = qA
		qy = qz
		goto h1
	}
	qB = qz
	goto h0
hU:
	qF = -2
	goto hV
cc:
	lE = lC
	lF = lD
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lE == 2 {
		goto ch
	}
	lG = lE - 1
	AK = *(*int32)(unsafe.Add(a, uint32(lF)))
	if AK == 0 {
		lE = lG
		lF = lF - 4
		goto h2
	}
	qM = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = lG - qM
	qN = lG
	qO = qM
	qP = e + 12
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qQ = 1
	hZ = qO - qQ
	lH = qN - qQ
	lI = qP + 4
	AL = *(*int32)(unsafe.Add(a, uint32(lI)))
	if AL == 0 {
		qN = lH
		qO = hZ
		qP = lI
		goto h3
	}
	AM = base.B2i32(hZ == 0)
	if hZ == 0 {
		aG = bt
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = lH
	lJ = AM
	qR = lH
	lK = hZ
	lL = lI
	goto cd
ce:
	m.StepsLeft = b - 1
	AO = Fn525(m, e, lK)
	a = m.M
	b = m.StepsLeft
	AP = m.G1
	if AP == 1 {
		A = bt
		B = lJ
		C = qI
		D = lu
		E = qR
		F = lK
		G = lL
		H = e
		I = ez
		J = qK
		K = qL
		L = Z
		N = aj
		O = lw
		P = ae
		Q = aE
		R = x
		S = au
		T = ag
		U = Y
		V = av
		W = ah
		X = 15
		goto a
	}
	qS = AO
	goto cf
cg:
	if qS == 0 {
		aG = bt
		goto b
	}
	AR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qT = AR << 2
	if qT == 0 {
		aG = bt
		goto b
	}
	base.MemoryCopy(m, au, lL, qT)
	aG = bt
	goto b
ci:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if av == 45 {
		goto h4
	}
	qU = 1
h5:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(qU)
	goto cj
h4:
	qU = -1
	goto h5
ck:
	lM = x + 44
	AU = *(*int32)(unsafe.Add(a, uint32(lM)))
	if AU == 0 {
		goto am
	}
	qV = *(*int32)(unsafe.Add(a, uint32(lM)))
	qW = 0
	*(*int32)(unsafe.Add(a, uint32(lM))) = qW
	if qV == qW {
		goto am
	}
	qX = qV + 4
	AV = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int64)(unsafe.Add(a, uint32(qX))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, AV)
	a = m.M
	b = m.StepsLeft
am:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aG))) = Z
	goto cl
cm:
	m.G0 = h0 + 48
	goto cn
}
func Fn1078(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, eE, eF, eG, eH, eI, bP, eJ, eK, eL, cZ, bQ, bR, eM, eN, eO int32
	var eP, eQ, eR, eS, c, eT, eU, eV, c0, bS, c1, eW, eX, u, eY, c2 int32
	var eZ, e0, v, e1, e2, w, e3, e4, e5, e6, e7, e8, bT, e9, fa, fb int32
	var bU, bV, be, fc, fd, fe, ff, fg, fh, fi, bW, fj, c3, fk, fl, bf int32
	var fm, c4, fn, fo, c5, c6, fp, fq, fr, fs, ft, fu, bX, fv, fw, fx int32
	var c7, c8, fy, q, fz, fA, fB, fC, r, fD, fE, l, fF, fG, fH, fI int32
	var fJ, fK, bY, fL, fM, fN, bZ, b0, bg, fO, fP, fQ, fR, fS, fT, fU int32
	var b1, fV, c9, fW, fX, bh, fY, da, fZ, f0, db, dc, f1, f2, f3, f4 int32
	var f5, f6, b2, f7, f8, f9, dd, ga, bi, gb, gc, de, gd, ge, gf, gg int32
	var gh, b3, gi, gj, gk, bj, b4, df, gl, gm, gn, gp, gq, gr, gs, dg int32
	var gt, gu, b5, gv, dh, di, gw, gx, dj, gy, gz, gA, gB, gC, gD, gE int32
	var b6, gF, gG, gH, dk, gI, n, gJ, gK, gL, dl, gM, gN, k, gO, b7 int32
	var gP, gQ, gR, gS, gT, b8, gU, gV, gW, x, dm, dn, gX, gY, gZ, g0 int32
	var g1, g2, g3, do, g4, g5, g6, b9, ca, g7, dp, dq, g8, g9, dr, ha int32
	var hb, hc, hd, he, hf, hg, cb, hh, hi, hj, ds, hk, h, hl, dt, hm int32
	var hn, ho, hp, hq, bk, hr, hs, ht, hu, bl, o, bm, du, hv, hw, hx int32
	var hy, hz, hA, hB, cc, hC, hD, dv, y, hE, dw, hF, hG, hH, hI, cd int32
	var hJ, hK, dx, ce, hL, hM, dy, hN, hO, dz, dA, dB, hP, hQ, hR, hS int32
	var hT, hU, bn, hV, hW, hX, hY, hZ, h0, bo, h1, dC, h2, h3, h4, h5 int32
	var h6, dD, h7, h8, j, bp, h9, ia, ib, ic, id, ie, ig, bq, ih, dE int32
	var ii, dF, dG, ij, z, dH, br, dI, ik, dJ, il, im, in, dK, io, ip int32
	var iq, ir, cf, is, it, iu, cg, ch, iv, iw, ix, iy, iz, iA, dL, iB int32
	var iC, iD, iE, iF, iG, bs, iH, iI, iJ, iK, iL, iM, bt, iN, iO, iP int32
	var iQ, ci, bu, cj, ck, iR, iS, iT, iU, iV, iW, iX, cl, iY, dM, iZ int32
	var i0, cm, i1, dN, i2, dO, dP, i3, i4, i5, i6, i7, i8, bv, i9, ja int32
	var jb, jc, jd, je, bw, jf, jg, jh, ji, jj, jk, bx, jl, jm, jn, jo int32
	var cn, by, co, cp, jp, jq, jr, js, jt, ju, jv, cq, jw, dQ, jx, jy int32
	var cr, jz, dR, jA, dS, dT, jB, jC, jD, jE, jF, jG, bz, jH, jI, jJ int32
	var jK, jL, jM, bA, jN, dU, jO, jP, jQ, jR, jS, bB, jT, jU, jV, jW int32
	var bC, A, cs, ct, jX, jY, jZ, j0, j1, j2, j3, bD, j4, dV, dW, j5 int32
	var j6, bE, j7, j8, dX, j9, cu, ka, dY, kb, cv, cw, cx, kc, kd, ke int32
	var kf, kg, kh, bF, ki, kj, kk, kl, km, kn, B, ko, kp, kq, C, kr int32
	var ks, kt, ku, D, kv, kw, kx, E, ky, kz, kA, kB, F, kC, kD, kE int32
	var G, kF, kG, kH, kI, H, kJ, kK, kL, I, kM, dZ, kN, kO, kP, J int32
	var kQ, kR, kS, K, kT, d0, kU, kV, kW, L, kX, kY, kZ, N, k0, d1 int32
	var k1, k2, k3, O, k4, k5, k6, P, k7, k8, k9, la, Q, lb, lc, ld int32
	var R, le, d2, lf, lg, lh, S, li, lj, lk, T, ll, lm, ln, lo, U int32
	var lp, lq, lr, V, ls, lt, lu, lv, W, lw, lx, ly, X, lz, d3, lA int32
	var lB, lC, Y, lD, lE, lF, Z, lG, d4, lH, lI, lJ, aa, lK, lL, lM int32
	var ab, lN, d5, lO, lP, lQ, ac, lR, lS, lT, ad, lU, d6, lV, lW, lX int32
	var ae, lY, lZ, l0, af, l1, d7, l2, l3, l4, ag, l5, l6, l7, ah, l8 int32
	var l9, ma, mb, ai, mc, md, me, aj, mf, d8, mg, mh, mi, ak, mj, mk int32
	var ml, al, mm, d9, mn, mo, mp, am, mq, mr, ms, an, mt, ea, mu, mv int32
	var mw, ao, mx, my, mz, ap, mA, eb, mB, mC, mD, aq, mE, mF, mG, ar int32
	var mH, mI, mJ, mK, as, mL, mM, mN, at, mO, mP, mQ, mR, au, mS, mT int32
	var mU, av, mV, mW, mX, mY, aw, mZ, m0, m1, ax, m2, m3, m4, m5, ay int32
	var m6, m7, m8, az, m9, ec, na, nb, nc, aA, nd, ne, nf, p, ng, nh int32
	var ni, nj, bG, nk, ed, nl, nm, nn, no, np, bH, nq, nr, ns, nt, cy int32
	var bI, cz, cA, nu, nv, nw, nx, ny, nz, nA, cB, nB, ee, nC, nD, cC int32
	var nE, ef, nF, eg, eh, nG, nH, nI, nJ, nK, nL, bJ, nM, nN, nO, nP int32
	var nQ, nR, bK, nS, ei, nT, nU, nV, nW, nX, bL, nY, nZ, n0, n1, cD int32
	var bM, cE, cF, n2, n3, n4, n5, n6, n7, n8, cG, n9, ej, oa, ob, cH int32
	var oc, ek, od, el, em, oe, of, og, oh, oi, oj, bN, ok, ol, om, on int32
	var oo, op, aB, oq, or, os, aC, ot, ou, ov, ow, aD, ox, oy, oz, aE int32
	var oA, oB, oC, oD, s, oE, cI, oF, oG, oH, oI, oJ, cJ, oK, oL, oM int32
	var aF, en, eo, oN, oO, oP, oQ, oR, oS, oT, ep, oU, oV, oW, cK, cL int32
	var oX, eq, er, oY, oZ, es, o0, o1, o2, o3, o4, o5, o6, cM, o7, o8 int32
	var o9, et, pa, t, pb, cN, pc, pd, pe, pf, pg, cO, ph, pi, pj, aG int32
	var eu, ev, pk, pl, pm, pn, po, pp, pq, ew, pr, ps, pt, cP, cQ, pu int32
	var ex, ey, pv, pw, ez, px, py, pz, pA, pB, pC, pD, cR, pE, pF, pG int32
	var eA, pH, i, pI, pJ, pK, pL, pM, pN, cS, pO, pP, pQ, cT, cU, cV int32
	var pR, pS, pT, pU, pV, pW, pX, pY, eB, eC, pZ, p0, p1, p2, p3, p4 int32
	var p5, cW, p6, p7, p8, p9, qa, qb, aH, qc, qd, qe, aI, qf, qg, qh int32
	var qi, aJ, qj, qk, ql, aK, qm, qn, qo, qp, aL, qq, qr, qs, aM, qt int32
	var qu, qv, qw, aN, qx, qy, qz, aO, qA, qB, qC, qD, aP, qE, qF, qG int32
	var aQ, qH, qI, qJ, qK, aR, qL, qM, qN, aS, qO, eD, qP, qQ, qR, aT int32
	var qS, qT, qU, aU, qV, qW, qX, qY, aV, qZ, q0, q1, aW, q2, q3, q4 int32
	var q5, aX, q6, q7, q8, aY, q9, ra, rb, rc, aZ, rd, re, rf, a0, rg int32
	var rh, ri, rj, a1, rk, rl, rm, a2, rn, ro, rp, rq, a3, rr, rs, rt int32
	var a4, ru, rv, rw, rx, a5, ry, rz, rA, a6, rB, rC, rD, rE, a7, rF int32
	var rG, rH, a8, rI, rJ, rK, rL, a9, rM, rN, rO, ba, rP, rQ, rR, rS int32
	var bb, rT, rU, rV, bc, rW, rX, rY, rZ, bO, r0, r1, r2, cX, r3, r4 int32
	var d, e, f, g, r5, r6, r7, r8, r9, sa, cY, sb, sc, sd int32
	_ = hM
	bd = 0
	eE = m.G1
	if eE == 2 {
		goto B
	}
	cZ = bd
	bQ = bd
	bR = bd
C:
	eM = m.G1
	if eM == 2 {
		goto D
	}
	c = bd
E:
	eT = m.G1
	if eT == 0 {
		goto F
	}
	u = cZ
G:
	eY = m.G1
	c2 = 0
	if base.B2i32(eY == c2)|base.B2i32(c == c2) != 0 {
		goto H
	}
	v = bQ
I:
	e1 = m.G1
	if e1 == 0 {
		goto J
	}
	w = bR
K:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	q = u
M:
	fz = m.G1
	if fz == 0 {
		goto N
	}
O:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(c == 2) != 0 {
		goto P
	}
	r = v
Q:
	fD = m.G1
	if fD == 0 {
		goto R
	}
	l = w
S:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 3) != 0 {
		goto T
	}
	bi = q
U:
	gb = m.G1
	if gb == 0 {
		goto V
	}
W:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(c == 4) != 0 {
		goto X
	}
	n = bi
Y:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(c == 5) != 0 {
		goto Z
	}
	dl = r
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
	k = dl
ac:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(c == 6) != 0 {
		goto ad
	}
	h = l
ae:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(c == 7) != 0 {
		goto af
	}
ag:
	hZ = m.G1
	if hZ == 0 {
		goto ah
	}
	bo = n
ai:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(c == 8) != 0 {
		goto aj
	}
ak:
	iF = m.G1
	if iF == 0 {
		goto al
	}
	bs = bo
am:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
ao:
	jd = m.G1
	if jd == 0 {
		goto ap
	}
	bw = bs
aq:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	jL = m.G1
	if jL == 0 {
		goto at
	}
	bA = bw
au:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
aw:
	km = m.G1
	if km == 0 {
		goto ax
	}
	B = bA
ay:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 12) != 0 {
		goto az
	}
	C = k
aA:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 13) != 0 {
		goto aB
	}
aC:
	kt = m.G1
	if kt == 0 {
		goto aD
	}
	D = B
aE:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c == 14) != 0 {
		goto aF
	}
	E = C
aG:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(c == 15) != 0 {
		goto aH
	}
aI:
	kA = m.G1
	if kA == 0 {
		goto aJ
	}
	F = D
aK:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(c == 16) != 0 {
		goto aL
	}
	G = E
aM:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(c == 17) != 0 {
		goto aN
	}
aO:
	kH = m.G1
	if kH == 0 {
		goto aP
	}
	H = F
aQ:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(c == 18) != 0 {
		goto aR
	}
	I = G
aS:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(c == 19) != 0 {
		goto aT
	}
aU:
	kO = m.G1
	if kO == 0 {
		goto aV
	}
	J = H
aW:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(c == 20) != 0 {
		goto aX
	}
	K = I
aY:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(c == 21) != 0 {
		goto aZ
	}
a0:
	kV = m.G1
	if kV == 0 {
		goto a1
	}
	L = J
a2:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(c == 22) != 0 {
		goto a3
	}
	N = K
a4:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(c == 23) != 0 {
		goto a5
	}
a6:
	k2 = m.G1
	if k2 == 0 {
		goto a7
	}
	O = L
a8:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(c == 24) != 0 {
		goto a9
	}
	P = N
ba:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(c == 25) != 0 {
		goto bb
	}
bc:
	k9 = m.G1
	if k9 == 0 {
		goto bd
	}
	Q = O
be:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(c == 26) != 0 {
		goto bf
	}
	R = P
bg:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(c == 27) != 0 {
		goto bh
	}
bi:
	lg = m.G1
	if lg == 0 {
		goto bj
	}
	S = Q
bk:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(c == 28) != 0 {
		goto bl
	}
	T = R
bm:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(c == 29) != 0 {
		goto bn
	}
bo:
	ln = m.G1
	if ln == 0 {
		goto bp
	}
	U = S
bq:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(c == 30) != 0 {
		goto br
	}
	V = T
bs:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(c == 31) != 0 {
		goto bt
	}
bu:
	lu = m.G1
	if lu == 0 {
		goto bv
	}
	W = U
bw:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(c == 32) != 0 {
		goto bx
	}
	X = V
by:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(c == 33) != 0 {
		goto bz
	}
bA:
	lB = m.G1
	if lB == 0 {
		goto bB
	}
	Y = W
bC:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(c == 34) != 0 {
		goto bD
	}
	Z = X
bE:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(c == 35) != 0 {
		goto bF
	}
bG:
	lI = m.G1
	if lI == 0 {
		goto bH
	}
	aa = Y
bI:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(c == 36) != 0 {
		goto bJ
	}
	ab = Z
bK:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(c == 37) != 0 {
		goto bL
	}
bM:
	lP = m.G1
	if lP == 0 {
		goto bN
	}
	ac = aa
bO:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(c == 38) != 0 {
		goto bP
	}
	ad = ab
bQ:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(c == 39) != 0 {
		goto bR
	}
bS:
	lW = m.G1
	if lW == 0 {
		goto bT
	}
	ae = ac
bU:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(c == 40) != 0 {
		goto bV
	}
	af = ad
bW:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(c == 41) != 0 {
		goto bX
	}
bY:
	l3 = m.G1
	if l3 == 0 {
		goto bZ
	}
	ag = ae
b0:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(c == 42) != 0 {
		goto b1
	}
	ah = af
b2:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(c == 43) != 0 {
		goto b3
	}
b4:
	ma = m.G1
	if ma == 0 {
		goto b5
	}
	ai = ag
b6:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(c == 44) != 0 {
		goto b7
	}
	aj = ah
b8:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(c == 45) != 0 {
		goto b9
	}
ca:
	mh = m.G1
	if mh == 0 {
		goto cb
	}
	ak = ai
cc:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(c == 46) != 0 {
		goto cd
	}
	al = aj
ce:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(c == 47) != 0 {
		goto cf
	}
cg:
	mo = m.G1
	if mo == 0 {
		goto ch
	}
	am = ak
ci:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(c == 48) != 0 {
		goto cj
	}
	an = al
ck:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(c == 49) != 0 {
		goto cl
	}
cm:
	mv = m.G1
	if mv == 0 {
		goto cn
	}
	ao = am
co:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(c == 50) != 0 {
		goto cp
	}
	ap = an
cq:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(c == 51) != 0 {
		goto cr
	}
cs:
	mC = m.G1
	if mC == 0 {
		goto ct
	}
	aq = ao
cu:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(c == 52) != 0 {
		goto cv
	}
	ar = ap
cw:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(c == 53) != 0 {
		goto cx
	}
cy:
	mJ = m.G1
	if mJ == 0 {
		goto cz
	}
	as = aq
cA:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(c == 54) != 0 {
		goto cB
	}
	at = ar
cC:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(c == 55) != 0 {
		goto cD
	}
cE:
	mQ = m.G1
	if mQ == 0 {
		goto cF
	}
	au = as
cG:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(c == 56) != 0 {
		goto cH
	}
	av = at
cI:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(c == 57) != 0 {
		goto cJ
	}
cK:
	mX = m.G1
	if mX == 0 {
		goto cL
	}
	aw = au
cM:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(c == 58) != 0 {
		goto cN
	}
	ax = av
cO:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(c == 59) != 0 {
		goto cP
	}
cQ:
	m4 = m.G1
	if m4 == 0 {
		goto cR
	}
	ay = aw
cS:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(c == 60) != 0 {
		goto cT
	}
	az = ax
cU:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(c == 61) != 0 {
		goto cV
	}
cW:
	nb = m.G1
	if nb == 0 {
		goto cX
	}
	aA = ay
cY:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(c == 62) != 0 {
		goto cZ
	}
	p = az
c0:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(c == 63) != 0 {
		goto c1
	}
c2:
	ni = m.G1
	if ni == 0 {
		goto c3
	}
	bG = aA
c4:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(c == 64) != 0 {
		goto c5
	}
c6:
	nQ = m.G1
	if nQ == 0 {
		goto c7
	}
	bK = bG
c8:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(c == 65) != 0 {
		goto c9
	}
da:
	oo = m.G1
	if oo == 0 {
		goto db
	}
	aB = bK
dc:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(c == 66) != 0 {
		goto dd
	}
	aC = p
de:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(c == 67) != 0 {
		goto df
	}
dg:
	ov = m.G1
	if ov == 0 {
		goto dh
	}
	aD = aB
di:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(c == 68) != 0 {
		goto dj
	}
	aE = aC
dk:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(c == 69) != 0 {
		goto dl
	}
dm:
	oC = m.G1
	if oC == 0 {
		goto dn
	}
	s = aD
do:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(c == 70) != 0 {
		goto dp
	}
	t = aE
dq:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(c == 71) != 0 {
		goto dr
	}
	i = h
ds:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(c == 72) != 0 {
		goto dt
	}
du:
	qa = m.G1
	if qa == 0 {
		goto dv
	}
	aH = s
dw:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(c == 73) != 0 {
		goto dx
	}
	aI = t
dy:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(c == 74) != 0 {
		goto dz
	}
dA:
	qh = m.G1
	if qh == 0 {
		goto dB
	}
	aJ = aH
dC:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(c == 75) != 0 {
		goto dD
	}
	aK = aI
dE:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(c == 76) != 0 {
		goto dF
	}
dG:
	qo = m.G1
	if qo == 0 {
		goto dH
	}
	aL = aJ
dI:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(c == 77) != 0 {
		goto dJ
	}
	aM = aK
dK:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(c == 78) != 0 {
		goto dL
	}
dM:
	qv = m.G1
	if qv == 0 {
		goto dN
	}
	aN = aL
dO:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(c == 79) != 0 {
		goto dP
	}
	aO = aM
dQ:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(c == 80) != 0 {
		goto dR
	}
dS:
	qC = m.G1
	if qC == 0 {
		goto dT
	}
	aP = aN
dU:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(c == 81) != 0 {
		goto dV
	}
	aQ = aO
dW:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(c == 82) != 0 {
		goto dX
	}
dY:
	qJ = m.G1
	if qJ == 0 {
		goto dZ
	}
	aR = aP
d0:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(c == 83) != 0 {
		goto d1
	}
	aS = aQ
d2:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(c == 84) != 0 {
		goto d3
	}
d4:
	qQ = m.G1
	if qQ == 0 {
		goto d5
	}
	aT = aR
d6:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(c == 85) != 0 {
		goto d7
	}
	aU = aS
d8:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(c == 86) != 0 {
		goto d9
	}
ea:
	qX = m.G1
	if qX == 0 {
		goto eb
	}
	aV = aT
ec:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(c == 87) != 0 {
		goto ed
	}
	aW = aU
ee:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(c == 88) != 0 {
		goto ef
	}
eg:
	q4 = m.G1
	if q4 == 0 {
		goto eh
	}
	aX = aV
ei:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(c == 89) != 0 {
		goto ej
	}
	aY = aW
ek:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(c == 90) != 0 {
		goto el
	}
em:
	rb = m.G1
	if rb == 0 {
		goto en
	}
	aZ = aX
eo:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(c == 91) != 0 {
		goto ep
	}
	a0 = aY
eq:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(c == 92) != 0 {
		goto er
	}
es:
	ri = m.G1
	if ri == 0 {
		goto et
	}
	a1 = aZ
eu:
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(c == 93) != 0 {
		goto ev
	}
	a2 = a0
ew:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(c == 94) != 0 {
		goto ex
	}
ey:
	rp = m.G1
	if rp == 0 {
		goto ez
	}
	a3 = a1
eA:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(c == 95) != 0 {
		goto eB
	}
	a4 = a2
eC:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(c == 96) != 0 {
		goto eD
	}
eE:
	rw = m.G1
	if rw == 0 {
		goto eF
	}
	a5 = a3
eG:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(c == 97) != 0 {
		goto eH
	}
	a6 = a4
eI:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(c == 98) != 0 {
		goto eJ
	}
eK:
	rD = m.G1
	if rD == 0 {
		goto eL
	}
	a7 = a5
eM:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(c == 99) != 0 {
		goto eN
	}
	a8 = a6
eO:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(c == 100) != 0 {
		goto eP
	}
eQ:
	rK = m.G1
	if rK == 0 {
		goto eR
	}
	a9 = a7
eS:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(c == 101) != 0 {
		goto eT
	}
	ba = a8
eU:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(c == 102) != 0 {
		goto eV
	}
eW:
	rR = m.G1
	if rR == 0 {
		goto eX
	}
	bb = a9
eY:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(c == 103) != 0 {
		goto eZ
	}
	bc = ba
e0:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(c == 104) != 0 {
		goto e1
	}
e2:
	rY = m.G1
	if rY == 0 {
		goto e3
	}
	bO = bb
e4:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(c == 105) != 0 {
		goto e5
	}
	cX = bc
e6:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(c == 106) != 0 {
		goto e7
	}
e:
	m.StepsLeft = b
	return
B:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 12
	eI = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	eK = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	cZ = eJ
	bQ = eL
	bR = eK
	goto C
a:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = g
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 4
	sa = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = d
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = f
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 12
	m.StepsLeft = b
	return
D:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	c = eS
	goto E
F:
	eU = 1
	eV = m.G0
	c0 = 16
	bS = eV - c0
	m.G0 = bS
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = c1
	eW = *(*int32)(unsafe.Add(a, uint32(c1+28)))
	*(*uint8)(unsafe.Add(a, uint32(eW+260))) = uint8(eU)
	m.G0 = bS + c0
	*(*int32)(unsafe.Add(a, _consts[21])) = 2
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	eX = *(*int32)(unsafe.Add(a, _consts[24]))
	u = eX
	goto G
H:
	m.StepsLeft = b - 1
	eZ = Fn7932(m, 16828379, 13)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = u
		e = bQ
		f = bR
		g = 0
		goto a
	}
	v = eZ
	goto I
J:
	e2 = *(*int32)(unsafe.Add(a, _consts[24]))
	w = e2
	goto K
L:
	e4 = m.G1
	if e4 == 2 {
		goto e8
	}
	bU = u
	bV = v
	be = w
e9:
	fc = m.G1
	if fc == 2 {
		goto fa
	}
	bW = 0
fb:
	fj = m.G1
	c3 = 0
	if base.B2i32(fj == c3)|base.B2i32(bW == c3) != 0 {
		goto fc
	}
	bf = be
fd:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bW == 1) != 0 {
		goto fe
	}
ff:
	fo = m.G1
	if fo == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = 1
	fy = m.G1
	if fy == c8 {
		d = u
		e = v
		f = w
		g = c8
		goto a
	}
	q = c7
	goto M
e8:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 12
	e8 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	fa = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = e9
	bV = fa
	be = fb
	goto e9
g:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = c6
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = c5
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	c7 = 0
	goto f
fa:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bW = fi
	goto fb
fc:
	m.StepsLeft = b - 1
	fk = Fn3416(m, bU, bV, be)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		c5 = be
		c6 = 0
		goto g
	}
	bf = fk
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn8799(m, bf)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	fn = m.G1
	if fn == c4 {
		c5 = bf
		c6 = c4
		goto g
	}
	goto ff
fg:
	c7 = bf
	goto f
N:
	*(*int32)(unsafe.Add(a, _consts[25])) = q
	goto O
P:
	m.StepsLeft = b - 1
	fB = Fn7932(m, 16825255, 5)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		d = q
		e = v
		f = w
		g = 2
		goto a
	}
	r = fB
	goto Q
R:
	fE = *(*int32)(unsafe.Add(a, _consts[26]))
	l = fE
	goto S
T:
	fG = m.G1
	if fG == 2 {
		goto fh
	}
	bZ = q
	b0 = r
	bg = l
fi:
	fO = m.G1
	if fO == 2 {
		goto fj
	}
	b1 = 0
fk:
	fV = m.G1
	c9 = 0
	if base.B2i32(fV == c9)|base.B2i32(b1 == c9) != 0 {
		goto fl
	}
	bh = bg
fm:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(b1 == 1) != 0 {
		goto fn
	}
fo:
	f0 = m.G1
	if f0 == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ga = m.G1
	if ga == 1 {
		d = q
		e = r
		f = l
		g = 3
		goto a
	}
	bi = dd
	goto U
fh:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 12
	fK = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bY)))
	fM = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	bZ = fL
	b0 = fM
	bg = fN
	goto fi
i:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = dc
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = db
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 12
	dd = 0
	goto h
fj:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b1 = fU
	goto fk
fl:
	m.StepsLeft = b - 1
	fW = Fn3416(m, bZ, b0, bg)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		db = bg
		dc = 0
		goto i
	}
	bh = fW
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn8799(m, bh)
	a = m.M
	b = m.StepsLeft
	da = 1
	fZ = m.G1
	if fZ == da {
		db = bh
		dc = da
		goto i
	}
	goto fo
fp:
	dd = bh
	goto h
V:
	*(*int32)(unsafe.Add(a, _consts[27])) = bi
	goto W
X:
	de = 0
	gd = m.G1
	if gd == 2 {
		goto fq
	}
	bj = 16948721
	b4 = 5
	df = de
fr:
	gl = m.G1
	if gl == 2 {
		goto fs
	}
	dg = de
ft:
	gt = m.G1
	if gt == 0 {
		goto fu
	}
	b5 = df
fv:
	gv = m.G1
	dh = 0
	if base.B2i32(gv == dh)|base.B2i32(dg == dh) != 0 {
		goto fw
	}
	dj = bj
fx:
	gy = m.G1
	if gy == 0 {
		goto fy
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gI = m.G1
	if gI == 1 {
		d = bi
		e = r
		f = l
		g = 4
		goto a
	}
	n = dk
	goto Y
fq:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 12
	gh = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(b3)))
	gj = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	bj = gi
	b4 = gj
	df = gk
	goto fr
fz:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = di
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bj
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b5
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 12
	dk = 0
	goto j
fs:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dg = gs
	goto ft
fu:
	gu = *(*int32)(unsafe.Add(a, _consts[16]))
	b5 = gu
	goto fv
fw:
	di = 0
	m.StepsLeft = b - 1
	gw = Fn7545(m, b5, bj, b4, di)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto fz
	}
	dj = gw
	goto fx
fy:
	dk = dj
	goto j
Z:
	m.StepsLeft = b - 1
	gK = Fn6070(m, n)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		d = n
		e = r
		f = l
		g = 5
		goto a
	}
	dl = gK
	goto aa
ab:
	gN = *(*int32)(unsafe.Add(a, _consts[25]))
	k = gN
	goto ac
ad:
	b7 = 0
	gP = m.G1
	if gP == 2 {
		goto fA
	}
	x = 16843713
	dm = b7
	dn = b7
fB:
	gX = m.G1
	if gX == 2 {
		goto fC
	}
	do = b7
fD:
	g4 = m.G1
	if g4 == 0 {
		goto fE
	}
	b9 = dm
	ca = dn
fF:
	g7 = m.G1
	dp = 0
	if base.B2i32(g7 == dp)|base.B2i32(do == dp) != 0 {
		goto fG
	}
	dr = x
fH:
	ha = m.G1
	if ha == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hk = m.G1
	if hk == 1 {
		d = n
		e = k
		f = l
		g = 6
		goto a
	}
	h = ds
	goto ae
fA:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(b8)))
	gV = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	x = gU
	dm = gW
	dn = gV
	goto fB
fJ:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = dq
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = x
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = b9
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 12
	ds = 0
	goto k
fC:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	do = g3
	goto fD
fE:
	m.StepsLeft = b - 1
	g5 = Fn9833(m, x)
	a = m.M
	b = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, _consts[28]))
	b9 = g5
	ca = g6
	goto fF
fG:
	dq = 0
	m.StepsLeft = b - 1
	g8 = Fn7931(m, x, b9, ca, dq)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto fJ
	}
	dr = g8
	goto fH
fI:
	ds = dr
	goto k
af:
	dt = 0
	hm = m.G1
	if hm == 2 {
		goto fK
	}
	bl = k
	o = h
	bm = n
	du = dt
fL:
	hv = m.G1
	if hv == 2 {
		goto fM
	}
	cc = dt
fN:
	hC = m.G1
	if hC == 0 {
		goto fO
	}
	y = du
fP:
	hE = m.G1
	dw = 0
	if base.B2i32(hE == dw)|base.B2i32(cc == dw) != 0 {
		goto fQ
	}
fR:
	hG = m.G1
	if hG == 0 {
		goto fS
	}
	cd = bm
fT:
	hJ = m.G1
	if hJ == 0 {
		goto fU
	}
	ce = o
fV:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(cc == 1) != 0 {
		goto fW
	}
l:
	hO = m.G1
	if hO == 0 {
		goto fX
	}
m:
	hY = m.G1
	if hY == 1 {
		d = n
		e = k
		f = h
		g = 7
		goto a
	}
	goto ag
fK:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 16
	hq = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(bk)))
	hs = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bl = hr
	o = hs
	bm = ht
	du = hu
	goto fL
n:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = dB
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = y
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	goto m
fM:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	cc = hB
	goto fN
fO:
	hD = m.G0
	dv = hD - 16
	m.G0 = dv
	y = dv
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn8516(m, bl, o, bm)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		dz = o
		dA = bm
		dB = 0
		goto n
	}
	goto fR
fS:
	hH = *(*int32)(unsafe.Add(a, _consts[29]))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+200))))
	cd = base.B2i32(hI&1 == 0)
	goto fT
fU:
	if cd != 0 {
		goto l
	}
	if o&1 != 0 {
		goto fY
	}
	m.StepsLeft = b - 1
	hK = Fn7938(m, o)
	a = m.M
	b = m.StepsLeft
	dx = hK
fZ:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dx
	ce = y + 12
	goto fV
fY:
	dx = o<<8 | 14
	goto fZ
fW:
	m.StepsLeft = b - 1
	hM = Fn8679(m, bl, 2929, ce)
	a = m.M
	b = m.StepsLeft
	dy = 1
	hN = m.G1
	if hN == dy {
		dz = ce
		dA = cd
		dB = dy
		goto n
	}
	goto l
fX:
	m.G0 = y + 16
	goto m
ah:
	h0 = *(*int32)(unsafe.Add(a, _consts[25]))
	bo = h0
	goto ai
aj:
	dC = 0
	h2 = m.G1
	if h2 == 2 {
		goto f0
	}
	j = bo
	bp = 676
f1:
	h9 = m.G1
	if h9 == 2 {
		goto f2
	}
	bq = dC
f3:
	ih = m.G1
	if ih != 0 {
		goto f4
	}
	dE = base.B2i32(j == 0)
f5:
	ii = m.G1
	if ii == 0 {
		goto f6
	}
f7:
	ik = m.G1
	dJ = 0
	if base.B2i32(ik == dJ)|base.B2i32(bq == dJ) != 0 {
		goto f8
	}
f9:
	im = m.G1
	if im == 0 {
		goto o
	}
b:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bq == 1) != 0 {
		goto ga
	}
gb:
	ip = m.G1
	if ip == 0 {
		goto gc
	}
gd:
	iq = m.G1
	if iq == 0 {
		goto ge
	}
	cf = j
gf:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(bq == 2) != 0 {
		goto gg
	}
gh:
	iu = m.G1
	if iu == 0 {
		goto gi
	}
o:
	iE = m.G1
	if iE == 1 {
		d = bo
		e = k
		f = h
		g = 8
		goto a
	}
	goto ak
f0:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 8
	h6 = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dD)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	j = h7
	bp = h8
	goto f1
c:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ch
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = cg
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = bp
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	goto o
f2:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	bq = ig
	goto f3
f4:
	dE = dC
	goto f5
f6:
	if dE != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if dF&31 != 2 {
		goto b
	}
	dG = 8194
	if dF&dG == dG {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(j+68))) = bp
	ij = *(*int32)(unsafe.Add(a, uint32(j)))
	z = ij
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = z | 131072
	if z != dH {
		goto gk
	}
gl:
	goto f7
gk:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == br {
		goto gm
	}
	dI = br
gn:
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if br != z {
		z = br
		goto gj
	}
	goto gl
gm:
	dI = dH
	goto gn
f8:
	m.StepsLeft = b - 1
	Fn3392(m, j, 4714, bp)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		cg = j
		ch = 0
		goto c
	}
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn3989(m, j, 2)
	a = m.M
	b = m.StepsLeft
	dK = 1
	io = m.G1
	if io == dK {
		cg = j
		ch = dK
		goto c
	}
	goto gb
gc:
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = ir
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn3986(m, cf, 16803714, 0)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		cg = cf
		ch = 2
		goto c
	}
	goto gh
gi:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	iG = *(*int32)(unsafe.Add(a, _consts[25]))
	bs = iG
	goto am
an:
	iI = m.G1
	if iI == 2 {
		goto gp
	}
	ci = bs
	bu = 16864968
	cj = 677
	ck = -1
gq:
	iR = m.G1
	if iR == 2 {
		goto gr
	}
	cl = 0
gs:
	iY = m.G1
	dM = 0
	if base.B2i32(iY == dM)|base.B2i32(cl == dM) != 0 {
		goto gt
	}
	cm = bu
gu:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(cl == 1) != 0 {
		goto gv
	}
p:
	jc = m.G1
	if jc == 1 {
		d = bs
		e = k
		f = h
		g = 9
		goto a
	}
	goto ao
gp:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bt)))
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ci = iN
	bu = iO
	cj = iP
	ck = iQ
	goto gq
q:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = dP
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ci
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = ck
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 16
	goto p
gr:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	cl = iX
	goto gs
gt:
	m.StepsLeft = b - 1
	iZ = Fn7933(m, bu)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		dO = bu
		dP = 0
		goto q
	}
	cm = iZ
	goto gu
gv:
	m.StepsLeft = b - 1
	Fn8675(m, ci, cm, cj, ck, 2)
	a = m.M
	b = m.StepsLeft
	dN = 1
	i2 = m.G1
	if i2 == dN {
		dO = cm
		dP = dN
		goto q
	}
	goto p
ap:
	je = *(*int32)(unsafe.Add(a, _consts[25]))
	bw = je
	goto aq
ar:
	jg = m.G1
	if jg == 2 {
		goto gw
	}
	cn = bw
	by = 16779594
	co = 678
	cp = 1
gx:
	jp = m.G1
	if jp == 2 {
		goto gy
	}
	cq = 0
gz:
	jw = m.G1
	dQ = 0
	if base.B2i32(jw == dQ)|base.B2i32(cq == dQ) != 0 {
		goto gA
	}
	cr = by
gB:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(cq == 1) != 0 {
		goto gC
	}
r:
	jK = m.G1
	if jK == 1 {
		d = bw
		e = k
		f = h
		g = 10
		goto a
	}
	goto as
gw:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 16
	jk = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(bx)))
	jm = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	cn = jl
	by = jm
	co = jn
	cp = jo
	goto gx
s:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = dT
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cn
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = cp
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 16
	goto r
gy:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	cq = jv
	goto gz
gA:
	m.StepsLeft = b - 1
	jx = Fn7933(m, by)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		dS = by
		dT = 0
		goto s
	}
	cr = jx
	goto gB
gC:
	m.StepsLeft = b - 1
	Fn8675(m, cn, cr, co, cp, 2)
	a = m.M
	b = m.StepsLeft
	dR = 1
	jA = m.G1
	if jA == dR {
		dS = cr
		dT = dR
		goto s
	}
	goto r
at:
	jM = *(*int32)(unsafe.Add(a, _consts[25]))
	bA = jM
	goto au
av:
	dU = 0
	jO = m.G1
	if jO == 2 {
		goto gD
	}
	bC = bA
	A = 16843561
	cs = 679
	ct = dU
gE:
	jX = m.G1
	if jX == 2 {
		goto gF
	}
	bD = dU
gG:
	j4 = m.G1
	dV = 0
	if base.B2i32(j4 == dV)|base.B2i32(bD == dV) != 0 {
		goto gH
	}
	bE = bC
gI:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(bD == 1) != 0 {
		goto gJ
	}
	cu = A
gK:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(bD == 2) != 0 {
		goto gL
	}
t:
	kl = m.G1
	if kl == 1 {
		d = bA
		e = k
		f = h
		g = 11
		goto a
	}
	goto aw
gD:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 16
	jS = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(bB)))
	jU = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = jT
	A = jU
	cs = jV
	ct = jW
	goto gE
d:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = cx
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cv
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = ct
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 16
	goto t
gF:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	bD = j3
	goto gG
gH:
	dW = 0
	m.StepsLeft = b - 1
	j5 = Fn3426(m, bC, dW, 10)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		cv = bC
		cw = A
		cx = dW
		goto d
	}
	bE = j5
	goto gI
gJ:
	m.StepsLeft = b - 1
	j8 = Fn7933(m, A)
	a = m.M
	b = m.StepsLeft
	dX = 1
	j9 = m.G1
	if j9 == dX {
		cv = bE
		cw = A
		cx = dX
		goto d
	}
	cu = j8
	goto gK
gL:
	dY = 1
	m.StepsLeft = b - 1
	Fn8675(m, bE, cu, cs, ct, dY)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == dY {
		cv = bE
		cw = cu
		cx = 2
		goto d
	}
	goto t
ax:
	kn = *(*int32)(unsafe.Add(a, _consts[25]))
	B = kn
	goto ay
az:
	m.StepsLeft = b - 1
	kp = Fn7932(m, 16795630, 5)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		d = B
		e = k
		f = h
		g = 12
		goto a
	}
	C = kp
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3461(m, B, C, 680, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = B
		e = C
		f = h
		g = 13
		goto a
	}
	goto aC
aD:
	ku = *(*int32)(unsafe.Add(a, _consts[25]))
	D = ku
	goto aE
aF:
	m.StepsLeft = b - 1
	kw = Fn7932(m, 16868588, 9)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		d = D
		e = C
		f = h
		g = 14
		goto a
	}
	E = kw
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3461(m, D, E, 681, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		d = D
		e = E
		f = h
		g = 15
		goto a
	}
	goto aI
aJ:
	kB = *(*int32)(unsafe.Add(a, _consts[25]))
	F = kB
	goto aK
aL:
	m.StepsLeft = b - 1
	kD = Fn7932(m, 16860506, 6)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		d = F
		e = E
		f = h
		g = 16
		goto a
	}
	G = kD
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3461(m, F, G, 682, 0)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		d = F
		e = G
		f = h
		g = 17
		goto a
	}
	goto aO
aP:
	kI = *(*int32)(unsafe.Add(a, _consts[25]))
	H = kI
	goto aQ
aR:
	m.StepsLeft = b - 1
	kK = Fn7932(m, 16941290, 7)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		d = H
		e = G
		f = h
		g = 18
		goto a
	}
	I = kK
	goto aS
aT:
	dZ = 1
	m.StepsLeft = b - 1
	Fn3461(m, H, I, 683, dZ)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == dZ {
		d = H
		e = I
		f = h
		g = 19
		goto a
	}
	goto aU
aV:
	kP = *(*int32)(unsafe.Add(a, _consts[25]))
	J = kP
	goto aW
aX:
	m.StepsLeft = b - 1
	kR = Fn7932(m, 16799450, 6)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		d = J
		e = I
		f = h
		g = 20
		goto a
	}
	K = kR
	goto aY
aZ:
	d0 = 1
	m.StepsLeft = b - 1
	Fn3461(m, J, K, 684, d0)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == d0 {
		d = J
		e = K
		f = h
		g = 21
		goto a
	}
	goto a0
a1:
	kW = *(*int32)(unsafe.Add(a, _consts[25]))
	L = kW
	goto a2
a3:
	m.StepsLeft = b - 1
	kY = Fn7932(m, 16941652, 2)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		d = L
		e = K
		f = h
		g = 22
		goto a
	}
	N = kY
	goto a4
a5:
	d1 = 1
	m.StepsLeft = b - 1
	Fn3461(m, L, N, 684, d1)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == d1 {
		d = L
		e = N
		f = h
		g = 23
		goto a
	}
	goto a6
a7:
	k3 = *(*int32)(unsafe.Add(a, _consts[25]))
	O = k3
	goto a8
a9:
	m.StepsLeft = b - 1
	k5 = Fn7932(m, 16805505, 3)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		d = O
		e = N
		f = h
		g = 24
		goto a
	}
	P = k5
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3461(m, O, P, 685, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		d = O
		e = P
		f = h
		g = 25
		goto a
	}
	goto bc
bd:
	la = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = la
	goto be
bf:
	m.StepsLeft = b - 1
	lc = Fn7932(m, 16940975, 4)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		d = Q
		e = P
		f = h
		g = 26
		goto a
	}
	R = lc
	goto bg
bh:
	d2 = 1
	m.StepsLeft = b - 1
	Fn3461(m, Q, R, 686, d2)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == d2 {
		d = Q
		e = R
		f = h
		g = 27
		goto a
	}
	goto bi
bj:
	lh = *(*int32)(unsafe.Add(a, _consts[25]))
	S = lh
	goto bk
bl:
	m.StepsLeft = b - 1
	lj = Fn7932(m, 16805464, 7)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		d = S
		e = R
		f = h
		g = 28
		goto a
	}
	T = lj
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3461(m, S, T, 687, 0)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		d = S
		e = T
		f = h
		g = 29
		goto a
	}
	goto bo
bp:
	lo = *(*int32)(unsafe.Add(a, _consts[25]))
	U = lo
	goto bq
br:
	m.StepsLeft = b - 1
	lq = Fn7932(m, 16826251, 7)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		d = U
		e = T
		f = h
		g = 30
		goto a
	}
	V = lq
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3461(m, U, V, 685, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		d = U
		e = V
		f = h
		g = 31
		goto a
	}
	goto bu
bv:
	lv = *(*int32)(unsafe.Add(a, _consts[25]))
	W = lv
	goto bw
bx:
	m.StepsLeft = b - 1
	lx = Fn7932(m, 16941034, 8)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		d = W
		e = V
		f = h
		g = 32
		goto a
	}
	X = lx
	goto by
bz:
	d3 = 1
	m.StepsLeft = b - 1
	Fn3461(m, W, X, 686, d3)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == d3 {
		d = W
		e = X
		f = h
		g = 33
		goto a
	}
	goto bA
bB:
	lC = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = lC
	goto bC
bD:
	m.StepsLeft = b - 1
	lE = Fn7932(m, 16846844, 4)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		d = Y
		e = X
		f = h
		g = 34
		goto a
	}
	Z = lE
	goto bE
bF:
	d4 = 1
	m.StepsLeft = b - 1
	Fn3461(m, Y, Z, 688, d4)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == d4 {
		d = Y
		e = Z
		f = h
		g = 35
		goto a
	}
	goto bG
bH:
	lJ = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = lJ
	goto bI
bJ:
	m.StepsLeft = b - 1
	lL = Fn7932(m, 16833624, 4)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		d = aa
		e = Z
		f = h
		g = 36
		goto a
	}
	ab = lL
	goto bK
bL:
	d5 = 1
	m.StepsLeft = b - 1
	Fn3461(m, aa, ab, 689, d5)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == d5 {
		d = aa
		e = ab
		f = h
		g = 37
		goto a
	}
	goto bM
bN:
	lQ = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = lQ
	goto bO
bP:
	m.StepsLeft = b - 1
	lS = Fn7932(m, 16938282, 6)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		d = ac
		e = ab
		f = h
		g = 38
		goto a
	}
	ad = lS
	goto bQ
bR:
	d6 = 1
	m.StepsLeft = b - 1
	Fn3461(m, ac, ad, 690, d6)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == d6 {
		d = ac
		e = ad
		f = h
		g = 39
		goto a
	}
	goto bS
bT:
	lX = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = lX
	goto bU
bV:
	m.StepsLeft = b - 1
	lZ = Fn7932(m, 16854840, 5)
	a = m.M
	b = m.StepsLeft
	l0 = m.G1
	if l0 == 1 {
		d = ae
		e = ad
		f = h
		g = 40
		goto a
	}
	af = lZ
	goto bW
bX:
	d7 = 1
	m.StepsLeft = b - 1
	Fn3461(m, ae, af, 691, d7)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == d7 {
		d = ae
		e = af
		f = h
		g = 41
		goto a
	}
	goto bY
bZ:
	l4 = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = l4
	goto b0
b1:
	m.StepsLeft = b - 1
	l6 = Fn7932(m, 16849107, 9)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		d = ag
		e = af
		f = h
		g = 42
		goto a
	}
	ah = l6
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3461(m, ag, ah, 692, 3)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		d = ag
		e = ah
		f = h
		g = 43
		goto a
	}
	goto b4
b5:
	mb = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = mb
	goto b6
b7:
	m.StepsLeft = b - 1
	md = Fn7932(m, 16849663, 10)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		d = ai
		e = ah
		f = h
		g = 44
		goto a
	}
	aj = md
	goto b8
b9:
	d8 = 1
	m.StepsLeft = b - 1
	Fn3461(m, ai, aj, 693, d8)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == d8 {
		d = ai
		e = aj
		f = h
		g = 45
		goto a
	}
	goto ca
cb:
	mi = *(*int32)(unsafe.Add(a, _consts[25]))
	ak = mi
	goto cc
cd:
	m.StepsLeft = b - 1
	mk = Fn7932(m, 16849643, 10)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		d = ak
		e = aj
		f = h
		g = 46
		goto a
	}
	al = mk
	goto ce
cf:
	d9 = 1
	m.StepsLeft = b - 1
	Fn3461(m, ak, al, 694, d9)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == d9 {
		d = ak
		e = al
		f = h
		g = 47
		goto a
	}
	goto cg
ch:
	mp = *(*int32)(unsafe.Add(a, _consts[25]))
	am = mp
	goto ci
cj:
	m.StepsLeft = b - 1
	mr = Fn7932(m, 16937182, 6)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		d = am
		e = al
		f = h
		g = 48
		goto a
	}
	an = mr
	goto ck
cl:
	ea = 1
	m.StepsLeft = b - 1
	Fn3461(m, am, an, 695, ea)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == ea {
		d = am
		e = an
		f = h
		g = 49
		goto a
	}
	goto cm
cn:
	mw = *(*int32)(unsafe.Add(a, _consts[25]))
	ao = mw
	goto co
cp:
	m.StepsLeft = b - 1
	my = Fn7932(m, 16849674, 11)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		d = ao
		e = an
		f = h
		g = 50
		goto a
	}
	ap = my
	goto cq
cr:
	eb = 1
	m.StepsLeft = b - 1
	Fn3461(m, ao, ap, 696, eb)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == eb {
		d = ao
		e = ap
		f = h
		g = 51
		goto a
	}
	goto cs
ct:
	mD = *(*int32)(unsafe.Add(a, _consts[25]))
	aq = mD
	goto cu
cv:
	m.StepsLeft = b - 1
	mF = Fn7932(m, 16849117, 11)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		d = aq
		e = ap
		f = h
		g = 52
		goto a
	}
	ar = mF
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn3461(m, aq, ar, 697, 3)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		d = aq
		e = ar
		f = h
		g = 53
		goto a
	}
	goto cy
cz:
	mK = *(*int32)(unsafe.Add(a, _consts[25]))
	as = mK
	goto cA
cB:
	m.StepsLeft = b - 1
	mM = Fn7932(m, 16857550, 5)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		d = as
		e = ar
		f = h
		g = 54
		goto a
	}
	at = mM
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn3461(m, as, at, 698, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		d = as
		e = at
		f = h
		g = 55
		goto a
	}
	goto cE
cF:
	mR = *(*int32)(unsafe.Add(a, _consts[25]))
	au = mR
	goto cG
cH:
	m.StepsLeft = b - 1
	mT = Fn7932(m, 16867706, 8)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		d = au
		e = at
		f = h
		g = 56
		goto a
	}
	av = mT
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3461(m, au, av, 699, 0)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		d = au
		e = av
		f = h
		g = 57
		goto a
	}
	goto cK
cL:
	mY = *(*int32)(unsafe.Add(a, _consts[25]))
	aw = mY
	goto cM
cN:
	m.StepsLeft = b - 1
	m0 = Fn7932(m, 16867715, 9)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		d = aw
		e = av
		f = h
		g = 58
		goto a
	}
	ax = m0
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn3461(m, aw, ax, 700, 0)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		d = aw
		e = ax
		f = h
		g = 59
		goto a
	}
	goto cQ
cR:
	m5 = *(*int32)(unsafe.Add(a, _consts[25]))
	ay = m5
	goto cS
cT:
	m.StepsLeft = b - 1
	m7 = Fn7932(m, 16852659, 4)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		d = ay
		e = ax
		f = h
		g = 60
		goto a
	}
	az = m7
	goto cU
cV:
	ec = 1
	m.StepsLeft = b - 1
	Fn3461(m, ay, az, 701, ec)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == ec {
		d = ay
		e = az
		f = h
		g = 61
		goto a
	}
	goto cW
cX:
	nc = *(*int32)(unsafe.Add(a, _consts[25]))
	aA = nc
	goto cY
cZ:
	m.StepsLeft = b - 1
	ne = Fn7932(m, 16867725, 9)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		d = aA
		e = az
		f = h
		g = 62
		goto a
	}
	p = ne
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn3461(m, aA, p, 702, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		d = aA
		e = p
		f = h
		g = 63
		goto a
	}
	goto c2
c3:
	nj = *(*int32)(unsafe.Add(a, _consts[25]))
	bG = nj
	goto c4
c5:
	ed = 0
	nl = m.G1
	if nl == 2 {
		goto gM
	}
	cy = bG
	bI = 16829005
	cz = 703
	cA = ed
gN:
	nu = m.G1
	if nu == 2 {
		goto gO
	}
	cB = ed
gP:
	nB = m.G1
	ee = 0
	if base.B2i32(nB == ee)|base.B2i32(cB == ee) != 0 {
		goto gQ
	}
	cC = bI
gR:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(cB == 1) != 0 {
		goto gS
	}
u:
	nP = m.G1
	if nP == 1 {
		d = bG
		e = p
		f = h
		g = 64
		goto a
	}
	goto c6
gM:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 16
	np = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(bH)))
	nr = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	cy = nq
	bI = nr
	cz = ns
	cA = nt
	goto gN
v:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = eh
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 4
	nL = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cy
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = cA
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 16
	goto u
gO:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	cB = nA
	goto gP
gQ:
	m.StepsLeft = b - 1
	nC = Fn7933(m, bI)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		eg = bI
		eh = 0
		goto v
	}
	cC = nC
	goto gR
gS:
	m.StepsLeft = b - 1
	Fn8675(m, cy, cC, cz, cA, 2)
	a = m.M
	b = m.StepsLeft
	ef = 1
	nF = m.G1
	if nF == ef {
		eg = cC
		eh = ef
		goto v
	}
	goto u
c7:
	nR = *(*int32)(unsafe.Add(a, _consts[25]))
	bK = nR
	goto c8
c9:
	ei = 0
	nT = m.G1
	if nT == 2 {
		goto gT
	}
	cD = bK
	bM = 16828985
	cE = 704
	cF = ei
gU:
	n2 = m.G1
	if n2 == 2 {
		goto gV
	}
	cG = ei
gW:
	n9 = m.G1
	ej = 0
	if base.B2i32(n9 == ej)|base.B2i32(cG == ej) != 0 {
		goto gX
	}
	cH = bM
gY:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(cG == 1) != 0 {
		goto gZ
	}
w:
	on = m.G1
	if on == 1 {
		d = bK
		e = p
		f = h
		g = 65
		goto a
	}
	goto da
gT:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 16
	nX = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(bL)))
	nZ = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	cD = nY
	bM = nZ
	cE = n0
	cF = n1
	goto gU
x:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = em
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = cD
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = cF
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 16
	goto w
gV:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	cG = n8
	goto gW
gX:
	m.StepsLeft = b - 1
	oa = Fn7933(m, bM)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		el = bM
		em = 0
		goto x
	}
	cH = oa
	goto gY
gZ:
	m.StepsLeft = b - 1
	Fn8675(m, cD, cH, cE, cF, 2)
	a = m.M
	b = m.StepsLeft
	ek = 1
	od = m.G1
	if od == ek {
		el = cH
		em = ek
		goto x
	}
	goto w
db:
	op = *(*int32)(unsafe.Add(a, _consts[25]))
	aB = op
	goto dc
dd:
	m.StepsLeft = b - 1
	or = Fn7932(m, 16846842, 6)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		d = aB
		e = p
		f = h
		g = 66
		goto a
	}
	aC = or
	goto de
df:
	m.StepsLeft = b - 1
	Fn3461(m, aB, aC, 705, 0)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		d = aB
		e = aC
		f = h
		g = 67
		goto a
	}
	goto dg
dh:
	ow = *(*int32)(unsafe.Add(a, _consts[25]))
	aD = ow
	goto di
dj:
	m.StepsLeft = b - 1
	oy = Fn7932(m, 16938586, 18)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		d = aD
		e = aC
		f = h
		g = 68
		goto a
	}
	aE = oy
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn3461(m, aD, aE, 706, 0)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		d = aD
		e = aE
		f = h
		g = 69
		goto a
	}
	goto dm
dn:
	oD = *(*int32)(unsafe.Add(a, _consts[25]))
	s = oD
	goto do
dp:
	cI = 0
	oF = m.G1
	if oF == 2 {
		goto g0
	}
	aF = 16937968
	en = cI
	eo = cI
g1:
	oN = m.G1
	if oN == 2 {
		goto g2
	}
	ep = cI
g3:
	oU = m.G1
	if oU == 0 {
		goto g4
	}
	cK = en
	cL = eo
g5:
	oX = m.G1
	eq = 0
	if base.B2i32(oX == eq)|base.B2i32(ep == eq) != 0 {
		goto g6
	}
	es = aF
g7:
	o0 = m.G1
	if o0 == 0 {
		goto g8
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	pa = m.G1
	if pa == 1 {
		d = s
		e = aE
		f = h
		g = 70
		goto a
	}
	t = et
	goto dq
g0:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 12
	oJ = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	oL = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	aF = oK
	en = oM
	eo = oL
	goto g1
g9:
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = er
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 4
	o6 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aF
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cK
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 12
	et = 0
	goto y
g2:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	ep = oT
	goto g3
g4:
	m.StepsLeft = b - 1
	oV = Fn9833(m, aF)
	a = m.M
	b = m.StepsLeft
	oW = *(*int32)(unsafe.Add(a, _consts[28]))
	cK = oV
	cL = oW
	goto g5
g6:
	er = 0
	m.StepsLeft = b - 1
	oY = Fn7931(m, aF, cK, cL, er)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		goto g9
	}
	es = oY
	goto g7
g8:
	et = es
	goto y
dr:
	cN = 0
	pc = m.G1
	if pc == 2 {
		goto ha
	}
	aG = 16938586
	eu = cN
	ev = cN
hb:
	pk = m.G1
	if pk == 2 {
		goto hc
	}
	ew = cN
hd:
	pr = m.G1
	if pr == 0 {
		goto he
	}
	cP = eu
	cQ = ev
hf:
	pu = m.G1
	ex = 0
	if base.B2i32(pu == ex)|base.B2i32(ew == ex) != 0 {
		goto hg
	}
	ez = aG
hh:
	px = m.G1
	if px == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pH = m.G1
	if pH == 1 {
		d = s
		e = t
		f = h
		g = 71
		goto a
	}
	i = eA
	goto ds
ha:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 12
	pg = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(pg)))
	ph = *(*int32)(unsafe.Add(a, uint32(cO)))
	pi = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	aG = ph
	eu = pj
	ev = pi
	goto hb
hj:
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = ey
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 4
	pD = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aG
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = cP
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 12
	eA = 0
	goto z
hc:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	ew = pq
	goto hd
he:
	m.StepsLeft = b - 1
	ps = Fn9833(m, aG)
	a = m.M
	b = m.StepsLeft
	pt = *(*int32)(unsafe.Add(a, _consts[28]))
	cP = ps
	cQ = pt
	goto hf
hg:
	ey = 0
	m.StepsLeft = b - 1
	pv = Fn7931(m, aG, cP, cQ, ey)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto hj
	}
	ez = pv
	goto hh
hi:
	eA = ez
	goto z
dt:
	pJ = m.G1
	if pJ == 2 {
		goto hk
	}
	cT = s
	cU = t
	cV = i
hl:
	pR = m.G1
	pS = m.G1
	if pS == 2 {
		goto hm
	}
	eB = 0
hn:
	if base.B2i32(pR == 0)|base.B2i32(eB == 0) != 0 {
		goto ho
	}
A:
	p9 = m.G1
	if p9 == 1 {
		d = s
		e = t
		f = i
		g = 72
		goto a
	}
	goto du
hk:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 12
	pN = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(cS)))
	pP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	cT = pO
	cU = pP
	cV = pQ
	goto hl
hp:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = eC
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cT
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = cV
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 12
	goto A
hm:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	eB = pY
	goto hn
ho:
	eC = 0
	m.StepsLeft = b - 1
	Fn8720(m, cT, cU, cV, eC)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		goto hp
	}
	goto A
dv:
	qb = *(*int32)(unsafe.Add(a, _consts[25]))
	aH = qb
	goto dw
dx:
	m.StepsLeft = b - 1
	qd = Fn7932(m, 16937438, 4)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		d = aH
		e = t
		f = i
		g = 73
		goto a
	}
	aI = qd
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3461(m, aH, aI, 707, 0)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		d = aH
		e = aI
		f = i
		g = 74
		goto a
	}
	goto dA
dB:
	qi = *(*int32)(unsafe.Add(a, _consts[25]))
	aJ = qi
	goto dC
dD:
	m.StepsLeft = b - 1
	qk = Fn7932(m, 16937189, 5)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		d = aJ
		e = aI
		f = i
		g = 75
		goto a
	}
	aK = qk
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn3461(m, aJ, aK, 708, 0)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		d = aJ
		e = aK
		f = i
		g = 76
		goto a
	}
	goto dG
dH:
	qp = *(*int32)(unsafe.Add(a, _consts[25]))
	aL = qp
	goto dI
dJ:
	m.StepsLeft = b - 1
	qr = Fn7932(m, 16939254, 8)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		d = aL
		e = aK
		f = i
		g = 77
		goto a
	}
	aM = qr
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn3461(m, aL, aM, 709, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		d = aL
		e = aM
		f = i
		g = 78
		goto a
	}
	goto dM
dN:
	qw = *(*int32)(unsafe.Add(a, _consts[25]))
	aN = qw
	goto dO
dP:
	m.StepsLeft = b - 1
	qy = Fn7932(m, 16902145, 7)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		d = aN
		e = aM
		f = i
		g = 79
		goto a
	}
	aO = qy
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn3461(m, aN, aO, 710, 0)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		d = aN
		e = aO
		f = i
		g = 80
		goto a
	}
	goto dS
dT:
	qD = *(*int32)(unsafe.Add(a, _consts[25]))
	aP = qD
	goto dU
dV:
	m.StepsLeft = b - 1
	qF = Fn7932(m, 16863997, 12)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		d = aP
		e = aO
		f = i
		g = 81
		goto a
	}
	aQ = qF
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn3461(m, aP, aQ, 711, 0)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		d = aP
		e = aQ
		f = i
		g = 82
		goto a
	}
	goto dY
dZ:
	qK = *(*int32)(unsafe.Add(a, _consts[25]))
	aR = qK
	goto d0
d1:
	m.StepsLeft = b - 1
	qM = Fn7932(m, 16912854, 2)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		d = aR
		e = aQ
		f = i
		g = 83
		goto a
	}
	aS = qM
	goto d2
d3:
	eD = 1
	m.StepsLeft = b - 1
	Fn3461(m, aR, aS, 712, eD)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == eD {
		d = aR
		e = aS
		f = i
		g = 84
		goto a
	}
	goto d4
d5:
	qR = *(*int32)(unsafe.Add(a, _consts[25]))
	aT = qR
	goto d6
d7:
	m.StepsLeft = b - 1
	qT = Fn7932(m, 16799524, 10)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		d = aT
		e = aS
		f = i
		g = 85
		goto a
	}
	aU = qT
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn3461(m, aT, aU, 713, -1)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		d = aT
		e = aU
		f = i
		g = 86
		goto a
	}
	goto ea
eb:
	qY = *(*int32)(unsafe.Add(a, _consts[25]))
	aV = qY
	goto ec
ed:
	m.StepsLeft = b - 1
	q0 = Fn7932(m, 16857775, 9)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		d = aV
		e = aU
		f = i
		g = 87
		goto a
	}
	aW = q0
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn3461(m, aV, aW, 714, 0)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		d = aV
		e = aW
		f = i
		g = 88
		goto a
	}
	goto eg
eh:
	q5 = *(*int32)(unsafe.Add(a, _consts[25]))
	aX = q5
	goto ei
ej:
	m.StepsLeft = b - 1
	q7 = Fn7932(m, 16857753, 10)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		d = aX
		e = aW
		f = i
		g = 89
		goto a
	}
	aY = q7
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3461(m, aX, aY, 715, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		d = aX
		e = aY
		f = i
		g = 90
		goto a
	}
	goto em
en:
	rc = *(*int32)(unsafe.Add(a, _consts[25]))
	aZ = rc
	goto eo
ep:
	m.StepsLeft = b - 1
	re = Fn7932(m, 16864419, 4)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		d = aZ
		e = aY
		f = i
		g = 91
		goto a
	}
	a0 = re
	goto eq
er:
	m.StepsLeft = b - 1
	Fn3461(m, aZ, a0, 716, 0)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		d = aZ
		e = a0
		f = i
		g = 92
		goto a
	}
	goto es
et:
	rj = *(*int32)(unsafe.Add(a, _consts[25]))
	a1 = rj
	goto eu
ev:
	m.StepsLeft = b - 1
	rl = Fn7932(m, 16808789, 8)
	a = m.M
	b = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		d = a1
		e = a0
		f = i
		g = 93
		goto a
	}
	a2 = rl
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn3461(m, a1, a2, 717, 0)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		d = a1
		e = a2
		f = i
		g = 94
		goto a
	}
	goto ey
ez:
	rq = *(*int32)(unsafe.Add(a, _consts[25]))
	a3 = rq
	goto eA
eB:
	m.StepsLeft = b - 1
	rs = Fn7932(m, 16799504, 9)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		d = a3
		e = a2
		f = i
		g = 95
		goto a
	}
	a4 = rs
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn3461(m, a3, a4, 718, -1)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		d = a3
		e = a4
		f = i
		g = 96
		goto a
	}
	goto eE
eF:
	rx = *(*int32)(unsafe.Add(a, _consts[25]))
	a5 = rx
	goto eG
eH:
	m.StepsLeft = b - 1
	rz = Fn7932(m, 16787291, 4)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		d = a5
		e = a4
		f = i
		g = 97
		goto a
	}
	a6 = rz
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn3461(m, a5, a6, 719, 0)
	a = m.M
	b = m.StepsLeft
	rC = m.G1
	if rC == 1 {
		d = a5
		e = a6
		f = i
		g = 98
		goto a
	}
	goto eK
eL:
	rE = *(*int32)(unsafe.Add(a, _consts[25]))
	a7 = rE
	goto eM
eN:
	m.StepsLeft = b - 1
	rG = Fn7932(m, 16863747, 9)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		d = a7
		e = a6
		f = i
		g = 99
		goto a
	}
	a8 = rG
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn3461(m, a7, a8, 720, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		d = a7
		e = a8
		f = i
		g = 100
		goto a
	}
	goto eQ
eR:
	rL = *(*int32)(unsafe.Add(a, _consts[25]))
	a9 = rL
	goto eS
eT:
	m.StepsLeft = b - 1
	rN = Fn7932(m, 16797385, 7)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		d = a9
		e = a8
		f = i
		g = 101
		goto a
	}
	ba = rN
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn3461(m, a9, ba, 721, 0)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		d = a9
		e = ba
		f = i
		g = 102
		goto a
	}
	goto eW
eX:
	rS = *(*int32)(unsafe.Add(a, _consts[25]))
	bb = rS
	goto eY
eZ:
	m.StepsLeft = b - 1
	rU = Fn7932(m, 16937659, 13)
	a = m.M
	b = m.StepsLeft
	rV = m.G1
	if rV == 1 {
		d = bb
		e = ba
		f = i
		g = 103
		goto a
	}
	bc = rU
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn3461(m, bb, bc, 722, 0)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		d = bb
		e = bc
		f = i
		g = 104
		goto a
	}
	goto e2
e3:
	rZ = *(*int32)(unsafe.Add(a, _consts[25]))
	bO = rZ
	goto e4
e5:
	m.StepsLeft = b - 1
	r1 = Fn7932(m, 16808783, 14)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		d = bO
		e = bc
		f = i
		g = 105
		goto a
	}
	cX = r1
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn3461(m, bO, cX, 723, 0)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		d = bO
		e = cX
		f = i
		g = 106
		goto a
	}
	goto e
	goto e
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, jk, jl, jm, jn, jo, J, jp, jq, jr, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, jB, jC, jD, Q, aC, cr, fJ, fK, fL, fM, cs, fN, ct int32
	var cu, cv, fO, cw, cx, jE, jF, jG, jH, jI, jJ, jK, cy, jL, jM, fP int32
	var d2, fQ, jN, fR, aj, bI, F, bJ, bK, aD, jO, fS, bL, jP, jQ, jR int32
	var jS, aN, jT, d3, jU, cz, d4, fT, d5, fU, fV, fW, jV, bM, bN, jW int32
	var fX, jX, cA, jY, bO, fY, jZ, fZ, j0, f0, j1, d6, d7, d8, d9, j2 int32
	var j3, j4, f1, f2, f3, f4, f5, f, g, i, ea, eb, c, f6, ec, d int32
	var j, ed, ee, ef, e, eg, h, j5, j6, cB, j7, f7, cC, f8, cD, aO int32
	var a4, a5, a6, aE, j8, j9, cE, ka, f9, kb, kc, cF, kd, ga, ke, bP int32
	var cG, bQ, kf, eh, kg, kh, cH, ki, ei, aF, kj, kk, kl, gb, bR, gc int32
	var gd, ge, gf, gg, ej, km, gh, gi, gj, kn, ko, k, cI, G, ek, E int32
	var ak, D, kp, gk, kq, el, kr, ks, kt, ku, cJ, gl, R, cK, ae, kv int32
	var kw, gm, cL, kx, em, ky, kz, kA, kB, kC, en, kD, kE, kF, cM, gn int32
	var Z, kG, kH, kI, kJ, kK, kL, kM, eo, kN, kO, ep, kP, kQ, eq, kR int32
	var kS, kT, gp, kU, kV, gq, gr, bS, gs, cN, kW, kX, cO, kY, gt, kZ int32
	var k0, k1, gu, k2, k3, gv, k4, cP, k5, gw, k6, cQ, k7, gx, bT, k8 int32
	var gy, gz, k9, la, lb, lc, ld, le, er, lf, lg, lh, es, li, cR, lj int32
	var et, cS, lk, gA, ll, lm, ln, lo, lp, gB, lq, lr, eu, gC, ls, lt int32
	var lu, lv, lw, lx, ly, ev, lz, gD, lA, cT, cU, lB, gE, lC, lD, lE int32
	var lF, gF, gG, lG, gH, lH, gI, lI, lJ, lK, lL, lM, lN, gJ, lO, lP int32
	var lQ, lR, lS, cV, lT, lU, gK, lV, gL, lW, lX, S, gM, lY, lZ, gN int32
	var gO, l3, a7, aG, a8, l4, l5, gP, cW, cX, cY, l6, l7, l8, cZ, c0 int32
	var ew, l9, ma, mb, mc, md, me, mf, mg, gQ, gR, mh, mi, mj, gS, gT int32
	var gU, gV, c1, ex, a9, ey, ez, mk, ml, gW, mm, gX, gY, mn, gZ, eA int32
	var g0, eB, g1, g2, eC, g3, g4, g5, mo, g6, U, af, al, V, W, X int32
	var mp, g7, mq, aP, ba, mr, ms, mt, mu, bU, mv, g8, mw, mx, my, bb int32
	var eD, bc, aQ, aR, bd, aS, mz, g9, mA, mB, mC, mD, mE, ha, mF, mG int32
	var eE, hb, mH, mI, mJ, mK, mL, mM, mN, eF, mO, hc, mP, c2, c3, mQ int32
	var hd, mR, mS, mT, mU, he, hf, mV, hg, mW, hh, mX, mY, mZ, m0, m1 int32
	var m2, hi, m3, m4, m5, m6, m7, m8, hj, eG, m9, eH, na, nb, nc, nd int32
	var ne, eI, nf, ng, nh, hk, hl, bV, ni, nj, nk, nl, nm, nn, no, c4 int32
	var np, hm, eJ, nq, eK, aH, nr, ns, nt, nu, nv, nw, hn, nx, ny, ho int32
	var nz, nA, c5, nB, hp, nC, nD, eL, nE, nF, nG, nH, c6, nI, nJ, c7 int32
	var nK, nL, hq, nM, eM, nN, nO, nP, nQ, nR, hr, hs, ht, nS, nT, eN int32
	var nU, nV, nW, eO, eP, nX, nY, nZ, n0, n1, n2, eQ, n3, n4, n5, n6 int32
	var n7, n8, c8, n9, oa, ob, c9, oc, hu, eR, hv, eS, eT, eU, eV, eW int32
	var od, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, oe, hG, bW, bX, hH int32
	var aT, ag, H, T, I, of, bY, og, hI, oh, eX, oi, aI, am, eY, oj int32
	var eZ, hJ, ok, hK, da, aa, ol, om, db, on, hL, hM, dc, e0, aU, oo int32
	var op, oq, hN, hO, or, hP, os, ot, dd, bZ, ou, ov, ow, de, ox, oy int32
	var df, hQ, e1, hR, hS, hT, dg, e2, be, oz, hU, oA, oB, oC, dh, di int32
	var dj, oD, hV, oE, oF, hW, oG, oH, hX, e3, hY, hZ, h0, h1, oI, oJ int32
	var b0, e4, l, an, ao, oK, e5, oL, dk, aV, oM, h2, oN, oO, dl, b1 int32
	var oP, h3, oQ, oR, dm, oS, h4, h5, h6, oT, oU, oV, aJ, oW, oX, e6 int32
	var dn, oY, h7, oZ, o0, do, dp, o1, h8, o2, o3, h9, e7, e8, o4, o5 int32
	var ia, ib, b2, ab, ac, b3, o6, ic, aW, dq, o7, o8, o9, dr, pa, id int32
	var pb, pc, ds, b4, pd, pe, pf, dt, pg, ph, ie, b5, ig, pi, ih, pj int32
	var ii, b6, du, pk, ij, ik, il, im, bf, bg, pl, b7, pm, pn, e9, dv int32
	var po, in, pp, pq, dw, dx, pr, ps, pt, aX, pu, fa, io, fb, fc, pv int32
	var pw, b8, ip, px, py, pz, b9, dy, bh, pA, pB, pC, ca, pD, iq, pE int32
	var L, bi, ap, aq, ar, as, pF, pG, cb, cc, cd, ce, cf, cg, pH, pI int32
	var dz, ir, dA, dB, dC, dD, dE, dF, pJ, pK, pL, is, ch, aY, dG, ci int32
	var cj, ck, pM, it, iu, aK, at, au, av, aw, ax, ay, az, pN, pO, iv int32
	var iw, fd, fe, bj, bk, ff, bl, pP, pQ, pR, pS, pT, pU, cl, pV, pW int32
	var pX, ix, pY, dH, pZ, dI, iy, fg, dJ, iz, p0, p1, fh, dK, dL, cm int32
	var dM, p2, fi, p3, p4, p5, p6, p7, fj, p8, p9, qa, aA, iA, iB, qb int32
	var qc, qd, qe, qf, qg, qh, dN, qi, qj, qk, dO, bm, ql, iC, iD, iE int32
	var iF, fk, fl, qm, iG, qn, qo, fm, qp, bn, fn, aL, qq, qr, dP, qs int32
	var qt, iH, qu, dQ, iI, iJ, qv, qw, iK, qx, fo, qy, fp, qz, qA, qB int32
	var iL, iM, qC, fq, fr, fs, ft, qD, qE, qF, qG, qH, qI, fu, qJ, qK int32
	var qL, cn, qM, dR, qN, iN, fv, iO, fw, fx, fy, fz, fA, fB, fC, fD int32
	var qO, iP, iQ, iR, iS, bo, bp, bq, dS, Y, ah, iT, dT, br, bs, dU int32
	var bt, bu, ad, bv, bw, qP, dV, qQ, dW, iU, iV, qR, aZ, fE, bx, qS int32
	var qT, qU, qV, iW, fF, qW, qX, dX, dY, dZ, qY, qZ, d0, iX, iY, q0 int32
	var a0, d1, co, cp, q1, q2, q3, fG, q4, q5, iZ, a1, a2, aM, by, bz int32
	var a3, bA, bB, aB, bC, bD, bE, bF, ai, bG, bH, q6, q7, q8, i0, i1 int32
	var cq, q9, i2, ra, rb, fH, fI, rc, rd, re, i3, N, O, rf, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, rg, rh int32
	var ri, rj, rk, rl, K, rm, rn, ro int32
	var i4, i5, rp, i6, rq, rr, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj int64
	_, _, _, _, _, _, _ = kZ, nt, nv, nx, nF, nO, nQ
	P = 0
	jk = m.G1
	if jk == 2 {
		goto L
	}
	Q = l0
	aC = l1
	cr = l2
	fJ = P
	fK = P
	fL = P
	fM = P
	cs = P
	fN = P
	ct = P
	cu = P
	cv = P
	fO = P
	cw = P
	cx = P
M:
	jE = m.G1
	if jE == 2 {
		goto N
	}
	cy = P
O:
	jL = m.G1
	if jL == 0 {
		goto P
	}
	aj = fJ
	bI = fK
	F = fL
	bJ = fM
	bK = fN
	aD = fO
Q:
	jO = m.G1
	if jO == 0 {
		goto R
	}
	f1 = aj
	f2 = bI
	f3 = bJ
	f4 = cs
	f5 = cx
S:
	f = Q
	g = aC
	i = cr
	ea = f1
	eb = f2
	c = F
	f6 = f3
	ec = f4
	d = bK
	j = cy
	ed = ct
	ee = cu
	ef = cv
	e = aD
	eg = cw
	h = f5
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = m.G1
	if j5 == 0 {
		goto U
	}
	cB = f6
V:
	j7 = m.G1
	if cB != 0 {
		goto W
	}
	f7 = 1
X:
	if f7 != 0 {
		goto Y
	}
	bW = ea
	bX = eb
	hH = cB
	aT = ec
	ag = ed
	H = ee
	T = ef
	I = eg
Z:
	of = m.G1
	if of != 0 {
		goto aa
	}
	bY = base.B2i32(g == 0)
ab:
	og = m.G1
	if og == 0 {
		goto ac
	}
	aI = bW
	am = bX
	eY = bY
ad:
	oj = m.G1
	if oj == 0 {
		goto ae
	}
	da = eY
	aa = aT
af:
	ol = m.G1
	if ol == 0 {
		goto ag
	}
	db = da
ah:
	on = m.G1
	if on == 0 {
		goto ai
	}
	dc = aI
	e0 = db
	aU = ag
aj:
	oo = m.G1
	if oo == 0 {
		goto ak
	}
	dd = dc
	bZ = e0
al:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(j == 10) != 0 {
		goto am
	}
	de = dd
an:
	ox = m.G1
	if ox == 0 {
		goto ao
	}
	hR = de
	hS = bZ
	hT = aa
ap:
	dg = hR
	e2 = hS
	be = hT
s:
	oz = m.G1
	if oz == 0 {
		goto aq
	}
	dh = e2
	di = aU
	dj = T
ar:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(j == 11) != 0 {
		goto as
	}
	hW = dh
at:
	oG = m.G1
	if oG == 0 {
		goto au
	}
	hX = be
av:
	e3 = dg
	hY = hW
	hZ = hX
	h0 = di
	h1 = dj
aw:
	oI = m.G1
	if oI == 0 {
		goto ax
	}
ay:
	b0 = e3
	e4 = hY
	l = hZ
	an = h0
	ao = h1
t:
	oK = m.G1
	if oK == 0 {
		goto az
	}
	dk = am
	aV = e4
aA:
	oM = m.G1
	if oM == 0 {
		goto aB
	}
	dl = b0
	b1 = dk
aC:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(j == 12) != 0 {
		goto aD
	}
	dm = dl
aE:
	oS = m.G1
	if dm != 0 {
		goto aF
	}
	h4 = 1
aG:
	if h4 == 0 {
		L = dm
		bi = b1
		ap = aV
		aq = l
		ar = an
		as = ao
		goto e
	}
	h5 = dm
	h6 = b1
aH:
	oT = m.G1
	if oT == 0 {
		goto aI
	}
	e6 = h5
	dn = h6
aJ:
	oY = m.G1
	if oY == 0 {
		goto aK
	}
	do = e6
	dp = dn
aL:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(j == 13) != 0 {
		goto aM
	}
	h9 = dp
aN:
	e7 = do
	e8 = h9
aO:
	o4 = m.G1
	if o4 == 0 {
		goto aP
	}
	ia = e7
	ib = e8
	b2 = aV
	ab = l
	ac = an
	b3 = ao
aQ:
	o6 = m.G1
	if o6 == 0 {
		goto aR
	}
	aW = ia
	dq = ib
aS:
	o7 = m.G1
	if o7 == 0 {
		goto aT
	}
	dr = dq
aU:
	pa = m.G1
	if pa == 0 {
		goto aV
	}
	ds = aW
	b4 = dr
aW:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(j == 14) != 0 {
		goto aX
	}
	dt = ds
aY:
	pg = m.G1
	if pg == 0 {
		goto aZ
	}
	ie = dt
a0:
	b5 = ie
	ig = b4
a1:
	pi = m.G1
	if pi == 0 {
		goto a2
	}
	ii = ig
a3:
	b6 = b5
	du = ii
k:
	pk = m.G1
	if pk == 0 {
		goto a4
	}
	ik = du
a5:
	il = b6
	im = ik
	bf = b2
	bg = b3
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = m.G1
	if pl == 0 {
		goto a7
	}
	e9 = il
	dv = im
a8:
	po = m.G1
	if po == 0 {
		goto a9
	}
	dw = e9
	dx = dv
ba:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(j == 15) != 0 {
		goto bb
	}
	aX = dw
bc:
	pu = m.G1
	if pu == 0 {
		goto bd
	}
	io = dx
be:
	fb = aX
	fc = io
bf:
	pv = m.G1
	if pv == 0 {
		goto bg
	}
	b8 = fb
	ip = fc
bh:
	px = m.G1
	if px == 0 {
		goto bi
	}
	b9 = ip
	dy = bf
	bh = bg
bj:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(j == 16) != 0 {
		goto bk
	}
	ca = dy
bl:
	pD = m.G1
	if ca != 0 {
		goto bm
	}
	iq = 1
bn:
	if iq == 0 {
		il = b8
		im = b9
		bf = ca
		bg = bh
		goto a6
	}
	pE = m.G1
	if pE == 0 {
		aK = b8
		at = b9
		au = ca
		av = ab
		aw = ac
		ax = H
		ay = bh
		az = I
		goto d
	}
	L = b8
	bi = b9
	ap = ca
	aq = ab
	ar = ac
	as = bh
e:
	pF = m.G1
	if pF == 0 {
		goto bo
	}
	cb = L
	cc = bi
	cd = ap
	ce = aq
	cf = ar
	cg = as
i:
	pH = m.G1
	if pH == 0 {
		goto bp
	}
	ir = cb
bq:
	dA = ir
	dB = cc
	dC = cd
	dD = ce
	dE = cf
	dF = cg
u:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(j == 17) != 0 {
		goto br
	}
	is = dB
bs:
	ch = dA
	aY = is
	dG = dC
	ci = dD
	cj = dE
	ck = dF
l:
	pM = m.G1
	if pM == 0 {
		goto bt
	}
	iu = dG
bu:
	aK = ch
	at = aY
	au = iu
	av = ci
	aw = cj
	ax = H
	ay = ck
	az = I
d:
	pN = m.G1
	if pN == 0 {
		goto bv
	}
	iv = aK
	iw = at
	fd = au
	fe = av
	bj = aw
	bk = ax
	ff = ay
	bl = az
bw:
	pP = m.G1
	if pP == 0 {
		goto bx
	}
	fh = iv
	dK = iw
	dL = fd
	cm = fe
	dM = ff
by:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(j == 18) != 0 {
		goto bz
	}
	dR = dK
bA:
	qN = m.G1
	if qN == 0 {
		goto bB
	}
	fw = fh
	fx = dR
	fy = dL
	fz = cm
	fA = bj
	fB = bk
	fC = dM
	fD = bl
v:
	qO = m.G1
	if qO == 0 {
		goto bC
	}
	iR = fw
	iS = fx
bD:
	bo = f
	bp = g
	bq = i
	dS = iR
	Y = iS
	ah = c
	iT = fy
	dT = fz
	br = d
	bs = j
	dU = fA
	bt = fB
	bu = fC
	ad = e
	bv = fD
	bw = h
bE:
	qP = m.G1
	if qP != 0 {
		goto bF
	}
	dV = dS & 255
bG:
	qQ = m.G1
	if qQ == 0 {
		goto bH
	}
	aZ = dS
	fE = dV
	bx = dT
bI:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(bs == 19) != 0 {
		goto bJ
	}
bK:
	qU = m.G1
	if qU == 0 {
		goto bL
	}
	fF = fE
bM:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(bs == 20) != 0 {
		goto bN
	}
bO:
	dX = aZ
	dY = fF
	dZ = bx
m:
	qY = m.G1
	if qY == 0 {
		goto bP
	}
	a0 = dX
	d1 = dY
	co = dZ
	cp = dU
bQ:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(bs == 21) != 0 {
		goto bR
	}
	fG = d1
bS:
	q4 = m.G1
	if q4 == 0 {
		goto bT
	}
	a1 = bo
	a2 = bp
	aM = bq
	by = a0
	bz = Y
	a3 = ah
	bA = fG
	bB = co
	aB = br
	bC = bs
	bD = cp
	bE = bt
	bF = bu
	ai = ad
	bG = bv
	bH = bw
f:
	q6 = m.G1
	if q6 == 0 {
		goto bU
	}
	fH = bz
	fI = a3
bV:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(bC == 22) != 0 {
		goto bW
	}
	i3 = fH
bX:
	N = i3
	O = ai
b:
	rf = m.G1
	if rf == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 60
	jo = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(J)))
	jq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	js = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(J)+24))
	jv = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jw = *(*int32)(unsafe.Add(a, uint32(J)+32))
	jx = *(*int32)(unsafe.Add(a, uint32(J)+36))
	jy = *(*int32)(unsafe.Add(a, uint32(J)+40))
	jz = *(*int32)(unsafe.Add(a, uint32(J)+44))
	jA = *(*int32)(unsafe.Add(a, uint32(J)+48))
	jB = *(*int32)(unsafe.Add(a, uint32(J)+52))
	jC = *(*int32)(unsafe.Add(a, uint32(J)+56))
	jD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Q = jp
	aC = jD
	cr = jq
	fJ = jr
	fK = js
	fL = jt
	fM = ju
	cs = jv
	fN = jw
	ct = jx
	cu = jy
	cv = jz
	fO = jA
	cw = jB
	cx = jC
	goto M
a:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = C
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = B
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 60
	m.StepsLeft = b
	return 0
N:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	cy = jK
	goto O
P:
	jM = m.G0
	fP = jM - 16
	m.G0 = fP
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = fQ
	jN = *(*int32)(unsafe.Add(a, uint32(d2)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	aj = fR
	bI = fQ
	F = d2
	bJ = base.B2i32(fR == 2)
	bK = jN
	aD = fP
	goto Q
R:
	if bJ != 0 {
		a1 = Q
		a2 = aC
		aM = cr
		by = aj
		bz = bI
		a3 = F
		bA = bJ
		bB = cs
		aB = bK
		bC = cy
		bD = ct
		bE = cu
		bF = cv
		ai = aD
		bG = cw
		bH = cx
		goto f
	}
	if aC == 0 {
		goto bZ
	}
	bL = bJ
b0:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+35)))
	if jP&2 == 0 {
		goto w
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+14)))
	if jQ != 0 {
		goto w
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	jS = jR & 65534
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(jS)
w:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if aC == 0 {
		goto x
	}
	if aN&1 == 0 {
		goto x
	}
	N = 8
	O = aD
	goto b
bZ:
	fS = base.B2i32(aj == 1)
	if aj == 1 {
		a1 = Q
		a2 = aC
		aM = cr
		by = aj
		bz = bI
		a3 = F
		bA = fS
		bB = cs
		aB = bK
		bC = cy
		bD = ct
		bE = cu
		bF = cv
		ai = aD
		bG = cw
		bH = cx
		goto f
	}
	bL = fS
	goto b0
x:
	if aC != 0 {
		goto b1
	}
	if aN&128 == 0 {
		bM = aj
		bN = bL
		goto g
	}
y:
	jU = *(*int32)(unsafe.Add(a, uint32(F)+80))
	fU = aj
	fV = jU
	fW = bL
b2:
	jV = *(*int32)(unsafe.Add(a, uint32(fV)))
	if jV == 0 {
		bM = fU
		bN = fW
		goto g
	}
	N = 262
	O = aD
	goto b
g:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if jW == 0 {
		d8 = bM
		d9 = bN
		goto z
	}
	fX = 262
	if aN&64 != 0 {
		goto b3
	}
b4:
	cA = *(*int32)(unsafe.Add(a, uint32(F)+76))
	jY = base.B2i32(cA == 0)
	if cA == 0 {
		d8 = cA
		d9 = jY
		goto z
	}
	bO = cA
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bO)))
	jZ = base.B2i32(fY == Q)
	if fY == Q {
		d6 = jZ
		goto A
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	j0 = base.B2i32(fZ != 1)
	if fZ != 1 {
		d6 = j0
		goto A
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	j1 = base.B2i32(f0 != 1)
	if f0 != 1 {
		N = fX
		O = aD
		goto b
	}
	d6 = j1
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if d7 != 0 {
		bO = d7
		goto b5
	}
	d8 = d7
	d9 = d6
z:
	j2 = aN & 65519
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(j2)
	j3 = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if j3 == 0 {
		goto b6
	}
b7:
	f1 = d8
	f2 = 0
	f3 = d9
	f4 = aN
	f5 = F + 36
	goto S
b8:
	cz = d3
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	fT = base.B2i32(d4 != Q)
	if d4 != Q {
		fU = cz
		fV = d4
		fW = fT
		goto b2
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	if d5 != 0 {
		cz = d5
		goto b9
	}
	bM = d5
	bN = fT
	goto g
b1:
	if aN&128 != 0 {
		goto y
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	if jT == 2 {
		goto y
	}
	if aC < 2 {
		bM = aj
		bN = bL
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+76))
	if d3 != 0 {
		goto b8
	}
	bM = d3
	bN = bL
	goto g
b3:
	jX = *(*int32)(unsafe.Add(a, uint32(F)+80))
	if jX != Q {
		N = fX
		O = aD
		goto b
	}
	goto b4
b6:
	j4 = aN | 16
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(j4)
	goto b7
U:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = j6
	goto V
W:
	f7 = j7
	goto X
Y:
	cC = ea
	f8 = eb
	cD = cB
	aO = ec
	a4 = ed
	a5 = ee
	a6 = ef
	aE = eg
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = m.G1
	if j8 == 0 {
		goto cb
	}
	cE = f8
cc:
	ka = m.G1
	f9 = 0
	if base.B2i32(ka == f9)|base.B2i32(j == f9) != 0 {
		goto cd
	}
	cF = cE
ce:
	kd = m.G1
	if kd == 0 {
		goto cf
	}
	bP = cC
	cG = cF
	bQ = cD
cg:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(j == 1) != 0 {
		goto ch
	}
	cH = cG
ci:
	ki = m.G1
	if ki == 0 {
		goto cj
	}
	k = bP
	cI = cH
	G = bQ
	ek = aO
	E = a4
	ak = a5
	D = a6
ck:
	kp = m.G1
	if kp == 0 {
		goto cl
	}
	R = cI
	cK = ek
	ae = aE
cm:
	kv = m.G1
	if kv == 0 {
		goto cn
	}
	cL = cK
co:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(j == 2) != 0 {
		goto cp
	}
	cR = cL
cq:
	lj = m.G1
	if lj == 0 {
		goto cr
	}
	cS = cR
cs:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(j == 3) != 0 {
		goto ct
	}
cu:
	lS = m.G1
	if lS == 0 {
		eR = k
		hv = R
		eS = G
		eT = cS
		eU = ak
		eV = D
		eW = ae
		goto cv
	}
	cV = cS
n:
	lT = m.G1
	if lT == 0 {
		goto cw
	}
	a7 = cV
	aG = ak
	a8 = ae
cx:
	l4 = m.G1
	if l4 == 0 {
		goto cy
	}
	cW = R
	cX = G
	cY = D
cz:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(j == 4) != 0 {
		goto cA
	}
cB:
	l8 = m.G1
	if l8 == 0 {
		U = cW
		af = cX
		al = a7
		V = aG
		W = cY
		X = a8
		goto c
	}
	cZ = cW
	c0 = cX
	ew = cY
B:
	l9 = m.G1
	if l9 == 0 {
		goto cC
	}
	gT = cZ
	gU = ew
cD:
	gV = gT
	c1 = c0
	ex = a7
	a9 = aG
	ey = gU
	ez = a8
cE:
	mk = m.G1
	if mk == 0 {
		goto cF
	}
	g1 = gV
	g2 = c1
	eC = ex
	g3 = a9
	g4 = ey
	g5 = ez
cG:
	mo = m.G1
	if mo != 0 {
		goto cH
	}
	g6 = eC
cI:
	U = g6
	af = g2
	al = eC
	V = g3
	W = g4
	X = g5
c:
	mp = m.G1
	if mp == 0 {
		goto cJ
	}
	aP = k
	ba = al
cK:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(j == 5) != 0 {
		goto cL
	}
cM:
	mt = m.G1
	if mt == 0 {
		goto cN
	}
	bU = af
cO:
	mv = m.G1
	if bU != 0 {
		goto cP
	}
	g8 = 1
cQ:
	if g8 != 0 {
		goto cR
	}
cS:
	my = m.G1
	if my == 0 {
		goto cT
	}
	bb = aP
	eD = U
	bc = bU
	aQ = ba
	aR = V
	bd = W
	aS = X
cU:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(j == 7) != 0 {
		goto cV
	}
cW:
	m7 = m.G1
	if m7 == 0 {
		goto cX
	}
	eG = eD
cY:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(j == 8) != 0 {
		goto cZ
	}
c0:
	n7 = m.G1
	if n7 == 0 {
		goto c1
	}
	c8 = eG
c2:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(j == 9) != 0 {
		goto c3
	}
	c9 = c8
c4:
	oc = m.G1
	if c9 != 0 {
		goto c5
	}
	hu = 1
c6:
	if hu == 0 {
		aK = bb
		at = c9
		au = bc
		av = aQ
		aw = E
		ax = aR
		ay = bd
		az = aS
		goto d
	}
	eR = bb
	hv = c9
	eS = bc
	eT = aQ
	eU = aR
	eV = bd
	eW = aS
cv:
	od = m.G1
	if od == 0 {
		goto c7
	}
	hy = hv
c8:
	hz = eR
	hA = hy
	hB = eS
	hC = eT
	hD = eU
	hE = eV
	hF = eW
c9:
	oe = m.G1
	if oe != 0 {
		goto da
	}
	hG = 0
db:
	bW = hz
	bX = hG
	hH = hB
	aT = hC
	ag = E
	H = hD
	T = hE
	I = hF
	goto Z
cb:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = j9
	goto cc
cd:
	m.StepsLeft = b - 1
	kb = Fn1955(m, cE)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		n = f
		o = g
		p = i
		q = cC
		r = cE
		s = c
		t = cD
		u = aO
		v = d
		w = a4
		x = a5
		y = a6
		z = e
		A = aE
		B = h
		C = 0
		goto a
	}
	cF = kb
	goto ce
cf:
	if cF != 0 {
		aK = cC
		at = cF
		au = cD
		av = aO
		aw = a4
		ax = a5
		ay = a6
		az = aE
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	ke = *(*int32)(unsafe.Add(a, uint32(ga)+220))
	bP = ga
	cG = e + 12
	bQ = ke
	goto cg
ch:
	eh = 1
	m.StepsLeft = b - 1
	kg = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bP, eh, cG, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == eh {
		n = f
		o = g
		p = i
		q = bP
		r = cG
		s = c
		t = bQ
		u = aO
		v = d
		w = a4
		x = a5
		y = a6
		z = e
		A = aE
		B = h
		C = eh
		goto a
	}
	cH = kg
	goto ci
cj:
	if cH != 0 {
		aK = bP
		at = cH
		au = bQ
		av = aO
		aw = a4
		ax = a5
		ay = a6
		az = aE
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if kj == 1 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+72)) = ei
	*(*int32)(unsafe.Add(a, uint32(aF)+52)) = c
	kl = 100
	*(*uint8)(unsafe.Add(a, uint32(aF)+9)) = uint8(kl)
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 1
	gb = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = gb
	bR = gb
dd:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	gf = 16711935
	gg = base.I32_rotr(ge&gf, int32(8)) | base.I32_rotr(ge, int32(24))&gf
	if gg != 0 {
		goto de
	}
	gh = aO
df:
	gi = gd
	gj = gh
dg:
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+35)))
	k = bR
	cI = ko & 2
	G = gi
	ek = gj
	E = aF
	ak = gc
	D = gd
	goto ck
dc:
	kk = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	bR = kk
	goto dd
de:
	ej = *(*int32)(unsafe.Add(a, uint32(bR)+92))
	km = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if ej == km {
		gi = gg
		gj = ej
		goto dg
	}
	gh = ej
	goto df
cl:
	if G != 0 {
		goto dh
	}
	gk = 1
di:
	if gk != 0 {
		goto dj
	}
	el = 26
	i4 = *(*int64)(unsafe.Add(a, uint32(k)))
	i5 = *(*int64)(unsafe.Add(a, uint32(k+8)))
	kr = base.B2i32(i4^7358993341780611411|(i5^14390908035101295) != 0)
	if i4^7358993341780611411|(i5^14390908035101295) != 0 {
		U = el
		af = G
		al = kr
		V = ak
		W = D
		X = aE
		goto c
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if 3 <= uint32(ks) {
		goto dk
	}
dl:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	gl = base.B2i32(2 < uint32(cJ))
	if 2 < uint32(cJ) {
		U = el
		af = G
		al = cJ
		V = ak
		W = D
		X = gl
		goto c
	}
	R = el
	cK = base.B2i32(cJ != 2)
	ae = gl
	goto cm
dh:
	gk = cI
	goto di
dj:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gV = cI
	c1 = 0
	ex = ek
	a9 = kq
	ey = D
	ez = aE
	goto cE
dk:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	ku = kt | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ku)
	goto dl
cn:
	if cK != 0 {
		cV = cK
		goto n
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	gm = kw & 32
	if gm != 0 {
		cV = gm
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	cL = e + 12
	goto co
cp:
	em = 0
	ky = m.G1
	if ky == 2 {
		goto dm
	}
	cM = cL
	gn = em
	Z = ak
dn:
	kG = m.G1
	if kG == 2 {
		goto do
	}
	eo = em
dp:
	kN = m.G1
	if kN == 0 {
		goto dq
	}
	ep = gn
dr:
	kP = m.G1
	if kP == 0 {
		goto ds
	}
	bS = cM
	gs = em
	cN = ep
dt:
	kW = m.G1
	if kW == 0 {
		goto du
	}
	cO = cN
dv:
	kY = m.G1
	gt = 0
	if base.B2i32(kY == gt)|base.B2i32(eo == gt) != 0 {
		goto dw
	}
dx:
	k1 = m.G1
	if k1 == 0 {
		goto dy
	}
dz:
	gu = cO
dA:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(eo == 1) != 0 {
		goto dB
	}
	cP = bS
dC:
	k5 = m.G1
	if k5 == 0 {
		goto dD
	}
	cQ = cP
C:
	k7 = m.G1
	if k7 == 0 {
		goto dE
	}
	gx = cQ
dF:
	bT = gx
j:
	k8 = m.G1
	if k8 == 0 {
		es = bT
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	li = m.G1
	if li == 1 {
		n = f
		o = g
		p = i
		q = k
		r = R
		s = c
		t = G
		u = cL
		v = d
		w = E
		x = ak
		y = D
		z = e
		A = ae
		B = h
		C = 2
		goto a
	}
	cR = es
	goto cq
dm:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 12
	kC = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(en)))
	kE = *(*int32)(unsafe.Add(a, uint32(en)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(en)+8))
	cM = kE
	gn = kF
	Z = kD
	goto dn
D:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = gz
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(er))) = Z
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = gy
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 12
	es = 0
	goto o
do:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	eo = kM
	goto dp
dq:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	ep = kO
	goto dr
ds:
	if ep != 0 {
		cQ = cM
		goto C
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+232))
	if kQ != 0 {
		cQ = cM
		goto C
	}
	eq = 14
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+13)))
	if kR != 0 {
		bT = eq
		goto j
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if kS == 0 {
		goto dG
	}
dH:
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	bS = gq
	gs = base.B2i32(gr == 0)
	cN = gr
	goto dt
dG:
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	gp = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(gp)))
	if kU < 2 {
		bT = eq
		goto j
	}
	kV = *(*int32)(unsafe.Add(a, uint32(gp)+52))
	if kV == 0 {
		bT = eq
		goto j
	}
	goto dH
du:
	if gs != 0 {
		gu = cN
		goto dA
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cO = kX
	goto dv
dw:
	m.StepsLeft = b - 1
	kZ = m.T0[cO].(func(*base.Module, int32) int32)(m, bS)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		gy = cO
		gz = 0
		goto D
	}
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	goto dz
dB:
	m.StepsLeft = b - 1
	k3 = Fn1965(m, Z)
	a = m.M
	b = m.StepsLeft
	gv = 1
	k4 = m.G1
	if k4 == gv {
		gy = gu
		gz = gv
		goto D
	}
	cP = k3
	goto dC
dD:
	if cP != 0 {
		bT = cP
		goto j
	}
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+17)) = uint8(gw)
	k6 = 5
	*(*uint8)(unsafe.Add(a, uint32(Z)+5)) = uint8(k6)
	es = gw
	goto o
dE:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 1
	gx = 0
	goto dF
cr:
	if cR != 0 {
		g1 = R
		g2 = G
		eC = cR
		g3 = ak
		g4 = D
		g5 = ae
		goto cG
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if et != 0 {
		cV = et
		goto n
	}
	cS = et
	goto cs
ct:
	gA = 0
	ll = m.G1
	if ll == 2 {
		goto dI
	}
	eu = E
	gC = gA
dJ:
	ls = m.G1
	if ls == 2 {
		goto dK
	}
	ev = gA
dL:
	lz = m.G1
	if lz == 0 {
		goto dM
	}
	cT = eu
	cU = gC
dN:
	lB = m.G1
	gE = 0
	if base.B2i32(lB == gE)|base.B2i32(ev == gE) != 0 {
		goto dO
	}
dP:
	lD = m.G1
	lE = m.G1
	if lE != 0 {
		goto dQ
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cT)+228))
	rp = *(*int64)(unsafe.Add(a, uint32(lF)+16))
	gF = base.B2i32(rp != 0)
dR:
	if gF != 0 {
		goto dS
	}
	gG = 1
dT:
	if gG != 0 {
		goto dU
	}
E:
	lR = m.G1
	if lR == 1 {
		n = f
		o = g
		p = i
		q = k
		r = R
		s = c
		t = G
		u = cS
		v = d
		w = E
		x = ak
		y = D
		z = e
		A = ae
		B = h
		C = 3
		goto a
	}
	goto cu
dI:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 8
	lp = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(gB)))
	lr = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	eu = lq
	gC = lr
	goto dJ
F:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = gI
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cT
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = cU
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 8
	goto E
dK:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	ev = ly
	goto dL
dM:
	gD = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	lA = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	cT = lA
	cU = gD
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1712(m, cU)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		gI = 0
		goto F
	}
	goto dP
dQ:
	gF = cU
	goto dR
dS:
	gG = lD
	goto dT
dU:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(ev == 1) != 0 {
		goto dV
	}
dW:
	goto E
dV:
	m.StepsLeft = b - 1
	Fn1774(m, cT)
	a = m.M
	b = m.StepsLeft
	gH = 1
	lH = m.G1
	if lH == gH {
		gI = gH
		goto F
	}
	goto dW
cw:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(k+23))))
	gK = lU ^ 32
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+21)))
	gL = gK | (lV ^ 8256)
	if gL != 0 {
		U = R
		af = G
		al = gL
		V = gK
		W = D
		X = ae
		goto c
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	S = lW<<16 | lX<<8
	gM = S & (S - 1)
	if gM != 0 {
		U = R
		af = G
		al = S
		V = gM
		W = D
		X = ae
		goto c
	}
	lY = base.B2i32(65536 < uint32(S))
	if 65536 < uint32(S) {
		U = R
		af = G
		al = S
		V = lY
		W = D
		X = ae
		goto c
	}
	lZ = base.B2i32(uint32(S) < 257)
	if uint32(S) < 257 {
		U = R
		af = G
		al = S
		V = lZ
		W = D
		X = ae
		goto c
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	gO = S - gN
	l3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if l3 != S {
		bb = k
		eD = R
		bc = G
		aQ = S
		aR = gO
		bd = D
		aS = gN
		goto cU
	}
	a7 = S
	aG = gO
	a8 = base.B2i32(uint32(G) <= uint32(D))
	goto cx
cy:
	if a8 != 0 {
		cZ = R
		c0 = G
		ew = D
		goto B
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i6 = *(*int64)(unsafe.Add(a, uint32(l5)+32))
	gP = base.B2i32(i6&268435457 == 1)
	if i6&268435457 == 1 {
		cZ = R
		c0 = D
		ew = gP
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 77570
	*(*int32)(unsafe.Add(a, uint32(e))) = 16837980
	cW = 11
	cX = D
	cY = gP
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912702, e)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		n = f
		o = g
		p = i
		q = k
		r = cW
		s = c
		t = cX
		u = a7
		v = d
		w = E
		x = aG
		y = cY
		z = e
		A = a8
		B = h
		C = 4
		goto a
	}
	goto cB
cC:
	ma = base.B2i32(uint32(aG) < 480)
	if uint32(aG) < 480 {
		U = cZ
		af = c0
		al = a7
		V = aG
		W = ma
		X = a8
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a7
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	mc = mb | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(mc)
	md = int32(*(*uint8)(unsafe.Add(a, uint32(k)+55)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(k)+54)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+53)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(md|(me|(mf|mg)) != gQ))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+67)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+66)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+65)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	gS = base.B2i32(gR|(mh|(mi|mj)) != gQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(gS)
	gT = gS
	gU = gR
	goto cD
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ml = a9 - 35
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(ml)
	gW = 255
	mm = base.I32_div_u_s(a9<<5-384, gW)
	gX = 23
	gY = mm - gX
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(gY)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(gY)
	mn = base.I32_div_u_s(a9<<6-768, gW)
	gZ = mn - gX
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(gZ)
	eA = gZ & 65535
	g0 = 127
	if uint32(eA) < uint32(g0) {
		goto dX
	}
	eB = g0
dY:
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(eB)
	hz = eA
	hA = eB
	hB = c1
	hC = ex
	hD = a9
	hE = ey
	hF = ez
	goto c9
dX:
	eB = eA
	goto dY
cH:
	g6 = g1
	goto cI
cJ:
	g7 = *(*int32)(unsafe.Add(a, uint32(E)+72))
	mq = *(*int32)(unsafe.Add(a, uint32(g7)+20))
	aP = mq
	ba = g7
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn1712(m, ba)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		n = f
		o = g
		p = i
		q = aP
		r = U
		s = c
		t = af
		u = ba
		v = d
		w = E
		x = V
		y = W
		z = e
		A = X
		B = h
		C = 5
		goto a
	}
	goto cM
cN:
	mu = *(*int32)(unsafe.Add(a, uint32(aP)+228))
	rq = *(*int64)(unsafe.Add(a, uint32(mu)+16))
	bU = base.B2i32(rq != 0)
	goto cO
cP:
	g8 = mv
	goto cQ
cR:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(j == 6) != 0 {
		goto dZ
	}
d0:
	goto cS
dZ:
	m.StepsLeft = b - 1
	Fn1774(m, aP)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		n = f
		o = g
		p = i
		q = aP
		r = U
		s = c
		t = bU
		u = ba
		v = d
		w = E
		x = V
		y = W
		z = e
		A = X
		B = h
		C = 6
		goto a
	}
	goto d0
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aK = aP
	at = U
	au = bU
	av = ba
	aw = E
	ax = V
	ay = W
	az = X
	goto d
cV:
	g9 = 0
	mA = m.G1
	if mA == 2 {
		goto d1
	}
	eE = E
	hb = g9
d2:
	mH = m.G1
	if mH == 2 {
		goto d3
	}
	eF = g9
d4:
	mO = m.G1
	if mO == 0 {
		goto d5
	}
	c2 = eE
	c3 = hb
d6:
	mQ = m.G1
	hd = 0
	if base.B2i32(mQ == hd)|base.B2i32(eF == hd) != 0 {
		goto d7
	}
d8:
	mS = m.G1
	mT = m.G1
	if mT != 0 {
		goto d9
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c2)+228))
	rr = *(*int64)(unsafe.Add(a, uint32(mU)+16))
	he = base.B2i32(rr != 0)
ea:
	if he != 0 {
		goto eb
	}
	hf = 1
ec:
	if hf != 0 {
		goto ed
	}
G:
	m6 = m.G1
	if m6 == 1 {
		n = f
		o = g
		p = i
		q = bb
		r = eD
		s = c
		t = bc
		u = aQ
		v = d
		w = E
		x = aR
		y = bd
		z = e
		A = aS
		B = h
		C = 7
		goto a
	}
	goto cW
d1:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 8
	mE = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(ha)))
	mG = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	eE = mF
	hb = mG
	goto d2
H:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = hh
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = c2
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = c3
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 8
	goto G
d3:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	eF = mN
	goto d4
d5:
	hc = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	mP = *(*int32)(unsafe.Add(a, uint32(hc)+20))
	c2 = mP
	c3 = hc
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn1712(m, c3)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		hh = 0
		goto H
	}
	goto d8
d9:
	he = c3
	goto ea
eb:
	hf = mS
	goto ec
ed:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(eF == 1) != 0 {
		goto ee
	}
ef:
	goto G
ee:
	m.StepsLeft = b - 1
	Fn1774(m, c2)
	a = m.M
	b = m.StepsLeft
	hg = 1
	mW = m.G1
	if mW == hg {
		hh = hg
		goto H
	}
	goto ef
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aR
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	hj = m8 | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(hj)
	eG = hj
	goto cY
cZ:
	eH = 0
	na = m.G1
	if na == 2 {
		goto eg
	}
	hk = eH
	hl = eH
	bV = c
eh:
	ni = m.G1
	if ni == 2 {
		goto ei
	}
	c4 = eH
ej:
	np = m.G1
	if np == 0 {
		goto ek
	}
	eK = hk
	aH = hl
el:
	nr = m.G1
	if nr == 0 {
		goto em
	}
	c5 = eK
en:
	nB = m.G1
	hp = 0
	if base.B2i32(nB == hp)|base.B2i32(c4 == hp) != 0 {
		goto eo
	}
	eL = c5
ep:
	nE = m.G1
	if nE == 0 {
		goto eq
	}
	c6 = eL
er:
	nI = m.G1
	if nI == 0 {
		goto es
	}
	c7 = c6
et:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(c4 == 1) != 0 {
		goto eu
	}
	eM = c7
ev:
	nN = m.G1
	if nN == 0 {
		goto ew
	}
	hs = eM
ex:
	ht = hs
ey:
	nS = m.G1
	if nS == 0 {
		goto ez
	}
	eN = ht
eA:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(c4 == 2) != 0 {
		goto eB
	}
I:
	nW = m.G1
	if nW == 0 {
		goto eC
	}
p:
	n6 = m.G1
	if n6 == 1 {
		n = f
		o = g
		p = i
		q = bb
		r = eG
		s = c
		t = bc
		u = aQ
		v = d
		w = E
		x = aR
		y = bd
		z = e
		A = aS
		B = h
		C = 8
		goto a
	}
	goto c0
eg:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 12
	ne = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(eI)))
	ng = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	hk = nh
	hl = ng
	bV = nf
	goto eh
q:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = eP
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bV
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = aH
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 12
	goto p
ei:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	c4 = no
	goto ej
ek:
	hm = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if hm == 0 {
		goto p
	}
	eJ = hm - 4
	*(*int32)(unsafe.Add(a, uint32(bV)+84)) = eJ
	nq = *(*int32)(unsafe.Add(a, _consts[30]))
	eK = base.B2i32(uint32(eJ) < uint32(nq))
	aH = eJ
	goto el
em:
	if eK != 0 {
		goto eD
	}
	ns = *(*int32)(unsafe.Add(a, _consts[31]))
	if !(uint32(ns) <= uint32(aH)) {
		nt = 18698328
		nu = *(*int32)(unsafe.Add(a, _consts[32]))
		*(*int32)(unsafe.Add(a, uint32(aH))) = nu
		*(*int32)(unsafe.Add(a, _consts[32])) = aH
		nv = 18697964
		nw = *(*int32)(unsafe.Add(a, _consts[33]))
		hn = 1
		*(*int32)(unsafe.Add(a, _consts[33])) = nw - hn
		nx = 18698332
		ny = *(*int32)(unsafe.Add(a, _consts[34]))
		ho = ny + hn
		*(*int32)(unsafe.Add(a, _consts[34])) = ho
		nz = *(*int32)(unsafe.Add(a, _consts[35]))
		*(*int32)(unsafe.Add(a, _consts[36])) = base.B2i32(ho < nz)
		goto I
	}
eD:
	nA = *(*int32)(unsafe.Add(a, _consts[37]))
	c5 = nA
	goto en
eo:
	m.StepsLeft = b - 1
	nC = m.T0[c5].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		eO = c5
		eP = 0
		goto q
	}
	eL = nC
	goto ep
eq:
	nF = 18697968
	nG = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = nG - eL
	nH = *(*int32)(unsafe.Add(a, _consts[39]))
	c6 = base.B2i32(nH == 0)
	goto er
es:
	if c6 != 0 {
		ht = c6
		goto ey
	}
	nJ = *(*int32)(unsafe.Add(a, _consts[37]))
	c7 = nJ
	goto et
eu:
	m.StepsLeft = b - 1
	nL = m.T0[c7].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	b = m.StepsLeft
	hq = 1
	nM = m.G1
	if nM == hq {
		eO = c7
		eP = hq
		goto q
	}
	eM = nL
	goto ev
ew:
	nO = 18697960
	nP = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = nP - eM
	nQ = 18697996
	nR = *(*int32)(unsafe.Add(a, _consts[41]))
	hr = nR - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = hr
	hs = hr
	goto ex
ez:
	nT = *(*int32)(unsafe.Add(a, _consts[42]))
	eN = nT
	goto eA
eB:
	m.StepsLeft = b - 1
	m.T0[eN].(func(*base.Module, int32))(m, aH)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		eO = eN
		eP = 2
		goto q
	}
	goto I
eC:
	*(*int32)(unsafe.Add(a, uint32(bV)+84)) = 0
	goto p
c1:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = n8
	goto c2
c3:
	m.StepsLeft = b - 1
	oa = Fn1908(m, c8, h, aS)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		n = f
		o = g
		p = i
		q = bb
		r = c8
		s = c
		t = bc
		u = aQ
		v = d
		w = E
		x = aR
		y = bd
		z = e
		A = aS
		B = h
		C = 9
		goto a
	}
	c9 = oa
	goto c4
c5:
	hu = oc
	goto c6
c7:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hx = base.B2i32(hw == 0)
	if hw == 0 {
		cC = eR
		f8 = hx
		cD = eS
		aO = eT
		a4 = E
		a5 = eU
		a6 = eV
		aE = eW
		goto ca
	}
	hy = hx
	goto c8
da:
	hG = hA
	goto db
aa:
	bY = hH
	goto ab
ac:
	if bY != 0 {
		ch = bW
		aY = bX
		dG = bY
		ci = aT
		cj = ag
		ck = T
		goto l
	}
	if bX != 0 {
		ch = bW
		aY = bX
		dG = bY
		ci = aT
		cj = ag
		ck = T
		goto l
	}
	hI = 8
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	eX = oh & 1
	if eX != 0 {
		aK = bW
		at = hI
		au = eX
		av = aT
		aw = ag
		ax = H
		ay = T
		az = I
		goto d
	}
	oi = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aI = oi
	am = hI
	eY = eX
	goto ad
ae:
	if aI != 0 {
		L = aI
		bi = am
		ap = eY
		aq = aT
		ar = ag
		as = T
		goto e
	}
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(eZ)
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	ok = base.B2i32(hJ != eZ)
	if hJ != eZ {
		dA = aI
		dB = am
		dC = ok
		dD = aT
		dE = ag
		dF = T
		goto u
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d)+232))
	da = base.B2i32(hK == 0)
	aa = hK
	goto af
ag:
	if da != 0 {
		ia = aI
		ib = am
		b2 = da
		ab = aa
		ac = ag
		b3 = T
		goto aQ
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	db = base.B2i32(om == 0)
	goto ah
ai:
	if db != 0 {
		b0 = aI
		e4 = db
		l = aa
		an = ag
		ao = T
		goto t
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+43)))
	if hL != 0 {
		b0 = aI
		e4 = hL
		l = aa
		an = ag
		ao = T
		goto t
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	dc = aa + 43
	e0 = base.B2i32(uint32(hM) < 4)
	aU = hM
	goto aj
ak:
	if e0 == 0 {
		goto eE
	}
eF:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	hN = 0
	hO = base.B2i32(oq == hN)
	if hO == hN {
		goto eG
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)+64))
	os = *(*int32)(unsafe.Add(a, uint32(hP)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+28))
	dd = hP
	bZ = ot
	goto al
eE:
	op = base.B2i32(aU != 5)
	if aU != 5 {
		dg = dc
		e2 = op
		be = aa
		goto s
	}
	goto eF
eG:
	or = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(or)
	dg = dc
	e2 = hO
	be = aa
	goto s
am:
	m.StepsLeft = b - 1
	ov = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, dd, 4)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		n = f
		o = g
		p = i
		q = dd
		r = am
		s = c
		t = bZ
		u = aa
		v = d
		w = aU
		x = H
		y = T
		z = e
		A = I
		B = h
		C = 10
		goto a
	}
	de = ov
	goto an
ao:
	if de != 0 {
		L = de
		bi = am
		ap = bZ
		aq = aa
		ar = aU
		as = T
		goto e
	}
	oy = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(oy)
	df = *(*int32)(unsafe.Add(a, uint32(d)+232))
	hQ = df + 43
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+43)))
	if e1 != 0 {
		e3 = hQ
		hY = e1
		hZ = df
		h0 = aU
		h1 = T
		goto aw
	}
	hR = hQ
	hS = e1
	hT = df
	goto ap
aq:
	hU = *(*int32)(unsafe.Add(a, uint32(be)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(hU)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+56))
	oC = int32(*(*int16)(unsafe.Add(a, uint32(be)+40)))
	dh = oC + 3
	di = hU
	dj = oB
	goto ar
as:
	hV = 1
	m.StepsLeft = b - 1
	oE = m.T0[dj].(func(*base.Module, int32, int32, int32, int32) int32)(m, di, dh, hV, 5)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == hV {
		n = f
		o = g
		p = i
		q = dg
		r = am
		s = c
		t = dh
		u = be
		v = d
		w = di
		x = H
		y = dj
		z = e
		A = I
		B = h
		C = 11
		goto a
	}
	hW = oE
	goto at
au:
	oH = *(*int32)(unsafe.Add(a, uint32(d)+232))
	hX = oH
	goto av
ax:
	oJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(oJ)
	goto ay
az:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+46)))
	if e5 != 0 {
		aK = b0
		at = am
		au = e5
		av = l
		aw = an
		ax = H
		ay = ao
		az = I
		goto d
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	dk = oL
	aV = e5
	goto aA
aB:
	if dk != 0 {
		h5 = b0
		h6 = dk
		goto aH
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(h2)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+56))
	dl = h2
	b1 = oO
	goto aC
aD:
	h3 = 1
	m.StepsLeft = b - 1
	oQ = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, dl, 0, h3, 10)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == h3 {
		n = f
		o = g
		p = i
		q = dl
		r = b1
		s = c
		t = aV
		u = l
		v = d
		w = an
		x = H
		y = ao
		z = e
		A = I
		B = h
		C = 12
		goto a
	}
	dm = oQ
	goto aE
aF:
	h4 = oS
	goto aG
aI:
	oU = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(oU)
	i7 = *(*int64)(unsafe.Add(a, uint32(l)+52))
	oV = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(oV)))
	i8 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	i9 = *(*int64)(unsafe.Add(a, uint32(l+60)))
	ja = *(*int64)(unsafe.Add(a, uint32(aJ+8)))
	jb = *(*int64)(unsafe.Add(a, uint32(l+68)))
	jc = *(*int64)(unsafe.Add(a, uint32(aJ+16)))
	jd = *(*int64)(unsafe.Add(a, uint32(l+76)))
	je = *(*int64)(unsafe.Add(a, uint32(aJ+24)))
	jf = *(*int64)(unsafe.Add(a, uint32(l+84)))
	jg = *(*int64)(unsafe.Add(a, uint32(aJ+32)))
	jh = *(*int64)(unsafe.Add(a, uint32(l+92)))
	ji = *(*int64)(unsafe.Add(a, uint32(aJ+40)))
	oW = base.B2i32(i7^i8|(i9^ja)|(jb^jc|(jd^je))|(jf^jg|(jh^ji)) == 0)
	if i7^i8|(i9^ja)|(jb^jc|(jd^je))|(jf^jg|(jh^ji)) == 0 {
		cb = aJ
		cc = oW
		cd = aV
		ce = l
		cf = an
		cg = ao
		goto i
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	e6 = aJ
	dn = oX
	goto aJ
aK:
	if dn != 0 {
		e7 = e6
		e8 = dn
		goto aO
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(h7)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+56))
	do = h7
	dp = o0
	goto aL
aM:
	h8 = 1
	m.StepsLeft = b - 1
	o2 = m.T0[dp].(func(*base.Module, int32, int32, int32, int32) int32)(m, do, 0, h8, 9)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == h8 {
		n = f
		o = g
		p = i
		q = do
		r = dp
		s = c
		t = aV
		u = l
		v = d
		w = an
		x = H
		y = ao
		z = e
		A = I
		B = h
		C = 13
		goto a
	}
	h9 = o2
	goto aN
aP:
	o5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(o5)
	fw = e7
	fx = e8
	fy = aV
	fz = l
	fA = an
	fB = H
	fC = ao
	fD = I
	goto v
aR:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	aW = ic
	dq = base.B2i32(5 < uint32(ic))
	goto aS
aT:
	if dq != 0 {
		b6 = aW
		du = dq
		goto k
	}
	o8 = base.B2i32(int32(1)<<(uint(aW)%32)&35 == 0)
	if int32(1)<<(uint(aW)%32)&35 == 0 {
		b6 = aW
		du = o8
		goto k
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	dr = o9
	goto aU
aV:
	if dr != 0 {
		b5 = aW
		ig = dr
		goto a1
	}
	id = *(*int32)(unsafe.Add(a, uint32(d)+64))
	pb = *(*int32)(unsafe.Add(a, uint32(id)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+28))
	ds = id
	b4 = pc
	goto aW
aX:
	m.StepsLeft = b - 1
	pe = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, ds, 2)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		n = f
		o = g
		p = i
		q = ds
		r = b4
		s = c
		t = b2
		u = ab
		v = d
		w = ac
		x = H
		y = b3
		z = e
		A = I
		B = h
		C = 14
		goto a
	}
	dt = pe
	goto aY
aZ:
	if dt != 0 {
		L = dt
		bi = b4
		ap = b2
		aq = ab
		ar = ac
		as = b3
		goto e
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	ie = ph
	goto a0
a2:
	ih = base.B2i32(b5&255 == 5)
	if b5&255 == 5 {
		b6 = b5
		du = ih
		goto k
	}
	pj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(pj)
	ii = ih
	goto a3
a4:
	ij = base.B2i32(g < 2)
	if g < 2 {
		cb = b6
		cc = ij
		cd = b2
		ce = ab
		cf = ac
		cg = b3
		goto i
	}
	ik = ij
	goto a5
a7:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if 4 <= uint32(b7) {
		goto eH
	}
eI:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	e9 = b7
	dv = pn
	goto a8
eH:
	pm = base.B2i32(b7 != 5)
	if b7 != 5 {
		cb = b7
		cc = pm
		cd = bf
		ce = ab
		cf = ac
		cg = bg
		goto i
	}
	goto eI
a9:
	if dv != 0 {
		fb = e9
		fc = dv
		goto bf
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)+64))
	pp = *(*int32)(unsafe.Add(a, uint32(in)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+28))
	dw = in
	dx = pq
	goto ba
bb:
	m.StepsLeft = b - 1
	ps = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, dw, 4)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		n = f
		o = g
		p = i
		q = dw
		r = dx
		s = c
		t = bf
		u = ab
		v = d
		w = ac
		x = H
		y = bg
		z = e
		A = I
		B = h
		C = 15
		goto a
	}
	aX = ps
	goto bc
bd:
	fa = base.B2i32(aX == 5)
	if aX == 5 {
		b8 = aX
		ip = fa
		goto bh
	}
	if aX != 0 {
		L = aX
		bi = fa
		ap = bf
		aq = ab
		ar = ac
		as = bg
		goto e
	}
	io = fa
	goto be
bg:
	pw = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(pw)
	cb = fb
	cc = fc
	cd = bf
	ce = ab
	cf = ac
	cg = bg
	goto i
bi:
	py = *(*int32)(unsafe.Add(a, uint32(d)+196))
	pz = *(*int32)(unsafe.Add(a, uint32(d)+192))
	b9 = 5
	dy = py
	bh = pz
	goto bj
bk:
	m.StepsLeft = b - 1
	pB = m.T0[bh].(func(*base.Module, int32) int32)(m, dy)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		n = f
		o = g
		p = i
		q = b8
		r = b9
		s = c
		t = dy
		u = ab
		v = d
		w = ac
		x = H
		y = bh
		z = e
		A = I
		B = h
		C = 16
		goto a
	}
	ca = pB
	goto bl
bm:
	iq = pD
	goto bn
bo:
	pG = base.B2i32(L == 517)
	if L == 517 {
		fw = L
		fx = pG
		fy = ap
		fz = aq
		fA = ar
		fB = H
		fC = as
		fD = I
		goto v
	}
	if L != 0 {
		ch = L
		aY = L
		dG = ap
		ci = aq
		cj = ar
		ck = as
		goto l
	}
	dA = L
	dB = L
	dC = ap
	dD = aq
	dE = ar
	dF = as
	goto u
bp:
	pI = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(pI)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dz
	ir = dz
	goto bq
br:
	m.StepsLeft = b - 1
	pK = Fn1742(m, c)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		n = f
		o = g
		p = i
		q = dA
		r = dB
		s = c
		t = dC
		u = dD
		v = d
		w = dE
		x = H
		y = dF
		z = e
		A = I
		B = h
		C = 17
		goto a
	}
	is = pK
	goto bs
bt:
	it = base.B2i32(aY == 0)
	if aY == 0 {
		iv = ch
		iw = aY
		fd = it
		fe = ci
		bj = cj
		bk = H
		ff = ck
		bl = I
		goto bw
	}
	iu = it
	goto bu
bv:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	bo = f
	bp = g
	bq = i
	dS = pO
	Y = at
	ah = c
	iT = au
	dT = av
	br = d
	bs = j
	dU = aw
	bt = ax
	bu = ay
	ad = e
	bv = az
	bw = h
	goto bE
bx:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pQ != 0 {
		goto J
	}
	pR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = pR + 1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if pS == 0 {
		goto J
	}
	pT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(pT)
	pU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = pU
J:
	if g != 0 {
		goto eJ
	}
	cl = 1
eK:
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cl)
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if uint32(pV) < uint32(cl) {
		goto eL
	}
eM:
	pW = base.B2i32(g == 0)
	if g == 0 {
		a1 = f
		a2 = g
		aM = i
		by = cl
		bz = pW
		a3 = c
		bA = fd
		bB = fe
		aB = d
		bC = j
		bD = bj
		bE = bk
		bF = ff
		ai = e
		bG = bl
		bH = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if 1 < g {
		goto eN
	}
	ix = 0
eO:
	pY = pX&65471 | ix
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pY)
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pZ = *(*int32)(unsafe.Add(a, uint32(dH)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(pZ)+28))
	iy = 16711935
	fg = base.I32_rotr(dI, int32(24)) & iy
	dJ = base.I32_rotr(dI&iy, int32(8)) | fg
	iz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p0 = base.B2i32(dJ == iz)
	if dJ == iz {
		a1 = f
		a2 = g
		aM = i
		by = dI
		bz = p0
		a3 = c
		bA = dJ
		bB = dH
		aB = d
		bC = j
		bD = bj
		bE = bk
		bF = fg
		ai = e
		bG = bl
		bH = h
		goto f
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	fh = dI
	dK = p1
	dL = dJ
	cm = dH
	dM = fg
	goto by
eJ:
	cl = 2
	goto eK
eL:
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(cl)
	goto eM
eN:
	ix = 64
	goto eO
bz:
	fi = 0
	p3 = m.G1
	if p3 == 2 {
		goto eP
	}
	aA = dK
	iA = fi
	iB = fi
eQ:
	qb = m.G1
	if qb == 2 {
		goto eR
	}
	dN = fi
eS:
	qi = m.G1
	if qi == 0 {
		goto eT
	}
	dO = iA
	bm = iB
eU:
	ql = m.G1
	if ql == 0 {
		goto eV
	}
	fk = dO
	fl = bm
eW:
	qm = m.G1
	iG = 0
	if base.B2i32(qm == iG)|base.B2i32(dN == iG) != 0 {
		goto eX
	}
	fm = aA
eY:
	qp = m.G1
	if qp == 0 {
		goto eZ
	}
	bn = fm
	fn = fk
	aL = fl
K:
	qq = m.G1
	if qq == 0 {
		goto e0
	}
	dP = fn
e1:
	qs = m.G1
	qt = m.G1
	if qt != 0 {
		goto e2
	}
	if dP != 0 {
		iM = dP
		goto e3
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aL)+156))
	qu = *(*int32)(unsafe.Add(a, uint32(aL)+168))
	dQ = iH
	iI = base.B2i32(uint32(iH) <= uint32(qu))
e4:
	if iI != 0 {
		goto e5
	}
	iJ = 1
e6:
	if iJ != 0 {
		goto e7
	}
	fp = bn
e8:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(dN == 2) != 0 {
		goto e9
	}
	iL = dQ
fa:
	iM = iL
e3:
	qC = m.G1
	if qC == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	qM = m.G1
	if qM == 1 {
		n = f
		o = g
		p = i
		q = fh
		r = dK
		s = c
		t = dL
		u = cm
		v = d
		w = bj
		x = bk
		y = dM
		z = e
		A = bl
		B = h
		C = 18
		goto a
	}
	dR = cn
	goto bA
eP:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 12
	p7 = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(p7)))
	p8 = *(*int32)(unsafe.Add(a, uint32(fj)))
	p9 = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	aA = p8
	iA = qa
	iB = p9
	goto eQ
r:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = ft
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fq
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = fs
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 12
	cn = 0
	goto h
eR:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	dN = qh
	goto eS
eT:
	qj = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+28)))
	dO = base.B2i32(qk&4 == 0)
	bm = qj
	goto eU
eV:
	if dO != 0 {
		bn = aA
		fn = dO
		aL = bm
		goto K
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	iD = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	iE = base.B2i32(uint32(iC) < uint32(iD))
	if uint32(iC) < uint32(iD) {
		bn = aA
		fn = iE
		aL = bm
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bm)+104))
	if iF != 0 {
		fk = iE
		fl = iF
		goto eW
	}
	cn = 0
	goto h
eX:
	m.StepsLeft = b - 1
	qn = Fn1746(m, aA)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		fq = aA
		fr = fk
		fs = fl
		ft = 0
		goto r
	}
	fm = qn
	goto eY
eZ:
	cn = fm
	goto h
e0:
	qr = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	dP = qr
	goto e1
e2:
	dQ = dP
	iI = aL
	goto e4
e5:
	iJ = qs
	goto e6
e7:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(dN == 1) != 0 {
		goto fc
	}
	fo = bn
fd:
	qy = m.G1
	if qy == 0 {
		goto fe
	}
	fp = fo
	goto e8
fc:
	m.StepsLeft = b - 1
	qw = Fn1747(m, bn)
	a = m.M
	b = m.StepsLeft
	iK = 1
	qx = m.G1
	if qx == iK {
		fq = bn
		fr = dQ
		fs = aL
		ft = iK
		goto r
	}
	fo = qw
	goto fd
fe:
	cn = fo
	goto h
e9:
	m.StepsLeft = b - 1
	qA = Fn1748(m, fp)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		fq = fp
		fr = dQ
		fs = aL
		ft = 2
		goto r
	}
	iL = qA
	goto fa
fb:
	cn = iM
	goto h
bB:
	if dR != 0 {
		N = dR
		O = e
		goto b
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iO = 16711935
	*(*int32)(unsafe.Add(a, uint32(iN)+28)) = base.I32_rotr(fv&iO, int32(8)) | base.I32_rotr(fv, int32(24))&iO
	a1 = f
	a2 = g
	aM = i
	by = fv
	bz = iN
	a3 = c
	bA = dL
	bB = cm
	aB = d
	bC = j
	bD = bj
	bE = bk
	bF = dM
	ai = e
	bG = bl
	bH = h
	goto f
bC:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if iP != 0 {
		goto ff
	}
	iQ = 5
fg:
	iR = iP
	iS = iQ
	goto bD
ff:
	iQ = 517
	goto fg
bF:
	dV = iT
	goto bG
bH:
	if dV != 0 {
		dX = dS
		dY = dV
		dZ = dT
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	iU = base.B2i32(dW == 0)
	if dW == 0 {
		dX = dW
		dY = iU
		dZ = dT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	qR = *(*int32)(unsafe.Add(a, uint32(iV)+20))
	aZ = qR
	fE = iU
	bx = iV
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1712(m, bx)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		n = bo
		o = bp
		p = bq
		q = aZ
		r = Y
		s = ah
		t = fE
		u = bx
		v = br
		w = dU
		x = bt
		y = bu
		z = ad
		A = bv
		B = bw
		C = 19
		goto a
	}
	goto bK
bL:
	qV = *(*int32)(unsafe.Add(a, uint32(aZ)+228))
	jj = *(*int64)(unsafe.Add(a, uint32(qV)+16))
	iW = base.B2i32(jj != 0)
	if jj != 0 {
		dX = aZ
		dY = iW
		dZ = bx
		goto m
	}
	fF = iW
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn1774(m, aZ)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		n = bo
		o = bp
		p = bq
		q = aZ
		r = Y
		s = ah
		t = fF
		u = bx
		v = br
		w = dU
		x = bt
		y = bu
		z = ad
		A = bv
		B = bw
		C = 20
		goto a
	}
	goto bO
bP:
	if Y&255 != 5 {
		N = Y
		O = ad
		goto b
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+20)))
	if qZ != 0 {
		N = Y
		O = ad
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(d0)+472))
	if iX == 0 {
		N = Y
		O = ad
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d0)+480))
	if iY < 0 {
		N = Y
		O = ad
		goto b
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(d0)+476))
	a0 = d0
	d1 = q0
	co = iX
	cp = iY
	goto bQ
bR:
	m.StepsLeft = b - 1
	q2 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, d1, cp)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		n = bo
		o = bp
		p = bq
		q = a0
		r = Y
		s = ah
		t = d1
		u = co
		v = br
		w = cp
		x = bt
		y = bu
		z = ad
		A = bv
		B = bw
		C = 21
		goto a
	}
	fG = q2
	goto bS
bT:
	if fG != 0 {
		q5 = *(*int32)(unsafe.Add(a, uint32(a0)+480))
		iZ = q5 + 1
		*(*int32)(unsafe.Add(a, uint32(a0)+480)) = iZ
		f = bo
		g = bp
		i = bq
		ea = a0
		eb = Y
		c = ah
		f6 = iZ
		ec = co
		d = br
		j = bs
		ed = cp
		ee = bt
		ef = bu
		e = ad
		eg = bv
		h = bw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+480)) = -1
	N = Y
	O = ad
	goto b
bU:
	if aM != 0 {
		goto fh
	}
fi:
	cq = 0
	if a2 == cq {
		N = cq
		O = ai
		goto b
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(q9)+528))
	ra = *(*int32)(unsafe.Add(a, uint32(aB)+104))
	if i2 <= ra {
		N = cq
		O = ai
		goto b
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+6)))
	if rb == 0 {
		N = cq
		O = ai
		goto b
	}
	fH = cq
	fI = i2
	goto bV
fh:
	q7 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+56))
	i0 = *(*int32)(unsafe.Add(a, uint32(q8)+40))
	i1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.I32_rotr(i0&i1, int32(8)) | base.I32_rotr(i0, int32(24))&i1
	goto fi
bW:
	m.StepsLeft = b - 1
	rd = Fn1740(m, aB, fI)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		n = a1
		o = a2
		p = aM
		q = by
		r = fH
		s = fI
		t = bA
		u = bB
		v = aB
		w = bD
		x = bE
		y = bF
		z = ai
		A = bG
		B = bH
		C = 22
		goto a
	}
	i3 = rd
	goto bX
bY:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
}
func Fn1833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ho, hp, hq, hr, hs, R, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, e, l, c, h, bu, eI, eJ, bv, eK, aM, ay, eL, hF int32
	var hG, hH, hI, hJ, hK, hL, g, hM, hN, eM, eN, eO, ae, bw, i, d int32
	var hO, eP, hP, cP, hQ, hR, bx, a4, al, hS, eQ, hT, eR, cQ, hU, hV int32
	var by, hW, eS, cR, hX, eT, a5, bz, hY, eU, eV, eW, eX, eY, aN, aO int32
	var bA, eZ, hZ, h0, h1, h2, bB, h3, a6, h4, h5, e0, h6, bC, h7, e1 int32
	var cS, e2, h8, e3, bD, e4, e5, e6, e7, cT, e8, cU, cV, h9, ia, e9 int32
	var ib, ic, fa, fb, bE, az, at, aA, aB, id, ie, aP, ig, ih, ii, fc int32
	var fd, cW, fe, ff, fg, fh, cX, bF, fi, ij, ik, fj, bG, cY, fk, fl int32
	var fm, fn, fo, fp, fq, aQ, il, im, a7, cZ, c0, bH, c1, fr, in, fs int32
	var c2, c3, c4, ft, c5, c6, c7, c8, c9, io, da, db, bI, dc, I, J int32
	var ip, iq, au, am, ir, dd, de, df, dg, dh, fu, a8, is, aC, aD, it int32
	var ai, an, iu, bJ, fv, fw, fx, fy, bK, di, bL, iv, iw, ix, iy, iz int32
	var iA, bM, iB, iC, iD, iE, dj, bN, fz, fA, iF, iG, iH, iI, iJ, iK int32
	var iL, fB, iM, fC, iN, dk, dl, dm, dn, iO, bO, do, fD, iP, fE, iQ int32
	var iR, bP, bQ, iS, dp, dq, dr, ds, iT, fF, fG, iU, iV, fH, fI, iW int32
	var iX, iY, iZ, i0, i1, i2, bR, i3, i4, i5, dt, i6, bS, i7, i8, fJ int32
	var bT, fK, fL, fM, i9, a9, bU, du, dv, fN, ba, ja, bV, bW, jb, aE int32
	var aR, jc, bX, fO, fP, fQ, fR, bY, bZ, dw, dx, jd, fS, je, jf, jg int32
	var jh, ji, fT, jj, jk, b0, fU, jl, jm, jn, jo, jp, jq, jr, fV, js int32
	var b1, dy, fW, jt, ju, b2, dz, fX, jv, jw, b3, dA, fY, jx, jy, b4 int32
	var dB, fZ, jz, jA, b5, dC, jB, f0, dD, jC, jD, f1, jE, jF, jG, jH int32
	var jI, jJ, jK, f2, jL, jM, jN, dE, jO, bb, jP, f3, f4, dF, dG, E int32
	var b6, jQ, b7, f5, dH, b8, jR, k, b9, bc, B, jS, f6, jT, jU, jV int32
	var dI, jW, ca, jX, jY, cb, jZ, j0, bd, j1, j2, j3, aS, j4, j5, j6 int32
	var be, j7, j8, j9, av, ka, kb, cc, kc, kd, ke, dJ, kf, kg, kh, dK int32
	var ki, kj, kk, aT, f7, f8, dL, f9, kl, km, cd, kn, ko, kp, ga, bf int32
	var gb, kq, gc, gd, f, dM, ce, kr, ge, gf, cf, C, ks, kt, cg, ku int32
	var ch, kv, gg, ci, kw, dN, aU, gh, gi, gj, gk, dO, gl, gm, gn, dP int32
	var gp, gq, kx, bg, gr, gs, bh, bi, ky, gt, kz, kA, kB, dQ, kC, dR int32
	var kD, kE, kF, gu, cj, kG, gv, ao, ap, kH, gw, aV, kI, kJ, kK, kL int32
	var kM, kN, gx, gy, ck, kO, kP, kQ, dS, kR, kS, cl, kT, kU, cm, kV int32
	var kW, kX, dT, kY, kZ, k0, k1, k2, gz, gA, cn, gB, k3, k4, bj, k5 int32
	var k6, k7, j, F, K, L, k8, gC, k9, la, lb, lc, ld, co, le, cp int32
	var lf, gD, cq, lg, dU, aW, gE, gF, gG, gH, dV, gI, gJ, gK, dW, gL int32
	var gM, lh, bk, dX, gN, dY, aq, li, lj, lk, aw, ll, lm, gO, dZ, cr int32
	var ln, lo, lp, aX, lq, lr, ls, gP, cs, D, lt, lu, ct, lv, cu, lw int32
	var gQ, cv, lx, d0, aY, gR, gS, gT, gU, d1, gV, gW, gX, d2, gY, gZ int32
	var ly, bl, d3, g0, d4, aZ, lz, lA, lB, aF, lC, lD, g1, g2, g3, g4 int32
	var cw, cx, aj, ah, lE, lF, lG, lH, lI, cy, ar, lJ, lK, lL, af, lM int32
	var lN, lO, g5, ax, H, lP, lQ, lR, cz, lS, lT, lU, g6, lV, g7, lW int32
	var bm, lX, g8, lY, lZ, l4, l5, l6, cA, l7, l8, cB, l9, ma, mb, d5 int32
	var mc, md, me, mf, mg, g9, ha, hb, d6, mh, mi, cC, mj, mk, bn, bo int32
	var ml, cD, mm, mn, d7, a0, mo, d8, cE, d9, ea, mp, mq, hc, hd, mr int32
	var he, cF, eb, ec, ed, a1, ee, ef, eg, eh, ei, ej, ek, bp, ms, mt int32
	var mu, a2, el, em, en, cG, eo, ep, eq, er, es, cH, et, cI, mv, mw int32
	var N, P, S, T, U, V, W, X, Y, Z, aa, ab, Q, mx, hf, my int32
	var mz, hg, bq, eu, br, bs, hh, ev, ew, ex, ey, ez, eA, eB, ag, mA int32
	var hi, cJ, aG, mB, cK, mC, mD, mE, hj, mF, mG, mH, cL, cM, mI, hk int32
	var aH, aI, mJ, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var mK, mL, mM, mN, mO, mP, ac, mQ, mR, mS int32
	var mT, G, eC, hl, a3, hm, cN, aJ, eD, eE, cO, aK, as, hn, aL, bt int64
	var ak, eF, eG, ad, eH, A int64
	_, _, _, _, _, _, _ = iS, kg, kj, kZ, k1, md, mf
	O = 0
	ho = m.G1
	if ho == 2 {
		goto D
	}
	e = l0
	l = l1
	c = l2
	h = l3
	bu = O
	eI = O
	eJ = O
	bv = O
	eK = O
	aM = O
	ay = O
	eL = O
	G = 0
E:
	hF = m.G1
	if hF == 2 {
		goto F
	}
	g = O
G:
	hM = m.G1
	if hM == 0 {
		goto H
	}
	ae = eI
	bw = eJ
	i = eK
	d = eL
I:
	hO = m.G1
	if hO == 0 {
		goto J
	}
	bx = bu
	a4 = bw
	al = bv
K:
	hS = m.G1
	if a4 != 0 {
		goto L
	}
	eQ = 1
M:
	if eQ != 0 {
		goto N
	}
	cR = aM
O:
	hX = m.G1
	if hX == 0 {
		goto P
	}
	a5 = bx
	bz = a4
Q:
	hY = m.G1
	if hY == 0 {
		goto R
	}
	eW = a5
	eX = bz
	eY = ay
S:
	aN = eW
	aO = eX
	bA = cR
	eZ = eY
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = m.G1
	if hZ == 0 {
		goto U
	}
	bB = eZ
V:
	h3 = m.G1
	if h3 == 0 {
		goto W
	}
	a6 = bB
X:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
	bC = bA
Z:
	h7 = m.G1
	if bC != 0 {
		goto aa
	}
	e1 = 1
ab:
	if e1 == 0 {
		a2 = e
		el = l
		em = c
		en = h
		cG = aN
		eo = ae
		ep = aO
		eq = al
		er = i
		es = g
		cH = bC
		et = a6
		cI = d
		eG = G
		goto v
	}
	cS = bC
	e2 = a6
ac:
	h8 = m.G1
	if h8 == 0 {
		goto ad
	}
	e5 = aN
	e6 = aO
	e7 = e2
ae:
	cT = e5
	e8 = e6
	cU = cS
	cV = e7
af:
	h9 = m.G1
	if h9 == 0 {
		goto ag
	}
	fb = e8
ah:
	bE = cT
	az = fb
	at = al
	aA = cU
	aB = cV
o:
	id = m.G1
	if id == 0 {
		goto ai
	}
	aP = bE
aj:
	ig = m.G1
	if ig == 0 {
		goto ak
	}
	da = aP
	db = ae
	bI = az
	dc = at
	I = aA
	J = aB
al:
	ip = m.G1
	if ip == 0 {
		goto am
	}
	au = da
	am = bI
an:
	ir = m.G1
	if ir == 0 {
		goto ao
	}
	bK = db
	di = am
	bL = dc
ap:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(g == 2) != 0 {
		goto aq
	}
	bS = di
ar:
	i7 = m.G1
	if i7 == 0 {
		goto as
	}
	fJ = au
at:
	bT = fJ
	fK = bK
	fL = bS
	fM = bL
au:
	i9 = m.G1
	if i9 == 0 {
		goto av
	}
	bY = bT
	bZ = fK
	dw = fL
	dx = fM
aw:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(g == 3) != 0 {
		goto ax
	}
	bb = dw
ay:
	jP = m.G1
	if jP == 0 {
		goto az
	}
	f4 = dx
aA:
	dF = bY
	dG = bZ
	E = bb
	b6 = f4
w:
	jQ = m.G1
	if jQ == 0 {
		goto aB
	}
	k = dF
	b9 = dG
	bc = b6
	B = i
aC:
	jS = m.G1
	if bc != 0 {
		goto aD
	}
	f6 = 1
aE:
	if f6 != 0 {
		goto aF
	}
	ca = b9
aG:
	jX = m.G1
	if jX == 0 {
		goto aH
	}
	cb = bc
aI:
	jZ = m.G1
	if jZ == 0 {
		goto aJ
	}
	bd = cb
aK:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 5) != 0 {
		goto aL
	}
	aS = ca
aM:
	j4 = m.G1
	if j4 == 0 {
		goto aN
	}
	be = bd
	aJ = G
aO:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(g == 6) != 0 {
		goto aP
	}
	av = aS
aQ:
	ka = m.G1
	if ka == 0 {
		goto aR
	}
	cc = be
aS:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(g == 7) != 0 {
		goto aT
	}
	dJ = cc
aU:
	kf = m.G1
	if kf == 0 {
		goto aV
	}
	dL = av
	f9 = dJ
	eD = aJ
aW:
	kl = m.G1
	if kl == 0 {
		goto aX
	}
	cd = f9
aY:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(g == 8) != 0 {
		goto aZ
	}
	ga = dL
a0:
	bf = ga
	gb = cd
	eE = eD
a1:
	kq = m.G1
	if kq == 0 {
		goto a2
	}
	gd = gb
a3:
	f = bf
	dM = gd
	ce = J
	cO = eE
x:
	kr = m.G1
	if kr == 0 {
		goto a4
	}
	cf = dM
	C = I
a5:
	ks = m.G1
	if ks == 0 {
		goto a6
	}
	bh = cf
	bi = ce
	aK = cO
a7:
	ky = m.G1
	if bh != 0 {
		goto a8
	}
	gt = 1
a9:
	if gt != 0 {
		goto ba
	}
	dR = bh
bb:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(g == 10) != 0 {
		goto bc
	}
	gu = dR
bd:
	cj = gu
be:
	kG = m.G1
	if cj != 0 {
		goto bf
	}
	gv = 1
bg:
	if gv == 0 {
		j = k
		F = E
		K = cj
		L = bi
		hn = aK
		goto bh
	}
	ao = cj
	ap = bi
	as = aK
bi:
	kH = m.G1
	if kH == 0 {
		goto bj
	}
	aV = E
bk:
	kI = m.G1
	if kI == 0 {
		goto bl
	}
	ck = aV
bm:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(g == 11) != 0 {
		goto bn
	}
bo:
	kQ = m.G1
	if kQ == 0 {
		N = e
		P = l
		S = c
		T = h
		U = k
		V = f
		W = ck
		X = ao
		Y = B
		Z = g
		aa = C
		ab = ap
		Q = d
		ad = as
		goto b
	}
	dS = ck
y:
	kR = m.G1
	if kR == 0 {
		goto bp
	}
	cl = dS
bq:
	kT = m.G1
	if kT == 0 {
		goto br
	}
	cm = cl
bs:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(g == 12) != 0 {
		goto bt
	}
	dT = k
bu:
	kY = m.G1
	if kY == 0 {
		goto bv
	}
	gA = cm
bw:
	cn = dT
	gB = gA
bx:
	k3 = m.G1
	if k3 == 0 {
		goto by
	}
	bj = gB
bz:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(g == 13) != 0 {
		goto bA
	}
bB:
	k7 = m.G1
	if k7 == 0 {
		N = e
		P = l
		S = c
		T = h
		U = cn
		V = f
		W = bj
		X = ao
		Y = B
		Z = g
		aa = C
		ab = ap
		Q = d
		ad = as
		goto b
	}
	j = cn
	F = bj
	K = ao
	L = ap
	hn = as
bh:
	k8 = m.G1
	if k8 == 0 {
		goto bC
	}
	dY = l
	aq = c
	aL = hn
bD:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 14) != 0 {
		goto bE
	}
	aw = C
bF:
	ll = m.G1
	if ll == 0 {
		goto bG
	}
	cr = dY
bH:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(g == 15) != 0 {
		goto bI
	}
bJ:
	lp = m.G1
	if lp != 0 {
		goto bK
	}
	aX = 0
bL:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(g == 16) != 0 {
		goto bM
	}
bN:
	ls = m.G1
	if ls == 0 {
		goto bO
	}
	cs = cr
	D = aw
bP:
	lt = m.G1
	if lt == 0 {
		goto bQ
	}
	d4 = cs
	aZ = aq
	bt = aL
bR:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(g == 17) != 0 {
		goto bS
	}
	aF = h
bT:
	lC = m.G1
	if lC == 0 {
		goto bU
	}
	g3 = d4
	g4 = aX
bV:
	cw = g3
	cx = aZ
	aj = aF
	ah = g4
	ak = bt
z:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(g == 18) != 0 {
		goto bW
	}
bX:
	lG = m.G1
	if lG == 0 {
		goto bY
	}
	cy = cw
	ar = cx
bZ:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(g == 19) != 0 {
		goto b0
	}
	af = B
b1:
	lM = m.G1
	if lM == 0 {
		goto b2
	}
	ax = cy
	H = f
b3:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 20) != 0 {
		goto b4
	}
b5:
	lR = m.G1
	if lR == 0 {
		goto b6
	}
	cz = e
b7:
	lS = m.G1
	if lS == 0 {
		goto b8
	}
	bm = cz
b9:
	lX = m.G1
	if bm != 0 {
		goto ca
	}
	g8 = 1
cb:
	if g8 != 0 {
		goto cc
	}
cd:
	l5 = m.G1
	if l5 == 0 {
		goto ce
	}
	cA = bm
cf:
	l7 = m.G1
	if l7 == 0 {
		goto cg
	}
	cB = cA
ch:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(g == 22) != 0 {
		goto ci
	}
	d5 = af
cj:
	mc = m.G1
	if mc == 0 {
		goto ck
	}
	ha = cB
cl:
	hb = ha
	d6 = d5
cm:
	mh = m.G1
	if mh == 0 {
		goto cn
	}
	cC = hb
co:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(g == 23) != 0 {
		goto cp
	}
cq:
	bn = cC
	bo = d6
f:
	ml = m.G1
	if ml == 0 {
		goto cr
	}
	d7 = bn
	a0 = bo
cs:
	mo = m.G1
	if mo|d7 == 0 {
		goto ct
	}
	d9 = d7
	ea = H
cu:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(g == 24) != 0 {
		goto cv
	}
cw:
	hc = d9
	hd = ea
cx:
	mr = m.G1
	if mr == 0 {
		goto cy
	}
	cF = hc
	eb = ax
	ec = ar
	ed = aj
	a1 = j
	ee = hd
	ef = F
	eg = ah
	eh = a0
	ei = g
	ej = D
	ek = L
	bp = d
	eF = ak
cz:
	ms = m.G1
	if ms == 0 {
		goto cA
	}
	a2 = cF
	el = eb
	em = ec
	en = ed
	cG = a1
	eo = ee
	ep = ef
	eq = eg
	er = eh
	es = ei
	cH = ej
	et = ek
	cI = bp
	eG = eF
v:
	mv = m.G1
	if mv == 0 {
		goto cB
	}
	N = a2
	P = el
	S = em
	T = en
	U = cG
	V = eo
	W = ep
	X = eq
	Y = er
	Z = es
	aa = cH
	ab = et
	Q = cI
	ad = eG
b:
	mx = m.G1
	if mx == 0 {
		goto cC
	}
	hg = U
cD:
	bq = N
	eu = P
	br = S
	bs = T
	hh = hg
	ev = V
	ew = W
	ex = X
	ey = Y
	ez = Z
	eA = aa
	eB = ab
	ag = Q
	eH = ad
cE:
	mA = m.G1
	if mA == 0 {
		goto cF
	}
	cJ = eu
	aG = hh
cG:
	mB = m.G1
	if mB == 0 {
		goto cH
	}
	cK = cJ
cI:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(ez == 25) != 0 {
		goto cJ
	}
cK:
	mE = m.G1
	if mE == 0 {
		cL = aG
		cM = ag
		goto p
	}
	hj = cK
cL:
	mF = m.G1
	if mF == 0 {
		goto cM
	}
cN:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(ez == 26) != 0 {
		goto cO
	}
cP:
	cL = aG
	cM = ag
p:
	mI = m.G1
	if mI != 0 {
		goto cQ
	}
	hk = 0
cR:
	aH = hk
	aI = cM
d:
	mJ = m.G1
	if mJ == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 56
	hs = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(R)))
	hu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hz = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(R)+36))
	hC = *(*int32)(unsafe.Add(a, uint32(R)+40))
	hD = *(*int32)(unsafe.Add(a, uint32(R)+44))
	mT = *(*int64)(unsafe.Add(a, uint32(R)+48))
	hE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = ht
	l = hE
	c = hu
	h = hv
	bu = hw
	eI = hx
	eJ = hy
	bv = hz
	eK = hA
	aM = hB
	ay = hC
	eL = hD
	G = mT
	goto E
a:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = z
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = y
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = A
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 56
	m.StepsLeft = b
	return 0
F:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	g = hL
	goto G
H:
	hN = m.G0
	eM = hN - 48
	m.G0 = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+24))
	ae = eO
	bw = eO & 16
	i = eN
	d = eM
	goto I
J:
	if bw != 0 {
		bE = bu
		az = bw
		at = bv
		aA = aM
		aB = ay
		goto o
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+201)))
	if eP != 0 {
		bE = bu
		az = eP
		at = bv
		aA = aM
		aB = ay
		goto o
	}
	hP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+77)))
	*(*uint8)(unsafe.Add(a, uint32(i)+80)) = uint8(hQ)
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+78)))
	bx = cP
	a4 = hR & 1
	al = e + 4
	goto K
L:
	eQ = hS
	goto M
N:
	hT = m.G1
	eR = 0
	if base.B2i32(hT == eR)|base.B2i32(g == eR) != 0 {
		goto cT
	}
	by = aM
cU:
	hW = m.G1
	if by != 0 {
		goto cV
	}
	eS = 1
cW:
	if eS == 0 {
		a2 = e
		el = l
		em = c
		en = h
		cG = bx
		eo = ae
		ep = a4
		eq = al
		er = i
		es = g
		cH = by
		et = ay
		cI = d
		eG = G
		goto v
	}
	cR = by
	goto O
cT:
	cQ = 0
	m.StepsLeft = b - 1
	hU = Fn1844(m, i, cQ, al, cQ)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		n = e
		o = l
		p = c
		q = h
		r = bx
		s = ae
		t = a4
		u = al
		v = i
		w = aM
		x = ay
		y = d
		A = G
		z = cQ
		goto a
	}
	by = hU
	goto cU
cV:
	eS = hW
	goto cW
P:
	eT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a5 = eT
	bz = base.B2i32(eT < 2)
	goto Q
R:
	if bz != 0 {
		cT = a5
		e8 = bz
		cU = cR
		cV = ay
		goto af
	}
	eU = 4
	eV = a5 << (uint(eU) % 32)
	eW = eV - eU
	eX = a5 + 1
	eY = eV
	goto S
U:
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0+aN)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+78)))
	bB = h2 & 1
	goto V
W:
	if bB != 0 {
		cS = bA
		e2 = bB
		goto ac
	}
	a6 = aO - 2
	goto X
Y:
	m.StepsLeft = b - 1
	h5 = Fn1844(m, i, a6, al, 0)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	h6 = m.G1
	if h6 == e0 {
		n = e
		o = l
		p = c
		q = h
		r = aN
		s = ae
		t = aO
		u = al
		v = i
		w = bA
		x = a6
		y = d
		A = G
		z = e0
		goto a
	}
	bC = h5
	goto Z
aa:
	e1 = h7
	goto ab
ad:
	e3 = aN - 16
	bD = aO - 1
	e4 = base.B2i32(2 < uint32(bD))
	if 2 < uint32(bD) {
		aN = e3
		aO = bD
		bA = cS
		eZ = e4
		goto T
	}
	e5 = e3
	e6 = bD
	e7 = e4
	goto ae
ag:
	if ae&1 == 0 {
		goto cX
	}
cY:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+91)))
	ib = base.B2i32(e9 == 0)
	if e9 == 0 {
		bE = cT
		az = ib
		at = al
		aA = cU
		aB = cV
		goto o
	}
	ic = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fa = ic | 16
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = fa
	fb = fa
	goto ah
cX:
	ia = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ia & -2
	goto cY
ai:
	m.StepsLeft = b - 1
	ie = Fn1845(m, i, c, h)
	a = m.M
	b = m.StepsLeft
	aP = ie
	goto aj
ak:
	if aP != 0 {
		cF = e
		eb = l
		ec = c
		ed = h
		a1 = aP
		ee = ae
		ef = az
		eg = at
		eh = i
		ei = g
		ej = aA
		ek = aB
		bp = d
		eF = G
		goto cz
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if ih&4 != 0 {
		N = e
		P = l
		S = c
		T = h
		U = aP
		V = ae
		W = az
		X = at
		Y = i
		Z = g
		aa = aA
		ab = aB
		Q = d
		ad = G
		goto b
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(i)+201)))
	if ii != 0 {
		N = e
		P = l
		S = c
		T = h
		U = aP
		V = ae
		W = az
		X = at
		Y = i
		Z = g
		aa = aA
		ab = aB
		Q = d
		ad = G
		goto b
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fc == 0 {
		goto cZ
	}
	fd = fc
	cW = c + 1
	fe = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = fe + fd&223
	fg = ff * -1640531535
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if fh != 0 {
		fd = fh
		cW = cW + 1
		fe = fg
		goto c0
	}
	cX = ff
	bF = fg
c1:
	fi = *(*int32)(unsafe.Add(a, uint32(i)+424))
	if fi != 0 {
		goto c2
	}
	bG = i + 416
	cY = i + 420
c3:
	fk = 18698356
	fl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if fl == 0 {
		c5 = bG
		c6 = ae
		c7 = fk
		c8 = cX
		c9 = cY
		goto q
	}
	fm = bG
	fn = ae
	fo = cX
	fp = fl
	fq = cY
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(fq)))
	il = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if bF != il {
		c2 = fm
		c3 = fn
		c4 = fo
		goto A
	}
	im = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	a7 = im
	cZ = c
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if c0 == bH {
		goto c6
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[43]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[43]))))
	in = base.B2i32(c1 != fr)
	if c1 != fr {
		c2 = a7
		c3 = c1
		c4 = in
		goto A
	}
c7:
	fs = 1
	a7 = a7 + fs
	cZ = cZ + fs
	goto c5
cZ:
	cX = at
	bF = 0
	goto c1
c2:
	ij = *(*int32)(unsafe.Add(a, uint32(i)+412))
	ik = base.I32_rem_u_s(bF, ij)
	fj = fi + ik<<3
	bG = fj
	cY = fj + 4
	goto c3
q:
	io = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	da = c5
	db = c6
	bI = io
	dc = c8
	I = bF
	J = c9
	goto al
c8:
	c5 = c2
	c6 = c3
	c7 = fk
	c8 = c4
	c9 = aQ
	goto q
A:
	ft = fp - 1
	if ft != 0 {
		fm = c2
		fn = c3
		fo = c4
		fp = ft
		fq = aQ
		goto c4
	}
	goto c8
c6:
	if bH != 0 {
		goto c7
	}
	c5 = a7
	c6 = bH
	c7 = aQ
	c8 = c0
	c9 = aQ
	goto q
am:
	if bI != 0 {
		dF = da
		dG = db
		E = bI
		b6 = dc
		goto w
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = iq
	am = 0
	goto an
ao:
	if au == 0 {
		goto c9
	}
	if au&223 != 80 {
		goto da
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dd == 0 {
		goto db
	}
	if dd&223 != 82 {
		goto dc
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if de == 0 {
		goto dd
	}
	if de&223 != 65 {
		goto de
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if df == 0 {
		goto df
	}
	if df&223 != 71 {
		goto dg
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dg == 0 {
		goto dh
	}
	if dg&223 != 77 {
		goto di
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dh == 0 {
		goto dj
	}
	fu = base.B2i32(dh&223 == 65)
	if fu == 0 {
		goto dk
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if a8 == 0 {
		goto dl
	}
	is = base.B2i32(a8 == 95)
	if a8 == 95 {
		fw = a8
		fx = is
		fy = fu
		goto dm
	}
	aC = a8 + 17924256
	aD = 16912084
e:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	ai = aD
	an = it
c:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+uint32(_consts[43]))))
	fv = base.B2i32(bJ != an)
	if bJ != an {
		bT = au
		fK = ai
		fL = fv
		fM = bJ
		goto au
	}
	fw = ai
	fx = fv
	fy = bJ
dm:
	bK = fw
	di = fx
	bL = fy
	goto ap
c9:
	ai = 16912078
	an = am
	goto c
da:
	aC = au + 17924256
	aD = 16912078
	goto e
db:
	ai = 16912079
	an = am
	goto c
dc:
	aC = dd + 17924256
	aD = 16912079
	goto e
dd:
	ai = 16912080
	an = am
	goto c
de:
	aC = de + 17924256
	aD = 16912080
	goto e
df:
	ai = 16912081
	an = am
	goto c
dg:
	aC = df + 17924256
	aD = 16912081
	goto e
dh:
	ai = 16912082
	an = am
	goto c
di:
	aC = dg + 17924256
	aD = 16912082
	goto e
dj:
	ai = 16912083
	an = am
	goto c
dk:
	aC = dh + 17924256
	aD = 16912083
	goto e
dl:
	ai = 16912084
	an = am
	goto c
aq:
	iw = m.G1
	if iw == 2 {
		goto dn
	}
	dj = i
	bN = c
	fz = O
	fA = O
do:
	iF = m.G1
	if iF == 2 {
		goto dp
	}
	fB = O
dq:
	iM = m.G1
	if iM != 0 {
		goto dr
	}
	fC = 65
ds:
	iN = m.G1
	if iN == 0 {
		goto dt
	}
	dr = fz
	ds = fA
du:
	iT = m.G1
	fF = 0
	if base.B2i32(iT == fF)|base.B2i32(fB == fF) != 0 {
		goto dv
	}
	fH = dr
dw:
	fI = fH
dx:
	iW = m.G1
	if iW == 0 {
		dt = fI
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i6 = m.G1
	if i6 == 1 {
		n = e
		o = l
		p = c
		q = h
		r = au
		s = bK
		t = di
		u = bL
		v = i
		w = I
		x = J
		y = d
		A = G
		z = 2
		goto a
	}
	bS = dt
	goto ar
dn:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 16
	iA = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(bM)))
	iC = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	dj = iB
	bN = iE
	fz = iC
	fA = iD
	goto do
dy:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = fG
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dj
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ds
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	dt = 0
	goto r
dp:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	fB = iL
	goto dq
dr:
	fC = O
	goto ds
dt:
	dk = fC
	dl = O
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(uint32(dk+dl) >> 1)
	dn = dm << 4
	iO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[44])))
	bO = 0
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bN+bO+7))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bO+iO))))
	if do == fD {
		goto dB
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(do)+uint32(_consts[43]))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[43]))))
	bP = iQ - iR
	if bP != 0 {
		goto dC
	}
dD:
	bO = bO + 1
	goto dA
dE:
	dr = fE
	ds = dn + 17929440
	goto du
dC:
	bQ = 0
	iS = base.B2i32(bP < bQ)
	if bP < bQ {
		goto dF
	}
	dp = dm + 1
dG:
	if bP < bQ {
		goto dH
	}
	dq = dk
dI:
	if dp <= dq {
		dk = dq
		dl = dp
		goto dz
	}
	fI = bQ
	goto dx
dB:
	if do != 0 {
		goto dD
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[45]))))
	fE = iP & 48
	if fE != 0 {
		goto dE
	}
	dt = 0
	goto r
dF:
	dp = dl
	goto dG
dH:
	dq = dm - 1
	goto dI
dv:
	fG = 0
	m.StepsLeft = b - 1
	iU = Fn1867(m, dj, bN, 17929332, ds, fG)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto dy
	}
	fH = iU
	goto dw
as:
	if bS != 0 {
		dF = au
		dG = bK
		E = bS
		b6 = bL
		goto w
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fJ = i8
	goto at
av:
	a9 = 0
	bU = bT & 255
	if bU == a9 {
		goto dJ
	}
	if bT&223 != 74 {
		goto dK
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if du == 0 {
		goto dL
	}
	if du&223 != 83 {
		goto dM
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dv == 0 {
		goto dN
	}
	fN = base.B2i32(dv&223 == 79)
	if fN == 0 {
		goto dO
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ba == 0 {
		goto dP
	}
	ja = base.B2i32(ba&223 == 78)
	if ba&223 == 78 {
		fP = ba
		fQ = ja
		fR = fN
		goto dQ
	}
	bV = ba + 17924256
	bW = 16837732
s:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	aE = bW
	aR = jb
g:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+uint32(_consts[43]))))
	fO = base.B2i32(bX != aR)
	if bX != aR {
		N = e
		P = l
		S = c
		T = h
		U = aE
		V = bU
		W = fO
		X = bX
		Y = i
		Z = g
		aa = I
		ab = J
		Q = d
		ad = G
		goto b
	}
	fP = aE
	fQ = fO
	fR = bX
dQ:
	bY = fP
	bZ = bU
	dw = fQ
	dx = fR
	goto aw
dJ:
	aE = 16837729
	aR = a9
	goto g
dK:
	bV = bU + 17924256
	bW = 16837729
	goto s
dL:
	aE = 16837730
	aR = a9
	goto g
dM:
	bV = du + 17924256
	bW = 16837730
	goto s
dN:
	aE = 16837731
	aR = a9
	goto g
dO:
	bV = dv + 17924256
	bW = 16837731
	goto s
dP:
	aE = 16837732
	aR = a9
	goto g
ax:
	fS = 0
	je = m.G1
	if je == 2 {
		goto dR
	}
	b0 = i
	fU = fS
dS:
	jl = m.G1
	if jl == 2 {
		goto dT
	}
	fV = fS
dU:
	js = m.G1
	if js == 0 {
		goto dV
	}
	dC = fU
dW:
	jB = m.G1
	f0 = 0
	if base.B2i32(jB == f0)|base.B2i32(fV == f0) != 0 {
		goto dX
	}
	f1 = b0
dY:
	jE = m.G1
	if jE == 0 {
		dE = f1
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jO = m.G1
	if jO == 1 {
		n = e
		o = l
		p = c
		q = h
		r = bY
		s = bZ
		t = dw
		u = dx
		v = i
		w = I
		x = J
		y = d
		A = G
		z = 3
		goto a
	}
	bb = dE
	goto ay
dR:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 8
	ji = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(fT)))
	jk = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	b0 = jj
	fU = jk
	goto dS
dZ:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = dD
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = b0
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = dC
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 8
	dE = 0
	goto t
dT:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	fV = jr
	goto dU
dV:
	b1 = 0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[46]))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b1+c))))
	if dy == fW {
		goto d1
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[43]))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[43]))))
	if jt == ju {
		goto B
	}
	b2 = 0
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[47]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b2+c))))
	if dz != fX {
		goto d3
	}
	if dz == 0 {
		goto d4
	}
d5:
	b2 = b2 + 1
	goto d2
h:
	dC = b5
	goto dW
B:
	b1 = b1 + 1
	goto d0
d1:
	if dy != 0 {
		goto B
	}
	b5 = 16857946
	goto h
d6:
	b3 = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[48]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b3+c))))
	if dA != fY {
		goto d8
	}
	if dA == 0 {
		goto d9
	}
ea:
	b3 = b3 + 1
	goto d7
d4:
	b5 = 16884687
	goto h
d3:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[43]))))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[43]))))
	if jv == jw {
		goto d5
	}
	goto d6
eb:
	b4 = 0
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[49]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b4+c))))
	if dB != fZ {
		goto ed
	}
	if dB == 0 {
		goto ee
	}
ef:
	b4 = b4 + 1
	goto ec
d9:
	b5 = 16857979
	goto h
d8:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+uint32(_consts[43]))))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[43]))))
	if jx == jy {
		goto ea
	}
	goto eb
ee:
	b5 = 16884751
	goto h
ed:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[43]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[43]))))
	if jz == jA {
		goto ef
	}
	dE = 0
	goto t
dX:
	dD = 0
	m.StepsLeft = b - 1
	jC = Fn1867(m, b0, dC, 18684004, dD, dD)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto dZ
	}
	f1 = jC
	goto dY
az:
	f3 = base.B2i32(bb == 0)
	if bb == 0 {
		N = e
		P = l
		S = c
		T = h
		U = bY
		V = bZ
		W = bb
		X = f3
		Y = i
		Z = g
		aa = I
		ab = J
		Q = d
		ad = G
		goto b
	}
	f4 = f3
	goto aA
aB:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if f5 != 0 {
		aH = f5
		aI = d
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 != 0 {
		goto eg
	}
eh:
	k = dH
	b9 = b8
	bc = base.B2i32(dH == 0)
	B = b7
	goto aC
eg:
	jR = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if b8 != jR {
		N = e
		P = l
		S = c
		T = h
		U = dH
		V = b8
		W = E
		X = b6
		Y = b7
		Z = g
		aa = I
		ab = J
		Q = d
		ad = G
		goto b
	}
	goto eh
aD:
	f6 = jS
	goto aE
aF:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(g == 4) != 0 {
		goto ei
	}
	dI = b9
ej:
	jW = m.G1
	if jW == 0 {
		bf = dI
		gb = bc
		eE = G
		goto a1
	}
	ca = dI
	goto aG
ei:
	m.StepsLeft = b - 1
	jU = Fn1677(m, k, 80)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = b9
		t = E
		u = bc
		v = B
		w = I
		x = J
		y = d
		A = G
		z = 4
		goto a
	}
	dI = jU
	goto ej
aH:
	jY = *(*int32)(unsafe.Add(a, _consts[39]))
	cb = base.B2i32(jY == 0)
	goto aI
aJ:
	if cb != 0 {
		dL = ca
		f9 = cb
		eD = G
		goto aW
	}
	j0 = *(*int32)(unsafe.Add(a, _consts[50]))
	bd = j0
	goto aK
aL:
	m.StepsLeft = b - 1
	j2 = m.T0[bd].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = ca
		t = E
		u = bd
		v = B
		w = I
		x = J
		y = d
		A = G
		z = 5
		goto a
	}
	aS = j2
	goto aM
aN:
	j5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(j5) <= 79 {
		goto ek
	}
el:
	eC = *(*int64)(unsafe.Add(a, _consts[52]))
	if eC <= 0 {
		cN = eC
		goto u
	}
	hl = base.I64_extend_i32_s(aS)
	a3 = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	if eC-hl <= a3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	cN = a3
u:
	j6 = *(*int32)(unsafe.Add(a, _consts[54]))
	be = j6
	aJ = cN
	goto aO
ek:
	*(*int32)(unsafe.Add(a, _consts[51])) = 80
	goto el
em:
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
	hm = *(*int64)(unsafe.Add(a, _consts[55]))
	if hm == 0 {
		cN = a3
		goto u
	}
	if a3 < hm-hl {
		cN = a3
		goto u
	}
	N = e
	P = l
	S = c
	T = h
	U = k
	V = aS
	W = E
	X = bd
	Y = B
	Z = g
	aa = I
	ab = J
	Q = d
	ad = a3
	goto b
aP:
	m.StepsLeft = b - 1
	j8 = m.T0[be].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = aS
		t = E
		u = be
		v = B
		w = I
		x = J
		y = d
		A = aJ
		z = 6
		goto a
	}
	av = j8
	goto aQ
aR:
	if av == 0 {
		N = e
		P = l
		S = c
		T = h
		U = k
		V = av
		W = E
		X = be
		Y = B
		Z = g
		aa = I
		ab = J
		Q = d
		ad = aJ
		goto b
	}
	kb = *(*int32)(unsafe.Add(a, _consts[37]))
	cc = kb
	goto aS
aT:
	m.StepsLeft = b - 1
	kd = m.T0[cc].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = av
		t = E
		u = cc
		v = B
		w = I
		x = J
		y = d
		A = aJ
		z = 7
		goto a
	}
	dJ = kd
	goto aU
aV:
	kg = 18697960
	kh = *(*int32)(unsafe.Add(a, _consts[40]))
	dK = kh + dJ
	*(*int32)(unsafe.Add(a, _consts[40])) = dK
	ki = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(ki) < uint32(dK) {
		goto en
	}
eo:
	kj = 18697996
	kk = *(*int32)(unsafe.Add(a, _consts[41]))
	aT = kk + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = aT
	f7 = *(*int32)(unsafe.Add(a, _consts[57]))
	f8 = base.B2i32(uint32(aT) <= uint32(f7))
	if uint32(aT) <= uint32(f7) {
		f = av
		dM = aT
		ce = f8
		cO = aJ
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = aT
	f = av
	dM = aT
	ce = f8
	cO = aJ
	goto x
en:
	*(*int32)(unsafe.Add(a, _consts[56])) = dK
	goto eo
aX:
	km = *(*int32)(unsafe.Add(a, _consts[54]))
	cd = km
	goto aY
aZ:
	m.StepsLeft = b - 1
	ko = m.T0[cd].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = dL
		t = E
		u = cd
		v = B
		w = I
		x = J
		y = d
		A = eD
		z = 8
		goto a
	}
	ga = ko
	goto a0
a2:
	gc = base.B2i32(bf == 0)
	if bf == 0 {
		N = e
		P = l
		S = c
		T = h
		U = k
		V = bf
		W = E
		X = gc
		Y = B
		Z = g
		aa = I
		ab = J
		Q = d
		ad = eE
		goto b
	}
	gd = gc
	goto a3
a4:
	ge = 0
	base.MemoryFill(m, f, ge, int32(80))
	gf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cf = base.B2i32(gf == ge)
	C = gf
	goto a5
a6:
	if cf != 0 {
		ao = cf
		ap = ce
		as = cO
		goto bi
	}
	if C&3 == 0 {
		aU = C
		goto i
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if kt == 0 {
		goto ep
	}
	cg = C + 1
	if cg&3 == 0 {
		aU = cg
		goto i
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if ku == 0 {
		bg = cg
		goto j
	}
	ch = C + 2
	if ch&3 == 0 {
		aU = ch
		goto i
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if kv == 0 {
		bg = ch
		goto j
	}
	gg = 3
	ci = C + gg
	if ci&gg == 0 {
		aU = ci
		goto i
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if kw == 0 {
		bg = ci
		goto j
	}
	dN = C + 4
	if dN&3 != 0 {
		bg = dN
		goto j
	}
	aU = dN
i:
	gh = aU - 5
	gi = aU - 4
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = 4
	gk = gh + gj
	dO = gi + gj
	gl = *(*int32)(unsafe.Add(a, uint32(dO)))
	gm = -2139062144
	if (16843008-gl|gl)&gm == gm {
		gh = gk
		gi = dO
		goto eq
	}
	gn = gk
	dP = dO
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = 1
	gq = gn + gp
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if kx != 0 {
		gn = gq
		dP = dP + gp
		goto er
	}
	bg = gq
j:
	gr = bg - C
es:
	gs = gr + 1
	bh = base.B2i32(k == 0)
	bi = gs
	aK = base.I64_extend_i32_u(gs)
	goto a7
ep:
	gr = 0
	goto es
a8:
	gt = ky
	goto a9
ba:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(g == 9) != 0 {
		goto et
	}
	dQ = bh
eu:
	kC = m.G1
	if kC == 0 {
		cj = dQ
		goto be
	}
	dR = dQ
	goto bb
et:
	m.StepsLeft = b - 1
	kA = Fn1677(m, k, aK)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = f
		t = E
		u = bh
		v = B
		w = C
		x = bi
		y = d
		A = aK
		z = 9
		goto a
	}
	dQ = kA
	goto eu
bc:
	m.StepsLeft = b - 1
	kE = Fn1662(m, aK)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = f
		t = E
		u = dR
		v = B
		w = C
		x = bi
		y = d
		A = aK
		z = 10
		goto a
	}
	gu = kE
	goto bd
bf:
	gv = kG
	goto bg
bj:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = gw
	aV = base.B2i32(k == gw)
	goto bk
bl:
	if aV != 0 {
		dS = aV
		goto y
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(kJ) <= uint32(f) {
		goto ev
	}
	kK = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(kK) <= uint32(f) {
		goto ew
	}
	kM = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if !(uint32(f) < uint32(kM)) {
		kN = *(*int32)(unsafe.Add(a, uint32(k)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = kN
		*(*int32)(unsafe.Add(a, uint32(k)+360)) = f
		N = e
		P = l
		S = c
		T = h
		U = k
		V = f
		W = aV
		X = ao
		Y = B
		Z = g
		aa = C
		ab = ap
		Q = d
		ad = as
		goto b
	}
ev:
	gx = *(*int32)(unsafe.Add(a, uint32(k)+552))
	gy = base.B2i32(gx == 0)
	if gx == 0 {
		dS = gy
		goto y
	}
	ck = gy
	goto bm
ew:
	kL = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = kL
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = f
	N = e
	P = l
	S = c
	T = h
	U = k
	V = f
	W = aV
	X = ao
	Y = B
	Z = g
	aa = C
	ab = ap
	Q = d
	ad = as
	goto b
bn:
	m.StepsLeft = b - 1
	Fn1656(m, k, f)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = f
		t = ck
		u = ao
		v = B
		w = C
		x = ap
		y = d
		A = as
		z = 11
		goto a
	}
	goto bo
bp:
	kS = *(*int32)(unsafe.Add(a, _consts[39]))
	cl = base.B2i32(kS == 0)
	goto bq
br:
	if cl != 0 {
		cn = k
		gB = cl
		goto bx
	}
	kU = *(*int32)(unsafe.Add(a, _consts[37]))
	cm = kU
	goto bs
bt:
	m.StepsLeft = b - 1
	kW = m.T0[cm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		n = e
		o = l
		p = c
		q = h
		r = k
		s = f
		t = cm
		u = ao
		v = B
		w = C
		x = ap
		y = d
		A = as
		z = 12
		goto a
	}
	dT = kW
	goto bu
bv:
	kZ = 18697960
	k0 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = k0 - dT
	k1 = 18697996
	k2 = *(*int32)(unsafe.Add(a, _consts[41]))
	gz = k2 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = gz
	gA = gz
	goto bw
by:
	k4 = *(*int32)(unsafe.Add(a, _consts[42]))
	bj = k4
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		n = e
		o = l
		p = c
		q = h
		r = cn
		s = f
		t = bj
		u = ao
		v = B
		w = C
		x = ap
		y = d
		A = as
		z = 13
		goto a
	}
	goto bB
bC:
	if L != 0 {
		goto ex
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+43)) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = gC
	k9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(k9)
	la = *(*int32)(unsafe.Add(a, uint32(j)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(la)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = lc | 32768
	if K&3 == 0 {
		aW = K
		goto k
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ld == 0 {
		goto ez
	}
	co = K + 1
	if co&3 == 0 {
		aW = co
		goto k
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if le == 0 {
		bk = co
		goto l
	}
	cp = K + 2
	if cp&3 == 0 {
		aW = cp
		goto k
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if lf == 0 {
		bk = cp
		goto l
	}
	gD = 3
	cq = K + gD
	if cq&gD == 0 {
		aW = cq
		goto k
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if lg == 0 {
		bk = cq
		goto l
	}
	dU = K + 4
	if dU&3 != 0 {
		bk = dU
		goto l
	}
	aW = dU
k:
	gE = aW - 5
	gF = aW - 4
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = 4
	gH = gE + gG
	dV = gF + gG
	gI = *(*int32)(unsafe.Add(a, uint32(dV)))
	gJ = -2139062144
	if (16843008-gI|gI)&gJ == gJ {
		gE = gH
		gF = dV
		goto eA
	}
	gK = gH
	dW = dV
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = 1
	gM = gK + gL
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if lh != 0 {
		gK = gM
		dW = dW + gL
		goto eB
	}
	bk = gM
l:
	dX = bk - K
eC:
	gN = dX + 1
	dY = dX
	aq = gN
	aL = base.I64_extend_i32_u(gN)
	goto bD
ex:
	base.MemoryCopy(m, K, C, L)
	goto ey
ez:
	dX = 0
	goto eC
bE:
	m.StepsLeft = b - 1
	lj = Fn1677(m, j, aL)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		n = e
		o = dY
		p = aq
		q = h
		r = j
		s = f
		t = F
		u = K
		v = B
		w = C
		x = L
		y = d
		A = aL
		z = 14
		goto a
	}
	aw = lj
	goto bF
bG:
	lm = base.B2i32(aw == 0)
	if aw == 0 {
		dZ = lm
		goto C
	}
	gO = base.B2i32(aq == 0)
	if aq == 0 {
		dZ = gO
		goto C
	}
	base.MemoryCopy(m, aw, K, aq)
	dZ = gO
C:
	cr = dZ
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1846(m, e, f, aw)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		n = e
		o = cr
		p = aq
		q = h
		r = j
		s = f
		t = F
		u = K
		v = B
		w = aw
		x = L
		y = d
		A = aL
		z = 15
		goto a
	}
	goto bJ
bK:
	aX = K
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1846(m, e, f, 0)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		n = e
		o = cr
		p = aq
		q = h
		r = j
		s = f
		t = F
		u = aX
		v = B
		w = aw
		x = L
		y = d
		A = aL
		z = 16
		goto a
	}
	goto bN
bO:
	gP = *(*int32)(unsafe.Add(a, uint32(f)))
	cs = base.B2i32(gP == 0)
	D = gP
	goto bP
bQ:
	if cs != 0 {
		cw = cs
		cx = aq
		aj = h
		ah = aX
		ak = aL
		goto z
	}
	if D&3 == 0 {
		aY = D
		goto m
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if lu == 0 {
		goto eD
	}
	ct = D + 1
	if ct&3 == 0 {
		aY = ct
		goto m
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if lv == 0 {
		bl = ct
		goto n
	}
	cu = D + 2
	if cu&3 == 0 {
		aY = cu
		goto m
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if lw == 0 {
		bl = cu
		goto n
	}
	gQ = 3
	cv = D + gQ
	if cv&gQ == 0 {
		aY = cv
		goto m
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if lx == 0 {
		bl = cv
		goto n
	}
	d0 = D + 4
	if d0&3 != 0 {
		bl = d0
		goto n
	}
	aY = d0
m:
	gR = aY - 5
	gS = aY - 4
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = 4
	gU = gR + gT
	d1 = gS + gT
	gV = *(*int32)(unsafe.Add(a, uint32(d1)))
	gW = -2139062144
	if (16843008-gV|gV)&gW == gW {
		gR = gU
		gS = d1
		goto eE
	}
	gX = gU
	d2 = d1
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = 1
	gZ = gX + gY
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if ly != 0 {
		gX = gZ
		d2 = d2 + gY
		goto eF
	}
	bl = gZ
n:
	d3 = bl - D
eG:
	g0 = d3 + 1
	d4 = d3
	aZ = g0
	bt = base.I64_extend_i32_u(g0)
	goto bR
eD:
	d3 = 0
	goto eG
bS:
	m.StepsLeft = b - 1
	lA = Fn1677(m, j, bt)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		n = e
		o = d4
		p = aZ
		q = h
		r = j
		s = f
		t = F
		u = aX
		v = B
		w = D
		x = L
		y = d
		A = bt
		z = 17
		goto a
	}
	aF = lA
	goto bT
bU:
	lD = base.B2i32(aF == 0)
	if aF == 0 {
		cw = lD
		cx = aZ
		aj = aF
		ah = aX
		ak = bt
		goto z
	}
	g1 = 0
	g2 = base.B2i32(aZ == g1)
	if g2 == g1 {
		goto eH
	}
eI:
	g3 = g2
	g4 = aF
	goto bV
eH:
	base.MemoryCopy(m, aF, D, aZ)
	goto eI
bW:
	m.StepsLeft = b - 1
	Fn1846(m, e, f, ah)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		n = e
		o = cw
		p = cx
		q = aj
		r = j
		s = f
		t = F
		u = ah
		v = B
		w = D
		x = L
		y = d
		A = ak
		z = 18
		goto a
	}
	goto bX
bY:
	lH = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = lH + 1
	lI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cy = lI
	ar = d + 44
	goto bZ
b0:
	m.StepsLeft = b - 1
	lK = Fn1847(m, j, f, F, cy, ar)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		n = e
		o = cy
		p = ar
		q = aj
		r = j
		s = f
		t = F
		u = ah
		v = B
		w = D
		x = L
		y = d
		A = ak
		z = 19
		goto a
	}
	af = lK
	goto b1
b2:
	lN = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = lN - 1
	if af != 0 {
		g5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = g5
		ax = d + 32
		H = g5
		goto b3
	}
	lO = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aH = lO
	aI = d
	goto d
b4:
	m.StepsLeft = b - 1
	Fn1718(m, e, 16819530, ax)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		n = e
		o = ax
		p = ar
		q = aj
		r = j
		s = H
		t = F
		u = ah
		v = af
		w = D
		x = L
		y = d
		A = ak
		z = 20
		goto a
	}
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	cz = base.B2i32(H == 0)
	goto b7
b8:
	if cz != 0 {
		bn = cz
		bo = af
		goto f
	}
	lT = *(*int32)(unsafe.Add(a, uint32(j)+380))
	if uint32(lT) <= uint32(H) {
		goto eJ
	}
	lU = *(*int32)(unsafe.Add(a, uint32(j)+372))
	if uint32(lU) <= uint32(H) {
		goto eK
	}
	lV = *(*int32)(unsafe.Add(a, uint32(j)+376))
	if !(uint32(H) < uint32(lV)) {
		g7 = *(*int32)(unsafe.Add(a, uint32(j)+360))
		*(*int32)(unsafe.Add(a, uint32(H))) = g7
		*(*int32)(unsafe.Add(a, uint32(j)+360)) = H
		bn = g7
		bo = af
		goto f
	}
eJ:
	lW = *(*int32)(unsafe.Add(a, uint32(j)+552))
	bm = base.B2i32(lW == 0)
	goto b9
eK:
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+368))
	*(*int32)(unsafe.Add(a, uint32(H))) = g6
	*(*int32)(unsafe.Add(a, uint32(j)+368)) = H
	bn = g6
	bo = af
	goto f
ca:
	g8 = lX
	goto cb
cc:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(g == 21) != 0 {
		goto eL
	}
eM:
	l4 = m.G1
	if l4 == 0 {
		bn = bm
		bo = af
		goto f
	}
	goto cd
eL:
	m.StepsLeft = b - 1
	Fn1656(m, j, H)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		n = bm
		o = ax
		p = ar
		q = aj
		r = j
		s = H
		t = F
		u = ah
		v = af
		w = D
		x = L
		y = d
		A = ak
		z = 21
		goto a
	}
	goto eM
ce:
	l6 = *(*int32)(unsafe.Add(a, _consts[39]))
	cA = base.B2i32(l6 == 0)
	goto cf
cg:
	if cA != 0 {
		hb = cA
		d6 = af
		goto cm
	}
	l8 = *(*int32)(unsafe.Add(a, _consts[37]))
	cB = l8
	goto ch
ci:
	m.StepsLeft = b - 1
	ma = m.T0[cB].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		n = cB
		o = ax
		p = ar
		q = aj
		r = j
		s = H
		t = F
		u = ah
		v = af
		w = D
		x = L
		y = d
		A = ak
		z = 22
		goto a
	}
	d5 = ma
	goto cj
ck:
	md = 18697960
	me = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = me - d5
	mf = 18697996
	mg = *(*int32)(unsafe.Add(a, _consts[41]))
	g9 = mg - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = g9
	ha = g9
	goto cl
cn:
	mi = *(*int32)(unsafe.Add(a, _consts[42]))
	cC = mi
	goto co
cp:
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		n = cC
		o = ax
		p = ar
		q = aj
		r = j
		s = H
		t = F
		u = ah
		v = d6
		w = D
		x = L
		y = d
		A = ak
		z = 23
		goto a
	}
	goto cq
cr:
	cD = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cD == 0 {
		cL = j
		cM = d
		goto p
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	*(*int32)(unsafe.Add(a, uint32(cD)+28)) = mm | 16384
	mn = *(*int32)(unsafe.Add(a, uint32(j)+552))
	d7 = mn
	a0 = cD
	goto cs
ct:
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	cE = d8 - 1
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = cE
	if cE != 0 {
		hc = d8
		hd = cE
		goto cx
	}
	d9 = d8
	ea = cE
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn1653(m, j, a0)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		n = d9
		o = ax
		p = ar
		q = aj
		r = j
		s = ea
		t = F
		u = ah
		v = a0
		w = D
		x = L
		y = d
		A = ak
		z = 24
		goto a
	}
	goto cw
cy:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = he
	aH = he
	aI = d
	goto d
cA:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+43)))
	if mt != 1 {
		aH = a1
		aI = bp
		goto d
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+22)))
	if mu&4 == 0 {
		aH = a1
		aI = bp
		goto d
	}
	bq = cF
	eu = eb
	br = ec
	bs = ed
	hh = a1
	ev = ee
	ew = ef
	ex = eg
	ey = eh
	ez = ei
	eA = ej
	eB = ek
	ag = bp
	eH = eF
	goto cE
cB:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cH
	mw = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	*(*int32)(unsafe.Add(a, uint32(a2)+40)) = mw + 1
	cL = cG
	cM = cI
	goto p
cC:
	hf = 0
	if 1 < uint32(P) {
		aH = hf
		aI = Q
		goto d
	}
	my = int32(*(*uint16)(unsafe.Add(a, uint32(N)+27)))
	mz = my | 256
	*(*uint16)(unsafe.Add(a, uint32(N)+27)) = uint16(mz)
	hg = hf
	goto cD
cF:
	if eu&1 != 0 {
		goto eN
	}
	hi = 16880570
eO:
	cJ = base.B2i32(bs == 0)
	aG = hi
	goto cG
eN:
	hi = 16783794
	goto eO
cH:
	if cJ != 0 {
		hj = cJ
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aG
	cK = ag + 16
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1718(m, bq, 16812075, cK)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		n = bq
		o = cK
		p = br
		q = bs
		r = aG
		s = ev
		t = ew
		u = ex
		v = ey
		w = eA
		x = eB
		y = ag
		A = eH
		z = 25
		goto a
	}
	goto cK
cM:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn1718(m, bq, 16815937, ag)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		n = bq
		o = hj
		p = br
		q = bs
		r = aG
		s = ev
		t = ew
		u = ex
		v = ey
		w = eA
		x = eB
		y = ag
		A = eH
		z = 26
		goto a
	}
	goto cP
cQ:
	hk = cL
	goto cR
cS:
	m.G0 = aI + 48
	m.StepsLeft = b
	return aH
}
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, fZ, f0, f1, f2, f3, G, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var u, e, H, s, dv, a8, dw, cs, ct, gd, ge, gf, gg, gh, gi, gj int32
	var f, gk, gl, a9, cu, gm, ba, d, gn, dx, gp, dy, gq, gr, bb, gs int32
	var dz, dA, gt, dB, gu, gv, bc, gw, dC, cv, dD, dE, gx, bd, be, v int32
	var t, g, gy, gz, bf, gA, gB, dF, gC, ag, gD, gE, gF, bg, gG, gH int32
	var gI, O, gJ, gK, bh, gL, gM, gN, cw, gO, gP, gQ, cx, gR, gS, gT int32
	var ax, gU, dG, ay, gV, gW, bi, gX, gY, gZ, az, g0, b, bj, g1, dH int32
	var g2, g3, cy, g4, g5, dI, cz, g6, dJ, g7, g8, cA, g9, ha, hb, cB int32
	var hc, hd, he, cC, hf, dK, hg, hh, cD, hi, dL, hj, hk, dM, hl, hm int32
	var bk, hn, bl, ho, aA, bm, hp, hq, hr, bn, dN, hs, dO, ah, bo, P int32
	var E, ht, hu, hv, aB, hw, bp, dP, dQ, hx, hy, cE, hz, bq, dR, cF int32
	var cG, br, hA, hB, hC, cH, dS, bs, hD, aC, hE, dT, cI, dU, dV, dW int32
	var U, y, V, z, hF, cJ, dX, bt, Q, F, hG, hH, hI, hJ, hK, bu int32
	var hL, hM, bv, hN, hO, hP, cK, hQ, hR, hS, hT, hU, dY, dZ, d0, bw int32
	var hV, hW, aD, hX, hY, hZ, d1, d2, d3, d4, A, h0, h1, h2, h3, h4 int32
	var bx, ai, R, by, h5, h6, h7, W, h8, bz, h9, ia, cL, bA, aE, ib int32
	var ic, id, d5, d6, ie, ig, cM, d7, d8, cN, I, bB, ih, ii, ij, aF int32
	var ik, il, d9, cO, ea, im, in, eb, ec, ed, ee, ef, eg, eh, bC, io int32
	var ip, bD, cP, ei, iq, ir, ej, cQ, ek, el, em, en, cR, is, eo, ep int32
	var cS, it, iu, iv, S, iw, ix, X, iy, iz, eq, er, iA, aj, ak, iB int32
	var es, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, bE, iM, iN, iO, iP int32
	var w, et, cT, eu, iQ, iR, iS, iT, iU, iV, iW, aG, iX, ev, ew, cU int32
	var aH, iY, ex, ey, ez, iZ, i0, bF, i1, i2, i3, eA, i4, al, i5, i6 int32
	var eB, eC, i7, eD, i8, i9, bG, ja, jb, eE, eF, jc, jd, je, jf, jg int32
	var eG, jh, eH, cV, ji, jj, jk, eI, eJ, aI, jl, eK, jm, bH, bI, jn int32
	var jo, jp, jq, jr, js, bJ, jt, ju, jv, jw, jx, aJ, jy, jz, jA, jB int32
	var jC, cW, jD, jE, jF, am, eL, eM, jG, jH, jI, jJ, jK, jL, jM, cX int32
	var jN, jO, eN, aK, J, cY, jP, eO, eP, eQ, jQ, bK, bL, jR, eR, jS int32
	var jT, jU, eS, jV, jW, aL, bM, jX, jY, jZ, j0, eT, bN, j1, eU, j2 int32
	var j3, j4, j5, j6, j7, cZ, j8, j9, ka, eV, kb, bO, kc, eW, eX, eY int32
	var c0, aM, aN, c1, kd, ke, bP, kf, kg, kh, T, ki, bQ, eZ, e0, e1 int32
	var Y, Z, aa, ab, kj, e2, kk, bR, kl, km, kn, ko, kp, ac, kq, kr int32
	var ks, kt, ku, kv, kw, e3, e4, e5, e6, bS, e7, e8, kx, ky, kz, kA int32
	var kB, kC, kD, aO, kE, kF, e9, kG, c2, K, kH, fa, fb, aP, fc, c3 int32
	var bT, c4, kI, fd, kJ, kK, kL, aQ, c5, kM, aR, kN, fe, ff, kO, kP int32
	var aS, kQ, fg, c6, kR, fh, kS, kT, fi, fj, aT, kU, bU, kV, kW, bV int32
	var an, kX, kY, bW, kZ, k0, k1, c7, k2, k3, k4, k5, k6, fk, fl, fm int32
	var k7, k8, bX, k9, la, c8, bY, c9, lb, lc, bZ, b0, b1, b2, ld, le int32
	var lf, lg, lh, li, ad, lj, lk, ll, lm, ln, aU, lo, lp, lq, lr, ls int32
	var da, lt, lu, lv, ao, fn, fo, lw, lx, ly, lz, lA, lB, lC, db, lD int32
	var lE, fp, aV, L, dc, lF, fq, fr, fs, lG, b3, b4, lH, ft, lI, lJ int32
	var lK, fu, lL, lM, aW, b5, lN, lO, lP, lQ, fv, b6, lR, fw, lS, lT int32
	var lU, lV, lW, lX, dd, lY, lZ, l4, fx, l5, b7, l6, fy, ap, b8, b9 int32
	var ca, cb, l7, l8, l9, fz, fA, de, df, dg, ma, mb, mc, cc, cd, md int32
	var me, mf, fB, mg, aq, B, C, ar, D, mh, fC, ce, as, mi, mj, at int32
	var aX, mk, ml, mm, mn, mo, mp, dh, cf, mq, fD, mr, ms, aY, di, cg int32
	var ch, mt, mu, dj, dk, dl, dm, dn, mv, fE, fF, fG, do, fH, fI, fJ int32
	var fK, fL, fM, fN, mw, fO, aZ, a0, ci, a1, au, a2, a3, a4, a5, a6 int32
	var mx, dp, my, mz, mA, fP, dq, av, cj, ck, cl, aw, cm, ae, cn, co int32
	var mB, fQ, af, mC, mD, mE, mF, mG, cp, a7, mH, mI, cq, mJ, mK, mL int32
	var dr, mM, mN, mO, mP, mQ, fR, fS, fT, fU, mR, mS, ds, mT, mU, dt int32
	var du, mV, h, i, j, k, l, n, o, p, q, r, mW, mX, mY, mZ int32
	var m0, m1, N, m2, m3, m4 int32
	var fV, fW, fX, fY, m5, m6, m7, m8, m9, na, nb, nc, cr, nd, ne int64
	_, _, _, _, _, _, _, _ = gP, gS, hR, hT, k3, k5, mN, mP
	x = 0
	fZ = m.G1
	if fZ == 2 {
		goto G
	}
	u = l0
	e = l1
	H = l2
	s = l3
	dv = x
	a8 = x
	dw = x
	cs = x
	ct = x
H:
	gd = m.G1
	if gd == 2 {
		goto I
	}
	f = x
J:
	gk = m.G1
	if gk == 0 {
		goto K
	}
	ba = dv
	d = dw
L:
	gn = m.G1
	if ba != 0 {
		goto M
	}
	dx = 1
N:
	if dx != 0 {
		goto O
	}
	dA = a8
P:
	gt = m.G1
	if gt == 0 {
		goto Q
	}
	bd = H
	be = ba
	v = dA
	t = cs
	g = ct
R:
	gy = m.G1
	if gy == 0 {
		goto S
	}
	bf = bd
T:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	ag = bf
V:
	gD = m.G1
	if gD == 0 {
		goto W
	}
	bg = be
X:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 2) != 0 {
		goto Y
	}
	O = ag
Z:
	gJ = m.G1
	if gJ == 0 {
		goto aa
	}
	bh = bg
ab:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 3) != 0 {
		goto ac
	}
	cw = bh
ad:
	gO = m.G1
	if gO == 0 {
		goto ae
	}
	dG = O
	ay = cw
af:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
	bi = dG
ah:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	az = bi
aj:
	g0 = m.G1
	if g0 == 0 {
		goto ak
	}
	b = az
	bj = ay
g:
	g1 = m.G1
	if g1 == 0 {
		goto al
	}
	cz = bj
am:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 5) != 0 {
		goto an
	}
	cA = cz
ao:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 6) != 0 {
		goto ap
	}
	cB = cA
aq:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 7) != 0 {
		goto ar
	}
	cC = cB
as:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
	cD = cC
au:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 9) != 0 {
		goto av
	}
	dM = cD
aw:
	hl = m.G1
	if hl == 0 {
		goto ax
	}
	bk = dM
ay:
	hn = m.G1
	if hn == 0 {
		goto az
	}
	bl = bk
aA:
	ho = m.G1
	if ho == 0 {
		goto aB
	}
	aA = u
	bm = bl
aC:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
aE:
	hr = m.G1
	if hr == 0 {
		U = aA
		y = bm
		V = v
		z = t
		goto c
	}
	bn = aA
	dN = bm
aF:
	hs = m.G1
	if hs == 0 {
		goto aG
	}
	ah = bn
	bo = dN
	P = v
	E = t
aH:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(f == 11) != 0 {
		goto aI
	}
	aB = bo
aJ:
	hw = m.G1
	if hw == 0 {
		goto aK
	}
	cF = ah
	cG = aB
	br = P
aL:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	hC = m.G1
	if hC == 0 {
		goto aO
	}
	dU = cF
	dV = cG
	dW = br
aP:
	U = dU
	y = dV
	V = dW
	z = E
c:
	hF = m.G1
	if hF == 0 {
		goto aQ
	}
	bt = U
	Q = s
	F = V
aR:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 13) != 0 {
		goto aS
	}
aT:
	hI = m.G1
	if hI == 0 {
		goto aU
	}
	bu = bt
aV:
	hL = m.G1
	if hL == 0 {
		goto aW
	}
	bv = bu
aX:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(f == 14) != 0 {
		goto aY
	}
	cK = y
aZ:
	hQ = m.G1
	if hQ == 0 {
		goto a0
	}
	dZ = bv
a1:
	d0 = dZ
	bw = cK
a2:
	hV = m.G1
	if hV == 0 {
		goto a3
	}
	aD = d0
a4:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 15) != 0 {
		goto a5
	}
a6:
	hZ = m.G1
	if hZ == 0 {
		aq = aD
		B = Q
		C = bw
		ar = F
		D = z
		goto d
	}
	d1 = aD
	d2 = Q
	d3 = bw
	d4 = F
	A = z
a7:
	h0 = m.G1
	if h0 == 0 {
		goto a8
	}
	bx = d1
	ai = d2
	R = d3
	by = d4
a9:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 16) != 0 {
		goto ba
	}
	W = by
bb:
	h8 = m.G1
	if h8 != 0 {
		goto bc
	}
	bz = base.B2i32(W == 0)
bd:
	h9 = m.G1
	if h9 == 0 {
		goto be
	}
	bA = bz
	aE = W
bf:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 17) != 0 {
		goto bg
	}
bh:
	id = m.G1
	if id == 0 {
		aq = bA
		B = ai
		C = R
		ar = aE
		D = A
		goto d
	}
	d5 = bA
	d6 = aE
bi:
	ie = m.G1
	if ie == 0 {
		goto bj
	}
	cN = d5
	I = ai
	bB = d6
bk:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 18) != 0 {
		goto bl
	}
	aF = bB
bm:
	ik = m.G1
	if ik == 0 {
		goto bn
	}
	cS = cN
bo:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(f == 19) != 0 {
		goto bp
	}
	S = R
bq:
	iw = m.G1
	if iw == 0 {
		goto br
	}
	aj = cS
	ak = aF
bs:
	iB = m.G1
	if aj != 0 {
		goto bt
	}
	es = 1
bu:
	if es != 0 {
		goto bv
	}
bw:
	iF = m.G1
	if iF == 0 {
		goto bx
	}
p:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(f == 21) != 0 {
		goto by
	}
bz:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(f == 22) != 0 {
		goto bA
	}
	bO = aj
bB:
	kc = m.G1
	if kc == 0 {
		goto bC
	}
	eW = S
	eX = ak
bD:
	eY = bO
	c0 = I
	aM = eW
	aN = eX
	c1 = A
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kd = m.G1
	if kd == 0 {
		goto bF
	}
	bP = eY
bG:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(f == 23) != 0 {
		goto bH
	}
	T = bP
bI:
	ki = m.G1
	if ki == 0 {
		goto bJ
	}
	Y = c0
	Z = aM
	aa = aN
	ab = c1
bK:
	kj = m.G1
	if T != 0 {
		goto bL
	}
	e2 = 1
bM:
	if e2 == 0 {
		ap = T
		b8 = Y
		b9 = Z
		ca = aa
		cb = ab
		goto q
	}
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(f == 24) != 0 {
		goto bN
	}
bO:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(f == 25) != 0 {
		goto bP
	}
	b7 = T
bQ:
	l6 = m.G1
	if l6 == 0 {
		goto bR
	}
	ap = b7
	b8 = Y
	b9 = Z
	ca = aa
	cb = ab
q:
	l7 = m.G1
	if l7 == 0 {
		goto bS
	}
bT:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(f == 26) != 0 {
		goto bU
	}
bV:
	fz = ap
	fA = b8
	de = b9
	df = ca
	dg = cb
bW:
	ma = m.G1
	if ma == 0 {
		goto bX
	}
	cc = fz
	cd = fA
bY:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(f == 27) != 0 {
		goto bZ
	}
	fB = cc
b0:
	mg = m.G1
	if mg == 0 {
		goto b1
	}
b2:
	aq = fB
	B = cd
	C = de
	ar = df
	D = dg
d:
	mh = m.G1
	if mh == 0 {
		goto b3
	}
	ce = aq
	as = ar
b4:
	mi = m.G1
	if mi == 0 {
		goto b5
	}
	at = ce
	aX = as
b6:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 28) != 0 {
		goto b7
	}
b8:
	mm = m.G1
	if mm == 0 {
		goto b9
	}
ca:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(f == 29) != 0 {
		goto cb
	}
cc:
	mp = m.G1
	if mp == 0 {
		cg = at
		ch = aX
		goto r
	}
	dh = at
	cf = aX
s:
	mq = m.G1
	if mq == 0 {
		goto cd
	}
	cg = dh
	ch = cf
r:
	mt = m.G1
	if mt == 0 {
		goto ce
	}
	dj = cg
	dk = B
	dl = C
	dm = ch
	dn = D
t:
	mv = m.G1
	if mv != 0 {
		goto cf
	}
	fE = 7
cg:
	fF = dj
	fG = e
	do = b
	fH = dk
	fI = dl
	fJ = fE
	fK = f
	fL = d
	fM = dn
	fN = g
ch:
	mw = m.G1
	if mw != 0 {
		goto ci
	}
	fO = do
cj:
	aZ = fF
	a0 = fG
	ci = do
	a1 = fH
	au = fO
	a2 = fJ
	a3 = fK
	a4 = fL
	a5 = fM
	a6 = fN
h:
	mx = m.G1
	if mx != 0 {
		goto ck
	}
	dp = 0
cl:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(a3 == 30) != 0 {
		goto cm
	}
	fP = aZ
cn:
	dq = fP
	av = a0
	cj = dp
	ck = a1
	cl = au
	aw = a2
	cm = a3
	ae = a4
	cn = a5
	co = a6
u:
	mB = m.G1
	if mB == 0 {
		goto co
	}
	cp = dq
	a7 = cj
cp:
	mH = m.G1
	if mH == 0 {
		goto cq
	}
	cq = cp
cr:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(cm == 31) != 0 {
		goto cs
	}
	dr = av
ct:
	mM = m.G1
	if mM == 0 {
		goto cu
	}
	fS = cq
cv:
	fT = fS
	fU = dr
cw:
	mR = m.G1
	if mR == 0 {
		goto cx
	}
	ds = fT
cy:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(cm == 32) != 0 {
		goto cz
	}
cA:
	dt = aw
	du = ae
v:
	mV = m.G1
	if mV == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 36
	f3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	f5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(G)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(G)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	u = f4
	e = gc
	H = f5
	s = f6
	dv = f8
	a8 = f7
	dw = f9
	cs = ga
	ct = gb
	goto H
a:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = r
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = q
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 36
	m.StepsLeft = c
	return 0
I:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	f = gj
	goto J
K:
	gl = m.G0
	a9 = gl - 80
	m.G0 = a9
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+72)) = cu
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = cu
	gm = *(*int32)(unsafe.Add(a, _consts[58]))
	ba = gm
	d = a9
	goto L
M:
	dx = gn
	goto N
O:
	gp = m.G1
	dy = 0
	if base.B2i32(gp == dy)|base.B2i32(f == dy) != 0 {
		goto cC
	}
	bb = a8
cD:
	gs = m.G1
	if bb != 0 {
		goto cE
	}
	dz = 1
cF:
	if dz == 0 {
		dt = bb
		du = d
		goto v
	}
	dA = bb
	goto P
cC:
	m.StepsLeft = c - 1
	gq = Fn1661(m)
	a = m.M
	c = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		h = u
		i = e
		j = H
		k = s
		l = ba
		n = a8
		o = d
		p = cs
		q = ct
		r = 0
		goto a
	}
	bb = gq
	goto cD
cE:
	dz = gs
	goto cF
Q:
	dB = 1
	if H&32768 != 0 {
		bc = dB
		goto i
	}
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if gu == 0 {
		bc = dB
		goto i
	}
	if H&65536 != 0 {
		bc = 0
		goto i
	}
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	bc = base.B2i32(gv == 0)
i:
	if H&262144 != 0 {
		goto cG
	}
	gw = *(*int32)(unsafe.Add(a, _consts[61]))
	if gw != 0 {
		goto cH
	}
	dC = H
cI:
	cv = dC
cJ:
	dD = cv & -655129
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dD
	dE = 0
	gx = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = base.B2i32(gx == dE)
	be = dE
	v = cv
	t = bc
	g = dD
	goto R
cG:
	cv = H & -131073
	goto cJ
cH:
	dC = H | 131072
	goto cI
S:
	if bd != 0 {
		dG = bd
		ay = be
		goto af
	}
	gz = *(*int32)(unsafe.Add(a, _consts[50]))
	bf = gz
	goto T
U:
	m.StepsLeft = c - 1
	gB = m.T0[bf].(func(*base.Module, int32) int32)(m, 568)
	a = m.M
	c = m.StepsLeft
	dF = 1
	gC = m.G1
	if gC == dF {
		h = u
		i = e
		j = bf
		k = s
		l = be
		n = v
		o = d
		p = t
		q = g
		r = dF
		goto a
	}
	ag = gB
	goto V
W:
	gE = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(gE) <= 567 {
		goto cK
	}
cL:
	fV = *(*int64)(unsafe.Add(a, _consts[52]))
	if fV <= 0 {
		goto j
	}
	fW = base.I64_extend_i32_s(ag)
	fX = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	if fV-fW <= fX {
		goto cM
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
j:
	gF = *(*int32)(unsafe.Add(a, _consts[54]))
	bg = gF
	goto X
cK:
	*(*int32)(unsafe.Add(a, _consts[51])) = 568
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
	fY = *(*int64)(unsafe.Add(a, _consts[55]))
	if fY == 0 {
		goto j
	}
	if fX < fY-fW {
		goto j
	}
	aZ = u
	a0 = e
	ci = ag
	a1 = s
	au = 0
	a2 = 7
	a3 = f
	a4 = d
	a5 = t
	a6 = g
	goto h
Y:
	m.StepsLeft = c - 1
	gH = m.T0[bg].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		h = u
		i = e
		j = ag
		k = s
		l = bg
		n = v
		o = d
		p = t
		q = g
		r = 2
		goto a
	}
	O = gH
	goto Z
aa:
	if O != 0 {
		gK = *(*int32)(unsafe.Add(a, _consts[37]))
		bh = gK
		goto ab
	}
	aZ = u
	a0 = e
	ci = O
	a1 = s
	au = 0
	a2 = 7
	a3 = f
	a4 = d
	a5 = t
	a6 = g
	goto h
ac:
	m.StepsLeft = c - 1
	gM = m.T0[bh].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	c = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		h = u
		i = e
		j = O
		k = s
		l = bh
		n = v
		o = d
		p = t
		q = g
		r = 3
		goto a
	}
	cw = gM
	goto ad
ae:
	gP = 18697960
	gQ = *(*int32)(unsafe.Add(a, _consts[40]))
	cx = gQ + cw
	*(*int32)(unsafe.Add(a, _consts[40])) = cx
	gR = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(gR) < uint32(cx) {
		goto cN
	}
cO:
	gS = 18697996
	gT = *(*int32)(unsafe.Add(a, _consts[41]))
	ax = gT + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = ax
	gU = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(ax) <= uint32(gU) {
		b = O
		bj = ax
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = ax
	b = O
	bj = ax
	goto g
cN:
	*(*int32)(unsafe.Add(a, _consts[56])) = cx
	goto cO
ag:
	gW = *(*int32)(unsafe.Add(a, _consts[54]))
	bi = gW
	goto ah
ai:
	m.StepsLeft = c - 1
	gY = m.T0[bi].(func(*base.Module, int32) int32)(m, 568)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		h = u
		i = e
		j = bi
		k = s
		l = ay
		n = v
		o = d
		p = t
		q = g
		r = 4
		goto a
	}
	az = gY
	goto aj
ak:
	if az != 0 {
		b = az
		bj = ay
		goto g
	}
	aZ = u
	a0 = e
	ci = az
	a1 = s
	au = ay
	a2 = 7
	a3 = f
	a4 = d
	a5 = t
	a6 = g
	goto h
al:
	dH = 0
	base.MemoryFill(m, b, dH, int32(568))
	if t == dH {
		goto cP
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	g2 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(g2)
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	g3 = 4461
	*(*uint16)(unsafe.Add(a, uint32(b)+93)) = uint16(g3)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 484
	m5 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m5
	m6 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m6
	m7 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m7
	m8 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m8
	m9 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m9
	na = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = na
	nb = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nb
	nc = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nc
	if v&33554432 != 0 {
		goto cR
	}
	cy = 255
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	g4 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(g4)
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(g5)
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 18683888
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = cr
	nd = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ne | 484794728672
	cz = cy
	goto am
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	goto cQ
cR:
	cy = -1
	goto cS
an:
	dJ = 1
	m.StepsLeft = c - 1
	g7 = Fn1897(m, b, 17927741, dJ, 0, 1157)
	a = m.M
	c = m.StepsLeft
	g8 = m.G1
	if g8 == dJ {
		h = u
		i = e
		j = b
		k = s
		l = cz
		n = v
		o = d
		p = t
		q = g
		r = 5
		goto a
	}
	cA = g7
	goto ao
ap:
	m.StepsLeft = c - 1
	ha = Fn1897(m, b, 17927741, 3, 0, 1157)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		h = u
		i = e
		j = b
		k = s
		l = cA
		n = v
		o = d
		p = t
		q = g
		r = 6
		goto a
	}
	cB = ha
	goto aq
ar:
	m.StepsLeft = c - 1
	hd = Fn1897(m, b, 17927741, 2, 0, 1157)
	a = m.M
	c = m.StepsLeft
	he = m.G1
	if he == 1 {
		h = u
		i = e
		j = b
		k = s
		l = cB
		n = v
		o = d
		p = t
		q = g
		r = 7
		goto a
	}
	cC = hd
	goto as
at:
	dK = 1
	m.StepsLeft = c - 1
	hg = Fn1897(m, b, 16928671, dK, 0, 1158)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == dK {
		h = u
		i = e
		j = b
		k = s
		l = cC
		n = v
		o = d
		p = t
		q = g
		r = 8
		goto a
	}
	cD = hg
	goto au
av:
	dL = 1
	m.StepsLeft = c - 1
	hj = Fn1897(m, b, 16924469, dL, 0, 1159)
	a = m.M
	c = m.StepsLeft
	hk = m.G1
	if hk == dL {
		h = u
		i = e
		j = b
		k = s
		l = cD
		n = v
		o = d
		p = t
		q = g
		r = 9
		goto a
	}
	dM = hj
	goto aw
ax:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	bk = hm
	goto ay
az:
	if bk != 0 {
		aq = u
		B = s
		C = bk
		ar = v
		D = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	bl = int32(1) << (uint(v&7) % 32) & 70
	goto aA
aB:
	if bl != 0 {
		bn = u
		dN = bl
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 196239
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16871287
	aA = d + 48
	bm = 21
	goto aC
aD:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16912702, aA)
	a = m.M
	c = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		h = aA
		i = e
		j = b
		k = s
		l = bm
		n = v
		o = d
		p = t
		q = g
		r = 10
		goto a
	}
	goto aE
aG:
	if bn != 0 {
		goto cT
	}
	dO = 16942201
cU:
	ah = dO
	bo = d + 76
	P = d + 72
	E = d + 68
	goto aH
cT:
	dO = bn
	goto cU
aI:
	m.StepsLeft = c - 1
	hu = Fn1900(m, s, ah, bo, b, P, E)
	a = m.M
	c = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		h = ah
		i = e
		j = b
		k = s
		l = bo
		n = P
		o = d
		p = E
		q = g
		r = 11
		goto a
	}
	aB = hu
	goto aJ
aK:
	switch aB {
	case 0:
		d1 = ah
		d2 = s
		d3 = aB
		d4 = P
		A = E
		goto a7
	default:
		U = ah
		y = aB
		V = P
		z = E
		goto c
	case 7:
	}
	bp = 7
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if dP != 0 {
		U = dP
		y = bp
		V = P
		z = E
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if dQ != 0 {
		U = dQ
		y = bp
		V = P
		z = E
		goto c
	}
	hx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(hx)
	hy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < hy {
		goto cV
	}
cW:
	cE = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(cE)
	hz = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hz + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dR = base.B2i32(bq == cE)
	if bq == cE {
		U = dR
		y = bp
		V = bq
		z = E
		goto c
	}
	cF = dR
	cG = bp
	br = bq
	goto aL
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto cW
aM:
	m.StepsLeft = c - 1
	Fn1718(m, br, 16779118, 0)
	a = m.M
	c = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		h = cF
		i = e
		j = b
		k = s
		l = cG
		n = br
		o = d
		p = E
		q = g
		r = 12
		goto a
	}
	goto aN
aO:
	cH = 7
	dS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = cH
	bs = *(*int32)(unsafe.Add(a, uint32(dS)+164))
	hD = base.B2i32(bs == 0)
	if bs == 0 {
		U = hD
		y = cH
		V = bs
		z = E
		goto c
	}
	aC = bs
cX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 7
	hE = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	dT = hE + 1
	*(*int32)(unsafe.Add(a, uint32(aC)+40)) = dT
	cI = *(*int32)(unsafe.Add(a, uint32(aC)+164))
	if cI != 0 {
		aC = cI
		goto cX
	}
	dU = dT
	dV = cH
	dW = cI
	goto aP
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cJ
	if cJ != 0 {
		goto cY
	}
	dX = 0
cZ:
	bt = dX
	Q = d + 32
	F = cJ
	goto aR
cY:
	dX = 16819530
	goto cZ
aS:
	m.StepsLeft = c - 1
	Fn1730(m, b, y, bt, Q)
	a = m.M
	c = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		h = bt
		i = e
		j = b
		k = Q
		l = y
		n = F
		o = d
		p = z
		q = g
		r = 13
		goto a
	}
	goto aT
aU:
	hJ = base.B2i32(F == 0)
	if F == 0 {
		aq = hJ
		B = Q
		C = y
		ar = F
		D = z
		goto d
	}
	hK = *(*int32)(unsafe.Add(a, _consts[39]))
	bu = base.B2i32(hK == 0)
	goto aV
aW:
	if bu != 0 {
		d0 = bu
		bw = y
		goto a2
	}
	hM = *(*int32)(unsafe.Add(a, _consts[37]))
	bv = hM
	goto aX
aY:
	m.StepsLeft = c - 1
	hO = m.T0[bv].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	c = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		h = bv
		i = e
		j = b
		k = Q
		l = y
		n = F
		o = d
		p = z
		q = g
		r = 14
		goto a
	}
	cK = hO
	goto aZ
a0:
	hR = 18697960
	hS = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = hS - cK
	hT = 18697996
	hU = *(*int32)(unsafe.Add(a, _consts[41]))
	dY = hU - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = dY
	dZ = dY
	goto a1
a3:
	hW = *(*int32)(unsafe.Add(a, _consts[42]))
	aD = hW
	goto a4
a5:
	m.StepsLeft = c - 1
	m.T0[aD].(func(*base.Module, int32))(m, F)
	a = m.M
	c = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		h = aD
		i = e
		j = b
		k = Q
		l = bw
		n = F
		o = d
		p = z
		q = g
		r = 15
		goto a
	}
	goto a6
a8:
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = h4
	ai = h1
	R = h2 + 4
	by = h3 | 256
	goto a9
ba:
	m.StepsLeft = c - 1
	h6 = Fn1848(m, bx, ai, b, R, 0, by)
	a = m.M
	c = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		h = bx
		i = e
		j = b
		k = ai
		l = R
		n = by
		o = d
		p = A
		q = g
		r = 16
		goto a
	}
	W = h6
	goto bb
bc:
	bz = bx
	goto bd
be:
	if bz != 0 {
		d5 = bz
		d6 = W
		goto bi
	}
	ia = base.B2i32(W == 3082)
	if W == 3082 {
		goto c0
	}
	cL = W
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	bA = ia
	aE = cL
	goto bf
c0:
	cL = 7
	goto c1
bg:
	m.StepsLeft = c - 1
	Fn1725(m, b, aE)
	a = m.M
	c = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		h = bA
		i = e
		j = b
		k = ai
		l = R
		n = aE
		o = d
		p = A
		q = g
		r = 17
		goto a
	}
	goto bh
bj:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d8
	cN = d7
	I = d8
	bB = cM
	goto bk
bl:
	m.StepsLeft = c - 1
	ii = Fn1901(m, b, bB)
	a = m.M
	c = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		h = cN
		i = e
		j = b
		k = I
		l = R
		n = bB
		o = d
		p = A
		q = g
		r = 18
		goto a
	}
	aF = ii
	goto bm
bn:
	il = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = aF
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if d9 == 0 {
		goto c2
	}
	ep = d9
c3:
	cS = ep
	goto bo
c2:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(cO)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if ea != 0 {
		goto c4
	}
	ec = b + 460
	ed = b + 464
c5:
	ee = 18698356
	ef = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ef == 0 {
		cQ = ee
		goto k
	}
	eg = ed
	eh = ef
c6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	io = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if io != -1458796171 {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = 0
c7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bD+ip))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[71]))))
	if cP == ei {
		goto c8
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[43]))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[43]))))
	if iq != ir {
		goto w
	}
c9:
	bD = bD + 1
	goto c7
da:
	ep = cO
	goto c3
c4:
	im = *(*int32)(unsafe.Add(a, uint32(b)+456))
	in = base.I32_rem_u_s(int32(-1458796171), im)
	eb = ea + in<<3
	ec = eb
	ed = eb + 4
	goto c5
k:
	ek = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	el = 20
	if ek != 0 {
		goto db
	}
	em = 0
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if en != 0 {
		goto dd
	}
de:
	goto da
df:
	cQ = ee
	goto k
w:
	ej = eh - 1
	if ej != 0 {
		eg = bC
		eh = ej
		goto c6
	}
	goto df
c8:
	if cP != 0 {
		goto c9
	}
	cQ = bC
	goto k
db:
	em = ek + cO*el - el
	goto dc
dd:
	cR = en
dg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	is = 2
	*(*uint8)(unsafe.Add(a, uint32(cR)+152)) = uint8(is)
	eo = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if eo != 0 {
		cR = eo
		goto dg
	}
	goto de
bp:
	m.StepsLeft = c - 1
	iu = Fn1901(m, b, 0)
	a = m.M
	c = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		h = cS
		i = e
		j = b
		k = I
		l = R
		n = aF
		o = d
		p = A
		q = g
		r = 19
		goto a
	}
	S = iu
	goto bq
br:
	ix = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(ix)
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = S
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+24)) = uint8(iy)
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 16833518
	iz = 3
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(iz)
	*(*int32)(unsafe.Add(a, uint32(X))) = 16844701
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if eq != 0 {
		dj = eq
		dk = I
		dl = S
		dm = X
		dn = A
		goto t
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = er
	iA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aj = base.B2i32(iA == er)
	ak = X
	goto bs
bt:
	es = iB
	goto bu
bv:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(f == 20) != 0 {
		goto dh
	}
di:
	iE = m.G1
	if iE == 0 {
		goto p
	}
	goto bw
dh:
	m.StepsLeft = c - 1
	Fn1725(m, b, 0)
	a = m.M
	c = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		h = aj
		i = e
		j = b
		k = I
		l = S
		n = ak
		o = d
		p = A
		q = g
		r = 20
		goto a
	}
	goto di
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	goto p
by:
	iH = m.G1
	if iH == 2 {
		goto dj
	}
	w = b
	et = x
	cT = x
	eu = x
dk:
	iQ = m.G1
	if iQ == 2 {
		goto dl
	}
	aG = x
dm:
	iX = m.G1
	if iX == 0 {
		goto dn
	}
	cU = et
	aH = eu
do:
	iY = m.G1
	ex = 0
	if base.B2i32(iY == ex)|base.B2i32(aG == ex) != 0 {
		goto dp
	}
	bF = cU
dq:
	i1 = m.G1
	if i1 == 0 {
		goto dr
	}
ds:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(aG == 1) != 0 {
		goto dt
	}
	al = bF
du:
	i5 = m.G1
	i6 = m.G1
	if i6 != 0 {
		goto dv
	}
	eB = base.B2i32(al == 0)
dw:
	if eB != 0 {
		goto dx
	}
	eC = 1
dy:
	if eC != 0 {
		goto dz
	}
	eF = al
dA:
	jc = m.G1
	if jc == 0 {
		goto dB
	}
	cV = eF
dC:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(aG == 3) != 0 {
		goto dD
	}
dE:
	jk = m.G1
	if jk == 0 {
		goto dF
	}
b:
	jm = m.G1
	if jm == 0 {
		goto dG
	}
x:
	jw = m.G1
	if jw == 1 {
		h = aj
		i = e
		j = b
		k = I
		l = S
		n = ak
		o = d
		p = A
		q = g
		r = 21
		goto a
	}
	goto bz
dj:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 16
	iL = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(bE)))
	iN = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	w = iM
	et = iP
	cT = iO
	eu = iN
	goto dk
e:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = bI
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = w
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = cT
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 16
	goto x
dl:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	aG = iW
	goto dm
dn:
	ev = m.G0
	ew = ev - 16
	m.G0 = ew
	cU = ev
	aH = ew
	goto do
dp:
	ey = 1
	ez = 0
	m.StepsLeft = c - 1
	iZ = Fn1889(m, w, 16926455, 2, ey, ez)
	a = m.M
	c = m.StepsLeft
	i0 = m.G1
	if i0 == ey {
		bH = cU
		bI = ez
		goto e
	}
	bF = iZ
	goto dq
dr:
	if bF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 16926455
	goto ds
dt:
	m.StepsLeft = c - 1
	i3 = Fn1682(m, 16819530, aH)
	a = m.M
	c = m.StepsLeft
	eA = 1
	i4 = m.G1
	if i4 == eA {
		bH = bF
		bI = eA
		goto e
	}
	al = i3
	goto du
dv:
	eB = cT
	goto dw
dx:
	eC = i5
	goto dy
dz:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(aG == 2) != 0 {
		goto dH
	}
	bG = al
dI:
	ja = m.G1
	if ja == 0 {
		goto dJ
	}
	eE = bG
dK:
	eF = eE
	goto dA
dH:
	eD = 2
	m.StepsLeft = c - 1
	i8 = Fn1888(m, w, 16926455, eD, al)
	a = m.M
	c = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		bH = al
		bI = eD
		goto e
	}
	bG = i8
	goto dI
dJ:
	jb = base.B2i32(bG != 7)
	if bG != 7 {
		goto b
	}
	eE = jb
	goto dK
dB:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	if jd != 0 {
		goto b
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(w)+84)))
	if je != 0 {
		goto b
	}
	jf = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+83)) = uint8(jf)
	jg = *(*int32)(unsafe.Add(a, uint32(w)+220))
	if 0 < jg {
		goto dL
	}
dM:
	eG = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+332)) = uint16(eG)
	jh = *(*int32)(unsafe.Add(a, uint32(w)+328))
	*(*int32)(unsafe.Add(a, uint32(w)+328)) = jh + 1
	eH = *(*int32)(unsafe.Add(a, uint32(w)+288))
	if eH == eG {
		goto b
	}
	cV = eH
	goto dC
dL:
	*(*int32)(unsafe.Add(a, uint32(w)+320)) = 1
	goto dM
dD:
	m.StepsLeft = c - 1
	Fn1718(m, cV, 16779118, 0)
	a = m.M
	c = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		bH = cV
		bI = 3
		goto e
	}
	goto dE
dF:
	eI = *(*int32)(unsafe.Add(a, uint32(w)+288))
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = 7
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+164))
	if eJ == 0 {
		goto b
	}
	aI = eJ
dN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 7
	jl = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	*(*int32)(unsafe.Add(a, uint32(aI)+40)) = jl + 1
	eK = *(*int32)(unsafe.Add(a, uint32(aI)+164))
	if eK != 0 {
		aI = eK
		goto dN
	}
	goto b
dG:
	m.G0 = aH + 16
	goto x
bA:
	aJ = 0
	jy = m.G1
	if jy == 2 {
		goto dO
	}
	am = b
	eL = aJ
	eM = aJ
dP:
	jG = m.G1
	if jG == 2 {
		goto dQ
	}
	cX = aJ
dR:
	jN = m.G1
	if jN == 0 {
		goto dS
	}
	aK = eL
	J = eM
	cY = aJ
dT:
	jP = m.G1
	if jP == 0 {
		goto dU
	}
	eP = cY
	eQ = aJ
dV:
	jQ = m.G1
	if jQ == 0 {
		goto dW
	}
	bK = am
	bL = aK
dX:
	jR = m.G1
	eR = 0
	if base.B2i32(jR == eR)|base.B2i32(cX == eR) != 0 {
		goto dY
	}
dZ:
	jT = m.G1
	if jT == 0 {
		goto d0
	}
d1:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(cX == 1) != 0 {
		goto d2
	}
d3:
	jW = m.G1
	if jW == 0 {
		bN = bL
		goto l
	}
	aL = bK
	bM = bL
y:
	jX = m.G1
	if jX == 0 {
		goto d4
	}
	eT = bM
d5:
	bN = eT
l:
	j1 = m.G1
	if j1 == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kb = m.G1
	if kb == 1 {
		h = aj
		i = e
		j = b
		k = I
		l = S
		n = ak
		o = d
		p = A
		q = g
		r = 22
		goto a
	}
	bO = eV
	goto bB
dO:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 12
	jC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(cW)))
	jE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	am = jD
	eL = jF
	eM = jE
	goto dP
A:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = eU
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bK
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = bL
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 12
	eV = 0
	goto z
dQ:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	cX = jM
	goto dR
dS:
	jO = m.G0
	eN = jO - 32
	m.G0 = eN
	aK = 7
	J = eN
	cY = base.B2i32(am == 0)
	goto dT
dU:
	if cY != 0 {
		bN = aK
		goto l
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(am)+93)))
	eP = eO
	eQ = eO - 109
	goto dV
dW:
	switch eQ {
	case 0, 9:
		aL = am
		bM = aK
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto d7
	default:
	}
	if eP == 186 {
		aL = am
		bM = aK
		goto y
	}
d7:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 16894853
	bK = J + 16
	bL = 21
	goto dX
dY:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16826169, bK)
	a = m.M
	c = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		eU = 0
		goto A
	}
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(J))) = 16871287
	goto d1
d2:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16912702, J)
	a = m.M
	c = m.StepsLeft
	eS = 1
	jV = m.G1
	if jV == eS {
		eU = eS
		goto A
	}
	goto d3
d4:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+83)))
	if jY != 0 {
		bN = bM
		goto l
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aL)+64))
	j0 = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	eT = jZ & j0
	goto d5
d6:
	m.G0 = J + 32
	eV = bN
	goto z
bC:
	if bO != 0 {
		ap = bO
		b8 = I
		b9 = S
		ca = ak
		cb = A
		goto q
	}
	eW = 17948716
	eX = 0
	goto bD
bF:
	ke = *(*int32)(unsafe.Add(a, uint32(aM)))
	bP = ke
	goto bG
bH:
	m.StepsLeft = c - 1
	kg = m.T0[bP].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		h = bP
		i = e
		j = b
		k = c0
		l = aM
		n = aN
		o = d
		p = c1
		q = g
		r = 23
		goto a
	}
	T = kg
	goto bI
bJ:
	bQ = T | aN
	eZ = aM + 4
	e0 = aN + 1
	e1 = base.B2i32(bQ == 0)
	if bQ == 0 {
		eY = T
		c0 = e1
		aM = eZ
		aN = e0
		c1 = bQ
		goto bE
	}
	Y = e1
	Z = eZ
	aa = e0
	ab = bQ
	goto bK
bL:
	e2 = kj
	goto bM
bN:
	bR = 0
	kl = m.G1
	if kl == 2 {
		goto d8
	}
	e3 = bR
	e4 = bR
	e5 = bR
	e6 = bR
	bS = b
	e7 = x
	e8 = x
d9:
	kx = m.G1
	if kx == 2 {
		goto ea
	}
	aO = x
eb:
	kE = m.G1
	if kE == 0 {
		goto ec
	}
	c2 = e4
	K = e5
ed:
	kH = m.G1
	if kH == 0 {
		goto ee
	}
	fa = e7
	fb = e8
ef:
	aP = e3
	fc = c2
	c3 = e6
	bT = fa
	c4 = fb
eg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kI = m.G1
	if kI == 0 {
		goto eh
	}
	aQ = fc
	c5 = c4
ei:
	kM = m.G1
	if kM == 0 {
		goto ej
	}
	aR = c3
ek:
	kN = m.G1
	fe = 0
	if base.B2i32(kN == fe)|base.B2i32(aO == fe) != 0 {
		goto el
	}
	aS = aQ
em:
	kQ = m.G1
	if kQ == 0 {
		goto en
	}
	c6 = aR
eo:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(aO == 1) != 0 {
		goto ep
	}
eq:
	kT = m.G1
	if kT != 0 {
		goto er
	}
	fi = 0
es:
	fj = c6
	aT = fi
et:
	kU = m.G1
	if kU == 0 {
		goto eu
	}
	bV = aP
	an = fj
ev:
	kX = m.G1
	if kX == 0 {
		goto ew
	}
	bW = bV
ex:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(aO == 2) != 0 {
		goto ey
	}
	c7 = bW
ez:
	k2 = m.G1
	if k2 == 0 {
		goto eA
	}
	fl = c7
eB:
	fm = fl
eC:
	k7 = m.G1
	if k7 == 0 {
		goto eD
	}
	bX = fm
eE:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(aO == 3) != 0 {
		goto eF
	}
eG:
	c8 = bX
	bY = aT
	c9 = an
B:
	lb = m.G1
	if lb == 0 {
		goto eH
	}
m:
	lc = m.G1
	if lc == 0 {
		goto eI
	}
C:
	lm = m.G1
	if lm == 1 {
		h = T
		i = e
		j = b
		k = Y
		l = Z
		n = aa
		o = d
		p = ab
		q = g
		r = 24
		goto a
	}
	goto bO
d8:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 28
	kp = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(ac)))
	kr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	kv = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	kw = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e3 = kr
	e4 = kw
	e5 = ks
	e6 = kt
	bS = kq
	e7 = ku
	e8 = kv
	goto d9
f:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = b2
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bS
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = c5
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 28
	goto C
ea:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	aO = kD
	goto eb
ec:
	kF = m.G0
	e9 = kF - 16
	m.G0 = e9
	kG = *(*int32)(unsafe.Add(a, _consts[72]))
	c2 = base.B2i32(kG == 0)
	K = e9
	goto ed
ee:
	if c2 != 0 {
		goto m
	}
	fa = 0
	fb = -1
	goto ef
eh:
	fd = c4 + 1
	kJ = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(kJ) <= uint32(fd) {
		goto m
	}
	kK = *(*int32)(unsafe.Add(a, _consts[73]))
	kL = *(*int32)(unsafe.Add(a, uint32(bT+kK)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	aQ = kL
	c5 = fd
	goto ei
ej:
	if aQ != 0 {
		aR = K + 12
		goto ek
	}
	c8 = aP
	bY = 1
	c9 = c3
	goto B
el:
	ff = 0
	m.StepsLeft = c - 1
	kO = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, bS, aR, ff)
	a = m.M
	c = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		bZ = aP
		b0 = aQ
		b1 = aR
		b2 = ff
		goto f
	}
	aS = kO
	goto em
en:
	if aS == 0 {
		fj = aR
		aT = 1
		goto et
	}
	fg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	c6 = fg
	goto eo
ep:
	m.StepsLeft = c - 1
	Fn1730(m, bS, aS, 16818483, K)
	a = m.M
	c = m.StepsLeft
	fh = 1
	kS = m.G1
	if kS == fh {
		bZ = aP
		b0 = aS
		b1 = c6
		b2 = fh
		goto f
	}
	goto eq
er:
	fi = aS
	goto es
eu:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	kV = base.B2i32(bU == 0)
	if bU == 0 {
		c8 = kV
		bY = aT
		c9 = bU
		goto B
	}
	kW = *(*int32)(unsafe.Add(a, _consts[39]))
	bV = base.B2i32(kW == 0)
	an = bU
	goto ev
ew:
	if bV != 0 {
		fm = bV
		goto eC
	}
	kY = *(*int32)(unsafe.Add(a, _consts[37]))
	bW = kY
	goto ex
ey:
	m.StepsLeft = c - 1
	k0 = m.T0[bW].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	c = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		bZ = bW
		b0 = aT
		b1 = an
		b2 = 2
		goto f
	}
	c7 = k0
	goto ez
eA:
	k3 = 18697960
	k4 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = k4 - c7
	k5 = 18697996
	k6 = *(*int32)(unsafe.Add(a, _consts[41]))
	fk = k6 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = fk
	fl = fk
	goto eB
eD:
	k8 = *(*int32)(unsafe.Add(a, _consts[42]))
	bX = k8
	goto eE
eF:
	m.StepsLeft = c - 1
	m.T0[bX].(func(*base.Module, int32))(m, an)
	a = m.M
	c = m.StepsLeft
	la = m.G1
	if la == 1 {
		bZ = bX
		b0 = aT
		b1 = an
		b2 = 3
		goto f
	}
	goto eG
eH:
	if bY != 0 {
		aP = c8
		fc = bY
		c3 = c9
		bT = bT + 4
		c4 = c5
		goto eg
	}
	goto m
eI:
	m.G0 = K + 16
	goto C
bP:
	aU = 0
	lo = m.G1
	if lo == 2 {
		goto eJ
	}
	ao = b
	fn = aU
	fo = aU
eK:
	lw = m.G1
	if lw == 2 {
		goto eL
	}
	db = aU
eM:
	lD = m.G1
	if lD == 0 {
		goto eN
	}
	aV = fn
	L = fo
	dc = aU
eO:
	lF = m.G1
	if lF == 0 {
		goto eP
	}
	fr = dc
	fs = aU
eQ:
	lG = m.G1
	if lG == 0 {
		goto eR
	}
	b3 = ao
	b4 = aV
eS:
	lH = m.G1
	ft = 0
	if base.B2i32(lH == ft)|base.B2i32(db == ft) != 0 {
		goto eT
	}
eU:
	lJ = m.G1
	if lJ == 0 {
		goto eV
	}
eW:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(db == 1) != 0 {
		goto eX
	}
eY:
	lM = m.G1
	if lM == 0 {
		b6 = b4
		goto n
	}
	aW = b3
	b5 = b4
D:
	lN = m.G1
	if lN == 0 {
		goto eZ
	}
	fv = b5
e0:
	b6 = fv
n:
	lR = m.G1
	if lR == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	l5 = m.G1
	if l5 == 1 {
		h = T
		i = e
		j = b
		k = Y
		l = Z
		n = aa
		o = d
		p = ab
		q = g
		r = 25
		goto a
	}
	b7 = fx
	goto bQ
eJ:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 12
	ls = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(da)))
	lu = *(*int32)(unsafe.Add(a, uint32(da)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(da)+8))
	ao = lt
	fn = lv
	fo = lu
	goto eK
F:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = fw
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = b3
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = b4
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 + 12
	fx = 0
	goto E
eL:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	db = lC
	goto eM
eN:
	lE = m.G0
	fp = lE - 32
	m.G0 = fp
	aV = 7
	L = fp
	dc = base.B2i32(ao == 0)
	goto eO
eP:
	if dc != 0 {
		b6 = aV
		goto n
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+93)))
	fr = fq
	fs = fq - 109
	goto eQ
eR:
	switch fs {
	case 0, 9:
		aW = ao
		b5 = aV
		goto D
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto e2
	default:
	}
	if fr == 186 {
		aW = ao
		b5 = aV
		goto D
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 16894853
	b3 = L + 16
	b4 = 21
	goto eS
eT:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16826169, b3)
	a = m.M
	c = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		fw = 0
		goto F
	}
	goto eU
eV:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(L))) = 16871287
	goto eW
eX:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16912702, L)
	a = m.M
	c = m.StepsLeft
	fu = 1
	lL = m.G1
	if lL == fu {
		fw = fu
		goto F
	}
	goto eY
eZ:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+83)))
	if lO != 0 {
		b6 = b5
		goto n
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	lQ = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	fv = lP & lQ
	goto e0
e1:
	m.G0 = L + 32
	fx = b6
	goto E
bR:
	fy = base.B2i32(b7 == 0)
	if b7 == 0 {
		fz = fy
		fA = Y
		de = Z
		df = aa
		dg = ab
		goto bW
	}
	aq = fy
	B = Y
	C = Z
	ar = aa
	D = ab
	goto d
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	goto bT
bU:
	m.StepsLeft = c - 1
	Fn1725(m, b, ap)
	a = m.M
	c = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		h = ap
		i = e
		j = b
		k = b8
		l = b9
		n = ca
		o = d
		p = cb
		q = g
		r = 26
		goto a
	}
	goto bV
bX:
	mb = *(*int32)(unsafe.Add(a, _consts[74]))
	mc = *(*int32)(unsafe.Add(a, _consts[75]))
	cc = mc
	cd = mb
	goto bY
bZ:
	m.StepsLeft = c - 1
	me = Fn1881(m, b, 0, cc, cd)
	a = m.M
	c = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		h = cc
		i = e
		j = b
		k = cd
		l = de
		n = df
		o = d
		p = dg
		q = g
		r = 27
		goto a
	}
	fB = me
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1000
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 1160
	goto b2
b3:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ce = fC - 109
	as = fC
	goto b4
b5:
	switch ce {
	case 0, 9:
		dh = ce
		cf = as
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto e3
	default:
	}
	mj = base.B2i32(as == 186)
	if as == 186 {
		dh = mj
		cf = as
		goto s
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16894853
	at = d + 16
	aX = 21
	goto b6
b7:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16826169, at)
	a = m.M
	c = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		h = at
		i = e
		j = b
		k = B
		l = C
		n = aX
		o = d
		p = D
		q = g
		r = 28
		goto a
	}
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(d))) = 16871287
	goto ca
cb:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16912702, d)
	a = m.M
	c = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		h = at
		i = e
		j = b
		k = B
		l = C
		n = aX
		o = d
		p = D
		q = g
		r = 29
		goto a
	}
	goto cc
cd:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if fD != 0 {
		dj = fD
		dk = B
		dl = C
		dm = cf
		dn = D
		goto t
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = mr & ms
	di = base.B2i32(aY&255 == 7)
	if aY&255 == 7 {
		fF = di
		fG = e
		do = b
		fH = B
		fI = C
		fJ = aY
		fK = f
		fL = d
		fM = D
		fN = g
		goto ch
	}
	if aY != 0 {
		cg = di
		ch = aY
		goto r
	}
	dq = di
	av = e
	cj = b
	ck = B
	cl = C
	aw = 0
	cm = f
	ae = d
	cn = D
	co = g
	goto u
ce:
	mu = 186
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(mu)
	dq = cg
	av = e
	cj = b
	ck = B
	cl = C
	aw = ch
	cm = f
	ae = d
	cn = D
	co = g
	goto u
cf:
	fE = dm
	goto cg
ci:
	fO = fI
	goto cj
ck:
	dp = ci
	goto cl
cm:
	m.StepsLeft = c - 1
	mz = Fn1882(m, au, 0)
	a = m.M
	c = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		h = aZ
		i = a0
		j = dp
		k = a1
		l = au
		n = a2
		o = a4
		p = a5
		q = a6
		r = 30
		goto a
	}
	fP = mz
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(av))) = cj
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if fQ == 0 {
		dt = aw
		du = ae
		goto v
	}
	af = fQ - 4
e4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(af+3))))
	if mC != 0 {
		goto o
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	if mD != 0 {
		goto o
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	if mE != 0 {
		goto o
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if mF == 0 {
		goto e5
	}
o:
	af = af - 1
	goto e4
e5:
	mG = *(*int32)(unsafe.Add(a, _consts[39]))
	cp = base.B2i32(mG == 0)
	a7 = af
	goto cp
cq:
	if cp != 0 {
		fT = cp
		fU = av
		goto cw
	}
	mI = *(*int32)(unsafe.Add(a, _consts[37]))
	cq = mI
	goto cr
cs:
	m.StepsLeft = c - 1
	mK = m.T0[cq].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	c = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		h = cq
		i = av
		j = a7
		k = ck
		l = cl
		n = aw
		o = ae
		p = cn
		q = co
		r = 31
		goto a
	}
	dr = mK
	goto ct
cu:
	mN = 18697960
	mO = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = mO - dr
	mP = 18697996
	mQ = *(*int32)(unsafe.Add(a, _consts[41]))
	fR = mQ - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = fR
	fS = fR
	goto cv
cx:
	mS = *(*int32)(unsafe.Add(a, _consts[42]))
	ds = mS
	goto cy
cz:
	m.StepsLeft = c - 1
	m.T0[ds].(func(*base.Module, int32))(m, a7)
	a = m.M
	c = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		h = ds
		i = fU
		j = a7
		k = ck
		l = cl
		n = aw
		o = ae
		p = cn
		q = co
		r = 32
		goto a
	}
	goto cA
cB:
	m.G0 = du + 80
	m.StepsLeft = c
	return dt
}
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, tt, tu, tv, tw, tx, K, ty, tz, tA, tB, tC, tD, tE, tF, tG int32
	var tH, tI, tJ, tK, tL, N, cK, c, P, oD, oE, dv, oF, bn, oG, oH int32
	var bo, oI, fe, tM, tN, tO, tP, tQ, tR, tS, g, tT, hL, oJ, tU, oK int32
	var hM, tV, tW, oL, hN, co, ff, bp, bq, dw, O, aB, tX, dx, hO, oM int32
	var hP, oN, hQ, oO, oP, hR, hS, oQ, tY, hT, hU, dy, oR, hV, hW, oS int32
	var fg, hX, hY, cp, fh, br, dz, e, fi, tZ, t0, oT, oU, fj, oV, oW int32
	var oX, oY, fk, hZ, fl, t1, t2, fm, fn, t3, oZ, h0, t4, t5, cq, t6 int32
	var o0, o1, o2, t7, h1, o3, o4, o5, o6, h2, h3, h4, h5, t8, dA, h6 int32
	var G, cL, be, t9, fo, ua, ub, uc, fp, fq, aG, ud, ue, o7, uf, bs int32
	var ug, uh, ui, cM, o8, o9, h7, h8, fr, pa, h9, ia, ib, pb, fs, pc int32
	var ic, ft, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, id, ie, po int32
	var pp, pq, ig, dB, dC, dD, dE, dF, dG, dH, fu, fv, fw, fx, fy, fz int32
	var cN, fA, fB, uj, uk, fC, ul, ih, um, un, bf, uo, ii, up, ij, pr int32
	var uq, ps, ur, pt, pu, pv, pw, px, py, ik, il, im, in, io, ip, us int32
	var cr, dI, h, pz, cs, cO, bt, pA, i, dJ, j, cP, ut, pB, fD, ct int32
	var uu, pC, fE, fF, uv, uw, fG, fH, ux, uy, uz, cQ, uA, pD, uB, pE int32
	var uC, pF, iq, pG, pH, ir, fI, fJ, uD, uE, uF, fK, fL, uG, uH, uI int32
	var cR, uJ, uK, uL, pI, dK, k, is, l, uM, fM, uN, pJ, uO, pK, fN int32
	var dL, dM, uP, uQ, uR, cS, uS, uT, pL, pM, pN, uU, pO, pP, fO, w int32
	var r, x, s, uV, uW, uX, fP, fQ, uY, uZ, u0, dN, u1, u2, u3, pQ int32
	var pR, pS, C, y, z, u4, u5, u6, u7, u8, u9, I, va, vb, vc, vd int32
	var ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, it, aH, pT, pU int32
	var d, pV, iu, D, o, n, pW, p, aI, A, pX, E, vq, vr, vs, vt int32
	var vu, vv, vw, F, vx, vy, fR, pY, vz, pZ, aJ, fS, f, q, B, vA int32
	var p0, p1, cT, iv, cU, vB, vC, p2, iw, bg, vD, p3, vE, fT, fU, vF int32
	var p4, dO, vG, vH, vI, vJ, vK, cu, vL, vM, vN, vO, vP, vQ, vR, ix int32
	var dP, iy, p5, p6, fV, fW, vS, vT, vU, vV, vW, vX, vY, fX, vZ, v0 int32
	var p7, fY, fZ, v1, v2, f0, v3, p8, p9, v4, v5, dQ, v6, qa, f1, v7 int32
	var qb, v8, qc, v9, cV, wa, qd, wb, qe, iz, iA, wc, wd, we, iB, wf int32
	var iC, iD, iE, iF, iG, wg, wh, wi, wj, wk, wl, cv, wm, wn, wo, qf int32
	var wp, qg, qh, f2, wq, cW, iH, bu, wr, f3, ws, iI, wt, f4, f5, wu int32
	var dR, wv, ww, wx, wy, wz, cw, wA, wB, wC, wD, wE, wF, wG, iJ, dS int32
	var iK, qi, qj, f6, f7, wH, wI, wJ, wK, wL, wM, wN, f8, wO, wP, qk int32
	var f9, ga, wQ, wR, gb, wS, ql, qm, wT, wU, dT, wV, qn, gc, wW, qo int32
	var wX, qp, wY, cX, wZ, qq, w0, qr, iL, iM, w1, w2, w3, iN, w4, iO int32
	var iP, iQ, iR, iS, w5, w6, w7, w8, w9, xa, cx, xb, xc, xd, qs, qt int32
	var xe, qu, iT, cY, dU, xf, xg, qv, qw, dV, dW, dX, dY, xh, qx, iU int32
	var gd, ge, xi, xj, gf, gg, xk, dZ, xl, xm, xn, xo, xp, cy, xq, xr int32
	var xs, xt, xu, xv, xw, iV, d0, iW, qy, qz, gh, gi, xx, xy, xz, xA int32
	var xB, xC, xD, gj, xE, xF, qA, gk, gl, xG, xH, gm, xI, qB, qC, xJ int32
	var xK, d1, xL, qD, gn, xM, qE, xN, qF, xO, cZ, xP, qG, xQ, qH, iX int32
	var iY, xR, xS, xT, iZ, xU, i0, i1, i2, i3, i4, xV, xW, xX, xY, xZ int32
	var x0, cz, x1, x2, x3, qI, x4, qJ, gp, qK, qL, qM, x5, qN, i5, c0 int32
	var c1, qO, i6, qP, qQ, qR, i7, qS, gq, qT, qU, qV, i8, i9, qW, qX int32
	var qY, ja, qZ, q0, q1, q2, q3, q4, q5, cA, jb, bv, gr, jc, jd, x6 int32
	var d2, x7, q6, gs, gt, c2, q7, c3, je, q8, q9, ra, jf, jg, gu, jh int32
	var c4, cB, rb, aK, aL, x8, ji, x9, rc, rd, gv, jj, ya, gw, gx, yb int32
	var d3, yc, yd, ye, yf, yg, cC, yh, yi, yj, yk, yl, ym, yn, jk, d4 int32
	var jl, re, rf, gy, gz, yo, yp, yq, yr, ys, yt, yu, gA, yv, yw, rg int32
	var gB, gC, yx, yy, gD, yz, rh, ri, yA, yB, d5, yC, rj, gE, yD, rk int32
	var yE, rl, yF, c5, yG, rm, yH, rn, jm, jn, yI, yJ, yK, jo, yL, jp int32
	var jq, jr, js, jt, yM, yN, yO, yP, yQ, yR, cD, yS, yT, yU, ro, yV int32
	var rp, gF, rq, yW, d6, rr, rs, rt, aC, bh, bi, yX, ru, ju, yY, yZ int32
	var y0, y1, y2, y3, gG, c6, d7, d8, c7, d9, ea, eb, y4, y5, y6, jv int32
	var jw, jx, jy, gH, jz, jA, y7, rv, y8, y9, za, zb, zc, rw, zd, ze int32
	var jB, rx, zf, zg, zh, zi, zj, zk, zl, ry, zm, zn, gI, zo, jC, jD int32
	var zp, rz, zq, zr, zs, zt, zu, zv, zw, zx, rA, zy, zz, zA, zB, zC int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, gJ, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var zD, rB, zE, zF, zG, zH, zI, rC, zJ, zK, j9, rD, zL, zM, zN, zO int32
	var zP, zQ, zR, rE, zS, zT, gK, zU, ka, kb, zV, rF, zW, zX, zY, zZ int32
	var z0, z1, z2, z3, rG, z4, z5, z6, z7, z8, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, gL, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, z9, rH, Aa, Ab, Ac, Ad int32
	var Ae, rI, Af, Ag, kH, rJ, Ah, Ai, Aj, Ak, Al, Am, An, rK, Ao, Ap int32
	var gM, Aq, kI, kJ, Ar, rL, As, At, Au, Av, Aw, Ax, Ay, Az, rM, AA int32
	var AB, AC, AD, AE, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV int32
	var kW, kX, gN, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, lc, ld, le, AF, rN, AG, AH, AI, AJ, AK, rO, AL, AM, lf, rP int32
	var AN, AO, AP, AQ, AR, AS, AT, rQ, AU, AV, gO, AW, lg, lh, AX, rR int32
	var AY, AZ, A0, A1, A2, A3, A4, A5, rS, A6, A7, A8, A9, Ba, li, lj int32
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, gP, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, Bb, rT int32
	var Bc, Bd, Be, Bf, Bg, rU, Bh, Bi, lN, rV, Bj, Bk, Bl, Bm, Bn, Bo int32
	var Bp, rW, Bq, Br, gQ, Bs, lO, lP, Bt, rX, Bu, Bv, Bw, Bx, By, Bz int32
	var BA, BB, rY, BC, BD, BE, BF, BG, lQ, lR, lS, lT, lU, lV, lW, lX int32
	var lY, lZ, gR, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int32
	var mh, mi, mj, mk, ml, mm, mn, mo, BH, rZ, BI, BJ, BK, BL, BM, r0 int32
	var BN, BO, mp, r1, BP, BQ, BR, BS, BT, BU, BV, r2, BW, BX, gS, BY int32
	var mq, mr, BZ, r3, B0, B1, B2, B3, B4, B5, B6, B7, r4, B8, B9, Ca int32
	var Cb, Cc, ms, mt, mu, mv, mw, mx, gT, my, gU, mz, mA, mB, mC, mD int32
	var mE, mF, mG, mH, gV, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, Cd, mV, r5, mW, r6, r7, r8, mX, r9, sa, sb, ec, ed, ee int32
	var ef, bj, eg, mY, eh, gW, c8, aM, ei, ej, ek, c9, el, em, en, eo int32
	var ep, eq, er, a8, es, et, eu, da, ev, ew, ex, ey, ez, Ce, Cf, Cg int32
	var Ch, gX, mZ, gY, m0, sc, gZ, g0, Ci, m1, sd, se, sf, sg, sh, si int32
	var sj, sk, sl, sm, bw, bx, by, bz, bA, bB, db, bC, bD, bE, aD, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bk, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, aN, Cj, Ck, g1, sn, bY, bZ, b0, b1, cE, b2, dc, b3 int32
	var dd, de, b4, b5, b6, b7, cF, df, b8, dg, dh, di, b9, ca, dj, cb int32
	var bl, bm, dk, cc, cd, ce, dl, dm, Cl, dn, so, sp, Cm, m2, Cn, sq int32
	var sr, ss, Co, m3, Cp, st, Cq, Cr, Cs, Ct, Cu, su, Cv, Cw, m4, sv int32
	var Cx, Cy, Cz, CA, CB, CC, CD, sw, CE, CF, g2, CG, m5, m6, CH, sx int32
	var CI, CJ, CK, CL, CM, CN, CO, CP, sy, CQ, CR, CS, CT, CU, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, CV, CW int32
	var CX, CY, CZ, C0, J, C1, C2, C3, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, m7, he, hf, hg, C4, aE, sz, do, cG, m8, m9, eA, eB int32
	var aF, na, nb, eC, eD, eE, eF, C5, hh, C6, nc, sA, C7, C8, nd, sB int32
	var hi, eG, hj, hk, hl, C9, ne, cH, sC, sD, sE, nf, ng, nh, Da, ni int32
	var sF, nj, nk, hm, nl, Db, Dc, nm, nn, no, np, Dd, nq, nr, ns, eH int32
	var nt, hn, De, nu, sG, Df, Dg, nv, sH, ho, hp, eI, hq, hr, Dh, hs int32
	var cI, sI, sJ, nw, sK, nx, ny, nz, Di, sL, nA, nB, ht, nC, Dj, Dk int32
	var nD, nE, nF, nG, Dl, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, Dm, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR int32
	var nS, nT, nU, nV, Dn, sM, Do, Dp, Dq, Dr, Ds, Dt, Du, sN, Dv, Dw int32
	var Dx, Dy, Dz, DA, DB, sO, DC, DD, nW, DE, sP, sQ, DF, DG, DH, DI int32
	var DJ, DK, DL, sR, DM, DN, DO, DP, DQ, DR, DS, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, DT, DU, DV, DW, DX, DY int32
	var L, DZ, D0, D1 int32
	var eY, D2, D3, D4, a9, ba, bb, eZ, sS, sT, sU, D5, hu, sV, nX, D6 int64
	var sW, nY, sX, D7, sY, sZ, s0, nZ, e0, e1, e2, hv, hw, hx, hy, hz int64
	var hA, s1, s2, D8, dp, dq, dr, hB, t, u, v, D9, Ea, bc, bd, ds int64
	var s3, s4, Eb, s5, Ec, hC, Ed, s6, Ee, Ef, s7, Eg, Eh, s8, Ei, n0 int64
	var s9, ta, Ej, tb, Ek, tc, n1, td, te, n2, n3, cJ, tf, tg, El, th int64
	var Em, hD, En, ti, Eo, Ep, tj, Eq, Er, tk, Es, n4, a3, a4, e3, e4 int64
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int64
	var ol, om, on, oo, op, oq, or, os, ot, ou, ov, hE, hF, ow, ox, oy int64
	var tl, Et, tm, Eu, tn, to, hG, cf, e5, e6, e7, tp, tq, tr, Ev, hH int64
	var Ew, oz, Ex, Ey, ts, cg, ch, ci, cj, ck, dt, du, cl, cm, cn, aw int64
	var ax, ay, az, aA, hI, hJ, hK, e8, e9, fa, fb, fc, fd, oA, oB, oC int64
	var a5, a6, a7 int64
	H = 0
	eY = 0
	tt = m.G1
	if tt == 2 {
		goto D
	}
	N = l0
	cK = l1
	c = l2
	P = l3
	oD = H
	oE = H
	dv = H
	oF = H
	bn = H
	oG = H
	oH = H
	bo = H
	oI = H
	fe = H
	a9 = eY
	ba = eY
	bb = eY
E:
	tM = m.G1
	if tM == 2 {
		goto F
	}
	g = H
G:
	tT = m.G1
	if tT == 0 {
		goto H
	}
	co = cK
	ff = oD
	bp = oE
	bq = oF
	dw = oG
	O = oH
	aB = oI
I:
	tX = m.G1
	if tX == 0 {
		goto J
	}
	cp = co
	fh = ff
	br = bp
	dz = dv
	e = dw
	fi = fe
K:
	tZ = m.G1
	if tZ == 0 {
		goto L
	}
	fk = cp
	hZ = fh
	fl = fi
M:
	t1 = m.G1
	if t1 == 0 {
		goto N
	}
	fm = fk
	fn = hZ
O:
	t3 = m.G1
	oZ = 0
	if base.B2i32(t3 == oZ)|base.B2i32(g == oZ) != 0 {
		goto P
	}
	cq = fm
Q:
	t6 = m.G1
	if t6 == 0 {
		goto R
	}
	o4 = fn
	o5 = br
	o6 = bq
S:
	h2 = cq
	h3 = o4
	h4 = o5
	h5 = o6
T:
	t8 = m.G1
	if t8 == 0 {
		goto U
	}
	dA = h2
	h6 = h3
	G = h4
	cL = h5
	be = fl
l:
	t9 = m.G1
	if t9 != 0 {
		goto V
	}
	fo = base.B2i32(dA != 1)
W:
	ua = m.G1
	if ua == 0 {
		goto X
	}
	fp = dA
	fq = fo
	aG = dz
Y:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
	bs = bn
aa:
	ug = m.G1
	if ug == 0 {
		goto ab
	}
	fu = fp
	fv = fq
	fw = G
	fx = aG
	fy = cL
	fz = O
	cN = bo
	fA = aB
	fB = be
	hv = a9
	hw = ba
	hx = bb
ac:
	uj = m.G1
	if uj == 0 {
		goto ad
	}
	fC = fu
ae:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	bf = fC
ag:
	uo = m.G1
	if uo == 0 {
		goto ah
	}
	pu = N
	pv = P
	pw = fv
	px = fw
	py = cN
ai:
	ik = pu
	il = bf
	im = pv
	in = pw
	io = px
	ip = py
aj:
	us = m.G1
	if us == 0 {
		goto ak
	}
	cr = ik
	dI = il
	h = im
	pz = in
	cs = io
	cO = fx
	bt = fy
	pA = bs
	i = fz
	dJ = ip
	j = fA
	cP = fB
	hy = hv
	hz = hw
	hA = hx
al:
	ut = m.G1
	if ut == 0 {
		goto am
	}
	fD = pz
	ct = pA
an:
	uu = m.G1
	if uu == 0 {
		goto ao
	}
	fE = dI
	fF = fD
	dp = hy
	dq = hz
	dr = hA
ap:
	uv = m.G1
	if uv == 0 {
		goto aq
	}
	fG = fE
	fH = cs
ar:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(g == 3) != 0 {
		goto as
	}
	cQ = fG
at:
	uA = m.G1
	if uA == 0 {
		goto au
	}
	pG = fF
	pH = fH
av:
	ir = cQ
	fI = pG
	fJ = pH
aw:
	uD = m.G1
	if uD == 0 {
		goto ax
	}
	fK = cr
	fL = ir
	hB = dp
ay:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(g == 4) != 0 {
		goto az
	}
	cR = fL
aA:
	uJ = m.G1
	if uJ == 0 {
		goto aB
	}
	dK = fK
	k = cR
	is = fI
	l = fJ
	t = hB
	u = dq
	v = dr
m:
	uM = m.G1
	if uM != 0 {
		goto aC
	}
	fM = 0
aD:
	uN = m.G1
	if uN == 0 {
		goto aE
	}
	fN = bt
	dL = dJ
	dM = cP
aF:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(g == 5) != 0 {
		goto aG
	}
	cS = ct
aH:
	uS = m.G1
	if uS != 0 {
		goto aI
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+1)))
	pL = 0
	pM = base.B2i32(uT&64 == pL)
	if pM == pL {
		fO = pM
		w = cS
		r = dL
		x = dM
		s = cS + 12
		goto n
	}
	pN = cS + 16
	uU = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = pN
	pP = uU
aJ:
	fO = pO
	w = cS
	r = dL
	x = dM
	s = pP
n:
	uV = m.G1
	if uV == 0 {
		goto aK
	}
	fP = dK
	fQ = fM
aL:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(g == 6) != 0 {
		goto aM
	}
	dN = fP
aN:
	u1 = m.G1
	if u1 == 0 {
		goto aO
	}
	pR = fQ
	pS = fO
aP:
	C = dN
	y = pR
	z = pS
aQ:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(g == 7) != 0 {
		goto aR
	}
	aE = C
	sz = k
	do = c
	cG = h
	m8 = y
	m9 = l
	eA = s
	eB = z
	aF = w
	na = e
	nb = i
	eC = g
	eD = r
	eE = j
	eF = x
	e8 = t
	e9 = u
	fa = v
aS:
	C5 = m.G1
	if C5 != 0 {
		goto aT
	}
	hh = base.B2i32(do == 0)
aU:
	C6 = m.G1
	if C6 == 0 {
		goto aV
	}
	hi = hh
	eG = m8
	hj = m9
	hk = na
	hl = nb
aW:
	C9 = m.G1
	if C9 == 0 {
		goto aX
	}
	nj = hi
	nk = eG
	hm = hj
	nl = eA
aY:
	Db = m.G1
	if base.B2i32(Db == 0)|base.B2i32(eC == 8) != 0 {
		goto aZ
	}
a0:
	nm = nj
	nn = nk
	no = hm
	np = nl
o:
	Dd = m.G1
	if Dd == 0 {
		goto a1
	}
a2:
	nq = nm
	nr = nn
	ns = no
	eH = np
	nt = hk
	hn = hl
a3:
	De = m.G1
	if De == 0 {
		goto a4
	}
	ho = nq
	hp = do
	eI = nr
	hq = ns
	hr = nt
a5:
	Dh = m.G1
	if Dh == 0 {
		goto a6
	}
	nA = ho
	nB = eI
	ht = hq
	nC = eH
a7:
	Dj = m.G1
	if base.B2i32(Dj == 0)|base.B2i32(eC == 9) != 0 {
		goto a8
	}
a9:
	nD = nA
	nE = nB
	nF = ht
	nG = nC
p:
	Dl = m.G1
	if Dl == 0 {
		goto ba
	}
bb:
	eJ = aE
	eK = nD
	eL = hp
	eM = cG
	eN = nE
	eO = nF
	eP = nG
	eQ = eB
	eR = aF
	eS = hr
	eT = hn
	eU = eC
	eV = eD
	eW = eE
	eX = eF
	fb = e8
	fc = e9
	fd = fa
e:
	Dm = m.G1
	if Dm == 0 {
		goto bc
	}
	nH = eJ
	nI = eK
	nJ = eL
	nK = eM
	nL = eN
	nM = eO
	nN = eP
	nO = eQ
	nP = eR
	nQ = eS
	nR = eT
	nS = eU
	nT = eV
	nU = eW
	nV = eX
	oA = fb
	oB = fc
	oC = fd
q:
	Dn = m.G1
	if base.B2i32(Dn == 0)|base.B2i32(nS == 10) != 0 {
		goto bd
	}
be:
	DS = m.G1
	if DS == 0 {
		goto bf
	}
	m.StepsLeft = b
	return
D:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 80
	tx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(tx)))
	ty = *(*int32)(unsafe.Add(a, uint32(K)))
	tz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	tA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	tB = *(*int32)(unsafe.Add(a, uint32(K)+16))
	tC = *(*int32)(unsafe.Add(a, uint32(K)+20))
	tD = *(*int32)(unsafe.Add(a, uint32(K)+24))
	tE = *(*int32)(unsafe.Add(a, uint32(K)+28))
	tF = *(*int32)(unsafe.Add(a, uint32(K)+32))
	tG = *(*int32)(unsafe.Add(a, uint32(K)+36))
	D2 = *(*int64)(unsafe.Add(a, uint32(K)+40))
	D3 = *(*int64)(unsafe.Add(a, uint32(K)+48))
	tH = *(*int32)(unsafe.Add(a, uint32(K)+56))
	tI = *(*int32)(unsafe.Add(a, uint32(K)+60))
	D4 = *(*int64)(unsafe.Add(a, uint32(K)+64))
	tJ = *(*int32)(unsafe.Add(a, uint32(K)+72))
	tK = *(*int32)(unsafe.Add(a, uint32(K)+76))
	tL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = ty
	cK = tL
	c = tz
	P = tA
	oD = tB
	oE = tC
	dv = tD
	oF = tE
	bn = tG
	oG = tF
	oH = tH
	bo = tI
	oI = tJ
	fe = tK
	a9 = D2
	ba = D3
	bb = D4
	goto E
b:
	DT = m.G2
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(DU))) = a2
	DV = m.G2
	DW = m.G2
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = DX + 4
	DY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aO
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = aW
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = a5
	*(*int64)(unsafe.Add(a, uint32(L)+48)) = a6
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = aZ
	*(*int64)(unsafe.Add(a, uint32(L)+64)) = a7
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = a1
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 80
	m.StepsLeft = b
	return
F:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 4
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	g = tS
	goto G
H:
	hL = *(*int32)(unsafe.Add(a, uint32(N)))
	oJ = hL & 16384
	if oJ == 0 {
		goto bg
	}
	oK = int32(uint32(hL)>>15) & 511
bh:
	hM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if hM&16384 != 0 {
		goto bi
	}
	tV = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	tW = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	oL = tV
	hN = tW
bj:
	co = hN
	ff = base.B2i32(hN <= 0)
	bp = oK
	bq = hL
	dw = oJ
	O = oL
	aB = hM
	goto I
bg:
	tU = *(*int32)(unsafe.Add(a, uint32(N+12)))
	oK = tU
	goto bh
bi:
	oL = cK + 12
	hN = int32(uint32(hM)>>15) & 511
	goto bj
J:
	if ff == 0 {
		goto bk
	}
	if co == 0 {
		nH = N
		nI = co
		nJ = c
		nK = P
		nL = ff
		nM = bp
		nN = dv
		nO = bq
		nP = bn
		nQ = dw
		nR = O
		nS = g
		nT = bo
		nU = aB
		nV = fe
		oA = a9
		oB = ba
		oC = bb
		goto q
	}
	hR = co
	hS = dv
	oQ = fe
bl:
	if dw != 0 {
		goto bm
	}
	tY = *(*int32)(unsafe.Add(a, uint32(N+16)))
	hT = tY
bn:
	if bp <= 0 {
		fg = bp
		hX = hS
		hY = oQ
		goto r
	}
	hU = hT + bp<<2 - 4
	dy = bp
	oR = hS
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	if hV != 0 {
		fg = dy
		hX = oR
		hY = hV
		goto r
	}
	hW = 1
	oS = base.B2i32(hW < dy)
	if hW < dy {
		hU = hU - 4
		dy = dy - hW
		oR = oS
		goto bo
	}
	fg = 0
	hX = oS
	hY = hV
r:
	cp = hR
	fh = base.B2i32(fg < hR)
	br = fg
	dz = hX
	e = hT
	fi = hY
	goto K
bk:
	dx = co
	hO = O + co<<2 - 4
	oM = dv
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if hP != 0 {
		hR = dx
		hS = oM
		oQ = hP
		goto bl
	}
	oN = hO - 4
	hQ = 1
	oO = base.B2i32(hQ < dx)
	oP = dx - hQ
	if hQ < dx {
		dx = oP
		hO = oN
		oM = oO
		goto bp
	}
	nH = N
	nI = oP
	nJ = c
	nK = P
	nL = oN
	nM = bp
	nN = oO
	nO = bq
	nP = bn
	nQ = dw
	nR = O
	nS = g
	nT = bo
	nU = aB
	nV = hP
	oA = a9
	oB = ba
	oC = bb
	goto q
bm:
	hT = N + 12
	goto bn
L:
	if fh == 0 {
		goto bq
	}
	oX = fh
	oY = fi
br:
	fk = base.B2i32(c == 0)
	hZ = oX
	fl = oY
	goto M
bq:
	t0 = base.B2i32(cp != br)
	if cp != br {
		dA = cp
		h6 = t0
		G = br
		cL = bq
		be = fi
		goto l
	}
	oT = cp << 2
	oU = 4
	fj = *(*int32)(unsafe.Add(a, uint32(e+oT-oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(oT+O-oU)))
	oW = base.B2i32(uint32(oV) <= uint32(fj))
	if uint32(oV) <= uint32(fj) {
		dA = cp
		h6 = oW
		G = br
		cL = bq
		be = fj
		goto l
	}
	oX = oW
	oY = fj
	goto br
N:
	if fk != 0 {
		h2 = fk
		h3 = hZ
		h4 = br
		h5 = bq
		goto T
	}
	t2 = *(*int32)(unsafe.Add(a, _consts[76]))
	fm = t2
	fn = 0
	goto O
P:
	h0 = 1
	m.StepsLeft = b - 1
	t4 = Fn3245(m, fm, h0, h0)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == h0 {
		aO = N
		aP = fm
		aQ = c
		aR = P
		aS = fn
		aT = br
		aU = dz
		aV = bq
		aW = bn
		aX = e
		aY = O
		aZ = bo
		a0 = aB
		a1 = fl
		a5 = a9
		a6 = ba
		a7 = bb
		a2 = 0
		goto b
	}
	cq = t4
	goto Q
R:
	o0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	o1 = 0
	o2 = base.B2i32(o0&16384 == o1)
	if o2 == o1 {
		goto bs
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(cq+16)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = 0
	h1 = 1
bt:
	o3 = cq + 12
	*(*int32)(unsafe.Add(a, uint32(o3))) = h1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	o4 = h1
	o5 = o3
	o6 = o2
	goto S
bs:
	*(*int32)(unsafe.Add(a, uint32(cq))) = o0&-16744449 | 32768
	h1 = fn
	goto bt
U:
	if P == 0 {
		eJ = N
		eK = h2
		eL = c
		eM = P
		eN = h3
		eO = h4
		eP = dz
		eQ = h5
		eR = bn
		eS = e
		eT = O
		eU = g
		eV = bo
		eW = aB
		eX = fl
		fb = a9
		fc = ba
		fd = bb
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	m.StepsLeft = b
	return
V:
	fo = h6
	goto W
X:
	if fo != 0 {
		cr = N
		dI = dA
		h = P
		pz = fo
		cs = G
		cO = dz
		bt = cL
		pA = bn
		i = O
		dJ = bo
		j = aB
		cP = be
		hy = a9
		hz = ba
		hA = bb
		goto al
	}
	ub = *(*int32)(unsafe.Add(a, uint32(O)))
	uc = *(*int32)(unsafe.Add(a, _consts[76]))
	fp = int32(uint32(cL^aB^-1)>>13) & 1
	fq = uc
	aG = ub
	goto Y
Z:
	m.StepsLeft = b - 1
	ue = Fn3245(m, fq, G, fp)
	a = m.M
	b = m.StepsLeft
	o7 = 1
	uf = m.G1
	if uf == o7 {
		aO = N
		aP = fp
		aQ = c
		aR = P
		aS = fq
		aT = G
		aU = aG
		aV = cL
		aW = bn
		aX = e
		aY = O
		aZ = bo
		a0 = aB
		a1 = be
		a5 = a9
		a6 = ba
		a7 = bb
		a2 = o7
		goto b
	}
	bs = ue
	goto aa
ab:
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	if uh&64 != 0 {
		goto bu
	}
	ui = *(*int32)(unsafe.Add(a, uint32(bs+16)))
	cM = ui
bv:
	o8 = aG - 1
	o9 = aG & o8
	if o9 == 0 {
		goto bw
	}
	if G == 0 {
		goto bx
	}
	pn = G<<2 - 4
	nY = base.I64_extend_i32_u(aG)
	id = e + pn
	ie = pn + cM
	po = G
	sX = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D7 = int64(*(*uint32)(unsafe.Add(a, uint32(id))))
	sY = D7 | sX<<32
	sZ = base.I64_div_u_s(sY, nY)
	*(*uint32)(unsafe.Add(a, uint32(ie))) = uint32(sZ)
	s0 = nY * sZ
	nZ = sY - s0
	pp = 4
	pq = ie - pp
	ig = po - 1
	if ig != 0 {
		id = id - pp
		ie = pq
		po = ig
		sX = nZ
		goto by
	}
	dB = pq
	dC = ig
	dD = aG
	dE = O
	dF = base.I32_wrap_i64(nZ)
	dG = aB
	dH = be
	e0 = nZ
	e1 = nY
	e2 = s0
f:
	fu = base.B2i32(P == 0)
	fv = dB
	fw = dC
	fx = dD
	fy = cM
	fz = dE
	cN = dF
	fA = dG
	fB = dH
	hv = e0
	hw = e1
	hx = e2
	goto ac
bu:
	cM = bs + 12
	goto bv
bw:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)))
	h8 = h7 & o8
	if G == 0 {
		dB = h7
		dC = G
		dD = aG
		dE = O
		dF = h8
		dG = aB
		dH = be
		e0 = a9
		e1 = ba
		e2 = bb
		goto f
	}
	eZ = base.I64_extend_i32_u(31 - base.I32_clz(aG))
	if G == 1 {
		goto bz
	}
	fr = G & -2
	pa = G<<2 - 4
	h9 = 0
	ia = e + pa
	ib = pa + cM
	sS = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sT = 32
	sU = int64(*(*uint32)(unsafe.Add(a, uint32(ia))))
	D5 = int64(uint64(sS<<(uint(sT)%64)|sU) >> (uint(eZ) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ib))) = uint32(D5)
	pb = 2
	fs = (h9 ^ 1073741822 + G) << (uint(pb) % 32)
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(fs+e))))
	sV = int64(uint64(sU<<(uint(sT)%64)|hu) >> (uint(eZ) % 64))
	*(*uint32)(unsafe.Add(a, uint32(cM+fs))) = uint32(sV)
	pc = 8
	ic = ib - pc
	ft = h9 + pb
	pd = base.B2i32(fr != ft)
	if fr != ft {
		h9 = ft
		ia = ia - pc
		ib = ic
		sS = hu
		goto bA
	}
	pe = base.B2i32(G&1 == 0)
	if G&1 == 0 {
		dB = pe
		dC = G
		dD = ic
		dE = fs
		dF = h8
		dG = fr
		dH = pd
		e0 = eZ
		e1 = hu
		e2 = sV
		goto f
	}
	pf = ft
	pg = pe
	ph = ic
	pi = fs
	pj = fr
	pk = pd
	nX = hu
bB:
	pl = (G + (pf ^ -1)) << 2
	pm = cM + pl
	D6 = int64(*(*uint32)(unsafe.Add(a, uint32(pl+e))))
	sW = int64(uint64(D6|nX<<32) >> (uint(eZ) % 64))
	*(*uint32)(unsafe.Add(a, uint32(pm))) = uint32(sW)
	dB = pg
	dC = pm
	dD = ph
	dE = pi
	dF = h8
	dG = pj
	dH = pk
	e0 = eZ
	e1 = nX
	e2 = sW
	goto f
bz:
	pf = 0
	pg = h7
	ph = aG
	pi = O
	pj = aB
	pk = be
	nX = 0
	goto bB
bx:
	dB = o9
	dC = G
	dD = aG
	dE = O
	dF = 0
	dG = aB
	dH = be
	e0 = a9
	e1 = ba
	e2 = bb
	goto f
ad:
	if fu != 0 {
		ik = N
		il = fu
		im = P
		in = fv
		io = fw
		ip = cN
		goto aj
	}
	uk = *(*int32)(unsafe.Add(a, _consts[76]))
	fC = uk
	goto ae
af:
	ih = 1
	m.StepsLeft = b - 1
	um = Fn3245(m, fC, ih, ih)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == ih {
		aO = N
		aP = fC
		aQ = c
		aR = P
		aS = fv
		aT = fw
		aU = fx
		aV = fy
		aW = bs
		aX = e
		aY = fz
		aZ = cN
		a0 = fA
		a1 = fB
		a5 = hv
		a6 = hw
		a7 = hx
		a2 = 2
		goto b
	}
	bf = um
	goto ag
ah:
	ii = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ii&16384 != 0 {
		goto bC
	}
	up = *(*int32)(unsafe.Add(a, uint32(bf+16)))
	*(*int32)(unsafe.Add(a, uint32(up))) = cN
	ij = 1
bD:
	pr = bf + 12
	*(*int32)(unsafe.Add(a, uint32(pr))) = ij
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	uq = *(*int32)(unsafe.Add(a, uint32(bf)))
	ps = uq & -8193
	ur = *(*int32)(unsafe.Add(a, uint32(N)))
	pt = ps | ur&8192
	*(*int32)(unsafe.Add(a, uint32(bf))) = pt
	pu = pt
	pv = ps
	pw = ii
	px = pr
	py = ij
	goto ai
bC:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ii&-16744449 | 32768
	ij = cN
	goto bD
ak:
	if c == 0 {
		eJ = ik
		eK = il
		eL = c
		eM = im
		eN = in
		eO = io
		eP = fx
		eQ = fy
		eR = bs
		eS = e
		eT = fz
		eU = g
		eV = ip
		eW = fA
		eX = fB
		fb = hv
		fc = hw
		fd = hx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	m.StepsLeft = b
	return
am:
	pB = 2
	fD = base.B2i32(dI != pB)
	ct = pB
	goto an
ao:
	if fD != 0 {
		dK = cr
		k = dI
		is = fD
		l = cs
		t = hy
		u = hz
		v = hA
		goto m
	}
	pC = base.B2i32(cs != 2)
	if cs != 2 {
		dK = cr
		k = dI
		is = pC
		l = cs
		t = hy
		u = hz
		v = hA
		goto m
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(e)))
	s2 = *(*int64)(unsafe.Add(a, uint32(i)))
	D8 = base.I64_div_u_s(s1, s2)
	fE = base.B2i32(c == 0)
	fF = pC
	dp = D8
	dq = s1
	dr = s2
	goto ap
aq:
	if fE != 0 {
		ir = fE
		fI = fF
		fJ = cs
		goto aw
	}
	uw = *(*int32)(unsafe.Add(a, _consts[76]))
	fG = int32(uint32(bt^j^-1)>>13) & 1
	fH = uw
	goto ar
as:
	m.StepsLeft = b - 1
	uy = Fn3245(m, fH, 2, fG)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		aO = cr
		aP = fG
		aQ = c
		aR = h
		aS = fF
		aT = fH
		aU = cO
		aV = bt
		aW = ct
		aX = e
		aY = i
		aZ = dJ
		a0 = j
		a1 = cP
		a5 = dp
		a6 = dq
		a7 = dr
		a2 = 3
		goto b
	}
	cQ = uy
	goto at
au:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+1)))
	uB = base.B2i32(pD&64 == 0)
	if pD&64 == 0 {
		goto bE
	}
	pF = uB
	iq = cQ + 12
bF:
	*(*int64)(unsafe.Add(a, uint32(iq))) = dp
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	pG = iq
	pH = pF
	goto av
bE:
	pE = cQ + 16
	uC = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = pE
	iq = uC
	goto bF
ax:
	if h == 0 {
		eJ = cr
		eK = ir
		eL = c
		eM = h
		eN = fI
		eO = fJ
		eP = cO
		eQ = bt
		eR = ct
		eS = e
		eT = i
		eU = g
		eV = dJ
		eW = j
		eX = cP
		fb = dp
		fc = dq
		fd = dr
		goto e
	}
	uE = *(*int32)(unsafe.Add(a, _consts[76]))
	uF = *(*int32)(unsafe.Add(a, uint32(cr)))
	fK = int32(uint32(uF)>>13) & 1
	fL = uE
	hB = dq - dp*dr
	goto ay
az:
	m.StepsLeft = b - 1
	uH = Fn3245(m, fL, 2, fK)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		aO = fK
		aP = fL
		aQ = c
		aR = h
		aS = fI
		aT = fJ
		aU = cO
		aV = bt
		aW = ct
		aX = e
		aY = i
		aZ = dJ
		a0 = j
		a1 = cP
		a5 = hB
		a6 = dq
		a7 = dr
		a2 = 4
		goto b
	}
	cR = uH
	goto aA
aB:
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+1)))
	if uK&64 != 0 {
		goto bG
	}
	uL = *(*int32)(unsafe.Add(a, uint32(cR+16)))
	pI = uL
bH:
	*(*int64)(unsafe.Add(a, uint32(pI))) = hB
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	m.StepsLeft = b
	return
bG:
	pI = cR + 12
	goto bH
aC:
	fM = is
	goto aD
aE:
	if c != 0 {
		uO = *(*int32)(unsafe.Add(a, _consts[76]))
		pK = 1
		fN = int32(uint32(bt^j^-1)>>13) & pK
		dL = l + pK
		dM = uO
		goto aF
	}
	pJ = 0
	fO = bt
	w = ct
	r = pJ
	x = cP
	s = pJ
	goto n
aG:
	m.StepsLeft = b - 1
	uQ = Fn3245(m, dM, dL, fN)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		aO = dK
		aP = k
		aQ = c
		aR = h
		aS = fM
		aT = l
		aU = cO
		aV = fN
		aW = ct
		aX = e
		aY = i
		aZ = dL
		a0 = j
		a1 = dM
		a5 = t
		a6 = u
		a7 = v
		a2 = 5
		goto b
	}
	cS = uQ
	goto aH
aI:
	pO = fN
	pP = cO
	goto aJ
aK:
	if h != 0 {
		uW = *(*int32)(unsafe.Add(a, _consts[76]))
		uX = *(*int32)(unsafe.Add(a, uint32(dK)))
		fP = int32(uint32(uX)>>13) & 1
		fQ = uW
		goto aL
	}
	C = 2
	y = fM
	z = 0
	goto aQ
aM:
	m.StepsLeft = b - 1
	uZ = Fn3245(m, fQ, k, fP)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		aO = fP
		aP = k
		aQ = c
		aR = h
		aS = fQ
		aT = l
		aU = s
		aV = fO
		aW = w
		aX = e
		aY = i
		aZ = r
		a0 = j
		a1 = x
		a5 = t
		a6 = u
		a7 = v
		a2 = 6
		goto b
	}
	dN = uZ
	goto aN
aO:
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+1)))
	if u2&64 != 0 {
		goto bI
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(dN+16)))
	pQ = u3
bJ:
	pR = pQ
	pS = k
	goto aP
bI:
	pQ = dN + 12
	goto bJ
aR:
	u5 = m.G1
	if u5 == 2 {
		goto bK
	}
	it = 0
	aH = e
	pT = H
	pU = H
	d = k
	pV = H
	iu = H
	D = i
	o = l
	n = y
	pW = H
	p = s
	aI = H
	A = r
	pX = H
	E = z
	bc = eY
	bd = eY
bL:
	vq = m.G1
	if vq == 2 {
		goto bM
	}
	F = H
bN:
	vx = m.G1
	if vx == 0 {
		goto bO
	}
	aJ = pT
	fS = pU
	f = pV
	q = pW
	B = pX
bP:
	vA = m.G1
	if vA == 0 {
		goto bQ
	}
	cT = it
	iv = fS
	cU = iu
bR:
	vB = m.G1
	if vB == 0 {
		goto bS
	}
	iw = iv
	bg = cU
bT:
	vD = m.G1
	if vD == 0 {
		goto bU
	}
	fT = cT
	fU = iw
bV:
	vF = m.G1
	p4 = 0
	if base.B2i32(vF == p4)|base.B2i32(F == p4) != 0 {
		goto bW
	}
	qg = fU
bX:
	qh = fT
	f2 = qg
bY:
	wq = m.G1
	if wq == 0 {
		goto bZ
	}
	cW = qh
	iH = f2
	bu = bg
s:
	wr = m.G1
	if wr != 0 {
		goto b0
	}
	f3 = n
b1:
	ws = m.G1
	if ws == 0 {
		goto b2
	}
	f4 = cW
	f5 = f3
b3:
	wu = m.G1
	if base.B2i32(wu == 0)|base.B2i32(F == 1) != 0 {
		goto b4
	}
	qu = f5
b5:
	iT = f4
	cY = aJ
	dU = qu
t:
	xf = m.G1
	if xf == 0 {
		goto b6
	}
	qw = iT
b7:
	dV = qw
	dW = cY
	dX = dU
	dY = bu
u:
	xh = m.G1
	if xh == 0 {
		goto b8
	}
	qx = dV
	iU = dW
	gd = dX
	ge = dY
b9:
	xi = m.G1
	if xi == 0 {
		goto ca
	}
	gf = qx
	gg = iU
cb:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(F == 2) != 0 {
		goto cc
	}
	qJ = gf
cd:
	gp = qJ
	qK = gg
	qL = gd
	qM = ge
ce:
	x5 = m.G1
	if x5 != 0 {
		goto cf
	}
	qN = 3
	i5 = o & qN
	ds = base.I64_extend_i32_u(B)
	s3 = 0
	if uint32(o-1) < uint32(qN) {
		goto cg
	}
	c0 = aH
	c1 = gp
	qO = o & -4
	s4 = s3
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eb = int64(*(*uint32)(unsafe.Add(a, uint32(c0))))
	s5 = Eb << (uint(ds) % 64)
	Ec = s4 | s5
	*(*uint32)(unsafe.Add(a, uint32(c1))) = uint32(Ec)
	i6 = 4
	hC = 32
	Ed = int64(*(*uint32)(unsafe.Add(a, uint32(c0+i6))))
	s6 = Ed << (uint(ds) % 64)
	Ee = int64(uint64(s5)>>(uint(hC)%64)) | s6
	*(*uint32)(unsafe.Add(a, uint32(c1+i6))) = uint32(Ee)
	qP = 8
	Ef = int64(*(*uint32)(unsafe.Add(a, uint32(c0+qP))))
	s7 = Ef << (uint(ds) % 64)
	Eg = int64(uint64(s6)>>(uint(hC)%64)) | s7
	*(*uint32)(unsafe.Add(a, uint32(c1+qP))) = uint32(Eg)
	qQ = 12
	Eh = int64(*(*uint32)(unsafe.Add(a, uint32(c0+qQ))))
	s8 = Eh << (uint(ds) % 64)
	Ei = int64(uint64(s7)>>(uint(hC)%64)) | s8
	*(*uint32)(unsafe.Add(a, uint32(c1+qQ))) = uint32(Ei)
	qR = 16
	i7 = c1 + qR
	qS = c0 + qR
	n0 = int64(uint64(s8) >> (uint(hC) % 64))
	gq = qO - i6
	if gq != 0 {
		c0 = qS
		c1 = i7
		qO = gq
		s4 = n0
		goto ch
	}
	if i5 == 0 {
		qZ = i7
		q0 = i5
		q1 = gq
		n1 = n0
		goto ci
	}
	qT = qS
	qU = i7
	qV = gq
	s9 = n0
cj:
	i8 = qT
	i9 = qU
	qW = i5
	ta = s9
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ej = int64(*(*uint32)(unsafe.Add(a, uint32(i8))))
	tb = Ej << (uint(ds) % 64)
	Ek = ta | tb
	*(*uint32)(unsafe.Add(a, uint32(i9))) = uint32(Ek)
	qX = 4
	qY = i9 + qX
	tc = int64(uint64(tb) >> 32)
	ja = qW - 1
	if ja != 0 {
		i8 = i8 + qX
		i9 = qY
		qW = ja
		ta = tc
		goto ck
	}
	qZ = qY
	q0 = ja
	q1 = qV
	n1 = tc
ci:
	q2 = qZ
	q3 = q0
	q4 = q1
	td = n1
	te = ds
	q5 = base.I32_wrap_i64(n1)
cl:
	cA = gp
	jb = q2
	bv = qL
	gr = q3
	jc = q4
	n2 = td
	n3 = te
	jd = q5
cm:
	x6 = m.G1
	if x6 == 0 {
		goto cn
	}
	jh = cA
	c4 = jd
	cB = jb
	rb = bv
	aK = gr
	aL = jc
	a3 = n2
	a4 = n3
co:
	x8 = m.G1
	if x8 != 0 {
		goto cp
	}
	ji = base.B2i32(p == 0)
cq:
	x9 = m.G1
	if x9 == 0 {
		goto cr
	}
	gw = jh
	gx = ji
cs:
	yb = m.G1
	if base.B2i32(yb == 0)|base.B2i32(F == 3) != 0 {
		goto ct
	}
	rp = gw
cu:
	gF = rp
	rq = gx
cv:
	yW = m.G1
	if yW == 0 {
		goto cw
	}
	rs = cB
	rt = rq
cx:
	aC = gF
	bh = rs
	bi = rt
v:
	yX = m.G1
	if yX == 0 {
		goto cy
	}
	ju = c4
cz:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(F == 4) != 0 {
		goto cA
	}
cB:
	y0 = m.G1
	if y0 == 0 {
		goto cC
	}
	c6 = aC
	d7 = ju
	d8 = bh
	c7 = bi
	d9 = aK
	ea = o
	eb = aL
	e3 = a3
	e4 = a4
cD:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(F == 5) != 0 {
		goto cE
	}
cF:
	y6 = m.G1
	if y6 == 0 {
		goto cG
	}
	jv = c6
	jw = d7
	jx = d8
	jy = c7
	gH = d9
	jz = ea
	jA = eb
	n5 = e3
	n6 = e4
cH:
	y7 = m.G1
	if base.B2i32(y7 == 0)|base.B2i32(F == 6) != 0 {
		goto cI
	}
cJ:
	zC = m.G1
	if zC == 0 {
		goto cK
	}
	jE = C
	jF = k
	jG = c
	jH = h
	jI = jv
	jJ = y
	jK = jw
	jL = l
	jM = jx
	jN = jy
	gJ = d
	jO = s
	jP = z
	jQ = w
	jR = f
	jS = gH
	jT = e
	jU = F
	jV = D
	jW = jz
	jX = i
	jY = g
	jZ = n
	j0 = r
	j1 = q
	j2 = p
	j3 = jA
	j4 = j
	j5 = x
	j6 = A
	j7 = B
	j8 = E
	n7 = n5
	n8 = n6
	n9 = t
	oa = u
	ob = v
cL:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(jU == 7) != 0 {
		goto cM
	}
cN:
	z8 = m.G1
	if z8 == 0 {
		goto cO
	}
	kc = jE
	kd = jF
	ke = jG
	kf = jH
	kg = jI
	kh = jJ
	ki = jK
	kj = jL
	kk = jM
	kl = jN
	km = gJ
	kn = jO
	ko = jP
	kp = jQ
	gL = jR
	kq = jS
	kr = jT
	ks = jU
	kt = jV
	ku = jW
	kv = jX
	kw = jY
	kx = jZ
	ky = j0
	kz = j1
	kA = j2
	kB = j3
	kC = j4
	kD = j5
	kE = j6
	kF = j7
	kG = j8
	oc = n7
	od = n8
	oe = n9
	of = oa
	og = ob
cP:
	z9 = m.G1
	if base.B2i32(z9 == 0)|base.B2i32(ks == 8) != 0 {
		goto cQ
	}
cR:
	AE = m.G1
	if AE == 0 {
		goto cS
	}
	kK = kc
	kL = kd
	kM = ke
	kN = kf
	kO = kg
	kP = kh
	kQ = ki
	kR = kj
	kS = kk
	kT = kl
	kU = km
	kV = kn
	kW = ko
	kX = kp
	gN = gL
	kY = kq
	kZ = kr
	k0 = ks
	k1 = kt
	k2 = ku
	k3 = kv
	k4 = kw
	k5 = kx
	k6 = ky
	k7 = kz
	k8 = kA
	k9 = kB
	la = kC
	lb = kD
	lc = kE
	ld = kF
	le = kG
	oh = oc
	oi = od
	oj = oe
	ok = of
	ol = og
cT:
	AF = m.G1
	if base.B2i32(AF == 0)|base.B2i32(k0 == 9) != 0 {
		goto cU
	}
cV:
	Ba = m.G1
	if Ba == 0 {
		goto cW
	}
	li = kK
	lj = kL
	lk = kM
	ll = kN
	lm = kO
	ln = kP
	lo = kQ
	lp = kR
	lq = kS
	lr = kT
	ls = kU
	lt = kV
	lu = kW
	lv = kX
	lw = gN
	lx = kY
	ly = kZ
	lz = k0
	lA = k1
	gP = k2
	lB = k3
	lC = k4
	lD = k5
	lE = k6
	lF = k7
	lG = k8
	lH = k9
	lI = la
	lJ = lb
	lK = lc
	lL = ld
	lM = le
	om = oh
	on = oi
	oo = oj
	op = ok
	oq = ol
cX:
	Bb = m.G1
	if base.B2i32(Bb == 0)|base.B2i32(lz == 10) != 0 {
		goto cY
	}
cZ:
	BG = m.G1
	if BG == 0 {
		goto c0
	}
	lQ = li
	lR = lj
	lS = lk
	lT = ll
	lU = lm
	lV = ln
	lW = lo
	lX = lp
	lY = lq
	lZ = lr
	gR = ls
	l4 = lt
	l5 = lu
	l6 = lv
	l7 = lw
	l8 = lx
	l9 = ly
	ma = lz
	mb = lA
	mc = gP
	md = lB
	me = lC
	mf = lD
	mg = lE
	mh = lF
	mi = lG
	mj = lH
	mk = lI
	ml = lJ
	mm = lK
	mn = lL
	mo = lM
	or = om
	os = on
	ot = oo
	ou = op
	ov = oq
c1:
	BH = m.G1
	if base.B2i32(BH == 0)|base.B2i32(ma == 11) != 0 {
		goto c2
	}
c3:
	Cc = m.G1
	if Cc == 0 {
		goto c4
	}
	ms = lQ
	mt = lR
	mu = lS
	mv = lT
	mw = lU
	mx = lV
	gT = lW
	my = lX
	gU = lY
	mz = lZ
	mA = gR
	mB = l4
	mC = l5
	mD = l6
	mE = l7
	mF = l8
	mG = l9
	mH = ma
	gV = mb
	mI = mc
	mJ = md
	mK = me
	mL = mf
	mM = mg
	mN = mh
	mO = mi
	mP = mj
	mQ = mk
	mR = ml
	mS = mm
	mT = mn
	mU = mo
	hE = or
	hF = os
	ow = ot
	ox = ou
	oy = ov
w:
	Cd = m.G1
	if Cd == 0 {
		goto c5
	}
	r9 = gT
	sa = gU
	sb = gV
	to = hE
c6:
	ec = ms
	ed = mt
	ee = mu
	ef = mv
	bj = mw
	eg = mx
	mY = r9
	eh = my
	gW = sa
	c8 = mz
	aM = mA
	ei = mB
	ej = mC
	ek = mD
	c9 = mE
	el = mF
	em = mG
	en = mH
	eo = sb
	ep = mI
	eq = mJ
	er = mK
	a8 = mL
	es = mM
	et = mN
	eu = mO
	da = mP
	ev = mQ
	ew = mR
	ex = mS
	ey = mT
	ez = mU
	hG = to
	cf = hF
	e5 = ow
	e6 = ox
	e7 = oy
c7:
	Ce = m.G1
	if base.B2i32(Ce == 0)|base.B2i32(en == 12) != 0 {
		goto c8
	}
c9:
	Cg = m.G1
	if Cg == 0 {
		goto da
	}
	si = mY
	sj = gW
	sk = el
	sl = eo
	sm = da
	ts = hG
db:
	bw = ec
	bx = ed
	by = ee
	bz = ef
	bA = bj
	bB = eg
	db = si
	bC = eh
	bD = sj
	bE = c8
	aD = aM
	bF = ei
	bG = ej
	bH = ek
	bI = c9
	bJ = sk
	bK = em
	bL = en
	bM = sl
	bN = ep
	bO = eq
	bP = er
	bk = a8
	bQ = es
	bR = et
	bS = eu
	bT = sm
	bU = ev
	bV = ew
	bW = ex
	bX = ey
	aN = ez
	cg = ts
	ch = cf
	ci = e5
	cj = e6
	ck = e7
c:
	Cj = m.G1
	if Cj == 0 {
		goto dc
	}
	sn = db
dd:
	bY = bw
	bZ = bx
	b0 = by
	b1 = bz
	cE = bA
	b2 = bB
	dc = sn
	b3 = bC
	dd = bD
	de = bE
	b4 = aD
	b5 = bF
	b6 = bG
	b7 = bH
	cF = bI
	df = bJ
	b8 = bK
	dg = bL
	dh = bM
	di = bN
	b9 = bO
	ca = bP
	dj = bk
	cb = bQ
	bl = bR
	bm = bS
	dk = bT
	cc = bU
	cd = bV
	ce = bW
	dl = bX
	dm = aN
	dt = cg
	du = ch
	cl = ci
	cm = cj
	cn = ck
d:
	Cl = m.G1
	if Cl == 0 {
		goto de
	}
	m3 = dc
df:
	Cp = m.G1
	if base.B2i32(Cp == 0)|base.B2i32(dg == 13) != 0 {
		goto dg
	}
dh:
	CU = m.G1
	if CU == 0 {
		goto di
	}
	g3 = bY
	g4 = bZ
	g5 = b0
	g6 = b1
	g7 = b2
	g8 = b3
	g9 = b5
	ha = b6
	hb = b7
	hc = b8
	hd = b9
	m7 = ca
	he = cb
	hf = cc
	hg = cd
	hI = cl
	hJ = cm
	hK = cn
x:
	C4 = m.G1
	if C4 == 1 {
		aO = g3
		aP = g4
		aQ = g5
		aR = g6
		aS = g7
		aT = g8
		aU = g9
		aV = ha
		aW = hb
		aX = hc
		aY = hd
		aZ = he
		a0 = hf
		a1 = hg
		a5 = hI
		a6 = hJ
		a7 = hK
		a2 = 7
		goto b
	}
	aE = g3
	sz = g4
	do = g5
	cG = g6
	m8 = g7
	m9 = g8
	eA = g9
	eB = ha
	aF = hb
	na = hc
	nb = hd
	eC = m7
	eD = he
	eE = hf
	eF = hg
	e8 = hI
	e9 = hJ
	fa = hK
	goto aS
bK:
	u6 = m.G2
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u8 - 80
	u9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(u9)))
	va = *(*int32)(unsafe.Add(a, uint32(I)))
	vb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	vc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	vd = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ve = *(*int32)(unsafe.Add(a, uint32(I)+20))
	vf = *(*int32)(unsafe.Add(a, uint32(I)+24))
	vg = *(*int32)(unsafe.Add(a, uint32(I)+28))
	D9 = *(*int64)(unsafe.Add(a, uint32(I)+32))
	vh = *(*int32)(unsafe.Add(a, uint32(I)+40))
	vi = *(*int32)(unsafe.Add(a, uint32(I)+44))
	vj = *(*int32)(unsafe.Add(a, uint32(I)+52))
	vk = *(*int32)(unsafe.Add(a, uint32(I)+56))
	Ea = *(*int64)(unsafe.Add(a, uint32(I)+60))
	vl = *(*int32)(unsafe.Add(a, uint32(I)+68))
	vm = *(*int32)(unsafe.Add(a, uint32(I)+72))
	vn = *(*int32)(unsafe.Add(a, uint32(I)+76))
	vo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	vp = *(*int32)(unsafe.Add(a, uint32(I)+48))
	it = vp
	aH = vd
	pT = vh
	pU = vi
	d = vg
	pV = vj
	iu = vk
	D = vf
	o = ve
	n = vb
	pW = vl
	p = va
	aI = vm
	A = vo
	pX = vn
	E = vc
	bc = D9
	bd = Ea
	goto bL
a:
	CV = m.G2
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	*(*int32)(unsafe.Add(a, uint32(CW))) = av
	CX = m.G2
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	*(*int32)(unsafe.Add(a, uint32(CX))) = CZ + 4
	C0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(C0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(J)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = at
	C1 = m.G2
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = C3 + 80
	g3 = Q
	g4 = R
	g5 = S
	g6 = T
	g7 = V
	g8 = X
	g9 = ab
	ha = ac
	hb = ad
	hc = ag
	hd = aj
	m7 = ak
	he = am
	hf = aq
	hg = ar
	hI = ay
	hJ = az
	hK = aA
	goto x
bM:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 4
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	F = vw
	goto bN
bO:
	vy = m.G0
	fR = vy - 16
	m.G0 = fR
	pY = 0
	*(*int32)(unsafe.Add(a, uint32(fR)+12)) = pY
	vz = *(*int32)(unsafe.Add(a, uint32(d<<2+D-4)))
	pZ = base.I32_clz(vz)
	aJ = fR
	fS = base.B2i32(pZ == pY)
	f = o + 1
	q = fR
	B = pZ
	goto bP
bQ:
	if fS != 0 {
		jh = it
		c4 = aH
		cB = aJ
		rb = fS
		aK = iu
		aL = aI
		a3 = bc
		a4 = bd
		goto co
	}
	p0 = base.B2i32(uint32(A) < uint32(f))
	p1 = base.B2i32(p == 0)
	cT = p1
	iv = p0
	cU = p0 | p1
	goto bR
bS:
	if n != 0 {
		cW = cT
		iH = iv
		bu = cU
		goto s
	}
	vC = base.B2i32(cU == 0)
	if cU == 0 {
		cW = cT
		iH = vC
		bu = cU
		goto s
	}
	p2 = d + f
	iw = base.B2i32(255 < uint32(p2))
	bg = p2
	goto bT
bU:
	if iw == 0 {
		goto dj
	}
	vE = base.B2i32(1073741824 <= uint32(bg))
	if 1073741824 <= uint32(bg) {
		jv = cT
		jw = aH
		jx = aJ
		jy = vE
		gH = bg
		jz = o
		jA = aI
		n5 = bc
		n6 = bd
		goto cH
	}
	fT = q + 12
	fU = bg << 2
	goto bV
dj:
	p3 = aJ - (bg<<2+15)&-16
	m.G0 = p3
	qh = cT
	f2 = p3
	goto bY
bW:
	dO = 0
	vG = m.G1
	if vG == 2 {
		goto dk
	}
	ix = fT
	dP = fU
	iy = 1
	p5 = dO
	p6 = dO
	fV = dO
	fW = dO
dl:
	vS = m.G1
	if vS == 2 {
		goto dm
	}
	fX = dO
dn:
	vZ = m.G1
	if vZ == 0 {
		goto do
	}
	fY = p5
	fZ = p6
dp:
	v1 = m.G1
	if v1 == 0 {
		goto dq
	}
	f0 = ix
dr:
	v3 = m.G1
	p8 = 0
	if base.B2i32(v3 == p8)|base.B2i32(fX == p8) != 0 {
		goto ds
	}
dt:
	v5 = m.G1
	if v5 == 0 {
		goto du
	}
	dQ = f0
dv:
	v6 = m.G1
	if v6 == 0 {
		goto dw
	}
	f1 = fY
dx:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(fX == 1) != 0 {
		goto dy
	}
	cV = f1
dz:
	wa = m.G1
	if wa == 0 {
		goto dA
	}
	iz = fV
	iA = fW
dB:
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(fX == 2) != 0 {
		goto dC
	}
	iB = dQ
dD:
	wf = m.G1
	if wf == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wp = m.G1
	if wp == 1 {
		Q = C
		R = k
		S = c
		T = h
		U = fT
		V = y
		W = aH
		X = l
		Y = aJ
		Z = fU
		aa = d
		ab = s
		ac = z
		ad = w
		ae = f
		af = bg
		ag = e
		ah = D
		ai = o
		aj = i
		ak = g
		al = n
		am = r
		an = q
		ao = p
		ap = aI
		aq = j
		ar = x
		as = A
		at = B
		au = E
		aw = bc
		ax = bd
		ay = t
		az = u
		aA = v
		av = 0
		goto a
	}
	qg = qf
	goto bX
dk:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 28
	vK = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(vK)))
	vL = *(*int32)(unsafe.Add(a, uint32(cu)))
	vM = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	vO = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	vP = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	vQ = *(*int32)(unsafe.Add(a, uint32(cu)+24))
	vR = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	ix = vL
	dP = vR
	iy = vM
	p5 = vN
	p6 = vO
	fV = vP
	fW = vQ
	goto dl
g:
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = iG
	wi = m.G2
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wi))) = wk + 4
	wl = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = iC
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = iy
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(cv)+20)) = iE
	*(*int32)(unsafe.Add(a, uint32(cv)+24)) = iF
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo + 28
	qf = 0
	goto y
dm:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 4
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	fX = vY
	goto dn
do:
	v0 = m.G0
	p7 = v0 - 16
	m.G0 = p7
	fY = base.B2i32(0 <= dP)
	fZ = p7
	goto dp
dq:
	if fY != 0 {
		dQ = ix
		goto dv
	}
	v2 = *(*int32)(unsafe.Add(a, _consts[15]))
	f0 = v2
	goto dr
ds:
	p9 = 0
	m.StepsLeft = b - 1
	Fn3986(m, f0, 16965297, p9)
	a = m.M
	b = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		iC = f0
		iD = fY
		iE = fV
		iF = fW
		iG = p9
		goto g
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	qa = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = qa
	f1 = qa
	goto dx
dy:
	qb = 0
	m.StepsLeft = b - 1
	v8 = Fn4452(m, f1, qb, 32794, 1610612736, qb, 16)
	a = m.M
	b = m.StepsLeft
	qc = 1
	v9 = m.G1
	if v9 == qc {
		iC = dQ
		iD = f1
		iE = fV
		iF = fW
		iG = qc
		goto g
	}
	cV = v8
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	qd = cV + 12
	wb = 0
	*(*uint8)(unsafe.Add(a, uint32(qd))) = uint8(wb)
	qe = cV + 4
	*(*int64)(unsafe.Add(a, uint32(qe))) = 0
	*(*int32)(unsafe.Add(a, uint32(dQ))) = cV
	iz = qd
	iA = qe
	goto dB
dC:
	m.StepsLeft = b - 1
	wd = Fn4585(m, dP)
	a = m.M
	b = m.StepsLeft
	we = m.G1
	if we == 1 {
		iC = dQ
		iD = cV
		iE = iz
		iF = iA
		iG = 2
		goto g
	}
	iB = wd
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(cV+8))) = dP
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(iy)
	m.G0 = fZ + 16
	qf = iB
	goto y
bZ:
	dV = d<<2 + f2
	dW = aJ
	dX = f2
	dY = bg
	goto u
b0:
	f3 = iH
	goto b1
b2:
	if f3 != 0 {
		iT = cW
		cY = aJ
		dU = f3
		goto t
	}
	if uint32(d) <= 255 {
		goto dF
	}
	wt = base.B2i32(1073741824 <= uint32(d))
	if 1073741824 <= uint32(d) {
		jE = C
		jF = k
		jG = c
		jH = h
		jI = cW
		jJ = y
		jK = aH
		jL = l
		jM = aJ
		jN = wt
		gJ = d
		jO = s
		jP = z
		jQ = w
		jR = f
		jS = bu
		jT = e
		jU = F
		jV = D
		jW = o
		jX = i
		jY = g
		jZ = n
		j0 = r
		j1 = q
		j2 = p
		j3 = aI
		j4 = j
		j5 = x
		j6 = A
		j7 = B
		j8 = E
		n7 = bc
		n8 = bd
		n9 = t
		oa = u
		ob = v
		goto cL
	}
	f4 = q + 12
	f5 = d << 2
	goto b3
dF:
	iI = aJ - (d<<2+15)&-16
	m.G0 = iI
	iT = cW
	cY = iI
	dU = iI
	goto t
b4:
	dR = 0
	wv = m.G1
	if wv == 2 {
		goto dG
	}
	iJ = f4
	dS = f5
	iK = 1
	qi = dR
	qj = dR
	f6 = dR
	f7 = dR
dH:
	wH = m.G1
	if wH == 2 {
		goto dI
	}
	f8 = dR
dJ:
	wO = m.G1
	if wO == 0 {
		goto dK
	}
	f9 = qi
	ga = qj
dL:
	wQ = m.G1
	if wQ == 0 {
		goto dM
	}
	gb = iJ
dN:
	wS = m.G1
	ql = 0
	if base.B2i32(wS == ql)|base.B2i32(f8 == ql) != 0 {
		goto dO
	}
dP:
	wU = m.G1
	if wU == 0 {
		goto dQ
	}
	dT = gb
dR:
	wV = m.G1
	if wV == 0 {
		goto dS
	}
	gc = f9
dT:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(f8 == 1) != 0 {
		goto dU
	}
	cX = gc
dV:
	wZ = m.G1
	if wZ == 0 {
		goto dW
	}
	iL = f6
	iM = f7
dX:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(f8 == 2) != 0 {
		goto dY
	}
	iN = dT
dZ:
	w4 = m.G1
	if w4 == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qt = 1
	xe = m.G1
	if xe == qt {
		Q = C
		R = k
		S = c
		T = h
		U = f4
		V = y
		W = aH
		X = l
		Y = aJ
		Z = f5
		aa = d
		ab = s
		ac = z
		ad = w
		ae = f
		af = bu
		ag = e
		ah = D
		ai = o
		aj = i
		ak = g
		al = n
		am = r
		an = q
		ao = p
		ap = aI
		aq = j
		ar = x
		as = A
		at = B
		au = E
		aw = bc
		ax = bd
		ay = t
		az = u
		aA = v
		av = qt
		goto a
	}
	qu = qs
	goto b5
dG:
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy - 28
	wz = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(wz)))
	wA = *(*int32)(unsafe.Add(a, uint32(cw)))
	wB = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	wC = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	wD = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	wE = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	wF = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	wG = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	iJ = wA
	dS = wG
	iK = wB
	qi = wC
	qj = wD
	f6 = wE
	f7 = wF
	goto dH
h:
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = iS
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 + 4
	xa = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = iO
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = iK
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = iP
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(cx)+20)) = iQ
	*(*int32)(unsafe.Add(a, uint32(cx)+24)) = iR
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd + 28
	qs = 0
	goto z
dI:
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK - 4
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	f8 = wN
	goto dJ
dK:
	wP = m.G0
	qk = wP - 16
	m.G0 = qk
	f9 = base.B2i32(0 <= dS)
	ga = qk
	goto dL
dM:
	if f9 != 0 {
		dT = iJ
		goto dR
	}
	wR = *(*int32)(unsafe.Add(a, _consts[15]))
	gb = wR
	goto dN
dO:
	qm = 0
	m.StepsLeft = b - 1
	Fn3986(m, gb, 16965297, qm)
	a = m.M
	b = m.StepsLeft
	wT = m.G1
	if wT == 1 {
		iO = gb
		iP = f9
		iQ = f6
		iR = f7
		iS = qm
		goto h
	}
	goto dP
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	qn = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = qn
	gc = qn
	goto dT
dU:
	qo = 0
	m.StepsLeft = b - 1
	wX = Fn4452(m, gc, qo, 32794, 1610612736, qo, 16)
	a = m.M
	b = m.StepsLeft
	qp = 1
	wY = m.G1
	if wY == qp {
		iO = dT
		iP = gc
		iQ = f6
		iR = f7
		iS = qp
		goto h
	}
	cX = wX
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	qq = cX + 12
	w0 = 0
	*(*uint8)(unsafe.Add(a, uint32(qq))) = uint8(w0)
	qr = cX + 4
	*(*int64)(unsafe.Add(a, uint32(qr))) = 0
	*(*int32)(unsafe.Add(a, uint32(dT))) = cX
	iL = qq
	iM = qr
	goto dX
dY:
	m.StepsLeft = b - 1
	w2 = Fn4585(m, dS)
	a = m.M
	b = m.StepsLeft
	w3 = m.G1
	if w3 == 1 {
		iO = dT
		iP = cX
		iQ = iL
		iR = iM
		iS = 2
		goto h
	}
	iN = w2
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(cX+8))) = dS
	*(*int32)(unsafe.Add(a, uint32(iM))) = iN
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(iK)
	m.G0 = ga + 16
	qs = iN
	goto z
b6:
	if bu == 0 {
		goto d1
	}
	xg = base.B2i32(255 < uint32(f))
	if 255 < uint32(f) {
		qx = xg
		iU = cY
		gd = dU
		ge = bu
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	qv = cY - (f<<2+15)&-16
	m.G0 = qv
	qw = qv
	goto b7
d1:
	dV = p
	dW = cY
	dX = dU
	dY = bu
	goto u
b8:
	if o != 0 {
		gp = dV
		qK = dW
		qL = dX
		qM = dY
		goto ce
	}
	cA = dV
	jb = dW
	bv = dX
	gr = dY
	jc = aI
	n2 = bc
	n3 = bd
	jd = 0
	goto cm
ca:
	xj = base.B2i32(1073741824 <= uint32(f))
	if 1073741824 <= uint32(f) {
		kc = C
		kd = k
		ke = c
		kf = h
		kg = xj
		kh = y
		ki = aH
		kj = l
		kk = iU
		kl = gd
		km = d
		kn = s
		ko = z
		kp = w
		gL = f
		kq = ge
		kr = e
		ks = F
		kt = D
		ku = o
		kv = i
		kw = g
		kx = n
		ky = r
		kz = q
		kA = p
		kB = aI
		kC = j
		kD = x
		kE = A
		kF = B
		kG = E
		oc = bc
		od = bd
		oe = t
		of = u
		og = v
		goto cP
	}
	gf = f << 2
	gg = q + 12
	goto cb
cc:
	dZ = 0
	xl = m.G1
	if xl == 2 {
		goto d2
	}
	iV = gg
	d0 = gf
	iW = 1
	qy = dZ
	qz = dZ
	gh = dZ
	gi = dZ
d3:
	xx = m.G1
	if xx == 2 {
		goto d4
	}
	gj = dZ
d5:
	xE = m.G1
	if xE == 0 {
		goto d6
	}
	gk = qy
	gl = qz
d7:
	xG = m.G1
	if xG == 0 {
		goto d8
	}
	gm = iV
d9:
	xI = m.G1
	qB = 0
	if base.B2i32(xI == qB)|base.B2i32(gj == qB) != 0 {
		goto ea
	}
eb:
	xK = m.G1
	if xK == 0 {
		goto ec
	}
	d1 = gm
ed:
	xL = m.G1
	if xL == 0 {
		goto ee
	}
	gn = gk
ef:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(gj == 1) != 0 {
		goto eg
	}
	cZ = gn
eh:
	xP = m.G1
	if xP == 0 {
		goto ei
	}
	iX = gh
	iY = gi
ej:
	xR = m.G1
	if base.B2i32(xR == 0)|base.B2i32(gj == 2) != 0 {
		goto ek
	}
	iZ = d1
el:
	xU = m.G1
	if xU == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	x4 = m.G1
	if x4 == 1 {
		Q = C
		R = k
		S = c
		T = h
		U = gf
		V = y
		W = aH
		X = l
		Y = gg
		Z = gd
		aa = d
		ab = s
		ac = z
		ad = w
		ae = f
		af = ge
		ag = e
		ah = D
		ai = o
		aj = i
		ak = g
		al = n
		am = r
		an = q
		ao = p
		ap = aI
		aq = j
		ar = x
		as = A
		at = B
		au = E
		aw = bc
		ax = bd
		ay = t
		az = u
		aA = v
		av = 2
		goto a
	}
	qJ = qI
	goto cd
d2:
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo - 28
	xp = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(xp)))
	xq = *(*int32)(unsafe.Add(a, uint32(cy)))
	xr = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	xs = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	xt = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	xu = *(*int32)(unsafe.Add(a, uint32(cy)+20))
	xv = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	xw = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	iV = xq
	d0 = xw
	iW = xr
	qy = xs
	qz = xt
	gh = xu
	gi = xv
	goto d3
i:
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = i4
	xX = m.G2
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xX))) = xZ + 4
	x0 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = i0
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = i1
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = gl
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = i2
	*(*int32)(unsafe.Add(a, uint32(cz)+24)) = i3
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 + 28
	qI = 0
	goto A
d4:
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA - 4
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	gj = xD
	goto d5
d6:
	xF = m.G0
	qA = xF - 16
	m.G0 = qA
	gk = base.B2i32(0 <= d0)
	gl = qA
	goto d7
d8:
	if gk != 0 {
		d1 = iV
		goto ed
	}
	xH = *(*int32)(unsafe.Add(a, _consts[15]))
	gm = xH
	goto d9
ea:
	qC = 0
	m.StepsLeft = b - 1
	Fn3986(m, gm, 16965297, qC)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		i0 = gm
		i1 = gk
		i2 = gh
		i3 = gi
		i4 = qC
		goto i
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	qD = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = qD
	gn = qD
	goto ef
eg:
	qE = 0
	m.StepsLeft = b - 1
	xN = Fn4452(m, gn, qE, 32794, 1610612736, qE, 16)
	a = m.M
	b = m.StepsLeft
	qF = 1
	xO = m.G1
	if xO == qF {
		i0 = d1
		i1 = gn
		i2 = gh
		i3 = gi
		i4 = qF
		goto i
	}
	cZ = xN
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	qG = cZ + 12
	xQ = 0
	*(*uint8)(unsafe.Add(a, uint32(qG))) = uint8(xQ)
	qH = cZ + 4
	*(*int64)(unsafe.Add(a, uint32(qH))) = 0
	*(*int32)(unsafe.Add(a, uint32(d1))) = cZ
	iX = qG
	iY = qH
	goto ej
ek:
	m.StepsLeft = b - 1
	xS = Fn4585(m, d0)
	a = m.M
	b = m.StepsLeft
	xT = m.G1
	if xT == 1 {
		i0 = d1
		i1 = cZ
		i2 = iX
		i3 = iY
		i4 = 2
		goto i
	}
	iZ = xS
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(cZ+8))) = d0
	*(*int32)(unsafe.Add(a, uint32(iY))) = iZ
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(iW)
	m.G0 = gl + 16
	qI = iZ
	goto A
cf:
	q2 = qK
	q3 = qM
	q4 = aI
	td = bc
	te = bd
	q5 = aH
	goto cl
cg:
	qT = aH
	qU = gp
	qV = aI
	s9 = s3
	goto cj
cn:
	d2 = cA + o<<2
	*(*int32)(unsafe.Add(a, uint32(d2))) = jd
	x7 = base.B2i32(d == 0)
	if d == 0 {
		c6 = cA
		d7 = x7
		d8 = jb
		c7 = bv
		d9 = gr
		ea = d2
		eb = jc
		e3 = n2
		e4 = n3
		goto cD
	}
	q6 = 3
	gs = d & q6
	cJ = base.I64_extend_i32_u(B)
	tf = 0
	gt = d - 1
	if uint32(gt) < uint32(q6) {
		goto en
	}
	c2 = bv
	q7 = d & -4
	c3 = D
	tg = tf
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	El = int64(*(*uint32)(unsafe.Add(a, uint32(c3))))
	th = El << (uint(cJ) % 64)
	Em = tg | th
	*(*uint32)(unsafe.Add(a, uint32(c2))) = uint32(Em)
	je = 4
	hD = 32
	En = int64(*(*uint32)(unsafe.Add(a, uint32(c3+je))))
	ti = En << (uint(cJ) % 64)
	Eo = int64(uint64(th)>>(uint(hD)%64)) | ti
	*(*uint32)(unsafe.Add(a, uint32(c2+je))) = uint32(Eo)
	q8 = 8
	Ep = int64(*(*uint32)(unsafe.Add(a, uint32(c3+q8))))
	tj = Ep << (uint(cJ) % 64)
	Eq = int64(uint64(ti)>>(uint(hD)%64)) | tj
	*(*uint32)(unsafe.Add(a, uint32(c2+q8))) = uint32(Eq)
	q9 = 12
	Er = int64(*(*uint32)(unsafe.Add(a, uint32(c3+q9))))
	tk = Er << (uint(cJ) % 64)
	Es = int64(uint64(tj)>>(uint(hD)%64)) | tk
	*(*uint32)(unsafe.Add(a, uint32(c2+q9))) = uint32(Es)
	ra = 16
	jf = c2 + ra
	jg = c3 + ra
	n4 = int64(uint64(tk) >> (uint(hD) % 64))
	gu = q7 - je
	if gu != 0 {
		c2 = jf
		q7 = gu
		c3 = jg
		tg = n4
		goto eo
	}
	if gs != 0 {
		ms = C
		mt = k
		mu = c
		mv = h
		mw = cA
		mx = y
		gT = jf
		my = l
		gU = gs
		mz = bv
		mA = d
		mB = s
		mC = z
		mD = w
		mE = f
		mF = gu
		mG = e
		mH = F
		gV = jg
		mI = d2
		mJ = i
		mK = g
		mL = n
		mM = r
		mN = q
		mO = p
		mP = gt
		mQ = j
		mR = x
		mS = A
		mT = B
		mU = E
		hE = n4
		hF = cJ
		ow = t
		ox = u
		oy = v
		goto w
	}
	ec = C
	ed = k
	ee = c
	ef = h
	bj = cA
	eg = y
	mY = jf
	eh = l
	gW = gs
	c8 = bv
	aM = d
	ei = s
	ej = z
	ek = w
	c9 = f
	el = gu
	em = e
	en = F
	eo = jg
	ep = d2
	eq = i
	er = g
	a8 = n
	es = r
	et = q
	eu = p
	da = gt
	ev = j
	ew = x
	ex = A
	ey = B
	ez = E
	hG = n4
	cf = cJ
	e5 = t
	e6 = u
	e7 = v
	goto c7
en:
	ms = C
	mt = k
	mu = c
	mv = h
	mw = cA
	mx = y
	gT = bv
	my = l
	gU = gs
	mz = bv
	mA = d
	mB = s
	mC = z
	mD = w
	mE = f
	mF = gr
	mG = e
	mH = F
	gV = D
	mI = d2
	mJ = i
	mK = g
	mL = n
	mM = r
	mN = q
	mO = p
	mP = gt
	mQ = j
	mR = x
	mS = A
	mT = B
	mU = E
	hE = tf
	hF = cJ
	ow = t
	ox = u
	oy = v
	goto w
cp:
	ji = rb
	goto cq
cr:
	if ji == 0 {
		goto ep
	}
	rc = jh
eq:
	if 255 < uint32(f) {
		goto er
	}
	rd = cB - (f<<2+15)&-16
	m.G0 = rd
	gv = rd
es:
	jj = base.B2i32(1073741824 <= uint32(o))
	if 1073741824 <= uint32(o) {
		li = C
		lj = k
		lk = c
		ll = h
		lm = gv
		ln = y
		lo = c4
		lp = l
		lq = cB
		lr = jj
		ls = d
		lt = s
		lu = z
		lv = w
		lw = f
		lx = aK
		ly = e
		lz = F
		lA = D
		gP = o
		lB = i
		lC = g
		lD = n
		lE = r
		lF = q
		lG = p
		lH = aL
		lI = j
		lJ = x
		lK = A
		lL = B
		lM = E
		om = a3
		on = a4
		oo = t
		op = u
		oq = v
		goto cX
	}
	if o != 0 {
		gF = gv
		rq = jj
		goto cv
	}
	aC = gv
	bh = cB
	bi = jj
	goto v
er:
	ya = base.B2i32(1073741824 <= uint32(f))
	if 1073741824 <= uint32(f) {
		kK = C
		kL = k
		kM = c
		kN = h
		kO = rc
		kP = y
		kQ = c4
		kR = l
		kS = cB
		kT = ya
		kU = d
		kV = s
		kW = z
		kX = w
		gN = f
		kY = aK
		kZ = e
		k0 = F
		k1 = D
		k2 = o
		k3 = i
		k4 = g
		k5 = n
		k6 = r
		k7 = q
		k8 = p
		k9 = aL
		la = j
		lb = x
		lc = A
		ld = B
		le = E
		oh = a3
		oi = a4
		oj = t
		ok = u
		ol = v
		goto cT
	}
	gw = q + 12
	gx = f << 2
	goto cs
ep:
	if uint32(f) <= uint32(A) {
		gv = p
		goto es
	}
	rc = p
	goto eq
ct:
	d3 = 0
	yc = m.G1
	if yc == 2 {
		goto et
	}
	jk = gw
	d4 = gx
	jl = 1
	re = d3
	rf = d3
	gy = d3
	gz = d3
eu:
	yo = m.G1
	if yo == 2 {
		goto ev
	}
	gA = d3
ew:
	yv = m.G1
	if yv == 0 {
		goto ex
	}
	gB = re
	gC = rf
ey:
	yx = m.G1
	if yx == 0 {
		goto ez
	}
	gD = jk
eA:
	yz = m.G1
	rh = 0
	if base.B2i32(yz == rh)|base.B2i32(gA == rh) != 0 {
		goto eB
	}
eC:
	yB = m.G1
	if yB == 0 {
		goto eD
	}
	d5 = gD
eE:
	yC = m.G1
	if yC == 0 {
		goto eF
	}
	gE = gB
eG:
	yD = m.G1
	if base.B2i32(yD == 0)|base.B2i32(gA == 1) != 0 {
		goto eH
	}
	c5 = gE
eI:
	yG = m.G1
	if yG == 0 {
		goto eJ
	}
	jm = gy
	jn = gz
eK:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(gA == 2) != 0 {
		goto eL
	}
	jo = d5
eM:
	yL = m.G1
	if yL == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	yV = m.G1
	if yV == 1 {
		Q = C
		R = k
		S = c
		T = h
		U = gw
		V = y
		W = c4
		X = l
		Y = cB
		Z = gx
		aa = d
		ab = s
		ac = z
		ad = w
		ae = f
		af = aK
		ag = e
		ah = D
		ai = o
		aj = i
		ak = g
		al = n
		am = r
		an = q
		ao = p
		ap = aL
		aq = j
		ar = x
		as = A
		at = B
		au = E
		aw = a3
		ax = a4
		ay = t
		az = u
		aA = v
		av = 3
		goto a
	}
	rp = ro
	goto cu
et:
	yd = m.G2
	ye = m.G2
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = yf - 28
	yg = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(yg)))
	yh = *(*int32)(unsafe.Add(a, uint32(cC)))
	yi = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	yj = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	yk = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	yl = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	ym = *(*int32)(unsafe.Add(a, uint32(cC)+24))
	yn = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	jk = yh
	d4 = yn
	jl = yi
	re = yj
	rf = yk
	gy = yl
	gz = ym
	goto eu
j:
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = jt
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ + 4
	yR = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = jp
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = jl
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = jq
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = gC
	*(*int32)(unsafe.Add(a, uint32(cD)+20)) = jr
	*(*int32)(unsafe.Add(a, uint32(cD)+24)) = js
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU + 28
	ro = 0
	goto B
ev:
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr - 4
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	gA = yu
	goto ew
ex:
	yw = m.G0
	rg = yw - 16
	m.G0 = rg
	gB = base.B2i32(0 <= d4)
	gC = rg
	goto ey
ez:
	if gB != 0 {
		d5 = jk
		goto eE
	}
	yy = *(*int32)(unsafe.Add(a, _consts[15]))
	gD = yy
	goto eA
eB:
	ri = 0
	m.StepsLeft = b - 1
	Fn3986(m, gD, 16965297, ri)
	a = m.M
	b = m.StepsLeft
	yA = m.G1
	if yA == 1 {
		jp = gD
		jq = gB
		jr = gy
		js = gz
		jt = ri
		goto j
	}
	goto eC
eD:
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	rj = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gC)+12)) = rj
	gE = rj
	goto eG
eH:
	rk = 0
	m.StepsLeft = b - 1
	yE = Fn4452(m, gE, rk, 32794, 1610612736, rk, 16)
	a = m.M
	b = m.StepsLeft
	rl = 1
	yF = m.G1
	if yF == rl {
		jp = d5
		jq = gE
		jr = gy
		js = gz
		jt = rl
		goto j
	}
	c5 = yE
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	rm = c5 + 12
	yH = 0
	*(*uint8)(unsafe.Add(a, uint32(rm))) = uint8(yH)
	rn = c5 + 4
	*(*int64)(unsafe.Add(a, uint32(rn))) = 0
	*(*int32)(unsafe.Add(a, uint32(d5))) = c5
	jm = rm
	jn = rn
	goto eK
eL:
	m.StepsLeft = b - 1
	yJ = Fn4585(m, d4)
	a = m.M
	b = m.StepsLeft
	yK = m.G1
	if yK == 1 {
		jp = d5
		jq = c5
		jr = jm
		js = jn
		jt = 2
		goto j
	}
	jo = yJ
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(c5+8))) = d4
	*(*int32)(unsafe.Add(a, uint32(jn))) = jo
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(jl)
	m.G0 = gC + 16
	ro = jo
	goto B
cw:
	d6 = o << 2
	rr = base.B2i32(d6 == 0)
	if d6 == 0 {
		aC = gF
		bh = d6
		bi = rr
		goto v
	}
	base.MemoryCopy(m, gF, c4, d6)
	rs = d6
	rt = rr
	goto cx
cy:
	ru = aC + o<<2
	*(*int32)(unsafe.Add(a, uint32(ru))) = 0
	ju = ru
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn3254(m, aC, f, D, d)
	a = m.M
	b = m.StepsLeft
	yZ = m.G1
	if yZ == 1 {
		Q = C
		R = k
		S = c
		T = h
		U = aC
		V = y
		W = ju
		X = l
		Y = bh
		Z = bi
		aa = d
		ab = s
		ac = z
		ad = w
		ae = f
		af = aK
		ag = e
		ah = D
		ai = o
		aj = i
		ak = g
		al = n
		am = r
		an = q
		ao = p
		ap = aL
		aq = j
		ar = x
		as = A
		at = B
		au = E
		aw = a3
		ax = a4
		ay = t
		az = u
		aA = v
		av = 4
		goto a
	}
	goto cB
cC:
	y1 = base.B2i32(n == 0)
	if n == 0 {
		bY = C
		bZ = k
		b0 = c
		b1 = h
		cE = aC
		b2 = y
		dc = y1
		b3 = l
		dd = bh
		de = bi
		b4 = d
		b5 = s
		b6 = z
		b7 = w
		cF = f
		df = aK
		b8 = e
		dg = F
		dh = D
		di = o
		b9 = i
		ca = g
		dj = n
		cb = r
		bl = q
		bm = p
		dk = aL
		cc = j
		cd = x
		ce = A
		dl = B
		dm = E
		dt = a3
		du = a4
		cl = t
		cm = u
		cn = v
		goto d
	}
	y2 = base.B2i32(1073741824 <= uint32(d))
	if 1073741824 <= uint32(d) {
		lQ = C
		lR = k
		lS = c
		lT = h
		lU = aC
		lV = y
		lW = y2
		lX = l
		lY = bh
		lZ = bi
		gR = d
		l4 = s
		l5 = z
		l6 = w
		l7 = f
		l8 = aK
		l9 = e
		ma = F
		mb = D
		mc = o
		md = i
		me = g
		mf = n
		mg = r
		mh = q
		mi = p
		mj = aL
		mk = j
		ml = x
		mm = A
		mn = B
		mo = E
		or = a3
		os = a4
		ot = t
		ou = u
		ov = v
		goto c1
	}
	y3 = base.B2i32(d == 0)
	if d == 0 {
		bw = C
		bx = k
		by = c
		bz = h
		bA = aC
		bB = y
		db = y3
		bC = l
		bD = bh
		bE = bi
		aD = d
		bF = s
		bG = z
		bH = w
		bI = f
		bJ = aK
		bK = e
		bL = F
		bM = D
		bN = o
		bO = i
		bP = g
		bk = n
		bQ = r
		bR = q
		bS = p
		bT = aL
		bU = j
		bV = x
		bW = A
		bX = B
		aN = E
		cg = a3
		ch = a4
		ci = t
		cj = u
		ck = v
		goto c
	}
	gG = d << 2
	if gG == 0 {
		bw = C
		bx = k
		by = c
		bz = h
		bA = aC
		bB = y
		db = gG
		bC = l
		bD = bh
		bE = bi
		aD = d
		bF = s
		bG = z
		bH = w
		bI = f
		bJ = aK
		bK = e
		bL = F
		bM = D
		bN = o
		bO = i
		bP = g
		bk = n
		bQ = r
		bR = q
		bS = p
		bT = aL
		bU = j
		bV = x
		bW = A
		bX = B
		aN = E
		cg = a3
		ch = a4
		ci = t
		cj = u
		ck = v
		goto c
	}
	base.MemoryCopy(m, n, aC, gG)
	bw = C
	bx = k
	by = c
	bz = h
	bA = aC
	bB = y
	db = gG
	bC = l
	bD = bh
	bE = bi
	aD = d
	bF = s
	bG = z
	bH = w
	bI = f
	bJ = aK
	bK = e
	bL = F
	bM = D
	bN = o
	bO = i
	bP = g
	bk = n
	bQ = r
	bR = q
	bS = p
	bT = aL
	bU = j
	bV = x
	bW = A
	bX = B
	aN = E
	cg = a3
	ch = a4
	ci = t
	cj = u
	ck = v
	goto c
cE:
	m.StepsLeft = b - 1
	Fn3254(m, c6, f, c7, d)
	a = m.M
	b = m.StepsLeft
	y5 = m.G1
	if y5 == 1 {
		Q = C
		R = k
		S = c
		T = h
		U = c6
		V = y
		W = d7
		X = l
		Y = d8
		Z = c7
		aa = d
		ab = s
		ac = z
		ad = w
		ae = f
		af = d9
		ag = e
		ah = D
		ai = ea
		aj = i
		ak = g
		al = n
		am = r
		an = q
		ao = p
		ap = eb
		aq = j
		ar = x
		as = A
		at = B
		au = E
		aw = e3
		ax = e4
		ay = t
		az = u
		aA = v
		av = 5
		goto a
	}
	goto cF
cG:
	if n != 0 {
		bw = C
		bx = k
		by = c
		bz = h
		bA = c6
		bB = y
		db = d7
		bC = l
		bD = d8
		bE = c7
		aD = d
		bF = s
		bG = z
		bH = w
		bI = f
		bJ = d9
		bK = e
		bL = F
		bM = D
		bN = ea
		bO = i
		bP = g
		bk = n
		bQ = r
		bR = q
		bS = p
		bT = eb
		bU = j
		bV = x
		bW = A
		bX = B
		aN = E
		cg = e3
		ch = e4
		ci = t
		cj = u
		ck = v
		goto c
	}
	bY = C
	bZ = k
	b0 = c
	b1 = h
	cE = c6
	b2 = y
	dc = d7
	b3 = l
	dd = d8
	de = c7
	b4 = d
	b5 = s
	b6 = z
	b7 = w
	cF = f
	df = d9
	b8 = e
	dg = F
	dh = D
	di = ea
	b9 = i
	ca = g
	dj = n
	cb = r
	bl = q
	bm = p
	dk = eb
	cc = j
	cd = x
	ce = A
	dl = B
	dm = E
	dt = e3
	du = e4
	cl = t
	cm = u
	cn = v
	goto d
cI:
	rv = 0
	y8 = m.G1
	if y8 == 2 {
		goto eO
	}
	jB = gH
	rx = rv
eP:
	zf = m.G1
	if zf == 2 {
		goto eQ
	}
	ry = rv
eR:
	zm = m.G1
	if zm == 0 {
		goto eS
	}
	jC = jB
	jD = rx
eT:
	zp = m.G1
	rz = 0
	if base.B2i32(zp == rz)|base.B2i32(ry == rz) != 0 {
		goto eU
	}
eV:
	zr = m.G1
	if zr == 0 {
		goto eW
	}
eX:
	zB = m.G1
	if zB == 1 {
		Q = C
		R = k
		S = c
		T = h
		U = jv
		V = y
		W = jw
		X = l
		Y = jx
		Z = jy
		aa = d
		ab = s
		ac = z
		ad = w
		ae = f
		af = gH
		ag = e
		ah = D
		ai = jz
		aj = i
		ak = g
		al = n
		am = r
		an = q
		ao = p
		ap = jA
		aq = j
		ar = x
		as = A
		at = B
		au = E
		aw = n5
		ax = n6
		ay = t
		az = u
		aA = v
		av = 6
		goto a
	}
	goto cJ
eO:
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb - 8
	zc = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(zc)))
	zd = *(*int32)(unsafe.Add(a, uint32(rw)))
	ze = *(*int32)(unsafe.Add(a, uint32(rw)+4))
	jB = zd
	rx = ze
	goto eP
eY:
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = 0
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw + 4
	zx = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = jC
	*(*int32)(unsafe.Add(a, uint32(rA)+4)) = jD
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA + 8
	goto eX
eQ:
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi - 4
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	ry = zl
	goto eR
eS:
	zn = m.G0
	gI = zn - 16
	m.G0 = gI
	*(*int32)(unsafe.Add(a, uint32(gI))) = jB
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = 4
	zo = *(*int32)(unsafe.Add(a, _consts[15]))
	jC = zo
	jD = gI
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn3986(m, jC, 16958485, jD)
	a = m.M
	b = m.StepsLeft
	zq = m.G1
	if zq == 1 {
		goto eY
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	rB = 0
	zE = m.G1
	if zE == 2 {
		goto eZ
	}
	j9 = gJ
	rD = rB
e0:
	zL = m.G1
	if zL == 2 {
		goto e1
	}
	rE = rB
e2:
	zS = m.G1
	if zS == 0 {
		goto e3
	}
	ka = j9
	kb = rD
e4:
	zV = m.G1
	rF = 0
	if base.B2i32(zV == rF)|base.B2i32(rE == rF) != 0 {
		goto e5
	}
e6:
	zX = m.G1
	if zX == 0 {
		goto e7
	}
e8:
	z7 = m.G1
	if z7 == 1 {
		Q = jE
		R = jF
		S = jG
		T = jH
		U = jI
		V = jJ
		W = jK
		X = jL
		Y = jM
		Z = jN
		aa = gJ
		ab = jO
		ac = jP
		ad = jQ
		ae = jR
		af = jS
		ag = jT
		ah = jV
		ai = jW
		aj = jX
		ak = jY
		al = jZ
		am = j0
		an = j1
		ao = j2
		ap = j3
		aq = j4
		ar = j5
		as = j6
		at = j7
		au = j8
		aw = n7
		ax = n8
		ay = n9
		az = oa
		aA = ob
		av = 7
		goto a
	}
	goto cN
eZ:
	zF = m.G2
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = zH - 8
	zI = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(zI)))
	zJ = *(*int32)(unsafe.Add(a, uint32(rC)))
	zK = *(*int32)(unsafe.Add(a, uint32(rC)+4))
	j9 = zJ
	rD = zK
	goto e0
e9:
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = 0
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + 4
	z3 = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = ka
	*(*int32)(unsafe.Add(a, uint32(rG)+4)) = kb
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 + 8
	goto e8
e1:
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO - 4
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	rE = zR
	goto e2
e3:
	zT = m.G0
	gK = zT - 16
	m.G0 = gK
	*(*int32)(unsafe.Add(a, uint32(gK))) = j9
	*(*int32)(unsafe.Add(a, uint32(gK)+4)) = 4
	zU = *(*int32)(unsafe.Add(a, _consts[15]))
	ka = zU
	kb = gK
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn3986(m, ka, 16958485, kb)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		goto e9
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	rH = 0
	Aa = m.G1
	if Aa == 2 {
		goto fa
	}
	kH = gL
	rJ = rH
fb:
	Ah = m.G1
	if Ah == 2 {
		goto fc
	}
	rK = rH
fd:
	Ao = m.G1
	if Ao == 0 {
		goto fe
	}
	kI = kH
	kJ = rJ
ff:
	Ar = m.G1
	rL = 0
	if base.B2i32(Ar == rL)|base.B2i32(rK == rL) != 0 {
		goto fg
	}
fh:
	At = m.G1
	if At == 0 {
		goto fi
	}
fj:
	AD = m.G1
	if AD == 1 {
		Q = kc
		R = kd
		S = ke
		T = kf
		U = kg
		V = kh
		W = ki
		X = kj
		Y = kk
		Z = kl
		aa = km
		ab = kn
		ac = ko
		ad = kp
		ae = gL
		af = kq
		ag = kr
		ah = kt
		ai = ku
		aj = kv
		ak = kw
		al = kx
		am = ky
		an = kz
		ao = kA
		ap = kB
		aq = kC
		ar = kD
		as = kE
		at = kF
		au = kG
		aw = oc
		ax = od
		ay = oe
		az = of
		aA = og
		av = 8
		goto a
	}
	goto cR
fa:
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad - 8
	Ae = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Af = *(*int32)(unsafe.Add(a, uint32(rI)))
	Ag = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	kH = Af
	rJ = Ag
	goto fb
fk:
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = 0
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay + 4
	Az = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = kI
	*(*int32)(unsafe.Add(a, uint32(rM)+4)) = kJ
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC + 8
	goto fj
fc:
	Ai = m.G2
	Aj = m.G2
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = Ak - 4
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	rK = An
	goto fd
fe:
	Ap = m.G0
	gM = Ap - 16
	m.G0 = gM
	*(*int32)(unsafe.Add(a, uint32(gM))) = kH
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = 4
	Aq = *(*int32)(unsafe.Add(a, _consts[15]))
	kI = Aq
	kJ = gM
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn3986(m, kI, 16958485, kJ)
	a = m.M
	b = m.StepsLeft
	As = m.G1
	if As == 1 {
		goto fk
	}
	goto fh
fi:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	rN = 0
	AG = m.G1
	if AG == 2 {
		goto fl
	}
	lf = gN
	rP = rN
fm:
	AN = m.G1
	if AN == 2 {
		goto fn
	}
	rQ = rN
fo:
	AU = m.G1
	if AU == 0 {
		goto fp
	}
	lg = lf
	lh = rP
fq:
	AX = m.G1
	rR = 0
	if base.B2i32(AX == rR)|base.B2i32(rQ == rR) != 0 {
		goto fr
	}
fs:
	AZ = m.G1
	if AZ == 0 {
		goto ft
	}
fu:
	A9 = m.G1
	if A9 == 1 {
		Q = kK
		R = kL
		S = kM
		T = kN
		U = kO
		V = kP
		W = kQ
		X = kR
		Y = kS
		Z = kT
		aa = kU
		ab = kV
		ac = kW
		ad = kX
		ae = gN
		af = kY
		ag = kZ
		ah = k1
		ai = k2
		aj = k3
		ak = k4
		al = k5
		am = k6
		an = k7
		ao = k8
		ap = k9
		aq = la
		ar = lb
		as = lc
		at = ld
		au = le
		aw = oh
		ax = oi
		ay = oj
		az = ok
		aA = ol
		av = 9
		goto a
	}
	goto cV
fl:
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ - 8
	AK = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(AK)))
	AL = *(*int32)(unsafe.Add(a, uint32(rO)))
	AM = *(*int32)(unsafe.Add(a, uint32(rO)+4))
	lf = AL
	rP = AM
	goto fm
fv:
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(A1))) = 0
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 + 4
	A5 = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = lg
	*(*int32)(unsafe.Add(a, uint32(rS)+4)) = lh
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + 8
	goto fu
fn:
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ - 4
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	rQ = AT
	goto fo
fp:
	AV = m.G0
	gO = AV - 16
	m.G0 = gO
	*(*int32)(unsafe.Add(a, uint32(gO))) = lf
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = 4
	AW = *(*int32)(unsafe.Add(a, _consts[15]))
	lg = AW
	lh = gO
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn3986(m, lg, 16958485, lh)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		goto fv
	}
	goto fs
ft:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	rT = 0
	Bc = m.G1
	if Bc == 2 {
		goto fw
	}
	lN = 4
	rV = rT
fx:
	Bj = m.G1
	if Bj == 2 {
		goto fy
	}
	rW = rT
fz:
	Bq = m.G1
	if Bq == 0 {
		goto fA
	}
	lO = lN
	lP = rV
fB:
	Bt = m.G1
	rX = 0
	if base.B2i32(Bt == rX)|base.B2i32(rW == rX) != 0 {
		goto fC
	}
fD:
	Bv = m.G1
	if Bv == 0 {
		goto fE
	}
fF:
	BF = m.G1
	if BF == 1 {
		Q = li
		R = lj
		S = lk
		T = ll
		U = lm
		V = ln
		W = lo
		X = lp
		Y = lq
		Z = lr
		aa = ls
		ab = lt
		ac = lu
		ad = lv
		ae = lw
		af = lx
		ag = ly
		ah = lA
		ai = gP
		aj = lB
		ak = lC
		al = lD
		am = lE
		an = lF
		ao = lG
		ap = lH
		aq = lI
		ar = lJ
		as = lK
		at = lL
		au = lM
		aw = om
		ax = on
		ay = oo
		az = op
		aA = oq
		av = 10
		goto a
	}
	goto cZ
fw:
	Bd = m.G2
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(Bd))) = Bf - 8
	Bg = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(Bg)))
	Bh = *(*int32)(unsafe.Add(a, uint32(rU)))
	Bi = *(*int32)(unsafe.Add(a, uint32(rU)+4))
	lN = Bh
	rV = Bi
	goto fx
fG:
	Bw = m.G2
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = 0
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA + 4
	BB = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(BB)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = lO
	*(*int32)(unsafe.Add(a, uint32(rY)+4)) = lP
	BC = m.G2
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = BE + 8
	goto fF
fy:
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm - 4
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	rW = Bp
	goto fz
fA:
	Br = m.G0
	gQ = Br - 16
	m.G0 = gQ
	*(*int32)(unsafe.Add(a, uint32(gQ))) = lN
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = gP
	Bs = *(*int32)(unsafe.Add(a, _consts[15]))
	lO = Bs
	lP = gQ
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn3986(m, lO, 16958485, lP)
	a = m.M
	b = m.StepsLeft
	Bu = m.G1
	if Bu == 1 {
		goto fG
	}
	goto fD
fE:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	rZ = 0
	BI = m.G1
	if BI == 2 {
		goto fH
	}
	mp = 4
	r1 = rZ
fI:
	BP = m.G1
	if BP == 2 {
		goto fJ
	}
	r2 = rZ
fK:
	BW = m.G1
	if BW == 0 {
		goto fL
	}
	mq = mp
	mr = r1
fM:
	BZ = m.G1
	r3 = 0
	if base.B2i32(BZ == r3)|base.B2i32(r2 == r3) != 0 {
		goto fN
	}
fO:
	B1 = m.G1
	if B1 == 0 {
		goto fP
	}
fQ:
	Cb = m.G1
	if Cb == 1 {
		Q = lQ
		R = lR
		S = lS
		T = lT
		U = lU
		V = lV
		W = lW
		X = lX
		Y = lY
		Z = lZ
		aa = gR
		ab = l4
		ac = l5
		ad = l6
		ae = l7
		af = l8
		ag = l9
		ah = mb
		ai = mc
		aj = md
		ak = me
		al = mf
		am = mg
		an = mh
		ao = mi
		ap = mj
		aq = mk
		ar = ml
		as = mm
		at = mn
		au = mo
		aw = or
		ax = os
		ay = ot
		az = ou
		aA = ov
		av = 11
		goto a
	}
	goto c3
fH:
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL - 8
	BM = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(BM)))
	BN = *(*int32)(unsafe.Add(a, uint32(r0)))
	BO = *(*int32)(unsafe.Add(a, uint32(r0)+4))
	mp = BN
	r1 = BO
	goto fI
fR:
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = 0
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + 4
	B7 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(B7)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = mq
	*(*int32)(unsafe.Add(a, uint32(r4)+4)) = mr
	B8 = m.G2
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = Ca + 8
	goto fQ
fJ:
	BQ = m.G2
	BR = m.G2
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = BS - 4
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	r2 = BV
	goto fK
fL:
	BX = m.G0
	gS = BX - 16
	m.G0 = gS
	*(*int32)(unsafe.Add(a, uint32(gS))) = mp
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = gR
	BY = *(*int32)(unsafe.Add(a, _consts[15]))
	mq = BY
	mr = gS
	goto fM
fN:
	m.StepsLeft = b - 1
	Fn3986(m, mq, 16958485, mr)
	a = m.M
	b = m.StepsLeft
	B0 = m.G1
	if B0 == 1 {
		goto fR
	}
	goto fO
fP:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	mV = gT
	r5 = gU
	mW = gV
	tl = hE
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Et = int64(*(*uint32)(unsafe.Add(a, uint32(mW))))
	tm = Et << (uint(hF) % 64)
	Eu = tl | tm
	*(*uint32)(unsafe.Add(a, uint32(mV))) = uint32(Eu)
	r6 = 4
	r7 = mV + r6
	r8 = mW + r6
	tn = int64(uint64(tm) >> 32)
	mX = r5 - 1
	if mX != 0 {
		mV = r7
		r5 = mX
		mW = r8
		tl = tn
		goto fS
	}
	r9 = r7
	sa = mX
	sb = r8
	to = tn
	goto c6
c8:
	m.StepsLeft = b - 1
	Fn3254(m, bj, c9, c8, aM)
	a = m.M
	b = m.StepsLeft
	Cf = m.G1
	if Cf == 1 {
		Q = ec
		R = ed
		S = ee
		T = ef
		U = bj
		V = eg
		W = mY
		X = eh
		Y = gW
		Z = c8
		aa = aM
		ab = ei
		ac = ej
		ad = ek
		ae = c9
		af = el
		ag = em
		ah = eo
		ai = ep
		aj = eq
		ak = er
		al = a8
		am = es
		an = et
		ao = eu
		ap = da
		aq = ev
		ar = ew
		as = ex
		at = ey
		au = ez
		aw = hG
		ax = cf
		ay = e5
		az = e6
		aA = e7
		av = 12
		goto a
	}
	goto c9
da:
	Ch = base.B2i32(a8 == 0)
	if a8 == 0 {
		bY = ec
		bZ = ed
		b0 = ee
		b1 = ef
		cE = bj
		b2 = eg
		dc = Ch
		b3 = eh
		dd = gW
		de = c8
		b4 = aM
		b5 = ei
		b6 = ej
		b7 = ek
		cF = c9
		df = el
		b8 = em
		dg = en
		dh = eo
		di = ep
		b9 = eq
		ca = er
		dj = a8
		cb = es
		bl = et
		bm = eu
		dk = da
		cc = ev
		cd = ew
		ce = ex
		dl = ey
		dm = ez
		dt = hG
		du = cf
		cl = e5
		cm = e6
		cn = e7
		goto d
	}
	if da == 0 {
		goto fT
	}
	gX = aM & 1
	mZ = aM & -2
	gY = aM<<2 - 4
	m0 = 0
	tp = 0
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tq = 32
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(bj+gY))))
	Ev = int64(uint64(tp<<(uint(tq)%64)|tr) >> (uint(cf) % 64))
	*(*uint32)(unsafe.Add(a, uint32(gY+a8))) = uint32(Ev)
	sc = 2
	gZ = (aM + (m0 ^ 1073741822)) << (uint(sc) % 32)
	hH = int64(*(*uint32)(unsafe.Add(a, uint32(bj+gZ))))
	Ew = int64(uint64(tr<<(uint(tq)%64)|hH) >> (uint(cf) % 64))
	*(*uint32)(unsafe.Add(a, uint32(gZ+a8))) = uint32(Ew)
	g0 = m0 + sc
	if mZ != g0 {
		gY = gY - 8
		m0 = g0
		tp = hH
		goto fU
	}
	Ci = base.B2i32(gX == 0)
	if gX == 0 {
		bw = ec
		bx = ed
		by = ee
		bz = ef
		bA = bj
		bB = eg
		db = Ci
		bC = eh
		bD = g0
		bE = c8
		aD = aM
		bF = ei
		bG = ej
		bH = ek
		bI = c9
		bJ = mZ
		bK = em
		bL = en
		bM = gZ
		bN = ep
		bO = eq
		bP = er
		bk = a8
		bQ = es
		bR = et
		bS = eu
		bT = gX
		bU = ev
		bV = ew
		bW = ex
		bX = ey
		aN = ez
		cg = hH
		ch = cf
		ci = e5
		cj = e6
		ck = e7
		goto c
	}
	m1 = g0
	sd = mZ
	se = gZ
	sf = gX
	oz = hH
fV:
	sg = (aM + (m1 ^ -1)) << 2
	sh = bj + sg
	Ex = int64(*(*uint32)(unsafe.Add(a, uint32(sh))))
	Ey = int64(uint64(Ex|oz<<32) >> (uint(cf) % 64))
	*(*uint32)(unsafe.Add(a, uint32(sg+a8))) = uint32(Ey)
	si = sh
	sj = m1
	sk = sd
	sl = se
	sm = sf
	ts = oz
	goto db
fT:
	m1 = 0
	sd = el
	se = eo
	sf = da
	oz = 0
	goto fV
dc:
	Ck = base.B2i32(aD == aN)
	if aD == aN {
		bY = bw
		bZ = bx
		b0 = by
		b1 = bz
		cE = bA
		b2 = bB
		dc = Ck
		b3 = bC
		dd = bD
		de = bE
		b4 = aD
		b5 = bF
		b6 = bG
		b7 = bH
		cF = bI
		df = bJ
		b8 = bK
		dg = bL
		dh = bM
		di = bN
		b9 = bO
		ca = bP
		dj = bk
		cb = bQ
		bl = bR
		bm = bS
		dk = bT
		cc = bU
		cd = bV
		ce = bW
		dl = bX
		dm = aN
		dt = cg
		du = ch
		cl = ci
		cm = cj
		cn = ck
		goto d
	}
	g1 = (aN - aD) << 2
	if g1 == 0 {
		bY = bw
		bZ = bx
		b0 = by
		b1 = bz
		cE = bA
		b2 = bB
		dc = g1
		b3 = bC
		dd = bD
		de = bE
		b4 = aD
		b5 = bF
		b6 = bG
		b7 = bH
		cF = bI
		df = bJ
		b8 = bK
		dg = bL
		dh = bM
		di = bN
		b9 = bO
		ca = bP
		dj = bk
		cb = bQ
		bl = bR
		bm = bS
		dk = bT
		cc = bU
		cd = bV
		ce = bW
		dl = bX
		dm = aN
		dt = cg
		du = ch
		cl = ci
		cm = cj
		cn = ck
		goto d
	}
	base.MemoryFill(m, aD<<2+bk, int32(0), g1)
	sn = g1
	goto dd
de:
	if bm == 0 {
		goto k
	}
	dn = cF - b4
	if 1073741824 <= uint32(dn) {
		goto fW
	}
	so = dn << 2
	if so != 0 {
		goto fX
	}
fY:
	if dn == ce {
		goto k
	}
	sp = (ce - dn) << 2
	if sp == 0 {
		goto k
	}
	base.MemoryFill(m, dn<<2+bm, int32(0), sp)
k:
	Cm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if Cm != 0 {
		goto fZ
	}
f0:
	m.G0 = bl + 16
	g3 = bY
	g4 = bZ
	g5 = b0
	g6 = b1
	g7 = b2
	g8 = b3
	g9 = b5
	ha = b6
	hb = b7
	hc = b8
	hd = b9
	m7 = ca
	he = cb
	hf = cc
	hg = cd
	hI = cl
	hJ = cm
	hK = cn
	goto x
fW:
	m3 = dn
	goto df
fX:
	base.MemoryCopy(m, bm, cE+b4<<2, so)
	goto fY
fZ:
	m2 = bl + 12
	Cn = *(*int32)(unsafe.Add(a, uint32(m2)))
	if Cn == 0 {
		goto C
	}
	sq = *(*int32)(unsafe.Add(a, uint32(m2)))
	sr = 0
	*(*int32)(unsafe.Add(a, uint32(m2))) = sr
	if sq == sr {
		goto C
	}
	ss = sq + 4
	Co = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int64)(unsafe.Add(a, uint32(ss))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, Co)
	a = m.M
	b = m.StepsLeft
C:
	goto f0
dg:
	st = 0
	Cq = m.G1
	if Cq == 2 {
		goto f1
	}
	m4 = 4
	sv = st
f2:
	Cx = m.G1
	if Cx == 2 {
		goto f3
	}
	sw = st
f4:
	CE = m.G1
	if CE == 0 {
		goto f5
	}
	m5 = m4
	m6 = sv
f6:
	CH = m.G1
	sx = 0
	if base.B2i32(CH == sx)|base.B2i32(sw == sx) != 0 {
		goto f7
	}
f8:
	CJ = m.G1
	if CJ == 0 {
		goto f9
	}
ga:
	CT = m.G1
	if CT == 1 {
		Q = bY
		R = bZ
		S = b0
		T = b1
		U = cE
		V = b2
		W = m3
		X = b3
		Y = dd
		Z = de
		aa = b4
		ab = b5
		ac = b6
		ad = b7
		ae = cF
		af = df
		ag = b8
		ah = dh
		ai = di
		aj = b9
		ak = ca
		al = dj
		am = cb
		an = bl
		ao = bm
		ap = dk
		aq = cc
		ar = cd
		as = ce
		at = dl
		au = dm
		aw = dt
		ax = du
		ay = cl
		az = cm
		aA = cn
		av = 13
		goto a
	}
	goto dh
f1:
	Cr = m.G2
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cr))) = Ct - 8
	Cu = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(Cu)))
	Cv = *(*int32)(unsafe.Add(a, uint32(su)))
	Cw = *(*int32)(unsafe.Add(a, uint32(su)+4))
	m4 = Cv
	sv = Cw
	goto f2
gb:
	CK = m.G2
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	*(*int32)(unsafe.Add(a, uint32(CL))) = 0
	CM = m.G2
	CN = m.G2
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = CO + 4
	CP = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = m5
	*(*int32)(unsafe.Add(a, uint32(sy)+4)) = m6
	CQ = m.G2
	CR = m.G2
	CS = *(*int32)(unsafe.Add(a, uint32(CR)))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CS + 8
	goto ga
f3:
	Cy = m.G2
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = CA - 4
	CB = m.G2
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	sw = CD
	goto f4
f5:
	CF = m.G0
	g2 = CF - 16
	m.G0 = g2
	*(*int32)(unsafe.Add(a, uint32(g2))) = m4
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = m3
	CG = *(*int32)(unsafe.Add(a, _consts[15]))
	m5 = CG
	m6 = g2
	goto f6
f7:
	m.StepsLeft = b - 1
	Fn3986(m, m5, 16958485, m6)
	a = m.M
	b = m.StepsLeft
	CI = m.G1
	if CI == 1 {
		goto gb
	}
	goto f8
f9:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	hh = sz
	goto aU
aV:
	if hh != 0 {
		nq = hh
		nr = m8
		ns = m9
		eH = eA
		nt = na
		hn = nb
		goto a3
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aF)))
	sA = nc & 16384
	if sA != 0 {
		goto gc
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	C8 = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	nd = C7
	sB = C8
gd:
	hi = sB
	eG = nd
	hj = base.B2i32(nd == 0)
	hk = nc
	hl = sA
	goto aW
gc:
	nd = int32(uint32(nc)>>15) & 511
	sB = aF + 12
	goto gd
aX:
	if hj != 0 {
		nm = hi
		nn = eG
		no = hj
		np = eA
		goto o
	}
	ne = eG<<2 + hi - 4
	cH = eG
	sC = eA
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sD = base.B2i32(cH == 1)
	if sD == 0 {
		goto gf
	}
	ng = sD
	nh = sC
gg:
	if hl == 0 {
		goto gh
	}
	ni = int32(uint32(hk)>>15) & 511
gi:
	sF = base.B2i32(uint32(ni) <= uint32(cH))
	if uint32(ni) <= uint32(cH) {
		nm = sF
		nn = ng
		no = cH
		np = nh
		goto o
	}
	nj = sF
	nk = ng
	hm = cH
	nl = nh
	goto aY
gf:
	sE = cH - 1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	if nf == 0 {
		ne = ne - 4
		cH = sE
		sC = nf
		goto ge
	}
	ng = sE
	nh = nf
	goto gg
gh:
	Da = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ni = Da
	goto gi
aZ:
	m.StepsLeft = b - 1
	Fn3253(m, aF, hm)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		aO = aE
		aP = nj
		aQ = do
		aR = cG
		aS = nk
		aT = hm
		aU = nl
		aV = eB
		aW = aF
		aX = hk
		aY = hl
		aZ = eD
		a0 = eE
		a1 = eF
		a5 = e8
		a6 = e9
		a7 = fa
		a2 = 8
		goto b
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(do))) = aF
	goto a2
a4:
	if cG == 0 {
		eJ = aE
		eK = nq
		eL = do
		eM = cG
		eN = nr
		eO = ns
		eP = eH
		eQ = eB
		eR = aF
		eS = nt
		eT = hn
		eU = eC
		eV = eD
		eW = eE
		eX = eF
		fb = e8
		fc = e9
		fd = fa
		goto e
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aE)))
	sG = nu & 16384
	if sG != 0 {
		goto gj
	}
	Df = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	Dg = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	nv = Df
	sH = Dg
gk:
	ho = sH
	hp = sG
	eI = nv
	hq = base.B2i32(nv == 0)
	hr = nu
	goto a5
gj:
	nv = int32(uint32(nu)>>15) & 511
	sH = aE + 12
	goto gk
a6:
	if hq != 0 {
		nD = ho
		nE = eI
		nF = hq
		nG = eH
		goto p
	}
	hs = eI<<2 + ho - 4
	cI = eI
	sI = eH
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cI != 1 {
		goto gm
	}
	nx = hs
	ny = cI
	nz = sI
gn:
	if hp == 0 {
		goto gp
	}
	sL = int32(uint32(hr)>>15) & 511
gq:
	if uint32(sL) <= uint32(cI) {
		nD = nx
		nE = ny
		nF = cI
		nG = nz
		goto p
	}
	nA = nx
	nB = ny
	ht = cI
	nC = nz
	goto a7
gm:
	sJ = cI - 1
	nw = *(*int32)(unsafe.Add(a, uint32(hs)))
	sK = hs - 4
	if nw == 0 {
		hs = sK
		cI = sJ
		sI = nw
		goto gl
	}
	nx = sK
	ny = sJ
	nz = nw
	goto gn
gp:
	Di = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	sL = Di
	goto gq
a8:
	m.StepsLeft = b - 1
	Fn3253(m, aE, ht)
	a = m.M
	b = m.StepsLeft
	Dk = m.G1
	if Dk == 1 {
		aO = aE
		aP = nA
		aQ = hp
		aR = cG
		aS = nB
		aT = ht
		aU = nC
		aV = eB
		aW = aF
		aX = hr
		aY = hn
		aZ = eD
		a0 = eE
		a1 = eF
		a5 = e8
		a6 = e9
		a7 = fa
		a2 = 9
		goto b
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(cG))) = aE
	goto bb
bc:
	m.StepsLeft = b
	return
bd:
	sM = 0
	Do = m.G1
	if Do == 2 {
		goto gr
	}
	sN = sM
gs:
	Dv = m.G1
	if Dv == 2 {
		goto gt
	}
	sO = sM
gu:
	DC = m.G1
	if DC == 0 {
		goto gv
	}
	nW = sN
gw:
	DE = m.G1
	sP = 0
	if base.B2i32(DE == sP)|base.B2i32(sO == sP) != 0 {
		goto gx
	}
gy:
	DG = m.G1
	if DG == 0 {
		goto gz
	}
gA:
	DR = m.G1
	if DR == 1 {
		aO = nH
		aP = nI
		aQ = nJ
		aR = nK
		aS = nL
		aT = nM
		aU = nN
		aV = nO
		aW = nP
		aX = nQ
		aY = nR
		aZ = nT
		a0 = nU
		a1 = nV
		a5 = oA
		a6 = oB
		a7 = oC
		a2 = 10
		goto b
	}
	goto be
gr:
	Dp = m.G2
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dr - 4
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	sN = Du
	goto gs
gB:
	DH = m.G2
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	*(*int32)(unsafe.Add(a, uint32(DI))) = sQ
	DJ = m.G2
	DK = m.G2
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	sR = 4
	*(*int32)(unsafe.Add(a, uint32(DJ))) = DL + sR
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DN))) = nW
	DO = m.G2
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	*(*int32)(unsafe.Add(a, uint32(DO))) = DQ + sR
	goto gA
gt:
	Dw = m.G2
	Dx = m.G2
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dy - 4
	Dz = m.G2
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	sO = DB
	goto gu
gv:
	DD = *(*int32)(unsafe.Add(a, _consts[77]))
	nW = DD
	goto gw
gx:
	sQ = 0
	m.StepsLeft = b - 1
	Fn3986(m, nW, 16950463, sQ)
	a = m.M
	b = m.StepsLeft
	DF = m.G1
	if DF == 1 {
		goto gB
	}
	goto gy
gz:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3427(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, lw, lx, ly, lz, lA, R, lB, lC, lD, lE, lF, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, lP, lQ, d, e, P, J, V, gx, T, K, W int32
	var gy, L, N, U, Y, Q, O, lR, lS, lT, lU, lV, lW, lX, f, lY int32
	var gz, gA, ex, H, lZ, gB, ey, l2, l3, l4, l5, l6, l7, l8, Z, l9 int32
	var ma, mb, mc, md, me, mf, b3, mg, ez, mh, gC, gD, gE, mi, mj, gF int32
	var b4, mk, gG, ml, mm, b5, mn, gH, mo, mp, b6, mq, gI, mr, ms, eA int32
	var eB, mt, mu, mv, mw, mx, gJ, my, mz, mA, mB, mC, mD, mE, b7, mF int32
	var gK, gL, gM, eC, mG, gN, mH, mI, mJ, mK, mL, gO, mM, mN, b8, gP int32
	var mO, mP, mQ, mR, mS, mT, mU, eD, mV, mW, be, mX, gQ, mY, gR, mZ int32
	var m0, eE, m1, eF, m2, m3, gS, m4, gT, m5, gU, gV, m6, m7, m8, m9 int32
	var na, nb, gW, nc, nd, ne, gX, gY, nf, b9, ng, gZ, eG, nh, ni, nj int32
	var aD, nk, g0, nl, nm, nn, y, no, eH, np, nq, eI, nr, ns, ca, g1 int32
	var nt, nu, nv, nw, nx, ny, as, nz, nA, nB, nC, nD, nE, nF, g2, cb int32
	var I, bf, aE, g3, ab, nG, nH, nI, nJ, nK, nL, nM, aF, nN, nO, g4 int32
	var nP, eJ, at, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, eK int32
	var n2, g5, eL, n3, g6, eM, n4, n5, n6, n7, n8, g7, n9, oa, g8, g9 int32
	var ob, oc, od, oe, of, og, oh, ha, oi, oj, hb, ok, cc, cd, ol, om int32
	var hc, ce, on, hd, oo, op, he, eN, oq, or, os, ot, ou, ov, ow, hf int32
	var ox, oy, oz, hg, oA, ac, oB, oC, oD, hh, oE, aG, cf, oF, cg, oG int32
	var oH, ch, bg, bh, oI, oJ, hi, oK, ci, oL, hj, oM, hk, hl, aH, cj int32
	var ck, cl, oN, hm, hn, ho, hp, eO, bi, aI, cm, oO, hq, oP, aa, cn int32
	var oQ, eP, hr, co, oR, eQ, oS, oT, oU, oV, oW, hs, oX, oY, ht, hu int32
	var oZ, o0, o1, o2, o3, o4, o5, hv, o6, o7, hw, o8, cp, cq, o9, pa int32
	var hx, cr, pb, hy, pc, pd, hz, eR, pe, pf, pg, ph, pi, pj, pk, hA int32
	var pl, pm, pn, hB, po, ad, pp, pq, pr, ps, hC, aJ, cs, pt, eS, pu int32
	var ct, bj, bk, pv, pw, px, cu, py, pz, hD, aK, cv, cw, cx, hE, pA int32
	var hF, eT, eU, eV, eW, cy, pB, pC, eX, pD, pE, pF, bl, bm, bn, bo int32
	var bp, bq, pG, pH, pI, pJ, pK, pL, au, pM, pN, pO, pP, pQ, pR, pS int32
	var pT, cz, ae, pU, eY, hG, eZ, pV, e0, pW, pX, pY, pZ, p0, hH, p1 int32
	var p2, hI, hJ, p3, p4, p5, p6, p7, p8, p9, hK, qa, qb, hL, qc, cA int32
	var cB, qd, qe, hM, cC, qf, hN, qg, qh, hO, e1, qi, qj, qk, ql, qm int32
	var qn, qo, hP, qp, qq, qr, hQ, qs, af, qt, qu, hR, hS, qv, aL, cD int32
	var qw, cE, qx, qy, br, cF, bs, qz, qA, qB, cG, qC, hT, qD, hU, hV int32
	var cH, aM, cI, cJ, qE, hW, hX, hY, hZ, aN, e2, e3, bt, qF, qG, qH int32
	var bu, cK, x, qI, e4, h0, e5, qJ, e6, qK, qL, qM, qN, qO, h1, qP int32
	var qQ, h2, h3, qR, qS, qT, qU, qV, qW, qX, h4, qY, qZ, h5, q0, cL int32
	var cM, q1, q2, h6, cN, q3, h7, q4, q5, h8, e7, q6, q7, q8, q9, ra int32
	var rb, rc, h9, rd, re, rf, ia, rg, ag, rh, ri, rj, ib, rk, cO, aO int32
	var rl, cP, rm, rn, bv, cQ, bw, ro, rp, rq, cR, rr, ic, rs, id, ie int32
	var cS, aP, cT, cU, rt, ig, ih, ii, ij, av, e8, bx, aQ, ru, ik, rv int32
	var rw, cV, z, B, rx, e9, il, fa, ry, fb, rz, rA, rB, rC, rD, im int32
	var rE, rF, in, io, rG, rH, rI, rJ, rK, rL, rM, ip, rN, rO, iq, rP int32
	var cW, cX, rQ, rR, ir, cY, rS, is, rT, rU, it, fc, rV, rW, rX, rY int32
	var rZ, r0, r1, iu, r2, r3, r4, iv, r5, ah, r6, r7, iw, ix, r8, cZ int32
	var aR, r9, c0, sa, sb, by, bz, c1, sc, sd, se, c2, sf, iy, sg, iz int32
	var iA, c3, c4, c5, aS, sh, iB, iC, iD, iE, fd, fe, ff, c6, si, iF int32
	var iG, sj, sk, iH, sl, iI, sm, iJ, iK, iL, iM, iN, C, iO, aT, iP int32
	var E, bA, D, aw, A, sn, iQ, c7, c, so, bB, sp, fg, iR, fh, iS int32
	var sq, c8, sr, fi, ss, st, c9, da, su, sv, sw, sx, sy, db, sz, sA int32
	var iT, sB, ax, sC, fj, sD, fk, iU, iV, fl, aU, sE, fm, sF, sG, sH int32
	var sI, sJ, iW, sK, sL, iX, iY, sM, sN, sO, sP, sQ, sR, sS, iZ, sT int32
	var sU, i0, sV, dc, dd, sW, sX, i1, de, sY, i2, sZ, s0, i3, fn, s1 int32
	var s2, s3, s4, s5, s6, s7, i4, s8, s9, ta, i5, tb, ai, tc, td, te int32
	var tf, i6, aV, df, tg, dg, th, ti, dh, bC, bD, tj, tk, tl, di, tm int32
	var i7, tn, i8, i9, aW, dj, dk, dl, to, ja, jb, jc, jd, ay, aX, an int32
	var dm, tp, tq, je, dn, tr, ts, fo, tt, fp, jf, jg, fq, aY, tu, fr int32
	var tv, tw, tx, ty, tz, jh, tA, tB, ji, jj, tC, tD, tE, tF, tG, tH int32
	var tI, jk, tJ, tK, jl, tL, do, dp, tM, tN, jm, dq, tO, jn, tP, tQ int32
	var jo, fs, tR, tS, tT, tU, tV, tW, tX, jp, tY, tZ, t0, jq, t1, aj int32
	var t2, t3, t4, t5, jr, aZ, dr, t6, ds, t7, t8, dt, bE, bF, t9, ua int32
	var ub, du, uc, js, ud, jt, ju, a0, dv, dw, dx, ue, jv, jw, jx, jy int32
	var a1, bG, az, dy, uf, jz, ug, uh, ft, ui, fu, jA, jB, fv, a2, uj int32
	var fw, uk, ul, um, un, uo, jC, up, uq, jD, jE, ur, us, ut, uu, uv int32
	var uw, ux, jF, uy, uz, jG, uA, dz, dA, uB, uC, jH, dB, uD, jI, uE int32
	var uF, jJ, fx, uG, uH, uI, uJ, uK, uL, uM, jK, uN, uO, uP, jL, uQ int32
	var ak, uR, uS, uT, uU, jM, a3, dC, uV, dD, uW, uX, dE, bH, bI, uY int32
	var uZ, u0, dF, u1, jN, u2, jO, jP, a4, dG, dH, dI, u3, jQ, jR, jS int32
	var jT, a5, aA, al, dJ, u4, u5, dK, u6, u7, u8, u9, dL, va, vb, fy int32
	var vc, vd, ve, vf, vg, jU, vh, vi, jV, jW, vj, vk, vl, vm, vn, vo int32
	var vp, jX, vq, vr, jY, vs, dM, dN, vt, vu, jZ, dO, vv, j0, vw, vx int32
	var j1, fz, vy, vz, vA, vB, vC, vD, vE, j2, vF, vG, vH, j3, vI, ao int32
	var vJ, vK, j4, fA, fB, fC, vL, vM, vN, j5, bJ, dP, vO, vP, fD, vQ int32
	var fE, j6, j7, fF, a6, vR, fG, vS, vT, vU, vV, vW, j8, vX, vY, j9 int32
	var ka, vZ, v0, v1, v2, v3, v4, v5, kb, v6, v7, kc, v8, dQ, dR, v9 int32
	var wa, kd, dS, wb, ke, wc, wd, kf, fH, we, wf, wg, wh, wi, wj, wk int32
	var kg, wl, wm, wn, kh, wo, am, wp, wq, wr, ws, ki, a7, dT, wt, dU int32
	var wu, wv, dV, bK, bL, ww, wx, wy, dW, wz, kj, wA, kk, kl, a8, dX int32
	var dY, dZ, wB, km, kn, ko, kp, bM, bN, X, d0, wC, wD, d1, wE, wF int32
	var wG, d2, wH, wI, wJ, F, wK, kq, fI, bO, d3, wL, fJ, fK, wM, wN int32
	var bP, wO, wP, d4, wQ, wR, fL, wS, wT, wU, wV, wW, kr, wX, wY, ks int32
	var kt, wZ, w0, w1, w2, w3, w4, w5, ku, w6, w7, kv, w8, d5, d6, w9 int32
	var xa, kw, d7, xb, kx, xc, xd, ky, fM, xe, xf, xg, xh, xi, xj, xk int32
	var kz, xl, xm, xn, kA, xo, ap, xp, xq, kB, fN, fO, fP, xr, xs, xt int32
	var kC, aB, d8, xu, d9, xv, fQ, fR, xw, xx, fS, xy, ea, xz, xA, eb int32
	var xB, xC, fT, xD, xE, xF, xG, xH, kD, xI, xJ, kE, kF, xK, xL, xM int32
	var xN, xO, xP, xQ, kG, xR, xS, kH, xT, ec, ed, xU, xV, kI, ee, xW int32
	var kJ, xX, xY, kK, fU, xZ, x0, x1, x2, x3, x4, x5, kL, x6, x7, x8 int32
	var kM, x9, aq, ya, yb, kN, fV, fW, fX, yc, yd, ye, kO, fY, ef, yf int32
	var fZ, yg, kP, kQ, kR, kS, kT, yh, f0, yi, kU, eg, eh, yj, kV, yk int32
	var yl, ym, yn, yo, yp, yq, yr, ei, ys, yt, yu, yv, yw, yx, yy, yz int32
	var kW, kX, yA, yB, kY, yC, yD, yE, yF, yG, yH, kZ, yI, yJ, yK, yL int32
	var yM, k0, yN, f1, yO, ej, yP, yQ, yR, k1, ek, el, em, en, eo, yS int32
	var k2, k3, yT, yU, k4, a9, ba, ep, bb, bc, bd, yV, k5, k6, eq, k7 int32
	var k8, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, yW, yX int32
	var yY, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, yZ, y0 int32
	var er, y1, y2, y3, k9, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, y4, y5, es, y6, y7, y8, et, la, lb, lc, ld, le, lf, lg int32
	var lh, ar, li, lj, lk, ll, y9, za, lm, ln, gt, lo, gu, lp, lq, eu int32
	var lr, aC, zb, gv, ls, zc, zd, ze, lt, lu, gw, ev, zf, zg, ew, zh int32
	var zi, lv, zj, zk, zl, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, zm, zn, zo, zp, zq, zr, S, zs, zt, zu int32
	var zv int64
	G = 0
	lw = m.G1
	if lw == 2 {
		goto aA
	}
	d = l0
	e = l1
	P = G
	J = G
	V = G
	gx = G
	T = G
	K = G
	W = G
	gy = G
	L = G
	N = G
	U = G
	Y = G
	Q = G
	O = G
aB:
	lR = m.G1
	if lR == 2 {
		goto aC
	}
	f = G
aD:
	lY = m.G1
	if lY == 0 {
		goto aE
	}
	ex = gx
	H = gy
aF:
	lZ = m.G1
	gB = 0
	if base.B2i32(lZ == gB)|base.B2i32(f == gB) != 0 {
		goto aG
	}
aH:
	mE = m.G1
	if mE != 0 {
		goto aI
	}
	b7 = base.B2i32(e == 0)
aJ:
	mF = m.G1
	if mF == 0 {
		goto aK
	}
	eC = b7
aL:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(f == 1) != 0 {
		goto aM
	}
	b9 = eC
aN:
	ng = m.G1
	if ng == 0 {
		goto aO
	}
	eG = b9
aP:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(f == 2) != 0 {
		goto aQ
	}
	aD = eG
aR:
	nk = m.G1
	if aD != 0 {
		goto aS
	}
	g0 = 1
aT:
	if g0 == 0 {
		k9 = d
		gf = P
		gg = J
		gh = V
		gi = aD
		gj = T
		gk = K
		gl = W
		gm = L
		gn = N
		gp = U
		gq = Y
		gr = Q
		gs = O
		goto aU
	}
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(f == 3) != 0 {
		goto aV
	}
	y = Y
aW:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(f == 4) != 0 {
		goto aX
	}
	eI = aD
aY:
	nr = m.G1
	ns = m.G1
	if ns != 0 {
		goto aZ
	}
	ca = base.B2i32(eI == 0)
a0:
	if ca != 0 {
		goto a1
	}
	g1 = 1
a2:
	if g1 != 0 {
		goto a3
	}
a4:
	pQ = m.G1
	if pQ == 0 {
		goto a5
	}
	cz = ca
	ae = W
a6:
	pU = m.G1
	if pU == 0 {
		goto a7
	}
	eZ = cz
a8:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(f == 6) != 0 {
		goto a9
	}
	af = eZ
ba:
	qt = m.G1
	if qt == 0 {
		goto bb
	}
	aL = V
	cD = T
bc:
	qw = m.G1
	if qw == 0 {
		goto bd
	}
	br = P
	cF = af
	bs = cD
be:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(f == 7) != 0 {
		goto bf
	}
	cG = cF
bg:
	qC = m.G1
	if qC == 0 {
		goto bh
	}
	hU = aL
	hV = cG
bi:
	cH = br
	aM = hU
	cI = hV
	cJ = bs
g:
	qE = m.G1
	if qE != 0 {
		goto bj
	}
	hW = d + 16
	if aM != 0 {
		goto bk
	}
	hX = hW
bl:
	hY = hW
	hZ = hX
bm:
	aN = cH
	e2 = hY
	e3 = cJ
	bt = hZ
v:
	qF = m.G1
	if qF == 0 {
		goto bn
	}
	bu = e2
	cK = e3
	x = U
bo:
	qI = m.G1
	if qI == 0 {
		goto bp
	}
	e5 = cK
bq:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(f == 8) != 0 {
		goto br
	}
	ag = e5
bs:
	rh = m.G1
	if rh == 0 {
		goto bt
	}
	cO = aN
	aO = bt
bu:
	rl = m.G1
	if rl == 0 {
		goto bv
	}
	bv = cO
	cQ = ag
	bw = N
bw:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(f == 9) != 0 {
		goto bx
	}
	cR = cQ
by:
	rr = m.G1
	if rr == 0 {
		goto bz
	}
	id = aO
	ie = cR
bA:
	cS = bv
	aP = id
	cT = ie
	cU = bw
h:
	rt = m.G1
	if rt != 0 {
		goto bB
	}
	ig = d + 16
	if aP != 0 {
		goto bC
	}
	ih = ig
bD:
	ii = ig
	ij = ih
bE:
	av = cS
	e8 = ii
	bx = cU
	aQ = ij
w:
	ru = m.G1
	if ru == 0 {
		goto bF
	}
	cV = bu
	z = e8
	B = Q
bG:
	rx = m.G1
	if rx == 0 {
		goto bH
	}
	fa = cV
bI:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(f == 10) != 0 {
		goto bJ
	}
	ah = aQ
bK:
	r6 = m.G1
	if r6 == 0 {
		goto bL
	}
	cZ = fa
	aR = ae
bM:
	r9 = m.G1
	if r9 == 0 {
		goto bN
	}
	by = av
	bz = ah
	c1 = cZ
bO:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(f == 11) != 0 {
		goto bP
	}
	c2 = c1
bQ:
	sf = m.G1
	if sf == 0 {
		goto bR
	}
	iz = c2
	iA = aR
bS:
	c3 = by
	c4 = bz
	c5 = iz
	aS = iA
i:
	sh = m.G1
	if sh != 0 {
		goto bT
	}
	iB = x + 16
	if aS != 0 {
		goto bU
	}
	iC = iB
bV:
	iD = iB
	iE = iC
bW:
	fd = c3
	fe = c4
	ff = iD
	c6 = iE
x:
	si = m.G1
	if si == 0 {
		goto bX
	}
	iK = fe
	iL = ff
	iM = c6
	iN = bx
	C = O
bY:
	iO = fd
	aT = J
	iP = iK
	E = iL
	bA = K
	D = iM
	aw = L
	A = iN
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sn = m.G1
	if sn == 0 {
		goto b0
	}
	c7 = iO
	c = iP
b1:
	so = m.G1
	if so == 0 {
		goto b2
	}
	fj = c7
b3:
	sD = m.G1
	if sD == 0 {
		goto b4
	}
	fl = fj
	aU = bA
b5:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(f == 12) != 0 {
		goto b6
	}
	ai = aT
b7:
	tc = m.G1
	if tc == 0 {
		goto b8
	}
	aV = fl
	df = aw
b9:
	tg = m.G1
	if tg == 0 {
		goto ca
	}
	dh = ai
	bC = aU
	bD = df
cb:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(f == 13) != 0 {
		goto cc
	}
	di = dh
cd:
	tm = m.G1
	if tm == 0 {
		goto ce
	}
	i8 = aV
	i9 = di
cf:
	aW = i8
	dj = i9
	dk = bC
	dl = bD
j:
	to = m.G1
	if to != 0 {
		goto cg
	}
	ja = c + 16
	if aW != 0 {
		goto ch
	}
	jb = ja
ci:
	jc = ja
	jd = jb
cj:
	ay = jc
	aX = dk
	an = dl
	dm = jd
y:
	tp = m.G1
	if tp == 0 {
		goto ck
	}
	dn = dm
cl:
	tr = m.G1
	if tr == 0 {
		goto cm
	}
	fo = dn
cn:
	tt = m.G1
	if tt == 0 {
		goto co
	}
	fq = fo
	aY = aX
cp:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(f == 14) != 0 {
		goto cq
	}
	aj = ay
cr:
	t2 = m.G1
	if t2 == 0 {
		goto cs
	}
	aZ = fq
	dr = an
ct:
	t6 = m.G1
	if t6 == 0 {
		goto cu
	}
	dt = aj
	bE = aY
	bF = dr
cv:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(f == 15) != 0 {
		goto cw
	}
	du = dt
cx:
	uc = m.G1
	if uc == 0 {
		goto cy
	}
	jt = aZ
	ju = du
cz:
	a0 = jt
	dv = ju
	dw = bE
	dx = bF
k:
	ue = m.G1
	if ue != 0 {
		goto cA
	}
	jv = c + 16
	if a0 != 0 {
		goto cB
	}
	jw = jv
cC:
	jx = jv
	jy = jw
cD:
	a1 = jx
	bG = dw
	az = dx
	dy = jy
z:
	uf = m.G1
	if uf == 0 {
		goto cE
	}
	ft = dy
cF:
	ui = m.G1
	if ui == 0 {
		goto cG
	}
	fv = ft
	a2 = bG
cH:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(f == 16) != 0 {
		goto cI
	}
	ak = a1
cJ:
	uR = m.G1
	if uR == 0 {
		goto cK
	}
	a3 = fv
	dC = az
cL:
	uV = m.G1
	if uV == 0 {
		goto cM
	}
	dE = ak
	bH = a2
	bI = dC
cN:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(f == 17) != 0 {
		goto cO
	}
	dF = dE
cP:
	u1 = m.G1
	if u1 == 0 {
		goto cQ
	}
	jO = a3
	jP = dF
cR:
	a4 = jO
	dG = jP
	dH = bH
	dI = bI
l:
	u3 = m.G1
	if u3 != 0 {
		goto cS
	}
	jQ = c + 16
	if a4 != 0 {
		goto cT
	}
	jR = jQ
cU:
	jS = jQ
	jT = jR
cV:
	a5 = jS
	aA = dH
	al = dI
	dJ = jT
A:
	u4 = m.G1
	if u4 == 0 {
		goto cW
	}
	dK = dJ
cX:
	u6 = m.G1
	if base.B2i32(u6 == 0)|base.B2i32(f == 18) != 0 {
		goto cY
	}
cZ:
	u8 = m.G1
	if u8 == 0 {
		goto c0
	}
	dL = dK
c1:
	va = m.G1
	if va|dL == 0 {
		bJ = a5
		dP = c + 16
		goto B
	}
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(f == 19) != 0 {
		goto c2
	}
	ao = dL
c3:
	vJ = m.G1
	if vJ == 0 {
		goto c4
	}
	fC = a5
c5:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(f == 20) != 0 {
		goto c6
	}
	j5 = ao
c7:
	bJ = fC
	dP = j5
B:
	vO = m.G1
	if vO == 0 {
		goto c8
	}
	fD = dP
c9:
	vQ = m.G1
	if vQ == 0 {
		goto da
	}
	fF = fD
	a6 = aA
db:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(f == 21) != 0 {
		goto dc
	}
	am = bJ
dd:
	wp = m.G1
	if wp == 0 {
		goto de
	}
	a7 = fF
	dT = al
df:
	wt = m.G1
	if wt == 0 {
		goto dg
	}
	dV = am
	bK = a6
	bL = dT
dh:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(f == 22) != 0 {
		goto di
	}
	dW = dV
dj:
	wz = m.G1
	if wz == 0 {
		goto dk
	}
	kk = a7
	kl = dW
dl:
	a8 = kk
	dX = kl
	dY = bK
	dZ = bL
m:
	wB = m.G1
	if wB != 0 {
		goto dm
	}
	km = c + 16
	if a8 != 0 {
		goto dn
	}
	kn = km
do:
	ko = km
	kp = kn
dp:
	bM = ko
	bN = dY
	X = dZ
	d0 = kp
C:
	wC = m.G1
	if wC == 0 {
		goto dq
	}
	d1 = d0
dr:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(f == 23) != 0 {
		goto ds
	}
	d2 = d1
dt:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(f == 24) != 0 {
		goto du
	}
	F = d2
dv:
	wK = m.G1
	if wK == 0 {
		goto dw
	}
	bO = bM
	d3 = bN
dx:
	wL = m.G1
	if wL == 0 {
		goto dy
	}
	fK = d3
dz:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(f == 25) != 0 {
		goto dA
	}
dB:
	bP = fK
D:
	wO = m.G1
	if wO == 0 {
		goto dC
	}
	d4 = bO
dD:
	wQ = m.G1
	if wQ|d4 == 0 {
		aB = bP
		d8 = c + 16
		goto E
	}
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(f == 26) != 0 {
		goto dE
	}
	ap = d4
dF:
	xp = m.G1
	if xp == 0 {
		goto dG
	}
	fP = bP
dH:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(f == 27) != 0 {
		goto dI
	}
	kC = ap
dJ:
	aB = fP
	d8 = kC
E:
	xu = m.G1
	if xu == 0 {
		goto dK
	}
	d9 = d8
dL:
	xv = m.G1
	if xv == 0 {
		goto dM
	}
	fR = d9
dN:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(f == 28) != 0 {
		goto dO
	}
dP:
	fS = fR
F:
	xy = m.G1
	if xy != 0 {
		goto dQ
	}
	ea = base.B2i32(F == c)
dR:
	xz = m.G1
	if xz == 0 {
		goto dS
	}
	eb = ea
dT:
	xB = m.G1
	if xB|eb == 0 {
		fY = aB
		ef = F + 16
		goto G
	}
	xC = m.G1
	if base.B2i32(xC == 0)|base.B2i32(f == 29) != 0 {
		goto dU
	}
	aq = eb
dV:
	ya = m.G1
	if ya == 0 {
		goto dW
	}
	fX = aB
dX:
	yc = m.G1
	if base.B2i32(yc == 0)|base.B2i32(f == 30) != 0 {
		goto dY
	}
	kO = aq
dZ:
	fY = fX
	ef = kO
G:
	yf = m.G1
	if yf == 0 {
		goto d0
	}
	kQ = ef
	kR = fY
d1:
	kS = kQ
	kT = kR
d2:
	yh = m.G1
	if yh == 0 {
		goto d3
	}
	eg = kS
	eh = kT
d4:
	yj = m.G1
	if A != 0 {
		goto d5
	}
	kV = 1
d6:
	if kV != 0 {
		goto d7
	}
	ej = A
d8:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(f == 32) != 0 {
		goto d9
	}
	k1 = F
ea:
	ek = k1
	el = eg
	em = eh
	en = X
	eo = ej
H:
	yS = m.G1
	if base.B2i32(yS == 0)|base.B2i32(f == 33) != 0 {
		goto eb
	}
	k4 = c
ec:
	a9 = ek
	ba = el
	ep = k4
	bb = em
	bc = en
	bd = eo
n:
	yV = m.G1
	if yV == 0 {
		goto ed
	}
	bQ = a9
	bR = ba
	bS = ep
	bT = E
	bU = z
	bV = bb
	bW = D
	bX = bc
	bY = bd
	bZ = x
	b0 = y
	b1 = B
	b2 = C
o:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(f == 34) != 0 {
		goto ee
	}
ef:
	yY = m.G1
	if yY == 0 {
		goto eg
	}
	f2 = bQ
	f3 = bR
	f4 = bS
	f5 = bT
	f6 = bU
	f7 = bV
	f8 = bW
	f9 = bX
	ga = bY
	gb = bZ
	gc = b0
	gd = b1
	ge = b2
eh:
	yZ = m.G1
	if yZ == 0 {
		goto ei
	}
	er = d
ej:
	y1 = m.G1
	if base.B2i32(y1 == 0)|base.B2i32(f == 35) != 0 {
		goto ek
	}
el:
	y3 = m.G1
	if y3 == 0 {
		goto em
	}
	k9 = er
	gf = f2
	gg = f3
	gh = f4
	gi = f5
	gj = f6
	gk = f7
	gl = f8
	gm = f9
	gn = ga
	gp = gb
	gq = gc
	gr = gd
	gs = ge
aU:
	y4 = m.G1
	if y4 == 0 {
		goto en
	}
	es = k9
eo:
	y6 = m.G1
	if base.B2i32(y6 == 0)|base.B2i32(f == 36) != 0 {
		goto ep
	}
eq:
	y8 = m.G1
	if y8 == 0 {
		goto er
	}
	et = es
	la = gf
	lb = gg
	lc = gh
	ld = gi
	le = gj
	lf = gk
	lg = gl
	lh = gm
	ar = gn
	li = gp
	lj = gq
	lk = gr
	ll = gs
es:
	y9 = m.G1
	if y9 == 0 {
		goto et
	}
	ln = e
	gt = la
	lo = lc
	gu = le
	lp = lg
eu:
	lq = ln
	eu = lo
	lr = ld
	aC = lp
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zb = m.G1
	if zb == 0 {
		goto ew
	}
	gw = lq
	ev = lr
ex:
	zf = m.G1
	if zf == 0 {
		goto ey
	}
	ew = gw
ez:
	zh = m.G1
	if base.B2i32(zh == 0)|base.B2i32(f == 37) != 0 {
		goto eA
	}
eB:
	lv = ew
eC:
	zj = m.G1
	if zj == 0 {
		goto eD
	}
f:
	zk = m.G1
	if zk == 0 {
		goto eE
	}
c:
	zl = m.G1
	if zl == 0 {
		goto eF
	}
eG:
	m.StepsLeft = b
	return
aA:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + -64
	lA = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(R)))
	lC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(R)+16))
	lF = *(*int32)(unsafe.Add(a, uint32(R)+20))
	lG = *(*int32)(unsafe.Add(a, uint32(R)+24))
	lH = *(*int32)(unsafe.Add(a, uint32(R)+28))
	lI = *(*int32)(unsafe.Add(a, uint32(R)+32))
	lJ = *(*int32)(unsafe.Add(a, uint32(R)+36))
	lK = *(*int32)(unsafe.Add(a, uint32(R)+40))
	lL = *(*int32)(unsafe.Add(a, uint32(R)+44))
	lM = *(*int32)(unsafe.Add(a, uint32(R)+48))
	lN = *(*int32)(unsafe.Add(a, uint32(R)+52))
	lO = *(*int32)(unsafe.Add(a, uint32(R)+56))
	lP = *(*int32)(unsafe.Add(a, uint32(R)+60))
	lQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = lB
	e = lQ
	P = lC
	J = lD
	V = lE
	gx = lF
	T = lG
	K = lH
	W = lI
	gy = lJ
	L = lK
	N = lL
	U = lM
	Y = lN
	Q = lO
	O = lP
	goto aB
a:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = w
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(S)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = v
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu - -64
	m.StepsLeft = b
	return
aC:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	f = lX
	goto aD
aE:
	gz = m.G0
	gA = gz - 16
	m.G0 = gA
	ex = gz
	H = gA
	goto aF
aG:
	ey = 0
	l2 = m.G1
	if l2 == 2 {
		goto eH
	}
	Z = d
eI:
	l9 = m.G1
	if l9 == 2 {
		goto eJ
	}
	b3 = ey
eK:
	mg = m.G1
	if mg != 0 {
		goto eL
	}
	ez = base.B2i32(Z == 0)
eM:
	mh = m.G1
	if mh == 0 {
		goto eN
	}
	gD = ez
	gE = ey
eO:
	mi = m.G1
	if mi == 0 {
		goto eP
	}
	b4 = Z
eQ:
	mk = m.G1
	gG = 0
	if base.B2i32(mk == gG)|base.B2i32(b3 == gG) != 0 {
		goto eR
	}
eS:
	mm = m.G1
	if mm == 0 {
		goto eT
	}
	b5 = b4
eU:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(b3 == 1) != 0 {
		goto eV
	}
eW:
	mp = m.G1
	if mp == 0 {
		goto I
	}
	b6 = b5
J:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(b3 == 2) != 0 {
		goto eX
	}
eY:
	ms = m.G1
	if ms == 0 {
		goto eZ
	}
I:
	mD = m.G1
	if mD == 1 {
		g = d
		h = e
		i = P
		j = J
		k = V
		l = ex
		n = T
		o = K
		p = W
		q = L
		r = N
		s = U
		t = Y
		u = Q
		v = O
		w = 0
		goto a
	}
	goto aH
eH:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	Z = l8
	goto eI
p:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = eB
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	gJ = 4
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + gJ
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = eA
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + gJ
	goto I
eJ:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	b3 = mf
	goto eK
eL:
	ez = ey
	goto eM
eN:
	if ez != 0 {
		b6 = Z
		goto J
	}
	if Z&3 != 0 {
		b6 = Z
		goto J
	}
	gC = *(*int32)(unsafe.Add(a, uint32(Z)))
	gD = gC
	gE = base.B2i32(gC&2048 == 0)
	goto eO
eP:
	if gE != 0 {
		b5 = Z
		goto eU
	}
	if gD&8223 == 8194 {
		goto e0
	}
	gF = Z
e1:
	b4 = gF
	goto eQ
e0:
	mj = *(*int32)(unsafe.Add(a, uint32(Z+68)))
	gF = mj
	goto e1
eR:
	m.StepsLeft = b - 1
	Fn4096(m, b4)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		eA = b4
		eB = 0
		goto p
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	m.StepsLeft = b - 1
	Fn3394(m, b5)
	a = m.M
	b = m.StepsLeft
	gH = 1
	mo = m.G1
	if mo == gH {
		eA = b5
		eB = gH
		goto p
	}
	goto eW
eX:
	gI = 2
	m.StepsLeft = b - 1
	Fn3989(m, b6, gI)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		eA = b6
		eB = gI
		goto p
	}
	goto eY
eZ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	b7 = ex
	goto aJ
aK:
	if b7 != 0 {
		bQ = P
		bR = J
		bS = V
		bT = b7
		bU = T
		bV = K
		bW = W
		bX = L
		bY = N
		bZ = U
		b0 = Y
		b1 = Q
		b2 = O
		goto o
	}
	gK = e & 3
	if gK != 0 {
		bQ = P
		bR = J
		bS = V
		bT = gK
		bU = T
		bV = K
		bW = W
		bX = L
		bY = N
		bZ = U
		b0 = Y
		b1 = Q
		b2 = O
		goto o
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	gM = base.B2i32(gL&31 != 3)
	if gL&31 != 3 {
		bQ = P
		bR = J
		bS = V
		bT = gM
		bU = T
		bV = K
		bW = W
		bX = L
		bY = N
		bZ = U
		b0 = Y
		b1 = Q
		b2 = O
		goto o
	}
	eC = gM
	goto aL
aM:
	gN = 0
	mH = m.G1
	if mH == 2 {
		goto e2
	}
	b8 = e
	gP = gN
e3:
	mO = m.G1
	if mO == 2 {
		goto e4
	}
	eD = gN
e5:
	mV = m.G1
	if mV == 0 {
		goto e6
	}
	be = gP
e7:
	mX = m.G1
	if be != 0 {
		goto e8
	}
	gQ = 1
e9:
	if gQ != 0 {
		goto fa
	}
	eF = be
fb:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(eD == 1) != 0 {
		goto fc
	}
	gT = b8
fd:
	m5 = m.G1
	if m5 == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gY = 1
	nf = m.G1
	if nf == gY {
		g = d
		h = e
		i = P
		j = J
		k = V
		l = eC
		n = T
		o = K
		p = W
		q = L
		r = N
		s = U
		t = Y
		u = Q
		v = O
		w = gY
		goto a
	}
	b9 = gX
	goto aN
e2:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 8
	mL = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(gO)))
	mN = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	b8 = mM
	gP = mN
	goto e3
L:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = gV
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	nb = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = b8
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = gU
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 8
	gX = 0
	goto K
e4:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	eD = mU
	goto e5
e6:
	mW = *(*int32)(unsafe.Add(a, _consts[78]))
	be = mW
	goto e7
e8:
	gQ = mX
	goto e9
fa:
	mY = m.G1
	gR = 0
	if base.B2i32(mY == gR)|base.B2i32(eD == gR) != 0 {
		goto ff
	}
	eE = be
fg:
	m1 = m.G1
	if m1 == 0 {
		goto fh
	}
fi:
	eF = eE
	goto fb
ff:
	m.StepsLeft = b - 1
	mZ = Fn7932(m, 16912191, 17)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		gU = be
		gV = 0
		goto L
	}
	eE = mZ
	goto fg
fh:
	*(*int32)(unsafe.Add(a, _consts[78])) = eE
	goto fi
fc:
	m.StepsLeft = b - 1
	m3 = Fn8480(m, b8, eF)
	a = m.M
	b = m.StepsLeft
	gS = 1
	m4 = m.G1
	if m4 == gS {
		gU = eF
		gV = gS
		goto L
	}
	gT = m3
	goto fd
fe:
	gX = gT
	goto K
aO:
	gZ = base.B2i32(b9 != 2)
	if b9 != 2 {
		f2 = P
		f3 = J
		f4 = V
		f5 = gZ
		f6 = T
		f7 = K
		f8 = W
		f9 = L
		ga = N
		gb = U
		gc = Y
		gd = Q
		ge = O
		goto eh
	}
	eG = gZ
	goto aP
aQ:
	m.StepsLeft = b - 1
	ni = Fn3428(m, d, e)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		g = d
		h = e
		i = P
		j = J
		k = V
		l = eG
		n = T
		o = K
		p = W
		q = L
		r = N
		s = U
		t = Y
		u = Q
		v = O
		w = 2
		goto a
	}
	aD = ni
	goto aR
aS:
	g0 = nk
	goto aT
aV:
	m.StepsLeft = b - 1
	nm = Fn3409(m, d)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		g = d
		h = e
		i = P
		j = J
		k = V
		l = aD
		n = T
		o = K
		p = W
		q = L
		r = N
		s = U
		t = Y
		u = Q
		v = O
		w = 3
		goto a
	}
	y = nm
	goto aW
aX:
	eH = 0
	m.StepsLeft = b - 1
	np = Fn3424(m, d, d, e, eH, eH, eH)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		g = d
		h = e
		i = P
		j = J
		k = V
		l = aD
		n = T
		o = K
		p = W
		q = L
		r = N
		s = U
		t = y
		u = Q
		v = O
		w = 4
		goto a
	}
	eI = np
	goto aY
aZ:
	ca = eI
	goto a0
a1:
	g1 = nr
	goto a2
a3:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(f == 5) != 0 {
		goto fj
	}
fk:
	goto a4
fj:
	nu = m.G1
	if nu == 2 {
		goto fl
	}
	g2 = G
	cb = G
	I = d
	bf = G
	aE = G
	g3 = G
	ab = G
fm:
	nG = m.G1
	if nG == 2 {
		goto fn
	}
	aF = G
fo:
	nN = m.G1
	if nN == 0 {
		goto fp
	}
	eJ = g2
	at = g3
fq:
	nQ = m.G1
	if nQ == 0 {
		goto fr
	}
	eK = eJ
fs:
	n2 = m.G1
	if n2 == 0 {
		goto ft
	}
	eL = eK
fu:
	n3 = m.G1
	g6 = 0
	if base.B2i32(n3 == g6)|base.B2i32(aF == g6) != 0 {
		goto fv
	}
	ac = cb
fw:
	oB = m.G1
	if oB == 0 {
		goto fx
	}
	aG = eL
	cf = bf
fy:
	oF = m.G1
	if oF == 0 {
		goto fz
	}
	ch = ac
	bg = cf
	bh = aE
fA:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(aF == 1) != 0 {
		goto fB
	}
	ci = ch
fC:
	oL = m.G1
	if oL == 0 {
		goto fD
	}
	hk = aG
	hl = ci
fE:
	aH = hk
	cj = hl
	ck = bg
	cl = bh
q:
	oN = m.G1
	if oN != 0 {
		goto fF
	}
	hm = I + 16
	if aH != 0 {
		goto fG
	}
	hn = hm
fH:
	ho = hm
	hp = hn
fI:
	eO = ho
	bi = ck
	aI = cl
	cm = hp
M:
	oO = m.G1
	if oO == 0 {
		goto fJ
	}
	aa = cm
	cn = eO
fK:
	oQ = m.G1
	if oQ == 0 {
		goto fL
	}
	co = cn
fM:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(aF == 2) != 0 {
		goto fN
	}
	ad = bi
fO:
	pp = m.G1
	if pp == 0 {
		goto fP
	}
	aJ = co
	cs = aI
fQ:
	pt = m.G1
	if pt == 0 {
		goto fR
	}
	ct = ad
	bj = cs
	bk = ab
fS:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(aF == 3) != 0 {
		goto fT
	}
	cu = ct
fU:
	py = m.G1
	if py == 0 {
		goto fV
	}
	hD = aJ
fW:
	aK = hD
	cv = cu
	cw = bj
	cx = bk
r:
	if aK != 0 {
		goto fX
	}
	hE = aa + 16
fY:
	pA = m.G1
	if pA != 0 {
		goto fZ
	}
	hF = hE
f0:
	eT = aK
	eU = cv
	eV = cw
	eW = cx
	cy = hF
N:
	pB = m.G1
	if pB == 0 {
		goto f1
	}
	eX = cy
f2:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(aF == 4) != 0 {
		goto f3
	}
O:
	pF = m.G1
	if pF == 0 {
		goto f4
	}
P:
	pP = m.G1
	if pP == 1 {
		g = d
		h = e
		i = P
		j = J
		k = V
		l = ca
		n = T
		o = K
		p = W
		q = L
		r = N
		s = U
		t = y
		u = Q
		v = O
		w = 5
		goto a
	}
	goto fk
fl:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 28
	ny = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = *(*int32)(unsafe.Add(a, uint32(as)))
	nA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(as)+12))
	nC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	nD = *(*int32)(unsafe.Add(a, uint32(as)+20))
	nE = *(*int32)(unsafe.Add(a, uint32(as)+24))
	nF = *(*int32)(unsafe.Add(a, uint32(as)+8))
	g2 = nA
	cb = nF
	I = nz
	bf = nB
	aE = nC
	g3 = nD
	ab = nE
	goto fm
d:
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = bq
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 4
	pL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = bp
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 28
	goto P
fn:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	aF = nM
	goto fo
fp:
	nO = m.G0
	g4 = nO - 16
	m.G0 = g4
	nP = *(*int32)(unsafe.Add(a, _consts[76]))
	eJ = base.B2i32(nP == I)
	at = g4
	goto fq
fr:
	if eJ != 0 {
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, _consts[4]))
	if nR == I {
		goto b
	}
	nS = *(*int32)(unsafe.Add(a, _consts[16]))
	if nS == I {
		goto b
	}
	nT = *(*int32)(unsafe.Add(a, _consts[79]))
	if nT == I {
		goto b
	}
	nU = *(*int32)(unsafe.Add(a, _consts[80]))
	if nU == I {
		goto b
	}
	nV = *(*int32)(unsafe.Add(a, _consts[81]))
	if nV == I {
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, _consts[82]))
	if nW == I {
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, _consts[83]))
	if nX == I {
		goto b
	}
	nY = *(*int32)(unsafe.Add(a, _consts[84]))
	if nY == I {
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, _consts[85]))
	if nZ == I {
		goto b
	}
	n0 = *(*int32)(unsafe.Add(a, _consts[86]))
	if n0 != I {
		goto O
	}
b:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	eK = base.B2i32(n1&1 == 0)
	goto fs
ft:
	if eK == 0 {
		goto f5
	}
f6:
	eO = cb
	bi = bf
	aI = aE
	cm = I + 16
	goto M
f7:
	eL = g5
	goto fu
f5:
	g5 = *(*int32)(unsafe.Add(a, uint32(I+96)))
	if g5 != 0 {
		goto f7
	}
	goto f6
fv:
	eM = 0
	n4 = m.G1
	if n4 == 2 {
		goto f8
	}
	g8 = eM
	g9 = eM
f9:
	ob = m.G1
	if ob == 2 {
		goto ga
	}
	ha = eM
gb:
	oi = m.G1
	if oi == 0 {
		goto gc
	}
	cc = g8
	cd = g9
gd:
	ol = m.G1
	if ol == 0 {
		goto ge
	}
	ce = cc
gf:
	on = m.G1
	hd = 0
	if base.B2i32(on == hd)|base.B2i32(ha == hd) != 0 {
		goto gg
	}
	he = ce
gh:
	eN = he
Q:
	oq = m.G1
	if oq == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	oA = m.G1
	if oA == 1 {
		bl = eL
		bm = cb
		bn = bf
		bo = aE
		bp = ab
		bq = 0
		goto d
	}
	ac = hg
	goto fw
f8:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 8
	n8 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(g7)))
	oa = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	g8 = n9
	g9 = oa
	goto f9
gj:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = 0
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = ce
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = cd
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 8
	hg = 0
	goto R
ga:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 4
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	ha = oh
	goto gb
gc:
	oj = m.G0
	hb = oj - 16
	m.G0 = hb
	ok = *(*int32)(unsafe.Add(a, _consts[87]))
	cc = ok
	cd = hb
	goto gd
ge:
	if cc == 0 {
		goto gk
	}
	om = *(*int32)(unsafe.Add(a, _consts[88]))
	if om == 0 {
		eN = cc
		goto Q
	}
	hc = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = hc
	ce = hc
	goto gf
gk:
	eN = 18707840
	goto Q
gg:
	m.StepsLeft = b - 1
	oo = Fn8858(m, ce)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		goto gj
	}
	he = oo
	goto gh
gi:
	m.G0 = cd + 16
	hg = eN
	goto R
fx:
	if ac == 0 {
		goto S
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if oC != 0 {
		goto S
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if oD == 0 {
		eO = ac
		bi = bf
		aI = aE
		cm = I + 16
		goto M
	}
S:
	hh = 0
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	aG = hh
	cf = base.B2i32(oE&1 == hh)
	goto fy
fz:
	if cf != 0 {
		aH = aG
		cj = ac
		ck = cf
		cl = aE
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(I+96)))
	oG = base.B2i32(cg == 0)
	if cg == 0 {
		aH = aG
		cj = ac
		ck = cg
		cl = oG
		goto q
	}
	oH = *(*int32)(unsafe.Add(a, uint32(ac)))
	ch = oH
	bg = cg
	bh = at + 8
	goto fA
fB:
	m.StepsLeft = b - 1
	oJ = Fn7457(m, bg, ch, bh)
	a = m.M
	b = m.StepsLeft
	hi = 1
	oK = m.G1
	if oK == hi {
		bl = aG
		bm = ch
		bn = bg
		bo = bh
		bp = ab
		bq = hi
		goto d
	}
	ci = oJ
	goto fC
fD:
	hj = base.B2i32(ci == 0)
	if ci == 0 {
		aH = aG
		cj = hj
		ck = bg
		cl = bh
		goto q
	}
	oM = *(*int32)(unsafe.Add(a, uint32(at)+8))
	hk = oM
	hl = hj
	goto fE
fF:
	ho = cj
	hp = aH
	goto fI
fG:
	hn = aH
	goto fH
fJ:
	hq = *(*int32)(unsafe.Add(a, uint32(cm+44)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+2)))
	aa = hq
	cn = base.B2i32(oP&1 == 0)
	goto fK
fL:
	if cn == 0 {
		goto gl
	}
	hr = cn
gm:
	eT = hr
	eU = bi
	eV = aI
	eW = ab
	cy = aa + 16
	goto N
gn:
	co = eP
	goto fM
gl:
	eP = *(*int32)(unsafe.Add(a, uint32(aa+96)))
	if eP != 0 {
		goto gn
	}
	hr = eP
	goto gm
fN:
	eQ = 0
	oS = m.G1
	if oS == 2 {
		goto gp
	}
	ht = eQ
	hu = eQ
gq:
	oZ = m.G1
	if oZ == 2 {
		goto gr
	}
	hv = eQ
gs:
	o6 = m.G1
	if o6 == 0 {
		goto gt
	}
	cp = ht
	cq = hu
gu:
	o9 = m.G1
	if o9 == 0 {
		goto gv
	}
	cr = cp
gw:
	pb = m.G1
	hy = 0
	if base.B2i32(pb == hy)|base.B2i32(hv == hy) != 0 {
		goto gx
	}
	hz = cr
gy:
	eR = hz
T:
	pe = m.G1
	if pe == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	po = m.G1
	if po == 1 {
		bl = aa
		bm = co
		bn = bi
		bo = aI
		bp = ab
		bq = 2
		goto d
	}
	ad = hB
	goto fO
gp:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 8
	oW = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(hs)))
	oY = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	ht = oX
	hu = oY
	goto gq
gA:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = cr
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = cq
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 8
	hB = 0
	goto U
gr:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	hv = o5
	goto gs
gt:
	o7 = m.G0
	hw = o7 - 16
	m.G0 = hw
	o8 = *(*int32)(unsafe.Add(a, _consts[87]))
	cp = o8
	cq = hw
	goto gu
gv:
	if cp == 0 {
		goto gB
	}
	pa = *(*int32)(unsafe.Add(a, _consts[88]))
	if pa == 0 {
		eR = cp
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = hx
	cr = hx
	goto gw
gB:
	eR = 18707840
	goto T
gx:
	m.StepsLeft = b - 1
	pc = Fn8858(m, cr)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		goto gA
	}
	hz = pc
	goto gy
gz:
	m.G0 = cq + 16
	hB = eR
	goto U
fP:
	if ad == 0 {
		goto V
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(ad+72))))
	if pq != 0 {
		goto V
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(ad+73))))
	if pr == 0 {
		eT = co
		eU = ad
		eV = aI
		eW = ab
		cy = aa + 16
		goto N
	}
V:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	hC = 0
	aJ = hC
	cs = base.B2i32(ps&1 == hC)
	goto fQ
fR:
	if cs != 0 {
		aK = aJ
		cv = ad
		cw = cs
		cx = ab
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa+96)))
	if eS == 0 {
		aK = aJ
		cv = ad
		cw = eS
		cx = ab
		goto r
	}
	pu = *(*int32)(unsafe.Add(a, uint32(ad)))
	ct = pu
	bj = eS
	bk = at + 12
	goto fS
fT:
	m.StepsLeft = b - 1
	pw = Fn7457(m, bj, ct, bk)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		bl = aa
		bm = aJ
		bn = ct
		bo = bj
		bp = bk
		bq = 3
		goto d
	}
	cu = pw
	goto fU
fV:
	if cu == 0 {
		aK = aJ
		cv = cu
		cw = bj
		cx = bk
		goto r
	}
	pz = *(*int32)(unsafe.Add(a, uint32(at)+12))
	hD = pz
	goto fW
fX:
	hE = aK
	goto fY
fZ:
	hF = aa
	goto f0
f1:
	pC = *(*int32)(unsafe.Add(a, uint32(cy+16)))
	eX = pC
	goto f2
f3:
	m.StepsLeft = b - 1
	Fn7971(m, eX, 4757, I)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		bl = eX
		bm = eT
		bn = eU
		bo = eV
		bp = eW
		bq = 4
		goto d
	}
	goto O
f4:
	m.G0 = at + 16
	goto P
a5:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	pR = *(*int32)(unsafe.Add(a, uint32(d)))
	if pR&31 != 3 {
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d+56)))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cz = base.B2i32(pT&1 == 0)
	ae = pS
	goto a6
a7:
	if cz == 0 {
		goto gC
	}
	hG = cz
gD:
	aN = P
	e2 = hG
	e3 = T
	bt = d + 16
	goto v
gE:
	eZ = eY
	goto a8
gC:
	eY = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if eY != 0 {
		goto gE
	}
	hG = eY
	goto gD
a9:
	e0 = 0
	pW = m.G1
	if pW == 2 {
		goto gF
	}
	hI = e0
	hJ = e0
gG:
	p3 = m.G1
	if p3 == 2 {
		goto gH
	}
	hK = e0
gI:
	qa = m.G1
	if qa == 0 {
		goto gJ
	}
	cA = hI
	cB = hJ
gK:
	qd = m.G1
	if qd == 0 {
		goto gL
	}
	cC = cA
gM:
	qf = m.G1
	hN = 0
	if base.B2i32(qf == hN)|base.B2i32(hK == hN) != 0 {
		goto gN
	}
	hO = cC
gO:
	e1 = hO
W:
	qi = m.G1
	if qi == 0 {
		goto gP
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	qs = m.G1
	if qs == 1 {
		g = d
		h = e
		i = P
		j = J
		k = V
		l = eZ
		n = T
		o = K
		p = ae
		q = L
		r = N
		s = U
		t = y
		u = Q
		v = O
		w = 6
		goto a
	}
	af = hQ
	goto ba
gF:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 8
	p0 = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(hH)))
	p2 = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	hI = p1
	hJ = p2
	goto gG
gQ:
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = 0
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 4
	qo = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = cC
	*(*int32)(unsafe.Add(a, uint32(hP)+4)) = cB
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 8
	hQ = 0
	goto X
gH:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	hK = p9
	goto gI
gJ:
	qb = m.G0
	hL = qb - 16
	m.G0 = hL
	qc = *(*int32)(unsafe.Add(a, _consts[87]))
	cA = qc
	cB = hL
	goto gK
gL:
	if cA == 0 {
		goto gR
	}
	qe = *(*int32)(unsafe.Add(a, _consts[88]))
	if qe == 0 {
		e1 = cA
		goto W
	}
	hM = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = hM
	cC = hM
	goto gM
gR:
	e1 = 18707840
	goto W
gN:
	m.StepsLeft = b - 1
	qg = Fn8858(m, cC)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		goto gQ
	}
	hO = qg
	goto gO
gP:
	m.G0 = cB + 16
	hQ = e1
	goto X
bb:
	if af == 0 {
		goto Y
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(af+72))))
	if qu != 0 {
		goto Y
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(af+73))))
	if hR == 0 {
		aN = P
		e2 = af
		e3 = hR
		bt = d + 16
		goto v
	}
Y:
	hS = 0
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aL = hS
	cD = base.B2i32(qv&1 == hS)
	goto bc
bd:
	if cD != 0 {
		cH = P
		aM = aL
		cI = af
		cJ = cD
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+96)))
	qx = base.B2i32(cE == 0)
	if cE == 0 {
		cH = qx
		aM = aL
		cI = af
		cJ = cE
		goto g
	}
	qy = *(*int32)(unsafe.Add(a, uint32(af)))
	br = H + 12
	cF = qy
	bs = cE
	goto be
bf:
	m.StepsLeft = b - 1
	qA = Fn7457(m, bs, cF, br)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		g = d
		h = e
		i = br
		j = J
		k = aL
		l = cF
		n = bs
		o = K
		p = ae
		q = L
		r = N
		s = U
		t = y
		u = Q
		v = O
		w = 7
		goto a
	}
	cG = qA
	goto bg
bh:
	hT = base.B2i32(cG == 0)
	if cG == 0 {
		cH = br
		aM = aL
		cI = hT
		cJ = bs
		goto g
	}
	qD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hU = qD
	hV = hT
	goto bi
bj:
	hY = cI
	hZ = aM
	goto bm
bk:
	hX = aM
	goto bl
bn:
	qG = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bu = base.B2i32(ae == 6)
	cK = base.B2i32(qH&1 == 0)
	x = qG
	goto bo
bp:
	if cK == 0 {
		goto gS
	}
	h0 = cK
gT:
	av = aN
	e8 = h0
	bx = N
	aQ = d + 16
	goto w
gU:
	e5 = e4
	goto bq
gS:
	e4 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if e4 != 0 {
		goto gU
	}
	h0 = e4
	goto gT
br:
	e6 = 0
	qK = m.G1
	if qK == 2 {
		goto gV
	}
	h2 = e6
	h3 = e6
gW:
	qR = m.G1
	if qR == 2 {
		goto gX
	}
	h4 = e6
gY:
	qY = m.G1
	if qY == 0 {
		goto gZ
	}
	cL = h2
	cM = h3
g0:
	q1 = m.G1
	if q1 == 0 {
		goto g1
	}
	cN = cL
g2:
	q3 = m.G1
	h7 = 0
	if base.B2i32(q3 == h7)|base.B2i32(h4 == h7) != 0 {
		goto g3
	}
	h8 = cN
g4:
	e7 = h8
Z:
	q6 = m.G1
	if q6 == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	rg = m.G1
	if rg == 1 {
		g = d
		h = e
		i = aN
		j = J
		k = bt
		l = bu
		n = e5
		o = K
		p = ae
		q = L
		r = N
		s = x
		t = y
		u = Q
		v = O
		w = 8
		goto a
	}
	ag = ia
	goto bs
gV:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 8
	qO = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(h1)))
	qQ = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	h2 = qP
	h3 = qQ
	goto gW
g6:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = 0
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 4
	rc = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = cN
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = cM
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 8
	ia = 0
	goto aa
gX:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	h4 = qX
	goto gY
gZ:
	qZ = m.G0
	h5 = qZ - 16
	m.G0 = h5
	q0 = *(*int32)(unsafe.Add(a, _consts[87]))
	cL = q0
	cM = h5
	goto g0
g1:
	if cL == 0 {
		goto g7
	}
	q2 = *(*int32)(unsafe.Add(a, _consts[88]))
	if q2 == 0 {
		e7 = cL
		goto Z
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = h6
	cN = h6
	goto g2
g7:
	e7 = 18707840
	goto Z
g3:
	m.StepsLeft = b - 1
	q4 = Fn8858(m, cN)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		goto g6
	}
	h8 = q4
	goto g4
g5:
	m.G0 = cM + 16
	ia = e7
	goto aa
bt:
	if ag == 0 {
		goto ab
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(ag+72))))
	if ri != 0 {
		goto ab
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(ag+73))))
	if rj == 0 {
		av = aN
		e8 = ag
		bx = N
		aQ = d + 16
		goto w
	}
ab:
	ib = 0
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cO = base.B2i32(rk&1 == ib)
	aO = ib
	goto bu
bv:
	if cO != 0 {
		cS = cO
		aP = aO
		cT = ag
		cU = N
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d+96)))
	rm = base.B2i32(cP == 0)
	if cP == 0 {
		cS = rm
		aP = aO
		cT = ag
		cU = cP
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = H + 12
	cQ = rn
	bw = cP
	goto bw
bx:
	m.StepsLeft = b - 1
	rp = Fn7457(m, bw, cQ, bv)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		g = d
		h = e
		i = bv
		j = J
		k = aO
		l = bu
		n = cQ
		o = K
		p = ae
		q = L
		r = bw
		s = x
		t = y
		u = Q
		v = O
		w = 9
		goto a
	}
	cR = rp
	goto by
bz:
	ic = base.B2i32(cR == 0)
	if cR == 0 {
		cS = bv
		aP = aO
		cT = ic
		cU = bw
		goto h
	}
	rs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	id = rs
	ie = ic
	goto bA
bB:
	ii = cT
	ij = aP
	goto bE
bC:
	ih = aP
	goto bD
bF:
	if bu != 0 {
		goto g8
	}
	ik = ae
g9:
	rv = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	cV = base.B2i32(rw&1 == 0)
	z = ik
	B = rv
	goto bG
g8:
	ik = 0
	goto g9
bH:
	if cV == 0 {
		goto ha
	}
	il = cV
hb:
	fd = av
	fe = aQ
	ff = il
	c6 = x + 16
	goto x
hc:
	fa = e9
	goto bI
ha:
	e9 = *(*int32)(unsafe.Add(a, uint32(x+96)))
	if e9 != 0 {
		goto hc
	}
	il = e9
	goto hb
bJ:
	fb = 0
	rz = m.G1
	if rz == 2 {
		goto hd
	}
	in = fb
	io = fb
he:
	rG = m.G1
	if rG == 2 {
		goto hf
	}
	ip = fb
hg:
	rN = m.G1
	if rN == 0 {
		goto hh
	}
	cW = in
	cX = io
hi:
	rQ = m.G1
	if rQ == 0 {
		goto hj
	}
	cY = cW
hk:
	rS = m.G1
	is = 0
	if base.B2i32(rS == is)|base.B2i32(ip == is) != 0 {
		goto hl
	}
	it = cY
hm:
	fc = it
ac:
	rV = m.G1
	if rV == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	r5 = m.G1
	if r5 == 1 {
		g = d
		h = e
		i = av
		j = J
		k = aQ
		l = fa
		n = z
		o = K
		p = ae
		q = L
		r = bx
		s = x
		t = y
		u = B
		v = O
		w = 10
		goto a
	}
	ah = iv
	goto bK
hd:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 8
	rD = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(im)))
	rF = *(*int32)(unsafe.Add(a, uint32(im)+4))
	in = rE
	io = rF
	goto he
ho:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = 0
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = cY
	*(*int32)(unsafe.Add(a, uint32(iu)+4)) = cX
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 8
	iv = 0
	goto ad
hf:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	ip = rM
	goto hg
hh:
	rO = m.G0
	iq = rO - 16
	m.G0 = iq
	rP = *(*int32)(unsafe.Add(a, _consts[87]))
	cW = rP
	cX = iq
	goto hi
hj:
	if cW == 0 {
		goto hp
	}
	rR = *(*int32)(unsafe.Add(a, _consts[88]))
	if rR == 0 {
		fc = cW
		goto ac
	}
	ir = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = ir
	cY = ir
	goto hk
hp:
	fc = 18707840
	goto ac
hl:
	m.StepsLeft = b - 1
	rT = Fn8858(m, cY)
	a = m.M
	b = m.StepsLeft
	rU = m.G1
	if rU == 1 {
		goto ho
	}
	it = rT
	goto hm
hn:
	m.G0 = cX + 16
	iv = fc
	goto ad
bL:
	if ah == 0 {
		goto ae
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+72))))
	if r7 != 0 {
		goto ae
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ah+73))))
	if iw == 0 {
		fd = av
		fe = ah
		ff = iw
		c6 = x + 16
		goto x
	}
ae:
	ix = 0
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	cZ = base.B2i32(r8&1 == ix)
	aR = ix
	goto bM
bN:
	if cZ != 0 {
		c3 = av
		c4 = ah
		c5 = cZ
		aS = aR
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x+96)))
	sa = base.B2i32(c0 == 0)
	if c0 == 0 {
		c3 = sa
		c4 = ah
		c5 = c0
		aS = aR
		goto i
	}
	sb = *(*int32)(unsafe.Add(a, uint32(ah)))
	by = H + 12
	bz = sb
	c1 = c0
	goto bO
bP:
	m.StepsLeft = b - 1
	sd = Fn7457(m, c1, bz, by)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		g = d
		h = e
		i = by
		j = J
		k = bz
		l = c1
		n = z
		o = K
		p = aR
		q = L
		r = bx
		s = x
		t = y
		u = B
		v = O
		w = 11
		goto a
	}
	c2 = sd
	goto bQ
bR:
	iy = base.B2i32(c2 == 0)
	if c2 == 0 {
		c3 = by
		c4 = bz
		c5 = iy
		aS = aR
		goto i
	}
	sg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	iz = iy
	iA = sg
	goto bS
bT:
	iD = c5
	iE = aS
	goto bW
bU:
	iC = aS
	goto bV
bX:
	if z == 0 {
		goto c
	}
	iF = c6 + 16
	iG = z + 12
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if sj&4 != 0 {
		goto hq
	}
	iH = iG
hr:
	sl = *(*int32)(unsafe.Add(a, uint32(iF)))
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = iI
	sm = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if sm == iI {
		goto f
	}
	iJ = 0
	iK = iF
	iL = iJ
	iM = iH
	iN = iJ
	C = sl
	goto bY
hq:
	sk = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = sk
	goto hr
b0:
	iQ = *(*int32)(unsafe.Add(a, uint32(D)))
	c7 = base.B2i32(iQ == 0)
	c = iQ
	goto b1
b2:
	if c7 != 0 {
		a9 = c7
		ba = aT
		ep = c
		bb = bA
		bc = aw
		bd = A
		goto n
	}
	bB = 0
	sp = m.G0
	fg = sp - 16
	m.G0 = fg
	if c == bB {
		ax = bB
		goto e
	}
	if c&3 != 0 {
		ax = bB
		goto e
	}
	iR = *(*int32)(unsafe.Add(a, _consts[89]))
	if iR == 0 {
		goto hs
	}
	c8 = iR
ht:
	if c8 != 0 {
		goto hu
	}
hv:
	fi = c8
af:
	m.StepsLeft = b - 1
	ss = Fn4441(m, fi)
	a = m.M
	b = m.StepsLeft
	c9 = ss
hw:
	da = 0
	su = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if su == da {
		goto ag
	}
	sv = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv+36)))
	if sw == c9 {
		goto ag
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(c9+16))))
	if sx&128 == 0 {
		ax = da
		goto e
	}
ag:
	sy = *(*int32)(unsafe.Add(a, uint32(c9+1340)))
	if sy == 0 {
		ax = da
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(db+28))))
	if sz&1 == 0 {
		ax = da
		goto e
	}
	zv = *(*int64)(unsafe.Add(a, uint32(db+8)))
	sA = *(*int32)(unsafe.Add(a, uint32(db+4)))
	iT = base.I32_wrap_i64(int64(uint64(zv*base.I64_extend_i32_u(c-sA)) >> 48))
	sB = *(*int32)(unsafe.Add(a, uint32(db+int32(uint32(iT)>>3)&8188+316)))
	ax = int32(uint32(sB^-1)>>(uint(iT)%32)) & 1
e:
	m.G0 = fg + 16
	if ax != 0 {
		a9 = ax
		ba = aT
		ep = c
		bb = bA
		bc = aw
		bd = A
		goto n
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fj = base.B2i32(sC&1 == 0)
	goto b3
hx:
	st = *(*int32)(unsafe.Add(a, uint32(c8+328)))
	c9 = st
	goto hw
hs:
	fh = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = fh
	if fh == 0 {
		fi = bB
		goto af
	}
	iS = *(*int32)(unsafe.Add(a, uint32(fh+28)))
	if iS == 0 {
		fi = bB
		goto af
	}
	sq = *(*int32)(unsafe.Add(a, uint32(iS+12)))
	c8 = sq
	goto ht
hu:
	sr = *(*int32)(unsafe.Add(a, _consts[91]))
	if sr == 0 {
		goto hx
	}
	goto hv
b4:
	if fj == 0 {
		goto hy
	}
	iV = bA
hz:
	ay = aT
	aX = iV
	an = aw
	dm = c + 16
	goto y
hA:
	fl = iU
	aU = fk
	goto b5
hy:
	fk = c + 96
	iU = *(*int32)(unsafe.Add(a, uint32(fk)))
	if iU != 0 {
		goto hA
	}
	iV = fk
	goto hz
b6:
	fm = 0
	sF = m.G1
	if sF == 2 {
		goto hB
	}
	iX = fm
	iY = fm
hC:
	sM = m.G1
	if sM == 2 {
		goto hD
	}
	iZ = fm
hE:
	sT = m.G1
	if sT == 0 {
		goto hF
	}
	dc = iX
	dd = iY
hG:
	sW = m.G1
	if sW == 0 {
		goto hH
	}
	de = dc
hI:
	sY = m.G1
	i2 = 0
	if base.B2i32(sY == i2)|base.B2i32(iZ == i2) != 0 {
		goto hJ
	}
	i3 = de
hK:
	fn = i3
ah:
	s1 = m.G1
	if s1 == 0 {
		goto hL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	tb = m.G1
	if tb == 1 {
		g = d
		h = e
		i = fl
		j = aT
		k = c
		l = E
		n = z
		o = aU
		p = D
		q = aw
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 12
		goto a
	}
	ai = i5
	goto b7
hB:
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI - 8
	sJ = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = *(*int32)(unsafe.Add(a, uint32(iW)))
	sL = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	iX = sK
	iY = sL
	goto hC
hM:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = 0
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = de
	*(*int32)(unsafe.Add(a, uint32(i4)+4)) = dd
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 8
	i5 = 0
	goto ai
hD:
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP - 4
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	iZ = sS
	goto hE
hF:
	sU = m.G0
	i0 = sU - 16
	m.G0 = i0
	sV = *(*int32)(unsafe.Add(a, _consts[87]))
	dc = sV
	dd = i0
	goto hG
hH:
	if dc == 0 {
		goto hN
	}
	sX = *(*int32)(unsafe.Add(a, _consts[88]))
	if sX == 0 {
		fn = dc
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = i1
	de = i1
	goto hI
hN:
	fn = 18707840
	goto ah
hJ:
	m.StepsLeft = b - 1
	sZ = Fn8858(m, de)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		goto hM
	}
	i3 = sZ
	goto hK
hL:
	m.G0 = dd + 16
	i5 = fn
	goto ai
b8:
	if ai == 0 {
		goto aj
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(ai+72))))
	if td != 0 {
		goto aj
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(ai+73))))
	if te == 0 {
		ay = ai
		aX = aU
		an = aw
		dm = c + 16
		goto y
	}
aj:
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i6 = 0
	aV = i6
	df = base.B2i32(tf&1 == i6)
	goto b9
ca:
	if df != 0 {
		aW = aV
		dj = ai
		dk = aU
		dl = df
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aU)))
	th = base.B2i32(dg == 0)
	if dg == 0 {
		aW = aV
		dj = ai
		dk = dg
		dl = th
		goto j
	}
	ti = *(*int32)(unsafe.Add(a, uint32(ai)))
	dh = ti
	bC = dg
	bD = H + 12
	goto cb
cc:
	m.StepsLeft = b - 1
	tk = Fn7457(m, bC, dh, bD)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		g = d
		h = e
		i = aV
		j = dh
		k = c
		l = E
		n = z
		o = bC
		p = D
		q = bD
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 13
		goto a
	}
	di = tk
	goto cd
ce:
	i7 = base.B2i32(di == 0)
	if di == 0 {
		aW = aV
		dj = i7
		dk = bC
		dl = bD
		goto j
	}
	tn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i8 = tn
	i9 = i7
	goto cf
cg:
	jc = dj
	jd = aW
	goto cj
ch:
	jb = aW
	goto ci
ck:
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(dm+78))))
	je = tq & 4
	if je != 0 {
		a9 = je
		ba = ay
		ep = c
		bb = aX
		bc = an
		bd = A
		goto n
	}
	dn = base.B2i32(y == 0)
	goto cl
cm:
	if dn != 0 {
		ek = dn
		el = ay
		em = aX
		en = an
		eo = A
		goto H
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fo = base.B2i32(ts&1 == 0)
	goto cn
co:
	if fo == 0 {
		goto hO
	}
	jg = aX
hP:
	a1 = ay
	bG = jg
	az = an
	dy = c + 16
	goto z
hQ:
	fq = jf
	aY = fp
	goto cp
hO:
	fp = c + 96
	jf = *(*int32)(unsafe.Add(a, uint32(fp)))
	if jf != 0 {
		goto hQ
	}
	jg = fp
	goto hP
cq:
	fr = 0
	tv = m.G1
	if tv == 2 {
		goto hR
	}
	ji = fr
	jj = fr
hS:
	tC = m.G1
	if tC == 2 {
		goto hT
	}
	jk = fr
hU:
	tJ = m.G1
	if tJ == 0 {
		goto hV
	}
	do = ji
	dp = jj
hW:
	tM = m.G1
	if tM == 0 {
		goto hX
	}
	dq = do
hY:
	tO = m.G1
	jn = 0
	if base.B2i32(tO == jn)|base.B2i32(jk == jn) != 0 {
		goto hZ
	}
	jo = dq
h0:
	fs = jo
ak:
	tR = m.G1
	if tR == 0 {
		goto h1
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	t1 = m.G1
	if t1 == 1 {
		g = d
		h = e
		i = fq
		j = ay
		k = c
		l = E
		n = z
		o = aY
		p = D
		q = an
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 14
		goto a
	}
	aj = jq
	goto cr
hR:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 8
	tz = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = *(*int32)(unsafe.Add(a, uint32(jh)))
	tB = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	ji = tA
	jj = tB
	goto hS
h2:
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = 0
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 4
	tX = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dq
	*(*int32)(unsafe.Add(a, uint32(jp)+4)) = dp
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 8
	jq = 0
	goto al
hT:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	jk = tI
	goto hU
hV:
	tK = m.G0
	jl = tK - 16
	m.G0 = jl
	tL = *(*int32)(unsafe.Add(a, _consts[87]))
	do = tL
	dp = jl
	goto hW
hX:
	if do == 0 {
		goto h3
	}
	tN = *(*int32)(unsafe.Add(a, _consts[88]))
	if tN == 0 {
		fs = do
		goto ak
	}
	jm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = jm
	dq = jm
	goto hY
h3:
	fs = 18707840
	goto ak
hZ:
	m.StepsLeft = b - 1
	tP = Fn8858(m, dq)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		goto h2
	}
	jo = tP
	goto h0
h1:
	m.G0 = dp + 16
	jq = fs
	goto al
cs:
	if aj == 0 {
		goto am
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+72))))
	if t3 != 0 {
		goto am
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+73))))
	if t4 == 0 {
		a1 = aj
		bG = aY
		az = an
		dy = c + 16
		goto z
	}
am:
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	jr = 0
	aZ = jr
	dr = base.B2i32(t5&1 == jr)
	goto ct
cu:
	if dr != 0 {
		a0 = aZ
		dv = aj
		dw = aY
		dx = dr
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aY)))
	t7 = base.B2i32(ds == 0)
	if ds == 0 {
		a0 = aZ
		dv = aj
		dw = ds
		dx = t7
		goto k
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	dt = t8
	bE = ds
	bF = H + 12
	goto cv
cw:
	m.StepsLeft = b - 1
	ua = Fn7457(m, bE, dt, bF)
	a = m.M
	b = m.StepsLeft
	ub = m.G1
	if ub == 1 {
		g = d
		h = e
		i = aZ
		j = dt
		k = c
		l = E
		n = z
		o = bE
		p = D
		q = bF
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 15
		goto a
	}
	du = ua
	goto cx
cy:
	js = base.B2i32(du == 0)
	if du == 0 {
		a0 = aZ
		dv = js
		dw = bE
		dx = bF
		goto k
	}
	ud = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jt = ud
	ju = js
	goto cz
cA:
	jx = dv
	jy = a0
	goto cD
cB:
	jw = a0
	goto cC
cE:
	jz = *(*int32)(unsafe.Add(a, uint32(dy+16)))
	ug = base.B2i32(C != jz)
	if C != jz {
		ek = ug
		el = a1
		em = bG
		en = az
		eo = A
		goto H
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ft = base.B2i32(uh&1 == 0)
	goto cF
cG:
	if ft == 0 {
		goto h4
	}
	jB = bG
h5:
	a5 = a1
	aA = jB
	al = az
	dJ = c + 16
	goto A
h6:
	fv = jA
	a2 = fu
	goto cH
h4:
	fu = c + 96
	jA = *(*int32)(unsafe.Add(a, uint32(fu)))
	if jA != 0 {
		goto h6
	}
	jB = fu
	goto h5
cI:
	fw = 0
	uk = m.G1
	if uk == 2 {
		goto h7
	}
	jD = fw
	jE = fw
h8:
	ur = m.G1
	if ur == 2 {
		goto h9
	}
	jF = fw
ia:
	uy = m.G1
	if uy == 0 {
		goto ib
	}
	dz = jD
	dA = jE
ic:
	uB = m.G1
	if uB == 0 {
		goto id
	}
	dB = dz
ie:
	uD = m.G1
	jI = 0
	if base.B2i32(uD == jI)|base.B2i32(jF == jI) != 0 {
		goto ig
	}
	jJ = dB
ih:
	fx = jJ
an:
	uG = m.G1
	if uG == 0 {
		goto ii
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	uQ = m.G1
	if uQ == 1 {
		g = d
		h = e
		i = fv
		j = a1
		k = c
		l = E
		n = z
		o = a2
		p = D
		q = az
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 16
		goto a
	}
	ak = jL
	goto cJ
h7:
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un - 8
	uo = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(uo)))
	up = *(*int32)(unsafe.Add(a, uint32(jC)))
	uq = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	jD = up
	jE = uq
	goto h8
ij:
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = 0
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 4
	uM = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = dB
	*(*int32)(unsafe.Add(a, uint32(jK)+4)) = dA
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 8
	jL = 0
	goto ao
h9:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 4
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	jF = ux
	goto ia
ib:
	uz = m.G0
	jG = uz - 16
	m.G0 = jG
	uA = *(*int32)(unsafe.Add(a, _consts[87]))
	dz = uA
	dA = jG
	goto ic
id:
	if dz == 0 {
		goto ik
	}
	uC = *(*int32)(unsafe.Add(a, _consts[88]))
	if uC == 0 {
		fx = dz
		goto an
	}
	jH = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = jH
	dB = jH
	goto ie
ik:
	fx = 18707840
	goto an
ig:
	m.StepsLeft = b - 1
	uE = Fn8858(m, dB)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		goto ij
	}
	jJ = uE
	goto ih
ii:
	m.G0 = dA + 16
	jL = fx
	goto ao
cK:
	if ak == 0 {
		goto ap
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(ak+72))))
	if uS != 0 {
		goto ap
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+73))))
	if uT == 0 {
		a5 = ak
		aA = a2
		al = az
		dJ = c + 16
		goto A
	}
ap:
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	jM = 0
	a3 = jM
	dC = base.B2i32(uU&1 == jM)
	goto cL
cM:
	if dC != 0 {
		a4 = a3
		dG = ak
		dH = a2
		dI = dC
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a2)))
	uW = base.B2i32(dD == 0)
	if dD == 0 {
		a4 = a3
		dG = ak
		dH = dD
		dI = uW
		goto l
	}
	uX = *(*int32)(unsafe.Add(a, uint32(ak)))
	dE = uX
	bH = dD
	bI = H + 12
	goto cN
cO:
	m.StepsLeft = b - 1
	uZ = Fn7457(m, bH, dE, bI)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		g = d
		h = e
		i = a3
		j = dE
		k = c
		l = E
		n = z
		o = bH
		p = D
		q = bI
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 17
		goto a
	}
	dF = uZ
	goto cP
cQ:
	jN = base.B2i32(dF == 0)
	if dF == 0 {
		a4 = a3
		dG = jN
		dH = bH
		dI = bI
		goto l
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jO = u2
	jP = jN
	goto cR
cS:
	jS = dG
	jT = a4
	goto cV
cT:
	jR = a4
	goto cU
cW:
	u5 = *(*int32)(unsafe.Add(a, uint32(dJ+16)))
	dK = u5
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn7971(m, dK, 1818, c)
	a = m.M
	b = m.StepsLeft
	u7 = m.G1
	if u7 == 1 {
		g = d
		h = e
		i = dK
		j = a5
		k = c
		l = E
		n = z
		o = aA
		p = D
		q = al
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 18
		goto a
	}
	goto cZ
c0:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dL = base.B2i32(u9&64 == 0)
	goto c1
c2:
	fy = 0
	vc = m.G1
	if vc == 2 {
		goto il
	}
	jV = fy
	jW = fy
im:
	vj = m.G1
	if vj == 2 {
		goto in
	}
	jX = fy
io:
	vq = m.G1
	if vq == 0 {
		goto ip
	}
	dM = jV
	dN = jW
iq:
	vt = m.G1
	if vt == 0 {
		goto ir
	}
	dO = dM
is:
	vv = m.G1
	j0 = 0
	if base.B2i32(vv == j0)|base.B2i32(jX == j0) != 0 {
		goto it
	}
	j1 = dO
iu:
	fz = j1
aq:
	vy = m.G1
	if vy == 0 {
		goto iv
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	vI = m.G1
	if vI == 1 {
		g = d
		h = e
		i = dL
		j = a5
		k = c
		l = E
		n = z
		o = aA
		p = D
		q = al
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 19
		goto a
	}
	ao = j3
	goto c3
il:
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf - 8
	vg = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(vg)))
	vh = *(*int32)(unsafe.Add(a, uint32(jU)))
	vi = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	jV = vh
	jW = vi
	goto im
iw:
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = 0
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 4
	vE = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = dO
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = dN
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 8
	j3 = 0
	goto ar
in:
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm - 4
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	jX = vp
	goto io
ip:
	vr = m.G0
	jY = vr - 16
	m.G0 = jY
	vs = *(*int32)(unsafe.Add(a, _consts[87]))
	dM = vs
	dN = jY
	goto iq
ir:
	if dM == 0 {
		goto ix
	}
	vu = *(*int32)(unsafe.Add(a, _consts[88]))
	if vu == 0 {
		fz = dM
		goto aq
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = jZ
	dO = jZ
	goto is
ix:
	fz = 18707840
	goto aq
it:
	m.StepsLeft = b - 1
	vw = Fn8858(m, dO)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		goto iw
	}
	j1 = vw
	goto iu
iv:
	m.G0 = dN + 16
	j3 = fz
	goto ar
c4:
	vK = base.B2i32(ao == 0)
	if ao == 0 {
		fB = vK
		goto s
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+72))))
	if j4 != 0 {
		fB = j4
		goto s
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ao+73))))
	if fA != 0 {
		fB = fA
		goto s
	}
	bJ = fA
	dP = c + 16
	goto B
s:
	fC = fB
	goto c5
c6:
	m.StepsLeft = b - 1
	vM = Fn3385(m, c, ao)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		g = d
		h = e
		i = ao
		j = fC
		k = c
		l = E
		n = z
		o = aA
		p = D
		q = al
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 20
		goto a
	}
	j5 = vM
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(dP+16))) = B
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fD = base.B2i32(vP&1 == 0)
	goto c9
da:
	if fD == 0 {
		goto iy
	}
	j7 = aA
iz:
	bM = bJ
	bN = j7
	X = al
	d0 = c + 16
	goto C
iA:
	fF = j6
	a6 = fE
	goto db
iy:
	fE = c + 96
	j6 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if j6 != 0 {
		goto iA
	}
	j7 = fE
	goto iz
dc:
	fG = 0
	vS = m.G1
	if vS == 2 {
		goto iB
	}
	j9 = fG
	ka = fG
iC:
	vZ = m.G1
	if vZ == 2 {
		goto iD
	}
	kb = fG
iE:
	v6 = m.G1
	if v6 == 0 {
		goto iF
	}
	dQ = j9
	dR = ka
iG:
	v9 = m.G1
	if v9 == 0 {
		goto iH
	}
	dS = dQ
iI:
	wb = m.G1
	ke = 0
	if base.B2i32(wb == ke)|base.B2i32(kb == ke) != 0 {
		goto iJ
	}
	kf = dS
iK:
	fH = kf
as:
	we = m.G1
	if we == 0 {
		goto iL
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	wo = m.G1
	if wo == 1 {
		g = d
		h = e
		i = fF
		j = bJ
		k = c
		l = E
		n = z
		o = a6
		p = D
		q = al
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 21
		goto a
	}
	am = kh
	goto dd
iB:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 8
	vW = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(vW)))
	vX = *(*int32)(unsafe.Add(a, uint32(j8)))
	vY = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	j9 = vX
	ka = vY
	goto iC
iM:
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = 0
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj + 4
	wk = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = dS
	*(*int32)(unsafe.Add(a, uint32(kg)+4)) = dR
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn + 8
	kh = 0
	goto at
iD:
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 - 4
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	kb = v5
	goto iE
iF:
	v7 = m.G0
	kc = v7 - 16
	m.G0 = kc
	v8 = *(*int32)(unsafe.Add(a, _consts[87]))
	dQ = v8
	dR = kc
	goto iG
iH:
	if dQ == 0 {
		goto iN
	}
	wa = *(*int32)(unsafe.Add(a, _consts[88]))
	if wa == 0 {
		fH = dQ
		goto as
	}
	kd = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = kd
	dS = kd
	goto iI
iN:
	fH = 18707840
	goto as
iJ:
	m.StepsLeft = b - 1
	wc = Fn8858(m, dS)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		goto iM
	}
	kf = wc
	goto iK
iL:
	m.G0 = dR + 16
	kh = fH
	goto at
de:
	if am == 0 {
		goto au
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(am+72))))
	if wq != 0 {
		goto au
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if wr == 0 {
		bM = am
		bN = a6
		X = al
		d0 = c + 16
		goto C
	}
au:
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ki = 0
	a7 = ki
	dT = base.B2i32(ws&1 == ki)
	goto df
dg:
	if dT != 0 {
		a8 = a7
		dX = am
		dY = a6
		dZ = dT
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(a6)))
	wu = base.B2i32(dU == 0)
	if dU == 0 {
		a8 = a7
		dX = am
		dY = dU
		dZ = wu
		goto m
	}
	wv = *(*int32)(unsafe.Add(a, uint32(am)))
	dV = wv
	bK = dU
	bL = H + 12
	goto dh
di:
	m.StepsLeft = b - 1
	wx = Fn7457(m, bK, dV, bL)
	a = m.M
	b = m.StepsLeft
	wy = m.G1
	if wy == 1 {
		g = d
		h = e
		i = a7
		j = dV
		k = c
		l = E
		n = z
		o = bK
		p = D
		q = bL
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 22
		goto a
	}
	dW = wx
	goto dj
dk:
	kj = base.B2i32(dW == 0)
	if dW == 0 {
		a8 = a7
		dX = kj
		dY = bK
		dZ = bL
		goto m
	}
	wA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	kk = wA
	kl = kj
	goto dl
dm:
	ko = dX
	kp = a8
	goto dp
dn:
	kn = a8
	goto do
dq:
	wD = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	d1 = wD
	goto dr
ds:
	m.StepsLeft = b - 1
	wF = Fn3421(m, x, d1)
	a = m.M
	b = m.StepsLeft
	wG = m.G1
	if wG == 1 {
		g = d
		h = e
		i = d1
		j = bM
		k = c
		l = E
		n = z
		o = bN
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 23
		goto a
	}
	d2 = wF
	goto dt
du:
	m.StepsLeft = b - 1
	wI = Fn3396(m, c, d2, 0)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		g = d
		h = e
		i = d2
		j = bM
		k = c
		l = E
		n = z
		o = bN
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 24
		goto a
	}
	F = wI
	goto dv
dw:
	kq = 68
	fI = *(*int32)(unsafe.Add(a, uint32(c+kq)))
	*(*int32)(unsafe.Add(a, uint32(F+kq))) = fI
	bO = fI
	d3 = base.B2i32(fI == 0)
	goto dx
dy:
	if d3 != 0 {
		bP = d3
		goto D
	}
	fJ = bO & 3
	if fJ != 0 {
		bP = fJ
		goto D
	}
	fK = fJ
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn4460(m, F, bO)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		g = d
		h = e
		i = F
		j = bO
		k = c
		l = E
		n = z
		o = fK
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 25
		goto a
	}
	goto dB
dC:
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	d4 = base.B2i32(wP&64 == 0)
	goto dD
dE:
	fL = 0
	wS = m.G1
	if wS == 2 {
		goto iO
	}
	ks = fL
	kt = fL
iP:
	wZ = m.G1
	if wZ == 2 {
		goto iQ
	}
	ku = fL
iR:
	w6 = m.G1
	if w6 == 0 {
		goto iS
	}
	d5 = ks
	d6 = kt
iT:
	w9 = m.G1
	if w9 == 0 {
		goto iU
	}
	d7 = d5
iV:
	xb = m.G1
	kx = 0
	if base.B2i32(xb == kx)|base.B2i32(ku == kx) != 0 {
		goto iW
	}
	ky = d7
iX:
	fM = ky
av:
	xe = m.G1
	if xe == 0 {
		goto iY
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	xo = m.G1
	if xo == 1 {
		g = d
		h = e
		i = F
		j = d4
		k = c
		l = E
		n = z
		o = bP
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 26
		goto a
	}
	ap = kA
	goto dF
iO:
	wT = m.G2
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wV - 8
	wW = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(wW)))
	wX = *(*int32)(unsafe.Add(a, uint32(kr)))
	wY = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	ks = wX
	kt = wY
	goto iP
iZ:
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = 0
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 4
	xk = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = d7
	*(*int32)(unsafe.Add(a, uint32(kz)+4)) = d6
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 8
	kA = 0
	goto aw
iQ:
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 - 4
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	ku = w5
	goto iR
iS:
	w7 = m.G0
	kv = w7 - 16
	m.G0 = kv
	w8 = *(*int32)(unsafe.Add(a, _consts[87]))
	d5 = w8
	d6 = kv
	goto iT
iU:
	if d5 == 0 {
		goto i0
	}
	xa = *(*int32)(unsafe.Add(a, _consts[88]))
	if xa == 0 {
		fM = d5
		goto av
	}
	kw = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = kw
	d7 = kw
	goto iV
i0:
	fM = 18707840
	goto av
iW:
	m.StepsLeft = b - 1
	xc = Fn8858(m, d7)
	a = m.M
	b = m.StepsLeft
	xd = m.G1
	if xd == 1 {
		goto iZ
	}
	ky = xc
	goto iX
iY:
	m.G0 = d6 + 16
	kA = fM
	goto aw
dG:
	xq = base.B2i32(ap == 0)
	if ap == 0 {
		fO = xq
		goto t
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(ap+72))))
	if kB != 0 {
		fO = kB
		goto t
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ap+73))))
	if fN != 0 {
		fO = fN
		goto t
	}
	aB = fN
	d8 = c + 16
	goto E
t:
	fP = fO
	goto dH
dI:
	m.StepsLeft = b - 1
	xs = Fn3385(m, c, ap)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		g = d
		h = e
		i = F
		j = ap
		k = c
		l = E
		n = z
		o = fP
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 27
		goto a
	}
	kC = xs
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(d8+44))) = F
	d9 = base.B2i32(F == 0)
	goto dL
dM:
	if d9 != 0 {
		fS = d9
		goto F
	}
	fQ = F & 3
	if fQ != 0 {
		fS = fQ
		goto F
	}
	fR = fQ
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn4460(m, c, F)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		g = d
		h = e
		i = F
		j = fR
		k = c
		l = E
		n = z
		o = aB
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 28
		goto a
	}
	goto dP
dQ:
	ea = fS
	goto dR
dS:
	if ea != 0 {
		kS = ea
		kT = aB
		goto d2
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	eb = base.B2i32(xA&64 == 0)
	goto dT
dU:
	fT = 0
	xD = m.G1
	if xD == 2 {
		goto i1
	}
	kE = fT
	kF = fT
i2:
	xK = m.G1
	if xK == 2 {
		goto i3
	}
	kG = fT
i4:
	xR = m.G1
	if xR == 0 {
		goto i5
	}
	ec = kE
	ed = kF
i6:
	xU = m.G1
	if xU == 0 {
		goto i7
	}
	ee = ec
i8:
	xW = m.G1
	kJ = 0
	if base.B2i32(xW == kJ)|base.B2i32(kG == kJ) != 0 {
		goto i9
	}
	kK = ee
ja:
	fU = kK
ax:
	xZ = m.G1
	if xZ == 0 {
		goto jb
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	x9 = m.G1
	if x9 == 1 {
		g = d
		h = e
		i = F
		j = eb
		k = c
		l = E
		n = z
		o = aB
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 29
		goto a
	}
	aq = kM
	goto dV
i1:
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG - 8
	xH = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(xH)))
	xI = *(*int32)(unsafe.Add(a, uint32(kD)))
	xJ = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	kE = xI
	kF = xJ
	goto i2
jc:
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = 0
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 + 4
	x5 = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = ee
	*(*int32)(unsafe.Add(a, uint32(kL)+4)) = ed
	x6 = m.G2
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x6))) = x8 + 8
	kM = 0
	goto ay
i3:
	xL = m.G2
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = xN - 4
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	kG = xQ
	goto i4
i5:
	xS = m.G0
	kH = xS - 16
	m.G0 = kH
	xT = *(*int32)(unsafe.Add(a, _consts[87]))
	ec = xT
	ed = kH
	goto i6
i7:
	if ec == 0 {
		goto jd
	}
	xV = *(*int32)(unsafe.Add(a, _consts[88]))
	if xV == 0 {
		fU = ec
		goto ax
	}
	kI = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = kI
	ee = kI
	goto i8
jd:
	fU = 18707840
	goto ax
i9:
	m.StepsLeft = b - 1
	xX = Fn8858(m, ee)
	a = m.M
	b = m.StepsLeft
	xY = m.G1
	if xY == 1 {
		goto jc
	}
	kK = xX
	goto ja
jb:
	m.G0 = ed + 16
	kM = fU
	goto ay
dW:
	yb = base.B2i32(aq == 0)
	if aq == 0 {
		fW = yb
		goto u
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(aq+72))))
	if kN != 0 {
		fW = kN
		goto u
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aq+73))))
	if fV != 0 {
		fW = fV
		goto u
	}
	fY = fV
	ef = F + 16
	goto G
u:
	fX = fW
	goto dX
dY:
	m.StepsLeft = b - 1
	yd = Fn3385(m, F, aq)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		g = d
		h = e
		i = F
		j = aq
		k = c
		l = E
		n = z
		o = fX
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 30
		goto a
	}
	kO = yd
	goto dZ
d0:
	fZ = ef + 78
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	kP = yg | 4
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(kP)
	kQ = fZ
	kR = kP
	goto d1
d3:
	f0 = F + 94
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	kU = yi | 8
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(kU)
	eg = f0
	eh = kU
	goto d4
d5:
	kV = yj
	goto d6
d7:
	yk = m.G1
	if base.B2i32(yk == 0)|base.B2i32(f == 31) != 0 {
		goto je
	}
	f1 = A
jf:
	yO = m.G1
	if yO == 0 {
		goto jg
	}
jh:
	ej = f1
	goto d8
je:
	yl = m.G1
	if yl == 2 {
		goto ji
	}
	ei = 1
jj:
	ys = m.G1
	yt = m.G1
	if yt == 2 {
		goto jk
	}
	kW = 0
jl:
	if base.B2i32(ys == 0)|base.B2i32(kW == 0) != 0 {
		goto jm
	}
	kY = ei
jn:
	yC = m.G1
	if yC == 0 {
		goto jo
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	yN = m.G1
	if yN == 1 {
		g = d
		h = e
		i = F
		j = eg
		k = c
		l = E
		n = z
		o = eh
		p = D
		q = X
		r = A
		s = x
		t = y
		u = B
		v = C
		w = 31
		goto a
	}
	f1 = k0
	goto jf
ji:
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo - 4
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	ei = yr
	goto jj
jp:
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = kX
	yF = m.G2
	yG = m.G2
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	kZ = 4
	*(*int32)(unsafe.Add(a, uint32(yF))) = yH + kZ
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = ei
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM + kZ
	k0 = 0
	goto az
jk:
	yu = m.G2
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yu))) = yw - 4
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	kW = yz
	goto jl
jm:
	kX = 0
	m.StepsLeft = b - 1
	yA = Fn3056(m, kX, ei)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		goto jp
	}
	kY = yA
	goto jn
jo:
	k0 = kY
	goto az
jg:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f1
	goto jh
d9:
	m.StepsLeft = b - 1
	yQ = Fn3070(m, ej, F)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		g = d
		h = e
		i = F
		j = eg
		k = c
		l = E
		n = z
		o = eh
		p = D
		q = X
		r = ej
		s = x
		t = y
		u = B
		v = C
		w = 32
		goto a
	}
	k1 = yQ
	goto ea
eb:
	k2 = 0
	k3 = 1
	m.StepsLeft = b - 1
	yT = Fn3424(m, c, c, e, k2, k3, k2)
	a = m.M
	b = m.StepsLeft
	yU = m.G1
	if yU == k3 {
		g = d
		h = e
		i = ek
		j = el
		k = c
		l = E
		n = z
		o = em
		p = D
		q = en
		r = eo
		s = x
		t = y
		u = B
		v = C
		w = 33
		goto a
	}
	k4 = yT
	goto ec
ed:
	k5 = 4
	k6 = D + k5
	eq = E + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(z+k5)))
	k8 = base.B2i32(uint32(k7) <= uint32(eq))
	if uint32(k7) <= uint32(eq) {
		et = d
		la = a9
		lb = ba
		lc = k8
		ld = eq
		le = z
		lf = bb
		lg = k6
		lh = bc
		ar = bd
		li = x
		lj = y
		lk = B
		ll = C
		goto es
	}
	iO = a9
	aT = ba
	iP = k8
	E = eq
	bA = bb
	D = k6
	aw = bc
	A = bd
	goto bZ
ee:
	m.StepsLeft = b - 1
	Fn3989(m, e, 3)
	a = m.M
	b = m.StepsLeft
	yX = m.G1
	if yX == 1 {
		g = d
		h = e
		i = bQ
		j = bR
		k = bS
		l = bT
		n = bU
		o = bV
		p = bW
		q = bX
		r = bY
		s = bZ
		t = b0
		u = b1
		v = b2
		w = 34
		goto a
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	y0 = *(*int32)(unsafe.Add(a, _consts[15]))
	er = y0
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn3986(m, er, 16896104, 0)
	a = m.M
	b = m.StepsLeft
	y2 = m.G1
	if y2 == 1 {
		g = er
		h = e
		i = f2
		j = f3
		k = f4
		l = f5
		n = f6
		o = f7
		p = f8
		q = f9
		r = ga
		s = gb
		t = gc
		u = gd
		v = ge
		w = 35
		goto a
	}
	goto el
em:
	base.Wasm_trap_unreachable()
	for {
	}
en:
	y5 = *(*int32)(unsafe.Add(a, _consts[15]))
	es = y5
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn3986(m, es, 16897333, 0)
	a = m.M
	b = m.StepsLeft
	y7 = m.G1
	if y7 == 1 {
		g = es
		h = e
		i = gf
		j = gg
		k = gh
		l = gi
		n = gj
		o = gk
		p = gl
		q = gm
		r = gn
		s = gp
		t = gq
		u = gr
		v = gs
		w = 36
		goto a
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	za = base.B2i32(ar == 0)
	if ar == 0 {
		goto f
	}
	lm = 0
	ln = za
	gt = ar + 20
	lo = lm
	gu = ar + 12
	lp = lm
	goto eu
ew:
	gv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gv&8192 == 0 {
		goto jq
	}
	ze = base.B2i32(uint32(int32(uint32(gv)>>15)&127) <= uint32(aC))
	if uint32(int32(uint32(gv)>>15)&127) <= uint32(aC) {
		goto f
	}
	lt = ze
	lu = gu
jr:
	gw = lt
	ev = lu
	goto ex
jq:
	ls = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	zc = base.B2i32(ls <= aC)
	if ls <= aC {
		goto f
	}
	zd = *(*int32)(unsafe.Add(a, uint32(gt)))
	lt = zc
	lu = zd
	goto jr
ey:
	switch et {
	case 0, 10:
		lv = gw
		goto eC
	default:
	}
	zg = *(*int32)(unsafe.Add(a, uint32(eu+ev)))
	ew = zg
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn3391(m, et, ew)
	a = m.M
	b = m.StepsLeft
	zi = m.G1
	if zi == 1 {
		g = et
		h = ew
		i = gt
		j = lb
		k = eu
		l = ev
		n = gu
		o = lf
		p = aC
		q = lh
		r = ar
		s = li
		t = lj
		u = lk
		v = ll
		w = 37
		goto a
	}
	goto eB
eD:
	lq = lv
	eu = eu + 4
	lr = ev
	aC = aC + 1
	goto ev
eE:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = H + 8
	goto c
eF:
	m.G0 = H + 16
	goto eG
}
func Fn4669(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l1, l2, l3, l4, l5, d, l6, l7, l8, l9, ma, mb, mc, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK int32
	var mL, mM, mN, mO, mP, f, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, mQ, mR, mS, mT, mU, mV, mW, gQ, mX, mY, bX, gR, mZ int32
	var m0, dU, aI, gS, dV, gT, m1, m2, gU, m3, m4, dW, aJ, gV, dX, gW int32
	var m5, m6, gX, m7, m8, aK, bY, aL, gY, dY, gZ, m9, na, g0, nb, nc int32
	var dZ, aM, g1, d0, g2, nd, ne, g3, nf, ng, bZ, g4, aj, d1, d2, g5 int32
	var nh, ni, b0, nj, nk, d3, d4, g6, g7, nl, b1, g8, d5, d6, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, d7, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, b2, hM, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, d8, hW, hX, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, hY, hZ, h0, h1, h2, h3, h4, nm, nn, em, h5, no, np, en, h6 int32
	var nq, nr, eo, h7, ns, nt, ep, h8, nu, nv, eq, h9, nw, aN, aO, ia int32
	var ib, ic, b3, id, ie, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var ig, aP, cf, cg, ch, ci, cj, aQ, ck, ih, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, er, cB, cC, cD, cE, cF int32
	var cG, nx, es, ny, ii, ij, w, et, cH, cI, nz, nA, ik, eu, ev, nB int32
	var il, nC, im, nD, in, io, ip, iq, ir, is, it, ew, iu, iv, ex, iw int32
	var ey, ez, K, eA, eB, eC, eD, eE, t, q, cJ, L, N, ix, eF, O int32
	var aR, ak, aS, cK, aT, aU, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, al, aV, aW, aX, aY, eG, eH, nE, eI, nF, nG, iy, iz int32
	var eJ, eK, eL, eM, nH, nI, iA, am, j, eN, iB, eO, eP, x, g, aZ int32
	var E, y, z, u, P, A, v, nJ, cY, nK, nL, iC, iD, nM, iE, iF int32
	var iG, iH, h, cZ, k, n, nN, iI, a0, iJ, eQ, iK, iL, eR, eS, nO int32
	var iM, nP, nQ, eT, r, nR, iN, a1, nS, c0, iO, iP, iQ, c1, iR, iS int32
	var iT, iU, a2, a3, iV, an, nT, iW, iX, iY, nU, nV, iZ, nW, a4, nX int32
	var i0, i1, i2, a5, nY, i3, eU, nZ, a6, i4, i5, a7, eV, c2, n0, n1 int32
	var i6, c3, i7, ao, c4, c5, n2, i8, eW, n3, i9, a8, n4, eX, eY, n5 int32
	var c6, Q, R, ap, B, aq, n6, eZ, e0, e1, e2, e3, n7, ja, jb, jc int32
	var ar, as, F, S, T, n8, a9, n9, jd, je, e4, p, e5, e6, c7, oa int32
	var e7, c8, e8, jf, ob, jg, G, U, at, au, C, e9, jh, fa, ji, oc int32
	var H, od, i, oe, ba, c9, jj, I, bb, jk, jl, J, jm, of, jn, og int32
	var oh, jo, jp, oi, jq, oj, jr, js, ok, av, jt, ol, om, aw, ju, jv int32
	var ax, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, da, ay, jG, jH, jI int32
	var fb, on, jJ, oo, jK, fc, fd, jL, jM, fe, op, jN, jO, jP, oq, jQ int32
	var jR, or, az, l, os, o, s, jS, ot, jT, ou, jU, ov, jV, ow, jW int32
	var ox, jX, oy, jY, oz, jZ, oA, j0, oB, oC, j1, oD, ff, oE, fg, j2 int32
	var oF, bc, db, fh, j3, j4, j5, j6, oG, j7, oH, j8, oI, fi, oJ, fj int32
	var j9, ka, oK, fk, fl, kb, fm, fn, kc, kd, ke, oL, kf, kg, oM, kh int32
	var dc, oN, fo, oO, bd, ki, fp, kj, aA, kk, fq, oP, kl, km, kn, oQ int32
	var ko, kp, dd, fr, aB, de, oR, oS, oT, df, oU, kq, fs, kr, ks, aC int32
	var kt, ku, dg, dh, di, oV, oW, ft, fu, fv, fw, fx, dj, fy, fz, fA int32
	var fB, oX, dk, oY, oZ, o0, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, o1, o2, kv, kw, kx, dw, ky, kz, kA, kB, fC, kC, dx, kD, kE int32
	var o3, kF, o4, fD, kG, kH, kI, dy, D, kJ, kK, be, V, fE, kL, dz int32
	var fF, fG, fH, fI, o5, kM, o6, o7, o8, kN, kO, kP, o9, dA, aD, kQ int32
	var pa, kR, kS, pb, kT, W, pc, kU, pd, dB, pe, pf, kV, kW, pg, kX int32
	var dC, kY, kZ, fJ, k0, ph, pi, aE, aF, fK, pj, k1, k2, k3, k4, k5 int32
	var k6, X, Y, aG, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, pk, k7 int32
	var fL, k8, k9, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, pl, la, dD, pm, lb, lc, pn, po, ld, le, f1, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, dE, lq, lr, ls, lt, lu, lv, lw int32
	var lx, f2, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, pp, f3, dF, pq, lV, lW, lX int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, aH, br, dG, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, pr, dH int32
	var lY, f4, ps, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, pt int32
	var pu, pv, pw, px, py, e, pz, pA, pB int32
	var pC, pD, lZ, pE, pF, pG, f5, pH, pI int64
	c = 0
	l1 = m.G1
	if l1 == 2 {
		goto x
	}
	f = l0
	f6 = c
	f7 = c
	f8 = c
	f9 = c
	ga = c
	gb = c
	gc = c
	gd = c
	ge = c
	gf = c
	gg = c
	gh = c
	gi = c
	gj = c
	gk = c
	gl = c
	gm = c
	gn = c
	gp = c
	gq = c
	gr = c
	gs = c
	gt = c
	gu = c
	gv = c
	gw = c
	gx = c
	gy = c
	gz = c
	gA = c
	gB = c
	gC = c
	gD = c
	gE = c
	gF = c
	gG = c
	gH = c
	gI = c
	gJ = c
	gK = c
	gL = c
	gM = c
	gN = c
	gO = c
	gP = c
y:
	mQ = m.G1
	if mQ == 2 {
		goto z
	}
	gQ = c
A:
	mX = m.G1
	if mX == 0 {
		goto B
	}
	hb = f6
	hc = f7
	hd = f8
	he = f9
	hf = gc
	hg = gd
	hh = gi
	hi = gq
	hj = gr
	hk = gt
	hl = gu
	hm = gv
	hn = gw
	ho = gx
	hp = gy
	hq = gz
	hr = gA
	hs = gB
	ht = gC
	hu = gD
	hv = gE
	hw = gF
	hx = gG
	hy = gH
	hz = gI
C:
	d7 = f
	hA = hb
	hB = hc
	hC = hd
	hD = he
	hE = ga
	hF = gb
	hG = hf
	hH = hg
	hI = ge
	hJ = gf
	hK = gg
	hL = gh
	b2 = hh
	hM = gj
	hN = gk
	hO = gl
	hP = gm
	hQ = gn
	hR = gp
	hS = gQ
	hT = hi
	hU = hj
	hV = gs
	d8 = hk
	hW = hl
	hX = hm
	d9 = hn
	ea = ho
	eb = hp
	ec = hq
	ed = hr
	ee = hs
	ef = ht
	eg = hu
	eh = hv
	ei = hw
	ej = hx
	ek = hy
	el = hz
	hY = gJ
	hZ = gK
	h0 = gL
	h1 = gM
	h2 = gN
	h3 = gO
	h4 = gP
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = m.G1
	if nm == 0 {
		goto E
	}
	ia = hB
	ib = hD
	ic = hN
F:
	b3 = d7
	id = hA
	ie = ia
	b4 = hC
	b5 = ib
	b6 = hE
	b7 = hF
	b8 = hG
	b9 = hH
	ca = hI
	cb = hJ
	cc = hK
	cd = hL
	ce = b2
	ig = hM
	aP = ic
	cf = hO
	cg = hP
	ch = hQ
	ci = hR
	cj = hS
	aQ = hT
	ck = hU
	ih = hV
	cl = d8
	cm = hW
	cn = hX
	co = d9
	cp = ea
	cq = eb
	cr = ec
	cs = ed
	ct = ee
	cu = ef
	cv = eg
	cw = eh
	cx = ei
	cy = ej
	cz = ek
	cA = el
	er = hY
	cB = hZ
	cC = h0
	cD = h1
	cE = h2
	cF = h3
	cG = h4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = m.G1
	if nx == 0 {
		goto H
	}
	w = id
	et = ie
	cH = ig
	cI = ih
I:
	nz = m.G1
	if nz == 0 {
		goto J
	}
	eu = et
	ev = er
K:
	nB = m.G1
	if nB == 0 {
		goto L
	}
	in = eu
	io = cf
	ip = cg
	iq = cB
	ir = cC
	is = cD
	it = cE
M:
	ew = b3
	iu = w
	iv = in
	ex = b4
	iw = b5
	ey = b6
	ez = b7
	K = b8
	eA = b9
	eB = ca
	eC = cb
	eD = cc
	eE = cd
	t = ce
	q = cH
	cJ = aP
	L = io
	N = ip
	ix = ch
	eF = ci
	O = cj
	aR = aQ
	ak = ck
	aS = cI
	cK = cl
	aT = cm
	aU = cn
	cL = co
	cM = cp
	cN = cq
	cO = cr
	cP = cs
	cQ = ct
	cR = cu
	cS = cv
	cT = cw
	cU = cx
	cV = cy
	cW = cz
	cX = cA
	al = ev
	aV = iq
	aW = ir
	aX = is
	aY = it
	eG = cF
	eH = cG
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = m.G1
	if nE == 0 {
		goto O
	}
	eJ = iu
	eK = iv
	eL = iw
	eM = ix
P:
	nH = m.G1
	if nH == 0 {
		goto Q
	}
	iA = ez
	am = eG
R:
	j = ew
	eN = eJ
	iB = eK
	eO = ex
	eP = eL
	x = ey
	g = iA
	aZ = eA
	E = eB
	y = eC
	z = eD
	u = eE
	P = eM
	A = eF
	v = eH
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = m.G1
	if nJ != 0 {
		goto T
	}
	cY = base.B2i32(P&1 == 0)
U:
	nK = m.G1
	if nK == 0 {
		goto V
	}
	h = eN
	cZ = cY
	k = eO
	n = eP
W:
	nN = m.G1
	if nN == 0 {
		goto X
	}
	eR = cZ
	eS = aZ
Y:
	nO = m.G1
	iM = 0
	if base.B2i32(nO == iM)|base.B2i32(O == iM) != 0 {
		goto Z
	}
aa:
	nQ = m.G1
	if nQ == 0 {
		goto ab
	}
	eT = eR
	r = eS
k:
	nR = m.G1
	if nR == 0 {
		goto ac
	}
	a1 = eT
ad:
	nS = m.G1
	if nS == 0 {
		goto ae
	}
af:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(O == 1) != 0 {
		goto ag
	}
	a4 = n
ah:
	nX = m.G1
	if nX == 0 {
		goto ai
	}
	i1 = a1
aj:
	i2 = i1
	a5 = a4
ak:
	nY = m.G1
	if nY == 0 {
		goto al
	}
	i3 = i2
	eU = a5
am:
	nZ = m.G1
	if nZ == 0 {
		goto an
	}
	ao = h
	c4 = i3
	c5 = eU
h:
	n2 = m.G1
	if n2 == 0 {
		goto ao
	}
	Q = ao
	R = c4
	ap = k
	B = c5
	aq = r
a:
	n6 = m.G1
	if n6 == 0 {
		goto ap
	}
	eZ = Q
	e0 = R
	e1 = ap
	e2 = B
	e3 = aq
l:
	n7 = m.G1
	if n7 == 0 {
		goto aq
	}
	jb = e1
	jc = e3
ar:
	ar = eZ
	as = e0
	F = jb
	S = e2
	T = jc
b:
	n8 = m.G1
	if n8 == 0 {
		goto as
	}
	jd = ar
	je = as
at:
	e4 = jd
	p = je
	e5 = F
	e6 = S
	c7 = T
m:
	oa = m.G1
	if oa == 0 {
		goto au
	}
	jg = e4
	G = e5
	U = e6
	at = x
	au = E
	C = A
av:
	e9 = jg
	jh = c7
	fa = y
	ji = z
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = m.G1
	if oc == 0 {
		goto ax
	}
	dd = e9
	fr = jh
	aB = fa
	de = ji
ay:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(O == 2) != 0 {
		goto az
	}
aA:
	oT = m.G1
	if oT == 0 {
		goto aB
	}
	dg = dd
	dh = fr
	di = de
aC:
	oV = m.G1
	if oV == 0 {
		goto aD
	}
	ft = dg
	fu = p
	fv = G
	fw = U
	fx = at
	dj = dh
	fy = au
	fz = aB
	fA = di
	fB = C
aE:
	oX = m.G1
	if oX == 0 {
		goto aF
	}
	dk = j
aG:
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(O == 3) != 0 {
		goto aH
	}
aI:
	o0 = m.G1
	if o0 == 0 {
		goto aJ
	}
	dl = dk
	dm = ft
	dn = fu
	do = fv
	dp = fw
	dq = fx
	dr = dj
	ds = fy
	dt = fz
	du = fA
	dv = fB
aK:
	o1 = m.G1
	if o1 == 0 {
		goto aL
	}
	kv = dl
	kw = dm
	kx = dn
	dw = do
	ky = dp
	kz = dq
	kA = dr
	kB = ds
	fC = dt
	kC = du
	dx = u
	kD = dv
	kE = v
aM:
	o3 = m.G1
	if o3 == 0 {
		goto aN
	}
	kG = kx
	kH = dw
	kI = ky
aO:
	dy = kv
	D = kw
	kJ = kG
	kK = kH
	be = kI
	V = kz
	fE = kA
	kL = kB
	dz = fC
	fF = kC
	fG = dx
	fH = kD
	fI = kE
aP:
	o5 = m.G1
	if o5 == 0 {
		goto aQ
	}
	k2 = D
	k3 = kJ
	k4 = kK
	k5 = be
	k6 = V
aR:
	X = dy
	Y = k2
	aG = k3
	Z = k4
	aa = k5
	ab = k6
	ac = fE
	ad = kL
	ae = dz
	af = fF
	ag = fG
	ah = fH
	ai = fI
c:
	pk = m.G1
	if pk == 0 {
		goto aS
	}
	k8 = g
	k9 = P
aT:
	fM = X
	fN = Y
	fO = Z
	fP = aa
	fQ = ab
	fR = k8
	fS = ac
	fT = ad
	fU = ae
	fV = af
	fW = ag
	fX = k9
	fY = ah
	fZ = am
	f0 = ai
aU:
	pl = m.G1
	if pl == 0 {
		goto aV
	}
	lb = L
	lc = N
aW:
	pn = m.G1
	if pn == 0 {
		goto aX
	}
	ld = fN
aY:
	le = fM
	f1 = ld
	lf = fO
	lg = fP
	lh = fQ
	li = fR
	lj = K
	lk = fS
	ll = fT
	lm = fU
	ln = fV
	lo = fW
	lp = t
	dE = q
	lq = cJ
	lr = lb
	ls = lc
	lt = fX
	lu = fY
	lv = O
	lw = aR
	lx = ak
	f2 = aS
	ly = cK
	lz = aT
	lA = aU
	lB = cL
	lC = cM
	lD = cN
	lE = cO
	lF = cP
	lG = cQ
	lH = cR
	lI = cS
	lJ = cT
	lK = cU
	lL = cV
	lM = cW
	lN = cX
	lO = al
	lP = aV
	lQ = aW
	lR = aX
	lS = aY
	lT = fZ
	lU = f0
aZ:
	pp = m.G1
	if pp == 0 {
		goto a0
	}
	lW = f1
	lX = lg
a1:
	bf = le
	bg = lW
	bh = lf
	bi = lX
	bj = lh
	bk = li
	bl = lj
	bm = lk
	bn = ll
	bo = lm
	bp = ln
	bq = lo
	aH = lp
	br = dE
	dG = lq
	bs = lr
	bt = ls
	bu = lt
	bv = lu
	bw = lv
	bx = lw
	by = lx
	bz = f2
	bA = ly
	bB = lz
	bC = lA
	bD = lB
	bE = lC
	bF = lD
	bG = lE
	bH = lF
	bI = lG
	bJ = lH
	bK = lI
	bL = lJ
	bM = lK
	bN = lL
	bO = lM
	bP = lN
	bQ = lO
	bR = lP
	bS = lQ
	bT = lR
	bU = lS
	bV = lT
	bW = lU
i:
	pr = m.G1
	if pr == 0 {
		goto a2
	}
	f4 = aH
n:
	ps = m.G1
	if ps == 0 {
		goto a3
	}
a4:
	m.StepsLeft = b
	return
x:
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 - 184
	l5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(d)))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	mc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	md = *(*int32)(unsafe.Add(a, uint32(d)+32))
	me = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	mh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	mi = *(*int32)(unsafe.Add(a, uint32(d)+52))
	mj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mk = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ml = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mm = *(*int32)(unsafe.Add(a, uint32(d)+68))
	mn = *(*int32)(unsafe.Add(a, uint32(d)+72))
	mo = *(*int32)(unsafe.Add(a, uint32(d)+76))
	mp = *(*int32)(unsafe.Add(a, uint32(d)+80))
	mq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	mr = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ms = *(*int32)(unsafe.Add(a, uint32(d)+92))
	mt = *(*int32)(unsafe.Add(a, uint32(d)+96))
	mu = *(*int32)(unsafe.Add(a, uint32(d)+100))
	mv = *(*int32)(unsafe.Add(a, uint32(d)+104))
	mw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mx = *(*int32)(unsafe.Add(a, uint32(d)+112))
	my = *(*int32)(unsafe.Add(a, uint32(d)+116))
	mz = *(*int32)(unsafe.Add(a, uint32(d)+120))
	mA = *(*int32)(unsafe.Add(a, uint32(d)+124))
	mB = *(*int32)(unsafe.Add(a, uint32(d)+128))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+132))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+136))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+140))
	mF = *(*int32)(unsafe.Add(a, uint32(d)+144))
	mG = *(*int32)(unsafe.Add(a, uint32(d)+148))
	mH = *(*int32)(unsafe.Add(a, uint32(d)+152))
	mI = *(*int32)(unsafe.Add(a, uint32(d)+156))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+160))
	mK = *(*int32)(unsafe.Add(a, uint32(d)+164))
	mL = *(*int32)(unsafe.Add(a, uint32(d)+168))
	mM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	mN = *(*int32)(unsafe.Add(a, uint32(d)+176))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+180))
	mP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = l6
	f6 = l7
	f7 = mP
	f8 = l8
	f9 = l9
	ga = ma
	gb = mb
	gc = mc
	gd = md
	ge = me
	gf = mf
	gg = mg
	gh = mh
	gi = mi
	gj = mj
	gk = mk
	gl = ml
	gm = mm
	gn = mn
	gp = mo
	gq = mp
	gr = mq
	gs = mr
	gt = ms
	gu = mt
	gv = mu
	gw = mv
	gx = mw
	gy = mx
	gz = my
	gA = mz
	gB = mA
	gC = mB
	gD = mC
	gE = mD
	gF = mE
	gG = mF
	gH = mG
	gI = mH
	gJ = mI
	gK = mJ
	gL = mK
	gM = mL
	gN = mM
	gO = mN
	gP = mO
	goto y
e:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = dT
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dO
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dR
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cK
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = cL
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = cM
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = cN
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = cO
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = cP
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = cQ
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cS
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = cT
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cU
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = cV
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = cW
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = cX
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = v
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 184
	m.StepsLeft = b
	return
z:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	gQ = mW
	goto A
B:
	mY = m.G0
	bX = mY - 48
	m.G0 = bX
	gR = f + 16
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(gR))))
	m0 = mZ | 3
	*(*uint16)(unsafe.Add(a, uint32(gR))) = uint16(m0)
	dU = 0
	aI = f + 80
	gS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gS == aI {
		dW = dU
		goto o
	}
	dV = gS
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = dV - 24
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	m2 = m1 | 1
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(m2)
	gU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if aI != gU {
		dV = gU
		goto a5
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aI == m3 {
		dW = 0
		goto o
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(f+84)))
	dW = m4 - 52
o:
	*(*int32)(unsafe.Add(a, uint32(f+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+92))) = dW
	aJ = f + 168
	gV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if gV == aJ {
		aK = dU
		goto p
	}
	dX = gV
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = dX - 24
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	m6 = m5 | 1
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(m6)
	gX = *(*int32)(unsafe.Add(a, uint32(dX)))
	if aJ != gX {
		dX = gX
		goto a6
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aJ == m7 {
		aK = dU
		goto p
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	aK = m8 - 52
p:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(f+184))) = bY
	*(*int32)(unsafe.Add(a, uint32(f+180))) = aK
	aL = f + 256
	gY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if gY == aL {
		dZ = bY
		goto q
	}
	dY = gY
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = dY - 24
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	na = m9 | 1
	*(*uint8)(unsafe.Add(a, uint32(gZ))) = uint8(na)
	g0 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if aL != g0 {
		dY = g0
		goto a7
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aL == nb {
		dZ = 0
		goto q
	}
	nc = *(*int32)(unsafe.Add(a, uint32(f+260)))
	dZ = nc - 52
q:
	*(*int32)(unsafe.Add(a, uint32(f+272))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+268))) = dZ
	aM = f + 344
	g1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if g1 == aM {
		bZ = bY
		goto r
	}
	d0 = g1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = d0 - 24
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	ne = nd | 1
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(ne)
	g3 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if aM != g3 {
		d0 = g3
		goto a8
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aM == nf {
		bZ = bY
		goto r
	}
	ng = *(*int32)(unsafe.Add(a, uint32(f+348)))
	bZ = ng - 52
r:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(f+360))) = g4
	*(*int32)(unsafe.Add(a, uint32(f+356))) = bZ
	aj = f + 432
	d1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if d1 == aj {
		d3 = d1
		d4 = g4
		goto s
	}
	d2 = d1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = d2 - 24
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	ni = nh | 1
	*(*uint8)(unsafe.Add(a, uint32(g5))) = uint8(ni)
	b0 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if aj != b0 {
		d2 = b0
		goto a9
	}
	nj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aj == nj {
		d3 = b0
		d4 = 0
		goto s
	}
	nk = *(*int32)(unsafe.Add(a, uint32(f+436)))
	d3 = b0
	d4 = nk - 52
s:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(f+448))) = g6
	g7 = f + 444
	*(*int32)(unsafe.Add(a, uint32(g7))) = d4
	nl = *(*int32)(unsafe.Add(a, uint32(f+560)))
	if nl == g6 {
		d5 = d3
		d6 = aK
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f+572)))
	if b1 == 0 {
		d5 = b1
		d6 = aK
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(f+1312)))
	*(*int32)(unsafe.Add(a, uint32(b1+100))) = g8
	d5 = b1
	d6 = g8
t:
	g9 = f + 816
	base.MemoryFill(m, g9, int32(0), int32(496))
	ha = 24
	hb = d5
	hc = bX + 20
	hd = aj
	he = d6
	hf = bX + ha
	hg = bZ
	hh = bX
	hi = f + ha
	hj = f + 1312
	hk = g7
	hl = g9
	hm = f + 940
	hn = f + 104
	ho = f + 192
	hp = f + 280
	hq = f + 368
	hr = f + 456
	hs = f + 440
	ht = f + 356
	hu = f + 352
	hv = f + 268
	hw = f + 264
	hx = f + 180
	hy = f + 176
	hz = f + 92
	goto C
E:
	nn = *(*int32)(unsafe.Add(a, uint32(d9)))
	if nn != 0 {
		goto ba
	}
bb:
	np = *(*int32)(unsafe.Add(a, uint32(ea)))
	if np != 0 {
		goto bc
	}
bd:
	nr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if nr != 0 {
		goto be
	}
bf:
	nt = *(*int32)(unsafe.Add(a, uint32(ec)))
	if nt != 0 {
		goto bg
	}
bh:
	nv = *(*int32)(unsafe.Add(a, uint32(ed)))
	if nv == 0 {
		f4 = b2
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	nw = base.B2i32(eq == h9)
	if eq == h9 {
		f4 = b2
		goto n
	}
	aN = nw
	aO = eq
f:
	ia = aN
	ib = aO
	ic = 0
	goto F
ba:
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	h5 = *(*int32)(unsafe.Add(a, uint32(d7+88)))
	no = base.B2i32(em != h5)
	if em != h5 {
		aN = no
		aO = em
		goto f
	}
	goto bb
bc:
	en = *(*int32)(unsafe.Add(a, uint32(ej)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ek)))
	nq = base.B2i32(en != h6)
	if en != h6 {
		aN = nq
		aO = en
		goto f
	}
	goto bd
be:
	eo = *(*int32)(unsafe.Add(a, uint32(eh)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ei)))
	ns = base.B2i32(eo != h7)
	if eo != h7 {
		aN = ns
		aO = eo
		goto f
	}
	goto bf
bg:
	ep = *(*int32)(unsafe.Add(a, uint32(ef)))
	h8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	nu = base.B2i32(ep != h8)
	if ep != h8 {
		aN = nu
		aO = ep
		goto f
	}
	goto bh
H:
	es = aQ + aP*88
	ny = *(*int32)(unsafe.Add(a, uint32(es - -64)))
	ii = es + 68
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	w = ij
	et = base.B2i32(ny == ij)
	cH = es
	cI = ii
	goto I
J:
	if et != 0 {
		bf = b3
		bg = w
		bh = b4
		bi = b5
		bj = b6
		bk = b7
		bl = b8
		bm = b9
		bn = ca
		bo = cb
		bp = cc
		bq = cd
		aH = ce
		br = cH
		dG = aP
		bs = cf
		bt = cg
		bu = ch
		bv = ci
		bw = cj
		bx = aQ
		by = ck
		bz = cI
		bA = cl
		bB = cm
		bC = cn
		bD = co
		bE = cp
		bF = cq
		bG = cr
		bH = cs
		bI = ct
		bJ = cu
		bK = cv
		bL = cw
		bM = cx
		bN = cy
		bO = cz
		bP = cA
		bQ = er
		bR = cB
		bS = cC
		bT = cD
		bU = cE
		bV = cF
		bW = cG
		goto i
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(w+18))))
	ik = int32(uint32(nA+31) >> 5)
	eu = base.B2i32(ik == 0)
	ev = ik
	goto K
L:
	if eu != 0 {
		le = b3
		f1 = w
		lf = b4
		lg = b5
		lh = b6
		li = b7
		lj = b8
		lk = b9
		ll = ca
		lm = cb
		ln = cc
		lo = cd
		lp = ce
		dE = cH
		lq = aP
		lr = cf
		ls = cg
		lt = ch
		lu = ci
		lv = cj
		lw = aQ
		lx = ck
		f2 = cI
		ly = cl
		lz = cm
		lA = cn
		lB = co
		lC = cp
		lD = cq
		lE = cr
		lF = cs
		lG = ct
		lH = cu
		lI = cv
		lJ = cw
		lK = cx
		lL = cy
		lM = cz
		lN = cA
		lO = ev
		lP = cB
		lQ = cC
		lR = cD
		lS = cE
		lT = cF
		lU = cG
		goto aZ
	}
	il = w + 16
	nC = int32(*(*int16)(unsafe.Add(a, uint32(il))))
	im = w + 4
	nD = *(*int32)(unsafe.Add(a, uint32(im)))
	in = im
	io = nD
	ip = 0
	iq = w + 1852
	ir = w + 316
	is = il
	it = nC << 5
	goto M
O:
	eI = N << 2
	nF = *(*int32)(unsafe.Add(a, uint32(aW+eI)))
	nG = *(*int32)(unsafe.Add(a, uint32(eI+aV)))
	iy = nG ^ -1
	iz = nF & iy
	eJ = eI
	eK = base.B2i32(iz == 0)
	eL = iy
	eM = iz
	goto P
Q:
	if eK != 0 {
		fM = ew
		fN = eJ
		fO = ex
		fP = eL
		fQ = ey
		fR = ez
		fS = eA
		fT = eB
		fU = eC
		fV = eD
		fW = eE
		fX = eM
		fY = eF
		fZ = eG
		f0 = eH
		goto aU
	}
	nI = int32(*(*int16)(unsafe.Add(a, uint32(aX))))
	iA = L
	am = nI
	goto R
T:
	cY = iB
	goto U
V:
	if cY != 0 {
		X = j
		Y = eN
		aG = cY
		Z = eO
		aa = eP
		ab = x
		ac = aZ
		ad = E
		ae = y
		af = z
		ag = u
		ah = A
		ai = v
		goto c
	}
	nL = *(*int32)(unsafe.Add(a, uint32(g)))
	iC = 31
	iD = aT + nL&iC<<2
	nM = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(iD))) = nM + iE
	iF = *(*int32)(unsafe.Add(a, uint32(g)))
	iG = iF & iC
	iH = iG - iE
	h = iF
	cZ = base.B2i32(uint32(iH) < 15)
	k = iG
	n = iH
	goto W
X:
	if cZ != 0 {
		eT = cZ
		r = aZ
		goto k
	}
	iI = base.B2i32(30 < uint32(k))
	if iI == 0 {
		goto bi
	}
	iK = iI
	iL = aZ
bj:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	eR = iK
	eS = iL
	goto Y
bi:
	a0 = int32(1) << (uint(k) % 32)
	iJ = a0 & 470810624
	if iJ != 0 {
		eT = iJ
		r = a0
		goto k
	}
	eQ = a0 & 1610612737
	if eQ != 0 {
		X = j
		Y = h
		aG = eQ
		Z = k
		aa = n
		ab = x
		ac = a0
		ad = E
		ae = y
		af = z
		ag = u
		ah = A
		ai = v
		goto c
	}
	iK = eQ
	iL = a0
	goto bj
Z:
	m.StepsLeft = b - 1
	Fn4006(m, 16968370, t)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		dI = j
		dJ = h
		dK = eR
		dL = k
		dM = n
		dN = x
		dO = eS
		dP = E
		dQ = y
		dR = z
		dS = A
		dT = 0
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	iN = h & 128
	if iN != 0 {
		X = j
		Y = h
		aG = iN
		Z = k
		aa = n
		ab = x
		ac = r
		ad = E
		ae = y
		af = z
		ag = u
		ah = A
		ai = v
		goto c
	}
	a1 = q
	goto ad
ae:
	switch n {
	case 0:
		goto bk
	default:
		e4 = h
		p = a1
		e5 = k
		e6 = n
		c7 = r
		goto m
	case 4:
	case 6:
		goto bl
	case 7:
		i3 = a1
		eU = n
		goto am
	}
	goto af
bk:
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	nT = base.B2i32(g == 0)
	if g == 0 {
		ao = an
		c4 = nT
		c5 = n
		goto h
	}
	iW = g & 3
	if iW != 0 {
		ao = an
		c4 = iW
		c5 = n
		goto h
	}
	iX = base.B2i32(an&67108864 == 0)
	if an&67108864 == 0 {
		ao = an
		c4 = iX
		c5 = n
		goto h
	}
	iY = 16
	ar = an
	as = iX
	F = iY
	S = n
	T = iY
	goto b
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c0&8192 != 0 {
		goto bm
	}
	c1 = 24
	if c0&16777216 != 0 {
		a2 = c1
		goto g
	}
	if g == 0 {
		a2 = c1
		goto g
	}
	if c0&6144|g&3 != 0 {
		a2 = c1
		goto g
	}
	iR = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if 127 < iR {
		a2 = c1
		goto g
	}
	iS = 24
	iT = iR<<2 + 12
	if uint32(iT) <= uint32(iS) {
		goto bn
	}
	iU = iT
bo:
	a2 = iU
g:
	a3 = a2
bp:
	iV = base.B2i32(uint32(a3) < 513)
	if uint32(a3) < 513 {
		i2 = iV
		a5 = a3
		goto ak
	}
	eZ = h
	e0 = iV
	e1 = k
	e2 = a3
	e3 = r
	goto l
bm:
	iO = 12
	iP = int32(uint32(c0)>>13) & 508
	if uint32(iP) <= uint32(iO) {
		goto bq
	}
	iQ = iP
br:
	a3 = iQ + 12
	goto bp
bq:
	iQ = iO
	goto br
bn:
	iU = iS
	goto bo
ag:
	m.StepsLeft = b - 1
	nV = Fn7512(m, g)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	nW = m.G1
	if nW == iZ {
		dI = j
		dJ = h
		dK = a1
		dL = k
		dM = n
		dN = x
		dO = r
		dP = E
		dQ = y
		dR = z
		dS = A
		dT = iZ
		goto e
	}
	a4 = nV
	goto ah
ai:
	i0 = base.B2i32(513 <= uint32(a4))
	if 513 <= uint32(a4) {
		eZ = h
		e0 = i0
		e1 = k
		e2 = a4
		e3 = r
		goto l
	}
	i1 = i0
	goto aj
al:
	if a5 != 0 {
		Q = h
		R = q
		ap = k
		B = a5
		aq = r
		goto a
	}
	e4 = h
	p = q
	e5 = k
	e6 = a5
	c7 = r
	goto m
an:
	a6 = 40
	i4 = 0
	i5 = base.B2i32(h&32768 == i4)
	if i5 == i4 {
		goto bs
	}
	a7 = int32(uint32(h)>>17) & 120
	eV = 20
	c2 = a7 + eV
	n0 = base.B2i32(uint32(eV) < uint32(a7))
	if uint32(eV) < uint32(a7) {
		Q = h
		R = n0
		ap = a6
		B = c2
		aq = a7
		goto a
	}
	n1 = base.B2i32(g == 0)
	if g == 0 {
		Q = h
		R = n1
		ap = a6
		B = c2
		aq = a7
		goto a
	}
	i6 = 40
	c3 = g & 3
	i7 = base.B2i32(h&2048|c3 == 0)
	if h&2048|c3 == 0 {
		ar = c3
		as = i7
		F = a6
		S = c2
		T = i6
		goto b
	}
	Q = c3
	R = i7
	ap = a6
	B = c2
	aq = i6
	goto a
bs:
	ar = h
	as = i5
	F = a6
	S = eU
	T = 40
	goto b
ao:
	i8 = 16
	eW = int32(uint32(ao)>>19) & 127
	n3 = *(*int32)(unsafe.Add(a, _consts[92]))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(n3+ao&524287*20+17))))
	if uint32(i9) < uint32(eW) {
		goto bt
	}
	a8 = i9
bu:
	n4 = base.B2i32(126 <= uint32(a8))
	if 126 <= uint32(a8) {
		Q = a8
		R = n4
		ap = eW
		B = i8
		aq = r
		goto a
	}
	eX = a8 << 2
	eY = 4
	n5 = base.B2i32(uint32(eY) < uint32(eX))
	if uint32(eY) < uint32(eX) {
		goto bv
	}
	c6 = eY
bw:
	ar = c6
	as = n5
	F = c6 + 19
	S = i8
	T = c6 + 12
	goto b
bt:
	a8 = eW
	goto bu
bv:
	c6 = eX
	goto bw
ap:
	ar = Q
	as = R
	F = B + 7
	S = B
	T = B
	goto b
aq:
	ja = 24
	jb = ja
	jc = ja
	goto ar
as:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>3))+uint32(_consts[93]))))
	n9 = base.B2i32(5 <= uint32(a9))
	if 5 <= uint32(a9) {
		ft = a9
		fu = n9
		fv = F
		fw = S
		fx = x
		dj = T
		fy = E
		fz = y
		fA = z
		fB = A
		goto aE
	}
	jd = a9
	je = aR + a9*88
	goto at
au:
	e7 = p - -64
	c8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = p + 68
	jf = *(*int32)(unsafe.Add(a, uint32(e8)))
	ob = base.B2i32(c8 == jf)
	if c8 == jf {
		dl = j
		dm = c8
		dn = p
		do = ob
		dp = e7
		dq = x
		dr = c7
		ds = e8
		dt = y
		du = z
		dv = A
		goto aK
	}
	jg = c8
	G = p + 52
	U = e7
	at = p + 56
	au = e8
	C = g & -65536
	goto av
ax:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	od = base.B2i32(H == 0)
	if H == 0 {
		ko = fa
		kp = od
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	oe = base.B2i32(i == 0)
	if i == 0 {
		ko = i
		kp = oe
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	c9 = i + 8
	jj = *(*int32)(unsafe.Add(a, uint32(c9)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+16))))
	bb = i + I
	jk = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(jk) <= uint32(bb) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	*(*int32)(unsafe.Add(a, uint32(bb+8))) = jj
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = jk
	jl = bb
by:
	*(*int32)(unsafe.Add(a, uint32(H))) = jl
	J = int32(*(*uint16)(unsafe.Add(a, uint32(ba+16))))
	if uint32(I) < uint32(J) {
		goto bz
	}
	if uint32(I) <= uint32(J) {
		goto bA
	}
	jm = 1064
bB:
	of = *(*int32)(unsafe.Add(a, uint32(g)))
	jn = jm + j + of&31<<2
	og = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = og + 1
bA:
	oh = *(*int32)(unsafe.Add(a, uint32(g)))
	jo = 2
	jp = aU + oh&31<<(uint(jo)%32)
	oi = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = 1
	*(*int32)(unsafe.Add(a, uint32(jp))) = oi + jq
	oj = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = oj + jq
	jr = ba + 2108
	pC = *(*int64)(unsafe.Add(a, uint32(ba+8)))
	js = 4
	ok = *(*int32)(unsafe.Add(a, uint32(ba+js)))
	av = base.I32_wrap_i64(int64(uint64(pC*base.I64_extend_i32_u(g-ok)) >> 48))
	jt = int32(uint32(av) >> (uint(jo) % 32))
	ol = *(*int32)(unsafe.Add(a, uint32(jr+(jt|js)&16380)))
	om = *(*int32)(unsafe.Add(a, uint32(jt&16376+jr)))
	aw = ba + int32(uint32(av)>>3)&8188
	ju = aw + 316
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	ax = base.I32_rotl(int32(-2), av)
	*(*int32)(unsafe.Add(a, uint32(ju))) = jv & ax
	jw = aw + 60
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jx & ax
	jy = aw + 572
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz & ax
	jA = aw + 1084
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB & ax
	jC = aw + 1340
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD & ax
	jE = aw + 1596
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF & ax
	if uint32(J) < uint32(I) {
		goto bC
	}
	da = I
bD:
	if da == 0 {
		goto v
	}
	if da == 0 {
		goto v
	}
	base.MemoryCopy(m, i, g, da)
v:
	ay = int32(1) << (uint(av) % 32)
	jG = base.B2i32(I == J)
	if I == J {
		goto w
	}
	jH = int32(uint32(I-12) >> 2)
	jI = 127
	if uint32(jH) < uint32(jI) {
		goto bE
	}
	fb = jI
bF:
	if i&3 != 0 {
		goto bG
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(jJ&31 == 26)&base.B2i32(jJ&127002 != 53274) != 0 {
		goto w
	}
	oo = *(*int32)(unsafe.Add(a, uint32(c9)))
	jK = oo&-66584577 | fb<<19
bH:
	*(*int32)(unsafe.Add(a, uint32(c9))) = jK
w:
	fc = ay & jB
	if J != 0 {
		goto bI
	}
bJ:
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	jL = fd + 2108
	jM = 8
	pD = *(*int64)(unsafe.Add(a, uint32(fd+jM)))
	fe = 4
	op = *(*int32)(unsafe.Add(a, uint32(fd+fe)))
	lZ = 48
	jN = base.I32_wrap_i64(int64(uint64(pD*base.I64_extend_i32_u(g-op)) >> (uint(lZ) % 64)))
	jO = int32(uint32(jN) >> 2)
	jP = jL + jO&16376
	oq = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = base.I32_rotl(int32(-2), jN)
	*(*int32)(unsafe.Add(a, uint32(jP))) = oq & jQ
	jR = (jO|fe)&16380 + jL
	or = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = or & jQ
	az = i & -65536
	l = *(*int32)(unsafe.Add(a, uint32(az)))
	pE = *(*int64)(unsafe.Add(a, uint32(l+jM)))
	os = *(*int32)(unsafe.Add(a, uint32(l+fe)))
	o = base.I32_wrap_i64(int64(uint64(pE*base.I64_extend_i32_u(i-os)) >> (uint(lZ) % 64)))
	s = int32(1) << (uint(o) % 32)
	if fc != 0 {
		goto bK
	}
	jT = int32(uint32(o)>>3)&8188 + l + 1084
	ou = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = ou & int32(int64(s)^int64(int32(-1)))
bL:
	if ay&jv != 0 {
		goto bM
	}
	jV = int32(uint32(o)>>3)&8188 + l + 316
	ow = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = ow & int32(int64(s)^int64(int32(-1)))
bN:
	if ay&jx != 0 {
		goto bO
	}
	jX = int32(uint32(o)>>3)&8188 + l + 60
	oy = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = oy & int32(int64(s)^int64(int32(-1)))
bP:
	if ay&jz != 0 {
		goto bQ
	}
	jZ = int32(uint32(o)>>3)&8188 + l + 572
	oA = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = oA & int32(int64(s)^int64(int32(-1)))
bR:
	if ay&jD != 0 {
		goto bS
	}
	j2 = int32(uint32(o)>>3)&8188 + l + 1340
	oF = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = oF & int32(int64(s)^int64(int32(-1)))
	bc = l
	db = o
	fh = s
	j3 = o & 31
bT:
	j4 = int32(uint32(om)>>(uint(av)%32)) & 1
	j5 = int32(uint32(ol)>>(uint(av)%32)) << 1 & 2
	if ay&jF != 0 {
		goto bU
	}
	j9 = fh ^ -1
	ka = int32(uint32(db)>>3)&8188 + bc + 1596
	oK = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = j9 & oK
	fk = bc
	fl = j3
	kb = db
	fm = j9
bV:
	fn = j4 | j5
	kc = fk + 2108
	kd = int32(uint32(kb) >> 2)
	ke = kc + kd&16376
	oL = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = int32(int64(oL&fm) | int64(j4<<(uint(fl)%32)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kf
	kg = kc + (kd|4)&16380
	oM = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = oM & fm
	*(*int32)(unsafe.Add(a, uint32(kg))) = int32(int64(kh) | int64(int32(uint32(j5)>>1)<<(uint(fl)%32)))
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	oN = base.B2i32(dc&256 == 0)
	if dc&256 == 0 {
		kv = j
		kw = fk
		kx = oN
		dw = dc
		ky = kh
		kz = az
		kA = H
		kB = kf
		fC = i
		kC = fc
		dx = fn
		kD = C
		kE = jG
		goto aM
	}
	if fn == 3 {
		goto bW
	}
	fo = 0
bX:
	oO = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = oO
	ki = dc
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = fo | bd&-33
	kj = base.B2i32(fp == bd)
	if kj == 0 {
		goto bZ
	}
	kl = kj
	km = ki
	kn = fp
b0:
	oQ = *(*int32)(unsafe.Add(a, uint32(az)))
	dy = j
	D = oQ
	kJ = kl
	kK = km
	be = kn
	V = az
	fE = H
	kL = fo
	dz = i
	fF = fc
	fG = fn
	fH = C
	fI = jG
	goto aP
u:
	f5 = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = f5
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(K))) = f5
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = e9
	dd = t + 20
	fr = H
	aB = ko
	de = kp
	goto ay
bx:
	jl = jj
	goto by
bz:
	jm = 1188
	goto bB
bC:
	da = J
	goto bD
bE:
	fb = jH
	goto bF
bG:
	on = *(*int32)(unsafe.Add(a, uint32(c9)))
	jK = on&-66584577 | fb<<19
	goto bH
bI:
	base.MemoryFill(m, g, int32(0), J)
	goto bJ
bK:
	jS = int32(uint32(o)>>3)&8188 + l + 1084
	ot = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = int32(int64(ot) | int64(s))
	goto bL
bM:
	jU = int32(uint32(o)>>3)&8188 + l + 316
	ov = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = int32(int64(ov) | int64(s))
	goto bN
bO:
	jW = int32(uint32(o)>>3)&8188 + l + 60
	ox = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = int32(int64(ox) | int64(s))
	goto bP
bQ:
	jY = int32(uint32(o)>>3)&8188 + l + 572
	oz = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = int32(int64(oz) | int64(s))
	goto bR
bS:
	j0 = l + 28
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	oC = oB | 16
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(oC)
	j1 = l + int32(uint32(o)>>3)&8188 + 1340
	oD = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = int32(int64(s) | int64(oD))
	ff = *(*int32)(unsafe.Add(a, uint32(az)))
	pF = *(*int64)(unsafe.Add(a, uint32(ff+8)))
	oE = *(*int32)(unsafe.Add(a, uint32(ff+4)))
	fg = base.I32_wrap_i64(int64(uint64(pF*base.I64_extend_i32_u(i-oE)) >> 48))
	bc = ff
	db = fg
	fh = int32(1) << (uint(fg) % 32)
	j3 = fg & 31
	goto bT
bU:
	j6 = bc + 28
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	j7 = 8
	oH = oG | j7
	*(*uint8)(unsafe.Add(a, uint32(j6))) = uint8(oH)
	j8 = bc + int32(uint32(db)>>3)&8188 + 1596
	oI = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = fh | oI
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	pG = *(*int64)(unsafe.Add(a, uint32(fi+j7)))
	oJ = *(*int32)(unsafe.Add(a, uint32(fi+4)))
	fj = base.I32_wrap_i64(int64(uint64(pG*base.I64_extend_i32_u(i-oJ)) >> 48))
	fk = fi
	fl = fj & 31
	kb = fj
	fm = base.I32_rotl(int32(-2), fj)
	goto bV
bW:
	fo = 32
	goto bX
bZ:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	kk = base.B2i32(aA == bd)
	if aA == bd {
		goto b1
	}
	fq = aA
b2:
	*(*int32)(unsafe.Add(a, uint32(i))) = fq
	oP = base.B2i32(kk == 0)
	if kk == 0 {
		bd = aA
		ki = aA
		goto bY
	}
	kl = oP
	km = aA
	kn = fq
	goto b0
b1:
	fq = fp
	goto b2
az:
	m.StepsLeft = b - 1
	Fn4677(m, j, p, dd)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		dI = j
		dJ = dd
		dK = p
		dL = G
		dM = U
		dN = at
		dO = fr
		dP = au
		dQ = aB
		dR = de
		dS = C
		dT = 2
		goto e
	}
	goto aA
aB:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(df+20))))
	if oU != 0 {
		goto b3
	}
	fs = de
b4:
	kr = 52
	ks = *(*int32)(unsafe.Add(a, uint32(df+kr)))
	if ks != at {
		goto b5
	}
	aC = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(U))) = aC
	kt = *(*int32)(unsafe.Add(a, uint32(au)))
	ku = base.B2i32(kt != aC)
	if kt != aC {
		e9 = aC
		jh = ku
		fa = aB
		ji = fs
		goto aw
	}
	dg = aC
	dh = ku
	di = fs
	goto aC
b3:
	kq = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(df+40))) = kq
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	fs = kq
	goto b4
b5:
	aC = ks - kr
	goto b6
aD:
	oW = base.B2i32(p == q)
	if p == q {
		bf = j
		bg = dg
		bh = G
		bi = U
		bj = at
		bk = g
		bl = K
		bm = dh
		bn = au
		bo = aB
		bp = di
		bq = u
		aH = t
		br = q
		dG = cJ
		bs = L
		bt = N
		bu = P
		bv = C
		bw = O
		bx = aR
		by = ak
		bz = aS
		bA = cK
		bB = aT
		bC = aU
		bD = cL
		bE = cM
		bF = cN
		bG = cO
		bH = cP
		bI = cQ
		bJ = cR
		bK = cS
		bL = cT
		bM = cU
		bN = cV
		bO = cW
		bP = cX
		bQ = al
		bR = aV
		bS = aW
		bT = aX
		bU = aY
		bV = am
		bW = v
		goto i
	}
	X = j
	Y = dg
	aG = oW
	Z = G
	aa = U
	ab = at
	ac = dh
	ad = au
	ae = aB
	af = di
	ag = u
	ah = C
	ai = v
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dj
	dk = t + 16
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4006(m, 16958385, dk)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		dI = dk
		dJ = ft
		dK = fu
		dL = fv
		dM = fw
		dN = fx
		dO = dj
		dP = fy
		dQ = fz
		dR = fA
		dS = fB
		dT = 3
		goto e
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	o2 = base.B2i32(dn != q)
	if dn != q {
		X = dl
		Y = dm
		aG = o2
		Z = do
		aa = dp
		ab = dq
		ac = dr
		ad = ds
		ae = dt
		af = du
		ag = u
		ah = dv
		ai = v
		goto c
	}
	bf = dl
	bg = dm
	bh = do
	bi = dp
	bj = dq
	bk = g
	bl = K
	bm = dr
	bn = ds
	bo = dt
	bp = du
	bq = u
	aH = t
	br = q
	dG = cJ
	bs = L
	bt = N
	bu = P
	bv = dv
	bw = O
	bx = aR
	by = ak
	bz = aS
	bA = cK
	bB = aT
	bC = aU
	bD = cL
	bE = cM
	bF = cN
	bG = cO
	bH = cP
	bI = cQ
	bJ = cR
	bK = cS
	bL = cT
	bM = cU
	bN = cV
	bO = cW
	bP = cX
	bQ = al
	bR = aV
	bS = aW
	bT = aX
	bU = aY
	bV = am
	bW = v
	goto i
aN:
	kF = dw & -289
	o4 = base.B2i32(dx == 3)
	if dx == 3 {
		goto b7
	}
	fD = kF
b8:
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	kG = fD
	kH = o4
	kI = kF
	goto aO
b7:
	fD = dw | 32
	goto b8
aQ:
	if fI != 0 {
		dA = D
		aD = be
		goto j
	}
	if fG != 3 {
		dA = D
		aD = be
		goto j
	}
	if fF != 0 {
		dA = D
		aD = be
		goto j
	}
	kM = D + 28
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	o7 = o6 | 2
	*(*uint8)(unsafe.Add(a, uint32(kM))) = uint8(o7)
	pH = *(*int64)(unsafe.Add(a, uint32(D+8)))
	o8 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	kN = base.I32_wrap_i64(int64(uint64(pH*base.I64_extend_i32_u(dz-o8)) >> 48))
	kO = D + int32(uint32(kN)>>3)&8188 + 1084
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = int32(int64(kP) | int64(int32(1)<<(uint(kN)%32)))
	o9 = *(*int32)(unsafe.Add(a, uint32(V)))
	dA = o9
	aD = kP
j:
	*(*int64)(unsafe.Add(a, uint32(g))) = 42949672990
	*(*int32)(unsafe.Add(a, uint32(g+8))) = dz
	kQ = 32
	pa = *(*int32)(unsafe.Add(a, uint32(dA+kQ)))
	kR = 16
	kS = pa + kR
	pb = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = 1
	*(*int32)(unsafe.Add(a, uint32(kS))) = pb + kT
	W = *(*int32)(unsafe.Add(a, uint32(fH)))
	pc = *(*int32)(unsafe.Add(a, uint32(W+kQ)))
	kU = pc + 20
	pd = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = pd + kT
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(dy+kR))))
	if dB&256 == 0 {
		aE = aD
		aF = V
		goto d
	}
	pe = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if pe != 0 {
		goto b9
	}
	if dB&64 == 0 {
		aE = aD
		aF = V
		goto d
	}
ca:
	pI = *(*int64)(unsafe.Add(a, uint32(W+8)))
	pg = *(*int32)(unsafe.Add(a, uint32(W+4)))
	kX = base.I32_wrap_i64(int64(uint64(pI*base.I64_extend_i32_u(g-pg)) >> 48))
	dC = int32(1) << (uint(kX) % 32)
	kY = W + int32(uint32(kX)>>3)&8188 + 1852
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	fJ = dC & kZ
	if fJ != 0 {
		aE = dC
		aF = fJ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(kY))) = int32(int64(kZ) | int64(dC))
	k0 = W + 24
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(k0))))
	pi = ph + 1
	*(*uint16)(unsafe.Add(a, uint32(k0))) = uint16(pi)
	aE = dC
	aF = fJ
d:
	fK = fE + 20
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	k1 = pj - 1
	*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(k1)
	k2 = fK
	k3 = k1
	k4 = W
	k5 = aE
	k6 = aF
	goto aR
b9:
	if dB&64 == 0 {
		aE = aD
		aF = V
		goto d
	}
	pf = *(*int32)(unsafe.Add(a, uint32(W+36)))
	kV = base.B2i32(pf != dy)
	kW = 0
	if kV&base.B2i32(dB&128 == kW) == kW {
		goto ca
	}
	aE = kV
	aF = V
	goto d
aS:
	k7 = g + am
	fL = int32(uint32(P) >> 1)
	if fL != 0 {
		j = X
		eN = Y
		iB = aG
		eO = Z
		eP = aa
		x = ab
		g = k7
		aZ = ac
		E = ad
		y = ae
		z = af
		u = ag
		P = fL
		A = ah
		v = ai
		goto S
	}
	k8 = k7
	k9 = fL
	goto aT
aV:
	la = L + aY
	dD = N + 1
	pm = base.B2i32(al != dD)
	if al != dD {
		ew = fM
		iu = fN
		iv = pm
		ex = fO
		iw = fP
		ey = fQ
		ez = fR
		eA = fS
		eB = fT
		eC = fU
		eD = fV
		eE = fW
		L = la
		N = dD
		ix = fX
		eF = fY
		eG = fZ
		eH = f0
		goto N
	}
	lb = la
	lc = dD
	goto aW
aX:
	po = *(*int32)(unsafe.Add(a, uint32(aS)))
	ld = po
	goto aY
a0:
	f3 = 56
	dF = *(*int32)(unsafe.Add(a, uint32(f1+f3)))
	pq = base.B2i32(dE+f3 == dF)
	if dE+f3 == dF {
		goto cb
	}
	lV = dF - 52
cc:
	*(*int32)(unsafe.Add(a, uint32(f2))) = lV
	lW = dF
	lX = pq
	goto a1
cb:
	lV = 0
	goto cc
a2:
	dH = dG + 1
	lY = base.B2i32(dH == 5)
	if dH == 5 {
		d7 = bf
		hA = bg
		hB = lY
		hC = bh
		hD = bi
		hE = bj
		hF = bk
		hG = bl
		hH = bm
		hI = bn
		hJ = bo
		hK = bp
		hL = bq
		b2 = aH
		hM = br
		hN = dH
		hO = bs
		hP = bt
		hQ = bu
		hR = bv
		hS = bw
		hT = bx
		hU = by
		hV = bz
		d8 = bA
		hW = bB
		hX = bC
		d9 = bD
		ea = bE
		eb = bF
		ec = bG
		ed = bH
		ee = bI
		ef = bJ
		eg = bK
		eh = bL
		ei = bM
		ej = bN
		ek = bO
		el = bP
		hY = bQ
		hZ = bR
		h0 = bS
		h1 = bT
		h2 = bU
		h3 = bV
		h4 = bW
		goto D
	}
	b3 = bf
	id = bg
	ie = lY
	b4 = bh
	b5 = bi
	b6 = bj
	b7 = bk
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = bq
	ce = aH
	ig = br
	aP = dH
	cf = bs
	cg = bt
	ch = bu
	ci = bv
	cj = bw
	aQ = bx
	ck = by
	ih = bz
	cl = bA
	cm = bB
	cn = bC
	co = bD
	cp = bE
	cq = bF
	cr = bG
	cs = bH
	ct = bI
	cu = bJ
	cv = bK
	cw = bL
	cx = bM
	cy = bN
	cz = bO
	cA = bP
	er = bQ
	cB = bR
	cC = bS
	cD = bT
	cE = bU
	cF = bV
	cG = bW
	goto G
a3:
	m.G0 = f4 + 48
	goto a4
}
func Fn5466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, gQ, gR, gS, gT, gU, K, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, d, P, aw int32
	var ax, J, co, Y, c, aX, N, eb, ec, ed, bq, ee, br, bs, af, ag int32
	var bt, ah, ab, hh, hi, hj, hk, hl, hm, hn, f, ho, ef, eg, hp, hq int32
	var bu, e, C, D, hr, eh, hs, ei, cp, ht, hu, aY, hv, ej, cq, ek int32
	var el, em, en, eo, cr, ai, aj, as, hw, ep, hx, hy, hz, eq, er, bv int32
	var ak, g, hA, hB, hC, Z, hD, hE, es, et, bw, bx, hF, eu, hG, ev int32
	var hH, hI, ay, hJ, cs, ct, ew, aZ, cu, cv, hK, ex, hL, hM, a0, hN int32
	var ey, cw, ez, eA, eB, cx, by, cy, cz, hO, eC, hP, hQ, a1, hR, eD int32
	var eE, cA, eF, eG, eH, eI, cB, cC, cD, bz, hS, eJ, eK, eL, cE, eM int32
	var cF, eN, eO, eP, bA, cG, a2, E, B, F, G, hT, eQ, hU, hV, az int32
	var hW, cH, eR, bB, eS, eT, bC, aA, O, H, I, hX, hY, hZ, a3, h0 int32
	var eU, eV, h1, h2, cI, bD, cJ, cK, h3, h4, h5, h, h6, h7, eW, eX int32
	var eY, cL, eZ, h8, h9, cM, e0, ia, ib, e1, bE, cN, cO, ic, id, ie int32
	var i, ig, ih, e2, e3, cP, ii, e4, cQ, cR, ij, e5, ik, il, a4, im int32
	var cS, e6, in, e7, bF, T, bG, io, e8, ip, iq, a5, ir, e9, cT, is int32
	var fa, cU, cV, it, fb, iu, iv, al, iw, fc, fd, bH, ix, iy, iz, bI int32
	var iA, fe, iB, iC, a6, iD, cW, ff, fg, fh, fi, bJ, a7, iE, bK, aB int32
	var iF, bL, iG, cX, bM, ac, iH, fj, iI, iJ, at, iK, cY, cZ, bN, U int32
	var bO, iL, bP, iM, fk, iN, iO, a8, iP, c0, fl, fm, fn, fo, c1, c2 int32
	var c3, aC, iQ, fp, iR, iS, aD, iT, c4, bQ, c5, iU, fq, iV, iW, au int32
	var iX, c6, a9, bR, iY, fr, iZ, i0, c7, i1, fs, bS, Q, bT, bU, W int32
	var i2, bV, i3, bW, i4, ft, i5, i6, aE, i7, c8, c9, fu, da, am, db int32
	var i8, fv, i9, ja, aF, jb, dc, fw, dd, de, jc, fx, jd, je, ba, jf int32
	var df, fy, fz, fA, fB, bX, bY, bZ, jg, jh, bb, fC, ji, fD, jj, jk int32
	var aG, jl, dg, dh, b0, an, di, jm, fE, jn, jo, aH, jp, dj, fF, dk int32
	var dl, jq, fG, jr, js, bc, jt, dm, fH, fI, fJ, fK, fL, dn, do, dp int32
	var aI, ju, b1, jv, fM, jw, jx, av, jy, b2, b3, jz, b4, aJ, b5, jA int32
	var fN, jB, jC, aK, jD, dq, fO, dr, ds, jE, fP, jF, jG, fQ, fR, aL int32
	var fS, fT, dt, du, jH, dv, dw, fU, dx, bd, dy, jI, fV, jJ, jK, be int32
	var jL, dz, fW, fX, fY, dA, dB, dC, dD, dE, b6, jM, fZ, aM, aN, aa int32
	var V, bf, jN, b7, jO, b8, jP, b9, jQ, f0, jR, jS, aO, jT, dF, dG int32
	var f1, dH, X, dI, jU, f2, jV, jW, aP, jX, dJ, ca, dK, jY, f3, jZ int32
	var j0, aQ, j1, dL, f4, dM, dN, j2, f5, j3, j4, bg, j5, dO, f6, f7 int32
	var f8, dP, dQ, dR, dS, j6, f9, j7, j8, aR, j9, dT, dU, ga, gb, gc int32
	var cb, cc, dV, ka, cd, kb, gd, ce, bh, kc, ge, kd, ke, aS, kf, dW int32
	var dX, cf, aT, cg, kg, gf, kh, ki, aU, kj, dY, gg, gh, gi, ch, bi int32
	var dZ, ci, kk, kl, bj, gj, km, gk, kn, ko, bk, kp, d0, d1, gl, gm int32
	var gn, gp, gq, gr, gs, gt, kq, gu, gv, gw, gx, cj, bl, bm, ao, ap int32
	var aq, ad, ae, kr, ck, ks, kt, ku, aV, kv, d2, d3, gy, d4, d5, S int32
	var kw, gz, kx, ky, aW, kz, d6, cl, d7, kA, gA, kB, kC, ar, kD, gB int32
	var gC, gD, d8, kE, gE, d9, cm, bn, kF, cn, kG, gF, kH, kI, bo, kJ int32
	var ea, gG, gH, gI, gJ, kK, kL, gK, kM, kN, bp, kO, gL, gM, gN, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var kP, kQ, kR, kS, kT, kU, L, kV, kW, kX int32
	var gO, gP int64
	R = 0
	gQ = m.G1
	if gQ == 2 {
		goto d
	}
	d = l0
	P = l1
	aw = l2
	ax = l3
	J = l4
	co = l5
	Y = l6
	c = l7
	aX = l8
	N = l9
	eb = R
	ec = R
	ed = R
	bq = R
	ee = R
	br = R
	bs = R
	af = R
	ag = R
	bt = R
	ah = R
	ab = R
e:
	hh = m.G1
	if hh == 2 {
		goto f
	}
	f = R
g:
	ho = m.G1
	if ho == 0 {
		goto h
	}
	bu = eb
	e = ec
	C = ed
	D = ee
i:
	hr = m.G1
	if aX != 0 {
		goto j
	}
	eh = 1
k:
	if eh != 0 {
		goto l
	}
	cr = bu
	ai = bq
	aj = br
	as = bs
m:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	hy = m.G1
	if hy == 0 {
		goto p
	}
	bv = aw
	ak = cr
	g = bt
q:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	Z = bv
s:
	hD = m.G1
	if hD == 0 {
		goto t
	}
	bw = ax
	bx = Y
u:
	hF = m.G1
	if J != 0 {
		goto v
	}
	eu = 1
w:
	if eu != 0 {
		goto x
	}
	cx = bw
	by = bx
	cy = ak
	cz = ai
y:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 5) != 0 {
		goto z
	}
	a1 = by
A:
	hR = m.G1
	if hR == 0 {
		goto B
	}
	eG = cx
	eH = cy
	eI = cz
C:
	cB = eG
	cC = a1
	cD = eH
	bz = eI
c:
	hS = m.G1
	if hS == 0 {
		goto D
	}
	bA = cB
	cG = cC
	a2 = cD
	E = as
	B = af
	F = ag
	G = ah
E:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(f == 6) != 0 {
		goto F
	}
	az = bA
G:
	hW = m.G1
	if hW == 0 {
		goto H
	}
	bC = Z
	aA = cG
	O = bz
	H = aj
	I = ab
I:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 7) != 0 {
		goto J
	}
	a3 = bC
K:
	h0 = m.G1
	if h0 == 0 {
		goto L
	}
	bD = a3
	cJ = az
	cK = a2
M:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(f == 8) != 0 {
		goto N
	}
	h = aA
O:
	h6 = m.G1
	if h6 == 0 {
		goto P
	}
	bE = bD
	cN = cJ
	cO = cK
Q:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 9) != 0 {
		goto R
	}
	i = bE
S:
	ig = m.G1
	if ig == 0 {
		goto T
	}
	cQ = cN
	cR = cO
U:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(f == 10) != 0 {
		goto V
	}
	a4 = cR
W:
	im = m.G1
	if im == 0 {
		goto X
	}
	bF = P
	T = cQ
	bG = a4
Y:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(f == 11) != 0 {
		goto Z
	}
	a5 = bG
aa:
	ir = m.G1
	if ir == 0 {
		goto ab
	}
	cU = bF
	cV = a5
ac:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(f == 12) != 0 {
		goto ad
	}
	al = cV
ae:
	iw = m.G1
	if iw == 0 {
		goto af
	}
	bH = cU
ag:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(f == 13) != 0 {
		goto ah
	}
ai:
	iz = m.G1
	if iz == 0 {
		goto aj
	}
	bI = bH
ak:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(f == 14) != 0 {
		goto al
	}
	a6 = N
am:
	iD = m.G1
	if iD == 0 {
		goto an
	}
	fg = bI
	fh = al
ao:
	fi = fg
	bJ = a6
	a7 = fh
ap:
	iE = m.G1
	if iE == 0 {
		goto aq
	}
	bK = fi
	aB = T
ar:
	iF = m.G1
	if iF == 0 {
		goto as
	}
	bL = bK
at:
	iG = m.G1
	if iG == 0 {
		goto au
	}
	bM = bL
	ac = bJ
av:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(f == 15) != 0 {
		goto aw
	}
	at = J
ax:
	iK = m.G1
	if iK == 0 {
		goto ay
	}
	bN = bM
	U = aB
	bO = a7
az:
	iL = m.G1
	if iL == 0 {
		goto aA
	}
	bP = bN
aB:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(f == 16) != 0 {
		goto aC
	}
	a8 = at
aD:
	iP = m.G1
	if iP == 0 {
		goto aE
	}
	fm = bP
	fn = bO
	fo = O
aF:
	c1 = fm
	c2 = a8
	c3 = fn
	aC = fo
aG:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(f == 17) != 0 {
		goto aH
	}
	aD = c2
aI:
	iT = m.G1
	if iT == 0 {
		goto aJ
	}
	bQ = c1
	c5 = c3
aK:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 18) != 0 {
		goto aL
	}
	au = aD
aM:
	iX = m.G1
	if iX == 0 {
		goto aN
	}
	a9 = bQ
	bR = c5
aO:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(f == 19) != 0 {
		goto aP
	}
	c7 = U
aQ:
	i1 = m.G1
	if i1 == 0 {
		fR = a9
		aL = c7
		fS = au
		fT = ac
		dt = bR
		du = aC
		goto aR
	}
	fs = a9
	bS = c7
	Q = au
	bT = ac
	bU = bR
	W = aC
aS:
	i2 = m.G1
	if i2 != 0 {
		goto aT
	}
	bV = base.B2i32(Q == 0)
aU:
	i3 = m.G1
	if i3 == 0 {
		goto aV
	}
	bW = bV
aW:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(f == 20) != 0 {
		goto aX
	}
	aE = bT
aY:
	i7 = m.G1
	if i7 == 0 {
		goto aZ
	}
	da = bW
	am = bS
	db = bU
a0:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(f == 21) != 0 {
		goto a1
	}
	aF = aE
a2:
	jb = m.G1
	if jb == 0 {
		goto a3
	}
	dd = da
	de = db
a4:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 22) != 0 {
		goto a5
	}
	ba = aF
a6:
	jf = m.G1
	if jf == 0 {
		goto a7
	}
	fz = dd
	fA = de
a8:
	fB = fz
	bX = am
	bY = ba
	bZ = fA
a9:
	jg = m.G1
	jh = m.G1
	if jh != 0 {
		goto ba
	}
	bb = W & 4096
bb:
	if bb != 0 {
		goto bc
	}
	fC = 1
bd:
	if fC != 0 {
		goto be
	}
	fL = bb
	dn = bX
	do = bY
	dp = bZ
	aI = W
bf:
	ju = m.G1
	if ju == 0 {
		goto bg
	}
	b1 = fL
bh:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(f == 26) != 0 {
		goto bi
	}
	av = do
bj:
	jy = m.G1
	if jy == 0 {
		goto bk
	}
	b4 = b1
	aJ = dn
	b5 = dp
bl:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 27) != 0 {
		goto bm
	}
	aK = Q
bn:
	jD = m.G1
	if jD == 0 {
		goto bo
	}
	dr = b4
	ds = av
bp:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 28) != 0 {
		goto bq
	}
	fQ = aJ
br:
	fR = dr
	aL = fQ
	fS = aK
	fT = ds
	dt = b5
	du = aI
aR:
	jH = m.G1
	if jH == 0 {
		goto bs
	}
	dx = fR
	bd = fS
	dy = fT
bt:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(f == 29) != 0 {
		goto bu
	}
	be = aL
bv:
	jL = m.G1
	if jL == 0 {
		goto bw
	}
	fX = dx
	fY = dy
bx:
	dA = fX
	dB = be
	dC = bd
	dD = fY
	dE = dt
	b6 = du
by:
	jM = m.G1
	if jM == 0 {
		goto bz
	}
	fZ = dA
	aM = dB
	aN = dC
	aa = dD
	V = dE
	bf = b6
bA:
	jN = m.G1
	if jN != 0 {
		goto bB
	}
	b7 = base.B2i32(aM == 0)
bC:
	jO = m.G1
	if jO == 0 {
		goto bD
	}
	b8 = b7
bE:
	jP = m.G1
	if jP == 0 {
		goto bF
	}
	b9 = b8
bG:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(f == 30) != 0 {
		goto bH
	}
	aO = aN
bI:
	jT = m.G1
	if jT == 0 {
		goto bJ
	}
	dH = b9
	X = aM
	dI = bf
bK:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(f == 31) != 0 {
		goto bL
	}
	aP = aO
bM:
	jX = m.G1
	if jX == 0 {
		goto bN
	}
	ca = dH
	dK = dI
bO:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(f == 32) != 0 {
		goto bP
	}
	aQ = aP
bQ:
	j1 = m.G1
	if j1 == 0 {
		goto bR
	}
	dM = ca
	dN = dK
bS:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(f == 33) != 0 {
		goto bT
	}
	bg = aQ
bU:
	j5 = m.G1
	if j5 == 0 {
		goto bV
	}
	f7 = dM
	f8 = dN
bW:
	dP = f7
	dQ = X
	dR = bg
	dS = f8
bX:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(f == 34) != 0 {
		goto bY
	}
	aR = dQ
bZ:
	j9 = m.G1
	if j9 == 0 {
		goto b0
	}
	gc = dP
	cb = aR
	cc = dR
	dV = dS
b1:
	ka = m.G1
	if ka != 0 {
		goto b2
	}
	cd = base.B2i32(F == 0)
b3:
	kb = m.G1
	if kb == 0 {
		goto b4
	}
	ce = cd
	bh = dV
b5:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(f == 35) != 0 {
		goto b6
	}
	aS = cc
b7:
	kf = m.G1
	if kf == 0 {
		goto b8
	}
	cf = ce
	aT = cb
	cg = aa
b9:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(f == 36) != 0 {
		goto ca
	}
	aU = aS
cb:
	kj = m.G1
	if kj == 0 {
		goto cc
	}
	gi = cf
	ch = aT
	bi = aU
	dZ = cg
	ci = bh
cd:
	kk = m.G1
	kl = m.G1
	if kl != 0 {
		goto ce
	}
	bj = base.B2i32(bi == 0)
cf:
	if bj != 0 {
		goto cg
	}
	gj = 1
ch:
	if gj != 0 {
		goto ci
	}
	gq = bj
	gr = ch
	gs = bi
	gt = ci
cj:
	kq = m.G1
	if kq == 0 {
		goto ck
	}
	gw = gq
	gx = H
cl:
	cj = gw
	bl = gr
	bm = gs
	ao = dZ
	ap = V
	aq = gt
	ad = gx
	ae = I
b:
	kr = m.G1
	if kr != 0 {
		goto cm
	}
	ck = ae | 1
cn:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(f == 38) != 0 {
		goto co
	}
	aV = bl
cp:
	kv = m.G1
	if kv == 0 {
		goto cq
	}
	d4 = ck
	d5 = bm
	S = c
cr:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(f == 39) != 0 {
		goto cs
	}
	aW = aV
ct:
	kz = m.G1
	if kz == 0 {
		goto cu
	}
	cl = d4
	d7 = d5
cv:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(f == 40) != 0 {
		goto cw
	}
	ar = aW
cx:
	kD = m.G1
	if kD == 0 {
		goto cy
	}
	d9 = cl
	cm = d7
	bn = h
cz:
	kF = m.G1
	if kF == 0 {
		goto cA
	}
	cn = d9
cB:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(f == 41) != 0 {
		goto cC
	}
	bo = ar
cD:
	kJ = m.G1
	if kJ == 0 {
		goto cE
	}
	gG = cm
cF:
	gH = cn
	gI = bo
	gJ = gG
cG:
	kK = m.G1
	if kK == 0 {
		goto cH
	}
cI:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(f == 42) != 0 {
		goto cJ
	}
	bp = d
cK:
	kO = m.G1
	if kO == 0 {
		goto cL
	}
cM:
	m.StepsLeft = b
	return
d:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 88
	gU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(K)))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+44))
	g6 = *(*int32)(unsafe.Add(a, uint32(K)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(K)+52))
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+56))
	g9 = *(*int32)(unsafe.Add(a, uint32(K)+60))
	ha = *(*int32)(unsafe.Add(a, uint32(K)+64))
	hb = *(*int32)(unsafe.Add(a, uint32(K)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(K)+72))
	hd = *(*int32)(unsafe.Add(a, uint32(K)+76))
	he = *(*int32)(unsafe.Add(a, uint32(K)+80))
	hf = *(*int32)(unsafe.Add(a, uint32(K)+84))
	hg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = gV
	P = hg
	aw = gW
	ax = gX
	J = gY
	co = gZ
	Y = g0
	c = g1
	aX = g2
	N = g3
	eb = g4
	ec = g5
	ed = g6
	bq = g7
	ee = g8
	br = g9
	bs = ha
	af = hb
	ag = hc
	bt = hd
	ah = he
	ab = hf
	goto e
a:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = A
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+84)) = z
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 88
	m.StepsLeft = b
	return
f:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	f = hn
	goto g
h:
	ef = m.G0
	eg = ef - 288
	m.G0 = eg
	hp = *(*int32)(unsafe.Add(a, uint32(Y)))
	hq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bu = ef
	e = eg
	C = hq
	D = hp
	goto i
j:
	eh = hr
	goto k
l:
	hs = m.G1
	ei = 0
	if base.B2i32(hs == ei)|base.B2i32(f == ei) != 0 {
		goto cN
	}
	aY = bq
cO:
	hv = m.G1
	if hv == 0 {
		goto cP
	}
	em = bu
	en = br
	eo = bs
cQ:
	cr = em
	ai = aY
	aj = en
	as = eo
	goto m
cN:
	cp = 0
	m.StepsLeft = b - 1
	ht = Fn5407(m, d, D, C, 14, cp, cp)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		j = P
		k = aw
		l = ax
		n = J
		o = Y
		p = c
		q = N
		r = bu
		s = bq
		t = br
		u = bs
		v = af
		w = ag
		x = bt
		y = ah
		z = ab
		A = cp
		goto a
	}
	aY = ht
	goto cO
cP:
	ej = aY + 8
	cq = c + 12
	ek = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	*(*int32)(unsafe.Add(a, uint32(cq))) = aY
	el = ek + 4
	*(*int32)(unsafe.Add(a, uint32(el))) = aY
	em = el
	en = ej
	eo = cq
	goto cQ
n:
	m.StepsLeft = b - 1
	Fn5437(m, d, aw, c, 0, N)
	a = m.M
	b = m.StepsLeft
	ep = 1
	hx = m.G1
	if hx == ep {
		j = P
		k = aw
		l = ax
		n = J
		o = Y
		p = c
		q = N
		r = cr
		s = ai
		t = aj
		u = as
		v = af
		w = ag
		x = bt
		y = ah
		z = ab
		A = ep
		goto a
	}
	goto o
p:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if hz == 134 {
		goto cR
	}
	eq = 0
cS:
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = eq
	er = 0
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = er
	bv = e + 284
	ak = e + 280
	g = base.B2i32(J != er)
	goto q
cR:
	eq = 4
	goto cS
r:
	m.StepsLeft = b - 1
	hB = Fn5603(m, ax, J, bv, ak, d, c, N, Y)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		j = P
		k = bv
		l = ax
		n = J
		o = Y
		p = c
		q = N
		r = ak
		s = ai
		t = aj
		u = as
		v = af
		w = ag
		x = g
		y = ah
		z = ab
		A = 2
		goto a
	}
	Z = hB
	goto s
t:
	if J == 0 {
		goto cT
	}
cU:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(e)+284)))
	et = base.B2i32(es&64 == 0)
	if es&64 == 0 {
		cB = et
		cC = Y
		cD = ak
		bz = ai
		goto c
	}
	bw = et
	bx = 54
	goto u
cT:
	hE = base.B2i32(Z <= 0)
	if Z <= 0 {
		cB = hE
		cC = Y
		cD = ak
		bz = ai
		goto c
	}
	goto cU
v:
	eu = hF
	goto w
x:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 3) != 0 {
		goto cV
	}
	ay = bw
cW:
	hJ = m.G1
	if hJ == 0 {
		goto cX
	}
	aZ = bx
	cu = ak
	cv = ai
cY:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 4) != 0 {
		goto cZ
	}
	a0 = ay
c0:
	hN = m.G1
	if hN != 0 {
		goto c1
	}
	ey = a0 + 8
	cw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = cw
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = a0
	ez = ey
	eA = cw
	eB = 9
c2:
	cx = a0
	by = eB
	cy = ez
	cz = eA
	goto y
cV:
	ev = 0
	m.StepsLeft = b - 1
	hH = Fn5407(m, d, D, C, 18, ev, ev)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		j = P
		k = Z
		l = bw
		n = J
		o = bx
		p = c
		q = N
		r = ak
		s = ai
		t = aj
		u = as
		v = af
		w = ag
		x = g
		y = ah
		z = ab
		A = 3
		goto a
	}
	ay = hH
	goto cW
cX:
	cs = c + 12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = ct
	*(*int32)(unsafe.Add(a, uint32(cs))) = ay
	ew = ct + 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ay
	aZ = cs
	cu = ew
	cv = ct
	goto cY
cZ:
	ex = 0
	m.StepsLeft = b - 1
	hL = Fn5407(m, d, D, C, 54, ex, ex)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		j = P
		k = Z
		l = ay
		n = J
		o = aZ
		p = c
		q = N
		r = cu
		s = cv
		t = aj
		u = as
		v = af
		w = ag
		x = g
		y = ah
		z = ab
		A = 4
		goto a
	}
	a0 = hL
	goto c0
c1:
	ez = cu
	eA = cv
	eB = aZ
	goto c2
z:
	eC = 0
	m.StepsLeft = b - 1
	hP = Fn5407(m, d, D, C, by, eC, eC)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		j = P
		k = Z
		l = cx
		n = J
		o = by
		p = c
		q = N
		r = cy
		s = cz
		t = aj
		u = as
		v = af
		w = ag
		x = g
		y = ah
		z = ab
		A = 5
		goto a
	}
	a1 = hP
	goto A
B:
	eD = a1 + 8
	eE = c + 12
	cA = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cA
	*(*int32)(unsafe.Add(a, uint32(eE))) = a1
	eF = cA + 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = a1
	eG = eF
	eH = eD
	eI = cA
	goto C
D:
	eJ = Z + 1
	eK = g + eJ
	eL = 0
	cE = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if cE == eL {
		goto c3
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = eM + eK
	eN = eM
c4:
	eO = 1
	eP = cF << (uint(eO) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = eP | eO
	bA = e + 272
	cG = cF
	a2 = eL
	E = cE
	B = eJ
	F = eN
	G = eP
	goto E
c3:
	cF = eK
	eN = 0
	goto c4
F:
	eQ = 1
	m.StepsLeft = b - 1
	hU = Fn5410(m, d, D, C, 56, eQ, bA)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == eQ {
		j = P
		k = Z
		l = bA
		n = J
		o = cG
		p = c
		q = N
		r = a2
		s = bz
		t = aj
		u = E
		v = B
		w = F
		x = g
		y = G
		z = ab
		A = 6
		goto a
	}
	az = hU
	goto G
H:
	cH = c + 12
	eR = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(az+8))) = eR
	*(*int32)(unsafe.Add(a, uint32(cH))) = az
	*(*int32)(unsafe.Add(a, uint32(eR+4))) = az
	bB = 1
	eS = *(*int32)(unsafe.Add(a, uint32(e)+284))
	eT = eS << (uint(bB) % 32)
	bC = eT&-12290 | bB
	aA = cH
	O = eS
	H = Z<<(uint(bB)%32) | bB
	I = eT
	goto I
J:
	m.StepsLeft = b - 1
	hY = Fn5448(m, d, D, C, 145, H, 0, bC, E)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		j = P
		k = bC
		l = az
		n = J
		o = aA
		p = c
		q = N
		r = a2
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 7
		goto a
	}
	a3 = hY
	goto K
L:
	eU = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = eU
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3
	eV = eU + 4
	*(*int32)(unsafe.Add(a, uint32(eV))) = a3
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if h1&16 != 0 {
		goto c5
	}
	cI = a2
c6:
	bD = cI + 44
	cJ = eV
	cK = cI
	goto M
c5:
	h2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cI = h2
	goto c6
N:
	m.StepsLeft = b - 1
	h4 = Fn5411(m, bD, 36)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		j = P
		k = bD
		l = cJ
		n = J
		o = aA
		p = c
		q = N
		r = cK
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 8
		goto a
	}
	h = h4
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	h7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	eW = h7 + 68
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY
	gO = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h+24))) = gO
	cL = 16
	*(*int64)(unsafe.Add(a, uint32(h+cL))) = gO
	*(*int32)(unsafe.Add(a, uint32(h+12))) = eX
	eZ = h + 32
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	h9 = h8 & 192
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(h9)
	cM = 0
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ia = base.B2i32(e0&cL == cM)
	if e0&cL == cM {
		goto c7
	}
	ib = *(*int32)(unsafe.Add(a, uint32(d+8)))
	e1 = ib
c8:
	bE = e1 + 44
	cN = ia
	cO = eY
	goto Q
c7:
	e1 = cM
	goto c8
R:
	m.StepsLeft = b - 1
	id = Fn5411(m, bE, 36)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		j = P
		k = bE
		l = cN
		n = J
		o = h
		p = c
		q = N
		r = cO
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 9
		goto a
	}
	i = id
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(i))) = 1
	ih = *(*int32)(unsafe.Add(a, uint32(d+8)))
	e2 = ih + 68
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3 + 1
	gP = 4294967295
	*(*int64)(unsafe.Add(a, uint32(i+24))) = gP
	*(*int64)(unsafe.Add(a, uint32(i+16))) = gP
	*(*int32)(unsafe.Add(a, uint32(i+12))) = e3
	cP = i + 32
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	e4 = ii & 192
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(e4)
	cQ = cP
	cR = e4
	goto U
V:
	e5 = 0
	m.StepsLeft = b - 1
	ik = Fn5407(m, d, D, C, 18, e5, e5)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		j = P
		k = i
		l = cQ
		n = J
		o = h
		p = c
		q = N
		r = cR
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 10
		goto a
	}
	a4 = ik
	goto W
X:
	cS = c + 12
	e6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = e6
	*(*int32)(unsafe.Add(a, uint32(cS))) = a4
	*(*int32)(unsafe.Add(a, uint32(e6+4))) = a4
	in = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = h
	if in == 73 {
		goto c9
	}
	e7 = 21
da:
	bF = e7
	T = cS
	bG = e + 256
	goto Y
c9:
	e7 = 15
	goto da
Z:
	e8 = 1
	m.StepsLeft = b - 1
	ip = Fn5410(m, d, D, C, bF, e8, bG)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == e8 {
		j = bF
		k = i
		l = T
		n = J
		o = h
		p = c
		q = N
		r = bG
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 11
		goto a
	}
	a5 = ip
	goto aa
ab:
	e9 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(a5+8))) = e9
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	*(*int32)(unsafe.Add(a, uint32(e9+4))) = a5
	cT = h + 28
	is = *(*int32)(unsafe.Add(a, uint32(cT)))
	fa = is + 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = fa
	cU = fa
	cV = cT
	goto ac
ad:
	fb = 0
	m.StepsLeft = b - 1
	iu = Fn5407(m, d, D, C, 9, fb, fb)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		j = cU
		k = i
		l = T
		n = J
		o = h
		p = c
		q = N
		r = cV
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 12
		goto a
	}
	al = iu
	goto ae
af:
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = fc
	*(*int32)(unsafe.Add(a, uint32(T))) = al
	fd = fc + 4
	*(*int32)(unsafe.Add(a, uint32(fd))) = al
	bH = fd
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5437(m, d, co, c, 0, N)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		j = bH
		k = i
		l = T
		n = J
		o = h
		p = c
		q = N
		r = al
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 13
		goto a
	}
	goto ai
aj:
	if aX != 0 {
		fi = bH
		bJ = N
		a7 = al
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = G + 3
	bI = e + 240
	goto ak
al:
	fe = 1
	m.StepsLeft = b - 1
	iB = Fn5410(m, d, D, C, 60, fe, bI)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == fe {
		j = bI
		k = i
		l = T
		n = J
		o = h
		p = c
		q = N
		r = al
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 14
		goto a
	}
	a6 = iB
	goto am
an:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = cW
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	ff = cW + 4
	*(*int32)(unsafe.Add(a, uint32(ff))) = a6
	fg = ff
	fh = cW
	goto ao
aq:
	bK = base.B2i32(O&1 == 0)
	aB = O & 64
	goto ar
as:
	if bK != 0 {
		fZ = bK
		aM = aB
		aN = J
		aa = bJ
		V = a7
		bf = O
		goto bA
	}
	bL = base.B2i32(aB == 0)
	goto at
au:
	if bL != 0 {
		fs = bL
		bS = aB
		Q = J
		bT = bJ
		bU = a7
		W = O
		goto aS
	}
	if J != 0 {
		goto db
	}
	cX = 5
dc:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = cX
	bM = e + 224
	ac = cX
	goto av
db:
	cX = 7
	goto dc
aw:
	fj = 1
	m.StepsLeft = b - 1
	iI = Fn5410(m, d, D, C, 59, fj, bM)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == fj {
		j = bM
		k = i
		l = aB
		n = J
		o = h
		p = c
		q = ac
		r = a7
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 15
		goto a
	}
	at = iI
	goto ax
ay:
	cY = c + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = cZ
	*(*int32)(unsafe.Add(a, uint32(cY))) = at
	*(*int32)(unsafe.Add(a, uint32(cZ+4))) = at
	bN = O & 4096
	U = cY
	bO = cZ
	goto az
aA:
	if bN != 0 {
		c1 = bN
		c2 = at
		c3 = bO
		aC = O
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 6
	bP = e + 208
	goto aB
aC:
	fk = 1
	m.StepsLeft = b - 1
	iN = Fn5410(m, d, D, C, 53, fk, bP)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == fk {
		j = bP
		k = i
		l = U
		n = at
		o = h
		p = c
		q = ac
		r = bO
		s = O
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 16
		goto a
	}
	a8 = iN
	goto aD
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = c0
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	fl = c0 + 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = a8
	fm = fl
	fn = c0
	fo = O | 4096
	goto aF
aH:
	fp = 0
	m.StepsLeft = b - 1
	iR = Fn5407(m, d, D, C, 57, fp, fp)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		j = c1
		k = i
		l = U
		n = c2
		o = h
		p = c
		q = ac
		r = c3
		s = aC
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 17
		goto a
	}
	aD = iR
	goto aI
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = c4
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	*(*int32)(unsafe.Add(a, uint32(c4+4))) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 3
	bQ = e + 192
	c5 = c4
	goto aK
aL:
	fq = 1
	m.StepsLeft = b - 1
	iV = Fn5410(m, d, D, C, 52, fq, bQ)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == fq {
		j = bQ
		k = i
		l = U
		n = aD
		o = h
		p = c
		q = ac
		r = c5
		s = aC
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 18
		goto a
	}
	au = iV
	goto aM
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = c6
	*(*int32)(unsafe.Add(a, uint32(U))) = au
	*(*int32)(unsafe.Add(a, uint32(c6+4))) = au
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = ac
	a9 = e + 176
	bR = c6
	goto aO
aP:
	fr = 1
	m.StepsLeft = b - 1
	iZ = Fn5410(m, d, D, C, 60, fr, a9)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == fr {
		j = a9
		k = i
		l = U
		n = au
		o = h
		p = c
		q = ac
		r = bR
		s = aC
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 19
		goto a
	}
	c7 = iZ
	goto aQ
aT:
	bV = fs
	goto aU
aV:
	if bV != 0 {
		fB = bV
		bX = bS
		bY = bT
		bZ = bU
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 7
	bW = e + 160
	goto aW
aX:
	ft = 1
	m.StepsLeft = b - 1
	i5 = Fn5410(m, d, D, C, 56, ft, bW)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == ft {
		j = bW
		k = i
		l = bS
		n = Q
		o = h
		p = c
		q = bT
		r = bU
		s = W
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 20
		goto a
	}
	aE = i5
	goto aY
aZ:
	c8 = c + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = c9
	*(*int32)(unsafe.Add(a, uint32(c8))) = aE
	fu = c9 + 4
	*(*int32)(unsafe.Add(a, uint32(fu))) = aE
	da = fu
	am = c8
	db = c9
	goto a0
a1:
	fv = 0
	m.StepsLeft = b - 1
	i9 = Fn5407(m, d, D, C, 57, fv, fv)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		j = da
		k = i
		l = am
		n = Q
		o = h
		p = c
		q = aE
		r = db
		s = W
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 21
		goto a
	}
	aF = i9
	goto a2
a3:
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = dc
	*(*int32)(unsafe.Add(a, uint32(am))) = aF
	fw = dc + 4
	*(*int32)(unsafe.Add(a, uint32(fw))) = aF
	dd = fw
	de = dc
	goto a4
a5:
	fx = 0
	m.StepsLeft = b - 1
	jd = Fn5407(m, d, D, C, 9, fx, fx)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		j = dd
		k = i
		l = am
		n = Q
		o = h
		p = c
		q = aF
		r = de
		s = W
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 22
		goto a
	}
	ba = jd
	goto a6
a7:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = df
	*(*int32)(unsafe.Add(a, uint32(am))) = ba
	fy = df + 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = ba
	fz = fy
	fA = df
	goto a8
ba:
	bb = fB
	goto bb
bc:
	fC = jg
	goto bd
be:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(f == 23) != 0 {
		goto dd
	}
	aG = bY
de:
	jl = m.G1
	if jl == 0 {
		goto df
	}
	b0 = bb
	an = bX
	di = bZ
dg:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(f == 24) != 0 {
		goto dh
	}
	aH = aG
di:
	jp = m.G1
	if jp == 0 {
		goto dj
	}
	dk = b0
	dl = di
dk:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(f == 25) != 0 {
		goto dl
	}
	bc = aH
dm:
	jt = m.G1
	if jt != 0 {
		goto dn
	}
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(bc+8))) = dm
	*(*int32)(unsafe.Add(a, uint32(an))) = bc
	fH = dm + 4
	*(*int32)(unsafe.Add(a, uint32(fH))) = bc
	fI = fH
	fJ = dm
	fK = W | 4096
do:
	fL = fI
	dn = an
	do = bc
	dp = fJ
	aI = fK
	goto bf
dd:
	fD = 0
	m.StepsLeft = b - 1
	jj = Fn5407(m, d, D, C, 57, fD, fD)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		j = bb
		k = i
		l = bX
		n = Q
		o = h
		p = c
		q = bY
		r = bZ
		s = W
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 23
		goto a
	}
	aG = jj
	goto de
df:
	dg = c + 12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = dh
	*(*int32)(unsafe.Add(a, uint32(dg))) = aG
	*(*int32)(unsafe.Add(a, uint32(dh+4))) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 6
	b0 = e + 144
	an = dg
	di = dh
	goto dg
dh:
	fE = 1
	m.StepsLeft = b - 1
	jn = Fn5410(m, d, D, C, 53, fE, b0)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == fE {
		j = b0
		k = i
		l = an
		n = Q
		o = h
		p = c
		q = aG
		r = di
		s = W
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 24
		goto a
	}
	aH = jn
	goto di
dj:
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = dj
	*(*int32)(unsafe.Add(a, uint32(an))) = aH
	fF = dj + 4
	*(*int32)(unsafe.Add(a, uint32(fF))) = aH
	dk = fF
	dl = dj
	goto dk
dl:
	fG = 0
	m.StepsLeft = b - 1
	jr = Fn5407(m, d, D, C, 57, fG, fG)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		j = dk
		k = i
		l = an
		n = Q
		o = h
		p = c
		q = aH
		r = dl
		s = W
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 25
		goto a
	}
	bc = jr
	goto dm
dn:
	fI = dk
	fJ = dl
	fK = W
	goto do
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 3
	b1 = e + 128
	goto bh
bi:
	fM = 1
	m.StepsLeft = b - 1
	jw = Fn5410(m, d, D, C, 52, fM, b1)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == fM {
		j = b1
		k = i
		l = dn
		n = Q
		o = h
		p = c
		q = do
		r = dp
		s = aI
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 26
		goto a
	}
	av = jw
	goto bj
bk:
	b2 = c + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(b2))) = av
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = av
	jz = base.B2i32(Q == 0)
	if Q == 0 {
		dA = jz
		dB = b2
		dC = Q
		dD = av
		dE = b3
		b6 = aI
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 7
	b4 = e + 112
	aJ = b2
	b5 = b3
	goto bl
bm:
	fN = 1
	m.StepsLeft = b - 1
	jB = Fn5410(m, d, D, C, 60, fN, b4)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == fN {
		j = b4
		k = i
		l = aJ
		n = Q
		o = h
		p = c
		q = av
		r = b5
		s = aI
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 27
		goto a
	}
	aK = jB
	goto bn
bo:
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK+8))) = dq
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	fO = dq + 4
	*(*int32)(unsafe.Add(a, uint32(fO))) = aK
	dr = fO
	ds = dq
	goto bp
bq:
	fP = 0
	m.StepsLeft = b - 1
	jF = Fn5407(m, d, D, C, 9, fP, fP)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		j = dr
		k = i
		l = aJ
		n = aK
		o = h
		p = c
		q = ds
		r = b5
		s = aI
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 28
		goto a
	}
	fQ = jF
	goto br
bs:
	dv = c + 12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = dw
	*(*int32)(unsafe.Add(a, uint32(dv))) = aL
	fU = dw + 4
	*(*int32)(unsafe.Add(a, uint32(fU))) = aL
	dx = fU
	bd = dv
	dy = dw
	goto bt
bu:
	fV = 0
	m.StepsLeft = b - 1
	jJ = Fn5407(m, d, D, C, 9, fV, fV)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		j = dx
		k = i
		l = aL
		n = bd
		o = h
		p = c
		q = dy
		r = dt
		s = du
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 29
		goto a
	}
	be = jJ
	goto bv
bw:
	dz = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be+8))) = dz
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	fW = dz + 4
	*(*int32)(unsafe.Add(a, uint32(fW))) = be
	fX = fW
	fY = dz
	goto bx
bz:
	cj = dA
	bl = dB
	bm = dC
	ao = dD
	ap = dE
	aq = b6
	ad = H
	ae = b6 << 1
	goto b
bB:
	b7 = fZ
	goto bC
bD:
	if b7 != 0 {
		gc = b7
		cb = aM
		cc = aN
		dV = bf
		goto b1
	}
	b8 = base.B2i32(aN == 0)
	goto bE
bF:
	if b8 != 0 {
		dP = b8
		dQ = aM
		dR = aN
		dS = bf
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 5
	b9 = e + 96
	goto bG
bH:
	f0 = 1
	m.StepsLeft = b - 1
	jR = Fn5410(m, d, D, C, 59, f0, b9)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == f0 {
		j = b9
		k = i
		l = aM
		n = aN
		o = h
		p = c
		q = aa
		r = V
		s = bf
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 30
		goto a
	}
	aO = jR
	goto bI
bJ:
	dF = c + 12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = dG
	*(*int32)(unsafe.Add(a, uint32(dF))) = aO
	f1 = dG + 4
	*(*int32)(unsafe.Add(a, uint32(f1))) = aO
	dH = f1
	X = dF
	dI = dG
	goto bK
bL:
	f2 = 0
	m.StepsLeft = b - 1
	jV = Fn5407(m, d, D, C, 57, f2, f2)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		j = dH
		k = i
		l = X
		n = aO
		o = h
		p = c
		q = aa
		r = V
		s = dI
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 31
		goto a
	}
	aP = jV
	goto bM
bN:
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = dJ
	*(*int32)(unsafe.Add(a, uint32(X))) = aP
	*(*int32)(unsafe.Add(a, uint32(dJ+4))) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 7
	ca = e + 80
	dK = dJ
	goto bO
bP:
	f3 = 1
	m.StepsLeft = b - 1
	jZ = Fn5410(m, d, D, C, 60, f3, ca)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == f3 {
		j = ca
		k = i
		l = X
		n = aP
		o = h
		p = c
		q = aa
		r = V
		s = dK
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 32
		goto a
	}
	aQ = jZ
	goto bQ
bR:
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = dL
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ
	f4 = dL + 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = aQ
	dM = f4
	dN = dL
	goto bS
bT:
	f5 = 0
	m.StepsLeft = b - 1
	j3 = Fn5407(m, d, D, C, 9, f5, f5)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		j = dM
		k = i
		l = X
		n = aQ
		o = h
		p = c
		q = aa
		r = V
		s = dN
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 33
		goto a
	}
	bg = j3
	goto bU
bV:
	dO = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = dO
	*(*int32)(unsafe.Add(a, uint32(X))) = bg
	f6 = dO + 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = bg
	f7 = f6
	f8 = dO
	goto bW
bY:
	f9 = 0
	m.StepsLeft = b - 1
	j7 = Fn5407(m, d, D, C, 57, f9, f9)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		j = dP
		k = i
		l = dQ
		n = dR
		o = h
		p = c
		q = aa
		r = V
		s = dS
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 34
		goto a
	}
	aR = j7
	goto bZ
b0:
	dT = c + 12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = dU
	*(*int32)(unsafe.Add(a, uint32(dT))) = aR
	*(*int32)(unsafe.Add(a, uint32(dU+4))) = aR
	ga = 1
	gb = B << (uint(ga) % 32)
	cj = gb
	bl = aR
	bm = dT
	ao = aa
	ap = V
	aq = dU
	ad = gb | ga
	ae = I
	goto b
b2:
	cd = gc
	goto b3
b4:
	if cd != 0 {
		gi = cd
		ch = cb
		bi = cc
		dZ = aa
		ci = dV
		goto cd
	}
	gd = (F + g) << 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = gd + 3
	ce = e - -64
	bh = gd
	goto b5
b6:
	ge = 1
	m.StepsLeft = b - 1
	kd = Fn5410(m, d, D, C, 58, ge, ce)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == ge {
		j = ce
		k = i
		l = cb
		n = cc
		o = h
		p = c
		q = aa
		r = V
		s = bh
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 35
		goto a
	}
	aS = kd
	goto b7
b8:
	dW = c + 12
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = dX
	*(*int32)(unsafe.Add(a, uint32(dW))) = aS
	*(*int32)(unsafe.Add(a, uint32(dX+4))) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bh | 1
	cf = e + 48
	aT = dW
	cg = dX
	goto b9
ca:
	gf = 1
	m.StepsLeft = b - 1
	kh = Fn5410(m, d, D, C, 58, gf, cf)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == gf {
		j = cf
		k = i
		l = aT
		n = aS
		o = h
		p = c
		q = cg
		r = V
		s = bh
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 36
		goto a
	}
	aU = kh
	goto cb
cc:
	dY = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = dY
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(dY+4))) = aU
	gg = 1
	gh = B << (uint(gg) % 32)
	cj = gh
	bl = aT
	bm = aU
	ao = cg
	ap = V
	aq = dY
	ad = gh | gg
	ae = I
	goto b
ce:
	bj = gi
	goto cf
cg:
	gj = kk
	goto ch
ci:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(f == 37) != 0 {
		goto dp
	}
	bk = ch
dq:
	kp = m.G1
	if kp == 0 {
		goto dr
	}
	gm = bj
	gn = bi
	gp = ci
ds:
	gq = gm
	gr = bk
	gs = gn
	gt = gp
	goto cj
dp:
	gk = 0
	m.StepsLeft = b - 1
	kn = Fn5407(m, d, D, C, 57, gk, gk)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		j = bj
		k = i
		l = ch
		n = bi
		o = h
		p = c
		q = dZ
		r = V
		s = ci
		t = H
		u = E
		v = B
		w = F
		x = g
		y = G
		z = I
		A = 37
		goto a
	}
	bk = kn
	goto dq
dr:
	d0 = c + 12
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = d1
	*(*int32)(unsafe.Add(a, uint32(d0))) = bk
	gl = d1 + 4
	*(*int32)(unsafe.Add(a, uint32(gl))) = bk
	gm = gl
	gn = d0
	gp = d1
	goto ds
ck:
	gu = 1
	gv = B << (uint(gu) % 32)
	gw = gv
	gx = gv | gu
	goto cl
cm:
	ck = cj
	goto cn
co:
	m.StepsLeft = b - 1
	kt = Fn5448(m, d, D, C, 146, ad, 0, ck, E)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		j = ck
		k = i
		l = bl
		n = bm
		o = h
		p = c
		q = ao
		r = ap
		s = aq
		t = ad
		u = E
		v = B
		w = F
		x = g
		y = G
		z = ae
		A = 38
		goto a
	}
	aV = kt
	goto cp
cq:
	d2 = c + 12
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = d3
	*(*int32)(unsafe.Add(a, uint32(d2))) = aV
	gy = d3 + 4
	*(*int32)(unsafe.Add(a, uint32(gy))) = aV
	d4 = gy
	d5 = d3
	S = d2
	goto cr
cs:
	gz = 0
	m.StepsLeft = b - 1
	kx = Fn5407(m, d, D, C, 9, gz, gz)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		j = d4
		k = i
		l = aV
		n = d5
		o = h
		p = S
		q = ao
		r = ap
		s = aq
		t = ad
		u = E
		v = B
		w = F
		x = g
		y = G
		z = ae
		A = 39
		goto a
	}
	aW = kx
	goto ct
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = d6
	*(*int32)(unsafe.Add(a, uint32(S))) = aW
	*(*int32)(unsafe.Add(a, uint32(d6+4))) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	cl = e + 32
	d7 = d6
	goto cv
cw:
	gA = 1
	m.StepsLeft = b - 1
	kB = Fn5410(m, d, D, C, 23, gA, cl)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == gA {
		j = cl
		k = i
		l = aW
		n = d7
		o = h
		p = S
		q = ao
		r = ap
		s = aq
		t = ad
		u = E
		v = B
		w = F
		x = g
		y = G
		z = ae
		A = 40
		goto a
	}
	ar = kB
	goto cx
cy:
	gB = 8
	gC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ar+gB))) = gC
	gD = 4
	*(*int32)(unsafe.Add(a, uint32(gC+gD))) = ar
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(h+gB))) = ar
	d8 = i + 28
	kE = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = kE + 1
	gE = ar + gD
	*(*int32)(unsafe.Add(a, uint32(gE))) = h
	d9 = gE
	cm = d8
	bn = G + 3
	goto cz
cA:
	if aX != 0 {
		gH = d9
		gI = ar
		gJ = cm
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bn
	cn = e + 16
	goto cB
cC:
	gF = 1
	m.StepsLeft = b - 1
	kH = Fn5410(m, d, D, C, 60, gF, cn)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == gF {
		j = cn
		k = i
		l = ar
		n = cm
		o = bn
		p = S
		q = ao
		r = ap
		s = aq
		t = ad
		u = E
		v = B
		w = F
		x = g
		y = G
		z = ae
		A = 41
		goto a
	}
	bo = kH
	goto cD
cE:
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(bo+8))) = ea
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	*(*int32)(unsafe.Add(a, uint32(ea+4))) = bo
	gG = ea
	goto cF
cH:
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	goto cI
cJ:
	gK = 1
	m.StepsLeft = b - 1
	kM = Fn5410(m, d, D, C, 61, gK, e)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == gK {
		j = gH
		k = i
		l = gI
		n = gJ
		o = bn
		p = S
		q = ao
		r = ap
		s = aq
		t = ad
		u = E
		v = B
		w = F
		x = g
		y = G
		z = ae
		A = 42
		goto a
	}
	bp = kM
	goto cK
cL:
	gL = 8
	gM = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(bp+gL))) = gM
	gN = 4
	*(*int32)(unsafe.Add(a, uint32(gM+gN))) = bp
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(i+gL))) = bp
	*(*int32)(unsafe.Add(a, uint32(bp+gN))) = i
	m.G0 = e + 288
	goto cM
}
func Fn5740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, oN, oO, oP, oQ, oR, a8, oS, oT, oU, oV, oW, ab, ac, iR, fn int32
	var fo, oX, oY, oZ, o0, o1, o2, o3, al, o4, o5, cg, P, o6, iS, o7 int32
	var o8, am, o9, iT, a9, pa, pb, pc, ba, bb, pd, pe, pf, pg, ph, pi int32
	var G, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, ch, iU, iV, ci, e int32
	var cj, fp, D, ck, iW, pt, pu, pv, pw, px, py, pz, g, pA, pB, iX int32
	var iY, iZ, pC, pD, i0, cl, c, f, pE, i1, cm, pF, pG, pH, pI, pJ int32
	var cn, pK, pL, pM, pN, ax, i2, i3, an, pO, pP, pQ, pR, pS, pT, pU int32
	var bc, pV, i4, i5, i6, pW, bd, co, pX, i7, pY, i8, pZ, p0, fq, p1 int32
	var ao, p2, p3, i9, p4, Q, p5, ay, p6, p7, ja, jb, fr, cp, cq, p8 int32
	var cr, fs, ft, p9, qa, qb, jc, qc, jd, qd, je, cs, ct, cu, qe, qf int32
	var qg, cv, cw, cx, cy, cz, qh, qi, qj, qk, ql, qm, cA, qn, qo, qp int32
	var fu, qq, ad, qr, qs, fv, qt, cB, qu, jf, jg, fw, jh, ji, R, E int32
	var jj, fx, fy, qv, cC, qw, qx, jk, qy, fz, qz, qA, qB, jl, cD, ap int32
	var ae, qC, fA, qD, qE, qF, qG, qH, az, qI, qJ, qK, qL, qM, qN, aq int32
	var cE, fB, cF, jm, jn, qO, qP, qQ, qR, qS, qT, qU, jo, qV, qW, jp int32
	var cG, z, qX, jq, jr, qY, js, fC, fD, fE, qZ, jt, q0, q1, fF, q2 int32
	var q3, q4, fG, q5, q6, q7, q8, q9, ra, rb, aA, rc, rd, re, ju, rf int32
	var cH, rg, rh, cI, ri, fH, rj, rk, rl, rm, rn, cJ, ro, rp, rq, rr int32
	var be, jv, jw, cK, rs, rt, ru, rv, rw, rx, ry, cL, rz, rA, jx, bf int32
	var cM, rB, bg, rC, jy, jz, rD, rE, fI, rF, cN, jA, rG, rH, cO, cP int32
	var rI, rJ, jB, rK, jC, cQ, jD, jE, rL, jF, fJ, fK, rM, rN, cR, rO int32
	var rP, rQ, jG, jH, rR, fL, fM, fN, fO, rS, rT, rU, rV, rW, rX, cS int32
	var rY, rZ, r0, jI, r1, cT, r2, cU, aB, fP, jJ, jK, jL, cV, jM, jN int32
	var jO, cW, jP, jQ, jR, cX, jS, af, S, ag, bh, r3, cY, cZ, fQ, fR int32
	var jT, fS, jU, jV, fT, bi, bj, bk, aC, aD, aE, c0, c1, jW, jX, fU int32
	var jY, jZ, j0, c2, c3, r4, r5, j1, fV, j2, j3, j4, j5, j6, j7, bl int32
	var j8, r6, r7, j9, r8, ka, r9, c4, fW, c5, sa, sb, sc, kb, fX, fY int32
	var fZ, sd, se, sf, c6, sg, sh, si, f0, f1, f2, f3, u, f4, sj, sk int32
	var sl, kc, kd, ke, kf, y, bm, bn, kg, H, kh, sm, ki, v, ah, sn int32
	var c7, I, so, f5, sp, sq, sr, ss, st, aF, su, sv, sw, sx, sy, sz int32
	var ar, c8, f6, c9, kj, kk, sA, sB, sC, sD, sE, sF, sG, kl, sH, sI int32
	var km, da, A, sJ, kn, ko, sK, kp, f7, f8, f9, sL, kq, sM, sN, ga int32
	var sO, sP, sQ, gb, sR, sS, sT, sU, sV, sW, sX, aG, sY, sZ, s0, kr int32
	var s1, db, s2, s3, bo, s4, dc, s5, s6, s7, s8, s9, dd, ta, tb, tc int32
	var td, de, gc, gd, ge, te, tf, tg, th, ti, tj, tk, gf, tl, tm, df int32
	var tn, ks, kt, to, tp, bp, tq, tr, ts, tt, gg, gh, gi, tu, tv, ku int32
	var tw, kv, tx, kw, kx, ky, kz, kA, ty, tz, tA, tB, tC, tD, dg, tE int32
	var tF, tG, kB, tH, aH, tI, aI, tJ, tK, tL, tM, tN, bq, tO, tP, tQ int32
	var tR, tS, gj, gk, br, kC, kD, tT, tU, tV, tW, tX, tY, tZ, gl, t0 int32
	var t1, gm, kE, t2, gn, kF, dh, t3, t4, di, t5, kG, kH, t6, t7, gp int32
	var t8, t9, ua, ub, gq, uc, ud, kI, ue, kJ, uf, kK, kL, kM, ug, uh int32
	var ui, uj, uk, ul, bs, um, un, uo, kN, up, dj, uq, ur, dk, us, ut int32
	var uu, uv, uw, bt, ux, uy, uz, uA, uB, bu, gr, kO, kP, dl, uC, uD int32
	var uE, uF, uG, uH, uI, dm, uJ, uK, kQ, bv, dn, uL, bw, uM, kR, kS int32
	var uN, uO, gs, uP, do, kT, uQ, uR, dp, dq, uS, uT, kU, uU, kV, dr int32
	var kW, kX, uV, kY, gt, gu, uW, uX, ds, uY, uZ, u0, kZ, k0, u1, gv int32
	var gw, gx, gy, u2, u3, u4, u5, u6, u7, bx, u8, u9, va, k1, vb, aJ int32
	var vc, vd, gz, k2, k3, k4, ve, k5, gA, gB, gC, gD, vf, gE, aK, s int32
	var w, vg, dt, vh, vi, vj, vk, vl, du, vm, vn, vo, vp, J, gF, k6 int32
	var gG, vq, vr, vs, vt, vu, vv, vw, by, vx, vy, k7, B, vz, k8, k9 int32
	var la, vA, vB, aL, vC, dv, vD, lb, dw, bz, vE, dx, vF, vG, lc, vH int32
	var dy, vI, ld, le, vJ, gH, gI, vK, vL, vM, vN, vO, vP, lf, gJ, vQ int32
	var vR, vS, gK, vT, vU, vV, dz, dA, dB, dC, vW, vX, vY, vZ, v0, v1 int32
	var dD, v2, v3, v4, v5, v6, dE, v7, v8, v9, gL, wa, wb, bA, lg, wc int32
	var wd, we, lh, wf, li, wg, dF, as, wh, gM, wi, wj, wk, wl, wm, bB int32
	var wn, wo, wp, wq, wr, bC, gN, lj, lk, dG, ws, wt, wu, wv, ww, wx int32
	var wy, dH, wz, wA, ll, bD, dI, wB, bE, wC, lm, ln, wD, wE, gO, wF int32
	var dJ, lo, wG, wH, dK, dL, wI, wJ, lp, wK, lq, dM, lr, ls, wL, lt int32
	var gP, gQ, wM, wN, dN, wO, wP, wQ, lu, lv, wR, gR, gS, gT, gU, wS int32
	var wT, wU, wV, wW, wX, bF, wY, wZ, w0, lw, w1, x, w2, w3, bG, lx int32
	var w4, w5, w6, ly, w7, gV, w8, dO, w9, xa, xb, xc, xd, dP, xe, xf int32
	var xg, xh, K, gW, lz, gX, xi, xj, xk, xl, xm, xn, xo, bH, xp, xq int32
	var lA, C, xr, lB, lC, lD, xs, xt, aM, xu, dQ, xv, lE, dR, bI, xw int32
	var dS, xx, xy, lF, xz, dT, xA, lG, lH, xB, gY, gZ, xC, xD, xE, xF int32
	var xG, xH, lI, g0, xI, xJ, xK, g1, xL, xM, xN, dU, dV, dW, dX, xO int32
	var xP, xQ, xR, xS, xT, dY, xU, xV, xW, xX, xY, g2, aN, xZ, dZ, x0 int32
	var lJ, x1, x2, x3, x4, x5, d0, x6, x7, x8, x9, g3, g4, g5, lK, ya int32
	var yb, yc, yd, ye, yf, yg, lL, yh, yi, aO, g6, d1, d2, yj, lM, lN int32
	var yk, yl, d3, ym, lO, yn, lP, yo, yp, yq, yr, ys, yt, d4, yu, yv int32
	var yw, lQ, yx, d5, yy, lR, g7, L, g8, yz, lS, T, lT, g9, yA, yB int32
	var d6, aP, yC, lU, yD, yE, yF, yG, yH, d7, yI, yJ, yK, yL, ha, hb int32
	var hc, lV, yM, yN, yO, yP, yQ, yR, yS, lW, yT, yU, aQ, hd, d8, d9 int32
	var yV, lX, lY, yW, yX, ea, yY, lZ, yZ, l2, y0, y1, y2, y3, y4, y5 int32
	var eb, y6, y7, y8, l3, y9, bJ, za, l4, l5, l6, he, zb, l7, ec, ed int32
	var zc, bK, zd, l8, ze, zf, zg, zh, zi, ee, zj, zk, zl, zm, hf, hg int32
	var hh, l9, zn, zo, zp, zq, zr, zs, zt, ma, zu, zv, aR, hi, ef, eg int32
	var zw, mb, mc, zx, zy, eh, zz, md, zA, me, zB, zC, zD, zE, zF, zG int32
	var ei, zH, zI, zJ, mf, zK, ej, zL, mg, zM, mh, N, U, V, W, zN int32
	var zO, zP, zQ, zR, zS, zT, ek, zU, el, zV, zW, zX, zY, zZ, em, z0 int32
	var z1, z2, z3, bL, mi, mj, en, z4, z5, z6, z7, z8, z9, Aa, eo, Ab int32
	var Ac, mk, ep, bM, Ad, bN, Ae, ml, mm, Af, Ag, hj, Ah, eq, mn, Ai int32
	var Aj, er, es, Ak, Al, mo, Am, mp, et, mq, mr, An, ms, hk, hl, Ao int32
	var Ap, eu, Aq, Ar, As, mt, mu, At, hm, hn, ho, hp, Au, Av, Aw, Ax int32
	var Ay, Az, ev, AA, AB, AC, mv, AD, mw, at, aS, aT, ew, aU, aV, aW int32
	var aX, AE, bO, AF, AG, AH, AI, AJ, AK, mx, AL, AM, d, my, AN, AO int32
	var AP, AQ, AR, AS, AT, mz, AU, AV, mA, bP, mB, AW, AX, AY, mC, AZ int32
	var mD, X, bQ, hq, mE, hr, mF, hs, mG, ht, mH, hu, mI, mJ, hv, mK int32
	var hw, mL, ai, Y, aj, bR, A0, ex, ey, hx, hy, mM, hz, mN, mO, hA int32
	var bS, bT, bU, aY, aZ, a0, ez, eA, mP, mQ, hB, mR, mS, mT, eB, eC int32
	var A1, A2, A3, mU, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, mV, Be int32
	var Bf, Bg, mW, Bh, hC, Bi, Bj, eD, eE, Bk, Bl, Bm, mX, hD, hE, eF int32
	var hF, eG, hG, hH, hI, Bn, eH, Bo, hJ, Bp, Bq, Br, Bs, Bt, hK, Bu int32
	var Bv, Bw, eI, hL, mY, Bx, By, Bz, BA, BB, BC, BD, mZ, BE, BF, a1 int32
	var BG, m0, BH, BI, hM, BJ, BK, BL, BM, BN, BO, BP, hN, BQ, BR, BS int32
	var m1, BT, hO, BU, BV, m2, m3, m4, m5, m6, m7, hP, m8, m9, BW, BX int32
	var hQ, hR, BY, BZ, B0, h, i, j, k, l, n, o, p, q, r, B1 int32
	var B2, B3, B4, B5, B6, O, B7, B8, B9, na, nb, Ca, hS, nc, hT, nd int32
	var ne, nf, ng, nh, Cb, a2, a3, F, eJ, hU, bV, bW, hV, Cc, Cd, Ce int32
	var Cf, Cg, Ch, hW, Ci, Cj, Ck, ni, hX, nj, Cl, Cm, Cn, Co, Cp, Cq int32
	var Cr, nk, Cs, Ct, nl, hY, nm, nn, no, Cu, hZ, np, Cv, eK, Cw, h0 int32
	var eL, Cx, nq, Cy, nr, Cz, h1, CA, ns, au, bX, CB, nt, CC, CD, eM int32
	var CE, nu, CF, CG, Z, eN, eO, h2, CH, nv, CI, nw, nx, CJ, CK, CL int32
	var ny, nz, CM, CN, CO, CP, CQ, CR, CS, CT, h3, CU, CV, CW, CX, CY int32
	var nA, CZ, C0, nB, nC, nD, C1, C2, nE, ak, h4, bY, C3, av, C4, C5 int32
	var C6, C7, C8, eP, C9, Da, Db, Dc, bZ, nF, nG, nH, Dd, De, Df, Dg int32
	var Dh, Di, Dj, eQ, Dk, Dl, h5, nI, nJ, nK, eR, b0, nL, eS, nM, Dm int32
	var h6, h7, nN, nO, eT, h8, nP, h9, eU, a4, Dn, Do, nQ, b1, ia, a5 int32
	var Dp, Dq, nR, ib, Dr, nS, nT, Ds, Dt, Du, Dv, Dw, ic, Dx, Dy, Dz int32
	var b2, eV, nU, DA, DB, DC, DD, DE, DF, DG, eW, DH, DI, id, eX, DJ int32
	var nV, DK, DL, eY, DM, DN, eZ, DO, DP, nW, DQ, ie, DR, nX, DS, DT int32
	var ig, ih, ii, ij, DU, DV, DW, DX, DY, DZ, ik, D0, D1, D2, D3, D4 int32
	var e0, D5, D6, D7, D8, D9, Ea, nY, Eb, Ec, nZ, n0, Ed, Ee, Ef, Eg int32
	var Eh, Ei, Ej, n1, Ek, El, il, e1, a6, n2, Em, En, aa, Eo, e2, Ep int32
	var e3, Eq, n3, e4, Er, im, a7, n4, n5, n6, n7, in, n8, n9, oa, io int32
	var ob, oc, Es, b3, ip, iq, e5, ir, Et, od, oe, Eu, Ev, Ew, Ex, Ey int32
	var is, Ez, EA, EB, b4, e6, of, EC, ED, EE, EF, EG, EH, EI, e7, EJ int32
	var EK, it, e8, EL, og, EM, EN, e9, EO, EP, fa, EQ, ER, oh, ES, iu int32
	var ET, oi, EU, EV, iv, iw, ix, iy, EW, EX, EY, EZ, E0, E1, iz, E2 int32
	var E3, E4, E5, E6, oj, E7, E8, E9, Fa, Fb, Fc, Fd, ok, Fe, Ff, Fg int32
	var ol, om, Fh, iA, Fi, Fj, Fk, iB, iC, iD, Fl, Fm, Fn, Fo, Fp, Fq int32
	var fb, Fr, Fs, Ft, on, Fu, iE, Fv, Fw, oo, iF, op, oq, Fx, Fy, Fz int32
	var FA, FB, FC, FD, FE, iG, FF, FG, FH, FI, FJ, FK, FL, or, FM, FN int32
	var os, ot, ou, aw, ov, ow, FO, ox, fc, FP, FQ, FR, FS, FT, fd, FU int32
	var FV, FW, FX, b5, oy, oz, fe, FY, FZ, F0, F1, F2, F3, F4, ff, F5 int32
	var F6, oA, fg, b6, F7, b7, F8, oB, oC, F9, Ga, iH, Gb, fh, oD, Gc int32
	var Gd, fi, fj, Ge, Gf, oE, Gg, oF, fk, oG, oH, Gh, oI, oJ, iI, Gi int32
	var Gj, iJ, Gk, Gl, Gm, Gn, iK, iL, iM, iN, Go, Gp, Gq, Gr, Gs, Gt int32
	var fl, Gu, Gv, Gw, Gx, Gy, Gz, iO, GA, oK, iP, iQ, oL, GB, b8, GC int32
	var GD, fm, GE, GF, GG, GH, GI, GJ, oM, GK, GL, GM, GN, GO, GP, GQ int32
	var b9, ca, cb, cc, cd, ce, GR, GS, GT, GU, GV, GW, cf, GX, GY, GZ int32
	var G3, G4, G5, G6, G7, G8, G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi int64
	var Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx int64
	_, _, _, _, _, _, _, _, _ = r5, sl, zO, zR, A2, Dm, Dq, En, Gl
	t = 0
	oN = m.G1
	if oN == 2 {
		goto an
	}
	ab = l0
	ac = l1
	iR = t
	fn = t
	fo = t
ao:
	oX = m.G1
	if oX == 2 {
		goto ap
	}
	al = t
aq:
	o4 = m.G1
	if o4 == 0 {
		goto ar
	}
	P = iR
as:
	o6 = m.G1
	iS = 0
	if base.B2i32(o6 == iS)|base.B2i32(al == iS) != 0 {
		goto at
	}
	am = fn
au:
	o9 = m.G1
	if o9 == 0 {
		goto av
	}
	a9 = fo
aw:
	pa = m.G1
	if pa == 0 {
		goto ax
	}
	ba = am
	bb = a9
ay:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(al == 1) != 0 {
		goto az
	}
	hS = ab
	nc = ac
	hT = P
	nd = ba
	ne = t
	nf = bb
	ng = al
	nh = t
aA:
	Cb = m.G1
	if Cb == 0 {
		goto aB
	}
aC:
	a2 = hS
	a3 = nc
	F = hT
	eJ = nd
	hU = ne
	bV = nf
	bW = ng
	hV = nh
H:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(bW == 2) != 0 {
		goto aD
	}
aE:
	CY = m.G1
	if CY == 0 {
		goto aF
	}
	ak = a2
	h4 = a3
	bY = eJ
aG:
	C3 = m.G1
	if base.B2i32(C3 == 0)|base.B2i32(bW == 3) != 0 {
		goto aH
	}
	iE = ak
aI:
	Fv = m.G1
	Fw = m.G1
	if Fw != 0 {
		goto aJ
	}
	oo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iF = oo
	op = base.B2i32(oo == 0)
aK:
	if op != 0 {
		goto aL
	}
	oq = 1
aM:
	if oq != 0 {
		goto aN
	}
aO:
	GQ = m.G1
	if GQ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 20
	oR = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(a8)))
	oT = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	oV = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ab = oS
	ac = oW
	iR = oT
	fn = oU
	fo = oV
	goto ao
d:
	GR = m.G2
	GS = *(*int32)(unsafe.Add(a, uint32(GR)))
	*(*int32)(unsafe.Add(a, uint32(GS))) = ce
	GT = m.G2
	GU = m.G2
	GV = *(*int32)(unsafe.Add(a, uint32(GU)))
	*(*int32)(unsafe.Add(a, uint32(GT))) = GV + 4
	GW = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = b9
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = cd
	GX = m.G2
	GY = m.G2
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(GX))) = GZ + 20
	m.StepsLeft = b
	return 0
ap:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	al = o3
	goto aq
ar:
	o5 = m.G0
	cg = o5 - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = ab
	P = cg
	goto as
at:
	m.StepsLeft = b - 1
	o7 = Fn3348(m)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		b9 = ab
		ca = ac
		cb = P
		cc = fn
		cd = fo
		ce = 0
		goto d
	}
	am = o7
	goto au
av:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = iT
	a9 = base.B2i32(am == iT)
	goto aw
ax:
	if a9 != 0 {
		a2 = ab
		a3 = ac
		F = P
		eJ = am
		hU = t
		bV = a9
		bW = al
		hV = t
		goto H
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if pb != 1 {
		a2 = ab
		a3 = ac
		F = P
		eJ = am
		hU = t
		bV = a9
		bW = al
		hV = t
		goto H
	}
	pc = *(*int32)(unsafe.Add(a, uint32(am)))
	ba = pc
	bb = P + 4
	goto ay
az:
	pe = m.G1
	if pe == 2 {
		goto aQ
	}
	ch = ba
	iU = t
	iV = t
	ci = t
	e = bb
	cj = t
	fp = t
	D = ab
	ck = t
	iW = t
aR:
	pt = m.G1
	if pt == 2 {
		goto aS
	}
	g = t
aT:
	pA = m.G1
	if pA == 0 {
		goto aU
	}
	cl = iU
	c = iV
	f = iW
aV:
	pE = m.G1
	i1 = 0
	if base.B2i32(pE == i1)|base.B2i32(g == i1) != 0 {
		goto aW
	}
	ad = fp
aX:
	qr = m.G1
	if qr == 0 {
		goto aY
	}
	fv = ch
aZ:
	qt = m.G1
	if qt == 0 {
		goto a0
	}
	jh = fv
	ji = cl
	R = cj
a1:
	E = jh
	jj = ji
	fx = ci
	fy = ck
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qv = m.G1
	if qv != 0 {
		goto a3
	}
	cC = c + 4384
a4:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(g == 1) != 0 {
		goto a5
	}
	fz = cC
a6:
	qz = m.G1
	if qz == 0 {
		goto a7
	}
	cD = fz
	ap = fx
	ae = fy
a8:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(g == 2) != 0 {
		goto a9
	}
	cH = cD
ba:
	rg = m.G1
	if rg == 0 {
		goto bb
	}
	cI = cH
bc:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(g == 3) != 0 {
		goto bd
	}
	cT = cI
be:
	r2 = m.G1
	if r2 == 0 {
		goto bf
	}
	j7 = E
	bl = cT
	j8 = ap
bg:
	r6 = m.G1
	if r6 == 0 {
		goto bh
	}
	c4 = j7
	fW = j8
	c5 = D
bi:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(g == 4) != 0 {
		goto bj
	}
bk:
	sc = m.G1
	if sc == 0 {
		goto bl
	}
	kb = c4
	fX = bl
	fY = fW
	fZ = c5
bm:
	sd = m.G1
	if sd == 0 {
		goto bn
	}
	c6 = kb
bo:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(g == 5) != 0 {
		goto bp
	}
bq:
	si = m.G1
	if si == 0 {
		goto br
	}
	f0 = c6
	f1 = fX
	f2 = fY
	f3 = R
	u = fZ
	f4 = ae
I:
	sj = m.G1
	if sj == 0 {
		goto bs
	}
	kd = f0
	ke = f1
	kf = f3
	y = f4
bt:
	bm = kd
	bn = ke
	kg = f2
	H = kf
	kh = ad
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = m.G1
	if sm == 0 {
		goto bv
	}
	v = kg
	ah = kh
bw:
	sn = m.G1
	if sn == 0 {
		goto bx
	}
	c7 = bm
	I = bn
by:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(g == 6) != 0 {
		goto bz
	}
	db = c7
bA:
	s2 = m.G1
	if s2 == 0 {
		goto bB
	}
	bo = db
bC:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(g == 7) != 0 {
		goto bD
	}
	aH = ah
bE:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(g == 8) != 0 {
		goto bF
	}
	dj = bo
bG:
	uq = m.G1
	if uq == 0 {
		goto bH
	}
bI:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(g == 9) != 0 {
		goto bJ
	}
	aJ = H
bK:
	vc = m.G1
	if vc == 0 {
		goto bL
	}
	gz = dj
	k2 = I
	k3 = aJ
	k4 = aH
bM:
	ve = m.G1
	if ve != 0 {
		goto bN
	}
	k5 = gz + 1
bO:
	gA = gz
	gB = k5
	gC = k3
	gD = k4
bP:
	vf = m.G1
	if vf == 0 {
		goto bQ
	}
	gE = gA
	aK = gB
	s = gC
	w = gD
bR:
	vg = m.G1
	if base.B2i32(vg == 0)|base.B2i32(g == 10) != 0 {
		goto bS
	}
bT:
	v6 = m.G1
	if v6 != 0 {
		goto bU
	}
	dE = c + 4240
bV:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(g == 11) != 0 {
		goto bW
	}
	gL = dE
bX:
	wa = m.G1
	wb = m.G1
	if wb != 0 {
		goto bY
	}
	bA = base.B2i32(gL == 0)
bZ:
	if bA != 0 {
		goto b0
	}
	lg = 1
b1:
	if lg != 0 {
		goto b2
	}
	li = bA
b3:
	wg = m.G1
	if wg == 0 {
		goto b4
	}
	dF = li
	as = aK
b5:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(g == 13) != 0 {
		goto b6
	}
	x = y
b7:
	w2 = m.G1
	w3 = m.G1
	if w3 != 0 {
		goto b8
	}
	bG = base.B2i32(0 <= x)
b9:
	if bG != 0 {
		goto ca
	}
	lx = 1
cb:
	if lx != 0 {
		goto cc
	}
	gV = bG
cd:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(g == 15) != 0 {
		goto ce
	}
cf:
	xY = m.G1
	if xY == 0 {
		goto cg
	}
	g2 = gV
	aN = as
ch:
	xZ = m.G1
	if xZ == 0 {
		goto ci
	}
	dZ = g2
cj:
	x0 = m.G1
	if base.B2i32(x0 == 0)|base.B2i32(g == 16) != 0 {
		goto ck
	}
	d5 = v
cl:
	yy = m.G1
	if yy|d5 == 0 {
		goto cm
	}
	lR = dZ
	g7 = aN
	L = d5
	g8 = f
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yz = m.G1
	if yz == 0 {
		goto co
	}
	lS = lR
cp:
	T = lS
	lT = g7
	g9 = g8
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yA = m.G1
	if yA == 0 {
		goto cr
	}
	d6 = lT
	aP = g9
cs:
	yC = m.G1
	if base.B2i32(yC == 0)|base.B2i32(g == 17) != 0 {
		goto ct
	}
	bJ = d6
cu:
	za = m.G1
	if za == 0 {
		goto cv
	}
	l6 = T
	he = bJ
cw:
	zb = m.G1
	if zb == 0 {
		goto cx
	}
	l7 = l6
	ec = he
	ed = aP
cy:
	zc = m.G1
	if zc != 0 {
		goto cz
	}
	bK = c + 4384
cA:
	zd = m.G1
	if base.B2i32(zd == 0)|base.B2i32(g == 18) != 0 {
		goto cB
	}
	ej = L
cC:
	zL = m.G1
	if ej != 0 {
		goto cD
	}
	mg = 1
cE:
	if mg == 0 {
		lR = bK
		g7 = ec
		L = ej
		g8 = ed
		goto cn
	}
	zM = m.G1
	if zM != 0 {
		goto cF
	}
	mh = 0
cG:
	N = mh
	U = ec
	V = ej
	W = ed
g:
	zN = m.G1
	if base.B2i32(zN == 0)|base.B2i32(g == 19) != 0 {
		goto cH
	}
cI:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(g == 20) != 0 {
		goto cJ
	}
cK:
	zT = m.G1
	if zT == 0 {
		goto cL
	}
	ek = e
cM:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(g == 21) != 0 {
		goto cN
	}
	mw = ek
cO:
	at = N
	aS = U
	aT = V
	ew = mw
	aU = s
	aV = w
	aW = x
	aX = W
p:
	AE = m.G1
	if AE != 0 {
		goto cP
	}
	bO = c + 4384
cQ:
	AF = m.G1
	if base.B2i32(AF == 0)|base.B2i32(g == 22) != 0 {
		goto cR
	}
	hC = at
cS:
	Bi = m.G1
	if Bi == 0 {
		goto cT
	}
	eD = hC
	eE = u
cU:
	Bk = m.G1
	if base.B2i32(Bk == 0)|base.B2i32(g == 23) != 0 {
		goto cV
	}
cW:
	Bm = m.G1
	if Bm == 0 {
		goto cX
	}
	mX = eD
	hD = aS
	hE = aT
	eF = bO
	hF = aU
	eG = aV
	hG = eE
	hH = aW
	hI = aX
cY:
	Bn = m.G1
	if Bn != 0 {
		goto cZ
	}
	eH = c + 144
c0:
	Bo = m.G1
	if base.B2i32(Bo == 0)|base.B2i32(g == 24) != 0 {
		goto c1
	}
	hO = eH
c2:
	BU = m.G1
	if BU == 0 {
		goto c3
	}
	m2 = hO
	m3 = hD
	m4 = hE
	m5 = eF
	m6 = hF
	m7 = eG
	hP = hG
	m8 = hH
	m9 = hI
c4:
	BW = m.G1
	if BW == 0 {
		goto c5
	}
	hQ = m2
	hR = hP
c6:
	BY = m.G1
	if base.B2i32(BY == 0)|base.B2i32(g == 25) != 0 {
		goto c7
	}
c8:
	B0 = m.G1
	if B0 == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nb = 1
	Ca = m.G1
	if Ca == nb {
		b9 = ab
		ca = ac
		cb = P
		cc = ba
		cd = bb
		ce = nb
		goto d
	}
	hS = na
	nc = ac
	hT = P
	nd = ba
	ne = t
	nf = bb
	ng = al
	nh = t
	goto aA
aQ:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 40
	pi = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(pi)))
	pj = *(*int32)(unsafe.Add(a, uint32(G)))
	pk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(G)+20))
	pn = *(*int32)(unsafe.Add(a, uint32(G)+24))
	po = *(*int32)(unsafe.Add(a, uint32(G)+28))
	pp = *(*int32)(unsafe.Add(a, uint32(G)+32))
	pq = *(*int32)(unsafe.Add(a, uint32(G)+36))
	pr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ch = pj
	iU = ps
	iV = pl
	ci = pm
	e = pk
	cj = pn
	fp = pq
	D = pr
	ck = pp
	iW = po
	goto aR
a:
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = r
	B3 = m.G2
	B4 = m.G2
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = B5 + 4
	B6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = n
	B7 = m.G2
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = B9 + 40
	na = 0
	goto J
aS:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	g = pz
	goto aT
aU:
	pB = m.G0
	iX = pB - 5408
	m.G0 = iX
	iY = D + 16
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	pC = base.B2i32(iZ&32 == 0)
	if iZ&32 == 0 {
		goto da
	}
	pD = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = pD
db:
	cl = pC
	c = iX
	f = i0
	goto aV
da:
	i0 = iY
	goto db
aW:
	cm = 0
	pF = m.G1
	if pF == 2 {
		goto dc
	}
	ax = ch
	i2 = cm
	i3 = cm
	an = cm
dd:
	pO = m.G1
	if pO == 2 {
		goto de
	}
	bc = cm
df:
	pV = m.G1
	if pV == 0 {
		goto dg
	}
	bd = i2
	co = i3
dh:
	pX = m.G1
	if bd != 0 {
		goto di
	}
	i7 = 1
dj:
	if i7 != 0 {
		goto dk
	}
	ao = bd
dl:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(bc == 1) != 0 {
		goto dm
	}
	Q = ax
dn:
	p5 = m.G1
	if p5 != 0 {
		goto do
	}
	ay = base.B2i32(Q == 0)
dp:
	p6 = m.G1
	if p6 == 0 {
		goto dq
	}
	fr = ao
	cp = ay
	cq = an
dr:
	p8 = m.G1
	if p8 == 0 {
		goto ds
	}
	ft = fr
dt:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(bc == 2) != 0 {
		goto du
	}
dv:
	qb = m.G1
	if qb == 0 {
		goto dw
	}
	jc = ft
dx:
	qc = m.G1
	if qc == 0 {
		goto dy
	}
	cs = jc
	ct = cp
	cu = cq
q:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(bc == 3) != 0 {
		goto dz
	}
dA:
	qg = m.G1
	if qg == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	qq = m.G1
	if qq == 1 {
		h = ch
		i = cl
		j = ci
		k = e
		l = cj
		n = fp
		o = D
		p = ck
		q = f
		r = 0
		goto a
	}
	ad = fu
	goto aX
dc:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 16
	pJ = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = *(*int32)(unsafe.Add(a, uint32(cn)))
	pL = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	pN = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ax = pK
	i2 = pN
	i3 = pL
	an = pM
	goto dd
h:
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = cz
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 4
	qm = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cv
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cy
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 16
	fu = 0
	goto r
de:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	bc = pU
	goto df
dg:
	i4 = base.B2i32(ax != 2)
	if i4 != 0 {
		pW = *(*int32)(unsafe.Add(a, _consts[94]))
		bd = pW
		co = i4
		goto dh
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[87]))
	if i5 != 0 {
		goto dC
	}
	i6 = 18707840
dD:
	fu = i6
	goto r
dC:
	i6 = i5
	goto dD
di:
	i7 = pX
	goto dj
dk:
	pY = m.G1
	i8 = 0
	if base.B2i32(pY == i8)|base.B2i32(bc == i8) != 0 {
		goto dE
	}
	fq = bd
dF:
	p1 = m.G1
	if p1 == 0 {
		goto dG
	}
dH:
	ao = fq
	goto dl
dE:
	m.StepsLeft = b - 1
	pZ = Fn7932(m, 16912086, 13)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		cv = ax
		cw = bd
		cx = co
		cy = an
		cz = 0
		goto h
	}
	fq = pZ
	goto dF
dG:
	*(*int32)(unsafe.Add(a, _consts[94])) = fq
	goto dH
dm:
	m.StepsLeft = b - 1
	p3 = Fn8480(m, ax, ao)
	a = m.M
	b = m.StepsLeft
	i9 = 1
	p4 = m.G1
	if p4 == i9 {
		cv = ax
		cw = ao
		cx = co
		cy = an
		cz = i9
		goto h
	}
	Q = p3
	goto dn
do:
	ay = co
	goto dp
dq:
	if ay != 0 {
		cs = ao
		ct = ay
		cu = an
		goto q
	}
	if Q&3 != 0 {
		cs = ao
		ct = ay
		cu = an
		goto q
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if p7&31 != 12 {
		cs = ao
		ct = ay
		cu = an
		goto q
	}
	ja = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	jb = ja & -2
	fr = jb
	cp = jb
	cq = ja
	goto dr
ds:
	cr = fr
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cr == 17964300 {
		jc = cr
		goto dx
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cr+52)))
	if fs != 0 {
		cr = fs
		goto dI
	}
	ft = fs
	goto dt
du:
	m.StepsLeft = b - 1
	Fn4012(m, cp, 17964300)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		cv = Q
		cw = ft
		cx = cp
		cy = cq
		cz = 2
		goto h
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	jd = Q + 20
	if cq&1 != 0 {
		goto dJ
	}
	qd = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = qd
dK:
	fu = je
	goto r
dJ:
	je = jd
	goto dK
dz:
	m.StepsLeft = b - 1
	Fn4013(m, Q, 16778438)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		cv = Q
		cw = cs
		cx = ct
		cy = cu
		cz = 3
		goto h
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	qs = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	fv = base.B2i32(qs == 0)
	goto aZ
a0:
	if fv != 0 {
		fw = cl
		goto K
	}
	cB = 42
	qu = *(*int32)(unsafe.Add(a, _consts[96]))
	if cB != qu {
		goto dL
	}
	jg = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if jg != 0 {
		f0 = jg
		f1 = cB
		f2 = ci
		f3 = cj
		u = D
		f4 = ck
		goto I
	}
	fw = cB
K:
	jh = 0
	ji = fw
	R = c + 128
	goto a1
dL:
	jf = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = jf
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(jf)
	fw = cB
	goto K
a3:
	cC = jj
	goto a4
a5:
	m.StepsLeft = b - 1
	qx = Fn6768(m, cC, 8, 0)
	a = m.M
	b = m.StepsLeft
	jk = 1
	qy = m.G1
	if qy == jk {
		h = E
		i = cC
		j = fx
		k = e
		l = R
		n = ad
		o = D
		p = fy
		q = f
		r = jk
		goto a
	}
	fz = qx
	goto a6
a7:
	if fz != 0 {
		goto dM
	}
dN:
	qA = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	qB = *(*int32)(unsafe.Add(a, _consts[99]))
	G3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(R))) = G3
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = qB
	if qA != 0 {
		goto dO
	}
	jl = 16951779
dP:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = jl
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 16912053
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 42
	cD = c + 144
	ap = c + 112
	ae = 42
	goto a8
dM:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = base.I64_extend_i32_u(c + 4384 ^ E)
	goto dN
dO:
	jl = 17012653
	goto dP
a9:
	fA = 0
	qD = m.G1
	if qD == 2 {
		goto dQ
	}
	aq = cD
	cE = 4096
	fB = 16781730
	cF = ap
	jm = fA
	jn = fA
dR:
	qO = m.G1
	if qO == 2 {
		goto dS
	}
	jo = fA
dT:
	qV = m.G1
	if qV == 0 {
		goto dU
	}
	cG = jm
	z = jn
dV:
	qX = m.G1
	if qX == 0 {
		goto dW
	}
	fD = cE
	fE = cG
dX:
	qZ = m.G1
	jt = 0
	if base.B2i32(qZ == jt)|base.B2i32(jo == jt) != 0 {
		goto dY
	}
	fF = fE
dZ:
	q2 = m.G1
	if q2 == 0 {
		goto d0
	}
d1:
	fG = fF
L:
	q5 = m.G1
	if q5 == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rf = m.G1
	if rf == 1 {
		h = E
		i = cD
		j = ap
		k = e
		l = R
		n = ad
		o = D
		p = ae
		q = f
		r = 2
		goto a
	}
	cH = ju
	goto ba
dQ:
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG - 24
	qH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(qH)))
	qI = *(*int32)(unsafe.Add(a, uint32(az)))
	qJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(az)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(az)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(az)+16))
	qN = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aq = qI
	cE = qJ
	fB = qK
	cF = qL
	jm = qN
	jn = qM
	goto dR
d3:
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = 0
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 4
	rb = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aq
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = fE
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 24
	ju = 0
	goto M
dS:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 4
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	jo = qU
	goto dT
dU:
	qW = m.G0
	jp = qW - 32
	m.G0 = jp
	cG = base.B2i32(aq == 0)
	z = jp
	goto dV
dW:
	if cG == 0 {
		goto d4
	}
	jr = cG
d5:
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aq
	qY = 520
	*(*uint16)(unsafe.Add(a, uint32(z)+12)) = uint16(qY)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 4148
	js = 0
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = js
	if aq != 0 {
		goto d6
	}
	fC = js
d7:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = fC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fC
	fD = z + 4
	fE = jr
	goto dX
d4:
	jq = -1
	if cE <= 0 {
		fG = jq
		goto L
	}
	jr = jq
	goto d5
d6:
	fC = cE - 1
	goto d7
dY:
	m.StepsLeft = b - 1
	q0 = Fn7436(m, fD, fB, cF)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		goto d3
	}
	fF = q0
	goto dZ
d0:
	if aq == 0 {
		fG = fF
		goto L
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q4 = 0
	*(*uint8)(unsafe.Add(a, uint32(q3))) = uint8(q4)
	goto d1
d2:
	m.G0 = z + 32
	ju = fG
	goto M
bb:
	rh = base.B2i32(4096 <= cH)
	if 4096 <= cH {
		kb = E
		fX = rh
		fY = ap
		fZ = D
		goto bm
	}
	cI = c + 144
	goto bc
bd:
	fH = 0
	rj = m.G1
	if rj == 2 {
		goto d8
	}
	be = cI
	jv = 448
	jw = fH
	cK = fH
d9:
	rs = m.G1
	if rs == 2 {
		goto ea
	}
	cL = fH
eb:
	rz = m.G1
	if rz == 0 {
		goto ec
	}
	bf = jv
	cM = jw
ed:
	rB = m.G1
	if rB == 0 {
		goto ee
	}
	bg = cM
ef:
	rC = m.G1
	jy = 0
	if base.B2i32(rC == jy)|base.B2i32(cL == jy) != 0 {
		goto eg
	}
	fI = be
eh:
	rF = m.G1
	if rF == 0 {
		cQ = fI
		jD = bg
		jE = cK
		goto ei
	}
	cN = fI
	jA = bg
ej:
	rG = m.G1
	if rG == 0 {
		goto ek
	}
	cO = jA
	cP = cK
el:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(cL == 1) != 0 {
		goto em
	}
	jC = cN
en:
	cQ = jC
	jD = cO
	jE = cP
ei:
	rL = m.G1
	if rL == 0 {
		goto eo
	}
	fJ = jD
	fK = jE
ep:
	rM = m.G1
	if rM == 0 {
		goto eq
	}
	cR = fJ
er:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(cL == 2) != 0 {
		goto es
	}
	jG = cR
et:
	jH = jG
eu:
	rR = m.G1
	if rR == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	r1 = m.G1
	if r1 == 1 {
		h = E
		i = cI
		j = ap
		k = e
		l = R
		n = ad
		o = D
		p = ae
		q = f
		r = 3
		goto a
	}
	cT = jI
	goto be
d8:
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm - 16
	rn = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(rn)))
	ro = *(*int32)(unsafe.Add(a, uint32(cJ)))
	rp = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	rr = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	be = ro
	jv = rr
	jw = rp
	cK = rq
	goto d9
s:
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = fO
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 4
	rX = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = fL
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = fN
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 16
	jI = 0
	goto N
ea:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 4
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	cL = ry
	goto eb
ec:
	rA = m.G0
	jx = rA - 16
	m.G0 = jx
	bf = jx
	cM = 0
	goto ed
ee:
	if cM != 0 {
		cN = be
		jA = cM
		goto ej
	}
	bg = bf + 12
	goto ef
eg:
	jz = 1
	m.StepsLeft = b - 1
	rD = Fn9722(m, be, bg, 18889108, 18889112, jz)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == jz {
		fL = be
		fM = bg
		fN = cK
		fO = 0
		goto s
	}
	fI = rD
	goto eh
ek:
	rH = *(*int32)(unsafe.Add(a, _consts[101]))
	cO = bf + 12
	cP = rH
	goto el
em:
	m.StepsLeft = b - 1
	rJ = Fn9741(m, cN, cO, 18889108, cP)
	a = m.M
	b = m.StepsLeft
	jB = 1
	rK = m.G1
	if rK == jB {
		fL = cN
		fM = cO
		fN = cP
		fO = jB
		goto s
	}
	jC = rJ
	goto en
eo:
	jF = -1
	fJ = jF
	fK = base.B2i32(cQ != jF)
	goto ep
eq:
	if fK != 0 {
		rN = *(*int32)(unsafe.Add(a, _consts[102]))
		cR = rN
		goto er
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 44
	jH = fJ
	goto eu
es:
	m.StepsLeft = b - 1
	rP = Fn9713(m, cQ, cR)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		fL = cQ
		fM = cR
		fN = fK
		fO = 2
		goto s
	}
	jG = rP
	goto et
ev:
	m.G0 = bf + 16
	jI = jH
	goto N
bf:
	if cT == 0 {
		goto ew
	}
	fV = *(*int32)(unsafe.Add(a, _consts[103]))
	j2 = base.B2i32(fV != 20)
	if j2 == 0 {
		goto ex
	}
	j5 = E
	j6 = j2
ey:
	j7 = j5
	bl = fV
	j8 = j6
	goto bg
ew:
	cU = 18707936
	aB = c + 144
	fP = 4095
	if (cU^aB)&3 != 0 {
		goto ez
	}
	if aB&3 == 0 {
		goto eA
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(jJ)
	if jJ == 0 {
		goto eB
	}
	jK = 18707937
	jL = 4094
	cV = c + 145
	if cV&3 == 0 {
		af = jK
		S = cV
		ag = jL
		bh = 1
		goto i
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(jM)
	if jM == 0 {
		aC = jK
		aD = cV
		aE = jL
		goto e
	}
	jN = 18707938
	jO = 4093
	cW = c + 146
	if cW&3 == 0 {
		af = jN
		S = cW
		ag = jO
		bh = 1
		goto i
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(jP)
	if jP == 0 {
		aC = jN
		aD = cW
		aE = jO
		goto e
	}
	jQ = 18707939
	jR = 4092
	cX = c + 147
	if cX&3 == 0 {
		af = jQ
		S = cX
		ag = jR
		bh = 1
		goto i
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(jS)
	if jS == 0 {
		aC = jQ
		aD = cX
		aE = jR
		goto e
	}
	af = 18707940
	S = c + 148
	ag = 4091
	bh = 1
i:
	if bh == 0 {
		c2 = af
		c3 = S
		goto t
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if r3 == 0 {
		bi = af
		bj = S
		bk = ag
		goto u
	}
	if uint32(ag) < 4 {
		bi = af
		bj = S
		bk = ag
		goto u
	}
	cY = af
	cZ = S
	fQ = ag
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	jT = -2139062144
	if (16843008-fR|fR)&jT != jT {
		aC = cY
		aD = cZ
		aE = fQ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fR
	fS = 4
	jU = cY + fS
	jV = cZ + fS
	fT = fQ - fS
	if 3 < uint32(fT) {
		cY = jU
		cZ = jV
		fQ = fT
		goto eC
	}
	bi = jU
	bj = jV
	bk = fT
u:
	if bk == 0 {
		c2 = bi
		c3 = bj
		goto t
	}
	aC = bi
	aD = bj
	aE = bk
e:
	c0 = aC
	c1 = aD
	jW = aE
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(jX)
	if jX == 0 {
		c2 = c0
		c3 = c1
		goto t
	}
	fU = 1
	jY = c0 + fU
	jZ = c1 + fU
	j0 = jW - fU
	if j0 != 0 {
		c0 = jY
		c1 = jZ
		jW = j0
		goto eD
	}
	c2 = jY
	c3 = jZ
t:
	r4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(r4)
	m.StepsLeft = b - 1
	r5 = Fn9833(m, c3)
	a = m.M
	b = m.StepsLeft
	j1 = 42
	*(*int32)(unsafe.Add(a, _consts[96])) = j1
	f0 = j1
	f1 = cT
	f2 = ap
	f3 = R
	u = D
	f4 = ae
	goto I
ez:
	bi = cU
	bj = aB
	bk = fP
	goto u
eA:
	af = cU
	S = aB
	ag = fP
	bh = 1
	goto i
eB:
	aC = cU
	aD = aB
	aE = fP
	goto e
ex:
	j3 = base.B2i32(E != 9)
	j4 = E + 1
	if E != 9 {
		E = j4
		jj = fV
		fx = j3
		fy = ae
		goto a2
	}
	j5 = j4
	j6 = j3
	goto ey
bh:
	r7 = *(*int32)(unsafe.Add(a, _consts[107]))
	j9 = *(*int32)(unsafe.Add(a, _consts[99]))
	r8 = *(*int32)(unsafe.Add(a, _consts[108]))
	if r8 != 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 18889156
eE:
	if uint32(bl) <= 76 {
		goto eF
	}
	ka = 0
eG:
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(ka<<1)+uint32(_consts[109]))))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = r9 + 18663584
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j9
	c4 = r7
	fW = j9
	c5 = c + 96
	goto bi
eF:
	ka = bl
	goto eG
bj:
	m.StepsLeft = b - 1
	Fn3986(m, c4, 16815870, c5)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		h = c4
		i = bl
		j = fW
		k = e
		l = R
		n = ad
		o = c5
		p = ae
		q = f
		r = 4
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	se = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(c))) = se
	sf = *(*int32)(unsafe.Add(a, _consts[107]))
	c6 = sf
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3986(m, c6, 16816513, c)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		h = c6
		i = fX
		j = fY
		k = e
		l = R
		n = ad
		o = fZ
		p = ae
		q = f
		r = 5
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	sk = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	sl = 18712036
	kc = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = kc + 1
	kd = f
	ke = f
	kf = kc
	y = sk
	goto bt
bv:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	v = ki
	ah = base.B2i32(ki == 47)
	goto bw
bx:
	if ah != 0 {
		gz = bm
		k2 = bn
		k3 = H
		k4 = ah
		goto bM
	}
	if v != 0 {
		gA = bm
		gB = bn
		gC = H
		gD = ah
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16951779
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 18707936
	c7 = c + 144
	I = c - -64
	goto by
bz:
	f5 = 0
	sp = m.G1
	if sp == 2 {
		goto eH
	}
	ar = c7
	c8 = 4096
	f6 = 16811624
	c9 = I
	kj = f5
	kk = f5
eI:
	sA = m.G1
	if sA == 2 {
		goto eJ
	}
	kl = f5
eK:
	sH = m.G1
	if sH == 0 {
		goto eL
	}
	da = kj
	A = kk
eM:
	sJ = m.G1
	if sJ == 0 {
		goto eN
	}
	f8 = c8
	f9 = da
eO:
	sL = m.G1
	kq = 0
	if base.B2i32(sL == kq)|base.B2i32(kl == kq) != 0 {
		goto eP
	}
	ga = f9
eQ:
	sO = m.G1
	if sO == 0 {
		goto eR
	}
eS:
	gb = ga
O:
	sR = m.G1
	if sR == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	s1 = m.G1
	if s1 == 1 {
		h = c7
		i = I
		j = v
		k = e
		l = H
		n = ah
		o = u
		p = y
		q = f
		r = 6
		goto a
	}
	db = kr
	goto bA
eH:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 24
	st = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(st)))
	su = *(*int32)(unsafe.Add(a, uint32(aF)))
	sv = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	sx = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	sy = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	sz = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	ar = su
	c8 = sv
	f6 = sw
	c9 = sx
	kj = sz
	kk = sy
	goto eI
eU:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = 0
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ar
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = f6
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = f9
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 24
	kr = 0
	goto P
eJ:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 4
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	kl = sG
	goto eK
eL:
	sI = m.G0
	km = sI - 32
	m.G0 = km
	da = base.B2i32(ar == 0)
	A = km
	goto eM
eN:
	if da == 0 {
		goto eV
	}
	ko = da
eW:
	*(*int32)(unsafe.Add(a, uint32(A))) = c9
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ar
	sK = 520
	*(*uint16)(unsafe.Add(a, uint32(A)+12)) = uint16(sK)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 4148
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = kp
	if ar != 0 {
		goto eX
	}
	f7 = kp
eY:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = f7
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f7
	f8 = A + 4
	f9 = ko
	goto eO
eV:
	kn = -1
	if c8 <= 0 {
		gb = kn
		goto O
	}
	ko = kn
	goto eW
eX:
	f7 = c8 - 1
	goto eY
eP:
	m.StepsLeft = b - 1
	sM = Fn7436(m, f8, f6, c9)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		goto eU
	}
	ga = sM
	goto eQ
eR:
	if ar == 0 {
		gb = ga
		goto O
	}
	sP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sQ = 0
	*(*uint8)(unsafe.Add(a, uint32(sP))) = uint8(sQ)
	goto eS
eT:
	m.G0 = A + 32
	kr = gb
	goto P
bB:
	s3 = base.B2i32(4096 <= db)
	if 4096 <= db {
		m2 = s3
		m3 = I
		m4 = v
		m5 = e
		m6 = H
		m7 = ah
		hP = u
		m8 = y
		m9 = f
		goto c4
	}
	bo = c + 144
	goto bC
bD:
	dc = 0
	s5 = m.G1
	if s5 == 2 {
		goto eZ
	}
	de = bo
	gc = dc
	gd = dc
	ge = dc
e0:
	te = m.G1
	if te == 2 {
		goto e1
	}
	gf = dc
e2:
	tl = m.G1
	if tl == 0 {
		goto e3
	}
	df = de
e4:
	tn = m.G1
	ks = 0
	if base.B2i32(tn == ks)|base.B2i32(gf == ks) != 0 {
		goto e5
	}
e6:
	tp = m.G1
	if tp == 0 {
		goto e7
	}
	bp = df
e8:
	tq = m.G1
	if tq == 0 {
		goto e9
	}
	gg = gc
	gh = gd
	gi = ge
fa:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(gf == 1) != 0 {
		goto fb
	}
	kv = bp
fc:
	tx = m.G1
	if tx == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	tH = m.G1
	if tH == 1 {
		h = bo
		i = I
		j = v
		k = e
		l = H
		n = ah
		o = u
		p = y
		q = f
		r = 7
		goto a
	}
	aH = kB
	goto bE
eZ:
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 - 16
	s9 = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(s9)))
	ta = *(*int32)(unsafe.Add(a, uint32(dd)))
	tb = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	tc = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	td = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = ta
	gc = td
	gd = tb
	ge = tc
	goto e0
R:
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = kA
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 4
	tD = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = kw
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = kz
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = kx
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 16
	kB = 0
	goto Q
e1:
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th - 4
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	gf = tk
	goto e2
e3:
	if de != 0 {
		bp = de
		goto e8
	}
	tm = *(*int32)(unsafe.Add(a, _consts[15]))
	df = tm
	goto e4
e5:
	kt = 0
	m.StepsLeft = b - 1
	Fn3986(m, df, 16845204, kt)
	a = m.M
	b = m.StepsLeft
	to = m.G1
	if to == 1 {
		kw = df
		kx = gc
		ky = gd
		kz = ge
		kA = kt
		goto R
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	tr = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	ts = Fn9833(m, bp)
	a = m.M
	b = m.StepsLeft
	tt = *(*int32)(unsafe.Add(a, _consts[17]))
	gg = ts
	gh = tt
	gi = tr
	goto fa
fb:
	m.StepsLeft = b - 1
	tv = Fn7520(m, gi, bp, gg, gh)
	a = m.M
	b = m.StepsLeft
	ku = 1
	tw = m.G1
	if tw == ku {
		kw = bp
		kx = gg
		ky = gh
		kz = gi
		kA = ku
		goto R
	}
	kv = tv
	goto fc
fd:
	kB = kv
	goto Q
bF:
	aI = 0
	tJ = m.G1
	if tJ == 2 {
		goto fe
	}
	gj = aI
	gk = aI
	br = 17964364
	kC = aI
	kD = aI
ff:
	tT = m.G1
	if tT == 2 {
		goto fg
	}
	gl = aI
fh:
	t0 = m.G1
	if t0 == 0 {
		goto fi
	}
	gn = kC
	kF = aI
	dh = kD
fj:
	t3 = m.G1
	if t3 == 0 {
		goto fk
	}
	di = gj
fl:
	t5 = m.G1
	kG = 0
	if base.B2i32(t5 == kG)|base.B2i32(gl == kG) != 0 {
		goto fm
	}
fn:
	t7 = m.G1
	if t7 == 0 {
		goto fo
	}
	gp = di
fp:
	t8 = m.G1
	if t8 == 0 {
		goto fq
	}
	gq = dh
fr:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(gl == 1) != 0 {
		goto fs
	}
	kJ = br
ft:
	uf = m.G1
	if uf == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	up = m.G1
	if up == 1 {
		h = bo
		i = I
		j = v
		k = e
		l = H
		n = aH
		o = u
		p = y
		q = f
		r = 8
		goto a
	}
	dj = kN
	goto bG
fe:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 20
	tN = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(bq)))
	tP = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	tR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	tS = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	gj = tO
	gk = tP
	br = tQ
	kC = tS
	kD = tR
	goto ff
T:
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = kM
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + 4
	ul = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = kK
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = kL
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = gn
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo + 20
	kN = 0
	goto S
fg:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 4
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	gl = tZ
	goto fh
fi:
	t1 = m.G0
	gm = t1 - 16
	m.G0 = gm
	kE = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = kE
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(br+60))))
	gn = gm
	kF = base.B2i32(t2&2 == 0)
	dh = kE
	goto fj
fk:
	if kF != 0 {
		gp = gj
		goto fp
	}
	t4 = *(*int32)(unsafe.Add(a, _consts[0]))
	di = t4
	goto fl
fm:
	kH = 0
	m.StepsLeft = b - 1
	Fn3986(m, di, 16909742, kH)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == 1 {
		kK = di
		kL = dh
		kM = kH
		goto T
	}
	goto fn
fo:
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	t9 = *(*int32)(unsafe.Add(a, uint32(dh+28)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9+12)))
	ub = *(*int32)(unsafe.Add(a, uint32(ua+328)))
	gq = ub
	goto fr
fs:
	m.StepsLeft = b - 1
	ud = Fn4464(m, gq, gp, 0, gk, br, 24)
	a = m.M
	b = m.StepsLeft
	kI = 1
	ue = m.G1
	if ue == kI {
		kK = gp
		kL = gq
		kM = kI
		goto T
	}
	kJ = ud
	goto ft
fu:
	m.G0 = gn + 16
	kN = kJ
	goto S
bH:
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	goto bI
bJ:
	dk = 0
	us = m.G1
	if us == 2 {
		goto fv
	}
	bu = f
	gr = 67108864
	kO = dk
	kP = dk
	dl = dk
fw:
	uC = m.G1
	if uC == 2 {
		goto fx
	}
	dm = dk
fy:
	uJ = m.G1
	if uJ == 0 {
		goto fz
	}
	bv = kO
	dn = kP
fA:
	uL = m.G1
	if uL == 0 {
		goto fB
	}
	bw = dn
fC:
	uM = m.G1
	kR = 0
	if base.B2i32(uM == kR)|base.B2i32(dm == kR) != 0 {
		goto fD
	}
	gs = bu
fE:
	uP = m.G1
	if uP == 0 {
		dr = gs
		kW = bw
		kX = dl
		goto fF
	}
	do = gs
	kT = bw
fG:
	uQ = m.G1
	if uQ == 0 {
		goto fH
	}
	dp = kT
	dq = dl
fI:
	uS = m.G1
	if base.B2i32(uS == 0)|base.B2i32(dm == 1) != 0 {
		goto fJ
	}
	kV = do
fK:
	dr = kV
	kW = dp
	kX = dq
fF:
	uV = m.G1
	if uV == 0 {
		goto fL
	}
	gt = kW
	gu = kX
fM:
	uW = m.G1
	if uW == 0 {
		goto fN
	}
	ds = gt
fO:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(dm == 2) != 0 {
		goto fP
	}
	kZ = ds
fQ:
	k0 = kZ
fR:
	u1 = m.G1
	if u1 == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	vb = m.G1
	if vb == 1 {
		h = dj
		i = I
		j = v
		k = e
		l = H
		n = aH
		o = u
		p = y
		q = f
		r = 9
		goto a
	}
	aJ = k1
	goto bK
fv:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 20
	uw = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(uw)))
	ux = *(*int32)(unsafe.Add(a, uint32(bt)))
	uy = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	uz = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	uA = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	uB = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = ux
	gr = uB
	kO = uy
	kP = uz
	dl = uA
	goto fw
v:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = gy
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = gv
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = gw
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = gx
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 20
	k1 = 0
	goto U
fx:
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF - 4
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	dm = uI
	goto fy
fz:
	uK = m.G0
	kQ = uK - 16
	m.G0 = kQ
	bv = kQ
	dn = 0
	goto fA
fB:
	if dn != 0 {
		do = bu
		kT = dn
		goto fG
	}
	bw = bv + 12
	goto fC
fD:
	kS = 1
	m.StepsLeft = b - 1
	uN = Fn9722(m, bu, bw, 18889108, 18889112, kS)
	a = m.M
	b = m.StepsLeft
	uO = m.G1
	if uO == kS {
		gv = bu
		gw = bw
		gx = dl
		gy = 0
		goto v
	}
	gs = uN
	goto fE
fH:
	uR = *(*int32)(unsafe.Add(a, _consts[101]))
	dp = bv + 12
	dq = uR
	goto fI
fJ:
	m.StepsLeft = b - 1
	uT = Fn9741(m, do, dp, 18889108, dq)
	a = m.M
	b = m.StepsLeft
	kU = 1
	uU = m.G1
	if uU == kU {
		gv = do
		gw = dp
		gx = dq
		gy = kU
		goto v
	}
	kV = uT
	goto fK
fL:
	kY = -1
	gt = kY
	gu = base.B2i32(dr != kY)
	goto fM
fN:
	if gu != 0 {
		uX = *(*int32)(unsafe.Add(a, _consts[102]))
		ds = uX
		goto fO
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 44
	k0 = gt
	goto fR
fP:
	m.StepsLeft = b - 1
	uZ = Fn9712(m, dr, ds, gr)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		gv = dr
		gw = ds
		gx = gu
		gy = 2
		goto v
	}
	kZ = uZ
	goto fQ
fS:
	m.G0 = bv + 16
	k1 = k0
	goto U
bL:
	vd = base.B2i32(0 <= aJ)
	if 0 <= aJ {
		gE = vd
		aK = I
		s = aJ
		w = aH
		goto bR
	}
	at = 1
	aS = I
	aT = v
	ew = e
	aU = aJ
	aV = aH
	aW = y
	aX = f
	goto p
bN:
	k5 = k2
	goto bO
bQ:
	bm = gA + 1
	bn = gB
	kg = v
	H = gC
	kh = gD
	goto bu
bS:
	dt = 0
	vh = m.G1
	if vh == 2 {
		goto fT
	}
	J = s
	gF = dt
	k6 = dt
	gG = dt
fU:
	vq = m.G1
	if vq == 2 {
		goto fV
	}
	by = dt
fW:
	vx = m.G1
	if vx == 0 {
		goto fX
	}
	B = k6
fY:
	vz = m.G1
	k8 = 0
	if base.B2i32(vz == k8)|base.B2i32(by == k8) != 0 {
		goto fZ
	}
	aL = gF
f0:
	vC = m.G1
	if vC != 0 {
		goto f1
	}
	dv = base.B2i32(aL == -1)
f2:
	vD = m.G1
	if vD == 0 {
		goto f3
	}
	dw = aL
	bz = dv
f4:
	vE = m.G1
	if vE == 0 {
		goto f5
	}
	dx = dw
f6:
	vF = m.G1
	if base.B2i32(vF == 0)|base.B2i32(by == 1) != 0 {
		goto f7
	}
	dy = dx
f8:
	vI = m.G1
	if dy != 0 {
		goto f9
	}
	ld = 1
ga:
	if ld == 0 {
		lf = dy
		gJ = bz
		goto gb
	}
	le = dy
gc:
	vJ = m.G1
	if vJ == 0 {
		goto gd
	}
	gH = le
	gI = bz
ge:
	vK = m.G1
	if vK == 0 {
		goto gf
	}
gg:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(by == 2) != 0 {
		goto gh
	}
gi:
	vP = m.G1
	if vP == 0 {
		goto gj
	}
	lf = gH
	gJ = gI
gb:
	vQ = m.G1
	if vQ == 0 {
		goto gk
	}
	gK = J
gl:
	vT = m.G1
	if base.B2i32(vT == 0)|base.B2i32(by == 3) != 0 {
		goto gm
	}
gn:
	vV = m.G1
	if vV == 0 {
		goto gp
	}
V:
	v5 = m.G1
	if v5 == 1 {
		h = gE
		i = aK
		j = v
		k = e
		l = s
		n = w
		o = u
		p = y
		q = f
		r = 10
		goto a
	}
	goto bT
fT:
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk - 16
	vl = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(vl)))
	vm = *(*int32)(unsafe.Add(a, uint32(du)))
	vn = *(*int32)(unsafe.Add(a, uint32(du)+8))
	vo = *(*int32)(unsafe.Add(a, uint32(du)+12))
	vp = *(*int32)(unsafe.Add(a, uint32(du)+4))
	J = vm
	gF = vp
	k6 = vn
	gG = vo
	goto fU
j:
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = dC
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 + 4
	v1 = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dz
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = dB
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 16
	goto V
fV:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 4
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	by = vw
	goto fW
fX:
	vy = m.G0
	k7 = vy - 48
	m.G0 = k7
	B = k7
	goto fY
fZ:
	k9 = 1
	la = 0
	m.StepsLeft = b - 1
	vA = Fn9680(m, J, k9, la)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == k9 {
		dz = J
		dA = gF
		dB = gG
		dC = la
		goto j
	}
	aL = vA
	goto f0
f1:
	dv = gG
	goto f2
f3:
	if dv != 0 {
		gH = aL
		gI = dv
		goto ge
	}
	lb = aL&-2 | base.B2i32(2 < J)
	dw = base.B2i32(lb == aL)
	bz = lb
	goto f4
f5:
	if dw != 0 {
		le = dw
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = bz
	dx = B + 32
	goto f6
f7:
	m.StepsLeft = b - 1
	vG = Fn9680(m, J, 2, dx)
	a = m.M
	b = m.StepsLeft
	lc = 1
	vH = m.G1
	if vH == lc {
		dz = J
		dA = dx
		dB = bz
		dC = lc
		goto j
	}
	dy = vG
	goto f8
f9:
	ld = vI
	goto ga
gd:
	m.G0 = B + 48
	goto V
gf:
	vL = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	vM = Fn9745(m, vL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = vM
	*(*int32)(unsafe.Add(a, uint32(B))) = J
	goto gg
gh:
	m.StepsLeft = b - 1
	Fn4006(m, 16818582, B)
	a = m.M
	b = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		dz = J
		dA = gH
		dB = gI
		dC = 2
		goto j
	}
	goto gi
gj:
	base.Wasm_trap_unreachable()
	for {
	}
gk:
	vR = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	vS = Fn9745(m, vR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = vS
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = gJ
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = J
	gK = B + 16
	goto gl
gm:
	m.StepsLeft = b - 1
	Fn4006(m, 16818522, gK)
	a = m.M
	b = m.StepsLeft
	vU = m.G1
	if vU == 1 {
		dz = gK
		dA = lf
		dB = gJ
		dC = 3
		goto j
	}
	goto gn
gp:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	dE = gE
	goto bV
bW:
	m.StepsLeft = b - 1
	v8 = Fn9685(m, s, dE)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		h = dE
		i = aK
		j = v
		k = e
		l = s
		n = w
		o = u
		p = y
		q = f
		r = 11
		goto a
	}
	gL = v8
	goto bX
bY:
	bA = gL
	goto bZ
b0:
	lg = wa
	goto b1
b2:
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(g == 12) != 0 {
		goto gq
	}
	lh = bA
gr:
	wf = m.G1
	if wf == 0 {
		goto gs
	}
	li = lh
	goto b3
gq:
	m.StepsLeft = b - 1
	wd = Fn9702(m, s)
	a = m.M
	b = m.StepsLeft
	we = m.G1
	if we == 1 {
		h = bA
		i = aK
		j = v
		k = e
		l = s
		n = w
		o = u
		p = y
		q = f
		r = 12
		goto a
	}
	lh = wd
	goto gr
gs:
	at = 5
	aS = aK
	aT = v
	ew = e
	aU = s
	aV = w
	aW = y
	aX = f
	goto p
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 448
	dF = c + 144
	as = c + 48
	goto b5
b6:
	gM = 0
	wi = m.G1
	if wi == 2 {
		goto gt
	}
	bC = dF
	gN = 268455936
	lj = as
	lk = gM
	dG = gM
gu:
	ws = m.G1
	if ws == 2 {
		goto gv
	}
	dH = gM
gw:
	wz = m.G1
	if wz == 0 {
		goto gx
	}
	bD = lj
	dI = lk
gy:
	wB = m.G1
	if wB == 0 {
		goto gz
	}
	bE = dI
gA:
	wC = m.G1
	lm = 0
	if base.B2i32(wC == lm)|base.B2i32(dH == lm) != 0 {
		goto gB
	}
	gO = bC
gC:
	wF = m.G1
	if wF == 0 {
		dM = gO
		lr = bE
		ls = dG
		goto gD
	}
	dJ = gO
	lo = bE
gE:
	wG = m.G1
	if wG == 0 {
		goto gF
	}
	dK = lo
	dL = dG
gG:
	wI = m.G1
	if base.B2i32(wI == 0)|base.B2i32(dH == 1) != 0 {
		goto gH
	}
	lq = dJ
gI:
	dM = lq
	lr = dK
	ls = dL
gD:
	wL = m.G1
	if wL == 0 {
		goto gJ
	}
	gP = lr
	gQ = ls
gK:
	wM = m.G1
	if wM == 0 {
		goto gL
	}
	dN = gP
gM:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(dH == 2) != 0 {
		goto gN
	}
	lu = dN
gO:
	lv = lu
gP:
	wR = m.G1
	if wR == 0 {
		goto gQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	w1 = m.G1
	if w1 == 1 {
		h = dF
		i = as
		j = v
		k = e
		l = s
		n = w
		o = u
		p = y
		q = f
		r = 13
		goto a
	}
	x = lw
	goto b7
gt:
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl - 20
	wm = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(wm)))
	wn = *(*int32)(unsafe.Add(a, uint32(bB)))
	wo = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	wp = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	wq = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	wr = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = wn
	gN = wr
	lj = wo
	lk = wp
	dG = wq
	goto gu
w:
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = gU
	wU = m.G2
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wW + 4
	wX = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = gR
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = gT
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 20
	lw = 0
	goto W
gv:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 4
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	dH = wy
	goto gw
gx:
	wA = m.G0
	ll = wA - 16
	m.G0 = ll
	bD = ll
	dI = 0
	goto gy
gz:
	if dI != 0 {
		dJ = bC
		lo = dI
		goto gE
	}
	bE = bD + 12
	goto gA
gB:
	ln = 1
	m.StepsLeft = b - 1
	wD = Fn9722(m, bC, bE, 18889108, 18889112, ln)
	a = m.M
	b = m.StepsLeft
	wE = m.G1
	if wE == ln {
		gR = bC
		gS = bE
		gT = dG
		gU = 0
		goto w
	}
	gO = wD
	goto gC
gF:
	wH = *(*int32)(unsafe.Add(a, _consts[101]))
	dK = bD + 12
	dL = wH
	goto gG
gH:
	m.StepsLeft = b - 1
	wJ = Fn9741(m, dJ, dK, 18889108, dL)
	a = m.M
	b = m.StepsLeft
	lp = 1
	wK = m.G1
	if wK == lp {
		gR = dJ
		gS = dK
		gT = dL
		gU = lp
		goto w
	}
	lq = wJ
	goto gI
gJ:
	lt = -1
	gP = lt
	gQ = base.B2i32(dM != lt)
	goto gK
gL:
	if gQ != 0 {
		wN = *(*int32)(unsafe.Add(a, _consts[102]))
		dN = wN
		goto gM
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 44
	lv = gP
	goto gP
gN:
	m.StepsLeft = b - 1
	wP = Fn9712(m, dM, dN, gN)
	a = m.M
	b = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		gR = dM
		gS = dN
		gT = gQ
		gU = 2
		goto w
	}
	lu = wP
	goto gO
gQ:
	m.G0 = bD + 16
	lw = lv
	goto W
b8:
	bG = dF
	goto b9
ca:
	lx = w2
	goto cb
cc:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(g == 14) != 0 {
		goto gR
	}
	ly = bG
gS:
	w7 = m.G1
	if w7 == 0 {
		goto gT
	}
	gV = ly
	goto cd
gR:
	m.StepsLeft = b - 1
	w5 = Fn9702(m, s)
	a = m.M
	b = m.StepsLeft
	w6 = m.G1
	if w6 == 1 {
		h = bG
		i = as
		j = v
		k = e
		l = s
		n = w
		o = u
		p = x
		q = f
		r = 14
		goto a
	}
	ly = w5
	goto gS
gT:
	at = 2
	aS = as
	aT = v
	ew = e
	aU = s
	aV = w
	aW = x
	aX = f
	goto p
ce:
	dO = 0
	w9 = m.G1
	if w9 == 2 {
		goto gU
	}
	K = x
	gW = dO
	lz = dO
	gX = dO
gV:
	xi = m.G1
	if xi == 2 {
		goto gW
	}
	bH = dO
gX:
	xp = m.G1
	if xp == 0 {
		goto gY
	}
	C = lz
gZ:
	xr = m.G1
	lB = 0
	if base.B2i32(xr == lB)|base.B2i32(bH == lB) != 0 {
		goto g0
	}
	aM = gW
g1:
	xu = m.G1
	if xu != 0 {
		goto g2
	}
	dQ = base.B2i32(aM == -1)
g3:
	xv = m.G1
	if xv == 0 {
		goto g4
	}
	dR = aM
	bI = dQ
g5:
	xw = m.G1
	if xw == 0 {
		goto g6
	}
	dS = dR
g7:
	xx = m.G1
	if base.B2i32(xx == 0)|base.B2i32(bH == 1) != 0 {
		goto g8
	}
	dT = dS
g9:
	xA = m.G1
	if dT != 0 {
		goto ha
	}
	lG = 1
hb:
	if lG == 0 {
		lI = dT
		g0 = bI
		goto hc
	}
	lH = dT
hd:
	xB = m.G1
	if xB == 0 {
		goto he
	}
	gY = lH
	gZ = bI
hf:
	xC = m.G1
	if xC == 0 {
		goto hg
	}
hh:
	xF = m.G1
	if base.B2i32(xF == 0)|base.B2i32(bH == 2) != 0 {
		goto hi
	}
hj:
	xH = m.G1
	if xH == 0 {
		goto hk
	}
	lI = gY
	g0 = gZ
hc:
	xI = m.G1
	if xI == 0 {
		goto hl
	}
	g1 = K
hm:
	xL = m.G1
	if base.B2i32(xL == 0)|base.B2i32(bH == 3) != 0 {
		goto hn
	}
ho:
	xN = m.G1
	if xN == 0 {
		goto hp
	}
X:
	xX = m.G1
	if xX == 1 {
		h = gV
		i = as
		j = v
		k = e
		l = s
		n = w
		o = u
		p = x
		q = f
		r = 15
		goto a
	}
	goto cf
gU:
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc - 16
	xd = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(dP)))
	xf = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	xg = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	xh = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	K = xe
	gW = xh
	lz = xf
	gX = xg
	goto gV
k:
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = dX
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS + 4
	xT = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dU
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = dW
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW + 16
	goto X
gW:
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl - 4
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	bH = xo
	goto gX
gY:
	xq = m.G0
	lA = xq - 48
	m.G0 = lA
	C = lA
	goto gZ
g0:
	lC = 1
	lD = 0
	m.StepsLeft = b - 1
	xs = Fn9680(m, K, lC, lD)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == lC {
		dU = K
		dV = gW
		dW = gX
		dX = lD
		goto k
	}
	aM = xs
	goto g1
g2:
	dQ = gX
	goto g3
g4:
	if dQ != 0 {
		gY = aM
		gZ = dQ
		goto hf
	}
	lE = aM&-2 | base.B2i32(2 < K)
	dR = base.B2i32(lE == aM)
	bI = lE
	goto g5
g6:
	if dR != 0 {
		lH = dR
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = bI
	dS = C + 32
	goto g7
g8:
	m.StepsLeft = b - 1
	xy = Fn9680(m, K, 2, dS)
	a = m.M
	b = m.StepsLeft
	lF = 1
	xz = m.G1
	if xz == lF {
		dU = K
		dV = dS
		dW = bI
		dX = lF
		goto k
	}
	dT = xy
	goto g9
ha:
	lG = xA
	goto hb
he:
	m.G0 = C + 48
	goto X
hg:
	xD = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	xE = Fn9745(m, xD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = xE
	*(*int32)(unsafe.Add(a, uint32(C))) = K
	goto hh
hi:
	m.StepsLeft = b - 1
	Fn4006(m, 16818582, C)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		dU = K
		dV = gY
		dW = gZ
		dX = 2
		goto k
	}
	goto hj
hk:
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	xJ = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	xK = Fn9745(m, xJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = xK
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = g0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = K
	g1 = C + 16
	goto hm
hn:
	m.StepsLeft = b - 1
	Fn4006(m, 16818522, g1)
	a = m.M
	b = m.StepsLeft
	xM = m.G1
	if xM == 1 {
		dU = g1
		dV = lI
		dW = g0
		dX = 3
		goto k
	}
	goto ho
hp:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, _consts[103])) = 52
	g2 = 6
	aN = -1
	goto ch
ci:
	if aN != 0 {
		N = g2
		U = aN
		V = v
		W = f
		goto g
	}
	dZ = c + 4384
	goto cj
ck:
	lJ = 0
	x1 = m.G1
	if x1 == 2 {
		goto hq
	}
	g3 = s
	g4 = dZ
	g5 = 1024
	lK = lJ
hr:
	ya = m.G1
	if ya == 2 {
		goto hs
	}
	lL = lJ
ht:
	yh = m.G1
	if yh == 0 {
		goto hu
	}
	g6 = g4
	d1 = g5
	d2 = lK
hv:
	yj = m.G1
	lM = 0
	if base.B2i32(yj == lM)|base.B2i32(lL == lM) != 0 {
		goto hw
	}
	d3 = d1
hx:
	ym = m.G1
	if ym == 0 {
		goto hy
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	yx = m.G1
	if yx == 1 {
		h = dZ
		i = aN
		j = v
		k = e
		l = s
		n = w
		o = u
		p = x
		q = f
		r = 16
		goto a
	}
	d5 = lQ
	goto cl
hq:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 16
	x5 = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x6 = *(*int32)(unsafe.Add(a, uint32(d0)))
	x7 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	x8 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	x9 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	g3 = x6
	g4 = x7
	g5 = x8
	lK = x9
	goto hr
hz:
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = 0
	yq = m.G2
	yr = m.G2
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = ys + 4
	yt = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = g3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = d2
	yu = m.G2
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yu))) = yw + 16
	lQ = 0
	goto Y
hs:
	yb = m.G2
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	*(*int32)(unsafe.Add(a, uint32(yb))) = yd - 4
	ye = m.G2
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	lL = yg
	goto ht
hu:
	yi = m.G0
	aO = yi - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = g4
	g6 = aO + 8
	d1 = aO + 4
	d2 = aO
	goto hv
hw:
	lN = 1
	m.StepsLeft = b - 1
	yk = Fn9706(m, g3, g6, lN, d1)
	a = m.M
	b = m.StepsLeft
	yl = m.G1
	if yl == lN {
		goto hz
	}
	d3 = yk
	goto hx
hy:
	if d3 != 0 {
		goto hA
	}
	yn = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	lP = yn
hB:
	m.G0 = d2 + 16
	lQ = lP
	goto Y
hA:
	if d3 == 76 {
		goto hC
	}
	lO = d3
hD:
	*(*int32)(unsafe.Add(a, _consts[103])) = lO
	lP = -1
	goto hB
hC:
	lO = 8
	goto hD
cm:
	N = 0
	U = aN
	V = d5
	W = f
	goto g
co:
	if !(L < 0) {
		lS = 0
		goto cp
	}
	N = 3
	U = g7
	V = L
	W = g8
	goto g
cr:
	yB = base.B2i32(uint32(L) <= uint32(T))
	if uint32(L) <= uint32(T) {
		l7 = T
		ec = yB
		ed = g9
		goto cy
	}
	d6 = c + 4384 + T
	aP = L - T
	goto cs
ct:
	lU = 0
	yD = m.G1
	if yD == 2 {
		goto hE
	}
	ha = x
	hb = d6
	hc = aP
	lV = lU
hF:
	yM = m.G1
	if yM == 2 {
		goto hG
	}
	lW = lU
hH:
	yT = m.G1
	if yT == 0 {
		goto hI
	}
	hd = hb
	d8 = hc
	d9 = lV
hJ:
	yV = m.G1
	lX = 0
	if base.B2i32(yV == lX)|base.B2i32(lW == lX) != 0 {
		goto hK
	}
	ea = d8
hL:
	yY = m.G1
	if yY == 0 {
		goto hM
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	y9 = m.G1
	if y9 == 1 {
		h = T
		i = d6
		j = L
		k = e
		l = s
		n = w
		o = u
		p = x
		q = aP
		r = 17
		goto a
	}
	bJ = l3
	goto cu
hE:
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG - 16
	yH = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(yH)))
	yI = *(*int32)(unsafe.Add(a, uint32(d7)))
	yJ = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	yL = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	ha = yI
	hb = yJ
	hc = yK
	lV = yL
	goto hF
hN:
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = 0
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 + 4
	y5 = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ha
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = d9
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 + 16
	l3 = 0
	goto Z
hG:
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP - 4
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	lW = yS
	goto hH
hI:
	yU = m.G0
	aQ = yU - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = hc
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = hb
	hd = aQ + 8
	d8 = aQ + 4
	d9 = aQ
	goto hJ
hK:
	lY = 1
	m.StepsLeft = b - 1
	yW = Fn9708(m, ha, hd, lY, d8)
	a = m.M
	b = m.StepsLeft
	yX = m.G1
	if yX == lY {
		goto hN
	}
	ea = yW
	goto hL
hM:
	if ea != 0 {
		goto hO
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	l2 = yZ
hP:
	m.G0 = d9 + 16
	l3 = l2
	goto Z
hO:
	if ea == 76 {
		goto hQ
	}
	lZ = ea
hR:
	*(*int32)(unsafe.Add(a, _consts[103])) = lZ
	l2 = -1
	goto hP
hQ:
	lZ = 8
	goto hR
cv:
	l4 = T + bJ
	l5 = base.B2i32(0 <= bJ)
	if 0 <= bJ {
		T = l4
		lT = l5
		g9 = aP
		goto cq
	}
	l6 = l4
	he = l5
	goto cw
cx:
	N = 4
	U = he
	V = L
	W = aP
	goto g
cz:
	bK = l7
	goto cA
cB:
	l8 = 0
	ze = m.G1
	if ze == 2 {
		goto hS
	}
	hf = s
	hg = bK
	hh = 1024
	l9 = l8
hT:
	zn = m.G1
	if zn == 2 {
		goto hU
	}
	ma = l8
hV:
	zu = m.G1
	if zu == 0 {
		goto hW
	}
	hi = hg
	ef = hh
	eg = l9
hX:
	zw = m.G1
	mb = 0
	if base.B2i32(zw == mb)|base.B2i32(ma == mb) != 0 {
		goto hY
	}
	eh = ef
hZ:
	zz = m.G1
	if zz == 0 {
		goto h0
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	zK = m.G1
	if zK == 1 {
		h = bK
		i = ec
		j = L
		k = e
		l = s
		n = w
		o = u
		p = x
		q = ed
		r = 18
		goto a
	}
	ej = mf
	goto cC
hS:
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh - 16
	zi = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(zi)))
	zj = *(*int32)(unsafe.Add(a, uint32(ee)))
	zk = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	zl = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	hf = zj
	hg = zk
	hh = zl
	l9 = zm
	goto hT
h1:
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = 0
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF + 4
	zG = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = hf
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = eg
	zH = m.G2
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = zJ + 16
	mf = 0
	goto aa
hU:
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq - 4
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	ma = zt
	goto hV
hW:
	zv = m.G0
	aR = zv - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = hh
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = hg
	hi = aR + 8
	ef = aR + 4
	eg = aR
	goto hX
hY:
	mc = 1
	m.StepsLeft = b - 1
	zx = Fn9706(m, hf, hi, mc, ef)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == mc {
		goto h1
	}
	eh = zx
	goto hZ
h0:
	if eh != 0 {
		goto h2
	}
	zA = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	me = zA
h3:
	m.G0 = eg + 16
	mf = me
	goto aa
h2:
	if eh == 76 {
		goto h4
	}
	md = eh
h5:
	*(*int32)(unsafe.Add(a, _consts[103])) = md
	me = -1
	goto h3
h4:
	md = 8
	goto h5
cD:
	mg = zL
	goto cE
cF:
	mh = bK
	goto cG
cH:
	m.StepsLeft = b - 1
	zO = Fn9702(m, s)
	a = m.M
	b = m.StepsLeft
	zP = m.G1
	if zP == 1 {
		h = N
		i = U
		j = V
		k = e
		l = s
		n = w
		o = u
		p = x
		q = W
		r = 19
		goto a
	}
	goto cI
cJ:
	m.StepsLeft = b - 1
	zR = Fn9702(m, x)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		h = N
		i = U
		j = V
		k = e
		l = s
		n = w
		o = u
		p = x
		q = W
		r = 20
		goto a
	}
	goto cK
cL:
	if N == 0 {
		mX = N
		hD = U
		hE = V
		eF = e
		hF = s
		eG = w
		hG = u
		hH = x
		hI = W
		goto cY
	}
	ek = c + 144
	goto cM
cN:
	el = 0
	zV = m.G1
	if zV == 2 {
		goto h6
	}
	bL = ek
	mi = el
	mj = el
	en = el
h7:
	z4 = m.G1
	if z4 == 2 {
		goto h8
	}
	eo = el
h9:
	Ab = m.G1
	if Ab == 0 {
		goto ia
	}
	ep = mi
	bM = mj
ib:
	Ad = m.G1
	if Ad == 0 {
		goto ic
	}
	bN = ep
id:
	Ae = m.G1
	ml = 0
	if base.B2i32(Ae == ml)|base.B2i32(eo == ml) != 0 {
		goto ie
	}
	hj = bL
ig:
	Ah = m.G1
	if Ah == 0 {
		et = hj
		mq = bN
		mr = en
		goto ih
	}
	eq = hj
	mn = bN
ii:
	Ai = m.G1
	if Ai == 0 {
		goto ij
	}
	er = mn
	es = en
ik:
	Ak = m.G1
	if base.B2i32(Ak == 0)|base.B2i32(eo == 1) != 0 {
		goto il
	}
	mp = eq
im:
	et = mp
	mq = er
	mr = es
ih:
	An = m.G1
	if An == 0 {
		goto in
	}
	hk = mq
	hl = mr
io:
	Ao = m.G1
	if Ao == 0 {
		goto ip
	}
	eu = hk
iq:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(eo == 2) != 0 {
		goto ir
	}
	mt = eu
is:
	mu = mt
it:
	At = m.G1
	if At == 0 {
		goto iu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	AD = m.G1
	if AD == 1 {
		h = N
		i = U
		j = V
		k = ek
		l = s
		n = w
		o = u
		p = x
		q = W
		r = 21
		goto a
	}
	mw = mv
	goto cO
h6:
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY - 16
	zZ = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(zZ)))
	z0 = *(*int32)(unsafe.Add(a, uint32(em)))
	z1 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	z2 = *(*int32)(unsafe.Add(a, uint32(em)+12))
	z3 = *(*int32)(unsafe.Add(a, uint32(em)+4))
	bL = z0
	mi = z3
	mj = z1
	en = z2
	goto h7
x:
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = hp
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay + 4
	Az = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = hm
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = hn
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = ho
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC + 16
	mv = 0
	goto ab
h8:
	z5 = m.G2
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(z5))) = z7 - 4
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	eo = Aa
	goto h9
ia:
	Ac = m.G0
	mk = Ac - 16
	m.G0 = mk
	ep = 0
	bM = mk
	goto ib
ic:
	if ep != 0 {
		eq = bL
		mn = ep
		goto ii
	}
	bN = bM + 12
	goto id
ie:
	mm = 1
	m.StepsLeft = b - 1
	Af = Fn9722(m, bL, bN, 18889108, 18889112, mm)
	a = m.M
	b = m.StepsLeft
	Ag = m.G1
	if Ag == mm {
		hm = bL
		hn = bN
		ho = en
		hp = 0
		goto x
	}
	hj = Af
	goto ig
ij:
	Aj = *(*int32)(unsafe.Add(a, _consts[101]))
	er = bM + 12
	es = Aj
	goto ik
il:
	m.StepsLeft = b - 1
	Al = Fn9741(m, eq, er, 18889108, es)
	a = m.M
	b = m.StepsLeft
	mo = 1
	Am = m.G1
	if Am == mo {
		hm = eq
		hn = er
		ho = es
		hp = mo
		goto x
	}
	mp = Al
	goto im
in:
	ms = -1
	hk = ms
	hl = base.B2i32(et != ms)
	goto io
ip:
	if hl != 0 {
		Ap = *(*int32)(unsafe.Add(a, _consts[102]))
		eu = Ap
		goto iq
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 44
	mu = hk
	goto it
ir:
	m.StepsLeft = b - 1
	Ar = Fn9716(m, et, eu)
	a = m.M
	b = m.StepsLeft
	As = m.G1
	if As == 1 {
		hm = et
		hn = eu
		ho = hl
		hp = 2
		goto x
	}
	mt = Ar
	goto is
iu:
	m.G0 = bM + 16
	mv = mu
	goto ab
cP:
	bO = ew
	goto cQ
cR:
	AG = m.G1
	if AG == 2 {
		goto iv
	}
	d = bO
	my = t
iw:
	AN = m.G1
	if AN == 2 {
		goto ix
	}
	mz = t
iy:
	AU = m.G1
	if AU == 0 {
		goto iz
	}
	bP = my
	mB = t
iA:
	AW = m.G1
	if AW == 0 {
		goto iB
	}
iC:
	A3 = m.G1
	mU = 0
	if base.B2i32(A3 == mU)|base.B2i32(mz == mU) != 0 {
		goto iD
	}
iE:
	A5 = m.G1
	if A5 == 0 {
		goto iF
	}
iG:
	A6 = m.G1
	if A6 == 0 {
		goto iH
	}
c:
	A7 = m.G1
	if A7 == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Bh = m.G1
	if Bh == 1 {
		h = at
		i = aS
		j = aT
		k = bO
		l = aU
		n = aV
		o = u
		p = aW
		q = aX
		r = 22
		goto a
	}
	hC = mW
	goto cS
iv:
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ - 8
	AK = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(AK)))
	AL = *(*int32)(unsafe.Add(a, uint32(mx)))
	AM = *(*int32)(unsafe.Add(a, uint32(mx)+4))
	d = AL
	my = AM
	goto iw
iJ:
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = 0
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc + 4
	Bd = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = d
	*(*int32)(unsafe.Add(a, uint32(mV)+4)) = bP
	Be = m.G2
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = Bg + 8
	mW = 0
	goto ac
ix:
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ - 4
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	mz = AT
	goto iy
iz:
	AV = m.G0
	mA = AV - 16
	m.G0 = mA
	bP = mA
	mB = at - 1
	goto iA
iB:
	switch mB {
	case 0:
		goto iG
	case 1:
		goto iK
	case 2:
		goto iL
	case 3:
		goto iM
	case 4:
		goto iN
	case 5:
		goto iO
	case 6:
		goto iP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = at
	goto iC
iP:
	mC = *(*int32)(unsafe.Add(a, _consts[103]))
	AZ = *(*int32)(unsafe.Add(a, _consts[108]))
	if AZ != 0 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 18889156
iQ:
	if uint32(mC) <= 76 {
		goto iR
	}
	mD = 0
iS:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(mD<<1)+uint32(_consts[109]))))
	bQ = X + 18663584
	hq = 1023
	if (d^bQ)&3 != 0 {
		goto iT
	}
	if bQ&3 == 0 {
		goto iU
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mE)
	if mE == 0 {
		goto iV
	}
	hr = d + 1
	mF = 1022
	hs = X + 18663585
	if hs&3 == 0 {
		ai = hr
		Y = hs
		aj = mF
		bR = 1
		goto l
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[111]))))
	*(*uint8)(unsafe.Add(a, uint32(hr))) = uint8(mG)
	if mG == 0 {
		aY = hr
		aZ = hs
		a0 = mF
		goto f
	}
	ht = d + 2
	mH = 1021
	hu = X + 18663586
	if hu&3 == 0 {
		ai = ht
		Y = hu
		aj = mH
		bR = 1
		goto l
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[112]))))
	*(*uint8)(unsafe.Add(a, uint32(ht))) = uint8(mI)
	if mI == 0 {
		aY = ht
		aZ = hu
		a0 = mH
		goto f
	}
	mJ = 3
	hv = d + mJ
	mK = 1020
	hw = X + 18663587
	if hw&mJ == 0 {
		ai = hv
		Y = hw
		aj = mK
		bR = 1
		goto l
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(mL)
	if mL == 0 {
		aY = hv
		aZ = hw
		a0 = mK
		goto f
	}
	ai = d + 4
	Y = X + 18663588
	aj = 1019
	bR = 1
l:
	if bR == 0 {
		eB = ai
		eC = Y
		goto y
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if A0 == 0 {
		bS = ai
		bT = Y
		bU = aj
		goto z
	}
	if uint32(aj) < 4 {
		bS = ai
		bT = Y
		bU = aj
		goto z
	}
	ex = ai
	ey = Y
	hx = aj
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ey)))
	mM = -2139062144
	if (16843008-hy|hy)&mM != mM {
		aY = ex
		aZ = ey
		a0 = hx
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = hy
	hz = 4
	mN = ex + hz
	mO = ey + hz
	hA = hx - hz
	if 3 < uint32(hA) {
		ex = mN
		ey = mO
		hx = hA
		goto iW
	}
	bS = mN
	bT = mO
	bU = hA
z:
	if bU == 0 {
		eB = bS
		eC = bT
		goto y
	}
	aY = bS
	aZ = bT
	a0 = bU
f:
	ez = aY
	eA = aZ
	mP = a0
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(mQ)
	if mQ == 0 {
		eB = ez
		eC = eA
		goto y
	}
	hB = 1
	mR = ez + hB
	mS = eA + hB
	mT = mP - hB
	if mT != 0 {
		ez = mR
		eA = mS
		mP = mT
		goto iX
	}
	eB = mR
	eC = mS
y:
	A1 = 0
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(A1)
	m.StepsLeft = b - 1
	A2 = Fn9833(m, eC)
	a = m.M
	b = m.StepsLeft
	goto c
iO:
	Hn = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(d)+47)) = Hn
	Ho = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Ho
	Hp = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Hp
	Hq = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Hq
	Hr = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Hr
	Hs = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Hs
	Ht = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(d))) = Ht
	goto c
iN:
	Hg = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(d)+46)) = Hg
	Hh = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Hh
	Hi = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Hi
	Hj = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Hj
	Hk = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Hk
	Hl = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Hl
	Hm = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(d))) = Hm
	goto c
iM:
	AY = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(d)+31)) = AY
	Hc = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Hc
	Hd = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Hd
	He = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = He
	Hf = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(d))) = Hf
	goto c
iL:
	AX = int32(*(*uint16)(unsafe.Add(a, _consts[133])))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(AX)
	G8 = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G8
	G9 = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G9
	Ha = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Ha
	Hb = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(d))) = Hb
	goto c
iK:
	G4 = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(d)+21)) = G4
	G5 = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G5
	G6 = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G6
	G7 = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(d))) = G7
	goto c
iR:
	mD = mC
	goto iS
iT:
	bS = d
	bT = bQ
	bU = hq
	goto z
iU:
	ai = d
	Y = bQ
	aj = hq
	bR = 1
	goto l
iV:
	aY = d
	aZ = bQ
	a0 = hq
	goto f
iD:
	m.StepsLeft = b - 1
	Fn4006(m, 16906595, bP)
	a = m.M
	b = m.StepsLeft
	A4 = m.G1
	if A4 == 1 {
		goto iJ
	}
	goto iE
iF:
	base.Wasm_trap_unreachable()
	for {
	}
iH:
	Hu = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(d)+22)) = Hu
	Hv = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Hv
	Hw = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Hw
	Hx = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(d))) = Hx
	goto c
iI:
	m.G0 = bP + 16
	mW = d
	goto ac
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 144
	Bj = *(*int32)(unsafe.Add(a, _consts[107]))
	eD = Bj
	eE = c + 32
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn3986(m, eD, 16818906, eE)
	a = m.M
	b = m.StepsLeft
	Bl = m.G1
	if Bl == 1 {
		h = eD
		i = aS
		j = aT
		k = bO
		l = aU
		n = aV
		o = eE
		p = aW
		q = aX
		r = 23
		goto a
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	eH = mX
	goto c0
c1:
	hJ = 0
	Bp = m.G1
	if Bp == 2 {
		goto iY
	}
	eI = eH
	hL = hJ
	mY = hJ
iZ:
	Bx = m.G1
	if Bx == 2 {
		goto i0
	}
	mZ = hJ
i1:
	BE = m.G1
	if BE == 0 {
		goto i2
	}
	a1 = mY
i3:
	BG = m.G1
	m0 = 0
	if base.B2i32(BG == m0)|base.B2i32(mZ == m0) != 0 {
		goto i4
	}
	hM = hL
i5:
	BJ = m.G1
	if BJ == 0 {
		goto i6
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	BT = m.G1
	if BT == 1 {
		h = eH
		i = hD
		j = hE
		k = eF
		l = hF
		n = eG
		o = hG
		p = hH
		q = hI
		r = 24
		goto a
	}
	hO = m1
	goto c2
iY:
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs - 12
	Bt = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bu = *(*int32)(unsafe.Add(a, uint32(hK)))
	Bv = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	Bw = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	eI = Bu
	hL = Bw
	mY = Bv
	goto iZ
i7:
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BL))) = 0
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO + 4
	BP = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = eI
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(hN)+8)) = hL
	BQ = m.G2
	BR = m.G2
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = BS + 12
	m1 = 0
	goto ad
i0:
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA - 4
	BB = m.G2
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	mZ = BD
	goto i1
i2:
	m.StepsLeft = b - 1
	BF = Fn9833(m, eI)
	a = m.M
	b = m.StepsLeft
	a1 = BF + 1
	goto i3
i4:
	m.StepsLeft = b - 1
	BH = Fn4585(m, a1)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		goto i7
	}
	hM = BH
	goto i5
i6:
	if a1 == 0 {
		goto ae
	}
	if a1 == 0 {
		goto ae
	}
	base.MemoryCopy(m, hM, eI, a1)
ae:
	m1 = hM
	goto ad
c3:
	BV = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(BV+20))) = hO
	m.G0 = c + 5408
	na = eG
	goto J
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hP
	BX = *(*int32)(unsafe.Add(a, _consts[107]))
	hQ = BX
	hR = c + 16
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn3986(m, hQ, 16995773, hR)
	a = m.M
	b = m.StepsLeft
	BZ = m.G1
	if BZ == 1 {
		h = hQ
		i = m3
		j = m4
		k = m5
		l = m6
		n = m7
		o = hR
		p = m8
		q = m9
		r = 25
		goto a
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = hS
	goto aC
aD:
	Cd = m.G1
	if Cd == 2 {
		goto i8
	}
	ni = 0
	hX = 1
	nj = hU
i9:
	Cl = m.G1
	if Cl == 2 {
		goto ja
	}
	nk = hV
jb:
	Cs = m.G1
	if Cs == 0 {
		goto jc
	}
	eO = ni
	h2 = nj
jd:
	CH = m.G1
	if eO != 0 {
		goto je
	}
	nv = 1
jf:
	if nv != 0 {
		goto jg
	}
jh:
	CL = m.G1
	if CL == 0 {
		goto ji
	}
af:
	CX = m.G1
	if CX == 1 {
		b9 = a2
		ca = a3
		cb = F
		cc = eJ
		cd = bV
		ce = 2
		goto d
	}
	goto aE
i8:
	Ce = m.G2
	Cf = m.G2
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = Cg - 12
	Ch = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(Ch)))
	Ci = *(*int32)(unsafe.Add(a, uint32(hW)))
	Cj = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	Ck = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	ni = Cj
	hX = Ci
	nj = Ck
	goto i9
jj:
	CO = m.G2
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(CP))) = nx
	CQ = m.G2
	CR = m.G2
	CS = *(*int32)(unsafe.Add(a, uint32(CR)))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CS + 4
	CT = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(CT)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = hX
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(h3)+8)) = h2
	CU = m.G2
	CV = m.G2
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	*(*int32)(unsafe.Add(a, uint32(CU))) = CW + 12
	goto af
ja:
	Cm = m.G2
	Cn = m.G2
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = Co - 4
	Cp = m.G2
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	nk = Cr
	goto jb
jc:
	Ct = m.G0
	nl = 16
	hY = Ct - nl
	m.G0 = hY
	nm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(hY)+12)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(nm+8)))
	no = *(*int32)(unsafe.Add(a, uint32(nn+nl)))
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	if Cu&128 != 0 {
		goto jk
	}
	eK = no
jl:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if Cw&2 == 0 {
		goto jm
	}
	ns = eK
jn:
	au = 0
	bX = *(*int32)(unsafe.Add(a, uint32(ns-8)))
	if bX == au {
		Z = au
		goto b
	}
	CB = *(*int32)(unsafe.Add(a, uint32(bX)))
	switch int32(uint32(CB)>>12)&31 - 1 {
	case 0:
		goto jo
	case 1:
		goto jp
	default:
		Z = au
	case 5:
		goto jq
	}
b:
	eN = Z
A:
	eO = eN
	h2 = hY
	goto jd
jk:
	hZ = nn + 44
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(hZ)))
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	if Cv&128 != 0 {
		hZ = hZ + 28
		goto jr
	}
	eK = np
	goto jl
jm:
	h0 = eK
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h0-8)))
	if eL == 0 {
		goto B
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(eL)))
	switch int32(uint32(Cx)>>12)&31 - 1 {
	case 0:
		Z = eL
		goto b
	default:
	case 5:
		goto jt
	}
B:
	Cz = *(*int32)(unsafe.Add(a, uint32(h0-4)))
	h1 = Cz & -4
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if CA&2 == 0 {
		h0 = h1
		goto js
	}
	ns = h1
	goto jn
jt:
	nq = *(*int32)(unsafe.Add(a, uint32(eL+8)))
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	if Cy&15 != 0 {
		goto B
	}
	nr = *(*int32)(unsafe.Add(a, uint32(nq+12)))
	if nr != 0 {
		Z = nr
		goto b
	}
	goto B
jp:
	eM = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	if eM == 0 {
		Z = au
		goto b
	}
	CE = *(*int32)(unsafe.Add(a, uint32(eM)))
	switch int32(uint32(CE)>>12)&31 - 1 {
	case 0:
		goto ju
	default:
		Z = au
		goto b
	case 5:
		goto jv
	}
jo:
	eN = bX
	goto A
jq:
	nt = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	if CC&15 != 0 {
		Z = au
		goto b
	}
	CD = *(*int32)(unsafe.Add(a, uint32(nt+12)))
	eN = CD
	goto A
ju:
	Z = eM
	goto b
jv:
	nu = *(*int32)(unsafe.Add(a, uint32(eM+8)))
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(nu))))
	if CF&15 != 0 {
		Z = au
		goto b
	}
	CG = *(*int32)(unsafe.Add(a, uint32(nu+12)))
	eN = CG
	goto A
je:
	nv = CH
	goto jf
jg:
	CI = m.G1
	nw = 0
	if base.B2i32(CI == nw)|base.B2i32(nk == nw) != 0 {
		goto jw
	}
jx:
	CK = m.G1
	if CK == 0 {
		goto jy
	}
	goto jh
jw:
	nx = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16882294, nx)
	a = m.M
	b = m.StepsLeft
	CJ = m.G1
	if CJ == 1 {
		goto jj
	}
	goto jx
jy:
	base.Wasm_trap_unreachable()
	for {
	}
ji:
	ny = 16
	nz = eO + ny
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(nz))))
	CN = hX&7 | CM&240
	*(*uint8)(unsafe.Add(a, uint32(nz))) = uint8(CN)
	m.G0 = h2 + ny
	goto af
aF:
	nA = a2 + 16
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	if CZ&32 != 0 {
		goto jz
	}
	nB = nA
jA:
	nC = a3 + 16
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	C1 = base.B2i32(nD&32 == 0)
	if nD&32 == 0 {
		goto jB
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = C2
jC:
	ak = nE
	h4 = C1
	bY = nB
	goto aG
jz:
	C0 = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = C0
	goto jA
jB:
	nE = nC
	goto jC
aH:
	av = 0
	C4 = m.G1
	if C4 == 2 {
		goto jD
	}
	bZ = bY
	nF = av
	nG = av
	nH = av
jE:
	Dd = m.G1
	if Dd == 2 {
		goto jF
	}
	eQ = av
jG:
	Dk = m.G1
	if Dk == 0 {
		goto jH
	}
	b1 = nF
	ia = nG
	a5 = nH
jI:
	Dp = m.G1
	if Dp == 0 {
		goto jJ
	}
	ib = ia
jK:
	Dr = m.G1
	nS = 0
	if base.B2i32(Dr == nS)|base.B2i32(eQ == nS) != 0 {
		goto jL
	}
jM:
	D4 = m.G1
	if D4 == 0 {
		goto jN
	}
	e0 = ib
jO:
	D5 = m.G1
	if base.B2i32(D5 == 0)|base.B2i32(eQ == 1) != 0 {
		goto jP
	}
	iA = bZ
jQ:
	Fi = m.G1
	if base.B2i32(Fi == 0)|base.B2i32(eQ == 2) != 0 {
		goto jR
	}
jS:
	Fk = m.G1
	if Fk == 0 {
		goto jT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fu = m.G1
	if Fu == 1 {
		b9 = ak
		ca = h4
		cb = F
		cc = bY
		cd = bV
		ce = 3
		goto d
	}
	iE = on
	goto aI
jD:
	C5 = m.G2
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	*(*int32)(unsafe.Add(a, uint32(C5))) = C7 - 16
	C8 = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(C8)))
	C9 = *(*int32)(unsafe.Add(a, uint32(eP)))
	Da = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	Db = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	Dc = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	bZ = C9
	nF = Db
	nG = Dc
	nH = Da
	goto jE
C:
	Fl = m.G2
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	*(*int32)(unsafe.Add(a, uint32(Fm))) = iD
	Fn = m.G2
	Fo = m.G2
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	*(*int32)(unsafe.Add(a, uint32(Fn))) = Fp + 4
	Fq = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(Fq)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = iB
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = a5
	Fr = m.G2
	Fs = m.G2
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	*(*int32)(unsafe.Add(a, uint32(Fr))) = Ft + 16
	on = 0
	goto ag
jF:
	De = m.G2
	Df = m.G2
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	*(*int32)(unsafe.Add(a, uint32(De))) = Dg - 4
	Dh = m.G2
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)))
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	eQ = Dj
	goto jG
jH:
	Dl = m.G0
	h5 = Dl - 16
	m.G0 = h5
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if nI == 0 {
		goto jU
	}
	nJ = ak
	nK = nI
	eR = 0
	b0 = ak + 1
jV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eR != 0 {
		goto jW
	}
	nL = b0 - 1
jX:
	eS = nK & 255
	if eS != 46 {
		goto jY
	}
	nM = nL
jZ:
	Dm = base.B2i32(eS == 47)
	if eS == 47 {
		goto j0
	}
	h6 = nM
j1:
	if eS == 47 {
		goto j2
	}
	h7 = nJ
j3:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	nO = b0 + 1
	if nN != 0 {
		nJ = h7
		nK = nN
		eR = h6
		b0 = nO
		goto jV
	}
	eT = h7
	h8 = h6
	nP = nO - 1
j4:
	if h8 != 0 {
		goto j5
	}
	h9 = nP
j6:
	eU = h9 - eT
	a4 = h5 - (eU+21)&-16
	m.G0 = a4
	Dn = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	*(*uint8)(unsafe.Add(a, uint32(a4)+4)) = uint8(Dn)
	Do = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Do
	if eT == h9 {
		goto ah
	}
	if eU == 0 {
		goto ah
	}
	base.MemoryCopy(m, a4+5, eT, eU)
ah:
	nQ = 0
	*(*uint8)(unsafe.Add(a, uint32(eU+a4+5))) = uint8(nQ)
	*(*int32)(unsafe.Add(a, _consts[148])) = 16896961
	b1 = nQ
	ia = a4
	a5 = h5
	goto jI
jU:
	eT = ak
	h8 = 0
	nP = ak
	goto j4
jW:
	nL = eR
	goto jX
jY:
	nM = eR
	goto jZ
j0:
	h6 = 0
	goto j1
j2:
	h7 = b0
	goto j3
j5:
	h9 = h8
	goto j6
jJ:
	if b1 == 0 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = 16896984
	e0 = ia
	goto jO
j8:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(a5))) = nR
	ib = nR
	goto jK
j7:
	Dq = 18888784
	nR = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = 0
	goto j8
jL:
	nT = 0
	Ds = m.G1
	if Ds == 2 {
		goto j9
	}
	b2 = 16819237
	eV = a5
	nU = nT
ka:
	DA = m.G1
	if DA == 2 {
		goto kb
	}
	eW = nT
kc:
	DH = m.G1
	if DH == 0 {
		goto kd
	}
	eX = nU
ke:
	DJ = m.G1
	nV = 0
	if base.B2i32(DJ == nV)|base.B2i32(eW == nV) != 0 {
		goto kf
	}
	eY = eV
kg:
	DM = m.G1
	if DM == 0 {
		goto kh
	}
	eZ = eX
ki:
	DO = m.G1
	if base.B2i32(DO == 0)|base.B2i32(eW == 1) != 0 {
		goto kj
	}
	ie = b2
kk:
	DR = m.G1
	if base.B2i32(DR == 0)|base.B2i32(eW == 2) != 0 {
		goto kl
	}
km:
	DT = m.G1
	if DT == 0 {
		goto kn
	}
ko:
	D3 = m.G1
	if D3 == 1 {
		iB = bZ
		iC = ib
		iD = 0
		goto C
	}
	goto jM
j9:
	Dt = m.G2
	Du = m.G2
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	*(*int32)(unsafe.Add(a, uint32(Dt))) = Dv - 12
	Dw = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(Dw)))
	Dx = *(*int32)(unsafe.Add(a, uint32(ic)))
	Dy = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	Dz = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	b2 = Dx
	eV = Dz
	nU = Dy
	goto ka
D:
	DU = m.G2
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = ij
	DW = m.G2
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DW))) = DY + 4
	DZ = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(DZ)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = ig
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(ik)+8)) = ii
	D0 = m.G2
	D1 = m.G2
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	*(*int32)(unsafe.Add(a, uint32(D0))) = D2 + 12
	goto ko
kb:
	DB = m.G2
	DC = m.G2
	DD = *(*int32)(unsafe.Add(a, uint32(DC)))
	*(*int32)(unsafe.Add(a, uint32(DB))) = DD - 4
	DE = m.G2
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	eW = DG
	goto kc
kd:
	DI = m.G0
	id = DI - 16
	m.G0 = id
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = eV
	eX = id
	goto ke
kf:
	m.StepsLeft = b - 1
	DK = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	DL = m.G1
	if DL == 1 {
		ig = b2
		ih = eV
		ii = eX
		ij = 0
		goto D
	}
	eY = DK
	goto kg
kh:
	DN = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eZ = DN
	goto ki
kj:
	m.StepsLeft = b - 1
	DP = Fn7432(m, eY, b2, eZ)
	a = m.M
	b = m.StepsLeft
	nW = 1
	DQ = m.G1
	if DQ == nW {
		ig = b2
		ih = eY
		ii = eZ
		ij = nW
		goto D
	}
	ie = DP
	goto kk
kl:
	nX = 2
	m.StepsLeft = b - 1
	Fn4082(m, nX, ie)
	a = m.M
	b = m.StepsLeft
	DS = m.G1
	if DS == 1 {
		ig = ie
		ih = eY
		ii = eZ
		ij = nX
		goto D
	}
	goto km
kn:
	base.Wasm_trap_unreachable()
	for {
	}
jN:
	base.Wasm_trap_unreachable()
	for {
	}
jP:
	D6 = m.G1
	if D6 == 2 {
		goto kp
	}
	nZ = b1
	n0 = av
kq:
	Ed = m.G1
	if Ed == 2 {
		goto kr
	}
	n1 = av
ks:
	Ek = m.G1
	if Ek == 0 {
		goto kt
	}
	e1 = nZ
	a6 = n0
	n2 = av
ku:
	Em = m.G1
	if Em == 0 {
		goto kv
	}
	ir = e1
kw:
	Et = m.G1
	od = 0
	if base.B2i32(Et == od)|base.B2i32(n1 == od) != 0 {
		goto kx
	}
ky:
	E6 = m.G1
	if E6 == 0 {
		goto kz
	}
	oj = ir
kA:
	E7 = m.G1
	if E7 == 0 {
		goto kB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	om = 1
	Fh = m.G1
	if Fh == om {
		iB = bZ
		iC = e0
		iD = om
		goto C
	}
	iA = ol
	goto jQ
kp:
	D7 = m.G2
	D8 = m.G2
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	*(*int32)(unsafe.Add(a, uint32(D7))) = D9 - 8
	Ea = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(Ea)))
	Eb = *(*int32)(unsafe.Add(a, uint32(nY)))
	Ec = *(*int32)(unsafe.Add(a, uint32(nY)+4))
	nZ = Eb
	n0 = Ec
	goto kq
kC:
	E8 = m.G2
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	*(*int32)(unsafe.Add(a, uint32(E9))) = 0
	Fa = m.G2
	Fb = m.G2
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	*(*int32)(unsafe.Add(a, uint32(Fa))) = Fc + 4
	Fd = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(Fd)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = ir
	*(*int32)(unsafe.Add(a, uint32(ok)+4)) = a6
	Fe = m.G2
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(Fe))) = Fg + 8
	ol = 0
	goto ai
kr:
	Ee = m.G2
	Ef = m.G2
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(Ee))) = Eg - 4
	Eh = m.G2
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	n1 = Ej
	goto ks
kt:
	El = m.G0
	il = El - 16
	m.G0 = il
	*(*int32)(unsafe.Add(a, _consts[148])) = 16896984
	e1 = 0
	a6 = il
	n2 = il
	goto ku
kv:
	if e1 != 0 {
		oj = e1
		goto kA
	}
	En = 18888784
	aa = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = 0
	if aa&3 == 0 {
		a7 = aa
		goto m
	}
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if Eo == 0 {
		goto kD
	}
	e2 = aa + 1
	if e2&3 == 0 {
		a7 = e2
		goto m
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if Ep == 0 {
		b3 = e2
		goto n
	}
	e3 = aa + 2
	if e3&3 == 0 {
		a7 = e3
		goto m
	}
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if Eq == 0 {
		b3 = e3
		goto n
	}
	n3 = 3
	e4 = aa + n3
	if e4&n3 == 0 {
		a7 = e4
		goto m
	}
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if Er == 0 {
		b3 = e4
		goto n
	}
	im = aa + 4
	if im&3 != 0 {
		b3 = im
		goto n
	}
	a7 = im
m:
	n4 = a7 - 5
	n5 = a7 - 4
kE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = 4
	n7 = n4 + n6
	in = n5 + n6
	n8 = *(*int32)(unsafe.Add(a, uint32(in)))
	n9 = -2139062144
	if (16843008-n8|n8)&n9 == n9 {
		n4 = n7
		n5 = in
		goto kE
	}
	oa = n7
	io = in
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = 1
	oc = oa + ob
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(io))))
	if Es != 0 {
		oa = oc
		io = io + ob
		goto kF
	}
	b3 = oc
n:
	ip = b3 - aa
kG:
	iq = n2 - (ip+16)&-16
	m.G0 = iq
	e5 = ip + 1
	if e5 == 0 {
		goto aj
	}
	if e5 == 0 {
		goto aj
	}
	base.MemoryCopy(m, iq, aa, e5)
aj:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(a6))) = iq
	ir = e5
	goto kw
kD:
	ip = 0
	goto kG
kx:
	oe = 0
	Eu = m.G1
	if Eu == 2 {
		goto kH
	}
	b4 = 16819237
	e6 = a6
	of = oe
kI:
	EC = m.G1
	if EC == 2 {
		goto kJ
	}
	e7 = oe
kK:
	EJ = m.G1
	if EJ == 0 {
		goto kL
	}
	e8 = of
kM:
	EL = m.G1
	og = 0
	if base.B2i32(EL == og)|base.B2i32(e7 == og) != 0 {
		goto kN
	}
	e9 = e6
kO:
	EO = m.G1
	if EO == 0 {
		goto kP
	}
	fa = e8
kQ:
	EQ = m.G1
	if base.B2i32(EQ == 0)|base.B2i32(e7 == 1) != 0 {
		goto kR
	}
	iu = b4
kS:
	ET = m.G1
	if base.B2i32(ET == 0)|base.B2i32(e7 == 2) != 0 {
		goto kT
	}
kU:
	EV = m.G1
	if EV == 0 {
		goto kV
	}
kW:
	E5 = m.G1
	if E5 == 1 {
		goto kC
	}
	goto ky
kH:
	Ev = m.G2
	Ew = m.G2
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = Ex - 12
	Ey = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(Ey)))
	Ez = *(*int32)(unsafe.Add(a, uint32(is)))
	EA = *(*int32)(unsafe.Add(a, uint32(is)+8))
	EB = *(*int32)(unsafe.Add(a, uint32(is)+4))
	b4 = Ez
	e6 = EB
	of = EA
	goto kI
E:
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EX))) = iy
	EY = m.G2
	EZ = m.G2
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	*(*int32)(unsafe.Add(a, uint32(EY))) = E0 + 4
	E1 = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iv
	*(*int32)(unsafe.Add(a, uint32(iz)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(iz)+8)) = ix
	E2 = m.G2
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4 + 12
	goto kW
kJ:
	ED = m.G2
	EE = m.G2
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = EF - 4
	EG = m.G2
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	e7 = EI
	goto kK
kL:
	EK = m.G0
	it = EK - 16
	m.G0 = it
	*(*int32)(unsafe.Add(a, uint32(it)+12)) = e6
	e8 = it
	goto kM
kN:
	m.StepsLeft = b - 1
	EM = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	EN = m.G1
	if EN == 1 {
		iv = b4
		iw = e6
		ix = e8
		iy = 0
		goto E
	}
	e9 = EM
	goto kO
kP:
	EP = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	fa = EP
	goto kQ
kR:
	m.StepsLeft = b - 1
	ER = Fn7432(m, e9, b4, fa)
	a = m.M
	b = m.StepsLeft
	oh = 1
	ES = m.G1
	if ES == oh {
		iv = b4
		iw = e9
		ix = fa
		iy = oh
		goto E
	}
	iu = ER
	goto kS
kT:
	oi = 2
	m.StepsLeft = b - 1
	Fn4082(m, oi, iu)
	a = m.M
	b = m.StepsLeft
	EU = m.G1
	if EU == 1 {
		iv = iu
		iw = e9
		ix = fa
		iy = oi
		goto E
	}
	goto kU
kV:
	base.Wasm_trap_unreachable()
	for {
	}
kz:
	base.Wasm_trap_unreachable()
	for {
	}
kB:
	m.G0 = a6 + 16
	ol = oj
	goto ai
jR:
	m.StepsLeft = b - 1
	m.T0[iA].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	Fj = m.G1
	if Fj == 1 {
		iB = iA
		iC = e0
		iD = 2
		goto C
	}
	goto jS
jT:
	m.G0 = a5 + 16
	on = b1
	goto ag
aJ:
	iF = h4
	op = bY
	goto aK
aL:
	oq = Fv
	goto aM
aN:
	Fx = m.G1
	if base.B2i32(Fx == 0)|base.B2i32(bW == 4) != 0 {
		goto kX
	}
kY:
	goto aO
kX:
	Fy = m.G1
	if Fy == 2 {
		goto kZ
	}
	iG = iF
k0:
	FF = m.G1
	if FF == 2 {
		goto k1
	}
	or = 0
k2:
	FM = m.G1
	FN = m.G1
	if FN != 0 {
		goto k3
	}
	os = iG + 20
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = 0
	*(*int32)(unsafe.Add(a, uint32(os))) = ou
	aw = ot
	ov = base.B2i32(ot == ou)
k4:
	if ov != 0 {
		goto k5
	}
	ow = 1
k6:
	if ow != 0 {
		goto k7
	}
ak:
	GP = m.G1
	if GP == 1 {
		b9 = iE
		ca = iF
		cb = F
		cc = bY
		cd = bV
		ce = 4
		goto d
	}
	goto kY
kZ:
	Fz = m.G2
	FA = m.G2
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = FB - 4
	FC = m.G2
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	iG = FE
	goto k0
k8:
	GF = m.G2
	GG = *(*int32)(unsafe.Add(a, uint32(GF)))
	*(*int32)(unsafe.Add(a, uint32(GG))) = 0
	GH = m.G2
	GI = m.G2
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)))
	oM = 4
	*(*int32)(unsafe.Add(a, uint32(GH))) = GJ + oM
	GK = m.G2
	GL = *(*int32)(unsafe.Add(a, uint32(GK)))
	*(*int32)(unsafe.Add(a, uint32(GL))) = aw
	GM = m.G2
	GN = m.G2
	GO = *(*int32)(unsafe.Add(a, uint32(GN)))
	*(*int32)(unsafe.Add(a, uint32(GM))) = GO + oM
	goto ak
k1:
	FG = m.G2
	FH = m.G2
	FI = *(*int32)(unsafe.Add(a, uint32(FH)))
	*(*int32)(unsafe.Add(a, uint32(FG))) = FI - 4
	FJ = m.G2
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	or = FL
	goto k2
k3:
	aw = iG
	ov = 0
	goto k4
k5:
	ow = FM
	goto k6
k7:
	FO = m.G1
	ox = 0
	if base.B2i32(FO == ox)|base.B2i32(or == ox) != 0 {
		goto k9
	}
la:
	Gy = m.G1
	if Gy == 0 {
		goto lb
	}
lc:
	goto ak
k9:
	fc = 0
	FP = m.G1
	if FP == 2 {
		goto ld
	}
	b5 = aw
	oy = fc
	oz = fc
	fe = fc
le:
	FY = m.G1
	if FY == 2 {
		goto lf
	}
	ff = fc
lg:
	F5 = m.G1
	if F5 == 0 {
		goto lh
	}
	fg = oy
	b6 = oz
li:
	F7 = m.G1
	if F7 == 0 {
		goto lj
	}
	b7 = fg
lk:
	F8 = m.G1
	oB = 0
	if base.B2i32(F8 == oB)|base.B2i32(ff == oB) != 0 {
		goto ll
	}
	iH = b5
lm:
	Gb = m.G1
	if Gb == 0 {
		fk = iH
		oG = b7
		oH = fe
		goto ln
	}
	fh = iH
	oD = b7
lo:
	Gc = m.G1
	if Gc == 0 {
		goto lp
	}
	fi = oD
	fj = fe
lq:
	Ge = m.G1
	if base.B2i32(Ge == 0)|base.B2i32(ff == 1) != 0 {
		goto lr
	}
	oF = fh
ls:
	fk = oF
	oG = fi
	oH = fj
ln:
	Gh = m.G1
	if Gh == 0 {
		goto lt
	}
	oJ = oG
	iI = oH
lu:
	Gi = m.G1
	if Gi == 0 {
		goto lv
	}
	iJ = oJ
lw:
	Gk = m.G1
	if base.B2i32(Gk == 0)|base.B2i32(ff == 2) != 0 {
		goto lx
	}
al:
	Gn = m.G1
	if Gn == 0 {
		goto ly
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Gx = m.G1
	if Gx == 1 {
		goto k8
	}
	goto la
ld:
	FQ = m.G2
	FR = m.G2
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	*(*int32)(unsafe.Add(a, uint32(FQ))) = FS - 16
	FT = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(FT)))
	FU = *(*int32)(unsafe.Add(a, uint32(fd)))
	FV = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	FW = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	FX = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	b5 = FU
	oy = FX
	oz = FV
	fe = FW
	goto le
F:
	Go = m.G2
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)))
	*(*int32)(unsafe.Add(a, uint32(Gp))) = iN
	Gq = m.G2
	Gr = m.G2
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	*(*int32)(unsafe.Add(a, uint32(Gq))) = Gs + 4
	Gt = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(Gt)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = iK
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = iL
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = iM
	Gu = m.G2
	Gv = m.G2
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)))
	*(*int32)(unsafe.Add(a, uint32(Gu))) = Gw + 16
	goto am
lf:
	FZ = m.G2
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F1 - 4
	F2 = m.G2
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	ff = F4
	goto lg
lh:
	F6 = m.G0
	oA = F6 - 16
	m.G0 = oA
	fg = 0
	b6 = oA
	goto li
lj:
	if fg != 0 {
		fh = b5
		oD = fg
		goto lo
	}
	b7 = b6 + 12
	goto lk
ll:
	oC = 1
	m.StepsLeft = b - 1
	F9 = Fn9722(m, b5, b7, 18889108, 18889112, oC)
	a = m.M
	b = m.StepsLeft
	Ga = m.G1
	if Ga == oC {
		iK = b5
		iL = b7
		iM = fe
		iN = 0
		goto F
	}
	iH = F9
	goto lm
lp:
	Gd = *(*int32)(unsafe.Add(a, _consts[101]))
	fi = b6 + 12
	fj = Gd
	goto lq
lr:
	m.StepsLeft = b - 1
	Gf = Fn9741(m, fh, fi, 18889108, fj)
	a = m.M
	b = m.StepsLeft
	oE = 1
	Gg = m.G1
	if Gg == oE {
		iK = fh
		iL = fi
		iM = fj
		iN = oE
		goto F
	}
	oF = Gf
	goto ls
lt:
	oI = -1
	oJ = oI
	iI = base.B2i32(fk != oI)
	goto lu
lv:
	if iI != 0 {
		Gj = *(*int32)(unsafe.Add(a, _consts[102]))
		iJ = Gj
		goto lw
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 44
	goto al
lx:
	m.StepsLeft = b - 1
	Gl = Fn9716(m, fk, iJ)
	a = m.M
	b = m.StepsLeft
	Gm = m.G1
	if Gm == 1 {
		iK = fk
		iL = iJ
		iM = iI
		iN = 2
		goto F
	}
	goto al
ly:
	m.G0 = b6 + 16
	goto am
lb:
	Gz = m.G0
	iO = Gz - 16
	m.G0 = iO
	if aw == 0 {
		goto G
	}
	GA = *(*int32)(unsafe.Add(a, _consts[29]))
	if GA != 0 {
		goto lz
	}
	m.StepsLeft = b - 1
	Fn9842(m, aw)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = iO + 16
	goto lc
lz:
	oK = *(*int32)(unsafe.Add(a, _consts[89]))
	if oK == 0 {
		goto lA
	}
	b8 = oK
lB:
	if b8 == 0 {
		fm = b8
		goto o
	}
	GC = *(*int32)(unsafe.Add(a, _consts[91]))
	if GC != 0 {
		fm = b8
		goto o
	}
	GD = *(*int32)(unsafe.Add(a, uint32(b8+328)))
	m.StepsLeft = b - 1
	Fn4531(m, GD, aw)
	a = m.M
	b = m.StepsLeft
	goto G
o:
	m.StepsLeft = b - 1
	GE = Fn4441(m, fm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, GE, aw)
	a = m.M
	b = m.StepsLeft
	goto G
lA:
	iP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(iO)+12)) = iP
	iQ = 0
	if iP == iQ {
		fm = iQ
		goto o
	}
	oL = *(*int32)(unsafe.Add(a, uint32(iP+28)))
	if oL == 0 {
		fm = iQ
		goto o
	}
	GB = *(*int32)(unsafe.Add(a, uint32(oL+12)))
	b8 = GB
	goto lB
aP:
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 8
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 12
	m.G0 = F + 16
	m.StepsLeft = b
	return iE
}
func Fn7156(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn9841(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int32)(unsafe.Add(c, uint32(a+8))) = l0
		*(*int64)(unsafe.Add(c, uint32(a+12))) = 0
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn8076(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, iM, iN, iO, iP, iQ, B, iR, iS, iT, iU, iV, iW, iX, iY, ay int32
	var d, d1, Y, bV, d2, d3, u, iZ, i0, i1, i2, i3, i4, i5, g, i6 int32
	var i7, bW, bX, bY, e, v, i8, d4, az, i9, ja, jb, jc, jd, aA, je int32
	var jf, jg, jh, C, L, Z, d5, ji, jj, jk, jl, jm, jn, jo, bZ, jp int32
	var N, jq, jr, d6, d7, d8, aB, aC, js, b0, d9, jt, ea, ju, jv, jw int32
	var eb, jx, ec, aD, aE, jy, jz, b1, jA, ed, jB, jC, ee, ef, eg, eh int32
	var jD, jE, jF, jG, jH, jI, aF, jJ, jK, jL, ei, jM, c, jN, jO, jP int32
	var aG, r, jQ, aH, jR, jS, ej, jT, b2, jU, ek, el, jV, em, O, aI int32
	var jW, aJ, jX, en, jY, aK, aL, jZ, eo, j0, j1, aM, j2, j3, j4, j5 int32
	var j6, j7, b3, j8, j9, ka, aN, ep, b4, kb, kc, kd, ke, kf, kg, kh int32
	var eq, ki, kj, b5, b6, kk, er, kl, km, b7, kn, ko, kp, kq, kr, ks int32
	var kt, b8, ku, kv, kw, es, kx, et, ky, kz, aa, b9, kA, eu, aO, ev int32
	var ew, ex, kB, ey, ez, eA, eB, kC, eC, eD, eE, kD, eF, ca, eG, kE int32
	var eH, eI, kF, kG, eJ, eK, cb, kH, kI, kJ, eL, kK, kL, eM, kM, eN int32
	var kN, eO, cc, eP, kO, eQ, eR, eS, cd, ce, ab, kP, eT, kQ, eU, eV int32
	var kR, kS, aP, ac, kT, cf, kU, eW, kV, eX, kW, kX, kY, kZ, k0, k1 int32
	var k2, aQ, k3, k4, k5, k6, k7, k8, k9, la, eY, eZ, lb, lc, e0, ld int32
	var le, lf, lg, lh, li, e1, lj, lk, ll, lm, ln, e2, lo, cg, lp, e3 int32
	var lq, e4, e5, e6, lr, aR, ch, aS, ci, ls, cj, lt, lu, lv, lw, lx int32
	var ck, ly, lz, lA, D, e7, e8, lB, lC, lD, lE, lF, lG, lH, cl, lI int32
	var e9, lJ, fa, lK, aT, P, lL, fb, lM, lN, x, lO, lP, lQ, fc, cm int32
	var lR, fd, lS, lT, fe, ff, fg, fh, lU, lV, lW, lX, lY, lZ, cn, l2 int32
	var l3, l4, co, l5, aU, l6, fi, fj, fk, aV, aW, aX, l7, l8, aY, l9 int32
	var ma, mb, mc, aZ, md, cp, fl, fm, fn, cq, me, mf, fo, fp, mg, fq int32
	var cr, a0, ad, cs, G, mh, mi, mj, H, mk, ml, mm, mn, mo, mp, mq int32
	var fr, mr, ms, h, fs, mt, mu, ct, mv, mw, mx, my, mz, mA, mB, mC int32
	var ft, mD, fu, mE, cu, mF, fv, mG, mH, mI, mJ, mK, mL, mM, fw, mN int32
	var mO, mP, fx, mQ, a1, mR, fy, fz, fA, mS, a2, ae, af, mT, fB, mU int32
	var mV, mW, mX, mY, cv, mZ, m0, m1, ag, fC, fD, m2, m3, m4, m5, m6 int32
	var m7, m8, cw, m9, na, cx, cy, nb, fE, nc, nd, a3, ne, nf, fF, ng int32
	var fG, fH, nh, ni, nj, nk, nl, nm, cz, nn, no, np, nq, nr, ns, nt int32
	var a4, a5, nu, fI, nv, nw, nx, ny, nz, y, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, fJ, I, fK, cA, cB, fL, fM, fN, fO, nJ, nK, nL, nM int32
	var nN, nO, nP, cC, nQ, nR, fP, cD, nS, cE, cF, fQ, Q, fR, nT, cG int32
	var fS, cH, fT, a6, fU, cI, nU, fV, fW, nV, nW, fX, nX, nY, fY, fZ int32
	var a7, a8, nZ, f0, f1, n0, n1, cJ, n2, cK, n3, n4, f2, n5, f3, n6 int32
	var f4, f5, n7, n8, n9, oa, ob, oc, z, od, oe, of, og, oh, oi, ah int32
	var oj, cL, ok, f6, cM, cN, f7, ol, ai, om, on, a9, oo, f8, cO, cP int32
	var cQ, cR, cS, op, f9, oq, or, os, ot, ou, ga, ov, ow, aj, gb, ox int32
	var oy, oz, oA, oB, oC, oD, cT, oE, gc, oF, oG, oH, cU, oI, gd, cV int32
	var oJ, oK, oL, oM, oN, ba, oO, oP, oQ, oR, s, bb, bc, ge, oS, oT int32
	var oU, oV, oW, oX, oY, bd, oZ, o0, be, o1, o2, o3, R, bf, o4, gf int32
	var cW, o5, gg, ak, o6, o7, o8, o9, pa, bg, pb, pc, pd, pe, gh, gi int32
	var gj, gk, pf, pg, ph, pi, pj, pk, pl, gl, pm, pn, cX, gm, gn, gp int32
	var gq, gr, po, cY, cZ, c0, c1, c2, pp, gs, pq, pr, ps, pt, pu, pv int32
	var pw, px, bh, py, pz, pA, pB, pC, gt, gu, pD, pE, c3, pF, pG, gv int32
	var gw, pH, S, bi, pI, gx, pJ, pK, pL, pM, pN, pO, bj, pP, pQ, pR int32
	var pS, J, gy, gz, gA, pT, pU, pV, pW, pX, pY, pZ, bk, p0, p1, c4 int32
	var gB, gC, p2, gD, gE, p3, gF, p4, p5, bl, A, al, p6, bm, p7, gG int32
	var am, p8, p9, qa, qb, qc, bn, qd, qe, qf, qg, bo, gH, gI, gJ, qh int32
	var qi, qj, qk, ql, qm, qn, gK, qo, qp, c5, gL, gM, gN, gO, gP, qq int32
	var bp, qr, gQ, bq, gR, br, qs, gS, qt, gT, gU, gV, gW, gX, qu, c6 int32
	var c7, qv, gY, qw, qx, qy, qz, qA, qB, qC, qD, bs, qE, qF, qG, qH int32
	var gZ, qI, qJ, qK, qL, bt, qM, E, T, t, c8, bu, g0, c9, g1, bv int32
	var g2, bw, g3, bx, g4, g5, g6, by, bz, da, qN, db, bA, qO, qP, g7 int32
	var qQ, dc, bB, qR, dd, g8, de, g9, ha, hb, hc, df, qS, qT, qU, bC int32
	var qV, qW, dg, qX, hd, qY, qZ, he, q0, q1, hf, q2, q3, q4, dh, di int32
	var q5, q6, q7, q8, q9, ra, bD, rb, rc, rd, hg, re, rf, bE, rg, dj int32
	var bF, rh, ri, U, hh, dk, rj, rk, rl, rm, dl, hi, an, hj, hk, rn int32
	var hl, ro, rp, rq, hm, hn, ho, dm, rr, rs, hp, rt, dn, ru, rv, rw int32
	var hq, hr, hs, ht, hu, hv, hw, rx, hx, hy, hz, hA, ry, rz, rA, do int32
	var dp, dq, dr, ds, rB, rC, rD, rE, rF, rG, bG, rH, rI, rJ, rK, rL int32
	var dt, rM, rN, rO, rP, rQ, hB, rR, rS, hC, hD, rT, rU, rV, rW, rX int32
	var rY, rZ, hE, r0, r1, du, r2, r3, r4, dv, dw, r5, hF, r6, r7, r8 int32
	var r9, sa, sb, sc, sd, hG, se, sf, sg, hH, sh, si, hI, sj, sk, sl int32
	var sm, sn, so, hJ, sp, sq, sr, ss, st, ao, ap, aq, ar, as, su, sv int32
	var bH, sw, sx, sy, V, bI, dx, bJ, K, at, sz, sA, au, sB, av, sC int32
	var sD, sE, sF, sG, bK, sH, sI, sJ, sK, bL, hK, hL, hM, sL, sM, sN int32
	var sO, sP, sQ, sR, hN, sS, sT, hO, hP, hQ, hR, sU, hS, hT, hU, sV int32
	var sW, sX, dy, hV, dz, dA, dB, hW, hX, dC, sY, hY, sZ, s0, s1, s2 int32
	var s3, s4, s5, s6, bM, s7, s8, s9, hZ, ta, bN, tb, tc, dD, td, h0 int32
	var dE, dF, h1, te, aw, tf, tg, bO, th, dG, ti, h2, tj, bP, dH, dI int32
	var tk, dJ, tl, tm, tn, to, tp, bQ, tq, tr, ts, tt, w, W, h3, h4 int32
	var tu, tv, tw, tx, ty, tz, tA, dK, tB, h5, tC, tD, tE, h6, h7, h8 int32
	var h9, tF, ia, tG, tH, tI, tJ, bR, dL, tK, ib, dM, tL, ic, ax, tM int32
	var tN, tO, tP, tQ, bS, tR, tS, tT, tU, id, ie, ig, ih, tV, tW, tX int32
	var tY, tZ, t0, t1, ii, t2, t3, dN, ij, ik, il, im, in, t4, dO, dP int32
	var dQ, dR, dS, t5, io, t6, t7, t8, t9, ua, ub, uc, ud, bT, ue, uf int32
	var ug, uh, ui, ip, iq, ir, is, it, uj, iu, iv, uk, ul, dT, um, un int32
	var iw, ix, iy, dU, dV, dW, uo, iz, up, iA, uq, ur, us, ut, X, iB int32
	var dX, uu, uv, uw, ux, dY, iC, iD, iE, iF, iG, uy, uz, uA, uB, uC int32
	var uD, bU, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, dZ, uQ int32
	var uR, uS, uT, uU, uV, uW, iH, uX, iI, uY, d0, uZ, iJ, u0, u1, u2 int32
	var u3, u4, u5, u6, iK, u7, u8, u9, va, vb, vc, vd, i, j, k, l int32
	var n, o, p, q, ve, vf, vg, vh, vi, vj, F, vk, vl, vm int32
	var vn, iL int64
	_ = qS
	f = 0
	iM = m.G1
	if iM == 2 {
		goto S
	}
	ay = l0
	d = l1
	d1 = f
	Y = f
	bV = f
	d2 = f
	d3 = f
	u = f
T:
	iZ = m.G1
	if iZ == 2 {
		goto U
	}
	g = f
V:
	i6 = m.G1
	if i6 == 0 {
		goto W
	}
	bY = d1
	e = d2
	v = d3
X:
	i8 = m.G1
	d4 = 0
	if base.B2i32(i8 == d4)|base.B2i32(g == d4) != 0 {
		goto Y
	}
	c = ay
Z:
	jN = m.G1
	if jN == 0 {
		goto aa
	}
	aG = bY
	r = bV
ab:
	jQ = m.G1
	if jQ == 0 {
		goto ac
	}
	aH = aG
ad:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(g == 1) != 0 {
		goto ae
	}
	b2 = Y
af:
	jU = m.G1
	if jU == 0 {
		goto ag
	}
ah:
	ek = aH
	el = b2
ai:
	jV = m.G1
	if jV == 0 {
		goto aj
	}
	O = ek
	aI = el
ak:
	jW = m.G1
	if jW == 0 {
		goto al
	}
	aK = O
	aL = aI
am:
	jZ = m.G1
	if jZ == 0 {
		goto an
	}
	aM = aK
ao:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(g == 2) != 0 {
		goto ap
	}
	et = aM
aq:
	ky = m.G1
	if ky == 0 {
		goto ar
	}
	b9 = et
n:
	kA = m.G1
	if kA == 0 {
		goto as
	}
	eI = b9
at:
	kF = m.G1
	if kF == 0 {
		goto au
	}
	cb = eI
av:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(g == 3) != 0 {
		goto aw
	}
ax:
	kJ = m.G1
	if kJ == 0 {
		goto ay
	}
	eL = cb
az:
	kK = m.G1
	if kK == 0 {
		goto aA
	}
	eR = eL
	eS = aL
aB:
	cd = eR
	ce = eS
	ab = u
o:
	kP = m.G1
	if kP == 0 {
		goto aC
	}
	aP = cd
	ac = ce
aD:
	kT = m.G1
	if kT|ac == 0 {
		goto aE
	}
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(g == 4) != 0 {
		goto aF
	}
	cg = aP
aG:
	lp = m.G1
	if lp == 0 {
		goto aH
	}
	aR = cg
	ch = ac
	aS = r
	ci = ab
aI:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(g == 5) != 0 {
		goto aJ
	}
	aU = aS
aK:
	l6 = m.G1
	if l6 == 0 {
		goto aL
	}
	fj = aR
aM:
	fk = fj
	aV = ch
	aW = aU
	aX = ci
aN:
	l7 = m.G1
	if l7 == 0 {
		goto aO
	}
	aY = fk
aP:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(g == 6) != 0 {
		goto aQ
	}
aR:
	mb = m.G1
	if mb == 0 {
		goto aS
	}
	aZ = aY
aT:
	md = m.G1
	if md == 0 {
		goto aU
	}
	a0 = aZ
	ad = aV
	cs = aW
	G = aX
aV:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(g == 7) != 0 {
		goto aW
	}
	H = cs
aX:
	mk = m.G1
	if mk == 0 {
		goto aY
	}
aZ:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(g == 8) != 0 {
		goto a0
	}
	a1 = a0
a1:
	mR = m.G1
	if mR == 0 {
		goto a2
	}
	a2 = a1
	ae = ad
	af = H
a3:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(g == 9) != 0 {
		goto a4
	}
a5:
	nr = m.G1
	if nr == 0 {
		goto a6
	}
	a4 = d
	a5 = a2
a7:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(g == 10) != 0 {
		goto a8
	}
a9:
	oh = m.G1
	if oh == 0 {
		goto ba
	}
	f8 = a4
bb:
	cO = f8
	cP = a5
	cQ = ae
	cR = af
	cS = G
bc:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(g == 11) != 0 {
		goto bd
	}
be:
	st = m.G1
	if st == 0 {
		goto bf
	}
	ao = cO
	ap = cP
	aq = cQ
	ar = cR
	as = cS
e:
	su = m.G1
	if su == 0 {
		goto bg
	}
	bH = c
bh:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(g == 12) != 0 {
		goto bi
	}
bj:
	sy = m.G1
	if sy == 0 {
		goto bk
	}
	V = bH
	bI = ao
	dx = ap
	bJ = aq
	K = ar
	at = as
bl:
	sz = m.G1
	if sz == 0 {
		goto bm
	}
	au = e
bn:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(g == 13) != 0 {
		goto bo
	}
	bN = dx
bp:
	tb = m.G1
	if tb == 0 {
		goto bq
	}
	bP = bI
	dH = K
	dI = au
br:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(g == 14) != 0 {
		goto bs
	}
bt:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(g == 15) != 0 {
		goto bu
	}
bv:
	vd = m.G1
	if vd == 0 {
		goto bw
	}
	m.StepsLeft = b
	return
S:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 32
	iQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(B)))
	iS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(B)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(B)+20))
	iW = *(*int32)(unsafe.Add(a, uint32(B)+24))
	iX = *(*int32)(unsafe.Add(a, uint32(B)+28))
	iY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ay = iR
	d = iY
	d1 = iS
	Y = iT
	bV = iU
	d2 = iV
	d3 = iW
	u = iX
	goto T
a:
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = q
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 4
	vj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = p
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm + 32
	m.StepsLeft = b
	return
U:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	g = i5
	goto V
W:
	i7 = m.G0
	bW = i7 - 32
	m.G0 = bW
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bX
	bY = bX
	e = bW
	v = bX
	goto X
Y:
	az = 0
	i9 = m.G1
	if i9 == 2 {
		goto bx
	}
	C = ay
	L = 18088032
	Z = az
	d5 = az
by:
	ji = m.G1
	if ji == 2 {
		goto bz
	}
	bZ = az
bA:
	jp = m.G1
	if jp != 0 {
		goto bB
	}
	N = base.B2i32(C == 0)
bC:
	jq = m.G1
	if jq == 0 {
		goto bD
	}
	d8 = az
	aB = Z
	aC = N
bE:
	js = m.G1
	if js == 0 {
		goto bF
	}
bG:
	jt = m.G1
	ea = 0
	if base.B2i32(jt == ea)|base.B2i32(bZ == ea) != 0 {
		goto bH
	}
bI:
	jv = m.G1
	if jv == 0 {
		goto bJ
	}
bK:
	jw = m.G1
	if jw == 0 {
		goto bL
	}
	aD = aB
	aE = aC
f:
	jy = m.G1
	if jy == 0 {
		goto bM
	}
	b1 = L
bN:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(bZ == 1) != 0 {
		goto bO
	}
bP:
	jC = m.G1
	if jC == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jM = m.G1
	if jM == 1 {
		i = ay
		j = d
		k = bY
		l = Y
		n = bV
		o = e
		p = u
		q = 0
		goto a
	}
	c = ei
	goto Z
bx:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 16
	jd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(aA)))
	jf = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	C = je
	L = jf
	Z = jh
	d5 = jg
	goto by
q:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = eh
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = C
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ef
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 16
	ei = 0
	goto p
bz:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	bZ = jo
	goto bA
bB:
	N = d5
	goto bC
bD:
	if N != 0 {
		aD = Z
		aE = N
		goto f
	}
	if C&3 != 0 {
		aD = Z
		aE = N
		goto f
	}
	jr = *(*int32)(unsafe.Add(a, uint32(C)))
	if jr&31 != 12 {
		aD = Z
		aE = N
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	d7 = d6 & -2
	d8 = d7
	aB = d6
	aC = d7
	goto bE
bF:
	b0 = d8
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == b0 {
		goto bK
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b0+52)))
	if d9 != 0 {
		b0 = d9
		goto bR
	}
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4012(m, aC, L)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		ee = L
		ef = aB
		eg = aC
		eh = 0
		goto q
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	eb = C + 20
	if aB&1 != 0 {
		goto bS
	}
	jx = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = jx
bT:
	ei = ec
	goto p
bS:
	ec = eb
	goto bT
bM:
	jz = *(*int32)(unsafe.Add(a, uint32(L)))
	b1 = jz
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn4013(m, C, b1)
	a = m.M
	b = m.StepsLeft
	ed = 1
	jB = m.G1
	if jB == ed {
		ee = b1
		ef = aD
		eg = aE
		eh = ed
		goto q
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	jO = *(*int32)(unsafe.Add(a, uint32(v+28)))
	jP = *(*int32)(unsafe.Add(a, _consts[149]))
	aG = base.B2i32(jP <= 0)
	r = jO
	goto ab
ac:
	if aG != 0 {
		ek = aG
		el = Y
		goto ai
	}
	aH = c + 256
	goto ad
ae:
	m.StepsLeft = b - 1
	jS = Fn4468(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	ej = 1
	jT = m.G1
	if jT == ej {
		i = c
		j = d
		k = aH
		l = Y
		n = r
		o = e
		p = u
		q = ej
		goto a
	}
	b2 = jS
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b2
	goto ah
aj:
	em = *(*int32)(unsafe.Add(a, uint32(r+172)))
	O = em
	aI = base.B2i32(em == 0)
	goto ak
al:
	if aI != 0 {
		ao = d
		ap = O
		aq = aI
		ar = r
		as = u
		goto e
	}
	aJ = O & 3
	if aJ != 0 {
		ao = d
		ap = O
		aq = aJ
		ar = r
		as = u
		goto e
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	en = jX & 8
	if en != 0 {
		ao = d
		ap = en
		aq = aJ
		ar = r
		as = u
		goto e
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = base.B2i32(jY == 2)
	aL = aJ
	goto am
an:
	if aK != 0 {
		b9 = aK
		goto n
	}
	eo = 24
	j0 = *(*int32)(unsafe.Add(a, uint32(c+eo)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0+eo)))
	aM = j1
	goto ao
ap:
	j3 = m.G1
	if j3 == 2 {
		goto bU
	}
	aN = aM
	ep = f
	b4 = v
bV:
	kb = m.G1
	if kb == 2 {
		goto bW
	}
	eq = f
bX:
	ki = m.G1
	if ki == 0 {
		goto bY
	}
	b5 = ep
	b6 = b4
bZ:
	kk = m.G1
	er = 0
	if base.B2i32(kk == er)|base.B2i32(eq == er) != 0 {
		goto b0
	}
	b7 = aN
b1:
	kn = m.G1
	if kn == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kx = m.G1
	if kx == 1 {
		i = c
		j = d
		k = aM
		l = aL
		n = r
		o = e
		p = u
		q = 2
		goto a
	}
	et = es
	goto aq
bU:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 12
	j7 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j9 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	aN = j9
	ep = ka
	b4 = j8
	goto bV
b3:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = 0
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b5
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 12
	es = 0
	goto r
bW:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	eq = kh
	goto bX
bY:
	kj = *(*int32)(unsafe.Add(a, uint32(b4+60)))
	b5 = aN + 108
	b6 = kj
	goto bZ
b0:
	m.StepsLeft = b - 1
	kl = Fn6060(m, b6)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		goto b3
	}
	b7 = kl
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7
	es = b7
	goto r
ar:
	kz = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = kz - 1
	switch aa {
	case 0:
		eL = aa
		goto az
	case 1:
		b9 = aa
		goto n
	case 2:
		eI = aa
		goto at
	default:
		cb = aa
		goto av
	}
as:
	eu = 12
	aO = *(*int32)(unsafe.Add(a, uint32(d+eu)))
	*(*int32)(unsafe.Add(a, uint32(aO+232))) = c
	ev = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ew = 8
	vn = *(*int64)(unsafe.Add(a, uint32(aO+ew)))
	*(*int64)(unsafe.Add(a, uint32(ev+40))) = vn
	ex = aO + 280
	iL = *(*int64)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(ev+32))) = iL
	*(*int64)(unsafe.Add(a, uint32(ex))) = iL + 1
	kB = *(*int32)(unsafe.Add(a, uint32(d+ew)))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = kB
	*(*int32)(unsafe.Add(a, uint32(c+236))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+eu))) = aO
	ey = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = 0
	eB = base.B2i32(ez&8192 == eA)
	if eB == eA {
		goto b4
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	eC = kC
b5:
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(c+228))) = eC<<(uint(eD)%32) | eD
	eE = c + 232
	kD = m.G0
	eF = 16
	ca = kD - eF
	m.G0 = ca
	eG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = eG
	kE = *(*int32)(unsafe.Add(a, uint32(eG+8)))
	m.StepsLeft = b - 1
	eH = Fn8580(m, kE)
	a = m.M
	b = m.StepsLeft
	m.G0 = ca + eF
	*(*int32)(unsafe.Add(a, uint32(eE))) = eH
	cd = eE
	ce = eH
	ab = eB
	goto o
b4:
	eC = int32(uint32(ez)>>15) & 127
	goto b5
au:
	kG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = kG
	*(*int32)(unsafe.Add(a, uint32(c+236))) = 3
	eJ = c + 228
	eK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	cd = eJ
	ce = eK
	ab = u
	goto o
aw:
	m.StepsLeft = b - 1
	Fn4006(m, 16882449, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		i = c
		j = d
		k = cb
		l = aL
		n = r
		o = e
		p = u
		q = 3
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	kL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c+228))) = kL
	*(*int32)(unsafe.Add(a, uint32(c+236))) = 1
	eM = 8
	kM = *(*int32)(unsafe.Add(a, uint32(d+eM)))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = kM
	eN = c + 232
	kN = m.G0
	eO = 16
	cc = kN - eO
	m.G0 = cc
	eP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = eP
	kO = *(*int32)(unsafe.Add(a, uint32(eP+eM)))
	m.StepsLeft = b - 1
	eQ = Fn8580(m, kO)
	a = m.M
	b = m.StepsLeft
	m.G0 = cc + eO
	*(*int32)(unsafe.Add(a, uint32(eN))) = eQ
	eR = eN
	eS = eQ
	goto aB
aC:
	eT = 161
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(r+eT))))
	*(*uint8)(unsafe.Add(a, uint32(c+eT))) = uint8(kQ)
	eU = 172
	eV = c + eU
	kR = *(*int32)(unsafe.Add(a, uint32(r+eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(c+236)))
	aP = eV
	ac = base.B2i32(kS != 2)
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(c+180))) = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	cf = c + 160
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	eW = kU & 127
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(eW)
	fk = eW
	aV = ac
	aW = cf
	aX = ab
	goto aN
aF:
	eX = 0
	kW = m.G1
	if kW == 2 {
		goto b6
	}
	aQ = eX
b7:
	k3 = m.G1
	k4 = m.G1
	if k4 == 2 {
		goto b8
	}
	eY = eX
b9:
	if base.B2i32(k3 == 0)|base.B2i32(eY == 0) != 0 {
		goto ca
	}
	e0 = aQ
cb:
	ld = m.G1
	if ld == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lo = m.G1
	if lo == 1 {
		i = c
		j = d
		k = aP
		l = ac
		n = r
		o = e
		p = ab
		q = 4
		goto a
	}
	cg = e2
	goto aG
b6:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	aQ = k2
	goto b7
cd:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = eZ
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	e1 = 4
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + e1
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = aQ
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + e1
	e2 = 0
	goto s
b8:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	eY = la
	goto b9
ca:
	eZ = 0
	m.StepsLeft = b - 1
	lb = Fn3056(m, eZ, aQ)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto cd
	}
	e0 = lb
	goto cb
cc:
	e2 = e0
	goto s
aH:
	e3 = c + 160
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	e4 = lq & 127
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(e4)
	e5 = c + 180
	*(*int32)(unsafe.Add(a, uint32(e5))) = cg
	e6 = 184
	lr = *(*int32)(unsafe.Add(a, uint32(r+e6)))
	aR = c + e6
	ch = e5
	aS = lr
	ci = e4
	goto aI
aJ:
	cj = 0
	lt = m.G1
	if lt == 2 {
		goto ce
	}
	D = aS
	e7 = cj
	e8 = cj
cf:
	lB = m.G1
	if lB == 2 {
		goto cg
	}
	cl = cj
ch:
	lI = m.G1
	if lI == 0 {
		goto ci
	}
	aT = e7
	P = e8
cj:
	lL = m.G1
	fb = 0
	if base.B2i32(lL == fb)|base.B2i32(cl == fb) != 0 {
		goto ck
	}
	x = aT
cl:
	lO = m.G1
	if lO == 0 {
		goto cm
	}
	cm = D
cn:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(cl == 1) != 0 {
		goto co
	}
cp:
	lT = m.G1
	if lT == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l5 = m.G1
	if l5 == 1 {
		i = c
		j = d
		k = aR
		l = ch
		n = aS
		o = e
		p = ci
		q = 5
		goto a
	}
	aU = co
	goto aK
ce:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 12
	lx = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(ck)))
	lz = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	D = ly
	e7 = lA
	e8 = lz
	goto cf
t:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = fh
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ff
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = P
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 12
	co = 0
	goto g
cg:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	cl = lH
	goto ch
ci:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e9&8192 != 0 {
		goto cr
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(D+12)))
	fa = lJ
cs:
	lK = *(*int32)(unsafe.Add(a, _consts[79]))
	aT = lK
	P = fa
	goto cj
cr:
	fa = int32(uint32(e9)>>15) & 127
	goto cs
ck:
	m.StepsLeft = b - 1
	lM = Fn3056(m, aT, P)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		ff = D
		fg = aT
		fh = 0
		goto t
	}
	x = lM
	goto cl
cm:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if lP&32 != 0 {
		goto ct
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(D+20)))
	fc = lQ
cu:
	cm = fc
	goto cn
ct:
	fc = D + 12
	goto cu
co:
	m.StepsLeft = b - 1
	Fn3060(m, x, 0, P, cm, x)
	a = m.M
	b = m.StepsLeft
	fd = 1
	lS = m.G1
	if lS == fd {
		ff = cm
		fg = x
		fh = fd
		goto t
	}
	goto cp
cq:
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	if fe&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(x+12))) = P
		co = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fe&-4161537 | P<<15
	co = x
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
	fi = aU + 4
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = fi
	goto aM
aO:
	l8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aY = l8
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn6625(m, aY, c)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		i = c
		j = d
		k = aY
		l = aV
		n = aW
		o = e
		p = aX
		q = 6
		goto a
	}
	goto aR
aS:
	mc = *(*int32)(unsafe.Add(a, uint32(c+236)))
	aZ = base.B2i32(mc != 2)
	goto aT
aU:
	if aZ != 0 {
		cO = d
		cP = aZ
		cQ = aV
		cR = aW
		cS = aX
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cp
	fl = 12
	fm = *(*int32)(unsafe.Add(a, uint32(v+fl)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(v+28)))
	cq = *(*int32)(unsafe.Add(a, uint32(fn+16)))
	me = *(*int32)(unsafe.Add(a, uint32(cq+44)))
	mf = *(*int32)(unsafe.Add(a, uint32(fn+fl)))
	fo = base.B2i32(me != mf)
	if fo == cp {
		goto cv
	}
	fq = fo
	cr = cp
cw:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cr
	a0 = fq
	ad = cq
	cs = cr
	G = fm
	goto aV
cv:
	fp = cq + 48
	mg = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = fp
	cr = mg
	goto cw
aW:
	m.StepsLeft = b - 1
	mi = Fn4585(m, 24600)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		i = c
		j = d
		k = a0
		l = ad
		n = cs
		o = e
		p = G
		q = 7
		goto a
	}
	H = mi
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150]))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	goto aZ
a0:
	mm = m.G1
	if mm == 2 {
		goto cx
	}
	h = H
	fs = 0
cy:
	mt = m.G0
	mu = m.G1
	if mu != 0 {
		goto cz
	}
	ct = mt
cA:
	mv = m.G1
	mw = m.G1
	if mw == 2 {
		goto cB
	}
	ft = 0
cC:
	if base.B2i32(mv == 0)|base.B2i32(ft == 0) != 0 {
		goto cD
	}
	fv = h
cE:
	mG = m.G1
	if mG == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mQ = m.G1
	if mQ == 1 {
		i = c
		j = d
		k = a0
		l = ad
		n = H
		o = e
		p = G
		q = 8
		goto a
	}
	a1 = fx
	goto a1
cG:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = 0
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = h
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = ct
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 8
	fx = 0
	goto u
cx:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 8
	mq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = *(*int32)(unsafe.Add(a, uint32(fr)))
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	h = mr
	fs = ms
	goto cy
cz:
	ct = fs
	goto cA
cB:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	ft = mC
	goto cC
cD:
	mD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	switch mD {
	case 0:
		goto cH
	case 1:
		goto cI
	default:
	case 3:
		goto cJ
	}
	m.StepsLeft = b - 1
	Fn9746(m, 16981717, 16908445, 108, 16851470)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	mF = m.G1
	if mF == 1 {
		goto cG
	}
	fv = cu
	goto cE
cH:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151]))) = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = h
	*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 24584
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 8
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[153]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[154])) = h
	m.StepsLeft = b - 1
	Fn9855(m, h)
	a = m.M
	b = m.StepsLeft
	cu = -1
	goto h
cJ:
	m.StepsLeft = b - 1
	Fn9856(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))) = 2
	*(*int32)(unsafe.Add(a, _consts[152])) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	cu = mE
	goto h
cI:
	m.StepsLeft = b - 1
	Fn9856(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))) = 2
	fu = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = fu
	cu = fu
	goto h
cF:
	m.G0 = ct
	fx = fv
	goto u
a2:
	if a1 != 0 {
		V = c
		bI = d
		dx = a1
		bJ = ad
		K = H
		at = G
		goto bl
	}
	fy = 12
	fz = v + fy
	*(*int32)(unsafe.Add(a, uint32(fz))) = e + 4
	fA = d + fy
	mS = *(*int32)(unsafe.Add(a, uint32(fA)))
	a2 = fA
	ae = mS
	af = fz
	goto a3
a4:
	fB = 0
	mU = m.G1
	if mU == 2 {
		goto cK
	}
	ag = ae
	fC = fB
	fD = fB
cL:
	m2 = m.G1
	if m2 == 2 {
		goto cM
	}
	cw = f
cN:
	m9 = m.G1
	if m9 == 0 {
		goto cO
	}
	cx = fC
	cy = fD
cP:
	nb = m.G1
	fE = 0
	if base.B2i32(nb == fE)|base.B2i32(cw == fE) != 0 {
		goto cQ
	}
	a3 = ag
cR:
	ne = m.G1
	if ne == 0 {
		goto cS
	}
cT:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(cw == 1) != 0 {
		goto cU
	}
v:
	nq = m.G1
	if nq == 1 {
		i = c
		j = d
		k = a2
		l = ae
		n = af
		o = e
		p = G
		q = 9
		goto a
	}
	goto a5
cK:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 12
	mY = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(cv)))
	m0 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	ag = mZ
	fC = m0
	fD = m1
	goto cL
w:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = fH
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = fG
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cy
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 12
	goto v
cM:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	cw = m8
	goto cN
cO:
	na = *(*int32)(unsafe.Add(a, _consts[155]))
	cx = ag + 80
	cy = na
	goto cP
cQ:
	m.StepsLeft = b - 1
	nc = Fn6622(m, cy, ag)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		fG = ag
		fH = 0
		goto w
	}
	a3 = nc
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(cx))) = a3
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn6623(m, a3)
	a = m.M
	b = m.StepsLeft
	fF = 1
	ng = m.G1
	if ng == fF {
		fG = a3
		fH = fF
		goto w
	}
	goto v
a6:
	ns = *(*int32)(unsafe.Add(a, uint32(a2)))
	nt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a4 = nt
	a5 = ns
	goto a7
a8:
	fI = 0
	nv = m.G1
	if nv == 2 {
		goto cV
	}
	fJ = fI
	I = a4
	fK = fI
	cA = a5
	cB = v
	fL = f
	fM = f
	fN = f
	fO = f
cW:
	nJ = m.G1
	if nJ == 2 {
		goto cX
	}
	cC = f
cY:
	nQ = m.G1
	if nQ == 0 {
		goto cZ
	}
	cF = fK
	fQ = fL
	Q = fM
	fR = fN
c0:
	nT = m.G1
	if nT == 0 {
		goto c1
	}
	cG = cF
	fS = cA
	cH = fO
c2:
	fT = fJ
	a6 = fS
	fU = fQ
	cI = fR
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = m.G1
	if nU == 0 {
		goto c4
	}
	a7 = fT
	a8 = fU
c5:
	nZ = m.G1
	f0 = 0
	if base.B2i32(nZ == f0)|base.B2i32(cC == f0) != 0 {
		goto c6
	}
	cJ = a7
c7:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(cC == 1) != 0 {
		goto c8
	}
c9:
	n4 = m.G1
	if n4 == 0 {
		goto da
	}
x:
	n6 = m.G1
	if n6 == 0 {
		goto db
	}
y:
	og = m.G1
	if og == 1 {
		i = c
		j = a4
		k = a5
		l = ae
		n = af
		o = e
		p = G
		q = 10
		goto a
	}
	goto a9
cV:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 36
	nz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(y)))
	nB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(y)+16))
	nD = *(*int32)(unsafe.Add(a, uint32(y)+20))
	nE = *(*int32)(unsafe.Add(a, uint32(y)+24))
	nF = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nG = *(*int32)(unsafe.Add(a, uint32(y)+32))
	nH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fJ = nI
	I = nB
	fK = nE
	cA = nH
	cB = nA
	fL = nC
	fM = nD
	fN = nF
	fO = nG
	goto cW
z:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = f5
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cG
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = cI
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = cH
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 36
	goto y
cX:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	cC = nP
	goto cY
cZ:
	nR = m.G0
	fP = nR - 16
	m.G0 = fP
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if cD&8192 != 0 {
		goto dc
	}
	nS = *(*int32)(unsafe.Add(a, uint32(I+12)))
	cE = nS
dd:
	cF = base.B2i32(cE <= 0)
	fQ = cD
	Q = fP
	fR = cE
	goto c0
dc:
	cE = int32(uint32(cD)>>15) & 127
	goto dd
c1:
	if cF != 0 {
		goto x
	}
	cG = I + 12
	fS = 0
	cH = cA + 80
	goto c2
c4:
	fV = *(*int32)(unsafe.Add(a, uint32(cH)))
	fW = fV + 20
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(fV+16))))
	if nV&1 == 0 {
		goto de
	}
	fX = fW
df:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if nX&32 != 0 {
		goto dg
	}
	nY = *(*int32)(unsafe.Add(a, uint32(I+20)))
	fY = nY
dh:
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+a6)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = fZ
	a7 = fZ
	a8 = fX
	goto c5
de:
	nW = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = nW
	goto df
dg:
	fY = cG
	goto dh
c6:
	f1 = 0
	m.StepsLeft = b - 1
	n0 = Fn6630(m, cB, a7, f1)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		f4 = a7
		f5 = f1
		goto z
	}
	cJ = n0
	goto c7
c8:
	cK = 1
	m.StepsLeft = b - 1
	Fn6626(m, a8, cJ, cK)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == cK {
		f4 = cJ
		f5 = cK
		goto z
	}
	goto c9
da:
	f2 = Q + 12
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = f2
	n5 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = cI - 1
	if f3 != 0 {
		fT = n5
		a6 = a6 + 4
		fU = a8
		cI = f3
		goto c3
	}
	goto x
db:
	m.G0 = Q + 16
	goto y
ba:
	oi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(af))) = oi
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oj = m.G0
	cL = oj - 16
	m.G0 = cL
	if ah == 0 {
		goto i
	}
	ok = *(*int32)(unsafe.Add(a, _consts[29]))
	if ok != 0 {
		goto di
	}
	m.StepsLeft = b - 1
	Fn9842(m, ah)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = cL + 16
	f8 = ah
	goto bb
di:
	f6 = *(*int32)(unsafe.Add(a, _consts[89]))
	if f6 == 0 {
		goto dj
	}
	ai = f6
dk:
	if ai == 0 {
		a9 = ai
		goto b
	}
	om = *(*int32)(unsafe.Add(a, _consts[91]))
	if om != 0 {
		a9 = ai
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(ai+328)))
	m.StepsLeft = b - 1
	Fn4531(m, on, ah)
	a = m.M
	b = m.StepsLeft
	goto i
b:
	m.StepsLeft = b - 1
	oo = Fn4441(m, a9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, oo, ah)
	a = m.M
	b = m.StepsLeft
	goto i
dj:
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = cM
	cN = 0
	if cM == cN {
		a9 = cN
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	if f7 == 0 {
		a9 = cN
		goto b
	}
	ol = *(*int32)(unsafe.Add(a, uint32(f7+12)))
	ai = ol
	goto dk
bd:
	f9 = 0
	oq = m.G1
	if oq == 2 {
		goto dl
	}
	aj = c
	gb = f9
dm:
	ox = m.G1
	if ox == 2 {
		goto dn
	}
	cT = f9
do:
	oE = m.G1
	if oE == 0 {
		goto dp
	}
	cU = gb
dq:
	oI = m.G1
	gd = 0
	if base.B2i32(oI == gd)|base.B2i32(cT == gd) != 0 {
		goto dr
	}
ds:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(cT == 1) != 0 {
		goto dt
	}
du:
	si = m.G1
	if si == 0 {
		goto dv
	}
dw:
	ss = m.G1
	if ss == 1 {
		i = c
		j = cO
		k = cP
		l = cQ
		n = cR
		o = e
		p = cS
		q = 11
		goto a
	}
	goto be
dl:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 8
	ou = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(ga)))
	ow = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	aj = ov
	gb = ow
	goto dm
A:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = hI
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = aj
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = cU
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 8
	goto dw
dn:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	cT = oD
	goto do
dp:
	gc = aj + 160
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	oG = oF | 3
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	cU = oH
	goto dq
dr:
	cV = 0
	oJ = m.G1
	if oJ == 2 {
		goto dx
	}
	s = cU
	bb = aj
	bc = cV
	ge = f
dy:
	oS = m.G1
	if oS == 2 {
		goto dz
	}
	bd = cV
dA:
	oZ = m.G1
	if oZ == 0 {
		goto dB
	}
	be = ge
dC:
	o1 = m.G1
	if o1 == 0 {
		goto dD
	}
	R = bb
	bf = be
dE:
	o4 = m.G1
	if bf != 0 {
		goto dF
	}
	gf = 1
dG:
	cW = 0
	o5 = m.G1
	if base.B2i32(o5 == cW)|base.B2i32(bd == cW) != 0 {
		goto dH
	}
	gg = cW
dI:
	if gg != 0 {
		goto dJ
	}
dK:
	pC = m.G1
	if pC == 0 {
		goto dL
	}
	S = bc
	bi = bf
dM:
	pI = m.G1
	if bi != 0 {
		goto dN
	}
	gx = 1
dO:
	if gx != 0 {
		goto dP
	}
dQ:
	rf = m.G1
	if rf == 0 {
		goto dR
	}
	an = R
	hj = S
	hk = bi
dS:
	rn = m.G1
	if rn == 0 {
		goto dT
	}
	hq = s
	hr = hj
	hs = hk
dU:
	ht = hq
	hu = an
	hv = hr
	hw = hs
dV:
	rx = m.G1
	if rx == 0 {
		goto j
	}
	hx = ht
	hy = hu
	hz = hv
	hA = hw
dW:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(bd == 2) != 0 {
		goto dX
	}
dY:
	rA = m.G1
	if rA == 0 {
		goto dZ
	}
j:
	rK = m.G1
	if rK == 1 {
		hI = 0
		goto A
	}
	goto ds
dx:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 16
	oN = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = *(*int32)(unsafe.Add(a, uint32(ba)))
	oP = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	s = oO
	bb = oP
	bc = oR
	ge = oQ
	goto dy
k:
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = ds
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF + 4
	rG = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = do
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dq
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 16
	goto j
dz:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	bd = oY
	goto dA
dB:
	o0 = *(*int32)(unsafe.Add(a, uint32(s+168)))
	be = base.B2i32(o0 != 1)
	goto dC
dD:
	if be != 0 {
		an = bb
		hj = bc
		hk = be
		goto dS
	}
	o2 = *(*int32)(unsafe.Add(a, _consts[89]))
	o3 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	R = o3
	bf = o2
	goto dE
dF:
	gf = o4
	goto dG
dH:
	gg = gf
	goto dI
dJ:
	ak = 0
	o6 = m.G1
	if o6 == 2 {
		goto d0
	}
	gh = ak
	gi = ak
	gj = ak
	gk = ak
d1:
	pf = m.G1
	if pf == 2 {
		goto d2
	}
	gl = ak
d3:
	pm = m.G1
	if pm == 0 {
		goto d4
	}
	cZ = gh
	c0 = gi
	c1 = gj
	c2 = gk
d5:
	pp = m.G1
	gs = 0
	if base.B2i32(pp == gs)|base.B2i32(gl == gs) != 0 {
		goto d6
	}
d7:
	pr = m.G1
	if pr == 0 {
		goto d8
	}
B:
	pB = m.G1
	if pB == 1 {
		do = s
		dp = R
		dq = bc
		dr = bf
		ds = 0
		goto k
	}
	goto dK
d0:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 16
	pa = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(bg)))
	pc = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	gh = pe
	gi = pb
	gj = pc
	gk = pd
	goto d1
d9:
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = 0
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 4
	px = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = c0
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cZ
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 16
	goto B
d2:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 4
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	gl = pl
	goto d3
d4:
	pn = m.G0
	cX = pn - 16
	m.G0 = cX
	gm = *(*int32)(unsafe.Add(a, _consts[29]))
	gn = *(*int32)(unsafe.Add(a, _consts[89]))
	if gn != 0 {
		cY = gn
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = gp
	gq = 0
	gr = *(*int32)(unsafe.Add(a, uint32(gp+28)))
	if gr == gq {
		cY = gq
		goto C
	}
	po = *(*int32)(unsafe.Add(a, uint32(gr+12)))
	cY = po
C:
	cZ = gm
	c0 = gm + 48
	c1 = cX
	c2 = cY
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn9079(m, c2, cZ, c0)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		goto d9
	}
	goto d7
d8:
	m.G0 = c1 + 16
	goto B
dL:
	gt = *(*int32)(unsafe.Add(a, uint32(s+272)))
	gu = *(*int32)(unsafe.Add(a, uint32(s+268)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	*(*int32)(unsafe.Add(a, uint32(gu+4))) = gt
	pD = *(*int32)(unsafe.Add(a, uint32(R+24)))
	if !(2 < uint32(pD)) {
	}
	pE = m.G0
	c3 = pE - 16
	m.G0 = c3
	pF = *(*int32)(unsafe.Add(a, _consts[89]))
	if pF == 0 {
		goto ea
	}
eb:
	m.G0 = c3 + 16
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(s+324))) = gv
	gw = s + 328
	pH = *(*int32)(unsafe.Add(a, uint32(gw)))
	S = gw
	bi = base.B2i32(pH == gv)
	goto dM
ea:
	pG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = pG
	goto eb
dN:
	gx = pI
	goto dO
dP:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(bd == 1) != 0 {
		goto ec
	}
ed:
	goto dQ
ec:
	pK = m.G1
	if pK == 2 {
		goto ee
	}
	J = S
	gy = f
	gz = f
	gA = f
ef:
	pT = m.G1
	if pT == 2 {
		goto eg
	}
	bk = cV
eh:
	p0 = m.G1
	if p0 == 0 {
		goto ei
	}
	bl = gy
	A = gz
	al = gA
ej:
	p6 = m.G1
	if p6 == 0 {
		goto ek
	}
	bm = bl
el:
	p7 = m.G1
	gG = 0
	if base.B2i32(p7 == gG)|base.B2i32(bk == gG) != 0 {
		goto em
	}
en:
	gZ = bm
eo:
	qI = m.G1
	if qI == 0 {
		goto ep
	}
	bt = gZ
eq:
	qM = m.G1
	if qM == 0 {
		goto er
	}
es:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(bk == 1) != 0 {
		goto et
	}
eu:
	q1 = m.G1
	if q1 == 0 {
		goto ev
	}
	hf = bt
ew:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(bk == 2) != 0 {
		goto ex
	}
ey:
	q4 = m.G1
	if q4 == 0 {
		goto ez
	}
D:
	hg = 1
	re = m.G1
	if re == hg {
		do = s
		dp = R
		dq = S
		dr = bi
		ds = hg
		goto k
	}
	goto ed
ee:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 16
	pO = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(bj)))
	pQ = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	J = pP
	gy = pR
	gz = pQ
	gA = pS
	goto ef
l:
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = di
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 4
	ra = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = J
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = al
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 16
	goto D
eg:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	bk = pZ
	goto eh
ei:
	p1 = m.G0
	c4 = 16
	gB = p1 - c4
	m.G0 = gB
	gC = *(*int32)(unsafe.Add(a, _consts[29]))
	p2 = *(*int32)(unsafe.Add(a, uint32(J)))
	gD = p2 + c4
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(gD))))
	p3 = gE & 65519
	*(*uint16)(unsafe.Add(a, uint32(gD))) = uint16(p3)
	if gE&c4 != 0 {
		goto eA
	}
eB:
	p5 = *(*int32)(unsafe.Add(a, _consts[89]))
	bl = p5
	A = gC
	al = gB
	goto ej
eA:
	gF = gC + 608
	p4 = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = p4 - 1
	goto eB
ek:
	if bl != 0 {
		gZ = bl
		goto eo
	}
	bm = al + 12
	goto el
em:
	am = 0
	p8 = m.G1
	if p8 == 2 {
		goto eC
	}
	bo = bm
	gH = am
	gI = am
	gJ = am
eD:
	qh = m.G1
	if qh == 2 {
		goto eE
	}
	gK = am
eF:
	qo = m.G1
	if qo == 0 {
		goto eG
	}
	gQ = am
	bq = gH
	gR = gI
	br = gJ
eH:
	qs = m.G1
	if qs == 0 {
		goto eI
	}
	c7 = gR
eJ:
	qv = m.G1
	gY = 0
	if base.B2i32(qv == gY)|base.B2i32(gK == gY) != 0 {
		goto eK
	}
E:
	qx = m.G1
	if qx == 0 {
		goto eL
	}
F:
	qH = m.G1
	if qH == 1 {
		dh = bm
		di = 0
		goto l
	}
	goto en
eC:
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb - 16
	qc = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(qc)))
	qd = *(*int32)(unsafe.Add(a, uint32(bn)))
	qe = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = qd
	gH = qg
	gI = qe
	gJ = qf
	goto eD
eM:
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = 0
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 4
	qD = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bq
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 16
	goto F
eE:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 4
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	gK = qn
	goto eF
eG:
	qp = m.G0
	c5 = qp - 16
	m.G0 = c5
	gL = *(*int32)(unsafe.Add(a, _consts[29]))
	gM = *(*int32)(unsafe.Add(a, _consts[89]))
	if gM != 0 {
		bp = gM
		goto G
	}
	gN = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = gN
	gO = 0
	gP = *(*int32)(unsafe.Add(a, uint32(gN+28)))
	if gP == gO {
		bp = gO
		goto G
	}
	qq = *(*int32)(unsafe.Add(a, uint32(gP+12)))
	bp = qq
G:
	qr = *(*int32)(unsafe.Add(a, uint32(gL+44)))
	gQ = base.B2i32(bp != qr)
	bq = c5
	gR = bp
	br = gL
	goto eH
eI:
	if gQ == 0 {
		goto eN
	}
	gU = *(*int32)(unsafe.Add(a, _consts[89]))
	if gU != 0 {
		c6 = gU
		goto H
	}
	gV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = gV
	gW = 0
	gX = *(*int32)(unsafe.Add(a, uint32(gV+28)))
	if gX == gW {
		c6 = gW
		goto H
	}
	qu = *(*int32)(unsafe.Add(a, uint32(gX+12)))
	c6 = qu
H:
	c7 = c6
	goto eJ
eN:
	gS = br + 48
	qt = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = qt + 1
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	*(*int32)(unsafe.Add(a, uint32(bo))) = gT
	goto E
eK:
	m.StepsLeft = b - 1
	Fn9079(m, c7, br, bo)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		goto eM
	}
	goto E
eL:
	m.G0 = bq + 16
	goto F
ep:
	qJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(qJ+1404))) = 0
	qK = *(*int32)(unsafe.Add(a, _consts[29]))
	qL = *(*int32)(unsafe.Add(a, uint32(qK+612)))
	bt = base.B2i32(qL != -1)
	goto eq
er:
	if bt == 0 {
		goto eO
	}
eP:
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	bA = *(*int32)(unsafe.Add(a, uint32(A+584)))
	qO = *(*int32)(unsafe.Add(a, uint32(A+588)))
	if bA != qO {
		goto eQ
	}
	g7 = A + 580
	qQ = *(*int32)(unsafe.Add(a, uint32(g7)))
	if bA != 0 {
		goto eR
	}
	dc = 16
eS:
	m.StepsLeft = b - 1
	bB = Fn9844(m, qQ, dc*12)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		hf = bB
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(A+588))) = dc
	*(*int32)(unsafe.Add(a, uint32(g7))) = bB
	qR = *(*int32)(unsafe.Add(a, uint32(A+584)))
	dd = qR
	g8 = bB
eT:
	de = g8 + dd*12
	*(*int32)(unsafe.Add(a, uint32(de))) = db
	*(*int32)(unsafe.Add(a, uint32(A+584))) = dd + 1
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = J - 328
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = J
	g9 = *(*int32)(unsafe.Add(a, uint32(db+524)))
	if g9 != 0 {
		goto eU
	}
	df = 5
eV:
	*(*int32)(unsafe.Add(a, uint32(db+472))) = df
	qS = 18719184
	qT = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = df + qT
	qU = *(*int32)(unsafe.Add(a, _consts[89]))
	if qU == 0 {
		goto eW
	}
eX:
	m.G0 = al + 16
	goto D
eO:
	E = 2533
	T = 3
	t = -256
	c8 = 0
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157])))
	if bu != 0 {
		goto eZ
	}
	g0 = E
e0:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157]))) = g0
	c9 = c8 << 3
	if E != bu {
		goto e1
	}
	g1 = 0
e2:
	if g1 == 0 {
		goto e3
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	if bv != 0 {
		goto e4
	}
	g2 = E
e5:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158]))) = g2
	if bv == 0 {
		goto I
	}
	if E == bv {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	if bw != 0 {
		goto e6
	}
	g3 = E
e7:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159]))) = g3
	if bw == 0 {
		goto J
	}
	if E == bw {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160])))
	if bx != 0 {
		goto e8
	}
	g4 = E
e9:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160]))) = g4
	if bx == 0 {
		goto K
	}
	if E == bx {
		goto K
	}
	g5 = 4
	g6 = t + 32
	if g6 != 0 {
		T = T + g5
		t = g6
		c8 = c8 + g5
		goto eY
	}
	da = -1
fa:
	qN = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(qN+612))) = da
	if da == -1 {
		goto es
	}
	goto eP
c:
	*(*int32)(unsafe.Add(a, uint32(bz+4))) = 0
	da = by
	goto fa
I:
	by = T - 2
	bz = c9 + 18731852
	goto c
J:
	by = T - 1
	bz = c9 + 18731860
	goto c
K:
	by = T
	bz = t + 18732124
	goto c
eZ:
	g0 = bu
	goto e0
e1:
	g1 = bu
	goto e2
e3:
	by = T - 3
	bz = c9 + 18731844
	goto c
e4:
	g2 = bv
	goto e5
e6:
	g3 = bw
	goto e7
e8:
	g4 = bx
	goto e9
eQ:
	qP = *(*int32)(unsafe.Add(a, uint32(A+580)))
	dd = bA
	g8 = qP
	goto eT
eR:
	dc = bA << 1
	goto eS
eU:
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = 5
	if uint32(hb) < uint32(ha) {
		goto fb
	}
	hc = hb
fc:
	df = hc
	goto eV
fb:
	hc = ha
	goto fc
eW:
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	qV = *(*int32)(unsafe.Add(a, uint32(bC+184)))
	qW = *(*int32)(unsafe.Add(a, uint32(bC+44)))
	if qV == qW {
	}
	dg = bC + 48
	qX = *(*int32)(unsafe.Add(a, uint32(dg)))
	hd = qX - 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hd
	*(*int32)(unsafe.Add(a, uint32(al+12))) = hd
	qY = *(*int32)(unsafe.Add(a, uint32(dg)))
	if qY == 0 {
		goto fd
	}
fe:
	goto eX
fd:
	*(*int32)(unsafe.Add(a, uint32(bC+44))) = 0
	goto fe
et:
	m.StepsLeft = b - 1
	Fn4006(m, 16936203, 0)
	a = m.M
	b = m.StepsLeft
	he = 1
	q0 = m.G1
	if q0 == he {
		dh = bt
		di = he
		goto l
	}
	goto eu
ev:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	m.StepsLeft = b - 1
	Fn4006(m, 16778931, 0)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		dh = hf
		di = 2
		goto l
	}
	goto ey
ez:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	bE = R + 24
	rg = *(*int32)(unsafe.Add(a, uint32(bE)))
	dj = rg - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dj
	bF = s + 264
	rh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if rh == 3 {
		hx = bF
		hy = bE
		hz = S
		hA = dj
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = 3
	ri = *(*int32)(unsafe.Add(a, _consts[89]))
	if ri != 0 {
		ht = bF
		hu = bE
		hv = S
		hw = dj
		goto dV
	}
	U = *(*int32)(unsafe.Add(a, _consts[29]))
	hh = U + 48
	dk = *(*int32)(unsafe.Add(a, uint32(hh)))
	rj = *(*int32)(unsafe.Add(a, uint32(U+44)))
	rk = *(*int32)(unsafe.Add(a, uint32(U+184)))
	if rj != rk {
		dl = dk
		goto L
	}
	rl = *(*int32)(unsafe.Add(a, uint32(U+188)))
	if rl != dk {
		dl = dk
		goto L
	}
	rm = *(*int32)(unsafe.Add(a, uint32(U+48)))
	dl = rm
L:
	hi = dl - 1
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	if hi == 0 {
		goto ff
	}
fg:
	goto j
ff:
	*(*int32)(unsafe.Add(a, uint32(U+44))) = 0
	goto fg
dT:
	hl = *(*int32)(unsafe.Add(a, _consts[3]))
	if hl != 0 {
		goto fh
	}
fi:
	hm = *(*int32)(unsafe.Add(a, uint32(an)))
	hn = 4
	ho = *(*int32)(unsafe.Add(a, uint32(an+hn)))
	*(*int32)(unsafe.Add(a, uint32(hm+hn))) = ho
	*(*int32)(unsafe.Add(a, uint32(ho))) = hm
	dm = s + 168
	rr = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = rr - 1
	rs = *(*int32)(unsafe.Add(a, uint32(an+24)))
	hp = s + 228
	rt = *(*int32)(unsafe.Add(a, uint32(hp)))
	if rs == rt {
		goto fj
	}
fk:
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	if dn != 0 {
		goto fl
	}
fm:
	hq = dn
	hr = s - -64
	hs = dm
	goto dU
fh:
	ro = *(*int32)(unsafe.Add(a, uint32(hl+28)))
	rp = *(*int32)(unsafe.Add(a, uint32(ro+12)))
	rq = 1
	*(*uint8)(unsafe.Add(a, uint32(rp+320))) = uint8(rq)
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	goto fk
fl:
	ru = *(*int32)(unsafe.Add(a, uint32(dn+28)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru+12)))
	rw = 0
	*(*uint8)(unsafe.Add(a, uint32(rv+320))) = uint8(rw)
	goto fm
dX:
	m.StepsLeft = b - 1
	Fn4006(m, 16882449, 0)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		do = hx
		dp = hy
		dq = hz
		dr = hA
		ds = 2
		goto k
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	dt = 0
	rM = m.G1
	if rM == 2 {
		goto fn
	}
	hC = dt
	hD = dt
fo:
	rT = m.G1
	if rT == 2 {
		goto fp
	}
	hE = dt
fq:
	r0 = m.G1
	if r0 == 0 {
		goto fr
	}
	dv = hC
	dw = hD
fs:
	r5 = m.G1
	hF = 0
	if base.B2i32(r5 == hF)|base.B2i32(hE == hF) != 0 {
		goto ft
	}
fu:
	r7 = m.G1
	if r7 == 0 {
		goto fv
	}
fw:
	hH = 1
	sh = m.G1
	if sh == hH {
		hI = hH
		goto A
	}
	goto du
fn:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 8
	rQ = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rR = *(*int32)(unsafe.Add(a, uint32(hB)))
	rS = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = rS
	hD = rR
	goto fo
fx:
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = 0
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 4
	sd = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = dw
	*(*int32)(unsafe.Add(a, uint32(hG)+4)) = dv
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 8
	goto fw
fp:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 4
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	hE = rZ
	goto fq
fr:
	r1 = m.G0
	du = r1 - 16
	m.G0 = du
	r2 = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	r3 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r4 = Fn7923(m, r3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(du))) = r4
	dv = r2
	dw = du
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn3986(m, dv, 16876603, dw)
	a = m.M
	b = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		goto fx
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	sv = *(*int32)(unsafe.Add(a, _consts[162]))
	bH = sv
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3986(m, bH, 16962854, 0)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		i = bH
		j = ao
		k = ap
		l = aq
		n = ar
		o = e
		p = as
		q = 12
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	sA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	au = sA
	goto bn
bo:
	av = 0
	sC = m.G1
	if sC == 2 {
		goto fy
	}
	bL = au
	hK = av
	hL = av
	hM = av
fz:
	sL = m.G1
	if sL == 2 {
		goto fA
	}
	hN = av
fB:
	sS = m.G1
	sT = m.G1
	if sT != 0 {
		goto fC
	}
	hO = 12
	hP = *(*int32)(unsafe.Add(a, uint32(bL+hO)))
	hQ = 16
	hR = hP + hQ
	sU = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(hR))) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+hQ)))
	sV = *(*int32)(unsafe.Add(a, uint32(hU+44)))
	sW = *(*int32)(unsafe.Add(a, uint32(hT+hO)))
	if sV == sW {
		goto fD
	}
	dy = hS
fE:
	hV = *(*int32)(unsafe.Add(a, uint32(hP+20)))
	dz = sU
	dA = hV
	dB = dy
	hW = base.B2i32(dy == hV)
fF:
	if hW != 0 {
		goto fG
	}
	hX = 1
fH:
	dC = 0
	sY = m.G1
	if base.B2i32(sY == dC)|base.B2i32(hN == dC) != 0 {
		goto fI
	}
	hY = dC
fJ:
	if hY != 0 {
		goto fK
	}
fL:
	s0 = m.G1
	if s0 == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ta = m.G1
	if ta == 1 {
		i = V
		j = bI
		k = dx
		l = bJ
		n = K
		o = au
		p = at
		q = 13
		goto a
	}
	bN = hZ
	goto bp
fy:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 16
	sG = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = *(*int32)(unsafe.Add(a, uint32(bK)))
	sI = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	sK = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = sH
	hK = sK
	hL = sI
	hM = sJ
	goto fz
fN:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = 0
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = dz
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 16
	hZ = 0
	goto M
fA:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	hN = sR
	goto fB
fC:
	dz = hK
	dA = hL
	dB = hM
	hW = av
	goto fF
fD:
	sX = *(*int32)(unsafe.Add(a, uint32(hU+48)))
	dy = sX
	goto fE
fG:
	hX = sS
	goto fH
fI:
	hY = hX
	goto fJ
fK:
	m.StepsLeft = b - 1
	Fn9085(m, dA, dB)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		goto fN
	}
	goto fL
fM:
	hZ = dz
	goto M
bq:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = at
	tc = m.G0
	dD = tc - 16
	m.G0 = dD
	if K == 0 {
		goto m
	}
	td = *(*int32)(unsafe.Add(a, _consts[29]))
	if td != 0 {
		goto fO
	}
	m.StepsLeft = b - 1
	Fn9842(m, K)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = dD + 16
	dG = V + 160
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	h2 = ti | 3
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(h2)
	tj = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	bP = tj
	dH = h2
	dI = dG
	goto br
fO:
	h0 = *(*int32)(unsafe.Add(a, _consts[89]))
	if h0 == 0 {
		goto fP
	}
	aw = h0
fQ:
	if aw == 0 {
		bO = aw
		goto d
	}
	tf = *(*int32)(unsafe.Add(a, _consts[91]))
	if tf != 0 {
		bO = aw
		goto d
	}
	tg = *(*int32)(unsafe.Add(a, uint32(aw+328)))
	m.StepsLeft = b - 1
	Fn4531(m, tg, K)
	a = m.M
	b = m.StepsLeft
	goto m
d:
	m.StepsLeft = b - 1
	th = Fn4441(m, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, th, K)
	a = m.M
	b = m.StepsLeft
	goto m
fP:
	dE = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = dE
	dF = 0
	if dE == dF {
		bO = dF
		goto d
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	if h1 == 0 {
		bO = dF
		goto d
	}
	te = *(*int32)(unsafe.Add(a, uint32(h1+12)))
	aw = te
	goto fQ
bs:
	dJ = 0
	tl = m.G1
	if tl == 2 {
		goto fR
	}
	w = bP
	W = V
	h3 = dJ
	h4 = dJ
fS:
	tu = m.G1
	if tu == 2 {
		goto fT
	}
	dK = dJ
fU:
	tB = m.G1
	if tB == 0 {
		goto fV
	}
	bR = h3
	dL = h4
fW:
	tK = m.G1
	if bR != 0 {
		goto fX
	}
	ib = 1
fY:
	dM = 0
	tL = m.G1
	if base.B2i32(tL == dM)|base.B2i32(dK == dM) != 0 {
		goto fZ
	}
	ic = dM
f0:
	if ic != 0 {
		goto f1
	}
f2:
	ui = m.G1
	if ui == 0 {
		goto f3
	}
	dU = W
	dV = bR
	dW = dL
f4:
	uo = m.G1
	if dV != 0 {
		goto f5
	}
	iz = 1
f6:
	if iz != 0 {
		goto f7
	}
f8:
	us = m.G1
	if us == 0 {
		goto f9
	}
N:
	uH = m.G1
	if uH == 1 {
		i = V
		j = bP
		k = bN
		l = bJ
		n = dH
		o = dI
		p = at
		q = 14
		goto a
	}
	goto bt
fR:
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to - 16
	tp = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(tp)))
	tq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	tr = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ts = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	w = tq
	W = tr
	h3 = ts
	h4 = tt
	goto fS
O:
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = iG
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC + 4
	uD = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = w
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = iD
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = iF
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 16
	goto N
fT:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx - 4
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	dK = tA
	goto fU
fV:
	h5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if h5 != 0 {
		goto ga
	}
gb:
	h6 = *(*int32)(unsafe.Add(a, uint32(W)))
	h7 = 4
	h8 = *(*int32)(unsafe.Add(a, uint32(W+h7)))
	*(*int32)(unsafe.Add(a, uint32(h6+h7))) = h8
	*(*int32)(unsafe.Add(a, uint32(h8))) = h6
	h9 = w + 168
	tF = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = tF - 1
	ia = *(*int32)(unsafe.Add(a, _consts[3]))
	if ia != 0 {
		goto gc
	}
gd:
	tJ = *(*int32)(unsafe.Add(a, _consts[89]))
	bR = tJ
	dL = w - -64
	goto fW
ga:
	tC = *(*int32)(unsafe.Add(a, uint32(h5+28)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC+12)))
	tE = 1
	*(*uint8)(unsafe.Add(a, uint32(tD+320))) = uint8(tE)
	goto gb
gc:
	tG = *(*int32)(unsafe.Add(a, uint32(ia+28)))
	tH = *(*int32)(unsafe.Add(a, uint32(tG+12)))
	tI = 0
	*(*uint8)(unsafe.Add(a, uint32(tH+320))) = uint8(tI)
	goto gd
fX:
	ib = tK
	goto fY
fZ:
	ic = ib
	goto f0
f1:
	ax = 0
	tM = m.G1
	if tM == 2 {
		goto ge
	}
	id = ax
	ie = ax
	ig = ax
	ih = ax
gf:
	tV = m.G1
	if tV == 2 {
		goto gg
	}
	ii = ax
gh:
	t2 = m.G1
	if t2 == 0 {
		goto gi
	}
	dP = id
	dQ = ie
	dR = ig
	dS = ih
gj:
	t5 = m.G1
	io = 0
	if base.B2i32(t5 == io)|base.B2i32(ii == io) != 0 {
		goto gk
	}
gl:
	t7 = m.G1
	if t7 == 0 {
		goto gm
	}
P:
	uh = m.G1
	if uh == 1 {
		iD = W
		iE = bR
		iF = dL
		iG = 0
		goto O
	}
	goto f2
ge:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 16
	tQ = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tR = *(*int32)(unsafe.Add(a, uint32(bS)))
	tS = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	tU = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	id = tU
	ie = tR
	ig = tS
	ih = tT
	goto gf
gn:
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = 0
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 4
	ud = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dQ
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = dP
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug + 16
	goto P
gg:
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY - 4
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	ii = t1
	goto gh
gi:
	t3 = m.G0
	dN = t3 - 16
	m.G0 = dN
	ij = *(*int32)(unsafe.Add(a, _consts[29]))
	ik = *(*int32)(unsafe.Add(a, _consts[89]))
	if ik != 0 {
		dO = ik
		goto Q
	}
	il = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = il
	im = 0
	in = *(*int32)(unsafe.Add(a, uint32(il+28)))
	if in == im {
		dO = im
		goto Q
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(in+12)))
	dO = t4
Q:
	dP = ij
	dQ = ij + 48
	dR = dN
	dS = dO
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn9079(m, dS, dP, dQ)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == 1 {
		goto gn
	}
	goto gl
gm:
	m.G0 = dR + 16
	goto P
f3:
	ip = *(*int32)(unsafe.Add(a, uint32(w+272)))
	iq = *(*int32)(unsafe.Add(a, uint32(w+268)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	*(*int32)(unsafe.Add(a, uint32(iq+4))) = ip
	ir = 16
	is = *(*int32)(unsafe.Add(a, uint32(W+ir)))
	it = is + 24
	uj = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = 1
	*(*int32)(unsafe.Add(a, uint32(it))) = uj - iu
	iv = is + 28
	uk = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = uk - iu
	ul = m.G0
	dT = ul - ir
	m.G0 = dT
	um = *(*int32)(unsafe.Add(a, _consts[89]))
	if um == 0 {
		goto gp
	}
gq:
	m.G0 = dT + 16
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(w+324))) = iw
	ix = w + 328
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	dU = ix
	dV = base.B2i32(iy == iw)
	dW = iy
	goto f4
gp:
	un = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = un
	goto gq
f5:
	iz = uo
	goto f6
f7:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(dK == 1) != 0 {
		goto gr
	}
gs:
	ur = m.G1
	if ur == 0 {
		goto gt
	}
gu:
	goto f8
gr:
	m.StepsLeft = b - 1
	Fn4554(m, dW)
	a = m.M
	b = m.StepsLeft
	iA = 1
	uq = m.G1
	if uq == iA {
		iD = dU
		iE = dV
		iF = dW
		iG = iA
		goto O
	}
	goto gs
gt:
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	goto gu
f9:
	*(*int32)(unsafe.Add(a, uint32(w+264))) = 3
	*(*int32)(unsafe.Add(a, uint32(w+248))) = 1
	ut = *(*int32)(unsafe.Add(a, _consts[89]))
	if ut == 0 {
		goto gv
	}
gw:
	goto N
gv:
	X = *(*int32)(unsafe.Add(a, _consts[29]))
	iB = X + 48
	dX = *(*int32)(unsafe.Add(a, uint32(iB)))
	uu = *(*int32)(unsafe.Add(a, uint32(X+44)))
	uv = *(*int32)(unsafe.Add(a, uint32(X+184)))
	if uu != uv {
		dY = dX
		goto R
	}
	uw = *(*int32)(unsafe.Add(a, uint32(X+188)))
	if uw != dX {
		dY = dX
		goto R
	}
	ux = *(*int32)(unsafe.Add(a, uint32(X+48)))
	dY = ux
R:
	iC = dY - 1
	*(*int32)(unsafe.Add(a, uint32(iB))) = iC
	if iC == 0 {
		goto gx
	}
gy:
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	goto gy
bu:
	uJ = m.G1
	if uJ == 2 {
		goto gz
	}
	dZ = v
gA:
	uQ = m.G1
	if uQ == 2 {
		goto gB
	}
	iH = 0
gC:
	uX = m.G1
	if uX == 0 {
		goto gD
	}
	d0 = dZ
gE:
	uZ = m.G1
	iJ = 0
	if base.B2i32(uZ == iJ)|base.B2i32(iH == iJ) != 0 {
		goto gF
	}
gG:
	u1 = m.G1
	if u1 == 0 {
		goto gH
	}
gI:
	vc = m.G1
	if vc == 1 {
		i = V
		j = bP
		k = bN
		l = bJ
		n = dH
		o = dI
		p = at
		q = 15
		goto a
	}
	goto bv
gz:
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM - 4
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	dZ = uP
	goto gA
gJ:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = 0
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	iK = 4
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + iK
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = d0
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + iK
	goto gI
gB:
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT - 4
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	iH = uW
	goto gC
gD:
	iI = *(*int32)(unsafe.Add(a, uint32(dZ+12)))
	*(*int32)(unsafe.Add(a, uint32(iI+16))) = bN
	uY = *(*int32)(unsafe.Add(a, uint32(iI+8)))
	d0 = uY
	goto gE
gF:
	m.StepsLeft = b - 1
	Fn9654(m, d0)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		goto gJ
	}
	goto gG
gH:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8406(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, od, d, aD, a3, gP, gQ, gR, aE, aF, f, oe, gS, bY, dv, dw int32
	var a4, gT, dx, gU, of, bZ, dy, og, gV, gW, gX, gY, dz, gZ, dA, g0 int32
	var g1, b0, g2, oh, g3, g4, dB, g5, b1, b2, g6, dC, g7, oi, b3, dD int32
	var oj, g8, g9, ha, hb, dE, hc, dF, hd, he, b4, hf, ok, hg, hh, hi int32
	var hj, dG, dH, hk, b5, dI, dJ, hl, hm, hn, dK, ho, ol, b6, dL, om int32
	var hp, hq, hr, hs, dM, ht, dN, hu, hv, b7, hw, on, hx, hy, dO, dP int32
	var dQ, Y, aG, aH, hz, dR, hA, oo, b8, dS, op, hB, hC, hD, hE, dT int32
	var hF, dU, hG, hH, b9, hI, oq, hJ, hK, hL, hM, hN, dV, ca, dW, dX int32
	var dY, o, dZ, a5, hO, d0, hP, or, cb, d1, os, hQ, hR, hS, hT, d2 int32
	var hU, d3, hV, hW, cc, hX, ot, hY, hZ, d4, cd, d5, h0, h1, d6, h2 int32
	var ou, ce, d7, ov, h3, h4, h5, h6, d8, h7, d9, h8, h9, cf, ia, ow int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, a6, cg, af, aI, aJ, il, ox int32
	var aK, Z, oy, im, in, io, ip, ea, iq, ir, aL, eb, ec, is, ed, oz int32
	var ee, D, it, iu, iv, iw, a7, a8, q, ix, iy, iz, iA, a9, K, ch int32
	var iB, ci, ef, cj, ba, ck, cl, iC, eg, cm, iD, bb, iE, bc, ag, bd int32
	var cn, be, iF, eh, ei, iG, co, cp, ej, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, ek, ah, cq, ai, L, aj, el, bf, cr, em, en, aM, iP, cs, eo int32
	var oA, ep, ct, oB, cu, iQ, cv, eq, iR, cw, iS, bg, cx, er, oC, iT int32
	var iU, iV, iW, iX, cy, cz, es, cA, iY, bh, bi, bj, bk, bl, iZ, oD int32
	var bm, cB, cC, bn, p, H, bo, bp, et, eu, i0, i1, i2, i3, oE, i4 int32
	var cD, ev, i5, ew, i6, ex, cE, i7, i8, i9, ey, ja, jb, jc, jd, je int32
	var jf, jg, ez, eA, jh, ji, jj, eB, jk, eC, jl, n, bq, cF, jm, jn int32
	var jo, jp, eD, v, jq, jr, ak, js, jt, ju, cG, eE, jv, jw, jx, jy int32
	var jz, jA, eF, cH, jB, cI, eG, eH, jC, br, w, jD, oF, jE, jF, jG int32
	var jH, jI, jJ, cJ, al, cK, eI, jK, E, eJ, oG, aN, eK, jL, jM, jN int32
	var am, jO, jP, jQ, jR, jS, jT, jU, cL, jV, jW, oH, jX, oI, eL, bs int32
	var jY, jZ, oJ, eM, cM, bt, j0, j1, j2, j3, eN, eO, eP, j4, F, oK int32
	var j5, aO, eQ, j6, j7, j8, an, j9, ka, kb, kc, kd, ke, kf, cN, kg int32
	var kh, oL, ki, oM, eR, bu, kj, kk, oN, eS, cO, bv, kl, km, aa, kn int32
	var ko, kp, kq, bw, oO, bx, by, eT, y, kr, ks, oP, eU, aP, kt, ao int32
	var ku, aQ, kv, kw, eV, oQ, kx, aR, ky, kz, kA, ap, oR, bz, kB, eW int32
	var eX, kC, kD, kE, kF, eY, eZ, bA, cP, bB, e0, bC, kG, e1, kH, e2 int32
	var aq, I, bD, kI, N, bE, kJ, kK, bF, cQ, kL, kM, kN, aS, kO, t int32
	var z, kP, e3, cR, oS, kQ, cS, e4, kR, e5, e6, e7, kS, cT, e8, e9 int32
	var cU, oT, kT, fa, cV, fb, kU, kV, kW, kX, kY, kZ, cW, ab, k0, fc int32
	var fd, k1, fe, k2, k3, k4, k5, k6, ff, fg, k7, k8, k9, fh, la, lb int32
	var fi, cX, x, lc, ld, fj, oU, le, aT, lf, lg, lh, ar, oV, bG, li int32
	var fk, fl, lj, lk, ll, lm, fm, fn, bH, cY, bI, fo, bJ, ln, fp, lo int32
	var fq, as, J, bK, lp, O, bL, lq, lr, bM, cZ, ls, lt, lu, c0, A int32
	var fr, fs, c1, oW, lv, ft, c2, fu, lw, lx, ly, lz, lA, lB, c3, ac int32
	var lC, fv, fw, lD, fx, lE, lF, lG, lH, lI, fy, fz, lJ, lK, lL, fA int32
	var lM, lN, fB, c4, B, fC, fD, c5, oX, lO, fE, c6, fF, lP, lQ, lR int32
	var lS, lT, lU, c7, ad, lV, fG, fH, lW, fI, lX, lY, lZ, l2, l3, fJ int32
	var fK, l4, l5, l6, fL, l7, l8, fM, c8, u, c, l9, aU, ma, bN, fN int32
	var mb, c9, mc, md, me, mf, mg, mh, mi, fO, mj, oY, da, fP, oZ, mk int32
	var fQ, ml, mm, mn, mo, mp, mq, db, at, mr, fR, fS, ms, mt, mu, fT int32
	var mv, mw, C, mx, fU, my, mz, dc, mA, mB, mC, bO, mD, r, fV, mE int32
	var mF, dd, o0, fW, de, P, o1, fX, aV, o2, fY, aW, o3, fZ, aX, o4 int32
	var f0, f1, mG, au, mH, o5, mI, mJ, o6, df, f2, f3, mK, o7, mL, f4 int32
	var f5, mM, mN, dg, o8, f6, dh, Q, o9, f7, aY, pa, f8, aZ, pb, f9 int32
	var a0, pc, ga, gb, mO, av, mP, pd, mQ, mR, pe, di, gc, gd, mS, pf int32
	var mT, ge, gf, pg, ph, pi, gg, mU, dj, mV, mW, mX, mY, mZ, m0, dk int32
	var gh, gi, m1, R, S, T, U, bP, dl, bQ, m2, m3, m4, m5, m6, m7 int32
	var m8, gj, gk, gl, m9, gm, gn, gp, gq, gr, g, j, k, l int32
	var aw, gs, na, gt, nb, nc, a1, gu, gv, a2, nd, ne, nf, bR, ax, ng float64
	var nh, bS, ay, ni, nj, bT, nk, pj, nl, az, pk, pl, pm, pn, aA, po float64
	var dm, gw, pp, gx, nm, pq, pr, dn, gy, ps, gz, do, bU, G, e, nn float64
	var no, s, np, gA, nq, nr, ns, nt, dp, gB, nu, gC, gD, nv, V, aB float64
	var nw, gE, nx, ny, nz, gF, gG, gH, W, gI, aC, nA, dq, X, bV, nB float64
	var gJ, gK, h, nC float64
	var nD, dr, nE, bW, nF, nG, pt, nH, pu, ds, nI, pv, nJ, pw, nK, gL int64
	var nL, nM, px, nN, nO, gM, bX, nP, nQ, py, nR, pz, dt, nS, pA, nT int64
	var pB, nU, gN, nV, nW, pC, nX, nY, gO, ae, nZ, n0, n1, n2, n3, n4 int64
	var n5, du, n6, n7, n8, n9, oa, ob, oc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oy, oA, oB, oC, oO, oR, oS, oV, o1, o2, o3, o4, o9, pa, pb, pc
	i = 0
	aw = float64(0)
	od = m.G0
	d = od - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, _consts[103])) = i
	aD = l0
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if uint32(a3-9) < 5 {
		goto C
	}
	switch a3 - 32 {
	case 0:
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12:
		aE = aD
		aF = a3
		f = i
		goto D
	case 11:
		goto aD
	case 13:
		goto aE
	default:
	}
	if a3 == 0 {
		goto g
	}
	aE = aD
	aF = a3
	f = i
D:
	if aF != 48 {
		goto aF
	}
	oe = int32(*(*uint8)(unsafe.Add(b, uint32(aE+1))))
	if oe|32 != 120 {
		goto aG
	}
	dw = aE + 2
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(dw))))
	if a4 == 0 {
		gp = l0
		gq = l1
		gr = d
		gK = aw
		goto p
	}
	gT = 18086752
	dx = base.I32_extend8_s(a4)
	gU = 33
	of = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if of == dx&255 {
		gZ = gT
		dA = gU
		goto aH
	}
	bZ = gT
	dy = gU
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	og = *(*int32)(unsafe.Add(b, uint32(bZ)))
	gV = og ^ dx&255*16843009
	gW = -2139062144
	if (16843008-gV|gV)&gW != gW {
		g0 = bZ
		g1 = dy
		goto aJ
	}
	gX = 4
	gY = bZ + gX
	dz = dy - gX
	if 3 < uint32(dz) {
		bZ = gY
		dy = dz
		goto aI
	}
	gZ = gY
	dA = dz
aH:
	if dA == 0 {
		goto aK
	}
	g0 = gZ
	g1 = dA
aJ:
	b0 = g0
	g2 = g1
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oh = int32(*(*uint8)(unsafe.Add(b, uint32(b0))))
	if dx&255 == oh {
		goto aM
	}
	g3 = 1
	g4 = g2 - g3
	if g4 != 0 {
		b0 = b0 + g3
		g2 = g4
		goto aL
	}
aK:
	dB = 0
aN:
	if base.B2i32(dB == 0)&base.B2i32(a4 != 46) != 0 {
		gp = l0
		gq = l1
		gr = d
		gK = aw
		goto p
	}
	if a4 == 48 {
		goto aO
	}
	hj = a4
	dG = dB
	dH = dw
aP:
	if dG == 0 {
		goto aQ
	}
	hk = dG
	b5 = dH + 1
	dI = -4
	gs = float64(1)
	na = aw
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gt = base.F64_add(base.F64_mul(gs, base.F64_convert_i32_u(hk&15)), na)
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	if dJ == 0 {
		goto aS
	}
	hl = dI + 4
	hm = b5 + 1
	nb = base.F64_mul(gs, float64(0.0625))
	hn = 18086752
	dK = base.I32_extend8_s(dJ)
	ho = 33
	ol = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if ol == dK&255 {
		ht = hn
		dN = ho
		goto aT
	}
	b6 = hn
	dL = ho
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	om = *(*int32)(unsafe.Add(b, uint32(b6)))
	hp = om ^ dK&255*16843009
	hq = -2139062144
	if (16843008-hp|hp)&hq != hq {
		hu = b6
		hv = dL
		goto aV
	}
	hr = 4
	hs = b6 + hr
	dM = dL - hr
	if 3 < uint32(dM) {
		b6 = hs
		dL = dM
		goto aU
	}
	ht = hs
	dN = dM
aT:
	if dN == 0 {
		goto aW
	}
	hu = ht
	hv = dN
aV:
	b7 = hu
	hw = hv
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	on = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	if dK&255 == on {
		goto aY
	}
	hx = 1
	hy = hw - hx
	if hy != 0 {
		b7 = b7 + hx
		hw = hy
		goto aX
	}
aW:
	dO = 0
aZ:
	if dO != 0 {
		hk = dO
		b5 = hm
		dI = hl
		gs = nb
		na = gt
		goto aR
	}
	dP = dJ
	dQ = hm - 1
	Y = hl
	nc = nb
	a1 = gt
a0:
	if dP != 46 {
		cg = dP
		af = dQ
		aI = Y
		ax = a1
		goto q
	}
	aG = dQ + 1
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if aH == 0 {
		a8 = aG
		q = Y
		ay = a1
		goto e
	}
	hz = 18086752
	dR = base.I32_extend8_s(aH)
	hA = 33
	oo = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if oo == dR&255 {
		hF = hz
		dU = hA
		goto a1
	}
	b8 = hz
	dS = hA
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	op = *(*int32)(unsafe.Add(b, uint32(b8)))
	hB = op ^ dR&255*16843009
	hC = -2139062144
	if (16843008-hB|hB)&hC != hC {
		hG = b8
		hH = dS
		goto a3
	}
	hD = 4
	hE = b8 + hD
	dT = dS - hD
	if 3 < uint32(dT) {
		b8 = hE
		dS = dT
		goto a2
	}
	hF = hE
	dU = dT
a1:
	if dU == 0 {
		goto a4
	}
	hG = hF
	hH = dU
a3:
	b9 = hG
	hI = hH
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oq = int32(*(*uint8)(unsafe.Add(b, uint32(b9))))
	if dR&255 == oq {
		goto a6
	}
	hJ = 1
	hK = hI - hJ
	if hK != 0 {
		b9 = b9 + hJ
		hI = hK
		goto a5
	}
a4:
	hL = 0
a7:
	if hL == 0 {
		cg = aH
		af = aG
		aI = Y
		ax = a1
		goto q
	}
	if 0 <= Y {
		dX = aH
		dY = aG
		o = Y
		goto E
	}
	if aH != 48 {
		dX = aH
		dY = aG
		o = Y
		goto E
	}
	hM = aG
	hN = Y
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dV = hN - 4
	ca = hM + 1
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(ca))))
	if dW == 48 {
		hM = ca
		hN = dV
		goto a8
	}
	if dW == 0 {
		a8 = ca
		q = dV
		ay = a1
		goto e
	}
	dX = dW
	dY = ca
	o = dV
E:
	dZ = dX
	a5 = dY + 1
	gu = nc
	gv = a1
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hO = 18086752
	d0 = base.I32_extend8_s(dZ)
	hP = 33
	or = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if or == d0&255 {
		hU = hO
		d3 = hP
		goto ba
	}
	cb = hO
	d1 = hP
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	os = *(*int32)(unsafe.Add(b, uint32(cb)))
	hQ = os ^ d0&255*16843009
	hR = -2139062144
	if (16843008-hQ|hQ)&hR != hR {
		hV = cb
		hW = d1
		goto bc
	}
	hS = 4
	hT = cb + hS
	d2 = d1 - hS
	if 3 < uint32(d2) {
		cb = hT
		d1 = d2
		goto bb
	}
	hU = hT
	d3 = d2
ba:
	if d3 == 0 {
		goto bd
	}
	hV = hU
	hW = d3
bc:
	cc = hV
	hX = hW
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ot = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	if d0&255 == ot {
		goto bf
	}
	hY = 1
	hZ = hX - hY
	if hZ != 0 {
		cc = cc + hY
		hX = hZ
		goto be
	}
bd:
	d4 = 0
bg:
	if d4 != 0 {
		goto bh
	}
	cg = dZ
	af = a5 - 1
	aI = o
	ax = gv
q:
	if (cg|32)&255 != 112 {
		a8 = af
		q = aI
		ay = ax
		goto e
	}
	aJ = 1
	il = af + aJ
	ox = int32(*(*int8)(unsafe.Add(b, uint32(il))))
	aK = 44 - ox
	Z = aK >> 31
	oy = base.B2i32(aK^Z-Z == aJ)
	if aK^Z-Z == aJ {
		goto bi
	}
	im = aJ
bj:
	in = int32(*(*uint8)(unsafe.Add(b, uint32(af+im))))
	if uint32((in-58)&255) < 246 {
		goto g
	}
	if aK^Z-Z == aJ {
		goto bk
	}
	io = il
bl:
	ip = 1
	if aK^Z-Z == aJ {
		goto bm
	}
	ea = ip
bn:
	iq = in
	ir = 0
	aL = io + ip
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eb = int32(*(*int8)(unsafe.Add(b, uint32(aL))))
	ec = iq + ir*10 - 48
	if 2096 <= ec+ea*aI {
		goto bp
	}
	if uint32((eb-48)&255) < 10 {
		iq = eb
		ir = ec
		aL = aL + 1
		goto bo
	}
	ee = aL
F:
	D = ec*ea + aI
	if 1024 <= D {
		goto bq
	}
	if -1023 < D {
		bS = ax
		a7 = D
		goto h
	}
	nh = base.F64_mul(ax, float64(2.004168360008973e-292))
	if 4294965304 < uint32(D) {
		goto br
	}
	iv = -2960
	if uint32(D) <= uint32(iv) {
		goto bs
	}
	iw = D
bt:
	bS = base.F64_mul(nh, float64(2.004168360008973e-292))
	a7 = iw + 1938
h:
	g = l1
	j = ee
	k = d
	l = f
	h = base.F64_mul(bS, base.F64_reinterpret_i64(base.I64_extend_i32_u(a7+1023)<<52))
a:
	if g != 0 {
		goto bu
	}
bv:
	m.G0 = k + 16
	if l != 0 {
		goto bw
	}
	nC = h
bx:
	m.StepsLeft = a
	return nC
p:
	g = gq
	j = gp
	k = gr
	l = 0
	h = gK
	goto a
g:
	gp = l0
	gq = l1
	gr = d
	gK = float64(0)
	goto p
C:
	aD = aD + 1
	goto aC
G:
	gQ = aD + 1
	gR = int32(*(*uint8)(unsafe.Add(b, uint32(gQ))))
	if gR != 0 {
		aE = gQ
		aF = gR
		f = gP
		goto D
	}
	goto g
aE:
	gP = 1
	goto G
aD:
	gP = 0
	goto G
H:
	iB = base.I32_extend8_s(ch)
	if 9 < uint32((ch-48)&255) {
		goto by
	}
	ci = i
	ef = iB
	cj = i
	ba = i
bz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ba <= 8 {
		goto bA
	}
	if 16 < uint32(ba) {
		ck = ci
		cl = cj
		goto I
	}
	ck = ci*10 + ef - 48
	cl = cj
I:
	iC = 1
	eg = ba + iC
	cm = int32(*(*int8)(unsafe.Add(b, uint32(K+ba+iC))))
	if uint32((cm-48)&255) < 10 {
		ci = ck
		ef = cm
		cj = cl
		ba = eg
		goto bz
	}
	iD = cm
	bb = ck
	iE = cm
	bc = cl
	ag = eg
	bd = K + eg
bB:
	if iD&255 != 46 {
		goto bC
	}
	cn = bd + 1
	be = int32(*(*int8)(unsafe.Add(b, uint32(cn))))
	if uint32(be-58) < 4294967286 {
		goto bD
	}
	if ag != 0 {
		goto bE
	}
	if be == 48 {
		goto bF
	}
	co = be
	cp = cn
	ej = i
bG:
	if 9 <= uint32(co-49) {
		bm = K
		cB = bb
		cC = co
		bn = bc
		p = i
		H = cp
		bo = ej
		bp = i
		goto i
	}
	iH = co
	iI = i
	iJ = 0
	iK = cp
	iL = ej
	iM = cp
	iN = 1
bH:
	iO = K
	ek = iN
	ah = bb
	cq = iH
	ai = bc
	L = iI
	aj = iJ
	el = iK
	bf = iL
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ek == 0 {
		goto bI
	}
	cr = aj + 1
	if 60 < L {
		goto bJ
	}
	em = cq - 48
	if em == 0 {
		goto bK
	}
	en = cr + bf
	if cr < 2 {
		goto bL
	}
	if aj == 1 {
		goto bM
	}
	aM = L
	iP = aj & 2147483646
	cs = ah
	eo = ai
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oA = base.B2i32(aM < 9)
	if aM < 9 {
		goto bO
	}
	ep = eo
bP:
	ct = aM + 1
	oB = base.B2i32(ct < 9)
	if ct < 9 {
		goto bQ
	}
	cu = ep
bR:
	if ct < 18 {
		goto bS
	}
	iQ = cs
bT:
	if aM < 9 {
		goto bU
	}
	cv = iQ
bV:
	eq = aM + 2
	if eq < 18 {
		goto bW
	}
	iR = cv
bX:
	if ct < 9 {
		goto bY
	}
	cw = iR
bZ:
	iS = iP - 2
	if iS != 0 {
		aM = eq
		iP = iS
		cs = cw
		eo = cu
		goto bN
	}
	if aj&1 == 0 {
		iW = cw
		iX = cu
		goto b0
	}
	bg = eq
	cx = cw
	er = cu
b1:
	oC = base.B2i32(bg < 9)
	if bg < 9 {
		goto b2
	}
	iT = er
b3:
	if bg+1 < 18 {
		goto b4
	}
	iU = cx
b5:
	if bg < 9 {
		goto b6
	}
	iV = iU
b7:
	iW = iV
	iX = iT
b0:
	cy = iW
	cz = iX
	es = L + aj
b8:
	cA = es + 1
	if es <= 8 {
		goto b9
	}
	iY = 0
	if 17 < cA {
		bh = cy
		bi = cz
		bj = cA
		bk = iY
		bl = en
		goto j
	}
	bh = cy*10 + em
	bi = cz
	bj = cA
	bk = iY
	bl = en
j:
	iZ = el + 1
	oD = int32(*(*int8)(unsafe.Add(b, uint32(iZ))))
	iO = iM
	ek = 0
	ah = bh
	cq = oD
	ai = bi
	L = bj
	aj = bk
	el = iZ
	bf = bl
	goto J
aF:
	K = aE
	ch = aF
	goto H
aG:
	gS = aE
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bY = gS + 1
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	if dv == 48 {
		gS = bY
		goto ca
	}
	if dv != 0 {
		K = bY
		ch = dv
		goto H
	}
	g = l1
	j = bY
	k = d
	l = f
	h = aw
	goto a
aM:
	dB = b0
	goto aN
aO:
	g5 = dw
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = g5 + 1
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	if b2 == 48 {
		g5 = b1
		goto cb
	}
	if b2 == 0 {
		g = l1
		j = b1
		k = d
		l = f
		h = aw
		goto a
	}
	g6 = 18086752
	dC = base.I32_extend8_s(b2)
	g7 = 33
	oi = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if oi == dC&255 {
		hc = g6
		dF = g7
		goto cc
	}
	b3 = g6
	dD = g7
cd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oj = *(*int32)(unsafe.Add(b, uint32(b3)))
	g8 = oj ^ dC&255*16843009
	g9 = -2139062144
	if (16843008-g8|g8)&g9 != g9 {
		hd = b3
		he = dD
		goto ce
	}
	ha = 4
	hb = b3 + ha
	dE = dD - ha
	if 3 < uint32(dE) {
		b3 = hb
		dD = dE
		goto cd
	}
	hc = hb
	dF = dE
cc:
	if dF == 0 {
		goto cf
	}
	hd = hc
	he = dF
ce:
	b4 = hd
	hf = he
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ok = int32(*(*uint8)(unsafe.Add(b, uint32(b4))))
	if dC&255 == ok {
		goto ch
	}
	hg = 1
	hh = hf - hg
	if hh != 0 {
		b4 = b4 + hg
		hf = hh
		goto cg
	}
cf:
	hi = 0
ci:
	hj = b2
	dG = hi
	dH = b1
	goto aP
ch:
	hi = b4
	goto ci
e:
	if 1024 <= q {
		goto cj
	}
	if -1023 < q {
		bT = ay
		a9 = q
		goto k
	}
	nj = base.F64_mul(ay, float64(2.004168360008973e-292))
	if 4294965304 < uint32(q) {
		goto ck
	}
	iz = -2960
	if uint32(q) <= uint32(iz) {
		goto cl
	}
	iA = q
cm:
	bT = base.F64_mul(nj, float64(2.004168360008973e-292))
	a9 = iA + 1938
k:
	g = l1
	j = a8
	k = d
	l = f
	h = base.F64_mul(bT, base.F64_reinterpret_i64(base.I64_extend_i32_u(a9+1023)<<52))
	goto a
aS:
	a8 = b5
	q = dI + 4
	ay = gt
	goto e
aQ:
	dP = hj
	dQ = dH
	Y = -4
	nc = float64(1)
	a1 = aw
	goto a0
aY:
	dO = b7
	goto aZ
a6:
	hL = b9
	goto a7
cn:
	if 1024 <= o {
		goto co
	}
	if -1023 < o {
		bR = a2
		a6 = o
		goto l
	}
	nf = base.F64_mul(a2, float64(2.004168360008973e-292))
	if 4294965304 < uint32(o) {
		goto cp
	}
	ij = -2960
	if uint32(o) <= uint32(ij) {
		goto cq
	}
	ik = o
cr:
	bR = base.F64_mul(nf, float64(2.004168360008973e-292))
	a6 = ik + 1938
l:
	g = l1
	j = ig - 1
	k = d
	l = f
	h = base.F64_mul(bR, base.F64_reinterpret_i64(base.I64_extend_i32_u(a6+1023)<<52))
	goto a
cs:
	ie = int32(*(*uint8)(unsafe.Add(b, uint32(a5))))
	ig = a5 + 1
	if ie != 0 {
		dZ = ie
		a5 = ig
		gu = nd
		gv = a2
		goto a9
	}
	goto cn
bf:
	d4 = cc
	goto bg
bh:
	a2 = base.F64_add(base.F64_mul(gu, base.F64_convert_i32_u(d4&15)), gv)
	nd = base.F64_mul(gu, float64(0.0625))
	if base.F64_ne(nd, float64(0)) != 0 {
		goto cs
	}
	cd = a5
ct:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(cd))))
	if d5 == 0 {
		a8 = cd
		q = o
		ay = a2
		goto e
	}
	h0 = cd + 1
	h1 = 18086752
	d6 = base.I32_extend8_s(d5)
	h2 = 33
	ou = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if ou == d6&255 {
		h7 = h1
		d9 = h2
		goto cu
	}
	ce = h1
	d7 = h2
cv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ov = *(*int32)(unsafe.Add(b, uint32(ce)))
	h3 = ov ^ d6&255*16843009
	h4 = -2139062144
	if (16843008-h3|h3)&h4 != h4 {
		h8 = ce
		h9 = d7
		goto cw
	}
	h5 = 4
	h6 = ce + h5
	d8 = d7 - h5
	if 3 < uint32(d8) {
		ce = h6
		d7 = d8
		goto cv
	}
	h7 = h6
	d9 = d8
cu:
	if d9 == 0 {
		goto cx
	}
	h8 = h7
	h9 = d9
cw:
	cf = h8
	ia = h9
cy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ow = int32(*(*uint8)(unsafe.Add(b, uint32(cf))))
	if d6&255 == ow {
		goto cz
	}
	ib = 1
	ic = ia - ib
	if ic != 0 {
		cf = cf + ib
		ia = ic
		goto cy
	}
cx:
	id = 0
cA:
	if id != 0 {
		cd = h0
		goto ct
	}
	cg = d5
	af = h0 - 1
	aI = o
	ax = a2
	goto q
cz:
	id = cf
	goto cA
co:
	ne = base.F64_mul(a2, float64(8.98846567431158e+307))
	if uint32(o) < 2047 {
		goto cB
	}
	ih = 3069
	if uint32(ih) <= uint32(o) {
		goto cC
	}
	ii = o
cD:
	bR = base.F64_mul(ne, float64(8.98846567431158e+307))
	a6 = ii - 2046
	goto l
cB:
	bR = ne
	a6 = o - 1023
	goto l
cC:
	ii = ih
	goto cD
cp:
	bR = nf
	a6 = o + 969
	goto l
cq:
	ik = ij
	goto cr
bi:
	im = 2
	goto bj
bk:
	io = af + 2
	goto bl
bm:
	ea = aK
	goto bn
bp:
	if 9 < uint32(eb-48) {
		ee = aL
		goto F
	}
	is = aL
cE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ed = is + 1
	oz = int32(*(*int8)(unsafe.Add(b, uint32(ed))))
	if uint32(oz-48) < 10 {
		is = ed
		goto cE
	}
	ee = ed
	goto F
bq:
	ng = base.F64_mul(ax, float64(8.98846567431158e+307))
	if uint32(D) < 2047 {
		goto cF
	}
	it = 3069
	if uint32(it) <= uint32(D) {
		goto cG
	}
	iu = D
cH:
	bS = base.F64_mul(ng, float64(8.98846567431158e+307))
	a7 = iu - 2046
	goto h
cF:
	bS = ng
	a7 = D - 1023
	goto h
cG:
	iu = it
	goto cH
br:
	bS = nh
	a7 = D + 969
	goto h
bs:
	iw = iv
	goto bt
cj:
	ni = base.F64_mul(ay, float64(8.98846567431158e+307))
	if uint32(q) < 2047 {
		goto cI
	}
	ix = 3069
	if uint32(ix) <= uint32(q) {
		goto cJ
	}
	iy = q
cK:
	bT = base.F64_mul(ni, float64(8.98846567431158e+307))
	a9 = iy - 2046
	goto k
cI:
	bT = ni
	a9 = q - 1023
	goto k
cJ:
	iy = ix
	goto cK
ck:
	bT = nj
	a9 = q + 969
	goto k
cl:
	iA = iz
	goto cm
by:
	iD = ch
	bb = i
	iE = iB
	bc = i
	ag = i
	bd = K
	goto bB
bA:
	ck = ci
	cl = cj*10 + ef - 48
	goto I
i:
	et = 0
	if cC&-33 != 69 {
		goto cL
	}
	if aF == 48 {
		goto K
	}
	if p != 0 {
		goto K
	}
	if bo == 0 {
		goto g
	}
K:
	eu = 1
	i0 = H + eu
	i1 = int32(*(*uint8)(unsafe.Add(b, uint32(i0))))
	switch i1 - 43 {
	case 0:
		i2 = eu
		goto L
	default:
		i4 = eu
		cD = i1
		ev = i0
	case 2:
		goto cM
	}
cN:
	if 9 < uint32((cD-48)&255) {
		goto cO
	}
	if cD&255 == 48 {
		goto cP
	}
	ex = cD
	cE = ev
cQ:
	if 8 < uint32((ex-49)&255) {
		goto cR
	}
	i7 = 48
	i8 = 255
	i9 = (ex - i7) & i8
	ey = cE + 1
	ja = int32(*(*uint8)(unsafe.Add(b, uint32(ey))))
	if uint32((ja-i7)&i8) <= 9 {
		goto cS
	}
	eB = ey
	jk = i9
cT:
	if 8 < eB-cE {
		goto cU
	}
	eC = jk
cV:
	if i4 != 0 {
		goto cW
	}
	jl = 0 - eC
cX:
	n = eB
	bq = jl
	cF = H
r:
	if p == 0 {
		goto cY
	}
	jp = 17
	if jp <= p {
		goto cZ
	}
	eD = p
c0:
	v = bq - bp
	nk = base.F64_convert_i32_u(bn)
	if 10 <= p {
		goto c1
	}
	az = nk
c2:
	if bq == bp {
		g = l1
		j = n
		k = d
		l = f
		h = az
		goto a
	}
	if 0 < v {
		goto c3
	}
	if uint32(v) < 4294967274 {
		aA = az
		goto s
	}
	pn = *(*float64)(unsafe.Add(b, uint32(18087056-v<<3)))
	g = l1
	j = n
	k = d
	l = f
	h = base.F64_div(az, pn)
	goto a
bC:
	bm = K
	cB = bb
	cC = iE
	bn = bc
	p = ag
	H = bd
	bo = i
	bp = i
	goto i
bD:
	bm = K
	cB = bb
	cC = be
	bn = bc
	p = ag
	H = cn
	bo = i
	bp = i
	goto i
bE:
	iF = 0
	iH = be
	iI = ag
	iJ = iF
	iK = cn
	iL = i
	iM = K
	iN = iF
	goto bH
bF:
	eh = i
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ei = eh + 1
	iG = int32(*(*int8)(unsafe.Add(b, uint32(eh+bd+2))))
	if iG == 48 {
		eh = ei
		goto c4
	}
	co = iG
	cp = bd + ei + 1
	ej = ei
	goto bG
c5:
	ek = 1
	goto J
bI:
	if uint32(cq-48) <= 9 {
		goto c5
	}
	bm = iO
	cB = ah
	cC = cq
	bn = ai
	p = L
	H = el
	bo = aj
	bp = bf
	goto i
bJ:
	bh = ah
	bi = ai
	bj = L
	bk = cr
	bl = bf
	goto j
bK:
	bh = ah
	bi = ai
	bj = L
	bk = cr
	bl = bf
	goto j
bL:
	cy = ah
	cz = ai
	es = L
	goto b8
bM:
	bg = L
	cx = ah
	er = ai
	goto b1
bO:
	ep = eo * 10
	goto bP
bQ:
	cu = ep * 10
	goto bR
bS:
	iQ = cs * 10
	goto bT
bU:
	cv = cs
	goto bV
bW:
	iR = cv * 10
	goto bX
bY:
	cw = cv
	goto bZ
b2:
	iT = er * 10
	goto b3
b4:
	iU = cx * 10
	goto b5
b6:
	iV = cx
	goto b7
b9:
	bh = cy
	bi = cz*10 + em
	bj = cA
	bk = 0
	bl = en
	goto j
cL:
	n = H
	bq = et
	cF = l0
	goto r
L:
	i3 = H + 2
	oE = int32(*(*uint8)(unsafe.Add(b, uint32(i3))))
	i4 = i2
	cD = oE
	ev = i3
	goto cN
cM:
	i2 = 0
	goto L
cO:
	n = H
	bq = et
	cF = H
	goto r
cP:
	i5 = ev
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ew = i5 + 1
	i6 = int32(*(*uint8)(unsafe.Add(b, uint32(ew))))
	if i6 == 48 {
		i5 = ew
		goto c6
	}
	ex = i6
	cE = ew
	goto cQ
cR:
	n = cE
	bq = et
	cF = H
	goto r
cS:
	jb = ey
	jc = i9
	jd = ja
c7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	je = 10
	jf = 255
	jg = 48
	ez = jc*je + jd&jf - jg
	eA = jb + 1
	jh = int32(*(*uint8)(unsafe.Add(b, uint32(eA))))
	if uint32((jh-jg)&jf) < uint32(je) {
		jb = eA
		jc = ez
		jd = jh
		goto c7
	}
	ji = 19999
	if ji <= ez {
		goto c8
	}
	jj = ez
c9:
	eB = eA
	jk = jj
	goto cT
c8:
	jj = ji
	goto c9
cU:
	eC = 19999
	goto cV
cW:
	jl = eC
	goto cX
cY:
	jm = base.B2i32(aF == 48) | base.B2i32(bo != 0)
	if jm != 0 {
		goto da
	}
	jn = cF
db:
	if jm != 0 {
		goto dc
	}
	jo = 0
dd:
	g = l1
	j = jn
	k = d
	l = jo
	h = aw
	goto a
da:
	jn = n
	goto db
dc:
	jo = f
	goto dd
cZ:
	eD = jp
	goto c0
s:
	ak = v + (p - eD)
	if 0 < ak {
		goto de
	}
	eF = 0
	if eF <= ak {
		w = eF
		G = aA
		goto d
	}
	cH = 0 - ak
	jB = cH & 15
	if jB != 0 {
		goto df
	}
	dn = aA
dg:
	cI = cH >> 4
	if cI == 0 {
		w = eF
		G = dn
		goto d
	}
	if 31 < cI {
		goto M
	}
	if 0 < cI {
		goto dh
	}
	do = dn
di:
	if cH&256 == 0 {
		bU = do
		goto t
	}
	dr = base.I64_reinterpret_f64(do)
	br = base.I32_wrap_i64(int64(uint64(dr)>>52)) & 2047
	if 106 < uint32(br) {
		bU = do
		goto t
	}
	if uint32(br) <= 75 {
		goto dj
	}
	bU = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(dr)&(int32(-1)<<(uint(107-br)%32))) | dr&-4294967296)
t:
	if base.F64_eq(bU, float64(0)) != 0 {
		goto M
	}
	w = cH << 23 >> 31 & 106
	G = bU
d:
	jD = p + 8
	oF = base.I32_div_s(jD, int32(9))
	jE = 0
	if 18 <= jD {
		goto dk
	}
	cJ = jE
dl:
	m.StepsLeft = a - 1
	al = Fn9841(m, int32(int64(int32(4)<<(uint(cJ)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		g = l1
		j = n
		k = d
		l = f
		h = G
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(al+20))) = bn
	*(*int32)(unsafe.Add(b, uint32(al+8))) = int32(1) << (uint(cJ) % 32)
	*(*int32)(unsafe.Add(b, uint32(al+4))) = cJ
	*(*int64)(unsafe.Add(b, uint32(al+12))) = 4294967296
	if ag != 0 {
		goto dm
	}
	cK = p
dn:
	if 10 <= cK {
		goto do
	}
	j3 = bm + 10
	eN = al
	eO = 9
dp:
	if eO < p {
		goto dq
	}
	aa = eN
dr:
	kn = 4
	ko = aa + kn
	kp = *(*int32)(unsafe.Add(b, uint32(ko)))
	m.StepsLeft = a - 1
	kq = Fn9841(m, int32(int64(kn<<(uint(kp)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if kq != 0 {
		goto ds
	}
	nA = G
dt:
	m.StepsLeft = a - 1
	Fn9842(m, aa)
	b = m.M
	a = m.StepsLeft
	g = l1
	j = n
	k = d
	l = f
	h = nA
	goto a
c1:
	pj = *(*float64)(unsafe.Add(b, uint32(eD<<3)+uint32(_consts[164])))
	nl = base.F64_add(base.F64_mul(pj, nk), base.F64_convert_i32_u(cB))
	if 15 < uint32(p) {
		aA = nl
		goto s
	}
	az = nl
	goto c2
c3:
	if uint32(v) <= 22 {
		goto du
	}
	if 37-p < v {
		aA = az
		goto s
	}
	jq = 15 - p
	jr = 3
	pl = *(*float64)(unsafe.Add(b, uint32(jq<<(uint(jr)%32))+uint32(_consts[165])))
	pm = *(*float64)(unsafe.Add(b, uint32((v-jq)<<(uint(jr)%32))+uint32(_consts[165])))
	g = l1
	j = n
	k = d
	l = f
	h = base.F64_mul(base.F64_mul(az, pl), pm)
	goto a
du:
	pk = *(*float64)(unsafe.Add(b, uint32(v<<3)+uint32(_consts[165])))
	g = l1
	j = n
	k = d
	l = f
	h = base.F64_mul(az, pk)
	goto a
N:
	*(*int32)(unsafe.Add(b, _consts[103])) = 68
	g = l1
	j = n
	k = d
	l = f
	h = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
dv:
	w = jA
	G = base.F64_reinterpret_i64(nD + 238690780250636288)
	goto d
de:
	js = ak & 15
	if js != 0 {
		goto dw
	}
	dm = aA
dx:
	jt = ak & 2147483632
	if jt == 0 {
		goto dy
	}
	if 309 <= uint32(jt) {
		goto N
	}
	ju = 0
	if 32 <= uint32(ak) {
		goto dz
	}
	jy = ju
	nm = dm
dA:
	pq = *(*float64)(unsafe.Add(b, uint32(jy<<3)+uint32(_consts[166])))
	nD = base.I64_reinterpret_f64(base.F64_mul(pq, base.F64_reinterpret_i64(base.I64_reinterpret_f64(nm)-238690780250636288)))
	jz = base.I32_wrap_i64(int64(uint64(nD)>>32)) & 2146435072
	if 2090860544 < uint32(jz) {
		goto N
	}
	jA = 0
	if uint32(jz) <= 2089811968 {
		goto dv
	}
	w = jA
	G = float64(1.7976931348623157e+308)
	goto d
dw:
	po = *(*float64)(unsafe.Add(b, uint32(js<<3)+uint32(_consts[165])))
	dm = base.F64_mul(aA, po)
	goto dx
dy:
	w = 0
	G = dm
	goto d
dz:
	cG = int32(uint32(ak) >> 4)
	eE = 18087248
	jv = ju
	gw = dm
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cG&1 != 0 {
		goto dC
	}
	gx = gw
dD:
	jw = 1
	jx = jv + jw
	if 3 < uint32(cG) {
		cG = int32(uint32(cG) >> (uint(jw) % 32))
		eE = eE + 8
		jv = jx
		gw = gx
		goto dB
	}
	jy = jx
	nm = gx
	goto dA
dC:
	pp = *(*float64)(unsafe.Add(b, uint32(eE)))
	gx = base.F64_mul(gw, pp)
	goto dD
df:
	pr = *(*float64)(unsafe.Add(b, uint32(jB<<3)+uint32(_consts[165])))
	dn = base.F64_div(aA, pr)
	goto dg
M:
	*(*int32)(unsafe.Add(b, _consts[103])) = 68
	g = l1
	j = n
	k = d
	l = f
	h = float64(0)
	goto a
dh:
	eG = cI
	eH = 18087296
	gy = dn
dE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if eG&1 != 0 {
		goto dF
	}
	gz = gy
dG:
	jC = int32(uint32(eG) >> 1)
	if jC != 0 {
		eG = jC
		eH = eH + 8
		gy = gz
		goto dE
	}
	do = gz
	goto di
dF:
	ps = *(*float64)(unsafe.Add(b, uint32(eH)))
	gz = base.F64_mul(gy, ps)
	goto dG
dj:
	if !(uint32(br) < 55) {
		nE = 32
		bU = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(dr)>>(uint(nE)%64)))&(int32(-1)<<(uint(75-br)%32))) << (uint(nE) % 64))
		goto t
	}
	w = 106
	G = float64(4.008336720017946e-292)
	goto d
dk:
	jF = jE
	jG = 1
dH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jH = 1
	jI = jF + jH
	jJ = jG << (uint(jH) % 32)
	if jJ < oF {
		jF = jI
		jG = jJ
		goto dH
	}
	cJ = jI
	goto dl
dm:
	cK = ag
	goto dn
do:
	eI = bm + 10
	jK = cK - 9
	E = al
dI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eJ = 1
	oG = int32(*(*int8)(unsafe.Add(b, uint32(eI-eJ))))
	aN = *(*int32)(unsafe.Add(b, uint32(E+16)))
	if aN <= eJ {
		goto dJ
	}
	eK = aN
dK:
	jL = eK & 3
	jM = E + 20
	bW = base.I64_extend_i32_s(int32(10))
	nF = base.I64_extend_i32_s(oG - 48)
	if 4 <= aN {
		goto dL
	}
	jU = jM
	nL = nF
dM:
	cL = jU
	jV = jL
	nM = nL
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	px = int64(*(*uint32)(unsafe.Add(b, uint32(cL))))
	nN = px*bW + nM
	*(*uint32)(unsafe.Add(b, uint32(cL))) = uint32(nN)
	nO = int64(uint64(nN) >> 32)
	jW = jV - 1
	if jW != 0 {
		cL = cL + 4
		jV = jW
		nM = nO
		goto dN
	}
	gM = nO
dO:
	if gM == 0 {
		goto dP
	}
	oH = *(*int32)(unsafe.Add(b, uint32(E+8)))
	if aN < oH {
		goto dQ
	}
	jX = 4
	oI = *(*int32)(unsafe.Add(b, uint32(E+jX)))
	eL = oI + 1
	m.StepsLeft = a - 1
	bs = Fn9841(m, int32(int64(jX<<(uint(eL)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if bs == 0 {
		goto dR
	}
	jY = 8
	*(*int32)(unsafe.Add(b, uint32(bs+jY))) = int32(1) << (uint(eL) % 32)
	*(*int32)(unsafe.Add(b, uint32(bs+4))) = eL
	jZ = bs + 12
	*(*int64)(unsafe.Add(b, uint32(jZ))) = 0
	oJ = *(*int32)(unsafe.Add(b, uint32(E+16)))
	eM = oJ<<2 + jY
	if eM == 0 {
		goto O
	}
	if eM == 0 {
		goto O
	}
	base.MemoryCopy(m, jZ, E+12, eM)
O:
	m.StepsLeft = a - 1
	Fn9842(m, E)
	b = m.M
	a = m.StepsLeft
	cM = bs
dS:
	*(*uint32)(unsafe.Add(b, uint32(cM+aN<<2+20))) = uint32(gM)
	*(*int32)(unsafe.Add(b, uint32(cM+16))) = aN + 1
	bt = cM
P:
	if bt == 0 {
		g = l1
		j = n
		k = d
		l = f
		h = G
		goto a
	}
	j0 = 1
	j1 = eI + j0
	j2 = jK - j0
	if j2 != 0 {
		eI = j1
		jK = j2
		E = bt
		goto dI
	}
	j3 = j1
	eN = bt
	eO = cK
	goto dp
dJ:
	eK = eJ
	goto dK
dL:
	jN = eK & 2147483644
	am = jM
	nG = nF
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pt = int64(*(*uint32)(unsafe.Add(b, uint32(am))))
	nH = pt*bW + nG
	*(*uint32)(unsafe.Add(b, uint32(am))) = uint32(nH)
	jO = 4
	jP = am + jO
	pu = int64(*(*uint32)(unsafe.Add(b, uint32(jP))))
	ds = 32
	nI = pu*bW + int64(uint64(nH)>>(uint(ds)%64))
	*(*uint32)(unsafe.Add(b, uint32(jP))) = uint32(nI)
	jQ = am + 8
	pv = int64(*(*uint32)(unsafe.Add(b, uint32(jQ))))
	nJ = pv*bW + int64(uint64(nI)>>(uint(ds)%64))
	*(*uint32)(unsafe.Add(b, uint32(jQ))) = uint32(nJ)
	jR = am + 12
	pw = int64(*(*uint32)(unsafe.Add(b, uint32(jR))))
	nK = pw*bW + int64(uint64(nJ)>>(uint(ds)%64))
	*(*uint32)(unsafe.Add(b, uint32(jR))) = uint32(nK)
	gL = int64(uint64(nK) >> (uint(ds) % 64))
	jS = am + 16
	jT = jN - jO
	if jT != 0 {
		jN = jT
		am = jS
		nG = gL
		goto dT
	}
	if jL == 0 {
		gM = gL
		goto dO
	}
	jU = jS
	nL = gL
	goto dM
dP:
	bt = E
	goto P
dQ:
	cM = E
	goto dS
dR:
	m.StepsLeft = a - 1
	Fn9842(m, E)
	b = m.M
	a = m.StepsLeft
	bt = 0
	goto P
dq:
	eP = j3
	j4 = p - eO
	F = eN
dU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oK = int32(*(*int8)(unsafe.Add(b, uint32(eP))))
	j5 = 1
	aO = *(*int32)(unsafe.Add(b, uint32(F+16)))
	if aO <= j5 {
		goto dV
	}
	eQ = aO
dW:
	j6 = eQ & 3
	j7 = F + 20
	bX = base.I64_extend_i32_s(int32(10))
	nP = base.I64_extend_i32_s(oK - 48)
	if 4 <= aO {
		goto dX
	}
	kf = j7
	nV = nP
dY:
	cN = kf
	kg = j6
	nW = nV
dZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pC = int64(*(*uint32)(unsafe.Add(b, uint32(cN))))
	nX = pC*bX + nW
	*(*uint32)(unsafe.Add(b, uint32(cN))) = uint32(nX)
	nY = int64(uint64(nX) >> 32)
	kh = kg - 1
	if kh != 0 {
		cN = cN + 4
		kg = kh
		nW = nY
		goto dZ
	}
	gO = nY
d0:
	if gO == 0 {
		goto d1
	}
	oL = *(*int32)(unsafe.Add(b, uint32(F+8)))
	if aO < oL {
		goto d2
	}
	ki = 4
	oM = *(*int32)(unsafe.Add(b, uint32(F+ki)))
	eR = oM + 1
	m.StepsLeft = a - 1
	bu = Fn9841(m, int32(int64(ki<<(uint(eR)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if bu == 0 {
		goto d3
	}
	kj = 8
	*(*int32)(unsafe.Add(b, uint32(bu+kj))) = int32(1) << (uint(eR) % 32)
	*(*int32)(unsafe.Add(b, uint32(bu+4))) = eR
	kk = bu + 12
	*(*int64)(unsafe.Add(b, uint32(kk))) = 0
	oN = *(*int32)(unsafe.Add(b, uint32(F+16)))
	eS = oN<<2 + kj
	if eS == 0 {
		goto Q
	}
	if eS == 0 {
		goto Q
	}
	base.MemoryCopy(m, kk, F+12, eS)
Q:
	m.StepsLeft = a - 1
	Fn9842(m, F)
	b = m.M
	a = m.StepsLeft
	cO = bu
d4:
	*(*uint32)(unsafe.Add(b, uint32(cO+aO<<2+20))) = uint32(gO)
	*(*int32)(unsafe.Add(b, uint32(cO+16))) = aO + 1
	bv = cO
R:
	if bv == 0 {
		g = l1
		j = n
		k = d
		l = f
		h = G
		goto a
	}
	kl = 1
	km = j4 - kl
	if km != 0 {
		eP = eP + kl
		j4 = km
		F = bv
		goto dU
	}
	aa = bv
	goto dr
dV:
	eQ = j5
	goto dW
dX:
	j8 = eQ & 2147483644
	an = j7
	nQ = nP
d5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	py = int64(*(*uint32)(unsafe.Add(b, uint32(an))))
	nR = py*bX + nQ
	*(*uint32)(unsafe.Add(b, uint32(an))) = uint32(nR)
	j9 = 4
	ka = an + j9
	pz = int64(*(*uint32)(unsafe.Add(b, uint32(ka))))
	dt = 32
	nS = pz*bX + int64(uint64(nR)>>(uint(dt)%64))
	*(*uint32)(unsafe.Add(b, uint32(ka))) = uint32(nS)
	kb = an + 8
	pA = int64(*(*uint32)(unsafe.Add(b, uint32(kb))))
	nT = pA*bX + int64(uint64(nS)>>(uint(dt)%64))
	*(*uint32)(unsafe.Add(b, uint32(kb))) = uint32(nT)
	kc = an + 12
	pB = int64(*(*uint32)(unsafe.Add(b, uint32(kc))))
	nU = pB*bX + int64(uint64(nT)>>(uint(dt)%64))
	*(*uint32)(unsafe.Add(b, uint32(kc))) = uint32(nU)
	gN = int64(uint64(nU) >> (uint(dt) % 64))
	kd = an + 16
	ke = j8 - j9
	if ke != 0 {
		j8 = ke
		an = kd
		nQ = gN
		goto d5
	}
	if j6 == 0 {
		gO = gN
		goto d0
	}
	kf = kd
	nV = gN
	goto dY
d1:
	bv = F
	goto R
d2:
	cO = F
	goto d4
d3:
	m.StepsLeft = a - 1
	Fn9842(m, F)
	b = m.M
	a = m.StepsLeft
	bv = 0
	goto R
S:
	m.StepsLeft = a - 1
	Fn9842(m, m9)
	b = m.M
	a = m.StepsLeft
	if gk == 0 {
		g = gj
		j = gl
		k = gm
		l = gn
		h = gJ
		goto a
	}
	m.StepsLeft = a - 1
	Fn9842(m, gk)
	b = m.M
	a = m.StepsLeft
	g = gj
	j = gl
	k = gm
	l = gn
	h = gJ
	goto a
T:
	m.StepsLeft = a - 1
	Fn9842(m, m6)
	b = m.M
	a = m.StepsLeft
	gj = m2
	gk = m3
	gl = m4
	m9 = m5
	gm = m7
	gn = m8
	gJ = nB
	goto S
m:
	m.StepsLeft = a - 1
	Fn9842(m, dl)
	b = m.M
	a = m.StepsLeft
	if bQ == 0 {
		gj = l1
		gk = bP
		gl = n
		m9 = aa
		gm = d
		gn = f
		gJ = bV
		goto S
	}
	m2 = l1
	m3 = bP
	m4 = n
	m5 = aa
	m6 = bQ
	m7 = d
	m8 = f
	nB = bV
	goto T
c:
	m.StepsLeft = a - 1
	Fn9842(m, U)
	b = m.M
	a = m.StepsLeft
	bP = R
	dl = S
	bQ = T
	bV = X
	goto m
u:
	m1 = 0
	R = m1
	S = gh
	T = m1
	U = gi
	X = e
	goto c
n:
	*(*int32)(unsafe.Add(b, _consts[103])) = 68
	R = dk
	S = B
	T = u
	U = x
	X = dq
	goto c
ds:
	bw = 0
	oO = base.B2i32(bw <= v)
	if bw <= v {
		goto d6
	}
	bx = bw - v
d7:
	if bw <= v {
		goto d8
	}
	by = 0
d9:
	eT = kp
	y = kq
	e = G
ea:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kr = y + 12
	*(*int64)(unsafe.Add(b, uint32(kr))) = 0
	ks = 8
	*(*int32)(unsafe.Add(b, uint32(y+ks))) = int32(1) << (uint(eT) % 32)
	*(*int32)(unsafe.Add(b, uint32(y+4))) = eT
	oP = *(*int32)(unsafe.Add(b, uint32(aa+16)))
	eU = oP<<2 + ks
	if eU == 0 {
		goto U
	}
	if eU == 0 {
		goto U
	}
	base.MemoryCopy(m, kr, aa+12, eU)
U:
	m.StepsLeft = a - 1
	aP = Fn8408(m, e, d+4, d)
	b = m.M
	a = m.StepsLeft
	if aP == 0 {
		goto eb
	}
	m.StepsLeft = a - 1
	ao = Fn9841(m, 28)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		gh = y
		gi = aP
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(ao+20))) = 1
	*(*int64)(unsafe.Add(b, uint32(ao+4))) = 8589934593
	*(*int64)(unsafe.Add(b, uint32(ao+12))) = 4294967296
	ku = *(*int32)(unsafe.Add(b, uint32(d)))
	aQ = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 0 < bx {
		goto ec
	}
	t = ao
	z = aP
ed:
	kP = aQ - w
	if ku+kP-1 < -1022 {
		goto ee
	}
	e3 = 54 - ku
ef:
	cR = 0
	oS = base.B2i32(cR <= aQ)
	if cR <= aQ {
		goto eg
	}
	kQ = cR
eh:
	cS = kQ + bx
	e4 = e3 + cS
	if cR <= aQ {
		goto ei
	}
	kR = aQ
ej:
	e5 = w + by - kR + e3
	if e4 < e5 {
		goto ek
	}
	e6 = e5
el:
	if e6 < cS {
		goto em
	}
	e7 = cS
en:
	kS = 0
	if kS < e7 {
		goto eo
	}
	cT = kS
ep:
	e8 = e4 - cT
	if e8 <= 0 {
		x = z
		goto V
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(z+16)))
	cU = z + 20
	oT = *(*int32)(unsafe.Add(b, uint32(cU)))
	if oT != 0 {
		goto W
	}
	if 2 <= e9 {
		goto W
	}
	cX = z
X:
	if cX != 0 {
		x = cX
		goto V
	}
	bP = 0
	dl = y
	bQ = t
	bV = e
	goto m
d6:
	bx = bw
	goto d7
d8:
	by = v
	goto d9
eq:
	nA = aC
	goto dt
eb:
	kt = 0
	bP = kt
	dl = y
	bQ = kt
	bV = e
	goto m
o:
	du = base.I64_reinterpret_f64(e)
	n6 = int64(uint64(du) >> 32)
	dj = base.I32_wrap_i64(n6) & 2146435072
	if dj == 2145386496 {
		goto er
	}
	if w == 0 {
		gF = V
		gG = aB
		goto Y
	}
	if 111149056 < uint32(dj) {
		gF = V
		gG = aB
		goto Y
	}
	if base.F64_le(V, float64(2.147483647e+09)) != 0 {
		goto es
	}
	ny = V
	nz = aB
et:
	oa = base.I64_reinterpret_f64(nz)
	ob = 32
	gF = ny
	gG = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(oa)>>(uint(ob)%64)))-dj+112197632)<<(uint(ob)%64) | oa&4294967295)
Y:
	gH = gF
	W = base.F64_add(e, base.F64_mul(gG, base.F64_reinterpret_i64(du&9218868437227405312-234187180623265792)))
eu:
	if w != 0 {
		aC = W
		goto f
	}
	oc = base.I64_reinterpret_f64(W)
	mY = base.I32_wrap_i64(int64(uint64(oc) >> 32))
	if dj != mY&2146435072 {
		aC = W
		goto f
	}
	gI = base.F64_sub(gH, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(gH)))
	if aU != 0 {
		goto Z
	}
	if oc&4294967295 != 0 {
		goto Z
	}
	if mY&1048575 == 0 {
		goto ev
	}
Z:
	if base.F64_lt(gI, float64(0.4999999)) != 0 {
		R = c
		S = B
		T = u
		U = x
		X = W
		goto c
	}
	if base.F64_gt(gI, float64(0.5000001)) != 0 {
		R = c
		S = B
		T = u
		U = x
		X = W
		goto c
	}
	aC = W
f:
	m.StepsLeft = a - 1
	Fn9842(m, x)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9842(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9842(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9842(m, c)
	b = m.M
	a = m.StepsLeft
	mZ = *(*int32)(unsafe.Add(b, uint32(ko)))
	m.StepsLeft = a - 1
	m0 = Fn9841(m, int32(int64(int32(4)<<(uint(mZ)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if m0 != 0 {
		eT = mZ
		y = m0
		e = aC
		goto ea
	}
	goto eq
ew:
	gD = base.F64_mul(dp, float64(0.5))
	if aU != 0 {
		goto ex
	}
	nv = base.F64_neg(gD)
ey:
	V = gD
	aB = nv
	goto o
ez:
	nu = float64(0.5)
	if base.F64_lt(dp, float64(1)) != 0 {
		goto eA
	}
	gC = base.F64_mul(dp, nu)
eB:
	V = gC
	aB = base.F64_neg(gC)
	goto o
aa:
	dk = mU
	dq = float64(0)
	goto n
ab:
	mE = 0
	mF = 16
	dd = c + 20
	o0 = *(*int32)(unsafe.Add(b, uint32(c+mF)))
	fW = dd + o0<<2
	de = fW - 4
	P = *(*int32)(unsafe.Add(b, uint32(de)))
	o1 = base.B2i32(uint32(P) < 65536)
	if uint32(P) < 65536 {
		goto eC
	}
	fX = mE
eD:
	if uint32(P) < 65536 {
		goto eE
	}
	aV = P
eF:
	o2 = base.B2i32(uint32(aV) < 16777216)
	if uint32(aV) < 16777216 {
		goto eG
	}
	fY = fX
eH:
	if uint32(aV) < 16777216 {
		goto eI
	}
	aW = aV
eJ:
	o3 = base.B2i32(uint32(aW) < 268435456)
	if uint32(aW) < 268435456 {
		goto eK
	}
	fZ = fY
eL:
	if uint32(aW) < 268435456 {
		goto eM
	}
	aX = aW
eN:
	o4 = base.B2i32(uint32(aX) < 1073741824)
	if uint32(aX) < 1073741824 {
		goto eO
	}
	f0 = fZ
eP:
	if uint32(aX) < 1073741824 {
		goto eQ
	}
	f1 = aX
eR:
	if uint32(f1) < 1073741824 {
		goto eS
	}
	mG = f0 + 1
eT:
	if f1 < 0 {
		goto eU
	}
	au = mG
eV:
	*(*int32)(unsafe.Add(b, uint32(d+12))) = 32 - au
	if uint32(au) <= 10 {
		goto eW
	}
	if uint32(dd) < uint32(de) {
		goto eX
	}
	df = mE
	f2 = de
eY:
	f3 = au - 11
	if f3 == 0 {
		goto eZ
	}
	mK = 43 - au
	if uint32(dd) < uint32(f2) {
		goto e0
	}
	mL = 0
e1:
	f4 = int32(int64(df<<(uint(f3)%32)) | int64(int32(uint32(mL)>>(uint(mK)%32))))
	f5 = int32(int64(P<<(uint(f3)%32)) | int64(int32(uint32(df)>>(uint(mK)%32))))
ac:
	nq = base.F64_reinterpret_i64(base.I64_extend_i32_u(f4) | base.I64_extend_i32_u(f5|1072693248)<<32)
	mM = 0
	mN = 16
	dg = u + 20
	o8 = *(*int32)(unsafe.Add(b, uint32(u+mN)))
	f6 = dg + o8<<2
	dh = f6 - 4
	Q = *(*int32)(unsafe.Add(b, uint32(dh)))
	o9 = base.B2i32(uint32(Q) < 65536)
	if uint32(Q) < 65536 {
		goto e2
	}
	f7 = mM
e3:
	if uint32(Q) < 65536 {
		goto e4
	}
	aY = Q
e5:
	pa = base.B2i32(uint32(aY) < 16777216)
	if uint32(aY) < 16777216 {
		goto e6
	}
	f8 = f7
e7:
	if uint32(aY) < 16777216 {
		goto e8
	}
	aZ = aY
e9:
	pb = base.B2i32(uint32(aZ) < 268435456)
	if uint32(aZ) < 268435456 {
		goto fa
	}
	f9 = f8
fb:
	if uint32(aZ) < 268435456 {
		goto fc
	}
	a0 = aZ
fd:
	pc = base.B2i32(uint32(a0) < 1073741824)
	if uint32(a0) < 1073741824 {
		goto fe
	}
	ga = f9
ff:
	if uint32(a0) < 1073741824 {
		goto fg
	}
	gb = a0
fh:
	if uint32(gb) < 1073741824 {
		goto fi
	}
	mO = ga + 1
fj:
	if gb < 0 {
		goto fk
	}
	av = mO
fl:
	*(*int32)(unsafe.Add(b, uint32(d+8))) = 32 - av
	if uint32(av) <= 10 {
		goto fm
	}
	if uint32(dg) < uint32(dh) {
		goto fn
	}
	di = mM
	gc = dh
fo:
	gd = av - 11
	if gd == 0 {
		goto fp
	}
	mS = 43 - av
	if uint32(dg) < uint32(gc) {
		goto fq
	}
	mT = 0
fr:
	ge = int32(int64(di<<(uint(gd)%32)) | int64(int32(uint32(mT)>>(uint(mS)%32))))
	gf = int32(int64(Q<<(uint(gd)%32)) | int64(int32(uint32(di)>>(uint(mS)%32))))
ad:
	nr = base.F64_reinterpret_i64(base.I64_extend_i32_u(ge) | base.I64_extend_i32_u(gf|1072693248)<<32)
	pg = *(*int32)(unsafe.Add(b, uint32(d)+12))
	ph = *(*int32)(unsafe.Add(b, uint32(d)+8))
	pi = *(*int32)(unsafe.Add(b, uint32(fN)))
	gg = pg - ph + (bN-pi)<<5
	if 0 < gg {
		goto fs
	}
	n3 = base.I64_reinterpret_f64(nr)
	n4 = 32
	ns = nq
	nt = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(n3)>>(uint(n4)%64)))-gg<<20)<<(uint(n4)%64) | n3&4294967295)
ft:
	dp = base.F64_div(ns, nt)
	if base.F64_le(dp, float64(2)) == 0 {
		goto ew
	}
	gB = float64(1)
	if aU != 0 {
		V = gB
		aB = gB
		goto o
	}
	n5 = base.I64_reinterpret_f64(e)
	if n5&4503599627370495 == 0 {
		goto ez
	}
	if n5 != 1 {
		V = gB
		aB = float64(-1)
		goto o
	}
	mU = c
	goto aa
ae:
	gA = base.F64_mul(np, float64(1.232595164407831e-32))
	if base.I64_reinterpret_f64(gA) == 0 {
		dk = fV
		dq = gA
		goto n
	}
	R = fV
	S = B
	T = u
	U = x
	X = gA
	goto c
b:
	if w != 0 {
		fV = r
		np = s
		goto ae
	}
	R = r
	S = B
	T = u
	U = x
	X = s
	goto c
v:
	n0 = base.I64_reinterpret_f64(e)
	if w == 0 {
		goto af
	}
	mD = base.I32_wrap_i64(int64(uint64(n0)>>32)) & 2146435072
	if 112197632 < uint32(mD) {
		goto af
	}
	if uint32(mD) <= 57671680 {
		mU = bO
		goto aa
	}
	fV = bO
	np = e
	goto ae
ag:
	if aU != 0 {
		goto fu
	}
	nZ = base.I64_reinterpret_f64(e)
	if nZ&4294967295 != 0 {
		goto fv
	}
	mj = base.I32_wrap_i64(int64(uint64(nZ) >> 32))
	if mj&1048575 != 0 {
		goto fw
	}
	if uint32(mj&2146435072) < 112197633 {
		goto fx
	}
	if 1 < bN {
		goto ah
	}
	oY = *(*int32)(unsafe.Add(b, uint32(c+20)))
	if oY != 0 {
		goto ah
	}
	r = c
	s = e
	goto b
fy:
	if 0 <= bN-mb {
		goto ab
	}
	goto ag
fz:
	bP = 0
	dl = y
	bQ = aS
	bV = e
	goto m
ec:
	kv = 0
	kw = bx & 3
	if kw != 0 {
		goto fA
	}
	aR = ao
fB:
	ky = int32(uint32(bx) >> 2)
	if ky == 0 {
		goto fC
	}
	kz = *(*int32)(unsafe.Add(b, _consts[167]))
	if kz != 0 {
		goto fD
	}
	kA = *(*int32)(unsafe.Add(b, _consts[167]))
	if kA != 0 {
		goto fE
	}
	m.StepsLeft = a - 1
	ap = Fn9841(m, 28)
	b = m.M
	a = m.StepsLeft
	if ap != 0 {
		goto fF
	}
	if aR != 0 {
		kM = aR
		goto ai
	}
w:
	kN = 0
fG:
	aS = kN
aj:
	if aS == 0 {
		gh = y
		gi = aP
		goto u
	}
	m.StepsLeft = a - 1
	kO = Fn8410(m, aS, aP)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9842(m, aP)
	b = m.M
	a = m.StepsLeft
	if kO == 0 {
		goto fz
	}
	t = aS
	z = kO
	goto ed
fA:
	eV = 0
	oQ = *(*int32)(unsafe.Add(b, uint32(kw<<2)+uint32(_consts[168])))
	m.StepsLeft = a - 1
	kx = Fn8407(m, ao, oQ, eV)
	b = m.M
	a = m.StepsLeft
	if kx == eV {
		kN = eV
		goto fG
	}
	aR = kx
	goto fB
fC:
	aS = aR
	goto aj
ai:
	m.StepsLeft = a - 1
	Fn9842(m, kM)
	b = m.M
	a = m.StepsLeft
	goto w
ak:
	eY = aR
	bA = aR
	bB = kC
	bC = kE
	e1 = kD
	e2 = ky
	kF = eY
	eZ = bA
	cP = bB
	e0 = bC
	kG = e1
	kH = e2
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e0 == 0 {
		goto fH
	}
	aq = eZ
	I = cP
	bD = kH
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bD&1 == 0 {
		goto fI
	}
	m.StepsLeft = a - 1
	kI = Fn8410(m, aq, I)
	b = m.M
	a = m.StepsLeft
	if aq != 0 {
		goto fJ
	}
fK:
	if kI == 0 {
		goto w
	}
	N = kI
fL:
	bE = int32(uint32(bD) >> 1)
	if bE == 0 {
		goto fM
	}
	kJ = *(*int32)(unsafe.Add(b, uint32(I)))
	if kJ != 0 {
		aq = N
		I = kJ
		bD = bE
		goto x
	}
	kK = *(*int32)(unsafe.Add(b, uint32(I)))
	if kK != 0 {
		aq = N
		I = kK
		bD = bE
		goto x
	}
	m.StepsLeft = a - 1
	bF = Fn8410(m, I, I)
	b = m.M
	a = m.StepsLeft
	if bF != 0 {
		goto fN
	}
	if N == 0 {
		goto w
	}
	kM = N
	goto ai
y:
	kC = eW
	kD = eX
	kE = 1
	goto ak
fD:
	eW = kz
	eX = kv
	goto y
fE:
	eW = kA
	eX = kv
	goto y
fF:
	*(*int64)(unsafe.Add(b, uint32(ap))) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(ap+8))) = 2
	*(*int64)(unsafe.Add(b, uint32(ap+16))) = 2684354560001
	oR = 18725696
	bz = *(*int32)(unsafe.Add(b, _consts[167]))
	if bz != 0 {
		goto fO
	}
	kB = ap
fP:
	*(*int32)(unsafe.Add(b, _consts[167])) = kB
	if bz == 0 {
		eW = ap
		eX = bz
		goto y
	}
	kC = ap
	kD = bz
	kE = 0
	goto ak
fO:
	kB = bz
	goto fP
fH:
	m.StepsLeft = a - 1
	Fn9842(m, cP)
	b = m.M
	a = m.StepsLeft
	bA = kF
	bB = kG
	bC = 1
	eZ = bA
	cP = bB
	e0 = bC
	goto al
fQ:
	eY = N
	bA = N
	bB = bF
	bC = 0
	e1 = cQ
	e2 = bE
	kF = eY
	eZ = bA
	cP = bB
	e0 = bC
	kG = e1
	kH = e2
	goto al
fI:
	N = aq
	goto fL
fJ:
	m.StepsLeft = a - 1
	Fn9842(m, aq)
	b = m.M
	a = m.StepsLeft
	goto fK
fM:
	aS = N
	goto aj
fN:
	*(*int32)(unsafe.Add(b, uint32(bF))) = 0
	cQ = *(*int32)(unsafe.Add(b, uint32(I)))
	if cQ != 0 {
		goto fR
	}
	kL = bF
fS:
	*(*int32)(unsafe.Add(b, uint32(I))) = kL
	if cQ != 0 {
		goto fQ
	}
	aq = N
	I = bF
	bD = bE
	goto x
fR:
	kL = cQ
	goto fS
V:
	if 0 < by {
		goto fT
	}
	A = y
fU:
	fr = e5 - cT
	if 0 < fr {
		goto fV
	}
	B = A
fW:
	fC = cS - cT
	if 0 < fC {
		goto fX
	}
	u = t
fY:
	m.StepsLeft = a - 1
	c = Fn8412(m, x, B)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto fZ
	}
	l9 = c + 12
	aU = *(*int32)(unsafe.Add(b, uint32(l9)))
	*(*int32)(unsafe.Add(b, uint32(l9))) = 0
	ma = 16
	bN = *(*int32)(unsafe.Add(b, uint32(c+ma)))
	fN = u + ma
	mb = *(*int32)(unsafe.Add(b, uint32(fN)))
	if bN != mb {
		goto fy
	}
	c9 = bN << 2
f0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mc = *(*int32)(unsafe.Add(b, uint32(c9+c+16)))
	md = *(*int32)(unsafe.Add(b, uint32(c9+fN)))
	if mc != md {
		goto f1
	}
	me = c9 - 4
	if uint32(c+20) < uint32(c+me+20) {
		c9 = me
		goto f0
	}
	ae = base.I64_reinterpret_f64(e)
	if aU != 0 {
		goto f2
	}
	if ae&4503599627370495 != 0 {
		goto f3
	}
	bO = c
	goto v
ee:
	e3 = kP + 1075
	goto ef
eg:
	kQ = aQ
	goto eh
ei:
	kR = 0
	goto ej
ek:
	e6 = e4
	goto el
em:
	e7 = e6
	goto en
eo:
	cT = e7
	goto ep
W:
	kT = *(*int32)(unsafe.Add(b, uint32(z+4)))
	fa = int32(uint32(e8) >> 5)
	cV = e9 + fa
	fb = cV + 1
	kU = *(*int32)(unsafe.Add(b, uint32(z+8)))
	if kU < fb {
		goto f4
	}
	cW = kT
f5:
	m.StepsLeft = a - 1
	ab = Fn9841(m, int32(int64(int32(4)<<(uint(cW)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto f6
	}
	*(*int32)(unsafe.Add(b, uint32(ab+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(ab+8))) = int32(1) << (uint(cW) % 32)
	*(*int32)(unsafe.Add(b, uint32(ab+4))) = cW
	k0 = ab + 20
	if fa != 0 {
		goto f7
	}
	fd = k0
f8:
	k1 = e9 << 2
	fe = e8 & 31
	if fe == 0 {
		goto f9
	}
	k6 = 0
	ff = fd
	fg = cU
ga:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k7 = *(*int32)(unsafe.Add(b, uint32(fg)))
	*(*int32)(unsafe.Add(b, uint32(ff))) = int32(int64(k7<<(uint(fe)%32)) | int64(k6))
	k8 = 4
	k9 = ff + k8
	fh = int32(uint32(k7) >> (uint(32-fe) % 32))
	la = fg + k8
	if uint32(la) < uint32(k1+cU) {
		k6 = fh
		ff = k9
		fg = la
		goto ga
	}
	*(*int32)(unsafe.Add(b, uint32(k9))) = fh
	if fh != 0 {
		goto gb
	}
	lb = cV
gc:
	fi = lb
am:
	*(*int32)(unsafe.Add(b, uint32(ab+16))) = fi
	m.StepsLeft = a - 1
	Fn9842(m, z)
	b = m.M
	a = m.StepsLeft
	cX = ab
	goto X
f4:
	kV = kU
	kW = kT
gd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kX = 1
	kY = kW + kX
	kZ = kV << (uint(kX) % 32)
	if kZ < fb {
		kV = kZ
		kW = kY
		goto gd
	}
	cW = kY
	goto f5
f6:
	m.StepsLeft = a - 1
	Fn9842(m, z)
	b = m.M
	a = m.StepsLeft
	cX = 0
	goto X
f7:
	fc = fa << 2
	if fc != 0 {
		goto ge
	}
gf:
	fd = fc + ab + 20
	goto f8
ge:
	base.MemoryFill(m, k0, int32(0), fc)
	goto gf
f9:
	k2 = z + k1 + 20
	k3 = z + 24
	if uint32(k3) < uint32(k2) {
		goto gg
	}
	k4 = k3
gh:
	k5 = (k4-z-21)&-4 + 4
	if k5 == 0 {
		fi = cV
		goto am
	}
	base.MemoryCopy(m, fd, cU, k5)
	fi = cV
	goto am
gg:
	k4 = k2
	goto gh
gb:
	lb = fb
	goto gc
an:
	m.StepsLeft = a - 1
	Fn9842(m, x)
	b = m.M
	a = m.StepsLeft
	m2 = l1
	m3 = 0
	m4 = n
	m5 = aa
	m6 = t
	m7 = d
	m8 = f
	nB = e
	goto T
fT:
	lc = 0
	ld = by & 3
	if ld != 0 {
		goto gi
	}
	aT = y
gj:
	lf = int32(uint32(by) >> 2)
	if lf == 0 {
		goto gk
	}
	lg = *(*int32)(unsafe.Add(b, _consts[167]))
	if lg != 0 {
		goto gl
	}
	lh = *(*int32)(unsafe.Add(b, _consts[167]))
	if lh != 0 {
		goto gm
	}
	m.StepsLeft = a - 1
	ar = Fn9841(m, 28)
	b = m.M
	a = m.StepsLeft
	if ar != 0 {
		goto gn
	}
	if aT != 0 {
		lt = aT
		goto ao
	}
z:
	lu = 0
gp:
	c0 = lu
ap:
	if c0 == 0 {
		goto an
	}
	A = c0
	goto fU
gi:
	fj = 0
	oU = *(*int32)(unsafe.Add(b, uint32(ld<<2)+uint32(_consts[168])))
	m.StepsLeft = a - 1
	le = Fn8407(m, y, oU, fj)
	b = m.M
	a = m.StepsLeft
	if le == fj {
		lu = fj
		goto gp
	}
	aT = le
	goto gj
gk:
	c0 = aT
	goto ap
ao:
	m.StepsLeft = a - 1
	Fn9842(m, lt)
	b = m.M
	a = m.StepsLeft
	goto z
aq:
	fm = aT
	bH = aT
	bI = lj
	bJ = ll
	fp = lk
	fq = lf
	lm = fm
	fn = bH
	cY = bI
	fo = bJ
	ln = fp
	lo = fq
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if fo == 0 {
		goto gq
	}
	as = fn
	J = cY
	bK = lo
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bK&1 == 0 {
		goto gr
	}
	m.StepsLeft = a - 1
	lp = Fn8410(m, as, J)
	b = m.M
	a = m.StepsLeft
	if as != 0 {
		goto gs
	}
gt:
	if lp == 0 {
		goto z
	}
	O = lp
gu:
	bL = int32(uint32(bK) >> 1)
	if bL == 0 {
		goto gv
	}
	lq = *(*int32)(unsafe.Add(b, uint32(J)))
	if lq != 0 {
		as = O
		J = lq
		bK = bL
		goto A
	}
	lr = *(*int32)(unsafe.Add(b, uint32(J)))
	if lr != 0 {
		as = O
		J = lr
		bK = bL
		goto A
	}
	m.StepsLeft = a - 1
	bM = Fn8410(m, J, J)
	b = m.M
	a = m.StepsLeft
	if bM != 0 {
		goto gw
	}
	if O == 0 {
		goto z
	}
	lt = O
	goto ao
B:
	lj = fk
	lk = fl
	ll = 1
	goto aq
gl:
	fk = lg
	fl = lc
	goto B
gm:
	fk = lh
	fl = lc
	goto B
gn:
	*(*int64)(unsafe.Add(b, uint32(ar))) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(ar+8))) = 2
	*(*int64)(unsafe.Add(b, uint32(ar+16))) = 2684354560001
	oV = 18725696
	bG = *(*int32)(unsafe.Add(b, _consts[167]))
	if bG != 0 {
		goto gx
	}
	li = ar
gy:
	*(*int32)(unsafe.Add(b, _consts[167])) = li
	if bG == 0 {
		fk = ar
		fl = bG
		goto B
	}
	lj = ar
	lk = bG
	ll = 0
	goto aq
gx:
	li = bG
	goto gy
gq:
	m.StepsLeft = a - 1
	Fn9842(m, cY)
	b = m.M
	a = m.StepsLeft
	bH = lm
	bI = ln
	bJ = 1
	fn = bH
	cY = bI
	fo = bJ
	goto ar
gz:
	fm = O
	bH = O
	bI = bM
	bJ = 0
	fp = cZ
	fq = bL
	lm = fm
	fn = bH
	cY = bI
	fo = bJ
	ln = fp
	lo = fq
	goto ar
gr:
	O = as
	goto gu
gs:
	m.StepsLeft = a - 1
	Fn9842(m, as)
	b = m.M
	a = m.StepsLeft
	goto gt
gv:
	c0 = O
	goto ap
gw:
	*(*int32)(unsafe.Add(b, uint32(bM))) = 0
	cZ = *(*int32)(unsafe.Add(b, uint32(J)))
	if cZ != 0 {
		goto gA
	}
	ls = bM
gB:
	*(*int32)(unsafe.Add(b, uint32(J))) = ls
	if cZ != 0 {
		goto gz
	}
	as = O
	J = bM
	bK = bL
	goto A
gA:
	ls = cZ
	goto gB
fV:
	fs = *(*int32)(unsafe.Add(b, uint32(A+16)))
	c1 = A + 20
	oW = *(*int32)(unsafe.Add(b, uint32(c1)))
	if oW != 0 {
		goto as
	}
	if 2 <= fs {
		goto as
	}
	c4 = A
at:
	if c4 == 0 {
		goto an
	}
	B = c4
	goto fW
as:
	lv = *(*int32)(unsafe.Add(b, uint32(A+4)))
	ft = int32(uint32(fr) >> 5)
	c2 = fs + ft
	fu = c2 + 1
	lw = *(*int32)(unsafe.Add(b, uint32(A+8)))
	if lw < fu {
		goto gC
	}
	c3 = lv
gD:
	m.StepsLeft = a - 1
	ac = Fn9841(m, int32(int64(int32(4)<<(uint(c3)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(b, uint32(ac+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(ac+8))) = int32(1) << (uint(c3) % 32)
	*(*int32)(unsafe.Add(b, uint32(ac+4))) = c3
	lC = ac + 20
	if ft != 0 {
		goto gF
	}
	fw = lC
gG:
	lD = fs << 2
	fx = fr & 31
	if fx == 0 {
		goto gH
	}
	lI = 0
	fy = fw
	fz = c1
gI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lJ = *(*int32)(unsafe.Add(b, uint32(fz)))
	*(*int32)(unsafe.Add(b, uint32(fy))) = int32(int64(lJ<<(uint(fx)%32)) | int64(lI))
	lK = 4
	lL = fy + lK
	fA = int32(uint32(lJ) >> (uint(32-fx) % 32))
	lM = fz + lK
	if uint32(lM) < uint32(lD+c1) {
		lI = fA
		fy = lL
		fz = lM
		goto gI
	}
	*(*int32)(unsafe.Add(b, uint32(lL))) = fA
	if fA != 0 {
		goto gJ
	}
	lN = c2
gK:
	fB = lN
au:
	*(*int32)(unsafe.Add(b, uint32(ac+16))) = fB
	m.StepsLeft = a - 1
	Fn9842(m, A)
	b = m.M
	a = m.StepsLeft
	c4 = ac
	goto at
gC:
	lx = lw
	ly = lv
gL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lz = 1
	lA = ly + lz
	lB = lx << (uint(lz) % 32)
	if lB < fu {
		lx = lB
		ly = lA
		goto gL
	}
	c3 = lA
	goto gD
gE:
	m.StepsLeft = a - 1
	Fn9842(m, A)
	b = m.M
	a = m.StepsLeft
	c4 = 0
	goto at
gF:
	fv = ft << 2
	if fv != 0 {
		goto gM
	}
gN:
	fw = fv + ac + 20
	goto gG
gM:
	base.MemoryFill(m, lC, int32(0), fv)
	goto gN
gH:
	lE = A + lD + 20
	lF = A + 24
	if uint32(lF) < uint32(lE) {
		goto gO
	}
	lG = lF
gP:
	lH = (lG-A-21)&-4 + 4
	if lH == 0 {
		fB = c2
		goto au
	}
	base.MemoryCopy(m, fw, c1, lH)
	fB = c2
	goto au
gO:
	lG = lE
	goto gP
gJ:
	lN = fu
	goto gK
fX:
	fD = *(*int32)(unsafe.Add(b, uint32(t+16)))
	c5 = t + 20
	oX = *(*int32)(unsafe.Add(b, uint32(c5)))
	if oX != 0 {
		goto av
	}
	if 2 <= fD {
		goto av
	}
	c8 = t
aw:
	if c8 == 0 {
		gh = B
		gi = x
		goto u
	}
	u = c8
	goto fY
av:
	lO = *(*int32)(unsafe.Add(b, uint32(t+4)))
	fE = int32(uint32(fC) >> 5)
	c6 = fD + fE
	fF = c6 + 1
	lP = *(*int32)(unsafe.Add(b, uint32(t+8)))
	if lP < fF {
		goto gQ
	}
	c7 = lO
gR:
	m.StepsLeft = a - 1
	ad = Fn9841(m, int32(int64(int32(4)<<(uint(c7)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto gS
	}
	*(*int32)(unsafe.Add(b, uint32(ad+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(ad+8))) = int32(1) << (uint(c7) % 32)
	*(*int32)(unsafe.Add(b, uint32(ad+4))) = c7
	lV = ad + 20
	if fE != 0 {
		goto gT
	}
	fH = lV
gU:
	lW = fD << 2
	fI = fC & 31
	if fI == 0 {
		goto gV
	}
	l3 = 0
	fJ = fH
	fK = c5
gW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l4 = *(*int32)(unsafe.Add(b, uint32(fK)))
	*(*int32)(unsafe.Add(b, uint32(fJ))) = int32(int64(l4<<(uint(fI)%32)) | int64(l3))
	l5 = 4
	l6 = fJ + l5
	fL = int32(uint32(l4) >> (uint(32-fI) % 32))
	l7 = fK + l5
	if uint32(l7) < uint32(lW+c5) {
		l3 = fL
		fJ = l6
		fK = l7
		goto gW
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = fL
	if fL != 0 {
		goto gX
	}
	l8 = c6
gY:
	fM = l8
ax:
	*(*int32)(unsafe.Add(b, uint32(ad+16))) = fM
	m.StepsLeft = a - 1
	Fn9842(m, t)
	b = m.M
	a = m.StepsLeft
	c8 = ad
	goto aw
gQ:
	lQ = lP
	lR = lO
gZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lS = 1
	lT = lR + lS
	lU = lQ << (uint(lS) % 32)
	if lU < fF {
		lQ = lU
		lR = lT
		goto gZ
	}
	c7 = lT
	goto gR
gS:
	m.StepsLeft = a - 1
	Fn9842(m, t)
	b = m.M
	a = m.StepsLeft
	c8 = 0
	goto aw
gT:
	fG = fE << 2
	if fG != 0 {
		goto g0
	}
g1:
	fH = fG + ad + 20
	goto gU
g0:
	base.MemoryFill(m, lV, int32(0), fG)
	goto g1
gV:
	lX = t + lW + 20
	lY = t + 24
	if uint32(lY) < uint32(lX) {
		goto g2
	}
	lZ = lY
g3:
	l2 = (lZ-t-21)&-4 + 4
	if l2 == 0 {
		fM = c6
		goto ax
	}
	base.MemoryCopy(m, fH, c5, l2)
	fM = c6
	goto ax
g2:
	lZ = lX
	goto g3
gX:
	l8 = fF
	goto gY
fZ:
	R = 0
	S = B
	T = u
	U = x
	X = e
	goto c
f1:
	if uint32(mc) < uint32(md) {
		goto ag
	}
	goto ab
g4:
	nn = base.F64_sub(e, base.F64_reinterpret_i64(ae&9218868437227405312-234187180623265792))
	no = float64(0)
	if base.F64_ne(nn, no) != 0 {
		r = c
		s = nn
		goto b
	}
	dk = c
	dq = no
	goto n
g5:
	r = c
	s = base.F64_add(e, base.F64_reinterpret_i64(ae&9218868437227405312-234187180623265792))
	goto b
f3:
	if base.I32_wrap_i64(ae&1) != 0 {
		goto g4
	}
	r = c
	s = e
	goto b
ay:
	if base.I32_wrap_i64(ae&1) != 0 {
		goto g5
	}
	r = c
	s = e
	goto b
f2:
	mf = base.I32_wrap_i64(int64(uint64(ae) >> 32))
	mg = 1048575
	if mf&mg != mg {
		goto ay
	}
	mh = -1
	if w == 0 {
		fO = mh
		goto az
	}
	mi = mf & 2146435072
	if 111149056 < uint32(mi) {
		fO = mh
		goto az
	}
	fO = int32(-1) << (uint(107-int32(uint32(mi)>>20)) % 32)
az:
	if fO != base.I32_wrap_i64(ae) {
		goto ay
	}
	r = c
	s = base.F64_reinterpret_i64(ae&9218868437227405312 + 4503599627370496)
	goto b
fu:
	r = c
	s = e
	goto b
fv:
	r = c
	s = e
	goto b
fw:
	r = c
	s = e
	goto b
fx:
	r = c
	s = e
	goto b
ah:
	da = *(*int32)(unsafe.Add(b, uint32(c+16)))
	fP = c + 20
	oZ = *(*int32)(unsafe.Add(b, uint32(fP)))
	if oZ != 0 {
		goto aA
	}
	if 2 <= da {
		goto aA
	}
	C = c
aB:
	if C == 0 {
		goto g6
	}
	mx = 16
	fU = *(*int32)(unsafe.Add(b, uint32(C+mx)))
	my = u + mx
	mz = *(*int32)(unsafe.Add(b, uint32(my)))
	if fU == mz {
		goto g7
	}
	if 0 < fU-mz {
		bO = C
		goto v
	}
	r = C
	s = e
	goto b
aA:
	mk = *(*int32)(unsafe.Add(b, uint32(c+4)))
	fQ = da + 1
	ml = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if ml < fQ {
		goto g8
	}
	db = mk
g9:
	m.StepsLeft = a - 1
	at = Fn9841(m, int32(int64(int32(4)<<(uint(db)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if at == 0 {
		goto ha
	}
	*(*int32)(unsafe.Add(b, uint32(at+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(at+8))) = int32(1) << (uint(db) % 32)
	*(*int32)(unsafe.Add(b, uint32(at+4))) = db
	mr = 0
	fR = at + 20
	fS = fP
hb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ms = *(*int32)(unsafe.Add(b, uint32(fS)))
	*(*int32)(unsafe.Add(b, uint32(fR))) = ms<<1 | mr
	mt = 4
	mu = fR + mt
	fT = int32(uint32(ms) >> 31)
	mv = fS + mt
	if uint32(mv) < uint32(da<<2+fP) {
		mr = fT
		fR = mu
		fS = mv
		goto hb
	}
	*(*int32)(unsafe.Add(b, uint32(mu))) = fT
	if fT != 0 {
		goto hc
	}
	mw = da + 0
hd:
	*(*int32)(unsafe.Add(b, uint32(at+16))) = mw
	m.StepsLeft = a - 1
	Fn9842(m, c)
	b = m.M
	a = m.StepsLeft
	C = at
	goto aB
g8:
	mm = ml
	mn = mk
he:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mo = 1
	mp = mn + mo
	mq = mm << (uint(mo) % 32)
	if mq < fQ {
		mm = mq
		mn = mp
		goto he
	}
	db = mp
	goto g9
ha:
	m.StepsLeft = a - 1
	Fn9842(m, c)
	b = m.M
	a = m.StepsLeft
	C = 0
	goto aB
hc:
	mw = fQ
	goto hd
g6:
	R = 0
	S = B
	T = u
	U = x
	X = e
	goto c
g7:
	dc = fU << 2
hf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	mA = *(*int32)(unsafe.Add(b, uint32(dc+C+16)))
	mB = *(*int32)(unsafe.Add(b, uint32(dc+my)))
	if mA != mB {
		goto hg
	}
	mC = dc - 4
	if uint32(C+20) < uint32(C+mC+20) {
		dc = mC
		goto hf
	}
	r = C
	s = e
	goto b
hg:
	if uint32(mB) <= uint32(mA) {
		bO = C
		goto v
	}
	r = C
	s = e
	goto b
af:
	r = bO
	s = base.F64_reinterpret_i64(n0&9218868437227405312 - 1)
	goto b
eC:
	fX = mF
	goto eD
eE:
	aV = P << 16
	goto eF
eG:
	fY = fX | 8
	goto eH
eI:
	aW = aV << 8
	goto eJ
eK:
	fZ = fY | 4
	goto eL
eM:
	aX = aW << 4
	goto eN
eO:
	f0 = fZ | 2
	goto eP
eQ:
	f1 = aX << 2
	goto eR
eS:
	mG = 32
	goto eT
eU:
	au = f0
	goto eV
eW:
	mH = 11 - au
	if uint32(dd) < uint32(de) {
		goto hh
	}
	mI = 0
hi:
	f4 = int32(int64(P<<(uint(au+21)%32)) | int64(int32(uint32(mI)>>(uint(mH)%32))))
	f5 = int32(uint32(P) >> (uint(mH) % 32))
	goto ac
hh:
	o5 = *(*int32)(unsafe.Add(b, uint32(fW-8)))
	mI = o5
	goto hi
eX:
	mJ = fW - 8
	o6 = *(*int32)(unsafe.Add(b, uint32(mJ)))
	df = o6
	f2 = mJ
	goto eY
eZ:
	f4 = df
	f5 = P
	goto ac
e0:
	o7 = *(*int32)(unsafe.Add(b, uint32(f2-4)))
	mL = o7
	goto e1
e2:
	f7 = mN
	goto e3
e4:
	aY = Q << 16
	goto e5
e6:
	f8 = f7 | 8
	goto e7
e8:
	aZ = aY << 8
	goto e9
fa:
	f9 = f8 | 4
	goto fb
fc:
	a0 = aZ << 4
	goto fd
fe:
	ga = f9 | 2
	goto ff
fg:
	gb = a0 << 2
	goto fh
fi:
	mO = 32
	goto fj
fk:
	av = ga
	goto fl
fm:
	mP = 11 - av
	if uint32(dg) < uint32(dh) {
		goto hj
	}
	mQ = 0
hk:
	ge = int32(int64(Q<<(uint(av+21)%32)) | int64(int32(uint32(mQ)>>(uint(mP)%32))))
	gf = int32(uint32(Q) >> (uint(mP) % 32))
	goto ad
hj:
	pd = *(*int32)(unsafe.Add(b, uint32(f6-8)))
	mQ = pd
	goto hk
fn:
	mR = f6 - 8
	pe = *(*int32)(unsafe.Add(b, uint32(mR)))
	di = pe
	gc = mR
	goto fo
fp:
	ge = di
	gf = Q
	goto ad
fq:
	pf = *(*int32)(unsafe.Add(b, uint32(gc-4)))
	mT = pf
	goto fr
fs:
	n1 = base.I64_reinterpret_f64(nq)
	n2 = 32
	ns = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(n1)>>(uint(n2)%64)))+gg<<20)<<(uint(n2)%64) | n1&4294967295)
	nt = nr
	goto ft
eA:
	gC = nu
	goto eB
ex:
	nv = gD
	goto ey
er:
	n7 = du&-4294967296 - 238690780250636288
	n8 = du & 4294967295
	n9 = base.I64_reinterpret_f64(base.F64_add(base.F64_mul(aB, base.F64_reinterpret_i64(n7&9218868437227405312-234187180623265792)), base.F64_reinterpret_i64(n7|n8)))
	if !(8980177652681801729 <= uint64(n9&9214364837600034816)) {
		gH = V
		W = base.F64_reinterpret_i64(n9 + 238690780250636288)
		goto eu
	}
	nw = float64(1.7976931348623157e+308)
	if n6 != 2146435071 {
		aC = nw
		goto f
	}
	if n8 != 4294967295 {
		aC = nw
		goto f
	}
	dk = c
	dq = math.Float64frombits(uint64(0x7ff0000000000000))
	goto n
es:
	mV = 1
	mW = base.I32_trunc_sat_f64_s(V)
	if uint32(mW) <= uint32(mV) {
		goto hl
	}
	mX = mW
hm:
	gE = base.F64_convert_i32_u(mX)
	if aU != 0 {
		goto hn
	}
	nx = base.F64_neg(gE)
ho:
	ny = gE
	nz = nx
	goto et
hl:
	mX = mV
	goto hm
hn:
	nx = gE
	goto ho
ev:
	if base.F64_lt(gI, float64(0.24999995)) != 0 {
		R = c
		S = B
		T = u
		U = x
		X = W
		goto c
	}
	aC = W
	goto f
bu:
	*(*int32)(unsafe.Add(b, uint32(g))) = j
	goto bv
bw:
	nC = base.F64_neg(h)
	goto bx
}
