package p45

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p35"
	"math"
	"unsafe"
)

func Fn280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, iW, iX, iY, iZ, i0, R, i1, i2, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, G, w, fw, aC, fx, aD, x, aE, A, B, C, jc, jd, je int32
	var jf, jg, jh, ji, r, jj, jk, fy, jl, b2, c, jm, fz, jn, jo, dq int32
	var jp, b3, jq, jr, fA, fB, js, fC, fD, b4, dr, aF, jt, aZ, fE, ds int32
	var dt, du, ju, fF, jv, jw, a0, a1, jx, fG, jy, a2, jz, fH, fI, jA int32
	var fJ, fK, s, b5, dv, ap, jB, a3, fL, dw, dx, dy, jC, jD, jE, dz int32
	var a4, jF, fM, jG, jH, fN, u, b6, jI, fO, jJ, b7, jK, jL, jM, jN int32
	var jO, b8, jP, jQ, jR, D, fP, fQ, jS, jT, jU, jV, jW, jX, jY, fR int32
	var jZ, j0, fS, fT, b9, fU, aq, j1, j2, j3, dA, fV, fW, a5, fX, fY int32
	var dB, fZ, f0, j4, f1, f2, dC, j5, f3, j6, j7, f4, j8, j9, ka, kb int32
	var kc, kd, ke, kf, kg, kh, ki, kj, ca, kk, kl, km, kn, ko, kp, kq int32
	var cb, a6, kr, f5, ks, cc, kt, ku, kv, kw, kx, cd, ky, kz, kA, E int32
	var f6, f7, kB, kC, kD, kE, kF, kG, kH, f8, kI, kJ, f9, ga, ce, gb int32
	var ar, kK, kL, kM, dD, gc, gd, a7, ge, gf, dE, gg, gh, kN, gi, gj int32
	var dF, kO, gk, kP, kQ, gl, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, k2, cf, k3, k4, k5, k6, k7, k8, cg, k9, gm, la, lb, ah, lc int32
	var gn, ch, a8, ld, gp, le, gq, gr, gs, dG, dH, aG, S, aL, lf, lg int32
	var lh, dI, gt, li, ai, gu, lj, gv, gw, gx, gy, lk, ll, dJ, dK, lm int32
	var gz, gA, gB, gC, ln, lo, dL, gD, gE, gF, gG, gH, lp, lq, gI, dM int32
	var dN, dO, dP, dQ, lr, ls, dR, dS, a9, ba, bb, lt, lu, gJ, ci, bc int32
	var bd, lv, gK, lw, gL, gM, gN, dT, dU, aH, T, aM, lx, ly, lz, dV int32
	var gO, lA, aj, gP, lB, gQ, gR, gS, gT, lC, lD, dW, dX, lE, gU, gV int32
	var gW, gX, lF, lG, dY, gY, gZ, g0, g1, g2, lH, lI, g3, dZ, d0, d1 int32
	var d2, d3, lJ, lK, d4, d5, d6, d7, d8, lL, g4, g5, be, lM, g6, d9 int32
	var g7, lN, bf, g8, g9, ea, eb, cj, bg, lO, ha, ec, hb, lP, bh, hc int32
	var hd, ed, lQ, ee, ck, cl, he, lR, hf, lS, ef, cm, cn, as, co, cp int32
	var au, av, U, V, lT, hg, lU, lV, y, lW, cq, lX, lY, hh, eg, cr int32
	var cs, eh, ei, lZ, hi, l2, l3, hj, hk, ak, aN, aw, bi, l4, ej, ek int32
	var el, al, am, l5, hl, ct, l6, hm, l7, l8, cu, l9, ma, bj, cv, aO int32
	var mb, hn, mc, md, cw, me, ho, hp, cx, cy, mf, mg, at, W, hq, hr int32
	var X, Y, Z, aa, ab, ac, mh, em, mi, mj, en, hs, eo, an, bk, mk int32
	var ht, cz, aI, ml, hu, cA, mm, mn, mo, ep, mp, bl, eq, mq, er, mr int32
	var ms, mt, mu, mv, es, mw, mx, my, bm, hv, hw, mz, mA, mB, mC, mD int32
	var mE, mF, hx, mG, hy, mH, cB, cC, mI, hz, et, mJ, mK, aJ, mL, eu int32
	var hA, mM, hB, hC, mN, mO, mP, mQ, mR, mS, ev, mT, mU, mV, hD, mW int32
	var cD, mX, mY, mZ, ew, m0, bn, cE, cF, m1, m2, cG, m3, m4, m5, m6 int32
	var m7, cH, m8, m9, na, hE, hF, hG, nb, nc, nd, ne, nf, ng, nh, ex int32
	var ni, nj, ey, hH, nk, cI, cJ, ez, nl, hI, nm, nn, ax, no, eA, np int32
	var nq, nr, hJ, ns, nt, hK, hL, hM, nu, nv, nw, nx, ny, nz, cK, nA int32
	var nB, nC, hN, nD, cL, nE, nF, nG, eB, nH, bo, aP, eC, bp, nI, nJ int32
	var cM, nK, nL, nM, cN, nN, hO, hP, aQ, bq, br, hQ, nO, nP, bs, nQ int32
	var hR, nR, nS, nT, eD, nU, bt, nV, hS, nW, nX, cO, nY, nZ, n0, eE int32
	var n1, aR, bu, bv, bw, bx, by, bz, bA, bB, bC, n2, n3, n4, bD, aS int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, n5, n6, n7, hT, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, n8, n9, cP, oa, ob, oc, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, od, hU, hV, cQ, bM, cR, cS, cT, aT, cU, bN int32
	var cV, cW, cX, cY, oe, cZ, eY, of, hW, og, oh, hX, eZ, v, H, ae int32
	var I, t, ay, J, F, az, K, L, oi, e0, oj, ok, hY, hZ, h0, h1 int32
	var h2, h3, ol, h4, om, c0, c1, bO, on, h5, oo, op, c2, oq, h6, c3 int32
	var bP, bQ, or, c4, os, h7, ot, ou, h8, aA, O, P, ov, c5, ow, h9 int32
	var c6, ox, ia, oy, oz, oA, oB, oC, e1, oD, oE, oF, c7, e2, ib, oG int32
	var oH, oI, oJ, oK, oL, oM, ic, oN, oO, e3, oP, id, oQ, oR, ie, oS int32
	var oT, oU, oV, oW, oX, oY, e4, oZ, o0, o1, ig, o2, e5, o3, c8, o4 int32
	var ih, o5, o6, ii, aU, ij, o7, c9, o8, ik, da, o9, il, pa, pb, pc int32
	var pd, pe, e6, pf, pg, ph, db, e7, im, pi, pj, pk, pl, pm, pn, po int32
	var in, pp, pq, e8, pr, io, ps, pt, ip, pu, pv, pw, px, py, pz, pA int32
	var e9, pB, pC, pD, iq, pE, fa, pF, dc, pG, ir, pH, pI, is, af, it int32
	var pJ, fb, pK, pL, iu, iv, aK, iw, ix, iy, iz, pM, dd, bR, pN, iA int32
	var pO, pP, de, pQ, iB, df, aV, pR, dg, pS, pT, bS, pU, iC, pV, pW int32
	var pX, pY, pZ, fc, p0, p1, p2, dh, fd, iD, p3, p4, p5, p6, p7, p8 int32
	var p9, iE, qa, qb, fe, qc, iF, qd, qe, iG, qf, qg, qh, qi, qj, qk int32
	var ql, ff, qm, qn, qo, iH, qp, fg, qq, bT, fh, qr, qs, bU, qt, iI int32
	var qu, qv, qw, fi, qx, di, qy, qz, dj, qA, iJ, qB, qC, iK, dk, fj int32
	var fk, qD, qE, iL, qF, qG, iM, ao, dl, dm, dn, qH, qI, qJ, iN, qK int32
	var qL, qM, qN, qO, fl, qP, qQ, qR, do, fm, iO, qS, qT, qU, qV, qW int32
	var qX, qY, iP, qZ, q0, fn, q1, iQ, q2, q3, iR, q4, q5, q6, q7, q8 int32
	var q9, ra, fo, rb, rc, rd, iS, re, iT, aW, aX, rf, d, e, f, g int32
	var h, i, j, k, l, n, o, p, rg, rh, ri, rj, rk, rl, ad, rm int32
	var rn, ro int32
	var rp, z, rq, fp, rr, iU, rs, fq, rt, iV, ru, bV, fr, aY, rv, bW float64
	var fs, Q, aB, rw, bX, rx, ft, bY, bZ, b0, b1, fu, fv, dp, N, q float64
	ag = 0
	iW = m.G1
	if iW == 2 {
		goto H
	}
	G = l0
	w = l1
	fw = ag
	aC = ag
	fx = ag
	aD = ag
	x = ag
	aE = ag
	A = ag
	B = ag
	C = ag
	z = float64(0)
I:
	jc = m.G1
	if jc == 2 {
		goto J
	}
	r = ag
K:
	jj = m.G1
	if jj == 0 {
		goto L
	}
	b2 = fw
	c = fx
M:
	jm = m.G1
	fz = 0
	if base.B2i32(jm == fz)|base.B2i32(r == fz) != 0 {
		goto N
	}
	dq = b2
O:
	jp = m.G1
	if jp != 0 {
		goto P
	}
	b3 = base.B2i32(dq == 0)
Q:
	jq = m.G1
	if jq == 0 {
		goto R
	}
	b4 = b3
	dr = aC
	aF = aE
S:
	jt = m.G1
	if jt == 0 {
		goto T
	}
	dt = dr
	du = aD
U:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(r == 1) != 0 {
		goto V
	}
W:
	jw = m.G1
	if jw == 0 {
		goto X
	}
	a0 = dt
	a1 = du
Y:
	jx = m.G1
	if jx == 0 {
		goto Z
	}
	s = G
	b5 = b4
	dv = a0
	ap = aF
aa:
	jB = m.G1
	if jB == 0 {
		goto ab
	}
	dx = dv
	dy = a1
ac:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(r == 2) != 0 {
		goto ad
	}
ae:
	jE = m.G1
	if jE == 0 {
		goto af
	}
	dz = dx
	a4 = dy
ag:
	jF = m.G1
	if jF == 0 {
		goto ah
	}
	u = w
	b6 = b5
ai:
	jI = m.G1
	if b6 != 0 {
		goto aj
	}
	fO = 1
ak:
	if fO != 0 {
		goto al
	}
am:
	ko = m.G1
	if ko == 0 {
		goto an
	}
	cb = b6
	a6 = dz
ao:
	kr = m.G1
	if cb != 0 {
		goto ap
	}
	f5 = 1
aq:
	if f5 != 0 {
		goto ar
	}
as:
	k7 = m.G1
	if k7 == 0 {
		goto at
	}
	cg = cb
au:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(r == 5) != 0 {
		goto av
	}
	ah = cg
aw:
	lc = m.G1
	if lc == 0 {
		goto ax
	}
	ch = a6
	a8 = a4
ay:
	ld = m.G1
	if ld == 0 {
		goto az
	}
	dG = ch
	dH = a8
	aG = A
	S = B
	aL = C
aA:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(r == 6) != 0 {
		goto aB
	}
	bV = z
aC:
	lh = m.G1
	if lh == 0 {
		goto aD
	}
	dM = dG
	dN = dH
	dO = aG
	dP = S
	dQ = aL
	fr = bV
aE:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(r == 7) != 0 {
		goto aF
	}
aG:
	dR = dM
	dS = dN
	a9 = dO
	ba = dP
	bb = dQ
	aY = fr
j:
	lt = m.G1
	if lt == 0 {
		goto aH
	}
	ci = dR
	bc = dS
	bd = ap
aI:
	lv = m.G1
	if lv == 0 {
		goto aJ
	}
	dT = ci
	dU = bc
	aH = a9
	T = ba
	aM = bb
aK:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(r == 8) != 0 {
		goto aL
	}
	bW = aY
aM:
	lz = m.G1
	if lz == 0 {
		goto aN
	}
	dZ = dT
	d0 = dU
	d1 = aH
	d2 = T
	d3 = aM
	fs = bW
aO:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(r == 9) != 0 {
		goto aP
	}
aQ:
	d4 = dZ
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	Q = fs
k:
	lL = m.G1
	if lL == 0 {
		goto aR
	}
	cm = s
	cn = u
	as = d4
	co = d5
	cp = x
	au = bd
	av = d6
	U = d7
	V = d8
aS:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(r == 10) != 0 {
		goto aT
	}
	y = cn
aU:
	lW = m.G1
	if lW != 0 {
		goto aV
	}
	cq = base.B2i32(0 <= au)
aW:
	lX = m.G1
	if lX == 0 {
		goto aX
	}
	cr = cm
	cs = cq
	eh = cp
	ei = au
aY:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(r == 11) != 0 {
		goto aZ
	}
	hj = ah
a0:
	hk = cr
	ak = hj
	aN = cs
	aw = eh
	bi = ei
a1:
	l4 = m.G1
	if l4 == 0 {
		goto a2
	}
	el = hk
	al = as
	am = bi
a3:
	l5 = m.G1
	if l5 == 0 {
		goto a4
	}
	ct = el
a5:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(r == 12) != 0 {
		goto a6
	}
	cu = ct
a7:
	l9 = m.G1
	if l9 == 0 {
		goto a8
	}
	bj = cu
	cv = aN
	aO = av
a9:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(r == 13) != 0 {
		goto ba
	}
	cw = cv
bb:
	me = m.G1
	if me == 0 {
		goto bc
	}
	hp = bj
	cx = cw
	cy = aO
bd:
	mf = m.G1
	if mf == 0 {
		goto be
	}
	at = hp
	W = y
	hq = ak
	hr = al
	X = cx
	Y = aw
	Z = am
	aa = cy
	ab = U
	ac = V
	aB = Q
bf:
	mh = m.G1
	if mh != 0 {
		goto bg
	}
	em = base.B2i32(W == 0)
bh:
	mi = m.G1
	if mi == 0 {
		goto bi
	}
	an = em
	bk = hr
bj:
	mk = m.G1
	if mk == 0 {
		goto bk
	}
	cz = W
	aI = bk
bl:
	ml = m.G1
	if ml == 0 {
		goto bm
	}
	cA = cz
bn:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(r == 14) != 0 {
		goto bo
	}
	ep = at
bp:
	mp = m.G1
	if mp == 0 {
		aW = ep
		aX = c
		goto b
	}
	bl = ep
	eq = cA
bq:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(r == 15) != 0 {
		goto br
	}
	cD = eq
bs:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(r == 16) != 0 {
		goto bt
	}
	ew = bl
bu:
	m0 = m.G1
	if m0 == 0 {
		aW = ew
		aX = c
		goto b
	}
	bn = ew
	cE = cD
	cF = aI
bv:
	m1 = m.G1
	if m1 == 0 {
		goto bw
	}
	bX = aB
bx:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(r == 17) != 0 {
		goto by
	}
	cL = cE
bz:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(r == 18) != 0 {
		goto bA
	}
	eB = bn
bB:
	nH = m.G1
	if nH == 0 {
		aW = eB
		aX = c
		goto b
	}
	bo = eB
	aP = cL
	eC = an
	bp = cF
	bY = bX
l:
	nI = m.G1
	if nI == 0 {
		goto bC
	}
	cM = eC
bD:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(r == 19) != 0 {
		goto bE
	}
	cN = cM
bF:
	nN = m.G1
	if nN == 0 {
		goto bG
	}
	hP = cN
bH:
	aQ = bo
	bq = aP
	br = hP
	hQ = bp
	bZ = bY
bI:
	nO = m.G1
	if nO == 0 {
		goto bJ
	}
	bs = hQ
bK:
	nQ = m.G1
	if bs != 0 {
		goto bL
	}
	hR = 1
bM:
	if hR != 0 {
		goto bN
	}
	bt = bs
bO:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(r == 21) != 0 {
		goto bP
	}
	cO = bq
bQ:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(r == 22) != 0 {
		goto bR
	}
	eE = aQ
bS:
	n1 = m.G1
	if n1 == 0 {
		aW = eE
		aX = c
		goto b
	}
	aR = eE
	bu = cO
	bv = br
	bw = bt
	bx = X
	by = Y
	bz = Z
	bA = aa
	bB = ab
	bC = ac
	b0 = bZ
d:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(r == 23) != 0 {
		goto bT
	}
bU:
	n4 = m.G1
	if n4 == 0 {
		goto bV
	}
	bD = aR
	aS = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
	bJ = bA
	bK = bB
	bL = bC
	b1 = b0
e:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(r == 24) != 0 {
		goto bW
	}
bX:
	n7 = m.G1
	if n7 == 0 {
		goto bY
	}
	hT = bD
	eF = aS
	eG = bE
	eH = bF
	eI = bG
	eJ = bH
	eK = bI
	eL = bJ
	eM = bK
	eN = bL
	fu = b1
bZ:
	n8 = m.G1
	if n8 == 0 {
		goto b0
	}
	cP = hT
b1:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(r == 25) != 0 {
		goto b2
	}
b3:
	oc = m.G1
	if oc == 0 {
		goto b4
	}
	eO = cP
	eP = eF
	eQ = eG
	eR = eH
	eS = eI
	eT = eJ
	eU = eK
	eV = eL
	eW = eM
	eX = eN
	fv = fu
m:
	od = m.G1
	if od == 0 {
		goto b5
	}
	hU = eO
	hV = eT
b6:
	cQ = hU
	bM = eP
	cR = eQ
	cS = eR
	cT = r
	aT = c
	cU = eS
	bN = hV
	cV = eU
	cW = eV
	cX = eW
	cY = eX
	dp = fv
n:
	oe = m.G1
	if oe == 0 {
		goto b7
	}
	cZ = cQ
	eY = cS
b8:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(cT == 26) != 0 {
		goto b9
	}
	hX = bM
ca:
	eZ = cZ
	v = hX
	H = cR
	ae = eY
	I = cT
	t = aT
	ay = cU
	J = bN
	F = cV
	az = cW
	K = cX
	L = cY
	N = dp
o:
	oi = m.G1
	if oi != 0 {
		goto cb
	}
	e0 = base.B2i32(H == 0)
cc:
	oj = m.G1
	if oj == 0 {
		goto cd
	}
	c0 = e0
	c1 = ay
	bO = az
ce:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(I == 27) != 0 {
		goto cf
	}
	c2 = c1
cg:
	oq = m.G1
	if c2 != 0 {
		goto ch
	}
	h6 = 1
ci:
	if h6 == 0 {
		aA = c0
		O = c2
		P = bO
		goto f
	}
	c3 = c0
	bP = c2
	bQ = bO
g:
	or = m.G1
	if or == 0 {
		goto cj
	}
	c4 = c3
ck:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(I == 28) != 0 {
		goto cl
	}
	h8 = c4
cm:
	aA = h8
	O = bP
	P = bQ
f:
	ov = m.G1
	if ov != 0 {
		goto cn
	}
	c5 = base.B2i32(F == 0)
co:
	ow = m.G1
	if ow == 0 {
		goto cp
	}
	c6 = c5
cq:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(I == 29) != 0 {
		goto cr
	}
	e5 = c6
cs:
	o3 = m.G1
	if o3 == 0 {
		goto ct
	}
	c8 = e5
cu:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(I == 30) != 0 {
		goto cv
	}
	ii = aA
cw:
	aU = ii
	ij = c8
cx:
	o7 = m.G1
	if o7 != 0 {
		goto cy
	}
	c9 = base.B2i32(ae == 0)
cz:
	o8 = m.G1
	if o8 == 0 {
		goto cA
	}
	da = c9
cB:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(I == 31) != 0 {
		goto cC
	}
	fa = da
cD:
	pF = m.G1
	if pF == 0 {
		goto cE
	}
	dc = fa
cF:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(I == 32) != 0 {
		goto cG
	}
	is = aU
cH:
	af = is
	it = dc
cI:
	pJ = m.G1
	if pJ != 0 {
		goto cJ
	}
	fb = base.B2i32(v == 0)
cK:
	pK = m.G1
	if pK == 0 {
		goto cL
	}
	dd = fb
	bR = ae
cM:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(I == 33) != 0 {
		goto cN
	}
	de = dd
cO:
	pQ = m.G1
	if de != 0 {
		goto cP
	}
	iB = 1
cQ:
	if iB == 0 {
		ao = af
		dl = v
		dm = de
		dn = bR
		goto h
	}
	df = de
	aV = bR
i:
	pR = m.G1
	if pR != 0 {
		goto cR
	}
	dg = base.B2i32(v&1 == 0)
cS:
	pS = m.G1
	if pS == 0 {
		goto cT
	}
	bS = dg
cU:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(I == 34) != 0 {
		goto cV
	}
	fg = v
cW:
	qq = m.G1
	if qq == 0 {
		dk = fg
		fj = bS
		fk = aV
		goto cX
	}
	bT = fg
	fh = bS
cY:
	qr = m.G1
	if qr == 0 {
		goto cZ
	}
	bU = aV
c0:
	qt = m.G1
	if bU != 0 {
		goto c1
	}
	iI = 1
c2:
	if iI != 0 {
		goto c3
	}
	di = bU
c4:
	qy = m.G1
	if qy == 0 {
		goto c5
	}
	dj = fh
c6:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(I == 36) != 0 {
		goto c7
	}
	iK = bT
c8:
	dk = iK
	fj = dj
	fk = di
cX:
	qD = m.G1
	if qD == 0 {
		goto c9
	}
da:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(I == 37) != 0 {
		goto db
	}
	iM = af
dc:
	ao = iM
	dl = dk
	dm = fj
	dn = fk
h:
	qH = m.G1
	if qH == 0 {
		goto dd
	}
de:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(I == 38) != 0 {
		goto df
	}
	iT = ao
dg:
	aW = iT
	aX = t
b:
	rf = m.G1
	if rf == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 52
	i0 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(R)))
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	i7 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	i8 = *(*int32)(unsafe.Add(a, uint32(R)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+36))
	rp = *(*float64)(unsafe.Add(a, uint32(R)+40))
	ja = *(*int32)(unsafe.Add(a, uint32(R)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	G = i1
	w = jb
	fw = i2
	aC = i3
	fx = i4
	aD = i5
	x = i6
	aE = i7
	A = i8
	B = i9
	C = ja
	z = rp
	goto I
a:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = p
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(ad)+36)) = n
	*(*float64)(unsafe.Add(a, uint32(ad)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = o
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 52
	m.StepsLeft = b
	return 0
J:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	r = ji
	goto K
L:
	jk = m.G0
	fy = jk - 208
	m.G0 = fy
	jl = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = jl
	c = fy
	goto M
N:
	m.StepsLeft = b - 1
	jn = Fn4428(m, w, b2)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		d = G
		e = w
		f = b2
		g = aC
		h = c
		i = aD
		j = x
		k = aE
		l = A
		n = B
		o = C
		q = z
		p = 0
		goto a
	}
	dq = jn
	goto O
P:
	b3 = dq
	goto Q
R:
	if b3 != 0 {
		at = G
		W = w
		hq = b3
		hr = aC
		X = aD
		Y = x
		Z = aE
		aa = A
		ab = B
		ac = C
		aB = z
		goto bf
	}
	jr = base.B2i32(G == 0)
	if G == 0 {
		aR = G
		bu = w
		bv = jr
		bw = aC
		bx = aD
		by = x
		bz = aE
		bA = A
		bB = B
		bC = C
		b0 = z
		goto d
	}
	fA = G & 3
	if fA != 0 {
		aR = G
		bu = w
		bv = fA
		bw = aC
		bx = aD
		by = x
		bz = aE
		bA = A
		bB = B
		bC = C
		b0 = z
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(G)))
	js = base.B2i32(fB&31 != 12)
	if fB&31 != 12 {
		aR = G
		bu = w
		bv = js
		bw = aC
		bx = aD
		by = x
		bz = aE
		bA = A
		bB = B
		bC = C
		b0 = z
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fD = fC & -2
	b4 = fD
	dr = fD
	aF = fC
	goto S
T:
	aZ = dr
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = base.B2i32(aZ == 17163796)
	if aZ == 17163796 {
		a0 = aZ
		a1 = fE
		goto Y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	if ds != 0 {
		aZ = ds
		goto di
	}
	dt = ds
	du = fE
	goto U
V:
	m.StepsLeft = b - 1
	Fn2371(m, b4, 17163796)
	a = m.M
	b = m.StepsLeft
	fF = 1
	jv = m.G1
	if jv == fF {
		d = G
		e = w
		f = b4
		g = dt
		h = c
		i = du
		j = x
		k = aF
		l = A
		n = B
		o = C
		q = z
		p = fF
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	fG = G + 20
	if aF&1 == 0 {
		goto dj
	}
	a2 = fG
dk:
	jz = base.B2i32(w == 0)
	if w == 0 {
		bD = a2
		aS = w
		bE = jz
		bF = a0
		bG = a1
		bH = x
		bI = aF
		bJ = A
		bK = B
		bL = C
		b1 = z
		goto e
	}
	fH = w & 3
	if fH != 0 {
		bD = a2
		aS = w
		bE = fH
		bF = a0
		bG = a1
		bH = x
		bI = aF
		bJ = A
		bK = B
		bL = C
		b1 = z
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	jA = base.B2i32(fI&31 != 12)
	if fI&31 != 12 {
		bD = a2
		aS = w
		bE = jA
		bF = a0
		bG = a1
		bH = x
		bI = aF
		bJ = A
		bK = B
		bL = C
		b1 = z
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fK = fJ & -2
	s = a2
	b5 = fK
	dv = fK
	ap = fJ
	goto aa
dj:
	jy = *(*int32)(unsafe.Add(a, uint32(fG)))
	a2 = jy
	goto dk
ab:
	a3 = dv
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = base.B2i32(a3 == 17163796)
	if a3 == 17163796 {
		dz = a3
		a4 = fL
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a3)+52))
	if dw != 0 {
		a3 = dw
		goto dl
	}
	dx = dw
	dy = fL
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2371(m, b5, 17163796)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		d = s
		e = w
		f = b5
		g = dx
		h = c
		i = dy
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 2
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fM = w + 20
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ap&1 != 0 {
		goto dm
	}
	jH = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = jH
dn:
	u = fN
	b6 = base.B2i32(jG&128 == 0)
	goto ai
dm:
	fN = fM
	goto dn
aj:
	fO = jI
	goto ak
al:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(r == 3) != 0 {
		goto do
	}
dp:
	goto am
do:
	b7 = 0
	jK = m.G1
	if jK == 2 {
		goto dq
	}
	D = s
	fP = b7
	fQ = b7
	fp = float64(0)
dr:
	jS = m.G1
	if jS == 2 {
		goto ds
	}
	fR = b7
dt:
	jZ = m.G1
	if jZ == 0 {
		goto du
	}
	b9 = fP
	fU = b7
	aq = fQ
dv:
	j1 = m.G1
	if j1 == 0 {
		goto dw
	}
	dC = b9
dx:
	j5 = m.G1
	f3 = 0
	if base.B2i32(j5 == f3)|base.B2i32(fR == f3) != 0 {
		goto dy
	}
	iU = fp
dz:
	j7 = m.G1
	if j7 == 0 {
		goto dA
	}
p:
	kd = m.G1
	if kd == 0 {
		goto dB
	}
q:
	kn = m.G1
	if kn == 1 {
		d = s
		e = u
		f = b6
		g = dz
		h = c
		i = a4
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 3
		goto a
	}
	goto dp
dq:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 20
	jO = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(b8)))
	jQ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	rq = *(*float64)(unsafe.Add(a, uint32(b8)+12))
	D = jP
	fP = jQ
	fQ = jR
	fp = rq
	goto dr
dC:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = D
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(ca)+12)) = fp
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 20
	goto q
ds:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	fR = jY
	goto dt
du:
	j0 = m.G0
	fS = j0 - 16
	m.G0 = fS
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	b9 = fT
	fU = fT & 4
	aq = fS
	goto dv
dw:
	if fU != 0 {
		goto p
	}
	if b9&2 != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b9 | 2
	dA = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fV = 63
	fW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	a5 = dA&fV - fW + int32(uint32(dA)>>12)&31*3600 + int32(uint32(dA)>>6)&fV*60
	fX = 86400
	if 86399 < uint32(a5) {
		goto dE
	}
	fY = a5
dF:
	if a5 < 0 {
		goto dG
	}
	dB = fY
dH:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dB
	fZ = dB
	f0 = fW
dI:
	j4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f1 = fZ + f0
	if f1 < 0 {
		goto dJ
	}
	f2 = base.B2i32(86399 < uint32(f1))
dK:
	dC = j4 + f2
	goto dx
dD:
	j2 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	fZ = j3
	f0 = j2
	goto dI
dE:
	fY = a5 - fX
	goto dF
dG:
	dB = a5 + fX
	goto dH
dJ:
	f2 = -1
	goto dK
dy:
	m.StepsLeft = b - 1
	rr = Fn360(m, D)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto dC
	}
	iU = rr
	goto dz
dA:
	f4 = 4
	m.StepsLeft = b - 1
	Fn361(m, dC, iU, aq+12, aq+8, aq+f4)
	a = m.M
	b = m.StepsLeft
	j8 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j9 | f4
	ka = *(*int32)(unsafe.Add(a, uint32(D)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ka&131071 | kb<<22 | kc<<17
	goto p
dB:
	m.G0 = aq + 16
	goto q
an:
	kp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cb = base.B2i32(kq&128 == 0)
	a6 = kp
	goto ao
ap:
	f5 = kr
	goto aq
ar:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(r == 4) != 0 {
		goto dL
	}
dM:
	goto as
dL:
	cc = 0
	kt = m.G1
	if kt == 2 {
		goto dN
	}
	E = u
	f6 = cc
	f7 = cc
	fq = float64(0)
dO:
	kB = m.G1
	if kB == 2 {
		goto dP
	}
	f8 = cc
dQ:
	kI = m.G1
	if kI == 0 {
		goto dR
	}
	ce = f6
	gb = cc
	ar = f7
dS:
	kK = m.G1
	if kK == 0 {
		goto dT
	}
	dF = ce
dU:
	kO = m.G1
	gk = 0
	if base.B2i32(kO == gk)|base.B2i32(f8 == gk) != 0 {
		goto dV
	}
	iV = fq
dW:
	kQ = m.G1
	if kQ == 0 {
		goto dX
	}
r:
	kW = m.G1
	if kW == 0 {
		goto dY
	}
s:
	k6 = m.G1
	if k6 == 1 {
		d = s
		e = u
		f = cb
		g = a6
		h = c
		i = a4
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 4
		goto a
	}
	goto dM
dN:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 20
	kx = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(cd)))
	kz = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	rs = *(*float64)(unsafe.Add(a, uint32(cd)+12))
	E = ky
	f6 = kz
	f7 = kA
	fq = rs
	goto dO
dZ:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = E
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ar
	*(*float64)(unsafe.Add(a, uint32(cf)+12)) = fq
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 20
	goto s
dP:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	f8 = kH
	goto dQ
dR:
	kJ = m.G0
	f9 = kJ - 16
	m.G0 = f9
	ga = *(*int32)(unsafe.Add(a, uint32(E)))
	ce = ga
	gb = ga & 4
	ar = f9
	goto dS
dT:
	if gb != 0 {
		goto r
	}
	if ce&2 != 0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ce | 2
	dD = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gc = 63
	gd = *(*int32)(unsafe.Add(a, uint32(E)+28))
	a7 = dD&gc - gd + int32(uint32(dD)>>12)&31*3600 + int32(uint32(dD)>>6)&gc*60
	ge = 86400
	if 86399 < uint32(a7) {
		goto d1
	}
	gf = a7
d2:
	if a7 < 0 {
		goto d3
	}
	dE = gf
d4:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = dE
	gg = dE
	gh = gd
d5:
	kN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gi = gg + gh
	if gi < 0 {
		goto d6
	}
	gj = base.B2i32(86399 < uint32(gi))
d7:
	dF = kN + gj
	goto dU
d0:
	kL = *(*int32)(unsafe.Add(a, uint32(E)+28))
	kM = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gg = kM
	gh = kL
	goto d5
d1:
	gf = a7 - ge
	goto d2
d3:
	dE = a7 + ge
	goto d4
d6:
	gj = -1
	goto d7
dV:
	m.StepsLeft = b - 1
	rt = Fn360(m, E)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		goto dZ
	}
	iV = rt
	goto dW
dX:
	gl = 4
	m.StepsLeft = b - 1
	Fn361(m, dF, iV, ar+12, ar+8, ar+gl)
	a = m.M
	b = m.StepsLeft
	kR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = kS | gl
	kT = *(*int32)(unsafe.Add(a, uint32(E)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = kT&131071 | kU<<22 | kV<<17
	goto r
dY:
	m.G0 = ar + 16
	goto s
at:
	k8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = k8
	cg = c + 192
	goto au
av:
	gm = 1
	m.StepsLeft = b - 1
	la = Fn6978(m, a6, 45, gm, cg)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == gm {
		d = s
		e = u
		f = cg
		g = a6
		h = c
		i = a4
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 5
		goto a
	}
	ah = la
	goto aw
ax:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = gn
	a8 = gn & 128
	goto ay
az:
	if a8 != 0 {
		dM = ch
		dN = a8
		dO = A
		dP = B
		dQ = C
		fr = z
		goto aE
	}
	gp = ch & 1
	if gp != 0 {
		dR = gp
		dS = a8
		a9 = A
		ba = B
		bb = C
		aY = z
		goto j
	}
	le = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	gr = int32(uint32(gq) >> 22)
	gs = int32(uint32(gq) >> 17)
	dG = gs
	dH = gr
	aG = gs & 31
	S = gr & 15
	aL = le
	goto aA
aB:
	m.StepsLeft = b - 1
	ru = Fn360(m, s)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		d = s
		e = u
		f = ah
		g = dG
		h = c
		i = dH
		j = x
		k = ap
		l = aG
		n = S
		o = aL
		q = z
		p = 6
		goto a
	}
	bV = ru
	goto aC
aD:
	dI = c + 204
	gt = c + 200
	li = base.B2i32(S < 3)
	ai = aL - li
	if base.F64_eq(bV, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d8
	}
	if S < 3 {
		goto d9
	}
	dK = S
ea:
	lm = base.I32_div_s(dK*979-2919, int32(32))
	gz = ai * 1461
	gA = 2
	if ai < 0 {
		goto eb
	}
	gB = int32(uint32(gz) >> (uint(gA) % 32))
ec:
	if ai < 0 {
		goto ed
	}
	lo = base.I32_div_u_s(ai, int32(100))
	dL = lo
ee:
	gD = aG + lm + gB - dL + dL>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(gD), bV) != 0 {
		goto ef
	}
	gG = gD
	gH = 1
eg:
	*(*int32)(unsafe.Add(a, uint32(gt))) = gH
	*(*int32)(unsafe.Add(a, uint32(dI))) = gG
eh:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(s)))
	gI = lq | 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gI
	dR = gI
	dS = dI
	a9 = aG
	ba = S
	bb = aL
	aY = bV
	goto j
d8:
	if S < 3 {
		goto ei
	}
	gu = S
ej:
	lj = base.I32_div_s(gu*979-2919, int32(32))
	gv = ai * 1461
	gw = 2
	if ai < 0 {
		goto ek
	}
	gx = int32(uint32(gv) >> (uint(gw) % 32))
el:
	if ai < 0 {
		goto em
	}
	ll = base.I32_div_u_s(ai, int32(100))
	dJ = ll
en:
	*(*int32)(unsafe.Add(a, uint32(dI))) = aG + lj + gx - dJ + dJ>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(gt))) = 1
	goto eh
ei:
	gu = S + 12
	goto ej
ek:
	gx = gv >> (uint(gw) % 32)
	goto el
em:
	gy = -1
	lk = base.I32_div_u_s(ai^gy, int32(100))
	dJ = lk ^ gy
	goto en
d9:
	dK = S + 12
	goto ea
eb:
	gB = gz >> (uint(gA) % 32)
	goto ec
ed:
	gC = -1
	ln = base.I32_div_u_s(ai^gC, int32(100))
	dL = ln ^ gC
	goto ee
ef:
	gE = 0
	if S < 3 {
		goto eo
	}
	gF = gE
ep:
	gG = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aL+gF+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(dK+1), float64(30.6001)))), base.F64_convert_i32_s(aG)), float64(-1524)))
	gH = gE
	goto eg
eo:
	gF = -1
	goto ep
aF:
	m.StepsLeft = b - 1
	Fn365(m, s)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		d = s
		e = u
		f = ah
		g = dM
		h = c
		i = dN
		j = x
		k = ap
		l = dO
		n = dP
		o = dQ
		q = fr
		p = 7
		goto a
	}
	goto aG
aH:
	lu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(u)))
	ci = gJ
	bc = gJ & 128
	bd = lu
	goto aI
aJ:
	if bc != 0 {
		dZ = ci
		d0 = bc
		d1 = a9
		d2 = ba
		d3 = bb
		fs = aY
		goto aO
	}
	gK = ci & 1
	if gK != 0 {
		d4 = gK
		d5 = bc
		d6 = a9
		d7 = ba
		d8 = bb
		Q = aY
		goto k
	}
	lw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+20))
	gM = int32(uint32(gL) >> 22)
	gN = int32(uint32(gL) >> 17)
	dT = gN
	dU = gM
	aH = gN & 31
	T = gM & 15
	aM = lw
	goto aK
aL:
	m.StepsLeft = b - 1
	rv = Fn360(m, u)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		d = s
		e = u
		f = ah
		g = dT
		h = c
		i = dU
		j = x
		k = bd
		l = aH
		n = T
		o = aM
		q = aY
		p = 8
		goto a
	}
	bW = rv
	goto aM
aN:
	dV = c + 204
	gO = c + 200
	lA = base.B2i32(T < 3)
	aj = aM - lA
	if base.F64_eq(bW, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto eq
	}
	if T < 3 {
		goto er
	}
	dX = T
es:
	lE = base.I32_div_s(dX*979-2919, int32(32))
	gU = aj * 1461
	gV = 2
	if aj < 0 {
		goto et
	}
	gW = int32(uint32(gU) >> (uint(gV) % 32))
eu:
	if aj < 0 {
		goto ev
	}
	lG = base.I32_div_u_s(aj, int32(100))
	dY = lG
ew:
	gY = aH + lE + gW - dY + dY>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(gY), bW) != 0 {
		goto ex
	}
	g1 = gY
	g2 = 1
ey:
	*(*int32)(unsafe.Add(a, uint32(gO))) = g2
	*(*int32)(unsafe.Add(a, uint32(dV))) = g1
ez:
	lH = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(u)))
	g3 = lI | 1
	*(*int32)(unsafe.Add(a, uint32(u))) = g3
	d4 = g3
	d5 = dV
	d6 = aH
	d7 = T
	d8 = aM
	Q = bW
	goto k
eq:
	if T < 3 {
		goto eA
	}
	gP = T
eB:
	lB = base.I32_div_s(gP*979-2919, int32(32))
	gQ = aj * 1461
	gR = 2
	if aj < 0 {
		goto eC
	}
	gS = int32(uint32(gQ) >> (uint(gR) % 32))
eD:
	if aj < 0 {
		goto eE
	}
	lD = base.I32_div_u_s(aj, int32(100))
	dW = lD
eF:
	*(*int32)(unsafe.Add(a, uint32(dV))) = aH + lB + gS - dW + dW>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(gO))) = 1
	goto ez
eA:
	gP = T + 12
	goto eB
eC:
	gS = gQ >> (uint(gR) % 32)
	goto eD
eE:
	gT = -1
	lC = base.I32_div_u_s(aj^gT, int32(100))
	dW = lC ^ gT
	goto eF
er:
	dX = T + 12
	goto es
et:
	gW = gU >> (uint(gV) % 32)
	goto eu
ev:
	gX = -1
	lF = base.I32_div_u_s(aj^gX, int32(100))
	dY = lF ^ gX
	goto ew
ex:
	gZ = 0
	if T < 3 {
		goto eG
	}
	g0 = gZ
eH:
	g1 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aM+g0+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(dX+1), float64(30.6001)))), base.F64_convert_i32_s(aH)), float64(-1524)))
	g2 = gZ
	goto ey
eG:
	g0 = -1
	goto eH
aP:
	m.StepsLeft = b - 1
	Fn365(m, u)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		d = s
		e = u
		f = ah
		g = dZ
		h = c
		i = d0
		j = x
		k = bd
		l = d1
		n = d2
		o = d3
		q = fs
		p = 9
		goto a
	}
	goto aQ
aR:
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g5 = 0
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if be&128 == g5 {
		goto eI
	}
	if be&2 != 0 {
		goto eJ
	}
	g6 = be | 2
	*(*int32)(unsafe.Add(a, uint32(s))) = g6
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	g7 = 63
	lN = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bf = d9&g7 - lN + int32(uint32(d9)>>12)&31*3600 + int32(uint32(d9)>>6)&g7*60
	g8 = 86400
	if 86399 < uint32(bf) {
		goto eK
	}
	g9 = bf
eL:
	if bf < 0 {
		goto eM
	}
	ea = g9
eN:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ea
	eb = ea
	cj = g6
t:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg&128 == 0 {
		ee = cj
		ck = bg
		cl = g5
		goto u
	}
	if bg&2 != 0 {
		goto eO
	}
	ha = bg | 2
	*(*int32)(unsafe.Add(a, uint32(u))) = ha
	ec = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hb = 63
	lP = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bh = ec&hb - lP + int32(uint32(ec)>>12)&31*3600 + int32(uint32(ec)>>6)&hb*60
	hc = 86400
	if 86399 < uint32(bh) {
		goto eP
	}
	hd = bh
eQ:
	if bh < 0 {
		goto eR
	}
	ed = hd
eS:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ed
	lQ = *(*int32)(unsafe.Add(a, uint32(s)))
	ee = lQ
	ck = ha
	cl = ed
u:
	he = 1
	if ee&128 != 0 {
		goto eT
	}
	hf = he
eU:
	if ck&128 != 0 {
		goto eV
	}
	ef = he
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ef
	cm = 45
	cn = c + 176
	as = eb - cl
	co = hf
	cp = ck
	au = bd - g4
	av = ef
	U = cl
	V = g4
	goto aS
eI:
	eb = 0
	cj = be
	goto t
eJ:
	lM = *(*int32)(unsafe.Add(a, uint32(s)+24))
	eb = lM
	cj = be
	goto t
eK:
	g9 = bf - g8
	goto eL
eM:
	ea = bf + g8
	goto eN
eO:
	lO = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ee = cj
	ck = bg
	cl = lO
	goto u
eP:
	hd = bh - hc
	goto eQ
eR:
	ed = bh + hc
	goto eS
eT:
	lR = *(*int32)(unsafe.Add(a, uint32(s)+32))
	hf = lR
	goto eU
eV:
	lS = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ef = lS
	goto eW
aT:
	hg = 1
	m.StepsLeft = b - 1
	lU = Fn6978(m, co, 45, hg, cn)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == hg {
		d = cm
		e = cn
		f = ah
		g = as
		h = c
		i = co
		j = cp
		k = au
		l = av
		n = U
		o = V
		q = Q
		p = 10
		goto a
	}
	y = lU
	goto aU
aV:
	cq = co
	goto aW
aX:
	if cq != 0 {
		goto eX
	}
	hh = cm
	eg = 213447717
eY:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 3
	cr = hh
	cs = c + 160
	eh = eg
	ei = eg + au
	goto aY
eX:
	lY = base.B2i32(uint32(au) < 213447717)
	if uint32(au) < 213447717 {
		hk = lY
		ak = ah
		aN = cq
		aw = cp
		bi = au
		goto a1
	}
	hh = 43
	eg = -213447717
	goto eY
aZ:
	hi = 1
	m.StepsLeft = b - 1
	l2 = Fn6978(m, ah, cr, hi, cs)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == hi {
		d = cr
		e = y
		f = ah
		g = as
		h = c
		i = cs
		j = eh
		k = ei
		l = av
		n = U
		o = V
		q = Q
		p = 11
		goto a
	}
	hj = l2
	goto a0
a2:
	if as < 0 {
		goto eZ
	}
	if uint32(as) < 86400 {
		ej = as
		ek = bi
		goto v
	}
	ej = as - 86400
	ek = bi + 1
v:
	el = base.B2i32(y&1 == 0)
	al = ej
	am = ek
	goto a3
eZ:
	ej = as + 86400
	ek = bi - 1
	goto v
a4:
	if el != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
		ct = c + 144
		goto a5
	}
	hl = base.B2i32(0 <= y)
	if 0 <= y {
		hp = hl
		cx = aN
		cy = av
		goto bd
	}
	eO = hl
	eP = y
	eQ = ak
	eR = al
	eS = aN
	eT = aw
	eU = am
	eV = av
	eW = U
	eX = V
	fv = Q
	goto m
a6:
	hm = 1
	m.StepsLeft = b - 1
	l7 = Fn6978(m, y, 60, hm, ct)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == hm {
		d = ct
		e = y
		f = ak
		g = al
		h = c
		i = aN
		j = aw
		k = am
		l = av
		n = U
		o = V
		q = Q
		p = 12
		goto a
	}
	cu = l7
	goto a7
a8:
	if cu != 0 {
		eO = cu
		eP = y
		eQ = ak
		eR = al
		eS = aN
		eT = aw
		eU = am
		eV = av
		eW = U
		eX = V
		fv = Q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 2000000001
	ma = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = 1
	cv = c + 128
	aO = ma
	goto a9
ba:
	hn = 1
	m.StepsLeft = b - 1
	mc = Fn6978(m, y, aO, hn, cv)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == hn {
		d = bj
		e = y
		f = ak
		g = al
		h = c
		i = cv
		j = aw
		k = am
		l = aO
		n = U
		o = V
		q = Q
		p = 13
		goto a
	}
	cw = mc
	goto bb
bc:
	ho = base.B2i32(cw == 0)
	if cw == 0 {
		eZ = bj
		v = y
		H = ak
		ae = al
		I = r
		t = c
		ay = ho
		J = aw
		F = am
		az = aO
		K = U
		L = V
		N = Q
		goto o
	}
	cQ = bj
	bM = y
	cR = ak
	cS = al
	cT = r
	aT = c
	cU = ho
	bN = 45
	cV = am
	cW = aO
	cX = U
	cY = V
	dp = Q
	goto n
be:
	mg = base.B2i32(uint32(y) < 2000000000)
	if uint32(y) < 2000000000 {
		eZ = mg
		v = y
		H = ak
		ae = al
		I = r
		t = c
		ay = cx
		J = aw
		F = am
		az = cy
		K = U
		L = V
		N = Q
		goto o
	}
	cQ = 1
	bM = y
	cR = ak
	cS = al
	cT = r
	aT = c
	cU = cx
	bN = 45
	cV = am
	cW = cy
	cX = U
	cY = V
	dp = Q
	goto n
bg:
	em = hq
	goto bh
bi:
	if em != 0 {
		goto w
	}
	if W&3 != 0 {
		goto w
	}
	mj = *(*int32)(unsafe.Add(a, uint32(W)))
	eo = mj & 31
e0:
	an = eo - 4
	bk = eo
	goto bj
w:
	en = base.I32_rotl(W, int32(31))
	if uint32(en) <= 5 {
		goto e1
	}
e2:
	eo = W&1 | 20
	goto e0
e1:
	hs = int32(1) << (uint(en) % 32) & 43
	if hs != 0 {
		bo = at
		aP = W
		eC = hs
		bp = en
		bY = aB
		goto l
	}
	goto e2
bk:
	switch an {
	case 0:
		bn = at
		cE = W
		cF = bk
		goto bv
	default:
		bo = at
		aP = W
		eC = an
		bp = bk
		bY = aB
		goto l
	case 6, 11:
		aQ = at
		bq = W
		br = an
		hQ = bk
		bZ = aB
		goto bI
	case 17:
	}
	ht = W >> 1
	cz = base.B2i32(ht == -1073741824)
	aI = 0 - ht
	goto bl
bm:
	if cz != 0 {
		bl = at
		eq = cz
		goto bq
	}
	hu = 1
	cA = aI<<(uint(hu)%32) | hu
	goto bn
bo:
	m.StepsLeft = b - 1
	mn = Fn279(m, at, cA)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		d = at
		e = cA
		f = an
		g = aI
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = aB
		p = 14
		goto a
	}
	ep = mn
	goto bp
br:
	er = 0
	mr = m.G1
	if mr == 2 {
		goto e3
	}
	bm = aI
	hv = er
	hw = er
e4:
	mz = m.G1
	if mz == 2 {
		goto e5
	}
	hx = er
e6:
	mG = m.G1
	if mG == 0 {
		goto e7
	}
	cB = hv
	cC = hw
e8:
	mI = m.G1
	hz = 0
	if base.B2i32(mI == hz)|base.B2i32(hx == hz) != 0 {
		goto e9
	}
	aJ = cB
fa:
	mL = m.G1
	if mL == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mW = m.G1
	if mW == 1 {
		d = bl
		e = eq
		f = an
		g = aI
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = aB
		p = 15
		goto a
	}
	cD = hD
	goto bs
e3:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 12
	mv = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(es)))
	mx = *(*int32)(unsafe.Add(a, uint32(es)+4))
	my = *(*int32)(unsafe.Add(a, uint32(es)+8))
	bm = mw
	hv = mx
	hw = my
	goto e4
fc:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = 0
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bm
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = cC
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 12
	hD = 0
	goto x
e5:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	hx = mF
	goto e6
e7:
	hy = bm >> 31
	mH = *(*int32)(unsafe.Add(a, _consts[2]))
	cB = mH
	cC = hy ^ bm - hy
	goto e8
e9:
	et = 1
	m.StepsLeft = b - 1
	mJ = Fn1604(m, cB, et, et)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == et {
		goto fc
	}
	aJ = mJ
	goto fa
fb:
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eu&16384 != 0 {
		goto fd
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = cC
	hB = eu
	hC = 1
fe:
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = hC
	if bm < 0 {
		goto ff
	}
fg:
	hD = aJ
	goto x
fd:
	hA = eu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	hB = hA
	hC = cC
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hB & -8193
	goto fg
bt:
	m.StepsLeft = b - 1
	mY = Fn279(m, bl, cD)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		d = bl
		e = cD
		f = an
		g = aI
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = aB
		p = 16
		goto a
	}
	ew = mY
	goto bu
bw:
	rw = *(*float64)(unsafe.Add(a, uint32(cE+12)))
	bX = base.F64_neg(rw)
	goto bx
by:
	cG = 0
	m3 = m.G1
	if m3 == 2 {
		goto fh
	}
	ft = bX
	hE = cG
	hF = cG
	hG = cG
fi:
	nb = m.G1
	if nb == 2 {
		goto fj
	}
	ex = cG
fk:
	ni = m.G1
	if ni == 0 {
		goto fl
	}
	cI = hE
	cJ = hF
	ez = hG
fm:
	nl = m.G1
	hI = 0
	if base.B2i32(nl == hI)|base.B2i32(ex == hI) != 0 {
		goto fn
	}
	ax = cI
fo:
	no = m.G1
	if no == 0 {
		goto fp
	}
	eA = cJ
fq:
	np = m.G1
	if np == 0 {
		goto fr
	}
fs:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(ex == 1) != 0 {
		goto ft
	}
c:
	nt = m.G1
	if nt == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nD = m.G1
	if nD == 1 {
		d = bn
		e = cE
		f = an
		g = cF
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bX
		p = 17
		goto a
	}
	cL = hN
	goto bz
fh:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 20
	m7 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(m7)))
	rx = *(*float64)(unsafe.Add(a, uint32(cH)))
	m8 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	na = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	ft = rx
	hE = na
	hF = m8
	hG = m9
	goto fi
z:
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = hM
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 4
	nz = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*float64)(unsafe.Add(a, uint32(cK))) = ft
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = hK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = hL
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = ez
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 20
	hN = 0
	goto y
fj:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ex = nh
	goto fk
fl:
	nj = m.G0
	ey = nj - 16
	m.G0 = ey
	hH = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = hH
	nk = *(*int32)(unsafe.Add(a, _consts[4]))
	cI = hH
	cJ = nk
	ez = ey
	goto fm
fn:
	m.StepsLeft = b - 1
	nm = Fn2814(m, cI, cJ, 4, 20)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		hK = cI
		hL = cJ
		hM = 0
		goto z
	}
	ax = nm
	goto fo
fp:
	*(*float64)(unsafe.Add(a, uint32(ax+12))) = ft
	eA = base.B2i32(ax == 0)
	goto fq
fr:
	if eA != 0 {
		goto c
	}
	if ax&3 != 0 {
		goto c
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if nq&8 != 0 {
		goto c
	}
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn6784(m, ax)
	a = m.M
	b = m.StepsLeft
	hJ = 1
	ns = m.G1
	if ns == hJ {
		hK = ax
		hL = eA
		hM = hJ
		goto z
	}
	goto c
fu:
	m.G0 = ez + 16
	hN = ax
	goto y
bA:
	m.StepsLeft = b - 1
	nF = Fn279(m, bn, cL)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		d = bn
		e = cL
		f = an
		g = cF
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bX
		p = 18
		goto a
	}
	eB = nF
	goto bB
bC:
	nJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cM = nJ
	goto bD
bE:
	m.StepsLeft = b - 1
	nL = Fn4428(m, aP, cM)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		d = bo
		e = aP
		f = cM
		g = bp
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bY
		p = 19
		goto a
	}
	cN = nL
	goto bF
bG:
	hO = base.B2i32(cN == 0)
	if cN == 0 {
		hT = bo
		eF = aP
		eG = hO
		eH = bp
		eI = X
		eJ = Y
		eK = Z
		eL = aa
		eM = ab
		eN = ac
		fu = bY
		goto bZ
	}
	hP = hO
	goto bH
bJ:
	nP = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = nP
	goto bK
bL:
	hR = nQ
	goto bM
bN:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(r == 20) != 0 {
		goto fv
	}
	eD = bs
fw:
	nU = m.G1
	if nU == 0 {
		goto fx
	}
fy:
	bt = eD
	goto bO
fv:
	m.StepsLeft = b - 1
	nS = Fn6292(m, 16911355, 2)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		d = aQ
		e = bq
		f = br
		g = bs
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bZ
		p = 20
		goto a
	}
	eD = nS
	goto fw
fx:
	*(*int32)(unsafe.Add(a, _consts[6])) = eD
	goto fy
bP:
	hS = 0
	m.StepsLeft = b - 1
	nW = Fn6978(m, bq, bt, hS, hS)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		d = aQ
		e = bq
		f = br
		g = bt
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bZ
		p = 21
		goto a
	}
	cO = nW
	goto bQ
bR:
	m.StepsLeft = b - 1
	nZ = Fn279(m, aQ, cO)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		d = aQ
		e = cO
		f = br
		g = bt
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bZ
		p = 22
		goto a
	}
	eE = nZ
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2372(m, aR, 16855314)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		d = aR
		e = bu
		f = bv
		g = bw
		h = c
		i = bx
		j = by
		k = bz
		l = bA
		n = bB
		o = bC
		q = b0
		p = 23
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn2372(m, aS, 16855314)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		d = bD
		e = aS
		f = bE
		g = bF
		h = c
		i = bG
		j = bH
		k = bI
		l = bJ
		n = bK
		o = bL
		q = b1
		p = 24
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	n9 = *(*int32)(unsafe.Add(a, _consts[7]))
	cP = n9
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn2345(m, cP, 16885833, 0)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		d = cP
		e = eF
		f = eG
		g = eH
		h = c
		i = eI
		j = eJ
		k = eK
		l = eL
		n = eM
		o = eN
		q = fu
		p = 25
		goto a
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	hU = -1
	hV = 43
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aT)+112)) = 2000000001
	cZ = aT + 112
	eY = cQ + cS
	goto b8
b9:
	hW = 1
	m.StepsLeft = b - 1
	og = Fn6978(m, bM, bN, hW, cZ)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == hW {
		d = cZ
		e = bM
		f = cR
		g = eY
		h = aT
		i = cU
		j = bN
		k = cV
		l = cW
		n = cX
		o = cY
		q = dp
		p = 26
		goto a
	}
	hX = og
	goto ca
cb:
	e0 = eZ
	goto cc
cd:
	if e0 != 0 {
		goto A
	}
	if H&3 != 0 {
		goto A
	}
	ok = *(*int32)(unsafe.Add(a, uint32(H)))
	h0 = ok & 31
fz:
	h1 = h0 - 10
	switch h1 {
	case 0:
		c3 = h1
		bP = ay
		bQ = az
		goto g
	default:
	case 5:
		goto fA
	case 11:
		goto fB
	}
fC:
	h4 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+96)) = h4
	om = *(*int32)(unsafe.Add(a, _consts[8]))
	c0 = h4
	c1 = t + 96
	bO = om
	goto ce
fA:
	h3 = 1
	ol = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if ol != 1 {
		c3 = h3
		bP = ay
		bQ = az
		goto g
	}
	aA = h3
	O = ay
	P = az
	goto f
fB:
	h2 = 1
	if 2 <= uint32(H) {
		c3 = h2
		bP = ay
		bQ = az
		goto g
	}
	aA = h2
	O = ay
	P = az
	goto f
A:
	hY = base.I32_rotl(H, int32(31))
	if int32(1)<<(uint(hY)%32)&43 != 0 {
		goto fD
	}
	hZ = 0
fE:
	if hZ != 0 {
		goto fC
	}
	h0 = H&1 | 20
	goto fz
fD:
	hZ = base.B2i32(uint32(hY) <= 5)
	goto fE
cf:
	h5 = 1
	m.StepsLeft = b - 1
	oo = Fn6978(m, H, bO, h5, c1)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == h5 {
		d = c0
		e = v
		f = H
		g = ae
		h = t
		i = c1
		j = J
		k = F
		l = bO
		n = K
		o = L
		q = N
		p = 27
		goto a
	}
	c2 = oo
	goto cg
ch:
	h6 = oq
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 426895435
	c4 = t + 80
	goto ck
cl:
	h7 = 1
	m.StepsLeft = b - 1
	ot = Fn6978(m, H, 42, h7, c4)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == h7 {
		d = c4
		e = v
		f = H
		g = ae
		h = t
		i = bP
		j = J
		k = F
		l = bQ
		n = K
		o = L
		q = N
		p = 28
		goto a
	}
	h8 = ot
	goto cm
cn:
	c5 = H
	goto co
cp:
	if c5 != 0 {
		aU = aA
		ij = c5
		goto cx
	}
	h9 = 1
	c6 = F<<(uint(h9)%32) | h9
	goto cq
cr:
	ia = 0
	oy = m.G1
	if oy == 2 {
		goto fF
	}
	c7 = c6
	e2 = 3
	ib = ia
fG:
	oG = m.G1
	if oG == 2 {
		goto fH
	}
	ic = ia
fI:
	oN = m.G1
	if oN == 0 {
		goto fJ
	}
	e3 = ib
fK:
	oP = m.G1
	id = 0
	if base.B2i32(oP == id)|base.B2i32(ic == id) != 0 {
		goto fL
	}
	ie = c7
fM:
	oS = m.G1
	if oS == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o2 = m.G1
	if o2 == 1 {
		d = aA
		e = v
		f = c6
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 29
		goto a
	}
	e5 = ig
	goto cs
fF:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 12
	oC = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(e1)))
	oE = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	c7 = oD
	e2 = oE
	ib = oF
	goto fG
fO:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = c7
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = e3
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	ig = 0
	goto B
fH:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	ic = oM
	goto fI
fJ:
	oO = *(*int32)(unsafe.Add(a, _consts[9]))
	e3 = oO
	goto fK
fL:
	m.StepsLeft = b - 1
	oQ = Fn5224(m, e3, c7, e2)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		goto fO
	}
	ie = oQ
	goto fM
fN:
	ig = ie
	goto B
ct:
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = e5
	c8 = t - -64
	goto cu
cv:
	ih = 1
	m.StepsLeft = b - 1
	o5 = Fn6978(m, aA, 43, ih, c8)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == ih {
		d = aA
		e = v
		f = c8
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 30
		goto a
	}
	ii = o5
	goto cw
cy:
	c9 = ij
	goto cz
cA:
	if c9 != 0 {
		af = aU
		it = c9
		goto cI
	}
	ik = 1
	da = ae<<(uint(ik)%32) | ik
	goto cB
cC:
	il = 0
	pa = m.G1
	if pa == 2 {
		goto fP
	}
	db = da
	e7 = 172801
	im = il
fQ:
	pi = m.G1
	if pi == 2 {
		goto fR
	}
	in = il
fS:
	pp = m.G1
	if pp == 0 {
		goto fT
	}
	e8 = im
fU:
	pr = m.G1
	io = 0
	if base.B2i32(pr == io)|base.B2i32(in == io) != 0 {
		goto fV
	}
	ip = db
fW:
	pu = m.G1
	if pu == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	pE = m.G1
	if pE == 1 {
		d = aU
		e = v
		f = da
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 31
		goto a
	}
	fa = iq
	goto cD
fP:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 12
	pe = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = *(*int32)(unsafe.Add(a, uint32(e6)))
	pg = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	db = pf
	e7 = pg
	im = ph
	goto fQ
fY:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = 0
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = db
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = e8
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 12
	iq = 0
	goto C
fR:
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl - 4
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	in = po
	goto fS
fT:
	pq = *(*int32)(unsafe.Add(a, _consts[9]))
	e8 = pq
	goto fU
fV:
	m.StepsLeft = b - 1
	ps = Fn5224(m, e8, db, e7)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		goto fY
	}
	ip = ps
	goto fW
fX:
	iq = ip
	goto C
cE:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = fa
	dc = t + 48
	goto cF
cG:
	ir = 1
	m.StepsLeft = b - 1
	pH = Fn6978(m, aU, 43, ir, dc)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == ir {
		d = aU
		e = v
		f = dc
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 32
		goto a
	}
	is = pH
	goto cH
cJ:
	fb = it
	goto cK
cL:
	if fb != 0 {
		goto D
	}
	if v&3 != 0 {
		goto D
	}
	pL = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = pL & 31
fZ:
	iw = aK - 10
	switch iw {
	case 0:
		df = iw
		aV = aK
		goto i
	default:
	case 5:
		goto f0
	case 11:
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 1
	pM = *(*int32)(unsafe.Add(a, _consts[8]))
	dd = t + 32
	bR = pM
	goto cM
f0:
	iy = *(*int32)(unsafe.Add(a, uint32(v+12)))
	iz = base.B2i32(iy != 1)
	if iy != 1 {
		df = iz
		aV = aK
		goto i
	}
	ao = af
	dl = v
	dm = iz
	dn = aK
	goto h
f1:
	ix = base.B2i32(2 <= uint32(v))
	if 2 <= uint32(v) {
		df = ix
		aV = aK
		goto i
	}
	ao = af
	dl = v
	dm = ix
	dn = aK
	goto h
D:
	iu = base.I32_rotl(v, int32(31))
	if int32(1)<<(uint(iu)%32)&43 != 0 {
		goto f3
	}
	iv = 0
f4:
	if iv != 0 {
		goto f2
	}
	aK = v&1 | 20
	goto fZ
f3:
	iv = base.B2i32(uint32(iu) <= 5)
	goto f4
cN:
	iA = 1
	m.StepsLeft = b - 1
	pO = Fn6978(m, v, bR, iA, dd)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == iA {
		d = af
		e = v
		f = dd
		g = bR
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 33
		goto a
	}
	de = pO
	goto cO
cP:
	iB = pQ
	goto cQ
cR:
	dg = df
	goto cS
cT:
	if dg != 0 {
		bT = v
		fh = dg
		goto cY
	}
	pT = *(*int32)(unsafe.Add(a, _consts[10]))
	bS = pT
	goto cU
cV:
	iC = 0
	pV = m.G1
	if pV == 2 {
		goto f5
	}
	dh = v
	fd = bS
	iD = iC
f6:
	p3 = m.G1
	if p3 == 2 {
		goto f7
	}
	iE = iC
f8:
	qa = m.G1
	if qa == 0 {
		goto f9
	}
	fe = iD
ga:
	qc = m.G1
	iF = 0
	if base.B2i32(qc == iF)|base.B2i32(iE == iF) != 0 {
		goto gb
	}
	iG = dh
gc:
	qf = m.G1
	if qf == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	qp = m.G1
	if qp == 1 {
		d = af
		e = v
		f = bS
		g = aV
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 34
		goto a
	}
	fg = iH
	goto cW
f5:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 12
	pZ = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	p1 = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	dh = p0
	fd = p1
	iD = p2
	goto f6
ge:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = 0
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = dh
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = fe
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 12
	iH = 0
	goto E
f7:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	iE = p9
	goto f8
f9:
	qb = *(*int32)(unsafe.Add(a, _consts[9]))
	fe = qb
	goto ga
gb:
	m.StepsLeft = b - 1
	qd = Fn5224(m, fe, dh, fd)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		goto ge
	}
	iG = qd
	goto gc
gd:
	iH = iG
	goto E
cZ:
	qs = *(*int32)(unsafe.Add(a, _consts[11]))
	bU = qs
	goto c0
c1:
	iI = qt
	goto c2
c3:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(I == 35) != 0 {
		goto gf
	}
	fi = bU
gg:
	qx = m.G1
	if qx == 0 {
		goto gh
	}
gi:
	di = fi
	goto c4
gf:
	m.StepsLeft = b - 1
	qv = Fn6292(m, 16824192, 3)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		d = af
		e = bT
		f = fh
		g = bU
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 35
		goto a
	}
	fi = qv
	goto gg
gh:
	*(*int32)(unsafe.Add(a, _consts[11])) = fi
	goto gi
c5:
	qz = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = qz
	dj = t + 16
	goto c6
c7:
	iJ = 1
	m.StepsLeft = b - 1
	qB = Fn6978(m, bT, di, iJ, dj)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == iJ {
		d = af
		e = bT
		f = dj
		g = di
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 36
		goto a
	}
	iK = qB
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	goto da
db:
	iL = 1
	m.StepsLeft = b - 1
	qF = Fn6978(m, af, 43, iL, t)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == iL {
		d = af
		e = dk
		f = fj
		g = fk
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 37
		goto a
	}
	iM = qF
	goto dc
dd:
	if ao == 0 {
		goto F
	}
	if ao&3 != 0 {
		goto F
	}
	qI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if qI&31 == 15 {
		aW = ao
		aX = t
		goto b
	}
F:
	goto de
df:
	iN = 0
	qK = m.G1
	if qK == 2 {
		goto gj
	}
	do = ao
	fm = 3
	iO = iN
gk:
	qS = m.G1
	if qS == 2 {
		goto gl
	}
	iP = iN
gm:
	qZ = m.G1
	if qZ == 0 {
		goto gn
	}
	fn = iO
gp:
	q1 = m.G1
	iQ = 0
	if base.B2i32(q1 == iQ)|base.B2i32(iP == iQ) != 0 {
		goto gq
	}
	iR = do
gr:
	q4 = m.G1
	if q4 == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	re = m.G1
	if re == 1 {
		d = ao
		e = dl
		f = dm
		g = dn
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 38
		goto a
	}
	iT = iS
	goto dg
gj:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 12
	qO = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(fl)))
	qQ = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	do = qP
	fm = qQ
	iO = qR
	goto gk
gt:
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = 0
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 4
	ra = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = do
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(fo)+8)) = fn
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 12
	iS = 0
	goto G
gl:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 4
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	iP = qY
	goto gm
gn:
	q0 = *(*int32)(unsafe.Add(a, _consts[9]))
	fn = q0
	goto gp
gq:
	m.StepsLeft = b - 1
	q2 = Fn5224(m, fn, do, fm)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		goto gt
	}
	iR = q2
	goto gr
gs:
	iS = iR
	goto G
dh:
	m.G0 = aX + 208
	m.StepsLeft = b
	return aW
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, iP, iQ, iR, iS, iT, J, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, i7, i8, i9, c, az, e, gB, gC, gD, dP, ci, dQ int32
	var cj, dR, dS, dT, ck, dU, dV, ja, jb, jc, jd, je, jf, jg, f, jh int32
	var ji, gE, gF, cl, d, cm, jj, cn, jk, bu, dW, jl, dX, bv, jm, dY int32
	var bw, jn, dZ, bx, gG, jo, d0, a5, gH, jp, gI, d1, co, jq, a6, gJ int32
	var aA, ag, gK, F, V, W, B, E, D, y, z, G, A, C, jr, js int32
	var gL, gM, jt, ju, jv, jw, jx, d2, jy, jz, R, gN, jA, jB, jC, jD int32
	var jE, jF, jG, a7, jH, d3, jI, jJ, gO, gP, d4, jK, gQ, jL, jM, gR int32
	var jN, jO, a8, jP, jQ, gS, jR, jS, jT, jU, jV, jW, jX, jY, jZ, gT int32
	var j0, j1, gU, j2, by, bz, j3, j4, j5, j6, j7, j8, d5, j9, ka, kb int32
	var kc, kd, gV, gW, gX, gY, d6, d7, ke, bA, kf, kg, kh, ki, kj, bB int32
	var kk, kl, km, kn, ko, bC, a9, gZ, g0, d8, kp, kq, kr, ks, kt, ku int32
	var kv, cp, kw, kx, g1, ky, kz, d9, aG, kA, cq, kB, g2, kC, kD, cr int32
	var kE, kF, cs, kG, kH, g3, kI, ea, kJ, kK, kL, eb, ec, ed, kM, g4 int32
	var kN, kO, kP, ee, ef, eg, eh, ei, kQ, kR, kS, kT, kU, kV, bD, kW int32
	var kX, kY, g5, kZ, k0, ct, k1, cu, k2, k3, k4, cv, k5, k6, bE, k7 int32
	var k8, k9, la, lb, bF, lc, ld, le, lf, lg, bG, ba, g6, g7, ej, lh int32
	var li, lj, lk, ll, lm, ln, cw, lo, lp, g8, lq, lr, ek, aH, ls, cx int32
	var lt, g9, lu, lv, cy, lw, lx, cz, ly, lz, ha, lA, el, lB, lC, lD int32
	var em, en, eo, lE, hb, lF, lG, lH, ep, eq, er, es, et, lI, lJ, lK int32
	var lL, lM, lN, bH, lO, lP, lQ, lR, hc, lS, lT, cA, lU, lV, lW, cB int32
	var lX, lY, cC, lZ, l3, l4, bb, hd, l5, bI, l6, l7, l8, l9, he, aP int32
	var ma, hf, eu, ak, mb, mc, hg, hh, hi, hj, bc, hk, hl, hm, hn, ho int32
	var md, cD, bd, me, hp, mf, mg, cE, mh, hq, bJ, be, mi, ev, hr, bK int32
	var aI, X, ah, mj, mk, cF, ml, mm, mn, cG, mo, mp, cH, mq, mr, ms int32
	var bf, hs, mt, cI, mu, mv, mw, mx, ht, aQ, my, hu, O, ew, mz, mA int32
	var hv, hw, aR, hx, hy, hz, hA, mB, cJ, bg, mC, hB, mD, mE, cK, mF int32
	var hC, bh, bi, mG, hD, hE, hF, bL, aJ, aB, S, T, K, mH, mI, cL int32
	var mJ, mK, mL, cM, mM, mN, cN, mO, mP, mQ, bj, hG, mR, cO, mS, mT int32
	var mU, mV, hH, aK, mW, hI, P, ex, mX, mY, hJ, hK, hL, hM, bk, hN int32
	var hO, hP, hQ, hR, mZ, cP, bM, m0, hS, m1, m2, cQ, m3, hT, cR, cS int32
	var m4, hU, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, m5 int32
	var m6, m7, hV, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, m8 int32
	var m9, c6, c7, na, nb, nc, hW, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, nd, ne, c8, nf, ng, nh, hX, hY, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, ni, nj, c9, da, nk, nl, nm, hZ int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, nn, no, db int32
	var np, nq, nr, h0, h1, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, ns, nt, dc, dd, nu, nv, nw, h2, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, nx, ny, de, nz, nA, nB, fL, h3, fM, fN int32
	var fO, h4, fP, h5, h6, fQ, h7, fR, fS, fT, nC, h8, fU, df, dg, dh int32
	var di, bN, bO, dj, dk, dl, dm, dn, bP, do, dp, nD, h9, ia, ib, ai int32
	var aj, Y, L, fV, bl, Z, aa, aL, ab, bm, au, ac, ad, nE, nF, dq int32
	var nG, nH, nI, fW, nJ, dr, nK, ds, nL, nM, nN, av, nO, ic, fX, H int32
	var nP, nQ, fY, id, aS, fZ, ie, ig, ih, nR, dt, bQ, bn, nS, ii, nT int32
	var nU, bR, nV, ij, du, dv, nW, ik, f0, f1, f2, f3, f4, nX, nY, dw int32
	var dx, nZ, n0, n1, aT, bS, aU, aC, aV, aW, aX, n2, n3, n4, dy, f5 int32
	var n5, n6, n7, bT, al, bo, bU, bp, ao, ap, n8, aq, n9, bV, aD, oa int32
	var dz, aY, ob, oc, il, dA, f6, f7, f8, f9, ga, od, im, oe, of, in int32
	var og, io, ip, iq, gb, I, gc, dB, dC, aw, aM, ax, ay, dD, bW, dE int32
	var aN, aO, oh, dF, dG, oi, oj, ok, ir, is, gd, ol, om, ge, gf, am int32
	var aZ, dH, a0, a1, on, gg, oo, op, oq, or, os, bX, ot, ou, ov, ow int32
	var ox, gh, gi, dI, it, iu, oy, oz, oA, oB, oC, oD, oE, iv, oF, oG int32
	var gj, iw, oH, oI, oJ, gk, gl, oK, ix, oL, oM, iy, oN, oO, oP, oQ int32
	var oR, oS, oT, bY, oU, oV, oW, iz, oX, an, oY, iA, oZ, o0, gm, iB int32
	var o1, o2, o3, a2, ar, bq, a3, br, o4, o5, o6, o7, gn, gp, o8, o9 int32
	var iC, iD, iE, iF, iG, iH, iI, pa, dJ, pb, iJ, pc, pd, dK, pe, iK int32
	var bZ, pf, pg, ph, iL, dL, b0, pi, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, pj, pk, gq, pl, pm, pn, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, po, pp, pq int32
	var pr, ps, pt, N, pu, pv, pw int32
	var px, dM, aE, py, a4, pz, pA, gr, gs, pB, gt, gu, iM, pC, cg, bs float64
	var as, iN, bt, at, pD, ae, U, dN, gv, gw, gx, gy, gz, gA, iO, dO float64
	var af, aF, ch, x float64
	_, _ = kN, lF
	Q = 0
	iP = m.G1
	if iP == 2 {
		goto I
	}
	c = l0
	az = l1
	e = l2
	gB = Q
	gC = Q
	gD = Q
	dP = Q
	ci = Q
	dQ = Q
	cj = Q
	dR = Q
	dS = Q
	dT = Q
	ck = Q
	dU = Q
	dV = Q
	dM = float64(0)
J:
	ja = m.G1
	if ja == 2 {
		goto K
	}
	f = Q
L:
	jh = m.G1
	if jh == 0 {
		goto M
	}
	cl = gB
	d = gC
	cm = gD
N:
	jj = m.G1
	if jj == 0 {
		goto O
	}
	aA = az
	ag = cl
	gK = Q
	F = cm
	V = dP
	W = ci
	B = dQ
	E = cj
	D = dR
	y = dS
	z = dT
	G = ck
	A = dU
	C = dV
	aE = dM
P:
	jr = m.G1
	if jr == 0 {
		goto Q
	}
R:
	js = m.G1
	gL = 0
	if base.B2i32(js == gL)|base.B2i32(f == gL) != 0 {
		goto S
	}
	as = aE
T:
	kd = m.G1
	if kd == 0 {
		goto U
	}
	d7 = aA
V:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(f == 1) != 0 {
		goto W
	}
X:
	k0 = m.G1
	if k0 != 0 {
		goto Y
	}
	iN = float64(2.299161e+06)
Z:
	ct = d7
	bt = iN
l:
	k1 = m.G1
	if k1 != 0 {
		goto aa
	}
	cu = d + 168
ab:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	cv = cu
ad:
	k5 = m.G1
	if k5 == 0 {
		goto ae
	}
af:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 3) != 0 {
		goto ag
	}
t:
	hc = cv
	at = bt
ah:
	lS = m.G1
	if lS == 0 {
		goto ai
	}
	cA = hc
aj:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(f == 4) != 0 {
		goto ak
	}
	cB = cA
al:
	lX = m.G1
	if lX == 0 {
		goto am
	}
	cC = cB
an:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(f == 5) != 0 {
		goto ao
	}
	bb = cC
ap:
	hd = 1
	l5 = m.G1
	if l5 != 0 {
		goto aq
	}
	bI = base.B2i32(bb&hd == 0)
ar:
	l6 = m.G1
	if bI|l6 == 0 {
		aP = bb >> (uint(hd) % 32)
		goto as
	}
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(f == 6) != 0 {
		goto at
	}
	he = V
au:
	aP = he
as:
	ma = m.G1
	if ma == 0 {
		goto av
	}
	eu = bb
	ak = W
aw:
	mb = m.G1
	if mb == 0 {
		goto ax
	}
	cD = eu
	bd = bI
ay:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(f == 7) != 0 {
		goto az
	}
	cE = cD
aA:
	mh = m.G1
	if mh == 0 {
		goto aB
	}
	bJ = cE
	be = bd
d:
	mi = m.G1
	if mi == 0 {
		goto aC
	}
	hr = bJ
aD:
	bK = hr
	aI = be
	X = aP
	ah = ak
	ae = at
e:
	mj = m.G1
	if mj == 0 {
		goto aE
	}
	cF = bK
aF:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(f == 8) != 0 {
		goto aG
	}
	cG = cF
aH:
	mo = m.G1
	if mo == 0 {
		goto aI
	}
	cH = cG
aJ:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(f == 9) != 0 {
		goto aK
	}
	bf = cH
aL:
	hs = 1
	mt = m.G1
	if mt != 0 {
		goto aM
	}
	cI = base.B2i32(bf&hs == 0)
aN:
	mu = m.G1
	if cI|mu == 0 {
		aQ = bf >> (uint(hs) % 32)
		goto aO
	}
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	ht = G
aQ:
	aQ = ht
aO:
	my = m.G1
	if my == 0 {
		goto aR
	}
	O = bf
	ew = cI
aS:
	mz = m.G1
	if mz == 0 {
		goto aT
	}
	cJ = ew
	bg = F
aU:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(f == 11) != 0 {
		goto aV
	}
	cK = cJ
aW:
	mF = m.G1
	if mF == 0 {
		goto aX
	}
	bh = cK
	bi = bg
f:
	mG = m.G1
	if mG == 0 {
		goto aY
	}
	hE = O
	hF = ah
aZ:
	bL = hE
	aJ = bh
	aB = bi
	S = X
	T = hF
	K = aQ
	U = ae
g:
	mH = m.G1
	if mH == 0 {
		goto a0
	}
	cL = bL
a1:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(f == 12) != 0 {
		goto a2
	}
	cM = cL
a3:
	mM = m.G1
	if mM == 0 {
		goto a4
	}
	cN = cM
a5:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(f == 13) != 0 {
		goto a6
	}
	bj = cN
a7:
	hG = 1
	mR = m.G1
	if mR != 0 {
		goto a8
	}
	cO = base.B2i32(bj&hG == 0)
a9:
	mS = m.G1
	if cO|mS == 0 {
		aK = bj >> (uint(hG) % 32)
		goto ba
	}
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(f == 14) != 0 {
		goto bb
	}
	hH = aB
bc:
	aK = hH
ba:
	mW = m.G1
	if mW == 0 {
		goto bd
	}
	P = bj
	ex = cO
be:
	mX = m.G1
	if mX == 0 {
		goto bf
	}
	cP = ex
	bM = E
bg:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(f == 15) != 0 {
		goto bh
	}
	cQ = cP
bi:
	m3 = m.G1
	if cQ != 0 {
		goto bj
	}
	hT = 1
bk:
	if hT == 0 {
		df = c
		dg = P
		dh = cQ
		di = aK
		bN = S
		bO = T
		dj = B
		dk = bM
		dl = D
		dm = y
		dn = z
		bP = K
		do = A
		dp = C
		dO = U
		goto m
	}
	cR = cQ
	cS = bM
n:
	m4 = m.G1
	if m4 == 0 {
		goto bl
	}
	cT = P
	cU = cR
	cV = aK
	cW = S
	cX = T
	cY = B
	cZ = cS
	c0 = D
	c1 = y
	c2 = z
	c3 = K
	c4 = A
	c5 = C
	dN = U
u:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(f == 16) != 0 {
		goto bm
	}
bn:
	m7 = m.G1
	if m7 == 0 {
		goto bo
	}
	hV = cT
	ey = cU
	ez = cV
	eA = cW
	eB = cX
	eC = cY
	eD = cZ
	eE = c0
	eF = c1
	eG = c2
	eH = c3
	eI = c4
	eJ = c5
	gv = dN
bp:
	m8 = m.G1
	if m8 == 0 {
		goto bq
	}
	c6 = c
	c7 = hV
br:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(f == 17) != 0 {
		goto bs
	}
bt:
	nc = m.G1
	if nc == 0 {
		goto bu
	}
	hW = c6
	eK = c7
	eL = ey
	eM = ez
	eN = eA
	eO = eB
	eP = eC
	eQ = eD
	eR = eE
	eS = eF
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	gw = gv
bv:
	nd = m.G1
	if nd == 0 {
		goto bw
	}
	c8 = hW
bx:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(f == 18) != 0 {
		goto by
	}
bz:
	nh = m.G1
	if nh == 0 {
		goto bA
	}
	hX = c8
	hY = eK
	eX = eL
	eY = eM
	eZ = eN
	e0 = eO
	e1 = eP
	e2 = eQ
	e3 = eR
	e4 = eS
	e5 = eT
	e6 = eU
	e7 = eV
	e8 = eW
	gx = gw
bB:
	ni = m.G1
	if ni == 0 {
		goto bC
	}
	c9 = hX
	da = hY
bD:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
bF:
	nm = m.G1
	if nm == 0 {
		goto bG
	}
	hZ = c9
	e9 = da
	fa = eX
	fb = eY
	fc = eZ
	fd = e0
	fe = e1
	ff = e2
	fg = e3
	fh = e4
	fi = e5
	fj = e6
	fk = e7
	fl = e8
	gy = gx
bH:
	nn = m.G1
	if nn == 0 {
		goto bI
	}
	db = hZ
bJ:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(f == 20) != 0 {
		goto bK
	}
bL:
	nr = m.G1
	if nr == 0 {
		goto bM
	}
	h0 = db
	h1 = e9
	fm = fa
	fn = fb
	fo = fc
	fp = fd
	fq = fe
	fr = ff
	fs = fg
	ft = fh
	fu = fi
	fv = fj
	fw = fk
	fx = fl
	gz = gy
bN:
	ns = m.G1
	if ns == 0 {
		goto bO
	}
	dc = h0
	dd = h1
bP:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(f == 21) != 0 {
		goto bQ
	}
bR:
	nw = m.G1
	if nw == 0 {
		goto bS
	}
	h2 = dc
	fy = dd
	fz = fm
	fA = fn
	fB = fo
	fC = fp
	fD = fq
	fE = fr
	fF = fs
	fG = ft
	fH = fu
	fI = fv
	fJ = fw
	fK = fx
	gA = gz
bT:
	nx = m.G1
	if nx == 0 {
		goto bU
	}
	de = h2
bV:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 22) != 0 {
		goto bW
	}
bX:
	nB = m.G1
	if nB == 0 {
		goto bY
	}
	fL = de
	h3 = fy
	fM = fz
	fN = fA
	fO = fB
	h4 = fC
	fP = fD
	h5 = fE
	h6 = fF
	fQ = fG
	h7 = fH
	fR = fI
	fS = fJ
	fT = fK
	iO = gA
bZ:
	nC = m.G1
	if nC == 0 {
		goto b0
	}
	df = fL
	dg = h3
	dh = fM
	di = fN
	bN = fO
	bO = h4
	dj = fP
	dk = h5
	dl = h6
	dm = fQ
	dn = h7
	bP = fR
	do = fS
	dp = fT
	dO = iO
m:
	nD = m.G1
	if nD == 0 {
		goto b1
	}
	h9 = dg
	ia = dh
	ib = dk
b2:
	ai = df
	aj = h9
	Y = ia
	L = di
	fV = bN
	bl = bO
	Z = dj
	aa = ib
	aL = dl
	ab = dm
	bm = dn
	au = bP
	ac = do
	ad = dp
	af = dO
v:
	nE = m.G1
	if nE == 0 {
		goto b3
	}
	dq = fV
b4:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(f == 23) != 0 {
		goto b5
	}
	fW = dq
b6:
	nJ = m.G1
	if nJ != 0 {
		goto b7
	}
	dr = base.B2i32(fW&-3 == 0)
b8:
	nK = m.G1
	if nK == 0 {
		goto b9
	}
	ds = dr
ca:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(f == 24) != 0 {
		goto cb
	}
	av = bm
cc:
	nO = m.G1
	if nO == 0 {
		goto cd
	}
	fX = ds
	H = bl
ce:
	nP = m.G1
	if nP == 0 {
		goto cf
	}
	dt = fX
	bQ = aL
	bn = au
cg:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(f == 25) != 0 {
		goto ch
	}
	bR = dt
ci:
	nV = m.G1
	if nV == 0 {
		goto cj
	}
	ij = bR
	du = bQ
	dv = bn
ck:
	nW = m.G1
	if nW == 0 {
		goto cl
	}
	f0 = ij
	f1 = H
	f2 = du
	f3 = av
	f4 = dv
cm:
	nX = m.G1
	if nX == 0 {
		goto cn
	}
	dw = ai
	dx = aj
co:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(f == 26) != 0 {
		goto cp
	}
cq:
	n1 = m.G1
	if n1 == 0 {
		goto cr
	}
	aT = dw
	bS = dx
	aU = f0
	aC = f1
	aV = f2
	aW = f3
	aX = f4
h:
	n2 = m.G1
	if n2 == 0 {
		goto cs
	}
	dy = aT
	f5 = bS
ct:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(f == 27) != 0 {
		goto cu
	}
cv:
	n7 = m.G1
	if n7 == 0 {
		goto cw
	}
	bT = dy
	al = f5
	bo = aU
	bU = aC
	bp = aV
	ao = aW
	ap = aX
i:
	n8 = m.G1
	if n8 == 0 {
		goto cx
	}
	dA = bT
	f6 = Y
	f7 = bo
	f8 = bU
	f9 = aa
	ga = bp
cy:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(f == 28) != 0 {
		goto cz
	}
	in = al
cA:
	og = m.G1
	if og == 0 {
		goto cB
	}
	ip = f8
	iq = ga
cC:
	gb = dA
	I = in
	gc = f6
	dB = L
	dC = f7
	aw = ip
	aM = Z
	ax = f9
	ay = iq
	dD = ab
	bW = ao
	dE = ap
	aN = ac
	aO = ad
	aF = af
w:
	oh = m.G1
	if oh == 0 {
		goto cD
	}
	dF = gb
	dG = gc
cE:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(f == 29) != 0 {
		goto cF
	}
cG:
	ok = m.G1
	if ok == 0 {
		goto cH
	}
	ge = dF
	gf = dG
	am = dB
	aZ = dC
	dH = dD
	a0 = bW
	a1 = dE
cI:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(f == 30) != 0 {
		goto cJ
	}
	an = gf
cK:
	oY = m.G1
	if oY == 0 {
		goto cL
	}
	ar = ge
	bq = e
	a3 = am
	br = dH
cM:
	o4 = m.G1
	if o4 == 0 {
		goto cN
	}
cO:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(f == 31) != 0 {
		goto cP
	}
o:
	o7 = m.G1
	if o7 == 0 {
		goto cQ
	}
	gp = ar
cR:
	o8 = m.G1
	if o8 == 0 {
		goto cS
	}
	dJ = gp
cT:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(f == 32) != 0 {
		goto cU
	}
	dK = dJ
cV:
	pe = m.G1
	if dK != 0 {
		goto cW
	}
	iK = 1
cX:
	if iK == 0 {
		dL = dK
		b0 = an
		goto p
	}
	bZ = dK
q:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(f == 33) != 0 {
		goto cY
	}
	iL = an
cZ:
	dL = bZ
	b0 = iL
p:
	pi = m.G1
	if pi == 0 {
		goto c0
	}
	b1 = dL
	b2 = I
	b3 = bq
	b4 = b0
	b5 = a3
	b6 = aZ
	b7 = aw
	b8 = aM
	b9 = ax
	ca = ay
	cb = br
	cc = a0
	cd = a1
	ce = aN
	cf = aO
	ch = aF
j:
	pj = m.G1
	if pj == 0 {
		goto c1
	}
	gq = b1
c2:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(f == 34) != 0 {
		goto c3
	}
c4:
	pn = m.G1
	if pn == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 72
	iT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	iV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(J)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	i1 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	i2 = *(*int32)(unsafe.Add(a, uint32(J)+32))
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+36))
	px = *(*float64)(unsafe.Add(a, uint32(J)+40))
	i4 = *(*int32)(unsafe.Add(a, uint32(J)+48))
	i5 = *(*int32)(unsafe.Add(a, uint32(J)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+56))
	i7 = *(*int32)(unsafe.Add(a, uint32(J)+60))
	i8 = *(*int32)(unsafe.Add(a, uint32(J)+64))
	i9 = *(*int32)(unsafe.Add(a, uint32(J)+68))
	c = iU
	az = iV
	e = iW
	gB = iX
	gC = iY
	gD = iZ
	dP = i0
	ci = i1
	dQ = i9
	cj = i2
	dR = i3
	dS = i4
	dT = i5
	ck = i6
	dU = i7
	dV = i8
	dM = px
	goto J
a:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = w
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = q
	*(*float64)(unsafe.Add(a, uint32(N)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = o
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 72
	m.StepsLeft = b
	return 0
K:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	f = jg
	goto L
M:
	ji = m.G0
	gE = ji - 176
	m.G0 = gE
	gF = 0
	cl = base.B2i32(c < gF)
	d = gE
	cm = gF
	goto N
O:
	if cl != 0 {
		cT = az
		cU = cl
		cV = cm
		cW = dP
		cX = ci
		cY = dQ
		cZ = cj
		c0 = dR
		c1 = dS
		c2 = dT
		c3 = ck
		c4 = dU
		c5 = dV
		dN = dM
		goto u
	}
	cn = 2
	if c != 0 {
		goto c6
	}
	bu = cm
	dW = cn
c7:
	if uint32(c) <= uint32(bu) {
		dX = cn
		bv = bu
		goto c8
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bu<<2+az)))
	dX = jl
	bv = bu + 1
c8:
	if uint32(c) <= uint32(bv) {
		goto c9
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bv<<2+az)))
	dY = jm
	bw = bv + 1
da:
	if uint32(c) <= uint32(bw) {
		goto db
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bw<<2+az)))
	dZ = jn
	bx = bw + 1
dc:
	gG = base.B2i32(uint32(bx) < uint32(c))
	if gG == 0 {
		goto dd
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bx<<2+az)))
	d0 = jo
	a5 = bx + 1
de:
	if uint32(c) <= uint32(a5) {
		goto df
	}
	gH = a5 << 2
	jp = *(*int32)(unsafe.Add(a, uint32(gH+az)))
	gI = gH
	d1 = jp
	co = a5 + 1
dg:
	jq = base.B2i32(co != c)
	if co != c {
		cT = jq
		cU = co
		cV = a5
		cW = gI
		cX = ci
		cY = d0
		cZ = cj
		c0 = dW
		c1 = dZ
		c2 = dX
		c3 = ck
		c4 = dY
		c5 = d1
		dN = dM
		goto u
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = a6
	gJ = 1
	aA = c
	ag = a6
	gK = c - gJ
	F = a6
	V = a6
	W = gJ
	B = d0
	E = a6
	D = dW
	y = dZ
	z = dX
	G = a6
	A = dY
	C = d1
	aE = float64(2.299161e+06)
	goto P
c6:
	jk = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = 1
	dW = jk
	goto c7
c9:
	dY = 2
	bw = bv
	goto da
db:
	dZ = cn
	bx = bw
	goto dc
dd:
	d0 = 2
	a5 = bx
	goto de
df:
	gI = gG
	d1 = cn
	co = a5
	goto dg
Q:
	switch gK {
	case 0:
		ai = c
		aj = aA
		Y = ag
		L = F
		fV = V
		bl = W
		Z = B
		aa = E
		aL = D
		ab = y
		bm = z
		au = G
		ac = A
		ad = C
		af = aE
		goto v
	case 1:
		bL = aA
		aJ = ag
		aB = F
		S = V
		T = W
		K = G
		U = aE
		goto g
	case 2:
		bK = aA
		aI = ag
		X = V
		ah = W
		ae = aE
		goto e
	case 3:
		hc = aA
		at = aE
		goto ah
	case 4:
		ct = aA
		bt = aE
		goto l
	case 5:
	default:
		fL = c
		h3 = aA
		fM = ag
		fN = F
		fO = V
		h4 = W
		fP = B
		h5 = E
		h6 = D
		fQ = y
		h7 = z
		fR = G
		fS = A
		fT = C
		iO = aE
		goto bZ
	}
	goto R
S:
	gM = 0
	jt = m.G1
	if jt == 2 {
		goto dh
	}
	R = C
	gN = gM
	a4 = float64(0)
di:
	jA = m.G1
	if jA == 2 {
		goto dj
	}
	a7 = gM
dk:
	jH = m.G1
	if jH != 0 {
		goto dl
	}
	d3 = base.B2i32(R == 0)
dm:
	jI = m.G1
	if jI == 0 {
		goto dn
	}
	d4 = d3
do:
	jK = m.G1
	gQ = 0
	if base.B2i32(jK == gQ)|base.B2i32(a7 == gQ) != 0 {
		goto dp
	}
dq:
	jM = m.G1
	if jM == 0 {
		goto dr
	}
	gR = d4
ds:
	jN = m.G1
	if jN == 0 {
		goto dt
	}
	a8 = gR
du:
	jP = m.G1
	if jP == 0 {
		goto dv
	}
dw:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(a7 == 1) != 0 {
		goto dx
	}
	gr = a4
dy:
	jS = m.G1
	if jS == 0 {
		goto dz
	}
	gs = gr
dA:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a7 == 2) != 0 {
		goto dB
	}
	gt = gs
dC:
	jV = m.G1
	if jV == 0 {
		goto dD
	}
	gu = gt
dE:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(a7 == 3) != 0 {
		goto dF
	}
dG:
	jY = m.G1
	if jY == 0 {
		goto dH
	}
	iM = gu
dI:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(a7 == 4) != 0 {
		goto dJ
	}
	gU = R
dK:
	j2 = m.G1
	if j2 == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	kc = m.G1
	if kc == 1 {
		g = c
		h = aA
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = aE
		w = 0
		goto a
	}
	as = bs
	goto T
dh:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(d2)))
	jz = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	py = *(*float64)(unsafe.Add(a, uint32(d2)+8))
	R = jy
	gN = jz
	a4 = py
	goto di
c:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = bz
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = R
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = by
	*(*float64)(unsafe.Add(a, uint32(d5)+8)) = cg
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 16
	bs = float64(0)
	goto b
dj:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	a7 = jG
	goto dk
dl:
	d3 = gN
	goto dm
dn:
	if d3 == 0 {
		goto dM
	}
dN:
	gO = 0
	gP = base.B2i32(R&1 == gO)
	if gP == gO {
		goto dO
	}
	d4 = gP
	goto do
dM:
	jJ = base.B2i32(R&3 == 0)
	if R&3 == 0 {
		gR = jJ
		goto ds
	}
	goto dN
dO:
	bs = base.F64_convert_i32_s(R >> 1)
	goto b
dp:
	m.StepsLeft = b - 1
	Fn2388(m, R, 16795689)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		by = d4
		cg = a4
		bz = 0
		goto c
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	jO = *(*int32)(unsafe.Add(a, uint32(R)))
	a8 = jO&31 - 4
	goto du
dv:
	switch a8 {
	case 0:
		goto dP
	case 1:
		gu = a4
		goto dE
	default:
		iM = a4
		goto dI
	case 6:
	case 11:
		gs = a4
		goto dA
	}
	goto dw
dP:
	pz = *(*float64)(unsafe.Add(a, uint32(R+12)))
	bs = pz
	goto b
dx:
	m.StepsLeft = b - 1
	pA = Fn1650(m, R)
	a = m.M
	b = m.StepsLeft
	gS = 1
	jR = m.G1
	if jR == gS {
		by = a8
		cg = a4
		bz = gS
		goto c
	}
	gr = pA
	goto dy
dz:
	bs = gr
	goto b
dB:
	m.StepsLeft = b - 1
	pB = Fn4468(m, R)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		by = a8
		cg = gs
		bz = 2
		goto c
	}
	gt = pB
	goto dC
dD:
	bs = gt
	goto b
dF:
	m.StepsLeft = b - 1
	Fn2388(m, R, 16795689)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		by = a8
		cg = gu
		bz = 3
		goto c
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	gT = 4
	m.StepsLeft = b - 1
	j0 = Fn4447(m, R, gT, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		by = a8
		cg = iM
		bz = gT
		goto c
	}
	gU = j0
	goto dK
dL:
	pC = *(*float64)(unsafe.Add(a, uint32(gU+12)))
	bs = pC
	goto b
U:
	gV = base.F64_ne(as, as)
	if gV != 0 {
		d6 = gV
		goto x
	}
	gW = base.F64_eq(base.F64_abs(as), math.Float64frombits(uint64(0x7ff0000000000000)))
	if gW != 0 {
		ct = gW
		bt = as
		goto l
	}
	gX = base.F64_lt(as, float64(2.298874e+06))
	if gX != 0 {
		d6 = gX
		goto x
	}
	gY = base.B2i32(base.F64_gt(as, float64(2.426355e+06)) == 0)
	if base.F64_gt(as, float64(2.426355e+06)) == 0 {
		ct = gY
		bt = as
		goto l
	}
	d6 = gY
x:
	d7 = d6
	goto V
W:
	bA = 0
	kf = m.G1
	if kf == 2 {
		goto dQ
	}
	bC = 16878822
	a9 = bA
	gZ = bA
	g0 = bA
	d8 = bA
dR:
	kp = m.G1
	if kp == 2 {
		goto dS
	}
	cp = bA
dT:
	kw = m.G1
	if kw == 0 {
		goto dU
	}
	d9 = gZ
	aG = g0
dV:
	kA = m.G1
	if kA == 0 {
		goto dW
	}
	cq = d9
dX:
	kB = m.G1
	g2 = 0
	if base.B2i32(kB == g2)|base.B2i32(cp == g2) != 0 {
		goto dY
	}
	cr = cq
dZ:
	kE = m.G1
	if kE == 0 {
		goto d0
	}
	cs = d8
d1:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(cp == 1) != 0 {
		goto d2
	}
	ea = a9
d3:
	kJ = m.G1
	if kJ == 0 {
		goto d4
	}
	eb = bC
	ec = ea
	ed = cr
d5:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(cp == 2) != 0 {
		goto d6
	}
y:
	kP = m.G1
	if kP == 0 {
		goto d7
	}
z:
	g5 = 1
	kZ = m.G1
	if kZ == g5 {
		g = c
		h = d7
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = as
		w = g5
		goto a
	}
	goto X
dQ:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 20
	kj = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(bB)))
	kl = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	km = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = kk
	a9 = ko
	gZ = kl
	g0 = km
	d8 = kn
	goto dR
r:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = ei
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ee
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = eh
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 20
	goto z
dS:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	cp = kv
	goto dT
dU:
	kx = m.G0
	g1 = kx - 16
	m.G0 = g1
	m.StepsLeft = b - 1
	ky = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	d9 = base.B2i32(kz&-3 == 0)
	aG = g1
	goto dV
dW:
	if d9 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a9
	cq = aG + 8
	goto dX
dY:
	m.StepsLeft = b - 1
	kC = Fn7181(m, cq)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		ee = bC
		ef = a9
		eg = cq
		eh = d8
		ei = 0
		goto r
	}
	cr = kC
	goto dZ
d0:
	kF = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	cs = kF
	goto d1
d2:
	m.StepsLeft = b - 1
	kH = Fn2352(m, 0, cr, cs, bC, a9)
	a = m.M
	b = m.StepsLeft
	g3 = 1
	kI = m.G1
	if kI == g3 {
		ee = bC
		ef = a9
		eg = cr
		eh = cs
		ei = g3
		goto r
	}
	ea = kH
	goto d3
d4:
	kK = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = ea
	kL = *(*int32)(unsafe.Add(a, _consts[13]))
	eb = kK
	ec = kL
	ed = aG + 12
	goto d5
d6:
	g4 = 1
	m.StepsLeft = b - 1
	kN = Fn7065(m, eb, ec, g4, ed)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == g4 {
		ee = eb
		ef = ec
		eg = ed
		eh = cs
		ei = 2
		goto r
	}
	goto y
d7:
	m.G0 = aG + 16
	goto z
Y:
	iN = as
	goto Z
aa:
	cu = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	k3 = Fn375(m, B, cu)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = c
		h = cu
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = bt
		w = 2
		goto a
	}
	cv = k3
	goto ad
ae:
	if cv != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	goto af
ag:
	bE = 0
	k7 = m.G1
	if k7 == 2 {
		goto d8
	}
	bG = 16878877
	ba = bE
	g6 = bE
	g7 = bE
	ej = bE
d9:
	lh = m.G1
	if lh == 2 {
		goto ea
	}
	cw = bE
eb:
	lo = m.G1
	if lo == 0 {
		goto ec
	}
	ek = g6
	aH = g7
ed:
	ls = m.G1
	if ls == 0 {
		goto ee
	}
	cx = ek
ef:
	lt = m.G1
	g9 = 0
	if base.B2i32(lt == g9)|base.B2i32(cw == g9) != 0 {
		goto eg
	}
	cy = cx
eh:
	lw = m.G1
	if lw == 0 {
		goto ei
	}
	cz = ej
ej:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(cw == 1) != 0 {
		goto ek
	}
	el = ba
el:
	lB = m.G1
	if lB == 0 {
		goto em
	}
	em = bG
	en = el
	eo = cy
en:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(cw == 2) != 0 {
		goto eo
	}
A:
	lH = m.G1
	if lH == 0 {
		goto ep
	}
B:
	lR = m.G1
	if lR == 1 {
		g = c
		h = cv
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = bt
		w = 3
		goto a
	}
	goto t
d8:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 20
	lb = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bF)))
	ld = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	le = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	lg = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = lc
	ba = lg
	g6 = ld
	g7 = le
	ej = lf
	goto d9
s:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = et
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ep
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = es
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 20
	goto B
ea:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	cw = ln
	goto eb
ec:
	lp = m.G0
	g8 = lp - 16
	m.G0 = g8
	m.StepsLeft = b - 1
	lq = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ek = base.B2i32(lr&-3 == 0)
	aH = g8
	goto ed
ee:
	if ek != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ba
	cx = aH + 8
	goto ef
eg:
	m.StepsLeft = b - 1
	lu = Fn7181(m, cx)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		ep = bG
		eq = ba
		er = cx
		es = ej
		et = 0
		goto s
	}
	cy = lu
	goto eh
ei:
	lx = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	cz = lx
	goto ej
ek:
	m.StepsLeft = b - 1
	lz = Fn2352(m, 0, cy, cz, bG, ba)
	a = m.M
	b = m.StepsLeft
	ha = 1
	lA = m.G1
	if lA == ha {
		ep = bG
		eq = ba
		er = cy
		es = cz
		et = ha
		goto s
	}
	el = lz
	goto el
em:
	lC = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = el
	lD = *(*int32)(unsafe.Add(a, _consts[13]))
	em = lC
	en = lD
	eo = aH + 12
	goto en
eo:
	hb = 1
	m.StepsLeft = b - 1
	lF = Fn7065(m, em, en, hb, eo)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == hb {
		ep = em
		eq = en
		er = eo
		es = cz
		et = 2
		goto s
	}
	goto A
ep:
	m.G0 = aH + 16
	goto B
ai:
	lT = *(*int32)(unsafe.Add(a, _consts[5]))
	cA = lT
	goto aj
ak:
	m.StepsLeft = b - 1
	lV = Fn4428(m, y, cA)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		g = c
		h = cA
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 4
		goto a
	}
	cB = lV
	goto al
am:
	lY = base.B2i32(cB&-3 == 0)
	if cB&-3 == 0 {
		hV = lY
		ey = ag
		ez = F
		eA = V
		eB = W
		eC = B
		eD = E
		eE = D
		eF = y
		eG = z
		eH = G
		eI = A
		eJ = C
		gv = at
		goto bp
	}
	cC = d + 172
	goto an
ao:
	m.StepsLeft = b - 1
	l3 = Fn376(m, y, cC)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		g = c
		h = cC
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 5
		goto a
	}
	bb = l3
	goto ap
aq:
	bI = ag
	goto ar
at:
	m.StepsLeft = b - 1
	l8 = Fn4254(m, bb)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		g = c
		h = bb
		i = e
		j = bI
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 6
		goto a
	}
	he = l8
	goto au
av:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+172))
	eu = base.B2i32(hf == 0)
	ak = hf
	goto aw
ax:
	if eu != 0 {
		goto C
	}
	if ak&3 != 0 {
		goto C
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ak)))
	bc = bI
	hk = mc & 31
eq:
	hl = hk - 10
	switch hl {
	case 0:
		bJ = hl
		be = bc
		goto d
	default:
	case 5:
		goto er
	case 11:
		goto es
	}
et:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 1
	md = *(*int32)(unsafe.Add(a, _consts[8]))
	cD = md
	bd = d + 144
	goto ay
er:
	hn = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	ho = base.B2i32(hn != 1)
	if hn != 1 {
		bJ = ho
		be = bc
		goto d
	}
	bK = ho
	aI = bc
	X = aP
	ah = 1
	ae = at
	goto e
es:
	hm = base.B2i32(2 <= uint32(ak))
	if 2 <= uint32(ak) {
		bJ = hm
		be = bc
		goto d
	}
	bK = hm
	aI = bc
	X = aP
	ah = 1
	ae = at
	goto e
C:
	hg = base.I32_rotl(ak, int32(31))
	hh = base.B2i32(5 < uint32(hg))
	hi = 1
	if hi<<(uint(hg)%32)&43 != 0 {
		goto eu
	}
	hj = hi
ev:
	if hj == 0 {
		goto et
	}
	bc = hh
	hk = ak&1 | 20
	goto eq
eu:
	hj = hh
	goto ev
az:
	hp = 1
	m.StepsLeft = b - 1
	mf = Fn6978(m, ak, cD, hp, bd)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == hp {
		g = c
		h = cD
		i = e
		j = bd
		k = F
		l = aP
		n = ak
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 7
		goto a
	}
	cE = mf
	goto aA
aB:
	hq = base.B2i32(cE == 0)
	if cE == 0 {
		bJ = hq
		be = bd
		goto d
	}
	bK = hq
	aI = bd
	X = aP
	ah = 1
	ae = at
	goto e
aC:
	pD = *(*float64)(unsafe.Add(a, _consts[14]))
	ev = base.F64_lt(pD, base.F64_convert_i32_u(c))
	if ev != 0 {
		hW = c
		eK = ev
		eL = be
		eM = F
		eN = aP
		eO = ak
		eP = B
		eQ = E
		eR = D
		eS = y
		eT = z
		eU = G
		eV = A
		eW = C
		gw = at
		goto bv
	}
	hr = ev
	goto aD
aE:
	mk = *(*int32)(unsafe.Add(a, _consts[5]))
	cF = mk
	goto aF
aG:
	m.StepsLeft = b - 1
	mm = Fn4428(m, A, cF)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		g = c
		h = cF
		i = e
		j = aI
		k = F
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = ae
		w = 8
		goto a
	}
	cG = mm
	goto aH
aI:
	mp = base.B2i32(cG&-3 == 0)
	if cG&-3 == 0 {
		hX = c
		hY = mp
		eX = aI
		eY = F
		eZ = X
		e0 = ah
		e1 = B
		e2 = E
		e3 = D
		e4 = y
		e5 = z
		e6 = G
		e7 = A
		e8 = C
		gx = ae
		goto bB
	}
	cH = d + 172
	goto aJ
aK:
	m.StepsLeft = b - 1
	mr = Fn377(m, A, cH)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		g = c
		h = cH
		i = e
		j = aI
		k = F
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = ae
		w = 9
		goto a
	}
	bf = mr
	goto aL
aM:
	cI = aI
	goto aN
aP:
	m.StepsLeft = b - 1
	mw = Fn4254(m, bf)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		g = c
		h = bf
		i = e
		j = cI
		k = F
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = ae
		w = 10
		goto a
	}
	ht = mw
	goto aQ
aR:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+172))
	O = hu
	ew = base.B2i32(hu == 0)
	goto aS
aT:
	if ew != 0 {
		goto D
	}
	if O&3 != 0 {
		goto D
	}
	mA = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = mA & 31
ew:
	hx = aR - 10
	switch hx {
	case 0:
		bh = hx
		bi = aR
		goto f
	default:
	case 5:
		goto ex
	case 11:
		goto ey
	}
ez:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 1
	mB = *(*int32)(unsafe.Add(a, _consts[8]))
	cJ = mB
	bg = d + 128
	goto aU
ex:
	hz = *(*int32)(unsafe.Add(a, uint32(O+12)))
	hA = base.B2i32(hz != 1)
	if hz != 1 {
		bh = hA
		bi = aR
		goto f
	}
	bL = O
	aJ = hA
	aB = aR
	S = X
	T = ah
	K = aQ
	U = ae
	goto g
ey:
	hy = base.B2i32(2 <= uint32(O))
	if 2 <= uint32(O) {
		bh = hy
		bi = aR
		goto f
	}
	bL = O
	aJ = hy
	aB = aR
	S = X
	T = ah
	K = aQ
	U = ae
	goto g
D:
	hv = base.I32_rotl(O, int32(31))
	if int32(1)<<(uint(hv)%32)&43 != 0 {
		goto eA
	}
	hw = 0
eB:
	if hw != 0 {
		goto ez
	}
	aR = O&1 | 20
	goto ew
eA:
	hw = base.B2i32(uint32(hv) <= 5)
	goto eB
aV:
	hB = 1
	m.StepsLeft = b - 1
	mD = Fn6978(m, O, cJ, hB, bg)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == hB {
		g = c
		h = O
		i = e
		j = cJ
		k = bg
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = aQ
		u = A
		v = C
		x = ae
		w = 11
		goto a
	}
	cK = mD
	goto aW
aX:
	hC = base.B2i32(cK == 0)
	if cK == 0 {
		bh = hC
		bi = bg
		goto f
	}
	bL = O
	aJ = hC
	aB = bg
	S = X
	T = ah
	K = aQ
	U = ae
	goto g
aY:
	hD = base.B2i32(4 <= uint32(c))
	if 4 <= uint32(c) {
		hZ = c
		e9 = hD
		fa = bh
		fb = bi
		fc = X
		fd = O
		fe = B
		ff = E
		fg = D
		fh = y
		fi = z
		fj = aQ
		fk = A
		fl = C
		gy = ae
		goto bH
	}
	hE = hD
	hF = O
	goto aZ
a0:
	mI = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = mI
	goto a1
a2:
	m.StepsLeft = b - 1
	mK = Fn4428(m, z, cL)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		g = c
		h = cL
		i = e
		j = aJ
		k = aB
		l = S
		n = T
		o = B
		p = E
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 12
		goto a
	}
	cM = mK
	goto a3
a4:
	mN = base.B2i32(cM&-3 == 0)
	if cM&-3 == 0 {
		h0 = c
		h1 = mN
		fm = aJ
		fn = aB
		fo = S
		fp = T
		fq = B
		fr = E
		fs = D
		ft = y
		fu = z
		fv = K
		fw = A
		fx = C
		gz = U
		goto bN
	}
	cN = d + 172
	goto a5
a6:
	m.StepsLeft = b - 1
	mP = Fn378(m, z, cN)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		g = c
		h = cN
		i = e
		j = aJ
		k = aB
		l = S
		n = T
		o = B
		p = E
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 13
		goto a
	}
	bj = mP
	goto a7
a8:
	cO = aJ
	goto a9
bb:
	m.StepsLeft = b - 1
	mU = Fn4254(m, bj)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		g = c
		h = bj
		i = e
		j = cO
		k = aB
		l = S
		n = T
		o = B
		p = E
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 14
		goto a
	}
	hH = mU
	goto bc
bd:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+172))
	P = hI
	ex = base.B2i32(hI == 0)
	goto be
bf:
	if ex != 0 {
		goto E
	}
	if P&3 != 0 {
		goto E
	}
	mY = *(*int32)(unsafe.Add(a, uint32(P)))
	bk = E
	hN = mY & 31
eC:
	hO = hN - 10
	switch hO {
	case 0:
		cR = hO
		cS = bk
		goto n
	default:
	case 5:
		goto eD
	case 11:
		goto eE
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	mZ = *(*int32)(unsafe.Add(a, _consts[8]))
	cP = mZ
	bM = d + 112
	goto bg
eD:
	hQ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	hR = base.B2i32(hQ != 1)
	if hQ != 1 {
		cR = hR
		cS = bk
		goto n
	}
	df = c
	dg = P
	dh = hR
	di = aK
	bN = S
	bO = T
	dj = B
	dk = bk
	dl = D
	dm = y
	dn = z
	bP = K
	do = A
	dp = C
	dO = U
	goto m
eE:
	hP = base.B2i32(uint32(P) < 2)
	if uint32(P) < 2 {
		df = c
		dg = P
		dh = hP
		di = aK
		bN = S
		bO = T
		dj = B
		dk = bk
		dl = D
		dm = y
		dn = z
		bP = K
		do = A
		dp = C
		dO = U
		goto m
	}
	cR = hP
	cS = bk
	goto n
E:
	hJ = base.I32_rotl(P, int32(31))
	hK = base.B2i32(5 < uint32(hJ))
	hL = 1
	if hL<<(uint(hJ)%32)&43 != 0 {
		goto eG
	}
	hM = hL
eH:
	if hM == 0 {
		goto eF
	}
	bk = hK
	hN = P&1 | 20
	goto eC
eG:
	hM = hK
	goto eH
bh:
	hS = 1
	m.StepsLeft = b - 1
	m1 = Fn6978(m, P, cP, hS, bM)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == hS {
		g = c
		h = P
		i = e
		j = cP
		k = aK
		l = S
		n = T
		o = B
		p = bM
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 15
		goto a
	}
	cQ = m1
	goto bi
bj:
	hT = m3
	goto bk
bl:
	hU = base.B2i32(3 <= uint32(c))
	if 3 <= uint32(c) {
		h2 = c
		fy = P
		fz = K
		fA = aK
		fB = hU
		fC = T
		fD = B
		fE = S
		fF = D
		fG = y
		fH = z
		fI = K
		fJ = A
		fK = C
		gA = U
		goto bT
	}
	ai = c
	aj = P
	Y = K
	L = aK
	fV = hU
	bl = T
	Z = B
	aa = S
	aL = D
	ab = y
	bm = z
	au = K
	ac = A
	ad = C
	af = U
	goto v
bm:
	m.StepsLeft = b - 1
	Fn6954(m, c, 0, 6)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		g = c
		h = cT
		i = e
		j = cU
		k = cV
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = c4
		v = c5
		x = dN
		w = 16
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16873131
	m9 = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = m9
	c7 = d + 16
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2345(m, c6, 16939676, c7)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		g = c6
		h = c7
		i = e
		j = ey
		k = ez
		l = eA
		n = eB
		o = eC
		p = eD
		q = eE
		r = eF
		s = eG
		t = eH
		u = eI
		v = eJ
		x = gv
		w = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	ne = *(*int32)(unsafe.Add(a, _consts[15]))
	c8 = ne
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2345(m, c8, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		g = c8
		h = eK
		i = e
		j = eL
		k = eM
		l = eN
		n = eO
		o = eP
		p = eQ
		q = eR
		r = eS
		s = eT
		t = eU
		u = eV
		v = eW
		x = gw
		w = 18
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16852165
	nj = *(*int32)(unsafe.Add(a, _consts[7]))
	c9 = nj
	da = d + 32
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn2345(m, c9, 16939676, da)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = c9
		h = da
		i = e
		j = eX
		k = eY
		l = eZ
		n = e0
		o = e1
		p = e2
		q = e3
		r = e4
		s = e5
		t = e6
		u = e7
		v = e8
		x = gx
		w = 19
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	no = *(*int32)(unsafe.Add(a, _consts[15]))
	db = no
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn2345(m, db, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		g = db
		h = e9
		i = e
		j = fa
		k = fb
		l = fc
		n = fd
		o = fe
		p = ff
		q = fg
		r = fh
		s = fi
		t = fj
		u = fk
		v = fl
		x = gy
		w = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16810770
	nt = *(*int32)(unsafe.Add(a, _consts[7]))
	dc = nt
	dd = d + 48
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2345(m, dc, 16939676, dd)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		g = dc
		h = dd
		i = e
		j = fm
		k = fn
		l = fo
		n = fp
		o = fq
		p = fr
		q = fs
		r = ft
		s = fu
		t = fv
		u = fw
		v = fx
		x = gz
		w = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ny = *(*int32)(unsafe.Add(a, _consts[15]))
	de = ny
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2345(m, de, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		g = de
		h = fy
		i = e
		j = fz
		k = fA
		l = fB
		n = fC
		o = fD
		p = fE
		q = fF
		r = fG
		s = fH
		t = fI
		u = fJ
		v = fK
		x = gA
		w = 22
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	h8 = 1
	fU = 0
	gb = fL
	I = h8
	gc = fM
	dB = fN
	dC = fO
	aw = fU
	aM = fP
	ax = fU
	ay = fU
	dD = fQ
	bW = h8
	dE = fR
	aN = fS
	aO = fT
	aF = float64(2.299161e+06)
	goto w
b1:
	h9 = bO
	ia = bP
	ib = bN
	goto b2
b3:
	nF = *(*int32)(unsafe.Add(a, _consts[5]))
	dq = nF
	goto b4
b5:
	m.StepsLeft = b - 1
	nH = Fn4428(m, aL, dq)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = dq
		n = bl
		o = Z
		p = aa
		q = aL
		r = ab
		s = bm
		t = au
		u = ac
		v = ad
		x = af
		w = 23
		goto a
	}
	fW = nH
	goto b6
b7:
	dr = fW
	goto b8
b9:
	if dr != 0 {
		f0 = dr
		f1 = bl
		f2 = aL
		f3 = bm
		f4 = au
		goto cm
	}
	ds = d + 172
	goto ca
cb:
	m.StepsLeft = b - 1
	nM = Fn347(m, aL, ds)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = ds
		n = bl
		o = Z
		p = aa
		q = aL
		r = ab
		s = bm
		t = au
		u = ac
		v = ad
		x = af
		w = 24
		goto a
	}
	av = nM
	goto cc
cd:
	ic = *(*int32)(unsafe.Add(a, uint32(d)+172))
	fX = base.B2i32(ic == 0)
	H = ic
	goto ce
cf:
	if fX != 0 {
		goto F
	}
	if H&3 != 0 {
		goto F
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = nQ & 31
eI:
	fZ = aS - 10
	switch fZ {
	case 0:
		aT = ai
		bS = aj
		aU = fZ
		aC = H
		aV = aS
		aW = av
		aX = au
		goto h
	default:
		ih = aS
	case 5:
		goto eJ
	case 11:
		ij = fZ
		du = aS
		dv = au
		goto ck
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	nR = *(*int32)(unsafe.Add(a, _consts[8]))
	dt = nR
	bQ = ih
	bn = d + 96
	goto cg
eJ:
	ie = *(*int32)(unsafe.Add(a, uint32(H+12)))
	ig = base.B2i32(ie != 1)
	if ie != 1 {
		aT = ai
		bS = aj
		aU = ig
		aC = H
		aV = aS
		aW = av
		aX = au
		goto h
	}
	bT = ai
	al = aj
	bo = ig
	bU = H
	bp = aS
	ao = av
	ap = au
	goto i
F:
	fY = base.I32_rotl(H, int32(31))
	if int32(1)<<(uint(fY)%32)&43 != 0 {
		goto eL
	}
	id = 0
eM:
	if id != 0 {
		ih = fY
		goto eK
	}
	aS = H&1 | 20
	goto eI
eL:
	id = base.B2i32(uint32(fY) <= 5)
	goto eM
ch:
	ii = 1
	m.StepsLeft = b - 1
	nT = Fn6978(m, H, dt, ii, bn)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == ii {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = dt
		n = H
		o = Z
		p = aa
		q = bQ
		r = ab
		s = av
		t = bn
		u = ac
		v = ad
		x = af
		w = 25
		goto a
	}
	bR = nT
	goto ci
cj:
	if bR != 0 {
		bT = ai
		al = aj
		bo = bR
		bU = H
		bp = bQ
		ao = av
		ap = bn
		goto i
	}
	aT = ai
	bS = aj
	aU = bR
	aC = H
	aV = bQ
	aW = av
	aX = bn
	goto h
cl:
	ik = base.B2i32(2 <= uint32(H))
	if 2 <= uint32(H) {
		aT = ai
		bS = aj
		aU = ik
		aC = H
		aV = du
		aW = av
		aX = dv
		goto h
	}
	bT = ai
	al = aj
	bo = ik
	bU = H
	bp = du
	ao = av
	ap = dv
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 16875221
	nY = *(*int32)(unsafe.Add(a, _consts[7]))
	dw = nY
	dx = d - -64
	goto co
cp:
	m.StepsLeft = b - 1
	Fn2345(m, dw, 16939676, dx)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		g = dw
		h = dx
		i = e
		j = Y
		k = L
		l = f0
		n = f1
		o = Z
		p = aa
		q = f2
		r = ab
		s = f3
		t = f4
		u = ac
		v = ad
		x = af
		w = 26
		goto a
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	n3 = base.B2i32(uint32(aT) < 2)
	if uint32(aT) < 2 {
		bT = n3
		al = aC
		bo = aU
		bU = aC
		bp = aV
		ao = aW
		ap = aX
		goto i
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[15]))
	dy = n4
	f5 = aC
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn2345(m, dy, 16828245, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		g = dy
		h = f5
		i = e
		j = Y
		k = L
		l = aU
		n = aC
		o = Z
		p = aa
		q = aV
		r = ab
		s = aW
		t = aX
		u = ac
		v = ad
		x = af
		w = 27
		goto a
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	if L < 0 {
		goto eN
	}
	aq = L
eO:
	n9 = base.B2i32(24 < uint32(aq))
	if 24 < uint32(aq) {
		b1 = n9
		b2 = al
		b3 = e
		b4 = Y
		b5 = L
		b6 = bo
		b7 = aq
		b8 = Z
		b9 = aa
		ca = bp
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	bV = base.B2i32(Y < 0)
	if Y < 0 {
		goto eP
	}
	aD = Y
eQ:
	oa = base.B2i32(59 < uint32(aD))
	if 59 < uint32(aD) {
		b1 = oa
		b2 = al
		b3 = e
		b4 = Y
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aa
		ca = aD
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	dz = base.B2i32(aa < 0)
	if aa < 0 {
		goto eR
	}
	aY = aa
eS:
	ob = base.B2i32(59 < uint32(aY))
	if 59 < uint32(aY) {
		b1 = ob
		b2 = al
		b3 = e
		b4 = dz
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aY
		ca = aD
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	oc = base.B2i32(aq != 24)
	if aq != 24 {
		gb = oc
		I = al
		gc = dz
		dB = L
		dC = bV
		aw = aq
		aM = Z
		ax = aY
		ay = aD
		dD = ab
		bW = ao
		dE = ap
		aN = ac
		aO = ad
		aF = af
		goto w
	}
	il = aY | aD
	if il != 0 {
		b1 = il
		b2 = al
		b3 = e
		b4 = dz
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aY
		ca = aD
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 3
	dA = d + 80
	f6 = dz
	f7 = bV
	f8 = aq
	f9 = 0
	ga = aD
	goto cy
eN:
	aq = L + 24
	goto eO
eP:
	aD = Y + 60
	goto eQ
eR:
	aY = aa + 60
	goto eS
cz:
	im = 1
	m.StepsLeft = b - 1
	oe = Fn6978(m, al, 43, im, dA)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == im {
		g = dA
		h = al
		i = e
		j = f6
		k = L
		l = f7
		n = f8
		o = Z
		p = f9
		q = ga
		r = ab
		s = ao
		t = ap
		u = ac
		v = ad
		x = af
		w = 28
		goto a
	}
	in = oe
	goto cA
cB:
	io = 0
	ip = io
	iq = io
	goto cC
cD:
	dF = d + 164
	dG = d + 160
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn348(m, bW, dF, dG)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		g = dF
		h = I
		i = e
		j = dG
		k = dB
		l = dC
		n = aw
		o = aM
		p = ax
		q = ay
		r = dD
		s = bW
		t = dE
		u = aN
		v = aO
		x = aF
		w = 29
		goto a
	}
	goto cG
cH:
	ir = aw * 3600
	is = *(*int32)(unsafe.Add(a, uint32(d)+168))
	gd = ir + (ax + ay*60) - is
	ol = *(*int32)(unsafe.Add(a, uint32(d)+164))
	om = *(*int32)(unsafe.Add(a, uint32(d)+160))
	ge = gd
	gf = ir
	am = ol
	aZ = om
	dH = base.B2i32(0 <= gd)
	a0 = is
	a1 = base.B2i32(86399 < uint32(gd))
	goto cI
cJ:
	gg = 0
	oo = m.G1
	if oo == 2 {
		goto eT
	}
	gh = e
	gi = 36
	dI = 17163796
	it = gg
	iu = gg
eU:
	oy = m.G1
	if oy == 2 {
		goto eV
	}
	iv = gg
eW:
	oF = m.G1
	if oF == 0 {
		goto eX
	}
	gk = it
	gl = iu
eY:
	oK = m.G1
	ix = 0
	if base.B2i32(oK == ix)|base.B2i32(iv == ix) != 0 {
		goto eZ
	}
	iy = dI
e0:
	oN = m.G1
	if oN == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oX = m.G1
	if oX == 1 {
		g = ge
		h = I
		i = e
		j = gf
		k = am
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = dH
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 30
		goto a
	}
	an = iz
	goto cK
eT:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 20
	os = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(bX)))
	ou = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	gh = ot
	gi = ou
	dI = ov
	it = ox
	iu = ow
	goto eU
e2:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = 0
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = gh
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = gl
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = gk
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 20
	iz = 0
	goto G
eV:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 4
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	iv = oE
	goto eW
eX:
	oG = m.G0
	gj = oG - 16
	m.G0 = gj
	iw = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = iw
	oH = *(*int32)(unsafe.Add(a, uint32(iw+28)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH+12)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI+328)))
	gk = oJ
	gl = gj
	goto eY
eZ:
	m.StepsLeft = b - 1
	oL = Fn2826(m, gk, gh, gi, dI)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		goto e2
	}
	iy = oL
	goto e0
e1:
	m.G0 = gl + 16
	iz = iy
	goto G
cL:
	iA = an + 20
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if oZ&1 == 0 {
		goto e3
	}
	gm = iA
e4:
	if dH != 0 {
		goto e5
	}
	iB = -1
e6:
	if am == 0 {
		a2 = am
		goto k
	}
	if am&3 != 0 {
		a2 = am
		goto k
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if o1&31 != 15 {
		a2 = am
		goto k
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if o2 != 3 {
		a2 = am
		goto k
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(am+12)))
	a2 = o3
k:
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = a2
	ar = gm
	bq = base.B2i32(a2 == 0)
	a3 = a2
	br = aZ + iB
	goto cM
e3:
	o0 = *(*int32)(unsafe.Add(a, uint32(iA)))
	gm = o0
	goto e4
e5:
	iB = a1
	goto e6
cN:
	if bq != 0 {
		goto o
	}
	if a3&3 != 0 {
		goto o
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn2819(m, an, a3)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		g = ar
		h = I
		i = bq
		j = an
		k = a3
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 31
		goto a
	}
	goto o
cQ:
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = 1
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = gn
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(ar))) = 137
	*(*float32)(unsafe.Add(a, uint32(ar)+12)) = base.F32_demote_f64(aF)
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ax | (ay<<6 | aw<<12)
	gp = base.B2i32(I == gn)
	goto cR
cS:
	if gp != 0 {
		goto H
	}
	if I&3 != 0 {
		goto H
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(I)))
	iE = o9 & 31
e7:
	iF = iE - 10
	switch iF {
	case 0:
		bZ = iF
		goto q
	default:
	case 5:
		goto e8
	case 11:
		goto e9
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	pa = *(*int32)(unsafe.Add(a, _consts[8]))
	dJ = pa
	goto cT
e8:
	iH = *(*int32)(unsafe.Add(a, uint32(I+12)))
	iI = base.B2i32(iH != 1)
	if iH != 1 {
		bZ = iI
		goto q
	}
	dL = iI
	b0 = an
	goto p
e9:
	iG = base.B2i32(2 <= uint32(I))
	if 2 <= uint32(I) {
		bZ = iG
		goto q
	}
	dL = iG
	b0 = an
	goto p
H:
	iC = base.I32_rotl(I, int32(31))
	if int32(1)<<(uint(iC)%32)&43 != 0 {
		goto fb
	}
	iD = 0
fc:
	if iD != 0 {
		goto fa
	}
	iE = I&1 | 20
	goto e7
fb:
	iD = base.B2i32(uint32(iC) <= 5)
	goto fc
cU:
	iJ = 1
	m.StepsLeft = b - 1
	pc = Fn6978(m, I, dJ, iJ, d)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == iJ {
		g = dJ
		h = I
		i = bq
		j = an
		k = a3
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 32
		goto a
	}
	dK = pc
	goto cV
cW:
	iK = pe
	goto cX
cY:
	m.StepsLeft = b - 1
	pg = Fn279(m, an, I)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		g = bZ
		h = I
		i = bq
		j = an
		k = a3
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 33
		goto a
	}
	iL = pg
	goto cZ
c0:
	m.G0 = d + 176
	m.StepsLeft = b
	return b0
c1:
	pk = *(*int32)(unsafe.Add(a, _consts[15]))
	gq = pk
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn2345(m, gq, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		g = gq
		h = b2
		i = b3
		j = b4
		k = b5
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		s = cc
		t = cd
		u = ce
		v = cf
		x = ch
		w = 34
		goto a
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn979(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var df, d, j, k, bs, dg, bt, dh, an, di, bu, dj, dk, dl, ao, dm int32
	var l, c, n, o, dn, do, dp, ap, dq, p, q, dr, bv, r, s, ds int32
	var aq, dt, bw, du, bx, dv, t, u, v, w, x, y, z, dw, ar, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, as int32
	var by, ah, ai, aj, ak, bz, bA, dx, dy, al, bB, at, dz, au, a, bC int32
	var av, am, f, bD, b, aw, ax, bE, ay, bF, bG, az, aA, bH, bI, aB int32
	var aC, bJ, aD, bK, bL, aE, aF, bM, bN, aG, aH, bO, aI, bP, bQ, aJ int32
	var aK, bR, bS, aL, aM, aN, bT, bU, bV, bW, bX, bY, g, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, aO, aP, cz, aQ, h, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, cA, br, cB, cC, i, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, dA, c7, dB int32
	var c8, c9, da, dC, db, dc, dD, dd, de, dE int32
	df = *(*int32)(unsafe.Add(e, uint32(l1)+20))
	d = 16711935
	j = 8
	k = 24
	bs = base.I32_rotr(df&d, j) | base.I32_rotr(df, k)&d
	dg = *(*int32)(unsafe.Add(e, uint32(l1)+12))
	bt = base.I32_rotr(dg&d, j) | base.I32_rotr(dg, k)&d
	dh = *(*int32)(unsafe.Add(e, uint32(l1)+44))
	an = base.I32_rotr(dh&d, j) | base.I32_rotr(dh, k)&d
	di = *(*int32)(unsafe.Add(e, uint32(l1)+8))
	bu = base.I32_rotr(di&d, j) | base.I32_rotr(di, k)&d
	dj = *(*int32)(unsafe.Add(e, uint32(l1)))
	dk = base.I32_rotr(dj&d, j) | base.I32_rotr(dj, k)&d
	dl = *(*int32)(unsafe.Add(e, uint32(l1)+32))
	ao = base.I32_rotr(dl&d, j) | base.I32_rotr(dl, k)&d
	dm = *(*int32)(unsafe.Add(e, uint32(l1)+52))
	l = base.I32_rotr(dm&d, j) | base.I32_rotr(dm, k)&d
	c = 1
	n = base.I32_rotl(bu^dk^ao^l, c)
	o = base.I32_rotl(bs^bt^an^n, c)
	dn = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	do = base.I32_rotr(dn&d, j) | base.I32_rotr(dn, k)&d
	dp = *(*int32)(unsafe.Add(e, uint32(l1)+36))
	ap = base.I32_rotr(dp&d, j) | base.I32_rotr(dp, k)&d
	dq = *(*int32)(unsafe.Add(e, uint32(l1)+56))
	p = base.I32_rotr(dq&d, j) | base.I32_rotr(dq, k)&d
	q = base.I32_rotl(bt^do^ap^p, c)
	dr = *(*int32)(unsafe.Add(e, uint32(l1)+24))
	bv = base.I32_rotr(dr&d, j) | base.I32_rotr(dr, k)&d
	r = base.I32_rotl(ao^bv^p^o, c)
	s = base.I32_rotl(r^(an^ap^q), c)
	ds = *(*int32)(unsafe.Add(e, uint32(l1)+40))
	aq = base.I32_rotr(ds&d, j) | base.I32_rotr(ds, k)&d
	dt = *(*int32)(unsafe.Add(e, uint32(l1)+28))
	bw = base.I32_rotr(dt&d, j) | base.I32_rotr(dt, k)&d
	du = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	bx = base.I32_rotr(du&d, j) | base.I32_rotr(du, k)&d
	dv = *(*int32)(unsafe.Add(e, uint32(l1)+60))
	t = base.I32_rotr(dv&d, j) | base.I32_rotr(dv, k)&d
	u = base.I32_rotl(bx^bu^aq^t, c)
	v = base.I32_rotl(bw^bs^l^u, c)
	w = base.I32_rotl(aq^ao^n^v, c)
	x = base.I32_rotl(w^(l^an^o), c)
	y = base.I32_rotl(x^(n^p^r), c)
	z = base.I32_rotl(o^q^s^y, c)
	dw = *(*int32)(unsafe.Add(e, uint32(l1)+48))
	ar = base.I32_rotr(dw&d, j) | base.I32_rotr(dw, k)&d
	A = base.I32_rotl(ar^(bv^bx)^q, c)
	B = base.I32_rotl(A^(ap^bw^t), c)
	C = base.I32_rotl(p^ar^A^s, c)
	D = base.I32_rotl(B^(q^t)^C, c)
	E = base.I32_rotl(A^r^C^z, c)
	F = base.I32_rotl(E^(s^B^D), c)
	G = base.I32_rotl(aq^ar^u^B, c)
	H = base.I32_rotl(G^(l^t^v), c)
	I = base.I32_rotl(H^(n^u^w), c)
	J = base.I32_rotl(I^(o^v^x), c)
	K = base.I32_rotl(J^(r^w^y), c)
	L = base.I32_rotl(K^(s^x^z), c)
	N = base.I32_rotl(L^(y^C^E), c)
	O = base.I32_rotl(z^D^F^N, c)
	P = base.I32_rotl(A^u^G^D, c)
	Q = base.I32_rotl(P^(v^B^H), c)
	R = base.I32_rotl(C^G^P^F, c)
	S = base.I32_rotl(Q^(D^H)^R, c)
	T = base.I32_rotl(E^P^R^O, c)
	U = base.I32_rotl(T^(F^Q^S), c)
	V = base.I32_rotl(w^G^I^Q, c)
	W = base.I32_rotl(V^(x^H^J), c)
	X = base.I32_rotl(W^(y^I^K), c)
	Y = base.I32_rotl(X^(z^J^L), c)
	Z = base.I32_rotl(Y^(E^K^N), c)
	aa = base.I32_rotl(Z^(F^L^O), c)
	ab = base.I32_rotl(aa^(N^R^T), c)
	ac = base.I32_rotl(O^S^U^ab, c)
	ad = base.I32_rotl(I^P^V^S, c)
	ae = base.I32_rotl(ad^(J^Q^W), c)
	af = base.I32_rotl(R^V^ad^U, c)
	ag = base.I32_rotl(ae^(S^W)^af, c)
	as = base.I32_rotl(T^ad^af^ac, c)
	by = base.I32_rotl(as^(U^ae^ag), c)
	ah = base.I32_rotl(K^V^X^ae, c)
	ai = base.I32_rotl(ah^(L^W^Y), c)
	aj = base.I32_rotl(ai^(N^X^Z), c)
	ak = base.I32_rotl(aj^(O^Y^aa), c)
	bz = base.I32_rotl(ak^(T^Z^ab), c)
	bA = base.I32_rotl(bz^(U^aa^ac), c)
	dx = base.I32_rotl(bA^(ab^af^as), c)
	dy = base.I32_rotl(ac^ag^by^dx, c)
	al = base.I32_rotl(X^ad^ah^ag, c)
	bB = base.I32_rotl(al^(af^ah)^by, c)
	at = base.I32_rotl(Y^ae^ai^al, c)
	dz = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(e, uint32(l0)))
	a = 5
	bC = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	f = 1518500249
	bD = dz + (dk + base.I32_rotl(au, a)) + (bC&(av^am) ^ av) + f
	b = 30
	aw = base.I32_rotl(bD, b)
	ax = base.I32_rotl(bC, b)
	bE = do + av + ((ax^am)&au ^ am) + base.I32_rotl(bD, a) + f
	ay = base.I32_rotl(au, b)
	bF = bu + am + (bD&(ax^ay) ^ ax) + base.I32_rotl(bE, a) + f
	bG = bt + ax + (bE&(aw^ay) ^ ay) + base.I32_rotl(bF, a) + f
	az = base.I32_rotl(bF, b)
	aA = base.I32_rotl(bE, b)
	bH = ay + bx + (bF&(aw^aA) ^ aw) + base.I32_rotl(bG, a) + f
	bI = bs + aw + (bG&(az^aA) ^ aA) + base.I32_rotl(bH, a) + f
	aB = base.I32_rotl(bI, b)
	aC = base.I32_rotl(bG, b)
	bJ = aA + bv + (bH&(az^aC) ^ az) + base.I32_rotl(bI, a) + f
	aD = base.I32_rotl(bH, b)
	bK = az + bw + (bI&(aD^aC) ^ aC) + base.I32_rotl(bJ, a) + f
	bL = ao + aC + (bJ&(aB^aD) ^ aD) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(bK, b)
	aF = base.I32_rotl(bJ, b)
	bM = aD + ap + (bK&(aF^aB) ^ aB) + base.I32_rotl(bL, a) + f
	bN = aq + aB + (bL&(aE^aF) ^ aF) + base.I32_rotl(bM, a) + f
	aG = base.I32_rotl(bN, b)
	aH = base.I32_rotl(bL, b)
	bO = aF + an + (bM&(aH^aE) ^ aE) + base.I32_rotl(bN, a) + f
	aI = base.I32_rotl(bM, b)
	bP = aE + ar + (bN&(aI^aH) ^ aH) + base.I32_rotl(bO, a) + f
	bQ = l + aH + (bO&(aG^aI) ^ aI) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bP, b)
	aK = base.I32_rotl(bO, b)
	bR = aI + p + (bP&(aG^aK) ^ aG) + base.I32_rotl(bQ, a) + f
	bS = t + aG + (bQ&(aJ^aK) ^ aK) + base.I32_rotl(bR, a) + f
	aL = base.I32_rotl(bS, b)
	aM = base.I32_rotl(bR, b)
	aN = base.I32_rotl(bQ, b)
	bT = n + aK + (bR&(aN^aJ) ^ aJ) + base.I32_rotl(bS, a) + f
	bU = q + aJ + (bS&(aM^aN) ^ aN) + base.I32_rotl(bT, a) + f
	bV = base.I32_rotl(bU, b)
	bW = base.I32_rotl(bT, b)
	bX = aN + u + (bT&(aM^aL) ^ aM) + base.I32_rotl(bU, a) + f
	bY = aM + o + (bU&(aL^bW) ^ aL) + base.I32_rotl(bX, a) + f
	g = 1859775393
	bZ = A + aL + (bV ^ bW ^ bX) + base.I32_rotl(bY, a) + g
	b0 = base.I32_rotl(bZ, b)
	b1 = base.I32_rotl(bY, b)
	b2 = base.I32_rotl(bX, b)
	b3 = bW + v + (b2 ^ bV ^ bY) + base.I32_rotl(bZ, a) + g
	b4 = r + bV + (b1 ^ b2 ^ bZ) + base.I32_rotl(b3, a) + g
	b5 = base.I32_rotl(b4, b)
	b6 = base.I32_rotl(b3, b)
	b7 = b2 + B + (b1 ^ b0 ^ b3) + base.I32_rotl(b4, a) + g
	b8 = b1 + w + (b0 ^ b6 ^ b4) + base.I32_rotl(b7, a) + g
	b9 = s + b0 + (b5 ^ b6 ^ b7) + base.I32_rotl(b8, a) + g
	ca = base.I32_rotl(b9, b)
	cb = base.I32_rotl(b8, b)
	cc = base.I32_rotl(b7, b)
	cd = b6 + G + (cc ^ b5 ^ b8) + base.I32_rotl(b9, a) + g
	ce = b5 + x + (cb ^ cc ^ b9) + base.I32_rotl(cd, a) + g
	cf = base.I32_rotl(ce, b)
	cg = base.I32_rotl(cd, b)
	ch = cc + C + (cb ^ ca ^ cd) + base.I32_rotl(ce, a) + g
	ci = cb + H + (ca ^ cg ^ ce) + base.I32_rotl(ch, a) + g
	cj = y + ca + (cf ^ cg ^ ch) + base.I32_rotl(ci, a) + g
	ck = base.I32_rotl(cj, b)
	cl = base.I32_rotl(ci, b)
	cm = base.I32_rotl(ch, b)
	cn = cg + D + (cm ^ cf ^ ci) + base.I32_rotl(cj, a) + g
	co = cf + I + (cl ^ cm ^ cj) + base.I32_rotl(cn, a) + g
	cp = base.I32_rotl(co, b)
	cq = base.I32_rotl(cn, b)
	cr = cm + z + (cl ^ ck ^ cn) + base.I32_rotl(co, a) + g
	cs = cl + P + (ck ^ cq ^ co) + base.I32_rotl(cr, a) + g
	ct = J + ck + (cp ^ cq ^ cr) + base.I32_rotl(cs, a) + g
	cu = base.I32_rotl(ct, b)
	cv = base.I32_rotl(cr, b)
	cw = cq + E + (cv ^ cp ^ cs) + base.I32_rotl(ct, a) + g
	cx = base.I32_rotl(cs, b)
	cy = cp + Q + (cv ^ cx ^ ct) + base.I32_rotl(cw, a) + g
	aO = K + cv + (cw ^ (cu ^ cx)) + base.I32_rotl(cy, a) + g
	aP = base.I32_rotl(cy, b)
	cz = base.I32_rotl(cw, b)
	aQ = cx + F + (cz ^ cu ^ cy) + base.I32_rotl(aO, a) + g
	h = 1894007588
	aR = V + cu + ((aO|aP)&cz | aO&aP) + base.I32_rotl(aQ, a) - h
	aS = base.I32_rotl(aR, b)
	aT = base.I32_rotl(aO, b)
	aU = cz + L + ((aT|aQ)&aP | aT&aQ) + base.I32_rotl(aR, a) - h
	aV = base.I32_rotl(aQ, b)
	aW = aP + R + ((aV|aR)&aT | aV&aR) + base.I32_rotl(aU, a) - h
	aX = W + aT + ((aU|aS)&aV | aU&aS) + base.I32_rotl(aW, a) - h
	aY = base.I32_rotl(aW, b)
	aZ = base.I32_rotl(aU, b)
	a0 = aV + N + ((aW|aZ)&aS | aW&aZ) + base.I32_rotl(aX, a) - h
	a1 = S + aS + ((aX|aY)&aZ | aX&aY) + base.I32_rotl(a0, a) - h
	a2 = base.I32_rotl(a1, b)
	a3 = base.I32_rotl(aX, b)
	a4 = aZ + X + ((a0|a3)&aY | a0&a3) + base.I32_rotl(a1, a) - h
	a5 = base.I32_rotl(a0, b)
	a6 = aY + O + ((a5|a1)&a3 | a5&a1) + base.I32_rotl(a4, a) - h
	a7 = ad + a3 + ((a4|a2)&a5 | a4&a2) + base.I32_rotl(a6, a) - h
	a8 = base.I32_rotl(a6, b)
	a9 = base.I32_rotl(a4, b)
	ba = a5 + Y + ((a6|a9)&a2 | a6&a9) + base.I32_rotl(a7, a) - h
	bb = T + a2 + ((a7|a8)&a9 | a7&a8) + base.I32_rotl(ba, a) - h
	bc = base.I32_rotl(bb, b)
	bd = base.I32_rotl(a7, b)
	be = a9 + ae + ((ba|bd)&a8 | ba&bd) + base.I32_rotl(bb, a) - h
	bf = base.I32_rotl(ba, b)
	bg = a8 + Z + ((bf|bb)&bd | bf&bb) + base.I32_rotl(be, a) - h
	bh = U + bd + ((be|bc)&bf | be&bc) + base.I32_rotl(bg, a) - h
	bi = base.I32_rotl(bg, b)
	bj = base.I32_rotl(be, b)
	bk = bf + ah + ((bg|bj)&bc | bg&bj) + base.I32_rotl(bh, a) - h
	bl = aa + bc + ((bh|bi)&bj | bh&bi) + base.I32_rotl(bk, a) - h
	bm = base.I32_rotl(bl, b)
	bn = base.I32_rotl(bh, b)
	bo = base.I32_rotl(bk, b)
	bp = bj + af + ((bk|bn)&bi | bk&bn) + base.I32_rotl(bl, a) - h
	bq = bi + ai + (bn&(bl|bo) | bl&bo) + base.I32_rotl(bp, a) - h
	cA = base.I32_rotl(bq, b)
	br = base.I32_rotl(bp, b)
	cB = bn + ab + ((bp|bm)&bo | bp&bm) + base.I32_rotl(bq, a) - h
	cC = bo + ag + ((bq|br)&bm | bq&br) + base.I32_rotl(cB, a) - h
	i = 899497514
	cD = aj + bm + (cA ^ br ^ cB) + base.I32_rotl(cC, a) - i
	cE = base.I32_rotl(cD, b)
	cF = base.I32_rotl(cC, b)
	cG = base.I32_rotl(cB, b)
	cH = br + ac + (cG ^ cA ^ cC) + base.I32_rotl(cD, a) - i
	cI = cA + al + (cF ^ cG ^ cD) + base.I32_rotl(cH, a) - i
	cJ = base.I32_rotl(cI, b)
	cK = base.I32_rotl(cH, b)
	cL = cG + ak + (cE ^ cF ^ cH) + base.I32_rotl(cI, a) - i
	cM = cF + as + (cK ^ cE ^ cI) + base.I32_rotl(cL, a) - i
	cN = at + cE + (cJ ^ cK ^ cL) + base.I32_rotl(cM, a) - i
	cO = base.I32_rotl(cN, b)
	cP = base.I32_rotl(cM, b)
	cQ = base.I32_rotl(cL, b)
	cR = cK + bz + (cQ ^ cJ ^ cM) + base.I32_rotl(cN, a) - i
	cS = cJ + by + (cP ^ cQ ^ cN) + base.I32_rotl(cR, a) - i
	cT = base.I32_rotl(cS, b)
	cU = base.I32_rotl(cR, b)
	cV = base.I32_rotl(Z^ah^aj^at, c)
	cW = cV + cQ + (cO ^ cP ^ cR) + base.I32_rotl(cS, a) - i
	cX = cP + bA + (cU ^ cO ^ cS) + base.I32_rotl(cW, a) - i
	cY = bB + cO + (cT ^ cU ^ cW) + base.I32_rotl(cX, a) - i
	cZ = base.I32_rotl(cY, b)
	c0 = base.I32_rotl(cX, b)
	c1 = base.I32_rotl(cW, b)
	c2 = base.I32_rotl(aa^ai^ak^cV, c)
	c3 = c2 + cU + (c1 ^ cT ^ cX) + base.I32_rotl(cY, a) - i
	c4 = cT + dx + (c0 ^ c1 ^ cY) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	dA = base.I32_rotl(ag^ai^at^bB, c)
	c7 = dA + c1 + (cZ ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	dB = base.I32_rotl(ab^aj^bz^c2, c)
	c8 = dB + c0 + (c6 ^ cZ ^ c4) + base.I32_rotl(c7, a) - i
	c9 = dy + cZ + (c5 ^ c6 ^ c7) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = da + dz
	dC = base.I32_rotl(aj^al^cV^dA, c)
	db = base.I32_rotl(c7, b)
	dc = dC + c6 + (db ^ c5 ^ c8) + base.I32_rotl(c9, a) - i
	dD = base.I32_rotl(dc, b)
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = av + dD
	dd = base.I32_rotl(c8, b)
	de = base.I32_rotl(ac^ak^bA^dB, c) + c5 + (dd ^ db ^ c9) + base.I32_rotl(dc, a) - i
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = am + base.I32_rotl(de, b)
	dE = base.I32_rotl(al^as^bB^dy, c) + db + (dd ^ da ^ dc) + base.I32_rotl(de, a) - i
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = bC + dE
	*(*int32)(unsafe.Add(e, uint32(l0))) = au + base.I32_rotl(ak^at^c2^dC, c) + dd + (da ^ dD ^ de) + base.I32_rotl(dE, a) - i
	return
}
func Fn1442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j7, j8, j9, ka, kb, W, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var L, X, f4, f5, f6, bl, f7, bm, Y, kl, km, kn, ko, kp, kq, kr int32
	var Q, ks, kt, f8, aD, G, ku, f9, kv, kw, bn, bo, eb, bp, cx, kx int32
	var ky, ec, ga, kz, kA, gb, kB, gc, bq, br, bV, bs, bt, kC, gd, kD int32
	var kE, kF, kG, kH, Z, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, cy, ge int32
	var gf, bW, cz, cA, cB, cC, cD, kR, kS, kT, kU, kV, kW, kX, bX, kY int32
	var kZ, ed, bY, cE, k0, gg, k1, k2, k3, k4, k5, aE, k6, k7, k8, k9 int32
	var la, lb, lc, gh, u, gi, aF, aa, aG, aH, ld, le, lf, lg, lh, li int32
	var lj, ak, lk, ll, cF, aI, lm, gj, ln, lo, ee, lp, aJ, lq, lr, gk int32
	var gl, ef, gm, al, eg, N, am, ls, bZ, lt, gn, eh, ei, ej, lu, gp int32
	var lv, lw, gq, gr, lx, ek, gs, ly, gt, lz, el, O, ab, lA, cG, em int32
	var en, lB, lC, lD, gu, lE, lF, gv, lG, eo, lH, cH, ep, eq, lI, lJ int32
	var lK, gw, lL, lM, gx, gy, gz, lN, b0, lO, gA, er, es, et, lP, lQ int32
	var lR, eu, gB, lS, lT, gC, lU, gD, cI, cJ, gE, cK, cL, lV, b1, b2 int32
	var lW, lX, lY, cM, lZ, l2, gF, gG, gH, ev, gI, gJ, gK, ew, l3, gL int32
	var gM, gN, ex, gO, gP, gQ, l4, cN, b3, cO, cP, cQ, cR, l5, l6, l7 int32
	var aK, aL, aM, aN, aO, aP, aQ, l8, l9, ma, mb, mc, md, aR, me, mf int32
	var mg, ey, ez, eA, eB, eC, eD, gR, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var gS, eM, eN, eO, eP, gT, mh, an, ao, b4, ap, aq, ar, eQ, as, at int32
	var e, au, av, aw, R, gU, aS, H, F, S, ac, mi, gV, gW, cS, aT int32
	var mj, mk, b5, ml, mm, mn, gX, mo, gY, I, mp, eR, mq, mr, ms, mt int32
	var eS, T, mu, gZ, cT, mv, mw, mx, my, g0, cU, mz, cV, b6, g1, mA int32
	var mB, eT, mC, mD, mE, mF, mG, eU, mH, mI, mJ, b7, g2, g3, mK, mL int32
	var mM, mN, mO, mP, mQ, g4, mR, g5, mS, cW, cX, mT, g6, eV, mU, mV int32
	var aU, mW, eW, g7, mX, g8, g9, mY, mZ, m0, m1, m2, m3, eX, m4, m5 int32
	var m6, ha, m7, hb, hc, m8, cY, eY, m9, hd, he, bu, eZ, na, nb, nc int32
	var nd, b8, b9, ne, hf, nf, ng, cZ, nh, ni, hg, nj, hh, nk, e0, nl int32
	var e1, c0, e2, nm, nn, no, ca, c1, c2, c3, cb, cc, np, nq, nr, e3 int32
	var c4, ns, nt, nu, hi, e4, nv, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, nw, nx, ny, nz, nA int32
	var nB, ad, nC, nD, nE, e5, e6, hj, e7, e8, e9, fa, fb, hk, fc, hl int32
	var nF, ax, cd, bv, ce, J, cf, c, c5, d, bw, nG, fd, hm, hn, ho int32
	var nH, hp, U, bf, ae, c6, j, nI, nJ, hq, c7, c8, hr, cg, hs, ht int32
	var hu, hv, ch, c9, bg, bh, bi, nK, hw, nL, da, nM, nN, nO, nP, nQ int32
	var bx, nR, nS, nT, nU, nV, nW, by, db, dc, hx, hy, hz, nX, nY, nZ int32
	var n0, n1, n2, n3, fe, n4, n5, dd, hA, hB, n6, n7, n8, de, ci, ff int32
	var n9, hC, hD, oa, ob, ay, oc, od, hE, bz, fg, df, fh, oe, hF, hG int32
	var hH, hI, of, hJ, hK, hL, hM, hN, og, hO, oh, oi, hP, hQ, hR, hS int32
	var hT, oj, ok, ol, om, on, oo, bA, op, oq, or, hU, hV, os, fi, ot int32
	var fj, ou, hW, dg, ov, fk, ow, ox, oy, oz, oA, bB, oB, oC, oD, oE int32
	var oF, oG, fl, dh, di, dj, hX, hY, oH, oI, oJ, oK, oL, oM, oN, fm int32
	var oO, oP, fn, hZ, oQ, oR, oS, dk, dl, fo, oT, h0, h1, oU, oV, az int32
	var oW, oX, h2, dm, dn, fp, oY, h3, h4, h5, oZ, h6, h7, h8, h9, o0 int32
	var ia, o1, o2, ib, ic, id, ie, o3, o4, o5, o6, o7, o8, bC, o9, pa int32
	var pb, ig, pc, bD, pd, ih, ii, cj, ck, pe, pf, pg, do, ph, K, V int32
	var cl, ij, P, af, ag, pi, ik, pj, cm, il, pk, pl, pm, fq, pn, bE int32
	var po, dp, pp, cn, pq, im, pr, dq, ps, pt, pu, pv, pw, bF, px, py int32
	var pz, pA, pB, pC, bG, dr, ds, in, io, ip, pD, pE, pF, pG, pH, pI int32
	var pJ, fr, pK, pL, dt, iq, ir, pM, pN, pO, du, co, fs, pP, is, it int32
	var pQ, pR, aA, pS, pT, iu, bH, ft, dv, fu, pU, iv, iw, ix, iy, pV int32
	var iz, iA, iB, iC, iD, pW, iE, pX, pY, iF, iG, iH, iI, iJ, pZ, p0 int32
	var p1, p2, p3, p4, bI, p5, p6, p7, iK, p8, fv, p9, fw, qa, iL, dw int32
	var qb, fx, qc, qd, qe, qf, qg, bJ, qh, qi, qj, qk, ql, qm, fy, dx int32
	var dy, dz, iM, iN, qn, qo, qp, qq, qr, qs, qt, fz, qu, qv, fA, iO int32
	var qw, qx, qy, dA, dB, fB, qz, iP, iQ, qA, qB, aB, qC, qD, iR, dC int32
	var dD, fC, qE, iS, iT, iU, qF, iV, iW, iX, iY, qG, iZ, qH, qI, i0 int32
	var i1, i2, i3, qJ, qK, qL, qM, qN, qO, bK, qP, qQ, qR, i4, qS, cp int32
	var qT, i5, i6, dE, dF, qU, i7, qV, qW, fD, qX, aC, i8, dG, dH, qY int32
	var i9, qZ, q0, ja, fE, cq, dI, dJ, q1, fF, fG, q2, q3, dK, q4, q5 int32
	var jb, bj, fH, dL, jc, dM, ah, q6, jd, je, jf, jg, cr, jh, ji, jj int32
	var fI, q7, fJ, fK, bL, k, bM, q8, q9, ra, g, rb, jk, dN, dO, rc int32
	var rd, re, jl, dP, dQ, rf, jm, jn, jo, jp, dR, jq, cs, dS, ct, jr int32
	var rg, fL, bN, dT, rh, fM, fN, ri, rj, dU, rk, js, jt, fO, ju, jv int32
	var jw, rl, rm, jx, jy, dV, fP, fQ, fR, fS, rn, jz, cu, jA, dW, fT int32
	var fU, dX, ro, rp, rq, jB, dY, dZ, rr, jC, rs, jD, jE, jF, d0, jG int32
	var cv, d1, cw, jH, rt, fV, bO, d2, ru, fW, fX, rv, rw, d3, rx, jI int32
	var jJ, fY, jK, jL, jM, jN, d4, d5, d6, d7, d8, ry, jO, jP, jQ, bk int32
	var d9, fZ, bP, f0, bQ, bR, bS, rz, rA, rB, ai, rC, jR, rD, rE, bT int32
	var bU, f1, ea, rF, rG, f2, jS, rH, jT, jU, jV, jW, l, n, h, o int32
	var p, q, i, r, s, t, rI, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, rJ, rK, f3, rL, rM, rN, v, w, x, y, z, A, B, C, D int32
	var E, rO, rP, rQ, rR, rS, rT, aj, rU, rV, rW int32
	f = 0
	j7 = m.G1
	if j7 == 2 {
		goto B
	}
	L = l0
	X = l1
	f4 = f
	f5 = f
	f6 = f
	bl = f
	f7 = f
	bm = f
	Y = f
C:
	kl = m.G1
	if kl == 2 {
		goto D
	}
	Q = f
E:
	ks = m.G1
	if ks == 0 {
		goto F
	}
	aD = f5
	G = f7
G:
	ku = m.G1
	if ku == 0 {
		goto H
	}
	bq = f4
	br = aD
	bV = f6
	bs = bl
	bt = bm
I:
	kC = m.G1
	gd = 0
	if base.B2i32(kC == gd)|base.B2i32(Q == gd) != 0 {
		goto J
	}
	ax = L
	cd = X
	bv = bq
	ce = br
	J = bV
	cf = bs
	c = G
	c5 = bt
	d = Q
	bw = Y
K:
	nG = m.G1
	if nG == 0 {
		goto L
	}
	U = cd
	bf = bv
	ae = ce
	c6 = cf
	j = c5
M:
	nI = m.G1
	if nI == 0 {
		goto N
	}
	ch = ax
	c9 = bf
	bg = ae
	bh = c6
	bi = bw
O:
	nK = m.G1
	if ch != 0 {
		goto P
	}
	hw = 1
Q:
	if hw != 0 {
		goto R
	}
	fj = c9
S:
	ou = m.G1
	if ou == 0 {
		goto T
	}
	dg = ch
U:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	bD = fj
W:
	pd = m.G1
	if pd == 0 {
		goto X
	}
	cj = dg
	ck = U
Y:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	do = J
aa:
	ph = m.G1
	if ph == 0 {
		goto ab
	}
	K = cj
	V = ck
	cl = bD
	ij = bg
	P = do
	af = bh
	ag = bi
ac:
	pi = m.G1
	ik = 1
	pj = m.G1
	if pj != 0 {
		goto ad
	}
	cm = base.B2i32(j != ik)
ae:
	if cm != 0 {
		goto af
	}
	il = ik
ag:
	if il != 0 {
		goto ah
	}
	bE = cl
ai:
	po = m.G1
	if po != 0 {
		goto aj
	}
	dp = base.B2i32(j < bE)
ak:
	pp = m.G1
	if pp == 0 {
		goto al
	}
	cn = dp
am:
	pq = m.G1
	if cn != 0 {
		goto an
	}
	im = 1
ao:
	if im != 0 {
		goto ap
	}
	fw = bE
aq:
	qa = m.G1
	if qa == 0 {
		goto ar
	}
	dw = cn
as:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(d == 6) != 0 {
		goto at
	}
	cp = fw
au:
	qT = m.G1
	if qT == 0 {
		goto av
	}
	dE = dw
	dF = P
aw:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(d == 7) != 0 {
		goto ax
	}
	fD = j
ay:
	qX = m.G1
	if qX == 0 {
		goto az
	}
aA:
	aC = cp
	i8 = dE
	dG = dF
	dH = fD
aB:
	qY = m.G1
	if qY == 0 {
		goto aC
	}
	cq = K
	dI = V
	dJ = i8
aD:
	q1 = m.G1
	if q1 == 0 {
		goto aE
	}
	fG = dI
aF:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(d == 8) != 0 {
		goto aG
	}
aH:
	dK = fG
l:
	q4 = m.G1
	if q4 == 0 {
		goto aI
	}
	bj = cq
	fH = dK
	dL = aC
	jc = dJ
	dM = dG
	ah = dH
aJ:
	q6 = m.G1
	if q6 == 0 {
		goto aK
	}
	fJ = fH
	fK = dL
	bL = jc
	k = af
	bM = ag
aL:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(d == 9) != 0 {
		goto aM
	}
	g = fK
aN:
	rb = m.G1
	if rb == 0 {
		goto aO
	}
	dN = fJ
	dO = dM
aP:
	rc = m.G1
	if rc == 0 {
		goto aQ
	}
	dP = bj
	dQ = dO
aR:
	rf = m.G1
	if rf == 0 {
		goto aS
	}
	jn = dN
	jo = bL
	jp = dQ
	dR = ah
aT:
	jq = dP
	cs = jn
	dS = jo
	ct = jp
	jr = bM
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rg = m.G1
	if rg == 0 {
		goto aV
	}
	bN = jq
	dT = jr
aW:
	rh = m.G1
	if rh == 0 {
		goto aX
	}
	fN = dT
aY:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(d == 10) != 0 {
		goto aZ
	}
a0:
	dU = fN
m:
	rk = m.G1
	if rk == 0 {
		goto a1
	}
	ju = cs
	jv = dS
	jw = ct
a2:
	rl = m.G1
	if rl == 0 {
		goto a3
	}
	jx = ju
a4:
	jy = bN
	dV = jx
	fP = jv
	fQ = jw
	fR = dR
	fS = dU
a5:
	rn = m.G1
	if rn == 0 {
		goto a6
	}
	cu = jy
	jA = dV
	dW = fP
	fT = fQ
	fU = fR
	dX = fS
a7:
	ro = m.G1
	if ro == 0 {
		goto a8
	}
	dY = cu
	dZ = jA
a9:
	rr = m.G1
	if rr == 0 {
		goto ba
	}
	jD = dZ
	jE = dW
	jF = fT
	d0 = fU
bb:
	jG = dY
	cv = jD
	d1 = jE
	cw = jF
	jH = dX
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = m.G1
	if rt == 0 {
		goto bd
	}
	bO = jG
	d2 = jH
be:
	ru = m.G1
	if ru == 0 {
		goto bf
	}
	fX = d2
bg:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(d == 11) != 0 {
		goto bh
	}
bi:
	d3 = fX
n:
	rx = m.G1
	if rx == 0 {
		goto bj
	}
	jK = cv
	jL = d1
	jM = cw
bk:
	jN = bO
	d4 = jK
	d5 = jL
	d6 = jM
	d7 = d0
	d8 = d3
bl:
	ry = m.G1
	if ry == 0 {
		goto bm
	}
	bk = jN
	d9 = d4
	fZ = g
	bP = d5
	f0 = d6
	bQ = k
	bR = d7
	bS = d8
bn:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(d == 12) != 0 {
		goto bo
	}
	ai = d9
bp:
	rC = m.G1
	if rC == 0 {
		goto bq
	}
	jT = bk
	jU = ai
	jV = fZ
	jW = f0
br:
	l = jT
	n = jU
	h = jV
	o = bP
	p = jW
	q = bQ
	i = c
	r = bR
	s = d
	t = bS
a:
	rI = m.G1
	if rI == 0 {
		goto bs
	}
	jX = l
	jY = n
	jZ = h
	j0 = o
	j1 = p
	j2 = q
	j3 = i
	j4 = r
	j5 = s
	j6 = t
bt:
	rJ = m.G1
	if rJ == 0 {
		goto bu
	}
	f3 = jX
bv:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(j5 == 13) != 0 {
		goto bw
	}
bx:
	rN = m.G1
	if rN == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 36
	kb = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(W)))
	kd = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(W)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(W)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(W)+24))
	ki = *(*int32)(unsafe.Add(a, uint32(W)+28))
	kj = *(*int32)(unsafe.Add(a, uint32(W)+32))
	kk = *(*int32)(unsafe.Add(a, uint32(W)+4))
	L = kc
	X = kk
	f4 = kd
	f5 = ke
	f6 = kf
	bl = kg
	f7 = kh
	bm = ki
	Y = kj
	goto C
b:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = E
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = D
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 36
	m.StepsLeft = b
	return 0
D:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	Q = kr
	goto E
F:
	kt = m.G0
	f8 = kt - 32
	m.G0 = f8
	aD = base.B2i32(X&1 == 0)
	G = f8
	goto G
H:
	if aD == 0 {
		goto bz
	}
	kA = *(*int32)(unsafe.Add(a, _consts[16]))
	gb = *(*int32)(unsafe.Add(a, uint32(L)))
	if gb&8192 != 0 {
		goto bA
	}
	kB = *(*int32)(unsafe.Add(a, uint32(L+12)))
	gc = kB
bB:
	bq = gc
	br = G + 20
	bV = kA
	bs = G + 16
	bt = G + 12
	goto I
bz:
	f9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if f9&8192 != 0 {
		goto bC
	}
	kv = *(*int32)(unsafe.Add(a, uint32(L+20)))
	kw = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bn = kv
	bo = kw
bD:
	eb = 2
	if bo == 0 {
		l = bo
		n = X
		h = eb
		o = aD
		p = bn
		q = bl
		i = G
		r = bm
		s = Q
		t = Y
		goto a
	}
	bp = X >> 1
	if bp < 0 {
		goto bE
	}
	ky = base.B2i32(bo <= bp)
	if bo <= bp {
		l = ky
		n = bp
		h = eb
		o = aD
		p = bn
		q = bl
		i = G
		r = bm
		s = Q
		t = Y
		goto a
	}
	ec = bp
bF:
	ga = bn + ec<<2
	kz = *(*int32)(unsafe.Add(a, uint32(ga)))
	l = ga
	n = ec
	h = kz
	o = aD
	p = bn
	q = bl
	i = G
	r = bm
	s = Q
	t = Y
	goto a
bC:
	bn = L + 12
	bo = int32(uint32(f9)>>15) & 127
	goto bD
bE:
	cx = bo + bp
	kx = base.B2i32(0 <= cx)
	if 0 <= cx {
		ec = cx
		goto bF
	}
	l = kx
	n = cx
	h = eb
	o = aD
	p = bn
	q = bl
	i = G
	r = bm
	s = Q
	t = Y
	goto a
bA:
	gc = int32(uint32(gb)>>15) & 127
	goto bB
J:
	kD = m.G1
	if kD == 2 {
		goto bG
	}
	cy = bt
	ge = f
	gf = f
	bW = X
	cz = f
	cA = br
	cB = bq
	cC = bs
	cD = f
bH:
	kR = m.G1
	if kR == 2 {
		goto bI
	}
	bX = f
bJ:
	kY = m.G1
	if kY == 0 {
		goto bK
	}
	bY = ge
	cE = gf
bL:
	k0 = m.G1
	gg = 0
	if base.B2i32(k0 == gg)|base.B2i32(bX == gg) != 0 {
		goto bM
	}
	an = L
	ao = X
	b4 = cy
	ap = bq
	aq = br
	ar = bV
	eQ = bY
	as = bs
	at = G
	e = cE
	au = bt
	av = Q
	aw = Y
	R = bW
	gU = cz
	aS = bX
	H = cA
	F = cB
	S = cC
	ac = cD
bN:
	mi = m.G1
	if mi == 0 {
		goto bO
	}
	cS = eQ
	aT = gU
bP:
	mj = m.G1
	if mj == 0 {
		goto bQ
	}
	b5 = cS
bR:
	ml = m.G1
	if ml|b5 != 0 {
		goto bS
	}
	I = aT >> 1
bT:
	mp = m.G1
	if mp == 0 {
		goto bU
	}
	eR = b4
bV:
	mq = m.G1
	if mq == 0 {
		goto bW
	}
	eS = eR
	T = b5
bX:
	mu = m.G1
	if mu == 0 {
		goto bY
	}
	cT = eS
bZ:
	mv = m.G1
	if mv|cT != 0 {
		goto b0
	}
	cU = T >> 1
b1:
	mz = m.G1
	if mz == 0 {
		goto b2
	}
	cV = cU
	b6 = T
b3:
	g1 = 1
	mA = m.G1
	if mA|cV == 0 {
		hc = b6<<(uint(g1)%32) | g1
		goto b4
	}
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(aS == 3) != 0 {
		goto b5
	}
	hb = cV
b6:
	hc = hb
b4:
	m8 = m.G1
	if m8 == 0 {
		goto b7
	}
b8:
	cY = hc
	eY = b6
o:
	m9 = m.G1
	if m9 == 0 {
		goto b9
	}
	he = eY
ca:
	bu = cY
	eZ = he
cb:
	na = m.G1
	if na == 0 {
		goto cc
	}
	b8 = eZ
	b9 = ac
cd:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aS == 4) != 0 {
		goto ce
	}
	cZ = bu
cf:
	nh = m.G1
	if nh == 0 {
		goto cg
	}
	e1 = cZ
	c0 = R
	e2 = H
ch:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(aS == 5) != 0 {
		goto ci
	}
cj:
	no = m.G1
	if no == 0 {
		goto ck
	}
	ca = e1
	c1 = b8
	c2 = c0
	c3 = I
	cb = e2
	cc = b9
e:
	np = m.G1
	if np == 0 {
		goto cl
	}
	e3 = c1
	c4 = c2
cm:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(aS == 6) != 0 {
		goto cn
	}
	hi = c4
co:
	e4 = hi
p:
	nv = m.G1
	if nv == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nF = m.G1
	if nF == 1 {
		v = e5
		w = e6
		x = hj
		y = e7
		z = e8
		A = e9
		B = fa
		C = fb
		D = fc
		E = 0
		goto b
	}
	ax = e5
	cd = e6
	bv = hl
	ce = e7
	J = e8
	cf = e9
	c = fa
	c5 = fb
	d = hk
	bw = fc
	goto K
bG:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 36
	kH = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(Z)))
	kJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	kL = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	kM = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	kN = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	kO = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	kP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cy = kQ
	ge = kM
	gf = kN
	bW = kI
	cz = kO
	cA = kP
	cB = kK
	cC = kJ
	cD = kL
	goto bH
c:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = be
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = a9
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 36
	e5 = aV
	e6 = aW
	hj = aY
	e7 = aZ
	e8 = a0
	e9 = a2
	fa = a3
	fb = a5
	hk = a6
	fc = a7
	hl = 0
	goto q
bI:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	bX = kX
	goto bJ
bK:
	kZ = m.G0
	ed = kZ - 32
	m.G0 = ed
	bY = ed + 16
	cE = ed
	goto bL
bM:
	k1 = m.G1
	if k1 == 2 {
		goto cq
	}
	gh = 0
	u = bW
	gi = f
	aF = f
	aa = bY
	aG = f
	aH = f
cr:
	ld = m.G1
	if ld == 2 {
		goto cs
	}
	ak = f
ct:
	lk = m.G1
	if lk == 0 {
		goto cu
	}
	cF = gh
	aI = gi
cv:
	lm = m.G1
	gj = 0
	if base.B2i32(lm == gj)|base.B2i32(ak == gj) != 0 {
		goto cw
	}
	ee = cF
cx:
	lp = m.G1
	if lp != 0 {
		goto cy
	}
	aJ = base.B2i32(ee == 0)
cz:
	lq = m.G1
	if lq == 0 {
		goto cA
	}
	gm = aJ
	al = aI
	eg = aF
	N = aG
	am = aH
cB:
	ls = m.G1
	if ls == 0 {
		goto cC
	}
	ei = gm
	ej = eg
cD:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(ak == 1) != 0 {
		goto cE
	}
cF:
	lw = m.G1
	if lw == 0 {
		goto cG
	}
	gq = ei
	gr = ej
cH:
	lx = m.G1
	if lx == 0 {
		goto cI
	}
	el = gq
	O = u
	ab = gr
cJ:
	lA = m.G1
	if lA == 0 {
		goto cK
	}
	en = el
cL:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(ak == 2) != 0 {
		goto cM
	}
cN:
	lD = m.G1
	if lD == 0 {
		goto cO
	}
	gu = en
cP:
	lE = m.G1
	if lE == 0 {
		goto cQ
	}
	eo = gu
cR:
	lH = m.G1
	if lH == 0 {
		goto cS
	}
	eq = eo
cT:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(ak == 3) != 0 {
		goto cU
	}
cV:
	lK = m.G1
	if lK == 0 {
		goto cW
	}
	gw = eq
cX:
	lL = m.G1
	if lL == 0 {
		goto cY
	}
	gz = gw
cZ:
	lN = m.G1
	if lN == 0 {
		goto c0
	}
	es = gz
	et = al
c1:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(ak == 4) != 0 {
		goto c2
	}
c3:
	lR = m.G1
	if lR == 0 {
		goto c4
	}
	eu = es
	gB = et
c5:
	lS = m.G1
	if lS == 0 {
		goto c6
	}
	gD = eu
	cI = O
	cJ = gB
	gE = ab
	cK = N
	cL = am
c7:
	lV = m.G1
	if lV == 0 {
		goto c8
	}
	b1 = gD
	b2 = gE
c9:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(ak == 5) != 0 {
		goto da
	}
	cM = cI
db:
	lZ = m.G1
	if lZ != 0 {
		goto dc
	}
	l2 = base.B2i32(cM == 0)
	if cM == 0 {
		gM = b1
		gN = l2
		ex = cJ
		gO = b2
		gP = cK
		gQ = cL
		goto dd
	}
	gF = 8
	gG = 3
de:
	gH = b1
	ev = gF
	gI = b2
	gJ = cK
	gK = cL
	ew = gG
df:
	l3 = m.G1
	if l3 == 0 {
		goto dg
	}
	gL = ev
dh:
	gM = gH
	gN = ew
	ex = gL
	gO = gI
	gP = gJ
	gQ = gK
dd:
	l4 = m.G1
	if l4 == 0 {
		ey = L
		ez = X
		eA = cy
		eB = bq
		eC = br
		eD = bV
		gR = bY
		eE = bs
		eF = G
		eG = cE
		eH = bt
		eI = Q
		eJ = Y
		eK = bW
		eL = cz
		gS = bX
		eM = cA
		eN = cB
		eO = cC
		eP = cD
		gT = ex
		goto r
	}
	cN = gM
	b3 = gN
	cO = ex
	cP = gO
	cQ = gP
	cR = gQ
f:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(ak == 6) != 0 {
		goto di
	}
dj:
	l7 = m.G1
	if l7 == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mh = m.G1
	if mh == 1 {
		aV = ey
		aW = ez
		aX = eA
		aY = eB
		aZ = eC
		a0 = eD
		a1 = gR
		a2 = eE
		a3 = eF
		a4 = eG
		a5 = eH
		a6 = eI
		a7 = eJ
		a8 = eK
		a9 = eL
		ba = eM
		bb = eN
		bc = eO
		bd = eP
		be = 0
		goto c
	}
	an = ey
	ao = ez
	b4 = eA
	ap = eB
	aq = eC
	ar = eD
	eQ = gT
	as = eE
	at = eF
	e = eG
	au = eH
	av = eI
	aw = eJ
	R = eK
	gU = eL
	aS = gS
	H = eM
	F = eN
	S = eO
	ac = eP
	goto bN
cq:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 28
	k5 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	k7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	la = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	lb = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	gh = lc
	u = k6
	gi = k7
	aF = k8
	aa = lb
	aG = k9
	aH = la
	goto cr
d:
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = aQ
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 4
	md = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = aP
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 28
	ey = L
	ez = X
	eA = cy
	eB = bq
	eC = br
	eD = bV
	gR = bY
	eE = bs
	eF = G
	eG = cE
	eH = bt
	eI = Q
	eJ = Y
	eK = bW
	eL = cz
	gS = bX
	eM = cA
	eN = cB
	eO = cC
	eP = cD
	gT = 0
	goto r
cs:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	ak = lj
	goto ct
cu:
	ll = *(*int32)(unsafe.Add(a, _consts[17]))
	cF = ll
	aI = 0
	goto cv
cw:
	m.StepsLeft = b - 1
	ln = Fn4428(m, u, cF)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		aK = cF
		aL = u
		aM = aI
		aN = aF
		aO = aG
		aP = aH
		aQ = 0
		goto d
	}
	ee = ln
	goto cx
cy:
	aJ = ee
	goto cz
cA:
	if aJ != 0 {
		gD = aJ
		cI = u
		cJ = aI
		gE = aF
		cK = aG
		cL = aH
		goto c7
	}
	if u == 0 {
		cN = aJ
		b3 = u
		cO = aI
		cP = aF
		cQ = aG
		cR = aH
		goto f
	}
	if u&3 != 0 {
		cN = aJ
		b3 = u
		cO = aI
		cP = aF
		cQ = aG
		cR = aH
		goto f
	}
	lr = *(*int32)(unsafe.Add(a, uint32(u)))
	if lr&31 != 12 {
		cN = aJ
		b3 = u
		cO = aI
		cP = aF
		cQ = aG
		cR = aH
		goto f
	}
	gk = u + 16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ef = gl & -2
	gm = gk
	al = ef
	eg = ef
	N = ef
	am = gl
	goto cB
cC:
	bZ = eg
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = base.B2i32(bZ == 17889008)
	if bZ == 17889008 {
		gq = lt
		gr = bZ
		goto cH
	}
	gn = bZ + 52
	eh = *(*int32)(unsafe.Add(a, uint32(gn)))
	if eh != 0 {
		bZ = eh
		goto dl
	}
	ei = gn
	ej = eh
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn2371(m, N, 17889008)
	a = m.M
	b = m.StepsLeft
	gp = 1
	lv = m.G1
	if lv == gp {
		aK = ei
		aL = u
		aM = al
		aN = ej
		aO = N
		aP = am
		aQ = gp
		goto d
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	ek = u + 20
	gs = am & 1
	if gs != 0 {
		goto dm
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ek)))
	gt = ly
dn:
	lz = *(*int32)(unsafe.Add(a, uint32(gt+48)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = lz
	el = al
	O = ek
	ab = gs
	goto cJ
dm:
	gt = ek
	goto dn
cK:
	cG = el
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG == 17889008 {
		gu = cG
		goto cP
	}
	em = *(*int32)(unsafe.Add(a, uint32(cG+52)))
	if em != 0 {
		cG = em
		goto do
	}
	en = em
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn2371(m, N, 17889008)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		aK = en
		aL = O
		aM = al
		aN = ab
		aO = N
		aP = am
		aQ = 2
		goto d
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	if ab != 0 {
		goto dp
	}
	lF = *(*int32)(unsafe.Add(a, uint32(O)))
	gv = lF
dq:
	lG = *(*int32)(unsafe.Add(a, uint32(gv+52)))
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = lG
	eo = al
	goto cR
dp:
	gv = O
	goto dq
cS:
	cH = eo
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 17889008 {
		gw = cH
		goto cX
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cH+52)))
	if ep != 0 {
		cH = ep
		goto dr
	}
	eq = ep
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn2371(m, N, 17889008)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		aK = eq
		aL = O
		aM = al
		aN = ab
		aO = N
		aP = am
		aQ = 3
		goto d
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	if ab != 0 {
		goto ds
	}
	lM = *(*int32)(unsafe.Add(a, uint32(O)))
	gx = lM
dt:
	gy = *(*int32)(unsafe.Add(a, uint32(gx+56)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = gy
	gz = gy
	goto cZ
ds:
	gx = O
	goto dt
c0:
	b0 = al
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = base.B2i32(b0 == 17889008)
	if b0 == 17889008 {
		eu = lO
		gB = b0
		goto c5
	}
	gA = b0 + 52
	er = *(*int32)(unsafe.Add(a, uint32(gA)))
	if er != 0 {
		b0 = er
		goto du
	}
	es = gA
	et = er
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn2371(m, N, 17889008)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		aK = es
		aL = O
		aM = et
		aN = ab
		aO = N
		aP = am
		aQ = 4
		goto d
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	if ab != 0 {
		goto dv
	}
	lT = *(*int32)(unsafe.Add(a, uint32(O)))
	gC = lT
dw:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(gC+60))))
	gH = eu
	ev = 12
	gI = ab
	gJ = N
	gK = am
	ew = lU
	goto df
dv:
	gC = O
	goto dw
c8:
	b1 = aa + 4
	b2 = aa + 12
	goto c9
da:
	m.StepsLeft = b - 1
	lX = Fn5171(m, cI, aa, b1, b2)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		aK = b1
		aL = cI
		aM = cJ
		aN = b2
		aO = cK
		aP = cL
		aQ = 5
		goto d
	}
	cM = lX
	goto db
dc:
	gF = cJ
	gG = cM
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(ev+aa))) = ew
	gL = 1
	goto dh
di:
	m.StepsLeft = b - 1
	Fn2372(m, b3, 16813977)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		aK = cN
		aL = b3
		aM = cO
		aN = cP
		aO = cQ
		aP = cR
		aQ = 6
		goto d
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	gV = 0
	if eQ == gV {
		e4 = gV
		goto p
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cS = base.B2i32(gW != 2)
	aT = gW
	goto bP
bQ:
	if cS != 0 {
		b5 = base.B2i32(aT&1 == 0)
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = 1
	mk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = mk
	c1 = cS
	c2 = R
	c3 = aT
	cb = H
	cc = ac
	goto e
bS:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(aS == 1) != 0 {
		goto dx
	}
	gY = aT
dy:
	I = gY
	goto bT
dx:
	m.StepsLeft = b - 1
	mn = Fn4254(m, aT)
	a = m.M
	b = m.StepsLeft
	gX = 1
	mo = m.G1
	if mo == gX {
		aV = an
		aW = ao
		aX = b4
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b5
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = aT
		ba = H
		bb = F
		bc = S
		bd = ac
		be = gX
		goto c
	}
	gY = mn
	goto dy
bU:
	*(*int32)(unsafe.Add(a, uint32(b4))) = I
	eR = base.B2i32(I < 0)
	goto bV
bW:
	if eR != 0 {
		ms = *(*int32)(unsafe.Add(a, uint32(e)+20))
		mt = *(*int32)(unsafe.Add(a, uint32(e)+28))
		eS = mt
		T = ms
		goto bX
	}
	mr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = mr
	eZ = b5
	goto cb
bY:
	if eS == 0 {
		goto dz
	}
	gZ = 2
	if T == gZ {
		cY = gZ
		eY = T
		goto o
	}
	cT = base.B2i32(T&1 == 0)
	goto bZ
dz:
	cY = T
	eY = T
	goto o
b0:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(aS == 2) != 0 {
		goto dA
	}
	g0 = cT
dB:
	cU = g0
	goto b1
dA:
	m.StepsLeft = b - 1
	mx = Fn4254(m, T)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		aV = an
		aW = ao
		aX = cT
		aY = ap
		aZ = aq
		a0 = ar
		a1 = T
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = I
		ba = H
		bb = F
		bc = S
		bd = ac
		be = 2
		goto c
	}
	g0 = mx
	goto dB
b2:
	cV = base.B2i32(cU+1073741825 < 0)
	b6 = cU + 1
	goto b3
b5:
	eT = 0
	mC = m.G1
	if mC == 2 {
		goto dC
	}
	b7 = b6
	g2 = eT
	g3 = eT
dD:
	mK = m.G1
	if mK == 2 {
		goto dE
	}
	g4 = eT
dF:
	mR = m.G1
	if mR == 0 {
		goto dG
	}
	cW = g2
	cX = g3
dH:
	mT = m.G1
	g6 = 0
	if base.B2i32(mT == g6)|base.B2i32(g4 == g6) != 0 {
		goto dI
	}
	aU = cW
dJ:
	mW = m.G1
	if mW == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m7 = m.G1
	if m7 == 1 {
		aV = an
		aW = ao
		aX = cV
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b6
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = I
		ba = H
		bb = F
		bc = S
		bd = ac
		be = 3
		goto c
	}
	hb = ha
	goto b6
dC:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 12
	mG = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(eU)))
	mI = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	b7 = mH
	g2 = mI
	g3 = mJ
	goto dD
dL:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = 0
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = b7
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = cX
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 12
	ha = 0
	goto s
dE:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	g4 = mQ
	goto dF
dG:
	g5 = b7 >> 31
	mS = *(*int32)(unsafe.Add(a, _consts[2]))
	cW = mS
	cX = g5 ^ b7 - g5
	goto dH
dI:
	eV = 1
	m.StepsLeft = b - 1
	mU = Fn1604(m, cW, eV, eV)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == eV {
		goto dL
	}
	aU = mU
	goto dJ
dK:
	eW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eW&16384 != 0 {
		goto dM
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = cX
	g8 = eW
	g9 = 1
dN:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = g9
	if b7 < 0 {
		goto dO
	}
dP:
	ha = aU
	goto s
dM:
	g7 = eW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aU))) = g7
	g8 = g7
	g9 = cX
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(aU))) = g8 & -8193
	goto dP
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto b8
b9:
	hd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hd
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cY
	he = hd
	goto ca
cc:
	if ac != 0 {
		ca = bu
		c1 = eZ
		c2 = R
		c3 = I
		cb = H
		cc = ac
		goto e
	}
	nb = base.B2i32(4294967292 < uint32(I-2))
	if 4294967292 < uint32(I-2) {
		ca = bu
		c1 = nb
		c2 = R
		c3 = I
		cb = H
		cc = ac
		goto e
	}
	nc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b8 = nd
	b9 = nc
	goto cd
ce:
	hf = 1
	m.StepsLeft = b - 1
	nf = Fn5172(m, bu, b9, b8, H, S, F, hf)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == hf {
		aV = an
		aW = ao
		aX = bu
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b8
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = I
		ba = H
		bb = F
		bc = S
		bd = b9
		be = 4
		goto c
	}
	cZ = nf
	goto cf
cg:
	ni = base.B2i32(cZ != 6)
	if cZ != 6 {
		e0 = H
		goto g
	}
	hg = *(*int32)(unsafe.Add(a, uint32(H)))
	nj = base.B2i32(F < hg)
	if F < hg {
		e0 = nj
		goto g
	}
	hh = *(*int32)(unsafe.Add(a, uint32(S)))
	nk = base.B2i32(F < hh)
	if F < hh {
		e0 = nk
		goto g
	}
	e4 = 6
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	nl = *(*int32)(unsafe.Add(a, _consts[18]))
	e1 = ni
	c0 = nl
	e2 = e0
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn2345(m, c0, 16865597, e)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		aV = an
		aW = ao
		aX = e1
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b8
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = c0
		a9 = I
		ba = e2
		bb = F
		bc = S
		bd = b9
		be = 5
		goto c
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	nq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	e3 = nr
	c4 = nq
	goto cm
cn:
	m.StepsLeft = b - 1
	nt = Fn5172(m, ca, c4, e3, cb, S, F, cc)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		aV = an
		aW = ao
		aX = ca
		aY = ap
		aZ = aq
		a0 = ar
		a1 = e3
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = c4
		a9 = c3
		ba = cb
		bb = F
		bc = S
		bd = cc
		be = 6
		goto c
	}
	hi = nt
	goto co
cp:
	m.G0 = e + 32
	e5 = an
	e6 = ao
	hj = ap
	e7 = aq
	e8 = ar
	e9 = as
	fa = at
	fb = au
	hk = av
	fc = aw
	hl = e4
	goto q
L:
	switch bv {
	case 0:
		bk = ax
		d9 = cd
		fZ = bv
		bP = ce
		f0 = J
		bQ = cf
		bR = c5
		bS = bw
		goto bn
	default:
	case 2:
		l = ax
		n = cd
		h = bv
		o = ce
		p = J
		q = cf
		i = c
		r = c5
		s = d
		t = bw
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fd == 0 {
		jX = ax
		jY = cd
		jZ = bv
		j0 = ce
		j1 = J
		j2 = cf
		j3 = c
		j4 = fd
		j5 = d
		j6 = bw
		goto bt
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ho&8192 != 0 {
		goto dQ
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	hp = nH
dR:
	U = hm
	bf = hn
	ae = hp
	c6 = base.B2i32(hm|hn < 0)
	j = fd
	goto M
dQ:
	hp = int32(uint32(ho)>>15) & 127
	goto dR
N:
	if c6 == 0 {
		goto dS
	}
	hq = c6
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	hs = bf
	ht = ae
	hu = hq
	hv = bw
dU:
	ch = 0
	c9 = hs
	bg = ht
	bh = hu
	bi = hv
	goto O
dV:
	c7 = ae - U
	if ae < U+bf {
		goto dW
	}
	c8 = bf
dX:
	hr = base.B2i32(ae < bf)
	if ae < bf {
		goto dY
	}
	cg = c8
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	if cg != 0 {
		K = ax
		V = U
		cl = cg
		ij = hr
		P = J
		af = c7
		ag = c8
		goto ac
	}
	hs = cg
	ht = hr
	hu = c7
	hv = c8
	goto dU
dS:
	nJ = base.B2i32(U <= ae)
	if U <= ae {
		goto dV
	}
	hq = nJ
	goto dT
dW:
	c8 = c7
	goto dX
dY:
	cg = c7
	goto dZ
P:
	hw = nK
	goto Q
R:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 1) != 0 {
		goto d0
	}
	fi = c9
d1:
	ot = m.G1
	if ot == 0 {
		l = ch
		n = U
		h = fi
		o = bg
		p = J
		q = bh
		i = c
		r = j
		s = d
		t = bi
		goto a
	}
	fj = fi
	goto S
d0:
	da = 0
	nM = m.G1
	if nM == 2 {
		goto d2
	}
	by = J
	db = 8199
	dc = 24
	hx = da
	hy = da
	hz = da
d3:
	nX = m.G1
	if nX == 2 {
		goto d4
	}
	fe = da
d5:
	n4 = m.G1
	if n4 == 0 {
		goto d6
	}
	de = hx
	ci = hy
	ff = hz
d7:
	n9 = m.G1
	hC = 0
	if base.B2i32(n9 == hC)|base.B2i32(fe == hC) != 0 {
		goto d8
	}
	ay = dc
d9:
	oc = m.G1
	od = m.G1
	if od != 0 {
		goto ea
	}
	hE = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if ay&3 != 0 {
		fg = by
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bz&31 != 26 {
		fg = bz
		goto h
	}
	if bz&127002 == 53274 {
		fg = bz
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz & -131078
	hG = bz
	hH = hE
	hI = ci
eb:
	of = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	hJ = hG
	hK = hH
	hL = hI
	hM = base.B2i32(of&64 == 0)
ec:
	if hM != 0 {
		goto ed
	}
	hN = 1
ee:
	if hN != 0 {
		goto ef
	}
eg:
	oi = m.G1
	if oi == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hV = 1
	os = m.G1
	if os == hV {
		v = ch
		w = U
		x = c9
		y = bg
		z = J
		A = bh
		B = c
		C = j
		D = bi
		E = hV
		goto b
	}
	fi = hU
	goto d1
d2:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 24
	nQ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(bx)))
	nS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	nW = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = nR
	db = nW
	dc = nS
	hx = nT
	hy = nU
	hz = nV
	goto d3
u:
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = hT
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 4
	oo = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = hP
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = hR
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = hS
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = ff
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 24
	hU = 0
	goto t
d4:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	fe = n3
	goto d5
d6:
	n5 = m.G0
	dd = n5 - 16
	m.G0 = dd
	hA = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = hA
	hB = 12
	n6 = *(*int32)(unsafe.Add(a, uint32(hA+28)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+hB)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+328)))
	de = dd
	ci = n8
	ff = dd + hB
	goto d7
d8:
	hD = 1
	m.StepsLeft = b - 1
	oa = Fn2812(m, ci, by, db, hD, dc, ff)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == hD {
		hP = by
		hQ = db
		hR = dc
		hS = ci
		hT = 0
		goto u
	}
	ay = oa
	goto d9
ea:
	hJ = by
	hK = db
	hL = ci
	hM = by
	goto ec
h:
	df = int32(uint32(hE-12) >> 2)
	fh = 127
	oe = base.B2i32(uint32(df) < uint32(fh))
	if uint32(df) < uint32(fh) {
		goto ei
	}
	hF = fh
ej:
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = hF<<19 | 1610612736
	hG = fg
	hH = df
	hI = oe
	goto eb
ei:
	hF = df
	goto ej
ed:
	hN = oc
	goto ee
ef:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(fe == 1) != 0 {
		goto ek
	}
el:
	goto eg
ek:
	m.StepsLeft = b - 1
	Fn2813(m, ay)
	a = m.M
	b = m.StepsLeft
	hO = 1
	oh = m.G1
	if oh == hO {
		hP = hJ
		hQ = hK
		hR = ay
		hS = hL
		hT = hO
		goto u
	}
	goto el
eh:
	m.G0 = de + 16
	hU = ay
	goto t
T:
	hW = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hW
	dg = hW
	goto U
V:
	fk = 0
	ow = m.G1
	if ow == 2 {
		goto em
	}
	fl = dg
	dh = J
	di = 7
	dj = 24
	hX = fk
	hY = fk
en:
	oH = m.G1
	if oH == 2 {
		goto eo
	}
	fm = fk
ep:
	oO = m.G1
	if oO == 0 {
		goto eq
	}
	dk = fl
	dl = hX
	fo = hY
er:
	oT = m.G1
	h0 = 0
	if base.B2i32(oT == h0)|base.B2i32(fm == h0) != 0 {
		goto es
	}
	az = dk
et:
	oW = m.G1
	oX = m.G1
	if oX != 0 {
		goto eu
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if az&3 != 0 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm&31 != 26 {
		goto i
	}
	if dm&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dm & -131078
	h4 = dm
	h5 = h2
ev:
	oZ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	h6 = h4
	h7 = h5
	h8 = base.B2i32(oZ&64 == 0)
ew:
	if h8 != 0 {
		goto ex
	}
	h9 = 1
ey:
	if h9 != 0 {
		goto ez
	}
eA:
	o2 = m.G1
	if o2 == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pc = m.G1
	if pc == 1 {
		v = dg
		w = U
		x = fj
		y = bg
		z = J
		A = bh
		B = c
		C = j
		D = bi
		E = 2
		goto b
	}
	bD = ig
	goto W
em:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 24
	oA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, uint32(bB)))
	oC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	oE = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	oF = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	oG = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fl = oB
	dh = oG
	di = oC
	dj = oD
	hX = oE
	hY = oF
	goto en
w:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = ie
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ib
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ic
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = id
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = fo
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 24
	ig = 0
	goto v
eo:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	fm = oN
	goto ep
eq:
	oP = m.G0
	fn = oP - 16
	m.G0 = fn
	hZ = 12
	oQ = *(*int32)(unsafe.Add(a, uint32(fl+28)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ+hZ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR+328)))
	dk = oS
	dl = fn
	fo = fn + hZ
	goto er
es:
	h1 = 1
	m.StepsLeft = b - 1
	oU = Fn2812(m, dk, dh, di, h1, dj, fo)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == h1 {
		ib = dk
		ic = di
		id = dj
		ie = 0
		goto w
	}
	az = oU
	goto et
eu:
	h6 = di
	h7 = dj
	h8 = dh
	goto ew
i:
	dn = int32(uint32(h2-12) >> 2)
	fp = 127
	oY = base.B2i32(uint32(dn) < uint32(fp))
	if uint32(dn) < uint32(fp) {
		goto eC
	}
	h3 = fp
eD:
	*(*int32)(unsafe.Add(a, uint32(az+8))) = h3<<19 | 1610612736
	h4 = oY
	h5 = dn
	goto ev
eC:
	h3 = dn
	goto eD
ex:
	h9 = oW
	goto ey
ez:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(fm == 1) != 0 {
		goto eE
	}
eF:
	goto eA
eE:
	m.StepsLeft = b - 1
	Fn2813(m, az)
	a = m.M
	b = m.StepsLeft
	ia = 1
	o1 = m.G1
	if o1 == ia {
		ib = az
		ic = h6
		id = h7
		ie = ia
		goto w
	}
	goto eF
eB:
	m.G0 = dl + 16
	ig = az
	goto v
X:
	ih = bD + 20
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = bD + 12
	*(*int64)(unsafe.Add(a, uint32(ii))) = 0
	cj = ih
	ck = ii
	goto Y
Z:
	m.StepsLeft = b - 1
	pf = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		v = cj
		w = ck
		x = bD
		y = bg
		z = J
		A = bh
		B = c
		C = j
		D = bi
		E = 3
		goto b
	}
	do = pf
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	*(*int32)(unsafe.Add(a, uint32(cj))) = do
	l = cj
	n = ck
	h = bD
	o = bg
	p = do
	q = bh
	i = c
	r = j
	s = d
	t = bi
	goto a
ad:
	cm = ij
	goto ae
af:
	il = pi
	goto ag
ah:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(d == 4) != 0 {
		goto eG
	}
	fq = cl
eH:
	pn = m.G1
	if pn == 0 {
		l = K
		n = V
		h = fq
		o = cm
		p = P
		q = af
		i = c
		r = j
		s = d
		t = ag
		goto a
	}
	bE = fq
	goto ai
eG:
	m.StepsLeft = b - 1
	pl = Fn1440(m, K, P, V, cl)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		v = K
		w = V
		x = cl
		y = cm
		z = P
		A = af
		B = c
		C = j
		D = ag
		E = 4
		goto b
	}
	fq = pl
	goto eH
aj:
	dp = cm
	goto ak
al:
	if dp != 0 {
		bj = K
		fH = V
		dL = bE
		jc = dp
		dM = P
		ah = j
		goto aJ
	}
	cn = 0
	goto am
an:
	im = pq
	goto ao
ap:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(d == 5) != 0 {
		goto eI
	}
	fv = bE
eJ:
	p9 = m.G1
	if p9 == 0 {
		aC = fv
		i8 = cn
		dG = P
		dH = j
		goto aB
	}
	fw = fv
	goto aq
eI:
	dq = 0
	ps = m.G1
	if ps == 2 {
		goto eK
	}
	bG = P
	dr = 8199
	ds = 24
	in = dq
	io = dq
	ip = dq
eL:
	pD = m.G1
	if pD == 2 {
		goto eM
	}
	fr = dq
eN:
	pK = m.G1
	if pK == 0 {
		goto eO
	}
	du = in
	co = io
	fs = ip
eP:
	pP = m.G1
	is = 0
	if base.B2i32(pP == is)|base.B2i32(fr == is) != 0 {
		goto eQ
	}
	aA = ds
eR:
	pS = m.G1
	pT = m.G1
	if pT != 0 {
		goto eS
	}
	iu = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if aA&3 != 0 {
		ft = bG
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bH&31 != 26 {
		ft = bH
		goto j
	}
	if bH&127002 == 53274 {
		ft = bH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bH & -131078
	iw = bH
	ix = iu
	iy = co
eT:
	pV = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	iz = iw
	iA = ix
	iB = iy
	iC = base.B2i32(pV&64 == 0)
eU:
	if iC != 0 {
		goto eV
	}
	iD = 1
eW:
	if iD != 0 {
		goto eX
	}
eY:
	pY = m.G1
	if pY == 0 {
		goto eZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	p8 = m.G1
	if p8 == 1 {
		v = K
		w = V
		x = bE
		y = cn
		z = P
		A = af
		B = c
		C = j
		D = ag
		E = 5
		goto b
	}
	fv = iK
	goto eJ
eK:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 24
	pw = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(bF)))
	py = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = px
	dr = pC
	ds = py
	in = pz
	io = pA
	ip = pB
	goto eL
y:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = iJ
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = iF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = iG
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = iH
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = iI
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = fs
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 24
	iK = 0
	goto x
eM:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 4
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	fr = pJ
	goto eN
eO:
	pL = m.G0
	dt = pL - 16
	m.G0 = dt
	iq = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = iq
	ir = 12
	pM = *(*int32)(unsafe.Add(a, uint32(iq+28)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM+ir)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN+328)))
	du = dt
	co = pO
	fs = dt + ir
	goto eP
eQ:
	it = 1
	m.StepsLeft = b - 1
	pQ = Fn2812(m, co, bG, dr, it, ds, fs)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == it {
		iF = bG
		iG = dr
		iH = ds
		iI = co
		iJ = 0
		goto y
	}
	aA = pQ
	goto eR
eS:
	iz = bG
	iA = dr
	iB = co
	iC = bG
	goto eU
j:
	dv = int32(uint32(iu-12) >> 2)
	fu = 127
	pU = base.B2i32(uint32(dv) < uint32(fu))
	if uint32(dv) < uint32(fu) {
		goto e0
	}
	iv = fu
e1:
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = iv<<19 | 1610612736
	iw = ft
	ix = dv
	iy = pU
	goto eT
e0:
	iv = dv
	goto e1
eV:
	iD = pS
	goto eW
eX:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(fr == 1) != 0 {
		goto e2
	}
e3:
	goto eY
e2:
	m.StepsLeft = b - 1
	Fn2813(m, aA)
	a = m.M
	b = m.StepsLeft
	iE = 1
	pX = m.G1
	if pX == iE {
		iF = iz
		iG = iA
		iH = aA
		iI = iB
		iJ = iE
		goto y
	}
	goto e3
eZ:
	m.G0 = du + 16
	iK = aA
	goto x
ar:
	iL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iL
	dw = iL
	goto as
at:
	fx = 0
	qc = m.G1
	if qc == 2 {
		goto e4
	}
	fy = dw
	dx = P
	dy = 7
	dz = 24
	iM = fx
	iN = fx
e5:
	qn = m.G1
	if qn == 2 {
		goto e6
	}
	fz = fx
e7:
	qu = m.G1
	if qu == 0 {
		goto e8
	}
	dA = fy
	dB = iM
	fB = iN
e9:
	qz = m.G1
	iP = 0
	if base.B2i32(qz == iP)|base.B2i32(fz == iP) != 0 {
		goto fa
	}
	aB = dA
fb:
	qC = m.G1
	qD = m.G1
	if qD != 0 {
		goto fc
	}
	iR = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if aB&3 != 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dC&31 != 26 {
		goto k
	}
	if dC&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC & -131078
	iT = dC
	iU = iR
fd:
	qF = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	iV = iT
	iW = iU
	iX = base.B2i32(qF&64 == 0)
fe:
	if iX != 0 {
		goto ff
	}
	iY = 1
fg:
	if iY != 0 {
		goto fh
	}
fi:
	qI = m.G1
	if qI == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qS = m.G1
	if qS == 1 {
		v = K
		w = V
		x = fw
		y = dw
		z = P
		A = af
		B = c
		C = j
		D = ag
		E = 6
		goto b
	}
	cp = i4
	goto au
e4:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 24
	qg = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	qi = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	qm = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fy = qh
	dx = qm
	dy = qi
	dz = qj
	iM = qk
	iN = ql
	goto e5
A:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = i3
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = i0
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = i2
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = fB
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 24
	i4 = 0
	goto z
e6:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	fz = qt
	goto e7
e8:
	qv = m.G0
	fA = qv - 16
	m.G0 = fA
	iO = 12
	qw = *(*int32)(unsafe.Add(a, uint32(fy+28)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw+iO)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx+328)))
	dA = qy
	dB = fA
	fB = fA + iO
	goto e9
fa:
	iQ = 1
	m.StepsLeft = b - 1
	qA = Fn2812(m, dA, dx, dy, iQ, dz, fB)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == iQ {
		i0 = dA
		i1 = dy
		i2 = dz
		i3 = 0
		goto A
	}
	aB = qA
	goto fb
fc:
	iV = dy
	iW = dz
	iX = dx
	goto fe
k:
	dD = int32(uint32(iR-12) >> 2)
	fC = 127
	qE = base.B2i32(uint32(dD) < uint32(fC))
	if uint32(dD) < uint32(fC) {
		goto fk
	}
	iS = fC
fl:
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = iS<<19 | 1610612736
	iT = qE
	iU = dD
	goto fd
fk:
	iS = dD
	goto fl
ff:
	iY = qC
	goto fg
fh:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(fz == 1) != 0 {
		goto fm
	}
fn:
	goto fi
fm:
	m.StepsLeft = b - 1
	Fn2813(m, aB)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	qH = m.G1
	if qH == iZ {
		i0 = aB
		i1 = iV
		i2 = iW
		i3 = iZ
		goto A
	}
	goto fn
fj:
	m.G0 = dB + 16
	i4 = aB
	goto z
av:
	i5 = cp + 20
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = cp + 12
	*(*int64)(unsafe.Add(a, uint32(i6))) = 4294967296
	dE = i6
	dF = i5
	goto aw
ax:
	i7 = 1
	m.StepsLeft = b - 1
	qV = Fn2889(m, i7, 4)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == i7 {
		v = K
		w = V
		x = cp
		y = dE
		z = dF
		A = af
		B = c
		C = j
		D = ag
		E = 7
		goto b
	}
	fD = qV
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	*(*int32)(unsafe.Add(a, uint32(dF))) = fD
	goto aA
aC:
	i9 = aC + 12
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if qZ&32 != 0 {
		goto fo
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(K+20)))
	ja = q0
fp:
	fE = *(*int32)(unsafe.Add(a, uint32(ja+V<<2)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = fE
	cq = fE
	dI = base.B2i32(fE == 0)
	dJ = i9
	goto aD
fo:
	ja = K + 12
	goto fp
aE:
	if dI != 0 {
		dK = dI
		goto l
	}
	fF = cq & 3
	if fF != 0 {
		dK = fF
		goto l
	}
	fG = fF
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2819(m, aC, cq)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		v = cq
		w = fG
		x = aC
		y = dJ
		z = dG
		A = af
		B = c
		C = dH
		D = ag
		E = 8
		goto b
	}
	goto aH
aI:
	q5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	jb = q5&-4161537 | 32768
	*(*int32)(unsafe.Add(a, uint32(aC))) = jb
	l = jb
	n = dK
	h = aC
	o = dJ
	p = dG
	q = af
	i = c
	r = dH
	s = d
	t = ag
	goto a
aK:
	jd = dL - 1
	je = 0
	jf = je - dL
	if uint32(jf) < uint32(ah) {
		goto fq
	}
	jg = jf
fr:
	if ah < 0 {
		goto fs
	}
	cr = ah
ft:
	if cr <= 0 {
		goto fu
	}
	jh = je
fv:
	ji = cr >> 31
	jj = cr ^ ji
	fI = jj - ji
	q7 = base.I32_div_s(jd+fI, fI)
	fJ = fI
	fK = jj
	bL = cr
	k = q7
	bM = jh + fH
	goto aL
fq:
	jg = ah
	goto fr
fs:
	cr = jg
	goto ft
fu:
	jh = jd
	goto fv
aM:
	m.StepsLeft = b - 1
	q9 = Fn1414(m, dM, k)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		v = bj
		w = fJ
		x = fK
		y = bL
		z = dM
		A = k
		B = c
		C = ah
		D = bM
		E = 9
		goto b
	}
	g = q9
	goto aN
aO:
	jk = *(*int32)(unsafe.Add(a, uint32(g)))
	dN = jk
	dO = base.B2i32(jk&8192 == 0)
	goto aP
aQ:
	if dO != 0 {
		cu = bj
		jA = dN
		dW = bL
		fT = dO
		fU = ah
		dX = bM
		goto a7
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if rd&32 != 0 {
		goto fw
	}
	re = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	jl = re
fx:
	dP = jl
	dQ = base.B2i32(k <= 0)
	goto aR
fw:
	jl = bj + 12
	goto fx
aS:
	if dQ != 0 {
		jy = dP
		dV = dN
		fP = bL
		fQ = dQ
		fR = ah
		fS = bM
		goto a5
	}
	jm = 2
	jn = g + 12
	jo = k
	jp = bM<<(uint(jm)%32) + dP
	dR = bL << (uint(jm) % 32)
	goto aT
aV:
	fL = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fL
	bN = fL
	dT = base.B2i32(fL == 0)
	goto aW
aX:
	if dT != 0 {
		dU = dT
		goto m
	}
	fM = bN & 3
	if fM != 0 {
		dU = fM
		goto m
	}
	fN = fM
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2819(m, g, bN)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		v = bN
		w = cs
		x = g
		y = dS
		z = ct
		A = k
		B = c
		C = dR
		D = fN
		E = 10
		goto b
	}
	goto a0
a1:
	js = ct + dR
	jt = cs + 4
	fO = dS - 1
	if fO != 0 {
		jq = bN
		cs = jt
		dS = fO
		ct = js
		jr = dU
		goto aU
	}
	ju = jt
	jv = fO
	jw = js
	goto a2
a3:
	rm = *(*int32)(unsafe.Add(a, uint32(g)))
	jx = rm
	goto a4
a6:
	jz = dV&-4161537 | k<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = jz
	l = jz
	n = dV
	h = g
	o = fP
	p = fQ
	q = k
	i = c
	r = fR
	s = d
	t = fS
	goto a
a8:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	if rp&32 != 0 {
		goto fy
	}
	rq = *(*int32)(unsafe.Add(a, uint32(cu+20)))
	jB = rq
fz:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	dY = jB
	dZ = base.B2i32(k <= 0)
	goto a9
fy:
	jB = cu + 12
	goto fz
ba:
	if dZ != 0 {
		jN = dY
		d4 = dZ
		d5 = dW
		d6 = fT
		d7 = fU
		d8 = dX
		goto bl
	}
	jC = 2
	rs = *(*int32)(unsafe.Add(a, uint32(g+20)))
	jD = rs
	jE = k
	jF = dX<<(uint(jC)%32) + dY
	d0 = dW << (uint(jC) % 32)
	goto bb
bd:
	fV = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = fV
	bO = fV
	d2 = base.B2i32(fV == 0)
	goto be
bf:
	if d2 != 0 {
		d3 = d2
		goto n
	}
	fW = bO & 3
	if fW != 0 {
		d3 = fW
		goto n
	}
	fX = fW
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2819(m, g, bO)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		v = bO
		w = cv
		x = g
		y = d1
		z = cw
		A = k
		B = c
		C = d0
		D = fX
		E = 11
		goto b
	}
	goto bi
bj:
	jI = cw + d0
	jJ = cv + 4
	fY = d1 - 1
	if fY != 0 {
		jG = bO
		cv = jJ
		d1 = fY
		cw = jI
		jH = d3
		goto bc
	}
	jK = jJ
	jL = fY
	jM = jI
	goto bk
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	jO = *(*int32)(unsafe.Add(a, uint32(g)))
	if jO&8192 == 0 {
		jQ = g + 12
		*(*int32)(unsafe.Add(a, uint32(jQ))) = k
		l = jQ
		n = d4
		h = g
		o = d5
		p = d6
		q = k
		i = c
		r = d7
		s = d
		t = d8
		goto a
	}
	jP = jO&-4161537 | k<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	l = jP
	n = d4
	h = g
	o = d5
	p = d6
	q = k
	i = c
	r = d7
	s = d
	t = d8
	goto a
bo:
	m.StepsLeft = b - 1
	rA = Fn4254(m, d9)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		v = bk
		w = d9
		x = fZ
		y = bP
		z = f0
		A = bQ
		B = c
		C = bR
		D = bS
		E = 12
		goto b
	}
	ai = rA
	goto bp
bq:
	jR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if jR&8192 != 0 {
		goto fA
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	rE = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bT = rD
	bU = rE
fB:
	f1 = 2
	if bU == 0 {
		l = bU
		n = ai
		h = f1
		o = bP
		p = bT
		q = bQ
		i = c
		r = bR
		s = d
		t = bS
		goto a
	}
	if ai < 0 {
		goto fC
	}
	rG = base.B2i32(bU <= ai)
	if bU <= ai {
		l = rG
		n = ai
		h = f1
		o = bP
		p = bT
		q = bQ
		i = c
		r = bR
		s = d
		t = bS
		goto a
	}
	f2 = ai
fD:
	jS = bT + f2<<2
	rH = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = jS
	jU = f2
	jV = rH
	jW = bT
	goto br
fA:
	bT = bk + 12
	bU = int32(uint32(jR)>>15) & 127
	goto fB
fC:
	ea = bU + ai
	rF = base.B2i32(0 <= ea)
	if 0 <= ea {
		f2 = ea
		goto fD
	}
	l = rF
	n = ea
	h = f1
	o = bP
	p = bT
	q = bQ
	i = c
	r = bR
	s = d
	t = bS
	goto a
bs:
	m.G0 = i + 32
	m.StepsLeft = b
	return h
bu:
	rK = *(*int32)(unsafe.Add(a, _consts[20]))
	f3 = rK
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2345(m, f3, 16825171, 0)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		v = f3
		w = jY
		x = jZ
		y = j0
		z = j1
		A = j2
		B = j3
		C = j4
		D = j6
		E = 13
		goto b
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fc, fd, fe, ff, fg, n, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, R, d, ap, c, k, g, s, e, t, z, bb int32
	var bc, bd, be, fv, fw, fx, fy, fz, fA, fB, aq, fC, cl, fD, fE, aa int32
	var bf, fF, cm, fG, cn, bg, j, h, f, I, fH, co, cp, cq, cr, J int32
	var S, bh, cs, ar, ct, cu, bi, cv, cw, cx, cy, cz, bj, cA, cB, cC int32
	var cD, cE, bk, cF, cG, fI, fJ, cH, cI, cJ, A, p, bl, u, fK, cK int32
	var T, cL, cM, cN, ab, cO, cP, bm, ac, fL, as, fM, cQ, fN, fO, cR int32
	var fP, fQ, cS, fR, fS, bn, cT, at, cU, fT, fU, cV, cW, au, cX, fV int32
	var bo, cY, cZ, c0, fW, c1, i, B, fX, bp, c2, fY, c3, v, ad, ae int32
	var bq, c4, c5, c6, c7, c8, br, c9, av, da, fZ, bs, bt, K, db, f0 int32
	var aw, dc, dd, f1, de, f2, df, f3, dg, ax, bu, dh, di, dj, dk, f4 int32
	var dl, f5, dm, ay, dn, az, do, dp, bv, dq, dr, ds, q, af, bw, bx int32
	var dt, du, by, U, ag, dv, dw, bz, dx, dy, dz, bA, aA, L, V, dA int32
	var dB, dC, bB, bC, N, aB, dD, W, aC, bD, dE, f6, dF, bE, dG, dH int32
	var dI, bF, dJ, F, dK, dL, dM, dN, dO, dP, dQ, bG, w, O, bH, f7 int32
	var f8, aD, f9, bI, aE, aF, dR, aG, aH, aI, bJ, bK, aJ, bL, ga, dS int32
	var gb, gc, gd, ge, gf, dT, gg, gh, bM, dU, gi, gj, gk, gl, gm, gn int32
	var gp, dV, gq, gr, aK, gs, bN, bO, gt, dW, gu, gv, gw, gx, gy, gz int32
	var gA, gB, dX, gC, gD, gE, dY, gF, gG, bP, dZ, bQ, aL, gH, d0, gI int32
	var gJ, gK, gL, gM, d1, gN, gO, bR, d2, gP, gQ, gR, gS, gT, gU, gV int32
	var d3, gW, gX, aM, gY, bS, bT, gZ, d4, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, d5, g8, g9, ha, hb, hc, bU, bV, bW, hd, d6, x, C, D, E int32
	var he, hf, d7, ah, hg, d8, d9, aN, ea, bX, eb, ec, ed, bY, ee, ef int32
	var eg, eh, aO, aP, aQ, bZ, aR, ei, ej, hh, ek, el, b0, hi, em, en int32
	var b1, b2, eo, aS, ep, hj, eq, aT, aU, hk, er, hl, es, b3, b4, X int32
	var b5, hm, et, hn, eu, l, G, r, ho, ev, ew, aV, ex, ey, P, ez int32
	var eA, H, ai, aW, eB, eC, eD, eE, eF, eG, eH, b6, eI, aX, eJ, eK int32
	var eL, eM, eN, aj, ak, al, Y, am, hp, eO, aY, eP, aZ, eQ, a0, a1 int32
	var hq, hr, eR, eS, eT, b7, eU, a2, a3, hs, ht, eV, eW, eX, eY, a4 int32
	var eZ, a5, a6, hu, hv, e0, e1, e2, e3, a7, a8, hw, hx, e4, e5, e6 int32
	var an, Q, hy, Z, hz, b8, b9, ca, cb, cc, cd, ce, cf, cg, hA, hB int32
	var hC, hD, hE, hF, o, hG, hH, hI int32
	var hJ, e7, hK, e8, hL, e9, fa, ch, ci, hM, cj, fb, a9, hN, ck, hO int64
	var ao, hP, ba int64
	_, _, _, _ = f4, f5, hf, hg
	y = 0
	fc = m.G1
	if fc == 2 {
		goto C
	}
	R = l0
	d = l1
	ap = l2
	c = l3
	k = l4
	g = l5
	s = l6
	e = l7
	t = y
	z = y
	bb = y
	bc = y
	bd = y
	be = y
D:
	fv = m.G1
	if fv == 2 {
		goto E
	}
	aq = y
F:
	fC = m.G1
	cl = 0
	if base.B2i32(fC == cl)|base.B2i32(aq == cl) != 0 {
		goto G
	}
H:
	fE = m.G1
	if fE == 0 {
		goto I
	}
	bg = ap
	j = bb
	h = bc
	f = bd
	I = be
J:
	fH = m.G1
	if fH == 0 {
		goto K
	}
	bJ = R
	bK = bg
	aJ = t
	bL = z
L:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aq == 1) != 0 {
		goto M
	}
N:
	gG = m.G1
	if gG == 0 {
		goto O
	}
	bP = bJ
	dZ = bK
	bQ = aJ
	aL = bL
P:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aq == 2) != 0 {
		goto Q
	}
R:
	hc = m.G1
	if hc == 0 {
		goto S
	}
	bU = bP
	bV = bQ
	bW = aL
p:
	hd = m.G1
	if hd != 0 {
		goto T
	}
	d6 = f << 1
U:
	x = d6
	C = d
	D = bV
	E = bW
a:
	he = m.G1
	if he == 0 {
		goto V
	}
	b3 = C
	b4 = D
	X = E
	b5 = I
q:
	hm = m.G1
	if hm == 0 {
		goto W
	}
	eu = b5
X:
	l = X
	G = j
	r = eu
b:
	ho = m.G1
	if ho == 0 {
		goto Y
	}
	eN = G
Z:
	aj = l
	ak = eN
	al = h
	Y = f
	am = r
e:
	hp = m.G1
	if hp == 0 {
		goto aa
	}
	an = al
	Q = Y
f:
	hy = m.G1
	if hy == 0 {
		goto ab
	}
	Z = Q
d:
	hz = m.G1
	if hz == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 56
	fg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	fi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(n)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(n)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+44))
	fs = *(*int32)(unsafe.Add(a, uint32(n)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+52))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = fh
	d = fu
	ap = fi
	c = fj
	k = fk
	g = fl
	s = fm
	e = fn
	t = fo
	z = fp
	bb = fq
	bc = fr
	bd = fs
	be = ft
	goto D
h:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cg
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = cd
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = cf
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 56
	m.StepsLeft = b
	return 0
E:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aq = fB
	goto F
G:
	m.StepsLeft = b - 1
	Fn1627(m, k, g, s, e, 1267)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		b8 = R
		b9 = ap
		ca = t
		cb = z
		cc = bb
		cd = bc
		ce = bd
		cf = be
		cg = 0
		goto h
	}
	goto H
I:
	aa = ap << 2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = d + aa
	fF = base.B2i32(uint32(bf) <= uint32(d))
	if uint32(bf) <= uint32(d) {
		goto ae
	}
	cm = aa - 4
	fG = *(*int32)(unsafe.Add(a, uint32(cm+d)))
	if fG == 0 {
		aa = cm
		goto ad
	}
ae:
	if aa != 0 {
		goto af
	}
	cn = 0
ag:
	bg = e & 1024
	j = bf
	h = aa
	f = cn
	I = fF
	goto J
af:
	cn = R
	goto ag
K:
	if bg != 0 {
		goto r
	}
	if f == 0 {
		goto ah
	}
	cr = 0
	if base.B2i32(s == cr)&base.B2i32(k == 1) == cr {
		goto ai
	}
	J = e & 112
	if g == 1 {
		S = y
		goto s
	}
	if J == 64 {
		S = y
		goto s
	}
	S = int32(uint32(e&16) >> 4)
s:
	bh = 0
	if base.B2i32(e&128 != bh)&base.B2i32(f <= bh) == bh {
		goto aj
	}
	switch g - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		A = J
	case 3:
		goto am
	}
c:
	if s != 0 {
		goto i
	}
	if e&3 != 2 {
		goto i
	}
	if A == 16 {
		goto i
	}
	p = k * g
	bl = 0
	if h == bl {
		T = bl
		goto j
	}
	u = h
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d+u-1))))
	if fK != 0 {
		goto ao
	}
	cK = u - 1
	if cK != 0 {
		u = cK
		goto an
	}
	T = 0
j:
	cL = p - T
	if cL != 0 {
		goto ap
	}
aq:
	cM = T
	cN = bl
	ab = 1
ar:
	if e&128 == 0 {
		an = ab
		Q = f
		goto f
	}
	if 0 <= f {
		an = ab
		Q = f
		goto f
	}
	if p == 0 {
		goto as
	}
	cO = p & 3
	cP = 0
	if uint32(p) < 4 {
		cT = cP
		goto t
	}
	bm = cP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = c + bm
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	as = -1
	fM = fL ^ as
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fM)
	cQ = ac + 1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	fO = fN ^ as
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(fO)
	cR = ac + 2
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	fQ = fP ^ as
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(fQ)
	cS = ac + 3
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	fS = fR ^ as
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(fS)
	bn = bm + 4
	if p&-4 != bn {
		bm = bn
		goto at
	}
	if cO != 0 {
		cT = bn
		goto t
	}
au:
	au = c
	cX = p
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bo = fV + 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bo)
	if bo == bo&255 {
		an = ab
		Q = f
		goto f
	}
	cY = 1
	cZ = cX - cY
	if cZ != 0 {
		au = au + cY
		cX = cZ
		goto av
	}
as:
	if cN == 0 {
		an = ab
		Q = f
		goto f
	}
	c0 = cM
aw:
	if p != c0-1 {
		goto k
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if fW == 1 {
		Z = f
		goto d
	}
k:
	m.StepsLeft = b
	return f << 1
ax:
	bJ = fX
	bK = A
	aJ = B
	bL = i
	goto L
r:
	ax = k * g
	if ax == 0 {
		goto ay
	}
	if h == 0 {
		goto az
	}
	if uint32(ax+c) <= uint32(c) {
		x = R
		C = d
		D = t
		E = z
		goto a
	}
	if I != 0 {
		x = R
		C = d
		D = t
		E = z
		goto a
	}
	f4 = base.B2i32(e&112 == 16)
	if e&112 == 16 {
		goto aA
	}
	dl = 0
aB:
	f5 = base.B2i32(e&3 == 1)
	if e&3 == 1 {
		goto aC
	}
	dm = g
aD:
	ay = s & 7
	dn = 0
	az = g - int32(uint32(s)>>3) - base.B2i32(ay != dn)
	do = 1
	dp = (k - do) * g
	if e&3 == 1 {
		goto aE
	}
	bv = dp
aF:
	if e&3 == 1 {
		goto aG
	}
	dq = 0
aH:
	dr = 8 - ay
	if ay != 0 {
		goto aI
	}
	ds = 0
aJ:
	fa = base.I64_extend_i32_u(ds)
	if e&112 == 16 {
		goto aK
	}
	q = 1
aL:
	af = c + dq
	bw = d
	bx = 0
	dt = t
	ch = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = af + dl
	if az != 0 {
		goto aN
	}
	aA = du
	L = bw
	V = bx
	dA = dt
	a9 = ch
aO:
	if ay != 0 {
		goto aP
	}
	bC = aA
	N = L
	aB = V
	dD = dA
	ao = a9
	W = az
aQ:
	if uint32(g) <= uint32(W) {
		w = dD
		goto u
	}
	aC = (g - W) & 7
	if aC == 0 {
		goto aR
	}
	bD = bC
	dE = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(f6)
	dF = bD + q
	bE = dE - 1
	if bE != 0 {
		bD = dF
		dE = bE
		goto aS
	}
	dG = dF
	dH = bE
	dI = aC + W
aT:
	if 4294967288 < uint32(W-g) {
		w = dH
		goto u
	}
	bF = dG
	dJ = g - dI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(F)
	dK = bF + q
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(F)
	dL = dK + q
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(F)
	dM = dL + q
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(F)
	dN = dM + q
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(F)
	dO = dN + q
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(F)
	dP = dO + q
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(F)
	dQ = dP + q
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(F)
	bG = dJ - 8
	if bG != 0 {
		bF = dQ + q
		dJ = bG
		goto aU
	}
	w = bG
u:
	O = base.B2i32(af != bv+c)
	if af != bv+c {
		af = af + dm
		bw = N
		bx = aB
		dt = w
		ch = ao
		goto aM
	}
	if uint32(j) <= uint32(N) {
		ba = ao
		bH = N
		goto v
	}
	if -33 < aB-65 {
		ba = ao
		bH = N
		goto v
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	ba = hP<<(uint(base.I64_extend_i32_u(aB))%64) | ao
	bH = N + 4
v:
	if base.B2i32(bH == j)&base.B2i32(uint64(ba) < 2) == 0 {
		goto aV
	}
	if ba != 1 {
		goto aW
	}
	f7 = base.B2i32(e&128 == 0)
	if e&128 == 0 {
		bU = f7
		bV = w
		bW = O
		goto p
	}
	f8 = base.B2i32(0 <= f)
	if 0 <= f {
		bU = f8
		bV = w
		bW = O
		goto p
	}
	if I != 0 {
		aE = d
		goto w
	}
	aD = d
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if f9 != 0 {
		aE = aD
		goto w
	}
	bI = aD + 4
	if uint32(bI) < uint32(j) {
		aD = bI
		goto aX
	}
	aE = bI
w:
	if h != aE-d+4 {
		aG = d
		aH = w
		aI = O
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	dR = base.B2i32((aF-1)&aF == 0)
	if (aF-1)&aF == 0 {
		x = -1
		C = dR
		D = w
		E = O
		goto a
	}
	aG = dR
	aH = w
	aI = O
l:
	x = -2
	C = aG
	D = aH
	E = aI
	goto a
ah:
	co = 0
	cp = k * g
	if cp == co {
		Z = co
		goto d
	}
	cq = 0
	base.MemoryFill(m, c, cq, cp)
	m.StepsLeft = b
	return cq
ai:
	A = e & 112
	goto c
aj:
	switch g - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
		A = J
		goto c
	case 3:
	}
	if c&3 != 0 {
		A = J
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = 16711935
	if S != 0 {
		goto a0
	}
	cw = bi
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)) % 32)
aZ:
	if c&1 != 0 {
		A = J
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = 8
	if S != 0 {
		goto a2
	}
	cu = ar
a3:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cu)
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)|base.B2i32(65535 < uint32(ar))) % 32)
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cs)
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)|base.B2i32(255 < uint32(cs))) % 32)
a2:
	cu = ar<<(uint(ct)%32) | int32(uint32(ar&65280)>>(uint(ct)%32))
	goto a3
a0:
	cw = base.I32_rotr(bi&cv, int32(8)) | base.I32_rotr(bi, int32(24))&cv
	goto a1
am:
	if c&3 != 0 {
		A = J
		goto c
	}
	hL = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e9 = 0 - hL
	bk = base.I32_wrap_i64(e9)
	cF = 16711935
	if S != 0 {
		goto a4
	}
	cG = bk
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if h != 8 {
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if fI != 1 {
		goto m
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if fJ != 0 {
		goto m
	}
	m.StepsLeft = b
	return -1
al:
	if c&1 != 0 {
		A = J
		goto c
	}
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e8 = 0 - hK
	bj = base.I32_wrap_i64(e8)
	cA = 8
	if S != 0 {
		goto a6
	}
	cB = bj
a7:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cB)
	cC = -2
	if uint64(e8) < 18446744073709486080 {
		goto a8
	}
	cD = -1
a9:
	if 4 < h {
		goto ba
	}
	cE = cD
bb:
	m.StepsLeft = b
	return cE
ak:
	hJ = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e7 = 0 - hJ
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e7)
	cx = -2
	if uint64(e7) < 18446744073709551360 {
		goto bc
	}
	cy = -1
bd:
	if 4 < h {
		goto be
	}
	cz = cy
bf:
	m.StepsLeft = b
	return cz
bc:
	cy = cx
	goto bd
be:
	cz = cx
	goto bf
a6:
	cB = bj<<(uint(cA)%32) | int32(uint32(bj&65280)>>(uint(cA)%32))
	goto a7
a8:
	cD = cC
	goto a9
ba:
	cE = cC
	goto bb
a4:
	cG = base.I32_rotr(bk&cF, int32(8)) | base.I32_rotr(bk, int32(24))&cF
	goto a5
m:
	cH = -2
	if uint64(e9) < 18446744069414584320 {
		goto bg
	}
	cI = -1
bh:
	if 4 < h {
		goto bi
	}
	cJ = cI
bj:
	m.StepsLeft = b
	return cJ
bg:
	cI = cH
	goto bh
bi:
	cJ = cH
	goto bj
i:
	if s|(c|g)&3 != 0 {
		goto r
	}
	c1 = 2
	i = k * int32(uint32(g)>>(uint(c1)%32))
	B = h >> (uint(c1) % 32)
	if uint32(B) <= uint32(i) {
		goto bk
	}
	fY = base.B2i32(1073741824 <= uint32(i))
	if 1073741824 <= uint32(i) {
		bP = fY
		dZ = A
		bQ = B
		aL = i
		goto P
	}
	if i == 0 {
		goto bl
	}
	c3 = i << 2
	if c3 != 0 {
		goto bm
	}
bn:
	v = 1
n:
	if e&128 == 0 {
		l = i
		G = j
		r = v
		goto b
	}
	if 0 <= f {
		l = i
		G = j
		r = v
		goto b
	}
	if i != 0 {
		goto bo
	}
bp:
	if uint32(B) <= uint32(i) {
		l = i
		G = j
		r = v
		goto b
	}
	b3 = d
	b4 = B
	X = i
	b5 = v
	goto q
t:
	at = c + cT
	cU = cO
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	fU = fT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(fU)
	cV = 1
	cW = cU - cV
	if cW != 0 {
		at = at + cV
		cU = cW
		goto bq
	}
	goto au
br:
	if e&128 == 0 {
		goto k
	}
	if f < 0 {
		c0 = u
		goto aw
	}
	goto k
bs:
	if p == 0 {
		goto br
	}
	if p != 0 {
		goto bt
	}
bu:
	cM = u
	cN = 1
	ab = 0
	goto ar
ao:
	if uint32(p) < uint32(u) {
		goto bs
	}
	if u == 0 {
		T = u
		goto j
	}
	base.MemoryCopy(m, c, d, u)
	T = u
	goto j
ap:
	base.MemoryFill(m, T+c, int32(0), cL)
	goto aq
bt:
	base.MemoryCopy(m, c, d, p)
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - c4
	c7 = ae + 1
	if uint32(i) <= uint32(c7) {
		l = i
		G = j
		r = v
		goto b
	}
	c8 = i - ae
	br = c8 - 2
	if (c8-1)&3 != 0 {
		goto bw
	}
	bt = c7
bx:
	if uint32(br) < 3 {
		l = i
		G = br
		r = v
		goto b
	}
	K = c + bt<<2
	db = i - bt
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f0 ^ aw
	dc = 4
	dd = K + dc
	f1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = f1 ^ aw
	de = K + 8
	f2 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = f2 ^ aw
	df = K + 12
	f3 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = f3 ^ aw
	dg = db - dc
	if dg != 0 {
		K = K + 16
		db = dg
		goto by
	}
	l = i
	G = br
	r = v
	goto b
bl:
	c6 = 0
	if base.B2i32(e&128 != c6)&base.B2i32(f < c6) != 0 {
		b3 = d
		b4 = B
		X = i
		b5 = I
		goto q
	}
	aj = i
	ak = base.B2i32(e&80 == 16)
	al = h
	Y = f
	am = 1
	goto e
bk:
	fX = base.B2i32(1073741824 <= uint32(B))
	if 1073741824 <= uint32(B) {
		goto ax
	}
	if h == 0 {
		goto x
	}
	if h == 0 {
		goto x
	}
	base.MemoryCopy(m, c, d, h)
x:
	bp = 0
	if B == i {
		v = bp
		goto n
	}
	c2 = i<<2 - h
	if c2 == 0 {
		v = bp
		goto n
	}
	base.MemoryFill(m, c+h, int32(0), c2)
	v = bp
	goto n
bm:
	base.MemoryCopy(m, c, d, c3)
	goto bn
bo:
	ad = c
	ae = 0
	bq = i + 3
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c4 != 0 {
		goto bv
	}
	c5 = ae + 1
	if i != c5 {
		ad = ad + 4
		ae = c5
		bq = bq + 3
		goto bz
	}
	goto bp
bw:
	c9 = 0
	av = ad + 4
	da = c9
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fZ ^ -1
	bs = da - 1
	if c9-bq&3 != bs {
		av = av + 4
		da = bs
		goto bA
	}
	bt = ae - bs + 1
	goto bx
ay:
	bu = 0
	if base.B2i32(e&128 != bu)&base.B2i32(f < bu) == bu {
		goto bB
	}
	if h != 4 {
		aG = d
		aH = t
		aI = z
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	di = base.B2i32(dh != 1)
	if dh != 1 {
		aG = di
		aH = t
		aI = z
		goto l
	}
	x = -1
	C = di
	D = t
	E = z
	goto a
bB:
	x = f << 1
	C = d
	D = t
	E = z
	goto a
az:
	dj = 0
	if ax == dj {
		Z = dj
		goto d
	}
	dk = 0
	base.MemoryFill(m, c, dk, ax)
	m.StepsLeft = b
	return dk
aA:
	dl = g - 1
	goto aB
aC:
	dm = 0 - g
	goto aD
aE:
	bv = dn
	goto aF
aG:
	dq = dp
	goto aH
aI:
	ds = dr
	goto aJ
aK:
	q = -1
	goto aL
aN:
	by = du
	U = bw
	ag = bx
	dv = az
	ci = ch
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(U) {
		goto y
	}
	if -33 < ag-65 {
		goto y
	}
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	bz = U + 4
	cj = hM<<(uint(base.I64_extend_i32_u(ag))%64) | ci
	dx = ag + 32
bD:
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cj)
	dy = by + q
	dz = dx - 8
	fb = int64(uint64(cj) >> 8)
	bA = dv - 1
	if bA != 0 {
		by = dy
		U = bz
		ag = dz
		dv = bA
		ci = fb
		goto bC
	}
	aA = dy
	L = bz
	V = dz
	dA = bA
	a9 = fb
	goto aO
y:
	if U == j {
		goto bE
	}
	dw = ag
bF:
	bz = U
	cj = ci
	dx = dw
	goto bD
bE:
	dw = 64
	goto bF
aP:
	if uint32(j) <= uint32(L) {
		goto z
	}
	if -33 < V-65 {
		goto z
	}
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	dC = L + 4
	ck = hN<<(uint(base.I64_extend_i32_u(V))%64) | a9
	bB = V + 32
bG:
	hO = ck & (int64(-1)<<(uint(fa)%64) ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(hO)
	bC = aA + q
	N = dC
	aB = bB - dr
	dD = bB
	ao = int64(uint64(ck) >> (uint(fa) % 64))
	W = az + do
	goto aQ
z:
	if L == j {
		goto bH
	}
	dB = V
bI:
	dC = L
	ck = a9
	bB = dB
	goto bG
bH:
	dB = 64
	goto bI
aR:
	dG = bC
	dH = aC
	dI = W
	goto aT
aV:
	x = f << 1
	C = d
	D = w
	E = O
	goto a
aW:
	x = f
	C = d
	D = w
	E = O
	goto a
M:
	dS = 0
	gb = m.G1
	if gb == 2 {
		goto bJ
	}
	bM = 4
	dU = dS
bK:
	gi = m.G1
	if gi == 2 {
		goto bL
	}
	dV = dS
bM:
	gq = m.G1
	if gq == 0 {
		goto bN
	}
	bN = bM
	bO = dU
bO:
	gt = m.G1
	dW = 0
	if base.B2i32(gt == dW)|base.B2i32(dV == dW) != 0 {
		goto bP
	}
bQ:
	gv = m.G1
	if gv == 0 {
		goto bR
	}
bS:
	dY = 1
	gF = m.G1
	if gF == dY {
		b8 = bJ
		b9 = bK
		ca = aJ
		cb = bL
		cc = j
		cd = h
		ce = f
		cf = I
		cg = dY
		goto h
	}
	goto N
bJ:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(dT)))
	gh = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bM = gg
	dU = gh
	goto bK
bT:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bN
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bO
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	goto bS
bL:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	dV = gp
	goto bM
bN:
	gr = m.G0
	aK = gr - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = bM
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	gs = *(*int32)(unsafe.Add(a, _consts[20]))
	bN = gs
	bO = aK
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn2345(m, bN, 16929902, bO)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bT
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	d0 = 0
	gI = m.G1
	if gI == 2 {
		goto bU
	}
	bR = 4
	d2 = d0
bV:
	gP = m.G1
	if gP == 2 {
		goto bW
	}
	d3 = d0
bX:
	gW = m.G1
	if gW == 0 {
		goto bY
	}
	bS = bR
	bT = d2
bZ:
	gZ = m.G1
	d4 = 0
	if base.B2i32(gZ == d4)|base.B2i32(d3 == d4) != 0 {
		goto b0
	}
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
b3:
	hb = m.G1
	if hb == 1 {
		b8 = bP
		b9 = dZ
		ca = bQ
		cb = aL
		cc = j
		cd = h
		ce = f
		cf = I
		cg = 2
		goto h
	}
	goto R
bU:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 8
	gM = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(d1)))
	gO = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	bR = gN
	d2 = gO
	goto bV
b4:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bS
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = bT
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 8
	goto b3
bW:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	d3 = gV
	goto bX
bY:
	gX = m.G0
	aM = gX - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	gY = *(*int32)(unsafe.Add(a, _consts[20]))
	bS = gY
	bT = aM
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2345(m, bS, 16929902, bT)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d6 = bU
	goto U
V:
	if k == 0 {
		goto o
	}
	if e&128 == 0 {
		goto o
	}
	if 0 <= x {
		goto o
	}
	hf = base.B2i32(e&112 == 16)
	if e&112 == 16 {
		goto b5
	}
	d7 = 0
b6:
	ah = 1
	hg = base.B2i32(e&3 == ah)
	if e&3 == ah {
		goto b7
	}
	d8 = g
b8:
	d9 = -1
	aN = s & 7
	ea = 8 - aN
	if aN != 0 {
		goto b9
	}
	bX = 0
ca:
	eb = int32(uint32(s) >> 3)
	ec = 0
	ed = base.B2i32(aN != ec)
	bY = g - eb - ed
	ee = 1
	ef = g * (k - ee)
	if e&3 == ah {
		goto cb
	}
	eg = ef
cc:
	if e&3 == ah {
		goto cd
	}
	eh = 0
ce:
	if e&112 == 16 {
		goto cf
	}
	aO = 1
cg:
	aP = ah
	aQ = c + eh
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = aQ + d7
	if bY == 0 {
		aT = bZ
		aU = aP
		goto A
	}
	if base.B2i32(eb+1 == g-ed) == 0 {
		goto ci
	}
	aS = bZ
	ep = aP
cj:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	eq = ep + (hj ^ 255)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(eq)
	aT = aS + aO
	aU = eq >> 8
A:
	if aN != 0 {
		goto ck
	}
	es = aU
cl:
	if aQ != eg+c {
		aP = es
		aQ = aQ + d8
		goto ch
	}
o:
	Z = x
	goto d
b5:
	d7 = g - 1
	goto b6
b7:
	d8 = 0 - g
	goto b8
b9:
	bX = int32(int64(d9<<(uint(ea)%32)) ^ int64(d9))
	goto ca
cb:
	eg = ec
	goto cc
cd:
	eh = ef
	goto ce
cf:
	aO = -1
	goto cg
ci:
	aR = bZ
	ei = aP
	ej = bY & -2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ek = 255
	el = ei + (hh ^ ek)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(el)
	b0 = aR + aO
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	em = 8
	en = hi ^ ek + el>>(uint(em)%32)
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(en)
	b1 = en >> (uint(em) % 32)
	b2 = b0 + aO
	eo = ej - 2
	if eo != 0 {
		aR = b2
		ei = b1
		ej = eo
		goto cm
	}
	if bY&ee == 0 {
		aT = b2
		aU = b1
		goto A
	}
	aS = b2
	ep = b1
	goto cj
ck:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	er = aU + bX&(hk^-1)
	hl = bX & er
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(hl)
	es = er >> (uint(ea) % 32)
	goto cl
W:
	et = 1
	if X != b4-et {
		l = X
		G = j
		r = et
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b3+X<<2)))
	eu = base.B2i32(hn != 1)
	goto X
Y:
	ev = e & 80
	ew = 16
	aV = base.B2i32(ev == ew)
	if ev != ew {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	if l == 0 {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	ex = l & 3
	ey = 0
	if 4 <= uint32(l) {
		goto cn
	}
	eI = ey
co:
	aX = c + eI<<2
	eJ = ex
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	eL = 16711935
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.I32_rotr(eK&eL, int32(8)) | base.I32_rotr(eK, int32(24))&eL
	eM = eJ - 1
	if eM != 0 {
		aX = aX + 4
		eJ = eM
		goto cp
	}
	eN = aV
	goto Z
cn:
	P = c
	ez = ey
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	H = 16711935
	ai = 8
	aW = 24
	*(*int32)(unsafe.Add(a, uint32(P))) = base.I32_rotr(eA&H, ai) | base.I32_rotr(eA, aW)&H
	eB = 4
	eC = P + eB
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = base.I32_rotr(eD&H, ai) | base.I32_rotr(eD, aW)&H
	eE = P + ai
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = base.I32_rotr(eF&H, ai) | base.I32_rotr(eF, aW)&H
	eG = P + 12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = base.I32_rotr(eH&H, ai) | base.I32_rotr(eH, aW)&H
	b6 = ez + eB
	if l&-4 != b6 {
		P = P + 16
		ez = b6
		goto cq
	}
	if ex == 0 {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	eI = b6
	goto co
aa:
	eO = e & 1
	if k == 0 {
		goto g
	}
	if ak^base.B2i32(eO == 0) != 0 {
		goto g
	}
	if k != 1 {
		goto cr
	}
	a4 = c
cs:
	eZ = a4 + g - 4
	if uint32(eZ) <= uint32(a4) {
		goto g
	}
	a5 = a4
	a6 = eZ
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a5)))
	hv = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = hv
	*(*int32)(unsafe.Add(a, uint32(a6))) = hu
	e0 = 4
	e1 = a5 + e0
	e2 = a6 - e0
	if uint32(e1) < uint32(e2) {
		a5 = e1
		a6 = e2
		goto ct
	}
g:
	if eO == 0 {
		goto B
	}
	e3 = c + aj<<2 - 4
	if uint32(e3) <= uint32(c) {
		goto B
	}
	a7 = e3
	a8 = c
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	hx = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	*(*int32)(unsafe.Add(a, uint32(a7))) = hw
	e4 = 4
	e5 = a7 - e4
	e6 = a8 + e4
	if uint32(e6) < uint32(e5) {
		a7 = e5
		a8 = e6
		goto cu
	}
B:
	m.StepsLeft = b
	return Y << (uint(am) % 32)
cr:
	aY = c
	eP = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + g
	eQ = aZ - 4
	if uint32(aY) < uint32(eQ) {
		goto cw
	}
cx:
	b7 = g + aZ
	eU = b7 - 4
	if uint32(aZ) < uint32(eU) {
		goto cy
	}
cz:
	eY = eP + 2
	if k&-2 != eY {
		aY = b7
		eP = eY
		goto cv
	}
	if k&1 == 0 {
		goto g
	}
	a4 = b7
	goto cs
cw:
	a0 = aY
	a1 = eQ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a0)))
	hr = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = hr
	*(*int32)(unsafe.Add(a, uint32(a1))) = hq
	eR = 4
	eS = a0 + eR
	eT = a1 - eR
	if uint32(eS) < uint32(eT) {
		a0 = eS
		a1 = eT
		goto cA
	}
	goto cx
cy:
	a2 = aZ
	a3 = eU
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a2)))
	ht = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ht
	*(*int32)(unsafe.Add(a, uint32(a3))) = hs
	eV = 4
	eW = a2 + eV
	eX = a3 - eV
	if uint32(eW) < uint32(eX) {
		a2 = eW
		a3 = eX
		goto cB
	}
	goto cz
ab:
	if an != 0 {
		Z = Q
		goto d
	}
	m.StepsLeft = b
	return Q << 1
ac:
	m.StepsLeft = b
	return Z
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, lt, lu, lv, lw, lx, a4, ly, lz, lA, lB, lC, y, C, w, dz int32
	var gM, lD, lE, lF, lG, lH, lI, lJ, z, lK, lL, a5, A, D, lM, gN int32
	var lN, lO, lP, lQ, lR, ag, lS, lT, lU, lV, lW, lX, lY, B, x, bR int32
	var gO, dA, gP, bS, lZ, l4, l5, l6, l7, l8, l9, T, ma, a6, mb, gQ int32
	var dB, bT, dC, mc, bU, dD, dE, dF, md, gR, bV, me, mf, mg, mh, mi int32
	var bW, mj, mk, ml, mm, dG, bX, bY, gS, mn, mo, mp, mq, mr, ms, mt int32
	var dH, mu, mv, gT, a7, mw, gU, mx, my, dI, mz, dJ, mA, dK, mB, mC int32
	var gV, mD, gW, gX, mE, mF, mG, mH, mI, mJ, bZ, mK, mL, mM, gY, mN int32
	var gZ, t, dL, N, F, mO, g0, b0, U, mP, mQ, b1, mR, dM, mS, mT int32
	var mU, mV, mW, dN, mX, mY, mZ, V, dO, g1, m0, m1, m2, m3, m4, m5 int32
	var m6, dP, m7, g2, dQ, aK, m8, m9, na, g3, g4, nb, g5, nc, nd, dR int32
	var ne, dS, nf, ng, g6, nh, g7, b2, ni, g8, g9, nj, nk, nl, nm, nn int32
	var no, dT, np, nq, nr, ha, hb, ns, a8, nt, dU, nu, nv, hc, ah, aL int32
	var nw, nx, hd, ny, nz, dV, W, nA, b3, dW, he, hf, b4, b5, aM, hg int32
	var hh, a9, nB, nC, b6, nD, nE, nF, b7, nG, hi, hj, dX, G, H, I int32
	var nH, nI, J, nJ, nK, hk, hl, hm, hn, E, nL, nM, ho, nN, nO, b8 int32
	var nP, nQ, nR, nS, nT, nU, hp, nV, nW, b9, dY, nX, nY, nZ, n0, n1 int32
	var n2, n3, n4, hq, n5, n6, hr, n7, n8, n9, oa, ob, oc, od, hs, oe int32
	var of, og, ht, oh, ba, oi, hu, hv, ai, aj, ak, al, am, oj, ca, dZ int32
	var d0, d1, d2, d3, d4, ok, ol, om, on, oo, op, oq, or, d5, os, ot int32
	var ou, ov, ow, ox, oy, hw, oz, hx, oA, d6, oB, hy, oC, oD, oE, oF int32
	var oG, oH, oI, hz, oJ, oK, oL, oM, oN, oO, oP, hA, d7, d8, d9, ea int32
	var eb, ec, oQ, oR, cb, oS, oT, oU, hB, hC, hD, hE, hF, hG, hH, oV int32
	var oW, ed, oX, oY, oZ, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, o0, o1, o2, o3, o4, o5, aC, o6, o7, o8, cc, cd int32
	var ee, ce, cf, ef, eg, eh, o9, aN, bb, cg, hI, bc, hJ, ei, pa, pb int32
	var ch, ci, pc, cj, pd, pe, pf, pg, ph, X, pi, pj, pk, pl, pm, pn int32
	var po, pp, ej, hK, ek, e, d, ck, f, bd, pq, pr, ps, pt, pu, pv int32
	var pw, g, px, py, cl, cm, c, pz, hL, aO, pA, pB, pC, pD, pE, be int32
	var pF, pG, pH, pI, pJ, aP, hM, hN, hO, hP, pK, pL, pM, pN, pO, pP int32
	var pQ, hQ, pR, pS, el, cn, pT, pU, hR, hS, em, en, bf, eo, hT, pV int32
	var co, pW, pX, hU, hV, cp, cq, pY, hW, pZ, hX, p0, p1, hY, p2, p3 int32
	var p4, ep, hZ, p5, p6, h0, bg, p7, p8, p9, qa, qb, qc, qd, bh, qe int32
	var qf, qg, h1, qh, bi, qi, eq, qj, h2, qk, ql, qm, cr, h3, qn, h4 int32
	var er, h5, qo, h6, qp, es, et, aQ, O, v, qq, qr, h7, qs, aR, qt int32
	var qu, qv, qw, qx, qy, qz, h8, qA, qB, r, h9, qC, qD, eu, qE, qF int32
	var qG, qH, qI, qJ, qK, qL, ia, qM, ib, qN, ev, qO, ic, qP, qQ, qR int32
	var qS, qT, qU, qV, id, qW, qX, qY, ie, qZ, ew, q0, cs, q1, q2, ct int32
	var q3, bj, q4, q5, q6, q7, q8, cu, q9, ra, rb, rc, cv, ig, ih, ii int32
	var rd, re, rf, rg, rh, ri, rj, ij, rk, rl, ik, il, im, in, rm, io int32
	var ip, iq, rn, ro, rp, ex, ir, ey, ez, eA, is, it, eB, rq, iu, rr int32
	var rs, rt, ru, rv, rw, rx, ry, cw, rz, rA, rB, iv, rC, iw, rD, rE int32
	var ix, rF, iy, iz, iA, iB, rG, cx, rH, cy, eC, rI, rJ, rK, P, rL int32
	var eD, rM, rN, iC, cz, cA, rO, cB, iD, rP, eE, rQ, cC, eF, rR, rS int32
	var rT, eG, rU, iE, eH, rV, iF, iG, iH, eI, rW, iI, rX, bk, rY, rZ int32
	var r0, cD, aD, r1, r2, r3, r4, r5, r6, eJ, r7, r8, r9, cE, eK, cF int32
	var sa, sb, sc, sd, se, sf, sg, eL, sh, iJ, si, sj, sk, iK, sl, sm int32
	var iL, sn, so, sp, sq, sr, ss, eM, st, su, sv, iM, sw, iN, sx, sy int32
	var cG, sz, eN, sA, sB, sC, sD, sE, eO, sF, sG, sH, Y, eP, iO, sI int32
	var sJ, sK, sL, sM, sN, sO, eQ, sP, iP, eR, aS, sQ, sR, sS, iQ, iR int32
	var sT, iS, sU, sV, eS, sW, eT, sX, sY, iT, sZ, iU, cH, s0, iV, iW int32
	var s1, s2, s3, s4, s5, s6, eU, s7, s8, s9, iX, ta, cI, tb, tc, cJ int32
	var td, iY, te, tf, tg, th, ti, eV, tj, tk, tl, cK, eW, cL, tm, tn int32
	var to, tp, tq, tr, ts, eX, tt, iZ, tu, tv, tw, i0, tx, ty, i1, tz int32
	var tA, tB, tC, tD, tE, eY, tF, tG, tH, i2, tI, i3, Q, Z, R, tJ int32
	var tK, bl, i4, tL, tM, tN, tO, tP, tQ, tR, tS, cM, tT, tU, tV, tW int32
	var tX, tY, tZ, t0, i5, bm, t1, t2, i6, t3, t4, t5, t6, t7, t8, i7 int32
	var t9, ua, ub, uc, ud, i8, ue, aT, uf, ug, cN, uh, ui, uj, uk, ul int32
	var um, eZ, un, uo, up, cO, e0, cP, uq, ur, us, ut, uu, uv, uw, e1 int32
	var ux, i9, uy, uz, uA, ja, uB, uC, jb, uD, uE, uF, uG, uH, uI, e2 int32
	var uJ, uK, uL, jc, uM, jd, uN, uO, cQ, uP, uQ, je, jf, uR, jg, jh int32
	var uS, ji, cR, e3, cS, cT, uT, uU, cU, uV, e4, uW, jj, e5, e6, jk int32
	var uX, bn, uY, uZ, cV, u0, jl, e7, jm, jn, u, cW, e8, bo, aE, u1 int32
	var u2, jo, jp, u3, jq, jr, js, jt, u4, e9, u5, cX, cY, u6, fa, u7 int32
	var bp, aU, cZ, u8, u9, va, c0, vb, ju, jv, jw, jx, fb, vc, vd, jy int32
	var jz, ve, fc, jA, c1, fd, bq, aV, vf, vg, vh, aF, vi, vj, vk, vl int32
	var vm, vn, vo, jB, vp, vq, s, jC, vr, vs, fe, vt, vu, vv, vw, vx int32
	var vy, vz, vA, jD, vB, jE, vC, ff, vD, jF, vE, vF, vG, vH, vI, vJ int32
	var vK, jG, vL, vM, vN, jH, vO, c2, vP, jI, jJ, vQ, c3, c4, fg, vR int32
	var fh, vS, vT, vU, vV, vW, fi, vX, vY, vZ, S, jK, fj, v0, v1, v2 int32
	var v3, v4, v5, v6, fk, v7, v8, jL, jM, v9, fl, fm, wa, jN, fn, wb int32
	var wc, aG, wd, fo, we, wf, wg, wh, jO, wi, jP, jQ, wj, jR, jS, jT int32
	var wk, wl, wm, wn, wo, wp, fp, wq, wr, ws, fq, wt, K, wu, wv, ww int32
	var jU, br, jV, bs, c5, wx, jW, fr, wy, jX, jY, L, bt, aa, wz, jZ int32
	var j0, fs, c6, wA, c7, wB, wC, wD, wE, wF, bu, wG, wH, wI, wJ, wK int32
	var ft, c8, j1, fu, j2, wL, wM, wN, wO, wP, wQ, wR, fv, wS, j3, fw int32
	var fx, fy, wT, j4, wU, wV, aW, wW, j5, wX, wY, j6, fz, wZ, j7, w0 int32
	var w1, j8, j9, ka, w2, w3, w4, w5, w6, w7, bv, w8, w9, xa, kb, xb int32
	var fA, xc, aX, fB, xd, aY, xe, c9, xf, da, xg, xh, xi, xj, xk, bw int32
	var xl, xm, xn, xo, xp, fC, db, kc, fD, kd, xq, xr, xs, xt, xu, xv int32
	var xw, fE, xx, ke, fF, fG, fH, xy, kf, xz, xA, aZ, xB, kg, xC, xD int32
	var kh, fI, xE, ki, xF, xG, kj, kk, kl, xH, xI, xJ, xK, xL, xM, bx int32
	var xN, xO, xP, km, xQ, fJ, xR, kn, xS, dc, xT, dd, xU, xV, xW, xX int32
	var xY, by, xZ, x0, x1, x2, x3, fK, de, ko, fL, kp, x4, x5, x6, x7 int32
	var x8, x9, ya, fM, yb, kq, fN, fO, fP, yc, kr, yd, ye, a0, yf, ks int32
	var yg, yh, kt, fQ, yi, ku, yj, yk, kv, kw, kx, yl, ym, yn, yo, yp int32
	var yq, bz, yr, ys, yt, ky, yu, kz, bA, bB, yv, bC, yw, yx, yy, yz int32
	var yA, bD, yB, yC, yD, yE, yF, ab, fR, kA, fS, fT, yG, yH, yI, yJ int32
	var yK, yL, yM, df, yN, yO, fU, aH, yP, kB, yQ, yR, dg, yS, kC, fV int32
	var dh, yT, yU, kD, yV, kE, yW, yX, yY, kF, yZ, di, dj, bE, y0, fW int32
	var y1, y2, fX, y3, fY, fZ, kG, y4, y5, f0, f1, y6, kH, y7, y8, y9 int32
	var f2, f3, f4, f5, f6, za, zb, zc, zd, ze, zf, bF, zg, zh, zi, zj int32
	var zk, zl, bG, zm, f7, zn, kI, f8, f9, kJ, zo, bH, zp, zq, dk, zr int32
	var kK, bI, ac, bJ, a1, zs, zt, dl, zu, bK, zv, zw, zx, zy, zz, dm int32
	var zA, zB, zC, zD, dn, kL, kM, kN, zE, zF, zG, zH, zI, zJ, zK, kO int32
	var zL, zM, kP, kQ, kR, kS, zN, kT, kU, kV, zO, zP, zQ, ga, kW, gb int32
	var gc, gd, kX, kY, ge, zR, kZ, zS, zT, zU, zV, zW, zX, zY, zZ, do int32
	var z0, z1, z2, k0, z3, bL, z4, z5, z6, gf, z7, k1, gg, gh, k2, z8 int32
	var bM, z9, Aa, dp, Ab, dq, Ac, Ad, Ae, k3, k4, k5, bN, ad, ae, aI int32
	var aJ, Af, k6, k7, k8, k9, Ag, gi, gj, bO, Ah, Ai, dr, Aj, gk, Ak int32
	var la, lb, gl, gm, gn, ds, dt, Al, Am, gp, gq, gr, gs, gt, An, bP int32
	var du, dv, a2, dw, dx, dy, Ao, lc, ld, Ap, Aq, Ar, As, At, Au, Av int32
	var Aw, Ax, gu, Ay, Az, AA, AB, AC, AD, AE, le, AF, lf, AG, gv, AH int32
	var lg, AI, AJ, AK, AL, AM, AN, AO, lh, AP, AQ, AR, AS, AT, AU, AV int32
	var gw, gx, gy, a3, gz, gA, gB, AW, AX, AY, li, lj, AZ, A0, A1, A2 int32
	var A3, A4, A5, A6, A7, gC, A8, A9, Ba, Bb, Bc, Bd, Be, lk, Bf, ll int32
	var Bg, gD, Bh, lm, Bi, Bj, Bk, Bl, Bm, Bn, Bo, ln, Bp, Bq, Br, Bs int32
	var Bt, Bu, Bv, h, i, j, k, l, n, o, p, Bw, Bx, By, Bz, BA int32
	var BB, af, BC, BD, BE, lo, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO int32
	var BP, gE, BQ, BR, BS, BT, BU, BV, BW, lp, BX, lq, BY, gF, BZ, lr int32
	var B0, B1, B2, B3, B4, B5, B6, ls, B7, B8, B9, Ca, Cb, Cc, Cd, gG int32
	var gH, gI, gJ, gK, gL, Ce, Cf, Cg, Ch, Ci, Cj, bQ, Ck, Cl, Cm int32
	_, _, _, _ = sk, tw, uA, y7
	q = 0
	lt = m.G1
	if lt == 2 {
		goto as
	}
	y = l0
	C = l1
	w = l2
	dz = l3
	gM = q
at:
	lD = m.G1
	if lD == 2 {
		goto au
	}
	z = q
av:
	lK = m.G1
	if lK == 0 {
		goto aw
	}
	A = dz
	D = gM
ax:
	lM = m.G1
	gN = 0
	if base.B2i32(lM == gN)|base.B2i32(z == gN) != 0 {
		goto ay
	}
	aN = y
	bb = C
	cg = w
	hI = A
	bc = D
	hJ = q
	ei = z
az:
	pa = m.G1
	if pa == 0 {
		goto aA
	}
	ch = cg
	ci = hI
aB:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(ei == 1) != 0 {
		goto aC
	}
aD:
	BG = m.G1
	if BG == 0 {
		goto aE
	}
aF:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(ei == 2) != 0 {
		goto aG
	}
aH:
	Cd = m.G1
	if Cd == 0 {
		goto aI
	}
	m.StepsLeft = b
	return
as:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 20
	lx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(a4)))
	lz = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	lC = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	y = ly
	C = lC
	w = lz
	dz = lA
	gM = lB
	goto at
k:
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = gL
	Cg = m.G2
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Ci + 4
	Cj = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gG
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = gJ
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = gK
	Ck = m.G2
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm + 20
	m.StepsLeft = b
	return
au:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	z = lJ
	goto av
aw:
	lL = m.G0
	a5 = lL - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dz
	A = a5 + 8
	D = a5
	goto ax
ay:
	lN = m.G1
	if lN == 2 {
		goto aJ
	}
	B = y
	x = A
	bR = w
	gO = q
	dA = q
	gP = q
	bS = q
aK:
	lZ = m.G1
	if lZ == 2 {
		goto aL
	}
	T = q
aM:
	ma = m.G1
	if ma != 0 {
		goto aN
	}
	a6 = base.B2i32(bR == 2)
aO:
	mb = m.G1
	if mb == 0 {
		goto aP
	}
	bU = bR
	dD = a6
	dE = dA
	dF = gP
aQ:
	md = m.G1
	gR = 0
	if base.B2i32(md == gR)|base.B2i32(T == gR) != 0 {
		goto aR
	}
	gZ = bU
aS:
	t = gZ
	dL = dD
	N = dE
	F = dF
z:
	mO = m.G1
	if mO == 0 {
		goto aT
	}
	b0 = dL
	U = bS
aU:
	mP = m.G1
	if mP == 0 {
		goto aV
	}
	b1 = b0
aW:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(T == 1) != 0 {
		goto aX
	}
	a8 = b1
aY:
	nt = m.G1
	if nt == 0 {
		goto aZ
	}
	a9 = a8
a0:
	nB = m.G1
	if nB == 0 {
		goto a1
	}
	b6 = B
a2:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(T == 2) != 0 {
		goto a3
	}
	b7 = b6
a4:
	nG = m.G1
	if nG == 0 {
		goto a5
	}
	hj = b7
a6:
	dX = hj
	G = a9
	H = N
	I = U
A:
	nH = m.G1
	if nH == 0 {
		goto a7
	}
	hl = dX
	hm = x
a8:
	hn = hl
	E = hm
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = m.G1
	if nL == 0 {
		goto ba
	}
	b8 = hn
bb:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(T == 3) != 0 {
		goto bc
	}
	ba = E
bd:
	oi = m.G1
	if oi == 0 {
		goto be
	}
	hv = b8
bf:
	ai = hv
	aj = ba
	ak = G
	al = H
	am = I
c:
	oj = m.G1
	if oj == 0 {
		cc = y
		cd = C
		ee = w
		ce = A
		cf = D
		ef = q
		eg = z
		eh = t
		goto l
	}
	ca = ai
	dZ = aj
	d0 = t
	d1 = ak
	d2 = al
	d3 = F
	d4 = am
bg:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(T == 4) != 0 {
		goto bh
	}
bi:
	oP = m.G1
	if oP == 0 {
		goto bj
	}
	hA = ca
	d7 = dZ
	d8 = d0
	d9 = d1
	ea = d2
	eb = d3
	ec = d4
bk:
	oQ = m.G1
	if oQ == 0 {
		goto bl
	}
	cb = hA
bm:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(T == 5) != 0 {
		goto bn
	}
bo:
	oU = m.G1
	if oU == 0 {
		goto bp
	}
	hB = cb
	hC = d7
	hD = d8
	hE = d9
	hF = ea
	hG = eb
	hH = ec
bq:
	oV = m.G1
	if oV == 0 {
		goto br
	}
	ed = hB
bs:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(T == 6) != 0 {
		goto bt
	}
bu:
	oZ = m.G1
	if oZ == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	o9 = m.G1
	if o9 == 1 {
		gG = cc
		gH = cd
		gI = ee
		gJ = ce
		gK = cf
		gL = 0
		goto k
	}
	aN = cc
	bb = cd
	cg = eh
	hI = ce
	bc = cf
	hJ = ef
	ei = eg
	goto az
aJ:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 28
	lR = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(ag)))
	lT = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	lV = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	lW = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	lX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	B = lS
	x = lY
	bR = lX
	gO = lT
	dA = lU
	gP = lW
	bS = lV
	goto aK
b:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = aB
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ar
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = aw
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 28
	cc = an
	cd = ao
	ee = ap
	ce = aq
	cf = ay
	ef = az
	eg = aA
	eh = 0
	goto l
aL:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	T = l9
	goto aM
aN:
	a6 = gO
	goto aO
aP:
	if a6 == 0 {
		goto bw
	}
	dB = 1
	bT = *(*int32)(unsafe.Add(a, uint32(B+76)))
	if bT&dB != 0 {
		ca = B
		dZ = x
		d0 = bT
		d1 = a6
		d2 = dA
		d3 = dB
		d4 = bS
		goto bg
	}
	dC = base.B2i32(bT == 2)
	if dC == 0 {
		goto bx
	}
	mc = *(*int32)(unsafe.Add(a, _consts[21]))
	bU = mc
	dD = dC
	dE = 1
	dF = 0
	goto aQ
bw:
	gQ = 1
	t = bR
	dL = a6
	N = gQ
	F = gQ
	goto z
bx:
	t = bT
	dL = dC
	N = 0
	F = dB
	goto z
aR:
	bV = 0
	me = m.G1
	if me == 2 {
		goto by
	}
	dG = bU
	bX = bV
	bY = bV
	gS = bV
bz:
	mn = m.G1
	if mn == 2 {
		goto bA
	}
	dH = bV
bB:
	mu = m.G1
	if mu == 0 {
		goto bC
	}
	a7 = gS
bD:
	mw = m.G1
	gU = 0
	if base.B2i32(mw == gU)|base.B2i32(dH == gU) != 0 {
		goto bE
	}
	dI = bX
bF:
	mz = m.G1
	if mz == 0 {
		goto bG
	}
	dJ = dI
bH:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(dH == 1) != 0 {
		goto bI
	}
	gV = bY
bJ:
	mD = m.G1
	if mD == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mN = m.G1
	if mN == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = B
		as = x
		at = bU
		au = dD
		av = dE
		aw = dF
		ax = bS
		ay = D
		az = q
		aA = z
		aB = 0
		goto b
	}
	gZ = gY
	goto aS
by:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 16
	mi = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(bW)))
	mk = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	dG = mj
	bX = mm
	bY = mk
	gS = ml
	goto bz
C:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = gX
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dG
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = a7
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 16
	gY = 0
	goto B
bA:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	dH = mt
	goto bB
bC:
	mv = m.G0
	gT = mv - 16
	m.G0 = gT
	a7 = gT
	goto bD
bE:
	m.StepsLeft = b - 1
	mx = Fn5897(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		gW = bX
		gX = 0
		goto C
	}
	dI = mx
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dI
	dJ = a7 + 12
	goto bH
bI:
	dK = 1
	m.StepsLeft = b - 1
	mB = Fn4440(m, dK, dJ, dG)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == dK {
		gW = dJ
		gX = dK
		goto C
	}
	gV = mB
	goto bJ
bK:
	m.G0 = a7 + 16
	gY = gV
	goto B
aT:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = g0
	U = g0 - 2
	goto aU
aV:
	switch U {
	case 0:
		dX = B
		G = b0
		H = N
		I = U
		goto A
	default:
		a9 = b0
		goto a0
	case 8:
	}
	if N != 0 {
		mQ = *(*int32)(unsafe.Add(a, _consts[22]))
		b1 = mQ
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	cc = y
	cd = C
	ee = w
	ce = A
	cf = D
	ef = q
	eg = z
	eh = t
	goto l
aX:
	dM = 0
	mS = m.G1
	if mS == 2 {
		goto bL
	}
	V = t
	dO = b1
	g1 = dM
bM:
	m0 = m.G1
	if m0 == 2 {
		goto bN
	}
	dP = dM
bO:
	m7 = m.G1
	if m7 == 0 {
		goto bP
	}
	dQ = dM
	aK = g1
bQ:
	m8 = m.G1
	m9 = m.G1
	if m9 != 0 {
		goto bR
	}
	if dQ != 0 {
		b2 = aK
		goto m
	}
	if V&3 != 0 {
		b2 = aK
		goto m
	}
	na = *(*int32)(unsafe.Add(a, uint32(V)))
	g3 = base.B2i32(na&30 != 2)
bS:
	if g3 != 0 {
		goto bT
	}
	g4 = 1
bU:
	if g4 != 0 {
		goto bV
	}
	dS = V
bW:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(dP == 1) != 0 {
		goto bX
	}
	g7 = aK
bY:
	b2 = g7
m:
	ni = m.G1
	if ni == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hb = 1
	ns = m.G1
	if ns == hb {
		an = y
		ao = C
		ap = w
		aq = A
		ar = B
		as = x
		at = t
		au = b1
		av = N
		aw = F
		ax = U
		ay = D
		az = q
		aA = z
		aB = hb
		goto b
	}
	a8 = ha
	goto aY
bL:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 12
	mW = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(dN)))
	mY = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	V = mX
	dO = mY
	g1 = mZ
	goto bM
E:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = g9
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = g8
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = aK
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 12
	ha = 0
	goto D
bN:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	dP = m6
	goto bO
bP:
	g2 = 0
	dQ = base.B2i32(V == g2)
	aK = g2
	goto bQ
bR:
	g3 = dQ
	goto bS
bT:
	g4 = m8
	goto bU
bV:
	nb = m.G1
	g5 = 0
	if base.B2i32(nb == g5)|base.B2i32(dP == g5) != 0 {
		goto b0
	}
	dR = V
b1:
	ne = m.G1
	if ne|dR == 0 {
		b2 = aK
		goto m
	}
	dS = dR
	goto bW
b0:
	m.StepsLeft = b - 1
	nc = Fn6831(m, V)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		g8 = V
		g9 = 0
		goto E
	}
	dR = nc
	goto b1
bX:
	m.StepsLeft = b - 1
	ng = Fn6861(m, dS, dO)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	nh = m.G1
	if nh == g6 {
		g8 = dS
		g9 = g6
		goto E
	}
	g7 = ng
	goto bY
bZ:
	ha = b2
	goto D
aZ:
	if a8 != 0 {
		ai = B
		aj = x
		ak = a8
		al = N
		am = U
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(B+8)))
	nu = *(*int32)(unsafe.Add(a, uint32(B)))
	nv = *(*int32)(unsafe.Add(a, uint32(B+4)))
	hc = nu + nv<<2
	if uint32(dU) < uint32(hc) {
		goto b2
	}
	he = a8
	hf = dU
b3:
	b4 = he
	b5 = hf
	aM = 0
n:
	if aM != 0 {
		goto b4
	}
	hg = B + 76
b5:
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(x))) = hh
	dX = hh
	G = b4
	H = b5
	I = aM
	goto A
b2:
	ah = dU
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if nw&128 != 0 {
		b3 = aL
		goto o
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	hd = 4
	ny = *(*int32)(unsafe.Add(a, uint32(nx+hd)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny+84))))
	switch nz&31 - hd {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
		b3 = aL
	}
o:
	dW = ah + 28
	if uint32(dW) < uint32(hc) {
		ah = dW
		goto b6
	}
	he = b3
	hf = dW
	goto b3
b8:
	dV = aL - 12
	W = *(*int32)(unsafe.Add(a, uint32(dV)))
	if W == 0 {
		goto F
	}
	if W&3 != 0 {
		goto F
	}
	nA = *(*int32)(unsafe.Add(a, uint32(W)))
	if nA&31 == 26 {
		b3 = W
		goto o
	}
	b4 = W
	b5 = ah
	aM = dV
	goto n
b7:
	b4 = aL
	b5 = ah
	aM = aL - 12
	goto n
F:
	if W&1 == 0 {
		b4 = W
		b5 = ah
		aM = dV
		goto n
	}
	b3 = W
	goto o
b4:
	hg = aM
	goto b5
a1:
	nC = *(*int32)(unsafe.Add(a, _consts[23]))
	b6 = nC
	goto a2
a3:
	m.StepsLeft = b - 1
	nE = Fn4428(m, a9, b6)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = b6
		as = x
		at = t
		au = a9
		av = N
		aw = F
		ax = U
		ay = D
		az = q
		aA = z
		aB = 2
		goto b
	}
	b7 = nE
	goto a4
a5:
	hi = base.B2i32(b7 == 0)
	if b7 == 0 {
		hA = hi
		d7 = x
		d8 = t
		d9 = a9
		ea = N
		eb = F
		ec = U
		goto bk
	}
	hj = hi
	goto a6
a7:
	nI = base.B2i32(F == 0)
	if F == 0 {
		ai = nI
		aj = x
		ak = G
		al = H
		am = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	nJ = base.B2i32(J == 2)
	if J == 2 {
		ai = nJ
		aj = J
		ak = G
		al = H
		am = I
		goto c
	}
	nK = base.B2i32(J == t)
	if J == t {
		ai = nK
		aj = J
		ak = G
		al = H
		am = I
		goto c
	}
	hk = base.B2i32(J == 10)
	if J == 10 {
		ai = hk
		aj = J
		ak = G
		al = H
		am = I
		goto c
	}
	hl = hk
	hm = J
	goto a8
ba:
	nM = base.B2i32(E == t)
	if E == t {
		hB = nM
		hC = E
		hD = t
		hE = G
		hF = H
		hG = F
		hH = I
		goto bq
	}
	if E == 0 {
		goto G
	}
	if E&3 != 0 {
		goto G
	}
	ho = *(*int32)(unsafe.Add(a, uint32(E)))
	nN = base.B2i32(ho&31 == 26)
	if ho&31 == 26 {
		ai = nN
		aj = E
		ak = G
		al = H
		am = I
		goto c
	}
G:
	nO = *(*int32)(unsafe.Add(a, _consts[22]))
	b8 = nO
	goto bb
bc:
	nQ = m.G1
	if nQ == 2 {
		goto b9
	}
	b9 = E
	dY = b8
ca:
	nX = m.G1
	nY = m.G1
	if nY == 2 {
		goto cb
	}
	hq = 0
cc:
	if base.B2i32(nX == 0)|base.B2i32(hq == 0) != 0 {
		goto cd
	}
	hr = b9
ce:
	n7 = m.G1
	if n7 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oh = m.G1
	if oh == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = b8
		as = E
		at = t
		au = G
		av = H
		aw = F
		ax = I
		ay = D
		az = q
		aA = z
		aB = 3
		goto b
	}
	ba = ht
	goto bd
b9:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 8
	nU = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(nU)))
	nV = *(*int32)(unsafe.Add(a, uint32(hp)))
	nW = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	b9 = nV
	dY = nW
	goto ca
cg:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = 0
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = b9
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = dY
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 8
	ht = 0
	goto H
cb:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	hq = n4
	goto cc
cd:
	m.StepsLeft = b - 1
	n5 = Fn6838(m, b9, dY, 2)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		goto cg
	}
	hr = n5
	goto ce
cf:
	ht = hr
	goto H
be:
	hu = base.B2i32(ba != 2)
	if ba != 2 {
		hn = hu
		E = ba
		goto a9
	}
	hv = hu
	goto bf
bh:
	ol = m.G1
	if ol == 2 {
		goto ch
	}
	d5 = ca
ci:
	os = m.G1
	if os == 2 {
		goto cj
	}
	hw = 0
ck:
	oz = m.G1
	if oz == 0 {
		goto cl
	}
	d6 = d5
cm:
	oB = m.G1
	hy = 0
	if base.B2i32(oB == hy)|base.B2i32(hw == hy) != 0 {
		goto cn
	}
co:
	oD = m.G1
	if oD == 0 {
		goto cp
	}
cq:
	oO = m.G1
	if oO == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = ca
		as = dZ
		at = d0
		au = d1
		av = d2
		aw = d3
		ax = d4
		ay = D
		az = q
		aA = z
		aB = 4
		goto b
	}
	goto bi
ch:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	d5 = or
	goto ci
cr:
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = 0
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	hz = 4
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + hz
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = d6
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + hz
	goto cq
cj:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	hw = oy
	goto ck
cl:
	hx = *(*int32)(unsafe.Add(a, uint32(d5+12)))
	*(*int32)(unsafe.Add(a, uint32(hx+16))) = 8
	oA = *(*int32)(unsafe.Add(a, uint32(hx+8)))
	d6 = oA
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn8012(m, d6)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto cr
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	oR = *(*int32)(unsafe.Add(a, _consts[7]))
	cb = oR
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2345(m, cb, 16877672, 0)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = cb
		as = d7
		at = d8
		au = d9
		av = ea
		aw = eb
		ax = ec
		ay = D
		az = q
		aA = z
		aB = 5
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	oW = *(*int32)(unsafe.Add(a, _consts[20]))
	ed = oW
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2345(m, ed, 16803143, 0)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = ed
		as = hC
		at = hD
		au = hE
		av = hF
		aw = hG
		ax = hH
		ay = D
		az = q
		aA = z
		aB = 6
		goto b
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cg
	pb = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ch = pb
	ci = cg
	goto aB
aC:
	cj = 0
	pd = m.G1
	if pd == 2 {
		goto cs
	}
	ej = ci
	hK = cj
	ek = cj
	e = ch
	d = aN
	ck = cj
	f = bb
	bd = hJ
ct:
	pq = m.G1
	if pq == 2 {
		goto cu
	}
	g = cj
cv:
	px = m.G1
	if px == 0 {
		goto cw
	}
	cm = ej
	c = hK
cx:
	pz = m.G1
	hL = 0
	if base.B2i32(pz == hL)|base.B2i32(g == hL) != 0 {
		goto cy
	}
	bi = cm
cz:
	qi = m.G1
	if qi == 0 {
		goto cA
	}
	eq = ek
cB:
	qj = m.G1
	if qj == 0 {
		goto cC
	}
	et = bi
	aQ = eq
	O = ck
	v = bd
cD:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(g == 1) != 0 {
		goto cE
	}
	aR = et
cF:
	qt = m.G1
	if qt == 0 {
		goto cG
	}
cH:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(g == 2) != 0 {
		goto cI
	}
	ew = aR
cJ:
	q0 = m.G1
	if q0 != 0 {
		goto cK
	}
	cs = base.B2i32(ew == 0)
cL:
	q1 = m.G1
	if q1 == 0 {
		goto cM
	}
	ct = cs
cN:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(g == 3) != 0 {
		goto cO
	}
	iw = ct
cP:
	rD = m.G1
	if rD == 0 {
		goto cQ
	}
	ix = iw
cR:
	rF = m.G1
	if rF == 0 {
		goto cS
	}
	cy = ix
	eC = aQ
cT:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(g == 4) != 0 {
		goto cU
	}
	P = cy
cV:
	rL = m.G1
	if rL != 0 {
		goto cW
	}
	eD = base.B2i32(e == 10)
cX:
	rM = m.G1
	if rM == 0 {
		goto cY
	}
	cz = eD
	cA = O
cZ:
	rO = m.G1
	if rO == 0 {
		goto c0
	}
	cC = cz
	eF = cA
c1:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(g == 5) != 0 {
		goto c2
	}
	eG = cC
c3:
	rU = m.G1
	if rU == 0 {
		goto c4
	}
c5:
	iE = eG
	eH = eF
c6:
	rV = m.G1
	if rV == 0 {
		goto c7
	}
	iG = iE
c8:
	iH = iG
	eI = eH
c9:
	rW = m.G1
	if rW == 0 {
		goto da
	}
	cD = iH
	aD = eI
db:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(g == 6) != 0 {
		goto dc
	}
	iN = cD
dd:
	sx = m.G1
	if sx == 0 {
		goto de
	}
	cG = iN
df:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(g == 7) != 0 {
		goto dg
	}
	cI = cG
dh:
	tb = m.G1
	if tb == 0 {
		goto di
	}
	cJ = cI
dj:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(g == 8) != 0 {
		goto dk
	}
	i3 = e
dl:
	Q = cJ
	Z = i3
	R = aD
d:
	tJ = m.G1
	tK = m.G1
	if tK != 0 {
		goto dm
	}
	bl = base.B2i32(P != 2)
dn:
	if bl != 0 {
		goto do
	}
	i4 = 1
dp:
	if i4 != 0 {
		goto dq
	}
	je = bl
	jf = Z
dr:
	uR = m.G1
	if uR != 0 {
		goto ds
	}
	jg = d + 84
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	if jh&1 != 0 {
		goto dt
	}
du:
	ji = d
dv:
	cR = Q
	e3 = jf
	cS = R
	cT = ji
I:
	uT = m.G1
	if uT == 0 {
		goto dw
	}
	jm = cT
	jn = e3
dx:
	u = jm
	cW = cR
	e8 = jn
	bo = cS
	aE = v
J:
	u1 = m.G1
	if u1 == 0 {
		goto dy
	}
	cX = cW
	cY = e8
dz:
	u6 = m.G1
	if u6 == 0 {
		goto dA
	}
	bp = cX
	aU = cY
	cZ = bo
dB:
	u8 = m.G1
	if base.B2i32(u8 == 0)|base.B2i32(g == 12) != 0 {
		goto dC
	}
	c0 = cZ
dD:
	vb = m.G1
	if vb == 0 {
		goto dE
	}
	c1 = bp
	fd = aU
	bq = c0
	aV = aE
dF:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(g == 13) != 0 {
		goto dG
	}
	aF = fd
dH:
	vi = m.G1
	if vi == 0 {
		goto dI
	}
dJ:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(g == 14) != 0 {
		goto dK
	}
	c2 = c1
dL:
	vP = m.G1
	if vP == 0 {
		goto dM
	}
	c3 = c2
	c4 = aF
	fg = bq
dN:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(g == 15) != 0 {
		goto dO
	}
	K = c3
dP:
	wu = m.G1
	if wu == 0 {
		goto dQ
	}
	L = c4
	bt = fg
	aa = aV
dR:
	wz = m.G1
	if wz == 0 {
		goto dS
	}
	fs = u
	c6 = bt
dT:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(g == 16) != 0 {
		goto dU
	}
	fA = fs
dV:
	xc = m.G1
	if xc == 0 {
		bA = fA
		bB = c6
		goto K
	}
	aX = fA
	fB = c6
L:
	xd = m.G1
	if xd != 0 {
		goto dW
	}
	aY = base.B2i32(aX == 0)
dX:
	xe = m.G1
	if xe == 0 {
		goto dY
	}
	c9 = aX
dZ:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(g == 17) != 0 {
		goto d0
	}
	fJ = c9
d1:
	xR = m.G1
	if xR == 0 {
		bA = fJ
		bB = aY
		goto K
	}
	kn = fJ
d2:
	xS = m.G1
	if xS == 0 {
		goto d3
	}
	dc = kn
d4:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(g == 18) != 0 {
		goto d5
	}
	kz = dc
d6:
	bA = kz
	bB = aY
K:
	yv = m.G1
	if base.B2i32(yv == 0)|base.B2i32(g == 19) != 0 {
		goto d7
	}
d8:
	zk = m.G1
	if zk == 0 {
		goto d9
	}
	kK = bA
	bI = K
	ac = L
	bJ = bB
	a1 = aa
ea:
	zs = m.G1
	if zs == 0 {
		goto eb
	}
	dl = kK
ec:
	zu = m.G1
	if base.B2i32(zu == 0)|base.B2i32(g == 20) != 0 {
		goto ed
	}
	bL = dl
ee:
	z4 = m.G1
	if z4 == 0 {
		goto ef
	}
	k4 = bL
	k5 = ac
eg:
	bN = k4
	ad = bI
	ae = k5
	aI = bJ
	aJ = a1
e:
	Af = m.G1
	if Af == 0 {
		goto eh
	}
	gj = bN
	bO = f
ei:
	Ah = m.G1
	if Ah == 0 {
		goto ej
	}
	gl = gj
	gm = ad
	gn = ae
	ds = d
	dt = bO
ek:
	Al = m.G1
	if base.B2i32(Al == 0)|base.B2i32(g == 21) != 0 {
		goto el
	}
em:
	gp = gl
	gq = gm
	gr = gn
	gs = ds
	gt = dt
M:
	An = m.G1
	if An == 0 {
		goto en
	}
	bP = gp
	du = gq
	dv = gr
	a2 = gs
	dw = aI
	dx = gt
	dy = aJ
N:
	Ao = m.G1
	if Ao == 0 {
		goto eo
	}
ep:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(g == 22) != 0 {
		goto eq
	}
er:
	AV = m.G1
	if AV == 0 {
		goto es
	}
	gw = bP
	gx = du
	gy = dv
	a3 = a2
	gz = dw
	gA = dx
	gB = dy
O:
	AW = m.G1
	if AW == 0 {
		goto et
	}
eu:
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(g == 23) != 0 {
		goto ev
	}
ew:
	Bv = m.G1
	if Bv == 0 {
		goto ex
	}
P:
	lo = 1
	BF = m.G1
	if BF == lo {
		gG = aN
		gH = bb
		gI = ch
		gJ = ci
		gK = bc
		gL = lo
		goto k
	}
	goto aD
cs:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 32
	ph = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(X)))
	pj = *(*int32)(unsafe.Add(a, uint32(X)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(X)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(X)+20))
	pm = *(*int32)(unsafe.Add(a, uint32(X)+24))
	pn = *(*int32)(unsafe.Add(a, uint32(X)+28))
	po = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ej = pp
	hK = pk
	ek = pl
	e = pj
	d = pi
	ck = pm
	f = po
	bd = pn
	goto ct
a:
	Bw = m.G2
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = p
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA + 4
	BB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(BB)))
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = o
	BC = m.G2
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = BE + 32
	goto P
cu:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	g = pw
	goto cv
cw:
	py = m.G0
	cl = py - 112
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+64)) = ej
	cm = cl + 60
	c = cl
	goto cx
cy:
	aO = 0
	pA = m.G1
	if pA == 2 {
		goto ey
	}
	aP = cm
	hM = aO
	hN = aO
	hO = aO
	hP = aO
ez:
	pK = m.G1
	if pK == 2 {
		goto eA
	}
	hQ = aO
eB:
	pR = m.G1
	if pR == 0 {
		goto eC
	}
	em = hM
	en = hN
	bf = hO
	eo = hP
	hT = aO
eD:
	pV = m.G1
	if pV == 0 {
		goto eE
	}
	cp = em
	cq = en
eF:
	pY = m.G1
	if cq != 0 {
		goto eG
	}
	hW = 1
eH:
	if hW != 0 {
		goto eI
	}
eJ:
	p3 = m.G1
	if p3 == 0 {
		goto eK
	}
	h0 = bf
eL:
	bg = h0
f:
	p7 = m.G1
	if p7 == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	qh = m.G1
	if qh == 1 {
		h = cm
		i = ek
		j = e
		k = d
		l = ck
		n = f
		o = bd
		p = 0
		goto a
	}
	bi = h1
	goto cz
ey:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 20
	pE = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(be)))
	pG = *(*int32)(unsafe.Add(a, uint32(be)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(be)+12))
	pI = *(*int32)(unsafe.Add(a, uint32(be)+16))
	pJ = *(*int32)(unsafe.Add(a, uint32(be)+8))
	aP = pF
	hM = pG
	hN = pJ
	hO = pH
	hP = pI
	goto ez
eN:
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = 0
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 4
	qd = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aP
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = eo
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 20
	h1 = 0
	goto Q
eA:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	hQ = pQ
	goto eB
eC:
	pS = m.G0
	el = pS - 16
	m.G0 = el
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = cn
	pT = *(*int32)(unsafe.Add(a, uint32(cn)))
	pU = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	hR = pT + pU<<2
	hS = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	em = hS
	en = hR
	bf = 0
	eo = el
	hT = base.B2i32(uint32(hR) <= uint32(hS))
	goto eD
eE:
	if hT == 0 {
		goto eO
	}
eP:
	if aP == 0 {
		bg = bf
		goto f
	}
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = hV
	bg = hV
	goto f
eQ:
	cp = co
	cq = base.B2i32(aP == 0)
	goto eF
eO:
	co = em
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = *(*int32)(unsafe.Add(a, uint32(co+16)))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW))))
	if pX&128 == 0 {
		goto eQ
	}
	hU = co + 28
	if uint32(hU) < uint32(en) {
		co = hU
		goto eR
	}
	goto eP
eG:
	hW = pY
	goto eH
eI:
	pZ = m.G1
	hX = 0
	if base.B2i32(pZ == hX)|base.B2i32(hQ == hX) != 0 {
		goto eS
	}
	hY = cq
eT:
	p2 = m.G1
	if p2 == 0 {
		goto eU
	}
eV:
	goto eJ
eS:
	m.StepsLeft = b - 1
	p0 = Fn7396(m, cp)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto eN
	}
	hY = p0
	goto eT
eU:
	*(*int32)(unsafe.Add(a, uint32(aP))) = hY
	goto eV
eK:
	p4 = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	m.StepsLeft = b - 1
	ep = Fn4020(m, p4)
	a = m.M
	b = m.StepsLeft
	if ep == 2 {
		bg = bf
		goto f
	}
	hZ = ep + 16
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+1)))
	if p5&32 == 0 {
		bg = hZ
		goto f
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = p6
	goto eL
eM:
	m.G0 = eo + 16
	h1 = bg
	goto Q
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bi
	eq = base.B2i32(bi == 0)
	goto cB
cC:
	if eq == 0 {
		goto eW
	}
	qm = base.B2i32(e == 10)
	if e == 10 {
		u = 0
		cW = qm
		e8 = e
		bo = ck
		aE = bd
		goto J
	}
R:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cr
	h3 = 12
	qn = *(*int32)(unsafe.Add(a, uint32(d+h3)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = qn
	h4 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	er = *(*int32)(unsafe.Add(a, uint32(h4+16)))
	h5 = *(*int32)(unsafe.Add(a, uint32(er+44)))
	qo = *(*int32)(unsafe.Add(a, uint32(h4+h3)))
	h6 = base.B2i32(h5 != qo)
	if h6 == cr {
		goto eX
	}
	es = cr
eY:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = es
	et = es
	aQ = h6
	O = er
	v = h5
	goto cD
eW:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	qk = base.B2i32(e != 10)
	if e != 10 {
		goto R
	}
	ql = base.B2i32(h2 != 2)
	if h2 != 2 {
		goto R
	}
	u = bi
	cW = ql
	e8 = e
	bo = qk
	aE = bd
	goto J
eX:
	qp = *(*int32)(unsafe.Add(a, uint32(er+48)))
	es = qp
	goto eY
cE:
	m.StepsLeft = b - 1
	qr = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	h7 = 1
	qs = m.G1
	if qs == h7 {
		h = et
		i = aQ
		j = e
		k = d
		l = O
		n = f
		o = v
		p = h7
		goto a
	}
	aR = qr
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aR
	goto cH
cI:
	qv = m.G1
	if qv == 2 {
		goto eZ
	}
	r = aR
	h9 = 0
e0:
	qC = m.G0
	qD = m.G1
	if qD != 0 {
		goto e1
	}
	eu = qC
e2:
	qE = m.G1
	qF = m.G1
	if qF == 2 {
		goto e3
	}
	ia = 0
e4:
	if base.B2i32(qE == 0)|base.B2i32(ia == 0) != 0 {
		goto e5
	}
	ic = r
e6:
	qP = m.G1
	if qP == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	qZ = m.G1
	if qZ == 1 {
		h = aR
		i = aQ
		j = e
		k = d
		l = O
		n = f
		o = v
		p = 2
		goto a
	}
	ew = ie
	goto cJ
e8:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = 0
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(id))) = r
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = eu
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 8
	ie = 0
	goto S
eZ:
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy - 8
	qz = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(qz)))
	qA = *(*int32)(unsafe.Add(a, uint32(h8)))
	qB = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	r = qA
	h9 = qB
	goto e0
e1:
	eu = h9
	goto e2
e3:
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI - 4
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	ia = qL
	goto e4
e5:
	qM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	switch qM {
	case 0:
		goto e9
	case 1:
		goto fa
	default:
	case 3:
		goto fb
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	qO = m.G1
	if qO == 1 {
		goto e8
	}
	ic = ev
	goto e6
e9:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = r
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 24584
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 8
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[28])) = r
	m.StepsLeft = b - 1
	Fn8223(m, r)
	a = m.M
	b = m.StepsLeft
	ev = -1
	goto p
fb:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	ev = qN
	goto p
fa:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24]))) = 2
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ib
	ev = ib
	goto p
e7:
	m.G0 = eu
	ie = ic
	goto S
cK:
	cs = ew
	goto cL
cM:
	if cs != 0 {
		ix = cs
		goto cR
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ct = q2
	goto cN
cO:
	bj = 0
	q4 = m.G1
	if q4 == 2 {
		goto fc
	}
	cv = ct
	ig = bj
	ih = bj
	ii = bj
fd:
	rd = m.G1
	if rd == 2 {
		goto fe
	}
	ij = bj
ff:
	rk = m.G1
	rl = m.G1
	if rl != 0 {
		goto fg
	}
	ik = 12
	il = *(*int32)(unsafe.Add(a, uint32(cv+ik)))
	im = 16
	in = il + im
	rm = *(*int32)(unsafe.Add(a, uint32(in)))
	io = 0
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+im)))
	rn = *(*int32)(unsafe.Add(a, uint32(iq+44)))
	ro = *(*int32)(unsafe.Add(a, uint32(ip+ik)))
	if rn == ro {
		goto fh
	}
	ex = io
fi:
	ir = *(*int32)(unsafe.Add(a, uint32(il+20)))
	ey = rm
	ez = ir
	eA = ex
	is = base.B2i32(ex == ir)
fj:
	if is != 0 {
		goto fk
	}
	it = 1
fl:
	eB = 0
	rq = m.G1
	if base.B2i32(rq == eB)|base.B2i32(ij == eB) != 0 {
		goto fm
	}
	iu = eB
fn:
	if iu != 0 {
		goto fo
	}
fp:
	rs = m.G1
	if rs == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	rC = m.G1
	if rC == 1 {
		h = ct
		i = aQ
		j = e
		k = d
		l = O
		n = f
		o = v
		p = 3
		goto a
	}
	iw = iv
	goto cP
fc:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 16
	q8 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	ra = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = q9
	ig = rc
	ih = ra
	ii = rb
	goto fd
fr:
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = 0
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 4
	ry = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ey
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 16
	iv = 0
	goto T
fe:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	ij = rj
	goto ff
fg:
	ey = ig
	ez = ih
	eA = ii
	is = bj
	goto fj
fh:
	rp = *(*int32)(unsafe.Add(a, uint32(iq+48)))
	ex = rp
	goto fi
fk:
	it = rk
	goto fl
fm:
	iu = it
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn7443(m, ez, eA)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		goto fr
	}
	goto fp
fq:
	iv = ey
	goto T
cQ:
	rE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = aQ
	e3 = e
	cS = O
	cT = rE
	goto I
cS:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 68
	iy = 1
	iz = d + 84
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	iB = iA & iy
	if iB != 0 {
		goto fs
	}
	rG = iA | 1
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(rG)
	cx = 0
ft:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	if iB != 0 {
		cR = cx
		e3 = e
		cS = O
		cT = d
		goto I
	}
	rH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cy = rH
	eC = cx
	goto cT
fs:
	cx = iy
	goto ft
cU:
	m.StepsLeft = b - 1
	rJ = Fn2378(m, cy)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		h = cy
		i = eC
		j = e
		k = d
		l = O
		n = f
		o = v
		p = 4
		goto a
	}
	P = rJ
	goto cV
cW:
	eD = eC
	goto cX
cY:
	if eD == 0 {
		goto fu
	}
fv:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cz = iC
	cA = base.B2i32(iC == 0)
	goto cZ
fu:
	rN = base.B2i32(P == 2)
	if P == 2 {
		iH = rN
		eI = O
		goto c9
	}
	goto fv
c0:
	if cA != 0 {
		eE = cA
		goto U
	}
	cB = cz & 3
	if cB != 0 {
		eE = cB
		goto U
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1)))
	rP = base.B2i32(iD&8 == 0)
	if iD&8 == 0 {
		iE = rP
		eH = cB
		goto c6
	}
	eE = cB
U:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cC = rQ
	eF = eE
	goto c1
c2:
	m.StepsLeft = b - 1
	rS = Fn4420(m, cC)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		h = P
		i = cC
		j = e
		k = d
		l = eF
		n = f
		o = v
		p = 5
		goto a
	}
	eG = rS
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eG
	goto c5
c7:
	iF = base.B2i32(e == 10)
	if e == 10 {
		Q = iF
		Z = e
		R = eH
		goto d
	}
	iG = iF
	goto c8
da:
	if e == 0 {
		goto V
	}
	if e&3 != 0 {
		goto V
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	rX = base.B2i32(iI&31 == 26)
	if iI&31 == 26 {
		Q = rX
		Z = e
		R = eI
		goto d
	}
V:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rY = base.B2i32(e == 2)
	if e == 2 {
		Q = bk
		Z = e
		R = rY
		goto d
	}
	rZ = base.B2i32(bk == e)
	if bk == e {
		Q = bk
		Z = e
		R = rZ
		goto d
	}
	r0 = *(*int32)(unsafe.Add(a, _consts[22]))
	cD = bk
	aD = r0
	goto db
dc:
	r2 = m.G1
	if r2 == 2 {
		goto fw
	}
	cE = cD
	eK = aD
	cF = e
fx:
	sa = m.G1
	if sa == 2 {
		goto fy
	}
	eL = 0
fz:
	sh = m.G1
	iJ = 0
	if base.B2i32(sh == iJ)|base.B2i32(eL == iJ) != 0 {
		goto fA
	}
fB:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(eL == 1) != 0 {
		goto fC
	}
fD:
	sm = m.G1
	if sm == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	sw = m.G1
	if sw == 1 {
		h = P
		i = cD
		j = e
		k = d
		l = aD
		n = f
		o = v
		p = 6
		goto a
	}
	iN = iM
	goto dd
fw:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 12
	r6 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	r8 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	cE = r7
	eK = r8
	cF = r9
	goto fx
X:
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(so))) = iL
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 4
	ss = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = cE
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = cF
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 12
	iM = 0
	goto W
fy:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 4
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	eL = sg
	goto fz
fA:
	m.StepsLeft = b - 1
	Fn6851(m, cE)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		iL = 0
		goto X
	}
	goto fB
fC:
	m.StepsLeft = b - 1
	sk = Fn6854(m, cE, eK, cF)
	a = m.M
	b = m.StepsLeft
	iK = 1
	sl = m.G1
	if sl == iK {
		iL = iK
		goto X
	}
	goto fD
fE:
	iM = cF
	goto W
de:
	sy = *(*int32)(unsafe.Add(a, _consts[22]))
	cG = sy
	goto df
dg:
	eN = 0
	sA = m.G1
	if sA == 2 {
		goto fF
	}
	Y = e
	eP = cG
	iO = eN
fG:
	sI = m.G1
	if sI == 2 {
		goto fH
	}
	eQ = eN
fI:
	sP = m.G1
	if sP == 0 {
		goto fJ
	}
	eR = eN
	aS = iO
fK:
	sQ = m.G1
	sR = m.G1
	if sR != 0 {
		goto fL
	}
	if eR != 0 {
		cH = aS
		goto q
	}
	if Y&3 != 0 {
		cH = aS
		goto q
	}
	sS = *(*int32)(unsafe.Add(a, uint32(Y)))
	iQ = base.B2i32(sS&30 != 2)
fM:
	if iQ != 0 {
		goto fN
	}
	iR = 1
fO:
	if iR != 0 {
		goto fP
	}
	eT = Y
fQ:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(eQ == 1) != 0 {
		goto fR
	}
	iU = aS
fS:
	cH = iU
q:
	s0 = m.G1
	if s0 == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ta = m.G1
	if ta == 1 {
		h = P
		i = cG
		j = e
		k = d
		l = aD
		n = f
		o = v
		p = 7
		goto a
	}
	cI = iX
	goto dh
fF:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 12
	sE = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(eO)))
	sG = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	sH = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	Y = sF
	eP = sG
	iO = sH
	goto fG
Z:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = iW
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = iV
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = aS
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 12
	iX = 0
	goto Y
fH:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	eQ = sO
	goto fI
fJ:
	iP = 0
	eR = base.B2i32(Y == iP)
	aS = iP
	goto fK
fL:
	iQ = eR
	goto fM
fN:
	iR = sQ
	goto fO
fP:
	sT = m.G1
	iS = 0
	if base.B2i32(sT == iS)|base.B2i32(eQ == iS) != 0 {
		goto fU
	}
	eS = Y
fV:
	sW = m.G1
	if sW|eS == 0 {
		cH = aS
		goto q
	}
	eT = eS
	goto fQ
fU:
	m.StepsLeft = b - 1
	sU = Fn6831(m, Y)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		iV = Y
		iW = 0
		goto Z
	}
	eS = sU
	goto fV
fR:
	m.StepsLeft = b - 1
	sY = Fn6861(m, eT, eP)
	a = m.M
	b = m.StepsLeft
	iT = 1
	sZ = m.G1
	if sZ == iT {
		iV = eT
		iW = iT
		goto Z
	}
	iU = sY
	goto fS
fT:
	iX = cH
	goto Y
di:
	if cI != 0 {
		Q = cI
		Z = e
		R = aD
		goto d
	}
	tc = *(*int32)(unsafe.Add(a, _consts[22]))
	cJ = tc
	goto dj
dk:
	iY = 2
	te = m.G1
	if te == iY {
		goto fW
	}
	cK = e
	eW = cJ
	cL = iY
fX:
	tm = m.G1
	if tm == 2 {
		goto fY
	}
	eX = 0
fZ:
	tt = m.G1
	iZ = 0
	if base.B2i32(tt == iZ)|base.B2i32(eX == iZ) != 0 {
		goto f0
	}
f1:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(eX == 1) != 0 {
		goto f2
	}
f3:
	ty = m.G1
	if ty == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	tI = m.G1
	if tI == 1 {
		h = P
		i = cJ
		j = e
		k = d
		l = aD
		n = f
		o = v
		p = 8
		goto a
	}
	i3 = i2
	goto dl
fW:
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th - 12
	ti = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(ti)))
	tj = *(*int32)(unsafe.Add(a, uint32(eV)))
	tk = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	cK = tj
	eW = tk
	cL = tl
	goto fX
ab:
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = i1
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + 4
	tE = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = cK
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = cL
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 12
	i2 = 0
	goto aa
fY:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 4
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	eX = ts
	goto fZ
f0:
	m.StepsLeft = b - 1
	Fn6851(m, cK)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		i1 = 0
		goto ab
	}
	goto f1
f2:
	m.StepsLeft = b - 1
	tw = Fn6854(m, cK, eW, cL)
	a = m.M
	b = m.StepsLeft
	i0 = 1
	tx = m.G1
	if tx == i0 {
		i1 = i0
		goto ab
	}
	goto f3
f4:
	i2 = cL
	goto aa
dm:
	bl = P
	goto dn
do:
	i4 = tJ
	goto dp
dq:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(g == 9) != 0 {
		goto f5
	}
	aT = bl
f6:
	uf = m.G1
	if uf == 0 {
		goto f7
	}
	cN = Z
f8:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(g == 10) != 0 {
		goto f9
	}
	jd = cN
ga:
	uN = m.G1
	if uN == 0 {
		goto gb
	}
	cQ = jd
gc:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(g == 11) != 0 {
		goto gd
	}
ge:
	je = aT
	jf = cQ
	goto dr
f5:
	tM = m.G1
	if tM == 2 {
		goto gf
	}
	cM = d
gg:
	tT = m.G1
	tU = m.G1
	if tU == 2 {
		goto gh
	}
	i5 = 0
gi:
	if base.B2i32(tT == 0)|base.B2i32(i5 == 0) != 0 {
		goto gj
	}
	i6 = cM
gk:
	t3 = m.G1
	if t3 == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ue = m.G1
	if ue == 1 {
		h = bl
		i = Q
		j = Z
		k = d
		l = R
		n = f
		o = v
		p = 9
		goto a
	}
	aT = i8
	goto f6
gf:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 4
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	cM = tS
	goto gg
gm:
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = bm
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	i7 = 4
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + i7
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = cM
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + i7
	i8 = 0
	goto ac
gh:
	tV = m.G2
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = tX - 4
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	i5 = t0
	goto gi
gj:
	bm = 0
	m.StepsLeft = b - 1
	t1 = Fn7403(m, cM, bm, -1, bm, bm, bm)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		goto gm
	}
	i6 = t1
	goto gk
gl:
	i8 = i6
	goto ac
f7:
	ug = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cN = ug
	goto f8
f9:
	ui = m.G1
	if ui == 2 {
		goto gn
	}
	cO = cN
	e0 = 3553
	cP = aT
gp:
	uq = m.G1
	if uq == 2 {
		goto gq
	}
	e1 = 0
gr:
	ux = m.G1
	i9 = 0
	if base.B2i32(ux == i9)|base.B2i32(e1 == i9) != 0 {
		goto gs
	}
gt:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(e1 == 1) != 0 {
		goto gu
	}
gv:
	uC = m.G1
	if uC == 0 {
		goto gw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	uM = m.G1
	if uM == 1 {
		h = aT
		i = Q
		j = cN
		k = d
		l = R
		n = f
		o = v
		p = 10
		goto a
	}
	jd = jc
	goto ga
gn:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 12
	um = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(um)))
	un = *(*int32)(unsafe.Add(a, uint32(eZ)))
	uo = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	up = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	cO = un
	e0 = uo
	cP = up
	goto gp
ae:
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = jb
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 4
	uI = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = cO
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = cP
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 12
	jc = 0
	goto ad
gq:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	e1 = uw
	goto gr
gs:
	m.StepsLeft = b - 1
	Fn6851(m, cO)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == 1 {
		jb = 0
		goto ae
	}
	goto gt
gu:
	m.StepsLeft = b - 1
	uA = Fn6854(m, cO, e0, cP)
	a = m.M
	b = m.StepsLeft
	ja = 1
	uB = m.G1
	if uB == ja {
		jb = ja
		goto ae
	}
	goto gv
gw:
	jc = cP
	goto ad
gb:
	uO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cQ = uO
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn2491(m, cQ, aT)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		h = aT
		i = Q
		j = cQ
		k = d
		l = R
		n = f
		o = v
		p = 11
		goto a
	}
	goto ge
ds:
	ji = je
	goto dv
dt:
	uS = jh & 254
	*(*uint8)(unsafe.Add(a, uint32(jg))) = uint8(uS)
	goto du
dw:
	uU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(cT+12))) = uU
	cU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	uV = m.G0
	e4 = uV - 16
	m.G0 = e4
	if cU == 0 {
		goto r
	}
	uW = *(*int32)(unsafe.Add(a, _consts[29]))
	if uW != 0 {
		goto gx
	}
	m.StepsLeft = b - 1
	Fn8210(m, cU)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = e4 + 16
	jl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e7 != 0 {
		gw = jl
		gx = cR
		gy = e7
		a3 = d
		gz = cS
		gA = f
		gB = v
		goto O
	}
	jm = jl
	jn = e7
	goto dx
gx:
	jj = *(*int32)(unsafe.Add(a, _consts[30]))
	if jj == 0 {
		goto gy
	}
	bn = jj
gz:
	if bn == 0 {
		cV = bn
		goto g
	}
	uY = *(*int32)(unsafe.Add(a, _consts[31]))
	if uY != 0 {
		cV = bn
		goto g
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(bn+328)))
	m.StepsLeft = b - 1
	Fn2890(m, uZ, cU)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	m.StepsLeft = b - 1
	u0 = Fn2800(m, cV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, u0, cU)
	a = m.M
	b = m.StepsLeft
	goto r
gy:
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = e5
	e6 = 0
	if e5 == e6 {
		cV = e6
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	if jk == 0 {
		cV = e6
		goto g
	}
	uX = *(*int32)(unsafe.Add(a, uint32(jk+12)))
	bn = uX
	goto gz
dy:
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if u2 != 2 {
		goto gA
	}
	jp = cW
gB:
	u3 = m.G0
	jq = *(*int32)(unsafe.Add(a, _consts[30]))
	if jq != 0 {
		e9 = jq
		goto af
	}
	jr = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(u3-16)+12)) = jr
	js = 0
	jt = *(*int32)(unsafe.Add(a, uint32(jr+28)))
	if jt == js {
		e9 = js
		goto af
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(jt+12)))
	e9 = u4
af:
	u5 = *(*int32)(unsafe.Add(a, uint32(e9+316)))
	cX = jp
	cY = base.B2i32(u5&-3 == 0)
	goto dz
gA:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = jo
	jp = jo
	goto gB
dA:
	if cY != 0 {
		bN = u
		ad = cX
		ae = cY
		aI = bo
		aJ = aE
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if fa == 2 {
		bN = u
		ad = cX
		ae = fa
		aI = bo
		aJ = aE
		goto e
	}
	u7 = *(*int32)(unsafe.Add(a, _consts[32]))
	bp = 0
	aU = fa
	cZ = u7
	goto dB
dC:
	m.StepsLeft = b - 1
	u9 = Fn4428(m, aU, cZ)
	a = m.M
	b = m.StepsLeft
	va = m.G1
	if va == 1 {
		h = u
		i = bp
		j = aU
		k = d
		l = cZ
		n = f
		o = aE
		p = 12
		goto a
	}
	c0 = u9
	goto dD
dE:
	if c0 != 0 {
		bN = u
		ad = bp
		ae = aU
		aI = c0
		aJ = aE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 10
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ju
	jv = 12
	jw = *(*int32)(unsafe.Add(a, uint32(d+jv)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(d+28)))
	fb = *(*int32)(unsafe.Add(a, uint32(jx+16)))
	vc = *(*int32)(unsafe.Add(a, uint32(fb+44)))
	vd = *(*int32)(unsafe.Add(a, uint32(jx+jv)))
	jy = base.B2i32(vc != vd)
	if jy == ju {
		goto gC
	}
	fc = bp
	jA = jy
gD:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fc
	c1 = fc
	fd = jA
	bq = fb
	aV = jw
	goto dF
gC:
	jz = fb + 48
	ve = *(*int32)(unsafe.Add(a, uint32(jz)))
	fc = ve
	jA = jz
	goto gD
dG:
	m.StepsLeft = b - 1
	vg = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	vh = m.G1
	if vh == 1 {
		h = u
		i = c1
		j = fd
		k = d
		l = bq
		n = f
		o = aV
		p = 13
		goto a
	}
	aF = vg
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aF
	goto dJ
dK:
	vk = m.G1
	if vk == 2 {
		goto gE
	}
	s = aF
	jC = 0
gF:
	vr = m.G0
	vs = m.G1
	if vs != 0 {
		goto gG
	}
	fe = vr
gH:
	vt = m.G1
	vu = m.G1
	if vu == 2 {
		goto gI
	}
	jD = 0
gJ:
	if base.B2i32(vt == 0)|base.B2i32(jD == 0) != 0 {
		goto gK
	}
	jF = s
gL:
	vE = m.G1
	if vE == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	vO = m.G1
	if vO == 1 {
		h = u
		i = c1
		j = aF
		k = d
		l = bq
		n = f
		o = aV
		p = 14
		goto a
	}
	c2 = jH
	goto dL
gN:
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = 0
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 4
	vK = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = s
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = fe
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 8
	jH = 0
	goto ag
gE:
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn - 8
	vo = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(vo)))
	vp = *(*int32)(unsafe.Add(a, uint32(jB)))
	vq = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	s = vp
	jC = vq
	goto gF
gG:
	fe = jC
	goto gH
gI:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 4
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	jD = vA
	goto gJ
gK:
	vB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	switch vB {
	case 0:
		goto gO
	case 1:
		goto gP
	default:
	case 3:
		goto gQ
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	vD = m.G1
	if vD == 1 {
		goto gN
	}
	jF = ff
	goto gL
gO:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = s
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 24584
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 8
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[27]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	m.StepsLeft = b - 1
	Fn8223(m, s)
	a = m.M
	b = m.StepsLeft
	ff = -1
	goto s
gQ:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	vC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	ff = vC
	goto s
gP:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24]))) = 2
	jE = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = jE
	ff = jE
	goto s
gM:
	m.G0 = fe
	jH = jF
	goto ag
dM:
	if c2 != 0 {
		kK = u
		bI = c2
		ac = aF
		bJ = bq
		a1 = aV
		goto ea
	}
	jI = d + 76
	*(*int32)(unsafe.Add(a, uint32(jI))) = 2
	jJ = c + 68
	*(*int32)(unsafe.Add(a, uint32(d+12))) = jJ
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c3 = vQ
	c4 = jI
	fg = jJ
	goto dN
dO:
	fh = 0
	vS = m.G1
	if vS == 2 {
		goto gR
	}
	S = c3
	jK = fh
	fj = fh
gS:
	v0 = m.G1
	if v0 == 2 {
		goto gT
	}
	fk = fh
gU:
	v7 = m.G1
	if v7 == 0 {
		goto gV
	}
	fm = jK
gW:
	wa = m.G1
	jN = 0
	if base.B2i32(wa == jN)|base.B2i32(fk == jN) != 0 {
		goto gX
	}
	aG = fm
gY:
	wd = m.G1
	if wd != 0 {
		goto gZ
	}
	fo = base.B2i32(aG == 0)
g0:
	we = m.G1
	if we == 0 {
		goto g1
	}
g2:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(fk == 1) != 0 {
		goto g3
	}
	jP = aG
g4:
	jQ = jP
g5:
	wj = m.G1
	if wj == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	wt = m.G1
	if wt == 1 {
		h = u
		i = c3
		j = c4
		k = d
		l = fg
		n = f
		o = aV
		p = 15
		goto a
	}
	K = fq
	goto dP
gR:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 12
	vW = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(vW)))
	vX = *(*int32)(unsafe.Add(a, uint32(fi)))
	vY = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	vZ = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	S = vX
	jK = vZ
	fj = vY
	goto gS
ah:
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = jT
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo + 4
	wp = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = S
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = jR
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = jS
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 12
	fq = 0
	goto t
gT:
	v1 = m.G2
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = v3 - 4
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	fk = v6
	goto gU
gV:
	v8 = base.B2i32(S == 0)
	if S == 0 {
		fl = v8
		goto u
	}
	jL = S & 3
	if jL != 0 {
		fl = jL
		goto u
	}
	jM = *(*int32)(unsafe.Add(a, uint32(S)))
	v9 = base.B2i32(jM&31 != 5)
	if jM&31 != 5 {
		fl = v9
		goto u
	}
	fq = S
	goto t
u:
	fm = fl
	goto gW
gX:
	fn = 0
	m.StepsLeft = b - 1
	wb = Fn6978(m, S, 3473, fn, fn)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		jR = fm
		jS = fj
		jT = fn
		goto ah
	}
	aG = wb
	goto gY
gZ:
	fo = fj
	goto g0
g1:
	if fo != 0 {
		goto ai
	}
	if aG&3 != 0 {
		goto ai
	}
	wf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if wf&31 == 5 {
		jQ = aG
		goto g5
	}
ai:
	goto g2
g3:
	m.StepsLeft = b - 1
	wh = Fn4425(m, S)
	a = m.M
	b = m.StepsLeft
	jO = 1
	wi = m.G1
	if wi == jO {
		jR = aG
		jS = fo
		jT = jO
		goto ah
	}
	jP = wh
	goto g4
g6:
	fq = jQ
	goto t
dQ:
	wv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c4))) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jU = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if br == jU {
		goto aj
	}
	if br&3 != 0 {
		goto aj
	}
	bs = br + 4
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if c5 == 0 {
		goto g7
	}
	wx = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	if wx&8220 != 0 {
		goto g8
	}
	jX = c5
g9:
	jY = jX
ha:
	L = jY
	bt = ww
	aa = base.B2i32(u == jU)
	goto dR
aj:
	switch br {
	case 0:
		bs = 18652948
		goto h
	default:
	case 2:
		goto hb
	case 6:
		goto hc
	}
	if br&1 != 0 {
		goto hd
	}
	jV = 18654428
he:
	bs = jV
	goto h
hc:
	bs = 18652944
	goto h
hb:
	bs = 18652940
	goto h
hd:
	jV = 18652876
	goto he
g7:
	jY = 0
	goto ha
g8:
	jW = c5
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(jW+20)))
	wy = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	if wy&8220 != 0 {
		jW = fr
		goto hf
	}
	jX = fr
	goto g9
dS:
	if aa != 0 {
		aX = u
		fB = bt
		goto L
	}
	jZ = base.B2i32(bt == 0)
	if bt == 0 {
		aX = u
		fB = jZ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	fs = j0
	c6 = jZ
	goto dT
dU:
	c7 = 0
	wB = m.G1
	if wB == 2 {
		goto hg
	}
	ft = 16976240
	c8 = c
	j1 = c7
	fu = c7
	j2 = c7
hh:
	wL = m.G1
	if wL == 2 {
		goto hi
	}
	fv = c7
hj:
	wS = m.G1
	if wS == 0 {
		goto hk
	}
	fx = j1
	fy = j2
hl:
	wT = m.G1
	j4 = 0
	if base.B2i32(wT == j4)|base.B2i32(fv == j4) != 0 {
		goto hm
	}
	aW = fx
hn:
	wW = m.G1
	if wW == 0 {
		goto ho
	}
	fz = fu
hp:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(fv == 1) != 0 {
		goto hq
	}
hr:
	w1 = m.G1
	if w1 == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	xb = m.G1
	if xb == 1 {
		h = fs
		i = K
		j = L
		k = d
		l = c6
		n = f
		o = aa
		p = 16
		goto a
	}
	fA = kb
	goto dV
hg:
	wC = m.G2
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = wE - 20
	wF = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(wF)))
	wG = *(*int32)(unsafe.Add(a, uint32(bu)))
	wH = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	wI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	wJ = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	wK = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ft = wG
	c8 = wK
	j1 = wH
	fu = wI
	j2 = wJ
	goto hh
al:
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = ka
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 + 4
	w7 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = j8
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = j9
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = fy
	w8 = m.G2
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(w8))) = xa + 20
	kb = 0
	goto ak
hi:
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO - 4
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	fv = wR
	goto hj
hk:
	j3 = m.G0
	fw = j3 - 16
	m.G0 = fw
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = c8
	fx = j3
	fy = fw
	goto hl
hm:
	m.StepsLeft = b - 1
	wU = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == 1 {
		j8 = fx
		j9 = fu
		ka = 0
		goto al
	}
	aW = wU
	goto hn
ho:
	j5 = aW + 16
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if wX&32 != 0 {
		goto ht
	}
	j6 = j5
hu:
	fz = j6
	goto hp
ht:
	wY = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = wY
	goto hu
hq:
	m.StepsLeft = b - 1
	Fn5799(m, aW, fz, ft, c8)
	a = m.M
	b = m.StepsLeft
	j7 = 1
	w0 = m.G1
	if w0 == j7 {
		j8 = aW
		j9 = fz
		ka = j7
		goto al
	}
	goto hr
hs:
	m.G0 = fy + 16
	kb = aW
	goto ak
dW:
	aY = fB
	goto dX
dY:
	if aY != 0 {
		kn = aX
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	c9 = c + 16
	goto dZ
d0:
	da = 0
	xg = m.G1
	if xg == 2 {
		goto hv
	}
	fC = 16976209
	db = c9
	kc = da
	fD = da
	kd = da
hw:
	xq = m.G1
	if xq == 2 {
		goto hx
	}
	fE = da
hy:
	xx = m.G1
	if xx == 0 {
		goto hz
	}
	fG = kc
	fH = kd
hA:
	xy = m.G1
	kf = 0
	if base.B2i32(xy == kf)|base.B2i32(fE == kf) != 0 {
		goto hB
	}
	aZ = fG
hC:
	xB = m.G1
	if xB == 0 {
		goto hD
	}
	fI = fD
hE:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(fE == 1) != 0 {
		goto hF
	}
hG:
	xG = m.G1
	if xG == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	xQ = m.G1
	if xQ == 1 {
		h = c9
		i = K
		j = L
		k = d
		l = aY
		n = f
		o = aa
		p = 17
		goto a
	}
	fJ = km
	goto d1
hv:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 20
	xk = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(xk)))
	xl = *(*int32)(unsafe.Add(a, uint32(bw)))
	xm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	xn = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	xo = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	xp = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	fC = xl
	db = xp
	kc = xm
	fD = xn
	kd = xo
	goto hw
an:
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = kl
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL + 4
	xM = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = kk
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = fH
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP + 20
	km = 0
	goto am
hx:
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt - 4
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	fE = xw
	goto hy
hz:
	ke = m.G0
	fF = ke - 16
	m.G0 = fF
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = db
	fG = ke
	fH = fF
	goto hA
hB:
	m.StepsLeft = b - 1
	xz = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		kj = fG
		kk = fD
		kl = 0
		goto an
	}
	aZ = xz
	goto hC
hD:
	kg = aZ + 16
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if xC&32 != 0 {
		goto hI
	}
	kh = kg
hJ:
	fI = kh
	goto hE
hI:
	xD = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = xD
	goto hJ
hF:
	m.StepsLeft = b - 1
	Fn5799(m, aZ, fI, fC, db)
	a = m.M
	b = m.StepsLeft
	ki = 1
	xF = m.G1
	if xF == ki {
		kj = aZ
		kk = fI
		kl = ki
		goto an
	}
	goto hG
hH:
	m.G0 = fH + 16
	km = aZ
	goto am
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	dc = c + 32
	goto d4
d5:
	dd = 0
	xU = m.G1
	if xU == 2 {
		goto hK
	}
	fK = 16976274
	de = dc
	ko = dd
	fL = dd
	kp = dd
hL:
	x4 = m.G1
	if x4 == 2 {
		goto hM
	}
	fM = dd
hN:
	yb = m.G1
	if yb == 0 {
		goto hO
	}
	fO = ko
	fP = kp
hP:
	yc = m.G1
	kr = 0
	if base.B2i32(yc == kr)|base.B2i32(fM == kr) != 0 {
		goto hQ
	}
	a0 = fO
hR:
	yf = m.G1
	if yf == 0 {
		goto hS
	}
	fQ = fL
hT:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(fM == 1) != 0 {
		goto hU
	}
hV:
	yk = m.G1
	if yk == 0 {
		goto hW
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	yu = m.G1
	if yu == 1 {
		h = dc
		i = K
		j = L
		k = d
		l = aY
		n = f
		o = aa
		p = 18
		goto a
	}
	kz = ky
	goto d6
hK:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 20
	xY = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(by)))
	x0 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	x1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	x2 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	x3 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fK = xZ
	de = x3
	ko = x0
	fL = x1
	kp = x2
	goto hL
ap:
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = kx
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + 4
	yq = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = fK
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = kv
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = kw
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = fP
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt + 20
	ky = 0
	goto ao
hM:
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 - 4
	x8 = m.G2
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	fM = ya
	goto hN
hO:
	kq = m.G0
	fN = kq - 16
	m.G0 = fN
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = de
	fO = kq
	fP = fN
	goto hP
hQ:
	m.StepsLeft = b - 1
	yd = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		kv = fO
		kw = fL
		kx = 0
		goto ap
	}
	a0 = yd
	goto hR
hS:
	ks = a0 + 16
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	if yg&32 != 0 {
		goto hX
	}
	kt = ks
hY:
	fQ = kt
	goto hT
hX:
	yh = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = yh
	goto hY
hU:
	m.StepsLeft = b - 1
	Fn5799(m, a0, fQ, fK, de)
	a = m.M
	b = m.StepsLeft
	ku = 1
	yj = m.G1
	if yj == ku {
		kv = a0
		kw = fQ
		kx = ku
		goto ap
	}
	goto hV
hW:
	m.G0 = fP + 16
	ky = a0
	goto ao
d7:
	bC = 0
	yw = m.G1
	if yw == 2 {
		goto hZ
	}
	ab = bA
	fR = bC
	kA = bC
	fS = bC
	fT = bC
h0:
	yG = m.G1
	if yG == 2 {
		goto h1
	}
	df = bC
h2:
	yN = m.G1
	if yN == 0 {
		goto h3
	}
	aH = kA
h4:
	yP = m.G1
	kB = 0
	if base.B2i32(yP == kB)|base.B2i32(df == kB) != 0 {
		goto h5
	}
	dg = fR
h6:
	yS = m.G1
	if yS == 0 {
		goto h7
	}
	fV = fS
	dh = fT
h8:
	yT = m.G1
	if yT == 0 {
		goto h9
	}
	di = ab
	dj = dg
	bE = fV
ia:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(df == 1) != 0 {
		goto ib
	}
	fX = di
ic:
	y3 = m.G1
	if y3 == 0 {
		goto id
	}
	fY = fX
	fZ = dj
	kG = bE
ie:
	y4 = m.G1
	if y4 == 0 {
		goto ig
	}
	f0 = fY
	f1 = kG
ih:
	y6 = m.G1
	if base.B2i32(y6 == 0)|base.B2i32(df == 2) != 0 {
		goto ii
	}
v:
	y9 = m.G1
	if y9 == 0 {
		goto ij
	}
aq:
	zj = m.G1
	if zj == 1 {
		h = bA
		i = K
		j = L
		k = d
		l = bB
		n = f
		o = aa
		p = 19
		goto a
	}
	goto d8
hZ:
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz - 20
	yA = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(yA)))
	yB = *(*int32)(unsafe.Add(a, uint32(bD)))
	yC = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	yD = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	yE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	yF = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ab = yB
	fR = yF
	kA = yC
	fS = yD
	fT = yE
	goto h0
w:
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = f6
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze + 4
	zf = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = f2
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = f5
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 20
	goto aq
h1:
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ - 4
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	df = yM
	goto h2
h3:
	yO = m.G0
	fU = yO - 16
	m.G0 = fU
	*(*int32)(unsafe.Add(a, uint32(fU)+8)) = ab
	aH = fU
	goto h4
h5:
	m.StepsLeft = b - 1
	yQ = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		f2 = ab
		f3 = fR
		f4 = fS
		f5 = fT
		f6 = 0
		goto w
	}
	dg = yQ
	goto h6
h7:
	kC = *(*int32)(unsafe.Add(a, _consts[33]))
	fV = kC
	dh = base.B2i32(dg == kC)
	goto h8
h9:
	if dh == 0 {
		goto ik
	}
il:
	kE = ab + 16
	yW = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if yX&32 != 0 {
		goto im
	}
	kF = kE
in:
	yZ = *(*int32)(unsafe.Add(a, _consts[34]))
	di = yZ
	dj = kF
	bE = yW
	goto ia
ik:
	yU = *(*int32)(unsafe.Add(a, uint32(fV+12)))
	kD = *(*int32)(unsafe.Add(a, uint32(yU+8)))
	yV = base.B2i32(0 <= kD)
	if 0 <= kD {
		fY = ab
		fZ = dg
		kG = yV
		goto ie
	}
	goto il
im:
	yY = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = yY
	goto in
ib:
	fW = 1
	m.StepsLeft = b - 1
	y1 = Fn8174(m, dj, fW, bE, di)
	a = m.M
	b = m.StepsLeft
	y2 = m.G1
	if y2 == fW {
		f2 = di
		f3 = dj
		f4 = bE
		f5 = dh
		f6 = fW
		goto w
	}
	fX = y1
	goto ic
id:
	if uint32(bE) <= uint32(fX) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aH + 8
	goto v
ig:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fY
	y5 = *(*int32)(unsafe.Add(a, _consts[35]))
	f0 = y5
	f1 = aH + 12
	goto ih
ii:
	kH = 1
	m.StepsLeft = b - 1
	y7 = Fn7065(m, fZ, f0, kH, f1)
	a = m.M
	b = m.StepsLeft
	y8 = m.G1
	if y8 == kH {
		f2 = f0
		f3 = fZ
		f4 = f1
		f5 = dh
		f6 = 2
		goto w
	}
	goto v
ij:
	m.G0 = aH + 16
	goto aq
d9:
	zl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = zl
	bG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	zm = m.G0
	f7 = zm - 16
	m.G0 = f7
	if bG == 0 {
		goto x
	}
	zn = *(*int32)(unsafe.Add(a, _consts[29]))
	if zn != 0 {
		goto io
	}
	m.StepsLeft = b - 1
	Fn8210(m, bG)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = f7 + 16
	bN = bG
	ad = K
	ae = L
	aI = bB
	aJ = aa
	goto e
io:
	kI = *(*int32)(unsafe.Add(a, _consts[30]))
	if kI == 0 {
		goto ip
	}
	bH = kI
iq:
	if bH == 0 {
		dk = bH
		goto i
	}
	zp = *(*int32)(unsafe.Add(a, _consts[31]))
	if zp != 0 {
		dk = bH
		goto i
	}
	zq = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	m.StepsLeft = b - 1
	Fn2890(m, zq, bG)
	a = m.M
	b = m.StepsLeft
	goto x
i:
	m.StepsLeft = b - 1
	zr = Fn2800(m, dk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, zr, bG)
	a = m.M
	b = m.StepsLeft
	goto x
ip:
	f8 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = f8
	f9 = 0
	if f8 == f9 {
		dk = f9
		goto i
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(f8+28)))
	if kJ == 0 {
		dk = f9
		goto i
	}
	zo = *(*int32)(unsafe.Add(a, uint32(kJ+12)))
	bH = zo
	goto iq
eb:
	zt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dl = zt
	goto ec
ed:
	bK = 0
	zv = m.G1
	if zv == 2 {
		goto ir
	}
	dn = dl
	kL = bK
	kM = bK
	kN = bK
is:
	zE = m.G1
	if zE == 2 {
		goto it
	}
	kO = bK
iu:
	zL = m.G1
	zM = m.G1
	if zM != 0 {
		goto iv
	}
	kP = 12
	kQ = *(*int32)(unsafe.Add(a, uint32(dn+kP)))
	kR = 16
	kS = kQ + kR
	zN = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(dn+28)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU+kR)))
	zO = *(*int32)(unsafe.Add(a, uint32(kV+44)))
	zP = *(*int32)(unsafe.Add(a, uint32(kU+kP)))
	if zO == zP {
		goto iw
	}
	ga = kT
ix:
	kW = *(*int32)(unsafe.Add(a, uint32(kQ+20)))
	gb = zN
	gc = kW
	gd = ga
	kX = base.B2i32(ga == kW)
iy:
	if kX != 0 {
		goto iz
	}
	kY = 1
iA:
	ge = 0
	zR = m.G1
	if base.B2i32(zR == ge)|base.B2i32(kO == ge) != 0 {
		goto iB
	}
	kZ = ge
iC:
	if kZ != 0 {
		goto iD
	}
iE:
	zT = m.G1
	if zT == 0 {
		goto iF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	z3 = m.G1
	if z3 == 1 {
		h = dl
		i = bI
		j = ac
		k = d
		l = bJ
		n = f
		o = a1
		p = 20
		goto a
	}
	bL = k0
	goto ee
ir:
	zw = m.G2
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zw))) = zy - 16
	zz = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(zz)))
	zA = *(*int32)(unsafe.Add(a, uint32(dm)))
	zB = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	zC = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	zD = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	dn = zA
	kL = zD
	kM = zB
	kN = zC
	goto is
iG:
	zU = m.G2
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = 0
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY + 4
	zZ = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(zZ)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dn
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = gb
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + 16
	k0 = 0
	goto ar
it:
	zF = m.G2
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = zH - 4
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	kO = zK
	goto iu
iv:
	gb = kL
	gc = kM
	gd = kN
	kX = bK
	goto iy
iw:
	zQ = *(*int32)(unsafe.Add(a, uint32(kV+48)))
	ga = zQ
	goto ix
iz:
	kY = zL
	goto iA
iB:
	kZ = kY
	goto iC
iD:
	m.StepsLeft = b - 1
	Fn7443(m, gc, gd)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		goto iG
	}
	goto iE
iF:
	k0 = gb
	goto ar
ef:
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(z5+12))) = a1
	z6 = m.G0
	gf = z6 - 16
	m.G0 = gf
	if ac == 0 {
		goto y
	}
	z7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if z7 != 0 {
		goto iH
	}
	m.StepsLeft = b - 1
	Fn8210(m, ac)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = gf + 16
	if bL != 8 {
		bP = bL
		du = bI
		dv = ac
		a2 = d
		dw = bJ
		dx = f
		dy = a1
		goto N
	}
	dq = d + 76
	Ac = *(*int32)(unsafe.Add(a, uint32(dq)))
	Ad = *(*int32)(unsafe.Add(a, _consts[29]))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad+204)))
	if Ac != Ae {
		bP = bL
		du = bI
		dv = dq
		a2 = d
		dw = bJ
		dx = f
		dy = a1
		goto N
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(dq))) = k3
	k4 = k3
	k5 = dq
	goto eg
iH:
	k1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if k1 == 0 {
		goto iI
	}
	bM = k1
iJ:
	if bM == 0 {
		dp = bM
		goto j
	}
	z9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if z9 != 0 {
		dp = bM
		goto j
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(bM+328)))
	m.StepsLeft = b - 1
	Fn2890(m, Aa, ac)
	a = m.M
	b = m.StepsLeft
	goto y
j:
	m.StepsLeft = b - 1
	Ab = Fn2800(m, dp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, Ab, ac)
	a = m.M
	b = m.StepsLeft
	goto y
iI:
	gg = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = gg
	gh = 0
	if gg == gh {
		dp = gh
		goto j
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(gg+28)))
	if k2 == 0 {
		dp = gh
		goto j
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(k2+12)))
	bM = z8
	goto iJ
eh:
	k6 = 1
	k7 = d + 84
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7))))
	k9 = k8 & k6
	if k9 != 0 {
		goto iK
	}
	Ag = k8 | 1
	*(*uint8)(unsafe.Add(a, uint32(k7))) = uint8(Ag)
	gi = 0
iL:
	if k9 != 0 {
		gw = gi
		gx = ad
		gy = ae
		a3 = d
		gz = aI
		gA = f
		gB = aJ
		goto O
	}
	gj = gi
	bO = base.B2i32(f == 8)
	goto ei
iK:
	gi = k6
	goto iL
ej:
	if bO != 0 {
		gp = gj
		gq = ad
		gr = ae
		gs = d
		gt = bO
		goto M
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	dr = *(*int32)(unsafe.Add(a, uint32(Ai+12)))
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(dr+22))))
	if Aj&1 == 0 {
		gp = dr
		gq = ad
		gr = ae
		gs = d
		gt = bO
		goto M
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Ak = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	la = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = la
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = lb
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Ak
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = lb
	gl = dr
	gm = la
	gn = gk
	ds = c + 68
	dt = dr + 16
	goto ek
el:
	m.StepsLeft = b - 1
	Fn7452(m, ds, dt, 0)
	a = m.M
	b = m.StepsLeft
	Am = m.G1
	if Am == 1 {
		h = gl
		i = gm
		j = gn
		k = ds
		l = aI
		n = dt
		o = aJ
		p = 21
		goto a
	}
	goto em
en:
	m.G0 = c + 112
	goto P
eo:
	lc = a2 + 84
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc))))
	if ld&1 != 0 {
		goto iM
	}
iN:
	goto ep
iM:
	Ap = ld & 254
	*(*uint8)(unsafe.Add(a, uint32(lc))) = uint8(Ap)
	goto iN
eq:
	Ar = m.G1
	if Ar == 2 {
		goto iO
	}
	gu = a2
iP:
	Ay = m.G1
	if Ay == 2 {
		goto iQ
	}
	le = 0
iR:
	AF = m.G1
	if AF == 0 {
		goto iS
	}
	gv = gu
iT:
	AH = m.G1
	lg = 0
	if base.B2i32(AH == lg)|base.B2i32(le == lg) != 0 {
		goto iU
	}
iV:
	AJ = m.G1
	if AJ == 0 {
		goto iW
	}
iX:
	AU = m.G1
	if AU == 1 {
		h = bP
		i = du
		j = dv
		k = a2
		l = dw
		n = dx
		o = dy
		p = 22
		goto a
	}
	goto er
iO:
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au - 4
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	gu = Ax
	goto iP
iY:
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = 0
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	lh = 4
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO + lh
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = gv
	AR = m.G2
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AT + lh
	goto iX
iQ:
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB - 4
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	le = AE
	goto iR
iS:
	lf = *(*int32)(unsafe.Add(a, uint32(gu+12)))
	*(*int32)(unsafe.Add(a, uint32(lf+16))) = bP
	AG = *(*int32)(unsafe.Add(a, uint32(lf+8)))
	gv = AG
	goto iT
iU:
	m.StepsLeft = b - 1
	Fn8012(m, gv)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		goto iY
	}
	goto iV
iW:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	AX = *(*int32)(unsafe.Add(a, _consts[29]))
	AY = *(*int32)(unsafe.Add(a, uint32(AX+204)))
	*(*int32)(unsafe.Add(a, uint32(a3+76))) = AY
	li = a3 + 84
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	if lj&1 != 0 {
		goto iZ
	}
i0:
	goto eu
iZ:
	AZ = lj & 254
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(AZ)
	goto i0
ev:
	A1 = m.G1
	if A1 == 2 {
		goto i1
	}
	gC = a3
i2:
	A8 = m.G1
	if A8 == 2 {
		goto i3
	}
	lk = 0
i4:
	Bf = m.G1
	if Bf == 0 {
		goto i5
	}
	gD = gC
i6:
	Bh = m.G1
	lm = 0
	if base.B2i32(Bh == lm)|base.B2i32(lk == lm) != 0 {
		goto i7
	}
i8:
	Bj = m.G1
	if Bj == 0 {
		goto i9
	}
ja:
	Bu = m.G1
	if Bu == 1 {
		h = gw
		i = gx
		j = gy
		k = a3
		l = gz
		n = gA
		o = gB
		p = 23
		goto a
	}
	goto ew
i1:
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 - 4
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	gC = A7
	goto i2
jb:
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = 0
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	ln = 4
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + ln
	Bp = m.G2
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = gD
	Br = m.G2
	Bs = m.G2
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bt + ln
	goto ja
i3:
	A9 = m.G2
	Ba = m.G2
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = Bb - 4
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	lk = Be
	goto i4
i5:
	ll = *(*int32)(unsafe.Add(a, uint32(gC+12)))
	*(*int32)(unsafe.Add(a, uint32(ll+16))) = 8
	Bg = *(*int32)(unsafe.Add(a, uint32(ll+8)))
	gD = Bg
	goto i6
i7:
	m.StepsLeft = b - 1
	Fn8012(m, gD)
	a = m.M
	b = m.StepsLeft
	Bi = m.G1
	if Bi == 1 {
		goto jb
	}
	goto i8
i9:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	BH = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+84))) = uint8(BH)
	goto aF
aG:
	BJ = m.G1
	if BJ == 2 {
		goto jc
	}
	gE = aN
jd:
	BQ = m.G1
	if BQ == 2 {
		goto je
	}
	lp = 0
jf:
	BX = m.G1
	if BX == 0 {
		goto jg
	}
	gF = gE
jh:
	BZ = m.G1
	lr = 0
	if base.B2i32(BZ == lr)|base.B2i32(lp == lr) != 0 {
		goto ji
	}
jj:
	B1 = m.G1
	if B1 == 0 {
		goto jk
	}
jl:
	Cc = m.G1
	if Cc == 1 {
		gG = aN
		gH = bb
		gI = ch
		gJ = ci
		gK = bc
		gL = 2
		goto k
	}
	goto aH
jc:
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM - 4
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	gE = BP
	goto jd
jm:
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = 0
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	ls = 4
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + ls
	B7 = m.G2
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = gF
	B9 = m.G2
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Cb + ls
	goto jl
je:
	BR = m.G2
	BS = m.G2
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	*(*int32)(unsafe.Add(a, uint32(BR))) = BT - 4
	BU = m.G2
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	lp = BW
	goto jf
jg:
	lq = *(*int32)(unsafe.Add(a, uint32(gE+12)))
	*(*int32)(unsafe.Add(a, uint32(lq+16))) = bb
	BY = *(*int32)(unsafe.Add(a, uint32(lq+8)))
	gF = BY
	goto jh
ji:
	m.StepsLeft = b - 1
	Fn8012(m, gF)
	a = m.M
	b = m.StepsLeft
	B0 = m.G1
	if B0 == 1 {
		goto jm
	}
	goto jj
jk:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, mW, mX, mY, mZ, m0, I, m1, m2, m3, m4, m5, m6, m7, m8, m9 int32
	var na, nb, nc, r, a6, N, ha, ed, hb, Z, aa, ab, ac, ad, ae, nd int32
	var ne, nf, ng, nh, ni, nj, c, nk, nl, ee, nm, bU, q, nn, hc, hd int32
	var he, aH, af, no, hf, np, hg, bV, nq, nr, ns, nt, nu, ef, nv, nw int32
	var nx, bW, eg, hh, ny, nz, nA, nB, nC, nD, nE, hi, nF, nG, eh, nH int32
	var hj, hk, nI, nJ, hl, nK, nL, nM, nN, nO, nP, nQ, ei, nR, nS, nT int32
	var hm, nU, bX, nV, hn, nW, bY, nX, ej, nY, nZ, n0, n1, n2, ho, n3 int32
	var n4, bZ, hp, n5, n6, n7, n8, n9, oa, ob, hq, oc, hr, aw, hs, od int32
	var oe, of, ht, og, oh, ek, oi, hu, oj, ok, ol, om, on, oo, op, hv int32
	var oq, or, os, hw, hx, ot, a7, ou, ov, ow, b0, ox, oy, b1, an, oz int32
	var b2, oA, oB, oC, oD, oE, el, oF, oG, oH, O, hy, hz, oI, oJ, oK int32
	var oL, oM, oN, oO, hA, oP, hB, b3, em, hC, oQ, hD, hE, en, b4, oR int32
	var hF, eo, oS, hG, oT, oU, ep, oV, oW, oX, oY, hH, hI, aI, eq, oZ int32
	var hJ, o0, er, hK, o1, o2, o3, o4, o5, o6, o7, o8, o9, es, pa, pb int32
	var pc, a8, pd, b5, pe, b6, b7, hL, b8, et, eu, pf, pg, a9, ba, bb int32
	var bc, ph, pi, pj, hM, F, A, y, B, hN, ao, J, b9, hO, ca, pk int32
	var hP, cb, bd, pl, cc, pm, pn, cd, po, pp, pq, pr, hQ, P, ps, hR int32
	var pt, pu, ce, ax, aJ, pv, hS, pw, ev, px, py, pz, pA, pB, cf, pC int32
	var pD, pE, pF, cg, ew, hT, hU, pG, pH, pI, pJ, pK, pL, pM, hV, pN int32
	var pO, pP, ex, ey, pQ, hW, pR, pS, hX, pT, pU, pV, pW, pX, pY, pZ int32
	var ch, p0, p1, p2, hY, p3, ci, p4, cj, p5, p6, p7, hZ, ck, h0, p8 int32
	var p9, cl, qa, qb, qc, qd, qe, qf, h1, qg, qh, be, bf, qi, qj, qk int32
	var ql, qm, qn, qo, ez, qp, h2, qq, h3, h4, qr, qs, eA, qt, cm, qu int32
	var qv, eB, qw, qx, h5, qy, h6, qz, h7, h8, h9, qA, qB, qC, qD, qE int32
	var qF, ia, qG, qH, qI, eC, qJ, ib, qK, qL, aK, eD, aL, qM, qN, ic int32
	var qO, qP, eE, eF, id, ie, ig, ih, ii, cn, C, co, G, qQ, qR, qS int32
	var ag, qT, H, qU, ij, cp, bg, qV, cq, qW, qX, cr, qY, qZ, q0, ik int32
	var q1, il, im, in, cs, q2, ct, q3, eG, q4, q5, q6, q7, q8, bh, q9 int32
	var ra, rb, rc, rd, io, ap, ip, ah, ay, re, rf, rg, rh, ri, rj, rk int32
	var cu, rl, eH, rm, rn, ro, rp, rq, iq, cv, cw, ir, is, rr, it, eI int32
	var rs, rt, ru, rv, rw, cx, rx, ry, rz, rA, cy, eJ, iu, iv, rB, rC int32
	var rD, rE, rF, rG, rH, iw, rI, rJ, rK, eK, eL, rL, ix, rM, rN, iy int32
	var rO, rP, rQ, rR, rS, rT, rU, cz, rV, rW, rX, iz, rY, cA, rZ, cB int32
	var r0, r1, iA, r2, iB, iC, eM, r3, r4, eN, r5, r6, r7, r8, r9, sa int32
	var iD, sb, sc, bi, bj, sd, se, sf, sg, sh, si, sj, eO, sk, iE, sl int32
	var iF, iG, sm, sn, iH, so, eP, sp, sq, eQ, sr, ss, iI, st, su, iJ int32
	var iK, iL, sv, sw, sx, sy, sz, sA, iM, sB, sC, sD, sE, sF, eR, sG int32
	var eS, iN, iO, eT, sH, sI, iP, eU, eV, eW, sJ, sK, sL, sM, sN, sO int32
	var bk, sP, sQ, sR, sS, eX, eY, sT, sU, sV, sW, sX, sY, sZ, s0, eZ int32
	var s1, s2, s3, s4, s5, s6, s7, s8, iQ, s9, ta, tb, tc, td, te, tf int32
	var iR, tg, th, ti, tj, tk, tl, tm, aM, e0, tn, iS, iT, to, iU, iV int32
	var cC, cD, cE, tp, iW, tq, aN, tr, ts, tt, tu, tv, aO, tw, tx, ty int32
	var tz, tA, tB, X, iX, e1, iY, iZ, i0, tC, tD, tE, tF, tG, tH, tI int32
	var i1, tJ, tK, tL, tM, i2, i3, tN, e2, i4, e3, tO, i5, i6, cF, bl int32
	var e4, i7, tP, tQ, tR, e5, tS, i8, tT, tU, tV, tW, e6, i9, tX, tY int32
	var tZ, t0, t1, t2, t3, t4, t5, t6, aP, t7, t8, t9, ua, ub, uc, ja int32
	var e7, jb, jc, ud, jd, je, cG, bm, az, ue, uf, cH, ug, uh, jf, ui int32
	var uj, ai, bn, uk, jg, ul, cI, um, un, uo, up, uq, e8, ur, us, ut int32
	var Q, jh, ji, uu, uv, uw, ux, uy, uz, uA, jj, uB, jk, cJ, e9, jl int32
	var uC, jm, jn, fa, cK, uD, jo, fb, uE, jp, uF, uG, fc, uH, uI, uJ int32
	var uK, jq, jr, aQ, fd, uL, js, uM, fe, jt, uN, uO, uP, uQ, uR, uS int32
	var uT, uU, uV, ff, uW, uX, uY, bo, uZ, cL, u0, cM, ju, fg, cN, u1 int32
	var u2, u3, jv, u4, u5, jw, aA, bp, fh, u6, jx, u7, cO, bq, u8, jy int32
	var u9, fi, va, vb, vc, vd, ve, jz, vf, vg, jA, jB, vh, vi, vj, vk int32
	var vl, vm, vn, jC, vo, vp, cP, vq, fj, jD, vr, vs, fk, fl, cQ, vt int32
	var jE, vu, vv, fm, vw, jF, vx, vy, jG, cR, vz, vA, vB, vC, vD, vE int32
	var vF, jH, vG, vH, vI, fn, vJ, jI, cS, vK, vL, vM, vN, vO, vP, jJ int32
	var vQ, vR, br, bs, vS, vT, vU, vV, vW, vX, vY, fo, vZ, jK, v0, jL int32
	var jM, v1, v2, fp, v3, cT, v4, v5, fq, v6, v7, jN, v8, jO, v9, jP int32
	var jQ, jR, wa, wb, wc, wd, we, wf, jS, wg, wh, wi, fr, wj, jT, wk int32
	var s, bt, v, jU, aj, fs, ak, aq, ar, jV, as, wl, jW, wm, ft, bu int32
	var wn, jX, wo, fu, wp, wq, wr, ws, wt, jY, wu, wv, jZ, j0, ww, wx int32
	var wy, wz, wA, wB, wC, j1, wD, wE, cU, wF, fv, j2, wG, wH, fw, fx int32
	var cV, wI, j3, wJ, wK, fy, wL, j4, wM, wN, j5, cW, wO, wP, wQ, wR int32
	var wS, wT, wU, j6, wV, wW, wX, fz, wY, j7, u, wZ, j8, j9, bv, aR int32
	var R, w0, ka, w1, cX, w2, w3, w4, w5, w6, cY, w7, w8, w9, xa, cZ int32
	var fA, kb, kc, xb, xc, xd, xe, xf, xg, xh, kd, xi, xj, xk, fB, fC int32
	var xl, ke, xm, xn, kf, xo, xp, xq, xr, xs, xt, xu, c0, xv, xw, xx int32
	var kg, xy, c1, xz, kh, xA, c2, xB, fD, xC, xD, xE, xF, xG, ki, xH int32
	var xI, c3, kj, xJ, xK, xL, xM, xN, xO, xP, kk, xQ, kl, aB, km, xR int32
	var xS, xT, kn, xU, xV, fE, xW, ko, xX, xY, xZ, x0, x1, x2, x3, kp int32
	var x4, x5, x6, kq, x7, bw, x8, x9, ya, c4, yb, yc, c5, at, yd, c6 int32
	var ye, yf, yg, yh, yi, fF, yj, yk, yl, S, kr, ks, ym, yn, yo, yp int32
	var yq, yr, ys, kt, yt, ku, c7, fG, kv, yu, kw, kx, fH, c8, yv, ky int32
	var fI, yw, kz, yx, yy, fJ, yz, yA, yB, yC, kA, kB, aS, fK, yD, kC int32
	var yE, fL, kD, yF, yG, yH, yI, yJ, yK, yL, yM, yN, fM, yO, yP, yQ int32
	var bx, yR, c9, yS, da, db, kE, dc, fN, fO, yT, yU, dd, de, df, dg int32
	var yV, kF, kG, w, kH, x, D, kI, aT, t, aC, z, yW, yX, kJ, yY int32
	var kK, by, yZ, kL, y0, dh, y1, y2, y3, y4, y5, di, y6, y7, y8, y9 int32
	var dj, fP, kM, kN, za, zb, zc, zd, ze, zf, zg, kO, zh, zi, zj, fQ int32
	var fR, zk, kP, zl, zm, kQ, zn, zo, zp, zq, zr, zs, zt, dk, zu, zv int32
	var zw, kR, zx, dl, zy, kS, zz, bz, zA, fS, zB, zC, zD, zE, zF, kT int32
	var zG, zH, dm, kU, zI, zJ, zK, zL, zM, zN, zO, kV, zP, kW, aD, kX int32
	var zQ, zR, zS, kY, zT, zU, fT, zV, kZ, zW, zX, zY, zZ, z0, z1, z2 int32
	var k0, z3, z4, z5, k1, z6, bA, z7, z8, z9, k2, dn, k3, au, do, fU int32
	var Aa, dp, Ab, Ac, Ad, Ae, Af, fV, Ag, Ah, Ai, T, k4, k5, Aj, Ak int32
	var Al, Am, An, Ao, Ap, k6, Aq, k7, dq, fW, k8, Ar, k9, la, fX, dr int32
	var As, lb, fY, At, lc, Au, Av, fZ, Aw, Ax, Ay, Az, ld, le, aU, f0 int32
	var AA, lf, AB, f1, lg, AC, AD, AE, AF, AG, AH, AI, AJ, AK, f2, AL int32
	var AM, AN, bB, AO, ds, AP, dt, lh, li, du, f3, AQ, AR, AS, AT, lj int32
	var aE, dv, bC, AU, AV, dw, AW, lk, AX, dx, AY, AZ, A0, A1, A2, dy int32
	var A3, A4, A5, A6, aF, ll, lm, ln, A7, A8, A9, Ba, Bb, Bc, Bd, dz int32
	var Be, f4, dA, bD, f5, Bf, lo, lp, f6, dB, Bg, lq, f7, Bh, lr, Bi int32
	var Bj, f8, Bk, Bl, ls, Bm, lt, lu, lv, dC, Bn, Bo, bE, Bp, Bq, lw int32
	var Br, f9, Bs, ga, Bt, Bu, gb, gc, gd, ge, Bv, Bw, Bx, By, Bz, BA int32
	var dD, BB, BC, BD, BE, BF, BG, lx, aV, BH, ly, BI, BJ, lz, lA, bF int32
	var Y, BK, gf, BL, BM, BN, BO, BP, dE, BQ, BR, BS, BT, E, gg, gh int32
	var lB, BU, BV, BW, BX, BY, BZ, B0, bG, B1, bH, B2, B3, dF, dG, lC int32
	var lD, B4, lE, B5, B6, B7, lF, aW, B8, B9, Ca, lG, Cb, gi, Cc, aX int32
	var bI, Cd, Ce, Cf, lH, lI, Cg, Ch, gj, Ci, Cj, Ck, dH, dI, dJ, Cl int32
	var Cm, Cn, Co, Cp, Cq, dK, Cr, Cs, Ct, lJ, Cu, lK, Cv, dL, aY, bJ int32
	var Cw, Cx, bK, Cy, Cz, CA, gk, CB, CC, K, bL, CD, CE, CF, CG, dM int32
	var CH, lL, lM, CI, CJ, gl, dN, dO, CK, CL, CM, gm, CN, lN, lO, dP int32
	var aZ, CO, CP, CQ, av, CR, dQ, CS, CT, CU, CV, CW, gn, CX, CY, CZ int32
	var U, lP, lQ, C0, C1, C2, C3, C4, C5, C6, lR, C7, lS, dR, gp, lT int32
	var C8, lU, lV, gq, dS, C9, lW, gr, Da, lX, Db, Dc, gs, Dd, De, Df int32
	var Dg, lY, lZ, a0, gt, Dh, l3, Di, gu, l4, Dj, Dk, Dl, Dm, Dn, Do int32
	var Dp, Dq, Dr, gv, Ds, Dt, Du, bM, Dv, a1, Dw, Dx, dT, Dy, l5, dU int32
	var gw, Dz, l6, dV, gx, DA, DB, gy, gz, DC, dW, dX, dY, dZ, d0, DD int32
	var gA, DE, DF, DG, DH, DI, l7, DJ, DK, l8, l9, DL, DM, DN, DO, DP int32
	var DQ, DR, ma, DS, DT, gB, mb, gC, gD, DU, mc, DV, DW, DX, DY, DZ int32
	var D0, D1, D2, md, D3, D4, D5, D6, D7, D8, d1, D9, Ea, Eb, gE, me int32
	var gF, gG, gH, gI, Ec, Ed, Ee, d2, d3, Ef, Eg, Eh, Ei, Ej, Ek, gJ int32
	var El, Em, En, d4, gK, gL, Eo, Ep, Eq, Er, Es, Et, Eu, gM, Ev, mf int32
	var Ew, Ex, gN, Ey, mg, Ez, EA, mh, mi, EB, EC, ED, EE, EF, EG, gO int32
	var EH, EI, EJ, EK, EL, aG, gP, bN, a2, a3, a4, EM, EN, al, bO, EO int32
	var mj, EP, d5, EQ, ER, ES, ET, EU, gQ, EV, EW, EX, V, mk, ml, EY int32
	var EZ, E0, E1, E2, E3, E4, mm, E5, mn, d6, gR, mo, E6, mp, mq, gS int32
	var d7, E7, mr, gT, E8, ms, E9, Fa, gU, Fb, Fc, Fd, Fe, mt, mu, a5 int32
	var gV, Ff, mv, Fg, gW, mw, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, gX int32
	var Fq, Fr, Fs, bP, Ft, bQ, Fu, gY, d8, Fv, Fw, Fx, mx, Fy, Fz, my int32
	var am, d9, gZ, FA, FB, bR, FC, mz, FD, g0, FE, FF, FG, FH, FI, mA int32
	var FJ, FK, mB, mC, FL, FM, FN, FO, FP, FQ, FR, mD, FS, FT, ea, FU int32
	var g1, mE, FV, FW, g2, g3, eb, FX, mF, FY, FZ, g4, F0, mG, F1, F2 int32
	var mH, ec, F3, F4, F5, F6, F7, F8, F9, mI, Ga, Gb, Gc, g5, Gd, mJ int32
	var g6, Ge, Gf, Gg, Gh, Gi, Gj, mK, Gk, Gl, bS, bT, Gm, Gn, Go, Gp int32
	var Gq, Gr, Gs, g7, Gt, mL, Gu, mM, mN, Gv, Gw, mO, Gx, g8, Gy, Gz int32
	var g9, GA, GB, mP, GC, GD, mQ, mR, mS, GE, GF, GG, GH, GI, GJ, mT int32
	var GK, GL, GM, GN, GO, GP, GQ, GR, mU, mV, GS, d, e, f, g, h int32
	var i, j, k, l, n, o, p, GT, GU, GV, GW, GX, GY, L, GZ, G3 int32
	var G4 int32
	_, _ = ss, GB
	W = 0
	mW = m.G1
	if mW == 2 {
		goto ah
	}
	r = l0
	a6 = l1
	N = l2
	ha = W
	ed = W
	hb = W
	Z = W
	aa = W
	ab = W
	ac = W
	ad = W
	ae = W
ai:
	nd = m.G1
	if nd == 2 {
		goto aj
	}
	c = W
ak:
	nk = m.G1
	if nk == 0 {
		goto al
	}
	bU = ha
	q = hb
am:
	nn = m.G1
	if nn == 0 {
		goto an
	}
	aH = bU
	af = ed
ao:
	no = m.G1
	if af != 0 {
		goto ap
	}
	hf = 1
aq:
	if hf != 0 {
		goto ar
	}
	hn = a6
as:
	nW = m.G1
	if nW != 0 {
		goto at
	}
	bY = q + 4
au:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(c == 1) != 0 {
		goto av
	}
	a7 = bY
aw:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(c == 2) != 0 {
		goto ax
	}
ay:
	ow = m.G1
	if ow == 0 {
		goto az
	}
	b1 = a7
	an = aH
aA:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(c == 3) != 0 {
		goto aB
	}
	b5 = Z
aC:
	pe = m.G1
	if pe == 0 {
		goto aD
	}
	b8 = b1
	et = b5
	eu = aa
aE:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(c == 4) != 0 {
		goto aF
	}
aG:
	a9 = b8
	ba = an
	bb = et
	bc = eu
o:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(c == 5) != 0 {
		goto aH
	}
aI:
	pj = m.G1
	if pj == 0 {
		goto aJ
	}
	hM = ba
	F = bb
	A = ab
	y = ad
	B = ae
aK:
	hN = a9
	ao = N
	J = hM
	b9 = af
	hO = bc
	ca = ac
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = m.G1
	if pk == 0 {
		goto aM
	}
	cb = hN
	bd = hO
aN:
	pl = m.G1
	if pl == 0 {
		goto aO
	}
	cc = b9
aP:
	pm = m.G1
	if pm == 0 {
		goto aQ
	}
	cd = cb
aR:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(c == 6) != 0 {
		goto aS
	}
aT:
	pq = m.G1
	if pq == 0 {
		goto aU
	}
	hQ = cd
aV:
	P = hQ
aW:
	ps = m.G1
	if ps == 0 {
		goto aX
	}
	ce = cc
	ax = bd
	aJ = ca
aY:
	pv = m.G1
	if aJ != 0 {
		goto aZ
	}
	hS = 1
a0:
	if hS != 0 {
		goto a1
	}
	cj = ce
a2:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(c == 8) != 0 {
		goto a3
	}
	hZ = ax
a4:
	ck = cj
	h0 = hZ
a5:
	p8 = m.G1
	if p8 == 0 {
		goto a6
	}
	cl = h0
a7:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(c == 9) != 0 {
		goto a8
	}
	ib = ck
a9:
	qK = m.G1
	if qK == 0 {
		goto ba
	}
	ie = P
	ig = ib
	ih = cl
	ii = aJ
bb:
	cn = ie
	C = ig
	co = ih
	G = ii
F:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(c == 10) != 0 {
		goto bc
	}
	ag = cn
bd:
	qT = m.G1
	if qT != 0 {
		goto be
	}
	H = base.B2i32(ag&-5 == 2)
bf:
	qU = m.G1
	if qU == 0 {
		goto bg
	}
	cp = ao
	bg = J
bh:
	qV = m.G1
	if qV == 0 {
		goto bi
	}
	cq = cp
bj:
	qW = m.G1
	if qW == 0 {
		goto bk
	}
	cr = cq
bl:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(c == 11) != 0 {
		goto bm
	}
bn:
	q0 = m.G1
	if q0 == 0 {
		goto bo
	}
	il = cr
	im = bg
bp:
	in = il
	cs = im
bq:
	q2 = m.G1
	if q2 != 0 {
		goto br
	}
	ct = q + 4
bs:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(c == 12) != 0 {
		goto bt
	}
bu:
	eX = ct
	eY = cs
bv:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(c == 13) != 0 {
		goto bw
	}
bx:
	tm = m.G1
	if tm == 0 {
		goto by
	}
	aM = eX
	e0 = eY
bz:
	tn = m.G1
	if tn == 0 {
		goto bA
	}
	iT = ag
bB:
	to = m.G1
	if to == 0 {
		goto bC
	}
	cC = iT
	cD = e0
	cE = F
bD:
	tp = m.G1
	if cE != 0 {
		goto bE
	}
	iW = 1
bF:
	if iW != 0 {
		goto bG
	}
bH:
	uc = m.G1
	if uc == 0 {
		goto bI
	}
	cG = cC
	bm = cD
	az = cE
bJ:
	ue = m.G1
	if ue == 0 {
		goto bK
	}
	cH = cG
bL:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(c == 15) != 0 {
		goto bM
	}
bN:
	jf = cH
bO:
	ui = m.G1
	if ui == 0 {
		goto bP
	}
	ai = jf
	bn = aM
bQ:
	uk = m.G1
	if bn != 0 {
		goto bR
	}
	jg = 1
bS:
	if jg == 0 {
		aA = ai
		bp = bn
		fh = bm
		goto G
	}
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(c == 16) != 0 {
		goto bT
	}
	cL = bn
bU:
	u0 = m.G1
	if u0 == 0 {
		goto bV
	}
	fg = cL
	cN = bm
bW:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(c == 17) != 0 {
		goto bX
	}
	jv = ai
bY:
	u4 = m.G1
	if u4 == 0 {
		goto bZ
	}
	jw = jv
b0:
	aA = jw
	bp = fg
	fh = cN
G:
	u6 = m.G1
	if u6 == 0 {
		goto b1
	}
	cO = r
	bq = fh
b2:
	u8 = m.G1
	if bq != 0 {
		goto b3
	}
	jy = 1
b4:
	if jy != 0 {
		goto b5
	}
	cS = bq
b6:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(c == 19) != 0 {
		goto b7
	}
	jT = cO
b8:
	wk = m.G1
	if wk == 0 {
		mV = aA
		goto b9
	}
	s = jT
	bt = aA
	v = bp
	jU = cS
	aj = C
	fs = az
	ak = H
	aq = A
	ar = G
	jV = y
	as = B
ca:
	wl = m.G1
	if wl == 0 {
		goto cb
	}
	ft = jU
	bu = jV
cc:
	wn = m.G1
	if bu != 0 {
		goto cd
	}
	jX = 1
ce:
	if jX != 0 {
		goto cf
	}
	u = bu
cg:
	wZ = m.G1
	if wZ == 0 {
		goto ch
	}
	bv = bt
	aR = ft
	R = fs
ci:
	w0 = m.G1
	if bv != 0 {
		goto cj
	}
	ka = 1
ck:
	if ka != 0 {
		goto cl
	}
	kh = bv
cm:
	xA = m.G1
	if xA != 0 {
		goto cn
	}
	c2 = q + 4
co:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(c == 22) != 0 {
		goto cp
	}
	bw = c2
cq:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(c == 23) != 0 {
		goto cr
	}
cs:
	ya = m.G1
	if ya == 0 {
		goto ct
	}
	c5 = bw
	at = aR
cu:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(c == 24) != 0 {
		goto cv
	}
	c9 = aj
cw:
	yS = m.G1
	if yS == 0 {
		goto cx
	}
	dc = c5
	fN = c9
	fO = ak
cy:
	yT = m.G1
	if base.B2i32(yT == 0)|base.B2i32(c == 25) != 0 {
		goto cz
	}
cA:
	dd = dc
	de = at
	df = fN
	dg = fO
p:
	yV = m.G1
	if yV == 0 {
		goto cB
	}
	kG = dd
	w = dg
	kH = ar
	x = as
cC:
	D = kG
	kI = de
	aT = df
	t = R
	aC = aq
	z = kH
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yW = m.G1
	if yW == 0 {
		goto cE
	}
	by = kI
cF:
	yZ = m.G1
	if by != 0 {
		goto cG
	}
	kL = 1
cH:
	if kL != 0 {
		goto cI
	}
	kS = by
cJ:
	zz = m.G1
	if zz != 0 {
		goto cK
	}
	bz = q + 28
cL:
	zA = m.G1
	if base.B2i32(zA == 0)|base.B2i32(c == 27) != 0 {
		goto cM
	}
	bA = aT
cN:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(c == 28) != 0 {
		goto cO
	}
cP:
	z9 = m.G1
	if z9 == 0 {
		goto cQ
	}
	au = bz
	do = bA
	fU = aC
cR:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(c == 29) != 0 {
		goto cS
	}
	ds = fU
cT:
	AP = m.G1
	if AP == 0 {
		goto cU
	}
	du = do
	f3 = ds
cV:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(c == 30) != 0 {
		goto cW
	}
cX:
	AS = m.G1
	if AS == 0 {
		goto cY
	}
	lj = au
cZ:
	aE = lj
	dv = du
	bC = f3
q:
	AU = m.G1
	if AU == 0 {
		goto c0
	}
	dw = dv
c1:
	AW = m.G1
	if dw != 0 {
		goto c2
	}
	lk = 1
c3:
	if lk != 0 {
		goto c4
	}
	aV = aE
c5:
	BH = m.G1
	if BH == 0 {
		goto c6
	}
	bF = dw
	Y = bC
c7:
	BK = m.G1
	if base.B2i32(BK == 0)|base.B2i32(c == 32) != 0 {
		goto c8
	}
	lK = aV
c9:
	Cv = m.G1
	if Cv == 0 {
		goto da
	}
	aY = lK
	bJ = bF
db:
	Cw = m.G1
	if Cw == 0 {
		goto dc
	}
	bK = D
dd:
	Cy = m.G1
	if base.B2i32(Cy == 0)|base.B2i32(c == 33) != 0 {
		goto de
	}
df:
	CA = m.G1
	if CA == 0 {
		aG = s
		gP = bK
		bN = aY
		a2 = bJ
		a3 = Y
		a4 = z
		goto H
	}
	gk = bK
dg:
	CB = m.G1
	if CB == 0 {
		goto dh
	}
	K = gk
	bL = bJ
di:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(c == 34) != 0 {
		goto dj
	}
dk:
	CF = m.G1
	if CF == 0 {
		goto dl
	}
	dM = aY
dm:
	CH = m.G1
	if CH == 0 {
		goto dn
	}
	dN = dM
	dO = bL
do:
	CK = m.G1
	if base.B2i32(CK == 0)|base.B2i32(c == 35) != 0 {
		goto dp
	}
	gm = dN
dq:
	CN = m.G1
	if CN != 0 {
		goto dr
	}
	lN = gm + z
ds:
	lO = gm
	dP = dO
	aZ = lN
dt:
	CO = m.G1
	if CO == 0 {
		goto du
	}
	av = lO
dv:
	CR = m.G1
	if base.B2i32(CR == 0)|base.B2i32(c == 36) != 0 {
		goto dw
	}
	a1 = dP
dx:
	Dw = m.G1
	if Dw == 0 {
		goto dy
	}
	dT = Y
dz:
	Dy = m.G1
	if Dy == 0 {
		goto dA
	}
	dV = a1
	gx = dT
dB:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(c == 37) != 0 {
		goto dC
	}
dD:
	gy = dV
	gz = gx
dE:
	DC = m.G1
	if DC == 0 {
		goto dF
	}
	dW = K
	dX = av
	dY = gy
	dZ = gz
	d0 = aZ
dG:
	DD = m.G1
	if base.B2i32(DD == 0)|base.B2i32(c == 38) != 0 {
		goto dH
	}
dI:
	D7 = m.G1
	if D7 == 0 {
		goto dJ
	}
	d1 = s
dK:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(c == 39) != 0 {
		goto dL
	}
dM:
	Eb = m.G1
	if Eb == 0 {
		goto dN
	}
	gE = d1
	me = dW
	gF = dX
	gG = dY
	gH = dZ
	gI = d0
dO:
	Ec = m.G1
	if Ec == 0 {
		goto dP
	}
	d2 = gE
	d3 = me
dQ:
	Ef = m.G1
	if base.B2i32(Ef == 0)|base.B2i32(c == 40) != 0 {
		goto dR
	}
dS:
	EL = m.G1
	if EL == 0 {
		goto dT
	}
	aG = d2
	gP = d3
	bN = gF
	a2 = gG
	a3 = gH
	a4 = gI
H:
	EM = m.G1
	if EM == 0 {
		goto dU
	}
	al = gP
	bO = v
dV:
	EO = m.G1
	if bO != 0 {
		goto dW
	}
	mj = 1
dX:
	if mj == 0 {
		am = al
		d9 = bO
		gZ = bN
		goto I
	}
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(c == 41) != 0 {
		goto dY
	}
	bQ = bO
dZ:
	Fu = m.G1
	if Fu == 0 {
		goto d0
	}
	d8 = bN
d1:
	Fv = m.G1
	if base.B2i32(Fv == 0)|base.B2i32(c == 42) != 0 {
		goto d2
	}
	mx = al
d3:
	Fy = m.G1
	if Fy == 0 {
		goto d4
	}
	my = mx
d5:
	am = my
	d9 = bQ
	gZ = d8
I:
	FA = m.G1
	if FA == 0 {
		goto d6
	}
	bR = gZ
d7:
	FC = m.G1
	if bR != 0 {
		goto d8
	}
	mz = 1
d9:
	if mz != 0 {
		goto ea
	}
	g6 = bR
eb:
	Ge = m.G1
	if base.B2i32(Ge == 0)|base.B2i32(c == 44) != 0 {
		goto ec
	}
ed:
	GO = m.G1
	if GO == 0 {
		goto ee
	}
	mU = am
ef:
	mV = mU
b9:
	GS = m.G1
	if GS == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 48
	m0 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(I)))
	m2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m6 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m7 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m8 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	m9 = *(*int32)(unsafe.Add(a, uint32(I)+36))
	na = *(*int32)(unsafe.Add(a, uint32(I)+40))
	nb = *(*int32)(unsafe.Add(a, uint32(I)+44))
	nc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = m1
	a6 = nc
	N = m2
	ha = m3
	ed = m4
	hb = m5
	Z = m6
	aa = m7
	ab = m8
	ac = m9
	ad = na
	ae = nb
	goto ai
a:
	GT = m.G2
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = p
	GV = m.G2
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(GV))) = GX + 4
	GY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = o
	GZ = m.G2
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G4 + 48
	m.StepsLeft = b
	return 0
aj:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	c = nj
	goto ak
al:
	nl = m.G0
	ee = nl - 32
	m.G0 = ee
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = N
	nm = *(*int32)(unsafe.Add(a, uint32(r+72)))
	bU = nm
	q = ee
	goto am
an:
	if bU == 0 {
		goto eh
	}
	he = bU
ei:
	aH = he
	af = base.B2i32(N != 2)
	goto ao
eh:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(r+13))))
	hd = base.B2i32(hc&16 == 0)
	if hc&16 == 0 {
		s = r
		bt = a6
		v = N
		jU = hd
		aj = ed
		fs = Z
		ak = aa
		aq = ab
		ar = ac
		jV = ad
		as = ae
		goto ca
	}
	he = hd
	goto ei
ap:
	hf = no
	goto aq
ar:
	np = m.G1
	hg = 0
	if base.B2i32(np == hg)|base.B2i32(c == hg) != 0 {
		goto ej
	}
	bX = a6
ek:
	nV = m.G1
	if nV == 0 {
		goto el
	}
	hn = bX
	goto as
ej:
	bV = 0
	nq = m.G1
	if nq == 2 {
		goto em
	}
	bW = bV
	eg = bV
	hh = bV
en:
	ny = m.G1
	if ny == 2 {
		goto eo
	}
	hi = bV
ep:
	nF = m.G1
	if nF == 0 {
		goto eq
	}
	eh = hh
er:
	nH = m.G1
	hj = 0
	if base.B2i32(nH == hj)|base.B2i32(hi == hj) != 0 {
		goto es
	}
	hl = bW
et:
	nK = m.G1
	if nK == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nU = m.G1
	if nU == 1 {
		d = r
		e = a6
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 0
		goto a
	}
	bX = hm
	goto ek
em:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 12
	nu = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = *(*int32)(unsafe.Add(a, uint32(ef)))
	nw = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	bW = nv
	eg = nw
	hh = nx
	goto en
ev:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = hk
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bW
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = eh
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 12
	hm = 0
	goto J
eo:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	hi = nE
	goto ep
eq:
	nG = *(*int32)(unsafe.Add(a, _consts[36]))
	eh = nG
	goto er
es:
	hk = 0
	m.StepsLeft = b - 1
	nI = Fn5906(m, eh, bW, eg, hk)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto ev
	}
	hl = nI
	goto et
eu:
	hm = hl
	goto J
el:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bX
	a9 = bX
	ba = aH
	bb = Z
	bc = aa
	goto o
at:
	bY = hn
	goto au
av:
	ej = 0
	nY = m.G1
	if nY == 2 {
		goto ew
	}
	bZ = bY
	hp = ej
ex:
	n5 = m.G1
	if n5 == 2 {
		goto ey
	}
	hq = ej
ez:
	oc = m.G1
	if oc == 0 {
		goto eA
	}
	aw = hp
	hs = ej
eB:
	od = m.G1
	if od == 0 {
		goto eC
	}
eD:
	of = m.G1
	ht = 0
	if base.B2i32(of == ht)|base.B2i32(hq == ht) != 0 {
		goto eE
	}
	ek = aw
eF:
	oi = m.G1
	if oi == 0 {
		goto eG
	}
eH:
	hu = ek
eI:
	oj = m.G1
	if oj == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	hx = 1
	ot = m.G1
	if ot == hx {
		d = r
		e = bY
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = hx
		goto a
	}
	a7 = hw
	goto aw
ew:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 8
	n2 = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)))
	n4 = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	bZ = n3
	hp = n4
	goto ex
eK:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = 0
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bZ
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = aw
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 8
	hw = 0
	goto K
ey:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	hq = ob
	goto ez
eA:
	hr = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aw = hr
	hs = base.B2i32(hr == 0)
	goto eB
eC:
	if hs != 0 {
		goto L
	}
	if aw&3 != 0 {
		goto L
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aw)))
	if oe&31 == 5 {
		hu = aw
		goto eI
	}
L:
	goto eD
eE:
	m.StepsLeft = b - 1
	og = Fn4447(m, aw, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		goto eK
	}
	ek = og
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ek
	goto eH
eJ:
	hw = hu
	goto K
ax:
	m.StepsLeft = b - 1
	Fn5918(m, a7)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		d = r
		e = a7
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 2
		goto a
	}
	goto ay
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ox = base.B2i32(0 <= b0)
	if 0 <= b0 {
		a9 = b0
		ba = ox
		bb = Z
		bc = aa
		goto o
	}
	oy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = b0
	an = oy
	goto aA
aB:
	b2 = 0
	oA = m.G1
	if oA == 2 {
		goto eL
	}
	O = an
	hy = b2
	hz = b2
eM:
	oI = m.G1
	if oI == 2 {
		goto eN
	}
	hA = b2
eO:
	oP = m.G1
	if oP == 0 {
		goto eP
	}
	b3 = hy
	em = hz
	hC = b2
eQ:
	oQ = m.G1
	if oQ == 0 {
		goto eR
	}
	en = b3
	b4 = em
eS:
	oR = m.G1
	if b4 != 0 {
		goto eT
	}
	hF = 1
eU:
	eo = 0
	oS = m.G1
	if base.B2i32(oS == eo)|base.B2i32(hA == eo) != 0 {
		goto eV
	}
	hG = eo
eW:
	if hG != 0 {
		goto eX
	}
	ep = en
eY:
	oV = m.G1
	if oV == 0 {
		goto eZ
	}
	hH = ep
	hI = b4
e0:
	aI = hH
	eq = hI
e1:
	oZ = m.G1
	if oZ == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	pd = m.G1
	if pd == 1 {
		d = r
		e = b1
		f = N
		g = an
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 3
		goto a
	}
	b5 = a8
	goto aC
eL:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 12
	oE = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(oE)))
	oF = *(*int32)(unsafe.Add(a, uint32(el)))
	oG = *(*int32)(unsafe.Add(a, uint32(el)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(el)+8))
	O = oF
	hy = oG
	hz = oH
	goto eM
e3:
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = 0
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 4
	o9 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(es))) = O
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = b4
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 12
	a8 = 0
	goto b
eN:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	hA = oO
	goto eO
eP:
	hB = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = hB
	em = -17
	hC = base.B2i32(uint32(hB&532676608) < 12582912)
	goto eQ
eR:
	if hC != 0 {
		aI = b3
		eq = em
		goto e1
	}
	hD = 127
	hE = int32(uint32(b3)>>22) & hD
	en = hE
	b4 = base.B2i32(hE != hD)
	goto eS
eT:
	hF = oR
	goto eU
eV:
	hG = hF
	goto eW
eX:
	m.StepsLeft = b - 1
	oT = Fn1919(m, O)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto e3
	}
	ep = oT
	goto eY
eZ:
	m.StepsLeft = b - 1
	oW = Fn1926(m, ep)
	a = m.M
	b = m.StepsLeft
	oX = *(*int32)(unsafe.Add(a, uint32(oW+12)))
	oY = *(*int32)(unsafe.Add(a, uint32(O)))
	hH = oY
	hI = -16 - oX
	goto e0
e2:
	if aI&8192 == 0 {
		goto e4
	}
	if aI&1073745920 != 0 {
		goto e5
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(O+20)))
	a8 = o3
	goto b
e4:
	if O == 0 {
		goto h
	}
	if O&3 != 0 {
		goto h
	}
	if aI&31 != 26 {
		goto h
	}
	if aI&118810 == 53274 {
		goto h
	}
	if aI&131072 != 0 {
		goto e6
	}
	hJ = 1610612736
e7:
	er = hJ
e8:
	hK = 66584576
	if er&hK != hK {
		goto e9
	}
	m.StepsLeft = b - 1
	o1 = Fn2810(m, O)
	a = m.M
	b = m.StepsLeft
	a8 = o1 + eq
	goto b
h:
	o0 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	er = o0
	goto e8
e6:
	hJ = 1879048193
	goto e7
e9:
	a8 = eq + (int32(uint32(er)>>17)&508 + 12)
	goto b
e5:
	o2 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	a8 = o2
	goto b
aD:
	b6 = 0 - b1
	b7 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	hL = base.B2i32(uint32(b6) <= uint32(b5-b7))
	if uint32(b6) <= uint32(b5-b7) {
		a9 = b6
		ba = an
		bb = hL
		bc = b7
		goto o
	}
	b8 = b6
	et = hL
	eu = b7
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5963(m, an, b8)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		d = r
		e = b8
		f = N
		g = an
		h = af
		i = et
		j = eu
		k = ab
		l = ac
		n = ad
		o = ae
		p = 4
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3398(m, r, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		d = r
		e = a9
		f = N
		g = ba
		h = af
		i = bb
		j = bc
		k = ab
		l = ac
		n = ad
		o = ae
		p = 5
		goto a
	}
	goto aI
aJ:
	hM = r + 96
	F = r + 92
	A = r + 100
	y = r + 88
	B = r + 68
	goto aK
aM:
	hP = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = hP
	bd = base.B2i32(hP == 0)
	goto aN
aO:
	if bd != 0 {
		cn = cb
		C = b9
		co = bd
		G = ca
		goto F
	}
	cc = base.B2i32(b9 == 0)
	goto aP
aQ:
	if cc != 0 {
		P = cb
		goto aW
	}
	pn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cd = pn
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5915(m, cd, 0)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		d = r
		e = cd
		f = ao
		g = J
		h = cc
		i = F
		j = bd
		k = A
		l = ca
		n = y
		o = B
		p = 6
		goto a
	}
	goto aT
aU:
	pr = *(*int32)(unsafe.Add(a, uint32(J)))
	hQ = pr
	goto aV
aX:
	hR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(y)))
	pu = *(*int32)(unsafe.Add(a, uint32(F)))
	ce = hR
	ax = pt + pu
	aJ = base.B2i32(hR != 2)
	goto aY
aZ:
	hS = pv
	goto a0
a1:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(c == 7) != 0 {
		goto fa
	}
	ci = ce
fb:
	p4 = m.G1
	if p4 == 0 {
		goto fc
	}
	cj = ci
	goto a2
fa:
	ev = 0
	px = m.G1
	if px == 2 {
		goto fd
	}
	cg = ax
	ew = P
	hT = ev
	hU = ev
fe:
	pG = m.G1
	if pG == 2 {
		goto ff
	}
	hV = ev
fg:
	pN = m.G1
	if pN == 0 {
		goto fh
	}
	ex = hT
	ey = hU
fi:
	pQ = m.G1
	hW = 0
	if base.B2i32(pQ == hW)|base.B2i32(hV == hW) != 0 {
		goto fj
	}
	hX = cg
fk:
	pT = m.G1
	if pT == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	p3 = m.G1
	if p3 == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = ce
		i = F
		j = ax
		k = A
		l = aJ
		n = y
		o = B
		p = 7
		goto a
	}
	ci = hY
	goto fb
fd:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 16
	pB = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(cf)))
	pD = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = pC
	ew = pD
	hT = pF
	hU = pE
	goto fe
fm:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = ex
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 16
	hY = 0
	goto M
ff:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	hV = pM
	goto fg
fh:
	pO = *(*int32)(unsafe.Add(a, _consts[37]))
	pP = *(*int32)(unsafe.Add(a, _consts[36]))
	ex = pP
	ey = pO
	goto fi
fj:
	m.StepsLeft = b - 1
	pR = Fn5881(m, ex, cg, ew, ey)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto fm
	}
	hX = pR
	goto fk
fl:
	hY = hX
	goto M
fc:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ci
	ck = ci
	h0 = ax
	goto a5
a3:
	m.StepsLeft = b - 1
	p6 = Fn5919(m, cj, ax, P)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = cj
		i = F
		j = ax
		k = A
		l = aJ
		n = y
		o = B
		p = 8
		goto a
	}
	hZ = p6
	goto a4
a6:
	p9 = *(*int32)(unsafe.Add(a, uint32(B)))
	cl = p9
	goto a7
a8:
	qb = m.G1
	if qb == 2 {
		goto fn
	}
	be = ck
	bf = cl
fo:
	qi = m.G1
	if qi == 2 {
		goto fp
	}
	ez = 0
fq:
	qp = m.G1
	if bf != 0 {
		goto fr
	}
	h2 = 1
fs:
	if h2 != 0 {
		goto ft
	}
	cm = be
fu:
	qu = m.G1
	if qu == 0 {
		goto fv
	}
	eB = bf
fw:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(ez == 1) != 0 {
		goto fx
	}
	h6 = cm
fy:
	qz = m.G1
	if qz == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	qJ = m.G1
	if qJ == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = ck
		i = F
		j = cl
		k = A
		l = aJ
		n = y
		o = B
		p = 9
		goto a
	}
	ib = eC
	goto a9
fn:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 8
	qf = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(h1)))
	qh = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	be = qg
	bf = qh
	goto fo
N:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = h9
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = h7
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = h8
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 8
	eC = 0
	goto r
fp:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	ez = qo
	goto fq
fr:
	h2 = qp
	goto fs
ft:
	qq = m.G1
	h3 = 0
	if base.B2i32(qq == h3)|base.B2i32(ez == h3) != 0 {
		goto fA
	}
	eA = be
fB:
	qt = m.G1
	if qt == 0 {
		goto fC
	}
	cm = eA
	goto fu
fA:
	h4 = 0
	m.StepsLeft = b - 1
	qr = Fn1948(m, be, h4)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		h7 = be
		h8 = bf
		h9 = h4
		goto N
	}
	eA = qr
	goto fB
fC:
	eC = eA
	goto r
fv:
	qv = *(*int32)(unsafe.Add(a, uint32(bf+68)))
	eB = qv & 16777215
	goto fw
fx:
	m.StepsLeft = b - 1
	qx = Fn1948(m, cm, eB)
	a = m.M
	b = m.StepsLeft
	h5 = 1
	qy = m.G1
	if qy == h5 {
		h7 = cm
		h8 = eB
		h9 = h5
		goto N
	}
	h6 = qx
	goto fy
fz:
	eC = h6
	goto r
ba:
	qL = *(*int32)(unsafe.Add(a, uint32(F)))
	aK = qL + P
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	eD = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = eD - P
	*(*int32)(unsafe.Add(a, uint32(J))) = aL
	qM = base.B2i32(P == eD)
	if P == eD {
		eF = qM
		goto O
	}
	qN = *(*int32)(unsafe.Add(a, uint32(A)))
	ic = base.I32_div_s(qN, int32(2))
	qO = base.B2i32(aK <= ic)
	if aK <= ic {
		cn = qO
		C = 0
		co = aK
		G = aL
		goto F
	}
	qP = base.B2i32(aL == 0)
	if aL == 0 {
		eF = qP
		goto O
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, eE, aK+eE, aL)
	eF = eE
O:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = id
	ie = eF
	ig = id
	ih = aK
	ii = aL
	goto bb
bc:
	m.StepsLeft = b - 1
	qR = Fn3387(m, r, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		d = r
		e = cn
		f = ao
		g = J
		h = C
		i = F
		j = co
		k = A
		l = G
		n = y
		o = B
		p = 10
		goto a
	}
	ag = qR
	goto bd
be:
	H = co
	goto bf
bg:
	if H != 0 {
		aM = ao
		e0 = J
		goto bz
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r+96)))
	cp = base.B2i32(ij == 0)
	bg = ij
	goto bh
bi:
	if cp != 0 {
		eX = cp
		eY = bg
		goto bv
	}
	cq = base.B2i32(C == 0)
	goto bj
bk:
	if cq != 0 {
		in = cq
		cs = bg
		goto bq
	}
	qX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cr = qX
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5915(m, cr, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		d = r
		e = ag
		f = cr
		g = bg
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 11
		goto a
	}
	goto bn
bo:
	ik = r + 96
	q1 = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = ik
	im = q1
	goto bp
br:
	ct = in
	goto bs
bt:
	eG = 0
	q4 = m.G1
	if q4 == 2 {
		goto fD
	}
	io = eG
	ap = ct
	ip = eG
	ah = r
	ay = cs
fE:
	re = m.G1
	if re == 2 {
		goto fF
	}
	cu = eG
fG:
	rl = m.G1
	if rl != 0 {
		goto fH
	}
	eH = ap
fI:
	rm = base.B2i32(eH == 0)
	rn = m.G1
	ro = m.G1
	if ro != 0 {
		goto fJ
	}
	if eH == 0 {
		goto P
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ah+92)))
	rq = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	iq = *(*int32)(unsafe.Add(a, uint32(ap)))
	cv = rp + rq
	cw = iq
	ir = base.B2i32(iq != 2)
fK:
	if ir != 0 {
		goto fL
	}
	is = 1
fM:
	if is != 0 {
		goto fN
	}
	cB = cw
fO:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(cu == 1) != 0 {
		goto fP
	}
	iB = ap
fQ:
	iC = iB
	eM = cB
fR:
	r3 = m.G1
	if r3 == 0 {
		goto fS
	}
	eN = iC
fT:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(cu == 2) != 0 {
		goto fU
	}
P:
	sF = m.G1
	if sF == 0 {
		goto fV
	}
Q:
	sS = m.G1
	if sS == 1 {
		d = r
		e = ag
		f = ct
		g = cs
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 12
		goto a
	}
	goto bu
fD:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 20
	q8 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	ra = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	rd = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	io = rd
	ap = rb
	ip = rc
	ah = q9
	ay = ra
	goto fE
s:
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = eW
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN + 4
	sO = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ah
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = eV
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = cv
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 20
	goto Q
fF:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	cu = rk
	goto fG
fH:
	eH = 1
	goto fI
fJ:
	cv = io
	cw = ip
	ir = rm
	goto fK
fL:
	is = rn
	goto fM
fN:
	rr = m.G1
	it = 0
	if base.B2i32(rr == it)|base.B2i32(cu == it) != 0 {
		goto fW
	}
	cA = cw
fX:
	rZ = m.G1
	if rZ == 0 {
		goto fY
	}
	cB = cA
	goto fO
fW:
	eI = 0
	rs = m.G1
	if rs == 2 {
		goto fZ
	}
	cy = cv
	eJ = ay
	iu = eI
	iv = eI
f0:
	rB = m.G1
	if rB == 2 {
		goto f1
	}
	iw = eI
f2:
	rI = m.G1
	if rI == 0 {
		goto f3
	}
	eK = iu
	eL = iv
f4:
	rL = m.G1
	ix = 0
	if base.B2i32(rL == ix)|base.B2i32(iw == ix) != 0 {
		goto f5
	}
	iy = cy
f6:
	rO = m.G1
	if rO == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	rY = m.G1
	if rY == 1 {
		eU = ap
		eV = cw
		eW = 0
		goto s
	}
	cA = iz
	goto fX
fZ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 16
	rw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(cx)))
	ry = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	rA = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = rx
	eJ = ry
	iu = rA
	iv = rz
	goto f0
f8:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = 0
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = eK
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 16
	iz = 0
	goto R
f1:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	iw = rH
	goto f2
f3:
	rJ = *(*int32)(unsafe.Add(a, _consts[37]))
	rK = *(*int32)(unsafe.Add(a, _consts[36]))
	eK = rK
	eL = rJ
	goto f4
f5:
	m.StepsLeft = b - 1
	rM = Fn5881(m, eK, cy, eJ, eL)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		goto f8
	}
	iy = rM
	goto f6
f7:
	iz = iy
	goto R
fY:
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA
	iC = ap
	eM = cA
	goto fR
fP:
	m.StepsLeft = b - 1
	r1 = Fn5919(m, cB, cv, ay)
	a = m.M
	b = m.StepsLeft
	iA = 1
	r2 = m.G1
	if r2 == iA {
		eU = ap
		eV = cB
		eW = iA
		goto s
	}
	iB = r1
	goto fQ
fS:
	r4 = *(*int32)(unsafe.Add(a, uint32(ah+68)))
	eN = r4
	goto fT
fU:
	r6 = m.G1
	if r6 == 2 {
		goto f9
	}
	bi = eM
	bj = eN
ga:
	sd = m.G1
	if sd == 2 {
		goto gb
	}
	eO = 0
gc:
	sk = m.G1
	if bj != 0 {
		goto gd
	}
	iE = 1
ge:
	if iE != 0 {
		goto gf
	}
	eP = bi
gg:
	sp = m.G1
	if sp == 0 {
		goto gh
	}
	eQ = bj
gi:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(eO == 1) != 0 {
		goto gj
	}
gk:
	su = m.G1
	if su == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sE = m.G1
	if sE == 1 {
		eU = eN
		eV = eM
		eW = 2
		goto s
	}
	goto P
f9:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 8
	sa = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(iD)))
	sc = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	bi = sb
	bj = sc
	goto ga
S:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = iL
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iJ
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = iK
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 8
	goto t
gb:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	eO = sj
	goto gc
gd:
	iE = sk
	goto ge
gf:
	sl = m.G1
	iF = 0
	if base.B2i32(sl == iF)|base.B2i32(eO == iF) != 0 {
		goto gl
	}
	iH = bi
gm:
	so = m.G1
	if so == 0 {
		goto t
	}
	eP = iH
	goto gg
gl:
	iG = 0
	m.StepsLeft = b - 1
	sm = Fn1948(m, bi, iG)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		iJ = bi
		iK = bj
		iL = iG
		goto S
	}
	iH = sm
	goto gm
gh:
	sq = *(*int32)(unsafe.Add(a, uint32(bj+68)))
	eQ = sq & 16777215
	goto gi
gj:
	m.StepsLeft = b - 1
	ss = Fn1948(m, eP, eQ)
	a = m.M
	b = m.StepsLeft
	iI = 1
	st = m.G1
	if st == iI {
		iJ = eP
		iK = eQ
		iL = iI
		goto S
	}
	goto gk
fV:
	eR = ah + 92
	sG = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = sG + ay
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	iN = ah + 96
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	eT = iO - ay
	*(*int32)(unsafe.Add(a, uint32(iN))) = eT
	if iO == ay {
		goto T
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ah+100)))
	sI = base.I32_div_s(sH, int32(2))
	if eS <= sI {
		goto gn
	}
	if eT == 0 {
		goto T
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	base.MemoryCopy(m, iP, eS+iP, eT)
T:
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
gn:
	goto Q
bw:
	sU = m.G1
	if sU == 2 {
		goto gp
	}
	eZ = ag
gq:
	s1 = m.G1
	s2 = m.G1
	if s2 == 2 {
		goto gr
	}
	iQ = 0
gs:
	if base.B2i32(s1 == 0)|base.B2i32(iQ == 0) != 0 {
		goto gt
	}
gu:
	ta = m.G1
	if ta == 0 {
		goto gv
	}
gw:
	tl = m.G1
	if tl == 1 {
		d = r
		e = ag
		f = eX
		g = eY
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 13
		goto a
	}
	goto bx
gp:
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX - 4
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	eZ = s0
	goto gq
gx:
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = 0
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	iR = 4
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + iR
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = eZ
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + iR
	goto gw
gr:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	iQ = s8
	goto gs
gt:
	m.StepsLeft = b - 1
	Fn2486(m, eZ, 6, 10)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		goto gx
	}
	goto gu
gv:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	iS = base.B2i32(ag != 2)
	if ag != 2 {
		hN = iS
		ao = aM
		J = e0
		b9 = C
		hO = H
		ca = G
		goto aL
	}
	iT = iS
	goto bB
bC:
	iU = r + 84
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cC = iU
	cD = iV
	cE = base.B2i32(iV == 0)
	goto bD
bE:
	iW = tp
	goto bF
bG:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(c == 14) != 0 {
		goto gy
	}
gz:
	ub = m.G1
	if ub == 0 {
		goto gA
	}
gB:
	goto bH
gy:
	aN = 0
	tr = m.G1
	if tr == 2 {
		goto gC
	}
	X = cD
	iX = aN
	e1 = aN
	iY = aN
	iZ = aN
	i0 = aN
gD:
	tC = m.G1
	if tC == 2 {
		goto gE
	}
	i1 = aN
gF:
	tJ = m.G1
	if tJ == 0 {
		goto gG
	}
	e2 = iX
	i4 = e1
	e3 = i0
gH:
	tO = m.G1
	if tO == 0 {
		goto gI
	}
	i5 = e2
	i6 = i4
	cF = iZ
gJ:
	bl = i5
	e4 = i6
	i7 = iY
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tP = m.G1
	if tP == 0 {
		goto gL
	}
	e5 = i7
gM:
	tS = m.G1
	i8 = 0
	if base.B2i32(tS == i8)|base.B2i32(i1 == i8) != 0 {
		goto gN
	}
gO:
	tU = m.G1
	if tU == 0 {
		goto gP
	}
U:
	tY = m.G1
	if tY == 0 {
		goto gQ
	}
V:
	ua = m.G1
	if ua == 1 {
		d = r
		e = cC
		f = aM
		g = cD
		h = C
		i = cE
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 14
		goto a
	}
	goto gz
gC:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 24
	tv = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(tv)))
	tw = *(*int32)(unsafe.Add(a, uint32(aO)))
	tx = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	tz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	tA = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	tB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	X = tw
	iX = tB
	e1 = tx
	iY = ty
	iZ = tz
	i0 = tA
	goto gD
gR:
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = 0
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 4
	t6 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = e5
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = e3
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 24
	goto V
gE:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	i1 = tI
	goto gF
gG:
	tK = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if tK != 0 {
		goto gS
	}
	i2 = e1
gT:
	i3 = X + 60
	tN = *(*int32)(unsafe.Add(a, uint32(i3)))
	e2 = base.B2i32(tN <= 0)
	i4 = i2
	e3 = i3
	goto gH
gS:
	tL = *(*int32)(unsafe.Add(a, uint32(X+16)))
	tM = *(*int32)(unsafe.Add(a, uint32(X+24)))
	m.StepsLeft = b - 1
	Fn2967(m, tL)
	a = m.M
	b = m.StepsLeft
	i2 = tM
	goto gT
gI:
	if e2 != 0 {
		goto U
	}
	i5 = 16
	i6 = 0
	cF = X + 48
	goto gJ
gL:
	tQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ+bl-16)))
	e5 = tR
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn6694(m, e5)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto gR
	}
	goto gO
gP:
	tV = *(*int32)(unsafe.Add(a, uint32(cF)))
	tW = *(*int32)(unsafe.Add(a, uint32(tV+bl-12)))
	m.StepsLeft = b - 1
	Fn2967(m, tW)
	a = m.M
	b = m.StepsLeft
	e6 = e4 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(e3)))
	tX = base.B2i32(e6 < i9)
	if e6 < i9 {
		bl = bl + 24
		e4 = e6
		i7 = tX
		goto gK
	}
	goto U
gQ:
	tZ = *(*int32)(unsafe.Add(a, uint32(X+32)))
	m.StepsLeft = b - 1
	Fn2967(m, tZ)
	a = m.M
	b = m.StepsLeft
	t0 = *(*int32)(unsafe.Add(a, uint32(X+48)))
	m.StepsLeft = b - 1
	Fn2967(m, t0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, X)
	a = m.M
	b = m.StepsLeft
	goto V
gA:
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	goto gB
bI:
	ja = r + 88
	e7 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = 0
	jc = base.B2i32(e7 == jb)
	if jc == jb {
		goto gU
	}
	jd = jc
gV:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(r+100))) = je
	*(*int64)(unsafe.Add(a, uint32(r+92))) = 0
	cG = base.B2i32(C == je)
	bm = e7
	az = jd
	goto bJ
gU:
	ud = *(*int32)(unsafe.Add(a, uint32(r+100)))
	m.StepsLeft = b - 1
	Fn2967(m, e7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jd = ud
	goto gV
bK:
	if cG != 0 {
		jf = cG
		goto bO
	}
	uf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = uf
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5915(m, cH, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		d = r
		e = cH
		f = aM
		g = bm
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 15
		goto a
	}
	goto bN
bP:
	uj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ai = uj
	bn = base.B2i32(aM != 2)
	goto bQ
bR:
	jg = uk
	goto bS
bT:
	cI = 0
	um = m.G1
	if um == 2 {
		goto gW
	}
	Q = ai
	jh = cI
	ji = cI
gX:
	uu = m.G1
	if uu == 2 {
		goto gY
	}
	jj = cI
gZ:
	uB = m.G1
	if uB == 0 {
		goto g0
	}
	cJ = jh
	e9 = ji
	jl = cI
g1:
	uC = m.G1
	if uC == 0 {
		goto g2
	}
	fa = cJ
	cK = e9
g3:
	uD = m.G1
	if cK != 0 {
		goto g4
	}
	jo = 1
g5:
	fb = 0
	uE = m.G1
	if base.B2i32(uE == fb)|base.B2i32(jj == fb) != 0 {
		goto g6
	}
	jp = fb
g7:
	if jp != 0 {
		goto g8
	}
	fc = fa
g9:
	uH = m.G1
	if uH == 0 {
		goto ha
	}
	jq = fc
	jr = cK
hb:
	aQ = jq
	fd = jr
hc:
	uL = m.G1
	if uL == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	uZ = m.G1
	if uZ == 1 {
		d = r
		e = ai
		f = bn
		g = bm
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 16
		goto a
	}
	cL = bo
	goto bU
gW:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 12
	uq = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(uq)))
	ur = *(*int32)(unsafe.Add(a, uint32(e8)))
	us = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	ut = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	Q = ur
	jh = us
	ji = ut
	goto gX
he:
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = 0
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 4
	uV = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = Q
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = cK
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY + 12
	bo = 0
	goto c
gY:
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux - 4
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	jj = uA
	goto gZ
g0:
	jk = *(*int32)(unsafe.Add(a, uint32(Q)))
	cJ = jk
	e9 = -17
	jl = base.B2i32(uint32(jk&532676608) < 12582912)
	goto g1
g2:
	if jl != 0 {
		aQ = cJ
		fd = e9
		goto hc
	}
	jm = 127
	jn = int32(uint32(cJ)>>22) & jm
	fa = jn
	cK = base.B2i32(jn != jm)
	goto g3
g4:
	jo = uD
	goto g5
g6:
	jp = jo
	goto g7
g8:
	m.StepsLeft = b - 1
	uF = Fn1919(m, Q)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		goto he
	}
	fc = uF
	goto g9
ha:
	m.StepsLeft = b - 1
	uI = Fn1926(m, fc)
	a = m.M
	b = m.StepsLeft
	uJ = *(*int32)(unsafe.Add(a, uint32(uI+12)))
	uK = *(*int32)(unsafe.Add(a, uint32(Q)))
	jq = uK
	jr = -16 - uJ
	goto hb
hd:
	if aQ&8192 == 0 {
		goto hf
	}
	if aQ&1073745920 != 0 {
		goto hg
	}
	uP = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	bo = uP
	goto c
hf:
	if Q == 0 {
		goto i
	}
	if Q&3 != 0 {
		goto i
	}
	if aQ&31 != 26 {
		goto i
	}
	if aQ&118810 == 53274 {
		goto i
	}
	if aQ&131072 != 0 {
		goto hh
	}
	js = 1610612736
hi:
	fe = js
hj:
	jt = 66584576
	if fe&jt != jt {
		goto hk
	}
	m.StepsLeft = b - 1
	uN = Fn2810(m, Q)
	a = m.M
	b = m.StepsLeft
	bo = uN + fd
	goto c
i:
	uM = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	fe = uM
	goto hj
hh:
	js = 1879048193
	goto hi
hk:
	bo = fd + (int32(uint32(fe)>>17)&508 + 12)
	goto c
hg:
	uO = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bo = uO
	goto c
bV:
	cM = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	ju = base.B2i32(uint32(cL-cM) < 4097)
	if uint32(cL-cM) < 4097 {
		aA = ai
		bp = ju
		fh = cM
		goto G
	}
	fg = ju
	cN = cM
	goto bW
bX:
	m.StepsLeft = b - 1
	u2 = Fn5882(m, ai, cN)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		d = r
		e = ai
		f = fg
		g = cN
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 17
		goto a
	}
	jv = u2
	goto bY
bZ:
	u5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jw = u5
	goto b0
b1:
	jx = r + 68
	u7 = *(*int32)(unsafe.Add(a, uint32(jx)))
	cO = jx
	bq = u7
	goto b2
b3:
	jy = u8
	goto b4
b5:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(c == 18) != 0 {
		goto hl
	}
	jI = bq
hm:
	cS = jI
	goto b6
hl:
	fi = 0
	va = m.G1
	if va == 2 {
		goto hn
	}
	jA = fi
	jB = fi
ho:
	vh = m.G1
	if vh == 2 {
		goto hp
	}
	jC = fi
hq:
	vo = m.G1
	if vo == 0 {
		goto hr
	}
	cP = jB
hs:
	vq = m.G1
	if vq == 0 {
		goto ht
	}
	fl = jA
	cQ = cP
hu:
	vt = m.G1
	jE = 0
	if base.B2i32(vt == jE)|base.B2i32(jC == jE) != 0 {
		goto hv
	}
	fm = fl
hw:
	vw = m.G1
	if vw == 0 {
		goto hx
	}
	jG = cQ
hy:
	cR = jG
u:
	vz = m.G1
	if vz == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	vJ = m.G1
	if vJ == 1 {
		d = cO
		e = aA
		f = bp
		g = bq
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 18
		goto a
	}
	jI = fn
	goto hm
hn:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 8
	ve = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(ve)))
	vf = *(*int32)(unsafe.Add(a, uint32(jz)))
	vg = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jA = vg
	jB = vf
	goto ho
hA:
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = 0
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 4
	vF = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = cQ
	*(*int32)(unsafe.Add(a, uint32(jH)+4)) = fl
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI + 8
	fn = 0
	goto v
hp:
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk - 4
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	jC = vn
	goto hq
hr:
	vp = *(*int32)(unsafe.Add(a, _consts[38]))
	cP = vp
	goto hs
ht:
	if cP != 0 {
		cR = cP
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, _consts[39]))
	if !(0 <= fj) {
		fl = fj
		cQ = 0
		goto hu
	}
	jD = fj & 16777215
	vr = *(*int32)(unsafe.Add(a, _consts[40]))
	if jD < vr {
		goto hB
	}
	fk = 0
hC:
	*(*int32)(unsafe.Add(a, _consts[38])) = fk
	fn = fk
	goto v
hB:
	vs = *(*int32)(unsafe.Add(a, uint32(jD<<4)+uint32(_consts[41])))
	fk = vs
	goto hC
hv:
	m.StepsLeft = b - 1
	vu = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		goto hA
	}
	fm = vu
	goto hw
hx:
	if fm < 0 {
		cR = cQ
		goto u
	}
	jF = fm & 16777215
	vx = *(*int32)(unsafe.Add(a, _consts[40]))
	if vx <= jF {
		cR = 0
		goto u
	}
	vy = *(*int32)(unsafe.Add(a, uint32(jF<<4)+uint32(_consts[41])))
	jG = vy
	goto hy
hz:
	fn = cR
	goto v
b7:
	vL = m.G1
	if vL == 2 {
		goto hD
	}
	br = aA
	bs = cS
hE:
	vS = m.G1
	if vS == 2 {
		goto hF
	}
	fo = 0
hG:
	vZ = m.G1
	if bs != 0 {
		goto hH
	}
	jK = 1
hI:
	if jK != 0 {
		goto hJ
	}
	cT = br
hK:
	v4 = m.G1
	if v4 == 0 {
		goto hL
	}
	fq = bs
hM:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(fo == 1) != 0 {
		goto hN
	}
	jO = cT
hO:
	v9 = m.G1
	if v9 == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	wj = m.G1
	if wj == 1 {
		d = cO
		e = aA
		f = bp
		g = cS
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 19
		goto a
	}
	jT = fr
	goto b8
hD:
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO - 8
	vP = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vQ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	vR = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	br = vQ
	bs = vR
	goto hE
W:
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = jR
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 4
	wf = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jP
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = jQ
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 8
	fr = 0
	goto w
hF:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 4
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	fo = vY
	goto hG
hH:
	jK = vZ
	goto hI
hJ:
	v0 = m.G1
	jL = 0
	if base.B2i32(v0 == jL)|base.B2i32(fo == jL) != 0 {
		goto hQ
	}
	fp = br
hR:
	v3 = m.G1
	if v3 == 0 {
		goto hS
	}
	cT = fp
	goto hK
hQ:
	jM = 0
	m.StepsLeft = b - 1
	v1 = Fn1948(m, br, jM)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		jP = br
		jQ = bs
		jR = jM
		goto W
	}
	fp = v1
	goto hR
hS:
	fr = fp
	goto w
hL:
	v5 = *(*int32)(unsafe.Add(a, uint32(bs+68)))
	fq = v5 & 16777215
	goto hM
hN:
	m.StepsLeft = b - 1
	v7 = Fn1948(m, cT, fq)
	a = m.M
	b = m.StepsLeft
	jN = 1
	v8 = m.G1
	if v8 == jN {
		jP = cT
		jQ = fq
		jR = jN
		goto W
	}
	jO = v7
	goto hO
hP:
	fr = jO
	goto w
cb:
	jW = s + 68
	wm = *(*int32)(unsafe.Add(a, uint32(jW)))
	ft = jW
	bu = wm
	goto cc
cd:
	jX = wn
	goto ce
cf:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(c == 20) != 0 {
		goto hT
	}
	j7 = bu
hU:
	u = j7
	goto cg
hT:
	fu = 0
	wp = m.G1
	if wp == 2 {
		goto hV
	}
	jZ = fu
	j0 = fu
hW:
	ww = m.G1
	if ww == 2 {
		goto hX
	}
	j1 = fu
hY:
	wD = m.G1
	if wD == 0 {
		goto hZ
	}
	cU = j0
h0:
	wF = m.G1
	if wF == 0 {
		goto h1
	}
	fx = jZ
	cV = cU
h2:
	wI = m.G1
	j3 = 0
	if base.B2i32(wI == j3)|base.B2i32(j1 == j3) != 0 {
		goto h3
	}
	fy = fx
h4:
	wL = m.G1
	if wL == 0 {
		goto h5
	}
	j5 = cV
h6:
	cW = j5
x:
	wO = m.G1
	if wO == 0 {
		goto h7
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wY = m.G1
	if wY == 1 {
		d = s
		e = bt
		f = v
		g = ft
		h = aj
		i = fs
		j = ak
		k = aq
		l = ar
		n = bu
		o = as
		p = 20
		goto a
	}
	j7 = fz
	goto hU
hV:
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws - 8
	wt = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(wt)))
	wu = *(*int32)(unsafe.Add(a, uint32(jY)))
	wv = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	jZ = wv
	j0 = wu
	goto hW
h8:
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = 0
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + 4
	wU = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = cV
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = fx
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 8
	fz = 0
	goto y
hX:
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz - 4
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	j1 = wC
	goto hY
hZ:
	wE = *(*int32)(unsafe.Add(a, _consts[38]))
	cU = wE
	goto h0
h1:
	if cU != 0 {
		cW = cU
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, _consts[39]))
	if !(0 <= fv) {
		fx = fv
		cV = 0
		goto h2
	}
	j2 = fv & 16777215
	wG = *(*int32)(unsafe.Add(a, _consts[40]))
	if j2 < wG {
		goto h9
	}
	fw = 0
ia:
	*(*int32)(unsafe.Add(a, _consts[38])) = fw
	fz = fw
	goto y
h9:
	wH = *(*int32)(unsafe.Add(a, uint32(j2<<4)+uint32(_consts[41])))
	fw = wH
	goto ia
h3:
	m.StepsLeft = b - 1
	wJ = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		goto h8
	}
	fy = wJ
	goto h4
h5:
	if fy < 0 {
		cW = cV
		goto x
	}
	j4 = fy & 16777215
	wM = *(*int32)(unsafe.Add(a, _consts[40]))
	if wM <= j4 {
		cW = 0
		goto x
	}
	wN = *(*int32)(unsafe.Add(a, uint32(j4<<4)+uint32(_consts[41])))
	j5 = wN
	goto h6
h7:
	fz = cW
	goto y
ch:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	j8 = bt + 1
	if bt != 0 {
		goto ib
	}
	j9 = 1024
ic:
	bv = base.B2i32(v != 2)
	aR = j8
	R = j9
	goto ci
ib:
	j9 = j8
	goto ic
cj:
	ka = w0
	goto ck
cl:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(c == 21) != 0 {
		goto id
	}
	c1 = bv
ie:
	xz = m.G1
	if xz == 0 {
		goto ig
	}
	kh = c1
	goto cm
id:
	cX = 0
	w2 = m.G1
	if w2 == 2 {
		goto ih
	}
	cZ = cX
	fA = R
	kb = cX
	kc = cX
ii:
	xb = m.G1
	if xb == 2 {
		goto ij
	}
	kd = cX
ik:
	xi = m.G1
	if xi == 0 {
		goto il
	}
	fB = kb
	fC = kc
im:
	xl = m.G1
	ke = 0
	if base.B2i32(xl == ke)|base.B2i32(kd == ke) != 0 {
		goto in
	}
	kf = cZ
io:
	xo = m.G1
	if xo == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	xy = m.G1
	if xy == 1 {
		d = s
		e = bv
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 21
		goto a
	}
	c1 = kg
	goto ie
ih:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 16
	w6 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(w6)))
	w7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	w8 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = w7
	fA = w8
	kb = xa
	kc = w9
	goto ii
iq:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = 0
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fB
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 16
	kg = 0
	goto X
ij:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 4
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	kd = xh
	goto ik
il:
	xj = *(*int32)(unsafe.Add(a, _consts[37]))
	xk = *(*int32)(unsafe.Add(a, _consts[36]))
	fB = xk
	fC = xj
	goto im
in:
	m.StepsLeft = b - 1
	xm = Fn5881(m, fB, cZ, fA, fC)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		goto iq
	}
	kf = xm
	goto io
ip:
	kg = kf
	goto X
ig:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c1
	dd = c1
	de = aR
	df = aj
	dg = ak
	goto p
cn:
	c2 = kh
	goto co
cp:
	fD = 0
	xC = m.G1
	if xC == 2 {
		goto ir
	}
	c3 = c2
	kj = fD
is:
	xJ = m.G1
	if xJ == 2 {
		goto it
	}
	kk = fD
iu:
	xQ = m.G1
	if xQ == 0 {
		goto iv
	}
	aB = kj
	km = fD
iw:
	xR = m.G1
	if xR == 0 {
		goto ix
	}
iy:
	xT = m.G1
	kn = 0
	if base.B2i32(xT == kn)|base.B2i32(kk == kn) != 0 {
		goto iz
	}
	fE = aB
iA:
	xW = m.G1
	if xW == 0 {
		goto iB
	}
iC:
	ko = fE
iD:
	xX = m.G1
	if xX == 0 {
		goto iE
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	x7 = m.G1
	if x7 == 1 {
		d = s
		e = c2
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 22
		goto a
	}
	bw = kq
	goto cq
ir:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 8
	xG = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(xG)))
	xH = *(*int32)(unsafe.Add(a, uint32(ki)))
	xI = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	c3 = xH
	kj = xI
	goto is
iF:
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = 0
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 + 4
	x3 = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = c3
	*(*int32)(unsafe.Add(a, uint32(kp)+4)) = aB
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 + 8
	kq = 0
	goto Y
it:
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM - 4
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	kk = xP
	goto iu
iv:
	kl = *(*int32)(unsafe.Add(a, uint32(c3)))
	aB = kl
	km = base.B2i32(kl == 0)
	goto iw
ix:
	if km != 0 {
		goto Z
	}
	if aB&3 != 0 {
		goto Z
	}
	xS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if xS&31 == 5 {
		ko = aB
		goto iD
	}
Z:
	goto iy
iz:
	m.StepsLeft = b - 1
	xU = Fn4447(m, aB, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	xV = m.G1
	if xV == 1 {
		goto iF
	}
	fE = xU
	goto iA
iB:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fE
	goto iC
iE:
	kq = ko
	goto Y
cr:
	m.StepsLeft = b - 1
	Fn5918(m, bw)
	a = m.M
	b = m.StepsLeft
	x9 = m.G1
	if x9 == 1 {
		d = s
		e = bw
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 23
		goto a
	}
	goto cs
ct:
	c4 = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	yb = base.B2i32(R <= c4)
	if R <= c4 {
		dd = c4
		de = yb
		df = aj
		dg = ak
		goto p
	}
	yc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c5 = c4
	at = yc
	goto cu
cv:
	c6 = 0
	ye = m.G1
	if ye == 2 {
		goto iG
	}
	S = at
	kr = c6
	ks = c6
iH:
	ym = m.G1
	if ym == 2 {
		goto iI
	}
	kt = c6
iJ:
	yt = m.G1
	if yt == 0 {
		goto iK
	}
	c7 = kr
	fG = ks
	kv = c6
iL:
	yu = m.G1
	if yu == 0 {
		goto iM
	}
	fH = c7
	c8 = fG
iN:
	yv = m.G1
	if c8 != 0 {
		goto iO
	}
	ky = 1
iP:
	fI = 0
	yw = m.G1
	if base.B2i32(yw == fI)|base.B2i32(kt == fI) != 0 {
		goto iQ
	}
	kz = fI
iR:
	if kz != 0 {
		goto iS
	}
	fJ = fH
iT:
	yz = m.G1
	if yz == 0 {
		goto iU
	}
	kA = fJ
	kB = c8
iV:
	aS = kA
	fK = kB
iW:
	yD = m.G1
	if yD == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	yR = m.G1
	if yR == 1 {
		d = s
		e = c5
		f = v
		g = at
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 24
		goto a
	}
	c9 = bx
	goto cw
iG:
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh - 12
	yi = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(yi)))
	yj = *(*int32)(unsafe.Add(a, uint32(fF)))
	yk = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	yl = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	S = yj
	kr = yk
	ks = yl
	goto iH
iY:
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = 0
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM + 4
	yN = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = S
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = c8
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ + 12
	bx = 0
	goto d
iI:
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp - 4
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	kt = ys
	goto iJ
iK:
	ku = *(*int32)(unsafe.Add(a, uint32(S)))
	c7 = ku
	fG = -17
	kv = base.B2i32(uint32(ku&532676608) < 12582912)
	goto iL
iM:
	if kv != 0 {
		aS = c7
		fK = fG
		goto iW
	}
	kw = 127
	kx = int32(uint32(c7)>>22) & kw
	fH = kx
	c8 = base.B2i32(kx != kw)
	goto iN
iO:
	ky = yv
	goto iP
iQ:
	kz = ky
	goto iR
iS:
	m.StepsLeft = b - 1
	yx = Fn1919(m, S)
	a = m.M
	b = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		goto iY
	}
	fJ = yx
	goto iT
iU:
	m.StepsLeft = b - 1
	yA = Fn1926(m, fJ)
	a = m.M
	b = m.StepsLeft
	yB = *(*int32)(unsafe.Add(a, uint32(yA+12)))
	yC = *(*int32)(unsafe.Add(a, uint32(S)))
	kA = yC
	kB = -16 - yB
	goto iV
iX:
	if aS&8192 == 0 {
		goto iZ
	}
	if aS&1073745920 != 0 {
		goto i0
	}
	yH = *(*int32)(unsafe.Add(a, uint32(S+20)))
	bx = yH
	goto d
iZ:
	if S == 0 {
		goto j
	}
	if S&3 != 0 {
		goto j
	}
	if aS&31 != 26 {
		goto j
	}
	if aS&118810 == 53274 {
		goto j
	}
	if aS&131072 != 0 {
		goto i1
	}
	kC = 1610612736
i2:
	fL = kC
i3:
	kD = 66584576
	if fL&kD != kD {
		goto i4
	}
	m.StepsLeft = b - 1
	yF = Fn2810(m, S)
	a = m.M
	b = m.StepsLeft
	bx = yF + fK
	goto d
j:
	yE = *(*int32)(unsafe.Add(a, uint32(S+8)))
	fL = yE
	goto i3
i1:
	kC = 1879048193
	goto i2
i4:
	bx = fK + (int32(uint32(fL)>>17)&508 + 12)
	goto d
i0:
	yG = *(*int32)(unsafe.Add(a, uint32(S+12)))
	bx = yG
	goto d
cx:
	da = R - c5
	db = *(*int32)(unsafe.Add(a, uint32(at+12)))
	kE = base.B2i32(uint32(da) <= uint32(c9-db))
	if uint32(da) <= uint32(c9-db) {
		dd = da
		de = at
		df = kE
		dg = db
		goto p
	}
	dc = da
	fN = kE
	fO = db
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn5963(m, at, dc)
	a = m.M
	b = m.StepsLeft
	yU = m.G1
	if yU == 1 {
		d = s
		e = dc
		f = v
		g = at
		h = fN
		i = R
		j = fO
		k = aq
		l = ar
		n = u
		o = as
		p = 25
		goto a
	}
	goto cA
cB:
	kF = 0
	kG = kF
	w = s + 56
	kH = kF
	x = s + 8
	goto cC
cE:
	yX = *(*int32)(unsafe.Add(a, uint32(w)))
	if yX == 0 {
		goto i5
	}
i6:
	kK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = kK
	by = base.B2i32(kK != 2)
	goto cF
i5:
	kJ = *(*int32)(unsafe.Add(a, uint32(x)))
	yY = base.B2i32(kJ < 0)
	if kJ < 0 {
		dW = D
		dX = yY
		dY = aT
		dZ = aC
		d0 = z
		goto dG
	}
	goto i6
cG:
	kL = yZ
	goto cH
cI:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(c == 26) != 0 {
		goto i7
	}
	dl = by
i8:
	zy = m.G1
	if zy == 0 {
		goto i9
	}
	kS = dl
	goto cJ
i7:
	dh = 0
	y1 = m.G1
	if y1 == 2 {
		goto ja
	}
	dj = dh
	fP = t
	kM = dh
	kN = dh
jb:
	za = m.G1
	if za == 2 {
		goto jc
	}
	kO = dh
jd:
	zh = m.G1
	if zh == 0 {
		goto je
	}
	fQ = kM
	fR = kN
jf:
	zk = m.G1
	kP = 0
	if base.B2i32(zk == kP)|base.B2i32(kO == kP) != 0 {
		goto jg
	}
	kQ = dj
jh:
	zn = m.G1
	if zn == 0 {
		goto ji
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	zx = m.G1
	if zx == 1 {
		d = s
		e = D
		f = v
		g = by
		h = aT
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 26
		goto a
	}
	dl = kR
	goto i8
ja:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 16
	y5 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(di)))
	y7 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	y9 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = y6
	fP = y7
	kM = y9
	kN = y8
	goto jb
jj:
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = 0
	zq = m.G2
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = zs + 4
	zt = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = fQ
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw + 16
	kR = 0
	goto aa
jc:
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd - 4
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	kO = zg
	goto jd
je:
	zi = *(*int32)(unsafe.Add(a, _consts[37]))
	zj = *(*int32)(unsafe.Add(a, _consts[36]))
	fQ = zj
	fR = zi
	goto jf
jg:
	m.StepsLeft = b - 1
	zl = Fn5881(m, fQ, dj, fP, fR)
	a = m.M
	b = m.StepsLeft
	zm = m.G1
	if zm == 1 {
		goto jj
	}
	kQ = zl
	goto jh
ji:
	kR = kQ
	goto aa
i9:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dl
	aE = dl
	dv = aT
	bC = aC
	goto q
cK:
	bz = kS
	goto cL
cM:
	fS = 0
	zB = m.G1
	if zB == 2 {
		goto jk
	}
	dm = bz
	kU = fS
jl:
	zI = m.G1
	if zI == 2 {
		goto jm
	}
	kV = fS
jn:
	zP = m.G1
	if zP == 0 {
		goto jo
	}
	aD = kU
	kX = fS
jp:
	zQ = m.G1
	if zQ == 0 {
		goto jq
	}
jr:
	zS = m.G1
	kY = 0
	if base.B2i32(zS == kY)|base.B2i32(kV == kY) != 0 {
		goto js
	}
	fT = aD
jt:
	zV = m.G1
	if zV == 0 {
		goto ju
	}
jv:
	kZ = fT
jw:
	zW = m.G1
	if zW == 0 {
		goto jx
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	z6 = m.G1
	if z6 == 1 {
		d = s
		e = D
		f = v
		g = bz
		h = aT
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 27
		goto a
	}
	bA = k1
	goto cN
jk:
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE - 8
	zF = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(zF)))
	zG = *(*int32)(unsafe.Add(a, uint32(kT)))
	zH = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	dm = zG
	kU = zH
	goto jl
jy:
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zY))) = 0
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 4
	z2 = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = dm
	*(*int32)(unsafe.Add(a, uint32(k0)+4)) = aD
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 + 8
	k1 = 0
	goto ab
jm:
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL - 4
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	kV = zO
	goto jn
jo:
	kW = *(*int32)(unsafe.Add(a, uint32(dm)))
	aD = kW
	kX = base.B2i32(kW == 0)
	goto jp
jq:
	if kX != 0 {
		goto ac
	}
	if aD&3 != 0 {
		goto ac
	}
	zR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if zR&31 == 5 {
		kZ = aD
		goto jw
	}
ac:
	goto jr
js:
	m.StepsLeft = b - 1
	zT = Fn4447(m, aD, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	zU = m.G1
	if zU == 1 {
		goto jy
	}
	fT = zT
	goto jt
ju:
	*(*int32)(unsafe.Add(a, uint32(dm))) = fT
	goto jv
jx:
	k1 = kZ
	goto ab
cO:
	m.StepsLeft = b - 1
	Fn5918(m, bA)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		d = s
		e = D
		f = v
		g = bz
		h = bA
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 28
		goto a
	}
	goto cP
cQ:
	k2 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	k3 = base.B2i32(t <= dn)
	if t <= dn {
		aE = k2
		dv = dn
		bC = k3
		goto q
	}
	au = k2
	do = dn
	fU = k3
	goto cR
cS:
	dp = 0
	Ab = m.G1
	if Ab == 2 {
		goto jz
	}
	T = au
	k4 = dp
	k5 = dp
jA:
	Aj = m.G1
	if Aj == 2 {
		goto jB
	}
	k6 = dp
jC:
	Aq = m.G1
	if Aq == 0 {
		goto jD
	}
	dq = k4
	fW = k5
	k8 = dp
jE:
	Ar = m.G1
	if Ar == 0 {
		goto jF
	}
	fX = dq
	dr = fW
jG:
	As = m.G1
	if dr != 0 {
		goto jH
	}
	lb = 1
jI:
	fY = 0
	At = m.G1
	if base.B2i32(At == fY)|base.B2i32(k6 == fY) != 0 {
		goto jJ
	}
	lc = fY
jK:
	if lc != 0 {
		goto jL
	}
	fZ = fX
jM:
	Aw = m.G1
	if Aw == 0 {
		goto jN
	}
	ld = fZ
	le = dr
jO:
	aU = ld
	f0 = le
jP:
	AA = m.G1
	if AA == 0 {
		goto jQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	AO = m.G1
	if AO == 1 {
		d = s
		e = D
		f = v
		g = au
		h = do
		i = t
		j = w
		k = fU
		l = z
		n = u
		o = x
		p = 29
		goto a
	}
	ds = bB
	goto cT
jz:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 12
	Af = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(fV)))
	Ah = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	Ai = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	T = Ag
	k4 = Ah
	k5 = Ai
	goto jA
jR:
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = 0
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 4
	AK = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = T
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = dr
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN + 12
	bB = 0
	goto e
jB:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 4
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	k6 = Ap
	goto jC
jD:
	k7 = *(*int32)(unsafe.Add(a, uint32(T)))
	dq = k7
	fW = -17
	k8 = base.B2i32(uint32(k7&532676608) < 12582912)
	goto jE
jF:
	if k8 != 0 {
		aU = dq
		f0 = fW
		goto jP
	}
	k9 = 127
	la = int32(uint32(dq)>>22) & k9
	fX = la
	dr = base.B2i32(la != k9)
	goto jG
jH:
	lb = As
	goto jI
jJ:
	lc = lb
	goto jK
jL:
	m.StepsLeft = b - 1
	Au = Fn1919(m, T)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		goto jR
	}
	fZ = Au
	goto jM
jN:
	m.StepsLeft = b - 1
	Ax = Fn1926(m, fZ)
	a = m.M
	b = m.StepsLeft
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax+12)))
	Az = *(*int32)(unsafe.Add(a, uint32(T)))
	ld = Az
	le = -16 - Ay
	goto jO
jQ:
	if aU&8192 == 0 {
		goto jS
	}
	if aU&1073745920 != 0 {
		goto jT
	}
	AE = *(*int32)(unsafe.Add(a, uint32(T+20)))
	bB = AE
	goto e
jS:
	if T == 0 {
		goto k
	}
	if T&3 != 0 {
		goto k
	}
	if aU&31 != 26 {
		goto k
	}
	if aU&118810 == 53274 {
		goto k
	}
	if aU&131072 != 0 {
		goto jU
	}
	lf = 1610612736
jV:
	f1 = lf
jW:
	lg = 66584576
	if f1&lg != lg {
		goto jX
	}
	m.StepsLeft = b - 1
	AC = Fn2810(m, T)
	a = m.M
	b = m.StepsLeft
	bB = AC + f0
	goto e
k:
	AB = *(*int32)(unsafe.Add(a, uint32(T+8)))
	f1 = AB
	goto jW
jU:
	lf = 1879048193
	goto jV
jX:
	bB = f0 + (int32(uint32(f1)>>17)&508 + 12)
	goto e
jT:
	AD = *(*int32)(unsafe.Add(a, uint32(T+12)))
	bB = AD
	goto e
cU:
	dt = t - do
	lh = *(*int32)(unsafe.Add(a, uint32(au+12)))
	li = base.B2i32(uint32(dt) <= uint32(ds-lh))
	if uint32(dt) <= uint32(ds-lh) {
		aE = au
		dv = dt
		bC = li
		goto q
	}
	du = dt
	f3 = li
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5963(m, au, du)
	a = m.M
	b = m.StepsLeft
	AR = m.G1
	if AR == 1 {
		d = s
		e = D
		f = v
		g = au
		h = du
		i = t
		j = w
		k = f3
		l = z
		n = u
		o = x
		p = 30
		goto a
	}
	goto cX
cY:
	AT = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lj = AT
	goto cZ
c0:
	AV = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = AV
	goto c1
c2:
	lk = AW
	goto c3
c4:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(c == 31) != 0 {
		goto jY
	}
jZ:
	BF = m.G1
	if BF != 0 {
		goto j0
	}
	BG = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lx = BG
j1:
	aV = lx
	goto c5
jY:
	dx = 0
	AY = m.G1
	if AY == 2 {
		goto j2
	}
	aF = aE
	ll = dx
	lm = dx
	ln = dx
j3:
	A7 = m.G1
	if A7 == 2 {
		goto j4
	}
	dz = dx
j5:
	Be = m.G1
	if Be == 0 {
		goto j6
	}
	dA = ll
	bD = lm
	f5 = ln
j7:
	Bf = m.G1
	if Bf == 0 {
		goto j8
	}
	f6 = dA
	dB = f5
j9:
	Bg = m.G1
	if dB != 0 {
		goto ka
	}
	lq = 1
kb:
	f7 = 0
	Bh = m.G1
	if base.B2i32(Bh == f7)|base.B2i32(dz == f7) != 0 {
		goto kc
	}
	lr = f7
kd:
	if lr != 0 {
		goto ke
	}
	f8 = f6
kf:
	Bk = m.G1
	if Bk == 0 {
		goto kg
	}
	lt = f8
	lu = dB
kh:
	lv = lt
	dC = lu
ki:
	Bn = m.G1
	if Bn == 0 {
		goto kj
	}
	bE = lv
kk:
	Bp = m.G1
	if base.B2i32(Bp == 0)|base.B2i32(dz == 1) != 0 {
		goto kl
	}
	f9 = bD
km:
	Bs = m.G1
	if Bs != 0 {
		goto kn
	}
	ga = f9 - bE
ko:
	Bt = m.G1
	if base.B2i32(Bt == 0)|base.B2i32(dz == 2) != 0 {
		goto kp
	}
z:
	BE = m.G1
	if BE == 1 {
		d = s
		e = D
		f = v
		g = aE
		h = dw
		i = t
		j = w
		k = bC
		l = z
		n = u
		o = x
		p = 31
		goto a
	}
	goto jZ
j2:
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 - 16
	A2 = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(A2)))
	A3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	A4 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	A6 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aF = A3
	ll = A6
	lm = A4
	ln = A5
	goto j3
A:
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = ge
	Bx = m.G2
	By = m.G2
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = Bz + 4
	BA = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(BA)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aF
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = gd
	BB = m.G2
	BC = m.G2
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = BD + 16
	goto z
j4:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 4
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	dz = Bd
	goto j5
j6:
	f4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if f4&8192 != 0 {
		goto z
	}
	dA = f4
	bD = base.B2i32(uint32(f4&532676608) < 12582912)
	f5 = 1
	goto j7
j8:
	if bD != 0 {
		lv = dA
		dC = f5
		goto ki
	}
	lo = 127
	lp = int32(uint32(dA)>>22) & lo
	f6 = lp
	dB = base.B2i32(lp != lo)
	goto j9
ka:
	lq = Bg
	goto kb
kc:
	lr = lq
	goto kd
ke:
	m.StepsLeft = b - 1
	Bi = Fn1919(m, aF)
	a = m.M
	b = m.StepsLeft
	Bj = m.G1
	if Bj == 1 {
		gb = f6
		gc = bD
		gd = dB
		ge = 0
		goto A
	}
	f8 = Bi
	goto kf
kg:
	m.StepsLeft = b - 1
	Bl = Fn1926(m, f8)
	a = m.M
	b = m.StepsLeft
	ls = Bl + 12
	Bm = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = ls
	lu = Bm
	goto kh
kj:
	Bo = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	bE = Bo
	goto kk
kl:
	m.StepsLeft = b - 1
	Bq = Fn5877(m, aF)
	a = m.M
	b = m.StepsLeft
	lw = 1
	Br = m.G1
	if Br == lw {
		gb = bE
		gc = bD
		gd = dC
		ge = lw
		goto A
	}
	f9 = Bq
	goto km
kn:
	ga = f9
	goto ko
kp:
	m.StepsLeft = b - 1
	Fn5875(m, aF, bE, ga, dC)
	a = m.M
	b = m.StepsLeft
	Bu = m.G1
	if Bu == 1 {
		gb = bE
		gc = ga
		gd = dC
		ge = 2
		goto A
	}
	goto z
j0:
	lx = aE
	goto j1
c6:
	ly = aV + 16
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if BI&32 != 0 {
		goto kq
	}
	lz = ly
kr:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	lA = t - D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = lA
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = lz
	bF = q + 8
	Y = lA
	goto c7
kq:
	BJ = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = BJ
	goto kr
c8:
	gf = 0
	BL = m.G1
	if BL == 2 {
		goto ks
	}
	E = aV
	gg = 2136
	gh = bF
	lB = gf
kt:
	BU = m.G1
	if BU == 2 {
		goto ku
	}
	bG = gf
kv:
	B1 = m.G1
	if B1 != 0 {
		goto kw
	}
	bH = base.B2i32(E == 0)
kx:
	B2 = m.G1
	B3 = m.G1
	if B3 != 0 {
		goto ky
	}
	if bH != 0 {
		aX = E
		bI = bH
		goto B
	}
	if E&3 != 0 {
		aX = E
		bI = bH
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if dF&2048 != 0 {
		aX = E
		bI = dF
		goto B
	}
	dG = dF
	lC = base.B2i32(dF&16415 != 16389)
kz:
	if lC != 0 {
		goto kA
	}
	lD = 1
kB:
	if lD != 0 {
		goto kC
	}
	aW = dG
kD:
	B8 = m.G1
	if B8 == 0 {
		goto kE
	}
kF:
	B9 = m.G1
	if base.B2i32(B9 == 0)|base.B2i32(bG == 1) != 0 {
		goto kG
	}
	gi = E
kH:
	Cc = m.G1
	if Cc == 0 {
		goto kI
	}
	aX = gi
	bI = aW
B:
	Cd = m.G1
	if base.B2i32(Cd == 0)|base.B2i32(bG == 2) != 0 {
		goto kJ
	}
kK:
	Cf = m.G1
	if Cf == 0 {
		goto kL
	}
	lH = aX
	lI = bI
kM:
	Cg = m.G1
	if Cg == 0 {
		goto kN
	}
	gj = lH
kO:
	Ci = m.G1
	if base.B2i32(Ci == 0)|base.B2i32(bG == 3) != 0 {
		goto kP
	}
kQ:
	Ck = m.G1
	if Ck == 0 {
		goto kR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Cu = m.G1
	if Cu == 1 {
		d = s
		e = D
		f = v
		g = aV
		h = bF
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 32
		goto a
	}
	lK = lJ
	goto c9
ks:
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO - 16
	BP = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(BP)))
	BQ = *(*int32)(unsafe.Add(a, uint32(dE)))
	BR = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	BS = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	BT = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	E = BQ
	gg = BR
	gh = BS
	lB = BT
	goto kt
l:
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = dJ
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp + 4
	Cq = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dH
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = dI
	Cr = m.G2
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cr))) = Ct + 16
	lJ = 0
	goto ad
ku:
	BV = m.G2
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BX - 4
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	bG = B0
	goto kv
kw:
	bH = lB
	goto kx
ky:
	dG = bH
	lC = gf
	goto kz
kA:
	lD = B2
	goto kB
kC:
	B4 = m.G1
	lE = 0
	if base.B2i32(B4 == lE)|base.B2i32(bG == lE) != 0 {
		goto kS
	}
kT:
	B6 = m.G1
	if B6 != 0 {
		goto kU
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(E)))
	lF = B7
kV:
	aW = lF
	goto kD
kS:
	m.StepsLeft = b - 1
	Fn5918(m, E)
	a = m.M
	b = m.StepsLeft
	B5 = m.G1
	if B5 == 1 {
		dH = E
		dI = dG
		dJ = 0
		goto l
	}
	goto kT
kU:
	lF = dG
	goto kV
kE:
	if aW&524288 != 0 {
		lH = E
		lI = aW
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW | 524288
	goto kF
kG:
	m.StepsLeft = b - 1
	Ca = Fn2502(m, gg, gh, 2315, E)
	a = m.M
	b = m.StepsLeft
	lG = 1
	Cb = m.G1
	if Cb == lG {
		dH = E
		dI = aW
		dJ = lG
		goto l
	}
	gi = Ca
	goto kH
kI:
	lJ = gi
	goto ad
kJ:
	m.StepsLeft = b - 1
	Fn2455(m, aX)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		dH = aX
		dI = bI
		dJ = 2
		goto l
	}
	goto kK
kL:
	base.Wasm_trap_unreachable()
	for {
	}
kN:
	Ch = *(*int32)(unsafe.Add(a, _consts[21]))
	gj = Ch
	goto kO
kP:
	m.StepsLeft = b - 1
	Fn2345(m, gj, 16845755, 0)
	a = m.M
	b = m.StepsLeft
	Cj = m.G1
	if Cj == 1 {
		dH = gj
		dI = lI
		dJ = 3
		goto l
	}
	goto kQ
kR:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dL < 0 {
		gE = s
		me = D
		gF = dL
		gG = bF
		gH = Y
		gI = z
		goto dO
	}
	aY = dL
	bJ = D | dL
	goto db
dc:
	if bJ != 0 {
		gk = D
		goto dg
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bK = Cx
	goto dd
de:
	m.StepsLeft = b - 1
	Fn5915(m, bK, 0)
	a = m.M
	b = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		d = s
		e = bK
		f = v
		g = aY
		h = bJ
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 33
		goto a
	}
	goto df
dh:
	CC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = gk + aY
	bL = CC
	goto di
dj:
	m.StepsLeft = b - 1
	Fn5915(m, bL, K)
	a = m.M
	b = m.StepsLeft
	CE = m.G1
	if CE == 1 {
		d = s
		e = K
		f = v
		g = aY
		h = bL
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 34
		goto a
	}
	goto dk
dl:
	CG = *(*int32)(unsafe.Add(a, uint32(q)))
	dM = base.B2i32(CG == 3145728)
	goto dm
dn:
	if dM != 0 {
		lO = dM
		dP = bL
		aZ = z
		goto dt
	}
	lL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lM = lL + 16
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+1)))
	if CI&32 != 0 {
		goto kW
	}
	gl = lM
kX:
	dN = K + gl
	dO = gl + z
	goto do
kW:
	CJ = *(*int32)(unsafe.Add(a, uint32(lM)))
	gl = CJ
	goto kX
dp:
	m.StepsLeft = b - 1
	CL = Fn5893(m, dO, dN, u, q)
	a = m.M
	b = m.StepsLeft
	CM = m.G1
	if CM == 1 {
		d = s
		e = K
		f = v
		g = dN
		h = dO
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 35
		goto a
	}
	gm = CL
	goto dq
dr:
	lN = z
	goto ds
du:
	CP = base.B2i32(K < t)
	if K < t {
		aG = s
		gP = K
		bN = CP
		a2 = dP
		a3 = Y
		a4 = aZ
		goto H
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = CQ
	goto dv
dw:
	dQ = 0
	CS = m.G1
	if CS == 2 {
		goto kY
	}
	U = av
	lP = dQ
	lQ = dQ
kZ:
	C0 = m.G1
	if C0 == 2 {
		goto k0
	}
	lR = dQ
k1:
	C7 = m.G1
	if C7 == 0 {
		goto k2
	}
	dR = lP
	gp = lQ
	lT = dQ
k3:
	C8 = m.G1
	if C8 == 0 {
		goto k4
	}
	gq = dR
	dS = gp
k5:
	C9 = m.G1
	if dS != 0 {
		goto k6
	}
	lW = 1
k7:
	gr = 0
	Da = m.G1
	if base.B2i32(Da == gr)|base.B2i32(lR == gr) != 0 {
		goto k8
	}
	lX = gr
k9:
	if lX != 0 {
		goto la
	}
	gs = gq
lb:
	Dd = m.G1
	if Dd == 0 {
		goto lc
	}
	lY = gs
	lZ = dS
ld:
	a0 = lY
	gt = lZ
le:
	Dh = m.G1
	if Dh == 0 {
		goto lf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Dv = m.G1
	if Dv == 1 {
		d = s
		e = K
		f = v
		g = av
		h = dP
		i = t
		j = w
		k = Y
		l = aZ
		n = u
		o = x
		p = 36
		goto a
	}
	a1 = bM
	goto dx
kY:
	CT = m.G2
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(CT))) = CV - 12
	CW = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(CW)))
	CX = *(*int32)(unsafe.Add(a, uint32(gn)))
	CY = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	U = CX
	lP = CY
	lQ = CZ
	goto kZ
lg:
	Dm = m.G2
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	*(*int32)(unsafe.Add(a, uint32(Dn))) = 0
	Do = m.G2
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Do))) = Dq + 4
	Dr = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = U
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = dS
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du + 12
	bM = 0
	goto f
k0:
	C1 = m.G2
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = C3 - 4
	C4 = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	lR = C6
	goto k1
k2:
	lS = *(*int32)(unsafe.Add(a, uint32(U)))
	dR = lS
	gp = -17
	lT = base.B2i32(uint32(lS&532676608) < 12582912)
	goto k3
k4:
	if lT != 0 {
		a0 = dR
		gt = gp
		goto le
	}
	lU = 127
	lV = int32(uint32(dR)>>22) & lU
	gq = lV
	dS = base.B2i32(lV != lU)
	goto k5
k6:
	lW = C9
	goto k7
k8:
	lX = lW
	goto k9
la:
	m.StepsLeft = b - 1
	Db = Fn1919(m, U)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		goto lg
	}
	gs = Db
	goto lb
lc:
	m.StepsLeft = b - 1
	De = Fn1926(m, gs)
	a = m.M
	b = m.StepsLeft
	Df = *(*int32)(unsafe.Add(a, uint32(De+12)))
	Dg = *(*int32)(unsafe.Add(a, uint32(U)))
	lY = Dg
	lZ = -16 - Df
	goto ld
lf:
	if a0&8192 == 0 {
		goto lh
	}
	if a0&1073745920 != 0 {
		goto li
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(U+20)))
	bM = Dl
	goto f
lh:
	if U == 0 {
		goto m
	}
	if U&3 != 0 {
		goto m
	}
	if a0&31 != 26 {
		goto m
	}
	if a0&118810 == 53274 {
		goto m
	}
	if a0&131072 != 0 {
		goto lj
	}
	l3 = 1610612736
lk:
	gu = l3
ll:
	l4 = 66584576
	if gu&l4 != l4 {
		goto lm
	}
	m.StepsLeft = b - 1
	Dj = Fn2810(m, U)
	a = m.M
	b = m.StepsLeft
	bM = Dj + gt
	goto f
m:
	Di = *(*int32)(unsafe.Add(a, uint32(U+8)))
	gu = Di
	goto ll
lj:
	l3 = 1879048193
	goto lk
lm:
	bM = gt + (int32(uint32(gu)>>17)&508 + 12)
	goto f
li:
	Dk = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bM = Dk
	goto f
dy:
	Dx = *(*int32)(unsafe.Add(a, uint32(av+12)))
	dT = base.B2i32(uint32(Dx+1024) <= uint32(a1))
	goto dz
dA:
	if dT != 0 {
		gy = a1
		gz = dT
		goto dE
	}
	l5 = 1024
	if uint32(a1) <= uint32(l5) {
		goto ln
	}
	dU = a1
lo:
	gw = 8388608
	Dz = base.B2i32(uint32(dU) < uint32(gw))
	if uint32(dU) < uint32(gw) {
		goto lp
	}
	l6 = gw
lq:
	dV = l6
	gx = Dz
	goto dB
ln:
	dU = l5
	goto lo
lp:
	l6 = dU
	goto lq
dC:
	m.StepsLeft = b - 1
	Fn5963(m, av, dV)
	a = m.M
	b = m.StepsLeft
	DB = m.G1
	if DB == 1 {
		d = s
		e = K
		f = v
		g = av
		h = dV
		i = t
		j = w
		k = gx
		l = aZ
		n = u
		o = x
		p = 37
		goto a
	}
	goto dD
dF:
	D = K
	kI = av
	aT = gy
	t = t + 1024
	aC = gz
	z = aZ
	goto cD
dH:
	gA = 0
	DE = m.G1
	if DE == 2 {
		goto lr
	}
	l8 = gA
	l9 = gA
ls:
	DL = m.G1
	if DL == 2 {
		goto lt
	}
	ma = gA
lu:
	DS = m.G1
	if DS == 0 {
		goto lv
	}
	gC = l8
	gD = l9
lw:
	DU = m.G1
	mc = 0
	if base.B2i32(DU == mc)|base.B2i32(ma == mc) != 0 {
		goto lx
	}
ly:
	DW = m.G1
	if DW == 0 {
		goto lz
	}
ae:
	D6 = m.G1
	if D6 == 1 {
		d = s
		e = dW
		f = v
		g = dX
		h = dY
		i = t
		j = w
		k = dZ
		l = d0
		n = u
		o = x
		p = 38
		goto a
	}
	goto dI
lr:
	DF = m.G2
	DG = m.G2
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	*(*int32)(unsafe.Add(a, uint32(DF))) = DH - 8
	DI = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(DI)))
	DJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	DK = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = DK
	l9 = DJ
	goto ls
lA:
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DY))) = 0
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 4
	D2 = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(md))) = gD
	*(*int32)(unsafe.Add(a, uint32(md)+4)) = gC
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 + 8
	goto ae
lt:
	DM = m.G2
	DN = m.G2
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(DM))) = DO - 4
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	ma = DR
	goto lu
lv:
	DT = m.G0
	gB = DT - 16
	m.G0 = gB
	mb = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = mb
	gC = mb
	gD = gB
	goto lw
lx:
	m.StepsLeft = b - 1
	Fn6440(m, gC)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		goto lA
	}
	goto ly
lz:
	m.G0 = gD + 16
	goto ae
dJ:
	D8 = *(*int32)(unsafe.Add(a, _consts[42]))
	d1 = D8
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn2345(m, d1, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	Ea = m.G1
	if Ea == 1 {
		d = d1
		e = dW
		f = v
		g = dX
		h = dY
		i = t
		j = w
		k = dZ
		l = d0
		n = u
		o = x
		p = 39
		goto a
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	Ed = *(*int32)(unsafe.Add(a, _consts[43]))
	Ee = *(*int32)(unsafe.Add(a, uint32(gE+24)))
	d2 = Ee
	d3 = Ed
	goto dQ
dR:
	Eg = m.G1
	if Eg == 2 {
		goto lB
	}
	d4 = 16882650
	gK = d3
	gL = d2
lC:
	Eo = m.G1
	if Eo == 2 {
		goto lD
	}
	gM = 0
lE:
	Ev = m.G1
	mf = 0
	if base.B2i32(Ev == mf)|base.B2i32(gM == mf) != 0 {
		goto lF
	}
	gN = d4
lG:
	Ey = m.G1
	if base.B2i32(Ey == 0)|base.B2i32(gM == 1) != 0 {
		goto lH
	}
lI:
	EA = m.G1
	if EA == 0 {
		goto lJ
	}
lK:
	EK = m.G1
	if EK == 1 {
		d = d2
		e = d3
		f = v
		g = gF
		h = gG
		i = t
		j = w
		k = gH
		l = gI
		n = u
		o = x
		p = 40
		goto a
	}
	goto dS
lB:
	Eh = m.G2
	Ei = m.G2
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ej - 12
	Ek = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(Ek)))
	El = *(*int32)(unsafe.Add(a, uint32(gJ)))
	Em = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	En = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	d4 = El
	gK = Em
	gL = En
	goto lC
af:
	EB = m.G2
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	*(*int32)(unsafe.Add(a, uint32(EC))) = mi
	ED = m.G2
	EE = m.G2
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = EF + 4
	EG = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = mh
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = gL
	EH = m.G2
	EI = m.G2
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = EJ + 12
	goto lK
lD:
	Ep = m.G2
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Ep))) = Er - 4
	Es = m.G2
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	gM = Eu
	goto lE
lF:
	m.StepsLeft = b - 1
	Ew = Fn2451(m, d4, gK, gL)
	a = m.M
	b = m.StepsLeft
	Ex = m.G1
	if Ex == 1 {
		mh = d4
		mi = 0
		goto af
	}
	gN = Ew
	goto lG
lH:
	m.StepsLeft = b - 1
	Fn2474(m, gN)
	a = m.M
	b = m.StepsLeft
	mg = 1
	Ez = m.G1
	if Ez == mg {
		mh = gN
		mi = mg
		goto af
	}
	goto lI
lJ:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	EN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = EN
	bO = base.B2i32(v != 2)
	goto dV
dW:
	mj = EO
	goto dX
dY:
	d5 = 0
	EQ = m.G1
	if EQ == 2 {
		goto lL
	}
	V = al
	mk = d5
	ml = d5
lM:
	EY = m.G1
	if EY == 2 {
		goto lN
	}
	mm = d5
lO:
	E5 = m.G1
	if E5 == 0 {
		goto lP
	}
	d6 = mk
	gR = ml
	mo = d5
lQ:
	E6 = m.G1
	if E6 == 0 {
		goto lR
	}
	gS = d6
	d7 = gR
lS:
	E7 = m.G1
	if d7 != 0 {
		goto lT
	}
	mr = 1
lU:
	gT = 0
	E8 = m.G1
	if base.B2i32(E8 == gT)|base.B2i32(mm == gT) != 0 {
		goto lV
	}
	ms = gT
lW:
	if ms != 0 {
		goto lX
	}
	gU = gS
lY:
	Fb = m.G1
	if Fb == 0 {
		goto lZ
	}
	mt = gU
	mu = d7
l0:
	a5 = mt
	gV = mu
l1:
	Ff = m.G1
	if Ff == 0 {
		goto l2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Ft = m.G1
	if Ft == 1 {
		d = aG
		e = al
		f = bO
		g = bN
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 41
		goto a
	}
	bQ = bP
	goto dZ
lL:
	ER = m.G2
	ES = m.G2
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	*(*int32)(unsafe.Add(a, uint32(ER))) = ET - 12
	EU = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(EU)))
	EV = *(*int32)(unsafe.Add(a, uint32(gQ)))
	EW = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	EX = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	V = EV
	mk = EW
	ml = EX
	goto lM
l3:
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = 0
	Fm = m.G2
	Fn = m.G2
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	*(*int32)(unsafe.Add(a, uint32(Fm))) = Fo + 4
	Fp = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(Fp)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = V
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(gX)+8)) = d7
	Fq = m.G2
	Fr = m.G2
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	*(*int32)(unsafe.Add(a, uint32(Fq))) = Fs + 12
	bP = 0
	goto g
lN:
	EZ = m.G2
	E0 = m.G2
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(EZ))) = E1 - 4
	E2 = m.G2
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	mm = E4
	goto lO
lP:
	mn = *(*int32)(unsafe.Add(a, uint32(V)))
	d6 = mn
	gR = -17
	mo = base.B2i32(uint32(mn&532676608) < 12582912)
	goto lQ
lR:
	if mo != 0 {
		a5 = d6
		gV = gR
		goto l1
	}
	mp = 127
	mq = int32(uint32(d6)>>22) & mp
	gS = mq
	d7 = base.B2i32(mq != mp)
	goto lS
lT:
	mr = E7
	goto lU
lV:
	ms = mr
	goto lW
lX:
	m.StepsLeft = b - 1
	E9 = Fn1919(m, V)
	a = m.M
	b = m.StepsLeft
	Fa = m.G1
	if Fa == 1 {
		goto l3
	}
	gU = E9
	goto lY
lZ:
	m.StepsLeft = b - 1
	Fc = Fn1926(m, gU)
	a = m.M
	b = m.StepsLeft
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc+12)))
	Fe = *(*int32)(unsafe.Add(a, uint32(V)))
	mt = Fe
	mu = -16 - Fd
	goto l0
l2:
	if a5&8192 == 0 {
		goto l4
	}
	if a5&1073745920 != 0 {
		goto l5
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(V+20)))
	bP = Fj
	goto g
l4:
	if V == 0 {
		goto n
	}
	if V&3 != 0 {
		goto n
	}
	if a5&31 != 26 {
		goto n
	}
	if a5&118810 == 53274 {
		goto n
	}
	if a5&131072 != 0 {
		goto l6
	}
	mv = 1610612736
l7:
	gW = mv
l8:
	mw = 66584576
	if gW&mw != mw {
		goto l9
	}
	m.StepsLeft = b - 1
	Fh = Fn2810(m, V)
	a = m.M
	b = m.StepsLeft
	bP = Fh + gV
	goto g
n:
	Fg = *(*int32)(unsafe.Add(a, uint32(V+8)))
	gW = Fg
	goto l8
l6:
	mv = 1879048193
	goto l7
l9:
	bP = gV + (int32(uint32(gW)>>17)&508 + 12)
	goto g
l5:
	Fi = *(*int32)(unsafe.Add(a, uint32(V+12)))
	bP = Fi
	goto g
d0:
	gY = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if uint32(bQ-gY) < 4097 {
		am = al
		d9 = bQ
		gZ = gY
		goto I
	}
	d8 = gY
	goto d1
d2:
	m.StepsLeft = b - 1
	Fw = Fn5882(m, al, d8)
	a = m.M
	b = m.StepsLeft
	Fx = m.G1
	if Fx == 1 {
		d = aG
		e = al
		f = bQ
		g = d8
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 42
		goto a
	}
	mx = Fw
	goto d3
d4:
	Fz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	my = Fz
	goto d5
d6:
	FB = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	bR = FB
	goto d7
d8:
	mz = FC
	goto d9
ea:
	FD = m.G1
	if base.B2i32(FD == 0)|base.B2i32(c == 43) != 0 {
		goto ma
	}
	mJ = bR
mb:
	g6 = mJ
	goto eb
ma:
	g0 = 0
	FE = m.G1
	if FE == 2 {
		goto mc
	}
	mB = g0
	mC = g0
md:
	FL = m.G1
	if FL == 2 {
		goto me
	}
	mD = g0
mf:
	FS = m.G1
	if FS == 0 {
		goto mg
	}
	ea = mC
mh:
	FU = m.G1
	if FU == 0 {
		goto mi
	}
	g3 = mB
	eb = ea
mj:
	FX = m.G1
	mF = 0
	if base.B2i32(FX == mF)|base.B2i32(mD == mF) != 0 {
		goto mk
	}
	g4 = g3
ml:
	F0 = m.G1
	if F0 == 0 {
		goto mm
	}
	mH = eb
mn:
	ec = mH
C:
	F3 = m.G1
	if F3 == 0 {
		goto mo
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Gd = m.G1
	if Gd == 1 {
		d = aG
		e = am
		f = d9
		g = bR
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 43
		goto a
	}
	mJ = g5
	goto mb
mc:
	FF = m.G2
	FG = m.G2
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	*(*int32)(unsafe.Add(a, uint32(FF))) = FH - 8
	FI = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(FI)))
	FJ = *(*int32)(unsafe.Add(a, uint32(mA)))
	FK = *(*int32)(unsafe.Add(a, uint32(mA)+4))
	mB = FK
	mC = FJ
	goto md
mp:
	F4 = m.G2
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	*(*int32)(unsafe.Add(a, uint32(F5))) = 0
	F6 = m.G2
	F7 = m.G2
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = F8 + 4
	F9 = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = eb
	*(*int32)(unsafe.Add(a, uint32(mI)+4)) = g3
	Ga = m.G2
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = Gc + 8
	g5 = 0
	goto D
me:
	FM = m.G2
	FN = m.G2
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FO - 4
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	mD = FR
	goto mf
mg:
	FT = *(*int32)(unsafe.Add(a, _consts[38]))
	ea = FT
	goto mh
mi:
	if ea != 0 {
		ec = ea
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[39]))
	if !(0 <= g1) {
		g3 = g1
		eb = 0
		goto mj
	}
	mE = g1 & 16777215
	FV = *(*int32)(unsafe.Add(a, _consts[40]))
	if mE < FV {
		goto mq
	}
	g2 = 0
mr:
	*(*int32)(unsafe.Add(a, _consts[38])) = g2
	g5 = g2
	goto D
mq:
	FW = *(*int32)(unsafe.Add(a, uint32(mE<<4)+uint32(_consts[41])))
	g2 = FW
	goto mr
mk:
	m.StepsLeft = b - 1
	FY = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	FZ = m.G1
	if FZ == 1 {
		goto mp
	}
	g4 = FY
	goto ml
mm:
	if g4 < 0 {
		ec = eb
		goto C
	}
	mG = g4 & 16777215
	F1 = *(*int32)(unsafe.Add(a, _consts[40]))
	if F1 <= mG {
		ec = 0
		goto C
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(mG<<4)+uint32(_consts[41])))
	mH = F2
	goto mn
mo:
	g5 = ec
	goto D
ec:
	Gf = m.G1
	if Gf == 2 {
		goto ms
	}
	bS = am
	bT = g6
mt:
	Gm = m.G1
	if Gm == 2 {
		goto mu
	}
	g7 = 0
mv:
	Gt = m.G1
	if bT != 0 {
		goto mw
	}
	mL = 1
mx:
	if mL != 0 {
		goto my
	}
	g8 = bS
mz:
	Gy = m.G1
	if Gy == 0 {
		goto mA
	}
	g9 = bT
mB:
	GA = m.G1
	if base.B2i32(GA == 0)|base.B2i32(g7 == 1) != 0 {
		goto mC
	}
mD:
	GD = m.G1
	if GD == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	GN = m.G1
	if GN == 1 {
		d = aG
		e = am
		f = d9
		g = g6
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 44
		goto a
	}
	goto ed
ms:
	Gg = m.G2
	Gh = m.G2
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	*(*int32)(unsafe.Add(a, uint32(Gg))) = Gi - 8
	Gj = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(Gj)))
	Gk = *(*int32)(unsafe.Add(a, uint32(mK)))
	Gl = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	bS = Gk
	bT = Gl
	goto mt
ag:
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = mS
	GG = m.G2
	GH = m.G2
	GI = *(*int32)(unsafe.Add(a, uint32(GH)))
	*(*int32)(unsafe.Add(a, uint32(GG))) = GI + 4
	GJ = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(GJ)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mQ
	*(*int32)(unsafe.Add(a, uint32(mT)+4)) = mR
	GK = m.G2
	GL = m.G2
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	*(*int32)(unsafe.Add(a, uint32(GK))) = GM + 8
	goto E
mu:
	Gn = m.G2
	Go = m.G2
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)))
	*(*int32)(unsafe.Add(a, uint32(Gn))) = Gp - 4
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	g7 = Gs
	goto mv
mw:
	mL = Gt
	goto mx
my:
	Gu = m.G1
	mM = 0
	if base.B2i32(Gu == mM)|base.B2i32(g7 == mM) != 0 {
		goto mE
	}
	mO = bS
mF:
	Gx = m.G1
	if Gx == 0 {
		goto E
	}
	g8 = mO
	goto mz
mE:
	mN = 0
	m.StepsLeft = b - 1
	Gv = Fn1948(m, bS, mN)
	a = m.M
	b = m.StepsLeft
	Gw = m.G1
	if Gw == 1 {
		mQ = bS
		mR = bT
		mS = mN
		goto ag
	}
	mO = Gv
	goto mF
mA:
	Gz = *(*int32)(unsafe.Add(a, uint32(bT+68)))
	g9 = Gz & 16777215
	goto mB
mC:
	m.StepsLeft = b - 1
	GB = Fn1948(m, g8, g9)
	a = m.M
	b = m.StepsLeft
	mP = 1
	GC = m.G1
	if GC == mP {
		mQ = g8
		mR = g9
		mS = mP
		goto ag
	}
	goto mD
ee:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	GP = *(*int32)(unsafe.Add(a, uint32(q)))
	GQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = GP | GQ&-3145729
	GR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mU = GR
	goto ef
eg:
	m.G0 = q + 32
	m.StepsLeft = b
	return mV
}
func Fn4849(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, jK, jL, jM, jN, jO, F, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, c, fV, aZ, a0, K, P, a1, fW, at, I, au int32
	var x, av, w, j3, j4, j5, j6, j7, j8, j9, g, ka, kb, fX, bN, C int32
	var kc, fY, fZ, kd, f0, f1, bO, bP, d5, ke, a2, f2, d6, d7, d8, kf int32
	var f3, kg, kh, f4, f5, ki, f6, f7, kj, bQ, f8, bR, f9, d9, ea, ga int32
	var bS, gb, kk, bT, eb, bU, d, e, z, f, kl, ec, km, gc, kn, ko int32
	var kp, gd, kq, aw, bV, bW, kr, ks, ge, kt, Q, ku, kv, bX, kw, ed int32
	var gf, ee, kx, ef, ky, kz, kA, kB, kC, gg, kD, kE, gh, gi, kF, kG int32
	var kH, kI, kJ, kK, kL, gj, kM, kN, gk, kO, bY, bZ, kP, kQ, gl, b0 int32
	var kR, gm, kS, kT, gn, eg, kU, kV, kW, kX, kY, kZ, k0, gp, k1, k2 int32
	var k3, gq, k4, X, k5, k6, gr, k7, gs, ax, b1, k8, b2, k9, la, b3 int32
	var a3, a4, lb, lc, ld, b4, le, gt, lf, gu, gv, ay, b5, b6, b7, gw int32
	var lg, gx, b8, b9, ca, cb, cc, lh, li, lj, eh, ei, T, ej, ah, G int32
	var lk, gy, cd, al, a5, ll, ce, lm, az, ln, cf, gz, gA, gB, gC, gD int32
	var a6, Y, a7, ek, lo, cg, lp, el, em, gE, gF, en, aA, lq, eo, lr int32
	var ls, lt, lu, lv, gG, lw, lx, gH, gI, ly, lz, lA, lB, lC, lD, lE int32
	var gJ, lF, lG, gK, lH, ch, ci, lI, lJ, gL, cj, lK, gM, lL, lM, gN int32
	var ep, lN, lO, lP, lQ, lR, lS, lT, gO, lU, lV, lW, gP, lX, Z, lY int32
	var lZ, gQ, l1, gR, aB, ck, l2, cl, l3, l4, cm, a8, a9, l5, l6, l7 int32
	var cn, l8, gS, l9, gT, gU, aC, co, cp, cq, gV, ma, gW, eq, er, aD int32
	var cr, cs, mb, am, an, mc, ai, md, gX, gY, gZ, es, et, eu, ev, ew int32
	var me, ba, bb, aj, R, L, mf, g0, g1, mg, mh, aE, ct, mi, g2, mj int32
	var mk, ml, mm, mn, g3, mo, mp, cu, g4, mq, mr, ms, mt, mu, mv, mw int32
	var ex, mx, my, bc, mz, g5, mA, g6, mB, mC, ey, mD, ez, mE, mF, g7 int32
	var mG, g8, mH, g9, ha, mI, mJ, mK, mL, mM, mN, hb, mO, mP, mQ, hc int32
	var mR, ao, mS, mT, mU, cv, mV, mW, hd, mX, cw, U, mY, eA, he, eB int32
	var mZ, eC, m0, m1, m2, m3, m4, hf, m5, m6, hg, hh, m7, m8, m9, na int32
	var nb, nc, nd, hi, ne, nf, hj, ng, cx, cy, nh, ni, hk, cz, nj, hl int32
	var nk, nl, hm, eD, nm, nn, no, np, nq, nr, ns, hn, nt, nu, nv, ho int32
	var nw, aa, nx, ny, hp, nz, hq, aF, cA, nA, cB, nB, nC, cC, bd, be int32
	var nD, nE, nF, cD, nG, hr, nH, hs, ht, aG, cE, cF, cG, hu, nI, hv int32
	var eE, cH, cI, cJ, cK, nJ, hw, nK, eF, hx, ap, cL, eG, nL, cM, hy int32
	var nM, aH, ab, hz, hA, hB, nN, hC, aI, bf, bg, bh, nO, N, cN, eH int32
	var bi, aJ, nP, hD, eI, nQ, eJ, nR, nS, nT, nU, nV, hE, nW, nX, hF int32
	var hG, nY, nZ, n0, n1, n2, n3, n4, hH, n5, n6, hI, n7, cO, cP, n8 int32
	var n9, hJ, cQ, oa, hK, ob, oc, hL, eK, od, oe, of, og, oh, oi, oj int32
	var hM, ok, ol, om, hN, on, ac, oo, op, oq, or, hO, aK, cR, os, cS int32
	var ot, ou, cT, bj, bk, ov, ow, ox, cU, oy, hP, oz, hQ, hR, cV, aL int32
	var cW, cX, oA, hS, hT, hU, hV, eL, bl, aM, aq, cY, oB, hW, oC, cZ int32
	var V, oD, eM, hX, eN, oE, eO, oF, oG, oH, oI, oJ, hY, oK, oL, hZ int32
	var h0, oM, oN, oO, oP, oQ, oR, oS, h1, oT, oU, h2, oV, c0, c1, oW int32
	var oX, h3, c2, oY, h4, oZ, o0, h5, eP, o1, o2, o3, o4, o5, o6, o7 int32
	var h6, o8, o9, pa, h7, pb, ad, pc, pd, h8, pe, h9, aN, c3, pf, c4 int32
	var pg, ph, c5, bm, bn, pi, pj, pk, c6, pl, ia, pm, ib, ic, aO, c7 int32
	var c8, c9, id, pn, ie, eQ, eR, eS, eT, da, po, ig, pp, ih, ii, aP int32
	var aQ, aR, aS, aT, pq, ij, db, eU, aU, dc, dd, eV, pr, ps, pt, pu int32
	var de, df, B, bo, pv, ik, pw, il, im, px, py, dg, eW, pz, dh, eX int32
	var pA, pB, pC, pD, pE, pF, pG, pH, eY, pI, pJ, pK, pL, pM, pN, pO int32
	var in, pP, pQ, di, pR, io, pS, ip, iq, pT, pU, pV, pW, pX, pY, pZ int32
	var p0, ir, p1, p2, p3, p4, p5, is, p6, it, dj, dk, A, p7, D, eZ int32
	var e0, dl, bp, bq, e1, p8, iu, p9, qa, qb, qc, qd, e2, qe, qf, qg int32
	var e3, dm, iv, qh, dn, qi, qj, qk, ql, qm, qn, qo, qp, iw, ix, qq int32
	var qr, do, qs, iy, qt, iz, e4, qu, qv, qw, qx, qy, qz, e5, qA, qB int32
	var qC, iA, qD, y, qE, e6, e7, qF, dp, e8, J, qG, iB, iC, S, iD int32
	var ak, qH, iE, br, dq, qI, qJ, dr, qK, e9, qL, qM, qN, qO, qP, ds int32
	var qQ, qR, qS, qT, fa, dt, iF, iG, qU, qV, qW, qX, qY, qZ, q0, iH int32
	var q1, q2, fb, fc, du, q3, iI, q4, q5, iJ, q6, q7, iK, q8, q9, ra int32
	var rb, rc, rd, dv, re, rf, rg, iL, rh, ar, ri, iM, dw, rj, fd, rk int32
	var rl, rm, rn, ro, iN, rp, rq, W, dx, rr, rs, rt, ru, rv, rw, rx int32
	var iO, ry, iP, fe, iQ, rz, rA, dy, rB, ff, rC, iR, rD, rE, iS, as int32
	var rF, rG, rH, rI, rJ, rK, rL, iT, rM, rN, rO, iU, rP, dz, rQ, iV int32
	var rR, rS, rT, rU, rV, fg, rW, rX, rY, fh, dA, iW, rZ, dB, r0, r1 int32
	var r2, r3, r4, r5, r6, r7, iX, iY, r8, r9, dC, sa, iZ, sb, i0, fi int32
	var sc, sd, se, sf, sg, sh, fj, si, sj, sk, i1, sl, O, sm, sn, dD int32
	var i2, so, dE, dF, sp, sq, sr, dG, ss, i3, i4, dH, bs, bt, st, fk int32
	var fl, i5, i6, i7, i8, i9, ja, su, sv, jb, jc, dI, aV, dJ, sw, jd int32
	var je, sx, dK, ae, sy, fm, fn, jf, jg, fo, aW, sz, fp, sA, sB, sC int32
	var sD, sE, jh, sF, sG, ji, jj, sH, sI, sJ, sK, sL, sM, sN, jk, sO int32
	var sP, jl, sQ, dL, dM, sR, sS, jm, dN, sT, jn, sU, sV, jo, fq, sW int32
	var sX, sY, sZ, s0, s1, s2, jp, s3, s4, s5, jq, s6, af, s7, s8, jr int32
	var s9, js, aX, dO, ta, dP, tb, tc, dQ, bu, bv, td, te, tf, dR, tg int32
	var jt, th, ju, jv, aY, dS, dT, dU, jw, ti, jx, fr, dV, dW, dX, dY int32
	var tj, fs, ft, jy, jz, tk, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, tl, tm, tn, fu, dZ, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, to, jA, bI, fF, fG, d0, fH, d1, bJ, d2, d3, fI, fJ, fK, tp int32
	var fL, fM, tq, tr, jB, ag, jC, bK, ts, fN, fO, fP, jD, bL, d4, tt int32
	var jE, fQ, tu, jF, jG, fR, fS, fT, fU, jH, tv, jI, tw, tx, jJ, bM int32
	var ty, h, i, j, k, l, n, o, p, q, r, s, t, u, v, tz int32
	var tA, tB, tC, tD, tE, H, tF, tG, tH int32
	E = 0
	jK = m.G1
	if jK == 2 {
		goto ai
	}
	c = l0
	fV = E
	aZ = E
	a0 = E
	K = E
	P = E
	a1 = E
	fW = E
	at = E
	I = E
	au = E
	x = E
	av = E
	w = E
aj:
	j3 = m.G1
	if j3 == 2 {
		goto ak
	}
	g = E
al:
	ka = m.G1
	if ka == 0 {
		goto am
	}
	bN = fV
	C = fW
an:
	kc = m.G1
	if kc == 0 {
		goto ao
	}
	bO = bN
	bP = aZ
	d5 = a0
ap:
	ke = m.G1
	if ke == 0 {
		goto aq
	}
	d7 = d5
	d8 = a1
ar:
	kf = m.G1
	f3 = 0
	if base.B2i32(kf == f3)|base.B2i32(g == f3) != 0 {
		goto as
	}
at:
	kh = m.G1
	if kh == 0 {
		goto au
	}
	f4 = d7
	f5 = d8
av:
	ki = m.G1
	if ki == 0 {
		goto aw
	}
	bT = bO
	eb = bP
	bU = f4
	d = f5
	e = at
	z = au
	f = av
ax:
	kl = m.G1
	if kl == 0 {
		goto ay
	}
	aw = bT
	bV = eb
	bW = bU
az:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(g == 1) != 0 {
		goto aA
	}
	Q = bW
aB:
	ku = m.G1
	if ku == 0 {
		goto aC
	}
	bX = bV
aD:
	kw = m.G1
	if kw == 0 {
		goto aE
	}
	ee = bX
aF:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(g == 2) != 0 {
		goto aG
	}
	X = P
aH:
	k5 = m.G1
	if k5 == 0 {
		goto aI
	}
	ax = ee
	b1 = K
aJ:
	k8 = m.G1
	if k8 == 0 {
		goto aK
	}
	b3 = b1
	a3 = X
	a4 = I
aL:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(g == 3) != 0 {
		goto aM
	}
	b4 = b3
aN:
	le = m.G1
	if le == 0 {
		goto aO
	}
	gu = ax
	gv = b4
aP:
	ay = gu
	b5 = gv
	b6 = a3
	b7 = a4
i:
	if ay != 0 {
		goto aQ
	}
	gw = Q + 16
aR:
	lg = m.G1
	if lg != 0 {
		goto aS
	}
	gx = gw
aT:
	b8 = ay
	b9 = b5
	ca = b6
	cb = b7
	cc = gx
u:
	lh = m.G1
	if lh == 0 {
		goto aU
	}
	eh = aw
	ei = b8
	T = cc
	ej = b9
	ah = ca
	G = cb
v:
	lk = m.G1
	if lk == 0 {
		goto aV
	}
	cd = eh
	al = ei
	a5 = ej
aW:
	ll = m.G1
	if ll == 0 {
		goto aX
	}
	ce = cd
aY:
	lm = m.G1
	if lm == 0 {
		goto aZ
	}
	gB = ce
	gC = a5
a0:
	gD = gB
	a6 = al
	Y = T
	a7 = gC
	ek = ah
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = m.G1
	if lo != 0 {
		goto a2
	}
	cg = base.B2i32(a6&65536 == 0)
a3:
	lp = m.G1
	if lp == 0 {
		goto a4
	}
	en = cg
	aA = ek
a5:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(g == 4) != 0 {
		goto a6
	}
	Z = a6
a7:
	lY = m.G1
	if lY == 0 {
		goto a8
	}
	aB = en
	ck = a7
a9:
	l2 = m.G1
	if l2 == 0 {
		goto ba
	}
	cm = Z
	a8 = ck
	a9 = aA
bb:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(g == 5) != 0 {
		goto bc
	}
	cn = cm
bd:
	l8 = m.G1
	if l8 == 0 {
		goto be
	}
	gT = aB
	gU = cn
bf:
	aC = gT
	co = gU
	cp = a8
	cq = a9
j:
	if aC != 0 {
		goto bg
	}
	gV = Y + 16
bh:
	ma = m.G1
	if ma != 0 {
		goto bi
	}
	gW = gV
bj:
	eq = aC
	er = co
	aD = cp
	cr = cq
	cs = gW
w:
	mb = m.G1
	if mb == 0 {
		goto bk
	}
	es = eq
	et = er
	eu = cs
	ev = aD
	ew = cr
bl:
	me = m.G1
	if me == 0 {
		db = es
		eU = et
		aU = eu
		dc = ev
		dd = ew
		eV = G
		goto x
	}
	ba = es
	bb = et
	aj = eu
	R = ev
	L = ew
d:
	mf = m.G1
	if mf == 0 {
		goto bm
	}
	aE = ba
	ct = bb
bn:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(g == 6) != 0 {
		goto bo
	}
	ao = ct
bp:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(g == 7) != 0 {
		goto bq
	}
	cv = aj
br:
	mV = m.G1
	if mV == 0 {
		goto bs
	}
	cw = aE
	U = cv
bt:
	mY = m.G1
	if mY == 0 {
		goto bu
	}
	eB = cw
bv:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(g == 8) != 0 {
		goto bw
	}
	aa = ao
bx:
	nx = m.G1
	if nx == 0 {
		goto by
	}
	aF = eB
	cA = R
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	cC = aa
	bd = cA
	be = L
bB:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(g == 9) != 0 {
		goto bC
	}
	cD = cC
bD:
	nG = m.G1
	if nG == 0 {
		goto bE
	}
	hs = aF
	ht = cD
bF:
	aG = hs
	cE = ht
	cF = bd
	cG = be
k:
	if aG != 0 {
		goto bG
	}
	hu = U + 16
bH:
	nI = m.G1
	if nI != 0 {
		goto bI
	}
	hv = hu
bJ:
	eE = aG
	cH = cE
	cI = cF
	cJ = cG
	cK = hv
y:
	nJ = m.G1
	if nJ == 0 {
		goto bK
	}
	eF = eE
	hx = cH
	ap = cK
	cL = cI
	eG = cJ
bL:
	nL = m.G1
	if nL == 0 {
		goto bM
	}
	N = eF
	cN = hx
	eH = ap
	bi = cL
	aJ = eG
bN:
	nP = m.G1
	if nP == 0 {
		goto bO
	}
	eI = eH
bP:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(g == 10) != 0 {
		goto bQ
	}
	ac = cN
bR:
	oo = m.G1
	if oo == 0 {
		goto bS
	}
	aK = eI
	cR = bi
bT:
	os = m.G1
	if os == 0 {
		goto bU
	}
	cT = ac
	bj = cR
	bk = aJ
bV:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(g == 11) != 0 {
		goto bW
	}
	cU = cT
bX:
	oy = m.G1
	if oy == 0 {
		goto bY
	}
	hQ = cU
	hR = aK
bZ:
	cV = hQ
	aL = hR
	cW = bj
	cX = bk
l:
	oA = m.G1
	if oA != 0 {
		goto b0
	}
	hS = N + 16
	if aL != 0 {
		goto b1
	}
	hT = hS
b2:
	hU = hS
	hV = hT
b3:
	eL = hU
	bl = cV
	aM = cW
	aq = cX
	cY = hV
z:
	oB = m.G1
	if oB == 0 {
		goto b4
	}
	cZ = eL
	V = cY
b5:
	oD = m.G1
	if oD == 0 {
		goto b6
	}
	eN = cZ
b7:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(g == 12) != 0 {
		goto b8
	}
	ad = bl
b9:
	pc = m.G1
	if pc == 0 {
		goto ca
	}
	aN = eN
	c3 = aM
cb:
	pf = m.G1
	if pf == 0 {
		goto cc
	}
	c5 = ad
	bm = c3
	bn = aq
cd:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(g == 13) != 0 {
		goto ce
	}
	c6 = c5
cf:
	pl = m.G1
	if pl == 0 {
		goto cg
	}
	ib = aN
	ic = c6
ch:
	aO = ib
	c7 = ic
	c8 = bm
	c9 = bn
m:
	if aO != 0 {
		goto ci
	}
	id = V + 16
cj:
	pn = m.G1
	if pn != 0 {
		goto ck
	}
	ie = id
cl:
	eQ = aO
	eR = c7
	eS = c8
	eT = c9
	da = ie
A:
	po = m.G1
	if po == 0 {
		goto cm
	}
	ih = eQ
	ii = da
cn:
	aP = ih
	aQ = eR
	aR = ii
	aS = eS
	aT = eT
c:
	pq = m.G1
	if pq != 0 {
		goto co
	}
	ij = d
cp:
	db = ij
	eU = aQ
	aU = aR
	dc = aS
	dd = aT
	eV = G
x:
	pr = m.G1
	if pr == 0 {
		goto cq
	}
	de = db
	df = eU
	B = eV
	bo = x
cr:
	pv = m.G1
	if pv == 0 {
		goto cs
	}
	dh = de
	eX = df
ct:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(g == 14) != 0 {
		goto cu
	}
	it = bo
cv:
	dj = dh
	dk = eX
	A = it
n:
	p7 = m.G1
	if p7 != 0 {
		goto cw
	}
	D = 2
cx:
	eZ = dj
	e0 = dk
	dl = aU
	bp = dc
	bq = dd
	e1 = w
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(g == 15) != 0 {
		goto cz
	}
	y = e0
cA:
	qE = m.G1
	if qE == 0 {
		goto cB
	}
	dp = eZ
	e8 = dl
	J = e1
cC:
	qG = m.G1
	if qG == 0 {
		goto cD
	}
	iB = e8
cE:
	iC = dp
	S = iB
	iD = bp
	ak = bq
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qH = m.G1
	if qH == 0 {
		goto cG
	}
	br = iC
	dq = iD
cH:
	qI = m.G1
	if qI == 0 {
		goto cI
	}
	dr = dq
cJ:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(g == 16) != 0 {
		goto cK
	}
	ar = br
cL:
	ri = m.G1
	if ri == 0 {
		goto cM
	}
	dw = dr
cN:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(g == 17) != 0 {
		goto cO
	}
	dz = ar
cP:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(g == 18) != 0 {
		goto cQ
	}
	O = dz
cR:
	sm = m.G1
	if sm == 0 {
		goto cS
	}
	dE = dw
	dF = ak
cT:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(g == 19) != 0 {
		goto cU
	}
	dG = dF
cV:
	ss = m.G1
	if ss == 0 {
		goto cW
	}
	i4 = dG
cX:
	dH = O
	bs = dE
	bt = i4
o:
	st = m.G1
	if st == 0 {
		goto cY
	}
	i5 = dH
	i6 = S
cZ:
	i7 = i5
	i8 = i6
	i9 = bs
	ja = bt
c0:
	su = m.G1
	if su == 0 {
		goto c1
	}
	jb = i8
c2:
	jc = i7
	dI = jb
	aV = i9
	dJ = ja
c3:
	sw = m.G1
	if sw == 0 {
		goto c4
	}
	dK = jc
	ae = dI
c5:
	sy = m.G1
	if sy == 0 {
		goto c6
	}
	fo = dK
	aW = dJ
c7:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(g == 20) != 0 {
		goto c8
	}
	af = y
c9:
	s7 = m.G1
	if s7 == 0 {
		goto da
	}
	aX = fo
	dO = aV
db:
	ta = m.G1
	if ta == 0 {
		goto dc
	}
	dQ = af
	bu = dO
	bv = aW
dd:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(g == 21) != 0 {
		goto de
	}
	dR = dQ
df:
	tg = m.G1
	if tg == 0 {
		goto dg
	}
	ju = aX
	jv = dR
dh:
	aY = ju
	dS = jv
	dT = bu
	dU = bv
p:
	if aY != 0 {
		goto di
	}
	jw = ae + 16
dj:
	ti = m.G1
	if ti != 0 {
		goto dk
	}
	jx = jw
dl:
	fr = aY
	dV = dS
	dW = dT
	dX = dU
	dY = jx
B:
	tj = m.G1
	if tj == 0 {
		goto dm
	}
	jy = fr
	jz = dY
dn:
	tk = m.G1
	if tk == 0 {
		bM = D
		goto e
	}
	bw = jy
	bx = dV
	by = jz
	bz = dW
	bA = dX
	bB = d
	bC = e
	bD = B
	bE = D
	bF = A
	bG = f
	bH = J
q:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(g == 22) != 0 {
		goto do
	}
dp:
	tn = m.G1
	if tn == 0 {
		goto dq
	}
	fu = bw
	dZ = bx
	fv = by
	fw = bz
	fx = bA
	fy = bB
	fz = bC
	fA = bD
	fB = bE
	fC = bF
	fD = bG
	fE = bH
C:
	to = m.G1
	if to != 0 {
		goto dr
	}
	jA = dZ
ds:
	bI = fu
	fF = dZ
	fG = fv
	d0 = jA
	fH = fx
	d1 = fy
	bJ = fz
	d2 = fA
	d3 = fB
	fI = fC
	fJ = fD
	fK = fE
D:
	tp = m.G1
	if tp == 0 {
		goto dt
	}
	fR = c
	fS = fF
	fT = fG
	fU = fH
	jH = d1
du:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(g == 23) != 0 {
		goto dv
	}
	jJ = d3
dw:
	bM = jJ
e:
	ty = m.G1
	if ty == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 56
	jO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(F)))
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	jT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	jU = *(*int32)(unsafe.Add(a, uint32(F)+24))
	jV = *(*int32)(unsafe.Add(a, uint32(F)+28))
	jW = *(*int32)(unsafe.Add(a, uint32(F)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(F)+36))
	jY = *(*int32)(unsafe.Add(a, uint32(F)+40))
	jZ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	j0 = *(*int32)(unsafe.Add(a, uint32(F)+48))
	j1 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	j2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = jP
	fV = jQ
	aZ = j2
	a0 = jR
	K = jS
	P = jT
	a1 = jU
	fW = jV
	at = jW
	I = jX
	au = jY
	x = jZ
	av = j0
	w = j1
	goto aj
a:
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = v
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + 4
	tE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = u
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 56
	m.StepsLeft = b
	return 0
ak:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	g = j9
	goto al
am:
	kb = m.G0
	fX = kb - 16
	m.G0 = fX
	bN = base.B2i32(c == 0)
	C = fX
	goto an
ao:
	if bN != 0 {
		bw = bN
		bx = aZ
		by = a0
		bz = K
		bA = P
		bB = a1
		bC = at
		bD = I
		bE = au
		bF = x
		bG = av
		bH = w
		goto q
	}
	fY = c & 3
	if fY != 0 {
		bw = fY
		bx = aZ
		by = a0
		bz = K
		bA = P
		bB = a1
		bC = at
		bD = I
		bE = au
		bF = x
		bG = av
		bH = w
		goto q
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	kd = base.B2i32(fZ&31 != 12)
	if fZ&31 != 12 {
		bw = kd
		bx = aZ
		by = a0
		bz = K
		bA = P
		bB = a1
		bC = at
		bD = I
		bE = au
		bF = x
		bG = av
		bH = w
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f1 = f0 & -2
	bO = f0
	bP = f1
	d5 = f1
	goto ap
aq:
	a2 = d5
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = base.B2i32(a2 == 17997600)
	if a2 == 17997600 {
		f4 = a2
		f5 = f2
		goto av
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if d6 != 0 {
		a2 = d6
		goto dy
	}
	d7 = d6
	d8 = f2
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2371(m, bP, 17997600)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		h = c
		i = bO
		j = bP
		k = d7
		l = K
		n = P
		o = d8
		p = at
		q = I
		r = au
		s = x
		t = av
		u = w
		v = 0
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	f6 = c + 20
	f7 = 2
	if bO&1 == 0 {
		goto dz
	}
	bQ = f6
dA:
	f8 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	if f8 == 0 {
		bM = f7
		goto e
	}
	bR = 0
	f9 = 16
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ+f9)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+f9)))
	if ea == bR {
		bS = bR
		goto r
	}
	if ea&3 != 0 {
		bS = bR
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ga&31 != 3 {
		bS = bR
		goto r
	}
	bS = int32(uint32(ga&8192) >> 13)
r:
	gb = *(*int32)(unsafe.Add(a, uint32(d9+8)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	bT = base.B2i32(kk&15 != 6)
	eb = d9
	bU = f8
	d = gb
	e = bQ
	z = f7
	f = bS
	goto ax
dz:
	kj = *(*int32)(unsafe.Add(a, uint32(f6)))
	bQ = kj
	goto dA
ay:
	if bT != 0 {
		eh = bT
		ei = eb
		T = bU
		ej = K
		ah = P
		G = I
		goto v
	}
	ec = e + 16
	km = *(*int32)(unsafe.Add(a, uint32(ec)))
	gc = *(*int32)(unsafe.Add(a, uint32(km+4)))
	kn = base.B2i32(gc == 0)
	if gc == 0 {
		eh = ec
		ei = kn
		T = bU
		ej = K
		ah = P
		G = I
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ec)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko+4)))
	gd = *(*int32)(unsafe.Add(a, uint32(d+8)))
	kq = *(*int32)(unsafe.Add(a, uint32(gd+16)))
	aw = gd
	bV = kq
	bW = kp
	goto az
aA:
	m.StepsLeft = b - 1
	ks = Fn6980(m, bW, bV)
	a = m.M
	b = m.StepsLeft
	ge = 1
	kt = m.G1
	if kt == ge {
		h = c
		i = aw
		j = bV
		k = bW
		l = K
		n = P
		o = d
		p = e
		q = I
		r = z
		s = x
		t = f
		u = w
		v = ge
		goto a
	}
	Q = ks
	goto aB
aC:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	bX = base.B2i32(kv&1 == 0)
	goto aD
aE:
	if bX == 0 {
		goto dB
	}
	gf = bX
dC:
	b8 = gf
	b9 = K
	ca = P
	cb = I
	cc = Q + 16
	goto u
dD:
	ee = ed
	goto aF
dB:
	ed = *(*int32)(unsafe.Add(a, uint32(Q+96)))
	if ed != 0 {
		goto dD
	}
	gf = ed
	goto dC
aG:
	ef = 0
	ky = m.G1
	if ky == 2 {
		goto dE
	}
	gh = ef
	gi = ef
dF:
	kF = m.G1
	if kF == 2 {
		goto dG
	}
	gj = ef
dH:
	kM = m.G1
	if kM == 0 {
		goto dI
	}
	bY = gh
	bZ = gi
dJ:
	kP = m.G1
	if kP == 0 {
		goto dK
	}
	b0 = bY
dL:
	kR = m.G1
	gm = 0
	if base.B2i32(kR == gm)|base.B2i32(gj == gm) != 0 {
		goto dM
	}
	gn = b0
dN:
	eg = gn
E:
	kU = m.G1
	if kU == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k4 = m.G1
	if k4 == 1 {
		h = c
		i = aw
		j = ee
		k = Q
		l = K
		n = P
		o = d
		p = e
		q = I
		r = z
		s = x
		t = f
		u = w
		v = 2
		goto a
	}
	X = gq
	goto aH
dE:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 8
	kC = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(gg)))
	kE = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	gh = kD
	gi = kE
	goto dF
dP:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = 0
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = b0
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = bZ
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 8
	gq = 0
	goto F
dG:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	gj = kL
	goto dH
dI:
	kN = m.G0
	gk = kN - 16
	m.G0 = gk
	kO = *(*int32)(unsafe.Add(a, _consts[44]))
	bY = kO
	bZ = gk
	goto dJ
dK:
	if bY == 0 {
		goto dQ
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[45]))
	if kQ == 0 {
		eg = bY
		goto E
	}
	gl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gl
	b0 = gl
	goto dL
dQ:
	eg = 18637072
	goto E
dM:
	m.StepsLeft = b - 1
	kS = Fn7216(m, b0)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		goto dP
	}
	gn = kS
	goto dN
dO:
	m.G0 = bZ + 16
	gq = eg
	goto F
aI:
	if X == 0 {
		goto G
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+72))))
	if k6 != 0 {
		goto G
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(X+73))))
	if gr == 0 {
		b8 = gr
		b9 = K
		ca = X
		cb = I
		cc = Q + 16
		goto u
	}
G:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	gs = 0
	ax = gs
	b1 = base.B2i32(k7&1 == gs)
	goto aJ
aK:
	if b1 != 0 {
		ay = ax
		b5 = b1
		b6 = X
		b7 = I
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q+96)))
	k9 = base.B2i32(b2 == 0)
	if b2 == 0 {
		ay = ax
		b5 = k9
		b6 = X
		b7 = b2
		goto i
	}
	la = *(*int32)(unsafe.Add(a, uint32(X)))
	b3 = la
	a3 = C + 12
	a4 = b2
	goto aL
aM:
	m.StepsLeft = b - 1
	lc = Fn5818(m, a4, b3, a3)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		h = c
		i = aw
		j = ax
		k = Q
		l = b3
		n = a3
		o = d
		p = e
		q = a4
		r = z
		s = x
		t = f
		u = w
		v = 3
		goto a
	}
	b4 = lc
	goto aN
aO:
	gt = base.B2i32(b4 == 0)
	if b4 == 0 {
		ay = ax
		b5 = gt
		b6 = a3
		b7 = a4
		goto i
	}
	lf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gu = lf
	gv = gt
	goto aP
aQ:
	gw = ay
	goto aR
aS:
	gx = Q
	goto aT
aU:
	li = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	lj = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	db = li
	eU = b8
	aU = lj
	dc = b9
	dd = ca
	eV = cb
	goto x
aV:
	gy = *(*int32)(unsafe.Add(a, uint32(T)))
	cd = gy & 31
	al = gy
	a5 = base.B2i32(f == 0)
	goto aW
aX:
	if a5 != 0 {
		eF = cd
		hx = al
		ap = T
		cL = a5
		eG = ah
		goto bL
	}
	ce = base.B2i32(cd != 28)
	goto aY
aZ:
	if ce != 0 {
		ba = ce
		bb = al
		aj = T
		R = a5
		L = ah
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(T+4)))
	ln = base.B2i32(az == 0)
	if az == 0 {
		ba = az
		bb = al
		aj = T
		R = ln
		L = ah
		goto d
	}
	cf = az & 3
	if cf != 0 {
		ba = az
		bb = al
		aj = T
		R = cf
		L = ah
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(az)))
	gA = base.B2i32(gz&8223 != 8195)
	if gz&8223 != 8195 {
		ba = gA
		bb = al
		aj = T
		R = cf
		L = ah
		goto d
	}
	gB = gA
	gC = cf
	goto a0
a2:
	cg = gD
	goto a3
a4:
	if cg == 0 {
		goto dR
	}
	gE = cg
	gF = ek
dS:
	eq = gE
	er = a6
	aD = a7
	cr = gF
	cs = Y + 16
	goto w
dT:
	en = em
	aA = el
	goto a5
dR:
	el = Y + 96
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em != 0 {
		goto dT
	}
	gE = em
	gF = el
	goto dS
a6:
	eo = 0
	lr = m.G1
	if lr == 2 {
		goto dU
	}
	gH = eo
	gI = eo
dV:
	ly = m.G1
	if ly == 2 {
		goto dW
	}
	gJ = eo
dX:
	lF = m.G1
	if lF == 0 {
		goto dY
	}
	ch = gH
	ci = gI
dZ:
	lI = m.G1
	if lI == 0 {
		goto d0
	}
	cj = ch
d1:
	lK = m.G1
	gM = 0
	if base.B2i32(lK == gM)|base.B2i32(gJ == gM) != 0 {
		goto d2
	}
	gN = cj
d3:
	ep = gN
H:
	lN = m.G1
	if lN == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	lX = m.G1
	if lX == 1 {
		h = c
		i = en
		j = a6
		k = Y
		l = a7
		n = aA
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 4
		goto a
	}
	Z = gP
	goto a7
dU:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 8
	lv = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(gG)))
	lx = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	gH = lw
	gI = lx
	goto dV
d5:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = 0
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cj
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = ci
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 8
	gP = 0
	goto I
dW:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	gJ = lE
	goto dX
dY:
	lG = m.G0
	gK = lG - 16
	m.G0 = gK
	lH = *(*int32)(unsafe.Add(a, _consts[44]))
	ch = lH
	ci = gK
	goto dZ
d0:
	if ch == 0 {
		goto d6
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[45]))
	if lJ == 0 {
		ep = ch
		goto H
	}
	gL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = gL
	cj = gL
	goto d1
d6:
	ep = 18637072
	goto H
d2:
	m.StepsLeft = b - 1
	lL = Fn7216(m, cj)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		goto d5
	}
	gN = lL
	goto d3
d4:
	m.G0 = ci + 16
	gP = ep
	goto I
a8:
	if Z == 0 {
		goto J
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+72))))
	if lZ != 0 {
		goto J
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+73))))
	if gQ == 0 {
		eq = gQ
		er = Z
		aD = a7
		cr = aA
		cs = Y + 16
		goto w
	}
J:
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	gR = 0
	aB = gR
	ck = base.B2i32(l1&1 == gR)
	goto a9
ba:
	if ck != 0 {
		aC = aB
		co = Z
		cp = ck
		cq = aA
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	l3 = base.B2i32(cl == 0)
	if cl == 0 {
		aC = aB
		co = Z
		cp = l3
		cq = cl
		goto j
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	cm = l4
	a8 = C + 12
	a9 = cl
	goto bb
bc:
	m.StepsLeft = b - 1
	l6 = Fn5818(m, a9, cm, a8)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		h = c
		i = aB
		j = cm
		k = Y
		l = a8
		n = a9
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 5
		goto a
	}
	cn = l6
	goto bd
be:
	gS = base.B2i32(cn == 0)
	if cn == 0 {
		aC = aB
		co = gS
		cp = a8
		cq = a9
		goto j
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gT = l9
	gU = gS
	goto bf
bg:
	gV = aC
	goto bh
bi:
	gW = Y
	goto bj
bk:
	am = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	mc = base.B2i32(an&31 != 28)
	if an&31 != 28 {
		aP = mc
		aQ = an
		aR = am
		aS = aD
		aT = cr
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(am+4)))
	md = base.B2i32(ai == 0)
	if ai == 0 {
		aP = md
		aQ = an
		aR = am
		aS = aD
		aT = ai
		goto c
	}
	gX = ai & 3
	if gX != 0 {
		aP = gX
		aQ = an
		aR = am
		aS = aD
		aT = ai
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	gZ = base.B2i32(gY&8223 == 8195)
	if gY&8223 == 8195 {
		gD = d
		a6 = an
		Y = am
		a7 = gZ
		ek = ai
		goto a1
	}
	es = d
	et = an
	eu = am
	ev = gZ
	ew = ai
	goto bl
bm:
	g0 = 16
	g1 = e + g0
	mg = *(*int32)(unsafe.Add(a, uint32(g1)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+g0)))
	aE = g1
	ct = mh
	goto bn
bo:
	g2 = 0
	mj = m.G1
	if mj == 2 {
		goto d7
	}
	cu = ct
	g4 = g2
d8:
	mq = m.G1
	if mq == 2 {
		goto d9
	}
	ex = g2
ea:
	mx = m.G1
	if mx == 0 {
		goto eb
	}
	bc = g4
ec:
	mz = m.G1
	if bc != 0 {
		goto ed
	}
	g5 = 1
ee:
	if g5 != 0 {
		goto ef
	}
	ez = bc
eg:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(ex == 1) != 0 {
		goto eh
	}
	g8 = cu
ei:
	mH = m.G1
	if mH == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mR = m.G1
	if mR == 1 {
		h = c
		i = aE
		j = ct
		k = aj
		l = R
		n = L
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 6
		goto a
	}
	ao = hc
	goto bp
d7:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 8
	mn = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(g3)))
	mp = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	cu = mo
	g4 = mp
	goto d8
L:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = ha
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = cu
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = g9
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 8
	hc = 0
	goto K
d9:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	ex = mw
	goto ea
eb:
	my = *(*int32)(unsafe.Add(a, _consts[46]))
	bc = my
	goto ec
ed:
	g5 = mz
	goto ee
ef:
	mA = m.G1
	g6 = 0
	if base.B2i32(mA == g6)|base.B2i32(ex == g6) != 0 {
		goto ek
	}
	ey = bc
el:
	mD = m.G1
	if mD == 0 {
		goto em
	}
en:
	ez = ey
	goto eg
ek:
	m.StepsLeft = b - 1
	mB = Fn6292(m, 16889898, 17)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		g9 = bc
		ha = 0
		goto L
	}
	ey = mB
	goto el
em:
	*(*int32)(unsafe.Add(a, _consts[46])) = ey
	goto en
eh:
	m.StepsLeft = b - 1
	mF = Fn6840(m, cu, ez)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	mG = m.G1
	if mG == g7 {
		g9 = ez
		ha = g7
		goto L
	}
	g8 = mF
	goto ei
ej:
	hc = g8
	goto K
bq:
	m.StepsLeft = b - 1
	mT = Fn4863(m, aj, ao)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		h = c
		i = aE
		j = ao
		k = aj
		l = R
		n = L
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 7
		goto a
	}
	cv = mT
	goto br
bs:
	if cv != 0 {
		aP = aE
		aQ = ao
		aR = cv
		aS = R
		aT = L
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aE)))
	hd = *(*int32)(unsafe.Add(a, uint32(mW+16)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+2)))
	cw = base.B2i32(mX&1 == 0)
	U = hd
	goto bt
bu:
	if cw == 0 {
		goto eo
	}
	he = cw
ep:
	eE = he
	cH = ao
	cI = R
	cJ = L
	cK = U + 16
	goto y
eq:
	eB = eA
	goto bv
eo:
	eA = *(*int32)(unsafe.Add(a, uint32(U+96)))
	if eA != 0 {
		goto eq
	}
	he = eA
	goto ep
bw:
	eC = 0
	m0 = m.G1
	if m0 == 2 {
		goto er
	}
	hg = eC
	hh = eC
es:
	m7 = m.G1
	if m7 == 2 {
		goto et
	}
	hi = eC
eu:
	ne = m.G1
	if ne == 0 {
		goto ev
	}
	cx = hg
	cy = hh
ew:
	nh = m.G1
	if nh == 0 {
		goto ex
	}
	cz = cx
ey:
	nj = m.G1
	hl = 0
	if base.B2i32(nj == hl)|base.B2i32(hi == hl) != 0 {
		goto ez
	}
	hm = cz
eA:
	eD = hm
M:
	nm = m.G1
	if nm == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	nw = m.G1
	if nw == 1 {
		h = c
		i = eB
		j = ao
		k = U
		l = R
		n = L
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 8
		goto a
	}
	aa = ho
	goto bx
er:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 8
	m4 = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(hf)))
	m6 = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	hg = m5
	hh = m6
	goto es
eC:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = cz
	*(*int32)(unsafe.Add(a, uint32(hn)+4)) = cy
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 8
	ho = 0
	goto N
et:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	hi = nd
	goto eu
ev:
	nf = m.G0
	hj = nf - 16
	m.G0 = hj
	ng = *(*int32)(unsafe.Add(a, _consts[44]))
	cx = ng
	cy = hj
	goto ew
ex:
	if cx == 0 {
		goto eD
	}
	ni = *(*int32)(unsafe.Add(a, _consts[45]))
	if ni == 0 {
		eD = cx
		goto M
	}
	hk = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = hk
	cz = hk
	goto ey
eD:
	eD = 18637072
	goto M
ez:
	m.StepsLeft = b - 1
	nk = Fn7216(m, cz)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		goto eC
	}
	hm = nk
	goto eA
eB:
	m.G0 = cy + 16
	ho = eD
	goto N
by:
	if aa == 0 {
		goto O
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(aa+72))))
	if ny != 0 {
		goto O
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(aa+73))))
	if hp == 0 {
		eE = hp
		cH = aa
		cI = R
		cJ = L
		cK = U + 16
		goto y
	}
O:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	hq = 0
	aF = hq
	cA = base.B2i32(nz&1 == hq)
	goto bz
bA:
	if cA != 0 {
		aG = aF
		cE = aa
		cF = cA
		cG = L
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(U+96)))
	nB = base.B2i32(cB == 0)
	if cB == 0 {
		aG = aF
		cE = aa
		cF = nB
		cG = cB
		goto k
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aa)))
	cC = nC
	bd = C + 12
	be = cB
	goto bB
bC:
	m.StepsLeft = b - 1
	nE = Fn5818(m, be, cC, bd)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		h = c
		i = aF
		j = cC
		k = U
		l = bd
		n = be
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 9
		goto a
	}
	cD = nE
	goto bD
bE:
	hr = base.B2i32(cD == 0)
	if cD == 0 {
		aG = aF
		cE = hr
		cF = bd
		cG = be
		goto k
	}
	nH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hs = nH
	ht = hr
	goto bF
bG:
	hu = aG
	goto bH
bI:
	hv = U
	goto bJ
bK:
	hw = cK + 4
	nK = *(*int32)(unsafe.Add(a, uint32(hw)))
	aP = hw
	aQ = cH
	aR = nK
	aS = cI
	aT = cJ
	goto c
bM:
	if eF != 28 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if cM == 0 {
		goto s
	}
	if cM&3 != 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cM)))
	nM = base.B2i32(hy&8223 == 8195)
	if hy&8223 == 8195 {
		aI = cM
		bf = nM
		bg = cL
		bh = eG
		goto f
	}
s:
	aH = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if ab == 0 {
		goto eE
	}
	hz = ab & 3
	if hz != 0 {
		aI = ap
		bf = ab
		bg = hz
		bh = aH
		goto f
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ab)))
	hB = base.B2i32(hA&31 != 2)
	if hA&31 != 2 {
		aI = ap
		bf = ab
		bg = hB
		bh = aH
		goto f
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if ab == nN {
		goto eF
	}
	hC = ab
eG:
	aI = hC
	bf = ab
	bg = hB
	bh = aH
f:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	N = aI
	cN = bf
	eH = base.B2i32(nO&1 == 0)
	bi = bg
	aJ = bh
	goto bN
eE:
	aI = ap
	bf = ab
	bg = cL
	bh = aH
	goto f
eF:
	hC = ap
	goto eG
bO:
	if eH == 0 {
		goto eH
	}
eI:
	eL = N
	bl = cN
	aM = bi
	aq = aJ
	cY = N + 16
	goto z
eJ:
	eI = hD
	goto bP
eH:
	hD = *(*int32)(unsafe.Add(a, uint32(N+96)))
	if hD != 0 {
		goto eJ
	}
	goto eI
bQ:
	eJ = 0
	nR = m.G1
	if nR == 2 {
		goto eK
	}
	hF = eJ
	hG = eJ
eL:
	nY = m.G1
	if nY == 2 {
		goto eM
	}
	hH = eJ
eN:
	n5 = m.G1
	if n5 == 0 {
		goto eO
	}
	cO = hF
	cP = hG
eP:
	n8 = m.G1
	if n8 == 0 {
		goto eQ
	}
	cQ = cO
eR:
	oa = m.G1
	hK = 0
	if base.B2i32(oa == hK)|base.B2i32(hH == hK) != 0 {
		goto eS
	}
	hL = cQ
eT:
	eK = hL
P:
	od = m.G1
	if od == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	on = m.G1
	if on == 1 {
		h = c
		i = N
		j = cN
		k = eI
		l = bi
		n = aJ
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 10
		goto a
	}
	ac = hN
	goto bR
eK:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 8
	nV = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(hE)))
	nX = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	hF = nW
	hG = nX
	goto eL
eV:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = cP
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 8
	hN = 0
	goto Q
eM:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	hH = n4
	goto eN
eO:
	n6 = m.G0
	hI = n6 - 16
	m.G0 = hI
	n7 = *(*int32)(unsafe.Add(a, _consts[44]))
	cO = n7
	cP = hI
	goto eP
eQ:
	if cO == 0 {
		goto eW
	}
	n9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if n9 == 0 {
		eK = cO
		goto P
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = hJ
	cQ = hJ
	goto eR
eW:
	eK = 18637072
	goto P
eS:
	m.StepsLeft = b - 1
	ob = Fn7216(m, cQ)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		goto eV
	}
	hL = ob
	goto eT
eU:
	m.G0 = cP + 16
	hN = eK
	goto Q
bS:
	if ac == 0 {
		goto R
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if op != 0 {
		goto R
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if oq == 0 {
		eL = N
		bl = ac
		aM = bi
		aq = aJ
		cY = N + 16
		goto z
	}
R:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	hO = 0
	aK = hO
	cR = base.B2i32(or&1 == hO)
	goto bT
bU:
	if cR != 0 {
		cV = ac
		aL = aK
		cW = cR
		cX = aJ
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N+96)))
	ot = base.B2i32(cS == 0)
	if cS == 0 {
		cV = ac
		aL = aK
		cW = ot
		cX = cS
		goto l
	}
	ou = *(*int32)(unsafe.Add(a, uint32(ac)))
	cT = ou
	bj = C + 12
	bk = cS
	goto bV
bW:
	m.StepsLeft = b - 1
	ow = Fn5818(m, bk, cT, bj)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		h = c
		i = N
		j = cT
		k = aK
		l = bj
		n = bk
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 11
		goto a
	}
	cU = ow
	goto bX
bY:
	hP = base.B2i32(cU == 0)
	if cU == 0 {
		cV = hP
		aL = aK
		cW = bj
		cX = bk
		goto l
	}
	oz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hQ = hP
	hR = oz
	goto bZ
b0:
	hU = N
	hV = aL
	goto b3
b1:
	hT = aL
	goto b2
b4:
	hW = *(*int32)(unsafe.Add(a, uint32(cY+44)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+2)))
	cZ = base.B2i32(oC&1 == 0)
	V = hW
	goto b5
b6:
	if cZ == 0 {
		goto eX
	}
	hX = cZ
eY:
	eQ = hX
	eR = bl
	eS = aM
	eT = aq
	da = V + 16
	goto A
eZ:
	eN = eM
	goto b7
eX:
	eM = *(*int32)(unsafe.Add(a, uint32(V+96)))
	if eM != 0 {
		goto eZ
	}
	hX = eM
	goto eY
b8:
	eO = 0
	oF = m.G1
	if oF == 2 {
		goto e0
	}
	hZ = eO
	h0 = eO
e1:
	oM = m.G1
	if oM == 2 {
		goto e2
	}
	h1 = eO
e3:
	oT = m.G1
	if oT == 0 {
		goto e4
	}
	c0 = hZ
	c1 = h0
e5:
	oW = m.G1
	if oW == 0 {
		goto e6
	}
	c2 = c0
e7:
	oY = m.G1
	h4 = 0
	if base.B2i32(oY == h4)|base.B2i32(h1 == h4) != 0 {
		goto e8
	}
	h5 = c2
e9:
	eP = h5
S:
	o1 = m.G1
	if o1 == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	pb = m.G1
	if pb == 1 {
		h = c
		i = eN
		j = bl
		k = V
		l = aM
		n = aq
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 12
		goto a
	}
	ad = h7
	goto b9
e0:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 8
	oJ = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(hY)))
	oL = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	hZ = oK
	h0 = oL
	goto e1
fb:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = 0
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = c2
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = c1
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 8
	h7 = 0
	goto T
e2:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 4
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	h1 = oS
	goto e3
e4:
	oU = m.G0
	h2 = oU - 16
	m.G0 = h2
	oV = *(*int32)(unsafe.Add(a, _consts[44]))
	c0 = oV
	c1 = h2
	goto e5
e6:
	if c0 == 0 {
		goto fc
	}
	oX = *(*int32)(unsafe.Add(a, _consts[45]))
	if oX == 0 {
		eP = c0
		goto S
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = h3
	c2 = h3
	goto e7
fc:
	eP = 18637072
	goto S
e8:
	m.StepsLeft = b - 1
	oZ = Fn7216(m, c2)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		goto fb
	}
	h5 = oZ
	goto e9
fa:
	m.G0 = c1 + 16
	h7 = eP
	goto T
ca:
	if ad == 0 {
		goto U
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ad+72))))
	if pd != 0 {
		goto U
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+73))))
	if h8 == 0 {
		eQ = h8
		eR = ad
		eS = aM
		eT = aq
		da = V + 16
		goto A
	}
U:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	h9 = 0
	aN = h9
	c3 = base.B2i32(pe&1 == h9)
	goto cb
cc:
	if c3 != 0 {
		aO = aN
		c7 = ad
		c8 = c3
		c9 = aq
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V+96)))
	pg = base.B2i32(c4 == 0)
	if c4 == 0 {
		aO = aN
		c7 = ad
		c8 = pg
		c9 = c4
		goto m
	}
	ph = *(*int32)(unsafe.Add(a, uint32(ad)))
	c5 = ph
	bm = C + 12
	bn = c4
	goto cd
ce:
	m.StepsLeft = b - 1
	pj = Fn5818(m, bn, c5, bm)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		h = c
		i = aN
		j = c5
		k = V
		l = bm
		n = bn
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 13
		goto a
	}
	c6 = pj
	goto cf
cg:
	ia = base.B2i32(c6 == 0)
	if c6 == 0 {
		aO = aN
		c7 = ia
		c8 = bm
		c9 = bn
		goto m
	}
	pm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ib = pm
	ic = ia
	goto ch
ci:
	id = aO
	goto cj
ck:
	ie = V
	goto cl
cm:
	ig = da + 4
	pp = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = ig
	ii = pp
	goto cn
co:
	ij = aP
	goto cp
cq:
	ps = base.B2i32(aU == 0)
	if aU == 0 {
		bM = z
		goto e
	}
	pt = *(*int32)(unsafe.Add(a, uint32(db+32)))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	de = pu & 15
	df = ps
	B = pt
	bo = 0
	goto cr
cs:
	switch de {
	case 0:
		goto fd
	default:
		dj = de
		dk = df
		A = bo
		goto n
	case 4:
	}
	il = *(*int32)(unsafe.Add(a, uint32(d+8)))
	im = il + 20
	px = int32(*(*uint8)(unsafe.Add(a, uint32(il+16))))
	if px&1 == 0 {
		goto fe
	}
	dg = im
ff:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if eW != 0 {
		dj = dg
		dk = eW
		A = bo
		goto n
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	dh = pz
	eX = eW
	goto ct
fd:
	ik = d + 12
	pw = *(*int32)(unsafe.Add(a, uint32(ik)))
	dj = ik
	dk = df
	A = pw
	goto n
fe:
	py = *(*int32)(unsafe.Add(a, uint32(im)))
	dg = py
	goto ff
cu:
	pB = m.G1
	if pB == 2 {
		goto fg
	}
	eY = dh
fh:
	pI = m.G1
	if pI == 2 {
		goto fi
	}
	in = 0
fj:
	pP = m.G1
	if pP == 0 {
		goto fk
	}
	di = eY
fl:
	pR = m.G1
	if di != 0 {
		goto fm
	}
	io = 1
fn:
	if io != 0 {
		goto fo
	}
fp:
	pV = m.G1
	if pV == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	p6 = m.G1
	if p6 == 1 {
		h = c
		i = dh
		j = eX
		k = aU
		l = dc
		n = dd
		o = d
		p = e
		q = B
		r = z
		s = bo
		t = f
		u = w
		v = 14
		goto a
	}
	it = is
	goto cv
fg:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	eY = pH
	goto fh
fr:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = iq
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	ir = 4
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + ir
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = di
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + ir
	is = 0
	goto V
fi:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	in = pO
	goto fj
fk:
	m.StepsLeft = b - 1
	pQ = Fn6960(m, eY)
	a = m.M
	b = m.StepsLeft
	di = pQ
	goto fl
fm:
	io = pR
	goto fn
fo:
	pS = m.G1
	ip = 0
	if base.B2i32(pS == ip)|base.B2i32(in == ip) != 0 {
		goto fs
	}
ft:
	pU = m.G1
	if pU == 0 {
		goto fu
	}
	goto fp
fs:
	iq = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16864058, iq)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto fr
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	is = di
	goto V
cw:
	D = z
	goto cx
cz:
	iu = 0
	p9 = m.G1
	if p9 == 2 {
		goto fv
	}
	e3 = dl
	dm = B
	iv = iu
fw:
	qh = m.G1
	if qh != 0 {
		goto fx
	}
	dn = 0
fy:
	qi = m.G1
	qj = m.G1
	if qj == 2 {
		goto fz
	}
	iw = iu
fA:
	if base.B2i32(qi == 0)|base.B2i32(iw == 0) != 0 {
		goto fB
	}
	do = dm
fC:
	qs = m.G1
	if qs == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	qD = m.G1
	if qD == 1 {
		h = c
		i = eZ
		j = e0
		k = dl
		l = bp
		n = bq
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = e1
		v = 15
		goto a
	}
	y = iA
	goto cA
fE:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = ix
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e3
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = dn
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 12
	iA = 0
	goto W
fv:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 12
	qd = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(e2)))
	qf = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = qe
	dm = qf
	iv = qg
	goto fw
fx:
	dn = iv
	goto fy
fz:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 4
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	iw = qp
	goto fA
fB:
	ix = 0
	m.StepsLeft = b - 1
	qq = Fn6971(m, e3, dm, ix)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		goto fE
	}
	do = qq
	goto fC
fD:
	if do == 0 {
		e4 = dn
		goto X
	}
	iy = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if iy == 0 {
		e4 = dn
		goto X
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if qt&15 != 7 {
		goto fF
	}
	iz = 0
fG:
	e4 = iz
X:
	iA = e4
	goto W
fF:
	iz = do
	goto fG
cB:
	if y == 0 {
		bM = D
		goto e
	}
	e6 = y + 8
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if qF&15 == 11 {
		dp = base.B2i32(A == 0)
		e8 = e7
		J = e6
		goto cC
	}
	fu = y
	dZ = y
	fv = e7
	fw = bp
	fx = bq
	fy = d
	fz = e
	fA = B
	fB = D
	fC = A
	fD = f
	fE = e6
	goto C
cD:
	if dp != 0 {
		jc = dp
		dI = e8
		aV = bp
		dJ = bq
		goto c3
	}
	iB = A
	goto cE
cG:
	iE = *(*int32)(unsafe.Add(a, uint32(S+4)))
	br = iE
	dq = base.B2i32(iE == 2)
	goto cH
cI:
	if dq != 0 {
		dH = br
		bs = dq
		bt = ak
		goto o
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	dr = qJ
	goto cJ
cK:
	e9 = 0
	qL = m.G1
	if qL == 2 {
		goto fH
	}
	fa = br
	dt = dr
	iF = e9
	iG = e9
fI:
	qU = m.G1
	if qU == 2 {
		goto fJ
	}
	iH = e9
fK:
	q1 = m.G1
	if q1 == 0 {
		goto fL
	}
	fc = iF
	du = iG
fM:
	q3 = m.G1
	iI = 0
	if base.B2i32(q3 == iI)|base.B2i32(iH == iI) != 0 {
		goto fN
	}
	iJ = dt
fO:
	q6 = m.G1
	if q6 == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	rh = m.G1
	if rh == 1 {
		h = c
		i = br
		j = y
		k = S
		l = dr
		n = ak
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 16
		goto a
	}
	ar = iL
	goto cL
fH:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 16
	qP = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	qR = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	fa = qQ
	dt = qR
	iF = qT
	iG = qS
	goto fI
fQ:
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = 0
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 4
	rd = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = fa
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = fc
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 16
	iL = 0
	goto Y
fJ:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 4
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	iH = q0
	goto fK
fL:
	q2 = m.G0
	fb = q2 - 16
	m.G0 = fb
	fc = fb + 12
	du = fb
	goto fM
fN:
	m.StepsLeft = b - 1
	q4 = Fn3111(m, fa, dt, fc)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		goto fQ
	}
	iJ = q4
	goto fO
fP:
	q7 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	m.G0 = du + 16
	if iJ != 0 {
		goto fR
	}
	iK = 2
fS:
	iL = iK
	goto Y
fR:
	iK = q7
	goto fS
cM:
	iM = base.B2i32(ar == 2)
	if ar == 2 {
		dH = ar
		bs = iM
		bt = ak
		goto o
	}
	dw = iM
	goto cN
cO:
	fd = 0
	rk = m.G1
	if rk == 2 {
		goto fT
	}
	W = ar
	dx = y
fU:
	rr = m.G1
	if rr == 2 {
		goto fV
	}
	iO = fd
fW:
	ry = m.G1
	if ry == 0 {
		goto fX
	}
	fe = fd
	iQ = fd
fY:
	rz = m.G1
	if rz == 0 {
		goto fZ
	}
	ff = dx
f0:
	rC = m.G1
	iR = 0
	if base.B2i32(rC == iR)|base.B2i32(iO == iR) != 0 {
		goto f1
	}
	iS = W
f2:
	as = iS
b:
	rF = m.G1
	if rF == 0 {
		iU = as
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	rP = m.G1
	if rP == 1 {
		h = c
		i = ar
		j = y
		k = S
		l = dw
		n = ak
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 17
		goto a
	}
	dz = iU
	goto cP
fT:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 8
	ro = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(iN)))
	rq = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	W = rp
	dx = rq
	goto fU
f3:
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = 0
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK + 4
	rL = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = W
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = ff
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 8
	iU = 0
	goto Z
fV:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 4
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	iO = rx
	goto fW
fX:
	iP = *(*int32)(unsafe.Add(a, uint32(dx+16)))
	fe = iP
	iQ = base.B2i32(iP == 0)
	goto fY
fZ:
	if iQ != 0 {
		as = W
		goto b
	}
	if fe&3 != 0 {
		as = W
		goto b
	}
	rA = *(*int32)(unsafe.Add(a, uint32(fe)))
	if rA&31 != 3 {
		as = W
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	if dy == 0 {
		as = W
		goto b
	}
	if dy&3 != 0 {
		as = W
		goto b
	}
	rB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if rB&31 != 28 {
		as = W
		goto b
	}
	ff = dy
	goto f0
f1:
	m.StepsLeft = b - 1
	rD = Fn6984(m, W, ff)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		goto f3
	}
	iS = rD
	goto f2
cQ:
	iV = 0
	rR = m.G1
	if rR == 2 {
		goto f4
	}
	fh = dz
	dA = B
	iW = iV
f5:
	rZ = m.G1
	if rZ != 0 {
		goto f6
	}
	dB = 0
f7:
	r0 = m.G1
	r1 = m.G1
	if r1 == 2 {
		goto f8
	}
	iX = iV
f9:
	if base.B2i32(r0 == 0)|base.B2i32(iX == 0) != 0 {
		goto ga
	}
	dC = dA
gb:
	sa = m.G1
	if sa == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	sl = m.G1
	if sl == 1 {
		h = c
		i = dz
		j = y
		k = S
		l = dw
		n = ak
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 18
		goto a
	}
	O = i1
	goto cR
gd:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = iY
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fh
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = dB
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 12
	i1 = 0
	goto aa
f4:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 12
	rV = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(rV)))
	rW = *(*int32)(unsafe.Add(a, uint32(fg)))
	rX = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	fh = rW
	dA = rX
	iW = rY
	goto f5
f6:
	dB = iW
	goto f7
f8:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	iX = r7
	goto f9
ga:
	iY = 0
	m.StepsLeft = b - 1
	r8 = Fn6971(m, fh, dA, iY)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		goto gd
	}
	dC = r8
	goto gb
gc:
	if dC == 0 {
		fi = dB
		goto ab
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	if iZ == 0 {
		fi = dB
		goto ab
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if sb&15 != 7 {
		goto ge
	}
	i0 = 0
gf:
	fi = i0
ab:
	i1 = fi
	goto aa
ge:
	i0 = dC
	goto gf
cS:
	sn = base.B2i32(O == 0)
	if O == 0 {
		i7 = O
		i8 = S
		i9 = sn
		ja = ak
		goto c0
	}
	dD = *(*int32)(unsafe.Add(a, uint32(O+8)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	so = base.B2i32(i2&15 == 11)
	if i2&15 == 11 {
		dH = O
		bs = so
		bt = dD
		goto o
	}
	if f != 0 {
		dE = O
		dF = dD
		goto cT
	}
	bI = O
	fF = y
	fG = S
	d0 = O
	fH = dD
	d1 = d
	bJ = e
	d2 = B
	d3 = D
	fI = A
	fJ = f
	fK = J
	goto D
cU:
	m.StepsLeft = b - 1
	sq = Fn7056(m, dF, d)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		h = c
		i = O
		j = y
		k = S
		l = dE
		n = dF
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 19
		goto a
	}
	dG = sq
	goto cV
cW:
	i3 = base.B2i32(dG == 0)
	if dG == 0 {
		bI = O
		fF = y
		fG = S
		d0 = dE
		fH = i3
		d1 = d
		bJ = e
		d2 = B
		d3 = D
		fI = A
		fJ = f
		fK = J
		goto D
	}
	i4 = i3
	goto cX
cY:
	fk = S + 12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl != 0 {
		iC = fk
		S = fl
		iD = bs
		ak = bt
		goto cF
	}
	i5 = fk
	i6 = fl
	goto cZ
c1:
	sv = *(*int32)(unsafe.Add(a, uint32(J)))
	jb = sv
	goto c2
c4:
	jd = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	if jd != 0 {
		fu = jd
		dZ = y
		fv = dI
		fw = aV
		fx = dJ
		fy = d
		fz = e
		fA = B
		fB = D
		fC = A
		fD = f
		fE = J
		goto C
	}
	je = *(*int32)(unsafe.Add(a, uint32(y+4)))
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(je)+2)))
	dK = base.B2i32(sx&1 == 0)
	ae = je
	goto c5
c6:
	if dK == 0 {
		goto gg
	}
	jf = dK
	jg = dJ
gh:
	fr = jf
	dV = y
	dW = aV
	dX = jg
	dY = ae + 16
	goto B
gi:
	fo = fn
	aW = fm
	goto c7
gg:
	fm = ae + 96
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fn != 0 {
		goto gi
	}
	jf = fn
	jg = fm
	goto gh
c8:
	fp = 0
	sA = m.G1
	if sA == 2 {
		goto gj
	}
	ji = fp
	jj = fp
gk:
	sH = m.G1
	if sH == 2 {
		goto gl
	}
	jk = fp
gm:
	sO = m.G1
	if sO == 0 {
		goto gn
	}
	dL = ji
	dM = jj
gp:
	sR = m.G1
	if sR == 0 {
		goto gq
	}
	dN = dL
gr:
	sT = m.G1
	jn = 0
	if base.B2i32(sT == jn)|base.B2i32(jk == jn) != 0 {
		goto gs
	}
	jo = dN
gt:
	fq = jo
ac:
	sW = m.G1
	if sW == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	s6 = m.G1
	if s6 == 1 {
		h = c
		i = fo
		j = y
		k = ae
		l = aV
		n = aW
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 20
		goto a
	}
	af = jq
	goto c9
gj:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 8
	sE = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(jh)))
	sG = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	ji = sF
	jj = sG
	goto gk
gv:
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = 0
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 4
	s2 = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dN
	*(*int32)(unsafe.Add(a, uint32(jp)+4)) = dM
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 8
	jq = 0
	goto ad
gl:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 4
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	jk = sN
	goto gm
gn:
	sP = m.G0
	jl = sP - 16
	m.G0 = jl
	sQ = *(*int32)(unsafe.Add(a, _consts[44]))
	dL = sQ
	dM = jl
	goto gp
gq:
	if dL == 0 {
		goto gw
	}
	sS = *(*int32)(unsafe.Add(a, _consts[45]))
	if sS == 0 {
		fq = dL
		goto ac
	}
	jm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = jm
	dN = jm
	goto gr
gw:
	fq = 18637072
	goto ac
gs:
	m.StepsLeft = b - 1
	sU = Fn7216(m, dN)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		goto gv
	}
	jo = sU
	goto gt
gu:
	m.G0 = dM + 16
	jq = fq
	goto ad
da:
	if af == 0 {
		goto ae
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(af+72))))
	if s8 != 0 {
		goto ae
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(af+73))))
	if jr == 0 {
		fr = jr
		dV = af
		dW = aV
		dX = aW
		dY = ae + 16
		goto B
	}
ae:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	js = 0
	aX = js
	dO = base.B2i32(s9&1 == js)
	goto db
dc:
	if dO != 0 {
		aY = aX
		dS = af
		dT = dO
		dU = aW
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aW)))
	tb = base.B2i32(dP == 0)
	if dP == 0 {
		aY = aX
		dS = af
		dT = tb
		dU = dP
		goto p
	}
	tc = *(*int32)(unsafe.Add(a, uint32(af)))
	dQ = tc
	bu = C + 12
	bv = dP
	goto dd
de:
	m.StepsLeft = b - 1
	te = Fn5818(m, bv, dQ, bu)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		h = c
		i = aX
		j = dQ
		k = ae
		l = bu
		n = bv
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 21
		goto a
	}
	dR = te
	goto df
dg:
	jt = base.B2i32(dR == 0)
	if dR == 0 {
		aY = aX
		dS = jt
		dT = bu
		dU = bv
		goto p
	}
	th = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ju = th
	jv = jt
	goto dh
di:
	jw = aY
	goto dj
dk:
	jx = ae
	goto dl
dm:
	fs = dY + 4
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft != 0 {
		eZ = fs
		e0 = dV
		dl = ft
		bp = dW
		bq = dX
		e1 = J
		goto cy
	}
	jy = fs
	jz = ft
	goto dn
do:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16872902)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		h = c
		i = bw
		j = bx
		k = by
		l = bz
		n = bA
		o = bB
		p = bC
		q = bD
		r = bE
		s = bF
		t = bG
		u = bH
		v = 22
		goto a
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	jA = fw
	goto ds
dt:
	fL = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	fM = *(*int32)(unsafe.Add(a, uint32(bI+16)))
	if fM == 0 {
		goto t
	}
	if fM&3 != 0 {
		goto t
	}
	tq = *(*int32)(unsafe.Add(a, uint32(fM)))
	if tq&31 != 3 {
		goto t
	}
	tr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fN = fL
	fO = d1
	fP = tr
af:
	if c == 0 {
		goto ag
	}
	if c&3 != 0 {
		goto ag
	}
	bL = c + 4
g:
	d4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if d4 == 0 {
		goto gx
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	if tt&8220 != 0 {
		goto gy
	}
	jF = d4
gz:
	jG = jF
gA:
	fR = jG
	fS = fP
	fT = fL
	fU = fN
	jH = fO
	goto du
t:
	jB = 10
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ag == jB {
		fN = fL
		fO = ag
		fP = jB
		goto af
	}
	if ag == 0 {
		goto ah
	}
	if ag&3 != 0 {
		goto ah
	}
	bK = ag + 4
h:
	ts = *(*int32)(unsafe.Add(a, uint32(bK)))
	fN = ts
	fO = ag
	fP = ag
	goto af
ah:
	switch ag {
	case 0:
		bK = 18652948
		goto h
	default:
	case 2:
		goto gB
	case 6:
		goto gC
	}
	if ag&1 != 0 {
		goto gD
	}
	jC = 18654428
gE:
	bK = jC
	goto h
gC:
	bK = 18652944
	goto h
gB:
	bK = 18652940
	goto h
gD:
	jC = 18652876
	goto gE
ag:
	switch c {
	case 0:
		bL = 18652948
		goto g
	default:
	case 2:
		goto gF
	case 6:
		goto gG
	}
	if c&1 != 0 {
		goto gH
	}
	jD = 18654428
gI:
	bL = jD
	goto g
gG:
	bL = 18652944
	goto g
gF:
	bL = 18652940
	goto g
gH:
	jD = 18652876
	goto gI
gx:
	jG = 0
	goto gA
gy:
	jE = d4
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(jE+20)))
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(fQ))))
	if tu&8220 != 0 {
		jE = fQ
		goto gJ
	}
	jF = fQ
	goto gz
dv:
	jI = 0
	m.StepsLeft = b - 1
	tw = Fn4795(m, bI, fU, fT, fS, d2, fR, jI, jI)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		h = fR
		i = bI
		j = fS
		k = fT
		l = d0
		n = fU
		o = jH
		p = bJ
		q = d2
		r = d3
		s = fI
		t = fJ
		u = fK
		v = 23
		goto a
	}
	jJ = tw
	goto dw
dx:
	m.G0 = C + 16
	m.StepsLeft = b
	return bM
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, jn, jo, jp, jq, jr, T, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var B, ak, cC, e3, e4, e5, e6, e7, e8, jB, jC, jD, jE, jF, jG, jH int32
	var ac, jI, jJ, e9, cD, fa, bx, jK, jL, fb, a4, C, cE, by, bz, cF int32
	var jM, fc, jN, jO, h, jP, bA, fd, fe, cG, ff, fg, fh, cH, jQ, jR int32
	var fi, fj, jS, fk, cI, cJ, bB, aI, ad, jT, jU, fl, jV, D, jW, jX int32
	var jY, jZ, j0, j1, j2, fm, j3, j4, j, fn, j5, j6, cK, j7, j8, j9 int32
	var ka, kb, kc, kd, ke, fo, kf, fp, kg, cL, kh, fq, ki, kj, kk, kl int32
	var km, kn, ko, fr, kp, kq, kr, fs, ks, cM, kt, aJ, ku, kv, al, kw int32
	var a5, kx, ky, kz, kA, kB, bC, kC, kD, kE, kF, bD, ft, fu, fv, kG int32
	var kH, kI, kJ, kK, kL, kM, fw, kN, kO, fx, fy, fz, fA, kP, fB, fC int32
	var fD, kQ, kR, kS, cN, fE, cO, cP, cQ, fF, fG, cR, kT, fH, kU, kV int32
	var kW, kX, kY, kZ, k0, k1, bE, k2, k3, k4, fI, k5, a6, k6, fJ, k7 int32
	var cS, k8, fK, cT, cU, fL, k9, a7, la, lb, bF, lc, bG, ld, cV, le int32
	var lf, lg, lh, li, cW, lj, lk, ll, am, fM, fN, lm, ln, lo, lp, lq int32
	var lr, ls, fO, lt, bH, cX, fP, fQ, lu, cY, fR, lv, fS, fT, cZ, c0 int32
	var lw, fU, lx, ly, lz, lA, lB, lC, lD, lE, lF, c1, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, lP, lQ, lR, c2, lS, lT, lU, lV, lW, lX, lY int32
	var fV, lZ, fW, l3, c3, l4, fX, l5, l6, l7, l8, l9, ma, mb, fY, mc int32
	var md, me, mf, mg, mh, mi, c4, aK, fZ, mj, f0, c5, mk, ml, mm, mn int32
	var mo, mp, an, mq, mr, ms, mt, mu, mv, mw, c6, aL, ae, f1, f2, f3 int32
	var f4, mx, my, mz, mA, mB, mC, mD, a8, mE, mF, f5, f6, c7, f7, aM int32
	var bI, aN, a9, c8, mG, mH, f8, mI, mJ, mK, mL, mM, U, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, k, f9, ga, c9, da, db, dc, dd, E, mW int32
	var mX, mY, mZ, m0, m1, m2, i, m3, gb, gc, de, c, m4, gd, df, m5 int32
	var m6, m7, m8, m9, ge, na, nb, dg, dh, nc, nd, ne, nf, ng, nh, ni int32
	var di, nj, gf, nk, nl, dj, nm, nn, gg, no, aO, np, gh, gi, nq, nr int32
	var ns, nt, nu, nv, gj, nw, nx, ny, gk, nz, aP, nA, ba, dk, gl, gm int32
	var gn, dl, nB, nC, gp, nD, dm, aQ, dn, bJ, P, Q, nE, nF, gq, nG int32
	var V, nH, nI, nJ, nK, nL, nM, nN, gr, nO, nP, l, gs, nQ, nR, do int32
	var nS, nT, nU, nV, nW, nX, nY, nZ, gt, n0, gu, n1, dp, n2, gv, n3 int32
	var n4, n5, n6, n7, n8, n9, gw, oa, ob, oc, gx, od, aR, oe, gy, bK int32
	var bb, of, og, oh, oi, bL, oj, dq, ok, gz, dr, ds, gA, ol, bc, om int32
	var on, bM, oo, bN, op, oq, dt, or, gB, os, ot, e, ou, ov, gC, ao int32
	var W, bd, ow, gD, ox, oy, oz, bO, oA, oB, oC, oD, du, oE, bP, oF int32
	var oG, be, gE, oH, oI, oJ, dv, oK, dw, oL, dx, oM, oN, oO, oP, oQ int32
	var gF, oR, oS, dy, dz, oT, oU, oV, oW, oX, oY, oZ, dA, o0, gG, o1 int32
	var o2, dB, o3, o4, gH, o5, aS, o6, gI, gJ, o7, o8, o9, pa, pb, pc int32
	var gK, pd, pe, pf, gL, pg, dC, ph, bf, dD, gM, gN, gO, dE, gP, pi int32
	var gQ, gR, pj, dF, gS, X, dG, aT, bQ, ap, bR, pk, pl, pm, af, pn int32
	var po, pp, pq, pr, ps, pt, gT, pu, pv, n, gU, pw, px, dH, py, pz int32
	var pA, pB, pC, pD, pE, pF, gV, pG, gW, pH, dI, pI, gX, pJ, pK, pL int32
	var pM, pN, pO, pP, gY, pQ, pR, pS, gZ, pT, aq, pU, bg, pV, pW, bS int32
	var pX, bh, pY, pZ, p0, p1, p2, bT, p3, p4, p5, p6, bU, g0, g1, g2 int32
	var p7, p8, p9, qa, qb, qc, qd, g3, qe, qf, g4, g5, g6, g7, qg, g8 int32
	var g9, ha, qh, qi, qj, dJ, hb, dK, dL, dM, hc, hd, dN, qk, he, ql int32
	var qm, qn, qo, qp, qq, qr, qs, bV, qt, qu, qv, hf, qw, dO, qx, qy int32
	var bW, dP, qz, hg, bX, dQ, qA, qB, qC, dR, qD, qE, qF, hh, hi, hj int32
	var hk, ar, bY, dS, bZ, qG, qH, dT, qI, hl, dU, dV, hm, qJ, bi, qK int32
	var qL, b0, qM, dW, qN, qO, dX, as, bj, ag, b1, b2, bk, b3, qP, qQ int32
	var aU, qR, bl, qS, qT, qU, qV, qW, b4, qX, qY, qZ, q0, b5, hn, ho int32
	var hp, q1, q2, q3, q4, q5, q6, q7, hq, q8, q9, hr, hs, ht, hu, ra int32
	var hv, hw, hx, rb, rc, rd, dY, hy, dZ, d0, d1, hz, hA, d2, re, hB int32
	var rf, rg, rh, ri, rj, rk, rl, rm, b6, rn, ro, rp, hC, rq, b7, rr int32
	var rs, d3, rt, hD, d4, d5, hE, ru, bm, rv, rw, b8, rx, ry, rz, rA int32
	var rB, rC, rD, rE, rF, rG, rH, d6, rI, rJ, rK, rL, rM, rN, rO, hF int32
	var rP, hG, rQ, d7, rR, hH, rS, rT, rU, rV, rW, rX, rY, hI, rZ, r0 int32
	var r1, r2, r3, r4, r5, hJ, d8, hK, hL, hM, hN, d9, hO, hP, r6, r7 int32
	var r8, r9, sa, sb, sc, sd, ea, se, sf, sg, sh, si, sj, sk, hQ, sl int32
	var hR, sm, eb, sn, hS, so, sp, sq, sr, ss, st, su, hT, sv, sw, sx int32
	var sy, sz, sA, sB, o, p, q, r, s, t, u, v, w, x, sC, sD int32
	var sE, sF, sG, sH, Y, sI, sJ, sK, hU, sL, ec, sM, z, sN, bn, b9 int32
	var sO, ed, sP, ee, ef, aV, sQ, hV, sR, hW, sS, ca, sT, hX, eg, sU int32
	var at, sV, sW, sX, sY, sZ, ah, s0, s1, s2, s3, s4, s5, s6, s7, eh int32
	var hY, A, hZ, S, aW, cb, R, s8, s9, ta, tb, tc, td, te, F, tf int32
	var tg, h0, d, aX, th, h1, ei, ti, tj, tk, tl, tm, h2, tn, to, ej int32
	var ek, tp, tq, tr, ts, tt, tu, tv, el, tw, h3, tx, ty, em, tz, tA int32
	var h4, tB, aY, tC, h5, h6, tD, tE, tF, tG, tH, tI, h7, tJ, tK, tL int32
	var h8, tM, en, tN, h9, tO, cc, tP, tQ, ia, tR, eo, tS, cd, tT, tU int32
	var bo, ce, tV, ib, tW, ic, tX, tY, f, tZ, id, t0, Z, bp, au, t1 int32
	var ie, t2, t3, t4, cf, t5, t6, ig, t7, t8, ep, t9, cg, ua, ub, bq int32
	var ih, uc, ud, ue, eq, uf, er, ug, es, uh, ui, uj, uk, ul, ii, um int32
	var un, et, eu, uo, up, uq, ur, us, ut, uu, ev, uv, ij, uw, ux, ew int32
	var uy, uz, ik, uA, aZ, uB, il, im, uC, uD, uE, uF, uG, uH, in, uI int32
	var uJ, uK, io, uL, ex, uM, br, uN, bs, ip, iq, ir, ey, uO, uP, is int32
	var uQ, ez, eA, ch, ci, a0, aa, uR, uS, uT, ai, uU, uV, uW, uX, uY int32
	var uZ, u0, it, u1, u2, y, iu, u3, u4, eB, u5, u6, u7, u8, u9, va int32
	var vb, vc, iv, vd, iw, ve, eC, vf, ix, vg, vh, vi, vj, vk, vl, vm int32
	var iy, vn, vo, vp, iz, vq, av, vr, bt, vs, vt, cj, vu, bu, vv, vw int32
	var vx, vy, vz, ck, vA, vB, vC, vD, cl, iA, iB, iC, vE, vF, vG, vH int32
	var vI, vJ, vK, iD, vL, vM, iE, iF, iG, iH, vN, iI, iJ, iK, vO, vP int32
	var vQ, eD, iL, eE, eF, eG, iM, iN, eH, vR, iO, vS, vT, vU, vV, vW int32
	var vX, vY, vZ, cm, v0, v1, v2, iP, v3, eI, v4, v5, cn, eJ, v6, iQ int32
	var co, eK, v7, v8, v9, eL, wa, wb, wc, iR, iS, iT, iU, aw, eM, cp int32
	var cq, wd, we, eN, wf, iV, eO, eP, iW, wg, bv, wh, wi, cr, wj, eQ int32
	var wk, wl, iX, iY, eR, iZ, i0, i1, i2, wm, i3, i4, i5, eS, i6, i7 int32
	var eT, wn, wo, wp, wq, wr, ws, wt, wu, eU, wv, ww, wx, wy, wz, wA int32
	var wB, i8, wC, i9, wD, eV, wE, ja, wF, wG, wH, wI, wJ, wK, wL, jb int32
	var wM, wN, wO, wP, wQ, wR, wS, G, H, I, J, K, L, N, O, wT int32
	var wU, wV, wW, wX, wY, aj, wZ, w0, w1, jc, w2, cs, w3, jd, je, a1 int32
	var a2, a3, w4, w5, jf, eW, jg, w6, w7, eX, eY, ct, w8, jh, ax, ji int32
	var w9, xa, xb, xc, xd, jj, jk, xe, cu, eZ, xf, xg, xh, cv, cw, cx int32
	var cy, cz, xi, xj, xk, xl, xm, xn, ay, xo, xp, xq, xr, xs, xt, cA int32
	var xu, e0, xv, jl, e1, e2, jm, xw, bw, xx, xy, cB, xz, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, xA, xB, xC, xD, xE, xF, ab, xG, xH, xI int32
	g = 0
	jn = m.G1
	if jn == 2 {
		goto T
	}
	B = l0
	ak = l1
	cC = l2
	e3 = g
	e4 = g
	e5 = g
	e6 = g
	e7 = g
	e8 = g
U:
	jB = m.G1
	if jB == 2 {
		goto V
	}
	ac = g
W:
	jI = m.G1
	if jI == 0 {
		goto X
	}
	a4 = e3
	C = e4
	cE = e5
	by = e6
	bz = e7
	cF = e8
Y:
	jM = m.G1
	fc = 0
	if base.B2i32(jM == fc)|base.B2i32(ac == fc) != 0 {
		goto Z
	}
	h = cE
aa:
	jP = m.G1
	if jP == 0 {
		goto ab
	}
	cJ = a4
	bB = by
	aI = bz
	ad = cF
ac:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(ac == 1) != 0 {
		goto ad
	}
	D = cJ
ae:
	jW = m.G1
	if jW == 0 {
		goto af
	}
ag:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(ac == 2) != 0 {
		goto ah
	}
	cM = bB
ai:
	kt = m.G1
	if kt != 0 {
		goto aj
	}
	aJ = base.B2i32(cM == 0)
ak:
	ku = m.G1
	if ku == 0 {
		goto al
	}
	al = C
am:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(ac == 3) != 0 {
		goto an
	}
	a6 = aI
ao:
	k6 = m.G1
	if k6 == 0 {
		goto ap
	}
	bG = ak
aq:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(ac == 4) != 0 {
		goto ar
	}
as:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(ac == 5) != 0 {
		goto at
	}
au:
	mi = m.G1
	if mi == 0 {
		goto av
	}
	c4 = bG
	aK = al
	fZ = a6
aw:
	mj = m.G1
	if mj == 0 {
		goto ax
	}
	c5 = B
ay:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ac == 6) != 0 {
		goto az
	}
aA:
	xs = m.G1
	if xs == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 36
	jr = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(T)))
	jt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(T)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(T)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(T)+24))
	jy = *(*int32)(unsafe.Add(a, uint32(T)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(T)+32))
	jA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	B = js
	ak = jA
	cC = jt
	e3 = ju
	e4 = jv
	e5 = jw
	e6 = jx
	e7 = jy
	e8 = jz
	goto U
c:
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = aH
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE + 4
	xF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = aG
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI + 36
	m.StepsLeft = b
	return 0
V:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ac = jH
	goto W
X:
	jJ = m.G0
	e9 = jJ - 32
	m.G0 = e9
	cD = 0
	fa = B + 28
	bx = *(*int32)(unsafe.Add(a, uint32(fa)))
	jK = base.B2i32(bx == cD)
	if bx == cD {
		goto aC
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	fb = jL
aD:
	a4 = fb
	C = e9
	cE = bx
	by = fa
	bz = cD
	cF = jK
	goto Y
aC:
	fb = 0
	goto aD
Z:
	m.StepsLeft = b - 1
	jN = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		az = B
		aA = ak
		aB = a4
		aC = C
		aD = cE
		aE = by
		aF = bz
		aG = cF
		aH = 0
		goto c
	}
	h = jN
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a4 + 100
	fd = a4 + 104
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fe
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(bA)
	cG = 12
	ff = h + cG
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bA
	fg = *(*int32)(unsafe.Add(a, uint32(B+cG)))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(by)))
	cH = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	jQ = *(*int32)(unsafe.Add(a, uint32(cH+44)))
	jR = *(*int32)(unsafe.Add(a, uint32(fh+cG)))
	fi = base.B2i32(jQ != jR)
	if fi == bA {
		goto aE
	}
	fk = fi
	cI = bz
aF:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = cI
	cJ = fk
	bB = cH
	aI = cI
	ad = fg
	goto ac
aE:
	fj = cH + 48
	jS = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = fj
	cI = jS
	goto aF
ad:
	m.StepsLeft = b - 1
	jU = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	fl = 1
	jV = m.G1
	if jV == fl {
		az = B
		aA = ak
		aB = cJ
		aC = C
		aD = h
		aE = bB
		aF = aI
		aG = ad
		aH = fl
		goto c
	}
	D = jU
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	goto ag
ah:
	jY = m.G1
	if jY == 2 {
		goto aG
	}
	j = D
	fn = 0
aH:
	j5 = m.G0
	j6 = m.G1
	if j6 != 0 {
		goto aI
	}
	cK = j5
aJ:
	j7 = m.G1
	j8 = m.G1
	if j8 == 2 {
		goto aK
	}
	fo = 0
aL:
	if base.B2i32(j7 == 0)|base.B2i32(fo == 0) != 0 {
		goto aM
	}
	fq = j
aN:
	ki = m.G1
	if ki == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ks = m.G1
	if ks == 1 {
		az = B
		aA = ak
		aB = D
		aC = C
		aD = h
		aE = bB
		aF = aI
		aG = ad
		aH = 2
		goto c
	}
	cM = fs
	goto ai
aP:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = j
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = cK
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 8
	fs = 0
	goto x
aG:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 8
	j2 = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(fm)))
	j4 = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	j = j3
	fn = j4
	goto aH
aI:
	cK = fn
	goto aJ
aK:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	fo = ke
	goto aL
aM:
	kf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	switch kf {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	case 3:
		goto aS
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kh = m.G1
	if kh == 1 {
		goto aP
	}
	fq = cL
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = j
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 24584
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 8
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	m.StepsLeft = b - 1
	Fn8223(m, j)
	a = m.M
	b = m.StepsLeft
	cL = -1
	goto l
aS:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	cL = kg
	goto l
aR:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = 2
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = fp
	cL = fp
	goto l
aO:
	m.G0 = cK
	fs = fq
	goto x
aj:
	aJ = cM
	goto ak
al:
	if aJ != 0 {
		c4 = ak
		aK = C
		fZ = aI
		goto aw
	}
	kv = *(*int32)(unsafe.Add(a, uint32(C)+28))
	al = kv
	goto am
an:
	a5 = 0
	kx = m.G1
	if kx == 2 {
		goto aT
	}
	bD = al
	ft = a5
	fu = a5
	fv = a5
aU:
	kG = m.G1
	if kG == 2 {
		goto aV
	}
	fw = a5
aW:
	kN = m.G1
	kO = m.G1
	if kO != 0 {
		goto aX
	}
	fx = 12
	fy = *(*int32)(unsafe.Add(a, uint32(bD+fx)))
	fz = 16
	fA = fy + fz
	kP = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+fz)))
	kQ = *(*int32)(unsafe.Add(a, uint32(fD+44)))
	kR = *(*int32)(unsafe.Add(a, uint32(fC+fx)))
	if kQ == kR {
		goto aY
	}
	cN = fB
aZ:
	fE = *(*int32)(unsafe.Add(a, uint32(fy+20)))
	cO = kP
	cP = fE
	cQ = cN
	fF = base.B2i32(cN == fE)
a0:
	if fF != 0 {
		goto a1
	}
	fG = 1
a2:
	cR = 0
	kT = m.G1
	if base.B2i32(kT == cR)|base.B2i32(fw == cR) != 0 {
		goto a3
	}
	fH = cR
a4:
	if fH != 0 {
		goto a5
	}
a6:
	kV = m.G1
	if kV == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k5 = m.G1
	if k5 == 1 {
		az = B
		aA = ak
		aB = D
		aC = al
		aD = h
		aE = aJ
		aF = aI
		aG = ad
		aH = 3
		goto c
	}
	a6 = fI
	goto ao
aT:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 16
	kB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(bC)))
	kD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = kC
	ft = kF
	fu = kD
	fv = kE
	goto aU
a8:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = 0
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cO
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 16
	fI = 0
	goto y
aV:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	fw = kM
	goto aW
aX:
	cO = ft
	cP = fu
	cQ = fv
	fF = a5
	goto a0
aY:
	kS = *(*int32)(unsafe.Add(a, uint32(fD+48)))
	cN = kS
	goto aZ
a1:
	fG = kN
	goto a2
a3:
	fH = fG
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn7443(m, cP, cQ)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		goto a8
	}
	goto a6
a7:
	fI = cO
	goto y
ap:
	fJ = al + 12
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ad
	k7 = m.G0
	cS = k7 - 16
	m.G0 = cS
	if D == 0 {
		goto m
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if k8 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn8210(m, D)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = cS + 16
	bG = fJ
	goto aq
a9:
	fK = *(*int32)(unsafe.Add(a, _consts[30]))
	if fK == 0 {
		goto ba
	}
	a7 = fK
bb:
	if a7 == 0 {
		bF = a7
		goto d
	}
	la = *(*int32)(unsafe.Add(a, _consts[31]))
	if la != 0 {
		bF = a7
		goto d
	}
	lb = *(*int32)(unsafe.Add(a, uint32(a7+328)))
	m.StepsLeft = b - 1
	Fn2890(m, lb, D)
	a = m.M
	b = m.StepsLeft
	goto m
d:
	m.StepsLeft = b - 1
	lc = Fn2800(m, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, lc, D)
	a = m.M
	b = m.StepsLeft
	goto m
ba:
	cT = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = cT
	cU = 0
	if cT == cU {
		bF = cU
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	if fL == 0 {
		bF = cU
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(fL+12)))
	a7 = k9
	goto bb
ar:
	cV = 0
	le = m.G1
	if le == 2 {
		goto bc
	}
	am = h
	fM = cV
	fN = cV
bd:
	lm = m.G1
	if lm == 2 {
		goto be
	}
	fO = cV
bf:
	lt = m.G1
	if lt == 0 {
		goto bg
	}
	cY = fM
	fR = fN
bh:
	lv = m.G1
	if lv == 0 {
		goto bi
	}
	cZ = cY
	c0 = fR
bj:
	lw = m.G1
	fU = 0
	if base.B2i32(lw == fU)|base.B2i32(fO == fU) != 0 {
		goto bk
	}
bl:
	ly = m.G1
	if ly == 0 {
		goto bm
	}
n:
	lz = m.G1
	if lz == 0 {
		goto bn
	}
z:
	lJ = m.G1
	if lJ == 1 {
		az = B
		aA = bG
		aB = D
		aC = al
		aD = h
		aE = aJ
		aF = a6
		aG = ad
		aH = 4
		goto c
	}
	goto as
bc:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 12
	li = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(cW)))
	lk = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	am = lj
	fM = lk
	fN = ll
	goto bd
bo:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = 0
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = am
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = c0
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 12
	goto z
be:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	fO = ls
	goto bf
bg:
	bH = am + 12
	cX = *(*int32)(unsafe.Add(a, uint32(bH)))
	fP = am + 16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(cX+4))) = fQ
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cX
	*(*int32)(unsafe.Add(a, uint32(fP))) = bH
	*(*int32)(unsafe.Add(a, uint32(bH))) = bH
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(am+21))))
	cY = base.B2i32(lu != 1)
	fR = cX
	goto bh
bi:
	if cY != 0 {
		goto n
	}
	fS = am + 8
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fT == 0 {
		goto n
	}
	cZ = fS
	c0 = fT
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4982(m, c0)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto bo
	}
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	goto n
bn:
	m.StepsLeft = b - 1
	Fn2967(m, am)
	a = m.M
	b = m.StepsLeft
	goto z
at:
	lL = m.G1
	if lL == 2 {
		goto bp
	}
	c2 = B
bq:
	lS = m.G1
	if lS == 2 {
		goto br
	}
	fV = 0
bs:
	lZ = m.G1
	if lZ == 0 {
		goto bt
	}
	c3 = c2
bu:
	l4 = m.G1
	fX = 0
	if base.B2i32(l4 == fX)|base.B2i32(fV == fX) != 0 {
		goto bv
	}
bw:
	l6 = m.G1
	if l6 == 0 {
		goto bx
	}
by:
	mh = m.G1
	if mh == 1 {
		az = B
		aA = bG
		aB = D
		aC = al
		aD = h
		aE = aJ
		aF = a6
		aG = ad
		aH = 5
		goto c
	}
	goto au
bp:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	c2 = lR
	goto bq
bz:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	fY = 4
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + fY
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = c3
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + fY
	goto by
br:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	fV = lY
	goto bs
bt:
	fW = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	*(*int32)(unsafe.Add(a, uint32(fW+16))) = a6
	l3 = *(*int32)(unsafe.Add(a, uint32(fW+8)))
	c3 = l3
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn8012(m, c3)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		goto bz
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	f0 = B + 12
	*(*int32)(unsafe.Add(a, uint32(f0))) = aK + 4
	c5 = f0
	goto ay
az:
	ml = m.G1
	if ml == 2 {
		goto bA
	}
	c6 = cC
	aL = c4
	ae = h
	f1 = g
	f2 = g
	f3 = g
	f4 = g
bB:
	mx = m.G1
	if mx == 2 {
		goto bC
	}
	a8 = g
bD:
	mE = m.G1
	if mE == 0 {
		goto bE
	}
	aM = c6
	bI = f1
	aN = f2
	a9 = f3
	c8 = f4
bF:
	mG = m.G1
	if mG == 0 {
		goto bG
	}
bH:
	mH = m.G1
	f8 = 0
	if base.B2i32(mH == f8)|base.B2i32(a8 == f8) != 0 {
		goto bI
	}
	ec = aL
bJ:
	sM = m.G1
	if sM == 0 {
		goto bK
	}
	z = ec
bL:
	sN = m.G1
	if sN == 0 {
		goto bM
	}
	bn = aM
	b9 = bI
bN:
	sO = m.G1
	if sO == 0 {
		goto bO
	}
	ef = bn
	aV = b9
bP:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(a8 == 1) != 0 {
		goto bQ
	}
	ca = ef
bR:
	sT = m.G1
	if sT == 0 {
		goto bS
	}
	eg = ca
bT:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(a8 == 2) != 0 {
		goto bU
	}
	cs = eg
bV:
	w3 = m.G1
	if w3 == 0 {
		goto bW
	}
	jd = z
	je = aV
bX:
	a1 = cs
	a2 = jd
	a3 = je
e:
	w4 = m.G1
	if w4 == 0 {
		goto bY
	}
bZ:
	jf = a1
	eW = a2
	jg = a3
b0:
	w6 = m.G1
	if w6 == 0 {
		goto b1
	}
b2:
	eX = jf
	eY = eW
	ct = jg
A:
	w8 = m.G1
	if w8 == 0 {
		goto b3
	}
	jh = eX
	ax = eY
	ji = ct
b4:
	w9 = m.G1
	if w9 == 0 {
		goto b5
	}
	eZ = ae
b6:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(a8 == 3) != 0 {
		goto b7
	}
b8:
	xh = m.G1
	if xh == 0 {
		goto b9
	}
B:
	xr = m.G1
	if xr == 1 {
		az = c5
		aA = c4
		aB = D
		aC = aK
		aD = h
		aE = aJ
		aF = fZ
		aG = ad
		aH = 6
		goto c
	}
	goto aA
bA:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 28
	mp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(an)))
	mr = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(an)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(an)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(an)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c6 = mv
	aL = mw
	ae = mq
	f1 = mr
	f2 = ms
	f3 = mt
	f4 = mu
	goto bB
f:
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = cz
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm + 4
	xn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = c8
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq + 28
	goto B
bC:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	a8 = mD
	goto bD
bE:
	mF = m.G0
	f5 = mF - 16
	m.G0 = f5
	f6 = ae + 8
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	c7 = 1
	f7 = ae + 21
	*(*uint16)(unsafe.Add(a, uint32(f7))) = uint16(c7)
	aM = c6 - c7
	bI = c7
	aN = f6
	a9 = f5
	c8 = f7
	goto bF
bG:
	switch aM {
	case 0:
		jf = aM
		eW = aL
		jg = bI
		goto b0
	default:
		z = aL
		goto bL
	case 2:
	}
	goto bH
bI:
	mI = m.G1
	if mI == 2 {
		goto ca
	}
	k = aL
	f9 = g
	ga = g
	c9 = g
	da = g
	db = g
	dc = g
	dd = g
	E = aN
cb:
	mW = m.G1
	if mW == 2 {
		goto cc
	}
	i = g
cd:
	m3 = m.G1
	if m3 == 0 {
		goto ce
	}
	de = f9
	c = ga
cf:
	m4 = m.G1
	gd = 0
	if base.B2i32(m4 == gd)|base.B2i32(i == gd) != 0 {
		goto cg
	}
	aP = de
ch:
	nA = m.G1
	if nA == 0 {
		goto ci
	}
	aQ = c9
	dn = da
	bJ = db
	P = dc
	Q = dd
cj:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(i == 1) != 0 {
		goto ck
	}
	V = dn
cl:
	nH = m.G1
	if nH == 0 {
		goto cm
	}
cn:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(i == 2) != 0 {
		goto co
	}
	aR = bJ
cp:
	oe = m.G1
	if oe == 0 {
		goto cq
	}
	bK = aP
	bb = aQ
cr:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(i == 3) != 0 {
		goto cs
	}
ct:
	oh = m.G1
	if oh == 0 {
		goto cu
	}
	dt = bK
cv:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(i == 4) != 0 {
		goto cw
	}
	e = bb
cx:
	ou = m.G1
	if ou == 0 {
		goto cy
	}
	ao = dt
	W = V
	bd = aR
cz:
	ow = m.G1
	if bd != 0 {
		goto cA
	}
	gD = 1
cB:
	if gD != 0 {
		goto cC
	}
	bP = bd
cD:
	oF = m.G1
	oG = m.G1
	if oG != 0 {
		goto cE
	}
	be = base.B2i32(W == 0)
cF:
	if be != 0 {
		goto cG
	}
	gE = 1
cH:
	if gE != 0 {
		goto cI
	}
	dw = be
cJ:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(i == 8) != 0 {
		goto cK
	}
	dC = dw
cL:
	ph = m.G1
	if ph == 0 {
		goto cM
	}
	X = dC
	dG = W
	aT = bP
	bQ = P
	ap = Q
	bR = E
cN:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(i == 9) != 0 {
		goto cO
	}
	af = dG
cP:
	pn = m.G1
	if pn == 0 {
		goto cQ
	}
cR:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(i == 10) != 0 {
		goto cS
	}
	aq = bR
cT:
	pU = m.G1
	if pU != 0 {
		goto cU
	}
	bg = base.B2i32(aq == 0)
cV:
	pV = m.G1
	if pV == 0 {
		goto cW
	}
	bS = k
cX:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(i == 11) != 0 {
		goto cY
	}
	dO = bg
cZ:
	qx = m.G1
	if qx == 0 {
		goto c0
	}
	bW = bS
	dP = dO
c1:
	qz = m.G1
	if qz == 0 {
		goto c2
	}
	bX = af
	dQ = aT
c3:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(i == 12) != 0 {
		goto c4
	}
	dR = bW
c5:
	qD = m.G1
	if qD != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dR
	qE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hh = qE
	hi = qF
	hj = 0
	hk = X
c7:
	ar = hh
	bY = hi
	dS = hj
	bZ = hk
c8:
	qG = m.G1
	if qG == 0 {
		goto c9
	}
	dX = bZ
	as = X
	bj = e
	ag = ar
	b1 = bY
	b2 = dS
	bk = ap
	b3 = aq
da:
	qP = m.G1
	if qP == 0 {
		goto db
	}
	aU = c
dc:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(i == 13) != 0 {
		goto dd
	}
	b7 = dX
de:
	rr = m.G1
	if rr == 0 {
		goto df
	}
dg:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(i == 14) != 0 {
		goto dh
	}
di:
	r5 = m.G1
	if r5 == 0 {
		goto dj
	}
	hJ = b7
	d8 = as
	hK = aU
	hL = bj
	hM = ag
	hN = b1
	d9 = b2
	hO = bk
	hP = b3
dk:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(i == 15) != 0 {
		goto dl
	}
dm:
	sB = m.G1
	if sB == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sL = m.G1
	if sL == 1 {
		cv = aM
		cw = aL
		cx = ae
		cy = bI
		cz = 0
		goto f
	}
	ec = hU
	goto bJ
ca:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 36
	mM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(U)))
	mO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(U)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(U)+28))
	mT = *(*int32)(unsafe.Add(a, uint32(U)+32))
	mU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(U)+24))
	k = mN
	f9 = mQ
	ga = mO
	c9 = mR
	da = mP
	db = mV
	dc = mS
	dd = mT
	E = mU
	goto cb
a:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = x
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = v
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 36
	hU = 0
	goto C
cc:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	i = m2
	goto cd
ce:
	gb = m.G0
	gc = gb + -64
	m.G0 = gc
	de = gb
	c = gc
	goto cf
cg:
	df = 0
	m5 = m.G1
	if m5 == 2 {
		goto do
	}
	dg = df
	dh = df
dp:
	nc = m.G1
	if nc == 2 {
		goto dq
	}
	di = df
dr:
	nj = m.G1
	gf = 0
	if base.B2i32(nj == gf)|base.B2i32(di == gf) != 0 {
		goto ds
	}
	dj = dh
dt:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(di == 1) != 0 {
		goto du
	}
	aO = dg
dv:
	np = m.G1
	if np == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nz = m.G1
	if nz == 1 {
		o = k
		p = de
		q = c
		r = c9
		s = da
		t = db
		u = dc
		v = dd
		w = E
		x = 0
		goto a
	}
	aP = gk
	goto ch
do:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 8
	m9 = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(ge)))
	nb = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	dg = na
	dh = nb
	goto dp
E:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = gi
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = dg
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = gh
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 8
	gk = 0
	goto D
dq:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 4
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	di = ni
	goto dr
ds:
	m.StepsLeft = b - 1
	nk = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		gh = dh
		gi = 0
		goto E
	}
	dj = nk
	goto dt
du:
	m.StepsLeft = b - 1
	nn = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	gg = 1
	no = m.G1
	if no == gg {
		gh = dj
		gi = gg
		goto E
	}
	aO = nn
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = dj
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(aO))) = 770
	gk = aO
	goto D
ci:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dk
	gl = 12
	gm = *(*int32)(unsafe.Add(a, uint32(ba+gl)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	dl = *(*int32)(unsafe.Add(a, uint32(gn+16)))
	nB = *(*int32)(unsafe.Add(a, uint32(dl+44)))
	nC = *(*int32)(unsafe.Add(a, uint32(gn+gl)))
	gp = base.B2i32(nB != nC)
	if gp == dk {
		goto dx
	}
	dm = dk
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dm
	aQ = ba
	dn = dm
	bJ = gp
	P = dl
	Q = gm
	goto cj
dx:
	nD = *(*int32)(unsafe.Add(a, uint32(dl+48)))
	dm = nD
	goto dy
ck:
	m.StepsLeft = b - 1
	nF = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	gq = 1
	nG = m.G1
	if nG == gq {
		o = k
		p = aP
		q = c
		r = aQ
		s = dn
		t = bJ
		u = P
		v = Q
		w = E
		x = gq
		goto a
	}
	V = nF
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	goto cn
co:
	nJ = m.G1
	if nJ == 2 {
		goto dz
	}
	l = V
	gs = 0
dA:
	nQ = m.G0
	nR = m.G1
	if nR != 0 {
		goto dB
	}
	do = nQ
dC:
	nS = m.G1
	nT = m.G1
	if nT == 2 {
		goto dD
	}
	gt = 0
dE:
	if base.B2i32(nS == 0)|base.B2i32(gt == 0) != 0 {
		goto dF
	}
	gv = l
dG:
	n3 = m.G1
	if n3 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	od = m.G1
	if od == 1 {
		o = k
		p = aP
		q = c
		r = aQ
		s = V
		t = bJ
		u = P
		v = Q
		w = E
		x = 2
		goto a
	}
	aR = gx
	goto cp
dI:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = 0
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = l
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = do
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 8
	gx = 0
	goto F
dz:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 8
	nN = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(gr)))
	nP = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	l = nO
	gs = nP
	goto dA
dB:
	do = gs
	goto dC
dD:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	gt = nZ
	goto dE
dF:
	n0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	switch n0 {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
	case 3:
		goto dL
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n2 = m.G1
	if n2 == 1 {
		goto dI
	}
	gv = dp
	goto dG
dJ:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = l
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 24584
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 8
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[28])) = l
	m.StepsLeft = b - 1
	Fn8223(m, l)
	a = m.M
	b = m.StepsLeft
	dp = -1
	goto o
dL:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	dp = n1
	goto o
dK:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24]))) = 2
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = gu
	dp = gu
	goto o
dH:
	m.G0 = do
	gx = gv
	goto F
cq:
	if aR != 0 {
		dX = k
		as = aP
		bj = aQ
		ag = V
		b1 = aR
		b2 = P
		bk = Q
		b3 = E
		goto da
	}
	gy = aQ + 12
	*(*int32)(unsafe.Add(a, uint32(gy))) = c + 28
	bK = c + 52
	bb = gy
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5038(m, k, bK)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		o = k
		p = bK
		q = c
		r = bb
		s = V
		t = aR
		u = P
		v = Q
		w = E
		x = 3
		goto a
	}
	goto ct
cu:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bb))) = oi
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oj = m.G0
	dq = oj - 16
	m.G0 = dq
	if bL == 0 {
		goto p
	}
	ok = *(*int32)(unsafe.Add(a, _consts[29]))
	if ok != 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	Fn8210(m, bL)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = dq + 16
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	op = *(*int32)(unsafe.Add(a, uint32(bN+20)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if !(5 <= uint32(oq)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, op)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, bN)
	a = m.M
	b = m.StepsLeft
	dt = bN
	goto cv
dM:
	gz = *(*int32)(unsafe.Add(a, _consts[30]))
	if gz == 0 {
		goto dN
	}
	bc = gz
dO:
	if bc == 0 {
		bM = bc
		goto g
	}
	om = *(*int32)(unsafe.Add(a, _consts[31]))
	if om != 0 {
		bM = bc
		goto g
	}
	on = *(*int32)(unsafe.Add(a, uint32(bc+328)))
	m.StepsLeft = b - 1
	Fn2890(m, on, bL)
	a = m.M
	b = m.StepsLeft
	goto p
g:
	m.StepsLeft = b - 1
	oo = Fn2800(m, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, oo, bL)
	a = m.M
	b = m.StepsLeft
	goto p
dN:
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = dr
	ds = 0
	if dr == ds {
		bM = ds
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dr+28)))
	if gA == 0 {
		bM = ds
		goto g
	}
	ol = *(*int32)(unsafe.Add(a, uint32(gA+12)))
	bc = ol
	goto dO
cw:
	gB = 1
	m.StepsLeft = b - 1
	os = Fn2827(m, gB, 36)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == gB {
		o = k
		p = dt
		q = c
		r = bb
		s = V
		t = aR
		u = P
		v = Q
		w = E
		x = 4
		goto a
	}
	e = os
	goto cx
cy:
	ov = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ao = gC
	W = ov
	bd = base.B2i32(gC == 0)
	goto cz
cA:
	gD = ow
	goto cB
cC:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(i == 5) != 0 {
		goto dP
	}
	bO = bd
dQ:
	oA = m.G1
	if oA == 0 {
		goto dR
	}
dS:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(i == 6) != 0 {
		goto dT
	}
	du = bO
dU:
	oE = m.G1
	if oE == 0 {
		goto dV
	}
dW:
	bP = du
	goto cD
dP:
	m.StepsLeft = b - 1
	oy = Fn2889(m, ao, 56)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		o = k
		p = ao
		q = c
		r = e
		s = W
		t = bd
		u = P
		v = Q
		w = E
		x = 5
		goto a
	}
	bO = oy
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	goto dS
dT:
	m.StepsLeft = b - 1
	oC = Fn2889(m, ao, 4)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		o = k
		p = ao
		q = c
		r = e
		s = W
		t = bO
		u = P
		v = Q
		w = E
		x = 6
		goto a
	}
	du = oC
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = du
	goto dW
cE:
	be = ao
	goto cF
cG:
	gE = oF
	goto cH
cI:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(i == 7) != 0 {
		goto dX
	}
	dv = be
dY:
	oK = m.G1
	if oK == 0 {
		goto dZ
	}
d0:
	dw = dv
	goto cJ
dX:
	m.StepsLeft = b - 1
	oI = Fn2889(m, W, 4)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		o = k
		p = be
		q = c
		r = e
		s = W
		t = bP
		u = P
		v = Q
		w = E
		x = 7
		goto a
	}
	dv = oI
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dv
	goto d0
cK:
	dx = 0
	oM = m.G1
	if oM == 2 {
		goto d1
	}
	dy = dx
	dz = dx
d2:
	oT = m.G1
	if oT == 2 {
		goto d3
	}
	dA = dx
d4:
	o0 = m.G1
	gG = 0
	if base.B2i32(o0 == gG)|base.B2i32(dA == gG) != 0 {
		goto d5
	}
	dB = dz
d6:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(dA == 1) != 0 {
		goto d7
	}
	aS = dy
d8:
	o6 = m.G1
	if o6 == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pg = m.G1
	if pg == 1 {
		o = k
		p = dw
		q = c
		r = e
		s = W
		t = bP
		u = P
		v = Q
		w = E
		x = 8
		goto a
	}
	dC = gL
	goto cL
d1:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 8
	oQ = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oR = *(*int32)(unsafe.Add(a, uint32(gF)))
	oS = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	dy = oR
	dz = oS
	goto d2
H:
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = gJ
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 4
	pc = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = dy
	*(*int32)(unsafe.Add(a, uint32(gK)+4)) = gI
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 8
	gL = 0
	goto G
d3:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 4
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	dA = oZ
	goto d4
d5:
	m.StepsLeft = b - 1
	o1 = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		gI = dz
		gJ = 0
		goto H
	}
	dB = o1
	goto d6
d7:
	m.StepsLeft = b - 1
	o4 = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	gH = 1
	o5 = m.G1
	if o5 == gH {
		gI = dB
		gJ = gH
		goto H
	}
	aS = o4
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = dB
	*(*int64)(unsafe.Add(a, uint32(aS)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(aS))) = 770
	gL = aS
	goto G
cM:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dC
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dD
	gM = 12
	gN = *(*int32)(unsafe.Add(a, uint32(bf+gM)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	dE = *(*int32)(unsafe.Add(a, uint32(gO+16)))
	gP = *(*int32)(unsafe.Add(a, uint32(dE+44)))
	pi = *(*int32)(unsafe.Add(a, uint32(gO+gM)))
	gQ = base.B2i32(gP != pi)
	if gQ == dD {
		goto ea
	}
	dF = dD
	gS = gQ
eb:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dF
	X = bf
	dG = dF
	aT = gN
	bQ = dE
	ap = gP
	bR = gS
	goto cN
ea:
	gR = dE + 48
	pj = *(*int32)(unsafe.Add(a, uint32(gR)))
	dF = pj
	gS = gR
	goto eb
cO:
	m.StepsLeft = b - 1
	pl = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		o = k
		p = X
		q = c
		r = e
		s = dG
		t = aT
		u = bQ
		v = ap
		w = bR
		x = 9
		goto a
	}
	af = pl
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	goto cR
cS:
	pp = m.G1
	if pp == 2 {
		goto ec
	}
	n = af
	gU = 0
ed:
	pw = m.G0
	px = m.G1
	if px != 0 {
		goto ee
	}
	dH = pw
ef:
	py = m.G1
	pz = m.G1
	if pz == 2 {
		goto eg
	}
	gV = 0
eh:
	if base.B2i32(py == 0)|base.B2i32(gV == 0) != 0 {
		goto ei
	}
	gX = n
ej:
	pJ = m.G1
	if pJ == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pT = m.G1
	if pT == 1 {
		o = k
		p = X
		q = c
		r = e
		s = af
		t = aT
		u = bQ
		v = ap
		w = bR
		x = 10
		goto a
	}
	aq = gZ
	goto cT
el:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = 0
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = n
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = dH
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 8
	gZ = 0
	goto I
ec:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 8
	pt = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(gT)))
	pv = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	n = pu
	gU = pv
	goto ed
ee:
	dH = gU
	goto ef
eg:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	gV = pF
	goto eh
ei:
	pG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	switch pG {
	case 0:
		goto em
	case 1:
		goto en
	default:
	case 3:
		goto eo
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	pI = m.G1
	if pI == 1 {
		goto el
	}
	gX = dI
	goto ej
em:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = n
	*(*int32)(unsafe.Add(a, uint32(n+4))) = n + 24584
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 8
	*(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	m.StepsLeft = b - 1
	Fn8223(m, n)
	a = m.M
	b = m.StepsLeft
	dI = -1
	goto q
eo:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	dI = pH
	goto q
en:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = 2
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = gW
	dI = gW
	goto q
ek:
	m.G0 = dH
	gZ = gX
	goto I
cU:
	bg = bQ
	goto cV
cW:
	if bg != 0 {
		bW = k
		dP = bg
		goto c1
	}
	pW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = pW
	goto cX
cY:
	bh = 0
	pY = m.G1
	if pY == 2 {
		goto ep
	}
	bU = bS
	g0 = bh
	g1 = bh
	g2 = bh
eq:
	p7 = m.G1
	if p7 == 2 {
		goto er
	}
	g3 = bh
es:
	qe = m.G1
	qf = m.G1
	if qf != 0 {
		goto et
	}
	g4 = 12
	g5 = *(*int32)(unsafe.Add(a, uint32(bU+g4)))
	g6 = 16
	g7 = g5 + g6
	qg = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+g6)))
	qh = *(*int32)(unsafe.Add(a, uint32(ha+44)))
	qi = *(*int32)(unsafe.Add(a, uint32(g9+g4)))
	if qh == qi {
		goto eu
	}
	dJ = g8
ev:
	hb = *(*int32)(unsafe.Add(a, uint32(g5+20)))
	dK = qg
	dL = hb
	dM = dJ
	hc = base.B2i32(dJ == hb)
ew:
	if hc != 0 {
		goto ex
	}
	hd = 1
ey:
	dN = 0
	qk = m.G1
	if base.B2i32(qk == dN)|base.B2i32(g3 == dN) != 0 {
		goto ez
	}
	he = dN
eA:
	if he != 0 {
		goto eB
	}
eC:
	qm = m.G1
	if qm == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qw = m.G1
	if qw == 1 {
		o = bS
		p = X
		q = c
		r = e
		s = af
		t = aT
		u = bg
		v = ap
		w = aq
		x = 11
		goto a
	}
	dO = hf
	goto cZ
ep:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 16
	p2 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(p2)))
	p3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	p4 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = p3
	g0 = p6
	g1 = p4
	g2 = p5
	goto eq
eE:
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = 0
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 4
	qs = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dK
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + 16
	hf = 0
	goto J
er:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	g3 = qd
	goto es
et:
	dK = g0
	dL = g1
	dM = g2
	hc = bh
	goto ew
eu:
	qj = *(*int32)(unsafe.Add(a, uint32(ha+48)))
	dJ = qj
	goto ev
ex:
	hd = qe
	goto ey
ez:
	he = hd
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn7443(m, dL, dM)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		goto eE
	}
	goto eC
eD:
	hf = dK
	goto J
c0:
	qy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = af
	bY = aT
	dS = dO
	bZ = qy
	goto c8
c2:
	hg = c + 28
	*(*int32)(unsafe.Add(a, uint32(X+12))) = hg
	bX = c + 16
	dQ = hg
	goto c3
c4:
	m.StepsLeft = b - 1
	qB = Fn5031(m, bX, bW)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		o = bW
		p = X
		q = c
		r = e
		s = bX
		t = dQ
		u = dP
		v = ap
		w = aq
		x = 12
		goto a
	}
	dR = qB
	goto c5
c6:
	hh = bX
	hi = dQ
	hj = dP
	hk = dR
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint32(bZ+12))) = bY
	qH = m.G0
	dT = qH - 16
	m.G0 = dT
	if ar == 0 {
		goto r
	}
	qI = *(*int32)(unsafe.Add(a, _consts[29]))
	if qI != 0 {
		goto eF
	}
	m.StepsLeft = b - 1
	Fn8210(m, ar)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = dT + 16
	dW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	qN = *(*int32)(unsafe.Add(a, uint32(dW+20)))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if !(5 <= uint32(qO)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, qN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, dW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	if aq != 0 {
		hJ = bZ
		d8 = X
		hK = c
		hL = e
		hM = ar
		hN = bY
		d9 = dS
		hO = ap
		hP = aq
		goto dk
	}
	m.G0 = c - -64
	hU = e
	goto C
eF:
	hl = *(*int32)(unsafe.Add(a, _consts[30]))
	if hl == 0 {
		goto eG
	}
	bi = hl
eH:
	if bi == 0 {
		b0 = bi
		goto h
	}
	qK = *(*int32)(unsafe.Add(a, _consts[31]))
	if qK != 0 {
		b0 = bi
		goto h
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bi+328)))
	m.StepsLeft = b - 1
	Fn2890(m, qL, ar)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	m.StepsLeft = b - 1
	qM = Fn2800(m, b0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, qM, ar)
	a = m.M
	b = m.StepsLeft
	goto r
eG:
	dU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = dU
	dV = 0
	if dU == dV {
		b0 = dV
		goto h
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dU+28)))
	if hm == 0 {
		b0 = dV
		goto h
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(hm+12)))
	bi = qJ
	goto eH
db:
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = qQ
	goto dc
dd:
	bl = 0
	qS = m.G1
	if qS == 2 {
		goto eI
	}
	b5 = aU
	hn = bl
	ho = bl
	hp = bl
eJ:
	q1 = m.G1
	if q1 == 2 {
		goto eK
	}
	hq = bl
eL:
	q8 = m.G1
	q9 = m.G1
	if q9 != 0 {
		goto eM
	}
	hr = 12
	hs = *(*int32)(unsafe.Add(a, uint32(b5+hr)))
	ht = 16
	hu = hs + ht
	ra = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+ht)))
	rb = *(*int32)(unsafe.Add(a, uint32(hx+44)))
	rc = *(*int32)(unsafe.Add(a, uint32(hw+hr)))
	if rb == rc {
		goto eN
	}
	dY = hv
eO:
	hy = *(*int32)(unsafe.Add(a, uint32(hs+20)))
	dZ = ra
	d0 = hy
	d1 = dY
	hz = base.B2i32(dY == hy)
eP:
	if hz != 0 {
		goto eQ
	}
	hA = 1
eR:
	d2 = 0
	re = m.G1
	if base.B2i32(re == d2)|base.B2i32(hq == d2) != 0 {
		goto eS
	}
	hB = d2
eT:
	if hB != 0 {
		goto eU
	}
eV:
	rg = m.G1
	if rg == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rq = m.G1
	if rq == 1 {
		o = dX
		p = as
		q = aU
		r = bj
		s = ag
		t = b1
		u = b2
		v = bk
		w = b3
		x = 13
		goto a
	}
	b7 = hC
	goto de
eI:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 16
	qW = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(qW)))
	qX = *(*int32)(unsafe.Add(a, uint32(b4)))
	qY = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	q0 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = qX
	hn = q0
	ho = qY
	hp = qZ
	goto eJ
eX:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dZ
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 16
	hC = 0
	goto K
eK:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	hq = q7
	goto eL
eM:
	dZ = hn
	d0 = ho
	d1 = hp
	hz = bl
	goto eP
eN:
	rd = *(*int32)(unsafe.Add(a, uint32(hx+48)))
	dY = rd
	goto eO
eQ:
	hA = q8
	goto eR
eS:
	hB = hA
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn7443(m, d0, d1)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto eX
	}
	goto eV
eW:
	hC = dZ
	goto K
df:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = bk
	rs = m.G0
	d3 = rs - 16
	m.G0 = d3
	if ag == 0 {
		goto s
	}
	rt = *(*int32)(unsafe.Add(a, _consts[29]))
	if rt != 0 {
		goto eY
	}
	m.StepsLeft = b - 1
	Fn8210(m, ag)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = d3 + 16
	ry = *(*int32)(unsafe.Add(a, uint32(as+20)))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if !(5 <= uint32(rz)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, ry)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, as)
	a = m.M
	b = m.StepsLeft
	goto dg
eY:
	hD = *(*int32)(unsafe.Add(a, _consts[30]))
	if hD == 0 {
		goto eZ
	}
	bm = hD
e0:
	if bm == 0 {
		b8 = bm
		goto i
	}
	rv = *(*int32)(unsafe.Add(a, _consts[31]))
	if rv != 0 {
		b8 = bm
		goto i
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	m.StepsLeft = b - 1
	Fn2890(m, rw, ag)
	a = m.M
	b = m.StepsLeft
	goto s
i:
	m.StepsLeft = b - 1
	rx = Fn2800(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, rx, ag)
	a = m.M
	b = m.StepsLeft
	goto s
eZ:
	d4 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = d4
	d5 = 0
	if d4 == d5 {
		b8 = d5
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d4+28)))
	if hE == 0 {
		b8 = d5
		goto i
	}
	ru = *(*int32)(unsafe.Add(a, uint32(hE+12)))
	bm = ru
	goto e0
dh:
	rB = m.G1
	if rB == 2 {
		goto e1
	}
	d6 = bj
e2:
	rI = m.G1
	if rI == 2 {
		goto e3
	}
	hF = 0
e4:
	rP = m.G1
	if rP == 0 {
		goto e5
	}
	d7 = d6
e6:
	rR = m.G1
	hH = 0
	if base.B2i32(rR == hH)|base.B2i32(hF == hH) != 0 {
		goto e7
	}
e8:
	rT = m.G1
	if rT == 0 {
		goto e9
	}
fa:
	r4 = m.G1
	if r4 == 1 {
		o = b7
		p = as
		q = aU
		r = bj
		s = ag
		t = b1
		u = b2
		v = bk
		w = b3
		x = 14
		goto a
	}
	goto di
e1:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	d6 = rH
	goto e2
fb:
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = 0
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	hI = 4
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + hI
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = d7
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + hI
	goto fa
e3:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 4
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	hF = rO
	goto e4
e5:
	hG = *(*int32)(unsafe.Add(a, uint32(d6+12)))
	*(*int32)(unsafe.Add(a, uint32(hG+16))) = b7
	rQ = *(*int32)(unsafe.Add(a, uint32(hG+8)))
	d7 = rQ
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn8012(m, d7)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		goto fb
	}
	goto e8
e9:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	r7 = m.G1
	if r7 == 2 {
		goto fc
	}
	ea = d8
fd:
	se = m.G1
	if se == 2 {
		goto fe
	}
	hQ = 0
ff:
	sl = m.G1
	if sl == 0 {
		goto fg
	}
	eb = ea
fh:
	sn = m.G1
	hS = 0
	if base.B2i32(sn == hS)|base.B2i32(hQ == hS) != 0 {
		goto fi
	}
fj:
	sp = m.G1
	if sp == 0 {
		goto fk
	}
fl:
	sA = m.G1
	if sA == 1 {
		o = hJ
		p = d8
		q = hK
		r = hL
		s = hM
		t = hN
		u = d9
		v = hO
		w = hP
		x = 15
		goto a
	}
	goto dm
fc:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	ea = sd
	goto fd
fm:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = 0
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	hT = 4
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + hT
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = eb
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + hT
	goto fl
fe:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 4
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	hQ = sk
	goto ff
fg:
	hR = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	*(*int32)(unsafe.Add(a, uint32(hR+16))) = d9
	sm = *(*int32)(unsafe.Add(a, uint32(hR+8)))
	eb = sm
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn8012(m, eb)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		goto fm
	}
	goto fj
fk:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	eX = aM
	eY = ec
	ct = 3
	goto A
bM:
	bn = base.B2i32(z == 0)
	b9 = 1
	goto bN
bO:
	if bn != 0 {
		a1 = bn
		a2 = z
		a3 = b9
		goto e
	}
	if z&3 != 0 {
		a1 = bn
		a2 = z
		a3 = b9
		goto e
	}
	ed = 1
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	ee = sP & ed
	if ee != 0 {
		a1 = ee
		a2 = z
		a3 = ed
		goto e
	}
	ef = ee
	aV = ed
	goto bP
bQ:
	hV = 0
	m.StepsLeft = b - 1
	sR = Fn5014(m, z, 3028, hV, hV)
	a = m.M
	b = m.StepsLeft
	hW = 1
	sS = m.G1
	if sS == hW {
		cv = ef
		cw = z
		cx = ae
		cy = aV
		cz = hW
		goto f
	}
	ca = sR
	goto bR
bS:
	hX = base.B2i32(ca == 0)
	if ca == 0 {
		a1 = hX
		a2 = z
		a3 = aV
		goto e
	}
	eg = hX
	goto bT
bU:
	at = 0
	sV = m.G1
	if sV == 2 {
		goto fn
	}
	eh = at
	hY = at
	A = z
	hZ = at
	S = at
	aW = at
	cb = at
	R = aN
fo:
	s8 = m.G1
	if s8 == 2 {
		goto fp
	}
	F = at
fq:
	tf = m.G1
	if tf == 0 {
		goto fr
	}
	d = hY
	aX = hZ
fs:
	th = m.G1
	h1 = 0
	if base.B2i32(th == h1)|base.B2i32(F == h1) != 0 {
		goto ft
	}
	en = eh
fu:
	tN = m.G1
	if tN == 0 {
		goto fv
	}
	cc = en
fw:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(F == 1) != 0 {
		goto fx
	}
	eo = cc
fy:
	tS = m.G1
	if tS == 0 {
		goto fz
	}
	bo = eo
	ce = cb
fA:
	tV = m.G1
	if bo != 0 {
		goto fB
	}
	ib = 1
fC:
	if ib != 0 {
		goto fD
	}
	iX = bo
	iY = A
	eR = aX
	iZ = S
	i0 = aW
	i1 = ce
	i2 = R
fE:
	wm = m.G1
	if wm == 0 {
		goto fF
	}
	i3 = iX
	i4 = iY
	i5 = eR
	eS = iZ
	i6 = i0
	i7 = i1
	eT = i2
fG:
	wn = m.G1
	if base.B2i32(wn == 0)|base.B2i32(F == 11) != 0 {
		goto fH
	}
fI:
	wS = m.G1
	if wS == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	w2 = m.G1
	if w2 == 1 {
		cv = eg
		cw = z
		cx = ae
		cy = aV
		cz = 2
		goto f
	}
	cs = jc
	goto bV
fn:
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY - 32
	sZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	s1 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	s3 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	s4 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	s5 = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	s6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eh = s7
	hY = s1
	A = s0
	hZ = s2
	S = s5
	aW = s4
	cb = s3
	R = s6
	goto fo
b:
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = O
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 4
	wY = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = J
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 + 32
	jc = 0
	goto L
fp:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	F = te
	goto fq
fr:
	tg = m.G0
	h0 = tg + -64
	m.G0 = h0
	d = h0
	aX = 0
	goto fs
ft:
	ei = 0
	ti = m.G1
	if ti == 2 {
		goto fK
	}
	ej = ei
	ek = ei
fL:
	tp = m.G1
	if tp == 2 {
		goto fM
	}
	el = ei
fN:
	tw = m.G1
	h3 = 0
	if base.B2i32(tw == h3)|base.B2i32(el == h3) != 0 {
		goto fO
	}
	em = ek
fP:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(el == 1) != 0 {
		goto fQ
	}
	aY = ej
fR:
	tC = m.G1
	if tC == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	tM = m.G1
	if tM == 1 {
		G = eh
		H = A
		I = aX
		J = S
		K = aW
		L = cb
		N = R
		O = 0
		goto b
	}
	en = h8
	goto fu
fK:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 8
	tm = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(tm)))
	tn = *(*int32)(unsafe.Add(a, uint32(h2)))
	to = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	ej = tn
	ek = to
	goto fL
N:
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = h6
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 4
	tI = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = ej
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = h5
	tJ = m.G2
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tL + 8
	h8 = 0
	goto M
fM:
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts - 4
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	el = tv
	goto fN
fO:
	m.StepsLeft = b - 1
	tx = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		h5 = ek
		h6 = 0
		goto N
	}
	em = tx
	goto fP
fQ:
	m.StepsLeft = b - 1
	tA = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	tB = m.G1
	if tB == h4 {
		h5 = em
		h6 = h4
		goto N
	}
	aY = tA
	goto fR
fS:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = em
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(aY))) = 770
	h8 = aY
	goto M
fv:
	h9 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+61)) = uint16(h9)
	tO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(tO)
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = en
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(h9)
	cc = d + 48
	goto fw
fx:
	m.StepsLeft = b - 1
	tQ = Fn5030(m, A, cc)
	a = m.M
	b = m.StepsLeft
	ia = 1
	tR = m.G1
	if tR == ia {
		G = cc
		H = A
		I = aX
		J = S
		K = aW
		L = cb
		N = R
		O = ia
		goto b
	}
	eo = tQ
	goto fy
fz:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	tT = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if !(5 <= uint32(tU)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, tT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, cd)
	a = m.M
	b = m.StepsLeft
	bo = base.B2i32(eo == 0)
	ce = cd
	goto fA
fB:
	ib = tV
	goto fC
fD:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(F == 2) != 0 {
		goto fT
	}
	f = aX
fU:
	tZ = m.G1
	if tZ == 0 {
		goto fV
	}
	Z = bo
	bp = aW
	au = ce
fW:
	t1 = m.G1
	if bp != 0 {
		goto fX
	}
	ie = 1
fY:
	if ie != 0 {
		goto fZ
	}
	cg = bp
f0:
	ua = m.G1
	ub = m.G1
	if ub != 0 {
		goto f1
	}
	bq = base.B2i32(Z == 0)
f2:
	if bq != 0 {
		goto f3
	}
	ih = 1
f4:
	if ih != 0 {
		goto f5
	}
	er = bq
f6:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(F == 6) != 0 {
		goto f7
	}
	ex = Z
f8:
	uM = m.G1
	if uM == 0 {
		goto f9
	}
	eA = ex
	ch = S
	ci = cg
	a0 = er
	aa = R
ga:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(F == 7) != 0 {
		goto gb
	}
	ai = eA
gc:
	uU = m.G1
	if uU == 0 {
		goto gd
	}
ge:
	uV = m.G1
	if base.B2i32(uV == 0)|base.B2i32(F == 8) != 0 {
		goto gf
	}
	av = ci
gg:
	vr = m.G1
	if vr != 0 {
		goto gh
	}
	bt = base.B2i32(av == 0)
gi:
	vs = m.G1
	if vs == 0 {
		goto gj
	}
	cj = A
gk:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(F == 9) != 0 {
		goto gl
	}
	eI = bt
gm:
	v4 = m.G1
	if v4 == 0 {
		goto gn
	}
	cn = cj
	eJ = eI
gp:
	v6 = m.G1
	if v6 == 0 {
		goto gq
	}
	co = ai
	eK = a0
gr:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(F == 10) != 0 {
		goto gs
	}
	eL = cn
gt:
	wa = m.G1
	if wa != 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = eL
	wb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	wc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iR = wb
	iS = 0
	iT = wc
	iU = aa
gv:
	aw = iR
	eM = iS
	cp = iT
	cq = iU
gw:
	wd = m.G1
	if wd == 0 {
		goto gx
	}
gy:
	iX = aw
	iY = cq
	eR = f
	iZ = eM
	i0 = av
	i1 = cp
	i2 = aa
	goto fE
fT:
	ic = 1
	m.StepsLeft = b - 1
	tX = Fn2827(m, ic, 36)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == ic {
		G = bo
		H = A
		I = aX
		J = S
		K = aW
		L = ce
		N = R
		O = 2
		goto b
	}
	f = tX
	goto fU
fV:
	id = *(*int32)(unsafe.Add(a, uint32(d)+52))
	t0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Z = t0
	bp = base.B2i32(id == 0)
	au = id
	goto fW
fX:
	ie = t1
	goto fY
fZ:
	t2 = m.G1
	if base.B2i32(t2 == 0)|base.B2i32(F == 3) != 0 {
		goto gz
	}
	cf = bp
gA:
	t5 = m.G1
	if t5 == 0 {
		goto gB
	}
gC:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(F == 4) != 0 {
		goto gD
	}
	ep = cf
gE:
	t9 = m.G1
	if t9 == 0 {
		goto gF
	}
gG:
	cg = ep
	goto f0
gz:
	m.StepsLeft = b - 1
	t3 = Fn2889(m, au, 56)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = bp
		L = au
		N = R
		O = 3
		goto b
	}
	cf = t3
	goto gA
gB:
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	goto gC
gD:
	ig = 4
	m.StepsLeft = b - 1
	t7 = Fn2889(m, au, ig)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = cf
		L = au
		N = R
		O = ig
		goto b
	}
	ep = t7
	goto gE
gF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ep
	goto gG
f1:
	bq = au
	goto f2
f3:
	ih = ua
	goto f4
f5:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(F == 5) != 0 {
		goto gH
	}
	eq = bq
gI:
	uf = m.G1
	if uf == 0 {
		goto gJ
	}
gK:
	er = eq
	goto f6
gH:
	m.StepsLeft = b - 1
	ud = Fn2889(m, Z, 4)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = cg
		L = bq
		N = R
		O = 5
		goto b
	}
	eq = ud
	goto gI
gJ:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eq
	goto gK
f7:
	es = 0
	uh = m.G1
	if uh == 2 {
		goto gL
	}
	et = es
	eu = es
gM:
	uo = m.G1
	if uo == 2 {
		goto gN
	}
	ev = es
gO:
	uv = m.G1
	ij = 0
	if base.B2i32(uv == ij)|base.B2i32(ev == ij) != 0 {
		goto gP
	}
	ew = eu
gQ:
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(ev == 1) != 0 {
		goto gR
	}
	aZ = et
gS:
	uB = m.G1
	if uB == 0 {
		goto gT
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	uL = m.G1
	if uL == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = cg
		L = er
		N = R
		O = 6
		goto b
	}
	ex = io
	goto f8
gL:
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk - 8
	ul = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ul)))
	um = *(*int32)(unsafe.Add(a, uint32(ii)))
	un = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	et = um
	eu = un
	goto gM
P:
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = im
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 4
	uH = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(in))) = et
	*(*int32)(unsafe.Add(a, uint32(in)+4)) = il
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 8
	io = 0
	goto O
gN:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 4
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	ev = uu
	goto gO
gP:
	m.StepsLeft = b - 1
	uw = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		il = eu
		im = 0
		goto P
	}
	ew = uw
	goto gQ
gR:
	m.StepsLeft = b - 1
	uz = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	ik = 1
	uA = m.G1
	if uA == ik {
		il = ew
		im = ik
		goto P
	}
	aZ = uz
	goto gS
gT:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = ew
	*(*int64)(unsafe.Add(a, uint32(aZ)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 770
	io = aZ
	goto O
f9:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ex
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	br = 0
	*(*int32)(unsafe.Add(a, uint32(d)+41)) = br
	uN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(uN)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = br
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br
	ip = 12
	iq = *(*int32)(unsafe.Add(a, uint32(bs+ip)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ir+16)))
	uO = *(*int32)(unsafe.Add(a, uint32(ey+44)))
	uP = *(*int32)(unsafe.Add(a, uint32(ir+ip)))
	is = base.B2i32(uO != uP)
	if is == br {
		goto gU
	}
	ez = br
gV:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ez
	eA = ez
	ch = ey
	ci = is
	a0 = iq
	aa = bs
	goto ga
gU:
	uQ = *(*int32)(unsafe.Add(a, uint32(ey+48)))
	ez = uQ
	goto gV
gb:
	m.StepsLeft = b - 1
	uS = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	uT = m.G1
	if uT == 1 {
		G = eA
		H = A
		I = f
		J = ch
		K = ci
		L = a0
		N = aa
		O = 7
		goto b
	}
	ai = uS
	goto gc
gd:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	goto ge
gf:
	uW = m.G1
	if uW == 2 {
		goto gW
	}
	y = ai
	iu = 0
gX:
	u3 = m.G0
	u4 = m.G1
	if u4 != 0 {
		goto gY
	}
	eB = u3
gZ:
	u5 = m.G1
	u6 = m.G1
	if u6 == 2 {
		goto g0
	}
	iv = 0
g1:
	if base.B2i32(u5 == 0)|base.B2i32(iv == 0) != 0 {
		goto g2
	}
	ix = y
g3:
	vg = m.G1
	if vg == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	vq = m.G1
	if vq == 1 {
		G = ai
		H = A
		I = f
		J = ch
		K = ci
		L = a0
		N = aa
		O = 8
		goto b
	}
	av = iz
	goto gg
g5:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = 0
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = y
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = eB
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 8
	iz = 0
	goto Q
gW:
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ - 8
	u0 = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(u0)))
	u1 = *(*int32)(unsafe.Add(a, uint32(it)))
	u2 = *(*int32)(unsafe.Add(a, uint32(it)+4))
	y = u1
	iu = u2
	goto gX
gY:
	eB = iu
	goto gZ
g0:
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 - 4
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	iv = vc
	goto g1
g2:
	vd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	switch vd {
	case 0:
		goto g6
	case 1:
		goto g7
	default:
	case 3:
		goto g8
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vf = m.G1
	if vf == 1 {
		goto g5
	}
	ix = eC
	goto g3
g6:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = y
	*(*int32)(unsafe.Add(a, uint32(y+4))) = y + 24584
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 8
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[27]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[28])) = y
	m.StepsLeft = b - 1
	Fn8223(m, y)
	a = m.M
	b = m.StepsLeft
	eC = -1
	goto t
g8:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))) = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	ve = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	eC = ve
	goto t
g7:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))) = 2
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = iw
	eC = iw
	goto t
g4:
	m.G0 = eB
	iz = ix
	goto Q
gh:
	bt = ch
	goto gi
gj:
	if bt != 0 {
		cn = A
		eJ = bt
		goto gp
	}
	vt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cj = vt
	goto gk
gl:
	bu = 0
	vv = m.G1
	if vv == 2 {
		goto g9
	}
	cl = cj
	iA = bu
	iB = bu
	iC = bu
ha:
	vE = m.G1
	if vE == 2 {
		goto hb
	}
	iD = bu
hc:
	vL = m.G1
	vM = m.G1
	if vM != 0 {
		goto hd
	}
	iE = 12
	iF = *(*int32)(unsafe.Add(a, uint32(cl+iE)))
	iG = 16
	iH = iF + iG
	vN = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(iH))) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ+iG)))
	vO = *(*int32)(unsafe.Add(a, uint32(iK+44)))
	vP = *(*int32)(unsafe.Add(a, uint32(iJ+iE)))
	if vO == vP {
		goto he
	}
	eD = iI
hf:
	iL = *(*int32)(unsafe.Add(a, uint32(iF+20)))
	eE = vN
	eF = iL
	eG = eD
	iM = base.B2i32(eD == iL)
hg:
	if iM != 0 {
		goto hh
	}
	iN = 1
hi:
	eH = 0
	vR = m.G1
	if base.B2i32(vR == eH)|base.B2i32(iD == eH) != 0 {
		goto hj
	}
	iO = eH
hk:
	if iO != 0 {
		goto hl
	}
hm:
	vT = m.G1
	if vT == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	v3 = m.G1
	if v3 == 1 {
		G = ai
		H = cj
		I = f
		J = bt
		K = av
		L = a0
		N = aa
		O = 9
		goto b
	}
	eI = iP
	goto gm
g9:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 16
	vz = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(vz)))
	vA = *(*int32)(unsafe.Add(a, uint32(ck)))
	vB = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	vC = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	vD = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	cl = vA
	iA = vD
	iB = vB
	iC = vC
	goto ha
ho:
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = 0
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + 4
	vZ = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = eE
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + 16
	iP = 0
	goto R
hb:
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH - 4
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	iD = vK
	goto hc
hd:
	eE = iA
	eF = iB
	eG = iC
	iM = bu
	goto hg
he:
	vQ = *(*int32)(unsafe.Add(a, uint32(iK+48)))
	eD = vQ
	goto hf
hh:
	iN = vL
	goto hi
hj:
	iO = iN
	goto hk
hl:
	m.StepsLeft = b - 1
	Fn7443(m, eF, eG)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		goto ho
	}
	goto hm
hn:
	iP = eE
	goto R
gn:
	v5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aw = ai
	eM = eI
	cp = a0
	cq = v5
	goto gw
gq:
	iQ = d + 8
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = iQ
	co = d + 36
	eK = iQ
	goto gr
gs:
	m.StepsLeft = b - 1
	v8 = Fn5031(m, co, cn)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		G = co
		H = cn
		I = f
		J = eJ
		K = av
		L = eK
		N = aa
		O = 10
		goto b
	}
	eL = v8
	goto gt
gu:
	iR = co
	iS = eJ
	iT = eK
	iU = eL
	goto gv
gx:
	*(*int32)(unsafe.Add(a, uint32(cq+12))) = cp
	we = m.G0
	eN = we - 16
	m.G0 = eN
	if aw == 0 {
		goto u
	}
	wf = *(*int32)(unsafe.Add(a, _consts[29]))
	if wf != 0 {
		goto hp
	}
	m.StepsLeft = b - 1
	Fn8210(m, aw)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = eN + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	wk = *(*int32)(unsafe.Add(a, uint32(eQ+20)))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if !(5 <= uint32(wl)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, wk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, eQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	if av != 0 {
		i3 = aw
		i4 = cq
		i5 = f
		eS = eM
		i6 = av
		i7 = cp
		eT = aa
		goto fG
	}
	goto gy
hp:
	iV = *(*int32)(unsafe.Add(a, _consts[30]))
	if iV == 0 {
		goto hq
	}
	bv = iV
hr:
	if bv == 0 {
		cr = bv
		goto j
	}
	wh = *(*int32)(unsafe.Add(a, _consts[31]))
	if wh != 0 {
		cr = bv
		goto j
	}
	wi = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	m.StepsLeft = b - 1
	Fn2890(m, wi, aw)
	a = m.M
	b = m.StepsLeft
	goto u
j:
	m.StepsLeft = b - 1
	wj = Fn2800(m, cr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, wj, aw)
	a = m.M
	b = m.StepsLeft
	goto u
hq:
	eO = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = eO
	eP = 0
	if eO == eP {
		cr = eP
		goto j
	}
	iW = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	if iW == 0 {
		cr = eP
		goto j
	}
	wg = *(*int32)(unsafe.Add(a, uint32(iW+12)))
	bv = wg
	goto hr
fF:
	m.G0 = d - -64
	jc = eR
	goto L
fH:
	wo = m.G1
	if wo == 2 {
		goto hs
	}
	eU = eT
ht:
	wv = m.G1
	if wv == 2 {
		goto hu
	}
	i8 = 0
hv:
	wC = m.G1
	if wC == 0 {
		goto hw
	}
	eV = eU
hx:
	wE = m.G1
	ja = 0
	if base.B2i32(wE == ja)|base.B2i32(i8 == ja) != 0 {
		goto hy
	}
hz:
	wG = m.G1
	if wG == 0 {
		goto hA
	}
hB:
	wR = m.G1
	if wR == 1 {
		G = i3
		H = i4
		I = i5
		J = eS
		K = i6
		L = i7
		N = eT
		O = 11
		goto b
	}
	goto fI
hs:
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr - 4
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	eU = wu
	goto ht
hC:
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = 0
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	jb = 4
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL + jb
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = eV
	wO = m.G2
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = wQ + jb
	goto hB
hu:
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy - 4
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	i8 = wB
	goto hv
hw:
	i9 = *(*int32)(unsafe.Add(a, uint32(eU+12)))
	*(*int32)(unsafe.Add(a, uint32(i9+16))) = eS
	wD = *(*int32)(unsafe.Add(a, uint32(i9+8)))
	eV = wD
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn8012(m, eV)
	a = m.M
	b = m.StepsLeft
	wF = m.G1
	if wF == 1 {
		goto hC
	}
	goto hz
hA:
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if cs == 0 {
		jh = cs
		ax = z
		ji = aV
		goto b4
	}
	jd = 10
	je = 2
	goto bX
bY:
	w5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w5 != 0 {
		eX = a1
		eY = a2
		ct = a3
		goto A
	}
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(aN))) = eW
	w7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(w7)
	goto b2
b3:
	*(*uint8)(unsafe.Add(a, uint32(ae+20))) = uint8(ct)
	m.G0 = a9 + 16
	goto B
b5:
	xa = *(*int32)(unsafe.Add(a, _consts[47]))
	if ax == 0 {
		goto S
	}
	if ax&3 != 0 {
		goto S
	}
	xb = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	cu = xb
v:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu
	eZ = xa
	goto b6
S:
	switch ax {
	case 0:
		jk = 18652948
		goto hD
	default:
	case 2:
		goto hE
	case 6:
		goto hF
	}
	if ax&1 != 0 {
		goto hG
	}
	jj = 18654428
hH:
	jk = jj
hD:
	xe = *(*int32)(unsafe.Add(a, uint32(jk)))
	cu = xe
	goto v
hF:
	xd = *(*int32)(unsafe.Add(a, _consts[48]))
	cu = xd
	goto v
hE:
	xc = *(*int32)(unsafe.Add(a, _consts[49]))
	cu = xc
	goto v
hG:
	jj = 18652876
	goto hH
b7:
	m.StepsLeft = b - 1
	Fn2345(m, eZ, 16924192, a9)
	a = m.M
	b = m.StepsLeft
	xg = m.G1
	if xg == 1 {
		cv = jh
		cw = ax
		cx = eZ
		cy = ji
		cz = 3
		goto f
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	xt = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	*(*int32)(unsafe.Add(a, uint32(c5))) = xt
	cA = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	xu = m.G0
	e0 = xu - 16
	m.G0 = e0
	if cA == 0 {
		goto w
	}
	xv = *(*int32)(unsafe.Add(a, _consts[29]))
	if xv != 0 {
		goto hI
	}
	m.StepsLeft = b - 1
	Fn8210(m, cA)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = e0 + 16
	m.G0 = aK + 32
	m.StepsLeft = b
	return h
hI:
	jl = *(*int32)(unsafe.Add(a, _consts[30]))
	if jl == 0 {
		goto hJ
	}
	bw = jl
hK:
	if bw == 0 {
		cB = bw
		goto k
	}
	xx = *(*int32)(unsafe.Add(a, _consts[31]))
	if xx != 0 {
		cB = bw
		goto k
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bw+328)))
	m.StepsLeft = b - 1
	Fn2890(m, xy, cA)
	a = m.M
	b = m.StepsLeft
	goto w
k:
	m.StepsLeft = b - 1
	xz = Fn2800(m, cB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, xz, cA)
	a = m.M
	b = m.StepsLeft
	goto w
hJ:
	e1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = e1
	e2 = 0
	if e1 == e2 {
		cB = e2
		goto k
	}
	jm = *(*int32)(unsafe.Add(a, uint32(e1+28)))
	if jm == 0 {
		cB = e2
		goto k
	}
	xw = *(*int32)(unsafe.Add(a, uint32(jm+12)))
	bw = xw
	goto hK
}
func Fn6086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ih, ii, ij, ik, il, V, im, in, io, ip, iq, ir, is, it, iu int32
	var iv, t, fL, fM, cY, fN, bc, fO, fP, bE, B, iw, ix, iy, iz, iA int32
	var iB, iC, C, iD, iE, fQ, cZ, c0, fR, iF, iG, iH, fS, x, K, z int32
	var A, c1, iI, fT, fU, iJ, iK, iL, iM, iN, fV, iO, iP, bF, fW, iQ int32
	var c2, iR, iS, iT, iU, iV, iW, iX, iY, fX, iZ, i0, c3, i1, fY, i2 int32
	var i3, c4, i4, i5, i6, i7, i8, i9, fZ, ja, jb, jc, f0, jd, D, je int32
	var jf, bd, jg, jh, f1, ji, H, jj, jk, jl, aL, jm, bG, jn, be, jo int32
	var f2, f3, jp, jq, a0, jr, js, f4, bH, bI, jt, f5, f6, bJ, bK, ju int32
	var f7, jv, jw, jx, f8, bL, jy, f9, ga, jz, jA, c5, jB, jC, jD, gb int32
	var bM, bN, bO, jE, jF, jG, c6, jH, jI, gc, gd, ge, aq, ar, jJ, bP int32
	var jK, bQ, jL, jM, jN, c7, jO, aM, jP, gf, jQ, gg, jR, gh, gi, c8 int32
	var bR, c9, jS, gj, gk, gl, W, gm, gn, r, c, d, s, v, u, e int32
	var gp, jT, gq, O, bf, E, jU, jV, bg, jW, aN, jX, I, gr, P, as int32
	var gs, jY, bh, gt, gu, bi, jZ, bj, gv, gw, bk, j0, gx, bl, gy, gz int32
	var bm, j1, gA, Q, R, at, j2, bS, da, j3, gB, gC, gD, gE, db, dc int32
	var bT, a1, a2, bU, gF, j4, gG, gH, X, j5, gI, gJ, Y, bV, bn, j6 int32
	var bW, j7, j8, j9, ka, kb, gK, kc, kd, gL, gM, ke, kf, kg, kh, ki int32
	var kj, kk, gN, kl, km, gO, a3, dd, gP, kn, ko, gQ, de, kp, df, kq int32
	var gR, kr, ks, gS, gT, kt, ku, kv, kw, kx, ky, kz, gU, kA, kB, kC int32
	var gV, kD, aO, kE, gW, dg, kF, kG, kH, gX, gY, gZ, g0, kI, F, y int32
	var g1, kJ, bX, kK, kL, au, w, kM, kN, g2, kO, kP, dh, kQ, di, kR int32
	var dj, kS, dk, kT, dl, kU, dm, kV, dn, kW, g3, kX, g4, av, S, kY int32
	var bY, kZ, g5, k0, k1, do, k2, g6, dp, k3, bZ, k4, g7, b0, aP, k5 int32
	var g8, g9, dq, bo, a4, k6, ha, k7, k8, k9, la, lb, lc, hb, ld, le int32
	var bp, bq, lf, lg, lh, li, lj, lk, ll, dr, lm, hc, ln, hd, he, lo int32
	var lp, ds, lq, b1, lr, ls, dt, lt, lu, hf, lv, hg, lw, hh, hi, hj int32
	var lx, ly, lz, lA, lB, lC, hk, lD, lE, lF, du, lG, hl, lH, hm, J int32
	var lI, hn, lJ, ho, dv, b2, lK, hp, G, hq, hr, hs, lL, b3, ht, hu int32
	var br, b4, aw, lM, lN, hv, hw, hx, hy, dw, a5, bs, lO, dx, dy, dz int32
	var hz, dA, dB, hA, lP, T, b5, lQ, lR, lS, lT, b6, aQ, lU, lV, lW int32
	var ao, lX, b7, lY, lZ, b8, l1, l2, l3, hB, dC, hC, l4, l5, dD, dE int32
	var dF, l6, l7, b9, l8, l9, ma, hD, dG, dH, dI, mb, mc, ca, md, me int32
	var mf, hE, dJ, dK, dL, mg, mh, cb, mi, mj, mk, hF, dM, dN, dO, ml int32
	var mm, cc, mn, mo, mp, bt, cd, a6, bu, mq, ce, hG, hH, hI, hJ, dP int32
	var dQ, dR, mr, ms, cf, mt, mu, mv, hK, dS, dT, dU, dV, mw, mx, cg int32
	var my, mz, mA, hL, dW, dX, dY, dZ, mB, mC, ch, mD, mE, mF, hM, d0 int32
	var d1, d2, d3, d4, mG, mH, ci, mI, mJ, mK, hN, d5, d6, d7, d8, d9 int32
	var mL, mM, cj, mN, mO, mP, hO, ea, eb, ec, ed, ee, mQ, mR, ck, mS int32
	var mT, mU, cl, bv, cm, cn, co, cp, mV, hP, mW, mX, hQ, mY, bw, ef int32
	var cq, cr, cs, ct, cu, cv, cw, bx, cx, mZ, m0, m1, eg, m2, eh, hR int32
	var ei, aR, ax, L, ay, aS, aT, az, aU, m3, hS, aA, cy, m4, ej, a7 int32
	var by, m5, ek, el, em, hT, en, bz, hU, m6, eo, hV, bA, cz, m7, hW int32
	var m8, m9, ep, na, nb, eq, er, nc, nd, cA, ne, nf, ng, hX, es, et int32
	var nh, ni, cB, nj, nk, nl, hY, eu, ev, nm, nn, cC, no, np, nq, hZ int32
	var cD, Z, aV, aW, N, aX, cE, ap, aB, aY, nr, ew, a8, bB, ns, ex int32
	var ey, ez, h0, eA, a9, nt, nu, cF, cG, ba, nv, nw, nx, aC, ny, bC int32
	var nz, cH, nA, nB, nC, h1, h2, h3, nD, nE, h4, h5, h6, aZ, aD, aE int32
	var aa, aF, aG, aH, aI, aJ, aK, ab, nF, h7, h8, h9, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, nG, nH, cI, nI, nJ, nK, ia, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, nL, nM, cJ, nN, nO, nP, ib, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, nQ, nR, cK, nS, nT, nU, ic, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, nV, nW, cL, nX, nY, nZ, id int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, n0, n1, cM, n2, n3, n4 int32
	var ie, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, n5, n6, cN, n7, n8 int32
	var n9, fz, cO, cP, cQ, bD, bb, cR, cS, cT, cU, cV, oa, ob, oc, cW int32
	var od, oe, of, ig, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, og, oh int32
	var cX, oi, oj, ok, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, ol int32
	var om, fK, on, oo, op, f, g, h, i, j, k, l, n, o, p, q int32
	var oq, or, os, ot, ou, ov, an, ow, ox, oy int32
	var oz, oA, oB int64
	U = 0
	ih = m.G1
	if ih == 2 {
		goto z
	}
	t = l0
	fL = U
	fM = U
	cY = U
	fN = U
	bc = U
	fO = U
	fP = U
	bE = U
	B = U
A:
	iw = m.G1
	if iw == 2 {
		goto B
	}
	C = U
C:
	iD = m.G1
	if iD == 0 {
		goto D
	}
	x = fL
	K = fM
	z = fN
	A = fO
	c1 = fP
E:
	iI = m.G1
	fT = 0
	if base.B2i32(iI == fT)|base.B2i32(C == fT) != 0 {
		goto F
	}
	D = c1
G:
	je = m.G1
	if je == 0 {
		goto H
	}
	bd = cY
I:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(C == 1) != 0 {
		goto J
	}
	H = bE
K:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(C == 2) != 0 {
		goto L
	}
	aL = bd
M:
	jm = m.G1
	if jm != 0 {
		goto N
	}
	bG = base.B2i32(aL == -1)
O:
	jn = m.G1
	if jn == 0 {
		goto P
	}
	be = bG
Q:
	jo = m.G1
	if jo == 0 {
		goto R
	}
	bH = aL
	bI = be
S:
	jt = m.G1
	if jt == 0 {
		goto T
	}
	bJ = bH
	bK = bI
U:
	ju = m.G1
	if bK != 0 {
		goto V
	}
	f7 = 1
W:
	if f7 != 0 {
		goto X
	}
	bL = bJ
Y:
	jy = m.G1
	if jy == 0 {
		goto Z
	}
	bM = K
	bN = bL
	bO = bK
aa:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(C == 4) != 0 {
		goto ab
	}
	c6 = bN
ac:
	jH = m.G1
	if jH == 0 {
		goto ad
	}
	gd = bM
ae:
	ge = gd
	aq = c6
	ar = bO
af:
	jJ = m.G1
	if jJ != 0 {
		goto ag
	}
	bP = base.B2i32(aq != 1048576)
ah:
	jK = m.G1
	if jK == 0 {
		goto ai
	}
	bQ = bP
aj:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(C == 5) != 0 {
		goto ak
	}
	c7 = bQ
al:
	jO = m.G1
	if jO != 0 {
		goto am
	}
	aM = base.B2i32(c7 == 0)
an:
	jP = m.G1
	if jP == 0 {
		goto ao
	}
	c8 = t
	bR = x
	c9 = aq
ap:
	jS = m.G1
	if jS == 0 {
		goto aq
	}
	gk = ar
	gl = A
ar:
	W = c8
	gm = bR
	gn = aM
	r = C
	c = c9
	d = z
	s = gk
	v = gl
	u = D
	e = H
	gp = B
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = m.G1
	if jT == 0 {
		goto at
	}
	O = gm
	bf = gn
	E = gp
au:
	jU = m.G1
	if jU == 0 {
		goto av
	}
	bg = bf
aw:
	jW = m.G1
	if jW == 0 {
		goto ax
	}
	Y = W
	bV = O
	bn = bg
ay:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(r == 6) != 0 {
		goto az
	}
	aO = Y
aA:
	kE = m.G1
	if kE == 0 {
		goto aB
	}
	dg = bV
aC:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(r == 7) != 0 {
		goto aD
	}
	gX = aO
aE:
	gY = gX
	gZ = dg
	g0 = bn
aF:
	kI = m.G1
	if kI == 0 {
		goto aG
	}
	F = gY
	y = gZ
	g1 = g0
aH:
	kJ = m.G1
	if kJ != 0 {
		goto aI
	}
	bX = base.B2i32(uint32(c) <= uint32(y))
aJ:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	au = bX
	w = E
aL:
	kM = m.G1
	if kM == 0 {
		goto aM
	}
aN:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(r == 8) != 0 {
		goto aO
	}
	dh = y
aP:
	kQ = m.G1
	if kQ == 0 {
		aZ = dh
		aD = au
		aE = r
		aa = c
		aF = d
		aG = s
		aH = v
		aI = u
		aJ = e
		aK = w
		ab = F + 2
		goto e
	}
	di = dh
aQ:
	kR = m.G1
	if kR == 0 {
		goto aR
	}
	dj = di
aS:
	kS = m.G1
	if kS == 0 {
		goto aT
	}
	dk = dj
aU:
	kT = m.G1
	if kT == 0 {
		goto aV
	}
	dl = dk
aW:
	kU = m.G1
	if kU == 0 {
		goto aX
	}
	dm = dl
aY:
	kV = m.G1
	if kV == 0 {
		goto aZ
	}
	dn = dm
a0:
	kW = m.G1
	if kW == 0 {
		goto a1
	}
	g3 = dn
a2:
	kX = m.G1
	if kX != 0 {
		goto a3
	}
	g4 = 27
a4:
	av = g3
	S = g4
c:
	kY = m.G1
	if kY == 0 {
		goto a5
	}
	bY = av
a6:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(r == 9) != 0 {
		goto a7
	}
	do = bY
a8:
	k2 = m.G1
	if k2 == 0 {
		aZ = do
		aD = S
		aE = r
		aa = c
		aF = d
		aG = s
		aH = v
		aI = u
		aJ = e
		aK = w
		ab = F + 2
		goto e
	}
	g6 = do
	dp = S
a9:
	k3 = m.G1
	if k3 != 0 {
		goto ba
	}
	bZ = v & 1
bb:
	k4 = m.G1
	if k4 == 0 {
		goto bc
	}
	b0 = bZ
	aP = dp
bd:
	k5 = m.G1
	if k5 == 0 {
		goto be
	}
	bo = b0
	a4 = v
bf:
	k6 = m.G1
	if a4 != 0 {
		goto bg
	}
	ha = 1
bh:
	if ha != 0 {
		goto bi
	}
	J = u
bj:
	lI = m.G1
	if lI == 0 {
		goto bk
	}
	dv = F
	b2 = bo
bl:
	lK = m.G1
	if b2 != 0 {
		goto bm
	}
	hp = 1
bn:
	if hp != 0 {
		goto bo
	}
	hJ = dv
	dP = b2
	dQ = aP
	dR = a4
bp:
	mr = m.G1
	if mr == 0 {
		goto bq
	}
	cf = hJ
br:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(r == 17) != 0 {
		goto bs
	}
bt:
	mv = m.G1
	if mv == 0 {
		goto bu
	}
	hK = cf
	dS = dP
	dT = dQ
	dU = dR
	dV = J
bv:
	mw = m.G1
	if mw == 0 {
		goto bw
	}
	cg = hK
bx:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(r == 18) != 0 {
		goto by
	}
bz:
	mA = m.G1
	if mA == 0 {
		goto bA
	}
	hL = cg
	dW = dS
	dX = dT
	dY = dU
	dZ = dV
bB:
	mB = m.G1
	if mB == 0 {
		goto bC
	}
	ch = hL
bD:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(r == 19) != 0 {
		goto bE
	}
bF:
	mF = m.G1
	if mF == 0 {
		goto bG
	}
	hM = ch
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = dZ
	d4 = w
bH:
	mG = m.G1
	if mG == 0 {
		goto bI
	}
	ci = hM
bJ:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(r == 20) != 0 {
		goto bK
	}
bL:
	mK = m.G1
	if mK == 0 {
		goto bM
	}
	hN = ci
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = d4
bN:
	mL = m.G1
	if mL == 0 {
		goto bO
	}
	cj = hN
bP:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(r == 21) != 0 {
		goto bQ
	}
bR:
	mP = m.G1
	if mP == 0 {
		goto bS
	}
	hO = cj
	ea = d5
	eb = d6
	ec = d7
	ed = d8
	ee = d9
bT:
	mQ = m.G1
	if mQ == 0 {
		goto bU
	}
	ck = hO
bV:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(r == 22) != 0 {
		goto bW
	}
bX:
	mU = m.G1
	if mU == 0 {
		goto bY
	}
	cl = ck
	bv = ea
	cm = eb
	cn = ec
	co = ed
	cp = ee
bZ:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(r == 23) != 0 {
		goto b0
	}
	hQ = cl
b1:
	mY = m.G1
	if mY == 0 {
		aZ = bv
		aD = cm
		aE = r
		aa = c
		aF = d
		aG = s
		aH = cn
		aI = co
		aJ = e
		aK = cp
		ab = bv
		goto e
	}
	bw = hQ
	ef = bv
	cq = cm
	cr = r
	cs = c
	ct = d
	cu = s
	cv = cn
	cw = co
	bx = e
	cx = cp
b2:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(cr == 24) != 0 {
		goto b3
	}
	eg = ef
b4:
	m2 = m.G1
	if m2 == 0 {
		aZ = eg
		aD = cq
		aE = cr
		aa = cs
		aF = ct
		aG = cu
		aH = cv
		aI = cw
		aJ = bx
		aK = cx
		ab = bw + 2
		goto e
	}
	eh = bw
	hR = eg
	ei = cq
	aR = cr
	ax = cs
	L = ct
	ay = cu
	aS = cv
	aT = cw
	az = bx
	aU = cx
b5:
	m3 = m.G1
	if m3 == 0 {
		goto b6
	}
	aA = eh
	cy = hR
b7:
	m4 = m.G1
	if m4 == 0 {
		goto b8
	}
	bA = cy
	cz = ei
b9:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(aR == 25) != 0 {
		goto ca
	}
	ep = cz
cb:
	na = m.G1
	if na == 0 {
		goto cc
	}
	eq = bA
	er = ep
cd:
	nc = m.G1
	if nc == 0 {
		goto ce
	}
	cA = aA
cf:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aR == 26) != 0 {
		goto cg
	}
ch:
	ng = m.G1
	if ng == 0 {
		goto ci
	}
	hX = cA
	es = eq
	et = er
cj:
	nh = m.G1
	if nh == 0 {
		goto ck
	}
	cB = hX
cl:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aR == 27) != 0 {
		goto cm
	}
cn:
	nl = m.G1
	if nl == 0 {
		goto co
	}
	hY = cB
	eu = es
	ev = et
cp:
	nm = m.G1
	if nm == 0 {
		goto cq
	}
	cC = hY
cr:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(aR == 28) != 0 {
		goto cs
	}
ct:
	nq = m.G1
	if nq == 0 {
		goto cu
	}
	hZ = cC
	cD = eu
	Z = ev
	aV = aR
	aW = ax
	N = L
	aX = ay
	cE = aS
	ap = aT
	aB = az
	aY = aU
cv:
	nr = m.G1
	if nr == 0 {
		goto cw
	}
	cF = hZ
	cG = cD
	ba = cE
cx:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(aV == 29) != 0 {
		goto cy
	}
	aC = cF
cz:
	ny = m.G1
	if ny != 0 {
		goto cA
	}
	bC = base.B2i32(aC == 0)
cB:
	nz = m.G1
	if nz == 0 {
		goto cC
	}
	cH = bC
cD:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(aV == 30) != 0 {
		goto cE
	}
	h1 = aC
cF:
	h2 = h1
	h3 = cH
cG:
	nD = m.G1
	if nD != 0 {
		goto cH
	}
	nE = *(*int32)(unsafe.Add(a, uint32(N)+28))
	h4 = 1
	h5 = 0
	h6 = Z + nE
cI:
	aZ = h3
	aD = Z
	aE = aV
	aa = aW
	aF = N
	aG = h4
	aH = h5
	aI = ap
	aJ = aB
	aK = aY
	ab = h6
e:
	nF = m.G1
	if nF == 0 {
		goto cJ
	}
	h8 = aZ
cK:
	h9 = ab
	eB = h8
	eC = aD
	eD = aE
	eE = aa
	eF = aF
	eG = aG
	eH = aH
	eI = aI
	eJ = aJ
	eK = aK
cL:
	nG = m.G1
	if nG == 0 {
		goto cM
	}
	cI = h9
cN:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(eD == 31) != 0 {
		goto cO
	}
cP:
	nK = m.G1
	if nK == 0 {
		goto cQ
	}
	ia = cI
	eL = eB
	eM = eC
	eN = eD
	eO = eE
	eP = eF
	eQ = eG
	eR = eH
	eS = eI
	eT = eJ
	eU = eK
cR:
	nL = m.G1
	if nL == 0 {
		goto cS
	}
	cJ = ia
cT:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(eN == 32) != 0 {
		goto cU
	}
cV:
	nP = m.G1
	if nP == 0 {
		goto cW
	}
	ib = cJ
	eV = eL
	eW = eM
	eX = eN
	eY = eO
	eZ = eP
	e0 = eQ
	e1 = eR
	e2 = eS
	e3 = eT
	e4 = eU
cX:
	nQ = m.G1
	if nQ == 0 {
		goto cY
	}
	cK = ib
cZ:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(eX == 33) != 0 {
		goto c0
	}
c1:
	nU = m.G1
	if nU == 0 {
		goto c2
	}
	ic = cK
	e5 = eV
	e6 = eW
	e7 = eX
	e8 = eY
	e9 = eZ
	fa = e0
	fb = e1
	fc = e2
	fd = e3
	fe = e4
c3:
	nV = m.G1
	if nV == 0 {
		goto c4
	}
	cL = ic
c5:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(e7 == 34) != 0 {
		goto c6
	}
c7:
	nZ = m.G1
	if nZ == 0 {
		goto c8
	}
	id = cL
	ff = e5
	fg = e6
	fh = e7
	fi = e8
	fj = e9
	fk = fa
	fl = fb
	fm = fc
	fn = fd
	fo = fe
c9:
	n0 = m.G1
	if n0 == 0 {
		goto da
	}
	cM = id
db:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(fh == 35) != 0 {
		goto dc
	}
dd:
	n4 = m.G1
	if n4 == 0 {
		goto de
	}
	ie = cM
	fp = ff
	fq = fg
	fr = fh
	fs = fi
	ft = fj
	fu = fk
	fv = fl
	fw = fm
	fx = fn
	fy = fo
df:
	n5 = m.G1
	if n5 == 0 {
		goto dg
	}
	cN = ie
dh:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(fr == 36) != 0 {
		goto di
	}
dj:
	n9 = m.G1
	if n9 == 0 {
		goto dk
	}
	fz = cN
	cO = fp
	cP = fq
	cQ = fr
	bD = fs
	bb = ft
	cR = fu
	cS = fv
	cT = fw
	cU = fx
	cV = fy
i:
	oa = m.G1
	if oa == 0 {
		goto dl
	}
	cW = fz
dm:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(cQ == 37) != 0 {
		goto dn
	}
do:
	of = m.G1
	if of == 0 {
		goto dp
	}
	ig = cW
	fA = cO
	fB = cP
	fC = cQ
	fD = bD
	fE = bb
	fF = cR
	fG = cS
	fH = cT
	fI = cU
	fJ = cV
dq:
	og = m.G1
	if og == 0 {
		goto dr
	}
	cX = ig
ds:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(fC == 38) != 0 {
		goto dt
	}
du:
	ok = m.G1
	if ok == 0 {
		goto dv
	}
	ac = cX
	ad = fA
	ae = fB
	af = fC
	ag = fD
	ah = fE
	ai = fF
	aj = fG
	ak = fH
	al = fI
	am = fJ
b:
	ol = m.G1
	if ol == 0 {
		goto dw
	}
	fK = ac
dx:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(af == 39) != 0 {
		goto dy
	}
dz:
	op = m.G1
	if op == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 40
	il = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(V)))
	in = *(*int32)(unsafe.Add(a, uint32(V)+8))
	io = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(V)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(V)+24))
	is = *(*int32)(unsafe.Add(a, uint32(V)+28))
	it = *(*int32)(unsafe.Add(a, uint32(V)+32))
	iu = *(*int32)(unsafe.Add(a, uint32(V)+36))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	t = im
	fL = iv
	fM = in
	cY = io
	fN = ip
	bc = iq
	fO = ir
	fP = is
	bE = it
	B = iu
	goto A
a:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = q
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+36)) = p
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 40
	m.StepsLeft = b
	return 0
B:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	C = iC
	goto C
D:
	iE = m.G0
	fQ = 32
	cZ = iE - fQ
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = t
	c0 = t + 16
	fR = t + 12
	iF = *(*int32)(unsafe.Add(a, uint32(fR)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if iG&fQ != 0 {
		goto dB
	}
	fS = c0
dC:
	x = fS
	K = c0
	z = cZ
	A = iF
	c1 = fR
	goto E
dB:
	iH = *(*int32)(unsafe.Add(a, uint32(c0)))
	fS = iH
	goto dC
F:
	fU = 0
	iJ = m.G1
	if iJ == 2 {
		goto dD
	}
	bF = t
	fW = fU
dE:
	iQ = m.G1
	if iQ != 0 {
		goto dF
	}
	c2 = 0
dG:
	iR = m.G1
	iS = m.G1
	if iS == 2 {
		goto dH
	}
	fX = fU
dI:
	if base.B2i32(iR == 0)|base.B2i32(fX == 0) != 0 {
		goto dJ
	}
	c3 = bF
dK:
	i1 = m.G1
	if i1 == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jd = m.G1
	if jd == 1 {
		f = t
		g = x
		h = K
		i = cY
		j = z
		k = bc
		l = A
		n = c1
		o = bE
		p = B
		q = 0
		goto a
	}
	D = f0
	goto G
dM:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bF
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = c2
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 8
	f0 = 0
	goto j
dD:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 8
	iN = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(fV)))
	iP = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	bF = iO
	fW = iP
	goto dE
dF:
	c2 = fW
	goto dG
dH:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	fX = iY
	goto dI
dJ:
	m.StepsLeft = b - 1
	iZ = Fn1919(m, bF)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		goto dM
	}
	c3 = iZ
	goto dK
dL:
	if c3 < 0 {
		c4 = c2
		goto k
	}
	fY = c3 & 16777215
	i2 = *(*int32)(unsafe.Add(a, _consts[40]))
	if i2 <= fY {
		c4 = 0
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(fY<<4)+uint32(_consts[41])))
	c4 = i3
k:
	f0 = c4
	goto j
H:
	jf = *(*int32)(unsafe.Add(a, _consts[36]))
	bd = jf
	goto I
J:
	m.StepsLeft = b - 1
	jh = Fn5881(m, bd, x, 0, D)
	a = m.M
	b = m.StepsLeft
	f1 = 1
	ji = m.G1
	if ji == f1 {
		f = t
		g = x
		h = K
		i = bd
		j = z
		k = bc
		l = A
		n = D
		o = bE
		p = B
		q = f1
		goto a
	}
	H = jh
	goto K
L:
	m.StepsLeft = b - 1
	jk = Fn1919(m, t)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		f = t
		g = x
		h = K
		i = bd
		j = z
		k = bc
		l = A
		n = D
		o = H
		p = B
		q = 2
		goto a
	}
	aL = jk
	goto M
N:
	bG = bc
	goto O
P:
	if bG != 0 {
		ig = t
		fA = x
		fB = K
		fC = C
		fD = aL
		fE = z
		fF = bG
		fG = A
		fH = D
		fI = H
		fJ = B
		goto dq
	}
	be = base.B2i32(uint32(aL) < 3)
	goto Q
R:
	if be == 0 {
		goto dN
	}
dO:
	f4 = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = f4 & 3145728
	bI = f4
	goto S
dN:
	f2 = 0
	if aL < f2 {
		a0 = f2
		goto l
	}
	f3 = aL & 16777215
	jp = *(*int32)(unsafe.Add(a, _consts[40]))
	if jp <= f3 {
		a0 = 0
		goto l
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f3<<4)+uint32(_consts[41])))
	a0 = jq
l:
	jr = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	if jr != 1 {
		fz = t
		cO = x
		cP = K
		cQ = C
		bD = a0
		bb = z
		cR = be
		cS = A
		cT = D
		cU = H
		cV = B
		goto i
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(a0+71))))
	if js&1 != 0 {
		fz = t
		cO = x
		cP = K
		cQ = C
		bD = a0
		bb = z
		cR = be
		cS = A
		cT = D
		cU = H
		cV = B
		goto i
	}
	goto dO
T:
	if bH != 0 {
		ge = K
		aq = bH
		ar = bI
		goto af
	}
	f5 = 127
	f6 = int32(uint32(bI)>>22) & f5
	bJ = f6
	bK = base.B2i32(f6 != f5)
	goto U
V:
	f7 = ju
	goto W
X:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(C == 3) != 0 {
		goto dP
	}
	f8 = bJ
dQ:
	bL = f8
	goto Y
dP:
	m.StepsLeft = b - 1
	jw = Fn1919(m, t)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		f = t
		g = x
		h = K
		i = bJ
		j = z
		k = bK
		l = A
		n = D
		o = H
		p = B
		q = 3
		goto a
	}
	f8 = jw
	goto dQ
Z:
	f9 = 0
	if bL < f9 {
		c5 = f9
		goto m
	}
	ga = bL & 16777215
	jz = *(*int32)(unsafe.Add(a, _consts[40]))
	if jz <= ga {
		c5 = 0
		goto m
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ga<<4)+uint32(_consts[41])))
	c5 = jA
m:
	jB = *(*int32)(unsafe.Add(a, uint32(t+12)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if jC&32 != 0 {
		goto dR
	}
	gb = K
dS:
	bM = gb
	bN = c5
	bO = jB
	goto aa
dR:
	jD = *(*int32)(unsafe.Add(a, uint32(K)))
	gb = jD
	goto dS
ab:
	m.StepsLeft = b - 1
	jF = Fn5894(m, bM, bO, bN)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		f = t
		g = x
		h = bM
		i = bN
		j = z
		k = bO
		l = A
		n = D
		o = H
		p = B
		q = 4
		goto a
	}
	c6 = jF
	goto ac
ad:
	jI = *(*int32)(unsafe.Add(a, uint32(t)))
	gc = c6 | jI&-3145729
	*(*int32)(unsafe.Add(a, uint32(t))) = gc
	gd = gc
	goto ae
ag:
	bP = ge
	goto ah
ai:
	if bP != 0 {
		ie = t
		fp = x
		fq = bP
		fr = C
		fs = aq
		ft = z
		fu = ar
		fv = A
		fw = D
		fx = H
		fy = B
		goto df
	}
	bQ = z + 12
	goto aj
ak:
	m.StepsLeft = b - 1
	jM = Fn5968(m, t, bQ)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		f = t
		g = x
		h = bQ
		i = aq
		j = z
		k = ar
		l = A
		n = D
		o = H
		p = B
		q = 5
		goto a
	}
	c7 = jM
	goto al
am:
	aM = c7
	goto an
ao:
	if aM != 0 {
		id = t
		ff = x
		fg = aM
		fh = C
		fi = aq
		fj = z
		fk = ar
		fl = A
		fm = D
		fn = H
		fo = B
		goto c9
	}
	gf = *(*int32)(unsafe.Add(a, uint32(t+12)))
	jQ = base.B2i32(gf < 2)
	if gf < 2 {
		ac = jQ
		ad = x
		ae = aM
		af = C
		ag = aq
		ah = z
		ai = ar
		aj = A
		ak = D
		al = H
		am = B
		goto b
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	jR = base.B2i32(gg != 34)
	if gg != 34 {
		ac = jR
		ad = x
		ae = aM
		af = C
		ag = aq
		ah = z
		ai = ar
		aj = A
		ak = D
		al = H
		am = B
		goto b
	}
	gh = x + 1
	gi = x + A
	c8 = gh
	bR = base.B2i32(uint32(gi) <= uint32(gh))
	c9 = gi
	goto ap
aq:
	if bR != 0 {
		h9 = c8
		eB = bR
		eC = aM
		eD = C
		eE = c9
		eF = z
		eG = ar
		eH = A
		eI = D
		eJ = H
		eK = B
		goto cL
	}
	gj = 0
	gk = gj
	gl = gj
	goto ar
at:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	O = W + 1
	bf = gq
	E = base.B2i32(gq == 92)
	goto au
av:
	if E != 0 {
		F = W
		y = O
		g1 = bf
		goto aH
	}
	jV = base.B2i32(bf != 34)
	if bf != 34 {
		cl = W
		bv = O
		cm = jV
		cn = v
		co = u
		cp = E
		goto bZ
	}
	bg = base.B2i32(O == c)
	goto aw
ax:
	if bg != 0 {
		gY = W
		gZ = O
		g0 = bg
		goto aF
	}
	if c-O < 5 {
		ac = W
		ad = O
		ae = bg
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	aN = W + 5
	jX = *(*int32)(unsafe.Add(a, uint32(W+1)))
	if jX == 1886741550 {
		goto dT
	}
	I = O
dU:
	if c-I < 18 {
		ac = I
		ad = O
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	oz = *(*int64)(unsafe.Add(a, uint32(I)))
	oA = *(*int64)(unsafe.Add(a, uint32(I+8)))
	oB = int64(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if oz^7304668598414304814|(oA^2911417083053957998)|(oB^34) != 0 {
		ac = I
		ad = O
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	gr = s & 1
	if gr != 0 {
		hO = I
		ea = gr
		eb = aN
		ec = v
		ed = u
		ee = E
		goto bT
	}
	P = I + 17
	as = c - P
	gs = 0
	if P&3 == gs {
		goto n
	}
	if as == 0 {
		goto n
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if jY == 34 {
		goto dV
	}
	bh = as - 1
	gt = 0
	gu = base.B2i32(bh != gt)
	bi = I + 18
	if bi&3 == gt {
		Q = bi
		R = bh
		at = gu
		goto d
	}
	if bh == 0 {
		Q = bi
		R = bh
		at = gu
		goto d
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if jZ == 34 {
		a1 = bi
		a2 = bh
		goto f
	}
	bj = as - 2
	gv = 0
	gw = base.B2i32(bj != gv)
	bk = I + 19
	if bk&3 == gv {
		Q = bk
		R = bj
		at = gw
		goto d
	}
	if bj == 0 {
		Q = bk
		R = bj
		at = gw
		goto d
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if j0 == 34 {
		a1 = bk
		a2 = bj
		goto f
	}
	gx = 3
	bl = as - gx
	gy = 0
	gz = base.B2i32(bl != gy)
	bm = I + 20
	if bm&gx == gy {
		Q = bm
		R = bl
		at = gz
		goto d
	}
	if bl == 0 {
		Q = bm
		R = bl
		at = gz
		goto d
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if j1 == 34 {
		a1 = bm
		a2 = bl
		goto f
	}
	gA = as - 4
	Q = I + 21
	R = gA
	at = base.B2i32(gA != 0)
d:
	if at == 0 {
		goto o
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if j2 == 34 {
		dc = Q
		bT = R
		goto p
	}
	if uint32(R) < 4 {
		dc = Q
		bT = R
		goto p
	}
	bS = Q
	da = R
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	gB = j3 ^ 572662306
	gC = -2139062144
	if (16843008-gB|gB)&gC != gC {
		a1 = bS
		a2 = da
		goto f
	}
	gD = 4
	gE = bS + gD
	db = da - gD
	if 3 < uint32(db) {
		bS = gE
		da = db
		goto dW
	}
	dc = gE
	bT = db
p:
	if bT == 0 {
		goto o
	}
	a1 = dc
	a2 = bT
f:
	bU = a1
	gF = a2
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if 34 == j4 {
		goto dY
	}
	gG = 1
	gH = gF - gG
	if gH != 0 {
		bU = bU + gG
		gF = gH
		goto dX
	}
o:
	X = 0
dZ:
	if X == 0 {
		ac = X
		ad = P
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	if c-X != 2 {
		ac = X
		ad = P
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if j5 != 34 {
		ac = X
		ad = P
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	gJ = base.B2i32(gI != 41)
	if gI != 41 {
		ac = X
		ad = P
		ae = gJ
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	Y = X - P
	bV = P
	bn = gJ
	goto ay
dT:
	I = aN
	goto dU
n:
	Q = P
	R = as
	at = base.B2i32(as != gs)
	goto d
dV:
	a1 = P
	a2 = as
	goto f
dY:
	X = bU
	goto dZ
az:
	bW = 0
	j7 = m.G1
	if j7 == 2 {
		goto d0
	}
	gL = bW
	gM = bW
d1:
	ke = m.G1
	if ke == 2 {
		goto d2
	}
	gN = bW
d3:
	kl = m.G1
	if kl == 0 {
		goto d4
	}
	a3 = gL
	dd = gM
	gP = bW
d5:
	kn = m.G1
	if kn == 0 {
		goto d6
	}
	df = dd
d7:
	kq = m.G1
	gR = 0
	if base.B2i32(kq == gR)|base.B2i32(gN == gR) != 0 {
		goto d8
	}
	gS = df
d9:
	gT = gS
ea:
	kt = m.G1
	if kt == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kD = m.G1
	if kD == 1 {
		f = Y
		g = bV
		h = bn
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = E
		q = 6
		goto a
	}
	aO = gV
	goto aA
d0:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 8
	kb = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(gK)))
	kd = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	gL = kd
	gM = kc
	goto d1
ec:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = 0
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = df
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = a3
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 8
	gV = 0
	goto q
d2:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	gN = kk
	goto d3
d4:
	km = m.G0
	gO = km + -64
	m.G0 = gO
	a3 = gO
	dd = -1
	gP = base.B2i32(63 < Y)
	goto d5
d6:
	if gP != 0 {
		gT = dd
		goto ea
	}
	ko = base.B2i32(Y == 0)
	if Y == 0 {
		de = ko
		goto r
	}
	gQ = base.B2i32(Y == 0)
	if Y == 0 {
		de = gQ
		goto r
	}
	base.MemoryCopy(m, a3, bV, Y)
	de = gQ
r:
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+a3))) = uint8(kp)
	df = de
	goto d7
d8:
	m.StepsLeft = b - 1
	kr = Fn1920(m, a3)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		goto ec
	}
	gS = kr
	goto d9
eb:
	m.G0 = a3 - -64
	gV = gT
	goto q
aB:
	gW = base.B2i32(aO < 0)
	if aO < 0 {
		hN = aO
		d5 = gW
		d6 = bn
		d7 = v
		d8 = u
		d9 = E
		goto bN
	}
	dg = gW
	goto aC
aD:
	m.StepsLeft = b - 1
	kG = Fn1948(m, e, aO)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		f = aO
		g = dg
		h = bn
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = E
		q = 7
		goto a
	}
	gX = kG
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	m.G0 = d + 32
	m.StepsLeft = b
	return e
aI:
	bX = g1
	goto aJ
aK:
	if bX != 0 {
		hM = F
		d0 = y
		d1 = bX
		d2 = v
		d3 = u
		d4 = E
		goto bH
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	au = 10
	w = kL - 34
	goto aL
aM:
	switch w {
	case 0, 1, 58:
	default:
		bw = F
		ef = y
		cq = au
		cr = r
		cs = c
		ct = d
		cu = s
		cv = v
		cw = u
		bx = e
		cx = w
		goto b2
	case 63:
		dn = y
		goto a0
	case 64:
		dm = y
		goto aY
	case 67:
		g3 = y
		goto a2
	case 68:
		dk = y
		goto aU
	case 76:
		av = y
		S = au
		goto c
	case 80:
		di = y
		goto aQ
	case 82:
		dj = y
		goto aS
	case 83:
		g6 = y
		dp = au
		goto a9
	case 84:
		dl = y
		goto aW
	case 86:
		eh = F
		hR = y
		ei = au
		aR = r
		ax = c
		L = d
		ay = s
		aS = v
		aT = u
		az = e
		aU = w
		goto b5
	}
	goto aN
aO:
	g2 = 1
	m.StepsLeft = b - 1
	kO = Fn5917(m, e, y, g2, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == g2 {
		f = F
		g = y
		h = au
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = w
		q = 8
		goto a
	}
	dh = kO
	goto aP
aR:
	av = di
	S = 13
	goto c
aT:
	av = dj
	S = 9
	goto c
aV:
	av = dk
	S = 12
	goto c
aX:
	av = dl
	S = 11
	goto c
aZ:
	av = dm
	S = 8
	goto c
a1:
	av = dn
	S = 7
	goto c
a3:
	g4 = au
	goto a4
a5:
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(S)
	bY = d + 20
	goto a6
a7:
	g5 = 1
	m.StepsLeft = b - 1
	k0 = Fn5917(m, e, bY, g5, 0)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == g5 {
		f = F
		g = bY
		h = S
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = w
		q = 9
		goto a
	}
	do = k0
	goto a8
ba:
	bZ = g6
	goto bb
bc:
	if bZ != 0 {
		hL = F
		dW = bZ
		dX = dp
		dY = v
		dZ = u
		goto bB
	}
	g7 = F + 2
	b0 = base.B2i32(uint32(c) <= uint32(g7))
	aP = g7
	goto bd
be:
	if b0 != 0 {
		hK = F
		dS = b0
		dT = aP
		dU = v
		dV = u
		goto bv
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[50]))
	if g8 == 0 {
		goto ed
	}
	dq = g8
ee:
	bo = dq
	a4 = base.B2i32(dq == u)
	goto bf
ed:
	g9 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[50])) = g9
	dq = g9
	goto ee
bg:
	ha = k6
	goto bh
bi:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(r == 10) != 0 {
		goto ef
	}
	hl = u
eg:
	lH = m.G1
	if lH != 0 {
		goto eh
	}
	hm = bo
ei:
	J = hm
	goto bj
ef:
	k8 = m.G1
	if k8 == 2 {
		goto ej
	}
	bp = e
	bq = bo
ek:
	lf = m.G1
	if lf == 2 {
		goto el
	}
	dr = 0
em:
	lm = m.G1
	if bq != 0 {
		goto en
	}
	hc = 1
eo:
	if hc != 0 {
		goto ep
	}
	b1 = bp
eq:
	lr = m.G1
	if lr == 0 {
		goto er
	}
	dt = bq
es:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(dr == 1) != 0 {
		goto et
	}
	hg = b1
eu:
	lw = m.G1
	if lw == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lG = m.G1
	if lG == 1 {
		f = F
		g = bo
		h = aP
		i = c
		j = d
		k = s
		l = a4
		n = u
		o = e
		p = w
		q = 10
		goto a
	}
	hl = du
	goto eg
ej:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 8
	lc = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(hb)))
	le = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	bp = ld
	bq = le
	goto ek
s:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = hj
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hh
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = hi
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 8
	du = 0
	goto g
el:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	dr = ll
	goto em
en:
	hc = lm
	goto eo
ep:
	ln = m.G1
	hd = 0
	if base.B2i32(ln == hd)|base.B2i32(dr == hd) != 0 {
		goto ew
	}
	ds = bp
ex:
	lq = m.G1
	if lq == 0 {
		goto ey
	}
	b1 = ds
	goto eq
ew:
	he = 0
	m.StepsLeft = b - 1
	lo = Fn1948(m, bp, he)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		hh = bp
		hi = bq
		hj = he
		goto s
	}
	ds = lo
	goto ex
ey:
	du = ds
	goto g
er:
	ls = *(*int32)(unsafe.Add(a, uint32(bq+68)))
	dt = ls & 16777215
	goto es
et:
	m.StepsLeft = b - 1
	lu = Fn1948(m, b1, dt)
	a = m.M
	b = m.StepsLeft
	hf = 1
	lv = m.G1
	if lv == hf {
		hh = b1
		hi = dt
		hj = hf
		goto s
	}
	hg = lu
	goto eu
ev:
	du = hg
	goto g
eh:
	hm = hl
	goto ei
bk:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	lJ = base.B2i32(hn != 123)
	if hn != 123 {
		hZ = F
		cD = lJ
		Z = aP
		aV = r
		aW = c
		N = d
		aX = s
		cE = a4
		ap = J
		aB = e
		aY = w
		goto cv
	}
	ho = F + 3
	dv = ho
	b2 = base.B2i32(uint32(c) <= uint32(ho))
	goto bl
bm:
	hp = lK
	goto bn
bo:
	G = dv
	hq = b2
	hr = aP
	hs = a4
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = m.G1
	if lL == 0 {
		goto eA
	}
	br = hq
	b4 = hr
	aw = hs
eB:
	lM = m.G1
	if lM == 0 {
		goto eC
	}
	T = br
	b5 = b4
eD:
	lQ = m.G1
	if lQ == 0 {
		goto eE
	}
	b6 = b5
	aQ = aw
eF:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(r == 11) != 0 {
		goto eG
	}
	ao = T
eH:
	lX = m.G1
	if lX != 0 {
		goto eI
	}
	b7 = base.B2i32(ao == 0)
eJ:
	lY = m.G1
	if lY == 0 {
		goto eK
	}
	b8 = b7
eL:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(r == 12) != 0 {
		goto eM
	}
	hB = ao
eN:
	dC = hB
	hC = b8
eO:
	l4 = m.G1
	if l4 == 0 {
		goto eP
	}
	dD = dC
	dE = hC
	dF = aQ
eQ:
	l6 = m.G1
	if l6 == 0 {
		goto eR
	}
	b9 = G
eS:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(r == 13) != 0 {
		goto eT
	}
eU:
	ma = m.G1
	if ma == 0 {
		goto eV
	}
	hD = b9
	dG = dD
	dH = dE
	dI = dF
eW:
	mb = m.G1
	if mb == 0 {
		goto eX
	}
	ca = hD
eY:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(r == 14) != 0 {
		goto eZ
	}
e0:
	mf = m.G1
	if mf == 0 {
		goto e1
	}
	hE = ca
	dJ = dG
	dK = dH
	dL = dI
e2:
	mg = m.G1
	if mg == 0 {
		goto e3
	}
	cb = hE
e4:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(r == 15) != 0 {
		goto e5
	}
e6:
	mk = m.G1
	if mk == 0 {
		goto e7
	}
	hF = cb
	dM = dJ
	dN = dK
	dO = dL
e8:
	ml = m.G1
	if ml == 0 {
		goto e9
	}
	cc = hF
fa:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(r == 16) != 0 {
		goto fb
	}
fc:
	mp = m.G1
	if mp == 0 {
		goto fd
	}
	bt = cc
	cd = dM
	a6 = dN
	bu = dO
h:
	mq = m.G1
	if mq == 0 {
		goto fe
	}
	hH = bt
	hI = cd
ff:
	hJ = hH
	dP = hI
	dQ = a6
	dR = bu
	goto bp
eA:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ht = base.B2i32(b3 != 125)
	if ht != 0 {
		br = b3
		b4 = 1
		aw = base.B2i32(b3 == 32)
		goto eB
	}
	hu = 1
	aZ = b3
	aD = ht
	aE = r
	aa = c
	aF = d
	aG = hu
	aH = 0
	aI = J
	aJ = e
	aK = w
	ab = G + hu
	goto e
eC:
	if aw != 0 {
		bt = G
		cd = br
		a6 = b4
		bu = aw
		goto h
	}
	lN = base.B2i32(4294967291 <= uint32(base.I32_extend8_s(br)-14))
	if 4294967291 <= uint32(base.I32_extend8_s(br)-14) {
		bt = G
		cd = lN
		a6 = b4
		bu = aw
		goto h
	}
	hv = c - G
	hw = d + 28
	hx = 0
	if hv == hx {
		goto fg
	}
	dw = hv
	a5 = G
	bs = hx
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	dx = int32(*(*int8)(unsafe.Add(a, uint32(lO)+uint32(_consts[52]))))
	if dx == -1 {
		dA = a5
		dB = bs
		goto u
	}
	if 15 < dx {
		dA = a5
		dB = bs
		goto u
	}
	dy = a5 + 1
	dz = bs<<4 + dx
	if dw < 0 {
		a5 = dy
		bs = dz
		goto t
	}
	hz = dw - 1
	if hz != 0 {
		dw = hz
		a5 = dy
		bs = dz
		goto t
	}
	dA = dy
	dB = dz
u:
	*(*int32)(unsafe.Add(a, uint32(hw))) = dA - G
	hA = dB
fh:
	lP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = hA
	b5 = base.B2i32(uint32(lP-7) <= 4294967289)
	goto eD
fg:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy
	hA = hy
	goto fh
eE:
	if b5 != 0 {
		dD = T
		dE = b5
		dF = aw
		goto eQ
	}
	lR = base.B2i32(1114112 <= uint32(T))
	if 1114112 <= uint32(T) {
		hD = G
		dG = T
		dH = lR
		dI = aw
		goto eW
	}
	lS = base.B2i32(T&2095104 == 55296)
	if T&2095104 == 55296 {
		hE = G
		dJ = T
		dK = lS
		dL = aw
		goto e2
	}
	lT = *(*int32)(unsafe.Add(a, uint32(J+28)))
	b6 = d + 20
	aQ = lT
	goto eF
eG:
	m.StepsLeft = b - 1
	lV = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, T, b6, J)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		f = G
		g = T
		h = b6
		i = c
		j = d
		k = s
		l = aQ
		n = J
		o = e
		p = w
		q = 11
		goto a
	}
	ao = lV
	goto eH
eI:
	b7 = b6
	goto eJ
eK:
	if b7 != 0 {
		dC = ao
		hC = b7
		goto eO
	}
	lZ = base.B2i32(ao < 0)
	if ao < 0 {
		hF = G
		dM = ao
		dN = lZ
		dO = aQ
		goto e8
	}
	b8 = d + 20
	goto eL
eM:
	m.StepsLeft = b - 1
	l2 = Fn5917(m, e, b8, ao, 0)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		f = G
		g = ao
		h = b8
		i = c
		j = d
		k = s
		l = aQ
		n = J
		o = e
		p = w
		q = 12
		goto a
	}
	hB = l2
	goto eN
eP:
	l5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bt = G
	cd = dC
	a6 = l5
	bu = aQ
	goto h
eR:
	l7 = *(*int32)(unsafe.Add(a, _consts[21]))
	b9 = l7
	goto eS
eT:
	m.StepsLeft = b - 1
	Fn2345(m, b9, 16858318, 0)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		f = b9
		g = dD
		h = dE
		i = c
		j = d
		k = s
		l = dF
		n = J
		o = e
		p = w
		q = 13
		goto a
	}
	goto eU
eV:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	mc = *(*int32)(unsafe.Add(a, _consts[21]))
	ca = mc
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn2345(m, ca, 16937444, 0)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		f = ca
		g = dG
		h = dH
		i = c
		j = d
		k = s
		l = dI
		n = J
		o = e
		p = w
		q = 14
		goto a
	}
	goto e0
e1:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	mh = *(*int32)(unsafe.Add(a, _consts[21]))
	cb = mh
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn2345(m, cb, 16787188, 0)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		f = cb
		g = dJ
		h = dK
		i = c
		j = d
		k = s
		l = dL
		n = J
		o = e
		p = w
		q = 15
		goto a
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	mm = *(*int32)(unsafe.Add(a, _consts[20]))
	cc = mm
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn2345(m, cc, 16936238, 0)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		f = cc
		g = dM
		h = dN
		i = c
		j = d
		k = s
		l = dO
		n = J
		o = e
		p = w
		q = 16
		goto a
	}
	goto fc
fd:
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	ce = bt + a6
	hG = base.B2i32(uint32(ce) < uint32(c))
	if uint32(ce) < uint32(c) {
		G = ce
		hq = hG
		hr = a6
		hs = bu
		goto ez
	}
	hH = ce
	hI = hG
	goto ff
bq:
	ms = *(*int32)(unsafe.Add(a, _consts[21]))
	cf = ms
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2345(m, cf, 16858341, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		f = cf
		g = dP
		h = dQ
		i = c
		j = d
		k = s
		l = dR
		n = J
		o = e
		p = w
		q = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	mx = *(*int32)(unsafe.Add(a, _consts[21]))
	cg = mx
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2345(m, cg, 16858318, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		f = cg
		g = dS
		h = dT
		i = c
		j = d
		k = s
		l = dU
		n = dV
		o = e
		p = w
		q = 18
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	mC = *(*int32)(unsafe.Add(a, _consts[21]))
	ch = mC
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn2345(m, ch, 16876200, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		f = ch
		g = dW
		h = dX
		i = c
		j = d
		k = s
		l = dY
		n = dZ
		o = e
		p = w
		q = 19
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	mH = *(*int32)(unsafe.Add(a, _consts[21]))
	ci = mH
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn2345(m, ci, 16858369, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		f = ci
		g = d0
		h = d1
		i = c
		j = d
		k = s
		l = d2
		n = d3
		o = e
		p = d4
		q = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	mM = *(*int32)(unsafe.Add(a, _consts[21]))
	cj = mM
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2345(m, cj, 16860145, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		f = cj
		g = d5
		h = d6
		i = c
		j = d
		k = s
		l = d7
		n = d8
		o = e
		p = d9
		q = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	mR = *(*int32)(unsafe.Add(a, _consts[21]))
	ck = mR
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2345(m, ck, 16846562, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = ck
		g = ea
		h = eb
		i = c
		j = d
		k = s
		l = ec
		n = ed
		o = e
		p = ee
		q = 22
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	hP = 1
	m.StepsLeft = b - 1
	mW = Fn5917(m, e, cl, hP, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == hP {
		f = cl
		g = bv
		h = cm
		i = c
		j = d
		k = s
		l = cn
		n = co
		o = e
		p = cp
		q = 23
		goto a
	}
	hQ = mW
	goto b1
b3:
	m.StepsLeft = b - 1
	m0 = Fn5917(m, bx, bw, 2, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		f = bw
		g = ef
		h = cq
		i = cs
		j = ct
		k = cu
		l = cv
		n = cw
		o = bx
		p = cx
		q = 24
		goto a
	}
	eg = m0
	goto b4
b6:
	hS = eh + 2
	aA = hS
	cy = base.B2i32(uint32(ax) <= uint32(hS))
	goto b7
b8:
	if cy != 0 {
		eq = cy
		er = ei
		goto cd
	}
	ej = 2
	a7 = aA
	by = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ek = int32(*(*int8)(unsafe.Add(a, uint32(m5)+uint32(_consts[52]))))
	if ek == -1 {
		en = a7
		bz = by
		goto w
	}
	if 15 < ek {
		en = a7
		bz = by
		goto w
	}
	el = a7 + 1
	em = by<<4 + ek
	if ej < 0 {
		a7 = el
		by = em
		goto v
	}
	hT = ej - 1
	if hT != 0 {
		ej = hT
		a7 = el
		by = em
		goto v
	}
	en = el
	bz = em
w:
	*(*int32)(unsafe.Add(a, uint32(L+28))) = en - aA
	*(*uint8)(unsafe.Add(a, uint32(L)+20)) = uint8(bz)
	hU = *(*int32)(unsafe.Add(a, uint32(L)+28))
	m6 = base.B2i32(hU != 2)
	if hU != 2 {
		hX = aA
		es = bz
		et = m6
		goto cj
	}
	eo = bz & 128
	hV = int32(uint32(eo)>>7) & ay
	if hV != 0 {
		hY = aA
		eu = eo
		ev = hV
		goto cp
	}
	bA = eo
	cz = L + 20
	goto b9
ca:
	hW = 1
	m.StepsLeft = b - 1
	m8 = Fn5917(m, az, cz, hW, 0)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == hW {
		f = aA
		g = bA
		h = cz
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 25
		goto a
	}
	ep = m8
	goto cb
cc:
	nb = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aZ = bA
	aD = ep
	aE = aR
	aa = ax
	aF = L
	aG = ay
	aH = aS | base.B2i32(bA != 0)
	aI = aT
	aJ = az
	aK = aU
	ab = nb + aA
	goto e
ce:
	nd = *(*int32)(unsafe.Add(a, _consts[21]))
	cA = nd
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn2345(m, cA, 16858119, 0)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		f = cA
		g = eq
		h = er
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 26
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	ni = *(*int32)(unsafe.Add(a, _consts[21]))
	cB = ni
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn2345(m, cB, 16858119, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		f = cB
		g = es
		h = et
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 27
		goto a
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	nn = *(*int32)(unsafe.Add(a, _consts[21]))
	cC = nn
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn2345(m, cC, 16876200, 0)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		f = cC
		g = eu
		h = ev
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 28
		goto a
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	ew = 4
	a8 = Z
	bB = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ex = int32(*(*int8)(unsafe.Add(a, uint32(ns)+uint32(_consts[52]))))
	if ex == -1 {
		eA = a8
		a9 = bB
		goto y
	}
	if 15 < ex {
		eA = a8
		a9 = bB
		goto y
	}
	ey = a8 + 1
	ez = bB<<4 + ex
	if ew < 0 {
		a8 = ey
		bB = ez
		goto x
	}
	h0 = ew - 1
	if h0 != 0 {
		ew = h0
		a8 = ey
		bB = ez
		goto x
	}
	eA = ey
	a9 = ez
y:
	*(*int32)(unsafe.Add(a, uint32(N+28))) = eA - Z
	nt = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if nt != 4 {
		ia = a9
		eL = cD
		eM = Z
		eN = aV
		eO = aW
		eP = N
		eQ = aX
		eR = cE
		eS = ap
		eT = aB
		eU = aY
		goto cR
	}
	if a9&-2048 == 55296 {
		ib = a9
		eV = cD
		eW = Z
		eX = aV
		eY = aW
		eZ = N
		e0 = aX
		e1 = cE
		e2 = ap
		e3 = aB
		e4 = aY
		goto cX
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	cF = a9
	cG = N + 20
	ba = nu
	goto cx
cy:
	m.StepsLeft = b - 1
	nw = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, cF, cG, ap)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		f = cF
		g = cG
		h = Z
		i = aW
		j = N
		k = aX
		l = ba
		n = ap
		o = aB
		p = aY
		q = 29
		goto a
	}
	aC = nw
	goto cz
cA:
	bC = cG
	goto cB
cC:
	if bC != 0 {
		h2 = aC
		h3 = bC
		goto cG
	}
	if aC < 0 {
		ic = aC
		e5 = bC
		e6 = Z
		e7 = aV
		e8 = aW
		e9 = N
		fa = aX
		fb = ba
		fc = ap
		fd = aB
		fe = aY
		goto c3
	}
	cH = N + 20
	goto cD
cE:
	m.StepsLeft = b - 1
	nB = Fn5917(m, aB, cH, aC, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		f = aC
		g = cH
		h = Z
		i = aW
		j = N
		k = aX
		l = ba
		n = ap
		o = aB
		p = aY
		q = 30
		goto a
	}
	h1 = nB
	goto cF
cH:
	h4 = aX
	h5 = ba
	h6 = h2
	goto cI
cJ:
	h7 = base.B2i32(uint32(ab) < uint32(aa))
	if uint32(ab) < uint32(aa) {
		W = ab
		gm = h7
		gn = aD
		r = aE
		c = aa
		d = aF
		s = aG
		v = aH
		u = aI
		e = aJ
		gp = aK
		goto as
	}
	h8 = h7
	goto cK
cM:
	nH = *(*int32)(unsafe.Add(a, _consts[21]))
	cI = nH
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn2345(m, cI, 16845630, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		f = cI
		g = eB
		h = eC
		i = eE
		j = eF
		k = eG
		l = eH
		n = eI
		o = eJ
		p = eK
		q = 31
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	nM = *(*int32)(unsafe.Add(a, _consts[21]))
	cJ = nM
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn2345(m, cJ, 16858318, 0)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		f = cJ
		g = eL
		h = eM
		i = eO
		j = eP
		k = eQ
		l = eR
		n = eS
		o = eT
		p = eU
		q = 32
		goto a
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	nR = *(*int32)(unsafe.Add(a, _consts[21]))
	cK = nR
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn2345(m, cK, 16787188, 0)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		f = cK
		g = eV
		h = eW
		i = eY
		j = eZ
		k = e0
		l = e1
		n = e2
		o = e3
		p = e4
		q = 33
		goto a
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	nW = *(*int32)(unsafe.Add(a, _consts[20]))
	cL = nW
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn2345(m, cL, 16936238, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		f = cL
		g = e5
		h = e6
		i = e8
		j = e9
		k = fa
		l = fb
		n = fc
		o = fd
		p = fe
		q = 34
		goto a
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	n1 = *(*int32)(unsafe.Add(a, _consts[21]))
	cM = n1
	goto db
dc:
	m.StepsLeft = b - 1
	Fn2345(m, cM, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		f = cM
		g = ff
		h = fg
		i = fi
		j = fj
		k = fk
		l = fl
		n = fm
		o = fn
		p = fo
		q = 35
		goto a
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	n6 = *(*int32)(unsafe.Add(a, _consts[21]))
	cN = n6
	goto dh
di:
	m.StepsLeft = b - 1
	Fn2345(m, cN, 16877480, 0)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		f = cN
		g = fp
		h = fq
		i = fs
		j = ft
		k = fu
		l = fv
		n = fw
		o = fx
		p = fy
		q = 36
		goto a
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	ob = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ob
	oc = *(*int32)(unsafe.Add(a, _consts[53]))
	cW = oc
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn2345(m, cW, 16808549, bb)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		f = cW
		g = cO
		h = cP
		i = bD
		j = bb
		k = cR
		l = cS
		n = cT
		o = cU
		p = cV
		q = 37
		goto a
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	oh = *(*int32)(unsafe.Add(a, _consts[7]))
	cX = oh
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn2345(m, cX, 16795006, 0)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		f = cX
		g = fA
		h = fB
		i = fD
		j = fE
		k = fF
		l = fG
		n = fH
		o = fI
		p = fJ
		q = 38
		goto a
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	om = *(*int32)(unsafe.Add(a, _consts[21]))
	fK = om
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn2345(m, fK, 16833646, 0)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		f = fK
		g = ad
		h = ae
		i = ag
		j = ah
		k = ai
		l = aj
		n = ak
		o = al
		p = am
		q = 39
		goto a
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, h3, h4, h5, h6, h7, H, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, ao, az, d, S, c5, e3, C, e4, e5, c6 int32
	var D, E, N, F, O, io, ip, iq, ir, is, it, iu, h, iv, iw, bI int32
	var e6, bJ, bl, y, ix, c7, e7, iy, e8, c8, e9, iz, fa, fb, c9, bm int32
	var aP, iA, fc, da, iB, iC, iD, iE, iF, fd, iG, iH, aQ, fe, iI, iJ int32
	var iK, iL, iM, iN, iO, db, iP, ff, bK, fg, iQ, bL, iR, fh, iS, iT int32
	var dc, iU, bn, fi, iV, iW, dd, iX, iY, fj, iZ, fk, i0, fl, fm, fn int32
	var i1, i2, i3, i4, i5, i6, fo, i7, i8, i9, de, ja, bM, jb, df, dg int32
	var dh, di, jc, fp, fq, fr, fs, dj, dk, ft, dl, jd, bN, bO, dm, dn int32
	var do, je, jf, fu, fv, fw, dp, dq, T, aA, ag, I, jg, fx, bP, dr int32
	var jh, fy, ah, bQ, ji, jj, fz, bo, jk, fA, ds, fB, jl, bR, fC, fD int32
	var bp, bq, br, dt, du, dv, jm, dw, jn, dx, dy, dz, jo, fE, bs, J int32
	var U, jp, bS, jq, jr, bt, js, fF, jt, ju, jv, dA, jw, fG, jx, bT int32
	var jy, fH, jz, jA, fI, jB, fJ, fK, fL, fM, fN, fO, aB, jC, jD, aR int32
	var jE, fP, jF, fQ, jG, jH, jI, dB, jJ, dC, jK, jL, jM, dD, jN, fR int32
	var jO, jP, bU, jQ, fS, dE, bV, ai, jR, fT, bu, bW, jS, fU, dF, jT int32
	var fV, fW, bX, jU, fX, jV, jW, dG, jX, jY, fY, dH, aj, jZ, fZ, j0 int32
	var f0, j1, f1, aC, bY, f, g, j2, f2, f3, f4, dI, dJ, j3, j4, j5 int32
	var dK, j6, at, f5, j7, j8, j9, aD, aE, ka, f6, kb, f7, kc, kd, ke int32
	var kf, kg, f8, kh, ki, bZ, f9, kj, dL, kk, kl, km, kn, ko, kp, kq int32
	var kr, ga, ks, kt, dM, ku, gb, kv, kw, dN, kx, ky, kz, kA, kB, kC int32
	var gc, kD, kE, kF, gd, kG, dO, kH, dP, kI, kJ, kK, ge, c, kL, e int32
	var kM, kN, gf, gg, gh, gi, gj, P, Q, ac, ap, b0, b1, ak, bv, kO int32
	var kP, kQ, dQ, kR, kS, gk, dR, b2, b3, kT, kU, kV, dS, kW, kX, kY int32
	var b4, aF, aS, kZ, k0, k1, b5, k2, dT, gl, aT, b6, b7, b8, gm, gn int32
	var b9, bw, dU, gp, bx, gq, k3, gr, gs, dV, aa, ca, cb, aq, al, V int32
	var am, k4, k5, k6, aG, k7, k8, k9, la, aU, gt, lb, lc, ld, dW, le int32
	var cc, lf, lg, lh, gu, li, dX, gv, dY, lj, gw, gx, gy, gz, gA, gB int32
	var gC, lk, aV, gD, dZ, d0, d1, d2, ll, gE, gF, gG, aW, ar, gH, aX int32
	var gI, lm, cd, gJ, ln, lo, gK, gL, gM, lp, d3, ce, aH, ad, cf, lq int32
	var lr, cg, ch, ls, lt, lu, d4, lv, lw, gN, gO, d5, gP, z, lx, gQ int32
	var ci, cj, ly, lz, gR, lA, lB, lC, ck, by, lD, lE, lF, aY, lG, lH int32
	var gS, lI, lJ, lK, lL, lM, gT, lN, lO, cl, gU, lP, lQ, lR, lS, lT int32
	var lU, lV, gV, lW, lX, gW, bz, lY, lZ, d6, gX, l4, d7, gY, d8, l5 int32
	var gZ, l6, l7, d9, l8, l9, ma, mb, mc, md, me, g0, mf, mg, mh, g1 int32
	var mi, cm, mj, cn, g2, mk, ml, mm, mn, mo, aZ, mp, mq, mr, ms, mt int32
	var mu, bA, ea, co, eb, g3, g4, mv, mw, mx, my, mz, mA, mB, ec, mC int32
	var mD, a0, cp, cq, ed, mE, g5, g6, mF, mG, ee, mH, mI, ef, mJ, mK int32
	var g7, mL, g8, mM, g9, ha, hb, mN, mO, mP, mQ, mR, mS, a1, mT, mU int32
	var mV, hc, mW, a2, mX, hd, mY, he, hf, mZ, hg, hh, m0, hi, hj, hk int32
	var hl, eg, eh, x, A, m1, hm, ei, ej, K, ek, a3, m2, hn, ae, ho int32
	var el, m3, m4, cr, hp, af, em, m5, m6, m7, bB, m8, hq, hr, m9, hs int32
	var ht, B, en, bC, na, hu, a4, nb, nc, nd, W, ne, nf, cs, ng, nh int32
	var ni, ct, nj, hv, bD, nk, nl, nm, a5, nn, no, np, nq, cu, nr, ns int32
	var hw, hx, hy, cv, aI, cw, nt, nu, au, cx, ab, nv, nw, nx, av, ny int32
	var nz, nA, nB, aw, hz, nC, nD, nE, eo, nF, ax, nG, nH, nI, hA, nJ int32
	var cy, nK, nL, hB, nM, bE, hC, hD, nN, nO, hE, ep, hF, hG, hH, hI int32
	var hJ, eq, er, es, nP, nQ, cz, nR, nS, nT, et, aJ, G, X, Y, nU int32
	var nV, nW, a6, nX, hK, nY, hL, nZ, n0, n1, R, n2, n3, cA, n4, n5 int32
	var n6, cB, n7, hM, bF, n8, n9, oa, a7, ob, oc, od, oe, cC, of, og int32
	var hN, hO, eu, an, oh, oi, ev, ew, ex, hP, oj, ok, hQ, ey, hR, cD int32
	var aK, ez, ol, om, on, cE, oo, op, hS, hT, hU, aL, aM, as, oq, or int32
	var a8, aN, aO, os, ot, ou, ay, ov, ow, ox, oy, bG, hV, oz, oA, oB int32
	var eA, oC, eB, oD, oE, oF, hW, hX, oG, hY, oH, hZ, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, h0, oI, h1, eC, eD, cF, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, oJ, bH, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, oK, h2, oL, oM, eO, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, oN, oO, c4, oP, oQ, oR, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, oS, oT, e2, oU, oV, oW int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, oX, oY int32
	var oZ, o0, o1, o2, L, o3, o4, o5 int32
	Z = 0
	h3 = m.G1
	if h3 == 2 {
		goto B
	}
	ao = l0
	az = l1
	d = l2
	S = l3
	c5 = Z
	e3 = Z
	C = Z
	e4 = Z
	e5 = Z
	c6 = Z
	D = Z
	E = Z
	N = Z
	F = Z
	O = Z
C:
	io = m.G1
	if io == 2 {
		goto D
	}
	h = Z
E:
	iv = m.G1
	if iv == 0 {
		goto F
	}
	bJ = e3
	bl = e4
	y = e5
G:
	ix = m.G1
	if ix == 0 {
		goto H
	}
	c9 = c5
	bm = bJ
	aP = c6
I:
	iA = m.G1
	fc = 0
	if base.B2i32(iA == fc)|base.B2i32(h == fc) != 0 {
		goto J
	}
	bM = c9
K:
	jb = m.G1
	if jb == 0 {
		goto L
	}
	dg = bM
	dh = bm
	di = aP
M:
	jc = m.G1
	if jc != 0 {
		goto N
	}
	if ao < 0 {
		bH = ao
		cG = az
		cH = d
		cI = dg
		cJ = dh
		cK = C
		cL = bl
		cM = di
		cN = D
		cO = E
		cP = N
		cQ = F
		cR = O
		goto h
	}
	fp = 2
	fq = fp
	fr = fp
O:
	fs = ao
	dj = fq
	dk = dh
	ft = di
	dl = fr
P:
	jd = m.G1
	if jd == 0 {
		goto Q
	}
	bN = fs
	bO = dl
	dm = dj
	dn = dk
	do = ft
i:
	je = m.G1
	if je == 0 {
		goto R
	}
	fu = bO
	fv = bl
	fw = do
S:
	dp = bN
	dq = fu
	T = dm
	aA = dn
	ag = fv
	I = fw
T:
	jg = m.G1
	if jg == 0 {
		goto U
	}
	bP = dp
	dr = dq
V:
	jh = m.G1
	if jh == 0 {
		goto W
	}
	ah = bP
	bQ = dr
X:
	ji = m.G1
	if ji == 0 {
		goto Y
	}
	dt = bQ
	du = aA
	dv = ag
Z:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
ab:
	dx = dt
	dy = du
	dz = dv
j:
	jo = m.G1
	if jo == 0 {
		goto ac
	}
ad:
	fE = ah
	bs = dx
	J = dy
	U = dz
ae:
	jp = m.G1
	if jp != 0 {
		goto af
	}
	bS = base.B2i32(T == 2)
ag:
	jq = m.G1
	if jq == 0 {
		goto ah
	}
	bt = bS
ai:
	js = m.G1
	if bt != 0 {
		goto aj
	}
	fF = 1
ak:
	if fF != 0 {
		goto al
	}
	fG = bt
am:
	jx = m.G1
	if jx != 0 {
		goto an
	}
	bT = y + 4
ao:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(h == 3) != 0 {
		goto ap
	}
	fI = bT
aq:
	jB = m.G1
	if jB == 0 {
		goto ar
	}
	fM = fI
	fN = bs
as:
	fO = fM
	aB = fN
at:
	jC = m.G1
	if jC == 0 {
		goto au
	}
	aR = fO
av:
	jE = m.G1
	if aR != 0 {
		goto aw
	}
	fP = 1
ax:
	if fP != 0 {
		goto ay
	}
	fR = aR
az:
	jO = m.G1
	if jO == 0 {
		goto aA
	}
	bU = fR
aB:
	jQ = m.G1
	if jQ == 0 {
		goto aC
	}
	dE = bU
	bV = aB
	ai = T
aD:
	jR = m.G1
	if jR == 0 {
		goto aE
	}
	bX = dE
aF:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(h == 6) != 0 {
		goto aG
	}
	dG = ai
aH:
	jX = m.G1
	if jX == 0 {
		goto aI
	}
	fY = bX
aJ:
	dH = fY
	aj = dG
aK:
	jZ = m.G1
	if jZ == 0 {
		goto aL
	}
	aC = dH
	bY = bV
	f = N
	g = O
aM:
	j2 = m.G1
	if j2 == 0 {
		goto aN
	}
	dJ = bY
aO:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 7) != 0 {
		goto aP
	}
	dK = aC
aQ:
	j6 = m.G1
	if j6 == 0 {
		goto aR
	}
aS:
	at = dK
	f5 = dJ
aT:
	j7 = m.G1
	if j7 == 0 {
		goto aU
	}
	aD = f5
	aE = I
aV:
	ka = m.G1
	if aD != 0 {
		goto aW
	}
	f6 = 1
aX:
	if f6 != 0 {
		goto aY
	}
	dP = U
aZ:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(h == 9) != 0 {
		goto a0
	}
	ge = dP
a1:
	c = ge
a2:
	kL = m.G1
	if kL != 0 {
		goto a3
	}
	e = f + g
a4:
	kM = m.G1
	if kM == 0 {
		goto a5
	}
	gg = at
	gh = aD
	gi = J
	gj = D
	P = F
a6:
	Q = gg
	ac = gh
	ap = gi
	b0 = C
	b1 = aE
	ak = gj
	bv = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(h == 10) != 0 {
		goto a7
	}
	dQ = b0
a8:
	kR = m.G1
	if kR == 0 {
		goto a9
	}
	b2 = dQ
	b3 = b1
ba:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(h == 11) != 0 {
		goto bb
	}
	dS = b2
bc:
	kW = m.G1
	if kW == 0 {
		goto bd
	}
	b4 = dS
	aF = b3
	aS = bv
be:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(h == 12) != 0 {
		goto bf
	}
	b5 = b4
bg:
	k2 = m.G1
	if k2 == 0 {
		goto bh
	}
	aa = Q
	ca = ac
	cb = ap
	aq = b5
	al = aF
	V = ak
	am = aS
bi:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(h == 13) != 0 {
		goto bj
	}
	aG = ca
bk:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(h == 14) != 0 {
		goto bl
	}
bm:
	k9 = m.G1
	la = m.G1
	if la != 0 {
		goto bn
	}
	aU = base.B2i32(S == 0)
bo:
	if aU != 0 {
		goto bp
	}
	gt = 1
bq:
	if gt != 0 {
		goto br
	}
	cc = aG
bs:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(h == 16) != 0 {
		goto bt
	}
	gu = cc
bu:
	li = m.G1
	if li == 0 {
		goto bv
	}
	gz = gu
	gA = aU
bw:
	gB = gz
	gC = gA
bx:
	lk = m.G1
	if lk == 0 {
		goto by
	}
	dZ = gB
	d0 = gC
	d1 = aq
	d2 = V
bz:
	ll = m.G1
	if ll == 0 {
		a9 = aa
		ba = dZ
		bb = e
		bc = d0
		bd = d1
		be = c
		bf = al
		bg = d2
		bh = am
		bi = f
		bj = P
		bk = g
		goto c
	}
	gE = aa
	gF = dZ
	gG = d0
	aW = d1
	ar = al
	gH = d2
	aX = am
	gI = P
bA:
	lm = m.G1
	if lm == 0 {
		goto bB
	}
	d3 = gE
	ce = gF
	aH = gG
	ad = gH
	cf = gI
bC:
	lq = m.G1
	if lq == 0 {
		goto bD
	}
	cg = d3
	ch = ce
bE:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(h == 17) != 0 {
		goto bF
	}
	d4 = cg
bG:
	lv = m.G1
	if lv == 0 {
		goto bH
	}
	gN = d4
	gO = cf
bI:
	d5 = gN
	gP = ch
	z = gO
bJ:
	lx = m.G1
	if lx == 0 {
		goto bK
	}
	ci = d5
	cj = gP
bL:
	ly = m.G1
	if ly == 0 {
		goto bM
	}
	ck = ci
	by = cj
bN:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(h == 18) != 0 {
		goto bO
	}
	aY = ck
bP:
	lG = m.G1
	if lG == 0 {
		goto bQ
	}
bR:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(h == 19) != 0 {
		goto bS
	}
	cm = by
bT:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(h == 20) != 0 {
		goto bU
	}
	a2 = aY
bV:
	mX = m.G1
	if mX == 0 {
		goto bW
	}
	hi = a2
	hj = cm
	hk = ar
	hl = ad
bX:
	eg = hi
	eh = hj
	x = hk
	A = hl
l:
	m1 = m.G1
	if m1 != 0 {
		goto bY
	}
	hm = f
bZ:
	ei = eg
	ej = eh
	K = hm
	ek = aW
	a3 = aX
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = m.G1
	if m2 != 0 {
		goto b0
	}
	hn = K
b1:
	ae = hn
	ho = ej
	el = ek
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = m.G1
	if m3 == 0 {
		goto b3
	}
	af = ho
	em = el
b4:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(h == 21) != 0 {
		goto b5
	}
	bB = ae
b6:
	m8 = m.G1
	if m8 == 0 {
		goto b7
	}
	hr = em
b8:
	m9 = m.G1
	if m9 == 0 {
		goto b9
	}
	B = bB
	en = hr
	bC = a3
ca:
	na = m.G1
	if na == 0 {
		goto cb
	}
	a4 = en
cc:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(h == 22) != 0 {
		goto cd
	}
	W = af
ce:
	ne = m.G1
	if ne == 0 {
		goto cf
	}
	cs = bC
cg:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(h == 23) != 0 {
		goto ch
	}
	ct = cs
ci:
	nj = m.G1
	if nj == 0 {
		goto cj
	}
	bD = ct
ck:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(h == 24) != 0 {
		goto cl
	}
	a5 = a4
cm:
	nn = m.G1
	if nn|a5 == 0 {
		goto cn
	}
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(h == 25) != 0 {
		goto co
	}
	cu = bD
cp:
	nr = m.G1
	if nr == 0 {
		goto cq
	}
	hx = a5
	hy = cu
cr:
	cv = W
	aI = hx
	cw = hy
f:
	nt = m.G1
	if nt == 0 {
		goto cs
	}
	au = cv
	cx = K
	ab = cw
ct:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(h == 26) != 0 {
		goto cu
	}
	av = cx
cv:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(h == 27) != 0 {
		goto cw
	}
cx:
	nA = m.G1
	nB = m.G1
	if nB != 0 {
		goto cy
	}
	aw = base.B2i32(S == 0)
cz:
	if aw != 0 {
		goto cA
	}
	hz = 1
cB:
	if hz != 0 {
		goto cC
	}
	ax = au
cD:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(h == 29) != 0 {
		goto cE
	}
	hA = av
cF:
	nJ = m.G1
	if nJ == 0 {
		goto cG
	}
	hJ = B
	eq = ax
	er = hA
	es = aw
cH:
	nP = m.G1
	if nP == 0 {
		goto cI
	}
	cz = hJ
cJ:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(h == 30) != 0 {
		goto cK
	}
cL:
	nT = m.G1
	if nT == 0 {
		goto cM
	}
	et = cz
	aJ = eq
	G = er
	X = es
	Y = ab
n:
	nU = m.G1
	if nU == 0 {
		goto cN
	}
	a6 = et
cO:
	nX = m.G1
	if a6 != 0 {
		goto cP
	}
	hK = 1
cQ:
	if hK == 0 {
		aL = a6
		aM = aJ
		as = e
		goto b
	}
	nY = m.G1
	if z != 0 {
		goto cR
	}
	hL = 1
cS:
	if hL != 0 {
		goto cT
	}
	hO = a6
	eu = aJ
	an = e
cU:
	oh = m.G1
	if oh == 0 {
		goto cV
	}
	aK = hO
	ez = eu
cW:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(h == 35) != 0 {
		goto cX
	}
	cE = ez
cY:
	oo = m.G1
	if oo == 0 {
		goto cZ
	}
	hT = cE
	hU = an
c0:
	aL = aK
	aM = hT
	as = hU
b:
	oq = m.G1
	if oq == 0 {
		goto c1
	}
	a8 = aL
	aN = aM
	aO = G
c2:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(h == 36) != 0 {
		goto c3
	}
	ay = as
c4:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(h == 37) != 0 {
		goto c5
	}
c6:
	ox = m.G1
	oy = m.G1
	if oy != 0 {
		goto c7
	}
	bG = base.B2i32(S == 0)
c8:
	if bG != 0 {
		goto c9
	}
	hV = 1
da:
	if hV != 0 {
		goto db
	}
	eB = bG
dc:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 39) != 0 {
		goto dd
	}
	hW = eB
de:
	hX = hW
df:
	oG = m.G1
	if oG == 0 {
		goto dg
	}
	hZ = hX
dh:
	a9 = hZ
	ba = aN
	bb = ay
	bc = aO
	bd = X
	be = c
	bf = x
	bg = A
	bh = Y
	bi = f
	bj = z
	bk = g
c:
	if S != 0 {
		goto di
	}
	h0 = d
dj:
	oI = m.G1
	if oI != 0 {
		goto dk
	}
	h1 = h0
dl:
	eC = a9
	eD = ba
	cF = h1
	eE = bb
	eF = bc
	eG = bd
	eH = be
	eI = bf
	eJ = bg
	eK = bh
	eL = bi
	eM = bj
	eN = bk
o:
	oJ = m.G1
	if oJ == 0 {
		goto dm
	}
	bH = eC
	cG = eD
	cH = cF
	cI = eE
	cJ = eF
	cK = eG
	cL = eH
	cM = eI
	cN = eJ
	cO = eK
	cP = eL
	cQ = eM
	cR = eN
h:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(h == 40) != 0 {
		goto dn
	}
do:
	oM = m.G1
	if oM == 0 {
		goto dp
	}
	eO = bH
	cS = cG
	cT = cH
	cU = cI
	cV = cJ
	cW = cK
	cX = cL
	cY = cM
	cZ = cN
	c0 = cO
	c1 = cP
	c2 = cQ
	c3 = cR
p:
	oN = m.G1
	if oN == 0 {
		goto dq
	}
	c4 = eO
dr:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(h == 41) != 0 {
		goto ds
	}
dt:
	oR = m.G1
	if oR == 0 {
		goto du
	}
	eP = c4
	eQ = cS
	eR = cT
	eS = cU
	eT = cV
	eU = cW
	eV = cX
	eW = cY
	eX = cZ
	eY = c0
	eZ = c1
	e0 = c2
	e1 = c3
q:
	oS = m.G1
	if oS == 0 {
		goto dv
	}
	e2 = eP
dw:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(h == 42) != 0 {
		goto dx
	}
dy:
	oW = m.G1
	if oW == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 60
	h7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(H)))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(H)+20))
	id = *(*int32)(unsafe.Add(a, uint32(H)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(H)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(H)+40))
	ij = *(*int32)(unsafe.Add(a, uint32(H)+44))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+48))
	il = *(*int32)(unsafe.Add(a, uint32(H)+52))
	im = *(*int32)(unsafe.Add(a, uint32(H)+56))
	in = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = h8
	az = in
	d = h9
	S = ia
	c5 = ib
	e3 = ic
	C = id
	e4 = ie
	e5 = ig
	c6 = ih
	D = ii
	E = ij
	N = ik
	F = il
	O = im
	goto C
a:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = w
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = v
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 60
	m.StepsLeft = b
	return 0
D:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	h = iu
	goto E
F:
	iw = m.G0
	bI = iw - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = d
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = e6
	bJ = base.B2i32(ao <= e6)
	bl = 1
	y = bI
	goto G
H:
	if bJ != 0 {
		dg = c5
		dh = bJ
		di = c6
		goto M
	}
	c7 = 2
	e7 = *(*int32)(unsafe.Add(a, uint32(ao<<(uint(c7)%32)+az-4)))
	iy = m.G0
	e8 = 16
	c8 = iy - e8
	m.G0 = c8
	e9 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = e9
	iz = *(*int32)(unsafe.Add(a, uint32(e9+8)))
	m.StepsLeft = b - 1
	fa = Fn6940(m, iz)
	a = m.M
	b = m.StepsLeft
	m.G0 = c8 + e8
	fb = base.B2i32(fa == 0)
	if fa == 0 {
		bN = ao
		bO = az
		dm = c7
		dn = fb
		do = e7
		goto i
	}
	c9 = c7
	bm = fb
	aP = e7
	goto I
J:
	da = 0
	iB = m.G1
	if iB == 2 {
		goto dA
	}
	aQ = aP
	fe = da
dB:
	iI = m.G1
	if iI == 2 {
		goto dC
	}
	db = da
dD:
	iP = m.G1
	if iP == 0 {
		goto dE
	}
	bK = fe
	fg = da
dF:
	iQ = m.G1
	if iQ == 0 {
		goto dG
	}
	bL = bK
dH:
	iR = m.G1
	fh = 0
	if base.B2i32(iR == fh)|base.B2i32(db == fh) != 0 {
		goto dI
	}
	dc = aQ
dJ:
	iU = m.G1
	if iU == 0 {
		goto dK
	}
	bn = dc
	fi = bL
dL:
	iV = m.G1
	if iV == 0 {
		goto dM
	}
	dd = fi
dN:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(db == 1) != 0 {
		goto dO
	}
	fk = bn
dP:
	i0 = m.G1
	if i0 == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ja = m.G1
	if ja == 1 {
		i = ao
		j = az
		k = d
		l = c9
		n = bm
		o = C
		p = bl
		q = aP
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 0
		goto a
	}
	bM = de
	goto K
dA:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 8
	iF = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(fd)))
	iH = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	aQ = iG
	fe = iH
	goto dB
r:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = fn
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fl
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = fm
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 8
	de = 0
	goto g
dC:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	db = iO
	goto dD
dE:
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bK = ff
	fg = ff & 32768
	goto dF
dG:
	if fg != 0 {
		bn = aQ
		fi = bK
		goto dL
	}
	bL = int32(uint32(bK)>>16) & 15
	goto dH
dI:
	m.StepsLeft = b - 1
	iS = Fn3097(m, aQ, bL)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		fl = aQ
		fm = bL
		fn = 0
		goto r
	}
	dc = iS
	goto dJ
dK:
	de = dc
	goto g
dM:
	iW = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	dd = iW
	goto dN
dO:
	m.StepsLeft = b - 1
	iY = Fn3097(m, bn, dd)
	a = m.M
	b = m.StepsLeft
	fj = 1
	iZ = m.G1
	if iZ == fj {
		fl = bn
		fm = dd
		fn = fj
		goto r
	}
	fk = iY
	goto dP
dQ:
	de = fk
	goto g
L:
	df = ao - 1
	if df != 0 {
		bN = df
		bO = az
		dm = bM
		dn = bm
		do = aP
		goto i
	}
	fs = df
	dj = bM
	dk = bm
	ft = aP
	dl = 2
	goto P
N:
	fq = dg
	fr = az
	goto O
Q:
	dp = 0
	dq = dl
	T = dj
	aA = dk
	ag = bl
	I = 1
	goto T
R:
	jf = *(*int32)(unsafe.Add(a, uint32(bO)))
	fu = jf
	fv = 0
	fw = base.B2i32(bN == 1)
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dq
	fx = base.B2i32(I == 0)
	if I == 0 {
		bH = dp
		cG = fx
		cH = d
		cI = T
		cJ = aA
		cK = C
		cL = ag
		cM = I
		cN = D
		cO = E
		cP = N
		cQ = F
		cR = O
		goto h
	}
	bP = base.B2i32(ag == 0)
	dr = fx
	goto V
W:
	if bP != 0 {
		fE = bP
		bs = dr
		J = aA
		U = ag
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, _consts[54]))
	ah = fy
	bQ = base.B2i32(fy == 2)
	goto X
Y:
	if bQ != 0 {
		dx = bQ
		dy = aA
		dz = ag
		goto j
	}
	jj = base.B2i32(ah == 0)
	if ah == 0 {
		bp = jj
		bq = aA
		br = ag
		goto d
	}
	fz = ah & 3
	if fz != 0 {
		bp = fz
		bq = aA
		br = ag
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	jk = base.B2i32(bo&31 != 5)
	if bo&31 != 5 {
		bp = bo
		bq = jk
		br = ag
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	ds = base.B2i32(fA != 1)
	if fA != 1 {
		bp = bo
		bq = ds
		br = ag
		goto d
	}
	fB = ah + 16
	if bo&8192 != 0 {
		goto dR
	}
	bR = fB
dS:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	fD = base.B2i32(fC == 10)
	if fC == 10 {
		dx = fD
		dy = ds
		dz = bR
		goto j
	}
	bp = fD
	bq = ds
	br = bR
d:
	dt = bp
	du = bq
	dv = br
	goto Z
dR:
	jl = *(*int32)(unsafe.Add(a, uint32(fB)))
	bR = jl
	goto dS
aa:
	dw = 1
	m.StepsLeft = b - 1
	Fn2356(m, dw, 16851338, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == dw {
		i = ah
		j = dt
		k = d
		l = T
		n = du
		o = C
		p = dv
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = dw
		goto a
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ah
	goto ad
af:
	bS = fE
	goto ag
ah:
	if bS != 0 {
		fO = bS
		aB = bs
		goto at
	}
	jr = *(*int32)(unsafe.Add(a, _consts[55]))
	bt = jr
	goto ai
aj:
	fF = js
	goto ak
al:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 2) != 0 {
		goto dT
	}
	dA = bt
dU:
	jw = m.G1
	if jw == 0 {
		goto dV
	}
dW:
	fG = dA
	goto am
dT:
	m.StepsLeft = b - 1
	ju = Fn6292(m, 16822804, 5)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		i = bt
		j = bs
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 2
		goto a
	}
	dA = ju
	goto dU
dV:
	*(*int32)(unsafe.Add(a, _consts[55])) = dA
	goto dW
an:
	bT = fG
	goto ao
ap:
	fH = 1
	m.StepsLeft = b - 1
	jz = Fn1828(m, T, 18654444, fH, bT)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == fH {
		i = bT
		j = bs
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 3
		goto a
	}
	fI = jz
	goto aq
ar:
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fK = base.B2i32(fJ != 10)
	fL = fK & base.B2i32(fJ&-3 != 0)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fL
	fM = fL
	fN = fK
	goto as
au:
	jD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aR = base.B2i32(jD != 2)
	goto av
aw:
	fP = jE
	goto ax
ay:
	jF = m.G1
	if S != 0 {
		goto dX
	}
	fQ = 1
dY:
	if fQ != 0 {
		goto dZ
	}
	dC = aR
d0:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(h == 5) != 0 {
		goto d1
	}
	dD = dC
d2:
	jN = m.G1
	if jN == 0 {
		goto d3
	}
	fR = dD
	goto az
dX:
	fQ = jF
	goto dY
dZ:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 4) != 0 {
		goto d4
	}
	dB = aR
d5:
	jJ = m.G1
	if jJ == 0 {
		eC = dB
		eD = aB
		cF = d
		eE = T
		eF = J
		eG = C
		eH = U
		eI = I
		eJ = D
		eK = E
		eL = N
		eM = F
		eN = O
		goto o
	}
	dC = dB
	goto d0
d4:
	m.StepsLeft = b - 1
	jH = Fn7129(m, d)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		i = aR
		j = aB
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 4
		goto a
	}
	dB = jH
	goto d5
d1:
	m.StepsLeft = b - 1
	jL = Fn1428(m, S, d)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		i = dC
		j = aB
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 5
		goto a
	}
	dD = jL
	goto d2
d3:
	eC = dD
	eD = aB
	cF = S
	eE = T
	eF = J
	eG = C
	eH = U
	eI = I
	eJ = D
	eK = E
	eL = N
	eM = F
	eN = O
	goto o
aA:
	jP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bU = base.B2i32(jP == 0)
	goto aB
aC:
	if bU != 0 {
		a9 = bU
		ba = aB
		bb = T
		bc = J
		bd = C
		be = U
		bf = I
		bg = D
		bh = E
		bi = N
		bj = F
		bk = O
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	dE = fS
	bV = base.B2i32(fS&18432 == 2048)
	ai = d
	goto aD
aE:
	if bV != 0 {
		dH = dE
		aj = ai
		goto aK
	}
	if ai == 0 {
		goto s
	}
	if ai&3 != 0 {
		goto s
	}
	bu = ai + 4
e:
	bW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bW == 0 {
		goto d6
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if jS&8220 != 0 {
		goto d7
	}
	fV = bW
d8:
	fW = fV
d9:
	bX = fW
	goto aF
s:
	switch ai {
	case 0:
		bu = 18652948
		goto e
	default:
	case 2:
		goto ea
	case 6:
		goto eb
	}
	if ai&1 != 0 {
		goto ec
	}
	fT = 18654428
ed:
	bu = fT
	goto e
eb:
	bu = 18652944
	goto e
ea:
	bu = 18652940
	goto e
ec:
	fT = 18652876
	goto ed
d6:
	fW = 0
	goto d9
d7:
	fU = bW
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(fU+20)))
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if jT&8220 != 0 {
		fU = dF
		goto ee
	}
	fV = dF
	goto d8
aG:
	fX = 1
	m.StepsLeft = b - 1
	jV = Fn5886(m, bX, ai, fX)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == fX {
		i = bX
		j = bV
		k = d
		l = ai
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 6
		goto a
	}
	dG = jV
	goto aH
aI:
	jY = *(*int32)(unsafe.Add(a, uint32(dG)))
	fY = jY
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj
	fZ = aj + 16
	if dH&8192 != 0 {
		goto ef
	}
	f0 = fZ
eg:
	j1 = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	f1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aC = f1
	bY = base.B2i32(f1 == 0)
	f = f0
	g = j1
	goto aM
ef:
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = j0
	goto eg
aN:
	if bY != 0 {
		dI = bY
		goto t
	}
	f2 = aC & 3
	if f2 != 0 {
		dI = f2
		goto t
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	f4 = base.B2i32(f3&31 == 5)
	if f3&31 == 5 {
		at = aC
		f5 = f4
		goto aT
	}
	dI = f4
t:
	dJ = dI
	goto aO
aP:
	m.StepsLeft = b - 1
	j4 = Fn4447(m, aC, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		i = aC
		j = dJ
		k = d
		l = aj
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 7
		goto a
	}
	dK = j4
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dK
	goto aS
aU:
	j8 = *(*int32)(unsafe.Add(a, uint32(at+12)))
	j9 = *(*int32)(unsafe.Add(a, _consts[56]))
	aD = base.B2i32(j9 != at)
	aE = j8
	goto aV
aW:
	f6 = ka
	goto aX
aY:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(h == 8) != 0 {
		goto eh
	}
	dO = U
ei:
	kH = m.G1
	if kH == 0 {
		c = dO
		goto a2
	}
	dP = dO
	goto aZ
eh:
	f7 = 0
	kc = m.G1
	if kc == 2 {
		goto ej
	}
	bZ = aj
	f9 = f7
ek:
	kj = m.G1
	if kj != 0 {
		goto el
	}
	dL = 0
em:
	kk = m.G1
	kl = m.G1
	if kl == 2 {
		goto en
	}
	ga = f7
eo:
	if base.B2i32(kk == 0)|base.B2i32(ga == 0) != 0 {
		goto ep
	}
	dM = bZ
eq:
	ku = m.G1
	if ku == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kG = m.G1
	if kG == 1 {
		i = at
		j = aD
		k = d
		l = aj
		n = J
		o = C
		p = U
		q = aE
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 8
		goto a
	}
	dO = gd
	goto ei
es:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = 0
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = bZ
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = dL
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 8
	gd = 0
	goto u
ej:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(f8)))
	ki = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	bZ = kh
	f9 = ki
	goto ek
el:
	dL = f9
	goto em
en:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ga = kr
	goto eo
ep:
	m.StepsLeft = b - 1
	ks = Fn1919(m, bZ)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		goto es
	}
	dM = ks
	goto eq
er:
	if dM < 0 {
		dN = dL
		goto v
	}
	gb = dM & 16777215
	kv = *(*int32)(unsafe.Add(a, _consts[40]))
	if kv <= gb {
		dN = 0
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(gb<<4)+uint32(_consts[41])))
	dN = kw
v:
	gd = dN
	goto u
a0:
	m.StepsLeft = b - 1
	kJ = Fn1953(m, aj, at)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		i = at
		j = aD
		k = d
		l = aj
		n = J
		o = C
		p = dP
		q = aE
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 9
		goto a
	}
	ge = kJ
	goto a1
a3:
	e = aj
	goto a4
a5:
	if aE != 0 {
		gE = at
		gF = aD
		gG = J
		aW = C
		ar = aE
		gH = D
		aX = E
		gI = F
		goto bA
	}
	kN = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		a9 = kN
		ba = aD
		bb = e
		bc = J
		bd = C
		be = c
		bf = aE
		bg = D
		bh = E
		bi = f
		bj = F
		bk = g
		goto c
	}
	gf = 0
	gg = f
	gh = f
	gi = gf
	gj = gf
	P = c + 16
	goto a6
a7:
	m.StepsLeft = b - 1
	kP = Fn1961(m, Q, e, y, c)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = b0
		p = c
		q = b1
		r = ak
		s = bv
		t = f
		u = P
		v = g
		w = 10
		goto a
	}
	dQ = kP
	goto a8
a9:
	if dQ == 13 {
		goto et
	}
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = gk
	dR = gk
eu:
	b2 = dR + Q
	b3 = dR
	goto ba
et:
	kS = *(*int32)(unsafe.Add(a, uint32(y)))
	dR = kS
	goto eu
bb:
	m.StepsLeft = b - 1
	kU = Fn1959(m, b2, e, c)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = b2
		p = c
		q = b3
		r = ak
		s = bv
		t = f
		u = P
		v = g
		w = 11
		goto a
	}
	dS = kU
	goto bc
bd:
	kX = *(*int32)(unsafe.Add(a, uint32(P)))
	kY = *(*int32)(unsafe.Add(a, uint32(y)))
	b4 = kY + Q
	aF = dS + b3
	aS = kX
	goto be
bf:
	m.StepsLeft = b - 1
	k0 = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, b4, e, c)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = b4
		p = c
		q = aF
		r = ak
		s = aS
		t = f
		u = P
		v = g
		w = 12
		goto a
	}
	b5 = k0
	goto bg
bh:
	if b5 != 0 {
		goto ev
	}
	if ac != 0 {
		goto ew
	}
	gl = Q
ex:
	aT = Q + aF
	b6 = gl
	b7 = ap
	b8 = ak
w:
	gm = 0
	gn = base.B2i32(uint32(aT) < uint32(e))
	if uint32(aT) < uint32(e) {
		Q = aT
		ac = b6
		ap = b7
		b0 = gn
		b1 = gm
		ak = b8
		bv = aS
		goto k
	}
	b9 = aT
	bw = b6
	dU = b7
	gp = gn
	bx = gm
	gq = b8
ey:
	if bw == 0 {
		a9 = b9
		ba = bw
		bb = e
		bc = dU
		bd = gp
		be = c
		bf = bx
		bg = gq
		bh = aS
		bi = f
		bj = P
		bk = g
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bx != 0 {
		goto ez
	}
	gr = 0
eA:
	gs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gs != 0 {
		goto eB
	}
	dV = bx
eC:
	aa = b9
	ca = dV + (b9 - bw)
	cb = dV
	aq = bw - f
	al = bx
	V = k3
	am = gs
	goto bi
ev:
	if Q == ak {
		b9 = Q
		bw = ac
		dU = ap
		gp = b5
		bx = aF
		gq = ak
		goto ey
	}
	dT = Q + aF
	if ac != 0 {
		aT = dT
		b6 = ac
		b7 = 0 - aF
		b8 = dT
		goto w
	}
	aT = dT
	b6 = 0
	b7 = ap
	b8 = ak
	goto w
ew:
	gl = ac
	goto ex
ez:
	gr = dU
	goto eA
eB:
	dV = gr
	goto eC
bj:
	m.StepsLeft = b - 1
	k5 = Fn5976(m, V, aq, ca)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		i = aa
		j = ca
		k = d
		l = e
		n = cb
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 13
		goto a
	}
	aG = k5
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5962(m, aG, V)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		i = aa
		j = aG
		k = d
		l = e
		n = cb
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 14
		goto a
	}
	goto bm
bn:
	aU = cb
	goto bo
bp:
	gt = k9
	goto bq
br:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(h == 15) != 0 {
		goto eD
	}
	dW = aG
eE:
	le = m.G1
	if le == 0 {
		gB = dW
		gC = aU
		goto bx
	}
	cc = dW
	goto bs
eD:
	m.StepsLeft = b - 1
	lc = Fn1428(m, S, aG)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		i = aa
		j = aG
		k = d
		l = e
		n = aU
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 15
		goto a
	}
	dW = lc
	goto eE
bt:
	m.StepsLeft = b - 1
	lg = Fn7129(m, cc)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		i = aa
		j = cc
		k = d
		l = e
		n = aU
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 16
		goto a
	}
	gu = lg
	goto bu
bv:
	dX = V + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	dY = base.B2i32(gv&32 == 0)
	if gv&32 == 0 {
		goto eF
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dX)))
	gw = lj
eG:
	if gw != f {
		eO = aa
		cS = dX
		cT = d
		cU = e
		cV = dY
		cW = aq
		cX = c
		cY = al
		cZ = V
		c0 = am
		c1 = f
		c2 = P
		c3 = g
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V+12)))
	gy = base.B2i32(g != gx)
	if g != gx {
		eO = aa
		cS = gy
		cT = d
		cU = e
		cV = dY
		cW = aq
		cX = c
		cY = al
		cZ = V
		c0 = am
		c1 = f
		c2 = P
		c3 = g
		goto p
	}
	gz = gy
	gA = dY
	goto bw
eF:
	gw = dX
	goto eG
by:
	aV = 0
	gD = base.B2i32(uint32(aa) < uint32(e))
	if uint32(aa) < uint32(e) {
		Q = aa
		ac = aV
		ap = aV
		b0 = gD
		b1 = al
		ak = aV
		bv = am
		goto k
	}
	dZ = aV
	d0 = aV
	d1 = gD
	d2 = aV
	goto bz
bB:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gJ = cd + 16
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+1)))
	if ln&32 != 0 {
		goto eH
	}
	gK = gJ
eI:
	gL = 12
	gM = *(*int32)(unsafe.Add(a, uint32(cd+gL)))
	lp = *(*int32)(unsafe.Add(a, uint32(c+gL)))
	d3 = cd
	ce = gM
	aH = base.B2i32(gM != lp)
	ad = gK
	cf = 1
	goto bC
eH:
	lo = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = lo
	goto eI
bD:
	if aH != 0 {
		d5 = d3
		gP = ce
		z = cf
		goto bJ
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cg = ce + ad
	ch = lr
	goto bE
bF:
	m.StepsLeft = b - 1
	lt = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, ad, cg, c)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		i = cg
		j = ch
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = cf
		v = g
		w = 17
		goto a
	}
	d4 = lt
	goto bG
bH:
	lw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gN = lw
	gO = base.B2i32(d4 == 0)
	goto bI
bK:
	gQ = *(*int32)(unsafe.Add(a, _consts[56]))
	ci = base.B2i32(gQ != d5)
	cj = gQ
	goto bL
bM:
	if ci != 0 {
		eg = ci
		eh = cj
		x = ar
		A = ad
		goto l
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if lz == 1 {
		goto eJ
	}
eK:
	lB = *(*int32)(unsafe.Add(a, _consts[37]))
	lC = *(*int32)(unsafe.Add(a, _consts[36]))
	ck = lC
	by = lB
	goto bN
eJ:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	lA = base.B2i32(gR&1 == 0)
	if gR&1 == 0 {
		eg = lA
		eh = cj
		x = ar
		A = ad
		goto l
	}
	goto eK
bO:
	m.StepsLeft = b - 1
	lE = Fn5881(m, ck, ad, ar, by)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		i = ck
		j = by
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = z
		v = g
		w = 18
		goto a
	}
	aY = lE
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aY
	goto bR
bS:
	gS = 0
	lI = m.G1
	if lI == 2 {
		goto eL
	}
	cl = c
	gU = gS
eM:
	lP = m.G1
	if lP == 2 {
		goto eN
	}
	gV = gS
eO:
	lW = m.G1
	if lW == 0 {
		goto eP
	}
	bz = gU
eQ:
	lY = m.G1
	if lY == 0 {
		goto eR
	}
	d8 = cl
eS:
	l5 = m.G1
	gZ = 0
	if base.B2i32(l5 == gZ)|base.B2i32(gV == gZ) != 0 {
		goto eT
	}
eU:
	l7 = m.G1
	if l7 == 0 {
		goto eV
	}
	d9 = d8
x:
	l8 = m.G1
	if l8 == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mi = m.G1
	if mi == 1 {
		i = aY
		j = by
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = z
		v = g
		w = 19
		goto a
	}
	cm = g1
	goto bT
eL:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 8
	lM = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(gT)))
	lO = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	cl = lN
	gU = lO
	goto eM
eX:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = 0
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = d8
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = bz
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	g1 = 0
	goto y
eN:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	gV = lV
	goto eO
eP:
	lX = m.G0
	gW = lX - 16
	m.G0 = gW
	bz = gW
	goto eQ
eR:
	if cl == 0 {
		goto eY
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(cl+68)))
	d6 = lZ & 16777215
	gX = base.B2i32(255 < uint32(d6))
	if gX == 0 {
		goto eZ
	}
	gY = gX
e0:
	*(*int32)(unsafe.Add(a, uint32(bz))) = d6
	d8 = gY
	goto eS
eY:
	d9 = 2
	goto x
eZ:
	l4 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	d7 = Fn1438(m, l4, d6)
	a = m.M
	b = m.StepsLeft
	if d7 != 2 {
		d9 = d7
		goto x
	}
	gY = d7
	goto e0
eT:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, bz)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		goto eX
	}
	goto eU
eV:
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	m.G0 = bz + 16
	g1 = d9
	goto y
bU:
	cn = 0
	g2 = 2
	mk = m.G1
	if mk == g2 {
		goto e1
	}
	bA = aY
	ea = cm
	co = cn
	eb = g2
	g3 = cn
	g4 = cn
e2:
	mv = m.G1
	if mv == 2 {
		goto e3
	}
	ec = cn
e4:
	mC = m.G1
	if mC == 0 {
		goto e5
	}
	cp = ea
	cq = g3
	ed = g4
e6:
	mE = m.G1
	g5 = 0
	if base.B2i32(mE == g5)|base.B2i32(ec == g5) != 0 {
		goto e7
	}
	ee = cp
e8:
	mH = m.G1
	if mH == 0 {
		goto e9
	}
	ef = co
fa:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(ec == 1) != 0 {
		goto fb
	}
	g8 = bA
fc:
	mM = m.G1
	if mM == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mW = m.G1
	if mW == 1 {
		i = aY
		j = cm
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = z
		v = g
		w = 20
		goto a
	}
	a2 = hc
	goto bV
e1:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 24
	mo = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	mq = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	bA = mp
	ea = mu
	co = mq
	eb = mr
	g3 = ms
	g4 = mt
	goto e2
A:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = hb
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bA
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = ed
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 24
	hc = 0
	goto z
e3:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	ec = mB
	goto e4
e5:
	mD = m.G0
	a0 = mD - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bA
	cp = a0 + 12
	cq = a0
	ed = a0 + 8
	goto e6
e7:
	g6 = 1
	m.StepsLeft = b - 1
	mF = Fn6715(m, g6, cp, ed, co, eb)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == g6 {
		g9 = cp
		ha = co
		hb = 0
		goto A
	}
	ee = mF
	goto e8
e9:
	mI = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	ef = mI
	goto fa
fb:
	m.StepsLeft = b - 1
	mK = Fn6716(m, ef, bA, ee)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	mL = m.G1
	if mL == g7 {
		g9 = ee
		ha = ef
		hb = g7
		goto A
	}
	g8 = mK
	goto fc
fd:
	m.G0 = cq + 16
	hc = g8
	goto z
bW:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a2
	hd = a2 + 16
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	he = 0
	hf = base.B2i32(mY&32 == he)
	if hf == he {
		goto fe
	}
	hg = hd
ff:
	hh = a2 + 12
	m0 = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = hh
	hj = hf
	hk = m0
	hl = hg
	goto bX
fe:
	mZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	hg = mZ
	goto ff
bY:
	hm = aH
	goto bZ
b0:
	hn = ei
	goto b1
b3:
	m4 = base.B2i32(uint32(e) <= uint32(ae))
	if uint32(e) <= uint32(ae) {
		et = ae
		aJ = m4
		G = K
		X = el
		Y = a3
		goto n
	}
	m.StepsLeft = b - 1
	cr = Fn5291(m, A, x, ae, e-ae, c)
	a = m.M
	b = m.StepsLeft
	hp = base.B2i32(cr < 0)
	if cr < 0 {
		et = ae
		aJ = cr
		G = K
		X = hp
		Y = a3
		goto n
	}
	af = ae + cr
	em = hp
	goto b4
b5:
	m.StepsLeft = b - 1
	m6 = Fn5458(m, c, ae, af, e)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		i = ae
		j = af
		k = d
		l = e
		n = K
		o = em
		p = c
		q = x
		r = A
		s = a3
		t = f
		u = z
		v = g
		w = 21
		goto a
	}
	bB = m6
	goto b6
b7:
	hq = base.B2i32(bB != af)
	if bB != af {
		ae = bB
		ho = af
		el = hq
		goto b2
	}
	hr = hq
	goto b8
b9:
	hs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ht = 0
	B = af + x
	en = hs
	bC = base.B2i32((z|base.B2i32(hs == ht))&1 == ht)
	goto ca
cb:
	if bC != 0 {
		a4 = B
		goto cc
	}
	if en != 0 {
		goto fg
	}
	hu = B
fh:
	cv = af
	aI = hu
	cw = bC
	goto f
fg:
	hu = af
	goto fh
cd:
	m.StepsLeft = b - 1
	nc = Fn5459(m, c, K, B, B)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		i = B
		j = af
		k = d
		l = e
		n = K
		o = a4
		p = c
		q = x
		r = A
		s = bC
		t = f
		u = z
		v = g
		w = 22
		goto a
	}
	W = nc
	goto ce
cf:
	nf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cs = nf
	goto cg
ch:
	m.StepsLeft = b - 1
	nh = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, W, B, c)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a4
		p = c
		q = x
		r = A
		s = cs
		t = f
		u = z
		v = g
		w = 23
		goto a
	}
	ct = nh
	goto ci
cj:
	hv = base.B2i32(ct == 0)
	if ct == 0 {
		cv = W
		aI = a4
		cw = hv
		goto f
	}
	bD = hv
	goto ck
cl:
	m.StepsLeft = b - 1
	nl = Fn5459(m, c, K, W, W)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a4
		p = c
		q = x
		r = A
		s = bD
		t = f
		u = z
		v = g
		w = 24
		goto a
	}
	a5 = nl
	goto cm
cn:
	cv = W
	aI = W
	cw = bD
	goto f
co:
	m.StepsLeft = b - 1
	np = Fn1961(m, a5, W, 0, c)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a5
		p = c
		q = x
		r = A
		s = bD
		t = f
		u = z
		v = g
		w = 25
		goto a
	}
	cu = np
	goto cp
cq:
	ns = base.B2i32(cu == 13)
	if cu == 13 {
		goto fi
	}
	hw = W
fj:
	hx = hw
	hy = ns
	goto cr
fi:
	hw = a5
	goto fj
cs:
	nu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	au = nu
	cx = aI - K
	ab = K - f
	goto ct
cu:
	m.StepsLeft = b - 1
	nw = Fn5976(m, au, ab, cx)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		i = B
		j = au
		k = d
		l = e
		n = cx
		o = aI
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 26
		goto a
	}
	av = nw
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5962(m, av, au)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		i = B
		j = au
		k = d
		l = e
		n = av
		o = aI
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 27
		goto a
	}
	goto cx
cy:
	aw = aI
	goto cz
cA:
	hz = nA
	goto cB
cC:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(h == 28) != 0 {
		goto fk
	}
	eo = au
fl:
	nF = m.G1
	if nF == 0 {
		goto fm
	}
	ax = eo
	goto cD
fk:
	m.StepsLeft = b - 1
	nD = Fn1428(m, S, av)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		i = B
		j = au
		k = d
		l = e
		n = av
		o = aw
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 28
		goto a
	}
	eo = nD
	goto fl
fm:
	ei = B
	ej = eo
	K = B
	ek = aw
	a3 = ab
	goto m
cE:
	m.StepsLeft = b - 1
	nH = Fn7129(m, av)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		i = B
		j = ax
		k = d
		l = e
		n = av
		o = aw
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 29
		goto a
	}
	hA = nH
	goto cF
cG:
	cy = ax + 16
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if nK&32 != 0 {
		goto fn
	}
	hB = cy
fo:
	if hB != f {
		eP = B
		eQ = ax
		eR = d
		eS = e
		eT = cy
		eU = aw
		eV = c
		eW = x
		eX = A
		eY = ab
		eZ = f
		e0 = z
		e1 = g
		goto q
	}
	nM = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if g != nM {
		eP = B
		eQ = ax
		eR = d
		eS = e
		eT = cy
		eU = aw
		eV = c
		eW = x
		eX = A
		eY = ab
		eZ = f
		e0 = z
		e1 = g
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hC = bE + 16
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	nN = base.B2i32(hD&32 == 0)
	if hD&32 == 0 {
		goto fp
	}
	nO = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = nO
fq:
	ep = base.B2i32(hE != A)
	if ep == 0 {
		goto fr
	}
	hH = B
	hI = nN
fs:
	hJ = hH
	eq = ep
	er = hI
	es = bE
	goto cH
fn:
	nL = *(*int32)(unsafe.Add(a, uint32(cy)))
	hB = nL
	goto fo
fp:
	hE = hC
	goto fq
fr:
	hF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	hG = base.B2i32(x == hF)
	if x == hF {
		ei = hG
		ej = ep
		K = B
		ek = bE
		a3 = ab
		goto m
	}
	hH = hG
	hI = B
	goto fs
cI:
	nQ = *(*int32)(unsafe.Add(a, _consts[21]))
	cz = nQ
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn2345(m, cz, 16880810, 0)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		i = cz
		j = eq
		k = d
		l = e
		n = er
		o = es
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 30
		goto a
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	nV = base.B2i32(uint32(e) <= uint32(G))
	if uint32(e) <= uint32(G) {
		a9 = nV
		ba = aJ
		bb = e
		bc = G
		bd = X
		be = c
		bf = x
		bg = A
		bh = Y
		bi = f
		bj = z
		bk = g
		goto c
	}
	nW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a6 = base.B2i32(nW == 0)
	goto cO
cP:
	hK = nX
	goto cQ
cR:
	hL = nY
	goto cS
cT:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(h == 31) != 0 {
		goto ft
	}
	R = a6
fu:
	n2 = m.G1
	if n2 == 0 {
		goto fv
	}
	cA = aJ
fw:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(h == 32) != 0 {
		goto fx
	}
	cB = cA
fy:
	n7 = m.G1
	if n7 == 0 {
		goto fz
	}
	bF = cB
fA:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(h == 33) != 0 {
		goto fB
	}
	a7 = e
fC:
	ob = m.G1
	if ob|a7 == 0 {
		goto fD
	}
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(h == 34) != 0 {
		goto fE
	}
	cC = bF
fF:
	of = m.G1
	if of == 0 {
		goto fG
	}
	hO = R
	eu = cC
	an = a7
	goto cU
ft:
	m.StepsLeft = b - 1
	n0 = Fn5459(m, c, G, e, e)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		i = a6
		j = aJ
		k = d
		l = e
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 31
		goto a
	}
	R = n0
	goto fu
fv:
	n3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = n3
	goto fw
fx:
	m.StepsLeft = b - 1
	n5 = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, R, e, c)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		i = R
		j = cA
		k = d
		l = e
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 32
		goto a
	}
	cB = n5
	goto fy
fz:
	hM = base.B2i32(cB == 0)
	if cB == 0 {
		aL = R
		aM = hM
		as = e
		goto b
	}
	bF = hM
	goto fA
fB:
	m.StepsLeft = b - 1
	n9 = Fn5459(m, c, G, R, R)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		i = R
		j = bF
		k = d
		l = e
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 33
		goto a
	}
	a7 = n9
	goto fC
fD:
	aL = R
	aM = bF
	as = R
	goto b
fE:
	m.StepsLeft = b - 1
	od = Fn1961(m, a7, R, 0, c)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		i = R
		j = bF
		k = d
		l = a7
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 34
		goto a
	}
	cC = od
	goto fF
fG:
	og = base.B2i32(cC == 13)
	if cC == 13 {
		goto fH
	}
	hN = R
fI:
	aL = R
	aM = og
	as = hN
	goto b
fH:
	hN = a7
	goto fI
cV:
	oi = base.B2i32(an-G < x)
	if an-G < x {
		aL = oi
		aM = eu
		as = an
		goto b
	}
	ev = an - x
	if x != 0 {
		goto fJ
	}
fK:
	cD = 0
fL:
	if cD != 0 {
		aL = ev
		aM = cD
		as = an
		goto b
	}
	aK = ev
	ez = cD
	goto cW
fJ:
	ew = ev
	ex = A
	hP = x
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	hQ = oj - ok
	if hQ != 0 {
		cD = hQ
		goto fL
	}
	ey = 1
	hR = hP - ey
	if hR != 0 {
		ew = ew + ey
		ex = ex + ey
		hP = hR
		goto fM
	}
	goto fK
cX:
	m.StepsLeft = b - 1
	om = Fn5463(m, c, G, aK, an)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		i = aK
		j = ez
		k = d
		l = an
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 35
		goto a
	}
	cE = om
	goto cY
cZ:
	op = base.B2i32(aK == cE)
	if aK == cE {
		goto fN
	}
	hS = an
fO:
	hT = op
	hU = hS
	goto c0
fN:
	hS = aK
	goto fO
c1:
	or = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a8 = or
	aN = G - f
	aO = as - G
	goto c2
c3:
	m.StepsLeft = b - 1
	ot = Fn5976(m, a8, aN, aO)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		i = a8
		j = aN
		k = d
		l = as
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 36
		goto a
	}
	ay = ot
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn5962(m, ay, a8)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		i = a8
		j = aN
		k = d
		l = ay
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 37
		goto a
	}
	goto c6
c7:
	bG = a8
	goto c8
c9:
	hV = ox
	goto da
db:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(h == 38) != 0 {
		goto fP
	}
	eA = bG
fQ:
	oC = m.G1
	if oC == 0 {
		hX = eA
		goto df
	}
	eB = eA
	goto dc
fP:
	m.StepsLeft = b - 1
	oA = Fn1428(m, S, ay)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		i = bG
		j = aN
		k = d
		l = ay
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 38
		goto a
	}
	eA = oA
	goto fQ
dd:
	m.StepsLeft = b - 1
	oE = Fn7129(m, ay)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		i = eB
		j = aN
		k = d
		l = ay
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 39
		goto a
	}
	hW = oE
	goto de
dg:
	hY = y + 12
	*(*int32)(unsafe.Add(a, uint32(y))) = hY
	oH = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = oH
	goto dh
di:
	h0 = S
	goto dj
dk:
	h1 = d
	goto dl
dm:
	m.G0 = y + 16
	m.StepsLeft = b
	return cF
dn:
	h2 = 1
	m.StepsLeft = b - 1
	Fn6954(m, bH, 0, h2)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == h2 {
		i = bH
		j = cG
		k = cH
		l = cI
		n = cJ
		o = cK
		p = cL
		q = cM
		r = cN
		s = cO
		t = cP
		u = cQ
		v = cR
		w = 40
		goto a
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	oO = *(*int32)(unsafe.Add(a, _consts[21]))
	c4 = oO
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn2345(m, c4, 16880810, 0)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		i = c4
		j = cS
		k = cT
		l = cU
		n = cV
		o = cW
		p = cX
		q = cY
		r = cZ
		s = c0
		t = c1
		u = c2
		v = c3
		w = 41
		goto a
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	oT = *(*int32)(unsafe.Add(a, _consts[21]))
	e2 = oT
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn2345(m, e2, 16880810, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		i = e2
		j = eQ
		k = eR
		l = eS
		n = eT
		o = eU
		p = eV
		q = eW
		r = eX
		s = eY
		t = eZ
		u = e0
		v = e1
		w = 42
		goto a
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, nM, nN, nO, nP, nQ, h, nR, nS, nT, nU, nV, nW, nX, nY, nZ int32
	var n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of int32
	var g, cx, r, cy, p, d, iF, bO, aT, iG, aU, iH, be, iI, aV, aW int32
	var aX, bP, aY, aZ, a0, bQ, cz, a1, a2, og, oh, oi, oj, ok, ol, om int32
	var k, on, iJ, iK, dG, iL, iM, dH, l, dI, c, n, e, oo, iN, cA int32
	var dJ, bf, iO, iP, dK, bR, dL, cB, iQ, iR, dM, dN, iS, iT, iU, iV int32
	var dO, iW, iX, iY, dP, iZ, i0, i1, dQ, dR, i2, op, i3, an, cC, o int32
	var oq, cD, i4, i5, cE, i6, bg, dS, or, i7, i8, i9, ja, jb, jc, jd int32
	var je, ao, jf, jg, a3, bS, bT, bU, bV, jh, bh, bW, ji, jj, cF, a4 int32
	var bi, jk, dT, cG, cH, os, jl, dU, ot, jm, bX, bY, cI, bj, ou, jn int32
	var ov, ow, cJ, a5, bk, dV, jo, dW, bZ, cK, jp, ox, jq, jr, js, jt int32
	var ju, cL, dX, jv, dY, oy, dZ, d0, bl, d1, cM, b0, jw, oz, oA, jx int32
	var bm, bn, bo, bp, bq, jy, jz, jA, cN, jB, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, oB, ed, s, t, ee, b1, b2, jC, cO, b3, ef int32
	var eg, cP, eh, ei, b4, ej, x, y, oC, f, oD, jD, oE, oF, jE, ek int32
	var jF, cQ, br, ag, ah, q, u, v, oG, oH, oI, ai, oJ, A, jG, el int32
	var em, cR, b5, cS, jH, oK, jI, jJ, jK, jL, jM, jN, cT, en, eo, ep int32
	var oL, eq, er, es, et, b6, b7, oM, jO, jP, oN, jQ, cU, cV, cW, ap int32
	var oO, ae, jR, eu, ev, ew, b8, cX, jS, oP, jT, jU, jV, jW, jX, jY int32
	var cY, ex, jZ, ey, ez, oQ, eA, eB, eC, cZ, eD, b9, ca, oR, j0, j1 int32
	var oS, j2, cb, cc, cd, eE, j3, c0, oT, c1, eF, aq, eG, eH, eI, B int32
	var a6, ar, af, aj, as, a7, oU, oV, oW, ce, c2, j4, oX, j5, j6, c3 int32
	var j7, j8, eJ, eK, j9, cf, ka, kb, c4, cg, kc, kd, eL, eM, ke, ch int32
	var c5, kf, oY, kg, kh, ki, kj, kk, kl, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, oZ int32
	var km, o0, o1, o2, o3, o4, o5, o6, kn, o7, o8, o9, pa, pb, pc, pd int32
	var ko, pe, pf, bs, e9, pg, kp, ph, pi, pj, pk, pl, pm, pn, po, kq int32
	var pp, pq, pr, ps, pt, pu, pv, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, pw, kr, px, py int32
	var pz, pA, pB, pC, pD, ks, pE, pF, pG, pH, pI, pJ, pK, kt, pL, pM int32
	var bt, fv, pN, ku, pO, pP, pQ, pR, pS, pT, pU, pV, kv, pW, pX, pY int32
	var pZ, p0, p1, p2, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, p3, kw int32
	var p4, p5, p6, p7, p8, p9, qa, kx, qb, qc, qd, qe, qf, qg, qh, ky int32
	var qi, qj, bu, fW, qk, kz, ql, qm, qn, qo, qp, qq, qr, qs, kA, qt int32
	var qu, qv, qw, qx, qy, qz, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var qA, kB, qB, qC, qD, qE, qF, qG, qH, kC, qI, qJ, qK, qL, qM, qN int32
	var qO, kD, qP, qQ, bv, gn, qR, kE, qS, qT, qU, qV, qW, qX, qY, qZ int32
	var kF, q0, q1, q2, q3, q4, q5, q6, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, q7, kG, q8, q9, ra, rb, rc, rd, re, kH, rf, rg, rh, ri int32
	var rj, rk, rl, kI, rm, rn, bw, gP, ro, kJ, rp, rq, rr, rs, rt, ru int32
	var rv, rw, kK, rx, ry, rz, rA, rB, rC, rD, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, rE, kL, rF, rG, rH, rI, rJ, rK, rL, kM, rM, rN int32
	var rO, rP, rQ, rR, rS, kN, rT, rU, bx, hg, rV, kO, rW, rX, rY, rZ int32
	var r0, r1, r2, r3, kP, r4, r5, r6, r7, r8, r9, sa, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, c6, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, sb, kQ, kR, kS, kT, kU, kV, kW, hG, kX int32
	var kY, kZ, hH, k0, k1, k2, k3, k4, k5, k6, k7, hI, k8, k9, la, lb int32
	var lc, sc, hJ, hK, sd, ld, le, lf, c7, hL, c8, c9, da, db, dc, hM int32
	var ci, cj, dd, ck, de, cl, df, a8, a9, dg, dh, cm, di, dj, dk, dl int32
	var dm, dn, se, lg, cn, lh, li, do, co, lj, lk, hN, hO, hP, ll, lm int32
	var ln, at, lo, dp, dq, dr, by, lp, lq, lr, hQ, z, ak, hR, cp, ls int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, sf, hS, lt, lu, lv int32
	var ba, cq, hT, hU, hV, hW, sg, lw, lx, hX, ly, lz, hY, bK, hZ, bb int32
	var bc, h0, h1, cr, ds, lA, sh, lB, lC, lD, lE, lF, lG, h2, lH, lI int32
	var lJ, h3, h4, si, cs, h5, dt, bL, ct, bd, cu, cv, lK, lL, lM, lN int32
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, au, av, aw, ax int32
	var ay, al, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, am, aQ, aR, sj, l6, l7, l8, l9, ma, mb, mc, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, sk, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, sl, mW, sm, sn int32
	var so, sp, sq, sr, ss, mX, st, su, sv, sw, sx, sy, sz, mY, sA, sB int32
	var bM, h6, sC, mZ, sD, sE, sF, sG, sH, sI, sJ, sK, m0, sL, sM, sN int32
	var sO, sP, sQ, sR, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, sS, sT int32
	var sU, sV, sW, sX, i, sY, sZ, s0 int32
	var h7, s1, w, h8, du, m1, h9, s2, s3, ia, m2, m3, ib, ic, m4, id int64
	var dv, m5, m6, m7, s4, ie, m8, m9, na, s5, s6, ig, nb, s7, s8, s9 int64
	var ih, nc, ta, nd, ne, tb, tc, ii, nf, td, te, dw, ng, nh, tf, tg int64
	var ij, ni, th, ti, tj, ik, nj, tk, nk, nl, tl, tm, il, nm, tn, to int64
	var dx, nn, no, tp, tq, im, np, tr, ts, tt, in, nq, tu, nr, ns, tv int64
	var tw, io, nt, tx, ty, dy, nu, dz, tz, ip, nv, tA, cw, tB, dA, nw int64
	var tC, iq, nx, dB, tD, ir, ny, tE, dC, tF, is, nz, tG, nA, it, iu int64
	var iv, iw, ix, iy, iz, iA, dD, tH, dE, nB, tI, nC, dF, bN, nD, nE int64
	var tJ, tK, iB, nF, tL, tM, tN, iC, nG, tO, nH, nI, tP, tQ, iD, nJ int64
	var tR, tS, iE, aS, nK, nL, ad int64
	_, _, _, _, _, _, _ = ph, pO, ql, qS, rp, rW, sD
	j = 0
	h7 = 0
	nM = m.G1
	if nM == 2 {
		goto g
	}
	g = l0
	cx = l1
	r = l2
	cy = l3
	p = l4
	d = l5
	iF = j
	bO = j
	aT = j
	iG = j
	aU = j
	iH = j
	be = j
	iI = j
	aV = j
	aW = j
	aX = j
	bP = j
	aY = j
	aZ = j
	a0 = j
	bQ = j
	cz = j
	a1 = j
	a2 = j
	w = h7
h:
	og = m.G1
	if og == 2 {
		goto i
	}
	k = j
j:
	on = m.G1
	if on == 0 {
		goto k
	}
	dH = cx
	l = cy
	dI = iF
	c = iG
	n = iH
	e = iI
l:
	oo = m.G1
	if oo == 0 {
		goto m
	}
	an = dH
	cC = dI
	o = cz
n:
	oq = m.G1
	if oq == 0 {
		goto o
	}
	ja = an
	jb = r
	jc = p
	jd = cC
	je = bO
	ao = aU
	jf = be
	jg = aV
	a3 = bP
	bS = a0
	bT = bQ
	bU = a1
	bV = a2
p:
	jh = ja
	bh = jb
	bW = jc
	ji = jd
	jj = je
	cF = aT
	a4 = jf
	bi = jg
	jk = aW
	dT = aX
	cG = aY
	cH = aZ
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = m.G1
	if os == 0 {
		goto r
	}
	bX = jh
	bY = ji
	cI = jj
	bj = jk
s:
	ou = m.G1
	jn = 0
	if base.B2i32(ou == jn)|base.B2i32(k == jn) != 0 {
		goto t
	}
u:
	ow = m.G1
	if ow == 0 {
		goto v
	}
	d2 = bX
	d3 = bh
	d4 = bW
	d5 = bY
	d6 = cI
	d7 = cF
	d8 = a4
	d9 = bi
	ea = dT
	eb = cG
	ec = cH
w:
	oB = m.G1
	if oB == 0 {
		au = g
		av = d2
		aw = d3
		ax = l
		ay = d4
		al = d
		az = d5
		aA = d6
		aB = d7
		aC = c
		aD = ao
		aE = n
		aF = d8
		aG = e
		aH = d9
		aI = bj
		aJ = ea
		aK = a3
		aL = k
		aM = eb
		aN = ec
		aO = bS
		aP = bT
		am = o
		aQ = bU
		aR = bV
		aS = w
		goto b
	}
	ed = d2
	s = d3
	t = d4
	ee = d5
	b1 = d6
	b2 = d7
	jC = ao
	cO = d8
	b3 = d9
	ef = bj
	eg = ea
	cP = a3
	eh = eb
	ei = ec
	b4 = bS
	ej = bT
	x = bU
	y = bV
x:
	oC = m.G1
	if oC != 0 {
		goto y
	}
	f = int32(uint32(c) >> 1)
z:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
B:
	oF = m.G1
	if oF == 0 {
		goto C
	}
	cQ = ed
	br = ee
	ag = ef
	ah = eg
	q = eh
	u = ei
	v = ej
D:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
F:
	oI = m.G1
	if oI == 0 {
		goto G
	}
	eF = cQ
	aq = l
	eG = br
	eH = b1
	eI = b2
	B = n
	a6 = cO
	ar = b3
	af = ag
	aj = ah
	as = cP
	a7 = b4
H:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
J:
	oW = m.G1
	if oW == 0 {
		goto K
	}
	eO = eF
	eP = s
	eQ = aq
	eR = t
	eS = eG
	eT = eH
	eU = eI
	eV = f
	eW = B
	eX = a6
	eY = ar
	eZ = af
	e0 = aj
	e1 = as
	e2 = q
	e3 = u
	e4 = a7
	e5 = v
	e6 = o
	e7 = x
	e8 = y
	it = w
L:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	pv = m.G1
	if pv == 0 {
		goto O
	}
	fa = eO
	fb = eP
	fc = eQ
	fd = eR
	fe = eS
	ff = eT
	fg = eU
	fh = eV
	fi = eW
	fj = eX
	fk = eY
	fl = eZ
	fm = e0
	fn = e1
	fo = e2
	fp = e3
	fq = e4
	fr = e5
	fs = e6
	ft = e7
	fu = e8
	iu = it
P:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	p2 = m.G1
	if p2 == 0 {
		goto S
	}
	fw = g
	fx = fa
	fy = fb
	fz = fc
	fA = fd
	fB = d
	fC = fe
	fD = ff
	fE = fg
	fF = c
	fG = fh
	fH = fi
	fI = fj
	fJ = e
	fK = fk
	fL = fl
	fM = fm
	fN = fn
	fO = k
	fP = fo
	fQ = fp
	fR = fq
	fS = fr
	fT = fs
	fU = ft
	fV = fu
	iv = iu
T:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(fO == 6) != 0 {
		goto U
	}
V:
	qz = m.G1
	if qz == 0 {
		goto W
	}
	fX = fw
	fY = fx
	fZ = fy
	f0 = fz
	f1 = fA
	f2 = fB
	f3 = fC
	f4 = fD
	f5 = fE
	f6 = fF
	f7 = fG
	f8 = fH
	f9 = fI
	ga = fJ
	gb = fK
	gc = fL
	gd = fM
	ge = fN
	gf = fO
	gg = fP
	gh = fQ
	gi = fR
	gj = fS
	gk = fT
	gl = fU
	gm = fV
	iw = iv
X:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(gf == 7) != 0 {
		goto Y
	}
Z:
	q6 = m.G1
	if q6 == 0 {
		goto aa
	}
	gp = fX
	gq = fY
	gr = fZ
	gs = f0
	gt = f1
	gu = f2
	gv = f3
	gw = f4
	gx = f5
	gy = f6
	gz = f7
	gA = f8
	gB = f9
	gC = ga
	gD = gb
	gE = gc
	gF = gd
	gG = ge
	gH = gf
	gI = gg
	gJ = gh
	gK = gi
	gL = gj
	gM = gk
	gN = gl
	gO = gm
	ix = iw
ab:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(gH == 8) != 0 {
		goto ac
	}
ad:
	rD = m.G1
	if rD == 0 {
		goto ae
	}
	gQ = gp
	gR = gq
	gS = gr
	gT = gs
	gU = gt
	gV = gu
	gW = gv
	gX = gw
	gY = gx
	gZ = gy
	g0 = gz
	g1 = gA
	g2 = gB
	g3 = gC
	g4 = gD
	g5 = gE
	g6 = gF
	g7 = gG
	g8 = gH
	g9 = gI
	ha = gJ
	hb = gK
	hc = gL
	hd = gM
	he = gN
	hf = gO
	iy = ix
af:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(g8 == 9) != 0 {
		goto ag
	}
ah:
	sa = m.G1
	if sa == 0 {
		goto ai
	}
	hh = gQ
	hi = gR
	hj = gS
	hk = gT
	hl = gU
	hm = gV
	hn = gW
	ho = gX
	hp = gY
	hq = gZ
	hr = g0
	hs = g1
	c6 = g2
	ht = g3
	hu = g4
	hv = g5
	hw = g6
	hx = g7
	hy = g8
	hz = g9
	hA = ha
	hB = hb
	hC = hc
	hD = hd
	hE = he
	hF = hf
	iz = iy
aj:
	sb = m.G1
	if sb|c6 == 0 {
		c7 = hh
		hL = hi
		c8 = hj
		c9 = hk
		da = hl
		db = hm
		dc = hn
		hM = ho
		ci = hp
		cj = hq
		dd = hr
		ck = hs
		de = c6
		cl = ht
		df = hu
		a8 = hv
		a9 = hw
		dg = hx
		dh = hy
		cm = hz
		di = hA
		dj = hB
		dk = hC
		dl = hD
		dm = hE
		dn = hF
		dF = iz
		goto ak
	}
	kQ = hh
	kR = hi
	kS = hj
	kT = hk
	kU = hl
	kV = hm
	kW = hn
	hG = ho
	kX = hp
	kY = hq
	kZ = hr
	hH = hs
	k0 = c6
	k1 = ht
	k2 = hu
	k3 = hv
	k4 = hw
	k5 = hx
	k6 = hy
	k7 = hz
	hI = hA
	k8 = hB
	k9 = hC
	la = hD
	lb = hE
	lc = hF
	iA = iz
al:
	sc = m.G1
	if sc == 0 {
		goto am
	}
	ld = kR
	le = kW
	lf = kX
	nC = iA
an:
	c7 = kQ
	hL = ld
	c8 = kS
	c9 = kT
	da = kU
	db = kV
	dc = le
	hM = hG
	ci = lf
	cj = kY
	dd = kZ
	ck = hH
	de = k0
	cl = k1
	df = k2
	a8 = k3
	a9 = k4
	dg = k5
	dh = k6
	cm = k7
	di = hI
	dj = k8
	dk = k9
	dl = la
	dm = lb
	dn = lc
	dF = nC
ak:
	se = m.G1
	if se == 0 {
		goto ao
	}
	ll = hL
	lm = dc
	ln = hM
ap:
	at = c7
	lo = ll
	dp = c8
	dq = c9
	dr = da
	by = db
	lp = lm
	lq = ln
	lr = ci
	hQ = cj
	z = dd
	ak = ck
	hR = de
	cp = cl
	ls = df
	bz = a8
	bA = a9
	bB = dg
	bC = dh
	bD = cm
	bE = di
	bF = dj
	bG = dk
	bH = dl
	bI = dm
	bJ = dn
	bN = dF
aq:
	sf = m.G1
	if sf == 0 {
		goto ar
	}
	lP = lo
	lQ = dp
	lR = dq
	lS = dr
	lT = lp
	lU = lq
	lV = lr
	lW = hQ
	lX = hR
	lY = cp
	lZ = ls
as:
	au = at
	av = lP
	aw = lQ
	ax = lR
	ay = lS
	al = by
	az = lT
	aA = lU
	aB = lV
	aC = lW
	aD = z
	aE = ak
	aF = lX
	aG = lY
	aH = lZ
	aI = bz
	aJ = bA
	aK = bB
	aL = bC
	aM = bD
	aN = bE
	aO = bF
	aP = bG
	am = bH
	aQ = bI
	aR = bJ
	aS = bN
b:
	sj = m.G1
	if sj == 0 {
		goto at
	}
au:
	l6 = au
	l7 = av
	l8 = aw
	l9 = ax
	ma = ay
	mb = al
	mc = az
	md = aA
	me = aB
	mf = aC
	mg = aD
	mh = aE
	mi = aF
	mj = aG
	mk = aH
	ml = aI
	mm = aJ
	mn = aK
	mo = aL
	mp = aM
	mq = aN
	mr = aO
	ms = aP
	mt = am
	mu = aQ
	mv = aR
	nK = aS
av:
	sk = m.G1
	if sk == 0 {
		goto aw
	}
	mw = l6
	mx = l7
	my = l8
	mz = l9
	mA = ma
	mB = mb
	mC = mc
	mD = md
	mE = me
	mF = mf
	mG = mg
	mH = mh
	mI = mi
	mJ = mj
	mK = mk
	mL = ml
	mM = mm
	mN = mn
	mO = mo
	mP = mp
	mQ = mq
	mR = mr
	mS = ms
	mT = mt
	mU = mu
	mV = mv
	nL = nK
ax:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(mO == 10) != 0 {
		goto ay
	}
az:
	sR = m.G1
	if sR == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
g:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 108
	nQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(h)))
	nS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	nW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	nX = *(*int32)(unsafe.Add(a, uint32(h)+28))
	nY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	nZ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	n1 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	s1 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	n2 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	n4 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	n6 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	n7 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	n8 = *(*int32)(unsafe.Add(a, uint32(h)+80))
	n9 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	oa = *(*int32)(unsafe.Add(a, uint32(h)+88))
	ob = *(*int32)(unsafe.Add(a, uint32(h)+92))
	oc = *(*int32)(unsafe.Add(a, uint32(h)+96))
	od = *(*int32)(unsafe.Add(a, uint32(h)+100))
	oe = *(*int32)(unsafe.Add(a, uint32(h)+104))
	of = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = nR
	cx = of
	r = nS
	cy = nT
	p = nU
	d = nV
	iF = nW
	bO = nX
	aT = nY
	iG = nZ
	aU = n0
	iH = n1
	be = n2
	iI = n3
	aV = n4
	aW = n5
	aX = n6
	bP = n7
	aY = n8
	aZ = n9
	a0 = oa
	bQ = ob
	cz = oc
	a1 = od
	a2 = oe
	w = s1
	goto h
a:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = ac
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = ab
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 108
	m.StepsLeft = b
	return
i:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	k = om
	goto j
k:
	iJ = base.B2i32(uint32(r) < uint32(p))
	if iJ == 0 {
		goto aB
	}
	iK = cy
	dG = r
	iL = cx
	iM = p
aC:
	dH = base.B2i32(23 < uint32(dG))
	l = iK
	dI = iJ
	c = dG
	n = iL
	e = iM
	goto l
aB:
	iK = cx
	dG = p
	iL = cy
	iM = r
	goto aC
m:
	if dH != 0 {
		op = *(*int32)(unsafe.Add(a, uint32(d)))
		i3 = c << 1
		an = i3
		cC = base.B2i32(uint32(e) < uint32(i3))
		o = op
		goto n
	}
	iN = r + p
	if c == 0 {
		goto f
	}
	if e == 0 {
		goto f
	}
	cA = iN - 1
	if cA != 0 {
		goto aD
	}
	m8 = h7
aE:
	*(*uint32)(unsafe.Add(a, uint32(cA<<2+g))) = uint32(m8)
	m.StepsLeft = b
	return
aD:
	bf = 0
	iO = bO
	iP = aT
	dK = n
	h8 = h7
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 0
	if uint32(c) <= uint32(bf) {
		goto aG
	}
	bR = 0
aH:
	dL = bf + 1
	if uint32(bf) < uint32(e) {
		goto aI
	}
	cB = e
aJ:
	iQ = base.B2i32(uint32(cB) <= uint32(bR))
	if iQ == 0 {
		goto aK
	}
	iZ = bR
	i0 = iQ
	i1 = cB
	dQ = iO
	dR = iP
	m4 = du
	id = du
aL:
	dv = 1000000000
	m5 = base.I64_div_u_s(h8, dv)
	m6 = h8 - m5*dv + m4
	m7 = base.I64_div_u_s(m6, dv)
	s4 = m6 - m7*dv
	*(*uint32)(unsafe.Add(a, uint32(bf<<2+g))) = uint32(s4)
	ie = id + m5 + m7
	i2 = dK + 4
	if cA != dL {
		bf = dL
		iO = dQ
		iP = dR
		dK = i2
		h8 = ie
		goto aF
	}
	if 1000000000 <= uint64(ie) {
		eO = iZ
		eP = i0
		eQ = l
		eR = p
		eS = i1
		eT = dQ
		eU = dR
		eV = aU
		eW = i2
		eX = cA
		eY = aV
		eZ = aW
		e0 = aX
		e1 = bP
		e2 = aY
		e3 = aZ
		e4 = a0
		e5 = bQ
		e6 = cz
		e7 = a1
		e8 = a2
		it = id
		goto L
	}
	m8 = ie
	goto aE
f:
	dJ = iN << 2
	if dJ == 0 {
		l6 = g
		l7 = dJ
		l8 = r
		l9 = l
		ma = p
		mb = d
		mc = dI
		md = bO
		me = aT
		mf = c
		mg = aU
		mh = n
		mi = be
		mj = e
		mk = aV
		ml = aW
		mm = aX
		mn = bP
		mo = k
		mp = aY
		mq = aZ
		mr = a0
		ms = bQ
		mt = cz
		mu = a1
		mv = a2
		nK = w
		goto av
	}
	base.MemoryFill(m, g, int32(0), dJ)
	m.StepsLeft = b
	return
aG:
	bR = bf - c + 1
	goto aH
aI:
	cB = dL
	goto aJ
aK:
	iR = bR << 2
	dM = iR + l
	dN = dK - iR
	iS = 0
	iT = cB - bR
	m1 = du
	h9 = du
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(dN))))
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(dM))))
	ia = s2*s3 + m1
	iU = iS + 1
	iV = base.B2i32(iU != 18)
	if iV == 0 {
		goto aN
	}
	dO = iU
	ib = ia
	ic = h9
aO:
	iW = 4
	iX = dM + iW
	iY = dN - iW
	dP = iT - 1
	if dP != 0 {
		dM = iX
		dN = iY
		iS = dO
		iT = dP
		m1 = ib
		h9 = ic
		goto aM
	}
	iZ = iX
	i0 = iV
	i1 = iY
	dQ = dO
	dR = dP
	m4 = ib
	id = ic
	goto aL
aN:
	m2 = 1000000000
	m3 = base.I64_div_u_s(ia, m2)
	dO = 0
	ib = ia - m3*m2
	ic = m3 + h9
	goto aO
o:
	if cC != 0 {
		ed = an
		s = r
		t = p
		ee = cC
		b1 = bO
		b2 = aT
		jC = aU
		cO = be
		b3 = aV
		ef = aW
		eg = aX
		cP = bP
		eh = aY
		ei = aZ
		b4 = a0
		ej = bQ
		x = a1
		y = a2
		goto x
	}
	cD = r + p
	i4 = cD << 2
	i5 = 0
	cE = base.B2i32(i4 == i5)
	if cE == i5 {
		goto aP
	}
aQ:
	i6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	dS = base.B2i32(uint32((i6-bg)>>2) < uint32(an))
	if uint32((i6-bg)>>2) < uint32(an) {
		fa = an
		fb = r
		fc = l
		fd = p
		fe = dS
		ff = cE
		fg = aT
		fh = aU
		fi = n
		fj = be
		fk = aV
		fl = aW
		fm = aX
		fn = bg
		fo = aY
		fp = aZ
		fq = a0
		fr = cD
		fs = o
		ft = a1
		fu = a2
		iu = w
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + an<<2
	if e == 0 {
		au = g
		av = an
		aw = r
		ax = l
		ay = p
		al = d
		az = dS
		aA = cE
		aB = aT
		aC = c
		aD = aU
		aE = n
		aF = be
		aG = e
		aH = aV
		aI = aW
		aJ = aX
		aK = bg
		aL = k
		aM = aY
		aN = aZ
		aO = a0
		aP = cD
		am = o
		aQ = a1
		aR = a2
		aS = w
		goto b
	}
	or = base.B2i32(uint32(p) < uint32(r))
	if uint32(p) < uint32(r) {
		goto aR
	}
	i7 = r
aS:
	i8 = 1
	i9 = 0
	ja = or
	jb = g
	jc = i9
	jd = dS
	je = cE
	ao = i7
	jf = i9
	jg = e
	a3 = bg
	bS = c << 2
	bT = cD
	bU = c + i8
	bV = c - i8
	goto p
aP:
	base.MemoryFill(m, g, int32(0), i4)
	goto aQ
aR:
	i7 = p
	goto aS
r:
	jl = a4 << 2
	dU = e - a4
	ot = base.B2i32(uint32(dU) < uint32(c))
	if uint32(dU) < uint32(c) {
		goto aT
	}
	jm = c
aU:
	bX = jm
	bY = jl + l
	cI = ot
	bj = jl
	goto s
aT:
	jm = dU
	goto aU
t:
	m.StepsLeft = b - 1
	Fn7699(m, a3, bY, bX, n, c, d)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		C = g
		D = bX
		E = bh
		F = l
		G = bW
		H = d
		I = bY
		J = cI
		K = cF
		L = c
		N = ao
		O = n
		P = a4
		Q = e
		R = bi
		S = bj
		T = dT
		U = a3
		V = cG
		W = cH
		X = bS
		Y = bT
		Z = o
		aa = bU
		ab = bV
		ad = w
		ac = 0
		goto a
	}
	goto u
v:
	cJ = bX + c
	if cJ == 0 {
		bm = bY
		bn = cI
		bo = cF
		bp = cG
		bq = cH
		goto c
	}
	if uint32(ao) < uint32(bi) {
		goto aV
	}
	a5 = bi
aW:
	bk = a5 + c
	dV = 0
	m9 = 0
	jo = e - bW*c
	if uint32(ao) < uint32(jo) {
		goto aX
	}
	dW = jo
aY:
	if dV-dW != bV {
		goto aZ
	}
	dX = dV
	ne = m9
a0:
	jv = dX << 2
	dY = jv + (g + bj)
	tb = int64(*(*uint32)(unsafe.Add(a, uint32(dY))))
	tc = int64(*(*uint32)(unsafe.Add(a, uint32(jv+a3))))
	ii = tb + ne + tc
	oy = base.B2i32(999999999 < uint64(ii))
	if 999999999 < uint64(ii) {
		goto a1
	}
	nf = 0
a2:
	td = ii + nf
	*(*uint32)(unsafe.Add(a, uint32(dY))) = uint32(td)
	dZ = dY
	d0 = dX
	bl = oy
a3:
	d1 = bT - a4
	if uint32(d1) <= uint32(cJ) {
		bm = dZ
		bn = d0
		bo = bl
		bp = bk
		bq = a5
		goto c
	}
	if bl == 0 {
		bm = dZ
		bn = d0
		bo = bl
		bp = bk
		bq = a5
		goto c
	}
	cM = bh + bk<<2
	b0 = a5 + bU
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	te = int64(*(*uint32)(unsafe.Add(a, uint32(cM))))
	dw = te + 1
	if dw != 1000000000 {
		goto a5
	}
	jw = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(cM))) = jw
	oz = base.B2i32(dw != 1000000000)
	if dw != 1000000000 {
		bm = b0
		bn = oz
		bo = bl
		bp = bk
		bq = a5
		goto c
	}
	oA = base.B2i32(uint32(b0) < uint32(d1))
	jx = b0 + 1
	if uint32(b0) < uint32(d1) {
		cM = cM + 4
		b0 = jx
		goto a4
	}
	bm = jx
	bn = oA
	bo = bl
	bp = bk
	bq = a5
c:
	jy = bi - c
	jz = bh + bS
	jA = bW + 1
	cN = c + a4
	jB = base.B2i32(uint32(cN) < uint32(e))
	if uint32(cN) < uint32(e) {
		jh = jB
		bh = jz
		bW = jA
		ji = bm
		jj = bn
		cF = bo
		a4 = cN
		bi = jy
		jk = bj
		dT = cJ
		cG = bp
		cH = bq
		goto q
	}
	d2 = jB
	d3 = jz
	d4 = jA
	d5 = bm
	d6 = bn
	d7 = bo
	d8 = cN
	d9 = jy
	ea = cJ
	eb = bp
	ec = bq
	goto w
aV:
	a5 = ao
	goto aW
aX:
	dW = ao
	goto aY
aZ:
	bZ = bh
	cK = a3
	jp = dV
	na = m9
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = int64(*(*uint32)(unsafe.Add(a, uint32(cK))))
	s6 = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	ig = s5 + (s6 + na)
	ox = base.B2i32(999999999 < uint64(ig))
	if 999999999 < uint64(ig) {
		goto a8
	}
	nb = 0
a9:
	s7 = ig + nb
	*(*uint32)(unsafe.Add(a, uint32(bZ))) = uint32(s7)
	jq = 4
	s8 = int64(*(*uint32)(unsafe.Add(a, uint32(cK+jq))))
	jr = bZ + jq
	s9 = int64(*(*uint32)(unsafe.Add(a, uint32(jr))))
	ih = s8 + (s9 + base.I64_extend_i32_u(ox))
	js = base.B2i32(999999999 < uint64(ih))
	if 999999999 < uint64(ih) {
		goto ba
	}
	nc = 0
bb:
	ta = ih + nc
	*(*uint32)(unsafe.Add(a, uint32(jr))) = uint32(ta)
	nd = base.I64_extend_i32_u(js)
	jt = 8
	ju = cK + jt
	cL = jp + 2
	if bk&-2 != cL {
		bZ = bZ + jt
		cK = ju
		jp = cL
		na = nd
		goto a7
	}
	if (dW+c)&1 == 0 {
		dZ = ju
		d0 = cL
		bl = js
		goto a3
	}
	dX = cL
	ne = nd
	goto a0
a8:
	nb = 3294967296
	goto a9
ba:
	nc = 3294967296
	goto bb
a1:
	nf = 3294967296
	goto a2
a5:
	jw = base.I32_wrap_i64(dw)
	goto a6
y:
	f = jC
	goto z
A:
	m.StepsLeft = b - 1
	Fn7699(m, g, l, f, n, f, d)
	a = m.M
	b = m.StepsLeft
	jD = 1
	oE = m.G1
	if oE == jD {
		C = g
		D = ed
		E = s
		F = l
		G = t
		H = d
		I = ee
		J = b1
		K = b2
		L = c
		N = f
		O = n
		P = cO
		Q = e
		R = b3
		S = ef
		T = eg
		U = cP
		V = eh
		W = ei
		X = b4
		Y = ej
		Z = o
		aa = x
		ab = y
		ad = w
		ac = jD
		goto a
	}
	goto B
C:
	jE = 2
	ek = f << (uint(jE) % 32)
	jF = c & -2
	cQ = ek
	br = l + ek
	ag = c - f
	ah = e - f
	q = jF
	u = jF<<(uint(jE)%32) + g
	v = ek + n
	goto D
E:
	m.StepsLeft = b - 1
	Fn7699(m, u, br, ah, v, ag, d)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		C = g
		D = cQ
		E = s
		F = l
		G = t
		H = d
		I = br
		J = b1
		K = b2
		L = c
		N = f
		O = n
		P = cO
		Q = e
		R = b3
		S = ag
		T = ah
		U = cP
		V = q
		W = u
		X = b4
		Y = v
		Z = o
		aa = x
		ab = y
		ad = w
		ac = 2
		goto a
	}
	goto F
G:
	ai = ah + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32((oJ-A)>>2) < uint32(ai) {
		fw = g
		fx = cQ
		fy = s
		fz = l
		fA = t
		fB = d
		fC = br
		fD = b1
		fE = b2
		fF = c
		fG = f
		fH = n
		fI = ai
		fJ = e
		fK = b3
		fL = ag
		fM = ah
		fN = A
		fO = k
		fP = q
		fQ = u
		fR = b4
		fS = v
		fT = o
		fU = x
		fV = y
		iv = w
		goto T
	}
	jG = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = A + ai<<(uint(jG)%32)
	el = ah << (uint(jG) % 32)
	if el != 0 {
		goto bc
	}
bd:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(el+A))) = em
	ng = 0
	cR = f - 1
	if cR != 0 {
		goto be
	}
	en = em
	nl = ng
bf:
	eo = en << 2
	ep = A + eo
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(ep))))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(eo+l))))
	il = tl + nl + tm
	oL = base.B2i32(999999999 < uint64(il))
	if 999999999 < uint64(il) {
		goto bg
	}
	nm = 0
bh:
	tn = il + nm
	*(*uint32)(unsafe.Add(a, uint32(ep))) = uint32(tn)
	eq = eo
	er = ep
	es = en
	et = oL
bi:
	if uint32(ai) <= uint32(f) {
		cU = eq
		cV = er
		cW = es
		goto d
	}
	if et == 0 {
		cU = eq
		cV = er
		cW = es
		goto d
	}
	b6 = A + f<<2
	b7 = f + 1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = int64(*(*uint32)(unsafe.Add(a, uint32(b6))))
	dx = to + 1
	oM = base.B2i32(dx == 1000000000)
	if dx == 1000000000 {
		goto bk
	}
	jO = base.I32_wrap_i64(dx)
bl:
	*(*int32)(unsafe.Add(a, uint32(b6))) = jO
	if dx != 1000000000 {
		cU = b6
		cV = b7
		cW = oM
		goto d
	}
	jP = b6 + 4
	oN = base.B2i32(uint32(b7) < uint32(ai))
	jQ = b7 + 1
	if uint32(b7) < uint32(ai) {
		b6 = jP
		b7 = jQ
		goto bj
	}
	cU = jP
	cV = jQ
	cW = oN
d:
	ap = ag + 1
	oO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32((oO-ae)>>2) < uint32(ap) {
		fX = g
		fY = cU
		fZ = s
		f0 = ae
		f1 = t
		f2 = d
		f3 = cV
		f4 = cW
		f5 = et
		f6 = c
		f7 = f
		f8 = n
		f9 = ai
		ga = e
		gb = ap
		gc = ag
		gd = ah
		ge = A
		gf = k
		gg = q
		gh = u
		gi = cR
		gj = v
		gk = o
		gl = x
		gm = y
		iw = w
		goto X
	}
	jR = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + ap<<(uint(jR)%32)
	eu = ag << (uint(jR) % 32)
	if eu != 0 {
		goto bm
	}
bn:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(eu+ae))) = ev
	nn = 0
	if cR != 0 {
		goto bo
	}
	ex = ev
	jZ = cR
	ns = nn
bp:
	ey = ex << 2
	ez = ae + ey
	tv = int64(*(*uint32)(unsafe.Add(a, uint32(ez))))
	tw = int64(*(*uint32)(unsafe.Add(a, uint32(ey+n))))
	io = tv + ns + tw
	oQ = base.B2i32(999999999 < uint64(io))
	if 999999999 < uint64(io) {
		goto bq
	}
	nt = 0
br:
	tx = io + nt
	*(*uint32)(unsafe.Add(a, uint32(ez))) = uint32(tx)
	eA = ey
	eB = ez
	eC = ex
	cZ = oQ
	eD = jZ
bs:
	if uint32(ap) <= uint32(f) {
		cb = eA
		cc = eB
		cd = eC
		goto e
	}
	if cZ == 0 {
		cb = eA
		cc = eB
		cd = eC
		goto e
	}
	b9 = ae + f<<2
	ca = f + 1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = int64(*(*uint32)(unsafe.Add(a, uint32(b9))))
	dy = ty + 1
	oR = base.B2i32(dy == 1000000000)
	if dy == 1000000000 {
		goto bu
	}
	j0 = base.I32_wrap_i64(dy)
bv:
	*(*int32)(unsafe.Add(a, uint32(b9))) = j0
	if dy != 1000000000 {
		cb = b9
		cc = ca
		cd = oR
		goto e
	}
	j1 = b9 + 4
	oS = base.B2i32(uint32(ca) < uint32(ap))
	j2 = ca + 1
	if uint32(ca) < uint32(ap) {
		b9 = j1
		ca = j2
		goto bt
	}
	cb = j1
	cc = j2
	cd = oS
e:
	eE = ag + ah
	j3 = 2
	c0 = eE + j3
	oT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32((oT-c1)>>(uint(j3)%32)) < uint32(c0) {
		gp = g
		gq = cb
		gr = s
		gs = ae
		gt = t
		gu = d
		gv = cc
		gw = cd
		gx = cZ
		gy = c
		gz = f
		gA = c1
		gB = ai
		gC = e
		gD = ap
		gE = eE
		gF = c0
		gG = A
		gH = k
		gI = q
		gJ = u
		gK = eD
		gL = v
		gM = o
		gN = x
		gO = y
		ix = w
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + c0<<2
	eF = cb
	aq = ae
	eG = cc
	eH = cd
	eI = cZ
	B = c1
	a6 = ai
	ar = ap
	af = eE
	aj = c0
	as = A
	a7 = eD
	goto H
bc:
	base.MemoryCopy(m, A, br, el)
	goto bd
be:
	b5 = A
	cS = l
	jH = em
	nh = ng
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tf = int64(*(*uint32)(unsafe.Add(a, uint32(cS))))
	tg = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	ij = tf + (tg + nh)
	oK = base.B2i32(999999999 < uint64(ij))
	if 999999999 < uint64(ij) {
		goto bx
	}
	ni = 0
by:
	th = ij + ni
	*(*uint32)(unsafe.Add(a, uint32(b5))) = uint32(th)
	jI = 4
	ti = int64(*(*uint32)(unsafe.Add(a, uint32(cS+jI))))
	jJ = b5 + jI
	tj = int64(*(*uint32)(unsafe.Add(a, uint32(jJ))))
	ik = ti + (tj + base.I64_extend_i32_u(oK))
	jK = base.B2i32(999999999 < uint64(ik))
	if 999999999 < uint64(ik) {
		goto bz
	}
	nj = 0
bA:
	tk = ik + nj
	*(*uint32)(unsafe.Add(a, uint32(jJ))) = uint32(tk)
	nk = base.I64_extend_i32_u(jK)
	jL = 8
	jM = cS + jL
	jN = b5 + jL
	cT = jH + 2
	if f&2147483646 != cT {
		b5 = jN
		cS = jM
		jH = cT
		nh = nk
		goto bw
	}
	if f&1 == 0 {
		eq = jN
		er = jM
		es = cT
		et = jK
		goto bi
	}
	en = cT
	nl = nk
	goto bf
bx:
	ni = 3294967296
	goto by
bz:
	nj = 3294967296
	goto bA
bg:
	nm = 3294967296
	goto bh
bk:
	jO = 0
	goto bl
bm:
	base.MemoryCopy(m, ae, v, eu)
	goto bn
bo:
	ew = f & 1
	b8 = ae
	cX = n
	jS = ev
	no = nn
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	im = tp + (tq + no)
	oP = base.B2i32(999999999 < uint64(im))
	if 999999999 < uint64(im) {
		goto bC
	}
	np = 0
bD:
	tr = im + np
	*(*uint32)(unsafe.Add(a, uint32(b8))) = uint32(tr)
	jT = 4
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(cX+jT))))
	jU = b8 + jT
	tt = int64(*(*uint32)(unsafe.Add(a, uint32(jU))))
	in = ts + (tt + base.I64_extend_i32_u(oP))
	jV = base.B2i32(999999999 < uint64(in))
	if 999999999 < uint64(in) {
		goto bE
	}
	nq = 0
bF:
	tu = in + nq
	*(*uint32)(unsafe.Add(a, uint32(jU))) = uint32(tu)
	nr = base.I64_extend_i32_u(jV)
	jW = 8
	jX = cX + jW
	jY = b8 + jW
	cY = jS + 2
	if f&2147483646 != cY {
		b8 = jY
		cX = jX
		jS = cY
		no = nr
		goto bB
	}
	if ew == 0 {
		eA = jY
		eB = jX
		eC = cY
		cZ = jV
		eD = ew
		goto bs
	}
	ex = cY
	jZ = ew
	ns = nr
	goto bp
bC:
	np = 3294967296
	goto bD
bE:
	nq = 3294967296
	goto bF
bq:
	nt = 3294967296
	goto br
bu:
	j0 = 0
	goto bv
I:
	m.StepsLeft = b - 1
	Fn7699(m, B, as, a6, aq, ar, d)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		C = g
		D = eF
		E = s
		F = aq
		G = t
		H = d
		I = eG
		J = eH
		K = eI
		L = c
		N = f
		O = B
		P = a6
		Q = e
		R = ar
		S = af
		T = aj
		U = as
		V = q
		W = u
		X = a7
		Y = v
		Z = o
		aa = x
		ab = y
		ad = w
		ac = 3
		goto a
	}
	goto J
K:
	ce = B
	c2 = g
	j4 = q
	nu = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(ce))))
	tz = int64(*(*uint32)(unsafe.Add(a, uint32(c2))))
	ip = tz + nu
	oX = base.B2i32(uint64(dz) < uint64(ip))
	if uint64(dz) < uint64(ip) {
		goto bH
	}
	nv = dz
bI:
	tA = nv - ip
	*(*uint32)(unsafe.Add(a, uint32(ce))) = uint32(tA)
	j5 = 4
	j6 = ce + j5
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(j6))))
	tB = int64(*(*uint32)(unsafe.Add(a, uint32(c2+j5))))
	dA = tB + base.I64_extend_i32_u(oX)
	c3 = base.B2i32(uint64(cw) < uint64(dA))
	if uint64(cw) < uint64(dA) {
		goto bJ
	}
	nw = cw
bK:
	tC = nw - dA
	*(*uint32)(unsafe.Add(a, uint32(j6))) = uint32(tC)
	iq = base.I64_extend_i32_u(c3)
	j7 = 8
	j8 = ce + j7
	eJ = c2 + j7
	eK = j4 - 2
	if eK != 0 {
		ce = j8
		c2 = eJ
		j4 = eK
		nu = iq
		goto bG
	}
	if uint64(cw) < uint64(dA) {
		goto bL
	}
	eL = j8
	eM = eJ
	ke = eK
bM:
	if af == 0 {
		at = g
		lo = eL
		dp = s
		dq = aq
		dr = t
		by = d
		lp = eM
		lq = ke
		lr = c3
		hQ = c
		z = f
		ak = B
		hR = a6
		cp = e
		ls = ar
		bz = af
		bA = aj
		bB = as
		bC = k
		bD = q
		bE = u
		bF = a7
		bG = v
		bH = o
		bI = x
		bJ = y
		bN = iq
		goto aq
	}
	if s+t == c|1 {
		goto bN
	}
	ch = B
	c5 = u
	kf = 0
	nx = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(ch))))
	tD = int64(*(*uint32)(unsafe.Add(a, uint32(c5))))
	ir = tD + nx
	oY = base.B2i32(uint64(dB) < uint64(ir))
	if uint64(dB) < uint64(ir) {
		goto bP
	}
	ny = dB
bQ:
	tE = ny - ir
	*(*uint32)(unsafe.Add(a, uint32(ch))) = uint32(tE)
	kg = 4
	kh = ch + kg
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(kh))))
	tF = int64(*(*uint32)(unsafe.Add(a, uint32(c5+kg))))
	is = tF + base.I64_extend_i32_u(oY)
	ki = base.B2i32(uint64(dC) < uint64(is))
	if uint64(dC) < uint64(is) {
		goto bR
	}
	nz = dC
bS:
	tG = nz - is
	*(*uint32)(unsafe.Add(a, uint32(kh))) = uint32(tG)
	nA = base.I64_extend_i32_u(ki)
	kj = 8
	kk = ch + kj
	kl = c5 + kj
	eN = kf + 2
	if af&-2 != eN {
		ch = kk
		c5 = kl
		kf = eN
		nx = nA
		goto bO
	}
	hh = g
	hi = kk
	hj = s
	hk = aq
	hl = t
	hm = d
	hn = kl
	ho = eN
	hp = ki
	hq = c
	hr = f
	hs = B
	c6 = af & 1
	ht = e
	hu = ar
	hv = af
	hw = aj
	hx = as
	hy = k
	hz = q
	hA = u
	hB = a7
	hC = v
	hD = o
	hE = x
	hF = y
	iz = nA
	goto aj
bH:
	nv = dz + 1000000000
	goto bI
bJ:
	nw = cw + 1000000000
	goto bK
bL:
	if uint32(aj) < uint32(q) {
		goto bT
	}
	j9 = aj
bU:
	cf = B + f<<3
	ka = eJ
	kb = q + (j9 ^ -1)
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = kb + 1
	if c4 == 0 {
		gQ = g
		gR = cf
		gS = s
		gT = aq
		gU = t
		gV = d
		gW = ka
		gX = c4
		gY = c3
		gZ = c
		g0 = f
		g1 = B
		g2 = a6
		g3 = e
		g4 = ar
		g5 = af
		g6 = aj
		g7 = as
		g8 = k
		g9 = q
		ha = u
		hb = a7
		hc = v
		hd = o
		he = x
		hf = y
		iy = iq
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg != 0 {
		goto bW
	}
	kc = 999999999
bX:
	*(*int32)(unsafe.Add(a, uint32(cf))) = kc
	kd = cf + 4
	if cg == 0 {
		cf = kd
		ka = cg
		kb = c4
		goto bV
	}
	eL = kd
	eM = cg
	ke = c4
	goto bM
bT:
	j9 = q
	goto bU
bW:
	kc = cg - 1
	goto bX
bN:
	kQ = g
	kR = eL
	kS = s
	kT = aq
	kU = t
	kV = d
	kW = eM
	hG = 0
	kX = c3
	kY = c
	kZ = f
	hH = B
	k0 = a6
	k1 = e
	k2 = ar
	k3 = af
	k4 = aj
	k5 = as
	k6 = k
	k7 = q
	hI = u
	k8 = a7
	k9 = v
	la = o
	lb = x
	lc = y
	iA = 0
	goto al
bP:
	ny = dB + 1000000000
	goto bQ
bR:
	nz = dC + 1000000000
	goto bS
M:
	km = 0
	o0 = m.G1
	if o0 == 2 {
		goto bY
	}
	kn = km
bZ:
	o7 = m.G1
	if o7 == 2 {
		goto b0
	}
	ko = km
b1:
	pe = m.G1
	if pe == 0 {
		goto b2
	}
	e9 = kn
b3:
	pg = m.G1
	kp = 0
	if base.B2i32(pg == kp)|base.B2i32(ko == kp) != 0 {
		goto b4
	}
b5:
	pj = m.G1
	if pj == 0 {
		goto b6
	}
b7:
	pu = m.G1
	if pu == 1 {
		C = g
		D = eO
		E = eP
		F = eQ
		G = eR
		H = d
		I = eS
		J = eT
		K = eU
		L = c
		N = eV
		O = eW
		P = eX
		Q = e
		R = eY
		S = eZ
		T = e0
		U = e1
		V = e2
		W = e3
		X = e4
		Y = e5
		Z = e6
		aa = e7
		ab = e8
		ad = it
		ac = 4
		goto a
	}
	goto N
bY:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	kn = o6
	goto bZ
b8:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = 0
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	kq = 4
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + kq
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = e9
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + kq
	goto b7
b0:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 4
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	ko = pd
	goto b1
b2:
	pf = m.G0
	bs = pf - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 180
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16838355
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16886389
	*(*int32)(unsafe.Add(a, uint32(bs))) = 16921893
	e9 = bs
	goto b3
b4:
	m.StepsLeft = b - 1
	ph = Fn8169(m, 18622928, 16974679, e9)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		goto b8
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	kr = 0
	px = m.G1
	if px == 2 {
		goto b9
	}
	ks = kr
ca:
	pE = m.G1
	if pE == 2 {
		goto cb
	}
	kt = kr
cc:
	pL = m.G1
	if pL == 0 {
		goto cd
	}
	fv = ks
ce:
	pN = m.G1
	ku = 0
	if base.B2i32(pN == ku)|base.B2i32(kt == ku) != 0 {
		goto cf
	}
cg:
	pQ = m.G1
	if pQ == 0 {
		goto ch
	}
ci:
	p1 = m.G1
	if p1 == 1 {
		C = g
		D = fa
		E = fb
		F = fc
		G = fd
		H = d
		I = fe
		J = ff
		K = fg
		L = c
		N = fh
		O = fi
		P = fj
		Q = e
		R = fk
		S = fl
		T = fm
		U = fn
		V = fo
		W = fp
		X = fq
		Y = fr
		Z = fs
		aa = ft
		ab = fu
		ad = iu
		ac = 5
		goto a
	}
	goto R
b9:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 4
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	ks = pD
	goto ca
cj:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = 0
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	kv = 4
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + kv
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = fv
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + kv
	goto ci
cb:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	kt = pK
	goto cc
cd:
	pM = m.G0
	bt = pM - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(bt))) = 16787091
	fv = bt
	goto ce
cf:
	m.StepsLeft = b - 1
	pO = Fn8169(m, 18622928, 16974679, fv)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto cj
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	kw = 0
	p4 = m.G1
	if p4 == 2 {
		goto ck
	}
	kx = kw
cl:
	qb = m.G1
	if qb == 2 {
		goto cm
	}
	ky = kw
cn:
	qi = m.G1
	if qi == 0 {
		goto co
	}
	fW = kx
cp:
	qk = m.G1
	kz = 0
	if base.B2i32(qk == kz)|base.B2i32(ky == kz) != 0 {
		goto cq
	}
cr:
	qn = m.G1
	if qn == 0 {
		goto cs
	}
ct:
	qy = m.G1
	if qy == 1 {
		C = fw
		D = fx
		E = fy
		F = fz
		G = fA
		H = fB
		I = fC
		J = fD
		K = fE
		L = fF
		N = fG
		O = fH
		P = fI
		Q = fJ
		R = fK
		S = fL
		T = fM
		U = fN
		V = fP
		W = fQ
		X = fR
		Y = fS
		Z = fT
		aa = fU
		ab = fV
		ad = iv
		ac = 6
		goto a
	}
	goto V
ck:
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 - 4
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	kx = qa
	goto cl
cu:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = 0
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	kA = 4
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + kA
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = fW
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + kA
	goto ct
cm:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	ky = qh
	goto cn
co:
	qj = m.G0
	bu = qj - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(bu))) = 16787091
	fW = bu
	goto cp
cq:
	m.StepsLeft = b - 1
	ql = Fn8169(m, 18622928, 16974679, fW)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		goto cu
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	kB = 0
	qB = m.G1
	if qB == 2 {
		goto cv
	}
	kC = kB
cw:
	qI = m.G1
	if qI == 2 {
		goto cx
	}
	kD = kB
cy:
	qP = m.G1
	if qP == 0 {
		goto cz
	}
	gn = kC
cA:
	qR = m.G1
	kE = 0
	if base.B2i32(qR == kE)|base.B2i32(kD == kE) != 0 {
		goto cB
	}
cC:
	qU = m.G1
	if qU == 0 {
		goto cD
	}
cE:
	q5 = m.G1
	if q5 == 1 {
		C = fX
		D = fY
		E = fZ
		F = f0
		G = f1
		H = f2
		I = f3
		J = f4
		K = f5
		L = f6
		N = f7
		O = f8
		P = f9
		Q = ga
		R = gb
		S = gc
		T = gd
		U = ge
		V = gg
		W = gh
		X = gi
		Y = gj
		Z = gk
		aa = gl
		ab = gm
		ad = iw
		ac = 7
		goto a
	}
	goto Z
cv:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	kC = qH
	goto cw
cF:
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = 0
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	kF = 4
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + kF
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = gn
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + kF
	goto cE
cx:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 4
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	kD = qO
	goto cy
cz:
	qQ = m.G0
	bv = qQ - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(bv))) = 16787091
	gn = bv
	goto cA
cB:
	m.StepsLeft = b - 1
	qS = Fn8169(m, 18622928, 16974679, gn)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	kG = 0
	q8 = m.G1
	if q8 == 2 {
		goto cG
	}
	kH = kG
cH:
	rf = m.G1
	if rf == 2 {
		goto cI
	}
	kI = kG
cJ:
	rm = m.G1
	if rm == 0 {
		goto cK
	}
	gP = kH
cL:
	ro = m.G1
	kJ = 0
	if base.B2i32(ro == kJ)|base.B2i32(kI == kJ) != 0 {
		goto cM
	}
cN:
	rr = m.G1
	if rr == 0 {
		goto cO
	}
cP:
	rC = m.G1
	if rC == 1 {
		C = gp
		D = gq
		E = gr
		F = gs
		G = gt
		H = gu
		I = gv
		J = gw
		K = gx
		L = gy
		N = gz
		O = gA
		P = gB
		Q = gC
		R = gD
		S = gE
		T = gF
		U = gG
		V = gI
		W = gJ
		X = gK
		Y = gL
		Z = gM
		aa = gN
		ab = gO
		ad = ix
		ac = 8
		goto a
	}
	goto ad
cG:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	kH = re
	goto cH
cQ:
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = 0
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	kK = 4
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + kK
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = gP
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + kK
	goto cP
cI:
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri - 4
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	kI = rl
	goto cJ
cK:
	rn = m.G0
	bw = rn - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(bw))) = 16787091
	gP = bw
	goto cL
cM:
	m.StepsLeft = b - 1
	rp = Fn8169(m, 18622928, 16974679, gP)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		goto cQ
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	kL = 0
	rF = m.G1
	if rF == 2 {
		goto cR
	}
	kM = kL
cS:
	rM = m.G1
	if rM == 2 {
		goto cT
	}
	kN = kL
cU:
	rT = m.G1
	if rT == 0 {
		goto cV
	}
	hg = kM
cW:
	rV = m.G1
	kO = 0
	if base.B2i32(rV == kO)|base.B2i32(kN == kO) != 0 {
		goto cX
	}
cY:
	rY = m.G1
	if rY == 0 {
		goto cZ
	}
c0:
	r9 = m.G1
	if r9 == 1 {
		C = gQ
		D = gR
		E = gS
		F = gT
		G = gU
		H = gV
		I = gW
		J = gX
		K = gY
		L = gZ
		N = g0
		O = g1
		P = g2
		Q = g3
		R = g4
		S = g5
		T = g6
		U = g7
		V = g9
		W = ha
		X = hb
		Y = hc
		Z = hd
		aa = he
		ab = hf
		ad = iy
		ac = 9
		goto a
	}
	goto ah
cR:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	kM = rL
	goto cS
c1:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = 0
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	kP = 4
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + kP
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = hg
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + kP
	goto c0
cT:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	kN = rS
	goto cU
cV:
	rU = m.G0
	bx = rU - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 59
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 16795426
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 16886389
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16841639
	hg = bx
	goto cW
cX:
	m.StepsLeft = b - 1
	rW = Fn8169(m, 18622928, 16974679, hg)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		goto c1
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	hJ = hG << 2
	hK = hH + hJ
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(hK))))
	tH = int64(*(*uint32)(unsafe.Add(a, uint32(hJ+hI))))
	dE = tH + iA
	sd = base.B2i32(uint64(dD) < uint64(dE))
	if uint64(dD) < uint64(dE) {
		goto c2
	}
	nB = dD
c3:
	tI = nB - dE
	*(*uint32)(unsafe.Add(a, uint32(hK))) = uint32(tI)
	ld = hJ
	le = hK
	lf = sd
	nC = dE
	goto an
c2:
	nB = dD + 1000000000
	goto c3
ao:
	if ci != 0 {
		goto c4
	}
	hN = hL
	hO = dc
	hP = hM
c5:
	if a9 == 0 {
		au = c7
		av = hN
		aw = c8
		ax = c9
		ay = da
		al = db
		az = hO
		aA = hP
		aB = ci
		aC = cj
		aD = dd
		aE = ck
		aF = de
		aG = cl
		aH = df
		aI = a8
		aJ = a9
		aK = dg
		aL = dh
		aM = cm
		aN = di
		aO = dj
		aP = dk
		am = dl
		aQ = dm
		aR = dn
		aS = dF
		goto b
	}
	ll = hN
	lm = hO
	ln = hP
	goto ap
c4:
	if uint32(a9) < uint32(a8) {
		goto c6
	}
	lg = a9
c7:
	cn = ck + a8<<2
	lh = dc
	li = cj + cl + (lg ^ -1) - cm
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = li + 1
	if do == 0 {
		mw = c7
		mx = cn
		my = c8
		mz = c9
		mA = da
		mB = db
		mC = lh
		mD = do
		mE = ci
		mF = cj
		mG = dd
		mH = ck
		mI = de
		mJ = cl
		mK = df
		mL = a8
		mM = a9
		mN = dg
		mO = dh
		mP = cm
		mQ = di
		mR = dj
		mS = dk
		mT = dl
		mU = dm
		mV = dn
		nL = dF
		goto ax
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co != 0 {
		goto c9
	}
	lj = 999999999
da:
	*(*int32)(unsafe.Add(a, uint32(cn))) = lj
	lk = cn + 4
	if co == 0 {
		cn = lk
		lh = co
		li = do
		goto c8
	}
	hN = lk
	hO = co
	hP = do
	goto c5
c6:
	lg = a8
	goto c7
c9:
	lj = co - 1
	goto da
ar:
	hS = hQ + cp
	lt = 2
	lu = hS << (uint(lt) % 32)
	lv = 0 - z<<1
	ba = dp + dr
	cq = lu - z<<(uint(lt)%32) + at + 8
	hT = ak + (lu - z<<3) + 4
	hU = -3 - hS
	hV = -2 - hS
	hW = ba ^ -1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = *(*int32)(unsafe.Add(a, uint32(hT)))
	if sg != 0 {
		goto dc
	}
	lw = 4
	lx = hT - lw
	hX = 1
	ly = hW + hX
	lz = cq - lw
	hY = hV + hX
	if lv != hY {
		cq = lz
		hT = lx
		hU = hU + hX
		hV = hY
		hW = ly
		goto db
	}
	au = at
	av = lz
	aw = dp
	ax = dq
	ay = dr
	al = by
	az = lx
	aA = hY
	aB = ly
	aC = lv
	aD = z
	aE = ak
	aF = hR
	aG = cp
	aH = ba
	aI = bz
	aJ = bA
	aK = bB
	aL = bC
	aM = bD
	aN = bE
	aO = bF
	aP = bG
	am = bH
	aQ = bI
	aR = bJ
	aS = bN
	goto b
dc:
	bK = z<<2 + at
	hZ = 0
	bb = hZ - z<<1
	bc = bb - hV
	nD = 0
	if bb != hW {
		goto dd
	}
	lH = dq
	lI = hZ
	lJ = cp
	nI = nD
de:
	h3 = lI << 2
	h4 = h3 + bK
	tP = int64(*(*uint32)(unsafe.Add(a, uint32(h4))))
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(h3+ak))))
	iD = tP + nI + tQ
	si = base.B2i32(999999999 < uint64(iD))
	if 999999999 < uint64(iD) {
		goto df
	}
	nJ = 0
dg:
	tR = iD + nJ
	*(*uint32)(unsafe.Add(a, uint32(h4))) = uint32(tR)
	cs = lH
	h5 = h3
	dt = h4
	bL = si
	ct = lJ
dh:
	bd = ba - z
	if uint32(bd) <= uint32(bc) {
		au = at
		av = cq
		aw = bK
		ax = cs
		ay = bb
		al = by
		az = h5
		aA = dt
		aB = bL
		aC = bd
		aD = z
		aE = ak
		aF = bc
		aG = ct
		aH = ba
		aI = bz
		aJ = bA
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		am = bH
		aQ = bI
		aR = bJ
		aS = bN
		goto b
	}
	if bL == 0 {
		au = at
		av = cq
		aw = bK
		ax = cs
		ay = bb
		al = by
		az = h5
		aA = dt
		aB = bL
		aC = bd
		aD = z
		aE = ak
		aF = bc
		aG = ct
		aH = ba
		aI = bz
		aJ = bA
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		am = bH
		aQ = bI
		aR = bJ
		aS = bN
		goto b
	}
	cu = cq
	cv = bb - hU
	lK = dt
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = int64(*(*uint32)(unsafe.Add(a, uint32(cu))))
	iE = tS + 1
	if iE != 1000000000 {
		goto dj
	}
	lL = 0
dk:
	*(*int32)(unsafe.Add(a, uint32(cu))) = lL
	if iE != 1000000000 {
		au = at
		av = cu
		aw = bK
		ax = cs
		ay = bb
		al = by
		az = cv
		aA = lK
		aB = bL
		aC = bd
		aD = z
		aE = ak
		aF = bc
		aG = ct
		aH = ba
		aI = bz
		aJ = bA
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		am = bH
		aQ = bI
		aR = bJ
		aS = bN
		goto b
	}
	lM = cu + 4
	lN = base.B2i32(uint32(cv) < uint32(bd))
	lO = cv + 1
	if uint32(cv) < uint32(bd) {
		cu = lM
		cv = lO
		lK = lN
		goto di
	}
	lP = lM
	lQ = bK
	lR = cs
	lS = bb
	lT = lO
	lU = lN
	lV = bL
	lW = bd
	lX = bc
	lY = ct
	lZ = ba
	goto as
dd:
	h0 = bc & 1
	h1 = bc & -2
	cr = bK
	ds = ak
	lA = hZ
	nE = nD
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tJ = int64(*(*uint32)(unsafe.Add(a, uint32(ds))))
	tK = int64(*(*uint32)(unsafe.Add(a, uint32(cr))))
	iB = tJ + (tK + nE)
	sh = base.B2i32(999999999 < uint64(iB))
	if 999999999 < uint64(iB) {
		goto dm
	}
	nF = 0
dn:
	tL = iB + nF
	*(*uint32)(unsafe.Add(a, uint32(cr))) = uint32(tL)
	lB = 4
	tM = int64(*(*uint32)(unsafe.Add(a, uint32(ds+lB))))
	lC = cr + lB
	tN = int64(*(*uint32)(unsafe.Add(a, uint32(lC))))
	iC = tM + (tN + base.I64_extend_i32_u(sh))
	lD = base.B2i32(999999999 < uint64(iC))
	if 999999999 < uint64(iC) {
		goto do
	}
	nG = 0
dp:
	tO = iC + nG
	*(*uint32)(unsafe.Add(a, uint32(lC))) = uint32(tO)
	nH = base.I64_extend_i32_u(lD)
	lE = 8
	lF = ds + lE
	lG = cr + lE
	h2 = lA + 2
	if h1 != h2 {
		cr = lG
		ds = lF
		lA = h2
		nE = nH
		goto dl
	}
	if h0 == 0 {
		cs = h0
		h5 = lG
		dt = lF
		bL = lD
		ct = h1
		goto dh
	}
	lH = h0
	lI = h2
	lJ = h1
	nI = nH
	goto de
dm:
	nF = 3294967296
	goto dn
do:
	nG = 3294967296
	goto dp
df:
	nJ = 3294967296
	goto dg
dj:
	lL = base.I32_wrap_i64(iE)
	goto dk
at:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	goto au
aw:
	m.StepsLeft = b
	return
ay:
	mW = 0
	sm = m.G1
	if sm == 2 {
		goto dq
	}
	mX = mW
dr:
	st = m.G1
	if st == 2 {
		goto ds
	}
	mY = mW
dt:
	sA = m.G1
	if sA == 0 {
		goto du
	}
	h6 = mX
dv:
	sC = m.G1
	mZ = 0
	if base.B2i32(sC == mZ)|base.B2i32(mY == mZ) != 0 {
		goto dw
	}
dx:
	sF = m.G1
	if sF == 0 {
		goto dy
	}
dz:
	sQ = m.G1
	if sQ == 1 {
		C = mw
		D = mx
		E = my
		F = mz
		G = mA
		H = mB
		I = mC
		J = mD
		K = mE
		L = mF
		N = mG
		O = mH
		P = mI
		Q = mJ
		R = mK
		S = mL
		T = mM
		U = mN
		V = mP
		W = mQ
		X = mR
		Y = mS
		Z = mT
		aa = mU
		ab = mV
		ad = nL
		ac = 10
		goto a
	}
	goto az
dq:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 4
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	mX = ss
	goto dr
dA:
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = 0
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	m0 = 4
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + m0
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = h6
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + m0
	goto dz
ds:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 4
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	mY = sz
	goto dt
du:
	sB = m.G0
	bM = sB - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 59
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = 16795426
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 16886389
	*(*int32)(unsafe.Add(a, uint32(bM))) = 16841639
	h6 = bM
	goto dv
dw:
	m.StepsLeft = b - 1
	sD = Fn8169(m, 18622928, 16974679, h6)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		goto dA
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fH, jV, jW, ad, ae, jX, fI, fJ, aH, fK, fL, fM, a4, bB, fN, fO int64
	var c3, c4, fP, fQ, fR, jY, fS, fT, fU, aI, w, bC, bD, a5, c5, fV int64
	var jZ, bE, fW, j0, bF, fX, j1, fY, j2, fZ, f0, c6, f1, f2, j3, f3 int64
	var f4, f5, a6, c7, f6, f7, c8, f8, aJ, aK, f9, ga, gb, j4, gc, gd int64
	var ge, bG, D, gf, j5, bH, gg, j6, bI, gh, j7, gi, j8, gj, gk, c9 int64
	var gl, gm, j9, gn, gp, gq, bJ, da, db, gr, bK, bL, gs, gt, bM, a7 int64
	var gu, gv, dc, gw, dd, de, af, bN, gx, a8, gy, gz, gA, ka, bO, gB int64
	var kb, bP, gC, kc, gD, kd, gE, df, gF, gG, ke, gH, gI, a9, bQ, dg int64
	var dh, di, gJ, gK, dj, E, dk, gL, bR, gM, gN, dl, dm, dn, ag, gO int64
	var kf, gP, kg, bS, gQ, kh, gR, ki, gS, do, gT, gU, kj, gV, gW, ba int64
	var bT, bU, dp, dq, dr, ds, dt, du, gX, gY, F, G int64
	var h, kk, kl, km, kn, ko, f, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, o, j, q, bV, ah, bW, gZ, g0, dv, dw, r int32
	var g1, bX, bY, kD, kE, kF, kG, kH, kI, kJ, s, kK, kL, g2, kM, g3 int32
	var dx, g4, bZ, bb, g5, dy, g6, kN, g7, dz, b0, dA, ai, bc, k, kO int32
	var aj, dB, bd, g8, ak, dC, b1, kP, g9, ha, b2, aL, hb, hc, kQ, b3 int32
	var kR, kS, kT, dD, hd, dE, he, kU, hf, hg, dF, hh, hi, kV, hj, hk int32
	var hl, hm, dG, dH, dI, dJ, dK, b4, al, aM, aN, aO, c, kW, hn, kX int32
	var kY, d, b5, kZ, ho, k0, e, hp, k1, dL, hq, dM, hr, be, am, an int32
	var t, b6, bf, hs, ht, hu, b7, hv, hw, aP, b8, hx, k2, dN, dO, k3 int32
	var dP, k4, dQ, hy, k5, b9, ca, hz, hA, k6, dR, hB, hC, k7, bg, dS int32
	var k8, dT, dU, hD, k9, la, bh, dV, hE, hF, dW, hG, lb, bi, ao, hH int32
	var cb, bj, hI, cc, hJ, ap, lc, aQ, dX, ld, cd, ce, cf, dY, le, dZ int32
	var d0, d1, d2, d3, d4, lf, hK, lg, lh, li, lj, lk, ll, lm, hL, ln int32
	var lo, lp, lq, lr, ls, lt, hM, lu, lv, aR, d5, lw, hN, lx, ly, lz int32
	var lA, lB, lC, lD, lE, hO, lF, lG, lH, lI, lJ, hP, lK, lL, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, lM, hQ, lN, lO, lP, lQ, lR, lS, lT int32
	var hR, lU, lV, lW, lX, lY, lZ, l5, hS, l6, l7, aS, ef, l8, hT, l9 int32
	var ma, mb, mc, md, me, mf, mg, hU, mh, mi, mj, mk, ml, mm, mn, eg int32
	var H, eh, cg, aT, ch, ci, cj, ck, cl, mo, ei, hV, aq, hW, hX, hY int32
	var hZ, h0, cm, h1, h2, h3, cn, h4, ej, ek, el, h5, h6, h7, h8, h9 int32
	var co, ia, ib, em, ic, id, ie, ig, ih, mp, ii, ij, ik, il, im, I int32
	var p, ar, cp, aU, aV, aW, i, as, u, bk, l, x, at, au, mq, cq int32
	var av, in, cr, cs, io, ct, ip, bl, mr, bm, aw, en, iq, eo, ax, ir int32
	var is, it, iu, iv, ep, iw, ix, cu, iy, eq, er, es, iz, cv, iA, iB int32
	var cw, cx, cy, iC, iD, iE, et, iF, iG, J, cz, bn, bo, bp, ms, iH int32
	var eu, iI, iJ, ev, ew, iK, ex, cA, ey, ez, eA, eB, eC, mt, mu, y int32
	var cB, ay, cC, cD, cE, bq, br, aX, aY, cF, z, az, aA, K, mv, iL int32
	var iM, iN, iO, bs, aB, cG, A, aC, bt, mw, mx, eD, aD, cH, B, my int32
	var mz, iP, iQ, eE, eF, eG, eH, eI, eJ, eK, eL, mA, iR, mB, mC, iS int32
	var iT, cI, eM, iU, C, mD, eN, mE, eO, iV, eP, L, iW, eQ, aE, iX int32
	var iY, iZ, i0, cJ, cK, i1, eR, cL, i2, eS, eT, eU, eV, i3, cM, cN int32
	var cO, cP, cQ, i4, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, mF, i5, mG, mH, mI, mJ, mK, mL, mM, i6, mN, mO, mP int32
	var mQ, mR, mS, mT, i7, mU, mV, aZ, fb, mW, i8, mX, mY, mZ, m0, m1 int32
	var m2, m3, m4, i9, m5, m6, m7, m8, m9, na, nb, ja, jb, jc, jd, je int32
	var jf, fc, jg, jh, ji, jj, fd, jk, jl, jm, nc, cR, bu, cS, jn, a0 int32
	var bv, cT, v, n, bw, a1, N, cU, fe, ff, nd, fg, ne, jo, jp, fh int32
	var jq, jr, js, fi, fj, aF, jt, ju, jv, jw, cV, cW, jx, fk, cX, jy int32
	var fl, jz, jA, jB, jC, fm, fn, bx, fo, aG, by, a2, nf, jD, cY, bz int32
	var jE, cZ, fp, fq, ng, bA, jF, nh, c0, jG, c1, jH, fr, fs, ft, fu int32
	var fv, fw, fx, fy, c2, fz, fA, fB, fC, fD, fE, fF, ni, nj, nk, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, nl, jQ, nm, nn, no, np, nq, nr, ns int32
	var jR, nt, nu, nv, nw, nx, ny, nz, jS, nA, nB, a3, fG, nC, jT, nD int32
	var nE, nF, nG, nH, nI, nJ, nK, jU, nL, nM, nN, nO, nP, nQ, nR, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, nS, nT int32
	var nU, nV, nW, nX, g, nY, nZ, n0 int32
	_, _, _, _ = lx, l9, mX, nD
	fH = 0
	h = 0
	kk = m.G1
	if kk == 2 {
		goto u
	}
	o = l0
	j = l1
	q = l2
	bV = l3
	ah = l4
	ad = fH
	ae = fH
	bW = h
	gZ = h
	g0 = h
	dv = h
	dw = h
	r = h
	g1 = h
	bX = h
	bY = h
v:
	kD = m.G1
	if kD == 2 {
		goto w
	}
	s = h
x:
	kK = m.G1
	if kK == 0 {
		goto y
	}
	b0 = bV
	dA = gZ
	ai = g0
	bc = h
	k = g1
z:
	kO = m.G1
	if kO == 0 {
		goto A
	}
	b4 = b0
	al = ah
	aM = bW
	aN = dA
	aO = dv
	c = dw
B:
	kW = m.G1
	hn = 0
	if base.B2i32(kW == hn)|base.B2i32(s == hn) != 0 {
		goto C
	}
D:
	kY = m.G1
	if kY == 0 {
		goto E
	}
	dZ = b4
	d0 = al
	d1 = aM
	d2 = aN
	d3 = aO
	d4 = c
F:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
H:
	lL = m.G1
	if lL == 0 {
		goto I
	}
	d6 = dZ
	d7 = d0
	d8 = d1
	d9 = d2
	ea = ai
	eb = d3
	ec = d4
	ed = bX
	ee = bY
J:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(s == 2) != 0 {
		goto K
	}
L:
	mn = m.G1
	if mn == 0 {
		goto M
	}
	eg = d6
	H = d7
	a5 = ad
	c5 = ae
	eh = d8
	cg = d9
	aT = ea
	ch = eb
	ci = ec
	cj = r
	ck = ed
	cl = ee
f:
	mo = m.G1
	if mo == 0 {
		goto N
	}
	h6 = eg
	f6 = a5
	f7 = c5
	h7 = eh
	h8 = cj
O:
	h9 = h6
	co = H
	c8 = f6
	f8 = f7
	ia = h7
	ib = cg
	em = aT
	ic = ch
	id = ci
	ie = h8
	ig = ck
	ih = cl
P:
	mp = m.G1
	if mp == 0 {
		goto Q
	}
	ik = h9
	il = co
	im = ib
R:
	I = o
	p = j
	ar = q
	cp = ik
	aU = il
	aJ = c8
	aK = f8
	aV = ia
	aW = im
	i = em
	as = ic
	u = id
	bk = ie
	l = k
	x = ig
	at = s
	au = ih
b:
	mq = m.G1
	if mq == 0 {
		goto S
	}
	cA = cp
	ey = aU
	dd = aJ
	de = aK
	ez = aV
	eA = aW
	eB = as
	eC = bk
T:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(at == 3) != 0 {
		goto U
	}
V:
	y = I
	cB = p
	ay = ar
	cC = cA
	cD = ey
	af = dd
	bN = de
	cE = ez
	bq = eA
	br = i
	aX = eB
	aY = u
	cF = eC
	z = l
	az = x
	aA = at
	K = au
c:
	mv = m.G1
	if mv == 0 {
		goto W
	}
	bs = cB
	aB = cC
	cG = cD
	a8 = bN
	A = cE
	aC = aY
	bt = cF
X:
	mw = m.G1
	if mw == 0 {
		goto Y
	}
	eI = cG
	eJ = bq
	eK = br
	eL = aX
Z:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(aA == 4) != 0 {
		goto aa
	}
	iS = eK
ab:
	iT = aB
	cI = eI
	eM = eJ
	iU = eL
	C = iS
ac:
	mD = m.G1
	if mD == 0 {
		goto ad
	}
	eW = y
	eX = bs
	eY = ay
	eZ = iT
	e0 = cI
	dh = af
	di = a8
	e1 = A
	e2 = eM
	e3 = C
	e4 = iU
	e5 = aC
	e6 = bt
	e7 = z
	e8 = az
	e9 = aA
	fa = K
ae:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(e9 == 5) != 0 {
		goto af
	}
ag:
	nb = m.G1
	if nb == 0 {
		goto ah
	}
	ja = eW
	jb = eX
	jc = eY
	jd = eZ
	je = e0
	gJ = dh
	gK = di
	jf = e1
	fc = e2
	jg = e3
	jh = e4
	ji = e5
	jj = e6
	fd = e7
	jk = e8
	jl = e9
	jm = fa
ai:
	nc = m.G1
	if nc == 0 {
		goto aj
	}
ak:
	cR = ja
	bu = jb
	cS = jc
	jn = jd
	a0 = je
	dj = gJ
	E = gK
	bv = jf
	cT = fc
	v = jg
	n = jh
	bw = ji
	a1 = jj
	N = fd
	cU = jk
	fe = jl
	ff = jm
al:
	nd = m.G1
	if nd != 0 {
		goto am
	}
	fg = base.B2i32(E == 0)
an:
	ne = m.G1
	if ne == 0 {
		goto ao
	}
	c2 = fg
	fz = a0
	dt = dj
	du = E
	fA = bv
	fB = cT
	fC = n
	fD = bw
	fE = a1
	fF = cU
ap:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(fe == 6) != 0 {
		goto aq
	}
ar:
	nk = m.G1
	if nk == 0 {
		goto as
	}
	jI = c2
	jJ = fz
	gX = dt
	gY = du
	jK = fA
	jL = fB
	jM = fC
	jN = fD
	jO = fE
	jP = fF
at:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(fe == 7) != 0 {
		goto au
	}
av:
	nR = m.G1
	if nR == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
u:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 72
	ko = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(f)))
	kq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jV = *(*int64)(unsafe.Add(a, uint32(f)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	jW = *(*int64)(unsafe.Add(a, uint32(f)+32))
	ku = *(*int32)(unsafe.Add(a, uint32(f)+40))
	kv = *(*int32)(unsafe.Add(a, uint32(f)+44))
	kw = *(*int32)(unsafe.Add(a, uint32(f)+48))
	kx = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ky = *(*int32)(unsafe.Add(a, uint32(f)+56))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+60))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+64))
	kB = *(*int32)(unsafe.Add(a, uint32(f)+68))
	kC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = kp
	j = kC
	q = kq
	bV = kr
	ah = ks
	ad = jV
	ae = jW
	bW = kt
	gZ = ku
	g0 = kv
	dv = kw
	dw = kx
	r = ky
	g1 = kz
	bX = kA
	bY = kB
	goto v
a:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = ac
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ab
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 72
	m.StepsLeft = b
	return
w:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	s = kJ
	goto x
y:
	kL = m.G0
	g2 = kL - 16
	m.G0 = g2
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	g3 = base.B2i32(kM == 43)
	dx = g3 + bV
	g4 = 46
	bZ = dx
	bb = ah - dx
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bb) < 8 {
		goto ay
	}
	g5 = 8
	jX = *(*int64)(unsafe.Add(a, uint32(bZ)))
	fI = jX ^ base.I64_extend_i32_u(g4)*72340172838076673
	fJ = -9187201950435737472
	if (72340172838076672-fI|fI)&fJ == fJ {
		bZ = bZ + g5
		bb = bb - g5
		goto ax
	}
az:
	dy = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = dy + bZ
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if kN == g4 {
		dz = g6
		goto aB
	}
	g7 = dy + 1
	if bb != g7 {
		dy = g7
		goto aA
	}
aC:
	dz = 0
aB:
	b0 = base.B2i32(dz == 0)
	dA = g3
	ai = dx
	bc = dz
	k = g2
	goto z
ay:
	if bb == 0 {
		goto aC
	}
	goto az
A:
	if b0 != 0 {
		dZ = b0
		d0 = ah
		d1 = bW
		d2 = dA
		d3 = dv
		d4 = dw
		goto F
	}
	aj = bc + 1
	if uint32(ah) <= uint32(aj) {
		ak = ah
		dC = bW
		goto g
	}
	dB = ah
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = dB - 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if base.B2i32(g8 != 95)&base.B2i32(g8 != 48) != 0 {
		ak = dB
		dC = bd
		goto g
	}
	if uint32(aj) < uint32(bd) {
		dB = bd
		goto aD
	}
	ak = bc + 1
	dC = bd
g:
	b1 = 0
	kP = base.B2i32(uint32(ak) <= uint32(aj))
	if uint32(ak) <= uint32(aj) {
		dH = aj
		dI = dC
		dJ = kP
		dK = b1
		goto h
	}
	g9 = bc ^ -1 + ak
	ha = 3
	b2 = g9 & ha
	if uint32(ha) <= uint32(ak-bc-2) {
		goto aE
	}
	hf = aj
	hg = b1
aF:
	dF = hf
	hh = b2
	hi = hg
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	hj = base.B2i32(kV != 95)
	hk = hi + hj
	hl = 1
	hm = dF + hl
	dG = hh - hl
	if dG != 0 {
		dF = hm
		hh = dG
		hi = hk
		goto aG
	}
	dH = hm
	dI = dG
	dJ = hj
	dK = hk
h:
	b4 = dH
	al = ak
	aM = dI
	aN = dJ
	aO = b1
	c = dK
	goto B
aE:
	aL = aj
	hb = g9 & -4
	hc = b1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	b3 = 95
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aL+2))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aL+3))))
	dD = hc + base.B2i32(kQ != b3) + base.B2i32(kR != b3) + base.B2i32(kS != b3) + base.B2i32(kT != b3)
	hd = 4
	dE = aL + hd
	he = hb - hd
	if he != 0 {
		aL = dE
		hb = he
		hc = dD
		goto aH
	}
	kU = base.B2i32(b2 == 0)
	if b2 == 0 {
		dH = dE
		dI = b2
		dJ = kU
		dK = dD
		goto h
	}
	hf = dE
	hg = dD
	goto aF
C:
	m.StepsLeft = b - 1
	Fn7701(m, o, j, 10, ai, al)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		O = o
		P = j
		Q = q
		R = b4
		S = al
		F = ad
		G = ae
		T = aM
		U = aN
		V = ai
		W = aO
		X = c
		Y = r
		Z = k
		aa = bX
		ab = bY
		ac = 0
		goto a
	}
	goto D
E:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto aI
	}
	b5 = 0
	kZ = base.B2i32(c == b5)
	if c == b5 {
		y = o
		cB = j
		ay = q
		cC = kZ
		cD = al
		af = ad
		bN = ae
		cE = aM
		bq = aN
		br = ai
		aX = aO
		aY = c
		cF = r
		z = k
		az = d
		aA = s
		K = b5
		goto c
	}
	ho = j + 8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	if 3 <= uint32(d) {
		goto aJ
	}
	e = ho
aK:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	hp = *(*int32)(unsafe.Add(a, uint32(e+d<<2-4)))
	k1 = base.B2i32(hp == 0)
	if hp == 0 {
		d6 = k1
		d7 = al
		d8 = aM
		d9 = aN
		ea = e
		eb = aO
		ec = c
		ed = d
		ee = b5
		goto J
	}
	dL = e
	hq = -1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = hq + 1
	hr = *(*int32)(unsafe.Add(a, uint32(dL)))
	if hr == 0 {
		dL = dL + 4
		hq = dM
		goto aL
	}
	be = 0
	aH = base.I64_extend_i32_u(c)
	fK = base.I64_extend_i32_u(base.I32_ctz(hr))
	fL = base.I64_extend_i32_u(dM)
	fM = fK | fL<<5
	if uint64(fM) < uint64(aH) {
		goto aM
	}
	a4 = aH
aN:
	am = base.I32_wrap_i64(a4)
	an = int32(uint32(am) >> 5)
	if uint32(an) < uint32(d) {
		goto aO
	}
	bh = be
	c4 = a4
	dV = dM
	hE = r
aP:
	hF = base.B2i32(13 <= uint32(c))
	if hF == 0 {
		goto aQ
	}
	dW = 13
	hG = c - dW
	lb = base.I32_rem_u_s(hG, dW)
	bi = e - 4
	ao = bh
	fP = aH
	fQ = c4
	hH = dV
	cb = bh
	bj = be
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto aS
	}
	hI = ao << 2
	cc = bi + hI
	fR = 0
	hJ = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = int64(*(*uint32)(unsafe.Add(a, uint32(cc))))
	fS = jY | fR<<32
	fT = 1220703125
	fU = base.I64_div_u_s(fS, fT)
	*(*uint32)(unsafe.Add(a, uint32(cc))) = uint32(fU)
	aI = fU * fT
	w = fS - aI
	ap = hJ - 1
	if ap != 0 {
		cc = cc - 4
		fR = w
		hJ = ap
		goto aT
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e+hI-4)))
	if lc == 0 {
		goto aU
	}
	ld = base.B2i32(w != 0)
	if w != 0 {
		eg = ld
		H = ao
		a5 = w
		c5 = aI
		eh = ap
		cg = cb
		aT = e
		ch = bj
		ci = c
		cj = bi
		ck = d
		cl = am
		goto f
	}
	cd = ao
	bC = w
	bD = aI
	ce = ap
	cf = cb
i:
	dY = bj + 13
	le = base.B2i32(12 < uint32(c-dY))
	if 12 < uint32(c-dY) {
		ao = cd
		fP = bC
		fQ = bD
		hH = ce
		cb = cf
		bj = dY
		goto aR
	}
	I = o
	p = j
	ar = q
	cp = le
	aU = cd
	aJ = bC
	aK = bD
	aV = ce
	aW = cf
	i = e
	as = hG - lb + dW
	u = c
	bk = bi
	l = k
	x = d
	at = s
	au = am
	goto b
aI:
	y = o
	cB = j
	ay = q
	cC = b4
	cD = al
	af = ad
	bN = ae
	cE = aM
	bq = aN
	br = ai
	aX = aO
	aY = c
	cF = r
	z = k
	az = d
	aA = s
	K = 0
	goto c
aJ:
	k0 = *(*int32)(unsafe.Add(a, uint32(ho)))
	e = k0
	goto aK
aM:
	a4 = fM
	goto aN
aO:
	t = am & 31
	b6 = 32 - t
	bf = d - an
	hs = e + an<<2
	if d == an+1 {
		bg = 0
		c3 = a4
		dS = r
		goto j
	}
	if bf != 2 {
		goto aV
	}
	ca = be
	fO = a4
	hz = r
aW:
	hA = ca + 1
	if t == 0 {
		dR = h
		goto k
	}
	if hA == bf {
		dR = h
		goto k
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(hs+ca<<2+4)))
	dR = k6 << (uint(b6) % 32)
k:
	hB = 2
	hC = e + ca<<(uint(hB)%32)
	k7 = *(*int32)(unsafe.Add(a, uint32(hC+an<<(uint(hB)%32))))
	*(*int32)(unsafe.Add(a, uint32(hC))) = dR | int32(uint32(k7)>>(uint(t)%32))
	bg = hA
	c3 = fO
	dS = hz
j:
	if t == 0 {
		dT = h
		goto l
	}
	if bf == bg+1 {
		dT = h
		goto l
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(hs+bg<<2+4)))
	dT = k8 << (uint(b6) % 32)
l:
	dU = 2
	hD = e + bg<<(uint(dU)%32)
	k9 = *(*int32)(unsafe.Add(a, uint32(hD+an<<(uint(dU)%32))))
	*(*int32)(unsafe.Add(a, uint32(hD))) = dT | int32(uint32(k9)>>(uint(t)%32))
	la = *(*int32)(unsafe.Add(a, uint32(e+bf<<(uint(dU)%32)-4)))
	bh = bf - base.B2i32(la == 0)
	c4 = c3
	dV = t
	hE = dS
	goto aP
aV:
	bB = fK + fL<<5
	if uint64(bB) < uint64(aH) {
		goto aX
	}
	fN = aH
aY:
	ht = int32(uint32(base.I32_wrap_i64(fN)) >> 5)
	hu = 2
	b7 = ht << (uint(hu) % 32)
	hv = d - ht
	hw = hv - 1
	aP = e
	b8 = be
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 0
	if t == hx {
		dN = hx
		goto m
	}
	if b8 == hw {
		dN = 0
		goto m
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aP+b7+4)))
	dN = k2 << (uint(b6) % 32)
m:
	dO = aP + b7
	k3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dN | int32(uint32(k3)>>(uint(t)%32))
	dP = 0
	if t == dP {
		dQ = dP
		goto n
	}
	if b8 == hv-hu {
		dQ = dP
		goto n
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dO+8)))
	dQ = k4 << (uint(b6) % 32)
n:
	hy = 4
	k5 = *(*int32)(unsafe.Add(a, uint32(dO+hy)))
	*(*int32)(unsafe.Add(a, uint32(aP+hy))) = dQ | int32(uint32(k5)>>(uint(t)%32))
	b9 = b8 + 2
	if hw&-2 != b9 {
		aP = aP + 8
		b8 = b9
		goto aZ
	}
	if (d+(an^-1))&1 == 0 {
		bg = b9
		c3 = bB
		dS = b7
		goto j
	}
	ca = b9
	fO = bB
	hz = b7
	goto aW
aX:
	fN = bB
	goto aY
aQ:
	I = o
	p = j
	ar = q
	cp = hF
	aU = bh
	aJ = aH
	aK = c4
	aV = dV
	aW = bh
	i = e
	as = be
	u = c
	bk = hE
	l = k
	x = d
	at = s
	au = am
	goto b
aS:
	cd = 0
	bC = fP
	bD = fQ
	ce = hH
	cf = cb
	goto i
aU:
	aQ = ao - 1
	dX = base.B2i32(w != 0)
	if dX == 0 {
		goto a0
	}
	if aQ != 0 {
		eg = dX
		H = aQ
		a5 = w
		c5 = aI
		eh = ap
		cg = aQ
		aT = e
		ch = bj
		ci = c
		cj = bi
		ck = d
		cl = am
		goto f
	}
	h9 = dX
	co = 0
	c8 = w
	f8 = aI
	ia = ap
	ib = aQ
	em = e
	ic = bj
	id = c
	ie = bi
	ig = d
	ih = am
	goto P
a0:
	cd = aQ
	bC = w
	bD = aI
	ce = ap
	cf = aQ
	goto i
G:
	hK = 0
	lg = m.G1
	if lg == 2 {
		goto a1
	}
	hL = hK
a2:
	ln = m.G1
	if ln == 2 {
		goto a3
	}
	hM = hK
a4:
	lu = m.G1
	if lu == 0 {
		goto a5
	}
	d5 = hL
a6:
	lw = m.G1
	hN = 0
	if base.B2i32(lw == hN)|base.B2i32(hM == hN) != 0 {
		goto a7
	}
a8:
	lz = m.G1
	if lz == 0 {
		goto a9
	}
ba:
	hP = 1
	lK = m.G1
	if lK == hP {
		O = o
		P = j
		Q = q
		R = dZ
		S = d0
		F = ad
		G = ae
		T = d1
		U = d2
		V = ai
		W = d3
		X = d4
		Y = r
		Z = k
		aa = bX
		ab = bY
		ac = hP
		goto a
	}
	goto H
a1:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	hL = lm
	goto a2
bb:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = 0
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	hO = 4
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + hO
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = d5
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + hO
	goto ba
a3:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	hM = lt
	goto a4
a5:
	lv = m.G0
	aR = lv - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 410
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16837626
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16886305
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16940253
	d5 = aR
	goto a6
a7:
	m.StepsLeft = b - 1
	lx = Fn8169(m, 18622928, 16974679, d5)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		goto bb
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	hQ = 0
	lN = m.G1
	if lN == 2 {
		goto bc
	}
	hR = hQ
bd:
	lU = m.G1
	if lU == 2 {
		goto be
	}
	hS = hQ
bf:
	l6 = m.G1
	if l6 == 0 {
		goto bg
	}
	ef = hR
bh:
	l8 = m.G1
	hT = 0
	if base.B2i32(l8 == hT)|base.B2i32(hS == hT) != 0 {
		goto bi
	}
bj:
	mb = m.G1
	if mb == 0 {
		goto bk
	}
bl:
	mm = m.G1
	if mm == 1 {
		O = o
		P = j
		Q = q
		R = d6
		S = d7
		F = ad
		G = ae
		T = d8
		U = d9
		V = ea
		W = eb
		X = ec
		Y = r
		Z = k
		aa = ed
		ab = ee
		ac = 2
		goto a
	}
	goto L
bc:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	hR = lT
	goto bd
bm:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = 0
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	hU = 4
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + hU
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = ef
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + hU
	goto bl
be:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	hS = l5
	goto bf
bg:
	l7 = m.G0
	aS = l7 - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 167
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16800773
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16922921
	ef = aS
	goto bh
bi:
	m.StepsLeft = b - 1
	l9 = Fn8169(m, 18622928, 16974679, ef)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		goto bm
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ei = H & 3
	hV = 0
	if 4 <= uint32(H) {
		goto bn
	}
	f1 = a5
	h2 = hV
	h3 = cj
bo:
	cn = aT + h2<<2
	f2 = f1
	h4 = ei
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = int64(*(*uint32)(unsafe.Add(a, uint32(cn))))
	f3 = j3 * 1220703125
	f4 = f3 + f2
	*(*uint32)(unsafe.Add(a, uint32(cn))) = uint32(f4)
	f5 = int64(uint64(f4) >> 32)
	ej = h4 - 1
	if ej != 0 {
		cn = cn + 4
		f2 = f5
		h4 = ej
		goto bp
	}
	a6 = f5
	c7 = f3
	ek = ej
	el = h3
bq:
	h5 = base.B2i32(a6 == 0)
	if a6 == 0 {
		I = o
		p = j
		ar = q
		cp = h5
		aU = H
		aJ = a6
		aK = c7
		aV = ek
		aW = cg
		i = aT
		as = ch
		u = ci
		bk = el
		l = k
		x = ck
		at = s
		au = cl
		goto b
	}
	h6 = h5
	f6 = a6
	f7 = c7
	h7 = ek
	h8 = el
	goto O
bn:
	aq = aT
	fV = a5
	hW = hV
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	bE = 1220703125
	fW = jZ*bE + fV
	*(*uint32)(unsafe.Add(a, uint32(aq))) = uint32(fW)
	hX = 4
	hY = aq + hX
	j0 = int64(*(*uint32)(unsafe.Add(a, uint32(hY))))
	bF = 32
	fX = j0*bE + int64(uint64(fW)>>(uint(bF)%64))
	*(*uint32)(unsafe.Add(a, uint32(hY))) = uint32(fX)
	hZ = aq + 8
	j1 = int64(*(*uint32)(unsafe.Add(a, uint32(hZ))))
	fY = j1*bE + int64(uint64(fX)>>(uint(bF)%64))
	*(*uint32)(unsafe.Add(a, uint32(hZ))) = uint32(fY)
	h0 = aq + 12
	j2 = int64(*(*uint32)(unsafe.Add(a, uint32(h0))))
	fZ = j2 * bE
	f0 = fZ + int64(uint64(fY)>>(uint(bF)%64))
	*(*uint32)(unsafe.Add(a, uint32(h0))) = uint32(f0)
	c6 = int64(uint64(f0) >> (uint(bF) % 64))
	cm = hW + hX
	h1 = base.B2i32(H&-4 != cm)
	if H&-4 != cm {
		aq = aq + 16
		fV = c6
		hW = cm
		goto br
	}
	if ei == 0 {
		a6 = c6
		c7 = fZ
		ek = ei
		el = h1
		goto bq
	}
	f1 = c6
	h2 = cm
	h3 = h1
	goto bo
Q:
	ii = em + co<<2
	*(*uint32)(unsafe.Add(a, uint32(ii))) = uint32(c8)
	ij = co + 1
	ik = ii
	il = ij
	im = ij
	goto R
S:
	if uint32(as) < uint32(u) {
		goto bs
	}
	iD = aU
	gs = aJ
	gt = aK
	iE = aV
	et = aW
	iF = as
	iG = bk
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = et
	J = iD
	bM = gs
	a7 = gt
	cz = iE
	bn = et
	bo = iF
	bp = iG
o:
	if uint32(x) <= 2 {
		goto bu
	}
	cA = l + 8
	ey = J
	dd = bM
	de = a7
	ez = cz
	eA = bn
	eB = bo
	eC = bp
	goto T
bs:
	cq = i - 4
	av = aU
	f9 = aJ
	ga = aK
	in = aV
	cr = aW
	cs = as
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto bw
	}
	io = av << 2
	ct = cq + io
	gb = 0
	ip = av
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	gc = j4 | gb<<32
	gd = 5
	ge = base.I64_div_u_s(gc, gd)
	*(*uint32)(unsafe.Add(a, uint32(ct))) = uint32(ge)
	bG = ge * gd
	D = gc - bG
	bl = ip - 1
	if bl != 0 {
		ct = ct - 4
		gb = D
		ip = bl
		goto bx
	}
	mr = *(*int32)(unsafe.Add(a, uint32(i+io-4)))
	if mr == 0 {
		goto by
	}
	if D == 0 {
		cw = av
		bK = D
		bL = bG
		cx = bl
		cy = cr
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cr
	aw = av
bz:
	en = aw & 3
	iq = 0
	if 4 <= uint32(aw) {
		goto bA
	}
	iw = iq
	gl = D
	ix = cq
bB:
	cu = i + iw<<2
	gm = gl
	iy = en
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int64(*(*uint32)(unsafe.Add(a, uint32(cu))))
	gn = j9 * 5
	gp = gn + gm
	*(*uint32)(unsafe.Add(a, uint32(cu))) = uint32(gp)
	gq = int64(uint64(gp) >> 32)
	eq = iy - 1
	if eq != 0 {
		cu = cu + 4
		gm = gq
		iy = eq
		goto bC
	}
	bJ = gq
	da = gn
	er = eq
	es = ix
bD:
	if bJ != 0 {
		db = bJ
		gr = da
		iz = er
		cv = aw
		iA = es
		goto p
	}
	J = aw
	bM = bJ
	a7 = da
	cz = er
	bn = aw
	bo = cs
	bp = es
	goto o
bE:
	iD = cw
	gs = bK
	gt = bL
	iE = cx
	et = cy
	iF = u
	iG = cq
	goto bt
d:
	iC = cs + 1
	if iC != u {
		av = cw
		f9 = bK
		ga = bL
		in = cx
		cr = cy
		cs = iC
		goto bv
	}
	goto bE
bw:
	cw = 0
	bK = f9
	bL = ga
	cx = in
	cy = cr
	goto d
p:
	*(*uint32)(unsafe.Add(a, uint32(i+cv<<2))) = uint32(db)
	iB = cv + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iB
	J = iB
	bM = db
	a7 = gr
	cz = iz
	bn = cv
	bo = cs
	bp = iA
	goto o
bF:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bm
	if bm != 0 {
		aw = bm
		goto bz
	}
	db = D
	gr = bG
	iz = bl
	cv = 0
	iA = cq
	goto p
by:
	bm = av - 1
	if D != 0 {
		goto bF
	}
	cw = bm
	bK = D
	bL = bG
	cx = bl
	cy = bm
	goto d
bA:
	eo = aw & -4
	ax = i
	ir = iq
	gf = D
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	bH = 5
	gg = j5*bH + gf
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(gg)
	is = 4
	it = ax + is
	j6 = int64(*(*uint32)(unsafe.Add(a, uint32(it))))
	bI = 32
	gh = j6*bH + int64(uint64(gg)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(it))) = uint32(gh)
	iu = ax + 8
	j7 = int64(*(*uint32)(unsafe.Add(a, uint32(iu))))
	gi = j7*bH + int64(uint64(gh)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(iu))) = uint32(gi)
	iv = ax + 12
	j8 = int64(*(*uint32)(unsafe.Add(a, uint32(iv))))
	gj = j8 * bH
	gk = gj + int64(uint64(gi)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(iv))) = uint32(gk)
	c9 = int64(uint64(gk) >> (uint(bI) % 64))
	ep = ir + is
	if eo != ep {
		ax = ax + 16
		ir = ep
		gf = c9
		goto bG
	}
	if en == 0 {
		bJ = c9
		da = gj
		er = en
		es = eo
		goto bD
	}
	iw = ep
	gl = c9
	ix = eo
	goto bB
bu:
	ms = base.B2i32(3 <= uint32(J))
	if 3 <= uint32(J) {
		eW = I
		eX = p
		eY = ar
		eZ = ms
		e0 = J
		dh = bM
		di = a7
		e1 = cz
		e2 = bn
		e3 = i
		e4 = bo
		e5 = u
		e6 = bp
		e7 = l
		e8 = x
		e9 = at
		fa = au
		goto ae
	}
	if J == 0 {
		goto bH
	}
	iH = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 2 {
		goto bI
	}
	eu = iH
bJ:
	ev = 1
	dc = base.I64_extend_i32_u(eu)
	gw = a7
	ew = base.B2i32(eu == 0)
bK:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dc
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = iK
	if ew != 0 {
		goto bL
	}
	ex = ev
bM:
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	y = I
	cB = p
	ay = ar
	cC = ex
	cD = ev
	af = dc
	bN = gw
	cE = ew
	bq = bn
	br = i
	aX = bo
	aY = u
	cF = bp
	z = l
	az = x
	aA = at
	K = au
	goto c
bI:
	iI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if iI != 0 {
		goto bN
	}
	iJ = 1
bO:
	gu = base.I64_extend_i32_u(iH)
	gv = gu | base.I64_extend_i32_u(iI)<<32
	ev = iJ
	dc = gv
	gw = gu
	ew = base.B2i32(gv == 0)
	goto bK
bH:
	eu = 0
	goto bJ
bN:
	iJ = 2
	goto bO
bL:
	ex = iK
	goto bM
U:
	m.StepsLeft = b - 1
	Fn7703(m, I, p, cA, x)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		O = I
		P = p
		Q = ar
		R = cA
		S = ey
		F = dd
		G = de
		T = ez
		U = eA
		V = i
		W = eB
		X = u
		Y = eC
		Z = l
		aa = x
		ab = au
		ac = 3
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	iL = aY - K
	iM = aY - aX
	gx = base.I64_extend_i32_u(iM)
	iN = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(iL)+int64(uint64(gx*2378)>>10)+32) >> 5))
	iO = *(*int32)(unsafe.Add(a, uint32(y)))
	bs = iN
	aB = iO
	cG = base.B2i32(iO == 0)
	a8 = gx
	A = iN << 2
	aC = iM
	bt = iL
	goto X
Y:
	if cG != 0 {
		eE = cG
		eF = bq
		eG = br
		eH = aX
		goto e
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	aD = mx - eD
	cH = aB + eD
	B = (-12 - cH) & 3
	my = base.B2i32(uint32(aD) < uint32(B))
	if uint32(aD) < uint32(B) {
		eE = B
		eF = my
		eG = cH
		eH = aD
		goto e
	}
	mz = base.B2i32(uint32(aD-B) < uint32(A))
	if uint32(aD-B) < uint32(A) {
		eE = B
		eF = mz
		eG = cH
		eH = aD
		goto e
	}
	iP = A + eD + B
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = iP
	iQ = cH + 12
	iT = iQ
	cI = B
	eM = iP
	iU = aD
	C = B + iQ
	goto ac
e:
	eI = eE
	eJ = eF
	eK = eG
	eL = eH
	goto Z
aa:
	iR = 4
	m.StepsLeft = b - 1
	mB = Fn7533(m, y, A, iR)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		O = y
		P = bs
		Q = ay
		R = aB
		S = eI
		F = af
		G = a8
		T = A
		U = eJ
		V = eK
		W = eL
		X = aC
		Y = bt
		Z = z
		aa = az
		ab = K
		ac = iR
		goto a
	}
	iS = mB
	goto ab
ad:
	eN = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = C
	mE = base.B2i32(uint32(aC) < 13)
	if uint32(aC) < 13 {
		cR = y
		bu = bs
		cS = ay
		jn = mE
		a0 = cI
		dj = af
		E = a8
		bv = A
		cT = eM
		v = C
		n = eN
		bw = aC
		a1 = bt
		N = z
		cU = az
		fe = aA
		ff = K
		goto al
	}
	eO = cI
	gy = af
	gz = a8
	iV = A
	eP = 1
	L = eN
	iW = aC
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto bQ
	}
	eQ = L & 3
	if uint32(L) < 4 {
		goto bR
	}
	aE = C
	gA = 0
	iX = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	bO = 1220703125
	gB = ka*bO + gA
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(gB)
	iY = 4
	iZ = aE + iY
	kb = int64(*(*uint32)(unsafe.Add(a, uint32(iZ))))
	bP = 32
	gC = kb*bO + int64(uint64(gB)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(iZ))) = uint32(gC)
	i0 = aE + 8
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(i0))))
	gD = kc*bO + int64(uint64(gC)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(i0))) = uint32(gD)
	cJ = aE + 12
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(cJ))))
	gE = kd*bO + int64(uint64(gD)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(cJ))) = uint32(gE)
	df = int64(uint64(gE) >> (uint(bP) % 64))
	cK = iX + iY
	if L&-4 != cK {
		aE = aE + 16
		gA = df
		iX = cK
		goto bS
	}
	if eQ == 0 {
		eT = cJ
		a9 = df
		eU = eQ
		eV = cK
		goto bT
	}
	i1 = cJ
	gF = df
	eR = cK
bU:
	cL = C + eR<<2
	gG = gF
	i2 = eQ
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(cL))))
	gH = ke*1220703125 + gG
	*(*uint32)(unsafe.Add(a, uint32(cL))) = uint32(gH)
	gI = int64(uint64(gH) >> 32)
	eS = i2 - 1
	if eS != 0 {
		cL = cL + 4
		gG = gI
		i2 = eS
		goto bV
	}
	eT = i1
	a9 = gI
	eU = eS
	eV = eR
bT:
	if a9 == 0 {
		cM = eT
		bQ = a9
		cN = eU
		cO = eP
		cP = L
		cQ = eV
		goto q
	}
	*(*uint32)(unsafe.Add(a, uint32(C+L<<2))) = uint32(a9)
	i3 = L + 1
	cM = eT
	bQ = a9
	cN = eU
	cO = i3
	cP = i3
	cQ = eV
q:
	dg = gz - 13
	i4 = base.B2i32(uint64(dg) <= 12)
	if i4 == 0 {
		eO = cM
		gy = bQ
		gz = dg
		iV = cN
		eP = cO
		L = cP
		iW = cQ
		goto bP
	}
	ja = y
	jb = bs
	jc = ay
	jd = i4
	je = cM
	gJ = bQ
	gK = dg
	jf = cN
	fc = cO
	jg = C
	jh = cP
	ji = cQ
	jj = bt
	fd = z
	jk = az
	jl = aA
	jm = K
	goto ai
bQ:
	cM = eO
	bQ = gy
	cN = iV
	cO = eP
	cP = 0
	cQ = iW
	goto q
bR:
	i1 = eO
	gF = 0
	eR = 0
	goto bU
af:
	i5 = 0
	mG = m.G1
	if mG == 2 {
		goto bW
	}
	i6 = i5
bX:
	mN = m.G1
	if mN == 2 {
		goto bY
	}
	i7 = i5
bZ:
	mU = m.G1
	if mU == 0 {
		goto b0
	}
	fb = i6
b1:
	mW = m.G1
	i8 = 0
	if base.B2i32(mW == i8)|base.B2i32(i7 == i8) != 0 {
		goto b2
	}
b3:
	mZ = m.G1
	if mZ == 0 {
		goto b4
	}
b5:
	na = m.G1
	if na == 1 {
		O = eW
		P = eX
		Q = eY
		R = eZ
		S = e0
		F = dh
		G = di
		T = e1
		U = e2
		V = e3
		W = e4
		X = e5
		Y = e6
		Z = e7
		aa = e8
		ab = fa
		ac = 5
		goto a
	}
	goto ag
bW:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	i6 = mM
	goto bX
b6:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = 0
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	i9 = 4
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + i9
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = fb
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + i9
	goto b5
bY:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	i7 = mT
	goto bZ
b0:
	mV = m.G0
	aZ = mV - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 198
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 16919699
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 16921006
	fb = aZ
	goto b1
b2:
	m.StepsLeft = b - 1
	mX = Fn8169(m, 18622928, 16974679, fb)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto b6
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(fd)+8)) = fc
	goto ak
am:
	fg = jn
	goto an
ao:
	if fg != 0 {
		fm = a0
		bT = dj
		bU = E
		fn = bv
		bx = n
		fo = bw
		goto r
	}
	dk = E & 7
	jo = 1
	if 8 <= uint64(E) {
		goto b7
	}
	jq = jo
	gM = E
b8:
	jr = jq
	gN = dk
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = jr * 5
	dl = gN - 1
	if dl != 0 {
		jr = js
		gN = dl
		goto b9
	}
	fi = js
	dm = dl
	dn = gM
ca:
	if uint32(fi) < 2 {
		fm = a0
		bT = dm
		bU = dn
		fn = bv
		bx = n
		fo = bw
		goto r
	}
	if n == 0 {
		fs = a0
		dr = dm
		ds = dn
		ft = bv
		fu = cT
		fv = n
		fw = bw
		fx = a1
		fy = cU
		goto s
	}
	fj = n & 3
	ag = base.I64_extend_i32_u(fi)
	if uint32(n) < 4 {
		goto cb
	}
	aF = v
	gO = 0
	jt = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	gP = kf*ag + gO
	*(*uint32)(unsafe.Add(a, uint32(aF))) = uint32(gP)
	ju = 4
	jv = aF + ju
	kg = int64(*(*uint32)(unsafe.Add(a, uint32(jv))))
	bS = 32
	gQ = kg*ag + int64(uint64(gP)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jv))) = uint32(gQ)
	jw = aF + 8
	kh = int64(*(*uint32)(unsafe.Add(a, uint32(jw))))
	gR = kh*ag + int64(uint64(gQ)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jw))) = uint32(gR)
	cV = aF + 12
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(cV))))
	gS = ki*ag + int64(uint64(gR)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(cV))) = uint32(gS)
	do = int64(uint64(gS) >> (uint(bS) % 64))
	cW = jt + ju
	if n&-4 != cW {
		aF = aF + 16
		gO = do
		jt = cW
		goto cc
	}
	if fj == 0 {
		jz = cV
		ba = do
		jA = fj
		jB = cW
		goto cd
	}
	jx = cV
	gT = do
	fk = cW
ce:
	cX = v + fk<<2
	gU = gT
	jy = fj
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	gV = kj*ag + gU
	*(*uint32)(unsafe.Add(a, uint32(cX))) = uint32(gV)
	gW = int64(uint64(gV) >> 32)
	fl = jy - 1
	if fl != 0 {
		cX = cX + 4
		gU = gW
		jy = fl
		goto cf
	}
	jz = jx
	ba = gW
	jA = fl
	jB = fk
cd:
	if ba == 0 {
		dp = ag
		dq = ba
		aG = n
		goto cg
	}
	*(*uint32)(unsafe.Add(a, uint32(v+n<<2))) = uint32(ba)
	jC = n + 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = jC
	fm = jz
	bT = ag
	bU = ba
	fn = jA
	bx = jC
	fo = jB
r:
	if bx == 0 {
		fs = fm
		dr = bT
		ds = bU
		ft = fn
		fu = cT
		fv = bx
		fw = fo
		fx = a1
		fy = cU
		goto s
	}
	dp = bT
	dq = bU
	aG = bx
cg:
	by = int32(uint32(a1) >> 5)
	a2 = a1 & 31
	if a2 == 0 {
		goto ch
	}
	nf = *(*int32)(unsafe.Add(a, uint32(v+aG<<2-4)))
	jD = 32 - a2
	cY = jD
	bz = int32(uint32(nf) >> (uint(jD) % 32))
ci:
	jE = 2
	cZ = v + aG<<(uint(jE)%32)
	fp = aG
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = 0
	if a2 == fq {
		bA = fq
		goto t
	}
	if fp == 1 {
		bA = fq
		goto t
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cZ-8)))
	bA = int32(uint32(ng) >> (uint(cY) % 32))
t:
	jF = cZ - 4
	nh = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(cZ+(by<<(uint(jE)%32)-4)))) = int32(int64(nh<<(uint(a2)%32)) | int64(bA))
	c0 = fp - 1
	if c0 != 0 {
		cZ = jF
		fp = c0
		goto cj
	}
	jG = by << 2
	if jG != 0 {
		goto ck
	}
cl:
	c1 = aG + by
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c1
	if bz != 0 {
		goto cm
	}
	fr = c1
cn:
	if uint32(bu) < uint32(fr) {
		jI = fr
		jJ = a2
		gX = dp
		gY = dq
		jK = c0
		jL = cY
		jM = aG
		jN = bA
		jO = bz
		jP = by
		goto at
	}
	fs = a2
	dr = dp
	ds = dq
	ft = c0
	fu = cY
	fv = aG
	fw = bA
	fx = bz
	fy = by
s:
	c2 = N + 8
	fz = fs
	dt = dr
	du = ds
	fA = ft
	fB = fu
	fC = fv
	fD = fw
	fE = fx
	fF = fy
	goto ap
b7:
	jp = jo
	gL = E & 4294967288
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = jp * 390625
	bR = gL - 8
	if bR != 0 {
		jp = fh
		gL = bR
		goto co
	}
	if dk == 0 {
		fi = fh
		dm = dk
		dn = bR
		goto ca
	}
	jq = fh
	gM = bR
	goto b8
cb:
	jx = a0
	gT = 0
	fk = 0
	goto ce
ch:
	cY = 32
	bz = 0
	goto ci
ck:
	base.MemoryFill(m, v, int32(0), jG)
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(v+c1<<2))) = bz
	jH = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = jH
	fr = jH
	goto cn
aq:
	m.StepsLeft = b - 1
	Fn7703(m, cR, cS, c2, bu)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		O = cR
		P = bu
		Q = cS
		R = c2
		S = fz
		F = dt
		G = du
		T = fA
		U = fB
		V = v
		W = fC
		X = fD
		Y = fE
		Z = N
		aa = fF
		ab = ff
		ac = 6
		goto a
	}
	goto ar
as:
	m.G0 = N + 16
	m.StepsLeft = b
	return
au:
	jQ = 0
	nm = m.G1
	if nm == 2 {
		goto cp
	}
	jR = jQ
cq:
	nt = m.G1
	if nt == 2 {
		goto cr
	}
	jS = jQ
cs:
	nA = m.G1
	if nA == 0 {
		goto ct
	}
	fG = jR
cu:
	nC = m.G1
	jT = 0
	if base.B2i32(nC == jT)|base.B2i32(jS == jT) != 0 {
		goto cv
	}
cw:
	nF = m.G1
	if nF == 0 {
		goto cx
	}
cy:
	nQ = m.G1
	if nQ == 1 {
		O = cR
		P = bu
		Q = cS
		R = jI
		S = jJ
		F = gX
		G = gY
		T = jK
		U = jL
		V = v
		W = jM
		X = jN
		Y = jO
		Z = N
		aa = jP
		ab = ff
		ac = 7
		goto a
	}
	goto av
cp:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	jR = ns
	goto cq
cz:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = 0
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	jU = 4
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + jU
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = fG
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + jU
	goto cy
cr:
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw - 4
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	jS = nz
	goto cs
ct:
	nB = m.G0
	a3 = nB - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = 463
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 16837626
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 16886305
	*(*int32)(unsafe.Add(a, uint32(a3))) = 16778066
	fG = a3
	goto cu
cv:
	m.StepsLeft = b - 1
	nD = Fn8169(m, 18622928, 16974679, fG)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		goto cz
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7789(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, f7, f8, f9, ga, gb, y, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, b, v, a8, dH, dI, a9, ba, ag, aD, ah, dJ, cp, gp int32
	var gq, gr, gs, gt, gu, gv, f, gw, gx, bb, gy, dK, gz, bc, c, e int32
	var gA, dL, cq, gB, dM, gC, gD, gE, dN, bd, t, gF, dO, dP, ai, be int32
	var aE, bf, gG, cr, bg, cs, gH, dQ, gI, gJ, gK, dR, bh, ct, gL, dS int32
	var dT, dU, dV, dW, dX, gM, dY, dZ, gN, bi, bj, N, bk, gO, d0, cu int32
	var P, gP, gQ, aF, bl, aG, O, d1, d2, cv, cw, cx, cy, cz, cA, cB int32
	var cC, bm, cD, gR, gS, gT, d3, z, cE, cF, cG, cH, cI, gU, d4, d5 int32
	var gV, gW, gX, cJ, cK, cL, gY, d6, d7, aH, aI, aj, ak, al, am, u int32
	var gZ, d8, g0, g1, g2, g3, g4, bn, g5, g6, bo, bp, bq, g7, g8, g9 int32
	var d9, ea, eb, cM, ec, ha, ed, hb, hc, ee, ef, hd, eg, he, aJ, br int32
	var aK, aL, aM, bs, hf, aN, hg, hh, hi, hj, hk, I, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, bt, cN, cO, cP, cQ, cR, cS, eh, cT, hu, hv int32
	var hw, hx, hy, hz, hA, ei, hB, ej, Q, ek, hC, hD, cU, el, em, bu int32
	var hE, en, hF, hG, eo, F, hH, hI, hJ, hK, hL, hM, hN, hO, J, hP int32
	var hQ, hR, ep, hS, cV, hT, eq, hU, er, es, cW, aO, R, cX, hV, bv int32
	var bw, hW, et, hX, hY, an, hZ, eu, ev, bx, by, aP, h0, ew, h1, h2 int32
	var h3, h4, ex, aQ, h5, h6, h7, ey, h8, aR, bz, aS, aT, h9, ia, ib int32
	var ez, bA, bB, S, T, U, V, ic, id, ie, W, ig, eA, cY, cZ, ih int32
	var eB, ii, ij, ik, il, im, in, io, eC, ip, iq, ir, is, it, iu, iv int32
	var eD, iw, ix, ao, c0, iy, eE, iz, iA, iB, iC, iD, iE, iF, iG, eF int32
	var iH, iI, iJ, iK, iL, iM, iN, bC, bD, bE, bF, bG, X, iO, eG, c1 int32
	var iP, eH, eI, eJ, iQ, eK, eL, eM, eN, bH, eO, Y, Z, bI, x, iR int32
	var iS, bJ, eP, iT, iU, iV, iW, aa, bK, iX, ap, bL, iY, bM, iZ, i0 int32
	var i1, c2, i2, eQ, eR, eS, bN, bO, i3, i4, i5, eT, bP, i6, eU, i7 int32
	var eV, bQ, aU, bR, aV, bS, i8, i9, ja, eW, eX, K, ab, eY, aq, ar int32
	var eZ, jb, aW, aX, jc, bT, jd, je, jf, L, jg, jh, e0, ji, e1, e2 int32
	var c3, jj, e3, jk, jl, jm, jn, jo, jp, jq, e4, jr, js, jt, ju, jv int32
	var jw, jx, e5, jy, jz, as, c4, jA, e6, jB, jC, jD, jE, jF, jG, jH int32
	var jI, e7, jJ, jK, jL, jM, jN, jO, jP, bU, c5, jQ, jR, e8, e9, bV int32
	var jS, jT, fa, jU, fb, fc, fd, at, fe, bW, c6, jV, ff, jW, fg, jX int32
	var aY, aZ, a0, a1, a2, jY, ac, jZ, j0, j1, j2, j3, C, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, bX, c7, c8, c9, da, db, fh, dc int32
	var dd, de, df, kf, kg, kh, ki, kj, kk, kl, fi, km, fj, ad, fk, kn int32
	var ko, dg, fl, fm, bY, kp, fn, kq, kr, fo, A, ks, kt, ku, kv, kw int32
	var kx, ky, kz, D, kA, kB, kC, fp, kD, au, kE, bZ, kF, fq, kG, kH int32
	var kI, fr, kJ, fs, ft, fu, dh, di, av, dj, a3, aw, ax, ay, kK, dk int32
	var dl, az, a4, fv, kL, fw, b0, b1, b2, kM, a5, b3, b4, b5, kN, fx int32
	var kO, kP, kQ, kR, fy, kS, fz, b6, b7, b8, b9, dm, kT, kU, kV, fA int32
	var fB, fC, fD, ca, cb, cc, cd, aA, ae, aB, aC, kW, kX, ce, a6, kY int32
	var fE, cf, cg, a7, ch, kZ, k0, k1, ci, k2, k3, k4, dn, k5, fF, cj int32
	var fG, fH, do, dp, k6, fI, k7, ck, fJ, k8, k9, fK, fL, fM, la, fN int32
	var lb, fO, lc, fP, fQ, dq, dr, ds, fR, ld, le, dt, du, cl, dv, dw int32
	var dx, fS, fT, fU, lf, lg, lh, li, lj, lk, G, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, cm, dy, fV, dz, dA, dB, dC, dD, dE, dF, lv int32
	var lw, lx, ly, lz, lA, lB, fW, lC, fX, af, fY, lD, lE, dG, fZ, f0 int32
	var cn, lF, f1, lG, lH, f2, E, lI, lJ, lK, lL, lM, lN, lO, lP, H int32
	var lQ, lR, lS, f3, lT, f4, lU, g, h, i, j, k, l, n, o, p int32
	var q, r, s, lV, lW, lX, lY, lZ, l2, B, l3, l4, l5 int32
	var l6, l7, f5, l8, f6, l9, ma, mb, mc, md, me, mf, co, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt int64
	_, _ = iz, jB
	w = 0
	f7 = m.G1
	if f7 == 2 {
		goto q
	}
	b = l0
	v = l1
	a8 = w
	dH = w
	dI = w
	a9 = w
	ba = w
	ag = w
	aD = w
	ah = w
	dJ = w
	cp = w
r:
	gp = m.G1
	if gp == 2 {
		goto s
	}
	f = w
t:
	gw = m.G1
	if gw == 0 {
		goto u
	}
	bc = dH
	c = dI
	e = dJ
v:
	gA = m.G1
	if bc != 0 {
		goto w
	}
	dL = 1
x:
	cq = 0
	gB = m.G1
	if base.B2i32(gB == cq)|base.B2i32(f == cq) != 0 {
		goto y
	}
	dM = cq
z:
	if dM != 0 {
		goto A
	}
B:
	gD = m.G1
	if gD == 0 {
		goto C
	}
	bd = bc
	t = cp
D:
	gF = m.G1
	if gF == 0 {
		goto E
	}
	ai = a8
	be = bd
	aE = a9
	bf = ba
F:
	gG = m.G1
	if gG == 0 {
		goto G
	}
	bg = aE
	cs = bf
H:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
J:
	gJ = m.G1
	if gJ == 0 {
		goto K
	}
	dR = bg
L:
	bh = dR
	ct = cs
f:
	gL = m.G1
	if gL == 0 {
		goto M
	}
	dT = bh
N:
	dU = ai
	dV = be
	dW = dT
	dX = ct
O:
	gM = m.G1
	if gM == 0 {
		goto P
	}
	bi = dU
	bj = dV
	N = dW
	bk = dX
Q:
	gO = m.G1
	if gO == 0 {
		goto R
	}
	cz = bi
	cA = bj
	cB = bk
	cC = ag
	bm = aD
	cD = ah
S:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	d3 = cz
U:
	z = d3
	cE = cA
	cF = cB
	cG = cC
	cH = bm
	cI = cD
g:
	gU = m.G1
	if gU == 0 {
		goto V
	}
	aH = z
	aI = cE
	aj = N
	ak = cF
	al = cG
	am = cH
	u = cI
W:
	gZ = m.G1
	if aI != 0 {
		goto X
	}
	d8 = 1
Y:
	if d8 != 0 {
		goto Z
	}
	bH = aH
	eO = aI
	Y = aj
	Z = ak
	bI = al
	x = am
aa:
	iR = m.G1
	iS = m.G1
	if iS != 0 {
		goto ab
	}
	bJ = base.B2i32(bH != 15)
ac:
	if bJ != 0 {
		goto ad
	}
	eP = 1
ae:
	if eP != 0 {
		goto af
	}
ag:
	iV = m.G1
	if iV == 0 {
		goto ah
	}
	aa = bH
	bK = bJ
ai:
	iX = m.G1
	if iX == 0 {
		goto aj
	}
	ap = bK
	bL = bI
ak:
	iY = m.G1
	if iY == 0 {
		goto al
	}
	bM = v
am:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 12) != 0 {
		goto an
	}
	c2 = bL
ao:
	i2 = m.G1
	if i2 == 0 {
		goto ap
	}
	eS = bM
aq:
	bN = eS
	bO = c2
ar:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 13) != 0 {
		goto as
	}
at:
	i5 = m.G1
	if i5 == 0 {
		ca = bN
		cb = aa
		cc = ap
		cd = Y
		aA = Z
		ae = bO
		aB = u
		aC = t
		goto b
	}
	eT = bN
	bP = bO
au:
	i6 = m.G1
	if i6 == 0 {
		goto av
	}
	bQ = eT
	aU = aa
	bR = ap
	aV = Y
	bS = Z
aw:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(f == 14) != 0 {
		goto ax
	}
ay:
	ja = m.G1
	if ja == 0 {
		goto az
	}
	K = bQ
	ab = aU
	eY = bR
	aq = aV
	ar = bS
	eZ = bP
aA:
	jb = m.G1
	if jb == 0 {
		goto aB
	}
	aW = eY
	aX = eZ
aC:
	jc = m.G1
	if jc == 0 {
		goto aD
	}
	bT = aW
aE:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(f == 15) != 0 {
		goto aF
	}
	L = aX
aG:
	jg = m.G1
	if jg == 0 {
		goto aH
	}
	c3 = bT
aI:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(f == 16) != 0 {
		goto aJ
	}
aK:
	jP = m.G1
	if jP == 0 {
		goto aL
	}
	bU = c3
	c5 = L
h:
	jQ = m.G1
	if jQ == 0 {
		goto aM
	}
	e9 = bU
	bV = c5
aN:
	jS = m.G1
	if jS != 0 {
		goto aO
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	fa = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	jU = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	fb = jT
	fc = fa
	fd = fa + jU
aP:
	at = fb
	fe = fc
	bW = bV
	c6 = fd
aQ:
	jV = m.G1
	if jV == 0 {
		goto aR
	}
	aY = fe
	aZ = c6
	a0 = ar
	a1 = u
	a2 = t
aS:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(f == 17) != 0 {
		goto aT
	}
	au = bW
aU:
	kE = m.G1
	if kE != 0 {
		goto aV
	}
	bZ = (K + 2) & 65535
aW:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 18) != 0 {
		goto aX
	}
aY:
	kH = m.G1
	if kH == 0 {
		goto aZ
	}
	ft = bZ
	fu = aY
a0:
	dh = ft
	di = at
	av = fu
	dj = aZ
	a3 = a0
	aw = au
	ax = a1
	ay = a2
i:
	kK = m.G1
	if kK == 0 {
		goto a1
	}
	a5 = dh
	b3 = di
	b4 = av
	b5 = dj
a2:
	kN = m.G1
	if a5 != 0 {
		goto a3
	}
	fx = 1
a4:
	if fx != 0 {
		goto a5
	}
a6:
	kR = m.G1
	if kR == 0 {
		goto a7
	}
	b6 = a5
	b7 = b3
	b8 = b4
	b9 = b5
	dm = a3
a8:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 20) != 0 {
		goto a9
	}
ba:
	kV = m.G1
	if kV == 0 {
		goto bb
	}
	fC = b6
	fD = b8
bc:
	ca = fC
	cb = b7
	cc = fD
	cd = b9
	aA = dm
	ae = aw
	aB = ax
	aC = ay
b:
	kW = m.G1
	if kW == 0 {
		goto bd
	}
	cf = ca
	cg = cb
	a7 = cc
	ch = cd
be:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 21) != 0 {
		goto bf
	}
bg:
	k1 = m.G1
	if k1 != 0 {
		goto bh
	}
	ci = c + 120
bi:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 22) != 0 {
		goto bj
	}
	dn = aB
bk:
	k5 = m.G1
	if k5 == 0 {
		goto bl
	}
	dt = b
	du = ci
	cl = cg
	dv = a7
	dw = ch
	dx = aA
	fS = x
	fT = e
	fU = aC
bm:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(f == 23) != 0 {
		goto bn
	}
	f4 = cl
bo:
	lU = m.G1
	if lU == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 48
	gb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	gd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+36))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(y)+44))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = gc
	v = gn
	a8 = gd
	dH = ge
	dI = gf
	a9 = gg
	ba = gh
	ag = gi
	aD = gj
	ah = gk
	dJ = gl
	cp = gm
	goto r
a:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = s
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = r
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 48
	m.StepsLeft = d
	return 0
s:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	f = gv
	goto t
u:
	gx = m.G0
	bb = gx - 160
	m.G0 = bb
	gy = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(bb)+128)) = gy
	dK = b + 184
	l6 = *(*int64)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(bb)+120)) = l6
	gz = *(*int32)(unsafe.Add(a, uint32(b+196)))
	bc = base.B2i32(gz != 15)
	c = bb
	e = dK
	goto v
w:
	dL = gA
	goto x
y:
	dM = dL
	goto z
A:
	m.StepsLeft = d - 1
	Fn7722(m, b)
	a = m.M
	d = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		g = b
		h = v
		i = a8
		j = bc
		k = a9
		l = ba
		n = ag
		o = aD
		p = ah
		q = e
		r = cp
		s = 0
		goto a
	}
	goto B
C:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dN = gE - 32
	bd = base.B2i32(4294967293 < uint32(dN))
	t = dN
	goto D
E:
	if bd != 0 {
		dU = a8
		dV = bd
		dW = a9
		dX = ba
		goto O
	}
	dO = b + 96
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ai = b + 88
	be = dO
	aE = dP
	bf = base.B2i32(dP == 0)
	goto F
G:
	if bf != 0 {
		bh = aE
		ct = bf
		goto f
	}
	cr = aE & 63
	if cr != 0 {
		bh = aE
		ct = cr
		goto f
	}
	bg = b + 16
	cs = cr
	goto H
I:
	m.StepsLeft = d - 1
	Fn7716(m, bg, ai)
	a = m.M
	d = m.StepsLeft
	dQ = 1
	gI = m.G1
	if gI == dQ {
		g = b
		h = v
		i = ai
		j = be
		k = bg
		l = cs
		n = ag
		o = aD
		p = ah
		q = e
		r = t
		s = dQ
		goto a
	}
	goto J
K:
	gK = *(*int32)(unsafe.Add(a, uint32(b+96)))
	dR = gK
	goto L
M:
	dS = bh + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = dS
	l7 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = l7 << 1
	dT = dS
	goto N
P:
	dY = b + 312
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	gN = *(*int32)(unsafe.Add(a, uint32(b+288)))
	bi = dZ
	bj = dY
	N = gN
	bk = base.B2i32(dZ == 0)
	goto Q
R:
	if bk == 0 {
		goto bq
	}
	cu = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	gP = base.B2i32(P == 0)
	if P == 0 {
		cv = gP
		cw = bk
		cx = ag
		cy = ah
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(P+8)))
	bl = gQ - aF
	aG = P + aF
	O = (-12 - aG) & 3
	if uint32(bl) < uint32(O) {
		cv = O
		cw = aF
		cx = bl
		cy = aG
		goto c
	}
	d1 = base.B2i32(uint32(bl-O) < 32)
	if uint32(bl-O) < 32 {
		cv = O
		cw = aF
		cx = d1
		cy = aG
		goto c
	}
	d2 = O + aF + 32
	*(*int32)(unsafe.Add(a, uint32(P+8))) = d2
	z = aG + 12 + O
	cE = O
	cF = d2
	cG = d1
	cH = cu
	cI = aG
	goto g
bq:
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d0
	z = bi
	cE = bj
	cF = d0
	cG = ag
	cH = aD
	cI = ah
	goto g
c:
	cz = P
	cA = cv
	cB = cw
	cC = cx
	bm = cu
	cD = cy
	goto S
T:
	m.StepsLeft = d - 1
	gS = Fn7533(m, bm, 32, 4)
	a = m.M
	d = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		g = b
		h = v
		i = cz
		j = cA
		k = N
		l = cB
		n = cC
		o = bm
		p = cD
		q = e
		r = t
		s = 2
		goto a
	}
	d3 = gS
	goto U
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(b+296)))
	d5 = 0
	if N == d5 {
		goto br
	}
	gV = *(*int32)(unsafe.Add(a, uint32(N+8)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(N+29))))
	gX = *(*int32)(unsafe.Add(a, uint32(N+12)))
	cJ = gV + 1
	cK = gW
	cL = gX
bs:
	f5 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int64)(unsafe.Add(a, uint32(z)+21)) = f5
	gY = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+30)) = uint16(gY)
	*(*uint8)(unsafe.Add(a, uint32(z)+29)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(b+288))) = z
	d6 = b + 196
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aH = d7
	aI = base.B2i32(d7 != 18)
	aj = d6
	ak = cJ
	al = cL
	am = d5
	u = cK
	goto W
br:
	cJ = 1
	cK = 0
	cL = d4
	goto bs
X:
	d8 = gZ
	goto Y
Z:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 3) != 0 {
		goto bt
	}
bu:
	g2 = m.G1
	if g2 == 0 {
		goto bv
	}
	bn = aI
bw:
	g5 = m.G1
	if g5 == 0 {
		goto bx
	}
	bo = aH
	bp = bn
	bq = aj
by:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 4) != 0 {
		goto bz
	}
bA:
	g9 = m.G1
	if g9 == 0 {
		goto bB
	}
	aJ = bo
	br = bp
	aK = bq
	aL = ak
	aM = al
	bs = am
bC:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(f == 5) != 0 {
		goto bD
	}
	cV = bs
bE:
	hT = m.G1
	if hT == 0 {
		goto bF
	}
	er = aJ
	es = br
	cW = aK
	aO = aL
	R = aM
	cX = cV
bG:
	hV = m.G1
	if hV == 0 {
		goto bH
	}
	bv = er
	bw = es
bI:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(f == 6) != 0 {
		goto bJ
	}
	an = cX
bK:
	hZ = m.G1
	if hZ == 0 {
		goto bL
	}
	bx = bv
	by = bw
	aP = cW
bM:
	h0 = m.G1
	if by != 0 {
		goto bN
	}
	ew = 1
bO:
	if ew != 0 {
		goto bP
	}
	aQ = bx
bQ:
	h5 = m.G1
	if h5 == 0 {
		goto bR
	}
	aR = aQ
	bz = by
	aS = aP
	aT = aO
bS:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(f == 8) != 0 {
		goto bT
	}
bU:
	ib = m.G1
	if ib == 0 {
		goto bV
	}
	bA = aR
	bB = bz
	S = aS
	T = aT
	U = R
	V = an
j:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 9) != 0 {
		goto bW
	}
bX:
	ie = m.G1
	if ie == 0 {
		goto bY
	}
	cY = bA
	cZ = bB
bZ:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 10) != 0 {
		goto b0
	}
b1:
	iN = m.G1
	if iN == 0 {
		goto b2
	}
	bC = cY
	bD = cZ
	bE = S
	bF = T
	bG = U
	X = V
d:
	iO = m.G1
	if iO != 0 {
		goto b3
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b+192)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	iP = *(*int32)(unsafe.Add(a, uint32(X+8)))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = eG - (c1 + iP)
	eH = X + 36
	eI = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int64)(unsafe.Add(a, uint32(eH))) = base.I64_extend_i32_u(eG-eI)<<32 | base.I64_extend_i32_u(eI-c1)
	eJ = b + 196
	iQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = eJ
	eL = c1
	eM = eH
	eN = iQ
b4:
	bH = eN
	eO = eK
	Y = eL
	Z = eM
	bI = bG
	x = X
	goto aa
bt:
	m.StepsLeft = d - 1
	Fn7722(m, b)
	a = m.M
	d = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		g = b
		h = v
		i = aH
		j = aI
		k = aj
		l = ak
		n = al
		o = am
		p = u
		q = e
		r = t
		s = 3
		goto a
	}
	goto bu
bv:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g3
	l8 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = l8
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bn = base.B2i32(g4 != 18)
	goto bw
bx:
	if bn != 0 {
		er = aH
		es = bn
		cW = aj
		aO = ak
		R = al
		cX = am
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = g6
	bp = b + 156
	bq = c + 96
	goto by
bz:
	m.StepsLeft = d - 1
	Fn7608(m, bp, bo, bq)
	a = m.M
	d = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = b
		h = v
		i = bo
		j = bp
		k = bq
		l = ak
		n = al
		o = am
		p = u
		q = e
		r = t
		s = 4
		goto a
	}
	goto bA
bB:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	cM = ea - eb
	ec = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ec != 0 {
		goto b5
	}
	ee = d9 - eb
b6:
	ef = b + 28
	hd = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = hd + 1
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ee - cM
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d9 - ea
	f6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f6
	he = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f6
	l9 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = mb
	aJ = he
	br = c + 88
	aK = c + 80
	aL = eg
	aM = c + 72
	bs = c - -64
	goto bC
b5:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ed = *(*int32)(unsafe.Add(a, uint32(ha+ec<<2-4)))
	hb = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	hc = *(*int32)(unsafe.Add(a, uint32(ed+8)))
	ee = hb + hc
	goto b6
bD:
	aN = 0
	hg = m.G1
	if hg == 2 {
		goto b7
	}
	bt = aJ
	cN = aL
	cO = br
	cP = aN
	cQ = aK
	cR = aM
	cS = bs
	eh = aN
	cT = aN
b8:
	hu = m.G1
	if hu == 2 {
		goto b9
	}
	ei = aN
ca:
	hB = m.G1
	if hB == 0 {
		goto cb
	}
	Q = eh
	ek = aN
cc:
	hC = m.G1
	if hC == 0 {
		goto cd
	}
ce:
	hE = m.G1
	en = 0
	if base.B2i32(hE == en)|base.B2i32(ei == en) != 0 {
		goto cf
	}
	eo = Q
cg:
	F = eo
ch:
	hH = m.G1
	if hH == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hS = m.G1
	if hS == 1 {
		g = b
		h = v
		i = aJ
		j = br
		k = aK
		l = aL
		n = aM
		o = bs
		p = u
		q = e
		r = t
		s = 5
		goto a
	}
	cV = ep
	goto bE
b7:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 36
	hk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(I)))
	hm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	hr = *(*int32)(unsafe.Add(a, uint32(I)+28))
	hs = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ht = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bt = hl
	cN = ht
	cO = hn
	cP = ho
	cQ = hp
	cR = hq
	cS = hr
	eh = hs
	cT = hm
	goto b8
cj:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = cS
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = Q
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 36
	ep = 0
	goto k
b9:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	ei = hA
	goto ca
cb:
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	Q = ej
	ek = base.B2i32(ej == 0)
	goto cc
cd:
	if ek != 0 {
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	el = hD - cU
	em = Q + cU
	bu = (-12 - em) & 3
	if uint32(el) < uint32(bu) {
		goto l
	}
	if !(uint32(el-bu) < 44) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = bu + cU + 44
		F = bu + (em + 12)
		goto ch
	}
l:
	goto ce
cf:
	m.StepsLeft = d - 1
	hF = Fn7533(m, bt, 44, 4)
	a = m.M
	d = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto cj
	}
	eo = hF
	goto cg
ci:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cN
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(cT)
	hI = 16
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(hI)
	mc = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(F)+36)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = md
	me = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = mf
	ep = F
	goto k
bF:
	eq = b + 481
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(hU)
	bA = aJ
	bB = eq
	S = aK
	T = aL
	U = aM
	V = cV
	goto j
bH:
	bv = (v + 1) & 65535
	bw = c + 104
	goto bI
bJ:
	et = 1
	m.StepsLeft = d - 1
	hX = Fn7864(m, b, et, bw, 0, bv)
	a = m.M
	d = m.StepsLeft
	hY = m.G1
	if hY == et {
		g = b
		h = v
		i = bv
		j = bw
		k = cW
		l = aO
		n = R
		o = cX
		p = u
		q = e
		r = t
		s = 6
		goto a
	}
	an = hX
	goto bK
bL:
	eu = b + 196
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bx = ev
	by = base.B2i32(ev != 15)
	aP = eu
	goto bM
bN:
	ew = h0
	goto bO
bP:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 7) != 0 {
		goto ck
	}
cl:
	h3 = m.G1
	if h3 != 0 {
		goto cm
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ex = h4
cn:
	aQ = ex
	goto bQ
ck:
	m.StepsLeft = d - 1
	Fn7722(m, b)
	a = m.M
	d = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		g = b
		h = v
		i = bx
		j = by
		k = aP
		l = aO
		n = R
		o = an
		p = u
		q = e
		r = t
		s = 7
		goto a
	}
	goto cl
cm:
	ex = bx
	goto cn
bR:
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(h6)
	h7 = base.B2i32(aQ == 18)
	if aQ == 18 {
		bA = aQ
		bB = h7
		S = aP
		T = aO
		U = R
		V = an
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b+192)))
	h8 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aR = ey
	bz = b + 4
	aS = b + 276
	aT = ey - h8
	goto bS
bT:
	m.StepsLeft = d - 1
	Fn7578(m, bz, aS, aT, 0, 36)
	a = m.M
	d = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = b
		h = v
		i = aR
		j = bz
		k = aS
		l = aT
		n = R
		o = an
		p = u
		q = e
		r = t
		s = 8
		goto a
	}
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	ez = b + 188
	*(*int32)(unsafe.Add(a, uint32(ez))) = aR
	bC = aR
	bD = ez
	bE = aS
	bF = aT
	bG = R
	X = an
	goto d
bW:
	m.StepsLeft = d - 1
	Fn7722(m, b)
	a = m.M
	d = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = b
		h = v
		i = bA
		j = bB
		k = S
		l = T
		n = U
		o = V
		p = u
		q = e
		r = t
		s = 9
		goto a
	}
	goto bX
bY:
	W = *(*int32)(unsafe.Add(a, uint32(b+184)))
	ig = base.B2i32(uint32(W-17) < 2)
	if uint32(W-17) < 2 {
		bC = W
		bD = ig
		bE = S
		bF = T
		bG = U
		X = V
		goto d
	}
	eA = base.B2i32(W == 0)
	if W == 0 {
		bC = W
		bD = eA
		bE = S
		bF = T
		bG = U
		X = V
		goto d
	}
	cY = W
	cZ = eA
	goto bZ
b0:
	eB = 0
	ii = m.G1
	if ii == 2 {
		goto co
	}
	eC = eB
cp:
	ip = m.G1
	if ip == 2 {
		goto cq
	}
	eD = eB
cr:
	iw = m.G1
	if iw == 0 {
		goto cs
	}
	c0 = eC
ct:
	iy = m.G1
	eE = 0
	if base.B2i32(iy == eE)|base.B2i32(eD == eE) != 0 {
		goto cu
	}
cv:
	iB = m.G1
	if iB == 0 {
		goto cw
	}
cx:
	iM = m.G1
	if iM == 1 {
		g = b
		h = v
		i = cY
		j = cZ
		k = S
		l = T
		n = U
		o = V
		p = u
		q = e
		r = t
		s = 10
		goto a
	}
	goto b1
co:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	eC = io
	goto cp
cy:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	eF = 4
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + eF
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = c0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + eF
	goto cx
cq:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	eD = iv
	goto cr
cs:
	ix = m.G0
	ao = ix - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 2950
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 16792998
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(ao))) = 16922439
	c0 = ao
	goto ct
cu:
	m.StepsLeft = d - 1
	iz = Fn8169(m, 18622928, 16974679, c0)
	a = m.M
	d = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cy
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	eK = bD
	eL = bE
	eM = bF
	eN = bC
	goto b4
ab:
	bJ = eO
	goto ac
ad:
	eP = iR
	goto ae
af:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 11) != 0 {
		goto cz
	}
cA:
	goto ag
cz:
	m.StepsLeft = d - 1
	Fn7722(m, b)
	a = m.M
	d = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		g = b
		h = v
		i = bH
		j = bJ
		k = Y
		l = Z
		n = bI
		o = x
		p = u
		q = e
		r = t
		s = 11
		goto a
	}
	goto cA
ah:
	iW = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aa = iW
	bK = base.B2i32(uint32(t) < 4294967294)
	goto ai
aj:
	if bK != 0 {
		K = v
		ab = aa
		eY = bK
		aq = Y
		ar = Z
		eZ = bI
		goto aA
	}
	ap = base.B2i32(aa == 2)
	bL = 0
	goto ak
al:
	if ap != 0 {
		bN = v
		bO = bL
		goto ar
	}
	bM = (v + 1) & 65535
	goto am
an:
	m.StepsLeft = d - 1
	i0 = Fn7723(m, b, 2, bM)
	a = m.M
	d = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		g = b
		h = bM
		i = aa
		j = ap
		k = Y
		l = Z
		n = bL
		o = x
		p = u
		q = e
		r = t
		s = 12
		goto a
	}
	c2 = i0
	goto ao
ap:
	eQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	eR = base.B2i32(eQ != 2)
	if eQ != 2 {
		eT = eR
		bP = c2
		goto au
	}
	eS = eR
	goto aq
as:
	m.StepsLeft = d - 1
	Fn7722(m, b)
	a = m.M
	d = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		g = b
		h = bN
		i = aa
		j = ap
		k = Y
		l = Z
		n = bO
		o = x
		p = u
		q = e
		r = t
		s = 13
		goto a
	}
	goto at
av:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	i7 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bQ = b + 4
	aU = eV - eU
	bR = b + 276
	aV = eU - i7
	bS = eV
	goto aw
ax:
	m.StepsLeft = d - 1
	Fn7578(m, bQ, bR, aV, aU, 37)
	a = m.M
	d = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = b
		h = bQ
		i = aU
		j = bR
		k = aV
		l = bS
		n = bP
		o = x
		p = u
		q = e
		r = t
		s = 14
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	eW = b + 188
	eX = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	ca = eW
	cb = aU
	cc = eX
	cd = aV
	aA = bS
	ae = bP
	aB = u
	aC = t
	goto b
aB:
	aW = ab - 7
	aX = 0
	goto aC
aD:
	switch aW {
	case 0, 2:
		dh = K
		di = ab
		av = aW
		dj = aq
		a3 = ar
		aw = aX
		ax = u
		ay = t
		goto i
	default:
	case 3, 5:
		bU = aW
		c5 = aX
		goto h
	}
	bT = (K + 1) & 65535
	goto aE
aF:
	m.StepsLeft = d - 1
	je = Fn7723(m, b, 3, bT)
	a = m.M
	d = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		g = b
		h = K
		i = ab
		j = bT
		k = aq
		l = ar
		n = aX
		o = x
		p = u
		q = e
		r = t
		s = 15
		goto a
	}
	L = je
	goto aG
aH:
	jh = *(*int32)(unsafe.Add(a, uint32(b+196)))
	e0 = jh - 10
	switch e0 {
	case 0, 2:
	default:
		dh = K
		di = ab
		av = e0
		dj = aq
		a3 = ar
		aw = L
		ax = u
		ay = t
		goto i
	}
	ji = base.B2i32(L == 0)
	if L == 0 {
		bU = ji
		c5 = L
		goto h
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	e2 = base.B2i32(e1 == 141)
	if e1 == 141 {
		e9 = e2
		bV = L
		goto aN
	}
	c3 = e2
	goto aI
aJ:
	e3 = 0
	jk = m.G1
	if jk == 2 {
		goto cB
	}
	e4 = e3
cC:
	jr = m.G1
	if jr == 2 {
		goto cD
	}
	e5 = e3
cE:
	jy = m.G1
	if jy == 0 {
		goto cF
	}
	c4 = e4
cG:
	jA = m.G1
	e6 = 0
	if base.B2i32(jA == e6)|base.B2i32(e5 == e6) != 0 {
		goto cH
	}
cI:
	jD = m.G1
	if jD == 0 {
		goto cJ
	}
cK:
	jO = m.G1
	if jO == 1 {
		g = b
		h = K
		i = ab
		j = c3
		k = aq
		l = ar
		n = L
		o = x
		p = u
		q = e
		r = t
		s = 16
		goto a
	}
	goto aK
cB:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	e4 = jq
	goto cC
cL:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = 0
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	e7 = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + e7
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = c4
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + e7
	goto cK
cD:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	e5 = jx
	goto cE
cF:
	jz = m.G0
	as = jz - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 15614
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 16839057
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(as))) = 16940887
	c4 = as
	goto cG
cH:
	m.StepsLeft = d - 1
	jB = Fn8169(m, 18622928, 16974679, c4)
	a = m.M
	d = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto cL
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	e8 = 0
	at = jR
	fe = bU
	bW = e8
	c6 = e8
	goto aQ
aO:
	fb = ab
	fc = e9
	fd = aq
	goto aP
aR:
	ff = b + 28
	jW = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = jW + 1
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	co = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = co
	jX = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = co
	mg = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mg
	aY = fg
	aZ = jX
	a0 = c + 56
	a1 = c + 48
	a2 = c + 40
	goto aS
aT:
	ac = 0
	jZ = m.G1
	if jZ == 2 {
		goto cM
	}
	bX = aZ
	c7 = aY
	c8 = a0
	c9 = a1
	da = bW
	db = a2
	fh = ac
	dc = ac
	dd = ac
	de = ac
	df = ac
cN:
	kf = m.G1
	if kf == 2 {
		goto cO
	}
	fi = ac
cP:
	km = m.G1
	if km == 0 {
		goto cQ
	}
	ad = fh
	fk = ac
cR:
	kn = m.G1
	if kn == 0 {
		goto cS
	}
cT:
	kp = m.G1
	fn = 0
	if base.B2i32(kp == fn)|base.B2i32(fi == fn) != 0 {
		goto cU
	}
	fo = ad
cV:
	A = fo
cW:
	ks = m.G1
	if ks == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kD = m.G1
	if kD == 1 {
		g = b
		h = K
		i = at
		j = aY
		k = aZ
		l = a0
		n = bW
		o = x
		p = a1
		q = e
		r = a2
		s = 17
		goto a
	}
	au = fp
	goto aU
cM:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 44
	j3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(C)))
	j5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	j9 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ka = *(*int32)(unsafe.Add(a, uint32(C)+28))
	kb = *(*int32)(unsafe.Add(a, uint32(C)+32))
	kc = *(*int32)(unsafe.Add(a, uint32(C)+36))
	kd = *(*int32)(unsafe.Add(a, uint32(C)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bX = j4
	c7 = ke
	c8 = j6
	c9 = j7
	da = j8
	db = kc
	fh = kd
	dc = kb
	dd = ka
	de = j9
	df = j5
	goto cN
cY:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = 0
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = de
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = dd
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dc
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = db
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ad
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 44
	fp = 0
	goto m
cO:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	fi = kl
	goto cP
cQ:
	fj = *(*int32)(unsafe.Add(a, uint32(bX)))
	ad = fj
	fk = base.B2i32(fj == 0)
	goto cR
cS:
	if fk != 0 {
		goto n
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	fl = ko - dg
	fm = ad + dg
	bY = (-12 - fm) & 3
	if uint32(fl) < uint32(bY) {
		goto n
	}
	if !(uint32(fl-bY) < 48) {
		*(*int32)(unsafe.Add(a, uint32(ad+8))) = bY + dg + 48
		A = bY + (fm + 12)
		goto cW
	}
n:
	goto cT
cU:
	m.StepsLeft = d - 1
	kq = Fn7533(m, bX, 48, 4)
	a = m.M
	d = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto cY
	}
	fo = kq
	goto cV
cX:
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = dd
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = de
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c7
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(df)
	kt = 11
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(kt)
	mh = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = mj
	fp = A
	goto m
aV:
	bZ = K
	goto aW
aX:
	fq = 0
	m.StepsLeft = d - 1
	Fn7850(m, b, fq, fq, au, 3, bZ)
	a = m.M
	d = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		g = b
		h = bZ
		i = at
		j = aY
		k = aZ
		l = a0
		n = au
		o = x
		p = a1
		q = e
		r = a2
		s = 18
		goto a
	}
	goto aY
aZ:
	kI = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = at - kI
	fr = au + 12
	kJ = *(*int32)(unsafe.Add(a, uint32(b+204)))
	fs = kJ - at
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	ft = fr
	fu = fs
	goto a0
a1:
	dk = b + 96
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl == 0 {
		b0 = dl
		b1 = av
		b2 = dk
		goto e
	}
	az = dl - 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = az
	a4 = b + 88
	mk = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = int64(uint64(mk) >> 1)
	if az == 0 {
		b0 = az
		b1 = av
		b2 = a4
		goto e
	}
	if az&63 != 0 {
		b0 = az
		b1 = av
		b2 = a4
		goto e
	}
	fv = int32(uint32(az) >> 3)
	kL = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fw = fv + kL - 8
	ml = *(*int64)(unsafe.Add(a, uint32(fw)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = ml
	b0 = fv
	b1 = fw
	b2 = a4
e:
	kM = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a5 = base.B2i32(kM != 9)
	b3 = b0
	b4 = b1
	b5 = b2
	goto a2
a3:
	fx = kN
	goto a4
a5:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(f == 19) != 0 {
		goto cZ
	}
c0:
	kQ = m.G1
	if kQ == 0 {
		ca = a5
		cb = b3
		cc = b4
		cd = b5
		aA = a3
		ae = aw
		aB = ax
		aC = ay
		goto b
	}
	goto a6
cZ:
	m.StepsLeft = d - 1
	Fn7722(m, b)
	a = m.M
	d = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		g = b
		h = a5
		i = b3
		j = b4
		k = b5
		l = a3
		n = aw
		o = x
		p = ax
		q = e
		r = ay
		s = 19
		goto a
	}
	goto c0
a7:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kS = *(*int32)(unsafe.Add(a, uint32(b+172)))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b6 = b + 4
	b7 = fz - fy
	b8 = b + 276
	b9 = fy - kS
	dm = fz
	goto a8
a9:
	m.StepsLeft = d - 1
	Fn7578(m, b6, b8, b9, b7, 38)
	a = m.M
	d = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = b
		h = b6
		i = b7
		j = b8
		k = b9
		l = dm
		n = aw
		o = x
		p = ax
		q = e
		r = ay
		s = 20
		goto a
	}
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	fA = b + 188
	fB = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	fC = fA
	fD = fB
	goto bc
bd:
	kX = *(*int32)(unsafe.Add(a, uint32(b+288)))
	ce = kX
c1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if a6 != 0 {
		goto c2
	}
	fE = ce
c3:
	cf = c + 136
	cg = fE
	a7 = base.B2i32(a6 == 0)
	ch = a6
	goto be
c2:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(ce+30))))
	if kY != 1 {
		ce = a6
		goto c1
	}
	fE = a6
	goto c3
bf:
	m.StepsLeft = d - 1
	Fn7725(m, b, cf, a7)
	a = m.M
	d = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = b
		h = cf
		i = cg
		j = a7
		k = ch
		l = aA
		n = ae
		o = x
		p = aB
		q = e
		r = aC
		s = 21
		goto a
	}
	goto bg
bh:
	ci = cf
	goto bi
bj:
	m.StepsLeft = d - 1
	k3 = Fn7866(m, b, x, ci, e)
	a = m.M
	d = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = b
		h = ci
		i = cg
		j = a7
		k = ch
		l = aA
		n = ae
		o = x
		p = aB
		q = e
		r = aC
		s = 22
		goto a
	}
	dn = k3
	goto bk
bl:
	fF = b + 288
	cj = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = cj + 4
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	do = b + 296
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if uint32(fH) < uint32(dp) {
		goto c4
	}
	fM = fH
c5:
	*(*int32)(unsafe.Add(a, uint32(do))) = fM
	la = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = la
	fN = b + 312
	lb = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = lb
	*(*int32)(unsafe.Add(a, uint32(fN))) = cj
	fO = b + 28
	lc = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = lc + 1
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(b+192)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fQ - dq
	dr = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ds = dq - dr
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ds
	fR = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fQ - fR
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fR - dr
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ds
	ld = *(*int32)(unsafe.Add(a, uint32(b)))
	le = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = le - dq
	mm = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mp
	dt = ld
	du = c + 32
	cl = c + 16
	dv = c + 24
	dw = fP
	dx = c + 8
	fS = dr
	fT = ds
	fU = do
	goto bm
c4:
	k6 = *(*int32)(unsafe.Add(a, uint32(b+292)))
	fI = 24
	k7 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	ck = k6 + dp*fI - fI
	fJ = dp
c6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	k9 = *(*int32)(unsafe.Add(a, uint32(ck+20)))
	*(*int32)(unsafe.Add(a, uint32(k7+k8<<2))) = k9
	fK = *(*int32)(unsafe.Add(a, uint32(fG)))
	fL = fJ - 1
	if uint32(fK) < uint32(fL) {
		ck = ck - 24
		fJ = fL
		goto c6
	}
	fM = fK
	goto c5
bn:
	lg = m.G1
	if lg == 2 {
		goto c7
	}
	cm = dt
	dy = dw
	fV = w
	dz = du
	dA = dv
	dB = dn
	dC = ae
	dD = cl
	dE = dx
	dF = w
c8:
	lv = m.G1
	if lv == 2 {
		goto c9
	}
	fW = w
da:
	lC = m.G1
	if lC == 0 {
		goto db
	}
	af = fV
	fY = w
dc:
	lD = m.G1
	if lD == 0 {
		goto dd
	}
de:
	lF = m.G1
	f1 = 0
	if base.B2i32(lF == f1)|base.B2i32(fW == f1) != 0 {
		goto df
	}
	f2 = af
dg:
	E = f2
dh:
	lI = m.G1
	if lI == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lT = m.G1
	if lT == 1 {
		g = dt
		h = du
		i = cl
		j = dv
		k = dw
		l = dx
		n = ae
		o = fS
		p = dn
		q = fT
		r = fU
		s = 23
		goto a
	}
	f4 = f3
	goto bo
c7:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 40
	lk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(G)))
	lm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(G)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(G)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(G)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(G)+24))
	lr = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ls = *(*int32)(unsafe.Add(a, uint32(G)+32))
	lt = *(*int32)(unsafe.Add(a, uint32(G)+36))
	lu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = ll
	dy = lu
	fV = lt
	dz = ln
	dA = lo
	dB = lp
	dC = lq
	dD = lr
	dE = ls
	dF = lm
	goto c8
dj:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = dC
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = dD
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dE
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = af
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 40
	f3 = 0
	goto o
c9:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	fW = lB
	goto da
db:
	fX = *(*int32)(unsafe.Add(a, uint32(cm)))
	af = fX
	fY = base.B2i32(fX == 0)
	goto dc
dd:
	if fY != 0 {
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(af+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(af+8)))
	fZ = lE - dG
	f0 = af + dG
	cn = (-12 - f0) & 3
	if uint32(fZ) < uint32(cn) {
		goto p
	}
	if !(uint32(fZ-cn) < 48) {
		*(*int32)(unsafe.Add(a, uint32(af+8))) = cn + dG + 48
		E = cn + (f0 + 12)
		goto dh
	}
p:
	goto de
df:
	m.StepsLeft = d - 1
	lG = Fn7533(m, cm, 48, 4)
	a = m.M
	d = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dj
	}
	f2 = lG
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = dC
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = dB
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dy
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(dF)
	lJ = 14
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(lJ)
	mq = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = mt
	f3 = E
	goto o
bp:
	m.G0 = c + 160
	m.StepsLeft = d
	return f4
}
func Fn7798(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, gN, gO, gP, gQ, gR, B, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, e, ay, eE, eF, eG, ab, eH, ac, ad, ae, af, v int32
	var w, g5, g6, g7, g8, g9, ha, hb, f, hc, hd, eI, eJ, eK, ag, b int32
	var V, Q, he, hf, eL, hg, eM, eN, hh, eO, eP, hi, eQ, eR, hj, eS int32
	var eT, eU, aS, bp, bq, az, br, aT, aU, aV, aW, hk, eV, da, hl, hm int32
	var hn, ho, hp, R, hq, hr, hs, ht, hu, hv, hw, hx, hy, bs, db, dc int32
	var dd, de, df, dg, dh, eW, hz, hA, hB, hC, hD, hE, hF, eX, hG, eY int32
	var ah, eZ, hH, hI, di, e0, e1, bt, hJ, e2, hK, hL, e3, L, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, S, hU, hV, hW, e4, hX, aX, hY, e5, e6 int32
	var dj, hZ, bu, bv, dk, e7, e8, dl, dm, dn, do, h0, e9, h1, h2, aY int32
	var bw, fa, fb, fc, fd, dp, dq, ai, h3, dr, fe, h4, ds, h5, dt, aj int32
	var aZ, ak, h6, h7, h8, h9, ff, ia, a0, W, bx, al, ib, du, fg, by int32
	var dv, ic, id, ie, fh, ig, fi, ih, fj, fk, fl, a1, N, bz, ii, a2 int32
	var ij, fm, ik, il, im, in, fn, io, bA, bB, bC, bD, ip, iq, ir, fo int32
	var fp, fq, fr, fs, ft, is, it, fu, iu, iv, fv, fw, iw, ix, K, iy int32
	var iz, fx, am, dw, iA, iB, iC, bE, iD, iE, iF, fy, iG, C, fz, iH int32
	var fA, fB, fC, dx, fD, iI, bF, bG, bH, bI, bJ, bK, dy, iJ, iK, iL int32
	var iM, iN, iO, X, iP, iQ, iR, iS, iT, iU, iV, iW, dz, fE, dA, bL int32
	var dB, dC, dD, dE, iX, iY, iZ, i0, i1, i2, i3, fF, i4, fG, an, fH int32
	var i5, i6, dF, fI, fJ, bM, i7, fK, i8, i9, fL, T, ja, jb, jc, jd int32
	var je, jf, jg, jh, Y, ji, jj, jk, fM, jl, dG, jm, d, fN, bN, dH int32
	var dI, dJ, dK, dL, E, F, jn, fO, dM, jo, jp, jq, fP, jr, fQ, fR int32
	var js, y, O, G, H, x, I, J, jt, ju, jv, jw, jx, jy, dN, jz int32
	var dO, jA, jB, jC, fS, jD, fT, fU, bO, fV, jE, fW, jF, jG, a3, ao int32
	var aA, bP, aB, aC, bQ, jH, jI, fX, jJ, bR, bS, bT, jK, jL, jM, jN int32
	var jO, jP, bU, jQ, jR, jS, jT, bV, dP, dQ, dR, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, fY, fZ, j2, j3, f0, j4, j5, j6, j7, j8, j9, ka, bW int32
	var kb, kc, kd, f1, ke, dS, kf, f2, a4, bX, bY, bZ, kg, b0, kh, b1 int32
	var ki, kj, kk, kl, km, aD, kn, ko, kp, kq, kr, ks, b2, dT, dU, dV int32
	var f3, dW, kt, ku, kv, kw, kx, ky, kz, f4, kA, f5, ap, f6, kB, kC int32
	var dX, f7, f8, b3, kD, f9, kE, kF, ga, aq, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, aE, kO, kP, kQ, gb, kR, dY, kS, b4, aF, a5, a6, a7, a8 int32
	var a9, ba, bb, kT, kU, kV, kW, kX, dZ, kY, b5, aG, bc, bd, be, bf int32
	var bg, bh, bi, kZ, k0, k1, k2, k3, d0, k4, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, k5, k6, k7, cf, d1, d2, d3, d4, d5, d6, d7, d8, k8 int32
	var gc, gd, ge, cg, ch, gf, gg, d9, ea, eb, ec, k9, la, ci, cj, ck int32
	var lb, lc, ld, gh, gi, gj, cl, cm, cn, co, cp, cq, le, lf, lg, gk int32
	var lh, gl, li, cr, bj, bk, lj, bl, lk, ll, lm, ln, lo, aH, lp, lq int32
	var lr, ls, lt, lu, cs, ed, ee, ef, gm, eg, lv, lw, lx, ly, lz, lA int32
	var lB, gn, lC, gp, ar, gq, lD, lE, eh, gr, gs, ct, lF, gt, lG, lH int32
	var gu, as, lI, lJ, lK, lL, lM, lN, lO, lP, aI, lQ, lR, lS, gv, lT int32
	var ei, lU, bm, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, lV, lW int32
	var lX, ej, lY, bn, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, lZ int32
	var l2, at, gw, gx, gy, gz, ek, el, em, en, eo, ep, eq, l3, er, l4 int32
	var l5, cQ, cR, es, cS, cT, l6, l7, l8, aJ, cU, cV, bo, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, l9, ma, mb, mc, md, gA, U, Z, P, z, aK int32
	var aL, au, aM, aN, aO, aP, aQ, aR, me, gB, mf, gC, mg, et, mh, mi int32
	var mj, eu, ev, ew, ex, mk, c4, ml, mm, mn, mo, mp, av, mq, mr, ms int32
	var mt, mu, mv, mw, ey, gD, c5, ez, eA, eB, eC, mx, my, mz, mA, mB int32
	var mC, mD, gE, mE, gF, aw, gG, mF, mG, eD, gH, gI, c6, mH, gJ, mI int32
	var mJ, gK, aa, mK, mL, mM, mN, mO, mP, mQ, mR, ax, mS, mT, mU, gL int32
	var mV, gM, c7, c8, mW, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, mX, mY, mZ, m0, m1, m2, D, m3, m4, m5 int32
	var c9, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int64
	var nl, nm, nn, no, np, nq, nr int64
	A = 0
	gN = m.G1
	if gN == 2 {
		goto s
	}
	e = l0
	ay = l1
	eE = A
	eF = A
	eG = A
	ab = A
	eH = A
	ac = A
	ad = A
	ae = A
	af = A
	v = A
	w = A
t:
	g5 = m.G1
	if g5 == 2 {
		goto u
	}
	f = A
v:
	hc = m.G1
	if hc == 0 {
		goto w
	}
	ag = eE
	b = eF
	V = eG
	Q = eH
x:
	he = m.G1
	if he == 0 {
		goto y
	}
	aS = ay
	bp = ag
	bq = V
	az = ab
	br = Q
	aT = ac
	aU = ad
	aV = ae
	aW = af
z:
	hk = m.G1
	eV = 0
	if base.B2i32(hk == eV)|base.B2i32(f == eV) != 0 {
		goto A
	}
	aX = bp
B:
	hY = m.G1
	if hY == 0 {
		goto C
	}
	dl = aS
	dm = bq
	dn = az
	do = br
D:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	h2 = m.G1
	if h2 == 0 {
		c7 = aX
		c8 = b
		goto d
	}
	aY = dl
	bw = aX
	fa = dm
	fb = dn
	fc = do
	fd = aT
	dp = aU
	dq = aV
	ai = aW
G:
	h3 = m.G1
	if h3 == 0 {
		goto H
	}
	dt = fa
	aj = fb
	aZ = fc
	ak = fd
I:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	h8 = m.G1
	if h8 == 0 {
		goto L
	}
	a0 = bw
	W = dt
	bx = dp
	al = dq
M:
	ib = m.G1
	if ib == 0 {
		goto N
	}
	by = aY
	dv = bx
O:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	fh = aZ
Q:
	ig = m.G1
	if ig == 0 {
		goto R
	}
	fj = by
	fk = a0
S:
	fl = fj
	a1 = fk
	N = fh
	bz = dv
T:
	ii = m.G1
	if ii == 0 {
		goto U
	}
	a2 = fl
V:
	ij = m.G1
	if a2 != 0 {
		goto W
	}
	fm = 1
X:
	if fm != 0 {
		goto Y
	}
Z:
	in = m.G1
	if in == 0 {
		goto aa
	}
	bA = a2
	bB = a1
	bC = aj
	bD = ak
ab:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	ir = m.G1
	if ir == 0 {
		goto ae
	}
	fp = bA
af:
	fq = fp
	fr = bB
	fs = bC
	ft = bD
ag:
	is = m.G1
	if is == 0 {
		goto ah
	}
	bF = e
	bG = fq
	bH = fr
	bI = W
	bJ = fs
	bK = ft
	dy = bz
ai:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	dG = bH
ak:
	jm = m.G1
	if jm == 0 {
		c7 = dG
		c8 = b
		goto d
	}
	d = bF
	fN = bG
	bN = dG
	dH = bI
	dI = bJ
	dJ = N
	dK = bK
	dL = dy
	E = al
	F = ai
al:
	jn = m.G1
	if jn == 0 {
		goto am
	}
	dM = fN
an:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
ap:
	jq = m.G1
	if jq == 0 {
		goto aq
	}
	y = dM
	O = bN
	G = dH
	H = dI
	x = dJ
	I = dK
	J = dL
ar:
	jt = m.G1
	if jt == 0 {
		goto as
	}
at:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
av:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	dN = O
ax:
	jz = m.G1
	if jz == 0 {
		U = d
		Z = y
		P = dN
		z = b
		aK = G
		aL = H
		au = x
		aM = I
		aN = J
		aO = E
		aP = F
		aQ = v
		aR = w
		goto c
	}
	dO = dN
ay:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	jC = m.G1
	if jC == 0 {
		goto aB
	}
	a3 = dO
	ao = G
	aA = H
	bP = I
	aB = J
	aC = E
	bQ = F
aC:
	jH = m.G1
	if jH == 0 {
		goto aD
	}
	bR = bQ
	bS = v
	bT = w
aE:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(f == 11) != 0 {
		goto aF
	}
	dS = bP
aG:
	kf = m.G1
	if kf == 0 {
		goto aH
	}
aI:
	f2 = a3
	a4 = dS
	bX = bR
	bY = bS
	bZ = bT
aJ:
	kg = m.G1
	if kg == 0 {
		goto aK
	}
	b0 = f2
aL:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
	dY = b0
aN:
	kS = m.G1
	if kS == 0 {
		U = d
		Z = y
		P = dY
		z = b
		aK = ao
		aL = aA
		au = x
		aM = a4
		aN = aB
		aO = aC
		aP = bX
		aQ = bY
		aR = bZ
		goto c
	}
	b4 = dY
	aF = ao
	a5 = aA
	a6 = a4
	a7 = aB
	a8 = aC
	a9 = bX
	ba = bY
	bb = bZ
aO:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 13) != 0 {
		goto aP
	}
aQ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
	dZ = b4
aS:
	kY = m.G1
	if kY == 0 {
		U = d
		Z = y
		P = dZ
		z = b
		aK = aF
		aL = a5
		au = x
		aM = a6
		aN = a7
		aO = a8
		aP = a9
		aQ = ba
		aR = bb
		goto c
	}
	b5 = dZ
	aG = aF
	bc = a5
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
aT:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 15) != 0 {
		goto aU
	}
aV:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 16) != 0 {
		goto aW
	}
	d0 = b5
aX:
	k4 = m.G1
	if k4 == 0 {
		U = d
		Z = y
		P = d0
		z = b
		aK = aG
		aL = bc
		au = x
		aM = bd
		aN = be
		aO = bf
		aP = bg
		aQ = bh
		aR = bi
		goto c
	}
	b6 = d0
	b7 = aG
	b8 = bc
	b9 = bd
	ca = be
	cb = bf
	cc = bg
	cd = bh
	ce = bi
aY:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(f == 17) != 0 {
		goto aZ
	}
a0:
	k7 = m.G1
	if k7 == 0 {
		gh = b6
		gi = b7
		gj = b8
		cl = b9
		cm = ca
		cn = cb
		co = cc
		cp = cd
		cq = ce
		goto a1
	}
	cf = b6
	d1 = b7
	d2 = b8
	d3 = b9
	d4 = ca
	d5 = cb
	d6 = cc
	d7 = cd
	d8 = ce
a2:
	k8 = m.G1
	if k8 == 0 {
		goto a3
	}
	gd = cf
a4:
	ge = gd
	cg = d1
	ch = d2
	gf = d3
	gg = d4
	d9 = d5
	ea = d6
	eb = d7
	ec = d8
a5:
	k9 = m.G1
	if k9 == 0 {
		goto a6
	}
	ci = ge
	cj = gf
	ck = gg
a7:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f == 18) != 0 {
		goto a8
	}
a9:
	ld = m.G1
	if ld == 0 {
		goto ba
	}
bb:
	gh = ci
	gi = cg
	gj = ch
	cl = cj
	cm = ck
	cn = d9
	co = ea
	cp = eb
	cq = ec
a1:
	le = m.G1
	if le == 0 {
		goto bc
	}
	cr = gh
	bj = gi
	bk = gj
bd:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 19) != 0 {
		goto be
	}
	ei = cr
bf:
	lU = m.G1
	if lU == 0 {
		U = d
		Z = y
		P = ei
		z = b
		aK = bj
		aL = bk
		au = x
		aM = cl
		aN = cm
		aO = cn
		aP = co
		aQ = cp
		aR = cq
		goto c
	}
	bm = d
	cu = y
	cv = ei
	cw = bj
	cx = bk
	cy = x
	cz = cl
	cA = cm
	cB = cn
	cC = co
	cD = cp
	cE = cq
bg:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(f == 20) != 0 {
		goto bh
	}
	ej = cu
bi:
	lY = m.G1
	if lY == 0 {
		at = bm
		gw = ej
		gx = cv
		gy = cw
		gz = cx
		ek = cy
		el = cz
		em = cA
		en = cB
		eo = cC
		ep = cD
		eq = cE
		goto bj
	}
	bn = bm
	cF = ej
	cG = cv
	cH = cw
	cI = cx
	cJ = cy
	cK = cz
	cL = cA
	cM = cB
	cN = cC
	cO = cD
	cP = cE
f:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(f == 21) != 0 {
		goto bk
	}
bl:
	at = bn
	gw = cF
	gx = cG
	gy = cH
	gz = cI
	ek = cJ
	el = cK
	em = cL
	en = cM
	eo = cN
	ep = cO
	eq = cP
bj:
	l3 = m.G1
	if l3 == 0 {
		goto bm
	}
	cQ = at
	cR = gw
	es = gx
	cS = gy
	cT = gz
bn:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(f == 22) != 0 {
		goto bo
	}
bp:
	l8 = m.G1
	if l8 == 0 {
		goto bq
	}
	aJ = cQ
	cU = cR
	cV = es
	bo = cS
	cW = cT
	cX = ek
	cY = el
	cZ = em
	c0 = en
	c1 = eo
	c2 = ep
	c3 = eq
br:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(f == 23) != 0 {
		goto bs
	}
bt:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(f == 24) != 0 {
		goto bu
	}
	gA = cV
bv:
	U = aJ
	Z = cU
	P = gA
	z = b
	aK = bo
	aL = cW
	au = cX
	aM = cY
	aN = cZ
	aO = c0
	aP = c1
	aQ = c2
	aR = c3
c:
	me = m.G1
	if me == 0 {
		goto bw
	}
	eu = U
	ev = Z
	ew = aK
	ex = aL
bx:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 25) != 0 {
		goto by
	}
	gM = P
bz:
	c7 = gM
	c8 = z
d:
	mW = m.G1
	if mW == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 52
	gR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(B)))
	gT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(B)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+44))
	g3 = *(*int32)(unsafe.Add(a, uint32(B)+48))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = gS
	ay = g4
	eE = gT
	eF = gU
	eG = gV
	ab = gW
	eH = gX
	ac = gY
	ad = gZ
	ae = g0
	af = g1
	v = g3
	w = g2
	goto t
a:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = u
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 52
	m.StepsLeft = c
	return 0
u:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	f = hb
	goto v
w:
	hd = m.G0
	eI = hd - 128
	m.G0 = eI
	eJ = e + 196
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ag = eJ
	b = eI
	V = eK - 52
	Q = eK
	goto x
y:
	switch V {
	case 0:
		aY = ay
		bw = ag
		fa = V
		fb = ab
		fc = Q
		fd = ac
		dp = ad
		dq = ae
		ai = af
		goto G
	case 1:
		d = e
		fN = ay
		bN = ag
		dH = V
		dI = ab
		dJ = Q
		dK = ac
		dL = ad
		E = ae
		F = af
		goto al
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		bn = e
		cF = ay
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	case 16:
		bm = e
		cu = ay
		cv = ag
		cw = V
		cx = ab
		cy = Q
		cz = ac
		cA = ad
		cB = ae
		cC = af
		cD = v
		cE = w
		goto bg
	default:
	}
	hf = base.B2i32(Q != 154)
	if Q != 154 {
		bn = e
		cF = hf
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	}
	eL = e + 28
	hg = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = 1
	eN = hg + eM
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN
	hh = *(*int32)(unsafe.Add(a, uint32(e+204)))
	eO = *(*int32)(unsafe.Add(a, uint32(e+200)))
	eP = hh - eO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eP
	hi = *(*int32)(unsafe.Add(a, uint32(e+172)))
	eQ = eO - hi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eQ
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e+477))))
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	eS = e + 416
	m8 = *(*int64)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(b))) = m8
	if eR == eM {
		goto bB
	}
	eT = 0
bC:
	if eR == 255 {
		goto bD
	}
	eU = eT
bE:
	aS = 0
	bp = eU
	bq = hj
	az = eS
	br = eN
	aT = b + 32
	aU = b + 24
	aV = b + 16
	aW = b + 8
	goto z
bB:
	eT = 18
	goto bC
bD:
	eU = 32
	goto bE
A:
	da = 0
	hl = m.G1
	if hl == 2 {
		goto bF
	}
	bs = bq
	db = br
	dc = bp
	dd = aT
	de = aU
	df = aV
	dg = aW
	dh = b
	eW = da
bG:
	hz = m.G1
	if hz == 2 {
		goto bH
	}
	eX = da
bI:
	hG = m.G1
	if hG == 0 {
		goto bJ
	}
	ah = eW
	eZ = da
bK:
	hH = m.G1
	if hH == 0 {
		goto bL
	}
bM:
	hJ = m.G1
	e2 = 0
	if base.B2i32(hJ == e2)|base.B2i32(eX == e2) != 0 {
		goto bN
	}
	e3 = ah
bO:
	L = e3
bP:
	hM = m.G1
	if hM == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hX = m.G1
	if hX == 1 {
		g = e
		h = aS
		i = bp
		j = b
		k = bq
		l = az
		n = br
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = 0
		goto a
	}
	aX = e4
	goto B
bF:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 36
	hp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(R)))
	hr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bs = hq
	db = hy
	dc = hr
	dd = hs
	de = ht
	df = hu
	dg = hv
	dh = hw
	eW = hx
	goto bG
bR:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = df
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ah
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 36
	e4 = 0
	goto g
bH:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	eX = hF
	goto bI
bJ:
	eY = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = eY
	eZ = base.B2i32(eY == 0)
	goto bK
bL:
	if eZ != 0 {
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	di = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	e0 = hI - di
	e1 = ah + di
	bt = (-12 - e1) & 3
	if uint32(e0) < uint32(bt) {
		goto h
	}
	if !(uint32(e0-bt) < 48) {
		*(*int32)(unsafe.Add(a, uint32(ah+8))) = bt + di + 48
		L = bt + (e1 + 12)
		goto bP
	}
h:
	goto bM
bN:
	m.StepsLeft = c - 1
	hK = Fn7533(m, bs, 48, 4)
	a = m.M
	c = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto bR
	}
	e3 = hK
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(dc)
	hN = 142
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(hN)
	m9 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = nd
	e4 = L
	goto g
C:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(e+420))) = e5
	*(*int32)(unsafe.Add(a, uint32(az))) = 18029704
	e6 = *(*int32)(unsafe.Add(a, uint32(e+456)))
	if e6 == e5 {
		bu = aS
		bv = az
		goto e
	}
	if e6 == 18021520 {
		goto bS
	}
	dj = 18021532
	hZ = *(*int32)(unsafe.Add(a, uint32(e+336)))
	if dj != hZ {
		bu = aS
		bv = dj
		goto e
	}
	bu = 8
	bv = dj
e:
	dk = aX + 2
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	e8 = e7 | bu
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(e8)
	dl = e8
	dm = e7
	dn = bv
	do = dk
	goto D
bS:
	bu = 4
	bv = az
	goto e
E:
	m.StepsLeft = c - 1
	Fn7722(m, e)
	a = m.M
	c = m.StepsLeft
	e9 = 1
	h1 = m.G1
	if h1 == e9 {
		g = e
		h = dl
		i = aX
		j = b
		k = dm
		l = dn
		n = do
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = e9
		goto a
	}
	goto F
H:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(e+456))) = dr
	fe = e + 44
	h4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 1
	ds = e + 56
	h5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr
	dt = ds
	aj = h4
	aZ = dr
	ak = h5
	goto I
J:
	m.StepsLeft = c - 1
	Fn7722(m, e)
	a = m.M
	c = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		g = e
		h = aY
		i = bw
		j = b
		k = dt
		l = aj
		n = aZ
		o = ak
		p = dp
		q = dq
		r = ai
		s = v
		t = w
		u = 2
		goto a
	}
	goto K
L:
	h9 = *(*int32)(unsafe.Add(a, uint32(e+192)))
	ff = *(*int32)(unsafe.Add(a, uint32(bw)))
	ia = *(*int32)(unsafe.Add(a, uint32(e+188)))
	a0 = ff
	W = ia
	bx = base.B2i32(5 < uint32(ff))
	al = h9
	goto M
N:
	if bx == 0 {
		goto bT
	}
	fg = bx
bU:
	by = (aY + 1) & 65535
	dv = fg
	goto O
bT:
	du = int32(1) << (uint(a0) % 32) & 50
	if du != 0 {
		fl = aY
		a1 = a0
		N = aZ
		bz = du
		goto T
	}
	fg = du
	goto bU
P:
	m.StepsLeft = c - 1
	id = Fn7723(m, e, 14, by)
	a = m.M
	c = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = e
		h = by
		i = a0
		j = b
		k = W
		l = aj
		n = aZ
		o = ak
		p = dv
		q = al
		r = ai
		s = v
		t = w
		u = 3
		goto a
	}
	fh = id
	goto Q
R:
	fi = e + 196
	ih = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = fi
	fk = ih
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = aj
	*(*int32)(unsafe.Add(a, uint32(e+56))) = ak
	a2 = base.B2i32(a1 != 4)
	goto V
W:
	fm = ij
	goto X
Y:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(f == 4) != 0 {
		goto bV
	}
bW:
	im = m.G1
	if im == 0 {
		fq = a2
		fr = a1
		fs = aj
		ft = ak
		goto ag
	}
	goto Z
bV:
	m.StepsLeft = c - 1
	Fn7722(m, e)
	a = m.M
	c = m.StepsLeft
	il = m.G1
	if il == 1 {
		g = e
		h = a2
		i = a1
		j = b
		k = W
		l = aj
		n = N
		o = ak
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 4
		goto a
	}
	goto bW
aa:
	fn = *(*int32)(unsafe.Add(a, uint32(e+192)))
	io = *(*int32)(unsafe.Add(a, uint32(e+172)))
	bA = e + 4
	bB = fn
	bC = e + 276
	bD = fn - io
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn7578(m, bA, bC, bD, 0, 74)
	a = m.M
	c = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		g = e
		h = bA
		i = bB
		j = b
		k = W
		l = bC
		n = N
		o = bD
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 5
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e+184))) = 0
	fo = e + 188
	*(*int32)(unsafe.Add(a, uint32(fo))) = bB
	fp = fo
	goto af
ah:
	if N != 0 {
		goto bX
	}
bY:
	C = 0
b:
	fz = e + 28
	iH = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = iH + 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(e+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB - W
	fC = *(*int32)(unsafe.Add(a, uint32(e+172)))
	dx = W - fC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al - W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	fD = *(*int32)(unsafe.Add(a, uint32(e+188)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB - fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fD - fC
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	ne = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ng
	bF = iI
	bG = C
	bH = fA
	bI = b + 56
	bJ = b + 48
	bK = b + 40
	dy = dx
	goto ai
bZ:
	fu = N + 20
	iu = *(*int32)(unsafe.Add(a, uint32(fu)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	fv = 2
	fw = iv + fv
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	ix = iw & 65534
	*(*uint16)(unsafe.Add(a, uint32(fw))) = uint16(ix)
	K = 0
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(N+fv))))
	if iy&8 != 0 {
		C = K
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(fu)))
	fx = *(*int32)(unsafe.Add(a, uint32(iz)))
	if fx == 0 {
		C = K
		goto b
	}
	am = fx
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if dw != 11 {
		goto b1
	}
	iA = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if iA != 0 {
		C = K
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(am+32)))
	if iB != 0 {
		C = K
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(am+36)))
	if iC != 0 {
		C = K
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(am+24)))
	if bE == 0 {
		C = K
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	if iD != 1 {
		C = K
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bE+2))))
	if iE&8 != 0 {
		C = K
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	fy = *(*int32)(unsafe.Add(a, uint32(iF)))
	if fy != 0 {
		am = fy
		goto b0
	}
	C = K
	goto b
bX:
	it = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if it == 1 {
		goto bZ
	}
	goto bY
i:
	C = 4
	goto b
b2:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	if iG&16 == 0 {
		C = K
		goto b
	}
	goto i
b1:
	if dw == 86 {
		goto b2
	}
	if dw == 142 {
		goto i
	}
	C = K
	goto b
aj:
	iK = m.G1
	if iK == 2 {
		goto b3
	}
	dz = bK
	fE = A
	dA = bG
	bL = bF
	dB = bH
	dC = bI
	dD = bJ
	dE = N
b4:
	iX = m.G1
	if iX == 2 {
		goto b5
	}
	fF = A
b6:
	i4 = m.G1
	if i4 == 0 {
		goto b7
	}
	an = fE
	fH = A
b8:
	i5 = m.G1
	if i5 == 0 {
		goto b9
	}
ca:
	i7 = m.G1
	fK = 0
	if base.B2i32(i7 == fK)|base.B2i32(fF == fK) != 0 {
		goto cb
	}
	fL = an
cc:
	T = fL
cd:
	ja = m.G1
	if ja == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jl = m.G1
	if jl == 1 {
		g = bF
		h = bG
		i = bH
		j = b
		k = bI
		l = bJ
		n = N
		o = bK
		p = dy
		q = al
		r = ai
		s = v
		t = w
		u = 6
		goto a
	}
	dG = fM
	goto ak
b3:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 32
	iO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(X)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(X)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(X)+28))
	iV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(X)+24))
	dz = iW
	fE = iU
	dA = iQ
	bL = iP
	dB = iV
	dC = iR
	dD = iS
	dE = iT
	goto b4
cf:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = dz
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = an
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 32
	fM = 0
	goto j
b5:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	fF = i3
	goto b6
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(bL)))
	an = fG
	fH = base.B2i32(fG == 0)
	goto b8
b9:
	if fH != 0 {
		goto k
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fI = i6 - dF
	fJ = an + dF
	bM = (-12 - fJ) & 3
	if uint32(fI) < uint32(bM) {
		goto k
	}
	if !(uint32(fI-bM) < 36) {
		*(*int32)(unsafe.Add(a, uint32(an+8))) = bM + dF + 36
		T = bM + (fJ + 12)
		goto cd
	}
k:
	goto ca
cb:
	m.StepsLeft = c - 1
	i8 = Fn7533(m, bL, 36, 4)
	a = m.M
	c = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cf
	}
	fL = i8
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dB
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(dA)
	jb = 48
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(jb)
	nh = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(T)+28)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = nj
	fM = T
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 1
	fO = d + 456
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	dM = fO
	goto an
ao:
	m.StepsLeft = c - 1
	Fn7722(m, d)
	a = m.M
	c = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		g = d
		h = dM
		i = bN
		j = b
		k = dH
		l = dI
		n = dJ
		o = dK
		p = dL
		q = E
		r = F
		s = v
		t = w
		u = 7
		goto a
	}
	goto ap
aq:
	fP = d + 192
	jr = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	fR = d + 188
	js = *(*int32)(unsafe.Add(a, uint32(fR)))
	y = js
	O = fQ
	G = d + 184
	H = fR
	x = jr
	I = fP
	J = fQ - 26
	goto ar
as:
	switch J {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 41, 42, 44:
		ge = O
		cg = G
		ch = H
		gf = I
		gg = J
		d9 = E
		ea = F
		eb = v
		ec = w
		goto a5
	case 15:
		b5 = O
		aG = G
		bc = H
		bd = I
		be = J
		bf = E
		bg = F
		bh = v
		bi = w
		goto aT
	case 37:
		dO = O
		goto ay
	case 43:
		b6 = O
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = E
		cc = F
		cd = v
		ce = w
		goto aY
	case 45:
		b4 = O
		aF = G
		a5 = H
		a6 = I
		a7 = J
		a8 = E
		a9 = F
		ba = v
		bb = w
		goto aO
	default:
		cf = O
		d1 = G
		d2 = H
		d3 = I
		d4 = J
		d5 = E
		d6 = F
		d7 = v
		d8 = w
		goto a2
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn7722(m, d)
	a = m.M
	c = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 8
		goto a
	}
	goto av
aw:
	m.StepsLeft = c - 1
	jx = Fn7781(m, d, G)
	a = m.M
	c = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 9
		goto a
	}
	dN = jx
	goto ax
az:
	m.StepsLeft = c - 1
	Fn7722(m, d)
	a = m.M
	c = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = d
		h = y
		i = dO
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 10
		goto a
	}
	goto aA
aB:
	fS = d + 28
	jD = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = jD + 1
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fV = fU - bO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	jE = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO - jE
	fW = d + 32
	jF = *(*int32)(unsafe.Add(a, uint32(fW)))
	jG = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = bO
	ao = fU
	aA = jG
	bP = fV
	aB = fW
	aC = fT
	bQ = base.B2i32(jF != bO)
	goto aC
aD:
	if bQ != 0 {
		goto cg
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if jI == ao {
		fX = d + 40
		jJ = *(*int32)(unsafe.Add(a, uint32(fX)))
		f2 = fX
		a4 = jJ
		bX = bQ
		bY = v
		bZ = w
		goto aJ
	}
cg:
	bR = d + 40
	bS = d + 364
	bT = d + 4
	goto aE
aF:
	jL = m.G1
	if jL == 2 {
		goto ch
	}
	bV = bT
	dP = bS
	dQ = a3
	dR = bP
ci:
	jU = m.G1
	jV = m.G1
	if jV == 2 {
		goto cj
	}
	fY = 0
ck:
	if base.B2i32(jU == 0)|base.B2i32(fY == 0) != 0 {
		goto cl
	}
	f0 = bV
cm:
	j4 = m.G1
	if j4 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ke = m.G1
	if ke == 1 {
		g = d
		h = y
		i = a3
		j = b
		k = ao
		l = aA
		n = x
		o = bP
		p = aB
		q = aC
		r = bR
		s = bS
		t = bT
		u = 11
		goto a
	}
	dS = f1
	goto aG
ch:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 16
	jP = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	jR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = jQ
	dP = jR
	dQ = jS
	dR = jT
	goto ci
co:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = fZ
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dR
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	f1 = 0
	goto l
cj:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	fY = j1
	goto ck
cl:
	fZ = 0
	m.StepsLeft = c - 1
	j2 = Fn7572(m, bV, dP, dQ, dR, fZ)
	a = m.M
	c = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		goto co
	}
	f0 = j2
	goto cm
cn:
	f1 = f0
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dS
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ao
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3
	goto aI
aK:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nk
	b0 = b + 88
	goto aL
aM:
	b1 = 0
	ki = m.G1
	if ki == 2 {
		goto cp
	}
	b2 = aA
	dT = aC
	dU = b0
	dV = a4
	f3 = b1
	dW = b1
cq:
	kt = m.G1
	if kt == 2 {
		goto cr
	}
	f4 = b1
cs:
	kA = m.G1
	if kA == 0 {
		goto ct
	}
	ap = f3
	f6 = b1
cu:
	kB = m.G1
	if kB == 0 {
		goto cv
	}
cw:
	kD = m.G1
	f9 = 0
	if base.B2i32(kD == f9)|base.B2i32(f4 == f9) != 0 {
		goto cx
	}
	ga = ap
cy:
	aq = ga
cz:
	kG = m.G1
	if kG == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kR = m.G1
	if kR == 1 {
		g = d
		h = y
		i = b0
		j = b
		k = ao
		l = aA
		n = x
		o = a4
		p = aB
		q = aC
		r = bX
		s = bY
		t = bZ
		u = 12
		goto a
	}
	dY = gb
	goto aN
cp:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 24
	km = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	ks = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b2 = kn
	dT = ks
	dU = kp
	dV = kq
	f3 = kr
	dW = ko
	goto cq
cB:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = ap
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 24
	gb = 0
	goto m
cr:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	f4 = kz
	goto cs
ct:
	f5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ap = f5
	f6 = base.B2i32(f5 == 0)
	goto cu
cv:
	if f6 != 0 {
		goto n
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	f7 = kC - dX
	f8 = ap + dX
	b3 = (-12 - f8) & 3
	if uint32(f7) < uint32(b3) {
		goto n
	}
	if !(uint32(f7-b3) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ap+8))) = b3 + dX + 20
		aq = b3 + (f8 + 12)
		goto cz
	}
n:
	goto cw
cx:
	m.StepsLeft = c - 1
	kE = Fn7533(m, b2, 20, 4)
	a = m.M
	c = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto cB
	}
	ga = kE
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dT
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(dW)
	kH = 63
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(kH)
	nl = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = nl
	gb = aq
	goto m
aP:
	m.StepsLeft = c - 1
	Fn7722(m, d)
	a = m.M
	c = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 13
		goto a
	}
	goto aQ
aR:
	m.StepsLeft = c - 1
	kW = Fn7782(m, d, aF)
	a = m.M
	c = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 14
		goto a
	}
	dZ = kW
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn7722(m, d)
	a = m.M
	c = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 15
		goto a
	}
	goto aV
aW:
	m.StepsLeft = c - 1
	k2 = Fn7777(m, d, aG)
	a = m.M
	c = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 16
		goto a
	}
	d0 = k2
	goto aX
aZ:
	m.StepsLeft = c - 1
	Fn7722(m, d)
	a = m.M
	c = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		g = d
		h = y
		i = b6
		j = b
		k = b7
		l = b8
		n = x
		o = b9
		p = ca
		q = cb
		r = cc
		s = cd
		t = ce
		u = 17
		goto a
	}
	goto a0
a3:
	gc = base.B2i32(cf == 128)
	if cf == 128 {
		aJ = d
		cU = y
		cV = gc
		bo = d1
		cW = d2
		cX = x
		cY = d3
		cZ = d4
		c0 = d5
		c1 = d6
		c2 = d7
		c3 = d8
		goto br
	}
	gd = gc
	goto a4
a6:
	la = *(*int32)(unsafe.Add(a, uint32(d+172)))
	ci = d + 4
	cj = d + 276
	ck = x - la
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn7578(m, ci, cj, ck, 0, 75)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		g = d
		h = y
		i = ci
		j = b
		k = cg
		l = ch
		n = x
		o = cj
		p = ck
		q = d9
		r = ea
		s = eb
		t = ec
		u = 18
		goto a
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	*(*int32)(unsafe.Add(a, uint32(ch))) = x
	goto bb
bc:
	lf = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lg = *(*int32)(unsafe.Add(a, uint32(d+192)))
	gk = d + 28
	lh = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = lh + 1
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lg - lf
	li = *(*int32)(unsafe.Add(a, uint32(d)))
	nm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nm
	cr = li
	bj = b + 80
	bk = gl
	goto bd
be:
	bl = 0
	lk = m.G1
	if lk == 2 {
		goto cC
	}
	cs = cr
	ed = bk
	ee = bj
	ef = bl
	gm = bl
	eg = bl
cD:
	lv = m.G1
	if lv == 2 {
		goto cE
	}
	gn = bl
cF:
	lC = m.G1
	if lC == 0 {
		goto cG
	}
	ar = gm
	gq = bl
cH:
	lD = m.G1
	if lD == 0 {
		goto cI
	}
cJ:
	lF = m.G1
	gt = 0
	if base.B2i32(lF == gt)|base.B2i32(gn == gt) != 0 {
		goto cK
	}
	gu = ar
cL:
	as = gu
cM:
	lI = m.G1
	if lI == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lT = m.G1
	if lT == 1 {
		g = d
		h = y
		i = cr
		j = b
		k = bj
		l = bk
		n = x
		o = cl
		p = cm
		q = cn
		r = co
		s = cp
		t = cq
		u = 19
		goto a
	}
	ei = gv
	goto bf
cC:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 24
	lo = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(aH)))
	lq = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	lu = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cs = lp
	ed = lu
	ee = lr
	ef = ls
	gm = lt
	eg = lq
	goto cD
cO:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cs
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = ar
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 24
	gv = 0
	goto o
cE:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	gn = lB
	goto cF
cG:
	gp = *(*int32)(unsafe.Add(a, uint32(cs)))
	ar = gp
	gq = base.B2i32(gp == 0)
	goto cH
cI:
	if gq != 0 {
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	gr = lE - eh
	gs = ar + eh
	ct = (-12 - gs) & 3
	if uint32(gr) < uint32(ct) {
		goto p
	}
	if !(uint32(gr-ct) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ar+8))) = ct + eh + 20
		as = ct + (gs + 12)
		goto cM
	}
p:
	goto cJ
cK:
	m.StepsLeft = c - 1
	lG = Fn7533(m, cs, 20, 4)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto cO
	}
	gu = lG
	goto cL
cN:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ed
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(eg)
	lJ = 51
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(lJ)
	nn = *(*int64)(unsafe.Add(a, uint32(ee)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = nn
	gv = as
	goto o
bh:
	m.StepsLeft = c - 1
	lW = Fn7759(m, bm, cu, 0)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		g = bm
		h = cu
		i = cv
		j = b
		k = cw
		l = cx
		n = cy
		o = cz
		p = cA
		q = cB
		r = cC
		s = cD
		t = cE
		u = 20
		goto a
	}
	ej = lW
	goto bi
bk:
	m.StepsLeft = c - 1
	Fn7722(m, bn)
	a = m.M
	c = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		g = bn
		h = cF
		i = cG
		j = b
		k = cH
		l = cI
		n = cJ
		o = cK
		p = cL
		q = cM
		r = cN
		s = cO
		t = cP
		u = 21
		goto a
	}
	goto bl
bm:
	er = *(*int32)(unsafe.Add(a, uint32(at+188)))
	l4 = *(*int32)(unsafe.Add(a, uint32(at+172)))
	l5 = *(*int32)(unsafe.Add(a, uint32(at+192)))
	cQ = l5 - er
	cR = at + 4
	es = er
	cS = at + 276
	cT = er - l4
	goto bn
bo:
	m.StepsLeft = c - 1
	Fn7578(m, cR, cS, cT, cQ, 40)
	a = m.M
	c = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		g = cQ
		h = cR
		i = es
		j = b
		k = cS
		l = cT
		n = ek
		o = el
		p = em
		q = en
		r = eo
		s = ep
		t = eq
		u = 22
		goto a
	}
	goto bp
bq:
	c7 = 0
	c8 = b
	goto d
bs:
	m.StepsLeft = c - 1
	Fn7722(m, aJ)
	a = m.M
	c = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 23
		goto a
	}
	goto bt
bu:
	m.StepsLeft = c - 1
	mc = Fn7779(m, aJ, bo)
	a = m.M
	c = m.StepsLeft
	md = m.G1
	if md == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 24
		goto a
	}
	gA = mc
	goto bv
bw:
	gB = U + 28
	mf = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = mf + 1
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	*(*int32)(unsafe.Add(a, uint32(z)+116)) = au - Z
	mg = *(*int32)(unsafe.Add(a, uint32(U+172)))
	et = Z - mg
	*(*int32)(unsafe.Add(a, uint32(z)+112)) = et
	*(*int32)(unsafe.Add(a, uint32(z)+120)) = et
	mh = *(*int32)(unsafe.Add(a, uint32(P+12)))
	mi = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(z)+124)) = mh + mi - et
	mj = *(*int32)(unsafe.Add(a, uint32(U)))
	no = *(*int64)(unsafe.Add(a, uint32(z)+112))
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = no
	np = *(*int64)(unsafe.Add(a, uint32(z)+120))
	*(*int64)(unsafe.Add(a, uint32(z)+72)) = np
	eu = mj
	ev = z + 72
	ew = gC
	ex = z - -64
	goto bx
by:
	c4 = 0
	ml = m.G1
	if ml == 2 {
		goto cP
	}
	ey = P
	gD = c4
	c5 = eu
	ez = ew
	eA = ev
	eB = ex
	eC = c4
cQ:
	mx = m.G1
	if mx == 2 {
		goto cR
	}
	gE = c4
cS:
	mE = m.G1
	if mE == 0 {
		goto cT
	}
	aw = gD
	gG = c4
cU:
	mF = m.G1
	if mF == 0 {
		goto cV
	}
cW:
	mH = m.G1
	gJ = 0
	if base.B2i32(mH == gJ)|base.B2i32(gE == gJ) != 0 {
		goto cX
	}
	gK = aw
cY:
	aa = gK
cZ:
	mK = m.G1
	if mK == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mV = m.G1
	if mV == 1 {
		g = eu
		h = ev
		i = P
		j = z
		k = ew
		l = ex
		n = au
		o = aM
		p = aN
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 25
		goto a
	}
	gM = gL
	goto bz
cP:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 28
	mp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(av)))
	mr = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(av)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(av)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(av)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ey = mw
	gD = mu
	c5 = mq
	ez = mv
	eA = ms
	eB = mt
	eC = mr
	goto cQ
c1:
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = 0
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 4
	mR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eB
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ey
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = aw
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 28
	gL = 0
	goto q
cR:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	gE = mD
	goto cS
cT:
	gF = *(*int32)(unsafe.Add(a, uint32(c5)))
	aw = gF
	gG = base.B2i32(gF == 0)
	goto cU
cV:
	if gG != 0 {
		goto r
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	gH = mG - eD
	gI = aw + eD
	c6 = (-12 - gI) & 3
	if uint32(gH) < uint32(c6) {
		goto r
	}
	if !(uint32(gH-c6) < 28) {
		*(*int32)(unsafe.Add(a, uint32(aw+8))) = c6 + eD + 28
		aa = c6 + (gI + 12)
		goto cZ
	}
r:
	goto cW
cX:
	m.StepsLeft = c - 1
	mI = Fn7533(m, c5, 28, 4)
	a = m.M
	c = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		goto c1
	}
	gK = mI
	goto cY
c0:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = ey
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ez
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(eC)
	mL = 49
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(mL)
	nq = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = nr
	gL = aa
	goto q
bA:
	m.G0 = c8 + 128
	m.StepsLeft = c
	return c7
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var c, k, n, ae, af, ag, ah, ai, aj, a9, ba, bb, bc, bd, be, bf int32
	var r, bg, bh, b, ak, al, bi, am, an, ao, ap, aq, B, ar, bj, as int32
	var at, au, bk, av, aw, ax, s, t, u, v, p, C, D, bl, ay, az int32
	var E, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var w, F, G, H, I, J, K, L, aA, bA, bB, bC, bD, bE, bF, bG int32
	var aB, bH, aC, l, aD, bI, bJ, N, aE, aF, x, bK, aG, bL, bM, aH int32
	var e, bN, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX, aI, bY, o int32
	var bZ, O, P, Q, aJ, b0, aK, aL, aM, aN, R, y, S, b1, aO, b2 int32
	var b3, b4, T, U, b5, aP, b6, b7, b8, b9, ca, V, cb, cc, cd, z int32
	var q, A, ce, cf, cg, ch, ci, cj, ck, aQ, cl, cm, aR, cn, aS, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, W, cx, cy, cz, cA, cB, aT, cC int32
	var cD, X, Y, Z, aa, ab, ac, ad, cE, cF, cG, cH, cI, cJ, i, cK int32
	var cL, cM int32
	var aU, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	j = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	c = l0
	k = l1
	n = l2
	ae = j
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	r = j
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	s = k
	t = ae
	u = af
	v = ag
	p = ah
	C = ai
	D = aj
j:
	bl = m.G1
	ay = 0
	if base.B2i32(bl == ay)|base.B2i32(r == ay) != 0 {
		goto k
	}
	o = s
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	R = u
	y = v
	S = p
n:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	T = c
	U = n
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto s
	}
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = a0
	k = a8
	n = a1
	ae = a2
	af = a3
	ag = a4
	ah = a5
	ai = a6
	aj = a7
	goto f
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 36
	m.StepsLeft = d
	return 0
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	r = bf
	goto h
i:
	bh = m.G0
	b = bh - 80
	m.G0 = b
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 18029704
	al = c + 28
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bi + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ao = c + 196
	if k != 0 {
		goto v
	}
	ap = ao
w:
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an - aq
	B = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq - B
	ar = 0
	if k != 0 {
		goto x
	}
	at = ar
	au = ar
y:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if ao != 0 {
		goto z
	}
	aw = 0
	ax = ak
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	cN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	s = b + 32
	t = b
	u = b + 24
	v = b + 16
	p = b + 8
	C = am
	D = bk
	goto j
v:
	ap = k
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = bj - as
	au = as - B
	goto y
z:
	av = *(*int32)(unsafe.Add(a, uint32(c+200)))
	aw = an - av
	ax = av - B
	goto A
k:
	az = 2
	E = 0
	bm = m.G1
	if bm == az {
		goto B
	}
	w = D
	F = C
	G = az
	H = s
	I = u
	J = v
	K = p
	L = t
	aA = E
C:
	bA = m.G1
	if bA == 2 {
		goto D
	}
	aB = E
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	l = aA
	aD = E
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
I:
	bK = m.G1
	aG = 0
	if base.B2i32(bK == aG)|base.B2i32(aB == aG) != 0 {
		goto J
	}
	aH = l
K:
	e = aH
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bY = m.G1
	if bY == 1 {
		X = c
		Y = s
		Z = n
		aa = u
		ab = v
		ac = p
		ad = 0
		goto a
	}
	o = aI
	goto l
B:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 36
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	by = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = br
	F = bz
	G = bs
	H = bt
	I = bu
	J = bv
	K = bw
	L = bx
	aA = by
	goto C
N:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 36
	aI = 0
	goto b
D:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aB = bG
	goto E
F:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aC
	aD = base.B2i32(aC == 0)
	goto G
H:
	if aD != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aE = bJ - N
	aF = l + N
	x = (-12 - aF) & 3
	if uint32(aE) < uint32(x) {
		goto c
	}
	if !(uint32(aE-x) < 48) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = x + N + 48
		e = x + (aF + 12)
		goto L
	}
c:
	goto I
J:
	m.StepsLeft = d - 1
	bL = Fn7533(m, w, 48, 4)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto N
	}
	aH = bL
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(G)
	bO = 144
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bO)
	cR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cV
	aI = e
	goto b
m:
	O = *(*int32)(unsafe.Add(a, uint32(c+204)))
	P = *(*int32)(unsafe.Add(a, uint32(c+196)))
	if base.B2i32(P != 157)&base.B2i32(P != 27) == 0 {
		goto O
	}
	aL = P
	aM = O
	aN = p
P:
	if n != 0 {
		goto Q
	}
R:
	R = aL
	y = aM
	S = aN
	goto n
O:
	Q = O - 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	b0 = base.B2i32(aJ == 64)
	if aJ == 64 {
		goto S
	}
	aK = O
T:
	aL = Q
	aM = aK
	aN = b0
	goto P
S:
	aK = Q
	goto T
Q:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = n
	goto R
o:
	m.StepsLeft = d - 1
	Fn7722(m, c)
	a = m.M
	d = m.StepsLeft
	aO = 1
	b2 = m.G1
	if b2 == aO {
		X = c
		Y = o
		Z = n
		aa = R
		ab = y
		ac = S
		ad = aO
		goto a
	}
	goto p
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+188)))
	T = b4
	U = o + 40
	goto r
s:
	aP = 0
	b6 = m.G1
	if b6 == 2 {
		goto U
	}
	z = U
	q = T
	A = y
V:
	ce = m.G1
	if ce == 2 {
		goto W
	}
	aQ = aP
X:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto Y
	}
	aR = base.B2i32(uint32(q) <= uint32(A))
Z:
	if base.B2i32(cl == 0)&aR == 0 {
		goto aa
	}
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
d:
	cA = m.G1
	if cA == 1 {
		X = T
		Y = o
		Z = U
		aa = R
		ab = y
		ac = S
		ad = 2
		goto a
	}
	goto t
U:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	z = cb
	q = cc
	A = cd
	goto V
ad:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	goto d
W:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aQ = ck
	goto X
Y:
	aR = aP
	goto Z
aa:
	cn = m.G1
	aS = 0
	if base.B2i32(cn == aS)|base.B2i32(aQ == aS) != 0 {
		goto ae
	}
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	goto ab
ae:
	m.StepsLeft = d - 1
	Fn8100(m, 16873875, 16886133, 10, 16791759)
	a = m.M
	d = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ad
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A - q
	goto d
u:
	aT = o + 2
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	cD = cC | 16
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(cD)
	m.G0 = t + 80
	m.StepsLeft = d
	return o
}
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, ju, jv, jw, jx, jy, i, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, d, aA, fK, fL, d3, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, j3, j4, j5, j6, j7, j8, j9, l, ka, kb, gb, gc, gd int32
	var c, ge, gf, gg, gh, gi, gj, bs, bP, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, kc, gN, bc, aF, bQ, aG, bt, aH, aI, aJ, aK int32
	var aB, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var kd, cQ, b7, ke, cR, gO, cS, d4, kf, ae, X, af, Y, ag, ah, Z int32
	var ai, aj, ao, ap, aq, ar, as, at, d5, ak, b8, b9, bR, d6, d7, bu int32
	var bv, bw, kg, gP, kh, ki, kj, kk, kl, ca, al, am, km, gQ, kn, gR int32
	var ko, kp, kq, kr, ks, cT, kt, ku, kv, gS, gT, bx, kw, kx, ky, d8 int32
	var bS, kz, kA, kB, cU, kC, kD, kE, kF, kG, kH, cV, kI, kJ, kK, kL int32
	var cW, d9, ea, eb, kM, kN, kO, kP, kQ, kR, kS, kT, gU, gV, kU, kV int32
	var gW, kW, kX, kY, kZ, k0, k1, k2, cX, k3, k4, k5, gX, k6, ec, k7 int32
	var au, k8, k9, la, lb, ed, gY, lc, ee, ef, eg, ld, gZ, le, lf, eh int32
	var lg, g0, lh, g1, cY, ei, ej, cZ, li, lj, g2, by, g3, bd, lk, ll int32
	var ek, g4, g5, g6, el, em, a0, a1, lm, g7, ln, lo, lp, lq, lr, g8 int32
	var ls, lt, c0, cb, lu, lv, lw, lx, ly, lz, lA, g9, lB, lC, ha, lD int32
	var lE, hb, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, hc, lP, lQ, lR int32
	var hd, lS, c1, lT, lU, bT, lV, lW, he, hf, en, lX, lY, lZ, cc, l5 int32
	var hg, l6, l7, eo, l8, c2, l9, ma, mb, bU, mc, md, hh, hi, hj, me int32
	var mf, mg, mh, cd, ce, cf, cg, mi, c3, mj, mk, ml, mm, mn, be, mo int32
	var mp, mq, mr, ms, mt, mu, mv, c4, hk, ep, eq, er, es, et, eu, mw int32
	var mx, my, mz, mA, mB, mC, hl, mD, hm, bz, hn, mE, mF, ev, ho, hp int32
	var c5, mG, hq, mH, mI, hr, a2, mJ, mK, mL, mM, mN, mO, mP, mQ, bf int32
	var mR, mS, mT, hs, mU, ew, mV, ht, hu, hv, hw, hx, ex, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, mW, hU, c6, c7, c8, bV, hV, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, mX, ds, hW int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, mY, mZ, hX, ch, bA, ci, cj int32
	var hY, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, m0, eX, hZ, m1, h0, h1, eY, eZ, m2, m3, m4, h2 int32
	var dt, Q, g, bg, a3, a4, aC, e, f, n, h, aD, j, o, ad, aa int32
	var av, R, S, U, ay, ab, ac, V, W, m5, m6, bB, m7, m8, h3, m9 int32
	var na, nb, e0, nc, e1, nd, ne, nf, cD, bW, ng, nh, ni, bh, nj, nk int32
	var cE, nl, h4, nm, nn, no, h5, h6, np, nq, h7, h8, nr, h9, ia, ns int32
	var nt, nu, cF, du, cG, cH, cI, nv, dv, nw, nx, ny, nz, nA, bi, nB int32
	var nC, nD, nE, nF, nG, nH, nI, dw, e2, e3, e4, e5, e6, ib, e7, nJ int32
	var nK, nL, nM, nN, nO, nP, ic, nQ, id, bC, ie, nR, nS, e8, ig, ih int32
	var dx, nT, ii, nU, nV, ij, a5, nW, nX, nY, nZ, n0, n1, n2, n3, bj int32
	var n4, n5, n6, ik, n7, e9, n8, il, im, dy, aE, dz, in, n9, oa, ob int32
	var oc, od, ax, a6, an, aw, oe, of, og, oh, oi, az, oj, io, dA, bX int32
	var ok, ip, ol, om, on, oo, iq, fa, op, dB, oq, dC, or, os, ot, ou int32
	var ov, ir, ow, ox, dD, dE, oy, oz, oA, fb, is, it, dF, bk, dG, oB int32
	var oC, iu, fc, iv, oD, dH, bY, dI, bZ, b0, bl, bD, oE, dJ, oF, oG int32
	var oH, oI, oJ, bm, oK, oL, oM, oN, oO, oP, oQ, oR, dK, fd, fe, ff int32
	var fg, fh, fi, iw, oS, oT, oU, oV, oW, oX, oY, ix, oZ, iy, bE, iz int32
	var o0, o1, fj, iA, iB, dL, o2, iC, o3, o4, iD, a7, o5, o6, o7, o8 int32
	var o9, pa, pb, pc, bn, pd, pe, pf, iE, pg, a8, ph, iF, pi, cJ, fk int32
	var pj, iG, pk, pl, pm, iH, iI, pn, po, iJ, iK, pp, iL, iM, pq, pr int32
	var ps, cK, dM, cL, cM, cN, pt, dN, pu, pv, pw, px, py, bo, pz, pA int32
	var pB, pC, pD, pE, pF, pG, dO, fl, fm, fn, fo, fp, iN, fq, pH, pI int32
	var pJ, pK, pL, pM, pN, iO, pO, iP, bF, iQ, pP, pQ, fr, iR, iS, dP int32
	var pR, iT, pS, pT, iU, a9, pU, pV, pW, pX, pY, pZ, p0, p1, bp, p2 int32
	var p3, p4, iV, p5, fs, p6, iW, iX, iY, b1, b2, ft, bG, b3, bH, bI int32
	var bJ, bK, p7, iZ, p8, i0, dQ, dR, fu, p9, qa, qb, qc, qd, qe, i1 int32
	var i2, qf, dS, b4, dT, bL, qg, cO, qh, qi, qj, qk, ql, b5, qm, qn int32
	var qo, qp, qq, qr, dU, fv, fw, fx, i3, fy, qs, qt, qu, qv, qw, qx int32
	var qy, i4, qz, i5, bM, i6, qA, qB, fz, i7, i8, dV, qC, i9, qD, qE int32
	var ja, bN, qF, qG, qH, qI, qJ, qK, qL, qM, b6, qN, qO, qP, jb, qQ int32
	var ba, qR, jc, qS, cP, fA, qT, jd, qU, qV, qW, je, jf, qX, qY, jg int32
	var jh, qZ, ji, q0, fB, jj, q1, q2, q3, dW, fC, dX, dY, dZ, q4, d0 int32
	var q5, q6, q7, q8, q9, bq, ra, rb, rc, rd, re, rf, rg, rh, d1, fD int32
	var fE, fF, fG, fH, jk, fI, ri, rj, rk, rl, rm, rn, ro, jl, rp, jm int32
	var bO, jn, rq, rr, fJ, jo, jp, d2, rs, jq, rt, ru, jr, bb, rv, rw int32
	var rx, ry, rz, rA, rB, rC, br, rD, rE, rF, js, rG, jt, rH, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, rI, rJ, rK, rL, rM, rN, k, rO int32
	var rP, rQ int32
	var rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int64
	var r7, r8, r9, sa, sb, sc, sd, se int64
	T = 0
	ju = m.G1
	if ju == 2 {
		goto s
	}
	d = l0
	aA = l1
	fK = l2
	fL = l3
	d3 = l4
	fM = T
	fN = T
	fO = T
	fP = T
	fQ = T
	fR = T
	fS = T
	fT = T
	fU = T
	fV = T
	fW = T
	fX = T
	fY = T
	fZ = T
	f0 = T
	f1 = T
	f2 = T
	f3 = T
	f4 = T
	f5 = T
	f6 = T
	f7 = T
	f8 = T
	f9 = T
	ga = T
t:
	j3 = m.G1
	if j3 == 2 {
		goto u
	}
	l = T
v:
	ka = m.G1
	if ka == 0 {
		goto w
	}
	gd = d3
	c = fM
	ge = fR
	gf = fS
	gg = fT
	gh = fU
	gi = fW
	gj = fX
	bs = f0
	bP = f2
	gk = f3
	gl = f4
	gm = f5
x:
	gn = fK
	gp = fL
	gq = gd
	gr = fN
	gs = fO
	gt = fP
	gu = fQ
	gv = ge
	gw = gf
	gx = gg
	gy = gh
	gz = fV
	gA = gi
	gB = gj
	gC = fY
	gD = fZ
	gE = f1
	gF = gk
	gG = gl
	gH = gm
	gI = f6
	gJ = f7
	gK = f8
	gL = f9
	gM = ga
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = m.G1
	if kc != 0 {
		goto z
	}
	gN = 0
A:
	bc = gn
	aF = gp
	bQ = gq
	aG = gr
	bt = gN
	aH = gt
	aI = gu
	aJ = gv
	aK = gw
	aB = gx
	aL = gy
	aM = gz
	aN = gA
	aO = gB
	aP = gC
	aQ = gD
	aR = gE
	aS = gF
	aT = gG
	aU = gH
	aV = gI
	aW = gJ
	aX = gK
	aY = gL
	aZ = gM
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = m.G1
	if kd == 0 {
		goto B
	}
	cQ = bc
	b7 = bQ
C:
	ke = m.G1
	if ke == 0 {
		goto D
	}
	cS = cQ
	d4 = bt
E:
	kf = m.G1
	if kf == 0 {
		goto F
	}
	ae = aF
	X = d4
	af = aK
	Y = aB
	ag = aL
	ah = aN
	Z = aO
	ai = aP
	aj = aR
	ao = aU
	ap = aV
	aq = aW
	ar = aX
	as = aY
	at = aZ
G:
	d5 = cS
	ak = b7
	b8 = aG
	b9 = aH
	bR = aI
	d6 = aJ
	d7 = aM
	bu = aQ
	bv = aS
	bw = aT
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = m.G1
	gP = 0
	if base.B2i32(kg == gP)|base.B2i32(l == gP) != 0 {
		goto I
	}
J:
	ki = m.G1
	if ki == 0 {
		goto K
	}
	ca = d5
	al = d6
	am = d7
L:
	km = m.G1
	if ca != 0 {
		goto M
	}
	gQ = 1
N:
	if gQ != 0 {
		goto O
	}
P:
	kr = m.G1
	if kr == 0 {
		goto Q
	}
	cT = ca
R:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
T:
	kv = m.G1
	if kv != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = al
	gS = al
V:
	gT = cT
	bx = gS
W:
	kw = m.G1
	if kw == 0 {
		goto X
	}
	d8 = gT
	bS = b8
Y:
	kz = m.G1
	if kz == 0 {
		goto Z
	}
	cU = d8
aa:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(l == 3) != 0 {
		goto ab
	}
	ec = cU
ac:
	k7 = m.G1
	if k7 == 0 {
		goto ad
	}
ae:
	au = ec
af:
	k8 = m.G1
	if k8 == 0 {
		goto ag
	}
	ee = bS
	ef = bx
	eg = bR
ah:
	ld = m.G1
	if ld == 0 {
		goto ai
	}
	cY = ee
	ei = ef
	ej = eg
	cZ = bu
aj:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(l == 4) != 0 {
		goto ak
	}
al:
	g2 = cY
	by = ei
	g3 = ej
	bd = cZ
am:
	lk = m.G1
	if lk == 0 {
		goto an
	}
	el = g2
	em = g3
	a0 = bv
	a1 = bw
ao:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(l == 5) != 0 {
		goto ap
	}
	c1 = el
aq:
	lT = m.G1
	if lT == 0 {
		goto ar
	}
	bT = em
as:
	lV = m.G1
	if lV|bT == 0 {
		goto at
	}
	en = c1
au:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(l == 6) != 0 {
		goto av
	}
	cc = en
aw:
	l5 = m.G1
	if cc != 0 {
		goto ax
	}
	hg = 1
ay:
	if hg == 0 {
		eo = cc
		goto d
	}
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(l == 7) != 0 {
		goto az
	}
aA:
	eo = cc
d:
	l8 = m.G1
	if l8 != 0 {
		goto aB
	}
	c2 = c + 104
aC:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(l == 8) != 0 {
		goto aD
	}
	bU = au
aE:
	mc = m.G1
	if mc == 0 {
		goto aF
	}
	cd = c2
	ce = by
	cf = bT
	cg = al
aG:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(l == 9) != 0 {
		goto aH
	}
	ew = ak
aI:
	mV = m.G1
	if mV == 0 {
		goto aJ
	}
	hv = bU
aK:
	hw = hv
	hx = ae
	ex = ew
	hy = cd
	hz = X
	hA = ce
	hB = cf
	hC = cg
	hD = af
	hE = Y
	hF = ag
	hG = am
	hH = ah
	hI = Z
	hJ = ai
	hK = bd
	hL = aj
	hM = a0
	hN = a1
	hO = ao
	hP = ap
	hQ = aq
	hR = ar
	hS = as
	hT = at
aL:
	mW = m.G1
	if mW == 0 {
		goto aM
	}
	hU = hw
	c6 = hx
	c7 = ex
	c8 = hy
	bV = hz
	hV = hA
	c9 = hB
	da = hC
	db = hD
	dc = hE
	dd = hF
	de = hG
	df = hH
	dg = hI
	dh = hJ
	di = hK
	dj = hL
	dk = hM
	dl = hN
	dm = hO
	dn = hP
	do = hQ
	dp = hR
	dq = hS
	dr = hT
aN:
	mX = m.G1
	if mX == 0 {
		goto aO
	}
	ey = hU
	ez = c6
	eA = c7
	eB = c8
	eC = bV
	eD = hV
	eE = c9
	eF = da
	eG = db
	eH = dc
	eI = dd
	eJ = de
	eK = df
	eL = dg
	eM = dh
	eN = di
	eO = dj
	eP = dk
	eQ = dl
	eR = dm
	eS = dn
	eT = do
	eU = dp
	eV = dq
	eW = dr
aP:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(l == 10) != 0 {
		goto aQ
	}
aR:
	hX = ey
	ch = ez
	bA = eA
	ci = eB
	cj = eC
	hY = eD
	ck = eE
	cl = eF
	cm = eG
	cn = eH
	co = eI
	cp = eJ
	cq = eK
	cr = eL
	cs = eM
	ct = eN
	cu = eO
	cv = eP
	cw = eQ
	cx = eR
	cy = eS
	cz = eT
	cA = eU
	cB = eV
	cC = eW
aS:
	m0 = m.G1
	if m0 == 0 {
		goto aT
	}
	eY = hX
	eZ = hY
aU:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(l == 11) != 0 {
		goto aV
	}
	h2 = eY
aW:
	dt = h2
	Q = ch
	g = bA
	bg = ci
	a3 = cj
	a4 = eZ
	aC = ck
	e = cl
	f = cm
	n = cn
	h = co
	aD = cp
	j = cq
	o = cr
	ad = cs
	aa = ct
	av = cu
	R = cv
	S = cw
	U = cx
	ay = cy
	ab = cz
	ac = cA
	V = cB
	W = cC
c:
	m5 = m.G1
	if m5 == 0 {
		goto aX
	}
	bB = dt
aY:
	m7 = m.G1
	if m7 == 0 {
		goto aZ
	}
a0:
	m8 = m.G1
	if a4 != 0 {
		goto a1
	}
	h3 = 1
a2:
	if h3 != 0 {
		goto a3
	}
	e1 = bB
a4:
	nd = m.G1
	if nd == 0 {
		goto a5
	}
	cD = bg
	bW = a4
a6:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(l == 13) != 0 {
		goto a7
	}
	bh = e1
a8:
	nj = m.G1
	if nj == 0 {
		goto a9
	}
	cE = a3
ba:
	nl = m.G1
	if cE != 0 {
		goto bb
	}
	h4 = 1
bc:
	if h4 != 0 {
		goto bd
	}
	h6 = cE
be:
	np = m.G1
	if np == 0 {
		goto bf
	}
	cF = cD
	du = h6
	cG = bW
	cH = aC
	cI = aD
bg:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(l == 15) != 0 {
		goto bh
	}
	e9 = bh
bi:
	n8 = m.G1
	if n8 == 0 {
		bc = e9
		aF = Q
		bQ = g
		aG = cF
		bt = du
		aH = cG
		aI = cH
		aJ = e
		aK = f
		aB = n
		aL = h
		aM = cI
		aN = j
		aO = o
		aP = ad
		aQ = aa
		aR = av
		aS = R
		aT = S
		aU = U
		aV = ay
		aW = ab
		aX = ac
		aY = V
		aZ = W
		goto b
	}
	il = e9
	im = cF
	dy = du
	aE = cG
	dz = cH
	in = cI
bj:
	n9 = m.G1
	if n9 == 0 {
		goto bk
	}
	ax = il
	a6 = im
	an = in
	aw = ay
bl:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(l == 16) != 0 {
		goto bm
	}
bn:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(l == 17) != 0 {
		goto bo
	}
	az = av
bp:
	oj = m.G1
	if oj == 0 {
		goto bq
	}
	dA = dy
	bX = dz
br:
	ok = m.G1
	if bX != 0 {
		goto bs
	}
	ip = 1
bt:
	if ip != 0 {
		goto bu
	}
	fa = dA
bv:
	op = m.G1
	if op != 0 {
		goto bw
	}
	dB = base.B2i32(fa != 17)
bx:
	oq = m.G1
	if oq == 0 {
		goto by
	}
	dC = ad
bz:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(l == 19) != 0 {
		goto bA
	}
bB:
	ot = m.G1
	if ot == 0 {
		goto bC
	}
	ir = dC
bD:
	ow = m.G1
	if ow == 0 {
		goto bE
	}
	dD = dB
	dE = ir
bF:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(l == 20) != 0 {
		goto bG
	}
bH:
	oA = m.G1
	if oA != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(j))) = fb
	is = fb
	it = fb
bJ:
	dF = is
	bk = dE
	dG = it
bK:
	oB = m.G1
	if oB == 0 {
		goto bL
	}
	dH = ax
	bY = dG
	dI = dF
	bZ = bX
	b0 = aa
	bl = ab
	bD = ac
bM:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(l == 21) != 0 {
		goto bN
	}
	a8 = dH
bO:
	ph = m.G1
	if ph == 0 {
		goto bP
	}
	cJ = dI
	fk = aE
bQ:
	pj = m.G1
	if cJ != 0 {
		goto bR
	}
	iG = 1
bS:
	if iG != 0 {
		goto bT
	}
	iI = cJ
bU:
	pn = m.G1
	if pn == 0 {
		goto bV
	}
	cK = bY
	dM = iI
	cL = fk
	cM = bZ
	cN = b0
bW:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(l == 23) != 0 {
		goto bX
	}
	fs = a8
bY:
	p6 = m.G1
	if p6 == 0 {
		bc = fs
		aF = Q
		bQ = g
		aG = cK
		bt = dM
		aH = cL
		aI = cM
		aJ = e
		aK = f
		aB = n
		aL = h
		aM = an
		aN = j
		aO = o
		aP = bk
		aQ = cN
		aR = az
		aS = R
		aT = S
		aU = U
		aV = aw
		aW = bl
		aX = bD
		aY = V
		aZ = W
		goto b
	}
	iW = fs
	iX = cK
	iY = dM
	b1 = cL
	b2 = cM
	ft = an
	bG = bk
	b3 = cN
	bH = az
	bI = aw
	bJ = bl
	bK = bD
bZ:
	p7 = m.G1
	if p7 == 0 {
		goto b0
	}
	dQ = iW
	dR = iX
	fu = iY
b1:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(l == 24) != 0 {
		goto b2
	}
b3:
	qb = m.G1
	if qb == 0 {
		goto b4
	}
	dS = dQ
	b4 = dR
	dT = fu
	bL = ft
b5:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(l == 25) != 0 {
		goto b6
	}
	ba = dS
b7:
	qR = m.G1
	if qR == 0 {
		goto b8
	}
	cP = dT
	fA = b1
b9:
	qT = m.G1
	if cP != 0 {
		goto ca
	}
	jd = 1
cb:
	if jd != 0 {
		goto cc
	}
	jf = cP
cd:
	qX = m.G1
	if qX == 0 {
		goto ce
	}
	dW = b4
	fC = jf
	dX = fA
	dY = b2
	dZ = b3
cf:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(l == 27) != 0 {
		goto cg
	}
	jt = ba
ch:
	rH = m.G1
	if rH == 0 {
		bc = jt
		aF = Q
		bQ = g
		aG = dW
		bt = fC
		aH = dX
		aI = dY
		aJ = e
		aK = f
		aB = n
		aL = h
		aM = bL
		aN = j
		aO = o
		aP = bG
		aQ = dZ
		aR = bH
		aS = R
		aT = S
		aU = U
		aV = bI
		aW = bJ
		aX = bK
		aY = V
		aZ = W
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 120
	jy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	jA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	jE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	jF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	jH = *(*int32)(unsafe.Add(a, uint32(i)+36))
	jI = *(*int32)(unsafe.Add(a, uint32(i)+40))
	jJ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	jK = *(*int32)(unsafe.Add(a, uint32(i)+48))
	jL = *(*int32)(unsafe.Add(a, uint32(i)+52))
	jM = *(*int32)(unsafe.Add(a, uint32(i)+56))
	jN = *(*int32)(unsafe.Add(a, uint32(i)+60))
	jO = *(*int32)(unsafe.Add(a, uint32(i)+64))
	jP = *(*int32)(unsafe.Add(a, uint32(i)+68))
	jQ = *(*int32)(unsafe.Add(a, uint32(i)+72))
	jR = *(*int32)(unsafe.Add(a, uint32(i)+76))
	jS = *(*int32)(unsafe.Add(a, uint32(i)+80))
	jT = *(*int32)(unsafe.Add(a, uint32(i)+84))
	jU = *(*int32)(unsafe.Add(a, uint32(i)+88))
	jV = *(*int32)(unsafe.Add(a, uint32(i)+92))
	jW = *(*int32)(unsafe.Add(a, uint32(i)+96))
	jX = *(*int32)(unsafe.Add(a, uint32(i)+100))
	jY = *(*int32)(unsafe.Add(a, uint32(i)+104))
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+108))
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+112))
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+116))
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = jz
	aA = j2
	fK = jA
	fL = jB
	d3 = jC
	fM = jD
	fN = jE
	fO = jF
	fP = jG
	fQ = jI
	fR = jH
	fS = jJ
	fT = jK
	fU = jL
	fV = jM
	fW = jN
	fX = jO
	fY = jP
	fZ = jQ
	f0 = jR
	f1 = jV
	f2 = jS
	f3 = jT
	f4 = jU
	f5 = jW
	f6 = jX
	f7 = jY
	f8 = jZ
	f9 = j0
	ga = j1
	goto t
a:
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = P
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 4
	rN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = bs
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = bP
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+116)) = O
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 120
	m.StepsLeft = b
	return 0
u:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	l = j9
	goto v
w:
	kb = m.G0
	gb = kb - 128
	m.G0 = gb
	gc = d3 + 1
	gd = gc
	c = gb
	ge = d + 28
	gf = d + 172
	gg = d + 196
	gh = d + 192
	gi = d + 188
	gj = gc & 65535
	bs = d + 4
	bP = d + 276
	gk = d + 200
	gl = d + 204
	gm = d + 184
	goto x
z:
	gN = gs
	goto A
B:
	cQ = base.B2i32(bc == 0)
	b7 = bc
	goto C
D:
	if cQ != 0 {
		hU = cQ
		c6 = aF
		c7 = b7
		c8 = aG
		bV = bt
		hV = aH
		c9 = aI
		da = aJ
		db = aK
		dc = aB
		dd = aL
		de = aM
		df = aN
		dg = aO
		dh = aP
		di = aQ
		dj = aR
		dk = aS
		dl = aT
		dm = aU
		dn = aV
		do = aW
		dp = aX
		dq = aY
		dr = aZ
		goto aN
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	gO = base.B2i32(cR == 18)
	if cR == 18 {
		ey = cR
		ez = aF
		eA = b7
		eB = aG
		eC = gO
		eD = aH
		eE = aI
		eF = aJ
		eG = aK
		eH = aB
		eI = aL
		eJ = aM
		eK = aN
		eL = aO
		eM = aP
		eN = aQ
		eO = aR
		eP = aS
		eQ = aT
		eR = aU
		eS = aV
		eT = aW
		eU = aX
		eV = aY
		eW = aZ
		goto aP
	}
	cS = base.B2i32(cR != 57)
	d4 = gO
	goto E
F:
	if cS != 0 {
		hw = cS
		hx = aF
		ex = b7
		hy = aG
		hz = d4
		hA = aH
		hB = aI
		hC = aJ
		hD = aK
		hE = aB
		hF = aL
		hG = aM
		hH = aN
		hI = aO
		hJ = aP
		hK = aQ
		hL = aR
		hM = aS
		hN = aT
		hO = aU
		hP = aV
		hQ = aW
		hR = aX
		hS = aY
		hT = aZ
		goto aL
	}
	ae = d + 32
	X = d + 188
	af = d + 196
	Y = d + 192
	ag = d + 28
	ah = d + 364
	Z = d + 172
	ai = d + 40
	aj = d + 36
	ao = d + 304
	ap = d + 16
	aq = d + 308
	ar = d + 288
	as = d + 292
	at = d + 184
	goto G
I:
	m.StepsLeft = b - 1
	Fn7722(m, d)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		p = d5
		q = ae
		r = ak
		s = b8
		t = X
		u = b9
		v = bR
		w = d6
		x = af
		y = Y
		z = ag
		A = d7
		B = ah
		C = Z
		D = ai
		E = bu
		F = aj
		G = bv
		H = bw
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 0
		goto a
	}
	goto J
K:
	kj = *(*int32)(unsafe.Add(a, uint32(Y)))
	kk = *(*int32)(unsafe.Add(a, uint32(X)))
	kl = *(*int32)(unsafe.Add(a, uint32(af)))
	ca = base.B2i32(kl != 69)
	al = kj
	am = kk
	goto L
M:
	gQ = km
	goto N
O:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(l == 1) != 0 {
		goto ci
	}
cj:
	kp = m.G1
	if kp == 0 {
		goto ck
	}
	goto P
ci:
	m.StepsLeft = b - 1
	Fn7722(m, d)
	a = m.M
	b = m.StepsLeft
	gR = 1
	ko = m.G1
	if ko == gR {
		p = ca
		q = ae
		r = ak
		s = b8
		t = X
		u = b9
		v = bR
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bu
		F = aj
		G = bv
		H = bw
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = gR
		goto a
	}
	goto cj
ck:
	kq = *(*int32)(unsafe.Add(a, uint32(X)))
	gT = ca
	bx = kq
	goto W
Q:
	ks = *(*int32)(unsafe.Add(a, uint32(Z)))
	cT = al - ks
	goto R
S:
	m.StepsLeft = b - 1
	Fn7578(m, bs, bP, cT, 0, 240)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		p = cT
		q = ae
		r = ak
		s = b8
		t = X
		u = b9
		v = bR
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bu
		F = aj
		G = bv
		H = bw
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 2
		goto a
	}
	goto T
U:
	gS = b9
	goto V
X:
	kx = *(*int32)(unsafe.Add(a, uint32(Y)))
	ky = *(*int32)(unsafe.Add(a, uint32(ae)))
	d8 = base.B2i32(bx != ky)
	bS = kx
	goto Y
Z:
	if d8 != 0 {
		goto cl
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bS == kA {
		kB = *(*int32)(unsafe.Add(a, uint32(ai)))
		au = kB
		goto af
	}
cl:
	cU = bS - bx
	goto aa
ab:
	kD = m.G1
	if kD == 2 {
		goto cm
	}
	cW = bs
	d9 = ah
	ea = bx
	eb = cU
cn:
	kM = m.G1
	kN = m.G1
	if kN == 2 {
		goto co
	}
	gU = 0
cp:
	if base.B2i32(kM == 0)|base.B2i32(gU == 0) != 0 {
		goto cq
	}
	gW = cW
cr:
	kW = m.G1
	if kW == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k6 = m.G1
	if k6 == 1 {
		p = cU
		q = ae
		r = ak
		s = bS
		t = X
		u = bx
		v = bR
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bu
		F = aj
		G = bv
		H = bw
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 3
		goto a
	}
	ec = gX
	goto ac
cm:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 16
	kH = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(cV)))
	kJ = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	cW = kI
	d9 = kJ
	ea = kK
	eb = kL
	goto cn
ct:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = gV
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = eb
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 16
	gX = 0
	goto e
co:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	gU = kT
	goto cp
cq:
	gV = 0
	m.StepsLeft = b - 1
	kU = Fn7572(m, cW, d9, ea, eb, gV)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		goto ct
	}
	gW = kU
	goto cr
cs:
	gX = gW
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ec
	*(*int32)(unsafe.Add(a, uint32(aj))) = bS
	*(*int32)(unsafe.Add(a, uint32(ae))) = bx
	goto ae
ag:
	k9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(au) < uint32(k9) {
		goto cu
	}
	ed = 0
cv:
	gY = *(*int32)(unsafe.Add(a, uint32(ar)))
	lc = *(*int32)(unsafe.Add(a, uint32(gY+12)))
	ee = gY
	ef = ed
	eg = base.B2i32(uint32(ed) < uint32(lc))
	goto ah
cu:
	la = *(*int32)(unsafe.Add(a, uint32(ao)))
	lb = *(*int32)(unsafe.Add(a, uint32(la+au<<2)))
	ed = lb
	goto cv
ai:
	if eg == 0 {
		goto cw
	}
cx:
	g0 = *(*int32)(unsafe.Add(a, uint32(X)))
	lh = *(*int32)(unsafe.Add(a, uint32(Z)))
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	cY = g1 - g0
	ei = 0
	ej = g1
	cZ = g0 - lh
	goto aj
cw:
	gZ = *(*int32)(unsafe.Add(a, uint32(ee+8)))
	le = *(*int32)(unsafe.Add(a, uint32(as)))
	lf = *(*int32)(unsafe.Add(a, uint32(le+ef*24+16)))
	eh = gZ - lf
	lg = base.B2i32(eh != -1)
	if eh != -1 {
		g2 = lg
		by = eh
		g3 = gZ
		bd = bu
		goto am
	}
	goto cx
ak:
	m.StepsLeft = b - 1
	Fn7715(m, d, au, cZ, cY, 0)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		p = au
		q = ae
		r = ak
		s = cY
		t = X
		u = ei
		v = ej
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = cZ
		F = aj
		G = bv
		H = bw
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 4
		goto a
	}
	goto al
an:
	ll = *(*int32)(unsafe.Add(a, uint32(Y)))
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	g4 = ll - ek
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	g6 = ek - g5
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g6
	el = ek
	em = g5
	a0 = g4
	a1 = g6
	goto ao
ap:
	g7 = 0
	ln = m.G1
	if ln == 2 {
		goto cy
	}
	c0 = ah
	cb = au
cz:
	lu = m.G1
	if lu == 2 {
		goto cA
	}
	g9 = g7
cB:
	lB = m.G1
	lC = m.G1
	if lC != 0 {
		goto cC
	}
	ha = base.B2i32(cb == 0)
cD:
	if lB|ha == 0 {
		goto cE
	}
cF:
	lE = m.G1
	hb = 0
	if base.B2i32(lE == hb)|base.B2i32(g9 == hb) != 0 {
		goto cG
	}
cH:
	lG = m.G1
	if lG == 0 {
		goto cI
	}
cJ:
	lH = m.G1
	if lH == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	lS = m.G1
	if lS == 1 {
		p = au
		q = ae
		r = ak
		s = el
		t = X
		u = by
		v = em
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bd
		F = aj
		G = a0
		H = a1
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 5
		goto a
	}
	c1 = hd
	goto aq
cy:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 8
	lr = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(g8)))
	lt = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	c0 = ls
	cb = lt
	goto cz
cL:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = c0
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = cb
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 8
	hd = 0
	goto f
cA:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	g9 = lA
	goto cB
cC:
	ha = g7
	goto cD
cE:
	lD = *(*int32)(unsafe.Add(a, uint32(c0+8)))
	if uint32(cb) <= uint32(lD) {
		goto cJ
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn8100(m, 16848877, 16886418, 310, 16791026)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		goto cL
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	lI = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	hd = lI + cb<<3 - 8
	goto f
ar:
	lU = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	bT = base.B2i32(lU == 0)
	goto as
at:
	lW = *(*int32)(unsafe.Add(a, uint32(c1)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	hf = base.B2i32(he == 95)
	if he == 95 {
		eo = hf
		goto d
	}
	en = hf
	goto au
av:
	m.StepsLeft = b - 1
	lY = Fn7568(m, ap, aA, au)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		p = au
		q = ae
		r = ak
		s = en
		t = X
		u = by
		v = bT
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bd
		F = aj
		G = a0
		H = a1
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 6
		goto a
	}
	cc = lY
	goto aw
ax:
	hg = l5
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7578(m, bs, bP, a1, a0, 221)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		p = au
		q = ae
		r = ak
		s = cc
		t = X
		u = by
		v = bT
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bd
		F = aj
		G = a0
		H = a1
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 7
		goto a
	}
	goto aA
aB:
	c2 = eo
	goto aC
aD:
	m.StepsLeft = b - 1
	ma = Fn7823(m, d, c2, au, by)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		p = au
		q = ae
		r = ak
		s = c2
		t = X
		u = by
		v = bT
		w = al
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bd
		F = aj
		G = a0
		H = a1
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 8
		goto a
	}
	bU = ma
	goto aE
aF:
	md = *(*int32)(unsafe.Add(a, uint32(ag)))
	hh = md + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hh
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = al - am
	hi = 8
	hj = *(*int32)(unsafe.Add(a, uint32(ak+hi)))
	me = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = am - me
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = hj
	mf = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	mg = *(*int32)(unsafe.Add(a, uint32(bU+hi)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = mf + (mg - hj)
	mh = *(*int32)(unsafe.Add(a, uint32(d)))
	rR = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = rS
	cd = hh
	ce = mh
	cf = c + 96
	cg = c + 88
	goto aG
aH:
	c3 = 0
	mj = m.G1
	if mj == 2 {
		goto cM
	}
	c4 = ce
	hk = c3
	ep = cd
	eq = cf
	er = ak
	es = bU
	et = cg
	eu = c3
cN:
	mw = m.G1
	if mw == 2 {
		goto cO
	}
	hl = c3
cP:
	mD = m.G1
	if mD == 0 {
		goto cQ
	}
	bz = hk
	hn = c3
cR:
	mE = m.G1
	if mE == 0 {
		goto cS
	}
cT:
	mG = m.G1
	hq = 0
	if base.B2i32(mG == hq)|base.B2i32(hl == hq) != 0 {
		goto cU
	}
	hr = bz
cV:
	a2 = hr
cW:
	mJ = m.G1
	if mJ == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	mU = m.G1
	if mU == 1 {
		p = bU
		q = ae
		r = ak
		s = cd
		t = X
		u = ce
		v = cf
		w = cg
		x = af
		y = Y
		z = ag
		A = am
		B = ah
		C = Z
		D = ai
		E = bd
		F = aj
		G = a0
		H = a1
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = 9
		goto a
	}
	ew = hs
	goto aI
cM:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 32
	mn = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(be)))
	mp = *(*int32)(unsafe.Add(a, uint32(be)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(be)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(be)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(be)+20))
	mt = *(*int32)(unsafe.Add(a, uint32(be)+24))
	mu = *(*int32)(unsafe.Add(a, uint32(be)+28))
	mv = *(*int32)(unsafe.Add(a, uint32(be)+4))
	c4 = mo
	hk = mu
	ep = mv
	eq = mq
	er = mr
	es = ms
	et = mt
	eu = mp
	goto cN
cY:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = c4
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = er
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = et
	*(*int32)(unsafe.Add(a, uint32(bf)+28)) = bz
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 32
	hs = 0
	goto g
cO:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	hl = mC
	goto cP
cQ:
	hm = *(*int32)(unsafe.Add(a, uint32(c4)))
	bz = hm
	hn = base.B2i32(hm == 0)
	goto cR
cS:
	if hn != 0 {
		goto h
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	ev = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	ho = mF - ev
	hp = bz + ev
	c5 = (-12 - hp) & 3
	if uint32(ho) < uint32(c5) {
		goto h
	}
	if !(uint32(ho-c5) < 32) {
		*(*int32)(unsafe.Add(a, uint32(bz+8))) = c5 + ev + 32
		a2 = c5 + (hp + 12)
		goto cW
	}
h:
	goto cT
cU:
	m.StepsLeft = b - 1
	mH = Fn7533(m, c4, 32, 4)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		goto cY
	}
	hr = mH
	goto cV
cX:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = er
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ep
	*(*uint16)(unsafe.Add(a, uint32(a2)+2)) = uint16(eu)
	mK = 23
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(mK)
	rT = *(*int64)(unsafe.Add(a, uint32(et)))
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(eq)))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = rU
	hs = a2
	goto g
aJ:
	ht = *(*int32)(unsafe.Add(a, uint32(af)))
	hu = base.B2i32(ht == 57)
	if ht == 57 {
		d5 = hu
		ak = ew
		b8 = cd
		b9 = ce
		bR = cf
		d6 = cg
		d7 = am
		bu = bd
		bv = a0
		bw = a1
		goto H
	}
	hv = hu
	goto aK
aM:
	m.G0 = c + 128
	m.StepsLeft = b
	return ex
aO:
	ds = 0
	hW = base.B2i32(bV&1 == ds)
	if bV&1 == ds {
		dt = hW
		Q = c6
		g = c7
		bg = c8
		a3 = bV
		a4 = ds
		aC = c9
		e = da
		f = db
		n = dc
		h = dd
		aD = de
		j = df
		o = dg
		ad = dh
		aa = di
		av = dj
		R = dk
		S = dl
		U = dm
		ay = dn
		ab = do
		ac = dp
		V = dq
		W = dr
		goto c
	}
	hX = hW
	ch = c6
	bA = c7
	ci = c8
	cj = bV
	hY = ds
	ck = c9
	cl = da
	cm = db
	cn = dc
	co = dd
	cp = de
	cq = df
	cr = dg
	cs = dh
	ct = di
	cu = dj
	cv = dk
	cw = dl
	cx = dm
	cy = dn
	cz = do
	cA = dp
	cB = dq
	cC = dr
	goto aS
aQ:
	m.StepsLeft = b - 1
	Fn7722(m, d)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		p = ey
		q = ez
		r = eA
		s = eB
		t = eC
		u = eD
		v = eE
		w = eF
		x = eG
		y = eH
		z = eI
		A = eJ
		B = eK
		C = eL
		D = eM
		E = eN
		F = eO
		G = eP
		H = eQ
		I = eR
		J = eS
		K = eT
		L = eU
		N = eV
		O = eW
		P = 10
		goto a
	}
	goto aR
aT:
	eX = 1
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	m1 = base.B2i32(hZ == 3)
	if hZ == 3 {
		dt = m1
		Q = ch
		g = bA
		bg = ci
		a3 = cj
		a4 = eX
		aC = ck
		e = cl
		f = cm
		n = cn
		h = co
		aD = cp
		j = cq
		o = cr
		ad = cs
		aa = ct
		av = cu
		R = cv
		S = cw
		U = cx
		ay = cy
		ab = cz
		ac = cA
		V = cB
		W = cC
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	h1 = base.B2i32(h0 == 0)
	if h0 == 0 {
		dt = h1
		Q = ch
		g = bA
		bg = ci
		a3 = cj
		a4 = eX
		aC = ck
		e = cl
		f = cm
		n = cn
		h = co
		aD = cp
		j = cq
		o = cr
		ad = cs
		aa = ct
		av = cu
		R = cv
		S = cw
		U = cx
		ay = cy
		ab = cz
		ac = cA
		V = cB
		W = cC
		goto c
	}
	eY = h1
	eZ = eX
	goto aU
aV:
	m.StepsLeft = b - 1
	m3 = Fn7610(m, bA, 4320, d)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		p = eY
		q = ch
		r = bA
		s = ci
		t = cj
		u = eZ
		v = ck
		w = cl
		x = cm
		y = cn
		z = co
		A = cp
		B = cq
		C = cr
		D = cs
		E = ct
		F = cu
		G = cv
		H = cw
		I = cx
		J = cy
		K = cz
		L = cA
		N = cB
		O = cC
		P = 11
		goto a
	}
	h2 = m3
	goto aW
aX:
	m6 = *(*int32)(unsafe.Add(a, uint32(n)))
	bB = m6 - 32
	goto aY
aZ:
	switch bB {
	case 0, 2, 6, 8, 13, 27, 28, 29, 30, 36, 37, 40, 41, 42, 43, 57, 63, 70, 72, 81, 82, 83, 95, 102, 103, 104, 105, 106, 113, 121, 124, 127, 128, 129, 131, 137:
	default:
		iW = bB
		iX = bg
		iY = a3
		b1 = a4
		b2 = aC
		ft = aD
		bG = ad
		b3 = aa
		bH = av
		bI = ay
		bJ = ab
		bK = ac
		goto bZ
	case 98, 99:
		il = bB
		im = bg
		dy = a3
		aE = a4
		dz = aC
		in = aD
		goto bj
	}
	goto a0
a1:
	h3 = m8
	goto a2
a3:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(l == 12) != 0 {
		goto cZ
	}
	e0 = bB
c0:
	nc = m.G1
	if nc == 0 {
		gn = e0
		gp = Q
		gq = g
		gr = bg
		gs = a3
		gt = a4
		gu = aC
		gv = e
		gw = f
		gx = n
		gy = h
		gz = aD
		gA = j
		gB = o
		gC = ad
		gD = aa
		gE = av
		gF = R
		gG = S
		gH = U
		gI = ay
		gJ = ab
		gK = ac
		gL = V
		gM = W
		goto y
	}
	e1 = e0
	goto a4
cZ:
	m.StepsLeft = b - 1
	na = Fn7880(m, d, aA, 4, Q, o)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		p = bB
		q = Q
		r = g
		s = bg
		t = a3
		u = a4
		v = aC
		w = e
		x = f
		y = n
		z = h
		A = aD
		B = j
		C = o
		D = ad
		E = aa
		F = av
		G = R
		H = S
		I = U
		J = ay
		K = ab
		L = ac
		N = V
		O = W
		P = 12
		goto a
	}
	e0 = na
	goto c0
a5:
	ne = *(*int32)(unsafe.Add(a, uint32(j)))
	nf = *(*int32)(unsafe.Add(a, uint32(h)))
	cD = nf
	bW = ne
	goto a6
a7:
	m.StepsLeft = b - 1
	nh = Fn7880(m, d, aA, 4, 230, o)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		p = e1
		q = Q
		r = g
		s = cD
		t = a3
		u = bW
		v = aC
		w = e
		x = f
		y = n
		z = h
		A = aD
		B = j
		C = o
		D = ad
		E = aa
		F = av
		G = R
		H = S
		I = U
		J = ay
		K = ab
		L = ac
		N = V
		O = W
		P = 13
		goto a
	}
	bh = nh
	goto a8
a9:
	nk = *(*int32)(unsafe.Add(a, uint32(aA)))
	cE = base.B2i32(nk == 0)
	goto ba
bb:
	h4 = nl
	goto bc
bd:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(l == 14) != 0 {
		goto c1
	}
	h5 = cE
c2:
	h6 = h5
	goto be
c1:
	m.StepsLeft = b - 1
	nn = Fn7610(m, bh, 4320, d)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		p = bh
		q = Q
		r = g
		s = cD
		t = cE
		u = bW
		v = aC
		w = e
		x = f
		y = n
		z = h
		A = aD
		B = j
		C = o
		D = ad
		E = aa
		F = av
		G = R
		H = S
		I = U
		J = ay
		K = ab
		L = ac
		N = V
		O = W
		P = 14
		goto a
	}
	h5 = nn
	goto c2
bf:
	nq = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = 1
	h8 = nq + h7
	*(*int32)(unsafe.Add(a, uint32(e))) = h8
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cD - bW
	nr = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bW - nr
	h9 = 8
	ia = *(*int32)(unsafe.Add(a, uint32(g+h9)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ia
	ns = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	nt = *(*int32)(unsafe.Add(a, uint32(bh+h9)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ns + (nt - ia)
	nu = *(*int32)(unsafe.Add(a, uint32(d)))
	rV = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = rW
	cF = c + 32
	du = h7
	cG = nu
	cH = c + 40
	cI = h8
	goto bg
bh:
	dv = 0
	nw = m.G1
	if nw == 2 {
		goto c3
	}
	dw = cG
	e2 = cI
	e3 = cH
	e4 = g
	e5 = bh
	e6 = cF
	ib = dv
	e7 = dv
c4:
	nJ = m.G1
	if nJ == 2 {
		goto c5
	}
	ic = dv
c6:
	nQ = m.G1
	if nQ == 0 {
		goto c7
	}
	bC = ib
	ie = dv
c8:
	nR = m.G1
	if nR == 0 {
		goto c9
	}
da:
	nT = m.G1
	ii = 0
	if base.B2i32(nT == ii)|base.B2i32(ic == ii) != 0 {
		goto db
	}
	ij = bC
dc:
	a5 = ij
dd:
	nW = m.G1
	if nW == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n7 = m.G1
	if n7 == 1 {
		p = bh
		q = Q
		r = g
		s = cF
		t = du
		u = cG
		v = cH
		w = e
		x = f
		y = n
		z = h
		A = cI
		B = j
		C = o
		D = ad
		E = aa
		F = av
		G = R
		H = S
		I = U
		J = ay
		K = ab
		L = ac
		N = V
		O = W
		P = 15
		goto a
	}
	e9 = ik
	goto bi
c3:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 32
	nA = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(bi)))
	nC = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	nD = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	nF = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	nG = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	nH = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	nI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dw = nB
	e2 = nI
	e3 = nD
	e4 = nE
	e5 = nF
	e6 = nG
	ib = nH
	e7 = nC
	goto c4
df:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = 0
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dw
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = e3
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = e4
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = e6
	*(*int32)(unsafe.Add(a, uint32(bj)+28)) = bC
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 32
	ik = 0
	goto i
c5:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	ic = nP
	goto c6
c7:
	id = *(*int32)(unsafe.Add(a, uint32(dw)))
	bC = id
	ie = base.B2i32(id == 0)
	goto c8
c9:
	if ie != 0 {
		goto j
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	ig = nS - e8
	ih = bC + e8
	dx = (-12 - ih) & 3
	if uint32(ig) < uint32(dx) {
		goto j
	}
	if !(uint32(ig-dx) < 32) {
		*(*int32)(unsafe.Add(a, uint32(bC+8))) = dx + e8 + 32
		a5 = dx + (ih + 12)
		goto dd
	}
j:
	goto da
db:
	m.StepsLeft = b - 1
	nU = Fn7533(m, dw, 32, 4)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		goto df
	}
	ij = nU
	goto dc
de:
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = e4
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = e2
	*(*uint16)(unsafe.Add(a, uint32(a5)+2)) = uint16(e7)
	nX = 3
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(nX)
	rX = *(*int64)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(e3)))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = rY
	ik = a5
	goto i
bk:
	oa = *(*int32)(unsafe.Add(a, uint32(S)))
	ob = *(*int32)(unsafe.Add(a, uint32(h)))
	oc = *(*int32)(unsafe.Add(a, uint32(j)))
	od = *(*int32)(unsafe.Add(a, uint32(R)))
	ax = od
	a6 = oa
	an = oc
	aw = ob
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn7722(m, d)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		p = ax
		q = Q
		r = g
		s = a6
		t = dy
		u = aE
		v = dz
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = ad
		E = aa
		F = av
		G = R
		H = S
		I = U
		J = aw
		K = ab
		L = ac
		N = V
		O = W
		P = 16
		goto a
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	oh = Fn7824(m, d, aA, 0, 228, o)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		p = ax
		q = Q
		r = g
		s = a6
		t = dy
		u = aE
		v = dz
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = ad
		E = aa
		F = av
		G = R
		H = S
		I = U
		J = aw
		K = ab
		L = ac
		N = V
		O = W
		P = 17
		goto a
	}
	az = oh
	goto bp
bq:
	io = *(*int32)(unsafe.Add(a, uint32(n)))
	dA = io
	bX = base.B2i32(io != 15)
	goto br
bs:
	ip = ok
	goto bt
bu:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(l == 18) != 0 {
		goto dg
	}
dh:
	on = m.G1
	if on != 0 {
		goto di
	}
	oo = *(*int32)(unsafe.Add(a, uint32(n)))
	iq = oo
dj:
	fa = iq
	goto bv
dg:
	m.StepsLeft = b - 1
	Fn7722(m, d)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		p = ax
		q = Q
		r = g
		s = a6
		t = dA
		u = aE
		v = bX
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = ad
		E = aa
		F = az
		G = R
		H = S
		I = U
		J = aw
		K = ab
		L = ac
		N = V
		O = W
		P = 18
		goto a
	}
	goto dh
di:
	iq = dA
	goto dj
bw:
	dB = fa
	goto bx
by:
	if dB != 0 {
		ir = ad
		goto bD
	}
	dC = a6 - ax
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn7722(m, d)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		p = ax
		q = Q
		r = g
		s = a6
		t = dB
		u = aE
		v = bX
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = dC
		E = aa
		F = az
		G = R
		H = S
		I = U
		J = aw
		K = ab
		L = ac
		N = V
		O = W
		P = 19
		goto a
	}
	goto bB
bC:
	ou = *(*int32)(unsafe.Add(a, uint32(j)))
	ov = *(*int32)(unsafe.Add(a, uint32(h)))
	dF = ou
	bk = dC
	dG = ov
	goto bK
bE:
	ox = *(*int32)(unsafe.Add(a, uint32(f)))
	dD = ax - ox
	dE = a6 - ax
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn7578(m, bs, bP, dD, dE, 245)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		p = ax
		q = Q
		r = g
		s = a6
		t = dD
		u = aE
		v = bX
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = dE
		E = aa
		F = az
		G = R
		H = S
		I = U
		J = aw
		K = ab
		L = ac
		N = V
		O = W
		P = 20
		goto a
	}
	goto bH
bI:
	is = dD
	it = a6
	goto bJ
bL:
	oC = *(*int32)(unsafe.Add(a, uint32(e)))
	iu = oC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = iu
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dG - ax
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	iv = ax - fc
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = iv
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = iv
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dG - dF
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dF - fc
	oD = *(*int32)(unsafe.Add(a, uint32(d)))
	rZ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = r1
	dH = oD
	bY = c - -64
	dI = 0
	bZ = c + 72
	b0 = c + 80
	bl = iu
	bD = fc
	goto bM
bN:
	dJ = 0
	oF = m.G1
	if oF == 2 {
		goto dk
	}
	dK = dH
	fd = bl
	fe = dJ
	ff = b0
	fg = az
	fh = bZ
	fi = bY
	iw = dJ
dl:
	oS = m.G1
	if oS == 2 {
		goto dm
	}
	ix = dJ
dn:
	oZ = m.G1
	if oZ == 0 {
		goto do
	}
	bE = iw
	iz = dJ
dp:
	o0 = m.G1
	if o0 == 0 {
		goto dq
	}
dr:
	o2 = m.G1
	iC = 0
	if base.B2i32(o2 == iC)|base.B2i32(ix == iC) != 0 {
		goto ds
	}
	iD = bE
dt:
	a7 = iD
du:
	o5 = m.G1
	if o5 == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	pg = m.G1
	if pg == 1 {
		p = dH
		q = Q
		r = g
		s = bY
		t = dI
		u = aE
		v = bZ
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = bk
		E = b0
		F = az
		G = R
		H = S
		I = U
		J = aw
		K = bl
		L = bD
		N = V
		O = W
		P = 21
		goto a
	}
	a8 = iE
	goto bO
dk:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 32
	oJ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(bm)))
	oL = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	oO = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	oP = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	oQ = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dK = oK
	fd = oR
	fe = oL
	ff = oM
	fg = oN
	fh = oO
	fi = oP
	iw = oQ
	goto dl
dw:
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = 0
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 4
	pc = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dK
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = fh
	*(*int32)(unsafe.Add(a, uint32(bn)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(bn)+28)) = bE
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 32
	iE = 0
	goto k
dm:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	ix = oY
	goto dn
do:
	iy = *(*int32)(unsafe.Add(a, uint32(dK)))
	bE = iy
	iz = base.B2i32(iy == 0)
	goto dp
dq:
	if iz != 0 {
		goto l
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	iA = o1 - fj
	iB = bE + fj
	dL = (-12 - iB) & 3
	if uint32(iA) < uint32(dL) {
		goto l
	}
	if !(uint32(iA-dL) < 36) {
		*(*int32)(unsafe.Add(a, uint32(bE+8))) = dL + fj + 36
		a7 = dL + (iB + 12)
		goto du
	}
l:
	goto dr
ds:
	m.StepsLeft = b - 1
	o3 = Fn7533(m, dK, 36, 4)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		goto dw
	}
	iD = o3
	goto dt
dv:
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = fd
	*(*uint16)(unsafe.Add(a, uint32(a7)+2)) = uint16(fe)
	o6 = 117
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(o6)
	r2 = *(*int64)(unsafe.Add(a, uint32(fi)))
	*(*int64)(unsafe.Add(a, uint32(a7)+28)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(fh)))
	*(*int64)(unsafe.Add(a, uint32(a7)+20)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(ff)))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = r4
	iE = a7
	goto k
bP:
	iF = base.B2i32(aE == 0)
	if aE == 0 {
		bc = a8
		aF = Q
		bQ = g
		aG = bY
		bt = dI
		aH = iF
		aI = bZ
		aJ = e
		aK = f
		aB = n
		aL = h
		aM = an
		aN = j
		aO = o
		aP = bk
		aQ = b0
		aR = az
		aS = R
		aT = S
		aU = U
		aV = aw
		aW = bl
		aX = bD
		aY = V
		aZ = W
		goto b
	}
	pi = *(*int32)(unsafe.Add(a, uint32(aA)))
	cJ = base.B2i32(pi == 0)
	fk = iF
	goto bQ
bR:
	iG = pj
	goto bS
bT:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(l == 22) != 0 {
		goto dx
	}
	iH = cJ
dy:
	iI = iH
	goto bU
dx:
	m.StepsLeft = b - 1
	pl = Fn7610(m, a8, 4320, d)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		p = a8
		q = Q
		r = g
		s = bY
		t = cJ
		u = fk
		v = bZ
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = bk
		E = b0
		F = az
		G = R
		H = S
		I = U
		J = aw
		K = bl
		L = bD
		N = V
		O = W
		P = 22
		goto a
	}
	iH = pl
	goto dy
bV:
	po = *(*int32)(unsafe.Add(a, uint32(e)))
	iJ = 1
	iK = po + iJ
	*(*int32)(unsafe.Add(a, uint32(e))) = iK
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aw - an
	pp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = an - pp
	iL = 8
	iM = *(*int32)(unsafe.Add(a, uint32(g+iL)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = iM
	pq = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	pr = *(*int32)(unsafe.Add(a, uint32(a8+iL)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = pq + (pr - iM)
	ps = *(*int32)(unsafe.Add(a, uint32(d)))
	r5 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = r6
	cK = ps
	dM = iJ
	cL = iK
	cM = c + 48
	cN = c + 56
	goto bW
bX:
	dN = 0
	pu = m.G1
	if pu == 2 {
		goto dz
	}
	dO = cK
	fl = cL
	fm = cN
	fn = g
	fo = a8
	fp = cM
	iN = dN
	fq = dN
dA:
	pH = m.G1
	if pH == 2 {
		goto dB
	}
	iO = dN
dC:
	pO = m.G1
	if pO == 0 {
		goto dD
	}
	bF = iN
	iQ = dN
dE:
	pP = m.G1
	if pP == 0 {
		goto dF
	}
dG:
	pR = m.G1
	iT = 0
	if base.B2i32(pR == iT)|base.B2i32(iO == iT) != 0 {
		goto dH
	}
	iU = bF
dI:
	a9 = iU
dJ:
	pU = m.G1
	if pU == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p5 = m.G1
	if p5 == 1 {
		p = a8
		q = Q
		r = g
		s = cK
		t = dM
		u = cL
		v = cM
		w = e
		x = f
		y = n
		z = h
		A = an
		B = j
		C = o
		D = bk
		E = cN
		F = az
		G = R
		H = S
		I = U
		J = aw
		K = bl
		L = bD
		N = V
		O = W
		P = 23
		goto a
	}
	fs = iV
	goto bY
dz:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 32
	py = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(py)))
	pz = *(*int32)(unsafe.Add(a, uint32(bo)))
	pA = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	pC = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	pE = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	pF = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	pG = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dO = pz
	fl = pG
	fm = pB
	fn = pC
	fo = pD
	fp = pE
	iN = pF
	fq = pA
	goto dA
dL:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = 0
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 4
	p1 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = dO
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = fn
	*(*int32)(unsafe.Add(a, uint32(bp)+20)) = fo
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = fp
	*(*int32)(unsafe.Add(a, uint32(bp)+28)) = bF
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 32
	iV = 0
	goto m
dB:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	iO = pN
	goto dC
dD:
	iP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bF = iP
	iQ = base.B2i32(iP == 0)
	goto dE
dF:
	if iQ != 0 {
		goto n
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	fr = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	iR = pQ - fr
	iS = bF + fr
	dP = (-12 - iS) & 3
	if uint32(iR) < uint32(dP) {
		goto n
	}
	if !(uint32(iR-dP) < 32) {
		*(*int32)(unsafe.Add(a, uint32(bF+8))) = dP + fr + 32
		a9 = dP + (iS + 12)
		goto dJ
	}
n:
	goto dG
dH:
	m.StepsLeft = b - 1
	pS = Fn7533(m, dO, 32, 4)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto dL
	}
	iU = pS
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = fo
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = fn
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = fl
	*(*uint16)(unsafe.Add(a, uint32(a9)+2)) = uint16(fq)
	pV = 3
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(pV)
	r7 = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(fm)))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = r8
	iV = a9
	goto m
b0:
	iZ = *(*int32)(unsafe.Add(a, uint32(R)))
	p8 = *(*int32)(unsafe.Add(a, uint32(f)))
	i0 = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = i0 - iZ
	dR = iZ - p8
	fu = i0
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn7578(m, bs, bP, dR, dQ, Q)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		p = dQ
		q = Q
		r = g
		s = dR
		t = fu
		u = b1
		v = b2
		w = e
		x = f
		y = n
		z = h
		A = ft
		B = j
		C = o
		D = bG
		E = b3
		F = bH
		G = R
		H = S
		I = U
		J = bI
		K = bJ
		L = bK
		N = V
		O = W
		P = 24
		goto a
	}
	goto b3
b4:
	qc = *(*int32)(unsafe.Add(a, uint32(f)))
	qd = *(*int32)(unsafe.Add(a, uint32(h)))
	qe = *(*int32)(unsafe.Add(a, uint32(e)))
	i1 = qe + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i1
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = i2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = qd - qc
	qf = *(*int32)(unsafe.Add(a, uint32(d)))
	r9 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r9
	dS = qf
	b4 = c + 24
	dT = i2
	bL = i1
	goto b5
b6:
	cO = 0
	qh = m.G1
	if qh == 2 {
		goto dM
	}
	dU = dS
	fv = bL
	fw = b4
	fx = cO
	i3 = cO
	fy = cO
dN:
	qs = m.G1
	if qs == 2 {
		goto dO
	}
	i4 = cO
dP:
	qz = m.G1
	if qz == 0 {
		goto dQ
	}
	bM = i3
	i6 = cO
dR:
	qA = m.G1
	if qA == 0 {
		goto dS
	}
dT:
	qC = m.G1
	i9 = 0
	if base.B2i32(qC == i9)|base.B2i32(i4 == i9) != 0 {
		goto dU
	}
	ja = bM
dV:
	bN = ja
dW:
	qF = m.G1
	if qF == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	qQ = m.G1
	if qQ == 1 {
		p = dS
		q = Q
		r = g
		s = b4
		t = dT
		u = b1
		v = b2
		w = e
		x = f
		y = n
		z = h
		A = bL
		B = j
		C = o
		D = bG
		E = b3
		F = bH
		G = R
		H = S
		I = U
		J = bI
		K = bJ
		L = bK
		N = V
		O = W
		P = 25
		goto a
	}
	ba = jb
	goto b7
dM:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 24
	ql = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(b5)))
	qn = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	dU = qm
	fv = qr
	fw = qo
	fx = qp
	i3 = qq
	fy = qn
	goto dN
dY:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = 0
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = dU
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = fx
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = bM
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 24
	jb = 0
	goto o
dO:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 4
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	i4 = qy
	goto dP
dQ:
	i5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	bM = i5
	i6 = base.B2i32(i5 == 0)
	goto dR
dS:
	if i6 != 0 {
		goto p
	}
	qB = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	fz = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	i7 = qB - fz
	i8 = bM + fz
	dV = (-12 - i8) & 3
	if uint32(i7) < uint32(dV) {
		goto p
	}
	if !(uint32(i7-dV) < 20) {
		*(*int32)(unsafe.Add(a, uint32(bM+8))) = dV + fz + 20
		bN = dV + (i8 + 12)
		goto dW
	}
p:
	goto dT
dU:
	m.StepsLeft = b - 1
	qD = Fn7533(m, dU, 20, 4)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		goto dY
	}
	ja = qD
	goto dV
dX:
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = fx
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = fv
	*(*uint16)(unsafe.Add(a, uint32(bN)+2)) = uint16(fy)
	qG = 51
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(qG)
	sa = *(*int64)(unsafe.Add(a, uint32(fw)))
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = sa
	jb = bN
	goto o
b8:
	jc = base.B2i32(b1 == 0)
	if b1 == 0 {
		bc = ba
		aF = Q
		bQ = g
		aG = b4
		bt = dT
		aH = jc
		aI = b2
		aJ = e
		aK = f
		aB = n
		aL = h
		aM = bL
		aN = j
		aO = o
		aP = bG
		aQ = b3
		aR = bH
		aS = R
		aT = S
		aU = U
		aV = bI
		aW = bJ
		aX = bK
		aY = V
		aZ = W
		goto b
	}
	qS = *(*int32)(unsafe.Add(a, uint32(aA)))
	cP = base.B2i32(qS == 0)
	fA = jc
	goto b9
ca:
	jd = qT
	goto cb
cc:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(l == 26) != 0 {
		goto dZ
	}
	je = cP
d0:
	jf = je
	goto cd
dZ:
	m.StepsLeft = b - 1
	qV = Fn7610(m, ba, 4320, d)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		p = ba
		q = Q
		r = g
		s = b4
		t = cP
		u = fA
		v = b2
		w = e
		x = f
		y = n
		z = h
		A = bL
		B = j
		C = o
		D = bG
		E = b3
		F = bH
		G = R
		H = S
		I = U
		J = bI
		K = bJ
		L = bK
		N = V
		O = W
		P = 26
		goto a
	}
	je = qV
	goto d0
ce:
	qY = *(*int32)(unsafe.Add(a, uint32(e)))
	jg = 1
	jh = qY + jg
	*(*int32)(unsafe.Add(a, uint32(e))) = jh
	qZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ji = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = qZ - ji
	q0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ji - q0
	fB = 8
	jj = *(*int32)(unsafe.Add(a, uint32(g+fB)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = jj
	q1 = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	q2 = *(*int32)(unsafe.Add(a, uint32(ba+fB)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = q1 + (q2 - jj)
	q3 = *(*int32)(unsafe.Add(a, uint32(d)))
	sb = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = sc
	dW = q3
	fC = jg
	dX = jh
	dY = c + fB
	dZ = c + 16
	goto cf
cg:
	d0 = 0
	q5 = m.G1
	if q5 == 2 {
		goto d1
	}
	d1 = dW
	fD = dX
	fE = dZ
	fF = g
	fG = ba
	fH = dY
	jk = d0
	fI = d0
d2:
	ri = m.G1
	if ri == 2 {
		goto d3
	}
	jl = d0
d4:
	rp = m.G1
	if rp == 0 {
		goto d5
	}
	bO = jk
	jn = d0
d6:
	rq = m.G1
	if rq == 0 {
		goto d7
	}
d8:
	rs = m.G1
	jq = 0
	if base.B2i32(rs == jq)|base.B2i32(jl == jq) != 0 {
		goto d9
	}
	jr = bO
ea:
	bb = jr
eb:
	rv = m.G1
	if rv == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	rG = m.G1
	if rG == 1 {
		p = ba
		q = Q
		r = g
		s = dW
		t = fC
		u = dX
		v = dY
		w = e
		x = f
		y = n
		z = h
		A = bL
		B = j
		C = o
		D = bG
		E = dZ
		F = bH
		G = R
		H = S
		I = U
		J = bI
		K = bJ
		L = bK
		N = V
		O = W
		P = 27
		goto a
	}
	jt = js
	goto ch
d1:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 32
	q9 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(bq)))
	rb = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	rd = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	re = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	rf = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	rg = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	rh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	d1 = ra
	fD = rh
	fE = rc
	fF = rd
	fG = re
	fH = rf
	jk = rg
	fI = rb
	goto d2
ed:
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = 0
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 4
	rC = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(br))) = d1
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(br)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(br)+24)) = fH
	*(*int32)(unsafe.Add(a, uint32(br)+28)) = bO
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF + 32
	js = 0
	goto q
d3:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 4
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	jl = ro
	goto d4
d5:
	jm = *(*int32)(unsafe.Add(a, uint32(d1)))
	bO = jm
	jn = base.B2i32(jm == 0)
	goto d6
d7:
	if jn != 0 {
		goto r
	}
	rr = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	jo = rr - fJ
	jp = bO + fJ
	d2 = (-12 - jp) & 3
	if uint32(jo) < uint32(d2) {
		goto r
	}
	if !(uint32(jo-d2) < 32) {
		*(*int32)(unsafe.Add(a, uint32(bO+8))) = d2 + fJ + 32
		bb = d2 + (jp + 12)
		goto eb
	}
r:
	goto d8
d9:
	m.StepsLeft = b - 1
	rt = Fn7533(m, d1, 32, 4)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		goto ed
	}
	jr = rt
	goto ea
ec:
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = fD
	*(*uint16)(unsafe.Add(a, uint32(bb)+2)) = uint16(fI)
	rw = 3
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(rw)
	sd = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(bb)+24)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = se
	js = bb
	goto q
}
