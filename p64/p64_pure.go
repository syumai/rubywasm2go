package p64

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p54"
	"unsafe"
)

func Fn502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, fx, fy, fz, fA, fB, F, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var c, X, ds, aV, Q, dt, v, w, x, fL, fM, fN, fO, fP, fQ, fR int32
	var d, fS, fT, du, fU, ar, r, fV, dv, fW, dw, fX, fY, b9, fZ, ca int32
	var f0, f1, aW, f2, f3, dx, f4, aX, f5, as, f6, f7, at, f8, dy, f9 int32
	var ga, gb, cb, gc, cc, gd, ge, aY, gf, gg, gh, E, gi, aZ, gj, gk int32
	var au, gl, dz, gm, dA, gn, gp, cd, gq, ce, gr, gs, a0, gt, gu, gv int32
	var G, gw, gx, av, gy, gz, gA, gB, dB, aw, gC, dC, gD, gE, gF, gG int32
	var gH, cf, gI, gJ, s, dD, gK, gL, gM, gN, gO, gP, gQ, ad, gR, cg int32
	var gS, gT, dE, dF, ch, gU, dG, gV, gW, dH, gX, gY, ae, gZ, g0, dI int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, dJ, ha, hb, dK, hc, ax, ay int32
	var hd, he, hf, hg, hh, hi, ci, hj, hk, hl, hm, hn, az, af, ag, ah int32
	var ho, hp, hq, a1, hr, hs, ht, hu, a2, a3, a4, hv, hw, hx, a5, hy int32
	var dL, dM, a6, ai, R, y, o, p, hz, hA, aA, hB, dN, hC, hD, hE int32
	var cj, hF, ck, hG, hH, a7, hI, hJ, hK, z, hL, a8, hM, hN, aB, hO int32
	var dO, hP, hQ, hR, cl, hS, cm, hT, hU, a9, hV, hW, hX, H, hY, hZ int32
	var h0, aC, h1, dP, h2, h3, h4, cn, h5, co, h6, h7, ba, h8, h9, ia int32
	var Y, ib, dQ, cp, ic, id, ie, aD, ig, ih, dR, bb, aj, A, t, ii int32
	var ij, aE, ik, dS, il, im, in, cq, io, cr, ip, iq, bc, ir, is, it int32
	var ak, iu, bd, iv, iw, aF, ix, dT, iy, iz, iA, cs, iB, ct, iC, iD int32
	var be, iE, iF, iG, V, iH, dU, cu, iI, cv, iJ, iK, iL, iM, iN, cw int32
	var iO, iP, iQ, I, dV, dW, iR, iS, iT, iU, iV, iW, iX, dX, iY, iZ int32
	var dY, cx, aG, i0, i1, dZ, d0, d1, d2, d3, d4, d5, i2, bf, i3, d6 int32
	var d7, i4, i5, d8, aH, i6, i7, i8, i9, ja, jb, jc, cy, jd, je, jf int32
	var d9, jg, cz, ea, jh, eb, ec, J, ji, jj, aI, jk, ed, jl, jm, jn int32
	var cA, jo, cB, jp, jq, bg, jr, js, jt, K, ju, ee, cC, jv, ef, jw int32
	var jx, jy, jz, jA, cD, jB, jC, jD, bh, bi, eg, jE, jF, jG, jH, jI int32
	var jJ, jK, eh, jL, jM, bj, jN, jO, bk, jP, ei, jQ, jR, cE, jS, ej int32
	var jT, jU, jV, jW, jX, jY, jZ, cF, j0, j1, j2, ek, j3, cG, j4, j5 int32
	var bl, j6, j7, j8, Z, j9, el, cH, ka, kb, kc, aJ, kd, ke, em, aK int32
	var al, B, u, kf, en, kg, kh, ki, kj, kk, cI, kl, km, kn, bm, bn int32
	var eo, ko, kp, kq, kr, ks, kt, ku, ep, kv, kw, bo, kx, ky, bp, kz int32
	var eq, kA, kB, cJ, kC, er, kD, kE, kF, kG, kH, kI, kJ, cK, kK, kL int32
	var kM, es, kN, cL, kO, kP, bq, kQ, kR, kS, aL, kT, kU, am, et, kV int32
	var eu, kW, kX, kY, kZ, k0, cM, k1, k2, k3, br, bs, ev, k4, k5, k6 int32
	var k7, k8, k9, la, ew, lb, lc, bt, ld, le, bu, lf, ex, lg, lh, cN int32
	var li, ey, lj, lk, ll, lm, ln, lo, lp, cO, lq, lr, ls, ez, lt, cP int32
	var lu, lv, bv, lw, lx, ly, W, lz, eA, cQ, lA, cR, lB, lC, lD, lE int32
	var lF, cS, lG, lH, lI, aM, aN, eB, lJ, lK, lL, lM, lN, lO, lP, eC int32
	var lQ, lR, eD, aO, eE, lS, eF, lT, bw, lU, eG, eH, lV, lW, eI, eJ int32
	var lX, lY, lZ, l2, l3, l4, l5, cT, l6, l7, l8, eK, l9, cU, eL, ma int32
	var eM, L, cV, mb, eN, mc, md, me, mf, mg, cW, mh, mi, mj, bx, by int32
	var eO, mk, ml, mm, mn, mo, mp, mq, eP, mr, ms, bz, mt, mu, bA, mv int32
	var eQ, mw, mx, cX, my, eR, mz, mA, mB, mC, mD, mE, mF, cY, mG, mH int32
	var mI, eS, mJ, cZ, mK, mL, bB, mM, mN, mO, N, mP, eT, c0, mQ, eU int32
	var mR, mS, mT, mU, mV, c1, mW, mX, mY, bC, bD, eV, mZ, m0, m1, m2 int32
	var m3, m4, m5, eW, m6, m7, bE, m8, m9, bF, na, eX, nb, nc, c2, nd int32
	var eY, ne, nf, ng, nh, ni, nj, nk, c3, nl, nm, nn, eZ, no, c4, np int32
	var nq, bG, nr, ns, nt, aa, nu, e0, c5, nv, e1, nw, nx, aP, ny, nz int32
	var e2, aQ, an, S, C, nA, e3, nB, nC, nD, nE, nF, c6, nG, nH, nI int32
	var bH, bI, e4, nJ, nK, nL, nM, nN, nO, nP, e5, nQ, nR, bJ, nS, nT int32
	var bK, nU, e6, nV, nW, c7, nX, e7, nY, nZ, n0, n1, n2, n3, n4, c8 int32
	var n5, n6, n7, e8, n8, c9, n9, oa, bL, ob, oc, od, aR, oe, bM, of int32
	var aS, og, e9, oh, oi, oj, ok, ol, da, om, on, oo, bN, bO, fa, op int32
	var oq, or, os, ot, ou, ov, fb, ow, ox, bP, oy, oz, bQ, oA, fc, oB int32
	var oC, db, oD, fd, oE, oF, oG, oH, oI, oJ, oK, dc, oL, oM, oN, fe int32
	var oO, dd, oP, oQ, bR, oR, oS, oT, bS, oU, oV, ff, fg, bT, bU, oW int32
	var bV, oX, fh, oY, oZ, bW, o0, bX, o1, fi, o2, o3, T, o4, o5, aT int32
	var de, o6, fj, o7, o8, o9, pa, pb, df, pc, pd, pe, bY, bZ, fk, pf int32
	var pg, ph, pi, pj, pk, pl, fl, pm, pn, b0, po, pp, b1, pq, fm, pr int32
	var ps, dg, pt, fn, pu, pv, pw, px, py, pz, pA, dh, pB, pC, pD, fo int32
	var pE, di, pF, pG, b2, pH, pI, pJ, ab, pK, pL, ao, dj, pM, fp, pN int32
	var pO, pP, pQ, pR, dk, pS, pT, pU, b3, b4, fq, pV, pW, pX, pY, pZ int32
	var p0, p1, fr, p2, p3, b5, p4, p5, b6, p6, fs, p7, p8, dl, p9, ft int32
	var qa, qb, qc, qd, qe, qf, qg, dm, qh, qi, qj, fu, qk, dn, ql, qm int32
	var b7, qn, qo, qp, b8, qq, qr, qs, qt, fv, O, qu, e, f, g, h int32
	var i, j, k, l, qv, qw, qx, qy, qz, qA, P, qB, qC, qD int32
	var qE, D, qF, ac, qG, qH, do, dp, qI, dq, dr, fw, qJ, aU, ap, aq float64
	var q, n float64
	U = 0
	fx = m.G1
	if fx == 2 {
		goto v
	}
	c = l0
	X = l1
	ds = U
	aV = U
	Q = U
	dt = U
	v = U
	D = float64(0)
	w = U
	x = U
w:
	fL = m.G1
	if fL == 2 {
		goto x
	}
	d = U
y:
	fS = m.G1
	if fS == 0 {
		goto z
	}
	ar = ds
	r = dt
A:
	fV = m.G1
	if ar != 0 {
		goto B
	}
	dv = 1
C:
	if dv != 0 {
		goto D
	}
	ca = ar
E:
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	aW = ca
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	aX = aW
I:
	f5 = m.G1
	if f5 != 0 {
		goto J
	}
	as = base.B2i32(aX != 2)
K:
	f6 = m.G1
	if f6 == 0 {
		goto L
	}
	at = aX
M:
	f8 = m.G1
	if at != 0 {
		goto N
	}
	dy = 1
O:
	if dy != 0 {
		goto P
	}
	cc = at
Q:
	gd = m.G1
	if gd == 0 {
		goto R
	}
	aY = cc
S:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	E = aY
U:
	gi = m.G1
	if gi != 0 {
		goto V
	}
	aZ = base.B2i32(E == 2)
W:
	gj = m.G1
	if gj == 0 {
		goto X
	}
	au = aZ
Y:
	gl = m.G1
	if au != 0 {
		goto Z
	}
	dz = 1
aa:
	if dz != 0 {
		goto ab
	}
	ce = au
ac:
	gr = m.G1
	if gr == 0 {
		goto ad
	}
	a0 = ce
ae:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 5) != 0 {
		goto af
	}
	G = a0
ag:
	gw = m.G1
	if gw == 0 {
		goto ah
	}
	av = Q
ai:
	gy = m.G1
	if gy|av != 0 {
		goto aj
	}
	aw = E >> 1
ak:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(d == 7) != 0 {
		goto al
	}
	aq = D
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	az = av
	af = v
	ag = w
	ah = x
ao:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 8) != 0 {
		goto ap
	}
	a1 = aw
aq:
	hr = m.G1
	if hr == 0 {
		goto ar
	}
	a2 = a1
	a3 = G
	a4 = az
as:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
au:
	hx = m.G1
	if hx == 0 {
		goto av
	}
	dL = a2
	dM = a3
aw:
	a6 = dL
	ai = dM
	R = a4
	y = af
	q = aq
	o = ag
	p = ah
f:
	hz = m.G1
	if hz == 0 {
		goto ax
	}
	aA = a6
ay:
	hB = m.G1
	if aA != 0 {
		goto az
	}
	dN = 1
aA:
	if dN != 0 {
		goto aB
	}
	ck = aA
aC:
	hG = m.G1
	if hG == 0 {
		goto aD
	}
	a7 = ck
aE:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	z = ai
aG:
	hL = m.G1
	if hL != 0 {
		goto aH
	}
	a8 = base.B2i32(z == 2)
aI:
	hM = m.G1
	if hM == 0 {
		goto aJ
	}
	aB = a8
aK:
	hO = m.G1
	if aB != 0 {
		goto aL
	}
	dO = 1
aM:
	if dO != 0 {
		goto aN
	}
	cm = aB
aO:
	hT = m.G1
	if hT == 0 {
		goto aP
	}
	a9 = cm
aQ:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 13) != 0 {
		goto aR
	}
	H = a9
aS:
	hY = m.G1
	if hY == 0 {
		goto aT
	}
	aC = R
aU:
	h1 = m.G1
	if aC != 0 {
		goto aV
	}
	dP = 1
aW:
	if dP != 0 {
		goto aX
	}
	co = aC
aY:
	h6 = m.G1
	if h6 == 0 {
		goto aZ
	}
	ba = co
a0:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 15) != 0 {
		goto a1
	}
	Y = ba
a2:
	ib = m.G1
	if ib == 0 {
		goto a3
	}
	cp = y
a4:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 16) != 0 {
		goto a5
	}
	aD = H
a6:
	ig = m.G1
	if ig == 0 {
		goto a7
	}
	dR = z
a8:
	bb = aD
	aj = dR
	A = Y
	t = cp
g:
	ii = m.G1
	if ii == 0 {
		goto a9
	}
	aE = bb
ba:
	ik = m.G1
	if aE != 0 {
		goto bb
	}
	dS = 1
bc:
	if dS != 0 {
		goto bd
	}
	cr = aE
be:
	ip = m.G1
	if ip == 0 {
		goto bf
	}
	bc = cr
bg:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 18) != 0 {
		goto bh
	}
	ak = aj
bi:
	iu = m.G1
	if iu != 0 {
		goto bj
	}
	bd = base.B2i32(ak != 2)
bk:
	iv = m.G1
	if iv == 0 {
		goto bl
	}
	aF = bd
bm:
	ix = m.G1
	if aF != 0 {
		goto bn
	}
	dT = 1
bo:
	if dT != 0 {
		goto bp
	}
	ct = aF
bq:
	iC = m.G1
	if iC == 0 {
		goto br
	}
	be = ct
bs:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(d == 20) != 0 {
		goto bt
	}
	V = be
bu:
	iH = m.G1
	if iH == 0 {
		goto bv
	}
	cu = ak
bw:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 21) != 0 {
		goto bx
	}
	cz = cu
by:
	if cz != 0 {
		goto bz
	}
	ea = V
bA:
	jh = m.G1
	if jh != 0 {
		goto bB
	}
	eb = ea
bC:
	ec = V
	J = eb
bD:
	ji = m.G1
	if ji == 0 {
		goto bE
	}
	aI = ec
bF:
	jk = m.G1
	if aI != 0 {
		goto bG
	}
	ed = 1
bH:
	if ed != 0 {
		goto bI
	}
	cB = aI
bJ:
	jp = m.G1
	if jp == 0 {
		goto bK
	}
	bg = cB
bL:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 23) != 0 {
		goto bM
	}
	K = bg
bN:
	ju = m.G1
	if ju == 0 {
		goto bO
	}
	cC = A
bP:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 24) != 0 {
		goto bQ
	}
	cG = cC
bR:
	j4 = m.G1
	if j4 == 0 {
		goto bS
	}
	bl = cG
bT:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(d == 25) != 0 {
		goto bU
	}
	Z = bl
bV:
	j9 = m.G1
	if j9 == 0 {
		goto bW
	}
	cH = t
bX:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 26) != 0 {
		goto bY
	}
	aJ = K
bZ:
	kd = m.G1
	if kd == 0 {
		goto b0
	}
	em = J
b1:
	aK = aJ
	al = em
	B = Z
	u = cH
h:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 27) != 0 {
		goto b2
	}
	cL = aK
b3:
	kO = m.G1
	if kO == 0 {
		goto b4
	}
	bq = cL
b5:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(d == 28) != 0 {
		goto b6
	}
	aL = bq
b7:
	kT = m.G1
	kU = m.G1
	if kU != 0 {
		goto b8
	}
	am = base.B2i32(aL != 2)
b9:
	if am != 0 {
		goto ca
	}
	et = 1
cb:
	if et != 0 {
		goto cc
	}
	L = aL
	cV = am
cd:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(d == 32) != 0 {
		goto ce
	}
	cZ = cV
cf:
	mK = m.G1
	if mK == 0 {
		goto cg
	}
	bB = cZ
ch:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 33) != 0 {
		goto ci
	}
	N = bB
cj:
	mP = m.G1
	if mP == 0 {
		goto ck
	}
	c0 = B
cl:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(d == 34) != 0 {
		goto cm
	}
	c4 = c0
cn:
	np = m.G1
	if np == 0 {
		goto co
	}
	bG = c4
cp:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 35) != 0 {
		goto cq
	}
	aa = bG
cr:
	nu = m.G1
	if nu == 0 {
		goto cs
	}
	c5 = u
ct:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(d == 36) != 0 {
		goto cu
	}
	aP = L
cv:
	ny = m.G1
	if ny == 0 {
		goto cw
	}
	e2 = N
cx:
	aQ = aP
	an = e2
	S = aa
	C = c5
i:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(d == 37) != 0 {
		goto cy
	}
	c9 = aQ
cz:
	n9 = m.G1
	if n9 == 0 {
		goto cA
	}
	bL = c9
cB:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(d == 38) != 0 {
		goto cC
	}
	aR = an
cD:
	oe = m.G1
	if oe != 0 {
		goto cE
	}
	bM = base.B2i32(aR != 2)
cF:
	of = m.G1
	if of == 0 {
		goto cG
	}
	aS = bM
cH:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 39) != 0 {
		goto cI
	}
	dd = aR
cJ:
	oP = m.G1
	if oP == 0 {
		goto cK
	}
	bR = dd
cL:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(d == 40) != 0 {
		goto cM
	}
	bS = bR
cN:
	oU = m.G1
	if oU == 0 {
		goto cO
	}
	ff = S
cP:
	fg = aS
	bT = bS
	bU = ff
cQ:
	oW = m.G1
	if oW == 0 {
		goto cR
	}
	bV = fg
cS:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(d == 41) != 0 {
		goto cT
	}
	bW = bT
cU:
	o0 = m.G1
	if o0 == 0 {
		goto cV
	}
	bX = bV
cW:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(d == 42) != 0 {
		goto cX
	}
	T = bW
cY:
	o4 = m.G1
	if o4 == 0 {
		goto cZ
	}
	aT = bX
	de = bU
c0:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(d == 43) != 0 {
		goto c1
	}
	di = de
c2:
	pF = m.G1
	if pF == 0 {
		goto c3
	}
	b2 = di
c4:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(d == 44) != 0 {
		goto c5
	}
	ab = b2
c6:
	pK = m.G1
	if pK == 0 {
		goto c7
	}
	ao = aT
	dj = C
c8:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(d == 45) != 0 {
		goto c9
	}
	dn = dj
da:
	ql = m.G1
	if ql == 0 {
		goto db
	}
	b7 = dn
dc:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 46) != 0 {
		goto dd
	}
	b8 = c
de:
	qq = m.G1
	if base.B2i32(qq == 0)&base.B2i32(b8 == 2) != 0 {
		O = ao
		goto b
	}
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(d == 47) != 0 {
		goto df
	}
	fv = ao
dg:
	O = fv
b:
	qu = m.G1
	if qu == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 44
	fB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(F)+24))
	qE = *(*float64)(unsafe.Add(a, uint32(F)+28))
	fI = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = fC
	X = fK
	ds = fD
	aV = fE
	Q = fF
	dt = fG
	v = fH
	D = qE
	w = fI
	x = fJ
	goto w
a:
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = l
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 4
	qA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(P)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = k
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 44
	m.StepsLeft = b
	return 0
x:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	d = fR
	goto y
z:
	fT = m.G0
	du = fT - 48
	m.G0 = du
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = fU
	r = du
	goto A
B:
	dv = fV
	goto C
D:
	fW = m.G1
	dw = 0
	if base.B2i32(fW == dw)|base.B2i32(d == dw) != 0 {
		goto di
	}
	b9 = ar
dj:
	fZ = m.G1
	if fZ == 0 {
		goto dk
	}
dl:
	ca = b9
	goto E
di:
	m.StepsLeft = b - 1
	fX = Fn9884(m, 25284408, 2)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = ar
		g = aV
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 0
		goto a
	}
	b9 = fX
	goto dj
dk:
	*(*int32)(unsafe.Add(a, _consts[0])) = b9
	goto dl
F:
	m.StepsLeft = b - 1
	f1 = Fn9892(m, ca)
	a = m.M
	b = m.StepsLeft
	aW = f1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn5914(m, c, aW)
	a = m.M
	b = m.StepsLeft
	dx = 1
	f4 = m.G1
	if f4 == dx {
		e = c
		f = aW
		g = aV
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = dx
		goto a
	}
	aX = f3
	goto I
J:
	as = aV
	goto K
L:
	if as != 0 {
		O = aX
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[1]))
	at = f7
	goto M
N:
	dy = f8
	goto O
P:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 2) != 0 {
		goto dm
	}
	cb = at
dn:
	gc = m.G1
	if gc == 0 {
		goto do
	}
dp:
	cc = cb
	goto Q
dm:
	m.StepsLeft = b - 1
	ga = Fn9884(m, 25170075, 4)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = c
		f = at
		g = as
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 2
		goto a
	}
	cb = ga
	goto dn
do:
	*(*int32)(unsafe.Add(a, _consts[1])) = cb
	goto dp
R:
	m.StepsLeft = b - 1
	ge = Fn9892(m, cc)
	a = m.M
	b = m.StepsLeft
	aY = ge
	goto S
T:
	m.StepsLeft = b - 1
	gg = Fn5914(m, c, aY)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		e = c
		f = aY
		g = as
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 3
		goto a
	}
	E = gg
	goto U
V:
	aZ = as
	goto W
X:
	if aZ != 0 {
		a6 = E
		ai = aZ
		R = Q
		y = v
		q = D
		o = w
		p = x
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, _consts[2]))
	au = gk
	goto Y
Z:
	dz = gl
	goto aa
ab:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(d == 4) != 0 {
		goto dq
	}
	cd = au
dr:
	gq = m.G1
	if gq == 0 {
		goto ds
	}
dt:
	ce = cd
	goto ac
dq:
	dA = 4
	m.StepsLeft = b - 1
	gn = Fn9884(m, 25220835, dA)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		e = c
		f = E
		g = au
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = dA
		goto a
	}
	cd = gn
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[2])) = cd
	goto dt
ad:
	m.StepsLeft = b - 1
	gs = Fn9892(m, ce)
	a = m.M
	b = m.StepsLeft
	a0 = gs
	goto ae
af:
	m.StepsLeft = b - 1
	gu = Fn5914(m, c, a0)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		e = c
		f = E
		g = a0
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 5
		goto a
	}
	G = gu
	goto ag
ah:
	gx = base.B2i32(G == 2)
	if G == 2 {
		a6 = E
		ai = G
		R = gx
		y = v
		q = D
		o = w
		p = x
		goto f
	}
	av = base.B2i32(E&1 == 0)
	goto ai
aj:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 6) != 0 {
		goto du
	}
	dB = E
dv:
	aw = dB
	goto ak
du:
	m.StepsLeft = b - 1
	gA = Fn7346(m, E)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		e = c
		f = E
		g = G
		h = av
		i = v
		n = D
		j = w
		k = x
		l = 6
		goto a
	}
	dB = gA
	goto dv
al:
	dC = 0
	gD = m.G1
	if gD == 2 {
		goto dw
	}
	s = X
	dD = dC
	ac = float64(0)
dx:
	gK = m.G1
	if gK == 2 {
		goto dy
	}
	ad = dC
dz:
	gR = m.G1
	if gR != 0 {
		goto dA
	}
	cg = base.B2i32(s == 0)
dB:
	gS = m.G1
	if gS == 0 {
		goto dC
	}
	ch = cg
dD:
	gU = m.G1
	dG = 0
	if base.B2i32(gU == dG)|base.B2i32(ad == dG) != 0 {
		goto dE
	}
dF:
	gW = m.G1
	if gW == 0 {
		goto dG
	}
	dH = ch
dH:
	gX = m.G1
	if gX == 0 {
		goto dI
	}
	ae = dH
dJ:
	gZ = m.G1
	if gZ == 0 {
		goto dK
	}
dL:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(ad == 1) != 0 {
		goto dM
	}
	do = ac
dN:
	g2 = m.G1
	if g2 == 0 {
		goto dO
	}
	dp = do
dP:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ad == 2) != 0 {
		goto dQ
	}
	dq = dp
dR:
	g5 = m.G1
	if g5 == 0 {
		goto dS
	}
	dr = dq
dT:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(ad == 3) != 0 {
		goto dU
	}
dV:
	g8 = m.G1
	if g8 == 0 {
		goto dW
	}
	fw = dr
dX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ad == 4) != 0 {
		goto dY
	}
	dK = s
dZ:
	hc = m.G1
	if hc == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hm = m.G1
	if hm == 1 {
		e = c
		f = aw
		g = G
		h = av
		i = v
		n = D
		j = w
		k = x
		l = 7
		goto a
	}
	aq = ap
	goto am
dw:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 16
	gH = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	qF = *(*float64)(unsafe.Add(a, uint32(cf)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	s = gI
	dD = gJ
	ac = qF
	goto dx
d:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ay
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = s
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ax
	*(*float64)(unsafe.Add(a, uint32(ci)+8)) = aU
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	ap = float64(0)
	goto c
dy:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ad = gQ
	goto dz
dA:
	cg = dD
	goto dB
dC:
	if cg == 0 {
		goto d1
	}
d2:
	dE = 0
	dF = base.B2i32(s&1 == dE)
	if dF == dE {
		goto d3
	}
	ch = dF
	goto dD
d1:
	gT = base.B2i32(s&3 == 0)
	if s&3 == 0 {
		dH = gT
		goto dH
	}
	goto d2
d3:
	ap = base.F64_convert_i32_s(s >> 1)
	goto c
dE:
	m.StepsLeft = b - 1
	Fn5041(m, s, 25187664)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		ax = ch
		aU = ac
		ay = 0
		goto d
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	gY = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = gY&31 - 4
	goto dJ
dK:
	switch ae {
	case 0:
		goto d4
	case 1:
		dr = ac
		goto dT
	default:
		fw = ac
		goto dX
	case 6:
	case 11:
		dp = ac
		goto dP
	}
	goto dL
d4:
	qG = *(*float64)(unsafe.Add(a, uint32(s+12)))
	ap = qG
	goto c
dM:
	m.StepsLeft = b - 1
	qH = Fn4176(m, s)
	a = m.M
	b = m.StepsLeft
	dI = 1
	g1 = m.G1
	if g1 == dI {
		ax = ae
		aU = ac
		ay = dI
		goto d
	}
	do = qH
	goto dN
dO:
	ap = do
	goto c
dQ:
	m.StepsLeft = b - 1
	qI = Fn7584(m, s)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		ax = ae
		aU = dp
		ay = 2
		goto d
	}
	dq = qI
	goto dR
dS:
	ap = dq
	goto c
dU:
	m.StepsLeft = b - 1
	Fn5041(m, s, 25187664)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		ax = ae
		aU = dr
		ay = 3
		goto d
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	dJ = 4
	m.StepsLeft = b - 1
	ha = Fn7561(m, s, dJ, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		ax = ae
		aU = fw
		ay = dJ
		goto d
	}
	dK = ha
	goto dZ
d0:
	qJ = *(*float64)(unsafe.Add(a, uint32(dK+12)))
	ap = qJ
	goto c
an:
	az = r + 44
	af = r + 36
	ag = r + 32
	ah = r + 28
	goto ao
ap:
	m.StepsLeft = b - 1
	hp = Fn452(m, G, aw, aq, az, af, ag, ah)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		e = c
		f = aw
		g = G
		h = az
		i = af
		n = aq
		j = ag
		k = ah
		l = 8
		goto a
	}
	a1 = hp
	goto aq
ar:
	hs = base.B2i32(a1 == 0)
	if a1 == 0 {
		a6 = hs
		ai = G
		R = az
		y = af
		q = aq
		o = ag
		p = ah
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(r)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(r)+44))
	a2 = hu
	a3 = ht
	a4 = r + 40
	goto as
at:
	m.StepsLeft = b - 1
	Fn466(m, a2, a3, a4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		e = c
		f = a2
		g = a3
		h = a4
		i = af
		n = aq
		j = ag
		k = ah
		l = 9
		goto a
	}
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	hy = base.B2i32(a5 != 2)
	if a5 != 2 {
		O = a5
		goto b
	}
	dL = a5
	dM = hy
	goto aw
ax:
	hA = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = hA
	goto ay
az:
	dN = hB
	goto aA
aB:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(d == 10) != 0 {
		goto d5
	}
	cj = aA
d6:
	hF = m.G1
	if hF == 0 {
		goto d7
	}
d8:
	ck = cj
	goto aC
d5:
	m.StepsLeft = b - 1
	hD = Fn9884(m, 25170152, 4)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		e = c
		f = aA
		g = ai
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 10
		goto a
	}
	cj = hD
	goto d6
d7:
	*(*int32)(unsafe.Add(a, _consts[3])) = cj
	goto d8
aD:
	m.StepsLeft = b - 1
	hH = Fn9892(m, ck)
	a = m.M
	b = m.StepsLeft
	a7 = hH
	goto aE
aF:
	m.StepsLeft = b - 1
	hJ = Fn5914(m, c, a7)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		e = c
		f = a7
		g = ai
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 11
		goto a
	}
	z = hJ
	goto aG
aH:
	a8 = a7
	goto aI
aJ:
	if a8 != 0 {
		bb = a8
		aj = z
		A = R
		t = y
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = hN
	goto aK
aL:
	dO = hO
	goto aM
aN:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(d == 12) != 0 {
		goto d9
	}
	cl = aB
ea:
	hS = m.G1
	if hS == 0 {
		goto eb
	}
ec:
	cm = cl
	goto aO
d9:
	m.StepsLeft = b - 1
	hQ = Fn9884(m, 25227578, 3)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		e = c
		f = aB
		g = z
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 12
		goto a
	}
	cl = hQ
	goto ea
eb:
	*(*int32)(unsafe.Add(a, _consts[4])) = cl
	goto ec
aP:
	m.StepsLeft = b - 1
	hU = Fn9892(m, cm)
	a = m.M
	b = m.StepsLeft
	a9 = hU
	goto aQ
aR:
	m.StepsLeft = b - 1
	hW = Fn5914(m, c, a9)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		e = c
		f = a9
		g = z
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 13
		goto a
	}
	H = hW
	goto aS
aT:
	hZ = base.B2i32(H == 2)
	if H == 2 {
		bb = H
		aj = z
		A = hZ
		t = y
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = h0
	goto aU
aV:
	dP = h1
	goto aW
aX:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(d == 14) != 0 {
		goto ed
	}
	cn = aC
ee:
	h5 = m.G1
	if h5 == 0 {
		goto ef
	}
eg:
	co = cn
	goto aY
ed:
	m.StepsLeft = b - 1
	h3 = Fn9884(m, 25220835, 4)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		e = c
		f = H
		g = z
		h = aC
		i = y
		n = q
		j = o
		k = p
		l = 14
		goto a
	}
	cn = h3
	goto ee
ef:
	*(*int32)(unsafe.Add(a, _consts[5])) = cn
	goto eg
aZ:
	m.StepsLeft = b - 1
	h7 = Fn9892(m, co)
	a = m.M
	b = m.StepsLeft
	ba = h7
	goto a0
a1:
	m.StepsLeft = b - 1
	h9 = Fn5914(m, c, ba)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = c
		f = H
		g = z
		h = ba
		i = y
		n = q
		j = o
		k = p
		l = 15
		goto a
	}
	Y = h9
	goto a2
a3:
	dQ = base.B2i32(Y == 2)
	if Y == 2 {
		bb = H
		aj = z
		A = Y
		t = dQ
		goto g
	}
	cp = dQ
	goto a4
a5:
	m.StepsLeft = b - 1
	id = Fn499(m, Y, H, z, X)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		e = c
		f = H
		g = z
		h = Y
		i = cp
		n = q
		j = o
		k = p
		l = 16
		goto a
	}
	aD = id
	goto a6
a7:
	ih = base.B2i32(aD != 2)
	if aD != 2 {
		O = aD
		goto b
	}
	dR = ih
	goto a8
a9:
	ij = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = ij
	goto ba
bb:
	dS = ik
	goto bc
bd:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 17) != 0 {
		goto eh
	}
	cq = aE
ei:
	io = m.G1
	if io == 0 {
		goto ej
	}
ek:
	cr = cq
	goto be
eh:
	m.StepsLeft = b - 1
	im = Fn9884(m, 25170080, 5)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		e = c
		f = aE
		g = aj
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 17
		goto a
	}
	cq = im
	goto ei
ej:
	*(*int32)(unsafe.Add(a, _consts[6])) = cq
	goto ek
bf:
	m.StepsLeft = b - 1
	iq = Fn9892(m, cr)
	a = m.M
	b = m.StepsLeft
	bc = iq
	goto bg
bh:
	m.StepsLeft = b - 1
	is = Fn5914(m, c, bc)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = c
		f = bc
		g = aj
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 18
		goto a
	}
	ak = is
	goto bi
bj:
	bd = bc
	goto bk
bl:
	if bd != 0 {
		ec = bd
		J = ak
		goto bD
	}
	iw = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = iw
	goto bm
bn:
	dT = ix
	goto bo
bp:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 19) != 0 {
		goto el
	}
	cs = aF
em:
	iB = m.G1
	if iB == 0 {
		goto en
	}
eo:
	ct = cs
	goto bq
el:
	m.StepsLeft = b - 1
	iz = Fn9884(m, 25170081, 4)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		e = c
		f = aF
		g = ak
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 19
		goto a
	}
	cs = iz
	goto em
en:
	*(*int32)(unsafe.Add(a, _consts[7])) = cs
	goto eo
br:
	m.StepsLeft = b - 1
	iD = Fn9892(m, ct)
	a = m.M
	b = m.StepsLeft
	be = iD
	goto bs
bt:
	m.StepsLeft = b - 1
	iF = Fn5914(m, c, be)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		e = c
		f = be
		g = ak
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 20
		goto a
	}
	V = iF
	goto bu
bv:
	dU = base.B2i32(V == 2)
	if V == 2 {
		aK = V
		al = dU
		B = A
		u = t
		goto h
	}
	cu = dU
	goto bw
bx:
	cv = 0
	iJ = m.G1
	if iJ == 2 {
		goto ep
	}
	I = V
	dV = cv
	dW = cv
eq:
	iR = m.G1
	if iR == 2 {
		goto er
	}
	dX = cv
es:
	iY = m.G1
	if iY == 0 {
		goto et
	}
	cx = dV
	aG = dW
eu:
	i0 = m.G1
	if i0 == 0 {
		goto ev
	}
	bf = cx
ew:
	i3 = m.G1
	d6 = 0
	if base.B2i32(i3 == d6)|base.B2i32(dX == d6) != 0 {
		goto ex
	}
	d8 = bf
ey:
	aH = d8
e:
	i6 = m.G1
	if i6 == 0 {
		goto ez
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jg = m.G1
	if jg == 1 {
		e = c
		f = V
		g = cu
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 21
		goto a
	}
	cz = d9
	goto by
ep:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 12
	iN = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(cw)))
	iP = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	I = iO
	dV = iQ
	dW = iP
	goto eq
eA:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = I
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = aG
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	d9 = 0
	goto j
er:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dX = iX
	goto es
et:
	iZ = m.G0
	dY = iZ - 16
	m.G0 = dY
	cx = base.B2i32(I == 0)
	aG = dY
	goto eu
ev:
	if cx != 0 {
		goto k
	}
	if I&3 != 0 {
		goto k
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(I)))
	d1 = i1 & 31
eB:
	d2 = 0
	switch d1 - 10 {
	case 0:
		aH = d2
		goto e
	default:
	case 5:
		goto eC
	case 11:
		goto eD
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 1
	i2 = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = i2
	goto ew
k:
	dZ = base.I32_rotl(I, int32(31))
	if int32(1)<<(uint(dZ)%32)&43 != 0 {
		goto eF
	}
	d0 = 0
eG:
	if d0 != 0 {
		goto eE
	}
	d1 = I&1 | 20
	goto eB
eF:
	d0 = base.B2i32(uint32(dZ) <= 5)
	goto eG
eC:
	m.StepsLeft = b - 1
	d4 = Fn8601(m, I)
	a = m.M
	b = m.StepsLeft
	if d4&1 == 0 {
		aH = d2
		goto e
	}
	if uint32(d4) < 2 {
		goto eH
	}
	d5 = 0
eI:
	aH = d5
	goto e
eD:
	if uint32(I) < 2 {
		goto eJ
	}
	d3 = 0
eK:
	aH = d3
	goto e
eJ:
	d3 = 6
	goto eK
eH:
	d5 = 6
	goto eI
ex:
	d7 = 1
	m.StepsLeft = b - 1
	i4 = Fn10772(m, I, bf, d7, aG)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == d7 {
		goto eA
	}
	d8 = i4
	goto ey
ez:
	m.G0 = aG + 16
	d9 = aH
	goto j
bz:
	ea = 15
	goto bA
bB:
	eb = cz
	goto bC
bE:
	jj = *(*int32)(unsafe.Add(a, _consts[9]))
	aI = jj
	goto bF
bG:
	ed = jk
	goto bH
bI:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 22) != 0 {
		goto eL
	}
	cA = aI
eM:
	jo = m.G1
	if jo == 0 {
		goto eN
	}
eO:
	cB = cA
	goto bJ
eL:
	m.StepsLeft = b - 1
	jm = Fn9884(m, 25242355, 5)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		e = c
		f = aI
		g = J
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 22
		goto a
	}
	cA = jm
	goto eM
eN:
	*(*int32)(unsafe.Add(a, _consts[9])) = cA
	goto eO
bK:
	m.StepsLeft = b - 1
	jq = Fn9892(m, cB)
	a = m.M
	b = m.StepsLeft
	bg = jq
	goto bL
bM:
	m.StepsLeft = b - 1
	js = Fn5914(m, c, bg)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		e = c
		f = bg
		g = J
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 23
		goto a
	}
	K = js
	goto bN
bO:
	ee = base.B2i32(K == 2)
	if K == 2 {
		aK = K
		al = J
		B = ee
		u = t
		goto h
	}
	cC = ee
	goto bP
bQ:
	ef = 0
	jw = m.G1
	if jw == 2 {
		goto eP
	}
	bh = 28475956
	bi = 25220813
	eg = ef
eQ:
	jE = m.G1
	if jE == 2 {
		goto eR
	}
	eh = ef
eS:
	jL = m.G1
	if jL == 0 {
		goto eT
	}
	bj = eg
eU:
	jN = m.G1
	if jN == 0 {
		goto eV
	}
	bk = bj
eW:
	jP = m.G1
	ei = 0
	if base.B2i32(jP == ei)|base.B2i32(eh == ei) != 0 {
		goto eX
	}
	cE = bk
eY:
	jS = m.G1
	if jS == 0 {
		goto eZ
	}
e0:
	ej = cE
e1:
	jT = m.G1
	if jT == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j3 = m.G1
	if j3 == 1 {
		e = c
		f = K
		g = J
		h = cC
		i = t
		n = q
		j = o
		k = p
		l = 24
		goto a
	}
	cG = ek
	goto bR
eP:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 12
	jA = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(cD)))
	jC = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	bh = jB
	bi = jC
	eg = jD
	goto eQ
e3:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bh
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = bk
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 12
	ek = 0
	goto l
eR:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	eh = jK
	goto eS
eT:
	jM = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = jM
	goto eU
eV:
	if bj != 0 {
		ej = bj
		goto e1
	}
	m.StepsLeft = b - 1
	jO = Fn12614(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = jO
	goto eW
eX:
	m.StepsLeft = b - 1
	jQ = Fn9884(m, bi, bk)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto e3
	}
	cE = jQ
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cE
	goto e0
e2:
	ek = ej
	goto l
bS:
	m.StepsLeft = b - 1
	j5 = Fn9892(m, cG)
	a = m.M
	b = m.StepsLeft
	bl = j5
	goto bT
bU:
	m.StepsLeft = b - 1
	j7 = Fn5914(m, c, bl)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		e = c
		f = K
		g = J
		h = bl
		i = t
		n = q
		j = o
		k = p
		l = 25
		goto a
	}
	Z = j7
	goto bV
bW:
	el = base.B2i32(Z == 2)
	if Z == 2 {
		aK = K
		al = J
		B = Z
		u = el
		goto h
	}
	cH = el
	goto bX
bY:
	m.StepsLeft = b - 1
	kb = Fn503(m, Z, K, J, X)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		e = c
		f = K
		g = J
		h = Z
		i = cH
		n = q
		j = o
		k = p
		l = 26
		goto a
	}
	aJ = kb
	goto bZ
b0:
	ke = base.B2i32(aJ != 2)
	if aJ != 2 {
		O = aJ
		goto b
	}
	em = ke
	goto b1
b2:
	en = 0
	kg = m.G1
	if kg == 2 {
		goto e4
	}
	bm = 28475960
	bn = 25170081
	eo = en
e5:
	ko = m.G1
	if ko == 2 {
		goto e6
	}
	ep = en
e7:
	kv = m.G1
	if kv == 0 {
		goto e8
	}
	bo = eo
e9:
	kx = m.G1
	if kx == 0 {
		goto fa
	}
	bp = bo
fb:
	kz = m.G1
	eq = 0
	if base.B2i32(kz == eq)|base.B2i32(ep == eq) != 0 {
		goto fc
	}
	cJ = bp
fd:
	kC = m.G1
	if kC == 0 {
		goto fe
	}
ff:
	er = cJ
fg:
	kD = m.G1
	if kD == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kN = m.G1
	if kN == 1 {
		e = c
		f = aK
		g = al
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 27
		goto a
	}
	cL = es
	goto b3
e4:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 12
	kk = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(cI)))
	km = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	bm = kl
	bn = km
	eo = kn
	goto e5
fi:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bm
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bp
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 12
	es = 0
	goto m
e6:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	ep = ku
	goto e7
e8:
	kw = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = kw
	goto e9
fa:
	if bo != 0 {
		er = bo
		goto fg
	}
	m.StepsLeft = b - 1
	ky = Fn12614(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = ky
	goto fb
fc:
	m.StepsLeft = b - 1
	kA = Fn9884(m, bn, bp)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		goto fi
	}
	cJ = kA
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cJ
	goto ff
fh:
	es = er
	goto m
b4:
	m.StepsLeft = b - 1
	kP = Fn9892(m, cL)
	a = m.M
	b = m.StepsLeft
	bq = kP
	goto b5
b6:
	m.StepsLeft = b - 1
	kR = Fn5914(m, c, bq)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		e = c
		f = bq
		g = al
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 28
		goto a
	}
	aL = kR
	goto b7
b8:
	am = al
	goto b9
ca:
	et = kT
	goto cb
cc:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 29) != 0 {
		goto fj
	}
	cP = aL
fk:
	lu = m.G1
	if lu == 0 {
		goto fl
	}
	bv = cP
fm:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(d == 30) != 0 {
		goto fn
	}
	W = bv
fo:
	lz = m.G1
	if lz == 0 {
		goto fp
	}
	cQ = am
fq:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 31) != 0 {
		goto fr
	}
	cU = cQ
fs:
	if cU != 0 {
		goto ft
	}
	eL = W
fu:
	ma = m.G1
	if ma != 0 {
		goto fv
	}
	eM = eL
fw:
	L = eM
	cV = cU
	goto cd
fj:
	eu = 0
	kW = m.G1
	if kW == 2 {
		goto fx
	}
	br = 28475964
	bs = 25170080
	ev = eu
fy:
	k4 = m.G1
	if k4 == 2 {
		goto fz
	}
	ew = eu
fA:
	lb = m.G1
	if lb == 0 {
		goto fB
	}
	bt = ev
fC:
	ld = m.G1
	if ld == 0 {
		goto fD
	}
	bu = bt
fE:
	lf = m.G1
	ex = 0
	if base.B2i32(lf == ex)|base.B2i32(ew == ex) != 0 {
		goto fF
	}
	cN = bu
fG:
	li = m.G1
	if li == 0 {
		goto fH
	}
fI:
	ey = cN
fJ:
	lj = m.G1
	if lj == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	lt = m.G1
	if lt == 1 {
		e = c
		f = aL
		g = am
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 29
		goto a
	}
	cP = ez
	goto fk
fx:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 12
	k0 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	k2 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	br = k1
	bs = k2
	ev = k3
	goto fy
fL:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = 0
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = br
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bu
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 12
	ez = 0
	goto n
fz:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	ew = la
	goto fA
fB:
	lc = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = lc
	goto fC
fD:
	if bt != 0 {
		ey = bt
		goto fJ
	}
	m.StepsLeft = b - 1
	le = Fn12614(m, bs)
	a = m.M
	b = m.StepsLeft
	bu = le
	goto fE
fF:
	m.StepsLeft = b - 1
	lg = Fn9884(m, bs, bu)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		goto fL
	}
	cN = lg
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(br))) = cN
	goto fI
fK:
	ez = ey
	goto n
fl:
	m.StepsLeft = b - 1
	lv = Fn9892(m, cP)
	a = m.M
	b = m.StepsLeft
	bv = lv
	goto fm
fn:
	m.StepsLeft = b - 1
	lx = Fn5914(m, c, bv)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = c
		f = bv
		g = am
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 30
		goto a
	}
	W = lx
	goto fo
fp:
	eA = base.B2i32(W == 2)
	if W == 2 {
		aQ = W
		an = eA
		S = B
		C = u
		goto i
	}
	cQ = eA
	goto fq
fr:
	cR = 0
	lB = m.G1
	if lB == 2 {
		goto fM
	}
	aM = W
	aN = 15
	eB = cR
fN:
	lJ = m.G1
	if lJ == 2 {
		goto fO
	}
	eC = cR
fP:
	lQ = m.G1
	if lQ == 0 {
		goto fQ
	}
	aO = eB
	eE = cR
fR:
	lS = m.G1
	if lS == 0 {
		goto fS
	}
	bw = aN
fT:
	lU = m.G1
	eG = 0
	if base.B2i32(lU == eG)|base.B2i32(eC == eG) != 0 {
		goto fU
	}
	eI = bw
fV:
	eJ = eI
fW:
	lX = m.G1
	if lX == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l9 = m.G1
	if l9 == 1 {
		e = c
		f = W
		g = cQ
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 31
		goto a
	}
	cU = eK
	goto fs
fM:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 12
	lF = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(cS)))
	lH = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	aM = lG
	aN = lH
	eB = lI
	goto fN
fY:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 0
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 4
	l5 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aM
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = aO
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 12
	eK = 0
	goto o
fO:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	eC = lP
	goto fP
fQ:
	lR = m.G0
	eD = lR - 16
	m.G0 = eD
	aO = eD
	eE = base.B2i32(aM&aN&1 == 0)
	goto fR
fS:
	if uint32(aM^aN) < 2 {
		goto fZ
	}
	eF = 0
f0:
	if eE == 0 {
		eJ = eF
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	lT = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = lT
	goto fT
fZ:
	eF = 6
	goto f0
fU:
	eH = 1
	m.StepsLeft = b - 1
	lV = Fn10772(m, aM, bw, eH, aO)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == eH {
		goto fY
	}
	eI = lV
	goto fV
fX:
	m.G0 = aO + 16
	eK = eJ
	goto o
ft:
	eL = 1
	goto fu
fv:
	eM = W
	goto fw
ce:
	eN = 0
	mc = m.G1
	if mc == 2 {
		goto f1
	}
	bx = 28475968
	by = 25340091
	eO = eN
f2:
	mk = m.G1
	if mk == 2 {
		goto f3
	}
	eP = eN
f4:
	mr = m.G1
	if mr == 0 {
		goto f5
	}
	bz = eO
f6:
	mt = m.G1
	if mt == 0 {
		goto f7
	}
	bA = bz
f8:
	mv = m.G1
	eQ = 0
	if base.B2i32(mv == eQ)|base.B2i32(eP == eQ) != 0 {
		goto f9
	}
	cX = bA
ga:
	my = m.G1
	if my == 0 {
		goto gb
	}
gc:
	eR = cX
gd:
	mz = m.G1
	if mz == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	mJ = m.G1
	if mJ == 1 {
		e = c
		f = L
		g = cV
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 32
		goto a
	}
	cZ = eS
	goto cf
f1:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(cW)))
	mi = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	bx = mh
	by = mi
	eO = mj
	goto f2
gf:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = 0
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bx
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = bA
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 12
	eS = 0
	goto p
f3:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	eP = mq
	goto f4
f5:
	ms = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = ms
	goto f6
f7:
	if bz != 0 {
		eR = bz
		goto gd
	}
	m.StepsLeft = b - 1
	mu = Fn12614(m, by)
	a = m.M
	b = m.StepsLeft
	bA = mu
	goto f8
f9:
	m.StepsLeft = b - 1
	mw = Fn9884(m, by, bA)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		goto gf
	}
	cX = mw
	goto ga
gb:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cX
	goto gc
ge:
	eS = eR
	goto p
cg:
	m.StepsLeft = b - 1
	mL = Fn9892(m, cZ)
	a = m.M
	b = m.StepsLeft
	bB = mL
	goto ch
ci:
	m.StepsLeft = b - 1
	mN = Fn5914(m, c, bB)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = c
		f = L
		g = bB
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 33
		goto a
	}
	N = mN
	goto cj
ck:
	eT = base.B2i32(N == 2)
	if N == 2 {
		aQ = L
		an = N
		S = eT
		C = u
		goto i
	}
	c0 = eT
	goto cl
cm:
	eU = 0
	mR = m.G1
	if mR == 2 {
		goto gg
	}
	bC = 28475972
	bD = 25220835
	eV = eU
gh:
	mZ = m.G1
	if mZ == 2 {
		goto gi
	}
	eW = eU
gj:
	m6 = m.G1
	if m6 == 0 {
		goto gk
	}
	bE = eV
gl:
	m8 = m.G1
	if m8 == 0 {
		goto gm
	}
	bF = bE
gn:
	na = m.G1
	eX = 0
	if base.B2i32(na == eX)|base.B2i32(eW == eX) != 0 {
		goto gp
	}
	c2 = bF
gq:
	nd = m.G1
	if nd == 0 {
		goto gr
	}
gs:
	eY = c2
gt:
	ne = m.G1
	if ne == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	no = m.G1
	if no == 1 {
		e = c
		f = L
		g = N
		h = c0
		i = u
		n = q
		j = o
		k = p
		l = 34
		goto a
	}
	c4 = eZ
	goto cn
gg:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 12
	mV = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(c1)))
	mX = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	bC = mW
	bD = mX
	eV = mY
	goto gh
gv:
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = 0
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 4
	nk = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bC
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = bF
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 12
	eZ = 0
	goto q
gi:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	eW = m5
	goto gj
gk:
	m7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m7
	goto gl
gm:
	if bE != 0 {
		eY = bE
		goto gt
	}
	m.StepsLeft = b - 1
	m9 = Fn12614(m, bD)
	a = m.M
	b = m.StepsLeft
	bF = m9
	goto gn
gp:
	m.StepsLeft = b - 1
	nb = Fn9884(m, bD, bF)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		goto gv
	}
	c2 = nb
	goto gq
gr:
	*(*int32)(unsafe.Add(a, uint32(bC))) = c2
	goto gs
gu:
	eZ = eY
	goto q
co:
	m.StepsLeft = b - 1
	nq = Fn9892(m, c4)
	a = m.M
	b = m.StepsLeft
	bG = nq
	goto cp
cq:
	m.StepsLeft = b - 1
	ns = Fn5914(m, c, bG)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		e = c
		f = L
		g = N
		h = bG
		i = u
		n = q
		j = o
		k = p
		l = 35
		goto a
	}
	aa = ns
	goto cr
cs:
	e0 = base.B2i32(aa == 2)
	if aa == 2 {
		aQ = L
		an = N
		S = aa
		C = e0
		goto i
	}
	c5 = e0
	goto ct
cu:
	e1 = 1
	m.StepsLeft = b - 1
	nw = Fn505(m, aa, N, L, e1, X)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == e1 {
		e = c
		f = L
		g = N
		h = aa
		i = c5
		n = q
		j = o
		k = p
		l = 36
		goto a
	}
	aP = nw
	goto cv
cw:
	nz = base.B2i32(aP != 2)
	if aP != 2 {
		O = aP
		goto b
	}
	e2 = nz
	goto cx
cy:
	e3 = 0
	nB = m.G1
	if nB == 2 {
		goto gw
	}
	bH = 28475976
	bI = 25170081
	e4 = e3
gx:
	nJ = m.G1
	if nJ == 2 {
		goto gy
	}
	e5 = e3
gz:
	nQ = m.G1
	if nQ == 0 {
		goto gA
	}
	bJ = e4
gB:
	nS = m.G1
	if nS == 0 {
		goto gC
	}
	bK = bJ
gD:
	nU = m.G1
	e6 = 0
	if base.B2i32(nU == e6)|base.B2i32(e5 == e6) != 0 {
		goto gE
	}
	c7 = bK
gF:
	nX = m.G1
	if nX == 0 {
		goto gG
	}
gH:
	e7 = c7
gI:
	nY = m.G1
	if nY == 0 {
		goto gJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n8 = m.G1
	if n8 == 1 {
		e = c
		f = aQ
		g = an
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 37
		goto a
	}
	c9 = e8
	goto cz
gw:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 12
	nF = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(c6)))
	nH = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	bH = nG
	bI = nH
	e4 = nI
	goto gx
gK:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = 0
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bH
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = bK
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 12
	e8 = 0
	goto r
gy:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	e5 = nP
	goto gz
gA:
	nR = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = nR
	goto gB
gC:
	if bJ != 0 {
		e7 = bJ
		goto gI
	}
	m.StepsLeft = b - 1
	nT = Fn12614(m, bI)
	a = m.M
	b = m.StepsLeft
	bK = nT
	goto gD
gE:
	m.StepsLeft = b - 1
	nV = Fn9884(m, bI, bK)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		goto gK
	}
	c7 = nV
	goto gF
gG:
	*(*int32)(unsafe.Add(a, uint32(bH))) = c7
	goto gH
gJ:
	e8 = e7
	goto r
cA:
	m.StepsLeft = b - 1
	oa = Fn9892(m, c9)
	a = m.M
	b = m.StepsLeft
	bL = oa
	goto cB
cC:
	m.StepsLeft = b - 1
	oc = Fn5914(m, c, bL)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		e = c
		f = bL
		g = an
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 38
		goto a
	}
	aR = oc
	goto cD
cE:
	bM = bL
	goto cF
cG:
	if bM != 0 {
		fg = bM
		bT = aR
		bU = S
		goto cQ
	}
	aS = 2
	goto cH
cI:
	e9 = 0
	oh = m.G1
	if oh == 2 {
		goto gL
	}
	bN = 28475980
	bO = 25170080
	fa = e9
gM:
	op = m.G1
	if op == 2 {
		goto gN
	}
	fb = e9
gO:
	ow = m.G1
	if ow == 0 {
		goto gP
	}
	bP = fa
gQ:
	oy = m.G1
	if oy == 0 {
		goto gR
	}
	bQ = bP
gS:
	oA = m.G1
	fc = 0
	if base.B2i32(oA == fc)|base.B2i32(fb == fc) != 0 {
		goto gT
	}
	db = bQ
gU:
	oD = m.G1
	if oD == 0 {
		goto gV
	}
gW:
	fd = db
gX:
	oE = m.G1
	if oE == 0 {
		goto gY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	oO = m.G1
	if oO == 1 {
		e = c
		f = aS
		g = aR
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 39
		goto a
	}
	dd = fe
	goto cJ
gL:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 12
	ol = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(ol)))
	om = *(*int32)(unsafe.Add(a, uint32(da)))
	on = *(*int32)(unsafe.Add(a, uint32(da)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(da)+8))
	bN = om
	bO = on
	fa = oo
	goto gM
gZ:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bN
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = bQ
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 12
	fe = 0
	goto s
gN:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	fb = ov
	goto gO
gP:
	ox = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = ox
	goto gQ
gR:
	if bP != 0 {
		fd = bP
		goto gX
	}
	m.StepsLeft = b - 1
	oz = Fn12614(m, bO)
	a = m.M
	b = m.StepsLeft
	bQ = oz
	goto gS
gT:
	m.StepsLeft = b - 1
	oB = Fn9884(m, bO, bQ)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto gZ
	}
	db = oB
	goto gU
gV:
	*(*int32)(unsafe.Add(a, uint32(bN))) = db
	goto gW
gY:
	fe = fd
	goto s
cK:
	m.StepsLeft = b - 1
	oQ = Fn9892(m, dd)
	a = m.M
	b = m.StepsLeft
	bR = oQ
	goto cL
cM:
	m.StepsLeft = b - 1
	oS = Fn5914(m, c, bR)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		e = c
		f = aS
		g = bR
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 40
		goto a
	}
	bS = oS
	goto cN
cO:
	oV = base.B2i32(bS == 2)
	if bS == 2 {
		O = aS
		goto b
	}
	ff = oV
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 3
	bV = r + 16
	goto cS
cT:
	fh = 1
	m.StepsLeft = b - 1
	oY = Fn10772(m, bT, 45, fh, bV)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == fh {
		e = c
		f = bV
		g = bT
		h = bU
		i = C
		n = q
		j = o
		k = p
		l = 41
		goto a
	}
	bW = oY
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(r))) = 15
	bX = 2
	goto cW
cX:
	fi = 1
	m.StepsLeft = b - 1
	o2 = Fn10772(m, bW, 37, fi, r)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == fi {
		e = c
		f = bX
		g = bW
		h = bU
		i = C
		n = q
		j = o
		k = p
		l = 42
		goto a
	}
	T = o2
	goto cY
cZ:
	o5 = base.B2i32(T == 2)
	if T == 2 {
		O = bX
		goto b
	}
	aT = 2
	de = o5
	goto c0
c1:
	fj = 0
	o7 = m.G1
	if o7 == 2 {
		goto g0
	}
	bY = 28475984
	bZ = 25339293
	fk = fj
g1:
	pf = m.G1
	if pf == 2 {
		goto g2
	}
	fl = fj
g3:
	pm = m.G1
	if pm == 0 {
		goto g4
	}
	b0 = fk
g5:
	po = m.G1
	if po == 0 {
		goto g6
	}
	b1 = b0
g7:
	pq = m.G1
	fm = 0
	if base.B2i32(pq == fm)|base.B2i32(fl == fm) != 0 {
		goto g8
	}
	dg = b1
g9:
	pt = m.G1
	if pt == 0 {
		goto ha
	}
hb:
	fn = dg
hc:
	pu = m.G1
	if pu == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pE = m.G1
	if pE == 1 {
		e = c
		f = aT
		g = T
		h = de
		i = C
		n = q
		j = o
		k = p
		l = 43
		goto a
	}
	di = fo
	goto c2
g0:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 12
	pb = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(df)))
	pd = *(*int32)(unsafe.Add(a, uint32(df)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bY = pc
	bZ = pd
	fk = pe
	goto g1
he:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = 0
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bY
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = b1
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 12
	fo = 0
	goto t
g2:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 4
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	fl = pl
	goto g3
g4:
	pn = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = pn
	goto g5
g6:
	if b0 != 0 {
		fn = b0
		goto hc
	}
	m.StepsLeft = b - 1
	pp = Fn12614(m, bZ)
	a = m.M
	b = m.StepsLeft
	b1 = pp
	goto g7
g8:
	m.StepsLeft = b - 1
	pr = Fn9884(m, bZ, b1)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		goto he
	}
	dg = pr
	goto g9
ha:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dg
	goto hb
hd:
	fo = fn
	goto t
c3:
	m.StepsLeft = b - 1
	pG = Fn9892(m, di)
	a = m.M
	b = m.StepsLeft
	b2 = pG
	goto c4
c5:
	m.StepsLeft = b - 1
	pI = Fn5914(m, c, b2)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		e = c
		f = aT
		g = T
		h = b2
		i = C
		n = q
		j = o
		k = p
		l = 44
		goto a
	}
	ab = pI
	goto c6
c7:
	pL = base.B2i32(ab == 2)
	if ab == 2 {
		O = aT
		goto b
	}
	ao = 2
	dj = pL
	goto c8
c9:
	fp = 0
	pN = m.G1
	if pN == 2 {
		goto hf
	}
	b3 = 28475988
	b4 = 25220835
	fq = fp
hg:
	pV = m.G1
	if pV == 2 {
		goto hh
	}
	fr = fp
hi:
	p2 = m.G1
	if p2 == 0 {
		goto hj
	}
	b5 = fq
hk:
	p4 = m.G1
	if p4 == 0 {
		goto hl
	}
	b6 = b5
hm:
	p6 = m.G1
	fs = 0
	if base.B2i32(p6 == fs)|base.B2i32(fr == fs) != 0 {
		goto hn
	}
	dl = b6
ho:
	p9 = m.G1
	if p9 == 0 {
		goto hp
	}
hq:
	ft = dl
hr:
	qa = m.G1
	if qa == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	qk = m.G1
	if qk == 1 {
		e = c
		f = ao
		g = T
		h = ab
		i = dj
		n = q
		j = o
		k = p
		l = 45
		goto a
	}
	dn = fu
	goto da
hf:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 12
	pR = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(pR)))
	pS = *(*int32)(unsafe.Add(a, uint32(dk)))
	pT = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	b3 = pS
	b4 = pT
	fq = pU
	goto hg
ht:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = 0
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = b3
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = b6
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 12
	fu = 0
	goto u
hh:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 4
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	fr = p1
	goto hi
hj:
	p3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = p3
	goto hk
hl:
	if b5 != 0 {
		ft = b5
		goto hr
	}
	m.StepsLeft = b - 1
	p5 = Fn12614(m, b4)
	a = m.M
	b = m.StepsLeft
	b6 = p5
	goto hm
hn:
	m.StepsLeft = b - 1
	p7 = Fn9884(m, b4, b6)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		goto ht
	}
	dl = p7
	goto ho
hp:
	*(*int32)(unsafe.Add(a, uint32(b3))) = dl
	goto hq
hs:
	fu = ft
	goto u
db:
	m.StepsLeft = b - 1
	qm = Fn9892(m, dn)
	a = m.M
	b = m.StepsLeft
	b7 = qm
	goto dc
dd:
	m.StepsLeft = b - 1
	qo = Fn5914(m, c, b7)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		e = c
		f = ao
		g = T
		h = ab
		i = b7
		n = q
		j = o
		k = p
		l = 46
		goto a
	}
	b8 = qo
	goto de
df:
	m.StepsLeft = b - 1
	qs = Fn505(m, b8, ab, T, 3, X)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		e = b8
		f = ao
		g = T
		h = ab
		i = b7
		n = q
		j = o
		k = p
		l = 47
		goto a
	}
	fv = qs
	goto dg
dh:
	m.G0 = r + 48
	m.StepsLeft = b
	return O
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, fx, fy, fz, fA, fB, O, fC, fD, fE, fF, fG, fH, fI, fJ, c int32
	var cf, v, ds, dt, du, dv, dw, fK, fL, fM, fN, fO, fP, fQ, f, fR int32
	var fS, dx, dy, fT, fU, s, ad, az, U, F, fV, bb, dz, dA, bc, bd int32
	var fW, fX, dB, dC, dD, cg, ch, ci, be, fY, dE, fZ, f0, bf, f1, f2 int32
	var dF, dG, J, f3, V, cj, f4, f5, dH, dI, f6, dJ, P, dK, f7, bg int32
	var f8, f9, dL, dM, ga, ck, cl, bh, gb, gc, dN, gd, bi, ge, gf, dO int32
	var dP, W, gg, bj, cm, X, dQ, gh, dR, dS, dT, dU, gi, dV, gj, bk int32
	var bl, cn, co, cp, gk, gl, bm, gm, dW, gn, gp, dX, dY, cq, gq, D int32
	var K, ae, r, af, gr, Y, dZ, gs, d0, d1, aA, bn, aB, gt, d2, gu int32
	var gv, gw, d3, cr, gx, gy, gz, gA, bo, bp, d4, bq, gB, d5, d6, d7 int32
	var aC, aD, aE, gC, cs, aF, ct, br, gD, d8, gE, gF, gG, gH, gI, cu int32
	var gJ, gK, gL, bs, cv, d9, gM, gN, gO, gP, gQ, gR, gS, ea, gT, gU int32
	var cw, gV, eb, ec, gW, gX, ed, gY, gZ, g0, g1, g2, g3, g4, cx, g5 int32
	var g6, g7, ee, g8, bt, g9, ha, hb, bu, bv, bw, hc, hd, he, ef, hf int32
	var d, Z, E, z, u, aa, G, hg, cy, hh, eg, hi, eh, hj, bx, aG int32
	var hk, hl, ei, ej, ek, cz, cA, by, hm, hn, ho, bz, hp, hq, el, em int32
	var Q, en, hr, aH, cB, hs, ht, bA, eo, hu, ep, eq, er, es, aI, R int32
	var aJ, H, hv, et, hw, bB, bC, hx, hy, hz, bD, hA, cC, eu, ev, ew int32
	var ex, ey, ez, ag, A, ah, bE, hB, hC, hD, eA, hE, cD, bF, bG, bH int32
	var ai, hF, eB, eC, eD, aK, bI, bJ, aL, hG, I, hH, hI, hJ, eE, hK int32
	var eF, aM, eG, eH, eI, eJ, eK, eL, aN, aO, aP, aj, L, N, hL, hM int32
	var hN, bK, ab, S, hO, hP, hQ, ak, hR, bL, hS, hT, hU, bM, hV, cE int32
	var hW, hX, hY, hZ, h0, aQ, h1, h2, h3, h4, h5, bN, bO, aR, eM, cF int32
	var h6, h7, h8, h9, ia, ib, ic, bP, id, ie, cG, aS, ig, eN, ih, ii int32
	var bQ, ij, ik, il, aT, bR, im, eO, in, io, eP, ip, cH, iq, cI, ir int32
	var is, eQ, it, iu, iv, cJ, cK, cL, cM, iw, ix, iy, iz, iA, iB, aU int32
	var iC, iD, iE, iF, iG, eR, iH, iI, iJ, bS, iK, eS, iL, iM, iN, iO int32
	var iP, bT, iQ, iR, iS, iT, bU, cN, cO, eT, iU, iV, iW, iX, iY, iZ int32
	var i0, eU, i1, i2, cP, i3, eV, i4, i5, eW, i6, i7, i8, i9, ja, jb int32
	var jc, bV, jd, je, jf, eX, jg, bW, jh, ji, jj, bX, bY, jk, eY, jl int32
	var jm, eZ, jn, jo, jp, e0, al, am, B, an, aV, jq, jr, js, jt, ao int32
	var aW, aX, bZ, aY, aZ, a0, ju, b0, jv, b1, jw, jx, jy, jz, jA, a1 int32
	var jB, jC, jD, jE, jF, b2, b3, a2, e1, cQ, jG, jH, jI, jJ, jK, jL int32
	var jM, b4, jN, jO, cR, a3, jP, e2, jQ, jR, b5, jS, jT, jU, a4, b6 int32
	var jV, e3, jW, jX, e4, jY, cS, jZ, cT, j0, j1, e5, j2, j3, j4, cU int32
	var cV, cW, cX, j5, j6, j7, j8, j9, ka, a5, kb, kc, kd, ke, kf, cY int32
	var e6, cZ, c0, b7, c1, e7, kg, c2, e8, c3, c4, b8, c5, e9, kh, c6 int32
	var c7, c8, c9, b9, da, db, ki, fa, fb, e, a6, w, y, x, g, h int32
	var kj, C, kk, kl, fc, km, kn, ap, ko, dc, kp, fd, kq, kr, aq, ks int32
	var dd, kt, fe, ku, kv, ar, kw, de, kx, ff, ky, kz, as, kA, df, kB int32
	var fg, kC, kD, at, kE, dg, kF, fh, kG, kH, au, kI, dh, kJ, fi, kK int32
	var kL, av, kM, di, kN, fj, kO, kP, aw, kQ, dj, kR, fk, kS, kT, ax int32
	var kU, kV, ca, cb, kW, kX, cc, kY, kZ, k0, fl, fm, dk, k1, fn, dl int32
	var k2, cd, k3, k4, k5, k6, k7, a7, k8, k9, la, lb, lc, ay, a8, fo int32
	var fp, fq, ld, le, lf, lg, lh, li, lj, dm, lk, ll, fr, lm, ln, a9 int32
	var ce, dn, lo, fs, lp, lq, do, lr, ls, lt, dp, dq, lu, dr, lv, lw int32
	var lx, ly, lz, ft, fu, fv, lA, lB, lC, lD, lE, lF, ba, lG, lH, lI int32
	var lJ, lK, fw, t, lL, i, j, k, l, n, o, p, q, lM, lN, lO int32
	var lP, lQ, lR, T, lS, lT, lU int32
	_, _, _ = it, j2, lv
	ac = 0
	fx = m.G1
	if fx == 2 {
		goto z
	}
	c = l0
	cf = l1
	v = l2
	ds = ac
	dt = ac
	du = ac
	dv = ac
	dw = ac
A:
	fK = m.G1
	if fK == 2 {
		goto B
	}
	f = ac
C:
	fR = m.G1
	if fR == 0 {
		goto D
	}
	s = ds
	ad = dt
	az = du
	U = dv
	F = dw
E:
	fV = m.G1
	if fV == 0 {
		goto F
	}
	bc = cf
	bd = az
G:
	fW = m.G1
	if fW == 0 {
		goto H
	}
	ci = bc
	be = bd
I:
	fY = m.G1
	dE = 0
	if base.B2i32(fY == dE)|base.B2i32(f == dE) != 0 {
		goto J
	}
	bf = ci
K:
	f1 = m.G1
	if f1 != 0 {
		goto L
	}
	if bf != 0 {
		ao = c
		aW = bf
		aX = v
		bZ = s
		aY = ad
		aZ = be
		a0 = U
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dF = f2
M:
	dG = bf
	J = dF
N:
	f3 = m.G1
	if f3 == 0 {
		goto O
	}
	P = dG
	dK = J
P:
	f7 = m.G1
	if f7 != 0 {
		goto Q
	}
	bg = base.B2i32(uint32(ad) <= uint32(s))
R:
	f8 = m.G1
	if f8 == 0 {
		goto S
	}
	cl = bg
	bh = dK
T:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	bi = cl
V:
	ge = m.G1
	if ge != 0 {
		goto W
	}
	if bi != 0 {
		D = P
		K = s
		ae = bi
		r = bh
		af = U
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dO = gf
X:
	dP = bh
	W = dO
Y:
	gg = m.G1
	if gg == 0 {
		goto Z
	}
	bk = P
	bl = s
	cn = W
	co = dP
	cp = U
aa:
	gk = m.G1
	if gk == 0 {
		goto ab
	}
	bm = bk
ac:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(f == 2) != 0 {
		goto ad
	}
	dX = bl
ae:
	dY = bm
	cq = dX
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	D = dY
	K = cq
	ae = cn
	r = co
	af = cp
d:
	gr = m.G1
	if gr == 0 {
		goto ah
	}
	aA = K
	bn = ae
	aB = af
ai:
	gt = m.G1
	if bn != 0 {
		goto aj
	}
	d2 = 1
ak:
	if d2 != 0 {
		goto al
	}
	cr = aA
am:
	gx = m.G1
	if gx == 0 {
		goto an
	}
	cs = D
	aF = cr
	ct = bn
	br = aB
ao:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
	bt = ct
aq:
	g9 = m.G1
	if g9 == 0 {
		goto ar
	}
	bu = c
	bv = cs
	bw = v
as:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	ef = bu
au:
	hf = m.G1
	if hf == 0 {
		t = aF
		goto b
	}
	d = ef
	Z = bv
	E = bw
	z = aF
	u = bt
	aa = r
	G = br
c:
	hg = m.G1
	if hg != 0 {
		goto av
	}
	cy = base.B2i32(4294967285 < uint32(u-58))
aw:
	hh = m.G1
	if hh == 0 {
		goto ax
	}
	bx = cy
	aG = aa
ay:
	hk = m.G1
	if hk == 0 {
		goto az
	}
	cA = bx
	by = G
aA:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	bz = cA
aC:
	hp = m.G1
	if hp == 0 {
		goto aD
	}
	el = aG
aE:
	em = bz
	Q = el
	en = by
aF:
	hr = m.G1
	if hr == 0 {
		goto aG
	}
	eq = em
	er = E
	es = en
aH:
	aI = eq
	R = er
	aJ = Q
	H = es
e:
	hv = m.G1
	if hv == 0 {
		goto aI
	}
	bB = aI
	bC = aJ
aJ:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 7) != 0 {
		goto aK
	}
	bD = bB
aL:
	hA = m.G1
	if hA == 0 {
		goto aM
	}
	ew = bD
	ex = u
	ey = bC
aN:
	ez = ew
	ag = R
	A = ex
	ah = ey
	bE = H
aO:
	hB = m.G1
	if hB == 0 {
		goto aP
	}
	cD = ez
	bF = ag
	bG = A
	bH = ah
	ai = bE
l:
	hF = m.G1
	if hF == 0 {
		goto aQ
	}
	eC = cD
aR:
	eD = eC
	aK = bF
	bI = bG
	bJ = bH
	aL = ai
aS:
	hG = m.G1
	if hG == 0 {
		goto aT
	}
	eI = eD
	eJ = z
	eK = bI
	eL = bJ
aU:
	aN = eI
	aO = aK
	aP = eJ
	aj = eK
	L = eL
	N = aL
f:
	hL = m.G1
	if hL == 0 {
		goto aV
	}
	bK = aN
	ab = aO
	S = aP
aW:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 8) != 0 {
		goto aX
	}
	ak = aj
aY:
	hR = m.G1
	if hR != 0 {
		goto aZ
	}
	bL = base.B2i32(0 < ak)
a0:
	hS = m.G1
	if hS == 0 {
		goto a1
	}
	bM = bL
a2:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 9) != 0 {
		goto a3
	}
a4:
	iG = m.G1
	if iG == 0 {
		t = S
		goto b
	}
	eR = bM
a5:
	iH = m.G1
	if iH == 0 {
		goto a6
	}
	bS = eR
a7:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 10) != 0 {
		goto a8
	}
	bW = ak
a9:
	jh = m.G1
	if jh == 0 {
		goto ba
	}
	bX = bS
	bY = L
bb:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(f == 11) != 0 {
		goto bc
	}
	eZ = bX
bd:
	jn = m.G1
	if jn == 0 {
		goto be
	}
	e0 = eZ
	al = ab
	am = S
	B = bW
	an = bY
	aV = N
bf:
	jq = m.G1
	if jq == 0 {
		goto bg
	}
	ao = d
	aW = e0
	aX = al
	bZ = am
	aY = B
	aZ = an
	a0 = aV
i:
	ju = m.G1
	if ju != 0 {
		goto bh
	}
	b0 = 0
bi:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(f == 12) != 0 {
		goto bj
	}
bk:
	kf = m.G1
	if kf == 0 {
		t = b0
		goto b
	}
	cY = ao
	e6 = aW
	cZ = aX
	c0 = b0
	b7 = aY
	c1 = aZ
	e7 = a0
bl:
	kg = m.G1
	if kg == 0 {
		goto bm
	}
	c2 = cY
	e8 = e6
	c3 = cZ
	c4 = c0
	b8 = b7
	c5 = c1
	e9 = e7
bn:
	kh = m.G1
	if kh == 0 {
		goto bo
	}
	c6 = c2
	c7 = e8
	c8 = c3
	c9 = c4
	b9 = b8
	da = c5
	db = e9
m:
	ki = m.G1
	if ki != 0 {
		goto bp
	}
	fa = b9
	fb = 0
bq:
	e = c6
	a6 = c8
	w = c9
	y = b9
	x = da
	g = fa
	h = fb
g:
	kj = m.G1
	if kj == 0 {
		goto br
	}
	C = a6
bs:
	kk = m.G1
	if kk == 0 {
		goto bt
	}
bu:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(f == 13) != 0 {
		goto bv
	}
	ap = w
bw:
	ko = m.G1
	if ko == 0 {
		goto bx
	}
	dc = ap
by:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(f == 14) != 0 {
		goto bz
	}
	aq = dc
bA:
	ks = m.G1
	if ks == 0 {
		goto bB
	}
	dd = aq
bC:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(f == 15) != 0 {
		goto bD
	}
	ar = dd
bE:
	kw = m.G1
	if kw == 0 {
		goto bF
	}
	de = ar
bG:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(f == 16) != 0 {
		goto bH
	}
	as = de
bI:
	kA = m.G1
	if kA == 0 {
		goto bJ
	}
	df = as
bK:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 17) != 0 {
		goto bL
	}
	at = df
bM:
	kE = m.G1
	if kE == 0 {
		goto bN
	}
	dg = at
bO:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 18) != 0 {
		goto bP
	}
	au = dg
bQ:
	kI = m.G1
	if kI == 0 {
		goto bR
	}
	dh = au
bS:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(f == 19) != 0 {
		goto bT
	}
	av = dh
bU:
	kM = m.G1
	if kM == 0 {
		goto bV
	}
	di = av
bW:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(f == 20) != 0 {
		goto bX
	}
	aw = di
bY:
	kQ = m.G1
	if kQ == 0 {
		goto bZ
	}
	dj = aw
b0:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(f == 21) != 0 {
		goto b1
	}
	ax = dj
b2:
	kU = m.G1
	if kU == 0 {
		goto b3
	}
	ca = h
	cb = ax
b4:
	kW = m.G1
	if kW == 0 {
		goto b5
	}
	cc = ca
b6:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(f == 22) != 0 {
		goto b7
	}
	fl = cb
b8:
	fm = cc
	dk = fl
b9:
	k1 = m.G1
	if k1 == 0 {
		goto ca
	}
	fn = fm
	dl = dk
cb:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 23) != 0 {
		goto cc
	}
cd:
	lK = m.G1
	if lK != 0 {
		goto ce
	}
	fw = 0
cf:
	t = fw
b:
	lL = m.G1
	if lL == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 32
	fB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(O)))
	fD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(O)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(O)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(O)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(O)+28))
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = fC
	cf = fJ
	v = fD
	ds = fE
	dt = fF
	du = fG
	dv = fH
	dw = fI
	goto A
a:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = q
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = F
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 32
	m.StepsLeft = b
	return 0
B:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	f = fQ
	goto C
D:
	fS = m.G0
	dx = fS - 48
	m.G0 = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	s = fU
	ad = fT
	az = dy
	U = dy & 577
	F = dx
	goto E
F:
	if U == 0 {
		goto ch
	}
	dA = az
ci:
	bc = base.B2i32(uint32(ad) <= uint32(s))
	bd = dA
	goto G
ch:
	bb = 2064
	dz = base.B2i32(az&bb != bb)
	if az&bb != bb {
		P = cf
		dK = dz
		goto P
	}
	dA = dz
	goto ci
H:
	if bc != 0 {
		cg = bc
		ch = bd
		goto n
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	dB = fX & 64
	if dB != 0 {
		cg = dB
		ch = bd
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dD = base.B2i32(uint32(dC) < 2)
	if uint32(dC) < 2 {
		dG = dD
		J = s
		goto N
	}
	cg = dD
	ch = s
n:
	ci = cg
	be = ch
	goto I
J:
	m.StepsLeft = b - 1
	fZ = Fn1278(m, c)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = c
		j = ci
		k = v
		l = s
		n = ad
		o = be
		p = U
		q = 0
		goto a
	}
	bf = fZ
	goto K
L:
	dF = be
	goto M
O:
	V = J + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f4 = base.B2i32(cj != 13)
	if cj != 13 {
		d = c
		Z = f4
		E = v
		z = s
		u = cj
		aa = J
		G = V
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dH = base.B2i32(uint32(V) < uint32(f5))
	if dH == 0 {
		goto cj
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	f6 = base.B2i32(dI != 10)
	if dI != 10 {
		d = c
		Z = f6
		E = v
		z = s
		u = 13
		aa = J
		G = V
		goto c
	}
	dJ = J + 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dJ
	d = c
	Z = dJ
	E = v
	z = s
	u = 10
	aa = J
	G = V
	goto c
cj:
	d = c
	Z = dH
	E = v
	z = s
	u = 13
	aa = J
	G = V
	goto c
Q:
	bg = ad
	goto R
S:
	if bg != 0 {
		ck = bg
		goto o
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	dL = f9 & 64
	if dL != 0 {
		ck = dL
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ga = base.B2i32(uint32(dM) < 2)
	if uint32(dM) < 2 {
		dP = ga
		W = s
		goto Y
	}
	ck = s
o:
	cl = ck
	bh = -1
	goto T
U:
	m.StepsLeft = b - 1
	gc = Fn1278(m, c)
	a = m.M
	b = m.StepsLeft
	dN = 1
	gd = m.G1
	if gd == dN {
		i = c
		j = P
		k = v
		l = s
		n = cl
		o = bh
		p = U
		q = dN
		goto a
	}
	bi = gc
	goto V
W:
	dO = bi
	goto X
Z:
	bj = W + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bj
	cm = 13
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X == cm {
		goto ck
	}
	dU = base.B2i32(X != 61)
	if X != 61 {
		D = P
		K = s
		ae = dU
		r = X
		af = X
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 37
	dV = 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+241)))
	bk = base.B2i32(gj&dV == 0)
	bl = dV
	cn = dU
	co = X
	cp = X
	goto aa
ck:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gh = base.B2i32(uint32(dQ) <= uint32(bj))
	if uint32(dQ) <= uint32(bj) {
		D = P
		K = s
		ae = W
		r = cm
		af = gh
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	dS = base.B2i32(dR != 10)
	if dR != 10 {
		D = P
		K = s
		ae = W
		r = cm
		af = dS
		goto d
	}
	dT = W + 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dT
	D = P
	K = s
	ae = dT
	r = 10
	af = dS
	goto d
ab:
	if bk != 0 {
		dY = bk
		cq = bl
		goto af
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bm = gl
	goto ac
ad:
	dW = 1
	m.StepsLeft = b - 1
	gn = Fn7703(m, c, bm, dW, 10447)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == dW {
		i = c
		j = bm
		k = v
		l = bl
		n = cn
		o = co
		p = cp
		q = 2
		goto a
	}
	dX = gn
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cq
	t = 326
	goto b
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if D == 0 {
		goto p
	}
	if Y&48 == 0 {
		goto p
	}
	switch r + 1 {
	case 0:
		ao = c
		aW = D
		aX = v
		bZ = K
		aY = r
		aZ = r
		a0 = Y
		goto i
	default:
		d = c
		Z = D
		E = v
		z = K
		u = r
		aa = r
		G = Y
		goto c
	case 10, 11, 12, 13, 14, 33:
	}
q:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+241)))
	d0 = 1
	if Y&384 != 0 {
		goto cl
	}
	d1 = d0
cm:
	aA = d1
	bn = base.B2i32(gs&d0 == 0)
	aB = Y
	goto ai
p:
	dZ = 115
	if r != dZ {
		goto q
	}
	if Y&4096 != 0 {
		d = c
		Z = D
		E = v
		z = K
		u = dZ
		aa = r
		G = Y
		goto c
	}
	goto q
cl:
	d1 = 16
	goto cm
aj:
	d2 = gt
	goto ak
al:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 3) != 0 {
		goto cn
	}
	d3 = aA
co:
	cr = d3
	goto am
cn:
	m.StepsLeft = b - 1
	gv = Fn7703(m, c, aB, aA, 10453)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		i = c
		j = D
		k = v
		l = aA
		n = bn
		o = r
		p = aB
		q = 3
		goto a
	}
	d3 = gv
	goto co
an:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cr
	gy = base.B2i32(r == -1)
	if r == -1 {
		aC = gy
		aD = aB
		goto h
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	gA = gz & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(gA)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = bo - 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bp
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = base.B2i32(uint32(bp) <= uint32(d4))
	if uint32(bp) <= uint32(d4) {
		aC = bo
		aD = bq
		goto h
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if gB != 10 {
		aC = bo
		aD = bq
		goto h
	}
	d5 = bo - 2
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	d7 = base.B2i32(d6 != 13)
	if d6 != 13 {
		aC = d7
		aD = bq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
	aC = d7
	aD = bq
h:
	aE = 37
	if D == 0 {
		t = aE
		goto b
	}
	if v&904 != 0 {
		t = aE
		goto b
	}
	if uint32(r-9) < 5 {
		t = aE
		goto b
	}
	gC = base.B2i32(r == 32)
	if r == 32 {
		t = aE
		goto b
	}
	cs = gC
	aF = aE
	ct = aC
	br = aD
	goto ao
ap:
	d8 = 0
	gE = m.G1
	if gE == 2 {
		goto cp
	}
	bs = 25240998
	cv = 14
	d9 = d8
cq:
	gM = m.G1
	if gM == 2 {
		goto cr
	}
	ea = d8
cs:
	gT = m.G1
	if gT == 0 {
		goto ct
	}
	cw = d9
cu:
	gV = m.G1
	eb = 0
	if base.B2i32(gV == eb)|base.B2i32(ea == eb) != 0 {
		goto cv
	}
	ed = bs
cw:
	gY = m.G1
	if gY == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g8 = m.G1
	if g8 == 1 {
		i = c
		j = cs
		k = v
		l = aF
		n = ct
		o = r
		p = br
		q = 4
		goto a
	}
	bt = ee
	goto aq
cp:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(cu)))
	gK = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	bs = gJ
	cv = gK
	d9 = gL
	goto cq
cy:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ec
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = bs
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = cw
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	ee = 0
	goto r
cr:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ea = gS
	goto cs
ct:
	gU = *(*int32)(unsafe.Add(a, _consts[10]))
	cw = gU
	goto cu
cv:
	ec = 0
	m.StepsLeft = b - 1
	gW = Fn9443(m, cw, bs, cv, ec)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto cy
	}
	ed = gW
	goto cw
cx:
	ee = ed
	goto r
ar:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = bt
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = 9486
	hb = *(*int32)(unsafe.Add(a, _consts[11]))
	bu = ha
	bv = hb
	bw = F + 32
	goto as
at:
	m.StepsLeft = b - 1
	hd = Fn10772(m, bu, bv, 2, bw)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		i = bu
		j = bv
		k = bw
		l = aF
		n = bt
		o = r
		p = br
		q = 5
		goto a
	}
	ef = hd
	goto au
av:
	cy = Z
	goto aw
ax:
	if cy != 0 {
		goto s
	}
	if 4294967269 < uint32(u&-33-91) {
		goto s
	}
	eg = base.B2i32(uint32(u) < 128)
	if uint32(u) < 128 {
		ez = eg
		ag = E
		A = u
		ah = 81
		bE = G
		goto aO
	}
	hi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eD = eg
	aK = E
	bI = u
	bJ = hi
	aL = G
	goto aS
s:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bx = base.B2i32(uint32(hj) <= uint32(eh))
	aG = eh
	goto ay
az:
	if bx != 0 {
		cz = bx
		goto t
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	ei = hl & 64
	if ei != 0 {
		cz = ei
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ek = base.B2i32(uint32(ej) < 2)
	if uint32(ej) < 2 {
		em = ek
		Q = aG
		en = G
		goto aF
	}
	cz = ek
t:
	cA = cz
	by = -1
	goto aA
aB:
	m.StepsLeft = b - 1
	hn = Fn1278(m, d)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		i = d
		j = cA
		k = E
		l = z
		n = u
		o = aG
		p = by
		q = 6
		goto a
	}
	bz = hn
	goto aC
aD:
	if bz != 0 {
		aI = bz
		R = E
		aJ = aG
		H = by
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	el = hq
	goto aE
aG:
	aH = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aH
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	hs = base.B2i32(cB != 13)
	if cB != 13 {
		aI = aH
		R = hs
		aJ = Q
		H = cB
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bA = base.B2i32(uint32(aH) < uint32(ht))
	if bA == 0 {
		goto cz
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	hu = base.B2i32(eo != 10)
	if eo != 10 {
		aI = hu
		R = bA
		aJ = Q
		H = 13
		goto e
	}
	ep = Q + 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ep
	eq = ep
	er = bA
	es = 10
	goto aH
cz:
	aI = aH
	R = bA
	aJ = Q
	H = 13
	goto e
aI:
	et = *(*int32)(unsafe.Add(a, uint32(d)+156))
	hw = *(*int32)(unsafe.Add(a, uint32(et)+48))
	bB = hw
	bC = et
	goto aJ
aK:
	m.StepsLeft = b - 1
	hy = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, H, 13, bC)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		i = d
		j = bB
		k = R
		l = z
		n = u
		o = bC
		p = H
		q = 7
		goto a
	}
	bD = hy
	goto aL
aM:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bD != 0 {
		cD = bD
		bF = R
		bG = u
		bH = cC
		ai = H
		goto l
	}
	eu = int32(*(*int8)(unsafe.Add(a, uint32(cC-1))))
	ev = base.B2i32(eu < 0)
	if eu < 0 {
		cD = ev
		bF = R
		bG = u
		bH = cC
		ai = H
		goto l
	}
	ew = ev
	ex = H
	ey = u
	goto aN
aP:
	hC = base.B2i32(59 < A)
	if 59 < A {
		e0 = hC
		al = ag
		am = z
		B = A
		an = ah
		aV = bE
		goto bf
	}
	hD = base.B2i32(A == -1)
	if A == -1 {
		ao = d
		aW = hD
		aX = ag
		bZ = z
		aY = A
		aZ = ah
		a0 = bE
		goto i
	}
	eA = 41
	hE = base.B2i32(A != 40)
	if A != 40 {
		c6 = d
		c7 = hE
		c8 = ag
		c9 = z
		b9 = A
		da = ah
		db = eA
		goto m
	}
	e = d
	a6 = ag
	w = z
	y = A
	x = ah
	g = eA
	h = A
	goto g
aQ:
	eB = base.B2i32(ai == -1)
	if ai == -1 {
		aN = eB
		aO = bF
		aP = z
		aj = bG
		L = bH
		N = ai
		goto f
	}
	eC = eB
	goto aR
aT:
	I = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	hI = hH & 65471
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(hI)
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eE = base.B2i32(uint32(hJ) < uint32(I))
	if eE == 0 {
		goto cA
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	eF = base.B2i32(hK == 10)
	if eF == 0 {
		goto cB
	}
	aM = bJ - 2
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	eH = base.B2i32(eG != 13)
	if eG != 13 {
		aN = eH
		aO = aK
		aP = I
		aj = aM
		L = I
		N = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aM
	eI = eH
	eJ = I
	eK = aM
	eL = aM
	goto aU
cA:
	aN = eE
	aO = aK
	aP = I
	aj = bI
	L = I
	N = aL
	goto f
cB:
	aN = eF
	aO = aK
	aP = I
	aj = bI
	L = I
	N = aL
	goto f
aV:
	hM = *(*int32)(unsafe.Add(a, uint32(d)+156))
	hN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bK = hN
	ab = hM
	S = 0
	goto aW
aX:
	m.StepsLeft = b - 1
	hP = Fn4548(m, L, bK, ab)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		i = d
		j = bK
		k = ab
		l = S
		n = aj
		o = L
		p = N
		q = 8
		goto a
	}
	ak = hP
	goto aY
aZ:
	bL = bK
	goto a0
a1:
	if bL != 0 {
		eR = bL
		goto a5
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)+156))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hU
	bM = F + 16
	goto a2
a3:
	cE = 0
	hW = m.G1
	if hW == 2 {
		goto cC
	}
	bN = d
	bO = 25352299
	aR = bM
	eM = cE
	cF = cE
cD:
	h6 = m.G1
	if h6 == 2 {
		goto cE
	}
	bP = cE
cF:
	id = m.G1
	if id == 0 {
		goto cG
	}
	aS = eM
cH:
	ig = m.G1
	eN = 0
	if base.B2i32(ig == eN)|base.B2i32(bP == eN) != 0 {
		goto cI
	}
	bQ = bO
cJ:
	ij = m.G1
	if ij == 0 {
		goto cK
	}
	aT = aR
	bR = cF
cL:
	im = m.G1
	if aT != 0 {
		goto cM
	}
	eO = 1
cN:
	if eO != 0 {
		goto cO
	}
	cI = aT
cP:
	ir = m.G1
	if ir == 0 {
		goto cQ
	}
cR:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(bP == 2) != 0 {
		goto cS
	}
cT:
	iv = m.G1
	if iv == 0 {
		goto cU
	}
u:
	iF = m.G1
	if iF == 1 {
		i = d
		j = bM
		k = ab
		l = S
		n = ak
		o = L
		p = N
		q = 9
		goto a
	}
	goto a4
cC:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 20
	h0 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bN = h1
	bO = h5
	aR = h2
	eM = h3
	cF = h4
	goto cD
j:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = cM
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bN
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = cL
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 20
	goto u
cE:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bP = ic
	goto cF
cG:
	ie = m.G0
	cG = ie - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = aR
	aS = cG
	goto cH
cI:
	m.StepsLeft = b - 1
	ih = Fn9304(m, bO, aR)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		cJ = bO
		cK = aR
		cL = cF
		cM = 0
		goto j
	}
	bQ = ih
	goto cJ
cK:
	m.StepsLeft = b - 1
	ik = Fn1287(m, bN)
	a = m.M
	b = m.StepsLeft
	il = *(*int32)(unsafe.Add(a, _consts[12]))
	aT = il
	bR = ik
	goto cL
cM:
	eO = im
	goto cN
cO:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bP == 1) != 0 {
		goto cV
	}
	cH = aT
cW:
	iq = m.G1
	if iq == 0 {
		goto cX
	}
cY:
	cI = cH
	goto cP
cV:
	m.StepsLeft = b - 1
	io = Fn9884(m, 25212951, 13)
	a = m.M
	b = m.StepsLeft
	eP = 1
	ip = m.G1
	if ip == eP {
		cJ = bQ
		cK = aT
		cL = bR
		cM = eP
		goto j
	}
	cH = io
	goto cW
cX:
	*(*int32)(unsafe.Add(a, _consts[12])) = cH
	goto cY
cQ:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ
	goto cR
cS:
	eQ = 1
	m.StepsLeft = b - 1
	it = Fn10772(m, bR, cI, eQ, aS)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == eQ {
		cJ = bQ
		cK = cI
		cL = bR
		cM = 2
		goto j
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn1238(m, bN)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + 16
	goto u
a6:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak + iI
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+156))
	bS = iJ
	goto a7
a8:
	eS = 0
	iL = m.G1
	if iL == 2 {
		goto cZ
	}
	bU = 25249079
	cN = 23
	cO = bS
	eT = eS
c0:
	iU = m.G1
	if iU == 2 {
		goto c1
	}
	eU = eS
c2:
	i1 = m.G1
	if i1 == 0 {
		goto c3
	}
	cP = eT
c4:
	i3 = m.G1
	eV = 0
	if base.B2i32(i3 == eV)|base.B2i32(eU == eV) != 0 {
		goto c5
	}
	eW = bU
c6:
	i6 = m.G1
	if i6 == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jg = m.G1
	if jg == 1 {
		i = d
		j = bS
		k = ab
		l = S
		n = ak
		o = L
		p = N
		q = 10
		goto a
	}
	bW = eX
	goto a9
cZ:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 16
	iP = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	iR = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = iQ
	cN = iR
	cO = iS
	eT = iT
	goto c0
c8:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = cP
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 16
	eX = 0
	goto v
c1:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	eU = i0
	goto c2
c3:
	i2 = *(*int32)(unsafe.Add(a, _consts[10]))
	cP = i2
	goto c4
c5:
	m.StepsLeft = b - 1
	i4 = Fn9412(m, cP, bU, cN, cO)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto c8
	}
	eW = i4
	goto c6
c7:
	eX = eW
	goto v
ba:
	ji = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	jj = *(*int32)(unsafe.Add(a, _consts[13]))
	bX = jj
	bY = ji
	goto bb
bc:
	eY = 1
	m.StepsLeft = b - 1
	jl = Fn10772(m, bY, bX, eY, F)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == eY {
		i = d
		j = bX
		k = ab
		l = S
		n = bW
		o = bY
		p = N
		q = 11
		goto a
	}
	eZ = jl
	goto bd
be:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	jp = jo | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(jp)
	t = S
	goto b
bg:
	jr = base.B2i32(B == 60)
	if B == 60 {
		c2 = d
		e8 = jr
		c3 = al
		c4 = am
		b8 = B
		c5 = an
		e9 = aV
		goto bn
	}
	js = base.B2i32(B == 91)
	if B == 91 {
		cY = d
		e6 = js
		cZ = al
		c0 = am
		b7 = B
		c1 = an
		e7 = aV
		goto bl
	}
	jt = base.B2i32(B != 123)
	if B != 123 {
		c6 = d
		c7 = jt
		c8 = al
		c9 = am
		b9 = B
		da = an
		db = aV
		goto m
	}
	e = d
	a6 = al
	w = am
	y = B
	x = an
	g = 125
	h = B
	goto g
bh:
	b0 = bZ
	goto bi
bj:
	b1 = 0
	jw = m.G1
	if jw == 2 {
		goto c9
	}
	b2 = ao
	b3 = 25269376
	a2 = b1
	e1 = b1
	cQ = b1
da:
	jG = m.G1
	if jG == 2 {
		goto db
	}
	b4 = b1
dc:
	jN = m.G1
	if jN == 0 {
		goto dd
	}
	a3 = e1
de:
	jP = m.G1
	e2 = 0
	if base.B2i32(jP == e2)|base.B2i32(b4 == e2) != 0 {
		goto df
	}
	b5 = b3
dg:
	jS = m.G1
	if jS == 0 {
		goto dh
	}
	a4 = a2
	b6 = cQ
di:
	jV = m.G1
	if a4 != 0 {
		goto dj
	}
	e3 = 1
dk:
	if e3 != 0 {
		goto dl
	}
	cT = a4
dm:
	j0 = m.G1
	if j0 == 0 {
		goto dn
	}
do:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(b4 == 2) != 0 {
		goto dp
	}
dq:
	j4 = m.G1
	if j4 == 0 {
		goto dr
	}
w:
	ke = m.G1
	if ke == 1 {
		i = ao
		j = aW
		k = aX
		l = b0
		n = aY
		o = aZ
		p = a0
		q = 12
		goto a
	}
	goto bk
c9:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 20
	jA = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	jC = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	b2 = jB
	b3 = jF
	a2 = jC
	e1 = jD
	cQ = jE
	goto da
k:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = cX
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = cW
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 20
	goto w
db:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	b4 = jM
	goto dc
dd:
	jO = m.G0
	cR = jO - 16
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = a2
	a3 = cR
	goto de
df:
	m.StepsLeft = b - 1
	jQ = Fn9304(m, b3, a2)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		cU = b3
		cV = a2
		cW = cQ
		cX = 0
		goto k
	}
	b5 = jQ
	goto dg
dh:
	m.StepsLeft = b - 1
	jT = Fn1287(m, b2)
	a = m.M
	b = m.StepsLeft
	jU = *(*int32)(unsafe.Add(a, _consts[12]))
	a4 = jU
	b6 = jT
	goto di
dj:
	e3 = jV
	goto dk
dl:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(b4 == 1) != 0 {
		goto ds
	}
	cS = a4
dt:
	jZ = m.G1
	if jZ == 0 {
		goto du
	}
dv:
	cT = cS
	goto dm
ds:
	m.StepsLeft = b - 1
	jX = Fn9884(m, 25212951, 13)
	a = m.M
	b = m.StepsLeft
	e4 = 1
	jY = m.G1
	if jY == e4 {
		cU = b5
		cV = a4
		cW = b6
		cX = e4
		goto k
	}
	cS = jX
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[12])) = cS
	goto dv
dn:
	*(*int32)(unsafe.Add(a, uint32(a3))) = b5
	goto do
dp:
	e5 = 1
	m.StepsLeft = b - 1
	j2 = Fn10772(m, b6, cT, e5, a3)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == e5 {
		cU = b5
		cV = cT
		cW = b6
		cX = 2
		goto k
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn1238(m, b2)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + 16
	goto w
bm:
	e = cY
	a6 = cZ
	w = c0
	y = b7
	x = c1
	g = 93
	h = b7
	goto g
bo:
	e = c2
	a6 = c3
	w = c4
	y = b8
	x = c5
	g = 62
	h = b8
	goto g
bp:
	fa = db
	fb = c7
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = w - 1
	C = x - 73
	goto bs
bt:
	switch C {
	case 0:
		df = w
		goto bK
	default:
		fn = h
		dl = w
		goto cb
	case 8:
	case 14:
		dd = w
		goto bC
	case 32:
		dg = w
		goto bO
	case 40:
		dc = w
		goto by
	case 41:
		di = w
		goto bW
	case 42:
		dj = w
		goto b0
	case 46:
		de = w
		goto bG
	case 47:
		dh = w
		goto bS
	}
	goto bu
bv:
	fc = 1
	m.StepsLeft = b - 1
	km = Fn5554(m, fc, 36)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == fc {
		i = e
		j = h
		k = C
		l = w
		n = y
		o = x
		p = g
		q = 13
		goto a
	}
	ap = km
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	t = 338
	goto b
bz:
	fd = 1
	m.StepsLeft = b - 1
	kq = Fn5554(m, fd, 36)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == fd {
		i = e
		j = h
		k = C
		l = dc
		n = y
		o = x
		p = g
		q = 14
		goto a
	}
	aq = kq
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	t = 338
	goto b
bD:
	fe = 1
	m.StepsLeft = b - 1
	ku = Fn5554(m, fe, 36)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == fe {
		i = e
		j = h
		k = C
		l = dd
		n = y
		o = x
		p = g
		q = 15
		goto a
	}
	ar = ku
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 16394
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	t = 341
	goto b
bH:
	ff = 1
	m.StepsLeft = b - 1
	ky = Fn5554(m, ff, 36)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == ff {
		i = e
		j = h
		k = C
		l = de
		n = y
		o = x
		p = g
		q = 16
		goto a
	}
	as = ky
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 16392
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	t = 342
	goto b
bL:
	fg = 1
	m.StepsLeft = b - 1
	kC = Fn5554(m, fg, 36)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == fg {
		i = e
		j = h
		k = C
		l = df
		n = y
		o = x
		p = g
		q = 17
		goto a
	}
	at = kC
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 16394
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	t = 343
	goto b
bP:
	fh = 1
	m.StepsLeft = b - 1
	kG = Fn5554(m, fh, 36)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == fh {
		i = e
		j = h
		k = C
		l = dg
		n = y
		o = x
		p = g
		q = 18
		goto a
	}
	au = kG
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 16392
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	t = 344
	goto b
bT:
	fi = 1
	m.StepsLeft = b - 1
	kK = Fn5554(m, fi, 36)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == fi {
		i = e
		j = h
		k = C
		l = dh
		n = y
		o = x
		p = g
		q = 19
		goto a
	}
	av = kK
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	t = 339
	goto b
bX:
	fj = 1
	m.StepsLeft = b - 1
	kO = Fn5554(m, fj, 36)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == fj {
		i = e
		j = h
		k = C
		l = di
		n = y
		o = x
		p = g
		q = 20
		goto a
	}
	aw = kO
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	t = 340
	goto b
b1:
	fk = 1
	m.StepsLeft = b - 1
	kS = Fn5554(m, fk, 36)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == fk {
		i = e
		j = h
		k = C
		l = dj
		n = y
		o = x
		p = g
		q = 21
		goto a
	}
	ax = kS
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+241)))
	ca = base.B2i32(kV&1 == 0)
	cb = 4224
	goto b4
b5:
	if ca != 0 {
		fm = ca
		dk = cb
		goto b9
	}
	kX = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cc = kX
	goto b6
b7:
	m.StepsLeft = b - 1
	kZ = Fn7703(m, e, cc, 4224, 10437)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		i = e
		j = cc
		k = C
		l = cb
		n = y
		o = x
		p = g
		q = 22
		goto a
	}
	fl = kZ
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = dk
	t = 337
	goto b
cc:
	cd = 0
	k3 = m.G1
	if k3 == 2 {
		goto dw
	}
	ay = e
	a8 = 25249079
	fo = cd
	fp = cd
	fq = cd
dx:
	ld = m.G1
	if ld == 2 {
		goto dy
	}
	dm = cd
dz:
	lk = m.G1
	if lk == 0 {
		goto dA
	}
	a9 = fo
	ce = fp
	dn = fq
dB:
	lo = m.G1
	fs = 0
	if base.B2i32(lo == fs)|base.B2i32(dm == fs) != 0 {
		goto dC
	}
	do = a8
dD:
	lr = m.G1
	if lr == 0 {
		goto dE
	}
	dp = do
	dq = ce
dF:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(dm == 1) != 0 {
		goto dG
	}
dH:
	lx = m.G1
	if lx == 0 {
		goto dI
	}
x:
	lJ = m.G1
	if lJ == 1 {
		i = e
		j = fn
		k = C
		l = dl
		n = y
		o = x
		p = g
		q = 23
		goto a
	}
	goto cd
dw:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 20
	k7 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	la = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ay = k8
	a8 = lc
	fo = k9
	fp = la
	fq = lb
	goto dx
y:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = fv
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = dn
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 20
	goto x
dy:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	dm = lj
	goto dz
dA:
	ll = m.G0
	fr = ll - 16
	m.G0 = fr
	m.StepsLeft = b - 1
	lm = Fn12614(m, a8)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(ay)+156))
	a9 = fr
	ce = lm
	dn = ln
	goto dB
dC:
	m.StepsLeft = b - 1
	lp = Fn9437(m, a8, ce, dn)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		ft = a8
		fu = ce
		fv = 0
		goto y
	}
	do = lp
	goto dD
dE:
	ls = *(*int32)(unsafe.Add(a, uint32(ay)+256))
	*(*int32)(unsafe.Add(a, uint32(a9))) = do
	lt = *(*int32)(unsafe.Add(a, _consts[13]))
	dp = lt
	dq = ls
	goto dF
dG:
	dr = 1
	m.StepsLeft = b - 1
	lv = Fn10772(m, dq, dp, dr, a9)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == dr {
		ft = dp
		fu = dq
		fv = dr
		goto y
	}
	goto dH
dI:
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+240)))
	lz = ly | 4096
	*(*uint16)(unsafe.Add(a, uint32(ay)+240)) = uint16(lz)
	m.G0 = a9 + 16
	goto x
ce:
	fw = dl
	goto cf
cg:
	m.G0 = F + 48
	m.StepsLeft = b
	return t
}
func Fn1964(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, cB, cC, cD, cE, cF, aZ, cG, cH, cI, j, bM, l, cJ, cK, cL int32
	var cM, cN, cO, cP, c, cQ, cR, r, cS, bN, cT, bO, cU, cV, a0, cW int32
	var a1, cX, cY, s, cZ, bP, c0, c1, bQ, c2, a2, c3, a3, c4, c5, t int32
	var c6, bR, c7, c8, c9, a4, da, a5, db, bS, a6, dc, dd, de, ax, df int32
	var dg, h, dh, di, dj, dk, dl, dm, a7, dn, do, dp, a8, a9, ay, dq int32
	var dr, ds, dt, du, dv, dw, ba, dx, bT, dy, dz, az, dA, bU, dB, dC int32
	var bV, bW, dD, dE, dF, dG, dH, dI, bb, dJ, dK, dL, bX, dM, n, dN int32
	var dO, bY, dP, dQ, dR, dS, dT, bZ, dU, dV, i, aA, dW, dX, dY, dZ int32
	var d0, d1, d2, aB, d3, b0, d4, b1, b2, d5, u, b3, aC, b4, d6, b5 int32
	var d7, d8, d9, b6, ea, eb, ec, ed, bc, ee, ef, eg, bd, be, eh, ei int32
	var ej, ek, el, em, b7, en, eo, ep, eq, er, es, v, et, eu, ev, w int32
	var ew, ex, ey, ez, x, eA, eB, eC, y, eD, eE, eF, eG, z, eH, eI int32
	var eJ, A, eK, eL, eM, eN, B, eO, eP, eQ, o, eR, b8, eS, eT, eU int32
	var aD, eV, eW, eX, eY, eZ, e0, bf, e1, e2, e3, bg, aE, C, e4, e5 int32
	var e6, e7, e8, e9, fa, aF, fb, b9, fc, fd, aG, fe, ff, ca, fg, bh int32
	var fh, fi, bi, bj, bk, fj, fk, fl, fm, fn, fo, bl, fp, fq, fr, fs int32
	var ft, fu, D, fv, fw, fx, E, fy, fz, fA, fB, F, fC, fD, fE, G int32
	var fF, fG, fH, fI, H, fJ, fK, fL, I, fM, fN, fO, fP, J, fQ, fR int32
	var fS, K, fT, cb, fU, fV, fW, L, fX, fY, fZ, N, f0, cc, f1, f2 int32
	var f3, O, f4, f5, f6, P, f7, cd, f8, f9, ga, Q, gb, gc, gd, R int32
	var ge, ce, gf, gg, gh, S, gi, gj, gk, T, gl, cf, gm, gn, gp, U int32
	var gq, gr, gs, V, gt, cg, gu, gv, gw, W, gx, gy, gz, X, gA, ch int32
	var gB, gC, gD, Y, gE, gF, gG, Z, gH, ci, gI, gJ, gK, aa, gL, gM int32
	var gN, ab, gO, cj, gP, gQ, gR, ac, gS, gT, gU, ad, gV, ck, gW, gX int32
	var gY, ae, gZ, g0, g1, af, g2, cl, g3, g4, g5, ag, g6, g7, g8, ah int32
	var g9, ha, hb, hc, ai, hd, he, hf, aj, hg, cm, hh, hi, hj, ak, hk int32
	var hl, hm, al, hn, ho, hp, hq, am, hr, hs, ht, p, hu, hv, hw, hx int32
	var aH, hy, hz, hA, hB, hC, hD, bm, hE, hF, hG, bn, aI, an, hH, hI int32
	var hJ, hK, hL, hM, hN, aJ, hO, cn, hP, hQ, aK, hR, hS, co, hT, bo int32
	var hU, hV, bp, bq, br, hW, hX, hY, hZ, h0, h1, bs, h2, h3, h4, h5 int32
	var h6, h7, ao, h8, h9, ia, ap, ib, ic, id, ie, aq, ig, ih, ii, ar int32
	var ij, ik, il, im, as, in, io, ip, at, iq, cp, ir, is, it, au, iu int32
	var iv, iw, q, ix, iy, iz, iA, aL, iB, iC, iD, iE, iF, iG, bt, iH int32
	var iI, iJ, bu, aM, av, iK, iL, iM, iN, iO, iP, iQ, aN, iR, cq, iS int32
	var iT, aO, iU, iV, cr, iW, bv, iX, iY, bw, bx, by, iZ, i0, i1, i2 int32
	var i3, i4, bz, i5, i6, i7, i8, i9, ja, aw, jb, jc, jd, k, je, jf int32
	var jg, jh, aP, ji, cs, jj, jk, jl, jm, jn, aQ, jo, jp, jq, jr, bA int32
	var aR, bB, bC, js, jt, ju, jv, jw, jx, jy, bD, jz, ct, jA, jB, bE int32
	var jC, cu, jD, cv, cw, jE, jF, jG, jH, jI, jJ, aS, jK, jL, jM, jN int32
	var jO, jP, aT, jQ, jR, jS, jT, jU, jV, aU, jW, jX, jY, jZ, bF, aV int32
	var bG, bH, j0, j1, j2, j3, j4, j5, j6, bI, j7, cx, j8, j9, bJ, ka int32
	var cy, kb, cz, cA, kc, kd, ke, kf, kg, kh, aW, ki, kj, kk, kl, km int32
	var kn, aX, ko, kp, kq, bK, kr, ks, d, e, f, g, kt, ku, kv, kw int32
	var kx, ky, bL, kz, kA, kB int32
	aY = 0
	cB = m.G1
	if cB == 2 {
		goto r
	}
	j = l0
	bM = aY
	l = aY
s:
	cJ = m.G1
	if cJ == 2 {
		goto t
	}
	c = aY
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	r = bM
w:
	cS = m.G1
	if r != 0 {
		goto x
	}
	bN = 1
y:
	if bN != 0 {
		goto z
	}
	a1 = r
A:
	cX = m.G1
	if cX == 0 {
		goto B
	}
	s = a1
C:
	cZ = m.G1
	if s != 0 {
		goto D
	}
	bP = 1
E:
	if bP != 0 {
		goto F
	}
	a3 = s
G:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	t = a3
I:
	c6 = m.G1
	if t != 0 {
		goto J
	}
	bR = 1
K:
	if bR != 0 {
		goto L
	}
	a5 = t
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	a6 = a5
O:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 3) != 0 {
		goto P
	}
	ax = a6
Q:
	df = m.G1
	if df == 0 {
		goto R
	}
	h = l
S:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(c == 4) != 0 {
		goto T
	}
	n = ax
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
W:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(c == 5) != 0 {
		goto X
	}
Y:
	er = m.G1
	if er == 0 {
		goto Z
	}
	v = j
aa:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(c == 6) != 0 {
		goto ab
	}
	w = n
ac:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 7) != 0 {
		goto ad
	}
ae:
	ey = m.G1
	if ey == 0 {
		goto af
	}
	x = v
ag:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
	y = w
ai:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(c == 9) != 0 {
		goto aj
	}
ak:
	eF = m.G1
	if eF == 0 {
		goto al
	}
	z = x
am:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 10) != 0 {
		goto an
	}
	A = y
ao:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 11) != 0 {
		goto ap
	}
aq:
	eM = m.G1
	if eM == 0 {
		goto ar
	}
	B = z
as:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 12) != 0 {
		goto at
	}
	o = A
au:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 13) != 0 {
		goto av
	}
aw:
	eT = m.G1
	if eT == 0 {
		goto ax
	}
	aD = B
ay:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 14) != 0 {
		goto az
	}
aA:
	ft = m.G1
	if ft == 0 {
		goto aB
	}
	D = aD
aC:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 15) != 0 {
		goto aD
	}
	E = o
aE:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 16) != 0 {
		goto aF
	}
aG:
	fA = m.G1
	if fA == 0 {
		goto aH
	}
	F = D
aI:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 17) != 0 {
		goto aJ
	}
	G = E
aK:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 18) != 0 {
		goto aL
	}
aM:
	fH = m.G1
	if fH == 0 {
		goto aN
	}
	H = F
aO:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(c == 19) != 0 {
		goto aP
	}
	I = G
aQ:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 20) != 0 {
		goto aR
	}
aS:
	fO = m.G1
	if fO == 0 {
		goto aT
	}
	J = H
aU:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 21) != 0 {
		goto aV
	}
	K = I
aW:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 22) != 0 {
		goto aX
	}
aY:
	fV = m.G1
	if fV == 0 {
		goto aZ
	}
	L = J
a0:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 23) != 0 {
		goto a1
	}
	N = K
a2:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(c == 24) != 0 {
		goto a3
	}
a4:
	f2 = m.G1
	if f2 == 0 {
		goto a5
	}
	O = L
a6:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 25) != 0 {
		goto a7
	}
	P = N
a8:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 26) != 0 {
		goto a9
	}
ba:
	f9 = m.G1
	if f9 == 0 {
		goto bb
	}
	Q = O
bc:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 27) != 0 {
		goto bd
	}
	R = P
be:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 28) != 0 {
		goto bf
	}
bg:
	gg = m.G1
	if gg == 0 {
		goto bh
	}
	S = Q
bi:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(c == 29) != 0 {
		goto bj
	}
	T = R
bk:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(c == 30) != 0 {
		goto bl
	}
bm:
	gn = m.G1
	if gn == 0 {
		goto bn
	}
	U = S
bo:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 31) != 0 {
		goto bp
	}
	V = T
bq:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 32) != 0 {
		goto br
	}
bs:
	gv = m.G1
	if gv == 0 {
		goto bt
	}
	W = U
bu:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(c == 33) != 0 {
		goto bv
	}
	X = V
bw:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(c == 34) != 0 {
		goto bx
	}
by:
	gC = m.G1
	if gC == 0 {
		goto bz
	}
	Y = W
bA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 35) != 0 {
		goto bB
	}
	Z = X
bC:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(c == 36) != 0 {
		goto bD
	}
bE:
	gJ = m.G1
	if gJ == 0 {
		goto bF
	}
	aa = Y
bG:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 37) != 0 {
		goto bH
	}
	ab = Z
bI:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(c == 38) != 0 {
		goto bJ
	}
bK:
	gQ = m.G1
	if gQ == 0 {
		goto bL
	}
	ac = aa
bM:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(c == 39) != 0 {
		goto bN
	}
	ad = ab
bO:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 40) != 0 {
		goto bP
	}
bQ:
	gX = m.G1
	if gX == 0 {
		goto bR
	}
	ae = ac
bS:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(c == 41) != 0 {
		goto bT
	}
	af = ad
bU:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 42) != 0 {
		goto bV
	}
bW:
	g4 = m.G1
	if g4 == 0 {
		goto bX
	}
	ag = ae
bY:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(c == 43) != 0 {
		goto bZ
	}
	ah = af
b0:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 44) != 0 {
		goto b1
	}
b2:
	hb = m.G1
	if hb == 0 {
		goto b3
	}
	ai = ag
b4:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 45) != 0 {
		goto b5
	}
	aj = ah
b6:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 46) != 0 {
		goto b7
	}
b8:
	hi = m.G1
	if hi == 0 {
		goto b9
	}
	ak = ai
ca:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(c == 47) != 0 {
		goto cb
	}
	al = aj
cc:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(c == 48) != 0 {
		goto cd
	}
ce:
	hp = m.G1
	if hp == 0 {
		goto cf
	}
	am = ak
cg:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(c == 49) != 0 {
		goto ch
	}
	p = al
ci:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(c == 50) != 0 {
		goto cj
	}
ck:
	hw = m.G1
	if hw == 0 {
		goto cl
	}
	aH = am
cm:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(c == 51) != 0 {
		goto cn
	}
co:
	h6 = m.G1
	if h6 == 0 {
		goto cp
	}
	ao = aH
cq:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(c == 52) != 0 {
		goto cr
	}
	ap = p
cs:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(c == 53) != 0 {
		goto ct
	}
cu:
	id = m.G1
	if id == 0 {
		goto cv
	}
	aq = ao
cw:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(c == 54) != 0 {
		goto cx
	}
	ar = ap
cy:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(c == 55) != 0 {
		goto cz
	}
cA:
	il = m.G1
	if il == 0 {
		goto cB
	}
	as = aq
cC:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 56) != 0 {
		goto cD
	}
	at = ar
cE:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(c == 57) != 0 {
		goto cF
	}
cG:
	is = m.G1
	if is == 0 {
		goto cH
	}
	au = as
cI:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(c == 58) != 0 {
		goto cJ
	}
	q = at
cK:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(c == 59) != 0 {
		goto cL
	}
cM:
	iz = m.G1
	if iz == 0 {
		goto cN
	}
	aL = au
cO:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(c == 60) != 0 {
		goto cP
	}
cQ:
	i9 = m.G1
	if i9 == 0 {
		goto cR
	}
	aw = aL
cS:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(c == 61) != 0 {
		goto cT
	}
	k = q
cU:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(c == 62) != 0 {
		goto cV
	}
cW:
	jg = m.G1
	if jg == 0 {
		goto cX
	}
	aP = aw
cY:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(c == 63) != 0 {
		goto cZ
	}
c0:
	jO = m.G1
	if jO == 0 {
		goto c1
	}
	aT = aP
c2:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(c == 64) != 0 {
		goto c3
	}
c4:
	km = m.G1
	if km == 0 {
		goto c5
	}
	aX = aT
c6:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 65) != 0 {
		goto c7
	}
	bK = k
c8:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 66) != 0 {
		goto c9
	}
g:
	m.StepsLeft = b
	return
r:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	j = cG
	bM = cI
	l = cH
	goto s
a:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = g
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = d
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = f
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 12
	m.StepsLeft = b
	return
t:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	c = cP
	goto u
v:
	cR = *(*int32)(unsafe.Add(a, _consts[14]))
	r = cR
	goto w
x:
	bN = cS
	goto y
z:
	cT = m.G1
	bO = 0
	if base.B2i32(cT == bO)|base.B2i32(c == bO) != 0 {
		goto da
	}
	a0 = r
db:
	cW = m.G1
	if cW == 0 {
		goto dc
	}
dd:
	a1 = a0
	goto A
da:
	m.StepsLeft = b - 1
	cU = Fn9884(m, 25244763, 10)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		d = j
		e = r
		f = l
		g = 0
		goto a
	}
	a0 = cU
	goto db
dc:
	*(*int32)(unsafe.Add(a, _consts[14])) = a0
	goto dd
B:
	*(*int32)(unsafe.Add(a, _consts[15])) = a1
	cY = *(*int32)(unsafe.Add(a, _consts[16]))
	s = cY
	goto C
D:
	bP = cZ
	goto E
F:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 1) != 0 {
		goto de
	}
	a2 = s
df:
	c3 = m.G1
	if c3 == 0 {
		goto dg
	}
dh:
	a3 = a2
	goto G
de:
	m.StepsLeft = b - 1
	c1 = Fn9884(m, 25258045, 5)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	c2 = m.G1
	if c2 == bQ {
		d = j
		e = s
		f = l
		g = bQ
		goto a
	}
	a2 = c1
	goto df
dg:
	*(*int32)(unsafe.Add(a, _consts[16])) = a2
	goto dh
H:
	*(*int32)(unsafe.Add(a, _consts[17])) = a3
	c5 = *(*int32)(unsafe.Add(a, _consts[18]))
	t = c5
	goto I
J:
	bR = c6
	goto K
L:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(c == 2) != 0 {
		goto di
	}
	a4 = t
dj:
	da = m.G1
	if da == 0 {
		goto dk
	}
dl:
	a5 = a4
	goto M
di:
	m.StepsLeft = b - 1
	c8 = Fn9884(m, 25275139, 18)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		d = j
		e = t
		f = l
		g = 2
		goto a
	}
	a4 = c8
	goto dj
dk:
	*(*int32)(unsafe.Add(a, _consts[18])) = a4
	goto dl
N:
	m.StepsLeft = b - 1
	bS = Fn9892(m, a5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[19])) = bS
	a6 = bS
	goto O
P:
	m.StepsLeft = b - 1
	dd = Fn9884(m, 25217690, 6)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		d = j
		e = a6
		f = l
		g = 3
		goto a
	}
	ax = dd
	goto Q
R:
	dg = *(*int32)(unsafe.Add(a, _consts[20]))
	h = dg
	goto S
T:
	di = m.G1
	if di == 2 {
		goto dm
	}
	a8 = j
	a9 = ax
	ay = h
dn:
	dq = m.G1
	if dq == 2 {
		goto do
	}
	ba = 0
dp:
	dx = m.G1
	bT = 0
	if base.B2i32(dx == bT)|base.B2i32(ba == bT) != 0 {
		goto dq
	}
	az = ay
dr:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ba == 1) != 0 {
		goto ds
	}
dt:
	dC = m.G1
	if dC == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		d = j
		e = ax
		f = h
		g = 4
		goto a
	}
	n = bX
	goto U
dm:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(a7)))
	do = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = dn
	a9 = do
	ay = dp
	goto dn
i:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bW
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bV
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	bX = 0
	goto h
do:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ba = dw
	goto dp
dq:
	m.StepsLeft = b - 1
	dy = Fn4334(m, a8, a9, ay)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bV = ay
		bW = 0
		goto i
	}
	az = dy
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn11009(m, az)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dB = m.G1
	if dB == bU {
		bV = az
		bW = bU
		goto i
	}
	goto dt
du:
	bX = az
	goto h
V:
	*(*int32)(unsafe.Add(a, _consts[21])) = n
	goto W
X:
	bY = 0
	dP = m.G1
	if dP == 2 {
		goto dv
	}
	i = n
	aA = 1213
dw:
	dW = m.G1
	if dW == 2 {
		goto dx
	}
	aB = bY
dy:
	d3 = m.G1
	if d3 != 0 {
		goto dz
	}
	b0 = base.B2i32(i == 0)
dA:
	d4 = m.G1
	if d4 == 0 {
		goto dB
	}
dC:
	d6 = m.G1
	b5 = 0
	if base.B2i32(d6 == b5)|base.B2i32(aB == b5) != 0 {
		goto dD
	}
dE:
	d8 = m.G1
	if d8 == 0 {
		goto j
	}
b:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aB == 1) != 0 {
		goto dF
	}
dG:
	eb = m.G1
	if eb == 0 {
		goto dH
	}
dI:
	ec = m.G1
	if ec == 0 {
		goto dJ
	}
	bc = i
dK:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aB == 2) != 0 {
		goto dL
	}
dM:
	eg = m.G1
	if eg == 0 {
		goto dN
	}
j:
	eq = m.G1
	if eq == 1 {
		d = j
		e = n
		f = h
		g = 5
		goto a
	}
	goto Y
dv:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dV = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i = dU
	aA = dV
	goto dw
c:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = be
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = bd
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aA
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	goto j
dx:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aB = d2
	goto dy
dz:
	b0 = bY
	goto dA
dB:
	if b0 != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1&31 != 2 {
		goto b
	}
	b2 = 8194
	if b1&b2 == b2 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(i+68))) = aA
	d5 = *(*int32)(unsafe.Add(a, uint32(i)))
	u = d5
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = u | 131072
	if u != b3 {
		goto dP
	}
dQ:
	goto dC
dP:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == aC {
		goto dR
	}
	b4 = aC
dS:
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if aC != u {
		u = aC
		goto dO
	}
	goto dQ
dR:
	b4 = b3
	goto dS
dD:
	m.StepsLeft = b - 1
	Fn4303(m, i, 4952, aA)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bd = i
		be = 0
		goto c
	}
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn4982(m, i, 2)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ea = m.G1
	if ea == b6 {
		bd = i
		be = b6
		goto c
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	ed = *(*int32)(unsafe.Add(a, _consts[22]))
	bc = ed
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn4979(m, bc, 25192651, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bd = bc
		be = 2
		goto c
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	es = *(*int32)(unsafe.Add(a, _consts[21]))
	v = es
	goto aa
ab:
	m.StepsLeft = b - 1
	eu = Fn9884(m, 25254808, 10)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		d = v
		e = n
		f = h
		g = 6
		goto a
	}
	w = eu
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4381(m, v, w, 1214, -1)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		d = v
		e = w
		f = h
		g = 7
		goto a
	}
	goto ae
af:
	ez = *(*int32)(unsafe.Add(a, _consts[21]))
	x = ez
	goto ag
ah:
	m.StepsLeft = b - 1
	eB = Fn9884(m, 25329705, 19)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		d = x
		e = w
		f = h
		g = 8
		goto a
	}
	y = eB
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4381(m, x, y, 1215, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		d = x
		e = y
		f = h
		g = 9
		goto a
	}
	goto ak
al:
	eG = *(*int32)(unsafe.Add(a, _consts[21]))
	z = eG
	goto am
an:
	m.StepsLeft = b - 1
	eI = Fn9884(m, 25218701, 6)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		d = z
		e = y
		f = h
		g = 10
		goto a
	}
	A = eI
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4381(m, z, A, 1216, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		d = z
		e = A
		f = h
		g = 11
		goto a
	}
	goto aq
ar:
	eN = *(*int32)(unsafe.Add(a, _consts[21]))
	B = eN
	goto as
at:
	m.StepsLeft = b - 1
	eP = Fn9884(m, 25258045, 5)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		d = B
		e = A
		f = h
		g = 12
		goto a
	}
	o = eP
	goto au
av:
	b8 = 1
	m.StepsLeft = b - 1
	Fn4381(m, B, o, 1217, b8)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == b8 {
		d = B
		e = o
		f = h
		g = 13
		goto a
	}
	goto aw
ax:
	eU = *(*int32)(unsafe.Add(a, _consts[21]))
	aD = eU
	goto ay
az:
	eW = m.G1
	if eW == 2 {
		goto dT
	}
	bg = aD
	aE = 25244789
	C = 25258045
dU:
	e4 = m.G1
	if e4 == 2 {
		goto dV
	}
	aF = 0
dW:
	fb = m.G1
	b9 = 0
	if base.B2i32(fb == b9)|base.B2i32(aF == b9) != 0 {
		goto dX
	}
	aG = aE
dY:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(aF == 1) != 0 {
		goto dZ
	}
	bh = C
d0:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aF == 2) != 0 {
		goto d1
	}
k:
	fs = m.G1
	if fs == 1 {
		d = aD
		e = o
		f = h
		g = 14
		goto a
	}
	goto aA
dT:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = e1
	aE = e2
	C = e3
	goto dU
d:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bk
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bg
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bj
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	goto k
dV:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	aF = fa
	goto dW
dX:
	m.StepsLeft = b - 1
	fc = Fn9885(m, aE)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bi = aE
		bj = C
		bk = 0
		goto d
	}
	aG = fc
	goto dY
dZ:
	m.StepsLeft = b - 1
	ff = Fn9885(m, C)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fg = m.G1
	if fg == ca {
		bi = aG
		bj = C
		bk = ca
		goto d
	}
	bh = ff
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn10915(m, bg, aG, bh)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		bi = aG
		bj = bh
		bk = 2
		goto d
	}
	goto k
aB:
	fu = *(*int32)(unsafe.Add(a, _consts[21]))
	D = fu
	goto aC
aD:
	m.StepsLeft = b - 1
	fw = Fn9884(m, 25239464, 9)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		d = D
		e = o
		f = h
		g = 15
		goto a
	}
	E = fw
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4381(m, D, E, 1218, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = D
		e = E
		f = h
		g = 16
		goto a
	}
	goto aG
aH:
	fB = *(*int32)(unsafe.Add(a, _consts[21]))
	F = fB
	goto aI
aJ:
	m.StepsLeft = b - 1
	fD = Fn9884(m, 25255966, 10)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		d = F
		e = E
		f = h
		g = 17
		goto a
	}
	G = fD
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4381(m, F, G, 1219, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		d = F
		e = G
		f = h
		g = 18
		goto a
	}
	goto aM
aN:
	fI = *(*int32)(unsafe.Add(a, _consts[21]))
	H = fI
	goto aO
aP:
	m.StepsLeft = b - 1
	fK = Fn9884(m, 25262350, 11)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = H
		e = G
		f = h
		g = 19
		goto a
	}
	I = fK
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4381(m, H, I, 1220, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		d = H
		e = I
		f = h
		g = 20
		goto a
	}
	goto aS
aT:
	fP = *(*int32)(unsafe.Add(a, _consts[21]))
	J = fP
	goto aU
aV:
	m.StepsLeft = b - 1
	fR = Fn9884(m, 25187628, 11)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = J
		e = I
		f = h
		g = 21
		goto a
	}
	K = fR
	goto aW
aX:
	cb = 1
	m.StepsLeft = b - 1
	Fn4381(m, J, K, 1221, cb)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cb {
		d = J
		e = K
		f = h
		g = 22
		goto a
	}
	goto aY
aZ:
	fW = *(*int32)(unsafe.Add(a, _consts[21]))
	L = fW
	goto a0
a1:
	m.StepsLeft = b - 1
	fY = Fn9884(m, 25249036, 12)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		d = L
		e = K
		f = h
		g = 23
		goto a
	}
	N = fY
	goto a2
a3:
	cc = 1
	m.StepsLeft = b - 1
	Fn4381(m, L, N, 1222, cc)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == cc {
		d = L
		e = N
		f = h
		g = 24
		goto a
	}
	goto a4
a5:
	f3 = *(*int32)(unsafe.Add(a, _consts[21]))
	O = f3
	goto a6
a7:
	m.StepsLeft = b - 1
	f5 = Fn9884(m, 25234411, 9)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		d = O
		e = N
		f = h
		g = 25
		goto a
	}
	P = f5
	goto a8
a9:
	cd = 1
	m.StepsLeft = b - 1
	Fn4381(m, O, P, 1223, cd)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == cd {
		d = O
		e = P
		f = h
		g = 26
		goto a
	}
	goto ba
bb:
	ga = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = ga
	goto bc
bd:
	m.StepsLeft = b - 1
	gc = Fn9884(m, 25169794, 11)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		d = Q
		e = P
		f = h
		g = 27
		goto a
	}
	R = gc
	goto be
bf:
	ce = 1
	m.StepsLeft = b - 1
	Fn4381(m, Q, R, 1224, ce)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == ce {
		d = Q
		e = R
		f = h
		g = 28
		goto a
	}
	goto bg
bh:
	gh = *(*int32)(unsafe.Add(a, _consts[21]))
	S = gh
	goto bi
bj:
	m.StepsLeft = b - 1
	gj = Fn9884(m, 25246742, 10)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		d = S
		e = R
		f = h
		g = 29
		goto a
	}
	T = gj
	goto bk
bl:
	cf = 1
	m.StepsLeft = b - 1
	Fn4381(m, S, T, 1225, cf)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == cf {
		d = S
		e = T
		f = h
		g = 30
		goto a
	}
	goto bm
bn:
	gp = *(*int32)(unsafe.Add(a, _consts[21]))
	U = gp
	goto bo
bp:
	m.StepsLeft = b - 1
	gr = Fn9884(m, 25238433, 12)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		d = U
		e = T
		f = h
		g = 31
		goto a
	}
	V = gr
	goto bq
br:
	cg = 1
	m.StepsLeft = b - 1
	Fn4381(m, U, V, 1226, cg)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cg {
		d = U
		e = V
		f = h
		g = 32
		goto a
	}
	goto bs
bt:
	gw = *(*int32)(unsafe.Add(a, _consts[21]))
	W = gw
	goto bu
bv:
	m.StepsLeft = b - 1
	gy = Fn9884(m, 25178057, 9)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		d = W
		e = V
		f = h
		g = 33
		goto a
	}
	X = gy
	goto bw
bx:
	ch = 1
	m.StepsLeft = b - 1
	Fn4381(m, W, X, 1227, ch)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == ch {
		d = W
		e = X
		f = h
		g = 34
		goto a
	}
	goto by
bz:
	gD = *(*int32)(unsafe.Add(a, _consts[21]))
	Y = gD
	goto bA
bB:
	m.StepsLeft = b - 1
	gF = Fn9884(m, 25233469, 15)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		d = Y
		e = X
		f = h
		g = 35
		goto a
	}
	Z = gF
	goto bC
bD:
	ci = 1
	m.StepsLeft = b - 1
	Fn4381(m, Y, Z, 1228, ci)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == ci {
		d = Y
		e = Z
		f = h
		g = 36
		goto a
	}
	goto bE
bF:
	gK = *(*int32)(unsafe.Add(a, _consts[21]))
	aa = gK
	goto bG
bH:
	m.StepsLeft = b - 1
	gM = Fn9884(m, 25218975, 18)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		d = aa
		e = Z
		f = h
		g = 37
		goto a
	}
	ab = gM
	goto bI
bJ:
	cj = 1
	m.StepsLeft = b - 1
	Fn4381(m, aa, ab, 1229, cj)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == cj {
		d = aa
		e = ab
		f = h
		g = 38
		goto a
	}
	goto bK
bL:
	gR = *(*int32)(unsafe.Add(a, _consts[21]))
	ac = gR
	goto bM
bN:
	m.StepsLeft = b - 1
	gT = Fn9884(m, 25219012, 16)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		d = ac
		e = ab
		f = h
		g = 39
		goto a
	}
	ad = gT
	goto bO
bP:
	ck = 1
	m.StepsLeft = b - 1
	Fn4381(m, ac, ad, 1230, ck)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == ck {
		d = ac
		e = ad
		f = h
		g = 40
		goto a
	}
	goto bQ
bR:
	gY = *(*int32)(unsafe.Add(a, _consts[21]))
	ae = gY
	goto bS
bT:
	m.StepsLeft = b - 1
	g0 = Fn9884(m, 25219045, 16)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		d = ae
		e = ad
		f = h
		g = 41
		goto a
	}
	af = g0
	goto bU
bV:
	cl = 1
	m.StepsLeft = b - 1
	Fn4381(m, ae, af, 1231, cl)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == cl {
		d = ae
		e = af
		f = h
		g = 42
		goto a
	}
	goto bW
bX:
	g5 = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = g5
	goto bY
bZ:
	m.StepsLeft = b - 1
	g7 = Fn9884(m, 25174301, 9)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		d = ag
		e = af
		f = h
		g = 43
		goto a
	}
	ah = g7
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4381(m, ag, ah, 1232, 2)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		d = ag
		e = ah
		f = h
		g = 44
		goto a
	}
	goto b2
b3:
	hc = *(*int32)(unsafe.Add(a, _consts[21]))
	ai = hc
	goto b4
b5:
	m.StepsLeft = b - 1
	he = Fn9884(m, 25338790, 13)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		d = ai
		e = ah
		f = h
		g = 45
		goto a
	}
	aj = he
	goto b6
b7:
	cm = 1
	m.StepsLeft = b - 1
	Fn4381(m, ai, aj, 1233, cm)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == cm {
		d = ai
		e = aj
		f = h
		g = 46
		goto a
	}
	goto b8
b9:
	hj = *(*int32)(unsafe.Add(a, _consts[21]))
	ak = hj
	goto ca
cb:
	m.StepsLeft = b - 1
	hl = Fn9884(m, 25246477, 5)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		d = ak
		e = aj
		f = h
		g = 47
		goto a
	}
	al = hl
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4381(m, ak, al, 1234, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		d = ak
		e = al
		f = h
		g = 48
		goto a
	}
	goto ce
cf:
	hq = *(*int32)(unsafe.Add(a, _consts[21]))
	am = hq
	goto cg
ch:
	m.StepsLeft = b - 1
	hs = Fn9884(m, 25184415, 5)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		d = am
		e = al
		f = h
		g = 49
		goto a
	}
	p = hs
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4381(m, am, p, 1235, 0)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		d = am
		e = p
		f = h
		g = 50
		goto a
	}
	goto ck
cl:
	hx = *(*int32)(unsafe.Add(a, _consts[21]))
	aH = hx
	goto cm
cn:
	hz = m.G1
	if hz == 2 {
		goto d2
	}
	bn = aH
	aI = 25220894
	an = 25184415
d3:
	hH = m.G1
	if hH == 2 {
		goto d4
	}
	aJ = 0
d5:
	hO = m.G1
	cn = 0
	if base.B2i32(hO == cn)|base.B2i32(aJ == cn) != 0 {
		goto d6
	}
	aK = aI
d7:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(aJ == 1) != 0 {
		goto d8
	}
	bo = an
d9:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(aJ == 2) != 0 {
		goto ea
	}
l:
	h5 = m.G1
	if h5 == 1 {
		d = aH
		e = p
		f = h
		g = 51
		goto a
	}
	goto co
d2:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	hF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = hE
	aI = hF
	an = hG
	goto d3
e:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = br
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bn
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 12
	goto l
d4:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	aJ = hN
	goto d5
d6:
	m.StepsLeft = b - 1
	hP = Fn9885(m, aI)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		bp = aI
		bq = an
		br = 0
		goto e
	}
	aK = hP
	goto d7
d8:
	m.StepsLeft = b - 1
	hS = Fn9885(m, an)
	a = m.M
	b = m.StepsLeft
	co = 1
	hT = m.G1
	if hT == co {
		bp = aK
		bq = an
		br = co
		goto e
	}
	bo = hS
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn10915(m, bn, aK, bo)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		bp = aK
		bq = bo
		br = 2
		goto e
	}
	goto l
cp:
	h7 = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = h7
	goto cq
cr:
	m.StepsLeft = b - 1
	h9 = Fn9884(m, 25254259, 4)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		d = ao
		e = p
		f = h
		g = 52
		goto a
	}
	ap = h9
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn4381(m, ao, ap, 1236, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		d = ao
		e = ap
		f = h
		g = 53
		goto a
	}
	goto cu
cv:
	ie = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = ie
	goto cw
cx:
	m.StepsLeft = b - 1
	ih = Fn9884(m, 25327826, 6)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		d = aq
		e = ap
		f = h
		g = 54
		goto a
	}
	ar = ih
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn4381(m, aq, ar, 1237, 0)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		d = aq
		e = ar
		f = h
		g = 55
		goto a
	}
	goto cA
cB:
	im = *(*int32)(unsafe.Add(a, _consts[21]))
	as = im
	goto cC
cD:
	m.StepsLeft = b - 1
	io = Fn9884(m, 25224272, 8)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		d = as
		e = ar
		f = h
		g = 56
		goto a
	}
	at = io
	goto cE
cF:
	cp = 1
	m.StepsLeft = b - 1
	Fn4381(m, as, at, 1238, cp)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == cp {
		d = as
		e = at
		f = h
		g = 57
		goto a
	}
	goto cG
cH:
	it = *(*int32)(unsafe.Add(a, _consts[21]))
	au = it
	goto cI
cJ:
	m.StepsLeft = b - 1
	iv = Fn9884(m, 25209189, 6)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		d = au
		e = at
		f = h
		g = 58
		goto a
	}
	q = iv
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn4381(m, au, q, 1239, 0)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		d = au
		e = q
		f = h
		g = 59
		goto a
	}
	goto cM
cN:
	iA = *(*int32)(unsafe.Add(a, _consts[21]))
	aL = iA
	goto cO
cP:
	iC = m.G1
	if iC == 2 {
		goto eb
	}
	bu = aL
	aM = 25200053
	av = 25209189
ec:
	iK = m.G1
	if iK == 2 {
		goto ed
	}
	aN = 0
ee:
	iR = m.G1
	cq = 0
	if base.B2i32(iR == cq)|base.B2i32(aN == cq) != 0 {
		goto ef
	}
	aO = aM
eg:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(aN == 1) != 0 {
		goto eh
	}
	bv = av
ei:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(aN == 2) != 0 {
		goto ej
	}
m:
	i8 = m.G1
	if i8 == 1 {
		d = aL
		e = q
		f = h
		g = 60
		goto a
	}
	goto cQ
eb:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 12
	iG = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(bt)))
	iI = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = iH
	aM = iI
	av = iJ
	goto ec
f:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = by
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bu
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 12
	goto m
ed:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	aN = iQ
	goto ee
ef:
	m.StepsLeft = b - 1
	iS = Fn9885(m, aM)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		bw = aM
		bx = av
		by = 0
		goto f
	}
	aO = iS
	goto eg
eh:
	m.StepsLeft = b - 1
	iV = Fn9885(m, av)
	a = m.M
	b = m.StepsLeft
	cr = 1
	iW = m.G1
	if iW == cr {
		bw = aO
		bx = av
		by = cr
		goto f
	}
	bv = iV
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn10915(m, bu, aO, bv)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		bw = aO
		bx = bv
		by = 2
		goto f
	}
	goto m
cR:
	ja = *(*int32)(unsafe.Add(a, _consts[21]))
	aw = ja
	goto cS
cT:
	m.StepsLeft = b - 1
	jc = Fn9884(m, 25300500, 4)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		d = aw
		e = q
		f = h
		g = 61
		goto a
	}
	k = jc
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn4381(m, aw, k, 1240, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		d = aw
		e = k
		f = h
		g = 62
		goto a
	}
	goto cW
cX:
	jh = *(*int32)(unsafe.Add(a, _consts[21]))
	aP = jh
	goto cY
cZ:
	cs = 0
	jj = m.G1
	if jj == 2 {
		goto ek
	}
	bA = aP
	aR = 25241193
	bB = 1241
	bC = cs
el:
	js = m.G1
	if js == 2 {
		goto em
	}
	bD = cs
en:
	jz = m.G1
	ct = 0
	if base.B2i32(jz == ct)|base.B2i32(bD == ct) != 0 {
		goto eo
	}
	bE = aR
ep:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(bD == 1) != 0 {
		goto eq
	}
n:
	jN = m.G1
	if jN == 1 {
		d = aP
		e = k
		f = h
		g = 63
		goto a
	}
	goto c0
ek:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 16
	jn = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bA = jo
	aR = jp
	bB = jq
	bC = jr
	goto el
o:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = cw
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bC
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 16
	goto n
em:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bD = jy
	goto en
eo:
	m.StepsLeft = b - 1
	jA = Fn9885(m, aR)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		cv = aR
		cw = 0
		goto o
	}
	bE = jA
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn10852(m, bA, bE, bB, bC, 2)
	a = m.M
	b = m.StepsLeft
	cu = 1
	jD = m.G1
	if jD == cu {
		cv = bE
		cw = cu
		goto o
	}
	goto n
c1:
	jP = *(*int32)(unsafe.Add(a, _consts[21]))
	aT = jP
	goto c2
c3:
	jR = m.G1
	if jR == 2 {
		goto er
	}
	bF = aT
	aV = 25241271
	bG = 1242
	bH = 3
es:
	j0 = m.G1
	if j0 == 2 {
		goto et
	}
	bI = 0
eu:
	j7 = m.G1
	cx = 0
	if base.B2i32(j7 == cx)|base.B2i32(bI == cx) != 0 {
		goto ev
	}
	bJ = aV
ew:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(bI == 1) != 0 {
		goto ex
	}
p:
	kl = m.G1
	if kl == 1 {
		d = aT
		e = k
		f = h
		g = 64
		goto a
	}
	goto c4
er:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 16
	jV = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(aU)))
	jX = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bF = jW
	aV = jX
	bG = jY
	bH = jZ
	goto es
q:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = cA
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bF
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bH
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 16
	goto p
et:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	bI = j6
	goto eu
ev:
	m.StepsLeft = b - 1
	j8 = Fn9885(m, aV)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		cz = aV
		cA = 0
		goto q
	}
	bJ = j8
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn10852(m, bF, bJ, bG, bH, 2)
	a = m.M
	b = m.StepsLeft
	cy = 1
	kb = m.G1
	if kb == cy {
		cz = bJ
		cA = cy
		goto q
	}
	goto p
c5:
	kn = *(*int32)(unsafe.Add(a, _consts[21]))
	aX = kn
	goto c6
c7:
	m.StepsLeft = b - 1
	kp = Fn9884(m, 25244774, 9)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		d = aX
		e = k
		f = h
		g = 65
		goto a
	}
	bK = kp
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn4381(m, aX, bK, 1243, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = aX
		e = bK
		f = h
		g = 66
		goto a
	}
	goto g
	goto g
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, is, it, iu, iv, iw, E, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, cw, bI, cx, cy, cz, fM, fN int32
	var cA, cB, fO, cC, cD, cE, eg, cF, cG, cH, cI, iP, iQ, iR, iS, iT int32
	var iU, iV, cJ, iW, fP, eh, ei, ah, iX, ej, b4, cK, dj, dk, dl, cL int32
	var cM, dm, dn, iY, fQ, iZ, i0, i1, fR, i2, i3, bJ, ek, fS, el, i4 int32
	var fT, i5, do, i6, fU, i7, i8, i9, ja, fV, jb, fW, c, fX, b5, A int32
	var B, bK, em, b6, C, en, d, b7, b8, b9, ca, cb, cc, cd, ce, jc int32
	var fY, cN, cf, jd, je, jf, cO, jg, fZ, dp, eo, jh, dq, f0, f1, f2 int32
	var f3, aB, Z, e, ep, aC, eq, ar, ai, be, as, aj, ak, al, am, ji int32
	var jj, jk, I, jl, dr, jm, cP, jn, ds, jo, f4, f5, jp, er, f6, es int32
	var cQ, aD, jq, jr, js, bf, jt, ju, dt, jv, f7, f8, cR, cS, et, jw int32
	var f9, jx, jy, eu, jz, ga, du, gb, gc, gd, ge, gf, ev, ew, jA, gg int32
	var gh, gi, ex, an, ey, J, jB, dv, aa, jC, gj, gk, gl, gm, gn, at int32
	var ay, ab, bg, ez, eA, ac, cg, ch, ci, jD, jE, jF, cj, jG, cT, jH int32
	var gp, dw, eB, jI, gq, gr, gs, gt, eC, dx, jJ, jK, jL, gu, gv, eD int32
	var jM, gw, jN, jO, gx, ao, ap, au, jP, dy, gy, gz, eE, eF, jQ, eG int32
	var jR, jS, jT, jU, jV, gA, jW, jX, ad, dz, jY, jZ, j0, j1, j2, j3 int32
	var j4, gB, j5, j6, dA, gC, j7, j8, gD, dB, j9, gE, ka, eH, eI, eJ int32
	var kb, gF, kc, kd, gG, ke, kf, kg, kh, ki, kj, kk, kl, gH, km, kn int32
	var ko, eK, kp, gI, gJ, az, kq, cU, dC, gK, gL, kr, ks, eL, kt, dD int32
	var gM, dE, eM, cV, cW, ku, kv, kw, gN, dF, kx, cX, ky, gO, eN, cY int32
	var cZ, c0, dG, c1, c2, c3, c4, kz, gP, gQ, dH, gR, gS, gT, gU, gV int32
	var kA, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, eO, kB, g7, g8 int32
	var g9, aE, eP, eQ, aF, ck, bh, bi, aG, aH, bj, bk, bl, bm, kC, dI int32
	var kD, kE, kF, dJ, kG, eR, ha, kH, c5, bn, cl, kI, hb, kJ, kK, kL int32
	var hc, c6, kM, kN, kO, hd, dK, kP, kQ, kR, dL, dM, dN, eS, dO, cm int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, kS, he, hf, dX, N, aI, ae, D int32
	var c7, O, P, Q, R, S, T, U, V, kT, kU, c8, kV, kW, kX, kY int32
	var hg, av, kZ, k0, k1, k2, hh, hi, cn, k3, k4, k5, k6, k7, hj, k8 int32
	var hk, k9, c9, bL, la, hl, lb, lc, ld, le, lf, dY, lg, lh, dZ, li int32
	var lj, lk, eT, ll, lm, hm, ln, lo, hn, ho, hp, hq, d0, lp, lq, da int32
	var lr, ls, lt, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, lu, lv, hF, hG, co, bM, bN, bO, bP, aJ, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, lw, hH, hI, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var d1, e4, e5, e6, e7, e8, e9, fa, fb, lx, ly, hJ, fc, hK, fd, fe int32
	var ff, db, fg, hL, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, lz int32
	var d2, hM, hN, hO, aK, cp, aL, aM, aN, aq, aO, aw, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, lA, lB, dc, lC, hP, lD, lE, lF, hQ int32
	var fs, lG, lH, lI, hR, hS, H, hT, bo, bp, bq, br, bs, G, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, lJ, lK, lL, hU, lM, hV, lN int32
	var dd, lO, hW, lP, lQ, lR, lS, lT, d3, lU, lV, d4, lW, lX, lY, ft int32
	var lZ, l5, l6, l7, l8, hX, hY, hZ, fu, l9, ma, d5, mb, mc, W, bY int32
	var bE, a0, K, bZ, a1, a2, a3, ax, X, a4, a5, aA, a6, a7, a8, a9 int32
	var ba, md, h0, h1, h2, fv, me, fw, mf, mg, mh, mi, mj, h3, mk, ml int32
	var af, d6, mm, mn, mo, mp, mq, mr, ms, h4, mt, mu, d7, h5, mv, mw int32
	var h6, d8, mx, h7, my, fx, fy, fz, mz, h8, mA, mB, h9, mC, mD, mE int32
	var mF, mG, mH, mI, mJ, ia, mK, mL, mM, fA, mN, bb, mO, fB, mP, mQ int32
	var fC, mR, mS, mT, ag, mU, d9, mV, mW, ea, mX, eb, mY, ib, ec, mZ int32
	var fD, cq, ic, id, ie, ig, fE, ih, ii, ij, fF, ik, il, m0, de, im int32
	var in, cr, m1, m2, m3, cs, m4, fG, fH, m5, io, ed, m6, m7, m8, ee int32
	var m9, ip, na, ct, cu, nb, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, nc, nd, ne, nf, ng, nh, F int32
	var ni, nj, nk int32
	var nl, df, cv, bF, b0, fI, b1, b2, dg, dh, iq, bG, ef, Y, ir, b3 int64
	var fJ, fK, bc, bH, bd, di, fL, z int64
	_, _, _, _ = lm, ln, l5, l7
	L = 0
	is = m.G1
	if is == 2 {
		goto v
	}
	cw = l0
	bI = l1
	cx = l2
	cy = l3
	cz = l4
	fM = L
	fN = L
	cA = L
	cB = L
	fO = L
	cC = L
	cD = L
	cE = L
	df = 0
	eg = L
	cF = L
	cG = L
	cH = L
	cI = L
w:
	iP = m.G1
	if iP == 2 {
		goto x
	}
	cJ = L
y:
	iW = m.G1
	if iW == 0 {
		goto z
	}
	ei = fN
	ah = fO
A:
	iX = m.G1
	if iX == 0 {
		goto B
	}
	cL = cw
	cM = fM
	dm = ei
	dn = eg
C:
	iY = m.G1
	fQ = 0
	if base.B2i32(iY == fQ)|base.B2i32(cJ == fQ) != 0 {
		goto D
	}
E:
	i0 = m.G1
	if i0 == 0 {
		goto F
	}
G:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(cJ == 1) != 0 {
		goto H
	}
I:
	i3 = m.G1
	if i3 == 0 {
		ct = cM
		cu = ah
		goto b
	}
	bJ = cL
	ek = cM
	fS = dm
	el = dn
J:
	i4 = m.G1
	if i4 == 0 {
		goto K
	}
	do = fS
L:
	i6 = m.G1
	if do != 0 {
		goto M
	}
	fU = 1
N:
	if fU != 0 {
		goto O
	}
P:
	ja = m.G1
	if ja == 0 {
		goto Q
	}
m:
	if bI != 0 {
		goto R
	}
	fV = 25403579
S:
	jb = m.G1
	if jb != 0 {
		goto T
	}
	fW = fV
U:
	c = bJ
	fX = bI
	b5 = cx
	A = cy
	B = cz
	bK = fW
	em = do
	b6 = cA
	C = cJ
	en = cB
	d = ah
	b7 = cC
	b8 = cD
	b9 = cE
	cv = df
	ca = el
	cb = cF
	cc = cG
	cd = cH
	ce = cI
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = m.G1
	if jc == 0 {
		goto W
	}
	cN = fX
	cf = em
X:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(C == 3) != 0 {
		goto Y
	}
	cO = en
Z:
	jg = m.G1
	if jg == 0 {
		goto aa
	}
	dp = cN
	eo = bK
ab:
	jh = m.G1
	if jh == 0 {
		goto ac
	}
	f0 = dp
	f1 = b6
	f2 = b9
	f3 = ca
ad:
	aB = f0
	Z = b5
	e = eo
	ep = cf
	aC = f1
	eq = cO
	ar = b7
	ai = b8
	be = f2
	bF = cv
	as = f3
	aj = cb
	ak = cc
	al = cd
	am = ce
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(C == 4) != 0 {
		goto af
	}
	I = eq
ag:
	jl = m.G1
	if jl != 0 {
		goto ah
	}
	dr = base.B2i32(Z == 0)
ai:
	jm = m.G1
	if jm == 0 {
		goto aj
	}
	cP = dr
ak:
	jn = m.G1
	if jn == 0 {
		goto al
	}
	es = aB
	cQ = cP
	aD = be
	b0 = bF
am:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(C == 5) != 0 {
		goto an
	}
	bf = aC
ao:
	jt = m.G1
	if jt == 0 {
		goto ap
	}
	dt = es
aq:
	jv = m.G1
	if jv == 0 {
		goto ar
	}
	f7 = dt
	f8 = cQ
as:
	cR = f7
	cS = f8
	et = ar
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(C == 6) != 0 {
		goto au
	}
	eu = et
av:
	jz = m.G1
	if jz == 0 {
		goto aw
	}
	gc = cR
	gd = cS
	ge = eu
ax:
	gf = gc
	ev = gd
	ew = ge
ay:
	jA = m.G1
	if jA == 0 {
		goto az
	}
	gh = gf
aA:
	gi = gh
	ex = ev
	an = bf
	ey = ew
	J = aD
	fI = b0
aB:
	jB = m.G1
	if jB == 0 {
		goto aC
	}
	dv = gi
	aa = as
aD:
	jC = m.G1
	if jC == 0 {
		goto aE
	}
	gl = dv
	gm = ex
	gn = aj
aF:
	at = gl
	ay = Z
	ab = gm
	bg = I
	ez = ey
	eA = ai
	b1 = fI
	ac = gn
	cg = ak
	ch = al
	ci = am
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(C == 7) != 0 {
		goto aH
	}
	cj = eA
aI:
	jG = m.G1
	if jG == 0 {
		goto aJ
	}
	cT = ez
aK:
	jH = m.G1
	if jH == 0 {
		goto aL
	}
	dw = cT
	eB = cj
aM:
	jI = m.G1
	if jI == 0 {
		goto aN
	}
	eC = dw
	dx = eB
aO:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(C == 8) != 0 {
		goto aP
	}
aQ:
	jL = m.G1
	if jL != 0 {
		goto aR
	}
	gu = 27710520
aS:
	gv = eC
	eD = gu
aT:
	jM = m.G1
	if jM == 0 {
		goto aU
	}
	gx = gv
	ao = eD
	ap = ch
	au = ci
aV:
	jP = m.G1
	if jP|ap == 0 {
		goto aW
	}
	eE = gx
	eF = cg
aX:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(C == 9) != 0 {
		goto aY
	}
	gI = eF
aZ:
	gJ = eE
	az = gI
a0:
	kq = m.G1
	if kq == 0 {
		goto a1
	}
	dE = at
	eM = ay
	cV = bg
	cW = gJ
	dg = b1
a2:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(C == 10) != 0 {
		goto a3
	}
a4:
	kw = m.G1
	if kw == 0 {
		goto a5
	}
	cY = dE
	cZ = eM
	c0 = cV
	dG = cW
	c1 = ao
	dh = dg
	c2 = az
	c3 = ap
	c4 = au
h:
	kz = m.G1
	if kz == 0 {
		goto a6
	}
	gS = cY
	gT = ab
	gU = dG
	gV = ac
a7:
	kA = m.G1
	if kA != 0 {
		goto a8
	}
	gW = J
a9:
	gX = gS
	gY = cZ
	gZ = gT
	g0 = c0
	g1 = gU
	g2 = c1
	iq = dh
	g3 = gV
	g4 = c2
	g5 = c3
	g6 = c4
	eO = gW
ba:
	kB = m.G1
	if kB == 0 {
		goto bb
	}
	g8 = gX
bc:
	g9 = g8
	aE = gY
	eP = eO
	eQ = gZ
	aF = an
	ck = g0
	bh = g1
	bi = g2
	aG = J
	bG = iq
	aH = aa
	bj = g3
	bk = g4
	bl = g5
	bm = g6
bd:
	kC = m.G1
	if kC != 0 {
		goto be
	}
	dI = 1
bf:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(C == 11) != 0 {
		goto bg
	}
	dJ = eQ
bh:
	kG = m.G1
	if kG == 0 {
		goto bi
	}
	c5 = dI
	bn = eP
	cl = dJ
bj:
	kI = m.G1
	if c5 != 0 {
		goto bk
	}
	hb = 1
bl:
	if hb != 0 {
		goto bm
	}
	c6 = c5
bn:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(C == 13) != 0 {
		goto bo
	}
bp:
	kO = m.G1
	if kO == 0 {
		goto bq
	}
	dK = ck
br:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(C == 14) != 0 {
		goto bs
	}
bt:
	kR = m.G1
	if kR == 0 {
		H = c
		hT = c6
		bo = aE
		bp = A
		bq = B
		br = bn
		bs = cl
		G = aF
		bt = C
		bu = dK
		bv = d
		bw = bh
		bx = bi
		by = aG
		bH = bG
		bz = aH
		bA = bj
		bB = bk
		bC = bl
		bD = bm
		goto bu
	}
	dL = c6
	dM = aE
	dN = bn
	eS = cl
	dO = aF
	cm = dK
	dP = bh
	dQ = bi
	dR = aG
	ef = bG
	dS = aH
	dT = bj
	dU = bk
	dV = bl
	dW = bm
n:
	kS = m.G1
	if kS == 0 {
		goto bv
	}
	hf = eS
bw:
	dX = dL
	N = dM
	aI = dN
	ae = hf
	D = dO
	c7 = cm
	O = dP
	P = dQ
	Q = dR
	Y = ef
	R = dS
	S = dT
	T = dU
	U = dV
	V = dW
i:
	kT = m.G1
	if kT == 0 {
		goto bx
	}
	c8 = dX
by:
	kV = m.G1
	if kV|c8 != 0 {
		goto bz
	}
	av = 0
bA:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(C == 16) != 0 {
		goto bB
	}
bC:
	k1 = m.G1
	if k1 == 0 {
		goto bD
	}
	c9 = c8
	bL = aI
bE:
	la = m.G1
	if c9 != 0 {
		goto bF
	}
	hl = 1
bG:
	if hl != 0 {
		goto bH
	}
bI:
	le = m.G1
	if le == 0 {
		goto bJ
	}
	dY = c9
bK:
	lg = m.G1
	if lg == 0 {
		goto bL
	}
	dZ = dY
bM:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(C == 18) != 0 {
		goto bN
	}
	eT = dZ
bO:
	ll = m.G1
	if ll == 0 {
		goto bP
	}
	ho = eT
	hp = ae
bQ:
	hq = ho
	d0 = hp
bR:
	lp = m.G1
	if lp == 0 {
		goto bS
	}
	da = hq
bT:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(C == 19) != 0 {
		goto bU
	}
bV:
	lt = m.G1
	if lt == 0 {
		co = da
		bM = N
		bN = bL
		bO = d0
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
	hr = da
	hs = N
	ht = bL
	hu = d0
	hv = D
	hw = av
	hx = O
	hy = P
	hz = Q
	ir = Y
	hA = R
	hB = S
	hC = T
	hD = U
	hE = V
bW:
	lu = m.G1
	if lu == 0 {
		goto bX
	}
	hF = ht
	hG = hw
bY:
	co = hr
	bM = hs
	bN = hF
	bO = hu
	bP = hv
	aJ = hG
	bQ = hx
	bR = hy
	bS = hz
	b3 = ir
	bT = hA
	bU = hB
	bV = hC
	bW = hD
	bX = hE
c:
	lw = m.G1
	if lw == 0 {
		goto bZ
	}
	hI = co
b0:
	eU = c
	eV = hI
	eW = bM
	eX = A
	eY = B
	eZ = bN
	e0 = bO
	e1 = bP
	e2 = C
	e3 = aJ
	d1 = d
	e4 = bQ
	e5 = bR
	e6 = bS
	fJ = b3
	e7 = bT
	e8 = bU
	e9 = bV
	fa = bW
	fb = bX
o:
	lx = m.G1
	if lx == 0 {
		goto b1
	}
	hJ = eZ
b2:
	fc = eU
	hK = eV
	fd = eW
	fe = eX
	ff = eY
	db = hJ
	fg = e0
	hL = e1
	fh = e2
	fi = e3
	fj = d1
	fk = e4
	fl = e5
	fm = e6
	fK = fJ
	fn = e7
	fo = e8
	fp = e9
	fq = fa
	fr = fb
b3:
	lz = m.G1
	if lz == 0 {
		goto b4
	}
	hN = hK
	hO = hL
b5:
	aK = fc
	cp = hN
	aL = fd
	aM = fe
	aN = ff
	aq = db
	aO = fg
	aw = hO
	aP = fh
	aQ = fi
	aR = fj
	aS = fk
	aT = fl
	aU = fm
	bc = fK
	aV = fn
	aW = fo
	aX = fp
	aY = fq
	aZ = fr
d:
	lA = m.G1
	if lA == 0 {
		goto b6
	}
	dc = cp
b7:
	lC = m.G1
	if dc != 0 {
		goto b8
	}
	hP = 1
b9:
	if hP != 0 {
		goto ca
	}
	fs = dc
cb:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(aP == 21) != 0 {
		goto cc
	}
cd:
	lI = m.G1
	if lI == 0 {
		goto ce
	}
	hS = fs
cf:
	H = aK
	hT = hS
	bo = aL
	bp = aM
	bq = aN
	br = aq
	bs = aO
	G = aw
	bt = aP
	bu = aQ
	bv = aR
	bw = aS
	bx = aT
	by = aU
	bH = bc
	bz = aV
	bA = aW
	bB = aX
	bC = aY
	bD = aZ
bu:
	lJ = m.G1
	if lJ == 0 {
		goto cg
	}
	dd = hT
ch:
	lO = m.G1
	if dd != 0 {
		goto ci
	}
	hW = 1
cj:
	if hW != 0 {
		goto ck
	}
cl:
	lS = m.G1
	if lS == 0 {
		goto cm
	}
	d3 = dd
cn:
	lU = m.G1
	if lU == 0 {
		goto co
	}
	d4 = d3
cp:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(bt == 23) != 0 {
		goto cq
	}
	ft = br
cr:
	lZ = m.G1
	if lZ == 0 {
		goto cs
	}
	hY = d4
ct:
	hZ = hY
	fu = ft
cu:
	l9 = m.G1
	if l9 == 0 {
		goto cv
	}
	d5 = hZ
cw:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(bt == 24) != 0 {
		goto cx
	}
cy:
	W = H
	bY = d5
	bE = bo
	a0 = bp
	K = bq
	bZ = fu
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	bd = bH
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
e:
	md = m.G1
	if md == 0 {
		goto cz
	}
	fv = bY
cA:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(a3 == 25) != 0 {
		goto cB
	}
	bb = bZ
cC:
	mO = m.G1
	if mO != 0 {
		goto cD
	}
	fB = base.B2i32(K == 0)
cE:
	mP = m.G1
	if mP == 0 {
		goto cF
	}
	fC = fB
cG:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(a3 == 26) != 0 {
		goto cH
	}
	ag = fC
cI:
	mU = m.G1
	if mU != 0 {
		goto cJ
	}
	d9 = base.B2i32(ag == 0)
cK:
	mV = m.G1
	if mV == 0 {
		goto cL
	}
	cr = a1
	di = bd
cM:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(a3 == 27) != 0 {
		goto cN
	}
	cs = aA
cO:
	m4 = m.G1
	if m4 == 0 {
		goto cP
	}
	fG = cr
	fH = cs
	fL = di
p:
	m5 = m.G1
	if m5 == 0 {
		goto cQ
	}
	ed = bb
cR:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(a3 == 28) != 0 {
		goto cS
	}
cT:
	m8 = m.G1
	if m8 == 0 {
		ct = ed
		cu = X
		goto b
	}
	ee = ed
q:
	m9 = m.G1
	if m9|K == 0 {
		ct = ee
		cu = X
		goto b
	}
	ip = ee
cU:
	na = m.G1
	if na == 0 {
		goto cV
	}
cW:
	ct = ip
	cu = X
b:
	nb = m.G1
	if nb == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 80
	iw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(E)))
	iy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(E)+24))
	iD = *(*int32)(unsafe.Add(a, uint32(E)+28))
	iE = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iG = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+44))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+48))
	nl = *(*int64)(unsafe.Add(a, uint32(E)+52))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+60))
	iK = *(*int32)(unsafe.Add(a, uint32(E)+64))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+68))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+72))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+76))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = ix
	bI = iO
	cx = iy
	cy = iz
	cz = iA
	fM = iB
	fN = iC
	cA = iD
	cB = iF
	fO = iE
	cC = iG
	cD = iI
	cE = iH
	df = nl
	eg = iJ
	cF = iK
	cG = iM
	cH = iL
	cI = iN
	goto w
a:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = y
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(F)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 80
	m.StepsLeft = b
	return 0
x:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cJ = iV
	goto y
z:
	fP = m.G0
	eh = fP - 32
	m.G0 = eh
	*(*int32)(unsafe.Add(a, uint32(eh)+24)) = 0
	ei = fP
	ah = eh
	goto A
B:
	if cw == 0 {
		goto cY
	}
	ej = 25284815
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+93)))
	cK = b4 - 109
	switch cK {
	case 0:
		goto cZ
	case 1, 2, 3, 4, 5, 6, 7, 8:
		dj = ej
		dk = b4
		dl = cK
		goto j
	case 9:
		bJ = cw
		ek = ej
		fS = b4
		el = cK
		goto J
	default:
	}
	if b4 != 186 {
		dj = ej
		dk = b4
		dl = cK
		goto j
	}
cZ:
	dj = 25290551
	dk = b4
	dl = cK
j:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = dj
	cL = ah + 16
	cM = 21
	dm = dk
	dn = dl
	goto C
cY:
	dj = 25315550
	dk = ei
	dl = eg
	goto j
D:
	m.StepsLeft = b - 1
	Fn2179(m, 21, 25215157, cL)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		z = df
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		y = 0
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 145953
	*(*int32)(unsafe.Add(a, uint32(ah))) = 25261140
	goto G
H:
	m.StepsLeft = b - 1
	Fn2179(m, 21, 25302729, ah)
	a = m.M
	b = m.StepsLeft
	fR = 1
	i2 = m.G1
	if i2 == fR {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		z = df
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		y = fR
		goto a
	}
	goto I
K:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = fT
	i5 = *(*int32)(unsafe.Add(a, uint32(bJ)+312))
	do = base.B2i32(i5 == fT)
	goto L
M:
	fU = i6
	goto N
O:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(cJ == 2) != 0 {
		goto c0
	}
c1:
	i9 = m.G1
	if i9 == 0 {
		goto m
	}
	goto P
c0:
	m.StepsLeft = b - 1
	Fn2262(m, bJ, 0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		f = bJ
		g = bI
		h = cx
		i = cy
		j = cz
		k = ek
		l = do
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		z = df
		t = el
		u = cF
		v = cG
		w = cH
		x = cI
		y = 2
		goto a
	}
	goto c1
Q:
	*(*int32)(unsafe.Add(a, uint32(bJ)+68)) = -1
	goto m
R:
	fV = bI
	goto S
T:
	fW = ek
	goto U
W:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fY != 0 {
		cN = d + 28
		cf = d + 24
		goto X
	}
	eU = c
	eV = fY
	eW = b5
	eX = A
	eY = B
	eZ = bK
	e0 = em
	e1 = b6
	e2 = C
	e3 = 0
	d1 = d
	e4 = b7
	e5 = b8
	e6 = b9
	fJ = cv
	e7 = ca
	e8 = cb
	e9 = cc
	fa = cd
	fb = ce
	goto o
Y:
	m.StepsLeft = b - 1
	je = Fn2241(m, c, bK, -1, 128, 0, cf, cN)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		f = c
		g = cN
		h = b5
		i = A
		j = B
		k = bK
		l = cf
		n = b6
		o = en
		p = d
		q = b7
		r = b8
		s = b9
		z = cv
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = 3
		goto a
	}
	cO = je
	goto Z
aa:
	if cO != 0 {
		eU = c
		eV = cN
		eW = b5
		eX = A
		eY = B
		eZ = bK
		e0 = cf
		e1 = b6
		e2 = C
		e3 = cO
		d1 = d
		e4 = b7
		e5 = b8
		e6 = b9
		fJ = cv
		e7 = ca
		e8 = cb
		e9 = cc
		fa = cd
		fb = ce
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = base.B2i32(fZ == 0)
	eo = fZ
	goto ab
ac:
	if dp != 0 {
		hr = dp
		hs = b5
		ht = eo
		hu = cf
		hv = b6
		hw = cO
		hx = b7
		hy = b8
		hz = b9
		ir = cv
		hA = ca
		hB = cb
		hC = cc
		hD = cd
		hE = ce
		goto bW
	}
	dq = 0
	f0 = dq
	f1 = dq
	f2 = dq
	f3 = dq
	goto ad
af:
	m.StepsLeft = b - 1
	jj = Fn2242(m, e)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		f = c
		g = aB
		h = Z
		i = A
		j = B
		k = e
		l = ep
		n = aC
		o = eq
		p = d
		q = ar
		r = ai
		s = be
		z = bF
		t = as
		u = aj
		v = ak
		w = al
		x = am
		y = 4
		goto a
	}
	I = jj
	goto ag
ah:
	dr = ep
	goto ai
aj:
	if dr != 0 {
		dL = aB
		dM = Z
		dN = e
		eS = dr
		dO = aC
		cm = I
		dP = ar
		dQ = ai
		dR = be
		ef = bF
		dS = as
		dT = aj
		dU = ak
		dV = al
		dW = am
		goto n
	}
	cP = base.B2i32(I == 100)
	goto ak
al:
	if cP == 0 {
		goto c2
	}
	if aB != 0 {
		gi = aB
		ex = cP
		an = aC
		ey = ar
		J = be
		fI = bF
		goto aB
	}
	f5 = cP
c3:
	if e != 0 {
		goto c4
	}
	er = 0
c5:
	f6 = er<<3 | 4
	es = f6
	cQ = f5
	aD = er
	b0 = base.I64_extend_i32_u(f6)
	goto am
c2:
	ds = base.B2i32(I != 101)
	if I != 101 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		Y = bF
		R = as
		S = aj
		T = ak
		U = al
		V = am
		goto i
	}
	if aB != 0 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		Y = bF
		R = as
		S = aj
		T = ak
		U = al
		V = am
		goto i
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	f4 = jo & 1
	if f4 != 0 {
		f5 = ds
		goto c3
	}
	dX = f4
	N = Z
	aI = e
	ae = ds
	D = aC
	c7 = I
	O = ar
	P = ai
	Q = be
	Y = bF
	R = as
	S = aj
	T = ak
	U = al
	V = am
	goto i
c4:
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	er = jp
	goto c5
an:
	m.StepsLeft = b - 1
	jr = Fn2210(m, c, b0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		f = c
		g = es
		h = Z
		i = A
		j = B
		k = e
		l = cQ
		n = aC
		o = I
		p = d
		q = ar
		r = ai
		s = aD
		z = b0
		t = as
		u = aj
		v = ak
		w = al
		x = am
		y = 5
		goto a
	}
	bf = jr
	goto ao
ap:
	ju = base.B2i32(bf == 0)
	if bf == 0 {
		fc = c
		hK = ju
		fd = Z
		fe = A
		ff = B
		db = e
		fg = cQ
		hL = bf
		fh = C
		fi = I
		fj = d
		fk = ar
		fl = ai
		fm = aD
		fK = b0
		fn = as
		fo = aj
		fp = ak
		fq = al
		fr = am
		goto b3
	}
	dt = base.B2i32(aD == 0)
	goto aq
ar:
	if dt != 0 {
		gf = dt
		ev = cQ
		ew = ar
		goto ay
	}
	f7 = 0
	f8 = bf
	goto as
au:
	f9 = 0
	m.StepsLeft = b - 1
	jx = Fn2263(m, e, cR, f9, f9)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		f = c
		g = cR
		h = Z
		i = A
		j = B
		k = e
		l = cS
		n = bf
		o = I
		p = d
		q = et
		r = ai
		s = aD
		z = b0
		t = as
		u = aj
		v = ak
		w = al
		x = am
		y = 6
		goto a
	}
	eu = jx
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(cS))) = eu
	ga = cS + 4
	du = cR + 1
	gb = base.B2i32(aD != du)
	if aD != du {
		cR = du
		cS = ga
		et = gb
		goto at
	}
	gc = du
	gd = ga
	ge = gb
	goto ax
az:
	gg = base.B2i32(I != 100)
	if I != 100 {
		g9 = gg
		aE = Z
		eP = e
		eQ = ev
		aF = bf
		ck = I
		bh = ew
		bi = ai
		aG = aD
		bG = b0
		aH = as
		bj = aj
		bk = ak
		bl = al
		bm = am
		goto bd
	}
	gh = gg
	goto aA
aC:
	dv = base.B2i32(0 < J)
	aa = an + J<<2
	goto aD
aE:
	gj = 0
	if dv == gj {
		gX = dv
		gY = Z
		gZ = ex
		g0 = I
		g1 = ey
		g2 = ai
		iq = fI
		g3 = aj
		g4 = ak
		g5 = al
		g6 = am
		eO = gj
		goto ba
	}
	gk = 0
	gl = gk
	gm = aa
	gn = gk
	goto aF
aH:
	m.StepsLeft = b - 1
	jE = Fn2264(m, e, at)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = ez
		r = eA
		s = J
		z = b1
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		y = 7
		goto a
	}
	cj = jE
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	cT = base.B2i32(e == 0)
	goto aK
aL:
	if cT != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		dh = b1
		c2 = cg
		c3 = ch
		c4 = ci
		goto h
	}
	if cj != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		dh = b1
		c2 = cg
		c3 = ch
		c4 = ci
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(e)+120))
	dw = base.B2i32(gp == 0)
	eB = gp
	goto aM
aN:
	if dw != 0 {
		gs = dw
		goto r
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	gr = base.B2i32(uint32(gq) <= uint32(at))
	if uint32(gq) <= uint32(at) {
		gs = gr
		goto r
	}
	gv = gr
	eD = eB + ac
	goto aT
r:
	gt = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(gt)+64)) = 25
	eC = gs
	dx = gt
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2262(m, dx, 25)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eC
		r = dx
		s = J
		z = b1
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		y = 8
		goto a
	}
	goto aQ
aR:
	gu = dx
	goto aS
aU:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(eD)+16)))
	jN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	gx = gw
	ao = jO
	ap = jN
	au = gw & 63
	goto aV
aW:
	dy = 0
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+83)))
	gz = base.B2i32(gy == dy)
	if gy == dy {
		gJ = gz
		az = dy
		goto a0
	}
	eE = gz
	eF = dy
	goto aX
aY:
	eG = 0
	jR = m.G1
	if jR == 2 {
		goto c6
	}
	ad = ao
	dz = ap
c7:
	jY = m.G1
	if jY == 2 {
		goto c8
	}
	gB = eG
c9:
	j5 = m.G1
	if j5 == 0 {
		goto da
	}
	dA = eG
	gC = eG
db:
	j7 = m.G1
	if j7 == 0 {
		goto dc
	}
	eJ = dz
dd:
	kb = m.G1
	gF = 0
	if base.B2i32(kb == gF)|base.B2i32(gB == gF) != 0 {
		goto de
	}
df:
	kd = m.G1
	if kd == 0 {
		goto dg
	}
	gG = eJ
dh:
	ke = m.G1
	if ke == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kp = m.G1
	if kp == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eE
		r = ao
		s = J
		z = b1
		t = aa
		u = ac
		v = eF
		w = ap
		x = au
		y = 9
		goto a
	}
	gI = eK
	goto aZ
c6:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(gA)))
	jX = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	ad = jW
	dz = jX
	goto c7
dj:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = 0
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = ad
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = eJ
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 8
	eK = 0
	goto k
c8:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	gB = j4
	goto c9
da:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+83)))
	dA = j6
	gC = base.B2i32(dz == 3082)
	goto db
dc:
	if gC|dA&255 == 0 {
		gG = dz
		goto dh
	}
	j8 = base.B2i32(dA&255 == 0)
	if dA&255 == 0 {
		eI = j8
		goto s
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ad)+220))
	if gD != 0 {
		eI = gD
		goto s
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+320)) = dB
	*(*uint8)(unsafe.Add(a, uint32(ad)+83)) = uint8(dB)
	j9 = *(*int32)(unsafe.Add(a, uint32(ad)+328))
	gE = j9 - 1
	*(*int32)(unsafe.Add(a, uint32(ad)+328)) = gE
	if gE == dB {
		goto dk
	}
	eH = dB
dl:
	*(*uint16)(unsafe.Add(a, uint32(ad)+332)) = uint16(eH)
	eI = eH
s:
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = 7
	eJ = eI
	goto dd
dk:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+334)))
	eH = ka
	goto dl
de:
	m.StepsLeft = b - 1
	Fn2262(m, ad, 7)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto dj
	}
	goto df
dg:
	eK = 7
	goto k
di:
	kf = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	eK = gG & kf
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
	b2 = int64(1) << (uint(base.I64_extend_i32_u(au)) % 64) & -6148914691236517206
	cU = base.B2i32(b2 != 0)
	if b2 != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cU
		c1 = ao
		dh = b2
		c2 = az
		c3 = ap
		c4 = au
		goto h
	}
	dC = 100
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if gK != 0 {
		aK = c
		cp = gK
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		bc = b2
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if gL != 0 {
		aK = c
		cp = gL
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		bc = b2
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	kr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < ks {
		goto dm
	}
dn:
	eL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(eL)
	kt = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = kt + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+288))
	gM = base.B2i32(dD == eL)
	if dD == eL {
		aK = c
		cp = dD
		aL = gM
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		bc = b2
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	dE = dD
	eM = gM
	cV = dC
	cW = cU
	dg = b2
	goto a2
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto dn
a3:
	m.StepsLeft = b - 1
	Fn2254(m, dE, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		f = c
		g = dE
		h = eM
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = cV
		p = d
		q = cW
		r = ao
		s = J
		z = dg
		t = aa
		u = ac
		v = az
		w = ap
		x = au
		y = 10
		goto a
	}
	goto a4
a5:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(gN)+12)) = 7
	dF = *(*int32)(unsafe.Add(a, uint32(gN)+164))
	kx = base.B2i32(dF == 0)
	if dF == 0 {
		aK = c
		cp = dF
		aL = kx
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = cV
		aR = d
		aS = cW
		aT = ao
		aU = J
		bc = dg
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	cX = dF
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = 7
	ky = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	gO = ky + 1
	*(*int32)(unsafe.Add(a, uint32(cX)+40)) = gO
	eN = *(*int32)(unsafe.Add(a, uint32(cX)+164))
	if eN != 0 {
		cX = eN
		goto do
	}
	aK = c
	cp = eN
	aL = gO
	aM = A
	aN = B
	aq = e
	aO = ab
	aw = an
	aP = C
	aQ = cV
	aR = d
	aS = cW
	aT = ao
	aU = J
	bc = dg
	aV = aa
	aW = ac
	aX = az
	aY = ap
	aZ = au
	goto d
a6:
	gP = ab + 4
	gQ = ac + 40
	dH = cY + 1
	gR = base.B2i32(J != dH)
	if J != dH {
		at = dH
		ay = cZ
		ab = gP
		bg = c0
		ez = gR
		eA = c1
		b1 = dh
		ac = gQ
		cg = c2
		ch = c3
		ci = c4
		goto aG
	}
	gS = dH
	gT = gP
	gU = gR
	gV = gQ
	goto a7
a8:
	gW = e
	goto a9
bb:
	g7 = aa + eO<<2
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = g7
	goto bc
be:
	dI = g9
	goto bf
bg:
	m.StepsLeft = b - 1
	kE = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aG, aH, aF)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = c
		g = dI
		h = aE
		i = A
		j = B
		k = eP
		l = eQ
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 11
		goto a
	}
	dJ = kE
	goto bh
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ha = base.B2i32(dJ == 0)
	if dJ == 0 {
		dL = dI
		dM = aE
		dN = eR
		eS = ha
		dO = aF
		cm = ck
		dP = bh
		dQ = bi
		dR = aG
		ef = bG
		dS = aH
		dT = bj
		dU = bk
		dV = bl
		dW = bm
		goto n
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+151)))
	c5 = base.B2i32(kH == 0)
	bn = eR
	cl = ha
	goto bj
bk:
	hb = kI
	goto bl
bm:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(C == 12) != 0 {
		goto dp
	}
	hc = c5
dq:
	c6 = hc
	goto bn
dp:
	m.StepsLeft = b - 1
	kK = Fn2252(m, bn)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		f = c
		g = c5
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 12
		goto a
	}
	hc = kK
	goto dq
bo:
	m.StepsLeft = b - 1
	Fn2183(m, bn)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 13
		goto a
	}
	goto bp
bq:
	hd = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hd
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	dK = hd
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2262(m, c, 4)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = dK
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 14
		goto a
	}
	goto bt
bv:
	he = base.B2i32(cm == 100)
	if cm == 100 {
		aB = dL
		Z = dM
		e = dN
		ep = he
		aC = dO
		eq = cm
		ar = dP
		ai = dQ
		be = dR
		bF = ef
		as = dS
		aj = dT
		ak = dU
		al = dV
		am = dW
		goto ae
	}
	hf = he
	goto bw
bx:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+151)))
	c8 = kU
	goto by
bz:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(C == 15) != 0 {
		goto dr
	}
	hg = c7
ds:
	av = hg
	goto bA
dr:
	m.StepsLeft = b - 1
	kX = Fn2252(m, aI)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = c7
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 15
		goto a
	}
	hg = kX
	goto ds
bB:
	m.StepsLeft = b - 1
	Fn2183(m, aI)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 16
		goto a
	}
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hh = k2 - 1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = 1
	cn = hh + hi
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+uint32(_consts[23]))))
	if k4&hi != 0 {
		hh = cn
		goto dt
	}
	k5 = base.B2i32(D == 0)
	if D == 0 {
		co = k5
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(k6) <= uint32(D) {
		goto du
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(k7) <= uint32(D) {
		goto dv
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(D) < uint32(k8)) {
		hk = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(D))) = hk
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = D
		co = hk
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
du:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	c9 = base.B2i32(k9 == 0)
	bL = cn
	goto bE
dv:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(D))) = hj
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = D
	co = hj
	bM = N
	bN = cn
	bO = ae
	bP = D
	aJ = av
	bQ = O
	bR = P
	bS = Q
	b3 = Y
	bT = R
	bU = S
	bV = T
	bW = U
	bX = V
	goto c
bF:
	hl = la
	goto bG
bH:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(C == 17) != 0 {
		goto dw
	}
dx:
	ld = m.G1
	if ld == 0 {
		co = c9
		bM = N
		bN = bL
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
	goto bI
dw:
	m.StepsLeft = b - 1
	Fn2185(m, c, D)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		f = c
		g = c9
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 17
		goto a
	}
	goto dx
bJ:
	lf = *(*int32)(unsafe.Add(a, _consts[24]))
	dY = base.B2i32(lf == 0)
	goto bK
bL:
	if dY != 0 {
		hq = dY
		d0 = ae
		goto bR
	}
	lh = *(*int32)(unsafe.Add(a, _consts[25]))
	dZ = lh
	goto bM
bN:
	m.StepsLeft = b - 1
	lj = m.T0[dZ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		f = c
		g = dZ
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 18
		goto a
	}
	eT = lj
	goto bO
bP:
	lm = 28479688
	hm = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = hm - eT
	ln = 28479724
	lo = *(*int32)(unsafe.Add(a, _consts[27]))
	hn = lo - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = hn
	ho = hn
	hp = hm
	goto bQ
bS:
	lq = *(*int32)(unsafe.Add(a, _consts[28]))
	da = lq
	goto bT
bU:
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		f = c
		g = da
		h = N
		i = A
		j = B
		k = bL
		l = d0
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 19
		goto a
	}
	goto bV
bX:
	lv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hF = lv
	hG = 0
	goto bY
bZ:
	hH = base.B2i32(aJ == 0)
	if aJ == 0 {
		fX = hH
		b5 = bM
		bK = bN
		em = bO
		b6 = bP
		en = aJ
		b7 = bQ
		b8 = bR
		b9 = bS
		cv = b3
		ca = bT
		cb = bU
		cc = bV
		cd = bW
		ce = bX
		goto V
	}
	hI = hH
	goto b0
b1:
	ly = *(*int32)(unsafe.Add(a, uint32(d1)+24))
	hJ = ly
	goto b2
b4:
	d2 = 0
	hM = base.B2i32(db == d2)
	if db == d2 {
		W = fc
		bY = hM
		bE = fd
		a0 = fe
		K = ff
		bZ = db
		a1 = fg
		a2 = d2
		a3 = fh
		ax = fi
		X = fj
		a4 = fk
		a5 = fl
		aA = fm
		bd = fK
		a6 = fn
		a7 = fo
		a8 = fp
		a9 = fq
		ba = fr
		goto e
	}
	hN = hM
	hO = d2
	goto b5
b6:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+151)))
	dc = base.B2i32(lB == 0)
	goto b7
b8:
	hP = lC
	goto b9
ca:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(aP == 20) != 0 {
		goto dy
	}
	hQ = dc
dz:
	fs = hQ
	goto cb
dy:
	m.StepsLeft = b - 1
	lE = Fn2252(m, aq)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		f = aK
		g = dc
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		z = bc
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		y = 20
		goto a
	}
	hQ = lE
	goto dz
cc:
	m.StepsLeft = b - 1
	Fn2183(m, aq)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		f = aK
		g = fs
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		z = bc
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		y = 21
		goto a
	}
	goto cd
ce:
	hR = base.B2i32(aw == 0)
	if aw == 0 {
		W = aK
		bY = hR
		bE = aL
		a0 = aM
		K = aN
		bZ = aq
		a1 = aO
		a2 = aw
		a3 = aP
		ax = aQ
		X = aR
		a4 = aS
		a5 = aT
		aA = aU
		bd = bc
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		goto e
	}
	hS = hR
	goto cf
cg:
	lK = *(*int32)(unsafe.Add(a, uint32(H)+380))
	if uint32(lK) <= uint32(G) {
		goto dA
	}
	lL = *(*int32)(unsafe.Add(a, uint32(H)+372))
	if uint32(lL) <= uint32(G) {
		goto dB
	}
	lM = *(*int32)(unsafe.Add(a, uint32(H)+376))
	if !(uint32(G) < uint32(lM)) {
		hV = *(*int32)(unsafe.Add(a, uint32(H)+360))
		*(*int32)(unsafe.Add(a, uint32(G))) = hV
		*(*int32)(unsafe.Add(a, uint32(H)+360)) = G
		W = H
		bY = hV
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		bd = bH
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		goto e
	}
dA:
	lN = *(*int32)(unsafe.Add(a, uint32(H)+552))
	dd = base.B2i32(lN == 0)
	goto ch
dB:
	hU = *(*int32)(unsafe.Add(a, uint32(H)+368))
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	*(*int32)(unsafe.Add(a, uint32(H)+368)) = G
	W = H
	bY = hU
	bE = bo
	a0 = bp
	K = bq
	bZ = br
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	bd = bH
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
	goto e
ci:
	hW = lO
	goto cj
ck:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(bt == 22) != 0 {
		goto dC
	}
dD:
	lR = m.G1
	if lR == 0 {
		W = H
		bY = dd
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		bd = bH
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		goto e
	}
	goto cl
dC:
	m.StepsLeft = b - 1
	Fn2185(m, H, G)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		f = H
		g = dd
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		z = bH
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = 22
		goto a
	}
	goto dD
cm:
	lT = *(*int32)(unsafe.Add(a, _consts[24]))
	d3 = base.B2i32(lT == 0)
	goto cn
co:
	if d3 != 0 {
		hZ = d3
		fu = br
		goto cu
	}
	lV = *(*int32)(unsafe.Add(a, _consts[25]))
	d4 = lV
	goto cp
cq:
	m.StepsLeft = b - 1
	lX = m.T0[d4].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		f = H
		g = d4
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		z = bH
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = 23
		goto a
	}
	ft = lX
	goto cr
cs:
	l5 = 28479688
	l6 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = l6 - ft
	l7 = 28479724
	l8 = *(*int32)(unsafe.Add(a, _consts[27]))
	hX = l8 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = hX
	hY = hX
	goto ct
cv:
	ma = *(*int32)(unsafe.Add(a, _consts[28]))
	d5 = ma
	goto cw
cx:
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		f = H
		g = d5
		h = bo
		i = bp
		j = bq
		k = fu
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		z = bH
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = 24
		goto a
	}
	goto cy
cz:
	if ax != 0 {
		h2 = bY
		goto t
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+83)))
	if h0 != 0 {
		h2 = h0
		goto t
	}
	h1 = 0
	if K != 0 {
		ip = h1
		goto cU
	}
	ct = h1
	cu = X
	goto b
t:
	fv = h2
	goto cA
cB:
	fw = 0
	mf = m.G1
	if mf == 2 {
		goto dE
	}
	af = W
	d6 = ax
dF:
	mm = m.G1
	if mm == 2 {
		goto dG
	}
	h4 = fw
dH:
	mt = m.G1
	if mt == 0 {
		goto dI
	}
	d7 = fw
	h5 = fw
dJ:
	mv = m.G1
	if mv == 0 {
		goto dK
	}
	fz = d6
dL:
	mz = m.G1
	h8 = 0
	if base.B2i32(mz == h8)|base.B2i32(h4 == h8) != 0 {
		goto dM
	}
dN:
	mB = m.G1
	if mB == 0 {
		goto dO
	}
	h9 = fz
dP:
	mC = m.G1
	if mC == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	mN = m.G1
	if mN == 1 {
		f = W
		g = fv
		h = bE
		i = a0
		j = K
		k = bZ
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		z = bd
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 25
		goto a
	}
	bb = fA
	goto cC
dE:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 8
	mj = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(h3)))
	ml = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	af = mk
	d6 = ml
	goto dF
dR:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = 0
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = af
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = fz
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 8
	fA = 0
	goto l
dG:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	h4 = ms
	goto dH
dI:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	d7 = mu
	h5 = base.B2i32(d6 == 3082)
	goto dJ
dK:
	if h5|d7&255 == 0 {
		h9 = d6
		goto dP
	}
	mw = base.B2i32(d7&255 == 0)
	if d7&255 == 0 {
		fy = mw
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(af)+220))
	if h6 != 0 {
		fy = h6
		goto u
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+320)) = d8
	*(*uint8)(unsafe.Add(a, uint32(af)+83)) = uint8(d8)
	mx = *(*int32)(unsafe.Add(a, uint32(af)+328))
	h7 = mx - 1
	*(*int32)(unsafe.Add(a, uint32(af)+328)) = h7
	if h7 == d8 {
		goto dS
	}
	fx = d8
dT:
	*(*uint16)(unsafe.Add(a, uint32(af)+332)) = uint16(fx)
	fy = fx
u:
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = 7
	fz = fy
	goto dL
dS:
	my = int32(*(*uint16)(unsafe.Add(a, uint32(af)+334)))
	fx = my
	goto dT
dM:
	m.StepsLeft = b - 1
	Fn2262(m, af, 7)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		goto dR
	}
	goto dN
dO:
	fA = 7
	goto l
dQ:
	mD = *(*int32)(unsafe.Add(a, uint32(af)+72))
	fA = h9 & mD
	goto l
cD:
	fB = fv
	goto cE
cF:
	if fB != 0 {
		ee = bb
		goto q
	}
	mQ = base.B2i32(bb == 0)
	if bb == 0 {
		ee = bb
		goto q
	}
	fC = mQ
	goto cG
cH:
	m.StepsLeft = b - 1
	mS = Fn2265(m, W)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = W
		g = fC
		h = bE
		i = a0
		j = K
		k = bb
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		z = bd
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 26
		goto a
	}
	ag = mS
	goto cI
cJ:
	d9 = bE
	goto cK
cL:
	if d9 != 0 {
		fG = a1
		fH = aA
		fL = bd
		goto p
	}
	if ag&3 == 0 {
		cq = ag
		goto f
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if mW == 0 {
		goto dU
	}
	ea = ag + 1
	if ea&3 == 0 {
		cq = ea
		goto f
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if mX == 0 {
		de = ea
		goto g
	}
	eb = ag + 2
	if eb&3 == 0 {
		cq = eb
		goto f
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if mY == 0 {
		de = eb
		goto g
	}
	ib = 3
	ec = ag + ib
	if ec&ib == 0 {
		cq = ec
		goto f
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if mZ == 0 {
		de = ec
		goto g
	}
	fD = ag + 4
	if fD&3 != 0 {
		de = fD
		goto g
	}
	cq = fD
f:
	ic = cq - 5
	id = cq - 4
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = 4
	ig = ic + ie
	fE = id + ie
	ih = *(*int32)(unsafe.Add(a, uint32(fE)))
	ii = -2139062144
	if (16843008-ih|ih)&ii == ii {
		ic = ig
		id = fE
		goto dV
	}
	ij = ig
	fF = fE
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = 1
	il = ij + ik
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if m0 != 0 {
		ij = il
		fF = fF + ik
		goto dW
	}
	de = il
g:
	im = de - ag
dX:
	in = im + 1
	cr = in
	di = base.I64_extend_i32_u(in)
	goto cM
dU:
	im = 0
	goto dX
cN:
	m.StepsLeft = b - 1
	m2 = Fn2194(m, di)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = bb
		l = cr
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		z = di
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 27
		goto a
	}
	cs = m2
	goto cO
cP:
	if cs == 0 {
		fG = cr
		fH = cs
		fL = di
		goto p
	}
	if cr != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	ct = bb
	cu = X
	goto b
dY:
	base.MemoryCopy(m, cs, ag, cr)
	goto dZ
cQ:
	io = 7
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = io
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	ed = io
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn2262(m, W, 7)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = ed
		l = fG
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = fH
		z = fL
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 28
		goto a
	}
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto cW
cX:
	m.G0 = cu + 32
	m.StepsLeft = b
	return ct
}
func Fn2708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, fF, fG, fH, fI, fJ, K, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, O, Q, do, dp, dq, dr, aT, ds, an, ao int32
	var ap, aU, aq, ar, as, fZ, f0, f1, f2, f3, f4, f5, h, f6, f7, dt int32
	var du, f8, dv, at, d, J, Z, A, f9, dw, b9, ga, dx, gb, gc, au int32
	var gd, dy, dz, dA, dB, dC, dD, ge, dE, dF, dG, ca, c, aV, g, gf int32
	var aW, aX, gg, dH, gh, gi, e, aY, gj, gk, dI, dJ, gl, gm, gn, gp int32
	var gq, av, aw, T, f, ax, R, i, gr, dK, gs, gt, gu, aZ, gv, gw int32
	var gx, dL, dM, cb, a0, gy, dN, dO, a1, E, cc, gz, a2, gA, gB, gC int32
	var a3, gD, dP, dQ, a4, a5, B, gE, gF, a6, gG, gH, gI, ay, a7, az int32
	var gJ, gK, gL, a8, gM, gN, aA, gO, dR, dS, dT, dU, a9, ba, cd, gP int32
	var ce, gQ, gR, gS, bb, gT, dV, cf, aB, C, gU, gV, bc, H, gW, gX int32
	var gY, gZ, dW, aa, g0, g1, dX, g2, dY, cg, ch, ci, cj, g3, g4, g5 int32
	var bd, g6, dZ, ck, be, g7, d0, bf, D, g8, cl, cm, aC, g9, bg, ha int32
	var d1, d2, d3, d4, bh, bi, hb, d5, hc, hd, he, hf, hg, bj, hh, hi int32
	var hj, hk, d6, aD, cn, d7, hl, hm, hn, ho, hp, hq, hr, bk, I, d8 int32
	var hs, bl, ht, d9, hu, hv, aE, hw, hx, ea, hy, co, hz, eb, hA, hB int32
	var aF, hC, ec, hD, ed, hE, hF, hG, hH, ee, hI, hJ, hK, cp, hL, hM int32
	var bm, hN, ef, hO, cq, cr, hP, hQ, hR, hS, hT, hU, bn, hV, hW, hX int32
	var bo, hY, aG, hZ, cs, ct, h0, h1, h2, h3, h4, h5, eg, ab, h6, h7 int32
	var h8, h9, eh, cu, ia, ib, ac, bp, P, ic, ei, ej, cv, ek, el, bq int32
	var cw, id, ie, ig, cx, ih, ad, cy, ii, em, en, ij, ae, br, ik, eo int32
	var il, im, in, cz, io, cA, ip, iq, ir, ep, cB, aH, is, eq, er, es int32
	var it, iu, bs, bt, iv, iw, ix, et, iy, bu, bv, af, iz, bw, iA, iB int32
	var iC, eu, ev, cC, iD, iE, bx, by, iF, iG, iH, cD, iI, bz, cE, iJ int32
	var ew, iK, G, aI, iL, ex, iM, iN, iO, bA, iP, ey, ez, iQ, iR, iS int32
	var eA, eB, iT, iU, iV, eC, cF, bB, iW, bC, bD, iX, iY, iZ, U, cG int32
	var i0, i1, eD, i2, i3, i4, i5, bE, V, ag, i6, i7, i8, Y, i9, ja int32
	var jb, bF, ah, jc, cH, jd, je, jf, jg, jh, cI, ji, jj, jk, S, eE int32
	var eF, jl, jm, jn, jo, jp, jq, jr, bG, js, jt, ju, bH, ai, jv, eG int32
	var eH, eI, eJ, cJ, cK, jw, eK, jx, jy, cL, jz, aj, cM, W, jA, jB int32
	var bI, jC, jD, eL, jE, bJ, eM, eN, jF, jG, eO, jH, cN, jI, cO, jJ int32
	var jK, jL, eP, eQ, jM, cP, cQ, cR, cS, jN, jO, jP, jQ, jR, jS, cT int32
	var jT, jU, jV, aJ, jW, aK, jX, jY, eR, jZ, bK, bL, j0, j1, j2, cU int32
	var j3, eS, cV, j4, j5, bM, bN, j6, j7, j8, cW, eT, j, eU, eV, ak int32
	var al, am, X, j9, ka, kb, eW, kc, kd, bO, bP, ke, eX, kf, kg, kh int32
	var bQ, ki, eY, bR, kj, kk, bS, kl, km, bT, kn, ko, kp, kq, kr, ks int32
	var kt, ku, cX, kv, kw, kx, ky, kz, kA, kB, eZ, kC, aL, kD, bU, kE int32
	var kF, cY, kG, e0, kH, kI, kJ, kK, kL, kM, e1, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, e2, e3, bV, bW, kV, e4, bX, cZ, c0, e5, bY, kW, e6 int32
	var e7, bZ, aM, aN, kX, aO, kY, aP, e8, kZ, e9, b0, k0, k1, k2, k3 int32
	var fa, c1, aQ, c2, b1, k4, b2, fb, fc, fd, c3, c4, c5, c6, c7, k5 int32
	var fe, c8, k6, k7, k8, b3, k9, ff, fg, c9, b4, b5, b6, la, fh, fi int32
	var lb, fj, lc, fk, fl, aR, ld, le, lf, aS, lg, lh, fm, fn, li, lj int32
	var lk, ll, lm, fo, fp, da, fq, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, ln, b7, b8, lo, lp, lq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, lr, dm, dn, ls, lt, F, lu, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, lv, lw, lx, ly int32
	var lz, lA, L, lB, lC, lD int32
	var lE, lF int64
	N = 0
	fF = m.G1
	if fF == 2 {
		goto u
	}
	O = l0
	Q = l1
	do = N
	dp = N
	dq = N
	dr = N
	aT = N
	ds = N
	an = N
	ao = N
	ap = N
	aU = N
	aq = N
	ar = N
	as = N
v:
	fZ = m.G1
	if fZ == 2 {
		goto w
	}
	h = N
x:
	f6 = m.G1
	if f6 == 0 {
		goto y
	}
	at = do
	d = dp
	J = dq
	Z = dr
	A = ds
z:
	f9 = m.G1
	if f9 == 0 {
		goto A
	}
	b9 = at
B:
	ga = m.G1
	dx = 0
	if base.B2i32(ga == dx)|base.B2i32(h == dx) != 0 {
		goto C
	}
	au = b9
D:
	gd = m.G1
	if gd == 0 {
		goto E
	}
	dA = au
	dB = Z
F:
	dC = dA
	dD = dB
G:
	ge = m.G1
	if ge == 0 {
		goto H
	}
	ca = dC
	c = dD
	aV = aT
	g = aU
I:
	gf = m.G1
	if gf == 0 {
		goto J
	}
	aW = O
	aX = ca
K:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
M:
	gi = m.G1
	if gi == 0 {
		F = aX
		goto b
	}
	e = aW
	aY = aX
N:
	gj = m.G1
	if gj == 0 {
		goto O
	}
	av = aV
	aw = an
	T = ao
	f = ap
	ax = aq
	R = ar
	i = as
P:
	gr = m.G1
	dK = 0
	if i&base.B2i32(gr == dK) == dK {
		goto Q
	}
	cb = aY
	a0 = aw
R:
	gy = m.G1
	if gy == 0 {
		goto S
	}
	a1 = cb
	E = av
	cc = ax
T:
	gz = m.G1
	if gz == 0 {
		goto U
	}
	a2 = a1
V:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
X:
	gC = m.G1
	if gC == 0 {
		F = a2
		goto b
	}
	a3 = a2
Y:
	gD = m.G1
	if gD == 0 {
		goto Z
	}
	a4 = Q
	a5 = a0
	B = cc
aa:
	gE = m.G1
	if gE == 0 {
		goto ab
	}
	a6 = a4
ac:
	gG = m.G1
	if gG == 0 {
		goto ad
	}
	ay = a6
	a7 = a3
	az = a5
ae:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	a8 = a7
ag:
	gM = m.G1
	if gM == 0 {
		goto ah
	}
	dT = ay
	dU = a8
ai:
	a9 = dT
	ba = dU
	cd = az
l:
	gP = m.G1
	if gP != 0 {
		goto aj
	}
	ce = 0
ak:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
	bb = ba
am:
	gT = m.G1
	if bb != 0 {
		goto an
	}
	dV = 1
ao:
	if dV == 0 {
		F = bb
		goto b
	}
	cf = a9
	aB = bb
	C = ce
m:
	gU = m.G1
	if gU == 0 {
		goto ap
	}
	bc = cf
	H = T
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	ci = bc
	cj = aB
as:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 6) != 0 {
		goto at
	}
	bd = cj
au:
	g6 = m.G1
	if bd != 0 {
		goto av
	}
	dZ = 1
aw:
	if dZ == 0 {
		F = bd
		goto b
	}
	ck = ci
	be = bd
n:
	g7 = m.G1
	if g7 == 0 {
		goto ax
	}
	bf = ck
	D = R
ay:
	g8 = m.G1
	if g8 == 0 {
		goto az
	}
	bh = bf
	bi = be
aA:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	aG = bi
aC:
	hZ = m.G1
	if hZ == 0 {
		goto aD
	}
aE:
	cs = bh
	ct = aG
o:
	h0 = m.G1
	if h0 == 0 {
		goto aF
	}
	ac = cs
	bp = ct
	P = J
aG:
	ic = m.G1
	if ic == 0 {
		goto aH
	}
	bq = ac
	cw = bp
aI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(h == 8) != 0 {
		goto aJ
	}
	cx = cw
aK:
	ih = m.G1
	if ih == 0 {
		cB = bq
		aH = cx
		goto p
	}
	ad = bq
	cy = cx
q:
	ii = m.G1
	if ii == 0 {
		goto aL
	}
	ae = ad
	br = cy
aM:
	ik = m.G1
	if ae != 0 {
		goto aN
	}
	eo = 1
aO:
	if eo != 0 {
		goto aP
	}
	cA = br
aQ:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	ep = cA
aS:
	cB = ae
	aH = ep
p:
	is = m.G1
	if aH != 0 {
		goto aT
	}
	eq = 1
aU:
	if eq == 0 {
		F = aH
		goto b
	}
	er = cB
	es = aH
aV:
	it = m.G1
	if it == 0 {
		goto aW
	}
	bs = er
	bt = es
aX:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(h == 11) != 0 {
		goto aY
	}
aZ:
	ix = m.G1
	if ix == 0 {
		goto a0
	}
	bu = bs
	bv = bt
	af = P
a1:
	iz = m.G1
	if iz == 0 {
		goto a2
	}
	bw = bu
a3:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(h == 12) != 0 {
		goto a4
	}
	eu = bv
a5:
	ev = bw
	cC = eu
a6:
	iD = m.G1
	if iD == 0 {
		goto a7
	}
	bx = ev
	by = cC
a8:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(h == 13) != 0 {
		goto a9
	}
ba:
	iH = m.G1
	if iH == 0 {
		goto bb
	}
	bz = bx
	cE = by
bc:
	iJ = m.G1
	if iJ == 0 {
		goto bd
	}
	G = bz
	aI = cE
be:
	iL = m.G1
	if aI != 0 {
		goto bf
	}
	ex = 1
bg:
	if ex != 0 {
		goto bh
	}
	ez = aI
bi:
	iQ = m.G1
	if iQ == 0 {
		goto bj
	}
	cF = ez
	bB = af
bk:
	iW = m.G1
	if iW == 0 {
		goto bl
	}
	bC = e
	bD = cF
bm:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 15) != 0 {
		goto bn
	}
bo:
	iZ = m.G1
	if iZ == 0 {
		F = bD
		goto b
	}
	U = bC
	cG = bD
bp:
	i0 = m.G1
	if i0 == 0 {
		goto bq
	}
	bE = cG
	V = bB
	ag = E
br:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(h == 16) != 0 {
		goto bs
	}
	Y = bE
bt:
	i9 = m.G1
	if i9 == 0 {
		goto bu
	}
	bF = A
	ah = H
bv:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(h == 17) != 0 {
		goto bw
	}
	aK = bF
bx:
	jX = m.G1
	if jX == 0 {
		goto by
	}
bz:
	jY = m.G1
	if jY == 0 {
		goto bA
	}
	bK = V
	bL = aK
bB:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 18) != 0 {
		goto bC
	}
	cU = bK
bD:
	j3 = m.G1
	if j3 == 0 {
		goto bE
	}
bF:
	eS = cU
	cV = bL
bG:
	j4 = m.G1
	if j4 == 0 {
		goto bH
	}
	bM = eS
	bN = ag
bI:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(h == 19) != 0 {
		goto bJ
	}
bK:
	j8 = m.G1
	if j8 == 0 {
		goto bL
	}
	eT = Y
bM:
	j = U
	eU = G
	eV = eT
	ak = bM
	al = bN
	am = cV
	X = ah
bN:
	j9 = m.G1
	if j9 == 0 {
		goto bO
	}
	bO = eU
	bP = eV
bP:
	ke = m.G1
	if bO != 0 {
		goto bQ
	}
	eX = 1
bR:
	if eX != 0 {
		goto bS
	}
	bR = bP
bT:
	kj = m.G1
	if kj == 0 {
		goto bU
	}
	bS = bO
bV:
	kl = m.G1
	if kl == 0 {
		goto bW
	}
	bT = bS
bX:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(h == 21) != 0 {
		goto bY
	}
bZ:
	kT = m.G1
	if kT == 0 {
		goto b0
	}
	bV = bT
	bW = bR
b1:
	kV = m.G1
	if kV == 0 {
		goto b2
	}
	e4 = bW
	bX = ak
b3:
	cZ = bV
	c0 = e4
	e5 = al
	bY = am
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto b5
	}
	bZ = cZ
	aM = c0
	aN = e5
b6:
	kX = m.G1
	if kX == 0 {
		goto b7
	}
	b0 = bZ
b8:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(h == 22) != 0 {
		goto b9
	}
ca:
	k2 = m.G1
	if k2 == 0 {
		goto cb
	}
	fa = aM
cc:
	c1 = b0
	aQ = fa
	c2 = aN
	b1 = bY
r:
	k4 = m.G1
	if k4 == 0 {
		goto cd
	}
	fc = c1
	fd = c2
ce:
	c3 = fc
	c4 = aQ
	c5 = bX
	c6 = fd
	c7 = b1
cf:
	k5 = m.G1
	if k5 == 0 {
		goto cg
	}
	c8 = c3
ch:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(h == 23) != 0 {
		goto ci
	}
	b3 = c4
cj:
	k9 = m.G1
	if b3 != 0 {
		goto ck
	}
	ff = 1
cl:
	if ff == 0 {
		F = b3
		goto b
	}
	fg = c8
	c9 = b3
	b4 = c5
	b5 = c6
	b6 = c7
cm:
	la = m.G1
	if la == 0 {
		goto cn
	}
	aR = fg
co:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(h == 24) != 0 {
		goto cp
	}
	aS = c9
cq:
	lg = m.G1
	lh = m.G1
	if lh != 0 {
		goto cr
	}
	fm = base.B2i32(B == 0)
cs:
	if fm != 0 {
		goto ct
	}
	fn = 1
cu:
	if fn != 0 {
		goto cv
	}
cw:
	lm = m.G1
	if lm == 0 {
		goto cx
	}
	fp = j
	da = aR
	fq = aS
	db = b4
	dc = c
	dd = b5
	de = b6
	df = C
	dg = X
	dh = f
	di = g
	dj = B
	dk = D
	dl = i
cy:
	ln = m.G1
	if ln == 0 {
		goto cz
	}
	b7 = fp
	b8 = fq
cA:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(h == 26) != 0 {
		goto cB
	}
cC:
	lq = m.G1
	if lq == 0 {
		F = b8
		goto b
	}
	fr = b7
	fs = da
	ft = b8
	fu = db
	fv = dc
	fw = dd
	fx = de
	fy = df
	fz = dg
	fA = dh
	fB = di
	fC = dj
	fD = dk
	fE = dl
cD:
	lr = m.G1
	if lr == 0 {
		goto cE
	}
	dm = fr
	dn = ft
cF:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(h == 27) != 0 {
		goto cG
	}
cH:
	F = dn
b:
	lu = m.G1
	if lu == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 60
	fJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	fL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(K)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(K)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(K)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(K)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(K)+40))
	fU = *(*int32)(unsafe.Add(a, uint32(K)+44))
	fV = *(*int32)(unsafe.Add(a, uint32(K)+48))
	fW = *(*int32)(unsafe.Add(a, uint32(K)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(K)+56))
	fY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	O = fK
	Q = fY
	do = fL
	dp = fM
	dq = fN
	dr = fO
	aT = fP
	ds = fQ
	an = fR
	ao = fS
	ap = fT
	aU = fU
	aq = fV
	ar = fW
	as = fX
	goto v
a:
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = z
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 4
	lA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = y
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 60
	m.StepsLeft = b
	return 0
w:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	h = f5
	goto x
y:
	f7 = m.G0
	dt = f7 - 112
	m.G0 = dt
	du = *(*int32)(unsafe.Add(a, uint32(O)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(du)+4))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	at = dv
	d = dt
	J = du
	Z = base.B2i32(dv == 0)
	A = f8
	goto z
A:
	if Z != 0 {
		dC = at
		dD = Z
		goto G
	}
	dw = base.B2i32(uint32(at) < 3)
	if uint32(at) < 3 {
		fp = O
		da = Q
		fq = dw
		db = J
		dc = Z
		dd = aT
		de = A
		df = an
		dg = ao
		dh = ap
		di = aU
		dj = aq
		dk = ar
		dl = as
		goto cy
	}
	b9 = dw
	goto B
C:
	m.StepsLeft = b - 1
	gb = Fn2439(m, O)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		k = O
		l = Q
		n = b9
		o = J
		p = Z
		q = aT
		r = A
		s = an
		t = ao
		u = ap
		v = aU
		w = aq
		x = ar
		y = as
		z = 0
		goto a
	}
	au = gb
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = au
	if au != 0 {
		F = au
		goto b
	}
	dy = 0
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dz != 0 {
		F = dy
		goto b
	}
	dA = dy
	dB = dz
	goto F
H:
	dE = *(*int32)(unsafe.Add(a, uint32(O)+116))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+24)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(O)+70)))
	ca = dF
	c = dE
	aV = base.B2i32(uint32(dG) < uint32(dF))
	g = dG
	goto I
J:
	if aV != 0 {
		e = O
		aY = ca
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 84065
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25227700
	aW = d + 48
	aX = 11
	goto K
L:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, aW)
	a = m.M
	b = m.StepsLeft
	dH = 1
	gh = m.G1
	if gh == dH {
		k = aW
		l = Q
		n = aX
		o = J
		p = c
		q = aV
		r = A
		s = an
		t = ao
		u = ap
		v = g
		w = aq
		x = ar
		y = as
		z = dH
		goto a
	}
	goto M
O:
	gk = int32(*(*int8)(unsafe.Add(a, uint32(e)+68)))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dJ = dI + g<<1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+1)))
	av = gq
	aw = dI
	T = gm
	f = gk
	ax = gl
	R = gn
	i = base.B2i32(0 <= gp)
	goto P
Q:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 2) != 0 {
		goto cJ
	}
	aZ = aY
cK:
	gv = m.G1
	if gv != 0 {
		goto cL
	}
	if aZ != 0 {
		fr = e
		fs = Q
		ft = aZ
		fu = J
		fv = c
		fw = av
		fx = A
		fy = aw
		fz = T
		fA = f
		fB = g
		fC = ax
		fD = R
		fE = i
		goto cD
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dL = gw
	dM = gx
cM:
	cb = dM
	a0 = dL
	goto R
cJ:
	m.StepsLeft = b - 1
	gt = Fn2751(m, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = e
		l = Q
		n = aY
		o = J
		p = c
		q = av
		r = A
		s = aw
		t = T
		u = f
		v = g
		w = ax
		x = R
		y = i
		z = 2
		goto a
	}
	aZ = gt
	goto cK
cL:
	dL = aw
	dM = aZ
	goto cM
S:
	dN = ax << 8
	dO = R + T&(dN|av)
	a1 = base.B2i32(uint32(a0+cb&65535) <= uint32(dO))
	E = dO
	cc = dN
	goto T
U:
	if a1 != 0 {
		a3 = a1
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 84072
	*(*int32)(unsafe.Add(a, uint32(d))) = 25227700
	a2 = 11
	goto V
W:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, d)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		k = e
		l = Q
		n = a2
		o = J
		p = c
		q = E
		r = A
		s = a0
		t = T
		u = f
		v = g
		w = cc
		x = R
		y = i
		z = 3
		goto a
	}
	goto X
Z:
	dP = 0
	dQ = Q & 2
	a4 = base.B2i32(dQ == dP)
	a5 = dP
	B = dQ
	goto aa
ab:
	if a4 != 0 {
		cf = a4
		aB = a3
		C = a5
		goto m
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a6 = base.B2i32(gF == 0)
	goto ac
ad:
	if a6 != 0 {
		a9 = a6
		ba = a3
		cd = a5
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = gI
	a7 = gH
	az = 1
	goto ae
af:
	m.StepsLeft = b - 1
	gK = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		k = e
		l = ay
		n = a7
		o = J
		p = c
		q = E
		r = A
		s = az
		t = T
		u = f
		v = g
		w = B
		x = R
		y = i
		z = 4
		goto a
	}
	a8 = gK
	goto ag
ah:
	gN = *(*int32)(unsafe.Add(a, uint32(A)+40))
	aA = base.I32_div_u_s(gN<<1, int32(3))
	gO = base.B2i32(aA < ay+a8+2)
	if aA < ay+a8+2 {
		a9 = gO
		ba = aA
		cd = az
		goto l
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dS = base.B2i32(dR != 1)
	if dR != 1 {
		cf = dS
		aB = aA
		C = az
		goto m
	}
	dT = dS
	dU = aA
	goto ai
aj:
	ce = cd
	goto ak
al:
	m.StepsLeft = b - 1
	gR = Fn2631(m, e)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		k = e
		l = a9
		n = ba
		o = J
		p = c
		q = E
		r = A
		s = ce
		t = T
		u = f
		v = g
		w = B
		x = R
		y = i
		z = 5
		goto a
	}
	bb = gR
	goto am
an:
	dV = gT
	goto ao
ap:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bc = gV
	H = e + 116
	goto aq
ar:
	if bc != 0 {
		ck = bc
		be = aB
		goto n
	}
	gX = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(gX)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	gZ = gY & 241
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(gZ)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dW != 0 {
		cg = dW
		ch = aB
		goto e
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	g0 = base.B2i32(aa == 0)
	if aa == 0 {
		cg = g0
		ch = aa
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(H)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+8)))
	g2 = base.B2i32(dX == 0)
	if dX == 0 {
		cg = g2
		ch = aa
		goto e
	}
	dY = aa - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+70)) = uint16(dY)
	ck = dY
	be = aa
	goto n
e:
	ci = cg
	cj = ch
	goto as
at:
	m.StepsLeft = b - 1
	g4 = Fn2711(m, e)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		k = e
		l = ci
		n = cj
		o = J
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = R
		y = i
		z = 6
		goto a
	}
	bd = g4
	goto au
av:
	dZ = g6
	goto aw
ax:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bf = base.B2i32(d0&32 == 0)
	D = d0
	goto ay
az:
	if bf != 0 {
		cs = bf
		ct = be
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cl != 0 {
		goto cN
	}
	d1 = cl
cO:
	d2 = D & 223
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(d2)
	d3 = d2
	d4 = d1
cP:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
	cs = d3
	ct = d4
	goto o
s:
	bh = cm
	bi = aC
	goto aA
cN:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aC = cl
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != aC {
		goto cR
	}
cS:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if bg != 0 {
		aC = bg
		goto cQ
	}
	ha = base.B2i32(e == 0)
	if e == 0 {
		d3 = ha
		d4 = bg
		goto cP
	}
	d1 = bg
	goto cO
cR:
	if cm == 0 {
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	if g9 == cm {
		goto s
	}
	goto cS
aB:
	d5 = 0
	hc = m.G1
	if hc == 2 {
		goto cT
	}
	d6 = bi
	aD = bh
	cn = e
	d7 = d5
cU:
	hl = m.G1
	if hl == 2 {
		goto cV
	}
	bk = d5
cW:
	I = d6
	d8 = d7
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs != 0 {
		goto cY
	}
	bl = base.B2i32(I == cn)
cZ:
	ht = m.G1
	if ht == 0 {
		goto c0
	}
	aE = bl
c1:
	hw = m.G1
	if hw == 0 {
		goto c2
	}
	co = aE
c3:
	hz = m.G1
	eb = 0
	if base.B2i32(hz == eb)|base.B2i32(bk == eb) != 0 {
		goto c4
	}
	aF = co
c5:
	hC = m.G1
	if aF != 0 {
		goto c6
	}
	ec = 1
c7:
	if ec != 0 {
		goto c8
	}
c9:
	hI = m.G1
	if hI == 0 {
		goto da
	}
	cp = aF
db:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bk == 2) != 0 {
		goto dc
	}
dd:
	bm = cp
f:
	hN = m.G1
	if hN == 0 {
		goto de
	}
df:
	hO = m.G1
	if hO == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hY = m.G1
	if hY == 1 {
		k = e
		l = bh
		n = bi
		o = J
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 7
		goto a
	}
	aG = bo
	goto aC
cT:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bj)))
	hi = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	d6 = hh
	aD = hk
	cn = hi
	d7 = hj
	goto cU
g:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = cr
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = I
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cq
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	bo = 0
	goto d
cV:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bk = hr
	goto cW
cY:
	bl = d8
	goto cZ
c0:
	if bl != 0 {
		bm = bl
		goto f
	}
	if aD != 0 {
		goto dh
	}
di:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aE = hv
	goto c1
dh:
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+64))
	hu = base.B2i32(d9 != aD)
	if d9 != aD {
		bm = hu
		goto f
	}
	goto di
c2:
	switch aE {
	case 0, 2:
	default:
		cp = aE
		goto db
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if hx&64 != 0 {
		goto dj
	}
	ea = base.B2i32(aE != 2)
	if ea == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
dl:
	co = ea
	goto c3
dj:
	bo = 2835
	goto d
dk:
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(hy)
	goto dl
c4:
	m.StepsLeft = b - 1
	hA = Fn2631(m, I)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		cq = co
		cr = 0
		goto g
	}
	aF = hA
	goto c5
c6:
	ec = hC
	goto c7
c8:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bk == 1) != 0 {
		goto dm
	}
dn:
	hF = m.G1
	if hF == 0 {
		goto do
	}
	goto c9
dm:
	m.StepsLeft = b - 1
	Fn2632(m, I)
	a = m.M
	b = m.StepsLeft
	ed = 1
	hE = m.G1
	if hE == ed {
		cq = aF
		cr = ed
		goto g
	}
	goto dn
do:
	hG = 3
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(hG)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	ee = hH & 241
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(ee)
	bm = ee
	goto f
da:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	hK = hJ & 241
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(hK)
	bo = aF
	goto d
dc:
	m.StepsLeft = b - 1
	Fn2632(m, I)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		cq = cp
		cr = 2
		goto g
	}
	goto dd
de:
	ef = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ef != 0 {
		I = ef
		d8 = bm
		goto cX
	}
	goto df
dg:
	bo = 0
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aG
	if aG != 0 {
		F = aG
		goto b
	}
	goto aE
aF:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if h1 != 0 {
		goto h
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+11)))
	if h2 == 0 {
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	lE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	if eg != 0 {
		goto dp
	}
h:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ia = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+28)))
	ac = ia
	bp = base.B2i32(ib&4 == 0)
	P = cu
	goto aG
dp:
	ab = eg
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if h6&16 == 0 {
		goto i
	}
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	if h8 != h3 {
		goto i
	}
	lF = *(*int64)(unsafe.Add(a, uint32(ab)+32))
	if lF != lE {
		goto i
	}
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(h9)
i:
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if eh != 0 {
		ab = eh
		goto dq
	}
	goto h
aH:
	if bp != 0 {
		ad = ac
		cy = bp
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(P)+24))
	cv = base.B2i32(uint32(ei) < uint32(ej))
	if uint32(ei) < uint32(ej) {
		ad = ac
		cy = cv
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	el = base.B2i32(ek == 0)
	if ek == 0 {
		er = el
		es = cv
		goto aV
	}
	bq = el
	cw = cv
	goto aI
aJ:
	m.StepsLeft = b - 1
	ie = Fn2285(m, P)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		k = e
		l = bq
		n = cw
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 8
		goto a
	}
	cx = ie
	goto aK
aL:
	em = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	if em != 0 {
		F = em
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	ij = *(*int32)(unsafe.Add(a, uint32(ad)+168))
	ae = base.B2i32(uint32(en) <= uint32(ij))
	br = en
	goto aM
aN:
	eo = ik
	goto aO
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(h == 9) != 0 {
		goto dr
	}
	cz = br
ds:
	io = m.G1
	if io == 0 {
		cB = ae
		aH = cz
		goto p
	}
	cA = cz
	goto aQ
dr:
	m.StepsLeft = b - 1
	im = Fn2286(m, P)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		k = e
		l = ae
		n = br
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 9
		goto a
	}
	cz = im
	goto ds
aR:
	m.StepsLeft = b - 1
	iq = Fn2287(m, P)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		k = e
		l = ae
		n = cA
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 10
		goto a
	}
	ep = iq
	goto aS
aT:
	eq = is
	goto aU
aW:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bs = d + 80
	bt = iu
	goto aX
aY:
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, c, E, bs)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		k = e
		l = bs
		n = bt
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 11
		goto a
	}
	goto aZ
a0:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	iy = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bu = base.B2i32(et == iy)
	bv = 0
	af = et
	goto a1
a2:
	if bu != 0 {
		ev = bu
		cC = bv
		goto a6
	}
	bw = d + 80
	goto a3
a4:
	m.StepsLeft = b - 1
	iB = Fn2752(m, c, E, bw)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		k = e
		l = bw
		n = bv
		o = af
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 12
		goto a
	}
	eu = iB
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cC
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	bx = iE
	by = d + 108
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2753(m, c, g, bx, by)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		k = e
		l = bx
		n = by
		o = af
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 13
		goto a
	}
	goto ba
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cD != 0 {
		F = cD
		goto b
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bz = iI
	cE = cD
	goto bc
bd:
	if bz != 0 {
		j = e
		eU = bz
		eV = cE
		ak = af
		al = E
		am = A
		X = H
		goto bN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(H)))
	iK = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	G = ew
	aI = base.B2i32(0 <= iK)
	goto be
bf:
	ex = iL
	goto bg
bh:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 14) != 0 {
		goto dt
	}
	bA = aI
du:
	iP = m.G1
	if bA != 0 {
		goto dv
	}
	ey = 1
dw:
	if ey == 0 {
		F = bA
		goto b
	}
	ez = bA
	goto bi
dt:
	m.StepsLeft = b - 1
	iN = Fn2751(m, G)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		k = e
		l = G
		n = aI
		o = af
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 14
		goto a
	}
	bA = iN
	goto du
dv:
	ey = iP
	goto dw
bj:
	iR = *(*int32)(unsafe.Add(a, uint32(G)+64))
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(G)+24)))
	eA = 1
	eB = iR + iS<<(uint(eA)%32)
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eB-2))))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(G)+26)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eB-eA))))
	eC = iU & (iT<<8 | iV)
	cF = eC
	bB = base.B2i32(3 < uint32(eC))
	goto bk
bl:
	if bB != 0 {
		U = e
		cG = cF
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 84163
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25227700
	bC = d + 16
	bD = 11
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, bC)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		k = bC
		l = G
		n = bD
		o = bB
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 15
		goto a
	}
	goto bo
bq:
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(U)+68)))
	if f < i1-1 {
		goto dx
	}
	eD = H
dy:
	i2 = *(*int32)(unsafe.Add(a, uint32(eD)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(G)+76))
	bE = i5
	V = i4 + cG
	ag = i3
	goto br
dx:
	eD = f<<2 + U + 124
	goto dy
bs:
	m.StepsLeft = b - 1
	i7 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, G, V)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		k = U
		l = G
		n = bE
		o = V
		p = c
		q = ag
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 16
		goto a
	}
	Y = i7
	goto bt
bu:
	ja = *(*int32)(unsafe.Add(a, uint32(A)+84))
	jb = *(*int32)(unsafe.Add(a, uint32(G)+72))
	bF = jb
	ah = ja
	goto bv
bw:
	cH = 0
	jd = m.G1
	if jd == 2 {
		goto dz
	}
	S = bF
	eE = cH
	eF = cH
dA:
	jl = m.G1
	if jl == 2 {
		goto dB
	}
	bG = cH
dC:
	js = m.G1
	if js == 0 {
		goto dD
	}
	bH = eE
	ai = eF
dE:
	jv = m.G1
	if jv == 0 {
		goto dF
	}
	cJ = bH
	cK = ai
dG:
	jw = m.G1
	eK = 0
	if base.B2i32(jw == eK)|base.B2i32(bG == eK) != 0 {
		goto dH
	}
	cL = S
dI:
	jz = m.G1
	if jz == 0 {
		goto dJ
	}
	aj = cL
	cM = cJ
	W = cK
t:
	jA = m.G1
	if jA == 0 {
		goto dK
	}
	bI = cM
dL:
	jC = m.G1
	jD = m.G1
	if jD != 0 {
		goto dM
	}
	if bI != 0 {
		eQ = bI
		goto dN
	}
	eL = *(*int32)(unsafe.Add(a, uint32(W)+156))
	jE = *(*int32)(unsafe.Add(a, uint32(W)+168))
	bJ = eL
	eM = base.B2i32(uint32(eL) <= uint32(jE))
dO:
	if eM != 0 {
		goto dP
	}
	eN = 1
dQ:
	if eN != 0 {
		goto dR
	}
	cO = aj
dS:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(bG == 2) != 0 {
		goto dT
	}
	eP = bJ
dU:
	eQ = eP
dN:
	jM = m.G1
	if jM == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	jW = m.G1
	if jW == 1 {
		k = U
		l = G
		n = Y
		o = V
		p = c
		q = ag
		r = bF
		s = C
		t = ah
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 17
		goto a
	}
	aK = aJ
	goto bx
dz:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 12
	jh = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(cI)))
	jj = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	S = ji
	eE = jj
	eF = jk
	goto dA
j:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cS
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cP
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cR
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 12
	aJ = 0
	goto c
dB:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	bG = jr
	goto dC
dD:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+28)))
	ju = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bH = base.B2i32(jt&4 == 0)
	ai = ju
	goto dE
dF:
	if bH != 0 {
		aj = S
		cM = bH
		W = ai
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	eH = *(*int32)(unsafe.Add(a, uint32(S)+24))
	eI = base.B2i32(uint32(eG) < uint32(eH))
	if uint32(eG) < uint32(eH) {
		aj = S
		cM = eI
		W = ai
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if eJ != 0 {
		cJ = eI
		cK = eJ
		goto dG
	}
	aJ = 0
	goto c
dH:
	m.StepsLeft = b - 1
	jx = Fn2285(m, S)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		cP = S
		cQ = cJ
		cR = cK
		cS = 0
		goto j
	}
	cL = jx
	goto dI
dJ:
	aJ = cL
	goto c
dK:
	jB = *(*int32)(unsafe.Add(a, uint32(W)+44))
	bI = jB
	goto dL
dM:
	bJ = bI
	eM = W
	goto dO
dP:
	eN = jC
	goto dQ
dR:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(bG == 1) != 0 {
		goto dW
	}
	cN = aj
dX:
	jI = m.G1
	if jI == 0 {
		goto dY
	}
	cO = cN
	goto dS
dW:
	m.StepsLeft = b - 1
	jG = Fn2286(m, aj)
	a = m.M
	b = m.StepsLeft
	eO = 1
	jH = m.G1
	if jH == eO {
		cP = aj
		cQ = bJ
		cR = W
		cS = eO
		goto j
	}
	cN = jG
	goto dX
dY:
	aJ = cN
	goto c
dT:
	m.StepsLeft = b - 1
	jK = Fn2287(m, cO)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		cP = cO
		cQ = bJ
		cR = W
		cS = 2
		goto j
	}
	eP = jK
	goto dU
dV:
	aJ = eQ
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aK
	goto bz
bA:
	if aK != 0 {
		eS = V
		cV = aK
		goto bG
	}
	eR = 4
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bK = Y - base.B2i32(jZ == 2) + eR
	bL = V - eR
	goto bB
bC:
	m.StepsLeft = b - 1
	j1 = Fn2758(m, c, g, bL, bK, ah, ag)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		k = U
		l = G
		n = Y
		o = bK
		p = c
		q = ag
		r = bL
		s = C
		t = ah
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 18
		goto a
	}
	cU = j1
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cU
	goto bF
bH:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+24)))
	bM = j5 - 1
	bN = d + 108
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2753(m, G, bM, Y, bN)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		k = U
		l = G
		n = Y
		o = bM
		p = c
		q = bN
		r = cV
		s = C
		t = ah
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 19
		goto a
	}
	goto bK
bL:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cW != 0 {
		F = cW
		goto b
	}
	eT = cW
	goto bM
bO:
	ka = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+40))
	eW = kb << 1
	kc = *(*int32)(unsafe.Add(a, uint32(j)+116))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+20))
	bO = base.B2i32(kd*3 <= eW)
	bP = eW
	goto bP
bQ:
	eX = ke
	goto bR
bS:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(h == 20) != 0 {
		goto dZ
	}
	bQ = bP
d0:
	ki = m.G1
	if bQ != 0 {
		goto d1
	}
	eY = 1
d2:
	if eY == 0 {
		F = bQ
		goto b
	}
	bR = bQ
	goto bT
dZ:
	m.StepsLeft = b - 1
	kg = Fn2756(m, j)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		k = j
		l = bO
		n = bP
		o = ak
		p = c
		q = al
		r = am
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 20
		goto a
	}
	bQ = kg
	goto d0
d1:
	eY = ki
	goto d2
bU:
	kk = int32(*(*int8)(unsafe.Add(a, uint32(j)+68)))
	bS = base.B2i32(kk <= f)
	goto bV
bW:
	if bS != 0 {
		fg = bS
		c9 = bR
		b4 = ak
		b5 = al
		b6 = am
		goto cm
	}
	km = *(*int32)(unsafe.Add(a, uint32(j)+116))
	bT = km
	goto bX
bY:
	ko = m.G1
	if ko == 2 {
		goto d3
	}
	cX = bT
d4:
	kv = m.G1
	if kv == 2 {
		goto d5
	}
	eZ = 0
d6:
	kC = m.G1
	if kC == 0 {
		goto d7
	}
	cY = cX
d8:
	kG = m.G1
	e0 = 0
	if base.B2i32(kG == e0)|base.B2i32(eZ == e0) != 0 {
		goto d9
	}
k:
	kS = m.G1
	if kS == 1 {
		k = j
		l = bT
		n = bR
		o = ak
		p = c
		q = al
		r = am
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 21
		goto a
	}
	goto bZ
d3:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	cX = ku
	goto d4
ea:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	e1 = 4
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + e1
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = cY
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + e1
	goto k
d5:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	eZ = kB
	goto d6
d7:
	aL = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+28)))
	if kD&32 == 0 {
		cY = aL
		goto d8
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	kE = *(*int32)(unsafe.Add(a, uint32(bU)+144))
	*(*int32)(unsafe.Add(a, uint32(bU)+144)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	*(*int32)(unsafe.Add(a, uint32(bU)+128)) = kF - 1
	goto k
d9:
	m.StepsLeft = b - 1
	Fn2247(m, cY)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto ea
	}
	goto k
b0:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+68)))
	e2 = kU - 1
	*(*uint8)(unsafe.Add(a, uint32(j)+68)) = uint8(e2)
	e3 = base.I32_extend8_s(e2)
	bV = e3
	bW = base.B2i32(e3 <= f)
	goto b1
b2:
	if bW != 0 {
		c3 = bV
		c4 = bW
		c5 = ak
		c6 = al
		c7 = am
		goto cf
	}
	e4 = bV
	bX = j + 120
	goto b3
b5:
	e6 = c0 - 1
	*(*uint8)(unsafe.Add(a, uint32(j)+68)) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(bX+cZ<<2)))
	bZ = e7
	aM = e6
	aN = base.B2i32(e7 == 0)
	goto b6
b7:
	if aN != 0 {
		c1 = bZ
		aQ = aM
		c2 = aN
		b1 = bY
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+28)))
	if kY&32 == 0 {
		b0 = aO
		goto b8
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(aP)+144))
	*(*int32)(unsafe.Add(a, uint32(aP)+144)) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = e8
	kZ = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	e9 = kZ - 1
	*(*int32)(unsafe.Add(a, uint32(aP)+128)) = e9
	c1 = e9
	aQ = aM
	c2 = e8
	b1 = aP
	goto r
b9:
	m.StepsLeft = b - 1
	Fn2247(m, b0)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		k = j
		l = b0
		n = aM
		o = bX
		p = c
		q = aN
		r = bY
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 22
		goto a
	}
	goto ca
cb:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+68)))
	fa = k3
	goto cc
cd:
	b2 = base.I32_extend8_s(aQ)
	fb = base.B2i32(f < b2)
	if f < b2 {
		cZ = b2
		c0 = aQ
		e5 = fb
		bY = b1
		goto b4
	}
	fc = b2
	fd = fb
	goto ce
cg:
	fe = *(*int32)(unsafe.Add(a, uint32(c3<<2+j+120)))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = fe
	c8 = fe
	goto ch
ci:
	m.StepsLeft = b - 1
	k7 = Fn2756(m, j)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		k = j
		l = c8
		n = c4
		o = c5
		p = c
		q = c6
		r = c7
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 23
		goto a
	}
	b3 = k7
	goto cj
ck:
	ff = k9
	goto cl
cn:
	fh = 0
	fi = base.B2i32(C == fh)
	if fi != fh {
		aR = fi
		goto co
	}
	lb = 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(lb)
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(fj) <= uint32(g) {
		goto eb
	}
	fk = 1
ec:
	fl = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fk
	F = fl
	goto b
eb:
	lc = fj - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+70)) = uint16(lc)
	fk = -1
	goto ec
cp:
	m.StepsLeft = b - 1
	le = Fn2713(m, j)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		k = j
		l = aR
		n = c9
		o = b4
		p = c
		q = b5
		r = b6
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 24
		goto a
	}
	aS = le
	goto cq
cr:
	fm = aR
	goto cs
ct:
	fn = lg
	goto cu
cv:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(h == 25) != 0 {
		goto ed
	}
ee:
	lk = m.G1
	if lk == 0 {
		goto ef
	}
eg:
	goto cw
ed:
	m.StepsLeft = b - 1
	Fn2632(m, j)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		k = j
		l = aR
		n = aS
		o = b4
		p = c
		q = b5
		r = b6
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 25
		goto a
	}
	goto ee
ef:
	ll = 3
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ll)
	goto eg
cx:
	if aS != 16 {
		goto eh
	}
	fo = 0
ei:
	F = fo
	goto b
eh:
	fo = aS
	goto ei
cz:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 84056
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25227700
	b7 = d - -64
	b8 = 11
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, b7)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		k = b7
		l = da
		n = b8
		o = db
		p = dc
		q = dd
		r = de
		s = df
		t = dg
		u = dh
		v = di
		w = dj
		x = dk
		y = dl
		z = 26
		goto a
	}
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 84069
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25227700
	dm = d + 32
	dn = 11
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, dm)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		k = dm
		l = fs
		n = dn
		o = fu
		p = fv
		q = fw
		r = fx
		s = fy
		t = fz
		u = fA
		v = fB
		w = fC
		x = fD
		y = fE
		z = 27
		goto a
	}
	goto cH
cI:
	m.G0 = d + 112
	m.StepsLeft = b
	return F
}
func Fn2970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, fd, fe, ff, fg, fh, C, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, c, I, c2, c3, bW, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, am, bX, aG, bY, fB, fC, fD int32
	var fE, fF, fG, fH, h, fI, fJ, de, fK, bZ, d, fL, a8, b0, ad, b1 int32
	var b2, df, dg, dh, fM, b3, b4, fN, di, dj, dk, an, fO, fP, dl, aH int32
	var fQ, dm, ae, fR, dn, do, fS, aI, aJ, aK, fT, fU, a9, ao, ap, aq int32
	var f, J, k, ar, V, af, i, as, fV, dp, fW, ba, fX, dq, dr, fY int32
	var fZ, b5, f0, ds, b6, f1, dt, du, bb, g, j, f2, dv, f3, dw, f4 int32
	var f5, f6, f7, bc, f8, dx, f9, ga, gb, gc, gd, bd, l, ge, gf, dy int32
	var W, ag, dz, dA, dB, gg, dC, dD, aL, aM, at, gh, dE, b7, dF, gi int32
	var aN, b8, be, dG, gj, gk, gl, au, b9, bf, ca, cb, dH, gm, cc, cd int32
	var ce, cf, cg, ch, ci, cj, gn, gp, gq, bg, bh, bi, bj, gr, ck, ah int32
	var P, K, E, gs, gt, aO, dI, gu, bk, gv, dJ, gw, gx, cl, gy, gz int32
	var ai, gA, aP, gB, gC, gD, dK, gE, gF, dL, dM, dN, cm, cn, gG, gH int32
	var dO, av, aj, gI, gJ, gK, dP, dQ, dR, co, cp, gL, gM, dS, bl, bm int32
	var bn, gN, bo, gO, gP, bp, bq, G, gQ, gR, gS, br, bs, gT, gU, gV int32
	var R, gW, dT, aQ, X, gX, gY, gZ, g0, L, g1, g2, g3, cq, aR, bt int32
	var g4, g5, g6, g7, bu, cr, aS, g8, g9, aT, ha, dU, hb, dV, dW, cs int32
	var hc, hd, he, bv, hf, hg, dX, dY, e, hh, hi, hj, S, Q, hk, bw int32
	var hl, hm, hn, ho, hp, aU, hq, hr, hs, ht, hu, T, aV, dZ, ct, bx int32
	var hv, hw, hx, hy, hz, hA, hB, cu, hC, hD, by, hE, d0, hF, d1, d2 int32
	var cv, hG, d3, hH, hI, d4, Y, hJ, cw, hK, hL, cx, d5, d6, d7, hM int32
	var d8, d9, cy, bz, ea, hN, hO, hP, eb, hQ, bA, bB, ec, ed, hR, hS int32
	var ee, hT, ef, hU, cz, hV, hW, aW, eg, eh, ei, ej, ek, el, hX, hY int32
	var hZ, h0, h1, h2, aX, h3, h4, h5, h6, h7, em, h8, en, eo, h9, ep int32
	var eq, ia, bC, H, aY, ib, er, ic, id, ie, cA, ig, bD, ih, es, aw int32
	var et, eu, ev, ew, ii, ex, ey, ij, cB, ik, il, im, in, io, cC, ez int32
	var ip, bE, aZ, Z, iq, eA, ir, is, it, cD, iu, bF, iv, eB, a0, eC int32
	var eD, eE, eF, iw, ix, cE, iy, bG, U, eG, eH, iz, iA, iB, cF, iC int32
	var bH, iD, iE, ax, eI, eJ, eK, iF, iG, eL, iH, ay, eM, eN, iI, iJ int32
	var iK, cG, iL, bI, iM, eO, iN, a1, eP, eQ, eR, cH, iO, iP, a2, iQ int32
	var eS, eT, cI, cJ, cK, bJ, iR, a3, iS, iT, iU, iV, iW, az, iX, iY int32
	var iZ, i0, i1, i2, aa, ak, bK, eU, eV, eW, i3, i4, i5, i6, i7, i8 int32
	var i9, bL, ja, bM, jb, jc, jd, je, eX, jf, a4, bN, bO, eY, jg, eZ int32
	var jh, e0, e1, ji, jj, cL, jk, bP, jl, e2, jm, aA, e3, e4, jn, jo int32
	var bQ, jp, e5, jq, jr, js, cM, jt, e6, ju, cN, cO, cP, jv, jw, jx int32
	var jy, jz, jA, aB, jB, jC, jD, jE, jF, jG, bR, jH, aC, ab, e7, ac int32
	var e8, aD, jI, jJ, jK, cQ, cR, cS, cT, jL, jM, bS, cU, cV, cW, cX int32
	var jN, jO, jP, bT, bU, a5, a6, a7, jQ, jR, e9, jS, fa, jT, jU, cY int32
	var fb, jV, jW, jX, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, jY, jZ, j0, j1, j2, j3, D, j4, j5, j6 int32
	var j7, N, j8, cZ, fc, c0, aE, c1, bV, aF, al, O, B int64
	F = 0
	fd = m.G1
	if fd == 2 {
		goto u
	}
	c = l0
	I = l1
	c2 = F
	c3 = F
	bW = F
	c4 = F
	c5 = F
	c6 = F
	c7 = F
	c8 = F
	c9 = F
	da = F
	db = F
	dc = F
	dd = F
	am = F
	N = 0
	bX = F
	aG = F
	bY = F
v:
	fB = m.G1
	if fB == 2 {
		goto w
	}
	h = F
x:
	fI = m.G1
	if fI == 0 {
		goto y
	}
	bZ = c2
	d = c4
z:
	fL = m.G1
	if fL == 0 {
		goto A
	}
	a9 = bZ
	ao = c3
	ap = bW
	aq = c5
	f = c6
	J = c7
	k = c8
	ar = c9
	V = da
	af = db
	i = dc
	as = dd
B:
	fV = m.G1
	if fV == 0 {
		goto C
	}
	ba = a9
D:
	fX = m.G1
	dq = 0
	if base.B2i32(fX == dq)|base.B2i32(h == dq) != 0 {
		goto E
	}
	b5 = ba
F:
	f0 = m.G1
	if b5 != 0 {
		goto G
	}
	ds = 1
H:
	if ds == 0 {
		goto b
	}
	b6 = b5
j:
	f1 = m.G1
	if f1 == 0 {
		goto I
	}
	bb = b6
	g = bX
	j = bY
J:
	f2 = m.G1
	if bb != 0 {
		goto K
	}
	dv = 1
L:
	if dv != 0 {
		goto M
	}
N:
	f6 = m.G1
	if f6 == 0 {
		goto O
	}
	bc = bb
P:
	f8 = m.G1
	if bc != 0 {
		goto Q
	}
	dx = 1
R:
	if dx != 0 {
		goto S
	}
T:
	gc = m.G1
	if gc == 0 {
		goto U
	}
	bd = bc
	l = aG
V:
	ge = m.G1
	if ge == 0 {
		goto W
	}
	dy = bd
	W = ao
X:
	ag = dy
	dz = ap
	dA = aq
	dB = am
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = m.G1
	if gg == 0 {
		goto Z
	}
	aL = dz
	aM = dA
	at = dB
aa:
	gh = m.G1
	if gh == 0 {
		goto ab
	}
	cg = ag
	ch = aL
	ci = aM
	cj = at
ac:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(h == 3) != 0 {
		goto ad
	}
ae:
	gq = m.G1
	if gq == 0 {
		goto b
	}
	bg = cg
	bh = ch
	bi = ci
	bj = cj
k:
	gr = m.G1
	if gr == 0 {
		goto af
	}
	ck = bg
	ah = W
	P = bh
	K = bi
	E = bj
l:
	gs = m.G1
	gt = m.G1
	if gt != 0 {
		goto ag
	}
	aO = g & 96
ah:
	if aO != 0 {
		goto ai
	}
	dI = 1
aj:
	if dI != 0 {
		goto ak
	}
	dR = aO
	co = ah
	cp = J
	c1 = N
al:
	gL = m.G1
	if gL != 0 {
		goto am
	}
	gM = base.B2i32(g&64 == 0)
	if g&64 == 0 {
		bp = gM
		bq = co
		G = cp
		aF = c1
		goto f
	}
	dS = 25233968
an:
	bl = co
	bm = cp
	bV = c1
	bn = dS
m:
	gN = m.G1
	if gN == 0 {
		goto ao
	}
	bo = bn
ap:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
ar:
	bp = bo
	bq = bl
	G = bm
	aF = bV
f:
	gQ = m.G1
	if gQ == 0 {
		goto as
	}
	br = bp
	bs = bq
at:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(h == 8) != 0 {
		goto au
	}
	R = br
av:
	gW = m.G1
	if gW == 0 {
		goto aw
	}
	aQ = I
	X = bs
ax:
	gX = m.G1
	if gX == 0 {
		goto ay
	}
	al = aF
az:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 9) != 0 {
		goto aA
	}
	L = P
aB:
	g1 = m.G1
	if g1 == 0 {
		goto aC
	}
	aR = aQ
	bt = R
aD:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(h == 10) != 0 {
		goto aE
	}
aF:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(h == 11) != 0 {
		goto aG
	}
aH:
	bu = aR
	cr = bt
	aS = L
	O = al
n:
	g8 = m.G1
	if g8 == 0 {
		goto aI
	}
	aT = cr
aJ:
	ha = m.G1
	if ha == 0 {
		goto aK
	}
	cs = bu
aL:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 12) != 0 {
		goto aM
	}
	bv = aT
aN:
	hf = m.G1
	if hf == 0 {
		goto aO
	}
	dX = cs
aP:
	dY = dX
	e = bv
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	S = dY
	Q = k
aS:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 13) != 0 {
		goto aT
	}
aU:
	h7 = m.G1
	if h7 == 0 {
		goto aV
	}
	bC = X
	H = aS
	aY = K
aW:
	ib = m.G1
	if aY != 0 {
		goto aX
	}
	er = 1
aY:
	if er != 0 {
		goto aZ
	}
	bD = bC
a0:
	ih = m.G1
	if ih == 0 {
		goto a1
	}
	et = bD
	eu = aY
a2:
	ev = et
	ew = eu
a3:
	ii = m.G1
	if ii == 0 {
		goto a4
	}
	bE = ev
	aZ = ew
	Z = i
a5:
	iq = m.G1
	if aZ != 0 {
		goto a6
	}
	eA = 1
a7:
	if eA != 0 {
		goto a8
	}
	bF = bE
a9:
	iv = m.G1
	if iv == 0 {
		goto ba
	}
	eC = bF
	eD = aZ
bb:
	eE = eC
	eF = eD
bc:
	iw = m.G1
	ix = m.G1
	if ix != 0 {
		goto bd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+108))
	iy = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bG = cE
	U = cE + 2
	eG = base.B2i32(cE < iy)
be:
	if eG != 0 {
		goto bf
	}
	eH = 1
bg:
	if eH != 0 {
		goto bh
	}
	bH = bG
bi:
	iD = m.G1
	if iD == 0 {
		goto bj
	}
	eJ = bH
bk:
	eK = eJ
bl:
	iF = m.G1
	iG = m.G1
	if iG != 0 {
		goto bm
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+108))
	iH = *(*int32)(unsafe.Add(a, uint32(e)+112))
	ay = eL
	eM = base.B2i32(eL < iH)
bn:
	if eM != 0 {
		goto bo
	}
	eN = 1
bp:
	if eN != 0 {
		goto bq
	}
	bI = e
br:
	iM = m.G1
	if iM == 0 {
		goto bs
	}
	eP = bI
	eQ = ay
bt:
	eR = eP
	cH = eQ
bu:
	iO = m.G1
	if iO == 0 {
		goto bv
	}
	cK = eR
	bJ = cH
bw:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(h == 18) != 0 {
		goto bx
	}
by:
	jF = m.G1
	if jF == 0 {
		goto bz
	}
	bR = cK
bA:
	jH = m.G1
	if jH == 0 {
		goto bB
	}
	bS = S
	cU = bR
	cV = bJ
	cW = H
	cX = f
bC:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(h == 19) != 0 {
		goto bD
	}
bE:
	jP = m.G1
	if jP == 0 {
		goto b
	}
	bT = bS
	bU = cU
	a5 = cV
	a6 = cW
	a7 = cX
g:
	jQ = m.G1
	if jQ == 0 {
		goto bF
	}
	cY = bT
	fb = bU
bG:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 20) != 0 {
		goto bH
	}
b:
	jX = m.G1
	if jX == 0 {
		goto bI
	}
bJ:
	m.StepsLeft = b
	return
u:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 84
	fh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(C)))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fp = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fq = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fr = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fs = *(*int32)(unsafe.Add(a, uint32(C)+44))
	ft = *(*int32)(unsafe.Add(a, uint32(C)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(C)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(C)+56))
	fw = *(*int32)(unsafe.Add(a, uint32(C)+60))
	j7 = *(*int64)(unsafe.Add(a, uint32(C)+64))
	fx = *(*int32)(unsafe.Add(a, uint32(C)+72))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+76))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+80))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = fi
	I = fA
	c2 = fj
	c3 = fk
	bW = fl
	c4 = fm
	c5 = fn
	c6 = fo
	c7 = fp
	c8 = fq
	c9 = fr
	da = fs
	db = ft
	dc = fu
	dd = fv
	am = fw
	N = j7
	bX = fx
	aG = fy
	bY = fz
	goto v
a:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = A
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = w
	*(*int64)(unsafe.Add(a, uint32(D)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = z
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 84
	m.StepsLeft = b
	return
w:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	h = fH
	goto x
y:
	fJ = m.G0
	de = fJ - 112
	m.G0 = de
	fK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = fK
	d = de
	goto z
A:
	if bZ != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+268))
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	if b1 == 0 {
		goto bK
	}
	b2 = b0 + 12
	df = -1
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = df + 1
	dh = *(*int32)(unsafe.Add(a, uint32(b2)))
	fM = base.B2i32(b1 != dh)
	if b1 != dh {
		b2 = b2 + 16
		df = dg
		goto bL
	}
	b3 = fM
	b4 = dg
bM:
	fN = *(*int32)(unsafe.Add(a, uint32(ad)))
	di = fN + 16
	dj = 4
	dk = *(*int32)(unsafe.Add(a, uint32(b0+b4<<(uint(dj)%32))))
	an = 0
	fO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fP = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	dl = fO + fP*12
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(dl-dj))))
	fQ = base.B2i32(aH == an)
	if aH == an {
		aI = fQ
		aJ = b3
		aK = an
		goto c
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+43)))
	if dm != 0 {
		aI = dm
		aJ = b3
		aK = an
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	fR = base.B2i32(ae == 0)
	if ae == 0 {
		aI = fR
		aJ = ae
		aK = an
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	do = base.B2i32(dn < aH)
	if dn < aH {
		aI = do
		aJ = ae
		aK = an
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ae+aH<<4-8)))
	aI = do
	aJ = ae
	aK = fS
c:
	m.StepsLeft = b - 1
	fT = Fn2417(m, a8, di, dk)
	a = m.M
	b = m.StepsLeft
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+388))
	a9 = base.B2i32(fU == 0)
	ao = aI
	ap = aJ
	aq = b0
	f = b4
	J = aK
	k = a8
	ar = ad
	V = dk
	af = di
	i = fT
	as = dl
	goto B
bK:
	b3 = bW
	b4 = -32768
	goto bM
C:
	if a9 != 0 {
		b6 = a9
		goto j
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+201)))
	if dp != 0 {
		b6 = dp
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = fW
	goto D
E:
	dr = 0
	m.StepsLeft = b - 1
	fY = Fn2991(m, c, 26, V, ba, dr)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		n = I
		o = ba
		p = ao
		q = ap
		r = aq
		s = f
		t = J
		u = k
		v = i
		w = am
		B = N
		x = bX
		y = aG
		z = bY
		A = dr
		goto a
	}
	b5 = fY
	goto F
G:
	ds = f0
	goto H
I:
	dt = as - 2
	du = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	bb = base.B2i32(du&1 == 0)
	g = du
	j = dt
	goto J
K:
	dv = f2
	goto L
M:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(h == 1) != 0 {
		goto bN
	}
bO:
	f5 = m.G1
	if f5 == 0 {
		goto b
	}
	goto N
bN:
	m.StepsLeft = b - 1
	Fn2254(m, c, 25233909, 0)
	a = m.M
	b = m.StepsLeft
	dw = 1
	f4 = m.G1
	if f4 == dw {
		n = I
		o = bb
		p = ao
		q = ap
		r = aq
		s = f
		t = J
		u = k
		v = i
		w = am
		B = N
		x = g
		y = aG
		z = j
		A = dw
		goto a
	}
	goto bO
O:
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bc = base.B2i32(f7 == 0)
	goto P
Q:
	dx = f8
	goto R
S:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 2) != 0 {
		goto bP
	}
bQ:
	gb = m.G1
	if gb == 0 {
		goto b
	}
	goto T
bP:
	m.StepsLeft = b - 1
	Fn2254(m, c, 25233941, 0)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		n = I
		o = bc
		p = ao
		q = ap
		r = aq
		s = f
		t = J
		u = k
		v = i
		w = am
		B = N
		x = g
		y = aG
		z = j
		A = 2
		goto a
	}
	goto bQ
U:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	bd = gd & 128
	l = as - 12
	goto V
W:
	if bd != 0 {
		ck = bd
		ah = ao
		P = ap
		K = aq
		E = am
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l)))
	dy = 0
	W = gf
	goto X
Z:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[29]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+W))))
	aL = dD
	aM = dC
	at = base.B2i32(dC != dD)
	goto aa
ab:
	if at == 0 {
		goto bR
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[30]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[30]))))
	gi = base.B2i32(b7 == dF)
	if b7 == dF {
		bg = ag
		bh = gi
		bi = b7
		bj = at
		goto k
	}
	aN = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[31]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aN+W))))
	dG = base.B2i32(b8 != be)
	if dG == 0 {
		goto bT
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[30]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[30]))))
	if gk == gl {
		goto o
	}
	au = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[32]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(au+W))))
	ca = base.B2i32(b9 != bf)
	if ca == 0 {
		goto bV
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[30]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[30]))))
	gm = base.B2i32(cb != dH)
	if cb != dH {
		ck = au
		ah = W
		P = gm
		K = cb
		E = ca
		goto l
	}
bW:
	au = au + 1
	goto bU
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = 25292900
	cg = cc
	ch = cd
	ci = ce
	cj = cf
	goto ac
bR:
	dE = base.B2i32(aL == 0)
	if aL == 0 {
		cc = ag
		cd = dE
		ce = aM
		cf = at
		goto h
	}
	bg = ag
	bh = dE
	bi = aM
	bj = at
	goto k
o:
	aN = aN + 1
	goto bS
bT:
	gj = base.B2i32(be == 0)
	if be == 0 {
		cc = aN
		cd = gj
		ce = b8
		cf = dG
		goto h
	}
	goto o
bV:
	if bf != 0 {
		goto bW
	}
	cc = au
	cd = bf
	ce = b9
	cf = ca
	goto h
ad:
	m.StepsLeft = b - 1
	Fn2254(m, c, 25204623, d)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		n = I
		o = cg
		p = W
		q = ch
		r = ci
		s = f
		t = J
		u = k
		v = i
		w = cj
		B = N
		x = g
		y = l
		z = j
		A = 3
		goto a
	}
	goto ae
af:
	ag = bg + 1
	dz = bh
	dA = bi
	dB = bj
	goto Y
ag:
	aO = ck
	goto ah
ai:
	dI = gs
	goto aj
ak:
	gu = m.G1
	if gu == 0 {
		goto bX
	}
	bk = aO
bY:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(h == 4) != 0 {
		goto bZ
	}
	cl = bk
b0:
	gy = m.G1
	if gy == 0 {
		goto b1
	}
	ai = cl
b2:
	gA = m.G1
	if gA == 0 {
		goto b3
	}
	aP = ah
b4:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 5) != 0 {
		goto b5
	}
b6:
	gD = m.G1
	if gD == 0 {
		cm = aP
		cn = J
		c0 = N
		goto b7
	}
	dK = aP
b8:
	gE = m.G1
	if gE == 0 {
		goto b9
	}
	dM = dK
	dN = J
	fc = N
ca:
	cm = dM
	cn = dN
	c0 = fc
b7:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(h == 6) != 0 {
		goto cb
	}
cc:
	dO = ai
	av = cm
	aj = cn
	aE = c0
cd:
	gI = m.G1
	if gI == 0 {
		goto ce
	}
	dR = dO
	co = av
	cp = aj
	c1 = aE
	goto al
bX:
	if J != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
		bk = d + 108
		goto bY
	}
	dO = aO
	av = ah
	aj = 0
	aE = N
	goto cd
bZ:
	dJ = 1
	m.StepsLeft = b - 1
	gw = Fn2458(m, k, J, dJ, 65, bk)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == dJ {
		n = I
		o = bk
		p = ah
		q = P
		r = K
		s = f
		t = J
		u = k
		v = i
		w = E
		B = N
		x = g
		y = l
		z = j
		A = 4
		goto a
	}
	cl = gw
	goto b0
b1:
	if cl != 0 {
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ai = gz
	goto b2
b3:
	if ai != 0 {
		dK = ah
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 25182736
	aP = d + 96
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25370814, aP)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		n = I
		o = ai
		p = aP
		q = P
		r = K
		s = f
		t = J
		u = k
		v = i
		w = E
		B = N
		x = g
		y = l
		z = j
		A = 5
		goto a
	}
	goto b6
b9:
	j8 = int64(*(*uint16)(unsafe.Add(a, uint32(ai)+16)))
	cZ = int64(1) << (uint(j8) % 64) & -6148914691236517206
	gF = base.B2i32(cZ == 0)
	if cZ == 0 {
		goto cf
	}
	dL = 0
cg:
	dM = gF
	dN = dL
	fc = cZ
	goto ca
cf:
	dL = J
	goto cg
cb:
	m.StepsLeft = b - 1
	Fn2322(m, ai)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		n = I
		o = ai
		p = cm
		q = P
		r = K
		s = f
		t = cn
		u = k
		v = i
		w = E
		B = c0
		x = g
		y = l
		z = j
		A = 6
		goto a
	}
	goto cc
ce:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+33)))
	if gJ&64 == 0 {
		goto p
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if gK == 0 {
		goto p
	}
	if aj != 0 {
		bl = av
		bm = aj
		bV = aE
		bn = 25256948
		goto m
	}
p:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(as-8))))
	dQ = base.B2i32(dP&15 == 0)
	if dP&15 == 0 {
		bp = dQ
		bq = av
		G = aj
		aF = aE
		goto f
	}
	if aj != 0 {
		bp = dQ
		bq = av
		G = aj
		aF = aE
		goto f
	}
	bl = av
	bm = 0
	bV = aE
	bn = 25315396
	goto m
am:
	dS = dR
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bn
	bo = d + 80
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25370814, bo)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		n = I
		o = bo
		p = bl
		q = P
		r = K
		s = f
		t = bm
		u = k
		v = i
		w = E
		B = bV
		x = g
		y = l
		z = j
		A = 7
		goto a
	}
	goto ar
as:
	gR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(I)))
	br = gS
	bs = gR
	goto at
au:
	m.StepsLeft = b - 1
	gU = Fn3195(m, k, br, bs)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		n = I
		o = br
		p = bs
		q = P
		r = K
		s = f
		t = G
		u = k
		v = i
		w = E
		B = aF
		x = g
		y = l
		z = j
		A = 8
		goto a
	}
	R = gU
	goto av
aw:
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	aQ = base.B2i32(dT == 0)
	X = dT
	goto ax
ay:
	if aQ != 0 {
		bu = aQ
		cr = R
		aS = P
		O = aF
		goto n
	}
	al = base.I64_extend_i32_s(R) + 1
	goto az
aA:
	m.StepsLeft = b - 1
	gZ = Fn2210(m, k, al)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		n = aQ
		o = R
		p = X
		q = P
		r = K
		s = f
		t = G
		u = k
		v = i
		w = E
		B = al
		x = g
		y = l
		z = j
		A = 9
		goto a
	}
	L = gZ
	goto aB
aC:
	g2 = base.B2i32(L == 0)
	if L == 0 {
		bu = g2
		cr = R
		aS = L
		O = al
		goto n
	}
	if R != 0 {
		goto ch
	}
ci:
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(R+L))) = uint8(g3)
	cq = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	aR = d + 48
	bt = cq
	goto aD
ch:
	base.MemoryCopy(m, L, X, R)
	goto ci
aE:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25311973, aR)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		n = aR
		o = bt
		p = X
		q = L
		r = K
		s = f
		t = G
		u = k
		v = i
		w = E
		B = al
		x = g
		y = l
		z = j
		A = 10
		goto a
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2212(m, k, L)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		n = aR
		o = bt
		p = X
		q = L
		r = K
		s = f
		t = G
		u = k
		v = i
		w = E
		B = al
		x = g
		y = l
		z = j
		A = 11
		goto a
	}
	goto aH
aI:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = g9
	goto aJ
aK:
	if aT != 0 {
		dY = bu
		e = aT
		goto aQ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dU == 0 {
		goto cj
	}
	dW = dU
ck:
	cs = dW
	goto aL
cj:
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	dV = hb | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(dV)
	dW = dV
	goto ck
aM:
	m.StepsLeft = b - 1
	hd = Fn2410(m, c)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		n = cs
		o = aT
		p = X
		q = aS
		r = K
		s = f
		t = G
		u = k
		v = i
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 12
		goto a
	}
	bv = hd
	goto aN
aO:
	hg = base.B2i32(bv == 0)
	if bv == 0 {
		goto b
	}
	dX = hg
	goto aP
aR:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	hj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	S = hj
	Q = hi
	goto aS
aT:
	bw = 0
	hl = m.G1
	if hl == 2 {
		goto cl
	}
	T = c
	aV = i
	dZ = bw
	ct = bw
	bx = bw
cm:
	hv = m.G1
	if hv == 2 {
		goto cn
	}
	cu = bw
co:
	hC = m.G1
	if hC == 0 {
		goto cp
	}
	by = dZ
cq:
	hE = m.G1
	if hE == 0 {
		goto cr
	}
	cv = by
cs:
	hG = m.G1
	d3 = 0
	if base.B2i32(hG == d3)|base.B2i32(cu == d3) != 0 {
		goto ct
	}
	d4 = cv
cu:
	Y = d4
cv:
	hJ = m.G1
	if hJ == 0 {
		goto cw
	}
	cy = T
	bz = ct
	ea = bx
cx:
	hN = m.G1
	hO = m.G1
	if hO != 0 {
		goto cy
	}
	if cy != 0 {
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(Y)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	bA = eb
	bB = hP
	ec = base.B2i32(eb < hQ)
cz:
	if ec != 0 {
		goto cA
	}
	ed = 1
cB:
	if ed != 0 {
		goto cC
	}
	cz = bA
cD:
	hV = m.G1
	if hV == 0 {
		goto cE
	}
d:
	h6 = m.G1
	if h6 == 1 {
		n = S
		o = e
		p = X
		q = aS
		r = K
		s = f
		t = G
		u = Q
		v = i
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 13
		goto a
	}
	goto aU
cl:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 20
	hp = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(aU)))
	hr = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	T = hq
	aV = hu
	dZ = hr
	ct = hs
	bx = ht
	goto cm
q:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = el
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = eh
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = ej
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = ek
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 20
	goto d
cn:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	cu = hB
	goto co
cp:
	hD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	by = hD
	goto cq
cr:
	if by != 0 {
		Y = by
		goto cv
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+112))
	if d0 == 0 {
		goto cF
	}
	d2 = d0
cG:
	cv = d2
	goto cs
cF:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(T)+27)))
	d1 = hF | 128
	*(*uint16)(unsafe.Add(a, uint32(T)+27)) = uint16(d1)
	d2 = d1
	goto cG
ct:
	m.StepsLeft = b - 1
	hH = Fn2410(m, T)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		eh = T
		ei = cv
		ej = ct
		ek = bx
		el = 0
		goto q
	}
	d4 = hH
	goto cu
cw:
	cw = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	if cw == 0 {
		goto cH
	}
	hK = *(*int32)(unsafe.Add(a, uint32(T)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+16))
	cx = hL + 12
	d5 = -1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = d5 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	hM = base.B2i32(cw != d7)
	if cw != d7 {
		cx = cx + 16
		d5 = d6
		goto cI
	}
	d8 = d6
	d9 = hM
cJ:
	cy = base.B2i32(Y == 0)
	bz = d8
	ea = d9
	goto cx
cH:
	d8 = -32768
	d9 = bx
	goto cJ
cy:
	bA = cy
	bB = ea
	ec = aV
	goto cz
cA:
	ed = hN
	goto cB
cC:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(cu == 1) != 0 {
		goto cK
	}
	ef = bA
cL:
	hU = m.G1
	if hU == 0 {
		goto d
	}
	cz = ef
	goto cD
cK:
	m.StepsLeft = b - 1
	hS = Fn2425(m, Y, 148, bB, bz, 0)
	a = m.M
	b = m.StepsLeft
	ee = 1
	hT = m.G1
	if hT == ee {
		eh = bA
		ei = Y
		ej = bz
		ek = bB
		el = ee
		goto q
	}
	ef = hS
	goto cL
cE:
	*(*int32)(unsafe.Add(a, uint32(Y)+108)) = cz + 1
	hW = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	aW = hW + cz*20
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = eg
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aW))) = 148
	goto d
aV:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if em == 0 {
		goto cM
	}
	eo = em - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(eo)
	h9 = *(*int32)(unsafe.Add(a, uint32(eo&255<<2+c)+132))
	ep = h9
cN:
	eq = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bC = eq
	H = ep
	aY = base.B2i32(eq < ia)
	goto aW
cM:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	en = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = en
	ep = en
	goto cN
aX:
	er = ib
	goto aY
aZ:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(h == 14) != 0 {
		goto cO
	}
	cA = bC
cP:
	ig = m.G1
	if ig == 0 {
		ev = cA
		ew = aY
		goto a3
	}
	bD = cA
	goto a0
cO:
	m.StepsLeft = b - 1
	id = Fn2425(m, e, 100, f, H, 2)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		n = S
		o = e
		p = bC
		q = H
		r = aY
		s = f
		t = G
		u = Q
		v = i
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 14
		goto a
	}
	cA = id
	goto cP
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bD + 1
	es = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aw = es + bD*20
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aw))) = 100
	et = aw
	eu = es
	goto a2
a4:
	ex = 1
	ey = ex << (uint(f) % 32)
	ij = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = int32(int64(ey) | int64(ij))
	if f == ex {
		cC = i
		goto r
	}
	cB = f << 4
	ik = *(*int32)(unsafe.Add(a, uint32(e)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+16))
	im = *(*int32)(unsafe.Add(a, uint32(cB+il)+4))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(im)+9)))
	if in == 0 {
		cC = cB
		goto r
	}
	io = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = int32(int64(io) | int64(ey))
	cC = cB
r:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ip = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bE = ez
	aZ = base.B2i32(ez < ip)
	Z = cC
	goto a5
a6:
	eA = iq
	goto a7
a8:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(h == 15) != 0 {
		goto cQ
	}
	cD = bE
cR:
	iu = m.G1
	if iu == 0 {
		eE = cD
		eF = aZ
		goto bc
	}
	bF = cD
	goto a9
cQ:
	m.StepsLeft = b - 1
	is = Fn2425(m, e, 87, H, -2, 0)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		n = S
		o = e
		p = bE
		q = H
		r = aZ
		s = f
		t = G
		u = Q
		v = Z
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 15
		goto a
	}
	cD = is
	goto cR
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bF + 1
	eB = *(*int32)(unsafe.Add(a, uint32(e)+104))
	a0 = eB + bF*20
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4294967294
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a0))) = 87
	eC = a0
	eD = eB
	goto bb
bd:
	bG = eE
	U = eF
	eG = Z
	goto be
bf:
	eH = iw
	goto bg
bh:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(h == 16) != 0 {
		goto cS
	}
	cF = bG
cT:
	iC = m.G1
	if iC == 0 {
		eK = cF
		goto bl
	}
	bH = cF
	goto bi
cS:
	m.StepsLeft = b - 1
	iA = Fn2425(m, e, 60, H, U, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		n = S
		o = e
		p = bG
		q = H
		r = U
		s = f
		t = G
		u = Q
		v = Z
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 16
		goto a
	}
	cF = iA
	goto cT
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bH + 1
	iE = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ax = iE + bH*20
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eI
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eI
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ax))) = 60
	eJ = ax
	goto bk
bm:
	ay = eK
	eM = U
	goto bn
bo:
	eN = iF
	goto bp
bq:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(h == 17) != 0 {
		goto cU
	}
	cG = e
cV:
	iL = m.G1
	if iL == 0 {
		eR = cG
		cH = ay
		goto bu
	}
	bI = cG
	goto br
cU:
	m.StepsLeft = b - 1
	iJ = Fn2425(m, e, 101, f, 2, 3)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		n = S
		o = e
		p = ay
		q = H
		r = U
		s = f
		t = G
		u = Q
		v = Z
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 17
		goto a
	}
	cG = iJ
	goto cV
bs:
	*(*int32)(unsafe.Add(a, uint32(bI)+108)) = ay + 1
	eO = ay * 20
	iN = *(*int32)(unsafe.Add(a, uint32(bI)+104))
	a1 = eO + iN
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 12884901890
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(a1))) = 101
	eP = a1
	eQ = eO
	goto bt
bv:
	iP = base.B2i32(H == 0)
	if H == 0 {
		cI = iP
		cJ = cH
		goto s
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	iQ = base.B2i32(7 < uint32(a2))
	if 7 < uint32(a2) {
		cI = a2
		cJ = iQ
		goto s
	}
	eS = a2 + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(eS)
	eT = a2<<2 + c
	*(*int32)(unsafe.Add(a, uint32(eT)+132)) = H
	cI = eT
	cJ = eS
s:
	cK = cI
	bJ = cJ
	goto bw
bx:
	a3 = 0
	iS = m.G1
	if iS == 2 {
		goto cW
	}
	aa = c
	ak = f
	bK = 3
	eU = a3
	eV = a3
	eW = a3
cX:
	i3 = m.G1
	if i3 == 2 {
		goto cY
	}
	bL = a3
cZ:
	ja = m.G1
	if ja != 0 {
		goto c0
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bM == 0 {
		goto e
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aa)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(jc+ak<<4)+12))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+108))
	jf = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	a4 = bM
	bN = eX
	bO = je + 1
	eY = base.B2i32(eX < jf)
c1:
	jg = m.G1
	eZ = 0
	if eY&base.B2i32(jg == eZ) == eZ {
		goto c2
	}
	bP = a4
c3:
	jl = m.G1
	if jl == 0 {
		goto c4
	}
	e3 = bP
c5:
	e4 = e3
c6:
	jn = m.G1
	if jn == 0 {
		goto c7
	}
	bQ = e4
c8:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(bL == 1) != 0 {
		goto c9
	}
da:
	jr = m.G1
	if jr == 0 {
		goto db
	}
	cM = aa
dc:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(bL == 2) != 0 {
		goto dd
	}
e:
	jE = m.G1
	if jE == 1 {
		n = S
		o = cK
		p = bJ
		q = H
		r = U
		s = f
		t = G
		u = Q
		v = Z
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 18
		goto a
	}
	goto by
cW:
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
	aa = iX
	ak = iY
	bK = iZ
	eU = i0
	eV = i2
	eW = i1
	goto cX
i:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = cP
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = bN
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 24
	goto e
cY:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	bL = i9
	goto cZ
c0:
	a4 = eU
	bN = eV
	bO = eW
	eY = a3
	goto c1
c2:
	jh = m.G1
	e0 = 0
	if base.B2i32(jh == e0)|base.B2i32(bL == e0) != 0 {
		goto de
	}
	cL = a4
df:
	jk = m.G1
	if jk == 0 {
		e4 = cL
		goto c6
	}
	bP = cL
	goto c3
de:
	e1 = 1
	m.StepsLeft = b - 1
	ji = Fn2425(m, a4, 101, ak, e1, bO)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == e1 {
		cN = aa
		cO = a4
		cP = 0
		goto i
	}
	cL = ji
	goto df
c4:
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(bP)+108)) = bN + e2
	jm = *(*int32)(unsafe.Add(a, uint32(bP)+104))
	aA = jm + bN*20
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aA))) = 101
	e3 = aA
	goto c5
c7:
	jo = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bQ = jo
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn3012(m, bQ, ak, 0, bK)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	jq = m.G1
	if jq == e5 {
		cN = aa
		cO = bQ
		cP = e5
		goto i
	}
	goto da
db:
	if ak == 1 {
		goto e
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cM = js
	goto dc
dd:
	e6 = 1
	m.StepsLeft = b - 1
	Fn3012(m, cM, e6, 0, bK)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == e6 {
		cN = cM
		cO = bQ
		cP = 2
		goto i
	}
	goto e
bz:
	jG = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	bR = jG
	goto bA
bB:
	if bR != 0 {
		cQ = bR
		cR = bJ
		cS = H
		cT = f
		goto t
	}
	aC = as - 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	e7 = base.B2i32(ab&15 == 0)
	ac = Q & 96
	if ac != 0 {
		goto dg
	}
	e8 = 1
dh:
	if e8 == 0 {
		cQ = ac
		cR = e7
		cS = aC
		cT = ab
		goto t
	}
	aD = S & 65536
	jI = base.B2i32(aD == 0)
	if aD == 0 {
		bT = jI
		bU = ac
		a5 = aD
		a6 = aC
		a7 = ab
		goto g
	}
	jJ = base.B2i32(ac == 0)
	if ac == 0 {
		bT = jJ
		bU = ac
		a5 = aD
		a6 = aC
		a7 = ab
		goto g
	}
	jK = base.B2i32(ab&240 == 16)
	if ab&240 == 16 {
		bT = jK
		bU = ac
		a5 = aD
		a6 = aC
		a7 = ab
		goto g
	}
	cQ = ac
	cR = aD
	cS = aC
	cT = ab
t:
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	jM = jL | 32
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(jM)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	bS = d + 16
	cU = cQ
	cV = cR
	cW = cS
	cX = cT
	goto bC
dg:
	e8 = e7
	goto dh
bD:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25369238, bS)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		n = bS
		o = cU
		p = cV
		q = cW
		r = U
		s = cX
		t = G
		u = Q
		v = Z
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 19
		goto a
	}
	goto bE
bF:
	if a5 == 0 {
		goto b
	}
	if G == 0 {
		goto b
	}
	if uint32(a7) < 32 {
		goto b
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	e9 = 32
	jS = jR | e9
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(jS)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	jT = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jT
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	jU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fa)>>2)&60)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jU
	cY = d + e9
	fb = fa
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25360657, cY)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		n = cY
		o = fb
		p = a5
		q = a6
		r = U
		s = a7
		t = G
		u = Q
		v = Z
		w = E
		B = O
		x = g
		y = l
		z = j
		A = 20
		goto a
	}
	goto b
bI:
	m.G0 = d + 112
	goto bJ
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, y, D, a1, q, d, ab, E, a2, F, a3, ac, ad, G, a4 int64
	var h, ae, c, H, af, ag, I, a5, i, ah, J, ai, aj, K, a6, j int64
	var ak, L, al, N, a7, k, O int64
	var a8, am, a9, an, P, ao, ba, ap, r, aq, bb, ar, bc, as, Q, at int32
	var bd, au, s, av, be, aw, bf, ax, R, ay, bg, az, aA, bh, z, aB int32
	var S, l, t, aC, bi, aD, bj, aE, T, aF, bk, aG, bl, e, aH, bm int32
	var bn, U, A, aI, V, n, u, aJ, bo, aK, bp, aL, W, aM, bq, aN int32
	var br, f, aO, bs, v, B, aP, X, o, w, aQ, bt, aR, bu, aS, Y int32
	var aT, bv, aU, bw, g, aV, bx, Z, x, aW, by, aX, bz, aY, aa, aZ int32
	var bA, a0 int32
	p = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a8 != 179 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == a9 {
		y = 1
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if an < 2 {
		goto g
	}
	P = l0 + 12
	C = 1
	ao = an - 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if am == ba {
		y = int64(1) << (uint(C) % 64)
		goto h
	}
	ap = ao - 1
	if ap != 0 {
		P = P + 4
		C = C + 1
		ao = ap
		goto s
	}
g:
	y = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto t
	}
	d = y
u:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aA&4096 != 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		c = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB <= 0 {
		c = d
		goto a
	}
	S = 0
	ac = 0
	l = aB
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(z+8+S<<4)))
	if t == 0 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi != 168 {
		goto i
	}
	if aC&32 != 0 {
		goto i
	}
	ad = 1
	aD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD == bj {
		h = ad
		e = l
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE < 2 {
		goto z
	}
	T = l0 + 12
	G = ad
	aF = aE - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if aD == bk {
		goto B
	}
	aG = aF - 1
	if aG != 0 {
		T = T + 4
		G = G + 1
		aF = aG
		goto A
	}
	h = 0
	e = l
b:
	ae = h | ac
	aH = S + 1
	if aH < e {
		S = aH
		ac = ae
		l = e
		goto x
	}
	c = d | ae
a:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bm - 169 {
	case 0, 3:
		goto C
	default:
		O = c
	}
j:
	m.StepsLeft = b
	return O
t:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bb != 168 {
		goto k
	}
	if aq&32 != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == bc {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 2 {
		q = p
		goto f
	}
	Q = l0 + 12
	D = 1
	at = as - 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ar == bd {
		goto F
	}
	au = at - 1
	if au != 0 {
		Q = Q + 4
		D = D + 1
		at = au
		goto E
	}
	q = p
f:
	d = y | q
	goto u
k:
	if aq&8454144 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a1 = Fn3338(m, l0, r)
	a = m.M
	b = m.StepsLeft
	q = a1
	goto f
D:
	q = 1
	goto f
F:
	q = int64(1) << (uint(D) % 64)
	goto f
G:
	q = p
	goto f
v:
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if be != 168 {
		goto l
	}
	if av&32 != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == bf {
		goto H
	}
	ab = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ax < 2 {
		F = ab
		goto m
	}
	R = l0 + 12
	E = 1
	ay = ax - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if aw == bg {
		goto J
	}
	az = ay - 1
	if az != 0 {
		R = R + 4
		E = E + 1
		ay = az
		goto I
	}
	F = ab
m:
	c = d | F
	goto a
l:
	if av&8454144 != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn3338(m, l0, s)
	a = m.M
	b = m.StepsLeft
	F = a2
	goto m
H:
	c = d | 1
	goto a
J:
	c = int64(1)<<(uint(E)%64) | d
	goto a
w:
	if aA&64 != 0 {
		goto K
	}
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	a3 = Fn3356(m, l0, bh)
	a = m.M
	b = m.StepsLeft
	c = a3 | d
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto L
y:
	h = 0
	e = l
	goto b
i:
	if aC&8454144 != 0 {
		h = 0
		e = l
		goto b
	}
	m.StepsLeft = b - 1
	a4 = Fn3338(m, l0, t)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	h = a4
	e = bl
	goto b
z:
	h = 0
	e = l
	goto b
B:
	h = int64(1) << (uint(G) % 64)
	e = l
	goto b
C:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bn&1 == 0 {
		O = c
		goto j
	}
	H = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if A == 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI <= 0 {
		v = U
		J = p
		goto n
	}
	V = 0
	n = aI
	af = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(A+8+V<<4)))
	if u == 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bo != 168 {
		goto o
	}
	if aJ&32 != 0 {
		goto o
	}
	ag = 1
	aK = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK == bp {
		i = ag
		f = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aL < 2 {
		goto P
	}
	W = l0 + 12
	I = ag
	aM = aL - 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if aK == bq {
		goto R
	}
	aN = aM - 1
	if aN != 0 {
		W = W + 4
		I = I + 1
		aM = aN
		goto Q
	}
	i = 0
	f = n
c:
	ah = i | af
	aO = V + 1
	if aO < f {
		V = aO
		n = f
		af = ah
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	v = bs
	J = ah
n:
	B = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if B == 0 {
		Z = v
		L = H
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if aP <= 0 {
		Z = v
		L = H
		goto p
	}
	X = 0
	ai = H
	o = aP
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(B+8+X<<4)))
	if w == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bt != 168 {
		goto q
	}
	if aQ&32 != 0 {
		goto q
	}
	aj = 1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aR == bu {
		j = aj
		g = o
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS < 2 {
		goto U
	}
	Y = l0 + 12
	K = aj
	aT = aS - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aR == bv {
		goto W
	}
	aU = aT - 1
	if aU != 0 {
		Y = Y + 4
		K = K + 1
		aT = aU
		goto V
	}
	j = 0
	g = o
d:
	ak = j | ai
	aV = X + 1
	if aV < g {
		X = aV
		ai = ak
		o = g
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Z = bx
	L = ak
p:
	x = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if x == 0 {
		k = 0
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if by != 168 {
		goto r
	}
	if aW&32 != 0 {
		goto r
	}
	al = 1
	aX = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aX == bz {
		k = al
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY < 2 {
		k = 0
		goto e
	}
	aa = l0 + 12
	N = al
	aZ = aY - 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aX == bA {
		k = int64(1) << (uint(N) % 64)
		goto e
	}
	a0 = aZ - 1
	if a0 != 0 {
		aa = aa + 4
		N = N + 1
		aZ = a0
		goto X
	}
	k = 0
e:
	O = k | (L | J) | c
	goto j
M:
	v = U
	J = p
	goto n
O:
	i = 0
	f = n
	goto c
o:
	if aJ&8454144 != 0 {
		i = 0
		f = n
		goto c
	}
	m.StepsLeft = b - 1
	a5 = Fn3338(m, l0, u)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	i = a5
	f = br
	goto c
P:
	i = 0
	f = n
	goto c
R:
	i = int64(1) << (uint(I) % 64)
	f = n
	goto c
T:
	j = 0
	g = o
	goto d
q:
	if aQ&8454144 != 0 {
		j = 0
		g = o
		goto d
	}
	m.StepsLeft = b - 1
	a6 = Fn3338(m, l0, w)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	j = a6
	g = bw
	goto d
U:
	j = 0
	g = o
	goto d
W:
	j = int64(1) << (uint(K) % 64)
	g = o
	goto d
r:
	if aW&8454144 != 0 {
		k = 0
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn3338(m, l0, x)
	a = m.M
	b = m.StepsLeft
	k = a7
	goto e
}
func Fn3356(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, H, I, ap, Q, j, y, aq, bn, ar, bo, as, R, at, bp int32
	var au, bq, e, av, J, aw, S, k, z, ax, br, ay, bs, az, T, aA int32
	var bt, aB, bu, f, aC, K, aD, U, l, A, aE, bv, aF, bw, aG, V int32
	var aH, bx, aI, by, g, aJ, B, aK, bz, aL, bA, aM, W, aN, bB, aO int32
	var C, aP, bC, aQ, bD, aR, X, aS, bE, aT, bF, Y, w, aU, bG, bH int32
	var bI, c, D, aV, bJ, aW, bK, aX, Z, aY, bL, aZ, bM, n, a0, L int32
	var a1, aa, o, E, a2, bN, a3, bO, a4, ab, a5, bP, a6, bQ, h, a7 int32
	var a8, bR, a9 int32
	var N, ba, bb, ac, bS, p, bc, ad, x, bd, be, ae, bT, q, bf, af int64
	var bg, bh, ag, bU, r, bi, ah, ai, bV, s, bj, aj, bW, t, ak, al int64
	var bX, am, O, an, bY, u, F, bk, bl, ao, bZ, v, bm, G, P int64
	if l1 == 0 {
		goto t
	}
	i = l0 + 12
	d = l1
	N = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		ad = N
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap <= 0 {
		ad = N
		goto i
	}
	Q = 0
	ba = 0
	j = ap
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(I+8+Q<<4)))
	if y == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bn != 168 {
		goto j
	}
	if aq&32 != 0 {
		goto j
	}
	bb = 1
	ar = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == bo {
		p = bb
		e = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 2 {
		goto x
	}
	R = i
	ac = bb
	at = as - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar == bp {
		goto z
	}
	au = at - 1
	if au != 0 {
		R = R + 4
		ac = ac + 1
		at = au
		goto y
	}
	p = 0
	e = j
a:
	bc = p | ba
	av = Q + 1
	if av < e {
		Q = av
		ba = bc
		j = e
		goto v
	}
	ad = bc | N
i:
	x = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if J == 0 {
		af = x
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw <= 0 {
		af = x
		goto k
	}
	S = 0
	bd = x
	k = aw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(J+8+S<<4)))
	if z == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br != 168 {
		goto l
	}
	if ax&32 != 0 {
		goto l
	}
	be = 1
	ay = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay == bs {
		q = be
		f = k
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az < 2 {
		goto C
	}
	T = i
	ae = be
	aA = az - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay == bt {
		goto E
	}
	aB = aA - 1
	if aB != 0 {
		T = T + 4
		ae = ae + 1
		aA = aB
		goto D
	}
	q = 0
	f = k
b:
	bf = q | bd
	aC = S + 1
	if aC < f {
		S = aC
		bd = bf
		k = f
		goto A
	}
	af = bf
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if K == 0 {
		ah = x
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if aD <= 0 {
		ah = x
		goto m
	}
	U = 0
	l = aD
	bg = x
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(K+8+U<<4)))
	if A == 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bv != 168 {
		goto n
	}
	if aE&32 != 0 {
		goto n
	}
	bh = 1
	aF = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == bw {
		r = bh
		g = l
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG < 2 {
		goto H
	}
	V = i
	ag = bh
	aH = aG - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if aF == bx {
		goto J
	}
	aI = aH - 1
	if aI != 0 {
		V = V + 4
		ag = ag + 1
		aH = aI
		goto I
	}
	r = 0
	g = l
c:
	bi = r | bg
	aJ = U + 1
	if aJ < g {
		U = aJ
		l = g
		bg = bi
		goto F
	}
	ah = bi
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		s = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bz != 168 {
		goto o
	}
	if aK&32 != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL == bA {
		s = 1
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM < 2 {
		s = 0
		goto d
	}
	W = i
	ai = 1
	aN = aM - 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	if aL == bB {
		s = int64(1) << (uint(ai) % 64)
		goto d
	}
	aO = aN - 1
	if aO != 0 {
		W = W + 4
		ai = ai + 1
		aN = aO
		goto K
	}
	s = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if C == 0 {
		t = 0
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bC != 168 {
		goto p
	}
	if aP&32 != 0 {
		goto p
	}
	bj = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bD {
		t = bj
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		t = 0
		goto e
	}
	X = i
	aS = aR - 1
	aj = bj
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == bE {
		t = int64(1) << (uint(aj) % 64)
		goto e
	}
	aT = aS - 1
	if aT != 0 {
		X = X + 4
		aS = aT
		aj = aj + 1
		goto L
	}
	t = 0
e:
	ak = t | (af | ad | ah | s)
	if H == 0 {
		P = ak
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if bF <= 0 {
		P = ak
		goto q
	}
	Y = 0
	al = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = H + 8 + Y*48
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	if aU&4 != 0 {
		goto N
	}
	c = aU
	am = al
O:
	if c&2048 == 0 {
		goto P
	}
	a0 = c
	F = am
Q:
	if a0&8 == 0 {
		G = F
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if L == 0 {
		G = F
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1 <= 0 {
		G = F
		goto h
	}
	aa = 0
	bk = 0
	o = a1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(L+8+aa<<4)))
	if E == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bN != 168 {
		goto r
	}
	if a2&32 != 0 {
		goto r
	}
	bl = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == bO {
		v = bl
		h = o
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a4 < 2 {
		goto T
	}
	ab = i
	ao = bl
	a5 = a4 - 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a3 == bP {
		goto V
	}
	a6 = a5 - 1
	if a6 != 0 {
		ab = ab + 4
		ao = ao + 1
		a5 = a6
		goto U
	}
	v = 0
	h = o
f:
	bm = v | bk
	a7 = aa + 1
	if a7 < h {
		aa = a7
		bk = bm
		o = h
		goto R
	}
	G = bm | F
h:
	a8 = Y + 1
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < bR {
		Y = a8
		al = G
		goto M
	}
	P = G
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a9 != 0 {
		d = a9
		N = P
		goto u
	}
	m.StepsLeft = b
	return P
t:
	m.StepsLeft = b
	return 0
w:
	p = 0
	e = j
	goto a
j:
	if aq&8454144 != 0 {
		p = 0
		e = j
		goto a
	}
	m.StepsLeft = b - 1
	bS = Fn3338(m, l0, y)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	p = bS
	e = bq
	goto a
x:
	p = 0
	e = j
	goto a
z:
	p = int64(1) << (uint(ac) % 64)
	e = j
	goto a
B:
	q = 0
	f = k
	goto b
l:
	if ax&8454144 != 0 {
		q = 0
		f = k
		goto b
	}
	m.StepsLeft = b - 1
	bT = Fn3338(m, l0, z)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	q = bT
	f = bu
	goto b
C:
	q = 0
	f = k
	goto b
E:
	q = int64(1) << (uint(ae) % 64)
	f = k
	goto b
G:
	r = 0
	g = l
	goto c
n:
	if aE&8454144 != 0 {
		r = 0
		g = l
		goto c
	}
	m.StepsLeft = b - 1
	bU = Fn3338(m, l0, A)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	r = bU
	g = by
	goto c
H:
	r = 0
	g = l
	goto c
J:
	r = int64(1) << (uint(ag) % 64)
	g = l
	goto c
o:
	if aK&8454144 != 0 {
		s = 0
		goto d
	}
	m.StepsLeft = b - 1
	bV = Fn3338(m, l0, B)
	a = m.M
	b = m.StepsLeft
	s = bV
	goto d
p:
	if aP&8454144 != 0 {
		t = 0
		goto e
	}
	m.StepsLeft = b - 1
	bW = Fn3338(m, l0, C)
	a = m.M
	b = m.StepsLeft
	t = bW
	goto e
N:
	bG = *(*int32)(unsafe.Add(a, uint32(w)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	bX = Fn3356(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	c = bI
	am = bX | al
	goto O
P:
	O = 0
	D = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if D == 0 {
		n = c
		u = O
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bJ != 168 {
		goto s
	}
	if aV&32 != 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == bK {
		goto W
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		n = c
		u = O
		goto g
	}
	an = 1
	Z = i
	aY = aX - 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aW == bL {
		goto Y
	}
	aZ = aY - 1
	if aZ != 0 {
		an = an + 1
		Z = Z + 4
		aY = aZ
		goto X
	}
	n = c
	u = O
g:
	a0 = n
	F = u | am
	goto Q
s:
	if aV&8454144 != 0 {
		n = c
		u = O
		goto g
	}
	m.StepsLeft = b - 1
	bY = Fn3338(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	n = bM
	u = bY
	goto g
W:
	n = c
	u = 1
	goto g
Y:
	n = c
	u = int64(1) << (uint(an) % 64)
	goto g
S:
	v = 0
	h = o
	goto f
r:
	if a2&8454144 != 0 {
		v = 0
		h = o
		goto f
	}
	m.StepsLeft = b - 1
	bZ = Fn3338(m, l0, E)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	v = bZ
	h = bQ
	goto f
T:
	v = 0
	h = o
	goto f
V:
	v = int64(1) << (uint(ao) % 64)
	h = o
	goto f
}
func Fn3397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	fA = Fn2900(m, g, 54, c, f)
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
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[34]))))
	if bx == cD {
		goto ch
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[30]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[30]))))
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[34]))))
	if bz == bA {
		goto ck
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[30]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[30]))))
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
	fY = Fn2210(m, e, 60)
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
	f2 = Fn3013(m, e, c, d4, d4)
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
	Fn2186(m, e, V)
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
	gb = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, _consts[36]))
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
	ge = Fn3013(m, e, c, d8, d8)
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
	gl = Fn3013(m, e, c, ed, ed)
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
	gr = Fn2210(m, bI, 52)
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
	Fn2254(m, g, 25359757, aU)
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
	Fn2186(m, bN, ad)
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
	g1 = Fn2210(m, bP, 72)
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
	Fn2186(m, bP, aX)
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
	hm = Fn2210(m, bQ, 52)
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
	Fn2254(m, g, 25359757, aY)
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
	Fn2186(m, bW, af)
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
	hV = Fn2210(m, bX, 72)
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
	Fn2186(m, bX, a1)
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
	iH = Fn2211(m, S, B, ds)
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
	Fn2431(m, S, B)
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
	Fn2186(m, S, a5)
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
	i7 = Fn3013(m, e, f, eL, eL)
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
	je = Fn2210(m, b3, 59)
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
	jh = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(v)+56)) = uint16(jh)
	ji = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn2254(m, g, 25359757, b5)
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
	jr = Fn2210(m, b7, 52)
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
	Fn2254(m, g, 25359757, ca)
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
	Fn2949(m, g, w)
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
	Fn2186(m, cd, ah)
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
	Fn2431(m, e, z)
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
	jR = Fn2210(m, cf, 52)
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
	Fn2254(m, g, 25359757, A)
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
	Fn2186(m, cl, aE)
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
	j7 = Fn2900(m, g, 54, c, x)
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
	ka = Fn2946(m, g, dr, G)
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
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, iF, iG, iH, iI, iJ, E, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var fc, b1, fd, dZ, fe, d0, ff, fg, fh, iT, iU, iV, iW, iX, iY, iZ int32
	var fi, i0, i1, fj, d1, d2, i2, fk, aO, af, aP, aQ, fl, Q, fm, fn int32
	var aR, aS, i3, fo, fp, aT, aU, ag, i4, fq, b2, fr, fs, ft, fu, fv int32
	var aV, ah, aW, aX, fw, R, fx, fy, aY, aZ, i5, fz, fA, a0, a1, ai int32
	var i6, fB, b3, fC, fD, fE, fF, fG, a2, aj, a3, a4, fH, S, fI, fJ int32
	var a5, a6, i7, fK, fL, a7, a8, ak, i8, fM, b4, fN, fO, fP, fQ, fR int32
	var a9, al, ba, bb, fS, T, fT, fU, bc, bd, i9, fV, fW, be, bf, am int32
	var ja, fX, b5, fY, fZ, f0, f1, f2, bg, an, bh, bi, f3, U, f4, f5 int32
	var bj, bk, jb, f6, f7, bl, bm, ao, jc, f8, b6, f9, ga, gb, gc, gd int32
	var i, ap, bn, h, ge, V, gf, gg, k, g, jd, gh, gi, bo, bp, aq int32
	var je, gj, b7, gk, gl, gm, gn, gp, ar, bq, gq, W, gr, gs, jf, gt int32
	var gu, br, bs, as, jg, gv, b8, gw, gx, gy, gz, gA, at, j, gB, X int32
	var gC, gD, jh, gE, gF, bt, bu, au, ji, gG, b9, gH, gI, gJ, gK, gL int32
	var bv, gM, N, gN, gO, jj, gP, gQ, av, aw, ax, jk, bw, jl, gR, jm int32
	var jn, jo, jp, jq, jr, js, bx, jt, ju, jv, jw, jx, jy, jz, gS, jA int32
	var jB, jC, gT, gU, jD, jE, jF, jG, jH, jI, jJ, jK, jL, gV, jM, jN int32
	var jO, jP, jQ, d3, jR, ca, jS, jT, gW, d4, jU, ay, gX, d5, d6, jV int32
	var d7, gY, jW, gZ, g0, d8, d9, ea, jX, g1, eb, cb, az, aA, jY, by int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, bz, j7, j8, j9, ka, kb, kc, kd int32
	var g2, ke, kf, kg, g3, g4, kh, ki, kj, kk, kl, km, kn, ko, kp, g5 int32
	var kq, kr, ks, kt, ku, ec, g6, kv, cc, kw, kx, g7, ed, ky, O, kz int32
	var cd, ee, bA, ce, kA, kB, g8, kC, cf, kD, kE, kF, cg, kG, g9, ha int32
	var ch, ci, cj, ck, cl, cm, kH, hb, P, hc, hd, aB, aC, kI, ef, aD int32
	var cn, eg, kJ, eh, he, kK, kL, hf, ei, ej, ek, kM, hg, kN, kO, hh int32
	var co, aE, kP, aF, aG, kQ, kR, kS, Y, kT, kU, cp, kV, kW, kX, kY int32
	var cq, kZ, k0, k1, k2, k3, hi, cr, cs, ct, cu, cv, cw, k4, hj, D int32
	var el, em, en, eo, k5, cx, k6, hk, k7, k8, k9, la, ep, lb, Z, hl int32
	var hm, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, lc, cI, hn, y, aa int32
	var ho, eq, er, es, et, ab, ld, hp, cJ, cK, le, hq, lf, lg, lh, hr int32
	var hs, bB, li, cL, eu, lj, lk, ht, bC, ll, lm, ln, lo, cM, hu, hv int32
	var hw, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, lp, cX, hx, z, G int32
	var hy, ev, ew, ex, ey, H, lq, hz, cY, cZ, lr, hA, ls, lt, lu, hB int32
	var hC, bD, lv, aH, bE, lw, lx, hD, bF, ly, lz, lA, lB, hE, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, lC, bG, hF, A, ac, hG, ez, eA int32
	var da, db, ad, lD, hH, dc, dd, lE, hI, lF, lG, lH, hJ, hK, aI, lI int32
	var de, eB, hL, hM, eC, lJ, lK, hN, bH, lL, lM, lN, lO, eD, hO, df int32
	var bI, aJ, bJ, aK, bK, bL, bM, bN, bO, aL, lP, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, lQ, dq, hP, B, I, hQ, eE, eF, eG, eH, J int32
	var lR, hR, dr, ds, lS, hS, lT, lU, lV, hT, hU, bP, lW, aM, bQ, lX int32
	var lY, hV, bR, lZ, l4, l5, l6, hW, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, l7, dD, hX, C, K, hY, eI, eJ, eK, eL, L, l8, hZ, dE int32
	var dF, l9, h0, ma, mb, mc, h1, h2, bS, md, aN, bT, me, mf, h3, bU int32
	var mg, mh, mi, mj, h4, eM, dG, eN, dH, eO, dI, eP, eQ, eR, dJ, mk int32
	var dK, dL, dM, dN, ml, h5, h6, f, c, d, e, mm, h7, h8, h9, ia int32
	var mn, ib, ic, mo, n, o, p, q, r, s, t, u, v, w, mp, mq int32
	var mr, ms, mt, mu, F, mv, mw, mx int32
	var my, id, bV, bW, bX, bY, bZ, l, ie, ig, mz, mA, eS, ih, ii, mB int64
	var mC, eT, mD, ij, dO, mE, ik, eU, il, mF, mG, eV, dP, im, in, dQ int64
	var io, eW, mH, mI, eX, dR, ip, iq, dS, ir, eY, mJ, mK, eZ, dT, is int64
	var it, dU, iu, e0, iv, mL, mM, e1, b0, dV, iw, ix, dW, iy, e2, mN int64
	var mO, e3, dX, iz, iA, dY, iB, e4, mP, mQ, e5, e6, x int64
	var e7, e8, e9, fa, iC, fb, iD, iE float64
	_, _, _, _, _ = lo, lB, lO, l6, mj
	ae = 0
	iF = m.G1
	if iF == 2 {
		goto D
	}
	fc = l0
	b1 = l1
	fd = l2
	dZ = l3
	fe = ae
	d0 = ae
	id = 0
	ff = ae
	fg = ae
	fh = ae
E:
	iT = m.G1
	if iT == 2 {
		goto F
	}
	fi = ae
G:
	i0 = m.G1
	if i0 == 0 {
		goto H
	}
	d1 = fe
	d2 = fh
I:
	i2 = m.G1
	if i2 == 0 {
		goto J
	}
	fk = d0
K:
	aO = fc
	af = b1
	aP = fd
	aQ = dZ
	fl = d1
	Q = fk
	bV = id
	fm = ff
	fn = fg
	aR = fi
	aS = d2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto M
	}
	aT = fl
	aU = fm
	ag = fn
N:
	i4 = m.G1
	if i4 == 0 {
		goto O
	}
	ft = aT
	fu = Q
	fv = aU
P:
	aV = aO
	ah = af
	aW = aP
	aX = aQ
	fw = ft
	R = fu
	bW = bV
	fx = fv
	fy = ag
	aY = aR
	aZ = aS
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = m.G1
	if i5 == 0 {
		goto R
	}
	a0 = fw
	a1 = fx
	ai = fy
S:
	i6 = m.G1
	if i6 == 0 {
		goto T
	}
	fE = a0
	fF = R
	fG = a1
U:
	a2 = aV
	aj = ah
	a3 = aW
	a4 = aX
	fH = fE
	S = fF
	bX = bW
	fI = fG
	fJ = ai
	a5 = aY
	a6 = aZ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = m.G1
	if i7 == 0 {
		goto W
	}
	a7 = fH
	a8 = fI
	ak = fJ
X:
	i8 = m.G1
	if i8 == 0 {
		goto Y
	}
	fP = a7
	fQ = S
	fR = a8
Z:
	a9 = a2
	al = aj
	ba = a3
	bb = a4
	fS = fP
	T = fQ
	bY = bX
	fT = fR
	fU = ak
	bc = a5
	bd = a6
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = m.G1
	if i9 == 0 {
		goto ab
	}
	be = fS
	bf = fT
	am = fU
ac:
	ja = m.G1
	if ja == 0 {
		goto ad
	}
	f0 = be
	f1 = T
	f2 = bf
ae:
	bg = a9
	an = al
	bh = ba
	bi = bb
	f3 = f0
	U = f1
	bZ = bY
	f4 = f2
	f5 = am
	bj = bc
	bk = bd
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = m.G1
	if jb == 0 {
		goto ag
	}
	bl = f3
	bm = f4
	ao = f5
ah:
	jc = m.G1
	if jc == 0 {
		goto ai
	}
	gb = bl
	gc = U
	gd = bm
aj:
	i = bg
	ap = an
	bn = bh
	h = bi
	ge = gb
	V = gc
	l = bZ
	gf = gd
	gg = ao
	k = bj
	g = bk
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = m.G1
	if jd == 0 {
		goto al
	}
	bo = ge
	bp = gf
	aq = gg
am:
	je = m.G1
	if je == 0 {
		goto an
	}
	gm = bo
	gn = V
	gp = bp
ao:
	ar = ap
	bq = bn
	gq = gm
	W = gn
	gr = gp
	gs = aq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto aq
	}
	br = gq
	bs = gr
	as = gs
ar:
	jg = m.G1
	if jg == 0 {
		goto as
	}
	gy = br
	gz = W
	gA = bs
at:
	at = ar
	j = bq
	gB = gy
	X = gz
	gC = gA
	gD = as
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if jh == 0 {
		goto av
	}
	bt = gB
	bu = gC
	au = gD
aw:
	ji = m.G1
	if ji == 0 {
		goto ax
	}
	gJ = bt
	gK = X
	gL = bu
ay:
	bv = at
	gM = gJ
	N = gK
	gN = gL
	gO = au
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = m.G1
	if jj == 0 {
		goto aA
	}
	av = gM
	aw = gN
	ax = gO
aB:
	jk = m.G1
	if jk == 0 {
		goto aC
	}
	bw = bv
aD:
	jl = m.G1
	gR = 0
	if base.B2i32(jl == gR)|base.B2i32(k == gR) != 0 {
		goto aE
	}
	ca = av
aF:
	jS = m.G1
	if jS == 0 {
		goto aG
	}
	d5 = bw
	d6 = ca
aH:
	jV = m.G1
	if jV == 0 {
		goto aI
	}
	gZ = d6
	g0 = aw
aJ:
	d8 = d5
	d9 = gZ
	ea = g0
aK:
	jX = m.G1
	if jX == 0 {
		goto aL
	}
	g1 = d8
	eb = d9
	cb = N
	az = ea
	aA = ax
aM:
	jY = m.G1
	if jY != 0 {
		goto aN
	}
	by = 1
aO:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(k == 1) != 0 {
		goto aP
	}
	cc = eb
aQ:
	kw = m.G1
	if kw == 0 {
		goto aR
	}
	cd = by
	ee = j
	bA = cc
	ce = cb
aS:
	kA = m.G1
	if kA == 0 {
		goto aT
	}
	cf = cd
aU:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(k == 2) != 0 {
		goto aV
	}
aW:
	kF = m.G1
	if kF == 0 {
		goto aX
	}
	cg = cf
h:
	kG = m.G1
	if kG == 0 {
		goto aY
	}
	ch = cg
	ci = ee
	cj = bA
	ck = ce
	cl = az
	cm = aA
n:
	kH = m.G1
	if kH == 0 {
		goto aZ
	}
	hb = ch
	P = ci
	hc = cj
	hd = ck
	aB = cl
	aC = cm
a0:
	kI = m.G1
	if kI == 0 {
		goto a1
	}
	aD = hb
	cn = hc
	eg = hd
a2:
	kJ = m.G1
	if kJ == 0 {
		goto a3
	}
	ej = cn
	ek = eg
a4:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(k == 3) != 0 {
		goto a5
	}
	hh = ek
a6:
	co = ej
	aE = hh
i:
	kP = m.G1
	if kP == 0 {
		goto a7
	}
	aF = P
	aG = co
a8:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(k == 4) != 0 {
		goto a9
	}
	Y = aE
ba:
	kT = m.G1
	if kT == 0 {
		goto bb
	}
	cp = aD
bc:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(k == 5) != 0 {
		goto bd
	}
be:
	kX = m.G1
	if kX == 0 {
		goto bf
	}
	cq = cp
bg:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(k == 6) != 0 {
		goto bh
	}
bi:
	k1 = m.G1
	if k1 == 0 {
		goto bj
	}
	cr = cq
	cs = aF
	ct = aG
	cu = Y
	cv = aB
	cw = aC
o:
	k4 = m.G1
	if k4 == 0 {
		goto bk
	}
	hj = cr
	D = cs
	el = ct
	em = cu
	en = cv
	eo = cw
bl:
	k5 = m.G1
	if k5 == 0 {
		goto bm
	}
	cx = hj
	dO = l
bn:
	k6 = m.G1
	if cx != 0 {
		goto bo
	}
	hk = 1
bp:
	if hk != 0 {
		goto bq
	}
	eU = dO
br:
	la = m.G1
	if la == 0 {
		goto bs
	}
	cy = i
	cz = cx
	cA = D
	cB = h
	cC = el
	cD = em
	dP = eU
	cE = en
	cF = eo
	cG = k
	cH = g
p:
	lc = m.G1
	if lc == 0 {
		goto bt
	}
	cI = cy
	hn = cz
	y = cA
	aa = cB
	ho = cC
	eq = cD
	im = dP
	er = cE
	es = cF
	et = cG
	ab = cH
bu:
	ld = m.G1
	if ld == 0 {
		goto bv
	}
	cJ = hn
	cK = ho
	dQ = im
bw:
	le = m.G1
	if cJ != 0 {
		goto bx
	}
	hq = 1
by:
	if hq != 0 {
		goto bz
	}
	bB = cK
	eW = dQ
bA:
	li = m.G1
	if li == 0 {
		goto bB
	}
	cN = cI
	cO = cJ
	cP = y
	cQ = aa
	cR = bB
	cS = eq
	dR = eW
	cT = er
	cU = es
	cV = et
	cW = ab
q:
	lp = m.G1
	if lp == 0 {
		goto bC
	}
	cX = cN
	hx = cO
	z = cP
	G = cQ
	hy = cR
	ev = cS
	ip = dR
	ew = cT
	ex = cU
	ey = cV
	H = cW
bD:
	lq = m.G1
	if lq == 0 {
		goto bE
	}
	cY = hx
	cZ = hy
	dS = ip
bF:
	lr = m.G1
	if cY != 0 {
		goto bG
	}
	hA = 1
bH:
	if hA != 0 {
		goto bI
	}
	bD = cZ
	eY = dS
bJ:
	lv = m.G1
	if lv == 0 {
		goto bK
	}
	c0 = cX
	c1 = cY
	c2 = z
	c3 = G
	c4 = bD
	c5 = ev
	dT = eY
	c6 = ew
	c7 = ex
	c8 = ey
	c9 = H
r:
	lC = m.G1
	if lC == 0 {
		goto bL
	}
	bG = c0
	hF = c1
	A = c2
	ac = c3
	hG = c4
	ez = c5
	is = dT
	eA = c6
	da = c7
	db = c8
	ad = c9
bM:
	lD = m.G1
	if lD == 0 {
		goto bN
	}
	dc = hF
	dd = hG
	dU = is
bO:
	lE = m.G1
	if dc != 0 {
		goto bP
	}
	hI = 1
bQ:
	if hI != 0 {
		goto bR
	}
	aI = dd
	e0 = dU
bS:
	lI = m.G1
	if lI == 0 {
		goto bT
	}
	bI = bG
	aJ = dc
	bJ = A
	aK = ac
	bK = aI
	bL = ez
	b0 = e0
	bM = eA
	bN = da
	bO = db
	aL = ad
c:
	lP = m.G1
	if lP == 0 {
		goto bU
	}
	dg = bI
	dh = aJ
	di = bJ
	dj = aK
	dk = bK
	dl = bL
	dV = b0
	dm = bM
	dn = bN
	do = bO
	dp = aL
s:
	lQ = m.G1
	if lQ == 0 {
		goto bV
	}
	dq = dg
	hP = dh
	B = di
	I = dj
	hQ = dk
	eE = dl
	iw = dV
	eF = dm
	eG = dn
	eH = do
	J = dp
bW:
	lR = m.G1
	if lR == 0 {
		goto bX
	}
	dr = hP
	ds = hQ
	dW = iw
bY:
	lS = m.G1
	if dr != 0 {
		goto bZ
	}
	hS = 1
b0:
	if hS != 0 {
		goto b1
	}
	bP = ds
	e2 = dW
b2:
	lW = m.G1
	if lW == 0 {
		goto b3
	}
	dt = dq
	du = dr
	dv = B
	dw = I
	dx = bP
	dy = eE
	dX = e2
	dz = eF
	dA = eG
	dB = eH
	dC = J
t:
	l7 = m.G1
	if l7 == 0 {
		goto b4
	}
	dD = dt
	hX = du
	C = dv
	K = dw
	hY = dx
	eI = dy
	iz = dX
	eJ = dz
	eK = dA
	eL = dB
	L = dC
b5:
	l8 = m.G1
	if l8 == 0 {
		goto b6
	}
	dE = hX
	dF = hY
	dY = iz
b7:
	l9 = m.G1
	if dE != 0 {
		goto b8
	}
	h0 = 1
b9:
	if h0 != 0 {
		goto ca
	}
	bS = dF
	e4 = dY
cb:
	md = m.G1
	if md == 0 {
		goto cc
	}
	eM = dD
	dG = dE
	eN = C
	dH = K
	eO = bS
	dI = eI
	e6 = e4
	eP = eJ
	eQ = eK
	eR = eL
	dJ = L
u:
	mk = m.G1
	if mk == 0 {
		goto cd
	}
	dK = dG
	dL = dH
	dM = dI
	dN = dJ
j:
	ml = m.G1
	if ml == 0 {
		goto ce
	}
	h5 = dK
	h6 = dM
cf:
	f = h5
	c = dL
	d = h6
	e = dN
a:
	mm = m.G1
	if mm|c == 0 {
		ib = d
		ic = e
		goto cg
	}
	h7 = f
	h8 = c
	h9 = d
	ia = e
ch:
	mn = m.G1
	if mn == 0 {
		goto ci
	}
cj:
	ib = h9
	ic = ia
cg:
	mo = m.G1
	if mo == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 44
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	my = *(*int64)(unsafe.Add(a, uint32(E)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fc = iK
	b1 = iS
	fd = iL
	dZ = iM
	fe = iN
	d0 = iO
	id = my
	ff = iP
	fg = iQ
	fh = iR
	goto E
b:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = w
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = v
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 44
	m.StepsLeft = b
	return 0
F:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	fi = iZ
	goto G
H:
	i1 = m.G0
	fj = i1 - 16
	m.G0 = fj
	d1 = base.B2i32(b1 == 0)
	d2 = fj
	goto I
J:
	if d1 != 0 {
		dK = b1
		dL = dZ
		dM = d0
		dN = d2
		goto j
	}
	fk = 0
	goto K
M:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(af+Q))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[38]))))
	aT = fo
	aU = fp
	ag = base.B2i32(fo != fp)
	goto N
O:
	if ag == 0 {
		goto cl
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[30]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[30]))))
	fs = base.B2i32(b2 == fr)
	if b2 == fr {
		eM = aO
		dG = af
		eN = aP
		dH = aQ
		eO = fs
		dI = Q
		e6 = bV
		eP = b2
		eQ = ag
		eR = aR
		dJ = aS
		goto u
	}
	ft = fs
	fu = 0
	fv = b2
	goto P
cl:
	fq = base.B2i32(aT == 0)
	if aT == 0 {
		dD = aO
		hX = af
		C = aP
		K = aQ
		hY = fq
		eI = Q
		iz = bV
		eJ = aU
		eK = ag
		eL = aR
		L = aS
		goto b5
	}
	eM = aO
	dG = af
	eN = aP
	dH = aQ
	eO = fq
	dI = Q
	e6 = bV
	eP = aU
	eQ = ag
	eR = aR
	dJ = aS
	goto u
R:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+R))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[39]))))
	a0 = fz
	a1 = fA
	ai = base.B2i32(fz != fA)
	goto S
T:
	if ai == 0 {
		goto cm
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[30]))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[30]))))
	fD = base.B2i32(b3 == fC)
	if b3 == fC {
		dt = aV
		du = ah
		dv = aW
		dw = aX
		dx = fD
		dy = R
		dX = bW
		dz = b3
		dA = ai
		dB = aY
		dC = aZ
		goto t
	}
	fE = fD
	fF = 0
	fG = b3
	goto U
cm:
	fB = base.B2i32(a0 == 0)
	if a0 == 0 {
		dq = aV
		hP = ah
		B = aW
		I = aX
		hQ = fB
		eE = R
		iw = bW
		eF = a1
		eG = ai
		eH = aY
		J = aZ
		goto bW
	}
	dt = aV
	du = ah
	dv = aW
	dw = aX
	dx = fB
	dy = R
	dX = bW
	dz = a1
	dA = ai
	dB = aY
	dC = aZ
	goto t
W:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aj+S))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[40]))))
	a7 = fK
	a8 = fL
	ak = base.B2i32(fK != fL)
	goto X
Y:
	if ak == 0 {
		goto cn
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[30]))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[30]))))
	fO = base.B2i32(b4 == fN)
	if b4 == fN {
		dg = a2
		dh = aj
		di = a3
		dj = a4
		dk = fO
		dl = S
		dV = bX
		dm = b4
		dn = ak
		do = a5
		dp = a6
		goto s
	}
	fP = fO
	fQ = 0
	fR = b4
	goto Z
cn:
	fM = base.B2i32(a7 == 0)
	if a7 == 0 {
		bG = a2
		hF = aj
		A = a3
		ac = a4
		hG = fM
		ez = S
		is = bX
		eA = a8
		da = ak
		db = a5
		ad = a6
		goto bM
	}
	dg = a2
	dh = aj
	di = a3
	dj = a4
	dk = fM
	dl = S
	dV = bX
	dm = a8
	dn = ak
	do = a5
	dp = a6
	goto s
ab:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(al+T))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[41]))))
	be = fV
	bf = fW
	am = base.B2i32(fV != fW)
	goto ac
ad:
	if am == 0 {
		goto co
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[30]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[30]))))
	fZ = base.B2i32(b5 == fY)
	if b5 == fY {
		c0 = a9
		c1 = al
		c2 = ba
		c3 = bb
		c4 = fZ
		c5 = T
		dT = bY
		c6 = b5
		c7 = am
		c8 = bc
		c9 = bd
		goto r
	}
	f0 = fZ
	f1 = 0
	f2 = b5
	goto ae
co:
	fX = base.B2i32(be == 0)
	if be == 0 {
		cX = a9
		hx = al
		z = ba
		G = bb
		hy = fX
		ev = T
		ip = bY
		ew = bf
		ex = am
		ey = bc
		H = bd
		goto bD
	}
	c0 = a9
	c1 = al
	c2 = ba
	c3 = bb
	c4 = fX
	c5 = T
	dT = bY
	c6 = bf
	c7 = am
	c8 = bc
	c9 = bd
	goto r
ag:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(an+U))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[42]))))
	bl = f6
	bm = f7
	ao = base.B2i32(f6 != f7)
	goto ah
ai:
	if ao == 0 {
		goto cp
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[30]))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[30]))))
	ga = base.B2i32(b6 == f9)
	if b6 == f9 {
		cN = bg
		cO = an
		cP = bh
		cQ = bi
		cR = ga
		cS = U
		dR = bZ
		cT = b6
		cU = ao
		cV = bj
		cW = bk
		goto q
	}
	gb = ga
	gc = 0
	gd = b6
	goto aj
cp:
	f8 = base.B2i32(bl == 0)
	if bl == 0 {
		cI = bg
		hn = an
		y = bh
		aa = bi
		ho = f8
		eq = U
		im = bZ
		er = bm
		es = ao
		et = bj
		ab = bk
		goto bu
	}
	cN = bg
	cO = an
	cP = bh
	cQ = bi
	cR = f8
	cS = U
	dR = bZ
	cT = bm
	cU = ao
	cV = bj
	cW = bk
	goto q
al:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ap+V))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[43]))))
	bo = gh
	bp = gi
	aq = base.B2i32(gh != gi)
	goto am
an:
	if aq == 0 {
		goto cq
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[30]))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[30]))))
	gl = base.B2i32(b7 == gk)
	if b7 == gk {
		cy = i
		cz = ap
		cA = bn
		cB = h
		cC = gl
		cD = V
		dP = l
		cE = b7
		cF = aq
		cG = k
		cH = g
		goto p
	}
	gm = gl
	gn = 0
	gp = b7
	goto ao
cq:
	gj = base.B2i32(bo == 0)
	if bo == 0 {
		hj = ap
		D = bn
		el = gj
		em = V
		en = bp
		eo = aq
		goto bl
	}
	cy = i
	cz = ap
	cA = bn
	cB = h
	cC = gj
	cD = V
	dP = l
	cE = bp
	cF = aq
	cG = k
	cH = g
	goto p
aq:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ar+W))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[44]))))
	br = gt
	bs = gu
	as = base.B2i32(gt != gu)
	goto ar
as:
	if as == 0 {
		goto cr
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[30]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[30]))))
	gx = base.B2i32(b8 == gw)
	if b8 == gw {
		cr = ar
		cs = bq
		ct = gx
		cu = W
		cv = b8
		cw = as
		goto o
	}
	gy = gx
	gz = 0
	gA = b8
	goto at
cr:
	gv = base.B2i32(br == 0)
	if br == 0 {
		hb = ar
		P = bq
		hc = gv
		hd = W
		aB = bs
		aC = as
		goto a0
	}
	cr = ar
	cs = bq
	ct = gv
	cu = W
	cv = bs
	cw = as
	goto o
av:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(at+X))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[45]))))
	bt = gE
	bu = gF
	au = base.B2i32(gE != gF)
	goto aw
ax:
	if au == 0 {
		goto cs
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[30]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[30]))))
	gI = base.B2i32(b9 == gH)
	if b9 == gH {
		ch = at
		ci = j
		cj = gI
		ck = X
		cl = b9
		cm = au
		goto n
	}
	gJ = gI
	gK = 0
	gL = b9
	goto ay
cs:
	gG = base.B2i32(bt == 0)
	if bt == 0 {
		g1 = at
		eb = gG
		cb = X
		az = bu
		aA = au
		goto aM
	}
	ch = at
	ci = j
	cj = gG
	ck = X
	cl = bu
	cm = au
	goto n
aA:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bv+N))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[46]))))
	av = gP
	aw = gQ
	ax = base.B2i32(gP != gQ)
	goto aB
aC:
	if ax != 0 {
		d5 = bv
		d6 = av
		goto aH
	}
	if av != 0 {
		d8 = bv
		d9 = av
		ea = aw
		goto aK
	}
	bw = 1
	goto aD
aE:
	jm = m.G1
	if jm == 2 {
		goto ct
	}
	bx = j
cu:
	jt = m.G1
	if jt == 2 {
		goto cv
	}
	gS = 0
cw:
	jA = m.G1
	if jA == 0 {
		goto cx
	}
cy:
	jC = m.G1
	gT = 0
	if base.B2i32(jC == gT)|base.B2i32(gS == gT) != 0 {
		goto cz
	}
cA:
	jE = m.G1
	if jE == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jR = m.G1
	if jR == 1 {
		n = i
		o = bw
		p = j
		q = h
		r = av
		s = N
		x = l
		t = aw
		u = ax
		v = g
		w = 0
		goto b
	}
	ca = d3
	goto aF
ct:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	bx = js
	goto cu
cC:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = gU
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	gV = 4
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + gV
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = bx
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + gV
	d3 = 0
	goto k
cv:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	gS = jz
	goto cw
cx:
	ie = int64(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	if int64(1)<<(uint(ie)%64)&1125899907104772 != 0 {
		goto cy
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ie&63))+uint32(_consts[47]))))
	d3 = jB
	goto k
cz:
	gU = 0
	m.StepsLeft = b - 1
	Fn2401(m, bx, gU)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cC
	}
	goto cA
cB:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF&63)+uint32(_consts[47]))))
	d3 = jG
	goto k
aG:
	jT = base.B2i32(ca != 1)
	if ca != 1 {
		bI = i
		aJ = bw
		bJ = j
		aK = h
		bK = jT
		bL = N
		b0 = l
		bM = aw
		bN = ax
		bO = k
		aL = g
		goto c
	}
	gW = 0
	ig = 0
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if d4&36 != 0 {
		goto cD
	}
	if d4&8 != 0 {
		goto cE
	}
	if d4&18 == 0 {
		eS = ig
		goto v
	}
	jU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jU == 0 {
		eS = ig
		goto v
	}
	m.StepsLeft = b - 1
	mA = Fn2201(m, j)
	a = m.M
	b = m.StepsLeft
	eS = mA
v:
	ay = base.I32_wrap_i64(eS)
d:
	if ay < 0 {
		f = bw
		c = h
		d = gW
		e = g
		goto a
	}
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = base.B2i32(ay != gX)
	f = gX
	c = h
	d = gW
	e = g
	goto a
cD:
	mz = *(*int64)(unsafe.Add(a, uint32(j)))
	ay = base.I32_wrap_i64(mz)
	goto d
cE:
	e7 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e7, float64(-9.223372036854775e+18)) != 0 {
		goto cF
	}
	if base.F64_gt(e7, float64(9.223372036854775e+18)) != 0 {
		goto cG
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e7))
	goto d
cF:
	ay = 0
	goto d
cG:
	ay = -1
	goto d
aI:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[30]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[30]))))
	jW = base.B2i32(d7 != gY)
	if d7 != gY {
		dK = d5
		dL = h
		dM = N
		dN = g
		goto j
	}
	gZ = jW
	g0 = d7
	goto aJ
aL:
	bv = d8
	gM = d9
	N = N + 1
	gN = ea
	gO = ax
	goto az
aN:
	by = g1
	goto aO
aP:
	j0 = m.G1
	if j0 == 2 {
		goto cH
	}
	bz = j
cI:
	j7 = m.G1
	if j7 == 2 {
		goto cJ
	}
	g2 = 0
cK:
	ke = m.G1
	if ke == 0 {
		goto cL
	}
cM:
	kg = m.G1
	g3 = 0
	if base.B2i32(kg == g3)|base.B2i32(g2 == g3) != 0 {
		goto cN
	}
cO:
	ki = m.G1
	if ki == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g6 = 1
	kv = m.G1
	if kv == g6 {
		n = i
		o = by
		p = j
		q = h
		r = eb
		s = cb
		x = l
		t = az
		u = aA
		v = g
		w = g6
		goto b
	}
	cc = ec
	goto aQ
cH:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	bz = j6
	goto cI
cQ:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = g4
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	g5 = 4
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + g5
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = bz
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + g5
	ec = 0
	goto l
cJ:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	g2 = kd
	goto cK
cL:
	ih = int64(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	if int64(1)<<(uint(ih)%64)&1125899907104772 != 0 {
		goto cM
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ih&63))+uint32(_consts[47]))))
	ec = kf
	goto l
cN:
	g4 = 0
	m.StepsLeft = b - 1
	Fn2401(m, bz, g4)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto cQ
	}
	goto cO
cP:
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj&63)+uint32(_consts[47]))))
	ec = kk
	goto l
aR:
	kx = base.B2i32(cc != 1)
	if cc != 1 {
		bI = i
		aJ = by
		bJ = j
		aK = h
		bK = kx
		bL = cb
		b0 = l
		bM = az
		bN = aA
		bO = k
		aL = g
		goto c
	}
	g7 = 0
	ii = 0
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if ed&36 != 0 {
		goto cR
	}
	if ed&8 != 0 {
		goto cS
	}
	if ed&18 == 0 {
		eT = ii
		goto w
	}
	ky = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ky == 0 {
		eT = ii
		goto w
	}
	m.StepsLeft = b - 1
	mC = Fn2201(m, j)
	a = m.M
	b = m.StepsLeft
	eT = mC
w:
	O = base.I32_wrap_i64(eT)
e:
	kz = base.B2i32(O < 0)
	if O < 0 {
		f = by
		c = h
		d = g7
		e = g
		goto a
	}
	cd = base.B2i32(O == 0)
	ee = kz
	bA = O
	ce = g7
	goto aS
cR:
	mB = *(*int64)(unsafe.Add(a, uint32(j)))
	O = base.I32_wrap_i64(mB)
	goto e
cS:
	e8 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e8, float64(-9.223372036854775e+18)) != 0 {
		goto cT
	}
	if base.F64_gt(e8, float64(9.223372036854775e+18)) != 0 {
		goto cU
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e8))
	goto e
cT:
	O = 0
	goto e
cU:
	O = -1
	goto e
aT:
	if cd != 0 {
		cg = cd
		goto h
	}
	kB = base.B2i32(h == 0)
	if h == 0 {
		cg = kB
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	kC = base.B2i32(g8 == 0)
	if g8 == 0 {
		cg = kC
		goto h
	}
	cf = 0
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3657(m, i, 25270702, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		n = i
		o = cf
		p = ee
		q = h
		r = bA
		s = ce
		x = l
		t = az
		u = aA
		v = g
		w = 2
		goto b
	}
	goto aW
aX:
	h7 = cf
	h8 = h
	h9 = 1
	ia = g
	goto ch
aY:
	g9 = 0
	ha = base.B2i32(bA != g9)
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = ha
	bI = i
	aJ = g9
	bJ = ha
	aK = h
	bK = bA
	bL = ce
	b0 = l
	bM = az
	bN = aA
	bO = k
	aL = g
	goto c
aZ:
	at = ch
	j = ci
	gB = cj
	X = ck + 1
	gC = cl
	gD = cm
	goto au
a1:
	ef = 0
	aD = ef
	cn = base.B2i32(P == ef)
	eg = ef
	goto a2
a3:
	if cn != 0 {
		co = cn
		aE = eg
		goto i
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(P)+16)))
	he = 514
	if eh&he != he {
		goto cV
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	if kK == 1 {
		kL = *(*int32)(unsafe.Add(a, uint32(P)+8))
		co = eh
		aE = kL
		goto i
	}
cV:
	hf = 0
	ei = eh & 1
	if ei != 0 {
		co = ei
		aE = hf
		goto i
	}
	ej = ei
	ek = hf
	goto a4
a5:
	hg = 1
	m.StepsLeft = b - 1
	kN = Fn2203(m, P, hg)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == hg {
		n = i
		o = aD
		p = P
		q = h
		r = ej
		s = ek
		x = l
		t = aB
		u = aC
		v = g
		w = 3
		goto b
	}
	hh = kN
	goto a6
a7:
	aF = g + 12
	aG = g + 8
	goto a8
a9:
	m.StepsLeft = b - 1
	kR = Fn3620(m, aE, aF, aG)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		n = i
		o = aD
		p = aF
		q = h
		r = aG
		s = aE
		x = l
		t = aB
		u = aC
		v = g
		w = 4
		goto b
	}
	Y = kR
	goto ba
bb:
	switch Y {
	case 0:
	case 1:
		dK = aD
		dL = h
		dM = Y
		dN = g
		goto j
	default:
		f = aD
		c = h
		d = Y
		e = g
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(i)+144))
	cp = kU
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn2196(m, cp)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		n = i
		o = cp
		p = aF
		q = h
		r = aG
		s = Y
		x = l
		t = aB
		u = aC
		v = g
		w = 5
		goto b
	}
	goto be
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(i)+148))
	cq = kY
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2196(m, cq)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		n = i
		o = cq
		p = aF
		q = h
		r = aG
		s = Y
		x = l
		t = aB
		u = aC
		v = g
		w = 6
		goto b
	}
	goto bi
bj:
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = k3
	hi = 0
	f = hi
	c = h
	d = hi
	e = g
	goto a
bk:
	ar = cr
	bq = cs
	gq = ct
	W = cu + 1
	gr = cv
	gs = cw
	goto ap
bm:
	mD = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ij = int64(1) << (uint(mD) % 64)
	cx = base.B2i32(ij&1125899907104772 == 0)
	dO = ij
	goto bn
bo:
	hk = k6
	goto bp
bq:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(k == 7) != 0 {
		goto cW
	}
cX:
	k9 = m.G1
	if k9 != 0 {
		goto cY
	}
	mE = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ik = int64(1) << (uint(mE) % 64)
cZ:
	eU = ik
	goto br
cW:
	m.StepsLeft = b - 1
	Fn2401(m, D, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		n = i
		o = cx
		p = D
		q = h
		r = el
		s = em
		x = dO
		t = en
		u = eo
		v = g
		w = 7
		goto b
	}
	goto cX
cY:
	ik = dO
	goto cZ
bs:
	if eU&1347440720 == 0 {
		goto c0
	}
	il = 0
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if ep&36 != 0 {
		goto c1
	}
	if ep&8 != 0 {
		goto c2
	}
	if ep&18 == 0 {
		eV = il
		goto x
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if lb == 0 {
		eV = il
		goto x
	}
	m.StepsLeft = b - 1
	mG = Fn2201(m, D)
	a = m.M
	b = m.StepsLeft
	eV = mG
x:
	Z = base.I32_wrap_i64(eV)
f:
	if 0 <= Z {
		goto c3
	}
	hm = 10
c4:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = hm
	f = 0
	c = h
	d = 0
	e = g
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 10
	f = 1
	c = h
	d = 0
	e = g
	goto a
c1:
	mF = *(*int64)(unsafe.Add(a, uint32(D)))
	Z = base.I32_wrap_i64(mF)
	goto f
c2:
	e9 = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(e9, float64(-9.223372036854775e+18)) != 0 {
		goto c5
	}
	if base.F64_gt(e9, float64(9.223372036854775e+18)) != 0 {
		goto c6
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e9))
	goto f
c5:
	Z = 0
	goto f
c6:
	Z = -1
	goto f
c3:
	if uint32(Z) <= 100 {
		goto c7
	}
	hl = 0
c8:
	hm = hl
	goto c4
c7:
	hl = Z
	goto c8
bt:
	i = cy
	ap = cz
	bn = cA
	h = cB
	ge = cC
	V = cD + 1
	l = dP
	gf = cE
	gg = cF
	k = cG
	g = cH
	goto ak
bv:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	in = int64(1) << (uint(base.I64_extend_i32_u(hp)) % 64)
	cJ = base.B2i32(in&1125899907104772 == 0)
	cK = hp
	dQ = in
	goto bw
bx:
	hq = le
	goto by
bz:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(et == 8) != 0 {
		goto c9
	}
da:
	lh = m.G1
	if lh != 0 {
		goto db
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	hs = hr
	io = int64(1) << (uint(base.I64_extend_i32_u(hr)) % 64)
dc:
	bB = hs
	eW = io
	goto bA
c9:
	m.StepsLeft = b - 1
	Fn2401(m, y, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		n = cI
		o = cJ
		p = y
		q = aa
		r = cK
		s = eq
		x = dQ
		t = er
		u = es
		v = ab
		w = 8
		goto b
	}
	goto da
db:
	hs = cK
	io = dQ
	goto dc
bB:
	cL = 0
	eu = 1
	if eW&1347440720 == 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if bB&36 != 0 {
		goto dd
	}
	if bB&8 != 0 {
		goto de
	}
	if bB&18 == 0 {
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if lj == 0 {
		goto g
	}
	lk = m.G0
	ht = 16
	bC = lk - ht
	m.G0 = bC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	m.StepsLeft = b - 1
	lo = Fn2403(m, ll, bC+8, lm, ln)
	a = m.M
	b = m.StepsLeft
	mI = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	m.G0 = bC + ht
	eX = mI
y:
	cM = base.I32_wrap_i64(eX)
	if cM < 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if uint32(cM) <= 1 {
		goto g
	}
	hu = 1999
	if uint32(hu) <= uint32(cM) {
		goto df
	}
	hv = cM
dg:
	hw = hv
dh:
	*(*int32)(unsafe.Add(a, uint32(cI)+132)) = hw
	f = 0
	c = aa
	d = cL
	e = ab
	goto a
g:
	hw = 16
	goto dh
dd:
	mH = *(*int64)(unsafe.Add(a, uint32(y)))
	eX = mH
	goto y
de:
	fa = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(fa, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(fa, float64(9.223372036854775e+18)) != 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	eX = base.I64_trunc_sat_f64_s(fa)
	goto y
df:
	hv = hu
	goto dg
bC:
	bg = cN
	an = cO
	bh = cP
	bi = cQ
	f3 = cR
	U = cS + 1
	bZ = dR
	f4 = cT
	f5 = cU
	bj = cV
	bk = cW
	goto af
bE:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	iq = int64(1) << (uint(base.I64_extend_i32_u(hz)) % 64)
	cY = base.B2i32(iq&1125899907104772 == 0)
	cZ = hz
	dS = iq
	goto bF
bG:
	hA = lr
	goto bH
bI:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(ey == 9) != 0 {
		goto di
	}
dj:
	lu = m.G1
	if lu != 0 {
		goto dk
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	hC = hB
	ir = int64(1) << (uint(base.I64_extend_i32_u(hB)) % 64)
dl:
	bD = hC
	eY = ir
	goto bJ
di:
	m.StepsLeft = b - 1
	Fn2401(m, z, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		n = cX
		o = cY
		p = z
		q = G
		r = cZ
		s = ev
		x = dS
		t = ew
		u = ex
		v = H
		w = 9
		goto b
	}
	goto dj
dk:
	hC = cZ
	ir = dS
	goto dl
bK:
	aH = 0
	bE = 1
	if eY&1347440720 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	if bD&36 != 0 {
		goto dm
	}
	if bD&8 != 0 {
		goto dn
	}
	if bD&18 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if lw == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lx = m.G0
	hD = 16
	bF = lx - hD
	m.G0 = bF
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	m.StepsLeft = b - 1
	lB = Fn2403(m, ly, bF+8, lz, lA)
	a = m.M
	b = m.StepsLeft
	mK = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	m.G0 = bF + hD
	eZ = mK
z:
	hE = base.I32_wrap_i64(eZ)
	if uint32(hE-17) < 4294967281 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+136)) = hE
	f = 0
	c = G
	d = aH
	e = H
	goto a
dm:
	mJ = *(*int64)(unsafe.Add(a, uint32(z)))
	eZ = mJ
	goto z
dn:
	iC = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_gt(base.F64_abs(iC), float64(9.223372036854775e+18)) != 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	eZ = base.I64_trunc_sat_f64_s(iC)
	goto z
bL:
	a9 = c0
	al = c1
	ba = c2
	bb = c3
	fS = c4
	T = c5 + 1
	bY = dT
	fT = c6
	fU = c7
	bc = c8
	bd = c9
	goto aa
bN:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	it = int64(1) << (uint(base.I64_extend_i32_u(hH)) % 64)
	dc = base.B2i32(it&1125899907104772 == 0)
	dd = hH
	dU = it
	goto bO
bP:
	hI = lE
	goto bQ
bR:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(db == 10) != 0 {
		goto do
	}
dp:
	lH = m.G1
	if lH != 0 {
		goto dq
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	hK = hJ
	iu = int64(1) << (uint(base.I64_extend_i32_u(hJ)) % 64)
dr:
	aI = hK
	e0 = iu
	goto bS
do:
	m.StepsLeft = b - 1
	Fn2401(m, A, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		n = bG
		o = dc
		p = A
		q = ac
		r = dd
		s = ez
		x = dU
		t = eA
		u = da
		v = ad
		w = 10
		goto b
	}
	goto dp
dq:
	hK = dd
	iu = dU
	goto dr
bT:
	de = 0
	eB = 1
	iv = e0 & 1347440720
	if iv == 0 {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if aI&36 != 0 {
		goto ds
	}
	if aI&8 != 0 {
		goto dt
	}
	eC = 0
	if aI&18 == eC {
		df = eC
		goto m
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lJ == 0 {
		df = eC
		goto m
	}
	lK = m.G0
	hN = 16
	bH = lK - hN
	m.G0 = bH
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 0
	lL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	m.StepsLeft = b - 1
	lO = Fn2403(m, lL, bH+8, lM, lN)
	a = m.M
	b = m.StepsLeft
	mM = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	m.G0 = bH + hN
	e1 = mM
A:
	eD = base.I32_wrap_i64(e1)
	if 64 < uint32(eD) {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if eD == 1 {
		goto du
	}
	hO = eD
dv:
	df = hO
m:
	*(*int32)(unsafe.Add(a, uint32(bG)+128)) = df
	f = 0
	c = ac
	d = de
	e = ad
	goto a
ds:
	mL = *(*int64)(unsafe.Add(a, uint32(A)))
	e1 = mL
	goto A
dt:
	hL = 0
	fb = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(fb, float64(-9.223372036854775e+18)) != 0 {
		df = hL
		goto m
	}
	hM = base.F64_gt(fb, float64(9.223372036854775e+18))
	if hM != 0 {
		bI = bG
		aJ = eB
		bJ = hM
		aK = ac
		bK = aI
		bL = de
		b0 = iv
		bM = hL
		bN = da
		bO = db
		aL = ad
		goto c
	}
	e1 = base.I64_trunc_sat_f64_s(fb)
	goto A
du:
	hO = 4
	goto dv
bU:
	f = aJ
	c = aK
	d = 0
	e = aL
	goto a
bV:
	a2 = dg
	aj = dh
	a3 = di
	a4 = dj
	fH = dk
	S = dl + 1
	bX = dV
	fI = dm
	fJ = dn
	a5 = do
	a6 = dp
	goto V
bX:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	ix = int64(1) << (uint(base.I64_extend_i32_u(hR)) % 64)
	dr = base.B2i32(ix&1125899907104772 == 0)
	ds = hR
	dW = ix
	goto bY
bZ:
	hS = lS
	goto b0
b1:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(eH == 11) != 0 {
		goto dw
	}
dx:
	lV = m.G1
	if lV != 0 {
		goto dy
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	hU = hT
	iy = int64(1) << (uint(base.I64_extend_i32_u(hT)) % 64)
dz:
	bP = hU
	e2 = iy
	goto b2
dw:
	m.StepsLeft = b - 1
	Fn2401(m, B, 0)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		n = dq
		o = dr
		p = B
		q = I
		r = ds
		s = eE
		x = dW
		t = eF
		u = eG
		v = J
		w = 11
		goto b
	}
	goto dx
dy:
	hU = ds
	iy = dW
	goto dz
b3:
	aM = 0
	bQ = 1
	if e2&1347440720 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	if bP&36 != 0 {
		goto dA
	}
	if bP&8 != 0 {
		goto dB
	}
	if bP&18 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if lX == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lY = m.G0
	hV = 16
	bR = lY - hV
	m.G0 = bR
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	m.StepsLeft = b - 1
	l6 = Fn2403(m, lZ, bR+8, l4, l5)
	a = m.M
	b = m.StepsLeft
	mO = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	m.G0 = bR + hV
	e3 = mO
B:
	hW = base.I32_wrap_i64(e3)
	if hW <= 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+140)) = hW
	f = 0
	c = I
	d = aM
	e = J
	goto a
dA:
	mN = *(*int64)(unsafe.Add(a, uint32(B)))
	e3 = mN
	goto B
dB:
	iD = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_gt(base.F64_abs(iD), float64(9.223372036854775e+18)) != 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	e3 = base.I64_trunc_sat_f64_s(iD)
	goto B
b4:
	aV = dt
	ah = du
	aW = dv
	aX = dw
	fw = dx
	R = dy + 1
	bW = dX
	fx = dz
	fy = dA
	aY = dB
	aZ = dC
	goto Q
b6:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	iA = int64(1) << (uint(base.I64_extend_i32_u(hZ)) % 64)
	dE = base.B2i32(iA&1125899907104772 == 0)
	dF = hZ
	dY = iA
	goto b7
b8:
	h0 = l9
	goto b9
ca:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(eL == 12) != 0 {
		goto dC
	}
dD:
	mc = m.G1
	if mc != 0 {
		goto dE
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	h2 = h1
	iB = int64(1) << (uint(base.I64_extend_i32_u(h1)) % 64)
dF:
	bS = h2
	e4 = iB
	goto cb
dC:
	m.StepsLeft = b - 1
	Fn2401(m, C, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		n = dD
		o = dE
		p = C
		q = K
		r = dF
		s = eI
		x = dY
		t = eJ
		u = eK
		v = L
		w = 12
		goto b
	}
	goto dD
dE:
	h2 = dF
	iB = dY
	goto dF
cc:
	aN = 0
	bT = 1
	if e4&1347440720 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	if bS&36 != 0 {
		goto dG
	}
	if bS&8 != 0 {
		goto dH
	}
	if bS&18 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if me == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	mf = m.G0
	h3 = 16
	bU = mf - h3
	m.G0 = bU
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	m.StepsLeft = b - 1
	mj = Fn2403(m, mg, bU+8, mh, mi)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	m.G0 = bU + h3
	e5 = mQ
C:
	h4 = base.I32_wrap_i64(e5)
	if uint32(h4-65537) < 4294901791 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+124)) = h4
	f = 0
	c = K
	d = aN
	e = L
	goto a
dG:
	mP = *(*int64)(unsafe.Add(a, uint32(C)))
	e5 = mP
	goto C
dH:
	iE = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_gt(base.F64_abs(iE), float64(9.223372036854775e+18)) != 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	e5 = base.I64_trunc_sat_f64_s(iE)
	goto C
cd:
	aO = eM
	af = dG
	aP = eN
	aQ = dH
	fl = eO
	Q = dI + 1
	bV = e6
	fm = eP
	fn = eQ
	aR = eR
	aS = dJ
	goto L
ce:
	h5 = 1
	h6 = 0
	goto cf
ci:
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7
	goto cj
ck:
	m.G0 = ic + 16
	m.StepsLeft = b
	return ib
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	ig = ie
	fr = ad
	ap = ad
	fs = ad
	ih = ie
	aG = ad
	n = ad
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
	fd = ig
	bB = fr
	f = fs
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
	fj = im
	er = g0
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
	cn = fj
	bV = O
	co = cl
	bW = Q
	bX = er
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
		bw = cn
		bn = k
		bo = ew
		bp = bV
		aQ = f
		bx = co
		bq = bW
		br = bX
		goto g
	}
	c1 = a2
	c2 = cZ
	b1 = bS
	c3 = bY
	a3 = eu
	b2 = ev
	c4 = bU
	dz = cn
	c5 = ew
	c6 = bV
	dA = co
	c7 = bW
	c8 = bX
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
	bt = dz
	o = c5
	b3 = c6
	bu = dA
	aw = c7
	ah = c8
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
	aD = bt
	b4 = dc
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
		fm = aD
		eA = de
		fn = bv
		eB = ah
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
	*(*uint32)(unsafe.Add(a, uint32(c)+160)) = uint32(aD)
	lj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hg = lj
a5:
	df = b5
	fk = aD
	ey = de
	fl = bv
	dg = hg
a6:
	lk = m.G1
	if lk == 0 {
		goto a7
	}
	ez = df
	fm = fk
	eA = ey
	fn = fl
	eB = dg
n:
	lm = m.G1
	if lm == 0 {
		goto a8
	}
a9:
	eC = au
	b6 = ez
	cp = fm
	b7 = eA
	cq = fn
	b8 = eB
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
		cr = cp
		cd = b7
		cs = cq
		ce = b8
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
	cr = cp
	cd = b7
	cs = cq
	ce = b8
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
	aE = cr
	ay = k
	ba = o
	az = cd
	aA = f
	aF = cs
	aB = aw
	aC = ce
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
	bw = aE
	bn = ay
	bo = eW
	bp = az
	aQ = aA
	bx = aF
	bq = cf
	br = aC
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
	fo = bw
	e7 = bn
	e8 = bo
	e9 = bp
	fa = aQ
	fp = bx
	fb = bq
	fc = br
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
	ig = mq
	fr = iE
	ap = iF
	fs = iG
	ih = mr
	aG = iH
	n = iI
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
	fd = ii
	bB = ft
	f = ae + 44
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
	iX = *(*int32)(unsafe.Add(a, _consts[48]))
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
	i0 = Fn2190(m)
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
		L = ao
		E = bB
		F = ap
		G = f
		N = p
		H = aG
		I = n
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
	i4 = Fn2194(m, ao)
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
		L = ao
		E = bB
		F = ap
		G = f
		N = p
		H = aG
		I = n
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1515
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
	Fn3745(m, f, c)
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
		L = P
		E = q
		F = ap
		G = f
		N = p
		H = aG
		I = n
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
		fo = P
		e7 = k
		e8 = q
		e9 = ap
		fa = f
		fp = p
		fb = aG
		fc = n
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
		cn = P
		bV = ap
		co = p
		bW = aG
		bX = n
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
		aE = P
		ay = k
		ba = q
		az = ap
		aA = f
		aF = p
		aB = dN
		aC = n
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
		aE = P
		ay = k
		ba = q
		az = cA
		aA = f
		aF = p
		aB = dN
		aC = n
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
		dz = du
		c5 = q
		c6 = O
		dA = dv
		c7 = Q
		c8 = n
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
	jl = Fn3756(m, O, g, d)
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
		L = P
		E = q
		F = O
		G = f
		N = p
		H = Q
		I = n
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
	jB = *(*int32)(unsafe.Add(a, _consts[48]))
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
	jw = Fn3688(m, l+jv, base.I64_extend_i32_u(aq))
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
	jE = Fn2190(m)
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
		L = P
		E = q
		F = O
		G = f
		N = p
		H = Q
		I = n
		J = 4
		goto a
	}
	cC = jE
	goto cU
cV:
	fY = jG
	goto cW
cc:
	jI = *(*int32)(unsafe.Add(a, _consts[24]))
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
	jK = *(*int32)(unsafe.Add(a, _consts[49]))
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
		L = P
		E = q
		F = O
		G = f
		N = p
		H = Q
		I = n
		J = 5
		goto a
	}
	aX = jM
	goto ch
ci:
	jP = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(jP) <= 11 {
		goto cX
	}
cY:
	ff = *(*int64)(unsafe.Add(a, _consts[51]))
	if ff <= 0 {
		ds = ff
		dt = p
		goto j
	}
	aR = base.I64_extend_i32_s(aX)
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if ff-aR <= aS {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	ds = aS
	dt = aR
j:
	jR = *(*int32)(unsafe.Add(a, _consts[53]))
	cF = jR
	aT = ds
	aU = dt
	goto cj
cX:
	*(*int32)(unsafe.Add(a, _consts[50])) = 12
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, _consts[52])) = 1
	fg = *(*int64)(unsafe.Add(a, _consts[54]))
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
		L = aT
		E = q
		F = O
		G = f
		N = aU
		H = Q
		I = n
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
	jX = *(*int32)(unsafe.Add(a, _consts[25]))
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
		L = aT
		E = q
		F = O
		G = f
		N = aU
		H = Q
		I = n
		J = 7
		goto a
	}
	dV = jZ
	goto cp
cq:
	j2 = 28479688
	j3 = *(*int32)(unsafe.Add(a, _consts[26]))
	dW = j3 + dV
	*(*int32)(unsafe.Add(a, _consts[26])) = dW
	j4 = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(j4) < uint32(dW) {
		goto c0
	}
c1:
	j5 = 28479724
	j6 = *(*int32)(unsafe.Add(a, _consts[27]))
	aY = j6 + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aY
	f0 = *(*int32)(unsafe.Add(a, _consts[56]))
	f1 = base.B2i32(uint32(aY) <= uint32(f0))
	if uint32(aY) <= uint32(f0) {
		c1 = i
		c2 = h
		b1 = X
		c3 = Y
		a3 = af
		b2 = Z
		c4 = aY
		dz = aT
		c5 = q
		c6 = f1
		dA = aU
		c7 = Q
		c8 = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = aY
	c1 = i
	c2 = h
	b1 = X
	c3 = Y
	a3 = af
	b2 = Z
	c4 = aY
	dz = aT
	c5 = q
	c6 = f1
	dA = aU
	c7 = Q
	c8 = n
	goto h
c0:
	*(*int32)(unsafe.Add(a, _consts[55])) = dW
	goto c1
cs:
	j8 = *(*int32)(unsafe.Add(a, _consts[53]))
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
		L = du
		E = q
		F = O
		G = f
		N = dv
		H = Q
		I = n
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
	bt = fh
	o = q
	b3 = O
	bu = fi
	aw = Q
	ah = n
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
	ku = *(*int32)(unsafe.Add(a, _consts[48]))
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
	kx = Fn2190(m)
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
		L = bs
		E = q
		F = O
		G = f
		N = cl
		H = Q
		I = bK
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
	kC = Fn2194(m, cm)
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
		L = cm
		E = q
		F = O
		G = f
		N = cl
		H = Q
		I = bK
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
	fj = dy
	er = bK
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
	kO = Fn3688(m, ar+kN, base.I64_extend_i32_u(as))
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
	bt = fj
	o = q
	b3 = O
	bu = cl
	aw = Q
	ah = er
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
		bw = cn
		bn = k
		bo = q
		bp = bV
		aQ = f
		bx = co
		bq = bW
		br = bX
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
	Fn3765(m, e, a2, b0)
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
		L = cn
		E = b0
		F = bV
		G = f
		N = co
		H = bW
		I = bX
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
		cr = bt
		cd = b3
		cs = bu
		ce = ah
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
		cp = bt
		b7 = b3
		cq = bu
		b8 = ah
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
	k8 = *(*int32)(unsafe.Add(a, _consts[48]))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	a4 = k9
	aD = dB
	b4 = k8
	bv = in
	goto aX
dD:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	df = k7
	fk = bt
	ey = dc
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
		fm = aD
		eA = dd
		fn = bv
		eB = ah
		goto n
	}
	de = dd
	goto a1
dH:
	m.StepsLeft = b - 1
	lc = Fn2190(m)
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
		L = aD
		E = o
		F = b4
		G = f
		N = bv
		H = aw
		I = ah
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
	lg = Fn2197(m, a4, aD)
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
		L = aD
		E = o
		F = de
		G = f
		N = bv
		H = aw
		I = ah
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
	cp = fk
	b7 = ey
	cq = fl
	b8 = dg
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
	Fn3730(m, e, o)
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
		L = cp
		E = o
		F = b7
		G = f
		N = cq
		H = aw
		I = b8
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
	lF = Fn3721(m, dn, dm+8)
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
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1518
	hO = eP
	hP = eO
	goto bk
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1516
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
	aE = cr
	ay = k
	ba = o
	az = cd
	aA = f
	aF = cs
	aB = aw
	aC = ce
	goto c
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1517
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
	aE = cr
	ay = k
	ba = o
	az = cd
	aA = f
	aF = cs
	aB = aw
	aC = ce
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
		bw = aE
		bn = ay
		bo = ba
		bp = az
		aQ = aA
		bx = aF
		bq = aB
		br = aC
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
	Fn3765(m, ab, aN, aM)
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
		L = aE
		E = bc
		F = az
		G = aA
		N = aF
		H = cf
		I = aC
		J = 15
		goto a
	}
	goto d9
bz:
	m.StepsLeft = b - 1
	Fn3739(m, ab, ac, am, al, aN, aM)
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
		L = aE
		E = bc
		F = az
		G = aA
		N = aF
		H = cf
		I = aC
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
		fo = bw
		e7 = bn
		e8 = bo
		e9 = bp
		fa = aQ
		fp = bx
		fb = bq
		fc = br
		goto r
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn3754(m, aO, aP)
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
		L = bw
		E = bo
		F = bp
		G = aQ
		N = bx
		H = bq
		I = br
		J = 17
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b
	return
bM:
	m.StepsLeft = b - 1
	Fn3693(m, dr)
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
		L = fo
		E = e8
		F = e9
		G = fa
		N = fp
		H = fb
		I = fc
		J = 18
		goto a
	}
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	goto bP
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h3, h4, h5, h6, h7, Z, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var bT, bg, ae, bh, bU, bi, bj, eM, bV, bW, bX, bY, eN, bZ, b0, eO int32
	var dl, dm, b1, b2, b3, b4, b5, b6, b7, iy, iz, iA, iB, iC, iD, iE int32
	var b8, iF, iG, eP, iH, b9, iI, ca, iJ, eQ, cb, iK, dn, aR, eR, eS int32
	var eT, eU, do, eV, eW, eX, dp, eY, eZ, iL, bk, e0, iM, bl, cc, bm int32
	var iN, e1, e2, iO, iP, iQ, iR, iS, e3, iT, iU, cd, e4, iV, dq, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, e5, i4, i5, dr, i6, e6, i7, i8, ds int32
	var i9, ja, jb, jc, jd, je, e7, jf, jg, jh, e8, ji, dt, jj, jk, bn int32
	var jl, e9, jm, jn, fa, jo, du, jp, ce, jq, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, i, e, bo, o, j, k, fk, fl, fm, cf, X, ao, dv int32
	var c, au, av, f, p, g, fn, h, q, r, l, U, s, jr, fo, js int32
	var dw, fp, fq, af, cg, n, fr, aE, jt, fs, ju, ch, jv, ft, jw, jx int32
	var jy, fu, dx, jz, ci, fv, fw, fx, fy, ai, jA, fz, cj, fA, fB, fC int32
	var fD, fE, dy, dz, V, ck, ap, aw, jB, fF, fG, fH, jC, fI, jD, bp int32
	var cl, bq, jE, fJ, jF, dA, jG, fK, fL, jH, dB, cm, dC, aS, ag, dD int32
	var aF, aG, jI, aT, br, fM, jJ, fN, fO, fP, dE, fQ, aU, jK, jL, bs int32
	var aH, jM, dF, fR, jN, jO, cn, jP, jQ, jR, jS, jT, aI, jU, jV, jW int32
	var jX, jY, jZ, j0, dG, aJ, dH, dI, fS, fT, fU, j1, j2, j3, j4, j5 int32
	var j6, j7, fV, j8, dJ, dK, j9, fW, ax, fX, co, fY, ka, kb, dL, kc int32
	var cp, fZ, f0, kd, dM, cq, ke, f1, dN, kf, f2, kg, kh, f3, ki, f4 int32
	var dO, f5, cr, kj, kk, dP, kl, km, kn, ko, kp, kq, kr, aK, ks, kt int32
	var ku, f6, kv, f7, kw, kx, ky, f8, f9, bt, bu, aL, aq, aM, ay, az int32
	var kz, ga, cs, ct, kA, kB, kC, gb, kD, al, ar, bv, aV, aW, am, W int32
	var Y, kE, kF, cu, kG, gc, kH, kI, kJ, kK, kL, gd, kM, kN, bw, ge int32
	var kO, kP, kQ, kR, kS, kT, kU, gf, kV, kW, dQ, kX, gg, kY, kZ, gh int32
	var k0, k1, k2, k3, k4, k5, k6, gi, k7, k8, k9, gj, la, d, lb, gk int32
	var lc, bx, ab, ld, gl, le, gm, lf, lg, gn, ac, lh, li, lj, dR, lk int32
	var ll, lm, aA, ln, aX, lo, lp, gp, by, lq, lr, ls, lt, lu, lv, lw int32
	var dS, lx, ly, lz, cv, dT, dU, lA, lB, lC, lD, lE, lF, lG, dV, lH int32
	var gq, lI, lJ, dW, lK, gr, lL, lM, gs, gt, lN, lO, lP, lQ, lR, lS int32
	var dX, lT, lU, lV, lW, lX, lY, gu, lZ, l7, l8, l9, ma, gv, mb, mc int32
	var bz, gw, md, me, mf, mg, mh, mi, mj, gx, mk, ml, dY, mm, gy, mn int32
	var mo, gz, mp, mq, mr, ms, mt, mu, mv, gA, mw, mx, my, gB, mz, cw int32
	var mA, aB, mB, gC, gD, mC, mD, gE, cx, cy, mE, mF, mG, dZ, mH, cz int32
	var mI, gF, d0, bA, mJ, cA, mK, gG, mL, mM, gH, cB, aY, mN, mO, mP int32
	var bB, mQ, mR, cC, mS, mT, mU, gI, mV, bC, cD, bD, mW, gJ, cE, cF int32
	var mX, gK, d1, mY, mZ, m0, m1, m2, m3, d2, m4, m5, m6, cG, d3, d4 int32
	var m7, m8, m9, na, nb, nc, nd, d5, ne, gL, nf, ng, d6, nh, gM, ni int32
	var nj, gN, gO, nk, nl, nm, nn, no, np, d7, nq, nr, ns, nt, nu, cH int32
	var cI, bE, nv, gP, ah, gQ, bF, nw, nx, cJ, ny, nz, gR, cK, nA, nB int32
	var nC, d8, nD, nE, nF, aC, nG, gS, nH, nI, nJ, gT, aj, bG, nK, gU int32
	var nL, nM, nN, nO, nP, gV, nQ, nR, cL, gW, nS, d9, nT, nU, nV, nW int32
	var nX, nY, nZ, n0, gX, n1, n2, ea, n3, gY, n4, n5, eb, n6, n7, n8 int32
	var n9, oa, ob, gZ, oc, od, oe, g0, of, g1, og, ec, oh, cM, g2, g3 int32
	var g4, g5, g6, cN, ed, g7, ak, cO, an, cP, oi, oj, aZ, ok, g8, ol int32
	var om, on, oo, op, g9, oq, or, cQ, ha, os, ee, ot, ou, ov, ow, ox int32
	var oy, oz, oA, hb, oB, oC, ef, oD, hc, oE, oF, eg, oG, oH, oI, oJ int32
	var oK, oL, hd, oM, oN, oO, he, oP, as, oQ, hf, cR, oR, hg, oS, oT int32
	var oU, oV, oW, eh, oX, oY, oZ, cS, ei, cT, o0, o1, o2, o3, o4, o5 int32
	var o6, ej, o7, hh, o8, o9, cU, pa, hi, pb, pc, hj, hk, pd, pe, pf int32
	var pg, ph, pi, ek, pj, pk, pl, hl, pm, aD, pn, po, aN, pp, pq, pr int32
	var a0, ps, pt, hm, a1, pu, hn, pv, pw, px, bH, py, pz, cV, ho, pA int32
	var pB, pC, hp, cW, pD, hq, hr, pE, pF, el, hs, bI, ht, pG, pH, bJ int32
	var cX, pI, hu, pJ, pK, pL, pM, pN, pO, em, pP, pQ, pR, cY, en, eo int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, hv, hw, p0, p1, hx, p2, p3, p4 int32
	var p5, p6, p7, p8, ep, p9, qa, qb, hy, qc, eq, qd, er, qe, a2, a3 int32
	var a4, a5, a6, qf, qg, cZ, a7, qh, qi, qj, a8, qk, ql, c0, qm, hz int32
	var qn, qo, qp, qq, qr, hA, qs, qt, aO, hB, qu, qv, qw, qx, qy, qz int32
	var qA, hC, qB, qC, es, qD, qE, et, qF, hD, hE, qG, qH, hF, hG, qI int32
	var qJ, qK, qL, qM, qN, qO, hH, qP, qQ, qR, hI, qS, c1, qT, qU, qV int32
	var qW, hJ, hK, c2, qX, eu, c3, c4, c5, c6, c7, c8, c9, qY, hL, qZ int32
	var q0, q1, q2, q3, hM, q4, q5, aP, hN, q6, q7, q8, q9, ra, rb, rc int32
	var hO, rd, re, ev, rf, rg, ew, rh, hP, hQ, ri, rj, hR, hS, rk, rl int32
	var rm, rn, ro, rp, rq, hT, rr, rs, rt, hU, ru, bK, rv, rw, rx, hV int32
	var ry, da, db, bL, bM, bN, bO, bP, bQ, bR, rz, dc, ex, bS, dd, de int32
	var df, dg, dh, di, rA, rB, rC, rD, rE, rF, ey, rG, rH, rI, dj, ez int32
	var eA, rJ, rK, rL, rM, rN, rO, rP, eB, rQ, hW, rR, rS, eC, rT, hX int32
	var rU, rV, hY, hZ, rW, rX, rY, rZ, r0, r1, eD, r2, r3, r4, r5, r6 int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, r7, h0, h1, at, a9, ba, bb, bc int32
	var bd, be, aQ, bf, r8, r9, sa, h2, dk, sb, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, sc, sd, se, sf, sg, sh, aa, si, sj, sk int32
	_ = qU
	ad = 0
	h3 = m.G1
	if h3 == 2 {
		goto G
	}
	bT = l0
	bg = l1
	ae = l2
	bh = l3
	bU = l4
	bi = l5
	bj = l6
	eM = ad
	bV = ad
	bW = ad
	bX = ad
	bY = ad
	eN = ad
	bZ = ad
	b0 = ad
	eO = ad
	dl = ad
	dm = ad
	b1 = ad
	b2 = ad
	b3 = ad
	b4 = ad
	b5 = ad
	b6 = ad
	b7 = ad
H:
	iy = m.G1
	if iy == 2 {
		goto I
	}
	b8 = ad
J:
	iF = m.G1
	if iF == 0 {
		goto K
	}
	bl = eM
	cc = eN
	bm = eO
L:
	iN = m.G1
	e1 = 0
	if base.B2i32(iN == e1)|base.B2i32(b8 == e1) != 0 {
		goto M
	}
	dt = dm
N:
	jj = m.G1
	if jj == 0 {
		goto O
	}
	bn = dl
P:
	jl = m.G1
	if bn != 0 {
		goto Q
	}
	e9 = 1
R:
	if e9 != 0 {
		goto S
	}
	ce = bn
T:
	jq = m.G1
	if jq == 0 {
		goto U
	}
	fd = bj
	fe = bl
	ff = bm
	fg = b3
	fh = b4
	fi = b6
	fj = b7
V:
	i = bT
	e = bg
	bo = ae
	o = bh
	j = bU
	k = bi
	fk = fd
	fl = fe
	fm = bV
	cf = bW
	X = b8
	ao = bX
	dv = bY
	c = cc
	au = bZ
	av = b0
	f = ff
	p = ce
	g = dt
	fn = b1
	h = b2
	q = fg
	r = fh
	l = b5
	U = fi
	s = fj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if jr == 0 {
		goto X
	}
	fp = bo
	fq = fk
	af = fl
	cg = fm
	n = fn
Y:
	fr = fp
	aE = fq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = m.G1
	if jt == 0 {
		goto aa
	}
	ch = fr
ab:
	jv = m.G1
	if cg != 0 {
		goto ac
	}
	ft = 1
ad:
	if ft != 0 {
		goto ae
	}
	dx = ch
af:
	jz = m.G1
	if jz == 0 {
		goto ag
	}
	fw = dx
	fx = aE
ah:
	fy = fw
	ai = fx
ai:
	jA = m.G1
	if jA == 0 {
		goto aj
	}
	V = fy
	ck = cg
	ap = cf
	aw = dv
ak:
	jB = m.G1
	if jB == 0 {
		goto al
	}
	cm = ai
	dC = af
	aS = ck
	ag = ao
	dD = aw
	aF = au
	aG = av
am:
	jI = m.G1
	if jI|cm == 0 {
		goto an
	}
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(X == 3) != 0 {
		goto ao
	}
	f7 = ap
ap:
	kw = m.G1
	if kw == 0 {
		goto aq
	}
	f8 = aF
	f9 = aG
ar:
	bt = cm
	bu = dC
	aL = aS
	aq = f7
	aM = dD
	ay = f8
	az = f9
c:
	kz = m.G1
	if kz == 0 {
		goto as
	}
	cs = bt
	ct = bu
at:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(X == 4) != 0 {
		goto au
	}
	gb = ct
av:
	kD = m.G1
	if kD == 0 {
		at = cs
		a9 = aL
		ba = aq
		bb = ag
		bc = aM
		bd = ay
		be = az
		aQ = h
		bf = l
		goto b
	}
	al = cs
	ar = gb
	bv = aL
	aV = aq
	aW = ag
	am = aM
	W = ay
	Y = az
d:
	kE = m.G1
	if kE == 0 {
		goto aw
	}
	cu = bv
ax:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(X == 5) != 0 {
		goto ay
	}
	d = cu
az:
	lb = m.G1
	if lb == 0 {
		goto aA
	}
	bx = aV
	ab = aW
aB:
	ld = m.G1
	if bx != 0 {
		goto aC
	}
	gl = 1
aD:
	if gl != 0 {
		goto aE
	}
	ac = bx
aF:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(X == 7) != 0 {
		goto aG
	}
	dR = ar
aH:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(X == 8) != 0 {
		goto aI
	}
	aA = dR
aJ:
	ln = m.G1
	if ln != 0 {
		goto aK
	}
	aX = base.B2i32(aA == 2)
aL:
	lo = m.G1
	if lo == 0 {
		goto aM
	}
	by = al
aN:
	lq = m.G1
	if lq == 0 {
		goto aO
	}
aP:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(X == 9) != 0 {
		goto aQ
	}
aR:
	lX = m.G1
	if lX == 0 {
		goto aS
	}
aT:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(X == 10) != 0 {
		goto aU
	}
	cw = by
aV:
	mA = m.G1
	if mA == 0 {
		goto aW
	}
	aB = cw
aX:
	mB = m.G1
	if mB == 0 {
		goto aY
	}
	cx = aA
	cy = aX
aZ:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(X == 11) != 0 {
		goto a0
	}
	dZ = cx
a1:
	mH = m.G1
	if mH != 0 {
		goto a2
	}
	cz = base.B2i32(dZ != -1)
a3:
	mI = m.G1
	if mI == 0 {
		goto a4
	}
	d0 = cz
	bA = cy
a5:
	mJ = m.G1
	if mJ == 0 {
		goto a6
	}
	cA = d0
a7:
	mK = m.G1
	if mK == 0 {
		goto a8
	}
	cB = cA
	aY = bA
a9:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(X == 12) != 0 {
		goto ba
	}
	bB = cB
bb:
	mQ = m.G1
	if mQ == 0 {
		goto bc
	}
	cC = aB
bd:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(X == 13) != 0 {
		goto be
	}
	gI = cC
bf:
	mV = m.G1
	if mV == 0 {
		goto bg
	}
	bC = gI
	cD = bB
	bD = aY
i:
	mW = m.G1
	if mW == 0 {
		goto bh
	}
	gJ = bC
	cE = cD
	cF = bD
bi:
	mX = m.G1
	if mX == 0 {
		goto bj
	}
	d1 = gJ
bk:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(X == 14) != 0 {
		goto bl
	}
bm:
	nu = m.G1
	if nu == 0 {
		goto bn
	}
	cH = d1
	cI = cE
	bE = cF
bo:
	nv = m.G1
	if nv == 0 {
		goto bp
	}
	ah = cH
	gQ = cI
	bF = bE
bq:
	nw = m.G1
	if nw == 0 {
		goto br
	}
	cJ = gQ
bs:
	ny = m.G1
	if ny == 0 {
		goto bt
	}
	cK = cJ
bu:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(X == 15) != 0 {
		goto bv
	}
	d8 = cK
bw:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(X == 16) != 0 {
		goto bx
	}
	aC = d8
by:
	nG = m.G1
	if nG == 0 {
		goto bz
	}
	aj = ab
	bG = bF
bA:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(X == 17) != 0 {
		goto bB
	}
	g1 = aC
bC:
	og = m.G1
	if og == 0 {
		goto bD
	}
	ak = g1
	cO = ac
	an = bG
	cP = Y
bE:
	oi = m.G1
	if oi == 0 {
		goto bF
	}
	aZ = cO
bG:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(X == 18) != 0 {
		goto bH
	}
	as = cP
bI:
	oQ = m.G1
	if oQ == 0 {
		goto bJ
	}
	cR = aj
bK:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(X == 19) != 0 {
		goto bL
	}
	aD = cR
bM:
	pn = m.G1
	if pn == 0 {
		goto bN
	}
	aN = W
bO:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(X == 20) != 0 {
		goto bP
	}
	a0 = aZ
bQ:
	ps = m.G1
	if ps == 0 {
		goto bR
	}
	a1 = l
bS:
	pu = m.G1
	hn = 0
	if a1&base.B2i32(pu == hn) == hn {
		goto bT
	}
	bI = a0
	ht = aN
bU:
	pG = m.G1
	if pG == 0 {
		goto bV
	}
	bJ = aD
	cX = ht
bW:
	pI = m.G1
	if cX != 0 {
		goto bX
	}
	hu = 1
bY:
	if hu != 0 {
		goto bZ
	}
	er = bJ
b0:
	qe = m.G1
	if qe == 0 {
		goto b1
	}
b2:
	a2 = bI
	a3 = er
	a4 = cX
	a5 = as
	a6 = a1
b3:
	qf = m.G1
	if qf == 0 {
		goto b4
	}
	cZ = ah
	a7 = an
b5:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(X == 24) != 0 {
		goto b6
	}
	a8 = cZ
b7:
	qk = m.G1
	if qk == 0 {
		goto b8
	}
	c0 = ak
b9:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(X == 25) != 0 {
		goto ca
	}
	c1 = c0
cb:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(X == 26) != 0 {
		goto cc
	}
cd:
	qW = m.G1
	if qW != 0 {
		goto ce
	}
	hJ = h
cf:
	hK = c1
	c2 = hJ
cg:
	qX = m.G1
	if qX == 0 {
		goto ch
	}
	eu = a8
	c3 = hK
	c4 = a2
	c5 = a3
	c6 = c2
	c7 = a4
	c8 = a5
	c9 = a6
ci:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(X == 27) != 0 {
		goto cj
	}
	bK = eu
ck:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(X == 28) != 0 {
		goto cl
	}
	hV = bK
cm:
	ry = m.G1
	if ry == 0 {
		goto cn
	}
co:
	da = hV
	db = c3
	bL = d
	bM = c4
	bN = c5
	bO = c6
	bP = c7
	bQ = c8
	bR = c9
g:
	rz = m.G1
	if rz == 0 {
		goto cp
	}
	dc = da
	ex = db
	bS = bL
	dd = bM
	de = bN
	df = bO
	dg = bP
	dh = bQ
	di = bR
j:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(X == 29) != 0 {
		goto cq
	}
cr:
	r6 = m.G1
	if r6 == 0 {
		goto cs
	}
	eE = dc
	eF = bS
	eG = dd
	eH = de
	eI = df
	eJ = dg
	eK = dh
	eL = di
k:
	r7 = m.G1
	if r7 == 0 {
		goto ct
	}
	h0 = eE
	h1 = h
cu:
	at = h0
	a9 = eF
	ba = eG
	bb = eH
	bc = eI
	bd = eJ
	be = eK
	aQ = h1
	bf = eL
b:
	r8 = m.G1
	if r8 == 0 {
		goto cv
	}
cw:
	sa = m.G1
	if sa == 0 {
		goto cx
	}
	h2 = n
cy:
	dk = h2
h:
	sb = m.G1
	if sb == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 100
	h7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	h9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	id = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	il = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	im = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	in = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	io = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ip = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	iq = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	ir = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	is = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	it = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	iu = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	iv = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	iw = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	ix = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bT = h8
	bg = ix
	ae = h9
	bh = ia
	bU = ib
	bi = ic
	bj = id
	eM = ie
	bV = ig
	bW = ih
	bX = ik
	bY = ii
	eN = ij
	bZ = il
	b0 = im
	eO = in
	dl = io
	dm = ip
	b1 = iq
	b2 = ir
	b3 = is
	b4 = it
	b5 = iu
	b6 = iv
	b7 = iw
	goto H
a:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = T
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = t
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(aa)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+96)) = S
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 100
	m.StepsLeft = b
	return 0
I:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	b8 = iE
	goto J
K:
	iG = m.G0
	eP = iG - 160
	m.G0 = eP
	if ae&3 == 0 {
		aR = ae
		goto e
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if iH == 0 {
		goto cA
	}
	b9 = ae + 1
	if b9&3 == 0 {
		aR = b9
		goto e
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if iI == 0 {
		bk = b9
		goto f
	}
	ca = ae + 2
	if ca&3 == 0 {
		aR = ca
		goto e
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if iJ == 0 {
		bk = ca
		goto f
	}
	eQ = 3
	cb = ae + eQ
	if cb&eQ == 0 {
		aR = cb
		goto e
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if iK == 0 {
		bk = cb
		goto f
	}
	dn = ae + 4
	if dn&3 != 0 {
		bk = dn
		goto f
	}
	aR = dn
e:
	eR = aR - 5
	eS = aR - 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 4
	eU = eR + eT
	do = eS + eT
	eV = *(*int32)(unsafe.Add(a, uint32(do)))
	eW = -2139062144
	if (16843008-eV|eV)&eW == eW {
		eR = eU
		eS = do
		goto cB
	}
	eX = eU
	dp = do
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	eZ = eX + eY
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if iL != 0 {
		eX = eZ
		dp = dp + eY
		goto cC
	}
	bk = eZ
f:
	e0 = bk - ae
cD:
	iM = *(*int32)(unsafe.Add(a, uint32(bg)))
	bl = iM
	cc = eP
	bm = e0
	goto L
cA:
	e0 = 0
	goto cD
M:
	e2 = 0
	iO = m.G1
	if iO == 2 {
		goto cE
	}
	cd = bl
	e4 = e2
cF:
	iV = m.G1
	if iV != 0 {
		goto cG
	}
	dq = 0
cH:
	iW = m.G1
	iX = m.G1
	if iX == 2 {
		goto cI
	}
	e5 = e2
cJ:
	if base.B2i32(iW == 0)|base.B2i32(e5 == 0) != 0 {
		goto cK
	}
	dr = cd
cL:
	i6 = m.G1
	if i6 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ji = m.G1
	if ji == 1 {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = dl
		K = dm
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = 0
		goto a
	}
	dt = e8
	goto N
cN:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cd
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = dq
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	e8 = 0
	goto l
cE:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(e3)))
	iU = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	cd = iT
	e4 = iU
	goto cF
cG:
	dq = e4
	goto cH
cI:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	e5 = i3
	goto cJ
cK:
	m.StepsLeft = b - 1
	i4 = Fn4504(m, cd)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto cN
	}
	dr = i4
	goto cL
cM:
	if dr < 0 {
		ds = dq
		goto m
	}
	e6 = dr & 16777215
	i7 = *(*int32)(unsafe.Add(a, _consts[57]))
	if i7 <= e6 {
		ds = 0
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[58])))
	ds = i8
m:
	e8 = ds
	goto l
O:
	jk = *(*int32)(unsafe.Add(a, _consts[59]))
	bn = jk
	goto P
Q:
	e9 = jl
	goto R
S:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(b8 == 1) != 0 {
		goto cO
	}
	du = bn
cP:
	jp = m.G1
	if jp == 0 {
		goto cQ
	}
cR:
	ce = du
	goto T
cO:
	m.StepsLeft = b - 1
	jn = Fn9884(m, 25248551, 9)
	a = m.M
	b = m.StepsLeft
	fa = 1
	jo = m.G1
	if jo == fa {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = bn
		K = dt
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = fa
		goto a
	}
	du = jn
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[59])) = du
	goto cR
U:
	fb = base.B2i32(bi != 2)
	fc = ce << 8
	fd = fc
	fe = fb
	ff = ae + bm
	fg = fc | 14
	fh = ce & 1
	fi = fb & base.B2i32(bj != 0)
	fj = bh + 16
	goto V
X:
	fo = 0
	if uint32(f) <= uint32(bo) {
		dk = fo
		goto h
	}
	if g == 0 {
		goto cS
	}
	js = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dw = js & 16777215
cT:
	fp = dw
	fq = bo
	af = bo
	cg = base.B2i32(uint32(dw) < 3)
	n = fo
	goto Y
cS:
	dw = 0
	goto cT
aa:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	ju = base.B2i32(fs == 47)
	if fs == 47 {
		fy = ju
		ai = aE
		goto ai
	}
	ch = 1
	goto ab
ac:
	ft = jv
	goto ad
ae:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(X == 2) != 0 {
		goto cU
	}
	fu = ch
cV:
	dx = fu
	goto af
cU:
	m.StepsLeft = b - 1
	jx = Fn4547(m, aE, f, g)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		t = i
		u = e
		v = ch
		w = o
		x = j
		y = k
		z = aE
		A = af
		B = cg
		C = cf
		D = ao
		E = dv
		F = c
		G = au
		H = av
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 2
		goto a
	}
	fu = jx
	goto cV
ag:
	ci = dx + aE
	fv = base.B2i32(uint32(ci) < uint32(f))
	if uint32(ci) < uint32(f) {
		fr = fv
		aE = ci
		goto Z
	}
	fw = fv
	fx = ci
	goto ah
aj:
	fz = ai - af
	if uint32(f) <= uint32(ai) {
		dy = ai
		dz = cf
		goto n
	}
	cj = ai
	fA = f - ai
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fC = base.B2i32(fB != 47)
	if fB != 47 {
		dy = cj
		dz = fC
		goto n
	}
	fD = 1
	fE = fA - fD
	if fE != 0 {
		cj = cj + fD
		fA = fE
		goto cW
	}
	dy = f
	dz = fC
n:
	V = dy
	ck = fz - 1
	ap = dz
	aw = fz
	goto ak
al:
	switch ck {
	case 0:
		goto cX
	case 1:
	default:
		al = ai
		ar = af
		bv = ck
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jC = base.B2i32(fH != 46)
	if fH != 46 {
		al = ai
		ar = af
		bv = jC
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	jD = base.B2i32(fI != 46)
	if fI != 46 {
		al = ai
		ar = af
		bv = jD
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	jE = base.B2i32(cl <= bq)
	if cl <= bq {
		da = jE
		db = af
		bL = cl
		bM = ap
		bN = ao
		bO = aw
		bP = bq
		bQ = bp
		bR = l
		goto g
	}
	fJ = bp + 16
	if g == 0 {
		goto cY
	}
	jF = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dA = jF & 16777215
cZ:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	fK = 0
	fL = base.B2i32(jG&32 == fK)
	if fL == fK {
		goto c0
	}
	dB = fJ
c1:
	cm = base.B2i32(2 < uint32(dA))
	dC = dA
	aS = dB + cl
	ag = dB + bq
	dD = fL
	aF = bq
	aG = bp
	goto am
cX:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	fG = base.B2i32(fF == 46)
	if fF == 46 {
		da = ai
		db = af
		bL = fG
		bM = ap
		bN = ao
		bO = aw
		bP = au
		bQ = av
		bR = l
		goto g
	}
	al = ai
	ar = af
	bv = fG
	aV = ap
	aW = ao
	am = aw
	W = au
	Y = av
	goto d
cY:
	dA = 0
	goto cZ
c0:
	jH = *(*int32)(unsafe.Add(a, uint32(fJ)))
	dB = jH
	goto c1
an:
	aT = aS - 1
	br = aS - 2
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 0
	jJ = base.B2i32(uint32(aT) < uint32(ag))
	if uint32(aT) < uint32(ag) {
		bt = aT
		bu = br
		aL = br
		aq = fM
		aM = jJ
		ay = aF
		az = aG
		goto c
	}
	fN = 1
	fO = br - fN
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dE = base.B2i32(fP == 47)
	if fP == 47 {
		aT = aT - fN
		br = fO
		goto c2
	}
	fQ = fO
	aU = br
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = base.B2i32(uint32(aU) < uint32(ag))
	if uint32(aU) < uint32(ag) {
		bt = jK
		bu = fQ
		aL = aU
		aq = fM
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bs = aU - 1
	if jL != 47 {
		fQ = bs
		aU = bs
		goto c3
	}
	aH = bs + 1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = base.B2i32(uint32(aH) <= uint32(ag))
	if uint32(aH) <= uint32(ag) {
		bt = aH
		bu = jM
		aL = bs
		aq = aH
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	dF = aH - 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	jN = base.B2i32(fR == 47)
	if fR == 47 {
		aH = dF
		goto c4
	}
	bt = dF
	bu = jN
	aL = bs
	aq = aH
	aM = dE
	ay = aF
	az = aG
	goto c
ao:
	cn = 0
	jP = m.G1
	if jP == 2 {
		goto c5
	}
	dG = ag
	aJ = aS
	dH = 1
	dI = g
	fS = cn
	fT = cn
	fU = cn
c6:
	j1 = m.G1
	if j1 == 2 {
		goto c7
	}
	fV = cn
c8:
	j8 = m.G1
	if j8 == 0 {
		goto c9
	}
	dJ = fS
	dK = fT
da:
	j9 = m.G1
	if j9 == 0 {
		goto db
	}
	fW = dK
dc:
	ax = dG
	fX = dJ
	co = fW
	fY = fU
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = m.G1
	if ka == 0 {
		goto de
	}
	dL = fX
df:
	kc = m.G1
	if kc == 0 {
		goto dg
	}
	dM = dL
	cq = fY
dh:
	ke = m.G1
	if cq != 0 {
		goto di
	}
	f1 = 1
dj:
	dN = 0
	kf = m.G1
	if base.B2i32(kf == dN)|base.B2i32(fV == dN) != 0 {
		goto dk
	}
	f2 = dN
dl:
	if f2 != 0 {
		goto dm
	}
	f3 = dM
dn:
	ki = m.G1
	if ki != 0 {
		goto do
	}
	f4 = f3 + ax
dp:
	dO = co
	f5 = cq
	cr = f4
dq:
	kj = m.G1
	if kj == 0 {
		goto dr
	}
ds:
	dP = dO
o:
	kl = m.G1
	if kl == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kv = m.G1
	if kv == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cm
		A = dC
		B = aS
		C = ap
		D = ag
		E = dD
		F = c
		G = aF
		H = aG
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 3
		goto a
	}
	f7 = f6
	goto ap
c5:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 28
	jT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(aI)))
	jV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	j0 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dG = jU
	aJ = j0
	dH = jV
	dI = jW
	fS = jX
	fT = jY
	fU = jZ
	goto c6
du:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ax
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = cq
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 28
	f6 = 0
	goto p
c7:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fV = j7
	goto c8
c9:
	dJ = base.B2i32(uint32(aJ) <= uint32(dG))
	dK = 0
	goto da
db:
	if dJ != 0 {
		dP = dK
		goto o
	}
	fW = 0
	goto dc
de:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dL = base.B2i32(kb != 47)
	goto df
dg:
	if dL != 0 {
		dM = 1
		cq = base.B2i32(dH == 0)
		goto dh
	}
	cp = ax + 1
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aJ) <= uint32(cp) {
		dP = co
		goto o
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	f0 = cp + 1
	kd = base.B2i32(fZ == 47)
	if fZ == 47 {
		cp = f0
		goto dv
	}
	dO = ax
	f5 = kd
	cr = f0 - 1
	goto dq
di:
	f1 = ke
	goto dj
dk:
	f2 = f1
	goto dl
dm:
	m.StepsLeft = b - 1
	kg = Fn4547(m, ax, aJ, dI)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto du
	}
	f3 = kg
	goto dn
do:
	f4 = ax
	goto dp
dr:
	kk = base.B2i32(uint32(cr) < uint32(aJ))
	if uint32(cr) < uint32(aJ) {
		ax = cr
		fX = kk
		co = dO
		fY = f5
		goto dd
	}
	goto ds
dt:
	f6 = dP
	goto p
aq:
	kx = *(*int32)(unsafe.Add(a, uint32(e)))
	ky = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = ky
	f9 = kx
	goto ar
as:
	if aq != 0 {
		goto dw
	}
	ga = 0
dx:
	cs = 0
	ct = ay + ga
	goto at
dw:
	ga = aq - ag
	goto dx
au:
	m.StepsLeft = b - 1
	kB = Fn9415(m, az, ct)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cs
		A = ct
		B = aL
		C = aq
		D = ag
		E = aM
		F = c
		G = ay
		H = az
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 4
		goto a
	}
	gb = kB
	goto av
aw:
	kF = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = kF
	goto ax
ay:
	gc = 0
	kH = m.G1
	if kH == 2 {
		goto dy
	}
	bw = cu
	ge = gc
dz:
	kO = m.G1
	if kO == 2 {
		goto dA
	}
	gf = gc
dB:
	kV = m.G1
	if kV == 0 {
		goto dC
	}
	dQ = ge
dD:
	kX = m.G1
	gg = 0
	if base.B2i32(kX == gg)|base.B2i32(gf == gg) != 0 {
		goto dE
	}
	gh = bw
dF:
	k0 = m.G1
	if k0 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	la = m.G1
	if la == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = cu
		C = aV
		D = aW
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 5
		goto a
	}
	d = gj
	goto az
dy:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 8
	kL = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(gd)))
	kN = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	bw = kM
	ge = kN
	goto dz
dH:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bw
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = dQ
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 8
	gj = 0
	goto q
dA:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	gf = kU
	goto dB
dC:
	m.StepsLeft = b - 1
	kW = Fn7518(m, bw)
	a = m.M
	b = m.StepsLeft
	dQ = kW
	goto dD
dE:
	m.StepsLeft = b - 1
	kY = Fn9449(m, dQ, bw)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		goto dH
	}
	gh = kY
	goto dF
dG:
	gj = gh
	goto q
aA:
	gk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	lc = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = base.B2i32(gk <= lc)
	ab = gk
	goto aB
aC:
	gl = ld
	goto aD
aE:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(X == 6) != 0 {
		goto dI
	}
	gn = bx
dJ:
	ac = gn
	goto aF
dI:
	gm = 1
	m.StepsLeft = b - 1
	lf = Fn9457(m, d, 25342699, gm)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == gm {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = bx
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 6
		goto a
	}
	gn = lf
	goto dJ
aG:
	m.StepsLeft = b - 1
	li = Fn9457(m, d, ar, am)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 7
		goto a
	}
	dR = li
	goto aH
aI:
	m.StepsLeft = b - 1
	ll = Fn5914(m, j, d)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = dR
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 8
		goto a
	}
	aA = ll
	goto aJ
aK:
	aX = am
	goto aL
aM:
	if aX != 0 {
		aB = al
		goto aX
	}
	if r != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	lp = Fn9892(m, p)
	a = m.M
	b = m.StepsLeft
	gp = lp
dL:
	by = base.B2i32(gp != aA)
	goto aN
dK:
	gp = q
	goto dL
aO:
	if by != 0 {
		goto aT
	}
	if k != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 32
	dk = -1
	goto h
aQ:
	ls = m.G1
	if ls == 2 {
		goto dM
	}
	cv = 25298086
	dT = 32
	dU = d
dN:
	lA = m.G1
	if lA == 2 {
		goto dO
	}
	dV = 0
dP:
	lH = m.G1
	gq = 0
	if base.B2i32(lH == gq)|base.B2i32(dV == gq) != 0 {
		goto dQ
	}
	dW = cv
dR:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(dV == 1) != 0 {
		goto dS
	}
dT:
	lM = m.G1
	if lM == 0 {
		goto dU
	}
dV:
	lW = m.G1
	if lW == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 9
		goto a
	}
	goto aR
dM:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 12
	lw = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(dS)))
	ly = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	cv = lx
	dT = ly
	dU = lz
	goto dN
r:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = gt
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = gs
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	goto dV
dO:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	dV = lG
	goto dP
dQ:
	m.StepsLeft = b - 1
	lI = Fn5113(m, cv, dT, dU)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		gs = cv
		gt = 0
		goto r
	}
	dW = lI
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn5150(m, dW)
	a = m.M
	b = m.StepsLeft
	gr = 1
	lL = m.G1
	if lL == gr {
		gs = dW
		gt = gr
		goto r
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gu = 0
	lZ = m.G1
	if lZ == 2 {
		goto dW
	}
	bz = aA
	gw = gu
dX:
	md = m.G1
	if md == 2 {
		goto dY
	}
	gx = gu
dZ:
	mk = m.G1
	if mk == 0 {
		goto d0
	}
	dY = gw
d1:
	mm = m.G1
	gy = 0
	if base.B2i32(mm == gy)|base.B2i32(gx == gy) != 0 {
		goto d2
	}
	gz = bz
d3:
	mp = m.G1
	if mp == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mz = m.G1
	if mz == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 10
		goto a
	}
	cw = gB
	goto aV
dW:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(gv)))
	mc = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	bz = mb
	gw = mc
	goto dX
d5:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = 0
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bz
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = dY
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	gB = 0
	goto s
dY:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	gx = mj
	goto dZ
d0:
	m.StepsLeft = b - 1
	ml = Fn7518(m, bz)
	a = m.M
	b = m.StepsLeft
	dY = ml
	goto d1
d2:
	m.StepsLeft = b - 1
	mn = Fn9449(m, dY, bz)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto d5
	}
	gz = mn
	goto d3
d4:
	gB = gz
	goto s
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	da = cw
	db = aA
	bL = d
	bM = ac
	bN = ab
	bO = aX
	bP = W
	bQ = Y
	bR = l
	goto g
aY:
	gC = d + 16
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	mC = base.B2i32(gD&32 == 0)
	if gD&32 == 0 {
		goto d6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = mD
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gE
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cx = c + 152
	cy = mC
	goto aZ
d6:
	gE = gC
	goto d7
a0:
	m.StepsLeft = b - 1
	mF = Fn10089(m, 2730, cx, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cx
		B = d
		C = ac
		D = ab
		E = cy
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 11
		goto a
	}
	dZ = mF
	goto a1
a2:
	cz = dZ
	goto a3
a4:
	if cz != 0 {
		ah = aB
		gQ = cz
		bF = cy
		goto bq
	}
	gF = *(*int32)(unsafe.Add(a, _consts[60]))
	d0 = gF
	bA = base.B2i32(gF != 44)
	goto a5
a6:
	if bA != 0 {
		gJ = aB
		cE = d0
		cF = bA
		goto bi
	}
	cA = base.B2i32(o == 2)
	goto a7
a8:
	if cA != 0 {
		bC = aB
		cD = cA
		bD = bA
		goto i
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	mL = base.B2i32(gG&32 == 0)
	if gG&32 == 0 {
		goto d8
	}
	mM = *(*int32)(unsafe.Add(a, uint32(s)))
	gH = mM
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gH
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cB = c + 152
	aY = mL
	goto a9
d8:
	gH = s
	goto d9
ba:
	m.StepsLeft = b - 1
	mO = Fn10089(m, 2619, cB, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 12
		goto a
	}
	bB = mO
	goto bb
bc:
	if bB != 0 {
		bC = aB
		cD = bB
		bD = aY
		goto i
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = mR
	goto bd
be:
	m.StepsLeft = b - 1
	mT = Fn9497(m, cC, o)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cC
		A = bB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 13
		goto a
	}
	gI = mT
	goto bf
bg:
	at = 1
	a9 = d
	ba = ac
	bb = ab
	bc = aY
	bd = W
	be = Y
	aQ = 0
	bf = l
	goto b
bh:
	if k != 0 {
		cH = bC
		cI = cD
		bE = bD
		goto bo
	}
	eE = bC
	eF = d
	eG = ac
	eH = ab
	eI = bD
	eJ = W
	eK = Y
	eL = l
	goto k
bj:
	gK = base.B2i32(k == 0)
	if k == 0 {
		eE = gK
		eF = d
		eG = ac
		eH = ab
		eI = cF
		eJ = W
		eK = Y
		eL = l
		goto k
	}
	d1 = gK
	goto bk
bl:
	mZ = m.G1
	if mZ == 2 {
		goto ea
	}
	cG = 25298086
	d3 = cE
	d4 = d
eb:
	m7 = m.G1
	if m7 == 2 {
		goto ec
	}
	d5 = 0
ed:
	ne = m.G1
	gL = 0
	if base.B2i32(ne == gL)|base.B2i32(d5 == gL) != 0 {
		goto ee
	}
	d6 = cG
ef:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d5 == 1) != 0 {
		goto eg
	}
eh:
	nj = m.G1
	if nj == 0 {
		goto ei
	}
ej:
	nt = m.G1
	if nt == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = d1
		A = cE
		B = d
		C = ac
		D = ab
		E = cF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 14
		goto a
	}
	goto bm
ea:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 12
	m3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m5 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	cG = m4
	d3 = m5
	d4 = m6
	goto eb
t:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gO
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gN
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d4
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	goto ej
ec:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	d5 = nd
	goto ed
ee:
	m.StepsLeft = b - 1
	nf = Fn5113(m, cG, d3, d4)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		gN = cG
		gO = 0
		goto t
	}
	d6 = nf
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5150(m, d6)
	a = m.M
	b = m.StepsLeft
	gM = 1
	ni = m.G1
	if ni == gM {
		gN = d6
		gO = gM
		goto t
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if U == 0 {
		dc = cH
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gP != 0 {
		dc = gP
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	at = 5
	a9 = d
	ba = ac
	bb = ab
	bc = bE
	bd = W
	be = Y
	aQ = h
	bf = l
	goto b
br:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cJ = base.B2i32(nx&61440 != 40960)
	goto bs
bt:
	if cJ != 0 {
		eu = ah
		c3 = cJ
		c4 = ac
		c5 = ab
		c6 = bF
		c7 = W
		c8 = Y
		c9 = l
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	if r != 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	nz = Fn9892(m, p)
	a = m.M
	b = m.StepsLeft
	gR = nz
el:
	cK = gR
	goto bu
ek:
	gR = q
	goto el
bv:
	m.StepsLeft = b - 1
	nB = Fn5930(m, j, d, cK)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = cK
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 15
		goto a
	}
	d8 = nB
	goto bw
bx:
	m.StepsLeft = b - 1
	nE = Fn5348(m, d, g)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = d8
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 16
		goto a
	}
	aC = nE
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aC
	gS = aC + 16
	nH = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if nI&32 != 0 {
		goto em
	}
	gT = gS
en:
	aj = gT
	bG = nH
	goto bA
em:
	nJ = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = nJ
	goto en
bB:
	gU = 0
	nL = m.G1
	if nL == 2 {
		goto eo
	}
	cL = aC
	gW = gU
ep:
	nS = m.G1
	if nS != 0 {
		goto eq
	}
	d9 = 0
er:
	nT = m.G1
	nU = m.G1
	if nU == 2 {
		goto es
	}
	gX = gU
et:
	if base.B2i32(nT == 0)|base.B2i32(gX == 0) != 0 {
		goto eu
	}
	ea = cL
ev:
	n3 = m.G1
	if n3 == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	of = m.G1
	if of == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = aC
		B = d
		C = ac
		D = aj
		E = bG
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 17
		goto a
	}
	g1 = g0
	goto bC
ex:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cL
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = d9
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 8
	g0 = 0
	goto u
eo:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 8
	nP = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gV)))
	nR = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	cL = nQ
	gW = nR
	goto ep
eq:
	d9 = gW
	goto er
es:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	gX = n0
	goto et
eu:
	m.StepsLeft = b - 1
	n1 = Fn4504(m, cL)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto ex
	}
	ea = n1
	goto ev
ew:
	if ea < 0 {
		eb = d9
		goto v
	}
	gY = ea & 16777215
	n4 = *(*int32)(unsafe.Add(a, _consts[57]))
	if n4 <= gY {
		eb = 0
		goto v
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(gY<<4)+uint32(_consts[58])))
	eb = n5
v:
	g0 = eb
	goto u
bD:
	ec = bG + aj
	oh = base.B2i32(uint32(ec) <= uint32(aj))
	if uint32(ec) <= uint32(aj) {
		cN = aj
		ed = oh
		goto w
	}
	cM = aj
	g2 = bG
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	g4 = base.B2i32(g3 != 47)
	if g3 != 47 {
		cN = cM
		ed = g4
		goto w
	}
	g5 = 1
	g6 = g2 - g5
	if g6 != 0 {
		cM = cM + g5
		g2 = g6
		goto ey
	}
	cN = ec
	ed = g4
w:
	g7 = cN - aj
	ak = cN
	cO = base.B2i32(g7 <= 0)
	an = g7
	cP = ed
	goto bE
bF:
	if cO != 0 {
		a2 = cO
		a3 = aj
		a4 = W
		a5 = cP
		a6 = l
		goto b3
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aZ = oj
	goto bG
bH:
	g8 = 0
	ol = m.G1
	if ol == 2 {
		goto ez
	}
	cQ = aZ
	ha = g8
eA:
	os = m.G1
	if os != 0 {
		goto eB
	}
	ee = 0
eC:
	ot = m.G1
	ou = m.G1
	if ou == 2 {
		goto eD
	}
	hb = g8
eE:
	if base.B2i32(ot == 0)|base.B2i32(hb == 0) != 0 {
		goto eF
	}
	ef = cQ
eG:
	oD = m.G1
	if oD == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oP = m.G1
	if oP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aj
		E = an
		F = c
		G = W
		H = cP
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 18
		goto a
	}
	as = he
	goto bI
eI:
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = 0
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 4
	oL = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = ee
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 8
	he = 0
	goto x
ez:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 8
	op = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(g9)))
	or = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	cQ = oq
	ha = or
	goto eA
eB:
	ee = ha
	goto eC
eD:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	hb = oA
	goto eE
eF:
	m.StepsLeft = b - 1
	oB = Fn4504(m, cQ)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto eI
	}
	ef = oB
	goto eG
eH:
	if ef < 0 {
		eg = ee
		goto y
	}
	hc = ef & 16777215
	oE = *(*int32)(unsafe.Add(a, _consts[57]))
	if oE <= hc {
		eg = 0
		goto y
	}
	oF = *(*int32)(unsafe.Add(a, uint32(hc<<4)+uint32(_consts[58])))
	eg = oF
y:
	he = eg
	goto x
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hf
	cR = hf
	goto bK
bL:
	hg = 0
	oS = m.G1
	if oS == 2 {
		goto eJ
	}
	cS = cR
	ei = hg
	cT = an
eK:
	o0 = m.G1
	if o0 == 2 {
		goto eL
	}
	ej = hg
eM:
	o7 = m.G1
	hh = 0
	if base.B2i32(o7 == hh)|base.B2i32(ej == hh) != 0 {
		goto eN
	}
	cU = cT
eO:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(ej == 1) != 0 {
		goto eP
	}
eQ:
	pc = m.G1
	if pc == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pm = m.G1
	if pm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = cR
		E = an
		F = c
		G = W
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 19
		goto a
	}
	aD = hl
	goto bM
eJ:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(eh)))
	oY = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	cS = oX
	ei = oY
	cT = oZ
	goto eK
A:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = hk
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = cS
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = hj
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	hl = 0
	goto z
eL:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	ej = o6
	goto eM
eN:
	m.StepsLeft = b - 1
	o8 = Fn9529(m, cS, ei, cT)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		hj = cT
		hk = 0
		goto A
	}
	cU = o8
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn9509(m, cU, cS)
	a = m.M
	b = m.StepsLeft
	hi = 1
	pb = m.G1
	if pb == hi {
		hj = cU
		hk = hi
		goto A
	}
	goto eQ
eR:
	hl = cU
	goto z
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aD
	po = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = po
	goto bO
bP:
	m.StepsLeft = b - 1
	pq = Fn4539(m, aN, aD)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 20
		goto a
	}
	a0 = pq
	goto bQ
bR:
	if a0 == 0 {
		goto eS
	}
	pt = *(*int32)(unsafe.Add(a, uint32(a0+68)))
	hm = pt & 16777215
eT:
	a1 = base.B2i32(hm != 2)
	goto bS
eS:
	hm = 0
	goto eT
bT:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(X == 21) != 0 {
		goto eU
	}
	bH = a0
eV:
	py = m.G1
	pz = m.G1
	if pz != 0 {
		goto eW
	}
	cV = base.B2i32(bH != 2)
eX:
	if cV != 0 {
		goto eY
	}
	ho = 1
eZ:
	if ho != 0 {
		goto e0
	}
	cW = bH
e1:
	pD = m.G1
	if pD != 0 {
		goto e2
	}
	hq = 0
	if cW < hq {
		el = hq
		goto B
	}
	hr = cW & 16777215
	pE = *(*int32)(unsafe.Add(a, _consts[57]))
	if pE <= hr {
		el = 0
		goto B
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hr<<4)+uint32(_consts[58])))
	el = pF
B:
	hs = el
e3:
	bI = hs
	ht = cV
	goto bU
eU:
	m.StepsLeft = b - 1
	pw = Fn4504(m, aN)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = a0
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 21
		goto a
	}
	bH = pw
	goto eV
eW:
	cV = aN
	goto eX
eY:
	ho = py
	goto eZ
e0:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(X == 22) != 0 {
		goto e4
	}
	hp = bH
e5:
	cW = hp
	goto e1
e4:
	m.StepsLeft = b - 1
	pB = Fn4504(m, aD)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bH
		D = aD
		E = an
		F = c
		G = cV
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 22
		goto a
	}
	hp = pB
	goto e5
e2:
	hs = cW
	goto e3
bV:
	pH = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bJ = pH
	cX = base.B2i32(bI == as)
	goto bW
bX:
	hu = pI
	goto bY
bZ:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(X == 23) != 0 {
		goto e6
	}
	eq = bJ
e7:
	qd = m.G1
	if qd == 0 {
		goto e8
	}
e9:
	er = eq
	goto b0
e6:
	pK = m.G1
	if pK == 2 {
		goto fa
	}
	cY = bJ
	en = as
	eo = bI
fb:
	pS = m.G1
	pT = m.G1
	if pT == 2 {
		goto fc
	}
	hv = 0
fd:
	if base.B2i32(pS == 0)|base.B2i32(hv == 0) != 0 {
		goto fe
	}
	hx = cY
ff:
	p2 = m.G1
	if p2 == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qc = m.G1
	if qc == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bI
		D = bJ
		E = an
		F = c
		G = cX
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 23
		goto a
	}
	eq = hy
	goto e7
fa:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 12
	pO = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(em)))
	pQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(em)+8))
	cY = pP
	en = pQ
	eo = pR
	goto fb
fh:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = hw
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cY
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = eo
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	hy = 0
	goto C
fc:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	hv = pZ
	goto fd
fe:
	hw = 0
	m.StepsLeft = b - 1
	p0 = Fn9448(m, cY, en, eo, hw, 2)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto fh
	}
	hx = p0
	goto ff
fg:
	hy = hx
	goto C
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eq
	goto e9
b1:
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	goto b2
b4:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cZ = base.B2i32(qg == 0)
	a7 = -1
	goto b5
b6:
	m.StepsLeft = b - 1
	qi = Fn5511(m, i, e, ak, d, j, k, cZ)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cZ
		A = ak
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 24
		goto a
	}
	a8 = qi
	goto b7
b8:
	if a8 != 0 {
		hK = ak
		c2 = a7
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 152
	ql = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = ql
	goto b9
ca:
	hz = 0
	qn = m.G1
	if qn == 2 {
		goto fi
	}
	aO = c0
	hB = hz
fj:
	qu = m.G1
	if qu == 2 {
		goto fk
	}
	hC = hz
fl:
	qB = m.G1
	if qB == 0 {
		goto fm
	}
	es = hB
fn:
	qD = m.G1
	if qD == 0 {
		goto fo
	}
	et = es
fp:
	qF = m.G1
	hD = 0
	if base.B2i32(qF == hD)|base.B2i32(hC == hD) != 0 {
		goto fq
	}
	hF = aO
fr:
	hG = hF
fs:
	qI = m.G1
	if qI == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qS = m.G1
	if qS == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c0
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 25
		goto a
	}
	c1 = hI
	goto cb
fi:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 8
	qr = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(hA)))
	qt = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	aO = qs
	hB = qt
	goto fj
fu:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aO
	*(*int32)(unsafe.Add(a, uint32(hH)+4)) = et
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	hI = 0
	goto D
fk:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	hC = qA
	goto fl
fm:
	qC = *(*int32)(unsafe.Add(a, uint32(aO)))
	es = base.B2i32(qC&18432 == 2048)
	goto fn
fo:
	if es != 0 {
		hG = aO
		goto fs
	}
	m.StepsLeft = b - 1
	qE = Fn7518(m, aO)
	a = m.M
	b = m.StepsLeft
	et = qE
	goto fp
fq:
	hE = 1
	m.StepsLeft = b - 1
	qG = Fn9419(m, et, aO, hE)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == hE {
		goto fu
	}
	hF = qG
	goto fr
ft:
	hI = hG
	goto D
cc:
	m.StepsLeft = b - 1
	qU = Fn5930(m, j, d, c1)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c1
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 26
		goto a
	}
	goto cd
ce:
	hJ = a7
	goto cf
ch:
	at = base.B2i32(a8 != 0)
	a9 = d
	ba = a2
	bb = a3
	bc = c2
	bd = a4
	be = a5
	aQ = c2
	bf = a6
	goto b
cj:
	hL = 0
	qZ = m.G1
	if qZ == 2 {
		goto fv
	}
	aP = d
	hN = hL
fw:
	q6 = m.G1
	if q6 == 2 {
		goto fx
	}
	hO = hL
fy:
	rd = m.G1
	if rd == 0 {
		goto fz
	}
	ev = hN
fA:
	rf = m.G1
	if rf == 0 {
		goto fB
	}
	ew = ev
fC:
	rh = m.G1
	hP = 0
	if base.B2i32(rh == hP)|base.B2i32(hO == hP) != 0 {
		goto fD
	}
	hR = aP
fE:
	hS = hR
fF:
	rk = m.G1
	if rk == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ru = m.G1
	if ru == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = eu
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 27
		goto a
	}
	bK = hU
	goto ck
fv:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 8
	q3 = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hM)))
	q5 = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	aP = q4
	hN = q5
	goto fw
fH:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = 0
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aP
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = ew
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 8
	hU = 0
	goto E
fx:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 4
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	hO = rc
	goto fy
fz:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	ev = base.B2i32(re&18432 == 2048)
	goto fA
fB:
	if ev != 0 {
		hS = aP
		goto fF
	}
	m.StepsLeft = b - 1
	rg = Fn7518(m, aP)
	a = m.M
	b = m.StepsLeft
	ew = rg
	goto fC
fD:
	hQ = 1
	m.StepsLeft = b - 1
	ri = Fn9419(m, ew, aP, hQ)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == hQ {
		goto fH
	}
	hR = ri
	goto fE
fG:
	hU = hS
	goto E
cl:
	m.StepsLeft = b - 1
	rw = Fn5930(m, j, bK, bK)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = bK
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 28
		goto a
	}
	hV = rw
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto co
cp:
	at = 0
	a9 = bL
	ba = bM
	bb = bN
	bc = bO
	bd = bP
	be = bQ
	aQ = h
	bf = bR
	goto b
cq:
	rB = m.G1
	if rB == 2 {
		goto fI
	}
	dj = 25298086
	ez = 44
	eA = bS
fJ:
	rJ = m.G1
	if rJ == 2 {
		goto fK
	}
	eB = 0
fL:
	rQ = m.G1
	hW = 0
	if base.B2i32(rQ == hW)|base.B2i32(eB == hW) != 0 {
		goto fM
	}
	eC = dj
fN:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(eB == 1) != 0 {
		goto fO
	}
fP:
	rV = m.G1
	if rV == 0 {
		goto fQ
	}
fR:
	r5 = m.G1
	if r5 == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = dc
		A = ex
		B = bS
		C = dd
		D = de
		E = df
		F = c
		G = dg
		H = dh
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = di
		R = U
		S = s
		T = 29
		goto a
	}
	goto cr
fI:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 12
	rF = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(rF)))
	rG = *(*int32)(unsafe.Add(a, uint32(ey)))
	rH = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	dj = rG
	ez = rH
	eA = rI
	goto fJ
F:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = hZ
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = hY
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = eA
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 12
	goto fR
fK:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	eB = rP
	goto fL
fM:
	m.StepsLeft = b - 1
	rR = Fn5113(m, dj, ez, eA)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		hY = dj
		hZ = 0
		goto F
	}
	eC = rR
	goto fN
fO:
	m.StepsLeft = b - 1
	Fn5150(m, eC)
	a = m.M
	b = m.StepsLeft
	hX = 1
	rU = m.G1
	if rU == hX {
		hY = eC
		hZ = hX
		goto F
	}
	goto fP
fQ:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	h0 = 1
	h1 = -1
	goto cu
cv:
	r9 = base.B2i32(at == 0)
	if at == 0 {
		bo = V
		fk = at
		fl = r9
		fm = a9
		cf = ba
		ao = bb
		dv = bc
		au = bd
		av = be
		fn = n
		h = aQ
		l = bf
		goto W
	}
	goto cw
cx:
	if at == 5 {
		dk = n
		goto h
	}
	h2 = aQ
	goto cy
cz:
	m.G0 = c + 160
	m.StepsLeft = b
	return dk
}
func Fn5765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, kw, kx, ky, kz, kA, s, kB, kC, kD, kE, kF, kG, kH, cx, a2 int32
	var n, c, ex, ey, a3, kI, kJ, kK, kL, kM, kN, kO, d, kP, ez, a4 int32
	var o, kQ, cy, eA, eB, eC, cz, a5, kR, eD, eE, kS, kT, kU, kV, kW int32
	var eF, kX, kY, a6, eG, kZ, k0, k1, k2, k3, k4, k5, eH, k6, k7, a7 int32
	var k8, eI, cA, k9, la, v, lb, eJ, lc, eK, ld, le, lf, lg, lh, li int32
	var eL, lj, lk, ll, eM, lm, cB, ln, q, l, lo, a8, lp, eN, aw, w int32
	var eO, lq, lr, eP, ls, lt, lu, lv, lw, eQ, lx, ly, a9, eR, lz, lA int32
	var lB, lC, lD, lE, lF, eS, lG, lH, ba, lI, eT, cC, lJ, lK, x, lL int32
	var eU, lM, eV, lN, lO, lP, lQ, lR, lS, eW, lT, lU, lV, eX, eY, lW int32
	var eZ, bb, lX, lY, lZ, cD, l4, bc, l5, l6, l7, bd, e0, e1, cE, p int32
	var l8, l9, e2, ma, e3, mb, e4, mc, e5, md, e6, t, e7, me, e8, mf int32
	var e9, mg, fa, mh, fb, fc, be, cF, cG, mi, fd, mj, mk, ml, mm, mn int32
	var fe, mo, mp, bf, ff, mq, mr, ms, mt, mu, mv, mw, fg, mx, my, bg int32
	var mz, fh, cH, mA, mB, y, mC, fi, mD, fj, mE, mF, mG, mH, mI, mJ int32
	var fk, mK, mL, mM, fl, mN, fm, bh, bi, bj, mO, mP, mQ, fn, mR, bk int32
	var fo, fp, fq, cI, cJ, cK, mS, mT, mU, fr, cL, fs, ft, cM, bl, cN int32
	var mV, fu, mW, mX, mY, mZ, m0, fv, m1, m2, bm, fw, m3, m4, m5, m6 int32
	var m7, m8, m9, fx, na, nb, bn, nc, fy, cO, nd, ne, z, nf, fz, ng int32
	var fA, nh, ni, nj, nk, nl, nm, fB, nn, no, np, fC, nq, cP, nr, ax int32
	var r, A, fD, ay, fE, ns, nt, nu, nv, fF, az, B, fG, nw, nx, fH int32
	var ny, nz, nA, nB, nC, fI, nD, nE, bo, fJ, nF, nG, nH, nI, nJ, nK int32
	var nL, fK, nM, nN, bp, nO, fL, cQ, nP, nQ, C, nR, fM, nS, fN, nT int32
	var nU, nV, nW, nX, nY, fO, nZ, n0, n1, fP, n2, fQ, bq, n3, n4, n5 int32
	var fR, n6, br, fS, fT, fU, fV, cR, cS, cT, cU, cV, n7, cW, fW, fX int32
	var cX, bs, n8, fY, n9, oa, ob, oc, od, fZ, oe, of, bt, f0, og, oh int32
	var oi, oj, ok, ol, om, f1, on, oo, bu, op, f2, cY, oq, or, D, os int32
	var f3, ot, f4, ou, ov, ow, ox, oy, oz, f5, oA, oB, oC, f6, oD, cZ int32
	var oE, aA, E, F, f7, aB, f8, oF, f9, aC, G, ga, oG, oH, gb, oI int32
	var oJ, oK, oL, oM, gc, oN, oO, bv, gd, oP, oQ, oR, oS, oT, oU, oV int32
	var ge, oW, oX, bw, oY, gf, c0, oZ, o0, H, o1, gg, o2, gh, o3, o4 int32
	var o5, o6, o7, o8, gi, o9, pa, pb, gj, pc, gk, bx, pd, pe, pf, gl int32
	var pg, by, gm, gn, gp, gq, c1, c2, c3, c4, c5, ph, c6, gr, gs, c7 int32
	var bz, pi, gt, pj, pk, pl, pm, pn, gu, po, pp, bA, gv, pq, pr, ps int32
	var pt, pu, pv, pw, gw, px, py, bB, pz, gx, c8, pA, pB, I, pC, gy int32
	var pD, gz, pE, pF, pG, pH, pI, pJ, gA, pK, pL, pM, gB, pN, c9, pO int32
	var aD, J, K, gC, aE, gD, pP, gE, aF, L, gF, pQ, pR, gG, pS, pT int32
	var pU, pV, pW, gH, pX, pY, bC, gI, pZ, p0, p1, p2, p3, p4, p5, gJ int32
	var p6, p7, bD, p8, gK, da, p9, qa, N, qb, gL, qc, gM, qd, qe, qf int32
	var qg, qh, qi, gN, qj, qk, ql, gO, qm, gP, bE, qn, qo, qp, gQ, qq int32
	var bF, gR, gS, gT, gU, db, dc, dd, de, df, qr, dg, gV, gW, dh, bG int32
	var qs, gX, qt, qu, qv, qw, qx, gY, qy, qz, bH, gZ, qA, qB, qC, qD int32
	var qE, qF, qG, g0, qH, qI, bI, qJ, g1, di, qK, qL, O, qM, g2, qN int32
	var g3, qO, qP, qQ, qR, qS, qT, g4, qU, qV, qW, g5, qX, dj, qY, aG int32
	var P, Q, g6, aH, R, qZ, g7, aI, g8, q0, g9, q1, ha, q2, q3, q4 int32
	var q5, q6, hb, q7, q8, bJ, hc, q9, ra, rb, rc, rd, re, rf, hd, rg int32
	var rh, bK, ri, he, dk, rj, rk, S, rl, hf, rm, hg, rn, ro, rp, rq int32
	var rr, rs, hh, rt, ru, rv, hi, rw, hj, bL, rx, ry, rz, hk, rA, bM int32
	var hl, hm, hn, dl, dm, dn, do, dp, dq, rB, rC, rD, dr, ho, hp, ds int32
	var bN, rE, hq, rF, rG, rH, rI, rJ, hr, rK, rL, bO, hs, rM, rN, rO int32
	var rP, rQ, rR, rS, ht, rT, rU, bP, rV, hu, dt, rW, rX, T, rY, hv int32
	var rZ, hw, r0, r1, r2, r3, r4, r5, hx, r6, r7, r8, hy, r9, du, sa int32
	var dv, U, V, hz, aJ, aK, sb, sc, sd, hA, aL, W, hB, se, sf, hC int32
	var sg, sh, si, sj, sk, hD, sl, sm, bQ, hE, sn, so, sp, sq, sr, ss int32
	var st, hF, su, sv, bR, sw, hG, dw, sx, sy, X, sz, hH, sA, hI, sB int32
	var sC, sD, sE, sF, sG, hJ, sH, sI, sJ, hK, sK, hL, bS, sL, sM, sN int32
	var hM, sO, bT, hN, hO, hP, hQ, dx, dy, dz, dA, dB, sP, dC, hR, hS int32
	var dD, bU, sQ, hT, sR, sS, sT, sU, sV, hU, sW, sX, bV, hV, sY, sZ int32
	var s0, s1, s2, s3, s4, hW, s5, s6, bW, s7, hX, dE, s8, s9, Y, ta int32
	var hY, tb, hZ, tc, td, te, tf, tg, th, h0, ti, tj, tk, h1, tl, dF int32
	var tm, h2, Z, aa, h3, aM, aN, tn, h4, aO, ab, h5, to, tp, h6, tq int32
	var tr, ts, tt, tu, h7, tv, tw, bX, h8, tx, ty, tz, tA, tB, tC, tD int32
	var h9, tE, tF, bY, tG, ia, dG, tH, tI, ac, tJ, ib, tK, ic, tL, tM int32
	var tN, tO, tP, tQ, id, tR, tS, tT, ie, tU, ig, bZ, tV, tW, tX, ih int32
	var tY, b0, ii, ij, ik, il, dH, dI, dJ, dK, dL, tZ, dM, im, in, dN int32
	var b1, t0, io, t1, t2, t3, t4, t5, ip, t6, t7, b2, iq, t8, t9, ua int32
	var ub, uc, ud, ue, ir, uf, ug, b3, uh, is, dO, ui, uj, ad, uk, it int32
	var ul, iu, um, un, uo, up, uq, ur, iv, us, ut, uu, iw, uv, dP, uw int32
	var ix, ae, af, iy, aP, aQ, ux, iz, aR, ag, iA, uy, uz, iB, uA, uB int32
	var uC, uD, uE, iC, uF, uG, b4, iD, uH, uI, uJ, uK, uL, uM, uN, iE int32
	var uO, uP, b5, uQ, iF, dQ, uR, uS, ah, uT, iG, uU, iH, uV, uW, uX int32
	var uY, uZ, u0, iI, u1, u2, u3, iJ, u4, iK, b6, u5, u6, u7, iL, u8 int32
	var b7, iM, iN, iO, iP, dR, dS, dT, dU, dV, u9, dW, iQ, iR, dX, b8 int32
	var va, iS, vb, vc, vd, ve, vf, iT, vg, vh, b9, iU, vi, vj, vk, vl int32
	var vm, vn, vo, iV, vp, vq, ca, vr, iW, dY, vs, vt, ai, vu, iX, vv int32
	var iY, vw, vx, vy, vz, vA, vB, iZ, vC, vD, vE, i0, vF, dZ, vG, i1 int32
	var aj, ak, i2, aS, aT, vH, i3, aU, al, i4, vI, vJ, i5, vK, vL, vM int32
	var vN, vO, i6, vP, vQ, cb, i7, vR, vS, vT, vU, vV, vW, vX, i8, vY int32
	var vZ, cc, v0, i9, d0, v1, v2, am, v3, ja, v4, jb, v5, v6, v7, v8 int32
	var v9, wa, jc, wb, wc, wd, jd, we, je, cd, wf, wg, wh, jf, wi, ce int32
	var jg, jh, ji, jj, d1, d2, d3, d4, d5, wj, d6, jk, jl, d7, cf, wk int32
	var jm, wl, wm, wn, wo, wp, jn, wq, wr, cg, jo, ws, wt, wu, wv, ww int32
	var wx, wy, jp, wz, wA, ch, wB, jq, d8, wC, wD, an, wE, jr, wF, js int32
	var wG, wH, wI, wJ, wK, wL, jt, wM, wN, wO, ju, wP, d9, wQ, jv, ao int32
	var ap, aq, aV, aW, wR, jw, aX, jx, wS, jy, wT, jz, wU, wV, wW, wX int32
	var wY, jA, wZ, w0, ci, jB, w1, w2, w3, w4, w5, w6, w7, jC, w8, w9 int32
	var cj, xa, jD, ea, xb, xc, ar, xd, jE, xe, jF, xf, xg, xh, xi, xj int32
	var xk, jG, xl, xm, xn, jH, xo, jI, ck, xp, xq, xr, jJ, xs, cl, jK int32
	var jL, jM, jN, eb, ec, ed, ee, ef, xt, eg, jO, jP, eh, cm, xu, jQ int32
	var xv, xw, xx, xy, xz, jR, xA, xB, cn, jS, xC, xD, xE, xF, xG, xH int32
	var xI, jT, xJ, xK, co, xL, jU, ei, xM, xN, as, xO, jV, xP, jW, xQ int32
	var xR, xS, xT, xU, xV, jX, xW, xX, xY, jY, xZ, ej, x0, jZ, ek, aY int32
	var cp, aZ, cq, x1, j0, cr, a0, x2, j1, j2, x3, j3, x4, x5, x6, x7 int32
	var x8, j4, x9, ya, cs, j5, yb, yc, yd, ye, yf, yg, yh, j6, yi, yj int32
	var ct, yk, j7, el, yl, ym, at, yn, j8, yo, j9, yp, yq, yr, ys, yt int32
	var yu, ka, yv, yw, yx, kb, yy, kc, em, cu, yz, yA, yB, kd, ke, kf int32
	var en, kg, kh, ki, yC, kj, eo, au, ep, eq, er, es, yD, yE, yF, yG int32
	var et, kk, kl, eu, ev, yH, km, yI, yJ, yK, yL, yM, kn, yN, yO, cv int32
	var ko, yP, yQ, yR, yS, yT, yU, yV, kp, yW, yX, cw, yY, kq, ew, yZ int32
	var y0, av, y1, kr, y2, ks, y3, y4, y5, y6, y7, y8, kt, y9, za, zb int32
	var ku, zc, kv, zd, e, f, g, h, i, j, k, ze, zf, zg, zh, zi int32
	var zj, u, zk, zl, zm int32
	a1 = 0
	kw = m.G1
	if kw == 2 {
		goto A
	}
	cx = l0
	a2 = l1
	n = l2
	c = l3
	ex = a1
	ey = a1
	a3 = a1
B:
	kI = m.G1
	if kI == 2 {
		goto C
	}
	d = a1
D:
	kP = m.G1
	if kP == 0 {
		goto E
	}
	a4 = ex
	o = ey
F:
	kQ = m.G1
	if kQ == 0 {
		goto G
	}
	cz = cx
	a5 = a2
H:
	kR = m.G1
	eD = 0
	if base.B2i32(kR == eD)|base.B2i32(d == eD) != 0 {
		goto I
	}
	cB = cz
J:
	ln = m.G1
	if ln == 0 {
		goto K
	}
	q = cB
	l = a5
L:
	lo = m.G1
	if lo != 0 {
		goto M
	}
	a8 = base.B2i32(n == 2)
N:
	lp = m.G1
	if lp == 0 {
		goto O
	}
	aw = a8
	w = a3
P:
	eO = 1
	lq = m.G1
	if lq|w == 0 {
		bb = aw<<(uint(eO)%32) | eO
		goto Q
	}
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	eZ = aw
S:
	bb = eZ
Q:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	cD = bb
U:
	l4 = m.G1
	if l4 == 0 {
		goto V
	}
	cE = cD
	p = w
W:
	l8 = m.G1
	if l8 == 0 {
		goto X
	}
	be = cE
	cF = o
	cG = p
Y:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	fm = be
aa:
	bh = cF
	bi = cG
	bj = fm
ab:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 4) != 0 {
		goto ac
	}
	fn = bj
ad:
	mR = m.G1
	if mR == 0 {
		goto ae
	}
	fp = fn
	fq = bh
af:
	cI = fp
	cJ = fq
	cK = bi
ag:
	mS = m.G1
	if mS == 0 {
		goto ah
	}
	cM = q
	bl = l
	cN = n
ai:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	cP = cM
ak:
	nr = m.G1
	if nr == 0 {
		goto al
	}
	ax = cP
	r = bl
	A = cN
	fD = cI
	ay = cJ
	fE = cK
am:
	ns = m.G1
	if ns == 0 {
		goto an
	}
	az = fD
	B = fE
ao:
	fG = 1
	nw = m.G1
	if nw|B == 0 {
		bq = az<<(uint(fG)%32) | fG
		goto ap
	}
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(d == 6) != 0 {
		goto aq
	}
	fQ = az
ar:
	bq = fQ
ap:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	fR = bq
at:
	n6 = m.G1
	if n6 == 0 {
		goto au
	}
	fT = fR
	fU = ay
av:
	fV = ax
	cR = r
	cS = A
	cT = fT
	cU = fU
	cV = B
aw:
	n7 = m.G1
	if n7 == 0 {
		goto ax
	}
	cX = fV
	bs = cR
ay:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
	cZ = cX
aA:
	oE = m.G1
	if oE == 0 {
		goto aB
	}
	aA = cZ
	E = bs
	F = cS
	f7 = cT
	aB = cU
	f8 = cV
aC:
	oF = m.G1
	if oF == 0 {
		goto aD
	}
	aC = f7
	G = f8
aE:
	ga = 1
	oG = m.G1
	if oG|G == 0 {
		bx = aC<<(uint(ga)%32) | ga
		goto aF
	}
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	gk = aC
aH:
	bx = gk
aF:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	gl = bx
aJ:
	pg = m.G1
	if pg == 0 {
		goto aK
	}
	gn = gl
	gp = aB
aL:
	gq = aA
	c1 = E
	c2 = F
	c3 = gn
	c4 = gp
	c5 = G
aM:
	ph = m.G1
	if ph == 0 {
		goto aN
	}
	c7 = gq
	bz = c1
aO:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
	c9 = c7
aQ:
	pO = m.G1
	if pO == 0 {
		goto aR
	}
	aD = c9
	J = bz
	K = c2
	gC = c3
	aE = c4
	gD = c5
aS:
	pP = m.G1
	if pP == 0 {
		goto aT
	}
	aF = gC
	L = gD
aU:
	gF = 1
	pQ = m.G1
	if pQ|L == 0 {
		bE = aF<<(uint(gF)%32) | gF
		goto aV
	}
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	gP = aF
aX:
	bE = gP
aV:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 13) != 0 {
		goto aY
	}
	gQ = bE
aZ:
	qq = m.G1
	if qq == 0 {
		goto a0
	}
	gS = gQ
	gT = aE
a1:
	gU = aD
	db = J
	dc = K
	dd = gS
	de = gT
	df = L
a2:
	qr = m.G1
	if qr == 0 {
		goto a3
	}
	dh = gU
	bG = db
a4:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(d == 14) != 0 {
		goto a5
	}
	dj = dh
a6:
	qY = m.G1
	if qY == 0 {
		goto a7
	}
	aG = dj
	P = bG
	Q = dc
	g6 = dd
	aH = de
	R = df
a8:
	qZ = m.G1
	if qZ != 0 {
		goto a9
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(P+84)))
	aI = g7
	g8 = base.B2i32(1073741823 < uint32(g7))
ba:
	q0 = m.G1
	if g8|q0 == 0 {
		goto bb
	}
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(d == 15) != 0 {
		goto bc
	}
	hj = aI
bd:
	bL = hj
be:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(d == 16) != 0 {
		goto bf
	}
	hk = bL
bg:
	rA = m.G1
	if rA == 0 {
		goto bh
	}
	hm = hk
	hn = aH
bi:
	dl = aG
	dm = P
	dn = Q
	do = hm
	dp = hn
	dq = R
bj:
	rB = m.G1
	if rB == 0 {
		goto bk
	}
	ds = dl
	bN = dm
bl:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
	du = ds
bn:
	sa = m.G1
	if sa == 0 {
		goto bo
	}
	dv = du
	U = bN
	V = dn
	hz = do
	aJ = dp
	aK = dq
bp:
	sb = m.G1
	if sb == 0 {
		goto bq
	}
	aL = dv
	W = hz
br:
	hB = 1
	se = m.G1
	if se|W == 0 {
		bS = aL<<(uint(hB)%32) | hB
		goto bs
	}
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(d == 18) != 0 {
		goto bt
	}
	hL = aL
bu:
	bS = hL
bs:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(d == 19) != 0 {
		goto bv
	}
	hM = bS
bw:
	sO = m.G1
	if sO == 0 {
		goto bx
	}
	hO = hM
	hP = aJ
by:
	hQ = hO
	dx = U
	dy = V
	dz = W
	dA = hP
	dB = aK
bz:
	sP = m.G1
	if sP == 0 {
		goto bA
	}
	dD = hQ
	bU = dx
bB:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(d == 20) != 0 {
		goto bC
	}
	dF = dD
bD:
	tm = m.G1
	if tm == 0 {
		goto bE
	}
	h2 = dF
	Z = bU
	aa = dy
	h3 = dz
	aM = dA
	aN = dB
bF:
	tn = m.G1
	if tn == 0 {
		goto bG
	}
	aO = h2
	ab = h3
bH:
	h5 = 1
	to = m.G1
	if to|ab == 0 {
		bZ = aO<<(uint(h5)%32) | h5
		goto bI
	}
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(d == 21) != 0 {
		goto bJ
	}
	ig = aO
bK:
	bZ = ig
bI:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(d == 22) != 0 {
		goto bL
	}
	ih = bZ
bM:
	tY = m.G1
	if tY == 0 {
		goto bN
	}
	ij = ih
	ik = aM
bO:
	il = ij
	dH = Z
	dI = aa
	dJ = ab
	dK = ik
	dL = aN
bP:
	tZ = m.G1
	if tZ == 0 {
		goto bQ
	}
	dN = il
	b1 = dH
bR:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(d == 23) != 0 {
		goto bS
	}
	dP = dN
bT:
	uw = m.G1
	if uw == 0 {
		goto bU
	}
	ix = dP
	ae = b1
	af = dI
	iy = dJ
	aP = dK
	aQ = dL
bV:
	ux = m.G1
	if ux == 0 {
		goto bW
	}
	aR = ix
	ag = iy
bX:
	iA = 1
	uy = m.G1
	if uy|ag == 0 {
		b6 = aR<<(uint(iA)%32) | iA
		goto bY
	}
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(d == 24) != 0 {
		goto bZ
	}
	iK = aR
b0:
	b6 = iK
bY:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(d == 25) != 0 {
		goto b1
	}
	iL = b6
b2:
	u8 = m.G1
	if u8 == 0 {
		goto b3
	}
	iN = iL
	iO = aP
b4:
	iP = iN
	dR = ae
	dS = af
	dT = ag
	dU = iO
	dV = aQ
b5:
	u9 = m.G1
	if u9 == 0 {
		goto b6
	}
	dX = iP
	b8 = dR
b7:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(d == 26) != 0 {
		goto b8
	}
	dZ = dX
b9:
	vG = m.G1
	if vG == 0 {
		goto ca
	}
	i1 = dZ
	aj = b8
	ak = dS
	i2 = dT
	aS = dU
	aT = dV
cb:
	vH = m.G1
	if vH == 0 {
		goto cc
	}
	aU = i1
	al = i2
cd:
	i4 = 1
	vI = m.G1
	if vI|al == 0 {
		cd = aU<<(uint(i4)%32) | i4
		goto ce
	}
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(d == 27) != 0 {
		goto cf
	}
	je = aU
cg:
	cd = je
ce:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(d == 28) != 0 {
		goto ch
	}
	jf = cd
ci:
	wi = m.G1
	if wi == 0 {
		goto cj
	}
	jh = jf
	ji = aS
ck:
	jj = jh
	d1 = aj
	d2 = ak
	d3 = al
	d4 = ji
	d5 = aT
cl:
	wj = m.G1
	if wj == 0 {
		goto cm
	}
	d7 = jj
	cf = d1
cn:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(d == 29) != 0 {
		goto co
	}
	d9 = d7
cp:
	wQ = m.G1
	if wQ == 0 {
		goto cq
	}
	jv = d9
	ao = cf
	ap = d2
	aq = d3
	aV = d4
	aW = d5
cr:
	wR = m.G1
	if wR != 0 {
		goto cs
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	aX = jw
	jx = base.B2i32(1073741823 < uint32(jw))
ct:
	wS = m.G1
	if jx|wS == 0 {
		goto cu
	}
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(d == 30) != 0 {
		goto cv
	}
	jI = aX
cw:
	ck = jI
cx:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(d == 31) != 0 {
		goto cy
	}
	jJ = ck
cz:
	xs = m.G1
	if xs == 0 {
		goto cA
	}
	jL = jJ
	jM = aV
cB:
	jN = jL
	eb = ao
	ec = ap
	ed = aq
	ee = jM
	ef = aW
cC:
	xt = m.G1
	if xt == 0 {
		goto cD
	}
	eh = jN
	cm = eb
cE:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(d == 32) != 0 {
		goto cF
	}
	ej = eh
cG:
	x0 = m.G1
	if x0 == 0 {
		goto cH
	}
	jZ = ej
	ek = cm
	aY = ec
	cp = ed
	aZ = ee
	cq = ef
cI:
	x1 = m.G1
	if x1 == 0 {
		goto cJ
	}
	cr = jZ
	a0 = ek
cK:
	x2 = m.G1
	if x2|cr == 0 {
		goto cL
	}
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(d == 33) != 0 {
		goto cM
	}
	kc = a0
cN:
	em = cr
	cu = kc
cO:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(d == 34) != 0 {
		goto cP
	}
	kd = em
cQ:
	ke = kd
	kf = cu
	en = aY
	kg = cp
	kh = aZ
	ki = cq
cR:
	yC = m.G1
	if yC == 0 {
		goto cS
	}
	eo = ke
	au = kf
	ep = en
	eq = kg
	er = kh
	es = ki
b:
	yD = m.G1
	if yD == 0 {
		goto cT
	}
	eu = eo
	ev = au
cU:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(d == 35) != 0 {
		goto cV
	}
	kv = eu
cW:
	zd = m.G1
	if zd == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 28
	kA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(s)))
	kC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kG = *(*int32)(unsafe.Add(a, uint32(s)+24))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cx = kB
	a2 = kH
	n = kC
	c = kD
	ex = kE
	ey = kF
	a3 = kG
	goto B
a:
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = k
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 4
	zj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm + 28
	m.StepsLeft = b
	return 0
C:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	d = kO
	goto D
E:
	ez = *(*int32)(unsafe.Add(a, _consts[61]))
	a4 = base.B2i32(ez != c)
	o = ez
	goto F
G:
	if a4 != 0 {
		q = cx
		l = a2
		goto L
	}
	cy = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
	eA = 0
	eB = base.B2i32(cy < eA)
	if eB != eA {
		cz = eB
		a5 = cy
		goto H
	}
	eC = 1
	m.StepsLeft = b
	return cy<<(uint(eC)%32) | eC
I:
	eE = 0
	kS = m.G1
	if kS == 2 {
		goto cY
	}
	a6 = a5
	eG = eE
cZ:
	kZ = m.G1
	if kZ == 2 {
		goto c0
	}
	eH = eE
c1:
	k6 = m.G1
	if k6 == 0 {
		goto c2
	}
	a7 = eG
c3:
	k8 = m.G1
	eI = 0
	if base.B2i32(k8 == eI)|base.B2i32(eH == eI) != 0 {
		goto c4
	}
	v = a7
c5:
	lb = m.G1
	if lb == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	lm = m.G1
	if lm == 1 {
		e = cz
		f = a5
		g = n
		h = a4
		i = o
		j = a3
		k = 0
		goto a
	}
	cB = eM
	goto J
cY:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(eF)))
	kY = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	a6 = kX
	eG = kY
	goto cZ
c7:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = a6
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = a7
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	eM = 0
	goto c
c0:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	eH = k5
	goto c1
c2:
	k7 = *(*int32)(unsafe.Add(a, _consts[63]))
	a7 = k7
	goto c3
c4:
	cA = 1
	m.StepsLeft = b - 1
	k9 = Fn4117(m, a7, cA, cA)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == cA {
		goto c7
	}
	v = k9
	goto c5
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if eJ&16384 != 0 {
		goto c8
	}
	lc = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = a6
	eK = 1
c9:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = eK
	eM = v
	goto c
c8:
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ&-16744449 | 32768
	eK = a6
	goto c9
K:
	m.StepsLeft = b
	return cB
M:
	a8 = a4
	goto N
O:
	if a8 != 0 {
		cE = a8
		p = a3
		goto W
	}
	eN = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	aw = eN
	w = base.B2i32(eN < 0)
	goto P
R:
	eP = 0
	ls = m.G1
	if ls == 2 {
		goto da
	}
	a9 = aw
	eR = eP
db:
	lz = m.G1
	if lz == 2 {
		goto dc
	}
	eS = eP
dd:
	lG = m.G1
	if lG == 0 {
		goto de
	}
	ba = eR
df:
	lI = m.G1
	eT = 0
	if base.B2i32(lI == eT)|base.B2i32(eS == eT) != 0 {
		goto dg
	}
	x = ba
dh:
	lL = m.G1
	if lL == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = 1
	lW = m.G1
	if lW == eY {
		e = q
		f = l
		g = n
		h = aw
		i = o
		j = w
		k = eY
		goto a
	}
	eZ = eX
	goto S
da:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 8
	lw = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ly = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	a9 = lx
	eR = ly
	goto db
dj:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a9
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = ba
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 8
	eX = 0
	goto d
dc:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eS = lF
	goto dd
de:
	lH = *(*int32)(unsafe.Add(a, _consts[63]))
	ba = lH
	goto df
dg:
	cC = 1
	m.StepsLeft = b - 1
	lJ = Fn4117(m, ba, cC, cC)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == cC {
		goto dj
	}
	x = lJ
	goto dh
di:
	eU = *(*int32)(unsafe.Add(a, uint32(x)))
	if eU&16384 != 0 {
		goto dk
	}
	lM = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = a9
	eV = 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = eV
	eX = x
	goto d
dk:
	*(*int32)(unsafe.Add(a, uint32(x))) = eU&-16744449 | 32768
	eV = a9
	goto dl
T:
	m.StepsLeft = b - 1
	lY = Fn5930(m, n, o, bb)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		e = q
		f = l
		g = n
		h = bb
		i = o
		j = w
		k = 2
		goto a
	}
	cD = lY
	goto U
V:
	bc = *(*int32)(unsafe.Add(a, _consts[62]))
	if bc == c {
		eo = q
		au = l
		ep = n
		eq = cD
		er = bc
		es = w
		goto b
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bd = l5 - (l6 + l7)
	e0 = base.B2i32(1073741823 < uint32(bd))
	if 1073741823 < uint32(bd) {
		be = bd
		cF = bc
		cG = e0
		goto Y
	}
	e1 = 1
	bh = bc
	bi = e0
	bj = bd<<(uint(e1)%32) | e1
	goto ab
X:
	l9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if l9 == c {
		eo = q
		au = l
		ep = n
		eq = cE
		er = o
		es = p
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[64]))
	ma = base.B2i32(e2 == c)
	if e2 == c {
		cI = ma
		cJ = o
		cK = p
		goto ag
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[65]))
	mb = base.B2i32(e3 == c)
	if e3 == c {
		fV = q
		cR = l
		cS = n
		cT = mb
		cU = o
		cV = p
		goto aw
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[66]))
	mc = base.B2i32(e4 == c)
	if e4 == c {
		gq = q
		c1 = l
		c2 = n
		c3 = mc
		c4 = o
		c5 = p
		goto aM
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[67]))
	md = base.B2i32(e5 == c)
	if e5 == c {
		gU = q
		db = l
		dc = n
		dd = md
		de = o
		df = p
		goto a2
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[68]))
	t = base.B2i32(e6 == c)
	if e6 == c {
		dl = q
		dm = l
		dn = n
		do = t
		dp = o
		dq = p
		goto bj
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[69]))
	me = base.B2i32(c == e7)
	if c == e7 {
		hQ = me
		dx = l
		dy = n
		dz = t
		dA = o
		dB = p
		goto bz
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[70]))
	mf = base.B2i32(c == e8)
	if c == e8 {
		il = mf
		dH = l
		dI = n
		dJ = t
		dK = o
		dL = p
		goto bP
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[71]))
	mg = base.B2i32(c == e9)
	if c == e9 {
		iP = mg
		dR = l
		dS = n
		dT = t
		dU = o
		dV = p
		goto b5
	}
	fa = *(*int32)(unsafe.Add(a, _consts[72]))
	mh = base.B2i32(c == fa)
	if c == fa {
		jj = mh
		d1 = l
		d2 = n
		d3 = t
		d4 = o
		d5 = p
		goto cl
	}
	fb = *(*int32)(unsafe.Add(a, _consts[73]))
	fc = base.B2i32(c == fb)
	if c == fb {
		jN = fc
		eb = l
		ec = n
		ed = t
		ee = o
		ef = p
		goto cC
	}
	ke = fc
	kf = l
	en = n
	kg = t
	kh = o
	ki = p
	goto cR
Z:
	fd = 0
	mj = m.G1
	if mj == 2 {
		goto dm
	}
	bf = be
	ff = fd
dn:
	mq = m.G1
	if mq == 2 {
		goto do
	}
	fg = fd
dp:
	mx = m.G1
	if mx == 0 {
		goto dq
	}
	bg = ff
dr:
	mz = m.G1
	fh = 0
	if base.B2i32(mz == fh)|base.B2i32(fg == fh) != 0 {
		goto ds
	}
	y = bg
dt:
	mC = m.G1
	if mC == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	mN = m.G1
	if mN == 1 {
		e = q
		f = l
		g = n
		h = be
		i = cF
		j = cG
		k = 3
		goto a
	}
	fm = fl
	goto aa
dm:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 8
	mn = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(fe)))
	mp = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	bf = mo
	ff = mp
	goto dn
dv:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = 0
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bf
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bg
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 8
	fl = 0
	goto e
do:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	fg = mw
	goto dp
dq:
	my = *(*int32)(unsafe.Add(a, _consts[63]))
	bg = my
	goto dr
ds:
	cH = 1
	m.StepsLeft = b - 1
	mA = Fn4117(m, bg, cH, cH)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == cH {
		goto dv
	}
	y = mA
	goto dt
du:
	fi = *(*int32)(unsafe.Add(a, uint32(y)))
	if fi&16384 != 0 {
		goto dw
	}
	mD = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = bf
	fj = 1
dx:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = fj
	fl = y
	goto e
dw:
	*(*int32)(unsafe.Add(a, uint32(y))) = fi&-16744449 | 32768
	fj = bf
	goto dx
ac:
	m.StepsLeft = b - 1
	mP = Fn5930(m, n, bh, bj)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = q
		f = l
		g = n
		h = bj
		i = bh
		j = bi
		k = 4
		goto a
	}
	fn = mP
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, _consts[64]))
	fo = base.B2i32(bk != c)
	if bk != c {
		ax = q
		r = l
		A = n
		fD = fo
		ay = bk
		fE = bi
		goto am
	}
	fp = fo
	fq = bk
	goto af
ah:
	mT = *(*int32)(unsafe.Add(a, uint32(l+84)))
	mU = *(*int32)(unsafe.Add(a, uint32(l+20)))
	fr = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cL = mT + (mU - fr)
	fs = base.B2i32(1073741823 < uint32(cL))
	if fs != 0 {
		cM = fs
		bl = cL
		cN = fr
		goto ai
	}
	ft = 1
	m.StepsLeft = b
	return cL<<(uint(ft)%32) | ft
aj:
	fu = 0
	mW = m.G1
	if mW == 2 {
		goto dy
	}
	bm = bl
	fw = fu
dz:
	m3 = m.G1
	if m3 == 2 {
		goto dA
	}
	fx = fu
dB:
	na = m.G1
	if na == 0 {
		goto dC
	}
	bn = fw
dD:
	nc = m.G1
	fy = 0
	if base.B2i32(nc == fy)|base.B2i32(fx == fy) != 0 {
		goto dE
	}
	z = bn
dF:
	nf = m.G1
	if nf == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	nq = m.G1
	if nq == 1 {
		e = cM
		f = bl
		g = cN
		h = cI
		i = cJ
		j = cK
		k = 5
		goto a
	}
	cP = fC
	goto ak
dy:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 8
	m0 = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(fv)))
	m2 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bm = m1
	fw = m2
	goto dz
dH:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = 0
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bm
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = bn
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 8
	fC = 0
	goto f
dA:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	fx = m9
	goto dB
dC:
	nb = *(*int32)(unsafe.Add(a, _consts[63]))
	bn = nb
	goto dD
dE:
	cO = 1
	m.StepsLeft = b - 1
	nd = Fn4117(m, bn, cO, cO)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == cO {
		goto dH
	}
	z = nd
	goto dF
dG:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if fz&16384 != 0 {
		goto dI
	}
	ng = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = bm
	fA = 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = fA
	fC = z
	goto f
dI:
	*(*int32)(unsafe.Add(a, uint32(z))) = fz&-16744449 | 32768
	fA = bm
	goto dJ
al:
	m.StepsLeft = b
	return cP
an:
	nt = *(*int32)(unsafe.Add(a, uint32(r+84)))
	nu = *(*int32)(unsafe.Add(a, uint32(r+20)))
	nv = *(*int32)(unsafe.Add(a, uint32(r+16)))
	fF = nt + (nu - nv)
	az = fF
	B = base.B2i32(1073741823 < uint32(fF))
	goto ao
aq:
	fH = 0
	ny = m.G1
	if ny == 2 {
		goto dK
	}
	bo = az
	fJ = fH
dL:
	nF = m.G1
	if nF == 2 {
		goto dM
	}
	fK = fH
dN:
	nM = m.G1
	if nM == 0 {
		goto dO
	}
	bp = fJ
dP:
	nO = m.G1
	fL = 0
	if base.B2i32(nO == fL)|base.B2i32(fK == fL) != 0 {
		goto dQ
	}
	C = bp
dR:
	nR = m.G1
	if nR == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n2 = m.G1
	if n2 == 1 {
		e = ax
		f = r
		g = A
		h = az
		i = ay
		j = B
		k = 6
		goto a
	}
	fQ = fP
	goto ar
dK:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 8
	nC = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = *(*int32)(unsafe.Add(a, uint32(fI)))
	nE = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	bo = nD
	fJ = nE
	goto dL
dT:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = 0
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bo
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = bp
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	fP = 0
	goto g
dM:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	fK = nL
	goto dN
dO:
	nN = *(*int32)(unsafe.Add(a, _consts[63]))
	bp = nN
	goto dP
dQ:
	cQ = 1
	m.StepsLeft = b - 1
	nP = Fn4117(m, bp, cQ, cQ)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == cQ {
		goto dT
	}
	C = nP
	goto dR
dS:
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	if fM&16384 != 0 {
		goto dU
	}
	nS = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = bo
	fN = 1
dV:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = fN
	fP = C
	goto g
dU:
	*(*int32)(unsafe.Add(a, uint32(C))) = fM&-16744449 | 32768
	fN = bo
	goto dV
as:
	m.StepsLeft = b - 1
	n4 = Fn5930(m, A, ay, bq)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		e = ax
		f = r
		g = A
		h = bq
		i = ay
		j = B
		k = 7
		goto a
	}
	fR = n4
	goto at
au:
	br = *(*int32)(unsafe.Add(a, _consts[65]))
	fS = base.B2i32(br != c)
	if br != c {
		aA = ax
		E = r
		F = A
		f7 = fS
		aB = br
		f8 = B
		goto aC
	}
	fT = fS
	fU = br
	goto av
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(cR+24)))
	fW = base.B2i32(1073741823 < uint32(cW))
	if fW != 0 {
		cX = fW
		bs = cW
		goto ay
	}
	fX = 1
	m.StepsLeft = b
	return cW<<(uint(fX)%32) | fX
az:
	fY = 0
	n9 = m.G1
	if n9 == 2 {
		goto dW
	}
	bt = bs
	f0 = fY
dX:
	og = m.G1
	if og == 2 {
		goto dY
	}
	f1 = fY
dZ:
	on = m.G1
	if on == 0 {
		goto d0
	}
	bu = f0
d1:
	op = m.G1
	f2 = 0
	if base.B2i32(op == f2)|base.B2i32(f1 == f2) != 0 {
		goto d2
	}
	D = bu
d3:
	os = m.G1
	if os == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	oD = m.G1
	if oD == 1 {
		e = cX
		f = bs
		g = cS
		h = cT
		i = cU
		j = cV
		k = 8
		goto a
	}
	cZ = f6
	goto aA
dW:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 8
	od = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(fZ)))
	of = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	bt = oe
	f0 = of
	goto dX
d5:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = 0
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bt
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = bu
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 8
	f6 = 0
	goto h
dY:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	f1 = om
	goto dZ
d0:
	oo = *(*int32)(unsafe.Add(a, _consts[63]))
	bu = oo
	goto d1
d2:
	cY = 1
	m.StepsLeft = b - 1
	oq = Fn4117(m, bu, cY, cY)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == cY {
		goto d5
	}
	D = oq
	goto d3
d4:
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if f3&16384 != 0 {
		goto d6
	}
	ot = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = bt
	f4 = 1
d7:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = f4
	f6 = D
	goto h
d6:
	*(*int32)(unsafe.Add(a, uint32(D))) = f3&-16744449 | 32768
	f4 = bt
	goto d7
aB:
	m.StepsLeft = b
	return cZ
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	aC = f9
	G = base.B2i32(1073741823 < uint32(f9))
	goto aE
aG:
	gb = 0
	oI = m.G1
	if oI == 2 {
		goto d8
	}
	bv = aC
	gd = gb
d9:
	oP = m.G1
	if oP == 2 {
		goto ea
	}
	ge = gb
eb:
	oW = m.G1
	if oW == 0 {
		goto ec
	}
	bw = gd
ed:
	oY = m.G1
	gf = 0
	if base.B2i32(oY == gf)|base.B2i32(ge == gf) != 0 {
		goto ee
	}
	H = bw
ef:
	o1 = m.G1
	if o1 == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	pc = m.G1
	if pc == 1 {
		e = aA
		f = E
		g = F
		h = aC
		i = aB
		j = G
		k = 9
		goto a
	}
	gk = gj
	goto aH
d8:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 8
	oM = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(gc)))
	oO = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	bv = oN
	gd = oO
	goto d9
eh:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bv
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = bw
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	gj = 0
	goto i
ea:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	ge = oV
	goto eb
ec:
	oX = *(*int32)(unsafe.Add(a, _consts[63]))
	bw = oX
	goto ed
ee:
	c0 = 1
	m.StepsLeft = b - 1
	oZ = Fn4117(m, bw, c0, c0)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == c0 {
		goto eh
	}
	H = oZ
	goto ef
eg:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	if gg&16384 != 0 {
		goto ei
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = bv
	gh = 1
ej:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = gh
	gj = H
	goto i
ei:
	*(*int32)(unsafe.Add(a, uint32(H))) = gg&-16744449 | 32768
	gh = bv
	goto ej
aI:
	m.StepsLeft = b - 1
	pe = Fn5930(m, F, aB, bx)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		e = aA
		f = E
		g = F
		h = bx
		i = aB
		j = G
		k = 10
		goto a
	}
	gl = pe
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, _consts[66]))
	gm = base.B2i32(by != c)
	if by != c {
		aD = aA
		J = E
		K = F
		gC = gm
		aE = by
		gD = G
		goto aS
	}
	gn = gm
	gp = by
	goto aL
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(c1+80)))
	gr = base.B2i32(1073741823 < uint32(c6))
	if gr != 0 {
		c7 = gr
		bz = c6
		goto aO
	}
	gs = 1
	m.StepsLeft = b
	return c6<<(uint(gs)%32) | gs
aP:
	gt = 0
	pj = m.G1
	if pj == 2 {
		goto ek
	}
	bA = bz
	gv = gt
el:
	pq = m.G1
	if pq == 2 {
		goto em
	}
	gw = gt
en:
	px = m.G1
	if px == 0 {
		goto eo
	}
	bB = gv
ep:
	pz = m.G1
	gx = 0
	if base.B2i32(pz == gx)|base.B2i32(gw == gx) != 0 {
		goto eq
	}
	I = bB
er:
	pC = m.G1
	if pC == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pN = m.G1
	if pN == 1 {
		e = c7
		f = bz
		g = c2
		h = c3
		i = c4
		j = c5
		k = 11
		goto a
	}
	c9 = gB
	goto aQ
ek:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 8
	pn = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(gu)))
	pp = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	bA = po
	gv = pp
	goto el
et:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = 0
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bA
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = bB
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 8
	gB = 0
	goto j
em:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	gw = pw
	goto en
eo:
	py = *(*int32)(unsafe.Add(a, _consts[63]))
	bB = py
	goto ep
eq:
	c8 = 1
	m.StepsLeft = b - 1
	pA = Fn4117(m, bB, c8, c8)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == c8 {
		goto et
	}
	I = pA
	goto er
es:
	gy = *(*int32)(unsafe.Add(a, uint32(I)))
	if gy&16384 != 0 {
		goto eu
	}
	pD = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = bA
	gz = 1
ev:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = gz
	gB = I
	goto j
eu:
	*(*int32)(unsafe.Add(a, uint32(I))) = gy&-16744449 | 32768
	gz = bA
	goto ev
aR:
	m.StepsLeft = b
	return c9
aT:
	gE = *(*int32)(unsafe.Add(a, uint32(J+80)))
	aF = gE
	L = base.B2i32(1073741823 < uint32(gE))
	goto aU
aW:
	gG = 0
	pS = m.G1
	if pS == 2 {
		goto ew
	}
	bC = aF
	gI = gG
ex:
	pZ = m.G1
	if pZ == 2 {
		goto ey
	}
	gJ = gG
ez:
	p6 = m.G1
	if p6 == 0 {
		goto eA
	}
	bD = gI
eB:
	p8 = m.G1
	gK = 0
	if base.B2i32(p8 == gK)|base.B2i32(gJ == gK) != 0 {
		goto eC
	}
	N = bD
eD:
	qb = m.G1
	if qb == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	qm = m.G1
	if qm == 1 {
		e = aD
		f = J
		g = K
		h = aF
		i = aE
		j = L
		k = 12
		goto a
	}
	gP = gO
	goto aX
ew:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 8
	pW = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = *(*int32)(unsafe.Add(a, uint32(gH)))
	pY = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	bC = pX
	gI = pY
	goto ex
eF:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = 0
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = bC
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = bD
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 8
	gO = 0
	goto k
ey:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 4
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	gJ = p5
	goto ez
eA:
	p7 = *(*int32)(unsafe.Add(a, _consts[63]))
	bD = p7
	goto eB
eC:
	da = 1
	m.StepsLeft = b - 1
	p9 = Fn4117(m, bD, da, da)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == da {
		goto eF
	}
	N = p9
	goto eD
eE:
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if gL&16384 != 0 {
		goto eG
	}
	qc = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = bC
	gM = 1
eH:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = gM
	gO = N
	goto k
eG:
	*(*int32)(unsafe.Add(a, uint32(N))) = gL&-16744449 | 32768
	gM = bC
	goto eH
aY:
	m.StepsLeft = b - 1
	qo = Fn5930(m, K, aE, bE)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		e = aD
		f = J
		g = K
		h = bE
		i = aE
		j = L
		k = 13
		goto a
	}
	gQ = qo
	goto aZ
a0:
	bF = *(*int32)(unsafe.Add(a, _consts[67]))
	gR = base.B2i32(bF != c)
	if bF != c {
		aG = aD
		P = J
		Q = K
		g6 = gR
		aH = bF
		R = L
		goto a8
	}
	gS = gR
	gT = bF
	goto a1
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(db+84)))
	gV = base.B2i32(1073741823 < uint32(dg))
	if gV != 0 {
		dh = gV
		bG = dg
		goto a4
	}
	gW = 1
	m.StepsLeft = b
	return dg<<(uint(gW)%32) | gW
a5:
	gX = 0
	qt = m.G1
	if qt == 2 {
		goto eI
	}
	bH = bG
	gZ = gX
eJ:
	qA = m.G1
	if qA == 2 {
		goto eK
	}
	g0 = gX
eL:
	qH = m.G1
	if qH == 0 {
		goto eM
	}
	bI = gZ
eN:
	qJ = m.G1
	g1 = 0
	if base.B2i32(qJ == g1)|base.B2i32(g0 == g1) != 0 {
		goto eO
	}
	O = bI
eP:
	qM = m.G1
	if qM == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qX = m.G1
	if qX == 1 {
		e = dh
		f = bG
		g = dc
		h = dd
		i = de
		j = df
		k = 14
		goto a
	}
	dj = g5
	goto a6
eI:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 8
	qx = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(gY)))
	qz = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	bH = qy
	gZ = qz
	goto eJ
eR:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = 0
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bH
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = bI
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 8
	g5 = 0
	goto l
eK:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 4
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	g0 = qG
	goto eL
eM:
	qI = *(*int32)(unsafe.Add(a, _consts[63]))
	bI = qI
	goto eN
eO:
	di = 1
	m.StepsLeft = b - 1
	qK = Fn4117(m, bI, di, di)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == di {
		goto eR
	}
	O = qK
	goto eP
eQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if g2&16384 != 0 {
		goto eS
	}
	qN = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = bH
	g3 = 1
eT:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = g3
	g5 = O
	goto l
eS:
	*(*int32)(unsafe.Add(a, uint32(O))) = g2&-16744449 | 32768
	g3 = bH
	goto eT
a7:
	m.StepsLeft = b
	return dj
a9:
	aI = g6
	g8 = R
	goto ba
bb:
	g9 = 1
	bL = aI<<(uint(g9)%32) | g9
	goto be
bc:
	ha = 0
	q2 = m.G1
	if q2 == 2 {
		goto eU
	}
	bJ = aI
	hc = ha
eV:
	q9 = m.G1
	if q9 == 2 {
		goto eW
	}
	hd = ha
eX:
	rg = m.G1
	if rg == 0 {
		goto eY
	}
	bK = hc
eZ:
	ri = m.G1
	he = 0
	if base.B2i32(ri == he)|base.B2i32(hd == he) != 0 {
		goto e0
	}
	S = bK
e1:
	rl = m.G1
	if rl == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	rw = m.G1
	if rw == 1 {
		e = aG
		f = P
		g = Q
		h = aI
		i = aH
		j = R
		k = 15
		goto a
	}
	hj = hi
	goto bd
eU:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 8
	q6 = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(hb)))
	q8 = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	bJ = q7
	hc = q8
	goto eV
e3:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 4
	rs = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bJ
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = bK
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 8
	hi = 0
	goto m
eW:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hd = rf
	goto eX
eY:
	rh = *(*int32)(unsafe.Add(a, _consts[63]))
	bK = rh
	goto eZ
e0:
	dk = 1
	m.StepsLeft = b - 1
	rj = Fn4117(m, bK, dk, dk)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == dk {
		goto e3
	}
	S = rj
	goto e1
e2:
	hf = *(*int32)(unsafe.Add(a, uint32(S)))
	if hf&16384 != 0 {
		goto e4
	}
	rm = *(*int32)(unsafe.Add(a, uint32(S+16)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = bJ
	hg = 1
e5:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = hg
	hi = S
	goto m
e4:
	*(*int32)(unsafe.Add(a, uint32(S))) = hf&-16744449 | 32768
	hg = bJ
	goto e5
bf:
	m.StepsLeft = b - 1
	ry = Fn5930(m, Q, aH, bL)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		e = aG
		f = P
		g = Q
		h = bL
		i = aH
		j = R
		k = 16
		goto a
	}
	hk = ry
	goto bg
bh:
	bM = *(*int32)(unsafe.Add(a, _consts[68]))
	hl = base.B2i32(bM != c)
	if bM != c {
		dv = aG
		U = P
		V = Q
		hz = hl
		aJ = bM
		aK = R
		goto bp
	}
	hm = hl
	hn = bM
	goto bi
bk:
	rC = *(*int32)(unsafe.Add(a, uint32(dl+548)))
	rD = int32(*(*int16)(unsafe.Add(a, uint32(dm))))
	dr = base.I32_div_u_s(rC, rD)
	ho = base.B2i32(1073741823 < uint32(dr))
	if ho != 0 {
		ds = ho
		bN = dr
		goto bl
	}
	hp = 1
	m.StepsLeft = b
	return dr<<(uint(hp)%32) | hp
bm:
	hq = 0
	rF = m.G1
	if rF == 2 {
		goto e6
	}
	bO = bN
	hs = hq
e7:
	rM = m.G1
	if rM == 2 {
		goto e8
	}
	ht = hq
e9:
	rT = m.G1
	if rT == 0 {
		goto fa
	}
	bP = hs
fb:
	rV = m.G1
	hu = 0
	if base.B2i32(rV == hu)|base.B2i32(ht == hu) != 0 {
		goto fc
	}
	T = bP
fd:
	rY = m.G1
	if rY == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r9 = m.G1
	if r9 == 1 {
		e = ds
		f = bN
		g = dn
		h = do
		i = dp
		j = dq
		k = 17
		goto a
	}
	du = hy
	goto bn
e6:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 8
	rJ = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(hr)))
	rL = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	bO = rK
	hs = rL
	goto e7
ff:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = 0
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 4
	r5 = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bO
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = bP
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 8
	hy = 0
	goto n
e8:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	ht = rS
	goto e9
fa:
	rU = *(*int32)(unsafe.Add(a, _consts[63]))
	bP = rU
	goto fb
fc:
	dt = 1
	m.StepsLeft = b - 1
	rW = Fn4117(m, bP, dt, dt)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == dt {
		goto ff
	}
	T = rW
	goto fd
fe:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if hv&16384 != 0 {
		goto fg
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = bO
	hw = 1
fh:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = hw
	hy = T
	goto n
fg:
	*(*int32)(unsafe.Add(a, uint32(T))) = hv&-16744449 | 32768
	hw = bO
	goto fh
bo:
	m.StepsLeft = b
	return du
bq:
	sc = *(*int32)(unsafe.Add(a, uint32(dv+548)))
	sd = int32(*(*int16)(unsafe.Add(a, uint32(U))))
	hA = base.I32_div_u_s(sc, sd)
	aL = hA
	W = base.B2i32(1073741823 < uint32(hA))
	goto br
bt:
	hC = 0
	sg = m.G1
	if sg == 2 {
		goto fi
	}
	bQ = aL
	hE = hC
fj:
	sn = m.G1
	if sn == 2 {
		goto fk
	}
	hF = hC
fl:
	su = m.G1
	if su == 0 {
		goto fm
	}
	bR = hE
fn:
	sw = m.G1
	hG = 0
	if base.B2i32(sw == hG)|base.B2i32(hF == hG) != 0 {
		goto fo
	}
	X = bR
fp:
	sz = m.G1
	if sz == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	sK = m.G1
	if sK == 1 {
		e = aL
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 18
		goto a
	}
	hL = hK
	goto bu
fi:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 8
	sk = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(sk)))
	sl = *(*int32)(unsafe.Add(a, uint32(hD)))
	sm = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	bQ = sl
	hE = sm
	goto fj
fr:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = 0
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = bR
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 8
	hK = 0
	goto o
fk:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 4
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	hF = st
	goto fl
fm:
	sv = *(*int32)(unsafe.Add(a, _consts[63]))
	bR = sv
	goto fn
fo:
	dw = 1
	m.StepsLeft = b - 1
	sx = Fn4117(m, bR, dw, dw)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == dw {
		goto fr
	}
	X = sx
	goto fp
fq:
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if hH&16384 != 0 {
		goto fs
	}
	sA = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = bQ
	hI = 1
ft:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = hI
	hK = X
	goto o
fs:
	*(*int32)(unsafe.Add(a, uint32(X))) = hH&-16744449 | 32768
	hI = bQ
	goto ft
bv:
	m.StepsLeft = b - 1
	sM = Fn5930(m, V, aJ, bS)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		e = bS
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 19
		goto a
	}
	hM = sM
	goto bw
bx:
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	hN = base.B2i32(bT != c)
	if bT != c {
		h2 = hN
		Z = U
		aa = V
		h3 = W
		aM = bT
		aN = aK
		goto bF
	}
	hO = hN
	hP = bT
	goto by
bA:
	dC = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	hR = base.B2i32(1073741823 < uint32(dC))
	if hR != 0 {
		dD = hR
		bU = dC
		goto bB
	}
	hS = 1
	m.StepsLeft = b
	return dC<<(uint(hS)%32) | hS
bC:
	hT = 0
	sR = m.G1
	if sR == 2 {
		goto fu
	}
	bV = bU
	hV = hT
fv:
	sY = m.G1
	if sY == 2 {
		goto fw
	}
	hW = hT
fx:
	s5 = m.G1
	if s5 == 0 {
		goto fy
	}
	bW = hV
fz:
	s7 = m.G1
	hX = 0
	if base.B2i32(s7 == hX)|base.B2i32(hW == hX) != 0 {
		goto fA
	}
	Y = bW
fB:
	ta = m.G1
	if ta == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	tl = m.G1
	if tl == 1 {
		e = dD
		f = bU
		g = dy
		h = dz
		i = dA
		j = dB
		k = 20
		goto a
	}
	dF = h1
	goto bD
fu:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 8
	sV = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = *(*int32)(unsafe.Add(a, uint32(hU)))
	sX = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	bV = sW
	hV = sX
	goto fv
fD:
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(td))) = 0
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg + 4
	th = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = bV
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = bW
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 8
	h1 = 0
	goto p
fw:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	hW = s4
	goto fx
fy:
	s6 = *(*int32)(unsafe.Add(a, _consts[63]))
	bW = s6
	goto fz
fA:
	dE = 1
	m.StepsLeft = b - 1
	s8 = Fn4117(m, bW, dE, dE)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == dE {
		goto fD
	}
	Y = s8
	goto fB
fC:
	hY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hY&16384 != 0 {
		goto fE
	}
	tb = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = bV
	hZ = 1
fF:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = hZ
	h1 = Y
	goto p
fE:
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY&-16744449 | 32768
	hZ = bV
	goto fF
bE:
	m.StepsLeft = b
	return dF
bG:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aO = h4
	ab = base.B2i32(1073741823 < uint32(h4))
	goto bH
bJ:
	h6 = 0
	tq = m.G1
	if tq == 2 {
		goto fG
	}
	bX = aO
	h8 = h6
fH:
	tx = m.G1
	if tx == 2 {
		goto fI
	}
	h9 = h6
fJ:
	tE = m.G1
	if tE == 0 {
		goto fK
	}
	bY = h8
fL:
	tG = m.G1
	ia = 0
	if base.B2i32(tG == ia)|base.B2i32(h9 == ia) != 0 {
		goto fM
	}
	ac = bY
fN:
	tJ = m.G1
	if tJ == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	tU = m.G1
	if tU == 1 {
		e = aO
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 21
		goto a
	}
	ig = ie
	goto bK
fG:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 8
	tu = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(h7)))
	tw = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	bX = tv
	h8 = tw
	goto fH
fP:
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = 0
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + 4
	tQ = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bX
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = bY
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT + 8
	ie = 0
	goto q
fI:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 4
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	h9 = tD
	goto fJ
fK:
	tF = *(*int32)(unsafe.Add(a, _consts[63]))
	bY = tF
	goto fL
fM:
	dG = 1
	m.StepsLeft = b - 1
	tH = Fn4117(m, bY, dG, dG)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == dG {
		goto fP
	}
	ac = tH
	goto fN
fO:
	ib = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ib&16384 != 0 {
		goto fQ
	}
	tK = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = bX
	ic = 1
fR:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ic
	ie = ac
	goto q
fQ:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ib&-16744449 | 32768
	ic = bX
	goto fR
bL:
	m.StepsLeft = b - 1
	tW = Fn5930(m, aa, aM, bZ)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		e = bZ
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 22
		goto a
	}
	ih = tW
	goto bM
bN:
	b0 = *(*int32)(unsafe.Add(a, _consts[70]))
	ii = base.B2i32(b0 != c)
	if b0 != c {
		ix = ii
		ae = Z
		af = aa
		iy = ab
		aP = b0
		aQ = aN
		goto bV
	}
	ij = ii
	ik = b0
	goto bO
bQ:
	dM = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	im = base.B2i32(1073741823 < uint32(dM))
	if im != 0 {
		dN = im
		b1 = dM
		goto bR
	}
	in = 1
	m.StepsLeft = b
	return dM<<(uint(in)%32) | in
bS:
	io = 0
	t1 = m.G1
	if t1 == 2 {
		goto fS
	}
	b2 = b1
	iq = io
fT:
	t8 = m.G1
	if t8 == 2 {
		goto fU
	}
	ir = io
fV:
	uf = m.G1
	if uf == 0 {
		goto fW
	}
	b3 = iq
fX:
	uh = m.G1
	is = 0
	if base.B2i32(uh == is)|base.B2i32(ir == is) != 0 {
		goto fY
	}
	ad = b3
fZ:
	uk = m.G1
	if uk == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	uv = m.G1
	if uv == 1 {
		e = dN
		f = b1
		g = dI
		h = dJ
		i = dK
		j = dL
		k = 23
		goto a
	}
	dP = iw
	goto bT
fS:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 8
	t5 = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	t7 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	b2 = t6
	iq = t7
	goto fT
f1:
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(un))) = 0
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 4
	ur = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = b2
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = b3
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 8
	iw = 0
	goto r
fU:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 4
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	ir = ue
	goto fV
fW:
	ug = *(*int32)(unsafe.Add(a, _consts[63]))
	b3 = ug
	goto fX
fY:
	dO = 1
	m.StepsLeft = b - 1
	ui = Fn4117(m, b3, dO, dO)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == dO {
		goto f1
	}
	ad = ui
	goto fZ
f0:
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	if it&16384 != 0 {
		goto f2
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = b2
	iu = 1
f3:
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = iu
	iw = ad
	goto r
f2:
	*(*int32)(unsafe.Add(a, uint32(ad))) = it&-16744449 | 32768
	iu = b2
	goto f3
bU:
	m.StepsLeft = b
	return dP
bW:
	iz = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aR = iz
	ag = base.B2i32(1073741823 < uint32(iz))
	goto bX
bZ:
	iB = 0
	uA = m.G1
	if uA == 2 {
		goto f4
	}
	b4 = aR
	iD = iB
f5:
	uH = m.G1
	if uH == 2 {
		goto f6
	}
	iE = iB
f7:
	uO = m.G1
	if uO == 0 {
		goto f8
	}
	b5 = iD
f9:
	uQ = m.G1
	iF = 0
	if base.B2i32(uQ == iF)|base.B2i32(iE == iF) != 0 {
		goto ga
	}
	ah = b5
gb:
	uT = m.G1
	if uT == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u4 = m.G1
	if u4 == 1 {
		e = aR
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 24
		goto a
	}
	iK = iJ
	goto b0
f4:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 8
	uE = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(iC)))
	uG = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	b4 = uF
	iD = uG
	goto f5
gd:
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = 0
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 4
	u0 = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = b4
	*(*int32)(unsafe.Add(a, uint32(iI)+4)) = b5
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + 8
	iJ = 0
	goto s
f6:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 4
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	iE = uN
	goto f7
f8:
	uP = *(*int32)(unsafe.Add(a, _consts[63]))
	b5 = uP
	goto f9
ga:
	dQ = 1
	m.StepsLeft = b - 1
	uR = Fn4117(m, b5, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == dQ {
		goto gd
	}
	ah = uR
	goto gb
gc:
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if iG&16384 != 0 {
		goto ge
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = b4
	iH = 1
gf:
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = iH
	iJ = ah
	goto s
ge:
	*(*int32)(unsafe.Add(a, uint32(ah))) = iG&-16744449 | 32768
	iH = b4
	goto gf
b1:
	m.StepsLeft = b - 1
	u6 = Fn5930(m, af, aP, b6)
	a = m.M
	b = m.StepsLeft
	u7 = m.G1
	if u7 == 1 {
		e = b6
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 25
		goto a
	}
	iL = u6
	goto b2
b3:
	b7 = *(*int32)(unsafe.Add(a, _consts[71]))
	iM = base.B2i32(b7 != c)
	if b7 != c {
		i1 = iM
		aj = ae
		ak = af
		i2 = ag
		aS = b7
		aT = aQ
		goto cb
	}
	iN = iM
	iO = b7
	goto b4
b6:
	dW = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	iQ = base.B2i32(1073741823 < uint32(dW))
	if iQ != 0 {
		dX = iQ
		b8 = dW
		goto b7
	}
	iR = 1
	m.StepsLeft = b
	return dW<<(uint(iR)%32) | iR
b8:
	iS = 0
	vb = m.G1
	if vb == 2 {
		goto gg
	}
	b9 = b8
	iU = iS
gh:
	vi = m.G1
	if vi == 2 {
		goto gi
	}
	iV = iS
gj:
	vp = m.G1
	if vp == 0 {
		goto gk
	}
	ca = iU
gl:
	vr = m.G1
	iW = 0
	if base.B2i32(vr == iW)|base.B2i32(iV == iW) != 0 {
		goto gm
	}
	ai = ca
gn:
	vu = m.G1
	if vu == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vF = m.G1
	if vF == 1 {
		e = dX
		f = b8
		g = dS
		h = dT
		i = dU
		j = dV
		k = 26
		goto a
	}
	dZ = i0
	goto b9
gg:
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve - 8
	vf = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = *(*int32)(unsafe.Add(a, uint32(iT)))
	vh = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	b9 = vg
	iU = vh
	goto gh
gq:
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = 0
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA + 4
	vB = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = b9
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = ca
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 8
	i0 = 0
	goto t
gi:
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl - 4
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	iV = vo
	goto gj
gk:
	vq = *(*int32)(unsafe.Add(a, _consts[63]))
	ca = vq
	goto gl
gm:
	dY = 1
	m.StepsLeft = b - 1
	vs = Fn4117(m, ca, dY, dY)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == dY {
		goto gq
	}
	ai = vs
	goto gn
gp:
	iX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if iX&16384 != 0 {
		goto gr
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = b9
	iY = 1
gs:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = iY
	i0 = ai
	goto t
gr:
	*(*int32)(unsafe.Add(a, uint32(ai))) = iX&-16744449 | 32768
	iY = b9
	goto gs
ca:
	m.StepsLeft = b
	return dZ
cc:
	i3 = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	aU = i3
	al = base.B2i32(1073741823 < uint32(i3))
	goto cd
cf:
	i5 = 0
	vK = m.G1
	if vK == 2 {
		goto gt
	}
	cb = aU
	i7 = i5
gu:
	vR = m.G1
	if vR == 2 {
		goto gv
	}
	i8 = i5
gw:
	vY = m.G1
	if vY == 0 {
		goto gx
	}
	cc = i7
gy:
	v0 = m.G1
	i9 = 0
	if base.B2i32(v0 == i9)|base.B2i32(i8 == i9) != 0 {
		goto gz
	}
	am = cc
gA:
	v3 = m.G1
	if v3 == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	we = m.G1
	if we == 1 {
		e = aU
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 27
		goto a
	}
	je = jd
	goto cg
gt:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 8
	vO = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(vO)))
	vP = *(*int32)(unsafe.Add(a, uint32(i6)))
	vQ = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	cb = vP
	i7 = vQ
	goto gu
gC:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = cb
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = cc
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 8
	jd = 0
	goto u
gv:
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU - 4
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	i8 = vX
	goto gw
gx:
	vZ = *(*int32)(unsafe.Add(a, _consts[63]))
	cc = vZ
	goto gy
gz:
	d0 = 1
	m.StepsLeft = b - 1
	v1 = Fn4117(m, cc, d0, d0)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == d0 {
		goto gC
	}
	am = v1
	goto gA
gB:
	ja = *(*int32)(unsafe.Add(a, uint32(am)))
	if ja&16384 != 0 {
		goto gD
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = cb
	jb = 1
gE:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = jb
	jd = am
	goto u
gD:
	*(*int32)(unsafe.Add(a, uint32(am))) = ja&-16744449 | 32768
	jb = cb
	goto gE
ch:
	m.StepsLeft = b - 1
	wg = Fn5930(m, ak, aS, cd)
	a = m.M
	b = m.StepsLeft
	wh = m.G1
	if wh == 1 {
		e = cd
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 28
		goto a
	}
	jf = wg
	goto ci
cj:
	ce = *(*int32)(unsafe.Add(a, _consts[72]))
	jg = base.B2i32(ce != c)
	if ce != c {
		jv = jg
		ao = aj
		ap = ak
		aq = al
		aV = ce
		aW = aT
		goto cr
	}
	jh = jg
	ji = ce
	goto ck
cm:
	d6 = *(*int32)(unsafe.Add(a, uint32(d1+16)))
	jk = base.B2i32(1073741823 < uint32(d6))
	if jk != 0 {
		d7 = jk
		cf = d6
		goto cn
	}
	jl = 1
	m.StepsLeft = b
	return d6<<(uint(jl)%32) | jl
co:
	jm = 0
	wl = m.G1
	if wl == 2 {
		goto gF
	}
	cg = cf
	jo = jm
gG:
	ws = m.G1
	if ws == 2 {
		goto gH
	}
	jp = jm
gI:
	wz = m.G1
	if wz == 0 {
		goto gJ
	}
	ch = jo
gK:
	wB = m.G1
	jq = 0
	if base.B2i32(wB == jq)|base.B2i32(jp == jq) != 0 {
		goto gL
	}
	an = ch
gM:
	wE = m.G1
	if wE == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	wP = m.G1
	if wP == 1 {
		e = d7
		f = cf
		g = d2
		h = d3
		i = d4
		j = d5
		k = 29
		goto a
	}
	d9 = ju
	goto cp
gF:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 8
	wp = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(jn)))
	wr = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	cg = wq
	jo = wr
	goto gG
gO:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = 0
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = cg
	*(*int32)(unsafe.Add(a, uint32(jt)+4)) = ch
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 8
	ju = 0
	goto v
gH:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 4
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	jp = wy
	goto gI
gJ:
	wA = *(*int32)(unsafe.Add(a, _consts[63]))
	ch = wA
	goto gK
gL:
	d8 = 1
	m.StepsLeft = b - 1
	wC = Fn4117(m, ch, d8, d8)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == d8 {
		goto gO
	}
	an = wC
	goto gM
gN:
	jr = *(*int32)(unsafe.Add(a, uint32(an)))
	if jr&16384 != 0 {
		goto gP
	}
	wF = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = cg
	js = 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = js
	ju = an
	goto v
gP:
	*(*int32)(unsafe.Add(a, uint32(an))) = jr&-16744449 | 32768
	js = cg
	goto gQ
cq:
	m.StepsLeft = b
	return d9
cs:
	aX = jv
	jx = aq
	goto ct
cu:
	jy = 1
	ck = aX<<(uint(jy)%32) | jy
	goto cx
cv:
	jz = 0
	wU = m.G1
	if wU == 2 {
		goto gR
	}
	ci = aX
	jB = jz
gS:
	w1 = m.G1
	if w1 == 2 {
		goto gT
	}
	jC = jz
gU:
	w8 = m.G1
	if w8 == 0 {
		goto gV
	}
	cj = jB
gW:
	xa = m.G1
	jD = 0
	if base.B2i32(xa == jD)|base.B2i32(jC == jD) != 0 {
		goto gX
	}
	ar = cj
gY:
	xd = m.G1
	if xd == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	xo = m.G1
	if xo == 1 {
		e = aX
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 30
		goto a
	}
	jI = jH
	goto cw
gR:
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX - 8
	wY = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(wY)))
	wZ = *(*int32)(unsafe.Add(a, uint32(jA)))
	w0 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	ci = wZ
	jB = w0
	goto gS
g0:
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = 0
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 4
	xk = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = ci
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = cj
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 8
	jH = 0
	goto w
gT:
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 - 4
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	jC = w7
	goto gU
gV:
	w9 = *(*int32)(unsafe.Add(a, _consts[63]))
	cj = w9
	goto gW
gX:
	ea = 1
	m.StepsLeft = b - 1
	xb = Fn4117(m, cj, ea, ea)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == ea {
		goto g0
	}
	ar = xb
	goto gY
gZ:
	jE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if jE&16384 != 0 {
		goto g1
	}
	xe = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = ci
	jF = 1
g2:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = jF
	jH = ar
	goto w
g1:
	*(*int32)(unsafe.Add(a, uint32(ar))) = jE&-16744449 | 32768
	jF = ci
	goto g2
cy:
	m.StepsLeft = b - 1
	xq = Fn5930(m, ap, aV, ck)
	a = m.M
	b = m.StepsLeft
	xr = m.G1
	if xr == 1 {
		e = ck
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 31
		goto a
	}
	jJ = xq
	goto cz
cA:
	cl = *(*int32)(unsafe.Add(a, _consts[73]))
	jK = base.B2i32(cl != c)
	if cl != c {
		jZ = jK
		ek = ao
		aY = ap
		cp = aq
		aZ = cl
		cq = aW
		goto cI
	}
	jL = jK
	jM = cl
	goto cB
cD:
	eg = *(*int32)(unsafe.Add(a, uint32(eb+20)))
	jO = base.B2i32(1073741823 < uint32(eg))
	if jO != 0 {
		eh = jO
		cm = eg
		goto cE
	}
	jP = 1
	m.StepsLeft = b
	return eg<<(uint(jP)%32) | jP
cF:
	jQ = 0
	xv = m.G1
	if xv == 2 {
		goto g3
	}
	cn = cm
	jS = jQ
g4:
	xC = m.G1
	if xC == 2 {
		goto g5
	}
	jT = jQ
g6:
	xJ = m.G1
	if xJ == 0 {
		goto g7
	}
	co = jS
g8:
	xL = m.G1
	jU = 0
	if base.B2i32(xL == jU)|base.B2i32(jT == jU) != 0 {
		goto g9
	}
	as = co
ha:
	xO = m.G1
	if xO == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	xZ = m.G1
	if xZ == 1 {
		e = eh
		f = cm
		g = ec
		h = ed
		i = ee
		j = ef
		k = 32
		goto a
	}
	ej = jY
	goto cG
g3:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 8
	xz = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(xz)))
	xA = *(*int32)(unsafe.Add(a, uint32(jR)))
	xB = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	cn = xA
	jS = xB
	goto g4
hc:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = 0
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = cn
	*(*int32)(unsafe.Add(a, uint32(jX)+4)) = co
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 8
	jY = 0
	goto x
g5:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 4
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	jT = xI
	goto g6
g7:
	xK = *(*int32)(unsafe.Add(a, _consts[63]))
	co = xK
	goto g8
g9:
	ei = 1
	m.StepsLeft = b - 1
	xM = Fn4117(m, co, ei, ei)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == ei {
		goto hc
	}
	as = xM
	goto ha
hb:
	jV = *(*int32)(unsafe.Add(a, uint32(as)))
	if jV&16384 != 0 {
		goto hd
	}
	xP = *(*int32)(unsafe.Add(a, uint32(as+16)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = cn
	jW = 1
he:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = jW
	jY = as
	goto x
hd:
	*(*int32)(unsafe.Add(a, uint32(as))) = jV&-16744449 | 32768
	jW = cn
	goto he
cH:
	m.StepsLeft = b
	return ej
cJ:
	j0 = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	cr = base.B2i32(1073741823 < uint32(j0))
	a0 = j0
	goto cK
cL:
	j1 = 1
	j2 = a0 << (uint(j1) % 32)
	em = j2
	cu = j2 | j1
	goto cO
cM:
	j3 = 0
	x4 = m.G1
	if x4 == 2 {
		goto hf
	}
	cs = a0
	j5 = j3
hg:
	yb = m.G1
	if yb == 2 {
		goto hh
	}
	j6 = j3
hi:
	yi = m.G1
	if yi == 0 {
		goto hj
	}
	ct = j5
hk:
	yk = m.G1
	j7 = 0
	if base.B2i32(yk == j7)|base.B2i32(j6 == j7) != 0 {
		goto hl
	}
	at = ct
hm:
	yn = m.G1
	if yn == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	yy = m.G1
	if yy == 1 {
		e = cr
		f = a0
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 33
		goto a
	}
	kc = kb
	goto cN
hf:
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 - 8
	x8 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(x8)))
	x9 = *(*int32)(unsafe.Add(a, uint32(j4)))
	ya = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	cs = x9
	j5 = ya
	goto hg
ho:
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = 0
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt + 4
	yu = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = cs
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = ct
	yv = m.G2
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yx + 8
	kb = 0
	goto y
hh:
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye - 4
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	j6 = yh
	goto hi
hj:
	yj = *(*int32)(unsafe.Add(a, _consts[63]))
	ct = yj
	goto hk
hl:
	el = 1
	m.StepsLeft = b - 1
	yl = Fn4117(m, ct, el, el)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == el {
		goto ho
	}
	at = yl
	goto hm
hn:
	j8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if j8&16384 != 0 {
		goto hp
	}
	yo = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = cs
	j9 = 1
hq:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = j9
	kb = at
	goto y
hp:
	*(*int32)(unsafe.Add(a, uint32(at))) = j8&-16744449 | 32768
	j9 = cs
	goto hq
cP:
	m.StepsLeft = b - 1
	yA = Fn5930(m, aY, aZ, cu)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		e = em
		f = cu
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 34
		goto a
	}
	kd = yA
	goto cQ
cS:
	if c != 2 {
		goto hr
	}
	kj = en
hs:
	m.StepsLeft = b
	return kj
hr:
	kj = 10
	goto hs
cT:
	yE = *(*int32)(unsafe.Add(a, uint32(au+16)))
	yF = *(*int32)(unsafe.Add(a, uint32(au+24)))
	yG = *(*int32)(unsafe.Add(a, uint32(au+20)))
	et = yE - (yF + yG)
	kk = base.B2i32(1073741823 < uint32(et))
	if kk != 0 {
		eu = kk
		ev = et
		goto cU
	}
	kl = 1
	m.StepsLeft = b
	return et<<(uint(kl)%32) | kl
cV:
	km = 0
	yI = m.G1
	if yI == 2 {
		goto ht
	}
	cv = ev
	ko = km
hu:
	yP = m.G1
	if yP == 2 {
		goto hv
	}
	kp = km
hw:
	yW = m.G1
	if yW == 0 {
		goto hx
	}
	cw = ko
hy:
	yY = m.G1
	kq = 0
	if base.B2i32(yY == kq)|base.B2i32(kp == kq) != 0 {
		goto hz
	}
	av = cw
hA:
	y1 = m.G1
	if y1 == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	zc = m.G1
	if zc == 1 {
		e = eu
		f = ev
		g = ep
		h = eq
		i = er
		j = es
		k = 35
		goto a
	}
	kv = ku
	goto cW
ht:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 8
	yM = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(yM)))
	yN = *(*int32)(unsafe.Add(a, uint32(kn)))
	yO = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	cv = yN
	ko = yO
	goto hu
hC:
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y4))) = 0
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 + 4
	y8 = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = cv
	*(*int32)(unsafe.Add(a, uint32(kt)+4)) = cw
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb + 8
	ku = 0
	goto z
hv:
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS - 4
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	kp = yV
	goto hw
hx:
	yX = *(*int32)(unsafe.Add(a, _consts[63]))
	cw = yX
	goto hy
hz:
	ew = 1
	m.StepsLeft = b - 1
	yZ = Fn4117(m, cw, ew, ew)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == ew {
		goto hC
	}
	av = yZ
	goto hA
hB:
	kr = *(*int32)(unsafe.Add(a, uint32(av)))
	if kr&16384 != 0 {
		goto hD
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(av+16)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = cv
	ks = 1
hE:
	*(*int32)(unsafe.Add(a, uint32(av+12))) = ks
	ku = av
	goto z
hD:
	*(*int32)(unsafe.Add(a, uint32(av))) = kr&-16744449 | 32768
	ks = cv
	goto hE
cX:
	m.StepsLeft = b
	return kv
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, gw, gx, gy, gz, gA, C, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, c, s, d, W, al, z, aa, dU, v, dV, t, u, gN int32
	var gO, gP, gQ, gR, gS, gT, e, gU, gV, dW, A, w, gW, gX, gY, aZ int32
	var gZ, g0, J, D, g1, g2, dX, co, g3, g4, g5, g6, g7, cp, g8, g9 int32
	var ha, am, dY, dZ, hb, hc, hd, he, hf, hg, hh, cq, hi, hj, hk, a0 int32
	var cr, hl, d0, d1, hm, hn, aC, ho, hp, hq, d2, d3, hr, hs, d4, ht int32
	var d5, d6, hu, d7, d8, hv, hw, hx, hy, hz, hA, cs, hB, hC, hD, d9 int32
	var hE, ct, hF, cu, hG, hH, hI, hJ, hK, hL, ea, hM, a1, hN, hO, hP int32
	var hQ, hR, hS, hT, eb, hU, hV, ec, cv, hW, ed, hX, hY, ee, hZ, h0 int32
	var h1, h2, h3, h4, h5, ef, h6, h7, h8, eg, eh, h9, a2, ia, a3, cw int32
	var ei, a4, ib, ic, ej, ek, cx, a5, id, el, ie, ig, ih, ii, ij, em int32
	var ik, cy, il, im, in, io, ip, iq, ir, cz, is, en, it, iu, a6, iv int32
	var iw, eo, ix, ep, iy, eq, er, iz, iA, iB, iC, iD, iE, es, iF, iG int32
	var iH, et, iI, cA, iJ, eu, cB, iK, cC, a7, iL, cD, iM, iN, iO, iP int32
	var iQ, cE, iR, iS, iT, cF, ev, ew, iU, iV, iW, iX, iY, iZ, i0, ex int32
	var i1, cG, i2, i3, i4, a8, cH, cI, i5, ey, i6, i7, a9, i8, i9, ja int32
	var jb, jc, jd, je, jf, cJ, jg, jh, ji, cK, jj, cL, jk, cM, ba, jl int32
	var jm, jn, jo, jp, jq, jr, js, cN, jt, ju, jv, jw, jx, jy, jz, ez int32
	var jA, cO, eA, bb, jB, eB, jC, jD, eC, jE, jF, jG, jH, jI, jJ, eD int32
	var jK, jL, jM, jN, jO, cP, jP, cQ, jQ, cR, cS, jR, cT, jS, jT, jU int32
	var jV, jW, cU, jX, jY, jZ, cV, eE, eF, j0, j1, j2, j3, j4, j5, j6 int32
	var cW, j7, cX, j8, j9, ka, bc, bd, cY, kb, eG, kc, kd, aD, ke, kf int32
	var kg, eH, eI, kh, ki, eJ, kj, kk, eK, eL, kl, km, kn, ko, kp, kq int32
	var cZ, kr, ks, kt, eM, ku, eN, P, an, kv, eO, eP, c0, c1, kw, eQ int32
	var eR, kx, eS, x, aE, ky, eT, ab, Q, be, kz, kA, kB, X, kC, eU int32
	var kD, kE, kF, eV, kG, kH, c2, c3, kI, kJ, ao, R, S, T, kK, kL int32
	var aF, kM, eW, kN, c4, kO, kP, kQ, kR, kS, c5, kT, kU, kV, c6, eX int32
	var eY, kW, kX, kY, kZ, k0, k1, k2, c7, k3, c8, k4, k5, k6, bf, bg int32
	var c9, k7, eZ, k8, k9, aG, la, lb, lc, e0, e1, ld, le, e2, lf, lg int32
	var e3, e4, lh, li, lj, lk, ll, lm, da, ln, lo, lp, e5, lq, bh, lr int32
	var ls, lt, lu, lv, lw, lx, ly, bi, lz, lA, lB, lC, lD, lE, lF, lG int32
	var e6, lH, lI, lJ, lK, lL, lM, lN, e7, lO, lP, lQ, lR, lS, e8, lT int32
	var G, lU, lV, lW, bj, bk, bl, lX, e9, lY, lZ, aH, l7, bm, fa, aI int32
	var bn, l8, db, bo, bp, bq, br, l9, ma, mb, dc, fb, dd, de, df, mc int32
	var bs, md, me, mf, bt, mg, mh, fc, bu, bv, bw, bx, by, mi, fd, mj int32
	var mk, ap, aq, bz, bA, bB, ml, fe, mm, mn, aJ, mo, ff, dg, fg, mp int32
	var mq, Y, bC, bD, dh, mr, fh, ms, mt, aK, mu, fi, fj, fk, mv, mw int32
	var bE, bF, bG, di, dj, mx, fl, my, mz, aL, mA, fm, fn, mB, K, E int32
	var ac, dk, ad, fo, fp, mC, mD, fq, mE, bH, bI, bJ, mF, fr, mG, mH int32
	var aM, mI, fs, ft, dl, fu, mJ, ar, bK, bL, as, mK, mL, fv, mM, mN int32
	var fw, bM, mO, fx, mP, mQ, at, mR, fy, fz, dm, fA, bN, mS, mT, mU int32
	var bO, mV, mW, fB, fC, fD, fE, dn, mX, mY, mZ, bP, bQ, bR, m0, fF int32
	var m1, m2, au, m3, fG, fH, do, fI, L, H, dp, dq, bS, bT, bU, aN int32
	var aO, m4, bV, fJ, m5, m6, fK, bW, aP, dr, m7, m8, m9, I, na, nb int32
	var fL, fM, fN, ds, nc, fO, dt, du, dv, nd, ne, nf, dw, ng, fP, fQ int32
	var ae, aQ, fR, aR, fS, fT, nh, ni, fU, nj, av, bX, bY, nk, fV, nl int32
	var nm, aw, nn, fW, fX, dx, fY, bZ, b0, b1, no, np, nq, b2, nr, N int32
	var U, V, ax, fZ, ay, b3, aS, aT, aU, ns, b4, nt, f0, nu, nv, nw int32
	var f1, nx, ny, f2, b5, b6, nz, f3, nA, nB, az, nC, f4, f5, dy, b7 int32
	var dz, nD, nE, nF, b8, nG, nH, f6, dA, dB, b9, dC, dD, dE, dF, dG int32
	var dH, dI, nI, f7, f8, f9, ga, aV, ca, aW, dJ, gb, cb, cc, cd, gc int32
	var gd, nJ, ge, nK, gf, gg, ce, cf, cg, ch, nL, gh, nM, nN, aX, nO int32
	var dK, dL, nP, gi, nQ, ci, cj, dM, gj, nR, gk, nS, nT, ck, nU, gl int32
	var gm, nV, Z, nW, f, g, h, i, j, k, l, n, o, p, q, nX int32
	var nY, nZ, n0, n1, n2, F, n3, n4, n5 int32
	var n6, y, n7, gn, gp, gq, dN, aA, gr, cl, af, aY, n8, dO, dP, cm float64
	var cn, dQ, ag, dR, gs, O, B, ah, ai, aB, dS, dT, r float64
	var aj, gt, gu, gv int64
	_, _ = ki, le
	ak = 0
	gw = m.G1
	if gw == 2 {
		goto v
	}
	c = l0
	s = l1
	d = l2
	W = l3
	al = l4
	z = l5
	aa = l6
	dU = ak
	v = ak
	dV = ak
	t = ak
	u = ak
	y = float64(0)
w:
	gN = m.G1
	if gN == 2 {
		goto x
	}
	e = ak
y:
	gU = m.G1
	if gU == 0 {
		goto z
	}
	A = dU
	w = dV
A:
	gW = m.G1
	if gW == 0 {
		goto B
	}
C:
	gX = m.G1
	if gX == 0 {
		goto D
	}
	aZ = al
E:
	gZ = m.G1
	if gZ == 0 {
		goto F
	}
	J = aZ
	D = aa
G:
	g1 = m.G1
	if g1 == 0 {
		goto H
	}
I:
	g2 = m.G1
	dX = 0
	if base.B2i32(g2 == dX)|base.B2i32(e == dX) != 0 {
		goto J
	}
	ct = J
K:
	hF = m.G1
	if hF == 0 {
		P = ct
		an = D
		ag = y
		goto c
	}
	cu = ct
L:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	a2 = cu
N:
	ia = m.G1
	if ia == 0 {
		goto O
	}
	cx = a2
	a5 = D
	aY = y
P:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	cA = cx
R:
	iJ = m.G1
	if iJ == 0 {
		P = cA
		an = a5
		ag = aY
		goto c
	}
	eu = cA
	cB = a5
	dP = aY
S:
	iK = m.G1
	if iK == 0 {
		goto T
	}
	cC = eu
	a7 = cB
	cm = dP
U:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	cL = cC
W:
	jk = m.G1
	if jk == 0 {
		P = cL
		an = a7
		ag = cm
		goto c
	}
	cM = cL
	ba = a7
	cn = cm
X:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	cQ = cM
Z:
	jQ = m.G1
	if jQ == 0 {
		P = cQ
		an = ba
		ag = cn
		goto c
	}
	cR = cQ
	cS = ba
	dQ = cn
aa:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	eN = cR
ac:
	P = eN
	an = cS
	ag = dQ
c:
	kv = m.G1
	if kv == 0 {
		goto ad
	}
	eP = an
ae:
	c0 = P
	c1 = eP
	dR = ag
af:
	kw = m.G1
	if kw == 0 {
		goto ag
	}
	eQ = c0
	eR = c1
	gs = dR
ah:
	kx = m.G1
	if kx != 0 {
		goto ai
	}
	eS = 6
aj:
	x = eS
	aE = eR
	O = gs
e:
	ky = m.G1
	if ky == 0 {
		goto ak
	}
	ab = z
	Q = aE
	be = A
al:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	X = be
an:
	kC = m.G1
	if X != 0 {
		goto ao
	}
	eU = 1
ap:
	if eU == 0 {
		ao = x
		R = ab
		S = Q
		T = X
		B = O
		goto d
	}
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	eV = ab
ar:
	kG = m.G1
	if kG == 0 {
		goto as
	}
	c3 = eV
at:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
av:
	ao = x
	R = c3
	S = Q
	T = X
	B = O
d:
	kK = m.G1
	if kK == 0 {
		goto aw
	}
	aF = ao
ax:
	kM = m.G1
	if aF != 0 {
		goto ay
	}
	eW = 1
az:
	if eW != 0 {
		goto aA
	}
	dc = aF
	fb = R
	dd = S
	de = T
	df = v
aB:
	mc = m.G1
	if mc != 0 {
		goto aC
	}
	bs = 0
aD:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
	bt = dc
aF:
	mg = m.G1
	if mg == 0 {
		goto aG
	}
	fc = bt
aH:
	bu = fc
	bv = bs
	bw = dd
	bx = de
	by = df
f:
	mi = m.G1
	if mi == 0 {
		goto aI
	}
	ap = bu
	aq = bv
	bz = bw
	bA = bx
	bB = by
aJ:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(e == 14) != 0 {
		goto aK
	}
	aJ = bz
aL:
	mo = m.G1
	if mo == 0 {
		goto aM
	}
	Y = s
	bC = aJ
	bD = bA
	dh = bB
aN:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 15) != 0 {
		goto aO
	}
	aK = bC
aP:
	mu = m.G1
	if mu == 0 {
		goto aQ
	}
	bE = d
	bF = ap
	bG = aK
	di = bD
	dj = dh
aR:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 16) != 0 {
		goto aS
	}
	aL = bE
aT:
	mA = m.G1
	if mA == 0 {
		goto aU
	}
	K = Y
	E = aL
	ac = bF
	dk = aq
	ad = bG
	fo = di
	fp = dj
	ah = B
aV:
	mC = m.G1
	if mC == 0 {
		goto aW
	}
	bH = dk
	bI = fo
	bJ = fp
aX:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(e == 17) != 0 {
		goto aY
	}
	aM = bI
aZ:
	mI = m.G1
	if mI == 0 {
		goto a0
	}
	ar = aM
	bK = bJ
	bL = t
	as = u
a1:
	mK = m.G1
	if mK == 0 {
		goto a2
	}
	bM = bH
a3:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(e == 18) != 0 {
		goto a4
	}
	at = bM
a5:
	mR = m.G1
	if mR == 0 {
		goto a6
	}
	bN = at
a7:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(e == 19) != 0 {
		goto a8
	}
	bO = ar
a9:
	mV = m.G1
	if mV == 0 {
		goto ba
	}
	fB = bO
bb:
	fC = bN
	fD = fB
	fE = bK
	dn = bL
bc:
	mX = m.G1
	if mX == 0 {
		goto bd
	}
	bP = fC
	bQ = fD
	bR = fE
be:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 20) != 0 {
		goto bf
	}
	au = bP
bg:
	m3 = m.G1
	if m3 == 0 {
		goto bh
	}
	L = K
	H = E
	dp = ac
	dq = au
	bS = ad
	bT = bQ
	bU = bR
	aN = dn
	aO = as
	ai = ah
bi:
	m4 = m.G1
	if m4 == 0 {
		goto bj
	}
	bW = dp
	aP = dq
	dr = bS
bk:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(e == 21) != 0 {
		goto bl
	}
	I = bW
bm:
	na = m.G1
	if na == 0 {
		goto bn
	}
	dt = dr
	du = bT
	dv = bU
bo:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(e == 22) != 0 {
		goto bp
	}
	dw = c
bq:
	ng = m.G1
	if ng == 0 {
		goto br
	}
	ae = dw
	aQ = I
	fR = aP
	aR = dt
	fS = du
	fT = dv
bs:
	nh = m.G1
	if nh == 0 {
		goto bt
	}
	av = fR
	bX = fS
	bY = fT
bu:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 23) != 0 {
		goto bv
	}
	aw = bX
bw:
	nn = m.G1
	if nn == 0 {
		goto bx
	}
	bZ = bY
	b0 = aN
	b1 = aO
by:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(e == 24) != 0 {
		goto bz
	}
	b2 = aw
bA:
	nr = m.G1
	if nr == 0 {
		goto bB
	}
	N = ae
	U = L
	V = H
	ax = aQ
	fZ = av
	ay = aR
	b3 = b2
	aS = bZ
	aT = b0
	aU = b1
	aB = ai
bC:
	ns = m.G1
	if ns != 0 {
		goto bD
	}
	b4 = 0
bE:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(e == 25) != 0 {
		goto bF
	}
bG:
	nv = m.G1
	if nv == 0 {
		goto bH
	}
	b5 = b4
	b6 = b3
bI:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 26) != 0 {
		goto bJ
	}
	az = b5
bK:
	nC = m.G1
	if nC == 0 {
		goto bL
	}
	b7 = az
	dz = b6
bM:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 27) != 0 {
		goto bN
	}
	b8 = dz
bO:
	nG = m.G1
	if nG == 0 {
		goto bP
	}
	f6 = b8
bQ:
	dA = N
	dB = U
	b9 = V
	dC = ax
	dD = b7
	dE = ay
	dF = f6
	dG = aS
	dH = aT
	dI = aU
	dS = aB
j:
	nI = m.G1
	if nI == 0 {
		goto bR
	}
	f8 = dD
	f9 = dF
	ga = dG
bS:
	aV = dA
	ca = dB
	aW = b9
	dJ = dC
	gb = f8
	cb = dE
	cc = f9
	cd = ga
	gc = dH
	gd = dI
	dT = dS
bT:
	nJ = m.G1
	if nJ == 0 {
		goto bU
	}
	ce = dJ
	cf = gb
	cg = gc
	ch = gd
bV:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(e == 28) != 0 {
		goto bW
	}
	aX = ce
bX:
	nO = m.G1
	if nO == 0 {
		goto bY
	}
	ci = ca
	cj = aW
	dM = aX
	gj = cb
bZ:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(e == 29) != 0 {
		goto b0
	}
	ck = cj
b1:
	nU = m.G1
	if nU == 0 {
		goto b2
	}
b3:
	Z = cf
b:
	nW = m.G1
	if nW == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 56
	gA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(C)))
	gC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gH = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+32))
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(C)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+44))
	n6 = *(*float64)(unsafe.Add(a, uint32(C)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = gB
	s = gM
	d = gC
	W = gD
	al = gE
	z = gF
	aa = gG
	dU = gH
	v = gI
	dV = gJ
	t = gK
	u = gL
	y = n6
	goto w
a:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = q
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = p
	*(*float64)(unsafe.Add(a, uint32(F)+48)) = r
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 56
	m.StepsLeft = b
	return 0
x:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	e = gT
	goto y
z:
	gV = m.G0
	dW = gV - 112
	m.G0 = dW
	A = al - 1
	w = dW
	goto A
B:
	switch A - 1 {
	case 0:
	case 1:
		N = c
		U = s
		V = d
		ax = al
		fZ = z
		ay = aa
		b3 = A
		aS = v
		aT = t
		aU = u
		aB = y
		goto bC
	default:
		L = s
		H = d
		dp = al
		dq = z
		bS = aa
		bT = A
		bU = v
		aN = t
		aO = u
		ai = y
		goto bi
	}
	goto C
D:
	if aa != 0 {
		K = s
		E = d
		ac = al
		dk = z
		ad = aa
		fo = A
		fp = v
		ah = y
		goto aV
	}
	gY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = base.B2i32(gY == 10)
	goto E
F:
	if aZ != 0 {
		ao = aZ
		R = z
		S = aa
		T = A
		B = y
		goto d
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 2
	D = int32(uint32(g0)>>8)&127 - 59
	goto G
H:
	switch D {
	case 0:
	case 1:
		cu = J
		goto L
	default:
		c0 = J
		c1 = D
		dR = y
		goto af
	case 4:
		cR = J
		cS = D
		dQ = y
		goto aa
	case 36:
		x = J
		aE = D
		O = y
		goto e
	case 37:
		eQ = J
		eR = D
		gs = y
		goto ah
	case 38:
		eu = J
		cB = D
		dP = y
		goto S
	case 42:
		cC = J
		a7 = D
		cm = y
		goto U
	case 50:
		cM = J
		ba = D
		cn = y
		goto X
	}
	goto I
J:
	co = 0
	g3 = m.G1
	if g3 == 2 {
		goto b5
	}
	am = d
	dY = co
	dZ = co
b6:
	hb = m.G1
	if hb == 2 {
		goto b7
	}
	cq = co
b8:
	hi = m.G1
	if hi == 0 {
		goto b9
	}
	a0 = dY
	cr = dZ
ca:
	hl = m.G1
	d0 = 0
	if base.B2i32(hl == d0)|base.B2i32(cq == d0) != 0 {
		goto cb
	}
	aC = a0
cc:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto cd
	}
	hq = *(*int32)(unsafe.Add(a, uint32(am+28)))
	d2 = base.B2i32(hq == 0)
ce:
	if d2 != 0 {
		goto cf
	}
	d3 = 1
cg:
	if d3 != 0 {
		goto ch
	}
	d6 = aC
ci:
	hu = m.G1
	if hu == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hE = m.G1
	if hE == 1 {
		f = c
		g = s
		h = d
		i = J
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = 0
		goto a
	}
	ct = d9
	goto K
b5:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 12
	g7 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	am = g8
	dY = ha
	dZ = g9
	goto b6
l:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = d8
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = am
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cr
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 12
	d9 = 0
	goto k
b7:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	cq = hh
	goto b8
b9:
	hj = *(*int32)(unsafe.Add(a, uint32(am+32)))
	hk = *(*int32)(unsafe.Add(a, uint32(am+24)))
	a0 = hk
	cr = hj
	goto ca
cb:
	d1 = 0
	m.StepsLeft = b - 1
	hm = Fn4150(m, a0, cr, d1)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		d7 = a0
		d8 = d1
		goto l
	}
	aC = hm
	goto cc
cd:
	d2 = am
	goto ce
cf:
	d3 = ho
	goto cg
ch:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(cq == 1) != 0 {
		goto ck
	}
	d5 = aC
cl:
	d6 = d5
	goto ci
ck:
	m.StepsLeft = b - 1
	hs = Fn9049(m, aC)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	ht = m.G1
	if ht == d4 {
		d7 = aC
		d8 = d4
		goto l
	}
	d5 = hs
	goto cl
cj:
	d9 = d6
	goto k
M:
	hH = m.G1
	if hH == 2 {
		goto cm
	}
	a1 = d
	gn = float64(0)
cn:
	hN = m.G1
	if hN == 2 {
		goto co
	}
	eb = 0
cp:
	hU = m.G1
	if hU == 0 {
		goto cq
	}
	cv = a1
	dN = gn
cr:
	hW = m.G1
	ed = 0
	if base.B2i32(hW == ed)|base.B2i32(eb == ed) != 0 {
		goto cs
	}
	ee = cv
ct:
	hZ = m.G1
	if hZ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eh = 1
	h9 = m.G1
	if h9 == eh {
		f = c
		g = s
		h = d
		i = cu
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = eh
		goto a
	}
	a2 = eg
	goto N
cm:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 12
	hL = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(ea)))
	n7 = *(*float64)(unsafe.Add(a, uint32(ea)+4))
	a1 = hM
	gn = n7
	goto cn
cv:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = cv
	*(*float64)(unsafe.Add(a, uint32(ef)+4)) = dN
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	eg = 0
	goto m
co:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	eb = hT
	goto cp
cq:
	hV = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	m.StepsLeft = b - 1
	gp = Fn10475(m, hV, 0)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if ec != 0 {
		goto cw
	}
	gq = gp
cx:
	cv = ec
	dN = gq
	goto cr
cw:
	gq = base.F64_neg(gp)
	goto cx
cs:
	m.StepsLeft = b - 1
	hX = Fn7330(m, dN)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto cv
	}
	ee = hX
	goto ct
cu:
	eg = ee
	goto m
O:
	aA = *(*float64)(unsafe.Add(a, uint32(a2+12)))
	a3 = w + 96
	aj = base.I64_reinterpret_f64(aA)
	cw = base.I32_wrap_i64(int64(uint64(aj)>>52)) & 2047
	ei = cw - 1023
	if 1075 <= uint32(cw) {
		goto cy
	}
	if uint32(cw) <= 1022 {
		goto cz
	}
	gt = base.I64_extend_i32_u(ei)
	if aj<<(uint(gt)%64)&4503599627370495 == 0 {
		goto cA
	}
	gu = int64(-4503599627370496) >> (uint(gt) % 64) & aj
	*(*int64)(unsafe.Add(a, uint32(a3))) = gu
	gr = base.F64_sub(aA, base.F64_reinterpret_i64(gu))
cB:
	cl = gr
g:
	a4 = base.F64_ne(cl, float64(0))
	if a4 != 0 {
		P = a2
		an = a4
		ag = y
		goto c
	}
	af = *(*float64)(unsafe.Add(a, uint32(w)+96))
	ib = base.B2i32(base.F64_lt(af, float64(1.073741824e+09)) == 0)
	if base.F64_lt(af, float64(1.073741824e+09)) == 0 {
		ek = ib
		goto n
	}
	ic = base.B2i32(base.F64_ge(af, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(af, float64(-1.073741824e+09)) == 0 {
		ek = ic
		goto n
	}
	ej = 1
	x = base.I32_trunc_sat_f64_s(af)<<(uint(ej)%32) | ej
	aE = a4
	O = af
	goto e
cy:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	if base.B2i32(ei == 1024)&base.B2i32(aj&4503599627370495 != 0) != 0 {
		gr = aA
		goto cB
	}
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
cz:
	*(*int64)(unsafe.Add(a, uint32(a3))) = aj & int64(-9223372036854775807-1)
	cl = aA
	goto g
cA:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
n:
	cx = ek
	a5 = a4
	aY = af
	goto P
Q:
	el = 0
	ie = m.G1
	if ie == 2 {
		goto cC
	}
	dO = aY
	cy = el
cD:
	il = m.G1
	if il == 2 {
		goto cE
	}
	cz = el
cF:
	is = m.G1
	en = 0
	if base.B2i32(is == en)|base.B2i32(cz == en) != 0 {
		goto cG
	}
	a6 = cy
cH:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(cz == 1) != 0 {
		goto cI
	}
	ep = a6
cJ:
	iy = m.G1
	if iy == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iI = m.G1
	if iI == 1 {
		f = c
		g = s
		h = d
		i = cx
		j = z
		k = a5
		l = A
		n = v
		o = t
		p = u
		r = aY
		q = 2
		goto a
	}
	cA = et
	goto R
cC:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(ij)))
	n8 = *(*float64)(unsafe.Add(a, uint32(em)))
	ik = *(*int32)(unsafe.Add(a, uint32(em)+8))
	dO = n8
	cy = ik
	goto cD
p:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = er
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*float64)(unsafe.Add(a, uint32(es))) = dO
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = eq
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 12
	et = 0
	goto o
cE:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	cz = ir
	goto cF
cG:
	m.StepsLeft = b - 1
	it = Fn4175(m, dO)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		eq = cy
		er = 0
		goto p
	}
	a6 = it
	goto cH
cI:
	m.StepsLeft = b - 1
	iw = Fn4136(m, a6)
	a = m.M
	b = m.StepsLeft
	eo = 1
	ix = m.G1
	if ix == eo {
		eq = a6
		er = eo
		goto p
	}
	ep = iw
	goto cJ
cK:
	et = ep
	goto o
T:
	x = 0
	aE = cB
	O = dP
	goto e
V:
	cD = 0
	iM = m.G1
	if iM == 2 {
		goto cL
	}
	cF = d
	ev = cD
	ew = cD
cM:
	iU = m.G1
	if iU == 2 {
		goto cN
	}
	ex = cD
cO:
	i1 = m.G1
	if i1 == 0 {
		goto cP
	}
	a8 = cF
	cH = ev
	cI = ew
cQ:
	i5 = m.G1
	ey = 0
	if base.B2i32(i5 == ey)|base.B2i32(ex == ey) != 0 {
		goto cR
	}
	a9 = a8
cS:
	i8 = m.G1
	if i8 == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jj = m.G1
	if jj == 1 {
		f = c
		g = s
		h = d
		i = cC
		j = z
		k = a7
		l = A
		n = v
		o = t
		p = u
		r = cm
		q = 3
		goto a
	}
	cL = cK
	goto W
cL:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 12
	iQ = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(cE)))
	iS = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	cF = iR
	ev = iT
	ew = iS
	goto cM
cU:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = 0
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a8
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = cH
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	cK = 0
	goto h
cN:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	ex = i0
	goto cO
cP:
	cG = *(*int32)(unsafe.Add(a, uint32(cF+24)))
	i2 = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	i4 = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	a8 = i4
	cH = i3
	cI = i2
	goto cQ
cR:
	m.StepsLeft = b - 1
	i6 = Fn9882(m, cI, cH, a8)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto cU
	}
	a9 = i6
	goto cS
cT:
	if a9&1 == 0 {
		m.StepsLeft = b - 1
		i9 = Fn9892(m, a9)
		a = m.M
		b = m.StepsLeft
		cK = i9
		goto h
	}
	cK = a9<<8 | 14
	goto h
Y:
	jm = m.G1
	if jm == 2 {
		goto cV
	}
	cN = d
cW:
	jt = m.G1
	if jt == 2 {
		goto cX
	}
	ez = 0
cY:
	jA = m.G1
	if jA == 0 {
		goto cZ
	}
	bb = cN
c0:
	jB = m.G1
	eB = 0
	if base.B2i32(jB == eB)|base.B2i32(ez == eB) != 0 {
		goto c1
	}
	eC = bb
c2:
	jE = m.G1
	if jE == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jP = m.G1
	if jP == 1 {
		f = c
		g = s
		h = d
		i = cM
		j = z
		k = ba
		l = A
		n = v
		o = t
		p = u
		r = cn
		q = 4
		goto a
	}
	cQ = cP
	goto Z
cV:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	cN = js
	goto cW
c4:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	eD = 4
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + eD
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = bb
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + eD
	cP = 0
	goto i
cX:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	ez = jz
	goto cY
cZ:
	cO = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	if !(0 <= cO+1073741824) {
		bb = cO
		goto c0
	}
	eA = 1
	cP = cO<<(uint(eA)%32) | eA
	goto i
c1:
	m.StepsLeft = b - 1
	jC = Fn4138(m, bb)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto c4
	}
	eC = jC
	goto c2
c3:
	cP = eC
	goto i
ab:
	cT = 0
	jS = m.G1
	if jS == 2 {
		goto c5
	}
	cV = d
	eE = cT
	eF = cT
c6:
	j0 = m.G1
	if j0 == 2 {
		goto c7
	}
	cW = cT
c8:
	j7 = m.G1
	if j7 == 0 {
		goto c9
	}
	bc = cV
	bd = eE
	cY = eF
da:
	kb = m.G1
	eG = 0
	if base.B2i32(kb == eG)|base.B2i32(cW == eG) != 0 {
		goto db
	}
	aD = bc
dc:
	ke = m.G1
	kf = m.G1
	if kf != 0 {
		goto dd
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	eH = kg & 48
de:
	if eH != 0 {
		goto df
	}
	eI = 1
dg:
	if eI != 0 {
		goto dh
	}
di:
	kk = m.G1
	if kk == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ku = m.G1
	if ku == 1 {
		f = c
		g = s
		h = d
		i = cR
		j = z
		k = cS
		l = A
		n = v
		o = t
		p = u
		r = dQ
		q = 5
		goto a
	}
	eN = eM
	goto ac
c5:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 12
	jW = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(cU)))
	jY = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = jX
	eE = jZ
	eF = jY
	goto c6
r:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eL
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eK
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = cY
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	eM = 0
	goto q
c7:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	cW = j6
	goto c8
c9:
	cX = *(*int32)(unsafe.Add(a, uint32(cV+24)))
	j8 = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	ka = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	bc = ka
	bd = j8
	cY = j9
	goto da
db:
	m.StepsLeft = b - 1
	kc = Fn9603(m, bd, cY, bc)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		eK = bc
		eL = 0
		goto r
	}
	aD = kc
	goto dc
dd:
	eH = bd
	goto de
df:
	eI = ke
	goto dg
dh:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(cW == 1) != 0 {
		goto dk
	}
dl:
	goto di
dk:
	m.StepsLeft = b - 1
	ki = Fn9432(m, aD)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	kj = m.G1
	if kj == eJ {
		eK = aD
		eL = eJ
		goto r
	}
	goto dl
dj:
	eM = aD
	goto q
ad:
	eO = base.B2i32(P != 10)
	if P != 10 {
		x = P
		aE = eO
		O = ag
		goto e
	}
	eP = eO
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(z))) = 10
	ao = c0
	R = z
	S = c1
	T = A
	B = dR
	goto d
ai:
	eS = eQ
	goto aj
ak:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = eT + 4
	Q = eT
	be = w + 108
	goto al
am:
	m.StepsLeft = b - 1
	kA = Fn9322(m, ab, x, be)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = be
		n = v
		o = t
		p = u
		r = O
		q = 6
		goto a
	}
	X = kA
	goto an
ao:
	eU = kC
	goto ap
aq:
	m.StepsLeft = b - 1
	kE = Fn9325(m, ab, x, W)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 7
		goto a
	}
	eV = kE
	goto ar
as:
	kH = base.B2i32(x == 0)
	if x == 0 {
		ao = x
		R = kH
		S = Q
		T = X
		B = O
		goto d
	}
	c2 = x & 3
	if c2 != 0 {
		ao = x
		R = c2
		S = Q
		T = X
		B = O
		goto d
	}
	c3 = c2
	goto at
au:
	m.StepsLeft = b - 1
	Fn5546(m, Q, x)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		f = c
		g = s
		h = d
		i = x
		j = c3
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 8
		goto a
	}
	goto av
aw:
	kL = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = base.B2i32(kL&32512 != 16128)
	goto ax
ay:
	eW = kM
	goto az
aA:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 9) != 0 {
		goto dm
	}
	bh = aF
dn:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(e == 10) != 0 {
		goto do
	}
	G = R
dp:
	lU = m.G1
	if lU == 0 {
		goto dq
	}
	bj = bh
	bk = S
	bl = T
dr:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(e == 11) != 0 {
		goto ds
	}
	aH = bj
dt:
	l7 = m.G1
	if l7 == 0 {
		goto du
	}
	bo = aH
	bp = bk
	bq = bl
	br = v
dv:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(e == 12) != 0 {
		goto dw
	}
dx:
	mb = m.G1
	if mb == 0 {
		bu = bo
		bv = G
		bw = bp
		bx = bq
		by = br
		goto f
	}
	dc = bo
	fb = G
	dd = bp
	de = bq
	df = br
	goto aB
dm:
	c4 = 0
	kO = m.G1
	if kO == 2 {
		goto dy
	}
	c6 = d
	eX = c4
	eY = c4
dz:
	kW = m.G1
	if kW == 2 {
		goto dA
	}
	c7 = c4
dB:
	k3 = m.G1
	if k3 == 0 {
		goto dC
	}
	bf = c6
	bg = eX
	c9 = eY
dD:
	k7 = m.G1
	eZ = 0
	if base.B2i32(k7 == eZ)|base.B2i32(c7 == eZ) != 0 {
		goto dE
	}
	aG = bf
dF:
	la = m.G1
	lb = m.G1
	if lb != 0 {
		goto dG
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	e0 = lc & 48
dH:
	if e0 != 0 {
		goto dI
	}
	e1 = 1
dJ:
	if e1 != 0 {
		goto dK
	}
dL:
	lg = m.G1
	if lg == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lq = m.G1
	if lq == 1 {
		f = c
		g = s
		h = d
		i = aF
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 9
		goto a
	}
	bh = e5
	goto dn
dy:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 12
	kS = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(c5)))
	kU = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = kT
	eX = kV
	eY = kU
	goto dz
t:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = e4
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(da))) = e3
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	e5 = 0
	goto s
dA:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	c7 = k2
	goto dB
dC:
	c8 = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	k4 = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	k5 = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	k6 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	bf = k6
	bg = k4
	c9 = k5
	goto dD
dE:
	m.StepsLeft = b - 1
	k8 = Fn9603(m, bg, c9, bf)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		e3 = bf
		e4 = 0
		goto t
	}
	aG = k8
	goto dF
dG:
	e0 = bg
	goto dH
dI:
	e1 = la
	goto dJ
dK:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(c7 == 1) != 0 {
		goto dN
	}
dO:
	goto dL
dN:
	m.StepsLeft = b - 1
	le = Fn9432(m, aG)
	a = m.M
	b = m.StepsLeft
	e2 = 1
	lf = m.G1
	if lf == e2 {
		e3 = aG
		e4 = e2
		goto t
	}
	goto dO
dM:
	e5 = aG
	goto s
do:
	ls = m.G1
	if ls == 2 {
		goto dP
	}
	bi = bh
dQ:
	lz = m.G1
	lA = m.G1
	if lA == 2 {
		goto dR
	}
	e6 = 0
dS:
	if base.B2i32(lz == 0)|base.B2i32(e6 == 0) != 0 {
		goto dT
	}
dU:
	lI = m.G1
	if lI == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lT = m.G1
	if lT == 1 {
		f = c
		g = s
		h = d
		i = bh
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 10
		goto a
	}
	G = e8
	goto dp
dP:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	bi = ly
	goto dQ
dW:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	e7 = 4
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + e7
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = bi
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + e7
	e8 = 0
	goto u
dR:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	e6 = lG
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn8255(m, bi)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dW
	}
	goto dU
dV:
	e8 = bi
	goto u
dq:
	lV = *(*int32)(unsafe.Add(a, uint32(d+20)))
	lW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = G
	bj = lV
	bk = lW >> 15
	bl = w + 80
	goto dr
ds:
	e9 = 1
	m.StepsLeft = b - 1
	lY = Fn6675(m, c, bk, bj, 7, e9, bl)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == e9 {
		f = c
		g = s
		h = d
		i = bj
		j = G
		k = bk
		l = bl
		n = v
		o = t
		p = u
		r = B
		q = 11
		goto a
	}
	aH = lY
	goto dt
du:
	bm = aH + 8
	fa = s + 12
	aI = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	*(*int32)(unsafe.Add(a, uint32(fa))) = aH
	bn = aI + 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = aH
	l8 = base.B2i32(G == 0)
	if G == 0 {
		bu = l8
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	db = G & 3
	if db != 0 {
		bu = db
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	bo = db
	bp = bn
	bq = aI
	br = bm
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn5546(m, c, G)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		f = c
		g = s
		h = d
		i = bo
		j = G
		k = bp
		l = bq
		n = br
		o = t
		p = u
		r = B
		q = 12
		goto a
	}
	goto dx
aC:
	bs = fb
	goto aD
aE:
	m.StepsLeft = b - 1
	me = Fn6682(m, c, s, d, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		f = c
		g = s
		h = d
		i = dc
		j = bs
		k = dd
		l = de
		n = df
		o = t
		p = u
		r = B
		q = 13
		goto a
	}
	bt = me
	goto aF
aG:
	mh = base.B2i32(bt == 0)
	if bt == 0 {
		Z = bs
		goto b
	}
	fc = mh
	goto aH
aI:
	fd = d + 20
	mj = *(*int32)(unsafe.Add(a, uint32(fd)))
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 3
	ap = fd
	aq = 1
	bz = mj
	bA = mk >> 15
	bB = w - -64
	goto aJ
aK:
	fe = 1
	m.StepsLeft = b - 1
	mm = Fn6675(m, c, bA, bz, 59, fe, bB)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == fe {
		f = c
		g = s
		h = d
		i = ap
		j = aq
		k = bz
		l = bA
		n = bB
		o = t
		p = u
		r = B
		q = 14
		goto a
	}
	aJ = mm
	goto aL
aM:
	ff = aJ + 8
	dg = s + 12
	fg = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	*(*int32)(unsafe.Add(a, uint32(fg+4))) = aJ
	mp = *(*int32)(unsafe.Add(a, uint32(ap)))
	mq = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = dg
	bC = mq >> 15
	bD = mp
	dh = ff
	goto aN
aO:
	fh = 0
	m.StepsLeft = b - 1
	ms = Fn6739(m, c, bC, bD, 141, 3, fh, 9, fh)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		f = c
		g = Y
		h = d
		i = ap
		j = aq
		k = bC
		l = bD
		n = dh
		o = t
		p = u
		r = B
		q = 15
		goto a
	}
	aK = ms
	goto aP
aQ:
	fi = aK + 8
	fj = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	fk = fj + 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = aK
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	mw = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = W
	bE = mv >> 15
	bF = mw
	bG = w + 48
	di = fk
	dj = fi
	goto aR
aS:
	fl = 1
	m.StepsLeft = b - 1
	my = Fn6675(m, c, bE, bF, 21, fl, bG)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == fl {
		f = c
		g = Y
		h = bE
		i = bF
		j = aq
		k = bG
		l = di
		n = dj
		o = t
		p = u
		r = B
		q = 16
		goto a
	}
	aL = my
	goto aT
aU:
	fm = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = fm
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
	*(*int32)(unsafe.Add(a, uint32(fm+4))) = aL
	fn = W + 28
	mB = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = mB + 1
	Z = aq
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(dk))) = 10
	if E != 0 {
		goto dX
	}
	fq = -1
dY:
	mE = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bH = 0
	bI = fq
	bJ = mE
	goto aX
dX:
	mD = *(*int32)(unsafe.Add(a, uint32(E)))
	fq = mD >> 15
	goto dY
aY:
	fr = 0
	m.StepsLeft = b - 1
	mG = Fn6672(m, c, bI, bJ, 18, fr, fr)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bH
		k = ad
		l = bI
		n = bJ
		o = t
		p = u
		r = ah
		q = 17
		goto a
	}
	aM = mG
	goto aZ
a0:
	fs = aM + 8
	ft = K + 12
	dl = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = dl
	*(*int32)(unsafe.Add(a, uint32(ft))) = aM
	fu = dl + 4
	*(*int32)(unsafe.Add(a, uint32(fu))) = aM
	mJ = *(*int32)(unsafe.Add(a, uint32(E+24)))
	ar = mJ
	bK = fu
	bL = dl
	as = fs
	goto a1
a2:
	if ar != 0 {
		bN = bH
		goto a7
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fv = *(*int32)(unsafe.Add(a, uint32(mL - -64)))
	if fv != 0 {
		goto dZ
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+36)))
	fw = mN
d0:
	bM = fw
	goto a3
dZ:
	fw = fv
	goto d0
a4:
	fx = 0
	m.StepsLeft = b - 1
	mP = Fn6672(m, c, bM, -1, 14, fx, fx)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bM
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 18
		goto a
	}
	at = mP
	goto a5
a6:
	fy = at + 8
	fz = K + 12
	dm = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = dm
	*(*int32)(unsafe.Add(a, uint32(fz))) = at
	fA = dm + 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = at
	fC = at
	fD = fA
	fE = dm
	dn = fy
	goto bc
a8:
	m.StepsLeft = b - 1
	mT = Fn6682(m, c, K, ar, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bN
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 19
		goto a
	}
	bO = mT
	goto a9
ba:
	mW = base.B2i32(bO == 0)
	if bO == 0 {
		Z = bN
		goto b
	}
	fB = mW
	goto bb
bd:
	mY = *(*int32)(unsafe.Add(a, uint32(E+20)))
	mZ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	bP = mY
	bQ = mZ >> 15
	bR = w + 32
	goto be
bf:
	fF = 1
	m.StepsLeft = b - 1
	m1 = Fn6675(m, c, bQ, bP, 53, fF, bR)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == fF {
		f = c
		g = K
		h = E
		i = ac
		j = bP
		k = ad
		l = bQ
		n = bR
		o = dn
		p = as
		r = ah
		q = 20
		goto a
	}
	au = m1
	goto bg
bh:
	fG = au + 8
	fH = K + 12
	do = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = do
	*(*int32)(unsafe.Add(a, uint32(fH))) = au
	fI = do + 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = au
	dA = c
	dB = K
	b9 = E
	dC = ac
	dD = au
	dE = ad
	dF = fI
	dG = do
	dH = fG
	dI = as
	dS = ah
	goto j
bj:
	if bS != 0 {
		ae = c
		aQ = dp
		fR = dq
		aR = bS
		fS = bT
		fT = bU
		goto bs
	}
	bV = 0
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m5 = base.B2i32(fJ&16 == bV)
	if fJ&16 == bV {
		goto d1
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fK = m6
d2:
	bW = fK + 44
	aP = bV
	dr = m5
	goto bk
d1:
	fK = bV
	goto d2
bl:
	m.StepsLeft = b - 1
	m8 = Fn6676(m, bW, 36)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		f = c
		g = L
		h = H
		i = bW
		j = aP
		k = dr
		l = bT
		n = bU
		o = aN
		p = aO
		r = ai
		q = 21
		goto a
	}
	I = m8
	goto bm
bn:
	*(*int64)(unsafe.Add(a, uint32(I))) = 1
	nb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fL = nb + 68
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = fM + 1
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN
	gv = 4294967295
	*(*int64)(unsafe.Add(a, uint32(I+24))) = gv
	*(*int64)(unsafe.Add(a, uint32(I+16))) = gv
	*(*int32)(unsafe.Add(a, uint32(I+12))) = fM
	ds = I + 32
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	fO = nc & 192
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(fO)
	dt = ds
	du = fO
	dv = fN
	goto bo
bp:
	m.StepsLeft = b - 1
	ne = Fn6871(m, c, L, H, W, I)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		f = c
		g = L
		h = H
		i = I
		j = aP
		k = dt
		l = du
		n = dv
		o = aN
		p = aO
		r = ai
		q = 22
		goto a
	}
	dw = ne
	goto bq
br:
	if dw == 0 {
		Z = aP
		goto b
	}
	fP = L + 12
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = fQ
	*(*int32)(unsafe.Add(a, uint32(fP))) = I
	*(*int32)(unsafe.Add(a, uint32(fQ+4))) = I
	Z = 1
	goto b
bt:
	if H != 0 {
		goto d3
	}
	fU = -1
d4:
	nj = *(*int32)(unsafe.Add(a, uint32(H+20)))
	av = 0
	bX = fU
	bY = nj
	goto bu
d3:
	ni = *(*int32)(unsafe.Add(a, uint32(H)))
	fU = ni >> 15
	goto d4
bv:
	fV = 0
	m.StepsLeft = b - 1
	nl = Fn6672(m, ae, bX, bY, 14, fV, fV)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = bX
		n = bY
		o = aN
		p = aO
		r = ai
		q = 23
		goto a
	}
	aw = nl
	goto bw
bx:
	fW = aw + 8
	fX = L + 12
	dx = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = dx
	*(*int32)(unsafe.Add(a, uint32(fX))) = aw
	fY = dx + 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = aw
	bZ = fY
	b0 = dx
	b1 = fW
	goto by
bz:
	m.StepsLeft = b - 1
	np = Fn6682(m, ae, L, H, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = aw
		n = bZ
		o = b0
		p = b1
		r = ai
		q = 24
		goto a
	}
	b2 = np
	goto bA
bB:
	if b2 != 0 {
		dA = ae
		dB = L
		b9 = H
		dC = aQ
		dD = av
		dE = aR
		dF = b2
		dG = bZ
		dH = b0
		dI = b1
		dS = ai
		goto j
	}
	Z = av
	goto b
bD:
	b4 = fZ
	goto bE
bF:
	f0 = 1
	m.StepsLeft = b - 1
	Fn6684(m, N, U, V, f0, 0)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == f0 {
		f = N
		g = U
		h = V
		i = ax
		j = b4
		k = ay
		l = b3
		n = aS
		o = aT
		p = aU
		r = aB
		q = 25
		goto a
	}
	goto bG
bH:
	if V != 0 {
		b7 = b4
		dz = b3
		goto bM
	}
	nw = *(*int32)(unsafe.Add(a, uint32(N+8)))
	f1 = *(*int32)(unsafe.Add(a, uint32(nw - -64)))
	if f1 != 0 {
		goto d5
	}
	nx = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx+36)))
	f2 = ny
d6:
	b5 = f2
	b6 = -1
	goto bI
d5:
	f2 = f1
	goto d6
bJ:
	f3 = 0
	m.StepsLeft = b - 1
	nA = Fn6672(m, N, b5, -1, 14, f3, f3)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b5
		k = ay
		l = b6
		n = aS
		o = aT
		p = aU
		r = aB
		q = 26
		goto a
	}
	az = nA
	goto bK
bL:
	f4 = az + 8
	f5 = U + 12
	dy = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = dy
	*(*int32)(unsafe.Add(a, uint32(f5))) = az
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = az
	aV = N
	ca = U
	aW = V
	dJ = ax
	gb = az
	cb = ay
	cc = b6
	cd = 1
	gc = dy
	gd = f4
	dT = aB
	goto bT
bN:
	m.StepsLeft = b - 1
	nE = Fn6682(m, N, U, V, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b7
		k = ay
		l = dz
		n = aS
		o = aT
		p = aU
		r = aB
		q = 27
		goto a
	}
	b8 = nE
	goto bO
bP:
	nH = base.B2i32(b8 == 0)
	if b8 == 0 {
		Z = b7
		goto b
	}
	f6 = nH
	goto bQ
bR:
	f7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	f8 = f7
	f9 = f7 >> 15
	ga = 0
	goto bS
bU:
	ge = aW + 20
	nK = *(*int32)(unsafe.Add(a, uint32(ge)))
	if cb != 0 {
		goto d7
	}
	gf = 0
d8:
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = (gf|dJ)<<(uint(gg)%32) | gg
	ce = w + 16
	cf = 1
	cg = ge
	ch = nK
	goto bV
d7:
	gf = 4
	goto d8
bW:
	gh = 1
	m.StepsLeft = b - 1
	nM = Fn6675(m, aV, cc, ch, 64, gh, ce)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == gh {
		f = aV
		g = ca
		h = aW
		i = ce
		j = cf
		k = cb
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 28
		goto a
	}
	aX = nM
	goto bX
bY:
	dK = ca + 12
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = dL
	*(*int32)(unsafe.Add(a, uint32(dK))) = aX
	*(*int32)(unsafe.Add(a, uint32(dL+4))) = aX
	if cd == 0 {
		goto d9
	}
	gi = -1
ea:
	nQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	ci = dK
	cj = nQ
	dM = gi
	gj = dL
	goto bZ
d9:
	nP = *(*int32)(unsafe.Add(a, uint32(aW)))
	gi = nP >> 15
	goto ea
b0:
	gk = 1
	m.StepsLeft = b - 1
	nS = Fn6675(m, aV, dM, cj, 21, gk, w)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == gk {
		f = aV
		g = ci
		h = cj
		i = dM
		j = cf
		k = gj
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 29
		goto a
	}
	ck = nS
	goto b1
b2:
	gl = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ck+8))) = gl
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck
	*(*int32)(unsafe.Add(a, uint32(gl+4))) = ck
	gm = W + 28
	nV = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = nV + 1
	goto b3
b4:
	m.G0 = w + 112
	m.StepsLeft = b
	return Z
}
func Fn8496(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bf, bg, bh, bi, bj, aB, bk, bl, bm, aC, h, aS, bn, bo, bp int32
	var bq, br, bs, bt, c, bu, bv, aT, g, bw, aU, bx, by, ar, bz, bA int32
	var bB, aV, bC, as, bD, bE, bF, bG, aD, bH, bI, at, bJ, bK, bL, i int32
	var bM, bN, au, bO, bP, bQ, bR, bS, bT, aW, bU, bV, aE, aF, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, aX, aY, b4, b5, b6, b7, b8, b9, ca, aZ int32
	var cb, cc, cd, ce, cf, cg, ch, av, j, ci, cj, ck, cl, k, cm, cn int32
	var co, l, cp, cq, cr, cs, n, ct, cu, cv, o, cw, a0, cx, cy, cz int32
	var p, cA, cB, cC, q, cD, a1, cE, cF, cG, r, cH, cI, cJ, s, cK int32
	var a2, cL, cM, cN, t, cO, cP, cQ, u, cR, a3, cS, cT, cU, v, cV int32
	var cW, cX, w, cY, cZ, c0, c1, x, c2, c3, c4, y, c5, c6, c7, c8 int32
	var z, c9, da, db, A, dc, dd, de, df, B, dg, a4, dh, di, C, dj int32
	var a5, dk, dl, dm, D, dn, do, dp, E, dq, dr, ds, dt, F, du, dv int32
	var dw, aw, dx, dy, dz, dA, dB, ax, ay, dC, a6, dD, dE, dF, dG, dH int32
	var aG, dI, dJ, dK, aH, aI, aJ, dL, dM, dN, dO, dP, dQ, dR, dS, a7 int32
	var a8, dT, dU, dV, dW, dX, dY, dZ, aK, d0, d1, d2, d3, d4, d5, d6 int32
	var az, G, d7, d8, d9, ea, eb, ec, aL, ed, ee, ef, aM, aN, aO, eg int32
	var eh, ei, ej, ek, el, em, en, a9, ba, eo, ep, eq, er, es, et, eu int32
	var aP, ev, ew, ex, ey, ez, eA, H, eB, eC, eD, I, eE, eF, eG, eH int32
	var J, eI, eJ, eK, K, eL, eM, eN, eO, L, eP, eQ, eR, N, eS, eT int32
	var eU, eV, O, eW, eX, eY, P, eZ, e0, e1, e2, Q, e3, e4, e5, R int32
	var e6, e7, e8, e9, S, fa, fb, fc, T, fd, fe, ff, fg, U, fh, fi int32
	var fj, V, fk, fl, fm, fn, W, fo, fp, fq, X, fr, fs, ft, fu, Y int32
	var fv, fw, fx, Z, fy, fz, fA, fB, aa, fC, fD, fE, ab, fF, fG, fH int32
	var fI, ac, fJ, fK, fL, ad, fM, fN, fO, fP, ae, fQ, fR, fS, af, fT int32
	var fU, fV, fW, ag, fX, fY, fZ, ah, f0, bb, f1, f2, f3, ai, f4, f5 int32
	var f6, aj, f7, bc, f8, f9, ga, ak, gb, gc, gd, al, ge, bd, gf, gg int32
	var gh, am, gi, gj, gk, an, gl, gm, gn, gp, ao, gq, gr, gs, ap, gt int32
	var be, gu, gv, gw, aA, gx, gy, gz, aQ, gA, gB, gC, d, e, f, gD int32
	var gE, gF, gG, gH, gI, aR, gJ, gK, gL int32
	aq = 0
	bf = m.G1
	if bf == 2 {
		goto e
	}
	aC = aq
	h = aq
	aS = aq
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	c = aq
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	g = aS
j:
	bw = m.G1
	aU = 0
	if base.B2i32(bw == aU)|base.B2i32(c == aU) != 0 {
		goto k
	}
	ar = aC
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
n:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(c == 1) != 0 {
		goto o
	}
	as = ar
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(c == 2) != 0 {
		goto s
	}
	aD = as
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	at = aD
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	i = at
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	au = h
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 4) != 0 {
		goto A
	}
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	av = i
	j = au
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 5) != 0 {
		goto E
	}
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	k = av
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 6) != 0 {
		goto I
	}
	l = j
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(c == 7) != 0 {
		goto K
	}
L:
	cr = m.G1
	if cr == 0 {
		goto M
	}
	n = k
N:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 8) != 0 {
		goto O
	}
	o = l
P:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 9) != 0 {
		goto Q
	}
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	p = n
T:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(c == 10) != 0 {
		goto U
	}
	q = o
V:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 11) != 0 {
		goto W
	}
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	r = p
Z:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(c == 12) != 0 {
		goto aa
	}
	s = q
ab:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 13) != 0 {
		goto ac
	}
ad:
	cM = m.G1
	if cM == 0 {
		goto ae
	}
	t = r
af:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(c == 14) != 0 {
		goto ag
	}
	u = s
ah:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 15) != 0 {
		goto ai
	}
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	v = t
al:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(c == 16) != 0 {
		goto am
	}
	w = u
an:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 17) != 0 {
		goto ao
	}
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	x = v
ar:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(c == 18) != 0 {
		goto as
	}
	y = w
at:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 19) != 0 {
		goto au
	}
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	z = x
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(c == 20) != 0 {
		goto ay
	}
	A = y
az:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 21) != 0 {
		goto aA
	}
aB:
	de = m.G1
	if de == 0 {
		goto aC
	}
	B = z
aD:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(c == 22) != 0 {
		goto aE
	}
	C = A
aF:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 23) != 0 {
		goto aG
	}
aH:
	dl = m.G1
	if dl == 0 {
		goto aI
	}
	D = B
aJ:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(c == 24) != 0 {
		goto aK
	}
	E = C
aL:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 25) != 0 {
		goto aM
	}
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	F = D
aP:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(c == 26) != 0 {
		goto aQ
	}
	aw = E
aR:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 27) != 0 {
		goto aS
	}
aT:
	dz = m.G1
	if dz == 0 {
		goto aU
	}
	ax = F
	ay = aw
aV:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(c == 28) != 0 {
		goto aW
	}
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
	az = ax
	G = ay
aZ:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(c == 29) != 0 {
		goto a0
	}
a1:
	ez = m.G1
	if ez == 0 {
		goto a2
	}
	H = az
a3:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(c == 30) != 0 {
		goto a4
	}
	I = G
a5:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(c == 31) != 0 {
		goto a6
	}
a7:
	eG = m.G1
	if eG == 0 {
		goto a8
	}
	J = H
a9:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(c == 32) != 0 {
		goto ba
	}
	K = I
bb:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(c == 33) != 0 {
		goto bc
	}
bd:
	eN = m.G1
	if eN == 0 {
		goto be
	}
	L = J
bf:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 34) != 0 {
		goto bg
	}
	N = K
bh:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 35) != 0 {
		goto bi
	}
bj:
	eU = m.G1
	if eU == 0 {
		goto bk
	}
	O = L
bl:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(c == 36) != 0 {
		goto bm
	}
	P = N
bn:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 37) != 0 {
		goto bo
	}
bp:
	e1 = m.G1
	if e1 == 0 {
		goto bq
	}
	Q = O
br:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(c == 38) != 0 {
		goto bs
	}
	R = P
bt:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(c == 39) != 0 {
		goto bu
	}
bv:
	e8 = m.G1
	if e8 == 0 {
		goto bw
	}
	S = Q
bx:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 40) != 0 {
		goto by
	}
	T = R
bz:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 41) != 0 {
		goto bA
	}
bB:
	ff = m.G1
	if ff == 0 {
		goto bC
	}
	U = S
bD:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(c == 42) != 0 {
		goto bE
	}
	V = T
bF:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 43) != 0 {
		goto bG
	}
bH:
	fm = m.G1
	if fm == 0 {
		goto bI
	}
	W = U
bJ:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(c == 44) != 0 {
		goto bK
	}
	X = V
bL:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 45) != 0 {
		goto bM
	}
bN:
	ft = m.G1
	if ft == 0 {
		goto bO
	}
	Y = W
bP:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 46) != 0 {
		goto bQ
	}
	Z = X
bR:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 47) != 0 {
		goto bS
	}
bT:
	fA = m.G1
	if fA == 0 {
		goto bU
	}
	aa = Y
bV:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 48) != 0 {
		goto bW
	}
	ab = Z
bX:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 49) != 0 {
		goto bY
	}
bZ:
	fH = m.G1
	if fH == 0 {
		goto b0
	}
	ac = aa
b1:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(c == 50) != 0 {
		goto b2
	}
	ad = ab
b3:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 51) != 0 {
		goto b4
	}
b5:
	fO = m.G1
	if fO == 0 {
		goto b6
	}
	ae = ac
b7:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 52) != 0 {
		goto b8
	}
	af = ad
b9:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 53) != 0 {
		goto ca
	}
cb:
	fV = m.G1
	if fV == 0 {
		goto cc
	}
	ag = ae
cd:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 54) != 0 {
		goto ce
	}
	ah = af
cf:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(c == 55) != 0 {
		goto cg
	}
ch:
	f2 = m.G1
	if f2 == 0 {
		goto ci
	}
	ai = ag
cj:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 56) != 0 {
		goto ck
	}
	aj = ah
cl:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 57) != 0 {
		goto cm
	}
cn:
	f9 = m.G1
	if f9 == 0 {
		goto co
	}
	ak = ai
cp:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 58) != 0 {
		goto cq
	}
	al = aj
cr:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 59) != 0 {
		goto cs
	}
ct:
	gg = m.G1
	if gg == 0 {
		goto cu
	}
	am = ak
cv:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(c == 60) != 0 {
		goto cw
	}
	an = al
cx:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(c == 61) != 0 {
		goto cy
	}
cz:
	gn = m.G1
	if gn == 0 {
		goto cA
	}
	ao = am
cB:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 62) != 0 {
		goto cC
	}
	ap = an
cD:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 63) != 0 {
		goto cE
	}
cF:
	gv = m.G1
	if gv == 0 {
		goto cG
	}
	aA = ao
cH:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(c == 64) != 0 {
		goto cI
	}
	aQ = ap
cJ:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(c == 65) != 0 {
		goto cK
	}
cL:
	gC = m.G1
	if gC == 0 {
		goto cM
	}
cN:
	m.StepsLeft = b
	return
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(aB)))
	bl = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = bk
	h = bm
	aS = bl
	goto f
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = f
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = d
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = g
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 12
	m.StepsLeft = b
	return
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	c = bt
	goto h
i:
	bv = m.G0
	aT = bv - 16
	m.G0 = aT
	g = aT
	goto j
k:
	m.StepsLeft = b - 1
	bx = Fn9884(m, 25234366, 5)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		d = aC
		e = h
		f = 0
		goto a
	}
	ar = bx
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[74])) = ar
	goto n
o:
	m.StepsLeft = b - 1
	bB = Fn9884(m, 25282892, 3)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bC = m.G1
	if bC == aV {
		d = ar
		e = h
		f = aV
		goto a
	}
	as = bB
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[75])) = as
	goto r
s:
	m.StepsLeft = b - 1
	bF = Fn9884(m, 25240194, 4)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		d = as
		e = h
		f = 2
		goto a
	}
	aD = bF
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[76])) = aD
	*(*int32)(unsafe.Add(a, uint32(g))) = 25234366
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25282892
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
	at = bI
	goto v
w:
	m.StepsLeft = b - 1
	bK = Fn9814(m, 25274233, at, 4052, g)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		d = at
		e = h
		f = 3
		goto a
	}
	i = bK
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	bN = *(*int32)(unsafe.Add(a, _consts[78]))
	au = bN
	goto z
A:
	bP = m.G1
	if bP == 2 {
		goto cO
	}
	aE = i
	aF = au
cP:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto cQ
	}
	aX = 0
cR:
	if base.B2i32(bW == 0)|base.B2i32(aX == 0) != 0 {
		goto cS
	}
b:
	ce = m.G1
	if ce == 1 {
		d = i
		e = au
		f = 4
		goto a
	}
	goto B
cO:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	bV = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aE = bU
	aF = bV
	goto cP
cT:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aY
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aE
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aF
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	goto b
cQ:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aX = b3
	goto cR
cS:
	aY = 0
	m.StepsLeft = b - 1
	Fn4342(m, aE, aF, aY)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto cT
	}
	goto b
C:
	cg = *(*int32)(unsafe.Add(a, _consts[20]))
	ch = *(*int32)(unsafe.Add(a, _consts[77]))
	av = ch
	j = cg
	goto D
E:
	m.StepsLeft = b - 1
	Fn7188(m, av, j, 4053, 4054)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		d = av
		e = j
		f = 5
		goto a
	}
	goto F
G:
	cl = *(*int32)(unsafe.Add(a, _consts[77]))
	k = cl
	goto H
I:
	m.StepsLeft = b - 1
	cn = Fn9884(m, 25254808, 10)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		d = k
		e = j
		f = 6
		goto a
	}
	l = cn
	goto J
K:
	m.StepsLeft = b - 1
	Fn4381(m, k, l, 4055, -1)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		d = k
		e = l
		f = 7
		goto a
	}
	goto L
M:
	cs = *(*int32)(unsafe.Add(a, _consts[77]))
	n = cs
	goto N
O:
	m.StepsLeft = b - 1
	cu = Fn9884(m, 25168202, 15)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		d = n
		e = l
		f = 8
		goto a
	}
	o = cu
	goto P
Q:
	a0 = 1
	m.StepsLeft = b - 1
	Fn4381(m, n, o, 4056, a0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == a0 {
		d = n
		e = o
		f = 9
		goto a
	}
	goto R
S:
	cz = *(*int32)(unsafe.Add(a, _consts[77]))
	p = cz
	goto T
U:
	m.StepsLeft = b - 1
	cB = Fn9884(m, 25332528, 2)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		d = p
		e = o
		f = 10
		goto a
	}
	q = cB
	goto V
W:
	a1 = 1
	m.StepsLeft = b - 1
	Fn4381(m, p, q, 4057, a1)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == a1 {
		d = p
		e = q
		f = 11
		goto a
	}
	goto X
Y:
	cG = *(*int32)(unsafe.Add(a, _consts[77]))
	r = cG
	goto Z
aa:
	m.StepsLeft = b - 1
	cI = Fn9884(m, 25332433, 3)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		d = r
		e = q
		f = 12
		goto a
	}
	s = cI
	goto ab
ac:
	a2 = 1
	m.StepsLeft = b - 1
	Fn4381(m, r, s, 4058, a2)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == a2 {
		d = r
		e = s
		f = 13
		goto a
	}
	goto ad
ae:
	cN = *(*int32)(unsafe.Add(a, _consts[77]))
	t = cN
	goto af
ag:
	m.StepsLeft = b - 1
	cP = Fn9884(m, 25328854, 4)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		d = t
		e = s
		f = 14
		goto a
	}
	u = cP
	goto ah
ai:
	a3 = 1
	m.StepsLeft = b - 1
	Fn4381(m, t, u, 4059, a3)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == a3 {
		d = t
		e = u
		f = 15
		goto a
	}
	goto aj
ak:
	cU = *(*int32)(unsafe.Add(a, _consts[77]))
	v = cU
	goto al
am:
	m.StepsLeft = b - 1
	cW = Fn9884(m, 25247092, 4)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		d = v
		e = u
		f = 16
		goto a
	}
	w = cW
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4381(m, v, w, 4060, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		d = v
		e = w
		f = 17
		goto a
	}
	goto ap
aq:
	c1 = *(*int32)(unsafe.Add(a, _consts[77]))
	x = c1
	goto ar
as:
	m.StepsLeft = b - 1
	c3 = Fn9884(m, 25247734, 4)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		d = x
		e = w
		f = 18
		goto a
	}
	y = c3
	goto at
au:
	m.StepsLeft = b - 1
	Fn4381(m, x, y, 4061, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = x
		e = y
		f = 19
		goto a
	}
	goto av
aw:
	c8 = *(*int32)(unsafe.Add(a, _consts[77]))
	z = c8
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn9884(m, 25222779, 4)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		d = z
		e = y
		f = 20
		goto a
	}
	A = da
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4381(m, z, A, 4062, -1)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		d = z
		e = A
		f = 21
		goto a
	}
	goto aB
aC:
	df = *(*int32)(unsafe.Add(a, _consts[77]))
	B = df
	goto aD
aE:
	a4 = 1
	m.StepsLeft = b - 1
	dh = Fn9884(m, 25370587, a4)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a4 {
		d = B
		e = A
		f = 22
		goto a
	}
	C = dh
	goto aF
aG:
	a5 = 1
	m.StepsLeft = b - 1
	Fn4381(m, B, C, 4063, a5)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == a5 {
		d = B
		e = C
		f = 23
		goto a
	}
	goto aH
aI:
	dm = *(*int32)(unsafe.Add(a, _consts[77]))
	D = dm
	goto aJ
aK:
	m.StepsLeft = b - 1
	do = Fn9884(m, 25247705, 12)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		d = D
		e = C
		f = 24
		goto a
	}
	E = do
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4381(m, D, E, 4064, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		d = D
		e = E
		f = 25
		goto a
	}
	goto aN
aO:
	dt = *(*int32)(unsafe.Add(a, _consts[77]))
	F = dt
	goto aP
aQ:
	m.StepsLeft = b - 1
	dv = Fn9884(m, 25247551, 7)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		d = F
		e = E
		f = 26
		goto a
	}
	aw = dv
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4381(m, F, aw, 4065, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = F
		e = aw
		f = 27
		goto a
	}
	goto aT
aU:
	dA = *(*int32)(unsafe.Add(a, _consts[74]))
	dB = *(*int32)(unsafe.Add(a, _consts[77]))
	ax = dB
	ay = dA
	goto aV
aW:
	a6 = 0
	dD = m.G1
	if dD == 2 {
		goto cU
	}
	aH = ax
	aI = ay
	aJ = a6
cV:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto cW
	}
	a7 = a6
cX:
	if base.B2i32(dL == 0)|base.B2i32(a7 == 0) != 0 {
		goto cY
	}
c:
	d3 = m.G1
	if d3 == 1 {
		d = ax
		e = ay
		f = 28
		goto a
	}
	goto aX
cU:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = dI
	aI = dJ
	aJ = dK
	goto cV
cZ:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 12
	goto c
cW:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a7 = dS
	goto cX
cY:
	a8 = 1
	m.StepsLeft = b - 1
	Fn10857(m, aH, aI, 3, aJ, a8)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == a8 {
		goto cZ
	}
	goto c
aY:
	d5 = *(*int32)(unsafe.Add(a, _consts[75]))
	d6 = *(*int32)(unsafe.Add(a, _consts[77]))
	az = d6
	G = d5
	goto aZ
a0:
	d8 = m.G1
	if d8 == 2 {
		goto c0
	}
	aM = az
	aN = G
	aO = 1
c1:
	eg = m.G1
	eh = m.G1
	if eh == 2 {
		goto c2
	}
	a9 = 0
c3:
	if base.B2i32(eg == 0)|base.B2i32(a9 == 0) != 0 {
		goto c4
	}
d:
	ey = m.G1
	if ey == 1 {
		d = az
		e = G
		f = 29
		goto a
	}
	goto a1
c0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	ee = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = ed
	aN = ee
	aO = ef
	goto c1
c5:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	goto d
c2:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	a9 = en
	goto c3
c4:
	ba = 1
	m.StepsLeft = b - 1
	Fn10857(m, aM, aN, 3, aO, ba)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == ba {
		goto c5
	}
	goto d
a2:
	eA = *(*int32)(unsafe.Add(a, _consts[77]))
	H = eA
	goto a3
a4:
	m.StepsLeft = b - 1
	eC = Fn9884(m, 25174787, 5)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		d = H
		e = G
		f = 30
		goto a
	}
	I = eC
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4381(m, H, I, 4066, -1)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		d = H
		e = I
		f = 31
		goto a
	}
	goto a7
a8:
	eH = *(*int32)(unsafe.Add(a, _consts[77]))
	J = eH
	goto a9
ba:
	m.StepsLeft = b - 1
	eJ = Fn9884(m, 25176066, 4)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		d = J
		e = I
		f = 32
		goto a
	}
	K = eJ
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4381(m, J, K, 4067, -1)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		d = J
		e = K
		f = 33
		goto a
	}
	goto bd
be:
	eO = *(*int32)(unsafe.Add(a, _consts[77]))
	L = eO
	goto bf
bg:
	m.StepsLeft = b - 1
	eQ = Fn9884(m, 25234169, 3)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		d = L
		e = K
		f = 34
		goto a
	}
	N = eQ
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4381(m, L, N, 4068, -1)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		d = L
		e = N
		f = 35
		goto a
	}
	goto bj
bk:
	eV = *(*int32)(unsafe.Add(a, _consts[77]))
	O = eV
	goto bl
bm:
	m.StepsLeft = b - 1
	eX = Fn9884(m, 25171626, 3)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		d = O
		e = N
		f = 36
		goto a
	}
	P = eX
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4381(m, O, P, 4069, -1)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = O
		e = P
		f = 37
		goto a
	}
	goto bp
bq:
	e2 = *(*int32)(unsafe.Add(a, _consts[77]))
	Q = e2
	goto br
bs:
	m.StepsLeft = b - 1
	e4 = Fn9884(m, 25171613, 6)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		d = Q
		e = P
		f = 38
		goto a
	}
	R = e4
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4381(m, Q, R, 4070, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		d = Q
		e = R
		f = 39
		goto a
	}
	goto bv
bw:
	e9 = *(*int32)(unsafe.Add(a, _consts[77]))
	S = e9
	goto bx
by:
	m.StepsLeft = b - 1
	fb = Fn9884(m, 25254259, 4)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		d = S
		e = R
		f = 40
		goto a
	}
	T = fb
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4381(m, S, T, 4071, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		d = S
		e = T
		f = 41
		goto a
	}
	goto bB
bC:
	fg = *(*int32)(unsafe.Add(a, _consts[77]))
	U = fg
	goto bD
bE:
	m.StepsLeft = b - 1
	fi = Fn9884(m, 25300500, 4)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		d = U
		e = T
		f = 42
		goto a
	}
	V = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4381(m, U, V, 4072, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		d = U
		e = V
		f = 43
		goto a
	}
	goto bH
bI:
	fn = *(*int32)(unsafe.Add(a, _consts[77]))
	W = fn
	goto bJ
bK:
	m.StepsLeft = b - 1
	fp = Fn9884(m, 25184478, 6)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		d = W
		e = V
		f = 44
		goto a
	}
	X = fp
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4381(m, W, X, 4073, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		d = W
		e = X
		f = 45
		goto a
	}
	goto bN
bO:
	fu = *(*int32)(unsafe.Add(a, _consts[77]))
	Y = fu
	goto bP
bQ:
	m.StepsLeft = b - 1
	fw = Fn9884(m, 25198733, 7)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		d = Y
		e = X
		f = 46
		goto a
	}
	Z = fw
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4381(m, Y, Z, 4072, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = Y
		e = Z
		f = 47
		goto a
	}
	goto bT
bU:
	fB = *(*int32)(unsafe.Add(a, _consts[77]))
	aa = fB
	goto bV
bW:
	m.StepsLeft = b - 1
	fD = Fn9884(m, 25200053, 4)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		d = aa
		e = Z
		f = 48
		goto a
	}
	ab = fD
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn4381(m, aa, ab, 4074, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		d = aa
		e = ab
		f = 49
		goto a
	}
	goto bZ
b0:
	fI = *(*int32)(unsafe.Add(a, _consts[77]))
	ac = fI
	goto b1
b2:
	m.StepsLeft = b - 1
	fK = Fn9884(m, 25186170, 7)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = ac
		e = ab
		f = 50
		goto a
	}
	ad = fK
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4381(m, ac, ad, 4075, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		d = ac
		e = ad
		f = 51
		goto a
	}
	goto b5
b6:
	fP = *(*int32)(unsafe.Add(a, _consts[77]))
	ae = fP
	goto b7
b8:
	m.StepsLeft = b - 1
	fR = Fn9884(m, 25329746, 12)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = ae
		e = ad
		f = 52
		goto a
	}
	af = fR
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4381(m, ae, af, 4076, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		d = ae
		e = af
		f = 53
		goto a
	}
	goto cb
cc:
	fW = *(*int32)(unsafe.Add(a, _consts[77]))
	ag = fW
	goto cd
ce:
	m.StepsLeft = b - 1
	fY = Fn9884(m, 25328599, 7)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		d = ag
		e = af
		f = 54
		goto a
	}
	ah = fY
	goto cf
cg:
	bb = 1
	m.StepsLeft = b - 1
	Fn4381(m, ag, ah, 4077, bb)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == bb {
		d = ag
		e = ah
		f = 55
		goto a
	}
	goto ch
ci:
	f3 = *(*int32)(unsafe.Add(a, _consts[77]))
	ai = f3
	goto cj
ck:
	m.StepsLeft = b - 1
	f5 = Fn9884(m, 25329687, 8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		d = ai
		e = ah
		f = 56
		goto a
	}
	aj = f5
	goto cl
cm:
	bc = 1
	m.StepsLeft = b - 1
	Fn4381(m, ai, aj, 4077, bc)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == bc {
		d = ai
		e = aj
		f = 57
		goto a
	}
	goto cn
co:
	ga = *(*int32)(unsafe.Add(a, _consts[77]))
	ak = ga
	goto cp
cq:
	m.StepsLeft = b - 1
	gc = Fn9884(m, 25328564, 6)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		d = ak
		e = aj
		f = 58
		goto a
	}
	al = gc
	goto cr
cs:
	bd = 1
	m.StepsLeft = b - 1
	Fn4381(m, ak, al, 4078, bd)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == bd {
		d = ak
		e = al
		f = 59
		goto a
	}
	goto ct
cu:
	gh = *(*int32)(unsafe.Add(a, _consts[77]))
	am = gh
	goto cv
cw:
	m.StepsLeft = b - 1
	gj = Fn9884(m, 25177624, 5)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		d = am
		e = al
		f = 60
		goto a
	}
	an = gj
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4381(m, am, an, 4079, -1)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		d = am
		e = an
		f = 61
		goto a
	}
	goto cz
cA:
	gp = *(*int32)(unsafe.Add(a, _consts[77]))
	ao = gp
	goto cB
cC:
	m.StepsLeft = b - 1
	gr = Fn9884(m, 25328648, 8)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		d = ao
		e = an
		f = 62
		goto a
	}
	ap = gr
	goto cD
cE:
	be = 1
	m.StepsLeft = b - 1
	Fn4381(m, ao, ap, 4080, be)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == be {
		d = ao
		e = ap
		f = 63
		goto a
	}
	goto cF
cG:
	gw = *(*int32)(unsafe.Add(a, _consts[77]))
	aA = gw
	goto cH
cI:
	m.StepsLeft = b - 1
	gy = Fn9884(m, 25222599, 5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		d = aA
		e = ap
		f = 64
		goto a
	}
	aQ = gy
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn4381(m, aA, aQ, 4081, -1)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		d = aA
		e = aQ
		f = 65
		goto a
	}
	goto cL
cM:
	m.G0 = g + 16
	goto cN
}
func Fn8586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, hB, hC, hD, hE, hF, U, hG, hH, hI, hJ, hK, hL, hM, cm, n int32
	var t, B, ec, ed, ee, hN, hO, hP, hQ, hR, hS, hT, d, hU, hV, ef int32
	var eg, a2, a3, I, hW, eh, ei, hX, cn, co, hY, ej, ek, hZ, h0, h1 int32
	var h2, h3, el, h4, h5, cp, cq, h6, h7, h8, h9, ia, ib, ic, id, em int32
	var ie, ig, ih, ii, ij, ik, il, im, en, in, io, ip, iq, ir, e, ar int32
	var is, it, as, eo, iu, y, a4, iv, V, iw, cr, ix, ep, iy, iz, cs int32
	var eq, a5, iA, er, es, ct, at, iB, a6, iC, iD, iE, iF, iG, au, iH int32
	var iI, iJ, iK, iL, ah, a7, et, eu, ev, iM, iN, iO, iP, iQ, iR, iS int32
	var cu, iT, iU, W, ew, av, a8, a9, iV, ex, iW, iX, aw, iY, cv, iZ int32
	var cw, ba, i0, i1, ey, bb, ez, i2, cx, i3, i4, cy, i5, eA, eB, eC int32
	var i6, eD, eE, eF, i7, i8, i9, ja, jb, jc, ax, jd, je, jf, eG, eH int32
	var jg, bc, jh, cz, bd, ji, eI, ay, az, jj, eJ, jk, eK, eL, E, w int32
	var q, jl, be, jm, eM, eN, jn, ai, eO, jo, v, bf, jp, P, jq, cA int32
	var eP, eQ, eR, jr, bg, js, bh, jt, eS, eT, cB, aA, ju, bi, jv, jw int32
	var jx, jy, jz, aB, jA, jB, jC, jD, jE, aj, bj, eU, eV, eW, jF, jG int32
	var jH, jI, jJ, jK, jL, cC, jM, jN, X, eX, aC, bk, bl, jO, eY, jP int32
	var jQ, aD, jR, cD, jS, cE, bm, jT, jU, eZ, bn, e0, jV, cF, jW, jX int32
	var cG, jY, e1, e2, e3, jZ, e4, e5, e6, j0, j1, j2, j3, j4, j5, aE int32
	var j6, j7, j8, e7, j9, aF, ka, cH, cI, kb, cJ, e8, bo, bp, kc, e9 int32
	var kd, fa, fb, F, c, s, ke, bq, kf, br, kg, fc, fd, kh, ki, J int32
	var kj, kk, kl, km, cK, kn, bs, ko, kp, kq, ak, kr, ks, aG, G, kt int32
	var cL, ku, kv, kw, kx, ky, bt, kz, kA, kB, kC, cM, bu, fe, ff, kD int32
	var kE, kF, kG, kH, kI, kJ, fg, kK, kL, cN, fh, cO, cP, kM, fi, fj int32
	var kN, kO, fk, kP, kQ, kR, kS, kT, kU, kV, bv, kW, kX, kY, fl, kZ int32
	var aH, k0, fm, k1, k2, k3, al, k4, fn, cQ, k5, k6, k7, k8, k9, cR int32
	var la, lb, lc, Y, fo, fp, ld, le, lf, lg, lh, li, lj, cS, lk, ll int32
	var fq, cT, bw, lm, ln, bx, lo, fr, lp, lq, cU, lr, ls, by, lt, fs int32
	var lu, lv, cV, lw, ft, fu, fv, fw, lx, ly, lz, lA, lB, lC, cW, lD int32
	var lE, lF, lG, lH, lI, fx, fy, fz, Q, f, C, lJ, cX, lK, bz, lL int32
	var fA, lM, lN, am, H, lO, lP, lQ, lR, cY, lS, cZ, lT, lU, lV, an int32
	var lW, lX, bA, K, lY, c0, c1, lZ, c2, l4, l5, l6, l7, l8, bB, l9 int32
	var ma, mb, mc, c3, bC, fB, fC, md, me, mf, mg, mh, mi, mj, fD, mk int32
	var ml, c4, fE, c5, c6, mm, fF, fG, mn, mo, fH, mp, mq, mr, ms, mt int32
	var mu, mv, bD, mw, mx, my, fI, mz, c7, mA, fJ, fK, c8, mB, mC, mD int32
	var aI, mE, fL, c9, mF, mG, mH, mI, mJ, da, mK, mL, mM, Z, fM, fN int32
	var mN, mO, mP, mQ, mR, mS, mT, db, mU, mV, fO, dc, bE, mW, mX, bF int32
	var mY, fP, mZ, m0, dd, m1, m2, bG, m3, fQ, m4, m5, de, m6, fR, fS int32
	var fT, fU, m7, m8, m9, na, nb, nc, df, nd, ne, nf, ng, fV, nh, fW int32
	var o, L, p, ni, bH, nj, fX, fY, nk, fZ, nl, dg, nm, aJ, nn, dh int32
	var no, bI, np, bJ, nq, f0, f1, di, dj, nr, bK, ns, nt, nu, nv, nw int32
	var aK, nx, ny, nz, nA, nB, ao, bL, f2, f3, f4, nC, nD, nE, nF, nG int32
	var nH, nI, dk, nJ, nK, aa, f5, aL, bM, bN, nL, f6, nM, nN, aM, nO int32
	var dl, nP, dm, bO, nQ, nR, f7, bP, f8, nS, dn, nT, nU, do, nV, f9 int32
	var ga, gb, nW, gc, gd, ge, nX, nY, nZ, n0, n1, n2, aN, n3, n4, n5 int32
	var gf, n6, bQ, n7, n8, gg, n9, gh, oa, gi, ob, gj, N, oc, gk, gl int32
	var ab, od, gm, oe, gn, gp, gq, dp, aO, of, gr, og, oh, oi, bR, oj int32
	var gs, dq, ok, ol, om, on, oo, dr, op, oq, or, ac, gt, gu, os, ot int32
	var ou, ov, ow, ox, oy, ds, oz, oA, gv, dt, bS, oB, oC, bT, oD, gw int32
	var oE, oF, du, oG, oH, bU, oI, gx, oJ, oK, dv, oL, gy, gz, gA, gB int32
	var oM, oN, oO, oP, oQ, oR, dw, oS, oT, oU, oV, oW, bV, oX, oY, oZ int32
	var dx, o0, z, dy, O, o1, o2, bW, o3, o4, o5, aP, o6, gC, o7, bX int32
	var o8, o9, pa, bY, pb, gD, gE, dz, bZ, pc, gF, pd, pe, pf, pg, ph int32
	var pi, pj, R, pk, pl, pm, pn, po, pp, pq, gG, pr, gH, ps, pt, pu int32
	var gI, pv, pw, gJ, gK, px, py, pz, pA, pB, pC, gL, pD, pE, pF, pG int32
	var pH, gM, pI, gN, dA, r, pJ, pK, b0, pL, pM, pN, aQ, pO, gO, pP int32
	var b1, pQ, pR, pS, b2, pT, dB, b3, dC, pU, gP, pV, pW, pX, pY, pZ int32
	var p0, p1, S, p2, p3, p4, p5, p6, p7, p8, gQ, p9, gR, qa, qb, qc int32
	var gS, qd, qe, gT, gU, qf, qg, qh, qi, qj, qk, gV, ql, qm, qn, qo int32
	var qp, gW, qq, gX, u, dD, qr, qs, b4, qt, qu, qv, b5, qw, qx, qy int32
	var b6, qz, qA, qB, b7, qC, qD, qE, gY, gZ, qF, g0, qG, g1, g2, g3 int32
	var ap, b8, dE, qH, qI, qJ, b9, qK, qL, aR, qM, g4, qN, g5, dF, qO int32
	var qP, qQ, qR, qS, dG, qT, qU, qV, ad, g6, g7, qW, qX, qY, qZ, q0 int32
	var q1, q2, dH, q3, q4, g8, dI, ca, q5, q6, cb, q7, g9, q8, q9, dJ int32
	var ra, rb, cc, rc, ha, rd, re, dK, rf, hb, hc, hd, he, rg, rh, ri int32
	var rj, rk, rl, dL, rm, rn, ro, rp, rq, hf, cd, rr, dM, rs, rt, ru int32
	var rv, rw, dN, rx, ry, rz, D, aS, hg, rA, rB, rC, rD, rE, rF, rG int32
	var dO, rH, rI, hh, dP, aT, rJ, hi, rK, rL, rM, hj, rN, rO, dQ, rP int32
	var aq, rQ, rR, dR, rS, rT, hk, dS, rU, hl, hm, rV, rW, rX, rY, rZ int32
	var r0, dT, r1, r2, r3, hn, r4, dU, r5, aU, aV, dV, aW, r6, ce, r7 int32
	var r8, r9, dW, sa, T, x, aX, ae, sb, cf, sc, sd, se, cg, sf, ho int32
	var dX, sg, ch, hp, dY, sh, si, sj, hq, aY, ci, aZ, a0, sk, sl, sm int32
	var dZ, sn, d0, d1, d2, d3, so, d4, sp, hr, d5, sq, sr, ss, st, su int32
	var d6, sv, sw, sx, af, hs, ht, sy, sz, sA, sB, sC, sD, sE, d7, sF int32
	var sG, hu, d8, cj, sH, sI, ck, sJ, hv, sK, sL, d9, sM, sN, cl, sO int32
	var hw, sP, sQ, ea, sR, hx, hy, hz, hA, sS, sT, sU, sV, sW, sX, eb int32
	var sY, sZ, s0, s1, A, s2, g, h, i, j, k, l, s3, s4, s5, s6 int32
	var s7, s8, ag, s9, ta, tb int32
	var tc, td float64
	a1 = 0
	hB = m.G1
	if hB == 2 {
		goto ap
	}
	cm = l0
	n = l1
	t = l2
	B = l3
	ec = a1
	ed = a1
	ee = a1
aq:
	hN = m.G1
	if hN == 2 {
		goto ar
	}
	d = a1
as:
	hU = m.G1
	if hU == 0 {
		goto at
	}
	a2 = ec
	a3 = ed
	I = ee
au:
	hW = m.G1
	if hW == 0 {
		goto av
	}
	cn = cm
	co = a3
aw:
	hY = m.G1
	ej = 0
	if base.B2i32(hY == ej)|base.B2i32(d == ej) != 0 {
		goto ax
	}
ay:
	ir = m.G1
	if ir == 0 {
		goto az
	}
	e = cn
	ar = co
aA:
	is = m.G1
	if is == 0 {
		goto aB
	}
	y = a2
	a4 = ar
aC:
	iv = m.G1
	if iv == 0 {
		goto aD
	}
	at = a4
aE:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 1) != 0 {
		goto aF
	}
	bc = y
aG:
	jh = m.G1
	if jh == 0 {
		goto aH
	}
	cz = bc
	bd = at
aI:
	ji = m.G1
	if ji == 0 {
		goto aJ
	}
	ay = cz
	az = bd
i:
	jj = m.G1
	if jj != 0 {
		goto aK
	}
	eJ = n + 12
	jk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = eJ
	eL = jk
aL:
	E = eK
	w = az
	q = eL
c:
	jl = m.G1
	if jl != 0 {
		goto aM
	}
	be = base.B2i32(t == 0)
aN:
	jm = m.G1
	if jm == 0 {
		goto aO
	}
	v = be
	bf = w
aP:
	jp = m.G1
	if jp == 0 {
		goto aQ
	}
	aA = bf
aR:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 2) != 0 {
		goto aS
	}
	aF = v
aT:
	ka = m.G1
	if ka == 0 {
		goto aU
	}
	cH = aF
	cI = aA
aV:
	kb = m.G1
	if kb == 0 {
		goto aW
	}
	e8 = cH
aX:
	bo = e8
	bp = cI
n:
	kc = m.G1
	if kc == 0 {
		goto aY
	}
	fa = bo
	fb = t
aZ:
	F = fa
	c = fb
	s = bp
d:
	ke = m.G1
	if ke != 0 {
		goto a0
	}
	bq = q & 1
a1:
	kf = m.G1
	if kf == 0 {
		goto a2
	}
	br = bq
a3:
	kg = m.G1
	if kg == 0 {
		goto a4
	}
	J = br
a5:
	kj = m.G1
	if kj == 0 {
		goto a6
	}
a7:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 3) != 0 {
		goto a8
	}
	cK = q
a9:
	kn = m.G1
	if kn == 0 {
		Q = J
		f = cK
		C = s
		goto g
	}
	bs = cK
ba:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(d == 4) != 0 {
		goto bb
	}
	ak = bs
bc:
	kr = m.G1
	if kr == 0 {
		goto bd
	}
	aG = J
	G = ak
o:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(d == 5) != 0 {
		goto be
	}
	aH = aG
bf:
	k0 = m.G1
	if aH != 0 {
		goto bg
	}
	fm = 1
bh:
	if fm == 0 {
		Q = aH
		f = G
		C = s
		goto g
	}
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(d == 6) != 0 {
		goto bi
	}
	al = aH
bj:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(d == 7) != 0 {
		goto bk
	}
bl:
	lH = m.G1
	if lH == 0 {
		goto bm
	}
	fy = G
	fz = s
bn:
	Q = al
	f = fy
	C = fz
g:
	lJ = m.G1
	if lJ != 0 {
		goto bo
	}
	cX = base.B2i32(c&1 == 0)
bp:
	lK = m.G1
	if lK == 0 {
		goto bq
	}
	bz = cX
br:
	lL = m.G1
	if lL == 0 {
		goto bs
	}
	am = bz
	H = C
bt:
	lO = m.G1
	if lO == 0 {
		goto bu
	}
bv:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(d == 8) != 0 {
		goto bw
	}
	cY = am
bx:
	lS = m.G1
	if lS == 0 {
		o = cY
		L = c
		p = H
		goto e
	}
	cZ = cY
by:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(d == 9) != 0 {
		goto bz
	}
	an = cZ
bA:
	lW = m.G1
	if lW == 0 {
		goto bB
	}
	bA = an
	K = H
p:
	lY = m.G1
	if lY == 0 {
		goto bC
	}
	c1 = bA
bD:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(d == 10) != 0 {
		goto bE
	}
	c7 = c1
bF:
	mA = m.G1
	if mA == 0 {
		goto bG
	}
	c8 = c7
bH:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 11) != 0 {
		goto bI
	}
	aI = c8
bJ:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(d == 12) != 0 {
		goto bK
	}
bL:
	if aI == 2 {
		goto bM
	}
	fV = aI
bN:
	nh = m.G1
	if nh != 0 {
		goto bO
	}
	fW = fV
bP:
	o = fW
	L = c
	p = K
e:
	ni = m.G1
	if ni != 0 {
		goto bQ
	}
	bH = base.B2i32(f == 0)
bR:
	nj = m.G1
	if nj == 0 {
		goto bS
	}
	dg = bH
bT:
	nm = m.G1
	if nm == 0 {
		goto bU
	}
	dj = dg
bV:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 13) != 0 {
		goto bW
	}
	bQ = dj
bX:
	n7 = m.G1
	if n7 == 0 {
		goto bY
	}
	gg = bQ
bZ:
	n9 = m.G1
	if n9 == 0 {
		goto b0
	}
	gj = gg
b1:
	N = gj
f:
	oc = m.G1
	if oc == 0 {
		goto b2
	}
	gl = N
b3:
	ab = gl
b4:
	od = m.G1
	if od == 0 {
		goto b5
	}
	aO = o
b6:
	of = m.G1
	if B != 0 {
		goto b7
	}
	gr = 1
b8:
	if gr != 0 {
		goto b9
	}
	bV = f
ca:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(d == 16) != 0 {
		goto cb
	}
	dx = bV
cc:
	o0 = m.G1
	if o0 == 0 {
		A = dx
		goto b
	}
	z = aO
	dy = ab
	O = dx
t:
	o1 = m.G1
	if o1 == 0 {
		goto cd
	}
	bW = dy
ce:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(d == 17) != 0 {
		goto cf
	}
	aP = bW
cg:
	o6 = m.G1
	if aP != 0 {
		goto ch
	}
	gC = 1
ci:
	if gC == 0 {
		dA = aP
		r = O
		goto u
	}
	o7 = m.G1
	if o7 == 0 {
		goto cj
	}
	bX = aP
ck:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(d == 18) != 0 {
		goto cl
	}
	bY = O
cm:
	pb = m.G1
	if pb == 0 {
		goto cn
	}
	dz = bX
	bZ = bY
co:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(d == 19) != 0 {
		goto cp
	}
	gN = bZ
cq:
	dA = dz
	r = gN
u:
	pJ = m.G1
	if pJ == 0 {
		goto cr
	}
	b0 = dA
cs:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(d == 20) != 0 {
		goto ct
	}
	aQ = b0
cu:
	pO = m.G1
	if aQ != 0 {
		goto cv
	}
	gO = 1
cw:
	if gO == 0 {
		u = z
		dD = aQ
		goto v
	}
	pP = m.G1
	if pP == 0 {
		goto cx
	}
	b1 = aQ
cy:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(d == 21) != 0 {
		goto cz
	}
	b2 = z
cA:
	pT = m.G1
	if pT == 0 {
		goto cB
	}
	b3 = b2
	dC = b1
cC:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(d == 22) != 0 {
		goto cD
	}
	gX = b3
cE:
	u = gX
	dD = dC
v:
	qr = m.G1
	if qr == 0 {
		goto cF
	}
	b4 = dD
cG:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(d == 23) != 0 {
		goto cH
	}
	b5 = b4
cI:
	qw = m.G1
	if qw == 0 {
		goto cJ
	}
	b6 = b5
cK:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(d == 24) != 0 {
		goto cL
	}
	b7 = b6
cM:
	qC = m.G1
	if qC == 0 {
		goto cN
	}
	b8 = e
	dE = b7
cO:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(d == 25) != 0 {
		goto cP
	}
	b9 = dE
cQ:
	qK = m.G1
	if qK == 0 {
		goto cR
	}
	aR = b8
cS:
	qM = m.G1
	if aR != 0 {
		goto cT
	}
	g4 = 1
cU:
	if g4 != 0 {
		goto cV
	}
	cd = b9
cW:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(d == 27) != 0 {
		goto cX
	}
	dU = r
cY:
	r5 = m.G1
	if r5 == 0 {
		A = dU
		goto b
	}
	aU = aR
	aV = u
	dV = cd
	aW = dU
w:
	r6 = m.G1
	if r6 != 0 {
		goto cZ
	}
	ce = 3
c0:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(d == 28) != 0 {
		goto c1
	}
	dW = aW
c2:
	sa = m.G1
	if sa == 0 {
		aY = aU
		ci = aV
		aZ = ce
		a0 = dW
		goto x
	}
	T = aU
	x = aV
	aX = ce
	ae = dW
j:
	sb = m.G1
	if sb != 0 {
		goto c3
	}
	cf = 3
c4:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(d == 29) != 0 {
		goto c5
	}
	cg = ae
c6:
	sf = m.G1
	if sf == 0 {
		goto c7
	}
	dY = cf
c8:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(d == 30) != 0 {
		goto c9
	}
	hq = dY
da:
	aY = T
	ci = x
	aZ = hq
	a0 = cg
x:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(d == 31) != 0 {
		goto db
	}
	dZ = a0
dc:
	sn = m.G1
	if sn == 0 {
		A = dZ
		goto b
	}
	d0 = aY
	d1 = ci
	d2 = aZ
	d3 = dZ
y:
	so = m.G1
	if so != 0 {
		goto dd
	}
	d4 = 2
de:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(d == 32) != 0 {
		goto df
	}
dg:
	A = d4
b:
	s2 = m.G1
	if s2 == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 28
	hF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(U)))
	hH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(U)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(U)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cm = hG
	n = hM
	t = hH
	B = hI
	ec = hJ
	ed = hK
	ee = hL
	goto aq
a:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = l
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = I
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 28
	m.StepsLeft = b
	return 0
ar:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	d = hT
	goto as
at:
	hV = m.G0
	ef = hV - 16
	m.G0 = ef
	eg = 2
	a2 = eg
	a3 = base.B2i32(n == eg)
	I = ef
	goto au
av:
	if a3 == 0 {
		goto di
	}
	ei = a3
dj:
	hX = base.B2i32(B == 0)
	if B == 0 {
		A = a2
		goto b
	}
	cn = hX
	co = ei
	goto aw
di:
	eh = base.B2i32(t != 2)
	if t != 2 {
		e = cm
		ar = eh
		goto aA
	}
	ei = eh
	goto dj
ax:
	ek = 2
	hZ = m.G1
	if hZ == ek {
		goto dk
	}
	cp = ek
	cq = 25241405
dl:
	h6 = m.G1
	h7 = m.G1
	if h7 == 2 {
		goto dm
	}
	em = 0
dn:
	if base.B2i32(h6 == 0)|base.B2i32(em == 0) != 0 {
		goto do
	}
dp:
	ig = m.G1
	if ig == 0 {
		goto dq
	}
dr:
	iq = m.G1
	if iq == 1 {
		g = cn
		h = n
		i = t
		j = a2
		k = co
		l = 0
		goto a
	}
	goto ay
dk:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(el)))
	h5 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	cp = h4
	cq = h5
	goto dl
ds:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(en))) = cp
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = cq
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 8
	goto dr
dm:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	em = id
	goto dn
do:
	m.StepsLeft = b - 1
	Fn5042(m, cp, cq, 25176474)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if n == 0 {
		E = n
		w = ar
		q = n
		goto c
	}
	if n&3 != 0 {
		E = n
		w = ar
		q = n
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(n)))
	if it&31 != 14 {
		E = n
		w = ar
		q = n
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if as == 0 {
		goto z
	}
	if as&3 != 0 {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	iu = base.B2i32(eo&31 != 4)
	if eo&31 == 4 {
		E = n
		w = iu
		q = n
		goto c
	}
z:
	y = as
	a4 = as & 1
	goto aC
aD:
	if a4 != 0 {
		cr = a4
		goto A
	}
	V = y & 2
	if y == 0 {
		goto B
	}
	if V != 0 {
		goto B
	}
	iw = *(*int32)(unsafe.Add(a, uint32(y)))
	switch iw&31 - 4 {
	case 0:
		cz = y
		bd = V
		goto aI
	default:
	case 6:
		cr = V
		goto A
	case 11:
		goto dt
	}
B:
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if iz&32 != 0 {
		ct = V
		goto q
	}
	cs = 0
	eq = base.B2i32(base.B2i32(V == cs) != base.B2i32(y == cs))
	if eq == cs {
		E = n
		w = eq
		q = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	iA = *(*int32)(unsafe.Add(a, _consts[10]))
	if a5 == iA {
		ct = a5
		goto q
	}
	er = *(*int32)(unsafe.Add(a, _consts[81]))
	es = base.B2i32(er != a5)
	if er != a5 {
		ct = es
		goto q
	}
	E = n
	w = es
	q = n
	goto c
dt:
	ep = *(*int32)(unsafe.Add(a, uint32(y+12)))
	iy = base.B2i32(ep == 1)
	if ep == 1 {
		ay = iy
		az = V
		goto i
	}
	E = n
	w = V
	q = n
	goto c
A:
	ix = base.B2i32(y == 1)
	if y == 1 {
		ay = ix
		az = cr
		goto i
	}
	E = n
	w = cr
	q = n
	goto c
q:
	at = ct
	goto aE
aF:
	a6 = 0
	iC = m.G1
	if iC == 2 {
		goto du
	}
	ah = y
	a7 = 1
	et = a6
	eu = a6
	ev = a6
dv:
	iM = m.G1
	if iM == 2 {
		goto dw
	}
	cu = a6
dx:
	iT = m.G1
	if iT == 0 {
		goto dy
	}
	av = et
	a8 = eu
	a9 = ev
dz:
	iV = m.G1
	ex = 0
	if base.B2i32(iV == ex)|base.B2i32(cu == ex) != 0 {
		goto dA
	}
	aw = a8
dB:
	iY = m.G1
	if iY != 0 {
		goto dC
	}
	cv = base.B2i32(aw == 0)
dD:
	iZ = m.G1
	if iZ == 0 {
		goto dE
	}
	ez = aw
dF:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cu == 1) != 0 {
		goto dG
	}
	cy = ah
dH:
	i5 = m.G1
	if i5 != 0 {
		goto dI
	}
	if cy&-3 != 0 {
		goto dJ
	}
	eA = 0
dK:
	eB = eA
dL:
	eC = eB
dM:
	i6 = m.G1
	if i6 == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eH = 1
	jg = m.G1
	if jg == eH {
		g = e
		h = n
		i = t
		j = y
		k = at
		l = eH
		goto a
	}
	bc = eG
	goto aG
du:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 20
	iG = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(au)))
	iI = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(au)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ah = iH
	a7 = iL
	et = iI
	eu = iJ
	ev = iK
	goto dv
D:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = eF
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ah
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eE
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 20
	eG = 0
	goto C
dw:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	cu = iS
	goto dx
dy:
	iU = m.G0
	W = iU - 32
	m.G0 = W
	ew = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = ew
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 303130
	av = W
	a8 = ew
	a9 = W + 8
	goto dz
dA:
	m.StepsLeft = b - 1
	iW = Fn10771(m, a8, ah, 140, a9)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		eD = a8
		eE = a9
		eF = 0
		goto D
	}
	aw = iW
	goto dB
dC:
	cv = a9
	goto dD
dE:
	if cv != 0 {
		bb = aw
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if cw == 0 {
		bb = cw
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if i0&15 != 1 {
		bb = ba
		goto k
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	if i1 != 3633 {
		bb = ba
		goto k
	}
	if ah == a7 {
		goto dO
	}
	ey = 0
dP:
	eC = ey
	goto dM
k:
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	ez = bb
	goto dF
dO:
	ey = 6
	goto dP
dG:
	cx = 1
	m.StepsLeft = b - 1
	i3 = Fn10772(m, ah, 140, cx, av)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == cx {
		eD = ez
		eE = cv
		eF = cx
		goto D
	}
	cy = i3
	goto dH
dI:
	eB = cy
	goto dL
dJ:
	eA = 6
	goto dK
dN:
	m.G0 = av + 32
	eG = eC
	goto C
aH:
	if bc != 0 {
		ay = bc
		az = at
		goto i
	}
	E = n
	w = at
	q = n
	goto c
aJ:
	tc = *(*float64)(unsafe.Add(a, uint32(cz+12)))
	eI = base.F64_eq(tc, float64(0))
	if eI != 0 {
		ay = eI
		az = bd
		goto i
	}
	E = n
	w = bd
	q = n
	goto c
aK:
	eK = n
	eL = ay
	goto aL
aM:
	be = E
	goto aN
aO:
	if be != 0 {
		F = be
		c = t
		s = w
		goto d
	}
	eM = t & 3
	if eM != 0 {
		F = eM
		c = t
		s = w
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)))
	jn = base.B2i32(eN&31 != 14)
	if eN&31 != 14 {
		F = jn
		c = t
		s = w
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if ai == 0 {
		goto E
	}
	if ai&3 != 0 {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	jo = base.B2i32(eO&31 == 4)
	if eO&31 == 4 {
		F = ai
		c = t
		s = jo
		goto d
	}
E:
	v = ai
	bf = ai & 1
	goto aP
aQ:
	if bf != 0 {
		cA = bf
		goto F
	}
	P = v & 2
	if v == 0 {
		goto G
	}
	if P != 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	switch jq&31 - 4 {
	case 0:
		cH = v
		cI = P
		goto aV
	default:
	case 6:
		cA = P
		goto F
	case 11:
		goto dQ
	}
G:
	jr = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if jr&32 != 0 {
		cB = P
		goto H
	}
	bg = 0
	js = base.B2i32(base.B2i32(P == bg) == base.B2i32(v == bg))
	if base.B2i32(P == bg) == base.B2i32(v == bg) {
		F = v
		c = t
		s = js
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v+4)))
	jt = *(*int32)(unsafe.Add(a, _consts[10]))
	if bh == jt {
		cB = bh
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, _consts[81]))
	eT = base.B2i32(eS == bh)
	if eS == bh {
		F = v
		c = t
		s = eT
		goto d
	}
	cB = eT
H:
	aA = cB
	goto aR
dQ:
	eQ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	eR = base.B2i32(eQ == 1)
	if eQ == 1 {
		bo = eR
		bp = P
		goto n
	}
	F = eR
	c = t
	s = P
	goto d
F:
	eP = base.B2i32(v == 1)
	if v == 1 {
		bo = eP
		bp = cA
		goto n
	}
	F = eP
	c = t
	s = cA
	goto d
aS:
	bi = 0
	jv = m.G1
	if jv == 2 {
		goto dR
	}
	aj = v
	bj = 1
	eU = bi
	eV = bi
	eW = bi
dS:
	jF = m.G1
	if jF == 2 {
		goto dT
	}
	cC = bi
dU:
	jM = m.G1
	if jM == 0 {
		goto dV
	}
	aC = eU
	bk = eV
	bl = eW
dW:
	jO = m.G1
	eY = 0
	if base.B2i32(jO == eY)|base.B2i32(cC == eY) != 0 {
		goto dX
	}
	aD = bk
dY:
	jR = m.G1
	if jR != 0 {
		goto dZ
	}
	cD = base.B2i32(aD == 0)
d0:
	jS = m.G1
	if jS == 0 {
		goto d1
	}
	e0 = aD
d2:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(cC == 1) != 0 {
		goto d3
	}
	cG = aj
d4:
	jY = m.G1
	if jY != 0 {
		goto d5
	}
	if cG&-3 != 0 {
		goto d6
	}
	e1 = 0
d7:
	e2 = e1
d8:
	e3 = e2
d9:
	jZ = m.G1
	if jZ == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	j9 = m.G1
	if j9 == 1 {
		g = e
		h = v
		i = t
		j = q
		k = aA
		l = 2
		goto a
	}
	aF = e7
	goto aT
dR:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 20
	jz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(aB)))
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aj = jA
	bj = jE
	eU = jB
	eV = jC
	eW = jD
	goto dS
J:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = e6
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aj
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = e5
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 20
	e7 = 0
	goto I
dT:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	cC = jL
	goto dU
dV:
	jN = m.G0
	X = jN - 32
	m.G0 = X
	eX = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = eX
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 303130
	aC = X
	bk = eX
	bl = X + 8
	goto dW
dX:
	m.StepsLeft = b - 1
	jP = Fn10771(m, bk, aj, 140, bl)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		e4 = bk
		e5 = bl
		e6 = 0
		goto J
	}
	aD = jP
	goto dY
dZ:
	cD = bl
	goto d0
d1:
	if cD != 0 {
		bn = aD
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if cE == 0 {
		bn = cE
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if jT&15 != 1 {
		bn = bm
		goto l
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if jU != 3633 {
		bn = bm
		goto l
	}
	if aj == bj {
		goto eb
	}
	eZ = 0
ec:
	e3 = eZ
	goto d9
l:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bj
	e0 = bn
	goto d2
eb:
	eZ = 6
	goto ec
d3:
	cF = 1
	m.StepsLeft = b - 1
	jW = Fn10772(m, aj, 140, cF, aC)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == cF {
		e4 = e0
		e5 = cD
		e6 = cF
		goto J
	}
	cG = jW
	goto d4
d5:
	e2 = cG
	goto d8
d6:
	e1 = 6
	goto d7
ea:
	m.G0 = aC + 32
	e7 = e3
	goto I
aU:
	if aF != 0 {
		bo = aF
		bp = aA
		goto n
	}
	F = aF
	c = t
	s = aA
	goto d
aW:
	td = *(*float64)(unsafe.Add(a, uint32(cH+12)))
	cJ = base.F64_ne(td, float64(0))
	if cJ != 0 {
		F = cJ
		c = t
		s = cI
		goto d
	}
	e8 = cJ
	goto aX
aY:
	e9 = t + 12
	kd = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = e9
	fb = kd
	goto aZ
a0:
	bq = F
	goto a1
a2:
	if bq != 0 {
		Q = bq
		f = q
		C = s
		goto g
	}
	br = base.B2i32(q == 0)
	goto a3
a4:
	if br != 0 {
		aG = br
		G = q
		goto o
	}
	fc = q & 2
	if fc != 0 {
		aG = fc
		G = q
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	kh = base.B2i32(fd&31 == 10)
	if fd&31 == 10 {
		Q = kh
		f = q
		C = s
		goto g
	}
	ki = *(*int32)(unsafe.Add(a, uint32(q)))
	J = ki&31 - 4
	goto a5
a6:
	switch J {
	case 0:
	case 1:
		bs = q
		goto ba
	default:
		aG = J
		G = q
		goto o
	case 11:
		Q = J
		f = q
		C = s
		goto g
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	kl = Fn8577(m, q)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = e
		h = J
		i = c
		j = q
		k = s
		l = 3
		goto a
	}
	cK = kl
	goto a9
bb:
	m.StepsLeft = b - 1
	kp = Fn8587(m, bs, B)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		g = e
		h = J
		i = c
		j = bs
		k = s
		l = 4
		goto a
	}
	ak = kp
	goto bc
bd:
	if B != 0 {
		Q = J
		f = ak
		C = s
		goto g
	}
	ks = base.B2i32(ak != 2)
	if ak != 2 {
		Q = ks
		f = ak
		C = s
		goto g
	}
	A = 2
	goto b
be:
	cL = 0
	ku = m.G1
	if ku == 2 {
		goto ed
	}
	cM = G
	bu = 3521
	fe = cL
	ff = cL
ee:
	kD = m.G1
	if kD == 2 {
		goto ef
	}
	fg = cL
eg:
	kK = m.G1
	if kK == 0 {
		goto eh
	}
	cO = fe
	cP = ff
ei:
	kM = m.G1
	fi = 0
	if base.B2i32(kM == fi)|base.B2i32(fg == fi) != 0 {
		goto ej
	}
	fk = bu
ek:
	kP = m.G1
	if kP == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	kZ = m.G1
	if kZ == 1 {
		g = e
		h = aG
		i = c
		j = G
		k = s
		l = 5
		goto a
	}
	aH = fl
	goto bf
ed:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 16
	ky = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(bt)))
	kA = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	cM = kz
	bu = kA
	fe = kC
	ff = kB
	goto ee
em:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = fj
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cM
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cO
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 16
	fl = 0
	goto K
ef:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	fg = kJ
	goto eg
eh:
	kL = m.G0
	cN = kL - 16
	m.G0 = cN
	fh = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = fh
	cO = fh
	cP = cN
	goto ei
ej:
	fj = 0
	m.StepsLeft = b - 1
	kN = Fn10785(m, cO, cM, bu, fj)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto em
	}
	fk = kN
	goto ek
el:
	m.G0 = cP + 16
	fl = fk
	goto K
bg:
	fm = k0
	goto bh
bi:
	m.StepsLeft = b - 1
	k2 = Fn5192(m, 4099, G, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = e
		h = aH
		i = c
		j = G
		k = s
		l = 6
		goto a
	}
	al = k2
	goto bj
bk:
	fn = 2
	cQ = 0
	k5 = m.G1
	if k5 == fn {
		goto en
	}
	Y = fn
	fo = cQ
	fp = cQ
eo:
	ld = m.G1
	if ld == 2 {
		goto ep
	}
	cS = cQ
eq:
	lk = m.G1
	if lk == 0 {
		goto er
	}
	cT = fo
	bw = fp
es:
	lm = m.G1
	if lm == 0 {
		goto et
	}
	bx = cT
eu:
	lo = m.G1
	fr = 0
	if base.B2i32(lo == fr)|base.B2i32(cS == fr) != 0 {
		goto ev
	}
	cU = bx
ew:
	lr = m.G1
	if lr == 0 {
		goto ex
	}
	by = Y
ey:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(cS == 1) != 0 {
		goto ez
	}
eA:
	lv = m.G1
	if lv == 0 {
		goto eB
	}
	cV = by
L:
	lw = m.G1
	if lw == 0 {
		goto eC
	}
M:
	lG = m.G1
	if lG == 1 {
		g = e
		h = al
		i = c
		j = G
		k = s
		l = 7
		goto a
	}
	goto bl
en:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 12
	k9 = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(cR)))
	lb = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	Y = la
	fo = lc
	fp = lb
	goto eo
N:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = fw
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = fu
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = bw
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 12
	goto M
ep:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	cS = lj
	goto eq
er:
	ll = m.G0
	fq = ll - 16
	m.G0 = fq
	cT = base.B2i32(Y == 2)
	bw = fq
	goto es
et:
	if cT != 0 {
		cV = Y
		goto L
	}
	ln = *(*int32)(unsafe.Add(a, _consts[83]))
	bx = ln
	goto eu
ev:
	m.StepsLeft = b - 1
	lp = Fn7537(m, Y, bx)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		fu = Y
		fv = bx
		fw = 0
		goto N
	}
	cU = lp
	goto ew
ex:
	if cU != 0 {
		cV = Y
		goto L
	}
	ls = *(*int32)(unsafe.Add(a, _consts[22]))
	by = ls
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn4979(m, by, 25376686, 0)
	a = m.M
	b = m.StepsLeft
	fs = 1
	lu = m.G1
	if lu == fs {
		fu = by
		fv = cU
		fw = fs
		goto N
	}
	goto eA
eB:
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	m.StepsLeft = b - 1
	ft = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(ft+76))) = cV
	m.G0 = bw + 16
	goto M
bm:
	lI = base.B2i32(al == 2)
	if al == 2 {
		goto eD
	}
	fx = al
eE:
	fy = fx
	fz = lI
	goto bn
eD:
	fx = G
	goto eE
bo:
	cX = Q
	goto bp
bq:
	if cX != 0 {
		bz = base.B2i32(c == 0)
		goto br
	}
	o = c
	L = c
	p = C
	goto e
bs:
	if bz != 0 {
		bA = bz
		K = C
		goto p
	}
	fA = c & 2
	if fA != 0 {
		bA = fA
		K = C
		goto p
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)))
	if lM&31 != 10 {
		lN = *(*int32)(unsafe.Add(a, uint32(c)))
		am = c
		H = lN&31 - 4
		goto bt
	}
	o = c
	L = c
	p = C
	goto e
bu:
	switch H {
	case 0:
	case 1:
		cZ = am
		goto by
	default:
		bA = am
		K = H
		goto p
	case 11:
		o = am
		L = c
		p = H
		goto e
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	lQ = Fn8577(m, c)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		g = e
		h = am
		i = c
		j = f
		k = H
		l = 8
		goto a
	}
	cY = lQ
	goto bx
bz:
	m.StepsLeft = b - 1
	lU = Fn8587(m, c, B)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		g = e
		h = cZ
		i = c
		j = f
		k = H
		l = 9
		goto a
	}
	an = lU
	goto bA
bB:
	if B != 0 {
		o = an
		L = c
		p = H
		goto e
	}
	lX = base.B2i32(an != 2)
	if an != 2 {
		o = an
		L = lX
		p = H
		goto e
	}
	A = 2
	goto b
bC:
	c0 = 10
	if c == c0 {
		o = c0
		L = c
		p = K
		goto e
	}
	c1 = c0
	goto bD
bE:
	c2 = 0
	l4 = m.G1
	if l4 == 2 {
		goto eF
	}
	c3 = c
	bC = 3521
	fB = c2
	fC = c2
eG:
	md = m.G1
	if md == 2 {
		goto eH
	}
	fD = c2
eI:
	mk = m.G1
	if mk == 0 {
		goto eJ
	}
	c5 = fB
	c6 = fC
eK:
	mm = m.G1
	fF = 0
	if base.B2i32(mm == fF)|base.B2i32(fD == fF) != 0 {
		goto eL
	}
	fH = bC
eM:
	mp = m.G1
	if mp == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	mz = m.G1
	if mz == 1 {
		g = e
		h = c1
		i = c
		j = f
		k = K
		l = 10
		goto a
	}
	c7 = fI
	goto bF
eF:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 16
	l8 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	ma = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	c3 = l9
	bC = ma
	fB = mc
	fC = mb
	goto eG
eO:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = fG
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c3
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = c5
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 16
	fI = 0
	goto O
eH:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	fD = mj
	goto eI
eJ:
	ml = m.G0
	c4 = ml - 16
	m.G0 = c4
	fE = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = fE
	c5 = fE
	c6 = c4
	goto eK
eL:
	fG = 0
	m.StepsLeft = b - 1
	mn = Fn10785(m, c5, c3, bC, fG)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto eO
	}
	fH = mn
	goto eM
eN:
	m.G0 = c6 + 16
	fI = fH
	goto O
bG:
	fJ = 0
	fK = base.B2i32(c7 == fJ)
	if fK != fJ {
		c8 = fK
		goto bH
	}
	o = c
	L = c
	p = K
	goto e
bI:
	m.StepsLeft = b - 1
	mC = Fn5192(m, 4099, c, 0)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		g = e
		h = c8
		i = c
		j = f
		k = K
		l = 11
		goto a
	}
	aI = mC
	goto bJ
bK:
	fL = 2
	c9 = 0
	mF = m.G1
	if mF == fL {
		goto eP
	}
	Z = fL
	fM = c9
	fN = c9
eQ:
	mN = m.G1
	if mN == 2 {
		goto eR
	}
	db = c9
eS:
	mU = m.G1
	if mU == 0 {
		goto eT
	}
	dc = fM
	bE = fN
eU:
	mW = m.G1
	if mW == 0 {
		goto eV
	}
	bF = dc
eW:
	mY = m.G1
	fP = 0
	if base.B2i32(mY == fP)|base.B2i32(db == fP) != 0 {
		goto eX
	}
	dd = bF
eY:
	m1 = m.G1
	if m1 == 0 {
		goto eZ
	}
	bG = Z
e0:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(db == 1) != 0 {
		goto e1
	}
e2:
	m5 = m.G1
	if m5 == 0 {
		goto e3
	}
	de = bG
P:
	m6 = m.G1
	if m6 == 0 {
		goto e4
	}
Q:
	ng = m.G1
	if ng == 1 {
		g = e
		h = aI
		i = c
		j = f
		k = K
		l = 12
		goto a
	}
	goto bL
eP:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 12
	mJ = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mK = *(*int32)(unsafe.Add(a, uint32(da)))
	mL = *(*int32)(unsafe.Add(a, uint32(da)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	Z = mK
	fM = mM
	fN = mL
	goto eQ
R:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = fU
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(df))) = fS
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = bE
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 12
	goto Q
eR:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	db = mT
	goto eS
eT:
	mV = m.G0
	fO = mV - 16
	m.G0 = fO
	dc = base.B2i32(Z == 2)
	bE = fO
	goto eU
eV:
	if dc != 0 {
		de = Z
		goto P
	}
	mX = *(*int32)(unsafe.Add(a, _consts[83]))
	bF = mX
	goto eW
eX:
	m.StepsLeft = b - 1
	mZ = Fn7537(m, Z, bF)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		fS = Z
		fT = bF
		fU = 0
		goto R
	}
	dd = mZ
	goto eY
eZ:
	if dd != 0 {
		de = Z
		goto P
	}
	m2 = *(*int32)(unsafe.Add(a, _consts[22]))
	bG = m2
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn4979(m, bG, 25376686, 0)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	m4 = m.G1
	if m4 == fQ {
		fS = bG
		fT = dd
		fU = fQ
		goto R
	}
	goto e2
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.StepsLeft = b - 1
	fR = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(fR+76))) = de
	m.G0 = bE + 16
	goto Q
bM:
	fV = c
	goto bN
bO:
	fW = aI
	goto bP
bQ:
	bH = L
	goto bR
bS:
	if bH != 0 {
		N = bH
		goto f
	}
	fX = f & 3
	if fX != 0 {
		N = fX
		goto f
	}
	fY = *(*int32)(unsafe.Add(a, uint32(f)))
	nk = base.B2i32(fY&31 != 15)
	if fY&31 != 15 {
		N = nk
		goto f
	}
	if o == 10 {
		A = f
		goto b
	}
	if o == 0 {
		goto S
	}
	if o&3 != 0 {
		goto S
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	nl = base.B2i32(fZ&31 == 4)
	if fZ&31 == 4 {
		N = nl
		goto f
	}
S:
	dg = o & 1
	goto bT
bU:
	if dg != 0 {
		goto T
	}
	aJ = o & 2
	if o == 0 {
		goto U
	}
	if aJ != 0 {
		goto U
	}
	nn = *(*int32)(unsafe.Add(a, uint32(o)))
	switch nn&31 - 10 {
	case 0:
		goto T
	default:
	case 5:
		gg = aJ
		goto bZ
	}
U:
	no = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if no&32 != 0 {
		di = aJ
		goto V
	}
	bI = 0
	np = base.B2i32(base.B2i32(aJ == bI) == base.B2i32(o == bI))
	if base.B2i32(aJ == bI) == base.B2i32(o == bI) {
		N = np
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	nq = *(*int32)(unsafe.Add(a, _consts[10]))
	if bJ == nq {
		di = bJ
		goto V
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[81]))
	f1 = base.B2i32(f0 == bJ)
	if f0 == bJ {
		N = f1
		goto f
	}
	di = f1
V:
	dj = di
	goto bV
T:
	dh = o - 3
	switch dh {
	case 0:
		A = f
		goto b
	default:
		z = o
		dy = dh
		O = f
		goto t
	case 7:
		ab = dh
		goto b4
	}
bW:
	bK = 0
	ns = m.G1
	if ns == 2 {
		goto e5
	}
	ao = o
	bL = 3
	f2 = bK
	f3 = bK
	f4 = bK
e6:
	nC = m.G1
	if nC == 2 {
		goto e7
	}
	dk = bK
e8:
	nJ = m.G1
	if nJ == 0 {
		goto e9
	}
	aL = f2
	bM = f3
	bN = f4
fa:
	nL = m.G1
	f6 = 0
	if base.B2i32(nL == f6)|base.B2i32(dk == f6) != 0 {
		goto fb
	}
	aM = bM
fc:
	nO = m.G1
	if nO != 0 {
		goto fd
	}
	dl = base.B2i32(aM == 0)
fe:
	nP = m.G1
	if nP == 0 {
		goto ff
	}
	f8 = aM
fg:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(dk == 1) != 0 {
		goto fh
	}
	do = ao
fi:
	nV = m.G1
	if nV != 0 {
		goto fj
	}
	if do&-3 != 0 {
		goto fk
	}
	f9 = 0
fl:
	ga = f9
fm:
	gb = ga
fn:
	nW = m.G1
	if nW == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	n6 = m.G1
	if n6 == 1 {
		g = e
		h = o
		i = dj
		j = f
		k = p
		l = 13
		goto a
	}
	bQ = gf
	goto bX
e5:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 20
	nw = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(aK)))
	ny = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	nB = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ao = nx
	bL = nB
	f2 = ny
	f3 = nz
	f4 = nA
	goto e6
X:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = ge
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ao
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = gd
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 20
	gf = 0
	goto W
e7:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 4
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	dk = nI
	goto e8
e9:
	nK = m.G0
	aa = nK - 32
	m.G0 = aa
	f5 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = f5
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 303130
	aL = aa
	bM = f5
	bN = aa + 8
	goto fa
fb:
	m.StepsLeft = b - 1
	nM = Fn10771(m, bM, ao, 140, bN)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		gc = bM
		gd = bN
		ge = 0
		goto X
	}
	aM = nM
	goto fc
fd:
	dl = bN
	goto fe
ff:
	if dl != 0 {
		bP = aM
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if dm == 0 {
		bP = dm
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(dm+8)))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if nQ&15 != 1 {
		bP = bO
		goto m
	}
	nR = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	if nR != 3633 {
		bP = bO
		goto m
	}
	if ao == bL {
		goto fp
	}
	f7 = 0
fq:
	gb = f7
	goto fn
m:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bL
	f8 = bP
	goto fg
fp:
	f7 = 6
	goto fq
fh:
	dn = 1
	m.StepsLeft = b - 1
	nT = Fn10772(m, ao, 140, dn, aL)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == dn {
		gc = f8
		gd = dl
		ge = dn
		goto X
	}
	do = nT
	goto fi
fj:
	ga = do
	goto fm
fk:
	f9 = 6
	goto fl
fo:
	m.G0 = aL + 32
	gf = gb
	goto W
bY:
	n8 = base.B2i32(bQ == 0)
	if bQ == 0 {
		N = n8
		goto f
	}
	A = f
	goto b
b0:
	gh = *(*int32)(unsafe.Add(a, uint32(o+12)))
	oa = base.B2i32(gh != 3)
	if gh != 3 {
		N = oa
		goto f
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ob = base.B2i32(gi == 3)
	if gi == 3 {
		A = f
		goto b
	}
	gj = ob
	goto b1
b2:
	gk = base.B2i32(o != 10)
	if o != 10 {
		z = o
		dy = gk
		O = f
		goto t
	}
	gl = gk
	goto b3
b5:
	gm = f & 1
	if gm != 0 {
		aU = e
		aV = gm
		dV = ab
		aW = f
		goto w
	}
	oe = base.B2i32(f == 0)
	if f == 0 {
		dp = oe
		goto Y
	}
	gn = f & 2
	if gn != 0 {
		dp = gn
		goto Y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(f)))
	gq = base.B2i32(gp&31 == 10)
	if gp&31 == 10 {
		aU = e
		aV = gq
		dV = ab
		aW = f
		goto w
	}
	dp = gq
Y:
	aO = dp
	goto b6
b7:
	gr = of
	goto b8
b9:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 14) != 0 {
		goto fr
	}
	bR = f
fs:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 15) != 0 {
		goto ft
	}
fu:
	oW = m.G1
	if oW == 0 {
		A = bR
		goto b
	}
	bV = bR
	goto ca
fr:
	m.StepsLeft = b - 1
	oh = Fn5192(m, 4100, f, 0)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		g = e
		h = aO
		i = ab
		j = f
		k = p
		l = 14
		goto a
	}
	bR = oh
	goto fs
ft:
	gs = 2
	dq = 0
	ok = m.G1
	if ok == gs {
		goto fv
	}
	ac = gs
	gt = dq
	gu = dq
fw:
	os = m.G1
	if os == 2 {
		goto fx
	}
	ds = dq
fy:
	oz = m.G1
	if oz == 0 {
		goto fz
	}
	dt = gt
	bS = gu
fA:
	oB = m.G1
	if oB == 0 {
		goto fB
	}
	bT = dt
fC:
	oD = m.G1
	gw = 0
	if base.B2i32(oD == gw)|base.B2i32(ds == gw) != 0 {
		goto fD
	}
	du = bT
fE:
	oG = m.G1
	if oG == 0 {
		goto fF
	}
	bU = ac
fG:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(ds == 1) != 0 {
		goto fH
	}
fI:
	oK = m.G1
	if oK == 0 {
		goto fJ
	}
	dv = bU
Z:
	oL = m.G1
	if oL == 0 {
		goto fK
	}
aa:
	oV = m.G1
	if oV == 1 {
		g = e
		h = aO
		i = ab
		j = bR
		k = p
		l = 15
		goto a
	}
	goto fu
fv:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 12
	oo = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(dr)))
	oq = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	or = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ac = op
	gt = or
	gu = oq
	goto fw
ab:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = gB
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = gz
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = bS
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 12
	goto aa
fx:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	ds = oy
	goto fy
fz:
	oA = m.G0
	gv = oA - 16
	m.G0 = gv
	dt = base.B2i32(ac == 2)
	bS = gv
	goto fA
fB:
	if dt != 0 {
		dv = ac
		goto Z
	}
	oC = *(*int32)(unsafe.Add(a, _consts[83]))
	bT = oC
	goto fC
fD:
	m.StepsLeft = b - 1
	oE = Fn7537(m, ac, bT)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		gz = ac
		gA = bT
		gB = 0
		goto ab
	}
	du = oE
	goto fE
fF:
	if du != 0 {
		dv = ac
		goto Z
	}
	oH = *(*int32)(unsafe.Add(a, _consts[22]))
	bU = oH
	goto fG
fH:
	m.StepsLeft = b - 1
	Fn4979(m, bU, 25376686, 0)
	a = m.M
	b = m.StepsLeft
	gx = 1
	oJ = m.G1
	if oJ == gx {
		gz = bU
		gA = du
		gB = gx
		goto ab
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	m.StepsLeft = b - 1
	gy = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(gy+76))) = dv
	m.G0 = bS + 16
	goto aa
cb:
	m.StepsLeft = b - 1
	oY = Fn7561(m, bV, 15, 25241405, 3521)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		g = e
		h = aO
		i = ab
		j = bV
		k = p
		l = 16
		goto a
	}
	dx = oY
	goto cc
cd:
	o2 = *(*int32)(unsafe.Add(a, _consts[79]))
	bW = o2
	goto ce
cf:
	m.StepsLeft = b - 1
	o4 = Fn7537(m, O, bW)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		g = e
		h = z
		i = bW
		j = O
		k = p
		l = 17
		goto a
	}
	aP = o4
	goto cg
ch:
	gC = o6
	goto ci
cj:
	if B != 0 {
		dz = aP
		bZ = O
		goto co
	}
	bX = I + 12
	goto ck
cl:
	m.StepsLeft = b - 1
	o9 = Fn5192(m, 4100, O, bX)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		g = e
		h = z
		i = bX
		j = O
		k = p
		l = 18
		goto a
	}
	bY = o9
	goto cm
cn:
	gD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gE = base.B2i32(gD == 0)
	if gD == 0 {
		dA = gE
		r = bY
		goto u
	}
	d0 = e
	d1 = z
	d2 = gE
	d3 = bY
	goto y
cp:
	gF = 0
	pd = m.G1
	if pd == 2 {
		goto fL
	}
	R = bZ
fM:
	pk = m.G1
	if pk == 2 {
		goto fN
	}
	gG = gF
fO:
	pr = m.G1
	if pr != 0 {
		goto fP
	}
	gH = base.B2i32(R == 0)
fQ:
	ps = m.G1
	if ps == 0 {
		goto fR
	}
fS:
	pu = m.G1
	gI = 0
	if base.B2i32(pu == gI)|base.B2i32(gG == gI) != 0 {
		goto fT
	}
	gJ = R
fU:
	gK = gJ
fV:
	px = m.G1
	if px == 0 {
		goto fW
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	pI = m.G1
	if pI == 1 {
		g = e
		h = z
		i = dz
		j = bZ
		k = p
		l = 19
		goto a
	}
	gN = gM
	goto cq
fL:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	R = pj
	goto fM
fX:
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = 0
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	gL = 4
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + gL
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = R
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + gL
	gM = 0
	goto ac
fN:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	gG = pq
	goto fO
fP:
	gH = gF
	goto fQ
fR:
	if gH != 0 {
		goto ad
	}
	if R&3 != 0 {
		goto ad
	}
	pt = *(*int32)(unsafe.Add(a, uint32(R)))
	if pt&31 == 15 {
		gK = R
		goto fV
	}
ad:
	goto fS
fT:
	m.StepsLeft = b - 1
	pv = Fn7564(m, R, 15, 25241405, 3521)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto fX
	}
	gJ = pv
	goto fU
fW:
	gM = gK
	goto ac
cr:
	pK = *(*int32)(unsafe.Add(a, _consts[79]))
	b0 = pK
	goto cs
ct:
	m.StepsLeft = b - 1
	pM = Fn7537(m, z, b0)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		g = e
		h = z
		i = b0
		j = r
		k = p
		l = 20
		goto a
	}
	aQ = pM
	goto cu
cv:
	gO = pO
	goto cw
cx:
	if B != 0 {
		b3 = z
		dC = aQ
		goto cC
	}
	b1 = I + 12
	goto cy
cz:
	m.StepsLeft = b - 1
	pR = Fn5192(m, 4100, z, b1)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		g = e
		h = z
		i = b1
		j = r
		k = p
		l = 21
		goto a
	}
	b2 = pR
	goto cA
cB:
	dB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dB != 0 {
		d0 = e
		d1 = b2
		d2 = dB
		d3 = r
		goto y
	}
	u = b2
	dD = dB
	goto v
cD:
	gP = 0
	pV = m.G1
	if pV == 2 {
		goto fY
	}
	S = b3
fZ:
	p2 = m.G1
	if p2 == 2 {
		goto f0
	}
	gQ = gP
f1:
	p9 = m.G1
	if p9 != 0 {
		goto f2
	}
	gR = base.B2i32(S == 0)
f3:
	qa = m.G1
	if qa == 0 {
		goto f4
	}
f5:
	qc = m.G1
	gS = 0
	if base.B2i32(qc == gS)|base.B2i32(gQ == gS) != 0 {
		goto f6
	}
	gT = S
f7:
	gU = gT
f8:
	qf = m.G1
	if qf == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	qq = m.G1
	if qq == 1 {
		g = e
		h = b3
		i = dC
		j = r
		k = p
		l = 22
		goto a
	}
	gX = gW
	goto cE
fY:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 4
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	S = p1
	goto fZ
ga:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = 0
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	gV = 4
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + gV
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = S
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + gV
	gW = 0
	goto ae
f0:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	gQ = p8
	goto f1
f2:
	gR = gP
	goto f3
f4:
	if gR != 0 {
		goto af
	}
	if S&3 != 0 {
		goto af
	}
	qb = *(*int32)(unsafe.Add(a, uint32(S)))
	if qb&31 == 15 {
		gU = S
		goto f8
	}
af:
	goto f5
f6:
	m.StepsLeft = b - 1
	qd = Fn7564(m, S, 15, 25241405, 3521)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		goto ga
	}
	gT = qd
	goto f7
f9:
	gW = gU
	goto ae
cF:
	qs = *(*int32)(unsafe.Add(a, _consts[79]))
	b4 = qs
	goto cG
cH:
	m.StepsLeft = b - 1
	qu = Fn7537(m, r, b4)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		g = e
		h = u
		i = b4
		j = r
		k = p
		l = 23
		goto a
	}
	b5 = qu
	goto cI
cJ:
	qx = base.B2i32(b5 == 0)
	if b5 == 0 {
		T = e
		x = u
		aX = qx
		ae = r
		goto j
	}
	qy = *(*int32)(unsafe.Add(a, _consts[79]))
	b6 = qy
	goto cK
cL:
	m.StepsLeft = b - 1
	qA = Fn7537(m, u, b6)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		g = e
		h = u
		i = b6
		j = r
		k = p
		l = 24
		goto a
	}
	b7 = qA
	goto cM
cN:
	qD = base.B2i32(b7 == 0)
	if b7 == 0 {
		T = e
		x = u
		aX = qD
		ae = r
		goto j
	}
	if r&1 == 0 {
		goto gb
	}
gc:
	g0 = u & 1
	if g0 != 0 {
		T = e
		x = u
		aX = g0
		ae = r
		goto j
	}
	qG = base.B2i32(u == 0)
	if u == 0 {
		ap = qG
		goto h
	}
	g1 = u & 2
	if g1 != 0 {
		ap = g1
		goto h
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(u)))
	g3 = base.B2i32(g2&31 == 10)
	if g2&31 == 10 {
		T = e
		x = u
		aX = g3
		ae = r
		goto j
	}
	ap = g3
h:
	b8 = I + 12
	dE = ap
	goto cO
gb:
	qE = base.B2i32(r == 0)
	if r == 0 {
		ap = qE
		goto h
	}
	gY = r & 2
	if gY != 0 {
		ap = gY
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(r)))
	qF = base.B2i32(gZ&31 != 10)
	if gZ&31 != 10 {
		ap = qF
		goto h
	}
	goto gc
cP:
	m.StepsLeft = b - 1
	qI = Fn5192(m, 4100, r, b8)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		g = b8
		h = u
		i = dE
		j = r
		k = p
		l = 25
		goto a
	}
	b9 = qI
	goto cQ
cR:
	qL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aR = base.B2i32(qL == 0)
	goto cS
cT:
	g4 = qM
	goto cU
cV:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(d == 26) != 0 {
		goto gd
	}
ge:
	rq = m.G1
	if rq != 0 {
		goto gf
	}
	hf = r
gg:
	cd = hf
	goto cW
gd:
	g5 = 2
	dF = 0
	qO = m.G1
	if qO == g5 {
		goto gh
	}
	ad = g5
	g6 = dF
	g7 = dF
gi:
	qW = m.G1
	if qW == 2 {
		goto gj
	}
	dH = dF
gk:
	q3 = m.G1
	if q3 == 0 {
		goto gl
	}
	dI = g6
	ca = g7
gm:
	q5 = m.G1
	if q5 == 0 {
		goto gn
	}
	cb = dI
gp:
	q7 = m.G1
	g9 = 0
	if base.B2i32(q7 == g9)|base.B2i32(dH == g9) != 0 {
		goto gq
	}
	dJ = cb
gr:
	ra = m.G1
	if ra == 0 {
		goto gs
	}
	cc = ad
gt:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(dH == 1) != 0 {
		goto gu
	}
gv:
	re = m.G1
	if re == 0 {
		goto gw
	}
	dK = cc
ag:
	rf = m.G1
	if rf == 0 {
		goto gx
	}
ah:
	rp = m.G1
	if rp == 1 {
		g = aR
		h = u
		i = b9
		j = r
		k = p
		l = 26
		goto a
	}
	goto ge
gh:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 12
	qS = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(dG)))
	qU = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ad = qT
	g6 = qV
	g7 = qU
	goto gi
ai:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = he
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = hc
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = ca
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 12
	goto ah
gj:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	dH = q2
	goto gk
gl:
	q4 = m.G0
	g8 = q4 - 16
	m.G0 = g8
	dI = base.B2i32(ad == 2)
	ca = g8
	goto gm
gn:
	if dI != 0 {
		dK = ad
		goto ag
	}
	q6 = *(*int32)(unsafe.Add(a, _consts[83]))
	cb = q6
	goto gp
gq:
	m.StepsLeft = b - 1
	q8 = Fn7537(m, ad, cb)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		hc = ad
		hd = cb
		he = 0
		goto ai
	}
	dJ = q8
	goto gr
gs:
	if dJ != 0 {
		dK = ad
		goto ag
	}
	rb = *(*int32)(unsafe.Add(a, _consts[22]))
	cc = rb
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn4979(m, cc, 25376686, 0)
	a = m.M
	b = m.StepsLeft
	ha = 1
	rd = m.G1
	if rd == ha {
		hc = cc
		hd = dJ
		he = ha
		goto ai
	}
	goto gv
gw:
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	m.StepsLeft = b - 1
	hb = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = hb
	*(*int32)(unsafe.Add(a, uint32(hb+76))) = dK
	m.G0 = ca + 16
	goto ah
gf:
	hf = b9
	goto gg
cX:
	dM = 0
	rs = m.G1
	if rs == 2 {
		goto gy
	}
	D = cd
	aS = u
	hg = dM
gz:
	rA = m.G1
	if rA == 2 {
		goto gA
	}
	dO = dM
gB:
	rH = m.G1
	if rH == 0 {
		goto gC
	}
	dP = dM
	aT = hg
gD:
	rJ = m.G1
	if rJ != 0 {
		goto gE
	}
	if dP != 0 {
		dS = D
		goto aj
	}
	hi = D & 1
gF:
	rK = m.G1
	if hi|rK == 0 {
		goto gG
	}
gH:
	rM = m.G1
	hj = 0
	if base.B2i32(rM == hj)|base.B2i32(dO == hj) != 0 {
		goto gI
	}
	dQ = D
gJ:
	rP = m.G1
	if rP == 0 {
		dS = dQ
		goto aj
	}
	aq = dQ
r:
	rQ = m.G1
	if rQ == 0 {
		goto gK
	}
gL:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(dO == 1) != 0 {
		goto gM
	}
	hk = aq
gN:
	dS = hk
aj:
	rU = m.G1
	if rU == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	r4 = m.G1
	if r4 == 1 {
		g = aR
		h = u
		i = cd
		j = r
		k = p
		l = 27
		goto a
	}
	dU = hn
	goto cY
gy:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 12
	rw = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(dN)))
	ry = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	D = rx
	aS = ry
	hg = rz
	goto gz
al:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = hm
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = hl
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = aT
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 12
	hn = 0
	goto ak
gA:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	dO = rG
	goto gB
gC:
	rI = m.G0
	hh = rI - 16
	m.G0 = hh
	dP = base.B2i32(aS == 3)
	aT = hh
	goto gD
gE:
	hi = dP
	goto gF
gG:
	if D == 0 {
		aq = D
		goto r
	}
	if D&2 != 0 {
		aq = D
		goto r
	}
	rL = *(*int32)(unsafe.Add(a, uint32(D)))
	if rL&31 != 10 {
		aq = D
		goto r
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	rN = Fn7393(m, D, aS)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		hl = D
		hm = 0
		goto al
	}
	dQ = rN
	goto gJ
gK:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	goto gL
gM:
	dR = 1
	m.StepsLeft = b - 1
	rS = Fn10772(m, aq, 47, dR, aT)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == dR {
		hl = aq
		hm = dR
		goto al
	}
	hk = rS
	goto gN
gO:
	m.G0 = aT + 16
	hn = dS
	goto ak
cZ:
	ce = dV
	goto c0
c1:
	m.StepsLeft = b - 1
	r8 = Fn8591(m, aW)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		g = aU
		h = aV
		i = ce
		j = aW
		k = p
		l = 28
		goto a
	}
	dW = r8
	goto c2
c3:
	cf = aX
	goto c4
c5:
	m.StepsLeft = b - 1
	sd = Fn8591(m, ae)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		g = T
		h = x
		i = cf
		j = ae
		k = p
		l = 29
		goto a
	}
	cg = sd
	goto c6
c7:
	if x == 10 {
		aY = T
		ci = x
		aZ = cf
		a0 = cg
		goto x
	}
	ho = 1
	if x&ho != 0 {
		ch = ho
		goto s
	}
	dX = 0
	if x == dX {
		ch = dX
		goto s
	}
	if x&2 != 0 {
		ch = dX
		goto s
	}
	sg = *(*int32)(unsafe.Add(a, uint32(x)))
	ch = base.B2i32(sg&31 == 10)
s:
	hp = ch | B
	if hp != 0 {
		dY = hp
		goto c8
	}
	A = 2
	goto b
c9:
	m.StepsLeft = b - 1
	si = Fn8591(m, x)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		g = T
		h = x
		i = dY
		j = cg
		k = p
		l = 30
		goto a
	}
	hq = si
	goto da
db:
	m.StepsLeft = b - 1
	sl = Fn8556(m, aY, a0, aZ)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		g = aY
		h = ci
		i = aZ
		j = a0
		k = p
		l = 31
		goto a
	}
	dZ = sl
	goto dc
dd:
	d4 = d3
	goto de
df:
	hr = 2
	d5 = 0
	sq = m.G1
	if sq == hr {
		goto gP
	}
	af = hr
	hs = d5
	ht = d5
gQ:
	sy = m.G1
	if sy == 2 {
		goto gR
	}
	d7 = d5
gS:
	sF = m.G1
	if sF == 0 {
		goto gT
	}
	d8 = hs
	cj = ht
gU:
	sH = m.G1
	if sH == 0 {
		goto gV
	}
	ck = d8
gW:
	sJ = m.G1
	hv = 0
	if base.B2i32(sJ == hv)|base.B2i32(d7 == hv) != 0 {
		goto gX
	}
	d9 = ck
gY:
	sM = m.G1
	if sM == 0 {
		goto gZ
	}
	cl = af
g0:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(d7 == 1) != 0 {
		goto g1
	}
g2:
	sQ = m.G1
	if sQ == 0 {
		goto g3
	}
	ea = cl
am:
	sR = m.G1
	if sR == 0 {
		goto g4
	}
an:
	s1 = m.G1
	if s1 == 1 {
		g = d0
		h = d1
		i = d2
		j = d4
		k = p
		l = 32
		goto a
	}
	goto dg
gP:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 12
	su = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(su)))
	sv = *(*int32)(unsafe.Add(a, uint32(d6)))
	sw = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	sx = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	af = sv
	hs = sx
	ht = sw
	goto gQ
ao:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = hA
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = hy
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = cj
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 12
	goto an
gR:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	d7 = sE
	goto gS
gT:
	sG = m.G0
	hu = sG - 16
	m.G0 = hu
	d8 = base.B2i32(af == 2)
	cj = hu
	goto gU
gV:
	if d8 != 0 {
		ea = af
		goto am
	}
	sI = *(*int32)(unsafe.Add(a, _consts[83]))
	ck = sI
	goto gW
gX:
	m.StepsLeft = b - 1
	sK = Fn7537(m, af, ck)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		hy = af
		hz = ck
		hA = 0
		goto ao
	}
	d9 = sK
	goto gY
gZ:
	if d9 != 0 {
		ea = af
		goto am
	}
	sN = *(*int32)(unsafe.Add(a, _consts[22]))
	cl = sN
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn4979(m, cl, 25376686, 0)
	a = m.M
	b = m.StepsLeft
	hw = 1
	sP = m.G1
	if sP == hw {
		hy = cl
		hz = d9
		hA = hw
		goto ao
	}
	goto g2
g3:
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	m.StepsLeft = b - 1
	hx = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = hx
	*(*int32)(unsafe.Add(a, uint32(hx+76))) = ea
	m.G0 = cj + 16
	goto an
dh:
	m.G0 = I + 16
	m.StepsLeft = b
	return A
}
func Fn10261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, hw, hx, hy, hz, hA, Z, hB, hC, hD, hE, hF, hG, hH, hI, f int32
	var e, d8, d9, ea, eb, ec, ed, hJ, hK, hL, hM, hN, hO, hP, h, hQ int32
	var hR, T, ee, hS, hT, cI, br, bs, d, a4, g, u, hU, ef, hV, hW int32
	var hX, a5, bt, hY, hZ, eg, h0, cJ, h1, h2, bu, bv, h3, h4, h5, h6 int32
	var h7, h8, bw, h9, ia, ib, ic, bx, cK, cL, cM, id, ie, ig, ih, ii int32
	var ij, ik, il, eh, ei, im, in, ej, io, ip, iq, ir, is, it, iu, by int32
	var iv, iw, ix, ek, iy, E, iz, a6, iA, bz, iB, el, iC, em, a7, N int32
	var iD, en, bA, iE, eo, iF, iG, iH, iI, iJ, cN, iK, iL, iM, aB, cO int32
	var ep, iN, iO, iP, iQ, iR, iS, iT, cP, iU, iV, bB, bC, bD, iW, eq int32
	var er, iX, iY, bE, iZ, i0, i1, es, i2, i3, cQ, i4, et, i5, i6, eu int32
	var ev, i7, i8, i9, ja, jb, jc, cR, jd, je, jf, ew, jg, bF, jh, ji int32
	var jj, jk, jl, jm, jn, jo, bG, jp, jq, jr, js, jt, ju, jv, jw, ex int32
	var ey, ez, jx, jy, eA, jz, jA, jB, jC, jD, jE, eB, jF, jG, jH, jI int32
	var jJ, eC, jK, F, jL, jM, eD, eE, jN, eF, eG, eH, bH, jO, cS, bI int32
	var cT, eI, eJ, aJ, aK, aa, jP, cU, jQ, jR, jS, jT, jU, bJ, jV, jW int32
	var jX, jY, bK, cV, cW, cX, jZ, j0, j1, j2, j3, j4, j5, j6, eK, eL int32
	var j7, j8, eM, j9, ka, kb, kc, kd, ke, kf, bL, kg, kh, ki, eN, kj int32
	var bM, kk, kl, km, kn, ko, kp, kq, kr, bN, ks, kt, ku, kv, kw, kx int32
	var ky, kz, eO, eP, eQ, kA, kB, eR, kC, kD, kE, kF, kG, kH, eS, kI int32
	var kJ, kK, kL, kM, eT, kN, O, kO, kP, eU, kQ, kR, ao, eV, eW, a8 int32
	var cY, kS, eX, eY, kT, eZ, a9, ba, kU, kV, kW, e0, kX, bO, kY, e1 int32
	var e2, cZ, kZ, e3, k0, k1, k2, k3, k4, c0, k5, e4, k6, k7, k8, k9 int32
	var la, lb, lc, e5, ld, e6, le, bP, lf, e7, e8, lg, lh, ab, li, e9 int32
	var fa, fb, lj, fc, lk, ll, lm, ln, lo, lp, lq, c1, lr, ls, lt, c2 int32
	var lu, c3, lv, fd, lw, fe, aC, lx, bQ, ly, c4, ff, bR, bS, fg, fh int32
	var fi, fj, fk, c5, c6, c7, lz, c8, lA, lB, lC, lD, lE, bT, lF, lG int32
	var lH, lI, P, ap, fl, fm, lJ, lK, lL, lM, lN, lO, lP, bb, lQ, lR int32
	var c9, bU, bV, lS, fn, fo, fp, da, lT, fq, lU, lV, db, lW, U, bW int32
	var lX, bc, lY, lZ, bX, l2, dc, l3, l4, dd, l5, aD, l6, l7, l8, de int32
	var l9, ma, mb, fr, df, mc, bY, bZ, b0, b1, md, me, mf, mg, mh, mi int32
	var b2, mj, mk, ml, fs, mm, ft, fu, V, bd, Q, mn, dg, mo, mp, fv int32
	var mq, mr, C, fw, fx, ms, fy, fz, fA, dh, G, mt, di, mu, mv, mw int32
	var mx, my, dj, mz, mA, mB, b3, aL, fB, mC, mD, mE, mF, mG, mH, mI int32
	var fC, mJ, mK, fD, aM, mL, fE, mM, mN, aq, mO, fF, fG, mP, mQ, dk int32
	var fH, b4, dl, be, dm, fI, fJ, mR, dn, mS, fK, do, mT, mU, mV, mW int32
	var mX, mY, dp, mZ, m0, m1, fL, m2, b5, m3, m4, b6, m5, fM, m6, m7 int32
	var aN, m8, aE, fN, m9, fO, ac, W, ad, na, aO, bf, aP, nb, fP, nc int32
	var fQ, dq, fR, fS, nd, ne, fT, b7, y, R, S, nf, fU, fV, b8, ng int32
	var fW, fX, fY, dr, nh, ds, ni, nj, nk, nl, nm, dt, nn, no, np, b9 int32
	var aQ, fZ, nq, nr, ns, nt, nu, nv, nw, f0, nx, ny, f1, aR, nz, f2 int32
	var nA, nB, ar, nC, f3, f4, nD, nE, du, f5, ca, dv, bg, dw, f6, f7 int32
	var nF, dx, nG, f8, dy, nH, nI, nJ, nK, nL, nM, dz, nN, nO, nP, f9 int32
	var nQ, cb, nR, nS, cc, nT, ga, nU, nV, aS, nW, aF, gb, nX, gc, ae int32
	var af, nY, gd, w, as, D, nZ, n0, ge, gf, gg, dA, n1, dB, n2, n3 int32
	var n4, n5, n6, dC, n7, n8, n9, cd, aT, gh, oa, ob, oc, od, oe, of int32
	var og, gi, oh, oi, gj, aU, oj, gk, ok, ol, at, om, gl, gm, on, oo int32
	var dD, gn, ce, dE, bh, dF, gp, gq, op, dG, oq, gr, dH, or, os, ot int32
	var ou, ov, ow, dI, ox, oy, oz, gs, oA, cf, oB, oC, cg, oD, gt, oE int32
	var oF, aV, oG, aG, gu, oH, gv, ag, X, ah, ai, oI, v, x, K, L int32
	var c, H, t, z, oJ, ch, ci, oK, oL, oM, cj, ck, aj, oN, oO, oP int32
	var gw, cl, I, oQ, dJ, oR, oS, oT, gx, oU, au, gy, gz, cm, J, oV int32
	var gA, gB, gC, dK, oW, dL, oX, oY, oZ, o0, o1, dM, o2, o3, o4, cn int32
	var aW, gD, o5, o6, o7, o8, o9, pa, pb, gE, pc, pd, gF, aX, pe, gG int32
	var pf, pg, av, ph, gH, gI, pi, pj, dN, gJ, co, dO, bi, dP, gK, gL int32
	var pk, dQ, pl, gM, dR, pm, pn, po, pp, pq, pr, dS, ps, pt, pu, gN int32
	var pv, cp, pw, px, cq, py, gO, pz, pA, aY, pB, gP, pC, gQ, dT, gR int32
	var bj, pD, aZ, a0, pE, cr, cs, pF, pG, pH, gS, gT, pI, gU, ct, aw int32
	var pJ, pK, dU, dV, pL, pM, bk, pN, pO, pP, bl, pQ, gV, pR, pS, pT int32
	var dW, pU, cu, pV, dX, dY, cv, pW, pX, pY, pZ, p0, p1, cw, p2, p3 int32
	var p4, p5, cx, dZ, d0, d1, p6, p7, p8, p9, qa, qb, qc, qd, gW, gX int32
	var qe, qf, gY, qg, qh, qi, qj, qk, ql, qm, cy, qn, qo, qp, gZ, qq int32
	var d2, qr, qs, g0, g1, qt, g2, g3, qu, i, j, k, l, n, o, p int32
	var q, r, qv, qw, qx, qy, qz, qA, ak, qB, qC, qD int32
	var qE, g4, g5, g6, B, g7, cz, cA, bm, qF, qG, aH, g8, g9, ax, d3 int64
	var Y, bn, cB, ha, cC, hb, al, hc, a1, hd, am, bo, cD, he, cE, hf int64
	var ay, aI, bp, cF, hg, cG, hh, an, hi, A, qH, hj, hk, az, hl, hm int64
	var cH, d4, hn, ho, d5, hp, hq, d6, bq, hr, hs, a2, qI, ht, d7, hu int64
	var hv, a3, s int64
	aA = 0
	hw = m.G1
	if hw == 2 {
		goto N
	}
	f = l0
	e = l1
	d8 = aA
	d9 = aA
	ea = aA
	g4 = 0
	eb = aA
	ec = aA
	ed = aA
O:
	hJ = m.G1
	if hJ == 2 {
		goto P
	}
	h = aA
Q:
	hQ = m.G1
	if hQ == 0 {
		goto R
	}
	br = d8
	bs = d9
	d = ea
	B = g4
	a4 = eb
	g = ec
	u = ed
S:
	hU = m.G1
	ef = 0
	if base.B2i32(hU == ef)|base.B2i32(h == ef) != 0 {
		goto T
	}
U:
	hW = m.G1
	if hW == 0 {
		goto V
	}
	a5 = br
	bt = bs
W:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	cJ = bt
Y:
	h1 = m.G1
	if h1 == 0 {
		goto Z
	}
	bu = cJ
	bv = a4
aa:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(h == 2) != 0 {
		goto ab
	}
	E = bu
ac:
	iz = m.G1
	if iz != 0 {
		goto ad
	}
	a6 = base.B2i32(E == 10)
ae:
	iA = m.G1
	if iA == 0 {
		goto af
	}
	bz = a5
ag:
	iB = m.G1
	if iB == 0 {
		goto ah
	}
	a7 = bz
	N = a6
ai:
	iD = m.G1
	if iD == 0 {
		goto aj
	}
	bA = a7
ak:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(h == 3) != 0 {
		goto al
	}
	bF = E
am:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(h == 4) != 0 {
		goto an
	}
	F = bF
ao:
	jL = m.G1
	if jL == 0 {
		goto ap
	}
	eH = bA
	bH = F
aq:
	jO = m.G1
	if jO == 0 {
		goto ar
	}
	eI = eH
	eJ = N
as:
	aJ = eI
	aK = bH
	aa = eJ
j:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(h == 5) != 0 {
		goto at
	}
	bM = aK
au:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(h == 6) != 0 {
		goto av
	}
	O = bM
aw:
	kO = m.G1
	if kO == 0 {
		goto ax
	}
	eW = aJ
	a8 = O
	cY = aa
ay:
	kS = m.G1
	if kS == 0 {
		goto az
	}
	a9 = eW
	ba = cY
aA:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	e0 = a8
aC:
	kX = m.G1
	if kX == 0 {
		goto aD
	}
	bO = e0
	cz = B
aE:
	kY = m.G1
	if kY == 0 {
		goto aF
	}
	cZ = bO
	bm = cz
aG:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(h == 8) != 0 {
		goto aH
	}
	c3 = cZ
aI:
	lv = m.G1
	if lv == 0 {
		aC = c3
		Y = bm
		goto t
	}
	fd = c3
	d3 = bm
aJ:
	lw = m.G1
	if lw != 0 {
		goto aK
	}
	fe = base.I32_wrap_i64(d3)
aL:
	aC = fe
	Y = d3
t:
	lx = m.G1
	if lx != 0 {
		goto aM
	}
	bQ = base.B2i32(aC&1 == 0)
aN:
	ly = m.G1
	if ly == 0 {
		goto aO
	}
	c5 = bQ
	c6 = ba
	c7 = u
aP:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(h == 9) != 0 {
		goto aQ
	}
	ft = aC
aR:
	fu = c5
	V = c6
	bd = c7
	Q = ft
aS:
	mn = m.G1
	if mn != 0 {
		goto aT
	}
	dg = base.B2i32(Q == 0)
aU:
	mo = m.G1
	if mo == 0 {
		goto aV
	}
	dh = dg
	G = Q
aW:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(h == 10) != 0 {
		goto aX
	}
	b5 = dh
aY:
	m3 = m.G1
	if m3 == 0 {
		goto aZ
	}
	b6 = b5
	bn = Y
a0:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(h == 11) != 0 {
		goto a1
	}
	aN = b6
a2:
	m8 = m.G1
	if m8 == 0 {
		goto a3
	}
	ac = aN
	W = G
	al = bn
	ad = V
c:
	na = m.G1
	if na != 0 {
		goto a4
	}
	hc = base.I64_extend_i32_u(W)
a5:
	aO = ac
	bf = W
	a1 = hc
	aP = ad
g:
	nb = m.G1
	if nb == 0 {
		goto a6
	}
	fQ = aO
	dq = bf
	hd = a1
	fR = aP
	fS = bd
a7:
	nd = m.G1
	if nd == 0 {
		goto a8
	}
	fT = dq
a9:
	b7 = fQ
	y = fT
	am = hd
	R = fR
	S = fS
k:
	nf = m.G1
	if nf == 0 {
		goto ba
	}
	b8 = b7
bb:
	ng = m.G1
	if ng == 0 {
		goto bc
	}
	dr = b8
bd:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(h == 12) != 0 {
		goto be
	}
	cb = dr
bf:
	nR = m.G1
	if nR == 0 {
		goto bg
	}
	cc = cb
	bo = am
bh:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(h == 13) != 0 {
		goto bi
	}
	aS = cc
bj:
	nW = m.G1
	if nW == 0 {
		goto bk
	}
	ae = aS
	ay = bo
	af = R
e:
	nY = m.G1
	if nY == 0 {
		goto bl
	}
	gd = ae
	w = y
	aI = ay
	as = af
	D = S
bm:
	nZ = m.G1
	if nZ == 0 {
		goto bn
	}
	dA = gd
bo:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(h == 14) != 0 {
		goto bp
	}
	cf = dA
bq:
	oB = m.G1
	if oB == 0 {
		goto br
	}
	cg = cf
	bp = aI
bs:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 15) != 0 {
		goto bt
	}
	aV = cg
bu:
	oG = m.G1
	if oG == 0 {
		goto bv
	}
	ag = aV
	X = w
	an = bp
	ah = as
	ai = D
d:
	oI = m.G1
	if oI != 0 {
		goto bw
	}
	hi = base.I64_extend_i32_u(X)
bx:
	v = f
	x = e
	K = ag
	L = X
	c = d
	A = hi
	H = ah
	t = g
	z = ai
b:
	oJ = m.G1
	if oJ == 0 {
		goto by
	}
	ch = K
	ci = L
bz:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(h == 16) != 0 {
		goto bA
	}
bB:
	oM = m.G1
	if oM == 0 {
		goto bC
	}
	cj = ch
	ck = ci
	aj = H
bD:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(h == 17) != 0 {
		goto bE
	}
bF:
	oP = m.G1
	if oP == 0 {
		goto bG
	}
	cl = cj
	I = ck
	az = A
bH:
	oQ = m.G1
	if oQ == 0 {
		goto bI
	}
	dJ = cl
bJ:
	oR = m.G1
	if oR == 0 {
		goto bK
	}
	cm = dJ
	J = I
bL:
	oV = m.G1
	if oV == 0 {
		goto bM
	}
	dK = cm
bN:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(h == 18) != 0 {
		goto bO
	}
	cp = dK
bP:
	pw = m.G1
	if pw == 0 {
		goto bQ
	}
	cq = cp
	cH = az
bR:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(h == 19) != 0 {
		goto bS
	}
	aY = cq
bT:
	pB = m.G1
	if pB == 0 {
		goto bU
	}
	bj = aY
	bq = cH
h:
	pD = m.G1
	if pD == 0 {
		goto bV
	}
	hs = bq
bW:
	aZ = bj
	a0 = J
	a2 = hs
f:
	pE = m.G1
	if pE == 0 {
		goto bX
	}
	cr = aZ
	cs = a0
	d7 = a2
bY:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(h == 20) != 0 {
		goto bZ
	}
b0:
	pH = m.G1
	if pH == 0 {
		goto b1
	}
	hv = d7
b2:
	gS = cr
	gT = cs
	a3 = hv
b3:
	pI = m.G1
	if pI == 0 {
		goto b4
	}
	ct = gS
	aw = gT
b5:
	pJ = m.G1
	if pJ == 0 {
		goto b6
	}
	dV = ct
b7:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(h == 21) != 0 {
		goto b8
	}
b9:
	bk = dV
l:
	pN = m.G1
	if pN == 0 {
		goto ca
	}
	bl = x
cb:
	pQ = m.G1
	if bl != 0 {
		goto cc
	}
	gV = 1
cd:
	if gV != 0 {
		goto ce
	}
	cu = bl
cf:
	pV = m.G1
	if pV == 0 {
		goto cg
	}
	dX = bk
	dY = aw
	cv = t
ch:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(h == 23) != 0 {
		goto ci
	}
	d2 = cu
cj:
	qr = m.G1
	if qr == 0 {
		goto ck
	}
cl:
	g2 = dX
	g3 = c
cm:
	qu = m.G1
	if qu == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 40
	hA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	hC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	qE = *(*int64)(unsafe.Add(a, uint32(Z)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	hH = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	hI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = hB
	e = hI
	d8 = hC
	d9 = hD
	ea = hE
	g4 = qE
	eb = hF
	ec = hG
	ed = hH
	goto O
a:
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = r
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 4
	qA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(ak)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = q
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 40
	m.StepsLeft = b
	return 0
P:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	h = hP
	goto Q
R:
	hR = m.G0
	T = hR - 128
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = e
	ee = e + 20
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if hS&1 == 0 {
		goto co
	}
	cI = ee
cp:
	g5 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(T)+80)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(T)+56)) = g6
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = g5
	br = T + 48
	bs = T + 56
	d = T
	B = g6
	a4 = T + 96
	g = cI
	u = T + 88
	goto S
co:
	hT = *(*int32)(unsafe.Add(a, uint32(ee)))
	cI = hT
	goto cp
T:
	m.StepsLeft = b - 1
	Fn10268(m, bs, br, a4, u)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		i = f
		j = e
		k = br
		l = bs
		n = d
		s = B
		o = a4
		p = g
		q = u
		r = 0
		goto a
	}
	goto U
V:
	hX = *(*int32)(unsafe.Add(a, _consts[84]))
	a5 = 0
	bt = hX
	goto W
X:
	m.StepsLeft = b - 1
	hZ = Fn10269(m, bt, e)
	a = m.M
	b = m.StepsLeft
	eg = 1
	h0 = m.G1
	if h0 == eg {
		i = f
		j = e
		k = a5
		l = bt
		n = d
		s = B
		o = a4
		p = g
		q = u
		r = eg
		goto a
	}
	cJ = hZ
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = cJ
	h2 = *(*int32)(unsafe.Add(a, _consts[85]))
	bu = h2
	bv = d + 104
	goto aa
ab:
	h4 = m.G1
	if h4 == 2 {
		goto cq
	}
	bx = f
	cK = bu
	cL = 1
	cM = bv
cr:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto cs
	}
	eh = 0
ct:
	if base.B2i32(id == 0)|base.B2i32(eh == 0) != 0 {
		goto cu
	}
	ej = bx
cv:
	io = m.G1
	if io == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iy = m.G1
	if iy == 1 {
		i = f
		j = e
		k = a5
		l = bu
		n = d
		s = B
		o = bv
		p = g
		q = u
		r = 2
		goto a
	}
	E = ek
	goto ac
cq:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	ia = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = h9
	cK = ia
	cL = ib
	cM = ic
	goto cr
cx:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ei
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cM
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 16
	ek = 0
	goto u
cs:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	eh = il
	goto ct
cu:
	ei = 0
	m.StepsLeft = b - 1
	im = Fn10787(m, bx, cK, cL, cM, 10, ei)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto cx
	}
	ej = im
	goto cv
cw:
	ek = ej
	goto u
ad:
	a6 = bv
	goto ae
af:
	if a6 != 0 {
		g2 = a5
		g3 = d
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = E
	bz = base.B2i32(E == 0)
	goto ag
ah:
	if bz != 0 {
		aJ = bz
		aK = E
		aa = a6
		goto j
	}
	el = E & 3
	if el != 0 {
		aJ = el
		aK = E
		aa = a6
		goto j
	}
	iC = *(*int32)(unsafe.Add(a, uint32(E)))
	em = iC & 31
	a7 = em
	N = base.B2i32(em == 12)
	goto ai
aj:
	if N != 0 {
		eH = a7
		bH = E
		goto aq
	}
	en = base.B2i32(a7 != 9)
	if a7 != 9 {
		aJ = en
		aK = E
		aa = N
		goto j
	}
	bA = en
	goto ak
al:
	eo = 0
	iF = m.G1
	if iF == 2 {
		goto cy
	}
	aB = E
	cO = 893198
	ep = eo
cz:
	iN = m.G1
	if iN == 2 {
		goto cA
	}
	cP = eo
cB:
	iU = m.G1
	if iU == 0 {
		goto cC
	}
	bC = cO
	bD = ep
cD:
	iW = m.G1
	eq = 0
	if base.B2i32(iW == eq)|base.B2i32(cP == eq) != 0 {
		goto cE
	}
	bE = bC
cF:
	iZ = m.G1
	if iZ == 0 {
		goto cG
	}
	cQ = bE
cH:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(cP == 1) != 0 {
		goto cI
	}
cJ:
	i6 = m.G1
	if i6 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jg = m.G1
	if jg == 1 {
		i = f
		j = e
		k = bA
		l = E
		n = d
		s = B
		o = N
		p = g
		q = u
		r = 3
		goto a
	}
	bF = ew
	goto am
cy:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 12
	iJ = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(cN)))
	iL = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aB = iK
	cO = iM
	ep = iL
	goto cz
w:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ev
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aB
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = bD
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	ew = 0
	goto v
cA:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	cP = iT
	goto cB
cC:
	iV = m.G0
	bB = iV - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = cO
	bC = bB + 12
	bD = bB
	goto cD
cE:
	er = 0
	m.StepsLeft = b - 1
	iX = Fn9827(m, aB, bC, er)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		eu = bC
		ev = er
		goto w
	}
	bE = iX
	goto cF
cG:
	if !(0 <= bE) {
		i3 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
		cQ = i3
		goto cH
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+1)))
	if i0&4064 != 0 {
		goto cL
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	es = i1
cM:
	i2 = *(*int32)(unsafe.Add(a, uint32(es+bE<<2)))
	m.G0 = bD + 16
	ew = i2
	goto v
cL:
	es = aB + 16
	goto cM
cI:
	m.StepsLeft = b - 1
	Fn9828(m, aB, cQ)
	a = m.M
	b = m.StepsLeft
	et = 1
	i5 = m.G1
	if i5 == et {
		eu = cQ
		ev = et
		goto w
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ji = m.G1
	if ji == 2 {
		goto cN
	}
	bG = bF
cO:
	jp = m.G1
	jq = m.G1
	if jq == 2 {
		goto cP
	}
	ex = 0
cQ:
	if base.B2i32(jp == 0)|base.B2i32(ex == 0) != 0 {
		goto cR
	}
	eA = bG
cS:
	jz = m.G1
	if jz == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jK = m.G1
	if jK == 1 {
		i = f
		j = e
		k = bA
		l = bF
		n = d
		s = B
		o = N
		p = g
		q = u
		r = 4
		goto a
	}
	F = eC
	goto ao
cN:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	bG = jo
	goto cO
cU:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ey
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	eB = 4
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + eB
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = bG
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + eB
	eC = 0
	goto x
cP:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	ex = jw
	goto cQ
cR:
	ey = 0
	ez = 1
	m.StepsLeft = b - 1
	jx = Fn7569(m, bG, ey, ez)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == ez {
		goto cU
	}
	eA = jx
	goto cS
cT:
	eC = eA
	goto x
ap:
	jM = base.B2i32(F == 0)
	if F == 0 {
		b7 = jM
		y = F
		am = B
		R = N
		S = u
		goto k
	}
	eD = F & 3
	if eD != 0 {
		b7 = eD
		y = F
		am = B
		R = N
		S = u
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	jN = base.B2i32(eE&31 != 15)
	if eE&31 != 15 {
		b7 = jN
		y = F
		am = B
		R = N
		S = u
		goto k
	}
	eF = *(*int32)(unsafe.Add(a, uint32(F+16)))
	eG = base.B2i32(eF == 3)
	if eF == 3 {
		fQ = eG
		dq = F
		hd = B
		fR = N
		fS = u
		goto a7
	}
	v = f
	x = e
	K = eG
	L = F
	c = d
	A = base.I64_extend_i32_u(F)
	H = N
	t = g
	z = u
	goto b
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(bH+16)))
	bI = cS & -2
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 27866096 {
		eW = bI
		a8 = bH
		cY = cS
		goto ay
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bI+52)))
	if cT != 0 {
		bI = cT
		goto cV
	}
	eI = cT
	eJ = cS
	goto as
at:
	cU = 0
	jQ = m.G1
	if jQ == 2 {
		goto cW
	}
	bK = aK
	cV = 3489
	cW = cU
	cX = cU
cX:
	jZ = m.G1
	j0 = m.G1
	if j0 == 2 {
		goto cY
	}
	eK = cU
cZ:
	if base.B2i32(jZ == 0)|base.B2i32(eK == 0) != 0 {
		goto c0
	}
	eM = bK
c1:
	j9 = m.G1
	if j9 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kj = m.G1
	if kj == 1 {
		i = f
		j = e
		k = aJ
		l = aK
		n = d
		s = B
		o = aa
		p = g
		q = u
		r = 5
		goto a
	}
	bM = eN
	goto au
cW:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 16
	jU = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	jW = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = jV
	cV = jW
	cW = jX
	cX = jY
	goto cX
c3:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = cX
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	eN = 0
	goto y
cY:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	eK = j6
	goto cZ
c0:
	eL = 1
	m.StepsLeft = b - 1
	j7 = Fn10805(m, bK, cV, cW, cX, eL)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == eL {
		goto c3
	}
	eM = j7
	goto c1
c2:
	eN = eM
	goto y
av:
	kl = m.G1
	if kl == 2 {
		goto c4
	}
	bN = bM
c5:
	ks = m.G1
	kt = m.G1
	if kt == 2 {
		goto c6
	}
	eO = 0
c7:
	if base.B2i32(ks == 0)|base.B2i32(eO == 0) != 0 {
		goto c8
	}
	eR = bN
c9:
	kC = m.G1
	if kC == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kN = m.G1
	if kN == 1 {
		i = f
		j = e
		k = aJ
		l = bM
		n = d
		s = B
		o = aa
		p = g
		q = u
		r = 6
		goto a
	}
	O = eT
	goto aw
c4:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bN = kr
	goto c5
db:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = eP
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	eS = 4
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + eS
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = bN
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + eS
	eT = 0
	goto z
c6:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	eO = kz
	goto c7
c8:
	eP = 0
	eQ = 1
	m.StepsLeft = b - 1
	kA = Fn7569(m, bN, eP, eQ)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == eQ {
		goto db
	}
	eR = kA
	goto c9
da:
	eT = eR
	goto z
ax:
	if O == 0 {
		ao = O
		goto m
	}
	if O&3 != 0 {
		ao = O
		goto m
	}
	kP = *(*int32)(unsafe.Add(a, uint32(O)))
	if kP&31 != 15 {
		ao = O
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(O+16)))
	kQ = base.B2i32(eU != 3)
	if eU != 3 {
		ag = kQ
		X = O
		an = B
		ah = aa
		ai = u
		goto d
	}
	kR = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ao = kR
m:
	eV = base.B2i32(ao&1 == 0)
	if ao&1 == 0 {
		gd = eV
		w = ao
		aI = B
		as = aa
		D = u
		goto bm
	}
	v = f
	x = e
	K = eV
	L = ao
	c = d
	A = base.I64_extend_i32_s(ao)
	H = aa
	t = g
	z = u
	goto b
az:
	eX = a8 + 20
	eY = cY & 1
	if eY != 0 {
		goto dc
	}
	kT = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = kT
dd:
	a9 = eZ
	ba = eY
	goto aA
dc:
	eZ = eX
	goto dd
aB:
	m.StepsLeft = b - 1
	kV = Fn10260(m, a8)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		i = f
		j = e
		k = a9
		l = a8
		n = d
		s = B
		o = ba
		p = g
		q = u
		r = 7
		goto a
	}
	e0 = kV
	goto aC
aD:
	g7 = *(*int64)(unsafe.Add(a, uint32(a9)))
	bO = base.B2i32(g7&1 == 0)
	cz = g7
	goto aE
aF:
	if bO != 0 {
		fd = bO
		d3 = cz
		goto aJ
	}
	cA = cz >> 1
	e1 = base.B2i32(2147483647 < uint64(cA+1073741824))
	if e1 != 0 {
		cZ = e1
		bm = cA
		goto aG
	}
	e2 = 1
	aC = base.I32_wrap_i64(cA)<<(uint(e2)%32) | e2
	Y = cA
	goto t
aH:
	e3 = 0
	k0 = m.G1
	if k0 == 2 {
		goto de
	}
	aH = bm
	e4 = e3
	g8 = 0
df:
	k6 = m.G1
	if k6 == 2 {
		goto dg
	}
	e5 = e3
dh:
	ld = m.G1
	if ld == 0 {
		goto di
	}
	bP = e4
	ax = g8
dj:
	lf = m.G1
	e7 = 0
	if base.B2i32(lf == e7)|base.B2i32(e5 == e7) != 0 {
		goto dk
	}
	ab = bP
dl:
	li = m.G1
	if li == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	lu = m.G1
	if lu == 1 {
		i = f
		j = e
		k = a9
		l = cZ
		n = d
		s = bm
		o = ba
		p = g
		q = u
		r = 8
		goto a
	}
	c3 = c2
	goto aI
de:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 20
	k4 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(k4)))
	qF = *(*int64)(unsafe.Add(a, uint32(c0)))
	qG = *(*int64)(unsafe.Add(a, uint32(c0)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	aH = qF
	e4 = k5
	g8 = qG
	goto df
dn:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = aH
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(c1)+12)) = ax
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 20
	c2 = 0
	goto n
dg:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	e5 = lc
	goto dh
di:
	if !(uint64(aH+1073741824) <= 2147483647) {
		g9 = aH >> 63
		le = *(*int32)(unsafe.Add(a, _consts[63]))
		bP = le
		ax = g9 ^ aH - g9
		goto dj
	}
	e6 = 1
	c2 = base.I32_wrap_i64(aH)<<(uint(e6)%32) | e6
	goto n
dk:
	e8 = 1
	m.StepsLeft = b - 1
	lg = Fn4117(m, bP, 2, e8)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == e8 {
		goto dn
	}
	ab = lg
	goto dl
dm:
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e9&16384 != 0 {
		goto do
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	*(*int64)(unsafe.Add(a, uint32(lj))) = ax
	if 4294967296 <= uint64(ax) {
		goto dp
	}
	fc = base.B2i32(base.I32_wrap_i64(ax) != 0)
dq:
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = fc
dr:
	if aH < 0 {
		goto ds
	}
dt:
	c2 = ab
	goto n
do:
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = ax
	if base.I32_wrap_i64(ax) != 0 {
		goto du
	}
	fa = 0
dv:
	if 4294967296 <= uint64(ax) {
		goto dw
	}
	fb = fa
dx:
	*(*int32)(unsafe.Add(a, uint32(ab))) = e9&-16744449 | fb
	goto dr
du:
	fa = 32768
	goto dv
dw:
	fb = 65536
	goto dx
dp:
	fc = 2
	goto dq
ds:
	lk = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = lk & -8193
	goto dt
aK:
	fe = fd
	goto aL
aM:
	bQ = a9
	goto aN
aO:
	if bQ != 0 {
		fi = bQ
		fj = ba
		fk = u
		goto A
	}
	c4 = aC >> 1
	ff = 1000000000
	bR = base.I32_div_s(c4, ff)
	bS = bR * ff
	fg = base.B2i32(c4 != bS)
	if c4 != bS {
		fi = fg
		fj = bR
		fk = bS
		goto A
	}
	fh = 1
	fu = fg
	V = bR
	bd = bS
	Q = bR<<(uint(fh)%32) | fh
	goto aS
A:
	c5 = fi
	c6 = fj
	c7 = fk
	goto aP
aQ:
	c8 = 0
	lA = m.G1
	if lA == 2 {
		goto dy
	}
	P = aC
	ap = 2000000001
	fl = c8
	fm = c8
dz:
	lJ = m.G1
	if lJ == 2 {
		goto dA
	}
	bb = c8
dB:
	lQ = m.G1
	if lQ == 0 {
		goto dC
	}
	bU = fl
	bV = fm
dD:
	lS = m.G1
	if lS == 0 {
		goto dE
	}
	da = bU
dF:
	lT = m.G1
	fq = 0
	if base.B2i32(lT == fq)|base.B2i32(bb == fq) != 0 {
		goto dG
	}
	db = ap
dH:
	lW = m.G1
	if lW == 0 {
		df = db
		goto B
	}
	U = db
	bW = da
o:
	lX = m.G1
	if lX != 0 {
		goto dI
	}
	bc = base.B2i32(U == 0)
dJ:
	lY = m.G1
	if lY == 0 {
		goto dK
	}
	bX = U
dL:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(bb == 1) != 0 {
		goto dM
	}
	dd = bX
dN:
	l5 = m.G1
	if l5 == 0 {
		df = dd
		goto B
	}
	aD = dd
p:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(bb == 2) != 0 {
		goto dO
	}
	de = P
dP:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(bb == 3) != 0 {
		goto dQ
	}
	fr = aD
dR:
	df = fr
B:
	mc = m.G1
	if mc == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mm = m.G1
	if mm == 1 {
		i = f
		j = e
		k = c5
		l = aC
		n = d
		s = Y
		o = c6
		p = g
		q = c7
		r = 9
		goto a
	}
	ft = fs
	goto aR
dy:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 16
	lE = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lE)))
	lF = *(*int32)(unsafe.Add(a, uint32(bT)))
	lG = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	P = lF
	ap = lI
	fl = lG
	fm = lH
	goto dz
i:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = b1
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = bV
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 16
	fs = 0
	goto C
dA:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	bb = lP
	goto dB
dC:
	lR = m.G0
	c9 = lR - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = ap
	bU = base.B2i32(P == 0)
	bV = c9
	goto dD
dE:
	if bU != 0 {
		U = ap
		bW = bU
		goto o
	}
	fn = P & 3
	if fn != 0 {
		U = ap
		bW = fn
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(P)))
	fp = base.B2i32(fo&31 != 14)
	if fo&31 != 14 {
		U = ap
		bW = fp
		goto o
	}
	da = fp
	goto dF
dG:
	m.StepsLeft = b - 1
	lU = Fn4427(m, P, ap)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		bY = P
		bZ = ap
		b0 = da
		b1 = 0
		goto i
	}
	db = lU
	goto dH
dI:
	bc = bW
	goto dJ
dK:
	if bc != 0 {
		aD = U
		goto p
	}
	if U&3 != 0 {
		aD = U
		goto p
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if lZ&31 != 4 {
		aD = U
		goto p
	}
	bX = bV + 12
	goto dL
dM:
	dc = 1
	m.StepsLeft = b - 1
	l3 = Fn10891(m, P, 3729, dc, bX)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == dc {
		bY = P
		bZ = bX
		b0 = bc
		b1 = dc
		goto i
	}
	dd = l3
	goto dN
dO:
	m.StepsLeft = b - 1
	l7 = Fn7559(m, P, 15, 25241405, 25220910)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		bY = P
		bZ = aD
		b0 = bc
		b1 = 2
		goto i
	}
	de = l7
	goto dP
dQ:
	m.StepsLeft = b - 1
	ma = Fn8566(m, de, aD)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		bY = de
		bZ = aD
		b0 = bc
		b1 = 3
		goto i
	}
	fr = ma
	goto dR
dS:
	m.G0 = bV + 16
	fs = df
	goto C
aT:
	dg = fu
	goto aU
aV:
	if dg != 0 {
		C = Q
		goto q
	}
	if Q&3 != 0 {
		C = Q
		goto q
	}
	mp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if mp&31 != 15 {
		C = Q
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	mq = base.B2i32(fv != 3)
	if fv != 3 {
		ac = mq
		W = Q
		al = Y
		ad = V
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	C = mr
q:
	fw = 0
	fx = base.B2i32(C&1 == fw)
	if fx == fw {
		goto dT
	}
	ms = base.B2i32(C == 0)
	if C == 0 {
		ac = ms
		W = C
		al = Y
		ad = V
		goto c
	}
	fy = C & 2
	if fy != 0 {
		ac = fy
		W = C
		al = Y
		ad = V
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(C)))
	fA = base.B2i32(fz&31 != 10)
	if fz&31 != 10 {
		ac = fA
		W = C
		al = Y
		ad = V
		goto c
	}
	dh = fA
	G = C
	goto aW
dT:
	aO = fx
	bf = C
	a1 = base.I64_extend_i32_s(C)
	aP = V
	goto g
aX:
	di = 0
	mu = m.G1
	if mu == 2 {
		goto dU
	}
	b3 = G
	aL = di
	fB = di
dV:
	mC = m.G1
	if mC == 2 {
		goto dW
	}
	fC = di
dX:
	mJ = m.G1
	if mJ == 0 {
		goto dY
	}
	aM = fB
dZ:
	mL = m.G1
	fE = 0
	if base.B2i32(mL == fE)|base.B2i32(fC == fE) != 0 {
		goto d0
	}
	aq = b3
d1:
	mO = m.G1
	if mO == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m2 = m.G1
	if m2 == 1 {
		i = f
		j = e
		k = dh
		l = G
		n = d
		s = Y
		o = V
		p = g
		q = bd
		r = 10
		goto a
	}
	b5 = fL
	goto aY
dU:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 12
	my = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(dj)))
	mA = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	b3 = mz
	aL = mB
	fB = mA
	goto dV
d3:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = b3
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = aM
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	fL = 0
	goto D
dW:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	fC = mI
	goto dX
dY:
	mK = m.G0
	fD = mK - 16
	m.G0 = fD
	aM = fD
	goto dZ
d0:
	m.StepsLeft = b - 1
	mM = Fn7566(m, b3)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto d3
	}
	aq = mM
	goto d1
d2:
	if aq&1 != 0 {
		goto d4
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fG&16384 == 0 {
		goto d5
	}
	dk = aq + 12
	fH = int32(uint32(fG)>>15) & 511
d6:
	b4 = dk
	dl = fH<<2 + dk
d7:
	be = dl
	dm = b4 - dl
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) <= uint32(b4) {
		goto d9
	}
	fI = 4
	fJ = be - fI
	mR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if mR == 0 {
		be = fJ
		dm = dm + fI
		goto d8
	}
d9:
	if be == b4 {
		goto ea
	}
	mS = *(*int32)(unsafe.Add(a, uint32(be-4)))
	fK = base.I32_clz(mS)
	if aL != 0 {
		goto eb
	}
ec:
	do = 0 - (dm + int32(uint32(fK)>>3))
E:
	m.G0 = aM + 16
	fL = do
	goto D
d4:
	fF = aq >> 31
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aq>>1 ^ fF - fF
	b4 = aM + 12
	dl = aM + 16
	goto d7
d5:
	mP = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	mQ = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	dk = mP
	fH = mQ
	goto d6
ea:
	dn = 0
	if aL == dn {
		do = dn
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	do = dn
	goto E
eb:
	*(*int32)(unsafe.Add(a, uint32(aL))) = fK & 7
	goto ec
aZ:
	m4 = base.B2i32(8 < uint32(b5))
	if 8 < uint32(b5) {
		ac = m4
		W = G
		al = Y
		ad = V
		goto c
	}
	b6 = d + 120
	bn = 1
	goto a0
a1:
	fM = 1
	m.StepsLeft = b - 1
	m6 = Fn4142(m, G, b6, fM, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == fM {
		i = f
		j = e
		k = b6
		l = G
		n = d
		s = bn
		o = V
		p = g
		q = bd
		r = 11
		goto a
	}
	aN = m6
	goto a2
a3:
	aE = aN + 1
	switch aE {
	case 0:
		goto ed
	case 1:
		aO = aN
		bf = G
		a1 = bn
		aP = aE
		goto g
	default:
	}
	m9 = base.B2i32(aN != 1)
	if aN != 1 {
		ac = m9
		W = G
		al = bn
		ad = aE
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(d)+120))
	fO = base.B2i32(4611686018427387903 < uint64(cC))
	if 4611686018427387903 < uint64(cC) {
		ac = fO
		W = G
		al = cC
		ad = aE
		goto c
	}
	hb = 1
	aO = fO
	bf = G
	a1 = cC<<(uint(hb)%64) | hb
	aP = aE
	goto g
ed:
	cB = *(*int64)(unsafe.Add(a, uint32(d)+120))
	fN = base.B2i32(4611686018427387904 < uint64(cB))
	if 4611686018427387904 < uint64(cB) {
		ac = fN
		W = G
		al = cB
		ad = aE
		goto c
	}
	ha = 1
	aO = fN
	bf = G
	a1 = ha - cB<<(uint(ha)%64)
	aP = aE
	goto g
a4:
	hc = al
	goto a5
a6:
	fP = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = fP
	nc = *(*int32)(unsafe.Add(a, uint32(fP)))
	v = f
	x = e
	K = aO
	L = nc
	c = d
	A = a1
	H = aP
	t = g
	z = bd
	goto b
a8:
	ne = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	fT = ne
	goto a9
ba:
	fU = 0
	fV = base.B2i32(y&1 == fU)
	if fV != fU {
		b8 = base.B2i32(y == 0)
		goto bb
	}
	v = f
	x = e
	K = fV
	L = y
	c = d
	A = base.I64_extend_i32_s(y)
	H = R
	t = g
	z = S
	goto b
bc:
	if b8 != 0 {
		ae = b8
		ay = am
		af = R
		goto e
	}
	fW = y & 2
	if fW != 0 {
		ae = fW
		ay = am
		af = R
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = base.B2i32(fX&31 != 10)
	if fX&31 != 10 {
		ae = fY
		ay = am
		af = R
		goto e
	}
	dr = fY
	goto bd
be:
	ds = 0
	ni = m.G1
	if ni == 2 {
		goto ee
	}
	b9 = y
	aQ = ds
	fZ = ds
ef:
	nq = m.G1
	if nq == 2 {
		goto eg
	}
	f0 = ds
eh:
	nx = m.G1
	if nx == 0 {
		goto ei
	}
	aR = fZ
ej:
	nz = m.G1
	f2 = 0
	if base.B2i32(nz == f2)|base.B2i32(f0 == f2) != 0 {
		goto ek
	}
	ar = b9
el:
	nC = m.G1
	if nC == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	nQ = m.G1
	if nQ == 1 {
		i = f
		j = e
		k = dr
		l = y
		n = d
		s = am
		o = R
		p = g
		q = S
		r = 12
		goto a
	}
	cb = f9
	goto bf
ee:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 12
	nm = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nm)))
	nn = *(*int32)(unsafe.Add(a, uint32(dt)))
	no = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	np = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	b9 = nn
	aQ = np
	fZ = no
	goto ef
en:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = 0
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = b9
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = aR
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 12
	f9 = 0
	goto F
eg:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	f0 = nw
	goto eh
ei:
	ny = m.G0
	f1 = ny - 16
	m.G0 = f1
	aR = f1
	goto ej
ek:
	m.StepsLeft = b - 1
	nA = Fn7566(m, b9)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		goto en
	}
	ar = nA
	goto el
em:
	if ar&1 != 0 {
		goto eo
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if f4&16384 == 0 {
		goto ep
	}
	du = ar + 12
	f5 = int32(uint32(f4)>>15) & 511
eq:
	ca = du
	dv = f5<<2 + du
er:
	bg = dv
	dw = ca - dv
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bg) <= uint32(ca) {
		goto et
	}
	f6 = 4
	f7 = bg - f6
	nF = *(*int32)(unsafe.Add(a, uint32(f7)))
	if nF == 0 {
		bg = f7
		dw = dw + f6
		goto es
	}
et:
	if bg == ca {
		goto eu
	}
	nG = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	f8 = base.I32_clz(nG)
	if aQ != 0 {
		goto ev
	}
ew:
	dy = 0 - (dw + int32(uint32(f8)>>3))
G:
	m.G0 = aR + 16
	f9 = dy
	goto F
eo:
	f3 = ar >> 31
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ar>>1 ^ f3 - f3
	ca = aR + 12
	dv = aR + 16
	goto er
ep:
	nD = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	nE = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	du = nD
	f5 = nE
	goto eq
eu:
	dx = 0
	if aQ == dx {
		dy = dx
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	dy = dx
	goto G
ev:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f8 & 7
	goto ew
bg:
	nS = base.B2i32(8 < uint32(cb))
	if 8 < uint32(cb) {
		ae = nS
		ay = am
		af = R
		goto e
	}
	cc = d + 120
	bo = 1
	goto bh
bi:
	ga = 1
	m.StepsLeft = b - 1
	nU = Fn4142(m, y, cc, ga, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == ga {
		i = f
		j = e
		k = cc
		l = y
		n = d
		s = bo
		o = R
		p = g
		q = S
		r = 13
		goto a
	}
	aS = nU
	goto bj
bk:
	aF = aS + 1
	switch aF {
	case 0:
		goto ex
	case 1:
		v = f
		x = e
		K = aS
		L = y
		c = d
		A = bo
		H = aF
		t = g
		z = S
		goto b
	default:
	}
	nX = base.B2i32(aS != 1)
	if aS != 1 {
		ae = nX
		ay = bo
		af = aF
		goto e
	}
	cE = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gc = base.B2i32(4611686018427387903 < uint64(cE))
	if 4611686018427387903 < uint64(cE) {
		ae = gc
		ay = cE
		af = aF
		goto e
	}
	hf = 1
	v = f
	x = e
	K = gc
	L = y
	c = d
	A = cE<<(uint(hf)%64) | hf
	H = aF
	t = g
	z = S
	goto b
ex:
	cD = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gb = base.B2i32(4611686018427387904 < uint64(cD))
	if 4611686018427387904 < uint64(cD) {
		ae = gb
		ay = cD
		af = aF
		goto e
	}
	he = 1
	v = f
	x = e
	K = gb
	L = y
	c = d
	A = he - cD<<(uint(he)%64)
	H = aF
	t = g
	z = S
	goto b
bl:
	v = f
	x = e
	K = ae
	L = y
	c = d
	A = base.I64_extend_i32_u(y)
	H = af
	t = g
	z = S
	goto b
bn:
	n0 = base.B2i32(w == 0)
	if w == 0 {
		ag = n0
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	ge = w & 2
	if ge != 0 {
		ag = ge
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(w)))
	gg = base.B2i32(gf&31 != 10)
	if gf&31 != 10 {
		ag = gg
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	dA = gg
	goto bo
bp:
	dB = 0
	n2 = m.G1
	if n2 == 2 {
		goto ey
	}
	cd = w
	aT = dB
	gh = dB
ez:
	oa = m.G1
	if oa == 2 {
		goto eA
	}
	gi = dB
eB:
	oh = m.G1
	if oh == 0 {
		goto eC
	}
	aU = gh
eD:
	oj = m.G1
	gk = 0
	if base.B2i32(oj == gk)|base.B2i32(gi == gk) != 0 {
		goto eE
	}
	at = cd
eF:
	om = m.G1
	if om == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oA = m.G1
	if oA == 1 {
		i = f
		j = e
		k = dA
		l = w
		n = d
		s = aI
		o = as
		p = g
		q = D
		r = 14
		goto a
	}
	cf = gs
	goto bq
ey:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 12
	n6 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	n8 = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	n9 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	cd = n7
	aT = n9
	gh = n8
	goto ez
eH:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = 0
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = cd
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = aU
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 12
	gs = 0
	goto H
eA:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	gi = og
	goto eB
eC:
	oi = m.G0
	gj = oi - 16
	m.G0 = gj
	aU = gj
	goto eD
eE:
	m.StepsLeft = b - 1
	ok = Fn7566(m, cd)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		goto eH
	}
	at = ok
	goto eF
eG:
	if at&1 != 0 {
		goto eI
	}
	gm = *(*int32)(unsafe.Add(a, uint32(at)))
	if gm&16384 == 0 {
		goto eJ
	}
	dD = at + 12
	gn = int32(uint32(gm)>>15) & 511
eK:
	ce = dD
	dE = gn<<2 + dD
eL:
	bh = dE
	dF = ce - dE
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bh) <= uint32(ce) {
		goto eN
	}
	gp = 4
	gq = bh - gp
	op = *(*int32)(unsafe.Add(a, uint32(gq)))
	if op == 0 {
		bh = gq
		dF = dF + gp
		goto eM
	}
eN:
	if bh == ce {
		goto eO
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	gr = base.I32_clz(oq)
	if aT != 0 {
		goto eP
	}
eQ:
	dH = 0 - (dF + int32(uint32(gr)>>3))
I:
	m.G0 = aU + 16
	gs = dH
	goto H
eI:
	gl = at >> 31
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = at>>1 ^ gl - gl
	ce = aU + 12
	dE = aU + 16
	goto eL
eJ:
	on = *(*int32)(unsafe.Add(a, uint32(at+16)))
	oo = *(*int32)(unsafe.Add(a, uint32(at+12)))
	dD = on
	gn = oo
	goto eK
eO:
	dG = 0
	if aT == dG {
		dH = dG
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	dH = dG
	goto I
eP:
	*(*int32)(unsafe.Add(a, uint32(aT))) = gr & 7
	goto eQ
br:
	oC = base.B2i32(8 < uint32(cf))
	if 8 < uint32(cf) {
		ag = oC
		X = w
		an = aI
		ah = as
		ai = D
		goto d
	}
	cg = d + 120
	bp = 1
	goto bs
bt:
	gt = 1
	m.StepsLeft = b - 1
	oE = Fn4142(m, w, cg, gt, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == gt {
		i = f
		j = e
		k = cg
		l = w
		n = d
		s = bp
		o = as
		p = g
		q = D
		r = 15
		goto a
	}
	aV = oE
	goto bu
bv:
	aG = aV + 1
	switch aG {
	case 0:
		goto eR
	case 1:
		v = f
		x = e
		K = aV
		L = w
		c = d
		A = bp
		H = aG
		t = g
		z = D
		goto b
	default:
	}
	oH = base.B2i32(aV != 1)
	if aV != 1 {
		ag = oH
		X = w
		an = bp
		ah = aG
		ai = D
		goto d
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gv = base.B2i32(4611686018427387903 < uint64(cG))
	if 4611686018427387903 < uint64(cG) {
		ag = gv
		X = w
		an = cG
		ah = aG
		ai = D
		goto d
	}
	hh = 1
	v = f
	x = e
	K = gv
	L = w
	c = d
	A = cG<<(uint(hh)%64) | hh
	H = aG
	t = g
	z = D
	goto b
eR:
	cF = *(*int64)(unsafe.Add(a, uint32(d)+120))
	gu = base.B2i32(4611686018427387904 < uint64(cF))
	if 4611686018427387904 < uint64(cF) {
		ag = gu
		X = w
		an = cF
		ah = aG
		ai = D
		goto d
	}
	hg = 1
	v = f
	x = e
	K = gu
	L = w
	c = d
	A = hg - cF<<(uint(hg)%64)
	H = aG
	t = g
	z = D
	goto b
bw:
	hi = an
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	qH = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = qH
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	ch = c + 32
	ci = c + 40
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn10270(m, v, t, ci, ch, x)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		i = v
		j = x
		k = ch
		l = ci
		n = c
		s = A
		o = H
		p = t
		q = z
		r = 16
		goto a
	}
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	hj = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hj
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = hj
	cj = c + 24
	ck = c + 72
	aj = c + 16
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn10256(m, ck, cj, aj)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		i = v
		j = x
		k = cj
		l = ck
		n = c
		s = A
		o = aj
		p = t
		q = z
		r = 17
		goto a
	}
	goto bF
bG:
	hk = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = hk
	gw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	cl = base.B2i32(gw == 1)
	I = gw
	az = hk
	goto bH
bI:
	if cl != 0 {
		gS = cl
		gT = I
		a3 = az
		goto b3
	}
	dJ = base.B2i32(I == 0)
	goto bJ
bK:
	if dJ != 0 {
		au = I
		goto r
	}
	if I&3 != 0 {
		au = I
		goto r
	}
	oS = *(*int32)(unsafe.Add(a, uint32(I)))
	if oS&31 != 15 {
		au = I
		goto r
	}
	oT = *(*int32)(unsafe.Add(a, uint32(I+16)))
	gx = base.B2i32(oT == 3)
	if gx == 0 {
		goto eS
	}
	oU = *(*int32)(unsafe.Add(a, uint32(I+12)))
	au = oU
r:
	gy = 0
	gz = base.B2i32(au&1 == gy)
	if gz == gy {
		goto eT
	}
	cm = base.B2i32(au == 0)
	J = au
	goto bL
eS:
	hl = base.I64_extend_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hl
	aZ = gx
	a0 = I
	a2 = hl
	goto f
eT:
	hm = base.I64_extend_i32_s(au)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hm
	aZ = gz
	a0 = au
	a2 = hm
	goto f
bM:
	if cm != 0 {
		bj = cm
		bq = az
		goto h
	}
	gA = J & 2
	if gA != 0 {
		bj = gA
		bq = az
		goto h
	}
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	gC = base.B2i32(gB&31 != 10)
	if gB&31 != 10 {
		bj = gC
		bq = az
		goto h
	}
	dK = gC
	goto bN
bO:
	dL = 0
	oX = m.G1
	if oX == 2 {
		goto eU
	}
	cn = J
	aW = dL
	gD = dL
eV:
	o5 = m.G1
	if o5 == 2 {
		goto eW
	}
	gE = dL
eX:
	pc = m.G1
	if pc == 0 {
		goto eY
	}
	aX = gD
eZ:
	pe = m.G1
	gG = 0
	if base.B2i32(pe == gG)|base.B2i32(gE == gG) != 0 {
		goto e0
	}
	av = cn
e1:
	ph = m.G1
	if ph == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	pv = m.G1
	if pv == 1 {
		i = v
		j = x
		k = dK
		l = J
		n = c
		s = az
		o = aj
		p = t
		q = z
		r = 18
		goto a
	}
	cp = gN
	goto bP
eU:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 12
	o1 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(dM)))
	o3 = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	cn = o2
	aW = o4
	gD = o3
	goto eV
e3:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = 0
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cn
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = aX
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 12
	gN = 0
	goto J
eW:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	gE = pb
	goto eX
eY:
	pd = m.G0
	gF = pd - 16
	m.G0 = gF
	aX = gF
	goto eZ
e0:
	m.StepsLeft = b - 1
	pf = Fn7566(m, cn)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		goto e3
	}
	av = pf
	goto e1
e2:
	if av&1 != 0 {
		goto e4
	}
	gI = *(*int32)(unsafe.Add(a, uint32(av)))
	if gI&16384 == 0 {
		goto e5
	}
	dN = av + 12
	gJ = int32(uint32(gI)>>15) & 511
e6:
	co = dN
	dO = gJ<<2 + dN
e7:
	bi = dO
	dP = co - dO
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) <= uint32(co) {
		goto e9
	}
	gK = 4
	gL = bi - gK
	pk = *(*int32)(unsafe.Add(a, uint32(gL)))
	if pk == 0 {
		bi = gL
		dP = dP + gK
		goto e8
	}
e9:
	if bi == co {
		goto fa
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bi-4)))
	gM = base.I32_clz(pl)
	if aW != 0 {
		goto fb
	}
fc:
	dR = 0 - (dP + int32(uint32(gM)>>3))
K:
	m.G0 = aX + 16
	gN = dR
	goto J
e4:
	gH = av >> 31
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = av>>1 ^ gH - gH
	co = aX + 12
	dO = aX + 16
	goto e7
e5:
	pi = *(*int32)(unsafe.Add(a, uint32(av+16)))
	pj = *(*int32)(unsafe.Add(a, uint32(av+12)))
	dN = pi
	gJ = pj
	goto e6
fa:
	dQ = 0
	if aW == dQ {
		dR = dQ
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	dR = dQ
	goto K
fb:
	*(*int32)(unsafe.Add(a, uint32(aW))) = gM & 7
	goto fc
bQ:
	px = base.B2i32(8 < uint32(cp))
	if 8 < uint32(cp) {
		bj = px
		bq = az
		goto h
	}
	cq = c + 120
	cH = 1
	goto bR
bS:
	gO = 1
	m.StepsLeft = b - 1
	pz = Fn4142(m, J, cq, gO, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == gO {
		i = v
		j = x
		k = cq
		l = J
		n = c
		s = cH
		o = aj
		p = t
		q = z
		r = 19
		goto a
	}
	aY = pz
	goto bT
bU:
	switch aY + 1 {
	case 0:
		goto fd
	case 1:
		gR = aY
		d6 = cH
		goto L
	default:
	}
	pC = base.B2i32(aY != 1)
	if aY != 1 {
		dT = pC
		goto s
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	gQ = base.B2i32(4611686018427387903 < uint64(d5))
	if 4611686018427387903 < uint64(d5) {
		dT = gQ
		goto s
	}
	hp = 1
	hq = d5<<(uint(hp)%64) | hp
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hq
	aZ = gQ
	a0 = J
	a2 = hq
	goto f
L:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d6
	aZ = gR
	a0 = J
	a2 = d6
	goto f
s:
	gR = dT
	d6 = base.I64_extend_i32_u(J)
	goto L
fd:
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	gP = base.B2i32(4611686018427387904 < uint64(d4))
	if 4611686018427387904 < uint64(d4) {
		dT = gP
		goto s
	}
	hn = 1
	ho = hn - d4<<(uint(hn)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ho
	aZ = gP
	a0 = J
	a2 = ho
	goto f
bV:
	hr = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hr
	hs = hr
	goto bW
bX:
	qI = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = qI
	ht = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = ht
	cr = c + 8
	cs = c + 120
	d7 = ht
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn10257(m, cs, cr, c)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		i = v
		j = x
		k = cr
		l = cs
		n = c
		s = d7
		o = aj
		p = t
		q = z
		r = 20
		goto a
	}
	goto b0
b1:
	hu = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = hu
	hv = hu
	goto b2
b4:
	*(*int64)(unsafe.Add(a, uint32(t))) = a3
	gU = base.I32_wrap_i64(a3)
	ct = gU & 1
	aw = gU
	goto b5
b6:
	if ct != 0 {
		bk = ct
		goto l
	}
	pK = base.B2i32(aw == 0)
	if aw == 0 {
		bk = pK
		goto l
	}
	dU = aw & 2
	if dU != 0 {
		bk = dU
		goto l
	}
	dV = dU
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5546(m, x, aw)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		i = v
		j = x
		k = dV
		l = aw
		n = c
		s = a3
		o = aj
		p = t
		q = z
		r = 21
		goto a
	}
	goto b9
ca:
	pO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = pO
	pP = *(*int32)(unsafe.Add(a, _consts[86]))
	bl = pP
	goto cb
cc:
	gV = pQ
	goto cd
ce:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(h == 22) != 0 {
		goto fe
	}
	dW = bl
ff:
	pU = m.G1
	if pU == 0 {
		goto fg
	}
fh:
	cu = dW
	goto cf
fe:
	m.StepsLeft = b - 1
	pS = Fn9884(m, 25328086, 4)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		i = v
		j = bl
		k = bk
		l = aw
		n = c
		s = a3
		o = aj
		p = t
		q = z
		r = 22
		goto a
	}
	dW = pS
	goto ff
fg:
	*(*int32)(unsafe.Add(a, _consts[86])) = dW
	goto fh
cg:
	dX = 1
	dY = c + 120
	cv = t + 28
	goto ch
ci:
	pX = m.G1
	if pX == 2 {
		goto fi
	}
	cx = v
	dZ = cu
	d0 = 1
	d1 = dY
fj:
	p6 = m.G1
	p7 = m.G1
	if p7 == 2 {
		goto fk
	}
	gW = 0
fl:
	if base.B2i32(p6 == 0)|base.B2i32(gW == 0) != 0 {
		goto fm
	}
	gY = cx
fn:
	qg = m.G1
	if qg == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qq = m.G1
	if qq == 1 {
		i = v
		j = cu
		k = dX
		l = dY
		n = c
		s = a3
		o = aj
		p = cv
		q = z
		r = 23
		goto a
	}
	d2 = gZ
	goto cj
fi:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 16
	p1 = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(p1)))
	p2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	p3 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = p2
	dZ = p3
	d0 = p4
	d1 = p5
	goto fj
fp:
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = gX
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 4
	qm = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = d1
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 16
	gZ = 0
	goto M
fk:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	gW = qd
	goto fl
fm:
	gX = 0
	m.StepsLeft = b - 1
	qe = Fn10787(m, cx, dZ, d0, d1, 10, gX)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		goto fp
	}
	gY = qe
	goto fn
fo:
	gZ = gY
	goto M
ck:
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if d2&-3 != 0 {
		goto fq
	}
	g0 = 0
fr:
	if d2 != 10 {
		goto fs
	}
	g1 = 0
ft:
	qt = qs&63999 | g1
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(qt)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 108
	goto cl
fq:
	g0 = 512
	goto fr
fs:
	g1 = g0
	goto ft
cn:
	m.G0 = g3 + 128
	m.StepsLeft = b
	return g2
}
func Fn10437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, lb, lc, ld, le, lf, C, lg, lh, li, lj, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, aa, Z, d, dO, gC, L, N, aG, O, P, Q, R int32
	var S, lt, lu, lv, lw, lx, ly, lz, e, lA, lB, gD, c, lC, gE, bP int32
	var lD, lE, lF, lG, lH, bQ, lI, lJ, lK, lL, ab, aH, bd, gF, lM, lN int32
	var lO, lP, lQ, lR, lS, dP, lT, aI, lU, lV, gG, gH, gI, bR, bS, lW int32
	var dQ, gJ, lX, gK, lY, lZ, l3, gL, l4, gM, bT, bU, l5, l6, dR, l7 int32
	var gN, l8, l9, gO, gP, gQ, gR, ma, mb, mc, md, me, mf, bV, mg, mh int32
	var mi, gS, mj, bW, mk, bX, ml, mm, bY, mn, gT, mo, mp, mq, mr, ms int32
	var mt, mu, ac, mv, mw, mx, my, mz, mA, mB, gU, mC, gV, mD, mE, mF int32
	var gW, mG, mH, gX, gY, mI, mJ, mK, mL, mM, mN, gZ, mO, mP, mQ, mR int32
	var mS, g0, g1, mT, u, mU, g2, be, mV, bZ, mW, mX, mY, mZ, m0, b0 int32
	var m1, m2, m3, m4, ad, aJ, bf, g3, m5, m6, m7, m8, m9, na, nb, dS int32
	var nc, aK, nd, ne, g4, g5, g6, b1, b2, nf, dT, g7, ng, g8, nh, ni int32
	var nj, g9, nk, ha, b3, b4, nl, nm, dU, nn, hb, no, np, hc, hd, he int32
	var hf, nq, nr, ns, nt, nu, nv, b5, nw, nx, ny, hg, nz, b6, nA, hh int32
	var hi, hj, nB, hk, hl, dV, aL, nC, nD, nE, x, nF, hm, hn, dW, nG int32
	var dX, b7, dY, nH, nI, nJ, dZ, nK, d0, ho, hp, hq, hr, w, y, z int32
	var hs, ht, bg, A, ae, G, v, nL, hu, hv, hw, nM, hx, b8, b9, nN int32
	var hy, ca, nO, hz, nP, nQ, nR, nS, nT, nU, nV, af, nW, nX, nY, nZ int32
	var n0, n1, n2, hA, n3, hB, n4, n5, n6, hC, n7, n8, hD, hE, n9, oa int32
	var ob, oc, od, oe, hF, of, og, oh, oi, oj, hG, ok, D, ol, cb, om int32
	var hH, hI, d1, on, d2, oo, hJ, cc, d3, op, oq, or, aM, os, ap, ot int32
	var hK, hL, ou, ov, bh, hM, cd, ce, ow, d4, ox, oy, oz, oA, oB, hN int32
	var oC, oD, cf, hO, oE, oF, oG, oH, oI, oJ, oK, hP, oL, hQ, aq, hR int32
	var oM, oN, oO, hS, oP, oQ, d5, oR, hT, oS, oT, oU, oV, oW, oX, oY int32
	var hU, oZ, o0, o1, hV, o2, cg, o3, hW, o4, o5, o6, o7, o8, hX, o9 int32
	var pa, ar, hY, pb, pc, pd, pe, pf, pg, ph, hZ, pi, pj, d6, pk, pl int32
	var d7, pm, h0, h1, pn, po, h2, h3, pp, pq, pr, ps, pt, pu, pv, h4 int32
	var pw, px, py, h5, pz, d8, pA, ch, ci, pB, cj, pC, pD, pE, pF, pG int32
	var d9, pH, pI, pJ, bi, h6, h7, pK, pL, pM, pN, pO, pP, pQ, bj, pR int32
	var pS, h8, h9, as, ia, bk, pT, pU, pV, ib, pW, pX, ea, pY, ck, pZ int32
	var bl, p0, p1, ic, p2, cl, p3, id, p4, cm, p5, p6, p7, eb, p8, ec int32
	var p9, qa, qb, cn, co, cp, qc, qd, qe, qf, qg, qh, ed, qi, qj, qk int32
	var ie, ql, ee, qm, ig, ef, qn, qo, ih, ag, ah, qp, ii, cq, qq, qr int32
	var qs, aN, qt, at, qu, ij, ik, qv, qw, bm, il, cr, cs, qx, eg, qy int32
	var qz, qA, qB, qC, im, qD, qE, ct, in, qF, qG, qH, qI, qJ, qK, qL int32
	var io, qM, ip, au, iq, qN, qO, qP, ir, qQ, qR, eh, qS, is, qT, qU int32
	var qV, qW, qX, qY, qZ, it, q0, q1, q2, iu, q3, cu, q4, iv, q5, q6 int32
	var q7, q8, q9, iw, ra, rb, av, ix, rc, rd, re, rf, rg, rh, ri, iy int32
	var rj, rk, ei, rl, rm, ej, rn, iz, iA, ro, rp, iB, iC, rq, rr, rs int32
	var rt, ru, rv, rw, iD, rx, ry, rz, iE, rA, ek, rB, bn, cv, rC, cw int32
	var rD, rE, rF, rG, rH, el, rI, rJ, rK, bo, iF, iG, rL, rM, rN, rO int32
	var rP, rQ, rR, bp, rS, rT, iH, iI, aw, iJ, bq, rU, rV, rW, iK, rX int32
	var rY, em, rZ, cx, r0, br, r1, r2, iL, r3, cy, r4, iM, r5, cz, r6 int32
	var r7, r8, en, r9, eo, sa, sb, sc, cA, cB, cC, sd, se, sf, sg, sh int32
	var si, ep, sj, sk, sl, iN, sm, eq, sn, iO, iP, cD, so, iQ, sp, iR int32
	var iS, er, es, et, sq, eu, cE, sr, cF, ss, st, su, sv, sw, ev, sx int32
	var sy, sz, bs, iT, iU, sA, sB, sC, sD, sE, sF, sG, bt, sH, sI, iV int32
	var iW, ax, iX, bu, sJ, sK, sL, iY, sM, sN, ew, sO, cG, sP, bv, sQ int32
	var sR, iZ, sS, cH, sT, i0, sU, cI, sV, sW, sX, ex, sY, ey, sZ, s0 int32
	var s1, cJ, cK, cL, s2, s3, s4, s5, s6, s7, ez, s8, s9, ta, i1, tb int32
	var i2, ay, eA, B, H, I, tc, td, te, E, ai, tf, i3, tg, th, ti int32
	var cM, tj, i4, bw, tk, cN, tl, tm, tn, to, tp, bx, tq, tr, ts, tt int32
	var tu, eB, cO, i5, eC, i6, tv, tw, tx, ty, tz, tA, tB, eD, tC, i7 int32
	var eE, eF, eG, tD, i8, tE, tF, aO, tG, i9, tH, tI, ja, eH, tJ, jb int32
	var tK, tL, jc, jd, je, tM, tN, tO, tP, tQ, tR, by, tS, tT, tU, jf int32
	var tV, cP, tW, tX, bz, tY, jg, tZ, t0, t1, t2, t3, eI, t4, t5, t6 int32
	var eJ, eK, jh, t7, t8, t9, ua, ub, uc, ud, eL, ue, uf, bA, ug, cQ int32
	var cR, uh, ji, ui, uj, jj, uk, cS, ul, eM, um, un, jk, uo, jl, jm int32
	var up, uq, ur, us, ut, uu, eN, uv, uw, ux, jn, uy, cT, uz, uA, uB int32
	var uC, uD, uE, uF, uG, eO, uH, uI, uJ, uK, uL, uM, uN, uO, jo, uP int32
	var uQ, uR, uS, uT, uU, uV, jp, uW, uX, uY, uZ, u0, u1, u2, aj, bB int32
	var aP, u3, cU, u4, u5, u6, cV, u7, jq, jr, js, jt, ju, u8, u9, va int32
	var vb, jv, jw, vc, vd, jx, jy, jz, jA, jB, jC, eP, eQ, eR, eS, eT int32
	var eU, eV, ve, bC, jD, jE, eW, eX, eY, eZ, e0, cW, vf, vg, vh, jF int32
	var cX, e1, e2, aQ, az, e3, e4, e5, e6, T, e7, e8, e9, fa, vi, aR int32
	var aS, U, ak, V, W, X, Y, vj, vk, vl, cY, vm, vn, vo, vp, vq int32
	var cZ, vr, vs, vt, vu, al, aT, bD, jG, vv, vw, vx, vy, vz, vA, vB int32
	var fb, vC, aU, vD, vE, jH, jI, jJ, c0, c1, vF, fc, jK, vG, jL, vH int32
	var vI, vJ, jM, vK, jN, c2, c3, vL, vM, fd, vN, jO, vO, vP, jP, jQ int32
	var jR, jS, vQ, vR, vS, vT, vU, vV, c4, vW, vX, vY, jT, vZ, c5, v0 int32
	var v1, v2, v3, v4, c6, aV, am, an, v5, v6, v7, aA, v8, c7, v9, wa int32
	var wb, wc, wd, c8, we, wf, wg, wh, ao, aW, bE, jU, wi, wj, wk, wl int32
	var wm, wn, wo, fe, wp, aX, wq, wr, jV, jW, jX, c9, da, ws, ff, jY int32
	var wt, jZ, wu, wv, ww, j0, wx, j1, db, dc, wy, wz, fg, wA, j2, wB int32
	var wC, j3, j4, j5, j6, wD, wE, wF, wG, wH, wI, dd, wJ, wK, wL, j7 int32
	var wM, fh, wN, aY, wO, bF, wP, j8, wQ, aZ, wR, wS, wT, wU, wV, a0 int32
	var wW, wX, wY, wZ, w0, w1, J, j9, fi, ka, kb, kc, w2, w3, w4, w5 int32
	var w6, w7, w8, kd, w9, xa, xb, ke, kf, kg, xc, fj, kh, fk, xd, ki int32
	var kj, de, bG, fl, kk, xe, xf, xg, fm, xh, kl, xi, xj, xk, km, kn int32
	var xl, fn, ko, xm, xn, xo, kp, xp, xq, xr, xs, xt, xu, xv, xw, a1 int32
	var xx, xy, xz, xA, xB, xC, df, xD, xE, xF, dg, fo, xG, aB, kq, bH int32
	var kr, dh, di, dj, dk, dl, dm, dn, xH, xI, xJ, a2, a3, xK, xL, xM int32
	var ks, xN, xO, xP, do, xQ, kt, ku, xR, xS, fp, kv, fq, xT, xU, dp int32
	var xV, xW, dq, xX, xY, xZ, dr, x0, kw, kx, x1, x2, fr, ky, kz, x3 int32
	var kA, x4, kB, fs, ft, kC, x5, kD, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, x6, x7, ds, x8, x9, ya, kE, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, yb, yc, dt, yd, ye, yf, kF, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, yg, yh, du, yi, yj, yk, fY, dv, aC, a4, aD, a5 int32
	var a6, a7, a8, a9, ba, yl, dw, ym, dx, yn, yo, yp, yq, yr, bI, ys int32
	var yt, yu, yv, yw, fZ, dy, kG, f0, kH, yx, yy, yz, yA, yB, yC, yD int32
	var f1, yE, kI, f2, f3, f4, yF, kJ, yG, yH, bb, yI, kK, yJ, yK, kL int32
	var f5, yL, kM, yM, yN, kN, kO, kP, yO, yP, yQ, yR, yS, yT, bJ, yU int32
	var yV, yW, kQ, yX, dz, yY, yZ, bK, y0, kR, y1, y2, y3, y4, y5, f6 int32
	var y6, y7, y8, f7, f8, kS, y9, za, zb, zc, zd, ze, zf, f9, zg, zh int32
	var bL, zi, dA, dB, zj, kT, zk, zl, kU, zm, dC, zn, ga, zo, zp, kV int32
	var zq, kW, kX, zr, zs, zt, zu, zv, zw, gb, zx, zy, zz, kY, zA, dD int32
	var zB, zC, zD, zE, zF, zG, zH, zI, gc, zJ, zK, zL, zM, zN, zO, zP int32
	var zQ, kZ, zR, zS, zT, zU, zV, zW, zX, k0, zY, zZ, z0, z1, z2, z3 int32
	var z4, k1, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, z5, z6, dE, z7 int32
	var z8, z9, gn, dF, gp, dG, aE, dH, gq, gr, gs, gt, gu, gv, gw, Aa int32
	var k2, Ab, Ac, Ad, Ae, Af, dI, Ag, Ah, Ai, Aj, bc, gx, gy, gz, Ak int32
	var Al, Am, An, Ao, Ap, Aq, bM, Ar, k3, As, At, aF, Au, k4, Av, Aw int32
	var k5, Ax, Ay, k6, Az, AA, dJ, AB, AC, AD, k7, AE, dK, dL, dM, AF int32
	var AG, AH, AI, AJ, AK, dN, AL, AM, AN, k8, AO, gA, AP, AQ, AR, AS int32
	var AT, AU, AV, AW, AX, gB, AY, AZ, A0, A1, A2, A3, A4, A5, k9, A6 int32
	var A7, A8, A9, Ba, Bb, Bc, la, Bd, Be, Bf, Bg, Bh, Bi, Bj, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, Bk, Bl, Bm, Bn int32
	var Bo, Bp, F, Bq, Br, Bs int32
	var bN, bO int64
	K = 0
	lb = m.G1
	if lb == 2 {
		goto Z
	}
	aa = l0
	Z = l1
	d = l2
	dO = K
	gC = K
	L = K
	N = K
	aG = K
	O = K
	P = K
	Q = K
	R = K
	S = K
aa:
	lt = m.G1
	if lt == 2 {
		goto ab
	}
	e = K
ac:
	lA = m.G1
	if lA == 0 {
		goto ad
	}
	c = gC
ae:
	lC = m.G1
	gE = 0
	if base.B2i32(lC == gE)|base.B2i32(e == gE) != 0 {
		goto af
	}
	bW = dO
ag:
	mk = m.G1
	if mk == 0 {
		goto ah
	}
	bX = bW
ai:
	ml = m.G1
	if ml == 0 {
		goto aj
	}
	bY = bX
ak:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(e == 1) != 0 {
		goto al
	}
	u = aG
am:
	mU = m.G1
	if mU == 0 {
		goto an
	}
	be = bY
ao:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(e == 2) != 0 {
		goto ap
	}
	b6 = aa
aq:
	nA = m.G1
	if nA == 0 {
		goto ar
	}
	dV = b6
	aL = Z
as:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(e == 3) != 0 {
		goto at
	}
	x = dV
au:
	nF = m.G1
	if nF == 0 {
		goto av
	}
	b7 = aL
	dY = be
aw:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(e == 4) != 0 {
		goto ax
	}
	dZ = b7
ay:
	nK = m.G1
	if nK == 0 {
		goto az
	}
	ho = dZ
	hp = P
	hq = Q
	hr = R
	w = S
aA:
	y = x
	z = ho
	hs = dY
	ht = L
	bg = N
	A = O
	ae = hp
	G = hq
	v = hr
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = m.G1
	if nL == 0 {
		goto aC
	}
	b8 = hs
	b9 = ht
aD:
	nN = m.G1
	if nN == 0 {
		goto aE
	}
	ca = b8
aF:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 5) != 0 {
		goto aG
	}
	D = b9
aH:
	ol = m.G1
	if ol != 0 {
		goto aI
	}
	cb = base.B2i32(D == 2)
aJ:
	om = m.G1
	if om == 0 {
		goto aK
	}
	cc = cb
	d3 = bg
aL:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(e == 6) != 0 {
		goto aM
	}
	aM = cc
aN:
	os = m.G1
	if os != 0 {
		goto aO
	}
	ap = base.B2i32(aM < 0)
aP:
	ot = m.G1
	if ot == 0 {
		goto aQ
	}
	cd = aM
	ce = ae
aR:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(e == 7) != 0 {
		goto aS
	}
	cg = cd
aT:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(e == 8) != 0 {
		goto aU
	}
	d8 = cg
aV:
	pA = m.G1
	if pA == 0 {
		goto aW
	}
	ch = d8
	ci = ce
aX:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(e == 9) != 0 {
		goto aY
	}
	ee = ch
aZ:
	qm = m.G1
	if qm == 0 {
		ag = ee
		ah = ci
		goto a0
	}
	ig = ee
	ef = ci
a1:
	qn = m.G1
	if qn == 0 {
		goto a2
	}
	ih = ig
a3:
	ag = ih
	ah = ef
a0:
	qp = m.G1
	if qp == 0 {
		goto a4
	}
	cq = D
a5:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(e == 10) != 0 {
		goto a6
	}
	aN = cq
a7:
	qt = m.G1
	if qt != 0 {
		goto a8
	}
	at = base.B2i32(aN < 0)
a9:
	qu = m.G1
	if qu == 0 {
		goto ba
	}
	cr = aN
	cs = G
bb:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 11) != 0 {
		goto bc
	}
	cu = cr
bd:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(e == 12) != 0 {
		goto be
	}
	ek = cu
bf:
	rB = m.G1
	if rB == 0 {
		goto bg
	}
	bn = ek
	cv = cs
bh:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(e == 13) != 0 {
		goto bi
	}
	eq = at
bj:
	sn = m.G1
	if sn == 0 {
		ay = ag
		eA = bn
		B = eq
		H = ah
		I = cv
		goto j
	}
	iO = bn
	iP = eq
	cD = cv
bk:
	so = m.G1
	if so == 0 {
		goto bl
	}
	iR = ag
	iS = iO
	er = iP
	es = ah
	et = cD
bm:
	sq = m.G1
	if sq == 0 {
		goto bn
	}
	eu = iR
	cE = iS
bo:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(e == 14) != 0 {
		goto bp
	}
	i2 = er
bq:
	ay = eu
	eA = cE
	B = i2
	H = es
	I = et
j:
	tc = m.G1
	if tc == 0 {
		goto br
	}
	E = eA
	ai = A
bs:
	tf = m.G1
	if ai != 0 {
		goto bt
	}
	i3 = 1
bu:
	if i3 != 0 {
		goto bv
	}
	aj = y
	bB = z
	aP = ay
bw:
	u3 = m.G1
	if u3 == 0 {
		goto bx
	}
	cU = ai
by:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(e == 19) != 0 {
		goto bz
	}
	cV = cU
bA:
	u7 = m.G1
	if u7 == 0 {
		goto bB
	}
	jy = aP
	jz = E
	jA = B
	jB = cV
	jC = v
bC:
	eP = aj
	eQ = bB
	eR = jy
	eS = jz
	eT = jA
	eU = jB
	eV = jC
bD:
	ve = m.G1
	if ve == 0 {
		goto bE
	}
	bC = eP
	jD = eQ
	jE = eR
	eW = eS
	eX = eT
	eY = eU
	eZ = H
	e0 = I
	cW = eV
bF:
	vf = m.G1
	if vf == 0 {
		goto bG
	}
	aQ = bC
	az = jD
	e3 = jE
	e4 = eW
	e5 = eX
	e6 = u
	T = eY
	e7 = eZ
	e8 = e0
	e9 = cW
	fa = w
k:
	vi = m.G1
	if vi == 0 {
		goto bH
	}
	aR = e3
	aS = e4
	U = e5
	ak = e6
	V = e7
	W = e8
	X = e9
	Y = fa
bI:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(e == 20) != 0 {
		goto bJ
	}
bK:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(e == 21) != 0 {
		goto bL
	}
	c5 = aQ
bM:
	v0 = m.G1
	if v0 == 0 {
		goto bN
	}
	c6 = c5
	aV = az
	am = aR
	an = aS
bO:
	v5 = m.G1
	if base.B2i32(v5 == 0)|base.B2i32(e == 22) != 0 {
		goto bP
	}
	aA = c6
bQ:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(e == 23) != 0 {
		goto bR
	}
	fh = ak
bS:
	wN = m.G1
	if wN != 0 {
		goto bT
	}
	aY = base.B2i32(fh == 0)
bU:
	wO = m.G1
	if wO == 0 {
		goto bV
	}
	bF = aV
bW:
	wP = m.G1
	if bF != 0 {
		goto bX
	}
	j8 = 1
bY:
	if j8 != 0 {
		goto bZ
	}
b0:
	xB = m.G1
	if xB == 0 {
		goto b1
	}
	df = aA
b2:
	xD = m.G1
	if base.B2i32(xD == 0)|base.B2i32(e == 25) != 0 {
		goto b3
	}
b4:
	xF = m.G1
	if xF == 0 {
		goto b5
	}
	dg = df
	fo = bF
b6:
	xG = m.G1
	if xG|dg == 0 {
		gn = dg
		dF = fo
		gp = d
		dG = am
		aE = c
		dH = an
		gq = U
		gr = aY
		gs = T
		gt = V
		gu = W
		gv = X
		gw = Y
		goto b7
	}
	aB = dg
	kq = fo
	bH = am
	kr = an
	dh = U
	di = aY
	dj = T
	dk = V
	dl = W
	dm = X
	dn = Y
b8:
	xH = m.G1
	if xH == 0 {
		goto b9
	}
	a2 = kq
	a3 = kr
ca:
	xK = m.G1
	if xK|a3 == 0 {
		goto cb
	}
	xM = m.G1
	if a2 != 0 {
		goto cc
	}
	ks = 1
cd:
	if ks != 0 {
		goto ce
	}
	fq = a2
cf:
	xT = m.G1
	if xT == 0 {
		goto cg
	}
	dp = bH
ch:
	xV = m.G1
	if xV == 0 {
		goto ci
	}
	dq = dp
cj:
	xX = m.G1
	if base.B2i32(xX == 0)|base.B2i32(e == 27) != 0 {
		goto ck
	}
	dr = dq
cl:
	x0 = m.G1
	if x0 == 0 {
		goto cm
	}
	ky = dr
cn:
	kz = ky
co:
	x3 = m.G1
	if x3 == 0 {
		goto cp
	}
	kB = a3
cq:
	fs = fq
	ft = kz
	kC = kB
cr:
	x5 = m.G1
	if x5 == 0 {
		goto cs
	}
	kD = aB
	fu = fs
	fv = ft
	fw = kC
	fx = dh
	fy = di
	fz = dj
	fA = dk
	fB = dl
	fC = dm
	fD = dn
ct:
	x6 = m.G1
	if x6 == 0 {
		goto cu
	}
	ds = kD
cv:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(e == 28) != 0 {
		goto cw
	}
cx:
	ya = m.G1
	if ya == 0 {
		goto cy
	}
	kE = ds
	fE = fu
	fF = fv
	fG = fw
	fH = fx
	fI = fy
	fJ = fz
	fK = fA
	fL = fB
	fM = fC
	fN = fD
cz:
	yb = m.G1
	if yb == 0 {
		goto cA
	}
	dt = kE
cB:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(e == 29) != 0 {
		goto cC
	}
cD:
	yf = m.G1
	if yf == 0 {
		goto cE
	}
	kF = dt
	fO = fE
	fP = fF
	fQ = fG
	fR = fH
	fS = fI
	fT = fJ
	fU = fK
	fV = fL
	fW = fM
	fX = fN
cF:
	yg = m.G1
	if yg == 0 {
		goto cG
	}
	du = kF
cH:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(e == 30) != 0 {
		goto cI
	}
cJ:
	yk = m.G1
	if yk == 0 {
		goto cK
	}
	fY = du
	dv = fO
	aC = fP
	a4 = fQ
	aD = fR
	a5 = fS
	a6 = fT
	a7 = fU
	a8 = fV
	a9 = fW
	ba = fX
l:
	yl = m.G1
	if yl == 0 {
		goto cL
	}
	dw = fY
cM:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(e == 31) != 0 {
		goto cN
	}
	dz = dw
cO:
	yY = m.G1
	if yY == 0 {
		goto cP
	}
	bK = dv
cQ:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(e == 32) != 0 {
		goto cR
	}
	dD = dz
cS:
	zB = m.G1
	if base.B2i32(zB == 0)|base.B2i32(e == 33) != 0 {
		goto cT
	}
cU:
	z4 = m.G1
	if z4 == 0 {
		goto cV
	}
	k1 = dD
	gd = bK
	ge = aC
	gf = a4
	gg = aD
	gh = a5
	gi = a6
	gj = a7
	gk = a8
	gl = a9
	gm = ba
cW:
	z5 = m.G1
	if z5 == 0 {
		goto cX
	}
	dE = k1
cY:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(e == 34) != 0 {
		goto cZ
	}
c0:
	z9 = m.G1
	if z9 == 0 {
		goto c1
	}
	gn = dE
	dF = gd
	gp = d
	dG = ge
	aE = c
	dH = gf
	gq = gg
	gr = gh
	gs = gi
	gt = gj
	gu = gk
	gv = gl
	gw = gm
b7:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(e == 35) != 0 {
		goto c2
	}
	gA = gn
c3:
	AP = m.G1
	if AP == 0 {
		goto c4
	}
c5:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(e == 36) != 0 {
		goto c6
	}
c7:
	Bj = m.G1
	if Bj == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 52
	lf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(C)))
	lh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	li = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ll = *(*int32)(unsafe.Add(a, uint32(C)+24))
	lm = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ln = *(*int32)(unsafe.Add(a, uint32(C)+32))
	lo = *(*int32)(unsafe.Add(a, uint32(C)+36))
	lp = *(*int32)(unsafe.Add(a, uint32(C)+40))
	lq = *(*int32)(unsafe.Add(a, uint32(C)+44))
	lr = *(*int32)(unsafe.Add(a, uint32(C)+48))
	ls = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aa = lg
	Z = ls
	d = lh
	dO = li
	gC = lj
	L = lk
	N = ll
	aG = lm
	O = ln
	P = lo
	Q = lp
	R = lq
	S = lr
	goto aa
a:
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = t
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 4
	Bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(Bp)))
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
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs + 52
	m.StepsLeft = b
	return 0
ab:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	e = lz
	goto ac
ad:
	lB = m.G0
	gD = lB - 80
	m.G0 = gD
	c = gD
	goto ae
af:
	bP = 0
	lD = m.G1
	if lD == 2 {
		goto c9
	}
	ab = d
	aH = 27868272
	bd = bP
	gF = bP
da:
	lM = m.G1
	if lM == 2 {
		goto db
	}
	dP = bP
dc:
	lT = m.G1
	if lT != 0 {
		goto dd
	}
	aI = base.B2i32(ab == 0)
de:
	lU = m.G1
	if lU == 0 {
		goto df
	}
	gI = bP
	bR = bd
	bS = aI
dg:
	lW = m.G1
	if lW == 0 {
		goto dh
	}
di:
	lX = m.G1
	gK = 0
	if base.B2i32(lX == gK)|base.B2i32(dP == gK) != 0 {
		goto dj
	}
dk:
	lZ = m.G1
	if lZ == 0 {
		goto dl
	}
dm:
	l3 = m.G1
	if l3 == 0 {
		goto dn
	}
	bT = bR
	bU = bS
f:
	l5 = m.G1
	if l5 == 0 {
		goto do
	}
	dR = aH
dp:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(dP == 1) != 0 {
		goto dq
	}
dr:
	l9 = m.G1
	if l9 == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mj = m.G1
	if mj == 1 {
		f = aa
		g = Z
		h = d
		i = dO
		j = c
		k = L
		l = N
		n = aG
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 0
		goto a
	}
	bW = gS
	goto ag
c9:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 16
	lH = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ab = lI
	aH = lJ
	bd = lL
	gF = lK
	goto da
n:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = gR
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ab
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = gO
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = gP
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 16
	gS = 0
	goto m
db:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	dP = lS
	goto dc
dd:
	aI = gF
	goto de
df:
	if aI != 0 {
		bT = bd
		bU = aI
		goto f
	}
	if ab&3 != 0 {
		bT = bd
		bU = aI
		goto f
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if lV&31 != 12 {
		bT = bd
		bU = aI
		goto f
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	gH = gG & -2
	gI = gH
	bR = gG
	bS = gH
	goto dg
dh:
	dQ = gI
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == dQ {
		goto dm
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(dQ+52)))
	if gJ != 0 {
		dQ = gJ
		goto dt
	}
	goto di
dj:
	m.StepsLeft = b - 1
	Fn5019(m, bS, aH)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		gO = aH
		gP = bR
		gQ = bS
		gR = 0
		goto n
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	gL = ab + 20
	if bR&1 != 0 {
		goto du
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = l4
dv:
	gS = gM
	goto m
du:
	gM = gL
	goto dv
do:
	l6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	dR = l6
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn5020(m, ab, dR)
	a = m.M
	b = m.StepsLeft
	gN = 1
	l8 = m.G1
	if l8 == gN {
		gO = dR
		gP = bT
		gQ = bU
		gR = gN
		goto n
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if bW != 0 {
		kD = aa
		fu = Z
		fv = bW
		fw = L
		fx = N
		fy = aG
		fz = O
		fA = P
		fB = Q
		fC = R
		fD = S
		goto ct
	}
	bX = base.B2i32(aa != 1)
	goto ai
aj:
	if bX != 0 {
		aQ = aa
		az = Z
		e3 = bX
		e4 = L
		e5 = N
		e6 = aG
		T = O
		e7 = P
		e8 = Q
		e9 = R
		fa = S
		goto k
	}
	mm = *(*int32)(unsafe.Add(a, uint32(Z)))
	bY = mm
	goto ak
al:
	gT = 0
	mo = m.G1
	if mo == 2 {
		goto dw
	}
	ac = bY
dx:
	mv = m.G1
	if mv == 2 {
		goto dy
	}
	gU = gT
dz:
	mC = m.G1
	if mC != 0 {
		goto dA
	}
	gV = base.B2i32(ac == 0)
dB:
	mD = m.G1
	if mD == 0 {
		goto dC
	}
dD:
	mF = m.G1
	gW = 0
	if base.B2i32(mF == gW)|base.B2i32(gU == gW) != 0 {
		goto dE
	}
	gX = ac
dF:
	gY = gX
dG:
	mI = m.G1
	if mI == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = 1
	mT = m.G1
	if mT == g1 {
		f = aa
		g = Z
		h = d
		i = bY
		j = c
		k = L
		l = N
		n = aG
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = g1
		goto a
	}
	u = g0
	goto am
dw:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	ac = mu
	goto dx
dI:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = 0
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	gZ = 4
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + gZ
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = ac
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + gZ
	g0 = 0
	goto o
dy:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	gU = mB
	goto dz
dA:
	gV = gT
	goto dB
dC:
	if gV != 0 {
		goto p
	}
	if ac&3 != 0 {
		goto p
	}
	mE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mE&31 == 7 {
		gY = ac
		goto dG
	}
p:
	goto dD
dE:
	m.StepsLeft = b - 1
	mG = Fn7564(m, ac, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto dI
	}
	gX = mG
	goto dF
dH:
	g0 = gY
	goto o
an:
	g2 = base.B2i32(u == 2)
	if u == 2 {
		aQ = aa
		az = Z
		e3 = g2
		e4 = L
		e5 = N
		e6 = u
		T = O
		e7 = P
		e8 = Q
		e9 = R
		fa = S
		goto k
	}
	be = g2
	goto ao
ap:
	bZ = 0
	mW = m.G1
	if mW == 2 {
		goto dJ
	}
	ad = d
	aJ = 27868272
	bf = bZ
	g3 = bZ
dK:
	m5 = m.G1
	if m5 == 2 {
		goto dL
	}
	dS = bZ
dM:
	nc = m.G1
	if nc != 0 {
		goto dN
	}
	aK = base.B2i32(ad == 0)
dO:
	nd = m.G1
	if nd == 0 {
		goto dP
	}
	g6 = bZ
	b1 = bf
	b2 = aK
dQ:
	nf = m.G1
	if nf == 0 {
		goto dR
	}
dS:
	ng = m.G1
	g8 = 0
	if base.B2i32(ng == g8)|base.B2i32(dS == g8) != 0 {
		goto dT
	}
dU:
	ni = m.G1
	if ni == 0 {
		goto dV
	}
dW:
	nj = m.G1
	if nj == 0 {
		goto dX
	}
	b3 = b1
	b4 = b2
g:
	nl = m.G1
	if nl == 0 {
		goto dY
	}
	dU = aJ
dZ:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(dS == 1) != 0 {
		goto d0
	}
d1:
	np = m.G1
	if np == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nz = m.G1
	if nz == 1 {
		f = aa
		g = Z
		h = d
		i = be
		j = c
		k = L
		l = N
		n = u
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 2
		goto a
	}
	b6 = hg
	goto aq
dJ:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 16
	m0 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ad = m1
	aJ = m2
	bf = m4
	g3 = m3
	goto dK
r:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = hf
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ad
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = hc
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = hd
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 16
	hg = 0
	goto q
dL:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 4
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	dS = nb
	goto dM
dN:
	aK = g3
	goto dO
dP:
	if aK != 0 {
		b3 = bf
		b4 = aK
		goto g
	}
	if ad&3 != 0 {
		b3 = bf
		b4 = aK
		goto g
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ne&31 != 12 {
		b3 = bf
		b4 = aK
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	g5 = g4 & -2
	g6 = g5
	b1 = g4
	b2 = g5
	goto dQ
dR:
	dT = g6
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == dT {
		goto dW
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(dT+52)))
	if g7 != 0 {
		dT = g7
		goto d3
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn5019(m, b2, aJ)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		hc = aJ
		hd = b1
		he = b2
		hf = 0
		goto r
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	g9 = ad + 20
	if b1&1 != 0 {
		goto d4
	}
	nk = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = nk
d5:
	hg = ha
	goto q
d4:
	ha = g9
	goto d5
dY:
	nm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dU = nm
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn5020(m, ad, dU)
	a = m.M
	b = m.StepsLeft
	hb = 1
	no = m.G1
	if no == hb {
		hc = dU
		hd = b3
		he = b4
		hf = hb
		goto r
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if b6 != 0 {
		kE = b6
		fE = Z
		fF = be
		fG = L
		fH = N
		fI = u
		fJ = O
		fK = P
		fL = Q
		fM = R
		fN = S
		goto cz
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)))
	if hh&8192 != 0 {
		goto d6
	}
	hj = u + 12
	nB = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = hj
	hl = nB
d7:
	dV = hk
	aL = hl
	goto as
d6:
	hi = int32(uint32(hh) >> 15)
	hk = hi
	hl = hi & 127
	goto d7
at:
	m.StepsLeft = b - 1
	nD = Fn5715(m, 108)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = dV
		g = aL
		h = d
		i = be
		j = c
		k = L
		l = N
		n = u
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 3
		goto a
	}
	x = nD
	goto au
av:
	hm = 25403579
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = hm
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = hm
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = bN
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = hn
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bN
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = hn
	dW = 1
	nG = base.B2i32(dW < aL)
	if dW < aL {
		goto d8
	}
	dX = dW
d9:
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = dX
	b7 = dX
	dY = nG
	goto aw
d8:
	dX = aL
	goto d9
ax:
	m.StepsLeft = b - 1
	nI = Fn5639(m, b7, 24)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		f = x
		g = b7
		h = d
		i = dY
		j = c
		k = L
		l = N
		n = u
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 4
		goto a
	}
	dZ = nI
	goto ay
az:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(x)+76)) = bO
	*(*int64)(unsafe.Add(a, uint32(x)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(x)+92)) = bO
	*(*int64)(unsafe.Add(a, uint32(x)+100)) = bO
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = 3
	*(*int64)(unsafe.Add(a, uint32(x)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = x
	d0 = 0
	ho = d0
	hp = d0
	hq = d0
	hr = 1
	w = u + 12
	goto aA
aC:
	hu = *(*int32)(unsafe.Add(a, uint32(u)))
	hv = 0
	hw = base.B2i32(hu&8192 == hv)
	if hw == hv {
		goto ea
	}
	nM = *(*int32)(unsafe.Add(a, uint32(w)))
	hx = nM
eb:
	b8 = base.B2i32(hx <= z)
	b9 = hw
	goto aD
ea:
	hx = int32(uint32(hu)>>15) & 127
	goto eb
aE:
	if b8 != 0 {
		bC = y
		jD = z
		jE = b8
		eW = b9
		eX = bg
		eY = A
		eZ = ae
		e0 = G
		cW = v
		goto bF
	}
	m.StepsLeft = b - 1
	hy = Fn3937(m, u, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hy
	ca = hy
	goto aF
aG:
	hz = 0
	nP = m.G1
	if nP == 2 {
		goto ec
	}
	af = ca
ed:
	nW = m.G1
	if nW == 2 {
		goto ee
	}
	hA = hz
ef:
	n3 = m.G1
	if n3 != 0 {
		goto eg
	}
	hB = base.B2i32(af == 0)
eh:
	n4 = m.G1
	if n4 == 0 {
		goto ei
	}
ej:
	n6 = m.G1
	hC = 0
	if base.B2i32(n6 == hC)|base.B2i32(hA == hC) != 0 {
		goto ek
	}
	hD = af
el:
	hE = hD
em:
	n9 = m.G1
	if n9 == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ok = m.G1
	if ok == 1 {
		f = y
		g = z
		h = d
		i = ca
		j = c
		k = b9
		l = bg
		n = u
		o = A
		p = ae
		q = G
		r = v
		s = w
		t = 5
		goto a
	}
	D = hG
	goto aH
ec:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	af = nV
	goto ed
eo:
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = 0
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	hF = 4
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + hF
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = af
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + hF
	hG = 0
	goto s
ee:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	hA = n2
	goto ef
eg:
	hB = hz
	goto eh
ei:
	if hB != 0 {
		goto t
	}
	if af&3 != 0 {
		goto t
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if n5&31 == 7 {
		hE = af
		goto em
	}
t:
	goto ej
ek:
	m.StepsLeft = b - 1
	n7 = Fn7564(m, af, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		goto eo
	}
	hD = n7
	goto el
en:
	hG = hE
	goto s
aI:
	cb = ca
	goto aJ
aK:
	if cb != 0 {
		iR = cb
		iS = D
		er = bg
		es = ae
		et = G
		goto bm
	}
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	hI = 0
	d1 = base.B2i32(hH&8192 == hI)
	if d1 == hI {
		goto ep
	}
	on = *(*int32)(unsafe.Add(a, uint32(D+12)))
	d2 = on
eq:
	oo = base.B2i32(d2 != 2)
	if d2 != 2 {
		kF = y
		fO = z
		fP = oo
		fQ = D
		fR = d1
		fS = u
		fT = A
		fU = ae
		fV = G
		fW = v
		fX = w
		goto cF
	}
	m.StepsLeft = b - 1
	hJ = Fn3937(m, D, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hJ
	cc = hJ
	d3 = d1
	goto aL
ep:
	d2 = int32(uint32(hH)>>15) & 127
	goto eq
aM:
	m.StepsLeft = b - 1
	oq = Fn4502(m, cc)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		f = y
		g = z
		h = d
		i = cc
		j = c
		k = D
		l = d3
		n = u
		o = A
		p = ae
		q = G
		r = v
		s = w
		t = 6
		goto a
	}
	aM = oq
	goto aN
aO:
	ap = d3
	goto aP
aQ:
	if ap == 0 {
		goto er
	}
	hM = ae
es:
	cd = c + 72
	ce = hM
	goto aR
er:
	hK = 0
	if aM < hK {
		bh = hK
		goto u
	}
	hL = aM & 16777215
	ou = *(*int32)(unsafe.Add(a, _consts[57]))
	if ou <= hL {
		bh = 0
		goto u
	}
	ov = *(*int32)(unsafe.Add(a, uint32(hL<<4)+uint32(_consts[58])))
	bh = ov
u:
	if bh != 0 {
		ig = aM
		ef = bh
		goto a1
	}
	hM = bh
	goto es
aS:
	d4 = 0
	ox = m.G1
	if ox == 2 {
		goto et
	}
	cf = cd
	hO = d4
eu:
	oE = m.G1
	if oE == 2 {
		goto ev
	}
	hP = d4
ew:
	oL = m.G1
	if oL == 0 {
		goto ex
	}
	aq = hO
	hR = d4
ey:
	oM = m.G1
	if oM == 0 {
		goto ez
	}
eA:
	oO = m.G1
	hS = 0
	if base.B2i32(oO == hS)|base.B2i32(hP == hS) != 0 {
		goto eB
	}
	d5 = aq
eC:
	oR = m.G1
	if oR == 0 {
		goto eD
	}
eE:
	hT = d5
eF:
	oS = m.G1
	if oS == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	o2 = m.G1
	if o2 == 1 {
		f = y
		g = z
		h = d
		i = cd
		j = c
		k = D
		l = ap
		n = u
		o = A
		p = ce
		q = G
		r = v
		s = w
		t = 7
		goto a
	}
	cg = hV
	goto aT
et:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 8
	oB = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(hN)))
	oD = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	cf = oC
	hO = oD
	goto eu
eH:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cf
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = aq
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 8
	hV = 0
	goto v
ev:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	hP = oK
	goto ew
ex:
	hQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	aq = hQ
	hR = base.B2i32(hQ == 0)
	goto ey
ez:
	if hR != 0 {
		goto w
	}
	if aq&3 != 0 {
		goto w
	}
	oN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if oN&31 == 5 {
		hT = aq
		goto eF
	}
w:
	goto eA
eB:
	m.StepsLeft = b - 1
	oP = Fn7561(m, aq, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		goto eH
	}
	d5 = oP
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = d5
	goto eE
eG:
	hV = hT
	goto v
aU:
	hW = 0
	o4 = m.G1
	if o4 == 2 {
		goto eI
	}
	ar = cg
	hY = hW
eJ:
	pb = m.G1
	if pb == 2 {
		goto eK
	}
	hZ = hW
eL:
	pi = m.G1
	if pi == 0 {
		goto eM
	}
	d6 = hY
eN:
	pk = m.G1
	if pk == 0 {
		goto eO
	}
	d7 = d6
eP:
	pm = m.G1
	h0 = 0
	if base.B2i32(pm == h0)|base.B2i32(hZ == h0) != 0 {
		goto eQ
	}
	h2 = ar
eR:
	h3 = h2
eS:
	pp = m.G1
	if pp == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	pz = m.G1
	if pz == 1 {
		f = y
		g = z
		h = d
		i = cg
		j = c
		k = D
		l = ap
		n = u
		o = A
		p = ce
		q = G
		r = v
		s = w
		t = 8
		goto a
	}
	d8 = h5
	goto aV
eI:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 8
	o8 = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(hX)))
	pa = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	ar = o9
	hY = pa
	goto eJ
eU:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = 0
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = ar
	*(*int32)(unsafe.Add(a, uint32(h4)+4)) = d7
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 8
	h5 = 0
	goto x
eK:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 4
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	hZ = ph
	goto eL
eM:
	pj = *(*int32)(unsafe.Add(a, uint32(ar)))
	d6 = base.B2i32(pj&18432 == 2048)
	goto eN
eO:
	if d6 != 0 {
		h3 = ar
		goto eS
	}
	m.StepsLeft = b - 1
	pl = Fn7518(m, ar)
	a = m.M
	b = m.StepsLeft
	d7 = pl
	goto eP
eQ:
	h1 = 1
	m.StepsLeft = b - 1
	pn = Fn9419(m, d7, ar, h1)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == h1 {
		goto eU
	}
	h2 = pn
	goto eR
eT:
	h5 = h3
	goto x
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d8
	ch = c + 72
	ci = 0
	goto aX
aY:
	cj = 0
	pC = m.G1
	if pC == 2 {
		goto eV
	}
	bi = ch
	h6 = cj
	h7 = cj
eW:
	pK = m.G1
	if pK == 2 {
		goto eX
	}
	bj = cj
eY:
	pR = m.G1
	if pR == 0 {
		goto eZ
	}
	as = h6
	ia = cj
	bk = h7
e0:
	pT = m.G1
	if pT == 0 {
		goto e1
	}
e2:
	pV = m.G1
	ib = 0
	if base.B2i32(pV == ib)|base.B2i32(bj == ib) != 0 {
		goto e3
	}
	ea = as
e4:
	pY = m.G1
	if pY == 0 {
		goto e5
	}
e6:
	ck = ea
e7:
	pZ = m.G1
	if pZ != 0 {
		goto e8
	}
	bl = bk + 12
e9:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(bj == 1) != 0 {
		goto fa
	}
	cl = ck
fb:
	p3 = m.G1
	if p3 == 0 {
		goto fc
	}
	cm = cl
fd:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(bj == 2) != 0 {
		goto fe
	}
ff:
	p7 = m.G1
	if p7 == 0 {
		goto fg
	}
	eb = cm
fh:
	p8 = m.G1
	if p8 == 0 {
		goto fi
	}
	ec = eb
fj:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(bj == 3) != 0 {
		goto fk
	}
fl:
	qb = m.G1
	if qb == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ql = m.G1
	if ql == 1 {
		f = y
		g = z
		h = d
		i = ch
		j = c
		k = D
		l = ap
		n = u
		o = A
		p = ci
		q = G
		r = v
		s = w
		t = 9
		goto a
	}
	ee = ie
	goto aZ
eV:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 12
	pG = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(d9)))
	pI = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	bi = pH
	h6 = pI
	h7 = pJ
	goto eW
b:
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = cp
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 4
	qh = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = cn
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = bk
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 12
	ie = 0
	goto y
eX:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	bj = pQ
	goto eY
eZ:
	pS = m.G0
	h8 = pS - 16
	m.G0 = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	as = h9
	ia = base.B2i32(h9 == 0)
	bk = h8
	goto e0
e1:
	if ia != 0 {
		goto z
	}
	if as&3 != 0 {
		goto z
	}
	pU = *(*int32)(unsafe.Add(a, uint32(as)))
	if pU&31 == 5 {
		ck = as
		goto e7
	}
z:
	goto e2
e3:
	m.StepsLeft = b - 1
	pW = Fn7561(m, as, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		cn = bi
		co = as
		cp = 0
		goto b
	}
	ea = pW
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(bi))) = ea
	goto e6
e8:
	bl = bi
	goto e9
fa:
	m.StepsLeft = b - 1
	p1 = Fn9516(m, ck, bl)
	a = m.M
	b = m.StepsLeft
	ic = 1
	p2 = m.G1
	if p2 == ic {
		cn = bl
		co = ck
		cp = ic
		goto b
	}
	cl = p1
	goto fb
fc:
	if cl != 0 {
		eb = cl
		goto fh
	}
	id = *(*int32)(unsafe.Add(a, _consts[87]))
	p4 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if p4 != 0 {
		ec = id
		goto fj
	}
	cm = id
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn4979(m, cm, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		cn = bl
		co = cm
		cp = 2
		goto b
	}
	goto ff
fg:
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	m.G0 = bk + 16
	ie = eb
	goto y
fk:
	m.StepsLeft = b - 1
	Fn4979(m, ec, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		cn = bl
		co = ec
		cp = 3
		goto b
	}
	goto fl
fm:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	qo = *(*int32)(unsafe.Add(a, uint32(ef+4)))
	ih = qo
	goto a3
a4:
	m.StepsLeft = b - 1
	ii = Fn3937(m, D, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ii
	cq = ii
	goto a5
a6:
	m.StepsLeft = b - 1
	qr = Fn4502(m, cq)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = cq
		l = ap
		n = u
		o = A
		p = ah
		q = G
		r = v
		s = w
		t = 10
		goto a
	}
	aN = qr
	goto a7
a8:
	at = ap
	goto a9
ba:
	if at == 0 {
		goto fn
	}
	il = G
fo:
	cr = c + 68
	cs = il
	goto bb
fn:
	ij = 0
	if aN < ij {
		bm = ij
		goto A
	}
	ik = aN & 16777215
	qv = *(*int32)(unsafe.Add(a, _consts[57]))
	if qv <= ik {
		bm = 0
		goto A
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ik<<4)+uint32(_consts[58])))
	bm = qw
A:
	if bm != 0 {
		iO = aN
		iP = at
		cD = bm
		goto bk
	}
	il = bm
	goto fo
bc:
	eg = 0
	qy = m.G1
	if qy == 2 {
		goto fp
	}
	ct = cr
	in = eg
fq:
	qF = m.G1
	if qF == 2 {
		goto fr
	}
	io = eg
fs:
	qM = m.G1
	if qM == 0 {
		goto ft
	}
	au = in
	iq = eg
fu:
	qN = m.G1
	if qN == 0 {
		goto fv
	}
fw:
	qP = m.G1
	ir = 0
	if base.B2i32(qP == ir)|base.B2i32(io == ir) != 0 {
		goto fx
	}
	eh = au
fy:
	qS = m.G1
	if qS == 0 {
		goto fz
	}
fA:
	is = eh
fB:
	qT = m.G1
	if qT == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	q3 = m.G1
	if q3 == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = cr
		l = at
		n = u
		o = A
		p = ah
		q = cs
		r = v
		s = w
		t = 11
		goto a
	}
	cu = iu
	goto bd
fp:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 8
	qC = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(qC)))
	qD = *(*int32)(unsafe.Add(a, uint32(im)))
	qE = *(*int32)(unsafe.Add(a, uint32(im)+4))
	ct = qD
	in = qE
	goto fq
fD:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = 0
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(it))) = ct
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = au
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 8
	iu = 0
	goto B
fr:
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI - 4
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	io = qL
	goto fs
ft:
	ip = *(*int32)(unsafe.Add(a, uint32(ct)))
	au = ip
	iq = base.B2i32(ip == 0)
	goto fu
fv:
	if iq != 0 {
		goto C
	}
	if au&3 != 0 {
		goto C
	}
	qO = *(*int32)(unsafe.Add(a, uint32(au)))
	if qO&31 == 5 {
		is = au
		goto fB
	}
C:
	goto fw
fx:
	m.StepsLeft = b - 1
	qQ = Fn7561(m, au, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		goto fD
	}
	eh = qQ
	goto fy
fz:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eh
	goto fA
fC:
	iu = is
	goto B
be:
	iv = 0
	q5 = m.G1
	if q5 == 2 {
		goto fE
	}
	av = cu
	ix = iv
fF:
	rc = m.G1
	if rc == 2 {
		goto fG
	}
	iy = iv
fH:
	rj = m.G1
	if rj == 0 {
		goto fI
	}
	ei = ix
fJ:
	rl = m.G1
	if rl == 0 {
		goto fK
	}
	ej = ei
fL:
	rn = m.G1
	iz = 0
	if base.B2i32(rn == iz)|base.B2i32(iy == iz) != 0 {
		goto fM
	}
	iB = av
fN:
	iC = iB
fO:
	rq = m.G1
	if rq == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rA = m.G1
	if rA == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = cu
		l = at
		n = u
		o = A
		p = ah
		q = cs
		r = v
		s = w
		t = 12
		goto a
	}
	ek = iE
	goto bf
fE:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 8
	q9 = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(iw)))
	rb = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	av = ra
	ix = rb
	goto fF
fQ:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = 0
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = av
	*(*int32)(unsafe.Add(a, uint32(iD)+4)) = ej
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 8
	iE = 0
	goto D
fG:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 4
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	iy = ri
	goto fH
fI:
	rk = *(*int32)(unsafe.Add(a, uint32(av)))
	ei = base.B2i32(rk&18432 == 2048)
	goto fJ
fK:
	if ei != 0 {
		iC = av
		goto fO
	}
	m.StepsLeft = b - 1
	rm = Fn7518(m, av)
	a = m.M
	b = m.StepsLeft
	ej = rm
	goto fL
fM:
	iA = 1
	m.StepsLeft = b - 1
	ro = Fn9419(m, ej, av, iA)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == iA {
		goto fQ
	}
	iB = ro
	goto fN
fP:
	iE = iC
	goto D
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ek
	bn = c + 68
	cv = 0
	goto bh
bi:
	cw = 0
	rD = m.G1
	if rD == 2 {
		goto fR
	}
	bo = bn
	iF = cw
	iG = cw
fS:
	rL = m.G1
	if rL == 2 {
		goto fT
	}
	bp = cw
fU:
	rS = m.G1
	if rS == 0 {
		goto fV
	}
	aw = iF
	iJ = cw
	bq = iG
fW:
	rU = m.G1
	if rU == 0 {
		goto fX
	}
fY:
	rW = m.G1
	iK = 0
	if base.B2i32(rW == iK)|base.B2i32(bp == iK) != 0 {
		goto fZ
	}
	em = aw
f0:
	rZ = m.G1
	if rZ == 0 {
		goto f1
	}
f2:
	cx = em
f3:
	r0 = m.G1
	if r0 != 0 {
		goto f4
	}
	br = bq + 12
f5:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(bp == 1) != 0 {
		goto f6
	}
	cy = cx
f7:
	r4 = m.G1
	if r4 == 0 {
		goto f8
	}
	cz = cy
f9:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(bp == 2) != 0 {
		goto ga
	}
gb:
	r8 = m.G1
	if r8 == 0 {
		goto gc
	}
	en = cz
gd:
	r9 = m.G1
	if r9 == 0 {
		goto ge
	}
	eo = en
gf:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(bp == 3) != 0 {
		goto gg
	}
gh:
	sc = m.G1
	if sc == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	sm = m.G1
	if sm == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = bn
		l = at
		n = u
		o = A
		p = ah
		q = cv
		r = v
		s = w
		t = 13
		goto a
	}
	eq = iN
	goto bj
fR:
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG - 12
	rH = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(rH)))
	rI = *(*int32)(unsafe.Add(a, uint32(el)))
	rJ = *(*int32)(unsafe.Add(a, uint32(el)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(el)+8))
	bo = rI
	iF = rJ
	iG = rK
	goto fS
c:
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(se))) = cC
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 4
	si = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cA
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = bq
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 12
	iN = 0
	goto E
fT:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 4
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	bp = rR
	goto fU
fV:
	rT = m.G0
	iH = rT - 16
	m.G0 = iH
	iI = *(*int32)(unsafe.Add(a, uint32(bo)))
	aw = iI
	iJ = base.B2i32(iI == 0)
	bq = iH
	goto fW
fX:
	if iJ != 0 {
		goto F
	}
	if aw&3 != 0 {
		goto F
	}
	rV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if rV&31 == 5 {
		cx = aw
		goto f3
	}
F:
	goto fY
fZ:
	m.StepsLeft = b - 1
	rX = Fn7561(m, aw, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		cA = bo
		cB = aw
		cC = 0
		goto c
	}
	em = rX
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(bo))) = em
	goto f2
f4:
	br = bo
	goto f5
f6:
	m.StepsLeft = b - 1
	r2 = Fn9516(m, cx, br)
	a = m.M
	b = m.StepsLeft
	iL = 1
	r3 = m.G1
	if r3 == iL {
		cA = br
		cB = cx
		cC = iL
		goto c
	}
	cy = r2
	goto f7
f8:
	if cy != 0 {
		en = cy
		goto gd
	}
	iM = *(*int32)(unsafe.Add(a, _consts[87]))
	r5 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if r5 != 0 {
		eo = iM
		goto gf
	}
	cz = iM
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn4979(m, cz, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		cA = br
		cB = cz
		cC = 2
		goto c
	}
	goto gb
gc:
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	m.G0 = bq + 16
	iN = en
	goto E
gg:
	m.StepsLeft = b - 1
	Fn4979(m, eo, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		cA = br
		cB = eo
		cC = 3
		goto c
	}
	goto gh
gi:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	iQ = cD + 4
	sp = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ay = ag
	eA = iQ
	B = sp
	H = ah
	I = cD
	goto j
bn:
	eu = 25403579
	cE = c + 76
	goto bo
bp:
	cF = 0
	ss = m.G1
	if ss == 2 {
		goto gj
	}
	bs = cE
	iT = cF
	iU = cF
gk:
	sA = m.G1
	if sA == 2 {
		goto gl
	}
	bt = cF
gm:
	sH = m.G1
	if sH == 0 {
		goto gn
	}
	ax = iT
	iX = cF
	bu = iU
gp:
	sJ = m.G1
	if sJ == 0 {
		goto gq
	}
gr:
	sL = m.G1
	iY = 0
	if base.B2i32(sL == iY)|base.B2i32(bt == iY) != 0 {
		goto gs
	}
	ew = ax
gt:
	sO = m.G1
	if sO == 0 {
		goto gu
	}
gv:
	cG = ew
gw:
	sP = m.G1
	if sP != 0 {
		goto gx
	}
	bv = bu + 12
gy:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(bt == 1) != 0 {
		goto gz
	}
	cH = cG
gA:
	sT = m.G1
	if sT == 0 {
		goto gB
	}
	cI = cH
gC:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(bt == 2) != 0 {
		goto gD
	}
gE:
	sX = m.G1
	if sX == 0 {
		goto gF
	}
	ex = cI
gG:
	sY = m.G1
	if sY == 0 {
		goto gH
	}
	ey = ex
gI:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(bt == 3) != 0 {
		goto gJ
	}
gK:
	s1 = m.G1
	if s1 == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tb = m.G1
	if tb == 1 {
		f = y
		g = z
		h = d
		i = eu
		j = c
		k = cE
		l = er
		n = u
		o = A
		p = es
		q = et
		r = v
		s = w
		t = 14
		goto a
	}
	i2 = i1
	goto bq
gj:
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv - 12
	sw = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = *(*int32)(unsafe.Add(a, uint32(ev)))
	sy = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	bs = sx
	iT = sy
	iU = sz
	goto gk
d:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = cL
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cJ
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = bu
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 12
	i1 = 0
	goto G
gl:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 4
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	bt = sG
	goto gm
gn:
	sI = m.G0
	iV = sI - 16
	m.G0 = iV
	iW = *(*int32)(unsafe.Add(a, uint32(bs)))
	ax = iW
	iX = base.B2i32(iW == 0)
	bu = iV
	goto gp
gq:
	if iX != 0 {
		goto H
	}
	if ax&3 != 0 {
		goto H
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if sK&31 == 5 {
		cG = ax
		goto gw
	}
H:
	goto gr
gs:
	m.StepsLeft = b - 1
	sM = Fn7561(m, ax, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		cJ = bs
		cK = ax
		cL = 0
		goto d
	}
	ew = sM
	goto gt
gu:
	*(*int32)(unsafe.Add(a, uint32(bs))) = ew
	goto gv
gx:
	bv = bs
	goto gy
gz:
	m.StepsLeft = b - 1
	sR = Fn9516(m, cG, bv)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	sS = m.G1
	if sS == iZ {
		cJ = bv
		cK = cG
		cL = iZ
		goto d
	}
	cH = sR
	goto gA
gB:
	if cH != 0 {
		ex = cH
		goto gG
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[87]))
	sU = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if sU != 0 {
		ey = i0
		goto gI
	}
	cI = i0
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn4979(m, cI, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		cJ = bv
		cK = cI
		cL = 2
		goto d
	}
	goto gE
gF:
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	m.G0 = bu + 16
	i1 = ex
	goto G
gJ:
	m.StepsLeft = b - 1
	Fn4979(m, ey, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		cJ = bv
		cK = ey
		cL = 3
		goto d
	}
	goto gK
gL:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	td = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	te = *(*int32)(unsafe.Add(a, uint32(y)+60))
	E = te
	ai = td
	goto bs
bt:
	i3 = tf
	goto bu
bv:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(e == 15) != 0 {
		goto gM
	}
	cM = ay
gN:
	tj = m.G1
	if tj == 0 {
		goto gO
	}
	bw = cM
gP:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(e == 16) != 0 {
		goto gQ
	}
	cP = y
gR:
	tW = m.G1
	if tW == 0 {
		goto gS
	}
	bz = z
gT:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(e == 17) != 0 {
		goto gU
	}
	cT = cP
gV:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(e == 18) != 0 {
		goto gW
	}
gX:
	u2 = m.G1
	if u2 == 0 {
		goto gY
	}
	aj = cT
	bB = bz
	aP = bw
	goto bw
gM:
	m.StepsLeft = b - 1
	th = Fn10394(m, y, ay, B, E)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		f = y
		g = z
		h = d
		i = ay
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 15
		goto a
	}
	cM = th
	goto gN
gO:
	i4 = base.B2i32(cM != -1)
	if cM != -1 {
		eP = y
		eQ = z
		eR = i4
		eS = E
		eT = B
		eU = ai
		eV = v
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	bw = i4
	goto gP
gQ:
	cN = 0
	tl = m.G1
	if tl == 2 {
		goto gZ
	}
	eB = 25207449
	cO = c
	i5 = cN
	eC = cN
	i6 = cN
g0:
	tv = m.G1
	if tv == 2 {
		goto g1
	}
	eD = cN
g2:
	tC = m.G1
	if tC == 0 {
		goto g3
	}
	eF = i5
	eG = i6
g4:
	tD = m.G1
	i8 = 0
	if base.B2i32(tD == i8)|base.B2i32(eD == i8) != 0 {
		goto g5
	}
	aO = eF
g6:
	tG = m.G1
	if tG == 0 {
		goto g7
	}
	eH = eC
g8:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(eD == 1) != 0 {
		goto g9
	}
ha:
	tL = m.G1
	if tL == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tV = m.G1
	if tV == 1 {
		f = y
		g = z
		h = d
		i = bw
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 16
		goto a
	}
	cP = jf
	goto gR
gZ:
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to - 20
	tp = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(tp)))
	tq = *(*int32)(unsafe.Add(a, uint32(bx)))
	tr = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ts = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	tt = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	tu = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	eB = tq
	cO = tu
	i5 = tr
	eC = ts
	i6 = tt
	goto g0
J:
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = je
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 4
	tR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(by))) = eB
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = jc
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = jd
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = eG
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU + 20
	jf = 0
	goto I
g1:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 4
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	eD = tB
	goto g2
g3:
	i7 = m.G0
	eE = i7 - 16
	m.G0 = eE
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = cO
	eF = i7
	eG = eE
	goto g4
g5:
	m.StepsLeft = b - 1
	tE = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	tF = m.G1
	if tF == 1 {
		jc = eF
		jd = eC
		je = 0
		goto J
	}
	aO = tE
	goto g6
g7:
	i9 = aO + 16
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if tH&32 != 0 {
		goto hc
	}
	ja = i9
hd:
	eH = ja
	goto g8
hc:
	tI = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = tI
	goto hd
g9:
	m.StepsLeft = b - 1
	Fn9301(m, aO, eH, eB, cO)
	a = m.M
	b = m.StepsLeft
	jb = 1
	tK = m.G1
	if tK == jb {
		jc = aO
		jd = eH
		je = jb
		goto J
	}
	goto ha
hb:
	m.G0 = eG + 16
	jf = aO
	goto I
gS:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 68
	tX = *(*int32)(unsafe.Add(a, _consts[87]))
	bz = tX
	goto gT
gU:
	jg = 0
	tZ = m.G1
	if tZ == 2 {
		goto he
	}
	eJ = bz
	eK = cP
	jh = jg
hf:
	t7 = m.G1
	if t7 == 2 {
		goto hg
	}
	eL = jg
hh:
	ue = m.G1
	if ue == 0 {
		goto hi
	}
	cQ = eK
	cR = jh
hj:
	uh = m.G1
	ji = 0
	if base.B2i32(uh == ji)|base.B2i32(eL == ji) != 0 {
		goto hk
	}
	jj = cQ
hl:
	uk = m.G1
	if uk != 0 {
		goto hm
	}
	cS = cR + 8
hn:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(eL == 1) != 0 {
		goto ho
	}
	jk = cS
hp:
	uo = m.G1
	if uo == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	uy = m.G1
	if uy == 1 {
		f = cP
		g = bz
		h = d
		i = bw
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 17
		goto a
	}
	cT = jn
	goto gV
he:
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 - 12
	t3 = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(t3)))
	t4 = *(*int32)(unsafe.Add(a, uint32(eI)))
	t5 = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	t6 = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = t4
	eK = t6
	jh = t5
	goto hf
L:
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = jm
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 4
	uu = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = cR
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 12
	jn = 0
	goto K
hg:
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua - 4
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	eL = ud
	goto hh
hi:
	uf = m.G0
	bA = uf - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = eK
	m.StepsLeft = b - 1
	ug = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = ug
	cQ = bA + 8
	cR = bA
	goto hj
hk:
	m.StepsLeft = b - 1
	ui = Fn9506(m, cQ)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		jl = cQ
		jm = 0
		goto L
	}
	jj = ui
	goto hl
hm:
	cS = jj
	goto hn
ho:
	eM = 1
	m.StepsLeft = b - 1
	um = Fn7552(m, eM, cS, eJ)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == eM {
		jl = cS
		jm = eM
		goto L
	}
	jk = um
	goto hp
hq:
	m.G0 = cR + 16
	jn = jk
	goto K
gW:
	uA = m.G1
	if uA == 2 {
		goto hr
	}
	eO = cT
hs:
	uH = m.G1
	uI = m.G1
	if uI == 2 {
		goto ht
	}
	jo = 0
hu:
	if base.B2i32(uH == 0)|base.B2i32(jo == 0) != 0 {
		goto hv
	}
hw:
	uQ = m.G1
	if uQ == 0 {
		goto hx
	}
hy:
	u1 = m.G1
	if u1 == 1 {
		f = cT
		g = bz
		h = d
		i = bw
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 18
		goto a
	}
	goto gX
hr:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 4
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	eO = uG
	goto hs
hz:
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = 0
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	jp = 4
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + jp
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = eO
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + jp
	goto hy
ht:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 4
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	jo = uO
	goto hu
hv:
	m.StepsLeft = b - 1
	Fn5174(m, eO, 6, 10)
	a = m.M
	b = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		goto hz
	}
	goto hw
hx:
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aj
	cU = c + 56
	goto by
bz:
	m.StepsLeft = b - 1
	u5 = Fn10392(m, aP, B, 4871, cU)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		f = aj
		g = bB
		h = d
		i = aP
		j = c
		k = E
		l = B
		n = u
		o = cU
		p = H
		q = I
		r = v
		s = w
		t = 19
		goto a
	}
	cV = u5
	goto bA
bB:
	if cV == -1 {
		fY = aj
		dv = bB
		aC = aP
		a4 = E
		aD = B
		a5 = u
		a6 = cV
		a7 = H
		a8 = I
		a9 = v
		ba = w
		goto l
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jr = base.B2i32(jq == -1)
	if jq == -1 {
		fY = aj
		dv = bB
		aC = aP
		a4 = E
		aD = B
		a5 = u
		a6 = jr
		a7 = H
		a8 = I
		a9 = v
		ba = w
		goto l
	}
	js = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	jt = 0
	ju = base.B2i32(v == jt)
	if ju == jt {
		goto hA
	}
hB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	vb = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	jv = 24
	jw = vb * jv
	vc = *(*int32)(unsafe.Add(a, uint32(jw+js-jv)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	jx = *(*int32)(unsafe.Add(a, uint32(vd+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jx
	jy = jx
	jz = jw
	jA = ju
	jB = jr
	jC = 0
	goto bC
hA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	u8 = *(*int32)(unsafe.Add(a, uint32(E*24+js)))
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = va
	goto hB
bE:
	y = eP
	z = eQ + 1
	hs = eR
	ht = eS
	bg = eT
	A = eU
	ae = H
	G = I
	v = eV
	goto aB
bG:
	if cW == 0 {
		goto hC
	}
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jF
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jF
	cX = 25403579
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cX
	e1 = cX
	e2 = cX
hD:
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	aB = bC
	kq = e2
	bH = e1
	kr = eW
	dh = eX
	di = u
	dj = eY
	dk = eZ
	dl = e0
	dm = cW
	dn = w
	goto b8
hC:
	vg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e1 = vg
	e2 = vh
	goto hD
bH:
	aR = c + 76
	aS = c + 72
	U = c + 44
	ak = c + 48
	V = c + 40
	W = c + 36
	X = c + 68
	Y = c + 56
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn10461(m, aQ, az, aR, aS, ak, U, V, W, X, Y)
	a = m.M
	b = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 20
		goto a
	}
	goto bK
bL:
	cY = 0
	vm = m.G1
	if vm == 2 {
		goto hE
	}
	al = d
	aT = 27868272
	bD = cY
	jG = cY
hF:
	vv = m.G1
	if vv == 2 {
		goto hG
	}
	fb = cY
hH:
	vC = m.G1
	if vC != 0 {
		goto hI
	}
	aU = base.B2i32(al == 0)
hJ:
	vD = m.G1
	if vD == 0 {
		goto hK
	}
	jJ = cY
	c0 = bD
	c1 = aU
hL:
	vF = m.G1
	if vF == 0 {
		goto hM
	}
hN:
	vG = m.G1
	jL = 0
	if base.B2i32(vG == jL)|base.B2i32(fb == jL) != 0 {
		goto hO
	}
hP:
	vI = m.G1
	if vI == 0 {
		goto hQ
	}
hR:
	vJ = m.G1
	if vJ == 0 {
		goto hS
	}
	c2 = c0
	c3 = c1
h:
	vL = m.G1
	if vL == 0 {
		goto hT
	}
	fd = aT
hU:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(fb == 1) != 0 {
		goto hV
	}
hW:
	vP = m.G1
	if vP == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	vZ = m.G1
	if vZ == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 21
		goto a
	}
	c5 = jT
	goto bM
hE:
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp - 16
	vq = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(vq)))
	vr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	vs = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	vt = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	vu = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	al = vr
	aT = vs
	bD = vu
	jG = vt
	goto hF
N:
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = jS
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + 4
	vV = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = al
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = jQ
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + 16
	jT = 0
	goto M
hG:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 4
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	fb = vB
	goto hH
hI:
	aU = jG
	goto hJ
hK:
	if aU != 0 {
		c2 = bD
		c3 = aU
		goto h
	}
	if al&3 != 0 {
		c2 = bD
		c3 = aU
		goto h
	}
	vE = *(*int32)(unsafe.Add(a, uint32(al)))
	if vE&31 != 12 {
		c2 = bD
		c3 = aU
		goto h
	}
	jH = *(*int32)(unsafe.Add(a, uint32(al+16)))
	jI = jH & -2
	jJ = jI
	c0 = jH
	c1 = jI
	goto hL
hM:
	fc = jJ
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == fc {
		goto hR
	}
	jK = *(*int32)(unsafe.Add(a, uint32(fc+52)))
	if jK != 0 {
		fc = jK
		goto hY
	}
	goto hN
hO:
	m.StepsLeft = b - 1
	Fn5019(m, c1, aT)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		jP = aT
		jQ = c0
		jR = c1
		jS = 0
		goto N
	}
	goto hP
hQ:
	base.Wasm_trap_unreachable()
	for {
	}
hS:
	jM = al + 20
	if c0&1 != 0 {
		goto hZ
	}
	vK = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = vK
h0:
	jT = jN
	goto M
hZ:
	jN = jM
	goto h0
hT:
	vM = *(*int32)(unsafe.Add(a, uint32(aT)))
	fd = vM
	goto hU
hV:
	m.StepsLeft = b - 1
	Fn5020(m, al, fd)
	a = m.M
	b = m.StepsLeft
	jO = 1
	vO = m.G1
	if vO == jO {
		jP = fd
		jQ = c2
		jR = c3
		jS = jO
		goto N
	}
	goto hW
hX:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if c5 != 0 {
		k1 = c5
		gd = az
		ge = aR
		gf = aS
		gg = U
		gh = ak
		gi = T
		gj = V
		gk = W
		gl = X
		gm = Y
		goto cW
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c6 = v4
	aV = v2
	am = v1
	an = v3
	goto bO
bP:
	m.StepsLeft = b - 1
	v6 = Fn10418(m, am, aV, an, c6)
	a = m.M
	b = m.StepsLeft
	v7 = m.G1
	if v7 == 1 {
		f = c6
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 22
		goto a
	}
	aA = v6
	goto bQ
bR:
	c7 = 0
	v9 = m.G1
	if v9 == 2 {
		goto h1
	}
	ao = d
	aW = 27868272
	bE = c7
	jU = c7
h2:
	wi = m.G1
	if wi == 2 {
		goto h3
	}
	fe = c7
h4:
	wp = m.G1
	if wp != 0 {
		goto h5
	}
	aX = base.B2i32(ao == 0)
h6:
	wq = m.G1
	if wq == 0 {
		goto h7
	}
	jX = c7
	c9 = bE
	da = aX
h8:
	ws = m.G1
	if ws == 0 {
		goto h9
	}
ia:
	wt = m.G1
	jZ = 0
	if base.B2i32(wt == jZ)|base.B2i32(fe == jZ) != 0 {
		goto ib
	}
ic:
	wv = m.G1
	if wv == 0 {
		goto id
	}
ie:
	ww = m.G1
	if ww == 0 {
		goto ig
	}
	db = c9
	dc = da
i:
	wy = m.G1
	if wy == 0 {
		goto ih
	}
	fg = aW
ii:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(fe == 1) != 0 {
		goto ij
	}
ik:
	wC = m.G1
	if wC == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wM = m.G1
	if wM == 1 {
		f = aA
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 23
		goto a
	}
	fh = j7
	goto bS
h1:
	wa = m.G2
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wc - 16
	wd = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(wd)))
	we = *(*int32)(unsafe.Add(a, uint32(c8)))
	wf = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	wg = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	ao = we
	aW = wf
	bE = wh
	jU = wg
	goto h2
P:
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wE))) = j6
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 4
	wI = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ao
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = j3
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = j4
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL + 16
	j7 = 0
	goto O
h3:
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl - 4
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	fe = wo
	goto h4
h5:
	aX = jU
	goto h6
h7:
	if aX != 0 {
		db = bE
		dc = aX
		goto i
	}
	if ao&3 != 0 {
		db = bE
		dc = aX
		goto i
	}
	wr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if wr&31 != 12 {
		db = bE
		dc = aX
		goto i
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	jW = jV & -2
	jX = jW
	c9 = jV
	da = jW
	goto h8
h9:
	ff = jX
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == ff {
		goto ie
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ff+52)))
	if jY != 0 {
		ff = jY
		goto im
	}
	goto ia
ib:
	m.StepsLeft = b - 1
	Fn5019(m, da, aW)
	a = m.M
	b = m.StepsLeft
	wu = m.G1
	if wu == 1 {
		j3 = aW
		j4 = c9
		j5 = da
		j6 = 0
		goto P
	}
	goto ic
id:
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	j0 = ao + 20
	if c9&1 != 0 {
		goto in
	}
	wx = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = wx
io:
	j7 = j1
	goto O
in:
	j1 = j0
	goto io
ih:
	wz = *(*int32)(unsafe.Add(a, uint32(aW)))
	fg = wz
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn5020(m, ao, fg)
	a = m.M
	b = m.StepsLeft
	j2 = 1
	wB = m.G1
	if wB == j2 {
		j3 = fg
		j4 = db
		j5 = dc
		j6 = j2
		goto P
	}
	goto ik
il:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	aY = fh
	goto bU
bV:
	if aY != 0 {
		dg = aA
		fo = aV
		goto b6
	}
	bF = base.B2i32(aA == 0)
	goto bW
bX:
	j8 = wP
	goto bY
bZ:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(e == 24) != 0 {
		goto ip
	}
iq:
	goto b0
ip:
	aZ = 0
	wR = m.G1
	if wR == 2 {
		goto ir
	}
	J = aA
	j9 = aZ
	fi = aZ
	ka = aZ
	kb = aZ
	kc = aZ
is:
	w2 = m.G1
	if w2 == 2 {
		goto it
	}
	kd = aZ
iu:
	w9 = m.G1
	if w9 == 0 {
		goto iv
	}
	fj = j9
	kh = fi
	fk = kc
iw:
	xd = m.G1
	if xd == 0 {
		goto ix
	}
	ki = fj
	kj = kh
	de = kb
iy:
	bG = ki
	fl = kj
	kk = ka
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xe = m.G1
	if xe == 0 {
		goto iA
	}
	fm = kk
iB:
	xh = m.G1
	kl = 0
	if base.B2i32(xh == kl)|base.B2i32(kd == kl) != 0 {
		goto iC
	}
iD:
	xj = m.G1
	if xj == 0 {
		goto iE
	}
Q:
	xn = m.G1
	if xn == 0 {
		goto iF
	}
R:
	xA = m.G1
	if xA == 1 {
		f = aA
		g = bF
		h = d
		i = am
		j = c
		k = an
		l = U
		n = aY
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 24
		goto a
	}
	goto iq
ir:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 24
	wV = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(a0)))
	wX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	w0 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	w1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	J = wW
	j9 = w1
	fi = wX
	ka = wY
	kb = wZ
	kc = w0
	goto is
iG:
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xs))) = 0
	xt = m.G2
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xv + 4
	xw = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = J
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = fk
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + 24
	goto R
it:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 4
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	kd = w8
	goto iu
iv:
	xa = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if xa != 0 {
		goto iH
	}
	kf = fi
iI:
	kg = J + 60
	xc = *(*int32)(unsafe.Add(a, uint32(kg)))
	fj = base.B2i32(xc <= 0)
	kh = kf
	fk = kg
	goto iw
iH:
	xb = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ke = *(*int32)(unsafe.Add(a, uint32(J+24)))
	m.StepsLeft = b - 1
	Fn5740(m, xb, ke)
	a = m.M
	b = m.StepsLeft
	kf = ke
	goto iI
ix:
	if fj != 0 {
		goto Q
	}
	ki = 16
	kj = 0
	de = J + 48
	goto iy
iA:
	xf = *(*int32)(unsafe.Add(a, uint32(de)))
	xg = *(*int32)(unsafe.Add(a, uint32(xf+bG-16)))
	fm = xg
	goto iB
iC:
	m.StepsLeft = b - 1
	Fn10396(m, fm)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		goto iG
	}
	goto iD
iE:
	xk = *(*int32)(unsafe.Add(a, uint32(de)))
	km = xk + bG
	kn = *(*int32)(unsafe.Add(a, uint32(km-12)))
	xl = *(*int32)(unsafe.Add(a, uint32(km)))
	m.StepsLeft = b - 1
	Fn5740(m, kn, xl-kn)
	a = m.M
	b = m.StepsLeft
	fn = fl + 1
	ko = *(*int32)(unsafe.Add(a, uint32(fk)))
	xm = base.B2i32(fn < ko)
	if fn < ko {
		bG = bG + 24
		fl = fn
		kk = xm
		goto iz
	}
	goto Q
iF:
	xo = *(*int32)(unsafe.Add(a, uint32(J+44)))
	kp = *(*int32)(unsafe.Add(a, uint32(J+32)))
	m.StepsLeft = b - 1
	Fn5740(m, kp, xo-kp)
	a = m.M
	b = m.StepsLeft
	xp = *(*int32)(unsafe.Add(a, uint32(J+48)))
	xq = *(*int32)(unsafe.Add(a, uint32(J+56)))
	m.StepsLeft = b - 1
	Fn5740(m, xp, xq*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, J, 108)
	a = m.M
	b = m.StepsLeft
	goto R
b1:
	xC = *(*int32)(unsafe.Add(a, _consts[22]))
	df = xC
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4979(m, df, 25285532, 0)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		f = df
		g = bF
		h = d
		i = am
		j = c
		k = an
		l = U
		n = aY
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 25
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	xJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a2 = xJ
	a3 = xI
	goto ca
cb:
	xL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fs = a2
	ft = xL
	kC = a3
	goto cr
cc:
	ks = xM
	goto cd
ce:
	xN = m.G1
	if base.B2i32(xN == 0)|base.B2i32(e == 26) != 0 {
		goto iJ
	}
	do = a2
iK:
	xQ = m.G1
	if xQ != 0 {
		goto iL
	}
	kt = 0
	if do < kt {
		fp = kt
		goto S
	}
	ku = do & 16777215
	xR = *(*int32)(unsafe.Add(a, _consts[57]))
	if xR <= ku {
		fp = 0
		goto S
	}
	xS = *(*int32)(unsafe.Add(a, uint32(ku<<4)+uint32(_consts[58])))
	fp = xS
S:
	kv = fp
iM:
	fq = kv
	goto cf
iJ:
	m.StepsLeft = b - 1
	xO = Fn4521(m, bH)
	a = m.M
	b = m.StepsLeft
	xP = m.G1
	if xP == 1 {
		f = aB
		g = a2
		h = d
		i = bH
		j = c
		k = a3
		l = dh
		n = di
		o = dj
		p = dk
		q = dl
		r = dm
		s = dn
		t = 26
		goto a
	}
	do = xO
	goto iK
iL:
	kv = do
	goto iM
cg:
	xU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dp = xU
	goto ch
ci:
	if dp != 0 {
		kz = dp
		goto co
	}
	xW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dq = xW
	goto cj
ck:
	m.StepsLeft = b - 1
	xY = Fn4521(m, dq)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		f = aB
		g = fq
		h = d
		i = dq
		j = c
		k = a3
		l = dh
		n = di
		o = dj
		p = dk
		q = dl
		r = dm
		s = dn
		t = 27
		goto a
	}
	dr = xY
	goto cl
cm:
	kw = 0
	if dr < kw {
		fr = kw
		goto T
	}
	kx = dr & 16777215
	x1 = *(*int32)(unsafe.Add(a, _consts[57]))
	if x1 <= kx {
		fr = 0
		goto T
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(kx<<4)+uint32(_consts[58])))
	fr = x2
T:
	ky = fr
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 76
	kA = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kA
	x4 = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = x4
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(aB+104))) = ft
	*(*int32)(unsafe.Add(a, uint32(aB+100))) = fs
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	m.G0 = c + 80
	m.StepsLeft = b
	return d
cu:
	x7 = *(*int32)(unsafe.Add(a, _consts[22]))
	ds = x7
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn4979(m, ds, 25285532, 0)
	a = m.M
	b = m.StepsLeft
	x9 = m.G1
	if x9 == 1 {
		f = ds
		g = fu
		h = d
		i = fv
		j = c
		k = fw
		l = fx
		n = fy
		o = fz
		p = fA
		q = fB
		r = fC
		s = fD
		t = 28
		goto a
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	yc = *(*int32)(unsafe.Add(a, _consts[22]))
	dt = yc
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4979(m, dt, 25285532, 0)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		f = dt
		g = fE
		h = d
		i = fF
		j = c
		k = fG
		l = fH
		n = fI
		o = fJ
		p = fK
		q = fL
		r = fM
		s = fN
		t = 29
		goto a
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	yh = *(*int32)(unsafe.Add(a, _consts[87]))
	du = yh
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4979(m, du, 25245989, 0)
	a = m.M
	b = m.StepsLeft
	yj = m.G1
	if yj == 1 {
		f = du
		g = fO
		h = d
		i = fP
		j = c
		k = fQ
		l = fR
		n = fS
		o = fT
		p = fU
		q = fV
		r = fW
		s = fX
		t = 30
		goto a
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	dw = c + 16
	goto cM
cN:
	dx = 0
	yn = m.G1
	if yn == 2 {
		goto iN
	}
	fZ = 25202390
	dy = dw
	kG = dx
	f0 = dx
	kH = dx
iO:
	yx = m.G1
	if yx == 2 {
		goto iP
	}
	f1 = dx
iQ:
	yE = m.G1
	if yE == 0 {
		goto iR
	}
	f3 = kG
	f4 = kH
iS:
	yF = m.G1
	kJ = 0
	if base.B2i32(yF == kJ)|base.B2i32(f1 == kJ) != 0 {
		goto iT
	}
	bb = f3
iU:
	yI = m.G1
	if yI == 0 {
		goto iV
	}
	f5 = f0
iW:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(f1 == 1) != 0 {
		goto iX
	}
iY:
	yN = m.G1
	if yN == 0 {
		goto iZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	yX = m.G1
	if yX == 1 {
		f = dw
		g = dv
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
	dz = kQ
	goto cO
iN:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 20
	yr = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(bI)))
	yt = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	yu = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	yv = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	yw = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fZ = ys
	dy = yw
	kG = yt
	f0 = yu
	kH = yv
	goto iO
V:
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = kP
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS + 4
	yT = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = kN
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = kO
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = f4
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 20
	kQ = 0
	goto U
iP:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 4
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	f1 = yD
	goto iQ
iR:
	kI = m.G0
	f2 = kI - 16
	m.G0 = f2
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = dy
	f3 = kI
	f4 = f2
	goto iS
iT:
	m.StepsLeft = b - 1
	yG = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	yH = m.G1
	if yH == 1 {
		kN = f3
		kO = f0
		kP = 0
		goto V
	}
	bb = yG
	goto iU
iV:
	kK = bb + 16
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	if yJ&32 != 0 {
		goto i0
	}
	kL = kK
i1:
	f5 = kL
	goto iW
i0:
	yK = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = yK
	goto i1
iX:
	m.StepsLeft = b - 1
	Fn9301(m, bb, f5, fZ, dy)
	a = m.M
	b = m.StepsLeft
	kM = 1
	yM = m.G1
	if yM == kM {
		kN = bb
		kO = f5
		kP = kM
		goto V
	}
	goto iY
iZ:
	m.G0 = f4 + 16
	kQ = bb
	goto U
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 68
	yZ = *(*int32)(unsafe.Add(a, _consts[87]))
	bK = yZ
	goto cQ
cR:
	kR = 0
	y1 = m.G1
	if y1 == 2 {
		goto i2
	}
	f7 = bK
	f8 = dz
	kS = kR
i3:
	y9 = m.G1
	if y9 == 2 {
		goto i4
	}
	f9 = kR
i5:
	zg = m.G1
	if zg == 0 {
		goto i6
	}
	dA = f8
	dB = kS
i7:
	zj = m.G1
	kT = 0
	if base.B2i32(zj == kT)|base.B2i32(f9 == kT) != 0 {
		goto i8
	}
	kU = dA
i9:
	zm = m.G1
	if zm != 0 {
		goto ja
	}
	dC = dB + 8
jb:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(f9 == 1) != 0 {
		goto jc
	}
	kV = dC
jd:
	zq = m.G1
	if zq == 0 {
		goto je
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	zA = m.G1
	if zA == 1 {
		f = dz
		g = bK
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
	dD = kY
	goto cS
i2:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 12
	y5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(f6)))
	y7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	y8 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f7 = y6
	f8 = y8
	kS = y7
	goto i3
X:
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = kX
	zt = m.G2
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv + 4
	zw = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = f7
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = kW
	*(*int32)(unsafe.Add(a, uint32(gb)+8)) = dB
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz + 12
	kY = 0
	goto W
i4:
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc - 4
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	f9 = zf
	goto i5
i6:
	zh = m.G0
	bL = zh - 16
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = f8
	m.StepsLeft = b - 1
	zi = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = zi
	dA = bL + 8
	dB = bL
	goto i7
i8:
	m.StepsLeft = b - 1
	zk = Fn9506(m, dA)
	a = m.M
	b = m.StepsLeft
	zl = m.G1
	if zl == 1 {
		kW = dA
		kX = 0
		goto X
	}
	kU = zk
	goto i9
ja:
	dC = kU
	goto jb
jc:
	ga = 1
	m.StepsLeft = b - 1
	zo = Fn7552(m, ga, dC, f7)
	a = m.M
	b = m.StepsLeft
	zp = m.G1
	if zp == ga {
		kW = dC
		kX = ga
		goto X
	}
	kV = zo
	goto jd
je:
	m.G0 = dB + 16
	kY = kV
	goto W
cT:
	zC = m.G1
	if zC == 2 {
		goto jf
	}
	gc = dD
jg:
	zJ = m.G1
	zK = m.G1
	if zK == 2 {
		goto jh
	}
	kZ = 0
ji:
	if base.B2i32(zJ == 0)|base.B2i32(kZ == 0) != 0 {
		goto jj
	}
jk:
	zS = m.G1
	if zS == 0 {
		goto jl
	}
jm:
	z3 = m.G1
	if z3 == 1 {
		f = dD
		g = bK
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
	goto cU
jf:
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF - 4
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	gc = zI
	goto jg
jn:
	zT = m.G2
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = 0
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	k0 = 4
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX + k0
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = gc
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + k0
	goto jm
jh:
	zL = m.G2
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = zN - 4
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	kZ = zQ
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn5174(m, gc, 6, 10)
	a = m.M
	b = m.StepsLeft
	zR = m.G1
	if zR == 1 {
		goto jn
	}
	goto jk
jl:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	z6 = *(*int32)(unsafe.Add(a, _consts[22]))
	dE = z6
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn4979(m, dE, 25285532, 0)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		f = dE
		g = gd
		h = d
		i = ge
		j = c
		k = gf
		l = gg
		n = gh
		o = gi
		p = gj
		q = gk
		r = gl
		s = gm
		t = 34
		goto a
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	k2 = 0
	Ab = m.G1
	if Ab == 2 {
		goto jo
	}
	bc = dG
	gx = dF
	gy = dH
	gz = k2
jp:
	Ak = m.G1
	if Ak == 2 {
		goto jq
	}
	bM = k2
jr:
	Ar = m.G1
	k3 = 0
	if base.B2i32(Ar == k3)|base.B2i32(bM == k3) != 0 {
		goto js
	}
	aF = gz
jt:
	Au = m.G1
	if base.B2i32(Au == 0)|base.B2i32(bM == 1) != 0 {
		goto ju
	}
jv:
	Aw = m.G1
	if base.B2i32(Aw == 0)|base.B2i32(bM == 2) != 0 {
		goto jw
	}
	k6 = bc
jx:
	Az = m.G1
	if Az == 0 {
		goto jy
	}
	dJ = k6
jz:
	AB = m.G1
	if base.B2i32(AB == 0)|base.B2i32(bM == 3) != 0 {
		goto jA
	}
	k7 = dJ
jB:
	AE = m.G1
	if AE == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	AO = m.G1
	if AO == 1 {
		f = gn
		g = dF
		h = gp
		i = dG
		j = aE
		k = dH
		l = gq
		n = gr
		o = gs
		p = gt
		q = gu
		r = gv
		s = gw
		t = 35
		goto a
	}
	gA = k8
	goto c3
jo:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 16
	Af = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(dI)))
	Ah = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	Ai = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	Aj = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bc = Ag
	gx = Aj
	gy = Ah
	gz = Ai
	goto jp
e:
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = dM
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 4
	AK = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dK
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = dL
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN + 16
	k8 = 0
	goto Y
jq:
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An - 4
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	bM = Aq
	goto jr
js:
	m.StepsLeft = b - 1
	As = Fn9442(m, 25366568, 26)
	a = m.M
	b = m.StepsLeft
	At = m.G1
	if At == 1 {
		dK = bc
		dL = gz
		dM = 0
		goto e
	}
	aF = As
	goto jt
ju:
	m.StepsLeft = b - 1
	Fn10414(m, bc, gx, gy, aF)
	a = m.M
	b = m.StepsLeft
	k4 = 1
	Av = m.G1
	if Av == k4 {
		dK = bc
		dL = aF
		dM = k4
		goto e
	}
	goto jv
jw:
	k5 = 1
	m.StepsLeft = b - 1
	Ax = Fn9457(m, aF, 25366528, k5)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == k5 {
		dK = bc
		dL = aF
		dM = 2
		goto e
	}
	k6 = Ax
	goto jx
jy:
	AA = *(*int32)(unsafe.Add(a, _consts[88]))
	dJ = AA
	goto jz
jA:
	m.StepsLeft = b - 1
	AC = Fn4983(m, dJ, aF)
	a = m.M
	b = m.StepsLeft
	AD = m.G1
	if AD == 1 {
		dK = dJ
		dL = aF
		dM = 3
		goto e
	}
	k7 = AC
	goto jB
jC:
	k8 = k7
	goto Y
c4:
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 76
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 72
	goto c5
c6:
	AR = m.G1
	if AR == 2 {
		goto jD
	}
	gB = gA
jE:
	AY = m.G1
	AZ = m.G1
	if AZ == 2 {
		goto jF
	}
	k9 = 0
jG:
	if base.B2i32(AY == 0)|base.B2i32(k9 == 0) != 0 {
		goto jH
	}
jI:
	A7 = m.G1
	if A7 == 0 {
		goto jJ
	}
jK:
	Bi = m.G1
	if Bi == 1 {
		f = gA
		g = dF
		h = gp
		i = dG
		j = aE
		k = dH
		l = gq
		n = gr
		o = gs
		p = gt
		q = gu
		r = gv
		s = gw
		t = 36
		goto a
	}
	goto c7
jD:
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU - 4
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	gB = AX
	goto jE
jL:
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = 0
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	la = 4
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc + la
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = gB
	Bf = m.G2
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = Bh + la
	goto jK
jF:
	A0 = m.G2
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = A2 - 4
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	k9 = A5
	goto jG
jH:
	m.StepsLeft = b - 1
	Fn5174(m, gB, 6, 10)
	a = m.M
	b = m.StepsLeft
	A6 = m.G1
	if A6 == 1 {
		goto jL
	}
	goto jI
jJ:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, am, an, ao, ap, aq, x, ar, as, at, d, y, G, au, av, aw int32
	var ax, ay, az, aA, z, aB, H, A, e, aC, aD, aE, I, J, aF, K int32
	var aG, aH, B, aI, C, aJ, i, aK, aL, aM, aN, aO, j, aP, aQ, aR int32
	var aS, c, k, L, N, aT, aU, aV, aW, aX, aY, aZ, D, a0, a1, O int32
	var l, f, a2, P, Q, n, R, a3, S, a4, g, a5, T, a6, a7, o int32
	var a8, U, p, q, a9, ba, V, bb, E, bc, W, X, r, Y, bd, h int32
	var s, be, bf, Z, aa, ab, bg, bh, ac, ad, t, bi, ae, af, ag, bj int32
	var bk, bl, bm, bn, bo, u, bp, bq, br, ah, ai, bs, aj, v, bt, ak int32
	var al, bu, bv, bw, bx, by, bz, F, bA, bB, bC int32
	w = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	d = l0
	y = l1
	G = w
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	z = w
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	A = w
	e = G
l:
	aC = m.G1
	aD = m.G1
	if aD != 0 {
		goto m
	}
	if A != 0 {
		v = e
		goto a
	}
	if d&3 != 0 {
		v = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	I = base.B2i32(aE&30 != 2)
n:
	if I != 0 {
		goto o
	}
	J = 1
p:
	if J != 0 {
		goto q
	}
	C = d
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(z == 1) != 0 {
		goto s
	}
	aj = e
t:
	v = aj
a:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	as = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = ar
	y = as
	G = at
	goto h
d:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = al
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	m.StepsLeft = b
	return 0
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	z = aA
	goto j
k:
	H = 0
	A = base.B2i32(d == H)
	e = H
	goto l
m:
	I = A
	goto n
o:
	J = aC
	goto p
q:
	aF = m.G1
	K = 0
	if base.B2i32(aF == K)|base.B2i32(z == K) != 0 {
		goto v
	}
	B = d
w:
	aI = m.G1
	if aI|B == 0 {
		v = e
		goto a
	}
	C = B
	goto r
v:
	m.StepsLeft = b - 1
	aG = Fn10567(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ak = d
		al = 0
		goto d
	}
	B = aG
	goto w
s:
	i = 0
	aK = m.G1
	if aK == 2 {
		goto x
	}
	c = C
	k = y
	L = i
	N = i
y:
	aT = m.G1
	if aT == 2 {
		goto z
	}
	D = i
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	l = L
	f = N
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	n = l
	R = i
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	g = n
G:
	a5 = m.G1
	T = 0
	if base.B2i32(a5 == T)|base.B2i32(D == T) != 0 {
		goto H
	}
	o = c
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	p = o
	q = g
K:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(D == 1) != 0 {
		goto L
	}
	E = p
M:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	X = E
	r = q
O:
	if r&131072 != 0 {
		goto P
	}
	Y = 1610612736
Q:
	bd = m.G1
	if bd == 0 {
		aa = r
		ab = Y
		goto R
	}
	h = X
	s = r
b:
	be = m.G1
	if be != 0 {
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+8)))
	Z = bf
T:
	aa = s
	ab = Z
R:
	bg = m.G1
	if bg == 0 {
		goto U
	}
	ad = aa
V:
	t = ad
c:
	bi = m.G1
	if bi == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = 1
	bs = m.G1
	if bs == ai {
		ak = C
		al = ai
		goto d
	}
	aj = ah
	goto t
x:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = aP
	k = aQ
	L = aR
	N = aS
	goto y
f:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ah = 0
	goto e
z:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	D = aZ
	goto A
B:
	a1 = m.G0
	O = a1 - 16
	m.G0 = O
	l = base.B2i32(c == 0)
	f = O
	goto C
D:
	if l != 0 {
		h = c
		s = l
		goto b
	}
	P = c & 3
	if P != 0 {
		h = c
		s = P
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	n = Q
	R = base.B2i32(Q&31 != 26)
	goto E
F:
	if base.B2i32(R == 0)&base.B2i32(n&127002 != 53274) != 0 {
		X = c
		r = n
		goto O
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	a4 = base.B2i32(S&4 == 0)
	if S&4 == 0 {
		h = c
		s = a4
		goto b
	}
	g = 0
	goto G
H:
	m.StepsLeft = b - 1
	a6 = Fn10567(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		ae = c
		af = g
		ag = 0
		goto f
	}
	o = a6
	goto I
J:
	if o == 0 {
		t = g
		goto c
	}
	U = o + 12
	if U == 0 {
		t = g
		goto c
	}
	p = U
	q = f + 12
	goto K
L:
	m.StepsLeft = b - 1
	ba = Fn9322(m, p, k, q)
	a = m.M
	b = m.StepsLeft
	V = 1
	bb = m.G1
	if bb == V {
		ae = p
		af = q
		ag = V
		goto f
	}
	E = ba
	goto M
N:
	if E != 0 {
		goto X
	}
	W = 0
Y:
	t = W
	goto c
X:
	W = 6
	goto Y
P:
	Y = 1879048193
	goto Q
S:
	Z = h
	goto T
U:
	m.StepsLeft = b - 1
	bh = Fn9244(m, ab, k, f+11)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto Z
	}
	ac = 0
aa:
	ad = ac
	goto V
Z:
	ac = 6
	goto aa
W:
	m.G0 = f + 16
	ah = t
	goto e
u:
	m.StepsLeft = b
	return v
}
func Fn11162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h9, ia, ib, ic, id, j, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, iu, iv, iw, h, k, g, af, E, ai, fE int32
	var fF, fG, fH, fI, fJ, fK, bu, dC, bv, bw, l, ix, iy, iz, iA, iB int32
	var iC, iD, B, iE, fL, fM, dD, fN, iF, fO, iG, fP, fQ, fR, fS, bZ int32
	var bx, dE, dF, aj, u, by, iH, iI, fT, iJ, fU, iK, iL, iM, c, b0 int32
	var d, bz, b1, iN, fV, iO, iP, fW, fX, iQ, iR, b2, b3, iS, fY, iT int32
	var b4, b5, iU, b6, dG, iV, fZ, f0, iW, f1, f2, f3, a9, i, e, p int32
	var n, q, r, iX, iY, iZ, i0, i1, f4, f5, i2, f6, f7, b7, aI, b8 int32
	var i3, f8, i4, i5, dH, i6, f9, ga, i7, i8, gb, gc, i9, ja, jb, jc int32
	var jd, bA, gd, b9, ge, je, gf, gg, jf, ca, C, gh, gi, gj, jg, jh int32
	var ji, jj, dI, dJ, t, cb, v, w, jk, jl, jm, ab, x, jn, jo, ba int32
	var aJ, gk, jp, dK, gl, bB, dL, gm, jq, gn, cc, gp, gq, gr, gs, gt int32
	var gu, jr, js, gv, F, bb, bc, as, dM, jt, gw, ju, dN, dO, dP, bC int32
	var jv, jw, aK, cd, bd, aL, gx, dQ, jx, dR, gy, jy, bD, bE, dS, bF int32
	var jz, gz, ce, jA, gA, gB, gC, gD, at, bG, dT, ac, cf, aM, bH, be int32
	var jB, aN, jC, bI, dU, jD, jE, gE, gF, dV, jF, au, av, aw, ax, aO int32
	var aP, jG, jH, jI, cg, jJ, bJ, dW, gG, jK, gH, ch, gI, gJ, aQ, ay int32
	var aR, aS, aT, jL, jM, az, jN, dX, jO, jP, gK, jQ, ci, jR, bK, dY int32
	var gL, jS, gM, cj, gN, gO, gP, gQ, ck, cl, cm, cn, bL, co, cp, cq int32
	var cr, jT, gR, gS, bf, bg, bh, bi, bj, bk, bl, bm, bn, jU, cs, dZ int32
	var ct, gT, jV, jW, jX, d0, d1, d2, gU, gV, bo, gW, gX, d3, gY, d4 int32
	var d5, gZ, g0, g1, jY, g2, jZ, g3, j0, g4, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, j1, g5, j2, j3, j4, j5 int32
	var j6, j7, j8, g6, j9, ka, kb, kc, kd, ke, kf, g7, kg, kh, g8, g9 int32
	var em, ki, ha, hb, kj, kk, kl, km, kn, ko, kp, hc, kq, kr, ks, kt int32
	var ku, kv, kw, cu, cv, hd, en, eo, ep, bM, cw, eq, er, es, et, eu int32
	var ev, ew, ex, kx, ky, cx, kz, kA, kB, bN, ey, cy, cz, cA, cB, bO int32
	var bP, bQ, bR, cC, cD, cE, cF, cG, cH, kC, kD, cI, kE, kF, kG, ez int32
	var eA, eB, eC, eD, eE, cJ, eF, eG, eH, eI, eJ, eK, eL, eM, eN, kH int32
	var he, kI, kJ, kK, kL, kM, hf, kN, kO, eO, hg, kP, kQ, kR, kS, kT int32
	var kU, kV, hh, kW, kX, cK, kY, eP, eQ, kZ, hi, k0, k1, k2, k3, k4 int32
	var k5, k6, k7, hj, k8, k9, la, lb, lc, eR, cL, eS, eT, eU, cM, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, ld, hk, hl, hm, cN, cO, cP int32
	var bS, cQ, bT, cR, cS, cT, cU, cV, cW, cX, cY, le, e5, hn, lf, ho int32
	var cZ, hp, hq, hr, c0, bU, c1, c2, c3, c4, c5, bV, c6, c7, c8, c9 int32
	var da, db, dc, dd, lg, hs, ht, aU, aV, ak, aW, aA, aX, aY, aZ, ad int32
	var al, a0, a1, a2, a3, a4, a5, lh, e6, hu, hv, bp, hw, hx, e7, hy int32
	var hz, hA, e8, hB, hC, hD, li, hE, lj, hF, lk, a6, am, y, z, bq int32
	var s, an, ao, ap, aB, ae, aC, aD, aE, aF, aG, ll, hG, lm, bW, ln int32
	var de, lo, bX, lp, df, lq, dg, lr, e9, ls, lt, lu, dh, di, dj, dk int32
	var lv, lw, lx, hH, fa, ag, br, bs, ly, hI, lz, hJ, hK, hL, fb, fc int32
	var fd, lA, hM, hN, hO, hP, hQ, bt, hR, fe, lB, hS, lC, lD, lE, lF int32
	var dl, dm, dn, do, dp, lG, lH, lI, ff, lJ, hT, hU, hV, fg, fh, hW int32
	var lK, hX, hY, fi, fj, fk, fl, fm, fn, lL, fo, fp, fq, fr, hZ, h0 int32
	var lM, lN, lO, h1, lP, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, lQ, lR, lS, lT, lU, lV, o, lW, lX int32
	var lY int32
	var h2, lZ, l6, fs, dq, h3, ft, fu, bY, dr, ah, f, h4, h5, D, h6 int64
	var aq, ds, dt, h7, du, l7, fv, fw, fx, fy, fz, dv, dw, fA, fB, fC int64
	var fD, dx, dy, dz, dA, a7, a8, dB, h8, ar, aH, Z, aa int64
	A = 0
	h2 = 0
	h9 = m.G1
	if h9 == 2 {
		goto r
	}
	h = l0
	k = l1
	g = l2
	af = l3
	E = l4
	ai = l5
	fE = A
	fF = A
	fG = A
	fH = A
	fI = A
	fJ = A
	fK = A
	fs = h2
	bu = A
	dC = A
	bv = A
	bw = A
	dq = h2
	l = A
s:
	ix = m.G1
	if ix == 2 {
		goto t
	}
	B = A
u:
	iE = m.G1
	if iE == 0 {
		goto v
	}
	bZ = fE
	bx = fF
	dE = fG
	dF = fH
	aj = fI
	u = fJ
	by = fK
w:
	iH = m.G1
	if iH == 0 {
		goto x
	}
	c = bZ
	b0 = bx
	d = dE
	bz = dF
	fu = fs
	b1 = dC
y:
	iN = m.G1
	if iN == 0 {
		goto z
	}
	b2 = b0
	b3 = bz
A:
	iS = m.G1
	fY = 0
	if base.B2i32(iS == fY)|base.B2i32(B == fY) != 0 {
		goto B
	}
C:
	b4 = b2
	b5 = b3
e:
	iU = m.G1
	if iU == 0 {
		goto D
	}
	a9 = b4
	i = b5
	e = by
	ah = fu
	p = bu
	n = b1
	q = bv
	r = bw
	f = dq
E:
	iX = m.G1
	if iX == 0 {
		goto F
	}
	b7 = af
	aI = a9
	b8 = aj
G:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(B == 1) != 0 {
		goto H
	}
I:
	i5 = m.G1
	if i5 == 0 {
		goto J
	}
	C = b7
	gh = ai
	gi = aI
	gj = b8
K:
	jg = m.G1
	if jg == 0 {
		goto L
	}
	t = E
	cb = gh
	v = gi
	w = gj
	D = ah
M:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(B == 2) != 0 {
		goto N
	}
O:
	jm = m.G1
	if jm == 0 {
		goto P
	}
	gq = C
	gr = t
	gs = cb
	gt = v
	gu = w
	h6 = D
Q:
	jr = m.G1
	if jr != 0 {
		goto R
	}
	js = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gv = js
S:
	F = gq
	bb = gr
	bc = gt
	as = gu
	aq = h6
	dM = gv
T:
	jt = m.G1
	if jt == 0 {
		goto U
	}
	at = k
	bG = dM
	dT = bc
	ac = p
	cf = n
	aM = q
	bH = r
	be = l
V:
	jB = m.G1
	if jB == 0 {
		goto W
	}
	au = bb
	av = bG
	aw = dT
	ax = i
	aO = as
	aP = cf
X:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(B == 3) != 0 {
		goto Y
	}
Z:
	jI = m.G1
	if jI == 0 {
		goto aa
	}
	gJ = au
	aQ = av
	ay = aw
	aR = ax
	aS = aO
	aT = aP
ab:
	jL = m.G1
	if jL == 0 {
		goto ac
	}
	az = gJ
ad:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(B == 4) != 0 {
		goto ae
	}
af:
	jP = m.G1
	if jP == 0 {
		goto ag
	}
	gO = h
	gP = at
	gQ = c
ah:
	ck = gO
	cl = gP
	cm = az
	cn = aQ
	bL = gQ
	co = ay
	cp = aR
	cq = aS
	cr = aT
f:
	jT = m.G1
	if jT == 0 {
		goto ai
	}
	gS = ck
aj:
	bf = gS
	bg = cl
	bh = cm
	bi = cn
	bj = bL
	bk = co
	bl = cp
	bm = cq
	bn = cr
c:
	jU = m.G1
	if jU == 0 {
		goto ak
	}
	d6 = bf
	d7 = bg
	d8 = F
	d9 = bh
	ea = bi
	eb = bj
	ec = bk
	ed = d
	ee = bl
	ef = bm
	eg = e
	fw = aq
	eh = ac
	ei = bn
	ej = aM
	ek = bH
	fx = f
	el = be
al:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(B == 5) != 0 {
		goto am
	}
an:
	kw = m.G1
	if kw == 0 {
		goto ao
	}
	cu = d6
	cv = d7
	hd = d8
	en = d9
	eo = ea
	ep = eb
	bM = ec
	cw = ed
	eq = ee
	er = ef
	es = eg
	fy = fw
	et = eh
	eu = ei
	ev = ej
	ew = ek
	fz = fx
	ex = el
ap:
	kx = m.G1
	if kx == 0 {
		goto aq
	}
	cx = hd
ar:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(B == 6) != 0 {
		goto as
	}
at:
	kB = m.G1
	if kB == 0 {
		goto au
	}
	bN = cu
	ey = cv
	cy = cx
	cz = en
	cA = eo
	cB = ep
	bO = bM
	bP = cw
	bQ = eq
	bR = er
	cC = es
	dv = fy
	cD = et
	cE = eu
	cF = ev
	cG = ew
	dw = fz
	cH = ex
j:
	kC = m.G1
	if kC == 0 {
		goto av
	}
	cI = ey
aw:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(B == 7) != 0 {
		goto ax
	}
ay:
	kG = m.G1
	if kG == 0 {
		goto az
	}
	ez = bN
	eA = cI
	eB = cy
	eC = cz
	eD = cA
	eE = cB
	cJ = bO
	eF = bP
	eG = bQ
	eH = bR
	eI = cC
	fA = dv
	eJ = cD
	eK = cE
	eL = cF
	eM = cG
	fB = dw
	eN = cH
aA:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(B == 8) != 0 {
		goto aB
	}
aC:
	lc = m.G1
	if lc == 0 {
		goto aD
	}
	eR = ez
	cL = eA
	eS = eB
	eT = eC
	eU = eD
	cM = eE
	eV = cJ
	eW = eF
	eX = eG
	eY = eH
	eZ = eI
	fC = fA
	e0 = eJ
	e1 = eK
	e2 = eL
	e3 = eM
	fD = fB
	e4 = eN
aE:
	ld = m.G1
	if ld == 0 {
		goto aF
	}
	hk = cM
aG:
	hl = eR
	hm = cL
	cN = eS
	cO = eT
	cP = eU
	bS = hk
	cQ = eV
	bT = eW
	cR = eX
	cS = eY
	cT = eZ
	dx = fC
	cU = e0
	cV = e1
	cW = e2
	cX = e3
	dy = fD
	cY = e4
aH:
	le = m.G1
	if le == 0 {
		goto aI
	}
	hq = hl
	hr = hm
aJ:
	c0 = hq
	bU = hr
	c1 = cN
	c2 = cO
	c3 = cP
	c4 = bS
	c5 = cQ
	bV = bT
	c6 = cR
	c7 = cS
	c8 = cT
	dz = dx
	c9 = cU
	da = cV
	db = cW
	dc = cX
	dA = dy
	dd = cY
g:
	lg = m.G1
	if lg == 0 {
		goto aK
	}
	ht = c0
aL:
	aU = ht
	aV = bU
	ak = c1
	aW = c2
	aA = c3
	aX = c4
	aY = c5
	aZ = bV
	ad = c6
	al = c7
	a0 = c8
	a7 = dz
	a1 = c9
	a2 = da
	a3 = db
	a4 = dc
	a8 = dA
	a5 = dd
b:
	lh = m.G1
	if lh == 0 {
		goto aM
	}
	a6 = aU
	am = aV
	y = ak
	z = aW
	bq = aA
	s = aX
	an = aY
	ao = aZ
	ap = ad
	aB = al
	ae = a0
	ar = a7
	aC = a1
	aD = a2
	aE = a3
	aF = a4
	aH = a8
	aG = a5
d:
	ll = m.G1
	if ll == 0 {
		goto aN
	}
	bW = bq
aO:
	ln = m.G1
	if ln == 0 {
		goto aP
	}
	de = a6
aQ:
	lo = m.G1
	if lo == 0 {
		goto aR
	}
	dh = de
	di = am
	dj = g
	dk = an
aS:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(B == 9) != 0 {
		goto aT
	}
	hH = di
aU:
	fa = dh
	ag = hH
	br = dj
	bs = dk
k:
	ly = m.G1
	if ly == 0 {
		goto aV
	}
	hL = fa
	fb = ag
	fc = br
	fd = bs
aW:
	lA = m.G1
	if lA == 0 {
		goto aX
	}
	hO = hL
	hP = fb
aY:
	hQ = hO
	bt = hP
	hR = fc
	fe = fd
aZ:
	lB = m.G1
	if lB == 0 {
		goto a0
	}
	dl = hQ
	dm = bt
	dn = hR
	do = y
	dp = z
a1:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(B == 10) != 0 {
		goto a2
	}
	ff = dm
a3:
	lJ = m.G1
	if lJ == 0 {
		goto a4
	}
	hT = dl
	hU = ff
	hV = dn
	fg = do
	fh = dp
	hW = fe
a5:
	lK = m.G1
	if lK == 0 {
		goto a6
	}
	hY = hT
a7:
	fi = hY
	fj = hU
	fk = hV
	fl = fg
	fm = fh
	fn = hW
l:
	lL = m.G1
	if lL == 0 {
		goto a8
	}
	fo = fi
	fp = fj
	fq = fk
	fr = fl
	hZ = fm
	h0 = fn
a9:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(B == 11) != 0 {
		goto ba
	}
	h1 = s
bb:
	lP = m.G1
	if lP == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 88
	id = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(j)))
	ig = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(j)+24))
	il = *(*int32)(unsafe.Add(a, uint32(j)+28))
	im = *(*int32)(unsafe.Add(a, uint32(j)+32))
	in = *(*int32)(unsafe.Add(a, uint32(j)+36))
	io = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ip = *(*int32)(unsafe.Add(a, uint32(j)+44))
	iq = *(*int32)(unsafe.Add(a, uint32(j)+48))
	lZ = *(*int64)(unsafe.Add(a, uint32(j)+52))
	ir = *(*int32)(unsafe.Add(a, uint32(j)+60))
	is = *(*int32)(unsafe.Add(a, uint32(j)+64))
	it = *(*int32)(unsafe.Add(a, uint32(j)+68))
	iu = *(*int32)(unsafe.Add(a, uint32(j)+72))
	l6 = *(*int64)(unsafe.Add(a, uint32(j)+76))
	iv = *(*int32)(unsafe.Add(a, uint32(j)+84))
	iw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = ie
	k = iw
	g = ig
	af = ih
	E = ii
	ai = ij
	fE = ik
	fF = il
	fG = im
	fH = in
	fI = io
	fJ = ip
	fK = iq
	fs = lZ
	bu = ir
	dC = is
	bv = it
	bw = iu
	dq = l6
	l = iv
	goto s
a:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = Y
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(o)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(o)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = X
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 88
	m.StepsLeft = b
	return 0
t:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	B = iD
	goto u
v:
	fL = m.G0
	fM = 4
	dD = *(*int32)(unsafe.Add(a, uint32(g+fM)))
	fN = 8
	iF = *(*int32)(unsafe.Add(a, uint32(dD+fN)))
	fO = 2
	iG = *(*int32)(unsafe.Add(a, uint32(dD+fM)))
	fP = iG << (uint(fO) % 32)
	fQ = 28
	fR = iF<<(uint(fO)%32) + af + fP + fQ
	fS = *(*int32)(unsafe.Add(a, uint32(h+fN)))
	bZ = base.B2i32(uint32(fS-fQ) <= uint32(fR))
	bx = dD
	dE = fP
	dF = fR
	aj = fL
	u = fL
	by = fS
	goto w
x:
	if bZ != 0 {
		d6 = h
		d7 = k
		d8 = af
		d9 = E
		ea = ai
		eb = bZ
		ec = bx
		ed = dE
		ee = dF
		ef = aj
		eg = by
		fw = fs
		eh = bu
		ei = dC
		ej = bv
		ek = bw
		fx = dq
		el = l
		goto al
	}
	iI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	h3 = *(*int64)(unsafe.Add(a, uint32(bx+16)))
	fT = base.I32_wrap_i64(h3)
	ft = h3 & 1
	iJ = base.B2i32(ft == 0)
	if ft == 0 {
		goto bd
	}
	fU = bx + 17
be:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+1)))
	iL = *(*int32)(unsafe.Add(a, uint32(k)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	c = iM
	b0 = iK & 16
	d = iI
	bz = fT
	fu = ft
	b1 = iJ
	goto y
bd:
	fU = fT
	goto be
z:
	if b0 != 0 {
		b4 = b0
		b5 = bz
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k+8)))
	iO = base.B2i32(fV == 0)
	if fV == 0 {
		b4 = iO
		b5 = bz
		goto e
	}
	if c&1 != 0 {
		goto bf
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fW = iP
bg:
	fX = fW & 1280
	if fX != 0 {
		b4 = fX
		b5 = bz
		goto e
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(by)))
	iR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b2 = iR
	b3 = iQ
	goto A
bf:
	fW = int32(uint32(c) >> 4)
	goto bg
B:
	m.StepsLeft = b - 1
	Fn11177(m, b2, g, b3)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		G = h
		H = k
		I = g
		J = af
		K = E
		L = ai
		N = c
		O = b2
		P = d
		Q = b3
		R = aj
		S = by
		Z = fu
		T = bu
		U = b1
		V = bv
		W = bw
		aa = dq
		X = l
		Y = 0
		goto a
	}
	goto C
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bY = *(*int64)(unsafe.Add(a, uint32(b6+16)))
	dr = bY & 1
	dG = c & 1
	if dG != 0 {
		goto bh
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fZ = iV
bi:
	if fZ&64 != 0 {
		goto bj
	}
	f0 = base.I32_wrap_i64(bY)
	iW = base.B2i32(dr == 0)
	if dr == 0 {
		goto bk
	}
	f1 = b6 + 17
bl:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f1))))
	f3 = f2 & 24958
	a9 = b6
	i = f0
	e = dG
	ah = dr
	p = f3
	n = f2
	q = iW
	r = base.B2i32(f3 == 0)
	f = bY
	goto E
bh:
	fZ = int32(uint32(c) >> 4)
	goto bi
bj:
	a6 = h
	am = k
	y = af
	z = E
	bq = ai
	s = c
	an = b6
	ao = d
	ap = base.I32_wrap_i64(bY)
	aB = aj
	ae = dG
	ar = dr
	aC = bu
	aD = b1
	aE = bv
	aF = bw
	aH = bY
	aG = l
	goto d
bk:
	f1 = f0
	goto bl
F:
	if r == 0 {
		goto bm
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	f4 = base.I32_wrap_i64(ah)
	if f4 == 0 {
		goto bn
	}
	f6 = f4
	f7 = int32(uint32(i) >> 24)
bo:
	b7 = i1
	aI = f7
	b8 = f6
	goto G
bm:
	iY = base.B2i32(p == 2)
	if p == 2 {
		C = af
		gh = iY
		gi = a9
		gj = aj
		goto K
	}
	iZ = base.B2i32(n&24700 != 16)
	if n&24700 != 16 {
		a6 = h
		am = k
		y = af
		z = E
		bq = iZ
		s = c
		an = a9
		ao = d
		ap = i
		aB = aj
		ae = e
		ar = ah
		aC = p
		aD = n
		aE = q
		aF = r
		aH = f
		aG = l
		goto d
	}
	i0 = base.B2i32(e == 0)
	if e == 0 {
		gq = af
		gr = E
		gs = i0
		gt = a9
		gu = aj
		h6 = ah
		goto Q
	}
	F = af
	bb = E
	bc = a9
	as = aj
	aq = ah
	dM = int32(uint32(c) >> 4)
	goto T
bn:
	f5 = i + 8
	i2 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = f5
	f7 = i2
	goto bo
H:
	m.StepsLeft = b - 1
	Fn11150(m, b7, k, c, aI)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	i4 = m.G1
	if i4 == f8 {
		G = h
		H = k
		I = g
		J = b7
		K = E
		L = ai
		N = c
		O = aI
		P = d
		Q = i
		R = b8
		S = e
		Z = ah
		T = p
		U = n
		V = q
		W = r
		aa = f
		X = l
		Y = f8
		goto a
	}
	goto I
J:
	dH = *(*int32)(unsafe.Add(a, uint32(k+16)))
	i6 = base.B2i32(aI != dH)
	if aI != dH {
		cu = h
		cv = dH
		hd = i6
		en = E
		eo = ai
		ep = c
		bM = aI
		cw = d
		eq = i
		er = b8
		es = e
		fy = ah
		et = p
		eu = n
		ev = q
		ew = r
		fz = f
		ex = l
		goto ap
	}
	if e == 0 {
		goto bp
	}
	if c&528 != 0 {
		goto bq
	}
	ga = int32(uint32(c) >> 4)
br:
	if ga&4 != 0 {
		goto m
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	gb = 786432
	if i8&gb != gb {
		goto m
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
bp:
	f9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f9&8225 == 0 {
		ga = f9
		goto br
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
bq:
	m.G0 = u
	m.StepsLeft = b
	return 0
m:
	gc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(gc+85))))
	if i9&2 == 0 {
		goto n
	}
	ja = *(*int32)(unsafe.Add(a, _consts[89]))
	if ja != 0 {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(gc)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+4)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = jd
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = bA | 524288
	if bA != gd {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 5036
	m.G0 = u
	m.StepsLeft = b
	return 0
n:
	if e != 0 {
		goto bv
	}
	je = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gf = je
bw:
	if gf&128 != 0 {
		goto bx
	}
	gg = 5038
	if 3 < E {
		ca = gg
		goto h
	}
	if 5 < ai {
		ca = gg
		goto h
	}
	jf = *(*int32)(unsafe.Add(a, uint32(E*24+ai<<2)+uint32(_consts[90])))
	ca = jf
h:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ca
	m.G0 = u
	m.StepsLeft = b
	return 0
bt:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bA == b9 {
		goto by
	}
	ge = b9
bz:
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	if b9 != bA {
		bA = b9
		goto bs
	}
	goto bu
by:
	ge = gd
	goto bz
bv:
	gf = int32(uint32(c) >> 4)
	goto bw
bx:
	ca = 5037
	goto h
L:
	jh = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if base.I32_wrap_i64(ah) == 0 {
		goto bA
	}
	h4 = int64(uint64(f) >> 56)
	dI = int32(uint32(i) >> 24)
	h5 = h4
	dJ = base.I32_wrap_i64(h4)
bB:
	t = dJ
	cb = jh
	v = dI
	w = dJ + dI
	D = h5
	goto M
bA:
	ji = *(*int32)(unsafe.Add(a, uint32(i+8)))
	jj = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dI = ji
	h5 = ah
	dJ = jj
	goto bB
N:
	m.StepsLeft = b - 1
	Fn11150(m, cb, k, c, w)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		G = h
		H = k
		I = g
		J = C
		K = t
		L = cb
		N = c
		O = v
		P = d
		Q = i
		R = w
		S = e
		Z = D
		T = p
		U = n
		V = q
		W = r
		aa = f
		X = l
		Y = 2
		goto a
	}
	goto O
P:
	ab = *(*int32)(unsafe.Add(a, uint32(k+16)))
	x = ab - v
	jn = base.B2i32(x < 0)
	if x < 0 {
		bN = h
		ey = jn
		cy = C
		cz = t
		cA = x
		cB = c
		bO = v
		bP = d
		bQ = ab
		bR = w
		cC = e
		dv = D
		cD = p
		cE = n
		cF = q
		cG = r
		dw = f
		cH = l
		goto j
	}
	jo = base.B2i32(t < x)
	if t < x {
		bN = h
		ey = jo
		cy = C
		cz = t
		cA = x
		cB = c
		bO = v
		bP = d
		bQ = ab
		bR = w
		cC = e
		dv = D
		cD = p
		cE = n
		cF = q
		cG = r
		dw = f
		cH = l
		goto j
	}
	if e == 0 {
		goto bC
	}
	dK = c & 528
	gl = base.B2i32(c&2048 == 0)
	if c&2048 == 0 {
		eR = gl
		cL = dK
		eS = C
		eT = t
		eU = x
		cM = c
		eV = v
		eW = d
		eX = ab
		eY = w
		eZ = e
		fC = D
		e0 = p
		e1 = n
		e2 = q
		e3 = r
		fD = f
		e4 = l
		goto aE
	}
	if dK != 0 {
		aU = gl
		aV = dK
		ak = C
		aW = t
		aA = x
		aX = c
		aY = v
		aZ = d
		ad = ab
		al = w
		a0 = e
		a7 = D
		a1 = p
		a2 = n
		a3 = q
		a4 = r
		a8 = f
		a5 = l
		goto b
	}
	bB = int32(uint32(c) >> 4)
bD:
	dL = 5039
	gm = bB & 4
	if gm != 0 {
		c0 = gm
		bU = dL
		c1 = C
		c2 = t
		c3 = x
		c4 = bB
		c5 = v
		bV = d
		c6 = ab
		c7 = w
		c8 = e
		dz = D
		c9 = p
		da = n
		db = q
		dc = r
		dA = f
		dd = l
		goto g
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gn = *(*int32)(unsafe.Add(a, uint32(jq)))
	cc = 786432
	gp = base.B2i32(gn&cc == cc)
	if gn&cc == cc {
		aU = gp
		aV = dL
		ak = C
		aW = t
		aA = x
		aX = bB
		aY = v
		aZ = d
		ad = ab
		al = w
		a0 = e
		a7 = D
		a1 = p
		a2 = n
		a3 = q
		a4 = r
		a8 = f
		a5 = l
		goto b
	}
	c0 = gp
	bU = dL
	c1 = C
	c2 = t
	c3 = x
	c4 = bB
	c5 = v
	bV = d
	c6 = ab
	c7 = w
	c8 = e
	dz = D
	c9 = p
	da = n
	db = q
	dc = r
	dA = f
	dd = l
	goto g
bC:
	ba = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = ba & 8225
	if ba&128 == 0 {
		goto bE
	}
	jp = base.B2i32(aJ == 0)
	if aJ == 0 {
		bB = ba
		goto bD
	}
	aU = jp
	aV = aJ
	ak = C
	aW = t
	aA = x
	aX = ba
	aY = v
	aZ = d
	ad = ab
	al = w
	a0 = e
	a7 = D
	a1 = p
	a2 = n
	a3 = q
	a4 = r
	a8 = f
	a5 = l
	goto b
bE:
	gk = base.B2i32(aJ == 0)
	if aJ == 0 {
		hl = gk
		hm = aJ
		cN = C
		cO = t
		cP = x
		bS = ba
		cQ = v
		bT = d
		cR = ab
		cS = w
		cT = e
		dx = D
		cU = p
		cV = n
		cW = q
		cX = r
		dy = f
		cY = l
		goto aH
	}
	aU = gk
	aV = aJ
	ak = C
	aW = t
	aA = x
	aX = ba
	aY = v
	aZ = d
	ad = ab
	al = w
	a0 = e
	a7 = D
	a1 = p
	a2 = n
	a3 = q
	a4 = r
	a8 = f
	a5 = l
	goto b
R:
	gv = gs
	goto S
U:
	gw = dM & 1
	if gw != 0 {
		a6 = h
		am = k
		y = F
		z = bb
		bq = gw
		s = c
		an = bc
		ao = d
		ap = i
		aB = as
		ae = e
		ar = aq
		aC = p
		aD = n
		aE = q
		aF = r
		aH = f
		aG = l
		goto d
	}
	if q == 0 {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	dP = 0
	bC = i + 24
	if bC == dP {
		aK = dO
		cd = dN
		bd = bC
		aL = dP
		goto i
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if jv&48 == 0 {
		aK = dO
		cd = dN
		bd = bC
		aL = dP
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bC)))
	aK = dO
	cd = dN
	bd = bC
	aL = jw
i:
	gx = 1
	if e == 0 {
		goto bG
	}
bH:
	gy = 0
	bD = gy
	bE = gx
	dS = gy
o:
	bF = cd - (dS + aK)
	if bF < 0 {
		a6 = h
		am = k
		y = F
		z = bb
		bq = aK
		s = c
		an = bc
		ao = d
		ap = i
		aB = as
		ae = e
		ar = aq
		aC = bF
		aD = bd
		aE = bD
		aF = aL
		aH = f
		aG = bE
		goto d
	}
	if base.I32_wrap_i64(aq) == 0 {
		goto bI
	}
	gz = base.I32_wrap_i64(int64(uint64(f) >> 56))
bJ:
	if gz < bF {
		a6 = h
		am = k
		y = F
		z = bb
		bq = aK
		s = c
		an = bc
		ao = d
		ap = i
		aB = as
		ae = e
		ar = aq
		aC = bF
		aD = bd
		aE = bD
		aF = aL
		aH = f
		aG = bE
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(bc+16)))
	ce = base.I32_wrap_i64(ds)
	if ce&1 == 0 {
		goto bK
	}
	gA = 255
	gB = base.I32_wrap_i64(int64(uint64(ds)>>56)) + int32(uint32(ce)>>24) + base.I32_wrap_i64(int64(uint64(ds)>>32))&gA + int32(uint32(ce)>>10)&1 + base.I32_wrap_i64(int64(uint64(ds)>>48))&gA
bL:
	gC = 2
	gD = F + gB<<(uint(gC)%32)
	at = gD - aL<<(uint(gC)%32)
	bG = aK
	dT = gD
	ac = bF
	cf = bd
	aM = bD
	bH = aL
	be = bE
	goto V
bF:
	ju = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aK = int32(uint32(i) >> 24)
	cd = ju
	bd = n
	aL = base.I32_wrap_i64(int64(uint64(f)>>48)) & 255
	goto i
bM:
	jy = *(*int32)(unsafe.Add(a, uint32(dR)))
	bD = dR
	bE = 0
	dS = jy
	goto o
bG:
	dQ = 0
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if jx&32 == dQ {
		bD = dQ
		bE = gx
		dS = dQ
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dR != 0 {
		goto bM
	}
	goto bH
bI:
	jz = *(*int32)(unsafe.Add(a, uint32(i+12)))
	gz = jz
	goto bJ
bK:
	jA = *(*int32)(unsafe.Add(a, uint32(ce+32)))
	gB = jA
	goto bL
W:
	if be != 0 {
		gJ = bb
		aQ = bG
		ay = dT
		aR = i
		aS = as
		aT = cf
		goto ab
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	jC = base.B2i32(1073741824 <= uint32(aN))
	if 1073741824 <= uint32(aN) {
		ez = h
		eA = at
		eB = F
		eC = jC
		eD = bG
		eE = c
		cJ = aN
		eF = d
		eG = i
		eH = as
		eI = e
		fA = aq
		eJ = ac
		eK = cf
		eL = aM
		eM = bH
		fB = f
		eN = be
		goto aA
	}
	bI = aN << 2
	dU = as - (bI+15)&-16
	m.G0 = dU
	jD = base.B2i32(aN == 0)
	if aN == 0 {
		dV = jD
		goto p
	}
	jE = base.B2i32(bI == 0)
	if bI == 0 {
		dV = jE
		goto p
	}
	gE = 2
	gF = ac << (uint(gE) % 32)
	base.MemoryCopy(m, dU, gF+(bG<<(uint(gE)%32)+F), bI)
	dV = gF
p:
	jF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = aM + 8
	av = jF
	aw = aN
	ax = dU
	aO = dV
	aP = bI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn11183(m, h, g, av, ax, aw, au, at)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		G = h
		H = at
		I = g
		J = F
		K = au
		L = av
		N = c
		O = aw
		P = d
		Q = ax
		R = aO
		S = e
		Z = aq
		T = ac
		U = aP
		V = aM
		W = bH
		aa = f
		X = be
		Y = 3
		goto a
	}
	goto Z
aa:
	if e == 0 {
		goto bN
	}
	bJ = int32(uint32(c) >> 4)
bO:
	dW = 5040
	gG = bJ & 4
	if gG != 0 {
		ck = gG
		cl = bJ
		cm = au
		cn = av
		bL = dW
		co = aw
		cp = ax
		cq = aO
		cr = aP
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gH = *(*int32)(unsafe.Add(a, uint32(jK)))
	ch = 786432
	gI = base.B2i32(gH&ch != ch)
	if gH&ch != ch {
		ck = gI
		cl = bJ
		cm = au
		cn = av
		bL = dW
		co = aw
		cp = ax
		cq = aO
		cr = aP
		goto f
	}
	bf = gI
	bg = bJ
	bh = au
	bi = av
	bj = dW
	bk = aw
	bl = ax
	bm = aO
	bn = aP
	goto c
bN:
	cg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jJ = base.B2i32(cg&8192 == 0)
	if cg&8192 == 0 {
		bJ = cg
		goto bO
	}
	bf = jJ
	bg = cg
	bh = au
	bi = av
	bj = c
	bk = aw
	bl = ax
	bm = aO
	bn = aP
	goto c
ac:
	jM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	az = jM
	goto ad
ae:
	dX = 0
	m.StepsLeft = b - 1
	Fn11183(m, h, g, az, dX, dX, dX, at)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		G = h
		H = at
		I = g
		J = F
		K = az
		L = aQ
		N = c
		O = ay
		P = d
		Q = aR
		R = aS
		S = e
		Z = aq
		T = ac
		U = aT
		V = aM
		W = bH
		aa = f
		X = be
		Y = 4
		goto a
	}
	goto af
ag:
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	jQ = base.B2i32(gK != 1)
	if gK != 1 {
		bf = jQ
		bg = at
		bh = az
		bi = aQ
		bj = c
		bk = ay
		bl = aR
		bm = aS
		bn = aT
		goto c
	}
	if e == 0 {
		goto bP
	}
	bK = int32(uint32(c) >> 4)
bQ:
	dY = 5041
	gL = bK & 4
	if gL != 0 {
		ck = gL
		cl = bK
		cm = az
		cn = aQ
		bL = dY
		co = ay
		cp = aR
		cq = aS
		cr = aT
		goto f
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gM = *(*int32)(unsafe.Add(a, uint32(jS)))
	cj = 786432
	gN = base.B2i32(gM&cj == cj)
	if gM&cj == cj {
		bf = gN
		bg = bK
		bh = az
		bi = aQ
		bj = dY
		bk = ay
		bl = aR
		bm = aS
		bn = aT
		goto c
	}
	gO = gN
	gP = bK
	gQ = dY
	goto ah
bP:
	ci = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jR = base.B2i32(ci&8192 == 0)
	if ci&8192 == 0 {
		bK = ci
		goto bQ
	}
	bf = jR
	bg = ci
	bh = az
	bi = aQ
	bj = c
	bk = ay
	bl = aR
	bm = aS
	bn = aT
	goto c
ai:
	gR = d + 12
	*(*int32)(unsafe.Add(a, uint32(gR))) = bL
	gS = gR
	goto aj
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dZ = 0
	dt = *(*int64)(unsafe.Add(a, uint32(cs+16)))
	ct = base.I32_wrap_i64(dt)
	h7 = dt & 1
	if h7 == 0 {
		goto bR
	}
	gT = cs + 17
bS:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if jV&2 != 0 {
		goto bT
	}
	g4 = dZ
bU:
	m.G0 = u
	m.StepsLeft = b
	return g4
bR:
	gT = ct
	goto bS
bT:
	if h7 == 0 {
		goto bV
	}
	d0 = int32(uint32(ct) >> 24)
	d1 = base.I32_wrap_i64(int64(uint64(dt) >> 56))
bW:
	d2 = d1 - ac
	if 0 < d2 {
		goto bX
	}
	fv = dt
bY:
	g1 = base.I32_wrap_i64(fv)
	if g1&1 == 0 {
		goto bZ
	}
	g2 = base.I32_wrap_i64(int64(uint64(fv) >> 56))
b0:
	jZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	g3 = 2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ+(g2^-1)<<(uint(g3)%32)+ac<<(uint(g3)%32))))
	g4 = j0
	goto bU
bV:
	jW = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	jX = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	d0 = jW
	d1 = jX
	goto bW
bX:
	gU = d2 & 7
	if uint32(ac-d1) <= 4294967288 {
		goto b1
	}
	gY = dZ
b2:
	d4 = 2
	d5 = F + (d0<<(uint(d4)%32) + gY<<(uint(d4)%32) + ac<<(uint(d4)%32))
	gZ = gU
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = 2
	g0 = gZ - 1
	if g0 != 0 {
		d5 = d5 + 4
		gZ = g0
		goto b3
	}
b4:
	l7 = *(*int64)(unsafe.Add(a, uint32(cs+16)))
	fv = l7
	goto bY
b1:
	gV = 2
	bo = F + d0<<(uint(gV)%32) + ac<<(uint(gV)%32)
	gW = dZ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bo))) = du
	*(*int64)(unsafe.Add(a, uint32(bo+24))) = du
	*(*int64)(unsafe.Add(a, uint32(bo+16))) = du
	gX = 8
	*(*int64)(unsafe.Add(a, uint32(bo+gX))) = du
	d3 = gW - gX
	if 0-d2&2147483640 != d3 {
		bo = bo + 32
		gW = d3
		goto b5
	}
	if gU == 0 {
		goto b4
	}
	gY = 0 - d3
	goto b2
bZ:
	jY = *(*int32)(unsafe.Add(a, uint32(g1+12)))
	g2 = jY
	goto b0
am:
	g5 = 0
	j2 = m.G1
	if j2 == 2 {
		goto b6
	}
	g6 = g5
b7:
	j9 = m.G1
	if j9 == 2 {
		goto b8
	}
	g7 = g5
b9:
	kg = m.G1
	if kg == 0 {
		goto ca
	}
	em = g6
cb:
	ki = m.G1
	ha = 0
	if base.B2i32(ki == ha)|base.B2i32(g7 == ha) != 0 {
		goto cc
	}
cd:
	kk = m.G1
	if kk == 0 {
		goto ce
	}
cf:
	kv = m.G1
	if kv == 1 {
		G = d6
		H = d7
		I = g
		J = d8
		K = d9
		L = ea
		N = eb
		O = ec
		P = ed
		Q = ee
		R = ef
		S = eg
		Z = fw
		T = eh
		U = ei
		V = ej
		W = ek
		aa = fx
		X = el
		Y = 5
		goto a
	}
	goto an
b6:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	g6 = j8
	goto b7
cg:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + hc
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = em
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + hc
	goto cf
b8:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	g7 = kf
	goto b9
ca:
	kh = m.G0
	g8 = kh - 16
	m.G0 = g8
	g9 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(g8)+12)) = g9
	em = g9
	goto cb
cc:
	hb = 1
	m.StepsLeft = b - 1
	Fn10730(m, em, hb)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == hb {
		goto cg
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ky = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	cx = ky
	goto ar
as:
	m.StepsLeft = b - 1
	Fn11187(m, cu, g, cx, cv, bM, bM)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		G = cu
		H = cv
		I = g
		J = cx
		K = en
		L = eo
		N = ep
		O = bM
		P = cw
		Q = eq
		R = er
		S = es
		Z = fy
		T = et
		U = eu
		V = ev
		W = ew
		aa = fz
		X = ex
		Y = 6
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	kD = *(*int32)(unsafe.Add(a, uint32(bP+8)))
	cI = kD
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn11187(m, bN, g, cI, bQ, bO, bR)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		G = bN
		H = cI
		I = g
		J = cy
		K = cz
		L = cA
		N = cB
		O = bO
		P = bP
		Q = bQ
		R = bR
		S = cC
		Z = dv
		T = cD
		U = cE
		V = cF
		W = cG
		aa = dw
		X = cH
		Y = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	he = 0
	kI = m.G1
	if kI == 2 {
		goto ch
	}
	eO = 4
	hg = he
ci:
	kP = m.G1
	if kP == 2 {
		goto cj
	}
	hh = he
ck:
	kW = m.G1
	if kW == 0 {
		goto cl
	}
	eP = eO
	eQ = hg
cm:
	kZ = m.G1
	hi = 0
	if base.B2i32(kZ == hi)|base.B2i32(hh == hi) != 0 {
		goto cn
	}
co:
	k1 = m.G1
	if k1 == 0 {
		goto cp
	}
cq:
	lb = m.G1
	if lb == 1 {
		G = ez
		H = eA
		I = g
		J = eB
		K = eC
		L = eD
		N = eE
		O = cJ
		P = eF
		Q = eG
		R = eH
		S = eI
		Z = fA
		T = eJ
		U = eK
		V = eL
		W = eM
		aa = fB
		X = eN
		Y = 8
		goto a
	}
	goto aC
ch:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 8
	kM = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(hf)))
	kO = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	eO = kN
	hg = kO
	goto ci
cr:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = 0
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = eP
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = eQ
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 8
	goto cq
cj:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	hh = kV
	goto ck
cl:
	kX = m.G0
	cK = kX - 16
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK))) = eO
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cJ
	kY = *(*int32)(unsafe.Add(a, _consts[87]))
	eP = kY
	eQ = cK
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn4979(m, eP, 25349411, eQ)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		goto cr
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if cL != 0 {
		aU = eR
		aV = cL
		ak = eS
		aW = eT
		aA = eU
		aX = cM
		aY = eV
		aZ = eW
		ad = eX
		al = eY
		a0 = eZ
		a7 = fC
		a1 = e0
		a2 = e1
		a3 = e2
		a4 = e3
		a8 = fD
		a5 = e4
		goto b
	}
	hk = int32(uint32(cM) >> 4)
	goto aG
aI:
	e5 = 5042
	hn = bS & 4
	if hn != 0 {
		c0 = hn
		bU = e5
		c1 = cN
		c2 = cO
		c3 = cP
		c4 = bS
		c5 = cQ
		bV = bT
		c6 = cR
		c7 = cS
		c8 = cT
		dz = dx
		c9 = cU
		da = cV
		db = cW
		dc = cX
		dA = dy
		dd = cY
		goto g
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	ho = *(*int32)(unsafe.Add(a, uint32(lf)))
	cZ = 786432
	hp = base.B2i32(ho&cZ == cZ)
	if ho&cZ == cZ {
		aU = hp
		aV = e5
		ak = cN
		aW = cO
		aA = cP
		aX = bS
		aY = cQ
		aZ = bT
		ad = cR
		al = cS
		a0 = cT
		a7 = dx
		a1 = cU
		a2 = cV
		a3 = cW
		a4 = cX
		a8 = dy
		a5 = cY
		goto b
	}
	hq = hp
	hr = e5
	goto aJ
aK:
	hs = bV + 12
	*(*int32)(unsafe.Add(a, uint32(hs))) = bU
	ht = hs
	goto aL
aM:
	e6 = al - ad
	if e6 <= 0 {
		goto q
	}
	hu = e6 & 7
	hv = 0
	if uint32(ad-al) <= 4294967288 {
		goto cs
	}
	hy = hv
ct:
	hz = 2
	hA = hu
	e8 = ak + (hy<<(uint(hz)%32) + ad<<(uint(hz)%32))
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = 2
	hB = hA - 1
	if hB != 0 {
		hA = hB
		e8 = e8 + 4
		goto cu
	}
q:
	hC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h8 = *(*int64)(unsafe.Add(a, uint32(hC+16)))
	hD = base.I32_wrap_i64(h8)
	if hD&1 == 0 {
		goto cv
	}
	hE = base.I32_wrap_i64(int64(uint64(h8) >> 56))
cw:
	lj = *(*int32)(unsafe.Add(a, uint32(hC)))
	hF = 2
	lk = *(*int32)(unsafe.Add(a, uint32(lj+(hE^-1)<<(uint(hF)%32)+aA<<(uint(hF)%32))))
	m.G0 = u
	m.StepsLeft = b
	return lk
cs:
	bp = ak + ad<<2
	hw = hv
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bp))) = dB
	*(*int64)(unsafe.Add(a, uint32(bp+24))) = dB
	*(*int64)(unsafe.Add(a, uint32(bp+16))) = dB
	hx = 8
	*(*int64)(unsafe.Add(a, uint32(bp+hx))) = dB
	e7 = hw + hx
	if e7 != e6&2147483640 {
		bp = bp + 32
		hw = e7
		goto cx
	}
	if hu == 0 {
		goto q
	}
	hy = e7
	goto ct
cv:
	li = *(*int32)(unsafe.Add(a, uint32(hD+12)))
	hE = li
	goto cw
aN:
	if ar == 0 {
		goto cy
	}
	hG = an + 17
cz:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+1)))
	bW = base.B2i32(lm&32 == 0)
	goto aO
cy:
	hG = ap
	goto cz
aP:
	if bW != 0 {
		fo = a6
		fp = am
		fq = g
		fr = y
		hZ = z
		h0 = an
		goto a9
	}
	de = base.B2i32(ae == 0)
	goto aQ
aR:
	if de == 0 {
		goto cA
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	lp = base.B2i32(bX&8192 == 0)
	if bX&8192 == 0 {
		hL = lp
		fb = am
		fc = g
		fd = bX
		goto aW
	}
	df = *(*int32)(unsafe.Add(a, uint32(s+16)))
	lq = *(*int32)(unsafe.Add(a, uint32(am)))
	dg = *(*int32)(unsafe.Add(a, uint32(lq+8)))
	if dg&1 != 0 {
		goto cB
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dg+16)))
	e9 = lr
cC:
	ls = base.B2i32(e9 == df)
	if e9 == df {
		fa = ls
		ag = dg
		br = df
		bs = bX
		goto k
	}
	lt = *(*int32)(unsafe.Add(a, uint32(s+4)))
	lu = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dh = lu
	di = lt
	dj = df
	dk = bX
	goto aS
cA:
	fa = de
	ag = s
	br = g
	bs = an
	goto k
cB:
	e9 = int32(uint32(dg)>>1) & 7
	goto cC
aT:
	m.StepsLeft = b - 1
	lw = Fn11189(m, dh, dk, dj, di)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		G = dh
		H = di
		I = dj
		J = y
		K = z
		L = bW
		N = s
		O = dk
		P = ao
		Q = ap
		R = aB
		S = ae
		Z = ar
		T = aC
		U = aD
		V = aE
		W = aF
		aa = aH
		X = aG
		Y = 9
		goto a
	}
	hH = lw
	goto aU
aV:
	if ag&1 != 0 {
		goto cD
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	hJ = lz & 4
	if hJ != 0 {
		hQ = hJ
		bt = ag
		hR = br
		fe = bs
		goto aZ
	}
	hK = y + z<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(hK))) = ag
	if ae != 0 {
		fi = hK
		fj = ag
		fk = br
		fl = y
		fm = z
		fn = bs
		goto l
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
cD:
	hI = y + z<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(hI))) = ag
	if ae != 0 {
		fi = hI
		fj = ag
		fk = br
		fl = y
		fm = z
		fn = bs
		goto l
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
aX:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	hN = base.B2i32(hM&4 == 0)
	if hM&4 == 0 {
		hT = hN
		hU = fb
		hV = fc
		fg = y
		fh = z
		hW = fd
		goto a5
	}
	hO = hN
	hP = s
	goto aY
a0:
	hS = 4
	lC = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	lD = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	lE = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	lF = *(*int32)(unsafe.Add(a, uint32(bt+hS)))
	dl = y + z<<2 - hS
	dm = lF
	dn = lC
	do = lD
	dp = lE
	goto a1
a2:
	m.StepsLeft = b - 1
	lH = Fn11189(m, dn, do, dp, dm)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		G = dl
		H = dm
		I = dn
		J = do
		K = dp
		L = bW
		N = s
		O = fe
		P = ao
		Q = ap
		R = aB
		S = ae
		Z = ar
		T = aC
		U = aD
		V = aE
		W = aF
		aa = aH
		X = aG
		Y = 10
		goto a
	}
	ff = lH
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(dl))) = ff
	m.G0 = u
	m.StepsLeft = b
	return 0
a6:
	hX = fg + fh<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(hX))) = s
	hY = hX
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = 5043
	m.G0 = u
	m.StepsLeft = b
	return 0
ba:
	m.StepsLeft = b - 1
	lN = Fn11191(m, fo, fq, fp, s, fr, 0)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		G = fo
		H = fp
		I = fq
		J = fr
		K = hZ
		L = bW
		N = s
		O = h0
		P = ao
		Q = ap
		R = aB
		S = ae
		Z = ar
		T = aC
		U = aD
		V = aE
		W = aF
		aa = aH
		X = aG
		Y = 11
		goto a
	}
	h1 = lN
	goto bb
bc:
	m.G0 = u
	m.StepsLeft = b
	return h1
}
func Fn12226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	hl = *(*int32)(unsafe.Add(a, _consts[91]))
	bV = hl
	goto bb
bc:
	m.StepsLeft = b - 1
	hn = Fn3907(m, bV, aH)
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
	hF = *(*int32)(unsafe.Add(a, _consts[92]))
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
	hX = Fn7551(m, aO, bY, bZ, dT)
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
	id = Fn7541(m, O)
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
	ii = *(*int32)(unsafe.Add(a, _consts[92]))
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
	iA = Fn7551(m, aS, b2, b3, d2)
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
	iQ = Fn7541(m, ac)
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
	iT = *(*int32)(unsafe.Add(a, _consts[93]))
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
	jb = Fn7551(m, aV, b6, b7, d9)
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
	jr = Fn7541(m, P)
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
	ju = Fn3927(m, w, P)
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
	jA = Fn7541(m, w)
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
		jG = *(*int32)(unsafe.Add(a, _consts[92]))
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
	jY = Fn7551(m, aZ, ch, ci, el)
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
	kd = Fn7541(m, ag)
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
	kx = *(*int32)(unsafe.Add(a, _consts[91]))
	cl = kx
	goto cy
cz:
	m.StepsLeft = b - 1
	kz = Fn3907(m, cl, a3)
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
	Fn12479(m, 25372750, 25298642, 2071, 25267288)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[94])))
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
	lC = Fn12614(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lD = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	cs = lC
	ct = lD
	goto d0
d1:
	eM = 0
	m.StepsLeft = b - 1
	lF = Fn9883(m, ah, cs, ct, eM)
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
	lT = Fn9892(m, cv)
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
	ml = *(*int32)(unsafe.Add(a, _consts[87]))
	bb = ml
	goto ec
ed:
	eR = 0
	m.StepsLeft = b - 1
	Fn4979(m, bb, 25235132, eR)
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
	mq = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	mr = Fn12614(m, ai)
	a = m.M
	b = m.StepsLeft
	cA = mr
	cB = mq
	goto ei
ej:
	m.StepsLeft = b - 1
	mt = Fn9412(m, cB, ai, cA, a9)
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
	mH = Fn7541(m, bd)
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
	mM = *(*int32)(unsafe.Add(a, _consts[92]))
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
	m4 = Fn7551(m, bh, cD, cE, e0)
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
	nk = Fn7541(m, E)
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
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn*e6)+uint32(_consts[95]))))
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
	cG = *(*int32)(unsafe.Add(a, _consts[96]))
	if cG != 0 {
		F = cG
		goto b
	}
	cH = cG
	goto c1
c2:
	m.StepsLeft = b - 1
	nr = Fn9884(m, 25171606, 6)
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
	*(*int32)(unsafe.Add(a, _consts[96])) = bi
	F = bi
	goto b
c6:
	cI = *(*int32)(unsafe.Add(a, _consts[97]))
	if cI != 0 {
		F = cI
		goto b
	}
	cJ = cI
	goto c7
c8:
	m.StepsLeft = b - 1
	nw = Fn9884(m, 25179795, 8)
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
	*(*int32)(unsafe.Add(a, _consts[97])) = bj
	F = bj
	goto b
dc:
	cK = *(*int32)(unsafe.Add(a, _consts[98]))
	if cK != 0 {
		F = cK
		goto b
	}
	cL = cK
	goto dd
de:
	m.StepsLeft = b - 1
	nB = Fn9884(m, 25292961, 4)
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
	*(*int32)(unsafe.Add(a, _consts[98])) = bk
	F = bk
	goto b
di:
	cM = *(*int32)(unsafe.Add(a, _consts[99]))
	if cM != 0 {
		F = cM
		goto b
	}
	cN = cM
	goto dj
dk:
	m.StepsLeft = b - 1
	nG = Fn9884(m, 25244733, 5)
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
	*(*int32)(unsafe.Add(a, _consts[99])) = bl
	F = bl
	goto b
do:
	cO = *(*int32)(unsafe.Add(a, _consts[100]))
	if cO != 0 {
		F = cO
		goto b
	}
	cP = cO
	goto dp
dq:
	fb = 22
	m.StepsLeft = b - 1
	nL = Fn9884(m, 25166605, fb)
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
	*(*int32)(unsafe.Add(a, _consts[100])) = cQ
	goto dt
du:
	m.StepsLeft = b - 1
	nP = Fn9892(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	nQ = *(*int32)(unsafe.Add(a, _consts[101]))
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
	n8 = Fn7551(m, bo, cS, cT, fd)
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
	oo = Fn7541(m, R)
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
	or = Fn3927(m, t, R)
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
	ox = Fn7541(m, t)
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
	oR = *(*int32)(unsafe.Add(a, _consts[91]))
	cY = oR
	goto eN
eO:
	m.StepsLeft = b - 1
	oT = Fn3907(m, cY, br)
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
	Fn12479(m, 25372750, 25298642, 2071, 25267288)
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
	pt = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[94])))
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
	pW = Fn12614(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pX = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	c5 = pW
	c6 = pX
	goto fR
fS:
	fJ = 0
	m.StepsLeft = b - 1
	pZ = Fn9883(m, ap, c5, c6, fJ)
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
	qd = Fn9892(m, c8)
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
	qz = *(*int32)(unsafe.Add(a, _consts[87]))
	bz = qz
	goto f3
f4:
	fO = 0
	m.StepsLeft = b - 1
	Fn4979(m, bz, 25235132, fO)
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
	qE = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	qF = Fn12614(m, aq)
	a = m.M
	b = m.StepsLeft
	dd = qF
	de = qE
	goto f9
ga:
	m.StepsLeft = b - 1
	qH = Fn9412(m, de, aq, dd, bx)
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
	qV = Fn7541(m, bB)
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
	q0 = *(*int32)(unsafe.Add(a, _consts[92]))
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
	ri = Fn7551(m, bF, dg, dh, fX)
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
	ry = Fn7541(m, S)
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
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(rB*f3)+uint32(_consts[95]))))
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
	f5 = *(*int32)(unsafe.Add(a, _consts[102]))
	if f5 != 0 {
		bJ = f5
		T = G
		goto q
	}
	f6 = 28514840
	f7 = 25262149
	goto w
gn:
	f4 = *(*int32)(unsafe.Add(a, _consts[103]))
	if f4 != 0 {
		bJ = f4
		T = G
		goto q
	}
	f6 = 28514836
	f7 = 25182774
	goto w
fh:
	m.StepsLeft = b - 1
	rF = Fn9884(m, bH, 7)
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
	rJ = Fn9892(m, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	rK = *(*int32)(unsafe.Add(a, _consts[104]))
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
	r2 = Fn7551(m, bM, dl, dm, f9)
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
	si = Fn7541(m, U)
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
	sl = Fn3927(m, u, U)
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
	sr = Fn7541(m, u)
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
	sL = Fn7551(m, bN, dt, du, gm)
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
	s1 = Fn7541(m, aA)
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
	s5 = *(*int32)(unsafe.Add(a, _consts[105]))
	bP = s5
	bQ = c + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4979(m, bP, 25173089, bQ)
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
	ta = *(*int32)(unsafe.Add(a, _consts[105]))
	dD = ta
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4979(m, dD, 25173089, c)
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
func Fn12247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e7, e8, e9, fa, fb, G, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, K, c, d, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, B, fv, fw, fx int32
	var fy, fz, fA, fB, f, fC, cF, cG, cH, ao, cI, cJ, cK, cL, cM, bU int32
	var bV, bW, O, bX, P, bY, bZ, b0, b1, b2, fD, cN, fE, cO, aZ, aA int32
	var a0, fF, fG, cP, Q, R, S, T, U, V, W, X, cQ, A, cR, cS int32
	var fH, cT, fI, a1, C, D, fJ, cU, cV, fK, fL, a2, fM, a3, fN, b3 int32
	var fO, fP, a4, fQ, aF, fR, cW, fS, cX, fT, fU, a5, fV, fW, a6, fX int32
	var cY, fY, fZ, a7, f0, cZ, b4, f1, c0, f2, f3, a8, f4, f5, a9, f6 int32
	var c1, f7, f8, ba, f9, c2, b5, ga, c3, gb, gc, bb, gd, ge, bc, gf int32
	var c4, gg, gh, bd, gi, c5, b6, gj, c6, gk, gl, be, gm, gn, bf, gp int32
	var c7, gq, gr, bg, gs, c8, b7, gt, c9, gu, gv, bh, gw, gx, bi, gy int32
	var da, gz, gA, bj, gB, db, b8, gC, dc, gD, gE, bk, gF, gG, bl, gH int32
	var dd, gI, gJ, bm, gK, de, aE, gL, bn, df, dg, dh, di, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, gM, dj, bo, dk, dl, bp, bq, gN int32
	var br, gO, dm, gP, gQ, bs, gR, bt, gS, dn, gT, gU, bu, gV, bv, gW int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, am, dx, dy, ac, dz, dA, dB int32
	var dC, dD, dE, gX, aC, gY, b9, dF, dG, dH, ap, dI, dJ, ad, ae, af int32
	var ab, ag, ah, ai, aj, ak, dK, F, dL, gZ, dM, g0, ca, H, g1, g2 int32
	var g3, bw, g4, aR, g5, dN, g6, dO, g7, g8, bx, g9, dP, dQ, ha, by int32
	var hb, aS, hc, dR, hd, dS, he, hf, bz, hg, dT, dU, hh, hi, aT, hj int32
	var dV, hk, dW, hl, hm, bA, hn, dX, cb, ho, aU, hp, dY, hq, dZ, hr int32
	var hs, bB, ht, d0, d1, cc, hu, d2, hv, hw, bC, hx, d3, d4, cd, hy int32
	var d5, hz, hA, bD, hB, d6, d7, ce, hC, d8, hD, hE, bE, hF, d9, aV int32
	var hG, bF, ea, bG, bH, hH, eb, bI, ec, cf, cg, ch, hI, hJ, hK, bJ int32
	var hL, ed, ee, ef, eg, eh, ei, al, aq, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, hM, aD, hN, et, eu, ev, ew, ex, aB, ey, ez, ar, as int32
	var at, au, av, aw, ax, ay, an, az, eA, E, eB, hO, eC, hP, ci, N int32
	var hQ, hR, hS, bK, hT, aW, hU, eD, hV, eE, hW, hX, bL, hY, eF, cj int32
	var hZ, aX, h0, eG, h1, eH, h2, h3, bM, h4, eI, ck, h5, aY, h6, eJ int32
	var h7, eK, h8, h9, bN, ia, eL, eM, cl, ib, eN, ic, id, bO, ie, eO int32
	var eP, cm, ig, eQ, ih, ii, bP, ij, eR, eS, cn, ik, eT, il, im, bQ int32
	var in, eU, eV, co, io, eW, ip, iq, bR, ir, eX, bS, is, bT, eY, eZ int32
	var e0, it, e1, cp, iu, e2, e, iv, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, iw, ix, iy, iz, iA, iB, I int32
	var iC, iD, iE int32
	var e3, iF, iG, Y, Z, e4, e5, e6, L, J, y, z int64
	aa = 0
	e3 = 0
	e7 = m.G1
	if e7 == 2 {
		goto f
	}
	K = l0
	c = l1
	d = l2
	cq = l3
	cr = aa
	cs = aa
	ct = aa
	cu = aa
	cv = aa
	cw = aa
	cx = aa
	cy = aa
	cz = aa
	cA = aa
	cB = aa
	cC = aa
	cD = aa
	cE = aa
	Y = e3
	Z = e3
	B = aa
g:
	fv = m.G1
	if fv == 2 {
		goto h
	}
	f = aa
i:
	fC = m.G1
	if fC == 0 {
		goto j
	}
	cH = cq
	ao = cw
	cI = cx
	cJ = cz
k:
	cK = cH
	cL = cr
	cM = cs
	bU = ct
	bV = cu
	bW = cv
	O = cI
	bX = cy
	P = cJ
	bY = cA
	bZ = cB
	b0 = cC
	b1 = cD
	b2 = cE
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto m
	}
	aZ = cK
	aA = cL
	a0 = cM
n:
	fF = m.G1
	if fF == 0 {
		goto o
	}
	cP = aA
	Q = bU
	R = bV
	S = bX
	T = bY
	U = bZ
	V = b0
	W = b1
	X = b2
p:
	cQ = aZ
	A = cP
	cR = a0
	cS = bW
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = m.G1
	if fH == 0 {
		goto r
	}
	a1 = cQ
	C = cR
	D = cS
s:
	fJ = m.G1
	cU = 0
	if base.B2i32(fJ == cU)|base.B2i32(f == cU) != 0 {
		goto t
	}
	a2 = a1
u:
	fM = m.G1
	if fM == 0 {
		goto v
	}
	a3 = a2
w:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	a4 = a3
y:
	fQ = m.G1
	if fQ == 0 {
		goto z
	}
	aF = a4
A:
	fR = m.G1
	if aF != 0 {
		goto B
	}
	cW = 1
C:
	if cW == 0 {
		aE = aF
		goto c
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	a5 = aF
E:
	fV = m.G1
	if fV == 0 {
		goto F
	}
	a6 = a5
G:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	a7 = a6
I:
	f0 = m.G1
	if f0 == 0 {
		goto J
	}
	b4 = a7
K:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a8 = b4
M:
	f4 = m.G1
	if f4 == 0 {
		goto N
	}
	a9 = a8
O:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	ba = a9
Q:
	f9 = m.G1
	if f9 == 0 {
		goto R
	}
	b5 = ba
S:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bb = b5
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	bc = bb
W:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	bd = bc
Y:
	gi = m.G1
	if gi == 0 {
		goto Z
	}
	b6 = bd
aa:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	be = b6
ac:
	gm = m.G1
	if gm == 0 {
		goto ad
	}
	bf = be
ae:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	bg = bf
ag:
	gs = m.G1
	if gs == 0 {
		goto ah
	}
	b7 = bg
ai:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
	bh = b7
ak:
	gw = m.G1
	if gw == 0 {
		goto al
	}
	bi = bh
am:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 11) != 0 {
		goto an
	}
	bj = bi
ao:
	gB = m.G1
	if gB == 0 {
		goto ap
	}
	b8 = bj
aq:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto ar
	}
	bk = b8
as:
	gF = m.G1
	if gF == 0 {
		goto at
	}
	bl = bk
au:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 13) != 0 {
		goto av
	}
	bm = bl
aw:
	gK = m.G1
	if bm != 0 {
		goto ax
	}
	de = 1
ay:
	if de == 0 {
		e = bm
		goto a
	}
	aE = bm
c:
	gL = m.G1
	if gL == 0 {
		goto az
	}
	dg = aE
	dh = A
aA:
	di = dg
	aG = dh
	aH = C
	aI = Q
	aJ = R
	aK = D
	aL = S
	aM = T
	aN = U
	aO = V
	aP = W
	aQ = X
aB:
	gM = m.G1
	if gM == 0 {
		goto aC
	}
	dl = di
	bp = O
	bq = P
aD:
	gN = m.G1
	if gN == 0 {
		goto aE
	}
	br = dl
aF:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 14) != 0 {
		goto aG
	}
	bs = br
aH:
	gR = m.G1
	if gR == 0 {
		goto aI
	}
	bt = bs
aJ:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 15) != 0 {
		goto aK
	}
	bu = bt
aL:
	gV = m.G1
	if gV == 0 {
		goto aM
	}
	do = K
	dp = bu
	dq = aJ
	dr = aL
aN:
	ds = do
	dt = dp
	du = aG
	dv = aH
	dw = aI
	am = dq
	dx = aK
	dy = bp
	ac = dr
	dz = bq
	dA = aM
	dB = aN
	dC = aO
	dD = aP
	dE = aQ
	e4 = Y
	e5 = Z
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = m.G1
	if gX == 0 {
		goto aP
	}
	ap = ds
	dI = dt
	dJ = du
	ad = dw
	ae = dx
	af = dy
	ab = dz
	ag = dA
	ah = dB
	ai = dC
	aj = dD
	ak = dE
	L = e4
	J = e5
aQ:
	dK = dI
	F = dJ
	dL = dv
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = m.G1
	if gZ == 0 {
		goto aS
	}
	ca = dK
	H = dL
aT:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
	bw = ca
aV:
	g4 = m.G1
	if g4 == 0 {
		goto aW
	}
	aR = bw
aX:
	g5 = m.G1
	if aR != 0 {
		goto aY
	}
	dN = 1
aZ:
	if dN != 0 {
		goto a0
	}
	dQ = aR
a1:
	ha = m.G1
	if ha != 0 {
		goto a2
	}
	by = base.B2i32(L != 0)
a3:
	hb = m.G1
	if hb == 0 {
		goto a4
	}
	aS = by
a5:
	hc = m.G1
	if aS != 0 {
		goto a6
	}
	dR = 1
a7:
	if dR != 0 {
		goto a8
	}
	dU = aS
a9:
	hh = m.G1
	if hh == 0 {
		goto ba
	}
	aT = dU
bb:
	hj = m.G1
	if aT != 0 {
		goto bc
	}
	dV = 1
bd:
	if dV != 0 {
		goto be
	}
	cb = aT
bf:
	ho = m.G1
	if ho == 0 {
		goto bg
	}
	aU = cb
bh:
	hp = m.G1
	if aU != 0 {
		goto bi
	}
	dY = 1
bj:
	if dY != 0 {
		goto bk
	}
	cc = aU
bl:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 21) != 0 {
		goto bm
	}
	bC = cc
bn:
	hx = m.G1
	if hx == 0 {
		goto bo
	}
	d4 = bC
bp:
	cd = d4
bq:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 22) != 0 {
		goto br
	}
	bD = cd
bs:
	hB = m.G1
	if hB == 0 {
		goto bt
	}
	d7 = bD
bu:
	ce = d7
bv:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(f == 23) != 0 {
		goto bw
	}
	bE = ce
bx:
	hF = m.G1
	if bE != 0 {
		goto by
	}
	d9 = 1
bz:
	if d9 == 0 {
		e = bE
		goto a
	}
	aV = bE
d:
	hG = m.G1
	if hG == 0 {
		goto bA
	}
	bG = aV
	bH = F
bB:
	hH = m.G1
	if hH == 0 {
		goto bC
	}
	cf = ap
	cg = am
	ch = ac
bD:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 24) != 0 {
		goto bE
	}
	bJ = bG
bF:
	hL = m.G1
	if hL == 0 {
		goto bG
	}
	ed = ad
	ee = cg
bH:
	ef = cf
	eg = bJ
	eh = bH
	ei = H
	al = ed
	aq = ee
	ej = ae
	ek = af
	el = ch
	em = ab
	en = ag
	eo = ah
	ep = ai
	eq = aj
	er = ak
	es = B
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto bJ
	}
	aB = ef
	ey = eg
	ez = eh
	ar = ej
	as = ek
	at = el
	au = em
	av = en
	aw = eo
	ax = ep
	ay = eq
	an = er
	az = es
bK:
	eA = ey
	E = ez
	eB = ei
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto bM
	}
	ci = eA
	N = eB
bN:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 25) != 0 {
		goto bO
	}
	bK = ci
bP:
	hT = m.G1
	if hT == 0 {
		goto bQ
	}
	aW = bK
bR:
	hU = m.G1
	if aW != 0 {
		goto bS
	}
	eD = 1
bT:
	if eD != 0 {
		goto bU
	}
	cj = aW
bV:
	hZ = m.G1
	if hZ == 0 {
		goto bW
	}
	aX = cj
bX:
	h0 = m.G1
	if aX != 0 {
		goto bY
	}
	eG = 1
bZ:
	if eG != 0 {
		goto b0
	}
	ck = aX
b1:
	h5 = m.G1
	if h5 == 0 {
		goto b2
	}
	aY = ck
b3:
	h6 = m.G1
	if aY != 0 {
		goto b4
	}
	eJ = 1
b5:
	if eJ != 0 {
		goto b6
	}
	cl = aY
b7:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 29) != 0 {
		goto b8
	}
	bO = cl
b9:
	ie = m.G1
	if ie == 0 {
		goto ca
	}
	eP = bO
cb:
	cm = eP
cc:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 30) != 0 {
		goto cd
	}
	bP = cm
ce:
	ij = m.G1
	if ij == 0 {
		goto cf
	}
	eS = bP
cg:
	cn = eS
ch:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(f == 31) != 0 {
		goto ci
	}
	bQ = cn
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	eV = bQ
cl:
	co = eV
cm:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(f == 32) != 0 {
		goto cn
	}
	bR = co
co:
	ir = m.G1
	if bR != 0 {
		goto cp
	}
	eX = 1
cq:
	if eX == 0 {
		e = bR
		goto a
	}
	bS = bR
e:
	is = m.G1
	if is == 0 {
		goto cr
	}
	eZ = bS
	e0 = E
cs:
	it = m.G1
	if it == 0 {
		goto ct
	}
	e2 = eZ
cu:
	e = e2
a:
	iv = m.G1
	if iv == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 92
	fb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(G)))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(G)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(G)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(G)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+56))
	fq = *(*int32)(unsafe.Add(a, uint32(G)+60))
	fr = *(*int32)(unsafe.Add(a, uint32(G)+64))
	fs = *(*int32)(unsafe.Add(a, uint32(G)+68))
	iF = *(*int64)(unsafe.Add(a, uint32(G)+72))
	iG = *(*int64)(unsafe.Add(a, uint32(G)+80))
	ft = *(*int32)(unsafe.Add(a, uint32(G)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	K = fc
	c = fu
	d = fd
	cq = fe
	cr = ff
	cs = fg
	ct = fh
	cu = fi
	cv = fj
	cw = fk
	cx = fl
	cy = fm
	cz = fn
	cA = fo
	cB = fp
	cC = fq
	cD = fr
	cE = fs
	Y = iF
	Z = iG
	B = ft
	goto g
b:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = x
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = v
	*(*int64)(unsafe.Add(a, uint32(I)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(I)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = w
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 92
	m.StepsLeft = b
	return 0
h:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	f = fB
	goto i
j:
	cF = m.G0
	cG = cF - 16
	m.G0 = cG
	cH = cF
	ao = cG
	cI = 0
	cJ = 27892632
	goto k
m:
	cN = O * 20
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
	cO = fE & 7
	aZ = cO
	aA = cN
	a0 = base.B2i32(cO == 0)
	goto n
o:
	if a0 != 0 {
		di = aZ
		aG = aA
		aH = a0
		aI = bU
		aJ = bV
		aK = bW
		aL = bX
		aM = bY
		aN = bZ
		aO = b0
		aP = b1
		aQ = b2
		goto aB
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[107])))
	cP = 0
	Q = aA + 27892640
	R = fG
	S = aZ << 2
	T = aA + 27892652
	U = aA + 27892648
	V = aA + 27892644
	W = aA + 27892636
	X = aA + 27892632
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = R
	cT = A + P
	fI = *(*int32)(unsafe.Add(a, uint32(cT)))
	a1 = ao + 12
	C = fI
	D = cT
	goto s
t:
	cV = 1
	m.StepsLeft = b - 1
	fK = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, a1, cV, d)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == cV {
		g = K
		h = a1
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 0
		goto b
	}
	a2 = fK
	goto u
v:
	if a2 != 0 {
		e = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	a3 = ao + 12
	goto w
x:
	b3 = 1
	m.StepsLeft = b - 1
	fO = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, a3, b3, d)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == b3 {
		g = K
		h = a3
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = b3
		goto b
	}
	a4 = fO
	goto y
z:
	if a4 != 0 {
		e = a4
		goto a
	}
	aF = base.B2i32(A == 0)
	goto A
B:
	cW = fR
	goto C
D:
	cX = 1
	m.StepsLeft = b - 1
	fT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, X, cX, d)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cX {
		g = K
		h = aF
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 2
		goto b
	}
	a5 = fT
	goto E
F:
	if a5 != 0 {
		e = a5
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	a6 = fW
	goto G
H:
	cY = 1
	m.StepsLeft = b - 1
	fY = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a6, D, cY, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cY {
		g = K
		h = a6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 3
		goto b
	}
	a7 = fY
	goto I
J:
	if a7 != 0 {
		e = a7
		goto a
	}
	cZ = base.B2i32(A == 4)
	if A == 4 {
		aE = cZ
		goto c
	}
	b4 = cZ
	goto K
L:
	c0 = 1
	m.StepsLeft = b - 1
	f2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, W, c0, d)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == c0 {
		g = K
		h = b4
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 4
		goto b
	}
	a8 = f2
	goto M
N:
	if a8 != 0 {
		e = a8
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(W)))
	a9 = f5
	goto O
P:
	c1 = 1
	m.StepsLeft = b - 1
	f7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, D, c1, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == c1 {
		g = K
		h = a9
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 5
		goto b
	}
	ba = f7
	goto Q
R:
	if ba != 0 {
		e = ba
		goto a
	}
	c2 = base.B2i32(A == 8)
	if A == 8 {
		aE = c2
		goto c
	}
	b5 = c2
	goto S
T:
	c3 = 1
	m.StepsLeft = b - 1
	gb = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, Q, c3, d)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == c3 {
		g = K
		h = b5
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 6
		goto b
	}
	bb = gb
	goto U
V:
	if bb != 0 {
		e = bb
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	bc = ge
	goto W
X:
	c4 = 1
	m.StepsLeft = b - 1
	gg = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, D, c4, d)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == c4 {
		g = K
		h = bc
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 7
		goto b
	}
	bd = gg
	goto Y
Z:
	if bd != 0 {
		e = bd
		goto a
	}
	c5 = base.B2i32(A == 12)
	if A == 12 {
		aE = c5
		goto c
	}
	b6 = c5
	goto aa
ab:
	c6 = 1
	m.StepsLeft = b - 1
	gk = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, V, c6, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == c6 {
		g = K
		h = b6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 8
		goto b
	}
	be = gk
	goto ac
ad:
	if be != 0 {
		e = be
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = gn
	goto ae
af:
	c7 = 1
	m.StepsLeft = b - 1
	gq = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bf, D, c7, d)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == c7 {
		g = K
		h = bf
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 9
		goto b
	}
	bg = gq
	goto ag
ah:
	if bg != 0 {
		e = bg
		goto a
	}
	c8 = base.B2i32(A == 16)
	if A == 16 {
		aE = c8
		goto c
	}
	b7 = c8
	goto ai
aj:
	c9 = 1
	m.StepsLeft = b - 1
	gu = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, U, c9, d)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == c9 {
		g = K
		h = b7
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 10
		goto b
	}
	bh = gu
	goto ak
al:
	if bh != 0 {
		e = bh
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(U)))
	bi = gx
	goto am
an:
	da = 1
	m.StepsLeft = b - 1
	gz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bi, D, da, d)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == da {
		g = K
		h = bi
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 11
		goto b
	}
	bj = gz
	goto ao
ap:
	if bj != 0 {
		e = bj
		goto a
	}
	db = base.B2i32(A == 20)
	if A == 20 {
		aE = db
		goto c
	}
	b8 = db
	goto aq
ar:
	dc = 1
	m.StepsLeft = b - 1
	gD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, T, dc, d)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dc {
		g = K
		h = b8
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 12
		goto b
	}
	bk = gD
	goto as
at:
	if bk != 0 {
		e = bk
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(T)))
	bl = gG
	goto au
av:
	dd = 1
	m.StepsLeft = b - 1
	gI = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, D, dd, d)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == dd {
		g = K
		h = bl
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 13
		goto b
	}
	bm = gI
	goto aw
ax:
	de = gK
	goto ay
az:
	bn = A + 4
	df = base.B2i32(S != bn)
	if S != bn {
		cQ = df
		A = bn
		cR = C
		cS = D
		goto q
	}
	dg = df
	dh = bn
	goto aA
aC:
	dj = P + 20
	bo = O + 1
	dk = base.B2i32(bo != 1470)
	if bo != 1470 {
		cK = dk
		cL = aG
		cM = aH
		bU = aI
		bV = aJ
		bW = aK
		O = bo
		bX = aL
		P = dj
		bY = aM
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = aQ
		goto l
	}
	dl = dk
	bp = bo
	bq = dj
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 105
	br = ao + 12
	goto aF
aG:
	dm = 1
	m.StepsLeft = b - 1
	gP = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 73, br, dm, d)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == dm {
		g = K
		h = br
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		y = Y
		z = Z
		w = B
		x = 14
		goto b
	}
	bs = gP
	goto aH
aI:
	if bs != 0 {
		e = bs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 73
	bt = ao + 12
	goto aJ
aK:
	dn = 1
	m.StepsLeft = b - 1
	gT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 105, bt, dn, d)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == dn {
		g = K
		h = bt
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		y = Y
		z = Z
		w = B
		x = 15
		goto b
	}
	bu = gT
	goto aL
aM:
	if bu != 0 {
		e = bu
		goto a
	}
	bv = 0
	gW = base.B2i32(K&1073741824 == bv)
	if K&1073741824 == bv {
		e = bv
		goto a
	}
	do = gW
	dp = bv
	dq = 27922060
	dr = 0
	goto aN
aP:
	aC = ac * 24
	gY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[108])))
	b9 = gY & 7
	dF = 1
	if uint32(dF) < uint32(b9) {
		goto cw
	}
	dG = dF
cx:
	dH = ac & 536870911
	e6 = int64(1) << (uint(base.I64_extend_i32_u(dH)) % 64)
	ap = aC + 27922072
	dI = b9
	dJ = 0
	ad = aC + 27922068
	ae = aC + 27922048
	af = base.B2i32(dH == 6)
	ab = dG << 2
	ag = aC + 27922080
	ah = aC + 27922084
	ai = aC + 27922076
	aj = aC + 27922064
	ak = aC + 27922060
	L = e6 & 540431957423390527
	J = e6 & 36028794880032896
	goto aQ
cw:
	dG = b9
	goto cx
aS:
	dM = F + am
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	ca = dM
	H = g0
	goto aT
aU:
	m.StepsLeft = b - 1
	g2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ae, 2, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = ap
		h = ca
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 16
		goto b
	}
	bw = g2
	goto aV
aW:
	if bw != 0 {
		e = bw
		goto a
	}
	aR = base.B2i32(F == 0)
	goto aX
aY:
	dN = g5
	goto aZ
a0:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 17) != 0 {
		goto cy
	}
	bx = aR
cz:
	g9 = m.G1
	if bx != 0 {
		goto cA
	}
	dP = 1
cB:
	if dP == 0 {
		e = bx
		goto a
	}
	dQ = bx
	goto a1
cy:
	dO = 1
	m.StepsLeft = b - 1
	g7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ak, dO, d)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == dO {
		g = ap
		h = aR
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 17
		goto b
	}
	bx = g7
	goto cz
cA:
	dP = g9
	goto cB
a2:
	by = dQ
	goto a3
a4:
	if by != 0 {
		aV = by
		goto d
	}
	aS = base.B2i32(F == 4)
	goto a5
a6:
	dR = hc
	goto a7
a8:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 18) != 0 {
		goto cC
	}
	bz = aS
cD:
	hg = m.G1
	if bz != 0 {
		goto cE
	}
	dT = 1
cF:
	if dT == 0 {
		e = bz
		goto a
	}
	dU = bz
	goto a9
cC:
	dS = 1
	m.StepsLeft = b - 1
	he = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, aj, dS, d)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dS {
		g = ap
		h = aS
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 18
		goto b
	}
	bz = he
	goto cD
cE:
	dT = hg
	goto cF
ba:
	hi = base.B2i32(J != 0)
	if J != 0 {
		aV = hi
		goto d
	}
	aT = base.B2i32(F == 8)
	goto bb
bc:
	dV = hj
	goto bd
be:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 19) != 0 {
		goto cG
	}
	bA = aT
cH:
	hn = m.G1
	if bA != 0 {
		goto cI
	}
	dX = 1
cJ:
	if dX == 0 {
		e = bA
		goto a
	}
	cb = bA
	goto bf
cG:
	dW = 1
	m.StepsLeft = b - 1
	hl = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ad, dW, d)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == dW {
		g = ap
		h = aT
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 19
		goto b
	}
	bA = hl
	goto cH
cI:
	dX = hn
	goto cJ
bg:
	if af != 0 {
		aV = cb
		goto d
	}
	aU = base.B2i32(F == 12)
	goto bh
bi:
	dY = hp
	goto bj
bk:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 20) != 0 {
		goto cK
	}
	bB = aU
cL:
	ht = m.G1
	if ht == 0 {
		goto cM
	}
	d1 = bB
cN:
	cc = d1
	goto bl
cK:
	dZ = 1
	m.StepsLeft = b - 1
	hr = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ap, dZ, d)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == dZ {
		g = ap
		h = aU
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 20
		goto b
	}
	bB = hr
	goto cL
cM:
	if bB != 0 {
		e = bB
		goto a
	}
	d0 = base.B2i32(F == 16)
	if F == 16 {
		cd = d0
		goto bq
	}
	d1 = d0
	goto cN
bm:
	d2 = 1
	m.StepsLeft = b - 1
	hv = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ai, d2, d)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == d2 {
		g = ap
		h = cc
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 21
		goto b
	}
	bC = hv
	goto bn
bo:
	if bC != 0 {
		e = bC
		goto a
	}
	d3 = base.B2i32(F == 20)
	if F == 20 {
		ce = d3
		goto bv
	}
	d4 = d3
	goto bp
br:
	d5 = 1
	m.StepsLeft = b - 1
	hz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ag, d5, d)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == d5 {
		g = ap
		h = cd
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 22
		goto b
	}
	bD = hz
	goto bs
bt:
	if bD != 0 {
		e = bD
		goto a
	}
	d6 = base.B2i32(F == 24)
	if F == 24 {
		aV = d6
		goto d
	}
	d7 = d6
	goto bu
bw:
	d8 = 1
	m.StepsLeft = b - 1
	hD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ah, d8, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == d8 {
		g = ap
		h = ce
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 23
		goto b
	}
	bE = hD
	goto bx
by:
	d9 = hF
	goto bz
bA:
	bF = F + 4
	ea = base.B2i32(ab != bF)
	if ab != bF {
		dK = ea
		F = bF
		dL = H
		goto aR
	}
	bG = ea
	bH = bF
	goto bB
bC:
	eb = am + 24
	bI = ac + 1
	ec = base.B2i32(bI != 58)
	if bI != 58 {
		ds = ec
		dt = bG
		du = bH
		dv = H
		dw = ad
		am = eb
		dx = ae
		dy = af
		ac = bI
		dz = ab
		dA = ag
		dB = ah
		dC = ai
		dD = aj
		dE = ak
		e4 = L
		e5 = J
		goto aO
	}
	cf = ec
	cg = eb
	ch = bI
	goto bD
bE:
	m.StepsLeft = b - 1
	hJ = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 304, 27923440, 2, d)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = cf
		h = bG
		i = bH
		j = H
		k = ad
		l = cg
		n = ae
		o = af
		p = ch
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 24
		goto b
	}
	bJ = hJ
	goto bF
bG:
	if bJ != 0 {
		e = bJ
		goto a
	}
	ed = 0
	ee = 27923488
	goto bH
bJ:
	aD = al * 28
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	et = hN & 7
	eu = 1
	if uint32(eu) < uint32(et) {
		goto cO
	}
	ev = eu
cP:
	ew = 5
	ex = al & 13
	aB = aD + 27923504
	ey = ex
	ez = 0
	ar = aD + 27923472
	as = aD + 27923492
	at = ex - ew
	au = al&1073741823 - ew
	av = aD + 27923512
	aw = aD + 27923508
	ax = aD + 27923500
	ay = aD + 27923488
	an = ev << 2
	az = aD + 27923496
	goto bK
cO:
	ev = et
	goto cP
bM:
	eC = E + aq
	hP = *(*int32)(unsafe.Add(a, uint32(eC)))
	ci = eC
	N = hP
	goto bN
bO:
	m.StepsLeft = b - 1
	hR = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ar, 3, d)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		g = aB
		h = ci
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 25
		goto b
	}
	bK = hR
	goto bP
bQ:
	if bK != 0 {
		e = bK
		goto a
	}
	aW = base.B2i32(E == 0)
	goto bR
bS:
	eD = hU
	goto bT
bU:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 26) != 0 {
		goto cQ
	}
	bL = aW
cR:
	hY = m.G1
	if bL != 0 {
		goto cS
	}
	eF = 1
cT:
	if eF == 0 {
		e = bL
		goto a
	}
	cj = bL
	goto bV
cQ:
	eE = 1
	m.StepsLeft = b - 1
	hW = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ay, eE, d)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == eE {
		g = aB
		h = aW
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 26
		goto b
	}
	bL = hW
	goto cR
cS:
	eF = hY
	goto cT
bW:
	switch au {
	case 0, 3:
	default:
		bS = cj
		goto e
	}
	aX = base.B2i32(E == 4)
	goto bX
bY:
	eG = h0
	goto bZ
b0:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 27) != 0 {
		goto cU
	}
	bM = aX
cV:
	h4 = m.G1
	if bM != 0 {
		goto cW
	}
	eI = 1
cX:
	if eI == 0 {
		e = bM
		goto a
	}
	ck = bM
	goto b1
cU:
	eH = 1
	m.StepsLeft = b - 1
	h2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, as, eH, d)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == eH {
		g = aB
		h = aX
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 27
		goto b
	}
	bM = h2
	goto cV
cW:
	eI = h4
	goto cX
b2:
	switch at {
	case 0, 3:
		bS = ck
		goto e
	default:
	}
	aY = base.B2i32(E == 8)
	goto b3
b4:
	eJ = h6
	goto b5
b6:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 28) != 0 {
		goto cY
	}
	bN = aY
cZ:
	ia = m.G1
	if ia == 0 {
		goto c0
	}
	eM = bN
c1:
	cl = eM
	goto b7
cY:
	eK = 1
	m.StepsLeft = b - 1
	h8 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, az, eK, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == eK {
		g = aB
		h = aY
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 28
		goto b
	}
	bN = h8
	goto cZ
c0:
	if bN != 0 {
		e = bN
		goto a
	}
	eL = base.B2i32(E == 12)
	if E == 12 {
		cm = eL
		goto cc
	}
	eM = eL
	goto c1
b8:
	eN = 1
	m.StepsLeft = b - 1
	ic = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ax, eN, d)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == eN {
		g = aB
		h = cl
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 29
		goto b
	}
	bO = ic
	goto b9
ca:
	if bO != 0 {
		e = bO
		goto a
	}
	eO = base.B2i32(E == 16)
	if E == 16 {
		cn = eO
		goto ch
	}
	eP = eO
	goto cb
cd:
	eQ = 1
	m.StepsLeft = b - 1
	ih = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aB, eQ, d)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == eQ {
		g = aB
		h = cm
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 30
		goto b
	}
	bP = ih
	goto ce
cf:
	if bP != 0 {
		e = bP
		goto a
	}
	eR = base.B2i32(E == 20)
	if E == 20 {
		co = eR
		goto cm
	}
	eS = eR
	goto cg
ci:
	eT = 1
	m.StepsLeft = b - 1
	il = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aw, eT, d)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == eT {
		g = aB
		h = cn
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 31
		goto b
	}
	bQ = il
	goto cj
ck:
	if bQ != 0 {
		e = bQ
		goto a
	}
	eU = base.B2i32(E == 24)
	if E == 24 {
		bS = eU
		goto e
	}
	eV = eU
	goto cl
cn:
	eW = 1
	m.StepsLeft = b - 1
	ip = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, av, eW, d)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == eW {
		g = aB
		h = co
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 32
		goto b
	}
	bR = ip
	goto co
cp:
	eX = ir
	goto cq
cr:
	bT = E + 4
	eY = base.B2i32(an != bT)
	if an != bT {
		eA = eY
		E = bT
		eB = N
		goto bL
	}
	eZ = eY
	e0 = bT
	goto cs
ct:
	e1 = 0
	cp = al + 1
	iu = base.B2i32(cp != 14)
	if cp != 14 {
		ef = iu
		eg = e1
		eh = e0
		ei = N
		al = cp
		aq = aq + 28
		ej = ar
		ek = as
		el = at
		em = au
		en = av
		eo = aw
		ep = ax
		eq = ay
		er = an
		es = az
		goto bI
	}
	e2 = e1
	goto cu
cv:
	m.G0 = ao + 16
	m.StepsLeft = b
	return e
}
