package p57

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p47"
	"math"
	"unsafe"
)

func Fn49(m *base.Module) {
	return
}
func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = float64(0)
	B = ag
	C = ag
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
	fr = bV
	dP = S
	dQ = aL
aE:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(r == 7) != 0 {
		goto aF
	}
aG:
	dR = dM
	dS = dN
	a9 = dO
	aY = fr
	ba = dP
	bb = dQ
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
	fs = bW
	d2 = T
	d3 = aM
aO:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(r == 9) != 0 {
		goto aP
	}
aQ:
	d4 = dZ
	d5 = d0
	d6 = d1
	Q = fs
	d7 = d2
	d8 = d3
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
	aB = Q
	ab = U
	ac = V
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
	b0 = bZ
	bB = ab
	bC = ac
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
	b1 = b0
	bK = bB
	bL = bC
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
	fu = b1
	eM = bK
	eN = bL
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
	fv = fu
	eW = eM
	eX = eN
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
	dp = fv
	cX = eW
	cY = eX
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
	N = dp
	K = cX
	L = cY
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
	z = rp
	B = i9
	C = ja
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
	jn = Fn7598(m, w, b2)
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
		q = z
		n = B
		o = C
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
		aB = z
		ab = B
		ac = C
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
		b0 = z
		bB = B
		bC = C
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
		b0 = z
		bB = B
		bC = C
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
		b0 = z
		bB = B
		bC = C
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
	fE = base.B2i32(aZ == 25600628)
	if aZ == 25600628 {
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
	Fn5076(m, b4, 25600628)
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
		q = z
		n = B
		o = C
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
		b1 = z
		bK = B
		bL = C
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
		b1 = z
		bK = B
		bL = C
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
		b1 = z
		bK = B
		bL = C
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
	fL = base.B2i32(a3 == 25600628)
	if a3 == 25600628 {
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
	Fn5076(m, b5, 25600628)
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
		q = z
		n = B
		o = C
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
		q = z
		n = B
		o = C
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
	jQ = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	rq = *(*float64)(unsafe.Add(a, uint32(b8)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	D = jP
	fP = jR
	fQ = jQ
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
	rr = Fn486(m, D)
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
	Fn484(m, dC, iU, aq+12, aq+8, aq+f4)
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
		q = z
		n = B
		o = C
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
	kz = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	rs = *(*float64)(unsafe.Add(a, uint32(cd)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	E = ky
	f6 = kA
	f7 = kz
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
	rt = Fn486(m, E)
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
	Fn484(m, dF, iV, ar+12, ar+8, ar+gl)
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
	la = Fn10834(m, a6, 45, gm, cg)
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
		q = z
		n = B
		o = C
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
		fr = z
		dP = B
		dQ = C
		goto aE
	}
	gp = ch & 1
	if gp != 0 {
		dR = gp
		dS = a8
		a9 = A
		aY = z
		ba = B
		bb = C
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
	ru = Fn483(m, s)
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
		q = z
		n = S
		o = aL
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
	aY = bV
	ba = S
	bb = aL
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
	Fn489(m, s)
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
		q = fr
		n = dP
		o = dQ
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
		fs = aY
		d2 = ba
		d3 = bb
		goto aO
	}
	gK = ci & 1
	if gK != 0 {
		d4 = gK
		d5 = bc
		d6 = a9
		Q = aY
		d7 = ba
		d8 = bb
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
	rv = Fn483(m, u)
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
		q = aY
		n = T
		o = aM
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
	Q = bW
	d7 = T
	d8 = aM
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
	Fn489(m, u)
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
		q = fs
		n = d2
		o = d3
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
	lU = Fn10834(m, co, 45, hg, cn)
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
		q = Q
		n = U
		o = V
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
	l2 = Fn10834(m, ah, cr, hi, cs)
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
		q = Q
		n = U
		o = V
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
	fv = Q
	eW = U
	eX = V
	goto m
a6:
	hm = 1
	m.StepsLeft = b - 1
	l7 = Fn10834(m, y, 60, hm, ct)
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
		q = Q
		n = U
		o = V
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
		fv = Q
		eW = U
		eX = V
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
	mc = Fn10834(m, y, aO, hn, cv)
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
		q = Q
		n = U
		o = V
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
		N = Q
		K = U
		L = V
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
	dp = Q
	cX = U
	cY = V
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
		N = Q
		K = U
		L = V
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
	dp = Q
	cX = U
	cY = V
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
	mn = Fn398(m, at, cA)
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
		q = aB
		n = ab
		o = ac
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
		q = aB
		n = ab
		o = ac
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
	mJ = Fn4174(m, cB, et, et)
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
	mY = Fn398(m, bl, cD)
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
		q = aB
		n = ab
		o = ac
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
		q = bX
		n = ab
		o = ac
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
	m.StepsLeft = b - 1
	hH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = hH
	nk = *(*int32)(unsafe.Add(a, _consts[3]))
	cI = hH
	cJ = nk
	ez = ey
	goto fm
fn:
	m.StepsLeft = b - 1
	nm = Fn5601(m, cI, cJ, 4, 20)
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
	Fn10560(m, ax)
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
	nF = Fn398(m, bn, cL)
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
		q = bX
		n = ab
		o = ac
		p = 18
		goto a
	}
	eB = nF
	goto bB
bC:
	nJ = *(*int32)(unsafe.Add(a, _consts[4]))
	cM = nJ
	goto bD
bE:
	m.StepsLeft = b - 1
	nL = Fn7598(m, aP, cM)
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
		q = bY
		n = ab
		o = ac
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
		fu = bY
		eM = ab
		eN = ac
		goto bZ
	}
	hP = hO
	goto bH
bJ:
	nP = *(*int32)(unsafe.Add(a, _consts[5]))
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
	nS = Fn9946(m, 25328176, 2)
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
		q = bZ
		n = ab
		o = ac
		p = 20
		goto a
	}
	eD = nS
	goto fw
fx:
	*(*int32)(unsafe.Add(a, _consts[5])) = eD
	goto fy
bP:
	hS = 0
	m.StepsLeft = b - 1
	nW = Fn10834(m, bq, bt, hS, hS)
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
		q = bZ
		n = ab
		o = ac
		p = 21
		goto a
	}
	cO = nW
	goto bQ
bR:
	m.StepsLeft = b - 1
	nZ = Fn398(m, aQ, cO)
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
		q = bZ
		n = ab
		o = ac
		p = 22
		goto a
	}
	eE = nZ
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5077(m, aR, 25261270)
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
		q = b0
		n = bB
		o = bC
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
	Fn5077(m, aS, 25261270)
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
		q = b1
		n = bK
		o = bL
		p = 24
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	n9 = *(*int32)(unsafe.Add(a, _consts[6]))
	cP = n9
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5036(m, cP, 25298095, 0)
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
		q = fu
		n = eM
		o = eN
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
	og = Fn10834(m, bM, bN, hW, cZ)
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
		q = dp
		n = cX
		o = cY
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
	om = *(*int32)(unsafe.Add(a, _consts[7]))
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
	oo = Fn10834(m, H, bO, h5, c1)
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
		q = N
		n = K
		o = L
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
	ot = Fn10834(m, H, 42, h7, c4)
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
		q = N
		n = K
		o = L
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
		q = N
		n = K
		o = L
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
	oO = *(*int32)(unsafe.Add(a, _consts[8]))
	e3 = oO
	goto fK
fL:
	m.StepsLeft = b - 1
	oQ = Fn8617(m, e3, c7, e2)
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
	o5 = Fn10834(m, aA, 43, ih, c8)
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
		q = N
		n = K
		o = L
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
		q = N
		n = K
		o = L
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
	pq = *(*int32)(unsafe.Add(a, _consts[8]))
	e8 = pq
	goto fU
fV:
	m.StepsLeft = b - 1
	ps = Fn8617(m, e8, db, e7)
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
	pH = Fn10834(m, aU, 43, ir, dc)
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
		q = N
		n = K
		o = L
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
	pM = *(*int32)(unsafe.Add(a, _consts[7]))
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
	pO = Fn10834(m, v, bR, iA, dd)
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
		q = N
		n = K
		o = L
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
	pT = *(*int32)(unsafe.Add(a, _consts[9]))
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
		q = N
		n = K
		o = L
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
	qb = *(*int32)(unsafe.Add(a, _consts[8]))
	fe = qb
	goto ga
gb:
	m.StepsLeft = b - 1
	qd = Fn8617(m, fe, dh, fd)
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
	qs = *(*int32)(unsafe.Add(a, _consts[10]))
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
	qv = Fn9946(m, 25224315, 3)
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
		q = N
		n = K
		o = L
		p = 35
		goto a
	}
	fi = qv
	goto gg
gh:
	*(*int32)(unsafe.Add(a, _consts[10])) = fi
	goto gi
c5:
	qz = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = qz
	dj = t + 16
	goto c6
c7:
	iJ = 1
	m.StepsLeft = b - 1
	qB = Fn10834(m, bT, di, iJ, dj)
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
		q = N
		n = K
		o = L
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
	qF = Fn10834(m, af, 43, iL, t)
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
		q = N
		n = K
		o = L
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
		q = N
		n = K
		o = L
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
	q0 = *(*int32)(unsafe.Add(a, _consts[8]))
	fn = q0
	goto gp
gq:
	m.StepsLeft = b - 1
	q2 = Fn8617(m, fn, do, fm)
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
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, i1, i2, i3, i4, i5, J, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, c, az, e, gI, gJ, gK, dQ, ci, dR int32
	var cj, dS, dT, dU, ck, dV, dW, jm, jn, jo, jp, jq, jr, js, f, jt int32
	var ju, gL, gM, cl, d, cm, jv, cn, jw, bu, dX, jx, dY, bv, jy, dZ int32
	var bw, jz, d0, bx, gN, jA, d1, a5, gO, jB, gP, d2, co, jC, a6, gQ int32
	var aA, ag, gR, F, V, W, B, E, D, y, z, G, A, C, jD, jE int32
	var gS, gT, jF, jG, jH, jI, jJ, d3, jK, jL, R, gU, jM, jN, jO, jP int32
	var jQ, jR, jS, a7, jT, d4, jU, jV, gV, gW, d5, jW, gX, jX, jY, gY int32
	var jZ, j0, a8, j1, j2, gZ, j3, j4, j5, j6, j7, j8, j9, ka, kb, g0 int32
	var kc, kd, g1, ke, by, bz, kf, kg, kh, ki, kj, kk, d6, kl, km, kn int32
	var ko, kp, g2, g3, g4, g5, d7, d8, kq, bA, kr, ks, kt, ku, kv, bB int32
	var kw, kx, ky, kz, kA, bC, a9, g6, g7, d9, kB, kC, kD, kE, kF, kG int32
	var kH, cp, kI, kJ, g8, kK, kL, ea, aG, kM, cq, kN, g9, kO, kP, cr int32
	var kQ, kR, cs, kS, kT, ha, kU, eb, kV, kW, kX, ec, ed, ee, kY, hb int32
	var kZ, k0, k1, ef, eg, eh, ei, ej, k2, k3, k4, k5, k6, k7, bD, k8 int32
	var k9, la, hc, lb, lc, ct, ld, cu, le, lf, lg, cv, lh, li, bE, lj int32
	var lk, ll, lm, ln, bF, lo, lp, lq, lr, ls, bG, ba, hd, he, ek, lt int32
	var lu, lv, lw, lx, ly, lz, cw, lA, lB, hf, lC, lD, el, aH, lE, cx int32
	var lF, hg, lG, lH, cy, lI, lJ, cz, lK, lL, hh, lM, em, lN, lO, lP int32
	var en, eo, ep, lQ, hi, lR, lS, lT, eq, er, es, et, eu, lU, lV, lW int32
	var lX, lY, lZ, bH, l3, l4, l5, l6, hj, l7, l8, cA, l9, ma, mb, cB int32
	var mc, md, cC, me, mf, mg, bb, hk, mh, bI, mi, mj, mk, ml, hl, aP int32
	var mm, hm, ev, ak, mn, mo, hn, ho, hp, hq, bc, hr, hs, ht, hu, hv int32
	var mp, cD, bd, mq, hw, mr, ms, cE, mt, hx, bJ, be, mu, ew, hy, bK int32
	var aI, X, ah, mv, mw, cF, mx, my, mz, cG, mA, mB, cH, mC, mD, mE int32
	var bf, hz, mF, cI, mG, mH, mI, mJ, hA, aQ, mK, hB, O, ex, mL, mM int32
	var hC, hD, aR, hE, hF, hG, hH, mN, cJ, bg, mO, hI, mP, mQ, cK, mR int32
	var hJ, bh, bi, mS, hK, hL, hM, bL, aJ, aB, S, T, K, mT, mU, cL int32
	var mV, mW, mX, cM, mY, mZ, cN, m0, m1, m2, bj, hN, m3, cO, m4, m5 int32
	var m6, m7, hO, aK, m8, hP, P, ey, m9, na, hQ, hR, hS, hT, bk, hU int32
	var hV, hW, hX, hY, nb, cP, bM, nc, hZ, nd, ne, cQ, nf, h0, cR, cS int32
	var ng, h1, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, nh int32
	var h2, ni, nj, nk, nl, nm, ez, nn, no, np, c6, eA, eB, nq, nr, ns int32
	var nt, nu, nv, nw, eC, nx, h3, ny, nz, eD, nA, h4, nB, nC, h5, h6 int32
	var nD, nE, nF, nG, nH, nI, eE, nJ, nK, nL, nM, nN, h7, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, nO, nP, c7, c8, nQ, nR, nS int32
	var h8, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, nT, nU int32
	var c9, nV, nW, nX, h9, ia, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, nY, nZ, da, db, n0, n1, n2, ib, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, n3, n4, dc, n5, n6, n7, ic, id, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, n8, n9, dd, de, oa int32
	var ob, oc, ie, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var od, oe, df, of, og, oh, fS, ig, fT, fU, fV, ih, fW, ii, ij, fX int32
	var ik, fY, fZ, f0, oi, il, f1, dg, dh, di, dj, bN, bO, dk, dl, dm int32
	var dn, do, bP, dp, dq, oj, im, in, io, ai, aj, Y, L, f2, bl, Z int32
	var aa, aL, ab, bm, au, ac, ad, ok, ol, dr, om, on, oo, f3, op, ds int32
	var oq, dt, or, os, ot, av, ou, ip, f4, H, ov, ow, f5, iq, aS, f6 int32
	var ir, is, it, ox, du, bQ, bn, oy, iu, oz, oA, bR, oB, iv, dv, dw int32
	var oC, iw, f7, f8, f9, ga, gb, oD, oE, dx, dy, oF, oG, oH, aT, bS int32
	var aU, aC, aV, aW, aX, oI, oJ, oK, dz, gc, oL, oM, oN, bT, al, bo int32
	var bU, bp, ao, ap, oO, aq, oP, bV, aD, oQ, dA, aY, oR, oS, ix, dB int32
	var gd, ge, gf, gg, gh, oT, iy, oU, oV, iz, oW, iA, iB, iC, gi, I int32
	var gj, dC, dD, aw, aM, ax, ay, dE, bW, dF, aN, aO, oX, dG, dH, oY int32
	var oZ, o0, iD, iE, gk, o1, o2, gl, gm, am, aZ, dI, a0, a1, o3, gn int32
	var o4, o5, o6, o7, o8, bX, o9, pa, pb, pc, pd, gp, gq, dJ, iF, iG int32
	var pe, pf, pg, ph, pi, pj, pk, iH, pl, pm, gr, iI, pn, po, pp, gs int32
	var gt, pq, iJ, pr, ps, iK, pt, pu, pv, pw, px, py, pz, bY, pA, pB int32
	var pC, iL, pD, an, pE, iM, pF, pG, gu, iN, pH, pI, pJ, a2, ar, bq int32
	var a3, br, pK, pL, pM, pN, gv, gw, pO, pP, iO, iP, iQ, iR, iS, iT int32
	var iU, pQ, dK, pR, iV, pS, pT, dL, pU, iW, bZ, pV, pW, pX, iX, dM int32
	var b0, pY, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, pZ, p0, gx, p1, p2, p3, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, p4, p5, p6, p7, p8, p9, N, qa, qb int32
	var qc int32
	var qd, dN, aE, qe, a4, qf, qg, gy, gz, qh, gA, gB, iY, qi, cg, bs float64
	var as, iZ, bt, at, qj, ae, U, dO, gC, gD, gE, gF, gG, gH, i0, dP float64
	var af, aF, ch, x float64
	_, _ = kZ, lR
	Q = 0
	i1 = m.G1
	if i1 == 2 {
		goto J
	}
	c = l0
	az = l1
	e = l2
	gI = Q
	gJ = Q
	gK = Q
	dQ = Q
	ci = Q
	dR = Q
	cj = Q
	dS = Q
	dN = float64(0)
	dT = Q
	dU = Q
	ck = Q
	dV = Q
	dW = Q
K:
	jm = m.G1
	if jm == 2 {
		goto L
	}
	f = Q
M:
	jt = m.G1
	if jt == 0 {
		goto N
	}
	cl = gI
	d = gJ
	cm = gK
O:
	jv = m.G1
	if jv == 0 {
		goto P
	}
	aA = az
	ag = cl
	gR = Q
	F = cm
	V = dQ
	W = ci
	B = dR
	E = cj
	D = dS
	aE = dN
	y = dT
	z = dU
	G = ck
	A = dV
	C = dW
Q:
	jD = m.G1
	if jD == 0 {
		goto R
	}
S:
	jE = m.G1
	gS = 0
	if base.B2i32(jE == gS)|base.B2i32(f == gS) != 0 {
		goto T
	}
	as = aE
U:
	kp = m.G1
	if kp == 0 {
		goto V
	}
	d8 = aA
W:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(f == 1) != 0 {
		goto X
	}
Y:
	lc = m.G1
	if lc != 0 {
		goto Z
	}
	iZ = float64(2.299161e+06)
aa:
	ct = d8
	bt = iZ
l:
	ld = m.G1
	if ld != 0 {
		goto ab
	}
	cu = d + 168
ac:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(f == 2) != 0 {
		goto ad
	}
	cv = cu
ae:
	lh = m.G1
	if lh == 0 {
		goto af
	}
ag:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(f == 3) != 0 {
		goto ah
	}
t:
	hj = cv
	at = bt
ai:
	l7 = m.G1
	if l7 == 0 {
		goto aj
	}
	cA = hj
ak:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
	cB = cA
am:
	mc = m.G1
	if mc == 0 {
		goto an
	}
	cC = cB
ao:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(f == 5) != 0 {
		goto ap
	}
	bb = cC
aq:
	hk = 1
	mh = m.G1
	if mh != 0 {
		goto ar
	}
	bI = base.B2i32(bb&hk == 0)
as:
	mi = m.G1
	if bI|mi == 0 {
		aP = bb >> (uint(hk) % 32)
		goto at
	}
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(f == 6) != 0 {
		goto au
	}
	hl = V
av:
	aP = hl
at:
	mm = m.G1
	if mm == 0 {
		goto aw
	}
	ev = bb
	ak = W
ax:
	mn = m.G1
	if mn == 0 {
		goto ay
	}
	cD = ev
	bd = bI
az:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(f == 7) != 0 {
		goto aA
	}
	cE = cD
aB:
	mt = m.G1
	if mt == 0 {
		goto aC
	}
	bJ = cE
	be = bd
d:
	mu = m.G1
	if mu == 0 {
		goto aD
	}
	hy = bJ
aE:
	bK = hy
	aI = be
	X = aP
	ah = ak
	ae = at
e:
	mv = m.G1
	if mv == 0 {
		goto aF
	}
	cF = bK
aG:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(f == 8) != 0 {
		goto aH
	}
	cG = cF
aI:
	mA = m.G1
	if mA == 0 {
		goto aJ
	}
	cH = cG
aK:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(f == 9) != 0 {
		goto aL
	}
	bf = cH
aM:
	hz = 1
	mF = m.G1
	if mF != 0 {
		goto aN
	}
	cI = base.B2i32(bf&hz == 0)
aO:
	mG = m.G1
	if cI|mG == 0 {
		aQ = bf >> (uint(hz) % 32)
		goto aP
	}
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(f == 10) != 0 {
		goto aQ
	}
	hA = G
aR:
	aQ = hA
aP:
	mK = m.G1
	if mK == 0 {
		goto aS
	}
	O = bf
	ex = cI
aT:
	mL = m.G1
	if mL == 0 {
		goto aU
	}
	cJ = ex
	bg = F
aV:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(f == 11) != 0 {
		goto aW
	}
	cK = cJ
aX:
	mR = m.G1
	if mR == 0 {
		goto aY
	}
	bh = cK
	bi = bg
f:
	mS = m.G1
	if mS == 0 {
		goto aZ
	}
	hL = O
	hM = ah
a0:
	bL = hL
	aJ = bh
	aB = bi
	S = X
	T = hM
	U = ae
	K = aQ
g:
	mT = m.G1
	if mT == 0 {
		goto a1
	}
	cL = bL
a2:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(f == 12) != 0 {
		goto a3
	}
	cM = cL
a4:
	mY = m.G1
	if mY == 0 {
		goto a5
	}
	cN = cM
a6:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(f == 13) != 0 {
		goto a7
	}
	bj = cN
a8:
	hN = 1
	m3 = m.G1
	if m3 != 0 {
		goto a9
	}
	cO = base.B2i32(bj&hN == 0)
ba:
	m4 = m.G1
	if cO|m4 == 0 {
		aK = bj >> (uint(hN) % 32)
		goto bb
	}
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(f == 14) != 0 {
		goto bc
	}
	hO = aB
bd:
	aK = hO
bb:
	m8 = m.G1
	if m8 == 0 {
		goto be
	}
	P = bj
	ey = cO
bf:
	m9 = m.G1
	if m9 == 0 {
		goto bg
	}
	cP = ey
	bM = E
bh:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(f == 15) != 0 {
		goto bi
	}
	cQ = cP
bj:
	nf = m.G1
	if cQ != 0 {
		goto bk
	}
	h0 = 1
bl:
	if h0 == 0 {
		dg = c
		dh = P
		di = cQ
		dj = aK
		bN = S
		bO = T
		dk = B
		dl = bM
		dm = D
		dP = U
		dn = y
		do = z
		bP = K
		dp = A
		dq = C
		goto m
	}
	cR = cQ
	cS = bM
n:
	ng = m.G1
	if ng == 0 {
		goto bm
	}
	cT = P
	cU = cR
	cV = aK
	cW = S
	cX = T
	cY = B
	cZ = cS
	c0 = D
	dO = U
	c1 = y
	c2 = z
	c3 = K
	c4 = A
	c5 = C
u:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(f == 16) != 0 {
		goto bn
	}
bo:
	nN = m.G1
	if nN == 0 {
		goto bp
	}
	h7 = cT
	eF = cU
	eG = cV
	eH = cW
	eI = cX
	eJ = cY
	eK = cZ
	eL = c0
	gC = dO
	eM = c1
	eN = c2
	eO = c3
	eP = c4
	eQ = c5
bq:
	nO = m.G1
	if nO == 0 {
		goto br
	}
	c7 = c
	c8 = h7
bs:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 17) != 0 {
		goto bt
	}
bu:
	nS = m.G1
	if nS == 0 {
		goto bv
	}
	h8 = c7
	eR = c8
	eS = eF
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	gD = gC
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
bw:
	nT = m.G1
	if nT == 0 {
		goto bx
	}
	c9 = h8
by:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(f == 18) != 0 {
		goto bz
	}
bA:
	nX = m.G1
	if nX == 0 {
		goto bB
	}
	h9 = c9
	ia = eR
	e4 = eS
	e5 = eT
	e6 = eU
	e7 = eV
	e8 = eW
	e9 = eX
	fa = eY
	gE = gD
	fb = eZ
	fc = e0
	fd = e1
	fe = e2
	ff = e3
bC:
	nY = m.G1
	if nY == 0 {
		goto bD
	}
	da = h9
	db = ia
bE:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(f == 19) != 0 {
		goto bF
	}
bG:
	n2 = m.G1
	if n2 == 0 {
		goto bH
	}
	ib = da
	fg = db
	fh = e4
	fi = e5
	fj = e6
	fk = e7
	fl = e8
	fm = e9
	fn = fa
	gF = gE
	fo = fb
	fp = fc
	fq = fd
	fr = fe
	fs = ff
bI:
	n3 = m.G1
	if n3 == 0 {
		goto bJ
	}
	dc = ib
bK:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(f == 20) != 0 {
		goto bL
	}
bM:
	n7 = m.G1
	if n7 == 0 {
		goto bN
	}
	ic = dc
	id = fg
	ft = fh
	fu = fi
	fv = fj
	fw = fk
	fx = fl
	fy = fm
	fz = fn
	gG = gF
	fA = fo
	fB = fp
	fC = fq
	fD = fr
	fE = fs
bO:
	n8 = m.G1
	if n8 == 0 {
		goto bP
	}
	dd = ic
	de = id
bQ:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(f == 21) != 0 {
		goto bR
	}
bS:
	oc = m.G1
	if oc == 0 {
		goto bT
	}
	ie = dd
	fF = de
	fG = ft
	fH = fu
	fI = fv
	fJ = fw
	fK = fx
	fL = fy
	fM = fz
	gH = gG
	fN = fA
	fO = fB
	fP = fC
	fQ = fD
	fR = fE
bU:
	od = m.G1
	if od == 0 {
		goto bV
	}
	df = ie
bW:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(f == 22) != 0 {
		goto bX
	}
bY:
	oh = m.G1
	if oh == 0 {
		goto bZ
	}
	fS = df
	ig = fF
	fT = fG
	fU = fH
	fV = fI
	ih = fJ
	fW = fK
	ii = fL
	ij = fM
	i0 = gH
	fX = fN
	ik = fO
	fY = fP
	fZ = fQ
	f0 = fR
b0:
	oi = m.G1
	if oi == 0 {
		goto b1
	}
	dg = fS
	dh = ig
	di = fT
	dj = fU
	bN = fV
	bO = ih
	dk = fW
	dl = ii
	dm = ij
	dP = i0
	dn = fX
	do = ik
	bP = fY
	dp = fZ
	dq = f0
m:
	oj = m.G1
	if oj == 0 {
		goto b2
	}
	im = dh
	in = di
	io = dl
b3:
	ai = dg
	aj = im
	Y = in
	L = dj
	f2 = bN
	bl = bO
	Z = dk
	aa = io
	aL = dm
	af = dP
	ab = dn
	bm = do
	au = bP
	ac = dp
	ad = dq
v:
	ok = m.G1
	if ok == 0 {
		goto b4
	}
	dr = f2
b5:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(f == 23) != 0 {
		goto b6
	}
	f3 = dr
b7:
	op = m.G1
	if op != 0 {
		goto b8
	}
	ds = base.B2i32(f3&-3 == 0)
b9:
	oq = m.G1
	if oq == 0 {
		goto ca
	}
	dt = ds
cb:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(f == 24) != 0 {
		goto cc
	}
	av = bm
cd:
	ou = m.G1
	if ou == 0 {
		goto ce
	}
	f4 = dt
	H = bl
cf:
	ov = m.G1
	if ov == 0 {
		goto cg
	}
	du = f4
	bQ = aL
	bn = au
ch:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(f == 25) != 0 {
		goto ci
	}
	bR = du
cj:
	oB = m.G1
	if oB == 0 {
		goto ck
	}
	iv = bR
	dv = bQ
	dw = bn
cl:
	oC = m.G1
	if oC == 0 {
		goto cm
	}
	f7 = iv
	f8 = H
	f9 = dv
	ga = av
	gb = dw
cn:
	oD = m.G1
	if oD == 0 {
		goto co
	}
	dx = ai
	dy = aj
cp:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(f == 26) != 0 {
		goto cq
	}
cr:
	oH = m.G1
	if oH == 0 {
		goto cs
	}
	aT = dx
	bS = dy
	aU = f7
	aC = f8
	aV = f9
	aW = ga
	aX = gb
h:
	oI = m.G1
	if oI == 0 {
		goto ct
	}
	dz = aT
	gc = bS
cu:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(f == 27) != 0 {
		goto cv
	}
cw:
	oN = m.G1
	if oN == 0 {
		goto cx
	}
	bT = dz
	al = gc
	bo = aU
	bU = aC
	bp = aV
	ao = aW
	ap = aX
i:
	oO = m.G1
	if oO == 0 {
		goto cy
	}
	dB = bT
	gd = Y
	ge = bo
	gf = bU
	gg = aa
	gh = bp
cz:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(f == 28) != 0 {
		goto cA
	}
	iz = al
cB:
	oW = m.G1
	if oW == 0 {
		goto cC
	}
	iB = gf
	iC = gh
cD:
	gi = dB
	I = iz
	gj = gd
	dC = L
	dD = ge
	aw = iB
	aM = Z
	ax = gg
	ay = iC
	aF = af
	dE = ab
	bW = ao
	dF = ap
	aN = ac
	aO = ad
w:
	oX = m.G1
	if oX == 0 {
		goto cE
	}
	dG = gi
	dH = gj
cF:
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(f == 29) != 0 {
		goto cG
	}
cH:
	o0 = m.G1
	if o0 == 0 {
		goto cI
	}
	gl = dG
	gm = dH
	am = dC
	aZ = dD
	dI = dE
	a0 = bW
	a1 = dF
cJ:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(f == 30) != 0 {
		goto cK
	}
	an = gm
cL:
	pE = m.G1
	if pE == 0 {
		goto cM
	}
	ar = gl
	bq = e
	a3 = am
	br = dI
cN:
	pK = m.G1
	if pK == 0 {
		goto cO
	}
cP:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(f == 31) != 0 {
		goto cQ
	}
o:
	pN = m.G1
	if pN == 0 {
		goto cR
	}
	gw = ar
cS:
	pO = m.G1
	if pO == 0 {
		goto cT
	}
	dK = gw
cU:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(f == 32) != 0 {
		goto cV
	}
	dL = dK
cW:
	pU = m.G1
	if dL != 0 {
		goto cX
	}
	iW = 1
cY:
	if iW == 0 {
		dM = dL
		b0 = an
		goto p
	}
	bZ = dL
q:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(f == 33) != 0 {
		goto cZ
	}
	iX = an
c0:
	dM = bZ
	b0 = iX
p:
	pY = m.G1
	if pY == 0 {
		goto c1
	}
	b1 = dM
	b2 = I
	b3 = bq
	b4 = b0
	b5 = a3
	b6 = aZ
	b7 = aw
	b8 = aM
	b9 = ax
	ca = ay
	ch = aF
	cb = br
	cc = a0
	cd = a1
	ce = aN
	cf = aO
j:
	pZ = m.G1
	if pZ == 0 {
		goto c2
	}
	gx = b1
c3:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(f == 34) != 0 {
		goto c4
	}
c5:
	p3 = m.G1
	if p3 == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 72
	i5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(J)))
	i7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(J)+20))
	jc = *(*int32)(unsafe.Add(a, uint32(J)+24))
	jd = *(*int32)(unsafe.Add(a, uint32(J)+28))
	je = *(*int32)(unsafe.Add(a, uint32(J)+32))
	jf = *(*int32)(unsafe.Add(a, uint32(J)+36))
	qd = *(*float64)(unsafe.Add(a, uint32(J)+40))
	jg = *(*int32)(unsafe.Add(a, uint32(J)+48))
	jh = *(*int32)(unsafe.Add(a, uint32(J)+52))
	ji = *(*int32)(unsafe.Add(a, uint32(J)+56))
	jj = *(*int32)(unsafe.Add(a, uint32(J)+60))
	jk = *(*int32)(unsafe.Add(a, uint32(J)+64))
	jl = *(*int32)(unsafe.Add(a, uint32(J)+68))
	c = i6
	az = i7
	e = i8
	gI = i9
	gJ = ja
	gK = jb
	dQ = jc
	ci = jd
	dR = jl
	cj = je
	dS = jf
	dN = qd
	dT = jg
	dU = jh
	ck = ji
	dV = jj
	dW = jk
	goto K
a:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = w
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 4
	p9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(p9)))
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
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 72
	m.StepsLeft = b
	return 0
L:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	f = js
	goto M
N:
	ju = m.G0
	gL = ju - 176
	m.G0 = gL
	gM = 0
	cl = base.B2i32(c < gM)
	d = gL
	cm = gM
	goto O
P:
	if cl != 0 {
		cT = az
		cU = cl
		cV = cm
		cW = dQ
		cX = ci
		cY = dR
		cZ = cj
		c0 = dS
		dO = dN
		c1 = dT
		c2 = dU
		c3 = ck
		c4 = dV
		c5 = dW
		goto u
	}
	cn = 2
	if c != 0 {
		goto c7
	}
	bu = cm
	dX = cn
c8:
	if uint32(c) <= uint32(bu) {
		dY = cn
		bv = bu
		goto c9
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bu<<2+az)))
	dY = jx
	bv = bu + 1
c9:
	if uint32(c) <= uint32(bv) {
		goto da
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bv<<2+az)))
	dZ = jy
	bw = bv + 1
db:
	if uint32(c) <= uint32(bw) {
		goto dc
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bw<<2+az)))
	d0 = jz
	bx = bw + 1
dd:
	gN = base.B2i32(uint32(bx) < uint32(c))
	if gN == 0 {
		goto de
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bx<<2+az)))
	d1 = jA
	a5 = bx + 1
df:
	if uint32(c) <= uint32(a5) {
		goto dg
	}
	gO = a5 << 2
	jB = *(*int32)(unsafe.Add(a, uint32(gO+az)))
	gP = gO
	d2 = jB
	co = a5 + 1
dh:
	jC = base.B2i32(co != c)
	if co != c {
		cT = jC
		cU = co
		cV = a5
		cW = gP
		cX = ci
		cY = d1
		cZ = cj
		c0 = dX
		dO = dN
		c1 = d0
		c2 = dY
		c3 = ck
		c4 = dZ
		c5 = d2
		goto u
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = a6
	gQ = 1
	aA = c
	ag = a6
	gR = c - gQ
	F = a6
	V = a6
	W = gQ
	B = d1
	E = a6
	D = dX
	aE = float64(2.299161e+06)
	y = d0
	z = dY
	G = a6
	A = dZ
	C = d2
	goto Q
c7:
	jw = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = 1
	dX = jw
	goto c8
da:
	dZ = 2
	bw = bv
	goto db
dc:
	d0 = cn
	bx = bw
	goto dd
de:
	d1 = 2
	a5 = bx
	goto df
dg:
	gP = gN
	d2 = cn
	co = a5
	goto dh
R:
	switch gR {
	case 0:
		ai = c
		aj = aA
		Y = ag
		L = F
		f2 = V
		bl = W
		Z = B
		aa = E
		aL = D
		af = aE
		ab = y
		bm = z
		au = G
		ac = A
		ad = C
		goto v
	case 1:
		bL = aA
		aJ = ag
		aB = F
		S = V
		T = W
		U = aE
		K = G
		goto g
	case 2:
		bK = aA
		aI = ag
		X = V
		ah = W
		ae = aE
		goto e
	case 3:
		hj = aA
		at = aE
		goto ai
	case 4:
		ct = aA
		bt = aE
		goto l
	case 5:
	default:
		fS = c
		ig = aA
		fT = ag
		fU = F
		fV = V
		ih = W
		fW = B
		ii = E
		ij = D
		i0 = aE
		fX = y
		ik = z
		fY = G
		fZ = A
		f0 = C
		goto b0
	}
	goto S
T:
	gT = 0
	jF = m.G1
	if jF == 2 {
		goto di
	}
	R = C
	gU = gT
	a4 = float64(0)
dj:
	jM = m.G1
	if jM == 2 {
		goto dk
	}
	a7 = gT
dl:
	jT = m.G1
	if jT != 0 {
		goto dm
	}
	d4 = base.B2i32(R == 0)
dn:
	jU = m.G1
	if jU == 0 {
		goto do
	}
	d5 = d4
dp:
	jW = m.G1
	gX = 0
	if base.B2i32(jW == gX)|base.B2i32(a7 == gX) != 0 {
		goto dq
	}
dr:
	jY = m.G1
	if jY == 0 {
		goto ds
	}
	gY = d5
dt:
	jZ = m.G1
	if jZ == 0 {
		goto du
	}
	a8 = gY
dv:
	j1 = m.G1
	if j1 == 0 {
		goto dw
	}
dx:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(a7 == 1) != 0 {
		goto dy
	}
	gy = a4
dz:
	j4 = m.G1
	if j4 == 0 {
		goto dA
	}
	gz = gy
dB:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(a7 == 2) != 0 {
		goto dC
	}
	gA = gz
dD:
	j7 = m.G1
	if j7 == 0 {
		goto dE
	}
	gB = gA
dF:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(a7 == 3) != 0 {
		goto dG
	}
dH:
	ka = m.G1
	if ka == 0 {
		goto dI
	}
	iY = gB
dJ:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(a7 == 4) != 0 {
		goto dK
	}
	g1 = R
dL:
	ke = m.G1
	if ke == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ko = m.G1
	if ko == 1 {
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
		x = aE
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 0
		goto a
	}
	as = bs
	goto U
di:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 16
	jJ = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(d3)))
	qe = *(*float64)(unsafe.Add(a, uint32(d3)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	R = jK
	gU = jL
	a4 = qe
	goto dj
c:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = bz
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = R
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = by
	*(*float64)(unsafe.Add(a, uint32(d6)+8)) = cg
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 16
	bs = float64(0)
	goto b
dk:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	a7 = jS
	goto dl
dm:
	d4 = gU
	goto dn
do:
	if d4 == 0 {
		goto dN
	}
dO:
	gV = 0
	gW = base.B2i32(R&1 == gV)
	if gW == gV {
		goto dP
	}
	d5 = gW
	goto dp
dN:
	jV = base.B2i32(R&3 == 0)
	if R&3 == 0 {
		gY = jV
		goto dt
	}
	goto dO
dP:
	bs = base.F64_convert_i32_s(R >> 1)
	goto b
dq:
	m.StepsLeft = b - 1
	Fn5098(m, R, 25187701)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		by = d5
		cg = a4
		bz = 0
		goto c
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	j0 = *(*int32)(unsafe.Add(a, uint32(R)))
	a8 = j0&31 - 4
	goto dv
dw:
	switch a8 {
	case 0:
		goto dQ
	case 1:
		gB = a4
		goto dF
	default:
		iY = a4
		goto dJ
	case 6:
	case 11:
		gz = a4
		goto dB
	}
	goto dx
dQ:
	qf = *(*float64)(unsafe.Add(a, uint32(R+12)))
	bs = qf
	goto b
dy:
	m.StepsLeft = b - 1
	qg = Fn4233(m, R)
	a = m.M
	b = m.StepsLeft
	gZ = 1
	j3 = m.G1
	if j3 == gZ {
		by = a8
		cg = a4
		bz = gZ
		goto c
	}
	gy = qg
	goto dz
dA:
	bs = gy
	goto b
dC:
	m.StepsLeft = b - 1
	qh = Fn7645(m, R)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		by = a8
		cg = gz
		bz = 2
		goto c
	}
	gA = qh
	goto dD
dE:
	bs = gA
	goto b
dG:
	m.StepsLeft = b - 1
	Fn5098(m, R, 25187701)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		by = a8
		cg = gB
		bz = 3
		goto c
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	g0 = 4
	m.StepsLeft = b - 1
	kc = Fn7622(m, R, g0, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		by = a8
		cg = iY
		bz = g0
		goto c
	}
	g1 = kc
	goto dL
dM:
	qi = *(*float64)(unsafe.Add(a, uint32(g1+12)))
	bs = qi
	goto b
V:
	g2 = base.F64_ne(as, as)
	if g2 != 0 {
		d7 = g2
		goto x
	}
	g3 = base.F64_eq(base.F64_abs(as), math.Float64frombits(uint64(0x7ff0000000000000)))
	if g3 != 0 {
		ct = g3
		bt = as
		goto l
	}
	g4 = base.F64_lt(as, float64(2.298874e+06))
	if g4 != 0 {
		d7 = g4
		goto x
	}
	g5 = base.B2i32(base.F64_gt(as, float64(2.426355e+06)) == 0)
	if base.F64_gt(as, float64(2.426355e+06)) == 0 {
		ct = g5
		bt = as
		goto l
	}
	d7 = g5
x:
	d8 = d7
	goto W
X:
	bA = 0
	kr = m.G1
	if kr == 2 {
		goto dR
	}
	bC = 25288944
	a9 = bA
	g6 = bA
	g7 = bA
	d9 = bA
dS:
	kB = m.G1
	if kB == 2 {
		goto dT
	}
	cp = bA
dU:
	kI = m.G1
	if kI == 0 {
		goto dV
	}
	ea = g6
	aG = g7
dW:
	kM = m.G1
	if kM == 0 {
		goto dX
	}
	cq = ea
dY:
	kN = m.G1
	g9 = 0
	if base.B2i32(kN == g9)|base.B2i32(cp == g9) != 0 {
		goto dZ
	}
	cr = cq
d0:
	kQ = m.G1
	if kQ == 0 {
		goto d1
	}
	cs = d9
d2:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(cp == 1) != 0 {
		goto d3
	}
	eb = a9
d4:
	kV = m.G1
	if kV == 0 {
		goto d5
	}
	ec = bC
	ed = eb
	ee = cr
d6:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(cp == 2) != 0 {
		goto d7
	}
y:
	k1 = m.G1
	if k1 == 0 {
		goto d8
	}
z:
	hc = 1
	lb = m.G1
	if lb == hc {
		g = c
		h = d8
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		x = as
		r = y
		s = z
		t = G
		u = A
		v = C
		w = hc
		goto a
	}
	goto Y
dR:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 20
	kv = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bB)))
	kx = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	kA = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = kw
	a9 = kA
	g6 = kx
	g7 = ky
	d9 = kz
	goto dS
r:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = ej
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ef
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = ei
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 20
	goto z
dT:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	cp = kH
	goto dU
dV:
	kJ = m.G0
	g8 = kJ - 16
	m.G0 = g8
	m.StepsLeft = b - 1
	kK = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	ea = base.B2i32(kL&-3 == 0)
	aG = g8
	goto dW
dX:
	if ea != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a9
	cq = aG + 8
	goto dY
dZ:
	m.StepsLeft = b - 1
	kO = Fn11098(m, cq)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		ef = bC
		eg = a9
		eh = cq
		ei = d9
		ej = 0
		goto r
	}
	cr = kO
	goto d0
d1:
	kR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	cs = kR
	goto d2
d3:
	m.StepsLeft = b - 1
	kT = Fn5044(m, 0, cr, cs, bC, a9)
	a = m.M
	b = m.StepsLeft
	ha = 1
	kU = m.G1
	if kU == ha {
		ef = bC
		eg = a9
		eh = cr
		ei = cs
		ej = ha
		goto r
	}
	eb = kT
	goto d4
d5:
	kW = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eb
	kX = *(*int32)(unsafe.Add(a, _consts[12]))
	ec = kW
	ed = kX
	ee = aG + 12
	goto d6
d7:
	hb = 1
	m.StepsLeft = b - 1
	kZ = Fn10953(m, ec, ed, hb, ee)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == hb {
		ef = ec
		eg = ed
		eh = ee
		ei = cs
		ej = 2
		goto r
	}
	goto y
d8:
	m.G0 = aG + 16
	goto z
Z:
	iZ = as
	goto aa
ab:
	cu = ct
	goto ac
ad:
	m.StepsLeft = b - 1
	lf = Fn500(m, B, cu)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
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
		x = bt
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 2
		goto a
	}
	cv = lf
	goto ae
af:
	if cv != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	goto ag
ah:
	bE = 0
	lj = m.G1
	if lj == 2 {
		goto d9
	}
	bG = 25288999
	ba = bE
	hd = bE
	he = bE
	ek = bE
ea:
	lt = m.G1
	if lt == 2 {
		goto eb
	}
	cw = bE
ec:
	lA = m.G1
	if lA == 0 {
		goto ed
	}
	el = hd
	aH = he
ee:
	lE = m.G1
	if lE == 0 {
		goto ef
	}
	cx = el
eg:
	lF = m.G1
	hg = 0
	if base.B2i32(lF == hg)|base.B2i32(cw == hg) != 0 {
		goto eh
	}
	cy = cx
ei:
	lI = m.G1
	if lI == 0 {
		goto ej
	}
	cz = ek
ek:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(cw == 1) != 0 {
		goto el
	}
	em = ba
em:
	lN = m.G1
	if lN == 0 {
		goto en
	}
	en = bG
	eo = em
	ep = cy
eo:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(cw == 2) != 0 {
		goto ep
	}
A:
	lT = m.G1
	if lT == 0 {
		goto eq
	}
B:
	l6 = m.G1
	if l6 == 1 {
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
		x = bt
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 3
		goto a
	}
	goto t
d9:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 20
	ln = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(bF)))
	lp = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	ls = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = lo
	ba = ls
	hd = lp
	he = lq
	ek = lr
	goto ea
s:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = eu
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = eq
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = et
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 20
	goto B
eb:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	cw = lz
	goto ec
ed:
	lB = m.G0
	hf = lB - 16
	m.G0 = hf
	m.StepsLeft = b - 1
	lC = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	el = base.B2i32(lD&-3 == 0)
	aH = hf
	goto ee
ef:
	if el != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ba
	cx = aH + 8
	goto eg
eh:
	m.StepsLeft = b - 1
	lG = Fn11098(m, cx)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		eq = bG
		er = ba
		es = cx
		et = ek
		eu = 0
		goto s
	}
	cy = lG
	goto ei
ej:
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	cz = lJ
	goto ek
el:
	m.StepsLeft = b - 1
	lL = Fn5044(m, 0, cy, cz, bG, ba)
	a = m.M
	b = m.StepsLeft
	hh = 1
	lM = m.G1
	if lM == hh {
		eq = bG
		er = ba
		es = cy
		et = cz
		eu = hh
		goto s
	}
	em = lL
	goto em
en:
	lO = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = em
	lP = *(*int32)(unsafe.Add(a, _consts[12]))
	en = lO
	eo = lP
	ep = aH + 12
	goto eo
ep:
	hi = 1
	m.StepsLeft = b - 1
	lR = Fn10953(m, en, eo, hi, ep)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == hi {
		eq = en
		er = eo
		es = ep
		et = cz
		eu = 2
		goto s
	}
	goto A
eq:
	m.G0 = aH + 16
	goto B
aj:
	l8 = *(*int32)(unsafe.Add(a, _consts[4]))
	cA = l8
	goto ak
al:
	m.StepsLeft = b - 1
	ma = Fn7598(m, y, cA)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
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
		x = at
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 4
		goto a
	}
	cB = ma
	goto am
an:
	md = base.B2i32(cB&-3 == 0)
	if cB&-3 == 0 {
		h7 = md
		eF = ag
		eG = F
		eH = V
		eI = W
		eJ = B
		eK = E
		eL = D
		gC = at
		eM = y
		eN = z
		eO = G
		eP = A
		eQ = C
		goto bq
	}
	cC = d + 172
	goto ao
ap:
	m.StepsLeft = b - 1
	mf = Fn501(m, y, cC)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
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
		x = at
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 5
		goto a
	}
	bb = mf
	goto aq
ar:
	bI = ag
	goto as
au:
	m.StepsLeft = b - 1
	mk = Fn7407(m, bb)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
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
		x = at
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 6
		goto a
	}
	hl = mk
	goto av
aw:
	hm = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ev = base.B2i32(hm == 0)
	ak = hm
	goto ax
ay:
	if ev != 0 {
		goto C
	}
	if ak&3 != 0 {
		goto C
	}
	mo = *(*int32)(unsafe.Add(a, uint32(ak)))
	bc = bI
	hr = mo & 31
er:
	hs = hr - 10
	switch hs {
	case 0:
		bJ = hs
		be = bc
		goto d
	default:
	case 5:
		goto es
	case 11:
		goto et
	}
eu:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 1
	mp = *(*int32)(unsafe.Add(a, _consts[7]))
	cD = mp
	bd = d + 144
	goto az
es:
	hu = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	hv = base.B2i32(hu != 1)
	if hu != 1 {
		bJ = hv
		be = bc
		goto d
	}
	bK = hv
	aI = bc
	X = aP
	ah = 1
	ae = at
	goto e
et:
	ht = base.B2i32(2 <= uint32(ak))
	if 2 <= uint32(ak) {
		bJ = ht
		be = bc
		goto d
	}
	bK = ht
	aI = bc
	X = aP
	ah = 1
	ae = at
	goto e
C:
	hn = base.I32_rotl(ak, int32(31))
	ho = base.B2i32(5 < uint32(hn))
	hp = 1
	if hp<<(uint(hn)%32)&43 != 0 {
		goto ev
	}
	hq = hp
ew:
	if hq == 0 {
		goto eu
	}
	bc = ho
	hr = ak&1 | 20
	goto er
ev:
	hq = ho
	goto ew
aA:
	hw = 1
	m.StepsLeft = b - 1
	mr = Fn10834(m, ak, cD, hw, bd)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == hw {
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
		x = at
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 7
		goto a
	}
	cE = mr
	goto aB
aC:
	hx = base.B2i32(cE == 0)
	if cE == 0 {
		bJ = hx
		be = bd
		goto d
	}
	bK = hx
	aI = bd
	X = aP
	ah = 1
	ae = at
	goto e
aD:
	qj = *(*float64)(unsafe.Add(a, _consts[13]))
	ew = base.F64_lt(qj, base.F64_convert_i32_u(c))
	if ew != 0 {
		h8 = c
		eR = ew
		eS = be
		eT = F
		eU = aP
		eV = ak
		eW = B
		eX = E
		eY = D
		gD = at
		eZ = y
		e0 = z
		e1 = G
		e2 = A
		e3 = C
		goto bw
	}
	hy = ew
	goto aE
aF:
	mw = *(*int32)(unsafe.Add(a, _consts[4]))
	cF = mw
	goto aG
aH:
	m.StepsLeft = b - 1
	my = Fn7598(m, A, cF)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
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
		x = ae
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 8
		goto a
	}
	cG = my
	goto aI
aJ:
	mB = base.B2i32(cG&-3 == 0)
	if cG&-3 == 0 {
		h9 = c
		ia = mB
		e4 = aI
		e5 = F
		e6 = X
		e7 = ah
		e8 = B
		e9 = E
		fa = D
		gE = ae
		fb = y
		fc = z
		fd = G
		fe = A
		ff = C
		goto bC
	}
	cH = d + 172
	goto aK
aL:
	m.StepsLeft = b - 1
	mD = Fn502(m, A, cH)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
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
		x = ae
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 9
		goto a
	}
	bf = mD
	goto aM
aN:
	cI = aI
	goto aO
aQ:
	m.StepsLeft = b - 1
	mI = Fn7407(m, bf)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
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
		x = ae
		r = y
		s = z
		t = G
		u = A
		v = C
		w = 10
		goto a
	}
	hA = mI
	goto aR
aS:
	hB = *(*int32)(unsafe.Add(a, uint32(d)+172))
	O = hB
	ex = base.B2i32(hB == 0)
	goto aT
aU:
	if ex != 0 {
		goto D
	}
	if O&3 != 0 {
		goto D
	}
	mM = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = mM & 31
ex:
	hE = aR - 10
	switch hE {
	case 0:
		bh = hE
		bi = aR
		goto f
	default:
	case 5:
		goto ey
	case 11:
		goto ez
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 1
	mN = *(*int32)(unsafe.Add(a, _consts[7]))
	cJ = mN
	bg = d + 128
	goto aV
ey:
	hG = *(*int32)(unsafe.Add(a, uint32(O+12)))
	hH = base.B2i32(hG != 1)
	if hG != 1 {
		bh = hH
		bi = aR
		goto f
	}
	bL = O
	aJ = hH
	aB = aR
	S = X
	T = ah
	U = ae
	K = aQ
	goto g
ez:
	hF = base.B2i32(2 <= uint32(O))
	if 2 <= uint32(O) {
		bh = hF
		bi = aR
		goto f
	}
	bL = O
	aJ = hF
	aB = aR
	S = X
	T = ah
	U = ae
	K = aQ
	goto g
D:
	hC = base.I32_rotl(O, int32(31))
	if int32(1)<<(uint(hC)%32)&43 != 0 {
		goto eB
	}
	hD = 0
eC:
	if hD != 0 {
		goto eA
	}
	aR = O&1 | 20
	goto ex
eB:
	hD = base.B2i32(uint32(hC) <= 5)
	goto eC
aW:
	hI = 1
	m.StepsLeft = b - 1
	mP = Fn10834(m, O, cJ, hI, bg)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == hI {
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
		x = ae
		r = y
		s = z
		t = aQ
		u = A
		v = C
		w = 11
		goto a
	}
	cK = mP
	goto aX
aY:
	hJ = base.B2i32(cK == 0)
	if cK == 0 {
		bh = hJ
		bi = bg
		goto f
	}
	bL = O
	aJ = hJ
	aB = bg
	S = X
	T = ah
	U = ae
	K = aQ
	goto g
aZ:
	hK = base.B2i32(4 <= uint32(c))
	if 4 <= uint32(c) {
		ib = c
		fg = hK
		fh = bh
		fi = bi
		fj = X
		fk = O
		fl = B
		fm = E
		fn = D
		gF = ae
		fo = y
		fp = z
		fq = aQ
		fr = A
		fs = C
		goto bI
	}
	hL = hK
	hM = O
	goto a0
a1:
	mU = *(*int32)(unsafe.Add(a, _consts[4]))
	cL = mU
	goto a2
a3:
	m.StepsLeft = b - 1
	mW = Fn7598(m, z, cL)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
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
		x = U
		r = y
		s = z
		t = K
		u = A
		v = C
		w = 12
		goto a
	}
	cM = mW
	goto a4
a5:
	mZ = base.B2i32(cM&-3 == 0)
	if cM&-3 == 0 {
		ic = c
		id = mZ
		ft = aJ
		fu = aB
		fv = S
		fw = T
		fx = B
		fy = E
		fz = D
		gG = U
		fA = y
		fB = z
		fC = K
		fD = A
		fE = C
		goto bO
	}
	cN = d + 172
	goto a6
a7:
	m.StepsLeft = b - 1
	m1 = Fn503(m, z, cN)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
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
		x = U
		r = y
		s = z
		t = K
		u = A
		v = C
		w = 13
		goto a
	}
	bj = m1
	goto a8
a9:
	cO = aJ
	goto ba
bc:
	m.StepsLeft = b - 1
	m6 = Fn7407(m, bj)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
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
		x = U
		r = y
		s = z
		t = K
		u = A
		v = C
		w = 14
		goto a
	}
	hO = m6
	goto bd
be:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	P = hP
	ey = base.B2i32(hP == 0)
	goto bf
bg:
	if ey != 0 {
		goto E
	}
	if P&3 != 0 {
		goto E
	}
	na = *(*int32)(unsafe.Add(a, uint32(P)))
	bk = E
	hU = na & 31
eD:
	hV = hU - 10
	switch hV {
	case 0:
		cR = hV
		cS = bk
		goto n
	default:
	case 5:
		goto eE
	case 11:
		goto eF
	}
eG:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	nb = *(*int32)(unsafe.Add(a, _consts[7]))
	cP = nb
	bM = d + 112
	goto bh
eE:
	hX = *(*int32)(unsafe.Add(a, uint32(P+12)))
	hY = base.B2i32(hX != 1)
	if hX != 1 {
		cR = hY
		cS = bk
		goto n
	}
	dg = c
	dh = P
	di = hY
	dj = aK
	bN = S
	bO = T
	dk = B
	dl = bk
	dm = D
	dP = U
	dn = y
	do = z
	bP = K
	dp = A
	dq = C
	goto m
eF:
	hW = base.B2i32(uint32(P) < 2)
	if uint32(P) < 2 {
		dg = c
		dh = P
		di = hW
		dj = aK
		bN = S
		bO = T
		dk = B
		dl = bk
		dm = D
		dP = U
		dn = y
		do = z
		bP = K
		dp = A
		dq = C
		goto m
	}
	cR = hW
	cS = bk
	goto n
E:
	hQ = base.I32_rotl(P, int32(31))
	hR = base.B2i32(5 < uint32(hQ))
	hS = 1
	if hS<<(uint(hQ)%32)&43 != 0 {
		goto eH
	}
	hT = hS
eI:
	if hT == 0 {
		goto eG
	}
	bk = hR
	hU = P&1 | 20
	goto eD
eH:
	hT = hR
	goto eI
bi:
	hZ = 1
	m.StepsLeft = b - 1
	nd = Fn10834(m, P, cP, hZ, bM)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == hZ {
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
		x = U
		r = y
		s = z
		t = K
		u = A
		v = C
		w = 15
		goto a
	}
	cQ = nd
	goto bj
bk:
	h0 = nf
	goto bl
bm:
	h1 = base.B2i32(3 <= uint32(c))
	if 3 <= uint32(c) {
		ie = c
		fF = P
		fG = K
		fH = aK
		fI = h1
		fJ = T
		fK = B
		fL = S
		fM = D
		gH = U
		fN = y
		fO = z
		fP = K
		fQ = A
		fR = C
		goto bU
	}
	ai = c
	aj = P
	Y = K
	L = aK
	f2 = h1
	bl = T
	Z = B
	aa = S
	aL = D
	af = U
	ab = y
	bm = z
	au = K
	ac = A
	ad = C
	goto v
bn:
	h2 = 0
	ni = m.G1
	if ni == 2 {
		goto eJ
	}
	c6 = c
	eA = h2
	eB = 6
eK:
	nq = m.G1
	if nq == 2 {
		goto eL
	}
	eC = h2
eM:
	nx = m.G1
	h3 = 0
	if base.B2i32(nx == h3)|base.B2i32(eC == h3) != 0 {
		goto eN
	}
	eD = c6
eO:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(eC == 1) != 0 {
		goto eP
	}
eQ:
	nC = m.G1
	if nC == 0 {
		goto eR
	}
eS:
	nM = m.G1
	if nM == 1 {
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
		x = dO
		r = c1
		s = c2
		t = c3
		u = c4
		v = c5
		w = 16
		goto a
	}
	goto bo
eJ:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 12
	nm = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(nm)))
	nn = *(*int32)(unsafe.Add(a, uint32(ez)))
	no = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	np = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	c6 = nn
	eA = no
	eB = np
	goto eK
F:
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = h6
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 4
	nI = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = h5
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = eB
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 12
	goto eS
eL:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	eC = nw
	goto eM
eN:
	m.StepsLeft = b - 1
	ny = Fn10800(m, c6, eA, eB)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		h5 = c6
		h6 = 0
		goto F
	}
	eD = ny
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn5210(m, eD)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	nB = m.G1
	if nB == h4 {
		h5 = eD
		h6 = h4
		goto F
	}
	goto eQ
eR:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25282329
	nP = *(*int32)(unsafe.Add(a, _consts[6]))
	c7 = nP
	c8 = d + 16
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5036(m, c7, 25360572, c8)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		g = c7
		h = c8
		i = e
		j = eF
		k = eG
		l = eH
		n = eI
		o = eJ
		p = eK
		q = eL
		x = gC
		r = eM
		s = eN
		t = eO
		u = eP
		v = eQ
		w = 17
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	nU = *(*int32)(unsafe.Add(a, _consts[14]))
	c9 = nU
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5036(m, c9, 25230642, 0)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		g = c9
		h = eR
		i = e
		j = eS
		k = eT
		l = eU
		n = eV
		o = eW
		p = eX
		q = eY
		x = gD
		r = eZ
		s = e0
		t = e1
		u = e2
		v = e3
		w = 18
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25257951
	nZ = *(*int32)(unsafe.Add(a, _consts[6]))
	da = nZ
	db = d + 32
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5036(m, da, 25360572, db)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		g = da
		h = db
		i = e
		j = e4
		k = e5
		l = e6
		n = e7
		o = e8
		p = e9
		q = fa
		x = gE
		r = fb
		s = fc
		t = fd
		u = fe
		v = ff
		w = 19
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	n4 = *(*int32)(unsafe.Add(a, _consts[14]))
	dc = n4
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5036(m, dc, 25230642, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		g = dc
		h = fg
		i = e
		j = fh
		k = fi
		l = fj
		n = fk
		o = fl
		p = fm
		q = fn
		x = gF
		r = fo
		s = fp
		t = fq
		u = fr
		v = fs
		w = 20
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25209211
	n9 = *(*int32)(unsafe.Add(a, _consts[6]))
	dd = n9
	de = d + 48
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5036(m, dd, 25360572, de)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		g = dd
		h = de
		i = e
		j = ft
		k = fu
		l = fv
		n = fw
		o = fx
		p = fy
		q = fz
		x = gG
		r = fA
		s = fB
		t = fC
		u = fD
		v = fE
		w = 21
		goto a
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	oe = *(*int32)(unsafe.Add(a, _consts[14]))
	df = oe
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5036(m, df, 25230642, 0)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		g = df
		h = fF
		i = e
		j = fG
		k = fH
		l = fI
		n = fJ
		o = fK
		p = fL
		q = fM
		x = gH
		r = fN
		s = fO
		t = fP
		u = fQ
		v = fR
		w = 22
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	il = 1
	f1 = 0
	gi = fS
	I = il
	gj = fT
	dC = fU
	dD = fV
	aw = f1
	aM = fW
	ax = f1
	ay = f1
	aF = float64(2.299161e+06)
	dE = fX
	bW = il
	dF = fY
	aN = fZ
	aO = f0
	goto w
b2:
	im = bO
	in = bP
	io = bN
	goto b3
b4:
	ol = *(*int32)(unsafe.Add(a, _consts[4]))
	dr = ol
	goto b5
b6:
	m.StepsLeft = b - 1
	on = Fn7598(m, aL, dr)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = dr
		n = bl
		o = Z
		p = aa
		q = aL
		x = af
		r = ab
		s = bm
		t = au
		u = ac
		v = ad
		w = 23
		goto a
	}
	f3 = on
	goto b7
b8:
	ds = f3
	goto b9
ca:
	if ds != 0 {
		f7 = ds
		f8 = bl
		f9 = aL
		ga = bm
		gb = au
		goto cn
	}
	dt = d + 172
	goto cb
cc:
	m.StepsLeft = b - 1
	os = Fn470(m, aL, dt)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = dt
		n = bl
		o = Z
		p = aa
		q = aL
		x = af
		r = ab
		s = bm
		t = au
		u = ac
		v = ad
		w = 24
		goto a
	}
	av = os
	goto cd
ce:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+172))
	f4 = base.B2i32(ip == 0)
	H = ip
	goto cf
cg:
	if f4 != 0 {
		goto G
	}
	if H&3 != 0 {
		goto G
	}
	ow = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = ow & 31
eT:
	f6 = aS - 10
	switch f6 {
	case 0:
		aT = ai
		bS = aj
		aU = f6
		aC = H
		aV = aS
		aW = av
		aX = au
		goto h
	default:
		it = aS
	case 5:
		goto eU
	case 11:
		iv = f6
		dv = aS
		dw = au
		goto cl
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	ox = *(*int32)(unsafe.Add(a, _consts[7]))
	du = ox
	bQ = it
	bn = d + 96
	goto ch
eU:
	ir = *(*int32)(unsafe.Add(a, uint32(H+12)))
	is = base.B2i32(ir != 1)
	if ir != 1 {
		aT = ai
		bS = aj
		aU = is
		aC = H
		aV = aS
		aW = av
		aX = au
		goto h
	}
	bT = ai
	al = aj
	bo = is
	bU = H
	bp = aS
	ao = av
	ap = au
	goto i
G:
	f5 = base.I32_rotl(H, int32(31))
	if int32(1)<<(uint(f5)%32)&43 != 0 {
		goto eW
	}
	iq = 0
eX:
	if iq != 0 {
		it = f5
		goto eV
	}
	aS = H&1 | 20
	goto eT
eW:
	iq = base.B2i32(uint32(f5) <= 5)
	goto eX
ci:
	iu = 1
	m.StepsLeft = b - 1
	oz = Fn10834(m, H, du, iu, bn)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == iu {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = du
		n = H
		o = Z
		p = aa
		q = bQ
		x = af
		r = ab
		s = av
		t = bn
		u = ac
		v = ad
		w = 25
		goto a
	}
	bR = oz
	goto cj
ck:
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
cm:
	iw = base.B2i32(2 <= uint32(H))
	if 2 <= uint32(H) {
		aT = ai
		bS = aj
		aU = iw
		aC = H
		aV = dv
		aW = av
		aX = dw
		goto h
	}
	bT = ai
	al = aj
	bo = iw
	bU = H
	bp = dv
	ao = av
	ap = dw
	goto i
co:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25284613
	oE = *(*int32)(unsafe.Add(a, _consts[6]))
	dx = oE
	dy = d - -64
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5036(m, dx, 25360572, dy)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		g = dx
		h = dy
		i = e
		j = Y
		k = L
		l = f7
		n = f8
		o = Z
		p = aa
		q = f9
		x = af
		r = ab
		s = ga
		t = gb
		u = ac
		v = ad
		w = 26
		goto a
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	oJ = base.B2i32(uint32(aT) < 2)
	if uint32(aT) < 2 {
		bT = oJ
		al = aC
		bo = aU
		bU = aC
		bp = aV
		ao = aW
		ap = aX
		goto i
	}
	oK = *(*int32)(unsafe.Add(a, _consts[14]))
	dz = oK
	gc = aC
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5036(m, dz, 25230642, 0)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		g = dz
		h = gc
		i = e
		j = Y
		k = L
		l = aU
		n = aC
		o = Z
		p = aa
		q = aV
		x = af
		r = ab
		s = aW
		t = aX
		u = ac
		v = ad
		w = 27
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	if L < 0 {
		goto eY
	}
	aq = L
eZ:
	oP = base.B2i32(24 < uint32(aq))
	if 24 < uint32(aq) {
		b1 = oP
		b2 = al
		b3 = e
		b4 = Y
		b5 = L
		b6 = bo
		b7 = aq
		b8 = Z
		b9 = aa
		ca = bp
		ch = af
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		goto j
	}
	bV = base.B2i32(Y < 0)
	if Y < 0 {
		goto e0
	}
	aD = Y
e1:
	oQ = base.B2i32(59 < uint32(aD))
	if 59 < uint32(aD) {
		b1 = oQ
		b2 = al
		b3 = e
		b4 = Y
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aa
		ca = aD
		ch = af
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		goto j
	}
	dA = base.B2i32(aa < 0)
	if aa < 0 {
		goto e2
	}
	aY = aa
e3:
	oR = base.B2i32(59 < uint32(aY))
	if 59 < uint32(aY) {
		b1 = oR
		b2 = al
		b3 = e
		b4 = dA
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aY
		ca = aD
		ch = af
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		goto j
	}
	oS = base.B2i32(aq != 24)
	if aq != 24 {
		gi = oS
		I = al
		gj = dA
		dC = L
		dD = bV
		aw = aq
		aM = Z
		ax = aY
		ay = aD
		aF = af
		dE = ab
		bW = ao
		dF = ap
		aN = ac
		aO = ad
		goto w
	}
	ix = aY | aD
	if ix != 0 {
		b1 = ix
		b2 = al
		b3 = e
		b4 = dA
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aY
		ca = aD
		ch = af
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 3
	dB = d + 80
	gd = dA
	ge = bV
	gf = aq
	gg = 0
	gh = aD
	goto cz
eY:
	aq = L + 24
	goto eZ
e0:
	aD = Y + 60
	goto e1
e2:
	aY = aa + 60
	goto e3
cA:
	iy = 1
	m.StepsLeft = b - 1
	oU = Fn10834(m, al, 43, iy, dB)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == iy {
		g = dB
		h = al
		i = e
		j = gd
		k = L
		l = ge
		n = gf
		o = Z
		p = gg
		q = gh
		x = af
		r = ab
		s = ao
		t = ap
		u = ac
		v = ad
		w = 28
		goto a
	}
	iz = oU
	goto cB
cC:
	iA = 0
	iB = iA
	iC = iA
	goto cD
cE:
	dG = d + 164
	dH = d + 160
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn471(m, bW, dG, dH)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		g = dG
		h = I
		i = e
		j = dH
		k = dC
		l = dD
		n = aw
		o = aM
		p = ax
		q = ay
		x = aF
		r = dE
		s = bW
		t = dF
		u = aN
		v = aO
		w = 29
		goto a
	}
	goto cH
cI:
	iD = aw * 3600
	iE = *(*int32)(unsafe.Add(a, uint32(d)+168))
	gk = iD + (ax + ay*60) - iE
	o1 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	o2 = *(*int32)(unsafe.Add(a, uint32(d)+164))
	gl = gk
	gm = iD
	am = o2
	aZ = o1
	dI = base.B2i32(0 <= gk)
	a0 = iE
	a1 = base.B2i32(86399 < uint32(gk))
	goto cJ
cK:
	gn = 0
	o4 = m.G1
	if o4 == 2 {
		goto e4
	}
	gp = e
	gq = 36
	dJ = 25600628
	iF = gn
	iG = gn
e5:
	pe = m.G1
	if pe == 2 {
		goto e6
	}
	iH = gn
e7:
	pl = m.G1
	if pl == 0 {
		goto e8
	}
	gs = iF
	gt = iG
e9:
	pq = m.G1
	iJ = 0
	if base.B2i32(pq == iJ)|base.B2i32(iH == iJ) != 0 {
		goto fa
	}
	iK = dJ
fb:
	pt = m.G1
	if pt == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	pD = m.G1
	if pD == 1 {
		g = gl
		h = I
		i = e
		j = gm
		k = am
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		x = aF
		r = dI
		s = a0
		t = a1
		u = aN
		v = aO
		w = 30
		goto a
	}
	an = iL
	goto cL
e4:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 20
	o8 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(bX)))
	pa = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	gp = o9
	gq = pa
	dJ = pb
	iF = pd
	iG = pc
	goto e5
fd:
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = 0
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 4
	pz = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = gp
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = gs
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 20
	iL = 0
	goto H
e6:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	iH = pk
	goto e7
e8:
	pm = m.G0
	gr = pm - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	iI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gr)+12)) = iI
	pn = *(*int32)(unsafe.Add(a, uint32(iI+28)))
	po = *(*int32)(unsafe.Add(a, uint32(pn+12)))
	pp = *(*int32)(unsafe.Add(a, uint32(po+328)))
	gs = pp
	gt = gr
	goto e9
fa:
	m.StepsLeft = b - 1
	pr = Fn5613(m, gs, gp, gq, dJ)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		goto fd
	}
	iK = pr
	goto fb
fc:
	m.G0 = gt + 16
	iL = iK
	goto H
cM:
	iM = an + 20
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if pF&1 == 0 {
		goto fe
	}
	gu = iM
ff:
	if dI != 0 {
		goto fg
	}
	iN = -1
fh:
	if am == 0 {
		a2 = am
		goto k
	}
	if am&3 != 0 {
		a2 = am
		goto k
	}
	pH = *(*int32)(unsafe.Add(a, uint32(am)))
	if pH&31 != 15 {
		a2 = am
		goto k
	}
	pI = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if pI != 3 {
		a2 = am
		goto k
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(am+12)))
	a2 = pJ
k:
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = a2
	ar = gu
	bq = base.B2i32(a2 == 0)
	a3 = a2
	br = aZ + iN
	goto cN
fe:
	pG = *(*int32)(unsafe.Add(a, uint32(iM)))
	gu = pG
	goto ff
fg:
	iN = a1
	goto fh
cO:
	if bq != 0 {
		goto o
	}
	if a3&3 != 0 {
		goto o
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn5606(m, an, a3)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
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
		x = aF
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		w = 31
		goto a
	}
	goto o
cR:
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = 1
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = gv
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = gv
	*(*int32)(unsafe.Add(a, uint32(ar))) = 137
	*(*float32)(unsafe.Add(a, uint32(ar)+12)) = base.F32_demote_f64(aF)
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ax | (ay<<6 | aw<<12)
	gw = base.B2i32(I == gv)
	goto cS
cT:
	if gw != 0 {
		goto I
	}
	if I&3 != 0 {
		goto I
	}
	pP = *(*int32)(unsafe.Add(a, uint32(I)))
	iQ = pP & 31
fi:
	iR = iQ - 10
	switch iR {
	case 0:
		bZ = iR
		goto q
	default:
	case 5:
		goto fj
	case 11:
		goto fk
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	pQ = *(*int32)(unsafe.Add(a, _consts[7]))
	dK = pQ
	goto cU
fj:
	iT = *(*int32)(unsafe.Add(a, uint32(I+12)))
	iU = base.B2i32(iT != 1)
	if iT != 1 {
		bZ = iU
		goto q
	}
	dM = iU
	b0 = an
	goto p
fk:
	iS = base.B2i32(2 <= uint32(I))
	if 2 <= uint32(I) {
		bZ = iS
		goto q
	}
	dM = iS
	b0 = an
	goto p
I:
	iO = base.I32_rotl(I, int32(31))
	if int32(1)<<(uint(iO)%32)&43 != 0 {
		goto fm
	}
	iP = 0
fn:
	if iP != 0 {
		goto fl
	}
	iQ = I&1 | 20
	goto fi
fm:
	iP = base.B2i32(uint32(iO) <= 5)
	goto fn
cV:
	iV = 1
	m.StepsLeft = b - 1
	pS = Fn10834(m, I, dK, iV, d)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == iV {
		g = dK
		h = I
		i = bq
		j = an
		k = a3
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		x = aF
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		w = 32
		goto a
	}
	dL = pS
	goto cW
cX:
	iW = pU
	goto cY
cZ:
	m.StepsLeft = b - 1
	pW = Fn398(m, an, I)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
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
		x = aF
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		w = 33
		goto a
	}
	iX = pW
	goto c0
c1:
	m.G0 = d + 176
	m.StepsLeft = b
	return b0
c2:
	p0 = *(*int32)(unsafe.Add(a, _consts[14]))
	gx = p0
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn5036(m, gx, 25260966, 0)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		g = gx
		h = b2
		i = b3
		j = b4
		k = b5
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		x = ch
		r = cb
		s = cc
		t = cd
		u = ce
		v = cf
		w = 34
		goto a
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, it, iu, iv, iw, ix, J, iy, iz, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, Q, aB, cm, fe, ff, fg, fh, cn, fi, co int32
	var cp, cq, fj, cr, cs, iN, iO, iP, iQ, iR, iS, iT, ct, iU, iV, fk int32
	var dO, fl, iW, fm, ai, bG, F, bH, bI, aC, iX, fn, bJ, iY, iZ, i0 int32
	var i1, aL, i2, dP, i3, cu, dQ, fo, dR, fp, fq, fr, i4, bK, bL, i5 int32
	var fs, i6, cv, i7, bM, ft, i8, fu, i9, fv, ja, dS, dT, dU, dV, jb int32
	var jc, jd, fw, fx, fy, fz, fA, f, g, i, dW, dX, c, fB, dY, d int32
	var j, dZ, d0, d1, e, d2, h, je, jf, cw, jg, fC, cx, fD, cy, aM int32
	var a2, a3, a4, aD, jh, ji, cz, jj, fE, jk, jl, cA, jm, fF, jn, bN int32
	var cB, bO, jo, d3, jp, jq, cC, jr, d4, aE, js, jt, ju, fG, bP, fH int32
	var fI, fJ, fK, fL, d5, jv, fM, fN, fO, jw, jx, k, cD, G, d6, E int32
	var aj, D, jy, fP, jz, d7, jA, jB, jC, jD, cE, fQ, R, cF, ad, jE int32
	var jF, fR, cG, jG, jH, jI, cH, jJ, d8, cI, jK, fS, jL, jM, jN, jO int32
	var jP, fT, jQ, jR, d9, fU, jS, jT, jU, jV, jW, jX, jY, ea, jZ, fV int32
	var j0, cJ, cK, j1, fW, j2, j3, j4, j5, fX, fY, j6, fZ, j7, f0, j8 int32
	var j9, ka, kb, kc, kd, f1, ke, kf, kg, kh, ki, cL, kj, kk, f2, kl int32
	var f3, km, kn, S, f4, ko, kp, f5, f6, kq, a5, aF, a6, kr, ks, f7 int32
	var cM, cN, cO, kt, ku, kv, cP, cQ, eb, kw, kx, ky, kz, kA, kB, kC int32
	var kD, f8, f9, kE, kF, kG, ga, gb, gc, gd, cR, ec, a7, ed, ee, kH int32
	var kI, ge, kJ, gf, gg, kK, gh, ef, gi, eg, gj, gk, eh, gl, gm, gn int32
	var kL, gp, U, ae, ak, V, W, X, kM, gq, kN, aN, a8, kO, kP, kQ int32
	var kR, bQ, kS, gr, kT, kU, kV, a9, ei, ba, aO, aP, bb, aQ, kW, gs int32
	var kX, kY, kZ, k0, k1, gt, k2, k3, ej, gu, k4, k5, k6, k7, k8, k9 int32
	var la, ek, lb, gv, lc, cS, cT, ld, gw, le, lf, lg, lh, gx, gy, li int32
	var gz, lj, gA, lk, ll, lm, ln, lo, lp, gB, lq, lr, ls, lt, lu, lv int32
	var gC, el, lw, lx, ly, lz, cU, lA, lB, lC, cV, lD, gD, em, gE, en int32
	var eo, ep, eq, er, lE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, lF int32
	var gP, bR, bS, gQ, aR, af, H, T, I, lG, bT, lH, gR, lI, es, lJ int32
	var aG, al, et, lK, eu, gS, lL, gT, cW, Z, lM, lN, cX, lO, gU, gV int32
	var cY, ev, aS, lP, lQ, lR, gW, gX, lS, gY, lT, lU, cZ, bU, lV, lW int32
	var lX, c0, lY, lZ, c1, gZ, ew, g0, g1, g2, c2, ex, bc, l3, g3, l4 int32
	var l5, l6, c3, c4, c5, l7, g4, l8, l9, g5, ma, mb, g6, ey, g7, g8 int32
	var g9, ha, mc, md, bV, ez, l, am, an, me, eA, mf, c6, aT, mg, hb int32
	var mh, mi, c7, bW, mj, hc, mk, ml, c8, mm, hd, he, hf, mn, mo, mp int32
	var aH, mq, mr, eB, c9, ms, hg, mt, mu, da, db, mv, hh, mw, mx, hi int32
	var eC, eD, my, mz, hj, hk, bX, aa, ab, bY, mA, hl, aU, dc, mB, mC int32
	var mD, dd, mE, hm, mF, mG, de, bZ, mH, mI, mJ, df, mK, mL, hn, b0 int32
	var ho, mM, hp, mN, hq, b1, dg, mO, hr, hs, ht, hu, bd, be, mP, b2 int32
	var mQ, mR, eE, dh, mS, hv, mT, mU, di, dj, mV, mW, mX, aV, mY, eF int32
	var hw, eG, eH, mZ, m0, b3, hx, m1, m2, m3, b4, dk, bf, m4, m5, m6 int32
	var b5, m7, hy, m8, L, bg, ao, ap, aq, ar, m9, na, b6, b7, b8, b9 int32
	var ca, cb, nb, nc, dl, hz, dm, dn, do, dp, dq, dr, nd, ne, nf, hA int32
	var cc, aW, ds, cd, ce, cf, ng, hB, hC, aI, as, at, au, av, aw, ax int32
	var ay, nh, ni, hD, hE, eI, eJ, bh, bi, eK, bj, nj, nk, nl, nm, nn int32
	var no, cg, np, nq, nr, hF, ns, dt, nt, du, hG, eL, dv, hH, nu, nv int32
	var eM, dw, dx, ch, dy, nw, eN, nx, ny, nz, nA, nB, eO, nC, nD, nE int32
	var az, hI, hJ, nF, nG, nH, nI, nJ, nK, nL, dz, nM, nN, nO, dA, bk int32
	var nP, hK, hL, hM, hN, eP, eQ, nQ, hO, nR, nS, eR, nT, bl, eS, aJ int32
	var nU, nV, dB, nW, nX, hP, nY, dC, hQ, hR, nZ, n0, hS, n1, eT, n2 int32
	var eU, n3, n4, n5, hT, hU, n6, eV, eW, eX, eY, n7, n8, n9, oa, ob int32
	var oc, eZ, od, oe, of, ci, og, dD, oh, hV, e0, hW, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, oi, hX, hY, hZ, h0, bm, bn, bo, dE, Y, ag, h1 int32
	var dF, bp, bq, dG, br, bs, ac, bt, bu, oj, dH, ok, dI, h2, h3, ol int32
	var aX, e9, bv, om, on, oo, op, h4, fa, oq, or, dJ, dK, dL, os, ot int32
	var dM, h5, h6, ou, aY, dN, cj, ck, ov, ow, ox, fb, oy, oz, h7, aZ int32
	var a0, aK, bw, bx, a1, by, bz, aA, bA, bB, bC, bD, ah, bE, bF, oA int32
	var oB, oC, h8, h9, cl, oD, ia, oE, oF, fc, fd, oG, oH, oI, ib, N int32
	var O, oJ, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, oK, oL, oM, oN, oO, oP, K, oQ, oR, oS int32
	var ic, id, oT, ie, oU, oV, ig, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, ir, is int64
	P = 0
	it = m.G1
	if it == 2 {
		goto E
	}
	Q = l0
	aB = l1
	cm = l2
	fe = P
	ff = P
	fg = P
	fh = P
	cn = P
	fi = P
	co = P
	cp = P
	cq = P
	fj = P
	cr = P
	cs = P
F:
	iN = m.G1
	if iN == 2 {
		goto G
	}
	ct = P
H:
	iU = m.G1
	if iU == 0 {
		goto I
	}
	ai = fe
	bG = ff
	F = fg
	bH = fh
	bI = fi
	aC = fj
J:
	iX = m.G1
	if iX == 0 {
		goto K
	}
	fw = ai
	fx = bG
	fy = bH
	fz = cn
	fA = cs
L:
	f = Q
	g = aB
	i = cm
	dW = fw
	dX = fx
	c = F
	fB = fy
	dY = fz
	d = bI
	j = ct
	dZ = co
	d0 = cp
	d1 = cq
	e = aC
	d2 = cr
	h = fA
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = m.G1
	if je == 0 {
		goto N
	}
	cw = fB
O:
	jg = m.G1
	if cw != 0 {
		goto P
	}
	fC = 1
Q:
	if fC != 0 {
		goto R
	}
	bR = dW
	bS = dX
	gQ = cw
	aR = dY
	af = dZ
	H = d0
	T = d1
	I = d2
S:
	lG = m.G1
	if lG != 0 {
		goto T
	}
	bT = base.B2i32(g == 0)
U:
	lH = m.G1
	if lH == 0 {
		goto V
	}
	aG = bR
	al = bS
	et = bT
W:
	lK = m.G1
	if lK == 0 {
		goto X
	}
	cW = et
	Z = aR
Y:
	lM = m.G1
	if lM == 0 {
		goto Z
	}
	cX = cW
aa:
	lO = m.G1
	if lO == 0 {
		goto ab
	}
	cY = aG
	ev = cX
	aS = af
ac:
	lP = m.G1
	if lP == 0 {
		goto ad
	}
	cZ = cY
	bU = ev
ae:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(j == 10) != 0 {
		goto af
	}
	c0 = cZ
ag:
	lY = m.G1
	if lY == 0 {
		goto ah
	}
	g0 = c0
	g1 = bU
	g2 = Z
ai:
	c2 = g0
	ex = g1
	bc = g2
o:
	l3 = m.G1
	if l3 == 0 {
		goto aj
	}
	c3 = ex
	c4 = aS
	c5 = T
ak:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(j == 11) != 0 {
		goto al
	}
	g5 = c3
am:
	ma = m.G1
	if ma == 0 {
		goto an
	}
	g6 = bc
ao:
	ey = c2
	g7 = g5
	g8 = g6
	g9 = c4
	ha = c5
ap:
	mc = m.G1
	if mc == 0 {
		goto aq
	}
ar:
	bV = ey
	ez = g7
	l = g8
	am = g9
	an = ha
p:
	me = m.G1
	if me == 0 {
		goto as
	}
	c6 = al
	aT = ez
at:
	mg = m.G1
	if mg == 0 {
		goto au
	}
	c7 = bV
	bW = c6
av:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(j == 12) != 0 {
		goto aw
	}
	c8 = c7
ax:
	mm = m.G1
	if c8 != 0 {
		goto ay
	}
	hd = 1
az:
	if hd == 0 {
		L = c8
		bg = bW
		ao = aT
		ap = l
		aq = am
		ar = an
		goto e
	}
	he = c8
	hf = bW
aA:
	mn = m.G1
	if mn == 0 {
		goto aB
	}
	eB = he
	c9 = hf
aC:
	ms = m.G1
	if ms == 0 {
		goto aD
	}
	da = eB
	db = c9
aE:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(j == 13) != 0 {
		goto aF
	}
	hi = db
aG:
	eC = da
	eD = hi
aH:
	my = m.G1
	if my == 0 {
		goto aI
	}
	hj = eC
	hk = eD
	bX = aT
	aa = l
	ab = am
	bY = an
aJ:
	mA = m.G1
	if mA == 0 {
		goto aK
	}
	aU = hj
	dc = hk
aL:
	mB = m.G1
	if mB == 0 {
		goto aM
	}
	dd = dc
aN:
	mE = m.G1
	if mE == 0 {
		goto aO
	}
	de = aU
	bZ = dd
aP:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(j == 14) != 0 {
		goto aQ
	}
	df = de
aR:
	mK = m.G1
	if mK == 0 {
		goto aS
	}
	hn = df
aT:
	b0 = hn
	ho = bZ
aU:
	mM = m.G1
	if mM == 0 {
		goto aV
	}
	hq = ho
aW:
	b1 = b0
	dg = hq
j:
	mO = m.G1
	if mO == 0 {
		goto aX
	}
	hs = dg
aY:
	ht = b1
	hu = hs
	bd = bX
	be = bY
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = m.G1
	if mP == 0 {
		goto a0
	}
	eE = ht
	dh = hu
a1:
	mS = m.G1
	if mS == 0 {
		goto a2
	}
	di = eE
	dj = dh
a3:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(j == 15) != 0 {
		goto a4
	}
	aV = di
a5:
	mY = m.G1
	if mY == 0 {
		goto a6
	}
	hw = dj
a7:
	eG = aV
	eH = hw
a8:
	mZ = m.G1
	if mZ == 0 {
		goto a9
	}
	b3 = eG
	hx = eH
ba:
	m1 = m.G1
	if m1 == 0 {
		goto bb
	}
	b4 = hx
	dk = bd
	bf = be
bc:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(j == 16) != 0 {
		goto bd
	}
	b5 = dk
be:
	m7 = m.G1
	if b5 != 0 {
		goto bf
	}
	hy = 1
bg:
	if hy == 0 {
		ht = b3
		hu = b4
		bd = b5
		be = bf
		goto aZ
	}
	m8 = m.G1
	if m8 == 0 {
		aI = b3
		as = b4
		at = b5
		au = aa
		av = ab
		aw = H
		ax = bf
		ay = I
		goto d
	}
	L = b3
	bg = b4
	ao = b5
	ap = aa
	aq = ab
	ar = bf
e:
	m9 = m.G1
	if m9 == 0 {
		goto bh
	}
	b6 = L
	b7 = bg
	b8 = ao
	b9 = ap
	ca = aq
	cb = ar
i:
	nb = m.G1
	if nb == 0 {
		goto bi
	}
	hz = b6
bj:
	dm = hz
	dn = b7
	do = b8
	dp = b9
	dq = ca
	dr = cb
q:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(j == 17) != 0 {
		goto bk
	}
	hA = dn
bl:
	cc = dm
	aW = hA
	ds = do
	cd = dp
	ce = dq
	cf = dr
k:
	ng = m.G1
	if ng == 0 {
		goto bm
	}
	hC = ds
bn:
	aI = cc
	as = aW
	at = hC
	au = cd
	av = ce
	aw = H
	ax = cf
	ay = I
d:
	nh = m.G1
	if nh == 0 {
		goto bo
	}
	hD = aI
	hE = as
	eI = at
	eJ = au
	bh = av
	bi = aw
	eK = ax
	bj = ay
bp:
	nj = m.G1
	if nj == 0 {
		goto bq
	}
	eM = hD
	dw = hE
	dx = eI
	ch = eJ
	dy = eK
br:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(j == 18) != 0 {
		goto bs
	}
	dD = dw
bt:
	oh = m.G1
	if oh == 0 {
		goto bu
	}
	e1 = eM
	e2 = dD
	e3 = dx
	e4 = ch
	e5 = bh
	e6 = bi
	e7 = dy
	e8 = bj
r:
	oi = m.G1
	if oi == 0 {
		goto bv
	}
	hZ = e1
	h0 = e2
bw:
	bm = f
	bn = g
	bo = i
	dE = hZ
	Y = h0
	ag = c
	h1 = e3
	dF = e4
	bp = d
	bq = j
	dG = e5
	br = e6
	bs = e7
	ac = e
	bt = e8
	bu = h
bx:
	oj = m.G1
	if oj != 0 {
		goto by
	}
	dH = dE & 255
bz:
	ok = m.G1
	if ok == 0 {
		goto bA
	}
	aX = dE
	e9 = dH
	bv = dF
bB:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(bq == 19) != 0 {
		goto bC
	}
bD:
	oo = m.G1
	if oo == 0 {
		goto bE
	}
	fa = e9
bF:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(bq == 20) != 0 {
		goto bG
	}
bH:
	dJ = aX
	dK = fa
	dL = bv
l:
	os = m.G1
	if os == 0 {
		goto bI
	}
	aY = dJ
	dN = dK
	cj = dL
	ck = dG
bJ:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(bq == 21) != 0 {
		goto bK
	}
	fb = dN
bL:
	oy = m.G1
	if oy == 0 {
		goto bM
	}
	aZ = bm
	a0 = bn
	aK = bo
	bw = aY
	bx = Y
	a1 = ag
	by = fb
	bz = cj
	aA = bp
	bA = bq
	bB = ck
	bC = br
	bD = bs
	ah = ac
	bE = bt
	bF = bu
f:
	oA = m.G1
	if oA == 0 {
		goto bN
	}
	fc = bx
	fd = a1
bO:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(bA == 22) != 0 {
		goto bP
	}
	ib = fc
bQ:
	N = ib
	O = ah
b:
	oJ = m.G1
	if oJ == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 60
	ix = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(J)))
	iz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(J)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(J)+20))
	iD = *(*int32)(unsafe.Add(a, uint32(J)+24))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+28))
	iF = *(*int32)(unsafe.Add(a, uint32(J)+32))
	iG = *(*int32)(unsafe.Add(a, uint32(J)+36))
	iH = *(*int32)(unsafe.Add(a, uint32(J)+40))
	iI = *(*int32)(unsafe.Add(a, uint32(J)+44))
	iJ = *(*int32)(unsafe.Add(a, uint32(J)+48))
	iK = *(*int32)(unsafe.Add(a, uint32(J)+52))
	iL = *(*int32)(unsafe.Add(a, uint32(J)+56))
	iM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Q = iy
	aB = iM
	cm = iz
	fe = iA
	ff = iB
	fg = iC
	fh = iD
	cn = iE
	fi = iF
	co = iG
	cp = iH
	cq = iI
	fj = iJ
	cr = iK
	cs = iL
	goto F
a:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = C
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(oP)))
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
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 60
	m.StepsLeft = b
	return 0
G:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	ct = iT
	goto H
I:
	iV = m.G0
	fk = iV - 16
	m.G0 = fk
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = fl
	iW = *(*int32)(unsafe.Add(a, uint32(dO)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	ai = fm
	bG = fl
	F = dO
	bH = base.B2i32(fm == 2)
	bI = iW
	aC = fk
	goto J
K:
	if bH != 0 {
		aZ = Q
		a0 = aB
		aK = cm
		bw = ai
		bx = bG
		a1 = F
		by = bH
		bz = cn
		aA = bI
		bA = ct
		bB = co
		bC = cp
		bD = cq
		ah = aC
		bE = cr
		bF = cs
		goto f
	}
	if aB == 0 {
		goto bS
	}
	bJ = bH
bT:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+35)))
	if iY&2 == 0 {
		goto s
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+14)))
	if iZ != 0 {
		goto s
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	i1 = i0 & 65534
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(i1)
s:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if aB == 0 {
		goto t
	}
	if aL&1 == 0 {
		goto t
	}
	N = 8
	O = aC
	goto b
bS:
	fn = base.B2i32(ai == 1)
	if ai == 1 {
		aZ = Q
		a0 = aB
		aK = cm
		bw = ai
		bx = bG
		a1 = F
		by = fn
		bz = cn
		aA = bI
		bA = ct
		bB = co
		bC = cp
		bD = cq
		ah = aC
		bE = cr
		bF = cs
		goto f
	}
	bJ = fn
	goto bT
t:
	if aB != 0 {
		goto bU
	}
	if aL&128 == 0 {
		bK = ai
		bL = bJ
		goto g
	}
u:
	i3 = *(*int32)(unsafe.Add(a, uint32(F)+80))
	fp = ai
	fq = i3
	fr = bJ
bV:
	i4 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if i4 == 0 {
		bK = fp
		bL = fr
		goto g
	}
	N = 262
	O = aC
	goto b
g:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if i5 == 0 {
		dU = bK
		dV = bL
		goto v
	}
	fs = 262
	if aL&64 != 0 {
		goto bW
	}
bX:
	cv = *(*int32)(unsafe.Add(a, uint32(F)+76))
	i7 = base.B2i32(cv == 0)
	if cv == 0 {
		dU = cv
		dV = i7
		goto v
	}
	bM = cv
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bM)))
	i8 = base.B2i32(ft == Q)
	if ft == Q {
		dS = i8
		goto w
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	i9 = base.B2i32(fu != 1)
	if fu != 1 {
		dS = i9
		goto w
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+8)))
	ja = base.B2i32(fv != 1)
	if fv != 1 {
		N = fs
		O = aC
		goto b
	}
	dS = ja
w:
	dT = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if dT != 0 {
		bM = dT
		goto bY
	}
	dU = dT
	dV = dS
v:
	jb = aL & 65519
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(jb)
	jc = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if jc == 0 {
		goto bZ
	}
b0:
	fw = dU
	fx = 0
	fy = dV
	fz = aL
	fA = F + 36
	goto L
b1:
	cu = dP
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	fo = base.B2i32(dQ != Q)
	if dQ != Q {
		fp = cu
		fq = dQ
		fr = fo
		goto bV
	}
	dR = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if dR != 0 {
		cu = dR
		goto b2
	}
	bK = dR
	bL = fo
	goto g
bU:
	if aL&128 != 0 {
		goto u
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	if i2 == 2 {
		goto u
	}
	if aB < 2 {
		bK = ai
		bL = bJ
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)+76))
	if dP != 0 {
		goto b1
	}
	bK = dP
	bL = bJ
	goto g
bW:
	i6 = *(*int32)(unsafe.Add(a, uint32(F)+80))
	if i6 != Q {
		N = fs
		O = aC
		goto b
	}
	goto bX
bZ:
	jd = aL | 16
	*(*uint16)(unsafe.Add(a, uint32(F)+24)) = uint16(jd)
	goto b0
N:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cw = jf
	goto O
P:
	fC = jg
	goto Q
R:
	cx = dW
	fD = dX
	cy = cw
	aM = dY
	a2 = dZ
	a3 = d0
	a4 = d1
	aD = d2
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if jh == 0 {
		goto b4
	}
	cz = fD
b5:
	jj = m.G1
	fE = 0
	if base.B2i32(jj == fE)|base.B2i32(j == fE) != 0 {
		goto b6
	}
	cA = cz
b7:
	jm = m.G1
	if jm == 0 {
		goto b8
	}
	bN = cx
	cB = cA
	bO = cy
b9:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(j == 1) != 0 {
		goto ca
	}
	cC = cB
cb:
	jr = m.G1
	if jr == 0 {
		goto cc
	}
	k = bN
	cD = cC
	G = bO
	d6 = aM
	E = a2
	aj = a3
	D = a4
cd:
	jy = m.G1
	if jy == 0 {
		goto ce
	}
	R = cD
	cF = d6
	ad = aD
cf:
	jE = m.G1
	if jE == 0 {
		goto cg
	}
	cG = cF
ch:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(j == 2) != 0 {
		goto ci
	}
	cH = cG
cj:
	jJ = m.G1
	if jJ == 0 {
		goto ck
	}
	cI = cH
cl:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(j == 3) != 0 {
		goto cm
	}
cn:
	ki = m.G1
	if ki == 0 {
		em = k
		gE = R
		en = G
		eo = cI
		ep = aj
		eq = D
		er = ad
		goto co
	}
	cL = cI
m:
	kj = m.G1
	if kj == 0 {
		goto cp
	}
	a5 = cL
	aF = aj
	a6 = ad
cq:
	kr = m.G1
	if kr == 0 {
		goto cr
	}
	cM = R
	cN = G
	cO = D
cs:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(j == 4) != 0 {
		goto ct
	}
cu:
	kv = m.G1
	if kv == 0 {
		U = cM
		ae = cN
		ak = a5
		V = aF
		W = cO
		X = a6
		goto c
	}
	cP = cM
	cQ = cN
	eb = cO
x:
	kw = m.G1
	if kw == 0 {
		goto cv
	}
	gb = cP
	gc = eb
cw:
	gd = gb
	cR = cQ
	ec = a5
	a7 = aF
	ed = gc
	ee = a6
cx:
	kH = m.G1
	if kH == 0 {
		goto cy
	}
	gj = gd
	gk = cR
	eh = ec
	gl = a7
	gm = ed
	gn = ee
cz:
	kL = m.G1
	if kL != 0 {
		goto cA
	}
	gp = eh
cB:
	U = gp
	ae = gk
	ak = eh
	V = gl
	W = gm
	X = gn
c:
	kM = m.G1
	if kM == 0 {
		goto cC
	}
	aN = k
	a8 = ak
cD:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(j == 5) != 0 {
		goto cE
	}
cF:
	kQ = m.G1
	if kQ == 0 {
		goto cG
	}
	bQ = ae
cH:
	kS = m.G1
	if bQ != 0 {
		goto cI
	}
	gr = 1
cJ:
	if gr != 0 {
		goto cK
	}
cL:
	kV = m.G1
	if kV == 0 {
		goto cM
	}
	a9 = aN
	ei = U
	ba = bQ
	aO = a8
	aP = V
	bb = W
	aQ = X
cN:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(j == 7) != 0 {
		goto cO
	}
cP:
	lu = m.G1
	if lu == 0 {
		goto cQ
	}
	el = ei
cR:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(j == 8) != 0 {
		goto cS
	}
cT:
	ly = m.G1
	if ly == 0 {
		goto cU
	}
	cU = el
cV:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(j == 9) != 0 {
		goto cW
	}
	cV = cU
cX:
	lD = m.G1
	if cV != 0 {
		goto cY
	}
	gD = 1
cZ:
	if gD == 0 {
		aI = a9
		as = cV
		at = ba
		au = aO
		av = E
		aw = aP
		ax = bb
		ay = aQ
		goto d
	}
	em = a9
	gE = cV
	en = ba
	eo = aO
	ep = aP
	eq = bb
	er = aQ
co:
	lE = m.G1
	if lE == 0 {
		goto c0
	}
	gH = gE
c1:
	gI = em
	gJ = gH
	gK = en
	gL = eo
	gM = ep
	gN = eq
	gO = er
c2:
	lF = m.G1
	if lF != 0 {
		goto c3
	}
	gP = 0
c4:
	bR = gI
	bS = gP
	gQ = gK
	aR = gL
	af = E
	H = gM
	T = gN
	I = gO
	goto S
b4:
	ji = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = ji
	goto b5
b6:
	m.StepsLeft = b - 1
	jk = Fn2625(m, cz)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		n = f
		o = g
		p = i
		q = cx
		r = cz
		s = c
		t = cy
		u = aM
		v = d
		w = a2
		x = a3
		y = a4
		z = e
		A = aD
		B = h
		C = 0
		goto a
	}
	cA = jk
	goto b7
b8:
	if cA != 0 {
		aI = cx
		as = cA
		at = cy
		au = aM
		av = a2
		aw = a3
		ax = a4
		ay = aD
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	jn = *(*int32)(unsafe.Add(a, uint32(fF)+220))
	bN = fF
	cB = e + 12
	bO = jn
	goto b9
ca:
	d3 = 1
	m.StepsLeft = b - 1
	jp = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, bN, d3, cB, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == d3 {
		n = f
		o = g
		p = i
		q = bN
		r = cB
		s = c
		t = bO
		u = aM
		v = d
		w = a2
		x = a3
		y = a4
		z = e
		A = aD
		B = h
		C = d3
		goto a
	}
	cC = jp
	goto cb
cc:
	if cC != 0 {
		aI = bN
		as = cC
		at = bO
		au = aM
		av = a2
		aw = a3
		ax = a4
		ay = aD
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	js = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if js == 1 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+72)) = d4
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = c
	ju = 100
	*(*uint8)(unsafe.Add(a, uint32(aE)+9)) = uint8(ju)
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 1
	fG = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = fG
	bP = fG
c6:
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+28))
	fJ = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	fK = 16711935
	fL = base.I32_rotr(fJ&fK, int32(8)) | base.I32_rotr(fJ, int32(24))&fK
	if fL != 0 {
		goto c7
	}
	fM = aM
c8:
	fN = fI
	fO = fM
c9:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+35)))
	k = bP
	cD = jx & 2
	G = fN
	d6 = fO
	E = aE
	aj = fH
	D = fI
	goto cd
c5:
	jt = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	bP = jt
	goto c6
c7:
	d5 = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	jv = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	if d5 == jv {
		fN = fL
		fO = d5
		goto c9
	}
	fM = d5
	goto c8
ce:
	if G != 0 {
		goto da
	}
	fP = 1
db:
	if fP != 0 {
		goto dc
	}
	d7 = 26
	ic = *(*int64)(unsafe.Add(a, uint32(k)))
	id = *(*int64)(unsafe.Add(a, uint32(k+8)))
	jA = base.B2i32(ic^7358993341780611411|(id^14390908035101295) != 0)
	if ic^7358993341780611411|(id^14390908035101295) != 0 {
		U = d7
		ae = G
		ak = jA
		V = aj
		W = D
		X = aD
		goto c
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if 3 <= uint32(jB) {
		goto dd
	}
de:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	fQ = base.B2i32(2 < uint32(cE))
	if 2 < uint32(cE) {
		U = d7
		ae = G
		ak = cE
		V = aj
		W = D
		X = fQ
		goto c
	}
	R = d7
	cF = base.B2i32(cE != 2)
	ad = fQ
	goto cf
da:
	fP = cD
	goto db
dc:
	jz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gd = cD
	cR = 0
	ec = d6
	a7 = jz
	ed = D
	ee = aD
	goto cx
dd:
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	jD = jC | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(jD)
	goto de
cg:
	if cF != 0 {
		cL = cF
		goto m
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	fR = jF & 32
	if fR != 0 {
		cL = fR
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	cG = e + 12
	goto ch
ci:
	m.StepsLeft = b - 1
	jH = Fn2626(m, aj, cG)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		n = f
		o = g
		p = i
		q = k
		r = R
		s = c
		t = G
		u = cG
		v = d
		w = E
		x = aj
		y = D
		z = e
		A = ad
		B = h
		C = 2
		goto a
	}
	cH = jH
	goto cj
ck:
	if cH != 0 {
		gj = R
		gk = G
		eh = cH
		gl = aj
		gm = D
		gn = ad
		goto cz
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d8 != 0 {
		cL = d8
		goto m
	}
	cI = d8
	goto cl
cm:
	fS = 0
	jL = m.G1
	if jL == 2 {
		goto df
	}
	d9 = E
	fU = fS
dg:
	jS = m.G1
	if jS == 2 {
		goto dh
	}
	ea = fS
di:
	jZ = m.G1
	if jZ == 0 {
		goto dj
	}
	cJ = d9
	cK = fU
dk:
	j1 = m.G1
	fW = 0
	if base.B2i32(j1 == fW)|base.B2i32(ea == fW) != 0 {
		goto dl
	}
dm:
	j3 = m.G1
	j4 = m.G1
	if j4 != 0 {
		goto dn
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cJ)+228))
	oT = *(*int64)(unsafe.Add(a, uint32(j5)+16))
	fX = base.B2i32(oT != 0)
do:
	if fX != 0 {
		goto dp
	}
	fY = 1
dq:
	if fY != 0 {
		goto dr
	}
y:
	kh = m.G1
	if kh == 1 {
		n = f
		o = g
		p = i
		q = k
		r = R
		s = c
		t = G
		u = cI
		v = d
		w = E
		x = aj
		y = D
		z = e
		A = ad
		B = h
		C = 3
		goto a
	}
	goto cn
df:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 8
	jP = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(fT)))
	jR = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	d9 = jQ
	fU = jR
	goto dg
z:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = f0
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cJ
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = cK
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 8
	goto y
dh:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	ea = jY
	goto di
dj:
	fV = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	j0 = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	cJ = j0
	cK = fV
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn2304(m, cK)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		f0 = 0
		goto z
	}
	goto dm
dn:
	fX = cK
	goto do
dp:
	fY = j3
	goto dq
dr:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(ea == 1) != 0 {
		goto ds
	}
dt:
	goto y
ds:
	m.StepsLeft = b - 1
	Fn2373(m, cJ)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	j7 = m.G1
	if j7 == fZ {
		f0 = fZ
		goto z
	}
	goto dt
cp:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(k+23))))
	f2 = kk ^ 32
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(k)+21)))
	f3 = f2 | (kl ^ 8256)
	if f3 != 0 {
		U = R
		ae = G
		ak = f3
		V = f2
		W = D
		X = ad
		goto c
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	S = km<<16 | kn<<8
	f4 = S & (S - 1)
	if f4 != 0 {
		U = R
		ae = G
		ak = S
		V = f4
		W = D
		X = ad
		goto c
	}
	ko = base.B2i32(65536 < uint32(S))
	if 65536 < uint32(S) {
		U = R
		ae = G
		ak = S
		V = ko
		W = D
		X = ad
		goto c
	}
	kp = base.B2i32(uint32(S) < 257)
	if uint32(S) < 257 {
		U = R
		ae = G
		ak = S
		V = kp
		W = D
		X = ad
		goto c
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	f6 = S - f5
	kq = *(*int32)(unsafe.Add(a, uint32(h)))
	if kq != S {
		a9 = k
		ei = R
		ba = G
		aO = S
		aP = f6
		bb = D
		aQ = f5
		goto cN
	}
	a5 = S
	aF = f6
	a6 = base.B2i32(uint32(G) <= uint32(D))
	goto cq
cr:
	if a6 != 0 {
		cP = R
		cQ = G
		eb = D
		goto x
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = *(*int64)(unsafe.Add(a, uint32(ks)+32))
	f7 = base.B2i32(ie&268435457 == 1)
	if ie&268435457 == 1 {
		cP = R
		cQ = D
		eb = f7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 77570
	*(*int32)(unsafe.Add(a, uint32(e))) = 25227828
	cM = 11
	cN = D
	cO = f7
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, e)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		n = f
		o = g
		p = i
		q = k
		r = cM
		s = c
		t = cN
		u = a5
		v = d
		w = E
		x = aF
		y = cO
		z = e
		A = a6
		B = h
		C = 4
		goto a
	}
	goto cu
cv:
	kx = base.B2i32(uint32(aF) < 480)
	if uint32(aF) < 480 {
		U = cP
		ae = cQ
		ak = a5
		V = aF
		W = kx
		X = a6
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a5
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	kz = ky | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(kz)
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+55)))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+54)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+53)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(kA|(kB|(kC|kD)) != f8))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+67)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+66)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+65)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	ga = base.B2i32(f9|(kE|(kF|kG)) != f8)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ga)
	gb = ga
	gc = f9
	goto cw
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cR
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	kI = a7 - 35
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(kI)
	ge = 255
	kJ = base.I32_div_u_s(a7<<5-384, ge)
	gf = 23
	gg = kJ - gf
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(gg)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(gg)
	kK = base.I32_div_u_s(a7<<6-768, ge)
	gh = kK - gf
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(gh)
	ef = gh & 65535
	gi = 127
	if uint32(ef) < uint32(gi) {
		goto du
	}
	eg = gi
dv:
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(eg)
	gI = ef
	gJ = eg
	gK = cR
	gL = ec
	gM = a7
	gN = ed
	gO = ee
	goto c2
du:
	eg = ef
	goto dv
cA:
	gp = gj
	goto cB
cC:
	gq = *(*int32)(unsafe.Add(a, uint32(E)+72))
	kN = *(*int32)(unsafe.Add(a, uint32(gq)+20))
	aN = kN
	a8 = gq
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn2304(m, a8)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		n = f
		o = g
		p = i
		q = aN
		r = U
		s = c
		t = ae
		u = a8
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
	goto cF
cG:
	kR = *(*int32)(unsafe.Add(a, uint32(aN)+228))
	oU = *(*int64)(unsafe.Add(a, uint32(kR)+16))
	bQ = base.B2i32(oU != 0)
	goto cH
cI:
	gr = kS
	goto cJ
cK:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(j == 6) != 0 {
		goto dw
	}
dx:
	goto cL
dw:
	m.StepsLeft = b - 1
	Fn2373(m, aN)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		n = f
		o = g
		p = i
		q = aN
		r = U
		s = c
		t = bQ
		u = a8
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
	goto dx
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aI = aN
	as = U
	at = bQ
	au = a8
	av = E
	aw = V
	ax = W
	ay = X
	goto d
cO:
	gs = 0
	kX = m.G1
	if kX == 2 {
		goto dy
	}
	ej = E
	gu = gs
dz:
	k4 = m.G1
	if k4 == 2 {
		goto dA
	}
	ek = gs
dB:
	lb = m.G1
	if lb == 0 {
		goto dC
	}
	cS = ej
	cT = gu
dD:
	ld = m.G1
	gw = 0
	if base.B2i32(ld == gw)|base.B2i32(ek == gw) != 0 {
		goto dE
	}
dF:
	lf = m.G1
	lg = m.G1
	if lg != 0 {
		goto dG
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cS)+228))
	oV = *(*int64)(unsafe.Add(a, uint32(lh)+16))
	gx = base.B2i32(oV != 0)
dH:
	if gx != 0 {
		goto dI
	}
	gy = 1
dJ:
	if gy != 0 {
		goto dK
	}
A:
	lt = m.G1
	if lt == 1 {
		n = f
		o = g
		p = i
		q = a9
		r = ei
		s = c
		t = ba
		u = aO
		v = d
		w = E
		x = aP
		y = bb
		z = e
		A = aQ
		B = h
		C = 7
		goto a
	}
	goto cP
dy:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 8
	k1 = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(gt)))
	k3 = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	ej = k2
	gu = k3
	goto dz
B:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = gA
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = cS
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = cT
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 8
	goto A
dA:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	ek = la
	goto dB
dC:
	gv = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	lc = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	cS = lc
	cT = gv
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn2304(m, cT)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		gA = 0
		goto B
	}
	goto dF
dG:
	gx = cT
	goto dH
dI:
	gy = lf
	goto dJ
dK:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(ek == 1) != 0 {
		goto dL
	}
dM:
	goto A
dL:
	m.StepsLeft = b - 1
	Fn2373(m, cS)
	a = m.M
	b = m.StepsLeft
	gz = 1
	lj = m.G1
	if lj == gz {
		gA = gz
		goto B
	}
	goto dM
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aP
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	gC = lv | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gC)
	el = gC
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn2628(m, c)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		n = f
		o = g
		p = i
		q = a9
		r = el
		s = c
		t = ba
		u = aO
		v = d
		w = E
		x = aP
		y = bb
		z = e
		A = aQ
		B = h
		C = 8
		goto a
	}
	goto cT
cU:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = lz
	goto cV
cW:
	m.StepsLeft = b - 1
	lB = Fn2571(m, cU, h, aQ)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		n = f
		o = g
		p = i
		q = a9
		r = cU
		s = c
		t = ba
		u = aO
		v = d
		w = E
		x = aP
		y = bb
		z = e
		A = aQ
		B = h
		C = 9
		goto a
	}
	cV = lB
	goto cX
cY:
	gD = lD
	goto cZ
c0:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gG = base.B2i32(gF == 0)
	if gF == 0 {
		cx = em
		fD = gG
		cy = en
		aM = eo
		a2 = E
		a3 = ep
		a4 = eq
		aD = er
		goto b3
	}
	gH = gG
	goto c1
c3:
	gP = gJ
	goto c4
T:
	bT = gQ
	goto U
V:
	if bT != 0 {
		cc = bR
		aW = bS
		ds = bT
		cd = aR
		ce = af
		cf = T
		goto k
	}
	if bS != 0 {
		cc = bR
		aW = bS
		ds = bT
		cd = aR
		ce = af
		cf = T
		goto k
	}
	gR = 8
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	es = lI & 1
	if es != 0 {
		aI = bR
		as = gR
		at = es
		au = aR
		av = af
		aw = H
		ax = T
		ay = I
		goto d
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aG = lJ
	al = gR
	et = es
	goto W
X:
	if aG != 0 {
		L = aG
		bg = al
		ao = et
		ap = aR
		aq = af
		ar = T
		goto e
	}
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(eu)
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	lL = base.B2i32(gS != eu)
	if gS != eu {
		dm = aG
		dn = al
		do = lL
		dp = aR
		dq = af
		dr = T
		goto q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)+232))
	cW = base.B2i32(gT == 0)
	Z = gT
	goto Y
Z:
	if cW != 0 {
		hj = aG
		hk = al
		bX = cW
		aa = Z
		ab = af
		bY = T
		goto aJ
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cX = base.B2i32(lN == 0)
	goto aa
ab:
	if cX != 0 {
		bV = aG
		ez = cX
		l = Z
		am = af
		an = T
		goto p
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+43)))
	if gU != 0 {
		bV = aG
		ez = gU
		l = Z
		am = af
		an = T
		goto p
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	cY = Z + 43
	ev = base.B2i32(uint32(gV) < 4)
	aS = gV
	goto ac
ad:
	if ev == 0 {
		goto dN
	}
dO:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	gW = 0
	gX = base.B2i32(lR == gW)
	if gX == gW {
		goto dP
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	lT = *(*int32)(unsafe.Add(a, uint32(gY)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+28))
	cZ = gY
	bU = lU
	goto ae
dN:
	lQ = base.B2i32(aS != 5)
	if aS != 5 {
		c2 = cY
		ex = lQ
		bc = Z
		goto o
	}
	goto dO
dP:
	lS = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(lS)
	c2 = cY
	ex = gX
	bc = Z
	goto o
af:
	m.StepsLeft = b - 1
	lW = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, cZ, 4)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		n = f
		o = g
		p = i
		q = cZ
		r = al
		s = c
		t = bU
		u = Z
		v = d
		w = aS
		x = H
		y = T
		z = e
		A = I
		B = h
		C = 10
		goto a
	}
	c0 = lW
	goto ag
ah:
	if c0 != 0 {
		L = c0
		bg = al
		ao = bU
		ap = Z
		aq = aS
		ar = T
		goto e
	}
	lZ = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(lZ)
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+232))
	gZ = c1 + 43
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+43)))
	if ew != 0 {
		ey = gZ
		g7 = ew
		g8 = c1
		g9 = aS
		ha = T
		goto ap
	}
	g0 = gZ
	g1 = ew
	g2 = c1
	goto ai
aj:
	g3 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	l6 = int32(*(*int16)(unsafe.Add(a, uint32(bc)+40)))
	c3 = l6 + 3
	c4 = g3
	c5 = l5
	goto ak
al:
	g4 = 1
	m.StepsLeft = b - 1
	l8 = m.T0[c5].(func(*base.Module, int32, int32, int32, int32) int32)(m, c4, c3, g4, 5)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == g4 {
		n = f
		o = g
		p = i
		q = c2
		r = al
		s = c
		t = c3
		u = bc
		v = d
		w = c4
		x = H
		y = c5
		z = e
		A = I
		B = h
		C = 11
		goto a
	}
	g5 = l8
	goto am
an:
	mb = *(*int32)(unsafe.Add(a, uint32(d)+232))
	g6 = mb
	goto ao
aq:
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(md)
	goto ar
as:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+46)))
	if eA != 0 {
		aI = bV
		as = al
		at = eA
		au = l
		av = am
		aw = H
		ax = an
		ay = I
		goto d
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	c6 = mf
	aT = eA
	goto at
au:
	if c6 != 0 {
		he = bV
		hf = c6
		goto aA
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(hb)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+56))
	c7 = hb
	bW = mi
	goto av
aw:
	hc = 1
	m.StepsLeft = b - 1
	mk = m.T0[bW].(func(*base.Module, int32, int32, int32, int32) int32)(m, c7, 0, hc, 10)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == hc {
		n = f
		o = g
		p = i
		q = c7
		r = bW
		s = c
		t = aT
		u = l
		v = d
		w = am
		x = H
		y = an
		z = e
		A = I
		B = h
		C = 12
		goto a
	}
	c8 = mk
	goto ax
ay:
	hd = mm
	goto az
aB:
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(mo)
	ig = *(*int64)(unsafe.Add(a, uint32(l)+52))
	mp = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(mp)))
	ih = *(*int64)(unsafe.Add(a, uint32(aH)))
	ii = *(*int64)(unsafe.Add(a, uint32(l+60)))
	ij = *(*int64)(unsafe.Add(a, uint32(aH+8)))
	ik = *(*int64)(unsafe.Add(a, uint32(l+68)))
	il = *(*int64)(unsafe.Add(a, uint32(aH+16)))
	im = *(*int64)(unsafe.Add(a, uint32(l+76)))
	in = *(*int64)(unsafe.Add(a, uint32(aH+24)))
	io = *(*int64)(unsafe.Add(a, uint32(l+84)))
	ip = *(*int64)(unsafe.Add(a, uint32(aH+32)))
	iq = *(*int64)(unsafe.Add(a, uint32(l+92)))
	ir = *(*int64)(unsafe.Add(a, uint32(aH+40)))
	mq = base.B2i32(ig^ih|(ii^ij)|(ik^il|(im^in))|(io^ip|(iq^ir)) == 0)
	if ig^ih|(ii^ij)|(ik^il|(im^in))|(io^ip|(iq^ir)) == 0 {
		b6 = aH
		b7 = mq
		b8 = aT
		b9 = l
		ca = am
		cb = an
		goto i
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	eB = aH
	c9 = mr
	goto aC
aD:
	if c9 != 0 {
		eC = eB
		eD = c9
		goto aH
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(hg)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+56))
	da = hg
	db = mu
	goto aE
aF:
	hh = 1
	m.StepsLeft = b - 1
	mw = m.T0[db].(func(*base.Module, int32, int32, int32, int32) int32)(m, da, 0, hh, 9)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == hh {
		n = f
		o = g
		p = i
		q = da
		r = db
		s = c
		t = aT
		u = l
		v = d
		w = am
		x = H
		y = an
		z = e
		A = I
		B = h
		C = 13
		goto a
	}
	hi = mw
	goto aG
aI:
	mz = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(mz)
	e1 = eC
	e2 = eD
	e3 = aT
	e4 = l
	e5 = am
	e6 = H
	e7 = an
	e8 = I
	goto r
aK:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	aU = hl
	dc = base.B2i32(5 < uint32(hl))
	goto aL
aM:
	if dc != 0 {
		b1 = aU
		dg = dc
		goto j
	}
	mC = base.B2i32(int32(1)<<(uint(aU)%32)&35 == 0)
	if int32(1)<<(uint(aU)%32)&35 == 0 {
		b1 = aU
		dg = mC
		goto j
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	dd = mD
	goto aN
aO:
	if dd != 0 {
		b0 = aU
		ho = dd
		goto aU
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mF = *(*int32)(unsafe.Add(a, uint32(hm)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+28))
	de = hm
	bZ = mG
	goto aP
aQ:
	m.StepsLeft = b - 1
	mI = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, de, 2)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		n = f
		o = g
		p = i
		q = de
		r = bZ
		s = c
		t = bX
		u = aa
		v = d
		w = ab
		x = H
		y = bY
		z = e
		A = I
		B = h
		C = 14
		goto a
	}
	df = mI
	goto aR
aS:
	if df != 0 {
		L = df
		bg = bZ
		ao = bX
		ap = aa
		aq = ab
		ar = bY
		goto e
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	hn = mL
	goto aT
aV:
	hp = base.B2i32(b0&255 == 5)
	if b0&255 == 5 {
		b1 = b0
		dg = hp
		goto j
	}
	mN = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(mN)
	hq = hp
	goto aW
aX:
	hr = base.B2i32(g < 2)
	if g < 2 {
		b6 = b1
		b7 = hr
		b8 = bX
		b9 = aa
		ca = ab
		cb = bY
		goto i
	}
	hs = hr
	goto aY
a0:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if 4 <= uint32(b2) {
		goto dQ
	}
dR:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	eE = b2
	dh = mR
	goto a1
dQ:
	mQ = base.B2i32(b2 != 5)
	if b2 != 5 {
		b6 = b2
		b7 = mQ
		b8 = bd
		b9 = aa
		ca = ab
		cb = be
		goto i
	}
	goto dR
a2:
	if dh != 0 {
		eG = eE
		eH = dh
		goto a8
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mT = *(*int32)(unsafe.Add(a, uint32(hv)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+28))
	di = hv
	dj = mU
	goto a3
a4:
	m.StepsLeft = b - 1
	mW = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, di, 4)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		n = f
		o = g
		p = i
		q = di
		r = dj
		s = c
		t = bd
		u = aa
		v = d
		w = ab
		x = H
		y = be
		z = e
		A = I
		B = h
		C = 15
		goto a
	}
	aV = mW
	goto a5
a6:
	eF = base.B2i32(aV == 5)
	if aV == 5 {
		b3 = aV
		hx = eF
		goto ba
	}
	if aV != 0 {
		L = aV
		bg = eF
		ao = bd
		ap = aa
		aq = ab
		ar = be
		goto e
	}
	hw = eF
	goto a7
a9:
	m0 = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(m0)
	b6 = eG
	b7 = eH
	b8 = bd
	b9 = aa
	ca = ab
	cb = be
	goto i
bb:
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	b4 = 5
	dk = m2
	bf = m3
	goto bc
bd:
	m.StepsLeft = b - 1
	m5 = m.T0[bf].(func(*base.Module, int32) int32)(m, dk)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		n = f
		o = g
		p = i
		q = b3
		r = b4
		s = c
		t = dk
		u = aa
		v = d
		w = ab
		x = H
		y = bf
		z = e
		A = I
		B = h
		C = 16
		goto a
	}
	b5 = m5
	goto be
bf:
	hy = m7
	goto bg
bh:
	na = base.B2i32(L == 517)
	if L == 517 {
		e1 = L
		e2 = na
		e3 = ao
		e4 = ap
		e5 = aq
		e6 = H
		e7 = ar
		e8 = I
		goto r
	}
	if L != 0 {
		cc = L
		aW = L
		ds = ao
		cd = ap
		ce = aq
		cf = ar
		goto k
	}
	dm = L
	dn = L
	do = ao
	dp = ap
	dq = aq
	dr = ar
	goto q
bi:
	nc = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(nc)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dl
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dl
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dl
	hz = dl
	goto bj
bk:
	m.StepsLeft = b - 1
	ne = Fn2338(m, c)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		n = f
		o = g
		p = i
		q = dm
		r = dn
		s = c
		t = do
		u = dp
		v = d
		w = dq
		x = H
		y = dr
		z = e
		A = I
		B = h
		C = 17
		goto a
	}
	hA = ne
	goto bl
bm:
	hB = base.B2i32(aW == 0)
	if aW == 0 {
		hD = cc
		hE = aW
		eI = hB
		eJ = cd
		bh = ce
		bi = H
		eK = cf
		bj = I
		goto bp
	}
	hC = hB
	goto bn
bo:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	bm = f
	bn = g
	bo = i
	dE = ni
	Y = as
	ag = c
	h1 = at
	dF = au
	bp = d
	bq = j
	dG = av
	br = aw
	bs = ax
	ac = e
	bt = ay
	bu = h
	goto bx
bq:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if nk != 0 {
		goto C
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nl + 1
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if nm == 0 {
		goto C
	}
	nn = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(nn)
	no = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = no
C:
	if g != 0 {
		goto dS
	}
	cg = 1
dT:
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cg)
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if uint32(np) < uint32(cg) {
		goto dU
	}
dV:
	nq = base.B2i32(g == 0)
	if g == 0 {
		aZ = f
		a0 = g
		aK = i
		bw = cg
		bx = nq
		a1 = c
		by = eI
		bz = eJ
		aA = d
		bA = j
		bB = bh
		bC = bi
		bD = eK
		ah = e
		bE = bj
		bF = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if 1 < g {
		goto dW
	}
	hF = 0
dX:
	ns = nr&65471 | hF
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ns)
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(dt)+56))
	du = *(*int32)(unsafe.Add(a, uint32(nt)+28))
	hG = 16711935
	eL = base.I32_rotr(du, int32(24)) & hG
	dv = base.I32_rotr(du&hG, int32(8)) | eL
	hH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nu = base.B2i32(dv == hH)
	if dv == hH {
		aZ = f
		a0 = g
		aK = i
		bw = du
		bx = nu
		a1 = c
		by = dv
		bz = dt
		aA = d
		bA = j
		bB = bh
		bC = bi
		bD = eL
		ah = e
		bE = bj
		bF = h
		goto f
	}
	nv = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	eM = du
	dw = nv
	dx = dv
	ch = dt
	dy = eL
	goto br
dS:
	cg = 2
	goto dT
dU:
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(cg)
	goto dV
dW:
	hF = 64
	goto dX
bs:
	eN = 0
	nx = m.G1
	if nx == 2 {
		goto dY
	}
	az = dw
	hI = eN
	hJ = eN
dZ:
	nF = m.G1
	if nF == 2 {
		goto d0
	}
	dz = eN
d1:
	nM = m.G1
	if nM == 0 {
		goto d2
	}
	dA = hI
	bk = hJ
d3:
	nP = m.G1
	if nP == 0 {
		goto d4
	}
	eP = dA
	eQ = bk
d5:
	nQ = m.G1
	hO = 0
	if base.B2i32(nQ == hO)|base.B2i32(dz == hO) != 0 {
		goto d6
	}
	eR = az
d7:
	nT = m.G1
	if nT == 0 {
		goto d8
	}
	bl = eR
	eS = eP
	aJ = eQ
D:
	nU = m.G1
	if nU == 0 {
		goto d9
	}
	dB = eS
ea:
	nW = m.G1
	nX = m.G1
	if nX != 0 {
		goto eb
	}
	if dB != 0 {
		hU = dB
		goto ec
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aJ)+156))
	nY = *(*int32)(unsafe.Add(a, uint32(aJ)+168))
	dC = hP
	hQ = base.B2i32(uint32(hP) <= uint32(nY))
ed:
	if hQ != 0 {
		goto ee
	}
	hR = 1
ef:
	if hR != 0 {
		goto eg
	}
	eU = bl
eh:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(dz == 2) != 0 {
		goto ei
	}
	hT = dC
ej:
	hU = hT
ec:
	n6 = m.G1
	if n6 == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	og = m.G1
	if og == 1 {
		n = f
		o = g
		p = i
		q = eM
		r = dw
		s = c
		t = dx
		u = ch
		v = d
		w = bh
		x = bi
		y = dy
		z = e
		A = bj
		B = h
		C = 18
		goto a
	}
	dD = ci
	goto bt
dY:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 12
	nB = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(eO)))
	nD = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	az = nC
	hI = nD
	hJ = nE
	goto dZ
n:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = eY
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = eV
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = eX
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 12
	ci = 0
	goto h
d0:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	dz = nL
	goto d1
d2:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(az)+28)))
	nO = *(*int32)(unsafe.Add(a, uint32(az)+20))
	dA = base.B2i32(nN&4 == 0)
	bk = nO
	goto d3
d4:
	if dA != 0 {
		bl = az
		eS = dA
		aJ = bk
		goto D
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	hL = *(*int32)(unsafe.Add(a, uint32(az)+24))
	hM = base.B2i32(uint32(hK) < uint32(hL))
	if uint32(hK) < uint32(hL) {
		bl = az
		eS = hM
		aJ = bk
		goto D
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bk)+104))
	if hN != 0 {
		eP = hM
		eQ = hN
		goto d5
	}
	ci = 0
	goto h
d6:
	m.StepsLeft = b - 1
	nR = Fn2342(m, az)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		eV = az
		eW = eP
		eX = eQ
		eY = 0
		goto n
	}
	eR = nR
	goto d7
d8:
	ci = eR
	goto h
d9:
	nV = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	dB = nV
	goto ea
eb:
	dC = dB
	hQ = aJ
	goto ed
ee:
	hR = nW
	goto ef
eg:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(dz == 1) != 0 {
		goto el
	}
	eT = bl
em:
	n2 = m.G1
	if n2 == 0 {
		goto en
	}
	eU = eT
	goto eh
el:
	m.StepsLeft = b - 1
	n0 = Fn2343(m, bl)
	a = m.M
	b = m.StepsLeft
	hS = 1
	n1 = m.G1
	if n1 == hS {
		eV = bl
		eW = dC
		eX = aJ
		eY = hS
		goto n
	}
	eT = n0
	goto em
en:
	ci = eT
	goto h
ei:
	m.StepsLeft = b - 1
	n4 = Fn2344(m, eU)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		eV = eU
		eW = dC
		eX = aJ
		eY = 2
		goto n
	}
	hT = n4
	goto ej
ek:
	ci = hU
	goto h
bu:
	if dD != 0 {
		N = dD
		O = e
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hW = 16711935
	*(*int32)(unsafe.Add(a, uint32(hV)+28)) = base.I32_rotr(e0&hW, int32(8)) | base.I32_rotr(e0, int32(24))&hW
	aZ = f
	a0 = g
	aK = i
	bw = e0
	bx = hV
	a1 = c
	by = dx
	bz = ch
	aA = d
	bA = j
	bB = bh
	bC = bi
	bD = dy
	ah = e
	bE = bj
	bF = h
	goto f
bv:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if hX != 0 {
		goto eo
	}
	hY = 5
ep:
	hZ = hX
	h0 = hY
	goto bw
eo:
	hY = 517
	goto ep
by:
	dH = h1
	goto bz
bA:
	if dH != 0 {
		dJ = dE
		dK = dH
		dL = dF
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	h2 = base.B2i32(dI == 0)
	if dI == 0 {
		dJ = dI
		dK = h2
		dL = dF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	ol = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	aX = ol
	e9 = h2
	bv = h3
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2304(m, bv)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		n = bm
		o = bn
		p = bo
		q = aX
		r = Y
		s = ag
		t = e9
		u = bv
		v = bp
		w = dG
		x = br
		y = bs
		z = ac
		A = bt
		B = bu
		C = 19
		goto a
	}
	goto bD
bE:
	op = *(*int32)(unsafe.Add(a, uint32(aX)+228))
	is = *(*int64)(unsafe.Add(a, uint32(op)+16))
	h4 = base.B2i32(is != 0)
	if is != 0 {
		dJ = aX
		dK = h4
		dL = bv
		goto l
	}
	fa = h4
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn2373(m, aX)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		n = bm
		o = bn
		p = bo
		q = aX
		r = Y
		s = ag
		t = fa
		u = bv
		v = bp
		w = dG
		x = br
		y = bs
		z = ac
		A = bt
		B = bu
		C = 20
		goto a
	}
	goto bH
bI:
	if Y&255 != 5 {
		N = Y
		O = ac
		goto b
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+20)))
	if ot != 0 {
		N = Y
		O = ac
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(dM)+472))
	if h5 == 0 {
		N = Y
		O = ac
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dM)+480))
	if h6 < 0 {
		N = Y
		O = ac
		goto b
	}
	ou = *(*int32)(unsafe.Add(a, uint32(dM)+476))
	aY = dM
	dN = ou
	cj = h5
	ck = h6
	goto bJ
bK:
	m.StepsLeft = b - 1
	ow = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, dN, ck)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		n = bm
		o = bn
		p = bo
		q = aY
		r = Y
		s = ag
		t = dN
		u = cj
		v = bp
		w = ck
		x = br
		y = bs
		z = ac
		A = bt
		B = bu
		C = 21
		goto a
	}
	fb = ow
	goto bL
bM:
	if fb != 0 {
		oz = *(*int32)(unsafe.Add(a, uint32(aY)+480))
		h7 = oz + 1
		*(*int32)(unsafe.Add(a, uint32(aY)+480)) = h7
		f = bm
		g = bn
		i = bo
		dW = aY
		dX = Y
		c = ag
		fB = h7
		dY = cj
		d = bp
		j = bq
		dZ = ck
		d0 = br
		d1 = bs
		e = ac
		d2 = bt
		h = bu
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+480)) = -1
	N = Y
	O = ac
	goto b
bN:
	if aK != 0 {
		goto eq
	}
er:
	cl = 0
	if a0 == cl {
		N = cl
		O = ah
		goto b
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ia = *(*int32)(unsafe.Add(a, uint32(oD)+528))
	oE = *(*int32)(unsafe.Add(a, uint32(aA)+104))
	if ia <= oE {
		N = cl
		O = ah
		goto b
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+6)))
	if oF == 0 {
		N = cl
		O = ah
		goto b
	}
	fc = cl
	fd = ia
	goto bO
eq:
	oB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+56))
	h8 = *(*int32)(unsafe.Add(a, uint32(oC)+40))
	h9 = 16711935
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.I32_rotr(h8&h9, int32(8)) | base.I32_rotr(h8, int32(24))&h9
	goto er
bP:
	m.StepsLeft = b - 1
	oH = Fn2336(m, aA, fd)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		n = aZ
		o = a0
		p = aK
		q = bw
		r = fc
		s = fd
		t = by
		u = bz
		v = aA
		w = bB
		x = bC
		y = bD
		z = ah
		A = bE
		B = bF
		C = 22
		goto a
	}
	ib = oH
	goto bQ
bR:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
}
func Fn2949(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, ik, il, im, in, io, A, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, d, aB, en, eo, O, aC, ep, aa, P int32
	var Q, B, V, R, E, F, C, iF, iG, iH, iI, iJ, iK, iL, g, iM int32
	var iN, iO, iP, bS, f, iQ, iR, iS, a3, iT, eq, a4, iU, er, es, iV int32
	var iW, iX, iY, iZ, et, i0, i1, ab, eu, i2, i3, i4, i5, i6, i7, i8 int32
	var ev, i9, ja, bT, jb, ew, jc, ex, ey, c3, jd, ez, je, jf, eA, eB int32
	var jg, jh, ji, jj, jk, jl, jm, eC, jn, jo, jp, eD, jq, bU, jr, c4 int32
	var b, js, jt, bV, ju, c5, eE, jv, eF, jw, bW, H, a5, jx, eG, jy int32
	var c6, jz, eH, jA, c7, jB, bX, jC, eI, a6, jD, eJ, eK, eL, eM, jE int32
	var eN, jF, jG, a7, a8, bY, jH, eO, jI, eP, jJ, jK, c8, jL, bZ, jM int32
	var eQ, eR, a9, eS, eT, eU, c9, da, ac, db, jN, jO, jP, dc, W, jQ int32
	var eV, ad, eW, eX, b0, eY, eZ, jR, jS, e0, jT, aD, ba, aE, aF, jU int32
	var e1, jV, jW, jX, dd, jY, e2, jZ, e3, e4, aG, e5, e6, e7, de, e8 int32
	var df, j0, b1, e9, fa, fb, fc, bb, fd, fe, b2, b3, b4, j1, ff, j2 int32
	var aH, bc, j3, fg, j4, j5, j6, dg, j7, dh, j8, fh, fi, aI, fj, fk int32
	var fl, fm, fn, fo, fp, di, j9, fq, ka, kb, aJ, bd, be, bf, kc, fr int32
	var kd, ke, kf, dj, kg, dk, kh, fs, aK, ft, fu, fv, fw, fx, fy, ki int32
	var fz, kj, fA, fB, kk, dl, fC, fD, fE, fF, dm, dn, b5, bg, J, aL int32
	var b6, b7, b8, kl, fG, km, aM, bh, kn, fH, ko, do, kp, kq, dp, kr int32
	var fI, ks, fJ, fK, bi, kt, fL, fM, fN, fO, fP, fQ, ku, kv, kw, fR int32
	var kx, fS, fT, fU, fV, S, fW, aN, fX, dq, dr, ds, ky, fY, kz, bj int32
	var b9, kA, kB, kC, kD, kE, kF, kG, kH, fZ, kI, kJ, kK, f0, kL, ca int32
	var bk, ae, af, ag, kM, f1, kN, f2, dt, kO, kP, kQ, kR, kS, ah, kT int32
	var kU, kV, kW, kX, kY, kZ, T, cb, cc, cd, ce, du, f3, k0, k1, k2 int32
	var k3, k4, k5, k6, f4, k7, k8, f5, k9, cf, f6, f7, la, f8, lb, lc int32
	var dv, ld, cg, le, lf, ai, dw, dx, lg, lh, li, lj, f9, lk, ll, lm int32
	var ln, lo, lp, lq, aj, lr, ls, lt, ga, lu, dy, lv, ch, lw, gb, aO int32
	var gc, gd, ge, dz, lx, gf, ci, ly, gg, gh, lz, gi, gj, cj, aP, aQ int32
	var K, L, lA, gk, ck, gl, gm, dA, gn, dB, lB, lC, cl, lD, gp, gq int32
	var gr, aR, gs, cm, cn, lE, gt, lF, lG, gu, co, lH, gv, dC, gw, lI int32
	var cp, N, bl, lJ, gx, lK, dD, lL, lM, dE, lN, cq, lO, gy, gz, bm int32
	var lP, gA, gB, gC, bn, gD, cr, cs, lQ, lR, lS, ct, lT, lU, lV, gE int32
	var gF, lW, X, bo, lX, gG, lY, lZ, l1, l2, gH, l3, l4, gI, gJ, gK int32
	var bp, bq, l5, cu, gL, gM, gN, gO, gP, gQ, cv, cw, cx, br, l6, gR int32
	var gS, aS, cy, l7, l8, l9, cz, gT, gU, gV, cA, gW, bs, gX, gY, ma int32
	var mb, cB, mc, md, me, mf, cC, bt, bu, bv, mg, mh, mi, gZ, mj, g0 int32
	var cD, g1, g2, g3, g4, g5, dF, dG, bw, bx, by, bz, bA, mk, g6, cE int32
	var cF, ml, cG, g7, mm, mn, g8, e, g9, ak, ha, hb, dH, hc, bB, al int32
	var am, hd, an, ao, I, dI, mo, mp, he, hf, mq, mr, cH, cI, bC, y int32
	var ms, mt, mu, mv, mw, hg, mx, cJ, bD, ap, U, my, hh, mz, hi, mA int32
	var mB, dJ, mC, cK, mD, hj, hk, bE, hl, hm, hn, ho, bF, hp, dK, bG int32
	var mE, mF, mG, cL, mH, mI, dL, hq, dM, cM, dN, mJ, mK, hr, hs, ht int32
	var mL, hu, hv, mM, bH, bI, cN, mN, hw, mO, mP, mQ, cO, mR, mS, hx int32
	var dO, hy, mT, hz, aq, G, dP, aT, Y, bJ, dQ, mU, bK, mV, mW, dR int32
	var cP, mX, cQ, bL, mY, mZ, m0, cR, dS, dT, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, m1, m2 int32
	var hK, bM, d4, d5, bN, bO, ar, as, at, au, av, aw, ax, ay, az, m3 int32
	var hL, cS, Z, m4, hM, hN, hO, hP, hQ, hR, aU, hS, hT, cT, m5, m6 int32
	var m7, cU, bP, m8, m9, na, hU, cV, hV, hW, hX, hY, hZ, nb, nc, h0 int32
	var bQ, d6, aV, cW, nd, cX, ne, d7, cY, nf, ng, h1, nh, aW, bR, aX int32
	var aY, ni, h2, nj, nk, nl, d8, nm, h3, nn, h4, no, aZ, h5, h6, h7 int32
	var cZ, aA, a0, a1, np, nq, h8, nr, a2, h9, ia, ns, ib, ic, nt, nu int32
	var nv, nw, nx, c0, id, c1, d9, c2, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, ny, nz, nA, nB, ie, nC, ig, em, nD, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, nE, nF, nG int32
	var nH, nI, nJ, D, nK, nL, nM int32
	var ih, ii, ij int64
	_ = nt
	z = 0
	ik = m.G1
	if ik == 2 {
		goto s
	}
	d = l0
	aB = z
	en = z
	eo = z
	O = z
	aC = z
	ep = z
	aa = z
	P = z
	Q = z
	B = z
	V = z
	R = z
	E = z
	F = z
	C = z
t:
	iF = m.G1
	if iF == 2 {
		goto u
	}
	g = z
v:
	iM = m.G1
	if iM == 0 {
		goto w
	}
	bS = en
	f = ep
x:
	iQ = m.G1
	if iQ == 0 {
		goto y
	}
	a3 = eo
z:
	iT = m.G1
	if iT == 0 {
		goto A
	}
	a4 = bS
B:
	iU = m.G1
	er = 0
	if base.B2i32(iU == er)|base.B2i32(g == er) != 0 {
		goto C
	}
	bU = a3
D:
	jr = m.G1
	if jr == 0 {
		goto E
	}
	c4 = a4
	b = bU
f:
	js = m.G1
	if js == 0 {
		goto F
	}
	bV = c4
G:
	ju = m.G1
	if ju == 0 {
		goto H
	}
	bW = aB
	H = bV
	a5 = aC
I:
	jx = m.G1
	if a5 != 0 {
		goto J
	}
	eG = 1
K:
	if eG != 0 {
		goto L
	}
	bX = bW
M:
	jC = m.G1
	if jC == 0 {
		goto N
	}
	eJ = bX
	eK = a5
O:
	eL = eJ
	eM = eK
P:
	jE = m.G1
	if jE == 0 {
		goto Q
	}
	a7 = eL
	a8 = eM
	bY = aa
R:
	jH = m.G1
	if a8 != 0 {
		goto S
	}
	eO = 1
T:
	if eO != 0 {
		goto U
	}
	bZ = bY
V:
	jM = m.G1
	if jM == 0 {
		goto W
	}
	eS = O
	eT = a8
	eU = P
X:
	c9 = eS
	da = eT
	ac = bZ
	db = eU
Y:
	jN = m.G1
	if jN == 0 {
		goto Z
	}
	dc = a7
	W = V
aa:
	jQ = m.G1
	if jQ == 0 {
		goto ab
	}
	eV = dc
ac:
	ad = eV
	eW = c9
	eX = da
	b0 = db
	eY = Q
	eZ = R
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jR = m.G1
	if jR == 0 {
		goto ae
	}
	aD = eW
	ba = eX
	aE = eY
	aF = eZ
af:
	jU = m.G1
	if ba != 0 {
		goto ag
	}
	e1 = 1
ah:
	if e1 != 0 {
		goto ai
	}
	e2 = ba
aj:
	jZ = m.G1
	if jZ == 0 {
		goto ak
	}
	e5 = aD
	e6 = e2
	e7 = b0
al:
	de = e5
	e8 = e6
	df = e7
am:
	j0 = m.G1
	if j0 == 0 {
		goto an
	}
	fb = ad
	fc = e8
ao:
	bb = fb
	fd = de
	fe = fc
	b2 = df
	b3 = aE
	b4 = aF
ap:
	j1 = m.G1
	if j1 == 0 {
		goto aq
	}
	aH = fd
	bc = fe
ar:
	j3 = m.G1
	if bc != 0 {
		goto as
	}
	fg = 1
at:
	if fg != 0 {
		goto au
	}
	dh = bb
av:
	j8 = m.G1
	if j8 == 0 {
		goto aw
	}
	fk = aH
	fl = bc
	fm = b2
ax:
	fn = dh
	fo = fk
	fp = fl
	di = fm
ay:
	j9 = m.G1
	if j9 == 0 {
		goto az
	}
	aJ = fn
	bd = H
	be = fo
	bf = fp
aA:
	kc = m.G1
	if bf != 0 {
		goto aB
	}
	fr = 1
aC:
	if fr != 0 {
		goto aD
	}
	dk = bd
aE:
	kh = m.G1
	if kh == 0 {
		goto aF
	}
	fu = aJ
	fv = bf
aG:
	fw = fu
	fx = dk
	fy = fv
aH:
	ki = m.G1
	if ki == 0 {
		goto aI
	}
	fD = fw
	fE = fx
	fF = be
aJ:
	dm = fD
	dn = fE
	b5 = fF
	bg = fy
	J = ac
	aL = di
	b6 = b3
	b7 = W
	b8 = b4
g:
	kl = m.G1
	if kl == 0 {
		goto aK
	}
	aM = dm
	bh = dn
aL:
	kn = m.G1
	if bh != 0 {
		goto aM
	}
	fH = 1
aN:
	if fH != 0 {
		goto aO
	}
	fI = bh
aP:
	ks = m.G1
	if ks == 0 {
		goto aQ
	}
	fL = aM
	fM = fI
	fN = bg
aR:
	fO = fL
	fP = fM
	fQ = fN
aS:
	ku = m.G1
	if ku == 0 {
		goto aT
	}
	fT = fO
	fU = fP
	fV = b5
aU:
	S = fT
	fW = fU
	aN = fV
	fX = fQ
	dq = b6
	dr = b7
	ds = b8
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ky = m.G1
	if ky == 0 {
		goto aW
	}
	bj = fW
	b9 = fX
aX:
	kA = m.G1
	if kA == 0 {
		goto aY
	}
	ca = bj
	bk = b9
	ae = dq
	af = dr
	ag = ds
aZ:
	kM = m.G1
	if bk != 0 {
		goto a0
	}
	f1 = 1
a1:
	if f1 != 0 {
		goto a2
	}
	ch = ca
a3:
	lw = m.G1
	if lw == 0 {
		goto a4
	}
	gc = ch
	gd = bk
a5:
	ge = gc
	dz = gd
a6:
	lx = m.G1
	if lx == 0 {
		goto a7
	}
	gi = ge
	gj = dz
a8:
	cj = gi
	aP = gj
	aQ = ae
	K = af
	L = ag
b:
	lA = m.G1
	if lA == 0 {
		goto a9
	}
	dA = S
	gn = cj
	dB = aN
ba:
	lB = m.G1
	if lB == 0 {
		goto bb
	}
	cl = gn
bc:
	lD = m.G1
	if lD == 0 {
		goto bd
	}
	gp = dB
be:
	gq = dA
	gr = cl
	aR = gp
	gs = aP
	cm = aL
	cn = aQ
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lE = m.G1
	if lE == 0 {
		goto bg
	}
	cp = gq
	N = gr
	bl = gs
bh:
	lJ = m.G1
	if bl != 0 {
		goto bi
	}
	gx = 1
bj:
	if gx != 0 {
		goto bk
	}
	cq = cp
bl:
	lO = m.G1
	if lO == 0 {
		goto bm
	}
	gA = bl
	gB = cm
	gC = cn
bn:
	bn = cq
	gD = gA
	cr = gB
	cs = gC
bo:
	lQ = m.G1
	if lQ == 0 {
		goto bp
	}
	ct = gD
bq:
	lT = m.G1
	if lT == 0 {
		goto br
	}
	X = bn
	bo = ct
bs:
	lX = m.G1
	if bo != 0 {
		goto bt
	}
	gG = 1
bu:
	if gG != 0 {
		goto bv
	}
bw:
	l2 = m.G1
	if l2 == 0 {
		goto bx
	}
	gJ = X
	gK = bo
by:
	bp = gJ
	bq = gK
c:
	l5 = m.G1
	if l5 == 0 {
		goto bz
	}
	gN = N
	gO = aR
bA:
	gP = bp
	gQ = gN
	cv = gO
	cw = bq
	cx = cr
	br = cs
bB:
	l6 = m.G1
	if l6 == 0 {
		goto bC
	}
	aS = gP
	cy = gQ
bD:
	l7 = m.G1
	if l7 == 0 {
		goto bE
	}
	cz = cy
	gT = cv
	gU = f
bF:
	gV = aS
	cA = gT
	gW = cw
	bs = gU
	gX = cx
	gY = F
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ma = m.G1
	if ma == 0 {
		goto bH
	}
	cC = gV
	bt = gW
	bu = gX
	bv = gY
bI:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(g == 10) != 0 {
		goto bJ
	}
	gZ = cC
bK:
	mj = m.G1
	if mj == 0 {
		goto bL
	}
	g3 = gZ
	g4 = cA
	g5 = bs
bM:
	dF = g3
	dG = cz
	bw = g4
	bx = bt
	by = g5
	bz = bu
	bA = bv
h:
	mk = m.G1
	if mk == 0 {
		goto bN
	}
	cE = dF
	cF = dG
bO:
	ml = m.G1
	if ml == 0 {
		goto bP
	}
	g8 = cF
	e = J
	g9 = E
	ak = bA
bQ:
	ha = cE
	hb = g8
	dH = bw
	hc = bx
	bB = by
	al = bz
	am = br
	hd = B
	an = K
	ao = L
	I = g9
	dI = C
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mo = m.G1
	if mo == 0 {
		goto bS
	}
	cH = ha
	cI = hb
	bC = hc
	y = hd
bT:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(g == 11) != 0 {
		goto bU
	}
bV:
	mu = m.G1
	if mu == 0 {
		goto bW
	}
	cJ = cH
	bD = cI
	ap = dH
	U = dI
bX:
	my = m.G1
	if bD != 0 {
		goto bY
	}
	hh = 1
bZ:
	if hh != 0 {
		goto b0
	}
	cK = cJ
b1:
	mD = m.G1
	if mD == 0 {
		goto b2
	}
	hm = bD
	hn = bC
	ho = bB
b3:
	bF = cK
	hp = hm
	dK = hn
	bG = ho
b4:
	mE = m.G1
	if mE == 0 {
		goto b5
	}
	cL = hp
b6:
	mH = m.G1
	if mH == 0 {
		goto b7
	}
	dM = bF
	cM = cL
	dN = dK
b8:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(g == 13) != 0 {
		goto b9
	}
ca:
	hr = dM
	hs = cM
	ht = dN
cb:
	mL = m.G1
	if mL == 0 {
		goto cc
	}
	bH = hr
	bI = hs
	cN = ht
cd:
	mN = m.G1
	if bI != 0 {
		goto ce
	}
	hw = 1
cf:
	if hw != 0 {
		goto cg
	}
	dO = bH
	hy = bI
ch:
	mT = m.G1
	if mT == 0 {
		goto ci
	}
	hA = dO
	hB = hy
	hC = ap
	hD = cN
	hE = bG
	hF = al
	hG = am
	hH = an
	hI = ao
	hJ = I
cj:
	dU = hA
	dV = hB
	dW = hC
	dX = hD
	dY = hE
	dZ = hF
	d0 = hG
	d1 = hH
	d2 = hI
	d3 = hJ
i:
	m1 = m.G1
	if m1 == 0 {
		goto ck
	}
	hK = dU
cl:
	bM = hK
	d4 = dV
	d5 = dW
	bN = dX
	bO = dY
	ar = e
	as = dZ
	at = d0
	au = y
	av = d1
	aw = d2
	ax = d3
	ay = ak
	az = U
j:
	m3 = m.G1
	if m3 == 0 {
		goto cm
	}
	cS = d4
	Z = d5
cn:
	m4 = m.G1
	if m4 == 0 {
		goto co
	}
	hP = bM
	hQ = cS
	hR = bO
cp:
	aU = hP
	hS = hQ
	hT = bN
	cT = hR
cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m5 = m.G1
	if m5 == 0 {
		goto cr
	}
	cU = hS
	bP = hT
cs:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(g == 15) != 0 {
		goto ct
	}
cu:
	na = m.G1
	if na == 0 {
		goto cv
	}
	hX = aU
	hY = cU
	hZ = cT
cw:
	nb = m.G1
	if nb == 0 {
		goto cx
	}
	h0 = hX
cy:
	bQ = h0
	d6 = hY
	aV = bP
	cW = hZ
k:
	nd = m.G1
	if nd != 0 {
		goto cz
	}
	cX = base.B2i32(bQ&8 == 0)
cA:
	ne = m.G1
	if ne == 0 {
		goto cB
	}
	aW = bQ
	bR = cX
	aX = Z
	aY = cW
cC:
	ni = m.G1
	if bR != 0 {
		goto cD
	}
	h2 = 1
cE:
	if h2 != 0 {
		goto cF
	}
	h3 = bR
cG:
	nn = m.G1
	if nn == 0 {
		goto cH
	}
	h6 = aW
	h7 = h3
cI:
	cZ = h6
	aA = h7
	a0 = aX
	a1 = aY
d:
	np = m.G1
	nq = m.G1
	if nq != 0 {
		goto cJ
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a2 = h8
	h9 = base.B2i32(h8 < nr)
cK:
	if h9 != 0 {
		goto cL
	}
	ia = 1
cM:
	if ia != 0 {
		goto cN
	}
cO:
	nw = m.G1
	if nw == 0 {
		goto cP
	}
	id = a2
cQ:
	c1 = id
	d9 = aA
	c2 = b
	ea = a0
	eb = aV
	ec = a1
	ed = ar
	ee = as
	ef = at
	eg = au
	eh = av
	ei = aw
	ej = ax
	ek = ay
	el = az
l:
	ny = m.G1
	if ny == 0 {
		goto cR
	}
cS:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(g == 18) != 0 {
		goto cT
	}
cU:
	ie = c1
cV:
	nC = m.G1
	if nC != 0 {
		goto cW
	}
	ig = 101
cX:
	em = ig
m:
	nD = m.G1
	if nD == 0 {
		goto cY
	}
e:
	m.StepsLeft = c
	return
s:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + -64
	io = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(A)))
	iq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(A)+12))
	is = *(*int32)(unsafe.Add(a, uint32(A)+16))
	it = *(*int32)(unsafe.Add(a, uint32(A)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(A)+24))
	iv = *(*int32)(unsafe.Add(a, uint32(A)+28))
	iw = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(A)+36))
	iy = *(*int32)(unsafe.Add(a, uint32(A)+40))
	iz = *(*int32)(unsafe.Add(a, uint32(A)+44))
	iA = *(*int32)(unsafe.Add(a, uint32(A)+48))
	iB = *(*int32)(unsafe.Add(a, uint32(A)+52))
	iC = *(*int32)(unsafe.Add(a, uint32(A)+56))
	iD = *(*int32)(unsafe.Add(a, uint32(A)+60))
	iE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = ip
	aB = iE
	en = iq
	eo = ir
	O = is
	aC = it
	ep = iu
	aa = iv
	P = iw
	Q = ix
	B = iy
	V = iz
	R = iA
	E = iB
	F = iC
	C = iD
	goto t
a:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = x
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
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
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = w
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - -64
	m.StepsLeft = c
	return
u:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	g = iL
	goto v
w:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if iN != 0 {
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)))
	iP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bS = base.B2i32(iP == 0)
	f = iO
	goto x
y:
	if bS != 0 {
		iS = *(*int32)(unsafe.Add(a, uint32(d)+8))
		a3 = iS
		goto z
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if iR == 0 {
		goto e
	}
	em = 7
	goto m
A:
	if a3 != 0 {
		c4 = bS
		b = a3
		goto f
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+201)))
	if eq != 0 {
		ie = aB
		goto cV
	}
	a4 = eq
	goto B
C:
	es = 0
	iV = m.G1
	if iV == 2 {
		goto cZ
	}
	ab = d
	eu = es
c0:
	i2 = m.G1
	if i2 == 2 {
		goto c1
	}
	ev = es
c2:
	i9 = m.G1
	if i9 == 0 {
		goto c3
	}
	bT = eu
c4:
	jb = m.G1
	if jb == 0 {
		goto c5
	}
	c3 = bT
c6:
	jd = m.G1
	ez = 0
	if base.B2i32(jd == ez)|base.B2i32(ev == ez) != 0 {
		goto c7
	}
	eA = c3
c8:
	eB = eA
c9:
	jg = m.G1
	if jg == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jq = m.G1
	if jq == 1 {
		h = aB
		i = a4
		j = a3
		k = O
		l = aC
		n = f
		o = aa
		p = P
		q = Q
		r = B
		s = V
		t = R
		u = E
		v = F
		w = C
		x = 0
		goto a
	}
	bU = eD
	goto D
cZ:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 8
	iZ = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(et)))
	i1 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ab = i0
	eu = i1
	goto c0
db:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = 0
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = ab
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = c3
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 8
	eD = 0
	goto n
c1:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	ev = i8
	goto c2
c3:
	ja = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bT = ja
	goto c4
c5:
	if bT != 0 {
		eB = bT
		goto c9
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if ew == 0 {
		goto dc
	}
	ey = ew
dd:
	c3 = ey
	goto c6
dc:
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+27)))
	ex = jc | 128
	*(*uint16)(unsafe.Add(a, uint32(ab)+27)) = uint16(ex)
	ey = ex
	goto dd
c7:
	m.StepsLeft = c - 1
	je = Fn2467(m, ab)
	a = m.M
	c = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		goto db
	}
	eA = je
	goto c8
da:
	eD = eB
	goto n
E:
	if bU != 0 {
		c4 = a4
		b = bU
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	c1 = aB
	d9 = a4
	c2 = 0
	ea = O
	eb = aC
	ec = f
	ed = aa
	ee = P
	ef = Q
	eg = B
	eh = V
	ei = R
	ej = E
	ek = F
	el = C
	goto l
F:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	bV = base.B2i32(jt&8 == 0)
	goto G
H:
	if bV != 0 {
		dm = aB
		dn = bV
		b5 = O
		bg = aC
		J = aa
		aL = P
		b6 = Q
		b7 = V
		b8 = R
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+176))
	eE = *(*int32)(unsafe.Add(a, uint32(c5)+96))
	jv = base.B2i32(eE == 0)
	if eE == 0 {
		dm = jv
		dn = c5
		b5 = O
		bg = aC
		J = aa
		aL = P
		b6 = Q
		b7 = V
		b8 = R
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bW = eF
	H = c5
	a5 = base.B2i32(eF < jw)
	goto I
J:
	eG = jx
	goto K
L:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(g == 1) != 0 {
		goto de
	}
	c7 = bW
df:
	jB = m.G1
	if jB == 0 {
		eL = c7
		eM = a5
		goto P
	}
	bX = c7
	goto M
de:
	c6 = 0
	m.StepsLeft = c - 1
	jz = Fn2482(m, b, 84, c6, c6, c6)
	a = m.M
	c = m.StepsLeft
	eH = 1
	jA = m.G1
	if jA == eH {
		h = bW
		i = H
		j = b
		k = O
		l = a5
		n = f
		o = aa
		p = P
		q = Q
		r = B
		s = V
		t = R
		u = E
		v = F
		w = C
		x = eH
		goto a
	}
	c7 = jz
	goto df
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX + 1
	eI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a6 = eI + bX*20
	ih = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+1)) = ih
	jD = 84
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(jD)
	*(*int64)(unsafe.Add(a, uint32(a6)+9)) = ih
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 0
	eJ = a6
	eK = eI
	goto O
Q:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jG = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a7 = jG
	a8 = base.B2i32(eN < jF)
	bY = eN
	goto R
S:
	eO = jH
	goto T
U:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(g == 2) != 0 {
		goto dg
	}
	c8 = bY
dh:
	jL = m.G1
	if jL == 0 {
		c9 = O
		da = a8
		ac = c8
		db = P
		goto Y
	}
	bZ = c8
	goto V
dg:
	eP = 0
	m.StepsLeft = c - 1
	jJ = Fn2482(m, b, 35, a7, eP, eP)
	a = m.M
	c = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		h = a7
		i = H
		j = b
		k = O
		l = a8
		n = f
		o = bY
		p = P
		q = Q
		r = B
		s = V
		t = R
		u = E
		v = F
		w = C
		x = 2
		goto a
	}
	c8 = jJ
	goto dh
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ + 1
	eQ = bZ * 20
	eR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a9 = eQ + eR
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9))) = 35
	eS = a9
	eT = eQ
	eU = eR
	goto X
Z:
	jO = *(*int32)(unsafe.Add(a, uint32(H)+100))
	jP = *(*int32)(unsafe.Add(a, uint32(H)+96))
	dc = base.B2i32(0 < jP)
	W = jO
	goto aa
ab:
	if dc != 0 {
		eV = 0
		goto ac
	}
	bb = 0
	fd = c9
	fe = da
	b2 = db
	b3 = Q
	b4 = R
	goto ap
ae:
	jS = *(*int32)(unsafe.Add(a, uint32(H)+92))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aD = e0
	ba = base.B2i32(e0 < jT)
	aE = ad + W
	aF = jS
	goto af
ag:
	e1 = jU
	goto ah
ai:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(g == 3) != 0 {
		goto di
	}
	dd = ba
dj:
	jY = m.G1
	if jY == 0 {
		de = aD
		e8 = dd
		df = b0
		goto am
	}
	e2 = dd
	goto aj
di:
	m.StepsLeft = c - 1
	jW = Fn2482(m, b, 95, aF, ad, aE)
	a = m.M
	c = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		h = ad
		i = H
		j = b
		k = aD
		l = ba
		n = f
		o = ac
		p = b0
		q = aE
		r = B
		s = W
		t = aF
		u = E
		v = F
		w = C
		x = 3
		goto a
	}
	dd = jW
	goto dj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD + 1
	e3 = aD * 20
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = e3 + e4
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = 95
	e5 = aG
	e6 = e3
	e7 = e4
	goto al
an:
	b1 = ad + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+96))
	fa = base.B2i32(b1 < e9)
	if b1 < e9 {
		ad = b1
		eW = de
		eX = fa
		b0 = df
		eY = aE
		eZ = aF
		goto ad
	}
	fb = b1
	fc = fa
	goto ao
aq:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aH = ff
	bc = base.B2i32(ff < j2)
	goto ar
as:
	fg = j3
	goto at
au:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(g == 4) != 0 {
		goto dk
	}
	dg = bb
dl:
	j7 = m.G1
	if j7 == 0 {
		fn = dg
		fo = aH
		fp = bc
		di = b2
		goto ay
	}
	dh = dg
	goto av
dk:
	m.StepsLeft = c - 1
	j5 = Fn2482(m, b, 85, W, bb, 0)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		h = bb
		i = H
		j = b
		k = aH
		l = bc
		n = f
		o = ac
		p = b2
		q = b3
		r = B
		s = W
		t = b4
		u = E
		v = F
		w = C
		x = 4
		goto a
	}
	dg = j5
	goto dl
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 1
	fh = aH * 20
	fi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = fh + fi
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = fj
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aI))) = 85
	fk = aI
	fl = fh
	fm = fi
	goto ax
az:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kb = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aJ = fq
	bd = kb
	be = ac + 1
	bf = base.B2i32(fq < ka)
	goto aA
aB:
	fr = kc
	goto aC
aD:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(g == 5) != 0 {
		goto dm
	}
	dj = bd
dn:
	kg = m.G1
	if kg == 0 {
		fw = aJ
		fx = dj
		fy = bf
		goto aH
	}
	dk = dj
	goto aE
dm:
	m.StepsLeft = c - 1
	ke = Fn2482(m, b, 39, bd, be, 0)
	a = m.M
	c = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		h = aJ
		i = bd
		j = b
		k = be
		l = bf
		n = f
		o = ac
		p = di
		q = b3
		r = B
		s = W
		t = b4
		u = E
		v = F
		w = C
		x = 5
		goto a
	}
	dj = ke
	goto dn
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ + 1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aK = fs + aJ*20
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ft
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aK))) = 39
	fu = aK
	fv = fs
	goto aG
aI:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kj = *(*int32)(unsafe.Add(a, uint32(b)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+83)))
	if fA == 0 {
		goto do
	}
	dl = 28480904
	fC = fA
dp:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = fz
	fD = dl
	fE = fC
	fF = fz
	goto aJ
do:
	fB = ac * 20
	kk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dl = fB + kk
	fC = fB
	goto dp
aK:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	km = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aM = fG
	bh = base.B2i32(fG < km)
	goto aL
aM:
	fH = kn
	goto aN
aO:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(g == 6) != 0 {
		goto dq
	}
	dp = bh
dr:
	kr = m.G1
	if kr == 0 {
		fO = aM
		fP = dp
		fQ = bg
		goto aS
	}
	fI = dp
	goto aP
dq:
	do = 0
	m.StepsLeft = c - 1
	kp = Fn2482(m, b, 71, do, do, do)
	a = m.M
	c = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		h = aM
		i = bh
		j = b
		k = b5
		l = bg
		n = f
		o = J
		p = aL
		q = b6
		r = B
		s = b7
		t = b8
		u = E
		v = F
		w = C
		x = 6
		goto a
	}
	dp = kp
	goto dr
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM + 1
	fJ = aM * 20
	fK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bi = fJ + fK
	ii = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+1)) = ii
	kt = 71
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(kt)
	*(*int64)(unsafe.Add(a, uint32(bi)+9)) = ii
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = 0
	fL = bi
	fM = fJ
	fN = fK
	goto aR
aT:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kw = *(*int32)(unsafe.Add(a, uint32(b)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+83)))
	if fR != 0 {
		goto ds
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fS = kx
dt:
	*(*int32)(unsafe.Add(a, uint32(fS)+8)) = kv
	fT = 0
	fU = fR
	fV = 12
	goto aU
ds:
	fS = 28480904
	goto dt
aW:
	fY = int32(1) << (uint(S) % 32)
	kz = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bj = fY
	b9 = base.B2i32(fY&kz == 0)
	goto aX
aY:
	if b9 != 0 {
		cj = bj
		aP = b9
		aQ = dq
		K = dr
		L = ds
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kB | bj
	if S == 1 {
		goto o
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(aN+kD-8)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+9)))
	if kF == 0 {
		goto o
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kG | bj
o:
	kH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(aN+kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	kK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = f0
	bk = base.B2i32(f0 < kL)
	ae = int32(uint32(kK)>>(uint(S)%32)) & 1
	af = kJ
	ag = kI
	goto aZ
a0:
	f1 = kM
	goto a1
a2:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(g == 7) != 0 {
		goto du
	}
	dy = ca
dv:
	lv = m.G1
	if lv == 0 {
		ge = dy
		dz = bk
		goto a6
	}
	ch = dy
	goto a3
du:
	f2 = 2
	dt = 0
	kO = m.G1
	if kO == f2 {
		goto dw
	}
	T = b
	cb = f2
	cc = S
	cd = ae
	ce = af
	du = ag
	f3 = dt
dx:
	k0 = m.G1
	if k0 == 2 {
		goto dy
	}
	f4 = dt
dz:
	k7 = m.G1
	k8 = m.G1
	if k8 != 0 {
		goto dA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(T)+108))
	k9 = *(*int32)(unsafe.Add(a, uint32(T)+112))
	cf = f5
	f6 = base.B2i32(f5 < k9)
dB:
	if f6 != 0 {
		goto dC
	}
	f7 = 1
dD:
	if f7 != 0 {
		goto dE
	}
	cg = cf
dF:
	le = m.G1
	if le == 0 {
		goto dG
	}
dH:
	dx = cg
dI:
	lg = m.G1
	if lg == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lu = m.G1
	if lu == 1 {
		h = S
		i = ca
		j = b
		k = aN
		l = bk
		n = f
		o = J
		p = aL
		q = ae
		r = B
		s = af
		t = ag
		u = E
		v = F
		w = C
		x = 7
		goto a
	}
	dy = ga
	goto dv
dw:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 28
	kS = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(ah)))
	kU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	kX = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	kY = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	kZ = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	T = kT
	cb = kU
	cc = kV
	cd = kW
	ce = kX
	du = kY
	f3 = kZ
	goto dx
dK:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = T
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = cf
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 28
	ga = 0
	goto p
dy:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	f4 = k6
	goto dz
dA:
	cf = f3
	f6 = dt
	goto dB
dC:
	f7 = k7
	goto dD
dE:
	la = m.G1
	f8 = 0
	if base.B2i32(la == f8)|base.B2i32(f4 == f8) != 0 {
		goto dL
	}
	dv = cf
dM:
	ld = m.G1
	if ld == 0 {
		dx = dv
		goto dI
	}
	cg = dv
	goto dF
dL:
	m.StepsLeft = c - 1
	lb = Fn2482(m, T, cb, cc, cd, ce)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dK
	}
	dv = lb
	goto dM
dG:
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = cg + 1
	lf = *(*int32)(unsafe.Add(a, uint32(T)+104))
	ai = lf + cg*20
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = dw
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cc
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(dw)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(dw)
	goto dH
dJ:
	lh = *(*int32)(unsafe.Add(a, uint32(T)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+83)))
	if li == 0 {
		goto dN
	}
dO:
	ga = dx
	goto p
dN:
	lj = *(*int32)(unsafe.Add(a, uint32(T)+104))
	f9 = lj + dx*20
	*(*int32)(unsafe.Add(a, uint32(f9)+16)) = du
	lk = 253
	*(*uint8)(unsafe.Add(a, uint32(f9)+1)) = uint8(lk)
	goto dO
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch + 1
	gb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aO = gb + ch*20
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aO))) = 64770
	gc = aO
	gd = gb
	goto a5
a7:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+201)))
	if gf != 0 {
		cj = gf
		aP = dz
		aQ = ae
		K = af
		L = ag
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ly = base.B2i32(ci <= 0)
	if ci <= 0 {
		cj = ci
		aP = ly
		aQ = ae
		K = af
		L = ag
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gh = gg + ci*20 - 18
	lz = 1
	*(*uint16)(unsafe.Add(a, uint32(gh))) = uint16(lz)
	gi = gh
	gj = gg
	goto a8
a9:
	gk = aN + 16
	ck = S + 1
	gl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gm = base.B2i32(ck < gl)
	if ck < gl {
		S = ck
		fW = gm
		aN = gk
		fX = aP
		dq = aQ
		dr = K
		ds = L
		goto aV
	}
	dA = ck
	gn = gm
	dB = gk
	goto ba
bb:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+244))
	cl = base.B2i32(lC <= 0)
	goto bc
bd:
	if cl != 0 {
		gP = dA
		gQ = cl
		cv = dB
		cw = aP
		cx = aL
		br = aQ
		goto bB
	}
	gp = 0
	goto be
bg:
	gt = 0
	lF = *(*int32)(unsafe.Add(a, uint32(d)+292))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+aR<<2)))
	gu = *(*int32)(unsafe.Add(a, uint32(lG)+52))
	if gu == gt {
		dC = gt
		goto q
	}
	co = gu
dP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lH = *(*int32)(unsafe.Add(a, uint32(co)))
	if lH == f {
		dC = co
		goto q
	}
	gv = *(*int32)(unsafe.Add(a, uint32(co)+24))
	if gv != 0 {
		co = gv
		goto dP
	}
	dC = 0
q:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cp = gw
	N = dC
	bl = base.B2i32(gw < lI)
	goto bh
bi:
	gx = lJ
	goto bj
bk:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(g == 8) != 0 {
		goto dQ
	}
	dE = cp
dR:
	lN = m.G1
	if lN == 0 {
		bn = dE
		gD = bl
		cr = cm
		cs = cn
		goto bo
	}
	cq = dE
	goto bl
dQ:
	dD = 0
	m.StepsLeft = c - 1
	lL = Fn2482(m, b, 174, dD, dD, dD)
	a = m.M
	c = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		h = cp
		i = N
		j = b
		k = aR
		l = bl
		n = f
		o = J
		p = cm
		q = cn
		r = B
		s = K
		t = L
		u = E
		v = F
		w = C
		x = 8
		goto a
	}
	dE = lL
	goto dR
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq + 1
	gy = cq * 20
	gz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = gy + gz
	ij = 0
	*(*int64)(unsafe.Add(a, uint32(bm)+1)) = ij
	lP = 174
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(lP)
	*(*int64)(unsafe.Add(a, uint32(bm)+9)) = ij
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 0
	gA = gy
	gB = gz
	gC = bm
	goto bn
bp:
	lR = *(*int32)(unsafe.Add(a, uint32(b)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+83)))
	ct = lS
	goto bq
br:
	if ct != 0 {
		bp = bn
		bq = ct
		goto c
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bn < 0 {
		goto dS
	}
	gE = bn
dT:
	gF = lU + gE*20
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+1)))
	X = gF
	bo = base.B2i32(lW == 0)
	goto bs
dS:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gE = lV - 1
	goto dT
bt:
	gG = lX
	goto bu
bv:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(g == 9) != 0 {
		goto dU
	}
dV:
	l1 = m.G1
	if l1 == 0 {
		bp = X
		bq = bo
		goto c
	}
	goto bw
dU:
	m.StepsLeft = c - 1
	Fn2470(m, b, X, N, -12)
	a = m.M
	c = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		h = X
		i = N
		j = b
		k = aR
		l = bo
		n = f
		o = J
		p = cr
		q = cs
		r = B
		s = K
		t = L
		u = E
		v = F
		w = C
		x = 9
		goto a
	}
	goto dV
bx:
	gH = base.B2i32(N == 0)
	if N == 0 {
		bp = X
		bq = gH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = N
	l3 = 244
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(l3)
	l4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gI = l4 + 1
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = gI
	gJ = gI
	gK = gH
	goto by
bz:
	cu = aR + 1
	gL = *(*int32)(unsafe.Add(a, uint32(d)+244))
	gM = base.B2i32(cu < gL)
	if cu < gL {
		gq = bp
		gr = gM
		aR = cu
		gs = bq
		cm = cr
		cn = cs
		goto bf
	}
	gN = gM
	gO = cu
	goto bA
bC:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aS = gS
	cy = base.B2i32(gS == gR)
	goto bD
bE:
	if cy != 0 {
		dF = aS
		dG = cy
		bw = cv
		bx = cw
		by = f
		bz = cx
		bA = F
		goto h
	}
	l8 = base.B2i32(aS <= 0)
	if aS <= 0 {
		dF = aS
		dG = l8
		bw = cv
		bx = cw
		by = f
		bz = cx
		bA = F
		goto h
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cz = l9
	gT = 0
	gU = 12
	goto bF
bH:
	mb = *(*int32)(unsafe.Add(a, uint32(d)+200))
	cB = bs + mb
	mc = *(*int32)(unsafe.Add(a, uint32(cB-12)))
	md = *(*int32)(unsafe.Add(a, uint32(cB-8)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(cB-4))))
	mf = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = mf
	bt = me
	bu = md
	bv = mc
	goto bI
bJ:
	m.StepsLeft = c - 1
	mh = Fn3045(m, cz, 173, bv, bu, bt, cC, -1)
	a = m.M
	c = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		h = cC
		i = cz
		j = b
		k = cA
		l = bt
		n = bs
		o = J
		p = bu
		q = br
		r = B
		s = K
		t = L
		u = E
		v = bv
		w = C
		x = 10
		goto a
	}
	gZ = mh
	goto bK
bL:
	g0 = bs + 16
	cD = cA + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	g2 = base.B2i32(cD < g1)
	if cD < g1 {
		gV = g2
		cA = cD
		gW = bt
		bs = g0
		gX = bu
		gY = bv
		goto bG
	}
	g3 = g2
	g4 = cD
	g5 = g0
	goto bM
bN:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	cE = g6
	cF = base.B2i32(g6&512 == 0)
	goto bO
bP:
	if cF != 0 {
		bM = cE
		d4 = cF
		d5 = bw
		bN = bx
		bO = by
		ar = J
		as = bz
		at = br
		au = B
		av = K
		aw = L
		ax = E
		ay = bA
		az = C
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+196))
	g7 = base.B2i32(cG == 0)
	if cG == 0 {
		bM = cE
		d4 = g7
		d5 = bw
		bN = bx
		bO = by
		ar = J
		as = bz
		at = br
		au = B
		av = K
		aw = L
		ax = cG
		ay = bA
		az = C
		goto j
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d)))
	mn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g8 = g7
	e = mn
	g9 = cG
	ak = mm
	goto bQ
bS:
	mp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	he = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	hf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(he+hf<<4)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	cH = hf
	cI = mr
	bC = he
	y = mp
	goto bT
bU:
	m.StepsLeft = c - 1
	Fn3046(m, d, 0, cH, cI, 113)
	a = m.M
	c = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		h = cH
		i = cI
		j = b
		k = dH
		l = bC
		n = bB
		o = e
		p = al
		q = am
		r = y
		s = an
		t = ao
		u = I
		v = ak
		w = dI
		x = 11
		goto a
	}
	goto bV
bW:
	mv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+108))
	mx = *(*int32)(unsafe.Add(a, uint32(e)+112))
	cJ = hg
	bD = base.B2i32(hg < mx)
	ap = mw
	U = y - 1
	goto bX
bY:
	hh = my
	goto bZ
b0:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(g == 12) != 0 {
		goto dW
	}
	dJ = cJ
dX:
	mC = m.G1
	if mC == 0 {
		bF = dJ
		hp = bD
		dK = bC
		bG = bB
		goto b4
	}
	cK = dJ
	goto b1
dW:
	hi = 0
	m.StepsLeft = c - 1
	mA = Fn2482(m, e, 118, hi, U, hi)
	a = m.M
	c = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		h = cJ
		i = bD
		j = b
		k = ap
		l = bC
		n = bB
		o = e
		p = al
		q = am
		r = y
		s = an
		t = ao
		u = I
		v = ak
		w = U
		x = 12
		goto a
	}
	dJ = mA
	goto dX
b2:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = cK + 1
	hj = cK * 20
	hk = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bE = hj + hk
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = hl
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = hl
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(bE))) = 118
	hm = hj
	hn = hk
	ho = bE
	goto b3
b5:
	mF = *(*int32)(unsafe.Add(a, uint32(e)))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+83)))
	cL = mG
	goto b6
b7:
	if cL != 0 {
		hr = bF
		hs = cL
		ht = dK
		goto cb
	}
	if bF < 0 {
		goto dY
	}
	dL = bF
dZ:
	hq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dM = dL
	cM = hq + dL*20
	dN = hq
	goto b8
dY:
	mI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	dL = mI - 1
	goto dZ
b9:
	m.StepsLeft = c - 1
	Fn2470(m, e, cM, ap, 0)
	a = m.M
	c = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		h = dM
		i = cM
		j = b
		k = ap
		l = dN
		n = bG
		o = e
		p = al
		q = am
		r = y
		s = an
		t = ao
		u = I
		v = ak
		w = U
		x = 13
		goto a
	}
	goto ca
cc:
	hu = *(*int32)(unsafe.Add(a, uint32(e)+108))
	hv = hu + 12
	mM = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bH = hu
	bI = base.B2i32(hv <= mM)
	cN = hv
	goto cd
ce:
	hw = mN
	goto cf
cg:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(g == 14) != 0 {
		goto d0
	}
	cO = bI
d1:
	mR = m.G1
	if mR != 0 {
		goto d2
	}
	if cO != 0 {
		dU = bH
		dV = cO
		dW = ap
		dX = cN
		dY = bG
		dZ = al
		d0 = am
		d1 = an
		d2 = ao
		d3 = I
		goto i
	}
	mS = *(*int32)(unsafe.Add(a, uint32(e)+108))
	hx = mS
d3:
	dO = hx
	hy = cO
	goto ch
d0:
	m.StepsLeft = c - 1
	mP = Fn2469(m, e)
	a = m.M
	c = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		h = bH
		i = bI
		j = b
		k = ap
		l = cN
		n = bG
		o = e
		p = al
		q = am
		r = y
		s = an
		t = ao
		u = I
		v = ak
		w = U
		x = 14
		goto a
	}
	cO = mP
	goto d1
d2:
	hx = bH
	goto d3
ci:
	hz = dO * 20
	aq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	G = hz + aq
	dP = hz
	aT = -48
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = dP + aq
	bJ = Y + 8
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(aT)+uint32(_consts[15]))))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dQ
	mU = int32(*(*int8)(unsafe.Add(a, uint32(aT)+uint32(_consts[16]))))
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = mU
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bK)
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[18]))))
	if mV&1 == 0 {
		goto r
	}
	if dQ <= 0 {
		goto r
	}
	mW = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mW + dQ
r:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(Y+16))) = dR
	*(*uint8)(unsafe.Add(a, uint32(Y+1))) = uint8(dR)
	cP = Y + 12
	mX = int32(*(*int8)(unsafe.Add(a, uint32(aT)+uint32(_consts[19]))))
	*(*int32)(unsafe.Add(a, uint32(cP))) = mX
	*(*uint16)(unsafe.Add(a, uint32(Y+2))) = uint16(dR)
	cQ = dP + 20
	bL = aT + 4
	if bL != 0 {
		dP = cQ
		aT = bL
		goto d4
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = mY + 12
	mZ = base.B2i32(aq == 0)
	if aq == 0 {
		dU = Y
		dV = mZ
		dW = cQ
		dX = cP
		dY = bL
		dZ = G
		d0 = bK
		d1 = aq
		d2 = bJ
		d3 = I
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+112)) = y
	m0 = 16
	*(*uint16)(unsafe.Add(a, uint32(G)+62)) = uint16(m0)
	*(*int32)(unsafe.Add(a, uint32(G)+208)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = y
	cR = y + 2
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(G)+148)) = cR
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = y + 1
	dS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dS == 0 {
		goto d5
	}
d6:
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if dT != 0 {
		ha = cR
		hb = dS
		dH = cQ
		hc = cP
		bB = bL
		al = G
		am = bK
		hd = y
		an = aq
		ao = bJ
		I = dT
		dI = U
		goto bR
	}
	hA = cR
	hB = dS
	hC = cQ
	hD = cP
	hE = bL
	hF = G
	hG = bK
	hH = aq
	hI = bJ
	hJ = dT
	goto cj
d5:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	goto d6
ck:
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	hK = m2
	goto cl
cm:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cS = base.B2i32(hL == 0)
	Z = hL
	goto cn
co:
	if cS != 0 {
		bQ = bM
		d6 = cS
		aV = bN
		cW = bO
		goto k
	}
	hM = bM & 65407
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(hM)
	hN = *(*int32)(unsafe.Add(a, uint32(Z)))
	hO = base.B2i32(hN <= 0)
	if hN <= 0 {
		bQ = hM
		d6 = hO
		aV = bN
		cW = bO
		goto k
	}
	hP = Z + 20
	hQ = hO
	hR = 0
	goto cp
cr:
	m6 = *(*int32)(unsafe.Add(a, uint32(aU-12)))
	m7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	cU = m7
	bP = m6
	goto cs
ct:
	m.StepsLeft = c - 1
	Fn3047(m, d, bP, cU)
	a = m.M
	c = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		h = aU
		i = cU
		j = b
		k = Z
		l = bP
		n = cT
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = ax
		v = ay
		w = az
		x = 15
		goto a
	}
	goto cu
cv:
	hU = aU + 16
	cV = cT + 1
	hV = *(*int32)(unsafe.Add(a, uint32(Z)))
	hW = base.B2i32(cV < hV)
	if cV < hV {
		aU = hU
		hS = hW
		hT = bP
		cT = cV
		goto cq
	}
	hX = hU
	hY = hW
	hZ = cV
	goto cw
cx:
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	h0 = nc
	goto cy
cz:
	cX = d6
	goto cA
cB:
	if cX != 0 {
		cZ = bQ
		aA = cX
		a0 = Z
		a1 = cW
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+176))
	cY = *(*int32)(unsafe.Add(a, uint32(d7)+96))
	nf = base.B2i32(cY == 0)
	if cY == 0 {
		cZ = d7
		aA = nf
		a0 = Z
		a1 = cY
		goto d
	}
	ng = *(*int32)(unsafe.Add(a, uint32(d7)+92))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = h1
	bR = base.B2i32(h1 < nh)
	aX = ng
	aY = cY
	goto cC
cD:
	h2 = ni
	goto cE
cF:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(g == 16) != 0 {
		goto d7
	}
	d8 = bR
d8:
	nm = m.G1
	if nm == 0 {
		cZ = aW
		aA = d8
		a0 = aX
		a1 = aY
		goto d
	}
	h3 = d8
	goto cG
d7:
	m.StepsLeft = c - 1
	nk = Fn2482(m, b, 119, aX, aY, 0)
	a = m.M
	c = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		h = aW
		i = bR
		j = b
		k = aX
		l = aV
		n = aY
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = ax
		v = ay
		w = az
		x = 16
		goto a
	}
	d8 = nk
	goto d8
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
	h4 = aW * 20
	no = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = h4 + no
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = h5
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = h5
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 119
	h6 = aZ
	h7 = h4
	goto cI
cJ:
	a2 = cZ
	h9 = aA
	goto cK
cL:
	ia = np
	goto cM
cN:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(g == 17) != 0 {
		goto d9
	}
ea:
	nv = m.G1
	if nv == 0 {
		c1 = a2
		d9 = aA
		c2 = b
		ea = a0
		eb = aV
		ec = a1
		ed = ar
		ee = as
		ef = at
		eg = au
		eh = av
		ei = aw
		ej = ax
		ek = ay
		el = az
		goto l
	}
	goto cO
d9:
	ib = 0
	ic = 1
	m.StepsLeft = c - 1
	nt = Fn2482(m, b, 9, ib, ic, ib)
	a = m.M
	c = m.StepsLeft
	nu = m.G1
	if nu == ic {
		h = a2
		i = aA
		j = b
		k = a0
		l = aV
		n = a1
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = ax
		v = ay
		w = az
		x = 17
		goto a
	}
	goto ea
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2 + 1
	nx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c0 = nx + a2*20
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c0))) = 9
	id = c0
	goto cQ
cR:
	nz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if nz != 0 {
		em = 1
		goto m
	}
	goto cS
cT:
	m.StepsLeft = c - 1
	Fn2471(m, c2, d)
	a = m.M
	c = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		h = c1
		i = d9
		j = c2
		k = ea
		l = eb
		n = ec
		o = ed
		p = ee
		q = ef
		r = eg
		s = eh
		t = ei
		u = ej
		v = ek
		w = el
		x = 18
		goto a
	}
	goto cU
cW:
	ig = ie
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = em
	goto e
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, ho, hp, hq, hr, hs, R, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, d, cp, N, g, j, k, f int32
	var h, i, o, eH, af, eI, eJ, eK, Q, aQ, U, hL, hM, hN, hO, hP int32
	var hQ, hR, l, hS, hT, eL, hU, hV, ah, c, e, cq, hW, bF, hX, cr int32
	var hY, eM, eN, hZ, h0, bd, h1, eO, cs, eP, h2, ct, h3, h4, bG, h5 int32
	var cu, h6, eQ, h7, h8, be, h9, bf, ia, ib, ic, aV, id, eR, cv, cw int32
	var ie, ig, ih, dI, eS, eT, eU, ii, ij, eV, eW, eX, dJ, dK, dL, ik int32
	var eY, eZ, e0, dM, p, ab, il, e1, im, aH, cx, in, e2, io, e3, ac int32
	var cy, ip, iq, ir, e4, is, e5, it, bH, iu, e6, iv, iw, ix, iy, iz int32
	var cz, iA, iB, cA, iC, iD, iE, dN, iF, iG, e7, iH, iI, e8, e9, fa int32
	var fb, dO, iJ, iK, cB, iL, iM, bI, bJ, iN, dP, cC, cD, iO, iP, cE int32
	var iQ, iR, iS, fc, dQ, dR, fd, fe, iT, ff, fg, fh, iU, iV, cF, bK int32
	var cG, dS, iW, iX, iY, aE, iZ, fi, bg, cH, i0, dT, i1, i2, fj, cI int32
	var i3, i4, aW, i5, i6, i7, aX, i8, i9, ja, bh, jb, bi, jc, jd, je int32
	var jf, jg, dU, jh, ji, jj, bL, fk, dV, jk, jl, jm, jn, jo, jp, jq int32
	var fl, jr, js, fm, jt, ju, fn, bj, fo, fp, dW, jv, cJ, jw, cK, dX int32
	var dY, fq, jx, jy, fr, fs, ft, dZ, jz, fu, jA, jB, jC, jD, fv, fw int32
	var jE, jF, jG, jH, jI, jJ, jK, d0, jL, jM, jN, fx, jO, d1, fy, jP int32
	var fz, aI, jQ, cL, fA, jR, jS, d2, fB, jT, fC, fD, fE, fF, bM, bk int32
	var aJ, V, n, O, jU, fG, cM, jV, jW, fH, jX, jY, fI, bl, cN, aY int32
	var jZ, j0, j1, ai, j2, fJ, j3, j4, j5, q, j6, j7, bN, j8, cO, j9 int32
	var ka, kb, cP, kc, kd, cQ, ke, kf, kg, kh, fK, ki, kj, cR, fL, cS int32
	var cT, kk, kl, km, cU, cV, kn, cW, ko, kp, kq, kr, ks, bm, kt, ku int32
	var kv, kw, kx, d3, bO, fM, fN, fO, ky, kz, kA, kB, kC, kD, kE, fP int32
	var kF, fQ, d4, bn, kG, d5, kH, fR, bP, d6, d7, kI, fS, kJ, kK, aK int32
	var kL, fT, d8, kM, cX, cY, cZ, fU, fV, kN, fW, fX, fY, kO, fZ, c0 int32
	var kP, kQ, kR, kS, kT, kU, kV, bo, kW, kX, kY, f0, kZ, r, k0, k1 int32
	var f1, k2, k3, k4, c1, bQ, bR, k5, k6, k7, c2, k8, f2, c3, ad, k9 int32
	var d9, la, ea, f3, eb, f4, f5, ec, f6, f7, f8, ed, f9, lb, lc, ga int32
	var gb, gc, gd, ge, gf, c4, ld, le, ee, ef, eg, gg, lf, lg, lh, gh int32
	var gi, li, eh, gj, ei, aZ, lj, bS, lk, ll, lm, gk, ln, gl, gm, c5 int32
	var lo, lp, lq, ej, aF, lr, ek, el, c6, gn, gp, gq, ls, lt, c7, gr int32
	var gs, lu, lv, em, bT, S, lw, gt, lx, ly, lz, lA, lB, bp, c8, lC int32
	var gu, en, c9, da, lD, lE, lF, bq, eo, lG, br, lH, lI, bU, lJ, lK int32
	var lL, ep, lM, db, lN, bs, gv, gw, eq, gx, lO, bt, dc, lP, dd, bV int32
	var lQ, lR, gy, gz, gA, a0, de, bW, aL, aR, aS, lS, lT, lU, df, lV int32
	var er, gB, es, et, gC, dg, dh, di, lW, lX, lY, dj, lZ, gD, a1, a2 int32
	var aT, ak, al, aM, ma, mb, mc, P, md, me, gE, mf, aU, dk, mg, dl int32
	var mh, mi, mj, mk, ml, bX, mm, mn, mo, mp, bu, bY, gF, gG, mq, mr int32
	var ms, mt, mu, mv, mw, eu, mx, gH, ev, bZ, my, mz, gI, dm, gJ, mA int32
	var gK, mB, gL, mC, mD, ew, mE, ex, mF, mG, gM, mH, gN, dn, mI, gO int32
	var ey, mJ, gP, gQ, mK, mL, mM, mN, mO, mP, b0, mQ, mR, mS, gR, mT int32
	var bv, mU, gS, ez, gT, mV, mW, mX, mY, do, gU, mZ, gV, eA, dp, m0 int32
	var eB, gW, dq, gX, eC, eD, m1, gY, m2, m3, gZ, m4, g0, bw, bx, a3 int32
	var by, m5, dr, ds, dt, du, dv, dw, dx, dy, dz, m6, m7, m8, m9, na int32
	var nb, nc, nd, dA, ne, nf, ng, nh, ni, nj, nk, g1, nl, g2, dB, g3 int32
	var g4, eE, nm, g5, nn, no, np, nq, nr, ns, nt, g6, nu, nv, nw, nx int32
	var ny, nz, nA, bz, a4, a5, a6, a7, aN, a8, a9, ba, nB, nC, nD, nE int32
	var g7, g8, aO, ag, ae, W, X, L, Y, Z, aa, nF, nG, nH, nI, nJ int32
	var nK, nL, dC, nM, g9, nN, nO, nP, nQ, nR, ha, b1, dD, nS, nT, dE int32
	var nU, nV, nW, eF, nX, nY, hb, nZ, n0, hc, hd, he, hf, dF, n1, n2 int32
	var b2, n3, n4, n5, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, n6 int32
	var hg, am, an, ao, ap, aq, ar, as, aj, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, n7, hh, bb, bA, bc, bB, ce, bC, bD, cf, cg, ch int32
	var ci, cj, aP, ck, bE, cl, cm, cn, co, n8, n9, oa, ob, oc, od, hi int32
	var hj, oe, of, og, oh, oi, hk, hl, oj, ok, ol, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, om, on int32
	var oo, op, oq, or, T, os, ot, ou int32
	var ov, hm, eG, dG, ow, hn, dH int64
	_, _, _, _, _ = iG, iH, nn, nY, nZ
	aG = 0
	ho = m.G1
	if ho == 2 {
		goto C
	}
	d = l0
	cp = l1
	N = l2
	g = l3
	j = l4
	k = l5
	f = l6
	h = l7
	i = l8
	o = l9
	eH = aG
	af = aG
	eI = aG
	eJ = aG
	eK = aG
	Q = aG
	aQ = aG
	U = aG
D:
	hL = m.G1
	if hL == 2 {
		goto E
	}
	l = aG
F:
	hS = m.G1
	if hS == 0 {
		goto G
	}
	ah = eH
	c = eI
	e = eJ
	cq = eK
H:
	hW = m.G1
	if hW == 0 {
		goto I
	}
	bF = cq
J:
	hX = m.G1
	if hX == 0 {
		goto K
	}
	cr = cp
L:
	hY = m.G1
	eM = 0
	if base.B2i32(hY == eM)|base.B2i32(l == eM) != 0 {
		goto M
	}
N:
	h0 = m.G1
	if h0 == 0 {
		am = d
		an = cr
		ao = N
		ap = g
		aq = j
		ar = k
		as = f
		aj = h
		at = i
		au = o
		av = ah
		aw = af
		ax = c
		ay = l
		az = e
		aA = bF
		aB = Q
		aC = aQ
		aD = U
		goto b
	}
	bd = cr
O:
	h1 = m.G1
	if h1 == 0 {
		goto P
	}
	cs = bd
	eP = bF
Q:
	h2 = m.G1
	if h2 != 0 {
		goto R
	}
	ct = base.B2i32(ah == 0)
S:
	h3 = m.G1
	if h3 == 0 {
		goto T
	}
	bG = ct
U:
	h5 = m.G1
	if h5 == 0 {
		goto V
	}
	cu = cs
W:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(l == 1) != 0 {
		goto X
	}
Y:
	h8 = m.G1
	if h8 == 0 {
		am = d
		an = cu
		ao = N
		ap = g
		aq = j
		ar = k
		as = f
		aj = h
		at = i
		au = o
		av = ah
		aw = af
		ax = c
		ay = l
		az = e
		aA = bG
		aB = Q
		aC = aQ
		aD = U
		goto b
	}
	be = cu
Z:
	h9 = m.G1
	if h9 != 0 {
		goto aa
	}
	bf = N
ab:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(l == 2) != 0 {
		goto ac
	}
	aV = aQ
ad:
	id = m.G1
	if id == 0 {
		goto ae
	}
	cv = be
	cw = ah
af:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(l == 3) != 0 {
		goto ag
	}
ah:
	ih = m.G1
	if ih == 0 {
		goto ai
	}
	dI = cv
	eS = cw
	eT = bf
	eU = aV
aj:
	ii = m.G1
	if ii == 0 {
		goto ak
	}
	eV = eT
	eW = eU
al:
	eX = dI
	dJ = eS
	dK = eV
	dL = eW
am:
	ik = m.G1
	if ik == 0 {
		goto an
	}
	eZ = eX
ao:
	e0 = eZ
	dM = dJ
	p = dK
	ab = dL
ap:
	il = m.G1
	if il == 0 {
		goto aq
	}
	aH = e0
	cx = dM
ar:
	in = m.G1
	if in == 0 {
		goto as
	}
	ac = cx
	cy = af
at:
	ip = m.G1
	if ip == 0 {
		goto au
	}
	bH = cy
av:
	iu = m.G1
	if bH != 0 {
		goto aw
	}
	e6 = 1
ax:
	if e6 != 0 {
		goto ay
	}
az:
	iy = m.G1
	if iy == 0 {
		goto aA
	}
	cz = bH
aB:
	iA = m.G1
	if iA == 0 {
		goto aC
	}
	cA = cz
aD:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(l == 5) != 0 {
		goto aE
	}
	dN = cA
aF:
	iF = m.G1
	if iF == 0 {
		goto aG
	}
	e9 = dN
	fa = Q
aH:
	fb = e9
	dO = fa
aI:
	iJ = m.G1
	if iJ == 0 {
		goto aJ
	}
	cB = fb
aK:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(l == 6) != 0 {
		goto aL
	}
aM:
	bI = cB
	bJ = dO
f:
	iN = m.G1
	if iN == 0 {
		goto aN
	}
aO:
	dP = ac
	cC = bI
	cD = bJ
m:
	iO = m.G1
	if iO == 0 {
		goto aP
	}
	cE = dP
aQ:
	iQ = m.G1
	if iQ == 0 {
		goto aR
	}
	cF = cE
	bK = cC
	cG = cD
	dS = U
aS:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(l == 7) != 0 {
		goto aT
	}
	aE = cF
aU:
	iZ = m.G1
	if iZ == 0 {
		goto aV
	}
	bg = cG
	cH = dS
aW:
	i0 = m.G1
	if i0 == 0 {
		goto aX
	}
	cI = cH
aY:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(l == 8) != 0 {
		goto aZ
	}
a0:
	aW = cI
n:
	i5 = m.G1
	if i5 == 0 {
		goto a1
	}
	aX = bg
a2:
	i8 = m.G1
	if i8 == 0 {
		goto a3
	}
	bh = bK
a4:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(l == 9) != 0 {
		goto a5
	}
	d1 = bh
a6:
	if d1 != 0 {
		goto a7
	}
	fy = aE
a8:
	jP = m.G1
	if jP != 0 {
		goto a9
	}
	fz = fy
ba:
	aI = fz
o:
	jQ = m.G1
	if jQ == 0 {
		goto bb
	}
	fD = N
	fE = aE
	fF = ab
bc:
	bM = fD
	bk = fE
	aJ = aI
	V = aX
	n = fF
	O = aW
g:
	jU = m.G1
	if jU == 0 {
		goto bd
	}
	bl = aH
	cN = bM
	aY = bk
be:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(l == 10) != 0 {
		goto bf
	}
	ai = cN
bg:
	j2 = m.G1
	if ai != 0 {
		goto bh
	}
	fJ = 1
bi:
	if fJ == 0 {
		am = d
		an = bl
		ao = ai
		ap = g
		aq = j
		ar = k
		as = f
		aj = h
		at = i
		au = o
		av = aY
		aw = aJ
		ax = c
		ay = l
		az = e
		aA = p
		aB = V
		aC = n
		aD = O
		goto b
	}
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(l == 11) != 0 {
		goto bj
	}
	q = aJ
bk:
	j6 = m.G1
	if j6 == 0 {
		goto bl
	}
	bN = bl
bm:
	j8 = m.G1
	if j8 == 0 {
		goto bn
	}
	cO = aY
bo:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(l == 12) != 0 {
		goto bp
	}
bq:
	kb = m.G1
	if kb == 0 {
		bz = bN
		a4 = ai
		a5 = g
		a6 = i
		a7 = o
		aN = cO
		a8 = p
		a9 = V
		ba = O
		goto d
	}
	cP = cO
br:
	kc = m.G1
	if kc == 0 {
		goto bs
	}
	cQ = bN
bt:
	ke = m.G1
	if ke == 0 {
		goto bu
	}
	cS = cQ
	cT = cP
bv:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(l == 13) != 0 {
		goto bw
	}
bx:
	km = m.G1
	if km == 0 {
		bz = cS
		a4 = ai
		a5 = g
		a6 = i
		a7 = o
		aN = cT
		a8 = p
		a9 = V
		ba = O
		goto d
	}
	cU = cS
	cV = cT
p:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(l == 14) != 0 {
		goto by
	}
	r = cV
bz:
	k0 = m.G1
	if k0 == 0 {
		goto bA
	}
	c1 = cU
	bQ = ai
	bR = V
bB:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(l == 15) != 0 {
		goto bC
	}
	c2 = c1
bD:
	k8 = m.G1
	if k8 == 0 {
		goto bE
	}
	c3 = c2
	ad = bQ
bF:
	k9 = m.G1
	if k9 == 0 {
		goto bG
	}
	ei = c3
	aZ = bR
bH:
	lj = m.G1
	if lj == 0 {
		goto bI
	}
	bS = ei
bJ:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(l == 16) != 0 {
		goto bK
	}
bL:
	lm = m.G1
	if lm == 0 {
		aO = bS
		ag = ad
		ae = g
		W = i
		X = o
		L = r
		Y = p
		Z = aZ
		aa = O
		goto c
	}
	gk = bS
bM:
	ln = m.G1
	if ln == 0 {
		goto bN
	}
	c5 = gk
bO:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(l == 17) != 0 {
		goto bP
	}
bQ:
	lq = m.G1
	if lq == 0 {
		aO = c5
		ag = ad
		ae = g
		W = i
		X = o
		L = r
		Y = p
		Z = aZ
		aa = O
		goto c
	}
	ej = c5
	aF = aZ
q:
	lr = m.G1
	if lr == 0 {
		goto bR
	}
	bT = ej
	S = O
bS:
	lw = m.G1
	if bT != 0 {
		goto bT
	}
	gt = 1
bU:
	if gt != 0 {
		goto bV
	}
bW:
	lA = m.G1
	if lA == 0 {
		goto bX
	}
	bp = bT
	c8 = o
bY:
	lC = m.G1
	if lC == 0 {
		goto bZ
	}
	c9 = bp
	da = c8
b0:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(l == 19) != 0 {
		goto b1
	}
b2:
	lF = m.G1
	if lF == 0 {
		bz = c9
		a4 = ad
		a5 = g
		a6 = i
		a7 = da
		aN = r
		a8 = p
		a9 = aF
		ba = S
		goto d
	}
	bq = c9
	eo = da
r:
	lG = m.G1
	if lG != 0 {
		goto b3
	}
	br = base.B2i32(g != 66)
b4:
	lH = m.G1
	if lH == 0 {
		goto b5
	}
	bU = bq
b6:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(l == 20) != 0 {
		goto b7
	}
b8:
	lL = m.G1
	if lL == 0 {
		bz = bU
		a4 = ad
		a5 = g
		a6 = i
		a7 = br
		aN = r
		a8 = p
		a9 = aF
		ba = S
		goto d
	}
	ep = bU
s:
	lM = m.G1
	if lM != 0 {
		goto b9
	}
	db = base.B2i32(1 < uint32(ad))
ca:
	lN = m.G1
	if lN == 0 {
		goto cb
	}
	a0 = db
	de = ad
	bW = i
	aL = br
	aR = p
	aS = aF
cc:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(l == 21) != 0 {
		goto cd
	}
	df = de
ce:
	lV = m.G1
	if lV == 0 {
		goto cf
	}
	dg = a0
	dh = df
	di = bW
cg:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(l == 22) != 0 {
		goto ch
	}
	dj = dg
ci:
	lZ = m.G1
	if dj != 0 {
		goto cj
	}
	gD = 1
ck:
	if gD == 0 {
		aO = dj
		ag = dh
		ae = g
		W = di
		X = aL
		L = r
		Y = aR
		Z = aS
		aa = S
		goto c
	}
	a1 = dj
	a2 = dh
	aT = di
	ak = aL
	al = aR
	aM = aS
e:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(l == 23) != 0 {
		goto cl
	}
	P = a1
cm:
	md = m.G1
	if md == 0 {
		goto cn
	}
	aU = a2
	dk = aT
co:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(l == 24) != 0 {
		goto cp
	}
	bv = aM
cq:
	mU = m.G1
	if mU == 0 {
		goto cr
	}
	do = g
	gU = dk
cs:
	mZ = m.G1
	if mZ == 0 {
		goto ct
	}
	eC = do
	eD = gU
cu:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(l == 25) != 0 {
		goto cv
	}
	gZ = eD
cw:
	m4 = m.G1
	if m4 != 0 {
		goto cx
	}
	g0 = h
cy:
	bw = g0
	bx = eC
	a3 = gZ
	by = r
h:
	m5 = m.G1
	if m5 == 0 {
		goto cz
	}
	dr = P
	ds = bw
	dt = bx
	du = a3
	dv = ak
	dw = by
	dx = al
	dy = bv
	dz = S
cA:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(l == 26) != 0 {
		goto cB
	}
cC:
	nA = m.G1
	if nA == 0 {
		aO = dr
		ag = ds
		ae = dt
		W = du
		X = dv
		L = dw
		Y = dx
		Z = dy
		aa = dz
		goto c
	}
	bz = dr
	a4 = ds
	a5 = dt
	a6 = du
	a7 = dv
	aN = dw
	a8 = dx
	a9 = dy
	ba = dz
d:
	nB = m.G1
	if nB == 0 {
		goto cD
	}
	g8 = bz
cE:
	aO = g8
	ag = a4
	ae = a5
	W = a6
	X = a7
	L = aN
	Y = a8
	Z = a9
	aa = ba
c:
	nF = m.G1
	if nF == 0 {
		goto cF
	}
	dC = aO
cG:
	nM = m.G1
	if dC != 0 {
		goto cH
	}
	g9 = 1
cI:
	if g9 != 0 {
		goto cJ
	}
cK:
	nQ = m.G1
	if nQ == 0 {
		goto cL
	}
	b1 = dC
	dD = ag
cM:
	nS = m.G1
	if nS == 0 {
		goto cN
	}
	dE = dD
cO:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(l == 28) != 0 {
		goto cP
	}
	eF = dE
cQ:
	nX = m.G1
	if nX == 0 {
		goto cR
	}
	hd = eF
	he = ae
cS:
	hf = hd
	dF = he
cT:
	n1 = m.G1
	if n1 == 0 {
		goto cU
	}
	b2 = hf
cV:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(l == 29) != 0 {
		goto cW
	}
cX:
	n5 = m.G1
	if n5 == 0 {
		am = d
		an = b1
		ao = b2
		ap = dF
		aq = j
		ar = k
		as = f
		aj = h
		at = W
		au = X
		av = L
		aw = q
		ax = c
		ay = l
		az = e
		aA = Y
		aB = Z
		aC = n
		aD = aa
		goto b
	}
	b3 = b1
	b4 = b2
	b5 = dF
	b6 = W
	b7 = X
	b8 = L
	b9 = q
	ca = Y
	cb = Z
	cc = n
	cd = aa
i:
	n6 = m.G1
	if n6 != 0 {
		goto cY
	}
	hg = 0
cZ:
	am = d
	an = hg
	ao = b4
	ap = b5
	aq = j
	ar = k
	as = f
	aj = h
	at = b6
	au = b7
	av = b8
	aw = b9
	ax = c
	ay = l
	az = e
	aA = ca
	aB = cb
	aC = cc
	aD = cd
b:
	n7 = m.G1
	if n7 != 0 {
		goto c0
	}
	hh = aj
c1:
	bb = am
	bA = an
	bc = hh
	bB = ap
	ce = aq
	bC = ar
	bD = as
	cf = aj
	cg = at
	ch = au
	ci = av
	cj = aw
	aP = ax
	ck = ay
	bE = az
	cl = aA
	cm = aB
	cn = aC
	co = aD
c2:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(ck == 30) != 0 {
		goto c3
	}
c4:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(ck == 31) != 0 {
		goto c5
	}
c6:
	oc = m.G1
	od = m.G1
	if od != 0 {
		goto c7
	}
	hi = base.B2i32(bc == 0)
c8:
	if hi != 0 {
		goto c9
	}
	hj = 1
da:
	if hj != 0 {
		goto db
	}
dc:
	og = m.G1
	oh = m.G1
	if oh != 0 {
		goto dd
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bb)+276))
	hk = oi
de:
	if hk != 0 {
		goto df
	}
	hl = 1
dg:
	if hl != 0 {
		goto dh
	}
di:
	ol = m.G1
	if ol == 0 {
		goto dj
	}
dk:
	m.StepsLeft = b
	return
C:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 72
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
	hE = *(*int32)(unsafe.Add(a, uint32(R)+48))
	hF = *(*int32)(unsafe.Add(a, uint32(R)+52))
	hG = *(*int32)(unsafe.Add(a, uint32(R)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(R)+60))
	hI = *(*int32)(unsafe.Add(a, uint32(R)+64))
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+68))
	hK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = ht
	cp = hK
	N = hu
	g = hv
	j = hw
	k = hx
	f = hy
	h = hz
	i = hA
	o = hB
	eH = hC
	af = hE
	eI = hD
	eJ = hF
	eK = hG
	Q = hH
	aQ = hI
	U = hJ
	goto D
a:
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(on))) = K
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 4
	or = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(T)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = J
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 72
	m.StepsLeft = b
	return
E:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	l = hR
	goto F
G:
	hT = m.G0
	eL = hT - 176
	m.G0 = eL
	hU = *(*int32)(unsafe.Add(a, uint32(d)))
	hV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ah = hV
	c = hU
	e = eL
	cq = base.B2i32(i == 0)
	goto H
I:
	if cq != 0 {
		cs = cp
		eP = cq
		goto Q
	}
	bF = base.B2i32(ah == 0)
	goto J
K:
	if bF != 0 {
		bd = cp
		goto O
	}
	cr = 0
	goto L
M:
	eN = 0
	m.StepsLeft = b - 1
	Fn2311(m, d, 25268572, eN)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		s = d
		t = cr
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = ah
		D = af
		E = c
		F = e
		G = bF
		H = Q
		I = aQ
		J = U
		K = eN
		goto a
	}
	goto N
P:
	eO = 1
	if f != 0 {
		e0 = bd
		dM = ah
		p = bd
		ab = eO
		goto ap
	}
	b3 = bd
	b4 = N
	b5 = g
	b6 = i
	b7 = o
	b8 = ah
	b9 = af
	ca = bd
	cb = Q
	cc = eO
	cd = U
	goto i
R:
	ct = eP
	goto S
T:
	if ct != 0 {
		dI = cs
		eS = ah
		eT = ct
		eU = aQ
		goto aj
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	bG = base.B2i32(h4 == 0)
	goto U
V:
	if bG != 0 {
		be = cs
		goto Z
	}
	cu = 0
	goto W
X:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25263318, 0)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	h7 = m.G1
	if h7 == eQ {
		s = d
		t = cu
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = ah
		D = af
		E = c
		F = e
		G = bG
		H = Q
		I = aQ
		J = U
		K = eQ
		goto a
	}
	goto Y
aa:
	bf = bG
	goto ab
ac:
	m.StepsLeft = b - 1
	ib = Fn3049(m, c, be)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		s = d
		t = be
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = ah
		D = af
		E = c
		F = e
		G = bf
		H = Q
		I = aQ
		J = U
		K = 2
		goto a
	}
	aV = ib
	goto ad
ae:
	eR = base.B2i32(0 <= aV)
	if 0 <= aV {
		eX = be
		dJ = eR
		dK = bf
		dL = aV
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = be
	cv = e + 48
	cw = eR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25307744, cv)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		s = d
		t = cv
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = cw
		D = af
		E = c
		F = e
		G = bf
		H = Q
		I = aV
		J = U
		K = 3
		goto a
	}
	goto ah
ai:
	am = d
	an = 0
	ao = N
	ap = g
	aq = j
	ar = k
	as = f
	aj = h
	at = i
	au = o
	av = cw
	aw = af
	ax = c
	ay = l
	az = e
	aA = bf
	aB = Q
	aC = aV
	aD = U
	goto b
ak:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	eV = dI
	eW = ij
	goto al
an:
	eY = base.B2i32(f == 0)
	if f == 0 {
		b3 = eY
		b4 = N
		b5 = g
		b6 = i
		b7 = o
		b8 = dJ
		b9 = af
		ca = dK
		cb = Q
		cc = dL
		cd = U
		goto i
	}
	eZ = eY
	goto ao
aq:
	e1 = 0
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if im != 0 {
		am = d
		an = e1
		ao = N
		ap = g
		aq = j
		ar = k
		as = f
		aj = h
		at = i
		au = o
		av = dM
		aw = af
		ax = c
		ay = l
		az = e
		aA = p
		aB = Q
		aC = ab
		aD = U
		goto b
	}
	aH = e1
	cx = base.B2i32(ab == 1)
	goto ar
as:
	if cx != 0 {
		dP = cx
		cC = af
		cD = Q
		goto m
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	io = base.B2i32(e2 == 0)
	if e2 == 0 {
		dP = io
		cC = af
		cD = Q
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ac = e3
	cy = base.B2i32(e3 == 0)
	goto at
au:
	if cy != 0 {
		bI = cy
		bJ = Q
		goto f
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(iq) <= uint32(ac) {
		goto dl
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ir) <= uint32(ac) {
		goto dm
	}
	is = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(ac) < uint32(is)) {
		e5 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(ac))) = e5
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = ac
		bI = e5
		bJ = Q
		goto f
	}
dl:
	it = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bH = base.B2i32(it == 0)
	goto av
dm:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(ac))) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = ac
	bI = e4
	bJ = Q
	goto f
aw:
	e6 = iu
	goto ax
ay:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(l == 4) != 0 {
		goto dn
	}
do:
	ix = m.G1
	if ix == 0 {
		bI = bH
		bJ = Q
		goto f
	}
	goto az
dn:
	m.StepsLeft = b - 1
	Fn2242(m, c, ac)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		s = d
		t = aH
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = ac
		D = bH
		E = c
		F = e
		G = p
		H = Q
		I = ab
		J = U
		K = 4
		goto a
	}
	goto do
aA:
	iz = *(*int32)(unsafe.Add(a, _consts[20]))
	cz = base.B2i32(iz == 0)
	goto aB
aC:
	if cz != 0 {
		fb = cz
		dO = Q
		goto aI
	}
	iB = *(*int32)(unsafe.Add(a, _consts[21]))
	cA = iB
	goto aD
aE:
	m.StepsLeft = b - 1
	iD = m.T0[cA].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		s = d
		t = aH
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = ac
		D = cA
		E = c
		F = e
		G = p
		H = Q
		I = ab
		J = U
		K = 5
		goto a
	}
	dN = iD
	goto aF
aG:
	iG = 28480488
	e7 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = e7 - dN
	iH = 28480524
	iI = *(*int32)(unsafe.Add(a, _consts[23]))
	e8 = iI - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = e8
	e9 = e8
	fa = e7
	goto aH
aJ:
	iK = *(*int32)(unsafe.Add(a, _consts[24]))
	cB = iK
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[cB].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		s = d
		t = aH
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = ac
		D = cB
		E = c
		F = e
		G = p
		H = dO
		I = ab
		J = U
		K = 6
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	goto aO
aP:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	cE = base.B2i32(1 < uint32(iP))
	goto aQ
aR:
	if cE != 0 {
		bM = N
		bk = cE
		aJ = cC
		V = cD
		n = ab
		O = U
		goto g
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if iR&1 != 0 {
		goto dp
	}
	fg = U
	fh = f + 52
dq:
	iU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(fh)))
	cF = iV
	bK = 0
	cG = iU
	dS = fg
	goto aS
dp:
	iS = *(*int32)(unsafe.Add(a, uint32(d)))
	fc = *(*int32)(unsafe.Add(a, uint32(iS)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if dQ == 0 {
		goto dr
	}
	dR = fc + 12
	fd = -1
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = fd + 1
	iT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iT != dQ {
		dR = dR + 16
		fd = fe
		goto ds
	}
	ff = fe
dt:
	fg = dQ
	fh = fc + ff<<4
	goto dq
dr:
	ff = -32768
	goto dt
aT:
	m.StepsLeft = b - 1
	iX = Fn2462(m, d, 0, cG, cF)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		s = d
		t = aH
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = cF
		D = bK
		E = c
		F = e
		G = p
		H = cG
		I = ab
		J = dS
		K = 7
		goto a
	}
	aE = iX
	goto aU
aV:
	fi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = fi
	cH = base.B2i32(fi == 0)
	goto aW
aX:
	if cH != 0 {
		aW = cH
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	i1 = *(*int32)(unsafe.Add(a, uint32(dT)+552))
	if i1 == 0 {
		goto du
	}
dv:
	cI = dT
	goto aY
du:
	i2 = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	fj = i2 - 1
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = fj
	if fj != 0 {
		aW = dT
		goto n
	}
	goto dv
aZ:
	m.StepsLeft = b - 1
	Fn2239(m, cI, bg)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		s = d
		t = aH
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = aE
		D = bK
		E = c
		F = e
		G = p
		H = bg
		I = ab
		J = cI
		K = 8
		goto a
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aE
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+21)))
	i7 = i6 | 1024
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(i7)
	aX = base.B2i32(aE == 0)
	goto a2
a3:
	if aX != 0 {
		aI = bK
		goto o
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = i9 + 1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if ja&2 != 0 {
		bh = f + 8
		goto a4
	}
	aI = aE
	goto o
a5:
	bi = 0
	jc = m.G1
	if jc == 2 {
		goto dw
	}
	bL = d
	fk = bi
	dV = bi
dx:
	jk = m.G1
	if jk == 2 {
		goto dy
	}
	fl = bi
dz:
	jr = m.G1
	if jr == 0 {
		goto dA
	}
	bj = fk
	fo = bi
	fp = bi
	dW = bi
dB:
	jv = m.G1
	if jv == 0 {
		goto dC
	}
	dZ = dV
dD:
	jz = m.G1
	fu = 0
	if base.B2i32(jz == fu)|base.B2i32(fl == fu) != 0 {
		goto dE
	}
dF:
	jB = m.G1
	if jB != 0 {
		goto dG
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+27)))
	jD = jC | 256
	*(*uint16)(unsafe.Add(a, uint32(bL)+27)) = uint16(jD)
	fv = 1
dH:
	fw = fv
dI:
	jE = m.G1
	if jE == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jO = m.G1
	if jO == 1 {
		s = d
		t = aH
		u = N
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = aE
		D = bh
		E = c
		F = e
		G = p
		H = aX
		I = ab
		J = aW
		K = 9
		goto a
	}
	d1 = fx
	goto a6
dw:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 12
	jg = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = *(*int32)(unsafe.Add(a, uint32(dU)))
	ji = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	bL = jh
	fk = jj
	dV = ji
	goto dx
dK:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bL
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = bj
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 12
	fx = 0
	goto t
dy:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	fl = jq
	goto dz
dA:
	js = m.G0
	fm = js - 16
	m.G0 = fm
	jt = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	ju = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	bj = fm
	fo = base.B2i32(fn == 0)
	fp = fn
	dW = jt
	goto dB
dC:
	if fo == 0 {
		goto dL
	}
	ft = dV
dM:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = dW
	dZ = ft
	goto dD
dL:
	cJ = fp
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = jw
	dX = dW
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if dY == fq {
		goto dP
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[25]))))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[25]))))
	if jx != jy {
		goto dQ
	}
dR:
	fr = 1
	cK = cK + fr
	dX = dX + fr
	goto dO
dS:
	ft = cK
	goto dM
dQ:
	fs = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if fs != 0 {
		cJ = fs
		goto dN
	}
	goto dS
dP:
	if dY != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+36)) = cJ
	fw = 0
	goto dI
dE:
	m.StepsLeft = b - 1
	Fn2311(m, bL, 25204102, bj)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto dK
	}
	goto dF
dG:
	fv = dZ
	goto dH
dJ:
	m.G0 = bj + 16
	fx = fw
	goto t
a7:
	fy = 0
	goto a8
a9:
	fz = d1
	goto ba
bb:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if cL != 0 {
		bM = N
		bk = cL
		aJ = aI
		V = aX
		n = ab
		O = aW
		goto g
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if fA != 0 {
		bM = fA
		bk = cL
		aJ = aI
		V = aX
		n = ab
		O = aW
		goto g
	}
	jR = base.B2i32(aI == 0)
	if aI == 0 {
		bM = jR
		bk = cL
		aJ = aI
		V = aX
		n = ab
		O = aW
		goto g
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(jS)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(aI)+60))
	jT = base.B2i32(d2 == fB)
	if d2 == fB {
		goto dT
	}
	fC = ab
dU:
	fD = jT
	fE = d2
	fF = fC
	goto bc
dT:
	fC = 1
	goto dU
bd:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if fG != 0 {
		am = d
		an = aH
		ao = fG
		ap = g
		aq = j
		ar = k
		as = f
		aj = h
		at = i
		au = o
		av = bk
		aw = aJ
		ax = c
		ay = l
		az = e
		aA = p
		aB = V
		aC = n
		aD = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 25218014
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+80)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cM
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 1455
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1461
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 1462
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = d
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(base.B2i32(n == 1))
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+16))
	fH = jW + n<<4
	jX = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = jY
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = e + 56
	fI = e + 108
	base.MemoryFill(m, fI, cM, int32(68))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = f
	bl = cM
	cN = e + 60
	aY = fI
	goto be
bf:
	m.StepsLeft = b - 1
	j0 = Fn2877(m, cN, aY)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		s = d
		t = bl
		u = cN
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = aY
		D = aJ
		E = c
		F = e
		G = p
		H = V
		I = n
		J = O
		K = 10
		goto a
	}
	ai = j0
	goto bg
bh:
	fJ = j2
	goto bi
bj:
	m.StepsLeft = b - 1
	j4 = Fn3074(m, d, f)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		s = d
		t = bl
		u = ai
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = aY
		D = aJ
		E = c
		F = e
		G = p
		H = V
		I = n
		J = O
		K = 11
		goto a
	}
	q = j4
	goto bk
bl:
	if q != 0 {
		j7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+43)))
		bN = base.B2i32(j7 != 1)
		goto bm
	}
	bz = bl
	a4 = ai
	a5 = g
	a6 = i
	a7 = o
	aN = 0
	a8 = p
	a9 = V
	ba = O
	goto d
bn:
	if bN != 0 {
		cP = aY
		goto br
	}
	cO = 0
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25198239, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		s = d
		t = bN
		u = ai
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = cO
		D = q
		E = c
		F = e
		G = p
		H = V
		I = n
		J = O
		K = 12
		goto a
	}
	goto bq
bs:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+29)))
	cQ = base.B2i32(kd&16 == 0)
	goto bt
bu:
	if cQ != 0 {
		cU = cQ
		cV = cP
		goto p
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	if kf&16 == 0 {
		goto k
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if kg != 0 {
		goto k
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if kh != 0 {
		goto k
	}
	fK = 1
	ki = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if ki <= 0 {
		cR = fK
		goto u
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if kj != 0 {
		cR = fK
		goto u
	}
k:
	cR = 0
u:
	fL = base.B2i32(cR == 0)
	if cR == 0 {
		cU = fL
		cV = cP
		goto p
	}
	cS = fL
	cT = 0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25198199, 0)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		s = d
		t = cS
		u = ai
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = cT
		D = q
		E = c
		F = e
		G = p
		H = V
		I = n
		J = O
		K = 13
		goto a
	}
	goto bx
by:
	cW = 0
	ko = m.G1
	if ko == 2 {
		goto dV
	}
	d3 = c
	bO = p
	fM = cW
	fN = cW
	fO = cW
	hm = 0
dW:
	ky = m.G1
	if ky == 2 {
		goto dX
	}
	fP = cW
dY:
	kF = m.G1
	if kF == 0 {
		goto dZ
	}
	d4 = fM
	bn = fN
d0:
	kG = m.G1
	if kG == 0 {
		goto d1
	}
	bP = bO
	d6 = d4
	d7 = fO
	eG = hm
d2:
	kI = m.G1
	fS = 0
	if base.B2i32(kI == fS)|base.B2i32(fP == fS) != 0 {
		goto d3
	}
	aK = d6
d4:
	kL = m.G1
	if kL == 0 {
		goto d5
	}
	fZ = bn
d6:
	c0 = fZ
l:
	kP = m.G1
	if kP == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kZ = m.G1
	if kZ == 1 {
		s = d
		t = cU
		u = ai
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = cV
		D = q
		E = c
		F = e
		G = p
		H = V
		I = n
		J = O
		K = 14
		goto a
	}
	r = f0
	goto bz
dV:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 28
	ks = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(bm)))
	ku = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	ov = *(*int64)(unsafe.Add(a, uint32(bm)+20))
	kx = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	d3 = kt
	bO = kx
	fM = ku
	fN = kv
	fO = kw
	hm = ov
	goto dW
d8:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d3
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = d7
	*(*int64)(unsafe.Add(a, uint32(bo)+20)) = eG
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 28
	f0 = 0
	goto v
dX:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	fP = kE
	goto dY
dZ:
	fQ = 0
	d4 = base.B2i32(bO == fQ)
	bn = fQ
	goto d0
d1:
	if d4 != 0 {
		c0 = bn
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	kH = base.B2i32(d5 == 0)
	if d5 == 0 {
		c0 = bn
		goto l
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = fR
	d6 = kH
	d7 = d5
	eG = base.I64_extend_i32_u(fR) + 1
	goto d2
d3:
	m.StepsLeft = b - 1
	kJ = Fn2267(m, d3, eG)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto d8
	}
	aK = kJ
	goto d4
d5:
	if aK == 0 {
		c0 = bn
		goto l
	}
	if bP != 0 {
		goto d9
	}
ea:
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(bP+aK))) = uint8(fT)
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	kM = int32(*(*int8)(unsafe.Add(a, uint32(d8)+uint32(_consts[26]))))
	if kM < fT {
		goto eb
	}
ec:
	fZ = aK
	goto d6
d9:
	base.MemoryCopy(m, aK, d7, bP)
	goto ea
eb:
	if d8 == 91 {
		goto ed
	}
	cX = d8
ee:
	cY = 1
	cZ = aK
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cY+aK))))
	if fU == cX {
		goto eg
	}
	fW = fU
	fX = cY
eh:
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(fW)
	fY = 1
	cY = fX + fY
	cZ = cZ + fY
	goto ef
ed:
	cX = 93
	goto ee
ei:
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(kO)
	goto ec
eg:
	fV = cY + 1
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(aK+fV))))
	if cX != kN {
		goto ei
	}
	fW = cX
	fX = fV
	goto eh
d7:
	f0 = c0
	goto v
bA:
	k1 = base.B2i32(r == 0)
	if r == 0 {
		b3 = k1
		b4 = ai
		b5 = g
		b6 = i
		b7 = o
		b8 = r
		b9 = q
		ca = p
		cb = V
		cc = n
		cd = O
		goto i
	}
	f1 = n << 4
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k3 = *(*int32)(unsafe.Add(a, uint32(f1+k2)))
	k4 = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = k4
	bQ = k3
	bR = f1
	goto bB
bC:
	m.StepsLeft = b - 1
	k6 = Fn3050(m, d, r, 25218014, c1, bQ)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		s = d
		t = c1
		u = bQ
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = r
		D = q
		E = c
		F = e
		G = p
		H = bR
		I = n
		J = O
		K = 15
		goto a
	}
	c2 = k6
	goto bD
bE:
	if c2 != 0 {
		aO = c2
		ag = bQ
		ae = g
		W = i
		X = o
		L = r
		Y = p
		Z = bR
		aa = O
		goto c
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	c3 = base.B2i32(1 < uint32(f2))
	ad = f2
	goto bF
bG:
	if c3 != 0 {
		ej = c3
		aF = bR
		goto q
	}
	d9 = n << 4
	la = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+la)+12))
	f3 = ea + 40
	eb = 0
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if f4 == eb {
		goto ej
	}
	f5 = f4
	ec = r + 1
	f6 = eb
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = (f6 + f5&223) * -1640531535
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if f8 != 0 {
		f5 = f8
		ec = ec + 1
		f6 = f7
		goto ek
	}
	ed = f7
el:
	f9 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if f9 != 0 {
		goto em
	}
	gb = ea + 44
	gc = ea + 48
en:
	gd = *(*int32)(unsafe.Add(a, uint32(gb)))
	if gd != 0 {
		goto eo
	}
ep:
	li = *(*int32)(unsafe.Add(a, _consts[27]))
	eh = li
eq:
	gj = base.B2i32(eh == 0)
	if eh == 0 {
		ej = gj
		aF = d9
		goto q
	}
	ei = gj
	aZ = d9
	goto bH
ej:
	ed = eb
	goto el
em:
	lb = *(*int32)(unsafe.Add(a, uint32(f3)))
	lc = base.I32_rem_u_s(ed, lb)
	ga = f9 + lc<<3
	gb = ga
	gc = ga + 4
	goto en
eo:
	ge = gc
	gf = gd
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ge)))
	ld = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	if ed != ld {
		goto w
	}
	le = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	ee = le
	ef = r
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if eg == gg {
		goto et
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[25]))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+uint32(_consts[25]))))
	if lg != lh {
		goto w
	}
eu:
	gh = 1
	ee = ee + gh
	ef = ef + gh
	goto es
w:
	gi = gf - 1
	if gi != 0 {
		ge = c4
		gf = gi
		goto er
	}
	goto ep
et:
	if eg != 0 {
		goto eu
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	eh = lf
	goto eq
bI:
	if o != 0 {
		gk = ei
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	bS = e + 32
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25189039, bS)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		s = d
		t = bS
		u = ad
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = r
		D = q
		E = c
		F = e
		G = p
		H = aZ
		I = n
		J = O
		K = 16
		goto a
	}
	goto bL
bN:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	gm = base.B2i32(gl == 0)
	if gl == 0 {
		dr = gm
		ds = ad
		dt = g
		du = i
		dv = o
		dw = r
		dx = p
		dy = aZ
		dz = O
		goto cA
	}
	c5 = gm
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25404065, 0)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		s = d
		t = c5
		u = ad
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = r
		D = q
		E = c
		F = e
		G = p
		H = aZ
		I = n
		J = O
		K = 17
		goto a
	}
	goto bQ
bR:
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if ek == 0 {
		goto ev
	}
	el = ek
	c6 = 25302337
	gn = 8
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if gp == 0 {
		goto ex
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[25]))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+uint32(_consts[25]))))
	if gq != lt {
		gs = gq
		goto x
	}
	c7 = 1
	gr = gn - c7
	if uint32(c7) < uint32(gr) {
		el = el + c7
		c6 = c6 + c7
		gn = gr
		goto ew
	}
	em = 0
y:
	bT = em
	S = ek
	goto bS
ev:
	em = -1
	goto y
x:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu)+uint32(_consts[25]))))
	em = gs - lv
	goto y
ex:
	gs = 0
	goto x
bT:
	gt = lw
	goto bU
bV:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(l == 18) != 0 {
		goto ey
	}
ez:
	lz = m.G1
	if lz == 0 {
		aO = bT
		ag = ad
		ae = g
		W = i
		X = o
		L = r
		Y = p
		Z = aF
		aa = S
		goto c
	}
	goto bW
ey:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25270547, 0)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		s = d
		t = bT
		u = ad
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = o
		C = r
		D = q
		E = c
		F = e
		G = p
		H = aF
		I = n
		J = S
		K = 18
		goto a
	}
	goto ez
bX:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+43)))
	bp = lB
	c8 = base.B2i32(g == 66)
	goto bY
bZ:
	if c8 != 0 {
		bq = bp
		eo = c8
		goto r
	}
	gu = base.B2i32(bp&255 != 2)
	if bp&255 != 2 {
		bq = bp
		eo = gu
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f + 8
	if g == 33 {
		goto eA
	}
	en = 25311216
eB:
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	c9 = en
	da = gu
	goto b0
eA:
	en = 25319932
	goto eB
b1:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25310261, e)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		s = d
		t = c9
		u = ad
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = da
		C = r
		D = q
		E = c
		F = e
		G = p
		H = aF
		I = n
		J = S
		K = 19
		goto a
	}
	goto b2
b3:
	br = eo
	goto b4
b5:
	if br != 0 {
		ep = bq
		goto s
	}
	lI = base.B2i32(bq&255 == 2)
	if bq&255 == 2 {
		ep = lI
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f + 8
	bU = e + 16
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25310318, bU)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		s = d
		t = bU
		u = ad
		v = g
		w = j
		x = k
		y = f
		z = h
		A = i
		B = br
		C = r
		D = q
		E = c
		F = e
		G = p
		H = aF
		I = n
		J = S
		K = 20
		goto a
	}
	goto b8
b9:
	db = ep
	goto ca
cb:
	if db != 0 {
		a1 = db
		a2 = ad
		aT = i
		ak = br
		al = p
		aM = aF
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if gv == 0 {
		goto eC
	}
	gw = -1
	eq = bs + 12
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = gw + 1
	lO = *(*int32)(unsafe.Add(a, uint32(eq)))
	if gv != lO {
		gw = gx
		eq = eq + 16
		goto eD
	}
	bt = gx
eE:
	dc = *(*int32)(unsafe.Add(a, uint32(bs+bt<<4)))
	if i != 0 {
		goto eF
	}
	dd = dc
eG:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	lQ = *(*int32)(unsafe.Add(a, uint32(bV)+388))
	if lQ == 0 {
		a1 = bt
		a2 = dd
		aT = i
		ak = dc
		al = bs
		aM = bV
		goto e
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+201)))
	if lR != 0 {
		a1 = bt
		a2 = dd
		aT = i
		ak = dc
		al = bs
		aM = bV
		goto e
	}
	gy = 5
	if bt == 1 {
		goto eH
	}
	gz = 7
eI:
	if i != 0 {
		goto eJ
	}
	gA = gz
eK:
	a0 = bt
	de = dd
	bW = gA
	aL = dc
	aR = bs
	aS = bV
	goto cc
eC:
	bt = -32768
	goto eE
eF:
	lP = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	dd = lP
	goto eG
eH:
	gz = gy
	goto eI
eJ:
	gA = gy
	goto eK
cd:
	m.StepsLeft = b - 1
	lT = Fn3048(m, d, bW, r, S, de)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		s = d
		t = a0
		u = de
		v = g
		w = j
		x = k
		y = f
		z = h
		A = bW
		B = aL
		C = r
		D = q
		E = c
		F = e
		G = aR
		H = aS
		I = n
		J = S
		K = 21
		goto a
	}
	df = lT
	goto ce
cf:
	if df != 0 {
		aO = a0
		ag = df
		ae = g
		W = bW
		X = aL
		L = r
		Y = aR
		Z = aS
		aa = S
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	gB = *(*int32)(unsafe.Add(a, uint32(er)+388))
	es = base.B2i32(gB == 0)
	if gB == 0 {
		a1 = a0
		a2 = er
		aT = es
		ak = aL
		al = aR
		aM = aS
		goto e
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er)+201)))
	if et != 0 {
		a1 = a0
		a2 = et
		aT = es
		ak = aL
		al = aR
		aM = aS
		goto e
	}
	if a0 == 1 {
		goto eL
	}
	gC = 25215110
eM:
	dg = gC
	dh = et
	di = es
	goto cg
eL:
	gC = 25215091
	goto eM
ch:
	m.StepsLeft = b - 1
	lX = Fn3048(m, d, 18, dg, 0, aL)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		s = d
		t = dg
		u = dh
		v = g
		w = j
		x = k
		y = f
		z = h
		A = di
		B = aL
		C = r
		D = q
		E = c
		F = e
		G = aR
		H = aS
		I = n
		J = S
		K = 22
		goto a
	}
	dj = lX
	goto ci
cj:
	gD = lZ
	goto ck
cl:
	m.StepsLeft = b - 1
	mb = Fn2267(m, c, 40)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		s = d
		t = a1
		u = a2
		v = g
		w = j
		x = k
		y = f
		z = h
		A = aT
		B = ak
		C = r
		D = q
		E = c
		F = e
		G = al
		H = aM
		I = n
		J = S
		K = 23
		goto a
	}
	P = mb
	goto cm
cn:
	me = base.B2i32(P == 0)
	if P == 0 {
		aO = P
		ag = me
		ae = g
		W = aT
		X = ak
		L = r
		Y = al
		Z = aM
		aa = S
		goto c
	}
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = gE
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(P)+28)) = dG
	*(*int64)(unsafe.Add(a, uint32(P)+20)) = dG
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = dG
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	mf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = gE
	dk = mf
	goto co
cp:
	dl = 0
	mh = m.G1
	if mh == 2 {
		goto eN
	}
	bu = c
	bY = dk
	gF = dl
	gG = dl
	hn = 0
eO:
	mq = m.G1
	if mq == 2 {
		goto eP
	}
	eu = dl
eQ:
	mx = m.G1
	if mx == 0 {
		goto eR
	}
	ev = gF
	bZ = gG
eS:
	my = m.G1
	if my == 0 {
		goto eT
	}
	dm = ev
	dH = hn
	gJ = dl
eU:
	mA = m.G1
	gK = 0
	if gJ&base.B2i32(mA == gK) == gK {
		goto eV
	}
	ex = bu
eW:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(eu == 1) != 0 {
		goto eX
	}
	gN = ex
eY:
	dn = gN
eZ:
	mI = m.G1
	if mI == 0 {
		goto e0
	}
	gO = bZ
e1:
	ey = gO
z:
	mJ = m.G1
	if mJ == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mT = m.G1
	if mT == 1 {
		s = d
		t = P
		u = aU
		v = g
		w = j
		x = k
		y = f
		z = h
		A = dk
		B = ak
		C = r
		D = q
		E = c
		F = e
		G = al
		H = aM
		I = n
		J = S
		K = 24
		goto a
	}
	bv = gR
	goto cq
eN:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 24
	ml = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(bX)))
	mn = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ow = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	mp = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bu = mm
	bY = mp
	gF = mn
	gG = mo
	hn = ow
	goto eO
B:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = gQ
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = gP
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b0)+16)) = dH
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 24
	gR = 0
	goto A
eP:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	eu = mw
	goto eQ
eR:
	gH = 0
	ev = base.B2i32(bY == gH)
	bZ = gH
	goto eS
eT:
	if ev != 0 {
		ey = bZ
		goto z
	}
	m.StepsLeft = b - 1
	mz = Fn12676(m, bY)
	a = m.M
	b = m.StepsLeft
	gI = mz + 1
	dm = gI
	dH = base.I64_extend_i32_u(gI)
	gJ = base.B2i32(bu == 0)
	goto eU
eV:
	mB = m.G1
	gL = 0
	if base.B2i32(mB == gL)|base.B2i32(eu == gL) != 0 {
		goto e3
	}
	ew = bu
e4:
	mE = m.G1
	if mE == 0 {
		dn = ew
		goto eZ
	}
	ex = ew
	goto eW
e3:
	m.StepsLeft = b - 1
	mC = Fn2267(m, bu, dH)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		gP = bu
		gQ = 0
		goto B
	}
	ew = mC
	goto e4
eX:
	m.StepsLeft = b - 1
	mG = Fn2251(m, dH)
	a = m.M
	b = m.StepsLeft
	gM = 1
	mH = m.G1
	if mH == gM {
		gP = ex
		gQ = gM
		goto B
	}
	gN = mG
	goto eY
e0:
	if dn == 0 {
		ey = bZ
		goto z
	}
	if dm != 0 {
		goto e5
	}
e6:
	gO = dn
	goto e1
e5:
	base.MemoryCopy(m, dn, bY, dm)
	goto e6
e2:
	gR = ey
	goto A
cr:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bv
	gS = 1
	if g == 33 {
		goto e7
	}
	ez = 2
e8:
	if g == 66 {
		goto e9
	}
	gT = ez
fa:
	*(*uint8)(unsafe.Add(a, uint32(P)+9)) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(j)
	mV = *(*int32)(unsafe.Add(a, uint32(q)+60))
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(mW+n<<4)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = mX
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	do = base.B2i32(uint32(mY) < 2)
	gU = ez
	goto cs
e7:
	ez = gS
	goto e8
e9:
	gT = gS
	goto fa
ct:
	if do == 0 {
		goto fb
	}
	dq = 0
	gX = base.B2i32(h == dq)
	if h == dq {
		bw = aU
		bx = gX
		a3 = dq
		by = r
		goto h
	}
	eC = gX
	eD = dq
	goto cu
fb:
	gV = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if gV == 0 {
		goto fc
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dp = gV
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	eB = base.B2i32(eA != m0)
	if eB == 0 {
		goto fe
	}
	gW = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if gW != 0 {
		dp = gW
		goto fd
	}
	bw = aU
	bx = eB
	a3 = h
	by = eA
	goto h
fc:
	bw = aU
	bx = do
	a3 = h
	by = r
	goto h
fe:
	*(*int32)(unsafe.Add(a, uint32(dp))) = bv
	bw = aU
	bx = eB
	a3 = h
	by = eA
	goto h
cv:
	gY = 1
	m.StepsLeft = b - 1
	m2 = Fn3070(m, c, h, gY, 0)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == gY {
		s = d
		t = P
		u = aU
		v = eC
		w = j
		x = k
		y = f
		z = h
		A = eD
		B = ak
		C = r
		D = q
		E = c
		F = e
		G = al
		H = bv
		I = n
		J = S
		K = 25
		goto a
	}
	gZ = m2
	goto cw
cx:
	g0 = aU
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = P
	bb = d
	bA = P
	bc = bw
	bB = bx
	ce = j
	bC = 0
	bD = f
	cf = h
	cg = a3
	ch = ak
	ci = by
	cj = q
	aP = c
	ck = l
	bE = e
	cl = al
	cm = bv
	cn = n
	co = S
	goto c2
cB:
	m7 = m.G1
	if m7 == 2 {
		goto ff
	}
	dA = d
fg:
	ne = m.G1
	if ne == 2 {
		goto fh
	}
	g1 = 0
fi:
	nl = m.G1
	if nl == 0 {
		goto fj
	}
	eE = dA
fk:
	nm = m.G1
	g5 = 0
	if base.B2i32(nm == g5)|base.B2i32(g1 == g5) != 0 {
		goto fl
	}
j:
	nz = m.G1
	if nz == 1 {
		s = d
		t = dr
		u = ds
		v = dt
		w = j
		x = k
		y = f
		z = h
		A = du
		B = dv
		C = dw
		D = q
		E = c
		F = e
		G = dx
		H = dy
		I = n
		J = dz
		K = 26
		goto a
	}
	goto cC
ff:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	dA = nd
	goto fg
fm:
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = 0
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	g6 = 4
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + g6
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = eE
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + g6
	goto j
fh:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	g1 = nk
	goto fi
fj:
	g2 = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if g2 != 0 {
		goto fn
	}
	dB = dA
fo:
	g3 = *(*int32)(unsafe.Add(a, uint32(dB)+92))
	g4 = int32(1) << (uint(n) % 32)
	if g3&g4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+92)) = int32(int64(g3) | int64(g4))
	if n != 1 {
		goto j
	}
	eE = dB
	goto fk
fn:
	dB = g2
	goto fo
fl:
	m.StepsLeft = b - 1
	nn = Fn2331(m, eE)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto fm
	}
	goto j
cD:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if nC == 1 {
		goto fp
	}
fq:
	g7 = base.B2i32(aN == 0)
	if aN == 0 {
		b3 = g7
		b4 = a4
		b5 = a5
		b6 = a6
		b7 = a7
		b8 = aN
		b9 = q
		ca = a8
		cb = a9
		cc = n
		cd = ba
		goto i
	}
	g8 = g7
	goto cE
fp:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	nE = nD | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(nE)
	goto fq
cF:
	nG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(nG) <= uint32(L) {
		goto fr
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(nH) <= uint32(L) {
		goto fs
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(L) < uint32(nJ)) {
		nK = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(L))) = nK
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = L
		am = d
		an = 0
		ao = ag
		ap = ae
		aq = j
		ar = k
		as = f
		aj = h
		at = W
		au = X
		av = L
		aw = q
		ax = c
		ay = l
		az = e
		aA = Y
		aB = Z
		aC = n
		aD = aa
		goto b
	}
fr:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+552))
	dC = base.B2i32(nL == 0)
	goto cG
fs:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(L))) = nI
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = L
	am = d
	an = 0
	ao = ag
	ap = ae
	aq = j
	ar = k
	as = f
	aj = h
	at = W
	au = X
	av = L
	aw = q
	ax = c
	ay = l
	az = e
	aA = Y
	aB = Z
	aC = n
	aD = aa
	goto b
cH:
	g9 = nM
	goto cI
cJ:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(l == 27) != 0 {
		goto ft
	}
fu:
	nP = m.G1
	if nP == 0 {
		goto fv
	}
	goto cK
ft:
	m.StepsLeft = b - 1
	Fn2242(m, c, L)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		s = d
		t = dC
		u = ag
		v = ae
		w = j
		x = k
		y = f
		z = h
		A = W
		B = X
		C = L
		D = q
		E = c
		F = e
		G = Y
		H = Z
		I = n
		J = aa
		K = 27
		goto a
	}
	goto fu
fv:
	am = d
	an = 0
	ao = ag
	ap = ae
	aq = j
	ar = k
	as = f
	aj = h
	at = W
	au = X
	av = L
	aw = q
	ax = c
	ay = l
	az = e
	aA = Y
	aB = Z
	aC = n
	aD = aa
	goto b
cL:
	nR = *(*int32)(unsafe.Add(a, _consts[20]))
	ha = 0
	b1 = ha
	dD = base.B2i32(nR == ha)
	goto cM
cN:
	if dD != 0 {
		hf = dD
		dF = ae
		goto cT
	}
	nT = *(*int32)(unsafe.Add(a, _consts[21]))
	dE = nT
	goto cO
cP:
	m.StepsLeft = b - 1
	nV = m.T0[dE].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		s = d
		t = b1
		u = dE
		v = ae
		w = j
		x = k
		y = f
		z = h
		A = W
		B = X
		C = L
		D = q
		E = c
		F = e
		G = Y
		H = Z
		I = n
		J = aa
		K = 28
		goto a
	}
	eF = nV
	goto cQ
cR:
	nY = 28480488
	hb = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = hb - eF
	nZ = 28480524
	n0 = *(*int32)(unsafe.Add(a, _consts[23]))
	hc = n0 - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = hc
	hd = hc
	he = hb
	goto cS
cU:
	n2 = *(*int32)(unsafe.Add(a, _consts[24]))
	b2 = n2
	goto cV
cW:
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		s = d
		t = b1
		u = b2
		v = dF
		w = j
		x = k
		y = f
		z = h
		A = W
		B = X
		C = L
		D = q
		E = c
		F = e
		G = Y
		H = Z
		I = n
		J = aa
		K = 29
		goto a
	}
	goto cX
cY:
	hg = b3
	goto cZ
c0:
	hh = ao
	goto c1
c3:
	m.StepsLeft = b - 1
	Fn2831(m, aP, bD)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		s = bb
		t = bA
		u = bc
		v = bB
		w = ce
		x = bC
		y = bD
		z = cf
		A = cg
		B = ch
		C = ci
		D = cj
		E = aP
		F = bE
		G = cl
		H = cm
		I = cn
		J = co
		K = 30
		goto a
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn2244(m, aP, bC)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		s = bb
		t = bA
		u = bc
		v = bB
		w = ce
		x = bC
		y = bD
		z = cf
		A = cg
		B = ch
		C = ci
		D = cj
		E = aP
		F = bE
		G = cl
		H = cm
		I = cn
		J = co
		K = 31
		goto a
	}
	goto c6
c7:
	hi = bB
	goto c8
c9:
	hj = oc
	goto da
db:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(ck == 32) != 0 {
		goto fw
	}
fx:
	goto dc
fw:
	m.StepsLeft = b - 1
	Fn2243(m, aP, bc)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		s = bb
		t = bA
		u = bc
		v = bB
		w = ce
		x = bC
		y = bD
		z = cf
		A = cg
		B = ch
		C = ci
		D = cj
		E = aP
		F = bE
		G = cl
		H = cm
		I = cn
		J = co
		K = 32
		goto a
	}
	goto fx
dd:
	hk = bb
	goto de
df:
	hl = og
	goto dg
dh:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(ck == 33) != 0 {
		goto fy
	}
fz:
	goto di
fy:
	m.StepsLeft = b - 1
	Fn2238(m, aP, bA)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		s = bb
		t = bA
		u = bc
		v = bB
		w = ce
		x = bC
		y = bD
		z = cf
		A = cg
		B = ch
		C = ci
		D = cj
		E = aP
		F = bE
		G = cl
		H = cm
		I = cn
		J = co
		K = 33
		goto a
	}
	goto fz
dj:
	m.G0 = bE + 176
	goto dk
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, i4, i5, i6, i7, i8, k, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, a2, en, a3 int32
	var eo, ep, eq, er, fT, fU, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, jv, jw, jx, jy, jz, jA, jB, eF, jC, jD, jE, jF, jG int32
	var b5, eG, jH, fV, jI, fW, fX, fY, fZ, b, i, h, q, f0, a4, aJ int32
	var f1, d, aO, e, t, bx, aP, aK, by, f2, eH, az, j, o, aA, aB int32
	var jJ, eI, jK, jL, b6, b7, f, jM, jN, jO, jP, bz, b8, jQ, jR, jS int32
	var f3, jT, jU, f4, f5, f6, jV, a5, bA, a6, jW, f7, jX, f8, f9, jY int32
	var jZ, eJ, j0, ga, j1, gb, gc, a7, gd, ge, gf, gg, a8, a9, bB, ba int32
	var j2, gh, gi, eK, b9, j3, gj, j4, eL, eM, eN, gk, r, al, j5, j6 int32
	var ca, j7, j8, j9, gl, ka, kb, gm, eO, kc, gn, kd, bC, cb, cc, eP int32
	var ke, gp, eQ, kf, cd, gq, gr, eR, ce, cf, cg, ch, bD, ci, eS, Y int32
	var cj, ab, aF, kg, gs, kh, ki, kj, kk, bb, ck, kl, km, gt, kn, bc int32
	var bE, bF, bG, ko, gu, kp, kq, kr, eT, ks, gv, kt, gw, bd, gx, gy int32
	var gz, gA, gB, ku, gC, be, eU, gD, bH, bI, kv, kw, eV, kx, cl, ky int32
	var gE, kz, kA, gF, bJ, aQ, kB, gG, kC, kD, gH, gI, gJ, gK, bK, bL int32
	var bf, gL, gM, gN, gO, kE, gP, kF, cm, aR, aS, bM, kG, gQ, kH, kI int32
	var kJ, eW, kK, cn, kL, gR, bg, gS, gT, gU, gV, co, kM, cp, gW, eX int32
	var eY, kN, eZ, cq, bh, gX, cr, e0, cs, e1, ct, cu, cv, kO, kP, bi int32
	var e2, kQ, gY, e3, kR, e4, gZ, g0, e5, cw, cx, cy, e6, e7, bN, e8 int32
	var e9, kS, g1, kT, kU, g2, cz, cA, aL, g, bj, p, aT, l, am, T int32
	var U, kV, g3, bO, cB, kW, g4, g5, g6, g7, g8, fa, cC, kX, kY, kZ int32
	var fb, k0, cD, fc, Z, k1, k2, cE, k3, g9, k4, ha, ao, ad, bP, bk int32
	var k5, hb, k6, k7, k8, fd, k9, hc, la, hd, bl, he, hf, hg, hh, lb int32
	var lc, hi, ld, bQ, bm, aC, le, hj, lf, fe, lg, lh, li, lj, lk, aU int32
	var ll, lm, ln, lo, lp, lq, lr, aG, cF, cG, cH, cI, ff, hk, ls, lt int32
	var lu, lv, lw, lx, ly, hl, lz, lA, hm, lB, cJ, hn, ho, lC, hp, lD int32
	var lE, fg, lF, cK, lG, lH, aV, fh, fi, lI, lJ, lK, lL, hq, lM, lN int32
	var lO, lP, lQ, lR, lS, aW, lT, lU, lV, hr, lW, fj, lX, hs, lY, ht int32
	var bn, hu, hv, hw, aX, lZ, l4, bo, l5, l6, hx, hy, hz, cL, cM, hA int32
	var cN, cO, l7, fk, l8, hB, l9, hC, hD, hE, hF, bR, bp, aY, hG, cP int32
	var fl, ma, mb, aZ, mc, md, me, a0, mf, hH, hI, hJ, hK, hL, hM, cQ int32
	var cR, cS, mg, cT, cU, hN, hO, cV, hP, cW, cX, cY, hQ, cZ, c0, mh int32
	var hR, c1, mi, mj, fm, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, mk, hS, ml, hT, hU, fn, fo, fp, fq, fr, fs, de, ft, fu, fv int32
	var fw, fx, mm, hV, hW, hX, fy, fz, fA, df, mn, hY, mo, mp, hZ, fB int32
	var fC, fD, V, ap, X, aq, ar, as, at, an, au, av, mq, h0, mr, ms int32
	var mt, bS, bq, bT, mu, h1, mv, mw, mx, fE, my, h2, mz, h3, bU, h4 int32
	var h5, h6, h7, mA, h8, mB, mC, W, u, dg, mD, h9, mE, mF, mG, ia int32
	var mH, ib, mI, bV, mJ, ic, mK, mL, mM, mN, mO, dh, mP, mQ, di, mR int32
	var mS, mT, fF, mU, mV, mW, mX, mY, id, ie, dj, ig, mZ, m0, bW, m1 int32
	var m2, m3, ih, ii, m4, m5, m6, fG, ij, m7, ik, il, aD, br, m8, fH int32
	var im, m9, dk, na, bs, nb, nc, in, io, ip, iq, ir, aw, ax, ay, aE int32
	var ae, af, ag, ac, ah, aa, ai, aj, ak, nd, bX, ne, nf, fI, is, it int32
	var bt, bu, dl, dm, iu, iv, ng, nh, ni, nj, nk, iw, ix, bY, bZ, b0 int32
	var fJ, nl, nm, iy, dn, iz, iA, fK, fL, fM, nn, iB, do, a1, b1, iC int32
	var dp, dq, dr, ds, dt, iD, du, dv, dw, dx, fN, dy, dz, dA, dB, dC int32
	var dD, dE, dF, no, b2, fO, iE, iF, iG, iH, iI, iJ, dG, iK, dH, dI int32
	var dJ, dK, dL, dM, aH, iL, dN, dO, dP, dQ, bv, dR, dS, dT, dU, dV int32
	var dW, dX, dY, np, iM, nq, b3, dZ, nr, iN, ns, iO, nt, nu, fP, nv int32
	var d0, nw, iP, iQ, b4, iR, iS, iT, bw, d1, aI, d2, d3, d4, d5, d6 int32
	var aM, aN, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, nx int32
	var ny, fQ, nz, iU, iV, iW, iX, iY, iZ, ek, el, nA, nB, nC, fR, em int32
	var nD, nE, nF, nG, fS, i0, nH, nI, i1, i2, nJ, nK, nL, i3, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, nM, nN, nO, nP, nQ, nR, n, nS, nT, nU int32
	_, _ = mV, mX
	s = 0
	i4 = m.G1
	if i4 == 2 {
		goto q
	}
	a2 = l0
	en = l1
	a3 = l2
	eo = l3
	ep = s
	eq = s
	er = s
	fT = s
	fU = s
	es = s
	et = s
	eu = s
	ev = s
	ew = s
	ex = s
	ey = s
	ez = s
	eA = s
	eB = s
	eC = s
	eD = s
	eE = s
r:
	jv = m.G1
	if jv == 2 {
		goto s
	}
	eF = s
t:
	jC = m.G1
	if jC == 0 {
		goto u
	}
	b5 = fT
	eG = fU
v:
	jH = m.G1
	if jH == 0 {
		goto w
	}
	fW = et
	fX = ew
	fY = eB
	fZ = eC
x:
	b = a2
	i = en
	h = a3
	q = eo
	f0 = ep
	a4 = eq
	aJ = er
	f1 = b5
	d = eG
	aO = es
	e = fW
	t = eF
	bx = eu
	aP = ev
	aK = fX
	by = ex
	f2 = ey
	eH = ez
	az = eA
	j = fY
	o = fZ
	aA = eD
	aB = eE
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jJ = m.G1
	if jJ == 0 {
		goto z
	}
	b6 = f0
	b7 = f1
	f = f2
A:
	jM = m.G1
	if jM == 0 {
		goto B
	}
	bz = b6
	b8 = b7
C:
	jQ = m.G1
	if jQ == 0 {
		goto D
	}
	a5 = a4
	bA = b8
	a6 = aK
E:
	jW = m.G1
	if bA != 0 {
		goto F
	}
	f7 = 1
G:
	if f7 != 0 {
		goto H
	}
	ga = bA
I:
	j1 = m.G1
	if j1 == 0 {
		goto J
	}
	ge = a5
	gf = aJ
	gg = ga
K:
	a8 = ge
	a9 = gf
	bB = gg
	ba = a6
e:
	j2 = m.G1
	if j2 == 0 {
		goto L
	}
	eK = bB
	b9 = eH
M:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
O:
	eL = bz
	eM = a8
	eN = a9
	gk = eK
	r = ba
	al = b9
P:
	j5 = m.G1
	if j5 == 0 {
		goto Q
	}
	ca = gk
R:
	j7 = m.G1
	if j7 == 0 {
		goto S
	}
	bD = eL
	ci = eM
	eS = eN
	Y = ca
	cj = aO
	ab = bx
	aF = by
T:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(t == 2) != 0 {
		goto U
	}
V:
	ki = m.G1
	if ki == 0 {
		goto W
	}
	bb = bD
	ck = eS
X:
	kl = m.G1
	if kl == 0 {
		goto Y
	}
	bc = ci
	bE = ck
	bF = cj
	bG = aP
Z:
	ko = m.G1
	if bE != 0 {
		goto aa
	}
	gu = 1
ab:
	if gu != 0 {
		goto ac
	}
	gv = bE
ad:
	kt = m.G1
	if kt == 0 {
		goto ae
	}
	gy = bc
	gz = gv
af:
	gA = gy
	gB = gz
ag:
	ku = m.G1
	if ku != 0 {
		goto ah
	}
	gC = bb + 1
ai:
	be = gC
	eU = gA
	gD = gB
	bH = bF
	bI = bG
aj:
	kv = m.G1
	if kv == 0 {
		goto ak
	}
	eV = gD
al:
	kx = m.G1
	if kx == 0 {
		goto am
	}
	cl = eV
an:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(t == 4) != 0 {
		goto ao
	}
ap:
	kA = m.G1
	if kA != 0 {
		goto aq
	}
	gF = be + ab
ar:
	bJ = gF
	aQ = cl
as:
	kB = m.G1
	if kB == 0 {
		goto at
	}
	gJ = bJ
	gK = eU
	bK = az
	bL = aB
au:
	bf = gJ
	gL = gK
	gM = bH
	gN = bI
	gO = aA
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kE = m.G1
	if kE == 0 {
		goto aw
	}
	cm = gL
	aR = gM
	aS = gN
	bM = gO
ax:
	kG = m.G1
	if bM != 0 {
		goto ay
	}
	gQ = 1
az:
	if gQ != 0 {
		goto aA
	}
	cn = cm
aB:
	kL = m.G1
	if kL == 0 {
		goto aC
	}
	gT = cn
	gU = bM
aD:
	gV = gT
	co = gU
aE:
	kM = m.G1
	if kM == 0 {
		goto aF
	}
	eX = bf
	eY = gV
aG:
	kN = m.G1
	if kN == 0 {
		cz = eX
		cA = eY
		aL = aQ
		g = Y
		bj = aR
		p = ab
		aT = aS
		l = aF
		am = bK
		T = co
		U = bL
		goto f
	}
	eZ = eX
	cq = eY
	bh = aQ
	gX = Y
	cr = aR
	e0 = ab
	cs = aS
	e1 = aF
	ct = bK
	cu = co
	cv = bL
aH:
	kO = m.G1
	if kO == 0 {
		goto aI
	}
	e6 = eZ
	e7 = bh
	bN = gX
	e8 = e0
	e9 = e1
aJ:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(t == 6) != 0 {
		goto aK
	}
aL:
	kU = m.G1
	if kU != 0 {
		goto aM
	}
	g2 = bN
aN:
	cz = e6
	cA = cq
	aL = g2
	g = bN
	bj = cr
	p = e8
	aT = cs
	l = e9
	am = ct
	T = cu
	U = cv
f:
	kV = m.G1
	if kV == 0 {
		goto aO
	}
	bO = cz
	cB = cA
aP:
	kW = m.G1
	if kW == 0 {
		goto aQ
	}
	fa = cB
	cC = al
aR:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(t == 7) != 0 {
		goto aS
	}
	fb = aL
aT:
	k0 = m.G1
	if k0 == 0 {
		goto aU
	}
aV:
	cD = fa
	fc = fb
	Z = cC
k:
	k1 = m.G1
	if k1 == 0 {
		goto aW
	}
	cE = fc
aX:
	k3 = m.G1
	if k3 == 0 {
		goto aY
	}
	ao = bO
	ad = cD
	bP = cE
	bk = bj
aZ:
	k5 = m.G1
	if bP != 0 {
		goto a0
	}
	hb = 1
a1:
	if hb != 0 {
		goto a2
	}
	hc = bP
a3:
	la = m.G1
	if la == 0 {
		goto a4
	}
	he = hc
	hf = bk
a5:
	hg = he
	hh = hf
a6:
	lb = m.G1
	if lb == 0 {
		goto a7
	}
	bQ = hg
	bm = hh
	aC = aT
a8:
	le = m.G1
	if bQ != 0 {
		goto a9
	}
	hj = 1
ba:
	if hj != 0 {
		goto bb
	}
	hs = bQ
bc:
	lY = m.G1
	if lY == 0 {
		goto bd
	}
	hu = hs
	hv = bm
be:
	hw = hu
	aX = hv
bf:
	lZ = m.G1
	if lZ == 0 {
		goto bg
	}
	cL = ao
	cM = ad
	hA = hw
	cN = aX
	cO = aC
bh:
	l7 = m.G1
	if l7 == 0 {
		goto bi
	}
	hD = cL
	hE = cM
	hF = hA
	bR = am
bj:
	bp = hD
	aY = hE
	hG = hF
	cP = cN
	fl = cO
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ma = m.G1
	if ma == 0 {
		goto bl
	}
	aZ = hG
bm:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(t == 10) != 0 {
		goto bn
	}
	a0 = fl
bo:
	mf = m.G1
	if mf == 0 {
		goto bp
	}
	hK = bp
	hL = aY
	hM = cP
bq:
	cQ = hK
	cR = hL
	cS = hM
br:
	mg = m.G1
	if mg == 0 {
		goto bs
	}
	cT = cQ
	cU = cR
	hN = aZ
	hO = g
	cV = cS
	hP = p
	cW = a0
	cX = l
	cY = Z
	hQ = bR
	cZ = T
	c0 = U
bt:
	mh = m.G1
	if mh == 0 {
		goto bu
	}
	c2 = cT
	c3 = cU
	c4 = hN
	c5 = hO
	c6 = cV
	c7 = hP
	c8 = cW
	c9 = cX
	da = cY
	db = hQ
	dc = cZ
	dd = c0
g:
	mk = m.G1
	if mk == 0 {
		goto bv
	}
	hT = c4
	hU = c8
bw:
	fn = c2
	fo = c3
	fp = hT
	fq = c5
	fr = c6
	fs = c7
	de = hU
	ft = c9
	fu = da
	fv = db
	fw = dc
	fx = dd
bx:
	mm = m.G1
	if mm == 0 {
		goto by
	}
	fA = fp
	df = r
bz:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(t == 11) != 0 {
		goto bA
	}
	hZ = fA
bB:
	fB = fn
	fC = fo
	fD = hZ
	V = fq
	ap = fr
	X = fs
	aq = de
	ar = df
	as = ft
	at = fu
	an = fv
	au = fw
	av = fx
l:
	mq = m.G1
	if mq == 0 {
		goto bC
	}
	bS = fB
	bq = fC
	bT = fD
bD:
	mu = m.G1
	if bT != 0 {
		goto bE
	}
	h1 = 1
bF:
	if h1 != 0 {
		goto bG
	}
	h2 = bT
bH:
	mz = m.G1
	if mz == 0 {
		goto bI
	}
	h4 = bq
	h5 = h2
bJ:
	h6 = h4
	h7 = h5
bK:
	mA = m.G1
	if mA == 0 {
		goto bL
	}
	W = bS
	u = h6
	dg = h7
bM:
	mD = m.G1
	if mD == 0 {
		goto bN
	}
	bV = dg
bO:
	mJ = m.G1
	if bV != 0 {
		goto bP
	}
	ic = 1
bQ:
	if ic != 0 {
		goto bR
	}
bS:
	mN = m.G1
	if mN == 0 {
		goto bT
	}
	dh = bV
bU:
	mP = m.G1
	if mP == 0 {
		goto bV
	}
	di = dh
bW:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(t == 14) != 0 {
		goto bX
	}
	fF = u
bY:
	mU = m.G1
	if mU == 0 {
		goto bZ
	}
	ie = di
b0:
	dj = fF
	ig = ie
b1:
	mZ = m.G1
	if mZ == 0 {
		goto b2
	}
	bW = ig
b3:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(t == 15) != 0 {
		goto b4
	}
b5:
	m3 = m.G1
	if m3 == 0 {
		aD = dj
		br = bW
		goto c
	}
	ih = dj
	ii = bW
b6:
	m4 = m.G1
	if m4 == 0 {
		goto b7
	}
	ik = ih
	il = ii
b8:
	aD = ik
	br = il
c:
	m8 = m.G1
	if m8 == 0 {
		goto b9
	}
	iq = W
	ir = br
ca:
	aw = iq
	ax = aD
	ay = ir
	aE = V
	ae = ap
	af = X
	ag = aq
	ac = ar
	ah = as
	aa = at
	ai = an
	aj = au
	ak = av
b:
	nd = m.G1
	if nd != 0 {
		goto cb
	}
	bX = base.B2i32(aa == 0)
cc:
	ne = m.G1
	nf = m.G1
	if nf != 0 {
		goto cd
	}
	if bX != 0 {
		bY = aw
		bZ = ax
		b0 = ay
		fJ = bX
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	is = *(*int32)(unsafe.Add(a, uint32(fI)+64))
	it = *(*int32)(unsafe.Add(a, uint32(fI)+68))
	bt = fI
	bu = aa ^ -1
	dl = it
	dm = is
	iu = base.B2i32(0 <= is+it)
ce:
	if iu != 0 {
		goto cf
	}
	iv = 1
cg:
	if iv != 0 {
		goto ch
	}
ci:
	nj = m.G1
	if nj == 0 {
		goto cj
	}
	ix = dl
ck:
	bY = bt
	bZ = bu
	b0 = ix
	fJ = dm
m:
	nl = m.G1
	if nl == 0 {
		goto cl
	}
	fK = fJ
	fL = e
	fM = o
cm:
	nn = m.G1
	if ac != 0 {
		goto cn
	}
	iB = 1
co:
	if iB == 0 {
		dG = b
		iK = i
		dH = h
		dI = q
		dJ = bY
		dK = bZ
		dL = b0
		dM = fK
		aH = d
		iL = ae
		dN = fL
		dO = t
		dP = af
		dQ = ag
		bv = ac
		dR = ah
		dS = f
		dT = aa
		dU = ai
		dV = j
		dW = fM
		dX = aj
		dY = ak
		goto cp
	}
	do = b
	a1 = i
	b1 = h
	iC = q
	dp = bY
	dq = bZ
	dr = b0
	ds = fK
	dt = d
	iD = ae
	du = fL
	dv = t
	dw = af
	dx = ag
	fN = ac
	dy = ah
	dz = f
	dA = aa
	dB = ai
	dC = j
	dD = fM
	dE = aj
	dF = ak
cq:
	no = m.G1
	if no == 0 {
		goto cr
	}
	iG = a1
	iH = iC
	iI = iD
	iJ = fN
cs:
	dG = do
	iK = iG
	dH = b1
	dI = iH
	dJ = dp
	dK = dq
	dL = dr
	dM = ds
	aH = dt
	iL = iI
	dN = du
	dO = dv
	dP = dw
	dQ = dx
	bv = iJ
	dR = dy
	dS = dz
	dT = dA
	dU = dB
	dV = dC
	dW = dD
	dX = dE
	dY = dF
cp:
	np = m.G1
	if np == 0 {
		goto ct
	}
	b3 = iK
	dZ = iL
cu:
	nr = m.G1
	if b3 != 0 {
		goto cv
	}
	iN = 1
cw:
	if iN != 0 {
		goto cx
	}
	d0 = dZ
cy:
	nw = m.G1
	if nw == 0 {
		goto cz
	}
	iR = b3
	iS = dI
	iT = dJ
cA:
	bw = dG
	d1 = iR
	aI = dH
	d2 = iS
	d3 = iT
	d4 = dK
	d5 = dL
	d6 = dM
	aM = aH
	aN = d0
	d7 = dN
	d8 = dO
	d9 = dP
	ea = dQ
	eb = bv
	ec = dR
	ed = dS
	ee = dT
	ef = dU
	eg = dV
	eh = dW
	ei = dX
	ej = dY
h:
	nx = m.G1
	if nx == 0 {
		goto cB
	}
	fQ = d1
cC:
	nz = m.G1
	if nz == 0 {
		goto cD
	}
	iV = fQ
	iW = d3
	iX = d4
cE:
	iY = iV
	iZ = d2
	ek = iW
	el = iX
cF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nA = m.G1
	if nA == 0 {
		goto cG
	}
	fR = iY
	em = iZ
cH:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(d8 == 18) != 0 {
		goto cI
	}
cJ:
	nF = m.G1
	if nF == 0 {
		goto cK
	}
n:
	nI = m.G1
	if nI == 0 {
		goto cL
	}
d:
	m.StepsLeft = c
	return
q:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 88
	i8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ja = *(*int32)(unsafe.Add(a, uint32(k)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(k)+20))
	je = *(*int32)(unsafe.Add(a, uint32(k)+24))
	jf = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(k)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ji = *(*int32)(unsafe.Add(a, uint32(k)+40))
	jj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	jk = *(*int32)(unsafe.Add(a, uint32(k)+48))
	jl = *(*int32)(unsafe.Add(a, uint32(k)+52))
	jm = *(*int32)(unsafe.Add(a, uint32(k)+56))
	jn = *(*int32)(unsafe.Add(a, uint32(k)+60))
	jo = *(*int32)(unsafe.Add(a, uint32(k)+64))
	jp = *(*int32)(unsafe.Add(a, uint32(k)+68))
	jq = *(*int32)(unsafe.Add(a, uint32(k)+72))
	jr = *(*int32)(unsafe.Add(a, uint32(k)+76))
	js = *(*int32)(unsafe.Add(a, uint32(k)+80))
	jt = *(*int32)(unsafe.Add(a, uint32(k)+84))
	ju = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = i9
	en = ju
	a3 = ja
	eo = jb
	ep = jc
	eq = jd
	er = je
	fT = jf
	fU = jg
	es = jh
	et = ji
	eu = jj
	ev = jk
	ew = jl
	ex = jm
	ey = jn
	ez = jo
	eA = jp
	eB = jq
	eC = jr
	eD = js
	eE = jt
	goto r
a:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = S
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = R
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 88
	m.StepsLeft = c
	return
s:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	eF = jB
	goto t
u:
	jD = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	if jD != 0 {
		goto d
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	jF = 1
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(jF)
	jG = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	b5 = base.B2i32(jG <= 0)
	eG = jE
	goto v
w:
	if b5 != 0 {
		do = a2
		a1 = en
		b1 = a3
		iC = eo
		dp = ep
		dq = eq
		dr = er
		ds = b5
		dt = eG
		iD = es
		du = et
		dv = eF
		dw = eu
		dx = ev
		fN = ew
		dy = ex
		dz = ey
		dA = ez
		dB = eA
		dC = eB
		dD = eC
		dE = eD
		dF = eE
		goto cq
	}
	fV = 0
	jI = *(*int32)(unsafe.Add(a, uint32(a3)+36))
	fW = jI
	fX = fV
	fY = a2 + 132
	fZ = fV
	goto x
z:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	jK = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+7)))
	b6 = eI
	b7 = jL & 1
	f = jK
	goto A
B:
	if b7 != 0 {
		jN = *(*int32)(unsafe.Add(a, uint32(h)+32))
		jO = *(*int32)(unsafe.Add(a, uint32(b6)+44))
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+40))
		bz = jP
		b8 = base.B2i32(jN == 0)
		goto C
	}
	eL = b6
	eM = a4
	eN = aJ
	gk = b7
	r = aK
	al = 0
	goto P
D:
	if b8 != 0 {
		a8 = a4
		a9 = aJ
		bB = b8
		ba = aK
		goto e
	}
	jR = base.B2i32(i == 0)
	if i == 0 {
		a8 = a4
		a9 = aJ
		bB = jR
		ba = aK
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	jT = base.B2i32(f3&32 == 0)
	if f3&32 == 0 {
		a8 = a4
		a9 = aJ
		bB = jT
		ba = aK
		goto e
	}
	if aK == 0 {
		goto cM
	}
	f5 = aK
cN:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jV = *(*int32)(unsafe.Add(a, uint32(d)+112))
	a5 = f6
	bA = base.B2i32(f6 < jV)
	a6 = f5
	goto E
cM:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f4 = jU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	f5 = f4
	goto cN
F:
	f7 = jW
	goto G
H:
	jX = m.G1
	f8 = 0
	if base.B2i32(jX == f8)|base.B2i32(t == f8) != 0 {
		goto cO
	}
	eJ = bA
cP:
	j0 = m.G1
	if j0 == 0 {
		a8 = a5
		a9 = aJ
		bB = eJ
		ba = a6
		goto e
	}
	ga = eJ
	goto I
cO:
	f9 = 0
	m.StepsLeft = c - 1
	jY = Fn2482(m, d, 81, i, a6, f9)
	a = m.M
	c = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		v = b
		w = i
		x = h
		y = q
		z = bz
		A = a5
		B = aJ
		C = bA
		D = d
		E = aO
		F = e
		G = bx
		H = aP
		I = a6
		J = by
		K = f
		L = eH
		N = az
		O = j
		P = o
		Q = aA
		R = aB
		S = f9
		goto a
	}
	eJ = jY
	goto cP
J:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = a5 + 1
	gb = a5 * 20
	gc = *(*int32)(unsafe.Add(a, uint32(d)+104))
	a7 = gb + gc
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = gd
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = gd
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(a7))) = 81
	ge = a7
	gf = gb
	gg = gc
	goto K
L:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gi = gh - 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gi
	eK = gh
	b9 = gi
	goto M
N:
	m.StepsLeft = c - 1
	Fn3154(m, b, bz, b9, 16)
	a = m.M
	c = m.StepsLeft
	gj = 1
	j4 = m.G1
	if j4 == gj {
		v = b
		w = i
		x = h
		y = q
		z = bz
		A = a8
		B = a9
		C = eK
		D = d
		E = aO
		F = e
		G = bx
		H = aP
		I = ba
		J = by
		K = f
		L = b9
		N = az
		O = j
		P = o
		Q = aA
		R = aB
		S = gj
		goto a
	}
	goto O
Q:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = base.B2i32(j6 < 0)
	goto R
S:
	if ca != 0 {
		eZ = eL
		cq = eM
		bh = eN
		gX = ca
		cr = aO
		e0 = bx
		cs = aP
		e1 = by
		ct = az
		cu = aA
		cv = aB
		goto aH
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(j9)+20))
	ka = *(*int32)(unsafe.Add(a, uint32(gl)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	gm = 0
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if kc != 0 {
		goto cQ
	}
	gn = gm
cR:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if kd != 0 {
		goto cS
	}
	bC = 0
cT:
	cb = ka + base.B2i32(kb == gm) + gn + bC
	cc = cb + 1
	if cb == 0 {
		goto cU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cb < cd {
		goto cV
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc + eR
	ce = eR
	cf = bC
	cg = eR + 1
	ch = cd
i:
	bD = gl
	ci = ce
	eS = cf
	Y = cg
	cj = ch
	ab = eO
	aF = cc
	goto T
cQ:
	gn = eO
	goto cR
cS:
	bC = eO
	goto cT
cU:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if eP != 0 {
		eQ = eP - 1
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(eQ)
		kf = *(*int32)(unsafe.Add(a, uint32(j+eQ&255<<2)))
		ce = eQ
		cf = bC
		cg = kf
		ch = aO
		goto i
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gp = ke + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gp
	ce = eP
	cf = bC
	cg = gp
	ch = aO
	goto i
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd - cc
	gq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gr = cc + gq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
	ce = cb
	cf = gr
	cg = gq
	ch = cd
	goto i
U:
	gs = 1
	m.StepsLeft = c - 1
	Fn3146(m, b, bD, Y, 0, gs)
	a = m.M
	c = m.StepsLeft
	kh = m.G1
	if kh == gs {
		v = b
		w = i
		x = h
		y = q
		z = bD
		A = ci
		B = eS
		C = Y
		D = d
		E = cj
		F = e
		G = ab
		H = aP
		I = r
		J = aF
		K = f
		L = al
		N = az
		O = j
		P = o
		Q = aA
		R = aB
		S = 2
		goto a
	}
	goto V
W:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	kk = *(*int32)(unsafe.Add(a, uint32(bD)))
	bb = kk
	ck = kj
	goto X
Y:
	if ck != 0 {
		be = bb
		eU = ci
		gD = ck
		bH = cj
		bI = aP
		goto aj
	}
	km = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kn = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bc = gt
	bE = base.B2i32(gt < kn)
	bF = bb + Y
	bG = km
	goto Z
aa:
	gu = ko
	goto ab
ac:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(t == 3) != 0 {
		goto cW
	}
	eT = bE
cX:
	ks = m.G1
	if ks == 0 {
		gA = bc
		gB = eT
		goto ag
	}
	gv = eT
	goto ad
cW:
	m.StepsLeft = c - 1
	kq = Fn2482(m, d, 127, bG, bF, 0)
	a = m.M
	c = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		v = b
		w = i
		x = h
		y = q
		z = bb
		A = bc
		B = bE
		C = Y
		D = d
		E = bF
		F = e
		G = ab
		H = bG
		I = r
		J = aF
		K = f
		L = al
		N = az
		O = j
		P = o
		Q = aA
		R = aB
		S = 3
		goto a
	}
	eT = kq
	goto cX
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bc + 1
	gw = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bd = gw + bc*20
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = gx
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bd))) = 127
	gy = bd
	gz = gw
	goto af
ah:
	gC = bb
	goto ai
ak:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	eV = kw
	goto al
am:
	if eV != 0 {
		cl = be + Y
		goto an
	}
	bJ = be
	aQ = Y
	goto as
ao:
	gE = 1
	m.StepsLeft = c - 1
	Fn3146(m, b, f, cl, 0, gE)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == gE {
		v = b
		w = i
		x = h
		y = q
		z = be
		A = eU
		B = cl
		C = Y
		D = d
		E = bH
		F = e
		G = ab
		H = bI
		I = r
		J = aF
		K = f
		L = al
		N = az
		O = j
		P = o
		Q = aA
		R = aB
		S = 4
		goto a
	}
	goto ap
aq:
	gF = be
	goto ar
at:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	kC = base.B2i32(gG == 0)
	if gG == 0 {
		cz = bJ
		cA = kC
		aL = aQ
		g = Y
		bj = bH
		p = ab
		aT = bI
		l = aF
		am = az
		T = aA
		U = aB
		goto f
	}
	kD = base.B2i32(ab <= 0)
	if ab <= 0 {
		cz = bJ
		cA = kD
		aL = aQ
		g = Y
		bj = bH
		p = ab
		aT = bI
		l = aF
		am = az
		T = aA
		U = aB
		goto f
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if gH != 0 {
		goto cY
	}
	gI = Y
cZ:
	gJ = 0
	gK = gH
	bK = gI
	bL = bJ + Y
	goto au
cY:
	gI = aQ
	goto cZ
aw:
	gP = *(*int32)(unsafe.Add(a, uint32(d)+108))
	kF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	cm = gP
	aR = bf + bL
	aS = bf + bK
	bM = base.B2i32(gP < kF)
	goto ax
ay:
	gQ = kG
	goto az
aA:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(t == 5) != 0 {
		goto c0
	}
	eW = cm
c1:
	kK = m.G1
	if kK == 0 {
		gV = eW
		co = bM
		goto aE
	}
	cn = eW
	goto aB
c0:
	m.StepsLeft = c - 1
	kI = Fn2482(m, d, 185, aS, aR, 0)
	a = m.M
	c = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		v = b
		w = i
		x = h
		y = q
		z = bf
		A = cm
		B = aQ
		C = Y
		D = d
		E = aR
		F = e
		G = ab
		H = aS
		I = r
		J = aF
		K = f
		L = al
		N = bK
		O = j
		P = o
		Q = bM
		R = bL
		S = 5
		goto a
	}
	eW = kI
	goto c1
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cn + 1
	gR = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bg = gR + cn*20
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = gS
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bg))) = 185
	gT = bg
	gU = gR
	goto aD
aF:
	cp = bf + 1
	gW = base.B2i32(ab != cp)
	if ab != cp {
		bf = cp
		gL = gW
		gM = aR
		gN = aS
		gO = co
		goto av
	}
	eX = cp
	eY = gW
	goto aG
aI:
	kP = base.B2i32(f == 0)
	if f == 0 {
		cT = eZ
		cU = cq
		hN = bh
		hO = kP
		cV = cr
		hP = e0
		cW = cs
		cX = e1
		cY = al
		hQ = ct
		cZ = cu
		c0 = cv
		goto bt
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi == 1 {
		goto c2
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bi <= e4 {
		goto c3
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + e5
	cw = e5
	cx = bh
	cy = e5 + 1
j:
	e6 = cw
	e7 = cx
	bN = cy
	e8 = bi
	e9 = 0
	goto aJ
c2:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if e2 != 0 {
		e3 = e2 - 1
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(e3)
		kR = *(*int32)(unsafe.Add(a, uint32(j+e3&255<<2)))
		cw = e3
		cx = bh
		cy = kR
		goto j
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gY = kQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gY
	cw = e2
	cx = bh
	cy = gY
	goto j
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e4 - bi
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g0 = bi + gZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g0
	cw = e4
	cx = g0
	cy = gZ
	goto j
aK:
	g1 = 1
	m.StepsLeft = c - 1
	Fn3146(m, b, f, bN, 0, g1)
	a = m.M
	c = m.StepsLeft
	kT = m.G1
	if kT == g1 {
		v = b
		w = i
		x = h
		y = q
		z = e6
		A = cq
		B = e7
		C = bN
		D = d
		E = cr
		F = e
		G = e8
		H = cs
		I = r
		J = e9
		K = f
		L = al
		N = ct
		O = j
		P = o
		Q = cu
		R = cv
		S = 6
		goto a
	}
	goto aL
aM:
	g2 = e7
	goto aN
aO:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = g3
	cB = base.B2i32(g3 < 0)
	goto aP
aQ:
	if cB != 0 {
		cD = cB
		fc = aL
		Z = al
		goto k
	}
	g4 = base.B2i32(f == 0)
	if f == 0 {
		cD = g4
		fc = aL
		Z = al
		goto k
	}
	if al == 0 {
		goto c4
	}
	g7 = g4
	g8 = al
c5:
	fa = g7
	cC = g8
	goto aR
c4:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g6 = g5 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	g7 = g5
	g8 = g6
	goto c5
aS:
	m.StepsLeft = c - 1
	kY = Fn3379(m, b, q, bO, cC, f, aL)
	a = m.M
	c = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		v = b
		w = i
		x = h
		y = q
		z = bO
		A = fa
		B = aL
		C = g
		D = d
		E = bj
		F = e
		G = p
		H = aT
		I = r
		J = l
		K = f
		L = cC
		N = am
		O = j
		P = o
		Q = T
		R = U
		S = 7
		goto a
	}
	fb = kY
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fb
	goto aV
aW:
	k2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cE = base.B2i32(k2 < 0)
	goto aX
aY:
	if cE != 0 {
		cL = bO
		cM = cD
		hA = cE
		cN = bj
		cO = aT
		goto bh
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ha = l - 1
	ao = ha
	ad = ha + g
	bP = base.B2i32(g9 < k4)
	bk = g9
	goto aZ
a0:
	hb = k5
	goto a1
a2:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(t == 8) != 0 {
		goto c6
	}
	fd = bP
c7:
	k9 = m.G1
	if k9 == 0 {
		hg = fd
		hh = bk
		goto a6
	}
	hc = fd
	goto a3
c6:
	m.StepsLeft = c - 1
	k7 = Fn2482(m, d, 98, g, ao, ad)
	a = m.M
	c = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		v = b
		w = i
		x = h
		y = q
		z = ao
		A = ad
		B = bP
		C = g
		D = d
		E = bk
		F = e
		G = p
		H = aT
		I = r
		J = l
		K = f
		L = Z
		N = am
		O = j
		P = o
		Q = T
		R = U
		S = 8
		goto a
	}
	fd = k7
	goto c7
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bk + 1
	hd = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bl = hd + bk*20
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bl))) = 98
	he = hd
	hf = bl
	goto a5
a7:
	lc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ld = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bQ = base.B2i32(hi < ld)
	bm = hi
	aC = lc
	goto a8
a9:
	hj = le
	goto ba
bb:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(t == 9) != 0 {
		goto c8
	}
	fj = bQ
c9:
	lX = m.G1
	if lX == 0 {
		hw = fj
		aX = bm
		goto bf
	}
	hs = fj
	goto bc
c8:
	fe = 0
	lg = m.G1
	if lg == 2 {
		goto da
	}
	aG = d
	cF = 140
	cG = aC
	cH = ad
	cI = g
	ff = ao
	hk = fe
db:
	ls = m.G1
	if ls == 2 {
		goto dc
	}
	hl = fe
dd:
	lz = m.G1
	lA = m.G1
	if lA != 0 {
		goto de
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aG)+108))
	lB = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	cJ = hm
	hn = base.B2i32(hm < lB)
df:
	if hn != 0 {
		goto dg
	}
	ho = 1
dh:
	if ho != 0 {
		goto di
	}
	cK = cJ
dj:
	lG = m.G1
	if lG == 0 {
		goto dk
	}
dl:
	fi = cK
dm:
	lI = m.G1
	if lI == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lW = m.G1
	if lW == 1 {
		v = b
		w = i
		x = h
		y = q
		z = ao
		A = ad
		B = bQ
		C = g
		D = d
		E = bm
		F = e
		G = p
		H = aC
		I = r
		J = l
		K = f
		L = Z
		N = am
		O = j
		P = o
		Q = T
		R = U
		S = 9
		goto a
	}
	fj = hr
	goto c9
da:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 28
	lk = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(aU)))
	lm = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	lr = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	aG = ll
	cF = lm
	cG = ln
	cH = lo
	cI = lp
	ff = lq
	hk = lr
	goto db
do:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aG
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = ff
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = cJ
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 28
	hr = 0
	goto o
dc:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	hl = ly
	goto dd
de:
	cJ = hk
	hn = fe
	goto df
dg:
	ho = lz
	goto dh
di:
	lC = m.G1
	hp = 0
	if base.B2i32(lC == hp)|base.B2i32(hl == hp) != 0 {
		goto dp
	}
	fg = cJ
dq:
	lF = m.G1
	if lF == 0 {
		fi = fg
		goto dm
	}
	cK = fg
	goto dj
dp:
	m.StepsLeft = c - 1
	lD = Fn2482(m, aG, cF, cG, cH, cI)
	a = m.M
	c = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		goto do
	}
	fg = lD
	goto dq
dk:
	*(*int32)(unsafe.Add(a, uint32(aG)+108)) = cK + 1
	lH = *(*int32)(unsafe.Add(a, uint32(aG)+104))
	aV = lH + cK*20
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = fh
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cG
	*(*uint16)(unsafe.Add(a, uint32(aV)+2)) = uint16(fh)
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(aV)+1)) = uint8(fh)
	goto dl
dn:
	lJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+83)))
	if lK == 0 {
		goto dr
	}
ds:
	hr = fi
	goto o
dr:
	lL = *(*int32)(unsafe.Add(a, uint32(aG)+104))
	hq = lL + fi*20
	*(*int32)(unsafe.Add(a, uint32(hq)+16)) = ff
	lM = 253
	*(*uint8)(unsafe.Add(a, uint32(hq)+1)) = uint8(lM)
	goto ds
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bm + 1
	ht = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bn = ht + bm*20
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bn))) = 64908
	hu = ht
	hv = bn
	goto be
bg:
	if l == 1 {
		goto dt
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hz = base.B2i32(l <= hy)
	if l <= hy {
		aw = ao
		ax = ad
		ay = hz
		aE = g
		ae = aX
		af = p
		ag = aC
		ac = r
		ah = l
		aa = Z
		ai = am
		aj = T
		ak = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	aw = ao
	ax = ad
	ay = hz
	aE = g
	ae = aX
	af = p
	ag = aC
	ac = r
	ah = l
	aa = Z
	ai = am
	aj = T
	ak = U
	goto b
dt:
	l4 = base.B2i32(g == 0)
	if g == 0 {
		aw = ao
		ax = ad
		ay = l4
		aE = g
		ae = aX
		af = p
		ag = aC
		ac = r
		ah = l
		aa = Z
		ai = am
		aj = T
		ak = U
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	l5 = base.B2i32(7 < uint32(bo))
	if 7 < uint32(bo) {
		aw = bo
		ax = ad
		ay = l5
		aE = g
		ae = aX
		af = p
		ag = aC
		ac = r
		ah = l
		aa = Z
		ai = am
		aj = T
		ak = U
		goto b
	}
	l6 = bo + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(l6)
	hx = j + bo<<2
	*(*int32)(unsafe.Add(a, uint32(hx))) = g
	aw = bo
	ax = ad
	ay = hx
	aE = g
	ae = aX
	af = p
	ag = aC
	ac = r
	ah = l
	aa = Z
	ai = am
	aj = T
	ak = U
	goto b
bi:
	fk = e + 4
	l8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+4)))
	l9 = base.B2i32(hB&32 == 0)
	if hB&32 == 0 {
		fB = cL
		fC = cM
		fD = l9
		V = g
		ap = cN
		X = p
		aq = cO
		ar = r
		as = l
		at = Z
		an = fk
		au = T
		av = U
		goto l
	}
	hC = base.B2i32(p <= 0)
	if p <= 0 {
		c2 = cL
		c3 = cM
		c4 = hC
		c5 = g
		c6 = cN
		c7 = p
		c8 = cO
		c9 = l
		da = Z
		db = fk
		dc = T
		dd = U
		goto g
	}
	hD = f + 8
	hE = 1
	hF = hC
	bR = fk
	goto bj
bl:
	mb = *(*int32)(unsafe.Add(a, uint32(bp)))
	aZ = mb
	goto bm
bn:
	m.StepsLeft = c - 1
	md = Fn2514(m, b, aZ)
	a = m.M
	c = m.StepsLeft
	me = m.G1
	if me == 1 {
		v = b
		w = i
		x = h
		y = q
		z = bp
		A = aY
		B = aZ
		C = g
		D = d
		E = cP
		F = e
		G = p
		H = fl
		I = r
		J = l
		K = f
		L = Z
		N = bR
		O = j
		P = o
		Q = T
		R = U
		S = 10
		goto a
	}
	a0 = md
	goto bo
bp:
	if a0 != 0 {
		cQ = bp
		cR = aY
		cS = cP
		goto br
	}
	hH = bp + 16
	hI = base.B2i32(aY < p)
	hJ = aY + 1
	if aY < p {
		bp = hH
		aY = hJ
		hG = aZ
		cP = hI
		fl = a0
		goto bk
	}
	hK = hH
	hL = hJ
	hM = hI
	goto bq
bs:
	if a0 != 0 {
		fn = cQ
		fo = cR
		fp = aZ
		fq = g
		fr = cS
		fs = p
		de = a0
		ft = l
		fu = Z
		fv = bR
		fw = T
		fx = U
		goto bx
	}
	c2 = cQ
	c3 = cR
	c4 = aZ
	c5 = g
	c6 = cS
	c7 = p
	c8 = a0
	c9 = l
	da = Z
	db = bR
	dc = T
	dd = U
	goto g
bu:
	hR = e + 4
	c1 = 0
	mi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+4)))
	fm = mj & 32
	if fm != 0 {
		c2 = cT
		c3 = cU
		c4 = fm
		c5 = c1
		c6 = cV
		c7 = c1
		c8 = cW
		c9 = cX
		da = cY
		db = hR
		dc = cZ
		dd = c0
		goto g
	}
	fB = cT
	fC = cU
	fD = fm
	V = c1
	ap = cV
	X = c1
	aq = cW
	ar = r
	as = cX
	at = cY
	an = hR
	au = cZ
	av = c0
	goto l
bv:
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	ml = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	hT = hS
	hU = ml
	goto bw
by:
	if r != 0 {
		fy = fp
		fz = r
		goto p
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if hV == 0 {
		goto du
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hX = hW + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hX
	fy = hW
	fz = hX
p:
	fA = fy
	df = fz
	goto bz
du:
	fy = hV
	fz = 0
	goto p
bA:
	hY = 0
	m.StepsLeft = c - 1
	mo = Fn3045(m, d, 86, df, hY, hY, de, -2)
	a = m.M
	c = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		v = b
		w = i
		x = h
		y = q
		z = fn
		A = fo
		B = fA
		C = fq
		D = d
		E = fr
		F = e
		G = fs
		H = de
		I = df
		J = ft
		K = f
		L = fu
		N = fv
		O = j
		P = o
		Q = fw
		R = fx
		S = 11
		goto a
	}
	hZ = mo
	goto bB
bC:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	mr = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ms = *(*int32)(unsafe.Add(a, uint32(h)+28))
	mt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bS = ms + (o + mt)
	bq = h0
	bT = base.B2i32(h0 < mr)
	goto bD
bE:
	h1 = mu
	goto bF
bG:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(t == 12) != 0 {
		goto dv
	}
	fE = bT
dw:
	my = m.G1
	if my == 0 {
		h6 = bq
		h7 = fE
		goto bK
	}
	h2 = fE
	goto bH
dv:
	m.StepsLeft = c - 1
	mw = Fn2482(m, d, 166, 0, V, bS)
	a = m.M
	c = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		v = b
		w = i
		x = h
		y = q
		z = bS
		A = bq
		B = bT
		C = V
		D = d
		E = ap
		F = e
		G = X
		H = aq
		I = ar
		J = as
		K = f
		L = at
		N = an
		O = j
		P = o
		Q = au
		R = av
		S = 12
		goto a
	}
	fE = mw
	goto dw
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bq + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bU = h3 + bq*20
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(bU))) = 166
	h4 = bU
	h5 = h3
	goto bJ
bL:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+83)))
	mC = *(*int32)(unsafe.Add(a, uint32(an)))
	W = mC
	u = h8
	dg = base.B2i32(mB == 0)
	goto bM
bN:
	if dg != 0 {
		ih = u
		ii = dg
		goto b6
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	mE = base.B2i32(h9&16 == 0)
	if h9&16 == 0 {
		aD = u
		br = mE
		goto c
	}
	mF = *(*int32)(unsafe.Add(a, uint32(u)+380))
	if uint32(mF) <= uint32(W) {
		goto dx
	}
	mG = *(*int32)(unsafe.Add(a, uint32(u)+372))
	if uint32(mG) <= uint32(W) {
		goto dy
	}
	mH = *(*int32)(unsafe.Add(a, uint32(u)+376))
	if !(uint32(W) < uint32(mH)) {
		ib = *(*int32)(unsafe.Add(a, uint32(u)+360))
		*(*int32)(unsafe.Add(a, uint32(W))) = ib
		*(*int32)(unsafe.Add(a, uint32(u)+360)) = W
		aD = u
		br = ib
		goto c
	}
dx:
	mI = *(*int32)(unsafe.Add(a, uint32(u)+552))
	bV = base.B2i32(mI == 0)
	goto bO
dy:
	ia = *(*int32)(unsafe.Add(a, uint32(u)+368))
	*(*int32)(unsafe.Add(a, uint32(W))) = ia
	*(*int32)(unsafe.Add(a, uint32(u)+368)) = W
	aD = u
	br = ia
	goto c
bP:
	ic = mJ
	goto bQ
bR:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(t == 13) != 0 {
		goto dz
	}
dA:
	mM = m.G1
	if mM == 0 {
		aD = u
		br = bV
		goto c
	}
	goto bS
dz:
	m.StepsLeft = c - 1
	Fn2242(m, u, W)
	a = m.M
	c = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		v = b
		w = i
		x = h
		y = q
		z = W
		A = u
		B = bV
		C = V
		D = d
		E = ap
		F = e
		G = X
		H = aq
		I = ar
		J = as
		K = f
		L = at
		N = an
		O = j
		P = o
		Q = au
		R = av
		S = 13
		goto a
	}
	goto dA
bT:
	mO = *(*int32)(unsafe.Add(a, _consts[20]))
	dh = base.B2i32(mO == 0)
	goto bU
bV:
	if dh != 0 {
		dj = u
		ig = dh
		goto b1
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[21]))
	di = mQ
	goto bW
bX:
	m.StepsLeft = c - 1
	mS = m.T0[di].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	c = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		v = b
		w = i
		x = h
		y = q
		z = W
		A = u
		B = di
		C = V
		D = d
		E = ap
		F = e
		G = X
		H = aq
		I = ar
		J = as
		K = f
		L = at
		N = an
		O = j
		P = o
		Q = au
		R = av
		S = 14
		goto a
	}
	fF = mS
	goto bY
bZ:
	mV = 28480488
	mW = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = mW - fF
	mX = 28480524
	mY = *(*int32)(unsafe.Add(a, _consts[23]))
	id = mY - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = id
	ie = id
	goto b0
b2:
	m0 = *(*int32)(unsafe.Add(a, _consts[24]))
	bW = m0
	goto b3
b4:
	m.StepsLeft = c - 1
	m.T0[bW].(func(*base.Module, int32))(m, W)
	a = m.M
	c = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		v = b
		w = i
		x = h
		y = q
		z = W
		A = dj
		B = bW
		C = V
		D = d
		E = ap
		F = e
		G = X
		H = aq
		I = ar
		J = as
		K = f
		L = at
		N = an
		O = j
		P = o
		Q = au
		R = av
		S = 15
		goto a
	}
	goto b5
b7:
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	fG = m5 + m6*20
	*(*int32)(unsafe.Add(a, uint32(fG-4))) = W
	ij = fG - 19
	m7 = 248
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(m7)
	ik = fG
	il = ij
	goto b8
b9:
	fH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < fH {
		goto dB
	}
	dk = fH
dC:
	if X == 1 {
		goto dD
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ip = base.B2i32(X <= io)
	if X <= io {
		aw = dk
		ax = aD
		ay = ip
		aE = V
		ae = ap
		af = X
		ag = aq
		ac = ar
		ah = as
		aa = at
		ai = an
		aj = au
		ak = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	iq = dk
	ir = ip
	goto ca
dB:
	im = fH * 20
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*uint16)(unsafe.Add(a, uint32(im+m9-18))) = uint16(X)
	dk = im
	goto dC
dD:
	na = base.B2i32(V == 0)
	if V == 0 {
		aw = dk
		ax = aD
		ay = na
		aE = V
		ae = ap
		af = X
		ag = aq
		ac = ar
		ah = as
		aa = at
		ai = an
		aj = au
		ak = av
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	nb = base.B2i32(7 < uint32(bs))
	if 7 < uint32(bs) {
		aw = bs
		ax = aD
		ay = nb
		aE = V
		ae = ap
		af = X
		ag = aq
		ac = ar
		ah = as
		aa = at
		ai = an
		aj = au
		ak = av
		goto b
	}
	nc = bs + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(nc)
	in = j + bs<<2
	*(*int32)(unsafe.Add(a, uint32(in))) = V
	aw = bs
	ax = aD
	ay = in
	aE = V
	ae = ap
	af = X
	ag = aq
	ac = ar
	ah = as
	aa = at
	ai = an
	aj = au
	ak = av
	goto b
cb:
	bX = aE
	goto cc
cd:
	bt = aw
	bu = ax
	dl = ay
	dm = bX
	iu = bX
	goto ce
cf:
	iv = ne
	goto cg
ch:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(t == 16) != 0 {
		goto dE
	}
dF:
	ni = m.G1
	if ni == 0 {
		bY = bt
		bZ = bu
		b0 = dl
		fJ = dm
		goto m
	}
	goto ci
dE:
	m.StepsLeft = c - 1
	Fn3235(m, bt, d, bu)
	a = m.M
	c = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		v = b
		w = i
		x = h
		y = q
		z = bt
		A = bu
		B = dl
		C = dm
		D = d
		E = ae
		F = e
		G = af
		H = ag
		I = ac
		J = ah
		K = f
		L = aa
		N = ai
		O = j
		P = o
		Q = aj
		R = ak
		S = 16
		goto a
	}
	goto dF
cj:
	nk = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	iw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(nk+bu<<2))) = iw
	ix = iw
	goto ck
cl:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nm != 0 {
		goto d
	}
	iy = e + 24
	dn = o + 1
	iz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	iA = base.B2i32(dn < iz)
	if dn < iz {
		f0 = bY
		a4 = bZ
		aJ = b0
		f1 = iA
		aO = ae
		e = iy
		bx = af
		aP = ag
		aK = ac
		by = ah
		f2 = f
		eH = aa
		az = ai
		o = dn
		aA = aj
		aB = ak
		goto y
	}
	fK = iA
	fL = iy
	fM = dn
	goto cm
cn:
	iB = nn
	goto co
cr:
	b2 = 0
	fO = base.B2i32(a1 == b2)
	if a1 == b2 {
		bw = do
		d1 = a1
		aI = b1
		d2 = fO
		d3 = dp
		d4 = dq
		d5 = dr
		d6 = ds
		aM = dt
		aN = b2
		d7 = du
		d8 = dv
		d9 = dw
		ea = dx
		eb = fN
		ec = dy
		ed = dz
		ee = dA
		ef = dB
		eg = dC
		eh = dD
		ei = dE
		ej = dF
		goto h
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	iF = base.B2i32(iE == 0)
	if iE == 0 {
		bw = do
		d1 = iF
		aI = b1
		d2 = fO
		d3 = dp
		d4 = dq
		d5 = dr
		d6 = ds
		aM = dt
		aN = b2
		d7 = du
		d8 = dv
		d9 = dw
		ea = dx
		eb = a1
		ec = dy
		ed = dz
		ee = dA
		ef = dB
		eg = dC
		eh = dD
		ei = dE
		ej = dF
		goto h
	}
	iG = iF
	iH = fO
	iI = b2
	iJ = a1
	goto cs
ct:
	iM = *(*int32)(unsafe.Add(a, uint32(aH)+108))
	nq = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	b3 = base.B2i32(iM < nq)
	dZ = iM
	goto cu
cv:
	iN = nr
	goto cw
cx:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(dO == 17) != 0 {
		goto dG
	}
	fP = dZ
dH:
	nv = m.G1
	if nv == 0 {
		bw = dG
		d1 = b3
		aI = dH
		d2 = dI
		d3 = dJ
		d4 = dK
		d5 = dL
		d6 = dM
		aM = aH
		aN = fP
		d7 = dN
		d8 = dO
		d9 = dP
		ea = dQ
		eb = bv
		ec = dR
		ed = dS
		ee = dT
		ef = dU
		eg = dV
		eh = dW
		ei = dX
		ej = dY
		goto h
	}
	d0 = fP
	goto cy
dG:
	iO = 0
	m.StepsLeft = c - 1
	nt = Fn2482(m, aH, 16, bv, iO, iO)
	a = m.M
	c = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		v = dG
		w = b3
		x = dH
		y = dI
		z = dJ
		A = dK
		B = dL
		C = dM
		D = aH
		E = dZ
		F = dN
		G = dP
		H = dQ
		I = bv
		J = dR
		K = dS
		L = dT
		N = dU
		O = dV
		P = dW
		Q = dX
		R = dY
		S = 17
		goto a
	}
	fP = nt
	goto dH
cz:
	*(*int32)(unsafe.Add(a, uint32(aH)+108)) = d0 + 1
	iP = *(*int32)(unsafe.Add(a, uint32(aH)+104))
	iQ = d0 * 20
	b4 = iP + iQ
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b4))) = 16
	iR = iP
	iS = iQ
	iT = b4
	goto cA
cB:
	ny = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	fQ = base.B2i32(ny <= 0)
	goto cC
cD:
	if fQ != 0 {
		goto n
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	iV = iU
	iW = iU + 4
	iX = 0
	goto cE
cG:
	nB = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	nC = *(*int32)(unsafe.Add(a, uint32(ek)))
	fR = nC
	em = el + nB
	goto cH
cI:
	m.StepsLeft = c - 1
	Fn3047(m, bw, fR, em)
	a = m.M
	c = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		v = bw
		w = fR
		x = aI
		y = em
		z = ek
		A = el
		B = d5
		C = d6
		D = aM
		E = aN
		F = d7
		G = d9
		H = ea
		I = eb
		J = ec
		K = ed
		L = ee
		N = ef
		O = eg
		P = eh
		Q = ei
		R = ej
		S = 18
		goto a
	}
	goto cJ
cK:
	nG = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	if nG != 0 {
		goto d
	}
	fS = el + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	nH = base.B2i32(fS < i0)
	if fS < i0 {
		iY = nH
		iZ = em
		ek = ek + 20
		el = fS
		goto cF
	}
	goto n
cL:
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(i1)
	if aN == i1 {
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aM)+108))
	if i2-1 == aN {
		goto dI
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+83)))
	if nK != 0 {
		goto dJ
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aM)+104))
	i3 = nL + aN*20
dK:
	*(*int32)(unsafe.Add(a, uint32(i3)+8)) = i2
	goto d
dI:
	*(*int32)(unsafe.Add(a, uint32(aM)+108)) = aN
	m.StepsLeft = c
	return
dJ:
	i3 = 28480904
	goto dK
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h2, h3, h4, h5, h6, i, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, d, u, v int32
	var bw, a9, dj, eZ, bJ, bK, bL, e0, bx, ba, au, e1, an, dk, o, aq int32
	var p, ar, q, iu, iv, iw, ix, iy, iz, iA, A, iB, e2, e3, iC, dl int32
	var bM, ap, iD, e4, iE, e5, e6, dm, iF, e7, iG, iH, e8, e9, c, iI int32
	var fa, iJ, cg, iK, dn, bb, iL, aN, aO, fb, aK, do, iM, fc, bc, by int32
	var iN, iO, fd, bd, iP, bN, iQ, be, ch, fe, dp, ff, iR, bz, bA, bf int32
	var dq, iS, bg, bh, bi, bj, bk, fg, dr, ds, dt, du, dv, dw, iT, s int32
	var ci, cj, aP, av, t, aw, f, iU, fh, iV, B, fi, iW, fj, fk, fl int32
	var bB, fm, iX, iY, fn, bC, fo, iZ, bO, ck, bP, dx, cl, i0, fp, fq int32
	var fr, fs, i1, ft, i2, i3, dy, fu, fv, i4, dz, fw, fx, dA, fy, cm int32
	var bl, aL, aM, e, D, g, aA, w, i5, fz, dB, i6, i7, fA, i8, dC int32
	var i9, fB, ja, fC, fD, fE, jb, fF, jc, jd, je, fG, jf, jg, jh, cn int32
	var co, ji, jj, cp, bD, jk, cq, jl, jm, fH, fI, fJ, jn, bQ, bR, cr int32
	var jo, fK, jp, dD, jq, jr, dE, js, cs, jt, fL, fM, bS, ju, fN, fO int32
	var fP, dF, ct, bT, cu, jv, jw, jx, fQ, dG, jy, bU, jz, jA, jB, jC int32
	var jD, bm, jE, jF, jG, jH, jI, jJ, jK, bn, dH, cv, bV, fR, fS, dI int32
	var jL, jM, jN, jO, jP, jQ, jR, dJ, jS, jT, fT, jU, dK, cw, jV, jW int32
	var cx, jX, fU, jY, jZ, dL, j0, j1, fV, j2, cy, dM, dN, j3, j4, fW int32
	var j5, j6, j7, fX, fY, fZ, f0, f1, j8, j9, ka, kb, kc, kd, bo, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, f2, dO, dP, f3, dQ, dR, kn, f4 int32
	var f5, dS, dT, f6, f7, f8, ko, ax, bE, f9, bW, dU, kp, ga, gb, kq int32
	var gc, kr, ks, kt, ku, gd, kv, kw, dV, ge, kx, dW, ky, kz, kA, bX int32
	var bF, cz, kB, gf, gg, gh, kC, gi, dX, gj, dY, dZ, gk, d0, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, cA, as, gv, d1, d2, d3, gw, d4, d5 int32
	var d6, kD, cB, gx, gy, gz, aB, aC, k, aD, gA, gB, aQ, aR, r, aS int32
	var aT, aU, kE, gC, cC, at, kF, kG, d7, gD, kH, kI, gE, gF, d8, d9 int32
	var kJ, gG, gH, gI, gJ, ea, bY, ay, cD, kK, aE, eb, kL, gK, ec, ed int32
	var kM, gL, kN, kO, kP, kQ, gM, kR, kS, bZ, cE, kT, kU, ee, bp, aF int32
	var cF, kV, kW, ef, gN, cG, cH, kX, kY, kZ, cI, k0, gO, b0, cJ, cK int32
	var k1, k2, k3, gP, gQ, eg, b1, k4, eh, k5, ei, ej, ek, aV, k6, k7 int32
	var k8, k9, b2, b3, el, em, gR, la, gS, en, eo, ep, eq, lb, b4, b5 int32
	var b6, lc, ld, cL, gT, cM, cN, cO, cP, cQ, gU, gV, gW, gX, gY, gZ int32
	var le, g0, er, b7, bq, aW, aX, aY, lf, g1, g2, lg, b8, cR, cS, lh int32
	var g3, li, es, lj, lk, et, ll, cT, lm, g4, g5, b9, ln, g6, g7, g8 int32
	var g9, eu, br, ev, lo, lp, cU, lq, ca, lr, ls, lt, lu, lv, bs, lw int32
	var lx, ly, lz, lA, lB, lC, bt, ew, cV, cb, ha, hb, ex, lD, lE, lF int32
	var lG, lH, lI, lJ, ey, lK, lL, hc, lM, ez, cW, lN, lO, cX, lP, hd int32
	var lQ, lR, eA, lS, lT, he, lU, cY, eB, eC, lV, lW, hf, lX, lY, lZ int32
	var hg, hh, hi, hj, hk, l6, l7, l8, l9, ma, mb, bu, mc, md, me, mf int32
	var mg, mh, hl, mi, cc, bG, bH, mj, hm, mk, ml, mm, eD, mn, hn, mo int32
	var ho, bI, hp, hq, eE, cZ, mp, mq, mr, hr, ms, c0, c1, c2, mt, eF int32
	var eG, c3, mu, mv, c4, eH, c5, mw, mx, eI, eJ, eK, my, mz, mA, mB int32
	var mC, hs, aZ, a0, a1, a2, a3, a4, a5, a6, a7, mD, eL, ht, h, x int32
	var y, ao, E, C, am, F, G, H, I, J, K, L, N, O, mE, c6 int32
	var mF, mG, hu, mH, mI, c7, cd, mJ, mK, mL, hv, mM, hw, mN, hx, mO int32
	var mP, c8, c9, da, mQ, hy, mR, hz, mS, eM, eN, eO, hA, hB, eP, hC int32
	var mT, mU, mV, hD, hE, eQ, eR, db, dc, dd, ce, de, mW, mX, mY, mZ int32
	var hF, hG, m0, m1, m2, hH, cf, df, m3, dg, hI, m4, hJ, hK, m5, hL int32
	var m6, hM, dh, hN, hO, aG, aH, hP, hQ, eS, eT, hR, eU, eV, hS, hT int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, m7, m8, m9, na, nb, nc, j, nd, ne, nf int32
	var hU, ng, nh, l, n, hV, hW, hX, az, bv, eW, hY, aI, eX, hZ, di int64
	var eY, h0, aJ, h1, a8, ai, aj, ak, al int64
	_, _ = j4, lW
	z = 0
	hU = 0
	h2 = m.G1
	if h2 == 2 {
		goto C
	}
	d = l0
	u = l1
	v = l2
	bw = l3
	a9 = l4
	dj = l5
	eZ = z
	bJ = z
	bK = z
	bL = z
	e0 = z
	bx = z
	ba = z
	au = z
	e1 = z
	an = z
	l = hU
	dk = z
	o = z
	aq = z
	p = z
	ar = z
	q = z
	n = hU
D:
	iu = m.G1
	if iu == 2 {
		goto E
	}
	A = z
F:
	iB = m.G1
	if iB == 0 {
		goto G
	}
	dl = eZ
	bM = e0
	ap = e1
H:
	iD = m.G1
	if iD == 0 {
		goto I
	}
	dm = dl
J:
	iF = m.G1
	e7 = 0
	if base.B2i32(iF == e7)|base.B2i32(A == e7) != 0 {
		goto K
	}
	e8 = bM
L:
	e9 = dm
	c = e8
M:
	iI = m.G1
	if iI == 0 {
		goto N
	}
	s = bw
	ci = e9
	cj = bJ
	aP = bK
	av = bL
	t = bx
	aw = ba
	f = dk
O:
	iU = m.G1
	if iU == 0 {
		goto P
	}
	cm = ci
	bl = cj
	aL = aP
	aM = av
	e = aw
	D = au
	g = an
	aA = aq
	w = ar
Q:
	i5 = m.G1
	if i5 == 0 {
		goto R
	}
	dB = cm
S:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
	dC = dB
U:
	i9 = m.G1
	if i9 == 0 {
		cp = dC
		bD = bl
		goto h
	}
	fB = dC
V:
	ja = m.G1
	if ja == 0 {
		goto W
	}
	fD = fB
X:
	fE = fD
Y:
	jb = m.G1
	if jb == 0 {
		goto Z
	}
	cn = fE
	co = bl
aa:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	cp = cn
	bD = co
h:
	jk = m.G1
	if jk != 0 {
		goto ad
	}
	cq = base.B2i32(e != 1)
ae:
	jl = m.G1
	if jl == 0 {
		goto af
	}
	bQ = v
	bR = cq
	cr = bD
ag:
	jo = m.G1
	if bQ != 0 {
		goto ah
	}
	fK = 1
ai:
	if fK != 0 {
		goto aj
	}
	cs = cr
ak:
	jt = m.G1
	if jt == 0 {
		goto al
	}
	fN = bQ
	fO = s
	fP = aL
am:
	dF = fN
	ct = fO
	bT = cs
	cu = fP
an:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(A == 4) != 0 {
		goto ao
	}
ap:
	jx = m.G1
	if jx == 0 {
		goto aq
	}
	dG = dF
ar:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(A == 5) != 0 {
		goto as
	}
at:
	ki = m.G1
	if ki == 0 {
		goto au
	}
	dO = dG
	dP = ct
	f3 = bR
	dQ = bT
	dR = cu
av:
	kn = m.G1
	if kn == 0 {
		goto aw
	}
	f5 = f3
ax:
	dS = dO
	dT = dP
	f6 = f5
	f7 = dQ
	f8 = dR
ay:
	ko = m.G1
	if ko == 0 {
		goto az
	}
	gm = f6
	gn = f7
	gp = f8
	gq = aM
	gr = t
	gs = o
	gt = p
	gu = q
aA:
	cA = dS
	as = dT
	gv = gm
	d1 = gn
	d2 = gp
	d3 = gq
	gw = gr
	d4 = gs
	d5 = gt
	d6 = gu
aB:
	kD = m.G1
	if kD == 0 {
		goto aC
	}
	gy = gv
	gz = gw
	hX = l
	aB = d5
	aC = d6
	az = n
aD:
	k = d
	aD = cA
	gA = gy
	gB = d1
	aQ = d2
	aR = d3
	r = gz
	aS = D
	bv = hX
	aT = d4
	aU = aA
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = m.G1
	if kE == 0 {
		goto aF
	}
	cC = gA
	at = gB
aG:
	kF = m.G1
	if kF == 0 {
		goto aH
	}
	d9 = cC
	eW = bv
aI:
	kJ = m.G1
	if kJ == 0 {
		goto aJ
	}
	hY = eW
	gG = aT
aK:
	gH = d9
	gI = at
	gJ = aQ
	ea = aR
	bY = aS
	aI = hY
	ay = gG
	cD = aU
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = m.G1
	if kK == 0 {
		goto aM
	}
	ee = gH
	bp = gI
	aF = gJ
	cF = ea
aN:
	kV = m.G1
	if kV == 0 {
		goto aO
	}
	cG = ee
	cH = cF
aP:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(A == 6) != 0 {
		goto aQ
	}
	cI = bY
aR:
	k0 = m.G1
	if cI != 0 {
		goto aS
	}
	gO = 1
aT:
	if gO == 0 {
		gQ = cG
		eg = cH
		b1 = cI
		goto aU
	}
	b0 = cG
	cJ = cH
	cK = cI
o:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(A == 7) != 0 {
		goto aV
	}
	gP = cK
aW:
	gQ = b0
	eg = cJ
	b1 = gP
aU:
	k4 = m.G1
	if k4 == 0 {
		goto aX
	}
	gU = gQ
	gV = bp
	gW = aF
	gX = eg
	eY = aI
	gY = ay
	gZ = cD
aY:
	le = m.G1
	if le != 0 {
		goto aZ
	}
	h0 = eY ^ az
a0:
	g0 = gU
	er = gV
	b7 = gW
	bq = gX
	aW = b1
	aJ = h0
	aX = gY
	aY = gZ
a1:
	lf = m.G1
	if lf == 0 {
		goto a2
	}
	b8 = aD
	cR = g0
	cS = er
a3:
	lh = m.G1
	if b8 != 0 {
		goto a4
	}
	g3 = 1
a5:
	if g3 != 0 {
		goto a6
	}
	cT = cS
a7:
	lm = m.G1
	if lm == 0 {
		goto a8
	}
	g6 = b8
	g7 = cR
	g8 = b7
a9:
	g9 = g6
	eu = g7
	br = cT
	ev = g8
ba:
	lo = m.G1
	if lo == 0 {
		goto bb
	}
	cU = g9
bc:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(A == 9) != 0 {
		goto bd
	}
be:
	mg = m.G1
	if mg == 0 {
		goto bf
	}
	cc = cU
	bG = eu
	bH = ev
bg:
	mj = m.G1
	if cc != 0 {
		goto bh
	}
	hm = 1
bi:
	if hm != 0 {
		goto bj
	}
	hn = cc
bk:
	mo = m.G1
	if mo == 0 {
		goto bl
	}
	hp = hn
	hq = bH
bm:
	eE = hp
	cZ = hq
bn:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(A == 11) != 0 {
		goto bo
	}
bp:
	mr = m.G1
	if mr == 0 {
		goto bq
	}
	c0 = eE
	c1 = bG
	c2 = bq
br:
	mt = m.G1
	if mt == 0 {
		goto bs
	}
	c4 = k
	eH = c0
	c5 = cZ
bt:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(A == 12) != 0 {
		goto bu
	}
bv:
	eI = c4
	eJ = eH
	eK = c5
p:
	my = m.G1
	if my == 0 {
		goto bw
	}
	aZ = eI
	a0 = eJ
	a1 = c1
	a2 = br
	a3 = eK
	a4 = c2
	a5 = aW
	a8 = aJ
	a6 = aX
	a7 = aY
d:
	mD = m.G1
	if mD == 0 {
		goto bx
	}
	ht = r
by:
	h = aZ
	x = a0
	y = as
	ao = a1
	E = a2
	C = a3
	am = a4
	F = ht
	G = e
	H = a5
	I = g
	ai = a8
	J = a6
	K = a7
	L = aB
	N = w
	O = aC
	aj = az
b:
	mE = m.G1
	if mE != 0 {
		goto bz
	}
	c6 = base.B2i32(x&1 == 0)
bA:
	mF = m.G1
	if mF == 0 {
		goto bB
	}
	c7 = c6
	cd = E
bC:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(A == 13) != 0 {
		goto bD
	}
	hv = c7
bE:
	mM = m.G1
	if mM == 0 {
		goto bF
	}
	c8 = hv
	c9 = cd
	da = C
i:
	mQ = m.G1
	if mQ == 0 {
		goto bG
	}
	db = x
	dc = c8
	dd = c9
	ce = da
	de = am
bH:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(A == 14) != 0 {
		goto bI
	}
bJ:
	mY = m.G1
	mZ = m.G1
	if mZ != 0 {
		goto bK
	}
	hF = base.B2i32(ce == 0)
bL:
	if hF != 0 {
		goto bM
	}
	hG = 1
bN:
	if hG != 0 {
		goto bO
	}
bP:
	m2 = m.G1
	if m2 == 0 {
		goto bQ
	}
	hH = de
bR:
	cf = hH
	df = f
j:
	m3 = m.G1
	if m3 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 104
	h6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(i)))
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(i)+24))
	id = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ig = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ih = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ii = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ij = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ik = *(*int32)(unsafe.Add(a, uint32(i)+52))
	il = *(*int32)(unsafe.Add(a, uint32(i)+56))
	im = *(*int32)(unsafe.Add(a, uint32(i)+60))
	ng = *(*int64)(unsafe.Add(a, uint32(i)+64))
	in = *(*int32)(unsafe.Add(a, uint32(i)+72))
	io = *(*int32)(unsafe.Add(a, uint32(i)+76))
	ip = *(*int32)(unsafe.Add(a, uint32(i)+80))
	iq = *(*int32)(unsafe.Add(a, uint32(i)+84))
	ir = *(*int32)(unsafe.Add(a, uint32(i)+88))
	is = *(*int32)(unsafe.Add(a, uint32(i)+92))
	nh = *(*int64)(unsafe.Add(a, uint32(i)+96))
	it = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = h7
	u = it
	v = h8
	bw = h9
	a9 = ia
	dj = ib
	eZ = ic
	bJ = id
	bK = ie
	bL = ig
	e0 = ih
	bx = ii
	ba = ij
	au = ik
	e1 = il
	an = im
	l = ng
	dk = in
	o = io
	aq = ip
	p = ir
	ar = iq
	q = is
	n = nh
	goto D
a:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = ah
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aa
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = al
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 104
	m.StepsLeft = b
	return 0
E:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	A = iA
	goto F
G:
	e2 = m.G0
	e3 = e2 - 48
	m.G0 = e3
	iC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = e2
	bM = iC
	ap = e3
	goto H
I:
	if bM != 0 {
		e9 = dl
		c = bM
		goto M
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if e4 == 0 {
		goto bT
	}
	e6 = e4
bU:
	dm = e6
	goto J
bT:
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	e5 = iE | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(e5)
	e6 = e5
	goto bU
K:
	m.StepsLeft = b - 1
	iG = Fn2467(m, d)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		P = d
		Q = v
		R = bw
		S = dm
		T = bJ
		U = bK
		V = bL
		W = bM
		X = bx
		Y = ba
		Z = au
		aa = an
		ak = l
		ab = dk
		ac = o
		ad = aq
		ae = p
		af = ar
		ag = q
		al = n
		ah = 0
		goto a
	}
	e8 = iG
	goto L
N:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fa + 1
	if bw == 0 {
		goto bV
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if iJ&16 == 0 {
		dr = bw
		ds = bJ
		dt = bK
		du = bL
		dv = bx
		dw = ba
		goto k
	}
	cg = 0
	iK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	iL = base.B2i32(bb <= cg)
	if bb <= cg {
		bg = cg
		bh = dn
		bi = iL
		bj = bx
		bk = ba
		goto c
	}
	aN = cg
	aO = ba
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = dn + 8 + aN<<4
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(fb)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if 2 <= uint32(do-173) {
		goto bY
	}
	fb = aK + 12
	goto bX
k:
	iT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	s = dr
	ci = iT
	cj = ds
	aP = dt
	av = du
	t = dv
	aw = dw
	f = fa
	goto O
bV:
	dr = 0
	ds = bJ
	dt = bK
	du = bL
	dv = bx
	dw = ba
	goto k
c:
	if bg != bb {
		goto bZ
	}
	fg = 0
b0:
	dr = fg
	ds = bh
	dt = bi
	du = bb
	dv = bj
	dw = bk
	goto k
b1:
	bg = bb
	bh = iS
	bi = bz
	bj = bA
	bk = bf
	goto c
bY:
	if do == 176 {
		goto b2
	}
	fc = do
b3:
	bc = fc & 255
	by = bc - 154
	switch by {
	case 0, 1, 2:
		bz = bc
		bA = by
		bf = aO
		goto e
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		bg = aN
		bh = aK
		bi = bc
		bj = by
		bk = aO
		goto c
	case 14:
		goto b4
	default:
	}
	iN = base.B2i32(bc == 118)
	if bc == 118 {
		bz = bc
		bA = by
		bf = aO
		goto e
	}
	bg = aN
	bh = iN
	bi = bc
	bj = by
	bk = aO
	goto c
e:
	dq = aN + 1
	iS = base.B2i32(bb != dq)
	if bb != dq {
		aN = dq
		aO = bf
		goto bW
	}
	goto b1
b4:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	fd = iO & 32
	if fd != 0 {
		bg = aN
		bh = aK
		bi = fd
		bj = by
		bk = aO
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	iP = base.B2i32(bd == 0)
	if bd == 0 {
		bg = aN
		bh = aK
		bi = bd
		bj = iP
		bk = aO
		goto c
	}
	bN = int32(*(*int16)(unsafe.Add(a, uint32(aK)+32)))
	iQ = base.B2i32(bN < 0)
	if bN < 0 {
		bz = bd
		bA = iQ
		bf = aO
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ch = base.B2i32(be == 0)
	if be == 0 {
		bz = bd
		bA = ch
		bf = be
		goto e
	}
	fe = int32(*(*int16)(unsafe.Add(a, uint32(bd)+34)))
	dp = base.B2i32(fe <= bN)
	if fe <= bN {
		bz = dp
		bA = ch
		bf = be
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(be+bN*12)+4)))
	iR = base.B2i32(ff&15 == 0)
	if ff&15 == 0 {
		bg = aN
		bh = iR
		bi = dp
		bj = ch
		bk = be
		goto c
	}
	bz = dp
	bA = ch
	bf = be
	goto e
b2:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	fc = iM
	goto b3
bZ:
	fg = bw
	goto b0
P:
	if ci != 0 {
		h = d
		x = v
		y = s
		ao = ci
		E = cj
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iV = base.B2i32(fh&4160 != 4096)
	if fh&4160 != 4096 {
		h = d
		x = v
		y = s
		ao = iV
		E = cj
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if fi != 0 {
		h = d
		x = v
		y = s
		ao = fi
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	fj = iW & 8
	if fj != 0 {
		h = d
		x = v
		y = s
		ao = fj
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if fk != 0 {
		h = d
		x = v
		y = s
		ao = fk
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if fl != 0 {
		h = d
		x = v
		y = s
		ao = fl
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(bB)))
	iX = base.B2i32(fm != 1)
	if fm != 1 {
		h = d
		x = v
		y = s
		ao = iX
		E = B
		C = bB
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+21)))
	fn = iY & 4
	if fn != 0 {
		h = d
		x = v
		y = s
		ao = fn
		E = B
		C = bB
		am = av
		F = t
		G = aw
		H = au
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+43)))
	iZ = base.B2i32(fo == 1)
	if fo == 1 {
		h = d
		x = v
		y = s
		ao = iZ
		E = B
		C = bB
		am = av
		F = t
		G = aw
		H = bC
		I = an
		ai = l
		J = o
		K = aq
		L = p
		N = ar
		O = q
		aj = n
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ck = bO + 8
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 0 < bP {
		goto b5
	}
b6:
	ft = *(*int32)(unsafe.Add(a, uint32(bC)+60))
	if ft == 0 {
		goto b7
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+16))
	dy = i3 + 12
	fu = -1
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = fu + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ft != i4 {
		dy = dy + 16
		fu = fv
		goto b8
	}
	dz = fv
b9:
	fw = int32(1) << (uint(dz) % 32)
	fx = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if fx != 0 {
		goto ca
	}
	dA = d
cb:
	fy = *(*int32)(unsafe.Add(a, uint32(dA)+92))
	cm = fw
	bl = dA
	aL = fy
	aM = fw & fy
	e = bP
	D = bC
	g = dz
	aA = bO
	w = ck
	goto Q
b5:
	dx = bP
	cl = ck
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	fq = base.B2i32(fp != 168)
	if fp != 168 {
		h = d
		x = v
		y = s
		ao = dx
		E = B
		C = cl
		am = fq
		F = t
		G = bP
		H = bC
		I = an
		ai = l
		J = o
		K = bO
		L = p
		N = ck
		O = q
		aj = n
		goto b
	}
	fr = cl + 16
	fs = dx - 1
	if fs != 0 {
		dx = fs
		cl = fr
		goto cc
	}
	i1 = base.B2i32(B == 0)
	if B == 0 {
		h = d
		x = v
		y = s
		ao = i1
		E = B
		C = fr
		am = fq
		F = t
		G = bP
		H = bC
		I = an
		ai = l
		J = o
		K = bO
		L = p
		N = ck
		O = q
		aj = n
		goto b
	}
	goto b6
b7:
	dz = -32768
	goto b9
ca:
	dA = fx
	goto cb
R:
	if aM != 0 {
		fB = cm
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+92)) = cm | aL
	fz = base.B2i32(g != 1)
	if g != 1 {
		fE = fz
		goto Y
	}
	dB = fz
	goto S
T:
	m.StepsLeft = b - 1
	i7 = Fn2331(m, bl)
	a = m.M
	b = m.StepsLeft
	fA = 1
	i8 = m.G1
	if i8 == fA {
		P = d
		Q = v
		R = s
		S = dB
		T = bl
		U = aL
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ak = l
		ab = f
		ac = o
		ad = aA
		ae = p
		af = w
		ag = q
		al = n
		ah = fA
		goto a
	}
	dC = i7
	goto U
W:
	fC = base.B2i32(g == 1)
	if g == 1 {
		cp = fC
		bD = bl
		goto h
	}
	fD = fC
	goto X
Z:
	fF = g << 4
	jc = *(*int32)(unsafe.Add(a, uint32(d)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+16))
	je = *(*int32)(unsafe.Add(a, uint32(fF+jd)+4))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(je)+9)))
	jf = base.B2i32(fG == 0)
	if fG == 0 {
		cp = jf
		bD = fF
		goto h
	}
	jg = *(*int32)(unsafe.Add(a, uint32(D)))
	jh = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cn = jh
	co = jg
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3261(m, d, g, cn, 0, co)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		P = d
		Q = v
		R = s
		S = cn
		T = co
		U = aL
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ak = l
		ab = f
		ac = o
		ad = aA
		ae = p
		af = w
		ag = q
		al = n
		ah = 2
		goto a
	}
	goto ac
ad:
	cq = cp
	goto ae
af:
	if cq != 0 {
		dO = v
		dP = s
		f3 = cq
		dQ = bD
		dR = aL
		goto av
	}
	jm = *(*int32)(unsafe.Add(a, uint32(w)))
	fH = int32(*(*int16)(unsafe.Add(a, uint32(jm)+32)))
	fI = base.B2i32(0 <= fH)
	if 0 <= fH {
		dS = v
		dT = s
		f6 = fI
		f7 = bD
		f8 = aL
		goto ay
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bQ = base.B2i32(fJ < jn)
	bR = fI
	cr = fJ
	goto ag
ah:
	fK = jo
	goto ai
aj:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(A == 3) != 0 {
		goto cd
	}
	dE = cr
ce:
	js = m.G1
	if js == 0 {
		dF = bQ
		ct = s
		bT = dE
		cu = aL
		goto an
	}
	cs = dE
	goto ak
cd:
	dD = 0
	m.StepsLeft = b - 1
	jq = Fn2482(m, c, 15, dD, dD, dD)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		P = d
		Q = bQ
		R = s
		S = bR
		T = cr
		U = aL
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ak = l
		ab = f
		ac = o
		ad = aA
		ae = p
		af = w
		ag = q
		al = n
		ah = 3
		goto a
	}
	dE = jq
	goto ce
al:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cs + 1
	fL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fM = cs * 20
	bS = fL + fM
	hV = 0
	*(*int64)(unsafe.Add(a, uint32(bS)+1)) = hV
	ju = 15
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(ju)
	*(*int64)(unsafe.Add(a, uint32(bS)+9)) = hV
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = 0
	fN = fL
	fO = fM
	fP = bS
	goto am
ao:
	m.StepsLeft = b - 1
	Fn3046(m, d, f, g, D, 113)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		P = d
		Q = dF
		R = ct
		S = bR
		T = bT
		U = cu
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ak = l
		ab = f
		ac = o
		ad = aA
		ae = p
		af = w
		ag = q
		al = n
		ah = 4
		goto a
	}
	goto ap
aq:
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fQ
	dG = fQ
	goto ar
as:
	bU = 0
	jz = m.G1
	if jz == 2 {
		goto cf
	}
	bn = d
	dH = bU
	cv = 25310855
	bV = ap
	fR = bU
	fS = bU
	dI = bU
cg:
	jL = m.G1
	if jL == 2 {
		goto ch
	}
	dJ = bU
ci:
	jS = m.G1
	if jS == 0 {
		goto cj
	}
	dK = fR
	cw = fS
ck:
	jV = m.G1
	if jV == 0 {
		goto cl
	}
	cx = dK
cm:
	jX = m.G1
	fU = 0
	if base.B2i32(jX == fU)|base.B2i32(dJ == fU) != 0 {
		goto cn
	}
	dL = bV
co:
	j0 = m.G1
	if j0 == 0 {
		goto cp
	}
	cy = cv
	dM = cx
	dN = dI
cq:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(dJ == 1) != 0 {
		goto cr
	}
cs:
	j6 = m.G1
	if j6 == 0 {
		goto ct
	}
l:
	j7 = m.G1
	if j7 == 0 {
		goto cu
	}
q:
	kh = m.G1
	if kh == 1 {
		P = d
		Q = dG
		R = ct
		S = bR
		T = bT
		U = cu
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ak = l
		ab = f
		ac = o
		ad = aA
		ae = p
		af = w
		ag = q
		al = n
		ah = 5
		goto a
	}
	goto at
cf:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 28
	jD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(bm)))
	jF = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	jJ = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	jK = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = jE
	dH = jK
	cv = jF
	bV = jG
	fR = jH
	fS = jI
	dI = jJ
	goto cg
r:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = f1
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = f0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 28
	goto q
ch:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	dJ = jR
	goto ci
cj:
	jT = m.G0
	fT = jT - 16
	m.G0 = fT
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+241)))
	dK = base.B2i32(jU != 2)
	cw = fT
	goto ck
cl:
	if dK != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = bV
	jW = *(*int32)(unsafe.Add(a, uint32(bn)))
	cx = jW
	goto cm
cn:
	m.StepsLeft = b - 1
	jY = Fn2329(m, cx, cv, bV)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		fX = cv
		fY = bV
		fZ = cx
		f0 = dI
		f1 = 0
		goto r
	}
	dL = jY
	goto co
cp:
	j1 = *(*int32)(unsafe.Add(a, uint32(bn)+252))
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(fV)+108))
	cy = j2
	dM = fV
	dN = j1
	goto cq
cr:
	m.StepsLeft = b - 1
	j4 = Fn3045(m, dM, 192, cy, dN, 0, dL, -7)
	a = m.M
	b = m.StepsLeft
	fW = 1
	j5 = m.G1
	if j5 == fW {
		fX = cy
		fY = dL
		fZ = dM
		f0 = dN
		f1 = fW
		goto r
	}
	goto cs
ct:
	if dH == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+252)) = cy
	goto l
cu:
	m.G0 = cw + 16
	goto q
au:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(c)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk)+83)))
	if kl != 0 {
		goto cv
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f2 = km + bT*20
cw:
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = kj
	cf = 1
	df = f
	goto j
cv:
	f2 = 28480904
	goto cw
aw:
	f4 = base.B2i32(e <= 0)
	if e <= 0 {
		cA = dO
		as = dP
		gv = f4
		d1 = dQ
		d2 = dR
		d3 = aM
		gw = t
		d4 = o
		d5 = p
		d6 = q
		goto aB
	}
	f5 = f4
	goto ax
az:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	f9 = base.B2i32(bE != 176)
	bW = 8
	dU = 1
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE != 176 {
		goto cy
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	ga = kp
cz:
	gb = ga & 255
	if gb != 177 {
		goto cA
	}
	gc = ax
cB:
	kr = *(*int32)(unsafe.Add(a, uint32(gc)+20))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	if ks < 2 {
		dV = ax
		goto s
	}
	if bE != 139 {
		goto cC
	}
cD:
	ku = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	gd = ku
cE:
	kv = *(*int32)(unsafe.Add(a, uint32(gd)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(bW+kv)))
	dV = kw
s:
	ge = 68
	kx = *(*int32)(unsafe.Add(a, uint32(bW+aA)))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(kx)+32)))
	if dW < 0 {
		bX = ge
		goto t
	}
	ky = int32(*(*int16)(unsafe.Add(a, uint32(D)+34)))
	if ky <= dW {
		bX = ge
		goto t
	}
	kz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+dW*12)+5)))
	bX = kA
t:
	m.StepsLeft = b - 1
	bF = Fn3179(m, dV)
	a = m.M
	b = m.StepsLeft
	cz = base.I32_extend8_s(bX)
	if cz < 65 {
		goto u
	}
	kB = base.B2i32(bF < 65)
	if bF < 65 {
		goto u
	}
	gf = 67
	if 66 < uint32(bF) {
		goto cF
	}
	gg = 65
cG:
	if 66 < uint32(bX&255) {
		goto cH
	}
	gh = gg
cI:
	dX = kB
	gj = gh
cJ:
	dY = base.B2i32(uint32((gj-65)&255) < 2) | base.B2i32(66 < cz)
	dZ = base.B2i32(e <= dU)
	if dZ == 0 {
		goto cK
	}
	d0 = bW
cL:
	gl = base.B2i32(dY == 0)
	if dY == 0 {
		h = d
		x = dS
		y = dT
		ao = gl
		E = ax
		C = d0
		am = dZ
		F = cz
		G = e
		H = D
		I = g
		ai = l
		J = f9
		K = aA
		L = bE
		N = w
		O = dX
		aj = n
		goto b
	}
	gm = gl
	gn = ax
	gp = d0
	gq = dZ
	gr = cz
	gs = f9
	gt = bE
	gu = dX
	goto aA
cy:
	ga = bE
	goto cz
cA:
	if gb != 139 {
		dV = ax
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	gc = kq
	goto cB
cC:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if kt != 139 {
		gd = ax
		goto cE
	}
	goto cD
u:
	kC = base.B2i32(bF < 65)
	if bF < 65 {
		goto cM
	}
	gi = bF
cN:
	dX = kC
	gj = gi | 64
	goto cJ
cF:
	gg = gf
	goto cG
cH:
	gh = gf
	goto cI
cM:
	gi = bX
	goto cN
cK:
	gk = bW + 16
	if dY != 0 {
		bW = gk
		dU = dU + 1
		goto cx
	}
	d0 = gk
	goto cL
aC:
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gx = base.B2i32(cB == 0)
	if cB == 0 {
		h = d
		x = cA
		y = as
		ao = gx
		E = d1
		C = d2
		am = d3
		F = cB
		G = e
		H = D
		I = g
		ai = l
		J = d4
		K = aA
		L = d5
		N = w
		O = d6
		aj = n
		goto b
	}
	hW = base.I64_extend_i32_u(e)
	gy = gx
	gz = cB
	hX = hW
	aB = base.B2i32(uint32(cA) < 4)
	aC = base.B2i32(e <= 0)
	az = int64(-1) << (uint(hW) % 64)
	goto aD
aF:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(r)+52)))
	cC = base.B2i32(gC < e)
	at = gC
	goto aG
aH:
	if cC != 0 {
		aZ = k
		a0 = aD
		a1 = cC
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a8 = bv
		a6 = aT
		a7 = aU
		goto d
	}
	kG = base.B2i32(62 < uint32(at))
	if 62 < uint32(at) {
		aZ = k
		a0 = aD
		a1 = kG
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a8 = bv
		a6 = aT
		a7 = aU
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if d7 != 0 {
		aZ = k
		a0 = aD
		a1 = d7
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a8 = bv
		a6 = aT
		a7 = aU
		goto d
	}
	if aB != 0 {
		d8 = d7
		goto v
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(r)+50)))
	kH = base.B2i32(e < gD)
	if e < gD {
		aZ = k
		a0 = aD
		a1 = kH
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a8 = bv
		a6 = aT
		a7 = aU
		goto d
	}
	kI = base.B2i32(uint32(at) <= uint32(e))
	if uint32(at) <= uint32(e) {
		d8 = kI
		goto v
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+54)))
	gF = base.B2i32(gE == 0)
	if gE == 0 {
		aZ = k
		a0 = aD
		a1 = gF
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a8 = bv
		a6 = aT
		a7 = aU
		goto d
	}
	d8 = gF
v:
	d9 = d8
	eW = az
	goto aI
aJ:
	if aC != 0 {
		g0 = d9
		er = at
		b7 = aQ
		bq = aR
		aW = aS
		aJ = eW
		aX = aT
		aY = aU
		goto a1
	}
	hY = 0
	gG = 0
	goto aK
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eb == 139 {
		bZ = aE
		cE = ea
		goto m
	}
	if eb == 176 {
		goto cO
	}
	gK = eb
cP:
	ec = gK & 255
	ed = base.B2i32(ec == 177)
	if ec == 177 {
		goto cQ
	}
	if ec != 139 {
		bZ = aE
		cE = ed
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	gL = kM
cR:
	kN = *(*int32)(unsafe.Add(a, uint32(gL)+20))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	if kO < 2 {
		bZ = aE
		cE = ed
		goto m
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if kP == 139 {
		goto cS
	}
	gM = aE
cT:
	kR = *(*int32)(unsafe.Add(a, uint32(gM)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(kR+ay<<4)+8))
	bZ = kS
	cE = ed
m:
	kT = *(*int32)(unsafe.Add(a, uint32(w+ay<<4)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+5)))
	ee = base.B2i32(kU&2 == 0)
	bp = bZ
	aF = kT
	cF = cE
	goto aN
cO:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	gK = kL
	goto cP
cQ:
	gL = aE
	goto cR
cS:
	kQ = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	gM = kQ
	goto cT
aO:
	if ee == 0 {
		goto cU
	}
	if aF != 0 {
		goto cV
	}
	gN = cF
cW:
	cG = aF
	cH = gN
	goto aP
cU:
	b0 = bp
	cJ = cF
	cK = bY
	goto o
cV:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	ef = kW & 2
	if ef != 0 {
		b0 = aF
		cJ = ef
		cK = bY
		goto o
	}
	gN = ef
	goto cW
aQ:
	m.StepsLeft = b - 1
	kY = Fn2514(m, k, bp)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		P = k
		Q = aD
		R = as
		S = cG
		T = bp
		U = aF
		V = cH
		W = c
		X = r
		Y = e
		Z = bY
		aa = g
		ak = aI
		ab = f
		ac = ay
		ad = cD
		ae = aB
		af = w
		ag = aC
		al = az
		ah = 6
		goto a
	}
	cI = kY
	goto aR
aS:
	gO = k0
	goto aT
aV:
	m.StepsLeft = b - 1
	k2 = Fn2514(m, k, b0)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		P = k
		Q = aD
		R = as
		S = b0
		T = bp
		U = aF
		V = cJ
		W = c
		X = r
		Y = e
		Z = cK
		aa = g
		ak = aI
		ab = f
		ac = ay
		ad = cD
		ae = aB
		af = w
		ag = aC
		al = az
		ah = 7
		goto a
	}
	gP = k2
	goto aW
aX:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+32)))
	ei = bp
	ej = aF
	ek = eg
	aV = 0
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(eh+aV<<1))))
	if k5 != k6 {
		en = ei
		eo = ej
		ep = ek
		goto w
	}
	if b1 == 0 {
		b4 = ei
		b5 = ej
		b6 = ek
		goto x
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+aV<<2)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = k8
	b3 = k9
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if el == em {
		goto cZ
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[25]))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[25]))))
	if gR != la {
		en = b2
		eo = b3
		ep = gR
		goto w
	}
c0:
	gS = 1
	b2 = b2 + gS
	b3 = b3 + gS
	goto cY
f:
	gU = cM
	gV = cN
	gW = cO
	gX = cP
	eY = di
	gY = cQ
	gZ = eh
	goto aY
x:
	lc = base.B2i32(e == aV)
	if e == aV {
		cM = lc
		cN = b4
		cO = b5
		cP = b6
		di = aI
		cQ = ay
		goto f
	}
	eX = int64(1) << (uint(base.I64_extend_i32_u(aV)) % 64)
	ld = base.B2i32(eX&aI != 0)
	if eX&aI != 0 {
		cM = ld
		cN = b4
		cO = b5
		cP = b6
		di = aI
		cQ = ay
		goto f
	}
	if a9 != 0 {
		goto c1
	}
c2:
	hZ = aI | eX
	cL = ay + 1
	gT = base.B2i32(cL != e)
	if cL != e {
		gH = gT
		gI = b4
		gJ = b5
		ea = b6
		bY = b1
		aI = hZ
		ay = cL
		cD = eh
		goto aL
	}
	cM = gT
	cN = b4
	cO = b5
	cP = b6
	di = hZ
	cQ = cL
	goto f
c3:
	cM = lb
	cN = en
	cO = eo
	cP = ep
	di = aI
	cQ = ay
	goto f
w:
	eq = aV + 1
	lb = base.B2i32(eq != e)
	if eq != e {
		ei = en
		ej = eo
		ek = ep
		aV = eq
		goto cX
	}
	goto c3
cZ:
	if el != 0 {
		goto c0
	}
	b4 = b2
	b5 = b3
	b6 = em
	goto x
c1:
	*(*int32)(unsafe.Add(a, uint32(ay<<2+a9))) = aV
	goto c2
aZ:
	h0 = eY
	goto a0
a2:
	g1 = base.B2i32(aJ != -1)
	if aJ != -1 {
		aZ = k
		a0 = aD
		a1 = g1
		a2 = er
		a3 = b7
		a4 = bq
		a5 = aW
		a8 = aJ
		a6 = aX
		a7 = aY
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b8 = base.B2i32(g2 < lg)
	cR = g1
	cS = g2
	goto a3
a4:
	g3 = lh
	goto a5
a6:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(A == 8) != 0 {
		goto c4
	}
	et = cS
c5:
	ll = m.G1
	if ll == 0 {
		g9 = b8
		eu = cR
		br = et
		ev = b7
		goto ba
	}
	cT = et
	goto a7
c4:
	es = 0
	m.StepsLeft = b - 1
	lj = Fn2482(m, c, 15, es, es, es)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		P = k
		Q = b8
		R = as
		S = cR
		T = cS
		U = b7
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ak = aJ
		ab = f
		ac = aX
		ad = aY
		ae = aB
		af = w
		ag = aC
		al = az
		ah = 8
		goto a
	}
	et = lj
	goto c5
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cT + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g5 = cT * 20
	b9 = g4 + g5
	h1 = 0
	*(*int64)(unsafe.Add(a, uint32(b9)+1)) = h1
	ln = 15
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ln)
	*(*int64)(unsafe.Add(a, uint32(b9)+9)) = h1
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = 0
	g6 = g4
	g7 = g5
	g8 = b9
	goto a9
bb:
	lp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = lp
	cU = ap + 16
	goto bc
bd:
	ca = 0
	lr = m.G1
	if lr == 2 {
		goto c6
	}
	bt = k
	ew = ca
	cV = 25310824
	cb = cU
	ha = ca
	hb = ca
	ex = ca
c7:
	lD = m.G1
	if lD == 2 {
		goto c8
	}
	ey = ca
c9:
	lK = m.G1
	if lK == 0 {
		goto da
	}
	ez = ha
	cW = hb
db:
	lN = m.G1
	if lN == 0 {
		goto dc
	}
	cX = ez
dd:
	lP = m.G1
	hd = 0
	if base.B2i32(lP == hd)|base.B2i32(ey == hd) != 0 {
		goto de
	}
	eA = cb
df:
	lS = m.G1
	if lS == 0 {
		goto dg
	}
	cY = cV
	eB = cX
	eC = ex
dh:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(ey == 1) != 0 {
		goto di
	}
dj:
	lY = m.G1
	if lY == 0 {
		goto dk
	}
n:
	lZ = m.G1
	if lZ == 0 {
		goto dl
	}
y:
	mf = m.G1
	if mf == 1 {
		P = k
		Q = cU
		R = as
		S = eu
		T = br
		U = ev
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ak = aJ
		ab = f
		ac = aX
		ad = aY
		ae = aB
		af = w
		ag = aC
		al = az
		ah = 9
		goto a
	}
	goto be
c6:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 28
	lv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(bs)))
	lx = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	lB = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	lC = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = lw
	ew = lC
	cV = lx
	cb = ly
	ha = lz
	hb = lA
	ex = lB
	goto c7
z:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = hk
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = hh
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = hi
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = hj
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 28
	goto y
c8:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	ey = lJ
	goto c9
da:
	lL = m.G0
	hc = lL - 16
	m.G0 = hc
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+241)))
	ez = base.B2i32(lM != 2)
	cW = hc
	goto db
dc:
	if ez != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = cb
	lO = *(*int32)(unsafe.Add(a, uint32(bt)))
	cX = lO
	goto dd
de:
	m.StepsLeft = b - 1
	lQ = Fn2329(m, cX, cV, cb)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		hg = cV
		hh = cb
		hi = cX
		hj = ex
		hk = 0
		goto z
	}
	eA = lQ
	goto df
dg:
	lT = *(*int32)(unsafe.Add(a, uint32(bt)+252))
	he = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(he)+108))
	cY = lU
	eB = he
	eC = lT
	goto dh
di:
	m.StepsLeft = b - 1
	lW = Fn3045(m, eB, 192, cY, eC, 0, eA, -7)
	a = m.M
	b = m.StepsLeft
	hf = 1
	lX = m.G1
	if lX == hf {
		hg = cY
		hh = eA
		hi = eB
		hj = eC
		hk = hf
		goto z
	}
	goto dj
dk:
	if ew == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+252)) = cY
	goto n
dl:
	m.G0 = cW + 16
	goto y
bf:
	mh = *(*int32)(unsafe.Add(a, uint32(r)+44))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cc = base.B2i32(hl < mi)
	bG = mh
	bH = hl
	goto bg
bh:
	hm = mj
	goto bi
bj:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(A == 10) != 0 {
		goto dm
	}
	eD = cc
dn:
	mn = m.G1
	if mn == 0 {
		eE = eD
		cZ = bH
		goto bn
	}
	hn = eD
	goto bk
dm:
	m.StepsLeft = b - 1
	ml = Fn2482(m, c, 113, f, bG, g)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		P = k
		Q = cc
		R = as
		S = bG
		T = br
		U = bH
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ak = aJ
		ab = f
		ac = aX
		ad = aY
		ae = aB
		af = w
		ag = aC
		al = az
		ah = 10
		goto a
	}
	eD = ml
	goto dn
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bH + 1
	ho = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bI = ho + bH*20
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bI))) = 113
	hp = ho
	hq = bI
	goto bm
bo:
	m.StepsLeft = b - 1
	Fn3186(m, k, r)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		P = k
		Q = eE
		R = as
		S = bG
		T = br
		U = cZ
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ak = aJ
		ab = f
		ac = aX
		ad = aY
		ae = aB
		af = w
		ag = aC
		al = az
		ah = 11
		goto a
	}
	goto bp
bq:
	hr = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	c0 = base.B2i32(as == 0)
	c1 = ms
	c2 = hr
	goto br
bs:
	if c0 != 0 {
		eI = k
		eJ = c0
		eK = cZ
		goto p
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)+48))
	eG = 1
	c3 = eF + eG
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = c3
	*(*int32)(unsafe.Add(a, uint32(as))) = c3
	mu = base.B2i32(e != eG)
	if e != eG {
		eI = mu
		eJ = eF
		eK = c3
		goto p
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	c4 = mv
	eH = eF
	c5 = c3
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3299(m, c, f, c5, c4)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		P = c4
		Q = eH
		R = as
		S = c1
		T = br
		U = c5
		V = c2
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ak = aJ
		ab = f
		ac = aX
		ad = aY
		ae = aB
		af = w
		ag = aC
		al = az
		ah = 12
		goto a
	}
	goto bv
bw:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mA = *(*int32)(unsafe.Add(a, uint32(c)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA)+83)))
	if mB != 0 {
		goto do
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hs = mC + br*20
dp:
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = mz
	cf = c1 + 3
	df = f
	goto j
do:
	hs = 28480904
	goto dp
bx:
	eL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eL != 0 {
		k = aZ
		aD = a0
		gA = a1
		gB = a2
		aQ = a3
		aR = a4
		r = eL
		aS = a5
		bv = a8
		aT = a6
		aU = a7
		goto aE
	}
	ht = eL
	goto by
bz:
	c6 = ao
	goto bA
bB:
	if c6 != 0 {
		c8 = c6
		c9 = E
		da = C
		goto i
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	hu = mG & 16
	if hu != 0 {
		c8 = hu
		c9 = E
		da = C
		goto i
	}
	mH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = 1432
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 1433
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = h
	mI = 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+40)) = uint16(mI)
	c7 = ap + 20
	cd = mH
	goto bC
bD:
	m.StepsLeft = b - 1
	mK = Fn2466(m, c7, u)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		P = h
		Q = x
		R = y
		S = c7
		T = cd
		U = C
		V = am
		W = c
		X = F
		Y = G
		Z = H
		aa = I
		ak = ai
		ab = f
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		al = aj
		ah = 13
		goto a
	}
	hv = mK
	goto bE
bF:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+40)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cd
	if hw != 0 {
		goto dq
	}
dr:
	mP = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = mP - 1
	cf = 5
	df = -1
	goto j
dq:
	mN = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(mN)))
	mO = base.B2i32(2 < hx)
	if 2 < hx {
		c8 = mO
		c9 = cd
		da = hw
		goto i
	}
	goto dr
bG:
	hy = x & 2
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if 4 <= uint32(x) {
		goto ds
	}
	if y == 0 {
		goto dt
	}
	mS = *(*int32)(unsafe.Add(a, uint32(h)+48))
	eM = mS + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	eN = eM
A:
	eO = int32(uint32(hy) >> 1)
	hA = 0
	hB = base.B2i32(hy == hA)
	if hB == hA {
		eQ = hB
		eR = eO
		goto B
	}
	eP = 0
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	mT = base.B2i32(hC&16 == eP)
	if hC&16 == eP {
		eQ = mT
		eR = eP
		goto B
	}
	mU = *(*int32)(unsafe.Add(a, uint32(u)+20))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU)+4)))
	hD = mV & 32
	if hD != 0 {
		goto du
	}
	hE = eO
dv:
	eQ = hD
	eR = hE
B:
	db = eQ
	dc = mR
	dd = eR
	ce = eN
	de = eO
	goto bH
ds:
	hz = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(hz)
	eN = hz
	goto A
dt:
	eN = 0
	goto A
du:
	hE = 1
	goto dv
bI:
	m.StepsLeft = b - 1
	Fn3300(m, h, u, f, dd)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		P = h
		Q = db
		R = y
		S = dc
		T = dd
		U = ce
		V = de
		W = c
		X = F
		Y = G
		Z = H
		aa = I
		ak = ai
		ab = f
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		al = aj
		ah = 14
		goto a
	}
	goto bJ
bK:
	hF = db
	goto bL
bM:
	hG = mY
	goto bN
bO:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(A == 15) != 0 {
		goto dw
	}
dx:
	goto bP
dw:
	m.StepsLeft = b - 1
	Fn3299(m, c, f, ce, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		P = h
		Q = db
		R = y
		S = dc
		T = dd
		U = ce
		V = de
		W = c
		X = F
		Y = G
		Z = H
		aa = I
		ak = ai
		ab = f
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		al = aj
		ah = 15
		goto a
	}
	goto dx
bQ:
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(dc)
	hH = 2
	goto bR
bS:
	if a9 == 0 {
		goto g
	}
	if 4294967293 < uint32(cf-5) {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if hI == 176 {
		goto dy
	}
	hJ = hI
dz:
	hK = hJ & 255
	if hK != 177 {
		goto dA
	}
	hL = dg
dB:
	m6 = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	hM = *(*int32)(unsafe.Add(a, uint32(m6)))
	if hM <= 0 {
		goto g
	}
	dh = hM
dC:
	hN = dh & 7
	hO = 0
	if 8 <= uint32(dh) {
		goto dD
	}
	eT = hO
dE:
	hR = hN
	eU = eT
	eV = a9 + eT<<2
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = eU
	hS = 1
	hT = hR - hS
	if hT != 0 {
		hR = hT
		eU = eU + hS
		eV = eV + 4
		goto dF
	}
g:
	*(*int32)(unsafe.Add(a, uint32(dj))) = df
	m.G0 = ap + 48
	m.StepsLeft = b
	return cf
dy:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+2)))
	hJ = m4
	goto dz
dA:
	if hK != 139 {
		dh = 1
		goto dC
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(dg)+20))
	hL = m5
	goto dB
dD:
	aG = hO
	aH = a9
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH+28))) = aG + 7
	*(*int32)(unsafe.Add(a, uint32(aH+24))) = aG + 6
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = aG + 5
	hP = 4
	*(*int32)(unsafe.Add(a, uint32(aH+16))) = aG + hP
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = aG + 3
	hQ = 8
	*(*int32)(unsafe.Add(a, uint32(aH+hQ))) = aG + 2
	*(*int32)(unsafe.Add(a, uint32(aH+hP))) = aG + 1
	eS = aG + hQ
	if eS != dh&2147483640 {
		aG = eS
		aH = aH + 32
		goto dG
	}
	if hN == 0 {
		goto g
	}
	eT = eS
	goto dE
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, i6, i7, i8, i9, ja, e, jb, jc, jd, je, jf, jg, jh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, at, au, ay int32
	var az, fE, dG, fF, bI, fG, fH, a5, a6, a7, a8, a9, ba, cp, bJ, bb int32
	var bc, bd, be, jx, jy, jz, jA, jB, jC, jD, bf, jE, fI, cq, jF, dH int32
	var aA, aB, jG, dI, fJ, fK, av, aP, bK, jH, fL, jI, fM, jJ, jK, dJ int32
	var jL, dK, jM, jN, fN, jO, fO, aC, jP, jQ, fP, cr, dL, fQ, cs, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, h, f5, ao int32
	var ap, ct, dM, d, cu, c, aq, ar, I, cv, R, aD, dN, aE, V, S int32
	var aF, W, X, Y, jR, f6, f7, f8, dO, bg, N, jS, jT, dP, f9, bL int32
	var ga, jU, jV, gb, dQ, gc, bM, gd, ge, dR, gf, bN, bO, cw, jW, jX int32
	var gg, bh, dS, gh, gi, gj, gk, jY, jZ, bi, aG, bj, j0, dT, dU, dV int32
	var gl, gm, J, gn, aQ, gp, gq, gr, j1, gs, gt, bP, bQ, bk, j2, gu int32
	var dW, gv, j3, bR, cx, cy, gw, gx, j4, j5, cz, j6, cA, j7, gy, cB int32
	var j8, dX, bl, gz, gA, gB, gC, dY, gD, gE, gF, dZ, gG, gH, j9, bS int32
	var gI, gJ, aH, bm, cC, bn, ka, gK, kb, kc, kd, d0, ke, d1, kf, kg int32
	var kh, gL, bo, ki, gM, gN, cD, cE, cF, cG, kj, cH, bp, bq, bT, br int32
	var kk, cI, kl, gO, km, kn, ko, kp, kq, cJ, kr, ks, kt, ku, d2, d3 int32
	var bU, gP, kv, kw, kx, ky, kz, kA, kB, gQ, kC, kD, d4, d5, kE, gR int32
	var kF, kG, gS, kH, kI, kJ, kK, kL, kM, kN, cK, kO, kP, kQ, gT, kR int32
	var bV, kS, d6, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, K, bW, g4 int32
	var g5, g6, kT, g7, g8, d7, g9, ha, hb, d8, d9, hc, hd, kU, kV, he int32
	var hf, hg, hh, ea, eb, cL, bX, as, bY, kW, hi, hj, hk, hl, ec, cM int32
	var kX, kY, ed, bZ, cN, ee, ef, hm, kZ, hn, eg, eh, ei, ej, ek, ho int32
	var el, cO, em, en, cP, hp, hq, hr, hs, eo, ht, k0, k1, k2, k3, cQ int32
	var k4, cR, k5, hu, cS, k6, ep, bs, hv, hw, hx, hy, eq, hz, hA, hB int32
	var er, hC, hD, k7, b0, hE, cT, es, hF, k8, et, eu, hG, hH, ev, hI int32
	var k9, hJ, hK, hL, hM, la, ew, ex, ey, ez, aR, b1, aS, lb, hN, lc int32
	var ld, le, lf, lg, cU, lh, li, lj, lk, eA, eB, b2, hO, ll, lm, ln int32
	var lo, lp, lq, lr, hP, ls, lt, eC, eD, lu, hQ, lv, lw, hR, lx, ly int32
	var lz, lA, lB, lC, lD, cV, lE, lF, lG, hS, lH, aI, lI, eE, lJ, lK int32
	var hT, aT, aU, cW, lL, lM, cX, lN, lO, eF, cY, hU, lP, cZ, c0, c1 int32
	var lQ, lR, lS, c2, lT, lU, lV, hV, hW, eG, eH, eI, lW, eJ, bt, bu int32
	var lX, lY, c3, lZ, c4, l4, l5, hX, l6, hY, eK, c5, eL, aJ, eM, b3 int32
	var b4, l7, eN, hZ, h0, h1, eO, h2, l8, h3, eP, h4, c6, c7, c8, c9 int32
	var da, db, dc, dd, l9, eQ, h5, h6, h7, eR, aK, aV, aW, aX, bv, bw int32
	var bx, ma, mb, h8, h9, mc, ia, ib, eS, md, de, me, mf, mg, df, mh int32
	var mi, ic, id, mj, mk, eT, ml, dg, ie, dh, eU, mm, mn, mo, ig, di int32
	var mp, b5, mq, ih, eV, ii, ij, aY, aL, mr, ik, dj, il, im, in, io int32
	var ms, ip, iq, Z, aa, ir, b6, g, ab, L, T, ac, ad, ae, aw, af int32
	var ag, ah, U, ai, aj, ak, al, am, mt, mu, is, it, dk, by, aZ, mv int32
	var mw, dl, mx, my, dm, mz, mA, mB, eW, mC, mD, mE, mF, mG, iu, iv int32
	var iw, eX, mH, mI, dn, mJ, mK, ix, eY, mL, eZ, do, mM, iy, iz, a0 int32
	var iA, dp, mN, mO, mP, dq, aM, mQ, mR, dr, mS, mT, mU, e0, mV, mW int32
	var mX, mY, mZ, iB, iC, iD, ds, m0, m1, b7, m2, m3, m4, iE, iF, e1 int32
	var e2, e3, m5, iG, m6, iH, iI, iJ, iK, a1, iL, ax, bz, m7, iM, dt int32
	var O, m8, du, m9, na, nb, iN, nc, iO, iP, iQ, dv, nd, ne, nf, e4 int32
	var ng, nh, dw, ni, nj, dx, nk, nl, nm, e5, nn, no, np, nq, nr, iR int32
	var iS, iT, e6, ns, nt, dy, nu, nv, a2, a3, nw, iU, e7, e8, e9, nx int32
	var fa, fb, fc, fd, fe, ff, fg, fh, bA, fi, fj, fk, fl, fm, fn, fo int32
	var fp, dz, fq, fr, fs, ft, fu, ny, iV, nz, iW, fv, bB, bC, bD, b8 int32
	var b9, Q, ca, bE, P, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, nA, fw, nB, dA, nC, nD, nE, nF, nG, nH, iX, iY, fx, nI int32
	var nJ, nK, fy, nL, nM, dB, nN, nO, dC, nP, nQ, nR, fz, nS, nT, nU int32
	var nV, nW, iZ, i0, i1, i2, nX, nY, fA, nZ, n0, n1, i3, fB, n2, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, n3, n4, n5, n6, n7, n8, f, n9, oa, ob int32
	var oc, fC, i4, a4, dD, bF, aN, dE, bG, aO, dF, bH, an, fD, i5, co int64
	var G int64
	_, _, _, _, _, _, _, _ = mD, mF, mW, mY, no, nq, nT, nV
	H = 0
	i6 = m.G1
	if i6 == 2 {
		goto D
	}
	at = l0
	au = l1
	ay = l2
	az = l3
	fE = H
	dG = H
	fF = H
	bI = H
	fG = H
	fH = H
	a5 = H
	a6 = H
	a7 = H
	a8 = H
	fC = 0
	a9 = H
	ba = H
	cp = H
	bJ = H
	bb = H
	bc = H
	bd = H
	be = H
E:
	jx = m.G1
	if jx == 2 {
		goto F
	}
	bf = H
G:
	jE = m.G1
	if jE == 0 {
		goto H
	}
	dH = fE
	aA = fF
	aB = fG
I:
	jG = m.G1
	if jG == 0 {
		goto J
	}
	av = dH
	aP = dG
	bK = fH
	a4 = fC
K:
	jH = m.G1
	if bK != 0 {
		goto L
	}
	fL = 1
M:
	if fL != 0 {
		goto N
	}
	dK = bK
O:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(bf == 1) != 0 {
		goto P
	}
	fO = dK
Q:
	aC = fO
R:
	jP = m.G1
	if jP == 0 {
		goto S
	}
	fU = au
	fV = av
	fW = aP
	fX = bI
	fY = a5
	fZ = a7
	f0 = cp
	f1 = bJ
	f2 = bc
	f3 = bd
	f4 = be
T:
	h = at
	f5 = fU
	ao = ay
	ap = az
	ct = fV
	dM = fW
	d = aA
	cu = fX
	c = aB
	aq = aC
	ar = bf
	I = fY
	cv = a6
	R = fZ
	aD = a8
	dD = a4
	dN = a9
	aE = ba
	V = f0
	S = f1
	aF = bb
	W = f2
	X = f3
	Y = f4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = m.G1
	if jR == 0 {
		goto V
	}
	dO = f5
	bg = dM
	N = dN
W:
	jS = m.G1
	if jS == 0 {
		goto X
	}
	gl = dO
	gm = ct
	J = bg
	gn = cu
Y:
	aQ = gl
	gp = gm
	gq = gn
	gr = cv
	bF = dD
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = m.G1
	if j1 == 0 {
		goto aa
	}
	bP = gp
	bQ = gq
	bk = gr
ab:
	j2 = m.G1
	if j2 == 0 {
		goto ac
	}
	aH = aQ
	bm = bP
	cC = bQ
	bn = bk
	aN = bF
ad:
	ka = m.G1
	if bm != 0 {
		goto ae
	}
	gK = 1
af:
	if gK != 0 {
		goto ag
	}
	d1 = cC
ah:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(ar == 3) != 0 {
		goto ai
	}
	gL = d1
aj:
	bo = gL
ak:
	ki = m.G1
	if ki == 0 {
		goto al
	}
	cD = aH
	cE = bm
	cF = bo
	cG = bn
	dE = aN
l:
	kj = m.G1
	if kj == 0 {
		goto am
	}
	cH = cD
	bp = cE
	bq = J
	bT = cF
	br = cG
	bG = dE
j:
	kk = m.G1
	if kk == 0 {
		goto an
	}
	cI = cH
ao:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(ar == 4) != 0 {
		goto ap
	}
	bV = bT
aq:
	kS = m.G1
	if kS == 0 {
		goto ar
	}
	gV = cI
as:
	gW = gV
	gX = bp
	gY = bq
	gZ = bV
	g0 = br
	aO = bG
at:
	g1 = gW
	g2 = gX
	g3 = gY
	K = gZ
	bW = g0
	g4 = aD
	g5 = aE
	g6 = aF
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = m.G1
	if kT == 0 {
		goto av
	}
	ea = g1
	eb = g2
	cL = g3
	bX = g4
	as = g5
	bY = g6
aw:
	kW = m.G1
	if kW == 0 {
		goto ax
	}
	ex = ea
	ey = eb
	ez = cL
	aR = bW
	b1 = bX
	aS = bY
ay:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(ar == 5) != 0 {
		goto az
	}
	aI = K
aA:
	lI = m.G1
	if lI == 0 {
		goto aB
	}
	aT = ex
	aU = ey
	cW = ez
aC:
	lL = m.G1
	if lL == 0 {
		goto aD
	}
	cX = cW
aE:
	lN = m.G1
	if lN == 0 {
		goto aF
	}
	cZ = aT
	c0 = cX
	c1 = b1
aG:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(ar == 6) != 0 {
		goto aH
	}
	c2 = cZ
aI:
	lT = m.G1
	if lT == 0 {
		goto aJ
	}
	hW = c2
aK:
	eG = hW
	eH = c0
	eI = c1
m:
	lW = m.G1
	if lW == 0 {
		goto aL
	}
aM:
	eJ = eG
	bt = eH
	bu = eI
n:
	lX = m.G1
	if lX == 0 {
		goto aN
	}
	c3 = eJ
aO:
	lZ = m.G1
	if lZ == 0 {
		goto aP
	}
	c4 = c3
aQ:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(ar == 7) != 0 {
		goto aR
	}
aS:
	hX = c4
aT:
	l6 = m.G1
	if l6 == 0 {
		goto aU
	}
	eK = hX
	c5 = aU
	eL = bt
	aJ = aI
	eM = aR
	b3 = bu
	b4 = aS
o:
	l7 = m.G1
	if l7 == 0 {
		goto aV
	}
	c6 = eK
	c7 = c5
	c8 = eL
	c9 = aJ
	da = eM
	db = b3
	dF = aO
	dc = as
	dd = b4
k:
	l9 = m.G1
	if l9 == 0 {
		goto aW
	}
	h5 = c8
	h6 = c9
	h7 = da
aX:
	eR = c6
	aK = c7
	aV = h5
	aW = h6
	aX = h7
	bv = db
	bH = dF
	bw = dc
	bx = dd
p:
	ma = m.G1
	if ma == 0 {
		goto aY
	}
	eS = eR
aZ:
	md = m.G1
	if md == 0 {
		goto a0
	}
	de = eS
a1:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(ar == 8) != 0 {
		goto a2
	}
	df = de
a3:
	mh = m.G1
	if mh == 0 {
		goto a4
	}
	dh = df
	eU = aK
a5:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(ar == 9) != 0 {
		goto a6
	}
a7:
	mo = m.G1
	if mo == 0 {
		goto a8
	}
	ii = dh
	ij = eU
a9:
	aY = ii
	aL = ij
b:
	mr = m.G1
	if mr == 0 {
		goto ba
	}
	im = aY
	in = I
	io = R
bb:
	ms = m.G1
	if ms != 0 {
		goto bc
	}
	ip = S
bd:
	iq = im
	Z = ao
	aa = ap
	ir = aL
	b6 = aV
	g = d
	ab = aW
	L = c
	T = aq
	ac = ar
	ad = in
	ae = aX
	aw = ip
	af = bv
	an = bH
	ag = N
	ah = bw
	U = V
	ai = S
	aj = bx
	ak = W
	al = X
	am = Y
be:
	mt = m.G1
	if mt == 0 {
		goto bf
	}
	dk = h
	by = iq
	aZ = ir
bg:
	mv = m.G1
	if mv == 0 {
		goto bh
	}
	dl = dk
bi:
	mx = m.G1
	if mx == 0 {
		goto bj
	}
	dm = dl
bk:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(ac == 10) != 0 {
		goto bl
	}
	eW = b6
bm:
	mC = m.G1
	if mC == 0 {
		goto bn
	}
	iv = dm
bo:
	iw = iv
	eX = eW
bp:
	mH = m.G1
	if mH == 0 {
		goto bq
	}
	dn = iw
br:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(ac == 11) != 0 {
		goto bs
	}
bt:
	ix = dn
	eY = eX
bu:
	mL = m.G1
	if mL == 0 {
		goto bv
	}
	do = ix
bw:
	mM = m.G1
	if do != 0 {
		goto bx
	}
	iy = 1
by:
	if iy != 0 {
		goto bz
	}
	iF = do
	e1 = by
	e2 = aZ
	e3 = eY
bA:
	m5 = m.G1
	if m5 == 0 {
		goto bB
	}
	iI = iF
	iJ = e1
bC:
	iK = iI
	a1 = iJ
	iL = e2
	ax = e3
	bz = aw
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = m.G1
	if m7 == 0 {
		goto bE
	}
	dt = iK
	O = iL
bF:
	m8 = m.G1
	if m8 == 0 {
		goto bG
	}
	du = dt
bH:
	m9 = m.G1
	if m9 == 0 {
		goto bI
	}
	dv = du
bJ:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(ac == 14) != 0 {
		goto bK
	}
bL:
	nf = m.G1
	if nf == 0 {
		a2 = dv
		a3 = ax
		goto d
	}
	e4 = dv
q:
	ng = m.G1
	if ng == 0 {
		goto bM
	}
	dw = e4
bN:
	ni = m.G1
	if ni == 0 {
		goto bO
	}
	dx = dw
bP:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(ac == 15) != 0 {
		goto bQ
	}
	e5 = ax
bR:
	nn = m.G1
	if nn == 0 {
		goto bS
	}
	iS = dx
bT:
	iT = iS
	e6 = e5
bU:
	ns = m.G1
	if ns == 0 {
		goto bV
	}
	dy = iT
bW:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(ac == 16) != 0 {
		goto bX
	}
bY:
	a2 = dy
	a3 = e6
d:
	nw = m.G1
	if nw == 0 {
		goto bZ
	}
	e8 = a1
	e9 = bz
b0:
	nx = m.G1
	if nx == 0 {
		fv = a2
		bB = e8
		bC = Z
		bD = aa
		b8 = O
		b9 = a3
		Q = g
		ca = ab
		bE = L
		P = T
		cb = ac
		cc = ad
		cd = ae
		ce = e9
		cf = af
		co = an
		cg = ag
		ch = ah
		ci = U
		cj = ai
		ck = aj
		cl = ak
		cm = al
		cn = am
		goto r
	}
	fa = a2
	fb = e8
	fc = Z
	fd = aa
	fe = O
	ff = a3
	fg = g
	fh = ab
	bA = L
	fi = T
	fj = ac
	fk = ad
	fl = ae
	fm = e9
	fn = af
	fD = an
	fo = ag
	fp = ah
	dz = U
	fq = ai
	fr = aj
	fs = ak
	ft = al
	fu = am
s:
	ny = m.G1
	if ny == 0 {
		goto b1
	}
	iW = fa
b2:
	fv = iW
	bB = fb
	bC = fc
	bD = fd
	b8 = fe
	b9 = ff
	Q = fg
	ca = fh
	bE = bA
	P = fi
	cb = fj
	cc = fk
	cd = fl
	ce = fm
	cf = fn
	co = fD
	cg = fo
	ch = fp
	ci = dz
	cj = fq
	ck = fr
	cl = fs
	cm = ft
	cn = fu
r:
	nA = m.G1
	if nA != 0 {
		goto b3
	}
	fw = base.B2i32(P == 0)
b4:
	nB = m.G1
	if nB == 0 {
		goto b5
	}
	dA = fw
b6:
	nC = m.G1
	if nC == 0 {
		goto b7
	}
	fx = dA
b8:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(cb == 17) != 0 {
		goto b9
	}
ca:
	nK = m.G1
	if nK == 0 {
		goto c
	}
	fy = fx
t:
	nL = m.G1
	if nL == 0 {
		goto cb
	}
	dB = fy
cc:
	nN = m.G1
	if nN == 0 {
		goto cd
	}
	dC = dB
ce:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(cb == 18) != 0 {
		goto cf
	}
	fz = bB
cg:
	nS = m.G1
	if nS == 0 {
		goto ch
	}
	i0 = dC
ci:
	i1 = i0
	i2 = fz
cj:
	nX = m.G1
	if nX == 0 {
		goto ck
	}
	fA = i1
cl:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(cb == 19) != 0 {
		goto cm
	}
c:
	n1 = m.G1
	if n1 == 0 {
		goto cn
	}
co:
	fB = bE
u:
	n2 = m.G1
	if n2 == 0 {
		goto cp
	}
cq:
	m.StepsLeft = b
	return
D:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 96
	ja = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(e)))
	jc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	je = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ji = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	jk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	jl = *(*int32)(unsafe.Add(a, uint32(e)+44))
	jm = *(*int32)(unsafe.Add(a, uint32(e)+48))
	jn = *(*int32)(unsafe.Add(a, uint32(e)+52))
	oc = *(*int64)(unsafe.Add(a, uint32(e)+56))
	jo = *(*int32)(unsafe.Add(a, uint32(e)+64))
	jp = *(*int32)(unsafe.Add(a, uint32(e)+68))
	jq = *(*int32)(unsafe.Add(a, uint32(e)+72))
	jr = *(*int32)(unsafe.Add(a, uint32(e)+76))
	js = *(*int32)(unsafe.Add(a, uint32(e)+80))
	jt = *(*int32)(unsafe.Add(a, uint32(e)+84))
	ju = *(*int32)(unsafe.Add(a, uint32(e)+88))
	jv = *(*int32)(unsafe.Add(a, uint32(e)+92))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = jb
	au = jw
	ay = jc
	az = jd
	fE = je
	dG = jf
	fF = jg
	bI = ji
	fG = jh
	fH = jj
	a5 = jk
	a6 = jl
	a7 = jm
	a8 = jn
	fC = oc
	a9 = jo
	ba = jp
	cp = jq
	bJ = jr
	bb = js
	bc = jt
	bd = ju
	be = jv
	goto E
a:
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = F
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 4
	n8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = E
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 96
	m.StepsLeft = b
	return
F:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	bf = jD
	goto G
H:
	fI = m.G0
	cq = fI - 48
	m.G0 = cq
	jF = *(*int32)(unsafe.Add(a, uint32(at)))
	i4 = 0
	*(*int64)(unsafe.Add(a, uint32(cq)+32)) = i4
	*(*int64)(unsafe.Add(a, uint32(cq)+24)) = i4
	dH = fI
	aA = jF
	aB = cq
	goto I
J:
	if au != 0 {
		fJ = *(*int32)(unsafe.Add(a, uint32(au)))
		fK = fJ * 12
		av = fJ
		aP = fK
		bK = base.B2i32(aA == 0)
		a4 = base.I64_extend_i32_u(fK)
		goto K
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(dI)
	fa = at
	fb = au
	fc = ay
	fd = az
	fe = dH
	ff = dG
	fg = aA
	fh = bI
	bA = aB
	fi = dI
	fj = bf
	fk = a5
	fl = a6
	fm = a7
	fn = a8
	fD = fC
	fo = a9
	fp = ba
	dz = at + 40
	fq = bJ
	fr = bb
	fs = bc
	ft = bd
	fu = be
	goto s
L:
	fL = jH
	goto M
N:
	jI = m.G1
	fM = 0
	if base.B2i32(jI == fM)|base.B2i32(bf == fM) != 0 {
		goto cr
	}
	dJ = bK
cs:
	jL = m.G1
	if jL == 0 {
		aC = dJ
		goto R
	}
	dK = dJ
	goto O
cr:
	m.StepsLeft = b - 1
	jJ = Fn2267(m, aA, a4)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		i = at
		j = au
		k = ay
		l = az
		n = av
		o = aP
		p = aA
		q = bI
		r = aB
		s = bK
		t = a5
		u = a6
		v = a7
		w = a8
		G = a4
		x = a9
		y = ba
		z = cp
		A = bJ
		B = bb
		C = bc
		D = bd
		E = be
		F = 0
		goto a
	}
	dJ = jJ
	goto cs
P:
	m.StepsLeft = b - 1
	jN = Fn2251(m, a4)
	a = m.M
	b = m.StepsLeft
	fN = 1
	jO = m.G1
	if jO == fN {
		i = at
		j = au
		k = ay
		l = az
		n = av
		o = aP
		p = aA
		q = bI
		r = aB
		s = dK
		t = a5
		u = a6
		v = a7
		w = a8
		G = a4
		x = a9
		y = ba
		z = cp
		A = bJ
		B = bb
		C = bc
		D = bd
		E = be
		F = fN
		goto a
	}
	fO = jN
	goto Q
S:
	jQ = base.B2i32(aC == 0)
	if aC == 0 {
		cr = jQ
		goto v
	}
	fP = base.B2i32(aP == 0)
	if aP == 0 {
		cr = fP
		goto v
	}
	base.MemoryFill(m, aC, int32(0), aP)
	cr = fP
v:
	*(*int32)(unsafe.Add(a, uint32(az))) = aC
	dL = 32767
	fQ = base.B2i32(av < dL)
	if av < dL {
		goto ct
	}
	cs = dL
cu:
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(cs)
	fR = at + 40
	fS = base.B2i32(av <= 0)
	if av <= 0 {
		fa = at
		fb = au
		fc = ay
		fd = az
		fe = fS
		ff = fQ
		fg = aA
		fh = cr
		bA = aB
		fi = aC
		fj = bf
		fk = a5
		fl = a6
		fm = a7
		fn = a8
		fD = a4
		fo = a9
		fp = ba
		dz = fR
		fq = cs
		fr = bb
		fs = bc
		ft = bd
		fu = be
		goto s
	}
	fT = aB + 24
	fU = fT
	fV = fS
	fW = fQ
	fX = cr
	fY = aC
	fZ = 0
	f0 = fR
	f1 = cs
	f2 = au + 8
	f3 = fT | 4
	f4 = aB + 32
	goto T
ct:
	cs = av
	goto cu
V:
	f6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f6 != 0 {
		iq = f6
		Z = ao
		aa = ap
		ir = ct
		b6 = dM
		g = d
		ab = cu
		L = c
		T = aq
		ac = ar
		ad = I
		ae = cv
		aw = R
		af = aD
		an = dD
		ag = dN
		ah = aE
		U = V
		ai = S
		aj = aF
		ak = W
		al = X
		am = Y
		goto be
	}
	f7 = W + R<<4
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	dO = base.B2i32(f8 == 0)
	bg = f8
	N = f7
	goto W
X:
	if dO == 0 {
		goto cv
	}
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if f9&532480 == 0 {
		bM = dP
		goto w
	}
	bL = dP
	ga = f9
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga&524288 != 0 {
		goto cy
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if jV != 114 {
		bM = bL
		goto w
	}
	gb = bL + 12
cz:
	dQ = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if gc&532480 != 0 {
		bL = dQ
		ga = gc
		goto cx
	}
	bM = dQ
w:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if gd == 142 {
		goto cA
	}
	bN = bM
	bO = gd
cB:
	cw = base.B2i32(bO == 60)
	if cw == 0 {
		goto cC
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bi = bO
	aG = jZ
	bj = cw
e:
	j0 = base.B2i32(aG == 0)
	if aG == 0 {
		cH = j0
		bp = bi
		bq = aG
		bT = bj
		br = cv
		bG = dD
		goto j
	}
	dT = bi
	dU = aG
	dV = bj
x:
	gl = 0
	gm = dT
	J = dU
	gn = dV
	goto Y
cv:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if jT&3 == 0 {
		dT = ct
		dU = bg
		dV = cu
		goto x
	}
	goto cw
cy:
	jU = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	gb = jU + 8
	goto cz
cA:
	ge = bM
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ge)+16))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if gf == 142 {
		ge = dR
		goto cD
	}
	bN = dR
	bO = gf
	goto cB
cC:
	jW = base.B2i32(bO != 168)
	if bO != 168 {
		bi = jW
		aG = bg
		bj = cw
		goto e
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+7)))
	gg = jX & 3
	if gg != 0 {
		bi = gg
		aG = bg
		bj = cw
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	dS = base.B2i32(bh == 0)
	if bh == 0 {
		bi = bh
		aG = bg
		bj = dS
		goto e
	}
	gh = int32(*(*int16)(unsafe.Add(a, uint32(bN)+32)))
	if 0 <= gh {
		gj = gh
		goto y
	}
	gi = int32(*(*int16)(unsafe.Add(a, uint32(bh)+32)))
	if 0 <= gi {
		gj = gi
		goto y
	}
	dT = bh
	dU = 25284716
	dV = dS
	goto x
y:
	gk = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(gk+gj*12)))
	bi = gk
	aG = jY
	bj = dS
	goto e
aa:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+J))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[28]))))
	bP = gs
	bQ = base.B2i32(gs != gt)
	bk = gt
	goto ab
ac:
	if bQ == 0 {
		goto cE
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[25]))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[25]))))
	j3 = base.B2i32(dW == gv)
	if dW == gv {
		cD = aQ
		cE = j3
		cF = dW
		cG = bk
		dE = bF
		goto l
	}
	bR = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bR+J))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[29]))))
	gw = base.B2i32(cx != cy)
	if gw == 0 {
		goto cG
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[25]))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[25]))))
	if gx != j4 {
		goto cH
	}
cI:
	bR = bR + 1
	goto cF
cE:
	gu = base.B2i32(bP == 0)
	if bP == 0 {
		cH = aQ
		bp = gu
		bq = J
		bT = bQ
		br = bk
		bG = bF
		goto j
	}
	cD = aQ
	cE = gu
	cF = bQ
	cG = bk
	dE = bF
	goto l
cH:
	if J&3 == 0 {
		bl = J
		goto f
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if j5 == 0 {
		goto cJ
	}
	cz = J + 1
	if cz&3 == 0 {
		bl = cz
		goto f
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if j6 == 0 {
		bS = cz
		goto g
	}
	cA = J + 2
	if cA&3 == 0 {
		bl = cA
		goto f
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if j7 == 0 {
		bS = cA
		goto g
	}
	gy = 3
	cB = J + gy
	if cB&gy == 0 {
		bl = cB
		goto f
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if j8 == 0 {
		bS = cB
		goto g
	}
	dX = J + 4
	if dX&3 != 0 {
		bS = dX
		goto g
	}
	bl = dX
f:
	gz = bl - 5
	gA = bl - 4
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = 4
	gC = gz + gB
	dY = gA + gB
	gD = *(*int32)(unsafe.Add(a, uint32(dY)))
	gE = -2139062144
	if (16843008-gD|gD)&gE == gE {
		gz = gC
		gA = dY
		goto cK
	}
	gF = gC
	dZ = dY
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = 1
	gH = gF + gG
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if j9 != 0 {
		gF = gH
		dZ = dZ + gG
		goto cL
	}
	bS = gH
g:
	gI = bS - J
cM:
	gJ = gI + 1
	aH = gJ
	bm = base.B2i32(d == 0)
	cC = gx
	bn = cy
	aN = base.I64_extend_i32_u(gJ)
	goto ad
cG:
	if cx != 0 {
		goto cI
	}
	cH = bR
	bp = cx
	bq = J
	bT = gw
	br = cy
	bG = bF
	goto j
cJ:
	gI = 0
	goto cM
ae:
	gK = ka
	goto af
ag:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(ar == 2) != 0 {
		goto cN
	}
	d0 = cC
cO:
	ke = m.G1
	if ke == 0 {
		bo = d0
		goto ak
	}
	d1 = d0
	goto ah
cN:
	m.StepsLeft = b - 1
	kc = Fn2267(m, d, aN)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		i = h
		j = aH
		k = ao
		l = ap
		n = bm
		o = J
		p = d
		q = cC
		r = c
		s = aq
		t = I
		u = bn
		v = R
		w = aD
		G = aN
		x = N
		y = aE
		z = V
		A = S
		B = aF
		C = W
		D = X
		E = Y
		F = 2
		goto a
	}
	d0 = kc
	goto cO
ai:
	m.StepsLeft = b - 1
	kg = Fn2251(m, aN)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		i = h
		j = aH
		k = ao
		l = ap
		n = bm
		o = J
		p = d
		q = d1
		r = c
		s = aq
		t = I
		u = bn
		v = R
		w = aD
		G = aN
		x = N
		y = aE
		z = V
		A = S
		B = aF
		C = W
		D = X
		E = Y
		F = 3
		goto a
	}
	gL = kg
	goto aj
al:
	if bo == 0 {
		goto cP
	}
	gM = 0
	gN = base.B2i32(aH == gM)
	if gN == gM {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	gW = aH
	gX = gN
	gY = J
	gZ = bo
	g0 = bn
	aO = aN
	goto at
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	c6 = aH
	c7 = bm
	c8 = J
	c9 = bo
	da = bn
	db = aD
	dF = aN
	dc = aE
	dd = aF
	goto k
cQ:
	base.MemoryCopy(m, bo, J, aH)
	goto cR
am:
	aQ = cD + 1
	gp = cE
	gq = cF
	gr = cG
	bF = dE
	goto Z
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R + 1
	cI = c + 16
	goto ao
ap:
	gO = 0
	km = m.G1
	if km == 2 {
		goto cS
	}
	d2 = d
	d3 = 25294166
	bU = cI
	gP = gO
cT:
	kv = m.G1
	if kv == 2 {
		goto cU
	}
	gQ = gO
cV:
	kC = m.G1
	if kC == 0 {
		goto cW
	}
	d5 = gP
cX:
	kE = m.G1
	gR = 0
	if base.B2i32(kE == gR)|base.B2i32(gQ == gR) != 0 {
		goto cY
	}
	gS = bU
cZ:
	kH = m.G1
	if kH == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kR = m.G1
	if kR == 1 {
		i = h
		j = cI
		k = ao
		l = ap
		n = bp
		o = bq
		p = d
		q = bT
		r = c
		s = aq
		t = I
		u = br
		v = R
		w = aD
		G = bG
		x = N
		y = aE
		z = V
		A = S
		B = aF
		C = W
		D = X
		E = Y
		F = 4
		goto a
	}
	bV = gT
	goto aq
cS:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 16
	kq = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ks = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	d2 = kr
	d3 = ks
	bU = kt
	gP = ku
	goto cT
c1:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = d2
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = d5
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 16
	gT = 0
	goto z
cU:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	gQ = kB
	goto cV
cW:
	kD = m.G0
	d4 = kD - 16
	m.G0 = d4
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = bU
	d5 = d4
	goto cX
cY:
	m.StepsLeft = b - 1
	kF = Fn2329(m, d2, d3, bU)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		goto c1
	}
	gS = kF
	goto cZ
c0:
	m.G0 = d5 + 16
	gT = gS
	goto z
ar:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d6
	gU = base.B2i32(bV == d6)
	if bV == d6 {
		c6 = gU
		c7 = bp
		c8 = bq
		c9 = bV
		da = br
		db = aD
		dF = bG
		dc = aE
		dd = aF
		goto k
	}
	gV = gU
	goto as
av:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if g7 == 0 {
		goto c2
	}
	g8 = g7
	d7 = K + 1
	g9 = 0
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = (g9 + g8&223) * -1640531535
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if hb != 0 {
		g8 = hb
		d7 = d7 + 1
		g9 = ha
		goto c3
	}
	d8 = ha
c4:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hc = 0
	hd = base.B2i32(d9 == hc)
	if hd == hc {
		goto c5
	}
	hf = X
	hg = Y
c6:
	hh = *(*int32)(unsafe.Add(a, uint32(hf)))
	ea = base.B2i32(hh == 0)
	eb = d9
	cL = hd
	bX = hg
	as = d8
	bY = hh
	goto aw
c2:
	d8 = 0
	goto c4
c5:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kV = base.I32_rem_u_s(d8, kU)
	he = d9 + kV<<3
	hf = he
	hg = he + 4
	goto c6
ax:
	if ea == 0 {
		goto c7
	}
	cP = *(*int32)(unsafe.Add(a, _consts[27]))
	hp = base.B2i32(cP == 0)
	if cP == 0 {
		eK = cP
		c5 = hp
		eL = cL
		aJ = K
		eM = bW
		b3 = bX
		b4 = bY
		goto o
	}
	hq = cP
	hr = hp
	hs = bW
	eo = bX
	ht = bY
c8:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+9)))
	if k0&128 != 0 {
		goto c9
	}
da:
	if K&3 == 0 {
		bs = K
		goto h
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if k3 == 0 {
		goto db
	}
	cQ = K + 1
	if cQ&3 == 0 {
		bs = cQ
		goto h
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if k4 == 0 {
		b0 = cQ
		goto i
	}
	cR = K + 2
	if cR&3 == 0 {
		bs = cR
		goto h
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if k5 == 0 {
		b0 = cR
		goto i
	}
	hu = 3
	cS = K + hu
	if cS&hu == 0 {
		bs = cS
		goto h
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if k6 == 0 {
		b0 = cS
		goto i
	}
	ep = K + 4
	if ep&3 != 0 {
		b0 = ep
		goto i
	}
	bs = ep
h:
	hv = bs - 5
	hw = bs - 4
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 4
	hy = hv + hx
	eq = hw + hx
	hz = *(*int32)(unsafe.Add(a, uint32(eq)))
	hA = -2139062144
	if (16843008-hz|hz)&hA == hA {
		hv = hy
		hw = eq
		goto dc
	}
	hB = hy
	er = eq
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = 1
	hD = hB + hC
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if k7 != 0 {
		hB = hD
		er = er + hC
		goto dd
	}
	b0 = hD
i:
	hE = b0 - K
de:
	cT = hE & 1073741823
	if cT != 0 {
		goto df
	}
	hK = hr
	hL = eo
	hM = 0
dg:
	*(*int32)(unsafe.Add(a, uint32(c))) = hM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	la = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ew = la + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ew
	ex = ew
	ey = hK
	ez = cT
	aR = hs
	b1 = hL
	aS = ht
	goto ay
c7:
	hi = eb
	hj = cL
	hk = bW
	hl = bX
	ec = bY
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(hl)))
	kX = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	if as != kX {
		eg = hi
		eh = hj
		ei = hk
		goto A
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	ed = kY
	bZ = K
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if cN == ee {
		goto dj
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[25]))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[25]))))
	kZ = base.B2i32(ef != hm)
	if ef != hm {
		eg = bZ
		eh = kZ
		ei = ef
		goto A
	}
dk:
	hn = 1
	ed = ed + hn
	bZ = bZ + hn
	goto di
B:
	en = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if en != 0 {
		hq = en
		hr = ek
		hs = el
		eo = cO
		ht = em
		goto c8
	}
	eK = en
	c5 = ek
	eL = ho
	aJ = K
	eM = el
	b3 = cO
	b4 = em
	goto o
dl:
	ek = eg
	ho = eh
	el = ei
	cO = 28480884
	em = ej
	goto B
A:
	ej = ec - 1
	if ej != 0 {
		hi = eg
		hj = eh
		hk = ei
		hl = cM
		ec = ej
		goto dh
	}
	goto dl
dj:
	if cN != 0 {
		goto dk
	}
	ek = bZ
	ho = cN
	el = ee
	cO = cM
	em = ec
	goto B
c9:
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+10)))
	k2 = k1 | 1024
	*(*uint16)(unsafe.Add(a, uint32(I)+10)) = uint16(k2)
	goto da
db:
	hE = 0
	goto de
df:
	es = cT
	hF = eo
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(es) <= 1 {
		goto dn
	}
	et = es - 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(K+et))))
	hG = base.B2i32(245 < uint32((eu-58)&255))
	if 245 < uint32((eu-58)&255) {
		es = et
		hF = hG
		goto dm
	}
	hH = et
	ev = eu
	hI = hG
do:
	k9 = base.B2i32(ev&255 == 58)
	if ev&255 == 58 {
		goto dp
	}
	hJ = cT
dq:
	hK = k9
	hL = hI
	hM = hJ
	goto dg
dn:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	hH = 0
	ev = k8
	hI = hF
	goto do
dp:
	hJ = hH
	goto dq
az:
	hN = 0
	lc = m.G1
	if lc == 2 {
		goto dr
	}
	eA = d
	eB = 25173193
	b2 = c
	hO = hN
ds:
	ll = m.G1
	if ll == 2 {
		goto dt
	}
	hP = hN
du:
	ls = m.G1
	if ls == 0 {
		goto dv
	}
	eD = hO
dw:
	lu = m.G1
	hQ = 0
	if base.B2i32(lu == hQ)|base.B2i32(hP == hQ) != 0 {
		goto dx
	}
	hR = b2
dy:
	lx = m.G1
	if lx == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lH = m.G1
	if lH == 1 {
		i = h
		j = ex
		k = ao
		l = ap
		n = ey
		o = ez
		p = d
		q = K
		r = c
		s = aq
		t = I
		u = aR
		v = R
		w = b1
		G = aO
		x = N
		y = as
		z = V
		A = S
		B = aS
		C = W
		D = X
		E = Y
		F = 5
		goto a
	}
	aI = hS
	goto aA
dr:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 16
	lg = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(cU)))
	li = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	eA = lh
	eB = li
	b2 = lj
	hO = lk
	goto ds
dA:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = eA
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = eD
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	hS = 0
	goto C
dt:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	hP = lr
	goto du
dv:
	lt = m.G0
	eC = lt - 16
	m.G0 = eC
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = b2
	eD = eC
	goto dw
dx:
	m.StepsLeft = b - 1
	lv = Fn2329(m, eA, eB, b2)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		goto dA
	}
	hR = lv
	goto dy
dz:
	m.G0 = eD + 16
	hS = hR
	goto C
aB:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	lJ = *(*int32)(unsafe.Add(a, uint32(eE)+320))
	if lJ != 0 {
		goto dB
	}
dC:
	hT = *(*int32)(unsafe.Add(a, uint32(eE)+396))
	aT = eE
	aU = hT
	cW = base.B2i32(hT == 0)
	goto aC
dB:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 9
	lK = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = lK + 1
	goto dC
aD:
	if cW != 0 {
		eJ = aT
		bt = cW
		bu = b1
		goto n
	}
	lM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cX = base.B2i32(lM == 9)
	goto aE
aF:
	if cX != 0 {
		eG = aT
		eH = cX
		eI = b1
		goto m
	}
	lO = *(*int32)(unsafe.Add(a, uint32(h)+104))
	eF = lO + 1
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = eF
	cY = *(*int32)(unsafe.Add(a, uint32(aT)+404))
	hU = base.B2i32(uint32(eF) < uint32(cY))
	if uint32(eF) < uint32(cY) {
		eJ = aT
		bt = hU
		bu = cY
		goto n
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aT)+400))
	cZ = lP
	c0 = hU
	c1 = cY
	goto aG
aH:
	m.StepsLeft = b - 1
	lR = m.T0[aU].(func(*base.Module, int32) int32)(m, cZ)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		i = h
		j = cZ
		k = ao
		l = ap
		n = aU
		o = c0
		p = d
		q = aI
		r = c
		s = aq
		t = I
		u = aR
		v = R
		w = c1
		G = aO
		x = N
		y = as
		z = V
		A = S
		B = aS
		C = W
		D = X
		E = Y
		F = 6
		goto a
	}
	c2 = lR
	goto aI
aJ:
	lU = base.B2i32(c2 == 0)
	if c2 == 0 {
		eG = lU
		eH = c0
		eI = c1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 9
	lV = *(*int32)(unsafe.Add(a, uint32(h)+40))
	hV = lV + 1
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = hV
	hW = hV
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 0
	goto aM
aN:
	lY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c3 = base.B2i32(uint32(lY) < 4)
	goto aO
aP:
	if c3 != 0 {
		hX = c3
		goto aT
	}
	c4 = c + 44
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2274(m, 4, c4)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		i = h
		j = c4
		k = ao
		l = ap
		n = aU
		o = bt
		p = d
		q = aI
		r = c
		s = aq
		t = I
		u = aR
		v = R
		w = bu
		G = aO
		x = N
		y = as
		z = V
		A = S
		B = aS
		C = W
		D = X
		E = Y
		F = 7
		goto a
	}
	goto aS
aU:
	hY = base.B2i32(aI == 0)
	if aI == 0 {
		c6 = hY
		c7 = aU
		c8 = bt
		c9 = aI
		da = aR
		db = bu
		dF = aO
		dc = as
		dd = aS
		goto k
	}
	g1 = hY
	g2 = aU
	g3 = bt
	K = aI
	bW = aR
	g4 = bu
	g5 = as
	g6 = aS
	goto au
aV:
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eN == 0 {
		goto dD
	}
	h0 = 0
	h1 = eN
	eO = aJ + 1
	h2 = h0
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(h1&255)+uint32(_consts[25]))))
	h3 = h2 + l8
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	h4 = eO + 1
	if eP != 0 {
		h1 = eP
		eO = h4
		h2 = h3
		goto dE
	}
	eR = eP
	aK = h4
	aV = h3
	aW = aJ
	aX = h0
	bv = b3
	bH = aO
	bw = as
	bx = b4
	goto p
dD:
	hZ = 0
	eR = eN
	aK = c5
	aV = hZ
	aW = aJ
	aX = hZ
	bv = b3
	bH = aO
	bw = as
	bx = b4
	goto p
aW:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = eQ
	h5 = eQ
	h6 = eQ
	h7 = 1
	goto aX
aY:
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(aV)
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+10)))
	h8 = 0
	h9 = base.B2i32(mb&2 == h8)
	if h9 == h8 {
		goto dF
	}
	ib = h9
dG:
	eS = ib
	goto aZ
dF:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(I)+10)))
	ia = mc | 1024
	*(*uint16)(unsafe.Add(a, uint32(I)+10)) = uint16(ia)
	ib = ia
	goto dG
a0:
	if aX != 0 {
		aY = eS
		aL = aK
		goto b
	}
	de = c + 24
	goto a1
a2:
	m.StepsLeft = b - 1
	mf = Fn2544(m, de, aW, N)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		i = h
		j = de
		k = ao
		l = ap
		n = aK
		o = aV
		p = d
		q = aW
		r = c
		s = aq
		t = I
		u = aX
		v = R
		w = bv
		G = bH
		x = N
		y = bw
		z = V
		A = S
		B = bx
		C = W
		D = X
		E = Y
		F = 8
		goto a
	}
	df = mf
	goto a3
a4:
	mi = base.B2i32(df != N)
	if df != N {
		aY = mi
		aL = aK
		goto b
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if ic != 0 {
		aY = ic
		aL = aK
		goto b
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if id != 0 {
		aY = id
		aL = aK
		goto b
	}
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < mk {
		goto dH
	}
dI:
	eT = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(eT)
	ml = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ml + 1
	dg = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ie = base.B2i32(dg == eT)
	if dg == eT {
		aY = dg
		aL = ie
		goto b
	}
	dh = dg
	eU = ie
	goto a5
dH:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto dI
a6:
	m.StepsLeft = b - 1
	Fn2311(m, dh, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		i = h
		j = dh
		k = ao
		l = ap
		n = eU
		o = aV
		p = d
		q = aW
		r = c
		s = aq
		t = I
		u = aX
		v = R
		w = bv
		G = bH
		x = N
		y = bw
		z = V
		A = S
		B = bx
		C = W
		D = X
		E = Y
		F = 9
		goto a
	}
	goto a7
a8:
	ig = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ig)+12)) = 7
	di = *(*int32)(unsafe.Add(a, uint32(ig)+164))
	mp = base.B2i32(di == 0)
	if di == 0 {
		aY = di
		aL = mp
		goto b
	}
	b5 = di
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = 7
	mq = *(*int32)(unsafe.Add(a, uint32(b5)+40))
	ih = mq + 1
	*(*int32)(unsafe.Add(a, uint32(b5)+40)) = ih
	eV = *(*int32)(unsafe.Add(a, uint32(b5)+164))
	if eV != 0 {
		b5 = eV
		goto dJ
	}
	ii = eV
	ij = ih
	goto a9
ba:
	ik = I + 12
	dj = R + 1
	il = base.B2i32(S != dj)
	if S != dj {
		f5 = il
		ct = aL
		dM = aV
		cu = aW
		I = ik
		cv = aX
		R = dj
		aD = bv
		dD = bH
		dN = N
		aE = bw
		aF = bx
		goto U
	}
	im = il
	in = ik
	io = dj
	goto bb
bc:
	ip = io
	goto bd
bf:
	mu = *(*int32)(unsafe.Add(a, uint32(L)+32))
	is = 0
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = is
	it = *(*int32)(unsafe.Add(a, uint32(L)+36))
	dk = base.B2i32(it == is)
	by = mu
	aZ = it
	goto bg
bh:
	if dk != 0 {
		ix = dk
		eY = b6
		goto bu
	}
	mw = *(*int32)(unsafe.Add(a, _consts[20]))
	dl = base.B2i32(mw == 0)
	goto bi
bj:
	if dl != 0 {
		iw = dl
		eX = b6
		goto bp
	}
	my = *(*int32)(unsafe.Add(a, _consts[21]))
	dm = my
	goto bk
bl:
	m.StepsLeft = b - 1
	mA = m.T0[dm].(func(*base.Module, int32) int32)(m, aZ)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		i = dm
		j = by
		k = Z
		l = aa
		n = aZ
		o = b6
		p = g
		q = ab
		r = L
		s = T
		t = ad
		u = ae
		v = aw
		w = af
		G = an
		x = ag
		y = ah
		z = U
		A = ai
		B = aj
		C = ak
		D = al
		E = am
		F = 10
		goto a
	}
	eW = mA
	goto bm
bn:
	mD = 28480488
	mE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = mE - eW
	mF = 28480524
	mG = *(*int32)(unsafe.Add(a, _consts[23]))
	iu = mG - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = iu
	iv = iu
	goto bo
bq:
	mI = *(*int32)(unsafe.Add(a, _consts[24]))
	dn = mI
	goto br
bs:
	m.StepsLeft = b - 1
	m.T0[dn].(func(*base.Module, int32))(m, aZ)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		i = dn
		j = by
		k = Z
		l = aa
		n = aZ
		o = eX
		p = g
		q = ab
		r = L
		s = T
		t = ad
		u = ae
		v = aw
		w = af
		G = an
		x = ag
		y = ah
		z = U
		A = ai
		B = aj
		C = ak
		D = al
		E = am
		F = 11
		goto a
	}
	goto bt
bv:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = eZ
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = eZ
	do = base.B2i32(by == eZ)
	goto bw
bx:
	iy = mM
	goto by
bz:
	iz = do
	a0 = by
	iA = aZ
	dp = eY
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = m.G1
	if mN == 0 {
		goto dL
	}
	dq = iz
	aM = iA
dM:
	mQ = m.G1
	if mQ == 0 {
		goto dN
	}
	dr = dq
dO:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(ac == 12) != 0 {
		goto dP
	}
	e0 = dp
dQ:
	mV = m.G1
	if mV == 0 {
		goto dR
	}
	iC = dr
dS:
	iD = iC
	ds = e0
dT:
	m0 = m.G1
	if m0 == 0 {
		goto dU
	}
	b7 = iD
dV:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(ac == 13) != 0 {
		goto dW
	}
dX:
	m4 = m.G1
	if m4 == 0 {
		goto dY
	}
	iE = a0
dZ:
	iF = b7
	e1 = iE
	e2 = aM
	e3 = ds
	goto bA
dL:
	mO = *(*int32)(unsafe.Add(a, uint32(a0)))
	mP = *(*int32)(unsafe.Add(a, _consts[20]))
	dq = base.B2i32(mP == 0)
	aM = mO
	goto dM
dN:
	if dq != 0 {
		iD = dq
		ds = dp
		goto dT
	}
	mR = *(*int32)(unsafe.Add(a, _consts[21]))
	dr = mR
	goto dO
dP:
	m.StepsLeft = b - 1
	mT = m.T0[dr].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		i = dr
		j = a0
		k = Z
		l = aa
		n = aM
		o = dp
		p = g
		q = ab
		r = L
		s = T
		t = ad
		u = ae
		v = aw
		w = af
		G = an
		x = ag
		y = ah
		z = U
		A = ai
		B = aj
		C = ak
		D = al
		E = am
		F = 12
		goto a
	}
	e0 = mT
	goto dQ
dR:
	mW = 28480488
	mX = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = mX - e0
	mY = 28480524
	mZ = *(*int32)(unsafe.Add(a, _consts[23]))
	iB = mZ - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = iB
	iC = iB
	goto dS
dU:
	m1 = *(*int32)(unsafe.Add(a, _consts[24]))
	b7 = m1
	goto dV
dW:
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, a0)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		i = b7
		j = a0
		k = Z
		l = aa
		n = aM
		o = ds
		p = g
		q = ab
		r = L
		s = T
		t = ad
		u = ae
		v = aw
		w = af
		G = an
		x = ag
		y = ah
		z = U
		A = ai
		B = aj
		C = ak
		D = al
		E = am
		F = 13
		goto a
	}
	goto dX
dY:
	if aM != 0 {
		iz = b7
		a0 = aM
		iA = aM
		dp = ds
		goto dK
	}
	iE = aM
	goto dZ
bB:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = iG
	m6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if m6 == iG {
		fB = L
		goto u
	}
	iH = base.B2i32(aw == 0)
	if aw == 0 {
		fv = iH
		bB = e1
		bC = Z
		bD = aa
		b8 = e2
		b9 = e3
		Q = g
		ca = ab
		bE = L
		P = T
		cb = ac
		cc = ad
		cd = ae
		ce = aw
		cf = af
		co = an
		cg = ag
		ch = ah
		ci = U
		cj = ai
		ck = aj
		cl = ak
		cm = al
		cn = am
		goto r
	}
	iI = iH
	iJ = T
	goto bC
bE:
	iM = *(*int32)(unsafe.Add(a, uint32(a1)))
	dt = base.B2i32(iM == 0)
	O = iM
	goto bF
bG:
	if dt != 0 {
		a2 = dt
		a3 = ax
		goto d
	}
	du = base.B2i32(g == 0)
	goto bH
bI:
	if du != 0 {
		e4 = du
		goto q
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(na) <= uint32(O) {
		goto d0
	}
	nb = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(nb) <= uint32(O) {
		goto d1
	}
	nc = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(O) < uint32(nc)) {
		iO = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(O))) = iO
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = O
		a2 = iO
		a3 = ax
		goto d
	}
d0:
	iP = *(*int32)(unsafe.Add(a, uint32(g)+552))
	iQ = base.B2i32(iP == 0)
	if iP == 0 {
		e4 = iQ
		goto q
	}
	dv = iQ
	goto bJ
d1:
	iN = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(O))) = iN
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = O
	a2 = iN
	a3 = ax
	goto d
bK:
	m.StepsLeft = b - 1
	Fn2242(m, g, O)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		i = dv
		j = a1
		k = Z
		l = aa
		n = O
		o = ax
		p = g
		q = ab
		r = L
		s = T
		t = ad
		u = ae
		v = bz
		w = af
		G = an
		x = ag
		y = ah
		z = U
		A = ai
		B = aj
		C = ak
		D = al
		E = am
		F = 14
		goto a
	}
	goto bL
bM:
	nh = *(*int32)(unsafe.Add(a, _consts[20]))
	dw = base.B2i32(nh == 0)
	goto bN
bO:
	if dw != 0 {
		iT = dw
		e6 = ax
		goto bU
	}
	nj = *(*int32)(unsafe.Add(a, _consts[21]))
	dx = nj
	goto bP
bQ:
	m.StepsLeft = b - 1
	nl = m.T0[dx].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		i = dx
		j = a1
		k = Z
		l = aa
		n = O
		o = ax
		p = g
		q = ab
		r = L
		s = T
		t = ad
		u = ae
		v = bz
		w = af
		G = an
		x = ag
		y = ah
		z = U
		A = ai
		B = aj
		C = ak
		D = al
		E = am
		F = 15
		goto a
	}
	e5 = nl
	goto bR
bS:
	no = 28480488
	np = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = np - e5
	nq = 28480524
	nr = *(*int32)(unsafe.Add(a, _consts[23]))
	iR = nr - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = iR
	iS = iR
	goto bT
bV:
	nt = *(*int32)(unsafe.Add(a, _consts[24]))
	dy = nt
	goto bW
bX:
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		i = dy
		j = a1
		k = Z
		l = aa
		n = O
		o = e6
		p = g
		q = ab
		r = L
		s = T
		t = ad
		u = ae
		v = bz
		w = af
		G = an
		x = ag
		y = ah
		z = U
		A = ai
		B = aj
		C = ak
		D = al
		E = am
		F = 16
		goto a
	}
	goto bY
bZ:
	iU = a1 + 12
	e7 = bz - 1
	if e7 != 0 {
		iK = a2
		a1 = iU
		iL = O
		ax = a3
		bz = e7
		goto bD
	}
	e8 = iU
	e9 = e7
	goto b0
b1:
	i5 = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+32)) = i5
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = i5
	iV = *(*int32)(unsafe.Add(a, uint32(dz)))
	nz = base.B2i32(iV == 0)
	if iV == 0 {
		fB = bA
		goto u
	}
	iW = nz
	goto b2
b3:
	fw = fv
	goto b4
b5:
	if fw != 0 {
		goto c
	}
	dA = base.B2i32(Q == 0)
	goto b6
b7:
	if dA != 0 {
		fy = dA
		goto t
	}
	nD = *(*int32)(unsafe.Add(a, uint32(Q)+380))
	if uint32(nD) <= uint32(P) {
		goto d2
	}
	nE = *(*int32)(unsafe.Add(a, uint32(Q)+372))
	if uint32(nE) <= uint32(P) {
		goto d3
	}
	nG = *(*int32)(unsafe.Add(a, uint32(Q)+376))
	if !(uint32(P) < uint32(nG)) {
		nH = *(*int32)(unsafe.Add(a, uint32(Q)+360))
		*(*int32)(unsafe.Add(a, uint32(P))) = nH
		*(*int32)(unsafe.Add(a, uint32(Q)+360)) = P
		goto c
	}
d2:
	iX = *(*int32)(unsafe.Add(a, uint32(Q)+552))
	iY = base.B2i32(iX == 0)
	if iX == 0 {
		fy = iY
		goto t
	}
	fx = iY
	goto b8
d3:
	nF = *(*int32)(unsafe.Add(a, uint32(Q)+368))
	*(*int32)(unsafe.Add(a, uint32(P))) = nF
	*(*int32)(unsafe.Add(a, uint32(Q)+368)) = P
	goto c
b9:
	m.StepsLeft = b - 1
	Fn2242(m, Q, P)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		i = fx
		j = bB
		k = bC
		l = bD
		n = b8
		o = b9
		p = Q
		q = ca
		r = bE
		s = P
		t = cc
		u = cd
		v = ce
		w = cf
		G = co
		x = cg
		y = ch
		z = ci
		A = cj
		B = ck
		C = cl
		D = cm
		E = cn
		F = 17
		goto a
	}
	goto ca
cb:
	nM = *(*int32)(unsafe.Add(a, _consts[20]))
	dB = base.B2i32(nM == 0)
	goto cc
cd:
	if dB != 0 {
		i1 = dB
		i2 = bB
		goto cj
	}
	nO = *(*int32)(unsafe.Add(a, _consts[21]))
	dC = nO
	goto ce
cf:
	m.StepsLeft = b - 1
	nQ = m.T0[dC].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		i = dC
		j = bB
		k = bC
		l = bD
		n = b8
		o = b9
		p = Q
		q = ca
		r = bE
		s = P
		t = cc
		u = cd
		v = ce
		w = cf
		G = co
		x = cg
		y = ch
		z = ci
		A = cj
		B = ck
		C = cl
		D = cm
		E = cn
		F = 18
		goto a
	}
	fz = nQ
	goto cg
ch:
	nT = 28480488
	nU = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = nU - fz
	nV = 28480524
	nW = *(*int32)(unsafe.Add(a, _consts[23]))
	iZ = nW - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = iZ
	i0 = iZ
	goto ci
ck:
	nY = *(*int32)(unsafe.Add(a, _consts[24]))
	fA = nY
	goto cl
cm:
	m.StepsLeft = b - 1
	m.T0[fA].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		i = fA
		j = i2
		k = bC
		l = bD
		n = b8
		o = b9
		p = Q
		q = ca
		r = bE
		s = P
		t = cc
		u = cd
		v = ce
		w = cf
		G = co
		x = cg
		y = ch
		z = ci
		A = cj
		B = ck
		C = cl
		D = cm
		E = cn
		F = 19
		goto a
	}
	goto c
cn:
	i3 = 0
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(i3)
	*(*int32)(unsafe.Add(a, uint32(bD))) = i3
	goto co
cp:
	m.G0 = fB + 48
	goto cq
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var L, fC, fD, fE, fF, fG, E, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, c, l, J, B, cR, cS, cb, Q, cT int32
	var cU, cV, cW, N, cX, an, cY, fX, fY, fZ, f0, f1, f2, f3, k, f4 int32
	var cc, cZ, c0, c1, f5, f6, cd, b, f, e, h, g, ce, f7, c2, f8 int32
	var c3, c4, bv, ay, cf, f9, ga, bw, O, gb, bx, gc, gd, by, ge, gf int32
	var gg, aV, aW, gh, c5, gi, gj, c6, c7, gk, gl, gm, aX, aY, gn, c8 int32
	var gp, gq, c9, da, gr, gs, gt, aZ, a0, gu, gv, gw, db, bz, gx, gy int32
	var a1, gz, dc, gA, dd, gB, gC, cg, gD, de, gE, df, dg, az, dh, di int32
	var dj, dk, bA, ao, ap, gF, gG, ch, ci, gH, gI, aA, ac, j, gJ, gK int32
	var bB, i, gL, bC, dl, gM, dm, gN, cj, gO, dn, do, bD, dp, dq, gP int32
	var dr, ds, dt, du, dv, dw, gQ, dx, dy, dz, F, D, bE, ck, gR, gS int32
	var gT, a2, a3, gU, dA, gV, gW, gX, cl, gY, dB, gZ, dC, g0, aB, dD int32
	var dE, dF, dG, dH, g1, dI, g2, g3, bF, a4, a5, g4, dJ, g5, g6, g7 int32
	var cm, g8, bG, g9, dK, aC, dL, dM, dN, dO, a6, ha, dP, hb, bH, a7 int32
	var hc, dQ, hd, he, hf, cn, hg, bI, hh, dR, aD, dS, co, a8, hi, dT int32
	var hj, hk, hl, a9, ba, hm, dU, hn, ho, hp, cp, hq, dV, hr, dW, hs int32
	var aE, dX, dY, dZ, d0, d1, ht, d2, hu, hv, bJ, aF, bb, hw, d3, hx int32
	var hy, hz, cq, hA, bK, hB, d4, aG, d5, d6, bc, aH, aq, hC, hD, bd int32
	var hE, d7, d8, cr, be, hF, bf, hG, d9, ea, eb, ec, ed, aI, T, ad int32
	var U, R, hH, bg, hI, hJ, hK, bL, bM, hL, hM, hN, ee, ef, hO, hP int32
	var eg, hQ, ae, aJ, ar, bN, hR, eh, hS, aK, aL, hT, ei, hU, ej, hV int32
	var hW, cs, hX, bO, hY, hZ, bh, ek, bP, bQ, h0, h1, bi, h2, el, h3 int32
	var h4, em, en, eo, ct, cu, h5, h6, h7, h8, as, bR, aM, h9, ep, ia int32
	var ib, bj, aN, aO, ic, eq, id, er, ie, ig, cv, ih, bS, ii, ij, bk int32
	var es, cw, cx, ik, il, bT, im, in, C, at, G, au, I, io, ip, et int32
	var bU, af, bl, iq, ir, bm, is, eu, it, ev, iu, iv, cy, iw, ew, ix int32
	var ex, iy, bn, ey, ez, eA, eB, iz, bo, iA, eC, iB, eD, iC, eE, eF int32
	var eG, cz, V, av, iD, bV, iE, iF, bp, ag, iG, eH, iH, iI, iJ, cA int32
	var iK, eI, iL, eJ, iM, aP, eK, eL, eM, eN, bq, iN, bW, eO, eP, bX int32
	var cB, iO, cC, iP, iQ, cD, iR, eQ, eR, aw, W, iS, iT, eS, bY, aQ int32
	var ah, iU, eT, iV, iW, iX, cE, iY, cF, iZ, eU, i0, aR, eV, eW, eX int32
	var eY, eZ, i1, e0, i2, e1, i3, bZ, aS, cG, i4, b0, i5, e2, i6, i7 int32
	var cH, i8, b1, e3, i9, cI, ja, br, e4, e5, b2, e6, e7, jb, jc, bs int32
	var jd, e8, e9, cJ, cK, cL, cM, je, fa, fb, cN, X, Y, Z, aa, jf int32
	var fc, fd, ab, fe, ff, jg, fg, fh, fi, jh, fj, fk, fl, aT, aU, K int32
	var P, ji, jj, jk, jl, b3, jm, jn, jo, jp, b4, jq, fm, fn, fo, fp int32
	var ax, ai, aj, S, ak, al, am, jr, b5, js, fq, jt, b6, bt, ju, fr int32
	var jv, fs, jw, jx, cO, jy, b7, jz, ft, bu, fu, fv, fw, cP, b8, jA int32
	var jB, fx, cQ, jC, jD, b9, ca, fy, fz, jE, jF, jG, jH, jI, jJ, fA int32
	var jK, n, o, p, q, r, s, t, u, v, w, x, y, z, A, jL int32
	var jM, jN, jO, jP, jQ, H, jR, jS, jT int32
	var fB int64
	L = 0
	fC = m.G1
	if fC == 2 {
		goto m
	}
	c = l0
	l = l1
	J = l2
	B = l3
	cR = L
	cS = L
	cb = L
	Q = L
	cT = L
	cU = L
	cV = L
	cW = L
	N = L
	cX = L
	an = L
	cY = L
n:
	fX = m.G1
	if fX == 2 {
		goto o
	}
	k = L
p:
	f4 = m.G1
	if f4 == 0 {
		goto q
	}
	cd = cR
	b = cS
	f = cT
	e = cU
	h = cV
	g = cW
	ce = cY
r:
	f7 = m.G1
	if f7 == 0 {
		goto s
	}
	bv = cd
	ay = cb
	cf = cX
t:
	f9 = m.G1
	if f9 == 0 {
		goto u
	}
	bw = bv
	O = cf
v:
	gb = m.G1
	if gb == 0 {
		goto w
	}
	bx = bw
x:
	gc = m.G1
	if gc == 0 {
		goto y
	}
	by = bx
z:
	ge = m.G1
	if ge == 0 {
		goto A
	}
	aV = by
	aW = ay
B:
	gh = m.G1
	c5 = 0
	if base.B2i32(gh == c5)|base.B2i32(k == c5) != 0 {
		goto C
	}
D:
	gj = m.G1
	if gj == 0 {
		aA = aV
		ac = aW
		j = O
		goto f
	}
	c6 = aV
	c7 = aW
E:
	gk = m.G1
	if gk == 0 {
		goto F
	}
	aX = c6
	aY = c7
G:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
I:
	gq = m.G1
	if gq == 0 {
		aA = aX
		ac = aY
		j = O
		goto f
	}
	c9 = aX
	da = aY
J:
	gr = m.G1
	if gr == 0 {
		goto K
	}
	aZ = c9
	a0 = da
L:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
N:
	gw = m.G1
	if gw == 0 {
		bA = aZ
		ao = a0
		ap = O
		goto h
	}
	db = aZ
	bz = a0
O:
	gx = m.G1
	if gx == 0 {
		goto P
	}
	a1 = db
Q:
	gz = m.G1
	if a1 != 0 {
		goto R
	}
	dc = 1
S:
	if dc != 0 {
		goto T
	}
	de = a1
U:
	gE = m.G1
	if gE == 0 {
		goto V
	}
	di = de
	dj = bz
	dk = O
W:
	bA = di
	ao = dj
	ap = dk
h:
	gF = m.G1
	if gF == 0 {
		goto X
	}
	ci = bA
Y:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(k == 4) != 0 {
		goto Z
	}
aa:
	aA = ci
	ac = ao
	j = ap
f:
	gJ = m.G1
	if gJ == 0 {
		goto ab
	}
	bB = J
	i = an
ac:
	gL = m.G1
	if gL == 0 {
		goto ad
	}
	F = bB
	D = aA
	bE = ac
	ck = Q
ae:
	gR = m.G1
	if gR == 0 {
		goto af
	}
	a2 = bE
	a3 = ck
ag:
	gU = m.G1
	if a2 != 0 {
		goto ah
	}
	dA = 1
ai:
	if dA != 0 {
		goto aj
	}
	dB = a2
ak:
	gZ = m.G1
	if gZ == 0 {
		goto al
	}
	dE = dB
	dF = N
am:
	dG = dE
	dH = dF
an:
	g1 = m.G1
	if g1 == 0 {
		goto ao
	}
	bF = dG
	a4 = a3
	a5 = dH
ap:
	g4 = m.G1
	if a5 != 0 {
		goto aq
	}
	dJ = 1
ar:
	if dJ != 0 {
		goto as
	}
	bG = bF
at:
	g9 = m.G1
	if g9 == 0 {
		goto au
	}
	dM = bG
	dN = a5
av:
	dO = dM
	a6 = dN
aw:
	ha = m.G1
	if ha == 0 {
		goto ax
	}
	bH = dO
	a7 = a4
ay:
	hc = m.G1
	if a7 != 0 {
		goto az
	}
	dQ = 1
aA:
	if dQ != 0 {
		goto aB
	}
	bI = bH
aC:
	hh = m.G1
	if hh == 0 {
		goto aD
	}
	dS = bI
	co = a7
	a8 = a6
aE:
	hi = m.G1
	if hi == 0 {
		goto aF
	}
	a9 = dS
	ba = co
aG:
	hm = m.G1
	if a9 != 0 {
		goto aH
	}
	dU = 1
aI:
	if dU != 0 {
		goto aJ
	}
	dV = a9
aK:
	hr = m.G1
	if hr == 0 {
		goto aL
	}
	dY = dV
	dZ = a8
aM:
	d0 = dY
	d1 = dZ
aN:
	ht = m.G1
	if ht == 0 {
		goto aO
	}
	bJ = d0
	aF = ba
	bb = d1
aP:
	hw = m.G1
	if bb != 0 {
		goto aQ
	}
	d3 = 1
aR:
	if d3 != 0 {
		goto aS
	}
	bK = bJ
aT:
	hB = m.G1
	if hB == 0 {
		goto aU
	}
	d5 = bK
	d6 = bb
aV:
	bc = d5
	aH = aF
	aq = d6
g:
	hC = m.G1
	if hC == 0 {
		goto aW
	}
	eb = D
	ec = bc
	ed = aH
aX:
	aI = F
	T = eb
	ad = ec
	U = ed
	R = aq
d:
	hH = m.G1
	if hH != 0 {
		goto aY
	}
	bg = l - 1
aZ:
	hI = m.G1
	if hI == 0 {
		goto a0
	}
	bL = bg
	bM = ad
a1:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(k == 10) != 0 {
		goto a2
	}
a3:
	hN = m.G1
	if hN == 0 {
		C = bL
		at = T
		G = bM
		au = U
		I = R
		goto b
	}
	ee = bL
	ef = bM
a4:
	hO = m.G1
	if hO == 0 {
		goto a5
	}
	ae = ee
	aJ = T
	ar = ef
	bN = U
a6:
	hR = m.G1
	if hR == 0 {
		goto a7
	}
	aK = bN
	aL = R
a8:
	hT = m.G1
	if aL != 0 {
		goto a9
	}
	ei = 1
ba:
	if ei != 0 {
		goto bb
	}
	bO = aJ
bc:
	hY = m.G1
	if hY == 0 {
		goto bd
	}
	ek = bO
	bP = aK
	bQ = aL
be:
	h0 = m.G1
	if h0 == 0 {
		goto bf
	}
	bi = ek
bg:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(k == 12) != 0 {
		goto bh
	}
bi:
	h4 = m.G1
	if h4 == 0 {
		C = ae
		at = bi
		G = ar
		au = bP
		I = bQ
		goto b
	}
	em = ae
	en = bi
	eo = ar
	ct = bP
	cu = bQ
bj:
	h5 = m.G1
	if h5 == 0 {
		goto bk
	}
	as = em
	bR = en
	aM = eo
bl:
	h9 = m.G1
	if h9 == 0 {
		goto bm
	}
	bj = bR
	aN = ct
	aO = cu
bn:
	ic = m.G1
	if aO != 0 {
		goto bo
	}
	eq = 1
bp:
	if eq != 0 {
		goto bq
	}
	bS = bj
br:
	ii = m.G1
	if ii == 0 {
		goto bs
	}
	es = bS
	cw = aN
	cx = aO
bt:
	ik = m.G1
	if ik == 0 {
		goto bu
	}
	bT = es
bv:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(k == 14) != 0 {
		goto bw
	}
bx:
	C = as
	at = bT
	G = aM
	au = cw
	I = cx
b:
	io = m.G1
	if io == 0 {
		goto by
	}
	bU = l
	af = at
	bl = au
bz:
	iq = m.G1
	if iq == 0 {
		goto bA
	}
	bm = bU
bB:
	is = m.G1
	if bm != 0 {
		goto bC
	}
	eu = 1
bD:
	if eu != 0 {
		goto bE
	}
	ew = bm
bF:
	ix = m.G1
	if ix == 0 {
		goto bG
	}
	ey = ew
	ez = af
bH:
	eA = ey
	eB = ez
bI:
	iz = m.G1
	if iz == 0 {
		goto bJ
	}
	eE = eA
	eF = eB
	eG = bl
bK:
	cz = eE
	V = eF
	av = eG
i:
	iD = m.G1
	if iD != 0 {
		goto bL
	}
	bV = base.B2i32(B == 0)
bM:
	iE = m.G1
	if iE == 0 {
		goto bN
	}
	bp = bV
	ag = h
bO:
	iG = m.G1
	if bp != 0 {
		goto bP
	}
	eH = 1
bQ:
	if eH != 0 {
		goto bR
	}
	eI = bp
bS:
	iL = m.G1
	if iL == 0 {
		goto bT
	}
	eL = eI
	eM = B
bU:
	eN = eL
	bq = eM
bV:
	iN = m.G1
	if iN == 0 {
		goto bW
	}
	bX = eN
	cB = V
bX:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(k == 17) != 0 {
		goto bY
	}
	cD = cB
bZ:
	iR = m.G1
	if iR == 0 {
		e9 = bX
		cJ = bq
		cK = cD
		cL = av
		cM = ag
		goto b0
	}
	eQ = bX
	eR = bq
	aw = cD
	W = ag
b1:
	iS = m.G1
	if iS == 0 {
		goto b2
	}
	bY = eQ
	aQ = eR
	ah = av
b3:
	iU = m.G1
	if ah != 0 {
		goto b4
	}
	eT = 1
b5:
	if eT != 0 {
		goto b6
	}
	cF = bY
b7:
	iZ = m.G1
	if iZ == 0 {
		goto b8
	}
	eW = cF
	eX = aw
b9:
	eY = eW
	eZ = eX
ca:
	i1 = m.G1
	if i1 == 0 {
		goto cb
	}
	bZ = eY
	aS = aQ
	cG = eZ
cc:
	i4 = m.G1
	if i4 == 0 {
		goto cd
	}
	b0 = cG
ce:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(k == 19) != 0 {
		goto cf
	}
	cH = bZ
cg:
	i8 = m.G1
	if i8 == 0 {
		cN = cH
		X = aS
		Y = b0
		Z = ah
		aa = W
		goto j
	}
	b1 = cH
	e3 = b0
ch:
	i9 = m.G1
	if i9 == 0 {
		goto ci
	}
	e4 = b1
	e5 = aS
	b2 = e3
	e6 = ah
	e7 = W
cj:
	jb = m.G1
	if jb == 0 {
		goto ck
	}
	e8 = e4
cl:
	e9 = e8
	cJ = e5
	cK = b2
	cL = e6
	cM = e7
b0:
	je = m.G1
	if je == 0 {
		goto cm
	}
	fb = e9
cn:
	cN = fb
	X = cJ
	Y = cK
	Z = cL
	aa = cM
j:
	jf = m.G1
	if jf == 0 {
		goto co
	}
	K = cN
	P = g
cp:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(k == 20) != 0 {
		goto cq
	}
cr:
	jk = m.G1
	if jk == 0 {
		goto cs
	}
	b3 = c
ct:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(k == 21) != 0 {
		goto cu
	}
cv:
	jo = m.G1
	if jo == 0 {
		goto cw
	}
	fp = b3
cx:
	ax = fp
	ai = K
	aj = X
	S = Y
	ak = Z
	al = aa
	am = P
c:
	jr = m.G1
	if jr != 0 {
		goto cy
	}
	b5 = base.B2i32(j == 0)
cz:
	js = m.G1
	if js == 0 {
		goto cA
	}
	b6 = b5
	bt = ai
cB:
	ju = m.G1
	if bt != 0 {
		goto cC
	}
	fr = 1
cD:
	if fr != 0 {
		goto cE
	}
	b7 = b6
cF:
	jz = m.G1
	if jz == 0 {
		goto cG
	}
	fv = b7
	fw = bt
cH:
	cP = fv
	b8 = fw
k:
	jA = m.G1
	jB = m.G1
	if jB != 0 {
		goto cI
	}
	fx = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	jD = *(*int32)(unsafe.Add(a, uint32(cQ)+68))
	b9 = cQ
	ca = fx - ce
	fy = base.B2i32(fx <= jC+jD)
cJ:
	if fy != 0 {
		goto cK
	}
	fz = 1
cL:
	if fz != 0 {
		goto cM
	}
cN:
	jH = m.G1
	if jH == 0 {
		goto cO
	}
cP:
	fA = S
cQ:
	jK = m.G1
	if jK == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + -64
	fG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	fI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+44))
	fS = *(*int32)(unsafe.Add(a, uint32(E)+48))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fU = *(*int32)(unsafe.Add(a, uint32(E)+56))
	fV = *(*int32)(unsafe.Add(a, uint32(E)+60))
	fW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = fH
	l = fW
	J = fI
	B = fJ
	cR = fK
	cS = fL
	cb = fM
	Q = fN
	cT = fO
	cU = fP
	cV = fQ
	cW = fR
	N = fS
	cX = fT
	an = fU
	cY = fV
	goto n
a:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = A
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = ce
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - -64
	m.StepsLeft = d
	return 0
o:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	k = f3
	goto p
q:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cc)+64))
	c0 = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(cc)+64)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+16)))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = base.B2i32(l != 2)
	b = f6
	f = cc
	e = c1
	h = c0
	g = f5
	ce = cZ
	goto r
s:
	if cd == 0 {
		goto cS
	}
	c3 = cb
cT:
	c4 = 0
	bv = base.B2i32(J <= c4)
	ay = c3
	cf = c4
	goto t
cS:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	f8 = base.B2i32(c2 == 91)
	if c2 == 91 {
		fA = 0
		goto cQ
	}
	c3 = f8
	goto cT
u:
	if bv != 0 {
		bA = bv
		ao = ay
		ap = cf
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = base.B2i32(g != 90)
	O = ga
	goto v
w:
	if bw != 0 {
		db = bw
		bz = ay
		goto O
	}
	bx = base.B2i32(l != 2)
	goto x
y:
	if bx != 0 {
		c9 = bx
		da = ay
		goto J
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	by = base.B2i32(gd != 87)
	goto z
A:
	if by != 0 {
		c6 = by
		c7 = ay
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aV = gg
	aW = gf
	goto B
C:
	m.StepsLeft = d - 1
	Fn3378(m, c, 56, aV, J, aW, h)
	a = m.M
	d = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		n = c
		o = l
		p = J
		q = B
		r = aV
		s = aW
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = 0
		goto a
	}
	goto D
F:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = gm
	aY = gl
	goto G
H:
	m.StepsLeft = d - 1
	Fn3378(m, c, 58, aX, J, aY, h)
	a = m.M
	d = m.StepsLeft
	c8 = 1
	gp = m.G1
	if gp == c8 {
		n = c
		o = l
		p = J
		q = B
		r = aX
		s = aY
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = c8
		goto a
	}
	goto I
K:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aZ = gt
	a0 = gs
	goto L
M:
	m.StepsLeft = d - 1
	Fn3378(m, c, 55, aZ, J, a0, h)
	a = m.M
	d = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		n = c
		o = l
		p = J
		q = B
		r = aZ
		s = a0
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = 2
		goto a
	}
	goto N
P:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = base.B2i32(O < gy)
	goto Q
R:
	dc = gz
	goto S
T:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(k == 3) != 0 {
		goto cU
	}
	cg = a1
cV:
	gD = m.G1
	if gD == 0 {
		goto cW
	}
	de = cg
	goto U
cU:
	dd = 1
	m.StepsLeft = d - 1
	gB = Fn2482(m, b, 60, J, h, dd)
	a = m.M
	d = m.StepsLeft
	gC = m.G1
	if gC == dd {
		n = c
		o = l
		p = J
		q = B
		r = a1
		s = bz
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = 3
		goto a
	}
	cg = gB
	goto cV
cW:
	bA = cg
	ao = bz
	ap = 0
	goto h
V:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	az = dg + O*20
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(az))) = 60
	di = az
	dj = dg
	dk = dh
	goto W
X:
	gG = base.B2i32(l != 1)
	if l != 1 {
		aA = gG
		ac = ao
		j = ap
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ch != 0 {
		aA = ch
		ac = ao
		j = ap
		goto f
	}
	ci = ch
	goto Y
Z:
	m.StepsLeft = d - 1
	Fn3374(m, c, 0)
	a = m.M
	d = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		n = c
		o = l
		p = J
		q = B
		r = ci
		s = ao
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = ap
		z = an
		A = 4
		goto a
	}
	goto aa
ab:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = base.B2i32(J == 0)
	i = gK
	goto ac
ad:
	if bB != 0 {
		aI = bB
		T = aA
		ad = ac
		U = Q
		R = N
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	gM = base.B2i32(bC != dl)
	if bC != dl {
		aI = gM
		T = bC
		ad = ac
		U = Q
		R = N
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gN = base.B2i32(dm != 90)
	if dm != 90 {
		aI = gN
		T = bC
		ad = ac
		U = Q
		R = N
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if cj == 0 {
		goto cX
	}
	do = cj - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(do)
	bD = f + 132
	dp = do & 255
	dq = *(*int32)(unsafe.Add(a, uint32(bD+dp<<2)))
	if dp != 0 {
		goto cY
	}
	gP = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dr = gP
	ds = dq
	dt = bD
cZ:
	du = dr + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = du
	dx = du
	dy = ds
	dz = dt
c0:
	F = dx
	D = dy
	bE = base.B2i32(l != 2)
	ck = dz
	goto ae
cY:
	dv = 2
	dw = cj - dv
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dw)
	gQ = *(*int32)(unsafe.Add(a, uint32(bD+dw&255<<(uint(dv)%32))))
	dx = gQ
	dy = dq
	dz = bD
	goto c0
cX:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dn = gO + 1
	dr = dn
	ds = dn
	dt = Q
	goto cZ
af:
	if bE != 0 {
		dS = bE
		co = ck
		a8 = N
		goto aE
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a2 = base.B2i32(i < gT)
	a3 = gS
	goto ag
ah:
	dA = gU
	goto ai
aj:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(k == 5) != 0 {
		goto c1
	}
	cl = a2
c2:
	gY = m.G1
	if gY == 0 {
		dG = cl
		dH = N
		goto an
	}
	dB = cl
	goto ak
c1:
	m.StepsLeft = d - 1
	gW = Fn2482(m, b, 136, a3, D, 0)
	a = m.M
	d = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = a2
		t = a3
		u = e
		v = h
		w = g
		x = N
		y = j
		z = i
		A = 5
		goto a
	}
	cl = gW
	goto c2
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	dC = i * 20
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aB = dC + g0
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aB))) = 136
	dE = aB
	dF = dC
	goto am
ao:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bF = dI
	a4 = g3
	a5 = base.B2i32(dI < g2)
	goto ap
aq:
	dJ = g4
	goto ar
as:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(k == 6) != 0 {
		goto c3
	}
	cm = bF
c4:
	g8 = m.G1
	if g8 == 0 {
		dO = cm
		a6 = a5
		goto aw
	}
	bG = cm
	goto at
c3:
	m.StepsLeft = d - 1
	g6 = Fn2482(m, b, 136, a4, F, 0)
	a = m.M
	d = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = bF
		t = a4
		u = e
		v = h
		w = g
		x = a5
		y = j
		z = i
		A = 6
		goto a
	}
	cm = g6
	goto c4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aC = dK + bG*20
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = dL
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aC))) = 136
	dM = aC
	dN = dK
	goto av
ax:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bH = dP
	a7 = base.B2i32(dP < hb)
	goto ay
az:
	dQ = hc
	goto aA
aB:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(k == 7) != 0 {
		goto c5
	}
	cn = bH
c6:
	hg = m.G1
	if hg == 0 {
		bc = cn
		aH = a7
		aq = a6
		goto g
	}
	bI = cn
	goto aC
c5:
	m.StepsLeft = d - 1
	he = Fn2482(m, b, 58, F, h, D)
	a = m.M
	d = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = bH
		t = a7
		u = e
		v = h
		w = g
		x = a6
		y = j
		z = i
		A = 7
		goto a
	}
	cn = he
	goto c6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI + 1
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = dR + bI*20
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aD))) = 58
	bc = aD
	aH = dR
	aq = a6
	goto g
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hj = base.B2i32(dT == 0)
	if dT == 0 {
		bc = hj
		aH = co
		aq = a8
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a9 = base.B2i32(i < hl)
	ba = hk
	goto aG
aH:
	dU = hm
	goto aI
aJ:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(k == 8) != 0 {
		goto c7
	}
	cp = a9
c8:
	hq = m.G1
	if hq == 0 {
		d0 = cp
		d1 = a8
		goto aN
	}
	dV = cp
	goto aK
c7:
	m.StepsLeft = d - 1
	ho = Fn2482(m, b, 136, ba, D, 0)
	a = m.M
	d = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = a9
		t = ba
		u = e
		v = h
		w = g
		x = a8
		y = j
		z = i
		A = 8
		goto a
	}
	cp = ho
	goto c8
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	dW = i * 20
	hs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aE = dW + hs
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(aE))) = 136
	dY = aE
	dZ = dW
	goto aM
aO:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = d2
	aF = hv
	bb = base.B2i32(d2 < hu)
	goto aP
aQ:
	d3 = hw
	goto aR
aS:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(k == 9) != 0 {
		goto c9
	}
	cq = bJ
da:
	hA = m.G1
	if hA == 0 {
		bc = cq
		aH = aF
		aq = bb
		goto g
	}
	bK = cq
	goto aT
c9:
	m.StepsLeft = d - 1
	hy = Fn2482(m, b, 58, aF, h, D)
	a = m.M
	d = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = bJ
		t = aF
		u = e
		v = h
		w = g
		x = bb
		y = j
		z = i
		A = 9
		goto a
	}
	cq = hy
	goto da
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = d4 + bK*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = 58
	d5 = aG
	d6 = d4
	goto aV
aW:
	hD = base.B2i32(D == 0)
	if D == 0 {
		cr = hD
		be = aH
		goto l
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	hE = base.B2i32(7 < uint32(bd))
	if 7 < uint32(bd) {
		cr = bd
		be = hE
		goto l
	}
	d7 = bd + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(d7)
	d8 = f + bd<<2
	*(*int32)(unsafe.Add(a, uint32(d8)+132)) = D
	cr = d8
	be = d7
l:
	hF = base.B2i32(F == 0)
	if F == 0 {
		aI = F
		T = hF
		ad = cr
		U = be
		R = aq
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	hG = base.B2i32(7 < uint32(bf))
	if 7 < uint32(bf) {
		aI = F
		T = bf
		ad = hG
		U = be
		R = aq
		goto d
	}
	d9 = bf + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(d9)
	ea = f + bf<<2
	*(*int32)(unsafe.Add(a, uint32(ea)+132)) = F
	eb = ea
	ec = d9
	ed = be
	goto aX
aY:
	bg = aI
	goto aZ
a0:
	switch bg {
	case 0:
	case 1:
		ee = bg
		ef = ad
		goto a4
	default:
		em = bg
		en = T
		eo = ad
		ct = U
		cu = R
		goto bj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bL = hK
	bM = hJ
	goto a1
a2:
	m.StepsLeft = d - 1
	Fn3375(m, c)
	a = m.M
	d = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		n = c
		o = l
		p = bL
		q = B
		r = T
		s = bM
		t = U
		u = e
		v = h
		w = g
		x = R
		y = j
		z = i
		A = 10
		goto a
	}
	goto a3
a5:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+88))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ae = hQ
	aJ = eg
	ar = hP
	bN = base.B2i32(eg == 0)
	goto a6
a7:
	if bN != 0 {
		ek = aJ
		bP = bN
		bQ = R
		goto be
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aK = eh
	aL = base.B2i32(eh < hS)
	goto a8
a9:
	ei = hT
	goto ba
bb:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(k == 11) != 0 {
		goto db
	}
	cs = aJ
dc:
	hX = m.G1
	if hX == 0 {
		C = ae
		at = cs
		G = ar
		au = aK
		I = aL
		goto b
	}
	bO = cs
	goto bc
db:
	ej = 1
	m.StepsLeft = d - 1
	hV = Fn2482(m, b, 87, aJ, ej, 0)
	a = m.M
	d = m.StepsLeft
	hW = m.G1
	if hW == ej {
		n = c
		o = l
		p = ae
		q = B
		r = aJ
		s = ar
		t = aK
		u = e
		v = h
		w = g
		x = aL
		y = j
		z = i
		A = 11
		goto a
	}
	cs = hV
	goto dc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bh = hZ + aK*20
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bh))) = 87
	C = ae
	at = bO
	G = ar
	au = bh
	I = aL
	goto b
bf:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = h1
	goto bg
bh:
	el = 1
	m.StepsLeft = d - 1
	Fn3437(m, c, e, ae, el, bi)
	a = m.M
	d = m.StepsLeft
	h3 = m.G1
	if h3 == el {
		n = c
		o = l
		p = ae
		q = B
		r = bi
		s = ar
		t = bP
		u = e
		v = h
		w = g
		x = bQ
		y = j
		z = i
		A = 12
		goto a
	}
	goto bi
bk:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	as = h8
	bR = base.B2i32(h7 == 0)
	aM = h6
	goto bl
bm:
	if bR != 0 {
		es = bR
		cw = ct
		cx = cu
		goto bt
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bj = ib
	aN = ep
	aO = base.B2i32(ep < ia)
	goto bn
bo:
	eq = ic
	goto bp
bq:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(k == 13) != 0 {
		goto dd
	}
	cv = bj
de:
	ih = m.G1
	if ih == 0 {
		C = as
		at = cv
		G = aM
		au = aN
		I = aO
		goto b
	}
	bS = cv
	goto br
dd:
	er = 1
	m.StepsLeft = d - 1
	ie = Fn2482(m, b, 87, bj, er, 0)
	a = m.M
	d = m.StepsLeft
	ig = m.G1
	if ig == er {
		n = c
		o = l
		p = as
		q = B
		r = bj
		s = aM
		t = aN
		u = e
		v = h
		w = g
		x = aO
		y = j
		z = i
		A = 13
		goto a
	}
	cv = ie
	goto de
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN + 1
	ij = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bk = ij + aN*20
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bk))) = 87
	C = as
	at = bS
	G = aM
	au = bk
	I = aO
	goto b
bu:
	il = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = il
	goto bv
bw:
	m.StepsLeft = d - 1
	Fn3437(m, c, e, as, 0, bT)
	a = m.M
	d = m.StepsLeft
	in = m.G1
	if in == 1 {
		n = c
		o = l
		p = as
		q = B
		r = bT
		s = aM
		t = cw
		u = e
		v = h
		w = g
		x = cx
		y = j
		z = i
		A = 14
		goto a
	}
	goto bx
by:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+108))
	et = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bU = base.B2i32(et != l)
	af = ip
	bl = et
	goto bz
bA:
	if bU != 0 {
		cz = bU
		V = af
		av = bl
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bm = base.B2i32(af < ir)
	goto bB
bC:
	eu = is
	goto bD
bE:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(k == 15) != 0 {
		goto df
	}
	cy = bm
dg:
	iw = m.G1
	if iw == 0 {
		eA = cy
		eB = af
		goto bI
	}
	ew = cy
	goto bF
df:
	ev = 0
	m.StepsLeft = d - 1
	iu = Fn2482(m, b, 131, C, ev, ev)
	a = m.M
	d = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		n = c
		o = bm
		p = C
		q = B
		r = af
		s = G
		t = bl
		u = e
		v = h
		w = g
		x = I
		y = j
		z = i
		A = 15
		goto a
	}
	cy = iu
	goto dg
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 1
	ex = af * 20
	iy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = ex + iy
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(bn))) = 131
	ey = bn
	ez = ex
	goto bH
bJ:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iA = base.B2i32(bo <= 0)
	if bo <= 0 {
		cz = iA
		V = bo
		av = bl
		goto i
	}
	eC = bo * 20
	iB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eD = eC + iB - 18
	iC = 2
	*(*uint16)(unsafe.Add(a, uint32(eD))) = uint16(iC)
	eE = eD
	eF = bo
	eG = eC
	goto bK
bL:
	bV = cz
	goto bM
bN:
	if bV != 0 {
		eQ = bV
		eR = B
		aw = V
		W = h
		goto b1
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bp = base.B2i32(V < iF)
	ag = V + 2
	goto bO
bP:
	eH = iG
	goto bQ
bR:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(k == 16) != 0 {
		goto dh
	}
	cA = bp
di:
	iK = m.G1
	if iK == 0 {
		eN = cA
		bq = B
		goto bV
	}
	eI = cA
	goto bS
dh:
	m.StepsLeft = d - 1
	iI = Fn2482(m, b, 39, C, ag, 0)
	a = m.M
	d = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		n = c
		o = bp
		p = C
		q = B
		r = V
		s = G
		t = av
		u = e
		v = ag
		w = g
		x = I
		y = j
		z = i
		A = 16
		goto a
	}
	cA = iI
	goto di
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	eJ = V * 20
	iM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aP = eJ + iM
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aP))) = 39
	eL = aP
	eM = eJ
	goto bU
bW:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eP = base.B2i32(bW < eO)
	if bW < eO {
		e4 = eP
		e5 = bq
		b2 = bW
		e6 = av
		e7 = ag
		goto cj
	}
	bX = eP
	cB = bW
	goto bX
bY:
	cC = 0
	m.StepsLeft = d - 1
	iP = Fn2482(m, b, 9, cC, cC, cC)
	a = m.M
	d = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		n = c
		o = bX
		p = C
		q = bq
		r = cB
		s = G
		t = av
		u = e
		v = ag
		w = g
		x = I
		y = j
		z = i
		A = 17
		goto a
	}
	cD = iP
	goto bZ
b2:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eS = aw + 1
	bY = eS
	aQ = eS + base.B2i32(g != 77)
	ah = base.B2i32(aw < iT)
	goto b3
b4:
	eT = iU
	goto b5
b6:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(k == 18) != 0 {
		goto dj
	}
	cE = bY
dk:
	iY = m.G1
	if iY == 0 {
		eY = cE
		eZ = aw
		goto ca
	}
	cF = cE
	goto b7
dj:
	m.StepsLeft = d - 1
	iW = Fn2482(m, b, 39, C, aQ, 0)
	a = m.M
	d = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		n = c
		o = bY
		p = C
		q = aQ
		r = aw
		s = G
		t = ah
		u = e
		v = W
		w = g
		x = I
		y = j
		z = i
		A = 18
		goto a
	}
	cE = iW
	goto dk
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	eU = aw * 20
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = eU + i0
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = eV
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eV
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aR))) = 39
	eW = aR
	eX = eU
	goto b9
cb:
	e0 = 0
	i2 = base.B2i32(g == 77)
	if g == 77 {
		ax = c
		ai = i2
		aj = aQ
		S = e0
		ak = ah
		al = W
		am = g
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = e1
	aS = base.B2i32(e1 < i3)
	cG = e0
	goto cc
cd:
	if aS != 0 {
		b1 = bZ
		e3 = cG
		goto ch
	}
	b0 = 0
	goto ce
cf:
	e2 = 0
	m.StepsLeft = d - 1
	i6 = Fn2482(m, b, 9, e2, W, e2)
	a = m.M
	d = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		n = c
		o = bZ
		p = C
		q = aS
		r = b0
		s = G
		t = ah
		u = e
		v = W
		w = g
		x = I
		y = j
		z = i
		A = 19
		goto a
	}
	cH = i6
	goto cg
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1 + 1
	cI = 0
	ja = *(*int32)(unsafe.Add(a, uint32(b)+104))
	br = ja + b1*20
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(br))) = 9
	cN = br
	X = aS
	Y = cI
	Z = ah
	aa = W
	goto j
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2 + 1
	jc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bs = jc + b2*20
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(bs)+1)) = fB
	jd = 9
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(jd)
	*(*int64)(unsafe.Add(a, uint32(bs)+9)) = fB
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = 0
	e8 = bs
	goto cl
cm:
	fa = base.B2i32(g == 77)
	if g == 77 {
		ax = c
		ai = fa
		aj = cJ
		S = cK
		ak = cL
		al = cM
		am = g
		goto c
	}
	fb = fa
	goto cn
co:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fc == 0 {
		goto dl
	}
	ab = *(*int32)(unsafe.Add(a, uint32(fc)))
	switch ab {
	case 0:
		aT = ab
		aU = ab
		goto e
	case 1:
		goto dm
	default:
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ab <= fj {
		goto dn
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ab + fl
	aT = fl + 1
	aU = ab
e:
	K = aT
	P = aU
	goto cp
dl:
	fd = 0
	aT = fd
	aU = fd
	goto e
dm:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if fe != 0 {
		fh = 1
		fi = fe - fh
		*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fi)
		jh = *(*int32)(unsafe.Add(a, uint32(f+fi&255<<2)+132))
		aT = jh
		aU = fh
		goto e
	}
	ff = 1
	jg = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fg = jg + ff
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = fg
	aT = fg
	aU = ff
	goto e
dn:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = fj - ab
	fk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ab + fk
	aT = fk
	aU = ab
	goto e
cq:
	m.StepsLeft = d - 1
	Fn3436(m, c, C, K)
	a = m.M
	d = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		n = c
		o = K
		p = C
		q = X
		r = Y
		s = G
		t = Z
		u = e
		v = aa
		w = P
		x = I
		y = j
		z = i
		A = 20
		goto a
	}
	goto cr
cs:
	jl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = jl
	goto ct
cu:
	m.StepsLeft = d - 1
	Fn3376(m, f, b3, K, G, i)
	a = m.M
	d = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		n = b3
		o = K
		p = C
		q = X
		r = Y
		s = G
		t = Z
		u = e
		v = aa
		w = P
		x = I
		y = j
		z = i
		A = 21
		goto a
	}
	goto cv
cw:
	if P == 1 {
		goto do
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fo = base.B2i32(P <= fn)
	if P <= fn {
		ax = fo
		ai = K
		aj = X
		S = Y
		ak = Z
		al = aa
		am = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
	fp = fo
	goto cx
do:
	jp = base.B2i32(K == 0)
	if K == 0 {
		ax = jp
		ai = K
		aj = X
		S = Y
		ak = Z
		al = aa
		am = P
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if 7 < uint32(b4) {
		ax = b4
		ai = K
		aj = X
		S = Y
		ak = Z
		al = aa
		am = P
		goto c
	}
	jq = b4 + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(jq)
	fm = f + b4<<2
	*(*int32)(unsafe.Add(a, uint32(fm)+132)) = K
	ax = fm
	ai = K
	aj = X
	S = Y
	ak = Z
	al = aa
	am = P
	goto c
cy:
	b5 = ax
	goto cz
cA:
	if b5 != 0 {
		cP = b5
		b8 = ai
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = fq
	bt = base.B2i32(fq < jt)
	goto cB
cC:
	fr = ju
	goto cD
cE:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(k == 22) != 0 {
		goto dp
	}
	cO = b6
dq:
	jy = m.G1
	if jy == 0 {
		cP = cO
		b8 = bt
		goto k
	}
	b7 = cO
	goto cF
dp:
	fs = 0
	m.StepsLeft = d - 1
	jw = Fn2482(m, b, 9, fs, j, fs)
	a = m.M
	d = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		n = b6
		o = bt
		p = C
		q = aj
		r = S
		s = G
		t = ak
		u = e
		v = al
		w = am
		x = I
		y = j
		z = i
		A = 22
		goto a
	}
	cO = jw
	goto dq
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7 + 1
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = ft + b7*20
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(bu))) = 9
	fv = bu
	fw = ft
	goto cH
cI:
	b9 = cP
	ca = e
	fy = b8
	goto cJ
cK:
	fz = jA
	goto cL
cM:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(k == 23) != 0 {
		goto dr
	}
ds:
	jG = m.G1
	if jG == 0 {
		goto dt
	}
	goto cN
dr:
	m.StepsLeft = d - 1
	Fn3235(m, b9, b, ca)
	a = m.M
	d = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		n = b9
		o = b8
		p = C
		q = aj
		r = S
		s = G
		t = ak
		u = ca
		v = al
		w = am
		x = I
		y = j
		z = i
		A = 23
		goto a
	}
	goto ds
dt:
	m.StepsLeft = d
	return S
cO:
	jI = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(jI+ca<<2))) = jJ
	goto cP
cR:
	m.StepsLeft = d
	return fA
}
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, i1, i2, i3, i4, i5, S, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, es, et, eu, ev, f0, f1, f2, ew, ex, f3, jg, jh, ji, jj, jk int32
	var jl, jm, c, jn, f4, b9, jo, f5, f6, f7, f8, f9, r, ga, gb, w int32
	var T, ca, bn, bo, bp, al, z, x, jp, ax, jq, cb, gc, gd, cc, jr int32
	var ey, ez, bq, js, cd, am, U, V, jt, ju, ge, jv, jw, gf, aa, jx int32
	var jy, gg, gh, jz, ce, cf, jA, gi, gj, gk, jB, cg, eA, eB, jC, gl int32
	var jD, jE, ay, gm, eC, jF, jG, jH, ch, ci, jI, gn, jJ, jK, cj, jL int32
	var br, ck, jM, jN, jO, jP, ab, az, gp, eD, cl, bs, bt, jQ, jR, cm int32
	var jS, jT, jU, cn, jV, co, gq, jW, jX, jY, jZ, cp, cq, cr, j0, j1 int32
	var j2, gr, y, E, cs, ct, aL, aM, D, j3, gs, cu, bu, j4, j5, j6 int32
	var j7, gt, eE, j8, aN, ac, j9, cv, gu, gv, cw, ka, eF, kb, bv, kc int32
	var aA, bw, cx, eG, aO, kd, ke, kf, kg, gw, aP, kh, cy, gx, gy, cz int32
	var ki, eH, eI, bx, kj, by, cA, cB, cC, kk, kl, km, kn, gz, cD, ko int32
	var gA, cE, gB, gC, gD, gE, F, I, ad, ae, af, W, J, K, X, kp int32
	var gF, aB, kq, aQ, gG, gH, cF, kr, eJ, eK, cG, gI, eL, eM, eN, eO int32
	var eP, eQ, cH, eR, eS, eT, ks, kt, ku, gJ, q, A, eU, v, bz, aR int32
	var p, bA, aS, kv, cI, kw, gK, kx, gL, bB, cJ, aT, ky, gM, kz, kA int32
	var cK, aU, bC, bD, gN, kB, kC, eV, kD, kE, kF, kG, kH, eW, kI, kJ int32
	var kK, bE, gO, gP, kL, kM, kN, kO, kP, kQ, kR, gQ, kS, gR, kT, cL int32
	var cM, kU, gS, eX, kV, kW, aC, kX, eY, gT, kY, gU, gV, kZ, k0, k1 int32
	var k2, k3, k4, eZ, k5, k6, k7, gW, k8, gX, cN, k9, la, lb, lc, ld int32
	var le, e0, lf, lg, lh, cO, e1, cP, li, lj, lk, ll, lm, ln, lo, e2 int32
	var lp, gY, lq, lr, ls, gZ, lt, lu, g0, lv, lw, lx, ly, lz, lA, e3 int32
	var lB, lC, lD, g1, lE, g2, g3, g4, cQ, cR, lF, lG, lH, bF, bG, lI int32
	var lJ, lK, g5, bH, L, N, O, lL, lM, g6, lN, lO, cS, lP, cT, lQ int32
	var lR, lS, lT, lU, aV, lV, lW, lX, lY, lZ, l4, aW, cU, aX, g7, g8 int32
	var cV, l5, l6, l7, l8, l9, ma, mb, bI, mc, md, g9, aY, bJ, me, ha int32
	var mf, hb, mg, mh, e4, mi, hc, mj, mk, cW, ml, mm, hd, mn, he, cX int32
	var mo, hf, bK, cY, mp, mq, mr, e5, ms, mt, hg, e6, hh, hi, mu, mv int32
	var mw, mx, cZ, c0, c1, c2, c3, my, mz, mA, mB, mC, mD, aZ, mE, mF int32
	var mG, hj, mH, an, mI, mJ, mK, c4, c5, mL, mM, mN, mO, mP, mQ, hk int32
	var mR, mS, c6, e7, mT, mU, mV, mW, mX, mY, mZ, m0, hl, m1, m2, hm int32
	var m3, m4, m5, m6, m7, m8, m9, hn, na, nb, nc, ho, nd, a0, hp, ne int32
	var ao, nf, ng, nh, ni, hq, e8, nj, c7, nk, nl, nm, nn, hr, a1, no int32
	var c8, c9, P, aD, ap, aq, ar, np, nq, bL, nr, hs, ns, nt, da, db int32
	var nu, nv, nw, Y, dc, nx, ht, ny, nz, nA, nB, nC, nD, dd, de, df int32
	var nE, nF, nG, hu, e9, fa, fb, fc, fd, fe, ff, fg, as, dg, hv, fh int32
	var fi, dh, fj, di, nH, nI, dj, hw, nJ, hx, hy, nK, nL, dk, dl, t int32
	var nM, nN, nO, nP, nQ, nR, fk, nS, nT, nU, dm, fl, dn, nV, nW, nX int32
	var nY, nZ, n0, n1, fm, n2, hz, n3, n4, n5, hA, n6, n7, hB, n8, n9 int32
	var oa, ob, oc, od, fn, oe, of, og, hC, oh, hD, d, u, fo, fp, do int32
	var dp, Q, oi, hE, dq, aE, oj, dr, hF, hG, ds, ok, fq, fr, bM, ol int32
	var dt, bN, du, dv, om, on, oo, op, hH, a2, oq, or, dw, hI, hJ, dx int32
	var os, fs, a3, ot, bO, ou, bP, aF, dy, ft, ov, ow, ox, oy, hK, a4 int32
	var oz, dz, hL, hM, dA, oA, fu, fv, bQ, oB, dB, bR, dC, dD, oC, oD int32
	var oE, oF, hN, bS, oG, hO, hP, hQ, ag, ah, ai, B, C, oH, hR, dE int32
	var hS, oI, hT, fw, fx, bT, dF, oJ, oK, oL, hU, oM, oN, dG, oO, oP int32
	var oQ, hV, oR, dH, hW, oS, fy, hX, dI, fz, dJ, hY, hZ, fA, at, s int32
	var G, oT, dK, oU, dL, oV, oW, bU, dM, oX, h0, oY, oZ, h1, bV, o0 int32
	var dN, o1, h2, o2, o3, dO, o4, dP, o5, o6, o7, o8, o9, a5, pa, pb int32
	var pc, pd, pe, pf, a6, dQ, a7, h3, h4, dR, pg, ph, pi, pj, pk, pl int32
	var pm, bW, pn, po, h5, a8, bX, pp, h6, pq, h7, pr, ps, fB, pt, h8 int32
	var pu, pv, dS, pw, px, h9, py, ia, dT, pz, ib, bY, dU, pA, pB, pC int32
	var fC, pD, pE, ic, fD, id, ie, pF, pG, pH, pI, dV, dW, dX, dY, dZ int32
	var pJ, pK, pL, pM, pN, pO, a9, pP, pQ, pR, ig, pS, au, pT, pU, pV int32
	var d0, d1, pW, pX, pY, pZ, p0, p1, ih, p2, p3, d2, fE, p4, p5, p6 int32
	var p7, p8, p9, qa, qb, ii, qc, qd, ij, qe, qf, qg, qh, qi, qj, qk int32
	var ik, ql, qm, qn, il, qo, ba, im, qp, av, qq, qr, qs, qt, in, fF int32
	var qu, d3, qv, qw, qx, qy, io, aj, qz, qA, ip, fG, fH, fI, qB, qC int32
	var iq, d4, bb, d5, qD, qE, qF, d6, d7, qG, qH, qI, d8, d9, ea, bZ int32
	var eb, ec, ed, qJ, qK, qL, ir, H, bc, is, ee, bd, be, b0, qM, it int32
	var qN, qO, ef, qP, qQ, qR, iu, qS, qT, qU, qV, eg, b1, b2, qW, qX int32
	var qY, fJ, qZ, ak, b3, bf, bg, bh, bi, bj, bk, q0, q1, eh, q2, q3 int32
	var q4, ei, ej, q5, iv, q6, q7, iw, ix, iy, q8, iz, q9, iA, iB, iC int32
	var ek, fK, fL, fM, el, fN, fO, fP, fQ, ra, iD, fR, iE, iF, iG, iH int32
	var fS, iI, iJ, fT, rb, R, aG, b4, b5, bl, bm, aH, aI, aJ, rc, rd int32
	var em, re, rf, iK, rg, b6, en, b7, eo, rh, ri, fU, rj, rk, rl, rm int32
	var rn, fV, ro, rp, rq, b8, iL, iM, rr, rs, rt, ru, rv, rw, rx, iN int32
	var ry, iO, rz, ep, eq, rA, iP, fW, rB, rC, aK, rD, fX, iQ, rE, iR int32
	var iS, rF, rG, rH, rI, rJ, rK, fY, rL, rM, rN, iT, rO, iU, iV, er int32
	var rP, iW, fZ, rQ, rR, rS, iX, iY, iZ, i0, rT, e, f, g, h, i int32
	var j, k, l, n, o, rU, rV, rW, rX, rY, rZ, Z, r0, r1, r2 int32
	var r3 int64
	_, _ = ls, n5
	aw = 0
	i1 = m.G1
	if i1 == 2 {
		goto C
	}
	es = l0
	et = l1
	eu = l2
	ev = l3
	f0 = aw
	f1 = aw
	f2 = aw
	ew = aw
	ex = aw
	f3 = aw
D:
	jg = m.G1
	if jg == 2 {
		goto E
	}
	c = aw
F:
	jn = m.G1
	if jn == 0 {
		goto G
	}
	f8 = ev
	f9 = f0
	r = f1
	ga = ew
	gb = ex
H:
	w = es
	T = et
	ca = eu
	bn = f8
	bo = f9
	bp = f2
	al = ga
	z = gb
	x = f3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = m.G1
	if jp == 0 {
		goto I
	}
	cd = ca
	am = bn
	U = bo
	V = bp
J:
	jt = m.G1
	if jt|cd == 0 {
		aa = am >> 1
		goto K
	}
	ju = m.G1
	ge = 0
	if base.B2i32(ju == ge)|base.B2i32(c == ge) != 0 {
		goto L
	}
	gf = al
M:
	aa = gf
K:
	jx = m.G1
	if jx == 0 {
		goto N
	}
	ce = T
	cf = cd
O:
	jA = m.G1
	if jA == 0 {
		goto P
	}
	cg = w
	eA = ce
	eB = am
Q:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 1) != 0 {
		goto R
	}
S:
	jE = m.G1
	if jE == 0 {
		goto T
	}
	ay = cg
	gm = eA
	eC = eB
U:
	jF = m.G1
	if jF == 0 {
		goto V
	}
	ch = gm
	ci = cf
W:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(c == 2) != 0 {
		goto X
	}
	cj = ch
Y:
	jL = m.G1
	if jL == 0 {
		goto Z
	}
	br = ci
	ck = eC
aa:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(c == 3) != 0 {
		goto ab
	}
ac:
	jO = m.G1
	if jO == 0 {
		goto ad
	}
	ab = ay
	az = cj
	gp = br
	eD = ck
	cl = U
	bs = V
	bt = aa
ae:
	jQ = m.G1
	if jQ == 0 {
		goto af
	}
	cm = gp
ag:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(c == 4) != 0 {
		goto ah
	}
	cn = eD
ai:
	jV = m.G1
	if jV == 0 {
		goto aj
	}
	cp = cm
	cq = cn
	cr = cl
ak:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(c == 5) != 0 {
		goto al
	}
	gr = cp
am:
	y = ab
	E = az
	cs = gr
	ct = cq
	aL = cr
	aM = bs
	D = bt
h:
	j3 = m.G1
	if j3 == 0 {
		goto an
	}
	cu = cs
	bu = ct
ao:
	j4 = m.G1
	if j4|cu == 0 {
		eE = bu >> 1
		goto ap
	}
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 6) != 0 {
		goto aq
	}
	gt = bu
ar:
	eE = gt
ap:
	j8 = m.G1
	if j8 == 0 {
		goto as
	}
	aA = cu
	bw = eE
	cx = aL
	eG = aM
	aO = z
at:
	kd = m.G1
	if kd|cx == 0 {
		aP = bw >> 1
		goto au
	}
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(c == 7) != 0 {
		goto av
	}
	gw = bw
aw:
	aP = gw
au:
	kh = m.G1
	if kh == 0 {
		goto ax
	}
	by = aA
	cA = cx
	cB = eG
	cC = x
ay:
	kk = m.G1
	if kk|cA == 0 {
		cD = by >> 1
		goto az
	}
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(c == 8) != 0 {
		goto aA
	}
	gz = by
aB:
	cD = gz
az:
	ko = m.G1
	if ko == 0 {
		goto aC
	}
	gC = cD
	gD = cA
	gE = aO
aD:
	F = y
	I = E
	ad = gC
	ae = aP
	af = gD
	W = cB
	J = D
	K = gE
	X = cC
b:
	kp = m.G1
	if kp == 0 {
		goto aE
	}
	eQ = ad
	cH = ae
	eR = af
	eS = W
	eT = X
aF:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(c == 9) != 0 {
		goto aG
	}
	gJ = cH
aH:
	q = F
	A = I
	eU = eQ
	v = gJ
	bz = eR
	aR = eS
	p = J
	bA = K
	aS = eT
l:
	kv = m.G1
	if kv != 0 {
		goto aI
	}
	cI = base.B2i32(v <= 0)
aJ:
	kw = m.G1
	if kw == 0 {
		goto aK
	}
	bB = cI
	cJ = bz
	aT = bA
aL:
	ky = m.G1
	if ky == 0 {
		goto aM
	}
	cK = bB
	aU = cJ
	bC = aR
	bD = aS
aN:
	gN = 1
	kB = m.G1
	if kB|cK == 0 {
		cN = aU<<(uint(gN)%32) | gN
		goto aO
	}
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(c == 10) != 0 {
		goto aP
	}
	gX = cK
aQ:
	cN = gX
aO:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(c == 11) != 0 {
		goto aR
	}
	g2 = cN
aS:
	g3 = g2
	g4 = aU
	cQ = bC
	cR = bD
aT:
	lF = m.G1
	if lF == 0 {
		goto aU
	}
	bF = g3
	bG = g4
aV:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(c == 12) != 0 {
		goto aW
	}
aX:
	lK = m.G1
	if lK == 0 {
		R = q
		aG = A
		b4 = bF
		b5 = v
		bl = bG
		bm = cQ
		aH = p
		aI = aT
		aJ = cR
		goto d
	}
	g5 = bF
	bH = bG
	L = cQ
	N = aT
	O = cR
aY:
	lL = m.G1
	if lL == 0 {
		goto aZ
	}
	cS = g5
a0:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(c == 13) != 0 {
		goto a1
	}
	an = v
a2:
	mI = m.G1
	if mI == 0 {
		goto a3
	}
	c4 = cS
	c5 = bH
a4:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(c == 14) != 0 {
		goto a5
	}
	a0 = c4
a6:
	hp = 1
	ne = m.G1
	if ne != 0 {
		goto a7
	}
	ao = base.B2i32(a0&hp == 0)
a8:
	nf = m.G1
	if ao|nf == 0 {
		e8 = a0 >> (uint(hp) % 32)
		goto a9
	}
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(c == 15) != 0 {
		goto ba
	}
	hq = a0
bb:
	e8 = hq
a9:
	nj = m.G1
	if nj == 0 {
		goto bc
	}
	c7 = e8
bd:
	nk = m.G1
	if nk|c7 != 0 {
		goto be
	}
	a1 = an >> 1
bf:
	no = m.G1
	if no == 0 {
		goto bg
	}
	c9 = c7
	P = a1
	aD = ao
	ap = L
	aq = N
	ar = O
i:
	np = m.G1
	if np == 0 {
		goto bh
	}
	bL = c9
bi:
	nr = m.G1
	if nr == 0 {
		goto bj
	}
	da = q
	db = A
bk:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(c == 17) != 0 {
		goto bl
	}
bm:
	nw = m.G1
	if nw == 0 {
		goto bn
	}
	Y = da
	dc = db
bo:
	nx = m.G1
	if nx == 0 {
		goto bp
	}
	dd = bL
	de = P
	df = aD
bq:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(c == 18) != 0 {
		goto br
	}
	hu = dd
bs:
	e9 = Y
	fa = dc
	fb = hu
	fc = de
	fd = df
	fe = ap
	ff = aq
	fg = ar
m:
	as = e9
	dg = fa
	hv = fb
	fh = fc
	fi = fd
	dh = fe
	fj = ff
	di = fg
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = m.G1
	if nH == 0 {
		goto bu
	}
	dk = hv
	dl = fh
	t = fj
bv:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(c == 19) != 0 {
		goto bw
	}
	hD = dk
bx:
	d = as
	u = dg
	fo = hD
	fp = dl
	do = fi
	dp = dh
	Q = di
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = m.G1
	if oi == 0 {
		goto by
	}
	dq = fo
	aE = fp
bz:
	oj = m.G1
	if oj == 0 {
		goto bA
	}
	dt = dq
	bN = aE
	du = do
	dv = dp
bB:
	om = m.G1
	if om|dt == 0 {
		a2 = bN >> 1
		goto bC
	}
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(c == 20) != 0 {
		goto bD
	}
	hH = bN
bE:
	a2 = hH
bC:
	oq = m.G1
	if oq == 0 {
		goto bF
	}
	bP = dt
	aF = a2
	dy = du
	ft = dv
bG:
	ov = m.G1
	if ov|dy == 0 {
		a4 = bP >> 1
		goto bH
	}
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(c == 21) != 0 {
		goto bI
	}
	hK = ft
bJ:
	a4 = hK
bH:
	oz = m.G1
	if oz == 0 {
		goto bK
	}
	dB = bP
	bR = aF
	dC = dy
	dD = Q
bL:
	oC = m.G1
	if oC|dB == 0 {
		bS = bR >> 1
		goto bM
	}
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(c == 22) != 0 {
		goto bN
	}
	hN = bR
bO:
	bS = hN
bM:
	oG = m.G1
	if oG == 0 {
		goto bP
	}
	hQ = dB
bQ:
	ag = hQ
	ah = bS
	ai = dC
	B = a4
	C = dD
c:
	oH = m.G1
	if oH == 0 {
		goto bR
	}
	fx = ag
	bT = ah
	dF = ai
bS:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(c == 23) != 0 {
		goto bT
	}
	hU = fx
bU:
	oM = m.G1
	if oM == 0 {
		goto bV
	}
	dG = hU
bW:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(c == 24) != 0 {
		goto bX
	}
	hV = dG
bY:
	oR = m.G1
	if oR == 0 {
		goto bZ
	}
	hZ = hV
	fA = bT
	at = dF
	s = B
	G = C
b0:
	oT = m.G1
	if oT != 0 {
		goto b1
	}
	dK = base.B2i32(s <= 0)
b2:
	oU = m.G1
	if oU == 0 {
		goto b3
	}
	bU = dK
	dM = fA
b4:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(c == 25) != 0 {
		goto b5
	}
b6:
	oZ = m.G1
	if oZ == 0 {
		R = d
		aG = u
		b4 = bU
		b5 = dM
		bl = at
		bm = s
		aH = p
		aI = t
		aJ = G
		goto d
	}
	h1 = bU
	bV = dM
b7:
	o0 = m.G1
	if o0 != 0 {
		goto b8
	}
	dN = base.B2i32(0 <= s)
b9:
	o1 = m.G1
	if o1 == 0 {
		goto ca
	}
	dO = dN
cb:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(c == 26) != 0 {
		goto cc
	}
	au = bV
cd:
	pT = m.G1
	if pT == 0 {
		goto ce
	}
	d0 = dO
	d1 = at
cf:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(c == 27) != 0 {
		goto cg
	}
	ba = d0
ch:
	im = 1
	qp = m.G1
	if qp != 0 {
		goto ci
	}
	av = base.B2i32(ba&im == 0)
cj:
	qq = m.G1
	if av|qq == 0 {
		fF = ba >> (uint(im) % 32)
		goto ck
	}
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(c == 28) != 0 {
		goto cl
	}
	in = ba
cm:
	fF = in
ck:
	qu = m.G1
	if qu == 0 {
		goto cn
	}
	d3 = fF
co:
	qv = m.G1
	if qv|d3 != 0 {
		goto cp
	}
	aj = au >> 1
cq:
	qz = m.G1
	if qz == 0 {
		goto cr
	}
	fG = d3
	fH = aj
	fI = av
o:
	qB = m.G1
	if qB == 0 {
		goto cs
	}
	iq = fH
ct:
	d4 = fG
	bb = iq
	d5 = fI
cu:
	qD = m.G1
	if qD == 0 {
		goto cv
	}
	d6 = d
	d7 = u
cw:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(c == 30) != 0 {
		goto cx
	}
cy:
	qI = m.G1
	if qI == 0 {
		goto cz
	}
	d8 = d6
	d9 = d7
	ea = d4
	bZ = bb
	eb = d5
	ec = s
	ed = G
p:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(c == 31) != 0 {
		goto cA
	}
	ir = bZ
cB:
	H = d8
	bc = d9
	is = ea
	ee = eb
	bd = ec
	be = ed
	b0 = ir
cC:
	qM = m.G1
	if qM == 0 {
		goto cD
	}
	ef = is
cE:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(c == 32) != 0 {
		goto cF
	}
	iu = ef
cG:
	qS = m.G1
	if qS == 0 {
		goto cH
	}
	eg = iu
	b1 = b0
	b2 = ee
cI:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(c == 33) != 0 {
		goto cJ
	}
	fJ = eg
cK:
	qZ = m.G1
	if qZ == 0 {
		d = H
		u = bc
		fo = fJ
		fp = b1
		do = b2
		dp = bd
		Q = be
		goto n
	}
	ak = H
	b3 = bc
	bf = fJ
	bg = b1
	bh = b2
	bi = bd
	bj = t
	bk = be
e:
	q0 = m.G1
	if q0 == 0 {
		goto cL
	}
	eh = b3
cM:
	q2 = m.G1
	if q2 == 0 {
		goto cN
	}
	ei = eh
	ej = bf
cO:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(c == 34) != 0 {
		goto cP
	}
	iw = ei
cQ:
	ix = iw
	iy = ej
cR:
	q8 = m.G1
	if q8 == 0 {
		goto cS
	}
	iA = ix
	iB = bh
	iC = p
cT:
	ek = ak
	fK = iA
	fL = iy
	fM = bg
	el = iB
	fN = bi
	fO = iC
	fP = bj
	fQ = bk
q:
	ra = m.G1
	if ra != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ek)+108)) = el
	iD = 112
cV:
	fR = ek
	iE = fK
	iF = fL
	iG = el
	iH = fN
	fS = fO
	iI = fP
	iJ = fQ
	fT = iD
cW:
	rb = m.G1
	if rb == 0 {
		goto cX
	}
	R = fR
	aG = iE
	b4 = iF
	b5 = fT
	bl = iG
	bm = iH
	aH = fS
	aI = iI
	aJ = iJ
d:
	rc = m.G1
	if rc == 0 {
		goto cY
	}
	em = b4
cZ:
	re = m.G1
	if re == 0 {
		goto c0
	}
	b6 = em
	en = b5
	b7 = bl
	eo = bm
c1:
	rh = m.G1
	if rh|eo != 0 {
		goto c2
	}
	iV = 1
	er = b7<<(uint(iV)%32) | iV
c3:
	rP = m.G1
	if rP == 0 {
		goto c4
	}
	fZ = eo
c5:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(c == 36) != 0 {
		goto c6
	}
	iX = b6
c7:
	iY = iX
	iZ = er
	i0 = fZ
c8:
	rT = m.G1
	if rT == 0 {
		goto c9
	}
	m.StepsLeft = b
	return
C:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 40
	i5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(S)))
	i7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(S)+24))
	jc = *(*int32)(unsafe.Add(a, uint32(S)+28))
	jd = *(*int32)(unsafe.Add(a, uint32(S)+32))
	je = *(*int32)(unsafe.Add(a, uint32(S)+36))
	jf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	es = i6
	et = jf
	eu = i7
	ev = i8
	f0 = i9
	f1 = ja
	f2 = jb
	ew = jc
	ex = jd
	f3 = je
	goto D
a:
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = o
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 4
	rZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = n
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + 40
	m.StepsLeft = b
	return
E:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	c = jm
	goto F
G:
	f4 = m.G0
	b9 = f4 - 112
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+104)) = eu
	*(*int32)(unsafe.Add(a, uint32(b9)+108)) = et
	if ev == 0 {
		goto da
	}
	jo = *(*int32)(unsafe.Add(a, uint32(es)+124))
	f5 = jo
	f6 = ex
	f7 = 1
db:
	f8 = f7
	f9 = f4
	r = b9
	ga = f5
	gb = f6
	goto H
da:
	f5 = ew
	f6 = 1
	f7 = 0
	goto db
I:
	if bn != 0 {
		ab = w
		az = T
		gp = ca
		eD = bn
		cl = bo
		bs = bp
		bt = al
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+68))
	jq = base.B2i32(ax < 0)
	if ax < 0 {
		F = w
		I = T
		ad = jq
		ae = ax
		af = bo
		W = bp
		J = al
		K = z
		X = x
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(cb)))
	gd = 0
	cc = base.B2i32(gc&8192 == gd)
	if cc == gd {
		goto dc
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ey = jr
dd:
	ez = base.B2i32(ey <= ax)
	if ey <= ax {
		F = w
		I = T
		ad = cb
		ae = ax
		af = ez
		W = cc
		J = al
		K = z
		X = x
		goto b
	}
	m.StepsLeft = b - 1
	bq = Fn3994(m, cb, ax)
	a = m.M
	b = m.StepsLeft
	js = base.B2i32(bq == 2)
	if bq == 2 {
		F = w
		I = T
		ad = js
		ae = bq
		af = ez
		W = cc
		J = al
		K = z
		X = x
		goto b
	}
	cd = base.B2i32(bq&1 == 0)
	am = bq
	U = ez
	V = cc
	goto J
dc:
	ey = int32(uint32(gc)>>15) & 127
	goto dd
L:
	m.StepsLeft = b - 1
	jv = Fn7407(m, am)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		e = w
		f = T
		g = cd
		h = am
		i = U
		j = V
		k = al
		l = z
		n = x
		o = 0
		goto a
	}
	gf = jv
	goto M
N:
	jy = base.B2i32(z == 0)
	if z == 0 {
		y = w
		E = T
		cs = jy
		ct = am
		aL = U
		aM = V
		D = aa
		goto h
	}
	gg = *(*int32)(unsafe.Add(a, uint32(w)+80))
	gh = base.B2i32(gg == 1)
	if gg == 1 {
		y = w
		E = T
		cs = gh
		ct = am
		aL = U
		aM = V
		D = aa
		goto h
	}
	jz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ce = base.B2i32(jz == 0)
	cf = gh
	goto O
P:
	if ce != 0 {
		ay = w
		gm = ce
		eC = am
		goto U
	}
	gi = 124
	gj = *(*int32)(unsafe.Add(a, uint32(w)+112))
	gk = base.B2i32(gj == 0)
	if gj == 0 {
		fR = w
		iE = gk
		iF = cf
		iG = U
		iH = V
		fS = aa
		iI = z
		iJ = x
		fT = gi
		goto cW
	}
	jB = *(*int32)(unsafe.Add(a, _consts[30]))
	cg = jB
	eA = gk
	eB = gi
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, cg, 25318439, 0)
	a = m.M
	b = m.StepsLeft
	gl = 1
	jD = m.G1
	if jD == gl {
		e = cg
		f = eA
		g = cf
		h = eB
		i = U
		j = V
		k = aa
		l = z
		n = x
		o = gl
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	jG = *(*int32)(unsafe.Add(a, _consts[31]))
	jH = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ch = jH
	ci = jG
	goto W
X:
	gn = 0
	m.StepsLeft = b - 1
	jJ = Fn10834(m, ch, ci, gn, gn)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		e = ay
		f = ch
		g = ci
		h = eC
		i = U
		j = V
		k = aa
		l = z
		n = x
		o = 2
		goto a
	}
	cj = jJ
	goto Y
Z:
	br = r + 108
	ck = r + 104
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3947(m, ay, cj, br, ck)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		e = ay
		f = cj
		g = br
		h = ck
		i = U
		j = V
		k = aa
		l = z
		n = x
		o = 3
		goto a
	}
	goto ac
ad:
	jP = *(*int32)(unsafe.Add(a, uint32(r)+108))
	w = ay
	T = jP
	ca = br
	bn = 1
	bo = U
	bp = V
	al = aa
	goto k
af:
	jR = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	cm = jR
	goto ag
ah:
	m.StepsLeft = b - 1
	jT = Fn5974(m, cm, az)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		e = ab
		f = az
		g = cm
		h = eD
		i = cl
		j = bs
		k = bt
		l = z
		n = x
		o = 4
		goto a
	}
	cn = jT
	goto ai
aj:
	if cn == 2 {
		goto de
	}
	co = cn
df:
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = co
	gq = *(*int32)(unsafe.Add(a, uint32(ab)+116))
	jW = base.B2i32(gq == 0)
	if gq == 0 {
		y = ab
		E = az
		cs = jW
		ct = co
		aL = cl
		aM = bs
		D = bt
		goto h
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = az
	jY = *(*int32)(unsafe.Add(a, uint32(r)+104))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = jY
	jZ = *(*int32)(unsafe.Add(a, _consts[32]))
	cp = jX
	cq = jZ
	cr = r + 80
	goto ak
de:
	co = 3
	goto df
al:
	m.StepsLeft = b - 1
	j1 = Fn10834(m, cp, cq, 3, cr)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e = ab
		f = az
		g = cp
		h = cq
		i = cr
		j = bs
		k = bt
		l = z
		n = x
		o = 5
		goto a
	}
	gr = j1
	goto am
an:
	gs = *(*int32)(unsafe.Add(a, uint32(y)+80))
	cu = base.B2i32(gs&1 == 0)
	bu = gs
	goto ao
aq:
	m.StepsLeft = b - 1
	j6 = Fn7407(m, bu)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		e = y
		f = E
		g = cu
		h = bu
		i = aL
		j = aM
		k = D
		l = z
		n = x
		o = 6
		goto a
	}
	gt = j6
	goto ar
as:
	aN = 0
	ac = eE + D
	j9 = base.B2i32(ac < aN)
	if ac < aN {
		F = y
		I = E
		ad = ac
		ae = j9
		af = aL
		W = aM
		J = D
		K = aN
		X = x
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gu = *(*int32)(unsafe.Add(a, uint32(cv)))
	gv = 0
	cw = base.B2i32(gu&8192 == gv)
	if cw == gv {
		goto dg
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	eF = ka
dh:
	kb = base.B2i32(eF <= ac)
	if eF <= ac {
		F = y
		I = E
		ad = ac
		ae = cv
		af = kb
		W = cw
		J = D
		K = aN
		X = x
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn3994(m, cv, ac)
	a = m.M
	b = m.StepsLeft
	kc = base.B2i32(bv == 2)
	if bv == 2 {
		F = y
		I = E
		ad = ac
		ae = bv
		af = kc
		W = cw
		J = D
		K = aN
		X = x
		goto b
	}
	aA = ac
	bw = bv
	cx = base.B2i32(bv&1 == 0)
	eG = cw
	aO = aN
	goto at
dg:
	eF = int32(uint32(gu)>>15) & 127
	goto dh
av:
	m.StepsLeft = b - 1
	kf = Fn7407(m, bw)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		e = y
		f = E
		g = aA
		h = bw
		i = cx
		j = eG
		k = D
		l = aO
		n = x
		o = 7
		goto a
	}
	gw = kf
	goto aw
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gx = *(*int32)(unsafe.Add(a, uint32(cy)))
	gy = 0
	cz = base.B2i32(gx&8192 == gy)
	if cz == gy {
		goto di
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	eH = ki
dj:
	eI = base.B2i32(eH <= aA)
	if eH <= aA {
		F = y
		I = E
		ad = aA
		ae = aP
		af = cy
		W = eI
		J = D
		K = aO
		X = cz
		goto b
	}
	m.StepsLeft = b - 1
	bx = Fn3994(m, cy, aA)
	a = m.M
	b = m.StepsLeft
	kj = base.B2i32(bx == 2)
	if bx == 2 {
		F = y
		I = E
		ad = bx
		ae = aP
		af = kj
		W = eI
		J = D
		K = aO
		X = cz
		goto b
	}
	by = bx
	cA = base.B2i32(bx&1 == 0)
	cB = eI
	cC = cz
	goto ay
di:
	eH = int32(uint32(gx)>>15) & 127
	goto dj
aA:
	m.StepsLeft = b - 1
	km = Fn7407(m, by)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		e = y
		f = E
		g = by
		h = aP
		i = cA
		j = cB
		k = D
		l = aO
		n = cC
		o = 8
		goto a
	}
	gz = km
	goto aB
aC:
	gA = 0
	cE = *(*int32)(unsafe.Add(a, uint32(y)+68))
	gB = base.B2i32(cE == cD)
	if cE == cD {
		q = y
		A = E
		eU = gB
		v = aP
		bz = cE
		aR = cB
		p = D
		bA = gA
		aS = cC
		goto l
	}
	gC = gB
	gD = cE
	gE = gA
	goto aD
aE:
	gF = 2
	aB = *(*int32)(unsafe.Add(a, uint32(F)+68))
	kq = base.B2i32(aB < 0)
	if aB < 0 {
		eL = aB
		eM = gF
		eN = kq
		eO = W
		eP = X
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+28))
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gH = 0
	cF = base.B2i32(gG&8192 == gH)
	if cF == gH {
		goto dk
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	eJ = kr
dl:
	eK = base.B2i32(eJ <= aB)
	if eJ <= aB {
		eL = aB
		eM = gF
		eN = aQ
		eO = eK
		eP = cF
		goto j
	}
	m.StepsLeft = b - 1
	cG = Fn3994(m, aQ, aB)
	a = m.M
	b = m.StepsLeft
	gI = base.B2i32(cG&1 == 0)
	if cG&1 == 0 {
		eL = gI
		eM = cG
		eN = aQ
		eO = eK
		eP = cF
		goto j
	}
	q = F
	A = I
	eU = gI
	v = cG >> 1
	bz = aQ
	aR = eK
	p = J
	bA = K
	aS = cF
	goto l
j:
	eQ = eL
	cH = eM
	eR = eN
	eS = eO
	eT = eP
	goto aF
dk:
	eJ = int32(uint32(gG)>>15) & 127
	goto dl
aG:
	m.StepsLeft = b - 1
	kt = Fn7407(m, cH)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		e = F
		f = I
		g = eQ
		h = cH
		i = eR
		j = eS
		k = J
		l = K
		n = eT
		o = 9
		goto a
	}
	gJ = kt
	goto aH
aI:
	cI = eU
	goto aJ
aK:
	if cI != 0 {
		g5 = cI
		bH = bz
		L = aR
		N = bA
		O = aS
		goto aY
	}
	gK = *(*int32)(unsafe.Add(a, uint32(q)+84))
	kx = base.B2i32(gK <= v)
	if gK <= v {
		c9 = kx
		P = v
		aD = bz
		ap = aR
		aq = bA
		ar = aS
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)+96))
	bB = gL
	cJ = base.B2i32(gL <= 0)
	aT = 1
	goto aL
aM:
	if cJ != 0 {
		g3 = bB
		g4 = cJ
		cQ = aR
		cR = aS
		goto aT
	}
	gM = bB - 1
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = gM
	kz = *(*int32)(unsafe.Add(a, _consts[33]))
	kA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cK = base.B2i32(1073741824 < uint32(bB))
	aU = gM
	bC = kz
	bD = kA
	goto aN
aP:
	eV = 0
	kD = m.G1
	if kD == 2 {
		goto dm
	}
	bE = aU
	gO = eV
	gP = eV
dn:
	kL = m.G1
	if kL == 2 {
		goto do
	}
	gQ = eV
dp:
	kS = m.G1
	if kS == 0 {
		goto dq
	}
	cL = gO
	cM = gP
dr:
	kU = m.G1
	gS = 0
	if base.B2i32(kU == gS)|base.B2i32(gQ == gS) != 0 {
		goto ds
	}
	aC = cL
dt:
	kX = m.G1
	if kX == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k8 = m.G1
	if k8 == 1 {
		e = q
		f = A
		g = cK
		h = v
		i = aU
		j = bC
		k = p
		l = aT
		n = bD
		o = 10
		goto a
	}
	gX = gW
	goto aQ
dm:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 12
	kH = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(eW)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	bE = kI
	gO = kJ
	gP = kK
	goto dn
dv:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = 0
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bE
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = cM
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 12
	gW = 0
	goto r
do:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	gQ = kR
	goto dp
dq:
	gR = bE >> 31
	kT = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = kT
	cM = gR ^ bE - gR
	goto dr
ds:
	eX = 1
	m.StepsLeft = b - 1
	kV = Fn4174(m, cL, eX, eX)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == eX {
		goto dv
	}
	aC = kV
	goto dt
du:
	eY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eY&16384 != 0 {
		goto dw
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = cM
	gU = eY
	gV = 1
dx:
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = gV
	if bE < 0 {
		goto dy
	}
dz:
	gW = aC
	goto r
dw:
	gT = eY&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aC))) = gT
	gU = gT
	gV = cM
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(aC))) = gU & -8193
	goto dz
aR:
	la = m.G1
	if la == 2 {
		goto dA
	}
	cO = bD
	e1 = bC
	cP = cN
dB:
	li = m.G1
	if li == 2 {
		goto dC
	}
	e2 = 0
dD:
	lp = m.G1
	gY = 0
	if base.B2i32(lp == gY)|base.B2i32(e2 == gY) != 0 {
		goto dE
	}
dF:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(e2 == 1) != 0 {
		goto dG
	}
dH:
	lu = m.G1
	if lu == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lE = m.G1
	if lE == 1 {
		e = q
		f = A
		g = cN
		h = v
		i = aU
		j = bC
		k = p
		l = aT
		n = bD
		o = 11
		goto a
	}
	g2 = g1
	goto aS
dA:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 12
	le = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(e0)))
	lg = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	cO = lf
	e1 = lg
	cP = lh
	goto dB
t:
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = g0
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 4
	lA = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = cO
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = cP
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 12
	g1 = 0
	goto s
dC:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 4
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	e2 = lo
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn10658(m, cO)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		g0 = 0
		goto t
	}
	goto dF
dG:
	m.StepsLeft = b - 1
	ls = Fn10662(m, cO, e1, cP)
	a = m.M
	b = m.StepsLeft
	gZ = 1
	lt = m.G1
	if lt == gZ {
		g0 = gZ
		goto t
	}
	goto dH
dI:
	g1 = cP
	goto s
aU:
	lG = *(*int32)(unsafe.Add(a, uint32(r)+104))
	lH = *(*int32)(unsafe.Add(a, uint32(q)+80))
	bF = lH
	bG = lG
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3948(m, q, v, bF, bG)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		e = q
		f = A
		g = bF
		h = v
		i = bG
		j = cQ
		k = p
		l = aT
		n = cR
		o = 12
		goto a
	}
	goto aX
aZ:
	lM = base.B2i32(0 <= v)
	if 0 <= v {
		c9 = lM
		P = v
		aD = bH
		ap = L
		aq = N
		ar = O
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	lN = base.B2i32(v <= 0-g6)
	if v <= 0-g6 {
		c9 = lN
		P = v
		aD = bH
		ap = L
		aq = N
		ar = O
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = v * -3
	lO = *(*int32)(unsafe.Add(a, uint32(q)))
	cS = lO
	goto a0
a1:
	cT = 0
	lQ = m.G1
	if lQ == 2 {
		goto dJ
	}
	aW = 25222303
	cU = 1905
	aX = cS
	g7 = cT
	g8 = cT
	cV = cT
dK:
	l5 = m.G1
	if l5 == 2 {
		goto dL
	}
	bI = cT
dM:
	mc = m.G1
	if mc == 0 {
		goto dN
	}
	aY = g7
	bJ = g8
dO:
	me = m.G1
	if bJ != 0 {
		goto dP
	}
	ha = 1
dQ:
	if ha != 0 {
		goto dR
	}
	hc = aW
dS:
	mj = m.G1
	if mj == 0 {
		goto dT
	}
	cW = hc
dU:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(bI == 1) != 0 {
		goto dV
	}
	he = cW
dW:
	cX = he
dX:
	mo = m.G1
	if mo == 0 {
		goto dY
	}
	bK = bJ
	cY = cV
dZ:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(bI == 2) != 0 {
		goto d0
	}
	e5 = cX
d1:
	ms = m.G1
	mt = m.G1
	if mt != 0 {
		goto d2
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	e6 = hg
	hh = base.B2i32(hg == 0)
d3:
	if hh != 0 {
		goto d4
	}
	hi = 1
d5:
	if hi != 0 {
		goto d6
	}
d7:
	mx = m.G1
	if mx == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mH = m.G1
	if mH == 1 {
		e = q
		f = A
		g = cS
		h = v
		i = bH
		j = L
		k = p
		l = N
		n = O
		o = 13
		goto a
	}
	an = hj
	goto a2
dJ:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 24
	lU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(aV)))
	lW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	lZ = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	l4 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = lV
	cU = l4
	aX = lW
	g7 = lX
	g8 = lY
	cV = lZ
	goto dK
f:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = c3
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = c2
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 24
	hj = 0
	goto u
dL:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	bI = mb
	goto dM
dN:
	md = m.G0
	g9 = md - 16
	m.G0 = g9
	aY = g9
	bJ = base.B2i32(aW == 0)
	goto dO
dP:
	ha = me
	goto dQ
dR:
	mf = m.G1
	hb = 0
	if base.B2i32(mf == hb)|base.B2i32(bI == hb) != 0 {
		goto d9
	}
	e4 = aW
ea:
	mi = m.G1
	if mi == 0 {
		cX = e4
		goto dX
	}
	hc = e4
	goto dS
d9:
	m.StepsLeft = b - 1
	mg = Fn9976(m, aW)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		cZ = aW
		c0 = aX
		c1 = bJ
		c2 = cV
		c3 = 0
		goto f
	}
	e4 = mg
	goto ea
dT:
	mk = *(*int32)(unsafe.Add(a, _consts[34]))
	cW = mk
	goto dU
dV:
	m.StepsLeft = b - 1
	mm = Fn7591(m, cW)
	a = m.M
	b = m.StepsLeft
	hd = 1
	mn = m.G1
	if mn == hd {
		cZ = cW
		c0 = aX
		c1 = bJ
		c2 = cV
		c3 = hd
		goto f
	}
	he = mm
	goto dW
dY:
	hf = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hf
	bK = hf
	cY = aY + 8
	goto dZ
d0:
	m.StepsLeft = b - 1
	mq = Fn11065(m, cX, cU, aX, cY, bK)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		cZ = cX
		c0 = aX
		c1 = bK
		c2 = cY
		c3 = 2
		goto f
	}
	e5 = mq
	goto d1
d2:
	e6 = aX
	hh = cU
	goto d3
d4:
	hi = ms
	goto d5
d6:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(bI == 3) != 0 {
		goto eb
	}
ec:
	mw = m.G1
	if mw == 0 {
		goto ed
	}
	goto d7
eb:
	m.StepsLeft = b - 1
	Fn10793(m, bK, e6)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		cZ = e5
		c0 = e6
		c1 = bK
		c2 = cY
		c3 = 3
		goto f
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	m.G0 = aY + 16
	hj = e5
	goto u
a3:
	mJ = *(*int32)(unsafe.Add(a, _consts[33]))
	mK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c4 = mK
	c5 = mJ
	goto a4
a5:
	mM = m.G1
	if mM == 2 {
		goto ee
	}
	c6 = c4
	e7 = c5
ef:
	mT = m.G1
	mU = m.G1
	if mU == 2 {
		goto eg
	}
	hl = 0
eh:
	if base.B2i32(mT == 0)|base.B2i32(hl == 0) != 0 {
		goto ei
	}
	hm = c6
ej:
	m3 = m.G1
	if m3 == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nd = m.G1
	if nd == 1 {
		e = q
		f = A
		g = c4
		h = an
		i = c5
		j = L
		k = p
		l = N
		n = O
		o = 14
		goto a
	}
	a0 = ho
	goto a6
ee:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 8
	mQ = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(hk)))
	mS = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	c6 = mR
	e7 = mS
	goto ef
el:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = 0
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = c6
	*(*int32)(unsafe.Add(a, uint32(hn)+4)) = e7
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 8
	ho = 0
	goto v
eg:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	hl = m0
	goto eh
ei:
	m.StepsLeft = b - 1
	m1 = Fn10642(m, c6, e7, 2)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		goto el
	}
	hm = m1
	goto ej
ek:
	ho = hm
	goto v
a7:
	ao = c5
	goto a8
ba:
	m.StepsLeft = b - 1
	nh = Fn7407(m, a0)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		e = q
		f = A
		g = a0
		h = an
		i = ao
		j = L
		k = p
		l = N
		n = O
		o = 15
		goto a
	}
	hq = nh
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = e8
	c7 = base.B2i32(an&1 == 0)
	goto bd
be:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(c == 16) != 0 {
		goto em
	}
	hr = an
en:
	a1 = hr
	goto bf
em:
	m.StepsLeft = b - 1
	nm = Fn7407(m, an)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		e = q
		f = A
		g = c7
		h = an
		i = ao
		j = L
		k = p
		l = N
		n = O
		o = 16
		goto a
	}
	hr = nm
	goto en
bg:
	c8 = a1 - 1
	switch c8 {
	case 0:
		e9 = q
		fa = A
		fb = c8
		fc = a1
		fd = ao
		fe = L
		ff = N
		fg = O
		goto m
	case 1:
		ak = q
		b3 = A
		bf = c8
		bg = a1
		bh = ao
		bi = L
		bj = N
		bk = O
		goto e
	default:
		R = q
		aG = A
		b4 = c8
		b5 = a1
		bl = ao
		bm = L
		aH = p
		aI = N
		aJ = O
		goto d
	}
bh:
	nq = *(*int32)(unsafe.Add(a, uint32(q)+88))
	bL = base.B2i32(P == 0-nq)
	goto bi
bj:
	if bL != 0 {
		Y = q
		dc = A
		goto bo
	}
	hs = *(*int32)(unsafe.Add(a, uint32(q)+84))
	ns = base.B2i32(P == hs)
	if P == hs {
		ak = q
		b3 = ns
		bf = bL
		bg = P
		bh = aD
		bi = ap
		bj = aq
		bk = ar
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = P
	nt = *(*int32)(unsafe.Add(a, _consts[36]))
	da = nt
	db = r - -64
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5036(m, da, 25284361, db)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		e = da
		f = db
		g = bL
		h = P
		i = aD
		j = ap
		k = p
		l = aq
		n = ar
		o = 17
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ht = *(*int32)(unsafe.Add(a, uint32(Y)+96))
	if ht != 0 {
		e9 = Y
		fa = dc
		fb = ht
		fc = P
		fd = aD
		fe = ap
		ff = aq
		fg = ar
		goto m
	}
	ny = *(*int32)(unsafe.Add(a, uint32(Y)+100))
	*(*int32)(unsafe.Add(a, uint32(Y)+100)) = ny + 1
	nz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	nB = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(r)+104))
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = nC
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = nA
	nD = *(*int32)(unsafe.Add(a, _consts[37]))
	dd = nD
	de = nz
	df = r + 48
	goto bq
br:
	m.StepsLeft = b - 1
	nF = Fn10834(m, de, dd, 3, df)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		e = Y
		f = dc
		g = dd
		h = de
		i = df
		j = ap
		k = p
		l = aq
		n = ar
		o = 18
		goto a
	}
	hu = nF
	goto bs
bu:
	nI = *(*int32)(unsafe.Add(a, uint32(as)+96))
	if nI != 3 {
		hy = fj
		goto w
	}
	dj = 1
	hw = *(*int32)(unsafe.Add(a, uint32(as)+80))
	nJ = base.B2i32(hw != dj)
	if hw != dj {
		hy = dj
		goto w
	}
	hx = 2
	ek = as
	fK = dg
	fL = nJ
	fM = fh
	el = hx
	fN = dh
	fO = hx
	fP = dj
	fQ = di
	goto q
w:
	*(*int32)(unsafe.Add(a, uint32(as)+96)) = 3
	nK = *(*int32)(unsafe.Add(a, _consts[33]))
	nL = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dk = nL
	dl = nK
	t = hy
	goto bv
bw:
	nN = m.G1
	if nN == 2 {
		goto eo
	}
	dm = dk
	fl = dl
	dn = 7
ep:
	nV = m.G1
	if nV == 2 {
		goto eq
	}
	fm = 0
er:
	n2 = m.G1
	hz = 0
	if base.B2i32(n2 == hz)|base.B2i32(fm == hz) != 0 {
		goto es
	}
et:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(fm == 1) != 0 {
		goto eu
	}
ev:
	n7 = m.G1
	if n7 == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oh = m.G1
	if oh == 1 {
		e = as
		f = dg
		g = dk
		h = dl
		i = fi
		j = dh
		k = p
		l = t
		n = di
		o = 19
		goto a
	}
	hD = hC
	goto bx
eo:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 12
	nR = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(fk)))
	nT = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	dm = nS
	fl = nT
	dn = nU
	goto ep
y:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = hB
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = dm
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = dn
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 12
	hC = 0
	goto x
eq:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 4
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	fm = n1
	goto er
es:
	m.StepsLeft = b - 1
	Fn10658(m, dm)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		hB = 0
		goto y
	}
	goto et
eu:
	m.StepsLeft = b - 1
	n5 = Fn10662(m, dm, fl, dn)
	a = m.M
	b = m.StepsLeft
	hA = 1
	n6 = m.G1
	if n6 == hA {
		hB = hA
		goto y
	}
	goto ev
ew:
	hC = dn
	goto x
by:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dq = base.B2i32(hE < 0)
	aE = hE
	goto bz
bA:
	if dq != 0 {
		ag = dq
		ah = aE
		ai = do
		B = dp
		C = Q
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hF = *(*int32)(unsafe.Add(a, uint32(dr)))
	hG = 0
	ds = base.B2i32(hF&8192 == hG)
	if ds == hG {
		goto ex
	}
	ok = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	fq = ok
ey:
	fr = base.B2i32(fq <= aE)
	if fq <= aE {
		ag = dr
		ah = aE
		ai = fr
		B = ds
		C = Q
		goto c
	}
	m.StepsLeft = b - 1
	bM = Fn3994(m, dr, aE)
	a = m.M
	b = m.StepsLeft
	ol = base.B2i32(bM == 2)
	if bM == 2 {
		ag = ol
		ah = bM
		ai = fr
		B = ds
		C = Q
		goto c
	}
	dt = base.B2i32(bM&1 == 0)
	bN = bM
	du = fr
	dv = ds
	goto bB
ex:
	fq = int32(uint32(hF)>>15) & 127
	goto ey
bD:
	m.StepsLeft = b - 1
	oo = Fn7407(m, bN)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		e = d
		f = u
		g = dt
		h = bN
		i = du
		j = dv
		k = p
		l = t
		n = Q
		o = 20
		goto a
	}
	hH = oo
	goto bE
bF:
	or = base.B2i32(a2 < -1)
	if a2 < -1 {
		ag = or
		ah = a2
		ai = du
		B = dv
		C = Q
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(dw)))
	hJ = 0
	dx = base.B2i32(hI&8192 == hJ)
	if dx == hJ {
		goto ez
	}
	os = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	fs = os
eA:
	a3 = a2 + 1
	ot = base.B2i32(fs <= a3)
	if fs <= a3 {
		ag = dw
		ah = a3
		ai = ot
		B = dx
		C = Q
		goto c
	}
	m.StepsLeft = b - 1
	bO = Fn3994(m, dw, a3)
	a = m.M
	b = m.StepsLeft
	ou = base.B2i32(bO == 2)
	if bO == 2 {
		ag = bO
		ah = a3
		ai = ou
		B = dx
		C = Q
		goto c
	}
	bP = bO
	aF = a3
	dy = base.B2i32(bO&1 == 0)
	ft = dx
	goto bG
ez:
	fs = int32(uint32(hI)>>15) & 127
	goto eA
bI:
	m.StepsLeft = b - 1
	ox = Fn7407(m, bP)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		e = d
		f = u
		g = bP
		h = aF
		i = dy
		j = ft
		k = p
		l = t
		n = Q
		o = 21
		goto a
	}
	hK = ox
	goto bJ
bK:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(dz)))
	hM = 0
	dA = base.B2i32(hL&8192 == hM)
	if dA == hM {
		goto eB
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	fu = oA
eC:
	fv = base.B2i32(fu <= aF)
	if fu <= aF {
		ag = dz
		ah = aF
		ai = fv
		B = a4
		C = dA
		goto c
	}
	m.StepsLeft = b - 1
	bQ = Fn3994(m, dz, aF)
	a = m.M
	b = m.StepsLeft
	oB = base.B2i32(bQ == 2)
	if bQ == 2 {
		ag = oB
		ah = bQ
		ai = fv
		B = a4
		C = dA
		goto c
	}
	dB = base.B2i32(bQ&1 == 0)
	bR = bQ
	dC = fv
	dD = dA
	goto bL
eB:
	fu = int32(uint32(hL)>>15) & 127
	goto eC
bN:
	m.StepsLeft = b - 1
	oE = Fn7407(m, bR)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		e = d
		f = u
		g = dB
		h = bR
		i = dC
		j = a4
		k = p
		l = t
		n = dD
		o = 22
		goto a
	}
	hN = oE
	goto bO
bP:
	hO = *(*int32)(unsafe.Add(a, uint32(d)+68))
	hP = base.B2i32(bS == hO)
	if bS == hO {
		hZ = hP
		fA = bS
		at = dC
		s = a4
		G = dD
		goto b0
	}
	hQ = hP
	goto bQ
bR:
	hR = 2
	dE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	hS = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hS&8192 != 0 {
		goto eD
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	hT = oI
eE:
	fw = base.B2i32(2 <= hT)
	if fw == 0 {
		goto eF
	}
	fx = fw
	bT = dE
	dF = hR
	goto bS
eD:
	hT = int32(uint32(hS)>>15) & 127
	goto eE
eF:
	ek = d
	fK = u
	fL = fw
	fM = dE
	el = hR
	fN = B
	fO = 3
	fP = t
	fQ = C
	goto q
bT:
	m.StepsLeft = b - 1
	oK = Fn3987(m, bT)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		e = d
		f = u
		g = fx
		h = bT
		i = dF
		j = B
		k = p
		l = t
		n = C
		o = 23
		goto a
	}
	hU = oK
	goto bU
bV:
	oN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dG = oN
	goto bW
bX:
	m.StepsLeft = b - 1
	oP = Fn3987(m, dG)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		e = d
		f = u
		g = dG
		h = bT
		i = dF
		j = B
		k = p
		l = t
		n = C
		o = 24
		goto a
	}
	hV = oP
	goto bY
bZ:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+64))
	hW = *(*int32)(unsafe.Add(a, uint32(dH)))
	if hW&8192 != 0 {
		goto eG
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	fy = oS
eH:
	hX = 0
	dI = base.B2i32(hX < fy)
	if dI == hX {
		goto eI
	}
	fz = 1
	m.StepsLeft = b - 1
	dJ = Fn3994(m, dH, fy-fz)
	a = m.M
	b = m.StepsLeft
	hY = base.B2i32(dJ&fz == 0)
	if dJ&fz == 0 {
		d8 = d
		d9 = u
		ea = hY
		bZ = dJ
		eb = dI
		ec = B
		ed = C
		goto p
	}
	H = d
	bc = u
	is = hY
	ee = dI
	bd = B
	be = C
	b0 = dJ >> 1
	goto cC
eG:
	fy = int32(uint32(hW)>>15) & 127
	goto eH
eI:
	d8 = d
	d9 = u
	ea = dH
	bZ = 2
	eb = dI
	ec = B
	ed = C
	goto p
b1:
	dK = hZ
	goto b2
b3:
	if dK != 0 {
		h1 = dK
		bV = fA
		goto b7
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+84))
	oV = base.B2i32(dL <= s)
	if dL <= s {
		d4 = oV
		bb = dL
		d5 = at
		goto cu
	}
	oW = *(*int32)(unsafe.Add(a, uint32(r)+104))
	bU = oW
	dM = dL
	goto b4
b5:
	h0 = 1
	m.StepsLeft = b - 1
	Fn3948(m, d, s, h0, bU)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == h0 {
		e = d
		f = u
		g = bU
		h = dM
		i = at
		j = s
		k = p
		l = t
		n = G
		o = 25
		goto a
	}
	goto b6
b8:
	dN = h1
	goto b9
ca:
	if dN != 0 {
		fG = dN
		fH = bV
		fI = at
		goto o
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	o2 = base.B2i32(s <= 0-h2)
	if s <= 0-h2 {
		fG = o2
		fH = bV
		fI = at
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = s * -3
	o3 = *(*int32)(unsafe.Add(a, uint32(d)))
	dO = o3
	goto cb
cc:
	dP = 0
	o5 = m.G1
	if o5 == 2 {
		goto eJ
	}
	a6 = 25222303
	dQ = 1905
	a7 = dO
	h3 = dP
	h4 = dP
	dR = dP
eK:
	pg = m.G1
	if pg == 2 {
		goto eL
	}
	bW = dP
eM:
	pn = m.G1
	if pn == 0 {
		goto eN
	}
	a8 = h3
	bX = h4
eO:
	pp = m.G1
	if bX != 0 {
		goto eP
	}
	h6 = 1
eQ:
	if h6 != 0 {
		goto eR
	}
	h8 = a6
eS:
	pu = m.G1
	if pu == 0 {
		goto eT
	}
	dS = h8
eU:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(bW == 1) != 0 {
		goto eV
	}
	ia = dS
eW:
	dT = ia
eX:
	pz = m.G1
	if pz == 0 {
		goto eY
	}
	bY = bX
	dU = dR
eZ:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(bW == 2) != 0 {
		goto e0
	}
	fC = dT
e1:
	pD = m.G1
	pE = m.G1
	if pE != 0 {
		goto e2
	}
	ic = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	fD = ic
	id = base.B2i32(ic == 0)
e3:
	if id != 0 {
		goto e4
	}
	ie = 1
e5:
	if ie != 0 {
		goto e6
	}
e7:
	pI = m.G1
	if pI == 0 {
		goto e8
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pS = m.G1
	if pS == 1 {
		e = d
		f = u
		g = dO
		h = bV
		i = at
		j = s
		k = p
		l = t
		n = G
		o = 26
		goto a
	}
	au = ig
	goto cd
eJ:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 24
	o9 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(a5)))
	pb = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	pf = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = pa
	dQ = pf
	a7 = pb
	h3 = pc
	h4 = pd
	dR = pe
	goto eK
g:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = dZ
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = dV
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dY
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 24
	ig = 0
	goto z
eL:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	bW = pm
	goto eM
eN:
	po = m.G0
	h5 = po - 16
	m.G0 = h5
	a8 = h5
	bX = base.B2i32(a6 == 0)
	goto eO
eP:
	h6 = pp
	goto eQ
eR:
	pq = m.G1
	h7 = 0
	if base.B2i32(pq == h7)|base.B2i32(bW == h7) != 0 {
		goto e9
	}
	fB = a6
fa:
	pt = m.G1
	if pt == 0 {
		dT = fB
		goto eX
	}
	h8 = fB
	goto eS
e9:
	m.StepsLeft = b - 1
	pr = Fn9976(m, a6)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		dV = a6
		dW = a7
		dX = bX
		dY = dR
		dZ = 0
		goto g
	}
	fB = pr
	goto fa
eT:
	pv = *(*int32)(unsafe.Add(a, _consts[34]))
	dS = pv
	goto eU
eV:
	m.StepsLeft = b - 1
	px = Fn7591(m, dS)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	py = m.G1
	if py == h9 {
		dV = dS
		dW = a7
		dX = bX
		dY = dR
		dZ = h9
		goto g
	}
	ia = px
	goto eW
eY:
	ib = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ib
	bY = ib
	dU = a8 + 8
	goto eZ
e0:
	m.StepsLeft = b - 1
	pB = Fn11065(m, dT, dQ, a7, dU, bY)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		dV = dT
		dW = a7
		dX = bY
		dY = dU
		dZ = 2
		goto g
	}
	fC = pB
	goto e1
e2:
	fD = a7
	id = dQ
	goto e3
e4:
	ie = pD
	goto e5
e6:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(bW == 3) != 0 {
		goto fb
	}
fc:
	pH = m.G1
	if pH == 0 {
		goto fd
	}
	goto e7
fb:
	m.StepsLeft = b - 1
	Fn10793(m, bY, fD)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		dV = fC
		dW = fD
		dX = bY
		dY = dU
		dZ = 3
		goto g
	}
	goto fc
fd:
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	m.G0 = a8 + 16
	ig = fC
	goto z
ce:
	pU = *(*int32)(unsafe.Add(a, _consts[33]))
	pV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = pV
	d1 = pU
	goto cf
cg:
	pX = m.G1
	if pX == 2 {
		goto fe
	}
	d2 = d0
	fE = d1
ff:
	p4 = m.G1
	p5 = m.G1
	if p5 == 2 {
		goto fg
	}
	ii = 0
fh:
	if base.B2i32(p4 == 0)|base.B2i32(ii == 0) != 0 {
		goto fi
	}
	ij = d2
fj:
	qe = m.G1
	if qe == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	qo = m.G1
	if qo == 1 {
		e = d
		f = u
		g = d0
		h = au
		i = d1
		j = s
		k = p
		l = t
		n = G
		o = 27
		goto a
	}
	ba = il
	goto ch
fe:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 8
	p1 = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(p1)))
	p2 = *(*int32)(unsafe.Add(a, uint32(ih)))
	p3 = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	d2 = p2
	fE = p3
	goto ff
fl:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = 0
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = d2
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = fE
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 8
	il = 0
	goto A
fg:
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 - 4
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	ii = qb
	goto fh
fi:
	m.StepsLeft = b - 1
	qc = Fn10642(m, d2, fE, 2)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		goto fl
	}
	ij = qc
	goto fj
fk:
	il = ij
	goto A
ci:
	av = d1
	goto cj
cl:
	m.StepsLeft = b - 1
	qs = Fn7407(m, ba)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		e = d
		f = u
		g = ba
		h = au
		i = av
		j = s
		k = p
		l = t
		n = G
		o = 28
		goto a
	}
	in = qs
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fF
	d3 = base.B2i32(au&1 == 0)
	goto co
cp:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(c == 29) != 0 {
		goto fm
	}
	io = au
fn:
	aj = io
	goto cq
fm:
	m.StepsLeft = b - 1
	qx = Fn7407(m, au)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		e = d
		f = u
		g = d3
		h = au
		i = av
		j = s
		k = p
		l = t
		n = G
		o = 29
		goto a
	}
	io = qx
	goto fn
cr:
	qA = base.B2i32(aj == 1)
	if aj == 1 {
		as = d
		dg = u
		hv = qA
		fh = aj
		fi = av
		dh = s
		fj = t
		di = G
		goto bt
	}
	ip = base.B2i32(aj != 2)
	if aj != 2 {
		R = d
		aG = u
		b4 = ip
		b5 = aj
		bl = av
		bm = s
		aH = p
		aI = t
		aJ = G
		goto d
	}
	ak = d
	b3 = u
	bf = ip
	bg = aj
	bh = av
	bi = s
	bj = t
	bk = G
	goto e
cs:
	qC = *(*int32)(unsafe.Add(a, uint32(d)+84))
	iq = qC
	goto ct
cv:
	qE = base.B2i32(bb == s)
	if bb == s {
		ak = d
		b3 = qE
		bf = d4
		bg = bb
		bh = d5
		bi = s
		bj = t
		bk = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = s
	qF = *(*int32)(unsafe.Add(a, _consts[36]))
	d6 = qF
	d7 = r + 32
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5036(m, d6, 25284361, d7)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		e = d6
		f = d7
		g = d4
		h = bb
		i = d5
		j = s
		k = p
		l = t
		n = G
		o = 30
		goto a
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	qK = Fn7407(m, bZ)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		e = d8
		f = d9
		g = ea
		h = bZ
		i = eb
		j = ec
		k = p
		l = t
		n = ed
		o = 31
		goto a
	}
	ir = qK
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = b0
	it = *(*int32)(unsafe.Add(a, uint32(H)+116))
	qN = base.B2i32(it == 0)
	if it == 0 {
		d = H
		u = bc
		fo = qN
		fp = b0
		do = ee
		dp = bd
		Q = be
		goto n
	}
	qO = *(*int32)(unsafe.Add(a, uint32(H)+76))
	ef = qO
	goto cE
cF:
	m.StepsLeft = b - 1
	qQ = Fn3987(m, ef)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		e = H
		f = bc
		g = ef
		h = b0
		i = ee
		j = bd
		k = p
		l = t
		n = be
		o = 32
		goto a
	}
	iu = qQ
	goto cG
cH:
	qT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r3 = *(*int64)(unsafe.Add(a, uint32(H)+72))
	qU = *(*int32)(unsafe.Add(a, uint32(H)+64))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = qU
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = base.I64_rotl(r3, int64(32))
	qV = *(*int32)(unsafe.Add(a, _consts[38]))
	eg = qV
	b1 = qT
	b2 = r + 16
	goto cI
cJ:
	m.StepsLeft = b - 1
	qX = Fn10834(m, b1, eg, 3, b2)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		e = H
		f = bc
		g = eg
		h = b1
		i = b2
		j = bd
		k = p
		l = t
		n = be
		o = 33
		goto a
	}
	fJ = qX
	goto cK
cL:
	q1 = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	eh = base.B2i32(q1 == 0)
	goto cM
cN:
	if eh != 0 {
		ix = eh
		iy = bf
		goto cR
	}
	q3 = *(*int32)(unsafe.Add(a, _consts[39]))
	q4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ei = q4
	ej = q3
	goto cO
cP:
	iv = 0
	m.StepsLeft = b - 1
	q6 = Fn10834(m, ei, ej, iv, iv)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		e = ak
		f = ei
		g = ej
		h = bg
		i = bh
		j = bi
		k = p
		l = bj
		n = bk
		o = 34
		goto a
	}
	iw = q6
	goto cQ
cS:
	iz = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	m.StepsLeft = b - 1
	q9 = Fn3994(m, iz, 0)
	a = m.M
	b = m.StepsLeft
	iA = iz
	iB = q9
	iC = 1
	goto cT
cU:
	iD = fM
	goto cV
cX:
	*(*int32)(unsafe.Add(a, uint32(fR+fT))) = fS
	m.G0 = r + 112
	m.StepsLeft = b
	return
cY:
	rd = *(*int32)(unsafe.Add(a, uint32(R)+116))
	em = base.B2i32(rd == 0)
	goto cZ
c0:
	if em != 0 {
		iY = em
		iZ = bl
		i0 = bm
		goto c8
	}
	rf = *(*int32)(unsafe.Add(a, _consts[40]))
	iK = *(*int32)(unsafe.Add(a, uint32(R)+68))
	rg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b6 = rg
	en = rf
	b7 = iK
	eo = base.B2i32(iK+1073741824 < 0)
	goto c1
c2:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(c == 35) != 0 {
		goto fo
	}
	iU = b7
fp:
	er = iU
	goto c3
fo:
	fU = 0
	rj = m.G1
	if rj == 2 {
		goto fq
	}
	b8 = b7
	iL = fU
	iM = fU
fr:
	rr = m.G1
	if rr == 2 {
		goto fs
	}
	iN = fU
ft:
	ry = m.G1
	if ry == 0 {
		goto fu
	}
	ep = iL
	eq = iM
fv:
	rA = m.G1
	iP = 0
	if base.B2i32(rA == iP)|base.B2i32(iN == iP) != 0 {
		goto fw
	}
	aK = ep
fx:
	rD = m.G1
	if rD == 0 {
		goto fy
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rO = m.G1
	if rO == 1 {
		e = R
		f = aG
		g = b6
		h = en
		i = b7
		j = eo
		k = aH
		l = aI
		n = aJ
		o = 35
		goto a
	}
	iU = iT
	goto fp
fq:
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm - 12
	rn = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(rn)))
	ro = *(*int32)(unsafe.Add(a, uint32(fV)))
	rp = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	b8 = ro
	iL = rp
	iM = rq
	goto fr
fz:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = 0
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = b8
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = eq
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 12
	iT = 0
	goto B
fs:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 4
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	iN = rx
	goto ft
fu:
	iO = b8 >> 31
	rz = *(*int32)(unsafe.Add(a, _consts[2]))
	ep = rz
	eq = iO ^ b8 - iO
	goto fv
fw:
	fW = 1
	m.StepsLeft = b - 1
	rB = Fn4174(m, ep, fW, fW)
	a = m.M
	b = m.StepsLeft
	rC = m.G1
	if rC == fW {
		goto fz
	}
	aK = rB
	goto fx
fy:
	fX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fX&16384 != 0 {
		goto fA
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aK+16)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = eq
	iR = fX
	iS = 1
fB:
	*(*int32)(unsafe.Add(a, uint32(aK+12))) = iS
	if b8 < 0 {
		goto fC
	}
fD:
	iT = aK
	goto B
fA:
	iQ = fX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aK))) = iQ
	iR = iQ
	iS = eq
	goto fB
fC:
	*(*int32)(unsafe.Add(a, uint32(aK))) = iR & -8193
	goto fD
c4:
	iW = *(*int32)(unsafe.Add(a, uint32(R)+64))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	fZ = iW
	goto c5
c6:
	m.StepsLeft = b - 1
	rR = Fn10834(m, b6, en, 2, r)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		e = R
		f = aG
		g = b6
		h = en
		i = er
		j = fZ
		k = aH
		l = aI
		n = aJ
		o = 36
		goto a
	}
	iX = rR
	goto c7
c9:
	w = R
	T = aG
	ca = iY
	bn = 0
	bo = iZ
	bp = i0
	al = aH
	z = aI
	x = aJ
	goto k
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, fG, fH, fI, fJ, fK, B, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, d, y, c, K, c2, aJ, c3, aK, b1 int32
	var b2, L, c4, aL, c5, H, b3, f1, f2, f3, f4, f5, f6, f7, h, f8 int32
	var f9, c6, c7, ga, gb, b4, z, C, G, gc, c8, gd, ge, g, gf, c9 int32
	var gg, gh, b5, aM, aN, b6, gi, gj, da, gk, e, gl, b7, gm, db, dc int32
	var dd, de, df, gn, dg, gp, gq, b8, aO, b9, aP, ca, U, gr, gs, gt int32
	var f, gu, gv, dh, di, dj, cb, gw, dk, cc, Z, cd, gx, ai, gy, gz int32
	var gA, gB, gC, aQ, gD, gE, gF, gG, aj, dl, dm, dn, gH, gI, gJ, gK int32
	var gL, gM, gN, ce, gO, gP, do, gQ, dp, dq, cf, aR, ak, gR, gS, dr int32
	var gT, gU, aS, gV, gW, ds, gX, gY, dt, gZ, g0, du, dv, g1, dw, dx int32
	var g2, g3, g4, g5, g6, g7, aT, g8, g9, ha, dy, hb, O, hc, aU, hd int32
	var dz, he, dA, hf, hg, hh, al, aV, aW, hi, dB, hj, hk, cg, hl, aX int32
	var aY, am, hm, dC, dD, hn, dE, dF, ho, dG, hp, dH, dI, ch, aZ, ci int32
	var hq, dJ, hr, hs, dK, dL, aa, cj, ht, dM, dN, ck, dO, dP, a0, dQ int32
	var hu, a1, cl, hv, hw, hx, a2, hy, hz, dR, dS, a3, dT, a4, A, hA int32
	var hB, a5, cm, hC, hD, hE, cn, a6, co, hF, hG, hH, I, hI, hJ, dU int32
	var dV, dW, hK, hL, dX, hM, hN, a7, a8, a9, hO, dY, hP, hQ, an, hR int32
	var cp, dZ, hS, hT, ao, ba, bb, bc, hU, d0, hV, hW, ap, hX, cq, cr int32
	var hY, d1, d2, d3, d4, d5, d6, w, d7, cs, hZ, d8, h0, h1, bd, be int32
	var bf, h2, d9, h3, h4, aq, h5, ct, cu, h6, h7, ar, bg, bh, x, h8 int32
	var ea, eb, h9, ia, V, ib, ec, cv, as, at, au, ic, ed, id, ie, ig int32
	var bi, bj, ih, ee, ii, ij, av, ik, ef, eg, cw, eh, ei, ej, ek, el int32
	var em, en, eo, il, im, ep, in, eq, bk, bl, bm, E, ab, io, er, ip int32
	var iq, aw, ir, cx, es, cy, is, et, cz, cA, ax, it, iu, iv, bn, bo int32
	var iw, eu, ix, iy, ay, iz, ev, ew, ex, ey, ez, eA, bp, bq, iA, eB int32
	var iB, cB, ac, iC, iD, eC, iE, iF, eD, br, iG, eE, iH, iI, ad, iJ int32
	var eF, cC, eG, eH, eI, iK, bs, iL, iM, iN, bt, iO, iP, eJ, cD, cE int32
	var cF, bu, iQ, eK, iR, iS, bv, bw, bx, iT, eL, iU, iV, az, iW, cG int32
	var eM, iX, iY, aA, by, bz, bA, iZ, eN, i0, i1, aB, i2, cH, eO, eP int32
	var eQ, eR, eS, eT, bB, i3, eU, i4, i5, bC, W, bD, i6, eV, i7, i8 int32
	var aC, i9, cI, eW, ja, jb, P, bE, bF, jc, eX, jd, je, X, jf, eY int32
	var eZ, e0, bG, jg, cJ, jh, ji, aD, aE, bH, bI, jj, e1, jk, jl, aF int32
	var jm, e2, e3, e4, bJ, ae, e5, Q, R, N, jn, e6, jo, cK, bK, jp int32
	var jq, e7, e8, jr, e9, js, fa, fb, cL, bL, jt, fc, ju, jv, af, jw int32
	var fd, cM, fe, ff, fg, bM, jx, bN, jy, jz, jA, bO, jB, jC, fh, fi int32
	var fj, fk, cN, jD, fl, jE, jF, S, bP, bQ, jG, fm, fn, jH, jI, Y int32
	var jJ, cO, cP, fo, cQ, cR, J, jK, jL, jM, bR, bS, jN, fp, jO, jP int32
	var aG, jQ, fq, jR, jS, bT, bU, bV, jT, fr, jU, jV, aH, jW, cS, fs int32
	var ft, fu, fv, cT, cU, jX, jY, jZ, bW, bX, j0, fw, j1, j2, fx, j3 int32
	var j4, fy, cV, cW, cX, aI, T, cY, cZ, c0, j5, fz, j6, j7, bY, bZ int32
	var b0, j8, fA, j9, ka, ag, kb, fB, c1, fC, ah, kc, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, kd, ke, kf, kg, kh, ki, D int32
	var kj, kk, kl int32
	var fD, fE, fF int64
	F = 0
	fG = m.G1
	if fG == 2 {
		goto h
	}
	d = l0
	y = l1
	c = l2
	K = l3
	c2 = F
	aJ = F
	c3 = F
	aK = F
	b1 = F
	b2 = F
	L = F
	c4 = F
	aL = F
	c5 = F
	H = F
	b3 = F
i:
	f1 = m.G1
	if f1 == 2 {
		goto j
	}
	h = F
k:
	f8 = m.G1
	if f8 == 0 {
		goto l
	}
	b4 = c2
	z = c3
	C = c4
	G = c5
m:
	gc = m.G1
	c8 = 0
	if base.B2i32(gc == c8)|base.B2i32(h == c8) != 0 {
		goto n
	}
	g = b3
o:
	gf = m.G1
	if gf == 0 {
		goto p
	}
	aM = b4
	aN = b1
	b6 = b2
q:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	e = b6
s:
	gl = m.G1
	if gl == 0 {
		goto t
	}
	aO = aM
	b9 = aJ
	aP = aK
	ca = aN
	U = aL
u:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	f = ca
w:
	gu = m.G1
	if gu == 0 {
		goto x
	}
	cc = aO
	Z = b9
	cd = aP
y:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	O = cd
A:
	hc = m.G1
	if hc != 0 {
		goto B
	}
	aU = base.B2i32(O == 0)
C:
	hd = m.G1
	if hd == 0 {
		goto D
	}
	al = aU
	aV = O
	aW = U
E:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	cg = aV
G:
	hl = m.G1
	if hl == 0 {
		dL = al
		aa = cg
		cj = aW
		goto H
	}
	aX = al
	aY = cg
	am = aW
c:
	hm = m.G1
	if hm == 0 {
		goto I
	}
	ch = aX
	aZ = aY
	ci = am
J:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	dK = aZ
L:
	dL = ch
	aa = dK
	cj = ci
H:
	ht = m.G1
	if ht == 0 {
		goto M
	}
	dP = dL
	a0 = aa
	dQ = cj
N:
	hu = m.G1
	if hu == 0 {
		goto O
	}
	a1 = dP
	cl = dQ
P:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
	a2 = a0
R:
	hy = m.G1
	if hy == 0 {
		goto S
	}
	dR = a2
T:
	dS = a1
	a3 = Z
	dT = dR
	a4 = L
	A = cl
U:
	hA = m.G1
	if hA == 0 {
		goto V
	}
	a5 = dS
	cm = dT
W:
	hC = m.G1
	if hC == 0 {
		goto X
	}
	a6 = a5
	co = cm
Y:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
	I = co
aa:
	hI = m.G1
	if hI == 0 {
		goto ab
	}
	a7 = a6
	a8 = a3
	a9 = a4
ac:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(h == 8) != 0 {
		goto ad
	}
	an = a8
ae:
	hR = m.G1
	if hR == 0 {
		goto af
	}
	ao = a7
	ba = an
	bb = a9
	bc = H
ag:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(h == 9) != 0 {
		goto ah
	}
	ap = ba
ai:
	hX = m.G1
	if hX == 0 {
		goto aj
	}
	d2 = ao
	d3 = ap
	d4 = bb
ak:
	d5 = d2
	d6 = d3
	w = I
	d7 = d4
	cs = bc
al:
	hZ = m.G1
	if hZ == 0 {
		goto am
	}
	bd = d5
	be = d6
	bf = d7
an:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(h == 10) != 0 {
		goto ao
	}
	aq = be
ap:
	h5 = m.G1
	if h5 == 0 {
		goto aq
	}
	ar = bd
	bg = aq
	bh = bf
	x = cs
ar:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 11) != 0 {
		goto as
	}
	V = bg
at:
	ib = m.G1
	if ib == 0 {
		goto au
	}
	as = ar
	at = bh
	au = C
av:
	ic = m.G1
	if as != 0 {
		goto aw
	}
	ed = 1
ax:
	if ed != 0 {
		goto ay
	}
	e4 = as
	bJ = V
	ae = z
	e5 = f
	Q = at
	R = au
	N = A
az:
	jn = m.G1
	if jn == 0 {
		goto aA
	}
	cK = e4
	bK = e5
aB:
	jp = m.G1
	if jp == 0 {
		goto aC
	}
	cL = cK
	bL = bK
aD:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 22) != 0 {
		goto aE
	}
	af = bL
aF:
	jw = m.G1
	if jw == 0 {
		goto aG
	}
	fg = cL
	bM = af
aH:
	jx = m.G1
	if jx != 0 {
		goto aI
	}
	bN = 0
aJ:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(h == 23) != 0 {
		goto aK
	}
	bO = bJ
aL:
	jB = m.G1
	if jB == 0 {
		goto aM
	}
	fh = bO
aN:
	fi = bN
	fj = fh
	fk = bM
	cN = e
aO:
	jD = m.G1
	if jD == 0 {
		goto aP
	}
	S = fi
	bP = fj
	bQ = fk
aQ:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 24) != 0 {
		goto aR
	}
	Y = cN
aS:
	jJ = m.G1
	if jJ == 0 {
		goto aT
	}
	cQ = bP
	cR = ae
	J = bQ
aU:
	jK = m.G1
	if jK == 0 {
		goto aV
	}
	bR = cQ
	bS = cR
aW:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(h == 25) != 0 {
		goto aX
	}
	aG = Y
aY:
	jQ = m.G1
	if jQ == 0 {
		goto aZ
	}
	bT = bR
	bU = bS
	bV = aG
a0:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(h == 26) != 0 {
		goto a1
	}
	aH = bV
a2:
	jW = m.G1
	if jW == 0 {
		goto a3
	}
	ft = bT
	fu = bU
a4:
	fv = ft
	cT = fu
	cU = aH
a5:
	jX = m.G1
	if jX == 0 {
		goto a6
	}
	bW = S
	bX = fv
a7:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 27) != 0 {
		goto a8
	}
	fx = cU
a9:
	j3 = m.G1
	if j3 == 0 {
		goto ba
	}
	fy = J
bb:
	cV = bW
	cW = bX
	cX = cT
	aI = fy
	T = fx
	cY = Q
	cZ = R
	c0 = N
d:
	j5 = m.G1
	if j5 == 0 {
		goto bc
	}
	bY = c
	bZ = cV
	b0 = aI
bd:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(h == 28) != 0 {
		goto be
	}
	ag = bY
bf:
	kb = m.G1
	if kb == 0 {
		goto bg
	}
	fC = bZ
bh:
	ah = fC
b:
	kc = m.G1
	if kc == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + -64
	fK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(B)))
	fM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(B)+32))
	fT = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fU = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(B)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fX = *(*int32)(unsafe.Add(a, uint32(B)+52))
	fY = *(*int32)(unsafe.Add(a, uint32(B)+56))
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+60))
	f0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = fL
	y = f0
	c = fM
	K = fN
	c2 = fO
	aJ = fP
	c3 = fQ
	aK = fR
	b1 = fS
	b2 = fT
	L = fU
	c4 = fV
	aL = fW
	c5 = fX
	H = fY
	b3 = fZ
	goto i
a:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = v
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = u
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - -64
	m.StepsLeft = b
	return 0
j:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	h = f7
	goto k
l:
	f9 = m.G0
	c6 = f9 - 80
	m.G0 = c6
	c7 = c + 32
	ga = *(*int32)(unsafe.Add(a, uint32(c7)))
	gb = *(*int32)(unsafe.Add(a, uint32(c+36)))
	b4 = c7
	z = gb
	C = ga
	G = c6
	goto m
n:
	m.StepsLeft = b - 1
	gd = Fn9932(m, C)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		i = c
		j = b4
		k = aJ
		l = z
		n = aK
		o = b1
		p = b2
		q = L
		r = C
		s = aL
		t = H
		u = b3
		v = 0
		goto a
	}
	g = gd
	goto o
p:
	c9 = 0
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if gg&16 != 0 {
		goto bj
	}
	b5 = c9
bk:
	aM = b5 + 44
	aN = c9
	b6 = b5
	goto q
bj:
	gh = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b5 = gh
	goto bk
r:
	m.StepsLeft = b - 1
	gj = Fn6737(m, aM, 36)
	a = m.M
	b = m.StepsLeft
	da = 1
	gk = m.G1
	if gk == da {
		i = c
		j = aM
		k = aJ
		l = z
		n = aK
		o = aN
		p = b6
		q = L
		r = C
		s = aL
		t = H
		u = g
		v = da
		goto a
	}
	e = gj
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	b7 = d + 8
	gm = *(*int32)(unsafe.Add(a, uint32(b7)))
	db = gm + 68
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dd
	fD = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = fD
	de = 16
	*(*int64)(unsafe.Add(a, uint32(e+de))) = fD
	*(*int32)(unsafe.Add(a, uint32(e+12))) = dc
	df = e + 32
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	dg = gn & 192
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(dg)
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if gp&de != 0 {
		goto bl
	}
	b8 = aN
bm:
	aO = b8 + 44
	b9 = dg
	aP = b7
	ca = b8
	U = dd
	goto u
bl:
	gq = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = gq
	goto bm
v:
	m.StepsLeft = b - 1
	gs = Fn6737(m, aO, 36)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		i = c
		j = aO
		k = b9
		l = z
		n = aP
		o = ca
		p = e
		q = L
		r = C
		s = U
		t = H
		u = g
		v = 2
		goto a
	}
	f = gs
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	gv = *(*int32)(unsafe.Add(a, uint32(aP)))
	dh = gv + 68
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = di + 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj
	fE = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = fE
	*(*int64)(unsafe.Add(a, uint32(f+16))) = fE
	*(*int32)(unsafe.Add(a, uint32(f+12))) = di
	cb = f + 32
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dk = gw & 192
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(dk)
	cc = dk
	Z = dj
	cd = cb
	goto y
z:
	ai = 0
	gy = m.G1
	if gy == 2 {
		goto bn
	}
	aj = c
	dl = ai
	dm = ai
	dn = ai
bo:
	gH = m.G1
	if gH == 2 {
		goto bp
	}
	ce = ai
bq:
	gO = m.G1
	if gO == 0 {
		goto br
	}
	dq = ai
	cf = dl
	aR = dm
	ak = dn
bs:
	gR = m.G1
	if gR == 0 {
		goto bt
	}
bu:
	gS = m.G1
	dr = 0
	if base.B2i32(gS == dr)|base.B2i32(ce == dr) != 0 {
		goto bv
	}
	aS = aj
bw:
	gV = m.G1
	if gV == 0 {
		goto bx
	}
by:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(ce == 1) != 0 {
		goto bz
	}
bA:
	gY = m.G1
	if gY == 0 {
		goto bB
	}
	dt = aS
bC:
	gZ = m.G1
	if gZ == 0 {
		goto bD
	}
	du = aR
bE:
	dv = du
bF:
	g1 = m.G1
	if g1 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hb = m.G1
	if hb == 1 {
		i = c
		j = cc
		k = Z
		l = z
		n = cd
		o = f
		p = e
		q = L
		r = C
		s = U
		t = H
		u = g
		v = 3
		goto a
	}
	O = dy
	goto A
bn:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 16
	gC = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aj = gD
	dl = gG
	dm = gE
	dn = gF
	goto bo
f:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = dx
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dw
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = cf
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	dy = 0
	goto e
bp:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	ce = gN
	goto bq
br:
	gP = m.G0
	do = gP - 16
	m.G0 = do
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	dp = int32(uint32(gQ)>>8) & 127
	dq = dp - 31
	cf = dp
	aR = 0
	ak = do
	goto bs
bt:
	switch dq {
	case 0, 1, 5, 6, 9, 72:
		dt = aj
		goto bC
	default:
	case 7, 8:
		dv = aR
		goto bF
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	gT = Fn7365(m, cf)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		dw = aj
		dx = 0
		goto f
	}
	aS = gT
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5066(m, 25207153, ak)
	a = m.M
	b = m.StepsLeft
	ds = 1
	gX = m.G1
	if gX == ds {
		dw = aS
		dx = ds
		goto f
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	g0 = *(*int32)(unsafe.Add(a, uint32(dt+24)))
	du = g0
	goto bE
bG:
	m.G0 = ak + 16
	dy = dv
	goto e
B:
	aU = cc
	goto C
D:
	if aU != 0 {
		aX = aU
		aY = O
		am = U
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(O)))
	he = base.B2i32(dz&32512 != 24064)
	if dz&32512 != 24064 {
		aX = he
		aY = O
		am = U
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(O+24)))
	hf = base.B2i32(dA == 0)
	if dA == 0 {
		aX = hf
		aY = O
		am = U
		goto c
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c+20)))
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	al = hh >> 15
	aV = hg
	aW = 9
	goto E
F:
	dB = 0
	m.StepsLeft = b - 1
	hj = Fn6733(m, d, al, aV, 8, dB, dB)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		i = c
		j = al
		k = Z
		l = z
		n = aV
		o = f
		p = e
		q = L
		r = C
		s = aW
		t = H
		u = g
		v = 4
		goto a
	}
	cg = hj
	goto G
I:
	dC = c + 24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD != 0 {
		dP = dC
		a0 = dD
		dQ = am
		goto N
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dE = hn - -64
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF != 0 {
		goto bH
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dG = ho + 36
	hp = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = dG
	dI = hp
bI:
	ch = dH
	aZ = dI
	ci = 1
	goto J
bH:
	dH = dE
	dI = dF
	goto bI
K:
	dJ = 0
	m.StepsLeft = b - 1
	hr = Fn6733(m, d, aZ, -1, 14, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		i = c
		j = ch
		k = Z
		l = z
		n = aZ
		o = f
		p = e
		q = L
		r = C
		s = ci
		t = H
		u = g
		v = 5
		goto a
	}
	dK = hr
	goto L
M:
	dM = aa + 8
	dN = y + 12
	ck = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ck
	*(*int32)(unsafe.Add(a, uint32(dN))) = aa
	dO = ck + 4
	*(*int32)(unsafe.Add(a, uint32(dO))) = aa
	dS = dO
	a3 = ck
	dT = aa
	a4 = dM
	A = cj
	goto U
O:
	a1 = 0
	cl = 1
	goto P
Q:
	m.StepsLeft = b - 1
	hw = Fn6743(m, d, y, a0, 0)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		i = c
		j = a1
		k = Z
		l = z
		n = a0
		o = f
		p = e
		q = L
		r = C
		s = cl
		t = H
		u = g
		v = 6
		goto a
	}
	a2 = hw
	goto R
S:
	hz = base.B2i32(a2 == 0)
	if a2 == 0 {
		ah = a1
		goto b
	}
	dR = hz
	goto T
V:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	a5 = base.B2i32(hB != 1)
	cm = 0
	goto W
X:
	if a5 != 0 {
		d5 = a5
		d6 = a3
		w = cm
		d7 = a4
		cs = H
		goto al
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hD&16 != 0 {
		goto bJ
	}
	cn = 0
bK:
	a6 = cn + 44
	co = cn
	goto Y
bJ:
	hE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cn = hE
	goto bK
Z:
	m.StepsLeft = b - 1
	hG = Fn6737(m, a6, 36)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		i = c
		j = a6
		k = a3
		l = z
		n = co
		o = f
		p = e
		q = a4
		r = C
		s = A
		t = H
		u = g
		v = 7
		goto a
	}
	I = hG
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(I))) = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dU = hJ + 68
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV + 1
	dW = I + 32
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	hL = hK & 192
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(hL)
	fF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(I+24))) = fF
	*(*int64)(unsafe.Add(a, uint32(I+16))) = fF
	*(*int32)(unsafe.Add(a, uint32(I+12))) = dV
	dX = c + 20
	hM = *(*int32)(unsafe.Add(a, uint32(dX)))
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = hN >> 15
	a8 = hM
	a9 = dX
	goto ac
ad:
	dY = 0
	m.StepsLeft = b - 1
	hP = Fn6733(m, d, a7, a8, 18, dY, dY)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		i = c
		j = a7
		k = a8
		l = z
		n = I
		o = f
		p = e
		q = a9
		r = C
		s = A
		t = H
		u = g
		v = 8
		goto a
	}
	an = hP
	goto ae
af:
	cp = y + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = dZ
	*(*int32)(unsafe.Add(a, uint32(cp))) = an
	*(*int32)(unsafe.Add(a, uint32(dZ+4))) = an
	hS = *(*int32)(unsafe.Add(a, uint32(a9)))
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = I
	ao = cp
	ba = hS
	bb = hT >> 15
	bc = G - -64
	goto ag
ah:
	d0 = 1
	m.StepsLeft = b - 1
	hV = Fn6736(m, d, bb, ba, 82, d0, bc)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == d0 {
		i = c
		j = ao
		k = ba
		l = z
		n = I
		o = f
		p = e
		q = bb
		r = C
		s = A
		t = bc
		u = g
		v = 9
		goto a
	}
	ap = hV
	goto ai
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = cq
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(cq+4))) = ap
	cr = I + 28
	hY = *(*int32)(unsafe.Add(a, uint32(cr)))
	d1 = hY + 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = d1
	d2 = cr
	d3 = d1
	d4 = cq
	goto ak
am:
	d8 = c + 20
	h0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = h1 >> 15
	be = h0
	bf = d8
	goto an
ao:
	d9 = 0
	m.StepsLeft = b - 1
	h3 = Fn6733(m, d, bd, be, 18, d9, d9)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		i = c
		j = bd
		k = be
		l = z
		n = w
		o = f
		p = e
		q = bf
		r = C
		s = A
		t = cs
		u = g
		v = 10
		goto a
	}
	aq = h3
	goto ap
aq:
	ct = y + 12
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = cu
	*(*int32)(unsafe.Add(a, uint32(ct))) = aq
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = aq
	h6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = ct
	bg = h7 >> 15
	bh = h6
	x = cu
	goto ar
as:
	ea = 1
	eb = 0
	m.StepsLeft = b - 1
	h9 = Fn6800(m, d, bg, bh, C, ea, eb, A, eb)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == ea {
		i = c
		j = ar
		k = bg
		l = z
		n = w
		o = f
		p = e
		q = bh
		r = C
		s = A
		t = x
		u = g
		v = 11
		goto a
	}
	V = h9
	goto at
au:
	ec = V + 8
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = cv
	*(*int32)(unsafe.Add(a, uint32(ar))) = V
	*(*int32)(unsafe.Add(a, uint32(cv+4))) = V
	as = base.B2i32(z&-2 != 148)
	at = ec
	au = cv
	goto av
aw:
	ed = ic
	goto ax
ay:
	id = m.G1
	if id == 0 {
		goto bL
	}
	bi = as
	bj = V
bM:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(h == 12) != 0 {
		goto bN
	}
	av = bi
bO:
	ik = m.G1
	if ik == 0 {
		goto bP
	}
	ei = bj
	ej = at
	ek = au
bQ:
	el = av
	em = ei
	en = ej
	eo = ek
bR:
	il = m.G1
	if il == 0 {
		goto bS
	}
	bk = el
	bl = em
	bm = z
	E = en
	ab = eo
bT:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(h == 13) != 0 {
		goto bU
	}
	aw = bk
bV:
	ir = m.G1
	if ir == 0 {
		goto bW
	}
	cz = aw
	cA = bl
	ax = bm
bX:
	it = m.G1
	if it == 0 {
		goto bY
	}
	bn = cz
	bo = cA
bZ:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(h == 14) != 0 {
		goto b0
	}
	ay = bn
b1:
	iz = m.G1
	if iz == 0 {
		goto b2
	}
	ey = bo
	ez = ab
b3:
	eA = ay
	bp = ey
	bq = ez
b4:
	iA = m.G1
	if iA == 0 {
		goto b5
	}
	cB = eA
	ac = ax
b6:
	iC = m.G1
	if iC == 0 {
		goto b7
	}
	br = cB
b8:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(h == 15) != 0 {
		goto b9
	}
	ad = br
ca:
	iJ = m.G1
	if iJ == 0 {
		goto cb
	}
	eI = ad
cc:
	iK = m.G1
	if iK != 0 {
		goto cd
	}
	bs = 0
ce:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(h == 16) != 0 {
		goto cf
	}
	bt = bp
cg:
	iO = m.G1
	if iO == 0 {
		goto ch
	}
	eJ = bt
ci:
	cD = bs
	cE = eJ
	cF = ac
	bu = bq
cj:
	iQ = m.G1
	if iQ == 0 {
		goto ck
	}
	bv = cD
	bw = cE
	bx = cF
cl:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(h == 17) != 0 {
		goto cm
	}
	az = bx
cn:
	iW = m.G1
	if iW == 0 {
		goto co
	}
	aA = bv
	by = bw
	bz = az
	bA = bu
cp:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 18) != 0 {
		goto cq
	}
	aB = bz
cr:
	i2 = m.G1
	if i2 == 0 {
		goto cs
	}
	eP = aA
	eQ = by
ct:
	eR = eP
	eS = eQ
	eT = aB
	bB = bA
cu:
	i3 = m.G1
	if i3 == 0 {
		goto cv
	}
	bC = eR
	W = eS
	bD = eT
cw:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(h == 19) != 0 {
		goto cx
	}
	aC = bD
cy:
	i9 = m.G1
	if i9 == 0 {
		goto cz
	}
	P = bC
	bE = aC
	bF = A
cA:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(h == 20) != 0 {
		goto cB
	}
	X = bE
cC:
	jf = m.G1
	if jf == 0 {
		goto cD
	}
	aD = W
	aE = X
	bH = bB
	bI = bF
cE:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(h == 21) != 0 {
		goto cF
	}
	aF = f
cG:
	jm = m.G1
	if jm == 0 {
		goto cH
	}
	e4 = P
	bJ = aD
	ae = aE
	e5 = aF
	Q = E
	R = bH
	N = bI
	goto az
bL:
	if K != 0 {
		el = as
		em = V
		en = at
		eo = au
		goto bR
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ig = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = ig >> 15
	bj = ie
	goto bM
bN:
	ee = 0
	m.StepsLeft = b - 1
	ii = Fn6733(m, d, bi, bj, 18, ee, ee)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		i = c
		j = bi
		k = bj
		l = z
		n = w
		o = f
		p = e
		q = at
		r = au
		s = A
		t = x
		u = g
		v = 12
		goto a
	}
	av = ii
	goto bO
bP:
	ef = av + 8
	eg = y + 12
	cw = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = cw
	*(*int32)(unsafe.Add(a, uint32(eg))) = av
	eh = cw + 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = av
	ei = eh
	ej = ef
	ek = cw
	goto bQ
bS:
	im = *(*int32)(unsafe.Add(a, uint32(c)))
	ep = c + 20
	in = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = f
	if z == 149 {
		goto cI
	}
	eq = 15
cJ:
	bk = im >> 15
	bl = in
	bm = eq
	E = G + 32
	ab = ep
	goto bT
cI:
	eq = 21
	goto cJ
bU:
	er = 1
	m.StepsLeft = b - 1
	ip = Fn6736(m, d, bk, bl, bm, er, E)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == er {
		i = c
		j = bk
		k = bl
		l = bm
		n = w
		o = f
		p = e
		q = E
		r = ab
		s = A
		t = x
		u = g
		v = 13
		goto a
	}
	aw = ip
	goto bV
bW:
	cx = y + 12
	es = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = es
	*(*int32)(unsafe.Add(a, uint32(cx))) = aw
	*(*int32)(unsafe.Add(a, uint32(es+4))) = aw
	cy = f + 28
	is = *(*int32)(unsafe.Add(a, uint32(cy)))
	et = is + 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = et
	cz = cy
	cA = et
	ax = cx
	goto bX
bY:
	if K != 0 {
		eA = cz
		bp = cA
		bq = ab
		goto b4
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ab)))
	iv = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = iv >> 15
	bo = iu
	goto bZ
b0:
	eu = 0
	m.StepsLeft = b - 1
	ix = Fn6733(m, d, bn, bo, 9, eu, eu)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		i = c
		j = bn
		k = bo
		l = ax
		n = w
		o = f
		p = e
		q = E
		r = ab
		s = A
		t = x
		u = g
		v = 14
		goto a
	}
	ay = ix
	goto b1
b2:
	ev = ay + 8
	ew = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	ex = ew + 4
	*(*int32)(unsafe.Add(a, uint32(ex))) = ay
	ey = ex
	ez = ev
	goto b3
b5:
	eB = c + 28
	iB = *(*int32)(unsafe.Add(a, uint32(eB)))
	cB = eB
	ac = iB
	goto b6
b7:
	if ac != 0 {
		eI = cB
		goto cc
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(iD - -64)))
	if eC != 0 {
		goto cK
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE+36)))
	eD = iF
cL:
	br = eD
	goto b8
cK:
	eD = eC
	goto cL
b9:
	eE = 0
	m.StepsLeft = b - 1
	iH = Fn6733(m, d, br, -1, 14, eE, eE)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		i = c
		j = br
		k = bp
		l = ac
		n = w
		o = f
		p = e
		q = E
		r = bq
		s = A
		t = x
		u = g
		v = 15
		goto a
	}
	ad = iH
	goto ca
cb:
	eF = ad + 8
	cC = y + 12
	eG = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	*(*int32)(unsafe.Add(a, uint32(cC))) = ad
	eH = eG + 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = ad
	cD = ad
	cE = eH
	cF = cC
	bu = eF
	goto cj
cd:
	bs = eI
	goto ce
cf:
	m.StepsLeft = b - 1
	iM = Fn6743(m, d, y, ac, 0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		i = c
		j = bs
		k = bp
		l = ac
		n = w
		o = f
		p = e
		q = E
		r = bq
		s = A
		t = x
		u = g
		v = 16
		goto a
	}
	bt = iM
	goto cg
ch:
	iP = base.B2i32(bt == 0)
	if bt == 0 {
		ah = bs
		goto b
	}
	eJ = iP
	goto ci
ck:
	if K != 0 {
		eR = cD
		eS = cE
		eT = cF
		bB = bu
		goto cu
	}
	eK = c + 20
	iR = *(*int32)(unsafe.Add(a, uint32(eK)))
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = iS >> 15
	bw = eK
	bx = iR
	goto cl
cm:
	eL = 0
	m.StepsLeft = b - 1
	iU = Fn6733(m, d, bv, bx, 57, eL, eL)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		i = c
		j = bv
		k = bw
		l = bx
		n = w
		o = f
		p = e
		q = E
		r = bu
		s = A
		t = x
		u = g
		v = 17
		goto a
	}
	az = iU
	goto cn
co:
	cG = y + 12
	eM = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(az+8))) = eM
	*(*int32)(unsafe.Add(a, uint32(cG))) = az
	*(*int32)(unsafe.Add(a, uint32(eM+4))) = az
	iX = *(*int32)(unsafe.Add(a, uint32(bw)))
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 3
	aA = cG
	by = iY >> 15
	bz = iX
	bA = G + 16
	goto cp
cq:
	eN = 1
	m.StepsLeft = b - 1
	i0 = Fn6736(m, d, by, bz, 59, eN, bA)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == eN {
		i = c
		j = aA
		k = by
		l = bz
		n = w
		o = f
		p = e
		q = E
		r = bA
		s = A
		t = x
		u = g
		v = 18
		goto a
	}
	aB = i0
	goto cr
cs:
	cH = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = cH
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	eO = cH + 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = aB
	eP = eO
	eQ = cH
	goto ct
cv:
	eU = c + 20
	i4 = *(*int32)(unsafe.Add(a, uint32(eU)))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = i5 >> 15
	W = eU
	bD = i4
	goto cw
cx:
	eV = 0
	m.StepsLeft = b - 1
	i7 = Fn6800(m, d, bC, bD, g, 3, eV, A, eV)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		i = c
		j = bC
		k = W
		l = bD
		n = w
		o = f
		p = e
		q = E
		r = bB
		s = A
		t = x
		u = g
		v = 19
		goto a
	}
	aC = i7
	goto cy
cz:
	cI = y + 12
	eW = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = eW
	*(*int32)(unsafe.Add(a, uint32(cI))) = aC
	*(*int32)(unsafe.Add(a, uint32(eW+4))) = aC
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	jb = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	P = cI
	bE = ja >> 15
	bF = jb
	goto cA
cB:
	eX = 1
	m.StepsLeft = b - 1
	jd = Fn6736(m, d, bE, bF, 23, eX, G)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == eX {
		i = c
		j = P
		k = W
		l = bE
		n = w
		o = f
		p = e
		q = E
		r = bB
		s = bF
		t = x
		u = g
		v = 20
		goto a
	}
	X = jd
	goto cC
cD:
	eY = 8
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(X+eY))) = eZ
	e0 = 4
	*(*int32)(unsafe.Add(a, uint32(eZ+e0))) = X
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	*(*int32)(unsafe.Add(a, uint32(f+eY))) = X
	bG = e + 28
	jg = *(*int32)(unsafe.Add(a, uint32(bG)))
	cJ = jg + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = cJ
	*(*int32)(unsafe.Add(a, uint32(X+e0))) = f
	if K != 0 {
		cV = P
		cW = W
		cX = X
		aI = f
		T = e
		cY = E
		cZ = cJ
		c0 = bG
		goto d
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	ji = *(*int32)(unsafe.Add(a, uint32(W)))
	aD = ji
	aE = jh >> 15
	bH = cJ
	bI = bG
	goto cE
cF:
	e1 = 0
	m.StepsLeft = b - 1
	jk = Fn6733(m, d, aE, aD, 57, e1, e1)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		i = c
		j = P
		k = aD
		l = aE
		n = w
		o = f
		p = e
		q = E
		r = bH
		s = bI
		t = x
		u = g
		v = 21
		goto a
	}
	aF = jk
	goto cG
cH:
	e2 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = e2
	e3 = e2 + 4
	*(*int32)(unsafe.Add(a, uint32(e3))) = aF
	cV = e3
	cW = aD
	cX = aE
	aI = aF
	T = e
	cY = E
	cZ = bH
	c0 = bI
	goto d
aA:
	e6 = c + 28
	jo = *(*int32)(unsafe.Add(a, uint32(e6)))
	cK = e6
	bK = jo
	goto aB
aC:
	if bK != 0 {
		fg = cK
		bM = bK
		goto aH
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	e7 = jq - -64
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if e8 != 0 {
		goto cM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e9 = jr + 36
	js = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = e9
	fb = js
cN:
	cL = fa
	bL = fb
	goto aD
cM:
	fa = e7
	fb = e8
	goto cN
aE:
	fc = 0
	m.StepsLeft = b - 1
	ju = Fn6733(m, d, bL, -1, 14, fc, fc)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		i = c
		j = cL
		k = bJ
		l = ae
		n = w
		o = bL
		p = e
		q = Q
		r = R
		s = N
		t = x
		u = g
		v = 22
		goto a
	}
	af = ju
	goto aF
aG:
	fd = af + 8
	cM = y + 12
	fe = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	*(*int32)(unsafe.Add(a, uint32(cM))) = af
	ff = fe + 4
	*(*int32)(unsafe.Add(a, uint32(ff))) = af
	fi = ff
	fj = fd
	fk = af
	cN = cM
	goto aO
aI:
	bN = fg
	goto aJ
aK:
	m.StepsLeft = b - 1
	jz = Fn6743(m, d, y, bM, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		i = c
		j = bN
		k = bJ
		l = ae
		n = w
		o = bM
		p = e
		q = Q
		r = R
		s = N
		t = x
		u = g
		v = 23
		goto a
	}
	bO = jz
	goto aL
aM:
	jC = base.B2i32(bO == 0)
	if bO == 0 {
		ah = bN
		goto b
	}
	fh = jC
	goto aN
aP:
	fl = c + 20
	jE = *(*int32)(unsafe.Add(a, uint32(fl)))
	jF = *(*int32)(unsafe.Add(a, uint32(c)))
	S = fl
	bP = jF >> 15
	bQ = jE
	goto aQ
aR:
	fm = 0
	fn = 1
	m.StepsLeft = b - 1
	jH = Fn6800(m, d, bP, bQ, ae, 3, fm, fn, fm)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == fn {
		i = c
		j = S
		k = bP
		l = ae
		n = w
		o = bQ
		p = cN
		q = Q
		r = R
		s = N
		t = x
		u = g
		v = 24
		goto a
	}
	Y = jH
	goto aS
aT:
	cO = y + 12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = cP
	*(*int32)(unsafe.Add(a, uint32(cO))) = Y
	fo = cP + 4
	*(*int32)(unsafe.Add(a, uint32(fo))) = Y
	cQ = fo
	cR = cP
	J = cO
	goto aU
aV:
	if K != 0 {
		fv = cQ
		cT = cR
		cU = Y
		goto a5
	}
	jL = *(*int32)(unsafe.Add(a, uint32(S)))
	jM = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = jM >> 15
	bS = jL
	goto aW
aX:
	fp = 0
	m.StepsLeft = b - 1
	jO = Fn6733(m, d, bR, bS, 57, fp, fp)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		i = c
		j = S
		k = bR
		l = bS
		n = w
		o = J
		p = Y
		q = Q
		r = R
		s = N
		t = x
		u = g
		v = 25
		goto a
	}
	aG = jO
	goto aY
aZ:
	fq = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = fq
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	*(*int32)(unsafe.Add(a, uint32(fq+4))) = aG
	jR = *(*int32)(unsafe.Add(a, uint32(S)))
	jS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = 3
	bT = jS >> 15
	bU = G + 48
	bV = jR
	goto a0
a1:
	fr = 1
	m.StepsLeft = b - 1
	jU = Fn6736(m, d, bT, bV, 59, fr, bU)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == fr {
		i = c
		j = S
		k = bT
		l = bU
		n = w
		o = J
		p = bV
		q = Q
		r = R
		s = N
		t = x
		u = g
		v = 26
		goto a
	}
	aH = jU
	goto a2
a3:
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = cS
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	fs = cS + 4
	*(*int32)(unsafe.Add(a, uint32(fs))) = aH
	ft = fs
	fu = cS
	goto a4
a6:
	jY = *(*int32)(unsafe.Add(a, uint32(c)))
	jZ = *(*int32)(unsafe.Add(a, uint32(S)))
	bW = jZ
	bX = jY >> 15
	goto a7
a8:
	fw = 0
	m.StepsLeft = b - 1
	j1 = Fn6800(m, d, bX, bW, g, 3, fw, N, fw)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		i = c
		j = bW
		k = bX
		l = cT
		n = w
		o = J
		p = cU
		q = Q
		r = R
		s = N
		t = x
		u = g
		v = 27
		goto a
	}
	fx = j1
	goto a9
ba:
	j4 = *(*int32)(unsafe.Add(a, uint32(J)))
	fy = j4
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = T
	*(*int32)(unsafe.Add(a, uint32(T+8))) = aI
	fz = y + 12
	*(*int32)(unsafe.Add(a, uint32(fz))) = T
	if K == 0 {
		goto g
	}
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = w
	*(*int32)(unsafe.Add(a, uint32(w+8))) = T
	*(*int32)(unsafe.Add(a, uint32(y+12))) = w
g:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	j7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bY = j7
	bZ = j6 >> 15
	b0 = fz
	goto bd
be:
	fA = 0
	m.StepsLeft = b - 1
	j9 = Fn6733(m, d, bZ, bY, 9, fA, fA)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		i = bY
		j = bZ
		k = cW
		l = cX
		n = w
		o = b0
		p = T
		q = cY
		r = cZ
		s = c0
		t = x
		u = g
		v = 28
		goto a
	}
	ag = j9
	goto bf
bg:
	fB = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = fB
	*(*int32)(unsafe.Add(a, uint32(b0))) = ag
	*(*int32)(unsafe.Add(a, uint32(fB+4))) = ag
	c1 = 1
	if K != 0 {
		ah = c1
		goto b
	}
	if w == 0 {
		ah = c1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = w
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(y+12))) = w
	fC = c1
	goto bh
bi:
	m.G0 = G + 80
	m.StepsLeft = b
	return ah
}
func Fn7024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, fI, fJ, fK, fL, fM, D, fN, fO, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, z, A, x, f, B, g, E, dA, cw, cx int32
	var dB, cy, cz, cA, cB, f2, f3, f4, f5, f6, f7, f8, h, f9, dC, dD int32
	var cC, c, ga, dE, gb, gc, N, gd, ge, gf, gg, cD, i, J, y, gh int32
	var af, S, dF, gi, aw, ax, gj, V, bg, bh, bi, ay, az, aA, dG, dH int32
	var cE, aB, O, dI, gk, cF, cG, gl, dJ, bj, aC, cH, cI, dK, dL, cJ int32
	var gm, dM, cK, bk, cL, gn, cM, dN, gp, cN, bl, gq, dO, bm, cO, bn int32
	var bo, gr, bp, cP, dP, gs, dQ, aD, aE, gt, dR, aF, W, d, ag, e int32
	var gu, gv, bq, gw, br, gx, cQ, gy, gz, aG, gA, dS, dT, cR, dU, dV int32
	var dW, dX, dY, dZ, d0, cS, gB, d1, gC, cT, bs, aH, gD, d2, d3, d4 int32
	var bt, d5, aI, bu, cU, gE, gF, gG, bv, gH, gI, gJ, d6, bw, bx, d7 int32
	var cV, d8, d9, ea, gK, eb, ec, ed, ee, ef, by, cW, ah, ai, gL, bz int32
	var gM, eg, gN, gO, aj, gP, cX, cY, ak, aJ, aK, gQ, cZ, c0, gR, gS int32
	var gT, bA, gU, eh, gV, c1, c2, gW, gX, gY, c3, gZ, al, g0, ei, g1 int32
	var g2, aL, g3, ej, ek, X, bB, bC, bD, T, U, g4, bE, g5, bF, g6 int32
	var el, g7, g8, Y, g9, c4, c5, Z, am, an, ha, hb, hc, ao, hd, c6 int32
	var c7, he, hf, hg, bG, hh, em, hi, c8, c9, hj, hk, hl, da, hm, ap int32
	var hn, en, ho, hp, aM, hq, eo, ep, aN, eq, db, dc, dd, hr, bH, hs int32
	var ht, hu, aa, C, er, aO, aP, F, G, hv, es, aq, hw, hx, hy, H int32
	var hz, bI, hA, et, hB, hC, P, hD, bJ, eu, de, ev, ew, hE, hF, ex int32
	var ey, hG, aQ, ab, bK, bL, hH, ez, hI, eA, eB, hJ, hK, aR, hL, df int32
	var dg, eC, eD, eE, eF, eG, bM, bN, bO, hM, hN, aS, hO, eH, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, bP, hX, hY, hZ, h0, h1, h2, h3, h4, eI int32
	var h5, h6, h7, h8, h9, ia, ib, eJ, ic, id, ie, ig, ih, eK, ii, eL int32
	var eM, ij, bQ, ik, eN, il, im, aT, in, dh, di, eO, io, bR, ar, aU int32
	var bS, ip, eP, iq, ir, is, dj, it, bT, iu, eQ, iv, iw, aV, ix, eR int32
	var eS, K, aW, aX, aY, iy, bU, iz, iA, bV, iB, eT, iC, iD, ac, iE int32
	var bW, eU, dk, eV, eW, iF, iG, eX, eY, iH, bX, aZ, bY, bZ, iI, eZ int32
	var iJ, iK, iL, dl, iM, b0, iN, e0, iO, iP, a0, iQ, e1, e2, e3, b1 int32
	var b2, b3, iR, e4, dm, iS, e5, iT, iU, Q, iV, b4, e6, dn, e7, e8 int32
	var iW, iX, e9, fa, do, as, b5, iY, fb, iZ, i0, i1, i2, i3, dp, i4 int32
	var i5, i6, b6, b7, fc, i7, i8, i9, ja, jb, jc, jd, fd, je, jf, b8 int32
	var jg, jh, b9, ji, fe, jj, jk, dq, jl, ff, jm, jn, jo, jp, jq, jr int32
	var js, dr, jt, ju, jv, fg, jw, ca, jx, fh, jy, jz, a1, jA, fi, fj int32
	var fk, fl, fm, jB, fn, fo, fp, jC, jD, fq, fr, fs, ft, jE, fu, fv int32
	var fw, jF, jG, cb, fx, a2, cc, a3, ds, a4, cd, fy, ce, a5, jH, dt int32
	var cf, cg, ch, fz, du, dv, fA, ci, cj, ck, a6, cl, cm, cn, R, co int32
	var cp, at, ad, jI, cq, jJ, fB, cr, dw, cs, ct, jK, cu, dx, fC, jL int32
	var fD, fE, au, a7, a8, a9, ba, ae, bb, bc, av, bd, be, bf, jM, jN int32
	var dy, dz, jO, fF, jP, jQ, cv, jR, fG, fH, jS, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, jT, jU, jV, jW, jX, jY, I, jZ int32
	var j0, j1 int32
	_, _ = gr, jK
	L = 0
	fI = m.G1
	if fI == 2 {
		goto k
	}
	z = l0
	A = l1
	x = l2
	f = l3
	B = l4
	g = l5
	E = l6
	dA = L
	cw = L
	cx = L
	dB = L
	cy = L
	cz = L
	cA = L
	cB = L
l:
	f2 = m.G1
	if f2 == 2 {
		goto m
	}
	h = L
n:
	f9 = m.G1
	if f9 == 0 {
		goto o
	}
	cC = dA
	c = dB
p:
	ga = m.G1
	dE = 0
	if base.B2i32(ga == dE)|base.B2i32(h == dE) != 0 {
		goto q
	}
	N = cy
r:
	gd = m.G1
	if gd == 0 {
		goto s
	}
	cD = cC
	i = cx
	J = cA
	y = cB
t:
	gh = m.G1
	if gh == 0 {
		goto u
	}
	aF = cD
	W = cw
	d = N
	ag = cz
	e = J
v:
	gu = m.G1
	if gu == 0 {
		goto w
	}
	bq = aF
x:
	gw = m.G1
	if gw == 0 {
		goto y
	}
	br = bq
z:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	aG = br
B:
	gA = m.G1
	if gA == 0 {
		goto C
	}
	dV = W
	dW = i
	dX = ag
D:
	dY = aG
	dZ = dV
	d0 = dW
	cS = dX
E:
	gB = m.G1
	if gB == 0 {
		goto F
	}
	cT = dY
	bs = dZ
	aH = d0
G:
	gD = m.G1
	if gD == 0 {
		goto H
	}
	d3 = cT
	d4 = bs
	bt = cS
I:
	d5 = A
	aI = d3
	bu = d4
	cU = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = m.G1
	if gE == 0 {
		goto K
	}
	bv = d5
L:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	gJ = m.G1
	if gJ == 0 {
		goto O
	}
	cV = bv
	d8 = aI
	d9 = bu
	ea = cU
P:
	gK = m.G1
	if gK == 0 {
		goto Q
	}
	ed = cV
	ee = d8
R:
	ef = ed
	by = ee
	cW = d9
	ah = bt
	ai = ea
S:
	gL = m.G1
	if gL == 0 {
		goto T
	}
	bz = ef
U:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 3) != 0 {
		goto V
	}
	aj = by
W:
	gP = m.G1
	if gP == 0 {
		goto X
	}
	ak = bz
	aJ = cW
	aK = aH
Y:
	gQ = m.G1
	if gQ == 0 {
		goto Z
	}
	c0 = aj
aa:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	bA = c0
ac:
	gU = m.G1
	if gU == 0 {
		goto ad
	}
	eh = bA
ae:
	gV = m.G1
	if gV == 0 {
		goto af
	}
	c2 = eh
ag:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(h == 5) != 0 {
		goto ah
	}
	c3 = c2
ai:
	gZ = m.G1
	if gZ == 0 {
		goto aj
	}
ak:
	al = c3
e:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 6) != 0 {
		goto al
	}
	aL = al
am:
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	X = ak
	bB = aL
	bC = aJ
	bD = aK
	T = ah
	U = ai
ao:
	g4 = m.G1
	if g4 != 0 {
		goto ap
	}
	bE = base.B2i32(E == 0)
aq:
	g5 = m.G1
	if g5 == 0 {
		goto ar
	}
	bF = bE
as:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(h == 7) != 0 {
		goto at
	}
	Y = bB
au:
	g9 = m.G1
	if g9 == 0 {
		goto av
	}
	Z = bF
	am = bC
	an = bD
aw:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 8) != 0 {
		goto ax
	}
ay:
	hc = m.G1
	if hc != 0 {
		goto az
	}
	ao = base.B2i32(uint32(x) < 16)
aA:
	hd = m.G1
	if hd == 0 {
		goto aB
	}
	c7 = Y
aC:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(h == 9) != 0 {
		goto aD
	}
	bG = c7
aE:
	hh = m.G1
	if hh == 0 {
		goto aF
	}
	em = bG
aG:
	hi = m.G1
	if hi == 0 {
		goto aH
	}
	c9 = em
aI:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 10) != 0 {
		goto aJ
	}
	da = c9
aK:
	hm = m.G1
	if hm == 0 {
		goto aL
	}
aM:
	ap = da
f:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(h == 11) != 0 {
		goto aN
	}
	aM = ap
aO:
	hq = m.G1
	if hq == 0 {
		goto aP
	}
	aN = ao
	eq = Z
	db = aM
	dc = am
	dd = an
aQ:
	hr = m.G1
	if hr != 0 {
		goto aR
	}
	bH = aN + 24
aS:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 12) != 0 {
		goto aT
	}
aU:
	hu = m.G1
	if hu == 0 {
		goto b
	}
	aa = aN
	C = bH
	er = db
	aO = dc
	aP = dd
	F = T
	G = U
aV:
	hv = m.G1
	if hv == 0 {
		goto aW
	}
	aq = er
aX:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(h == 13) != 0 {
		goto aY
	}
aZ:
	hy = m.G1
	if hy != 0 {
		goto a0
	}
	H = base.B2i32(x&4 == 0)
a1:
	hz = m.G1
	if hz == 0 {
		goto a2
	}
	bI = x
a3:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 14) != 0 {
		goto a4
	}
	P = aq
a5:
	hD = m.G1
	if hD == 0 {
		goto a6
	}
	aQ = aa
	ab = bI
	bK = aO
	bL = aP
a7:
	hH = m.G1
	if aQ != 0 {
		goto a8
	}
	ez = 1
a9:
	if ez != 0 {
		goto ba
	}
	eG = aQ
	bM = P
	bN = bK
	bO = bL
bb:
	hM = m.G1
	if hM == 0 {
		goto bc
	}
	aS = eG
bd:
	hO = m.G1
	if aS != 0 {
		goto be
	}
	eH = 1
bf:
	if eH != 0 {
		goto bg
	}
	eM = aS
bh:
	ij = m.G1
	if ij == 0 {
		goto bi
	}
	bQ = eM
bj:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(h == 17) != 0 {
		goto bk
	}
	aT = bN
bl:
	in = m.G1
	if in == 0 {
		goto bm
	}
	bR = bQ
	ar = bM
	aU = aT
	bS = bO
bn:
	ip = m.G1
	if aU != 0 {
		goto bo
	}
	eP = 1
bp:
	if eP != 0 {
		goto bq
	}
	bT = aU
br:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(h == 19) != 0 {
		goto bs
	}
	aV = bT
bt:
	ix = m.G1
	if ix == 0 {
		goto bu
	}
	eS = bR
	K = ab
	aW = ar
	aX = aV
	aY = bS
bv:
	iy = m.G1
	if iy != 0 {
		goto bw
	}
	bU = base.B2i32(uint32(K) < 16)
bx:
	iz = m.G1
	if iz == 0 {
		goto by
	}
	bV = bU
bz:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(h == 20) != 0 {
		goto bA
	}
	ac = aW
bB:
	iE = m.G1
	if iE == 0 {
		goto bC
	}
	bX = bV
	aZ = ac
	bY = aX
	bZ = aY
bD:
	iI = m.G1
	if aZ != 0 {
		goto bE
	}
	eZ = 1
bF:
	if eZ != 0 {
		goto bG
	}
	b0 = aZ
bH:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(h == 22) != 0 {
		goto bI
	}
	a0 = b0
bJ:
	iQ = m.G1
	if iQ == 0 {
		goto bK
	}
	e3 = bX
	b1 = a0
	b2 = bY
	b3 = bZ
bL:
	iR = m.G1
	if iR == 0 {
		goto bM
	}
	dm = e3
bN:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 23) != 0 {
		goto bO
	}
	Q = b1
bP:
	iV = m.G1
	if iV == 0 {
		goto bQ
	}
	do = dm
	as = b2
	b5 = b3
bR:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(h == 24) != 0 {
		goto bS
	}
	ca = do
bT:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 25) != 0 {
		goto bU
	}
	a1 = Q
bV:
	jA = m.G1
	if jA == 0 {
		goto bW
	}
	fj = ca
	fk = a1
	fl = as
	fm = b5
bX:
	jB = m.G1
	if jB == 0 {
		goto bY
	}
	fq = fj
	fr = fk
	fs = fl
	ft = fm
bZ:
	jE = m.G1
	if jE == 0 {
		goto b0
	}
	cb = fq
	fx = K
	a2 = H
	cc = C
	a3 = fr
	ds = fs
	a4 = ft
	cd = d
	fy = F
	ce = e
	a5 = G
b1:
	jH = m.G1
	if jH == 0 {
		goto b2
	}
	ci = cb
	cj = fx
	ck = f
	a6 = a2
	cl = cc
	cm = a3
	cn = ds
	R = a4
	co = cd
	cp = fy
	at = ce
	ad = a5
g:
	jI = m.G1
	if jI == 0 {
		goto b3
	}
	fE = cm
b4:
	au = ci
	a7 = cj
	a8 = ck
	a9 = a6
	ba = cl
	ae = fE
	bb = cn
	bc = R
	av = co
	bd = cp
	be = at
	bf = ad
c:
	jM = m.G1
	if jM == 0 {
		goto b5
	}
	dy = au
	dz = bb
b6:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(h == 26) != 0 {
		goto b7
	}
	cv = ae
b8:
	jR = m.G1
	if jR == 0 {
		goto b9
	}
b:
	jS = m.G1
	if jS == 0 {
		goto ca
	}
cb:
	m.StepsLeft = b
	return
k:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 60
	fM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	fO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(D)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(D)+32))
	fV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	fX = *(*int32)(unsafe.Add(a, uint32(D)+44))
	fY = *(*int32)(unsafe.Add(a, uint32(D)+48))
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+52))
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	z = fN
	A = f1
	x = fO
	f = fP
	B = fQ
	g = fR
	E = fS
	dA = fT
	cw = fU
	cx = fV
	dB = fW
	cy = fX
	cz = fY
	cA = fZ
	cB = f0
	goto l
a:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = w
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(I))) = z
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = v
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 60
	m.StepsLeft = b
	return
m:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	h = f8
	goto n
o:
	dC = m.G0
	dD = dC - 144
	m.G0 = dD
	cC = dC
	c = dD
	goto p
q:
	m.StepsLeft = b - 1
	gb = Fn7047(m, z, A, g)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		j = A
		k = x
		l = f
		n = g
		o = E
		p = cC
		q = cw
		r = cx
		s = cy
		t = cz
		u = cA
		v = cB
		w = 0
		goto a
	}
	N = gb
	goto r
s:
	ge = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	gf = *(*int32)(unsafe.Add(a, uint32(A+8)))
	gg = *(*int32)(unsafe.Add(a, uint32(g+60)))
	cD = base.B2i32(N == 10)
	i = gf
	J = gg
	y = ge
	goto t
u:
	if cD == 0 {
		goto cc
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J+8)))
	O = *(*int32)(unsafe.Add(a, uint32(g+112)))
	dI = aB + O<<2
	gk = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uint32(gk) <= uint32(i) {
		goto cd
	}
	dM = O - 8
	if uint32(O) < uint32(dM) {
		goto ce
	}
	cK = dM
cf:
	bk = O
	cL = dI - 4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = base.B2i32(uint32(bk) <= uint32(cK))
	if uint32(bk) <= uint32(cK) {
		cN = gn
		goto h
	}
	cM = bk - 1
	dN = *(*int32)(unsafe.Add(a, uint32(cL)))
	gp = base.B2i32(uint32(i) < uint32(dN))
	if uint32(i) < uint32(dN) {
		bk = cM
		cL = cL - 4
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(g+112))) = cM
	aD = cM + y
	aE = gp
d:
	gt = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aF = dR
	W = base.B2i32(dR == 66)
	d = aD
	ag = aE
	e = gt
	goto v
cc:
	af = *(*int32)(unsafe.Add(a, uint32(J+8)))
	S = *(*int32)(unsafe.Add(a, uint32(g+112)))
	dF = af + S<<2
	gi = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(i) < uint32(gi) {
		cb = A
		fx = x
		a2 = g
		cc = E
		a3 = S
		ds = dF
		a4 = i
		cd = N
		fy = af
		ce = J
		a5 = y
		goto b1
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = S + 1
	if uint32(ax) < uint32(aw) {
		goto ch
	}
ci:
	au = A
	a7 = aw
	a8 = f
	a9 = g
	ba = E
	ae = S + y
	bb = ax
	bc = i
	av = N
	bd = af
	be = J
	bf = y
	goto c
cj:
	V = S + 9
	bg = base.B2i32(uint32(V) < uint32(aw))
	if uint32(V) < uint32(aw) {
		goto ck
	}
	bh = aw
cl:
	if uint32(bh) <= uint32(ax) {
		ci = A
		cj = bh
		ck = V
		a6 = g
		cl = bg
		cm = S
		cn = ax
		R = i
		co = N
		cp = af
		at = J
		ad = y
		goto g
	}
	bi = bh - 1
	ay = S
	az = af + S<<2 + 4
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(i) < uint32(aA) {
		goto cn
	}
	if i == aA {
		goto co
	}
	dH = az + 4
	cE = ay + 1
	if cE != bi {
		ay = cE
		az = dH
		goto cm
	}
	ci = A
	cj = bi
	ck = V
	a6 = g
	cl = bg
	cm = cE
	cn = dH
	R = i
	co = N
	cp = aA
	at = J
	ad = y
	goto g
ch:
	gj = *(*int32)(unsafe.Add(a, uint32(af+ax<<2)))
	if uint32(gj) <= uint32(i) {
		goto cj
	}
	goto ci
ck:
	bh = V
	goto cl
cn:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = ay
	au = A
	a7 = bi
	a8 = V
	a9 = g
	ba = bg
	ae = ay + y
	bb = az
	bc = i
	av = N
	bd = aA
	be = J
	bf = y
	goto c
co:
	dG = ay + 1
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dG
	au = A
	a7 = bi
	a8 = V
	a9 = g
	ba = bg
	ae = dG + y
	bb = az
	bc = i
	av = N
	bd = aA
	be = J
	bf = y
	goto c
h:
	bl = c + 128
	gq = *(*int32)(unsafe.Add(a, uint32(J)))
	dO = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bm = 0
	cO = gq - 1
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(uint32(cO-bm)>>1) + bm
	bo = *(*int32)(unsafe.Add(a, uint32(dO+bn<<2)))
	if i == bo {
		goto cq
	}
	gr = base.B2i32(uint32(bo) < uint32(i))
	if uint32(bo) < uint32(i) {
		goto cr
	}
	bp = bm
cs:
	if uint32(bo) < uint32(i) {
		goto ct
	}
	cP = bn - 1
cu:
	if uint32(bp) <= uint32(cP) {
		bm = bp
		cO = cP
		goto cp
	}
	dP = bp - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dP + y
	gs = *(*int32)(unsafe.Add(a, uint32(dO+dP<<2)))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = i - gs
cv:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dQ - y
	aD = dQ
	aE = cN
	goto d
cd:
	cF = O + 1
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cF) < uint32(cG) {
		goto cw
	}
cx:
	aD = O + y
	aE = aB
	goto d
cy:
	dJ = O + 9
	if uint32(dJ) < uint32(cG) {
		goto cz
	}
	bj = cG
cA:
	if uint32(bj) <= uint32(cF) {
		cN = aB
		goto h
	}
	aC = O
	cH = aB + O<<2 + 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(i) < uint32(cI) {
		goto cC
	}
	dK = base.B2i32(i != cI)
	if dK == 0 {
		goto cD
	}
	cJ = aC + 1
	gm = base.B2i32(bj-1 != cJ)
	if bj-1 != cJ {
		aC = cJ
		cH = cH + 4
		goto cB
	}
	cN = gm
	goto h
cw:
	gl = *(*int32)(unsafe.Add(a, uint32(cF<<2+aB)))
	if uint32(gl) <= uint32(i) {
		goto cy
	}
	goto cx
cz:
	bj = dJ
	goto cA
cC:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = aC
	aD = aC + y
	aE = cI
	goto d
cD:
	dL = aC + 1
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dL
	aD = dL + y
	aE = dK
	goto d
ce:
	cK = 0
	goto cf
cq:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = y + bn
	goto cv
cr:
	bp = bn + 1
	goto cs
ct:
	cP = cO
	goto cu
w:
	if W != 0 {
		X = A
		bB = aF
		bC = W
		bD = i
		T = ag
		U = y
		goto ao
	}
	gv = base.B2i32(aF != 6)
	if aF != 6 {
		aa = A
		C = E
		er = gv
		aO = W
		aP = i
		F = ag
		G = y
		goto aV
	}
	bq = base.B2i32(E == 0)
	goto x
y:
	if bq != 0 {
		dY = bq
		dZ = W
		d0 = i
		cS = ag
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	br = c + 80
	goto z
A:
	cQ = 1
	m.StepsLeft = b - 1
	gy = Fn6736(m, z, d, e, 16, cQ, br)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == cQ {
		j = A
		k = x
		l = f
		n = g
		o = E
		p = br
		q = W
		r = i
		s = d
		t = ag
		u = e
		v = y
		w = cQ
		goto a
	}
	aG = gy
	goto B
C:
	dS = aG + 8
	dT = B + 12
	cR = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cR
	*(*int32)(unsafe.Add(a, uint32(dT))) = aG
	dU = cR + 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = aG
	dV = dU
	dW = cR
	dX = dS
	goto D
F:
	d1 = A + 16
	gC = *(*int32)(unsafe.Add(a, uint32(d1)))
	cT = 1
	bs = base.B2i32(gC == 0)
	aH = d1
	goto G
H:
	if bs != 0 {
		ef = A
		by = cT
		cW = bs
		ah = cS
		ai = y
		goto S
	}
	d2 = 0
	d3 = d2
	d4 = d2
	bt = A + 20
	goto I
K:
	gF = *(*int32)(unsafe.Add(a, uint32(bt)))
	gG = *(*int32)(unsafe.Add(a, uint32(aI+gF)))
	bv = gG
	goto L
M:
	m.StepsLeft = b - 1
	Fn7024(m, z, bv, x, f, B, g, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		j = bv
		k = x
		l = f
		n = g
		o = E
		p = aI
		q = bu
		r = aH
		s = d
		t = bt
		u = e
		v = cU
		w = 2
		goto a
	}
	goto N
O:
	d6 = aI + 4
	bw = *(*int32)(unsafe.Add(a, uint32(aH)))
	bx = bu + 1
	d7 = base.B2i32(uint32(bx) < uint32(bw))
	if uint32(bx) < uint32(bw) {
		d5 = bw
		aI = d6
		bu = bx
		cU = d7
		goto J
	}
	cV = bw
	d8 = d6
	d9 = bx
	ea = d7
	goto P
Q:
	eb = 1
	ec = cV << (uint(eb) % 32)
	ed = ec
	ee = ec | eb
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = by
	bz = c - -64
	goto U
V:
	eg = 1
	m.StepsLeft = b - 1
	gN = Fn6736(m, z, d, e, 45, eg, bz)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == eg {
		j = bz
		k = x
		l = f
		n = g
		o = E
		p = by
		q = cW
		r = aH
		s = d
		t = ah
		u = e
		v = ai
		w = 3
		goto a
	}
	aj = gN
	goto W
X:
	cX = B + 12
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = cY
	*(*int32)(unsafe.Add(a, uint32(cX))) = aj
	*(*int32)(unsafe.Add(a, uint32(cY+4))) = aj
	if E == 0 {
		goto b
	}
	ak = base.B2i32(uint32(x) < 16)
	aJ = cX
	aK = cY
	goto Y
Z:
	if ak != 0 {
		eh = aj
		goto ae
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if cZ != 0 {
		al = cZ
		goto e
	}
	c0 = cZ
	goto aa
ab:
	m.StepsLeft = b - 1
	gS = Fn9946(m, 25168218, 19)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		j = ak
		k = x
		l = f
		n = g
		o = E
		p = c0
		q = aJ
		r = aK
		s = d
		t = ah
		u = e
		v = ai
		w = 4
		goto a
	}
	bA = gS
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[41])) = bA
	al = bA
	goto e
af:
	c1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if c1 != 0 {
		al = c1
		goto e
	}
	c2 = c1
	goto ag
ah:
	m.StepsLeft = b - 1
	gX = Fn9946(m, 25272592, 14)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		j = ak
		k = x
		l = f
		n = g
		o = E
		p = c2
		q = aJ
		r = aK
		s = d
		t = ah
		u = e
		v = ai
		w = 5
		goto a
	}
	c3 = gX
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[42])) = c3
	goto ak
al:
	ei = 0
	m.StepsLeft = b - 1
	g1 = Fn6800(m, z, d, e, al, 3, ei, 33, ei)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		j = ak
		k = x
		l = f
		n = g
		o = E
		p = al
		q = aJ
		r = aK
		s = d
		t = ah
		u = e
		v = ai
		w = 6
		goto a
	}
	aL = g1
	goto am
an:
	ej = B + 12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej))) = aL
	*(*int32)(unsafe.Add(a, uint32(ek+4))) = aL
	goto b
ap:
	bE = E
	goto aq
ar:
	if bE != 0 {
		aN = X
		eq = bE
		db = bB
		dc = bC
		dd = bD
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	bF = c + 96
	goto as
at:
	el = 1
	m.StepsLeft = b - 1
	g7 = Fn6736(m, z, d, e, 16, el, bF)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == el {
		j = X
		k = x
		l = f
		n = g
		o = bF
		p = bB
		q = bC
		r = bD
		s = d
		t = T
		u = e
		v = U
		w = 7
		goto a
	}
	Y = g7
	goto au
av:
	c4 = B + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = c5
	*(*int32)(unsafe.Add(a, uint32(c4))) = Y
	*(*int32)(unsafe.Add(a, uint32(c5+4))) = Y
	Z = X + 24
	am = c4
	an = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6818(m, z, X, Z, x, f, 0, B, g)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		j = X
		k = x
		l = f
		n = g
		o = Z
		p = Y
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 8
		goto a
	}
	goto ay
az:
	ao = X
	goto aA
aB:
	if ao != 0 {
		em = Y
		goto aG
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[43]))
	if c6 != 0 {
		ap = c6
		goto f
	}
	c7 = c6
	goto aC
aD:
	m.StepsLeft = b - 1
	hf = Fn9946(m, 25168218, 19)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		j = ao
		k = x
		l = f
		n = g
		o = Z
		p = c7
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 9
		goto a
	}
	bG = hf
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[43])) = bG
	ap = bG
	goto f
aH:
	c8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if c8 != 0 {
		ap = c8
		goto f
	}
	c9 = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	hk = Fn9946(m, 25272592, 14)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = ao
		k = x
		l = f
		n = g
		o = Z
		p = c9
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 10
		goto a
	}
	da = hk
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[44])) = da
	goto aM
aN:
	en = 0
	m.StepsLeft = b - 1
	ho = Fn6800(m, z, d, e, ap, 3, en, 33, en)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		j = ao
		k = x
		l = f
		n = g
		o = Z
		p = ap
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 11
		goto a
	}
	aM = ho
	goto aO
aP:
	eo = B + 12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = ep
	*(*int32)(unsafe.Add(a, uint32(eo))) = aM
	*(*int32)(unsafe.Add(a, uint32(ep+4))) = aM
	goto b
aR:
	bH = eq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6818(m, z, aN, bH, x, f, 0, B, g)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = aN
		k = x
		l = f
		n = g
		o = bH
		p = db
		q = dc
		r = dd
		s = d
		t = T
		u = e
		v = U
		w = 12
		goto a
	}
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
	es = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = es
	aq = es
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn6781(m, z, aa, aq, 0, g)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		j = aa
		k = x
		l = f
		n = g
		o = C
		p = aq
		q = aO
		r = aP
		s = d
		t = F
		u = e
		v = G
		w = 13
		goto a
	}
	goto aZ
a0:
	H = g
	goto a1
a2:
	if H != 0 {
		eS = aa
		K = x
		aW = aq
		aX = aO
		aY = aP
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	bI = c + 48
	goto a3
a4:
	et = 1
	m.StepsLeft = b - 1
	hB = Fn6736(m, z, d, e, 16, et, bI)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == et {
		j = aa
		k = bI
		l = f
		n = H
		o = C
		p = aq
		q = aO
		r = aP
		s = d
		t = F
		u = e
		v = G
		w = 14
		goto a
	}
	P = hB
	goto a5
a6:
	bJ = B + 12
	eu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(eu+4))) = P
	*(*int32)(unsafe.Add(a, uint32(P+8))) = eu
	*(*int32)(unsafe.Add(a, uint32(bJ))) = P
	de = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ev = 0
	ew = base.B2i32(de == ev)
	if ew == ev {
		goto cE
	}
	ey = ew
cF:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aQ = base.B2i32(hG != 86)
	ab = ey
	bK = bJ
	bL = de
	goto a7
cE:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = de
	hE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ex = hF + 8
	*(*int32)(unsafe.Add(a, uint32(ex))) = P
	ey = ex
	goto cF
a8:
	ez = hH
	goto a9
ba:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(h == 15) != 0 {
		goto cG
	}
	aR = P
cH:
	hL = m.G1
	if hL == 0 {
		goto cI
	}
	eD = aQ
	eE = bK
	eF = bL
cJ:
	eG = eD
	bM = aR
	bN = eE
	bO = eF
	goto bb
cG:
	eA = 1
	eB = 0
	m.StepsLeft = b - 1
	hJ = Fn6800(m, z, d, e, 133, eA, eB, 33, eB)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == eA {
		j = aQ
		k = ab
		l = f
		n = H
		o = C
		p = P
		q = bK
		r = bL
		s = d
		t = F
		u = e
		v = G
		w = 15
		goto a
	}
	aR = hJ
	goto cH
cI:
	df = B + 12
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = dg
	*(*int32)(unsafe.Add(a, uint32(df))) = aR
	eC = dg + 4
	*(*int32)(unsafe.Add(a, uint32(eC))) = aR
	eD = eC
	eE = df
	eF = dg
	goto cJ
bc:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aS = hN & 1
	goto bd
be:
	eH = hO
	goto bf
bg:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 16) != 0 {
		goto cK
	}
	eL = aS
cL:
	eM = eL
	goto bh
cK:
	hQ = m.G1
	if hQ == 2 {
		goto cM
	}
	bP = f
cN:
	hX = m.G1
	hY = m.G1
	if hY == 2 {
		goto cO
	}
	eI = 0
cP:
	if base.B2i32(hX == 0)|base.B2i32(eI == 0) != 0 {
		goto cQ
	}
cR:
	h6 = m.G1
	if h6 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ii = m.G1
	if ii == 1 {
		j = aS
		k = ab
		l = f
		n = H
		o = C
		p = bM
		q = bN
		r = bO
		s = d
		t = F
		u = e
		v = G
		w = 16
		goto a
	}
	eL = eK
	goto cL
cM:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bP = hW
	goto cN
cT:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	eJ = 4
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + eJ
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bP
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + eJ
	eK = 0
	goto i
cO:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	eI = h4
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn8316(m, bP)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cT
	}
	goto cR
cS:
	eK = bP
	goto i
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bQ = c + 32
	goto bj
bk:
	eN = 1
	m.StepsLeft = b - 1
	il = Fn6736(m, z, d, e, 7, eN, bQ)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == eN {
		j = bQ
		k = ab
		l = f
		n = H
		o = C
		p = bM
		q = bN
		r = bO
		s = d
		t = F
		u = e
		v = G
		w = 17
		goto a
	}
	aT = il
	goto bl
bm:
	dh = B + 12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = di
	*(*int32)(unsafe.Add(a, uint32(dh))) = aT
	eO = di + 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = aT
	io = *(*int32)(unsafe.Add(a, _consts[45]))
	bR = eO
	ar = dh
	aU = io
	bS = di
	goto bn
bo:
	eP = ip
	goto bp
bq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 18) != 0 {
		goto cU
	}
	dj = aU
cV:
	it = m.G1
	if it == 0 {
		goto cW
	}
cX:
	bT = dj
	goto br
cU:
	m.StepsLeft = b - 1
	ir = Fn9946(m, 25272575, 16)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		j = bR
		k = ab
		l = f
		n = H
		o = C
		p = ar
		q = aU
		r = bS
		s = d
		t = F
		u = e
		v = G
		w = 18
		goto a
	}
	dj = ir
	goto cV
cW:
	*(*int32)(unsafe.Add(a, _consts[45])) = dj
	goto cX
bs:
	eQ = 0
	m.StepsLeft = b - 1
	iv = Fn6800(m, z, d, e, bT, 5, eQ, 33, eQ)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		j = bR
		k = ab
		l = f
		n = H
		o = C
		p = ar
		q = bT
		r = bS
		s = d
		t = F
		u = e
		v = G
		w = 19
		goto a
	}
	aV = iv
	goto bt
bu:
	eR = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = eR
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV
	*(*int32)(unsafe.Add(a, uint32(eR+4))) = aV
	goto b
bw:
	bU = eS
	goto bx
by:
	if bU != 0 {
		e3 = bU
		b1 = aW
		b2 = aX
		b3 = aY
		goto bL
	}
	iA = base.B2i32(C == 0)
	if C == 0 {
		fj = iA
		fk = aW
		fl = aX
		fm = aY
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	bV = c + 16
	goto bz
bA:
	eT = 1
	m.StepsLeft = b - 1
	iC = Fn6736(m, z, d, e, 16, eT, bV)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == eT {
		j = bV
		k = K
		l = f
		n = H
		o = C
		p = aW
		q = aX
		r = aY
		s = d
		t = F
		u = e
		v = G
		w = 20
		goto a
	}
	ac = iC
	goto bB
bC:
	bW = B + 12
	eU = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(eU+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = eU
	*(*int32)(unsafe.Add(a, uint32(bW))) = ac
	dk = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eV = 0
	eW = base.B2i32(dk == eV)
	if eW == eV {
		goto cY
	}
	eY = eW
cZ:
	iH = *(*int32)(unsafe.Add(a, _consts[46]))
	bX = eY
	aZ = iH
	bY = bW
	bZ = dk
	goto bD
cY:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = dk
	iF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(bW))) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eX = iG + 8
	*(*int32)(unsafe.Add(a, uint32(eX))) = ac
	eY = eX
	goto cZ
bE:
	eZ = iI
	goto bF
bG:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 21) != 0 {
		goto c0
	}
	dl = aZ
c1:
	iM = m.G1
	if iM == 0 {
		goto c2
	}
c3:
	b0 = dl
	goto bH
c0:
	m.StepsLeft = b - 1
	iK = Fn9946(m, 25168218, 19)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = bX
		k = K
		l = f
		n = H
		o = C
		p = aZ
		q = bY
		r = bZ
		s = d
		t = F
		u = e
		v = G
		w = 21
		goto a
	}
	dl = iK
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[46])) = dl
	goto c3
bI:
	e0 = 0
	m.StepsLeft = b - 1
	iO = Fn6800(m, z, d, e, b0, 3, e0, 33, e0)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		j = bX
		k = K
		l = f
		n = H
		o = C
		p = b0
		q = bY
		r = bZ
		s = d
		t = F
		u = e
		v = G
		w = 22
		goto a
	}
	a0 = iO
	goto bJ
bK:
	e1 = B + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = e2
	*(*int32)(unsafe.Add(a, uint32(e1))) = a0
	*(*int32)(unsafe.Add(a, uint32(e2+4))) = a0
	goto b
bM:
	if uint32(K) < 8 {
		goto b
	}
	e4 = base.B2i32(C == 0)
	if C == 0 {
		fq = e4
		fr = b1
		fs = b2
		ft = b3
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	dm = e4
	goto bN
bO:
	e5 = 1
	m.StepsLeft = b - 1
	iT = Fn6736(m, z, d, e, 16, e5, c)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == e5 {
		j = dm
		k = K
		l = f
		n = H
		o = C
		p = b1
		q = b2
		r = b3
		s = d
		t = F
		u = e
		v = G
		w = 23
		goto a
	}
	Q = iT
	goto bP
bQ:
	b4 = B + 12
	e6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(e6+4))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = e6
	*(*int32)(unsafe.Add(a, uint32(b4))) = Q
	dn = *(*int32)(unsafe.Add(a, uint32(c)+132))
	e7 = 0
	e8 = base.B2i32(dn == e7)
	if e8 == e7 {
		goto c4
	}
	fa = e8
c5:
	do = fa
	as = b4
	b5 = dn
	goto bR
c4:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = dn
	iW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b4))) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	e9 = iX + 8
	*(*int32)(unsafe.Add(a, uint32(e9))) = Q
	fa = e9
	goto c5
bS:
	fb = 0
	iZ = m.G1
	if iZ == 2 {
		goto c6
	}
	b6 = 28503288
	b7 = 25272592
	fc = fb
c7:
	i7 = m.G1
	if i7 == 2 {
		goto c8
	}
	fd = fb
c9:
	je = m.G1
	if je == 0 {
		goto da
	}
	b8 = fc
db:
	jg = m.G1
	if jg == 0 {
		goto dc
	}
	b9 = b8
dd:
	ji = m.G1
	fe = 0
	if base.B2i32(ji == fe)|base.B2i32(fd == fe) != 0 {
		goto de
	}
	dq = b9
df:
	jl = m.G1
	if jl == 0 {
		goto dg
	}
dh:
	ff = dq
di:
	jm = m.G1
	if jm == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jw = m.G1
	if jw == 1 {
		j = do
		k = K
		l = f
		n = H
		o = C
		p = Q
		q = as
		r = b5
		s = d
		t = F
		u = e
		v = G
		w = 24
		goto a
	}
	ca = fg
	goto bT
c6:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 12
	i3 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	i5 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	b6 = i4
	b7 = i5
	fc = i6
	goto c7
dk:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = 0
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = b6
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = b9
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 12
	fg = 0
	goto j
c8:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	fd = jd
	goto c9
da:
	jf = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = jf
	goto db
dc:
	if b8 != 0 {
		ff = b8
		goto di
	}
	m.StepsLeft = b - 1
	jh = Fn12676(m, b7)
	a = m.M
	b = m.StepsLeft
	b9 = jh
	goto dd
de:
	m.StepsLeft = b - 1
	jj = Fn9946(m, b7, b9)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto dk
	}
	dq = jj
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(b6))) = dq
	goto dh
dj:
	fg = ff
	goto j
bU:
	fh = 0
	m.StepsLeft = b - 1
	jy = Fn6800(m, z, d, e, ca, 3, fh, 33, fh)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		j = ca
		k = K
		l = f
		n = H
		o = C
		p = Q
		q = as
		r = b5
		s = d
		t = F
		u = e
		v = G
		w = 25
		goto a
	}
	a1 = jy
	goto bV
bW:
	fi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = fi
	*(*int32)(unsafe.Add(a, uint32(as))) = a1
	*(*int32)(unsafe.Add(a, uint32(fi+4))) = a1
	goto b
bY:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fn == 0 {
		goto b
	}
	fo = B + 12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp+4))) = fn
	jC = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(jD+8))) = fp
	goto b
b0:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fu == 0 {
		goto b
	}
	fv = B + 12
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw+4))) = fu
	jF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(fv))) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(jG+8))) = fw
	goto b
b2:
	dt = a3 - 8
	if uint32(a3) < uint32(dt) {
		goto dl
	}
	cf = dt
dm:
	cg = a3
	ch = ds - 4
	fz = dt
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cg) <= uint32(cf) {
		ci = cb
		cj = cf
		ck = f
		a6 = a2
		cl = cc
		cm = cg
		cn = ch
		R = a4
		co = cd
		cp = fz
		at = ce
		ad = a5
		goto g
	}
	du = cg - 1
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	fA = ch - 4
	if uint32(a4) < uint32(dv) {
		cg = du
		ch = fA
		fz = dv
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(a2+112))) = du
	au = cb
	a7 = cf
	a8 = f
	a9 = a2
	ba = cc
	ae = du + a5
	bb = fA
	bc = a4
	av = cd
	bd = dv
	be = ce
	bf = a5
	goto c
dl:
	cf = 0
	goto dm
b3:
	cq = c + 128
	jJ = *(*int32)(unsafe.Add(a, uint32(at)))
	fB = *(*int32)(unsafe.Add(a, uint32(at+8)))
	cr = 0
	dw = jJ - 1
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(uint32(dw-cr)>>1) + cr
	ct = *(*int32)(unsafe.Add(a, uint32(fB+cs<<2)))
	if R == ct {
		goto dp
	}
	jK = base.B2i32(uint32(ct) < uint32(R))
	if uint32(ct) < uint32(R) {
		goto dq
	}
	cu = cr
dr:
	if uint32(ct) < uint32(R) {
		goto ds
	}
	dx = cs - 1
dt:
	if uint32(cu) <= uint32(dx) {
		cr = cu
		dw = dx
		goto do
	}
	fC = cu - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fC + ad
	jL = *(*int32)(unsafe.Add(a, uint32(fB+fC<<2)))
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = R - jL
du:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(a6+112))) = fD - ad
	fE = fD
	goto b4
dp:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = ad + cs
	goto du
dq:
	cu = cs + 1
	goto dr
ds:
	dx = dw
	goto dt
b5:
	jN = *(*int32)(unsafe.Add(a, uint32(au+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = av
	dy = c + 112
	dz = jN
	goto b6
b7:
	fF = 1
	m.StepsLeft = b - 1
	jP = Fn6736(m, z, ae, dz, 7, fF, dy)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == fF {
		j = dy
		k = a7
		l = a8
		n = a9
		o = ba
		p = ae
		q = dz
		r = bc
		s = av
		t = bd
		u = be
		v = bf
		w = 26
		goto a
	}
	cv = jP
	goto b8
b9:
	fG = B + 12
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = fH
	*(*int32)(unsafe.Add(a, uint32(fG))) = cv
	*(*int32)(unsafe.Add(a, uint32(fH+4))) = cv
	goto b
ca:
	m.G0 = c + 144
	goto cb
}
func Fn9820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, iE, iF, iG, iH, iI, H, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, ao, az, d, S, dn, ft, C, fu, fv, do int32
	var D, E, N, F, O, iY, iZ, i0, i1, i2, i3, i4, h, i5, i6, bR int32
	var fw, bS, bp, y, i7, dp, fx, i8, fy, dq, fz, i9, fA, fB, dr, bq int32
	var aQ, ja, fC, ds, jb, jc, jd, je, jf, fD, jg, jh, aR, fE, ji, jj int32
	var jk, jl, jm, jn, jo, dt, jp, fF, bT, fG, jq, bU, jr, fH, js, jt int32
	var du, ju, br, fI, jv, jw, dv, jx, jy, fJ, jz, fK, jA, fL, fM, fN int32
	var jB, jC, jD, jE, jF, jG, fO, jH, jI, jJ, dw, jK, bV, jL, dx, dy int32
	var dz, dA, jM, fP, fQ, fR, fS, dB, dC, fT, dD, jN, bW, bX, dE, dF int32
	var dG, jO, jP, fU, fV, fW, dH, dI, T, aA, ag, I, jQ, fX, bY, dJ int32
	var jR, fY, ah, bZ, jS, jT, fZ, bs, jU, f0, dK, f1, jV, b0, f2, f3 int32
	var bt, bu, bv, dL, dM, dN, jW, bw, jX, jY, jZ, j0, j1, aS, j2, j3 int32
	var j4, j5, j6, j7, aB, bx, b1, f4, f5, dO, j8, j9, ka, kb, kc, kd int32
	var ke, by, kf, kg, f6, kh, ki, dP, aT, kj, kk, b2, kl, f7, km, kn int32
	var bz, ko, kp, bA, kq, kr, f8, ks, b3, kt, ku, kv, dQ, kw, kx, ky int32
	var b4, b5, b6, b7, b8, kz, kA, kB, kC, kD, kE, aU, kF, kG, kH, f9 int32
	var kI, dR, dS, dT, kJ, ga, bB, J, U, kK, b9, kL, kM, bC, kN, gb int32
	var kO, kP, kQ, dU, kR, gc, kS, ca, kT, gd, kU, kV, ge, kW, gf, gg int32
	var gh, gi, gj, gk, aC, kX, kY, aV, kZ, gl, k0, gm, k1, k2, k3, dV int32
	var k4, dW, k5, k6, k7, dX, k8, gn, k9, la, cb, lb, gp, dY, cc, ai int32
	var lc, gq, bD, cd, ld, gr, dZ, le, gs, gt, ce, lf, gu, lg, lh, d0 int32
	var li, lj, gv, d1, aj, lk, gw, ll, gx, lm, gy, aD, cf, f, g, ln int32
	var gz, gA, gB, d2, d3, lo, lp, lq, d4, lr, at, gC, ls, lt, lu, aE int32
	var aF, lv, gD, lw, gE, lx, ly, lz, lA, lB, gF, lC, lD, cg, gG, lE int32
	var d5, lF, lG, lH, lI, lJ, lK, lL, lM, gH, lN, lO, d6, lP, gI, lQ int32
	var lR, d7, lS, lT, lU, lV, lW, lX, gJ, lY, lZ, l4, gK, l5, d8, l6 int32
	var d9, l7, l8, l9, gL, c, ma, e, mb, mc, gM, gN, gO, gP, gQ, P int32
	var Q, ac, ap, ch, ci, ak, bE, md, me, mf, ea, mg, mh, gR, eb, cj int32
	var ck, mi, mj, mk, ec, ml, mm, mn, cl, aG, aW, mo, mp, mq, cm, mr int32
	var ed, gS, aX, cn, co, cp, gT, gU, cq, bF, ee, gV, bG, gW, ms, gX int32
	var gY, ef, aa, cr, cs, aq, al, V, am, mt, mu, mv, aH, mw, mx, my int32
	var mz, aY, gZ, mA, mB, mC, eg, mD, ct, mE, mF, mG, g0, mH, eh, g1 int32
	var ei, mI, g2, g3, g4, g5, g6, g7, g8, mJ, aZ, g9, ej, ek, el, em int32
	var mK, ha, hb, hc, a0, ar, hd, a1, he, mL, cu, hf, mM, mN, hg, hh int32
	var hi, mO, en, cv, aI, ad, cw, mP, mQ, cx, cy, mR, mS, mT, eo, mU int32
	var mV, hj, hk, ep, hl, z, mW, hm, cz, cA, mX, mY, hn, mZ, m0, m1 int32
	var cB, bH, m2, m3, m4, a2, m5, m6, ho, m7, m8, m9, na, nb, hp, nc int32
	var nd, cC, hq, ne, nf, ng, nh, ni, nj, nk, hr, nl, nm, hs, bI, nn int32
	var no, eq, ht, np, er, hu, es, nq, hv, nr, ns, et, nt, nu, nv, nw int32
	var nx, ny, nz, hw, nA, nB, nC, hx, nD, cD, nE, cE, hy, nF, nG, nH int32
	var nI, nJ, a3, nK, nL, nM, nN, nO, nP, bJ, eu, cF, ev, hz, hA, nQ int32
	var nR, nS, nT, nU, nV, nW, ew, nX, nY, a4, cG, cH, ex, nZ, hB, hC int32
	var n0, n1, ey, n2, n3, ez, n4, n5, hD, n6, hE, n7, hF, hG, hH, n8 int32
	var n9, oa, ob, oc, od, a5, oe, of, og, hI, oh, a6, oi, hJ, oj, hK int32
	var hL, ok, hM, hN, ol, hO, hP, hQ, hR, eA, eB, x, A, om, hS, eC int32
	var eD, K, eE, a7, on, hT, ae, hU, eF, oo, op, cI, hV, af, eG, oq int32
	var or, os, bK, ot, hW, hX, ou, hY, hZ, B, eH, bL, ov, h0, a8, ow int32
	var ox, oy, W, oz, oA, cJ, oB, oC, oD, cK, oE, h1, bM, oF, oG, oH int32
	var a9, oI, oJ, oK, oL, cL, oM, oN, h2, h3, h4, cM, aJ, cN, oO, oP int32
	var au, cO, ab, oQ, oR, oS, av, oT, oU, oV, oW, aw, h5, oX, oY, oZ int32
	var eI, o0, ax, o1, o2, o3, h6, o4, cP, o5, o6, h7, o7, bN, h8, h9 int32
	var o8, o9, ia, eJ, ib, ic, id, ie, ig, eK, eL, eM, pa, pb, cQ, pc int32
	var pd, pe, eN, aK, G, X, Y, pf, pg, ph, ba, pi, ih, pj, ii, pk int32
	var pl, pm, R, pn, po, cR, pp, pq, pr, cS, ps, ij, bO, pt, pu, pv int32
	var bb, pw, px, py, pz, cT, pA, pB, ik, il, eO, an, pC, pD, eP, eQ int32
	var eR, im, pE, pF, in, eS, io, cU, aL, eT, pG, pH, pI, cV, pJ, pK int32
	var ip, iq, ir, aM, aN, as, pL, pM, bc, aO, aP, pN, pO, pP, ay, pQ int32
	var pR, pS, pT, bP, is, pU, pV, pW, eU, pX, eV, pY, pZ, p0, it, iu int32
	var p1, iv, p2, iw, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var ix, p3, iy, eW, eX, cW, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var p4, bQ, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, p5, iz int32
	var p6, p7, p8, p9, qa, e8, qb, qc, qd, c9, e9, fa, qe, qf, qg, qh int32
	var qi, qj, qk, fb, ql, iA, qm, qn, fc, qo, iB, qp, qq, iC, iD, qr int32
	var qs, qt, qu, qv, qw, fd, qx, qy, qz, qA, qB, fe, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, qC, qD, dm, qE, qF, qG, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, qH, qI, fs, qJ, qK int32
	var qL, i, j, k, l, n, o, p, q, r, s, t, u, v, w, qM int32
	var qN, qO, qP, qQ, qR, L, qS, qT, qU int32
	Z = 0
	iE = m.G1
	if iE == 2 {
		goto F
	}
	ao = l0
	az = l1
	d = l2
	S = l3
	dn = Z
	ft = Z
	C = Z
	fu = Z
	fv = Z
	do = Z
	D = Z
	E = Z
	N = Z
	F = Z
	O = Z
G:
	iY = m.G1
	if iY == 2 {
		goto H
	}
	h = Z
I:
	i5 = m.G1
	if i5 == 0 {
		goto J
	}
	bS = ft
	bp = fu
	y = fv
K:
	i7 = m.G1
	if i7 == 0 {
		goto L
	}
	dr = dn
	bq = bS
	aQ = do
M:
	ja = m.G1
	fC = 0
	if base.B2i32(ja == fC)|base.B2i32(h == fC) != 0 {
		goto N
	}
	bV = dr
O:
	jL = m.G1
	if jL == 0 {
		goto P
	}
	dy = bV
	dz = bq
	dA = aQ
Q:
	jM = m.G1
	if jM != 0 {
		goto R
	}
	if ao < 0 {
		bQ = ao
		cX = az
		cY = d
		cZ = dy
		c0 = dz
		c1 = C
		c2 = bp
		c3 = dA
		c4 = D
		c5 = E
		c6 = N
		c7 = F
		c8 = O
		goto j
	}
	fP = 2
	fQ = fP
	fR = fP
S:
	fS = ao
	dB = fQ
	dC = dz
	fT = dA
	dD = fR
T:
	jN = m.G1
	if jN == 0 {
		goto U
	}
	bW = fS
	bX = dD
	dE = dB
	dF = dC
	dG = fT
k:
	jO = m.G1
	if jO == 0 {
		goto V
	}
	fU = bX
	fV = bp
	fW = dG
W:
	dH = bW
	dI = fU
	T = dE
	aA = dF
	ag = fV
	I = fW
X:
	jQ = m.G1
	if jQ == 0 {
		goto Y
	}
	bY = dH
	dJ = dI
Z:
	jR = m.G1
	if jR == 0 {
		goto aa
	}
	ah = bY
	bZ = dJ
ab:
	jS = m.G1
	if jS == 0 {
		goto ac
	}
	dL = bZ
	dM = aA
	dN = ag
ad:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(h == 1) != 0 {
		goto ae
	}
af:
	dR = dL
	dS = dM
	dT = dN
l:
	kJ = m.G1
	if kJ == 0 {
		goto ag
	}
ah:
	ga = ah
	bB = dR
	J = dS
	U = dT
ai:
	kK = m.G1
	if kK != 0 {
		goto aj
	}
	b9 = base.B2i32(T == 2)
ak:
	kL = m.G1
	if kL == 0 {
		goto al
	}
	bC = b9
am:
	kN = m.G1
	if bC != 0 {
		goto an
	}
	gb = 1
ao:
	if gb != 0 {
		goto ap
	}
	gc = bC
aq:
	kS = m.G1
	if kS != 0 {
		goto ar
	}
	ca = y + 4
as:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(h == 3) != 0 {
		goto at
	}
	ge = ca
au:
	kW = m.G1
	if kW == 0 {
		goto av
	}
	gi = ge
	gj = bB
aw:
	gk = gi
	aC = gj
ax:
	kX = m.G1
	if kX == 0 {
		goto ay
	}
	aV = gk
az:
	kZ = m.G1
	if aV != 0 {
		goto aA
	}
	gl = 1
aB:
	if gl != 0 {
		goto aC
	}
	gn = aV
aD:
	k9 = m.G1
	if k9 == 0 {
		goto aE
	}
	cb = gn
aF:
	lb = m.G1
	if lb == 0 {
		goto aG
	}
	dY = cb
	cc = aC
	ai = T
aH:
	lc = m.G1
	if lc == 0 {
		goto aI
	}
	ce = dY
aJ:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(h == 6) != 0 {
		goto aK
	}
	d0 = ai
aL:
	li = m.G1
	if li == 0 {
		goto aM
	}
	gv = ce
aN:
	d1 = gv
	aj = d0
aO:
	lk = m.G1
	if lk == 0 {
		goto aP
	}
	aD = d1
	cf = cc
	f = N
	g = O
aQ:
	ln = m.G1
	if ln == 0 {
		goto aR
	}
	d3 = cf
aS:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(h == 7) != 0 {
		goto aT
	}
	d4 = aD
aU:
	lr = m.G1
	if lr == 0 {
		goto aV
	}
aW:
	at = d4
	gC = d3
aX:
	ls = m.G1
	if ls == 0 {
		goto aY
	}
	aE = gC
	aF = I
aZ:
	lv = m.G1
	if aE != 0 {
		goto a0
	}
	gD = 1
a1:
	if gD != 0 {
		goto a2
	}
	d9 = U
a3:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(h == 9) != 0 {
		goto a4
	}
	gL = d9
a5:
	c = gL
a6:
	ma = m.G1
	if ma != 0 {
		goto a7
	}
	e = f + g
a8:
	mb = m.G1
	if mb == 0 {
		goto a9
	}
	gN = at
	gO = aE
	gP = J
	gQ = D
	P = F
ba:
	Q = gN
	ac = gO
	ap = gP
	ch = C
	ci = aF
	ak = gQ
	bE = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(h == 10) != 0 {
		goto bb
	}
	ea = ch
bc:
	mg = m.G1
	if mg == 0 {
		goto bd
	}
	cj = ea
	ck = ci
be:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(h == 11) != 0 {
		goto bf
	}
	ec = cj
bg:
	ml = m.G1
	if ml == 0 {
		goto bh
	}
	cl = ec
	aG = ck
	aW = bE
bi:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(h == 12) != 0 {
		goto bj
	}
	cm = cl
bk:
	mr = m.G1
	if mr == 0 {
		goto bl
	}
	aa = Q
	cr = ac
	cs = ap
	aq = cm
	al = aG
	V = ak
	am = aW
bm:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(h == 13) != 0 {
		goto bn
	}
	aH = cr
bo:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(h == 14) != 0 {
		goto bp
	}
bq:
	my = m.G1
	mz = m.G1
	if mz != 0 {
		goto br
	}
	aY = base.B2i32(S == 0)
bs:
	if aY != 0 {
		goto bt
	}
	gZ = 1
bu:
	if gZ != 0 {
		goto bv
	}
	ct = aH
bw:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(h == 16) != 0 {
		goto bx
	}
	g0 = ct
by:
	mH = m.G1
	if mH == 0 {
		goto bz
	}
	g5 = g0
	g6 = aY
bA:
	g7 = g5
	g8 = g6
bB:
	mJ = m.G1
	if mJ == 0 {
		goto bC
	}
	ej = g7
	ek = g8
	el = aq
	em = V
bD:
	mK = m.G1
	if mK == 0 {
		bd = aa
		be = ej
		bf = e
		bg = ek
		bh = el
		bi = c
		bj = al
		bk = em
		bl = am
		bm = f
		bn = P
		bo = g
		goto c
	}
	ha = aa
	hb = ej
	hc = ek
	a0 = el
	ar = al
	hd = em
	a1 = am
	he = P
bE:
	mL = m.G1
	if mL == 0 {
		goto bF
	}
	en = ha
	cv = hb
	aI = hc
	ad = hd
	cw = he
bG:
	mP = m.G1
	if mP == 0 {
		goto bH
	}
	cx = en
	cy = cv
bI:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(h == 17) != 0 {
		goto bJ
	}
	eo = cx
bK:
	mU = m.G1
	if mU == 0 {
		goto bL
	}
	hj = eo
	hk = cw
bM:
	ep = hj
	hl = cy
	z = hk
bN:
	mW = m.G1
	if mW == 0 {
		goto bO
	}
	cz = ep
	cA = hl
bP:
	mX = m.G1
	if mX == 0 {
		goto bQ
	}
	cB = cz
	bH = cA
bR:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(h == 18) != 0 {
		goto bS
	}
	a2 = cB
bT:
	m5 = m.G1
	if m5 == 0 {
		goto bU
	}
bV:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(h == 19) != 0 {
		goto bW
	}
	cD = bH
bX:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(h == 20) != 0 {
		goto bY
	}
	a6 = a2
bZ:
	oi = m.G1
	if oi == 0 {
		goto b0
	}
	hO = a6
	hP = cD
	hQ = ar
	hR = ad
b1:
	eA = hO
	eB = hP
	x = hQ
	A = hR
n:
	om = m.G1
	if om != 0 {
		goto b2
	}
	hS = f
b3:
	eC = eA
	eD = eB
	K = hS
	eE = a0
	a7 = a1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = m.G1
	if on != 0 {
		goto b4
	}
	hT = K
b5:
	ae = hT
	hU = eD
	eF = eE
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = m.G1
	if oo == 0 {
		goto b7
	}
	af = hU
	eG = eF
b8:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(h == 21) != 0 {
		goto b9
	}
	bK = ae
ca:
	ot = m.G1
	if ot == 0 {
		goto cb
	}
	hX = eG
cc:
	ou = m.G1
	if ou == 0 {
		goto cd
	}
	B = bK
	eH = hX
	bL = a7
ce:
	ov = m.G1
	if ov == 0 {
		goto cf
	}
	a8 = eH
cg:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(h == 22) != 0 {
		goto ch
	}
	W = af
ci:
	oz = m.G1
	if oz == 0 {
		goto cj
	}
	cJ = bL
ck:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(h == 23) != 0 {
		goto cl
	}
	cK = cJ
cm:
	oE = m.G1
	if oE == 0 {
		goto cn
	}
	bM = cK
co:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(h == 24) != 0 {
		goto cp
	}
	a9 = a8
cq:
	oI = m.G1
	if oI|a9 == 0 {
		goto cr
	}
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(h == 25) != 0 {
		goto cs
	}
	cL = bM
ct:
	oM = m.G1
	if oM == 0 {
		goto cu
	}
	h3 = a9
	h4 = cL
cv:
	cM = W
	aJ = h3
	cN = h4
g:
	oO = m.G1
	if oO == 0 {
		goto cw
	}
	au = cM
	cO = K
	ab = cN
cx:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(h == 26) != 0 {
		goto cy
	}
	av = cO
cz:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(h == 27) != 0 {
		goto cA
	}
cB:
	oV = m.G1
	oW = m.G1
	if oW != 0 {
		goto cC
	}
	aw = base.B2i32(S == 0)
cD:
	if aw != 0 {
		goto cE
	}
	h5 = 1
cF:
	if h5 != 0 {
		goto cG
	}
	ax = au
cH:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(h == 29) != 0 {
		goto cI
	}
	h6 = av
cJ:
	o4 = m.G1
	if o4 == 0 {
		goto cK
	}
	ig = B
	eK = ax
	eL = h6
	eM = aw
cL:
	pa = m.G1
	if pa == 0 {
		goto cM
	}
	cQ = ig
cN:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(h == 30) != 0 {
		goto cO
	}
cP:
	pe = m.G1
	if pe == 0 {
		goto cQ
	}
	eN = cQ
	aK = eK
	G = eL
	X = eM
	Y = ab
p:
	pf = m.G1
	if pf == 0 {
		goto cR
	}
	ba = eN
cS:
	pi = m.G1
	if ba != 0 {
		goto cT
	}
	ih = 1
cU:
	if ih == 0 {
		aM = ba
		aN = aK
		as = e
		goto b
	}
	pj = m.G1
	if z != 0 {
		goto cV
	}
	ii = 1
cW:
	if ii != 0 {
		goto cX
	}
	il = ba
	eO = aK
	an = e
cY:
	pC = m.G1
	if pC == 0 {
		goto cZ
	}
	aL = il
	eT = eO
c0:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(h == 35) != 0 {
		goto c1
	}
	cV = eT
c2:
	pJ = m.G1
	if pJ == 0 {
		goto c3
	}
	iq = cV
	ir = an
c4:
	aM = aL
	aN = iq
	as = ir
b:
	pL = m.G1
	if pL == 0 {
		goto c5
	}
	bc = aM
	aO = aN
	aP = G
c6:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(h == 36) != 0 {
		goto c7
	}
	ay = as
c8:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(h == 37) != 0 {
		goto c9
	}
da:
	pS = m.G1
	pT = m.G1
	if pT != 0 {
		goto db
	}
	bP = base.B2i32(S == 0)
dc:
	if bP != 0 {
		goto dd
	}
	is = 1
de:
	if is != 0 {
		goto df
	}
	eV = bP
dg:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(h == 39) != 0 {
		goto dh
	}
	it = eV
di:
	iu = it
dj:
	p1 = m.G1
	if p1 == 0 {
		goto dk
	}
	iw = iu
dl:
	bd = iw
	be = aO
	bf = ay
	bg = aP
	bh = X
	bi = c
	bj = x
	bk = A
	bl = Y
	bm = f
	bn = z
	bo = g
c:
	if S != 0 {
		goto dm
	}
	ix = d
dn:
	p3 = m.G1
	if p3 != 0 {
		goto do
	}
	iy = ix
dp:
	eW = bd
	eX = be
	cW = iy
	eY = bf
	eZ = bg
	e0 = bh
	e1 = bi
	e2 = bj
	e3 = bk
	e4 = bl
	e5 = bm
	e6 = bn
	e7 = bo
q:
	p4 = m.G1
	if p4 == 0 {
		goto dq
	}
	bQ = eW
	cX = eX
	cY = cW
	cZ = eY
	c0 = eZ
	c1 = e0
	c2 = e1
	c3 = e2
	c4 = e3
	c5 = e4
	c6 = e5
	c7 = e6
	c8 = e7
j:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(h == 40) != 0 {
		goto dr
	}
ds:
	qB = m.G1
	if qB == 0 {
		goto dt
	}
	fe = bQ
	da = cX
	db = cY
	dc = cZ
	dd = c0
	de = c1
	df = c2
	dg = c3
	dh = c4
	di = c5
	dj = c6
	dk = c7
	dl = c8
r:
	qC = m.G1
	if qC == 0 {
		goto du
	}
	dm = fe
dv:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(h == 41) != 0 {
		goto dw
	}
dx:
	qG = m.G1
	if qG == 0 {
		goto dy
	}
	ff = dm
	fg = da
	fh = db
	fi = dc
	fj = dd
	fk = de
	fl = df
	fm = dg
	fn = dh
	fo = di
	fp = dj
	fq = dk
	fr = dl
s:
	qH = m.G1
	if qH == 0 {
		goto dz
	}
	fs = ff
dA:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(h == 42) != 0 {
		goto dB
	}
dC:
	qL = m.G1
	if qL == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 60
	iI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(H)))
	iK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(H)+16))
	iN = *(*int32)(unsafe.Add(a, uint32(H)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(H)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(H)+28))
	iQ = *(*int32)(unsafe.Add(a, uint32(H)+32))
	iR = *(*int32)(unsafe.Add(a, uint32(H)+36))
	iS = *(*int32)(unsafe.Add(a, uint32(H)+40))
	iT = *(*int32)(unsafe.Add(a, uint32(H)+44))
	iU = *(*int32)(unsafe.Add(a, uint32(H)+48))
	iV = *(*int32)(unsafe.Add(a, uint32(H)+52))
	iW = *(*int32)(unsafe.Add(a, uint32(H)+56))
	iX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = iJ
	az = iX
	d = iK
	S = iL
	dn = iM
	ft = iN
	C = iO
	fu = iP
	fv = iQ
	do = iR
	D = iS
	E = iT
	N = iU
	F = iV
	O = iW
	goto G
a:
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = w
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 4
	qR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(qR)))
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
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 60
	m.StepsLeft = b
	return 0
H:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	h = i4
	goto I
J:
	i6 = m.G0
	bR = i6 - 16
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = d
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = fw
	bS = base.B2i32(ao <= fw)
	bp = 1
	y = bR
	goto K
L:
	if bS != 0 {
		dy = dn
		dz = bS
		dA = do
		goto Q
	}
	dp = 2
	fx = *(*int32)(unsafe.Add(a, uint32(ao<<(uint(dp)%32)+az-4)))
	i8 = m.G0
	fy = 16
	dq = i8 - fy
	m.G0 = dq
	m.StepsLeft = b - 1
	fz = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = fz
	i9 = *(*int32)(unsafe.Add(a, uint32(fz+8)))
	m.StepsLeft = b - 1
	fA = Fn10780(m, i9)
	a = m.M
	b = m.StepsLeft
	m.G0 = dq + fy
	fB = base.B2i32(fA == 0)
	if fA == 0 {
		bW = ao
		bX = az
		dE = dp
		dF = fB
		dG = fx
		goto k
	}
	dr = dp
	bq = fB
	aQ = fx
	goto M
N:
	ds = 0
	jb = m.G1
	if jb == 2 {
		goto dE
	}
	aR = aQ
	fE = ds
dF:
	ji = m.G1
	if ji == 2 {
		goto dG
	}
	dt = ds
dH:
	jp = m.G1
	if jp == 0 {
		goto dI
	}
	bT = fE
	fG = ds
dJ:
	jq = m.G1
	if jq == 0 {
		goto dK
	}
	bU = bT
dL:
	jr = m.G1
	fH = 0
	if base.B2i32(jr == fH)|base.B2i32(dt == fH) != 0 {
		goto dM
	}
	du = aR
dN:
	ju = m.G1
	if ju == 0 {
		goto dO
	}
	br = du
	fI = bU
dP:
	jv = m.G1
	if jv == 0 {
		goto dQ
	}
	dv = fI
dR:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(dt == 1) != 0 {
		goto dS
	}
	fK = br
dT:
	jA = m.G1
	if jA == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jK = m.G1
	if jK == 1 {
		i = ao
		j = az
		k = d
		l = dr
		n = bq
		o = C
		p = bp
		q = aQ
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 0
		goto a
	}
	bV = dw
	goto O
dE:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 8
	jf = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(fD)))
	jh = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	aR = jg
	fE = jh
	goto dF
t:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = fN
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fL
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = fM
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 8
	dw = 0
	goto h
dG:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	dt = jo
	goto dH
dI:
	fF = *(*int32)(unsafe.Add(a, uint32(aR)))
	bT = fF
	fG = fF & 32768
	goto dJ
dK:
	if fG != 0 {
		br = aR
		fI = bT
		goto dP
	}
	bU = int32(uint32(bT)>>16) & 15
	goto dL
dM:
	m.StepsLeft = b - 1
	js = Fn5956(m, aR, bU)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		fL = aR
		fM = bU
		fN = 0
		goto t
	}
	du = js
	goto dN
dO:
	dw = du
	goto h
dQ:
	jw = *(*int32)(unsafe.Add(a, uint32(br+28)))
	dv = jw
	goto dR
dS:
	m.StepsLeft = b - 1
	jy = Fn5956(m, br, dv)
	a = m.M
	b = m.StepsLeft
	fJ = 1
	jz = m.G1
	if jz == fJ {
		fL = br
		fM = dv
		fN = fJ
		goto t
	}
	fK = jy
	goto dT
dU:
	dw = fK
	goto h
P:
	dx = ao - 1
	if dx != 0 {
		bW = dx
		bX = az
		dE = bV
		dF = bq
		dG = aQ
		goto k
	}
	fS = dx
	dB = bV
	dC = bq
	fT = aQ
	dD = 2
	goto T
R:
	fQ = dy
	fR = az
	goto S
U:
	dH = 0
	dI = dD
	T = dB
	aA = dC
	ag = bp
	I = 1
	goto X
V:
	jP = *(*int32)(unsafe.Add(a, uint32(bX)))
	fU = jP
	fV = 0
	fW = base.B2i32(bW == 1)
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dI
	fX = base.B2i32(I == 0)
	if I == 0 {
		bQ = dH
		cX = fX
		cY = d
		cZ = T
		c0 = aA
		c1 = C
		c2 = ag
		c3 = I
		c4 = D
		c5 = E
		c6 = N
		c7 = F
		c8 = O
		goto j
	}
	bY = base.B2i32(ag == 0)
	dJ = fX
	goto Z
aa:
	if bY != 0 {
		ga = bY
		bB = dJ
		J = aA
		U = ag
		goto ai
	}
	fY = *(*int32)(unsafe.Add(a, _consts[47]))
	ah = fY
	bZ = base.B2i32(fY == 2)
	goto ab
ac:
	if bZ != 0 {
		dR = bZ
		dS = aA
		dT = ag
		goto l
	}
	jT = base.B2i32(ah == 0)
	if ah == 0 {
		bt = jT
		bu = aA
		bv = ag
		goto d
	}
	fZ = ah & 3
	if fZ != 0 {
		bt = fZ
		bu = aA
		bv = ag
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	jU = base.B2i32(bs&31 != 5)
	if bs&31 != 5 {
		bt = bs
		bu = jU
		bv = ag
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	dK = base.B2i32(f0 != 1)
	if f0 != 1 {
		bt = bs
		bu = dK
		bv = ag
		goto d
	}
	f1 = ah + 16
	if bs&8192 != 0 {
		goto dV
	}
	b0 = f1
dW:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	f3 = base.B2i32(f2 == 10)
	if f2 == 10 {
		dR = f3
		dS = dK
		dT = b0
		goto l
	}
	bt = f3
	bu = dK
	bv = b0
d:
	dL = bt
	dM = bu
	dN = bv
	goto ad
dV:
	jV = *(*int32)(unsafe.Add(a, uint32(f1)))
	b0 = jV
	goto dW
ae:
	bw = 0
	jX = m.G1
	if jX == 2 {
		goto dX
	}
	aB = 1
	bx = 25257028
	b1 = bw
	f4 = bw
	f5 = bw
	dO = bw
dY:
	j8 = m.G1
	if j8 == 2 {
		goto dZ
	}
	by = bw
d0:
	kf = m.G1
	if kf == 0 {
		goto d1
	}
	dP = f4
	aT = f5
d2:
	kj = m.G1
	if kj == 0 {
		goto d3
	}
	b2 = dP
d4:
	kl = m.G1
	f7 = 0
	if base.B2i32(kl == f7)|base.B2i32(by == f7) != 0 {
		goto d5
	}
	bz = b2
d6:
	ko = m.G1
	if ko == 0 {
		goto d7
	}
	bA = dO
d8:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(by == 1) != 0 {
		goto d9
	}
	b3 = bx
ea:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(by == 2) != 0 {
		goto eb
	}
	dQ = aB
ec:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(by == 3) != 0 {
		goto ed
	}
i:
	ky = m.G1
	if ky == 0 {
		goto ee
	}
u:
	f9 = 1
	kI = m.G1
	if kI == f9 {
		i = ah
		j = dL
		k = d
		l = T
		n = dM
		o = C
		p = dN
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = f9
		goto a
	}
	goto af
dX:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 24
	j1 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	j3 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	j6 = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	j7 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aB = j2
	bx = j7
	b1 = j3
	f4 = j4
	f5 = j5
	dO = j6
	goto dY
e:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = b8
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b4
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = b7
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 24
	goto u
dZ:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	by = ke
	goto d0
d1:
	kg = m.G0
	f6 = kg - 16
	m.G0 = f6
	m.StepsLeft = b - 1
	kh = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	dP = base.B2i32(ki == 2)
	aT = f6
	goto d2
d3:
	if dP != 0 {
		goto i
	}
	kk = *(*int32)(unsafe.Add(a, _consts[48]))
	if int32(uint32(kk)>>(uint(aB)%32))&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = b1
	b2 = aT + 12
	goto d4
d5:
	m.StepsLeft = b - 1
	km = Fn11098(m, b2)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		b4 = aB
		b5 = bx
		b6 = b2
		b7 = dO
		b8 = 0
		goto e
	}
	bz = km
	goto d6
d7:
	kp = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bA = kp
	goto d8
d9:
	m.StepsLeft = b - 1
	kr = Fn5044(m, 0, bz, bA, bx, b1)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	ks = m.G1
	if ks == f8 {
		b4 = aB
		b5 = bx
		b6 = bz
		b7 = bA
		b8 = f8
		goto e
	}
	b3 = kr
	goto ea
eb:
	m.StepsLeft = b - 1
	ku = Fn5050(m, aB)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		b4 = aB
		b5 = b3
		b6 = bz
		b7 = bA
		b8 = 2
		goto e
	}
	dQ = ku
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn5049(m, b3, dQ)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		b4 = dQ
		b5 = b3
		b6 = bz
		b7 = bA
		b8 = 3
		goto e
	}
	goto i
ee:
	m.G0 = aT + 16
	goto u
ag:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ah
	goto ah
aj:
	b9 = ga
	goto ak
al:
	if b9 != 0 {
		gk = b9
		aC = bB
		goto ax
	}
	kM = *(*int32)(unsafe.Add(a, _consts[49]))
	bC = kM
	goto am
an:
	gb = kN
	goto ao
ap:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(h == 2) != 0 {
		goto ef
	}
	dU = bC
eg:
	kR = m.G1
	if kR == 0 {
		goto eh
	}
ei:
	gc = dU
	goto aq
ef:
	m.StepsLeft = b - 1
	kP = Fn9946(m, 25222608, 5)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		i = bC
		j = bB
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
	dU = kP
	goto eg
eh:
	*(*int32)(unsafe.Add(a, _consts[49])) = dU
	goto ei
ar:
	ca = gc
	goto as
at:
	gd = 1
	m.StepsLeft = b - 1
	kU = Fn4452(m, T, 28507756, 0, gd, ca)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == gd {
		i = ca
		j = bB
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
	ge = kU
	goto au
av:
	gf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gg = base.B2i32(gf != 10)
	gh = gg & base.B2i32(gf&-3 != 0)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = gh
	gi = gh
	gj = gg
	goto aw
ay:
	kY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = base.B2i32(kY != 2)
	goto az
aA:
	gl = kZ
	goto aB
aC:
	k0 = m.G1
	if S != 0 {
		goto ej
	}
	gm = 1
ek:
	if gm != 0 {
		goto el
	}
	dW = aV
em:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(h == 5) != 0 {
		goto en
	}
	dX = dW
eo:
	k8 = m.G1
	if k8 == 0 {
		goto ep
	}
	gn = dX
	goto aD
ej:
	gm = k0
	goto ek
el:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(h == 4) != 0 {
		goto eq
	}
	dV = aV
er:
	k4 = m.G1
	if k4 == 0 {
		eW = dV
		eX = aC
		cW = d
		eY = T
		eZ = J
		e0 = C
		e1 = U
		e2 = I
		e3 = D
		e4 = E
		e5 = N
		e6 = F
		e7 = O
		goto q
	}
	dW = dV
	goto em
eq:
	m.StepsLeft = b - 1
	k2 = Fn11033(m, d)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		i = aV
		j = aC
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
	dV = k2
	goto er
en:
	m.StepsLeft = b - 1
	k6 = Fn3984(m, S, d)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		i = dW
		j = aC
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
	dX = k6
	goto eo
ep:
	eW = dX
	eX = aC
	cW = S
	eY = T
	eZ = J
	e0 = C
	e1 = U
	e2 = I
	e3 = D
	e4 = E
	e5 = N
	e6 = F
	e7 = O
	goto q
aE:
	la = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cb = base.B2i32(la == 0)
	goto aF
aG:
	if cb != 0 {
		bd = cb
		be = aC
		bf = T
		bg = J
		bh = C
		bi = U
		bj = I
		bk = D
		bl = E
		bm = N
		bn = F
		bo = O
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	dY = gp
	cc = base.B2i32(gp&18432 == 2048)
	ai = d
	goto aH
aI:
	if cc != 0 {
		d1 = dY
		aj = ai
		goto aO
	}
	if ai == 0 {
		goto v
	}
	if ai&3 != 0 {
		goto v
	}
	bD = ai + 4
f:
	cd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if cd == 0 {
		goto es
	}
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if ld&8220 != 0 {
		goto et
	}
	gs = cd
eu:
	gt = gs
ev:
	ce = gt
	goto aJ
v:
	switch ai {
	case 0:
		bD = 28506244
		goto f
	default:
	case 2:
		goto ew
	case 6:
		goto ex
	}
	if ai&1 != 0 {
		goto ey
	}
	gq = 28507740
ez:
	bD = gq
	goto f
ex:
	bD = 28506240
	goto f
ew:
	bD = 28506236
	goto f
ey:
	gq = 28506172
	goto ez
es:
	gt = 0
	goto ev
et:
	gr = cd
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(gr+20)))
	le = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if le&8220 != 0 {
		gr = dZ
		goto eA
	}
	gs = dZ
	goto eu
aK:
	gu = 1
	m.StepsLeft = b - 1
	lg = Fn9480(m, ce, ai, gu)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == gu {
		i = ce
		j = cc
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
	d0 = lg
	goto aL
aM:
	lj = *(*int32)(unsafe.Add(a, uint32(d0)))
	gv = lj
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj
	gw = aj + 16
	if d1&8192 != 0 {
		goto eB
	}
	gx = gw
eC:
	lm = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	gy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aD = gy
	cf = base.B2i32(gy == 0)
	f = gx
	g = lm
	goto aQ
eB:
	ll = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = ll
	goto eC
aR:
	if cf != 0 {
		d2 = cf
		goto w
	}
	gz = aD & 3
	if gz != 0 {
		d2 = gz
		goto w
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aD)))
	gB = base.B2i32(gA&31 == 5)
	if gA&31 == 5 {
		at = aD
		gC = gB
		goto aX
	}
	d2 = gB
w:
	d3 = d2
	goto aS
aT:
	m.StepsLeft = b - 1
	lp = Fn7622(m, aD, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		i = aD
		j = d3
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
	d4 = lp
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d4
	goto aW
aY:
	lt = *(*int32)(unsafe.Add(a, uint32(at+12)))
	lu = *(*int32)(unsafe.Add(a, _consts[50]))
	aE = base.B2i32(lu != at)
	aF = lt
	goto aZ
a0:
	gD = lv
	goto a1
a2:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(h == 8) != 0 {
		goto eD
	}
	d8 = U
eE:
	l6 = m.G1
	if l6 == 0 {
		c = d8
		goto a6
	}
	d9 = d8
	goto a3
eD:
	gE = 0
	lx = m.G1
	if lx == 2 {
		goto eF
	}
	cg = aj
	gG = gE
eG:
	lE = m.G1
	if lE != 0 {
		goto eH
	}
	d5 = 0
eI:
	lF = m.G1
	lG = m.G1
	if lG == 2 {
		goto eJ
	}
	gH = gE
eK:
	if base.B2i32(lF == 0)|base.B2i32(gH == 0) != 0 {
		goto eL
	}
	d6 = cg
eM:
	lP = m.G1
	if lP == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l5 = m.G1
	if l5 == 1 {
		i = at
		j = aE
		k = d
		l = aj
		n = J
		o = C
		p = U
		q = aF
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 8
		goto a
	}
	d8 = gK
	goto eE
eO:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = 0
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cg
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = d5
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 + 8
	gK = 0
	goto x
eF:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 8
	lB = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(gF)))
	lD = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	cg = lC
	gG = lD
	goto eG
eH:
	d5 = gG
	goto eI
eJ:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	gH = lM
	goto eK
eL:
	m.StepsLeft = b - 1
	lN = Fn4561(m, cg)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto eO
	}
	d6 = lN
	goto eM
eN:
	if d6 < 0 {
		d7 = d5
		goto y
	}
	gI = d6 & 16777215
	lQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if lQ <= gI {
		d7 = 0
		goto y
	}
	lR = *(*int32)(unsafe.Add(a, uint32(gI<<4)+uint32(_consts[52])))
	d7 = lR
y:
	gK = d7
	goto x
a4:
	m.StepsLeft = b - 1
	l8 = Fn4598(m, aj, at)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		i = at
		j = aE
		k = d
		l = aj
		n = J
		o = C
		p = d9
		q = aF
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 9
		goto a
	}
	gL = l8
	goto a5
a7:
	e = aj
	goto a8
a9:
	if aF != 0 {
		ha = at
		hb = aE
		hc = J
		a0 = C
		ar = aF
		hd = D
		a1 = E
		he = F
		goto bE
	}
	mc = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		bd = mc
		be = aE
		bf = e
		bg = J
		bh = C
		bi = c
		bj = aF
		bk = D
		bl = E
		bm = f
		bn = F
		bo = g
		goto c
	}
	gM = 0
	gN = f
	gO = f
	gP = gM
	gQ = gM
	P = c + 16
	goto ba
bb:
	m.StepsLeft = b - 1
	me = Fn4606(m, Q, e, y, c)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = ch
		p = c
		q = ci
		r = ak
		s = bE
		t = f
		u = P
		v = g
		w = 10
		goto a
	}
	ea = me
	goto bc
bd:
	if ea == 13 {
		goto eP
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = gR
	eb = gR
eQ:
	cj = eb + Q
	ck = eb
	goto be
eP:
	mh = *(*int32)(unsafe.Add(a, uint32(y)))
	eb = mh
	goto eQ
bf:
	m.StepsLeft = b - 1
	mj = Fn4604(m, cj, e, c)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = cj
		p = c
		q = ck
		r = ak
		s = bE
		t = f
		u = P
		v = g
		w = 11
		goto a
	}
	ec = mj
	goto bg
bh:
	mm = *(*int32)(unsafe.Add(a, uint32(P)))
	mn = *(*int32)(unsafe.Add(a, uint32(y)))
	cl = mn + Q
	aG = ec + ck
	aW = mm
	goto bi
bj:
	m.StepsLeft = b - 1
	mp = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, cl, e, c)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = cl
		p = c
		q = aG
		r = ak
		s = aW
		t = f
		u = P
		v = g
		w = 12
		goto a
	}
	cm = mp
	goto bk
bl:
	if cm != 0 {
		goto eR
	}
	if ac != 0 {
		goto eS
	}
	gS = Q
eT:
	aX = Q + aG
	cn = gS
	co = ap
	cp = ak
z:
	gT = 0
	gU = base.B2i32(uint32(aX) < uint32(e))
	if uint32(aX) < uint32(e) {
		Q = aX
		ac = cn
		ap = co
		ch = gU
		ci = gT
		ak = cp
		bE = aW
		goto m
	}
	cq = aX
	bF = cn
	ee = co
	gV = gU
	bG = gT
	gW = cp
eU:
	if bF == 0 {
		bd = cq
		be = bF
		bf = e
		bg = ee
		bh = gV
		bi = c
		bj = bG
		bk = gW
		bl = aW
		bm = f
		bn = P
		bo = g
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bG != 0 {
		goto eV
	}
	gX = 0
eW:
	gY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gY != 0 {
		goto eX
	}
	ef = bG
eY:
	aa = cq
	cr = ef + (cq - bF)
	cs = ef
	aq = bF - f
	al = bG
	V = ms
	am = gY
	goto bm
eR:
	if Q == ak {
		cq = Q
		bF = ac
		ee = ap
		gV = cm
		bG = aG
		gW = ak
		goto eU
	}
	ed = Q + aG
	if ac != 0 {
		aX = ed
		cn = ac
		co = 0 - aG
		cp = ed
		goto z
	}
	aX = ed
	cn = 0
	co = ap
	cp = ak
	goto z
eS:
	gS = ac
	goto eT
eV:
	gX = ee
	goto eW
eX:
	ef = gX
	goto eY
bn:
	m.StepsLeft = b - 1
	mu = Fn9591(m, V, aq, cr)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		i = aa
		j = cr
		k = d
		l = e
		n = cs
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
	aH = mu
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn9571(m, aH, V)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		i = aa
		j = aH
		k = d
		l = e
		n = cs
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
	goto bq
br:
	aY = cs
	goto bs
bt:
	gZ = my
	goto bu
bv:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(h == 15) != 0 {
		goto eZ
	}
	eg = aH
e0:
	mD = m.G1
	if mD == 0 {
		g7 = eg
		g8 = aY
		goto bB
	}
	ct = eg
	goto bw
eZ:
	m.StepsLeft = b - 1
	mB = Fn3984(m, S, aH)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		i = aa
		j = aH
		k = d
		l = e
		n = aY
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
	eg = mB
	goto e0
bx:
	m.StepsLeft = b - 1
	mF = Fn11033(m, ct)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		i = aa
		j = ct
		k = d
		l = e
		n = aY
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
	g0 = mF
	goto by
bz:
	eh = V + 16
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	ei = base.B2i32(g1&32 == 0)
	if g1&32 == 0 {
		goto e1
	}
	mI = *(*int32)(unsafe.Add(a, uint32(eh)))
	g2 = mI
e2:
	if g2 != f {
		fe = aa
		da = eh
		db = d
		dc = e
		dd = ei
		de = aq
		df = c
		dg = al
		dh = V
		di = am
		dj = f
		dk = P
		dl = g
		goto r
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	g4 = base.B2i32(g != g3)
	if g != g3 {
		fe = aa
		da = g4
		db = d
		dc = e
		dd = ei
		de = aq
		df = c
		dg = al
		dh = V
		di = am
		dj = f
		dk = P
		dl = g
		goto r
	}
	g5 = g4
	g6 = ei
	goto bA
e1:
	g2 = eh
	goto e2
bC:
	aZ = 0
	g9 = base.B2i32(uint32(aa) < uint32(e))
	if uint32(aa) < uint32(e) {
		Q = aa
		ac = aZ
		ap = aZ
		ch = g9
		ci = al
		ak = aZ
		bE = am
		goto m
	}
	ej = aZ
	ek = aZ
	el = g9
	em = aZ
	goto bD
bF:
	cu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hf = cu + 16
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	if mM&32 != 0 {
		goto e3
	}
	hg = hf
e4:
	hh = 12
	hi = *(*int32)(unsafe.Add(a, uint32(cu+hh)))
	mO = *(*int32)(unsafe.Add(a, uint32(c+hh)))
	en = cu
	cv = hi
	aI = base.B2i32(hi != mO)
	ad = hg
	cw = 1
	goto bG
e3:
	mN = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = mN
	goto e4
bH:
	if aI != 0 {
		ep = en
		hl = cv
		z = cw
		goto bN
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cx = cv + ad
	cy = mQ
	goto bI
bJ:
	m.StepsLeft = b - 1
	mS = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, ad, cx, c)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		i = cx
		j = cy
		k = d
		l = e
		n = aI
		o = a0
		p = c
		q = ar
		r = ad
		s = a1
		t = f
		u = cw
		v = g
		w = 17
		goto a
	}
	eo = mS
	goto bK
bL:
	mV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hj = mV
	hk = base.B2i32(eo == 0)
	goto bM
bO:
	hm = *(*int32)(unsafe.Add(a, _consts[50]))
	cz = base.B2i32(hm != ep)
	cA = hm
	goto bP
bQ:
	if cz != 0 {
		eA = cz
		eB = cA
		x = ar
		A = ad
		goto n
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if mY == 1 {
		goto e5
	}
e6:
	m0 = *(*int32)(unsafe.Add(a, _consts[53]))
	m1 = *(*int32)(unsafe.Add(a, _consts[54]))
	cB = m0
	bH = m1
	goto bR
e5:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	mZ = base.B2i32(hn&1 == 0)
	if hn&1 == 0 {
		eA = mZ
		eB = cA
		x = ar
		A = ad
		goto n
	}
	goto e6
bS:
	m.StepsLeft = b - 1
	m3 = Fn9473(m, cB, ad, ar, bH)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		i = cB
		j = bH
		k = d
		l = e
		n = aI
		o = a0
		p = c
		q = ar
		r = ad
		s = a1
		t = f
		u = z
		v = g
		w = 18
		goto a
	}
	a2 = m3
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a2
	goto bV
bW:
	ho = 0
	m7 = m.G1
	if m7 == 2 {
		goto e7
	}
	cC = c
	hq = ho
e8:
	ne = m.G1
	if ne == 2 {
		goto e9
	}
	hr = ho
fa:
	nl = m.G1
	if nl == 0 {
		goto fb
	}
	bI = hq
fc:
	nn = m.G1
	if nn == 0 {
		goto fd
	}
	es = cC
fe:
	nq = m.G1
	hv = 0
	if base.B2i32(nq == hv)|base.B2i32(hr == hv) != 0 {
		goto ff
	}
fg:
	ns = m.G1
	if ns == 0 {
		goto fh
	}
	et = es
A:
	nt = m.G1
	if nt == 0 {
		goto fi
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nD = m.G1
	if nD == 1 {
		i = a2
		j = bH
		k = d
		l = e
		n = aI
		o = a0
		p = c
		q = ar
		r = ad
		s = a1
		t = f
		u = z
		v = g
		w = 19
		goto a
	}
	cD = hx
	goto bX
e7:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 8
	nb = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(hp)))
	nd = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	cC = nc
	hq = nd
	goto e8
fj:
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = 0
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 4
	nz = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = es
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = bI
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 8
	hx = 0
	goto B
e9:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	hr = nk
	goto fa
fb:
	nm = m.G0
	hs = nm - 16
	m.G0 = hs
	bI = hs
	goto fc
fd:
	if cC == 0 {
		goto fk
	}
	no = *(*int32)(unsafe.Add(a, uint32(cC+68)))
	eq = no & 16777215
	ht = base.B2i32(255 < uint32(eq))
	if ht == 0 {
		goto fl
	}
	hu = ht
fm:
	*(*int32)(unsafe.Add(a, uint32(bI))) = eq
	es = hu
	goto fe
fk:
	et = 2
	goto A
fl:
	np = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	er = Fn3994(m, np, eq)
	a = m.M
	b = m.StepsLeft
	if er != 2 {
		et = er
		goto A
	}
	hu = er
	goto fm
ff:
	m.StepsLeft = b - 1
	Fn5066(m, 25183959, bI)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		goto fj
	}
	goto fg
fh:
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	m.G0 = bI + 16
	hx = et
	goto B
bY:
	cE = 0
	hy = 2
	nF = m.G1
	if nF == hy {
		goto fn
	}
	bJ = a2
	eu = cD
	cF = cE
	ev = hy
	hz = cE
	hA = cE
fo:
	nQ = m.G1
	if nQ == 2 {
		goto fp
	}
	ew = cE
fq:
	nX = m.G1
	if nX == 0 {
		goto fr
	}
	cG = eu
	cH = hz
	ex = hA
fs:
	nZ = m.G1
	hB = 0
	if base.B2i32(nZ == hB)|base.B2i32(ew == hB) != 0 {
		goto ft
	}
	ey = cG
fu:
	n2 = m.G1
	if n2 == 0 {
		goto fv
	}
	ez = cF
fw:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(ew == 1) != 0 {
		goto fx
	}
	hE = bJ
fy:
	n7 = m.G1
	if n7 == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oh = m.G1
	if oh == 1 {
		i = a2
		j = cD
		k = d
		l = e
		n = aI
		o = a0
		p = c
		q = ar
		r = ad
		s = a1
		t = f
		u = z
		v = g
		w = 20
		goto a
	}
	a6 = hI
	goto bZ
fn:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 24
	nJ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(a3)))
	nL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bJ = nK
	eu = nP
	cF = nL
	ev = nM
	hz = nN
	hA = nO
	goto fo
D:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = hH
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bJ
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = hG
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = ex
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 24
	hI = 0
	goto C
fp:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 4
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	ew = nW
	goto fq
fr:
	nY = m.G0
	a4 = nY - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = bJ
	cG = a4 + 12
	cH = a4
	ex = a4 + 8
	goto fs
ft:
	hC = 1
	m.StepsLeft = b - 1
	n0 = Fn10482(m, hC, cG, ex, cF, ev)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == hC {
		hF = cG
		hG = cF
		hH = 0
		goto D
	}
	ey = n0
	goto fu
fv:
	n3 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	ez = n3
	goto fw
fx:
	m.StepsLeft = b - 1
	n5 = Fn10483(m, ez, bJ, ey)
	a = m.M
	b = m.StepsLeft
	hD = 1
	n6 = m.G1
	if n6 == hD {
		hF = ey
		hG = ez
		hH = hD
		goto D
	}
	hE = n5
	goto fy
fz:
	m.G0 = cH + 16
	hI = hE
	goto C
b0:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a6
	hJ = a6 + 16
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	hK = 0
	hL = base.B2i32(oj&32 == hK)
	if hL == hK {
		goto fA
	}
	hM = hJ
fB:
	hN = a6 + 12
	ol = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = hN
	hP = hL
	hQ = ol
	hR = hM
	goto b1
fA:
	ok = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hM = ok
	goto fB
b2:
	hS = aI
	goto b3
b4:
	hT = eC
	goto b5
b7:
	op = base.B2i32(uint32(e) <= uint32(ae))
	if uint32(e) <= uint32(ae) {
		eN = ae
		aK = op
		G = K
		X = eF
		Y = a7
		goto p
	}
	m.StepsLeft = b - 1
	cI = Fn8706(m, A, x, ae, e-ae, c)
	a = m.M
	b = m.StepsLeft
	hV = base.B2i32(cI < 0)
	if cI < 0 {
		eN = ae
		aK = cI
		G = K
		X = hV
		Y = a7
		goto p
	}
	af = ae + cI
	eG = hV
	goto b8
b9:
	m.StepsLeft = b - 1
	or = Fn8909(m, c, ae, af, e)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		i = ae
		j = af
		k = d
		l = e
		n = K
		o = eG
		p = c
		q = x
		r = A
		s = a7
		t = f
		u = z
		v = g
		w = 21
		goto a
	}
	bK = or
	goto ca
cb:
	hW = base.B2i32(bK != af)
	if bK != af {
		ae = bK
		hU = af
		eF = hW
		goto b6
	}
	hX = hW
	goto cc
cd:
	hY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hZ = 0
	B = af + x
	eH = hY
	bL = base.B2i32((z|base.B2i32(hY == hZ))&1 == hZ)
	goto ce
cf:
	if bL != 0 {
		a8 = B
		goto cg
	}
	if eH != 0 {
		goto fC
	}
	h0 = B
fD:
	cM = af
	aJ = h0
	cN = bL
	goto g
fC:
	h0 = af
	goto fD
ch:
	m.StepsLeft = b - 1
	ox = Fn8911(m, c, K, B, B)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		i = B
		j = af
		k = d
		l = e
		n = K
		o = a8
		p = c
		q = x
		r = A
		s = bL
		t = f
		u = z
		v = g
		w = 22
		goto a
	}
	W = ox
	goto ci
cj:
	oA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cJ = oA
	goto ck
cl:
	m.StepsLeft = b - 1
	oC = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, W, B, c)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a8
		p = c
		q = x
		r = A
		s = cJ
		t = f
		u = z
		v = g
		w = 23
		goto a
	}
	cK = oC
	goto cm
cn:
	h1 = base.B2i32(cK == 0)
	if cK == 0 {
		cM = W
		aJ = a8
		cN = h1
		goto g
	}
	bM = h1
	goto co
cp:
	m.StepsLeft = b - 1
	oG = Fn8911(m, c, K, W, W)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a8
		p = c
		q = x
		r = A
		s = bM
		t = f
		u = z
		v = g
		w = 24
		goto a
	}
	a9 = oG
	goto cq
cr:
	cM = W
	aJ = W
	cN = bM
	goto g
cs:
	m.StepsLeft = b - 1
	oK = Fn4606(m, a9, W, 0, c)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a9
		p = c
		q = x
		r = A
		s = bM
		t = f
		u = z
		v = g
		w = 25
		goto a
	}
	cL = oK
	goto ct
cu:
	oN = base.B2i32(cL == 13)
	if cL == 13 {
		goto fE
	}
	h2 = W
fF:
	h3 = h2
	h4 = oN
	goto cv
fE:
	h2 = a9
	goto fF
cw:
	oP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	au = oP
	cO = aJ - K
	ab = K - f
	goto cx
cy:
	m.StepsLeft = b - 1
	oR = Fn9591(m, au, ab, cO)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		i = B
		j = au
		k = d
		l = e
		n = cO
		o = aJ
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
	av = oR
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn9571(m, av, au)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		i = B
		j = au
		k = d
		l = e
		n = av
		o = aJ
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
	goto cB
cC:
	aw = aJ
	goto cD
cE:
	h5 = oV
	goto cF
cG:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(h == 28) != 0 {
		goto fG
	}
	eI = au
fH:
	o0 = m.G1
	if o0 == 0 {
		goto fI
	}
	ax = eI
	goto cH
fG:
	m.StepsLeft = b - 1
	oY = Fn3984(m, S, av)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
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
	eI = oY
	goto fH
fI:
	eC = B
	eD = eI
	K = B
	eE = aw
	a7 = ab
	goto o
cI:
	m.StepsLeft = b - 1
	o2 = Fn11033(m, av)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == 1 {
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
	h6 = o2
	goto cJ
cK:
	cP = ax + 16
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if o5&32 != 0 {
		goto fJ
	}
	h7 = cP
fK:
	if h7 != f {
		ff = B
		fg = ax
		fh = d
		fi = e
		fj = cP
		fk = aw
		fl = c
		fm = x
		fn = A
		fo = ab
		fp = f
		fq = z
		fr = g
		goto s
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if g != o7 {
		ff = B
		fg = ax
		fh = d
		fi = e
		fj = cP
		fk = aw
		fl = c
		fm = x
		fn = A
		fo = ab
		fp = f
		fq = z
		fr = g
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	h8 = bN + 16
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+1)))
	o8 = base.B2i32(h9&32 == 0)
	if h9&32 == 0 {
		goto fL
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = o9
fM:
	eJ = base.B2i32(ia != A)
	if eJ == 0 {
		goto fN
	}
	id = B
	ie = o8
fO:
	ig = id
	eK = eJ
	eL = ie
	eM = bN
	goto cL
fJ:
	o6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	h7 = o6
	goto fK
fL:
	ia = h8
	goto fM
fN:
	ib = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	ic = base.B2i32(x == ib)
	if x == ib {
		eC = ic
		eD = eJ
		K = B
		eE = bN
		a7 = ab
		goto o
	}
	id = ic
	ie = B
	goto fO
cM:
	pb = *(*int32)(unsafe.Add(a, _consts[56]))
	cQ = pb
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5036(m, cQ, 25291633, 0)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		i = cQ
		j = eK
		k = d
		l = e
		n = eL
		o = eM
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
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	pg = base.B2i32(uint32(e) <= uint32(G))
	if uint32(e) <= uint32(G) {
		bd = pg
		be = aK
		bf = e
		bg = G
		bh = X
		bi = c
		bj = x
		bk = A
		bl = Y
		bm = f
		bn = z
		bo = g
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ba = base.B2i32(ph == 0)
	goto cS
cT:
	ih = pi
	goto cU
cV:
	ii = pj
	goto cW
cX:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(h == 31) != 0 {
		goto fP
	}
	R = ba
fQ:
	pn = m.G1
	if pn == 0 {
		goto fR
	}
	cR = aK
fS:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(h == 32) != 0 {
		goto fT
	}
	cS = cR
fU:
	ps = m.G1
	if ps == 0 {
		goto fV
	}
	bO = cS
fW:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(h == 33) != 0 {
		goto fX
	}
	bb = e
fY:
	pw = m.G1
	if pw|bb == 0 {
		goto fZ
	}
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(h == 34) != 0 {
		goto f0
	}
	cT = bO
f1:
	pA = m.G1
	if pA == 0 {
		goto f2
	}
	il = R
	eO = cT
	an = bb
	goto cY
fP:
	m.StepsLeft = b - 1
	pl = Fn8911(m, c, G, e, e)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		i = ba
		j = aK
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
	R = pl
	goto fQ
fR:
	po = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cR = po
	goto fS
fT:
	m.StepsLeft = b - 1
	pq = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, R, e, c)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		i = R
		j = cR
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
	cS = pq
	goto fU
fV:
	ij = base.B2i32(cS == 0)
	if cS == 0 {
		aM = R
		aN = ij
		as = e
		goto b
	}
	bO = ij
	goto fW
fX:
	m.StepsLeft = b - 1
	pu = Fn8911(m, c, G, R, R)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		i = R
		j = bO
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
	bb = pu
	goto fY
fZ:
	aM = R
	aN = bO
	as = R
	goto b
f0:
	m.StepsLeft = b - 1
	py = Fn4606(m, bb, R, 0, c)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		i = R
		j = bO
		k = d
		l = bb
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
	cT = py
	goto f1
f2:
	pB = base.B2i32(cT == 13)
	if cT == 13 {
		goto f3
	}
	ik = R
f4:
	aM = R
	aN = pB
	as = ik
	goto b
f3:
	ik = bb
	goto f4
cZ:
	pD = base.B2i32(an-G < x)
	if an-G < x {
		aM = pD
		aN = eO
		as = an
		goto b
	}
	eP = an - x
	if x != 0 {
		goto f5
	}
f6:
	cU = 0
f7:
	if cU != 0 {
		aM = eP
		aN = cU
		as = an
		goto b
	}
	aL = eP
	eT = cU
	goto c0
f5:
	eQ = eP
	eR = A
	im = x
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	in = pE - pF
	if in != 0 {
		cU = in
		goto f7
	}
	eS = 1
	io = im - eS
	if io != 0 {
		eQ = eQ + eS
		eR = eR + eS
		im = io
		goto f8
	}
	goto f6
c1:
	m.StepsLeft = b - 1
	pH = Fn8916(m, c, G, aL, an)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == 1 {
		i = aL
		j = eT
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
	cV = pH
	goto c2
c3:
	pK = base.B2i32(aL == cV)
	if aL == cV {
		goto f9
	}
	ip = an
ga:
	iq = pK
	ir = ip
	goto c4
f9:
	ip = aL
	goto ga
c5:
	pM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bc = pM
	aO = G - f
	aP = as - G
	goto c6
c7:
	m.StepsLeft = b - 1
	pO = Fn9591(m, bc, aO, aP)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		i = bc
		j = aO
		k = d
		l = as
		n = aP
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
	ay = pO
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn9571(m, ay, bc)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		i = bc
		j = aO
		k = d
		l = ay
		n = aP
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
	goto da
db:
	bP = bc
	goto dc
dd:
	is = pS
	goto de
df:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(h == 38) != 0 {
		goto gb
	}
	eU = bP
gc:
	pX = m.G1
	if pX == 0 {
		iu = eU
		goto dj
	}
	eV = eU
	goto dg
gb:
	m.StepsLeft = b - 1
	pV = Fn3984(m, S, ay)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		i = bP
		j = aO
		k = d
		l = ay
		n = aP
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
	eU = pV
	goto gc
dh:
	m.StepsLeft = b - 1
	pZ = Fn11033(m, ay)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		i = eV
		j = aO
		k = d
		l = ay
		n = aP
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
	it = pZ
	goto di
dk:
	iv = y + 12
	*(*int32)(unsafe.Add(a, uint32(y))) = iv
	p2 = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = p2
	goto dl
dm:
	ix = S
	goto dn
do:
	iy = d
	goto dp
dq:
	m.G0 = y + 16
	m.StepsLeft = b
	return cW
dr:
	iz = 0
	p6 = m.G1
	if p6 == 2 {
		goto gd
	}
	c9 = bQ
	e9 = iz
	fa = 1
ge:
	qe = m.G1
	if qe == 2 {
		goto gf
	}
	fb = iz
gg:
	ql = m.G1
	iA = 0
	if base.B2i32(ql == iA)|base.B2i32(fb == iA) != 0 {
		goto gh
	}
	fc = c9
gi:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(fb == 1) != 0 {
		goto gj
	}
gk:
	qq = m.G1
	if qq == 0 {
		goto gl
	}
gm:
	qA = m.G1
	if qA == 1 {
		i = bQ
		j = cX
		k = cY
		l = cZ
		n = c0
		o = c1
		p = c2
		q = c3
		r = c4
		s = c5
		t = c6
		u = c7
		v = c8
		w = 40
		goto a
	}
	goto ds
gd:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 12
	qa = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(e8)))
	qc = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	c9 = qb
	e9 = qc
	fa = qd
	goto ge
E:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = iD
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + 4
	qw = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = iC
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(fd)+8)) = fa
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 12
	goto gm
gf:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	fb = qk
	goto gg
gh:
	m.StepsLeft = b - 1
	qm = Fn10800(m, c9, e9, fa)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		iC = c9
		iD = 0
		goto E
	}
	fc = qm
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn5210(m, fc)
	a = m.M
	b = m.StepsLeft
	iB = 1
	qp = m.G1
	if qp == iB {
		iC = fc
		iD = iB
		goto E
	}
	goto gk
gl:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	qD = *(*int32)(unsafe.Add(a, _consts[56]))
	dm = qD
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn5036(m, dm, 25291633, 0)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		i = dm
		j = da
		k = db
		l = dc
		n = dd
		o = de
		p = df
		q = dg
		r = dh
		s = di
		t = dj
		u = dk
		v = dl
		w = 41
		goto a
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	qI = *(*int32)(unsafe.Add(a, _consts[56]))
	fs = qI
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn5036(m, fs, 25291633, 0)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		i = fs
		j = fg
		k = fh
		l = fi
		n = fj
		o = fk
		p = fl
		q = fm
		r = fn
		s = fo
		t = fp
		u = fq
		v = fr
		w = 42
		goto a
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, kJ, kK, kL, kM, kN, ac, kO, kP, kQ, kR, kS, kT, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, ir, H, cs, f, as, is, N int32
	var aG, ak, a9, O, ed, aH, F, am, T, af, ap, k6, k7, k8, k9, la int32
	var lb, lc, g, ld, le, it, bU, c, lf, iu, iv, lg, lh, li, lj, lk int32
	var ll, lm, aA, ln, lo, lp, lq, lr, ls, lt, iw, lu, ix, lv, lw, lx int32
	var iy, ly, lz, iz, iA, lA, lB, lC, lD, lE, lF, iB, lG, lH, lI, lJ int32
	var lK, iC, lL, e, lM, lN, ct, iD, lO, iE, lP, lQ, lR, lS, lT, iF int32
	var lU, lV, cu, iG, lW, ee, lX, lY, lZ, l5, l6, l7, l8, l9, iH, ma int32
	var mb, ef, mc, iI, md, me, eg, mf, mg, mh, mi, mj, mk, iJ, ml, mm int32
	var mn, iK, iL, mo, bV, mp, mq, ba, mr, ms, iM, cv, cw, mt, iN, eh int32
	var ei, mu, mv, mw, mx, my, mz, mA, mB, cx, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, iO, iP, mK, mL, iQ, mM, mN, mO, mP, mQ, mR, iR, mS, mT int32
	var mU, mV, mW, iS, mX, iT, ej, h, mY, iU, bb, mZ, m0, av, aI, bW int32
	var iV, m1, bX, iW, m2, cy, i, bY, d, j, m3, iX, m4, m5, k, m6 int32
	var m7, ek, cz, aJ, bZ, el, em, m8, cA, aK, K, an, m9, na, nb, G int32
	var nc, nd, b0, ne, cB, b1, nf, ng, nh, J, ni, nj, aL, bc, nk, aM int32
	var iY, iZ, i0, en, i1, i2, cC, cD, Q, b2, nl, nm, nn, U, no, np int32
	var i3, bd, cE, nq, aN, eo, nr, i4, i5, ns, cF, cG, ep, eq, nt, nu int32
	var nv, er, b3, i6, es, nw, cH, b4, nx, ny, nz, ag, nA, nB, i7, be int32
	var cI, nC, aO, et, nD, i8, i9, nE, cJ, cK, eu, ev, nF, nG, nH, ew int32
	var aq, ja, ex, nI, cL, aP, nJ, nK, nL, ao, nM, nN, b5, nO, ey, aQ int32
	var nP, b6, nQ, aR, nR, bf, nS, ez, cM, cN, cO, cP, bg, nT, nU, nV int32
	var aS, nW, bh, nX, nY, jb, cQ, eA, jc, jd, je, jf, eB, eC, eD, eE int32
	var eF, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, nZ int32
	var n0, c5, n1, n2, n3, b7, b8, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, n4, n5, c6, c7, n6, n7, n8, jg, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, n9, oa, c8, ob, oc, od int32
	var c9, jh, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, oe int32
	var of, og, da, db, oh, oi, oj, ji, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, ok, ol, dc, om, on, oo, jj, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, op, oq, dd, or, os int32
	var ot, jk, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, ou, ov, de, ow, ox, oy, fR, jl, fS, fT, fU, bv int32
	var fV, b9, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, oz, oA, df int32
	var dg, oB, oC, oD, jm, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, oE, oF, dh, oG, oH, oI, gq, jn, gr int32
	var gs, gt, bw, gu, ca, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var oJ, oK, di, dj, oL, oM, oN, jo, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, oO, oP, dk, oQ, oR, oS int32
	var cb, bx, aT, aU, aB, at, aV, ax, aC, aW, aX, aY, aD, aZ, a0, a1 int32
	var a2, a3, a4, oT, jp, oU, oV, oW, oX, oY, jq, oZ, o0, dl, jr, o1 int32
	var gY, o2, o3, o4, o5, o6, o7, o8, o9, js, pa, pb, gZ, pc, jt, pd int32
	var pe, g0, pf, pg, ph, pi, pj, pk, ju, pl, pm, pn, jv, po, dm, pp int32
	var pq, pr, dn, ps, pt, jw, jx, pu, do, dp, pv, pw, px, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, cc, bJ, bK, cd, bL, bM, bN, bO int32
	var py, jy, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, g1, dB, dC int32
	var g2, dD, g3, dE, dF, pz, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, pA, dG, jz, jA, jB, jC int32
	var ar, ah, a5, aw, aE, L, X, a6, I, P, a7, Y, V, W, Z, R int32
	var aa, ab, S, pB, ce, jD, dH, jE, ho, jF, aF, hp, hq, jG, a8, jH int32
	var cf, jI, hr, jJ, cg, dI, dJ, dK, dL, hs, ai, ad, pC, dM, ht, dN int32
	var jK, jL, hu, jM, jN, dO, hv, au, pD, ch, ci, pE, pF, pG, pH, pI int32
	var pJ, hw, pK, pL, pM, dP, hx, dQ, pN, pO, pP, pQ, pR, pS, pT, hy int32
	var pU, jO, pV, pW, dR, pX, jP, pY, pZ, jQ, jR, p0, p1, p2, p3, p4 int32
	var p5, hz, p6, p7, p8, jS, p9, hA, qa, jT, hB, hC, qb, jU, jV, jW int32
	var hD, ay, qc, qd, jX, dS, az, qe, dT, qf, qg, qh, qi, qj, qk, jY int32
	var ql, qm, dU, hE, qn, qo, qp, qq, qr, qs, qt, qu, jZ, qv, qw, j0 int32
	var qx, qy, qz, qA, qB, qC, qD, j1, qE, qF, qG, j2, qH, dV, qI, qJ int32
	var qK, hF, qL, cj, qM, dW, qN, qO, qP, qQ, qR, qS, j3, qT, qU, dX int32
	var hG, qV, qW, qX, qY, qZ, q0, q1, q2, j4, q3, q4, j5, q5, q6, q7 int32
	var q8, q9, ra, rb, j6, rc, rd, re, j7, rf, dY, rg, j8, rh, ri, rj int32
	var rk, rl, hH, rm, rn, ro, dZ, hI, j9, rp, rq, rr, rs, rt, ru, rv int32
	var ka, rw, rx, hJ, ry, kb, rz, rA, kc, rB, rC, rD, rE, rF, rG, rH int32
	var hK, rI, rJ, rK, kd, rL, ke, ck, rM, kf, hL, bP, bQ, bR, rN, kg int32
	var rO, rP, rQ, rR, rS, rT, rU, hM, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var kh, r3, r4, ki, r5, r6, r7, r8, r9, sa, kj, sb, sc, sd, se, sf int32
	var kk, sg, bS, sh, kl, d0, bT, si, sj, sk, km, sl, sm, cl, sn, kn int32
	var so, sp, sq, sr, ss, hN, st, su, sv, hO, hP, ko, sw, sx, sy, sz int32
	var sA, sB, sC, hQ, sD, sE, cm, sF, d1, d2, sG, kp, sH, sI, kq, sJ int32
	var d3, sK, hR, sL, sM, kr, sN, ks, kt, sO, sP, sQ, sR, sS, sT, hS int32
	var sU, sV, sW, ku, sX, d4, sY, sZ, s0, s1, s2, s3, s4, s5, hT, s6 int32
	var s7, s8, s9, ta, tb, tc, td, kv, te, tf, tg, th, ti, tj, tk, kw int32
	var tl, tm, tn, to, tp, tq, tr, kx, hU, hV, hW, hX, hY, ts, tt, d5 int32
	var tu, tv, tw, hZ, h0, h1, h2, h3, d6, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, d7, tx, ky, ih, d8, ii, d9, ij, aj, ik, il int32
	var im, ea, in, cn, io, ip, co, cp, cq, cr, iq, ty, eb, tz, kz, tA int32
	var kA, kB, kC, kD, kE, kF, ec, tB, tC, tD, kG, kH, kI, tE, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, tF, tG, tH, tI, tJ, tK, ae, tL, tM, tN int32
	var tO, tP, tQ int64
	al = 0
	kJ = m.G1
	if kJ == 2 {
		goto F
	}
	ir = l0
	H = l1
	cs = l2
	f = l3
	as = l4
	is = al
	N = al
	aG = al
	ak = al
	a9 = al
	O = al
	ed = al
	aH = al
	F = al
	am = al
	T = al
	af = al
	ap = al
G:
	k6 = m.G1
	if k6 == 2 {
		goto H
	}
	g = al
I:
	ld = m.G1
	if ld == 0 {
		goto J
	}
	bU = ir
	c = is
K:
	lf = m.G1
	iu = 0
	if base.B2i32(lf == iu)|base.B2i32(g == iu) != 0 {
		goto L
	}
	e = ed
M:
	lM = m.G1
	lN = m.G1
	if lN != 0 {
		goto N
	}
	ct = base.B2i32(e == 2)
O:
	if ct != 0 {
		goto P
	}
	iD = 1
Q:
	if iD != 0 {
		goto R
	}
	kH = bU
	kI = c
S:
	tE = m.G1
	if tE == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 72
	kN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(ac)))
	kP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	kU = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	kV = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	kW = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	kX = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	kY = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	k1 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	k2 = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	k3 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	k4 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ir = kO
	H = k5
	cs = kP
	f = kQ
	as = kR
	is = kS
	N = kT
	aG = kU
	ak = kV
	a9 = kW
	O = kX
	ed = kY
	aH = kZ
	F = k0
	am = k1
	T = k2
	af = k3
	ap = k4
	goto G
a:
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = E
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 4
	tK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = D
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 72
	m.StepsLeft = b
	return 0
H:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	g = lc
	goto I
J:
	le = m.G0
	it = le - 176
	m.G0 = it
	bU = 2
	c = it
	goto K
L:
	iv = 0
	lg = m.G1
	if lg == 2 {
		goto U
	}
	aA = cs
V:
	ln = m.G1
	if ln == 2 {
		goto W
	}
	iw = iv
X:
	lu = m.G1
	if lu != 0 {
		goto Y
	}
	ix = base.B2i32(aA == 0)
Z:
	lv = m.G1
	if lv == 0 {
		goto aa
	}
ab:
	lx = m.G1
	iy = 0
	if base.B2i32(lx == iy)|base.B2i32(iw == iy) != 0 {
		goto ac
	}
	iz = aA
ad:
	iA = iz
ae:
	lA = m.G1
	if lA == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lL = m.G1
	if lL == 1 {
		l = bU
		n = H
		o = cs
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = a9
		w = O
		x = ed
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 0
		goto a
	}
	e = iC
	goto M
U:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	aA = lm
	goto V
ag:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = 0
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	iB = 4
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + iB
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = aA
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + iB
	iC = 0
	goto g
W:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	iw = lt
	goto X
Y:
	ix = iv
	goto Z
aa:
	if ix != 0 {
		goto h
	}
	if aA&3 != 0 {
		goto h
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if lw&31 == 5 {
		iA = aA
		goto ae
	}
h:
	goto ab
ac:
	m.StepsLeft = b - 1
	ly = Fn7625(m, aA, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		goto ag
	}
	iz = ly
	goto ad
af:
	iC = iA
	goto g
N:
	ct = cs
	goto O
P:
	iD = lM
	goto Q
R:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(g == 1) != 0 {
		goto ah
	}
	bV = bU
ai:
	mp = m.G1
	if mp == 0 {
		goto aj
	}
	ba = ct
ak:
	mr = m.G1
	if mr == 0 {
		goto al
	}
	cv = bV
	cw = a9
am:
	mt = m.G1
	if mt == 0 {
		goto an
	}
	ei = cv
ao:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(g == 2) != 0 {
		goto ap
	}
	iT = cw
aq:
	ej = ei
	h = iT
i:
	mY = m.G1
	if mY == 0 {
		goto ar
	}
	cy = ej
	i = ba
	bY = as
	d = aG
	j = aH
as:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
	k = ap
au:
	m6 = m.G1
	if m6 == 0 {
		goto av
	}
	cA = cy
	aK = bY
	K = ak
	an = am
aw:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(g == 4) != 0 {
		goto ax
	}
	G = af
ay:
	nc = m.G1
	if nc == 0 {
		goto az
	}
	cB = cA
	b1 = aK
aA:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(g == 5) != 0 {
		goto aB
	}
	J = T
aC:
	ni = m.G1
	if ni == 0 {
		goto aD
	}
	cC = cB
	cD = b1
	Q = N
	b2 = O
aE:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(g == 6) != 0 {
		goto aF
	}
	U = an
aG:
	no = m.G1
	if no == 0 {
		goto aH
	}
	bd = cC
	cE = cD
aI:
	nq = m.G1
	if nq == 0 {
		goto aJ
	}
	cF = bd
	cG = H
	ep = cE
	eq = b2
aK:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(g == 7) != 0 {
		goto aL
	}
aM:
	nv = m.G1
	if nv == 0 {
		goto aN
	}
	er = cF
	b3 = cG
	i6 = ep
	es = eq
aO:
	nw = m.G1
	if nw == 0 {
		goto aP
	}
	cH = er
	b4 = i6
aQ:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(g == 8) != 0 {
		goto aR
	}
	ag = es
aS:
	nA = m.G1
	if nA == 0 {
		goto aT
	}
	be = cH
	cI = b4
aU:
	nC = m.G1
	if nC == 0 {
		goto aV
	}
	cJ = be
	cK = b3
	eu = cI
	ev = F
aW:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 9) != 0 {
		goto aX
	}
aY:
	nH = m.G1
	if nH == 0 {
		goto aZ
	}
	ew = cJ
	aq = cK
	ja = eu
	ex = ev
a0:
	nI = m.G1
	if nI == 0 {
		goto a1
	}
	cL = ew
	aP = ja
a2:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(g == 10) != 0 {
		goto a3
	}
	ao = ex
a4:
	nM = m.G1
	if nM == 0 {
		goto a5
	}
	cM = cL
	cN = aP
	cO = Q
	cP = K
	bg = h
a6:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(g == 11) != 0 {
		goto a7
	}
	aS = cN
a8:
	nW = m.G1
	if nW == 0 {
		goto a9
	}
	eF = cM
	cR = aq
	cS = i
	cT = aS
	cU = cO
	cV = d
	cW = cP
	cX = bg
	cY = ag
	cZ = j
	c0 = ao
	c1 = U
	c2 = J
	c3 = G
	c4 = k
j:
	nZ = m.G1
	if nZ == 0 {
		goto ba
	}
	c5 = eF
bb:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(g == 12) != 0 {
		goto bc
	}
bd:
	n3 = m.G1
	if n3 == 0 {
		goto be
	}
	b7 = c5
	b8 = cR
	bi = cS
	bj = cT
	bk = cU
	bl = cV
	bm = cW
	bn = cX
	bo = cY
	bp = cZ
	bq = c0
	br = c1
	bs = c2
	bt = c3
	bu = c4
c:
	n4 = m.G1
	if n4 == 0 {
		goto bf
	}
	c6 = b7
	c7 = b8
bg:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(g == 13) != 0 {
		goto bh
	}
bi:
	n8 = m.G1
	if n8 == 0 {
		goto bj
	}
	jg = c6
	eG = c7
	eH = bi
	eI = bj
	eJ = bk
	eK = bl
	eL = bm
	eM = bn
	eN = bo
	eO = bp
	eP = bq
	eQ = br
	eR = bs
	eS = bt
	eT = bu
bk:
	n9 = m.G1
	if n9 == 0 {
		goto bl
	}
	c8 = jg
bm:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(g == 14) != 0 {
		goto bn
	}
bo:
	od = m.G1
	if od == 0 {
		goto bp
	}
	c9 = c8
	jh = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = eR
	e5 = eS
	e6 = eT
bq:
	oe = m.G1
	if oe == 0 {
		goto br
	}
	da = c9
	db = jh
bs:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 15) != 0 {
		goto bt
	}
bu:
	oj = m.G1
	if oj == 0 {
		goto bv
	}
	ji = da
	e7 = db
	e8 = eU
	e9 = eV
	fa = eW
	fb = eX
	fc = eY
	fd = eZ
	fe = e0
	ff = e1
	fg = e2
	fh = e3
	fi = e4
	fj = e5
	fk = e6
bw:
	ok = m.G1
	if ok == 0 {
		goto bx
	}
	dc = ji
by:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(g == 16) != 0 {
		goto bz
	}
bA:
	oo = m.G1
	if oo == 0 {
		goto bB
	}
	jj = dc
	fl = e7
	fm = e8
	fn = e9
	fo = fa
	fp = fb
	fq = fc
	fr = fd
	fs = fe
	ft = ff
	fu = fg
	fv = fh
	fw = fi
	fx = fj
	fy = fk
bC:
	op = m.G1
	if op == 0 {
		goto bD
	}
	dd = jj
bE:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(g == 17) != 0 {
		goto bF
	}
bG:
	ot = m.G1
	if ot == 0 {
		goto bH
	}
	jk = dd
	fz = fl
	fA = fm
	fB = f
	fC = fn
	fD = c
	fE = g
	fF = fo
	fG = fp
	fH = fq
	fI = fr
	fJ = fs
	fK = e
	fL = ft
	fM = fu
	fN = fv
	fO = fw
	fP = fx
	fQ = fy
bI:
	ou = m.G1
	if ou == 0 {
		goto bJ
	}
	de = jk
bK:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(fE == 18) != 0 {
		goto bL
	}
bM:
	oy = m.G1
	if oy == 0 {
		goto bN
	}
	fR = de
	jl = fz
	fS = fA
	fT = fB
	fU = fC
	bv = fD
	fV = fE
	b9 = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fK
	f1 = fL
	f2 = fM
	f3 = fN
	f4 = fO
	f5 = fP
	f6 = fQ
bO:
	oz = m.G1
	if oz == 0 {
		goto bP
	}
	df = fR
	dg = jl
bQ:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(fV == 19) != 0 {
		goto bR
	}
bS:
	oD = m.G1
	if oD == 0 {
		goto bT
	}
	jm = df
	f7 = dg
	f8 = fS
	f9 = fT
	ga = fU
	gb = bv
	gc = fV
	gd = b9
	ge = fW
	gf = fX
	gg = fY
	gh = fZ
	gi = f0
	gj = f1
	gk = f2
	gl = f3
	gm = f4
	gn = f5
	gp = f6
bU:
	oE = m.G1
	if oE == 0 {
		goto bV
	}
	dh = jm
bW:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(gc == 20) != 0 {
		goto bX
	}
bY:
	oI = m.G1
	if oI == 0 {
		goto bZ
	}
	gq = dh
	jn = f7
	gr = f8
	gs = f9
	gt = ga
	bw = gb
	gu = gc
	ca = gd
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
b0:
	oJ = m.G1
	if oJ == 0 {
		goto b1
	}
	di = gq
	dj = jn
b2:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(gu == 21) != 0 {
		goto b3
	}
b4:
	oN = m.G1
	if oN == 0 {
		goto b5
	}
	jo = di
	gG = dj
	gH = gr
	gI = gs
	gJ = gt
	gK = bw
	gL = gu
	gM = ca
	gN = gv
	gO = gw
	gP = gx
	gQ = gy
	gR = gz
	gS = gA
	gT = gB
	gU = gC
	gV = gD
	gW = gE
	gX = gF
b6:
	oO = m.G1
	if oO == 0 {
		goto b7
	}
	dk = jo
b8:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(gL == 22) != 0 {
		goto b9
	}
ca:
	oS = m.G1
	if oS == 0 {
		goto cb
	}
	cb = dk
	bx = gG
	aT = gH
	aU = gI
	aB = gJ
	at = gK
	aV = gL
	ax = gM
	aC = gN
	aW = gO
	aX = gP
	aY = gQ
	aD = gR
	aZ = gS
	a0 = gT
	a1 = gU
	a2 = gV
	a3 = gW
	a4 = gX
e:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(aV == 23) != 0 {
		goto cc
	}
	dm = cb
cd:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(aV == 24) != 0 {
		goto ce
	}
	dn = dm
cf:
	ps = m.G1
	if ps == 0 {
		goto cg
	}
	do = dn
	dp = bx
ch:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(aV == 25) != 0 {
		goto ci
	}
cj:
	px = m.G1
	if px == 0 {
		goto ck
	}
	by = do
	bz = dp
	bA = aT
	bB = aU
	bC = aB
	bD = at
	bE = aV
	bF = ax
	bG = aC
	bH = aW
	bI = aX
	cc = aY
	bJ = aD
	bK = aZ
	cd = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
d:
	py = m.G1
	if py == 0 {
		goto cl
	}
	dq = by
	dr = bz
	ds = bA
	dt = bB
	du = bC
	dv = bD
	dw = bE
	dx = bF
	dy = bG
	dz = bH
	dA = bI
	g1 = cc
	dB = bJ
	dC = bK
	g2 = cd
	dD = bL
	g3 = bM
	dE = bN
	dF = bO
k:
	pz = m.G1
	if pz == 0 {
		goto cm
	}
	g5 = dq
	g6 = dr
	g7 = ds
	g8 = dt
	g9 = du
	ha = dv
	hb = dw
	hc = dx
	hd = dy
	he = dz
	hf = dA
	hg = g1
	hh = dB
	hi = dC
	hj = g2
	hk = dD
	hl = g3
	hm = dE
	hn = dF
l:
	pA = m.G1
	if pA == 0 {
		goto cn
	}
	jz = hg
	jA = hj
	jB = hl
	jC = hm
co:
	ar = g5
	ah = g6
	a5 = g7
	aw = g8
	aE = g9
	L = ha
	X = hb
	a6 = hc
	I = hd
	P = he
	a7 = hf
	Y = jz
	V = hh
	W = hi
	Z = jA
	R = hk
	aa = jB
	ab = jC
	S = hn
b:
	pB = m.G1
	if pB == 0 {
		goto cp
	}
	dK = ar
	dL = a5
	hs = aE
	ai = a6
	ad = a7
cq:
	pC = m.G1
	if pC == 0 {
		goto cr
	}
	dO = dK
	hv = dL
	au = hs
cs:
	pD = m.G1
	if pD == 0 {
		goto ct
	}
	ch = dO
	ci = hv
cu:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(X == 26) != 0 {
		goto cv
	}
	hA = aw
cw:
	qa = m.G1
	if qa == 0 {
		jW = ch
		hD = ci
		ay = hA
		goto cx
	}
	jT = ch
	hB = ci
	hC = hA
cy:
	qb = m.G1
	if qb == 0 {
		goto cz
	}
	jV = jT
cA:
	jW = jV
	hD = hB
	ay = hC
cx:
	qc = m.G1
	if qc == 0 {
		goto cB
	}
	dS = jW
	az = hD
cC:
	qe = m.G1
	if qe == 0 {
		goto cD
	}
	dT = dS
cE:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(X == 27) != 0 {
		goto cF
	}
	dV = dT
cG:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(X == 28) != 0 {
		goto cH
	}
	hF = dV
cI:
	qL = m.G1
	if qL == 0 {
		ck = hF
		goto cJ
	}
	cj = hF
cK:
	qM = m.G1
	if qM == 0 {
		goto cL
	}
	dW = cj
cM:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(X == 29) != 0 {
		goto cN
	}
	dY = dW
cO:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(X == 30) != 0 {
		goto cP
	}
	ke = dY
cQ:
	ck = ke
cJ:
	rM = m.G1
	if rM == 0 {
		goto cR
	}
	hL = ck
	bP = az
	bQ = ay
	bR = au
cS:
	rN = m.G1
	if base.B2i32(rN == 0)|base.B2i32(X == 31) != 0 {
		goto cT
	}
	bS = hL
cU:
	sh = m.G1
	if sh == 0 {
		goto cV
	}
	d0 = ah
	bT = L
cW:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(X == 32) != 0 {
		goto cX
	}
	km = d0
cY:
	sl = m.G1
	if sl == 0 {
		goto cZ
	}
	cl = km
c0:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(X == 33) != 0 {
		goto c1
	}
	d4 = bS
c2:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(X == 34) != 0 {
		goto c3
	}
c4:
	tr = m.G1
	if tr == 0 {
		goto c5
	}
	kx = d4
	hU = cl
	hV = bP
	hW = bQ
	hX = bR
	hY = bT
c6:
	ts = m.G1
	if ts == 0 {
		goto c7
	}
	d5 = kx
c8:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(X == 35) != 0 {
		goto c9
	}
da:
	tw = m.G1
	if tw == 0 {
		goto db
	}
	hZ = d5
	h0 = hU
	h1 = hV
	h2 = hW
	h3 = hX
	d6 = hY
	h4 = X
	h5 = ai
	h6 = I
	h7 = P
	h8 = ad
	h9 = Y
	ia = V
	ib = W
	ic = Z
	id = R
	ie = aa
	ig = ab
	d7 = S
m:
	tx = m.G1
	if tx == 0 {
		goto dc
	}
	ky = h7
dd:
	ih = hZ
	d8 = h0
	ii = h1
	d9 = h2
	ij = h3
	aj = d6
	ik = h4
	il = h5
	im = h6
	ea = ky
	in = h8
	cn = h9
	io = ia
	ip = ib
	co = ic
	cp = id
	cq = ie
	cr = ig
	iq = d7
n:
	ty = m.G1
	if ty == 0 {
		goto de
	}
	ec = ih
df:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(ik == 36) != 0 {
		goto dg
	}
	kG = ec
dh:
	kH = kG
	kI = aj
	goto S
ah:
	iE = 0
	lP = m.G1
	if lP == 2 {
		goto di
	}
	cu = e
	iG = iE
dj:
	lW = m.G1
	if lW != 0 {
		goto dk
	}
	ee = 0
dl:
	lX = m.G1
	lY = m.G1
	if lY == 2 {
		goto dm
	}
	iH = iE
dn:
	if base.B2i32(lX == 0)|base.B2i32(iH == 0) != 0 {
		goto do
	}
	ef = cu
dp:
	mc = m.G1
	if mc == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iL = 1
	mo = m.G1
	if mo == iL {
		l = bU
		n = H
		o = ct
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = a9
		w = O
		x = e
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = iL
		goto a
	}
	bV = iK
	goto ai
dr:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = 0
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = cu
	*(*int32)(unsafe.Add(a, uint32(iJ)+4)) = ee
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	iK = 0
	goto o
di:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 8
	lT = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(iF)))
	lV = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	cu = lU
	iG = lV
	goto dj
dk:
	ee = iG
	goto dl
dm:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	iH = l9
	goto dn
do:
	m.StepsLeft = b - 1
	ma = Fn4561(m, cu)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto dr
	}
	ef = ma
	goto dp
dq:
	if ef < 0 {
		eg = ee
		goto p
	}
	iI = ef & 16777215
	md = *(*int32)(unsafe.Add(a, _consts[51]))
	if md <= iI {
		eg = 0
		goto p
	}
	me = *(*int32)(unsafe.Add(a, uint32(iI<<4)+uint32(_consts[52])))
	eg = me
p:
	iK = eg
	goto o
aj:
	mq = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	ba = base.B2i32(mq != 1)
	goto ak
al:
	if ba != 0 {
		eF = bV
		cR = H
		cS = ba
		cT = as
		cU = N
		cV = aG
		cW = ak
		cX = a9
		cY = O
		cZ = aH
		c0 = F
		c1 = am
		c2 = T
		c3 = af
		c4 = ap
		goto j
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(bV+71))))
	iM = ms & 1
	if iM != 0 {
		eF = iM
		cR = H
		cS = ba
		cT = as
		cU = N
		cV = aG
		cW = ak
		cX = a9
		cY = O
		cZ = aH
		c0 = F
		c1 = am
		c2 = T
		c3 = af
		c4 = ap
		goto j
	}
	cv = base.B2i32(as == 2)
	cw = -1
	goto am
an:
	if cv != 0 {
		ej = cv
		h = cw
		goto i
	}
	iN = 0
	eh = base.B2i32(as&1 == iN)
	if eh != iN {
		ei = eh
		goto ao
	}
	ej = eh
	h = as >> 1
	goto i
ap:
	mv = m.G1
	if mv == 2 {
		goto ds
	}
	cx = as
dt:
	mC = m.G1
	mD = m.G1
	if mD == 2 {
		goto du
	}
	iO = 0
dv:
	if base.B2i32(mC == 0)|base.B2i32(iO == 0) != 0 {
		goto dw
	}
	iQ = cx
dx:
	mM = m.G1
	if mM == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mX = m.G1
	if mX == 1 {
		l = ei
		n = H
		o = ba
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = cw
		w = O
		x = e
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 2
		goto a
	}
	iT = iS
	goto aq
ds:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	cx = mB
	goto dt
dz:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = iP
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	iR = 4
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + iR
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = cx
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + iR
	iS = 0
	goto q
du:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	iO = mJ
	goto dv
dw:
	iP = 0
	m.StepsLeft = b - 1
	mK = Fn7433(m, cx, iP)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		goto dz
	}
	iQ = mK
	goto dx
dy:
	iS = iQ
	goto q
ar:
	iU = e + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mZ&32 != 0 {
		goto dA
	}
	av = iU
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = av
	aI = bb + av
	if uint32(av) < uint32(aI) {
		goto dC
	}
dD:
	cy = c + 172
	i = bb
	bY = c + 168
	d = aI
	j = av
	goto as
dA:
	m0 = *(*int32)(unsafe.Add(a, uint32(iU)))
	av = m0
	goto dB
dC:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	iV = base.B2i32(bW == 32)
	if bW == 32 {
		b7 = bW
		b8 = H
		bi = bb
		bj = iV
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	m1 = base.B2i32(4294967290 < uint32(bW-14))
	if 4294967290 < uint32(bW-14) {
		b7 = m1
		b8 = H
		bi = bb
		bj = iV
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aI-1))))
	iW = base.B2i32(bX == 32)
	if bX == 32 {
		b7 = bX
		b8 = H
		bi = bb
		bj = iW
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	m2 = base.B2i32(4294967291 <= uint32(bX-14))
	if 4294967291 <= uint32(bX-14) {
		b7 = m2
		b8 = H
		bi = bb
		bj = iW
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	goto dD
at:
	iX = 1
	m.StepsLeft = b - 1
	m4 = Fn4208(m, j, i, cy, bY, 10, iX)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == iX {
		l = cy
		n = H
		o = i
		p = f
		q = bY
		r = c
		s = N
		t = d
		u = ak
		v = h
		w = O
		x = e
		y = j
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 3
		goto a
	}
	k = m4
	goto au
av:
	m7 = base.B2i32(k == 2)
	if k == 2 {
		jg = m7
		eG = H
		eH = i
		eI = bY
		eJ = N
		eK = d
		eL = ak
		eM = h
		eN = O
		eO = j
		eP = F
		eQ = am
		eR = T
		eS = af
		eT = k
		goto bk
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cz = base.B2i32(uint32(ek) <= 3)
	if uint32(ek) <= 3 {
		c9 = ek
		jh = H
		eU = i
		eV = cz
		eW = N
		eX = d
		eY = ak
		eZ = h
		e0 = O
		e1 = j
		e2 = F
		e3 = am
		e4 = T
		e5 = af
		e6 = k
		goto bq
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aJ == d {
		goto dE
	}
	el = 2
	em = -1
	if d-aJ <= 0 {
		g5 = aJ
		g6 = H
		g7 = i
		g8 = f
		g9 = cz
		ha = c
		hb = g
		hc = N
		hd = d
		he = el
		hf = h
		hg = O
		hh = e
		hi = j
		hj = F
		hk = em
		hl = T
		hm = af
		hn = k
		goto l
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if m8 != 45 {
		g5 = aJ
		g6 = H
		g7 = i
		g8 = f
		g9 = cz
		ha = c
		hb = g
		hc = N
		hd = d
		he = el
		hf = h
		hg = O
		hh = e
		hi = j
		hj = F
		hk = em
		hl = T
		hm = af
		hn = k
		goto l
	}
	cA = aJ + 1
	aK = c + 172
	K = el
	an = em
	goto aw
dE:
	bZ = -1
	hZ = aJ
	h0 = H
	h1 = i
	h2 = f
	h3 = cz
	d6 = c
	h4 = g
	h5 = N
	h6 = d
	h7 = ak
	h8 = h
	h9 = bZ
	ia = e
	ib = j
	ic = bZ
	id = bZ
	ie = bZ
	ig = bZ
	d7 = k
	goto m
ax:
	m.StepsLeft = b - 1
	na = Fn10420(m, cA, d, aK, 25227706)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		l = cA
		n = H
		o = i
		p = f
		q = aK
		r = c
		s = N
		t = d
		u = K
		v = h
		w = O
		x = e
		y = j
		z = F
		A = an
		B = T
		C = af
		D = k
		E = 4
		goto a
	}
	G = na
	goto ay
az:
	nd = base.B2i32(16 <= uint32(G))
	if 16 <= uint32(G) {
		ji = nd
		e7 = H
		e8 = i
		e9 = aK
		fa = N
		fb = d
		fc = K
		fd = h
		fe = O
		ff = j
		fg = F
		fh = an
		fi = T
		fj = G
		fk = k
		goto bw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-b0 <= 0 {
		dq = b0
		dr = H
		ds = i
		dt = f
		du = aK
		dv = c
		dw = g
		dx = N
		dy = d
		dz = K
		dA = h
		g1 = O
		dB = e
		dC = j
		g2 = F
		dD = an
		g3 = T
		dE = G
		dF = k
		goto k
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if ne != 45 {
		dq = b0
		dr = H
		ds = i
		dt = f
		du = aK
		dv = c
		dw = g
		dx = N
		dy = d
		dz = K
		dA = h
		g1 = O
		dB = e
		dC = j
		g2 = F
		dD = an
		g3 = T
		dE = G
		dF = k
		goto k
	}
	cB = b0 + 1
	b1 = c + 172
	goto aA
aB:
	m.StepsLeft = b - 1
	ng = Fn10420(m, cB, d, b1, 25170189)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		l = cB
		n = H
		o = i
		p = f
		q = b1
		r = c
		s = N
		t = d
		u = K
		v = h
		w = O
		x = e
		y = j
		z = F
		A = an
		B = T
		C = G
		D = k
		E = 5
		goto a
	}
	J = ng
	goto aC
aD:
	nj = base.B2i32(32 <= uint32(J))
	if 32 <= uint32(J) {
		jj = nj
		fl = H
		fm = i
		fn = b1
		fo = N
		fp = d
		fq = K
		fr = h
		fs = O
		ft = j
		fu = F
		fv = an
		fw = J
		fx = G
		fy = k
		goto bC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bc = d - aL
	nk = base.B2i32(bc <= 0)
	if bc <= 0 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = nk
		bG = d
		bH = K
		bI = h
		cc = O
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	iY = base.B2i32(aM == 84)
	if iY == 0 {
		goto dF
	}
	i0 = iY
dG:
	if bc == 1 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = i0
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	en = aL + 1
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	i2 = base.B2i32(uint32((i1-58)&255) < 246)
	if uint32((i1-58)&255) < 246 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = i2
		bD = c
		bE = g
		bF = en
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	cC = c + 172
	cD = i2
	Q = en
	b2 = aM
	goto aE
dF:
	iZ = base.B2i32(aM != 32)
	if aM != 32 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = iZ
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	i0 = iZ
	goto dG
aF:
	m.StepsLeft = b - 1
	nm = Fn10420(m, Q, d, cC, 25209211)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		l = cC
		n = H
		o = i
		p = f
		q = cD
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = b2
		x = e
		y = j
		z = F
		A = an
		B = J
		C = G
		D = k
		E = 6
		goto a
	}
	U = nm
	goto aG
aH:
	np = base.B2i32(32 <= uint32(U))
	if 32 <= uint32(U) {
		jk = np
		fz = H
		fA = i
		fB = f
		fC = cD
		fD = c
		fE = g
		fF = Q
		fG = d
		fH = K
		fI = h
		fJ = b2
		fK = e
		fL = j
		fM = F
		fN = U
		fO = J
		fP = G
		fQ = k
		goto bI
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bd = i3
	cE = base.B2i32(d-i3 <= 0)
	goto aI
aJ:
	if cE == 0 {
		goto dH
	}
	i4 = cE
	i5 = b2
dI:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bd - Q + 1
	ns = *(*int32)(unsafe.Add(a, _consts[30]))
	cF = ns
	cG = c + 48
	ep = i4
	eq = i5
	goto aK
dH:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	eo = base.B2i32(aN == 58)
	if aN == 58 {
		er = bd
		b3 = H
		i6 = aN
		es = eo
		goto aO
	}
	nr = base.B2i32(aN == 46)
	if aN == 46 {
		fR = bd
		jl = nr
		fS = i
		fT = f
		fU = aN
		bv = c
		fV = g
		b9 = Q
		fW = d
		fX = K
		fY = h
		fZ = eo
		f0 = e
		f1 = j
		f2 = F
		f3 = U
		f4 = J
		f5 = G
		f6 = k
		goto bO
	}
	i4 = aN
	i5 = eo
	goto dI
aL:
	m.StepsLeft = b - 1
	Fn5036(m, cF, 25200310, cG)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		l = cF
		n = cG
		o = i
		p = f
		q = ep
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = eq
		x = e
		y = j
		z = F
		A = U
		B = J
		C = G
		D = k
		E = 7
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	cH = er + 1
	b4 = c + 172
	goto aQ
aR:
	m.StepsLeft = b - 1
	ny = Fn10420(m, cH, d, b4, 25234297)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		l = cH
		n = b3
		o = i
		p = f
		q = b4
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = es
		x = e
		y = j
		z = F
		A = U
		B = J
		C = G
		D = k
		E = 8
		goto a
	}
	ag = ny
	goto aS
aT:
	nB = base.B2i32(64 <= uint32(ag))
	if 64 <= uint32(ag) {
		jm = nB
		f7 = b3
		f8 = i
		f9 = f
		ga = b4
		gb = c
		gc = g
		gd = Q
		ge = d
		gf = K
		gg = h
		gh = ag
		gi = e
		gj = j
		gk = F
		gl = U
		gm = J
		gn = G
		gp = k
		goto bU
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	be = i7
	cI = base.B2i32(d-i7 <= 0)
	goto aU
aV:
	if cI == 0 {
		goto dJ
	}
	i8 = cI
	i9 = F
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = be - Q + 1
	nE = *(*int32)(unsafe.Add(a, _consts[30]))
	cJ = nE
	cK = c + 80
	eu = i8
	ev = i9
	goto aW
dJ:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	et = base.B2i32(aO == 58)
	if aO == 58 {
		ew = be
		aq = b3
		ja = aO
		ex = et
		goto a0
	}
	nD = base.B2i32(aO == 46)
	if aO == 46 {
		gq = be
		jn = nD
		gr = i
		gs = f
		gt = aO
		bw = c
		gu = g
		ca = Q
		gv = d
		gw = K
		gx = h
		gy = ag
		gz = e
		gA = j
		gB = et
		gC = U
		gD = J
		gE = G
		gF = k
		goto b0
	}
	i8 = aO
	i9 = et
	goto dK
aX:
	m.StepsLeft = b - 1
	Fn5036(m, cJ, 25200333, cK)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		l = cJ
		n = cK
		o = i
		p = f
		q = eu
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = ag
		x = e
		y = j
		z = ev
		A = U
		B = J
		C = G
		D = k
		E = 9
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	cL = ew + 1
	aP = c + 172
	goto a2
a3:
	m.StepsLeft = b - 1
	nK = Fn10420(m, cL, d, aP, 25298322)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		l = cL
		n = aq
		o = i
		p = f
		q = aP
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = ag
		x = e
		y = j
		z = ex
		A = U
		B = J
		C = G
		D = k
		E = 10
		goto a
	}
	ao = nK
	goto a4
a5:
	nN = base.B2i32(64 <= uint32(ao))
	if 64 <= uint32(ao) {
		jo = nN
		gG = aq
		gH = i
		gI = f
		gJ = aP
		gK = c
		gL = g
		gM = Q
		gN = d
		gO = K
		gP = h
		gQ = ag
		gR = e
		gS = j
		gT = ao
		gU = U
		gV = J
		gW = G
		gX = k
		goto b6
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-b5 <= 0 {
		ar = b5
		ah = aq
		a5 = i
		aw = f
		aE = aP
		L = c
		X = g
		a6 = Q
		I = d
		P = K
		a7 = h
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if nO != 46 {
		ar = b5
		ah = aq
		a5 = i
		aw = f
		aE = aP
		L = c
		X = g
		a6 = Q
		I = d
		P = K
		a7 = h
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ey
	aQ = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aQ
	nP = base.B2i32(h == ey)
	if h == ey {
		cb = nP
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = K
		aX = h
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	b6 = d - aQ
	nQ = base.B2i32(b6 <= 0)
	if b6 <= 0 {
		cb = nQ
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = b6
		aX = h
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	aR = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aQ))))
	if uint32((nR-58)&255) < 246 {
		goto dM
	}
	bf = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bf
	if uint32(h) <= uint32(bf) {
		ez = bf
		goto r
	}
	if bf < b6 {
		aR = bf
		goto dL
	}
	ez = bf
r:
	cM = ez
	cN = aQ
	cO = c + 172
	cP = 2
	bg = c + 168
	goto a6
dM:
	nS = base.B2i32(aR == 0)
	if aR == 0 {
		cb = aR
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = b6
		aX = nS
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	ez = aR
	goto r
a7:
	m.StepsLeft = b - 1
	nU = Fn4208(m, cN, cM, cO, bg, 10, 0)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		l = cM
		n = aq
		o = i
		p = f
		q = cN
		r = c
		s = cO
		t = d
		u = cP
		v = bg
		w = ag
		x = e
		y = j
		z = ao
		A = U
		B = J
		C = G
		D = k
		E = 11
		goto a
	}
	aS = nU
	goto a8
a9:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	nX = base.B2i32(aS == 2)
	if aS == 2 {
		ar = bh
		ah = aq
		a5 = i
		aw = f
		aE = aS
		L = c
		X = g
		a6 = nX
		I = d
		P = cP
		a7 = bg
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	nY = base.B2i32(uint32(d) <= uint32(bh))
	if uint32(d) <= uint32(bh) {
		eC = bh
		eD = i
		eE = nY
		goto s
	}
	jb = i + j
	cQ = bh
	eA = jb - bh
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	jd = base.B2i32(uint32(jc-58) < 4294967286)
	if uint32(jc-58) < 4294967286 {
		eC = cQ
		eD = eA
		eE = jd
		goto s
	}
	je = 1
	jf = cQ + je
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = jf
	eB = eA - je
	if eB != 0 {
		cQ = jf
		eA = eB
		goto dN
	}
	eC = jb
	eD = eB
	eE = jd
s:
	ar = eC
	ah = aq
	a5 = eD
	aw = f
	aE = aS
	L = c
	X = g
	a6 = eE
	I = d
	P = aS
	a7 = bg
	Y = ag
	V = e
	W = j
	Z = ao
	R = U
	aa = J
	ab = G
	S = k
	goto b
ba:
	n0 = *(*int32)(unsafe.Add(a, _consts[30]))
	c5 = n0
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5036(m, c5, 25251831, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		l = c5
		n = cR
		o = cS
		p = f
		q = cT
		r = c
		s = cU
		t = cV
		u = cW
		v = cX
		w = cY
		x = e
		y = cZ
		z = c0
		A = c1
		B = c2
		C = c3
		D = c4
		E = 12
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	n5 = *(*int32)(unsafe.Add(a, _consts[30]))
	c6 = n5
	c7 = c + 128
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5036(m, c6, 25384748, c7)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		l = c6
		n = c7
		o = bi
		p = f
		q = bj
		r = c
		s = bk
		t = bl
		u = bm
		v = bn
		w = bo
		x = e
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		D = bu
		E = 13
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	oa = *(*int32)(unsafe.Add(a, _consts[30]))
	c8 = oa
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5036(m, c8, 25384748, c)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		l = c8
		n = eG
		o = eH
		p = f
		q = eI
		r = c
		s = eJ
		t = eK
		u = eL
		v = eM
		w = eN
		x = e
		y = eO
		z = eP
		A = eQ
		B = eR
		C = eS
		D = eT
		E = 14
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	of = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = of - c9
	og = *(*int32)(unsafe.Add(a, _consts[30]))
	da = og
	db = c + 16
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5036(m, da, 25200391, db)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		l = da
		n = db
		o = eU
		p = f
		q = eV
		r = c
		s = eW
		t = eX
		u = eY
		v = eZ
		w = e0
		x = e
		y = e1
		z = e2
		A = e3
		B = e4
		C = e5
		D = e6
		E = 15
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	ol = *(*int32)(unsafe.Add(a, _consts[30]))
	dc = ol
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5036(m, dc, 25274012, 0)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		l = dc
		n = e7
		o = e8
		p = f
		q = e9
		r = c
		s = fa
		t = fb
		u = fc
		v = fd
		w = fe
		x = e
		y = ff
		z = fg
		A = fh
		B = fi
		C = fj
		D = fk
		E = 16
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	oq = *(*int32)(unsafe.Add(a, _consts[30]))
	dd = oq
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5036(m, dd, 25273779, 0)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		l = dd
		n = fl
		o = fm
		p = f
		q = fn
		r = c
		s = fo
		t = fp
		u = fq
		v = fr
		w = fs
		x = e
		y = ft
		z = fu
		A = fv
		B = fw
		C = fx
		D = fy
		E = 17
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	ov = *(*int32)(unsafe.Add(a, _consts[30]))
	de = ov
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5036(m, de, 25273994, 0)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		l = de
		n = fz
		o = fA
		p = fB
		q = fC
		r = fD
		s = fF
		t = fG
		u = fH
		v = fI
		w = fJ
		x = fK
		y = fL
		z = fM
		A = fN
		B = fO
		C = fP
		D = fQ
		E = 18
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(bv)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = fR - b9 + 1
	oA = *(*int32)(unsafe.Add(a, _consts[30]))
	df = oA
	dg = bv - -64
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5036(m, df, 25200491, dg)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		l = df
		n = dg
		o = fS
		p = fT
		q = fU
		r = bv
		s = b9
		t = fW
		u = fX
		v = fY
		w = fZ
		x = f0
		y = f1
		z = f2
		A = f3
		B = f4
		C = f5
		D = f6
		E = 19
		goto a
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	oF = *(*int32)(unsafe.Add(a, _consts[30]))
	dh = oF
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5036(m, dh, 25274029, 0)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		l = dh
		n = f7
		o = f8
		p = f9
		q = ga
		r = gb
		s = gd
		t = ge
		u = gf
		v = gg
		w = gh
		x = gi
		y = gj
		z = gk
		A = gl
		B = gm
		C = gn
		D = gp
		E = 20
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(bw)+100)) = ca
	*(*int32)(unsafe.Add(a, uint32(bw)+96)) = gq - ca + 1
	oK = *(*int32)(unsafe.Add(a, _consts[30]))
	di = oK
	dj = bw + 96
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5036(m, di, 25200528, dj)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		l = di
		n = dj
		o = gr
		p = gs
		q = gt
		r = bw
		s = ca
		t = gv
		u = gw
		v = gx
		w = gy
		x = gz
		y = gA
		z = gB
		A = gC
		B = gD
		C = gE
		D = gF
		E = 21
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	oP = *(*int32)(unsafe.Add(a, _consts[30]))
	dk = oP
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5036(m, dk, 25274092, 0)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		l = dk
		n = gG
		o = gH
		p = gI
		q = gJ
		r = gK
		s = gM
		t = gN
		u = gO
		v = gP
		w = gQ
		x = gR
		y = gS
		z = gT
		A = gU
		B = gV
		C = gW
		D = gX
		E = 22
		goto a
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	jp = 0
	oU = m.G1
	if oU == 2 {
		goto dO
	}
	dl = aD
	jr = jp
dP:
	o1 = m.G1
	if o1 != 0 {
		goto dQ
	}
	gY = 0
dR:
	o2 = m.G1
	o3 = m.G1
	if o3 == 2 {
		goto dS
	}
	js = jp
dT:
	if base.B2i32(o2 == 0)|base.B2i32(js == 0) != 0 {
		goto dU
	}
	gZ = dl
dV:
	pc = m.G1
	if pc == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	po = m.G1
	if po == 1 {
		l = cb
		n = bx
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 23
		goto a
	}
	dm = jv
	goto cd
dX:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = dl
	*(*int32)(unsafe.Add(a, uint32(ju)+4)) = gY
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 8
	jv = 0
	goto t
dO:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 8
	oY = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(oY)))
	oZ = *(*int32)(unsafe.Add(a, uint32(jq)))
	o0 = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	dl = oZ
	jr = o0
	goto dP
dQ:
	gY = jr
	goto dR
dS:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 4
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	js = o9
	goto dT
dU:
	m.StepsLeft = b - 1
	pa = Fn4561(m, dl)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		goto dX
	}
	gZ = pa
	goto dV
dW:
	if gZ < 0 {
		g0 = gY
		goto u
	}
	jt = gZ & 16777215
	pd = *(*int32)(unsafe.Add(a, _consts[51]))
	if pd <= jt {
		g0 = 0
		goto u
	}
	pe = *(*int32)(unsafe.Add(a, uint32(jt<<4)+uint32(_consts[52])))
	g0 = pe
u:
	jv = g0
	goto t
ce:
	m.StepsLeft = b - 1
	pq = Fn4605(m, aB, aC, dm)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		l = dm
		n = bx
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 24
		goto a
	}
	dn = pq
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(at)+116)) = ax
	pt = *(*int32)(unsafe.Add(a, uint32(at)+172))
	jw = 0
	if jw < dn {
		goto dY
	}
	jx = jw
dZ:
	*(*int32)(unsafe.Add(a, uint32(at)+112)) = pt + (jx - ax)
	pu = *(*int32)(unsafe.Add(a, _consts[30]))
	do = pu
	dp = at + 112
	goto ch
dY:
	jx = dn
	goto dZ
ci:
	m.StepsLeft = b - 1
	Fn5036(m, do, 25200356, dp)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		l = do
		n = dp
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 25
		goto a
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	jy = -1
	ar = by
	ah = bz
	a5 = bA
	aw = bB
	aE = bC
	L = bD
	X = bE
	a6 = bF
	I = bG
	P = bH
	a7 = bI
	Y = jy
	V = bJ
	W = bK
	Z = jy
	R = bL
	aa = bM
	ab = bN
	S = bO
	goto b
cm:
	g4 = -1
	ar = dq
	ah = dr
	a5 = ds
	aw = dt
	aE = du
	L = dv
	X = dw
	a6 = dx
	I = dy
	P = dz
	a7 = dA
	Y = g4
	V = dB
	W = dC
	Z = g4
	R = dD
	aa = g4
	ab = dE
	S = dF
	goto b
cn:
	dG = -1
	jz = dG
	jA = dG
	jB = dG
	jC = dG
	goto co
cp:
	if uint32(I) <= uint32(ar) {
		aF = ar
		hp = aE
		hq = ar
		goto v
	}
	ce = ar
	jD = I - ar
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	if dH == 32 {
		goto w
	}
	if 4294967291 <= uint32(dH-14) {
		goto w
	}
	aF = ce
	hp = dH
	hq = ce
v:
	if uint32(I) <= uint32(aF) {
		goto d1
	}
	jG = I - aF
	a8 = aF
	jH = jG
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if cf == 32 {
		goto d3
	}
	if 4294967290 < uint32(cf-14) {
		goto d4
	}
	jI = 1
	hr = a8 + jI
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hr
	jJ = jH - jI
	if jJ != 0 {
		a8 = hr
		jH = jJ
		goto d2
	}
	cg = hr
	dI = cf
	dJ = jG + aF
f:
	dK = cg
	dL = base.B2i32(uint32(I) <= uint32(cg))
	hs = dI
	ai = dJ
	ad = hq
	goto cq
d5:
	aF = ho
	hp = dH
	hq = I
	goto v
w:
	jE = 1
	ho = ce + jE
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = ho
	jF = jD - jE
	if jF != 0 {
		ce = ho
		jD = jF
		goto d0
	}
	goto d5
d1:
	cg = aF
	dI = hp
	dJ = aF
	goto f
d3:
	cg = a8
	dI = cf
	dJ = a8
	goto f
d4:
	cg = a8
	dI = cf
	dJ = a8
	goto f
cr:
	if dL == 0 {
		goto d6
	}
	jM = dL
	jN = hs
d7:
	dO = base.B2i32(uint32(ai) <= uint32(ad))
	hv = jM
	au = jN
	goto cs
d6:
	dM = dK
	ht = I - dK
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	if base.B2i32(dN != 32)&base.B2i32(uint32(dN-14) < 4294967291) != 0 {
		hL = dM
		bP = ht
		bQ = aw
		bR = dN
		goto cS
	}
	jK = 1
	jL = dM + jK
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = jL
	hu = ht - jK
	if hu != 0 {
		dM = jL
		ht = hu
		goto d8
	}
	jM = hu
	jN = dN
	goto d7
ct:
	if dO != 0 {
		jT = dO
		hB = hv
		hC = aw
		goto cy
	}
	ch = ad - W
	ci = ai - ad
	goto cu
cv:
	pF = m.G1
	if pF == 2 {
		goto d9
	}
	dP = V
	hx = ch
	dQ = ci
ea:
	pN = m.G1
	if pN == 2 {
		goto eb
	}
	hy = 0
ec:
	pU = m.G1
	jO = 0
	if base.B2i32(pU == jO)|base.B2i32(hy == jO) != 0 {
		goto ed
	}
	dR = dQ
ee:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(hy == 1) != 0 {
		goto ef
	}
eg:
	pZ = m.G1
	if pZ == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	p9 = m.G1
	if p9 == 1 {
		l = ch
		n = ah
		o = ci
		p = aw
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 26
		goto a
	}
	hA = jS
	goto cw
d9:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 12
	pJ = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = *(*int32)(unsafe.Add(a, uint32(hw)))
	pL = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	dP = pK
	hx = pL
	dQ = pM
	goto ea
y:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = jR
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dP
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(hz)+8)) = jQ
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 12
	jS = 0
	goto x
eb:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	hy = pT
	goto ec
ed:
	m.StepsLeft = b - 1
	pV = Fn9591(m, dP, hx, dQ)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		jQ = dQ
		jR = 0
		goto y
	}
	dR = pV
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn9571(m, dR, dP)
	a = m.M
	b = m.StepsLeft
	jP = 1
	pY = m.G1
	if pY == jP {
		jQ = dR
		jR = jP
		goto y
	}
	goto eg
eh:
	jS = dR
	goto x
cz:
	jU = base.B2i32(R == -1)
	if R == -1 {
		kx = jU
		hU = ah
		hV = hB
		hW = hC
		hX = au
		hY = L
		goto c6
	}
	jV = jU
	goto cA
cB:
	qd = base.B2i32(P == 2)
	if P == 2 {
		hZ = qd
		h0 = ah
		h1 = hD
		h2 = ay
		h3 = au
		d6 = L
		h4 = X
		h5 = ai
		h6 = I
		h7 = P
		h8 = ad
		h9 = Y
		ia = V
		ib = W
		ic = Z
		id = R
		ie = aa
		ig = ab
		d7 = S
		goto m
	}
	jX = *(*int32)(unsafe.Add(a, uint32(L)+168))
	dS = jX
	az = base.B2i32(8 < uint32(jX))
	goto cC
cD:
	if az != 0 {
		cj = dS
		goto cK
	}
	dT = 9 - dS
	goto cE
cF:
	qg = m.G1
	if qg == 2 {
		goto ei
	}
	dU = 10
	hE = dT
ej:
	qn = m.G1
	qo = m.G1
	if qo == 2 {
		goto ek
	}
	jZ = 0
el:
	if base.B2i32(qn == 0)|base.B2i32(jZ == 0) != 0 {
		goto em
	}
	j0 = dU
en:
	qx = m.G1
	if qx == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qH = m.G1
	if qH == 1 {
		l = dT
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 27
		goto a
	}
	dV = j2
	goto cG
ei:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 8
	qk = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(qk)))
	ql = *(*int32)(unsafe.Add(a, uint32(jY)))
	qm = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	dU = ql
	hE = qm
	goto ej
ep:
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = 0
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 4
	qD = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = dU
	*(*int32)(unsafe.Add(a, uint32(j1)+4)) = hE
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 8
	j2 = 0
	goto z
ek:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 4
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	jZ = qu
	goto el
em:
	m.StepsLeft = b - 1
	qv = Fn7415(m, dU, hE)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		goto ep
	}
	j0 = qv
	goto en
eo:
	j2 = j0
	goto z
cH:
	m.StepsLeft = b - 1
	qJ = Fn7419(m, P, dV)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		l = dV
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 28
		goto a
	}
	hF = qJ
	goto cI
cL:
	if cj != 9 {
		dW = cj - 9
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	ih = cj
	d8 = ah
	ii = az
	d9 = ay
	ij = au
	aj = L
	ik = X
	il = ai
	im = I
	ea = P
	in = ad
	cn = Y
	io = V
	ip = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iq = S
	goto n
cN:
	qO = m.G1
	if qO == 2 {
		goto eq
	}
	dX = 10
	hG = dW
er:
	qV = m.G1
	qW = m.G1
	if qW == 2 {
		goto es
	}
	j4 = 0
et:
	if base.B2i32(qV == 0)|base.B2i32(j4 == 0) != 0 {
		goto eu
	}
	j5 = dX
ev:
	q5 = m.G1
	if q5 == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rf = m.G1
	if rf == 1 {
		l = dW
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 29
		goto a
	}
	dY = j7
	goto cO
eq:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 8
	qS = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(j3)))
	qU = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	dX = qT
	hG = qU
	goto er
ex:
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = 0
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 4
	rb = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dX
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = hG
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 8
	j7 = 0
	goto A
es:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	j4 = q2
	goto et
eu:
	m.StepsLeft = b - 1
	q3 = Fn7415(m, dX, hG)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		goto ex
	}
	j5 = q3
	goto ev
ew:
	j7 = j5
	goto A
cP:
	j8 = 0
	rh = m.G1
	if rh == 2 {
		goto ey
	}
	dZ = P
	hI = dY
	j9 = j8
ez:
	rp = m.G1
	if rp == 2 {
		goto eA
	}
	ka = j8
eB:
	rw = m.G1
	if rw == 0 {
		goto eC
	}
	hJ = j9
eD:
	ry = m.G1
	kb = 0
	if base.B2i32(ry == kb)|base.B2i32(ka == kb) != 0 {
		goto eE
	}
	kc = dZ
eF:
	rB = m.G1
	if rB == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rL = m.G1
	if rL == 1 {
		l = dY
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 30
		goto a
	}
	ke = kd
	goto cQ
ey:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 12
	rl = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(rl)))
	rm = *(*int32)(unsafe.Add(a, uint32(hH)))
	rn = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	dZ = rm
	hI = rn
	j9 = ro
	goto ez
eH:
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = 0
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG + 4
	rH = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = dZ
	*(*int32)(unsafe.Add(a, uint32(hK)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(hK)+8)) = hJ
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK + 12
	kd = 0
	goto B
eA:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 4
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	ka = rv
	goto eB
eC:
	rx = *(*int32)(unsafe.Add(a, _consts[8]))
	hJ = rx
	goto eD
eE:
	m.StepsLeft = b - 1
	rz = Fn8617(m, hJ, dZ, hI)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		goto eH
	}
	kc = rz
	goto eF
eG:
	kd = kc
	goto B
cR:
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	if ck == 2 {
		goto eI
	}
	kf = ck
eJ:
	ih = ck
	d8 = ah
	ii = az
	d9 = ay
	ij = au
	aj = L
	ik = X
	il = ai
	im = I
	ea = kf
	in = ad
	cn = Y
	io = V
	ip = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iq = S
	goto n
eI:
	kf = 1
	goto eJ
cT:
	kg = 0
	rO = m.G1
	if rO == 2 {
		goto eK
	}
	hM = kg
eL:
	rV = m.G1
	rW = m.G1
	if rW == 2 {
		goto eM
	}
	kh = kg
eN:
	if base.B2i32(rV == 0)|base.B2i32(kh == 0) != 0 {
		goto eO
	}
	ki = hM
eP:
	r5 = m.G1
	if r5 == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sg = m.G1
	if sg == 1 {
		l = hL
		n = ah
		o = bP
		p = bQ
		q = bR
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 31
		goto a
	}
	bS = kk
	goto cU
eK:
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR - 4
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	hM = rU
	goto eL
eR:
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = 0
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	kj = 4
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa + kj
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = hM
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + kj
	kk = 0
	goto C
eM:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 4
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	kh = r2
	goto eN
eO:
	m.StepsLeft = b - 1
	r3 = Fn9503(m, 25378958, 16)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		goto eR
	}
	ki = r3
	goto eP
eQ:
	kk = ki
	goto C
cV:
	kl = *(*int32)(unsafe.Add(a, uint32(L)+172))
	d0 = I - kl
	bT = kl
	goto cW
cX:
	m.StepsLeft = b - 1
	sj = Fn9518(m, bS, bT, d0)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		l = bS
		n = d0
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 32
		goto a
	}
	km = sj
	goto cY
cZ:
	sm = *(*int32)(unsafe.Add(a, _consts[30]))
	cl = sm
	goto c0
c1:
	kn = 0
	so = m.G1
	if so == 2 {
		goto eS
	}
	hO = cl
	hP = bS
	ko = kn
eT:
	sw = m.G1
	if sw == 2 {
		goto eU
	}
	hQ = kn
eV:
	sD = m.G1
	if sD == 0 {
		goto eW
	}
	d1 = hP
	d2 = ko
eX:
	sG = m.G1
	kp = 0
	if base.B2i32(sG == kp)|base.B2i32(hQ == kp) != 0 {
		goto eY
	}
	kq = d1
eZ:
	sJ = m.G1
	if sJ != 0 {
		goto e0
	}
	d3 = d2 + 8
e1:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(hQ == 1) != 0 {
		goto e2
	}
	kr = d3
e3:
	sN = m.G1
	if sN == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sX = m.G1
	if sX == 1 {
		l = bS
		n = cl
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 33
		goto a
	}
	d4 = ku
	goto c2
eS:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 12
	ss = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(hN)))
	su = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	hO = st
	hP = sv
	ko = su
	goto eT
E:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = kt
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hO
	*(*int32)(unsafe.Add(a, uint32(hS)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(hS)+8)) = d2
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 12
	ku = 0
	goto D
eU:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	hQ = sC
	goto eV
eW:
	sE = m.G0
	cm = sE - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = hP
	m.StepsLeft = b - 1
	sF = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = sF
	d1 = cm + 8
	d2 = cm
	goto eX
eY:
	m.StepsLeft = b - 1
	sH = Fn9568(m, d1)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		ks = d1
		kt = 0
		goto E
	}
	kq = sH
	goto eZ
e0:
	d3 = kq
	goto e1
e2:
	hR = 1
	m.StepsLeft = b - 1
	sL = Fn7613(m, hR, d3, hO)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == hR {
		ks = d3
		kt = hR
		goto E
	}
	kr = sL
	goto e3
e4:
	m.G0 = d2 + 16
	ku = kr
	goto D
c3:
	sZ = m.G1
	if sZ == 2 {
		goto e5
	}
	hT = d4
e6:
	s6 = m.G1
	s7 = m.G1
	if s7 == 2 {
		goto e7
	}
	kv = 0
e8:
	if base.B2i32(s6 == 0)|base.B2i32(kv == 0) != 0 {
		goto e9
	}
fa:
	tf = m.G1
	if tf == 0 {
		goto fb
	}
fc:
	tq = m.G1
	if tq == 1 {
		l = d4
		n = cl
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 34
		goto a
	}
	goto c4
e5:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 4
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	hT = s5
	goto e6
fd:
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = 0
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	kw = 4
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + kw
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = hT
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + kw
	goto fc
e7:
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta - 4
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	kv = td
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn5234(m, hT, 6, 10)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		goto fd
	}
	goto fa
fb:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	tt = *(*int32)(unsafe.Add(a, _consts[30]))
	d5 = tt
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn5036(m, d5, 25231818, 0)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		l = d5
		n = hU
		o = hV
		p = hW
		q = hX
		r = hY
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 35
		goto a
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(d6)+144)) = d7
	ky = 1
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(aj)+148)) = ea
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+152)) = eb
	tz = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(aj)+156)) = tz
	*(*uint16)(unsafe.Add(a, uint32(aj)+166)) = uint16(eb)
	if eb < co {
		goto fe
	}
	kz = eb
ff:
	tA = kz&63 | 448
	*(*uint16)(unsafe.Add(a, uint32(aj)+164)) = uint16(tA)
	kA = 0
	if kA < cp {
		goto fg
	}
	kB = kA
fh:
	kC = 0
	if kC < cn {
		goto fi
	}
	kD = kC
fj:
	if cq < 0 {
		goto fk
	}
	kE = cq << 13 & 253952
fl:
	if cr < 0 {
		goto fm
	}
	kF = cr << 9 & 7680
fn:
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = kB<<18&8126464 | (kD<<23&528482304 | (kE | kF))
	tO = *(*int64)(unsafe.Add(a, uint32(aj)+144))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(aj)+152))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(aj)+160))
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = tQ
	ec = aj + 24
	goto df
fe:
	kz = co
	goto ff
fg:
	kB = cp
	goto fh
fi:
	kD = cn
	goto fj
fk:
	kE = 8192
	goto fl
fm:
	kF = 512
	goto fn
dg:
	m.StepsLeft = b - 1
	tC = Fn10422(m, d8, ec, d9)
	a = m.M
	b = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		l = ec
		n = d8
		o = ii
		p = d9
		q = ij
		r = aj
		s = il
		t = im
		u = ea
		v = in
		w = cn
		x = io
		y = ip
		z = co
		A = cp
		B = cq
		C = cr
		D = iq
		E = 36
		goto a
	}
	kG = tC
	goto dh
T:
	m.G0 = kI + 176
	m.StepsLeft = b
	return kH
}
func Fn11390(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dt, du, dv, dw, dx, x, dy, dz, dA, dB, dC, dD, dE, d, b4 int32
	var b5, L, y, b6, W, dF, dG, dH, dI, dJ, dK, dL, c, dM, dN, b7 int32
	var b8, au, av, e, dO, bc, dP, b9, dQ, dR, N, ca, dS, cb, dT, X int32
	var cc, dU, dV, aw, cd, bd, O, be, Y, ce, bf, cf, cg, ax, ay, ch int32
	var ci, dW, cj, ck, cl, az, Z, aA, dX, bg, cm, dY, dZ, P, cn, d0 int32
	var co, d1, aB, cp, aC, aD, bh, d2, bi, cq, d3, cr, aE, z, aa, t int32
	var Q, d4, ab, d5, cs, d6, d7, d8, d9, ea, ct, eb, ec, aF, bj, ed int32
	var bk, ee, ef, eg, eh, ei, ej, ek, el, cu, em, en, cv, eo, ep, eq int32
	var er, es, et, eu, cw, ev, ew, ex, cx, ey, bl, ez, aG, bm, eA, eB int32
	var cy, eC, bn, eD, bo, bp, bq, br, bs, eE, eF, cz, eG, cA, cB, cC int32
	var ac, ad, A, R, B, eH, bt, eI, u, C, o, cD, cE, eJ, eK, cF int32
	var cG, eL, cH, cI, cJ, D, E, F, bu, aH, eM, bv, ae, eN, bw, cK int32
	var eO, eP, bx, cL, eQ, eR, by, cM, eS, eT, cN, aI, eU, bz, aJ, cO int32
	var af, ag, bA, aK, eV, eW, eX, bB, eY, p, aL, aM, aN, S, aO, eZ int32
	var cP, cQ, e0, e1, T, cR, e2, cS, e3, cT, cU, e4, e5, G, v, ah int32
	var ai, e6, e7, cV, cW, e8, cX, aj, U, e9, ak, fa, fb, fc, fd, fe int32
	var ff, cY, fg, fh, aP, bC, fi, bD, fj, fk, fl, fm, fn, fo, fp, fq int32
	var cZ, fr, fs, c0, ft, fu, fv, fw, fx, fy, fz, c1, fA, fB, fC, c2 int32
	var fD, bE, fE, bF, bG, fF, fG, fH, c3, aQ, aR, al, am, fI, c4, an int32
	var V, H, I, fJ, fK, ao, ap, aq, fL, aS, bH, aT, bI, fM, fN, fO int32
	var c5, bJ, bK, n, r, J, s, fP, fQ, bL, fR, fS, fT, fU, fV, aU int32
	var fW, fX, fY, fZ, ar, aV, bM, aW, f0, f1, f2, f3, f4, f5, f6, aX int32
	var f7, c6, f8, f9, aY, ga, gb, c7, gc, bN, gd, ge, gf, c8, gg, bO int32
	var bP, bQ, gh, gi, gj, gk, gl, gm, aZ, gn, gp, gq, c9, gr, a0, gs int32
	var a1, gt, da, gu, gv, gw, gx, gy, a2, gz, gA, gB, gC, bR, bS, as int32
	var db, gD, gE, gF, gG, gH, gI, gJ, dc, gK, gL, bT, bU, gM, dd, gN int32
	var gO, de, gP, gQ, gR, gS, gT, gU, gV, a3, gW, gX, gY, df, gZ, q int32
	var g0, a4, g1, a5, g2, dg, g3, g4, g5, g6, g7, a6, g8, g9, ha, hb int32
	var bV, bW, at, dh, hc, hd, he, hf, hg, hh, hi, di, hj, hk, bX, bY int32
	var hl, dj, hm, hn, dk, ho, hp, hq, hr, hs, ht, hu, a7, hv, hw, hx int32
	var dl, hy, dm, bZ, hz, hA, hB, a8, hC, hD, dn, do, hE, hF, hG, hH int32
	var hI, hJ, dp, hK, hL, hM, hN, hO, a9, hP, hQ, hR, hS, b0, b1, ba int32
	var dq, hT, hU, hV, hW, hX, hY, hZ, dr, h0, h1, b2, b3, h2, ds, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, bb, ic, id, ie, ig, ih, f, g int32
	var h, i, j, k, l, ii, ij, ik, il, im, in, K, io, ip, iq int32
	_, _ = hF, h3
	w = 0
	dt = m.G1
	if dt == 2 {
		goto w
	}
	d = l0
	b4 = w
	b5 = w
	L = w
	y = w
	b6 = w
	W = w
x:
	dF = m.G1
	if dF == 2 {
		goto y
	}
	c = w
z:
	dM = m.G1
	if dM == 0 {
		goto A
	}
	au = b4
	av = b5
	e = b6
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	az = au
	Z = av
	aA = W
D:
	dX = m.G1
	if dX == 0 {
		goto E
	}
	aE = az
	z = Z
	aa = L
	t = y
	Q = aA
F:
	d4 = m.G1
	if d4 == 0 {
		goto G
	}
	ab = aE
H:
	d5 = m.G1
	cs = 0
	if base.B2i32(d5 == cs)|base.B2i32(c == cs) != 0 {
		goto I
	}
	bl = aa
J:
	ez = m.G1
	if ez == 0 {
		ac = ab
		ad = z
		A = bl
		R = t
		B = Q
		goto c
	}
	aG = ab
	bm = bl
K:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	bn = bm
M:
	eD = m.G1
	if eD == 0 {
		ac = aG
		ad = z
		A = bn
		R = t
		B = Q
		goto c
	}
	bo = aG
	bp = z
	bq = bn
	br = t
	bs = Q
j:
	eE = m.G1
	if eE == 0 {
		goto N
	}
	cA = bo
	cB = bq
	cC = bs
O:
	ac = cA
	ad = bp
	A = cB
	R = br
	B = cC
c:
	eH = m.G1
	if eH == 0 {
		goto P
	}
	af = d
	ag = ac
	bA = ad
	aK = R
Q:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 2) != 0 {
		goto R
	}
	bB = bA
S:
	eY = m.G1
	if eY == 0 {
		bJ = af
		bK = ag
		n = bB
		r = A
		J = aK
		s = B
		goto T
	}
	p = af
	aL = ag
	aM = bB
	aN = A
	S = aK
	aO = B
f:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	G = aL
	v = aM
	ah = aN
	ai = aO
V:
	e6 = m.G1
	if e6 == 0 {
		goto W
	}
	aj = ah
	U = S
X:
	e9 = m.G1
	if e9 == 0 {
		goto Y
	}
	ak = v
Z:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 3) != 0 {
		goto aa
	}
	bE = aj
ab:
	fE = m.G1
	if fE == 0 {
		aQ = G
		aR = ak
		al = bE
		am = U
		goto g
	}
	bF = ak
	bG = bE
ac:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	c3 = bG
ae:
	aQ = G
	aR = bF
	al = c3
	am = U
g:
	fI = m.G1
	if fI == 0 {
		goto af
	}
	aS = p
	bH = aQ
	aT = aR
	bI = am
ag:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 5) != 0 {
		goto ah
	}
	c5 = aT
ai:
	bJ = aS
	bK = bH
	n = c5
	r = al
	J = bI
	s = ai
T:
	fP = m.G1
	if fP == 0 {
		goto aj
	}
ak:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	a0 = bJ
am:
	gs = m.G1
	if gs == 0 {
		goto an
	}
	a1 = bK
ao:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
	q = a0
aq:
	g0 = m.G1
	if g0 != 0 {
		goto ar
	}
	a4 = base.B2i32(r == 0)
as:
	g1 = m.G1
	if g1 == 0 {
		goto at
	}
	a5 = a4
au:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 8) != 0 {
		goto av
	}
	dm = a5
aw:
	bZ = dm
ax:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	a8 = bZ
az:
	hC = m.G1
	hD = m.G1
	if hD != 0 {
		goto aA
	}
	dn = base.B2i32(n != 2)
aB:
	if dn != 0 {
		goto aC
	}
	do = 1
aD:
	if do != 0 {
		goto aE
	}
aF:
	hI = m.G1
	if hI == 0 {
		goto aG
	}
aH:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
k:
	ih = m.G1
	if ih == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 28
	dx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = dy
	b4 = dE
	b5 = dz
	L = dA
	y = dB
	b6 = dC
	W = dD
	goto x
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = l
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = k
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 28
	m.StepsLeft = b
	return 0
y:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	c = dL
	goto z
A:
	dN = m.G0
	b7 = dN - 48
	m.G0 = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	au = base.B2i32(b8 == 0)
	av = b8
	e = b7
	goto B
C:
	if au != 0 {
		p = d
		aL = au
		aM = av
		aN = L
		S = y
		aO = W
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(av+8)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	b9 = dP & 15
	switch b9 {
	case 0:
		goto aK
	case 1:
		ck = W
	default:
		p = d
		aL = b9
		aM = bc
		aN = L
		S = y
		aO = W
		goto f
	}
aL:
	cl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = base.B2i32(cl == 0)
	Z = cl
	aA = ck
	goto D
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	N = *(*int32)(unsafe.Add(a, uint32(dR+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if N == 0 {
		goto l
	}
	if N&3 != 0 {
		goto l
	}
	if ca&31 == 5 {
		X = N
		goto aM
	}
l:
	if ca&8192 != 0 {
		goto aN
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N+20)))
	cb = dS
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(cb)))
	X = dT
aM:
	cc = X + 16
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if dU&32 != 0 {
		goto aP
	}
	aw = cc
aQ:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cd == 0 {
		goto aR
	}
	bd = 27872137
	O = aw
	be = 9
	Y = cd
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if Y != ce {
		ax = O
		ay = Y
		goto h
	}
	if ce == 0 {
		ax = O
		ay = Y
		goto h
	}
	if be == 0 {
		ax = O
		ay = Y
		goto h
	}
	bf = 1
	cf = O + bf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cg != 0 {
		bd = bd + bf
		O = cf
		be = be - bf
		Y = cg
		goto aS
	}
	ax = cf
	ay = 0
h:
	ch = ax
	ci = ay
aT:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	cj = ci - dW
	if cj != 0 {
		p = d
		aL = cj
		aM = aw
		aN = L
		S = y
		aO = X
		goto f
	}
	ck = X
	goto aL
aN:
	cb = N + 12
	goto aO
aP:
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	aw = dV
	goto aQ
aR:
	ch = aw
	ci = 0
	goto aT
E:
	if az != 0 {
		bo = az
		bp = Z
		bq = L
		br = y
		bs = aA
		goto j
	}
	bg = d + 8
	cm = *(*int32)(unsafe.Add(a, uint32(bg)))
	dY = base.B2i32(cm == 0)
	if cm == 0 {
		bo = dY
		bp = Z
		bq = bg
		br = y
		bs = aA
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(dZ+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if P == 0 {
		goto m
	}
	if P&3 != 0 {
		goto m
	}
	if cn&31 == 5 {
		aB = P
		goto aU
	}
m:
	if cn&8192 != 0 {
		goto aV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P+20)))
	co = d0
aW:
	d1 = *(*int32)(unsafe.Add(a, uint32(co)))
	aB = d1
aU:
	cp = 4
	aC = *(*int32)(unsafe.Add(a, uint32(d+cp)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+cp)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		goto aX
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = base.B2i32(cr == bh)
	z = bh
	aa = cr
	t = aC
	Q = aB
	goto F
aV:
	co = P + 12
	goto aW
aX:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+84))))
	bi = d2 & 31
	if bi != 0 {
		cq = aD + 36
		d3 = *(*int32)(unsafe.Add(a, uint32(cq)))
		ac = cq
		ad = bi
		A = d3
		R = aC
		B = aB
		goto c
	}
	ac = aD
	ad = bi
	A = 0
	R = aC
	B = aB
	goto c
G:
	if aE != 0 {
		aG = aE
		bm = aa
		goto K
	}
	ab = (z - aa) >> 2
	goto H
I:
	d6 = m.G1
	if d6 == 2 {
		goto aY
	}
	aF = t
	bj = ab
aZ:
	ed = m.G1
	if ed != 0 {
		goto a0
	}
	bk = bj - 1
a1:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto a2
	}
	cu = 0
a3:
	if base.B2i32(ee == 0)|base.B2i32(cu == 0) != 0 {
		goto a4
	}
	cv = aF
a5:
	eo = m.G1
	if eo == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ey = m.G1
	if ey == 1 {
		f = d
		g = ab
		h = z
		i = aa
		j = t
		k = Q
		l = 0
		goto a
	}
	bl = cx
	goto J
a7:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aF
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bk
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	cx = 0
	goto n
aY:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ct)))
	ec = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aF = eb
	bj = ec
	goto aZ
a0:
	bk = bj
	goto a1
a2:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	cu = el
	goto a3
a4:
	m.StepsLeft = b - 1
	em = Fn7122(m, aF, bk)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a7
	}
	cv = em
	goto a5
a6:
	cx = cv
	goto n
L:
	m.StepsLeft = b - 1
	eB = Fn7122(m, t, 0)
	a = m.M
	b = m.StepsLeft
	cy = 1
	eC = m.G1
	if eC == cy {
		f = d
		g = aG
		h = z
		i = bm
		j = t
		k = Q
		l = cy
		goto a
	}
	bn = eB
	goto M
N:
	eF = *(*int32)(unsafe.Add(a, _consts[59]))
	cz = eF + 556
	eG = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = cz
	cB = 0
	cC = eG
	goto O
P:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt == 0 {
		goto a8
	}
	u = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	C = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	o = *(*int32)(unsafe.Add(a, uint32(C+36)))
	cD = 0
	cE = base.B2i32(o == cD)
	if cE == cD {
		goto a9
	}
	cJ = cE
ba:
	D = u
	E = C
	F = cJ
b:
	bu = *(*int32)(unsafe.Add(a, uint32(E+32)))
	aH = 0
	eM = m.G0
	bv = eM - 16
	if 174 < uint32(bu) {
		goto bb
	}
	ae = bu
bc:
	if ae == 0 {
		bz = aH
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(eN) <= uint32(ae) {
		bz = aH
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bw
	cK = bw + 20
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bw+16))))
	if eO&1 == 0 {
		goto bd
	}
	bx = cK
be:
	cL = int32(uint32(ae) >> 9)
	eQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(eQ) <= uint32(cL) {
		aI = aH
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = *(*int32)(unsafe.Add(a, uint32(eR+cL<<2)))
	if by == 0 {
		aI = aH
		goto p
	}
	cM = by + 20
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(by+16))))
	if eS&1 == 0 {
		goto bf
	}
	cN = cM
bg:
	aI = cN + ae&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bv + 12
	if aI == 0 {
		goto bh
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bz = eU
o:
	aJ = bz
bi:
	if aJ != 0 {
		goto bj
	}
	cO = 2
bk:
	af = D
	ag = cO
	bA = aJ
	aK = F
	goto Q
a8:
	eI = *(*int32)(unsafe.Add(a, 8))
	D = 2
	E = eI
	F = R
	goto b
a9:
	eJ = base.B2i32(o == u)
	if o == u {
		D = o
		E = C
		F = eJ
		goto b
	}
	eK = base.B2i32(u == 0)
	if u == 0 {
		D = o
		E = C
		F = eK
		goto b
	}
	cF = u & 3
	if cF != 0 {
		D = o
		E = C
		F = cF
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	eL = base.B2i32(cG&8223 != 8194)
	if cG&8223 != 8194 {
		D = o
		E = C
		F = eL
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u+68)))
	cI = base.B2i32(cH != o)
	if cH != o {
		D = o
		E = C
		F = cI
		goto b
	}
	cJ = cI
	goto ba
bb:
	ae = int32(uint32(bu) >> 4)
	goto bc
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(cK)))
	bx = eP
	goto be
bf:
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = eT
	goto bg
bh:
	aJ = 0
	goto bi
bj:
	cO = aJ
	goto bk
R:
	m.StepsLeft = b - 1
	eW = Fn11378(m, af, ag)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		f = af
		g = ag
		h = bA
		i = A
		j = aK
		k = B
		l = 2
		goto a
	}
	bB = eW
	goto S
U:
	cP = 4
	cQ = p + cP
	e0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+cP)))
	T = *(*int32)(unsafe.Add(a, uint32(e1+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto q
	}
	if T&3 != 0 {
		goto q
	}
	if cR&31 == 5 {
		cT = T
		goto bl
	}
q:
	if cR&8192 != 0 {
		goto bm
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(T+20)))
	cS = e2
bn:
	e3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = e3
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	G = cU
	v = e5
	ah = e4
	ai = cT
	goto V
bm:
	cS = T + 12
	goto bn
W:
	if v != 0 {
		cX = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = cX
		U = base.B2i32(cX == v)
		goto X
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+84))))
	cV = e7 & 31
	if cV != 0 {
		cW = ah + 36
		e8 = *(*int32)(unsafe.Add(a, uint32(cW)))
		aQ = cW
		aR = v
		al = e8
		am = S
		goto g
	}
	aQ = cV
	aR = v
	al = 0
	am = S
	goto g
Y:
	if U != 0 {
		bF = v
		bG = aj
		goto ac
	}
	ak = (v - aj) >> 2
	goto Z
aa:
	fb = m.G1
	if fb == 2 {
		goto bo
	}
	aP = G
	bC = ak
bp:
	fi = m.G1
	if fi != 0 {
		goto bq
	}
	bD = bC - 1
br:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bs
	}
	cZ = 0
bt:
	if base.B2i32(fj == 0)|base.B2i32(cZ == 0) != 0 {
		goto bu
	}
	c0 = aP
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fD = m.G1
	if fD == 1 {
		f = p
		g = G
		h = ak
		i = aj
		j = U
		k = ai
		l = 3
		goto a
	}
	bE = c2
	goto ab
bx:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aP
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bD
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	c2 = 0
	goto r
bo:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(cY)))
	fh = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aP = fg
	bC = fh
	goto bp
bq:
	bD = bC
	goto br
bs:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cZ = fq
	goto bt
bu:
	m.StepsLeft = b - 1
	fr = Fn7122(m, aP, bD)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bx
	}
	c0 = fr
	goto bv
bw:
	c2 = c0
	goto r
ad:
	m.StepsLeft = b - 1
	fG = Fn7122(m, G, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = p
		g = G
		h = bF
		i = bG
		j = U
		k = ai
		l = 4
		goto a
	}
	c3 = fG
	goto ae
af:
	c4 = 2
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an == 0 {
		ao = an
		ap = c4
		aq = am
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if V == 0 {
		ao = an
		ap = c4
		aq = V
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(an+16)))
	I = *(*int32)(unsafe.Add(a, uint32(V+36)))
	if I == 0 {
		ao = I
		ap = H
		aq = V
		goto d
	}
	if I == H {
		goto e
	}
	if H == 0 {
		goto e
	}
	if H&3 != 0 {
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if fJ&8223 != 8194 {
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(H+68)))
	if fK == I {
		ao = I
		ap = H
		aq = V
		goto d
	}
e:
	ao = I
	ap = I
	aq = V
d:
	fL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aS = fL
	bH = ao
	aT = ap
	bI = aq
	goto ag
ah:
	m.StepsLeft = b - 1
	fN = Fn11422(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		f = aS
		g = bH
		h = aT
		i = al
		j = bI
		k = ai
		l = 5
		goto a
	}
	c5 = fN
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = n
	goto ak
al:
	bL = 0
	fR = m.G1
	if fR == 2 {
		goto by
	}
	ar = s
	aV = n
	bM = bL
	aW = bL
bz:
	f0 = m.G1
	if f0 == 2 {
		goto bA
	}
	aX = bL
bB:
	f7 = m.G1
	c6 = 0
	if base.B2i32(f7 == c6)|base.B2i32(aX == c6) != 0 {
		goto bC
	}
	aY = bM
bD:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aX == 1) != 0 {
		goto bE
	}
	bN = aW
bF:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(aX == 2) != 0 {
		goto bG
	}
	c8 = ar
bH:
	gg = m.G1
	if gg == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gr = m.G1
	if gr == 1 {
		f = bJ
		g = bK
		h = n
		i = r
		j = J
		k = s
		l = 6
		goto a
	}
	a0 = c9
	goto am
by:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	fX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ar = fW
	aV = fZ
	bM = fX
	aW = fY
	goto bz
i:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ar
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bP
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	c9 = 0
	goto s
bA:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	aX = f6
	goto bB
bC:
	m.StepsLeft = b - 1
	f8 = Fn4561(m, ar)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		bO = bM
		bP = aW
		bQ = 0
		goto i
	}
	aY = f8
	goto bD
bE:
	m.StepsLeft = b - 1
	gb = Fn4561(m, aV)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	gc = m.G1
	if gc == c7 {
		bO = aY
		bP = aW
		bQ = c7
		goto i
	}
	bN = gb
	goto bF
bG:
	m.StepsLeft = b - 1
	ge = Fn4597(m, ar, aV, aY, bN)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bO = aY
		bP = bN
		bQ = 2
		goto i
	}
	c8 = ge
	goto bH
bI:
	c9 = c8
	goto s
an:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	a1 = e + 32
	goto ao
ap:
	da = 0
	gu = m.G1
	if gu == 2 {
		goto bJ
	}
	bR = a0
	bS = 25387887
	as = a1
	db = da
bK:
	gD = m.G1
	if gD == 2 {
		goto bL
	}
	dc = da
bM:
	gK = m.G1
	if gK == 0 {
		goto bN
	}
	bU = db
bO:
	gM = m.G1
	dd = 0
	if base.B2i32(gM == dd)|base.B2i32(dc == dd) != 0 {
		goto bP
	}
	de = as
bQ:
	gP = m.G1
	if gP == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gZ = m.G1
	if gZ == 1 {
		f = a0
		g = a1
		h = n
		i = r
		j = J
		k = s
		l = 7
		goto a
	}
	q = df
	goto aq
bJ:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 16
	gy = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	gA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	bR = gz
	bS = gA
	as = gB
	db = gC
	goto bK
bS:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = bU
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 16
	df = 0
	goto t
bL:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dc = gJ
	goto bM
bN:
	gL = m.G0
	bT = gL - 16
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = as
	bU = bT
	goto bO
bP:
	m.StepsLeft = b - 1
	gN = Fn9356(m, bR, bS, as)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto bS
	}
	de = gN
	goto bQ
bR:
	m.G0 = bU + 16
	df = de
	goto t
ar:
	a4 = a1
	goto as
at:
	if a4 != 0 {
		bZ = a4
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	a5 = e + 16
	goto au
av:
	dg = 0
	g3 = m.G1
	if g3 == 2 {
		goto bT
	}
	bV = q
	bW = 25294689
	at = a5
	dh = dg
bU:
	hc = m.G1
	if hc == 2 {
		goto bV
	}
	di = dg
bW:
	hj = m.G1
	if hj == 0 {
		goto bX
	}
	bY = dh
bY:
	hl = m.G1
	dj = 0
	if base.B2i32(hl == dj)|base.B2i32(di == dj) != 0 {
		goto bZ
	}
	dk = at
b0:
	ho = m.G1
	if ho == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hy = m.G1
	if hy == 1 {
		f = q
		g = a5
		h = n
		i = r
		j = J
		k = s
		l = 8
		goto a
	}
	dm = dl
	goto aw
bT:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bV = g8
	bW = g9
	at = ha
	dh = hb
	goto bU
b2:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bY
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	dl = 0
	goto u
bV:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	di = hi
	goto bW
bX:
	hk = m.G0
	bX = hk - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = at
	bY = bX
	goto bY
bZ:
	m.StepsLeft = b - 1
	hm = Fn9357(m, bV, bW, at)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto b2
	}
	dk = hm
	goto b0
b1:
	m.G0 = bY + 16
	dl = dk
	goto u
ay:
	m.StepsLeft = b - 1
	hA = Fn9518(m, q, 25377753, 4)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = q
		g = bZ
		h = n
		i = r
		j = J
		k = s
		l = 9
		goto a
	}
	a8 = hA
	goto az
aA:
	dn = a8
	goto aB
aC:
	do = hC
	goto aD
aE:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(c == 10) != 0 {
		goto b3
	}
b4:
	hH = m.G1
	if hH == 0 {
		goto k
	}
	goto aF
b3:
	m.StepsLeft = b - 1
	hF = Fn9518(m, q, 25281773, 14)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		f = q
		g = a8
		h = n
		i = r
		j = J
		k = s
		l = 10
		goto a
	}
	goto b4
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto aH
aI:
	dp = 0
	hK = m.G1
	if hK == 2 {
		goto b5
	}
	b0 = q
	b1 = 25370980
	ba = e
	dq = dp
b6:
	hT = m.G1
	if hT == 2 {
		goto b7
	}
	dr = dp
b8:
	h0 = m.G1
	if h0 == 0 {
		goto b9
	}
	b3 = dq
ca:
	h2 = m.G1
	ds = 0
	if base.B2i32(h2 == ds)|base.B2i32(dr == ds) != 0 {
		goto cb
	}
cc:
	h5 = m.G1
	if h5 == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ig = m.G1
	if ig == 1 {
		f = q
		g = a8
		h = n
		i = r
		j = J
		k = s
		l = 11
		goto a
	}
	goto k
b5:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(a9)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	b0 = hP
	b1 = hQ
	ba = hR
	dq = hS
	goto b6
ce:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = b0
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b3
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 16
	goto v
b7:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dr = hZ
	goto b8
b9:
	h1 = m.G0
	b2 = h1 - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = ba
	b3 = b2
	goto ca
cb:
	m.StepsLeft = b - 1
	h3 = Fn9357(m, b0, b1, ba)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto ce
	}
	goto cc
cd:
	m.G0 = b3 + 16
	goto v
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 44
	m.G0 = e + 48
	m.StepsLeft = b
	return q
}
func Fn11910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bW = h
	ae = fH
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
	eh = d8
	c5 = ae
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
	h7 = eh
	f7 = c5
	h8 = cj
O:
	h9 = h6
	co = H
	c8 = f6
	ia = h7
	f8 = f7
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
	aV = ia
	aK = f8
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
	ez = aV
	de = aK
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
	cE = ez
	bN = de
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
	A = cE
	a8 = bN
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
	e1 = A
	di = a8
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
	jf = e1
	gK = di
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
	bv = jf
	E = gK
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
	fA = bv
	du = E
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
	jK = fA
	gY = du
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
	bW = kt
	ae = jW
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
	Fn11906(m, o, j, 10, ai, al)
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
		T = aM
		G = ae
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
		cE = aM
		bN = ae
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
	dV = dM
	c4 = a4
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
	hH = dV
	fQ = c4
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
		eh = ap
		c5 = aI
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
	ce = ap
	bD = aI
	cf = cb
i:
	dY = bj + 13
	le = base.B2i32(12 < uint32(c-dY))
	if 12 < uint32(c-dY) {
		ao = cd
		fP = bC
		hH = ce
		fQ = bD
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
	aV = ce
	aK = bD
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
	cE = aM
	bN = ae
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
	dV = t
	c4 = c3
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
	aV = dV
	aK = c4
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
	ce = hH
	bD = fQ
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
		eh = ap
		c5 = aI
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
	ia = ap
	f8 = aI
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
	ce = ap
	bD = aI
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
		T = d1
		G = ae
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
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 25241493
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 25298647
	*(*int32)(unsafe.Add(a, uint32(aR))) = 25362459
	d5 = aR
	goto a6
a7:
	m.StepsLeft = b - 1
	lx = Fn12631(m, 28475104, 25402088, d5)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		goto bb
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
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
		T = d8
		G = ae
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
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 25194431
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 25247937
	*(*int32)(unsafe.Add(a, uint32(aS))) = 25342746
	ef = aS
	goto bh
bi:
	m.StepsLeft = b - 1
	l9 = Fn12631(m, 28475104, 25402088, ef)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		goto bm
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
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
	ek = ej
	c7 = f3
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
		aV = ek
		aK = c7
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
	h7 = ek
	f7 = c7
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
		ek = ei
		c7 = fZ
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
	iE = aV
	gt = aK
	et = aW
	iF = as
	iG = bk
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = et
	J = iD
	bM = gs
	cz = iE
	a7 = gt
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
	ez = cz
	de = a7
	eA = bn
	eB = bo
	eC = bp
	goto T
bs:
	cq = i - 4
	av = aU
	f9 = aJ
	in = aV
	ga = aK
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
		cx = bl
		bL = bG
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
	er = eq
	da = gn
	es = ix
bD:
	if bJ != 0 {
		db = bJ
		iz = er
		gr = da
		cv = aw
		iA = es
		goto p
	}
	J = aw
	bM = bJ
	cz = er
	a7 = da
	bn = aw
	bo = cs
	bp = es
	goto o
bE:
	iD = cw
	gs = bK
	iE = cx
	gt = bL
	et = cy
	iF = u
	iG = cq
	goto bt
d:
	iC = cs + 1
	if iC != u {
		av = cw
		f9 = bK
		in = cx
		ga = bL
		cr = cy
		cs = iC
		goto bv
	}
	goto bE
bw:
	cw = 0
	bK = f9
	cx = in
	bL = ga
	cy = cr
	goto d
p:
	*(*uint32)(unsafe.Add(a, uint32(i+cv<<2))) = uint32(db)
	iB = cv + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iB
	J = iB
	bM = db
	cz = iz
	a7 = gr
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
	iz = bl
	gr = bG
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
	cx = bl
	bL = bG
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
		er = en
		da = gj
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
		e1 = cz
		di = a7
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
	cE = ew
	bN = gw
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
	Fn11908(m, I, p, cA, x)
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
		T = ez
		G = de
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
	A = iN << 2
	a8 = gx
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
	mB = Fn11565(m, y, A, iR)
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
		T = A
		G = a8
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
		bv = A
		E = a8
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
	iV = A
	gz = a8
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
		iV = cN
		gz = dg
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
	jf = cN
	gK = dg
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
		T = e1
		G = di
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
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 25337966
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 25247937
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 25339487
	fb = aZ
	goto b1
b2:
	m.StepsLeft = b - 1
	mX = Fn12631(m, 28475104, 25402088, fb)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto b6
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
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
		fn = bv
		bU = E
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
		fn = bv
		bU = dn
		bx = n
		fo = bw
		goto r
	}
	if n == 0 {
		fs = a0
		dr = dm
		ft = bv
		ds = dn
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
		jA = fj
		ba = do
		jB = cW
		goto cd
	}
	jx = cV
	gT = do
	fk = cW
ce:
	cX = v + fk<<2
	jy = fj
	gU = gT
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
		jy = fl
		gU = gW
		goto cf
	}
	jz = jx
	jA = fl
	ba = gW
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
	fn = jA
	bU = ba
	bx = jC
	fo = jB
r:
	if bx == 0 {
		fs = fm
		dr = bT
		ft = fn
		ds = bU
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
		jK = c0
		gY = dq
		jL = cY
		jM = aG
		jN = bA
		jO = bz
		jP = by
		goto at
	}
	fs = a2
	dr = dp
	ft = c0
	ds = dq
	fu = cY
	fv = aG
	fw = bA
	fx = bz
	fy = by
s:
	c2 = N + 8
	fz = fs
	dt = dr
	fA = ft
	du = ds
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
	Fn11908(m, cR, cS, c2, bu)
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
		T = fA
		G = du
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
		T = jK
		G = gY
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
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 25241493
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 25298647
	*(*int32)(unsafe.Add(a, uint32(a3))) = 25166748
	fG = a3
	goto cu
cv:
	m.StepsLeft = b - 1
	nD = Fn12631(m, 28475104, 25402088, fG)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		goto cz
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, so, sp, sq, sr, ss, C, st, su, sv, sw, sx, sy, sz, n, k int32
	var l, jF, jG, jH, jI, sA, sB, sC, sD, sE, sF, sG, c, sH, jJ, sI int32
	var bp, sJ, bq, sK, jK, br, sL, ea, G, jL, jM, jN, jO, eb, jP, jQ int32
	var jR, ec, jS, jT, sM, av, ed, w, q, x, j, sN, bs, jU, ee, sO int32
	var bt, aw, bu, bv, bw, sP, jV, jW, sQ, sR, sS, sT, sU, ef, sV, sW int32
	var sX, bx, eg, jX, sY, sZ, s0, s1, s2, s3, s4, jY, s5, s6, eh, s7 int32
	var jZ, s8, s9, j0, ta, tb, tc, td, te, tf, tg, ei, th, ti, tj, j1 int32
	var tk, by, tl, tm, j2, tn, to, tp, tq, tr, ej, ts, tt, tu, bz, ek int32
	var j3, tv, tw, tx, ty, tz, tA, tB, j4, tC, tD, el, tE, j5, j6, tF int32
	var tG, j7, tH, tI, tJ, tK, tL, tM, tN, em, tO, tP, tQ, j8, j9, tR int32
	var en, tS, bA, bB, bC, bD, tT, ka, eo, H, ep, ax, kb, eq, kc, kd int32
	var bE, bF, ke, kf, tU, kg, kh, er, tV, ki, tW, tX, tY, tZ, t0, es int32
	var t1, t2, t3, bG, et, kj, t4, t5, t6, t7, t8, t9, ua, kk, ub, uc int32
	var eu, ud, kl, ue, uf, km, ug, uh, ui, uj, uk, ul, um, ev, un, uo int32
	var up, kn, uq, bH, ur, us, ko, ut, uu, uv, uw, ux, ew, uy, uz, uA int32
	var bI, ex, kp, uB, uC, uD, uE, uF, uG, uH, kq, uI, uJ, ey, uK, kr int32
	var ks, uL, uM, kt, uN, uO, uP, uQ, uR, uS, uT, ez, uU, uV, uW, ku int32
	var uX, eA, uY, bJ, kv, bK, ay, uZ, kw, kx, bL, eB, u0, eC, eD, eE int32
	var ky, kz, eF, bM, bN, u1, kA, u2, u3, u4, u5, u6, eG, u7, u8, u9 int32
	var bO, eH, kB, va, vb, vc, vd, ve, vf, vg, kC, vh, vi, eI, vj, kD int32
	var vk, vl, kE, vm, vn, vo, vp, vq, vr, vs, eJ, vt, vu, vv, kF, vw int32
	var bP, vx, vy, kG, vz, vA, vB, vC, vD, eK, vE, vF, vG, bQ, eL, kH int32
	var vH, vI, vJ, vK, vL, vM, vN, kI, vO, vP, eM, vQ, kJ, kK, vR, vS int32
	var kL, vT, vU, vV, vW, vX, vY, vZ, eN, v0, v1, v2, kM, v3, eO, v4 int32
	var D, kN, kO, I, v5, eP, v6, kP, kQ, kR, bR, bS, v7, kS, v8, v9 int32
	var wa, wb, wc, eQ, wd, we, wf, bT, eR, kT, wg, wh, wi, wj, wk, wl int32
	var wm, kU, wn, wo, eS, wp, kV, wq, wr, kW, ws, wt, wu, wv, ww, wx int32
	var wy, eT, wz, wA, wB, kX, wC, bU, wD, wE, kY, wF, wG, wH, wI, wJ int32
	var eU, wK, wL, wM, bV, eV, kZ, wN, wO, wP, wQ, wR, wS, wT, k0, wU int32
	var wV, eW, wW, k1, k2, wX, wY, k3, wZ, w0, w1, w2, w3, w4, w5, eX int32
	var w6, w7, w8, k4, w9, eY, xa, J, k5, az, aA, xb, k6, eZ, K, e0 int32
	var aB, k7, e1, k8, k9, bW, bX, la, lb, xc, e2, bY, xd, lc, xe, xf int32
	var xg, xh, xi, e3, xj, xk, xl, bZ, e4, ld, xm, xn, xo, xp, xq, xr int32
	var xs, le, xt, xu, e5, xv, lf, xw, xx, lg, xy, xz, xA, xB, xC, xD int32
	var xE, e6, xF, xG, xH, lh, xI, b0, xJ, xK, li, xL, xM, xN, xO, xP int32
	var e7, xQ, xR, xS, b1, e8, lj, xT, xU, xV, xW, xX, xY, xZ, lk, x0 int32
	var x1, e9, x2, ll, lm, x3, x4, ln, x5, x6, x7, x8, x9, ya, yb, fa int32
	var yc, yd, ye, lo, yf, fb, yg, aC, b2, lp, aD, yh, yi, b3, lq, b4 int32
	var b5, yj, lr, yk, yl, ym, yn, yo, fc, yp, yq, yr, b6, fd, ls, ys int32
	var yt, yu, yv, yw, yx, yy, lt, yz, yA, fe, yB, lu, yC, yD, lv, yE int32
	var yF, yG, yH, yI, yJ, yK, ff, yL, yM, yN, lw, yO, b7, yP, yQ, lx int32
	var yR, yS, yT, yU, yV, fg, yW, yX, yY, b8, fh, ly, yZ, y0, y1, y2 int32
	var y3, y4, y5, lz, y6, y7, fi, y8, lA, lB, y9, za, lC, zb, zc, zd int32
	var ze, zf, zg, zh, fj, zi, zj, zk, lD, zl, fk, zm, L, lE, aE, aF int32
	var zn, lF, fl, N, fm, aG, lG, fn, lH, lI, b9, ca, lJ, lK, zo, fo int32
	var cb, zp, lL, zq, zr, zs, zt, zu, fp, zv, zw, zx, cc, fq, lM, zy int32
	var zz, zA, zB, zC, zD, zE, lN, zF, zG, fr, zH, lO, zI, zJ, lP, zK int32
	var zL, zM, zN, zO, zP, zQ, fs, zR, zS, zT, lQ, zU, cd, zV, zW, lR int32
	var zX, zY, zZ, z0, z1, ft, z2, z3, z4, ce, fu, lS, z5, z6, z7, z8 int32
	var z9, Aa, Ab, lT, Ac, Ad, fv, Ae, lU, lV, Af, Ag, lW, Ah, Ai, Aj int32
	var Ak, Al, Am, An, fw, Ao, Ap, Aq, lX, Ar, fx, As, O, lY, aH, aI int32
	var At, lZ, fy, P, fz, aJ, l3, fA, l4, l5, cf, cg, l6, l7, Au, fB int32
	var ch, Av, l8, Aw, Ax, Ay, Az, AA, fC, AB, AC, AD, ci, fD, l9, AE int32
	var AF, AG, AH, AI, AJ, AK, ma, AL, AM, fE, AN, mb, AO, AP, mc, AQ int32
	var AR, AS, AT, AU, AV, AW, fF, AX, AY, AZ, md, A0, cj, A1, A2, me int32
	var A3, A4, A5, A6, A7, fG, A8, A9, Ba, ck, fH, mf, Bb, Bc, Bd, Be int32
	var Bf, Bg, Bh, mg, Bi, Bj, fI, Bk, mh, mi, Bl, Bm, mj, Bn, Bo, Bp int32
	var Bq, Br, Bs, Bt, fJ, Bu, Bv, Bw, mk, Bx, fK, By, Q, ml, aK, aL int32
	var Bz, mm, fL, R, fM, aM, mn, fN, mo, mp, cl, cm, mq, mr, BA, fO int32
	var cn, BB, ms, BC, BD, BE, BF, BG, fP, BH, BI, BJ, co, fQ, mt, BK int32
	var BL, BM, BN, BO, BP, BQ, mu, BR, BS, fR, BT, mv, BU, BV, mw, BW int32
	var BX, BY, BZ, B0, B1, B2, fS, B3, B4, B5, mx, B6, cp, B7, B8, my int32
	var B9, Ca, Cb, Cc, Cd, fT, Ce, Cf, Cg, cq, fU, mz, Ch, Ci, Cj, Ck int32
	var Cl, Cm, Cn, mA, Co, Cp, fV, Cq, mB, mC, Cr, Cs, mD, Ct, Cu, Cv int32
	var Cw, Cx, Cy, Cz, fW, CA, CB, CC, mE, CD, fX, CE, S, mF, mG, aN int32
	var CF, mH, mI, fY, T, fZ, aO, mJ, f0, mK, mL, cr, cs, mM, mN, CG int32
	var f1, ct, cu, CH, mO, CI, CJ, CK, CL, CM, f2, CN, CO, CP, cv, f3 int32
	var mP, CQ, CR, CS, CT, CU, CV, CW, mQ, CX, CY, f4, CZ, mR, C0, C1 int32
	var mS, C2, C3, C4, C5, C6, C7, C8, f5, C9, Da, Db, mT, Dc, cw, Dd int32
	var De, mU, Df, Dg, Dh, Di, Dj, f6, Dk, Dl, Dm, cx, f7, mV, Dn, Do int32
	var Dp, Dq, Dr, Ds, Dt, mW, Du, Dv, f8, Dw, mX, mY, Dx, Dy, mZ, Dz int32
	var DA, DB, DC, DD, DE, DF, f9, DG, DH, DI, m0, DJ, ga, DK, U, m1 int32
	var aP, aQ, DL, m2, gb, V, gc, aR, m3, gd, m4, m5, cy, cz, m6, m7 int32
	var DM, ge, cA, DN, m8, DO, DP, DQ, DR, DS, gf, DT, DU, DV, cB, gg int32
	var m9, DW, DX, DY, DZ, D0, D1, D2, na, D3, D4, gh, D5, nb, D6, D7 int32
	var nc, D8, D9, Ea, Eb, Ec, Ed, Ee, gi, Ef, Eg, Eh, nd, Ei, cC, Ej int32
	var Ek, ne, El, Em, En, Eo, Ep, gj, Eq, Er, Es, cD, gk, nf, Et, Eu int32
	var Ev, Ew, Ex, Ey, Ez, ng, EA, EB, gl, EC, nh, ni, ED, EE, nj, EF int32
	var EG, EH, EI, EJ, EK, EL, gm, EM, EN, EO, nk, EP, gn, EQ, W, nl int32
	var aS, aT, ER, nm, gp, X, gq, aU, nn, gr, no, np, cE, cF, nq, nr int32
	var ES, gs, cG, ET, ns, EU, EV, EW, EX, EY, gt, EZ, E0, E1, cH, gu int32
	var nt, E2, E3, E4, E5, E6, E7, E8, nu, E9, Fa, gv, Fb, nv, Fc, Fd int32
	var nw, Fe, Ff, Fg, Fh, Fi, Fj, Fk, gw, Fl, Fm, Fn, nx, Fo, cI, Fp int32
	var Fq, ny, Fr, Fs, Ft, Fu, Fv, gx, Fw, Fx, Fy, cJ, gy, nz, Fz, FA int32
	var FB, FC, FD, FE, FF, nA, FG, FH, gz, FI, nB, nC, FJ, FK, nD, FL int32
	var FM, FN, FO, FP, FQ, FR, gA, FS, FT, FU, nE, FV, gB, FW, r, p int32
	var aV, o, FX, aW, FY, nF, gC, Y, gD, aX, nG, gE, nH, nI, cK, cL int32
	var nJ, nK, FZ, gF, cM, F0, nL, F1, F2, F3, F4, F5, gG, F6, F7, F8 int32
	var cN, gH, nM, F9, Ga, Gb, Gc, Gd, Ge, Gf, nN, Gg, Gh, gI, Gi, nO int32
	var Gj, Gk, nP, Gl, Gm, Gn, Go, Gp, Gq, Gr, gJ, Gs, Gt, Gu, nQ, Gv int32
	var cO, Gw, Gx, nR, Gy, Gz, GA, GB, GC, gK, GD, GE, GF, cP, gL, nS int32
	var GG, GH, GI, GJ, GK, GL, GM, nT, GN, GO, gM, GP, nU, nV, GQ, GR int32
	var nW, GS, GT, GU, GV, GW, GX, GY, gN, GZ, G0, G3, nX, G4, gO, G5 int32
	var Z, nY, G6, nZ, gP, aa, gQ, aY, n0, gR, n1, n2, cQ, cR, n3, n4 int32
	var G7, gS, cS, G8, n5, G9, Ha, Hb, Hc, Hd, gT, He, Hf, Hg, cT, gU int32
	var n6, Hh, Hi, Hj, Hk, Hl, Hm, Hn, n7, Ho, Hp, gV, Hq, n8, Hr, Hs int32
	var n9, Ht, Hu, Hv, Hw, Hx, Hy, Hz, gW, HA, HB, HC, oa, HD, cU, HE int32
	var HF, ob, HG, HH, HI, HJ, HK, gX, HL, HM, HN, cV, gY, oc, HO, HP int32
	var HQ, HR, HS, HT, HU, od, HV, HW, gZ, HX, oe, of, HY, HZ, og, H0 int32
	var H1, H2, H3, H4, H5, H6, g0, H7, H8, H9, oh, Ia, g1, Ib, ab, oi int32
	var Ic, oj, g2, ac, g3, aZ, ok, g4, ol, om, cW, cX, on, oo, Id, a0 int32
	var Ie, op, If, oq, Ig, Ih, Ii, Ij, Ik, g5, Il, Im, In, cY, g6, or int32
	var Io, Ip, Iq, Ir, Is, It, Iu, os, Iv, Iw, g7, Ix, ot, Iy, Iz, ou int32
	var IA, IB, IC, ID, IE, IF, IG, g8, IH, II, IJ, ov, IK, cZ, IL, IM int32
	var ow, IN, IO, IP, IQ, IR, g9, IS, IT, IU, c0, ha, ox, IV, IW, IX int32
	var IY, IZ, I0, I1, oy, I2, I3, hb, I4, oz, oA, I5, I6, oB, I7, I8 int32
	var I9, Ja, Jb, Jc, Jd, hc, Je, Jf, Jg, oC, Jh, hd, Ji, ad, Jj, oD int32
	var he, ae, hf, a1, oE, hg, oF, oG, c1, c2, oH, oI, Jk, a2, Jl, oJ int32
	var Jm, oK, Jn, Jo, Jp, Jq, Jr, hh, Js, Jt, Ju, c3, hi, oL, Jv, Jw int32
	var Jx, Jy, Jz, JA, JB, oM, JC, JD, hj, JE, oN, JF, JG, oO, JH, JI int32
	var JJ, JK, JL, JM, JN, hk, JO, JP, JQ, oP, JR, c4, JS, JT, oQ, JU int32
	var JV, JW, JX, JY, hl, JZ, J0, J1, c5, hm, oR, J2, J3, J4, J5, J6 int32
	var J7, J8, oS, J9, Ka, hn, Kb, oT, oU, Kc, Kd, oV, Ke, Kf, Kg, Kh int32
	var Ki, Kj, Kk, ho, Kl, Km, Kn, oW, Ko, hp, Kp, af, Kq, oX, hq, ag int32
	var hr, a3, oY, hs, oZ, o0, c6, c7, o1, o2, Kr, ht, c8, Ks, o3, Kt int32
	var Ku, Kv, Kw, Kx, hu, Ky, Kz, KA, c9, hv, o4, KB, KC, KD, KE, KF int32
	var KG, KH, o5, KI, KJ, hw, KK, o6, KL, KM, o7, KN, KO, KP, KQ, KR int32
	var KS, KT, hx, KU, KV, KW, o8, KX, da, KY, KZ, o9, K0, K1, K2, K3 int32
	var K4, hy, K5, K6, K7, db, hz, pa, K8, K9, La, Lb, Lc, Ld, Le, pb int32
	var Lf, Lg, hA, Lh, pc, pd, Li, Lj, pe, Lk, Ll, Lm, Ln, Lo, Lp, Lq int32
	var hB, Lr, Ls, Lt, pf, Lu, hC, Lv, ah, pg, a4, a5, Lw, ph, hD, ai int32
	var hE, a6, pi, hF, pj, pk, dc, dd, pl, pm, Lx, pn, po, pp, de, Ly int32
	var pq, Lz, LA, LB, LC, LD, hG, LE, LF, LG, df, hH, pr, LH, LI, LJ int32
	var LK, LL, LM, LN, ps, LO, LP, hI, LQ, pt, LR, LS, pu, LT, LU, LV int32
	var LW, LX, LY, LZ, hJ, L0, L2, L6, pv, L9, dg, Ma, Mb, pw, Mc, Md int32
	var Me, Mf, Mg, hK, Mh, Mi, Mj, dh, hL, px, Mk, Ml, Mm, Mn, Mo, Mp int32
	var Mq, py, Mr, Ms, hM, Mt, pz, pA, Mu, Mv, pB, Mw, Mx, My, Mz, MA int32
	var MB, MC, hN, MD, ME, MF, pC, MG, hO, MH, a7, pD, hP, hQ, MI, pE int32
	var hR, aj, hS, a8, pF, hT, pG, pH, di, dj, pI, hU, pJ, MJ, pK, pL int32
	var y, z, dk, s, A, MK, ML, pM, hV, ak, hW, a9, pN, hX, pO, pP int32
	var dl, dm, pQ, pR, MM, hY, dn, MN, pS, MO, MP, MQ, MR, MS, hZ, MT int32
	var MU, MV, do, h0, pT, MW, MX, MY, MZ, M0, M1, M2, pU, M3, M4, h1 int32
	var M5, pV, M6, M7, pW, M8, M9, Na, Nb, Nc, Nd, Ne, h2, Nf, Ng, Nh int32
	var pX, Ni, dp, Nj, Nk, pY, Nl, Nm, Nn, No, Np, h3, Nq, Nr, Ns, dq int32
	var h4, pZ, Nt, Nu, Nv, Nw, Nx, Ny, Nz, p0, NA, NB, h5, NC, p1, p2 int32
	var ND, NE, p3, NF, NG, NH, NI, NJ, NK, NL, h6, NM, NN, NO, p4, NP int32
	var h7, NQ, h8, dr, ds, dt, du, NR, p5, NS, NT, NU, NV, NW, h9, NX int32
	var NY, NZ, dv, ia, p6, N0, N1, N2, N3, N4, N5, N6, p7, N7, N8, ib int32
	var N9, p8, Oa, Ob, p9, Oc, Od, Oe, Of, Og, Oh, Oi, ic, Oj, Ok, Ol int32
	var qa, Om, dw, On, Oo, qb, Op, Oq, Or, Os, Ot, id, Ou, Ov, Ow, dx int32
	var ie, qc, Ox, Oy, Oz, OA, OB, OC, OD, qd, OE, OF, ig, OG, qe, qf int32
	var OH, OI, qg, OJ, OK, OL, OM, ON, OO, OP, ih, OQ, OR, OS, qh, OT int32
	var ii, OU, ij, dy, qi, ik, qj, OV, qk, dz, ba, il, bb, dA, OW, ql int32
	var qm, qn, qo, al, qp, bc, bd, be, OX, qq, im, am, in, bf, qr, io int32
	var qs, qt, dB, dC, qu, qv, OY, ip, dD, OZ, qw, O0, O1, O2, O3, O4 int32
	var iq, O5, O6, O7, dE, ir, qx, O8, O9, Pa, Pb, Pc, Pd, Pe, qy, Pf int32
	var Pg, is, Ph, qz, Pi, Pj, qA, Pk, Pl, Pm, Pn, Po, Pp, Pq, it, Pr int32
	var Ps, Pt, qB, Pu, dF, Pv, Pw, qC, Px, Py, Pz, PA, PB, iu, PC, PD int32
	var PE, dG, iv, qD, PF, PG, PH, PI, PJ, PK, PL, qE, PM, PN, iw, PO int32
	var qF, qG, PP, PQ, qH, PR, PS, PT, PU, PV, PW, PX, ix, PY, PZ, P0 int32
	var qI, P1, iy, P2, B, iz, t, u, v, P3, dH, P4, qJ, iA, an, iB int32
	var bg, qK, iC, qL, qM, dI, dJ, qN, qO, P5, iD, dK, P6, qP, P7, P8 int32
	var P9, Qa, Qb, iE, Qc, Qd, Qe, dL, iF, qQ, Qf, Qg, Qh, Qi, Qj, Qk int32
	var Ql, qR, Qm, Qn, iG, Qo, qS, Qp, Qq, qT, Qr, Qs, Qt, Qu, Qv, Qw int32
	var Qx, iH, Qy, Qz, QA, qU, QB, dM, QC, QD, qV, QE, QF, QG, QH, QI int32
	var iI, QJ, QK, QL, dN, iJ, qW, QM, QN, QO, QP, QQ, QR, QS, qX, QT int32
	var QU, iK, QV, qY, qZ, QW, QX, q0, QY, QZ, Q0, Q1, Q2, Q3, Q4, iL int32
	var Q5, Q6, Q7, q1, Q8, iM, Q9, ao, iN, Ra, bh, Rb, q2, iO, ap, iP int32
	var bi, q3, iQ, q4, q5, dO, dP, q6, q7, Rc, q8, q9, iR, Rd, ra, Re int32
	var Rf, Rg, Rh, Ri, iS, Rj, Rk, Rl, dQ, iT, rb, Rm, Rn, Ro, Rp, Rq int32
	var Rr, Rs, rc, Rt, Ru, iU, Rv, rd, Rw, Rx, re, Ry, Rz, RA, RB, RC int32
	var RD, RE, iV, RF, RG, RH, rf, RI, dR, RJ, RK, rg, RL, RM, RN, RO int32
	var RP, iW, RQ, RR, RS, dS, iX, rh, RT, RU, RV, RW, RX, RY, RZ, ri int32
	var R0, R1, iY, R2, rj, rk, R3, R4, rl, R5, R6, R7, R8, R9, Sa, Sb int32
	var iZ, Sc, Sd, Se, rm, Sf, i0, Sg, dT, Sh, i1, rn, i2, aq, i3, bj int32
	var ro, i4, rp, rq, dU, dV, rr, rs, Si, rt, i5, dW, Sj, ru, Sk, Sl int32
	var Sm, Sn, So, i6, Sp, Sq, Sr, dX, i7, rv, Ss, St, Su, Sv, Sw, Sx int32
	var Sy, rw, Sz, SA, i8, SB, rx, SC, SD, ry, SE, SF, SG, SH, SI, SJ int32
	var SK, i9, SL, SM, SN, rz, SO, dY, SP, SQ, rA, SR, SS, ST, SU, SV int32
	var ja, SW, SX, SY, dZ, jb, rB, SZ, S0, S1, S2, S3, S4, S5, rC, S6 int32
	var S7, jc, S8, rD, rE, S9, Ta, rF, Tb, Tc, Td, Te, Tf, Tg, Th, jd int32
	var Ti, Tj, Tk, rG, Tl, je, Tm, ar, rH, bk, bl, bm, Tn, rI, jf, as int32
	var jg, bn, rJ, jh, rK, rL, d0, d1, rM, rN, To, E, Tp, rO, Tq, rP int32
	var Tr, Ts, Tt, Tu, Tv, ji, Tw, Tx, Ty, d2, jj, rQ, Tz, TA, TB, TC int32
	var TD, TE, TF, rR, TG, TH, jk, TI, rS, TJ, TK, rT, TL, TM, TN, TO int32
	var TP, TQ, TR, jl, TS, TT, TU, rU, TV, d3, TW, TX, rV, TY, TZ, T0 int32
	var T1, T2, jm, T3, T4, T5, d4, jn, rW, T6, T7, T8, T9, Ua, Ub, Uc int32
	var rX, Ud, Ue, jo, Uf, rY, rZ, Ug, Uh, r0, Ui, Uj, Uk, Ul, Um, Un int32
	var Uo, jp, Up, Uq, Ur, r1, Us, jq, Ut, d5, Uu, r2, jr, at, js, bo int32
	var r3, jt, r4, r5, d6, d7, r6, r7, Uv, r8, r9, ju, Uw, sa, Ux, Uy int32
	var Uz, UA, UB, jv, UC, UD, UE, d8, jw, sb, UF, UG, UH, UI, UJ, UK int32
	var UL, sc, UM, UN, jx, UO, sd, UP, UQ, se, UR, US, UT, UU, UV, UW int32
	var UX, jy, UY, UZ, U0, sf, U1, jz, U2, U3, sg, U4, U5, U6, U7, U8 int32
	var jA, U9, Va, Vb, d9, jB, sh, Vc, Vd, Ve, Vf, Vg, Vh, Vi, si, Vj int32
	var Vk, jC, Vl, sj, sk, Vm, Vn, sl, Vo, Vp, Vq, Vr, Vs, Vt, Vu, jD int32
	var Vv, Vw, Vx, sm, Vy, sn, jE, Vz, d, e, f, g, h, i, VA, VB int32
	var VC, VD, VE, VF, F, VG, VH, VI int32
	au = 0
	so = m.G1
	if so == 2 {
		goto aH
	}
	n = l0
	k = l1
	l = l2
	jF = au
	jG = au
	jH = au
	jI = au
aI:
	sA = m.G1
	if sA == 2 {
		goto aJ
	}
	c = au
aK:
	sH = m.G1
	if sH == 0 {
		goto aL
	}
	w = jF
	q = jG
	x = jH
	j = jI
aM:
	sN = m.G1
	if sN == 0 {
		goto aN
	}
	bu = w
	bv = q
	bw = x
aO:
	sP = m.G1
	jV = 0
	if base.B2i32(sP == jV)|base.B2i32(c == jV) != 0 {
		goto aP
	}
	by = n
aQ:
	tl = m.G1
	if tl == 0 {
		goto aR
	}
aS:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(c == 1) != 0 {
		goto aT
	}
	en = by
aU:
	tS = m.G1
	if tS == 0 {
		goto aV
	}
	bA = en
	bB = bu
	bC = bv
	bD = bw
aW:
	tT = m.G1
	if tT == 0 {
		goto aX
	}
	er = bA
aY:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(c == 2) != 0 {
		goto aZ
	}
	bH = er
a0:
	ur = m.G1
	if ur == 0 {
		goto a1
	}
a2:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(c == 3) != 0 {
		goto a3
	}
	eA = bH
a4:
	uY = m.G1
	if uY == 0 {
		goto a5
	}
	bJ = eA
	kv = bB
	bK = bC
	ay = bD
a6:
	uZ = m.G1
	if uZ == 0 {
		goto a7
	}
	eF = bJ
	bM = kv
	bN = ay
a8:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(c == 4) != 0 {
		goto a9
	}
	bP = eF
ba:
	vx = m.G1
	if vx == 0 {
		goto bb
	}
bc:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(c == 5) != 0 {
		goto bd
	}
	eO = bP
be:
	v4 = m.G1
	if v4 == 0 {
		goto bf
	}
	D = eO
	kN = bM
	kO = bK
	I = bN
bg:
	v5 = m.G1
	if v5 == 0 {
		goto bh
	}
	bR = kN
	bS = kO
bi:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(c == 6) != 0 {
		goto bj
	}
	bU = D
bk:
	wD = m.G1
	if wD == 0 {
		goto bl
	}
bm:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(c == 7) != 0 {
		goto bn
	}
	eY = bU
bo:
	xa = m.G1
	if xa == 0 {
		goto bp
	}
	J = eY
	k5 = bR
	az = bS
	aA = I
bq:
	xb = m.G1
	if xb == 0 {
		goto br
	}
	bY = k5
bs:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(c == 8) != 0 {
		goto bt
	}
	b0 = J
bu:
	xJ = m.G1
	if xJ == 0 {
		goto bv
	}
bw:
	xK = m.G1
	if base.B2i32(xK == 0)|base.B2i32(c == 9) != 0 {
		goto bx
	}
	fb = b0
by:
	yg = m.G1
	if yg == 0 {
		goto bz
	}
	aC = fb
	b2 = bY
	lp = az
	aD = aA
bA:
	yh = m.G1
	if yh == 0 {
		goto bB
	}
	b4 = b2
	b5 = lp
bC:
	yj = m.G1
	if base.B2i32(yj == 0)|base.B2i32(c == 10) != 0 {
		goto bD
	}
	b7 = aC
bE:
	yP = m.G1
	if yP == 0 {
		goto bF
	}
bG:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(c == 11) != 0 {
		goto bH
	}
	fk = b7
bI:
	zm = m.G1
	if zm == 0 {
		goto bJ
	}
	L = fk
	lE = b4
	aE = b5
	aF = aD
bK:
	zn = m.G1
	if zn == 0 {
		goto bL
	}
	cb = lE
bM:
	zp = m.G1
	if base.B2i32(zp == 0)|base.B2i32(c == 12) != 0 {
		goto bN
	}
	cd = L
bO:
	zV = m.G1
	if zV == 0 {
		goto bP
	}
bQ:
	zW = m.G1
	if base.B2i32(zW == 0)|base.B2i32(c == 13) != 0 {
		goto bR
	}
	fx = cd
bS:
	As = m.G1
	if As == 0 {
		goto bT
	}
	O = fx
	lY = cb
	aH = aE
	aI = aF
bU:
	At = m.G1
	if At == 0 {
		goto bV
	}
	ch = lY
bW:
	Av = m.G1
	if base.B2i32(Av == 0)|base.B2i32(c == 14) != 0 {
		goto bX
	}
	cj = O
bY:
	A1 = m.G1
	if A1 == 0 {
		goto bZ
	}
b0:
	A2 = m.G1
	if base.B2i32(A2 == 0)|base.B2i32(c == 15) != 0 {
		goto b1
	}
	fK = cj
b2:
	By = m.G1
	if By == 0 {
		goto b3
	}
	Q = fK
	ml = ch
	aK = aH
	aL = aI
b4:
	Bz = m.G1
	if Bz == 0 {
		goto b5
	}
	cn = ml
b6:
	BB = m.G1
	if base.B2i32(BB == 0)|base.B2i32(c == 16) != 0 {
		goto b7
	}
	cp = Q
b8:
	B7 = m.G1
	if B7 == 0 {
		goto b9
	}
ca:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(c == 17) != 0 {
		goto cb
	}
	fX = cp
cc:
	CE = m.G1
	if CE == 0 {
		goto cd
	}
	S = fX
	mF = cn
	mG = aK
	aN = aL
ce:
	CF = m.G1
	if CF == 0 {
		goto cf
	}
	ct = mF
	cu = mG
cg:
	CH = m.G1
	if base.B2i32(CH == 0)|base.B2i32(c == 18) != 0 {
		goto ch
	}
	cw = S
ci:
	Dd = m.G1
	if Dd == 0 {
		goto cj
	}
ck:
	De = m.G1
	if base.B2i32(De == 0)|base.B2i32(c == 19) != 0 {
		goto cl
	}
	ga = cw
cm:
	DK = m.G1
	if DK == 0 {
		goto cn
	}
	U = ga
	m1 = ct
	aP = cu
	aQ = aN
co:
	DL = m.G1
	if DL == 0 {
		goto cp
	}
	cA = m1
cq:
	DN = m.G1
	if base.B2i32(DN == 0)|base.B2i32(c == 20) != 0 {
		goto cr
	}
	cC = U
cs:
	Ej = m.G1
	if Ej == 0 {
		goto ct
	}
cu:
	Ek = m.G1
	if base.B2i32(Ek == 0)|base.B2i32(c == 21) != 0 {
		goto cv
	}
	gn = cC
cw:
	EQ = m.G1
	if EQ == 0 {
		goto cx
	}
	W = gn
	nl = cA
	aS = aP
	aT = aQ
cy:
	ER = m.G1
	if ER == 0 {
		goto cz
	}
	cG = nl
cA:
	ET = m.G1
	if base.B2i32(ET == 0)|base.B2i32(c == 22) != 0 {
		goto cB
	}
	cI = W
cC:
	Fp = m.G1
	if Fp == 0 {
		goto cD
	}
cE:
	Fq = m.G1
	if base.B2i32(Fq == 0)|base.B2i32(c == 23) != 0 {
		goto cF
	}
	gB = cI
cG:
	FW = m.G1
	if FW == 0 {
		goto cH
	}
	r = gB
	p = cG
	aV = aS
	o = aT
b:
	FX = m.G1
	if FX != 0 {
		goto cI
	}
	aW = o - 6
cJ:
	FY = m.G1
	if FY == 0 {
		goto cK
	}
	cM = aW
cL:
	F0 = m.G1
	if base.B2i32(F0 == 0)|base.B2i32(c == 24) != 0 {
		goto cM
	}
	cO = r
cN:
	Gw = m.G1
	if Gw == 0 {
		goto cO
	}
cP:
	Gx = m.G1
	if base.B2i32(Gx == 0)|base.B2i32(c == 25) != 0 {
		goto cQ
	}
	gO = cO
cR:
	G5 = m.G1
	if G5 == 0 {
		goto cS
	}
	Z = gO
	nY = cM
cT:
	G6 = m.G1
	if G6 == 0 {
		goto cU
	}
	cS = nY
cV:
	G8 = m.G1
	if base.B2i32(G8 == 0)|base.B2i32(c == 26) != 0 {
		goto cW
	}
	cU = Z
cX:
	HE = m.G1
	if HE == 0 {
		goto cY
	}
cZ:
	HF = m.G1
	if base.B2i32(HF == 0)|base.B2i32(c == 27) != 0 {
		goto c0
	}
	g1 = cU
c1:
	Ib = m.G1
	if Ib == 0 {
		goto c2
	}
	ab = g1
	oi = cS
c3:
	Ic = m.G1
	if Ic == 0 {
		goto c4
	}
	a0 = oi
c5:
	Ie = m.G1
	if a0 != 0 {
		goto c6
	}
	op = 1
c7:
	if op != 0 {
		goto c8
	}
	ad = ab
c9:
	Jj = m.G1
	if Jj == 0 {
		goto da
	}
	a2 = a0
db:
	Jl = m.G1
	if a2 != 0 {
		goto dc
	}
	oJ = 1
dd:
	if oJ != 0 {
		goto de
	}
	af = ad
df:
	Kq = m.G1
	if Kq == 0 {
		goto dg
	}
	c8 = a2
dh:
	Ks = m.G1
	if base.B2i32(Ks == 0)|base.B2i32(c == 32) != 0 {
		goto di
	}
	da = af
dj:
	KY = m.G1
	if KY == 0 {
		goto dk
	}
dl:
	KZ = m.G1
	if base.B2i32(KZ == 0)|base.B2i32(c == 33) != 0 {
		goto dm
	}
	hC = da
dn:
	Lv = m.G1
	if Lv == 0 {
		goto do
	}
	ah = hC
	pg = p
	a4 = c8
	a5 = o
dp:
	Lw = m.G1
	if Lw == 0 {
		goto dq
	}
	de = pg
dr:
	Ly = m.G1
	if base.B2i32(Ly == 0)|base.B2i32(c == 34) != 0 {
		goto ds
	}
	dg = ah
dt:
	Ma = m.G1
	if Ma == 0 {
		goto du
	}
dv:
	Mb = m.G1
	if base.B2i32(Mb == 0)|base.B2i32(c == 35) != 0 {
		goto dw
	}
	hO = dg
dx:
	MH = m.G1
	if MH == 0 {
		goto dy
	}
	a7 = hO
	pD = de
	hP = a4
	hQ = a5
dz:
	MI = m.G1
	if MI == 0 {
		goto dA
	}
	pK = pD
	pL = j
dB:
	y = a7
	z = pK
	dk = hP
	s = hQ
	A = pL
e:
	MK = m.G1
	if MK == 0 {
		goto dC
	}
	dn = dk
dD:
	MN = m.G1
	if base.B2i32(MN == 0)|base.B2i32(c == 36) != 0 {
		goto dE
	}
	dp = y
dF:
	Nj = m.G1
	if Nj == 0 {
		goto dG
	}
dH:
	Nk = m.G1
	if base.B2i32(Nk == 0)|base.B2i32(c == 37) != 0 {
		goto dI
	}
	h7 = dp
dJ:
	NQ = m.G1
	if NQ == 0 {
		goto dK
	}
	h8 = h7
	dr = z
	ds = dn
	dt = s
	du = A
dL:
	NR = m.G1
	if base.B2i32(NR == 0)|base.B2i32(c == 38) != 0 {
		goto dM
	}
	dw = h8
dN:
	On = m.G1
	if On == 0 {
		goto dO
	}
dP:
	Oo = m.G1
	if base.B2i32(Oo == 0)|base.B2i32(c == 39) != 0 {
		goto dQ
	}
	ii = dw
dR:
	OU = m.G1
	if OU == 0 {
		goto dS
	}
	ij = ii
	dy = dr
	qi = ds
	ik = dt
	qj = du
dT:
	OV = m.G1
	if OV == 0 {
		goto dU
	}
	dz = ij
	ba = dy
	il = qi
	bb = ik
	dA = qj
B:
	OW = m.G1
	if OW == 0 {
		goto dV
	}
	qn = ba
	qo = il
dW:
	al = dz
	qp = qn
	bc = qo
	bd = bb
	be = dA
dX:
	OX = m.G1
	if OX == 0 {
		goto dY
	}
	dD = qp
dZ:
	OZ = m.G1
	if base.B2i32(OZ == 0)|base.B2i32(c == 40) != 0 {
		goto d0
	}
	dF = al
d1:
	Pv = m.G1
	if Pv == 0 {
		goto d2
	}
d3:
	Pw = m.G1
	if base.B2i32(Pw == 0)|base.B2i32(c == 41) != 0 {
		goto d4
	}
	iy = dF
d5:
	P2 = m.G1
	if P2 == 0 {
		goto d6
	}
	B = iy
	iz = dD
	t = bc
	u = bd
	v = be
C:
	P3 = m.G1
	if P3 != 0 {
		goto d7
	}
	dH = base.B2i32(v == 0)
d8:
	P4 = m.G1
	if P4 == 0 {
		goto d9
	}
	dK = dH
ea:
	P6 = m.G1
	if base.B2i32(P6 == 0)|base.B2i32(c == 42) != 0 {
		goto eb
	}
	dM = B
ec:
	QC = m.G1
	if QC == 0 {
		goto ed
	}
ee:
	QD = m.G1
	if base.B2i32(QD == 0)|base.B2i32(c == 43) != 0 {
		goto ef
	}
	iM = dM
eg:
	Q9 = m.G1
	if Q9 == 0 {
		goto eh
	}
	ao = iM
	iN = dK
D:
	Ra = m.G1
	if Ra != 0 {
		goto ei
	}
	bh = base.B2i32(t == 0)
ej:
	Rb = m.G1
	if Rb == 0 {
		goto ek
	}
	iR = ao
el:
	Rd = m.G1
	if base.B2i32(Rd == 0)|base.B2i32(c == 44) != 0 {
		goto em
	}
	dR = iR
en:
	RJ = m.G1
	if RJ == 0 {
		goto eo
	}
ep:
	RK = m.G1
	if base.B2i32(RK == 0)|base.B2i32(c == 45) != 0 {
		goto eq
	}
	i0 = dR
er:
	Sg = m.G1
	if Sg == 0 {
		goto es
	}
	dT = i0
et:
	Sh = m.G1
	if Sh == 0 {
		goto eu
	}
	i5 = dT
	dW = bh
ev:
	Sj = m.G1
	if base.B2i32(Sj == 0)|base.B2i32(c == 46) != 0 {
		goto ew
	}
	dY = i5
ex:
	SP = m.G1
	if SP == 0 {
		goto ey
	}
ez:
	SQ = m.G1
	if base.B2i32(SQ == 0)|base.B2i32(c == 47) != 0 {
		goto eA
	}
	je = dY
eB:
	Tm = m.G1
	if Tm == 0 {
		goto eC
	}
	ar = je
	rH = dW
	bk = t
	bl = u
	bm = v
eD:
	Tn = m.G1
	if Tn == 0 {
		goto eE
	}
	E = rH
eF:
	Tp = m.G1
	if E != 0 {
		goto eG
	}
	rO = 1
eH:
	if rO != 0 {
		goto eI
	}
	d5 = ar
eJ:
	Uu = m.G1
	if Uu == 0 {
		goto eK
	}
	ju = d5
eL:
	Uw = m.G1
	if base.B2i32(Uw == 0)|base.B2i32(c == 50) != 0 {
		goto eM
	}
	jz = ju
eN:
	U2 = m.G1
	if U2 == 0 {
		goto eO
	}
eP:
	U3 = m.G1
	if base.B2i32(U3 == 0)|base.B2i32(c == 51) != 0 {
		goto eQ
	}
	sn = E
eR:
	jE = sn
E:
	Vz = m.G1
	if Vz == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 28
	ss = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(C)))
	su = *(*int32)(unsafe.Add(a, uint32(C)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(C)+16))
	sx = *(*int32)(unsafe.Add(a, uint32(C)+20))
	sy = *(*int32)(unsafe.Add(a, uint32(C)+24))
	sz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = st
	k = sz
	l = su
	jF = sv
	jG = sw
	jH = sx
	jI = sy
	goto aI
a:
	VA = m.G2
	VB = *(*int32)(unsafe.Add(a, uint32(VA)))
	*(*int32)(unsafe.Add(a, uint32(VB))) = i
	VC = m.G2
	VD = m.G2
	VE = *(*int32)(unsafe.Add(a, uint32(VD)))
	*(*int32)(unsafe.Add(a, uint32(VC))) = VE + 4
	VF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(VF)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = h
	VG = m.G2
	VH = m.G2
	VI = *(*int32)(unsafe.Add(a, uint32(VH)))
	*(*int32)(unsafe.Add(a, uint32(VG))) = VI + 28
	m.StepsLeft = b
	return 0
aJ:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 4
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	c = sG
	goto aK
aL:
	jJ = 0
	if n&3 == jJ {
		G = n
		goto c
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if sI == 0 {
		goto eT
	}
	bp = n + 1
	if bp&3 == 0 {
		G = bp
		goto c
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if sJ == 0 {
		av = bp
		goto d
	}
	bq = n + 2
	if bq&3 == 0 {
		G = bq
		goto c
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if sK == 0 {
		av = bq
		goto d
	}
	jK = 3
	br = n + jK
	if br&jK == 0 {
		G = br
		goto c
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if sL == 0 {
		av = br
		goto d
	}
	ea = n + 4
	if ea&3 != 0 {
		av = ea
		goto d
	}
	G = ea
c:
	jL = G - 5
	jM = G - 4
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = 4
	jO = jL + jN
	eb = jM + jN
	jP = *(*int32)(unsafe.Add(a, uint32(eb)))
	jQ = -2139062144
	if (16843008-jP|jP)&jQ == jQ {
		jL = jO
		jM = eb
		goto eU
	}
	jR = jO
	ec = eb
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = 1
	jT = jR + jS
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if sM != 0 {
		jR = jT
		ec = ec + jS
		goto eV
	}
	av = jT
d:
	ed = av - n
eW:
	w = 0
	q = ed - 2
	x = ed
	j = jJ
	goto aM
eT:
	ed = 0
	goto eW
aN:
	switch q {
	case 0:
		D = n
		kN = w
		kO = q
		I = x
		goto bg
	case 1:
	case 2:
		O = n
		lY = w
		aH = q
		aI = x
		goto bU
	case 3:
		U = n
		m1 = w
		aP = q
		aQ = x
		goto co
	default:
		r = n
		p = w
		aV = q
		o = x
		goto b
	case 5:
		J = n
		k5 = w
		az = q
		aA = x
		goto bq
	case 9:
		Q = n
		ml = w
		aK = q
		aL = x
		goto b4
	case 10:
		bA = n
		bB = w
		bC = q
		bD = x
		goto aW
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bs != 97 {
		goto eX
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	ee = base.B2i32(jU == 115)
	if ee == 0 {
		goto eY
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	bt = ee
	aw = 116 - sO
F:
	if aw != 0 {
		bJ = n
		kv = aw
		bK = bt
		ay = bs
		goto a6
	}
	bu = aw
	bv = bt
	bw = bs
	goto aO
eX:
	bt = q
	aw = 97 - bs
	goto F
eY:
	bt = ee
	aw = 115 - jU
	goto F
aP:
	jW = 0
	sQ = m.G1
	if sQ == 2 {
		goto eZ
	}
	bx = 28363396
	eg = 14
	jX = jW
e0:
	sY = m.G1
	if sY == 2 {
		goto e1
	}
	jY = jW
e2:
	s5 = m.G1
	if s5 == 0 {
		goto e3
	}
	eh = jX
e4:
	s7 = m.G1
	jZ = 0
	if base.B2i32(s7 == jZ)|base.B2i32(jY == jZ) != 0 {
		goto e5
	}
	j0 = bx
e6:
	ta = m.G1
	if ta == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tk = m.G1
	if tk == 1 {
		d = n
		e = bu
		f = bv
		g = bw
		h = j
		i = 0
		goto a
	}
	by = j1
	goto aQ
eZ:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 12
	sU = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(sU)))
	sV = *(*int32)(unsafe.Add(a, uint32(ef)))
	sW = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	bx = sV
	eg = sW
	jX = sX
	goto e0
e8:
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = 0
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + 4
	tg = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bx
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = eh
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 12
	j1 = 0
	goto G
e1:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	jY = s4
	goto e2
e3:
	s6 = *(*int32)(unsafe.Add(a, _consts[53]))
	eh = s6
	goto e4
e5:
	m.StepsLeft = b - 1
	s8 = Fn9504(m, eh, bx, eg, 2)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		goto e8
	}
	j0 = s8
	goto e6
e7:
	j1 = j0
	goto G
aR:
	*(*int32)(unsafe.Add(a, uint32(l))) = 21
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	goto aS
aT:
	j2 = 0
	tn = m.G1
	if tn == 2 {
		goto e9
	}
	bz = 28363411
	ek = 5051
	j3 = j2
fa:
	tv = m.G1
	if tv == 2 {
		goto fb
	}
	j4 = j2
fc:
	tC = m.G1
	if tC == 0 {
		goto fd
	}
	el = j3
fe:
	tE = m.G1
	j5 = 0
	if base.B2i32(tE == j5)|base.B2i32(j4 == j5) != 0 {
		goto ff
	}
	j7 = bz
fg:
	tH = m.G1
	if tH == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	j9 = 1
	tR = m.G1
	if tR == j9 {
		d = by
		e = bu
		f = bv
		g = bw
		h = j
		i = j9
		goto a
	}
	en = j8
	goto aU
e9:
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq - 12
	tr = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(tr)))
	ts = *(*int32)(unsafe.Add(a, uint32(ej)))
	tt = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	bz = ts
	ek = tt
	j3 = tu
	goto fa
fi:
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = 0
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 4
	tN = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bz
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = el
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 12
	j8 = 0
	goto H
fb:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 4
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	j4 = tB
	goto fc
fd:
	tD = *(*int32)(unsafe.Add(a, _consts[53]))
	el = tD
	goto fe
ff:
	j6 = 1
	m.StepsLeft = b - 1
	tF = Fn9504(m, el, bz, ek, j6)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == j6 {
		goto fi
	}
	j7 = tF
	goto fg
fh:
	j8 = j7
	goto H
aV:
	m.StepsLeft = b
	return en
aX:
	ka = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ka == 0 {
		goto fj
	}
	eo = 28368475
	H = bA
	ep = 11
	ax = ka
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ax != kb {
		bE = H
		bF = ax
		goto f
	}
	if kb == 0 {
		bE = H
		bF = ax
		goto f
	}
	if ep == 0 {
		bE = H
		bF = ax
		goto f
	}
	eq = 1
	kc = H + eq
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if kd != 0 {
		eo = eo + eq
		H = kc
		ep = ep - eq
		ax = kd
		goto fk
	}
	bE = kc
	bF = 0
f:
	ke = bE
	kf = bF
fl:
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(ke))))
	kg = 0
	kh = base.B2i32(kf-tU == kg)
	if kh == kg {
		goto fm
	}
	er = kh
	goto aY
fj:
	ke = bA
	kf = 0
	goto fl
fm:
	m.StepsLeft = b
	return 2
aZ:
	ki = 0
	tW = m.G1
	if tW == 2 {
		goto fn
	}
	bG = 28368464
	et = 23
	kj = ki
fo:
	t4 = m.G1
	if t4 == 2 {
		goto fp
	}
	kk = ki
fq:
	ub = m.G1
	if ub == 0 {
		goto fr
	}
	eu = kj
fs:
	ud = m.G1
	kl = 0
	if base.B2i32(ud == kl)|base.B2i32(kk == kl) != 0 {
		goto ft
	}
	km = bG
fu:
	ug = m.G1
	if ug == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	uq = m.G1
	if uq == 1 {
		d = er
		e = bB
		f = bC
		g = bD
		h = j
		i = 2
		goto a
	}
	bH = kn
	goto a0
fn:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 12
	t0 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(es)))
	t2 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(es)+8))
	bG = t1
	et = t2
	kj = t3
	goto fo
fw:
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = 0
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 4
	um = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bG
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = eu
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 12
	kn = 0
	goto I
fp:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 4
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	kk = ua
	goto fq
fr:
	uc = *(*int32)(unsafe.Add(a, _consts[53]))
	eu = uc
	goto fs
ft:
	m.StepsLeft = b - 1
	ue = Fn9504(m, eu, bG, et, 2)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		goto fw
	}
	km = ue
	goto fu
fv:
	kn = km
	goto I
a1:
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	goto a2
a3:
	ko = 0
	ut = m.G1
	if ut == 2 {
		goto fx
	}
	bI = 28368488
	ex = 259
	kp = ko
fy:
	uB = m.G1
	if uB == 2 {
		goto fz
	}
	kq = ko
fA:
	uI = m.G1
	if uI == 0 {
		goto fB
	}
	ey = kp
fC:
	uK = m.G1
	kr = 0
	if base.B2i32(uK == kr)|base.B2i32(kq == kr) != 0 {
		goto fD
	}
	kt = bI
fE:
	uN = m.G1
	if uN == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	uX = m.G1
	if uX == 1 {
		d = bH
		e = bB
		f = bC
		g = bD
		h = j
		i = 3
		goto a
	}
	eA = ku
	goto a4
fx:
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw - 12
	ux = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ux)))
	uy = *(*int32)(unsafe.Add(a, uint32(ew)))
	uz = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	uA = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	bI = uy
	ex = uz
	kp = uA
	goto fy
fG:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = 0
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bI
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = ey
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 12
	ku = 0
	goto J
fz:
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE - 4
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	kq = uH
	goto fA
fB:
	uJ = *(*int32)(unsafe.Add(a, _consts[53]))
	ey = uJ
	goto fC
fD:
	ks = 1
	m.StepsLeft = b - 1
	uL = Fn9504(m, ey, bI, ex, ks)
	a = m.M
	b = m.StepsLeft
	uM = m.G1
	if uM == ks {
		goto fG
	}
	kt = uL
	goto fE
fF:
	ku = kt
	goto J
a5:
	m.StepsLeft = b
	return eA
a7:
	kw = 100
	kx = base.B2i32(ay == kw)
	if kx == 0 {
		eC = kx
		eD = ay
		eE = kw - ay
		goto K
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1)))
	eB = base.B2i32(bL == 105)
	if eB == 0 {
		goto fH
	}
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2)))
	eC = eB
	eD = bL
	eE = 114 - u0
K:
	ky = 0
	kz = base.B2i32(eE == ky)
	if kz == ky {
		goto fI
	}
	eF = kz
	bM = eC
	bN = eD
	goto a8
fH:
	eC = eB
	eD = bL
	eE = 105 - bL
	goto K
fI:
	m.StepsLeft = b
	return 2
a9:
	kA = 0
	u2 = m.G1
	if u2 == 2 {
		goto fJ
	}
	bO = 28368747
	eH = 14
	kB = kA
fK:
	va = m.G1
	if va == 2 {
		goto fL
	}
	kC = kA
fM:
	vh = m.G1
	if vh == 0 {
		goto fN
	}
	eI = kB
fO:
	vj = m.G1
	kD = 0
	if base.B2i32(vj == kD)|base.B2i32(kC == kD) != 0 {
		goto fP
	}
	kE = bO
fQ:
	vm = m.G1
	if vm == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	vw = m.G1
	if vw == 1 {
		d = eF
		e = bM
		f = bK
		g = bN
		h = j
		i = 4
		goto a
	}
	bP = kF
	goto ba
fJ:
	u3 = m.G2
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = u5 - 12
	u6 = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(u6)))
	u7 = *(*int32)(unsafe.Add(a, uint32(eG)))
	u8 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	u9 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	bO = u7
	eH = u8
	kB = u9
	goto fK
fS:
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = 0
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + 4
	vs = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bO
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eI
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 12
	kF = 0
	goto L
fL:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 4
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	kC = vg
	goto fM
fN:
	vi = *(*int32)(unsafe.Add(a, _consts[53]))
	eI = vi
	goto fO
fP:
	m.StepsLeft = b - 1
	vk = Fn9504(m, eI, bO, eH, 2)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		goto fS
	}
	kE = vk
	goto fQ
fR:
	kF = kE
	goto L
bb:
	*(*int32)(unsafe.Add(a, uint32(l))) = 158
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	goto bc
bd:
	kG = 0
	vz = m.G1
	if vz == 2 {
		goto fT
	}
	bQ = 28368762
	eL = 1198
	kH = kG
fU:
	vH = m.G1
	if vH == 2 {
		goto fV
	}
	kI = kG
fW:
	vO = m.G1
	if vO == 0 {
		goto fX
	}
	eM = kH
fY:
	vQ = m.G1
	kJ = 0
	if base.B2i32(vQ == kJ)|base.B2i32(kI == kJ) != 0 {
		goto fZ
	}
	kL = bQ
f0:
	vT = m.G1
	if vT == 0 {
		goto f1
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	v3 = m.G1
	if v3 == 1 {
		d = bP
		e = bM
		f = bK
		g = bN
		h = j
		i = 5
		goto a
	}
	eO = kM
	goto be
fT:
	vA = m.G2
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vC - 12
	vD = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(vD)))
	vE = *(*int32)(unsafe.Add(a, uint32(eK)))
	vF = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	vG = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	bQ = vE
	eL = vF
	kH = vG
	goto fU
f2:
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = 0
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + 4
	vZ = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bQ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = eM
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + 12
	kM = 0
	goto M
fV:
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK - 4
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	kI = vN
	goto fW
fX:
	vP = *(*int32)(unsafe.Add(a, _consts[53]))
	eM = vP
	goto fY
fZ:
	kK = 1
	m.StepsLeft = b - 1
	vR = Fn9504(m, eM, bQ, eL, kK)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == kK {
		goto f2
	}
	kL = vR
	goto f0
f1:
	kM = kL
	goto M
bf:
	m.StepsLeft = b
	return eO
bh:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	v6 = base.B2i32(eP != 103)
	if eP != 103 {
		aC = D
		b2 = eP
		lp = v6
		aD = I
		goto bA
	}
	kP = 0
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	kR = base.B2i32(kQ != 99)
	if kQ != 99 {
		r = D
		p = kP
		aV = kR
		o = I
		goto b
	}
	bR = kP
	bS = kR
	goto bi
bj:
	kS = 0
	v8 = m.G1
	if v8 == 2 {
		goto f3
	}
	bT = 28369960
	eR = 13
	kT = kS
f4:
	wg = m.G1
	if wg == 2 {
		goto f5
	}
	kU = kS
f6:
	wn = m.G1
	if wn == 0 {
		goto f7
	}
	eS = kT
f8:
	wp = m.G1
	kV = 0
	if base.B2i32(wp == kV)|base.B2i32(kU == kV) != 0 {
		goto f9
	}
	kW = bT
ga:
	ws = m.G1
	if ws == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	wC = m.G1
	if wC == 1 {
		d = D
		e = bR
		f = bS
		g = I
		h = j
		i = 6
		goto a
	}
	bU = kX
	goto bk
f3:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 12
	wc = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(wc)))
	wd = *(*int32)(unsafe.Add(a, uint32(eQ)))
	we = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	bT = wd
	eR = we
	kT = wf
	goto f4
gc:
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = 0
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx + 4
	wy = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bT
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = eS
	wz = m.G2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wB + 12
	kX = 0
	goto N
f5:
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj - 4
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	kU = wm
	goto f6
f7:
	wo = *(*int32)(unsafe.Add(a, _consts[53]))
	eS = wo
	goto f8
f9:
	m.StepsLeft = b - 1
	wq = Fn9504(m, eS, bT, eR, 2)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		goto gc
	}
	kW = wq
	goto ga
gb:
	kX = kW
	goto N
bl:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	goto bm
bn:
	kY = 0
	wF = m.G1
	if wF == 2 {
		goto gd
	}
	bV = 28369974
	eV = 2844
	kZ = kY
ge:
	wN = m.G1
	if wN == 2 {
		goto gf
	}
	k0 = kY
gg:
	wU = m.G1
	if wU == 0 {
		goto gh
	}
	eW = kZ
gi:
	wW = m.G1
	k1 = 0
	if base.B2i32(wW == k1)|base.B2i32(k0 == k1) != 0 {
		goto gj
	}
	k3 = bV
gk:
	wZ = m.G1
	if wZ == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	w9 = m.G1
	if w9 == 1 {
		d = bU
		e = bR
		f = bS
		g = I
		h = j
		i = 7
		goto a
	}
	eY = k4
	goto bo
gd:
	wG = m.G2
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = wI - 12
	wJ = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wK = *(*int32)(unsafe.Add(a, uint32(eU)))
	wL = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	bV = wK
	eV = wL
	kZ = wM
	goto ge
gm:
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = 0
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 + 4
	w5 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = bV
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = eW
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 + 12
	k4 = 0
	goto O
gf:
	wO = m.G2
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = wQ - 4
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	k0 = wT
	goto gg
gh:
	wV = *(*int32)(unsafe.Add(a, _consts[53]))
	eW = wV
	goto gi
gj:
	k2 = 1
	m.StepsLeft = b - 1
	wX = Fn9504(m, eW, bV, eV, k2)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == k2 {
		goto gm
	}
	k3 = wX
	goto gk
gl:
	k4 = k3
	goto O
bp:
	m.StepsLeft = b
	return eY
br:
	k6 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if k6 == 0 {
		goto gn
	}
	eZ = 28372843
	K = J
	e0 = 6
	aB = k6
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aB != k7 {
		bW = K
		bX = aB
		goto g
	}
	if k7 == 0 {
		bW = K
		bX = aB
		goto g
	}
	if e0 == 0 {
		bW = K
		bX = aB
		goto g
	}
	e1 = 1
	k8 = K + e1
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if k9 != 0 {
		eZ = eZ + e1
		K = k8
		e0 = e0 - e1
		aB = k9
		goto gp
	}
	bW = k8
	bX = 0
g:
	la = bW
	lb = bX
gq:
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	e2 = lb - xc
	if e2 != 0 {
		L = J
		lE = e2
		aE = az
		aF = aA
		goto bK
	}
	bY = e2
	goto bs
gn:
	la = J
	lb = 0
	goto gq
bt:
	lc = 0
	xe = m.G1
	if xe == 2 {
		goto gr
	}
	bZ = 28372832
	e4 = 18
	ld = lc
gs:
	xm = m.G1
	if xm == 2 {
		goto gt
	}
	le = lc
gu:
	xt = m.G1
	if xt == 0 {
		goto gv
	}
	e5 = ld
gw:
	xv = m.G1
	lf = 0
	if base.B2i32(xv == lf)|base.B2i32(le == lf) != 0 {
		goto gx
	}
	lg = bZ
gy:
	xy = m.G1
	if xy == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	xI = m.G1
	if xI == 1 {
		d = J
		e = bY
		f = az
		g = aA
		h = j
		i = 8
		goto a
	}
	b0 = lh
	goto bu
gr:
	xf = m.G2
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xh - 12
	xi = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(xi)))
	xj = *(*int32)(unsafe.Add(a, uint32(e3)))
	xk = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	xl = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	bZ = xj
	e4 = xk
	ld = xl
	goto gs
gA:
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = 0
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD + 4
	xE = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bZ
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(e6)+8)) = e5
	xF = m.G2
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = xH + 12
	lh = 0
	goto P
gt:
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp - 4
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	le = xs
	goto gu
gv:
	xu = *(*int32)(unsafe.Add(a, _consts[53]))
	e5 = xu
	goto gw
gx:
	m.StepsLeft = b - 1
	xw = Fn9504(m, e5, bZ, e4, 2)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		goto gA
	}
	lg = xw
	goto gy
gz:
	lh = lg
	goto P
bv:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	goto bw
bx:
	li = 0
	xL = m.G1
	if xL == 2 {
		goto gB
	}
	b1 = 28372851
	e8 = 3324
	lj = li
gC:
	xT = m.G1
	if xT == 2 {
		goto gD
	}
	lk = li
gE:
	x0 = m.G1
	if x0 == 0 {
		goto gF
	}
	e9 = lj
gG:
	x2 = m.G1
	ll = 0
	if base.B2i32(x2 == ll)|base.B2i32(lk == ll) != 0 {
		goto gH
	}
	ln = b1
gI:
	x5 = m.G1
	if x5 == 0 {
		goto gJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	yf = m.G1
	if yf == 1 {
		d = b0
		e = bY
		f = az
		g = aA
		h = j
		i = 9
		goto a
	}
	fb = lo
	goto by
gB:
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO - 12
	xP = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(xP)))
	xQ = *(*int32)(unsafe.Add(a, uint32(e7)))
	xR = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	xS = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	b1 = xQ
	e8 = xR
	lj = xS
	goto gC
gK:
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x7))) = 0
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya + 4
	yb = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = b1
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = e9
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye + 12
	lo = 0
	goto Q
gD:
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW - 4
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	lk = xZ
	goto gE
gF:
	x1 = *(*int32)(unsafe.Add(a, _consts[53]))
	e9 = x1
	goto gG
gH:
	lm = 1
	m.StepsLeft = b - 1
	x3 = Fn9504(m, e9, b1, e8, lm)
	a = m.M
	b = m.StepsLeft
	x4 = m.G1
	if x4 == lm {
		goto gK
	}
	ln = x3
	goto gI
gJ:
	lo = ln
	goto Q
bz:
	m.StepsLeft = b
	return fb
bB:
	if b2 != 105 {
		goto gL
	}
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	b3 = 111 - yi
gM:
	lq = 0
	if b3 != 0 {
		r = aC
		p = lq
		aV = b3
		o = aD
		goto b
	}
	b4 = lq
	b5 = b3
	goto bC
gL:
	b3 = 105 - b2
	goto gM
bD:
	lr = 0
	yk = m.G1
	if yk == 2 {
		goto gN
	}
	b6 = 28376175
	fd = 13
	ls = lr
gO:
	ys = m.G1
	if ys == 2 {
		goto gP
	}
	lt = lr
gQ:
	yz = m.G1
	if yz == 0 {
		goto gR
	}
	fe = ls
gS:
	yB = m.G1
	lu = 0
	if base.B2i32(yB == lu)|base.B2i32(lt == lu) != 0 {
		goto gT
	}
	lv = b6
gU:
	yE = m.G1
	if yE == 0 {
		goto gV
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	yO = m.G1
	if yO == 1 {
		d = aC
		e = b4
		f = b5
		g = aD
		h = j
		i = 10
		goto a
	}
	b7 = lw
	goto bE
gN:
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn - 12
	yo = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(yo)))
	yp = *(*int32)(unsafe.Add(a, uint32(fc)))
	yq = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	b6 = yp
	fd = yq
	ls = yr
	goto gO
gW:
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = 0
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ + 4
	yK = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = b6
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = fe
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 12
	lw = 0
	goto R
gP:
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv - 4
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	lt = yy
	goto gQ
gR:
	yA = *(*int32)(unsafe.Add(a, _consts[53]))
	fe = yA
	goto gS
gT:
	m.StepsLeft = b - 1
	yC = Fn9504(m, fe, b6, fd, 2)
	a = m.M
	b = m.StepsLeft
	yD = m.G1
	if yD == 1 {
		goto gW
	}
	lv = yC
	goto gU
gV:
	lw = lv
	goto R
bF:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	goto bG
bH:
	lx = 0
	yR = m.G1
	if yR == 2 {
		goto gX
	}
	b8 = 28376189
	fh = 449
	ly = lx
gY:
	yZ = m.G1
	if yZ == 2 {
		goto gZ
	}
	lz = lx
g0:
	y6 = m.G1
	if y6 == 0 {
		goto g1
	}
	fi = ly
g2:
	y8 = m.G1
	lA = 0
	if base.B2i32(y8 == lA)|base.B2i32(lz == lA) != 0 {
		goto g3
	}
	lC = b8
g4:
	zb = m.G1
	if zb == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	zl = m.G1
	if zl == 1 {
		d = b7
		e = b4
		f = b5
		g = aD
		h = j
		i = 11
		goto a
	}
	fk = lD
	goto bI
gX:
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU - 12
	yV = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(yV)))
	yW = *(*int32)(unsafe.Add(a, uint32(fg)))
	yX = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	yY = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	b8 = yW
	fh = yX
	ly = yY
	goto gY
g6:
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zd))) = 0
	ze = m.G2
	zf = m.G2
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = zg + 4
	zh = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = b8
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = fi
	zi = m.G2
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = zk + 12
	lD = 0
	goto S
gZ:
	y0 = m.G2
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y2 - 4
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	lz = y5
	goto g0
g1:
	y7 = *(*int32)(unsafe.Add(a, _consts[53]))
	fi = y7
	goto g2
g3:
	lB = 1
	m.StepsLeft = b - 1
	y9 = Fn9504(m, fi, b8, fh, lB)
	a = m.M
	b = m.StepsLeft
	za = m.G1
	if za == lB {
		goto g6
	}
	lC = y9
	goto g4
g5:
	lD = lC
	goto S
bJ:
	m.StepsLeft = b
	return fk
bL:
	lF = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if lF == 0 {
		goto g7
	}
	fl = 28376651
	N = L
	fm = 6
	aG = lF
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aG != lG {
		b9 = N
		ca = aG
		goto h
	}
	if lG == 0 {
		b9 = N
		ca = aG
		goto h
	}
	if fm == 0 {
		b9 = N
		ca = aG
		goto h
	}
	fn = 1
	lH = N + fn
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if lI != 0 {
		fl = fl + fn
		N = lH
		fm = fm - fn
		aG = lI
		goto g8
	}
	b9 = lH
	ca = 0
h:
	lJ = b9
	lK = ca
g9:
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	fo = lK - zo
	if fo != 0 {
		S = L
		mF = fo
		mG = aE
		aN = aF
		goto ce
	}
	cb = fo
	goto bM
g7:
	lJ = L
	lK = 0
	goto g9
bN:
	lL = 0
	zq = m.G1
	if zq == 2 {
		goto ha
	}
	cc = 28376640
	fq = 18
	lM = lL
hb:
	zy = m.G1
	if zy == 2 {
		goto hc
	}
	lN = lL
hd:
	zF = m.G1
	if zF == 0 {
		goto he
	}
	fr = lM
hf:
	zH = m.G1
	lO = 0
	if base.B2i32(zH == lO)|base.B2i32(lN == lO) != 0 {
		goto hg
	}
	lP = cc
hh:
	zK = m.G1
	if zK == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	zU = m.G1
	if zU == 1 {
		d = L
		e = cb
		f = aE
		g = aF
		h = j
		i = 12
		goto a
	}
	cd = lQ
	goto bO
ha:
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt - 12
	zu = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(zu)))
	zv = *(*int32)(unsafe.Add(a, uint32(fp)))
	zw = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	zx = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	cc = zv
	fq = zw
	lM = zx
	goto hb
hj:
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = 0
	zN = m.G2
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zN))) = zP + 4
	zQ = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(zQ)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cc
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(fs)+8)) = fr
	zR = m.G2
	zS = m.G2
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	*(*int32)(unsafe.Add(a, uint32(zR))) = zT + 12
	lQ = 0
	goto T
hc:
	zz = m.G2
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = zB - 4
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	lN = zE
	goto hd
he:
	zG = *(*int32)(unsafe.Add(a, _consts[53]))
	fr = zG
	goto hf
hg:
	m.StepsLeft = b - 1
	zI = Fn9504(m, fr, cc, fq, 2)
	a = m.M
	b = m.StepsLeft
	zJ = m.G1
	if zJ == 1 {
		goto hj
	}
	lP = zI
	goto hh
hi:
	lQ = lP
	goto T
bP:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	goto bQ
bR:
	lR = 0
	zX = m.G1
	if zX == 2 {
		goto hk
	}
	ce = 28376659
	fu = 239
	lS = lR
hl:
	z5 = m.G1
	if z5 == 2 {
		goto hm
	}
	lT = lR
hn:
	Ac = m.G1
	if Ac == 0 {
		goto ho
	}
	fv = lS
hp:
	Ae = m.G1
	lU = 0
	if base.B2i32(Ae == lU)|base.B2i32(lT == lU) != 0 {
		goto hq
	}
	lW = ce
hr:
	Ah = m.G1
	if Ah == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Ar = m.G1
	if Ar == 1 {
		d = cd
		e = cb
		f = aE
		g = aF
		h = j
		i = 13
		goto a
	}
	fx = lX
	goto bS
hk:
	zY = m.G2
	zZ = m.G2
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	*(*int32)(unsafe.Add(a, uint32(zY))) = z0 - 12
	z1 = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(z1)))
	z2 = *(*int32)(unsafe.Add(a, uint32(ft)))
	z3 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	z4 = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	ce = z2
	fu = z3
	lS = z4
	goto hl
ht:
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = 0
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am + 4
	An = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(An)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = ce
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = fv
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq + 12
	lX = 0
	goto U
hm:
	z6 = m.G2
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z6))) = z8 - 4
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	lT = Ab
	goto hn
ho:
	Ad = *(*int32)(unsafe.Add(a, _consts[53]))
	fv = Ad
	goto hp
hq:
	lV = 1
	m.StepsLeft = b - 1
	Af = Fn9504(m, fv, ce, fu, lV)
	a = m.M
	b = m.StepsLeft
	Ag = m.G1
	if Ag == lV {
		goto ht
	}
	lW = Af
	goto hr
hs:
	lX = lW
	goto U
bT:
	m.StepsLeft = b
	return fx
bV:
	lZ = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if lZ == 0 {
		goto hu
	}
	fy = 28376923
	P = O
	fz = 3
	aJ = lZ
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aJ != l3 {
		cf = P
		cg = aJ
		goto i
	}
	if l3 == 0 {
		cf = P
		cg = aJ
		goto i
	}
	if fz == 0 {
		cf = P
		cg = aJ
		goto i
	}
	fA = 1
	l4 = P + fA
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if l5 != 0 {
		fy = fy + fA
		P = l4
		fz = fz - fA
		aJ = l5
		goto hv
	}
	cf = l4
	cg = 0
i:
	l6 = cf
	l7 = cg
hw:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	fB = l7 - Au
	if fB != 0 {
		W = O
		nl = fB
		aS = aH
		aT = aI
		goto cy
	}
	ch = fB
	goto bW
hu:
	l6 = O
	l7 = 0
	goto hw
bX:
	l8 = 0
	Aw = m.G1
	if Aw == 2 {
		goto hx
	}
	ci = 28376912
	fD = 15
	l9 = l8
hy:
	AE = m.G1
	if AE == 2 {
		goto hz
	}
	ma = l8
hA:
	AL = m.G1
	if AL == 0 {
		goto hB
	}
	fE = l9
hC:
	AN = m.G1
	mb = 0
	if base.B2i32(AN == mb)|base.B2i32(ma == mb) != 0 {
		goto hD
	}
	mc = ci
hE:
	AQ = m.G1
	if AQ == 0 {
		goto hF
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	A0 = m.G1
	if A0 == 1 {
		d = O
		e = ch
		f = aH
		g = aI
		h = j
		i = 14
		goto a
	}
	cj = md
	goto bY
hx:
	Ax = m.G2
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(Ax))) = Az - 12
	AA = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(AA)))
	AB = *(*int32)(unsafe.Add(a, uint32(fC)))
	AC = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	AD = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	ci = AB
	fD = AC
	l9 = AD
	goto hy
hG:
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = 0
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV + 4
	AW = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(AW)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = ci
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(fF)+8)) = fE
	AX = m.G2
	AY = m.G2
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	*(*int32)(unsafe.Add(a, uint32(AX))) = AZ + 12
	md = 0
	goto V
hz:
	AF = m.G2
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AF))) = AH - 4
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	ma = AK
	goto hA
hB:
	AM = *(*int32)(unsafe.Add(a, _consts[53]))
	fE = AM
	goto hC
hD:
	m.StepsLeft = b - 1
	AO = Fn9504(m, fE, ci, fD, 2)
	a = m.M
	b = m.StepsLeft
	AP = m.G1
	if AP == 1 {
		goto hG
	}
	mc = AO
	goto hE
hF:
	md = mc
	goto V
bZ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	goto b0
b1:
	me = 0
	A3 = m.G1
	if A3 == 2 {
		goto hH
	}
	ck = 28376928
	fH = 312
	mf = me
hI:
	Bb = m.G1
	if Bb == 2 {
		goto hJ
	}
	mg = me
hK:
	Bi = m.G1
	if Bi == 0 {
		goto hL
	}
	fI = mf
hM:
	Bk = m.G1
	mh = 0
	if base.B2i32(Bk == mh)|base.B2i32(mg == mh) != 0 {
		goto hN
	}
	mj = ck
hO:
	Bn = m.G1
	if Bn == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Bx = m.G1
	if Bx == 1 {
		d = cj
		e = ch
		f = aH
		g = aI
		h = j
		i = 15
		goto a
	}
	fK = mk
	goto b2
hH:
	A4 = m.G2
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A6 - 12
	A7 = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(A7)))
	A8 = *(*int32)(unsafe.Add(a, uint32(fG)))
	A9 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	ck = A8
	fH = A9
	mf = Ba
	goto hI
hQ:
	Bo = m.G2
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	*(*int32)(unsafe.Add(a, uint32(Bp))) = 0
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs + 4
	Bt = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(Bt)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ck
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(fJ)+8)) = fI
	Bu = m.G2
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bu))) = Bw + 12
	mk = 0
	goto W
hJ:
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be - 4
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	mg = Bh
	goto hK
hL:
	Bj = *(*int32)(unsafe.Add(a, _consts[53]))
	fI = Bj
	goto hM
hN:
	mi = 1
	m.StepsLeft = b - 1
	Bl = Fn9504(m, fI, ck, fH, mi)
	a = m.M
	b = m.StepsLeft
	Bm = m.G1
	if Bm == mi {
		goto hQ
	}
	mj = Bl
	goto hO
hP:
	mk = mj
	goto W
b3:
	m.StepsLeft = b
	return fK
b5:
	mm = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if mm == 0 {
		goto hR
	}
	fL = 28377259
	R = Q
	fM = 10
	aM = mm
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aM != mn {
		cl = R
		cm = aM
		goto j
	}
	if mn == 0 {
		cl = R
		cm = aM
		goto j
	}
	if fM == 0 {
		cl = R
		cm = aM
		goto j
	}
	fN = 1
	mo = R + fN
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if mp != 0 {
		fL = fL + fN
		R = mo
		fM = fM - fN
		aM = mp
		goto hS
	}
	cl = mo
	cm = 0
j:
	mq = cl
	mr = cm
hT:
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(mq))))
	fO = mr - BA
	if fO != 0 {
		a7 = Q
		pD = fO
		hP = aK
		hQ = aL
		goto dz
	}
	cn = fO
	goto b6
hR:
	mq = Q
	mr = 0
	goto hT
b7:
	ms = 0
	BC = m.G1
	if BC == 2 {
		goto hU
	}
	co = 28377248
	fQ = 22
	mt = ms
hV:
	BK = m.G1
	if BK == 2 {
		goto hW
	}
	mu = ms
hX:
	BR = m.G1
	if BR == 0 {
		goto hY
	}
	fR = mt
hZ:
	BT = m.G1
	mv = 0
	if base.B2i32(BT == mv)|base.B2i32(mu == mv) != 0 {
		goto h0
	}
	mw = co
h1:
	BW = m.G1
	if BW == 0 {
		goto h2
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	B6 = m.G1
	if B6 == 1 {
		d = Q
		e = cn
		f = aK
		g = aL
		h = j
		i = 16
		goto a
	}
	cp = mx
	goto b8
hU:
	BD = m.G2
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BD))) = BF - 12
	BG = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(BG)))
	BH = *(*int32)(unsafe.Add(a, uint32(fP)))
	BI = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	BJ = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	co = BH
	fQ = BI
	mt = BJ
	goto hV
h3:
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	*(*int32)(unsafe.Add(a, uint32(BY))) = 0
	BZ = m.G2
	B0 = m.G2
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = B1 + 4
	B2 = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = co
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(fS)+8)) = fR
	B3 = m.G2
	B4 = m.G2
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = B5 + 12
	mx = 0
	goto X
hW:
	BL = m.G2
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(BL))) = BN - 4
	BO = m.G2
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	mu = BQ
	goto hX
hY:
	BS = *(*int32)(unsafe.Add(a, _consts[53]))
	fR = BS
	goto hZ
h0:
	m.StepsLeft = b - 1
	BU = Fn9504(m, fR, co, fQ, 2)
	a = m.M
	b = m.StepsLeft
	BV = m.G1
	if BV == 1 {
		goto h3
	}
	mw = BU
	goto h1
h2:
	mx = mw
	goto X
b9:
	*(*int32)(unsafe.Add(a, uint32(l))) = 49
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	goto ca
cb:
	my = 0
	B9 = m.G1
	if B9 == 2 {
		goto h4
	}
	cq = 28377271
	fU = 1877
	mz = my
h5:
	Ch = m.G1
	if Ch == 2 {
		goto h6
	}
	mA = my
h7:
	Co = m.G1
	if Co == 0 {
		goto h8
	}
	fV = mz
h9:
	Cq = m.G1
	mB = 0
	if base.B2i32(Cq == mB)|base.B2i32(mA == mB) != 0 {
		goto ia
	}
	mD = cq
ib:
	Ct = m.G1
	if Ct == 0 {
		goto ic
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	CD = m.G1
	if CD == 1 {
		d = cp
		e = cn
		f = aK
		g = aL
		h = j
		i = 17
		goto a
	}
	fX = mE
	goto cc
h4:
	Ca = m.G2
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cc - 12
	Cd = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(Cd)))
	Ce = *(*int32)(unsafe.Add(a, uint32(fT)))
	Cf = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	Cg = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	cq = Ce
	fU = Cf
	mz = Cg
	goto h5
id:
	Cu = m.G2
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = 0
	Cw = m.G2
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cy + 4
	Cz = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cq
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = fV
	CA = m.G2
	CB = m.G2
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = CC + 12
	mE = 0
	goto Y
h6:
	Ci = m.G2
	Cj = m.G2
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(Ci))) = Ck - 4
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	mA = Cn
	goto h7
h8:
	Cp = *(*int32)(unsafe.Add(a, _consts[53]))
	fV = Cp
	goto h9
ia:
	mC = 1
	m.StepsLeft = b - 1
	Cr = Fn9504(m, fV, cq, fU, mC)
	a = m.M
	b = m.StepsLeft
	Cs = m.G1
	if Cs == mC {
		goto id
	}
	mD = Cr
	goto ib
ic:
	mE = mD
	goto Y
cd:
	m.StepsLeft = b
	return fX
cf:
	mH = 1
	mI = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if mI == 0 {
		goto ie
	}
	fY = 28379163
	T = S
	fZ = 6
	aO = mI
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aO != mJ {
		cr = T
		cs = aO
		goto k
	}
	if mJ == 0 {
		cr = T
		cs = aO
		goto k
	}
	if fZ == 0 {
		cr = T
		cs = aO
		goto k
	}
	f0 = 1
	mK = T + f0
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if mL != 0 {
		fY = fY + f0
		T = mK
		fZ = fZ - f0
		aO = mL
		goto ig
	}
	cr = mK
	cs = 0
k:
	mM = cr
	mN = cs
ih:
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	f1 = mN - CG
	if f1 != 0 {
		r = S
		p = mH
		aV = f1
		o = aN
		goto b
	}
	ct = mH
	cu = f1
	goto cg
ie:
	mM = S
	mN = 0
	goto ih
ch:
	mO = 0
	CI = m.G1
	if CI == 2 {
		goto ii
	}
	cv = 28379152
	f3 = 18
	mP = mO
ij:
	CQ = m.G1
	if CQ == 2 {
		goto ik
	}
	mQ = mO
il:
	CX = m.G1
	if CX == 0 {
		goto im
	}
	f4 = mP
in:
	CZ = m.G1
	mR = 0
	if base.B2i32(CZ == mR)|base.B2i32(mQ == mR) != 0 {
		goto io
	}
	mS = cv
ip:
	C2 = m.G1
	if C2 == 0 {
		goto iq
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Dc = m.G1
	if Dc == 1 {
		d = S
		e = ct
		f = cu
		g = aN
		h = j
		i = 18
		goto a
	}
	cw = mT
	goto ci
ii:
	CJ = m.G2
	CK = m.G2
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = CL - 12
	CM = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(CM)))
	CN = *(*int32)(unsafe.Add(a, uint32(f2)))
	CO = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	CP = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	cv = CN
	f3 = CO
	mP = CP
	goto ij
ir:
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = 0
	C5 = m.G2
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	*(*int32)(unsafe.Add(a, uint32(C5))) = C7 + 4
	C8 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(C8)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cv
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(f5)+8)) = f4
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db + 12
	mT = 0
	goto Z
ik:
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT - 4
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	mQ = CW
	goto il
im:
	CY = *(*int32)(unsafe.Add(a, _consts[53]))
	f4 = CY
	goto in
io:
	m.StepsLeft = b - 1
	C0 = Fn9504(m, f4, cv, f3, 2)
	a = m.M
	b = m.StepsLeft
	C1 = m.G1
	if C1 == 1 {
		goto ir
	}
	mS = C0
	goto ip
iq:
	mT = mS
	goto Z
cj:
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	goto ck
cl:
	mU = 0
	Df = m.G1
	if Df == 2 {
		goto is
	}
	cx = 28379171
	f7 = 361
	mV = mU
it:
	Dn = m.G1
	if Dn == 2 {
		goto iu
	}
	mW = mU
iv:
	Du = m.G1
	if Du == 0 {
		goto iw
	}
	f8 = mV
ix:
	Dw = m.G1
	mX = 0
	if base.B2i32(Dw == mX)|base.B2i32(mW == mX) != 0 {
		goto iy
	}
	mZ = cx
iz:
	Dz = m.G1
	if Dz == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	DJ = m.G1
	if DJ == 1 {
		d = cw
		e = ct
		f = cu
		g = aN
		h = j
		i = 19
		goto a
	}
	ga = m0
	goto cm
is:
	Dg = m.G2
	Dh = m.G2
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)))
	*(*int32)(unsafe.Add(a, uint32(Dg))) = Di - 12
	Dj = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(Dj)))
	Dk = *(*int32)(unsafe.Add(a, uint32(f6)))
	Dl = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	Dm = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	cx = Dk
	f7 = Dl
	mV = Dm
	goto it
iB:
	DA = m.G2
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	*(*int32)(unsafe.Add(a, uint32(DB))) = 0
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE + 4
	DF = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(DF)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cx
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = f8
	DG = m.G2
	DH = m.G2
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	*(*int32)(unsafe.Add(a, uint32(DG))) = DI + 12
	m0 = 0
	goto aa
iu:
	Do = m.G2
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Do))) = Dq - 4
	Dr = m.G2
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	mW = Dt
	goto iv
iw:
	Dv = *(*int32)(unsafe.Add(a, _consts[53]))
	f8 = Dv
	goto ix
iy:
	mY = 1
	m.StepsLeft = b - 1
	Dx = Fn9504(m, f8, cx, f7, mY)
	a = m.M
	b = m.StepsLeft
	Dy = m.G1
	if Dy == mY {
		goto iB
	}
	mZ = Dx
	goto iz
iA:
	m0 = mZ
	goto aa
cn:
	m.StepsLeft = b
	return ga
cp:
	m2 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if m2 == 0 {
		goto iC
	}
	gb = 28379547
	V = U
	gc = 4
	aR = m2
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aR != m3 {
		cy = V
		cz = aR
		goto l
	}
	if m3 == 0 {
		cy = V
		cz = aR
		goto l
	}
	if gc == 0 {
		cy = V
		cz = aR
		goto l
	}
	gd = 1
	m4 = V + gd
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	if m5 != 0 {
		gb = gb + gd
		V = m4
		gc = gc - gd
		aR = m5
		goto iD
	}
	cy = m4
	cz = 0
l:
	m6 = cy
	m7 = cz
iE:
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	ge = m7 - DM
	if ge != 0 {
		ah = U
		pg = ge
		a4 = aP
		a5 = aQ
		goto dp
	}
	cA = ge
	goto cq
iC:
	m6 = U
	m7 = 0
	goto iE
cr:
	m8 = 0
	DO = m.G1
	if DO == 2 {
		goto iF
	}
	cB = 28379536
	gg = 16
	m9 = m8
iG:
	DW = m.G1
	if DW == 2 {
		goto iH
	}
	na = m8
iI:
	D3 = m.G1
	if D3 == 0 {
		goto iJ
	}
	gh = m9
iK:
	D5 = m.G1
	nb = 0
	if base.B2i32(D5 == nb)|base.B2i32(na == nb) != 0 {
		goto iL
	}
	nc = cB
iM:
	D8 = m.G1
	if D8 == 0 {
		goto iN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Ei = m.G1
	if Ei == 1 {
		d = U
		e = cA
		f = aP
		g = aQ
		h = j
		i = 20
		goto a
	}
	cC = nd
	goto cs
iF:
	DP = m.G2
	DQ = m.G2
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	*(*int32)(unsafe.Add(a, uint32(DP))) = DR - 12
	DS = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(DS)))
	DT = *(*int32)(unsafe.Add(a, uint32(gf)))
	DU = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	DV = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	cB = DT
	gg = DU
	m9 = DV
	goto iG
iO:
	D9 = m.G2
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	*(*int32)(unsafe.Add(a, uint32(Ea))) = 0
	Eb = m.G2
	Ec = m.G2
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = Ed + 4
	Ee = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(Ee)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = cB
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = gh
	Ef = m.G2
	Eg = m.G2
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	*(*int32)(unsafe.Add(a, uint32(Ef))) = Eh + 12
	nd = 0
	goto ab
iH:
	DX = m.G2
	DY = m.G2
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(DX))) = DZ - 4
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	na = D2
	goto iI
iJ:
	D4 = *(*int32)(unsafe.Add(a, _consts[53]))
	gh = D4
	goto iK
iL:
	m.StepsLeft = b - 1
	D6 = Fn9504(m, gh, cB, gg, 2)
	a = m.M
	b = m.StepsLeft
	D7 = m.G1
	if D7 == 1 {
		goto iO
	}
	nc = D6
	goto iM
iN:
	nd = nc
	goto ab
ct:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	goto cu
cv:
	ne = 0
	El = m.G1
	if El == 2 {
		goto iP
	}
	cD = 28379553
	gk = 4562
	nf = ne
iQ:
	Et = m.G1
	if Et == 2 {
		goto iR
	}
	ng = ne
iS:
	EA = m.G1
	if EA == 0 {
		goto iT
	}
	gl = nf
iU:
	EC = m.G1
	nh = 0
	if base.B2i32(EC == nh)|base.B2i32(ng == nh) != 0 {
		goto iV
	}
	nj = cD
iW:
	EF = m.G1
	if EF == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	EP = m.G1
	if EP == 1 {
		d = cC
		e = cA
		f = aP
		g = aQ
		h = j
		i = 21
		goto a
	}
	gn = nk
	goto cw
iP:
	Em = m.G2
	En = m.G2
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	*(*int32)(unsafe.Add(a, uint32(Em))) = Eo - 12
	Ep = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(Ep)))
	Eq = *(*int32)(unsafe.Add(a, uint32(gj)))
	Er = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	Es = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	cD = Eq
	gk = Er
	nf = Es
	goto iQ
iY:
	EG = m.G2
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = 0
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK + 4
	EL = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = cD
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = gl
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO + 12
	nk = 0
	goto ac
iR:
	Eu = m.G2
	Ev = m.G2
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Eu))) = Ew - 4
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	ng = Ez
	goto iS
iT:
	EB = *(*int32)(unsafe.Add(a, _consts[53]))
	gl = EB
	goto iU
iV:
	ni = 1
	m.StepsLeft = b - 1
	ED = Fn9504(m, gl, cD, gk, ni)
	a = m.M
	b = m.StepsLeft
	EE = m.G1
	if EE == ni {
		goto iY
	}
	nj = ED
	goto iW
iX:
	nk = nj
	goto ac
cx:
	m.StepsLeft = b
	return gn
cz:
	nm = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if nm == 0 {
		goto iZ
	}
	gp = 28384139
	X = W
	gq = 3
	aU = nm
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aU != nn {
		cE = X
		cF = aU
		goto m
	}
	if nn == 0 {
		cE = X
		cF = aU
		goto m
	}
	if gq == 0 {
		cE = X
		cF = aU
		goto m
	}
	gr = 1
	no = X + gr
	np = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if np != 0 {
		gp = gp + gr
		X = no
		gq = gq - gr
		aU = np
		goto i0
	}
	cE = no
	cF = 0
m:
	nq = cE
	nr = cF
i1:
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	gs = nr - ES
	if gs != 0 {
		ar = W
		rH = gs
		bk = aS
		bl = aT
		bm = j
		goto eD
	}
	cG = gs
	goto cA
iZ:
	nq = W
	nr = 0
	goto i1
cB:
	ns = 0
	EU = m.G1
	if EU == 2 {
		goto i2
	}
	cH = 28384128
	gu = 15
	nt = ns
i3:
	E2 = m.G1
	if E2 == 2 {
		goto i4
	}
	nu = ns
i5:
	E9 = m.G1
	if E9 == 0 {
		goto i6
	}
	gv = nt
i7:
	Fb = m.G1
	nv = 0
	if base.B2i32(Fb == nv)|base.B2i32(nu == nv) != 0 {
		goto i8
	}
	nw = cH
i9:
	Fe = m.G1
	if Fe == 0 {
		goto ja
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fo = m.G1
	if Fo == 1 {
		d = W
		e = cG
		f = aS
		g = aT
		h = j
		i = 22
		goto a
	}
	cI = nx
	goto cC
i2:
	EV = m.G2
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EV))) = EX - 12
	EY = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(EY)))
	EZ = *(*int32)(unsafe.Add(a, uint32(gt)))
	E0 = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	E1 = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	cH = EZ
	gu = E0
	nt = E1
	goto i3
jb:
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(Fg))) = 0
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj + 4
	Fk = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = cH
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(gw)+8)) = gv
	Fl = m.G2
	Fm = m.G2
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = Fn + 12
	nx = 0
	goto ad
i4:
	E3 = m.G2
	E4 = m.G2
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	*(*int32)(unsafe.Add(a, uint32(E3))) = E5 - 4
	E6 = m.G2
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)))
	nu = E8
	goto i5
i6:
	Fa = *(*int32)(unsafe.Add(a, _consts[53]))
	gv = Fa
	goto i7
i8:
	m.StepsLeft = b - 1
	Fc = Fn9504(m, gv, cH, gu, 2)
	a = m.M
	b = m.StepsLeft
	Fd = m.G1
	if Fd == 1 {
		goto jb
	}
	nw = Fc
	goto i9
ja:
	nx = nw
	goto ad
cD:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	goto cE
cF:
	ny = 0
	Fr = m.G1
	if Fr == 2 {
		goto jc
	}
	cJ = 28384144
	gy = 189
	nz = ny
jd:
	Fz = m.G1
	if Fz == 2 {
		goto je
	}
	nA = ny
jf:
	FG = m.G1
	if FG == 0 {
		goto jg
	}
	gz = nz
jh:
	FI = m.G1
	nB = 0
	if base.B2i32(FI == nB)|base.B2i32(nA == nB) != 0 {
		goto ji
	}
	nD = cJ
jj:
	FL = m.G1
	if FL == 0 {
		goto jk
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	FV = m.G1
	if FV == 1 {
		d = cI
		e = cG
		f = aS
		g = aT
		h = j
		i = 23
		goto a
	}
	gB = nE
	goto cG
jc:
	Fs = m.G2
	Ft = m.G2
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)))
	*(*int32)(unsafe.Add(a, uint32(Fs))) = Fu - 12
	Fv = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(Fv)))
	Fw = *(*int32)(unsafe.Add(a, uint32(gx)))
	Fx = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	Fy = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	cJ = Fw
	gy = Fx
	nz = Fy
	goto jd
jl:
	FM = m.G2
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	*(*int32)(unsafe.Add(a, uint32(FN))) = 0
	FO = m.G2
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(FO))) = FQ + 4
	FR = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(FR)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = cJ
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(gA)+8)) = gz
	FS = m.G2
	FT = m.G2
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	*(*int32)(unsafe.Add(a, uint32(FS))) = FU + 12
	nE = 0
	goto ae
je:
	FA = m.G2
	FB = m.G2
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	*(*int32)(unsafe.Add(a, uint32(FA))) = FC - 4
	FD = m.G2
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	nA = FF
	goto jf
jg:
	FH = *(*int32)(unsafe.Add(a, _consts[53]))
	gz = FH
	goto jh
ji:
	nC = 1
	m.StepsLeft = b - 1
	FJ = Fn9504(m, gz, cJ, gy, nC)
	a = m.M
	b = m.StepsLeft
	FK = m.G1
	if FK == nC {
		goto jl
	}
	nD = FJ
	goto jj
jk:
	nE = nD
	goto ae
cH:
	m.StepsLeft = b
	return gB
cI:
	aW = aV
	goto cJ
cK:
	switch aW {
	case 0:
	default:
		y = r
		z = p
		dk = aW
		s = o
		A = j
		goto e
	case 10:
		Z = r
		nY = aW
		goto cT
	}
	nF = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if nF == 0 {
		goto jm
	}
	gC = 28384347
	Y = r
	gD = 5
	aX = nF
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aX != nG {
		cK = Y
		cL = aX
		goto n
	}
	if nG == 0 {
		cK = Y
		cL = aX
		goto n
	}
	if gD == 0 {
		cK = Y
		cL = aX
		goto n
	}
	gE = 1
	nH = Y + gE
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if nI != 0 {
		gC = gC + gE
		Y = nH
		gD = gD - gE
		aX = nI
		goto jn
	}
	cK = nH
	cL = 0
n:
	nJ = cK
	nK = cL
jo:
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(nJ))))
	gF = nK - FZ
	if gF != 0 {
		ab = r
		oi = gF
		goto c3
	}
	cM = gF
	goto cL
jm:
	nJ = r
	nK = 0
	goto jo
cM:
	nL = 0
	F1 = m.G1
	if F1 == 2 {
		goto jp
	}
	cN = 28384336
	gH = 17
	nM = nL
jq:
	F9 = m.G1
	if F9 == 2 {
		goto jr
	}
	nN = nL
js:
	Gg = m.G1
	if Gg == 0 {
		goto jt
	}
	gI = nM
ju:
	Gi = m.G1
	nO = 0
	if base.B2i32(Gi == nO)|base.B2i32(nN == nO) != 0 {
		goto jv
	}
	nP = cN
jw:
	Gl = m.G1
	if Gl == 0 {
		goto jx
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Gv = m.G1
	if Gv == 1 {
		d = r
		e = p
		f = cM
		g = o
		h = j
		i = 24
		goto a
	}
	cO = nQ
	goto cN
jp:
	F2 = m.G2
	F3 = m.G2
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	*(*int32)(unsafe.Add(a, uint32(F2))) = F4 - 12
	F5 = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(F5)))
	F6 = *(*int32)(unsafe.Add(a, uint32(gG)))
	F7 = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	F8 = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	cN = F6
	gH = F7
	nM = F8
	goto jq
jy:
	Gm = m.G2
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)))
	*(*int32)(unsafe.Add(a, uint32(Gn))) = 0
	Go = m.G2
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gq + 4
	Gr = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(Gr)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cN
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = gI
	Gs = m.G2
	Gt = m.G2
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	*(*int32)(unsafe.Add(a, uint32(Gs))) = Gu + 12
	nQ = 0
	goto af
jr:
	Ga = m.G2
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = Gc - 4
	Gd = m.G2
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)))
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	nN = Gf
	goto js
jt:
	Gh = *(*int32)(unsafe.Add(a, _consts[53]))
	gI = Gh
	goto ju
jv:
	m.StepsLeft = b - 1
	Gj = Fn9504(m, gI, cN, gH, 2)
	a = m.M
	b = m.StepsLeft
	Gk = m.G1
	if Gk == 1 {
		goto jy
	}
	nP = Gj
	goto jw
jx:
	nQ = nP
	goto af
cO:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	goto cP
cQ:
	nR = 0
	Gy = m.G1
	if Gy == 2 {
		goto jz
	}
	cP = 28384354
	gL = 1461
	nS = nR
jA:
	GG = m.G1
	if GG == 2 {
		goto jB
	}
	nT = nR
jC:
	GN = m.G1
	if GN == 0 {
		goto jD
	}
	gM = nS
jE:
	GP = m.G1
	nU = 0
	if base.B2i32(GP == nU)|base.B2i32(nT == nU) != 0 {
		goto jF
	}
	nW = cP
jG:
	GS = m.G1
	if GS == 0 {
		goto jH
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	G4 = m.G1
	if G4 == 1 {
		d = cO
		e = p
		f = cM
		g = o
		h = j
		i = 25
		goto a
	}
	gO = nX
	goto cR
jz:
	Gz = m.G2
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB - 12
	GC = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(GC)))
	GD = *(*int32)(unsafe.Add(a, uint32(gK)))
	GE = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	GF = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	cP = GD
	gL = GE
	nS = GF
	goto jA
jI:
	GT = m.G2
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = 0
	GV = m.G2
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(GV))) = GX + 4
	GY = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = cP
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(gN)+8)) = gM
	GZ = m.G2
	G0 = m.G2
	G3 = *(*int32)(unsafe.Add(a, uint32(G0)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G3 + 12
	nX = 0
	goto ag
jB:
	GH = m.G2
	GI = m.G2
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)))
	*(*int32)(unsafe.Add(a, uint32(GH))) = GJ - 4
	GK = m.G2
	GL = *(*int32)(unsafe.Add(a, uint32(GK)))
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	nT = GM
	goto jC
jD:
	GO = *(*int32)(unsafe.Add(a, _consts[53]))
	gM = GO
	goto jE
jF:
	nV = 1
	m.StepsLeft = b - 1
	GQ = Fn9504(m, gM, cP, gL, nV)
	a = m.M
	b = m.StepsLeft
	GR = m.G1
	if GR == nV {
		goto jI
	}
	nW = GQ
	goto jG
jH:
	nX = nW
	goto ag
cS:
	m.StepsLeft = b
	return gO
cU:
	nZ = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if nZ == 0 {
		goto jJ
	}
	gP = 28385835
	aa = Z
	gQ = 15
	aY = nZ
jK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aY != n0 {
		cQ = aa
		cR = aY
		goto o
	}
	if n0 == 0 {
		cQ = aa
		cR = aY
		goto o
	}
	if gQ == 0 {
		cQ = aa
		cR = aY
		goto o
	}
	gR = 1
	n1 = aa + gR
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	if n2 != 0 {
		gP = gP + gR
		aa = n1
		gQ = gQ - gR
		aY = n2
		goto jK
	}
	cQ = n1
	cR = 0
o:
	n3 = cQ
	n4 = cR
jL:
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(n3))))
	gS = n4 - G7
	if gS != 0 {
		y = Z
		z = p
		dk = gS
		s = o
		A = j
		goto e
	}
	cS = gS
	goto cV
jJ:
	n3 = Z
	n4 = 0
	goto jL
cW:
	n5 = 0
	G9 = m.G1
	if G9 == 2 {
		goto jM
	}
	cT = 28385824
	gU = 27
	n6 = n5
jN:
	Hh = m.G1
	if Hh == 2 {
		goto jO
	}
	n7 = n5
jP:
	Ho = m.G1
	if Ho == 0 {
		goto jQ
	}
	gV = n6
jR:
	Hq = m.G1
	n8 = 0
	if base.B2i32(Hq == n8)|base.B2i32(n7 == n8) != 0 {
		goto jS
	}
	n9 = cT
jT:
	Ht = m.G1
	if Ht == 0 {
		goto jU
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	HD = m.G1
	if HD == 1 {
		d = Z
		e = p
		f = cS
		g = o
		h = j
		i = 26
		goto a
	}
	cU = oa
	goto cX
jM:
	Ha = m.G2
	Hb = m.G2
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)))
	*(*int32)(unsafe.Add(a, uint32(Ha))) = Hc - 12
	Hd = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(Hd)))
	He = *(*int32)(unsafe.Add(a, uint32(gT)))
	Hf = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	Hg = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	cT = He
	gU = Hf
	n6 = Hg
	goto jN
jV:
	Hu = m.G2
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)))
	*(*int32)(unsafe.Add(a, uint32(Hv))) = 0
	Hw = m.G2
	Hx = m.G2
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	*(*int32)(unsafe.Add(a, uint32(Hw))) = Hy + 4
	Hz = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(Hz)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = cT
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(gW)+8)) = gV
	HA = m.G2
	HB = m.G2
	HC = *(*int32)(unsafe.Add(a, uint32(HB)))
	*(*int32)(unsafe.Add(a, uint32(HA))) = HC + 12
	oa = 0
	goto ah
jO:
	Hi = m.G2
	Hj = m.G2
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)))
	*(*int32)(unsafe.Add(a, uint32(Hi))) = Hk - 4
	Hl = m.G2
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
	n7 = Hn
	goto jP
jQ:
	Hp = *(*int32)(unsafe.Add(a, _consts[53]))
	gV = Hp
	goto jR
jS:
	m.StepsLeft = b - 1
	Hr = Fn9504(m, gV, cT, gU, 2)
	a = m.M
	b = m.StepsLeft
	Hs = m.G1
	if Hs == 1 {
		goto jV
	}
	n9 = Hr
	goto jT
jU:
	oa = n9
	goto ah
cY:
	*(*int32)(unsafe.Add(a, uint32(l))) = 359
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	goto cZ
c0:
	ob = 0
	HG = m.G1
	if HG == 2 {
		goto jW
	}
	cV = 28385852
	gY = 13578
	oc = ob
jX:
	HO = m.G1
	if HO == 2 {
		goto jY
	}
	od = ob
jZ:
	HV = m.G1
	if HV == 0 {
		goto j0
	}
	gZ = oc
j1:
	HX = m.G1
	oe = 0
	if base.B2i32(HX == oe)|base.B2i32(od == oe) != 0 {
		goto j2
	}
	og = cV
j3:
	H0 = m.G1
	if H0 == 0 {
		goto j4
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Ia = m.G1
	if Ia == 1 {
		d = cU
		e = p
		f = cS
		g = o
		h = j
		i = 27
		goto a
	}
	g1 = oh
	goto c1
jW:
	HH = m.G2
	HI = m.G2
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)))
	*(*int32)(unsafe.Add(a, uint32(HH))) = HJ - 12
	HK = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(HK)))
	HL = *(*int32)(unsafe.Add(a, uint32(gX)))
	HM = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	HN = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	cV = HL
	gY = HM
	oc = HN
	goto jX
j5:
	H1 = m.G2
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)))
	*(*int32)(unsafe.Add(a, uint32(H2))) = 0
	H3 = m.G2
	H4 = m.G2
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = H5 + 4
	H6 = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(H6)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = cV
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = gZ
	H7 = m.G2
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H9 + 12
	oh = 0
	goto ai
jY:
	HP = m.G2
	HQ = m.G2
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
	*(*int32)(unsafe.Add(a, uint32(HP))) = HR - 4
	HS = m.G2
	HT = *(*int32)(unsafe.Add(a, uint32(HS)))
	HU = *(*int32)(unsafe.Add(a, uint32(HT)))
	od = HU
	goto jZ
j0:
	HW = *(*int32)(unsafe.Add(a, _consts[53]))
	gZ = HW
	goto j1
j2:
	of = 1
	m.StepsLeft = b - 1
	HY = Fn9504(m, gZ, cV, gY, of)
	a = m.M
	b = m.StepsLeft
	HZ = m.G1
	if HZ == of {
		goto j5
	}
	og = HY
	goto j3
j4:
	oh = og
	goto ai
c2:
	m.StepsLeft = b
	return g1
c4:
	oj = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if oj == 0 {
		goto j6
	}
	g2 = 28399451
	ac = ab
	g3 = 5
	aZ = oj
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aZ != ok {
		cW = ac
		cX = aZ
		goto p
	}
	if ok == 0 {
		cW = ac
		cX = aZ
		goto p
	}
	if g3 == 0 {
		cW = ac
		cX = aZ
		goto p
	}
	g4 = 1
	ol = ac + g4
	om = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	if om != 0 {
		g2 = g2 + g4
		ac = ol
		g3 = g3 - g4
		aZ = om
		goto j7
	}
	cW = ol
	cX = 0
p:
	on = cW
	oo = cX
j8:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(on))))
	a0 = oo - Id
	goto c5
j6:
	on = ab
	oo = 0
	goto j8
c6:
	op = Ie
	goto c7
c8:
	If = m.G1
	if base.B2i32(If == 0)|base.B2i32(c == 28) != 0 {
		goto j9
	}
	cZ = ab
ka:
	IL = m.G1
	if IL == 0 {
		goto kb
	}
kc:
	IM = m.G1
	if base.B2i32(IM == 0)|base.B2i32(c == 29) != 0 {
		goto kd
	}
	hd = cZ
ke:
	Ji = m.G1
	if Ji == 0 {
		goto kf
	}
	ad = hd
	goto c9
j9:
	oq = 0
	Ig = m.G1
	if Ig == 2 {
		goto kg
	}
	cY = 28399440
	g6 = 17
	or = oq
kh:
	Io = m.G1
	if Io == 2 {
		goto ki
	}
	os = oq
kj:
	Iv = m.G1
	if Iv == 0 {
		goto kk
	}
	g7 = or
kl:
	Ix = m.G1
	ot = 0
	if base.B2i32(Ix == ot)|base.B2i32(os == ot) != 0 {
		goto km
	}
	ou = cY
kn:
	IA = m.G1
	if IA == 0 {
		goto ko
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	IK = m.G1
	if IK == 1 {
		d = ab
		e = p
		f = a0
		g = o
		h = j
		i = 28
		goto a
	}
	cZ = ov
	goto ka
kg:
	Ih = m.G2
	Ii = m.G2
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)))
	*(*int32)(unsafe.Add(a, uint32(Ih))) = Ij - 12
	Ik = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(Ik)))
	Il = *(*int32)(unsafe.Add(a, uint32(g5)))
	Im = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	In = *(*int32)(unsafe.Add(a, uint32(g5)+8))
	cY = Il
	g6 = Im
	or = In
	goto kh
kp:
	IB = m.G2
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	*(*int32)(unsafe.Add(a, uint32(IC))) = 0
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF + 4
	IG = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(IG)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = cY
	*(*int32)(unsafe.Add(a, uint32(g8)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(g8)+8)) = g7
	IH = m.G2
	II = m.G2
	IJ = *(*int32)(unsafe.Add(a, uint32(II)))
	*(*int32)(unsafe.Add(a, uint32(IH))) = IJ + 12
	ov = 0
	goto aj
ki:
	Ip = m.G2
	Iq = m.G2
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	*(*int32)(unsafe.Add(a, uint32(Ip))) = Ir - 4
	Is = m.G2
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	Iu = *(*int32)(unsafe.Add(a, uint32(It)))
	os = Iu
	goto kj
kk:
	Iw = *(*int32)(unsafe.Add(a, _consts[53]))
	g7 = Iw
	goto kl
km:
	m.StepsLeft = b - 1
	Iy = Fn9504(m, g7, cY, g6, 2)
	a = m.M
	b = m.StepsLeft
	Iz = m.G1
	if Iz == 1 {
		goto kp
	}
	ou = Iy
	goto kn
ko:
	ov = ou
	goto aj
kb:
	*(*int32)(unsafe.Add(a, uint32(l))) = 199
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	goto kc
kd:
	ow = 0
	IN = m.G1
	if IN == 2 {
		goto kq
	}
	c0 = 28399458
	ha = 6147
	ox = ow
kr:
	IV = m.G1
	if IV == 2 {
		goto ks
	}
	oy = ow
kt:
	I2 = m.G1
	if I2 == 0 {
		goto ku
	}
	hb = ox
kv:
	I4 = m.G1
	oz = 0
	if base.B2i32(I4 == oz)|base.B2i32(oy == oz) != 0 {
		goto kw
	}
	oB = c0
kx:
	I7 = m.G1
	if I7 == 0 {
		goto ky
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Jh = m.G1
	if Jh == 1 {
		d = cZ
		e = p
		f = a0
		g = o
		h = j
		i = 29
		goto a
	}
	hd = oC
	goto ke
kq:
	IO = m.G2
	IP = m.G2
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)))
	*(*int32)(unsafe.Add(a, uint32(IO))) = IQ - 12
	IR = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(IR)))
	IS = *(*int32)(unsafe.Add(a, uint32(g9)))
	IT = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	IU = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	c0 = IS
	ha = IT
	ox = IU
	goto kr
kz:
	I8 = m.G2
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	*(*int32)(unsafe.Add(a, uint32(I9))) = 0
	Ja = m.G2
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int32)(unsafe.Add(a, uint32(Ja))) = Jc + 4
	Jd = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(Jd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = c0
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(hc)+8)) = hb
	Je = m.G2
	Jf = m.G2
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)))
	*(*int32)(unsafe.Add(a, uint32(Je))) = Jg + 12
	oC = 0
	goto ak
ks:
	IW = m.G2
	IX = m.G2
	IY = *(*int32)(unsafe.Add(a, uint32(IX)))
	*(*int32)(unsafe.Add(a, uint32(IW))) = IY - 4
	IZ = m.G2
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)))
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)))
	oy = I1
	goto kt
ku:
	I3 = *(*int32)(unsafe.Add(a, _consts[53]))
	hb = I3
	goto kv
kw:
	oA = 1
	m.StepsLeft = b - 1
	I5 = Fn9504(m, hb, c0, ha, oA)
	a = m.M
	b = m.StepsLeft
	I6 = m.G1
	if I6 == oA {
		goto kz
	}
	oB = I5
	goto kx
ky:
	oC = oB
	goto ak
kf:
	m.StepsLeft = b
	return hd
da:
	oD = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if oD == 0 {
		goto kA
	}
	he = 28405627
	ae = ad
	hf = 5
	a1 = oD
kB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a1 != oE {
		c1 = ae
		c2 = a1
		goto q
	}
	if oE == 0 {
		c1 = ae
		c2 = a1
		goto q
	}
	if hf == 0 {
		c1 = ae
		c2 = a1
		goto q
	}
	hg = 1
	oF = ae + hg
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if oG != 0 {
		he = he + hg
		ae = oF
		hf = hf - hg
		a1 = oG
		goto kB
	}
	c1 = oF
	c2 = 0
q:
	oH = c1
	oI = c2
kC:
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(oH))))
	a2 = oI - Jk
	goto db
kA:
	oH = ad
	oI = 0
	goto kC
dc:
	oJ = Jl
	goto dd
de:
	Jm = m.G1
	if base.B2i32(Jm == 0)|base.B2i32(c == 30) != 0 {
		goto kD
	}
	c4 = ad
kE:
	JS = m.G1
	if JS == 0 {
		goto kF
	}
kG:
	JT = m.G1
	if base.B2i32(JT == 0)|base.B2i32(c == 31) != 0 {
		goto kH
	}
	hp = c4
kI:
	Kp = m.G1
	if Kp == 0 {
		goto kJ
	}
	af = hp
	goto df
kD:
	oK = 0
	Jn = m.G1
	if Jn == 2 {
		goto kK
	}
	c3 = 28405616
	hi = 17
	oL = oK
kL:
	Jv = m.G1
	if Jv == 2 {
		goto kM
	}
	oM = oK
kN:
	JC = m.G1
	if JC == 0 {
		goto kO
	}
	hj = oL
kP:
	JE = m.G1
	oN = 0
	if base.B2i32(JE == oN)|base.B2i32(oM == oN) != 0 {
		goto kQ
	}
	oO = c3
kR:
	JH = m.G1
	if JH == 0 {
		goto kS
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	JR = m.G1
	if JR == 1 {
		d = ad
		e = p
		f = a2
		g = o
		h = j
		i = 30
		goto a
	}
	c4 = oP
	goto kE
kK:
	Jo = m.G2
	Jp = m.G2
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	*(*int32)(unsafe.Add(a, uint32(Jo))) = Jq - 12
	Jr = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(Jr)))
	Js = *(*int32)(unsafe.Add(a, uint32(hh)))
	Jt = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	Ju = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	c3 = Js
	hi = Jt
	oL = Ju
	goto kL
kT:
	JI = m.G2
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	*(*int32)(unsafe.Add(a, uint32(JJ))) = 0
	JK = m.G2
	JL = m.G2
	JM = *(*int32)(unsafe.Add(a, uint32(JL)))
	*(*int32)(unsafe.Add(a, uint32(JK))) = JM + 4
	JN = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(JN)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = c3
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = hj
	JO = m.G2
	JP = m.G2
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)))
	*(*int32)(unsafe.Add(a, uint32(JO))) = JQ + 12
	oP = 0
	goto al
kM:
	Jw = m.G2
	Jx = m.G2
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)))
	*(*int32)(unsafe.Add(a, uint32(Jw))) = Jy - 4
	Jz = m.G2
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
	JB = *(*int32)(unsafe.Add(a, uint32(JA)))
	oM = JB
	goto kN
kO:
	JD = *(*int32)(unsafe.Add(a, _consts[53]))
	hj = JD
	goto kP
kQ:
	m.StepsLeft = b - 1
	JF = Fn9504(m, hj, c3, hi, 2)
	a = m.M
	b = m.StepsLeft
	JG = m.G1
	if JG == 1 {
		goto kT
	}
	oO = JF
	goto kR
kS:
	oP = oO
	goto al
kF:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	goto kG
kH:
	oQ = 0
	JU = m.G1
	if JU == 2 {
		goto kU
	}
	c5 = 28405634
	hm = 448
	oR = oQ
kV:
	J2 = m.G1
	if J2 == 2 {
		goto kW
	}
	oS = oQ
kX:
	J9 = m.G1
	if J9 == 0 {
		goto kY
	}
	hn = oR
kZ:
	Kb = m.G1
	oT = 0
	if base.B2i32(Kb == oT)|base.B2i32(oS == oT) != 0 {
		goto k0
	}
	oV = c5
k1:
	Ke = m.G1
	if Ke == 0 {
		goto k2
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Ko = m.G1
	if Ko == 1 {
		d = c4
		e = p
		f = a2
		g = o
		h = j
		i = 31
		goto a
	}
	hp = oW
	goto kI
kU:
	JV = m.G2
	JW = m.G2
	JX = *(*int32)(unsafe.Add(a, uint32(JW)))
	*(*int32)(unsafe.Add(a, uint32(JV))) = JX - 12
	JY = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(JY)))
	JZ = *(*int32)(unsafe.Add(a, uint32(hl)))
	J0 = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	J1 = *(*int32)(unsafe.Add(a, uint32(hl)+8))
	c5 = JZ
	hm = J0
	oR = J1
	goto kV
k3:
	Kf = m.G2
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)))
	*(*int32)(unsafe.Add(a, uint32(Kg))) = 0
	Kh = m.G2
	Ki = m.G2
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)))
	*(*int32)(unsafe.Add(a, uint32(Kh))) = Kj + 4
	Kk = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(Kk)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = c5
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(ho)+8)) = hn
	Kl = m.G2
	Km = m.G2
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)))
	*(*int32)(unsafe.Add(a, uint32(Kl))) = Kn + 12
	oW = 0
	goto am
kW:
	J3 = m.G2
	J4 = m.G2
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)))
	*(*int32)(unsafe.Add(a, uint32(J3))) = J5 - 4
	J6 = m.G2
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)))
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	oS = J8
	goto kX
kY:
	Ka = *(*int32)(unsafe.Add(a, _consts[53]))
	hn = Ka
	goto kZ
k0:
	oU = 1
	m.StepsLeft = b - 1
	Kc = Fn9504(m, hn, c5, hm, oU)
	a = m.M
	b = m.StepsLeft
	Kd = m.G1
	if Kd == oU {
		goto k3
	}
	oV = Kc
	goto k1
k2:
	oW = oV
	goto am
kJ:
	m.StepsLeft = b
	return hp
dg:
	oX = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if oX == 0 {
		goto k4
	}
	hq = 28406107
	ag = af
	hr = 5
	a3 = oX
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a3 != oY {
		c6 = ag
		c7 = a3
		goto r
	}
	if oY == 0 {
		c6 = ag
		c7 = a3
		goto r
	}
	if hr == 0 {
		c6 = ag
		c7 = a3
		goto r
	}
	hs = 1
	oZ = ag + hs
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if o0 != 0 {
		hq = hq + hs
		ag = oZ
		hr = hr - hs
		a3 = o0
		goto k5
	}
	c6 = oZ
	c7 = 0
r:
	o1 = c6
	o2 = c7
k6:
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	ht = o2 - Kr
	if ht != 0 {
		ij = af
		dy = p
		qi = ht
		ik = o
		qj = j
		goto dT
	}
	c8 = ht
	goto dh
k4:
	o1 = af
	o2 = 0
	goto k6
di:
	o3 = 0
	Kt = m.G1
	if Kt == 2 {
		goto k7
	}
	c9 = 28406096
	hv = 17
	o4 = o3
k8:
	KB = m.G1
	if KB == 2 {
		goto k9
	}
	o5 = o3
la:
	KI = m.G1
	if KI == 0 {
		goto lb
	}
	hw = o4
lc:
	KK = m.G1
	o6 = 0
	if base.B2i32(KK == o6)|base.B2i32(o5 == o6) != 0 {
		goto ld
	}
	o7 = c9
le:
	KN = m.G1
	if KN == 0 {
		goto lf
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	KX = m.G1
	if KX == 1 {
		d = af
		e = p
		f = c8
		g = o
		h = j
		i = 32
		goto a
	}
	da = o8
	goto dj
k7:
	Ku = m.G2
	Kv = m.G2
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)))
	*(*int32)(unsafe.Add(a, uint32(Ku))) = Kw - 12
	Kx = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(Kx)))
	Ky = *(*int32)(unsafe.Add(a, uint32(hu)))
	Kz = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	KA = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	c9 = Ky
	hv = Kz
	o4 = KA
	goto k8
lg:
	KO = m.G2
	KP = *(*int32)(unsafe.Add(a, uint32(KO)))
	*(*int32)(unsafe.Add(a, uint32(KP))) = 0
	KQ = m.G2
	KR = m.G2
	KS = *(*int32)(unsafe.Add(a, uint32(KR)))
	*(*int32)(unsafe.Add(a, uint32(KQ))) = KS + 4
	KT = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(KT)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = c9
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(hx)+8)) = hw
	KU = m.G2
	KV = m.G2
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	*(*int32)(unsafe.Add(a, uint32(KU))) = KW + 12
	o8 = 0
	goto an
k9:
	KC = m.G2
	KD = m.G2
	KE = *(*int32)(unsafe.Add(a, uint32(KD)))
	*(*int32)(unsafe.Add(a, uint32(KC))) = KE - 4
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	o5 = KH
	goto la
lb:
	KJ = *(*int32)(unsafe.Add(a, _consts[53]))
	hw = KJ
	goto lc
ld:
	m.StepsLeft = b - 1
	KL = Fn9504(m, hw, c9, hv, 2)
	a = m.M
	b = m.StepsLeft
	KM = m.G1
	if KM == 1 {
		goto lg
	}
	o7 = KL
	goto le
lf:
	o8 = o7
	goto an
dk:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	goto dl
dm:
	o9 = 0
	K0 = m.G1
	if K0 == 2 {
		goto lh
	}
	db = 28406114
	hz = 322
	pa = o9
li:
	K8 = m.G1
	if K8 == 2 {
		goto lj
	}
	pb = o9
lk:
	Lf = m.G1
	if Lf == 0 {
		goto ll
	}
	hA = pa
lm:
	Lh = m.G1
	pc = 0
	if base.B2i32(Lh == pc)|base.B2i32(pb == pc) != 0 {
		goto ln
	}
	pe = db
lo:
	Lk = m.G1
	if Lk == 0 {
		goto lp
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Lu = m.G1
	if Lu == 1 {
		d = da
		e = p
		f = c8
		g = o
		h = j
		i = 33
		goto a
	}
	hC = pf
	goto dn
lh:
	K1 = m.G2
	K2 = m.G2
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)))
	*(*int32)(unsafe.Add(a, uint32(K1))) = K3 - 12
	K4 = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(K4)))
	K5 = *(*int32)(unsafe.Add(a, uint32(hy)))
	K6 = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	K7 = *(*int32)(unsafe.Add(a, uint32(hy)+8))
	db = K5
	hz = K6
	pa = K7
	goto li
lq:
	Ll = m.G2
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)))
	*(*int32)(unsafe.Add(a, uint32(Lm))) = 0
	Ln = m.G2
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Ln))) = Lp + 4
	Lq = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(Lq)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = db
	*(*int32)(unsafe.Add(a, uint32(hB)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(hB)+8)) = hA
	Lr = m.G2
	Ls = m.G2
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)))
	*(*int32)(unsafe.Add(a, uint32(Lr))) = Lt + 12
	pf = 0
	goto ao
lj:
	K9 = m.G2
	La = m.G2
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	*(*int32)(unsafe.Add(a, uint32(K9))) = Lb - 4
	Lc = m.G2
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)))
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)))
	pb = Le
	goto lk
ll:
	Lg = *(*int32)(unsafe.Add(a, _consts[53]))
	hA = Lg
	goto lm
ln:
	pd = 1
	m.StepsLeft = b - 1
	Li = Fn9504(m, hA, db, hz, pd)
	a = m.M
	b = m.StepsLeft
	Lj = m.G1
	if Lj == pd {
		goto lq
	}
	pe = Li
	goto lo
lp:
	pf = pe
	goto ao
do:
	m.StepsLeft = b
	return hC
dq:
	ph = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ph == 0 {
		goto lr
	}
	hD = 28406459
	ai = ah
	hE = 4
	a6 = ph
ls:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a6 != pi {
		dc = ai
		dd = a6
		goto s
	}
	if pi == 0 {
		dc = ai
		dd = a6
		goto s
	}
	if hE == 0 {
		dc = ai
		dd = a6
		goto s
	}
	hF = 1
	pj = ai + hF
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if pk != 0 {
		hD = hD + hF
		ai = pj
		hE = hE - hF
		a6 = pk
		goto ls
	}
	dc = pj
	dd = 0
s:
	pl = dc
	pm = dd
lt:
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(pl))))
	pn = 0
	po = base.B2i32(pm-Lx == pn)
	if po == pn {
		goto lu
	}
	de = po
	goto dr
lr:
	pl = ah
	pm = 0
	goto lt
lu:
	pp = 0
	y = ah
	z = pp
	dk = a4
	s = a5
	A = pp
	goto e
ds:
	pq = 0
	Lz = m.G1
	if Lz == 2 {
		goto lv
	}
	df = 28406448
	hH = 16
	pr = pq
lw:
	LH = m.G1
	if LH == 2 {
		goto lx
	}
	ps = pq
ly:
	LO = m.G1
	if LO == 0 {
		goto lz
	}
	hI = pr
lA:
	LQ = m.G1
	pt = 0
	if base.B2i32(LQ == pt)|base.B2i32(ps == pt) != 0 {
		goto lB
	}
	pu = df
lC:
	LT = m.G1
	if LT == 0 {
		goto lD
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	L9 = m.G1
	if L9 == 1 {
		d = ah
		e = de
		f = a4
		g = a5
		h = j
		i = 34
		goto a
	}
	dg = pv
	goto dt
lv:
	LA = m.G2
	LB = m.G2
	LC = *(*int32)(unsafe.Add(a, uint32(LB)))
	*(*int32)(unsafe.Add(a, uint32(LA))) = LC - 12
	LD = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(LD)))
	LE = *(*int32)(unsafe.Add(a, uint32(hG)))
	LF = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	LG = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	df = LE
	hH = LF
	pr = LG
	goto lw
lE:
	LU = m.G2
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	*(*int32)(unsafe.Add(a, uint32(LV))) = 0
	LW = m.G2
	LX = m.G2
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	*(*int32)(unsafe.Add(a, uint32(LW))) = LY + 4
	LZ = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(LZ)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = df
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(hJ)+8)) = hI
	L0 = m.G2
	L2 = m.G2
	L6 = *(*int32)(unsafe.Add(a, uint32(L2)))
	*(*int32)(unsafe.Add(a, uint32(L0))) = L6 + 12
	pv = 0
	goto ap
lx:
	LI = m.G2
	LJ = m.G2
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)))
	*(*int32)(unsafe.Add(a, uint32(LI))) = LK - 4
	LL = m.G2
	LM = *(*int32)(unsafe.Add(a, uint32(LL)))
	LN = *(*int32)(unsafe.Add(a, uint32(LM)))
	ps = LN
	goto ly
lz:
	LP = *(*int32)(unsafe.Add(a, _consts[53]))
	hI = LP
	goto lA
lB:
	m.StepsLeft = b - 1
	LR = Fn9504(m, hI, df, hH, 2)
	a = m.M
	b = m.StepsLeft
	LS = m.G1
	if LS == 1 {
		goto lE
	}
	pu = LR
	goto lC
lD:
	pv = pu
	goto ap
du:
	*(*int32)(unsafe.Add(a, uint32(l))) = 423
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	goto dv
dw:
	pw = 0
	Mc = m.G1
	if Mc == 2 {
		goto lF
	}
	dh = 28406465
	hL = 1062
	px = pw
lG:
	Mk = m.G1
	if Mk == 2 {
		goto lH
	}
	py = pw
lI:
	Mr = m.G1
	if Mr == 0 {
		goto lJ
	}
	hM = px
lK:
	Mt = m.G1
	pz = 0
	if base.B2i32(Mt == pz)|base.B2i32(py == pz) != 0 {
		goto lL
	}
	pB = dh
lM:
	Mw = m.G1
	if Mw == 0 {
		goto lN
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	MG = m.G1
	if MG == 1 {
		d = dg
		e = de
		f = a4
		g = a5
		h = j
		i = 35
		goto a
	}
	hO = pC
	goto dx
lF:
	Md = m.G2
	Me = m.G2
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)))
	*(*int32)(unsafe.Add(a, uint32(Md))) = Mf - 12
	Mg = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(Mg)))
	Mh = *(*int32)(unsafe.Add(a, uint32(hK)))
	Mi = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	Mj = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	dh = Mh
	hL = Mi
	px = Mj
	goto lG
lO:
	Mx = m.G2
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	*(*int32)(unsafe.Add(a, uint32(My))) = 0
	Mz = m.G2
	MA = m.G2
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	*(*int32)(unsafe.Add(a, uint32(Mz))) = MB + 4
	MC = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(MC)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = dh
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = hL
	*(*int32)(unsafe.Add(a, uint32(hN)+8)) = hM
	MD = m.G2
	ME = m.G2
	MF = *(*int32)(unsafe.Add(a, uint32(ME)))
	*(*int32)(unsafe.Add(a, uint32(MD))) = MF + 12
	pC = 0
	goto aq
lH:
	Ml = m.G2
	Mm = m.G2
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)))
	*(*int32)(unsafe.Add(a, uint32(Ml))) = Mn - 4
	Mo = m.G2
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)))
	py = Mq
	goto lI
lJ:
	Ms = *(*int32)(unsafe.Add(a, _consts[53]))
	hM = Ms
	goto lK
lL:
	pA = 1
	m.StepsLeft = b - 1
	Mu = Fn9504(m, hM, dh, hL, pA)
	a = m.M
	b = m.StepsLeft
	Mv = m.G1
	if Mv == pA {
		goto lO
	}
	pB = Mu
	goto lM
lN:
	pC = pB
	goto aq
dy:
	m.StepsLeft = b
	return hO
dA:
	pE = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if pE == 0 {
		goto lP
	}
	hR = 28407547
	aj = a7
	hS = 10
	a8 = pE
lQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a8 != pF {
		di = aj
		dj = a8
		goto t
	}
	if pF == 0 {
		di = aj
		dj = a8
		goto t
	}
	if hS == 0 {
		di = aj
		dj = a8
		goto t
	}
	hT = 1
	pG = aj + hT
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	if pH != 0 {
		hR = hR + hT
		aj = pG
		hS = hS - hT
		a8 = pH
		goto lQ
	}
	di = pG
	dj = 0
t:
	pI = di
	hU = dj
lR:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI))))
	MJ = base.B2i32(hU-pJ == 0)
	if hU-pJ == 0 {
		h8 = a7
		dr = MJ
		ds = hP
		dt = hQ
		du = j
		goto dL
	}
	pK = 0
	pL = 1
	goto dB
lP:
	pI = a7
	hU = 0
	goto lR
dC:
	ML = base.B2i32(s != 8)
	if s != 8 {
		dz = y
		ba = z
		il = ML
		bb = s
		dA = A
		goto B
	}
	pM = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if pM == 0 {
		goto lS
	}
	hV = 28413723
	ak = y
	hW = 7
	a9 = pM
lT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a9 != pN {
		dl = ak
		dm = a9
		goto u
	}
	if pN == 0 {
		dl = ak
		dm = a9
		goto u
	}
	if hW == 0 {
		dl = ak
		dm = a9
		goto u
	}
	hX = 1
	pO = ak + hX
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	if pP != 0 {
		hV = hV + hX
		ak = pO
		hW = hW - hX
		a9 = pP
		goto lT
	}
	dl = pO
	dm = 0
u:
	pQ = dl
	pR = dm
lU:
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(pQ))))
	hY = pR - MM
	if hY != 0 {
		dz = y
		ba = z
		il = hY
		bb = s
		dA = A
		goto B
	}
	dn = hY
	goto dD
lS:
	pQ = y
	pR = 0
	goto lU
dE:
	pS = 0
	MO = m.G1
	if MO == 2 {
		goto lV
	}
	do = 28413712
	h0 = 19
	pT = pS
lW:
	MW = m.G1
	if MW == 2 {
		goto lX
	}
	pU = pS
lY:
	M3 = m.G1
	if M3 == 0 {
		goto lZ
	}
	h1 = pT
l0:
	M5 = m.G1
	pV = 0
	if base.B2i32(M5 == pV)|base.B2i32(pU == pV) != 0 {
		goto l1
	}
	pW = do
l2:
	M8 = m.G1
	if M8 == 0 {
		goto l3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Ni = m.G1
	if Ni == 1 {
		d = y
		e = z
		f = dn
		g = s
		h = A
		i = 36
		goto a
	}
	dp = pX
	goto dF
lV:
	MP = m.G2
	MQ = m.G2
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)))
	*(*int32)(unsafe.Add(a, uint32(MP))) = MR - 12
	MS = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(MS)))
	MT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	MU = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	MV = *(*int32)(unsafe.Add(a, uint32(hZ)+8))
	do = MT
	h0 = MU
	pT = MV
	goto lW
l4:
	M9 = m.G2
	Na = *(*int32)(unsafe.Add(a, uint32(M9)))
	*(*int32)(unsafe.Add(a, uint32(Na))) = 0
	Nb = m.G2
	Nc = m.G2
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)))
	*(*int32)(unsafe.Add(a, uint32(Nb))) = Nd + 4
	Ne = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(Ne)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = do
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(h2)+8)) = h1
	Nf = m.G2
	Ng = m.G2
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)))
	*(*int32)(unsafe.Add(a, uint32(Nf))) = Nh + 12
	pX = 0
	goto ar
lX:
	MX = m.G2
	MY = m.G2
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)))
	*(*int32)(unsafe.Add(a, uint32(MX))) = MZ - 4
	M0 = m.G2
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)))
	M2 = *(*int32)(unsafe.Add(a, uint32(M1)))
	pU = M2
	goto lY
lZ:
	M4 = *(*int32)(unsafe.Add(a, _consts[53]))
	h1 = M4
	goto l0
l1:
	m.StepsLeft = b - 1
	M6 = Fn9504(m, h1, do, h0, 2)
	a = m.M
	b = m.StepsLeft
	M7 = m.G1
	if M7 == 1 {
		goto l4
	}
	pW = M6
	goto l2
l3:
	pX = pW
	goto ar
dG:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dp
	goto dH
dI:
	pY = 0
	Nl = m.G1
	if Nl == 2 {
		goto l5
	}
	dq = 28413732
	h4 = 217
	pZ = pY
l6:
	Nt = m.G1
	if Nt == 2 {
		goto l7
	}
	p0 = pY
l8:
	NA = m.G1
	if NA == 0 {
		goto l9
	}
	h5 = pZ
ma:
	NC = m.G1
	p1 = 0
	if base.B2i32(NC == p1)|base.B2i32(p0 == p1) != 0 {
		goto mb
	}
	p3 = dq
mc:
	NF = m.G1
	if NF == 0 {
		goto md
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	NP = m.G1
	if NP == 1 {
		d = dp
		e = z
		f = dn
		g = s
		h = A
		i = 37
		goto a
	}
	h7 = p4
	goto dJ
l5:
	Nm = m.G2
	Nn = m.G2
	No = *(*int32)(unsafe.Add(a, uint32(Nn)))
	*(*int32)(unsafe.Add(a, uint32(Nm))) = No - 12
	Np = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(Np)))
	Nq = *(*int32)(unsafe.Add(a, uint32(h3)))
	Nr = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	Ns = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	dq = Nq
	h4 = Nr
	pZ = Ns
	goto l6
me:
	NG = m.G2
	NH = *(*int32)(unsafe.Add(a, uint32(NG)))
	*(*int32)(unsafe.Add(a, uint32(NH))) = 0
	NI = m.G2
	NJ = m.G2
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	*(*int32)(unsafe.Add(a, uint32(NI))) = NK + 4
	NL = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(NL)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = dq
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = h4
	*(*int32)(unsafe.Add(a, uint32(h6)+8)) = h5
	NM = m.G2
	NN = m.G2
	NO = *(*int32)(unsafe.Add(a, uint32(NN)))
	*(*int32)(unsafe.Add(a, uint32(NM))) = NO + 12
	p4 = 0
	goto as
l7:
	Nu = m.G2
	Nv = m.G2
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)))
	*(*int32)(unsafe.Add(a, uint32(Nu))) = Nw - 4
	Nx = m.G2
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)))
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	p0 = Nz
	goto l8
l9:
	NB = *(*int32)(unsafe.Add(a, _consts[53]))
	h5 = NB
	goto ma
mb:
	p2 = 1
	m.StepsLeft = b - 1
	ND = Fn9504(m, h5, dq, h4, p2)
	a = m.M
	b = m.StepsLeft
	NE = m.G1
	if NE == p2 {
		goto me
	}
	p3 = ND
	goto mc
md:
	p4 = p3
	goto as
dK:
	m.StepsLeft = b
	return h7
dM:
	p5 = 0
	NS = m.G1
	if NS == 2 {
		goto mf
	}
	dv = 28407536
	ia = 22
	p6 = p5
mg:
	N0 = m.G1
	if N0 == 2 {
		goto mh
	}
	p7 = p5
mi:
	N7 = m.G1
	if N7 == 0 {
		goto mj
	}
	ib = p6
mk:
	N9 = m.G1
	p8 = 0
	if base.B2i32(N9 == p8)|base.B2i32(p7 == p8) != 0 {
		goto ml
	}
	p9 = dv
mm:
	Oc = m.G1
	if Oc == 0 {
		goto mn
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Om = m.G1
	if Om == 1 {
		d = h8
		e = dr
		f = ds
		g = dt
		h = du
		i = 38
		goto a
	}
	dw = qa
	goto dN
mf:
	NT = m.G2
	NU = m.G2
	NV = *(*int32)(unsafe.Add(a, uint32(NU)))
	*(*int32)(unsafe.Add(a, uint32(NT))) = NV - 12
	NW = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(NW)))
	NX = *(*int32)(unsafe.Add(a, uint32(h9)))
	NY = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	NZ = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	dv = NX
	ia = NY
	p6 = NZ
	goto mg
mo:
	Od = m.G2
	Oe = *(*int32)(unsafe.Add(a, uint32(Od)))
	*(*int32)(unsafe.Add(a, uint32(Oe))) = 0
	Of = m.G2
	Og = m.G2
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)))
	*(*int32)(unsafe.Add(a, uint32(Of))) = Oh + 4
	Oi = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(Oi)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = dv
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = ia
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = ib
	Oj = m.G2
	Ok = m.G2
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)))
	*(*int32)(unsafe.Add(a, uint32(Oj))) = Ol + 12
	qa = 0
	goto at
mh:
	N1 = m.G2
	N2 = m.G2
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)))
	*(*int32)(unsafe.Add(a, uint32(N1))) = N3 - 4
	N4 = m.G2
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)))
	p7 = N6
	goto mi
mj:
	N8 = *(*int32)(unsafe.Add(a, _consts[53]))
	ib = N8
	goto mk
ml:
	m.StepsLeft = b - 1
	Oa = Fn9504(m, ib, dv, ia, 2)
	a = m.M
	b = m.StepsLeft
	Ob = m.G1
	if Ob == 1 {
		goto mo
	}
	p9 = Oa
	goto mm
mn:
	qa = p9
	goto at
dO:
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	goto dP
dQ:
	qb = 0
	Op = m.G1
	if Op == 2 {
		goto mp
	}
	dx = 28407559
	ie = 6152
	qc = qb
mq:
	Ox = m.G1
	if Ox == 2 {
		goto mr
	}
	qd = qb
ms:
	OE = m.G1
	if OE == 0 {
		goto mt
	}
	ig = qc
mu:
	OG = m.G1
	qe = 0
	if base.B2i32(OG == qe)|base.B2i32(qd == qe) != 0 {
		goto mv
	}
	qg = dx
mw:
	OJ = m.G1
	if OJ == 0 {
		goto mx
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	OT = m.G1
	if OT == 1 {
		d = dw
		e = dr
		f = ds
		g = dt
		h = du
		i = 39
		goto a
	}
	ii = qh
	goto dR
mp:
	Oq = m.G2
	Or = m.G2
	Os = *(*int32)(unsafe.Add(a, uint32(Or)))
	*(*int32)(unsafe.Add(a, uint32(Oq))) = Os - 12
	Ot = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(Ot)))
	Ou = *(*int32)(unsafe.Add(a, uint32(id)))
	Ov = *(*int32)(unsafe.Add(a, uint32(id)+4))
	Ow = *(*int32)(unsafe.Add(a, uint32(id)+8))
	dx = Ou
	ie = Ov
	qc = Ow
	goto mq
my:
	OK = m.G2
	OL = *(*int32)(unsafe.Add(a, uint32(OK)))
	*(*int32)(unsafe.Add(a, uint32(OL))) = 0
	OM = m.G2
	ON = m.G2
	OO = *(*int32)(unsafe.Add(a, uint32(ON)))
	*(*int32)(unsafe.Add(a, uint32(OM))) = OO + 4
	OP = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(OP)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = dx
	*(*int32)(unsafe.Add(a, uint32(ih)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(ih)+8)) = ig
	OQ = m.G2
	OR = m.G2
	OS = *(*int32)(unsafe.Add(a, uint32(OR)))
	*(*int32)(unsafe.Add(a, uint32(OQ))) = OS + 12
	qh = 0
	goto au
mr:
	Oy = m.G2
	Oz = m.G2
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)))
	*(*int32)(unsafe.Add(a, uint32(Oy))) = OA - 4
	OB = m.G2
	OC = *(*int32)(unsafe.Add(a, uint32(OB)))
	OD = *(*int32)(unsafe.Add(a, uint32(OC)))
	qd = OD
	goto ms
mt:
	OF = *(*int32)(unsafe.Add(a, _consts[53]))
	ig = OF
	goto mu
mv:
	qf = 1
	m.StepsLeft = b - 1
	OH = Fn9504(m, ig, dx, ie, qf)
	a = m.M
	b = m.StepsLeft
	OI = m.G1
	if OI == qf {
		goto my
	}
	qg = OH
	goto mw
mx:
	qh = qg
	goto au
dS:
	m.StepsLeft = b
	return ii
dU:
	qk = 0
	if dy != 0 {
		al = ij
		qp = dy
		bc = qk
		bd = ik
		be = qk
		goto dX
	}
	m.StepsLeft = b
	return 2
dV:
	ql = base.B2i32(bb == 8)
	qm = base.B2i32(ba == 0)
	if ba == 0 {
		B = dz
		iz = qm
		t = ql
		u = bb
		v = dA
		goto C
	}
	qn = qm
	qo = ql
	goto dW
dY:
	qq = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if qq == 0 {
		goto mz
	}
	im = 28413963
	am = al
	in = 6
	bf = qq
mA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bf != qr {
		dB = am
		dC = bf
		goto v
	}
	if qr == 0 {
		dB = am
		dC = bf
		goto v
	}
	if in == 0 {
		dB = am
		dC = bf
		goto v
	}
	io = 1
	qs = am + io
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	if qt != 0 {
		im = im + io
		am = qs
		in = in - io
		bf = qt
		goto mA
	}
	dB = qs
	dC = 0
v:
	qu = dB
	qv = dC
mB:
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(qu))))
	ip = qv - OY
	if ip != 0 {
		B = al
		iz = ip
		t = bc
		u = bd
		v = be
		goto C
	}
	dD = ip
	goto dZ
mz:
	qu = al
	qv = 0
	goto mB
d0:
	qw = 0
	O0 = m.G1
	if O0 == 2 {
		goto mC
	}
	dE = 28413952
	ir = 18
	qx = qw
mD:
	O8 = m.G1
	if O8 == 2 {
		goto mE
	}
	qy = qw
mF:
	Pf = m.G1
	if Pf == 0 {
		goto mG
	}
	is = qx
mH:
	Ph = m.G1
	qz = 0
	if base.B2i32(Ph == qz)|base.B2i32(qy == qz) != 0 {
		goto mI
	}
	qA = dE
mJ:
	Pk = m.G1
	if Pk == 0 {
		goto mK
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Pu = m.G1
	if Pu == 1 {
		d = al
		e = dD
		f = bc
		g = bd
		h = be
		i = 40
		goto a
	}
	dF = qB
	goto d1
mC:
	O1 = m.G2
	O2 = m.G2
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	*(*int32)(unsafe.Add(a, uint32(O1))) = O3 - 12
	O4 = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(O4)))
	O5 = *(*int32)(unsafe.Add(a, uint32(iq)))
	O6 = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	O7 = *(*int32)(unsafe.Add(a, uint32(iq)+8))
	dE = O5
	ir = O6
	qx = O7
	goto mD
mL:
	Pl = m.G2
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)))
	*(*int32)(unsafe.Add(a, uint32(Pm))) = 0
	Pn = m.G2
	Po = m.G2
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	*(*int32)(unsafe.Add(a, uint32(Pn))) = Pp + 4
	Pq = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(Pq)))
	*(*int32)(unsafe.Add(a, uint32(it))) = dE
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = ir
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = is
	Pr = m.G2
	Ps = m.G2
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)))
	*(*int32)(unsafe.Add(a, uint32(Pr))) = Pt + 12
	qB = 0
	goto av
mE:
	O9 = m.G2
	Pa = m.G2
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)))
	*(*int32)(unsafe.Add(a, uint32(O9))) = Pb - 4
	Pc = m.G2
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)))
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)))
	qy = Pe
	goto mF
mG:
	Pg = *(*int32)(unsafe.Add(a, _consts[53]))
	is = Pg
	goto mH
mI:
	m.StepsLeft = b - 1
	Pi = Fn9504(m, is, dE, ir, 2)
	a = m.M
	b = m.StepsLeft
	Pj = m.G1
	if Pj == 1 {
		goto mL
	}
	qA = Pi
	goto mJ
mK:
	qB = qA
	goto av
d2:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	goto d3
d4:
	qC = 0
	Px = m.G1
	if Px == 2 {
		goto mM
	}
	dG = 28413971
	iv = 537
	qD = qC
mN:
	PF = m.G1
	if PF == 2 {
		goto mO
	}
	qE = qC
mP:
	PM = m.G1
	if PM == 0 {
		goto mQ
	}
	iw = qD
mR:
	PO = m.G1
	qF = 0
	if base.B2i32(PO == qF)|base.B2i32(qE == qF) != 0 {
		goto mS
	}
	qH = dG
mT:
	PR = m.G1
	if PR == 0 {
		goto mU
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	P1 = m.G1
	if P1 == 1 {
		d = dF
		e = dD
		f = bc
		g = bd
		h = be
		i = 41
		goto a
	}
	iy = qI
	goto d5
mM:
	Py = m.G2
	Pz = m.G2
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)))
	*(*int32)(unsafe.Add(a, uint32(Py))) = PA - 12
	PB = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(PB)))
	PC = *(*int32)(unsafe.Add(a, uint32(iu)))
	PD = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	PE = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	dG = PC
	iv = PD
	qD = PE
	goto mN
mV:
	PS = m.G2
	PT = *(*int32)(unsafe.Add(a, uint32(PS)))
	*(*int32)(unsafe.Add(a, uint32(PT))) = 0
	PU = m.G2
	PV = m.G2
	PW = *(*int32)(unsafe.Add(a, uint32(PV)))
	*(*int32)(unsafe.Add(a, uint32(PU))) = PW + 4
	PX = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(PX)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = dG
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = iv
	*(*int32)(unsafe.Add(a, uint32(ix)+8)) = iw
	PY = m.G2
	PZ = m.G2
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)))
	*(*int32)(unsafe.Add(a, uint32(PY))) = P0 + 12
	qI = 0
	goto aw
mO:
	PG = m.G2
	PH = m.G2
	PI = *(*int32)(unsafe.Add(a, uint32(PH)))
	*(*int32)(unsafe.Add(a, uint32(PG))) = PI - 4
	PJ = m.G2
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	PL = *(*int32)(unsafe.Add(a, uint32(PK)))
	qE = PL
	goto mP
mQ:
	PN = *(*int32)(unsafe.Add(a, _consts[53]))
	iw = PN
	goto mR
mS:
	qG = 1
	m.StepsLeft = b - 1
	PP = Fn9504(m, iw, dG, iv, qG)
	a = m.M
	b = m.StepsLeft
	PQ = m.G1
	if PQ == qG {
		goto mV
	}
	qH = PP
	goto mT
mU:
	qI = qH
	goto aw
d6:
	m.StepsLeft = b
	return iy
d7:
	dH = iz
	goto d8
d9:
	if dH != 0 {
		ao = B
		iN = dH
		goto D
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if qJ == 0 {
		goto mW
	}
	iA = 28414523
	an = B
	iB = 10
	bg = qJ
mX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bg != qK {
		dI = an
		dJ = bg
		goto w
	}
	if qK == 0 {
		dI = an
		dJ = bg
		goto w
	}
	if iB == 0 {
		dI = an
		dJ = bg
		goto w
	}
	iC = 1
	qL = an + iC
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(iA))))
	if qM != 0 {
		iA = iA + iC
		an = qL
		iB = iB - iC
		bg = qM
		goto mX
	}
	dI = qL
	dJ = 0
w:
	qN = dI
	qO = dJ
mY:
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(qN))))
	iD = qO - P5
	if iD != 0 {
		ao = B
		iN = iD
		goto D
	}
	dK = iD
	goto ea
mW:
	qN = B
	qO = 0
	goto mY
eb:
	qP = 0
	P7 = m.G1
	if P7 == 2 {
		goto mZ
	}
	dL = 28414512
	iF = 22
	qQ = qP
m0:
	Qf = m.G1
	if Qf == 2 {
		goto m1
	}
	qR = qP
m2:
	Qm = m.G1
	if Qm == 0 {
		goto m3
	}
	iG = qQ
m4:
	Qo = m.G1
	qS = 0
	if base.B2i32(Qo == qS)|base.B2i32(qR == qS) != 0 {
		goto m5
	}
	qT = dL
m6:
	Qr = m.G1
	if Qr == 0 {
		goto m7
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	QB = m.G1
	if QB == 1 {
		d = B
		e = dK
		f = t
		g = u
		h = v
		i = 42
		goto a
	}
	dM = qU
	goto ec
mZ:
	P8 = m.G2
	P9 = m.G2
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)))
	*(*int32)(unsafe.Add(a, uint32(P8))) = Qa - 12
	Qb = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(Qb)))
	Qc = *(*int32)(unsafe.Add(a, uint32(iE)))
	Qd = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	Qe = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	dL = Qc
	iF = Qd
	qQ = Qe
	goto m0
m8:
	Qs = m.G2
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)))
	*(*int32)(unsafe.Add(a, uint32(Qt))) = 0
	Qu = m.G2
	Qv = m.G2
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)))
	*(*int32)(unsafe.Add(a, uint32(Qu))) = Qw + 4
	Qx = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(Qx)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dL
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = iF
	*(*int32)(unsafe.Add(a, uint32(iH)+8)) = iG
	Qy = m.G2
	Qz = m.G2
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)))
	*(*int32)(unsafe.Add(a, uint32(Qy))) = QA + 12
	qU = 0
	goto ax
m1:
	Qg = m.G2
	Qh = m.G2
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)))
	*(*int32)(unsafe.Add(a, uint32(Qg))) = Qi - 4
	Qj = m.G2
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)))
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)))
	qR = Ql
	goto m2
m3:
	Qn = *(*int32)(unsafe.Add(a, _consts[53]))
	iG = Qn
	goto m4
m5:
	m.StepsLeft = b - 1
	Qp = Fn9504(m, iG, dL, iF, 2)
	a = m.M
	b = m.StepsLeft
	Qq = m.G1
	if Qq == 1 {
		goto m8
	}
	qT = Qp
	goto m6
m7:
	qU = qT
	goto ax
ed:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	goto ee
ef:
	qV = 0
	QE = m.G1
	if QE == 2 {
		goto m9
	}
	dN = 28414535
	iJ = 459
	qW = qV
na:
	QM = m.G1
	if QM == 2 {
		goto nb
	}
	qX = qV
nc:
	QT = m.G1
	if QT == 0 {
		goto nd
	}
	iK = qW
ne:
	QV = m.G1
	qY = 0
	if base.B2i32(QV == qY)|base.B2i32(qX == qY) != 0 {
		goto nf
	}
	q0 = dN
ng:
	QY = m.G1
	if QY == 0 {
		goto nh
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Q8 = m.G1
	if Q8 == 1 {
		d = dM
		e = dK
		f = t
		g = u
		h = v
		i = 43
		goto a
	}
	iM = q1
	goto eg
m9:
	QF = m.G2
	QG = m.G2
	QH = *(*int32)(unsafe.Add(a, uint32(QG)))
	*(*int32)(unsafe.Add(a, uint32(QF))) = QH - 12
	QI = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(QI)))
	QJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	QK = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	QL = *(*int32)(unsafe.Add(a, uint32(iI)+8))
	dN = QJ
	iJ = QK
	qW = QL
	goto na
ni:
	QZ = m.G2
	Q0 = *(*int32)(unsafe.Add(a, uint32(QZ)))
	*(*int32)(unsafe.Add(a, uint32(Q0))) = 0
	Q1 = m.G2
	Q2 = m.G2
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)))
	*(*int32)(unsafe.Add(a, uint32(Q1))) = Q3 + 4
	Q4 = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(Q4)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = dN
	*(*int32)(unsafe.Add(a, uint32(iL)+4)) = iJ
	*(*int32)(unsafe.Add(a, uint32(iL)+8)) = iK
	Q5 = m.G2
	Q6 = m.G2
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)))
	*(*int32)(unsafe.Add(a, uint32(Q5))) = Q7 + 12
	q1 = 0
	goto ay
nb:
	QN = m.G2
	QO = m.G2
	QP = *(*int32)(unsafe.Add(a, uint32(QO)))
	*(*int32)(unsafe.Add(a, uint32(QN))) = QP - 4
	QQ = m.G2
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)))
	QS = *(*int32)(unsafe.Add(a, uint32(QR)))
	qX = QS
	goto nc
nd:
	QU = *(*int32)(unsafe.Add(a, _consts[53]))
	iK = QU
	goto ne
nf:
	qZ = 1
	m.StepsLeft = b - 1
	QW = Fn9504(m, iK, dN, iJ, qZ)
	a = m.M
	b = m.StepsLeft
	QX = m.G1
	if QX == qZ {
		goto ni
	}
	q0 = QW
	goto ng
nh:
	q1 = q0
	goto ay
eh:
	m.StepsLeft = b
	return iM
ei:
	bh = iN
	goto ej
ek:
	if bh != 0 {
		dT = ao
		goto et
	}
	q2 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if q2 == 0 {
		goto nj
	}
	iO = 28415019
	ap = ao
	iP = 7
	bi = q2
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bi != q3 {
		dO = ap
		dP = bi
		goto x
	}
	if q3 == 0 {
		dO = ap
		dP = bi
		goto x
	}
	if iP == 0 {
		dO = ap
		dP = bi
		goto x
	}
	iQ = 1
	q4 = ap + iQ
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	if q5 != 0 {
		iO = iO + iQ
		ap = q4
		iP = iP - iQ
		bi = q5
		goto nk
	}
	dO = q4
	dP = 0
x:
	q6 = dO
	q7 = dP
nl:
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(q6))))
	q8 = 0
	q9 = base.B2i32(q7-Rc == q8)
	if q9 == q8 {
		goto nm
	}
	iR = q9
	goto el
nj:
	q6 = ao
	q7 = 0
	goto nl
nm:
	m.StepsLeft = b
	return 2
em:
	ra = 0
	Re = m.G1
	if Re == 2 {
		goto nn
	}
	dQ = 28415008
	iT = 19
	rb = ra
no:
	Rm = m.G1
	if Rm == 2 {
		goto np
	}
	rc = ra
nq:
	Rt = m.G1
	if Rt == 0 {
		goto nr
	}
	iU = rb
ns:
	Rv = m.G1
	rd = 0
	if base.B2i32(Rv == rd)|base.B2i32(rc == rd) != 0 {
		goto nt
	}
	re = dQ
nu:
	Ry = m.G1
	if Ry == 0 {
		goto nv
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	RI = m.G1
	if RI == 1 {
		d = iR
		e = bh
		f = t
		g = u
		h = v
		i = 44
		goto a
	}
	dR = rf
	goto en
nn:
	Rf = m.G2
	Rg = m.G2
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)))
	*(*int32)(unsafe.Add(a, uint32(Rf))) = Rh - 12
	Ri = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(Ri)))
	Rj = *(*int32)(unsafe.Add(a, uint32(iS)))
	Rk = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	Rl = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	dQ = Rj
	iT = Rk
	rb = Rl
	goto no
nw:
	Rz = m.G2
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)))
	*(*int32)(unsafe.Add(a, uint32(RA))) = 0
	RB = m.G2
	RC = m.G2
	RD = *(*int32)(unsafe.Add(a, uint32(RC)))
	*(*int32)(unsafe.Add(a, uint32(RB))) = RD + 4
	RE = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(RE)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = dQ
	*(*int32)(unsafe.Add(a, uint32(iV)+4)) = iT
	*(*int32)(unsafe.Add(a, uint32(iV)+8)) = iU
	RF = m.G2
	RG = m.G2
	RH = *(*int32)(unsafe.Add(a, uint32(RG)))
	*(*int32)(unsafe.Add(a, uint32(RF))) = RH + 12
	rf = 0
	goto az
np:
	Rn = m.G2
	Ro = m.G2
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	*(*int32)(unsafe.Add(a, uint32(Rn))) = Rp - 4
	Rq = m.G2
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)))
	Rs = *(*int32)(unsafe.Add(a, uint32(Rr)))
	rc = Rs
	goto nq
nr:
	Ru = *(*int32)(unsafe.Add(a, _consts[53]))
	iU = Ru
	goto ns
nt:
	m.StepsLeft = b - 1
	Rw = Fn9504(m, iU, dQ, iT, 2)
	a = m.M
	b = m.StepsLeft
	Rx = m.G1
	if Rx == 1 {
		goto nw
	}
	re = Rw
	goto nu
nv:
	rf = re
	goto az
eo:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dR
	goto ep
eq:
	rg = 0
	RL = m.G1
	if RL == 2 {
		goto nx
	}
	dS = 28415028
	iX = 346
	rh = rg
ny:
	RT = m.G1
	if RT == 2 {
		goto nz
	}
	ri = rg
nA:
	R0 = m.G1
	if R0 == 0 {
		goto nB
	}
	iY = rh
nC:
	R2 = m.G1
	rj = 0
	if base.B2i32(R2 == rj)|base.B2i32(ri == rj) != 0 {
		goto nD
	}
	rl = dS
nE:
	R5 = m.G1
	if R5 == 0 {
		goto nF
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Sf = m.G1
	if Sf == 1 {
		d = dR
		e = bh
		f = t
		g = u
		h = v
		i = 45
		goto a
	}
	i0 = rm
	goto er
nx:
	RM = m.G2
	RN = m.G2
	RO = *(*int32)(unsafe.Add(a, uint32(RN)))
	*(*int32)(unsafe.Add(a, uint32(RM))) = RO - 12
	RP = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(RP)))
	RQ = *(*int32)(unsafe.Add(a, uint32(iW)))
	RR = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	RS = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	dS = RQ
	iX = RR
	rh = RS
	goto ny
nG:
	R6 = m.G2
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)))
	*(*int32)(unsafe.Add(a, uint32(R7))) = 0
	R8 = m.G2
	R9 = m.G2
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)))
	*(*int32)(unsafe.Add(a, uint32(R8))) = Sa + 4
	Sb = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(Sb)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dS
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = iX
	*(*int32)(unsafe.Add(a, uint32(iZ)+8)) = iY
	Sc = m.G2
	Sd = m.G2
	Se = *(*int32)(unsafe.Add(a, uint32(Sd)))
	*(*int32)(unsafe.Add(a, uint32(Sc))) = Se + 12
	rm = 0
	goto aA
nz:
	RU = m.G2
	RV = m.G2
	RW = *(*int32)(unsafe.Add(a, uint32(RV)))
	*(*int32)(unsafe.Add(a, uint32(RU))) = RW - 4
	RX = m.G2
	RY = *(*int32)(unsafe.Add(a, uint32(RX)))
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)))
	ri = RZ
	goto nA
nB:
	R1 = *(*int32)(unsafe.Add(a, _consts[53]))
	iY = R1
	goto nC
nD:
	rk = 1
	m.StepsLeft = b - 1
	R3 = Fn9504(m, iY, dS, iX, rk)
	a = m.M
	b = m.StepsLeft
	R4 = m.G1
	if R4 == rk {
		goto nG
	}
	rl = R3
	goto nE
nF:
	rm = rl
	goto aA
es:
	m.StepsLeft = b
	return i0
eu:
	i1 = 2
	if u != 9 {
		jE = i1
		goto E
	}
	rn = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if rn == 0 {
		goto nH
	}
	i2 = 28415387
	aq = dT
	i3 = 8
	bj = rn
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bj != ro {
		dU = aq
		dV = bj
		goto y
	}
	if ro == 0 {
		dU = aq
		dV = bj
		goto y
	}
	if i3 == 0 {
		dU = aq
		dV = bj
		goto y
	}
	i4 = 1
	rp = aq + i4
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	if rq != 0 {
		i2 = i2 + i4
		aq = rp
		i3 = i3 - i4
		bj = rq
		goto nI
	}
	dU = rp
	dV = 0
y:
	rr = dU
	rs = dV
nJ:
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(rr))))
	rt = rs - Si
	if rt != 0 {
		jE = i1
		goto E
	}
	i5 = rt
	dW = i1
	goto ev
nH:
	rr = dT
	rs = 0
	goto nJ
ew:
	ru = 0
	Sk = m.G1
	if Sk == 2 {
		goto nK
	}
	dX = 28415376
	i7 = 20
	rv = ru
nL:
	Ss = m.G1
	if Ss == 2 {
		goto nM
	}
	rw = ru
nN:
	Sz = m.G1
	if Sz == 0 {
		goto nO
	}
	i8 = rv
nP:
	SB = m.G1
	rx = 0
	if base.B2i32(SB == rx)|base.B2i32(rw == rx) != 0 {
		goto nQ
	}
	ry = dX
nR:
	SE = m.G1
	if SE == 0 {
		goto nS
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	SO = m.G1
	if SO == 1 {
		d = i5
		e = dW
		f = t
		g = u
		h = v
		i = 46
		goto a
	}
	dY = rz
	goto ex
nK:
	Sl = m.G2
	Sm = m.G2
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)))
	*(*int32)(unsafe.Add(a, uint32(Sl))) = Sn - 12
	So = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(So)))
	Sp = *(*int32)(unsafe.Add(a, uint32(i6)))
	Sq = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	Sr = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	dX = Sp
	i7 = Sq
	rv = Sr
	goto nL
nT:
	SF = m.G2
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	*(*int32)(unsafe.Add(a, uint32(SG))) = 0
	SH = m.G2
	SI = m.G2
	SJ = *(*int32)(unsafe.Add(a, uint32(SI)))
	*(*int32)(unsafe.Add(a, uint32(SH))) = SJ + 4
	SK = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(SK)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = dX
	*(*int32)(unsafe.Add(a, uint32(i9)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(i9)+8)) = i8
	SL = m.G2
	SM = m.G2
	SN = *(*int32)(unsafe.Add(a, uint32(SM)))
	*(*int32)(unsafe.Add(a, uint32(SL))) = SN + 12
	rz = 0
	goto aB
nM:
	St = m.G2
	Su = m.G2
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)))
	*(*int32)(unsafe.Add(a, uint32(St))) = Sv - 4
	Sw = m.G2
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw)))
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)))
	rw = Sy
	goto nN
nO:
	SA = *(*int32)(unsafe.Add(a, _consts[53]))
	i8 = SA
	goto nP
nQ:
	m.StepsLeft = b - 1
	SC = Fn9504(m, i8, dX, i7, 2)
	a = m.M
	b = m.StepsLeft
	SD = m.G1
	if SD == 1 {
		goto nT
	}
	ry = SC
	goto nR
nS:
	rz = ry
	goto aB
ey:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	goto ez
eA:
	rA = 0
	SR = m.G1
	if SR == 2 {
		goto nU
	}
	dZ = 28415397
	jb = 73
	rB = rA
nV:
	SZ = m.G1
	if SZ == 2 {
		goto nW
	}
	rC = rA
nX:
	S6 = m.G1
	if S6 == 0 {
		goto nY
	}
	jc = rB
nZ:
	S8 = m.G1
	rD = 0
	if base.B2i32(S8 == rD)|base.B2i32(rC == rD) != 0 {
		goto n0
	}
	rF = dZ
n1:
	Tb = m.G1
	if Tb == 0 {
		goto n2
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Tl = m.G1
	if Tl == 1 {
		d = dY
		e = dW
		f = t
		g = u
		h = v
		i = 47
		goto a
	}
	je = rG
	goto eB
nU:
	SS = m.G2
	ST = m.G2
	SU = *(*int32)(unsafe.Add(a, uint32(ST)))
	*(*int32)(unsafe.Add(a, uint32(SS))) = SU - 12
	SV = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(SV)))
	SW = *(*int32)(unsafe.Add(a, uint32(ja)))
	SX = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	SY = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	dZ = SW
	jb = SX
	rB = SY
	goto nV
n3:
	Tc = m.G2
	Td = *(*int32)(unsafe.Add(a, uint32(Tc)))
	*(*int32)(unsafe.Add(a, uint32(Td))) = 0
	Te = m.G2
	Tf = m.G2
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)))
	*(*int32)(unsafe.Add(a, uint32(Te))) = Tg + 4
	Th = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(Th)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = dZ
	*(*int32)(unsafe.Add(a, uint32(jd)+4)) = jb
	*(*int32)(unsafe.Add(a, uint32(jd)+8)) = jc
	Ti = m.G2
	Tj = m.G2
	Tk = *(*int32)(unsafe.Add(a, uint32(Tj)))
	*(*int32)(unsafe.Add(a, uint32(Ti))) = Tk + 12
	rG = 0
	goto aC
nW:
	S0 = m.G2
	S1 = m.G2
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)))
	*(*int32)(unsafe.Add(a, uint32(S0))) = S2 - 4
	S3 = m.G2
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)))
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)))
	rC = S5
	goto nX
nY:
	S7 = *(*int32)(unsafe.Add(a, _consts[53]))
	jc = S7
	goto nZ
n0:
	rE = 1
	m.StepsLeft = b - 1
	S9 = Fn9504(m, jc, dZ, jb, rE)
	a = m.M
	b = m.StepsLeft
	Ta = m.G1
	if Ta == rE {
		goto n3
	}
	rF = S9
	goto n1
n2:
	rG = rF
	goto aC
eC:
	m.StepsLeft = b
	return je
eE:
	rI = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if rI == 0 {
		goto n4
	}
	jf = 28415483
	as = ar
	jg = 3
	bn = rI
n5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bn != rJ {
		d0 = as
		d1 = bn
		goto z
	}
	if rJ == 0 {
		d0 = as
		d1 = bn
		goto z
	}
	if jg == 0 {
		d0 = as
		d1 = bn
		goto z
	}
	jh = 1
	rK = as + jh
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	if rL != 0 {
		jf = jf + jh
		as = rK
		jg = jg - jh
		bn = rL
		goto n5
	}
	d0 = rK
	d1 = 0
z:
	rM = d0
	rN = d1
n6:
	To = int32(*(*uint8)(unsafe.Add(a, uint32(rM))))
	E = rN - To
	goto eF
n4:
	rM = ar
	rN = 0
	goto n6
eG:
	rO = Tp
	goto eH
eI:
	Tq = m.G1
	if base.B2i32(Tq == 0)|base.B2i32(c == 48) != 0 {
		goto n7
	}
	d3 = ar
n8:
	TW = m.G1
	if TW == 0 {
		goto n9
	}
oa:
	TX = m.G1
	if base.B2i32(TX == 0)|base.B2i32(c == 49) != 0 {
		goto ob
	}
	jq = d3
oc:
	Ut = m.G1
	if Ut == 0 {
		goto od
	}
	d5 = jq
	goto eJ
n7:
	rP = 0
	Tr = m.G1
	if Tr == 2 {
		goto oe
	}
	d2 = 28415472
	jj = 15
	rQ = rP
of:
	Tz = m.G1
	if Tz == 2 {
		goto og
	}
	rR = rP
oh:
	TG = m.G1
	if TG == 0 {
		goto oi
	}
	jk = rQ
oj:
	TI = m.G1
	rS = 0
	if base.B2i32(TI == rS)|base.B2i32(rR == rS) != 0 {
		goto ok
	}
	rT = d2
ol:
	TL = m.G1
	if TL == 0 {
		goto om
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	TV = m.G1
	if TV == 1 {
		d = ar
		e = E
		f = bk
		g = bl
		h = bm
		i = 48
		goto a
	}
	d3 = rU
	goto n8
oe:
	Ts = m.G2
	Tt = m.G2
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)))
	*(*int32)(unsafe.Add(a, uint32(Ts))) = Tu - 12
	Tv = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(Tv)))
	Tw = *(*int32)(unsafe.Add(a, uint32(ji)))
	Tx = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	Ty = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	d2 = Tw
	jj = Tx
	rQ = Ty
	goto of
on:
	TM = m.G2
	TN = *(*int32)(unsafe.Add(a, uint32(TM)))
	*(*int32)(unsafe.Add(a, uint32(TN))) = 0
	TO = m.G2
	TP = m.G2
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)))
	*(*int32)(unsafe.Add(a, uint32(TO))) = TQ + 4
	TR = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(TR)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = d2
	*(*int32)(unsafe.Add(a, uint32(jl)+4)) = jj
	*(*int32)(unsafe.Add(a, uint32(jl)+8)) = jk
	TS = m.G2
	TT = m.G2
	TU = *(*int32)(unsafe.Add(a, uint32(TT)))
	*(*int32)(unsafe.Add(a, uint32(TS))) = TU + 12
	rU = 0
	goto aD
og:
	TA = m.G2
	TB = m.G2
	TC = *(*int32)(unsafe.Add(a, uint32(TB)))
	*(*int32)(unsafe.Add(a, uint32(TA))) = TC - 4
	TD = m.G2
	TE = *(*int32)(unsafe.Add(a, uint32(TD)))
	TF = *(*int32)(unsafe.Add(a, uint32(TE)))
	rR = TF
	goto oh
oi:
	TH = *(*int32)(unsafe.Add(a, _consts[53]))
	jk = TH
	goto oj
ok:
	m.StepsLeft = b - 1
	TJ = Fn9504(m, jk, d2, jj, 2)
	a = m.M
	b = m.StepsLeft
	TK = m.G1
	if TK == 1 {
		goto on
	}
	rT = TJ
	goto ol
om:
	rU = rT
	goto aD
n9:
	*(*int32)(unsafe.Add(a, uint32(l))) = 10
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	goto oa
ob:
	rV = 0
	TY = m.G1
	if TY == 2 {
		goto oo
	}
	d4 = 28415488
	jn = 19149
	rW = rV
op:
	T6 = m.G1
	if T6 == 2 {
		goto oq
	}
	rX = rV
or:
	Ud = m.G1
	if Ud == 0 {
		goto os
	}
	jo = rW
ot:
	Uf = m.G1
	rY = 0
	if base.B2i32(Uf == rY)|base.B2i32(rX == rY) != 0 {
		goto ou
	}
	r0 = d4
ov:
	Ui = m.G1
	if Ui == 0 {
		goto ow
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Us = m.G1
	if Us == 1 {
		d = d3
		e = E
		f = bk
		g = bl
		h = bm
		i = 49
		goto a
	}
	jq = r1
	goto oc
oo:
	TZ = m.G2
	T0 = m.G2
	T1 = *(*int32)(unsafe.Add(a, uint32(T0)))
	*(*int32)(unsafe.Add(a, uint32(TZ))) = T1 - 12
	T2 = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(T2)))
	T3 = *(*int32)(unsafe.Add(a, uint32(jm)))
	T4 = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	T5 = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	d4 = T3
	jn = T4
	rW = T5
	goto op
ox:
	Uj = m.G2
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)))
	*(*int32)(unsafe.Add(a, uint32(Uk))) = 0
	Ul = m.G2
	Um = m.G2
	Un = *(*int32)(unsafe.Add(a, uint32(Um)))
	*(*int32)(unsafe.Add(a, uint32(Ul))) = Un + 4
	Uo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(Uo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = d4
	*(*int32)(unsafe.Add(a, uint32(jp)+4)) = jn
	*(*int32)(unsafe.Add(a, uint32(jp)+8)) = jo
	Up = m.G2
	Uq = m.G2
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)))
	*(*int32)(unsafe.Add(a, uint32(Up))) = Ur + 12
	r1 = 0
	goto aE
oq:
	T7 = m.G2
	T8 = m.G2
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)))
	*(*int32)(unsafe.Add(a, uint32(T7))) = T9 - 4
	Ua = m.G2
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)))
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)))
	rX = Uc
	goto or
os:
	Ue = *(*int32)(unsafe.Add(a, _consts[53]))
	jo = Ue
	goto ot
ou:
	rZ = 1
	m.StepsLeft = b - 1
	Ug = Fn9504(m, jo, d4, jn, rZ)
	a = m.M
	b = m.StepsLeft
	Uh = m.G1
	if Uh == rZ {
		goto ox
	}
	r0 = Ug
	goto ov
ow:
	r1 = r0
	goto aE
od:
	m.StepsLeft = b
	return jq
eK:
	r2 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if r2 == 0 {
		goto oy
	}
	jr = 28434651
	at = d5
	js = 3
	bo = r2
oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bo != r3 {
		d6 = at
		d7 = bo
		goto A
	}
	if r3 == 0 {
		d6 = at
		d7 = bo
		goto A
	}
	if js == 0 {
		d6 = at
		d7 = bo
		goto A
	}
	jt = 1
	r4 = at + jt
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(jr))))
	if r5 != 0 {
		jr = jr + jt
		at = r4
		js = js - jt
		bo = r5
		goto oz
	}
	d6 = r4
	d7 = 0
A:
	r6 = d6
	r7 = d7
oA:
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(r6))))
	r8 = 0
	r9 = base.B2i32(r7-Uv == r8)
	if r9 == r8 {
		goto oB
	}
	ju = r9
	goto eL
oy:
	r6 = d5
	r7 = 0
	goto oA
oB:
	m.StepsLeft = b
	return 2
eM:
	sa = 0
	Ux = m.G1
	if Ux == 2 {
		goto oC
	}
	d8 = 28434640
	jw = 15
	sb = sa
oD:
	UF = m.G1
	if UF == 2 {
		goto oE
	}
	sc = sa
oF:
	UM = m.G1
	if UM == 0 {
		goto oG
	}
	jx = sb
oH:
	UO = m.G1
	sd = 0
	if base.B2i32(UO == sd)|base.B2i32(sc == sd) != 0 {
		goto oI
	}
	se = d8
oJ:
	UR = m.G1
	if UR == 0 {
		goto oK
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	U1 = m.G1
	if U1 == 1 {
		d = ju
		e = E
		f = bk
		g = bl
		h = bm
		i = 50
		goto a
	}
	jz = sf
	goto eN
oC:
	Uy = m.G2
	Uz = m.G2
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)))
	*(*int32)(unsafe.Add(a, uint32(Uy))) = UA - 12
	UB = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(UB)))
	UC = *(*int32)(unsafe.Add(a, uint32(jv)))
	UD = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	UE = *(*int32)(unsafe.Add(a, uint32(jv)+8))
	d8 = UC
	jw = UD
	sb = UE
	goto oD
oL:
	US = m.G2
	UT = *(*int32)(unsafe.Add(a, uint32(US)))
	*(*int32)(unsafe.Add(a, uint32(UT))) = 0
	UU = m.G2
	UV = m.G2
	UW = *(*int32)(unsafe.Add(a, uint32(UV)))
	*(*int32)(unsafe.Add(a, uint32(UU))) = UW + 4
	UX = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(UX)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = d8
	*(*int32)(unsafe.Add(a, uint32(jy)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(jy)+8)) = jx
	UY = m.G2
	UZ = m.G2
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)))
	*(*int32)(unsafe.Add(a, uint32(UY))) = U0 + 12
	sf = 0
	goto aF
oE:
	UG = m.G2
	UH = m.G2
	UI = *(*int32)(unsafe.Add(a, uint32(UH)))
	*(*int32)(unsafe.Add(a, uint32(UG))) = UI - 4
	UJ = m.G2
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)))
	UL = *(*int32)(unsafe.Add(a, uint32(UK)))
	sc = UL
	goto oF
oG:
	UN = *(*int32)(unsafe.Add(a, _consts[53]))
	jx = UN
	goto oH
oI:
	m.StepsLeft = b - 1
	UP = Fn9504(m, jx, d8, jw, 2)
	a = m.M
	b = m.StepsLeft
	UQ = m.G1
	if UQ == 1 {
		goto oL
	}
	se = UP
	goto oJ
oK:
	sf = se
	goto aF
eO:
	*(*int32)(unsafe.Add(a, uint32(l))) = 10
	*(*int32)(unsafe.Add(a, uint32(k))) = jz
	goto eP
eQ:
	sg = 0
	U4 = m.G1
	if U4 == 2 {
		goto oM
	}
	d9 = 28434656
	jB = 9463
	sh = sg
oN:
	Vc = m.G1
	if Vc == 2 {
		goto oO
	}
	si = sg
oP:
	Vj = m.G1
	if Vj == 0 {
		goto oQ
	}
	jC = sh
oR:
	Vl = m.G1
	sj = 0
	if base.B2i32(Vl == sj)|base.B2i32(si == sj) != 0 {
		goto oS
	}
	sl = d9
oT:
	Vo = m.G1
	if Vo == 0 {
		goto oU
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Vy = m.G1
	if Vy == 1 {
		d = jz
		e = E
		f = bk
		g = bl
		h = bm
		i = 51
		goto a
	}
	sn = sm
	goto eR
oM:
	U5 = m.G2
	U6 = m.G2
	U7 = *(*int32)(unsafe.Add(a, uint32(U6)))
	*(*int32)(unsafe.Add(a, uint32(U5))) = U7 - 12
	U8 = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(U8)))
	U9 = *(*int32)(unsafe.Add(a, uint32(jA)))
	Va = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	Vb = *(*int32)(unsafe.Add(a, uint32(jA)+8))
	d9 = U9
	jB = Va
	sh = Vb
	goto oN
oV:
	Vp = m.G2
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)))
	*(*int32)(unsafe.Add(a, uint32(Vq))) = 0
	Vr = m.G2
	Vs = m.G2
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)))
	*(*int32)(unsafe.Add(a, uint32(Vr))) = Vt + 4
	Vu = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(Vu)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = d9
	*(*int32)(unsafe.Add(a, uint32(jD)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(jD)+8)) = jC
	Vv = m.G2
	Vw = m.G2
	Vx = *(*int32)(unsafe.Add(a, uint32(Vw)))
	*(*int32)(unsafe.Add(a, uint32(Vv))) = Vx + 12
	sm = 0
	goto aG
oO:
	Vd = m.G2
	Ve = m.G2
	Vf = *(*int32)(unsafe.Add(a, uint32(Ve)))
	*(*int32)(unsafe.Add(a, uint32(Vd))) = Vf - 4
	Vg = m.G2
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)))
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)))
	si = Vi
	goto oP
oQ:
	Vk = *(*int32)(unsafe.Add(a, _consts[53]))
	jC = Vk
	goto oR
oS:
	sk = 1
	m.StepsLeft = b - 1
	Vm = Fn9504(m, jC, d9, jB, sk)
	a = m.M
	b = m.StepsLeft
	Vn = m.G1
	if Vn == sk {
		goto oV
	}
	sl = Vm
	goto oT
oU:
	sm = sl
	goto aG
eS:
	m.StepsLeft = b
	return jE
}
